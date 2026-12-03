//go:build !windows

package sshpass

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The password is stored as plain text, so a password file or directory that other users can read is
// refused instead of used.
func TestStoreRefusesWidePermissions(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "pw")
	t.Setenv(dirEnv, dir)
	if err := Set("alice@hop1", "s3cret"); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, fileName("alice@hop1"))
	if pw, found, err := Get("alice@hop1"); err != nil || !found || pw != "s3cret" {
		t.Fatalf("Get = %q %v %v", pw, found, err)
	}

	for _, mode := range []os.FileMode{0o644, 0o640, 0o604} {
		if err := os.Chmod(file, mode); err != nil {
			t.Fatal(err)
		}
		if _, _, err := Get("alice@hop1"); err == nil || !strings.Contains(err.Error(), "chmod 600") {
			t.Errorf("file mode %04o: err = %v, want a chmod 600 hint", mode, err)
		}
	}
	if err := os.Chmod(file, 0o600); err != nil {
		t.Fatal(err)
	}

	if err := os.Chmod(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Get("alice@hop1"); err == nil || !strings.Contains(err.Error(), "chmod 700") {
		t.Errorf("directory mode 0755: err = %v, want a chmod 700 hint", err)
	}
	if err := Set("bob@hop2", "x"); err == nil {
		t.Error("Set stored a password in a directory that other users can read")
	}
	if err := os.Chmod(dir, 0o700); err != nil {
		t.Fatal(err)
	}
	if pw, found, err := Get("alice@hop1"); err != nil || !found || pw != "s3cret" {
		t.Fatalf("after fixing the modes, Get = %q %v %v", pw, found, err)
	}
}

func TestStoreRefusesASymbolicLink(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "pw")
	t.Setenv(dirEnv, dir)
	if err := Set("alice@hop1", "s3cret"); err != nil {
		t.Fatal(err)
	}
	other := filepath.Join(t.TempDir(), "other")
	if err := os.WriteFile(other, []byte("planted\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	file := filepath.Join(dir, fileName("alice@hop1"))
	os.Remove(file)
	if err := os.Symlink(other, file); err != nil {
		t.Skip(err)
	}
	if _, _, err := Get("alice@hop1"); err == nil || !strings.Contains(err.Error(), "not a regular file") {
		t.Errorf("err = %v, want a refusal of the link", err)
	}
}
