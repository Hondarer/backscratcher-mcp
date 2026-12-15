package tools

import (
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestNetRequestHTTPAutoLimits(t *testing.T) {
	d := tlsTestDeps()
	d.Cfg.MaxOutputBytes = 4096
	budget := d.base64Budget() // 3072: larger than this and smaller than 4096 is the interesting band
	size := budget + 500
	text := strings.Repeat("a", size)
	bin := strings.Repeat("\xff\x00", size/2)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/text":
			w.Header().Set("Content-Type", "text/plain")
			w.Write([]byte(text))
		case "/big":
			w.Header().Set("Content-Type", "text/plain")
			w.Write([]byte(strings.Repeat("b", 3*4096)))
		default:
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Write([]byte(bin))
		}
	}))
	defer srv.Close()
	get := func(path string, max int) NetRequestHTTPOutput {
		t.Helper()
		_, out, err := d.netRequestHTTP(context.Background(), nil, NetRequestHTTPInput{URL: srv.URL + path, MaxBytes: max})
		if err != nil {
			t.Fatal(err)
		}
		return out
	}

	out := get("/text", 0)
	if out.ResponseBodyEncoding != "text" || out.ResponseBody != text || out.ResponseBodyTruncated {
		t.Errorf("text between the base64 budget and the output limit: enc=%s len=%d truncated=%v", out.ResponseBodyEncoding, len(out.ResponseBody), out.ResponseBodyTruncated)
	}
	out = get("/big", 0)
	if out.ResponseBodyEncoding != "text" || len(out.ResponseBody) != 4096 || !out.ResponseBodyTruncated {
		t.Errorf("text over the output limit: enc=%s len=%d truncated=%v", out.ResponseBodyEncoding, len(out.ResponseBody), out.ResponseBodyTruncated)
	}
	out = get("/bin", 0)
	raw, err := base64.StdEncoding.DecodeString(out.ResponseBody)
	if err != nil || out.ResponseBodyEncoding != "base64" || len(raw) != budget || !out.ResponseBodyTruncated {
		t.Errorf("binary: enc=%s raw=%d (err %v) truncated=%v, want base64 cut at %d", out.ResponseBodyEncoding, len(raw), err, out.ResponseBodyTruncated, budget)
	}
	if len(out.ResponseBody) > d.Cfg.MaxOutputBytes {
		t.Errorf("base64 output %d exceeds the output limit", len(out.ResponseBody))
	}
	out = get("/bin", 100)
	raw, _ = base64.StdEncoding.DecodeString(out.ResponseBody)
	if len(raw) != 100 || !out.ResponseBodyTruncated {
		t.Errorf("binary with max_bytes: raw=%d truncated=%v", len(raw), out.ResponseBodyTruncated)
	}
}

func TestNetRequestHTTPHeadersMulti(t *testing.T) {
	d := tlsTestDeps()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("Set-Cookie", "a=1; Expires=Wed, 21 Oct 2026 07:28:00 GMT")
		w.Header().Add("Set-Cookie", "b=2")
		w.Header().Set("X-Single", "one")
		w.Write([]byte("ok"))
	}))
	defer srv.Close()
	_, out, err := d.netRequestHTTP(context.Background(), nil, NetRequestHTTPInput{URL: srv.URL})
	if err != nil {
		t.Fatal(err)
	}
	got := out.HeadersMulti["Set-Cookie"]
	if len(got) != 2 || got[0] != "a=1; Expires=Wed, 21 Oct 2026 07:28:00 GMT" || got[1] != "b=2" {
		t.Errorf("headers_multi Set-Cookie = %q", got)
	}
	if _, ok := out.HeadersMulti["X-Single"]; ok || len(out.HeadersMulti) != 1 {
		t.Errorf("headers_multi = %v, want only Set-Cookie", out.HeadersMulti)
	}
	if out.Headers["Set-Cookie"] != got[0]+", "+got[1] || out.Headers["X-Single"] != "one" {
		t.Errorf("headers = %v", out.Headers)
	}
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {}))
	defer srv2.Close()
	_, out, err = d.netRequestHTTP(context.Background(), nil, NetRequestHTTPInput{URL: srv2.URL})
	if err != nil || out.HeadersMulti != nil {
		t.Errorf("no multi-valued header: headers_multi = %v, err %v", out.HeadersMulti, err)
	}
}
