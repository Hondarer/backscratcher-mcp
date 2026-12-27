// Package tools defines the MCP tools backscratcher provides.
package tools

import (
	"context"
	"errors"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/jobs"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
)

// Deps are the dependencies shared by the tool implementations.
type Deps struct {
	DNS          *remotedns.Target
	Cfg          config.Config
	Audit        *audit.Logger
	Jobs         *jobs.Manager
	DefaultShell string
	// Policy holds the restrictions the user specified at startup. nil means no restriction.
	Policy *policy.Policy
	// Proxy is the client proxy target when --permit-proxy is set, else nil.
	Proxy *clientproxy.Target
	// Forward is the port forwarding target when forwarding is permitted, else nil.
	Forward *forward.Target
	// SessionEnv holds the environment snapshot for this server session.
	SessionEnv *sessionenv.Store
	// Notify sends the log messages for events. nil sends nothing.
	Notify *Notifier
	// logSession, when set, is the session that receives the in-request events of a call made
	// through batch_call, whose own session is private.
	logSession *mcp.ServerSession

	// enabled maps the exposed tool names to their groups. Used for help and the instructions.
	enabled      map[string]string
	capabilities map[string]Capability

	// confirmKey signs the binding between the user's confirmation answer and the call's arguments.
	keyOnce    sync.Once
	confirmKey []byte
	// confirmPending holds the nonces of confirmation requests that await an answer, with their
	// expiry; a nonce is removed when used (see consumeConfirmState).
	confirmMu      sync.Mutex
	confirmPending map[string]time.Time
	// now replaces time.Now in tests.
	now func() time.Time
	// beforeCheckedOp, if set, runs after target identities are recorded and before the handler.
	// Tests use it to swap a target between the check and the operation. It is nil in production.
	beforeCheckedOp func()
	visitEntry      func() // optional benchmark counter for visited directory entries

	// execSlots limits exec_run and exec_sudo. It is built once from Cfg.MaxExec.
	// Investigation tools that start fixed commands do not take a slot.
	execOnce  sync.Once
	execSlots *execSlots
}

// Tool groups. --tools selects which groups are exposed.
const (
	groupCore   = "core"   // help_get, sys_get_info, batch_call (always exposed)
	groupFiles  = "files"  // reading, writing and managing files
	groupSearch = "search" // searching files and their contents
	groupExec   = "exec"   // running commands and jobs
	groupNet    = "net"    // network
	groupAdmin  = "admin"  // processes, services, logs, disks, registry
)

// groups are the names of the groups other than core, in the order help_get and sys_get_info show them.
var groups = []string{groupFiles, groupSearch, groupExec, groupNet, groupAdmin}

// readOnlyCapable are tools exposed in read-only mode (the default) too, limited to uses that change nothing.
var readOnlyCapable = map[string]bool{"net_request_http": true, "net_exchange": true}

// Catalog returns the names and groups of all tools, including OS-specific ones.
func Catalog() map[string]string {
	r := definitions(&Deps{}, true)
	catalog := make(map[string]string, len(r.tools))
	for _, def := range r.tools {
		catalog[def.tool.Name] = def.group
	}
	return catalog
}

// Definitions returns the tools of every group and OS with their input schemas, as backscratcher
// completion offers them when no session answers. The handlers are registered on a server that
// is never used, so the tools carry the schemas that registration derives from the input types.
func Definitions() ([]*mcp.Tool, error) {
	ctx := context.Background()
	srv := mcp.NewServer(&mcp.Implementation{Name: "definitions"}, nil)
	for _, def := range definitions(&Deps{Policy: policy.Unrestricted()}, true).tools {
		def.register(srv)
	}
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		return nil, err
	}
	defer ss.Wait()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "definitions"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		return nil, err
	}
	defer cs.Close()
	var out []*mcp.Tool
	for t, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return nil, err
		}
		out = append(out, t)
	}
	return out, nil
}

// Enabled reports whether the tool is exposed.
func (d *Deps) Enabled(name string) bool {
	_, ok := d.enabled[name]
	return ok
}

// groupEnabled reports whether any tool of the group is exposed.
func (d *Deps) groupEnabled(group string) bool {
	for _, g := range d.enabled {
		if g == group {
			return true
		}
	}
	return false
}

// Registry is the selected set of tools, ready to register after Instructions is built.
type Registry struct {
	d     *Deps
	allOS bool
	tools []toolDefinition
}

type toolDefinition struct {
	input    any
	tool     *mcp.Tool
	group    string
	register func(*mcp.Server)
}

func (r *Registry) onOS(goos string) bool {
	return r.allOS || runtime.GOOS == goos
}

