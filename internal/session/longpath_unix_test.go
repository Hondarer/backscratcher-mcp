//go:build !windows

package session

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// longRuntime points XDG_RUNTIME_DIR at a directory that makes the default sessions directory
// 85 bytes long: a socket of a short name fits there, one of a 32-character name does not. It
// also points the fallback root at a directory padded by extra bytes. It returns the fallback
// directory.
func longRuntime(t *testing.T, extra int) string {
	t.Helper()
	// Under /tmp, not $TMPDIR: on macOS $TMPDIR (/var/folders/...) alone leaves no room for the
	// fallback socket path.
	root, err := os.MkdirTemp("/tmp", "hl")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(root) })
	const sessions = len("/backscratcher/sessions")
	pad := 85 - len(root) - 1 - sessions
	long := filepath.Join(root, strings.Repeat("x", pad))
	if err := os.MkdirAll(long, 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv(EnvDir, "")
	t.Setenv("XDG_RUNTIME_DIR", long)
	old := fallbackRoot
	fallbackRoot = filepath.Join(root, strings.Repeat("f", extra))
	t.Cleanup(func() { fallbackRoot = old })
	if err := os.MkdirAll(fallbackRoot, 0o700); err != nil {
		t.Fatal(err)
	}
	return filepath.Join(fallbackRoot, "backscratcher-"+strconv.Itoa(os.Getuid()), "sessions")
}

func TestLongSocketPathFallsBack(t *testing.T) {
	alt := longRuntime(t, 1)
	name := strings.Repeat("a", 32)
	startServe(t, serveOptions{Name: name, Remote: backscratcher(t, policy.Options{})})
	st, err := Status(name)
	if err != nil {
		t.Fatal(err)
	}
	if st.Socket != filepath.Join(alt, name+".sock") {
		t.Errorf("socket = %s, want it in %s", st.Socket, alt)
	}
	if _, err := os.Stat(filepath.Join(alt, name+".json")); err != nil {
		t.Errorf("state file: %v", err)
	}
	if err := ownerdir.Verify(alt); err != nil {
		t.Errorf("fallback directory: %v", err)
	}
	logPath, err := sessionLog(name, false)
	if err != nil || logPath != filepath.Join(alt, name+".log") {
		t.Errorf("log path = %s, %v", logPath, err)
	}
	states, err := list()
	if err != nil || len(states) != 1 || states[0].Name != name {
		t.Errorf("list = %+v, %v", states, err)
	}
	if err := stop(name, 10*time.Second); err != nil {
		t.Fatal(err)
	}
}

// session list looks at the default directory and the fallback directory.
func TestListBothDirs(t *testing.T) {
	alt := longRuntime(t, 1)
	long := strings.Repeat("n", 32)
	startServe(t, serveOptions{Name: "s", Remote: backscratcher(t, policy.Options{})})
	startServe(t, serveOptions{Name: long, Remote: backscratcher(t, policy.Options{})})
	short, err := Status("s")
	if err != nil {
		t.Fatal(err)
	}
	if strings.HasPrefix(short.Socket, alt) {
		t.Errorf("short name socket = %s, want the default directory", short.Socket)
	}
	states, err := list()
	if err != nil || len(states) != 2 || states[0].Name != long || states[1].Name != "s" {
		t.Fatalf("list = %+v, %v", states, err)
	}
	if !strings.HasPrefix(states[0].Socket, alt) {
		t.Errorf("long name socket = %s, want it in %s", states[0].Socket, alt)
	}
}

func TestLongSocketPathStillTooLong(t *testing.T) {
	longRuntime(t, 90)
	if _, _, _, err := paths(strings.Repeat("a", 32)); err == nil || !strings.Contains(err.Error(), "too long") {
		t.Errorf("fallback too long: %v", err)
	}
}

func TestLongSocketPathWithEnvDir(t *testing.T) {
	longRuntime(t, 1)
	dir := filepath.Join(shortDir(t), strings.Repeat("y", 90))
	t.Setenv(EnvDir, dir)
	if _, _, _, err := paths("a"); err == nil || !strings.Contains(err.Error(), "too long") {
		t.Errorf("EnvDir too long: %v", err)
	}
	if _, err := os.Stat(filepath.Join(fallbackRoot, "backscratcher-"+strconv.Itoa(os.Getuid()))); err == nil {
		t.Error("the fallback directory was created although EnvDir is set")
	}
}
