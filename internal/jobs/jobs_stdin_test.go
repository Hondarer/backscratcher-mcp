package jobs

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"testing/synctest"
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
	go func() { errc <- j.Write(context.Background(), data, writeWait) }()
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

// TestWriteTimesOutWhenProcessNeverReads checks that a second Write waits out its budget
// while an earlier write is blocked, then returns the pending-input error, and that the
// wait does not hold stdinMu (CloseStdin returns during the wait).
func TestWriteTimesOutWhenProcessNeverReads(t *testing.T) {
	m := testManager(t)
	j := startKeptStdin(t, m, holdSpec())
	data := blockedPayload()
	mustTimeoutWrite(t, j, data)

	const secondWait = 150 * time.Millisecond
	errc := make(chan error, 1)
	start := time.Now()
	go func() { errc <- j.Write(context.Background(), "more\n", secondWait) }()
	// On GOMAXPROCS=1 this runs the waiter until it blocks in its select, after it has
	// released stdinMu. CloseStdin then has to take that lock.
	runtime.Gosched()
	closeStart := time.Now()
	if err := j.CloseStdin(); err != nil {
		t.Fatal(err)
	}
	if d := time.Since(closeStart); d > secondWait/2 {
		t.Fatalf("CloseStdin took %s while Write was waiting", d)
	}
	var err error
	select {
	case err = <-errc:
	case <-time.After(2 * time.Second):
		t.Fatal("second Write did not return")
	}
	if elapsed := time.Since(start); elapsed < secondWait/2 || elapsed > 2*time.Second {
		t.Fatalf("second Write took %s, want about %s", elapsed, secondWait)
	}
	want := fmt.Sprintf("the previous input is still being written (%d bytes pending); retry after the process reads it, or close stdin with close", len(data))
	if err == nil || err.Error() != want {
		t.Fatalf("second Write error\n got %v\nwant %q", err, want)
	}
	writing, pending, open, requested := stdinSnapshot(j)
	if !writing || pending != len(data) || !open || !requested {
		t.Fatalf("after timeout: writing=%v pending=%d open=%v close requested=%v", writing, pending, open, requested)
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

// gateWriter blocks each Write until the test receives the payload and acknowledges it.
// stop unblocks a Write left behind when a test fails. Create it inside a synctest bubble.
type gateWriter struct {
	wrote chan string
	ack   chan struct{}
	stop  chan struct{}
}

func newGateWriter() *gateWriter {
	return &gateWriter{
		wrote: make(chan string),
		ack:   make(chan struct{}),
		stop:  make(chan struct{}),
	}
}

func (g *gateWriter) Write(p []byte) (int, error) {
	select {
	case g.wrote <- string(p):
	case <-g.stop:
		return 0, errors.New("stopped")
	}
	select {
	case <-g.ack:
	case <-g.stop:
		return 0, errors.New("stopped")
	}
	return len(p), nil
}

func (g *gateWriter) Close() error { return nil }

func bareJob(w *gateWriter) *Job {
	ctx, cancel := context.WithCancel(context.Background())
	return &Job{
		done:   make(chan struct{}),
		stdin:  w,
		groups: proc.NewGroups(),
		cancel: cancel,
		ctx:    ctx,
	}
}

// TestWriteWaitsForPreviousAndPreservesOrder checks that a second Write blocks while the
// first is in flight, then sends its bytes after the first, in order.
func TestWriteWaitsForPreviousAndPreservesOrder(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := newGateWriter()
		defer close(g.stop)
		j := bareJob(g)
		firstErr := make(chan error, 1)
		go func() { firstErr <- j.Write(context.Background(), "first", time.Hour) }()
		synctest.Wait()
		if got := <-g.wrote; got != "first" {
			t.Fatalf("first payload %q", got)
		}
		secondErr := make(chan error, 1)
		go func() { secondErr <- j.Write(context.Background(), "second", time.Hour) }()
		synctest.Wait()
		select {
		case got := <-g.wrote:
			t.Fatalf("second write started before the first finished: %q", got)
		default:
		}
		g.ack <- struct{}{}
		synctest.Wait()
		if got := <-g.wrote; got != "second" {
			t.Fatalf("second payload %q", got)
		}
		g.ack <- struct{}{}
		synctest.Wait()
		if err := <-firstErr; err != nil {
			t.Fatal(err)
		}
		if err := <-secondErr; err != nil {
			t.Fatal(err)
		}
	})
}

