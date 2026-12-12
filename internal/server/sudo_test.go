//go:build !windows

package server

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/config"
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

// TestSudoConnectionEnd ends the connection (closes the server's standard input) while exec_sudo
// runs a root command that needed the password, and reports whether that command is still running
// 10 seconds later. It runs only when BACKSCRATCHER_TEST_SUDO_PASSWORD is set (a user whose sudo
// asks for the password). BACKSCRATCHER_TEST_SUDO_USE_PTY (on or off), set by CI, names the
// use_pty setting in the log line. The server is wired as cmd/backscratcher wires it: an
// IOTransport under the request tracker and the channel, and closeServer after Run returns.
func TestSudoConnectionEnd(t *testing.T) {
	password := os.Getenv("BACKSCRATCHER_TEST_SUDO_PASSWORD")
	if password == "" {
		t.Skip("set BACKSCRATCHER_TEST_SUDO_PASSWORD and run as a user whose sudo asks for it")
	}
	// The marker is an extra short interval, as in stopPTYSudoSleep; 601 keeps the line apart from
	// the other tests' sleeps.
	line := fmt.Sprintf("sleep 601 0.%d", os.Getpid()%100000)
	t.Cleanup(func() { killRootLineAskpass(t, password, line) })

	cfg := config.Default()
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	al, err := audit.Open(cfg.LogFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { al.Close() })
	pol, err := NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	s, closeServer := New(cfg, Session{Policy: pol, Audit: al})
	t.Cleanup(closeServer)
	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()
	t.Cleanup(func() {
		stdinW.Close()
		stdoutW.Close()
	})
	stdio := channel.TrackRequests(&mcp.IOTransport{Reader: stdinR, Writer: stdoutW}, channel.EOFOptions{})
	served := make(chan error, 1)
	go func() { served <- s.Run(context.Background(), channel.Target(stdio, channel.Options{})) }()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(context.Background(),
		&mcp.IOTransport{Reader: stdoutR, Writer: stdinW}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	called := make(chan error, 1)
	go func() {
		_, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "exec_sudo",
			Arguments: map[string]any{"command": "exec " + line, "password": password}})
		called <- err
	}()
	pid := waitRootLine(t, line)

	// End the connection as sshd does when the client goes away.
	stdinW.Close()
	ended := time.Now()
	var runErr error
	select {
	case runErr = <-served:
	case <-time.After(30 * time.Second):
		t.Fatal("the server did not return after its standard input closed")
	}
	closeServer()
	stdoutW.Close()
	var callErr error
	select {
	case callErr = <-called:
	case <-time.After(10 * time.Second):
		t.Fatal("the exec_sudo call did not return after the end of the connection")
	}

	survived := true
	var goneAfter time.Duration
	for time.Since(ended) < 10*time.Second {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			survived, goneAfter = false, time.Since(ended)
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	flavour, version := sudoFlavour()
	usePTY := os.Getenv("BACKSCRATCHER_TEST_SUDO_USE_PTY")
	if usePTY == "" {
		usePTY = "unknown"
	}
	detail := "still running 10s after the end of the connection"
	if !survived {
		detail = fmt.Sprintf("gone %v after the end of the connection", goneAfter.Round(10*time.Millisecond))
	}
	// The call in progress is canceled at the end of the connection, and the cancellation kills the
	// command with the call's own authentication (observed on sudo-rs 0.2.13 and Sudo 1.9.15p5,
	// with use_pty disabled and enabled).
	t.Logf("connection-end: marker process survived=%v env=%s use_pty=%s (%s; pid %d %s; run: %v; call: %v)",
		survived, flavour, usePTY, version, pid, detail, runErr, callErr)
	if survived {
		t.Errorf("the root command was left running after the end of the connection")
	}
}

