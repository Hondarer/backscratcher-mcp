package sshpass

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// checkCaller reports whether pid may receive a stored password. The error text is the reason it
// may not. Tests replace it: Serve is called from the test process, which is not ssh.
var checkCaller = verifySSHCaller

// lookupCallerExe returns the full path of pid's executable. Tests replace it.
var lookupCallerExe = callerExe

// sshBasenameWindows selects the client file name: ssh.exe on Windows, ssh elsewhere.
// Tests set it so both names are checked on one system.
var sshBasenameWindows = runtime.GOOS == "windows"

// verifySSHCaller allows pid to receive a stored password only when its executable is named ssh
// (ssh.exe on Windows, compared without regard to case) and is a different file from this program.
// A wrapper that is this program under the name ssh fails here, so running the helper from that
// wrapper does not print the password. The same user can still point a real ssh at a server they
// control and read the password there.
func verifySSHCaller(pid int) error {
	exe, err := lookupCallerExe(pid)
	if err != nil {
		return fmt.Errorf("cannot read the caller's executable: %v", err)
	}
	if exe == "" {
		return errors.New("cannot read the caller's executable: empty path")
	}
	if !sshClientName(filepath.Base(exe)) {
		return fmt.Errorf("caller is %s", exe)
	}
	self, err := os.Executable()
	if err != nil {
		return fmt.Errorf("cannot read backscratcher's executable: %v", err)
	}
	a, err1 := os.Stat(exe)
	b, err2 := os.Stat(self)
	if err1 != nil || err2 != nil {
		if err1 == nil {
			err1 = err2
		}
		return fmt.Errorf("cannot compare the caller with backscratcher: %v", err1)
	}
	if os.SameFile(a, b) {
		return errors.New("caller is backscratcher itself")
	}
	return nil
}

// sshClientName reports whether base is the file name of the ssh client.
func sshClientName(base string) bool {
	if sshBasenameWindows {
		return strings.EqualFold(base, "ssh.exe")
	}
	return base == "ssh"
}

// parseProcargs2 returns the executable path from a macOS kern.procargs2 value.
// The value starts with a 4-byte argc; the path is the next NUL-terminated string.
// The kernel may insert NUL padding after argc so the path is aligned.
func parseProcargs2(buf []byte) (string, error) {
	if len(buf) < 4 {
		return "", errors.New("kern.procargs2 is too short")
	}
	buf = buf[4:]
	for len(buf) > 0 && buf[0] == 0 {
		buf = buf[1:]
	}
	i := bytes.IndexByte(buf, 0)
	if i <= 0 {
		return "", errors.New("kern.procargs2 has no executable path")
	}
	return string(buf[:i]), nil
}
