package bridge

import (
	"context"
	"strings"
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
