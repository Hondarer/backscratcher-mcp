package tools

import (
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

func TestInstructionsSessionEnvironmentGuidance(t *testing.T) {
	for _, tc := range []struct {
		name     string
		options  policy.Options
		wantInit bool
	}{
		{name: "enabled", wantInit: true},
		{name: "excluded", options: policy.Options{Tools: "all,-env_init"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			pol, err := policy.New(tc.options, Catalog())
			if err != nil {
				t.Fatal(err)
			}
			cfg := config.Default()
			d := &Deps{Cfg: cfg, DefaultShell: proc.DefaultShell(cfg.WindowsShell), Policy: pol}
			Prepare(d)
			instructions := Instructions(d)
			if got := strings.Contains(instructions, "If a build or toolchain command is not found"); got != tc.wantInit {
				t.Fatalf("workflow guidance present=%t, want %t:\n%s", got, tc.wantInit, instructions)
			}
			if got := strings.Contains(instructions, "For a setup script whose environment must persist (for example vcvars64.bat or env.sh), use env_init."); got != tc.wantInit {
				t.Fatalf("exec_run guidance present=%t, want %t", got, tc.wantInit)
			}
			if tc.wantInit {
				for _, want := range []string{"sys_get_info session_env", "initializing", "failed", "propose env_init", "wait for agreement", "never guess its path"} {
					if !strings.Contains(instructions, want) {
						t.Errorf("instructions lack %q", want)
					}
				}
			}
		})
	}
}

func TestSessionEnvironmentHelpTopics(t *testing.T) {
	for _, topic := range []string{"commands", "windows", "policy", "overview"} {
		t.Run(topic, func(t *testing.T) {
			if text := helpText(topic); !strings.Contains(text, "env_init") {
				t.Fatalf("help topic does not mention env_init:\n%s", text)
			}
		})
	}
	if text := helpText("limits"); !strings.Contains(text, "session_env_init") || !strings.Contains(text, "variable names only") {
		t.Fatalf("limits topic does not describe the names-only session environment audit event:\n%s", text)
	}
	commands := helpText("commands")
	for _, want := range []string{"Ask the user", "describe the exact command", "wait for agreement", "Never guess its path", "sys_get_info", "do not propose it again", "--init-command", "session_env.state"} {
		if !strings.Contains(commands, want) {
			t.Errorf("commands topic lacks consent or current-state guidance %q", want)
		}
	}
	for _, topic := range []string{"commands", "windows", "overview"} {
		text := helpText(topic)
		for _, want := range []string{"sys_get_info", "wait for agreement", "Never guess"} {
			if !strings.Contains(text, want) {
				t.Errorf("%s topic lacks user-consent guidance %q", topic, want)
			}
		}
	}
}

func TestExecRunDescriptionPointsToEnvInit(t *testing.T) {
	registry := Prepare(&Deps{Cfg: config.Default(), DefaultShell: "sh", Policy: policy.Unrestricted()})
	for _, def := range registry.tools {
		if def.tool.Name == "exec_run" {
			if !strings.HasSuffix(def.tool.Description, "For a setup script whose environment must persist (for example vcvars64.bat or env.sh), use env_init.") {
				t.Fatalf("exec_run description suffix = %q", def.tool.Description)
			}
			return
		}
	}
	t.Fatal("exec_run is not registered")
}
