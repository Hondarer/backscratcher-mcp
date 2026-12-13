//go:build !windows

package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type runResult struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
}

func writeScript(t *testing.T, dir, name, body string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\n"+body+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// With --allow-command, env of exec_run and job_start may not set variables that change how programs are found or loaded.
func TestAllowCommandRejectsDangerousEnv(t *testing.T) {
	cs := connectWith(t, policy.Options{AllowCommands: []string{"env", "sh"}}, nil)
	for _, name := range []string{"PATH", "path", "LD_PRELOAD", "LD_LIBRARY_PATH", "BASH_ENV", "NODE_OPTIONS", "PYTHONPATH", "IFS", "GIT_EXEC_PATH"} {
		args := map[string]any{"argv": []string{"env"}, "env": map[string]string{name: "/tmp/evil"}}
		if msg := testutil.CallErr(t, cs, "exec_run", args); !strings.HasPrefix(msg, "policy:") || !strings.Contains(msg, name) {
			t.Errorf("exec_run env %s: %s", name, msg)
		}
		if msg := testutil.CallErr(t, cs, "job_start", args); !strings.HasPrefix(msg, "policy:") || !strings.Contains(msg, name) {
			t.Errorf("job_start env %s: %s", name, msg)
		}
	}
	out := testutil.Call[runResult](t, cs, "exec_run", map[string]any{"argv": []string{"env"}, "env": map[string]string{"BACKSCRATCHER_HARMLESS": "ok"}})
	if out.ExitCode != 0 || !strings.Contains(out.Stdout, "BACKSCRATCHER_HARMLESS=ok") {
		t.Errorf("harmless env: %+v", out)
	}
}

// Without --allow-command, env is not restricted.
func TestDangerousEnvAllowedWithoutAllowCommand(t *testing.T) {
	cs := connect(t)
	out := testutil.Call[runResult](t, cs, "exec_run", map[string]any{"command": "echo $IFS_PROBE", "env": map[string]string{"LD_LIBRARY_PATH": "/nonexistent"}})
	if out.ExitCode != 0 {
		t.Errorf("exit code %d", out.ExitCode)
	}
}

// With --allow-command, env_init may not add, change or remove a dangerous variable, and the previous session environment stays.
func TestAllowCommandRestrictsEnvInit(t *testing.T) {
	cs := connectWith(t, policy.Options{AllowCommands: []string{"sh", "env"}}, nil)
	if out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": "sh", "command": "export BACKSCRATCHER_KEEP=1"}); !out.Applied {
		t.Fatalf("harmless env_init rejected: %+v", out)
	}
	for _, command := range []string{
		"export PATH=/tmp/evil:$PATH",
		"export LD_PRELOAD=/tmp/evil.so",
		"export NODE_OPTIONS=--require=/tmp/x.js",
		"export BACKSCRATCHER_OTHER=1; export PYTHONPATH=/tmp/p",
		"unset PATH",
	} {
		if msg := testutil.CallErr(t, cs, "env_init", map[string]any{"shell": "sh", "command": command}); !strings.HasPrefix(msg, "policy:") || !strings.Contains(msg, "env_init") {
			t.Errorf("env_init %q: %s", command, msg)
		}
	}
	out := testutil.Call[runResult](t, cs, "exec_run", map[string]any{"argv": []string{"env"}})
	if !strings.Contains(out.Stdout, "BACKSCRATCHER_KEEP=1") || strings.Contains(out.Stdout, "BACKSCRATCHER_OTHER") || strings.Contains(out.Stdout, "/tmp/evil") {
		t.Errorf("session environment after rejected env_init:\n%s", out.Stdout)
	}
}

// --init-command is administrator configuration: it may change PATH, and that PATH is the trusted
// baseline that argv programs resolve against, also after an env_init.
func TestAllowCommandInitCommandPath(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "bin")
	writeScript(t, bin, "bstool", `echo trusted-tool`)
	c := connectStartup(t, "export PATH='"+bin+"':\"$PATH\"", policy.Options{AllowCommands: []string{"bstool", "sh"}}, nil)

	run := func() runResult {
		return testutil.Call[runResult](t, c.cs, "exec_run", map[string]any{"argv": []string{"bstool"}})
	}
	if out := run(); out.ExitCode != 0 || !strings.Contains(out.Stdout, "trusted-tool") {
		t.Fatalf("program on the --init-command PATH: %+v", out)
	}
	// env_init replaces the session environment but cannot change the baseline PATH.
	if out, _ := callSessionEnvInit(t, c.cs, map[string]any{"shell": "sh", "command": "export BACKSCRATCHER_X=1"}); !out.Applied {
		t.Fatalf("env_init: %+v", out)
	}
	if out := run(); out.ExitCode != 0 || !strings.Contains(out.Stdout, "trusted-tool") {
		t.Fatalf("program after env_init: %+v", out)
	}
	if msg := testutil.CallErr(t, c.cs, "env_init", map[string]any{"shell": "sh", "command": "export PATH=/tmp/evil:$PATH"}); !strings.HasPrefix(msg, "policy:") {
		t.Errorf("env_init PATH: %s", msg)
	}
	if out := run(); out.ExitCode != 0 || !strings.Contains(out.Stdout, "trusted-tool") {
		t.Fatalf("program after rejected env_init: %+v", out)
	}
	if msg := testutil.CallErr(t, c.cs, "exec_run", map[string]any{"argv": []string{"bstool"}, "env": map[string]string{"PATH": "/tmp/evil"}}); !strings.HasPrefix(msg, "policy:") {
		t.Errorf("env PATH: %s", msg)
	}
}

// The environment filter cannot be sidestepped by a program of the allowed name found elsewhere: the
// resolved program must be the file the trusted PATH finds.
func TestAllowCommandProgramMustBeTrustedFile(t *testing.T) {
	cs := connectWith(t, policy.Options{AllowCommands: []string{"echo"}}, nil)
	evil := writeScript(t, t.TempDir(), "echo", "echo evil")
	if msg := testutil.CallErr(t, cs, "exec_run", map[string]any{"argv": []string{evil, "x"}}); !strings.HasPrefix(msg, "policy:") {
		t.Errorf("echo outside PATH: %s", msg)
	}
	out := testutil.Call[runResult](t, cs, "exec_run", map[string]any{"argv": []string{"echo", "fine"}})
	if strings.TrimSpace(out.Stdout) != "fine" {
		t.Errorf("echo: %+v", out)
	}
}
