package sshpass

import (
	"fmt"

	"golang.org/x/sys/windows"
)

// callerExe returns the executable path of pid.
func callerExe(pid int) (string, error) {
	if pid <= 0 {
		return "", fmt.Errorf("process %d", pid)
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		return "", err
	}
	defer windows.CloseHandle(h)
	n := uint32(windows.MAX_LONG_PATH)
	buf := make([]uint16, n)
	if err := windows.QueryFullProcessImageName(h, 0, &buf[0], &n); err != nil {
		return "", err
	}
	if n == 0 || int(n) > len(buf) {
		return "", fmt.Errorf("process %d: empty executable path", pid)
	}
	path := windows.UTF16ToString(buf[:int(n)])
	if path == "" {
		return "", fmt.Errorf("process %d: empty executable path", pid)
	}
	return path, nil
}
