package bridge

import (
	"context"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
)

func registerProxyTools(srv *mcp.Server, gateway *clientproxy.Gateway, mutable bool, al *audit.Logger) {
	if gateway == nil {
		return
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "proxy_status", Title: "Client proxy status", Description: "Inspect client proxy state, destination rules, the open connections with their bytes and idle time, and recent connection events (one per attempt, plus a closed event with the end reason for an established connection). Use after_seq and max_events to page through the events. No credentials or HTTP contents are returned.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}}, func(ctx context.Context, req *mcp.CallToolRequest, in clientproxy.StatusInput) (*mcp.CallToolResult, clientproxy.Status, error) {
		out, err := gateway.Status(in)
		return nil, out, err
	})
	if mutable {
		mcp.AddTool(srv, &mcp.Tool{Name: "proxy_rules_update", Title: "Update client proxy destination rules", Description: "Replace this session's complete allow_hosts and deny_hosts lists without reconnecting. Requires expected_revision from proxy_status; stale updates fail. Deny overrides allow; empty allow_hosts blocks all new destinations. Pinned --proxy-deny-private ranges and --proxy-deny-unresolved remain enforced. Requests in progress and CONNECT tunnels remain open; plain HTTP connections idle between requests are closed, and every later request is checked against the new rules. Changes are not persisted. Change destinations only when authorized by the user.", Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)}}, func(ctx context.Context, req *mcp.CallToolRequest, in clientproxy.UpdateRulesInput) (*mcp.CallToolResult, clientproxy.Rules, error) {
			start := time.Now()
			out, err := gateway.UpdateRules(in)
			al.Record(audit.Call{Name: "proxy_rules_update", Args: in, Duration: time.Since(start), Err: err, Result: map[string]any{"rules_revision": out.Revision}})
			return nil, out, err
		})
	}
}
