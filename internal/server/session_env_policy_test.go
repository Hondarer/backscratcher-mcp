package server

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestSessionEnvCommandAndPathPolicies(t *testing.T) {
	shell := sessionEnvShell()
	variable := "BACKSCRATCHER_SERVER_44_POLICY"
	command := sessionEnvSetCommand(shell, variable, "allowed")

	cs := connectWith(t, policy.Options{AllowCommands: []string{"echo"}}, nil)
	if msg := testutil.CallErr(t, cs, "env_init", map[string]any{"shell": shell, "command": command}); !strings.Contains(msg, "is not allowed") {
		t.Fatalf("env_init allowed without its shell: %s", msg)
	}

	cs = connectWith(t, policy.Options{
		AllowCommands: []string{shell},
		DenyCommands:  []string{"DENIED_SETUP_MARKER"},
	}, nil)
	if msg := testutil.CallErr(t, cs, "env_init", map[string]any{"shell": shell, "command": "echo DENIED_SETUP_MARKER"}); !strings.Contains(msg, "denied") {
		t.Fatalf("deny-command did not inspect the original command: %s", msg)
	}
	// The denied pattern matches only text that the capture wrapper adds, not the original command.
	cs = connectWith(t, policy.Options{
		AllowCommands: []string{shell},
		DenyCommands:  []string{"__capture-env-after"},
	}, nil)
	if out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": command}); !out.Applied {
		t.Fatalf("deny-command matched the wrapped command instead of the original command: %+v", out)
	}

	root := t.TempDir()
	cs = connectWith(t, policy.Options{AllowPaths: []string{root}}, nil)
	allowed := sessionEnvTestArgs(shell, command)
	allowed["cwd"] = root
	if out, _ := callSessionEnvInit(t, cs, allowed); !out.Applied {
		t.Fatalf("cwd under --allow-path rejected: %+v", out)
	}
	denied := sessionEnvTestArgs(shell, command)
	denied["cwd"] = t.TempDir()
	if msg := testutil.CallErr(t, cs, "env_init", denied); !strings.HasPrefix(msg, "policy:") {
		t.Fatalf("cwd outside --allow-path was not rejected: %s", msg)
	}
}

func TestSessionEnvToolSelectionAndReadOnly(t *testing.T) {
	for _, tc := range []struct {
		name      string
		options   policy.Options
		wantInit  bool
		wantClear bool
	}{
		{name: "read-only", options: policy.Options{ReadOnly: true}},
		{name: "exec group disabled", options: policy.Options{Tools: "all,-exec"}},
		{name: "init excluded by name", options: policy.Options{Tools: "all,-env_init"}, wantClear: true},
		{name: "both excluded by name", options: policy.Options{Tools: "all,-env_init,-env_clear"}},
		{name: "exec group selected", options: policy.Options{Tools: "exec"}, wantInit: true, wantClear: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cs := connectWith(t, tc.options, nil)
			names := testutil.ToolSet(t, cs)
			if names["env_init"] != tc.wantInit || names["env_clear"] != tc.wantClear {
				t.Fatalf("env_init=%t env_clear=%t, want %t/%t", names["env_init"], names["env_clear"], tc.wantInit, tc.wantClear)
			}
		})
	}
}

func TestSessionEnvConfirmPolicy(t *testing.T) {
	var asked atomic.Int32
	cs := connectWith(t, policy.Options{Confirm: "env_init,env_clear"}, &mcp.ClientOptions{
		ElicitationHandler: func(_ context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			asked.Add(1)
			if !strings.Contains(req.Params.Message, "env_") {
				t.Errorf("confirmation message = %q", req.Params.Message)
			}
			return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"approve": true}}, nil
		},
	})
	init, _ := callSessionEnvInit(t, cs, map[string]any{
		"shell": sessionEnvShell(), "command": sessionEnvSetCommand(sessionEnvShell(), "BACKSCRATCHER_SERVER_44_CONFIRMED", "value"),
	})
	if !init.Applied {
		t.Fatalf("confirmed env_init = %+v", init)
	}
	testutil.Call[map[string]any](t, cs, "env_clear", nil)
	if asked.Load() != 2 {
		t.Fatalf("confirmation count = %d, want 2", asked.Load())
	}
}

func TestSessionEnvUnsetEnvAppliesToSetupAndChildren(t *testing.T) {
	variable := "BACKSCRATCHER_SERVER_44_UNSET_POLICY"
	t.Setenv(variable, "host-value")
	shell := sessionEnvShell()
	cs := connectWith(t, policy.Options{UnsetEnv: []string{variable}}, nil)
	command := sessionEnvSetIfUnsetCommand(shell, variable, "setup-value")
	out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": command})
	if !out.Applied || !contains(out.Added, variable) {
		t.Fatalf("setup did not see the filtered base environment: %+v", out)
	}
	child := testutil.Call[sessionEnvExecResult](t, cs, "exec_run", map[string]any{
		"shell": shell, "command": sessionEnvPrintCommand(shell, variable),
	})
	if strings.TrimSpace(child.Stdout) != "" {
		t.Fatalf("--unset-env passed a session variable to a child: %+v", child)
	}
}

func sessionEnvTestArgs(shell, command string) map[string]any {
	return map[string]any{"shell": shell, "command": command}
}

func sessionEnvSetIfUnsetCommand(shell, name, value string) string {
	if shell == "cmd" {
		return `if defined ` + name + ` (exit /b 9) else (set "` + name + `=` + value + `")`
	}
	if shell == "powershell" || shell == "pwsh" {
		return `if ($env:` + name + `) { exit 9 }; $env:` + name + `='` + value + `'`
	}
	return `test -z "${` + name + `+x}" || exit 9; export ` + name + `=` + value
}
