package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
)

func TestEnvInitAndClear(t *testing.T) {
	d := newSessionEnvDeps(t)
	logPath := filepath.Join(t.TempDir(), "audit.log")
	al, err := audit.Open(logPath)
	if err != nil {
		t.Fatal(err)
	}
	d.Audit = al

	for _, name := range []string{"BACKSCRATCHER_ENV_43_CHANGED", "BACKSCRATCHER_ENV_43_REMOVED"} {
		t.Setenv(name, "before-value")
	}
	shell, command := envInitCommand()
	_, out, err := d.envInit(context.Background(), nil, EnvInitInput{Shell: shell, Command: command})
	if err != nil {
		t.Fatalf("envInit() error = %v", err)
	}
	if !out.Applied || out.Reason != "" {
		t.Fatalf("envInit() applied=%t reason=%q", out.Applied, out.Reason)
	}
	if out.Added == nil || !slices.Equal(out.Added, []string{"BACKSCRATCHER_ENV_43_ADDED"}) {
		t.Errorf("added = %v, want [BACKSCRATCHER_ENV_43_ADDED]", out.Added)
	}
	if out.Changed == nil || !slices.Equal(out.Changed, []string{"BACKSCRATCHER_ENV_43_CHANGED"}) {
		t.Errorf("changed = %v, want [BACKSCRATCHER_ENV_43_CHANGED]", out.Changed)
	}
	if out.Removed == nil || !slices.Equal(out.Removed, []string{"BACKSCRATCHER_ENV_43_REMOVED"}) {
		t.Errorf("removed = %v, want [BACKSCRATCHER_ENV_43_REMOVED]", out.Removed)
	}
	if snapshot := d.SessionEnv.Get(); snapshot == nil || snapshot.Set["BACKSCRATCHER_ENV_43_ADDED"] != "added-value" || snapshot.Shell != shell || snapshot.CreatedAt.IsZero() {
		t.Fatalf("stored snapshot = %#v", snapshot)
	}
	Prepare(d)
	_, info, err := d.sysGetInfo(context.Background(), nil, struct{}{})
	if err != nil {
		t.Fatal(err)
	}
	if info.SessionEnv == nil || !info.SessionEnv.Initialized || info.SessionEnv.Shell != shell {
		t.Fatalf("sys_get_info session_env = %#v", info.SessionEnv)
	}
	if _, err := time.Parse(time.RFC3339, info.SessionEnv.InitializedAt); err != nil {
		t.Errorf("initialized_at %q is not RFC3339: %v", info.SessionEnv.InitializedAt, err)
	}
	if info.SessionEnv.Added == nil || !slices.Equal(info.SessionEnv.Added, []string{"BACKSCRATCHER_ENV_43_ADDED"}) {
		t.Errorf("sys_get_info added = %v", info.SessionEnv.Added)
	}

	_, cleared, err := d.envClear(context.Background(), nil, struct{}{})
	if err != nil {
		t.Fatalf("envClear() error = %v", err)
	}
	if !cleared.Cleared || cleared.Variables != 3 || d.SessionEnv.Get() != nil {
		t.Fatalf("envClear() = %#v, snapshot=%#v", cleared, d.SessionEnv.Get())
	}
	_, cleared, err = d.envClear(context.Background(), nil, struct{}{})
	if err != nil || cleared.Cleared || cleared.Variables != 0 {
		t.Fatalf("empty envClear() = %#v, %v", cleared, err)
	}

	data, err := os.ReadFile(strings.TrimSuffix(logPath, filepath.Ext(logPath)) + "-" + time.Now().Format("2006-01-02") + filepath.Ext(logPath))
	if err != nil {
		t.Fatal(err)
	}
	logText := string(data)
	for _, name := range []string{"session_env_init", "session_env_clear", "BACKSCRATCHER_ENV_43_ADDED", "BACKSCRATCHER_ENV_43_CHANGED", "BACKSCRATCHER_ENV_43_REMOVED"} {
		if !strings.Contains(logText, name) {
			t.Errorf("audit log does not contain %q: %s", name, logText)
		}
	}
	for _, value := range []string{"added-value", "setup-value", "before-value"} {
		if strings.Contains(logText, value) {
			t.Errorf("audit log contains environment value %q", value)
		}
	}
	var events []map[string]any
	for _, line := range strings.Split(strings.TrimSpace(logText), "\n") {
		var event map[string]any
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			t.Fatal(err)
		}
		events = append(events, event)
	}
	if len(events) != 3 {
		t.Fatalf("audit event count = %d, want init + two clears", len(events))
	}
}