// TestWaitingWritesDoNotPassEachOther checks that two Writes waiting on one in-flight
// write run one after another. The later one waits again when the other gets in first.
func TestWaitingWritesDoNotPassEachOther(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := newGateWriter()
		defer close(g.stop)
		j := bareJob(g)
		go func() { _ = j.Write(context.Background(), "first", time.Hour) }()
		synctest.Wait()
		if got := <-g.wrote; got != "first" {
			t.Fatalf("first payload %q", got)
		}
		errA := make(chan error, 1)
		errB := make(chan error, 1)
		go func() { errA <- j.Write(context.Background(), "aaa", time.Hour) }()
		go func() { errB <- j.Write(context.Background(), "bbb", time.Hour) }()
		synctest.Wait()
		g.ack <- struct{}{}
		synctest.Wait()
		got1 := <-g.wrote
		g.ack <- struct{}{}
		synctest.Wait()
		got2 := <-g.wrote
		g.ack <- struct{}{}
		synctest.Wait()
		if err := <-errA; err != nil {
			t.Fatal(err)
		}
		if err := <-errB; err != nil {
			t.Fatal(err)
		}
		if got := got1 + got2; got != "aaabbb" && got != "bbbaaa" {
			t.Fatalf("payloads %q then %q", got1, got2)
		}
	})
}

// TestWriteTimeoutWhilePreviousPending checks the wait budget and that the waiter does
// not hold stdinMu: CloseStdin returns before fake time advances, and the error is the
// pending-input error once the budget ends. The blocked writer stands in for a process
// that has not read.
func TestWriteTimeoutWhilePreviousPending(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := newGateWriter()
		defer close(g.stop)
		j := bareJob(g)
		go func() { _ = j.Write(context.Background(), "first", time.Hour) }()
		synctest.Wait()
		if got := <-g.wrote; got != "first" {
			t.Fatalf("first payload %q", got)
		}
		const wait = 200 * time.Millisecond
		errc := make(chan error, 1)
		start := time.Now()
		go func() { errc <- j.Write(context.Background(), "second", wait) }()
		synctest.Wait()
		if time.Since(start) != 0 {
			t.Fatalf("time advanced before CloseStdin: %s", time.Since(start))
		}
		closeErr := make(chan error, 1)
		go func() { closeErr <- j.CloseStdin() }()
		synctest.Wait()
		if err := <-closeErr; err != nil {
			t.Fatal(err)
		}
		if time.Since(start) != 0 {
			t.Fatalf("CloseStdin took %s; the waiter held stdinMu", time.Since(start))
		}
		time.Sleep(wait)
		err := <-errc
		if elapsed := time.Since(start); elapsed != wait {
			t.Fatalf("second Write returned after %s, want %s", elapsed, wait)
		}
		want := stdinStillWriting(len("first")).Error()
		if err == nil || err.Error() != want {
			t.Fatalf("got %v\nwant %q", err, want)
		}
		select {
		case got := <-g.wrote:
			t.Fatalf("second write was sent: %q", got)
		default:
		}
		writing, pending, open, requested := stdinSnapshot(j)
		if !writing || pending != len("first") || !open || !requested {
			t.Fatalf("after timeout: writing=%v pending=%d open=%v close requested=%v", writing, pending, open, requested)
		}
		g.ack <- struct{}{}
		synctest.Wait()
	})
}

