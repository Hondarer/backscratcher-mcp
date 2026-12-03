// Package ownerdir creates and checks directories that only the current user can use.
package ownerdir

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Ensure returns the directory at path, for the current user only. A missing directory is created
// (with missing parents); on Windows only a directory created here gets the owner-only DACL. An
// existing directory is not changed: it must belong to the current user and grant nobody else
// access, otherwise Ensure fails. In a shared temporary directory another user can create the path
// first and would otherwise reach what is placed inside, and a directory the user chose (a session
// directory, for example) keeps its permissions.
func Ensure(path string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	switch err := os.Mkdir(path, 0700); {
	case err == nil:
		return created(path)
	case errors.Is(err, fs.ErrExist):
		return check(path)
	default:
		return err
	}
}

// Verify checks, without creating or changing anything, that path is a directory of the current
// user that grants nobody else access (the check Ensure applies to an existing directory).
func Verify(path string) error { return check(path) }
