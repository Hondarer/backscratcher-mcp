package server

import (
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

var redactOpts = policy.Options{Redact: true, RedactPatterns: []string{`SECRET-[0-9]+`}, AllowHosts: []string{"127.0.0.1"}}

// The body of a failed download is part of the error text; --redact masks it there as well.
func TestRedactionAppliesToToolErrors(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		w.Write([]byte("denied for SECRET-12345 and password=hunter2"))
	}))
	defer srv.Close()
	cs := connectWith(t, redactOpts, nil)
	msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": srv.URL, "save_to": filepath.Join(t.TempDir(), "out")})
	if !strings.Contains(msg, "HTTP 403") || !strings.Contains(msg, "[REDACTED]") || strings.Contains(msg, "SECRET-12345") || strings.Contains(msg, "hunter2") {
		t.Errorf("error text: %q", msg)
	}
	// Without --redact the error is unchanged.
	open := connectWith(t, policy.Options{}, nil)
	if msg := testutil.CallErr(t, open, "net_request_http", map[string]any{"url": srv.URL, "save_to": filepath.Join(t.TempDir(), "out")}); !strings.Contains(msg, "SECRET-12345") {
		t.Errorf("error text without --redact: %q", msg)
	}
}

// A base64 response body cannot be masked, so a body that matches a redaction pattern is refused.
func TestRedactionRefusesBase64HTTPBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/octet-stream")
		if r.URL.Path == "/plain" {
			w.Write([]byte{0xff, 0xfe, 'o', 'k'})
			return
		}
		w.Write([]byte("SECRET-12345\xff"))
	}))
	defer srv.Close()
	cs := connectWith(t, redactOpts, nil)
	for _, enc := range []string{"base64", "auto"} {
		msg := testutil.CallErr(t, cs, "net_request_http", map[string]any{"url": srv.URL, "response_body_encoding": enc})
		if !strings.Contains(msg, "redaction pattern") || strings.Contains(msg, "SECRET-12345") {
			t.Errorf("response_body_encoding %s: %q", enc, msg)
		}
	}
	type httpOut struct {
		ResponseBody         string `json:"response_body"`
		ResponseBodyEncoding string `json:"response_body_encoding"`
	}
	if out := testutil.Call[httpOut](t, cs, "net_request_http", map[string]any{"url": srv.URL + "/plain", "response_body_encoding": "base64"}); out.ResponseBody == "" || out.ResponseBodyEncoding != "base64" {
		t.Errorf("base64 body without secrets: %+v", out)
	}
	// Text is masked, not refused.
	out := testutil.Call[httpOut](t, cs, "net_request_http", map[string]any{"url": srv.URL, "response_body_encoding": "text"})
	if strings.Contains(out.ResponseBody, "SECRET-12345") || !strings.Contains(out.ResponseBody, "[REDACTED]") {
		t.Errorf("text body: %q", out.ResponseBody)
	}
}

func TestRedactionRefusesBase64Exchange(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Write([]byte("SECRET-12345"))
			c.Close()
		}
	}()
	port := ln.Addr().(*net.TCPAddr).Port
	cs := connectWith(t, redactOpts, nil)
	args := map[string]any{"host": "127.0.0.1", "port": port, "received_encoding": "base64"}
	if msg := testutil.CallErr(t, cs, "net_exchange", args); !strings.Contains(msg, "redaction pattern") || strings.Contains(msg, "SECRET-12345") {
		t.Errorf("base64 exchange (port %s): %q", strconv.Itoa(port), msg)
	}
	type exchangeOut struct {
		Received string `json:"received"`
	}
	out := testutil.Call[exchangeOut](t, cs, "net_exchange", map[string]any{"host": "127.0.0.1", "port": port, "received_encoding": "text"})
	if strings.Contains(out.Received, "SECRET-12345") {
		t.Errorf("text exchange exposes the secret: %q", out.Received)
	}
}
