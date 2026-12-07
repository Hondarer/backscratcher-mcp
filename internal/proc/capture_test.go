package proc

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
)

func TestWrapCapture(t *testing.T) {
	cases := []struct {
		shell string
		want  string
	}{
		{"cmd", `"%BACKSCRATCHER_ENV_CAPTURE_EXE%" __capture-env-before && C && "%BACKSCRATCHER_ENV_CAPTURE_EXE%" __capture-env`},
		{"powershell", "& $env:BACKSCRATCHER_ENV_CAPTURE_EXE __capture-env-before; if (-not $?) { exit 1 }\nC\n" +
			"$backscratcherInitOk = $?; $backscratcherInitCode = $LASTEXITCODE\n" +
			"if (-not $backscratcherInitOk) { if ($backscratcherInitCode) { exit $backscratcherInitCode }; exit 1 }\n" +
			"& $env:BACKSCRATCHER_ENV_CAPTURE_EXE __capture-env"},
		{"pwsh", "& $env:BACKSCRATCHER_ENV_CAPTURE_EXE __capture-env-before; if (-not $?) { exit 1 }\nC\n" +
			"$backscratcherInitOk = $?; $backscratcherInitCode = $LASTEXITCODE\n" +
			"if (-not $backscratcherInitOk) { if ($backscratcherInitCode) { exit $backscratcherInitCode }; exit 1 }\n" +
			"& $env:BACKSCRATCHER_ENV_CAPTURE_EXE __capture-env"},
		{"sh", `"$BACKSCRATCHER_ENV_CAPTURE_EXE" __capture-env-before || exit 1` + "\nC\n" +
			`__backscratcher_status=$?; if [ "$__backscratcher_status" -ne 0 ]; then exit "$__backscratcher_status"; fi; "$BACKSCRATCHER_ENV_CAPTURE_EXE" __capture-env`},
		{"bash", `"$BACKSCRATCHER_ENV_CAPTURE_EXE" __capture-env-before || exit 1` + "\nC\n" +
			`__backscratcher_status=$?; if [ "$__backscratcher_status" -ne 0 ]; then exit "$__backscratcher_status"; fi; "$BACKSCRATCHER_ENV_CAPTURE_EXE" __capture-env`},
	}
	for _, tc := range cases {
		t.Run(tc.shell, func(t *testing.T) {
			got, err := WrapCapture(tc.shell, "C")
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Fatalf("WrapCapture() = %q, want %q", got, tc.want)
			}
		})
	}
	if got, err := WrapCapture("unsupported", "C"); err == nil || got != "" {
		t.Fatalf("unsupported shell result = (%q, %v)", got, err)
	}
	for _, shell := range []string{"cmd", "powershell", "pwsh", "sh", "bash"} {
		got, err := WrapCapture(shell, "rem comment")
		if err != nil {
			t.Fatal(err)
		}
		if (shell == "powershell" || shell == "pwsh" || shell == "sh" || shell == "bash") != strings.Contains(got, "\n") {
			t.Errorf("%s comment wrap = %q", shell, got)
		}
	}
}

func TestBeforeCaptureFailureSkipsSetup(t *testing.T) {
	for _, shell := range availableCaptureShells(t) {
		shell := shell
		t.Run(shell, func(t *testing.T) {
			capture, err := sessionenv.Prepare()
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := capture.Cleanup(); err != nil {
					t.Errorf("cleanup capture: %v", err)
				}
			})
			beforePath := filepath.Join(capture.Dir, "before.json")
			if err := os.WriteFile(beforePath, []byte("already exists"), 0600); err != nil {
				t.Fatal(err)
			}
			marker := filepath.Join(t.TempDir(), "setup-ran")
			env := copyEnvironment(capture.ExtraEnv)
			env["BACKSCRATCHER_SETUP_MARKER"] = marker
			line := markerCommand(shell)
			wrapped, err := WrapCapture(shell, line)
			if err != nil {
				t.Fatal(err)
			}
			result, err := runCommand(shell, wrapped, env)
			if err != nil {
				t.Fatalf("run %s: %v", shell, err)
			}
			if result.ExitCode != 1 {
				t.Fatalf("exit_code=%d, want 1; stderr=%q", result.ExitCode, result.Stderr)
			}
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Fatalf("setup command ran or marker check failed: %v", err)
			}
			if _, err := os.Stat(filepath.Join(capture.Dir, "after.json")); !os.IsNotExist(err) {
				t.Fatalf("after capture ran or file check failed: %v", err)
			}
			t.Logf("before failure exit_code=%d setup=not-run after_capture=not-run", result.ExitCode)
		})
	}
}

func TestPowerShellCaptureStatusOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows PowerShell 5.1 is available only on Windows")
	}
	for _, shell := range []string{"powershell", "pwsh"} {
		if !captureShellAvailable(shell) {
			t.Logf("%s unavailable", shell)
			continue
		}
		t.Run(shell, func(t *testing.T) {
			version, err := Run(context.Background(), Spec{Command: "$PSVersionTable.PSVersion.ToString()", Shell: shell}, Options{
				DefaultShell: shell,
				Timeout:      30 * time.Second,
				MaxOutput:    1 << 20,
			})
			if err != nil || version.ExitCode != 0 {
				t.Fatalf("version probe: result=%#v error=%v", version, err)
			}
			t.Logf("version=%s", strings.TrimSpace(version.Stdout))
			verifyPowerShellCapture(t, shell)
		})
	}
}

func verifyPowerShellCapture(t *testing.T, shell string) {
	t.Helper()
	t.Run("success", func(t *testing.T) {
		capture, result := runCapture(t, shell, "$env:HS_CAPTURE_PROBE = 'success'", nil)
		if result.ExitCode != 0 {
			t.Fatalf("exit code = %d, stderr %q", result.ExitCode, result.Stderr)
		}
		after, err := capture.ReadAfter()
		if err != nil {
			t.Fatal(err)
		}
		if after["HS_CAPTURE_PROBE"] != "success" {
			t.Fatalf("captured value = %q", after["HS_CAPTURE_PROBE"])
		}
		t.Logf("case=success exit_code=%d after_capture=present", result.ExitCode)
	})
	missing := filepath.Join(t.TempDir(), "missing.ps1")
	t.Run("cmdlet failure", func(t *testing.T) {
		capture, result := runCapture(t, shell, "Get-Item -LiteralPath '"+missing+"'", nil)
		if result.ExitCode != 1 {
			t.Fatalf("exit code = %d, want 1; stderr %q", result.ExitCode, result.Stderr)
		}
		assertNoAfterCapture(t, capture)
		t.Logf("case=cmdlet failure exit_code=%d after_capture=absent", result.ExitCode)
	})
	t.Run("native non-zero exit", func(t *testing.T) {
		capture, result := runCapture(t, shell, `cmd.exe /d /c exit 7`, nil)
		if result.ExitCode != 7 {
			t.Fatalf("exit code = %d, want 7; stderr %q", result.ExitCode, result.Stderr)
		}
		assertNoAfterCapture(t, capture)
		t.Logf("case=native non-zero exit exit_code=%d after_capture=absent", result.ExitCode)
	})
	t.Run("exit N", func(t *testing.T) {
		capture, result := runCapture(t, shell, "exit 9", nil)
		if result.ExitCode != 9 {
			t.Fatalf("exit code = %d, want 9; stderr %q", result.ExitCode, result.Stderr)
		}
		assertNoAfterCapture(t, capture)
		t.Logf("case=exit N exit_code=%d after_capture=absent", result.ExitCode)
	})
}

