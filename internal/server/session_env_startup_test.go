package server

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type startupInfo struct {
	SessionEnv *struct {
		State       string   `json:"state"`
		Source      string   `json:"source"`
		Initialized bool     `json:"initialized"`
		Shell       string   `json:"shell"`
		Added       []string `json:"added"`
	} `json:"session_env"`
}

// startupConn is a server with --init-command configured, connected over an in-memory transport.
type startupConn struct {
	cs     *mcp.ClientSession
	audit  string
	closed func()
}

func connectStartup(t *testing.T, command string, po policy.Options, copts *mcp.ClientOptions) startupConn {
	t.Helper()
	cfg := config.Default()
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	cfg.Policy = po
	cfg.InitShell = sessionEnvShell()
	cfg.InitCommand = command
	if err := cfg.Validate(); err != nil {
		t.Fatal(err)
	}
	al, err := audit.Open(cfg.LogFile)
	if err != nil {
		t.Fatal(err)
	}
	pol, err := NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	s, closeServer := New(cfg, Session{Policy: pol, Audit: al})
	var once atomic.Bool
	stop := func() {
		if once.CompareAndSwap(false, true) {
			closeServer()
			al.Close()
		}
	}
	t.Cleanup(stop)
	return startupConn{cs: testutil.Connect(t, s, copts), audit: cfg.LogFile, closed: stop}
}

func startupSessionEnv(t *testing.T, cs *mcp.ClientSession) *struct {
	State       string   `json:"state"`
	Source      string   `json:"source"`
	Initialized bool     `json:"initialized"`
	Shell       string   `json:"shell"`
	Added       []string `json:"added"`
} {
	t.Helper()
	info := testutil.Call[startupInfo](t, cs, "sys_get_info", nil)
	if info.SessionEnv == nil {
		t.Fatal("sys_get_info has no session_env")
	}
	return info.SessionEnv
}

