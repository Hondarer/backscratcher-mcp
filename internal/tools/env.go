package tools

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// EnvInitInput describes a shell command whose environment changes become session state.
type EnvInitInput struct {
	Command       string `json:"command" jsonschema:"setup command line run in shell; the environment it leaves behind is kept (for example call \"C:\\path\\to\\vcvars64.bat\" for cmd, or . ./env.sh for sh or bash)"`
	Shell         string `json:"shell,omitempty" jsonschema:"shell for command: {shells} (default: default_shell in sys_get_info); write command for this shell (vcvars64.bat needs cmd)"`
	Cwd           string `json:"cwd,omitempty" jsonschema:"working directory of the setup command (default: server startup directory); not kept in the session environment"`
	TimeoutSec    int    `json:"timeout_sec,omitempty" jsonschema:"timeout in seconds; kills the process tree on expiry and leaves the session environment unchanged"`
	OutputCharset string `json:"output_charset,omitempty" jsonschema:"stdout/stderr charset: auto (default), utf-8, system, or a charset name (shift_jis, euc-jp, utf-16le, ...)"`
}

// PathArgs checks the setup working directory as a read path.
func (in EnvInitInput) PathArgs() (read, write []string) {
	if in.Cwd != "" {
		read = []string{in.Cwd}
	}
	return read, nil
}

// CommandArgs applies command restrictions to the shell and unwrapped setup command.
func (in EnvInitInput) CommandArgs(defaultShell string) (programs []string, text string) {
	return []string{cmp.Or(in.Shell, defaultShell)}, in.Command
}

// EnvInitOutput reports the command result and names of environment changes.
type EnvInitOutput struct {
	proc.Result
	Applied bool     `json:"applied"`
	Reason  string   `json:"reason,omitempty"`
	Message string   `json:"message,omitempty"`
	Added   []string `json:"added,omitempty"`
	Changed []string `json:"changed,omitempty"`
	Removed []string `json:"removed,omitempty"`
}

// MarshalJSON includes all three name arrays for applied results, including empty arrays.
func (out EnvInitOutput) MarshalJSON() ([]byte, error) {
	type outputJSON struct {
		proc.Result
		Applied bool      `json:"applied"`
		Reason  string    `json:"reason,omitempty"`
		Message string    `json:"message,omitempty"`
		Added   *[]string `json:"added,omitempty"`
		Changed *[]string `json:"changed,omitempty"`
		Removed *[]string `json:"removed,omitempty"`
	}
	value := outputJSON{Result: out.Result, Applied: out.Applied, Reason: out.Reason, Message: out.Message}
	if out.Applied {
		value.Added = namePointer(out.Added)
		value.Changed = namePointer(out.Changed)
		value.Removed = namePointer(out.Removed)
	}
	return json.Marshal(value)
}

// EnvClearOutput reports whether a session environment was discarded and how many names it held.
type EnvClearOutput struct {
	Cleared   bool `json:"cleared"`
	Variables int  `json:"variables"`
}

func registerSessionEnv(r *Registry, d *Deps) {
	add(r, groupExec, &mcp.Tool{
		Name:        "env_init",
		Title:       "Initialize session environment",
		Description: "Run a setup command once, such as MSVC vcvars64.bat or a site-specific .cmd wrapper (shell cmd, with call), \". ./env.sh\" (sh or bash), or Enter-VsDevShell (powershell or pwsh), and keep the environment variables it adds, changes or removes as the session environment. exec_run and job_start then start every process with them until env_clear, the next env_init, or the end of this connection; exec_sudo and the admin tools do not use them. Each call starts from the host's original environment and replaces the previous session environment, so repeating a setup does not grow PATH; put several setup steps in one command line (for example call a.bat && call b.bat). Only variables carry over, not the working directory, shell functions or aliases. If the command exits non-zero, times out, is cancelled, or capture fails, nothing changes and exit_code, stdout, stderr, and reason are returned with applied false. added, changed and removed list variable names only, never values. Use it when build tools such as cl, link, nmake or a cross compiler are not found on PATH, and ask the user which setup command to run before calling it.",
		Annotations: destructive(),
	}, d.envInit)
	add(r, groupExec, &mcp.Tool{
		Name:        "env_clear",
		Title:       "Clear session environment",
		Description: "Discard the session environment (from env_init or --init-command, including a failed startup state) so that exec_run and job_start start from the host's original environment again. Running commands and jobs keep the environment they started with. Succeeds with cleared false when there is nothing to clear.",
		Annotations: additive(true),
	}, d.envClear)
}