func TestCmdCaptureExpansionAndBatchCallOnWindows(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("cmd is available only on Windows")
	}
	batch := filepath.Join(t.TempDir(), "change-capture-exe.bat")
	body := "@echo off\r\nset BACKSCRATCHER_ENV_CAPTURE_EXE=missing-backscratcher.exe\r\nset HS_CAPTURE_PROBE=called\r\nexit /b 0\r\n"
	if err := os.WriteFile(batch, []byte(body), 0600); err != nil {
		t.Fatal(err)
	}
	for _, call := range []bool{false, true} {
		call := call
		t.Run(map[bool]string{false: "batch without call", true: "batch with call"}[call], func(t *testing.T) {
			line := `"` + batch + `"`
			if call {
				line = `call "` + batch + `"`
			}
			capture, result := runCapture(t, "cmd", line, nil)
			if result.ExitCode != 0 {
				t.Fatalf("batch exit code = %d; stderr %q", result.ExitCode, result.Stderr)
			}
			after, err := capture.ReadAfter()
			if err != nil {
				t.Fatal(err)
			}
			if after["HS_CAPTURE_PROBE"] != "called" {
				t.Fatalf("captured value = %q", after["HS_CAPTURE_PROBE"])
			}
			t.Logf("call=%t exit_code=%d after_capture=present probe=%q", call, result.ExitCode, after["HS_CAPTURE_PROBE"])
		})
	}
}

func TestNoOpShellEnvironmentChanges(t *testing.T) {
	checks := []struct {
		shell string
		line  string
	}{
		{"cmd", "ver >nul"},
		{"powershell", "$null"},
		{"pwsh", "$null"},
		{"sh", ":"},
		{"bash", ":"},
	}
	for _, check := range checks {
		check := check
		if !captureShellSupported(check.shell) {
			continue
		}
		if !captureShellAvailable(check.shell) {
			t.Logf("%s unavailable", check.shell)
			continue
		}
		t.Run(check.shell, func(t *testing.T) {
			extra := map[string]string(nil)
			pwshDir := ""
			if check.shell == "pwsh" {
				pwshDir = queryPwshDirectory(t)
				initialPath := envValue(Environment(Spec{}), "PATH", runtime.GOOS == "windows")
				filteredPath := removePathEntry(initialPath, pwshDir)
				if pathHasEntry(filteredPath, pwshDir) {
					t.Fatalf("pwsh executable directory %q remained in the starting PATH", pwshDir)
				}
				extra = map[string]string{"PATH": filteredPath}
			}
			capture, result, startEnv := runCaptureWithEnvironment(t, check.shell, check.line, extra)
			if result.ExitCode != 0 {
				t.Fatalf("exit code = %d; stderr %q", result.ExitCode, result.Stderr)
			}
			before, err := capture.ReadBefore()
			if err != nil {
				t.Fatal(err)
			}
			after, err := capture.ReadAfter()
			if err != nil {
				t.Fatal(err)
			}
			diff := sessionenv.Diff(before, after)
			if len(diff.Added)+len(diff.Changed)+len(diff.Removed) != 0 {
				t.Fatalf("no-op diff: added=%q changed=%q removed=%q", diff.Added, diff.Changed, diff.Removed)
			}
			t.Logf("shell=%s Added=%q Changed=%q Removed=%q", check.shell, diff.Added, diff.Changed, diff.Removed)
			if check.shell == "pwsh" && runtime.GOOS == "windows" {
				startPath := envValue(startEnv, "PATH", true)
				beforePath := envValueMap(before, "PATH", true)
				if pathHasEntry(startPath, pwshDir) || !pathHasEntry(beforePath, pwshDir) {
					t.Fatalf("pwsh startup PATH check failed: executable_dir=%q start_contains=%t before_contains=%t",
						pwshDir, pathHasEntry(startPath, pwshDir), pathHasEntry(beforePath, pwshDir))
				}
				added := addedPathEntries(startPath, beforePath)
				if !pathHasEntry(strings.Join(added, string(os.PathListSeparator)), pwshDir) {
					t.Fatalf("pwsh executable directory was not reported as a PATH addition: %q", added)
				}
				t.Logf("pwsh_executable_directory=%q pwsh_startup_PATH_added=%q", pwshDir, added)
			}
		})
	}
}

func availableCaptureShells(t *testing.T) []string {
	t.Helper()
	if runtime.GOOS == "windows" {
		var shells []string
		for _, shell := range []string{"cmd", "powershell", "pwsh"} {
			if captureShellAvailable(shell) {
				shells = append(shells, shell)
			}
		}
		return shells
	}
	var shells []string
	for _, shell := range []string{"sh", "bash", "pwsh"} {
		if captureShellAvailable(shell) {
			shells = append(shells, shell)
		}
	}
	return shells
}

