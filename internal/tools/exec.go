package tools

import (
	"cmp"
	"context"
	"fmt"
	"maps"
	"math"
	"os"
	"regexp"
	"runtime"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/jobs"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// registerExec defines the command and job tools.
func registerExec(r *Registry, d *Deps) {
	// Running commands
	add(r, groupExec, &mcp.Tool{
		Name:  "exec_run",
		Title: "Run command",
		Description: "Run a command on the remote host and wait for completion (up to timeout_sec), returning exit_code, stdout and stderr. " +
			"Pass command for a shell command line (default_shell in sys_get_info) or argv to run a program directly without a shell. " +
			"Each call is a separate process (pass cwd and env; cd/export do not persist) with closed stdin unless stdin is set. " +
			"Streams progress notifications and kills the process tree on cancellation. " +
			"Use job_start for long-running, interactive, or TTY commands; prefer fs_read/fs_edit/fs_write for file operations. " +
			"For a setup script whose environment must persist (for example vcvars64.bat or env.sh), use env_init.",
		Annotations: destructive(),
	}, d.execRun)

	// Long-running commands
	add(r, groupExec, &mcp.Tool{
		Name:  "job_start",
		Title: "Start background job",
		Description: "Start a background command and return its job id immediately (same arguments as exec_run; no timeout unless timeout_sec is set). " +
			"When timeout_sec stops the job, its status has timed_out. " +
			"Use for builds, test suites, servers, or streaming commands; read output with job_read (with wait_sec). " +
			"Set stdin_open to send input via job_write, or pty to run in a pseudo terminal (for password prompts, REPLs, ssh, top).",
		Annotations: destructive(),
	}, d.jobStart)
	add(r, groupExec, &mcp.Tool{
		Name:  "job_read",
		Title: "Read job output",
		Description: "Read interleaved stdout/stderr of a background job from a byte offset and return its status (running, exit_code, timed_out, signal). " +
			"Start at offset 0 and pass next_offset on subsequent calls (or a negative offset for the tail). " +
			"Set wait_sec (with optional until regex or idle_ms) to wait for output instead of polling. " +
			"Strips ANSI escape sequences from pty jobs unless raw is set. " +
			"With a progress token, it reports the elapsed and total wait once per second while it waits.",
		Annotations: readOnly(),
	}, d.jobRead)
	add(r, groupExec, &mcp.Tool{
		Name:  "job_write",
		Title: "Send input to job",
		Description: "Write to stdin of a job started with stdin_open or pty, close stdin (close: true; sends Ctrl-D on Linux pty or Ctrl-Z Enter on Windows pty), or resize a pty (cols, rows). " +
			"Include \\n (or \\r in pty mode) to submit a line; pty jobs accept control sequences (\\u0003 Ctrl-C, \\u0004 Ctrl-D, \\u001b Esc). " +
			"Follow with job_read (using wait_sec and until/idle_ms) to read the response.",
		Annotations: destructive(),
	}, d.jobWrite)
	add(r, groupExec, &mcp.Tool{
		Name:  "job_stop",
		Title: "Stop job",
		Description: "Stop or signal a background job: kill (default) terminates the process tree and records signal kill; Linux also supports process-group signals (interrupt, terminate, hangup, ...); " +
			"in pty jobs interrupt sends Ctrl-C. Waits up to wait_sec and returns job status. " +
			"A job that has already ended keeps its signal. After timeout_sec has stopped a job, job_stop leaves timed_out and signal unchanged.",
		Annotations: destructive(),
	}, d.jobStop)
	add(r, groupExec, &mcp.Tool{
		Name:        "job_list",
		Title:       "List jobs",
		Description: "List background jobs in this session with their status (running, exit_code, timed_out, signal; retains the 50 most recent finished jobs; all jobs terminate when the session ends or the connection is lost, also when a bridge reconnects).",
		Annotations: readOnly(),
	}, d.jobList)
	registerSessionEnv(r, d)

	// Running as root (not on Windows)
	if r.allOS || runtime.GOOS != "windows" {
		add(r, groupExec, &mcp.Tool{
			Name:  "exec_sudo",
			Title: "Run as root",
			Description: "Run a shell command via sudo as root or user. Without password, uses sudo -n (requires NOPASSWD for sh; for command-specific sudoers rules, use exec_run with argv [\"sudo\", \"-n\", ...]). " +
				"When password is provided by the user, passes it to sudo via askpass without exposing it to the command, logs, or output.",
			Annotations: destructive(),
		}, d.execSudo)
	}
}

// CommandSpec is the input shared by command execution tools.
type CommandSpec struct {
	Command    string            `json:"command,omitempty" jsonschema:"shell command line (supports pipes, redirects, &&); set either command or argv"`
	Argv       []string          `json:"argv,omitempty" jsonschema:"program and arguments run directly without a shell, e.g. [\"git\", \"log\", \"-n\", \"5\"]"`
	Shell      string            `json:"shell,omitempty" jsonschema:"shell for command: {shells} (default: default_shell in sys_get_info)"`
	Cwd        string            `json:"cwd,omitempty" jsonschema:"working directory (default: server startup directory; does not persist across calls)"`
	Env        map[string]string `json:"env,omitempty" jsonschema:"environment variables to set or override"`
	Stdin      string            `json:"stdin,omitempty" jsonschema:"text written to stdin before closing it (empty by default so prompts fail instead of hanging)"`
	TimeoutSec int               `json:"timeout_sec,omitempty" jsonschema:"timeout in seconds; on expiry, kills the process tree and sets timed_out"`
	IOCharset
}

// IOCharset specifies the charsets of command input and output.
type IOCharset struct {
	OutputCharset string `json:"output_charset,omitempty" jsonschema:"stdout/stderr charset: auto (default: per-line UTF-8 if valid, else console code page), utf-8, system, or a charset name (shift_jis, euc-jp, utf-16le, ...)"`
	StdinCharset  string `json:"stdin_charset,omitempty" jsonschema:"stdin charset: utf-8 (default), system, or a charset name"`
}

// resolve parses the output encoding choice and encodes stdin (using def when StdinCharset is
// empty). It also returns the stdin encoding.
func (e IOCharset) resolve(stdin string, def textenc.Encoding) (textenc.Choice, string, textenc.Encoding, error) {
	out, err := textenc.ParseAuto(e.OutputCharset, textenc.Console)
	if err != nil {
		return textenc.Choice{}, "", textenc.Encoding{}, failure.Errorf(failure.Invalid, "output_charset: %w", err)
	}
	in, err := textenc.ParseFixed(e.StdinCharset, textenc.Console, def)
	if err != nil {
		return textenc.Choice{}, "", textenc.Encoding{}, failure.Errorf(failure.Invalid, "stdin_charset: %w", err)
	}
	b, err := in.Enc.Encode(stdin)
	if err != nil {
		return textenc.Choice{}, "", textenc.Encoding{}, failure.Errorf(failure.Invalid, "stdin: %w (set stdin_charset to a charset the command reads, e.g. utf-8)", err)
	}
	return out, string(b), in.Enc, nil
}

// stdinDefault returns the default stdin encoding: UTF-8, except for a PowerShell command line on
// Windows when backscratcher has no UTF-8 console for it (proc.UTF8Console), where PowerShell reads
// $input in the console code page of its own console.
func (d *Deps) stdinDefault(c CommandSpec, pty bool) textenc.Encoding {
	if runtime.GOOS != "windows" || pty || len(c.Argv) > 0 {
		return textenc.UTF8
	}
	switch cmp.Or(c.Shell, d.DefaultShell) {
	case "powershell", "pwsh":
		if !proc.UTF8Console() {
			return textenc.Console()
		}
	}
	return textenc.UTF8
}

// commandSpec builds the proc.Spec for exec_run and job_start. PowerShell whose stdin is UTF-8 runs
// in backscratcher's UTF-8 console (outside pty jobs), so that it reads stdin as UTF-8; with another
// stdin encoding, it gets a console of its own, whose code page is left as it is.
func (d *Deps) commandSpec(c CommandSpec, pty bool, stdin textenc.Encoding) proc.Spec {
	spec := d.procSpec(c)
	spec.SharedConsole = runtime.GOOS == "windows" && !pty && stdin.Name == textenc.UTF8.Name &&
		proc.IsPowerShell(spec, d.DefaultShell) && proc.UTF8Console()
	return spec
}

// procSpec builds a proc.Spec with policy environment filtering applied.
func (d *Deps) procSpec(c CommandSpec) proc.Spec {
	spec := proc.Spec{Command: c.Command, Argv: c.Argv, Shell: c.Shell, Dir: c.Cwd, Env: c.Env}
	if d.Proxy != nil || d.DNS != nil || d.Policy.FiltersEnv() {
		spec.EnvFilter = func(base []string) []string {
			if d.Proxy != nil {
				base = d.Proxy.Environment(base)
			}
			if d.DNS != nil {
				base = d.DNS.Environment(base)
			}
			return d.Policy.FilterEnv(base)
		}
	}
	return spec
}

// withSessionEnv applies the snapshot read for this invocation before proxy, DNS, and --unset-env
// filters, so automatic settings and policy filtering remain authoritative. It is applied only to
// exec_run and job_start; procSpec is also used by sudo and admin tools, which intentionally do not
// inherit the session environment.
//
// With --allow-command, PATH is always the trusted baseline (see trustedPath) and an argv program
// must resolve to the file that baseline finds; the agent can change neither through env or env_init.
func (d *Deps) withSessionEnv(spec proc.Spec) proc.Spec {
	var snapshot *sessionenv.Snapshot
	if d.SessionEnv != nil {
		snapshot = d.SessionEnv.Get()
	}
	restricted := d.Policy.RestrictsCommands()
	if snapshot == nil && !restricted {
		return spec
	}
	var trusted string
	if restricted {
		trusted = d.trustedPath()
		spec.TrustedPath = &trusted
	}
	original := spec.EnvFilter
	spec.EnvFilter = func(base []string) []string {
		base = snapshot.Apply(base)
		if restricted {
			base = setEnv(base, "PATH", trusted)
		}
		if original != nil {
			base = original(base)
		}
		return base
	}
	return spec
}

// withGoDebug adds GODEBUG=netdns=cgo for exec_run and job_start while the preload adapter is in use,
// so that a Go program built with cgo resolves names through getaddrinfo, which the adapter relays.
// The session environment and the call's env are respected: a GODEBUG that already names netdns
// stays as it is. It runs outermost, so it sees the environment after the session environment and
// the policy filter, and the call's env (merged after the filters) is handled separately.
func (d *Deps) withGoDebug(spec proc.Spec) proc.Spec {
	if d.DNS == nil || d.DNS.Library == "" {
		return spec
	}
	if value, ok := spec.Env["GODEBUG"]; ok {
		env := make(map[string]string, len(spec.Env))
		maps.Copy(env, spec.Env)
		env["GODEBUG"] = remotedns.WithNetDNSCgo(value)
		spec.Env = env
	}
	original := spec.EnvFilter
	spec.EnvFilter = func(base []string) []string {
		if original != nil {
			base = original(base)
		}
		return d.DNS.GoDebug(base)
	}
	return spec
}

// trustedPath returns the baseline PATH for --allow-command: the host PATH as changed by the
// administrator's --init-command (not by env_init or the env of a call, which cannot touch PATH).
func (d *Deps) trustedPath() string {
	base := os.Environ()
	if d.SessionEnv != nil {
		base = d.SessionEnv.Startup().Apply(base)
	}
	for i := len(base) - 1; i >= 0; i-- {
		if k, v, ok := strings.Cut(base[i], "="); ok && sameEnvName(k, "PATH") {
			return v
		}
	}
	return ""
}

func sameEnvName(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// setEnv returns env with name set to value (replacing any entry of that name).
func setEnv(env []string, name, value string) []string {
	out := make([]string, 0, len(env)+1)
	for _, kv := range env {
		if k, _, ok := strings.Cut(kv, "="); !ok || !sameEnvName(k, name) {
			out = append(out, kv)
		}
	}
	return append(out, name+"="+value)
}

// EnvArgs returns the environment variables the call sets, for the --allow-command check.
func (c CommandSpec) EnvArgs() map[string]string { return c.Env }

// PathArgs returns Cwd as a read path for policy checks.
func (c CommandSpec) PathArgs() (read, write []string) {
	if c.Cwd != "" {
		read = []string{c.Cwd}
	}
	return read, nil
}

// CommandArgs returns the invoked program and command string for policy checks.
func (c CommandSpec) CommandArgs(defaultShell string) (programs []string, text string) {
	if len(c.Argv) > 0 {
		return []string{c.Argv[0]}, strings.Join(c.Argv, " ")
	}
	return []string{cmp.Or(c.Shell, defaultShell)}, c.Command
}

// AuditArgs redacts Stdin and the values of Env (the names stay) for audit logging.
func (c CommandSpec) AuditArgs() any {
	c.Stdin = redactedLen(c.Stdin)
	if c.Env != nil {
		env := make(map[string]string, len(c.Env))
		for k, v := range c.Env {
			env[k] = redactedLen(v)
		}
		c.Env = env
	}
	return c
}

// groups is the record of process groups shared with the jobs, which the server kills when the session
// ends (nil when there is no job manager).
func (d *Deps) groups() *proc.Groups {
	if d.Jobs == nil {
		return nil
	}
	return d.Jobs.Groups
}

func (d *Deps) execRun(ctx context.Context, req *mcp.CallToolRequest, in CommandSpec) (*mcp.CallToolResult, proc.Result, error) {
	timeout, err := d.Cfg.TimeoutArg("timeout_sec", in.TimeoutSec, time.Second, d.Cfg.DefaultTimeout)
	if err != nil {
		return nil, proc.Result{}, err
	}
	if err := d.waitStartup(ctx, req); err != nil {
		return nil, proc.Result{}, err
	}
	if err := d.startupError(); err != nil {
		return nil, proc.Result{}, err
	}
	output, stdin, stdinEnc, err := in.resolve(in.Stdin, d.stdinDefault(in, false))
	if err != nil {
		return nil, proc.Result{}, err
	}
	tap, stop := watchOutput(d.progress(ctx, req), output)
	defer stop()
	// Take a slot after startup checks and before the process starts. Do not wait when full.
	release, err := d.acquireExec()
	if err != nil {
		return nil, proc.Result{}, err
	}
	defer release()
	res, err := proc.Run(ctx, d.withGoDebug(d.withSessionEnv(d.commandSpec(in, false, stdinEnc))), proc.Options{
		Groups:       d.groups(),
		DefaultShell: d.DefaultShell,
		Stdin:        stdin,
		Output:       output,
		Timeout:      timeout,
		MaxOutput:    d.Cfg.MaxOutputBytes,
		OnOutput:     tap,
	})
	return nil, res, err
}

// JobStartInput is the input of job_start.
type JobStartInput struct {
	CommandSpec
	StdinOpen bool `json:"stdin_open,omitempty" jsonschema:"keep stdin open for job_write (stdin, if set, is written first)"`
	PTY       bool `json:"pty,omitempty" jsonschema:"run in a pseudo terminal (Linux pty, Windows ConPTY) for interactive/TTY programs (prompts, REPLs, ssh, top); stdin stays open and combined output has ANSI escapes stripped by job_read unless raw is set"`
	Cols      int  `json:"cols,omitempty" jsonschema:"pty: terminal width (default 120)"`
	Rows      int  `json:"rows,omitempty" jsonschema:"pty: terminal height (default 40)"`
}

// AuditArgs redacts Stdin and the values of Env (the names stay) for audit logging.
func (in JobStartInput) AuditArgs() any {
	in.CommandSpec = in.CommandSpec.AuditArgs().(CommandSpec) // Stdin and the values of Env.
	return in
}

func (d *Deps) jobStart(ctx context.Context, req *mcp.CallToolRequest, in JobStartInput) (*mcp.CallToolResult, jobs.Status, error) {
	// Run without a time limit when timeout_sec is omitted or 0; an explicit one is capped by --max-timeout.
	timeout, err := d.Cfg.TimeoutArg("timeout_sec", in.TimeoutSec, time.Second, 0)
	if err != nil {
		return nil, jobs.Status{}, err
	}
	if err := checkPTYSize(in.Cols, in.Rows); err != nil {
		return nil, jobs.Status{}, err
	}
	if err := d.waitStartup(ctx, req); err != nil {
		return nil, jobs.Status{}, err
	}
	if err := d.startupError(); err != nil {
		return nil, jobs.Status{}, err
	}
	output, stdin, stdinEnc, err := in.resolve(in.Stdin, d.stdinDefault(in.CommandSpec, in.PTY))
	if err != nil {
		return nil, jobs.Status{}, err
	}
	j, err := d.Jobs.Start(d.withGoDebug(d.withSessionEnv(d.commandSpec(in.CommandSpec, in.PTY, stdinEnc))), jobs.StartOptions{
		Stdin:         stdin,
		KeepStdin:     in.StdinOpen,
		StdinEncoding: stdinEnc,
		Output:        output,
		Timeout:       timeout,
		PTY:           in.PTY,
		Cols:          in.Cols,
		Rows:          in.Rows,
	})
	if err != nil {
		return nil, jobs.Status{}, err
	}
	return nil, j.Status(), nil
}

// maxPTYSize is the largest terminal width and height (cols and rows) of job_start and job_write.
// The pseudo terminal takes 16-bit sizes and the screen model allocates cols x rows cells.
const maxPTYSize = 1024

// checkPTYSize checks the terminal size arguments; 0 is an omitted argument.
func checkPTYSize(cols, rows int) error {
	if err := checkArg("cols", cols, maxPTYSize, ""); err != nil {
		return err
	}
	return checkArg("rows", rows, maxPTYSize, "")
}

// JobWriteInput is the input of job_write.
type JobWriteInput struct {
	ID    string `json:"id" jsonschema:"job id from job_start"`
	Input string `json:"input,omitempty" jsonschema:"text to write to stdin (include trailing \\n or \\r to submit a line; in pty jobs use \\u0003 for Ctrl-C, \\u001b for Esc, \\u001b[A for Up)"`
	Close bool   `json:"close,omitempty" jsonschema:"close stdin after writing (in pty jobs, sends Ctrl-D on Linux or Ctrl-Z Enter on Windows)"`
	Cols  int    `json:"cols,omitempty" jsonschema:"pty: new terminal width (requires rows)"`
	Rows  int    `json:"rows,omitempty" jsonschema:"pty: new terminal height (requires cols)"`
}

// AuditArgs redacts Input for audit logging.
func (in JobWriteInput) AuditArgs() any {
	in.Input = redactedLen(in.Input)
	return in
}

// JobWriteOutput is the output of job_write.
type JobWriteOutput struct {
	Status       jobs.Status `json:"status"`
	BytesWritten int         `json:"bytes_written"`
}

func (d *Deps) jobWrite(ctx context.Context, _ *mcp.CallToolRequest, in JobWriteInput) (*mcp.CallToolResult, JobWriteOutput, error) {
	// Every check and the charset conversion come before the terminal is resized or anything
	// is sent, so a call that fails one of them changes nothing and does not reserve close.
	if err := checkPTYSize(in.Cols, in.Rows); err != nil {
		return nil, JobWriteOutput{}, err
	}
	j, err := d.Jobs.Get(in.ID)
	if err != nil {
		return nil, JobWriteOutput{}, err
	}
	resized := in.Cols > 0 || in.Rows > 0
	if resized && (in.Cols <= 0 || in.Rows <= 0) {
		return nil, JobWriteOutput{}, failure.Errorf(failure.Invalid, "set both cols and rows to resize")
	}
	if in.Input == "" && !in.Close && !resized {
		return nil, JobWriteOutput{}, failure.Errorf(failure.Invalid, "input, close or cols/rows is required")
	}
	var data []byte
	if in.Input != "" {
		if data, err = j.StdinEncoding().Encode(in.Input); err != nil {
			if in.Close {
				return nil, JobWriteOutput{}, fmt.Errorf("input: %w; close was not applied", err)
			}
			return nil, JobWriteOutput{}, fmt.Errorf("input: %w", err)
		}
	}
	if resized {
		if err := j.Resize(in.Cols, in.Rows); err != nil {
			return nil, JobWriteOutput{}, err
		}
	}
	if in.Input != "" {
		if err := j.Write(ctx, string(data), 10*time.Second); err != nil {
			// close is always reserved: CloseStdin sends EOF after the write in progress.
			if in.Close {
				if cerr := j.CloseStdin(); cerr != nil {
					return nil, JobWriteOutput{}, cerr
				}
			}
			return nil, JobWriteOutput{}, err
		}
	}
	if in.Close {
		if err := j.CloseStdin(); err != nil {
			return nil, JobWriteOutput{}, err
		}
	}
	return nil, JobWriteOutput{Status: j.Status(), BytesWritten: len(data)}, nil
}

// JobReadInput is the input of job_read.
type JobReadInput struct {
	ID       string `json:"id" jsonschema:"job id from job_start"`
	Offset   int64  `json:"offset,omitempty" jsonschema:"byte offset to read from (0 for start, next_offset from prior call, or negative for last -offset bytes)"`
	MaxBytes int    `json:"max_bytes,omitempty" jsonschema:"max bytes to return (default and cap: server output limit)"`
	WaitSec  int    `json:"wait_sec,omitempty" jsonschema:"seconds to wait (max 300) for new output, until match, idle_ms, or job exit"`
	Until    string `json:"until,omitempty" jsonschema:"with wait_sec: wait until new output after offset matches this regex (matched against the new output and up to 64 KiB before it; e.g. \\$ $ or Listening on)"`
	IdleMs   int    `json:"idle_ms,omitempty" jsonschema:"with wait_sec: return once new output arrives and then stays quiet for this many ms"`
	Raw      bool   `json:"raw,omitempty" jsonschema:"pty jobs: keep ANSI escape sequences and carriage returns instead of stripping them"`
	Screen   bool   `json:"screen,omitempty" jsonschema:"pty jobs: return current terminal screen (cols x rows) and cursor instead of stream (for top, vi, less; ignores offset/max_bytes, honors wait_sec/until/idle_ms)"`
}

// JobReadOutput is the output of job_read.
type JobReadOutput struct {
	Status     jobs.Status `json:"status"`
	Matched    bool        `json:"matched,omitempty" jsonschema:"until regex matched"`
	Output     string      `json:"output" jsonschema:"interleaved stdout and stderr"`
	NextOffset int64       `json:"next_offset" jsonschema:"offset for the next incremental read"`
	More       bool        `json:"more,omitempty" jsonschema:"more output is available beyond next_offset"`
	Dropped    int64       `json:"dropped,omitempty" jsonschema:"bytes overwritten in the ring buffer before being read"`
	CursorRow  *int        `json:"cursor_row,omitempty" jsonschema:"screen: 0-based cursor row"`
	CursorCol  *int        `json:"cursor_col,omitempty" jsonschema:"screen: 0-based cursor column"`
}

// maxJobReadWaitSec is the largest wait_sec of job_read.
const maxJobReadWaitSec = 300

func (d *Deps) jobRead(ctx context.Context, req *mcp.CallToolRequest, in JobReadInput) (*mcp.CallToolResult, JobReadOutput, error) {
	maxBytes, err := boundedArg("max_bytes", in.MaxBytes, d.Cfg.MaxOutputBytes, d.Cfg.MaxOutputBytes, "--max-output")
	if err != nil {
		return nil, JobReadOutput{}, err
	}
	if err := checkArg("wait_sec", in.WaitSec, maxJobReadWaitSec, ""); err != nil {
		return nil, JobReadOutput{}, err
	}
	if _, err := d.Cfg.TimeoutArg("idle_ms", in.IdleMs, time.Millisecond, 0); err != nil {
		return nil, JobReadOutput{}, err
	}
	// until and idle_ms only apply while waiting; ignoring them would return at once as if nothing matched.
	if in.WaitSec <= 0 {
		switch {
		case in.Until != "":
			return nil, JobReadOutput{}, failure.Errorf(failure.Invalid, "until requires wait_sec > 0 (set wait_sec to the seconds to wait for a match)")
		case in.IdleMs > 0:
			return nil, JobReadOutput{}, failure.Errorf(failure.Invalid, "idle_ms requires wait_sec > 0 (set wait_sec to the seconds to wait for the output to go quiet)")
		}
	}
	j, err := d.Jobs.Get(in.ID)
	if err != nil {
		return nil, JobReadOutput{}, err
	}
	offset := in.Offset
	if offset < 0 {
		offset = max(0, j.Status().Output+offset)
	}
	until, err := compileUntil(in.Until)
	if err != nil {
		return nil, JobReadOutput{}, err
	}
	if in.Screen && !j.PTY() {
		return nil, JobReadOutput{}, failure.Errorf(failure.Invalid, "screen needs a pty job (job_start with pty)")
	}
	strip := j.PTY() && !in.Raw
	out := JobReadOutput{}
	if in.WaitSec > 0 {
		wait := time.Duration(in.WaitSec) * time.Second
		stopWatch := watchWait(d.progress(ctx, req), wait)
		out.Matched = waitForOutput(ctx, j, offset, wait, until, in.IdleMs, strip && !in.Screen) // the screen changes with control sequences too
		stopWatch()
	}
	if in.Screen {
		text, row, col, err := j.Screen()
		if err != nil {
			return nil, JobReadOutput{}, err
		}
		st := j.Status()
		out.Status, out.Output, out.NextOffset, out.CursorRow, out.CursorCol = st, text, st.Output, &row, &col
		return nil, out, nil
	}
	data, next, dropped := j.Read(offset, maxBytes)
	if strip {
		var pending int
		data, pending = stripTerminal(data)
		next -= int64(pending)
	}
	st := j.Status()
	out.Status, out.Output, out.NextOffset, out.More, out.Dropped = st, data, next, next < st.Output, dropped
	return nil, out, nil
}

// waitCoalesce is the shortest gap between output evaluations while output keeps arriving.
const waitCoalesce = 50 * time.Millisecond

// untilOverlap is how much output before the previous until check is matched again.
// A match that spans more than this can be missed.
const untilOverlap = 64 * 1024

// waitEvalHook, when non-nil, is called on each waitForOutput evaluation with the
// number of bytes read (window) and how many of those bytes are new since the
// previous evaluation (fresh). until reads at most fresh plus 64 KiB. Nil outside tests.
var waitEvalHook func(window int, fresh int64)

// waitForOutput waits until new output after offset matches until, until new visible
// output arrives (and then stays quiet for idleMs, when idleMs is set), or until the
// job exits, the deadline passes, or ctx is cancelled. The wait is notification-driven,
// not polling: it wakes when output bytes reach the job, when the job ends, when the
// deadline or ctx ends, and, when idleMs is set, idleMs after the last time visible
// output grew. While output keeps arriving it evaluates at most once per 50ms.
//
// until is matched against the new output plus up to 64 KiB before it. With strip,
// terminal control sequences are removed before the match, and a plain or idle wait
// counts output as new only when the stripped new text is non-empty, so control
// sequences alone (such as the modes ConPTY sets before the program writes) do not
// end the wait.
func waitForOutput(ctx context.Context, j *jobs.Job, offset int64, wait time.Duration, until *regexp.Regexp, idleMs int, strip bool) bool {
	deadline := time.NewTimer(wait)
	defer deadline.Stop()
	idle := time.Duration(idleMs) * time.Millisecond
	var idleTimer *time.Timer
	var idleC <-chan time.Time
	defer func() {
		if idleTimer != nil {
			idleTimer.Stop()
		}
	}()
	armIdle := func() {
		if idle <= 0 || until != nil {
			return
		}
		if idleTimer == nil {
			idleTimer = time.NewTimer(idle)
			idleC = idleTimer.C
			return
		}
		if !idleTimer.Stop() {
			select {
			case <-idleTimer.C:
			default:
			}
		}
		idleTimer.Reset(idle)
	}

	// checked is the absolute offset through which until has been matched.
	// pos is the offset through which a plain or idle wait has been judged,
	// and held is an incomplete control sequence ending at pos.
	checked, pos := offset, offset
	var held int
	eval := func() (matched, grew bool) {
		var (
			start int64
			prev  int64
		)
		if until != nil {
			start = max(offset, checked-untilOverlap)
			prev = checked
		} else {
			start = max(offset, pos-int64(held))
			prev = pos
		}
		data, next, _ := j.Read(start, math.MaxInt)
		window := len(data)
		pending := 0
		if strip {
			var rest string
			rest, pending = stripTerminal(data)
			data = rest
		}
		if waitEvalHook != nil {
			fresh := next - prev
			if fresh < 0 {
				fresh = 0
			}
			waitEvalHook(window, fresh)
		}
		if until != nil {
			if next > checked {
				checked = next
			}
			// No output after offset yet: a pattern that matches the empty string must not succeed.
			return next > offset && until.MatchString(data), false
		}
		if next >= pos {
			pos = next
			if strip {
				held = pending
			} else {
				held = 0
			}
		}
		return false, data != ""
	}

	var lastEval time.Time
	for {
		// After an evaluation, a notice that arrives within 50ms waits out the rest
		// of that interval. Deadline, cancellation, and job exit still interrupt it.
		if !lastEval.IsZero() {
			if remain := waitCoalesce - time.Since(lastEval); remain > 0 {
				timer := time.NewTimer(remain)
				select {
				case <-ctx.Done():
					timer.Stop()
					return false
				case <-deadline.C:
					timer.Stop()
					return false
				case <-j.Done():
					timer.Stop()
					matched, _ := eval()
					return until != nil && matched
				case <-timer.C:
				}
			}
		}
		// Snapshot the notice channel before reading so a write during the read
		// cannot be lost between the read and the wait.
		arrived := j.OutputArrived()
		lastEval = time.Now()
		matched, grew := eval()
		if until != nil {
			if matched {
				return true
			}
		} else if grew {
			if idle <= 0 {
				return false
			}
			armIdle()
		}
		select {
		case <-ctx.Done():
			return false
		case <-deadline.C:
			return false
		case <-j.Done():
			// One more look at the output that arrived before the job ended.
			matched, _ = eval()
			return until != nil && matched
		case <-idleC:
			// Bytes that arrived as the timer fired can extend the quiet period.
			_, grew = eval()
			if grew {
				armIdle()
				continue
			}
			return false
		case <-arrived:
		}
	}
}

// JobStopInput is the input of job_stop.
type JobStopInput struct {
	ID      string `json:"id" jsonschema:"job id from job_start"`
	Signal  string `json:"signal,omitempty" jsonschema:"kill (default: kill process tree), or Linux process-group signal (interrupt, terminate, hangup, quit, stop, continue, usr1, usr2); in pty jobs interrupt sends Ctrl-C (including Windows)"`
	WaitSec int    `json:"wait_sec,omitempty" jsonschema:"seconds to wait for exit (default 5)"`
}

func (d *Deps) jobStop(ctx context.Context, _ *mcp.CallToolRequest, in JobStopInput) (*mcp.CallToolResult, jobs.Status, error) {
	wait, err := d.Cfg.TimeoutArg("wait_sec", in.WaitSec, time.Second, 5*time.Second)
	if err != nil {
		return nil, jobs.Status{}, err
	}
	j, err := d.Jobs.Get(in.ID)
	if err != nil {
		return nil, jobs.Status{}, err
	}
	if sig := cmp.Or(in.Signal, "kill"); sig == "kill" {
		j.Stop(wait)
	} else {
		if err := j.Signal(sig); err != nil {
			return nil, jobs.Status{}, err
		}
		select {
		case <-j.Done():
		case <-ctx.Done():
		case <-time.After(wait):
		}
	}
	return nil, j.Status(), nil
}

// JobListOutput is the output of job_list.
type JobListOutput struct {
	Jobs            []jobs.Status `json:"jobs"`
	PageLimitReason string        `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool          `json:"truncated,omitempty" jsonschema:"stopped at the output limit; continue with offset=next_offset"`
	NextOffset      int           `json:"next_offset,omitempty" jsonschema:"offset of the first job not returned (only when truncated)"`
}

// JobListInput is the input of job_list.
type JobListInput struct {
	Offset int `json:"offset,omitempty" jsonschema:"jobs to skip; pass next_offset to continue a truncated listing"`
}

func (d *Deps) jobList(_ context.Context, _ *mcp.CallToolRequest, in JobListInput) (*mcp.CallToolResult, JobListOutput, error) {
	if err := nonNegativeArg("offset", in.Offset); err != nil {
		return nil, JobListOutput{}, err
	}
	var out JobListOutput
	out.Jobs, out.Truncated, out.NextOffset, out.PageLimitReason = pageSlice(d.Jobs.List(), in.Offset, 0, d.Cfg.MaxOutputBytes)
	return nil, out, nil
}
