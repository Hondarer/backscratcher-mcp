//go:build !windows

package server

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type sudoOut struct {
	ExitCode int    `json:"exit_code"`
	Stdout   string `json:"stdout"`
	Stderr   string `json:"stderr"`
}

// TestSudoPasswordNotLeaked verifies that a password passed to exec_sudo reaches neither the
// command's stdin nor the output when sudo does not prompt for one (e.g. NOPASSWD on CI).
func TestSudoPasswordNotLeaked(t *testing.T) {
	if exec.Command("sudo", "-n", "true").Run() != nil {
		t.Skip("needs sudo without a password")
	}
	before, _ := filepath.Glob(filepath.Join(os.TempDir(), "backscratcher-askpass-*"))
	cs := connect(t)
	const secret = "pw-not-for-the-command"
	out := testutil.Call[sudoOut](t, cs, "exec_sudo", map[string]any{"command": "cat; echo " + secret, "stdin": "hello\n", "password": secret})
	if out.ExitCode != 0 || out.Stdout != "hello\n[REDACTED]\n" {
		t.Fatalf("got %+v", out)
	}
	// Check only for newly left-behind directories, ignoring concurrent tests.
	after, _ := filepath.Glob(filepath.Join(os.TempDir(), "backscratcher-askpass-*"))
	for _, d := range after {
		if !slices.Contains(before, d) {
			t.Errorf("askpass directory left behind: %s", d)
		}
	}
}

// TestSudoProgressIsRedacted verifies that progress notifications of exec_sudo, which show the last
// output line, never carry the password, whether or not sudo asked for it (NOPASSWD on CI).
func TestSudoProgressIsRedacted(t *testing.T) {
	if exec.Command("sudo", "-n", "true").Run() != nil {
		t.Skip("needs sudo without a password")
	}
	const secret = "pw-in-progress-1234"
	msgs := progressMessages(t, policy.Options{}, "exec_sudo",
		map[string]any{"command": "echo token " + secret + "; sleep 2.5; echo done", "password": secret})
	var sawLine bool
	for _, m := range msgs {
		if strings.Contains(m, secret) {
			t.Errorf("progress message exposes the password: %q", m)
		}
		if strings.Contains(m, "last line:") && strings.Contains(m, "[REDACTED]") {
			sawLine = true
		}
	}
	if !sawLine {
		t.Errorf("no progress message showed the redacted last line: %q", msgs)
	}
}

// TestSudoPassword tests password-authenticated exec_sudo when BACKSCRATCHER_TEST_SUDO_PASSWORD is set.
func TestSudoPassword(t *testing.T) {
	password := os.Getenv("BACKSCRATCHER_TEST_SUDO_PASSWORD")
	if password == "" {
		t.Skip("set BACKSCRATCHER_TEST_SUDO_PASSWORD and run as a user whose sudo asks for it")
	}
	cs := connect(t)
	// Test failure cases before the valid password, as sudo caches successful authentication.
	out := testutil.Call[sudoOut](t, cs, "exec_sudo", map[string]any{"command": "id -un"})
	// sudo says "a password is required"; sudo-rs (the default sudo of Ubuntu 26.04) says
	// "interactive authentication is required".
	if out.ExitCode == 0 || !(strings.Contains(out.Stderr, "password") || strings.Contains(out.Stderr, "authentication")) {
		t.Errorf("without a password: %+v", out)
	}
	out = testutil.Call[sudoOut](t, cs, "exec_sudo", map[string]any{"command": "id -un", "password": "wrong-" + password})
	if out.ExitCode == 0 {
		t.Errorf("with a wrong password: %+v", out)
	}
	out = testutil.Call[sudoOut](t, cs, "exec_sudo", map[string]any{"command": "id -un", "password": password})
	if out.ExitCode != 0 || strings.TrimSpace(out.Stdout) != "root" || strings.Contains(out.Stderr, password) {
		t.Errorf("with the password: %+v", out)
	}
}

