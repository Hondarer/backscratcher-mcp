package main

import (
	"flag"
	"io"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestParseFlagsInit(t *testing.T) {
	shell, other := "bash", "cmd"
	if runtime.GOOS == "windows" {
		shell, other = "cmd", "bash"
	}
	for _, tc := range []struct {
		name    string
		args    []string
		err     string
		shell   string
		command string
		timeout time.Duration // StartupInitTimeout
	}{
		{name: "none", args: []string{"--mcp"}, timeout: 60 * time.Second},
		{name: "command only uses the default shell and --timeout", args: []string{"--mcp", "--timeout", "90s", "--init-command", "call a.cmd"}, command: "call a.cmd", timeout: 90 * time.Second},
		{name: "shell and timeout", args: []string{"--mcp", "--init-shell", shell, "--init-command", "x", "--init-timeout", "2m"}, shell: shell, command: "x", timeout: 2 * time.Minute},
		{name: "timeout at --max-timeout", args: []string{"--mcp", "--init-command", "x", "--init-timeout", "10m", "--max-timeout", "10m"}, command: "x", timeout: 10 * time.Minute},
		{name: "timeout above --max-timeout", args: []string{"--mcp", "--init-command", "x", "--init-timeout", "1h", "--max-timeout", "10m"}, err: "init-timeout must be at most 10m0s (--max-timeout): 1h0m0s"},
		{name: "shell without command", args: []string{"--mcp", "--init-shell", shell}, err: "require --init-command"},
		{name: "timeout without command", args: []string{"--mcp", "--init-timeout", "1m"}, err: "require --init-command"},
		{name: "unsupported shell", args: []string{"--mcp", "--init-shell", other, "--init-command", "x"}, err: "not supported"},
		{name: "zero timeout", args: []string{"--mcp", "--init-command", "x", "--init-timeout", "0s"}, err: "must be positive"},
		{name: "negative timeout", args: []string{"--mcp", "--init-command", "x", "--init-timeout", "-1s"}, err: "must be positive"},
		{name: "invalid duration", args: []string{"--mcp", "--init-command", "x", "--init-timeout", "soon"}, err: "invalid value"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
			fs.SetOutput(io.Discard)
			cfg, _, err := parseFlags(fs, tc.args)
			if tc.err != "" {
				if err == nil || !strings.Contains(err.Error(), tc.err) {
					t.Fatalf("err = %v, want %q", err, tc.err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.InitShell != tc.shell || cfg.InitCommand != tc.command || cfg.StartupInitTimeout() != tc.timeout {
				t.Fatalf("init = %q %q %s", cfg.InitShell, cfg.InitCommand, cfg.StartupInitTimeout())
			}
		})
	}
}
