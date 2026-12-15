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
