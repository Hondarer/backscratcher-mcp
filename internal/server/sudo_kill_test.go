//go:build !windows

package server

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

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// sudoSleep is a command for exec_sudo that prints its process ID and then sleeps as root.
const sudoSleep = "echo $$; exec sleep 30"

// rootGone waits until the root process pid no longer exists. A process of another user still
// exists while kill(pid, 0) fails with EPERM rather than ESRCH.
func rootGone(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for !errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
		if time.Now().After(deadline) {
			t.Fatalf("the root process %d is still running", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func needSudo(t *testing.T) {
	t.Helper()
	if exec.Command("sudo", "-n", "true").Run() != nil {
		t.Skip("needs sudo without a password")
	}
}

// sudoArgs returns the exec_sudo arguments for command. With BACKSCRATCHER_TEST_SUDO_PASSWORD set (a
// user whose sudo asks for the password), the password is passed, so that the command runs and is
// killed through sudo -A; otherwise sudo must work without a password.
func sudoArgs(t *testing.T, args map[string]any) map[string]any {
	t.Helper()
	if pw := os.Getenv("BACKSCRATCHER_TEST_SUDO_PASSWORD"); pw != "" {
		args["password"] = pw
		return args
	}
	needSudo(t)
	return args
}

// killRoot kills a root process the test started, if it is left.
func killRoot(t *testing.T, pid int) {
	t.Cleanup(func() {
		if pw := os.Getenv("BACKSCRATCHER_TEST_SUDO_PASSWORD"); pw != "" {
			cmd := exec.Command("sudo", "-S", "-p", "", "kill", "-KILL", strconv.Itoa(pid))
			cmd.Stdin = strings.NewReader(pw + "\n")
			cmd.Run()
			return
		}
		exec.Command("sudo", "-n", "kill", "-KILL", strconv.Itoa(pid)).Run()
	})
}

// A command exec_sudo runs as root ends at the timeout, and the call returns.
func TestSudoTimeoutKillsTheCommand(t *testing.T) {
	args := sudoArgs(t, map[string]any{"command": sudoSleep, "timeout_sec": 1})
	cs := connect(t)
	start := time.Now()
	out := testutil.Call[struct {
		Stdout   string `json:"stdout"`
		TimedOut bool   `json:"timed_out"`
	}](t, cs, "exec_sudo", args)
	pid, err := strconv.Atoi(strings.TrimSpace(out.Stdout))
	if err != nil {
		t.Fatalf("no pid in %+v", out)
	}
	killRoot(t, pid)
	if took := time.Since(start); !out.TimedOut || took > 10*time.Second {
		t.Fatalf("timed_out %v after %v", out.TimedOut, took)
	}
	rootGone(t, pid)
}

// Cancelling exec_sudo kills the root command.
func TestSudoCancelKillsTheCommand(t *testing.T) {
	args := sudoArgs(t, map[string]any{"command": "exec sleep 31"})
	cs := connect(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		defer close(done)
		cs.CallTool(ctx, &mcp.CallToolParams{Name: "exec_sudo", Arguments: args})
	}()
	time.Sleep(1500 * time.Millisecond) // Let the command start.
	pid := rootSleep(t, "sleep 31")
	killRoot(t, pid)
	cancel()
	select {
	case <-done:
	case <-time.After(10 * time.Second):
		t.Fatal("the cancelled call did not return")
	}
	rootGone(t, pid)
}

// The end of the session kills what a sudo command left running as root in its process group. No
// password is given here, so it kills with sudo -n and the test runs only where sudo needs no password
// (TestSudoLeftoverAtConnectionEnd covers a kept password, used with sudo -A).
func TestSessionEndKillsWhatSudoLeft(t *testing.T) {
	needSudo(t)
	cfg := config.Default()
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	al, err := audit.Open(cfg.LogFile)
	if err != nil {
		t.Fatal(err)
	}
	defer al.Close()
	pol, err := NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	s, closeServer := New(cfg, Session{Policy: pol, Audit: al})
	cs := testutil.Connect(t, s, nil)
	testutil.Call[sudoOut](t, cs, "exec_sudo", map[string]any{"command": "sleep 34 >/dev/null 2>&1 &"})
	pid := rootSleep(t, "sleep 34")
	killRoot(t, pid)
	closeServer()
	rootGone(t, pid)
}

// rootSleep finds the root process with the command line the test started.
func rootSleep(t *testing.T, line string) int {
	t.Helper()
	out, _ := exec.Command("pgrep", "-u", "0", "-xf", line).Output()
	fields := strings.Fields(string(out))
	if len(fields) != 1 {
		t.Fatalf("root sleep processes: %q", out)
	}
	pid, _ := strconv.Atoi(fields[0])
	return pid
}