func startupAuditText(t *testing.T, c startupConn) string {
	t.Helper()
	c.closed()
	b, err := os.ReadFile(testutil.AuditFile(t, c.audit))
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestStartupInitRunsInBackgroundAndToolsWait(t *testing.T) {
	shell := sessionEnvShell()
	name := "BACKSCRATCHER_STARTUP_SLOW"
	marker := filepath.Join(t.TempDir(), "started")
	release := sessionEnvGate(t)
	command := sessionEnvSlowSetup(shell, marker, release) + sessionEnvCommandSeparator(shell) + sessionEnvSetCommand(shell, name, "startup-value")
	var progress atomic.Int32
	c := connectStartup(t, command, policy.Options{}, &mcp.ClientOptions{
		ProgressNotificationHandler: func(context.Context, *mcp.ProgressNotificationClientRequest) { progress.Add(1) },
	})

	// sys_get_info answers at once, while the initialization is still running (held at the gate).
	// A call that waited for the initialization could not return before the setup's safety limit (about 20 s).
	begin := time.Now()
	if se := startupSessionEnv(t, c.cs); se.State != "initializing" || se.Source != "startup" || se.Initialized {
		t.Fatalf("session_env while running = %+v", se)
	}
	if time.Since(begin) > 10*time.Second {
		t.Fatalf("sys_get_info waited for the initialization: %s", time.Since(begin))
	}
	// Open the gate once the exec_run below has reported progress while waiting (or after 15 s).
	go func() {
		deadline := time.Now().Add(15 * time.Second)
		for progress.Load() == 0 && time.Now().Before(deadline) {
			time.Sleep(10 * time.Millisecond)
		}
		os.WriteFile(release, nil, 0o600)
	}()

	// exec_run waits for the initialization; the wait does not count against timeout_sec.
	params := &mcp.CallToolParams{Name: "exec_run", Arguments: map[string]any{
		"shell": shell, "command": sessionEnvPrintCommand(shell, name), "timeout_sec": 1,
	}}
	params.SetProgressToken("wait")
	res, err := c.cs.CallTool(context.Background(), params)
	if err != nil || res.IsError {
		t.Fatalf("exec_run = %v, %v", err, res)
	}
	if !strings.Contains(testutil.Text(res), "startup-value") {
		t.Fatalf("exec_run did not see the startup environment: %s", testutil.Text(res))
	}
	if progress.Load() == 0 {
		t.Error("no progress was reported while waiting")
	}
	if _, err := os.Stat(marker); err != nil {
		t.Errorf("the init command did not run: %v", err)
	}

	se := startupSessionEnv(t, c.cs)
	if se.State != "ready" || se.Source != "startup" || !se.Initialized || !contains(se.Added, name) {
		t.Fatalf("session_env after = %+v", se)
	}

	log := startupAuditText(t, c)
	if !strings.Contains(log, `"msg":"session_env_init"`) || !strings.Contains(log, `"source":"startup"`) || !strings.Contains(log, `"result":"applied"`) {
		t.Errorf("audit log has no startup session_env_init record:\n%s", log)
	}
	if strings.Contains(log, "startup-value") || strings.Contains(log, marker) {
		t.Errorf("audit log contains the init command or a value:\n%s", log)
	}
}

func TestStartupInitFailureAndRecovery(t *testing.T) {
	shell := sessionEnvShell()
	for _, recovery := range []string{"env_init", "env_clear"} {
		t.Run(recovery, func(t *testing.T) {
			c := connectStartup(t, sessionEnvFailCommand(shell), policy.Options{}, nil)
			msg := testutil.CallErr(t, c.cs, "exec_run", map[string]any{"shell": shell, "command": sessionEnvPrintCommand(shell, "PATH")})
			for _, want := range []string{"--init-command", "code 7", "failure-error", "no command was run"} {
				if !strings.Contains(msg, want) {
					t.Errorf("exec_run error %q lacks %q", msg, want)
				}
			}
			if msg := testutil.CallErr(t, c.cs, "job_start", map[string]any{"shell": shell, "command": sessionEnvPrintCommand(shell, "PATH")}); !strings.Contains(msg, "--init-command") {
				t.Errorf("job_start error = %q", msg)
			}
			if se := startupSessionEnv(t, c.cs); se.State != "failed" || se.Source != "startup" || se.Initialized {
				t.Fatalf("session_env after failure = %+v", se)
			}
			// Other tools keep working.
			testutil.Call[map[string]any](t, c.cs, "sys_get_info", nil)

			// A failing env_init changes nothing; a successful one, or env_clear, recovers.
			bad, _ := callSessionEnvInit(t, c.cs, map[string]any{"shell": shell, "command": sessionEnvFailCommand(shell)})
			if bad.Applied {
				t.Fatal("failing env_init was applied")
			}
			if se := startupSessionEnv(t, c.cs); se.State != "failed" {
				t.Fatalf("state after a failing env_init = %+v", se)
			}
			wantSource := ""
			if recovery == "env_init" {
				name := "BACKSCRATCHER_STARTUP_RECOVER"
				ok, _ := callSessionEnvInit(t, c.cs, map[string]any{"shell": shell, "command": sessionEnvSetCommand(shell, name, "recovered")})
				if !ok.Applied {
					t.Fatalf("env_init = %+v", ok)
				}
				wantSource = "env_init"
			} else {
				testutil.Call[map[string]any](t, c.cs, "env_clear", nil)
			}
			se := startupSessionEnv(t, c.cs)
			if se.State != "ready" || se.Source != wantSource {
				t.Fatalf("session_env after recovery = %+v", se)
			}
			out := testutil.Call[sessionEnvExecResult](t, c.cs, "exec_run", map[string]any{"shell": shell, "command": sessionEnvPrintCommand(shell, "BACKSCRATCHER_STARTUP_RECOVER")})
			if got := strings.TrimSpace(out.Stdout); got != map[string]string{"env_init": "recovered", "env_clear": ""}[recovery] {
				t.Fatalf("exec_run after recovery printed %q", got)
			}
			log := startupAuditText(t, c)
			if !strings.Contains(log, `"source":"startup"`) || !strings.Contains(log, `"result":"failed"`) || !strings.Contains(log, `"reason":"exit_code"`) {
				t.Errorf("audit log lacks the failed startup record:\n%s", log)
			}
		})
	}
}

// TestStartupInitFailureWithoutRecoveryTools checks a failed --init-command when env_init and
// env_clear are not published (--read-only, or --tools that names neither). The connection stays open and
// session_env.state stays failed. Calling the hidden tools does not recover. exec_run and job_start
// keep failing: when they are still published they report the startup failure and run no command;
// under --read-only they are not published, so a call is rejected as an unknown tool.
func TestStartupInitFailureWithoutRecoveryTools(t *testing.T) {
	shell := sessionEnvShell()
	for _, tc := range []struct {
		name     string
		options  policy.Options
		wantExec bool
	}{
		{name: "read-only", options: policy.Options{ReadOnly: true}},
		{name: "tools exclude both", options: policy.Options{Tools: "all,-env_init,-env_clear"}, wantExec: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			readable := filepath.Join(t.TempDir(), "note.txt")
			if err := os.WriteFile(readable, []byte("kept\n"), 0o600); err != nil {
				t.Fatal(err)
			}
			marker := filepath.Join(t.TempDir(), "ran")
			command := "printf ran > '" + marker + "'"
			if shell == "cmd" {
				command = `echo ran> "` + marker + `"`
			}
			c := connectStartup(t, sessionEnvFailCommand(shell), tc.options, nil)
			testutil.WaitFor(t, 20*time.Second, "startup initialization did not fail", func() bool {
				se := startupSessionEnv(t, c.cs)
				if se.State == "ready" {
					t.Fatal("startup initialization succeeded")
				}
				return se.State == "failed"
			})
			se := startupSessionEnv(t, c.cs)
			if se.State != "failed" || se.Source != "startup" || se.Initialized {
				t.Fatalf("session_env = %+v", se)
			}

			names := testutil.ToolSet(t, c.cs)
			if names["env_init"] || names["env_clear"] {
				t.Fatalf("env tools published: env_init=%t env_clear=%t", names["env_init"], names["env_clear"])
			}
			if names["exec_run"] != tc.wantExec || names["job_start"] != tc.wantExec {
				t.Fatalf("exec_run=%t job_start=%t, want published=%t", names["exec_run"], names["job_start"], tc.wantExec)
			}

			args := map[string]any{"shell": shell, "command": command}
			assertStartupExecKeepsFailing(t, c.cs, args, tc.wantExec)
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Fatalf("a command ran despite the failed initialization: %v", err)
			}

			// A call that would recover if the tool were published must not change the state.
			recover := map[string]any{"shell": shell, "command": sessionEnvSetCommand(shell, "BACKSCRATCHER_SHOULD_NOT_APPLY", "nope")}
			for _, call := range []struct {
				name string
				args map[string]any
			}{
				{name: "env_init", args: recover},
				{name: "env_clear"},
			} {
				msg := callToolError(t, c.cs, call.name, call.args)
				if !strings.Contains(msg, "unknown tool") || !strings.Contains(msg, call.name) {
					t.Errorf("%s error = %q, want unknown tool", call.name, msg)
				}
			}
			if se := startupSessionEnv(t, c.cs); se.State != "failed" || se.Source != "startup" || se.Initialized {
				t.Fatalf("session_env after calling hidden tools = %+v", se)
			}
			assertStartupExecKeepsFailing(t, c.cs, args, tc.wantExec)
			if _, err := os.Stat(marker); !os.IsNotExist(err) {
				t.Fatalf("a command ran after calling the hidden tools: %v", err)
			}

			read := testutil.Call[struct {
				Content string `json:"content"`
			}](t, c.cs, "fs_read", map[string]any{"path": readable})
			if read.Content != "kept\n" {
				t.Fatalf("fs_read = %q", read.Content)
			}
		})
	}
}

