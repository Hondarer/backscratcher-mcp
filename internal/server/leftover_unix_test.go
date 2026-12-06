//go:build !windows

package server

import (
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// A process that exec_run leaves in the background ("server &") keeps running while the session lasts
// and ends with the session, although its command ended long before.
func TestSessionEndKillsLeftOverProcesses(t *testing.T) {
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
	closed := false
	defer func() {
		if !closed {
			closeServer()
		}
	}()
	cs := testutil.Connect(t, s, nil)
	out := testutil.Call[struct {
		ExitCode int    `json:"exit_code"`
		Stdout   string `json:"stdout"`
	}](t, cs, "exec_run", map[string]any{"command": "sleep 300 >/dev/null 2>&1 & echo $!"})
	pid, err := strconv.Atoi(strings.TrimSpace(out.Stdout))
	if err != nil || out.ExitCode != 0 {
		t.Fatalf("exec_run: %+v", out)
	}
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })

	time.Sleep(300 * time.Millisecond)
	if syscall.Kill(pid, 0) != nil {
		t.Fatal("the background process ended during the session")
	}
	cs.Close()
	closeServer()
	closed = true
	testutil.WaitFor(t, 10*time.Second, "the background process outlived the session", func() bool {
		return syscall.Kill(pid, 0) != nil || zombie(pid)
	})
}
