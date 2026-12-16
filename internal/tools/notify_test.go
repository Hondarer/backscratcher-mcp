package tools

import (
	"context"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/jobs"
)

type received struct {
	mu   sync.Mutex
	msgs []*mcp.LoggingMessageParams
}

func (r *received) add(_ context.Context, req *mcp.LoggingMessageRequest) {
	r.mu.Lock()
	r.msgs = append(r.msgs, req.Params)
	r.mu.Unlock()
}

func (r *received) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.msgs)
}

func (r *received) waitFor(t *testing.T, n int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for r.count() < n {
		if time.Now().After(deadline) {
			t.Fatalf("%d messages, want %d", r.count(), n)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

// notifyServer starts a server with n connected clients that have set the info level.
func notifyServer(t *testing.T, n *Notifier, clients int) []*received {
	t.Helper()
	srv := mcp.NewServer(&mcp.Implementation{Name: "t"}, nil)
	n.SetServer(srv)
	var out []*received
	for range clients {
		r := &received{}
		st, ct := mcp.NewInMemoryTransports()
		ss, err := srv.Connect(context.Background(), st, nil)
		if err != nil {
			t.Fatal(err)
		}
		cs, err := mcp.NewClient(&mcp.Implementation{Name: "c"}, &mcp.ClientOptions{LoggingMessageHandler: r.add}).Connect(context.Background(), ct, nil)
		if err != nil {
			t.Fatal(err)
		}
		if err := cs.SetLoggingLevel(context.Background(), &mcp.SetLoggingLevelParams{Level: "info"}); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { cs.Close(); ss.Wait() })
		out = append(out, r)
	}
	n.LevelSet()
	t.Cleanup(n.Close)
	return out
}

// Events outside a request go to every session, at most once per kind per 10 s, redacted.
func TestNotifierBroadcastAndInterval(t *testing.T) {
	now := time.Unix(1000, 0)
	var mu sync.Mutex
	n := NewNotifier(func(s string) string {
		if s == "lookup for secret.example failed" {
			return "lookup for [REDACTED] failed"
		}
		return s
	})
	n.now = func() time.Time { mu.Lock(); defer mu.Unlock(); return now }
	rs := notifyServer(t, n, 2)
	n.RemoteDNS("lookup for secret.example failed")
	for _, r := range rs {
		r.waitFor(t, 1)
	}
	n.RemoteDNS("again") // within 10 s: dropped
	code := 2
	n.JobEnded(jobs.Status{ID: "job-1", Command: "false", ExitCode: &code}) // another kind: sent
	for _, r := range rs {
		r.waitFor(t, 2)
	}
	mu.Lock()
	now = now.Add(10 * time.Second)
	mu.Unlock()
	n.RemoteDNS("later")
	for _, r := range rs {
		r.waitFor(t, 3)
	}
	time.Sleep(50 * time.Millisecond)
	for _, r := range rs {
		r.mu.Lock()
		if len(r.msgs) != 3 {
			t.Errorf("%d messages: %v", len(r.msgs), r.msgs)
		}
		first := r.msgs[0]
		d := first.Data.(map[string]any)
		if first.Level != "warning" || first.Logger != "backscratcher" || d["event"] != "remote_dns" || d["message"] != "lookup for [REDACTED] failed" {
			t.Errorf("first = %+v", first)
		}
		r.mu.Unlock()
	}
}

func TestNotifierJobEnded(t *testing.T) {
	zero, one := 0, 1
	for _, c := range []struct {
		st   jobs.Status
		sent bool
	}{
		{jobs.Status{ID: "a", ExitCode: &zero}, false},
		{jobs.Status{ID: "b", ExitCode: &one}, true},
		{jobs.Status{ID: "c", ExitCode: &zero, Signal: "TERM"}, true},
		{jobs.Status{ID: "d", ExitCode: &zero, TimedOut: true}, true},
	} {
		n := NewNotifier(nil)
		r := notifyServer(t, n, 1)[0]
		n.JobEnded(c.st)
		if c.sent {
			r.waitFor(t, 1)
		} else {
			time.Sleep(50 * time.Millisecond)
			if r.count() != 0 {
				t.Errorf("%s: sent", c.st.ID)
			}
		}
	}
}

// Nothing is sent after Close, and a nil Notifier does nothing.
func TestNotifierClosed(t *testing.T) {
	var nilNotifier *Notifier
	nilNotifier.RemoteDNS("x")
	nilNotifier.Close()
	n := NewNotifier(nil)
	r := notifyServer(t, n, 1)[0]
	n.Close()
	n.RemoteDNS("x")
	time.Sleep(50 * time.Millisecond)
	if r.count() != 0 {
		t.Error("sent after Close")
	}
}
