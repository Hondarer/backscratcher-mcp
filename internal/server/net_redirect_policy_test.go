package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// A redirect is a new connection destination, so --allow-host must apply to the Location of every
// hop, not only to the URL the caller gave.
func TestNetRequestHTTPRedirectIsChecked(t *testing.T) {
	var forbidden atomic.Int32
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		forbidden.Add(1)
		io.WriteString(w, "reached")
	}))
	defer other.Close()
	// The second allowed server leads on to the forbidden one when asked for /to-other.
	next := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/to-other" {
			http.Redirect(w, r, other.URL+"/", http.StatusFound)
			return
		}
		io.WriteString(w, "followed")
	}))
	defer next.Close()
	origin := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/to-other":
			http.Redirect(w, r, other.URL+"/", http.StatusFound)
		case "/to-next":
			http.Redirect(w, r, next.URL+"/", http.StatusFound)
		case "/via-next":
			// An allowed hop that leads on to a destination outside the rules.
			http.Redirect(w, r, next.URL+"/to-other", http.StatusFound)
		}
	}))
	defer origin.Close()
	hostPort := func(s *httptest.Server) string {
		u, _ := url.Parse(s.URL)
		return u.Host
	}
	type httpOut struct {
		Body string `json:"response_body"`
	}
	port := func(s *httptest.Server) string {
		_, p, _ := strings.Cut(hostPort(s), ":")
		return p
	}
	rules := map[string][]string{
		"host and port": {hostPort(origin), hostPort(next)},
		"CIDR and port": {"127.0.0.0/8:" + port(origin), "127.0.0.0/8:" + port(next)},
	}
	for name, allow := range rules {
		t.Run(name, func(t *testing.T) {
			cs := connectWith(t, policy.Options{AllowHosts: allow}, nil)

			forbidden.Store(0)
			msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": origin.URL + "/to-other"})
			if !strings.Contains(msg, "policy:") {
				t.Fatalf("redirect outside the rules: error = %q, want a policy error", msg)
			}
			if n := forbidden.Load(); n != 0 {
				t.Fatalf("the destination outside the rules received %d request(s)", n)
			}

			msg = testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": origin.URL + "/via-next"})
			if !strings.Contains(msg, "policy:") {
				t.Fatalf("second hop outside the rules: error = %q, want a policy error", msg)
			}
			if n := forbidden.Load(); n != 0 {
				t.Fatalf("the destination outside the rules received %d request(s) on the second hop", n)
			}

			out := testutil.Call[httpOut](t, cs, "net_request_http", map[string]any{"url": origin.URL + "/to-next"})
			if out.Body != "followed" {
				t.Fatalf("redirect inside the rules: body = %q", out.Body)
			}
		})
	}
}
