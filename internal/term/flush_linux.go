//go:build linux

package term

import (
	"os"

	"golang.org/x/sys/unix"
)

// FlushInput discards the input that the terminal f has received but nobody has read (tcflush TCIFLUSH).
func FlushInput(f *os.File) { _ = unix.IoctlSetInt(int(f.Fd()), unix.TCFLSH, unix.TCIFLUSH) }