// TestSudoFromPTYJobIsStopped checks that a root command started by sudo from a pty job ends on
// job_stop and on the job's timeout. It runs only when BACKSCRATCHER_TEST_SUDO_PASSWORD is set
// (a user whose sudo asks for the password). CI runs it twice, without and with Defaults use_pty.
func TestSudoFromPTYJobIsStopped(t *testing.T) {
	password := os.Getenv("BACKSCRATCHER_TEST_SUDO_PASSWORD")
	if password == "" {
		t.Skip("set BACKSCRATCHER_TEST_SUDO_PASSWORD and run as a user whose sudo asks for it")
	}
	// timeout 0 is job_stop. A positive value is the job_start timeout, in seconds.
	for _, timeout := range []int{0, 8} {
		name := "job_stop"
		if timeout > 0 {
			name = "timeout"
		}
		t.Run(name, func(t *testing.T) {
			stopPTYSudoSleep(t, password, timeout)
		})
	}
}

// stopPTYSudoSleep starts "sudo -p 'bstest-password:' sleep 600 <marker>" in a pty job, answers the
// password prompt, and checks that the root sleep is gone after job_stop or the job timeout.
// GNU sleep rejects a non-interval argument, so the marker is an extra short interval. It keeps this
// process's command line unique and adds less than a second to the 600 second sleep.
func stopPTYSudoSleep(t *testing.T, password string, timeout int) {
	t.Helper()
	marker := fmt.Sprintf("0.%d%d", os.Getpid()%100000, timeout)
	line := "sleep 600 " + marker
	command := "sudo -p 'bstest-password:' " + line
	cs := connect(t)
	args := map[string]any{"pty": true, "command": command}
	if timeout > 0 {
		args["timeout_sec"] = timeout
	}
	st := testutil.Call[jobStatus](t, cs, "job_start", args)
	t.Cleanup(func() { killRootLine(line) })
	read := testutil.Call[jobReadOut](t, cs, "job_read", map[string]any{
		"id": st.ID, "wait_sec": 10, "until": "bstest-password:",
	})
	if !read.Matched {
		t.Fatalf("password prompt not seen: %q status %+v", read.Output, read.Status)
	}
	testutil.Call[map[string]any](t, cs, "job_write", map[string]any{"id": st.ID, "input": password + "\r"})
	pid := waitRootLine(t, line)
	killRoot(t, pid)
	if timeout == 0 {
		testutil.Call[jobStatus](t, cs, "job_stop", map[string]any{"id": st.ID})
	}
	rootGone(t, pid)
}

// waitRootLine waits until exactly one root process has line as its command line.
func waitRootLine(t *testing.T, line string) int {
	t.Helper()
	var pid int
	testutil.WaitFor(t, 10*time.Second, "root process "+line, func() bool {
		out, _ := exec.Command("pgrep", "-u", "0", "-xf", line).Output()
		fields := strings.Fields(string(out))
		if len(fields) != 1 {
			return false
		}
		pid, _ = strconv.Atoi(fields[0])
		return pid > 0
	})
	return pid
}

// killRootLine kills a root process left with this command line. The password, when set, is passed
// to sudo -S; otherwise sudo -n is used.
func killRootLine(line string) {
	out, _ := exec.Command("pgrep", "-u", "0", "-xf", line).Output()
	for _, field := range strings.Fields(string(out)) {
		pid, err := strconv.Atoi(field)
		if err != nil || pid <= 0 {
			continue
		}
		if pw := os.Getenv("BACKSCRATCHER_TEST_SUDO_PASSWORD"); pw != "" {
			cmd := exec.Command("sudo", "-S", "-p", "", "kill", "-KILL", field)
			cmd.Stdin = strings.NewReader(pw + "\n")
			cmd.Run()
			continue
		}
		exec.Command("sudo", "-n", "kill", "-KILL", field).Run()
	}
}
