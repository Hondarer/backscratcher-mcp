package sshpass

import "golang.org/x/sys/unix"

// callerExe returns the executable path of pid from kern.procargs2.
func callerExe(pid int) (string, error) {
	buf, err := unix.SysctlRaw("kern.procargs2", pid)
	if err != nil {
		return "", err
	}
	return parseProcargs2(buf)
}
