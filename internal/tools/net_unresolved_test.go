package tools

import (
	"context"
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

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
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

func mustPolicy(t *testing.T, opt policy.Options) *policy.Policy {
	t.Helper()
	p, err := policy.New(opt, nil)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func useEnvProxy(t *testing.T, raw string) {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	prev := envProxy
	envProxy = func(*http.Request) (*url.URL, error) { return u, nil }
	t.Cleanup(func() { envProxy = prev })
}

// net_request_http through an environment proxy: an unresolvable name is sent and
// audited unless --deny-unresolved is set, and only when a deny range exists.
func TestNetRequestHTTPEnvProxyDenyUnresolved(t *testing.T) {
	stubUnresolvedLookup(t)
	var hits atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Path == "/go" {
			http.Redirect(w, r, "http://nonexistent.invalid/landed", http.StatusFound)
			return
		}
		w.Header().Set("Content-Type", "text/plain")
		io.WriteString(w, "OK")
	}))
	t.Cleanup(proxy.Close)
	useEnvProxy(t, proxy.URL)

	const wantDeny = "cannot resolve nonexistent.invalid locally to check it against the denied ranges (--deny-unresolved); the upstream proxy would resolve it"
	priv := policy.Options{DenyPrivate: true}
	both := policy.Options{DenyPrivate: true, DenyUnresolved: true}

	call := func(t *testing.T, opt policy.Options, in NetRequestHTTPInput) (NetRequestHTTPOutput, error) {
		t.Helper()
		d := &Deps{Cfg: config.Default(), Policy: mustPolicy(t, opt)}
		_, out, err := d.netRequestHTTP(context.Background(), nil, in)
		return out, err
	}

	t.Run("pass records the reason", func(t *testing.T) {
		hits.Store(0)
		out, err := call(t, priv, NetRequestHTTPInput{URL: "http://nonexistent.invalid/x"})
		if err != nil || out.ResponseBody != "OK" || hits.Load() != 1 {
			t.Fatalf("out=%+v err=%v hits=%d", out, err, hits.Load())
		}
		if out.AuditSummary()["reason"] != policy.UnresolvedAuditReason || out.AuditSummary()["status"] != 200 {
			t.Fatalf("summary %#v", out.AuditSummary())
		}
	})
	t.Run("empty lookup pass", func(t *testing.T) {
		hits.Store(0)
		out, err := call(t, priv, NetRequestHTTPInput{URL: "http://empty.invalid/x"})
		if err != nil || hits.Load() != 1 || out.AuditSummary()["reason"] != policy.UnresolvedAuditReason {
			t.Fatalf("out=%+v err=%v hits=%d summary=%#v", out, err, hits.Load(), out.AuditSummary())
		}
	})
	t.Run("flag denies before dial", func(t *testing.T) {
		hits.Store(0)
		_, err := call(t, both, NetRequestHTTPInput{URL: "http://nonexistent.invalid/x"})
		if err == nil || err.Error() != wantDeny || hits.Load() != 0 {
			t.Fatalf("err=%v hits=%d", err, hits.Load())
		}
	})
	t.Run("empty lookup flag denies", func(t *testing.T) {
		hits.Store(0)
		_, err := call(t, both, NetRequestHTTPInput{URL: "http://empty.invalid/x"})
		if err == nil || !strings.Contains(err.Error(), "empty.invalid") || !strings.Contains(err.Error(), "--deny-unresolved") || hits.Load() != 0 {
			t.Fatalf("err=%v hits=%d", err, hits.Load())
		}
	})
	t.Run("no deny range", func(t *testing.T) {
		hits.Store(0)
		out, err := call(t, policy.Options{DenyUnresolved: true}, NetRequestHTTPInput{URL: "http://nonexistent.invalid/x"})
		if err != nil || hits.Load() != 1 {
			t.Fatalf("out=%+v err=%v hits=%d", out, err, hits.Load())
		}
		if _, ok := out.AuditSummary()["reason"]; ok {
			t.Fatalf("summary %#v", out.AuditSummary())
		}
	})
	t.Run("resolved name", func(t *testing.T) {
		hits.Store(0)
		out, err := call(t, both, NetRequestHTTPInput{URL: "http://ok.example/x"})
		if err != nil || hits.Load() != 1 {
			t.Fatalf("out=%+v err=%v hits=%d", out, err, hits.Load())
		}
		if _, ok := out.AuditSummary()["reason"]; ok {
			t.Fatalf("summary %#v", out.AuditSummary())
		}
	})
	t.Run("redirect flag denies the next hop", func(t *testing.T) {
		hits.Store(0)
		_, err := call(t, both, NetRequestHTTPInput{URL: "http://ok.example/go"})
		if err == nil || !strings.Contains(err.Error(), wantDeny) || hits.Load() != 1 {
			t.Fatalf("err=%v hits=%d", err, hits.Load())
		}
	})
	t.Run("redirect pass records the reason", func(t *testing.T) {
		hits.Store(0)
		out, err := call(t, priv, NetRequestHTTPInput{URL: "http://ok.example/go"})
		if err != nil || out.ResponseBody != "OK" || hits.Load() != 2 || len(out.Redirects) != 1 {
			t.Fatalf("out=%+v err=%v hits=%d", out, err, hits.Load())
		}
		if out.AuditSummary()["reason"] != policy.UnresolvedAuditReason {
			t.Fatalf("summary %#v", out.AuditSummary())
		}
	})
	t.Run("proxy none is the private deny", func(t *testing.T) {
		hits.Store(0)
		_, err := call(t, both, NetRequestHTTPInput{URL: "http://127.0.0.1:9/", Proxy: "none"})
		if err == nil || strings.Contains(err.Error(), "cannot resolve") || !strings.Contains(err.Error(), "denied") {
			t.Fatalf("err=%v", err)
		}
		if hits.Load() != 0 {
			t.Fatalf("hits %d", hits.Load())
		}
	})
	t.Run("direct name is unchanged", func(t *testing.T) {
		prev := envProxy
		envProxy = func(*http.Request) (*url.URL, error) { return nil, nil }
		t.Cleanup(func() { envProxy = prev })
		d := &Deps{Cfg: config.Default(), Policy: mustPolicy(t, both)}
		u, _ := url.Parse("http://nonexistent.invalid/x")
		note, err := d.checkURL(u, NetRequestHTTPInput{})
		if err != nil || note != "" {
			t.Fatalf("direct check: note=%q err=%v", note, err)
		}
	})
	t.Run("malformed proxy stays a proxy error", func(t *testing.T) {
		hits.Store(0)
		_, err := call(t, both, NetRequestHTTPInput{URL: "http://nonexistent.invalid/x", Proxy: "http://%zz"})
		if err == nil || strings.Contains(err.Error(), "cannot resolve") || hits.Load() != 0 {
			t.Fatalf("err=%v hits=%d", err, hits.Load())
		}
	})

	t.Run("audit log", func(t *testing.T) {
		hits.Store(0)
		log := filepath.Join(t.TempDir(), "audit.log")
		al, err := audit.Open(log)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { al.Close() })
		d := &Deps{Cfg: config.Default(), Policy: mustPolicy(t, priv), Audit: al}
		srv := mcp.NewServer(&mcp.Implementation{Name: "backscratcher", Version: "test"}, nil)
		definitions(d, false).Register(srv)
		cs := testutil.Connect(t, srv, nil)
		out := testutil.Call[struct {
			Body string `json:"response_body"`
		}](t, cs, "net_request_http", map[string]any{"url": "http://nonexistent.invalid/logged"})
		if out.Body != "OK" || hits.Load() != 1 {
			t.Fatalf("body %q hits %d", out.Body, hits.Load())
		}
		var reason string
		for _, rec := range testutil.ParseAuditLog(t, testutil.ReadAuditLog(t, log)) {
			if rec["tool"] != "net_request_http" {
				continue
			}
			res, _ := rec["result"].(map[string]any)
			reason, _ = res["reason"].(string)
		}
		if reason != policy.UnresolvedAuditReason {
			t.Fatalf("audit reason %q", reason)
		}
	})
}

