package server

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type sessionEnvInitResult struct {
	ExitCode  int      `json:"exit_code"`
	Stdout    string   `json:"stdout"`
	Stderr    string   `json:"stderr"`
	TimedOut  bool     `json:"timed_out"`
	Cancelled bool     `json:"cancelled"`
	Applied   bool     `json:"applied"`
	Reason    string   `json:"reason"`
	Message   string   `json:"message"`
	Added     []string `json:"added"`
	Changed   []string `json:"changed"`
	Removed   []string `json:"removed"`
}

type sessionEnvExecResult struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

func TestSessionEnvExecAndJobs(t *testing.T) {
	cs := connect(t)
	shell := sessionEnvShell()
	name, value := "BACKSCRATCHER_SERVER_44_VALUE", "session-value-44"
	out, raw := callSessionEnvInit(t, cs, map[string]any{
		"shell": shell, "command": sessionEnvSetCommand(shell, name, value),
	})
	if !out.Applied || out.Reason != "" || !contains(out.Added, name) {
		t.Fatalf("env_init = %+v", out)
	}
	if strings.Contains(raw, value) || !strings.Contains(raw, name) {
		t.Fatalf("env_init response must contain the name but not its value: %s", raw)
	}

	command := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": shell, "command": sessionEnvPrintCommand(shell, name),
	})
	if command.ExitCode != 0 || strings.TrimSpace(command.Stdout) != value {
		t.Fatalf("exec_run command = %+v", command)
	}
	argv := sessionEnvArgvPrint(name)
	argvResult := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{"argv": argv})
	if argvResult.ExitCode != 0 || strings.TrimSpace(argvResult.Stdout) != value {
		t.Fatalf("exec_run argv = %+v", argvResult)
	}

	for _, pty := range []bool{false, true} {
		started := testutil.Call[struct {
			ID string `json:"id"`
		}](t, cs, "job_start", map[string]any{
			"shell": shell, "command": sessionEnvPrintCommand(shell, name), "pty": pty,
		})
		read := testutil.Call[struct {
			Output string `json:"output"`
		}](t, cs, "job_read", map[string]any{"id": started.ID, "wait_sec": 10})
		if !strings.Contains(read.Output, value) {
			t.Fatalf("job_start pty=%t output = %q", pty, read.Output)
		}
	}
}

func TestSessionEnvReplacementRemovalAndCallEnv(t *testing.T) {
	name := "BACKSCRATCHER_SERVER_44_REMOVE"
	t.Setenv(name, "original-before-server")
	cs := connect(t)
	shell := sessionEnvShell()
	setup := sessionEnvUnsetCommand(shell, name)
	out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": setup})
	if !out.Applied || !contains(out.Removed, name) {
		t.Fatalf("removal env_init = %+v", out)
	}
	removed := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": shell, "command": sessionEnvPrintCommand(shell, name),
	})
	if strings.TrimSpace(removed.Stdout) != "" {
		t.Fatalf("removed variable remains visible: %q", removed.Stdout)
	}

	pathMarker := filepath.Join(t.TempDir(), "backscratcher-env-path-44")
	pathSetup := sessionEnvPrependPathCommand(shell, pathMarker)
	first, _ := callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": pathSetup})
	if !first.Applied {
		t.Fatalf("first PATH init = %+v", first)
	}
	firstPath := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": shell, "command": sessionEnvPathCommand(shell),
	})
	second, _ := callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": pathSetup})
	if !second.Applied {
		t.Fatalf("second PATH init = %+v", second)
	}
	secondPath := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": shell, "command": sessionEnvPathCommand(shell),
	})
	if firstPath.Stdout != secondPath.Stdout || strings.Count(firstPath.Stdout, pathMarker) != 1 {
		t.Fatalf("PATH grew across replacement: first=%q second=%q", firstPath.Stdout, secondPath.Stdout)
	}

	callName := "BACKSCRATCHER_SERVER_44_CALL_OVERRIDE"
	init, _ := callSessionEnvInit(t, cs, map[string]any{
		"shell": shell, "command": sessionEnvSetCommand(shell, callName, "session-value"),
	})
	if !init.Applied {
		t.Fatalf("call env setup = %+v", init)
	}
	call := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": shell, "command": sessionEnvPrintCommand(shell, callName),
		"env": map[string]string{callName: "call-value"},
	})
	if strings.TrimSpace(call.Stdout) != "call-value" {
		t.Fatalf("call env did not override session env: %+v", call)
	}
}

