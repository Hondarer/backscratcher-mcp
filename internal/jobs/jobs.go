// Package jobs manages long-running background commands attached to pipes or a pseudo-terminal (PTY).
package jobs

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/limit"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/pty"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// maxFinished is the maximum number of finished jobs kept. When a job ends and the limit is
// exceeded, the job that ended earliest is dropped.
const maxFinished = 50

// maxListedJobs is how many running jobs a limit error names before summarizing the rest.
const maxListedJobs = 10

// maxCommandRunes is the command length shown in a limit error. A longer command is cut here
// and "..." is appended.
const maxCommandRunes = 60

// drainWait is the maximum time to wait for remaining output after a process exits.
const drainWait = 2 * time.Second

// Manager tracks active and recently completed jobs.
type Manager struct {
	mu           sync.Mutex
	jobs         map[string]*Job
	namespace    string
	seq          uint64
	running      int    // jobs running or still starting; finished jobs are not included
	finished     []*Job // finished jobs still in jobs, in the order they ended; guarded by mu, so pruning does not take Job.mu
	maxJobs      int    // 0 means no limit; set from config by server.New
	defaultShell string
	bufferBytes  int
	// Groups records the process group (terminal session for PTY jobs) of every job. The server
	// shares it with the tools that run commands and kills what is left in it when the session ends.
	Groups *proc.Groups

	onEnd func(Status) // called when a job has ended; see SetOnEnd
}

// NewManager creates a Manager that retains up to bufferBytes of output per job.
// The running-job limit is unlimited until SetMaxJobs. The server sets it from --max-jobs.
func NewManager(defaultShell string, bufferBytes int) *Manager {
	// A fresh namespace prevents an old handle from addressing another job after reconnect.
	var id [16]byte
	rand.Read(id[:])
	return &Manager{namespace: fmt.Sprintf("%x", id), jobs: map[string]*Job{}, defaultShell: defaultShell, bufferBytes: bufferBytes, Groups: proc.NewGroups()}
}

// SetOnEnd sets a function called with the final status of every job when it ends, from the goroutine
// that watches the job. It must not wait for anything slow. Set it before the first Start.
func (m *Manager) SetOnEnd(f func(Status)) {
	m.mu.Lock()
	m.onEnd = f
	m.mu.Unlock()
}

// SetMaxJobs limits how many jobs may run at once, including PTY jobs and jobs that are still
// starting. Zero means no limit.
func (m *Manager) SetMaxJobs(n int) {
	m.mu.Lock()
	m.maxJobs = n
	m.mu.Unlock()
}

// Job represents a background command with merged stdout and stderr.
type Job struct {
	id      string
	label   string
	started time.Time
	pid     int
	cancel  context.CancelFunc
	out     *limit.Ring
	conv    *textenc.Writer
	tap     *outputTap // signals when bytes reach conv; see OutputArrived
	done    chan struct{}
	term    *pty.Terminal // PTY jobs only
	screen  *screen       // PTY jobs only
	groups  *proc.Groups

	// stdinMu guards stdin, writing, pending, closeRequested, and stdinWait.
	// It is not held during io.WriteString or while Write waits for an earlier write.
	// A write blocked on a Windows anonymous pipe cannot be interrupted by Close;
	// the writer goroutine returns when the process ends and its read end closes.
	// CloseStdin, Stop, and job end never block on that write. Write waits for it
	// only within the call's wait, and forceCloseStdin wakes that wait.
	stdinMu        sync.Mutex
	stdin          io.WriteCloser
	writing        bool          // io.WriteString is in progress outside the lock
	pending        int           // byte length of the in-flight write
	closeRequested bool          // CloseStdin asked to send EOF after the in-flight write
	stdinWait      chan struct{} // closed when the in-flight write finishes or stdin is force-closed, then replaced; nil until the first write
	stdinEnc       textenc.Encoding

	mu       sync.Mutex
	ended    time.Time
	exitCode int
	waitErr  error
	signaled string
	timedOut bool
	ctx      context.Context
}

