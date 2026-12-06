//go:build !windows

package proc

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"slices"
	"strconv"
	"syscall"
	"time"
)

const supportsGroups = true

// killGroup kills the processes of group id, and for a terminal session also those the session's
// shell placed in groups of their own. A group running as root is killed with sudo -n: the
// askpass helper of a password given to exec_sudo is gone by then, so a host where sudo needs a
// password may keep it running.
func killGroup(id int, e group) {
	if !safeGroupID(id) {
		return
	}
	if e.session {
		killSession(id)
	}
	syscall.Kill(-id, syscall.SIGKILL)
	if e.elevated {
		elevatedKill(&Elevation{Argv: []string{"sudo", "-n"}}, id)
	}
}

// elevatedKill sends SIGKILL to process group pgid through e (sudo), waiting at most
// elevatedKillTimeout for it.
func elevatedKill(e *Elevation, pgid int) error {
	if !safeGroupID(pgid) {
		return nil
	}
	ctx, cancel := context.WithTimeout(context.Background(), elevatedKillTimeout)
	defer cancel()
	argv := append(slices.Clone(e.Argv), "kill", "-KILL", "--", "-"+strconv.Itoa(pgid))
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...)
	cmd.Env = mergeEnv(os.Environ(), e.Env)
	return cmd.Run()
}

const elevatedKillTimeout = 5 * time.Second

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

// safeGroupID rejects IDs that must never be signaled as a group: init, and backscratcher's own
// group, which signaling would kill backscratcher itself.
func safeGroupID(id int) bool {
	return id > 1 && id != syscall.Getpgrp() && id != os.Getpid()
}
