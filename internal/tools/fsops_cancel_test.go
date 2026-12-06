package tools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func bigFile(t *testing.T, path string, size int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, make([]byte, size), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A cancelled fs_copy stops and leaves nothing it created behind.
func TestCopyCancelledLeavesNothing(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "src")
	bigFile(t, filepath.Join(src, "a", "big.bin"), 8<<20)
	bigFile(t, filepath.Join(src, "b.bin"), 1<<20)
	dst := filepath.Join(base, "dst")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	d := &Deps{}
	_, _, err := d.fsCopy(ctx, nil, FsCopyInput{Source: src, Destination: dst, Recursive: true})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if _, err := os.Lstat(dst); err == nil {
		t.Error("the destination was left behind")
	}
}

// A replacement stopped before its rename leaves the original file as it was.
func TestCopyCancelledKeepsReplacedFile(t *testing.T) {
	base := t.TempDir()
	src := filepath.Join(base, "new.bin")
	bigFile(t, src, 4<<20)
	dst := filepath.Join(base, "old.txt")
	mustWrite(t, dst, "original")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	d := &Deps{}
	if _, _, err := d.fsCopy(ctx, nil, FsCopyInput{Source: src, Destination: dst, Overwrite: true}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if got := readFile(t, dst); got != "original" {
		t.Errorf("the original file changed: %d bytes", len(got))
	}
	if m, _ := filepath.Glob(filepath.Join(base, ".old.txt.backscratcher-tmp-*")); len(m) > 0 {
		t.Errorf("temporary files left: %v", m)
	}
}

// fs_copy and fs_move check the free space of the destination before writing anything.
func TestCopyChecksSpace(t *testing.T) {
	old := freeSpace
	freeSpace = func(string) (uint64, bool) { return 1000, true }
	t.Cleanup(func() { freeSpace = old })
	base := t.TempDir()
	src := filepath.Join(base, "src")
	bigFile(t, filepath.Join(src, "f.bin"), 4000)
	d := &Deps{}
	dst := filepath.Join(base, "dst")
	if _, _, err := d.fsCopy(context.Background(), nil, FsCopyInput{Source: src, Destination: dst, Recursive: true}); err == nil || !strings.Contains(err.Error(), "not enough space") {
		t.Errorf("fs_copy: %v", err)
	}
	if _, err := os.Lstat(dst); err == nil {
		t.Error("fs_copy wrote without space")
	}
}

// A cancelled recursive fs_remove stops before removing anything more.
func TestRemoveCancelled(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "tree")
	mustWrite(t, filepath.Join(dir, "a", "f"), "x")
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	d := &Deps{}
	if _, _, err := d.fsRemove(ctx, nil, FsRemoveInput{Path: dir, Recursive: true}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
	if got := readFile(t, filepath.Join(dir, "a", "f")); got != "x" {
		t.Errorf("file = %q", got)
	}
}
