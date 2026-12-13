//go:build !windows

package routeproxy

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

// ownerOnly is a no-op on Unix: the tests create password files with mode 0600.
func ownerOnly(*testing.T, string) {}

// TestPasswordFilePermissions checks that a password file is for its owner alone: any permission
// for the group or others is refused.
func TestPasswordFilePermissions(t *testing.T) {
	for _, tt := range []struct {
		mode os.FileMode
		ok   bool
	}{
		{0o600, true},
		{0o400, true},
		{0o640, false},
		{0o604, false},
		{0o644, false},
		{0o664, false},
		{0o602, false},
		{0o666, false},
	} {
		path := filepath.Join(t.TempDir(), "p")
		if err := os.WriteFile(path, []byte("pw\n"), 0o600); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(path, tt.mode); err != nil {
			t.Fatal(err)
		}
		_, err := readPasswordFile(path)
		if tt.ok && err != nil {
			t.Errorf("mode %04o rejected: %v", tt.mode, err)
		}
		if !tt.ok && (!errors.Is(err, ownerdir.ErrBadPermissions) || !strings.Contains(err.Error(), "chmod 600")) {
			t.Errorf("mode %04o: err = %v, want a permission error with the chmod 600 hint", tt.mode, err)
		}
	}
}

// TestPasswordFileNotRegular checks that a link to a private file is refused, as OpenPrivate does.
func TestPasswordFileNotRegular(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real")
	if err := os.WriteFile(target, []byte("pw\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Fatal(err)
	}
	if _, err := readPasswordFile(link); !errors.Is(err, ownerdir.ErrBadPermissions) {
		t.Errorf("link: err = %v, want a permission error", err)
	}
}
