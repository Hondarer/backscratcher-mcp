// Package server assembles backscratcher's MCP server.
package server

import (
	"context"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/jobs"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
	"github.com/hondarer/backscratcher-mcp/internal/tools"
	"github.com/hondarer/backscratcher-mcp/internal/transfer"
	"github.com/hondarer/backscratcher-mcp/internal/version"
)

// Session holds what a server uses besides its configuration.
type Session struct {
	DNS        *remotedns.Target
	Policy     *policy.Policy // see NewPolicy
	Audit      *audit.Logger
	Proxy      *clientproxy.Target // nil unless --permit-proxy
	Forward    *forward.Target     // nil unless port forwarding is permitted
	Transfer   *transfer.Target    // file transfers of the bridge over the channel; nil when not served
	SessionEnv *sessionenv.Store   // session-lifetime environment snapshot
	// WatchGroups also ends the processes of the session when backscratcher is killed abruptly (see
	// proc.Groups.Watch). Only an executable that serves proc.ServeGroupWatch may set it.
	WatchGroups bool
}

// NewPolicy builds the session policy from cfg. When the client proxy is enabled its
// credential is added as a secret and the audit log masks it, so every consumer of the
// returned policy (tools and port forwarding) redacts the same way.
func NewPolicy(cfg config.Config, proxy *clientproxy.Target, al *audit.Logger) (*policy.Policy, error) {
	pol, err := policy.New(cfg.Policy, tools.Catalog())
	if err != nil {
		return nil, err
	}
	if proxy != nil {
		pol.AddSecret(proxy.Secret())
	}
	// The audit log applies the same masks as the tool output: --redact patterns, then the proxy credential.
	if proxy != nil || pol.Redacting() {
		al.SetMask(func(s string) string {
			s = pol.RedactString(s)
			if proxy != nil {
				s = proxy.Mask(s)
			}
			return s
		})
	}
	return pol, nil
}

// New creates the MCP server with all enabled tools registered.
// The returned stop function stops any running background jobs when the session ends.
func New(cfg config.Config, sess Session) (s *mcp.Server, stop func()) {
	if sess.SessionEnv == nil {
		sess.SessionEnv = sessionenv.NewStore()
	}
	shell := proc.DefaultShell(cfg.WindowsShell)
	jm := jobs.NewManager(shell, cfg.MaxOutputBytes*4)
	jm.SetMaxJobs(cfg.MaxJobs)
	if sess.WatchGroups {
		jm.Groups.Watch()
	}

	notify := tools.NewNotifier(func(s string) string { return maskLog(sess, s) })
	d := &tools.Deps{
		Notify:       notify,
		Cfg:          cfg,
		Audit:        sess.Audit,
		Jobs:         jm,
		DefaultShell: shell,
		Policy:       sess.Policy,
		Proxy:        sess.Proxy,
		DNS:          sess.DNS,
		Forward:      sess.Forward,
		SessionEnv:   sess.SessionEnv,
	}
	impl := &mcp.Implementation{Name: "backscratcher", Title: "backscratcher", Version: version.Version}
	registry := tools.Prepare(d)
	startup := newStartupInit(cfg, d)
	s = mcp.NewServer(impl, &mcp.ServerOptions{Instructions: tools.Instructions(d), CompletionHandler: d.Complete})
	notify.SetServer(s)
	jm.SetOnEnd(notify.JobEnded)
	if sess.DNS != nil {
		sess.DNS.SetTrouble(notify.RemoteDNS)
	}
	s.AddReceivingMiddleware(startup.middleware, auditInit(sess.Audit), logLevelNotice(sess.DNS, notify))
	registry.Register(s)
	return s, func() {
		// Jobs that end because the session does are not events to report.
		notify.Close()
		startup.stop()
		jm.StopAll(5 * time.Second)
		// Commands that ended during the session may have left processes in their groups
		// (for example "server &"); they end with the session.
		jm.Groups.KillAll()
		jm.Groups.Close()
	}
}

