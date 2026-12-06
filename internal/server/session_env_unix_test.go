//go:build !windows

package server

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestUnixSessionEnvShellsAndSourcedSetup(t *testing.T) {
	for _, shell := range []string{"sh", "bash"} {
		t.Run(shell, func(t *testing.T) {
			if _, err := exec.LookPath(shell); err != nil {
				t.Skipf("%s is not installed: %v", shell, err)
			}
			dir := t.TempDir()
			if err := os.WriteFile(filepath.Join(dir, "env.sh"), []byte("export BACKSCRATCHER_SERVER_44_SOURCED=sourced-value\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			name := "BACKSCRATCHER_SERVER_44_EXPORTED"
			command := "export " + name + "=exported-value; . ./env.sh"
			cs := connect(t)
			out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": command, "cwd": dir})
			if !out.Applied || !contains(out.Added, name) || !contains(out.Added, "BACKSCRATCHER_SERVER_44_SOURCED") {
				t.Fatalf("%s env_init = %+v", shell, out)
			}
			for key, want := range map[string]string{name: "exported-value", "BACKSCRATCHER_SERVER_44_SOURCED": "sourced-value"} {
				got := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
					"shell": shell, "command": sessionEnvPrintCommand(shell, key),
				})
				if strings.TrimSpace(got.Stdout) != want {
					t.Errorf("%s = %q, want %q", key, got.Stdout, want)
				}
			}
		})
	}
}

func TestUnixSessionEnvExcludesShellVariables(t *testing.T) {
	cs := connect(t)
	command := "export PWD=/session-env-test; export OLDPWD=/session-env-test; export SHLVL=999; export _=session-env-test"
	out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": "sh", "command": command})
	if !out.Applied {
		t.Fatalf("env_init = %+v", out)
	}
	for _, name := range []string{"PWD", "OLDPWD", "SHLVL", "_"} {
		if contains(out.Added, name) || contains(out.Changed, name) || contains(out.Removed, name) {
			t.Errorf("shell variable %s was retained: %+v", name, out)
		}
	}
}

func TestUnixPwshSessionEnvironmentWhenInstalled(t *testing.T) {
	if _, err := exec.LookPath("pwsh"); err != nil {
		t.Skipf("pwsh is not installed: %v", err)
	}
	cs := connect(t)
	name := "BACKSCRATCHER_SERVER_44_PWSH"
	out, _ := callSessionEnvInit(t, cs, map[string]any{
		"shell": "pwsh", "command": "$env:" + name + "='pwsh-value'",
	})
	if !out.Applied || !contains(out.Added, name) {
		t.Fatalf("pwsh env_init = %+v", out)
	}
	got := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": "pwsh", "command": "Write-Output $env:" + name,
	})
	if strings.TrimSpace(got.Stdout) != "pwsh-value" {
		t.Fatalf("pwsh exec_run = %+v", got)
	}
}

func TestUnixBashJapaneseAndNewlineRoundTrip(t *testing.T) {
	if _, err := exec.LookPath("bash"); err != nil {
		t.Skipf("bash is not installed: %v", err)
	}
	cs := connect(t)
	name := "BACKSCRATCHER_SERVER_44_MULTILINE"
	value := "日本語の値\n次の行"
	command := "export " + name + "=$'日本語の値\\n次の行'"
	out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": "bash", "command": command})
	if !out.Applied || !contains(out.Added, name) {
		t.Fatalf("bash env_init = %+v", out)
	}
	got := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": "bash", "command": sessionEnvPrintCommand("bash", name),
	})
	if got.Stdout != value {
		t.Fatalf("multiline Japanese value = %q, want %q", got.Stdout, value)
	}
}