func TestSessionEnvArgvResolvesFromSessionPath(t *testing.T) {
	dir := t.TempDir()
	name := "backscratcher-env-child-44"
	argv := []string{name}
	if runtime.GOOS == "windows" {
		name += ".exe"
		src := filepath.Join(os.Getenv("SystemRoot"), "System32", "cmd.exe")
		data, err := os.ReadFile(src)
		if err != nil {
			t.Skipf("cannot read cmd.exe to prepare a PATH-only test executable: %v", err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), data, 0o700); err != nil {
			t.Fatal(err)
		}
		argv = []string{name, "/d", "/c", "echo %BACKSCRATCHER_SERVER_44_PATH_ONLY%"}
	} else {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("#!/bin/sh\nprintf '%s' \"$BACKSCRATCHER_SERVER_44_PATH_ONLY\"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(filepath.Join(dir, name), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	cs := connect(t)
	shell := sessionEnvShell()
	setup := sessionEnvPrependPathCommand(shell, dir) + sessionEnvCommandSeparator(shell) +
		sessionEnvSetCommand(shell, "BACKSCRATCHER_SERVER_44_PATH_ONLY", "path-only-value")
	out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": setup})
	if !out.Applied {
		t.Fatalf("env_init = %+v", out)
	}
	got := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{"argv": argv})
	if got.ExitCode != 0 || strings.TrimSpace(got.Stdout) != "path-only-value" {
		t.Fatalf("argv from session PATH = %+v", got)
	}
}

func TestSessionEnvFailuresPreserveSnapshotAndCleanCaptureDirs(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TMPDIR", root)
	t.Setenv("TMP", root)
	t.Setenv("TEMP", root)
	cs := connect(t)
	shell := sessionEnvShell()
	name := "BACKSCRATCHER_SERVER_44_FAILURE_BASE"
	initial, _ := callSessionEnvInit(t, cs, map[string]any{
		"shell": shell, "command": sessionEnvSetCommand(shell, name, "stable-value"),
	})
	if !initial.Applied {
		t.Fatalf("initial setup = %+v", initial)
	}

	failed, _ := callSessionEnvInit(t, cs, map[string]any{
		"shell": shell, "command": sessionEnvFailCommand(shell),
	})
	if failed.Applied || failed.Reason != "exit_code" || failed.ExitCode != 7 || !strings.Contains(failed.Stdout, "failure-output") || !strings.Contains(failed.Stderr, "failure-error") {
		t.Fatalf("non-zero env_init = %+v", failed)
	}
	assertSessionEnvValue(t, cs, shell, name, "stable-value")

	earlyExit, _ := callSessionEnvInit(t, cs, map[string]any{
		"shell": shell, "command": sessionEnvEarlyExitCommand(shell),
	})
	if earlyExit.Applied || earlyExit.Reason != "capture_failed" || earlyExit.ExitCode != 0 {
		t.Fatalf("early exit env_init = %+v", earlyExit)
	}
	assertSessionEnvValue(t, cs, shell, name, "stable-value")

	timedOut, _ := callSessionEnvInit(t, cs, map[string]any{
		// The capture before the setup starts the test binary, which takes over a second under -race,
		// so leave the setup time to print before the timeout (the setup itself sleeps for 30 s).
		"shell": shell, "command": sessionEnvSleepCommand(shell), "timeout_sec": 15,
	})
	if timedOut.Applied || timedOut.Reason != "timed_out" || !timedOut.TimedOut || !strings.Contains(timedOut.Stdout, "timeout-output") || !strings.Contains(timedOut.Stderr, "timeout-error") {
		t.Fatalf("timeout env_init = %+v", timedOut)
	}
	assertNoSessionEnvCaptureDirs(t, root)
	assertSessionEnvValue(t, cs, shell, name, "stable-value")

	ctx, cancel := context.WithCancel(context.Background())
	result := make(chan struct {
		res *mcp.CallToolResult
		err error
	}, 1)
	go func() {
		res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "env_init", Arguments: map[string]any{
			"shell": shell, "command": sessionEnvSleepCommand(shell),
		}})
		result <- struct {
			res *mcp.CallToolResult
			err error
		}{res, err}
	}()
	// Cancel once the setup command is running (its capture directory exists).
	testutil.WaitFor(t, 20*time.Second, "env_init did not create its capture directory", func() bool {
		return sessionEnvCaptureDirExists(root)
	})
	cancel()
	select {
	case got := <-result:
		if got.err == nil && got.res != nil && !got.res.IsError {
			t.Fatalf("cancelled env_init unexpectedly succeeded: %+v", got.res.StructuredContent)
		}
	case <-time.After(20 * time.Second):
		// The setup command sleeps for 30 s, so only a cancel that took effect returns earlier.
		t.Fatal("cancelled env_init did not return within 20s (the setup command sleeps for 30s)")
	}
	assertNoSessionEnvCaptureDirs(t, root)
	assertSessionEnvValue(t, cs, shell, name, "stable-value")
}

