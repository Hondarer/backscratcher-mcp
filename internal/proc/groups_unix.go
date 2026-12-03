//go:build !windows

package proc

import (
	"errors"
	"os"
	"syscall"
)

const supportsGroups = true

// killGroup kills the processes of group id, and for a terminal session also those the session's
// shell placed in groups of their own.
func killGroup(id int, session bool) {
	if !safeGroupID(id) {
		return
	}
	if session {
		killSession(id)
	}
	syscall.Kill(-id, syscall.SIGKILL)
}

// groupAlive reports whether any process is left in group id (or, for a session, in session id).
func groupAlive(id int, session bool) bool {
	if !safeGroupID(id) {
		return false
	}
	if session && sessionAlive(id) {
		return true
	}
	err := syscall.Kill(-id, 0)
	return err == nil || errors.Is(err, syscall.EPERM)
}

// safeGroupID rejects IDs that must never be signaled as a group: init, and remote-hands's own
// group, which signaling would kill remote-hands itself.
func safeGroupID(id int) bool {
	return id > 1 && id != syscall.Getpgrp() && id != os.Getpid()
}
