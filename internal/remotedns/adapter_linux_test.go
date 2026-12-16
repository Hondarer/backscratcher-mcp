package remotedns

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

// A host with musl and no glibc is refused before any compilation.
func TestMuslHost(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ld-musl-x.so.1"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	oldMusl, oldGlibc := muslLoaders, glibcLoaders
	muslLoaders, glibcLoaders = []string{filepath.Join(dir, "ld-musl-*.so.1")}, []string{filepath.Join(dir, "ld-linux-*")}
	t.Cleanup(func() { muslLoaders, glibcLoaders = oldMusl, oldGlibc })
	if _, err := prepare(context.Background(), t.TempDir(), ""); err != errMusl {
		t.Fatalf("err = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ld-linux-x.so.2"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := prepare(context.Background(), t.TempDir(), "/nonexistent.so"); err == nil || err == errMusl {
		t.Fatalf("with glibc present: %v", err)
	}
}
