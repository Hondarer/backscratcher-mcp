package session

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"

	"golang.org/x/sys/windows"

	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

// defaultDir is %LOCALAPPDATA%\backscratcher\sessions.
func defaultDir() (string, error) {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		var err error
		if base, err = os.UserCacheDir(); err != nil {
			return "", err
		}
	}
	dir := filepath.Join(base, "backscratcher", "sessions")
	return dir, ownerdir.Ensure(dir)
}

// startDetached starts the command from newCmd without a window, in a process group of its own,
// so that Ctrl+C in the shell that ran session start --detach does not reach it. It also leaves
// the job object of that shell when the job allows it, because closing the job would otherwise
// end the session.
func startDetached(newCmd func() *exec.Cmd) (*exec.Cmd, error) {
	flags := uint32(windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW)
	cmd := newCmd()
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags | windows.CREATE_BREAKAWAY_FROM_JOB}
	if err := cmd.Start(); err == nil {
		return cmd, nil
	}
	// The job does not permit breakaway.
	cmd = newCmd()
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: flags}
	return cmd, cmd.Start()
}

// lockExclusive takes an exclusive lock on f without waiting, or returns errLocked.
func lockExclusive(f *os.File) error {
	err := windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, new(windows.Overlapped))
	if errors.Is(err, windows.ERROR_LOCK_VIOLATION) {
		return errLocked
	}
	return err
}

// createLog creates or truncates a detached session's log for writing. The handle allows
// FILE_SHARE_DELETE, so that the next session start --detach can rename the log to NAME.log.1
// while a process that inherited the handle (a stopped session that has not exited yet, or its
// target) still holds it. os.OpenFile does not allow that, and the rename would fail.
func createLog(path string) (*os.File, error) {
	return openShared(path, windows.GENERIC_WRITE, windows.CREATE_ALWAYS)
}

// openLog opens a session log for reading. Like createLog, it allows FILE_SHARE_DELETE, so that
// reading a log does not make the rotation of the next session start --detach fail.
func openLog(path string) (*os.File, error) {
	return openShared(path, windows.GENERIC_READ, windows.OPEN_EXISTING)
}

// openShared opens path with every share mode. The handle is not inheritable; os/exec makes it
// inheritable only for the child it is passed to.
func openShared(path string, access, disposition uint32) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	h, err := windows.CreateFile(name, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, disposition, windows.FILE_ATTRIBUTE_NORMAL, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}
