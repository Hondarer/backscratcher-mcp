//go:build linux || darwin

package term

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/creack/pty"
	"golang.org/x/sys/unix"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// TestFlushInputDiscardsUnreadInput checks that FlushInput drops bytes the terminal has
// already received, and that bytes written after the flush are still read.
func TestFlushInputDiscardsUnreadInput(t *testing.T) {
	controller, tty, err := pty.Open()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		controller.Close()
		tty.Close()
	})
	if err := nonCanonical(tty); err != nil {
		t.Fatal(err)
	}

	writeAll(t, controller, "y\n")
	waitReadable(t, tty, `terminal did not receive "y\n"`)
	FlushInput(tty)

	writeAll(t, controller, "n\n")
	waitReadable(t, tty, `terminal did not receive "n\n"`)
	got := readPending(t, tty)
	if strings.Contains(got, "y") || got != "n\n" {
		t.Fatalf("read %q after FlushInput, want %q and no %q", got, "n\n", "y")
	}
}

// nonCanonical turns off canonical processing so input is queued as it is written, and
// asks for two bytes (VMIN) before a read returns a partial line. The caller writes the
// whole line before waiting until the terminal is readable. Echo is off so an unread echo
// cannot fill the controller and block the next write. Newlines are not translated.
func nonCanonical(f *os.File) error {
	fd := int(f.Fd())
	state, err := unix.IoctlGetTermios(fd, ioctlGetTermios)
	if err != nil {
		return err
	}
	state.Lflag &^= unix.ICANON | unix.ECHO | unix.ECHOE | unix.ECHOK | unix.ECHONL
	state.Iflag &^= unix.INLCR | unix.IGNCR
	state.Iflag |= unix.ICRNL
	state.Cc[unix.VMIN] = 2
	state.Cc[unix.VTIME] = 0
	return unix.IoctlSetTermios(fd, ioctlSetTermios, state)
}

func writeAll(t *testing.T, f *os.File, s string) {
	t.Helper()
	n, err := f.Write([]byte(s))
	if err != nil {
		t.Fatal(err)
	}
	if n != len(s) {
		t.Fatalf("wrote %d bytes of %q, want %d", n, s, len(s))
	}
}

func waitReadable(t *testing.T, f *os.File, msg string) {
	t.Helper()
	fd := int(f.Fd())
	var pollErr error
	testutil.WaitFor(t, 2*time.Second, msg, func() bool {
		ok, err := inputReady(fd)
		pollErr = err
		return ok
	})
	if pollErr != nil {
		t.Fatal(pollErr)
	}
}

func inputReady(fd int) (bool, error) {
	fds := []unix.PollFd{{Fd: int32(fd), Events: unix.POLLIN}}
	n, err := unix.Poll(fds, 0)
	if errors.Is(err, unix.EINTR) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return n > 0 && fds[0].Revents&unix.POLLIN != 0, nil
}

// readPending reads until a newline or a "y" arrives. The terminal is already readable,
// so this collects the queued line rather than waiting out a fixed delay.
func readPending(t *testing.T, f *os.File) string {
	t.Helper()
	var got []byte
	buf := make([]byte, 64)
	deadline := time.Now().Add(2 * time.Second)
	for !strings.Contains(string(got), "\n") && !strings.Contains(string(got), "y") {
		remain := time.Until(deadline)
		if remain <= 0 {
			t.Fatalf("timed out reading the terminal; got %q", got)
		}
		if err := f.SetReadDeadline(time.Now().Add(remain)); err != nil {
			t.Fatal(err)
		}
		n, err := f.Read(buf)
		got = append(got, buf[:n]...)
		if n > 0 && (strings.Contains(string(got), "\n") || strings.Contains(string(got), "y")) {
			break
		}
		if err != nil {
			t.Fatalf("read: %v; got %q", err, got)
		}
	}
	return string(got)
}
