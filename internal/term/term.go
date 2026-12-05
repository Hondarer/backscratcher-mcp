// Package term handles the local terminal: whether a file is a terminal (a console on Windows),
// discarding input typed ahead, and asking for a line or a password with echo off, restoring the
// terminal when a signal arrives. It depends on no other package of this module.
package term

import (
	"errors"
	"os"
)

// ErrInterrupted reports that the user interrupted a prompt (for example with Ctrl+C).
var ErrInterrupted = errors.New("password input was interrupted")

// readResult is a line read from the terminal by PromptLine.
type readResult struct {
	line string
	err  error
}

// IsTerminal reports whether f is a terminal (a console on Windows).
func IsTerminal(f *os.File) bool { return IsTerminalHandle(f.Fd()) }
