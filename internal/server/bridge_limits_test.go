package server

import (
	"context"
	"crypto/rand"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	"github.com/hondarer/backscratcher-mcp/internal/transfer"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// connectAs serves a server over the given policy and output limit to a client with the given name.
func connectAs(t *testing.T, clientName string, po policy.Options, maxOutput int) *mcp.ClientSession {
	t.Helper()
	cfg := config.Default()
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	cfg.Policy = po
	if maxOutput > 0 {
		cfg.MaxOutputBytes = maxOutput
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
	t.Cleanup(func() { closeServer(); al.Close() })
	st, ct := mcp.NewInMemoryTransports()
	ss, err := s.Connect(t.Context(), st, nil)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: clientName}, nil).Connect(t.Context(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close(); ss.Wait() })
	return cs
}

// The name of a client gives it no exceptions: a client that calls itself the bridge is screened by
// --redact and bounded by the output limit like any other, since file transfers do not use these tools.
func TestBridgeClientNameHasNoExceptions(t *testing.T) {
	const limit = 8 << 10
	dir := t.TempDir()
	secret := filepath.Join(dir, "secret.txt")
	os.WriteFile(secret, []byte("user=a\ntoken SECRET-12345\n"), 0o644)
	big := filepath.Join(dir, "big.bin")
	data := make([]byte, 1<<20)
	rand.Read(data)
	os.WriteFile(big, data, 0o644)

	for _, name := range []string{wire.BridgeClientName, "test"} {
		t.Run(name, func(t *testing.T) {
			cs := connectAs(t, name, policy.Options{Redact: true, RedactPatterns: []string{`SECRET-[0-9]+`}}, limit)
			msg := testutil.CallErr(t, cs, "fs_read", map[string]any{"path": secret, "content_encoding": "base64"})
			if !strings.Contains(msg, "redaction pattern") {
				t.Errorf("base64 read of a secret as %q: %q", name, msg)
			}
			got := testutil.Call[struct {
				Content   string `json:"content"`
				Truncated bool   `json:"truncated"`
				EOF       bool   `json:"eof"`
			}](t, cs, "fs_read", map[string]any{"path": big, "content_encoding": "base64"})
			if got.EOF || len(got.Content) == 0 || len(got.Content) > limit {
				t.Errorf("base64 read of a large file as %q: eof %v, %d characters (limit %d)", name, got.EOF, len(got.Content), limit)
			}
			// A max_bytes above the output limit is an error for every client.
			msg = testutil.CallErr(t, cs, "fs_read", map[string]any{"path": big, "content_encoding": "base64", "max_bytes": 1 << 20})
			if !strings.Contains(msg, "max_bytes must be at most") {
				t.Errorf("max_bytes above the limit as %q: %q", name, msg)
			}
		})
	}
}

// fs_manifest is bounded by the output limit for every client, and continues with offset.
func TestManifestLimitAppliesToEveryClient(t *testing.T) {
	const limit = 8 << 10
	dir := manyFiles(t, 120)
	for _, name := range []string{wire.BridgeClientName, "test"} {
		cs := connectAs(t, name, policy.Options{}, limit)
		out := testutil.Call[wire.FsManifestOutput](t, cs, "fs_manifest", map[string]any{"path": dir})
		if msg := testutil.CallErr(t, cs, "fs_manifest", map[string]any{"path": dir, "max_files": 1 << 30}); !strings.Contains(msg, "max_files must be at most 20000") {
			t.Errorf("max_files above the cap as %q: %q", name, msg)
		}
		if !out.Truncated || out.NextOffset == 0 || len(out.Files) >= 120 {
			t.Errorf("manifest as %q: truncated %v, next_offset %d, %d files", name, out.Truncated, out.NextOffset, len(out.Files))
		}
	}
}

// recordingTransport notes the methods of the messages that cross a connection.
type recordingTransport struct {
	mcp.Transport
	mu      sync.Mutex
	methods []string
}

func (r *recordingTransport) Connect(ctx context.Context) (mcp.Connection, error) {
	c, err := r.Transport.Connect(ctx)
	if err != nil {
		return nil, err
	}
	return &recordingConn{Connection: c, r: r}, nil
}

type recordingConn struct {
	mcp.Connection
	r *recordingTransport
}

func (c *recordingConn) note(m jsonrpc.Message) {
	if req, ok := m.(*jsonrpc.Request); ok {
		c.r.mu.Lock()
		c.r.methods = append(c.r.methods, req.Method)
		c.r.mu.Unlock()
	}
}

func (c *recordingConn) Read(ctx context.Context) (jsonrpc.Message, error) {
	m, err := c.Connection.Read(ctx)
	if err == nil {
		c.note(m)
	}
	return m, err
}

func (c *recordingConn) Write(ctx context.Context, m jsonrpc.Message) error {
	c.note(m)
	return c.Connection.Write(ctx, m)
}

// A client that connects without the bridge (a direct SSH connection) speaks plain MCP with the
// target that permits file transfers: no channel message is sent or needed, and the tools work.
func TestDirectConnectionNeedsNoChannelFrames(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cfg := config.Default()
	cfg.LogFile = ""
	al, _ := audit.Open("")
	pol, err := NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	sess := Session{Policy: pol, Audit: al, Transfer: transfer.NewTarget(transfer.TargetOptions{Policy: pol, Audit: al})}
	var opts channel.Options
	sess.Transfer.Register(&opts)
	if len(opts.Features) == 0 {
		t.Fatal("the target does not permit file transfers")
	}
	s, closeServer := New(cfg, sess)
	defer closeServer()
	st, ct := channel.NewPipeTransports()
	go s.Run(ctx, channel.Target(st, opts))
	rec := &recordingTransport{Transport: ct}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "agent"}, nil).Connect(ctx, rec, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	f := filepath.Join(t.TempDir(), "f.txt")
	os.WriteFile(f, []byte("direct\n"), 0o644)
	got := testutil.Call[struct {
		Content string `json:"content"`
	}](t, cs, "fs_read", map[string]any{"path": f})
	if got.Content != "direct\n" {
		t.Errorf("content = %q", got.Content)
	}
	rec.mu.Lock()
	defer rec.mu.Unlock()
	for _, m := range rec.methods {
		if strings.HasPrefix(m, "backscratcher/") {
			t.Errorf("a channel message crossed a direct connection: %s", m)
		}
	}
	if len(rec.methods) == 0 {
		t.Error("nothing was recorded")
	}
}