// envInitPlan is a validated initialization request, ready to run.
type envInitPlan struct {
	shell    string
	wrapped  string
	cwd      string
	timeout  time.Duration
	output   textenc.Choice
	stdinEnc textenc.Encoding
}

// planEnvInit validates the shell and encoding and joins the capture steps to command.
// Errors are reported before anything runs.
func (d *Deps) planEnvInit(shell, command, cwd, outputEncoding string, timeout time.Duration) (envInitPlan, error) {
	if command == "" {
		return envInitPlan{}, failure.Errorf(failure.Invalid, "command is required")
	}
	if err := proc.CheckShell(shell); err != nil {
		return envInitPlan{}, err
	}
	stdinDefault := d.stdinDefault(CommandSpec{Shell: shell}, false)
	output, _, stdinEnc, err := (IOCharset{OutputCharset: outputEncoding}).resolve("", stdinDefault)
	if err != nil {
		return envInitPlan{}, err
	}
	wrapped, err := proc.WrapCapture(shell, command)
	if err != nil {
		return envInitPlan{}, err
	}
	if d.SessionEnv == nil {
		return envInitPlan{}, errors.New("session environment store is unavailable")
	}
	return envInitPlan{shell: shell, wrapped: wrapped, cwd: cwd, timeout: timeout, output: output, stdinEnc: stdinEnc}, nil
}

func (d *Deps) envInit(ctx context.Context, req *mcp.CallToolRequest, in EnvInitInput) (*mcp.CallToolResult, EnvInitOutput, error) {
	timeout, err := d.Cfg.TimeoutArg("timeout_sec", in.TimeoutSec, time.Second, d.Cfg.DefaultTimeout)
	if err != nil {
		return nil, EnvInitOutput{}, err
	}
	if err := d.waitStartup(ctx, req); err != nil {
		return nil, EnvInitOutput{}, err
	}
	shell := cmp.Or(in.Shell, d.DefaultShell)
	plan, err := d.planEnvInit(shell, in.Command, in.Cwd, in.OutputCharset, timeout)
	if err != nil {
		return nil, EnvInitOutput{}, err
	}
	unlock, err := d.SessionEnv.Lock(ctx)
	if err != nil {
		if ctx.Err() != nil {
			out := envInitFailure(proc.Result{ExitCode: -1, Cancelled: true}, "cancelled")
			d.auditEnvInitFailure(sessionenv.SourceEnvInit, shell, "cancelled")
			return nil, out, nil
		}
		return nil, EnvInitOutput{}, err
	}
	// Keep initialization serialized through capture, comparison, and the single snapshot swap.
	defer unlock()
	out, snapshot, err := d.captureEnv(ctx, plan, d.progress(ctx, req))
	if err != nil {
		return nil, EnvInitOutput{}, err
	}
	if !out.Applied {
		// Failed or incomplete captures leave the previous immutable snapshot in place.
		d.auditEnvInitFailure(sessionenv.SourceEnvInit, shell, out.Reason)
		return nil, out, nil
	}
	// env_init is the agent's: with --allow-command it may not change how programs are found or
	// loaded. The previous session environment stays as it was.
	names := slices.Concat(snapshot.Added, snapshot.Changed, snapshot.Removed)
	if err := d.Policy.CheckEnvNames("env_init", names); err != nil {
		d.auditEnvInitFailure(sessionenv.SourceEnvInit, shell, "policy")
		return nil, EnvInitOutput{}, err
	}
	d.SessionEnv.Replace(snapshot)
	d.auditEnvInitApplied(sessionenv.SourceEnvInit, shell, snapshot)
	return nil, out, nil
}

