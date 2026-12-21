//go:build !windows

package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// target is a backscratcher --mcp process driven with raw JSON-RPC lines, so a test can break its
// standard output or signal it.
type target struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout io.ReadCloser
	lines  *bufio.Scanner
	nextID int
}

func startTarget(t *testing.T) *target {
	t.Helper()
	return startCommand(t, exec.Command(build(t), "--mcp", "--no-log", "--allow-write"))
}

// startCommand starts cmd, a backscratcher --mcp, with pipes as its standard input and output.
func startCommand(t *testing.T, cmd *exec.Cmd) *target {
	t.Helper()
	tg := &target{cmd: cmd}
	var err error
	if tg.stdin, err = cmd.StdinPipe(); err != nil {
		t.Fatal(err)
	}
	if tg.stdout, err = cmd.StdoutPipe(); err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cmd.Process.Kill(); cmd.Wait() })
	tg.lines = bufio.NewScanner(tg.stdout)
	tg.lines.Buffer(nil, 1<<20)
	tg.call(t, "initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "signal-test", "version": "1"}})
	tg.send(t, map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"})
	return tg
}

func (tg *target) send(t *testing.T, msg map[string]any) {
	t.Helper()
	b, _ := json.Marshal(msg)
	if _, err := tg.stdin.Write(append(b, '\n')); err != nil {
		t.Fatal(err)
	}
}

// request sends a request without reading the response and returns its ID.
func (tg *target) request(t *testing.T, method string, params any) int {
	t.Helper()
	tg.nextID++
	tg.send(t, map[string]any{"jsonrpc": "2.0", "id": tg.nextID, "method": method, "params": params})
	return tg.nextID
}

// call sends a request and reads lines until its response.
func (tg *target) call(t *testing.T, method string, params any) string {
	t.Helper()
	id := tg.request(t, method, params)
	for tg.lines.Scan() {
		var m struct {
			ID *int `json:"id"`
		}
		if json.Unmarshal(tg.lines.Bytes(), &m) == nil && m.ID != nil && *m.ID == id {
			return tg.lines.Text()
		}
	}
	t.Fatalf("%s: no response: %v", method, tg.lines.Err())
	return ""
}

// startLeftover starts a job whose shell leaves a background process in the job's process group,
// which only the cleanup of the server ends, and returns that process ID.
func (tg *target) startLeftover(t *testing.T) int {
	t.Helper()
	pidFile := filepath.Join(t.TempDir(), "pid")
	res := tg.call(t, "tools/call", map[string]any{"name": "job_start", "arguments": map[string]any{
		"command": fmt.Sprintf("sleep 300 >/dev/null 2>&1 & echo $! > %s; wait", pidFile)}})
	if strings.Contains(res, `"isError":true`) {
		t.Fatalf("job_start: %s", res)
	}
	return readPID(t, pidFile)
}

// readPID waits for the process ID that a command writes to path, and kills that process at the end
// of the test.
func readPID(t *testing.T, path string) int {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for {
		if b, err := os.ReadFile(path); err == nil && strings.HasSuffix(string(b), "\n") {
			pid, _ := strconv.Atoi(strings.TrimSpace(string(b)))
			t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })
			return pid
		}
		if time.Now().After(deadline) {
			t.Fatalf("no command wrote its process ID to %s", path)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// waitExit waits for the server to exit and then for pid to be gone.
func (tg *target) waitExit(t *testing.T, pid int) {
	t.Helper()
	done := make(chan error, 1)
	go func() { done <- tg.cmd.Wait() }()
	select {
	case err := <-done:
		if ee, ok := err.(*exec.ExitError); ok {
			if ws, ok := ee.Sys().(syscall.WaitStatus); ok && ws.Signaled() {
				t.Errorf("backscratcher ended by signal %v, skipping its cleanup", ws.Signal())
			}
		}
	case <-time.After(15 * time.Second):
		t.Fatal("backscratcher did not exit")
	}
	deadline := time.Now().Add(10 * time.Second)
	for syscall.Kill(pid, 0) == nil {
		if time.Now().After(deadline) {
			t.Fatalf("the job's background process %d outlived backscratcher", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// A hangup ends the server through its cleanup, which kills what jobs left behind.
func TestHangupRunsCleanup(t *testing.T) {
	tg := startTarget(t)
	pid := tg.startLeftover(t)
	tg.cmd.Process.Signal(syscall.SIGHUP)
	tg.waitExit(t, pid)
}

// A response written to a standard output that nobody reads any more (sshd went away) does not
// kill the server with SIGPIPE; it still cleans up when standard input closes.
func TestBrokenStdoutRunsCleanup(t *testing.T) {
	tg := startTarget(t)
	pid := tg.startLeftover(t)
	tg.stdout.Close()
	tg.request(t, "tools/call", map[string]any{"name": "sys_get_info", "arguments": map[string]any{}})
	time.Sleep(500 * time.Millisecond) // Let the server write the response to the broken pipe.
	tg.stdin.Close()
	tg.waitExit(t, pid)
}
