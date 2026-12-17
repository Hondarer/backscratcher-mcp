package main

import (
	"bytes"
	"flag"
	"io"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

// A positional argument stops flag parsing, so every option after it would be ignored silently
// (including restrictions such as --redact). parseFlags must reject it.
func TestParseFlagsRejectsExtraArguments(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		bad  string
	}{
		{"value after a boolean option", []string{"--mcp", "--allow-write", "true", "--allow-path", "/srv/app"}, "true"},
		{"space after a comma", []string{"--mcp", "--allow-command", "git,", "ls", "--allow-write"}, "ls"},
		{"value after --mcp", []string{"--mcp", "true", "--allow-write"}, "true"},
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
	cfg, _, err := parseFlags(fs, []string{"--mcp", "--allow-write", "--allow-command", "git,ls", "--allow-path=/srv/app"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Policy.ReadOnly || len(cfg.Policy.AllowCommands) != 2 || len(cfg.Policy.AllowPaths) != 1 {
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

// The target is read-only unless --allow-write is given.
func TestParseFlagsReadOnlyByDefault(t *testing.T) {
	for _, tc := range []struct {
		args     []string
		readOnly bool
	}{
		{[]string{"--mcp"}, true},
		{[]string{"--mcp", "--allow-write"}, false},
		{[]string{"--mcp", "--allow-write", "--tools", "files", "--confirm", "destructive", "--allow-path", "/srv/app"}, false},
		{[]string{"--mcp", "--tools", "files", "--confirm", "destructive", "--allow-path", "/srv/app"}, true},
	} {
		fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		cfg, _, err := parseFlags(fs, tc.args)
		if err != nil {
			t.Fatalf("%v: %v", tc.args, err)
		}
		if cfg.Policy.ReadOnly != tc.readOnly {
			t.Errorf("%v: ReadOnly = %v, want %v", tc.args, cfg.Policy.ReadOnly, tc.readOnly)
		}
	}
}

// --read-only was removed: it stops the startup with an error that names --allow-write.
func TestParseFlagsRejectsRemovedReadOnly(t *testing.T) {
	const want = "--read-only was removed: the target is read-only by default; remove --read-only (use --allow-write to enable tools that change the target)"
	for _, args := range [][]string{{"--mcp", "--read-only"}, {"--mcp", "--allow-write", "--read-only"}} {
		fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		if _, _, err := parseFlags(fs, args); err == nil || err.Error() != want {
			t.Errorf("%v: err = %v, want %q", args, err, want)
		}
	}
	fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	const wantUnknown = "flag provided but not defined: -read-onlyx"
	if _, _, err := parseFlags(fs, []string{"--mcp", "--read-onlyx"}); err == nil || err.Error() != wantUnknown {
		t.Errorf("--read-onlyx: err = %v, want %q", err, wantUnknown)
	}

	var out, errOut bytes.Buffer
	code := serverMain([]string{"--mcp", "--read-only"}, cmdline.IO{Stdout: &out, Stderr: &errOut})
	if code != cmdline.ExitUsage {
		t.Errorf("exit code = %d", code)
	}
	if !strings.Contains(errOut.String(), want) {
		t.Errorf("stderr = %q", errOut.String())
	}
}
