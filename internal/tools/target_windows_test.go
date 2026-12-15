//go:build windows

package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsFileIdentity(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "f")
	if err := os.WriteFile(path, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	a, err := readIdentity(path)
	if err != nil {
		t.Fatal(err)
	}
	b, err := readIdentity(path)
	if err != nil {
		t.Fatal(err)
	}
	if a != b {
		t.Fatalf("identity changed without a replacement: %v %v", a, b)
	}
	opened, err := identityOpen(path)
	if err != nil {
		t.Fatal(err)
	}
	if opened != a {
		t.Fatalf("handle identity %v, open identity %v", opened, a)
	}
	other := filepath.Join(dir, "g")
	if err := os.WriteFile(other, []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(other, path); err != nil {
		t.Fatal(err)
	}
	c, err := readIdentity(path)
	if err != nil {
		t.Fatal(err)
	}
	if c == a {
		t.Fatal("a replaced file kept the previous identity")
	}
}
