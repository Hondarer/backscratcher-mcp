package session

import (
	"os"

	"golang.org/x/sys/windows"
)

var procFlushConsoleInputBuffer = windows.NewLazySystemDLL("kernel32.dll").NewProc("FlushConsoleInputBuffer")

// flushInput discards the input records that the console f has received but nobody has read.
func flushInput(f *os.File) { _, _, _ = procFlushConsoleInputBuffer.Call(f.Fd()) }
