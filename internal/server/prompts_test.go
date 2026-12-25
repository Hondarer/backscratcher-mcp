package server

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func promptNames(t *testing.T, cs *mcp.ClientSession) map[string]*mcp.Prompt {
	t.Helper()
	got := map[string]*mcp.Prompt{}
	for p, err := range cs.Prompts(context.Background(), nil) {
		if err != nil {
			t.Fatal(err)
		}
		got[p.Name] = p
	}
	return got
}

func TestPromptsRegistered(t *testing.T) {
	got := promptNames(t, connect(t))
	for _, name := range []string{"investigate_high_cpu", "investigate_disk_full", "investigate_network", "investigate_service_failure"} {
		if got[name] == nil {
			t.Errorf("prompt %s is not registered", name)
		}
	}
	if len(got) != 4 {
		t.Errorf("got %d prompts, want 4", len(got))
	}
	args := map[string]bool{}
	for _, a := range got["investigate_network"].Arguments {
		args[a.Name] = a.Required
	}
	if !args["host"] || args["port"] {
		t.Errorf("investigate_network arguments = %v; want host required, port optional", args)
	}
}

// A prompt is not offered when a tool its procedure uses is not enabled.
func TestPromptsNeedTheirTools(t *testing.T) {
	for _, c := range []struct {
		tools, gone string
	}{
		{"all,-svc_status", "investigate_service_failure"},
		{"all,-net", "investigate_network"},
		{"all,-proc_inspect", "investigate_high_cpu"},
		{"all,-fs_du", "investigate_disk_full"},
		{"all,-search", "investigate_disk_full"},
	} {
		got := promptNames(t, connectWith(t, policy.Options{Tools: c.tools}, nil))
		if got[c.gone] != nil {
			t.Errorf("--tools %s: prompt %s is registered", c.tools, c.gone)
		}
		if len(got) != 3 {
			t.Errorf("--tools %s: %d prompts, want 3", c.tools, len(got))
		}
	}
	// Read-only keeps them: the procedures use read-only tools only.
	if got := promptNames(t, connectWith(t, policy.Options{ReadOnly: true}, nil)); len(got) != 4 {
		t.Errorf("read-only mode: %d prompts, want 4", len(got))
	}
	if got := promptNames(t, connectWith(t, policy.Options{Tools: "-all,help_get"}, nil)); len(got) != 0 {
		t.Errorf("only help_get: %d prompts, want 0", len(got))
	}
}

func TestPromptGet(t *testing.T) {
	cs := connect(t)
	ctx := context.Background()
	res, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "investigate_network", Arguments: map[string]string{"host": "db.example.com", "port": "5432"}})
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Messages) != 1 {
		t.Fatalf("messages = %d", len(res.Messages))
	}
	text := res.Messages[0].Content.(*mcp.TextContent).Text
	for _, want := range []string{"db.example.com:5432", "`net_check`", "`net_list_connections`", "port=5432"} {
		if !strings.Contains(text, want) {
			t.Errorf("body lacks %q:\n%s", want, text)
		}
	}
	if _, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "investigate_network"}); err == nil {
		t.Error("a missing required argument was accepted")
	}
	if _, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "investigate_network", Arguments: map[string]string{"host": "h", "port": "x"}}); err == nil {
		t.Error("a bad port was accepted")
	}
	if _, err := cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "investigate_service_failure", Arguments: map[string]string{"service": "s", "since": "soon"}}); err == nil {
		t.Error("a bad since was accepted")
	}
	res, err = cs.GetPrompt(ctx, &mcp.GetPromptParams{Name: "investigate_high_cpu", Arguments: map[string]string{"pid": "1234"}})
	if err != nil {
		t.Fatal(err)
	}
	if text := res.Messages[0].Content.(*mcp.TextContent).Text; !strings.Contains(text, "pid=1234") {
		t.Errorf("pid is not in the body:\n%s", text)
	}
}
