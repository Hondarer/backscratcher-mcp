//go:build linux

package session

import (
	"os"

	"golang.org/x/sys/unix"
)

// flushInput discards the input that the terminal f has received but nobody has read (tcflush TCIFLUSH).
func flushInput(f *os.File) { _ = unix.IoctlSetInt(int(f.Fd()), unix.TCFLSH, unix.TCIFLUSH) }
