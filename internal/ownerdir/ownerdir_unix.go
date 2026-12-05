//go:build !windows

package ownerdir

import (
	"fmt"
	"os"
	"syscall"
)

// Restrict makes the directory at path usable by the current user only (mode 0700).
func Restrict(path string) error { return os.Chmod(path, 0700) }

// RestrictFile makes the file at path readable and writable by the current user only (mode 0600).
func RestrictFile(path string) error { return os.Chmod(path, 0600) }

// created checks a directory that Ensure has just made: its mode follows the umask.
func created(path string) error { return check(path) }

func check(path string) error {
	fi, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return fmt.Errorf("%s is not a directory", path)
	}
	if st, ok := fi.Sys().(*syscall.Stat_t); ok && int(st.Uid) != os.Getuid() {
		return fmt.Errorf("%s belongs to another user (uid %d); remove it or choose another directory", path, st.Uid)
	}
	if perm := fi.Mode().Perm(); perm&0077 != 0 {
		return fmt.Errorf("%s is accessible to other users (mode %04o); run chmod 700 on it", path, perm)
	}
	return nil
}

// OpenTrusted opens the file at path after the check OpenSSH makes of the user's ~/.ssh/config
// (readconf.c): the owner is root or the current user, and neither the group nor others may write
// to it. The check uses the opened file, so the path cannot be swapped in between.
func OpenTrusted(path string) (*os.File, error) {
	f, fi, uid, err := openStat(path)
	if err != nil {
		return nil, err
	}
	switch {
	case uid != 0 && uid != os.Getuid():
		err = fmt.Errorf("%w %s: it must be owned by you or root (owner uid %d)", ErrBadPermissions, path, uid)
	case fi.Mode().Perm()&0o022 != 0:
		err = fmt.Errorf("%w %s: mode %04o lets the group or others write to it (use chmod 600)", ErrBadPermissions, path, fi.Mode().Perm())
	default:
		return f, nil
	}
	f.Close()
	return nil, err
}

// OpenPrivate opens the file at path after checking that it is a regular file (not a link) of the
// current user that nobody else can use (no permission for the group or others).
func OpenPrivate(path string) (*os.File, error) {
	lfi, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}
	if !lfi.Mode().IsRegular() {
		return nil, fmt.Errorf("%w %s: it is not a regular file (a link is not accepted)", ErrBadPermissions, path)
	}
	f, fi, uid, err := openStat(path)
	if err != nil {
		return nil, err
	}
	switch {
	case !os.SameFile(lfi, fi):
		err = fmt.Errorf("%w %s: it changed while being opened", ErrBadPermissions, path)
	case uid != os.Getuid():
		err = fmt.Errorf("%w %s: it belongs to another user (uid %d)", ErrBadPermissions, path, uid)
	case fi.Mode().Perm()&0o077 != 0:
		err = fmt.Errorf("%w %s: mode %04o lets other users use it (run chmod 600 on it)", ErrBadPermissions, path, fi.Mode().Perm())
	default:
		return f, nil
	}
	f.Close()
	return nil, err
}

// openStat opens path and returns the file with its information and owner.
func openStat(path string) (*os.File, os.FileInfo, int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, 0, fmt.Errorf("cannot open %s: %v", path, err)
	}
	fi, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, nil, 0, fmt.Errorf("cannot open %s: %v", path, err)
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		f.Close()
		return nil, nil, 0, fmt.Errorf("%w %s: cannot read its owner", ErrBadPermissions, path)
	}
	return f, fi, int(st.Uid), nil
}