// Status reports the state of a job.
type Status struct {
	ID            string `json:"id"`
	Command       string `json:"command"`
	PID           int    `json:"pid"`
	PTY           bool   `json:"pty,omitempty" jsonschema:"the job runs in a pseudo terminal"`
	Running       bool   `json:"running"`
	StdinOpen     bool   `json:"stdin_open,omitempty" jsonschema:"input can be sent with job_write"`
	ExitCode      *int   `json:"exit_code,omitempty" jsonschema:"exit code, present after the job ended"`
	TimedOut      bool   `json:"timed_out,omitempty" jsonschema:"stopped by timeout_sec"`
	Signal        string `json:"signal,omitempty" jsonschema:"last signal sent with job_stop"`
	OutputCharset string `json:"output_charset,omitempty" jsonschema:"set when the output was converted to UTF-8 from this charset"`
	Error         string `json:"error,omitempty"`
	StartedAt     string `json:"started_at"`
	EndedAt       string `json:"ended_at,omitempty"`
	Output        int64  `json:"output_bytes" jsonschema:"total bytes of output produced so far"`
}

// StartOptions configures a new job.
type StartOptions struct {
	// Stdin is initial standard input (already encoded).
	Stdin string
	// KeepStdin keeps stdin open for subsequent Write calls (always true for PTY jobs).
	KeepStdin bool
	// StdinEncoding is the encoding used by Write.
	StdinEncoding textenc.Encoding
	// Output is the output encoding converted to UTF-8 before buffering.
	Output textenc.Choice
	// Timeout is the execution time limit (0 means no limit).
	Timeout time.Duration
	// PTY attaches the job to a pseudo-terminal of size Cols x Rows.
	PTY        bool
	Cols, Rows int
}

// Start starts a job.
func (m *Manager) Start(spec proc.Spec, opt StartOptions) (*Job, error) {
	// Use a background context so the job outlives the initiating tool call.
	var (
		ctx    context.Context
		cancel context.CancelFunc
	)
	if opt.Timeout > 0 {
		ctx, cancel = context.WithTimeout(context.Background(), opt.Timeout)
	} else {
		ctx, cancel = context.WithCancel(context.Background())
	}
	spec.Interactive = opt.PTY
	cmd, err := proc.Command(ctx, spec, m.defaultShell)
	if err != nil {
		cancel()
		return nil, err
	}
	// Reserve the slot before the process starts. The check and the increment share m.mu, so
	// concurrent Start calls cannot pass the limit. The slot is returned if starting fails, and
	// when the job ends (when done is closed). Finished jobs kept in the map are not counted.
	m.mu.Lock()
	if m.maxJobs > 0 && m.running >= m.maxJobs {
		err = m.tooManyJobsLocked()
		m.mu.Unlock()
		cancel()
		return nil, err
	}
	m.running++
	m.mu.Unlock()
	out := limit.NewRing(m.bufferBytes)
	conv := textenc.NewWriter(out, opt.Output)
	j := &Job{
		label:    label(spec),
		started:  time.Now(),
		cancel:   cancel,
		out:      out,
		conv:     conv,
		tap:      &outputTap{dst: conv},
		done:     make(chan struct{}),
		stdinEnc: opt.StdinEncoding,
		ctx:      ctx,
	}
	var wait func() (int, error)
	if opt.PTY {
		wait, err = j.startPTY(ctx, cmd, opt)
	} else {
		wait, err = j.startPipe(cmd, opt)
	}
	if err != nil {
		m.releaseJobSlot()
		cancel()
		return nil, err
	}
	j.groups = m.Groups
	j.groups.Add(j.pid, opt.PTY)

	if opt.Stdin != "" && j.stdin != nil {
		// The initial input uses the same path as Write, so a later write or close cannot
		// overtake it. writing stays set until the background write finishes. Start does not wait.
		j.stdinMu.Lock()
		j.startStdinWriteLocked(opt.Stdin)
		j.stdinMu.Unlock()
	}

	m.mu.Lock()
	m.seq++
	j.id = fmt.Sprintf("job-%s-%d", m.namespace, m.seq)
	m.jobs[j.id] = j
	m.mu.Unlock()

	go func() {
		code, err := wait()
		// job_stop and session shutdown cancel ctx. Only timeout_sec leaves DeadlineExceeded.
		timedOut := errors.Is(ctx.Err(), context.DeadlineExceeded)
		j.mu.Lock()
		j.ended = time.Now()
		j.exitCode = code
		j.waitErr = err
		if timedOut {
			j.timedOut = true
		}
		j.mu.Unlock()
		cancel()
		// Return the slot before closing done, so a waiter that sees the job end also sees the slot free.
		m.endJob(j)
		// Forced close: do not reserve EOF, and do not wait for a write still in progress.
		j.forceCloseStdin()
		m.mu.Lock()
		onEnd := m.onEnd
		m.mu.Unlock()
		if onEnd != nil {
			onEnd(j.Status())
		}
	}()
	return j, nil
}

