package bridge

import (
	"errors"
	"os/exec"
	"runtime"
	"testing"
	"time"
)

// startProcess starts a command with the process transport and returns its counted input.
func startProcess(t *testing.T, name string, args ...string) (*process, *processInput) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("uses POSIX commands")
	}
	p := &process{cmd: exec.Command(name, args...)}
	_, in, err := p.start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.cmd.Process.Kill() })
	return p, in
}

func shortTerminateWait(t *testing.T) {
	t.Helper()
	old := terminateWait
	terminateWait = 100 * time.Millisecond
	t.Cleanup(func() { terminateWait = old })
}

func TestProcessInputCloseTwiceReturnsTheFirstResult(t *testing.T) {
	shortTerminateWait(t)
	t.Run("exits when the input is closed", func(t *testing.T) {
		_, in := startProcess(t, "cat")
		first := in.Close()
		if first != nil {
			t.Fatalf("first Close = %v, want nil", first)
		}
		if second := in.Close(); second != first {
			t.Errorf("second Close = %v, want %v", second, first)
		}
	})
	t.Run("terminated", func(t *testing.T) {
		_, in := startProcess(t, "sleep", "30")
		first := in.Close()
		if first == nil {
			t.Fatal("first Close = nil, want the exit status of a terminated command")
		}
		if second := in.Close(); second != first {
			t.Errorf("second Close = %v, want %v", second, first)
		}
	})
}

func TestProcessStreamCloseIsIdempotentAcrossEntries(t *testing.T) {
	shortTerminateWait(t)
	if runtime.GOOS == "windows" {
		t.Skip("uses POSIX commands")
	}
	p := &process{cmd: exec.Command("sleep", "30")}
	stdout, in, err := p.start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = p.cmd.Process.Kill() })
	s := &processStream{r: stdout, w: in}
	first := in.Close() // the MCP writer's entry
	if first == nil {
		t.Fatal("first Close = nil")
	}
	if got := s.Close(); got != first {
		t.Errorf("stream Close = %v, want %v", got, first)
	}
	if got := in.Close(); got != first {
		t.Errorf("input Close = %v, want %v", got, first)
	}
}

// failingCloser fails to close the input; the child's input stays open.
type failingCloser struct{ err error }

func (f failingCloser) Close() error { return f.err }

func TestProcessInputReapsWhenClosingStdinFails(t *testing.T) {
	shortTerminateWait(t)
	p, in := startProcess(t, "cat") // cat does not exit while its input stays open
	closeErr := errors.New("boom")
	realStdin := in.stdin
	in.stdin = failingCloser{closeErr}
	t.Cleanup(func() { _ = realStdin.Close() })

	start := time.Now()
	err := in.Close()
	if err == nil || err.Error() != "closing stdin: boom" {
		t.Fatalf("Close = %v, want the stdin error", err)
	}
	if time.Since(start) > 5*time.Second {
		t.Errorf("Close took %v", time.Since(start))
	}
	if p.cmd.ProcessState == nil {
		t.Fatal("the command was not reaped (Wait was not called)")
	}
	if again := in.Close(); again != err {
		t.Errorf("second Close = %v, want %v", again, err)
	}
}
