package bridge

import (
	"context"
	"fmt"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func TestRelayPrompts(t *testing.T) {
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	if cs.InitializeResult().Capabilities.Prompts == nil {
		t.Fatal("the bridge does not offer prompts although the target does")
	}
	got := map[string]*mcp.Prompt{}
	for p, err := range cs.Prompts(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		got[p.Name] = p
	}
	if len(got) != 4 || got["investigate_service_failure"] == nil {
		t.Fatalf("prompts = %v", got)
	}
	args := map[string]bool{}
	for _, a := range got["investigate_service_failure"].Arguments {
		args[a.Name] = a.Required
	}
	if !args["service"] || args["since"] {
		t.Errorf("arguments = %v", args)
	}
	res, err := cs.GetPrompt(context.Background(), &mcp.GetPromptParams{Name: "investigate_service_failure", Arguments: map[string]string{"service": "nginx"}})
	if err != nil {
		t.Fatal(err)
	}
	if text := res.Messages[0].Content.(*mcp.TextContent).Text; !strings.Contains(text, "`svc_status`") || !strings.Contains(text, "nginx") {
		t.Errorf("body = %s", text)
	}
	if _, err := cs.GetPrompt(context.Background(), &mcp.GetPromptParams{Name: "investigate_service_failure", Arguments: map[string]string{"service": "x", "since": "bogus"}}); err == nil {
		t.Error("the target's argument check did not reach the agent")
	}
}

func TestRelayPromptsWhileReconnecting(t *testing.T) {
	fastReconnect(t)
	f := newCutTarget(t)
	cs, _ := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute}, Local{}, nil)
	args := &mcp.GetPromptParams{Name: "investigate_high_cpu"}
	if _, err := cs.GetPrompt(context.Background(), args); err != nil {
		t.Fatal(err)
	}
	release := f.holdDials()
	f.cut()
	waitUntil(t, "prompts report the reconnect", func() bool {
		_, err := cs.GetPrompt(context.Background(), args)
		return err != nil && strings.Contains(err.Error(), "reconnecting")
	})
	release()
	waitUntil(t, "prompts work again", func() bool {
		_, err := cs.GetPrompt(context.Background(), args)
		return err == nil
	})
}

func TestRelayFileResource(t *testing.T) {
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	var templates []string
	for tpl, err := range cs.ResourceTemplates(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		templates = append(templates, tpl.URITemplate)
	}
	if len(templates) != 1 || templates[0] != "backscratcher://file/{path}" {
		t.Fatalf("templates = %v", templates)
	}
	p := filepath.Join(t.TempDir(), "note.md")
	if err := os.WriteFile(p, []byte("# hi\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	uri := fileURI(p)
	res, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: uri})
	if err != nil {
		t.Fatal(err)
	}
	if c := res.Contents[0]; c.Text != "# hi\n" || c.MIMEType != "text/markdown" {
		t.Errorf("content = %+v", c)
	}
	if _, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: uri + "-missing"}); err == nil {
		t.Error("a missing file was read")
	}
	if _, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "backscratcher://help/files"}); err != nil {
		t.Errorf("help resource: %v", err)
	}
}

func TestRelayFileResourceWhileReconnecting(t *testing.T) {
	fastReconnect(t)
	f := newCutTarget(t)
	cs, _ := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute}, Local{}, nil)
	uri := fileURI(filepath.Join(t.TempDir(), "x"))
	release := f.holdDials()
	f.cut()
	waitUntil(t, "file reads report the reconnect", func() bool {
		_, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: uri})
		return err != nil && strings.Contains(err.Error(), "reconnecting")
	})
	release()
}

func TestRelayCompletion(t *testing.T) {
	cs := connectBridge(t, policy.Options{}, Options{}, nil)
	if cs.InitializeResult().Capabilities.Completions == nil {
		t.Fatal("the bridge does not offer completions although the target does")
	}
	ctx := context.Background()
	res, err := cs.Complete(ctx, &mcp.CompleteParams{
		Ref:      &mcp.CompleteReference{Type: "ref/prompt", Name: "investigate_service_failure"},
		Argument: mcp.CompleteParamsArgument{Name: "since", Value: ""},
	})
	if err != nil || len(res.Completion.Values) != 3 || res.Completion.Values[1] != "1h" {
		t.Errorf("since: %+v %v", res, err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "report.txt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	res, err = cs.Complete(ctx, &mcp.CompleteParams{
		Ref:      &mcp.CompleteReference{Type: "ref/resource", URI: "backscratcher://file/{path}"},
		Argument: mcp.CompleteParamsArgument{Name: "path", Value: filepath.Join(dir, "rep")},
	})
	if err != nil || len(res.Completion.Values) != 1 || res.Completion.Values[0] != filepath.Join(dir, "report.txt") {
		t.Errorf("path: %+v %v", res, err)
	}
}

