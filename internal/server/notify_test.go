package server

import (
	"context"
	"encoding/json"
	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// logCollector gathers the log messages a client receives.
type logCollector struct {
	mu   sync.Mutex
	msgs []*mcp.LoggingMessageParams
}

func (c *logCollector) handler(_ context.Context, req *mcp.LoggingMessageRequest) {
	c.mu.Lock()
	c.msgs = append(c.msgs, req.Params)
	c.mu.Unlock()
}

func (c *logCollector) all() []*mcp.LoggingMessageParams {
	c.mu.Lock()
	defer c.mu.Unlock()
	return append([]*mcp.LoggingMessageParams(nil), c.msgs...)
}

// wait returns the messages once n have arrived.
func (c *logCollector) wait(t *testing.T, n int) []*mcp.LoggingMessageParams {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for len(c.all()) < n {
		if time.Now().After(deadline) {
			t.Fatalf("got %d log messages, want %d: %v", len(c.all()), n, c.all())
		}
		time.Sleep(5 * time.Millisecond)
	}
	return c.all()
}

func connectLogging(t *testing.T, po policy.Options, tweak func(*config.Config)) (*mcp.ClientSession, *logCollector) {
	t.Helper()
	c := &logCollector{}
	cfg := config.Default()
	cfg.LogFile = ""
	cfg.Policy = po
	if tweak != nil {
		tweak(&cfg)
	}
	cs, _ := connectConfig(t, cfg, &mcp.ClientOptions{LoggingMessageHandler: c.handler})
	return cs, c
}

func setLevel(t *testing.T, cs *mcp.ClientSession, level mcp.LoggingLevel) {
	t.Helper()
	if err := cs.SetLoggingLevel(context.Background(), &mcp.SetLoggingLevelParams{Level: level}); err != nil {
		t.Fatal(err)
	}
}

func dataOf(t *testing.T, m *mcp.LoggingMessageParams) map[string]any {
	t.Helper()
	d, ok := m.Data.(map[string]any)
	if !ok || m.Logger != "backscratcher" {
		t.Fatalf("message = %+v", m)
	}
	return d
}

func denied(t *testing.T, cs *mcp.ClientSession, path string) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "fs_read", Arguments: map[string]any{"path": path}})
	if err == nil && !res.IsError {
		t.Fatal("the read was not denied")
	}
}

func TestNotifyPolicyDenial(t *testing.T) {
	allowed, other := t.TempDir(), t.TempDir()
	cs, c := connectLogging(t, policy.Options{AllowPaths: []string{allowed}}, nil)
	target := filepath.Join(other, "x")
	// Nothing is sent before the client sets a level.
	denied(t, cs, target)
	time.Sleep(50 * time.Millisecond)
	if got := c.all(); len(got) != 0 {
		t.Fatalf("messages before setLevel: %v", got)
	}
	setLevel(t, cs, "info")
	denied(t, cs, target)
	denied(t, cs, target) // the same kind within 10 s is not sent again
	msgs := c.wait(t, 1)
	time.Sleep(100 * time.Millisecond)
	msgs = c.all()
	if len(msgs) != 1 {
		t.Fatalf("%d messages, want 1 (one per kind per 10 s): %v", len(msgs), msgs)
	}
	d := dataOf(t, msgs[0])
	if msgs[0].Level != "warning" || d["event"] != "policy_denied" || d["tool"] != "fs_read" || !strings.Contains(d["message"].(string), "policy") {
		t.Errorf("message = %+v", msgs[0])
	}
}

// The level filter of the session applies: a warning level skips the info events.
func TestNotifyLevelFilter(t *testing.T) {
	cs, c := connectLogging(t, policy.Options{RedactPatterns: []string{`SECRET-[0-9]+`}}, nil)
	setLevel(t, cs, "warning")
	p := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(p, []byte("SECRET-1"), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p})
	time.Sleep(100 * time.Millisecond)
	if got := c.all(); len(got) != 0 {
		t.Errorf("info events at the warning level: %v", got)
	}
}

func TestNotifyRedactionAndOutputLimit(t *testing.T) {
	cs, c := connectLogging(t, policy.Options{RedactPatterns: []string{`SECRET-[0-9]+`}}, func(cfg *config.Config) { cfg.MaxOutputBytes = 1024 })
	setLevel(t, cs, "info")
	p := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(p, []byte("SECRET-12345 "+strings.Repeat("x", 5000)), 0o644); err != nil {
		t.Fatal(err)
	}
	testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p, "max_bytes": 100000})
	msgs := c.wait(t, 2)
	events := map[string]*mcp.LoggingMessageParams{}
	for _, m := range msgs {
		events[dataOf(t, m)["event"].(string)] = m
	}
	for _, kind := range []string{"redaction", "output_limit"} {
		m := events[kind]
		if m == nil || m.Level != "info" || dataOf(t, m)["tool"] != "fs_read" {
			t.Errorf("%s: %+v", kind, m)
		}
	}
	for _, m := range msgs {
		if strings.Contains(strings.ToLower(toJSON(t, m)), "secret-12345") {
			t.Errorf("a secret is in the message: %v", m)
		}
	}
}

func TestNotifyResourceDenial(t *testing.T) {
	allowed, other := t.TempDir(), t.TempDir()
	cs, c := connectLogging(t, policy.Options{AllowPaths: []string{allowed}}, nil)
	setLevel(t, cs, "info")
	if _, err := readFileResource(cs, filepath.Join(other, "x")); err == nil {
		t.Fatal("the read was not denied")
	}
	m := c.wait(t, 1)[0]
	if d := dataOf(t, m); m.Level != "warning" || d["event"] != "policy_denied" || d["tool"] != "resources/read" {
		t.Errorf("message = %+v", m)
	}
}

// A job that ends abnormally is reported to every session, outside any request.
func TestNotifyJobAbnormalEnd(t *testing.T) {
	cs, c := connectLogging(t, policy.Options{}, nil)
	setLevel(t, cs, "info")
	cmd := "exit 3"
	started := testutil.Call[struct {
		ID string `json:"id"`
	}](t, cs, "job_start", map[string]any{"command": cmd})
	m := c.wait(t, 1)[0]
	d := dataOf(t, m)
	if m.Level != "warning" || d["event"] != "job_abnormal_end" || !strings.Contains(d["message"].(string), started.ID) || !strings.Contains(d["message"].(string), "code 3") {
		t.Errorf("message = %+v", m)
	}
}

func TestNotifyJobNormalEndIsSilent(t *testing.T) {
	cs, c := connectLogging(t, policy.Options{}, nil)
	setLevel(t, cs, "debug")
	started := testutil.Call[struct {
		ID string `json:"id"`
	}](t, cs, "job_start", map[string]any{"command": "exit 0"})
	testutil.Call[map[string]any](t, cs, "job_read", map[string]any{"id": started.ID, "wait_sec": 5})
	time.Sleep(200 * time.Millisecond)
	if got := c.all(); len(got) != 0 {
		t.Errorf("messages: %v", got)
	}
}

func toJSON(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

// connectConfig connects a server built from cfg and returns the client and the audit log path.
func connectConfig(t *testing.T, cfg config.Config, copts *mcp.ClientOptions) (*mcp.ClientSession, string) {
	t.Helper()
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
	return testutil.Connect(t, s, copts), cfg.LogFile
}
