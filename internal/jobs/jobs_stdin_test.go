package jobs

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// blockedStdinLen is larger than a typical OS pipe buffer (64 KiB on Linux, less on
// Windows and macOS), so a single write blocks until the process reads.
const blockedStdinLen = 4 << 20

const writeWait = 200 * time.Millisecond

func blockedPayload() string { return strings.Repeat("a", blockedStdinLen) }

func stdinSnapshot(j *Job) (writing bool, pending int, open, closeRequested bool) {
	j.stdinMu.Lock()
	defer j.stdinMu.Unlock()
	return j.writing, j.pending, j.stdin != nil, j.closeRequested
}

func countAfterDelaySpec(delaySec int) proc.Spec {
	if runtime.GOOS == "windows" {
		// Read the redirected stdin handle after the delay and print the byte count.
		// $input is not used: a -Command script does not receive redirected stdin through it,
		// and enumerating it would start reading before the delay.
		script := fmt.Sprintf("Start-Sleep -Seconds %d; $ms = New-Object System.IO.MemoryStream; [Console]::OpenStandardInput().CopyTo($ms); [Console]::Out.WriteLine($ms.Length.ToString([Globalization.CultureInfo]::InvariantCulture))", delaySec)
		return proc.Spec{Argv: []string{"powershell", "-NoProfile", "-Command", script}}
	}
	return proc.Spec{Argv: []string{"sh", "-c", fmt.Sprintf("sleep %d; wc -c", delaySec)}}
}

func exitWithoutReadingSpec() proc.Spec {
	if runtime.GOOS == "windows" {
		// ping -n 3 waits about two seconds, then exits without reading stdin.
		return proc.Spec{Argv: []string{"ping", "-n", "3", "127.0.0.1"}}
	}
	return proc.Spec{Argv: []string{"sleep", "1"}}
}

