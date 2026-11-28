package tools

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/host-shell-mcp/internal/proc"
	"github.com/hondarer/host-shell-mcp/internal/sessionenv"
)

// EnvInitInput describes a shell command whose environment changes become session state.
type EnvInitInput struct {
	Command        string `json:"command" jsonschema:"setup command line run in shell; the environment it leaves behind is kept (for example call \"C:\\path\\to\\vcvars64.bat\" for cmd, or . ./env.sh for sh or bash)"`
	Shell          string `json:"shell,omitempty" jsonschema:"shell for command: sh, bash or pwsh on Linux; cmd, powershell or pwsh on Windows (default: default_shell in sys_get_info); write command for this shell (vcvars64.bat needs cmd)"`
	Cwd            string `json:"cwd,omitempty" jsonschema:"working directory of the setup command (default: server startup directory); not kept in the session environment"`
	TimeoutSec     int    `json:"timeout_sec,omitempty" jsonschema:"timeout in seconds; kills the process tree on expiry and leaves the session environment unchanged"`
	OutputEncoding string `json:"output_encoding,omitempty" jsonschema:"stdout/stderr encoding: auto (default), utf-8, system, or a charset name (shift_jis, euc-jp, utf-16le, ...)"`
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
		Description: "Run a setup command once, such as MSVC vcvars64.bat or a site-specific .cmd wrapper (shell cmd, with call), \". ./env.sh\" (sh or bash), or Enter-VsDevShell (powershell or pwsh), and keep the environment variables it adds, changes or removes as the session environment. exec_run and job_start then start every process with them until env_clear, the next env_init, or the end of this connection; exec_sudo and the admin tools do not use them. Each call starts from the host's original environment and replaces the previous session environment, so repeating a setup does not grow PATH; put several setup steps in one command line (for example call a.bat && call b.bat). Only variables carry over, not the working directory, shell functions or aliases. If the command exits non-zero, times out or is cancelled, nothing changes and exit_code, stdout and stderr are returned with applied false. The response lists the names, never the values, of the variables that changed. Use it when build tools such as cl, link, nmake or a cross compiler are not found on PATH, and ask the user which setup command to run before calling it.",
		Annotations: destructive(),
	}, d.envInit)
	add(r, groupExec, &mcp.Tool{
		Name:        "env_clear",
		Title:       "Clear session environment",
		Description: "Discard the session environment set by env_init so that exec_run and job_start start from the host's original environment again. Running commands and jobs keep the environment they started with. Succeeds with cleared false when there is nothing to clear.",
		Annotations: additive(true),
	}, d.envClear)
}