// releaseJobSlot returns a slot reserved for a job that failed to start.
func (m *Manager) releaseJobSlot() {
	m.mu.Lock()
	m.running--
	m.mu.Unlock()
}

// endJob returns the running slot, closes done, and prunes finished jobs, all under m.mu.
// A job counts as finished from the moment done closes, so a waiter that sees the job end
// also sees the pruned list. Running jobs are never pruned.
func (m *Manager) endJob(j *Job) {
	m.mu.Lock()
	m.running--
	close(j.done)
	m.finished = append(m.finished, j)
	m.pruneLocked()
	m.mu.Unlock()
}

// tooManyJobsLocked is the job_start error at the running-job limit. Caller holds m.mu.
func (m *Manager) tooManyJobsLocked() error {
	return failure.Temporary(failure.Unknown).Wrap(fmt.Errorf("too many running jobs (%d/%d, --max-jobs); stop one with job_stop: %s",
		m.running, m.maxJobs, m.runningListLocked()))
}

// RunningList formats the running jobs in start order for limit errors.
// Each entry is "id (command)". A command longer than 60 characters is cut there and "..." is
// appended. At most 10 jobs are listed; further jobs are "and N more (see job_list)".
// The result is empty when no job is running.
func (m *Manager) RunningList() string {
	if m == nil {
		return ""
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.runningListLocked()
}

// runningListLocked formats running jobs. Caller holds m.mu.
func (m *Manager) runningListLocked() string {
	all := make([]*Job, 0, len(m.jobs))
	for _, j := range m.jobs {
		select {
		case <-j.done:
		default:
			all = append(all, j)
		}
	}
	sort.Slice(all, func(a, b int) bool { return all[a].started.Before(all[b].started) })
	extra := 0
	if len(all) > maxListedJobs {
		extra = len(all) - maxListedJobs
		all = all[:maxListedJobs]
	}
	parts := make([]string, len(all))
	for i, j := range all {
		parts[i] = j.id + " (" + truncateCommand(j.label) + ")"
	}
	s := strings.Join(parts, ", ")
	if extra == 0 {
		return s
	}
	more := fmt.Sprintf("and %d more (see job_list)", extra)
	if s == "" {
		return more
	}
	return s + ", " + more
}

// truncateCommand cuts s to maxCommandRunes characters and appends "..." when it cuts.
func truncateCommand(s string) string {
	n := 0
	for i := range s {
		if n == maxCommandRunes {
			return s[:i] + "..."
		}
		n++
	}
	return s
}

func (j *Job) startPipe(cmd *exec.Cmd, opt StartOptions) (func() (int, error), error) {
	cmd.Stdout, cmd.Stderr = j.tap, j.tap
	if opt.KeepStdin {
		stdin, err := cmd.StdinPipe()
		if err != nil {
			return nil, err
		}
		j.stdin = stdin
	} else if opt.Stdin != "" {
		cmd.Stdin = strings.NewReader(opt.Stdin)
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	j.pid = cmd.Process.Pid
	return func() (int, error) {
		err := cmd.Wait()
		j.conv.Close()
		var ee *exec.ExitError
		if err != nil && errors.As(err, &ee) {
			err = nil
		}
		code := -1
		if cmd.ProcessState != nil {
			code = cmd.ProcessState.ExitCode()
		}
		return code, err
	}, nil
}

func (j *Job) startPTY(ctx context.Context, cmd *exec.Cmd, opt StartOptions) (func() (int, error), error) {
	t, err := pty.Start(ctx, cmd, opt.Cols, opt.Rows)
	if err != nil {
		return nil, err
	}
	j.term = t
	j.pid = t.Pid()
	j.stdin = ptyInput{t}
	j.screen = newScreen(opt.Cols, opt.Rows, t)
	// Notify after both the converter and the screen have taken the bytes, so a
	// waiter that wakes does not observe a stale screen.
	j.tap.dst = io.MultiWriter(j.conv, j.screen)
	copied := make(chan struct{})
	go func() {
		io.Copy(j.tap, t)
		close(copied)
	}()
	return func() (int, error) {
		code, err := t.Wait()
		// Bound the drain wait in case a grandchild holds the terminal open,
		// while giving Windows ConPTY time to flush remaining output before closing.
		select {
		case <-copied:
		case <-time.After(drainWait + time.Second):
		}
		t.Close()
		<-copied
		j.conv.Close()
		j.screen.close()
		return code, err
	}, nil
}

// ptyInput writes to a PTY and sends the terminal EOF sequence (Ctrl-D, or Ctrl-Z followed by CR on
// Windows) on Close.
type ptyInput struct{ t *pty.Terminal }

func (p ptyInput) Write(b []byte) (int, error) { return p.t.Write(b) }
func (p ptyInput) Close() error {
	_, err := io.WriteString(p.t, pty.EOF)
	return err
}

// pruneLocked drops the jobs that ended earliest while more than maxFinished are kept.
// Caller holds m.mu.
func (m *Manager) pruneLocked() {
	n := len(m.finished) - maxFinished
	if n <= 0 {
		return
	}
	for _, j := range m.finished[:n] {
		delete(m.jobs, j.id)
	}
	rest := copy(m.finished, m.finished[n:])
	clear(m.finished[rest:])
	m.finished = m.finished[:rest]
}

// Get returns the job with the given ID.
func (m *Manager) Get(id string) (*Job, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	j, ok := m.jobs[id]
	if !ok {
		return nil, failure.Errorf(failure.Missing, "job %q not found (finished jobs are kept up to %d; see job_list)", id, maxFinished)
	}
	return j, nil
}

// List returns the status of all jobs in start order.
func (m *Manager) List() []Status {
	m.mu.Lock()
	all := make([]*Job, 0, len(m.jobs))
	for _, j := range m.jobs {
		all = append(all, j)
	}
	m.mu.Unlock()
	sort.Slice(all, func(a, b int) bool { return all[a].started.Before(all[b].started) })
	out := make([]Status, len(all))
	for i, j := range all {
		out[i] = j.Status()
	}
	return out
}

// StopAll terminates all running jobs, and the processes that ended jobs left in their process
// groups (called at the end of the session). It starts terminating every job before waiting, so jobs
// that are slow to end (a PTY job draining its output on Windows) end together within one wait.
func (m *Manager) StopAll(wait time.Duration) {
	m.mu.Lock()
	all := make([]*Job, 0, len(m.jobs))
	for _, j := range m.jobs {
		all = append(all, j)
	}
	m.mu.Unlock()
	for _, j := range all {
		j.terminate()
	}
	deadline := time.After(wait)
	for _, j := range all {
		select {
		case <-j.done:
		case <-deadline:
			return
		}
	}
}

// PTY reports whether the job runs in a pseudo-terminal.
func (j *Job) PTY() bool { return j.term != nil }

// Done returns a channel that closes when the job ends.
func (j *Job) Done() <-chan struct{} { return j.done }

// OutputArrived returns a channel closed when the next output bytes reach the text
// converter, before decoding. The call after that write returns a new channel.
// A prompt with no newline stays in the converter until Flush, and still closes
// this channel, so a waiter can flush and observe it.
func (j *Job) OutputArrived() <-chan struct{} { return j.tap.arrived() }

// outputTap writes to dst and then signals. The signal follows dst.Write, so a
// waiter that wakes sees those bytes. Signaling at the converter input, rather
// than at the ring, wakes the waiter while the converter is still holding a
// partial line.
type outputTap struct {
	mu      sync.Mutex
	dst     io.Writer
	changed chan struct{} // closed by the next non-empty Write; nil until arrived
}

func (t *outputTap) Write(p []byte) (int, error) {
	n, err := t.dst.Write(p)
	if n > 0 {
		t.mu.Lock()
		if t.changed != nil {
			close(t.changed)
			t.changed = make(chan struct{})
		}
		t.mu.Unlock()
	}
	return n, err
}

func (t *outputTap) arrived() <-chan struct{} {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.changed == nil {
		t.changed = make(chan struct{})
	}
	return t.changed
}

// Status returns the state of the job.
func (j *Job) Status() Status {
	// Flush any partial line (such as a prompt without a newline) before reporting output size.
	j.conv.Flush()
	j.mu.Lock()
	defer j.mu.Unlock()
	s := Status{
		ID:            j.id,
		Command:       j.label,
		PID:           j.pid,
		PTY:           j.term != nil,
		Running:       j.ended.IsZero(),
		StdinOpen:     j.stdinOpen(),
		Signal:        j.signaled,
		TimedOut:      j.timedOut,
		StartedAt:     j.started.Format(time.RFC3339),
		Output:        j.out.Total(),
		OutputCharset: j.conv.Converted(),
	}
	if !s.Running {
		code := j.exitCode
		s.ExitCode = &code
		s.EndedAt = j.ended.Format(time.RFC3339)
	}
	if j.waitErr != nil {
		s.Error = j.waitErr.Error()
	}
	return s
}

// Read returns up to n bytes of output from absolute offset offset.
func (j *Job) Read(offset int64, n int) (data string, next, dropped int64) {
	j.conv.Flush()
	return j.out.Read(offset, n)
}

// StdinEncoding returns the encoding of strings sent with Write.
func (j *Job) StdinEncoding() textenc.Encoding { return j.stdinEnc }

// Resize changes the terminal dimensions of a PTY job.
func (j *Job) Resize(cols, rows int) error {
	if j.term == nil {
		return failure.Errorf(failure.Invalid, "the job does not run in a pseudo terminal (start it with pty)")
	}
	if err := j.term.Resize(cols, rows); err != nil {
		return err
	}
	j.screen.resize(cols, rows)
	return nil
}

// Screen returns the current terminal screen contents (one trailing-space-trimmed line per row)
// and 0-based cursor position for a PTY job.
func (j *Job) Screen() (text string, row, col int, err error) {
	if j.screen == nil {
		return "", 0, 0, failure.Errorf(failure.Invalid, "the job does not run in a pseudo terminal (start it with pty)")
	}
	text, row, col = j.screen.text()
	return text, row, col, nil
}

// Signal sends a signal to the job (or writes Ctrl-C to the terminal when name is "interrupt" on a PTY job).
func (j *Job) Signal(name string) error {
	select {
	case <-j.done:
		return failure.Errorf(failure.Missing, "the job has already ended")
	default:
	}
	// Record the signal before sending it: the job can end before SignalGroup returns, and a
	// finished job no longer takes a signal. A send that fails restores the previous value.
	prev, recorded := j.recordSignal(name)
	var err error
	if j.term != nil && name == "interrupt" {
		_, err = io.WriteString(j.term, "\x03")
	} else {
		err = proc.SignalGroup(j.pid, name)
	}
	if err != nil && recorded {
		j.mu.Lock()
		if j.signaled == name {
			j.signaled = prev
		}
		j.mu.Unlock()
	}
	return err
}

// recordSignal notes name as the last signal job_stop sent to a job that is still running.
// A finished job keeps the signal it had. A job whose timeout_sec has already expired gets
// none: that end stays timed_out, including when job_stop is called afterwards.
// It returns the previous value and whether name was recorded.
func (j *Job) recordSignal(name string) (prev string, recorded bool) {
	j.mu.Lock()
	defer j.mu.Unlock()
	if !j.ended.IsZero() || j.timedOut {
		return "", false
	}
	if j.ctx != nil && errors.Is(j.ctx.Err(), context.DeadlineExceeded) {
		return "", false
	}
	prev, j.signaled = j.signaled, name
	return prev, true
}

// Stop kills the job and waits up to wait for it to end. Canceling kills the job's process group only
// while its first process runs, so Stop also kills what is left in the group (for a PTY job, in the
// terminal session, whose shell may put pipelines in groups of their own), even after the job ended.
func (j *Job) Stop(wait time.Duration) {
	// The default job_stop (omitted signal or kill) terminates a running job and records kill.
	// terminate still runs after the job has ended, so leftovers in its process group are killed,
	// without changing signal or timed_out.
	j.recordSignal("kill")
	j.terminate()
	select {
	case <-j.done:
	case <-time.After(wait):
	}
}

// terminate kills the job and what is left in its process group, without waiting.
// Stdin is force-closed so a write blocked on a full pipe does not outlive the stop.
func (j *Job) terminate() {
	j.cancel()
	j.groups.Kill(j.pid)
	j.forceCloseStdin()
}

func label(spec proc.Spec) string {
	if spec.Command != "" {
		return spec.Command
	}
	return strings.Join(spec.Argv, " ")
}
