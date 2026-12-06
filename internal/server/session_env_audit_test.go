package server

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestSessionEnvAuditEvents(t *testing.T) {
	cfg := config.Default()
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	al, err := audit.Open(cfg.LogFile)
	if err != nil {
		t.Fatal(err)
	}
	pol, err := NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	srv, stop := New(cfg, Session{Policy: pol, Audit: al})
	t.Cleanup(func() {
		stop()
		_ = al.Close()
	})
	cs := testutil.Connect(t, srv, nil)

	shell := sessionEnvShell()
	variable := "BACKSCRATCHER_SERVER_44_AUDIT"
	secret := "session-env-audit-secret-44"
	command := sessionEnvSetCommand(shell, variable, secret)
	if out, _ := callSessionEnvInit(t, cs, map[string]any{"shell": shell, "command": command}); !out.Applied {
		t.Fatalf("env_init = %+v", out)
	}
	clear := testutil.Call[struct {
		Cleared   bool `json:"cleared"`
		Variables int  `json:"variables"`
	}](t, cs, "env_clear", nil)
	if !clear.Cleared || clear.Variables != 1 {
		t.Fatalf("env_clear = %+v", clear)
	}
	failed, _ := callSessionEnvInit(t, cs, map[string]any{
		"shell": shell, "command": sessionEnvFailCommand(shell),
	})
	if failed.Applied || failed.Reason != "exit_code" {
		t.Fatalf("failed env_init = %+v", failed)
	}

	path := testutil.AuditFile(t, cfg.LogFile)
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var records []map[string]any
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		var record map[string]any
		if err := json.Unmarshal(scanner.Bytes(), &record); err != nil {
			t.Fatal(err)
		}
		records = append(records, record)
	}
	if err := scanner.Err(); err != nil {
		t.Fatal(err)
	}

	var applied, failedEvent, cleared, initToolCall, clearToolCall bool
	for _, record := range records {
		switch record["msg"] {
		case "session_env_init":
			switch record["result"] {
			case "applied":
				applied = true
				if record["shell"] != shell || !auditNamePresent(record["added"], variable) {
					t.Errorf("applied event lacks shell or changed names: %#v", record)
				}
			case "failed":
				failedEvent = true
				if record["reason"] != "exit_code" {
					t.Errorf("failed event reason = %#v", record["reason"])
				}
			}
		case "session_env_clear":
			cleared = record["cleared"] == true && record["variables"] == float64(1)
		case "tool_call":
			tool, _ := record["tool"].(string)
			args, _ := record["args"].(map[string]any)
			if tool == "env_init" && args["command"] == command {
				initToolCall = true
			}
			if tool == "env_clear" {
				clearToolCall = true
			}
		}
	}
	if !applied || !failedEvent || !cleared || !initToolCall || !clearToolCall {
		t.Fatalf("missing audit records: applied=%t failed=%t clear=%t init_tool_call=%t clear_tool_call=%t records=%#v", applied, failedEvent, cleared, initToolCall, clearToolCall, records)
	}
	for _, record := range records {
		if record["msg"] == "session_env_init" && strings.Contains(mustMarshal(t, record), secret) {
			t.Errorf("session_env_init event includes an environment value: %#v", record)
		}
	}
}

func auditNamePresent(value any, name string) bool {
	values, ok := value.([]any)
	if !ok {
		return false
	}
	for _, candidate := range values {
		if candidate == name {
			return true
		}
	}
	return false
}

func mustMarshal(t *testing.T, value any) string {
	t.Helper()
	b, err := json.Marshal(value)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
