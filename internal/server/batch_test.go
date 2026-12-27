package server

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type batchOut struct {
	Results []struct {
		Tool   string `json:"tool"`
		Result any    `json:"result"`
		Error  string `json:"error"`
		Code   string `json:"code"`
		Retry  string `json:"retry"`
	} `json:"results"`
}

func writeBatchFile(t *testing.T, dir, name, content string) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestBatchCallOrderAndRefusals(t *testing.T) {
	dir := t.TempDir()
	a := writeBatchFile(t, dir, "a.txt", "alpha")
	b := writeBatchFile(t, dir, "b.txt", "bravo")
	cs := connect(t)
	out := testutil.Call[batchOut](t, cs, "batch_call", map[string]any{"calls": []any{
		map[string]any{"tool": "fs_read", "args": map[string]any{"path": b}},
		map[string]any{"tool": "no_such_tool"},
		map[string]any{"tool": "fs_write", "args": map[string]any{"path": filepath.Join(dir, "w.txt"), "content": "x"}},
		map[string]any{"tool": "batch_call", "args": map[string]any{"preset": "triage"}},
		map[string]any{"tool": "fs_read", "args": map[string]any{"path": a}},
		map[string]any{"tool": "fs_read", "args": map[string]any{"path": a, "bogus_argument": 1}},
		map[string]any{"tool": "fs_read", "args": map[string]any{}},
	}})
	if len(out.Results) != 7 {
		t.Fatalf("results: %+v", out.Results)
	}
	r := out.Results
	for i, want := range map[int]string{1: "UNKNOWN", 2: "POLICY_DENIED", 3: "INVALID_ARGUMENT", 5: "INVALID_ARGUMENT", 6: "INVALID_ARGUMENT"} {
		if r[i].Code != want || r[i].Retry != "no" {
			t.Errorf("result %d: %+v", i, r[i])
		}
	}
	if r[0].Tool != "fs_read" || resMap(r[0].Result)["content"] != "bravo" || resMap(r[4].Result)["content"] != "alpha" {
		t.Errorf("order: %+v", r)
	}
	for i, want := range map[int]string{1: "unknown tool", 2: "not read-only", 3: "cannot call itself"} {
		if !strings.Contains(r[i].Error, want) || r[i].Result != nil {
			t.Errorf("result %d: %+v (want %q)", i, r[i], want)
		}
	}
	if r[5].Error == "" || r[6].Error == "" {
		t.Errorf("argument validation did not apply: %+v %+v", r[5], r[6])
	}
	if _, err := os.Stat(filepath.Join(dir, "w.txt")); err == nil {
		t.Error("fs_write ran in a batch")
	}
}

func TestBatchCallArgs(t *testing.T) {
	cs := connect(t)
	for name, args := range map[string]map[string]any{
		"empty":            {},
		"preset and calls": {"preset": "triage", "calls": []any{map[string]any{"tool": "disk_list"}}},
		"unknown preset":   {"preset": "everything"},
		"more than 20 call": {"calls": func() []any {
			l := make([]any, 21)
			for i := range l {
				l[i] = map[string]any{"tool": "help_get"}
			}
			return l
		}()},
	} {
		if msg := testutil.CallErr(t, cs, "batch_call", args); msg == "" {
			t.Errorf("%s: empty error", name)
		}
	}
}

