//go:build !windows

package server

import (
	"os/exec"
	"strconv"
	"strings"
)

// zombie reports whether pid has exited and waits to be reaped by its parent.
func zombie(pid int) bool {
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(out)), "Z")
}
