package sshpass

import (
	"os"
	"strconv"
)

// callerExe returns the executable path of pid. /proc/<pid>/exe is a link to that file.
func callerExe(pid int) (string, error) {
	return os.Readlink("/proc/" + strconv.Itoa(pid) + "/exe")
}