// TestSudoLeftoverAtConnectionEnd observes whether a root process that an exec_sudo call left in
// the background (the call itself ended normally) ends when the connection ends: the server keeps
// the password for such a group and kills it with sudo -A. It logs the result and fails when the
// process is still running after 10 s (it is then killed with sudo -A). It runs only when BACKSCRATCHER_TEST_SUDO_PASSWORD is set, like TestSudoConnectionEnd.
func TestSudoLeftoverAtConnectionEnd(t *testing.T) {
	password := os.Getenv("BACKSCRATCHER_TEST_SUDO_PASSWORD")
	if password == "" {
		t.Skip("set BACKSCRATCHER_TEST_SUDO_PASSWORD and run as a user whose sudo asks for it")
	}
	// 602 keeps the marker line apart from the other tests' sleeps.
	line := fmt.Sprintf("sleep 602 0.%d", os.Getpid()%100000)
	t.Cleanup(func() { killRootLineAskpass(t, password, line) })

	cfg := config.Default()
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	al, err := audit.Open(cfg.LogFile)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { al.Close() })
	pol, err := NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	s, closeServer := New(cfg, Session{Policy: pol, Audit: al})
	t.Cleanup(closeServer)
	stdinR, stdinW := io.Pipe()
	stdoutR, stdoutW := io.Pipe()
	t.Cleanup(func() {
		stdinW.Close()
		stdoutW.Close()
	})
	stdio := channel.TrackRequests(&mcp.IOTransport{Reader: stdinR, Writer: stdoutW}, channel.EOFOptions{})
	served := make(chan error, 1)
	go func() { served <- s.Run(context.Background(), channel.Target(stdio, channel.Options{})) }()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(context.Background(),
		&mcp.IOTransport{Reader: stdoutR, Writer: stdinW}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })

	// The command leaves a background process and ends at once; the call succeeds.
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "exec_sudo",
		Arguments: map[string]any{
			"command":  "sh -c '" + line + " >/dev/null 2>&1 </dev/null & echo $!'",
			"password": password,
		}})
	if err != nil {
		t.Fatalf("exec_sudo: %v", err)
	}
	if res.IsError {
		t.Fatalf("exec_sudo returned an error result: %+v", res.Content)
	}
	pid := waitRootLine(t, line)
	// The process belongs to root, so signal 0 from this user gives EPERM while it runs.
	if err := syscall.Kill(pid, 0); errors.Is(err, syscall.ESRCH) {
		t.Fatalf("the left process (pid %d) is not running", pid)
	}

	// End the connection as sshd does when the client goes away.
	stdinW.Close()
	ended := time.Now()
	select {
	case <-served:
	case <-time.After(30 * time.Second):
		t.Fatal("the server did not return after its standard input closed")
	}
	closeServer()
	stdoutW.Close()

	result := ""
	for time.Since(ended) < 10*time.Second {
		if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
			result = fmt.Sprintf("ended in %v", time.Since(ended).Round(10*time.Millisecond))
			break
		}
		time.Sleep(50 * time.Millisecond)
	}
	if result == "" {
		result = fmt.Sprintf("still running after 10s (pid %d)", pid)
	}
	flavour, version := sudoFlavour()
	usePTY := os.Getenv("BACKSCRATCHER_TEST_SUDO_USE_PTY")
	if usePTY == "" {
		usePTY = "unknown"
	}
	t.Logf("leftover-at-connection-end: %s env=%s use_pty=%s (%s)", result, flavour, usePTY, version)
	if strings.HasPrefix(result, "still running") {
		t.Errorf("the root process left by exec_sudo is still running after the connection ended")
	}
}

// sudoFlavour returns "sudo-rs" or "sudo", and the first line of sudo --version.
func sudoFlavour() (string, string) {
	cmd := exec.Command("sudo", "--version")
	cmd.Env = append(os.Environ(), "LC_ALL=C")
	out, _ := cmd.Output()
	first, _, _ := strings.Cut(string(out), "\n")
	first = strings.TrimSpace(first)
	if strings.Contains(first, "sudo-rs") {
		return "sudo-rs", first
	}
	return "sudo", first
}

// killRootLineAskpass kills, with sudo -A, a root process left with this command line.
func killRootLineAskpass(t *testing.T, password, line string) {
	out, _ := exec.Command("pgrep", "-u", "0", "-xf", line).Output()
	fields := strings.Fields(string(out))
	if len(fields) == 0 {
		return
	}
	dir, err := os.MkdirTemp("", "bstest-askpass-")
	if err != nil {
		t.Errorf("askpass directory: %v", err)
		return
	}
	defer os.RemoveAll(dir)
	// The password goes in a file next to the helper, so that it is not part of the script.
	pw := filepath.Join(dir, "pw")
	askpass := filepath.Join(dir, "askpass")
	if err := os.WriteFile(pw, []byte(password+"\n"), 0o600); err != nil {
		t.Errorf("askpass password: %v", err)
		return
	}
	if err := os.WriteFile(askpass, []byte("#!/bin/sh\nexec cat '"+pw+"'\n"), 0o700); err != nil {
		t.Errorf("askpass helper: %v", err)
		return
	}
	for _, field := range fields {
		if pid, err := strconv.Atoi(field); err != nil || pid <= 0 {
			continue
		}
		cmd := exec.Command("sudo", "-A", "kill", "-KILL", field)
		cmd.Env = append(os.Environ(), "SUDO_ASKPASS="+askpass)
		if b, err := cmd.CombinedOutput(); err != nil {
			t.Errorf("kill the left root process %s: %v %s", field, err, b)
		}
	}
}
