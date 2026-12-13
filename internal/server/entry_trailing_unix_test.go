//go:build !windows

package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// trailingFixture builds allowed/link -> outside (holding a file), and returns both.
func trailingFixture(t *testing.T) (allowed, outside, link string) {
	t.Helper()
	base := t.TempDir()
	allowed, outside = filepath.Join(base, "allowed"), filepath.Join(base, "outside")
	for _, d := range []string{allowed, outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(outside, "secret"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	link = filepath.Join(allowed, "link")
	if err := os.Symlink(outside, link); err != nil {
		t.Fatal(err)
	}
	return allowed, outside, link
}

func assertIntact(t *testing.T, outside string) {
	t.Helper()
	if b, err := os.ReadFile(filepath.Join(outside, "secret")); err != nil || string(b) != "keep" {
		t.Fatalf("outside content changed: %q, %v", b, err)
	}
}

// "link/" must never reach the directory the link points to.
func TestEntryTrailingSeparatorSymlink(t *testing.T) {
	allowed, outside, link := trailingFixture(t)
	cs := connectWith(t, policy.Options{AllowPaths: []string{allowed}}, nil)

	for _, recursive := range []bool{false, true} {
		msg := testutil.CallErr(t, cs, "fs_remove", map[string]any{"path": link + "/", "recursive": recursive})
		if !strings.Contains(msg, "trailing path separator") {
			t.Errorf("fs_remove link/ (recursive=%v): %s", recursive, msg)
		}
		assertIntact(t, outside)
	}
	if msg := testutil.CallErr(t, cs, "fs_move", map[string]any{"source": link + "/", "destination": filepath.Join(allowed, "moved")}); !strings.Contains(msg, "trailing path separator") {
		t.Errorf("fs_move source link/: %s", msg)
	}
	if msg := testutil.CallErr(t, cs, "fs_move", map[string]any{"source": filepath.Join(allowed, "link"), "destination": link + "/"}); !strings.Contains(msg, "trailing path separator") {
		t.Errorf("fs_move destination link/: %s", msg)
	}
	file := filepath.Join(allowed, "file")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	if msg := testutil.CallErr(t, cs, "fs_copy", map[string]any{"source": file, "destination": link + "/", "overwrite": true}); !strings.Contains(msg, "trailing path separator") {
		t.Errorf("fs_copy destination link/: %s", msg)
	}
	if msg := testutil.CallErr(t, cs, "fs_symlink", map[string]any{"path": link + "/", "target": "x", "overwrite": true}); !strings.Contains(msg, "trailing path separator") {
		t.Errorf("fs_symlink path link/: %s", msg)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte("body")) }))
	defer srv.Close()
	cs2 := connectWith(t, policy.Options{AllowPaths: []string{allowed}, AllowHosts: []string{"127.0.0.1"}}, nil)
	if msg := testutil.CallErr(t, cs2, "net_request_http", map[string]any{"url": srv.URL, "save_to": link + "/"}); !strings.Contains(msg, "trailing path separator") {
		t.Errorf("net_request_http save_to link/: %s", msg)
	}
	assertIntact(t, outside)
	if fi, err := os.Lstat(link); err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("link was changed: %v", err)
	}
}

// The link itself, named without a trailing separator, is still removed as an entry of the allowed directory.
func TestEntryRemoveLinkItself(t *testing.T) {
	allowed, outside, link := trailingFixture(t)
	cs := connectWith(t, policy.Options{AllowPaths: []string{allowed}}, nil)
	testutil.Call[map[string]any](t, cs, "fs_remove", map[string]any{"path": link})
	if _, err := os.Lstat(link); !os.IsNotExist(err) {
		t.Errorf("link still exists: %v", err)
	}
	assertIntact(t, outside)
}

// Even without --allow-path, "home/" must not delete the home directory through a link that protectedPath cannot see.
func TestEntryTrailingSeparatorProtectedPath(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.WriteFile(filepath.Join(home, "keep"), []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	link := filepath.Join(dir, "homelink")
	if err := os.Symlink(home, link); err != nil {
		t.Fatal(err)
	}
	cs := connect(t)
	if msg := testutil.CallErr(t, cs, "fs_remove", map[string]any{"path": link + "/", "recursive": true}); !strings.Contains(msg, "trailing path separator") {
		t.Errorf("fs_remove homelink/: %s", msg)
	}
	if _, err := os.Stat(filepath.Join(home, "keep")); err != nil {
		t.Fatalf("home content removed: %v", err)
	}
}
