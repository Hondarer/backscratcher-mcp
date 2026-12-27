package tools

import (
	"context"
	"encoding/json"
	"fmt"
	"runtime"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

const (
	// maxBatchCalls is the most calls one batch_call runs.
	maxBatchCalls = 20
	// batchConcurrency is how many calls of one batch_call run at the same time.
	batchConcurrency = 4
	// minBatchOutput is the smallest output limit of one call of a batch.
	minBatchOutput = 4 << 10
)

func registerBatch(r *Registry, d *Deps) {
	add(r, groupCore, &mcp.Tool{
		Name:  "batch_call",
		Title: "Run several read-only tools",
		Description: "Run up to 20 read-only tools in one call: calls is a list of {tool, args}, results come back in the same order as {tool, result, error}. " +
			"Only read-only tools that are enabled on this server can be called (not batch_call itself, and not a tool that needs the user's confirmation); another tool gives an error for that call only. " +
			"Every call is checked, redacted, audited and cancelled exactly like the same tool called alone. Four calls run at a time. " +
			"The output limit is divided between the calls (at least 4 KiB each, capped at the server limit), so each tool truncates its own result (e.g. truncated, next_offset, next_line, next_cursor). " +
			"preset triage (not with calls) runs sys_get_info with sample_ms 1000, disk_list, proc_list sorted by cpu_percent (15 processes), net_list_listeners and log_query for errors in the last hour: a first look at a host.",
		Annotations: readOnly(),
	}, d.batchCall)
}

// BatchCallInput is the input of batch_call.
type BatchCallInput struct {
	Calls  []BatchCallItem `json:"calls,omitempty" jsonschema:"1 to 20 calls, each {tool, args}; args are those of the tool"`
	Preset string          `json:"preset,omitempty" jsonschema:"triage: sys_get_info, disk_list, proc_list (top CPU), net_list_listeners and log_query (errors of the last hour); not with calls"`
}

// BatchCallItem is one call of batch_call.
type BatchCallItem struct {
	Tool string         `json:"tool" jsonschema:"name of a read-only tool"`
	Args map[string]any `json:"args,omitempty" jsonschema:"arguments of the tool"`
}

// BatchResult is the outcome of one call of batch_call.
type BatchResult struct {
	Code   string `json:"code,omitempty"`
	Retry  string `json:"retry,omitempty"`
	Tool   string `json:"tool"`
	Result any    `json:"result,omitempty" jsonschema:"the structured output of the tool"`
	Error  string `json:"error,omitempty" jsonschema:"why the call failed (arguments, policy, the tool itself or not allowed in batch_call)"`
}

// BatchCallOutput is the output of batch_call.
type BatchCallOutput struct {
	Results []BatchResult `json:"results" jsonschema:"one per call, in the order of calls"`
}

// triagePreset is the calls of preset triage.
func triagePreset() []BatchCallItem {
	priority := "err"
	if runtime.GOOS == "windows" {
		priority = "error" // log_query uses the level names of the event log there.
	}
	return []BatchCallItem{
		{Tool: "sys_get_info", Args: map[string]any{"sample_ms": 1000}},
		{Tool: "disk_list"},
		{Tool: "proc_list", Args: map[string]any{"sort": "cpu_percent", "sample_ms": 1000, "max_processes": 15}},
		{Tool: "net_list_listeners"},
		{Tool: "log_query", Args: map[string]any{"since": "1h", "priority": priority, "max_entries": 50}},
	}
}

// batchCall runs the calls of a batch. Each one goes through the same wrapper as a call of the tool
// alone (registerTool: argument validation by the tool's schema, policy checks, redaction, audit
// log, cancellation), because it is sent as a request to a private MCP server that registers the
// same tool definitions on a copy of the dependencies. The copy has its own output limit and sends
// the events of the calls to the session that called batch_call (logSession).
// Nothing here checks or records on behalf of a tool, so a check added to the wrapper applies to
// batch calls too. The private server holds read-only tools that are enabled on this server only.
func (d *Deps) batchCall(ctx context.Context, req *mcp.CallToolRequest, in BatchCallInput) (*mcp.CallToolResult, BatchCallOutput, error) {
	calls := in.Calls
	switch {
	case in.Preset != "" && len(in.Calls) > 0:
		return nil, BatchCallOutput{}, failure.Errorf(failure.Invalid, "preset cannot be used with calls")
	case in.Preset != "":
		if _, err := enumArg("preset", in.Preset, "", "triage"); err != nil {
			return nil, BatchCallOutput{}, err
		}
		calls = triagePreset()
	case len(calls) == 0:
		return nil, BatchCallOutput{}, failure.Errorf(failure.Invalid, "calls or preset is required (calls: 1 to 20 items of {tool, args}; preset: triage)")
	case len(calls) > maxBatchCalls:
		return nil, BatchCallOutput{}, failure.Errorf(failure.Invalid, "at most %d calls (got %d); split the batch", maxBatchCalls, len(calls))
	}

	budget := d.Cfg.MaxOutputBytes
	if budget >= 0 {
		budget = min(budget, max(budget/len(calls), minBatchOutput))
	}
	var outer *mcp.ServerSession
	if req != nil {
		outer = req.Session
	}
	child := &Deps{
		DNS: d.DNS, Cfg: d.Cfg, Audit: d.Audit, Jobs: d.Jobs, DefaultShell: d.DefaultShell,
		Policy: d.Policy, Proxy: d.Proxy, Forward: d.Forward, SessionEnv: d.SessionEnv,
		enabled: d.enabled, capabilities: d.capabilities, now: d.now, beforeCheckedOp: d.beforeCheckedOp,
		Notify: d.Notify, logSession: outer,
	}
	child.Cfg.MaxOutputBytes = budget

	// The tools a call may name: read-only, enabled here, supported on this OS.
	reg := definitions(child, false)
	allowed := d.batchTools(reg)
	server := mcp.NewServer(&mcp.Implementation{Name: "backscratcher-batch", Version: "1"}, nil)
	server.AddReceivingMiddleware(failure.TypedMiddleware)
	results := make([]BatchResult, len(calls))
	runnable := make([]bool, len(calls))
	var needServer bool
	for i, c := range calls {
		results[i].Tool = c.Tool
		if reason, info := d.batchCheck(c.Tool, allowed); reason != "" {
			results[i].Code, results[i].Retry = info.Code, info.Retry
			results[i].Error = reason
		} else {
			runnable[i] = true
			needServer = true
		}
	}
	if !needServer {
		return nil, BatchCallOutput{Results: results}, nil
	}
	for _, def := range allowed {
		def.register(server)
	}

	ct, st := mcp.NewInMemoryTransports()
	ss, err := server.Connect(ctx, st, nil)
	if err != nil {
		return nil, BatchCallOutput{}, fmt.Errorf("batch_call: %w", err)
	}
	defer ss.Close()
	client := mcp.NewClient(&mcp.Implementation{Name: "backscratcher-batch-client", Version: "1"}, nil)
	cs, err := client.Connect(ctx, ct, nil)
	if err != nil {
		return nil, BatchCallOutput{}, fmt.Errorf("batch_call: %w", err)
	}
	defer cs.Close()

	var wg sync.WaitGroup
	slots := make(chan struct{}, batchConcurrency)
	for i := range calls {
		if !runnable[i] {
			continue
		}
		wg.Add(1)
		go func() {
			defer wg.Done()
			select {
			case slots <- struct{}{}:
				defer func() { <-slots }()
			case <-ctx.Done():
				results[i].Error = "cancelled: " + ctx.Err().Error()
				return
			}
			args := calls[i].Args
			if args == nil {
				args = map[string]any{}
			}
			res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: calls[i].Tool, Arguments: args})
			switch {
			case err != nil:
				results[i].Error = err.Error()
				info := failure.Cause(err)
				results[i].Code, results[i].Retry = info.Code, info.Retry
			case res.IsError:
				results[i].Error = resultText(res)
				info := failure.Result(res)
				results[i].Code, results[i].Retry = info.Code, info.Retry
			case res.StructuredContent != nil:
				results[i].Result = res.StructuredContent
			default:
				results[i].Result = resultText(res)
			}
		}()
	}
	wg.Wait()
	if err := ctx.Err(); err != nil {
		return nil, BatchCallOutput{Results: results}, err
	}
	return nil, BatchCallOutput{Results: results}, nil
}