// assertStartupExecKeepsFailing calls exec_run and job_start twice. published means both tools are
// in the tool list and must report the startup failure; otherwise each call is an unknown tool.
func assertStartupExecKeepsFailing(t *testing.T, cs *mcp.ClientSession, args map[string]any, published bool) {
	t.Helper()
	for range 2 {
		for _, name := range []string{"exec_run", "job_start"} {
			msg := callToolError(t, cs, name, args)
			if !published {
				if !strings.Contains(msg, "unknown tool") || !strings.Contains(msg, name) {
					t.Errorf("%s error = %q, want unknown tool", name, msg)
				}
				continue
			}
			for _, want := range []string{"--init-command", "code 7", "failure-error", "no command was run", "restart backscratcher"} {
				if !strings.Contains(msg, want) {
					t.Errorf("%s error %q lacks %q", name, msg, want)
				}
			}
			if strings.Contains(msg, "call env_init") || strings.Contains(msg, "call env_clear") {
				t.Errorf("%s error suggests a recovery tool: %q", name, msg)
			}
		}
	}
}

// callToolError calls a tool and returns the error text. A hidden tool fails as a protocol error;
// a published tool fails as a tool error. Success fails the test.
func callToolError(t *testing.T, cs *mcp.ClientSession, name string, args map[string]any) string {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: name, Arguments: args})
	if err != nil {
		return err.Error()
	}
	if res == nil || !res.IsError {
		t.Fatalf("%s succeeded", name)
	}
	return testutil.Text(res)
}

func TestStartupInitIsNotRestrictedByToolPolicy(t *testing.T) {
	shell := sessionEnvShell()
	name := "BACKSCRATCHER_STARTUP_POLICY"
	// The deny pattern matches the init command, and --allow-command allows no program: tool calls
	// are refused, but the administrator's init command runs.
	c := connectStartup(t, sessionEnvSetCommand(shell, name, "policy-value"), policy.Options{
		DenyCommands:  []string{name},
		AllowCommands: []string{"no-such-program"},
	}, nil)
	testutil.WaitFor(t, 20*time.Second, "startup initialization did not finish", func() bool {
		return startupSessionEnv(t, c.cs).State != "initializing"
	})
	if se := startupSessionEnv(t, c.cs); se.State != "ready" || !se.Initialized || !contains(se.Added, name) {
		t.Fatalf("session_env = %+v", se)
	}
}

