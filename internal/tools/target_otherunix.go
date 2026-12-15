//go:build !windows && !linux && !darwin

package tools

import "golang.org/x/sys/unix"

// identityOpen opens path without following a final symlink. Platforms other
// than Linux and Darwin have no portable way to open the symlink itself; a
// symlink fails with ELOOP and the caller treats that as a changed target
// unless Lstat already showed the same link.
func identityOpen(path string) (fileID, error) {
	fd, err := unix.Open(path, unix.O_RDONLY|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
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
