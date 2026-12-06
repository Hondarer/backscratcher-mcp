//go:build !windows

package server

import (
	"os"
	"path/filepath"
	"syscall"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// A new file gets the same permissions with and without atomic: perm less the umask.
// Not parallel: the umask belongs to the whole process.
func TestAtomicWriteNewFileUmask(t *testing.T) {
	cs := connect(t)
	for _, mask := range []int{0o022, 0o077} {
		old := syscall.Umask(mask)
		dir := t.TempDir()
		plain, atomic := filepath.Join(dir, "plain"), filepath.Join(dir, "atomic")
		testutil.Call[map[string]any](t, cs, "fs_write", map[string]any{"path": plain, "content": "x"})
		testutil.Call[map[string]any](t, cs, "fs_write", map[string]any{"path": atomic, "content": "x", "atomic": true})
		syscall.Umask(old)
		p, _ := os.Stat(plain)
		a, _ := os.Stat(atomic)
		if p.Mode().Perm() != a.Mode().Perm() {
			t.Errorf("umask %03o: mode %v without atomic, %v with atomic", mask, p.Mode().Perm(), a.Mode().Perm())
		}
	}
}

// Replacing a file in a setgid directory keeps the file's own group, not the directory's.
func TestAtomicWriteKeepsGroupInSetgidDir(t *testing.T) {
	groups, _ := os.Getgroups()
	other := -1
	for _, g := range groups {
		if g != os.Getegid() {
			other = g
			break
		}
	}
	if other < 0 {
		t.Skip("the user belongs to only one group")
	}
	dir := t.TempDir()
	if err := os.Chown(dir, -1, other); err != nil {
		t.Skipf("chgrp the directory: %v", err)
	}
	if err := os.Chmod(dir, 0o755|os.ModeSetgid); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "app.conf")
	os.WriteFile(path, []byte("old\n"), 0o644)
	if err := os.Chown(path, -1, os.Getegid()); err != nil {
		t.Fatal(err)
	}
	cs := connect(t)
	testutil.Call[map[string]any](t, cs, "fs_write", map[string]any{"path": path, "content": "new\n", "atomic": true})
	fi, _ := os.Stat(path)
	if gid := int(fi.Sys().(*syscall.Stat_t).Gid); gid != os.Getegid() {
		t.Errorf("group = %d, want %d (the directory's group is %d)", gid, os.Getegid(), other)
	}
}