// Prepare selects tools and populates the metadata used by help and Instructions.
// It does not register tools or resources with an MCP server.
func Prepare(d *Deps) *Registry {
	if d.Policy == nil {
		d.Policy = policy.Unrestricted()
	}
	r := definitions(d, false)
	d.enabled = make(map[string]string)
	d.capabilities = make(map[string]Capability)
	selected := r.tools[:0]
	for _, def := range r.tools {
		ro := def.tool.Annotations != nil && def.tool.Annotations.ReadOnlyHint
		d.capabilities[def.tool.Name] = Capability{}
		if def.group != groupCore {
			if !d.Policy.Enabled(policy.Tool{Name: def.tool.Name, Group: def.group, ReadOnly: ro}) ||
				(d.Policy.ReadOnly && !ro && !readOnlyCapable[def.tool.Name]) {
				continue
			}
		}
		d.enabled[def.tool.Name] = def.group
		d.capabilities[def.tool.Name] = d.capability(def, ro)
		selected = append(selected, def)
	}
	r.tools = selected
	return r
}

// Register installs the prepared tools, help resources, prompts and the file resource template.
func (r *Registry) Register(s *mcp.Server) {
	s.AddReceivingMiddleware(failure.TypedMiddleware)
	for _, def := range r.tools {
		def.register(s)
	}
	registerHelp(s, r.d)
	registerPrompts(s, r.d)
	registerFileResource(s, r.d)
}

// definitions collects tool descriptions and their typed handlers in listing order; each group
// registers its tools in the file that implements them.
func definitions(d *Deps, allOS bool) *Registry {
	r := &Registry{d: d, allOS: allOS}
	// Usage
	add(r, groupCore, &mcp.Tool{
		Name:  "help_get",
		Title: "Usage guide",
		Description: "Return usage guidance for backscratcher: tool selection, argument details, examples, and active policy restrictions. " +
			"Topics: " + strings.Join(helpTopics, ", ") + ".",
		Annotations: readOnly(),
	}, d.helpGet)

	registerExec(r, d)
	registerFiles(r, d)
	registerSearch(r, d)
	registerNet(r, d)
	registerAdmin(r, d)
	registerInvestigate(r, d)
	registerSystemInvestigation(r, d)
	registerContainer(r, d)
	registerSched(r, d)
	registerBatch(r, d)

	// Environment information
	add(r, groupCore, &mcp.Tool{
		Name:  "sys_get_info",
		Title: "Host information",
		Description: "Get remote host OS, architecture, hostname, user, home/working directories, path separator, default shell, default encodings, " +
			"enabled tool groups and active policy restrictions. Call first to determine paths, shell syntax and encodings. " +
			"sample_ms (100 to 5000) also measures the host CPU usage by kind (cpu_usage: user_percent, system_percent, iowait_percent, steal_percent, idle_percent, busy_percent in percent of all CPUs; iowait_percent and steal_percent are Linux-only).",
		Annotations: readOnly(),
	}, d.sysGetInfo)

	return r
}

// add collects a typed tool definition without registering it with the SDK.
func add[In, Out any](r *Registry, group string, t *mcp.Tool, h mcp.ToolHandlerFor[In, Out]) {
	r.tools = append(r.tools, toolDefinition{input: *new(In), tool: t, group: group, register: func(s *mcp.Server) {
		registerTool(s, r.d, group, t, h)
	}})
}

// shellsPlaceholder in the description of an input property is replaced with the supported shells
// of each OS (proc.ShellsDescription), so that the list is written once, in proc's shell table.
const shellsPlaceholder = "{shells}"

// inputSchema returns the input schema inferred from In with shellsPlaceholder filled in, or nil
// when no description uses it (the SDK then infers the schema itself).
func inputSchema[In any]() *jsonschema.Schema {
	s, err := jsonschema.For[In](nil)
	if err != nil {
		return nil
	}
	filled := false
	for _, p := range s.Properties {
		if strings.Contains(p.Description, shellsPlaceholder) {
			p.Description = strings.ReplaceAll(p.Description, shellsPlaceholder, proc.ShellsDescription())
			filled = true
		}
	}
	if !filled {
		return nil
	}
	return s
}

// checkedBeforeConfirm is implemented by inputs that must be rejected before the user is asked
// to confirm. A pointer receiver may keep what it read so the handler does not read it again.
type checkedBeforeConfirm interface {
	checkBeforeConfirm(ctx context.Context) error
}