func captureShellSupported(shell string) bool {
	if runtime.GOOS == "windows" {
		return shell == "cmd" || shell == "powershell" || shell == "pwsh"
	}
	return shell == "sh" || shell == "bash" || shell == "pwsh"
}

func captureShellAvailable(shell string) bool {
	if shell == "cmd" || shell == "sh" {
		return true
	}
	name := shell
	if runtime.GOOS == "windows" {
		if shell == "powershell" || shell == "pwsh" {
			name += ".exe"
		}
	}
	_, err := exec.LookPath(name)
	return err == nil
}

func markerCommand(shell string) string {
	switch shell {
	case "cmd":
		return `echo ran>"%BACKSCRATCHER_SETUP_MARKER%"`
	case "powershell", "pwsh":
		return "Set-Content -NoNewline -LiteralPath $env:BACKSCRATCHER_SETUP_MARKER -Value ran"
	default:
		return `printf ran > "$BACKSCRATCHER_SETUP_MARKER"`
	}
}

func queryPwshDirectory(t *testing.T) string {
	t.Helper()
	name := "pwsh"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	path, err := exec.LookPath(name)
	if err != nil {
		t.Fatalf("locate pwsh.exe: %v", err)
	}
	return filepath.Dir(path)
}

func removePathEntry(path, target string) string {
	var kept []string
	for _, entry := range filepath.SplitList(path) {
		if !samePath(entry, target) {
			kept = append(kept, entry)
		}
	}
	return strings.Join(kept, string(os.PathListSeparator))
}

func pathHasEntry(path, target string) bool {
	for _, entry := range filepath.SplitList(path) {
		if samePath(entry, target) {
			return true
		}
	}
	return false
}

func samePath(left, right string) bool {
	left = filepath.Clean(strings.Trim(left, `"`))
	right = filepath.Clean(strings.Trim(right, `"`))
	if runtime.GOOS == "windows" {
		return strings.EqualFold(left, right)
	}
	return left == right
}

func addedPathEntries(before, after string) []string {
	var added []string
	for _, entry := range filepath.SplitList(after) {
		if !pathHasEntry(before, entry) {
			added = append(added, entry)
		}
	}
	return added
}

func runCapture(t *testing.T, shell, line string, extra map[string]string) (*sessionenv.Capture, Result) {
	t.Helper()
	capture, result, _ := runCaptureWithEnvironment(t, shell, line, extra)
	return capture, result
}

func runCaptureWithEnvironment(t *testing.T, shell, line string, extra map[string]string) (*sessionenv.Capture, Result, []string) {
	t.Helper()
	capture, err := sessionenv.Prepare()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := capture.Cleanup(); err != nil {
			t.Errorf("cleanup capture: %v", err)
		}
	})
	env := copyEnvironment(capture.ExtraEnv)
	for name, value := range extra {
		env[name] = value
	}
	command, err := WrapCapture(shell, line)
	if err != nil {
		t.Fatal(err)
	}
	spec := Spec{Command: command, Shell: shell, Env: env}
	base := Environment(spec)
	result, err := runCommand(shell, command, env)
	if err != nil {
		t.Fatalf("run %s: %v", shell, err)
	}
	return capture, result, base
}

func runCommand(shell, command string, env map[string]string) (Result, error) {
	return Run(context.Background(), Spec{Command: command, Shell: shell, Env: env}, Options{
		DefaultShell: shell,
		Timeout:      30 * time.Second,
		MaxOutput:    1 << 20,
	})
}

func copyEnvironment(env map[string]string) map[string]string {
	out := make(map[string]string, len(env))
	for name, value := range env {
		out[name] = value
	}
	return out
}

func envValueMap(env map[string]string, name string, foldCase bool) string {
	var value string
	for key, current := range env {
		if key == name || (foldCase && strings.EqualFold(key, name)) {
			value = current
		}
	}
	return value
}

func assertNoAfterCapture(t *testing.T, capture *sessionenv.Capture) {
	t.Helper()
	if _, err := os.Stat(filepath.Join(capture.Dir, "after.json")); !os.IsNotExist(err) {
		t.Fatalf("after capture file exists or cannot be checked: %v", err)
	}
}
