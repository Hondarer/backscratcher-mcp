package session

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"time"
	"unsafe"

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

// fallbackDir reports that there is none on Windows: paths reports a socket path that is too long as
// an error that asks for a shorter directory in BACKSCRATCHER_SESSION_DIR.
func fallbackDir() (string, bool) { return "", false }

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
// target) still holds it. os.OpenFile does not allow that, and the rename would fail. Like
// os.OpenFile with O_TRUNC, it opens with OPEN_ALWAYS and then truncates: CREATE_ALWAYS fails on
// an existing hidden or system file, and drops its attributes and alternate data streams.
func createLog(path string) (*os.File, error) {
	f, err := openShared(path, windows.GENERIC_WRITE, windows.OPEN_ALWAYS, 0)
	if err != nil {
		return nil, err
	}
	if err := f.Truncate(0); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// openLog opens a session log for reading. Like createLog, it allows FILE_SHARE_DELETE, so that
// a reader of NAME.log does not make the rotation of the next session start --detach fail. A
// reader of NAME.log.1 does not either where renameLog can use POSIX semantics; where it falls
// back to os.Rename (such as on Windows Server 2016), an open NAME.log.1 still makes the rename fail.
func openLog(path string) (*os.File, error) {
	return openShared(path, windows.GENERIC_READ, windows.OPEN_EXISTING, 0)
}

// openShared opens path with every share mode. The handle is not inheritable; os/exec makes it
// inheritable only for the child it is passed to.
func openShared(path string, access, disposition, flags uint32) (*os.File, error) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	h, err := windows.CreateFile(name, access, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, disposition, windows.FILE_ATTRIBUTE_NORMAL|flags, 0)
	if err != nil {
		return nil, &os.PathError{Op: "open", Path: path, Err: err}
	}
	return os.NewFile(uintptr(h), path), nil
}

// fileRenameInfo is FILE_RENAME_INFO with the Flags member of its union, as used with
// FileRenameInfoEx. FileName is followed by the rest of the name.
type fileRenameInfo struct {
	Flags          uint32
	RootDirectory  windows.Handle
	FileNameLength uint32
	FileName       [1]uint16
}

// renameLog renames oldpath to newpath, replacing newpath. It renames with POSIX semantics, so
// that a newpath that is still open (with FILE_SHARE_DELETE, as openLog and createLog open it) is
// replaced; os.Rename (MoveFileEx) fails then with access denied. Windows versions without
// FileRenameInfoEx (such as Windows Server 2016) and file systems without POSIX semantics refuse
// it with ERROR_INVALID_PARAMETER or ERROR_NOT_SUPPORTED, and then it falls back to os.Rename. Like os.Rename, it renames a symbolic
// link itself.
func renameLog(oldpath, newpath string) error {
	err := renamePOSIX(oldpath, newpath)
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) || errors.Is(err, windows.ERROR_NOT_SUPPORTED) {
		return os.Rename(oldpath, newpath)
	}
	return err
}

// renamePOSIX renames oldpath to newpath with SetFileInformationByHandle and FileRenameInfoEx
// (FILE_RENAME_FLAG_REPLACE_IF_EXISTS and FILE_RENAME_FLAG_POSIX_SEMANTICS).
func renamePOSIX(oldpath, newpath string) error {
	target, err := filepath.Abs(newpath)
	if err != nil {
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err}
	}
	name, err := windows.UTF16FromString(target)
	if err != nil {
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err}
	}
	src, err := windows.UTF16PtrFromString(oldpath)
	if err != nil {
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err}
	}
	h, err := windows.CreateFile(src, windows.DELETE|windows.SYNCHRONIZE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE,
		nil, windows.OPEN_EXISTING, windows.FILE_FLAG_OPEN_REPARSE_POINT, 0)
	if err != nil {
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err}
	}
	defer windows.CloseHandle(h)

	// The buffer holds the structure and the whole name, including its terminating NUL, and is
	// allocated as uint64 values so that it is aligned for the handle in the structure.
	size := unsafe.Offsetof(fileRenameInfo{}.FileName) + uintptr(len(name))*2
	buf := make([]uint64, (size+7)/8)
	info := (*fileRenameInfo)(unsafe.Pointer(&buf[0]))
	info.Flags = windows.FILE_RENAME_REPLACE_IF_EXISTS | windows.FILE_RENAME_POSIX_SEMANTICS
	info.FileNameLength = uint32(len(name)-1) * 2 // in bytes, without the NUL
	copy(unsafe.Slice(&info.FileName[0], len(name)), name)
	if err := windows.SetFileInformationByHandle(h, windows.FileRenameInfoEx, (*byte)(unsafe.Pointer(info)), uint32(size)); err != nil {
		return &os.LinkError{Op: "rename", Old: oldpath, New: newpath, Err: err}
	}
	return nil
}

// watchProcess opens a SYNCHRONIZE handle to pid, so that the wait follows this process even if
// its PID is used again after it exits. When the handle cannot be opened (the process has
// already exited, or access is denied), waitExit does not wait.
func watchProcess(pid int) processWatch {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, uint32(pid))
	if err != nil {
		h = 0
	}
	return processHandle(h)
}

type processHandle windows.Handle

func (h processHandle) waitExit(deadline time.Time) bool {
	if h == 0 {
		return true
	}
	ms := uint32(0)
	if d := time.Until(deadline); d > 0 {
		ms = uint32((d + time.Millisecond - 1) / time.Millisecond)
	}
	ev, err := windows.WaitForSingleObject(windows.Handle(h), ms)
	// A failed wait cannot tell anything more; the socket has closed, so stop does not fail on it.
	return err != nil || ev == windows.WAIT_OBJECT_0
}

func (h processHandle) close() {
	if h != 0 {
		_ = windows.CloseHandle(windows.Handle(h))
	}
}
