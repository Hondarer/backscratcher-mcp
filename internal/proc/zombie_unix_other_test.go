//go:build !windows && !linux

package proc

import (
	"os/exec"
	"strconv"
	"strings"
)

func isZombie(pid int) bool {
	out, err := exec.Command("ps", "-o", "stat=", "-p", strconv.Itoa(pid)).Output()
	return err == nil && strings.HasPrefix(strings.TrimSpace(string(out)), "Z")
}
