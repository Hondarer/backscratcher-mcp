package clientproxy

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func stubUnresolvedLookup(t *testing.T) {
	t.Helper()
	orig := policy.LookupIP
	policy.LookupIP = func(host string) ([]net.IP, error) {
		switch host {
		case "nonexistent.invalid":
			return nil, errors.New("no such host")
		case "empty.invalid":
			return nil, nil
		case "ok.example":
			return []net.IP{net.ParseIP("192.0.2.10")}, nil
		default:
			return orig(host)
		}
	}
	t.Cleanup(func() { policy.LookupIP = orig })
}

func attachAudit(t *testing.T, target *Target) string {
	t.Helper()
	log := filepath.Join(t.TempDir(), "audit.log")
	al, err := audit.Open(log)
	if err != nil {
		t.Fatal(err)
	}
	al.SetMask(target.Mask)
	target.SetAudit(al)
	t.Cleanup(func() { al.Close() })
	return log
}

func lastProxyConnect(t *testing.T, log string) (result, reason string) {
	t.Helper()
	recs := auditRecords(t, log, "proxy_connect")
	if len(recs) == 0 {
		t.Fatal("no proxy_connect record")
	}
	last := recs[len(recs)-1]
	return last["result"].(string), last["reason"].(string)
}

func deniedBridgeReason(t *testing.T, g *Gateway) string {
	t.Helper()
	st, err := g.Status(StatusInput{MaxEvents: 100})
	if err != nil {
		t.Fatal(err)
	}
	for i := len(st.Events) - 1; i >= 0; i-- {
		if st.Events[i].Result == channel.Denied {
			return st.Events[i].Reason
		}
	}
	return ""
}

// A direct connection, and a proxy function that fails, are outside the unresolved-name rule.
func TestUnresolvedSkippedWithoutUpstream(t *testing.T) {
	stubUnresolvedLookup(t)
	g, err := NewGatewayWith(GatewayOptions{Allow: []string{"*"}, Deny: []string{"192.0.2.0/24"}, DenyUnresolved: true})
	if err != nil {
		t.Fatal(err)
	}
	g.proxy = func(*http.Request) (*url.URL, error) { return nil, errors.New("bad proxy") }
	for _, kind := range []string{channel.KindHTTP, channel.KindConnect} {
		got, note := g.unresolved("nonexistent.invalid", 80, kind)
		if got != nil || note != "" {
			t.Fatalf("%s proxy error: %v %q", kind, got, note)
		}
	}
	g.proxy = func(*http.Request) (*url.URL, error) { return nil, nil }
	got, note := g.unresolved("nonexistent.invalid", 443, channel.KindConnect)
	if got != nil || note != "" {
		t.Fatalf("direct: %v %q", got, note)
	}
	got, note = g.unresolved("192.0.2.1", 80, channel.KindHTTP)
	if got != nil || note != "" {
		t.Fatalf("literal: %v %q", got, note)
	}
	g.proxy = func(*http.Request) (*url.URL, error) {
		return &url.URL{Scheme: "http", Host: "proxy.example:8080"}, nil
	}
	if _, note := g.unresolved("ok.example", 80, channel.KindHTTP); note != "" {
		t.Fatalf("resolved name was noted: %q", note)
	}
	names, err := NewGatewayWith(GatewayOptions{Allow: []string{"*"}, DenyUnresolved: true})
	if err != nil {
		t.Fatal(err)
	}
	names.proxy = g.proxy
	got, note = names.unresolved("nonexistent.invalid", 80, channel.KindHTTP)
	if got != nil || note != "" {
		t.Fatalf("no deny range: %v %q", got, note)
	}
}

