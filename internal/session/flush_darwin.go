//go:build darwin

package session

import (
	"os"

	"golang.org/x/sys/unix"
)

// flushInput discards the input that the terminal f has received but nobody has read (TIOCFLUSH with FREAD).
func flushInput(f *os.File) { _ = unix.IoctlSetPointerInt(int(f.Fd()), unix.TIOCFLUSH, 1) }