func startKeptStdin(t *testing.T, m *Manager, spec proc.Spec) *Job {
	t.Helper()
	j, err := m.Start(spec, StartOptions{
		KeepStdin: true,
		Output:    textenc.Choice{Auto: true, Enc: textenc.UTF8},
	})
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func mustTimeoutWrite(t *testing.T, j *Job, data string) {
	t.Helper()
	errc := make(chan error, 1)
	start := time.Now()
	go func() { errc <- j.Write(data, writeWait) }()
	var err error
	select {
	case err = <-errc:
	case <-time.After(2 * time.Second):
		t.Fatal("Write did not time out within 2s")
	}
	if time.Since(start) > time.Second {
		t.Fatalf("timed-out Write took %s", time.Since(start))
	}
	want := "the process did not read its input within 200ms; the rest is written in the background (send close to add EOF after it)"
	if err == nil || err.Error() != want {
		t.Fatalf("Write error\n got %v\nwant %q", err, want)
	}
	writing, pending, open, _ := stdinSnapshot(j)
	if !writing || pending != len(data) || !open {
		t.Fatalf("after timeout: writing=%v pending=%d stdin open=%v", writing, pending, open)
	}
}

func waitWriterDone(t *testing.T, j *Job) {
	t.Helper()
	deadline := time.Now().Add(5 * time.Second)
	for {
		writing, _, _, _ := stdinSnapshot(j)
		if !writing {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("writer goroutine still running after the job ended")
		}
		time.Sleep(10 * time.Millisecond)
	}
}

func waitForByteCount(t *testing.T, j *Job, want int) {
	t.Helper()
	select {
	case <-j.Done():
	case <-time.After(30 * time.Second):
		data, _, _ := j.Read(0, 1<<20)
		t.Fatalf("job did not end; output %q; status %+v", data, j.Status())
	}
	data, _, _ := j.Read(0, 1<<20)
	n, ok := parseByteCount(data)
	if !ok || n != want {
		t.Fatalf("byte count %q, want %d", data, want)
	}
	if j.Status().StdinOpen {
		t.Fatal("stdin still open after the process read to EOF")
	}
}

func parseByteCount(s string) (int, bool) {
	for _, f := range strings.Fields(s) {
		n, err := strconv.Atoi(f)
		if err == nil {
			return n, true
		}
	}
	return 0, false
}

// TestWriteWhilePendingRejectsNextWrite checks that a second Write returns at once while the
// first write is blocked in the pipe.
func TestWriteWhilePendingRejectsNextWrite(t *testing.T) {
	m := testManager(t)
	j := startKeptStdin(t, m, holdSpec())
	data := blockedPayload()
	mustTimeoutWrite(t, j, data)

	errc := make(chan error, 1)
	start := time.Now()
	go func() { errc <- j.Write("more\n", 30*time.Second) }()
	var err error
	select {
	case err = <-errc:
	case <-time.After(2 * time.Second):
		t.Fatal("second Write did not return within 2s")
	}
	if time.Since(start) >= time.Second {
		t.Fatalf("second Write took %s", time.Since(start))
	}
	want := fmt.Sprintf("the previous input is still being written (%d bytes pending); retry after the process reads it, or close stdin with close", len(data))
	if err == nil || err.Error() != want {
		t.Fatalf("second Write error\n got %v\nwant %q", err, want)
	}
	if !j.Status().StdinOpen {
		t.Fatal("stdin closed while the first write is still pending")
	}
}

// TestCloseStdinWhilePendingReservesEOF checks that CloseStdin returns at once, stdin stays
// open, and the process observes EOF only after every pending byte.
func TestCloseStdinWhilePendingReservesEOF(t *testing.T) {
	m := testManager(t)
	j := startKeptStdin(t, m, countAfterDelaySpec(2))
	data := blockedPayload()
	mustTimeoutWrite(t, j, data)

	errc := make(chan error, 1)
	start := time.Now()
	go func() { errc <- j.CloseStdin() }()
	select {
	case err := <-errc:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("CloseStdin did not return within 2s")
	}
	if time.Since(start) >= time.Second {
		t.Fatalf("CloseStdin took %s", time.Since(start))
	}
	writing, pending, open, requested := stdinSnapshot(j)
	if !writing || pending != len(data) || !open || !requested {
		t.Fatalf("after CloseStdin: writing=%v pending=%d open=%v close requested=%v", writing, pending, open, requested)
	}
	if !j.Status().StdinOpen {
		t.Fatal("stdin_open is false while EOF is only reserved")
	}
	waitForByteCount(t, j, len(data))
	waitWriterDone(t, j)
}

// TestStopWhileWritePending checks that Stop returns while a write is blocked and that the
// writer goroutine finishes once the job has ended.
func TestStopWhileWritePending(t *testing.T) {
	m := testManager(t)
	j := startKeptStdin(t, m, holdSpec())
	mustTimeoutWrite(t, j, blockedPayload())

	stopped := make(chan struct{})
	go func() {
		j.Stop(30 * time.Second)
		close(stopped)
	}()
	select {
	case <-stopped:
	case <-time.After(5 * time.Second):
		t.Fatal("Stop blocked while a write was pending")
	}
	if j.Status().Running {
		t.Fatal("job still running after Stop")
	}
	if j.Status().StdinOpen {
		t.Fatal("stdin still open after Stop")
	}
	waitWriterDone(t, j)
}

// TestJobEndWhileWritePendingClosesStdin checks that a job which exits on its own does not
// block on a pending write, and that stdin is closed afterwards.
func TestJobEndWhileWritePendingClosesStdin(t *testing.T) {
	m := testManager(t)
	j := startKeptStdin(t, m, exitWithoutReadingSpec())
	mustTimeoutWrite(t, j, blockedPayload())

	select {
	case <-j.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("job end blocked while a write was pending")
	}
	deadline := time.Now().Add(2 * time.Second)
	for j.Status().StdinOpen {
		if time.Now().After(deadline) {
			t.Fatal("stdin still open after the job ended")
		}
		time.Sleep(10 * time.Millisecond)
	}
	waitWriterDone(t, j)
}
