// Package proc spawns and manages child processes across Linux and Windows.
//
// Child processes must never inherit backscratcher's own stdin or stdout, which carry MCP JSON-RPC.
package proc

import (
	"context"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/limit"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// Spec describes a command to start. Exactly one of Command or Argv must be set.
type Spec struct {
	// Command is a command line passed to Shell.
	Command string
	// Argv is a program and arguments executed directly without a shell.
	Argv []string
	// Shell interprets Command (empty uses the OS default).
	Shell string
	// Dir is the working directory.
	Dir string
	// Env adds or overrides environment variables.
	Env map[string]string
	// EnvFilter filters inherited environment variables before applying Env (nil means no filtering).
	EnvFilter func([]string) []string
	// TrustedPath, when non-nil, is the baseline PATH that argv execution must resolve against:
	// the program resolved with the child environment must be the very file (os.SameFile) that
	// TrustedPath resolves its base name to, or the command is refused. Command lines (Command) run
	// by a shell are not affected.
	TrustedPath *string
	// Interactive indicates an interactive terminal session (omits PowerShell's -NonInteractive).
	Interactive bool
	// SharedConsole starts the process in backscratcher's console (see UTF8Console) instead of a
	// console of its own. Only for PowerShell; ignored outside Windows and for interactive sessions.
	SharedConsole bool
}

// IsPowerShell reports whether spec runs PowerShell: a command line for the powershell or pwsh
// shell (defaultShell when Shell is empty), or argv whose program is powershell or pwsh, with or
// without a directory and .exe, in any case.
func IsPowerShell(spec Spec, defaultShell string) bool {
	if len(spec.Argv) > 0 {
		name := strings.ToLower(spec.Argv[0])
		if i := strings.LastIndexAny(name, `/\`); i >= 0 {
			name = name[i+1:]
		}
		name = strings.TrimSuffix(name, ".exe")
		family, ok := familyOf(name)
		return ok && family == FamilyPowerShell
	}
	sh := spec.Shell
	if sh == "" {
		sh = defaultShell
	}
	family, ok := familyOf(sh)
	return ok && family == FamilyPowerShell
}

// waitDelay bounds how long to wait for pipes held open by grandchildren after process exit.
const waitDelay = 2 * time.Second

// Command builds an exec.Cmd from spec. The caller sets up standard input and output.
func Command(ctx context.Context, spec Spec, defaultShell string) (*exec.Cmd, error) {
	var cmd *exec.Cmd
	switch {
	case len(spec.Argv) > 0 && spec.Command != "":
		return nil, failure.Errorf(failure.Invalid, "command and argv are mutually exclusive")
	case len(spec.Argv) > 0:
		// exec.Command resolves argv[0] with the parent PATH. Resolve it again below using cmd.Env
		// because session environment changes (including PATH) must affect direct child execution.
		cmd = exec.CommandContext(ctx, spec.Argv[0], spec.Argv[1:]...)
	case spec.Command != "":
		sh := spec.Shell
		if sh == "" {
			sh = defaultShell
		}
		var err error
		if cmd, err = shellCommand(ctx, sh, spec.Command, spec.Interactive); err != nil {
			return nil, err
		}
	default:
		return nil, failure.Errorf(failure.Invalid, "either command or argv is required")
	}
	cmd.Dir = spec.Dir
	cmd.Env = Environment(spec)
	if len(spec.Argv) > 0 && spec.Command == "" {
		path, err := lookupPath(spec.Argv[0], cmd.Env)
		if path != "" {
			cmd.Path = path
		}
		cmd.Err = err
		if spec.TrustedPath != nil && cmd.Err == nil {
			cmd.Err = verifyTrusted(spec.Argv[0], cmd.Path, *spec.TrustedPath)
		}
	}
	setupProcess(cmd, spec.SharedConsole && !spec.Interactive)
	cmd.WaitDelay = waitDelay
	return cmd, nil
}

// verifyTrusted checks that resolved, the program that argv0 resolved to with the child environment,
// is the same file that the trusted PATH resolves the base name of argv0 to.
func verifyTrusted(argv0, resolved, trustedPath string) error {
	name := argv0
	if i := strings.LastIndexAny(name, `/\`); i >= 0 {
		name = name[i+1:]
	}
	env := []string{"PATH=" + trustedPath}
	if runtime.GOOS == "windows" {
		env = append(env, "PATHEXT="+os.Getenv("PATHEXT"))
	}
	trusted, err := lookupPath(name, env)
	if err != nil && !errors.Is(err, exec.ErrDot) {
		return failure.Errorf(failure.Denied, "policy: %q is not found in the trusted PATH (%v)", argv0, err)
	}
	a, errA := os.Stat(resolved)
	b, errB := os.Stat(trusted)
	if errA != nil || errB != nil || !os.SameFile(a, b) {
		return failure.Errorf(failure.Denied, "policy: %q resolves to %s, which is not the program %s that the trusted PATH finds", argv0, resolved, trusted)
	}
	return nil
}

// Environment composes the environment that Command passes to the child.
func Environment(spec Spec) []string {
	base := os.Environ()
	if spec.EnvFilter != nil {
		base = spec.EnvFilter(base)
	}
	if len(spec.Env) > 0 {
		base = mergeEnv(base, spec.Env)
	}
	return base
}

// Result is the result of Run.
type Result struct {
	ExitCode        int    `json:"exit_code" jsonschema:"process exit code (-1 if killed or unknown)"`
	Stdout          string `json:"stdout"`
	Stderr          string `json:"stderr"`
	StdoutTruncated bool   `json:"stdout_truncated,omitempty"`
	StderrTruncated bool   `json:"stderr_truncated,omitempty"`
	StdoutCharset   string `json:"stdout_charset,omitempty" jsonschema:"set when stdout was converted to UTF-8 from this charset"`
	StderrCharset   string `json:"stderr_charset,omitempty" jsonschema:"set when stderr was converted to UTF-8 from this charset"`
	TimedOut        bool   `json:"timed_out,omitempty"`
	Cancelled       bool   `json:"cancelled,omitempty" jsonschema:"the client cancelled the request and the process tree was killed"`
	LeftRunning     bool   `json:"left_running,omitempty" jsonschema:"the command could not be terminated and may still be running on the host as pid"`
	PID             int    `json:"pid,omitempty" jsonschema:"process ID of the command that may still be running (only with left_running)"`
	DurationMs      int64  `json:"duration_ms"`
}

// Elevation is how a command was started as another user (sudo), so that it is terminated the same
// way: the user that started it cannot signal it.
type Elevation struct {
	// Argv is the prefix that runs a program with the same rights, such as sudo -A or sudo -n.
	Argv []string
	// Env is added to the environment of the prefix (the askpass helper of sudo -A).
	Env map[string]string
	// Password is the password behind Argv (sudo -A). When processes are left in the group after the
	// call, Groups keeps it in memory to kill them at the end of the session.
	Password string
}

// Options configures Run.
type Options struct {
	DefaultShell string
	// Stdin is pre-encoded standard input.
	Stdin string
	// Output is the stdout/stderr encoding (zero value means UTF-8 without conversion).
	Output    textenc.Choice
	Timeout   time.Duration
	MaxOutput int
	// OnOutput receives raw stdout/stderr bytes before encoding conversion (used for progress notifications).
	OnOutput func([]byte)
	// Groups records the process group of the command (nil records nothing), so that processes it
	// leaves behind can be killed when the session ends.
	Groups *Groups
	// Elevate, when set, is how the command (sudo ...) gained its rights; the timeout and
	// cancellation then kill its process group through it (Unix).
	Elevate *Elevation
}

// Run executes spec and returns its captured output and exit status. Non-zero exit codes are reported
// in Result.ExitCode; an error is returned only if the command cannot be built or started. When a
// command cannot be terminated after the timeout or cancellation, Run returns without waiting for its
// end, with LeftRunning set, ExitCode -1 and no error.
func Run(parent context.Context, spec Spec, opt Options) (Result, error) {
	ctx, cancel := context.WithTimeout(parent, opt.Timeout)
	defer cancel()

	cmd, err := Command(ctx, spec, opt.DefaultShell)
	if err != nil {
		return Result{}, err
	}
	stdoutBuf, stderrBuf := limit.NewBuffer(opt.MaxOutput), limit.NewBuffer(opt.MaxOutput)
	stdout, stderr := textenc.NewWriter(stdoutBuf, opt.Output), textenc.NewWriter(stderrBuf, opt.Output)
	cmd.Stdout, cmd.Stderr = stdout, stderr
	if opt.OnOutput != nil {
		tap := writerFunc(func(p []byte) (int, error) { opt.OnOutput(p); return len(p), nil })
		cmd.Stdout, cmd.Stderr = io.MultiWriter(stdout, tap), io.MultiWriter(stderr, tap)
	}
	if opt.Stdin != "" {
		cmd.Stdin = strings.NewReader(opt.Stdin)
	}

	if opt.Elevate != nil && supportsGroups {
		// The user that started sudo cannot signal the command running as root.
		cmd.Cancel = func() error { return elevatedKill(opt.Elevate, cmd.Process.Pid) }
	}

	start := time.Now()
	runErr := cmd.Start()
	leftRunning, orphaned := false, false
	if runErr == nil {
		opt.Groups.add(cmd.Process.Pid, false, opt.Elevate != nil)
		runErr, leftRunning = wait(ctx, cmd)
		// When the kill through sudo fails, sudo itself can still end (exec.Cmd kills it after
		// WaitDelay) while the command it started keeps running as root in its process group.
		orphaned = !leftRunning && ctx.Err() != nil && opt.Elevate != nil && supportsGroups &&
			groupLeft(cmd.Process.Pid)
		if opt.Elevate != nil && supportsGroups {
			opt.Groups.keepPassword(cmd.Process.Pid, opt.Elevate.Password)
		}
	}
	res := Result{
		Stdout:          stdoutBuf.String(),
		Stderr:          stderrBuf.String(),
		StdoutTruncated: stdoutBuf.Truncated(),
		StderrTruncated: stderrBuf.Truncated(),
		TimedOut:        errors.Is(ctx.Err(), context.DeadlineExceeded) && parent.Err() == nil,
		Cancelled:       errors.Is(parent.Err(), context.Canceled),
		DurationMs:      time.Since(start).Milliseconds(),
	}
	if leftRunning {
		// The output is still being copied, so the converters are left alone.
		res.ExitCode, res.LeftRunning, res.PID = -1, true, cmd.Process.Pid
		return res, nil
	}
	stdout.Close()
	stderr.Close()
	res.Stdout, res.Stderr = stdoutBuf.String(), stderrBuf.String()
	res.StdoutCharset, res.StderrCharset = stdout.Converted(), stderr.Converted()
	if orphaned {
		res.ExitCode, res.LeftRunning, res.PID = -1, true, cmd.Process.Pid
		return res, nil
	}
	if cmd.ProcessState == nil {
		return res, runErr
	}
	res.ExitCode = cmd.ProcessState.ExitCode()
	return res, nil
}

// wait waits for cmd. Once ctx is done and cmd has been told to end (cmd.Cancel), it waits at most
// twice waitDelay more: a command that survives that (one started with sudo that could not be
// killed) is reported as left running, and Wait goes on reaping it in the background.
func wait(ctx context.Context, cmd *exec.Cmd) (err error, leftRunning bool) {
	waited := make(chan error, 1)
	go func() { waited <- cmd.Wait() }()
	select {
	case err = <-waited:
		return err, false
	case <-ctx.Done():
	}
	select {
	case err = <-waited:
		return err, false
	case <-time.After(2 * waitDelay):
		return nil, true
	}
}

// groupLeft reports whether processes are still left in process group id after a kill: it allows the
// killed processes a moment to be reaped first.
func groupLeft(id int) bool {
	deadline := time.Now().Add(groupLeftWait)
	for groupAlive(id, false) {
		if time.Now().After(deadline) {
			return true
		}
		time.Sleep(20 * time.Millisecond)
	}
	return false
}

const groupLeftWait = time.Second

// DefaultShell returns the shell used on this OS when shell is omitted.
func DefaultShell(windowsShell string) string {
	if runtime.GOOS == "windows" {
		return windowsShell
	}
	return unixShells[0].name
}

// powershellArgs passes script, base64-encoded, to a short loader given with -Command, which avoids
// cmd/SSH quoting issues. -EncodedCommand is not used: Windows PowerShell 5.1 then writes errors,
// warnings and progress to stderr as CLIXML, even with -OutputFormat Text. With -Command, errors are
// plain text and warnings go to stdout. The loader pipes $input into the script and dot-sources it,
// so the script sees stdin and runs in the global scope as with -EncodedCommand.
//
// Before script, it hides progress, turns off PowerShell 7's ANSI colors and sets
// [Console]::OutputEncoding to UTF-8. (Setting the input encoding there has no effect, as PowerShell
// initializes $input before running the script; see UTF8Console.) Afterward, it maps the last
// statement's status to an sh-compatible exit code: 0 if $? is true, $LASTEXITCODE if non-zero, or 1
// (scripts that call exit N or throw a terminating error exit earlier).
func powershellArgs(script string, interactive bool) []string {
	script = "$ProgressPreference = 'SilentlyContinue'\n" +
		"if ($PSStyle) { $PSStyle.OutputRendering = 'PlainText' }\n" +
		"[Console]::OutputEncoding = [System.Text.Encoding]::UTF8\n" +
		script +
		"\n$backscratcherOk = $?; if ($backscratcherOk) { exit 0 }; if ($LASTEXITCODE) { exit $LASTEXITCODE }; exit 1"
	u := utf16.Encode([]rune(script))
	b := make([]byte, len(u)*2)
	for i, c := range u {
		binary.LittleEndian.PutUint16(b[i*2:], c)
	}
	loader := "$input | . ([ScriptBlock]::Create([Text.Encoding]::Unicode.GetString([Convert]::FromBase64String('" +
		base64.StdEncoding.EncodeToString(b) + "'))))"
	args := []string{"-NoProfile", "-NonInteractive", "-ExecutionPolicy", "Bypass", "-OutputFormat", "Text", "-Command", loader}
	if interactive {
		args = slices.Delete(args, 1, 2)
	}
	return args
}

type writerFunc func([]byte) (int, error)

func (f writerFunc) Write(p []byte) (int, error) { return f(p) }

func mergeEnv(base []string, add map[string]string) []string {
	out := make([]string, 0, len(base)+len(add))
	for _, kv := range base {
		k, _, _ := strings.Cut(kv, "=")
		if !hasKey(add, k) {
			out = append(out, kv)
		}
	}
	for k, v := range add {
		out = append(out, k+"="+v)
	}
	return out
}

func hasKey(m map[string]string, key string) bool {
	for k := range m {
		// Windows environment variable names are case-insensitive.
		if k == key || (runtime.GOOS == "windows" && strings.EqualFold(k, key)) {
			return true
		}
	}
	return false
}

// AuditSummary reports the outcome of the command for the audit log.
func (r Result) AuditSummary() map[string]any {
	m := map[string]any{"exit_code": r.ExitCode}
	if r.TimedOut {
		m["timed_out"] = true
	}
	if r.Cancelled {
		m["cancelled"] = true
	}
	return m
}
