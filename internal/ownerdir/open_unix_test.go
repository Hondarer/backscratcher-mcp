//go:build !windows

package ownerdir

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

// OpenTrusted (OpenSSH's rule) accepts a file that others can read but not write; OpenPrivate
// accepts only a file that nobody else can use.
func TestOpenTrustedAndOpenPrivate(t *testing.T) {
	path := filepath.Join(t.TempDir(), "secret")
	if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		mode             os.FileMode
		trusted, private bool
	}{
		{0o600, true, true},
		{0o400, true, true},
		{0o640, true, false},
		{0o644, true, false},
		{0o620, false, false},
		{0o602, false, false},
	} {
		if err := os.Chmod(path, tt.mode); err != nil {
			t.Fatal(err)
		}
		for name, open := range map[string]func(string) (*os.File, error){"OpenTrusted": OpenTrusted, "OpenPrivate": OpenPrivate} {
			want := tt.trusted
			if name == "OpenPrivate" {
				want = tt.private
			}
			f, err := open(path)
			if err == nil {
				f.Close()
			}
			if (err == nil) != want || (err != nil && !errors.Is(err, ErrBadPermissions)) {
				t.Errorf("%s with mode %04o = %v, want accepted %v", name, tt.mode, err, want)
			}
		}
	}
}

func TestOpenPrivateRefusesALink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(target, link); err != nil {
		t.Skip(err)
	}
	if f, err := OpenPrivate(link); err == nil {
		f.Close()
		t.Error("OpenPrivate accepted a symbolic link")
	}
}