func TestEnvInitFailuresPreserveSnapshot(t *testing.T) {
	d := newSessionEnvDeps(t)
	previous := &sessionenv.Snapshot{Set: map[string]string{"BACKSCRATCHER_ENV_43_OLD": "keep"}, Added: []string{"BACKSCRATCHER_ENV_43_OLD"}}
	d.SessionEnv.Replace(previous)
	shell, command := envFailureCommand()
	_, out, err := d.envInit(context.Background(), nil, EnvInitInput{Shell: shell, Command: command})
	if err != nil {
		t.Fatalf("envInit() error = %v", err)
	}
	if out.Applied || out.Reason != "exit_code" || d.SessionEnv.Get() != previous {
		t.Fatalf("envInit failure = %#v; snapshot=%#v", out, d.SessionEnv.Get())
	}
	if out.Message == "" || out.Added != nil || out.Changed != nil || out.Removed != nil {
		t.Fatalf("failure output has wrong optional fields: %#v", out)
	}
}

func TestEnvInitNoopReplacesWithEmptySnapshotAndReturnsEmptyArrays(t *testing.T) {
	d := newSessionEnvDeps(t)
	d.SessionEnv.Replace(&sessionenv.Snapshot{Set: map[string]string{"BACKSCRATCHER_ENV_43_OLD": "value"}, Added: []string{"BACKSCRATCHER_ENV_43_OLD"}})
	shell, command := envNoopCommand()
	_, out, err := d.envInit(context.Background(), nil, EnvInitInput{Shell: shell, Command: command})
	if err != nil {
		t.Fatalf("envInit() error = %v", err)
	}
	if !out.Applied || out.Message != "the setup command changed no variables; the session environment is now empty." || d.SessionEnv.Get() != nil {
		t.Fatalf("no-op init = %#v, snapshot=%#v", out, d.SessionEnv.Get())
	}
	for name, values := range map[string][]string{"added": out.Added, "changed": out.Changed, "removed": out.Removed} {
		if values == nil || len(values) != 0 {
			t.Errorf("%s = %v, want an empty array", name, values)
		}
	}
	b, err := json.Marshal(out)
	if err != nil {
		t.Fatal(err)
	}
	for _, field := range []string{`"added":[]`, `"changed":[]`, `"removed":[]`} {
		if !strings.Contains(string(b), field) {
			t.Errorf("JSON output missing %s: %s", field, b)
		}
	}
}

func TestEnvInitCaptureFailedPreservesSnapshot(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("cmd comment behavior is Windows-specific")
	}
	d := newSessionEnvDeps(t)
	previous := &sessionenv.Snapshot{Set: map[string]string{"BACKSCRATCHER_ENV_43_OLD": "keep"}, Added: []string{"BACKSCRATCHER_ENV_43_OLD"}}
	d.SessionEnv.Replace(previous)
	_, out, err := d.envInit(context.Background(), nil, EnvInitInput{Shell: "cmd", Command: "rem capture command is swallowed"})
	if err != nil {
		t.Fatalf("envInit() error = %v", err)
	}
	if out.Applied || out.Reason != "capture_failed" || d.SessionEnv.Get() != previous {
		t.Fatalf("capture failure = %#v; snapshot=%#v", out, d.SessionEnv.Get())
	}
}

