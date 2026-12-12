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

	"github.com/hondarer/backscratcher-mcp/internal/askpass"
)

const supportsGroups = true

// killGroup kills the processes of group id, and for a terminal session also those the session's
// shell placed in groups of their own. A group running as root is also killed with sudo: with sudo -A
// and a fresh askpass helper when the password of the exec_sudo call is kept, otherwise with sudo -n.
func killGroup(id int, e group) {
	if !safeGroupID(id) {
		return
	}
	if e.session {
		killSession(id)
	}
	syscall.Kill(-id, syscall.SIGKILL)
	if e.elevated {
		sudo := &Elevation{Argv: []string{"sudo", "-n"}}
		if e.password != "" {
			if env, cleanup, err := askpass.Env(e.password); err == nil {
				defer cleanup()
				sudo = &Elevation{Argv: []string{"sudo", "-A"}, Env: env}
			}
		}
		elevatedKill(sudo, id)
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
