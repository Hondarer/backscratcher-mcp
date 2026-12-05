//go:build !windows

package term

import "golang.org/x/sys/unix"

// IsTerminalHandle reports whether the file descriptor fd is a terminal.
func IsTerminalHandle(fd uintptr) bool {
	_, err := unix.IoctlGetWinsize(int(fd), unix.TIOCGWINSZ)
	return err == nil
}