func TestEnvInitValidatesBeforeLocking(t *testing.T) {
	d := newSessionEnvDeps(t)
	unlock, err := d.SessionEnv.Lock(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer unlock()

	if _, _, err := d.envInit(context.Background(), nil, EnvInitInput{}); err == nil || err.Error() != "command is required" {
		t.Fatalf("empty command error = %v", err)
	}
	if runtime.GOOS == "windows" {
		_, _, err = d.envInit(context.Background(), nil, EnvInitInput{Command: "echo unused", Shell: "sh"})
	} else {
		_, _, err = d.envInit(context.Background(), nil, EnvInitInput{Command: "echo unused", Shell: "cmd"})
	}
	if err == nil || !strings.Contains(err.Error(), "is not supported on this OS") {
		t.Fatalf("unsupported shell error = %v", err)
	}
}

func TestEnvInitPolicyArguments(t *testing.T) {
	d := newSessionEnvDeps(t)
	root := t.TempDir()
	shell := d.DefaultShell
	pol, err := policy.New(policy.Options{
		AllowCommands:  []string{shell},
		DenyCommands:   []string{"denied"},
		AllowReadPaths: []string{root},
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	d.Policy = pol
	if err := d.checkPolicy(EnvInitInput{Command: "echo permitted", Cwd: root}); err != nil {
		t.Fatalf("allowed input rejected: %v", err)
	}
	if err := d.checkPolicy(EnvInitInput{Command: "denied", Cwd: root}); err == nil {
		t.Fatal("deny-command did not inspect the setup command")
	}
	if err := d.checkPolicy(EnvInitInput{Command: "echo permitted", Cwd: t.TempDir()}); err == nil {
		t.Fatal("allow-read-path did not inspect cwd")
	}
	otherShell := "pwsh"
	if shell == otherShell {
		otherShell = "cmd"
	}
	if err := d.checkPolicy(EnvInitInput{Command: "echo permitted", Shell: otherShell, Cwd: root}); err == nil {
		t.Fatal("allow-command did not inspect the selected shell")
	}
}

func TestSysGetInfoSessionEnvRequiresExposedEnvInit(t *testing.T) {
	for _, tc := range []struct {
		name  string
		opt   policy.Options
		shown bool
	}{
		{name: "enabled", shown: true},
		{name: "read_only", opt: policy.Options{ReadOnly: true}},
		{name: "excluded", opt: policy.Options{Tools: "all,-env_init"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pol, err := policy.New(tc.opt, Catalog())
			if err != nil {
				t.Fatal(err)
			}
			d := newSessionEnvDeps(t)
			d.Policy = pol
			Prepare(d)
			_, out, err := d.sysGetInfo(context.Background(), nil, struct{}{})
			if err != nil {
				t.Fatal(err)
			}
			if (out.SessionEnv != nil) != tc.shown {
				t.Fatalf("session_env = %#v, shown=%t", out.SessionEnv, tc.shown)
			}
			if tc.shown && out.SessionEnv.Initialized {
				t.Fatalf("session_env unexpectedly initialized: %#v", out.SessionEnv)
			}
		})
	}
}

func TestSessionEnvToolPolicy(t *testing.T) {
	catalog := Catalog()
	if catalog["env_init"] != groupExec || catalog["env_clear"] != groupExec {
		t.Fatalf("session environment tool groups: env_init=%q env_clear=%q", catalog["env_init"], catalog["env_clear"])
	}
	for _, tc := range []struct {
		name      string
		options   policy.Options
		wantInit  bool
		wantClear bool
	}{
		{name: "group", options: policy.Options{Tools: "exec"}, wantInit: true, wantClear: true},
		{name: "tool name", options: policy.Options{Tools: "env_init"}, wantInit: true},
		{name: "init excluded", options: policy.Options{Tools: "all,-env_init"}, wantClear: true},
		{name: "group excluded", options: policy.Options{Tools: "all,-exec"}},
		{name: "read only", options: policy.Options{ReadOnly: true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pol, err := policy.New(tc.options, catalog)
			if err != nil {
				t.Fatal(err)
			}
			d := newSessionEnvDeps(t)
			d.Policy = pol
			registry := Prepare(d)
			found := map[string]*mcp.Tool{}
			for _, def := range registry.tools {
				if def.tool.Name == "env_init" || def.tool.Name == "env_clear" {
					found[def.tool.Name] = def.tool
				}
			}
			if (found["env_init"] != nil) != tc.wantInit || (found["env_clear"] != nil) != tc.wantClear {
				t.Fatalf("registered env tools: init=%t clear=%t", found["env_init"] != nil, found["env_clear"] != nil)
			}
		})
	}

	pol, err := policy.New(policy.Options{Confirm: "env_init,env_clear"}, catalog)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"env_init", "env_clear"} {
		if !pol.NeedsConfirm(policy.Tool{Name: name, Group: groupExec}) {
			t.Errorf("confirm selector did not select %s", name)
		}
	}

	registry := Prepare(&Deps{Policy: policy.Unrestricted()})
	for _, def := range registry.tools {
		annotations := def.tool.Annotations
		switch def.tool.Name {
		case "env_init":
			if !*annotations.DestructiveHint || *annotations.OpenWorldHint || annotations.ReadOnlyHint {
				t.Errorf("env_init annotations = %#v", annotations)
			}
		case "env_clear":
			if *annotations.DestructiveHint || !annotations.IdempotentHint || *annotations.OpenWorldHint || annotations.ReadOnlyHint {
				t.Errorf("env_clear annotations = %#v", annotations)
			}
		}
	}
}

func envInitCommand() (shell, command string) {
	if runtime.GOOS == "windows" {
		return "cmd", `set "BACKSCRATCHER_ENV_43_CHANGED=setup-value" && set "BACKSCRATCHER_ENV_43_ADDED=added-value" && set "BACKSCRATCHER_ENV_43_REMOVED="`
	}
	return "sh", "export BACKSCRATCHER_ENV_43_CHANGED=setup-value; export BACKSCRATCHER_ENV_43_ADDED=added-value; unset BACKSCRATCHER_ENV_43_REMOVED"
}

func envFailureCommand() (shell, command string) {
	if runtime.GOOS == "windows" {
		return "cmd", "exit /b 7"
	}
	return "sh", "false"
}

func envNoopCommand() (shell, command string) {
	if runtime.GOOS == "windows" {
		return "cmd", "ver >nul"
	}
	return "sh", ":"
}
