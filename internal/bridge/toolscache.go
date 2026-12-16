package bridge

import (
	"context"
	"fmt"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The relay keeps the target's tool list and answers every tools/list of its local clients from
// it. The list is fetched when the relay opens (the registration of the relayed tools needs it
// anyway) and again only after it was dropped. It is dropped when
//
//   - the target sends notifications/tools/list_changed, and
//   - the connection to the target is re-established (--reconnect).
//
// The next tools/list of a local client then fetches the list from the target, registers the
// tools that are new and removes those that are gone. If the fetch fails (for example while
// reconnecting), the registered tools answer and the list stays dropped.

// toolsEvent reports to Local.Verbose how a tools/list was answered.
func (r *Relay) toolsEvent(format string, a ...any) {
	if r.local.Verbose != nil {
		r.local.Verbose(fmt.Sprintf(format, a...))
	}
}

// toolsFetched records tools as the current list of the target, with the names that the relay
// registered for them. The caller holds r.toolsMu.
func (r *Relay) toolsFetched(tools []*mcp.Tool) {
	r.toolsFresh = true
	r.relayed = map[string]bool{}
	for _, t := range tools {
		r.relayed[t.Name] = true
	}
}

// dropTools discards the kept tool list; reason is written to the verbose log.
func (r *Relay) dropTools(reason string) {
	r.toolsMu.Lock()
	r.toolsFresh = false
	r.toolsMu.Unlock()
	r.toolsEvent("tools/list cache dropped (%s)", reason)
}

// refreshTools fetches the target's tool list when the kept one was dropped.
func (r *Relay) refreshTools(ctx context.Context) {
	r.toolsMu.Lock()
	defer r.toolsMu.Unlock()
	if r.toolsFresh {
		r.toolsEvent("tools/list answered from the cache (%d tools)", len(r.relayed))
		return
	}
	var tools []*mcp.Tool
	for t, err := range r.cs.Load().Tools(ctx, nil) {
		if err != nil {
			r.toolsEvent("tools/list could not be fetched from the target (%v); answering with the registered tools", err)
			return
		}
		tools = append(tools, t)
	}
	keep := map[string]bool{}
	for _, t := range tools {
		keep[t.Name] = true
		r.srv.AddTool(t, r.callTool)
	}
	var gone []string
	for name := range r.relayed {
		if !keep[name] {
			gone = append(gone, name)
		}
	}
	if len(gone) > 0 {
		r.srv.RemoveTools(gone...)
	}
	r.toolsFetched(tools)
	r.toolsEvent("tools/list fetched from the target (%d tools)", len(tools))
}

// toolsListMiddleware makes the relay's server answer tools/list from the kept list.
func (r *Relay) toolsListMiddleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		if method == "tools/list" {
			r.refreshTools(ctx)
		}
		return next(ctx, method, req)
	}
}