func TestRelayCompletionWhileReconnecting(t *testing.T) {
	fastReconnect(t)
	f := newCutTarget(t)
	cs, _ := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute}, Local{}, nil)
	p := &mcp.CompleteParams{Ref: &mcp.CompleteReference{Type: "ref/prompt", Name: "investigate_service_failure"}, Argument: mcp.CompleteParamsArgument{Name: "since"}}
	release := f.holdDials()
	f.cut()
	waitUntil(t, "completion reports the reconnect", func() bool {
		_, err := cs.Complete(context.Background(), p)
		return err != nil && strings.Contains(err.Error(), "reconnecting")
	})
	release()
}

type agentLog struct {
	mu   sync.Mutex
	msgs []*mcp.LoggingMessageParams
}

func (a *agentLog) handler(_ context.Context, req *mcp.LoggingMessageRequest) {
	a.mu.Lock()
	a.msgs = append(a.msgs, req.Params)
	a.mu.Unlock()
}

// events returns the event fields of the target's messages received so far.
func (a *agentLog) events() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	var out []string
	for _, m := range a.msgs {
		if d, ok := m.Data.(map[string]any); ok {
			out = append(out, string(m.Level)+" "+fmt.Sprint(d["event"]))
		}
	}
	return out
}

func deniedRead(t *testing.T, cs *mcp.ClientSession, path string) {
	t.Helper()
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "fs_read", Arguments: map[string]any{"path": path}})
	if err == nil && !res.IsError {
		t.Fatal("the read was not denied")
	}
}

// The bridge sets the target's level, relays its messages, and the agent's own level filters them.
func TestRelayLogging(t *testing.T) {
	allowed := t.TempDir()
	a := &agentLog{}
	cs := connectBridge(t, policy.Options{AllowPaths: []string{allowed}, RedactPatterns: []string{`SECRET-[0-9]+`}}, Options{}, &mcp.ClientOptions{LoggingMessageHandler: a.handler})
	if err := cs.SetLoggingLevel(context.Background(), &mcp.SetLoggingLevelParams{Level: "warning"}); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(allowed, "s.txt")
	if err := os.WriteFile(p, []byte("SECRET-1"), 0o644); err != nil {
		t.Fatal(err)
	}
	// An info event (redaction) is below the agent's level; the warning (denial) passes.
	testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p})
	deniedRead(t, cs, filepath.Join(t.TempDir(), "x"))
	waitUntil(t, "the denial is relayed", func() bool { return slices.Contains(a.events(), "warning policy_denied") })
	time.Sleep(50 * time.Millisecond)
	if got := a.events(); len(got) != 1 {
		t.Errorf("events = %v", got)
	}
}

// After a reconnect the new target is asked for its messages again.
func TestRelayLoggingAfterReconnect(t *testing.T) {
	fastReconnect(t)
	f := newCutTarget(t)
	allowed, other := t.TempDir(), t.TempDir()
	f.tweak = func(_ int, cfg *config.Config) { cfg.Policy.AllowPaths = []string{allowed} }
	a := &agentLog{}
	cs, _ := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute}, Local{}, &mcp.ClientOptions{LoggingMessageHandler: a.handler})
	if err := cs.SetLoggingLevel(context.Background(), &mcp.SetLoggingLevelParams{Level: "warning"}); err != nil {
		t.Fatal(err)
	}
	f.cut()
	waitUntil(t, "calls work again", func() bool { return sysInfoWorks(cs) })
	deniedRead(t, cs, filepath.Join(other, "x"))
	waitUntil(t, "the denial is relayed after the reconnect", func() bool { return slices.Contains(a.events(), "warning policy_denied") })
}

// fileURI is the file resource URI of an absolute path: every byte but the unreserved characters is escaped.
func fileURI(path string) string {
	var sb strings.Builder
	sb.WriteString("backscratcher://file/")
	for _, c := range []byte(path) {
		if 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z' || '0' <= c && c <= '9' || strings.IndexByte("-._~", c) >= 0 {
			sb.WriteByte(c)
		} else {
			fmt.Fprintf(&sb, "%%%02X", c)
		}
	}
	return sb.String()
}
