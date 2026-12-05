//go:build darwin

package term

import (
	"os"

	"golang.org/x/sys/unix"
)

// FlushInput discards the input that the terminal f has received but nobody has read (TIOCFLUSH with FREAD).
func FlushInput(f *os.File) { _ = unix.IoctlSetPointerInt(int(f.Fd()), unix.TIOCFLUSH, 1) }
