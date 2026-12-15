//go:build !windows

package tools

import (
	"errors"
	"io/fs"
	"os"
	"syscall"

	"golang.org/x/sys/unix"
)

// readIdentity reads the device and inode Lstat reports for path.
// It does not follow a final symbolic link.
func readIdentity(path string) (fileID, error) {
	fi, err := os.Lstat(path)
	if err != nil {
		return fileID{}, err
	}
	st, ok := fi.Sys().(*syscall.Stat_t)
	if !ok {
		return fileID{}, &os.PathError{Op: "lstat", Path: path, Err: errors.New("file identity is unavailable")}
	}
	return fileID{dev: uint64(st.Dev), ino: uint64(st.Ino)}, nil
}

// openNoFollow opens path for the flags in flag and does not follow a final
// symbolic link (O_NOFOLLOW). O_TRUNC is ignored: the caller truncates only
// after the descriptor's identity has been checked, so a mismatch leaves the
// file unchanged.
func openNoFollow(path string, flag int, perm fs.FileMode) (*os.File, error) {
	flag &^= os.O_TRUNC
	fd, err := unix.Open(path, flag|unix.O_NOFOLLOW|unix.O_CLOEXEC, uint32(perm.Perm()))
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(fd), path), nil
}

func idFromFile(f *os.File) (fileID, error) {
	var st unix.Stat_t
	if err := unix.Fstat(int(f.Fd()), &st); err != nil {
		return fileID{}, err
	}
	return fileID{dev: uint64(st.Dev), ino: uint64(st.Ino)}, nil
}

func openFollowBlocked(err error) bool {
	return errors.Is(err, unix.ELOOP)
}
