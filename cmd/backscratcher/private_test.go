package main

import (
	"flag"
	"io"
	"testing"
)

func TestDenyPrivateFlag(t *testing.T) {
	fs := flag.NewFlagSet("test", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cfg, _, err := parseFlags(fs, []string{"--mcp"})
	if err != nil || cfg.Policy.DenyPrivate {
		t.Fatalf("default: %+v %v", cfg.Policy, err)
	}
	fs = flag.NewFlagSet("test", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cfg, _, err = parseFlags(fs, []string{"--mcp", "--deny-private"})
	if err != nil || !cfg.Policy.DenyPrivate {
		t.Fatalf("flag: %+v %v", cfg.Policy, err)
	}
}
