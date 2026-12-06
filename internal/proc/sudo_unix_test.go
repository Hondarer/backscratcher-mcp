//go:build !windows

package proc

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// testSudo returns the sudo prefix and its environment for this test run: sudo -A with an askpass
// helper when BACKSCRATCHER_TEST_SUDO_PASSWORD is set (a user whose sudo asks for the password),
// otherwise sudo -n, which must work without a password.
func testSudo(t *testing.T) *Elevation {
	t.Helper()
	pw := os.Getenv("BACKSCRATCHER_TEST_SUDO_PASSWORD")
	if pw == "" {
		if exec.Command("sudo", "-n", "true").Run() != nil {
			t.Skip("needs sudo without a password, or BACKSCRATCHER_TEST_SUDO_PASSWORD")
		}
		return &Elevation{Argv: []string{"sudo", "-n"}}
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	askpass := filepath.Join(dir, "askpass")
	// The password goes in a file next to the helper, so that it is not part of the script.
	if err := os.WriteFile(filepath.Join(dir, "pw"), []byte(pw+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(askpass, []byte("#!/bin/sh\nexec cat '"+filepath.Join(dir, "pw")+"'\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return &Elevation{Argv: []string{"sudo", "-A"}, Env: map[string]string{"SUDO_ASKPASS": askpass}}
}

// When the root command cannot be killed (here the kill is replaced by a command that does
// nothing), Run returns after the grace time with left_running and the process ID instead of
// waiting for it, also when sudo itself ends and leaves the command running.
func TestSudoLeftRunning(t *testing.T) {
	sudo := testSudo(t)
	argv := append(append([]string{}, sudo.Argv...), "--", "sh", "-c", "echo $$; exec sleep 37")
	start := time.Now()
	res, err := Run(context.Background(), Spec{Argv: argv, Env: sudo.Env}, Options{
		Timeout:   time.Second,
		MaxOutput: 1 << 16,
		Elevate:   &Elevation{Argv: []string{"false"}},
	})
	took := time.Since(start)
	if err != nil {
		t.Fatal(err)
	}
	// Kill the root command with the real sudo, whatever the result.
	var rootPID int
	if fields := strings.Fields(res.Stdout); len(fields) > 0 {
		rootPID, _ = strconv.Atoi(fields[0])
	}
	t.Cleanup(func() {
		if res.PID <= 0 {
			return
		}
		kill := append(append([]string{}, sudo.Argv...), "kill", "-KILL", "--", "-"+strconv.Itoa(res.PID))
		cmd := exec.Command(kill[0], kill[1:]...)
		cmd.Env = mergeEnv(os.Environ(), sudo.Env)
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("kill the left command: %v %s", err, out)
		}
		if rootPID > 0 {
			deadline := time.Now().Add(10 * time.Second)
			for !errors.Is(syscall.Kill(rootPID, 0), syscall.ESRCH) {
				if time.Now().After(deadline) {
					t.Errorf("the root process %d is still running", rootPID)
					return
				}
				time.Sleep(20 * time.Millisecond)
			}
		}
	})
	if !res.LeftRunning || res.PID <= 0 || !res.TimedOut || res.ExitCode != -1 {
		alive := rootPID > 0 && !errors.Is(syscall.Kill(rootPID, 0), syscall.ESRCH)
		t.Fatalf("after %v: left_running %v, pid %d, timed_out %v, exit %d, root command %d alive %v, stderr %q; want left_running with a pid after the timeout",
			took, res.LeftRunning, res.PID, res.TimedOut, res.ExitCode, rootPID, alive, res.Stderr)
	}
	if rootPID <= 0 {
		t.Fatalf("the command did not print its process ID: %+v", res)
	}
	// The timeout (1s), then either waitDelay (2s, after which exec.Cmd ends sudo itself) and the
	// check of the process group (up to 1s), or twice waitDelay (4s) when sudo cannot be ended.
	if took < 3*time.Second || took > 9*time.Second {
		t.Errorf("Run returned after %v, want 4 to 5s", took)
	}
}
