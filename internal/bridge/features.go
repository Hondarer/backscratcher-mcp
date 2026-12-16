package bridge

import (
	"context"
	"fmt"
	"log"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// relayPrompts registers the target's prompts, when it has the prompts capability, and forwards
// prompts/get to it.
func (r *Relay) relayPrompts(ctx context.Context, cs *mcp.ClientSession) error {
	init := cs.InitializeResult()
	if init == nil || init.Capabilities == nil || init.Capabilities.Prompts == nil {
		return nil
	}
	for p, err := range cs.Prompts(ctx, nil) {
		if err != nil {
			return fmt.Errorf("list remote prompts: %w", err)
		}
		r.srv.AddPrompt(p, func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
			if r.rc != nil && r.rc.active() {
				return nil, errReconnecting
			}
			return r.cs.Load().GetPrompt(ctx, &mcp.GetPromptParams{Meta: req.Params.Meta, Name: req.Params.Name, Arguments: req.Params.Arguments})
		})
	}
	return nil
}

// relayResourceTemplates registers the target's resource templates. A read of a URI that matches
// one goes to the target like any other resource read.
func (r *Relay) relayResourceTemplates(ctx context.Context, cs *mcp.ClientSession) error {
	for t, err := range cs.ResourceTemplates(ctx, nil) {
		if err != nil {
			return fmt.Errorf("list remote resource templates: %w", err)
		}
		r.srv.AddResourceTemplate(t, r.readResource)
	}
	return nil
}

// hasCompletions reports whether the target answers completion/complete.
func hasCompletions(init *mcp.InitializeResult) bool {
	return init != nil && init.Capabilities != nil && init.Capabilities.Completions != nil
}

// complete forwards completion/complete to the target.
func (r *Relay) complete(ctx context.Context, req *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
	if r.rc != nil && r.rc.active() {
		return nil, errReconnecting
	}
	return r.cs.Load().Complete(ctx, &mcp.CompleteParams{Meta: req.Params.Meta, Argument: req.Params.Argument, Context: req.Params.Context, Ref: req.Params.Ref})
}

// targetLogLevel is the level the bridge asks the target to log at. The agent's own session filters
// further by the level that the agent sets with logging/setLevel.
const targetLogLevel mcp.LoggingLevel = "info"

// setTargetLogLevel asks a target that has the logging capability to send its log messages, which
// the bridge relays to the agent's sessions. A target sends none until a level is set, so this runs
// after every connection, including those after a reconnect. A failure only means no log messages.
func setTargetLogLevel(ctx context.Context, cs *mcp.ClientSession) {
	init := cs.InitializeResult()
	if init == nil || init.Capabilities == nil || init.Capabilities.Logging == nil {
		return
	}
	if err := cs.SetLoggingLevel(ctx, &mcp.SetLoggingLevelParams{Level: targetLogLevel}); err != nil {
		log.Printf("bridge: setting the log level of the target failed: %v", err)
	}
}