func TestBatchCallPolicyRedactAndAudit(t *testing.T) {
	allowed, denied := t.TempDir(), t.TempDir()
	in := writeBatchFile(t, allowed, "in.txt", "token SECRET-4242 here")
	out := writeBatchFile(t, denied, "out.txt", "nope")

	cfg := config.Default()
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	cfg.Policy = policy.Options{AllowPaths: []string{allowed}, RedactPatterns: []string{`SECRET-[0-9]+`}, Tools: "all,-net"}
	al, err := audit.Open(cfg.LogFile)
	if err != nil {
		t.Fatal(err)
	}
	pol, err := NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	s, closeServer := New(cfg, Session{Policy: pol, Audit: al})
	t.Cleanup(func() { closeServer(); al.Close() })
	cs := testutil.Connect(t, s, nil)

	res := testutil.Call[batchOut](t, cs, "batch_call", map[string]any{"calls": []any{
		map[string]any{"tool": "fs_read", "args": map[string]any{"path": in}},
		map[string]any{"tool": "fs_read", "args": map[string]any{"path": out}},
		map[string]any{"tool": "net_list_listeners"},
	}})
	r := res.Results
	if c, _ := resMap(r[0].Result)["content"].(string); strings.Contains(c, "SECRET-4242") || !strings.Contains(c, "[REDACTED]") {
		t.Errorf("redaction: %+v", r[0])
	}
	if r[1].Code != "POLICY_DENIED" || r[2].Code != "TOOL_DISABLED" {
		t.Errorf("classification: %+v", r)
	}
	if !strings.Contains(r[1].Error, "policy") && !strings.Contains(r[1].Error, "not allowed") {
		t.Errorf("path policy: %+v", r[1])
	}
	if !strings.Contains(r[2].Error, "not available") {
		t.Errorf("disabled group: %+v", r[2])
	}

	log := testutil.ReadAuditLog(t, cfg.LogFile)
	if strings.Contains(log, "SECRET-4242") {
		t.Error("secret in the audit log")
	}
	reads, batches := 0, 0
	for _, rec := range testutil.ParseAuditLog(t, log) {
		switch rec["tool"] {
		case "fs_read":
			reads++
		case "batch_call":
			batches++
		}
	}
	if reads != 2 || batches != 1 {
		t.Errorf("audit records: fs_read=%d batch_call=%d\n%s", reads, batches, log)
	}
}

func TestBatchCallConfirmRefused(t *testing.T) {
	f := writeBatchFile(t, t.TempDir(), "c.txt", "x")
	// Only fs_read needs confirmation: the batch has no way to ask, so that call is refused.
	cs := connectWith(t, policy.Options{Confirm: "fs_read"}, nil)
	out := testutil.Call[batchOut](t, cs, "batch_call", map[string]any{"calls": []any{
		map[string]any{"tool": "fs_read", "args": map[string]any{"path": f}},
		map[string]any{"tool": "help_get"},
	}})
	if len(out.Results) != 2 || !strings.Contains(out.Results[0].Error, "confirmation") || out.Results[1].Error != "" {
		t.Errorf("%+v", out)
	}
}

func TestBatchCallOutputBudget(t *testing.T) {
	big := writeBatchFile(t, t.TempDir(), "big.txt", strings.Repeat("0123456789abcdef\n", 12000)) // 204000 bytes
	cs := connect(t)
	out := testutil.Call[batchOut](t, cs, "batch_call", map[string]any{"calls": []any{
		map[string]any{"tool": "fs_read", "args": map[string]any{"path": big}},
		map[string]any{"tool": "fs_read", "args": map[string]any{"path": big}},
		map[string]any{"tool": "fs_read", "args": map[string]any{"path": big}},
		map[string]any{"tool": "fs_read", "args": map[string]any{"path": big}},
	}})
	limit := config.Default().MaxOutputBytes / 4
	for i, r := range out.Results {
		c, _ := resMap(r.Result)["content"].(string)
		if r.Error != "" || resMap(r.Result)["eof"] != false || len(c) > limit || len(c) < limit/2 {
			t.Errorf("call %d: error=%q eof=%v content=%d bytes (share %d)", i, r.Error, resMap(r.Result)["eof"], len(c), limit)
		}
	}
	// Alone, the same read gets the whole limit.
	alone := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": big})
	if c, _ := alone["content"].(string); len(c) <= limit*2 {
		t.Errorf("a single read returned %d bytes", len(c))
	}
}

func TestBatchCallCancel(t *testing.T) {
	cs := connect(t)
	ctx, cancel := ctxTimeout(t, 400*time.Millisecond)
	defer cancel()
	start := time.Now()
	_, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "batch_call", Arguments: map[string]any{"calls": []any{
		map[string]any{"tool": "proc_list", "args": map[string]any{"sample_ms": 5000}},
	}}})
	if err == nil {
		t.Error("a cancelled batch returned a result")
	}
	if d := time.Since(start); d > 4*time.Second {
		t.Errorf("returned after %v", d)
	}
}

