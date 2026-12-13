package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestDenyPrivate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { io.WriteString(w, "reached") }))
	defer srv.Close()

	t.Run("default permits loopback", func(t *testing.T) {
		cs := connectWith(t, policy.Options{}, nil)
		out := testutil.Call[struct {
			Body string `json:"response_body"`
		}](t, cs, "net_request_http", map[string]any{"url": srv.URL + "/"})
		if out.Body != "reached" {
			t.Fatalf("body = %q", out.Body)
		}
		info := testutil.Call[map[string]any](t, cs, "sys_get_info", nil)
		if _, ok := info["deny_private"]; ok {
			t.Fatalf("deny_private present while the flag is off: %v", info["deny_private"])
		}
	})

	t.Run("flag blocks private addresses an allow rule would permit", func(t *testing.T) {
		cs := connectWith(t, policy.Options{AllowHosts: []string{"*"}, DenyPrivate: true}, nil)
		for _, u := range []string{
			srv.URL + "/",
			"http://localhost:" + mustPort(t, srv.URL) + "/",
			"http://[::ffff:127.0.0.1]:" + mustPort(t, srv.URL) + "/",
		} {
			msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": u})
			if !strings.Contains(msg, "denied") {
				t.Errorf("%s: %q", u, msg)
			}
		}
		out := testutil.Call[struct {
			Results []struct {
				Connected *bool  `json:"connected"`
				Error     string `json:"error"`
			} `json:"results"`
		}](t, cs, "net_check", map[string]any{"targets": []string{"169.254.169.254:80", "[::ffff:10.1.1.1]:80", "192.168.1.1:80"}})
		if len(out.Results) != 3 {
			t.Fatal(out.Results)
		}
		for _, r := range out.Results {
			if r.Connected != nil || !strings.Contains(r.Error, "denied") {
				t.Errorf("net_check %+v", r)
			}
		}
		info := testutil.Call[map[string]any](t, cs, "sys_get_info", nil)
		if info["deny_private"] != true {
			t.Fatalf("deny_private = %v", info["deny_private"])
		}
		restrictions, _ := info["restrictions"].([]any)
		joined := ""
		for _, r := range restrictions {
			joined += " " + r.(string)
		}
		if !strings.Contains(joined, "Denied private destinations") || !strings.Contains(joined, "169.254.0.0/16") {
			t.Fatalf("restrictions = %v", restrictions)
		}
	})

	t.Run("name checked as public is refused when the dial hits loopback", func(t *testing.T) {
		stubLookup(t, "192.0.2.1")
		cs := connectWith(t, policy.Options{AllowHosts: []string{"localhost"}, DenyPrivate: true}, nil)
		msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": "http://localhost:" + mustPort(t, srv.URL) + "/"})
		if !strings.Contains(msg, "denied") {
			t.Fatalf("rebinding: %q", msg)
		}
	})
}

func mustPort(t *testing.T, rawURL string) string {
	t.Helper()
	i := strings.LastIndex(rawURL, ":")
	if i < 0 {
		t.Fatal(rawURL)
	}
	return rawURL[i+1:]
}