// registerTool wraps a handler with policy, confirmation, redaction and audit logging.
func registerTool[In, Out any](s *mcp.Server, d *Deps, group string, t *mcp.Tool, h mcp.ToolHandlerFor[In, Out]) {
	if t.InputSchema == nil {
		if schema := inputSchema[In](); schema != nil {
			t.InputSchema = schema
		}
	}
	ro := t.Annotations != nil && t.Annotations.ReadOnlyHint
	confirm := d.Policy.NeedsConfirm(policy.Tool{Name: t.Name, Group: group, ReadOnly: ro})
	mcp.AddTool(s, t, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, Out, error) {
		start := time.Now()
		callID := d.Audit.NextCallID()
		var (
			res *mcp.CallToolResult
			out Out
			err = d.checkPolicy(in)
		)
		if err != nil {
			d.event(ctx, req, logEvent{kind: EventPolicyDenied, level: "warning", tool: t.Name, message: err.Error()})
		}
		// Hash checks fail here, before confirmation, so a call that will not write does not ask the user.
		if err == nil {
			if c, ok := any(&in).(checkedBeforeConfirm); ok {
				err = c.checkBeforeConfirm(ctx)
			}
		}
		if err == nil && confirm {
			var ask *mcp.CallToolResult
			if ask, err = d.confirm(req, t.Name, in); ask != nil {
				// Ask the user to confirm. The retry carrying the answer comes back here.
				d.Audit.Record(audit.Call{ID: callID, Name: t.Name + " (confirmation requested)", Args: in, Duration: time.Since(start)})
				return ask, out, nil
			}
		}
		// Record identities after the policy check and, when confirmation was required, after it
		// succeeded. The handler compares them immediately before it changes anything. The ask
		// above returns first, so this runs only on the call that is about to operate.
		if err == nil {
			var berr error
			ctx, berr = bindTargets(ctx, in)
			if berr != nil {
				err = berr
			}
		}
		if err == nil && d.beforeCheckedOp != nil {
			d.beforeCheckedOp()
		}
		if err == nil {
			res, out, err = h(ctx, req, in)
			if d.Policy.Redacting() {
				var changed bool
				if res, out, changed = redactOutputChanged(d, res, out); changed {
					d.event(ctx, req, logEvent{kind: EventRedaction, level: "info", tool: t.Name, message: "text in the result matched a redaction pattern and was replaced"})
				}
			}
		}
		if err != nil && (d.Proxy != nil || d.Policy.Redacting()) {
			// Error text can carry secrets too (for example the body of a failed download).
			if masked := d.redact(err.Error()); masked != err.Error() {
				err = failure.Cause(err).Wrap(errors.New(masked))
				d.event(ctx, req, logEvent{kind: EventRedaction, level: "info", tool: t.Name, message: "text in the error matched a redaction pattern and was replaced"})
			}
		}
		if err == nil && ctx.Err() != nil {
			err = fmt.Errorf("cancelled: %w", ctx.Err())
		}
		if err == nil && truncatedResult(out) {
			d.event(ctx, req, logEvent{kind: EventOutputLimit, level: "info", tool: t.Name, message: "the result was cut at the output limit; continue with the offset or cursor it names, or narrow the request"})
		}
		var summary map[string]any
		if err == nil {
			if sm, ok := any(out).(audit.Summarizer); ok {
				summary = sm.AuditSummary()
			}
		}
		d.Audit.Record(audit.Call{ID: callID, Name: t.Name, Args: in, Duration: time.Since(start), IsError: res != nil && res.IsError, Err: err, Result: summary})
		// Mark all handler failures, including unknown ones, so validation
		// failures before the SDK enters this handler remain distinguishable.
		if err != nil {
			err = failure.Cause(err).Wrap(err)
		}
		return res, out, err
	})
}

// event reports an event of the request req to the session that sent it; a call made through
// batch_call reports to the session of the batch_call request.
func (d *Deps) event(ctx context.Context, req mcp.Request, ev logEvent) {
	ss, _ := req.GetSession().(*mcp.ServerSession)
	var meta mcp.Meta
	if p := req.GetParams(); p != nil {
		meta = p.GetMeta()
	}
	if d.logSession != nil {
		ss, meta = d.logSession, nil
	}
	d.Notify.inRequest(ctx, ss, meta, ev)
}

// readOnly annotates tools that do not change the target.
func readOnly() *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{ReadOnlyHint: true, OpenWorldHint: new(false)}
}

// additive annotates tools that only add to the target without destroying existing content.
func additive(idempotent bool) *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{DestructiveHint: new(false), IdempotentHint: idempotent, OpenWorldHint: new(false)}
}

// destructive annotates tools that may change the target. Agents can use it to require approval.
func destructive() *mcp.ToolAnnotations {
	return &mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)}
}

// network annotates tools that may act beyond the target (across the network).
func network(readOnlyHint bool) *mcp.ToolAnnotations {
	a := &mcp.ToolAnnotations{ReadOnlyHint: readOnlyHint, OpenWorldHint: new(true)}
	if !readOnlyHint {
		a.DestructiveHint = new(true)
	}
	return a
}
