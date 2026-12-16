package main

import (
	"flag"
	"io"
	"slices"
	"testing"
)

func TestRemoteDNSFlags(t *testing.T) {
	for _, tc := range []struct {
		args             []string
		enabled, invalid bool
	}{
		{[]string{"--mcp"}, false, false},
		{[]string{"--mcp", "--remote-dns"}, true, false},
		{[]string{"--mcp", "--remote-dns", "--remote-dns-library", "/tmp/hook.so"}, true, false},
		{[]string{"--mcp", "--remote-dns-library", "/tmp/hook.so"}, false, true},
		{[]string{"--mcp", "--remote-dns", "--remote-dns-fallback"}, true, false},
		{[]string{"--mcp", "--remote-dns-fallback"}, false, true},
		{[]string{"--mcp", "--remote-dns", "--remote-dns-require"}, true, false},
		{[]string{"--mcp", "--remote-dns-require"}, false, true},
	} {
		fs := flag.NewFlagSet("test", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		cfg, _, err := parseFlags(fs, tc.args)
		if (err != nil) != tc.invalid || cfg.RemoteDNS != tc.enabled || (err == nil && cfg.RemoteDNSFallback != slices.Contains(tc.args, "--remote-dns-fallback")) {
			t.Fatalf("%v: cfg=%+v error=%v", tc.args, cfg, err)
		}
	}
}
