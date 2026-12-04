package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func mustWrite(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func copyDir(t *testing.T, src, dst string, overwrite bool) error {
	t.Helper()
	info, err := os.Lstat(src)
	if err != nil {
		t.Fatal(err)
	}
	_, err = copyTree(context.Background(), src, dst, info, overwrite)
	return err
}

// Overwriting a recursive copy must replace a symbolic link in the destination, not write through it
// to whatever it points at (which may lie outside the directory the policy allowed).
func TestCopyOverwriteDoesNotFollowDestinationLinks(t *testing.T) {
	base := t.TempDir()
	if err := os.Symlink(base, filepath.Join(base, "probe")); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	src := filepath.Join(base, "src")
	mustWrite(t, filepath.Join(src, "conf"), "new")
	mustWrite(t, filepath.Join(src, "dangling"), "new")

	t.Run("file", func(t *testing.T) {
		dst := filepath.Join(base, "dst-file")
		outside := filepath.Join(base, "outside.conf")
		mustWrite(t, outside, "orig")
		mustWrite(t, filepath.Join(dst, "keep"), "keep")
		if err := os.Symlink(outside, filepath.Join(dst, "conf")); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(filepath.Join(base, "created-by-link"), filepath.Join(dst, "dangling")); err != nil {
			t.Fatal(err)
		}
		if err := copyDir(t, src, dst, true); err != nil {
			t.Fatal(err)
		}
		if got := readFile(t, outside); got != "orig" {
			t.Errorf("the file behind the link was modified: %q", got)
		}
		if _, err := os.Stat(filepath.Join(base, "created-by-link")); err == nil {
			t.Error("the target of a dangling link was created")
		}
		for _, name := range []string{"conf", "dangling"} {
			fi, err := os.Lstat(filepath.Join(dst, name))
			if err != nil || !fi.Mode().IsRegular() {
				t.Errorf("%s was not replaced by a regular file: %v %v", name, fi, err)
			}
			if got := readFile(t, filepath.Join(dst, name)); got != "new" {
				t.Errorf("%s = %q", name, got)
			}
		}
	})

	t.Run("without overwrite a link is not written through", func(t *testing.T) {
		dst := filepath.Join(base, "dst-noover")
		outside := filepath.Join(base, "outside2.conf")
		mustWrite(t, outside, "orig")
		if err := os.MkdirAll(dst, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outside, filepath.Join(dst, "conf")); err != nil {
			t.Fatal(err)
		}
		if err := copyDir(t, src, dst, false); err == nil {
			t.Error("expected an error because conf already exists")
		}
		if got := readFile(t, outside); got != "orig" {
			t.Errorf("the file behind the link was modified: %q", got)
		}
	})

	t.Run("directory replaced by a link to a directory", func(t *testing.T) {
		src := filepath.Join(base, "src-dir")
		mustWrite(t, filepath.Join(src, "sub", "f"), "new")
		dst := filepath.Join(base, "dst-dirlink")
		outsideDir := filepath.Join(base, "outside-dir")
		mustWrite(t, filepath.Join(outsideDir, "f"), "orig")
		if err := os.MkdirAll(dst, 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(outsideDir, filepath.Join(dst, "sub")); err != nil {
			t.Fatal(err)
		}
		err := copyDir(t, src, dst, true)
		if err == nil || !strings.Contains(err.Error(), "not a directory") {
			t.Errorf("err = %v, want an error naming the non-directory", err)
		}
		if got := readFile(t, filepath.Join(outsideDir, "f")); got != "orig" {
			t.Errorf("a file behind the linked directory was modified: %q", got)
		}
	})
}

func TestCopyDirectoryOverFileFailsClearly(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "src")
	mustWrite(t, filepath.Join(src, "sub", "f"), "x")
	dst := filepath.Join(base, "dst")
	mustWrite(t, filepath.Join(dst, "sub"), "i am a file")
	err := copyDir(t, src, dst, true)
	if err == nil || !strings.Contains(err.Error(), "not a directory") {
		t.Fatalf("err = %v, want an error naming the non-directory", err)
	}
	if got := readFile(t, filepath.Join(dst, "sub")); got != "i am a file" {
		t.Errorf("the file was modified: %q", got)
	}
}
