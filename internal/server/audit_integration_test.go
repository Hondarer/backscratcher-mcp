package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestAuditCorrelationSummaryAndRedact(t *testing.T) {
	cfg := config.Default()
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	cfg.Policy = policy.Options{RedactPatterns: []string{`hunter2`}}
	al, err := audit.Open(cfg.LogFile)
	if err != nil {
		t.Fatal(err)
	}
	pol, err := NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	s, closeServer := New(cfg, Session{Policy: pol, Audit: al})
	t.Cleanup(closeServer)
	cs := testutil.Connect(t, s, nil)

	target := filepath.Join(t.TempDir(), "f.txt")
	testutil.Call[map[string]any](t, cs, "fs_write", map[string]any{"path": target, "content": "abc"})
	testutil.Call[map[string]any](t, cs, "exec_run", map[string]any{"command": "exit 3"})
	if _, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "exec_run", Arguments: map[string]any{"command": "echo hunter2 >&2; exit 0"}}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(target); err != nil {
		t.Fatal(err)
	}

	log := testutil.ReadAuditLog(t, cfg.LogFile)
	if strings.Contains(log, "hunter2") {
		t.Errorf("redacted pattern leaked into audit log: %s", log)
	}
	var sawInit, sawWrite, sawExit bool
	for _, r := range testutil.ParseAuditLog(t, log) {
		if r["session_id"] != al.SessionID() || r["pid"] == nil {
			t.Errorf("record %v lacks correlation", r)
		}
		switch {
		case r["msg"] == "session_init" && r["client_name"] == "test":
			sawInit = true
		case r["tool"] == "fs_write":
			res, _ := r["result"].(map[string]any)
			sawWrite = res["bytes_written"] == float64(3) && r["call_id"] != nil
		case r["tool"] == "exec_run":
			if res, _ := r["result"].(map[string]any); res["exit_code"] == float64(3) {
				sawExit = true
			}
		}
	}
	if !sawInit || !sawWrite || !sawExit {
		t.Errorf("init=%v write=%v exit=%v in %s", sawInit, sawWrite, sawExit, log)
	}
}
