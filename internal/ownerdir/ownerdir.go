// Package ownerdir creates and checks directories that only the current user can use.
package ownerdir

import "os"

// Verify checks, without creating or changing anything, that path is a directory of the current
// user that grants nobody else access (the check Ensure applies to an existing directory). Windows
// does not support it yet.
func Verify(path string) error { return check(path) }

// Ensure creates the directory at path, with missing parents, for the current user only. An
// existing directory must belong to the current user and grant nobody else access: in a shared
// temporary directory another user can create the path first and would otherwise reach what is
// placed inside. Windows applies the owner-only DACL instead of checking.
func Ensure(path string) error {
	if err := os.MkdirAll(path, 0700); err != nil {
		return err
	}
	return check(path)
}
