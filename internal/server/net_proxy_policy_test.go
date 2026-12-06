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

// An explicit proxy is a connection destination, so --allow-host must apply to it as well as to the URL.
func TestNetRequestHTTPProxyArgumentIsChecked(t *testing.T) {
	var direct atomic.Int32
	target := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		direct.Add(1)
		io.WriteString(w, "direct")
	}))
	defer target.Close()
	var viaProxy atomic.Int32
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		viaProxy.Add(1)
		io.WriteString(w, "via proxy")
	}))
	defer proxy.Close()
	hostPort := func(s *httptest.Server) string {
		u, _ := url.Parse(s.URL)
		return u.Host
	}

	type httpOut struct {
		Body string `json:"response_body"`
	}

	t.Run("proxy outside the allowed destinations is refused", func(t *testing.T) {
		cs := connectWith(t, policy.Options{AllowHosts: []string{hostPort(target)}}, nil)
		viaProxy.Store(0)
		msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": target.URL + "/", "proxy": proxy.URL})
		if !strings.Contains(msg, "policy:") {
			t.Fatalf("error = %q, want a policy error", msg)
		}
		if n := viaProxy.Load(); n != 0 {
			t.Fatalf("the proxy received %d request(s) although it is not allowed", n)
		}
	})

	t.Run("allowed proxy is used", func(t *testing.T) {
		cs := connectWith(t, policy.Options{AllowHosts: []string{hostPort(target), hostPort(proxy)}}, nil)
		out := testutil.Call[httpOut](t, cs, "net_request_http", map[string]any{"url": target.URL + "/", "proxy": proxy.URL})
		if out.Body != "via proxy" {
			t.Fatalf("body = %q", out.Body)
		}
	})

	t.Run("none needs no proxy permission", func(t *testing.T) {
		cs := connectWith(t, policy.Options{AllowHosts: []string{hostPort(target)}}, nil)
		out := testutil.Call[httpOut](t, cs, "net_request_http", map[string]any{"url": target.URL + "/", "proxy": "none"})
		if out.Body != "direct" {
			t.Fatalf("body = %q", out.Body)
		}
	})

	t.Run("malformed proxy is an error", func(t *testing.T) {
		cs := connectWith(t, policy.Options{AllowHosts: []string{hostPort(target)}}, nil)
		msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": target.URL + "/", "proxy": "http://%zz"})
		if msg == "" {
			t.Fatal("expected an error")
		}
	})
}
