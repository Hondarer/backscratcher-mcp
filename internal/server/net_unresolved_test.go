package server

import (
	"errors"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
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

// listenTestNet listens on 192.0.2.1, which is outside the private ranges, so an explicit
// proxy can be dialed while --deny-private is on. The test is skipped where the host has no
// such address; it does not change the host's network configuration.
func listenTestNet(t *testing.T) net.Listener {
	t.Helper()
	ln, err := net.Listen("tcp", "192.0.2.1:0")
	if err != nil {
		t.Skipf("cannot listen on 192.0.2.1: %v", err)
	}
	return ln
}

func connectAudit(t *testing.T, po policy.Options) (*mcp.ClientSession, string) {
	t.Helper()
	cfg := config.Default()
	log := filepath.Join(t.TempDir(), "audit.log")
	cfg.LogFile = log
	cfg.Policy = po
	al, err := audit.Open(cfg.LogFile)
	if err != nil {
		t.Fatal(err)
	}
	pol, err := NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	s, closeServer := New(cfg, Session{Policy: pol, Audit: al})
	t.Cleanup(func() {
		closeServer()
		al.Close()
	})
	return testutil.Connect(t, s, nil), log
}

func toolAuditReason(t *testing.T, log string) string {
	t.Helper()
	var reason string
	var saw bool
	for _, rec := range testutil.ParseAuditLog(t, testutil.ReadAuditLog(t, log)) {
		if rec["tool"] != "net_request_http" {
			continue
		}
		saw = true
		res, _ := rec["result"].(map[string]any)
		reason, _ = res["reason"].(string)
	}
	if !saw {
		t.Fatal("no net_request_http audit record")
	}
	return reason
}

func TestNetRequestHTTPProxyArgumentDenyUnresolved(t *testing.T) {
	stubUnresolvedLookup(t)
	const wantDeny = "cannot resolve nonexistent.invalid locally to check it against the denied ranges (--deny-unresolved); the upstream proxy would resolve it"
	var hits atomic.Int32
	loop := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		io.WriteString(w, "NO")
	}))
	t.Cleanup(loop.Close)

	t.Run("deny", func(t *testing.T) {
		hits.Store(0)
		cs, _ := connectAudit(t, policy.Options{DenyPrivate: true, DenyUnresolved: true})
		msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": "http://nonexistent.invalid/x", "proxy": loop.URL})
		if msg != wantDeny {
			t.Fatalf("error %q", msg)
		}
		if hits.Load() != 0 {
			t.Fatalf("proxy received %d requests", hits.Load())
		}
	})

	t.Run("pass and redirect", func(t *testing.T) {
		ln := listenTestNet(t)
		proxy := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			hits.Add(1)
			if r.URL.Path == "/go" {
				http.Redirect(w, r, "http://nonexistent.invalid/landed", http.StatusFound)
				return
			}
			w.Header().Set("Content-Type", "text/plain")
			io.WriteString(w, "OK")
		}))
		proxy.Listener = ln
		proxy.Start()
		t.Cleanup(proxy.Close)

		hits.Store(0)
		cs, log := connectAudit(t, policy.Options{DenyPrivate: true})
		out := testutil.Call[struct {
			Body string `json:"response_body"`
		}](t, cs, "net_request_http", map[string]any{"url": "http://nonexistent.invalid/x", "proxy": proxy.URL})
		if out.Body != "OK" || hits.Load() != 1 {
			t.Fatalf("body %q hits %d", out.Body, hits.Load())
		}
		if got := toolAuditReason(t, log); got != policy.UnresolvedAuditReason {
			t.Fatalf("audit reason %q", got)
		}

		hits.Store(0)
		cs, log = connectAudit(t, policy.Options{DenyPrivate: true})
		out = testutil.Call[struct {
			Body string `json:"response_body"`
		}](t, cs, "net_request_http", map[string]any{"url": "http://ok.example/go", "proxy": proxy.URL})
		if out.Body != "OK" || hits.Load() != 2 {
			t.Fatalf("redirect body %q hits %d", out.Body, hits.Load())
		}
		if got := toolAuditReason(t, log); got != policy.UnresolvedAuditReason {
			t.Fatalf("redirect audit reason %q", got)
		}

		hits.Store(0)
		cs, _ = connectAudit(t, policy.Options{DenyPrivate: true, DenyUnresolved: true})
		msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": "http://ok.example/go", "proxy": proxy.URL})
		if !strings.Contains(msg, wantDeny) || hits.Load() != 1 {
			t.Fatalf("redirect deny %q hits %d", msg, hits.Load())
		}
	})

	t.Run("proxy none", func(t *testing.T) {
		cs, _ := connectAudit(t, policy.Options{DenyPrivate: true, DenyUnresolved: true})
		msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": "http://127.0.0.1:9/", "proxy": "none"})
		if strings.Contains(msg, "cannot resolve") || !strings.Contains(msg, "denied") {
			t.Fatalf("error %q", msg)
		}
	})
}