// captureEnv runs the setup command of plan and compares the environments around it. It does not
// change the session environment or write audit records: the caller commits snapshot when out.Applied
// is true. A failed initialization is reported through out.Reason, not as an error.
func (d *Deps) captureEnv(ctx context.Context, plan envInitPlan, p *progress) (out EnvInitOutput, snapshot *sessionenv.Snapshot, err error) {
	if ctx.Err() != nil {
		return envInitFailure(proc.Result{ExitCode: -1, Cancelled: true}, "cancelled"), nil, nil
	}
	capture, err := sessionenv.Prepare()
	if err != nil {
		return EnvInitOutput{}, nil, err
	}
	defer func() {
		if err := capture.Cleanup(); err != nil {
			log.Printf("backscratcher env capture: cleanup: %v", err)
		}
	}()

	command := CommandSpec{Command: plan.wrapped, Shell: plan.shell, Cwd: plan.cwd}
	spec := d.commandSpec(command, false, plan.stdinEnc)
	spec.Env = capture.ExtraEnv
	tap, stop := watchOutput(p, plan.output)
	defer stop()
	result, runErr := proc.Run(ctx, spec, proc.Options{
		Groups:       d.groups(),
		DefaultShell: d.DefaultShell,
		Output:       plan.output,
		Timeout:      plan.timeout,
		MaxOutput:    d.Cfg.MaxOutputBytes,
		OnOutput:     tap,
	})
	if runErr != nil && !result.TimedOut && !result.Cancelled && ctx.Err() == nil {
		return EnvInitOutput{}, nil, runErr
	}
	if ctx.Err() != nil {
		result.Cancelled = true
		result.ExitCode = -1
	}
	switch {
	case result.Cancelled:
		return envInitFailure(result, "cancelled"), nil, nil
	case result.TimedOut:
		return envInitFailure(result, "timed_out"), nil, nil
	case result.ExitCode != 0:
		return envInitFailure(result, "exit_code"), nil, nil
	}

	before, beforeErr := capture.ReadBefore()
	after, afterErr := capture.ReadAfter()
	if beforeErr != nil || afterErr != nil {
		return envInitFailure(result, "capture_failed"), nil, nil
	}

	snapshot = sessionenv.Diff(before, after)
	snapshot.Shell = plan.shell
	snapshot.CreatedAt = time.Now()
	out = EnvInitOutput{
		Result:  result,
		Applied: true,
		Added:   nameSlice(snapshot.Added),
		Changed: nameSlice(snapshot.Changed),
		Removed: nameSlice(snapshot.Removed),
	}
	if len(snapshot.Added)+len(snapshot.Changed)+len(snapshot.Removed) == 0 {
		out.Message = "the setup command changed no variables; the session environment is now empty."
	}
	return out, snapshot, nil
}

// RunStartupInit runs the --init-command initialization once and records the outcome. It is called
// in the background after the MCP connection is established. The command is administrator
// configuration: tool-call restrictions do not apply, but --unset-env does (through commandSpec),
// and --redact applies to the failure text. The result is committed to the same session environment
// as env_init; a failure is kept and reported to exec_run and job_start until env_init or env_clear.
func (d *Deps) RunStartupInit(ctx context.Context) {
	if d.SessionEnv == nil || d.Cfg.InitCommand == "" {
		return
	}
	shell := cmp.Or(d.Cfg.InitShell, d.DefaultShell)
	var (
		snapshot *sessionenv.Snapshot
		reason   string
		failure  string
	)
	plan, err := d.planEnvInit(shell, d.Cfg.InitCommand, "", "", d.Cfg.StartupInitTimeout())
	if err == nil {
		var out EnvInitOutput
		out, snapshot, err = d.captureEnv(ctx, plan, nil)
		if err == nil && !out.Applied {
			reason, failure = out.Reason, d.startupFailure(out, plan.timeout)
		}
	}
	if err != nil {
		reason, failure = "error", d.redact(err.Error())
	}
	if failure != "" {
		d.auditEnvInitFailure(sessionenv.SourceStartup, shell, reason)
		d.SessionEnv.FinishStartup(nil, failure)
		return
	}
	d.auditEnvInitApplied(sessionenv.SourceStartup, shell, snapshot)
	d.SessionEnv.FinishStartup(snapshot, "")
}

// startupFailure describes a failed startup initialization for exec_run and job_start errors.
func (d *Deps) startupFailure(out EnvInitOutput, timeout time.Duration) string {
	var s string
	switch out.Reason {
	case "exit_code":
		s = fmt.Sprintf("the init command exited with code %d, or the capture after it failed", out.ExitCode)
	case "timed_out":
		s = fmt.Sprintf("the init command timed out after %s", timeout)
	case "cancelled":
		s = "the init command was cancelled because the connection closed"
	default:
		s = "the init command exited with code 0 but the environment was not captured"
	}
	if detail := strings.TrimSpace(strings.ToValidUTF8(out.Stderr, "?")); detail != "" {
		if r := []rune(detail); len(r) > startupDetailRunes {
			detail = string(r[:startupDetailRunes]) + "..."
		}
		s += ": " + detail
	}
	return d.redact(s)
}

