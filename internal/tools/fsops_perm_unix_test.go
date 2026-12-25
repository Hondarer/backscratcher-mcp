//go:build !windows

package tools

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// fs_copy gives the files and the directories it creates the permissions of the source, whatever the
// umask is, and leaves an existing directory as it is.
// Not parallel: the umask belongs to the whole process.
func TestCopyKeepsPermissions(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "src")
	for _, p := range []string{src, filepath.Join(src, "open"), filepath.Join(src, "readonly"), filepath.Join(src, "there")} {
		if err := os.Mkdir(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for name, perm := range map[string]fs.FileMode{"a.txt": 0o644, "run.sh": 0o775, "readonly/b.txt": 0o444} {
		p := filepath.Join(src, filepath.FromSlash(name))
		if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(p, perm); err != nil {
			t.Fatal(err)
		}
	}
	for name, perm := range map[string]fs.FileMode{"open": 0o777, "readonly": 0o555, "there": 0o755} {
		if err := os.Chmod(filepath.Join(src, name), perm); err != nil {
			t.Fatal(err)
		}
	}
	t.Cleanup(func() { os.Chmod(filepath.Join(src, "readonly"), 0o755) })

	dst := filepath.Join(dir, "dst")
	if err := os.MkdirAll(filepath.Join(dst, "there"), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dst, "run.sh"), []byte("old"), 0o600); err != nil {
		t.Fatal(err)
	}
	old := syscall.Umask(0o077)
	_, _, err := logDeps().fsCopy(context.Background(), nil, FsCopyInput{Source: src, Destination: dst, Recursive: true, Overwrite: true})
	syscall.Umask(old)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]fs.FileMode{
		"a.txt": 0o644, "run.sh": 0o775, "readonly/b.txt": 0o444, "open": 0o777,
		"readonly": 0o755, // the owner's permissions that the copy needs are added
		"there":    0o700, // it existed
	} {
		if info, err := os.Stat(filepath.Join(dst, filepath.FromSlash(name))); err != nil || info.Mode().Perm() != want {
			t.Errorf("%s: mode %v (%v), want %v", name, info.Mode().Perm(), err, want)
		}
	}
}

// A directory that fs_copy creates below a setgid directory keeps the setgid bit it inherits.
func TestCopyKeepsInheritedSetgid(t *testing.T) {
	dir := t.TempDir()
	src, parent := filepath.Join(dir, "src"), filepath.Join(dir, "parent")
	for _, p := range []string{src, parent} {
		if err := os.Mkdir(p, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Chmod(parent, 0o755|fs.ModeSetgid); err != nil {
		t.Fatal(err)
	}
	plain := filepath.Join(parent, "plain")
	if err := os.Mkdir(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	want, err := os.Stat(plain)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := logDeps().fsCopy(context.Background(), nil, FsCopyInput{Source: src, Destination: filepath.Join(parent, "dst"), Recursive: true}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.Stat(filepath.Join(parent, "dst")); err != nil || got.Mode()&fs.ModeSetgid != want.Mode()&fs.ModeSetgid {
		t.Errorf("setgid: %v (%v), a plain mkdir gives %v", got.Mode(), err, want.Mode())
	}
}