// TestForceCloseWakesWaitingWrite checks that forceCloseStdin wakes a Write that is
// waiting for an in-flight write, even though that write is still blocked.
func TestForceCloseWakesWaitingWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := newGateWriter()
		defer close(g.stop)
		j := bareJob(g)
		go func() { _ = j.Write(context.Background(), "first", time.Hour) }()
		synctest.Wait()
		<-g.wrote
		errc := make(chan error, 1)
		go func() { errc <- j.Write(context.Background(), "second", time.Hour) }()
		synctest.Wait()
		j.forceCloseStdin()
		synctest.Wait()
		select {
		case err := <-errc:
			if !errors.Is(err, errStdinClosed) {
				t.Fatalf("got %v", err)
			}
		default:
			t.Fatal("Write still waiting after forceCloseStdin")
		}
		select {
		case got := <-g.wrote:
			t.Fatalf("second write was sent: %q", got)
		default:
		}
		g.ack <- struct{}{}
		synctest.Wait()
	})
}

// TestStopWakesWaitingWrite checks that Stop force-closes stdin and the waiting Write
// returns errStdinClosed without waiting out its budget.
func TestStopWakesWaitingWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := newGateWriter()
		defer close(g.stop)
		j := bareJob(g)
		go func() { _ = j.Write(context.Background(), "first", time.Hour) }()
		synctest.Wait()
		<-g.wrote
		errc := make(chan error, 1)
		go func() { errc <- j.Write(context.Background(), "second", time.Hour) }()
		synctest.Wait()
		stopped := make(chan struct{})
		go func() {
			j.Stop(time.Hour)
			close(stopped)
		}()
		synctest.Wait()
		select {
		case err := <-errc:
			if !errors.Is(err, errStdinClosed) {
				t.Fatalf("got %v", err)
			}
		default:
			t.Fatal("Write still waiting after Stop")
		}
		close(j.done)
		g.ack <- struct{}{}
		synctest.Wait()
		select {
		case <-stopped:
		default:
			t.Fatal("Stop did not return")
		}
	})
}

// TestCloseReservationWakesWaitingWrite checks that a Write waiting on an in-flight
// write returns errStdinClosed once a reserved CloseStdin completes, and sends nothing.
func TestCloseReservationWakesWaitingWrite(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		g := newGateWriter()
		defer close(g.stop)
		j := bareJob(g)
		go func() { _ = j.Write(context.Background(), "first", time.Hour) }()
		synctest.Wait()
		<-g.wrote
		errc := make(chan error, 1)
		go func() { errc <- j.Write(context.Background(), "second", time.Hour) }()
		synctest.Wait()
		if err := j.CloseStdin(); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
		select {
		case err := <-errc:
			t.Fatalf("Write returned before the reserved close completed: %v", err)
		default:
		}
		g.ack <- struct{}{}
		synctest.Wait()
		err := <-errc
		if !errors.Is(err, errStdinClosed) {
			t.Fatalf("got %v", err)
		}
		select {
		case got := <-g.wrote:
			t.Fatalf("second write was sent: %q", got)
		default:
		}
	})
}

// TestWriteCanceledWhilePreviousWritePending checks that a canceled context ends the wait for
// a previous write with ctx.Err(), sends nothing, and leaves the earlier write running.
func TestWriteCanceledWhilePreviousWritePending(t *testing.T) {
	m := testManager(t)
	j := startKeptStdin(t, m, countAfterDelaySpec(3))
	first := blockedPayload()
	mustTimeoutWrite(t, j, first)

	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	err := j.Write(ctx, "second", time.Hour)
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Write error = %v, want context.Canceled", err)
	}
	if time.Since(start) > 2*time.Second {
		t.Fatalf("canceled Write took %s", time.Since(start))
	}
	writing, pending, open, _ := stdinSnapshot(j)
	if !writing || pending != len(first) || !open {
		t.Fatalf("earlier write disturbed: writing=%v pending=%d open=%v", writing, pending, open)
	}

	// The wait ends on cancel while it is in progress, too.
	ctx2, cancel2 := context.WithCancel(context.Background())
	errc := make(chan error, 1)
	go func() { errc <- j.Write(ctx2, "third", time.Hour) }()
	time.Sleep(100 * time.Millisecond)
	cancel2()
	select {
	case err = <-errc:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("Write error = %v, want context.Canceled", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Write did not end after cancel")
	}
	if err := j.CloseStdin(); err != nil {
		t.Fatal(err)
	}
	waitForByteCount(t, j, len(first))
}
