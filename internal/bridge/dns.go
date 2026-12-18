package bridge

import (
	"context"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
)

const dnsInstructions = "remote-dns enabled: use dns_status to see whether the target's name lookups reach this machine and why a lookup failed."

func registerDNSTools(srv *mcp.Server, g *remotedns.Gateway) {
	mcp.AddTool(srv, &mcp.Tool{Name: "dns_status", Title: "remote-dns status", Description: "Show the state of remote-dns, any notice (when the target's preload adapter is unavailable or remote-dns is inactive), active allow_hosts/deny_hosts rules, and recent name lookups that the target sent to this machine (one event per lookup: name, family, result resolved, not_found, failed or denied, a fixed reason, the number of addresses and the duration). Use after_seq and max_events to page through the events. The resolved addresses are never returned.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}}, func(ctx context.Context, req *mcp.CallToolRequest, in remotedns.StatusInput) (*mcp.CallToolResult, remotedns.Status, error) {
		out, err := g.Status(in)
		return nil, out, err
	})
}
