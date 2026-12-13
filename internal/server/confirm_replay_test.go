package server

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// confirmClient connects a client that answers confirmations with content and records the
// state and answers of every tools/call request that reaches the server.
func confirmClient(t *testing.T, po policy.Options, action string, content map[string]any, asked *atomic.Int32) (*mcp.ClientSession, func() []*mcp.CallToolParams) {
	t.Helper()
	cfg := config.Default()
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	cfg.Policy = po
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

	client := mcp.NewClient(&mcp.Implementation{Name: "test"}, &mcp.ClientOptions{
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			asked.Add(1)
			return &mcp.ElicitResult{Action: action, Content: content}, nil
		},
	})
	var mu sync.Mutex
	var calls []*mcp.CallToolParams
	s.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			if r, ok := req.(*mcp.CallToolRequest); ok {
				mu.Lock()
				calls = append(calls, &mcp.CallToolParams{Name: r.Params.Name, InputResponses: r.Params.InputResponses, RequestState: r.Params.RequestState})
				mu.Unlock()
			}
			return next(ctx, method, req)
		}
	})
	st, ct := mcp.NewInMemoryTransports()
	ss, err := s.Connect(context.Background(), st, nil)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := client.Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close(); ss.Wait() })
	return cs, func() []*mcp.CallToolParams {
		mu.Lock()
		defer mu.Unlock()
		return append([]*mcp.CallToolParams(nil), calls...)
	}
}

// The answer to a confirmation cannot be used a second time: a state that has been used is refused.
func TestConfirmStateCannotBeReplayed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	args := map[string]any{"path": path, "content": "x"}
	var asked atomic.Int32
	cs, calls := confirmClient(t, policy.Options{Confirm: "fs_write"}, "accept", map[string]any{"approve": true}, &asked)
	if res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "fs_write", Arguments: args}); err != nil || res.IsError {
		t.Fatalf("confirmed call: %v %+v", err, res)
	}
	var retry *mcp.CallToolParams
	for _, c := range calls() {
		if c.RequestState != "" && c.InputResponses != nil {
			retry = c
		}
	}
	if retry == nil {
		t.Fatalf("no retry with a request state was seen among %d calls", len(calls()))
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	// The replay does not carry out the call: the server asks the user again, which this client
	// answers anew (the second question), and only that answer lets the call run.
	if asked.Load() != 1 {
		t.Fatalf("asked %d times before the replay", asked.Load())
	}
	if _, err := cs.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "fs_write", Arguments: args, InputResponses: retry.InputResponses, RequestState: retry.RequestState,
	}); err != nil {
		t.Fatal(err)
	}
	if asked.Load() != 2 {
		t.Errorf("a used confirmation state skipped the question: asked %d times in all", asked.Load())
	}
	// With a client that declines, a replayed answer does not write either.
	var declined atomic.Int32
	cs2, _ := confirmClient(t, policy.Options{Confirm: "fs_write"}, "decline", nil, &declined)
	os.Remove(path)
	if _, err := cs2.CallTool(context.Background(), &mcp.CallToolParams{
		Name: "fs_write", Arguments: args, InputResponses: retry.InputResponses, RequestState: retry.RequestState,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err == nil {
		t.Error("an answer and state taken from another call wrote the file")
	}
	if declined.Load() == 0 {
		t.Error("the user was not asked")
	}
}

// An answer without approve is not an approval.
func TestConfirmRequiresApprove(t *testing.T) {
	for name, content := range map[string]map[string]any{
		"missing":   {},
		"nil":       nil,
		"wrongtype": {"approve": "yes"},
		"false":     {"approve": false},
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "f.txt")
			cs, _ := confirmClient(t, policy.Options{Confirm: "fs_write"}, "accept", content, new(atomic.Int32))
			res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "fs_write", Arguments: map[string]any{"path": path, "content": "x"}})
			if err == nil && res.IsError {
				if msg := res.Content[0].(*mcp.TextContent).Text; !strings.Contains(msg, "did not allow") {
					t.Errorf("message = %q", msg)
				}
			} else if err == nil {
				t.Error("fs_write ran")
			}
			if _, err := os.Stat(path); err == nil {
				t.Error("the file was written without approval")
			}
		})
	}
	// With approve true the call still runs.
	path := filepath.Join(t.TempDir(), "f.txt")
	cs, _ := confirmClient(t, policy.Options{Confirm: "fs_write"}, "accept", map[string]any{"approve": true}, new(atomic.Int32))
	if res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "fs_write", Arguments: map[string]any{"path": path, "content": "x"}}); err != nil || res.IsError {
		t.Fatalf("approved call: %v", err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Error("the approved call did not write the file")
	}
}
