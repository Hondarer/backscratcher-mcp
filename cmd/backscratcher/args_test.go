package main

import (
	"flag"
	"io"
	"strings"
	"testing"
)

// A positional argument stops flag parsing, so every option after it would be ignored silently
// (including restrictions such as --read-only). parseFlags must reject it.
func TestParseFlagsRejectsExtraArguments(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		bad  string
	}{
		{"value after a boolean option", []string{"--mcp", "--read-only", "true", "--allow-path", "/srv/app"}, "true"},
		{"space after a comma", []string{"--mcp", "--allow-command", "git,", "ls", "--read-only"}, "ls"},
		{"value after --mcp", []string{"--mcp", "true", "--read-only"}, "true"},
		{"value after --redact", []string{"--mcp", "--redact", "true"}, "true"},
		{"value after --no-log", []string{"--mcp", "--no-log", "true"}, "true"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
			fs.SetOutput(io.Discard)
			_, _, err := parseFlags(fs, tc.args)
			if err == nil {
				t.Fatalf("parseFlags(%q) succeeded; options after %q would be ignored", tc.args, tc.bad)
			}
			if !strings.Contains(err.Error(), tc.bad) || !strings.Contains(err.Error(), "unexpected argument") {
				t.Fatalf("err = %v, want it to name the unexpected argument %q", err, tc.bad)
			}
		})
	}
}

func TestParseFlagsAcceptsOptionsOnly(t *testing.T) {
	fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cfg, _, err := parseFlags(fs, []string{"--mcp", "--read-only", "--allow-command", "git,ls", "--allow-path=/srv/app"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.Policy.ReadOnly || len(cfg.Policy.AllowCommands) != 2 || len(cfg.Policy.AllowPaths) != 1 {
		t.Fatalf("policy = %+v", cfg.Policy)
	}
}

// The target's feature switches are --permit-<feature>, and its rules <feature>-<direction>-allow-<object>;
// the former names are unknown options.
func TestParseFlagsPermitNames(t *testing.T) {
	fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cfg, _, err := parseFlags(fs, []string{"--mcp", "--permit-proxy", "--permit-forward-local", "--permit-forward-remote", "--forward-remote-allow-port", "8000-8100"})
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.PermitProxy || !cfg.PermitForwardLocal || !cfg.PermitForwardRemote || cfg.ForwardRemoteAllowPorts == nil {
		t.Fatalf("config = %+v", cfg)
	}
	for _, old := range []string{"--client-proxy", "--allow-forward-local", "--allow-forward-remote", "--allow-forward-remote-port=8000"} {
		fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		if _, _, err := parseFlags(fs, []string{"--mcp", old}); err == nil || !strings.Contains(err.Error(), "not defined") {
			t.Errorf("%s: %v", old, err)
		}
	}
}