// maskLog applies the redaction of the session policy and the client proxy credential.
func maskLog(sess Session, s string) string {
	if sess.Policy != nil {
		s = sess.Policy.RedactString(s)
	}
	if sess.Proxy != nil {
		s = sess.Proxy.Mask(s)
	}
	return s
}

// logLevelNotice runs when a client sets a log level (logging/setLevel). It lets the notifier count
// the messages against their interval from then on, and tells the client that remote-dns runs
// without its preload adapter. The target cannot tell that earlier: no session exists while the
// adapter is prepared, and the SDK sends nothing before a level is set.
func logLevelNotice(dns *remotedns.Target, notify *tools.Notifier) mcp.Middleware {
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			res, err := next(ctx, method, req)
			if err == nil && method == "logging/setLevel" {
				notify.LevelSet()
				if dns != nil {
					if msg := dns.Notice(); msg != "" {
						notify.RemoteDNS(msg)
					}
				}
			}
			return res, err
		}
	}
}

// auditInit records the client's name and version as one session_init event, from the first request
// that identifies the client (initialize, or the per-request metadata of newer protocol versions).
func auditInit(al *audit.Logger) mcp.Middleware {
	var done atomic.Bool
	return func(next mcp.MethodHandler) mcp.MethodHandler {
		return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
			res, err := next(ctx, method, req)
			if err == nil && !done.Load() {
				if r, ok := req.(interface{ ClientInfo() *mcp.Implementation }); ok {
					if ci := r.ClientInfo(); ci != nil && done.CompareAndSwap(false, true) {
						al.Event("session_init", "client_name", ci.Name, "client_version", ci.Version)
					}
				}
			}
			return res, err
		}
	}
}

// startupInit runs --init-command in the background once the client has reached the server over
// the MCP connection, so that the first responses are never delayed by it. The trigger is the first
// request the session receives, other than a notification (initialize, or any other request under
// protocol versions without a handshake; see middleware), not the "initialized" notification, which
// newer protocol versions do not send. Its lifetime is the server's, not that of any request: the
// process is stopped, and its capture directory removed, by stop.
type startupInit struct {
	d      *tools.Deps
	enable bool

	mu      sync.Mutex
	started bool
	closed  bool
	cancel  context.CancelFunc
	ctx     context.Context
	done    sync.WaitGroup
}

func newStartupInit(cfg config.Config, d *tools.Deps) *startupInit {
	ctx, cancel := context.WithCancel(context.Background())
	s := &startupInit{d: d, enable: cfg.InitCommand != "", ctx: ctx, cancel: cancel}
	if s.enable {
		// Pending from the start, so that tools which wait for it cannot run before it begins.
		d.SessionEnv.BeginStartup()
	}
	return s
}

// middleware starts the initialization on the first request. An initialize request is answered
// first; any other request starts it before being handled, so a waiting tool sees it pending.
func (s *startupInit) middleware(next mcp.MethodHandler) mcp.MethodHandler {
	return func(ctx context.Context, method string, req mcp.Request) (mcp.Result, error) {
		if method == "initialize" {
			res, err := next(ctx, method, req)
			s.start()
			return res, err
		}
		if !strings.HasPrefix(method, "notifications/") {
			s.start()
		}
		return next(ctx, method, req)
	}
}

// start begins the initialization. It runs at most once per server.
func (s *startupInit) start() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.enable || s.started || s.closed {
		return
	}
	s.started = true
	s.done.Add(1)
	go func() {
		defer s.done.Done()
		s.d.RunStartupInit(s.ctx)
	}()
}

// stop cancels a running initialization and waits until its process tree and temporary files are gone.
func (s *startupInit) stop() {
	s.mu.Lock()
	s.closed = true
	s.mu.Unlock()
	s.cancel()
	s.done.Wait()
}
