//go:build !windows

package sshpass

import (
	"fmt"
	"os"
	"syscall"

	"github.com/hondarer/remote-hands-mcp/internal/ownerdir"
)

// protect stores the password as plain text; the file is readable only by the user.
func protect(password string) (string, error) { return password, nil }

// unprotect returns the stored password as is.
func unprotect(data string) (string, error) { return data, nil }

// secureFile does nothing: os.CreateTemp creates the file with mode 0600.
func secureFile(string) error { return nil }

// ensureDir creates the password directory for the current user only. An existing directory must
// belong to the user and grant nobody else access.
func ensureDir(dir string) error { return ownerdir.Ensure(dir) }

// checkStore verifies the password directory and the password file: both must belong to the current
// user and grant nobody else access, since the file holds the password as plain text.
func checkStore(dir, path string) error {
	if err := ownerdir.Verify(dir); err != nil {
		return err
	}
	fi, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !fi.Mode().IsRegular() {
		return fmt.Errorf("password file %s is not a regular file", path)
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Getuid() {
		return fmt.Errorf("password file %s belongs to another user (uid %d)", path, st.Uid)
	}
	if perm := fi.Mode().Perm(); perm&0o077 != 0 {
		return fmt.Errorf("password file %s is accessible to other users (mode %04o); run chmod 600 on it", path, perm)
	}
	return nil
}