func TestBatchCallTriage(t *testing.T) {
	cs := connectWith(t, policy.Options{ReadOnly: true}, nil)
	if !testutil.ToolSet(t, cs)["batch_call"] {
		t.Fatal("batch_call is not exposed in read-only mode")
	}
	out := testutil.Call[batchOut](t, cs, "batch_call", map[string]any{"preset": "triage"})
	want := []string{"sys_get_info", "disk_list", "proc_list", "net_list_listeners", "log_query"}
	if len(out.Results) != len(want) {
		t.Fatalf("results: %+v", out.Results)
	}
	for i, r := range out.Results {
		if r.Tool != want[i] {
			t.Errorf("result %d is %s, want %s", i, r.Tool, want[i])
		}
		if r.Result == nil && r.Error == "" {
			t.Errorf("result %d has neither result nor error", i)
		}
	}
	if out.Results[0].Result == nil {
		t.Errorf("sys_get_info should work on %s: %+v", runtime.GOOS, out.Results[0])
	}
	// disk_list supports Linux and Windows only; elsewhere its call gives an error and the
	// other calls of the preset still return.
	switch runtime.GOOS {
	case "linux", "windows":
		if out.Results[1].Result == nil {
			t.Errorf("disk_list should work on %s: %+v", runtime.GOOS, out.Results[1])
		}
	default:
		if out.Results[1].Error == "" {
			t.Errorf("disk_list should fail on %s: %+v", runtime.GOOS, out.Results[1])
		}
	}
	// The severity names of log_query differ between Windows and Linux. A Linux target may have no
	// journalctl, so only Windows, which always has the event log, must return entries here.
	if runtime.GOOS == "windows" && out.Results[4].Result == nil {
		t.Errorf("log_query should work on windows: %+v", out.Results[4])
	}
}

func ctxTimeout(t *testing.T, d time.Duration) (ctx context.Context, cancel context.CancelFunc) {
	t.Helper()
	return context.WithTimeout(t.Context(), d)
}

// resMap returns a structured result as a map (nil for a text result).
func resMap(v any) map[string]any {
	m, _ := v.(map[string]any)
	return m
}

func TestFailureCodes(t *testing.T) {
	cs := connect(t)
	dir := t.TempDir()
	path := writeBatchFile(t, dir, "a", "日本語")
	other := writeBatchFile(t, dir, "bad.json", "{")
	for _, tc := range []struct {
		tool, code string
		args       map[string]any
	}{
		{"fs_read", "OUTPUT_LIMIT", map[string]any{"path": path, "max_bytes": 1}},
		{"fs_write", "FILE_CHANGED", map[string]any{"path": path, "content": "x", "expect_sha256": strings.Repeat("0", 64)}},
		{"job_read", "TARGET_NOT_FOUND", map[string]any{"id": "job-1"}},
		{"search_find", "INVALID_ARGUMENT", map[string]any{"offset": -1}},
		// Refusals that leave the target as it was: the same request cannot succeed.
		{"fs_edit", "INVALID_ARGUMENT", map[string]any{"path": path, "old_string": "zzz", "new_string": "y"}},
		{"fs_edit", "INVALID_ARGUMENT", map[string]any{"path": dir, "old_string": "a", "new_string": "b"}},
		{"fs_write", "INVALID_ARGUMENT", map[string]any{"path": path, "content": "x", "mode": "create"}},
		{"fs_mkdir", "INVALID_ARGUMENT", map[string]any{"path": path}},
		{"fs_copy", "INVALID_ARGUMENT", map[string]any{"source": dir, "destination": dir + "-copy"}},
		{"fs_copy", "INVALID_ARGUMENT", map[string]any{"source": path, "destination": other}},
		{"fs_move", "INVALID_ARGUMENT", map[string]any{"source": path, "destination": other}},
		{"fs_remove", "INVALID_ARGUMENT", map[string]any{"path": dir}},
		{"fs_read", "INVALID_ARGUMENT", map[string]any{"path": dir}},
		{"fs_read", "INVALID_ARGUMENT", map[string]any{"path": path, "charset": "no-such-charset"}},
		{"data_query", "INVALID_ARGUMENT", map[string]any{"path": other, "query": "."}},
		{"archive_list", "INVALID_ARGUMENT", map[string]any{"path": path}},
	} {
		r, e := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: tc.tool, Arguments: tc.args})
		if e != nil || !r.IsError {
			t.Errorf("%s %v: %+v %v", tc.tool, tc.args, r, e)
			continue
		}
		if info := r.Meta["backscratcher/error"].(map[string]any); info["code"] != tc.code || info["retry"] != "no" {
			t.Errorf("%s %v: %v, want %s: %s", tc.tool, tc.args, info, tc.code, testutil.Text(r))
		}
	}
}
