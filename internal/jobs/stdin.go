package jobs

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// This file holds the standard input of a job: reserving and starting a write, finishing it,
// closing stdin, and force-closing it when the job ends.
//
// Lock order: Manager.mu and Job.stdinMu are never held together. Manager.mu guards the job
// table, the running slots, and the finished list; stdinMu guards the fields listed on Job.
// No function here takes Manager.mu, and Manager code releases Manager.mu before it calls
// into these functions (Start takes stdinMu for the initial input before it takes Manager.mu).
// Job.mu is not taken here either, and stdinMu is never held during I/O.

// errStdinClosed reports a write to a job whose standard input is closed.
var errStdinClosed = failure.Errorf(failure.Invalid, "stdin is not open (start the job with stdin_open or pty, and do not close it before writing)")

func stdinStillWriting(n int) error {
	return failure.Temporary(failure.Unknown).Wrap(fmt.Errorf("the previous input is still being written (%d bytes pending); retry after the process reads it, or close stdin with close", n))
}

func stdinNotRead(wait time.Duration) error {
	return fmt.Errorf("the process did not read its input within %s; the rest is written in the background (send close to add EOF after it)", wait)
}

// Write sends pre-encoded bytes to stdin. It is the one place that states whether the input
// was sent when it returns an error:
//
//   - The previous write is still in progress when wait expires (stdinStillWriting): nothing
//     was sent.
//   - The deadline passes after this write started (stdinNotRead): the write continues in the
//     background, so the input is still being sent. This includes a deadline that passed while
//     waiting for the previous write, when that write then finished and this one started.
//   - stdin is closed, before or while waiting (errStdinClosed): nothing was sent.
//   - The write itself fails (an I/O error): part of the input may have been sent.
//   - ctx is canceled while waiting for the previous write: nothing was sent, and Write returns
//     ctx.Err(). Cancellation ends only that wait. A write that has started is not stopped.
//
// If a write is already in progress, Write waits for it to finish, without holding
// stdinMu, then starts this write. One timer covers the whole call: time spent
// waiting for the earlier write counts against wait.
// Write then waits for this write with whatever budget remains. On timeout the
// rest is written in the background; CloseStdin reserves EOF so it is sent after
// those bytes.
func (j *Job) Write(ctx context.Context, data string, wait time.Duration) error {
	timer := time.NewTimer(wait)
	defer timer.Stop()
	var expired bool
	for {
		j.stdinMu.Lock()
		if j.stdin == nil {
			j.stdinMu.Unlock()
			return errStdinClosed
		}
		if j.writing {
			n := j.pending
			notify := j.stdinWait
			j.stdinMu.Unlock()
			if expired {
				return stdinStillWriting(n)
			}
			select {
			case <-notify:
				continue
			case <-timer.C:
				expired = true
				continue
			case <-ctx.Done():
				return ctx.Err()
			}
		}
		done := j.startStdinWriteLocked(data)
		j.stdinMu.Unlock()
		if expired {
			// The budget was spent waiting for an earlier write that has since
			// finished. This write is started so its bytes stay in order, and it
			// continues in the background when it does not finish immediately.
			select {
			case err := <-done:
				return err
			default:
				return stdinNotRead(wait)
			}
		}
		select {
		case err := <-done:
			return err
		case <-timer.C:
			return stdinNotRead(wait)
		}
	}
}

// startStdinWriteLocked begins writing data outside stdinMu.
// Caller holds stdinMu. stdin is non-nil and no write is in progress.
// The returned channel receives the write result. stdinWait is closed when the
// write finishes, so a later Write can wait without polling.
func (j *Job) startStdinWriteLocked(data string) <-chan error {
	w := j.stdin
	j.writing = true
	j.pending = len(data)
	if j.stdinWait == nil {
		j.stdinWait = make(chan struct{})
	}
	done := make(chan error, 1)
	go func() {
		_, err := io.WriteString(w, data)
		j.finishStdinWrite()
		done <- err
	}()
	return done
}

// finishStdinWrite records that the in-flight write has finished.
// If CloseStdin reserved EOF, stdin is closed after the bytes are written.
// Waiters blocked in Write are woken.
func (j *Job) finishStdinWrite() {
	j.stdinMu.Lock()
	j.writing = false
	j.pending = 0
	var w io.WriteCloser
	if j.closeRequested && j.stdin != nil {
		w = j.stdin
		j.stdin = nil
	}
	j.closeRequested = false
	j.wakeStdinLocked()
	j.stdinMu.Unlock()
	if w != nil {
		_ = w.Close()
	}
}

// wakeStdinLocked closes the channel a waiting Write blocked on and replaces it.
// Caller holds stdinMu. A nil channel means nobody can be waiting.
func (j *Job) wakeStdinLocked() {
	if j.stdinWait == nil {
		return
	}
	close(j.stdinWait)
	j.stdinWait = make(chan struct{})
}

// CloseStdin signals EOF to the child process.
// While a write is in progress, EOF is reserved and sent after that write finishes;
// stdin stays open until then.
func (j *Job) CloseStdin() error {
	j.stdinMu.Lock()
	if j.stdin == nil {
		j.stdinMu.Unlock()
		return nil
	}
	if j.writing {
		j.closeRequested = true
		j.stdinMu.Unlock()
		return nil
	}
	w := j.stdin
	j.stdin = nil
	j.closeRequested = false
	j.stdinMu.Unlock()
	err := w.Close()
	select {
	case <-j.done:
		return nil // ignore close errors once the job has exited
	default:
		return err
	}
}

// forceCloseStdin closes stdin even while a write is in progress and returns without
// waiting for that write. os.File.Close does not wait for an in-flight Write (on Linux
// and macOS the non-blocking write then fails). A PTY input is only dropped: its Close types
// EOF into the terminal, which can block like any terminal write, and the terminal itself is
// closed when the job ends. See the stdinMu comment for why a Windows pipe write outlives Close.
// A Write waiting for that in-flight write is woken here, because finishStdinWrite may not
// run until the process ends.
func (j *Job) forceCloseStdin() {
	j.stdinMu.Lock()
	w := j.stdin
	j.stdin = nil
	j.closeRequested = false
	j.wakeStdinLocked()
	j.stdinMu.Unlock()
	if _, isPTY := w.(ptyInput); w != nil && !isPTY {
		_ = w.Close()
	}
}

func (j *Job) stdinOpen() bool {
	j.stdinMu.Lock()
	defer j.stdinMu.Unlock()
	return j.stdin != nil
}
