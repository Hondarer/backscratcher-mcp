package session

import (
	"context"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/bridge"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	target "github.com/hondarer/backscratcher-mcp/internal/server"
	"github.com/hondarer/backscratcher-mcp/internal/transfer"
)

// countingTarget is an in-process target backscratcher that counts the tools/list requests it
// receives. The returned server lets a test add a tool, which makes the target send
// notifications/tools/list_changed.
func countingTarget(t *testing.T, lists *atomic.Int64) (mcp.Transport, *mcp.Server) {
	t.Helper()
	cfg := config.Default()
	cfg.LogFile = ""
	al, _ := audit.Open("")
	p, err := target.NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	sess := target.Session{Policy: p, Audit: al, Transfer: transfer.NewTarget(transfer.TargetOptions{Policy: p, Audit: al})}
	s, closeServer := target.New(cfg, sess)
	s.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if method == "tools/list" {
				lists.Add(1)
			}
			return next(ctx, method, req)
		}
	})
	var opts channel.Options
	sess.Transfer.Register(&opts)
	st, ct := channel.NewPipeTransports()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { s.Run(ctx, channel.Target(st, opts)); close(done) }()
	t.Cleanup(func() {
		cancel()
		<-done
		closeServer()
	})
	return ct, s
}

func listTools(t *testing.T, name string) []string {
	t.Helper()
	cs := client(t, name, nil)
	var names []string
	for tool, err := range cs.Tools(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		names = append(names, tool.Name)
	}
	return names
}

func contains(l []string, s string) bool {
	for _, v := range l {
		if v == s {
			return true
		}
	}
	return false
}

// tools/list is answered from the kept result, dropped on list_changed and fetched again.
func TestToolsListCacheKept(t *testing.T) {
	shortDir(t)
	var lists atomic.Int64
	remote, srv := countingTarget(t, &lists)
	var log syncBuffer
	startServe(t, serveOptions{Name: "kept", Remote: remote, Log: &log, Verbose: true})
	base := lists.Load()
	for range 3 {
		if names := listTools(t, "kept"); !contains(names, "sys_get_info") {
			t.Fatalf("tools: %v", names)
		}
	}
	if got := lists.Load(); got != base {
		t.Errorf("the target received %d tools/list requests for kept results", got-base)
	}
	if !strings.Contains(log.String(), "answered from the cache") {
		t.Errorf("the log does not show the cache use:\n%s", log.String())
	}

	srv.AddTool(&mcp.Tool{Name: "late_tool", InputSchema: map[string]any{"type": "object"}},
		func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{}, nil
		})
	deadline := time.Now().Add(10 * time.Second)
	for !strings.Contains(log.String(), "cache dropped") {
		if time.Now().After(deadline) {
			t.Fatalf("tools/list_changed did not drop the list:\n%s", log.String())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if names := listTools(t, "kept"); !contains(names, "late_tool") {
		t.Errorf("the new tool is missing after list_changed: %v", names)
	}
	if got := lists.Load(); got != base+1 {
		t.Errorf("the target received %d tools/list requests after list_changed, want 1", got-base)
	}
	listTools(t, "kept")
	if got := lists.Load(); got != base+1 {
		t.Errorf("the list was fetched again without a drop (%d requests)", got-base)
	}
	if !strings.Contains(log.String(), "fetched from the target") {
		t.Errorf("the log does not show the fetch:\n%s", log.String())
	}
	srv.RemoveTools("late_tool")
	deadline = time.Now().Add(10 * time.Second)
	for lists.Load() == base+1 && time.Now().Before(deadline) {
		if !contains(listTools(t, "kept"), "late_tool") {
			break
		}
		time.Sleep(20 * time.Millisecond)
	}
	if contains(listTools(t, "kept"), "late_tool") {
		t.Error("a removed tool is still listed")
	}
}

// Without --verbose the session log does not mention the kept list.
func TestToolsListCacheQuietByDefault(t *testing.T) {
	shortDir(t)
	var lists atomic.Int64
	remote, _ := countingTarget(t, &lists)
	var log syncBuffer
	startServe(t, serveOptions{Name: "quiet", Remote: remote, Log: &log})
	listTools(t, "quiet")
	if strings.Contains(log.String(), "tools/list") {
		t.Errorf("unexpected log:\n%s", log.String())
	}
}

// The kept list is dropped when the connection is re-established.
func TestToolsListCacheDroppedOnReconnect(t *testing.T) {
	shortDir(t)
	var first, second atomic.Int64
	t1, _ := countingTarget(t, &first)
	t2, _ := countingTarget(t, &second)
	a := &cuttable{Transport: t1}
	b := &cuttable{Transport: t2}
	var log syncBuffer
	startServe(t, serveOptions{Name: "rl", Remote: a, Log: &log, Verbose: true,
		Bridge: bridge.Options{Reconnect: true, ReconnectTimeout: time.Minute, Redial: func() mcp.Transport { return b }}})
	listTools(t, "rl")
	if second.Load() != 0 {
		t.Fatalf("the second target was listed before the reconnect")
	}
	a.cut()
	deadline := time.Now().Add(15 * time.Second)
	for !strings.Contains(log.String(), "cache dropped (reconnected)") {
		if time.Now().After(deadline) {
			t.Fatalf("no reconnect:\n%s", log.String())
		}
		time.Sleep(20 * time.Millisecond)
	}
	if names := listTools(t, "rl"); !contains(names, "sys_get_info") {
		t.Errorf("tools after reconnect: %v", names)
	}
	if second.Load() == 0 {
		t.Error("the tool list was not fetched again from the new connection")
	}
}
