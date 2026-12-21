//go:build !windows

package server

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// fs_read refuses a named pipe before opening it, which would wait for a writer.
func TestFsReadRefusesNamedPipe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	cs := connect(t)
	done := make(chan string, 1)
	go func() { done <- testutil.CallErr(t, cs, "fs_read", map[string]any{"path": path}) }()
	select {
	case msg := <-done:
		if !strings.Contains(msg, "is a named pipe; fs_read reads regular files only") {
			t.Fatalf("error %q", msg)
		}
	case <-time.After(10 * time.Second):
		os.WriteFile(path, nil, 0) // Release the blocked open so the server can close.
		t.Fatal("fs_read on a named pipe did not return")
	}
	if msg := testutil.CallErr(t, cs, "fs_read", map[string]any{"path": "/dev/null"}); !strings.Contains(msg, "is a character device; fs_read reads regular files only") {
		t.Fatalf("device: %q", msg)
	}
}

// Files in /proc report size 0 and are still read to their end.
func TestFsReadProcFile(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("needs /proc")
	}
	cs := connect(t)
	lines := testutil.Call[fsReadOut](t, cs, "fs_read", map[string]any{"path": "/proc/self/status", "line_start": 1})
	if lines.Size != 0 || !lines.EOF || !strings.Contains(lines.Content, "Pid:") {
		t.Fatalf("line mode: size %d, eof %v, %d bytes", lines.Size, lines.EOF, len(lines.Content))
	}
	bytes := testutil.Call[fsReadOut](t, cs, "fs_read", map[string]any{"path": "/proc/self/status"})
	if !bytes.EOF || !strings.Contains(bytes.Content, "Pid:") || bytes.NextOffset != int64(len(bytes.Content)) {
		t.Fatalf("byte mode: eof %v, next %d, %d bytes", bytes.EOF, bytes.NextOffset, len(bytes.Content))
	}
}

// A resource read of a FIFO is refused before the open that would wait for a writer.
func TestFileResourceRefusesNamedPipe(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	cs := connect(t)
	done := make(chan error, 1)
	go func() {
		_, err := readFileResource(cs, path)
		done <- err
	}()
	select {
	case err := <-done:
		if err == nil || !strings.Contains(err.Error(), "is a named pipe; fs_read reads regular files only") {
			t.Fatalf("error %v", err)
		}
	case <-time.After(10 * time.Second):
		os.WriteFile(path, nil, 0) // Release the blocked open so the server can close.
		t.Fatal("the resource read of a named pipe did not return")
	}
}