func TestNetRequestHTTPProxyArgumentDenyUnresolved(t *testing.T) {
	stubUnresolvedLookup(t)
	var hits atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		io.WriteString(w, "OK")
	}))
	t.Cleanup(proxy.Close)
	const wantDeny = "cannot resolve nonexistent.invalid locally to check it against the denied ranges (--deny-unresolved); the upstream proxy would resolve it"
	d := &Deps{Cfg: config.Default(), Policy: mustPolicy(t, policy.Options{DenyPrivate: true, DenyUnresolved: true})}
	_, _, err := d.netRequestHTTP(context.Background(), nil, NetRequestHTTPInput{URL: "http://nonexistent.invalid/x", Proxy: proxy.URL})
	if err == nil || err.Error() != wantDeny || hits.Load() != 0 {
		t.Fatalf("err=%v hits=%d", err, hits.Load())
	}
}

func TestNetRequestHTTPClientProxyDenyUnresolved(t *testing.T) {
	stubUnresolvedLookup(t)
	target, err := clientproxy.NewTarget()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(target.Close)
	u, _ := url.Parse("http://nonexistent.invalid/x")
	const wantDeny = "cannot resolve nonexistent.invalid locally to check it against the denied ranges (--deny-unresolved); the upstream proxy would resolve it"

	off := &Deps{Cfg: config.Default(), Policy: mustPolicy(t, policy.Options{DenyPrivate: true}), Proxy: target}
	note, err := off.checkURL(u, NetRequestHTTPInput{})
	if err != nil || note != policy.UnresolvedAuditReason {
		t.Fatalf("pass note=%q err=%v", note, err)
	}
	on := &Deps{Cfg: config.Default(), Policy: mustPolicy(t, policy.Options{DenyPrivate: true, DenyUnresolved: true}), Proxy: target}
	note, err = on.checkURL(u, NetRequestHTTPInput{})
	if err == nil || err.Error() != wantDeny || note != "" {
		t.Fatalf("deny note=%q err=%v", note, err)
	}
}
