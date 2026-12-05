package term

import (
	"os"

	"golang.org/x/sys/windows"
)

// IsTerminalHandle reports whether the handle fd is a console.
func IsTerminalHandle(fd uintptr) bool {
	var mode uint32
	return windows.GetConsoleMode(windows.Handle(fd), &mode) == nil
}

// FlushInput discards the input records that the console f has received but nobody has read.
func FlushInput(f *os.File) { _ = windows.FlushConsoleInputBuffer(windows.Handle(f.Fd())) }
