//go:build linux

package tools

import "golang.org/x/sys/unix"

// identityOpen opens path without following a final symlink and returns the
// identity of that descriptor. O_PATH needs no read permission and refers to
// the symlink itself when the last component is one, which is what an entry
// replacement (net_request_http save) has to compare.
func identityOpen(path string) (fileID, error) {
	fd, err := unix.Open(path, unix.O_PATH|unix.O_NOFOLLOW|unix.O_CLOEXEC, 0)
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