// startupDetailRunes limits the standard error text kept in a startup initialization failure.
const startupDetailRunes = 1000

// waitStartup blocks until startup initialization has finished, reporting progress once a second.
// The wait is not counted against any tool timeout.
func (d *Deps) waitStartup(ctx context.Context, req *mcp.CallToolRequest) error {
	if d.SessionEnv == nil {
		return nil
	}
	done := d.SessionEnv.StartupDone()
	select {
	case <-done:
		return nil
	default:
	}
	p := d.progress(ctx, req)
	start := time.Now()
	t := time.NewTicker(progressInterval)
	defer t.Stop()
	for {
		select {
		case <-done:
			return nil
		case <-ctx.Done():
			return fmt.Errorf("cancelled while waiting for startup initialization: %w", ctx.Err())
		case <-t.C:
			p.report(time.Since(start).Seconds(), 0, "waiting for startup initialization of the session environment", true)
		}
	}
}

// startupError returns the error exec_run and job_start report while startup initialization has failed.
func (d *Deps) startupError() error {
	if d.SessionEnv == nil {
		return nil
	}
	info := d.SessionEnv.Info()
	if info.State != sessionenv.StateFailed {
		return nil
	}
	hint := "restart backscratcher with a corrected --init-command"
	if d.Enabled("env_init") || d.Enabled("env_clear") {
		hint = "fix the setup and call env_init, or call env_clear to run without it"
	}
	return failure.Errorf(failure.Unknown, "session environment initialization (--init-command) failed: %s; no command was run; %s", info.Failure, hint)
}

func (d *Deps) envClear(ctx context.Context, req *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, EnvClearOutput, error) {
	if d.SessionEnv == nil {
		return nil, EnvClearOutput{}, errors.New("session environment store is unavailable")
	}
	if err := d.waitStartup(ctx, req); err != nil {
		return nil, EnvClearOutput{}, err
	}
	unlock, err := d.SessionEnv.Lock(ctx)
	if err != nil {
		return nil, EnvClearOutput{}, fmt.Errorf("cancelled: %w", err)
	}
	defer unlock()
	snapshot := d.SessionEnv.Get()
	out := EnvClearOutput{}
	if snapshot != nil {
		out.Cleared = true
		out.Variables = len(snapshot.Added) + len(snapshot.Changed) + len(snapshot.Removed)
	}
	d.SessionEnv.Clear()
	if d.Audit != nil {
		d.Audit.Event("session_env_clear", "cleared", out.Cleared, "variables", out.Variables)
	}
	return nil, out, nil
}
func envInitFailure(result proc.Result, reason string) EnvInitOutput {
	out := EnvInitOutput{Result: result, Reason: reason}
	switch reason {
	case "exit_code":
		out.Message = fmt.Sprintf("the setup command exited with code %d, or the capture after it failed (see stderr); the session environment was not changed. Fix the command and call env_init again.", result.ExitCode)
	case "timed_out":
		out.Message = "the setup command timed out; the session environment was not changed. Raise timeout_sec or simplify the command."
	case "cancelled":
		out.Message = "the call was cancelled; the session environment was not changed."
	case "capture_failed":
		out.Message = "the setup command exited with code 0 but the environment was not captured (does it call exit, or end in a comment?); the session environment was not changed."
	}
	return out
}

func nameSlice(names []string) []string {
	out := make([]string, len(names))
	copy(out, names)
	return out
}

func namePointer(names []string) *[]string {
	out := nameSlice(names)
	return &out
}

func (d *Deps) auditEnvInitApplied(source, shell string, snapshot *sessionenv.Snapshot) {
	if d.Audit != nil {
		d.Audit.Event("session_env_init", "source", source, "shell", shell, "result", "applied", "added", nameSlice(snapshot.Added), "changed", nameSlice(snapshot.Changed), "removed", nameSlice(snapshot.Removed))
	}
}

func (d *Deps) auditEnvInitFailure(source, shell, reason string) {
	if d.Audit != nil {
		d.Audit.Event("session_env_init", "source", source, "shell", shell, "result", "failed", "reason", reason)
	}
}