// batchRefusal explains why a tool cannot be called in a batch.
func (d *Deps) batchRefusal(name string) (string, failure.Info) {
	_, known := Catalog()[name]
	switch {
	case !known:
		return fmt.Sprintf("unknown tool %q (batch_call runs target-side read-only tools exposed by the server)", name), failure.Reject(failure.Unknown)
	case d.Enabled(name):
		return fmt.Sprintf("%s is not read-only; batch_call runs read-only tools only, call it on its own", name), failure.Reject(failure.Denied)
	default:
		code := failure.Unsupported
		if _, ok := d.capabilities[name]; ok {
			code = failure.Disabled
		}
		return fmt.Sprintf("%s is not available: it is not enabled on this server or not supported on %s", name, runtime.GOOS), failure.Reject(code)
	}
}

// resultText joins the text content of a tool result.
func resultText(res *mcp.CallToolResult) string {
	var parts []string
	for _, c := range res.Content {
		if t, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, t.Text)
		} else if b, err := json.Marshal(c); err == nil {
			parts = append(parts, string(b))
		}
	}
	return strings.Join(parts, "\n")
}

func (d *Deps) batchTools(reg *Registry) map[string]toolDefinition {
	allowed := map[string]toolDefinition{}
	for _, def := range reg.tools {
		name := def.tool.Name
		ro := def.tool.Annotations != nil && def.tool.Annotations.ReadOnlyHint
		if name == "batch_call" || !ro || !d.Enabled(name) {
			continue
		}
		allowed[name] = def
	}
	return allowed
}

func (d *Deps) batchCheck(name string, allowed map[string]toolDefinition) (string, failure.Info) {
	def, ok := allowed[name]
	switch {
	case name == "":
		return "tool is required", failure.Reject(failure.Invalid)
	case name == "batch_call":
		return "batch_call cannot call itself", failure.Reject(failure.Invalid)
	case !ok:
		return d.batchRefusal(name)
	case d.Policy.NeedsConfirm(policy.Tool{Name: name, Group: def.group, ReadOnly: true}):
		// The calls of a batch have no way to ask the user.
		return fmt.Sprintf("policy: %s requires confirmation by the user; call it on its own", name), failure.Reject(failure.Denied)
	}
	return "", failure.Info{}
}