func TestStartupInitAppliesUnsetEnvAndRedact(t *testing.T) {
	shell := sessionEnvShell()
	name := "BACKSCRATCHER_STARTUP_UNSET"
	c := connectStartup(t, sessionEnvSetCommand(shell, name, "hidden"), policy.Options{UnsetEnv: []string{name}}, nil)
	out := testutil.Call[sessionEnvExecResult](t, c.cs, "exec_run", map[string]any{"shell": shell, "command": sessionEnvPrintCommand(shell, name)})
	if strings.TrimSpace(out.Stdout) != "" {
		t.Fatalf("--unset-env variable reached the command: %q", out.Stdout)
	}

	secret := "SECRET-12345"
	failing := "printf " + secret + " >&2; exit 3"
	if shell == "cmd" {
		failing = "echo " + secret + " 1>&2 & exit /b 3"
	}
	r := connectStartup(t, failing, policy.Options{RedactPatterns: []string{`SECRET-\d+`}}, nil)
	msg := testutil.CallErr(t, r.cs, "exec_run", map[string]any{"shell": shell, "command": sessionEnvPrintCommand(shell, "PATH")})
	if strings.Contains(msg, secret) || !strings.Contains(msg, "REDACTED") {
		t.Fatalf("failure text is not redacted: %q", msg)
	}
}

func TestStartupInitEnvToolsWaitAndCancelEndsOnlyTheWait(t *testing.T) {
	shell := sessionEnvShell()
	name := "BACKSCRATCHER_STARTUP_WAIT"
	marker := filepath.Join(t.TempDir(), "started")
	release := sessionEnvGate(t)
	command := sessionEnvSlowSetup(shell, marker, release) + sessionEnvCommandSeparator(shell) + sessionEnvSetCommand(shell, name, "v")
	c := connectStartup(t, command, policy.Options{}, nil)

	// Cancelling a waiting call ends the wait but not the initialization (held at the gate,
	// so only a cancel that took effect can return before the setup's safety limit of about 20 s).
	ctx, cancel := context.WithTimeout(context.Background(), 300*time.Millisecond)
	defer cancel()
	begin := time.Now()
	res, err := c.cs.CallTool(ctx, &mcp.CallToolParams{Name: "exec_run", Arguments: map[string]any{"shell": shell, "command": sessionEnvPrintCommand(shell, name)}})
	if err == nil && (res == nil || !res.IsError) {
		t.Fatalf("a cancelled wait succeeded: %v", res)
	}
	if time.Since(begin) > 10*time.Second {
		t.Fatalf("cancel took %s (the initialization was still held)", time.Since(begin))
	}
	openSessionEnvGate(t, release)

	// env_clear also waits, then clears what the initialization set.
	out := testutil.Call[struct {
		Cleared bool `json:"cleared"`
	}](t, c.cs, "env_clear", nil)
	if !out.Cleared {
		t.Fatal("env_clear did not wait for the initialization and clear its environment")
	}
	if se := startupSessionEnv(t, c.cs); se.State != "ready" || se.Source != "" || se.Initialized {
		t.Fatalf("session_env after env_clear = %+v", se)
	}
}

func TestStartupInitStopsWithTheConnection(t *testing.T) {
	root := t.TempDir()
	t.Setenv("TMPDIR", root)
	t.Setenv("TEMP", root)
	t.Setenv("TMP", root)
	shell := sessionEnvShell()
	marker := filepath.Join(t.TempDir(), "started")
	c := connectStartup(t, sessionEnvSleepCommand(shell)+sessionEnvCommandSeparator(shell)+sessionEnvSlowSetup(shell, marker, sessionEnvGate(t)), policy.Options{}, nil)
	testutil.WaitFor(t, 10*time.Second, "the init command did not start", func() bool {
		entries, _ := os.ReadDir(root)
		for _, e := range entries {
			if strings.HasPrefix(e.Name(), "backscratcher-envcapture-") {
				return true
			}
		}
		return false
	})
	begin := time.Now()
	c.closed()
	if time.Since(begin) > 10*time.Second {
		t.Fatalf("closing the server took %s", time.Since(begin))
	}
	assertNoSessionEnvCaptureDirs(t, root)
}

func TestStartupInitAbsentWithoutOption(t *testing.T) {
	cs := connect(t)
	se := startupSessionEnv(t, cs)
	if se.State != "ready" || se.Source != "" || se.Initialized {
		t.Fatalf("session_env without startup initialization = %+v", se)
	}
}
