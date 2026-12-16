package bridge

import (
	"context"
	"fmt"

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
