//go:build windows

package server

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestWindowsCmdBatchSetlocalAndCallFailure(t *testing.T) {
	dir := t.TempDir()
	batch := filepath.Join(dir, "setup-local.cmd")
	content := "@echo off\r\nsetlocal\r\nset \"BACKSCRATCHER_SERVER_44_BATCH=local\"\r\nset \"BACKSCRATCHER_SERVER_44_BATCH=%BACKSCRATCHER_SERVER_44_BATCH%-computed\"\r\nendlocal & set \"BACKSCRATCHER_SERVER_44_BATCH=%BACKSCRATCHER_SERVER_44_BATCH%\"\r\n"
	if err := os.WriteFile(batch, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	cs := connect(t)
	out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": "cmd", "command": `call "` + batch + `"`})
	if !out.Applied || !contains(out.Added, "BACKSCRATCHER_SERVER_44_BATCH") {
		t.Fatalf("batch env_init = %+v", out)
	}
	got := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": "cmd", "command": "echo %BACKSCRATCHER_SERVER_44_BATCH%",
	})
	if strings.TrimSpace(got.Stdout) != "local-computed" {
		t.Fatalf("endlocal & set value = %q", got.Stdout)
	}

	fail := filepath.Join(dir, "failure.cmd")
	if err := os.WriteFile(fail, []byte("@echo off\r\nexit /b 1\r\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	failed, _ := callSessionEnvInit(t, cs, map[string]any{"shell": "cmd", "command": `call "` + fail + `"`})
	if failed.Applied || failed.Reason != "exit_code" || failed.ExitCode != 1 {
		t.Fatalf("call failure = %+v", failed)
	}
	got = testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": "cmd", "command": "echo %BACKSCRATCHER_SERVER_44_BATCH%",
	})
	if strings.TrimSpace(got.Stdout) != "local-computed" {
		t.Fatalf("failed batch changed previous session environment: %q", got.Stdout)
	}
}

func TestWindowsSessionEnvPathCaseAndHiddenVariables(t *testing.T) {
	originalPath := os.Getenv("PATH")
	t.Setenv("Path", originalPath)
	cs := connect(t)
	marker := "BACKSCRATCHER_SERVER_44_PATH_CASE"
	out, _ := callSessionEnvInit(t, cs, map[string]any{
		"shell": "cmd", "command": `set "PATH=%PATH%;` + marker + `"`,
	})
	if !out.Applied {
		t.Fatalf("PATH case env_init = %+v", out)
	}
	if !contains(out.Changed, "PATH") && !contains(out.Changed, "Path") {
		t.Fatalf("PATH casing change not reported as a change: %+v", out)
	}
	for _, names := range [][]string{out.Added, out.Changed, out.Removed} {
		for _, name := range names {
			if strings.HasPrefix(name, "=") {
				t.Errorf("hidden environment variable was retained: %q", name)
			}
		}
	}
}

func TestWindowsPowerShellExclusionsAndRoundTrip(t *testing.T) {
	t.Run("powershell", func(t *testing.T) {
		if _, err := exec.LookPath("powershell.exe"); err != nil {
			t.Skipf("Windows PowerShell 5.1 is not installed: %v", err)
		}
		windowsPowerShellRoundTrip(t, "powershell")
	})
	t.Run("pwsh", func(t *testing.T) {
		if _, err := exec.LookPath("pwsh.exe"); err != nil {
			t.Skipf("pwsh is not installed: %v", err)
		}
		windowsPowerShellRoundTrip(t, "pwsh")
	})
}

func windowsPowerShellRoundTrip(t *testing.T, shell string) {
	t.Helper()
	cs := connect(t)
	name := "BACKSCRATCHER_SERVER_44_JAPANESE"
	value := "日本語の値"
	command := "$env:" + name + "='" + value + "'; $env:PSModulePath='excluded-module-path'; $env:PSExecutionPolicyPreference='excluded-policy'"
	out, raw := callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": command})
	if !out.Applied || !contains(out.Added, name) || contains(out.Added, "PSModulePath") || contains(out.Changed, "PSModulePath") || contains(out.Added, "PSExecutionPolicyPreference") || contains(out.Changed, "PSExecutionPolicyPreference") {
		t.Fatalf("%s env_init = %+v", shell, out)
	}
	if strings.Contains(raw, value) {
		t.Fatalf("%s env_init response contains the environment value: %s", shell, raw)
	}
	got := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": shell, "command": "Write-Output $env:" + name,
	})
	if strings.TrimSpace(got.Stdout) != value {
		t.Fatalf("%s Japanese round-trip = %+v", shell, got)
	}
}

func TestWindowsConPTYJobGetsSessionEnvironment(t *testing.T) {
	cs := connect(t)
	shell := "powershell"
	name := "BACKSCRATCHER_SERVER_44_CONPTY"
	out, _ := callSessionEnvInit(t, cs, map[string]any{
		"shell": shell, "command": "$env:" + name + "='conpty-value'",
	})
	if !out.Applied {
		t.Fatalf("env_init = %+v", out)
	}
	job := testutil.Call[struct {
		ID string `json:"id"`
	}](t, cs, "job_start", map[string]any{
		"shell": shell, "command": "Write-Output $env:" + name, "pty": true,
	})
	read := testutil.Call[struct {
		Output string `json:"output"`
		Status struct {
			Running  bool `json:"running"`
			ExitCode *int `json:"exit_code"`
		} `json:"status"`
	}](t, cs, "job_read", map[string]any{"id": job.ID, "wait_sec": 10, "until": "conpty-value"})
	if !strings.Contains(read.Output, "conpty-value") {
		raw := testutil.Call[struct {
			Output string `json:"output"`
		}](t, cs, "job_read", map[string]any{"id": job.ID, "raw": true})
		t.Fatalf("ConPTY output = %q; raw=%q status=%+v", read.Output, raw.Output, read.Status)
	}
}

func TestWindowsNoopSetupsHaveEmptyDiff(t *testing.T) {
	for _, tc := range []struct {
		shell, command string
	}{
		{shell: "cmd", command: "ver >nul"},
		{shell: "powershell", command: "$null"},
	} {
		t.Run(tc.shell, func(t *testing.T) {
			cs := connect(t)
			out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": tc.shell, "command": tc.command})
			if !out.Applied || len(out.Added) != 0 || len(out.Changed) != 0 || len(out.Removed) != 0 {
				t.Fatalf("%s no-op env_init = %+v", tc.shell, out)
			}
		})
	}
	t.Run("pwsh", func(t *testing.T) {
		if _, err := exec.LookPath("pwsh.exe"); err != nil {
			t.Skipf("pwsh is not installed: %v", err)
		}
		cs := connect(t)
		out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": "pwsh", "command": "$null"})
		if !out.Applied || len(out.Added) != 0 || len(out.Changed) != 0 || len(out.Removed) != 0 {
			t.Fatalf("pwsh no-op env_init = %+v", out)
		}
	})
}
