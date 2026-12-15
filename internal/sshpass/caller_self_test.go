//go:build linux || darwin || windows

package sshpass

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The running process can name its own executable, and that executable is not ssh, so the real
// check refuses it.
func TestCallerExeOfThisProcess(t *testing.T) {
	prevLook := lookupCallerExe
	prevWin := sshBasenameWindows
	lookupCallerExe = callerExe
	sshBasenameWindows = runtime.GOOS == "windows"
	t.Cleanup(func() {
		lookupCallerExe = prevLook
		sshBasenameWindows = prevWin
	})

	got, err := callerExe(os.Getpid())
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	got, err = filepath.EvalSymlinks(got)
	if err != nil {
		t.Fatal(err)
	}
	want, err = filepath.EvalSymlinks(want)
	if err != nil {
		t.Fatal(err)
	}
	if runtime.GOOS == "windows" {
		if !strings.EqualFold(got, want) {
			t.Errorf("callerExe = %q, executable = %q", got, want)
		}
	} else if got != want {
		t.Errorf("callerExe = %q, executable = %q", got, want)
	}
	if err := verifySSHCaller(os.Getpid()); err == nil || !strings.Contains(err.Error(), "caller is ") {
		t.Fatalf("verifySSHCaller(self) = %v; this process is not ssh", err)
	}
}
