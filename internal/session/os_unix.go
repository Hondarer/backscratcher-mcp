//go:build !windows

package session

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// defaultDir is $XDG_RUNTIME_DIR/backscratcher/sessions, or backscratcher-UID/sessions in the
// temporary directory. macOS uses /tmp, because its per-user temporary directory is too long
// for socket paths.
func defaultDir() (string, error) {
	var base string
	if xdg := os.Getenv("XDG_RUNTIME_DIR"); xdg != "" {
		base = filepath.Join(xdg, "backscratcher")
	} else {
		tmp := os.TempDir()
		if runtime.GOOS == "darwin" {
			tmp = "/tmp"
		}
		base = filepath.Join(tmp, fmt.Sprintf("backscratcher-%d", os.Getuid()))
	}
	dir := filepath.Join(base, "sessions")
	for _, d := range []string{base, dir} {
		if err := ownerdir.Ensure(d); err != nil {
			return "", err
		}
	}
	return dir, nil
}

// fallbackRoot is the directory of the fallback directory (a variable so that tests do not use /tmp).
var fallbackRoot = "/tmp"

// fallbackDir is /tmp/backscratcher-UID/sessions, where a session goes whose socket path in the
// default directory is too long. It is not created here.
func fallbackDir() (string, bool) {
	return filepath.Join(fallbackRoot, fmt.Sprintf("backscratcher-%d", os.Getuid()), "sessions"), true
}

// startDetached starts the command from newCmd in a session of its own, without a controlling
// terminal, so that it outlives the shell that ran session start --detach.
func startDetached(newCmd func() *exec.Cmd) (*exec.Cmd, error) {
	cmd := newCmd()
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	return cmd, cmd.Start()
}

// lockExclusive takes an exclusive lock on f without waiting, or returns errLocked.
func lockExclusive(f *os.File) error {
	err := unix.Flock(int(f.Fd()), unix.LOCK_EX|unix.LOCK_NB)
	if errors.Is(err, unix.EWOULDBLOCK) {
		return errLocked
	}
	return err
}

// createLog creates or truncates a detached session's log for writing, readable only by the
// owner. A rename of the open file succeeds on these systems, so no share mode is needed.
func createLog(path string) (*os.File, error) {
	return os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0600)
}

// openLog opens a session log for reading.
func openLog(path string) (*os.File, error) {
	return os.Open(path)
}

// renameLog renames oldpath to newpath, replacing newpath even while it is open.
func renameLog(oldpath, newpath string) error {
	return os.Rename(oldpath, newpath)
}

// watchProcess returns a watch that polls proc.Alive for pid.
func watchProcess(pid int) processWatch {
	return alivePoll(pid)
}

type alivePoll int

func (pid alivePoll) waitExit(deadline time.Time) bool {
	for proc.Alive(int(pid)) {
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
	return true
}

func (alivePoll) close() {}
