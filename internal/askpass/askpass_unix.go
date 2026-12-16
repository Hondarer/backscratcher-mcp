//go:build !windows

// Package askpass lets exec_sudo pass a password to sudo -A through backscratcher itself.
package askpass

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"
)

// askpassEnv holds the FIFO path used by sudo -A (see Env).
const askpassEnv = "BACKSCRATCHER_ASKPASS"

// passwordTries is the number of password lines handed to sudo (up to 3 prompts).
const passwordTries = 3

// Serve runs backscratcher as the sudo -A askpass helper when invoked by exec_sudo,
// reading one line from the BACKSCRATCHER_ASKPASS FIFO and writing it to stdout.
// If ran is true, the caller must exit with code.
//
// Because sudo closes descriptors above stderr before invoking the helper and env vars are visible
// to other processes, the password is handed over through a 0600 FIFO inside a 0700 directory for the
// duration of the command; it is written only when this helper opens the FIFO (see EnvContext). Requiring a single non-flag argument (the prompt passed by sudo) prevents a nested
// backscratcher process from acting as the helper when sudo preserves the environment.
func Serve() (ran bool, code int) {
	path := os.Getenv(askpassEnv)
	if path == "" || len(os.Args) != 2 || strings.HasPrefix(os.Args[1], "-") {
		return false, 0
	}
	// Time out if sudo prompts more times than passwords are handed out.
	deadline := time.Now().Add(5 * time.Second)
	var f *os.File
	for {
		var err error
		f, err = os.OpenFile(path, os.O_RDONLY|syscall.O_NONBLOCK, 0)
		if err == nil {
			break
		}
		// The feeder replaces the FIFO between two lines; the path is missing for a moment.
		if !errors.Is(err, os.ErrNotExist) || time.Now().After(deadline) {
			fmt.Fprintln(os.Stderr, "backscratcher askpass:", err)
			return true, 1
		}
		time.Sleep(2 * time.Millisecond)
	}
	defer f.Close()
	f.SetReadDeadline(deadline)
	var line []byte
	b := make([]byte, 1)
	for {
		// Read one byte at a time; the line is the only thing in the pipe for this reader.
		n, err := f.Read(b)
		if n == 0 && (errors.Is(err, syscall.EAGAIN) || errors.Is(err, syscall.EWOULDBLOCK) || (errors.Is(err, io.EOF) && len(line) == 0)) {
			// No writer or data yet (on macOS, O_NONBLOCK FIFO reads can return EAGAIN).
			if time.Now().After(deadline) {
				fmt.Fprintln(os.Stderr, "backscratcher askpass: no password was handed out")
				return true, 1
			}
			time.Sleep(2 * time.Millisecond)
			continue
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "backscratcher askpass:", err)
			return true, 1
		}
		if b[0] == '\n' {
			break
		}
		line = append(line, b[0])
	}
	os.Stdout.Write(append(line, '\n'))
	return true, 0
}

// maxPasswordBytes bounds the password so that its line is written to the FIFO in one atomic write
// (PIPE_BUF is at least 4096 bytes on every Unix).
const maxPasswordBytes = 4000

// CheckPassword rejects a password that cannot be passed as one line: a line break would split it,
// and the rest would reach sudo as another answer.
func CheckPassword(password string) error {
	if strings.ContainsAny(password, "\r\n") {
		return errors.New("the password cannot contain a line break")
	}
	if len(password) > maxPasswordBytes {
		return fmt.Errorf("the password is longer than %d bytes", maxPasswordBytes)
	}
	return nil
}

// Env creates the sudo -A FIFO and returns the sudo environment and a cleanup function. It is
// EnvContext with a context that never ends.
func Env(password string) (env map[string]string, cleanup func(), err error) {
	return EnvContext(context.Background(), password)
}

// EnvContext creates the sudo -A FIFO and returns the sudo environment and a cleanup function.
//
// The password is not stored in the FIFO. A goroutine hands one line to each process that opens the
// FIFO for reading (at most passwordTries of them), so no copy of the password waits in the kernel
// while the command runs. The goroutine ends, and the FIFO is removed, when ctx ends or cleanup is
// called; cleanup waits for it and may be called more than once.
func EnvContext(ctx context.Context, password string) (env map[string]string, cleanup func(), err error) {
	if err := CheckPassword(password); err != nil {
		return nil, nil, err
	}
	exe, err := os.Executable()
	if err != nil {
		return nil, nil, err
	}
	dir, err := os.MkdirTemp("", "backscratcher-askpass-") // mode 0700
	if err != nil {
		return nil, nil, err
	}
	fifo := filepath.Join(dir, "password")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		os.RemoveAll(dir)
		return nil, nil, err
	}
	stop := make(chan struct{})
	exited := make(chan struct{})
	go func() {
		defer close(exited)
		feed(fifo, password+"\n", stop)
	}()
	var once sync.Once
	cleanup = func() {
		once.Do(func() {
			close(stop)
			// The feeder may be blocked opening the FIFO until some reader opens it: be that
			// reader, again until the feeder has noticed stop.
			for done := false; !done; {
				if r, err := os.OpenFile(fifo, os.O_RDONLY|syscall.O_NONBLOCK, 0); err == nil {
					r.Close()
				}
				select {
				case <-exited:
					done = true
				case <-time.After(time.Millisecond):
				}
			}
			os.RemoveAll(dir)
		})
	}
	go func() {
		select {
		case <-ctx.Done():
			cleanup()
		case <-exited:
		}
	}()
	return map[string]string{"SUDO_ASKPASS": exe, askpassEnv: fifo}, cleanup, nil
}

// feed gives line to each of up to passwordTries readers of the FIFO, one reader per line, and
// returns when they are served or stop is closed.
//
// A reader that is served may still hold the FIFO open when feed returns to open it again, which
// would hand it a second line that nobody reads. So once a reader has opened the FIFO, and before
// it is given its line, a new FIFO is renamed over the path for the next line: a reader of the old
// one is not served again, and the next reader, which starts only after this one has its line,
// opens the new one rather than the old one, which no longer has a writer.
func feed(fifo, line string, stop <-chan struct{}) {
	for i := range passwordTries {
		w, err := os.OpenFile(fifo, os.O_WRONLY, 0) // blocks until a reader opens the FIFO
		if err != nil {
			return
		}
		select {
		case <-stop:
			w.Close()
			return
		default:
		}
		if i < passwordTries-1 {
			next := fifo + ".next"
			os.Remove(next)
			if syscall.Mkfifo(next, 0o600) != nil || os.Rename(next, fifo) != nil {
				w.Close()
				return
			}
		}
		w.WriteString(line) // a reader that went away (EPIPE) before taking the line is served again by the next try
		w.Close()
	}
}
