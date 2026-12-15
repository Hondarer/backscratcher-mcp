//go:build darwin

package tools

import (
	"errors"

	"golang.org/x/sys/unix"
)

// identityOpen opens path without following a final symlink and returns the
// identity of that descriptor. A symlink is opened with O_SYMLINK so the
// comparison is the link itself, matching Lstat.
func identityOpen(path string) (fileID, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
	if errors.Is(err, unix.ELOOP) {
		fd, err = unix.Open(path, unix.O_RDONLY|unix.O_SYMLINK|unix.O_CLOEXEC, 0)
	}
	if err != nil {
		return fileID{}, err
	}
	defer unix.Close(fd)
	var st unix.Stat_t
	if err := unix.Fstat(fd, &st); err != nil {
		return fileID{}, err
	}
	return fileID{dev: uint64(st.Dev), ino: uint64(st.Ino)}, nil
}