func (d *Deps) envInit(ctx context.Context, req *mcp.CallToolRequest, in EnvInitInput) (*mcp.CallToolResult, EnvInitOutput, error) {
	if in.Command == "" {
		return nil, EnvInitOutput{}, errors.New("command is required")
	}
	shell := cmp.Or(in.Shell, d.DefaultShell)
	if err := validateEnvShell(shell); err != nil {
		return nil, EnvInitOutput{}, err
	}
	stdinDefault := d.stdinDefault(CommandSpec{Shell: shell}, false)
	output, _, stdinEnc, err := (IOEncoding{OutputEncoding: in.OutputEncoding}).resolve("", stdinDefault)
	if err != nil {
		return nil, EnvInitOutput{}, err
	}
	wrapped, err := proc.WrapCapture(shell, in.Command)
	if err != nil {
		return nil, EnvInitOutput{}, err
	}
	if d.SessionEnv == nil {
		return nil, EnvInitOutput{}, errors.New("session environment store is unavailable")
	}
	unlock, err := d.SessionEnv.Lock(ctx)
	if err != nil {
		if ctx.Err() != nil {
			result := proc.Result{ExitCode: -1, Cancelled: true}
			out := envInitFailure(result, "cancelled")
			d.auditEnvInitFailure(shell, "cancelled")
			return nil, out, nil
		}
		return nil, EnvInitOutput{}, err
	}
	// Keep initialization serialized through capture, comparison, and the single snapshot swap.
	defer unlock()
	if ctx.Err() != nil {
		result := proc.Result{ExitCode: -1, Cancelled: true}
		out := envInitFailure(result, "cancelled")
		d.auditEnvInitFailure(shell, "cancelled")
		return nil, out, nil
	}

	capture, err := sessionenv.Prepare()
	if err != nil {
		return nil, EnvInitOutput{}, err
	}
	defer func() {
		if err := capture.Cleanup(); err != nil {
			log.Printf("host-shell env capture: cleanup: %v", err)
		}
	}()

	command := CommandSpec{Command: wrapped, Shell: shell, Cwd: in.Cwd}
	spec := d.commandSpec(command, false, stdinEnc)
	spec.Env = capture.ExtraEnv
	tap, stop := watchOutput(d.progress(ctx, req))
	defer stop()
	result, runErr := proc.Run(ctx, spec, proc.Options{
		DefaultShell: d.DefaultShell,
		Output:       output,
		Timeout:      d.Cfg.ClampTimeout(in.TimeoutSec),
		MaxOutput:    d.Cfg.MaxOutputBytes,
		OnOutput:     tap,
	})
	if runErr != nil && !result.TimedOut && !result.Cancelled && ctx.Err() == nil {
		return nil, EnvInitOutput{}, runErr
	}
	if ctx.Err() != nil {
		result.Cancelled = true
		result.ExitCode = -1
	}
	// Failed or incomplete captures leave the previous immutable snapshot in place.
	if result.Cancelled {
		out := envInitFailure(result, "cancelled")
		d.auditEnvInitFailure(shell, "cancelled")
		return nil, out, nil
	}
	if result.TimedOut {
		out := envInitFailure(result, "timed_out")
		d.auditEnvInitFailure(shell, "timed_out")
		return nil, out, nil
	}
	if result.ExitCode != 0 {
		out := envInitFailure(result, "exit_code")
		d.auditEnvInitFailure(shell, "exit_code")
		return nil, out, nil
	}

	before, beforeErr := capture.ReadBefore()
	after, afterErr := capture.ReadAfter()
	if beforeErr != nil || afterErr != nil {
		out := envInitFailure(result, "capture_failed")
		d.auditEnvInitFailure(shell, "capture_failed")
		return nil, out, nil
	}

	snapshot := sessionenv.Diff(before, after)
	snapshot.Shell = shell
	snapshot.CreatedAt = time.Now()
	d.SessionEnv.Replace(snapshot)
	out := EnvInitOutput{
		Result:  result,
		Applied: true,
		Added:   nameSlice(snapshot.Added),
		Changed: nameSlice(snapshot.Changed),
		Removed: nameSlice(snapshot.Removed),
	}
	if len(snapshot.Added)+len(snapshot.Changed)+len(snapshot.Removed) == 0 {
		out.Message = "the setup command changed no variables; the session environment is now empty."
	}
	d.auditEnvInitApplied(shell, snapshot)
	return nil, out, nil
}

func (d *Deps) envClear(ctx context.Context, _ *mcp.CallToolRequest, _ struct{}) (*mcp.CallToolResult, EnvClearOutput, error) {
	if d.SessionEnv == nil {
		return nil, EnvClearOutput{}, errors.New("session environment store is unavailable")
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
		d.SessionEnv.Clear()
	}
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

func (d *Deps) auditEnvInitApplied(shell string, snapshot *sessionenv.Snapshot) {
	if d.Audit != nil {
		d.Audit.Event("session_env_init", "shell", shell, "result", "applied", "added", nameSlice(snapshot.Added), "changed", nameSlice(snapshot.Changed), "removed", nameSlice(snapshot.Removed))
	}
}

func (d *Deps) auditEnvInitFailure(shell, reason string) {
	if d.Audit != nil {
		d.Audit.Event("session_env_init", "shell", shell, "result", "failed", "reason", reason)
	}
}

func validateEnvShell(shell string) error {
	if runtime.GOOS == "windows" {
		switch shell {
		case "cmd", "powershell", "pwsh":
			return nil
		}
		return fmt.Errorf("shell %q is not supported on this OS (use cmd, powershell or pwsh)", shell)
	}
	switch shell {
	case "sh", "bash", "pwsh":
		return nil
	}
	return fmt.Errorf("shell %q is not supported on this OS (use sh, bash or pwsh)", shell)
}