func TestUnresolvedUpstreamProxy(t *testing.T) {
	stubUnresolvedLookup(t)
	var hits atomic.Int32
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.Method == http.MethodConnect {
			hj, ok := w.(http.Hijacker)
			if !ok {
				http.Error(w, "no hijack", http.StatusInternalServerError)
				return
			}
			conn, buf, err := hj.Hijack()
			if err != nil {
				return
			}
			defer conn.Close()
			if _, err = buf.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
				return
			}
			if buf.Flush() != nil {
				conn.Close()
				return
			}
			// Closing here makes the client's TLS handshake fail at once. Leaving the
			// tunnel open would hold the client until its timeout, because this proxy
			// does not speak TLS.
			conn.Close()
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		io.WriteString(w, "OK")
	}))
	t.Cleanup(upstream.Close)
	pu, err := url.Parse(upstream.URL)
	if err != nil {
		t.Fatal(err)
	}
	directSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, "DIRECT")
	}))
	t.Cleanup(directSrv.Close)

	const denyText = "cannot resolve nonexistent.invalid locally to check it against the denied ranges (--proxy-deny-unresolved); the upstream proxy would resolve it"
	cidr := GatewayOptions{Allow: []string{"*"}, Deny: []string{"192.0.2.0/24"}}
	withFlag := cidr
	withFlag.DenyUnresolved = true

	type reqCase struct {
		name       string
		opt        GatewayOptions
		rawURL     string
		upstream   bool
		wantStatus int
		wantBody   string
		wantErr    string
		wantAudit  string
		wantHits   int32
		wantBridge string
		afterRules bool
	}
	cases := []reqCase{
		{name: "http pass records audit", opt: cidr, rawURL: "http://nonexistent.invalid/x", upstream: true, wantStatus: 200, wantBody: "OK", wantAudit: policy.UnresolvedAuditReason, wantHits: 1},
		{name: "http flag denies", opt: withFlag, rawURL: "http://nonexistent.invalid/x", upstream: true, wantStatus: 403, wantBody: "Forbidden", wantAudit: channel.ReasonNotAllowed, wantHits: 0, wantBridge: denyText},
		{name: "empty lookup pass", opt: cidr, rawURL: "http://empty.invalid/x", upstream: true, wantStatus: 200, wantBody: "OK", wantAudit: policy.UnresolvedAuditReason, wantHits: 1},
		{name: "empty lookup flag denies", opt: withFlag, rawURL: "http://empty.invalid/x", upstream: true, wantStatus: 403, wantBody: "Forbidden", wantAudit: channel.ReasonNotAllowed, wantHits: 0, wantBridge: "cannot resolve empty.invalid locally"},
		{name: "connect pass records audit", opt: cidr, rawURL: "https://nonexistent.invalid/", upstream: true, wantErr: "eof", wantAudit: policy.UnresolvedAuditReason, wantHits: 1},
		{name: "connect flag denies", opt: withFlag, rawURL: "https://nonexistent.invalid/", upstream: true, wantErr: "Forbidden", wantAudit: channel.ReasonNotAllowed, wantHits: 0, wantBridge: denyText},
		{name: "no deny range", opt: GatewayOptions{Allow: []string{"*"}, DenyUnresolved: true}, rawURL: "http://nonexistent.invalid/x", upstream: true, wantStatus: 200, wantBody: "OK", wantAudit: channel.ReasonEstablished, wantHits: 1},
		// 198.51.100.1 is outside the deny CIDR, so a literal address is checked and sent on.
		{name: "literal ip", opt: withFlag, rawURL: "http://198.51.100.1/x", upstream: true, wantStatus: 200, wantBody: "OK", wantAudit: channel.ReasonEstablished, wantHits: 1},
		{name: "name deny without cidr", opt: GatewayOptions{Allow: []string{"*"}, Deny: []string{"nonexistent.invalid"}, DenyUnresolved: true}, rawURL: "http://nonexistent.invalid/x", upstream: true, wantStatus: 403, wantBody: "Forbidden", wantAudit: channel.ReasonNotAllowed, wantHits: 0, wantBridge: channel.ReasonNotAllowed},
		{name: "direct literal", opt: withFlag, rawURL: directSrv.URL + "/", upstream: false, wantStatus: 200, wantBody: "DIRECT", wantAudit: channel.ReasonEstablished, wantHits: 0},
		{name: "flag stays after rules update", opt: GatewayOptions{Allow: []string{"*"}, DenyPrivate: true, DenyUnresolved: true}, rawURL: "http://nonexistent.invalid/x", upstream: true, wantStatus: 403, wantBody: "Forbidden", wantAudit: channel.ReasonNotAllowed, wantHits: 0, wantBridge: denyText, afterRules: true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			hits.Store(0)
			target, g, _, _ := pairOpt(t, tc.opt)
			if tc.upstream {
				g.proxy = func(*http.Request) (*url.URL, error) { return pu, nil }
			}
			if tc.afterRules {
				st, err := g.Status(StatusInput{})
				if err != nil || !st.DenyUnresolved || !st.DenyPrivate {
					t.Fatalf("before update %+v %v", st.Rules, err)
				}
				next, err := g.UpdateRules(UpdateRulesInput{ExpectedRevision: st.Revision, AllowHosts: []string{"*"}, DenyHosts: nil})
				if err != nil || !next.DenyUnresolved || !next.DenyPrivate {
					t.Fatalf("update %+v %v", next, err)
				}
			}
			log := attachAudit(t, target)
			client := proxyClient(t, target)
			resp, err := client.Get(tc.rawURL)
			if tc.wantErr != "" {
				if err == nil {
					resp.Body.Close()
					t.Fatalf("expected error containing %q", tc.wantErr)
				}
				if !strings.Contains(strings.ToLower(err.Error()), strings.ToLower(tc.wantErr)) {
					t.Fatalf("error %q, want %q", err, tc.wantErr)
				}
			} else {
				if err != nil {
					t.Fatal(err)
				}
				defer resp.Body.Close()
				body, _ := io.ReadAll(resp.Body)
				if resp.StatusCode != tc.wantStatus || !strings.Contains(string(body), tc.wantBody) {
					t.Fatalf("status %d body %q", resp.StatusCode, body)
				}
				if tc.wantStatus == http.StatusForbidden && strings.Contains(string(body), "cannot resolve") {
					t.Fatalf("body carried the bridge reason: %q", body)
				}
			}
			if got := hits.Load(); got != tc.wantHits {
				t.Fatalf("upstream hits %d, want %d", got, tc.wantHits)
			}
			result, reason := lastProxyConnect(t, log)
			if reason != tc.wantAudit {
				t.Fatalf("proxy_connect %s %q, want reason %q", result, reason, tc.wantAudit)
			}
			if tc.wantStatus == 200 && result != channel.Allowed {
				t.Fatalf("result %s", result)
			}
			if tc.wantBridge != "" {
				if got := deniedBridgeReason(t, g); !strings.Contains(got, tc.wantBridge) {
					t.Fatalf("bridge reason %q, want %q", got, tc.wantBridge)
				}
			} else if got := deniedBridgeReason(t, g); got != "" {
				t.Fatalf("unexpected denial %q", got)
			}
			// A second request on the same client connection reuses the stream and records the
			// same reason as the request that opened it.
			if tc.wantStatus == http.StatusOK && strings.HasPrefix(tc.rawURL, "http://") {
				again, err := client.Get(tc.rawURL)
				if err != nil {
					t.Fatal(err)
				}
				io.ReadAll(again.Body)
				again.Body.Close()
				recs := auditRecords(t, log, "proxy_connect")
				last := recs[len(recs)-1]
				if last["reason"] != tc.wantAudit || last["stream_reused"] != true {
					t.Fatalf("second proxy_connect %+v, want reason %q and stream_reused", last, tc.wantAudit)
				}
			}
		})
	}
}
