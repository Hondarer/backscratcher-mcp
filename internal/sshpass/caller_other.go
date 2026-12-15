//go:build !linux && !darwin && !windows

package sshpass

import "fmt"

// callerExe cannot name the executable on this OS, so the caller check fails and a stored
// password is not sent.
func callerExe(pid int) (string, error) {
	return "", fmt.Errorf("process %d: executable path is not available on this OS", pid)
}
