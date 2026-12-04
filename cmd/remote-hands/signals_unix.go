//go:build !windows

package main

import (
	"os/signal"
	"syscall"
)

// ignoreBrokenPipe makes a write to a broken pipe on standard output or error return an error
// instead of ending the process with SIGPIPE, which would skip the cleanup at the end of run.
func ignoreBrokenPipe() { signal.Ignore(syscall.SIGPIPE) }