func TestSessionEnvClearAndInfo(t *testing.T) {
	cs := connect(t)
	init, _ := callSessionEnvInit(t, cs, map[string]any{
		"shell": sessionEnvShell(), "command": sessionEnvSetCommand(sessionEnvShell(), "BACKSCRATCHER_SERVER_44_INFO", "info-value"),
	})
	if !init.Applied {
		t.Fatalf("env_init = %+v", init)
	}
	info := testutil.Call[struct {
		SessionEnv *struct {
			Initialized   bool     `json:"initialized"`
			Shell         string   `json:"shell"`
			InitializedAt string   `json:"initialized_at"`
			Added         []string `json:"added"`
		} `json:"session_env"`
	}](t, cs, "sys_get_info", nil)
	if info.SessionEnv == nil || !info.SessionEnv.Initialized || info.SessionEnv.Shell != sessionEnvShell() || info.SessionEnv.InitializedAt == "" || !contains(info.SessionEnv.Added, "BACKSCRATCHER_SERVER_44_INFO") {
		t.Fatalf("sys_get_info session_env = %+v", info.SessionEnv)
	}
	cleared := testutil.Call[struct {
		Cleared   bool `json:"cleared"`
		Variables int  `json:"variables"`
	}](t, cs, "env_clear", nil)
	if !cleared.Cleared || cleared.Variables != 1 {
		t.Fatalf("env_clear = %+v", cleared)
	}
	infoAfter := testutil.Call[struct {
		SessionEnv *struct {
			Initialized bool `json:"initialized"`
		} `json:"session_env"`
	}](t, cs, "sys_get_info", nil)
	if infoAfter.SessionEnv == nil || infoAfter.SessionEnv.Initialized {
		t.Fatalf("sys_get_info after clear = %+v", infoAfter.SessionEnv)
	}
}

