package bridge

import (
	"context"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
)

func forwardInstructions(m *forward.Manager) string {
	var b strings.Builder
	b.WriteString("Port forwarding enabled over this session: use forward_status to list forwards, destination rules, open connections and recent connection events.")
	if m.Tools() {
		b.WriteString(" forward_open and forward_close create and remove forwards within the bridge's --forward-local-allow-host/--forward-remote-allow-host and --forward-local-deny-host/--forward-remote-deny-host rules (plus --forward-local-deny-private when enabled).")
	}
	status, _ := m.Status(forward.StatusInput{})
	if len(status.Forwards) > 0 {
		b.WriteString(" Persistent forwards:")
		for i, f := range status.Forwards {
			if i > 0 {
				b.WriteString(";")
			}
			b.WriteString(" " + f.Describe())
		}
		b.WriteString(".")
	}
	return b.String()
}

func registerForwardTools(srv *mcp.Server, m *forward.Manager, al *audit.Logger) {
	mcp.AddTool(srv, &mcp.Tool{Name: "forward_status", Title: "Port forward status", Description: "List port forwards over this session (local: listen here and connect from the target; remote: listen on the target and connect from here; socks: SOCKS5 here), the destination rules, the open connections with their bytes and idle time, and recent connection events (one per attempt, plus a closed event with the end reason for an established connection). Use after_seq and max_events to page through the events. Forwarded data is never returned.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}}, func(ctx context.Context, req *mcp.CallToolRequest, in forward.StatusInput) (*mcp.CallToolResult, forward.Status, error) {
		out, err := m.Status(in)
		return nil, out, err
	})
	if !m.Tools() {
		return
	}
	mcp.AddTool(srv, &mcp.Tool{Name: "forward_open", Title: "Open port forward", Description: "Create a TCP port forward over this session, listening on loopback only. local listens on this machine and connects from the target to host:port (for example a dev server on the target); remote listens on the target and connects from this machine to host:port; socks serves SOCKS5 on this machine (use socks5h:// so the target resolves names). Destinations must match the bridge's --forward-local-allow-host (local, socks) or --forward-remote-allow-host (remote) rules, must not match --forward-local-deny-host, --forward-remote-deny-host, or --forward-local-deny-private (when enabled; local and socks), and must satisfy target --allow-host (local, socks) and --forward-remote-allow-port (remote). listen_port 0 picks a free port; the result reports it.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: new(false), OpenWorldHint: new(true)}}, func(ctx context.Context, req *mcp.CallToolRequest, in forward.OpenInput) (*mcp.CallToolResult, forward.Info, error) {
		start := time.Now()
		out, err := m.Open(ctx, in)
		al.Record(audit.Call{Name: "forward_open", Args: in, Duration: time.Since(start), Err: err, Result: forwardResult(out)})
		return nil, out, err
	})
	mcp.AddTool(srv, &mcp.Tool{Name: "forward_close", Title: "Close port forward", Description: "Close a forward created by forward_open and disconnect its connections. Forwards defined by bridge options cannot be closed.", Annotations: &mcp.ToolAnnotations{ReadOnlyHint: false, DestructiveHint: new(true), OpenWorldHint: new(false)}}, func(ctx context.Context, req *mcp.CallToolRequest, in forward.CloseInput) (*mcp.CallToolResult, forward.CloseInput, error) {
		start := time.Now()
		err := m.CloseForward(in.ForwardID)
		al.Record(audit.Call{Name: "forward_close", Args: in, Duration: time.Since(start), Err: err})
		return nil, in, err
	})
}

// forwardResult is the audit summary of a forward: where it listens and its destination.
func forwardResult(i forward.Info) map[string]any {
	if i.ForwardID == 0 {
		return nil
	}
	return map[string]any{"forward_id": i.ForwardID, "direction": i.Direction, "persistent": i.Persistent, "listen_address": i.ListenAddress, "listen_port": i.ListenPort, "host": i.Host, "port": i.Port}
}
