package server

import (
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// stubLookup makes the policy check resolve "localhost" to addr, while the connection itself resolves
// it through the system resolver (the loopback address). That is a name whose answer differs between
// the check and the connection, as with DNS rebinding.
func stubLookup(t *testing.T, addr string) {
	t.Helper()
	orig := policy.LookupIP
	policy.LookupIP = func(host string) ([]net.IP, error) {
		if host == "localhost" {
			return []net.IP{net.ParseIP(addr)}, nil
		}
		return orig(host)
	}
	t.Cleanup(func() { policy.LookupIP = orig })
}

func TestCIDRRuleChecksTheConnectedAddress(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "reached") }))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	port := u.Port()

	t.Run("name resolving elsewhere at connection time is refused", func(t *testing.T) {
		stubLookup(t, "10.1.1.1") // what the check sees; inside 10.0.0.0/8
		cs := connectWith(t, policy.Options{AllowHosts: []string{"10.0.0.0/8"}}, nil)

		msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": "http://localhost:" + port + "/"})
		if !strings.Contains(msg, "not allowed") {
			t.Errorf("net_request_http: %q", msg)
		}
		msg = testutil.CallErr(t, cs, "net_exchange", map[string]any{"host": "localhost", "port": mustAtoi(t, port)})
		if !strings.Contains(msg, "not allowed") {
			t.Errorf("net_exchange: %q", msg)
		}
		out := testutil.Call[struct {
			Results []struct {
				Connected *bool  `json:"connected"`
				Error     string `json:"error"`
			} `json:"results"`
		}](t, cs, "net_check", map[string]any{"targets": []string{"localhost:" + port}})
		if len(out.Results) != 1 || out.Results[0].Connected == nil || *out.Results[0].Connected || !strings.Contains(out.Results[0].Error, "not allowed") {
			t.Errorf("net_check: %+v", out.Results)
		}
	})

	t.Run("name resolving inside the rule is allowed", func(t *testing.T) {
		stubLookup(t, "127.0.0.1")
		cs := connectWith(t, policy.Options{AllowHosts: []string{"127.0.0.0/8"}}, nil)
		out := testutil.Call[struct {
			Body string `json:"response_body"`
		}](t, cs, "net_request_http", map[string]any{"url": "http://localhost:" + port + "/"})
		if out.Body != "reached" {
			t.Errorf("body = %q", out.Body)
		}
	})

	t.Run("a host-name rule does not restrict the address", func(t *testing.T) {
		stubLookup(t, "10.1.1.1")
		cs := connectWith(t, policy.Options{AllowHosts: []string{"localhost"}}, nil)
		out := testutil.Call[struct {
			Body string `json:"response_body"`
		}](t, cs, "net_request_http", map[string]any{"url": "http://localhost:" + port + "/"})
		if out.Body != "reached" {
			t.Errorf("body = %q", out.Body)
		}
	})
}

func mustAtoi(t *testing.T, s string) int {
	t.Helper()
	var n int
	if _, err := fmt.Sscanf(s, "%d", &n); err != nil {
		t.Fatal(err)
	}
	return n
}