func TestSessionEnvInitializationLockAndRunningProcessSnapshot(t *testing.T) {
	cs := connect(t)
	shell := sessionEnvShell()
	name := "BACKSCRATCHER_SERVER_44_OLD"
	init, _ := callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": sessionEnvSetCommand(shell, name, "old-value")})
	if !init.Applied {
		t.Fatalf("initial env_init = %+v", init)
	}

	marker := filepath.Join(t.TempDir(), "init-started")
	release := sessionEnvGate(t)
	firstArgs := map[string]any{"shell": shell, "command": sessionEnvSlowSetup(shell, marker, release)}
	firstDone := make(chan struct {
		out sessionEnvInitResult
		err error
	}, 1)
	go func() {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "env_init", Arguments: firstArgs})
		var out sessionEnvInitResult
		if err == nil && res != nil && res.StructuredContent != nil {
			b, _ := json.Marshal(res.StructuredContent)
			_ = json.Unmarshal(b, &out)
		}
		firstDone <- struct {
			out sessionEnvInitResult
			err error
		}{out, err}
	}()
	if !waitForSessionEnvFile(marker, 7*time.Second) {
		t.Fatal("first env_init did not start")
	}

	start := time.Now()
	commandDuringInit := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": shell, "command": sessionEnvPrintCommand(shell, name),
	})
	// The first env_init is held at the gate, so an exec_run that waited for it could not have returned
	// before the safety limit of the setup command (about 20 s).
	if strings.TrimSpace(commandDuringInit.Stdout) != "old-value" || time.Since(start) > 10*time.Second {
		t.Fatalf("exec_run waited for env_init or saw wrong snapshot: %+v after %s (the first env_init is still held)", commandDuringInit, time.Since(start))
	}
	select {
	case got := <-firstDone:
		t.Fatalf("the first env_init finished (%+v, %v) while the gate was closed", got.out, got.err)
	default:
	}

	secondStarted := time.Now()
	secondDone := make(chan struct {
		out sessionEnvInitResult
		err error
	}, 1)
	go func() {
		res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "env_init", Arguments: map[string]any{
			"shell": shell, "command": sessionEnvSetCommand(shell, "BACKSCRATCHER_SERVER_44_SECOND", "second-value"),
		}})
		var out sessionEnvInitResult
		if err == nil && res != nil && res.StructuredContent != nil {
			b, _ := json.Marshal(res.StructuredContent)
			_ = json.Unmarshal(b, &out)
		}
		secondDone <- struct {
			out sessionEnvInitResult
			err error
		}{out, err}
	}()
	// The second env_init must wait for the first: it does not finish while the gate is closed.
	select {
	case got := <-secondDone:
		t.Fatalf("second env_init finished (%+v, %v) after %s while the first was held", got.out, got.err, time.Since(secondStarted))
	case <-time.After(500 * time.Millisecond):
	}
	openSessionEnvGate(t, release)
	select {
	case got := <-firstDone:
		if got.err != nil || !got.out.Applied {
			t.Fatalf("first env_init = %+v, %v", got.out, got.err)
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("first env_init did not finish within 30s after the gate opened (%s since the second began)", time.Since(secondStarted))
	}
	select {
	case got := <-secondDone:
		if got.err != nil || !got.out.Applied {
			t.Fatalf("second env_init = %+v, %v", got.out, got.err)
		}
	case <-time.After(30 * time.Second):
		t.Fatalf("second env_init did not finish within 30s after the first (%s since it began)", time.Since(secondStarted))
	}
	assertSessionEnvValue(t, cs, shell, "BACKSCRATCHER_SERVER_44_SECOND", "second-value")
	assertSessionEnvValue(t, cs, shell, name, "")

	oldName := "BACKSCRATCHER_SERVER_44_JOB_SNAPSHOT"
	init, _ = callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": sessionEnvSetCommand(shell, oldName, "job-old-value")})
	if !init.Applied {
		t.Fatalf("job setup = %+v", init)
	}
	job := testutil.Call[struct {
		ID string `json:"id"`
	}](t, cs, "job_start", map[string]any{"shell": shell, "command": sessionEnvDelayedPrintCommand(shell, oldName)})
	init, _ = callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": sessionEnvSetCommand(shell, oldName, "job-new-value")})
	if !init.Applied {
		t.Fatalf("later env_init = %+v", init)
	}
	read := testutil.Call[struct {
		Output string `json:"output"`
	}](t, cs, "job_read", map[string]any{"id": job.ID, "wait_sec": 8})
	if !strings.Contains(read.Output, "job-old-value") || strings.Contains(read.Output, "job-new-value") {
		t.Fatalf("running job's environment changed: %q", read.Output)
	}
}

func callSessionEnvInit(t *testing.T, cs *mcp.ClientSession, args map[string]any) (sessionEnvInitResult, string) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "env_init", Arguments: args})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("env_init returned error: %s", testutil.Text(res))
	}
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		t.Fatal(err)
	}
	var out sessionEnvInitResult
	if err := json.Unmarshal(b, &out); err != nil {
		t.Fatal(err)
	}
	return out, string(b)
}

func sessionEnvShell() string {
	if runtime.GOOS == "windows" {
		return "cmd"
	}
	return "sh"
}

func sessionEnvSetCommand(shell, name, value string) string {
	switch shell {
	case "cmd":
		return fmt.Sprintf(`set "%s=%s"`, name, value)
	case "powershell", "pwsh":
		return fmt.Sprintf("$env:%s='%s'", name, strings.ReplaceAll(value, "'", "''"))
	default:
		return fmt.Sprintf("export %s='%s'", name, strings.ReplaceAll(value, "'", "'\\''"))
	}
}

func sessionEnvPrintCommand(shell, name string) string {
	switch shell {
	case "cmd":
		return "if defined " + name + " echo %" + name + "%"
	case "powershell", "pwsh":
		return "Write-Output $env:" + name
	default:
		return `printf '%s' "$` + name + `"`
	}
}

func sessionEnvArgvPrint(name string) []string {
	if runtime.GOOS == "windows" {
		return []string{"cmd.exe", "/d", "/c", "echo %" + name + "%"}
	}
	return []string{"sh", "-c", `printf '%s' "$` + name + `"`}
}

