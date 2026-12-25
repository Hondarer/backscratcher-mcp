package bridge

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
)

// serveTarget runs srv as the target of a bridge and returns the transport to it.
func serveTarget(t *testing.T, srv *mcp.Server, opts channel.Options) mcp.Transport {
	t.Helper()
	st, ct := channel.NewPipeTransports()
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { srv.Run(ctx, channel.Target(st, opts)); close(done) }()
	t.Cleanup(func() { cancel(); <-done })
	return ct
}

// connectAgent connects one more agent to the relay.
func connectAgent(t *testing.T, r *Relay, copts *mcp.ClientOptions) *mcp.ClientSession {
	t.Helper()
	ls, lc := mcp.NewInMemoryTransports()
	if _, err := r.Connect(context.Background(), ls); err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "agent"}, copts).Connect(context.Background(), lc, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close() })
	return cs
}

// Every agent is told once, when it first sets a log level, that the target runs without its adapter.
func TestDNSNoticePerSession(t *testing.T) {
	for _, notice := range []string{"remote-dns runs without the preload adapter: test", ""} {
		var opts channel.Options
		opts.Enable(channel.RemoteDNS)
		opts.SetNotice(notice)
		remote := serveTarget(t, mcp.NewServer(&mcp.Implementation{Name: "backscratcher"}, nil), opts)
		r, err := Open(context.Background(), Options{NoTransfer: true, RemoteDNS: true}, remote, Local{})
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(r.Close)
		for range 2 {
			a := &agentLog{}
			cs := connectAgent(t, r, &mcp.ClientOptions{LoggingMessageHandler: a.handler})
			if got := a.events(); len(got) != 0 {
				t.Fatalf("events before a level is set: %v", got)
			}
			for _, level := range []mcp.LoggingLevel{"warning", "info"} {
				if err := cs.SetLoggingLevel(context.Background(), &mcp.SetLoggingLevelParams{Level: level}); err != nil {
					t.Fatal(err)
				}
			}
			var want []string
			if notice != "" {
				want = []string{"warning remote_dns"}
				waitUntil(t, "the notice", func() bool { return len(a.events()) > 0 })
			}
			time.Sleep(50 * time.Millisecond)
			if got := a.events(); !slices.Equal(got, want) {
				t.Errorf("notice %q: events = %v, want %v", notice, got, want)
			}
		}
	}
}

// A tools/list_changed that arrives while the bridge fetches the first list is not lost.
func TestToolsChangedWhileOpening(t *testing.T) {
	srv := mcp.NewServer(&mcp.Implementation{Name: "backscratcher"}, nil)
	add := func(name string) {
		srv.AddTool(&mcp.Tool{Name: name, InputSchema: map[string]any{"type": "object"}},
			func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return &mcp.CallToolResult{}, nil
			})
	}
	add("first")
	changed := false
	srv.AddReceivingMiddleware(func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			res, err := next(ctx, method, req)
			if method == "tools/list" && !changed {
				changed = true
				add("late")
				time.Sleep(300 * time.Millisecond) // the notification goes out before this result
			}
			return res, err
		}
	})
	dropped := make(chan struct{}, 10)
	r, err := Open(context.Background(), Options{NoTransfer: true}, serveTarget(t, srv, channel.Options{}),
		Local{Verbose: func(string) { dropped <- struct{}{} }})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(r.Close)
	select {
	case <-dropped:
	case <-time.After(10 * time.Second):
		t.Fatal("the target sent no tools/list_changed")
	}
	res, err := connectAgent(t, r, nil).ListTools(context.Background(), nil)
	if err != nil || !slices.ContainsFunc(res.Tools, func(tool *mcp.Tool) bool { return tool.Name == "late" }) {
		t.Errorf("the tool added while the bridge opened is missing: %+v (%v)", res, err)
	}
}
