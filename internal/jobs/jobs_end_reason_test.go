package jobs

import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// TestEndReason checks the four ways a job ends, and a signal followed by the timeout, for a pipe job and a pty job.
// The named signal is terminate (SIGTERM). Windows has no process-group signal other than kill.
func TestEndReason(t *testing.T) {
	for _, pty := range []bool{false, true} {
		name := "pipe"
		if pty {
			name = "pty"
		}
		t.Run(name, func(t *testing.T) {
			t.Run("timeout", func(t *testing.T) { testEndTimeout(t, pty) })
			t.Run("stop", func(t *testing.T) { testEndStop(t, pty) })
			t.Run("signal", func(t *testing.T) { testEndSignal(t, pty) })
			t.Run("signal then timeout", func(t *testing.T) { testEndSignalThenTimeout(t, pty) })
			t.Run("exit", func(t *testing.T) { testEndExit(t, pty) })
		})
	}
}

func testEndTimeout(t *testing.T, pty bool) {
	t.Helper()
	m := testManager(t)
	j := startEndJob(t, m, holdSpec(), pty, 2*time.Second)
	if !j.Status().Running {
		t.Fatal("job ended before the timeout")
	}
	st := waitJob(t, j)
	assertEnd(t, st, false, true, "")
	// job_stop after the timeout keeps timed_out and does not record a signal.
	j.Stop(5 * time.Second)
	assertEnd(t, j.Status(), false, true, "")
}

func testEndStop(t *testing.T, pty bool) {
	t.Helper()
	m := testManager(t)
	j := startEndJob(t, m, holdSpec(), pty, 0)
	if !j.Status().Running {
		t.Fatal("job ended before job_stop")
	}
	// Default job_stop, whether the signal is omitted or kill, calls Stop.
	j.Stop(10 * time.Second)
	assertEnd(t, j.Status(), false, false, "kill")
}

func testEndSignal(t *testing.T, pty bool) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("process-group signals other than kill are not supported on Windows")
	}
	m := testManager(t)
	j := startEndJob(t, m, holdSpec(), pty, 0)
	if !j.Status().Running {
		t.Fatal("job ended before job_stop")
	}
	if err := j.Signal("terminate"); err != nil {
		t.Fatal(err)
	}
	st := waitJob(t, j)
	assertEnd(t, st, false, false, "terminate")
	// job_stop on a job that has already ended does not replace the signal.
	j.Stop(5 * time.Second)
	assertEnd(t, j.Status(), false, false, "terminate")
}

// testEndSignalThenTimeout checks that a signal sent before the timeout stays next to timed_out.
func testEndSignalThenTimeout(t *testing.T, pty bool) {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("process-group signals other than kill are not supported on Windows")
	}
	m := testManager(t)
	// The job ignores the signal, so only the timeout ends it.
	spec := proc.Spec{Argv: []string{"sh", "-c", "trap '' TERM; echo ready; sleep 60"}}
	j := startEndJob(t, m, spec, pty, 3*time.Second)
	for out := ""; !strings.Contains(out, "ready"); out, _, _ = j.Read(0, 1<<10) {
		select {
		case <-j.Done():
			t.Fatalf("job ended before it was ready: %+v", j.Status())
		case <-time.After(10 * time.Millisecond):
		}
	}
	if err := j.Signal("terminate"); err != nil {
		t.Fatal(err)
	}
	assertEnd(t, waitJob(t, j), false, true, "terminate")
	// job_stop after the timeout changes neither field.
	j.Stop(5 * time.Second)
	assertEnd(t, j.Status(), false, true, "terminate")
}

func testEndExit(t *testing.T, pty bool) {
	t.Helper()
	m := testManager(t)
	j := startEndJob(t, m, exitSpec(), pty, 0)
	st := waitJob(t, j)
	assertEnd(t, st, false, false, "")
	j.Stop(5 * time.Second)
	assertEnd(t, j.Status(), false, false, "")
	m.StopAll(5 * time.Second)
	assertEnd(t, j.Status(), false, false, "")
}

func testManager(t *testing.T) *Manager {
	t.Helper()
	m := NewManager(proc.DefaultShell("powershell"), 1<<20)
	t.Cleanup(func() { m.StopAll(5 * time.Second) })
	return m
}

func startEndJob(t *testing.T, m *Manager, spec proc.Spec, pty bool, timeout time.Duration) *Job {
	t.Helper()
	opt := StartOptions{PTY: pty, Timeout: timeout}
	if pty {
		opt.Cols, opt.Rows = 80, 24
	}
	j, err := m.Start(spec, opt)
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func holdSpec() proc.Spec {
	if runtime.GOOS == "windows" {
		return proc.Spec{Argv: []string{"ping", "-n", "60", "127.0.0.1"}}
	}
	return proc.Spec{Argv: []string{"sleep", "60"}}
}

func exitSpec() proc.Spec {
	if runtime.GOOS == "windows" {
		return proc.Spec{Argv: []string{"cmd", "/d", "/c", "exit", "0"}}
	}
	return proc.Spec{Argv: []string{"true"}}
}

func waitJob(t *testing.T, j *Job) Status {
	t.Helper()
	select {
	case <-j.Done():
	case <-time.After(20 * time.Second):
		t.Fatalf("job did not end: %+v", j.Status())
	}
	return j.Status()
}

func assertEnd(t *testing.T, st Status, running, timedOut bool, signal string) {
	t.Helper()
	if st.Running != running || st.TimedOut != timedOut || st.Signal != signal {
		t.Fatalf("got running=%v timed_out=%v signal=%q; want running=%v timed_out=%v signal=%q",
			st.Running, st.TimedOut, st.Signal, running, timedOut, signal)
	}
	if !running && st.ExitCode == nil {
		t.Fatal("exit_code missing after the job ended")
	}
	raw, err := json.Marshal(st)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err := json.Unmarshal(raw, &fields); err != nil {
		t.Fatal(err)
	}
	_, hasTimeout := fields["timed_out"]
	gotSignal, hasSignal := fields["signal"]
	if hasTimeout != timedOut || hasSignal != (signal != "") || (hasSignal && gotSignal != signal) {
		t.Fatalf("json %s", raw)
	}
}
