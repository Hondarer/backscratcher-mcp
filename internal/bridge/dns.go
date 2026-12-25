package bridge

import (
	"context"
	"time"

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

// dnsNoticeMiddleware sends an agent's session the target's notice about remote-dns (see dns_status)
// once, when the agent first sets a log level. The target sends its own message when the bridge sets
// the target's level, which is before any agent is connected, so no agent gets that one.
func (r *Relay) dnsNoticeMiddleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		res, err := next(ctx, method, req)
		if err != nil || method != "logging/setLevel" {
			return res, err
		}
		ss, ok := req.GetSession().(*mcp.ServerSession)
		notice := r.dns.Notice()
		if !ok || notice == "" {
			return res, nil
		}
		r.mu.Lock()
		sent := r.noticed[ss]
		r.noticed[ss] = true
		r.mu.Unlock()
		if !sent {
			// The same form as the target's own message (tools.Notifier).
			lctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = ss.Log(lctx, &mcp.LoggingMessageParams{Level: "warning", Logger: "backscratcher",
				Data: map[string]any{"event": "remote_dns", "tool": "", "message": notice}})
		}
		return res, nil
	}
}
