// Package ownerdir creates, restricts and checks directories and files that only the current user
// can use, and checks files that nobody else may change. It depends on no other package of this
// module.
//
// Two checks apply to files, for different purposes:
//   - OpenTrusted applies the check OpenSSH makes of the user's ~/.ssh/config: the owner is the user
//     or a system account and nobody else can write to the file. Others may read it. It is for a
//     file without secrets that the user prepared (the connection profiles).
//   - OpenPrivate requires that only the user can use the file, as Verify does for a directory. On
//     Windows, Administrators (also as the owner), SYSTEM and the creator owner are accepted too. It
//     is for a file that holds a secret (the ssh-pass password files, connect --password-file).
package ownerdir

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// ErrBadPermissions is wrapped by the errors of OpenTrusted and OpenPrivate for a file whose owner
// or permissions fail the check. The message continues with the path and the reason.
var ErrBadPermissions = errors.New("bad owner or permissions on")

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