func sessionEnvUnsetCommand(shell, name string) string {
	switch shell {
	case "cmd":
		return fmt.Sprintf(`set "%s="`, name)
	case "powershell", "pwsh":
		return "$env:" + name + "=$null"
	default:
		return "unset " + name
	}
}

func sessionEnvPrependPathCommand(shell, dir string) string {
	switch shell {
	case "cmd":
		return `set "PATH=` + dir + `;%PATH%"`
	case "powershell", "pwsh":
		return `$env:PATH='` + strings.ReplaceAll(dir, "'", "''") + `;' + $env:PATH`
	default:
		return `export PATH='` + strings.ReplaceAll(dir, "'", `'\''`) + `':"$PATH"`
	}
}

func sessionEnvPathCommand(shell string) string {
	return sessionEnvPrintCommand(shell, "PATH")
}

func sessionEnvCommandSeparator(shell string) string {
	if shell == "cmd" {
		return " & "
	}
	return "; "
}

func sessionEnvFailCommand(shell string) string {
	if shell == "cmd" {
		return "echo failure-output & echo failure-error 1>&2 & exit /b 7"
	}
	return "printf failure-output; printf failure-error >&2; exit 7"
}

func sessionEnvEarlyExitCommand(shell string) string {
	if shell == "cmd" {
		return "exit /b 0"
	}
	return "exit 0"
}

func sessionEnvSleepCommand(shell string) string {
	if shell == "cmd" {
		return "echo timeout-output & echo timeout-error 1>&2 & ping -n 30 127.0.0.1 >nul"
	}
	return "printf timeout-output; printf timeout-error >&2; sleep 30"
}

// sessionEnvGate returns the path of a release file for sessionEnvSlowSetup and creates it when the
// test ends, so that no setup command is left waiting.
func sessionEnvGate(t *testing.T) string {
	t.Helper()
	release := filepath.Join(t.TempDir(), "release")
	t.Cleanup(func() { os.WriteFile(release, nil, 0o600) })
	return release
}

// sessionEnvSlowSetup writes marker, then waits until the file release exists (the test opens the
// gate with openSessionEnvGate) or until a safety limit of about 20 s passes, and then sets a variable.
// The test decides how long the setup runs, so a slow machine cannot end it early.
func sessionEnvSlowSetup(shell, marker, release string) string {
	if shell == "cmd" {
		return `echo started > "` + marker + `" & for /l %i in (1,1,20) do @if not exist "` + release + `" ping -n 2 127.0.0.1 >nul & set "BACKSCRATCHER_SERVER_44_SLOW=first-value"`
	}
	return `printf started > '` + marker + `'; i=0; while [ ! -e '` + release + `' ] && [ $i -lt 400 ]; do i=$((i+1)); sleep 0.05; done; export BACKSCRATCHER_SERVER_44_SLOW=first-value`
}

func openSessionEnvGate(t *testing.T, release string) {
	t.Helper()
	if err := os.WriteFile(release, nil, 0o600); err != nil {
		t.Fatal(err)
	}
}

func sessionEnvDelayedPrintCommand(shell, name string) string {
	if shell == "cmd" {
		return "ping -n 3 127.0.0.1 >nul & echo %" + name + "%"
	}
	return `sleep 1; printf '%s' "$` + name + `"`
}

func assertSessionEnvValue(t *testing.T, cs *mcp.ClientSession, shell, name, want string) {
	t.Helper()
	out := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": shell, "command": sessionEnvPrintCommand(shell, name),
	})
	if got := strings.TrimSpace(out.Stdout); got != want {
		t.Fatalf("%s = %q, want %q (result %+v)", name, got, want, out)
	}
}

func sessionEnvCaptureDirExists(root string) bool {
	entries, _ := os.ReadDir(root)
	for _, entry := range entries {
		if strings.HasPrefix(entry.Name(), "backscratcher-envcapture-") {
			return true
		}
	}
	return false
}

func assertNoSessionEnvCaptureDirs(t *testing.T, root string) {
	t.Helper()
	if _, err := os.ReadDir(root); err != nil {
		t.Fatal(err)
	}
	testutil.WaitFor(t, 15*time.Second, "capture directory remains under "+root, func() bool {
		return !sessionEnvCaptureDirExists(root)
	})
}

func waitForSessionEnvFile(path string, timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if _, err := os.Stat(path); err == nil {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

func contains(names []string, name string) bool {
	for _, candidate := range names {
		if candidate == name {
			return true
		}
	}
	return false
}
