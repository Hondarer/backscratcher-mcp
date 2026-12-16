package tools

import (
	"context"
	"reflect"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/jobs"
)

// LoggerName is the logger of the log messages the server sends with notifications/message.
const LoggerName = "backscratcher"

// logInterval is the shortest time between two messages of one kind of event.
const logInterval = 10 * time.Second

// Kinds of events the server reports in log messages (the event field of the data).
const (
	EventPolicyDenied   = "policy_denied"
	EventOutputLimit    = "output_limit"
	EventRedaction      = "redaction"
	EventRemoteDNS      = "remote_dns"
	EventJobAbnormalEnd = "job_abnormal_end"
)

// logEvent is one event to report.
type logEvent struct {
	kind    string
	level   mcp.LoggingLevel
	tool    string
	message string
}

// Notifier sends the server's log messages (notifications/message) for events a client may want to
// know about: a policy denial, the output limit, redaction, remote-dns trouble and a job that ended
// abnormally. The SDK sends nothing to a session before the client sets a level with
// logging/setLevel, and filters by that level after. At most one message of each kind is sent per
// logInterval, so that a repeating event does not flood the client. The values are redacted.
// A nil *Notifier sends nothing.
type Notifier struct {
	redact  func(string) string
	server  atomic.Pointer[mcp.Server]
	closed  atomic.Bool
	enabled atomic.Bool      // a client has set a log level
	now     func() time.Time // replaces time.Now in tests
	mu      sync.Mutex
	last    map[string]time.Time
	pending sync.WaitGroup // messages being sent outside a request
}

// NewNotifier returns a Notifier that applies redact to the text it sends.
func NewNotifier(redact func(string) string) *Notifier {
	return &Notifier{redact: redact, last: map[string]time.Time{}}
}

// SetServer names the server whose sessions get the messages of events outside a request.
func (n *Notifier) SetServer(s *mcp.Server) {
	if n != nil {
		n.server.Store(s)
	}
}

// Close stops sending (the session is ending, so the stop of jobs is not an event) and waits for
// the messages in flight.
func (n *Notifier) Close() {
	if n != nil {
		n.mu.Lock()
		n.closed.Store(true)
		n.mu.Unlock()
		n.pending.Wait()
	}
}

// LevelSet tells the Notifier that a client has set a log level (logging/setLevel). Before that the
// SDK drops the messages, so they do not use up the interval of their kind.
func (n *Notifier) LevelSet() {
	if n != nil {
		n.enabled.Store(true)
	}
}

// allow reports whether a message of this kind may be sent now, and counts it as sent.
func (n *Notifier) allow(kind string) bool {
	if !n.enabled.Load() {
		return true
	}
	now := time.Now()
	if n.now != nil {
		now = n.now()
	}
	n.mu.Lock()
	defer n.mu.Unlock()
	if t, ok := n.last[kind]; ok && now.Sub(t) < logInterval {
		return false
	}
	n.last[kind] = now
	return true
}

func (n *Notifier) params(ev logEvent) *mcp.LoggingMessageParams {
	mask := func(s string) string { return s }
	if n.redact != nil {
		mask = n.redact
	}
	return &mcp.LoggingMessageParams{
		Level:  ev.level,
		Logger: LoggerName,
		Data:   map[string]any{"event": ev.kind, "tool": ev.tool, "message": mask(ev.message)},
	}
}

// inRequest reports an event that happened while serving a request to the session of that request.
// A request that names a log level in its _meta (protocol 2026-07-28 and later) is answered at that
// level, as the SDK does. Otherwise the level the client set with logging/setLevel applies, which is
// also what a bridge sets on the target for the agents it serves.
func (n *Notifier) inRequest(ctx context.Context, ss *mcp.ServerSession, meta mcp.Meta, ev logEvent) {
	if n == nil || ss == nil || n.closed.Load() {
		return
	}
	if level, _ := meta[mcp.MetaKeyLogLevel].(string); level == "" {
		// Without a level of its own the request context would suppress the message.
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(context.WithoutCancel(withoutValues{ctx}), 5*time.Second)
		defer cancel()
	}
	if !n.allow(ev.kind) {
		return
	}
	_ = ss.Log(ctx, n.params(ev))
}

// withoutValues is a context that keeps nothing of its parent but its cancellation, so that
// ServerSession.Log reads the level of the session instead of that of the request.
type withoutValues struct{ context.Context }

func (withoutValues) Value(any) any { return nil }

// broadcast reports an event outside any request to every session of the server.
func (n *Notifier) broadcast(ev logEvent) {
	if n == nil || n.closed.Load() {
		return
	}
	srv := n.server.Load()
	if srv == nil || !n.allow(ev.kind) {
		return
	}
	p := n.params(ev)
	for ss := range srv.Sessions() {
		// Added under mu, so that Close, once it has set closed, waits for every message started.
		n.mu.Lock()
		if n.closed.Load() {
			n.mu.Unlock()
			return
		}
		n.pending.Add(1)
		n.mu.Unlock()
		go func() {
			defer n.pending.Done()
			ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = ss.Log(ctx, p)
		}()
	}
}

// RemoteDNS reports trouble with remote-dns (the adapter is unusable, a relayed lookup failed).
func (n *Notifier) RemoteDNS(message string) {
	n.broadcast(logEvent{kind: EventRemoteDNS, level: "warning", message: message})
}

// JobEnded reports a job that ended abnormally: a non-zero exit code, a signal, or a stop by a limit.
func (n *Notifier) JobEnded(st jobs.Status) {
	var msg string
	switch {
	case st.TimedOut:
		msg = "stopped by its timeout"
	case st.Signal != "":
		msg = "stopped by signal " + st.Signal
	case st.ExitCode != nil && *st.ExitCode != 0:
		msg = "exited with code " + itoa(*st.ExitCode)
	default:
		return
	}
	n.broadcast(logEvent{kind: EventJobAbnormalEnd, level: "warning", tool: "job_start", message: "job " + st.ID + " (" + st.Command + ") " + msg})
}

func itoa(i int) string { return strconv.Itoa(i) }

// truncatedResult reports whether a tool output says that it was cut (a Truncated field that is true).
func truncatedResult(out any) bool {
	v := reflect.ValueOf(out)
	for v.IsValid() && (v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface) {
		if v.IsNil() {
			return false
		}
		v = v.Elem()
	}
	if !v.IsValid() || v.Kind() != reflect.Struct {
		return false
	}
	f := v.FieldByName("Truncated")
	return f.IsValid() && f.Kind() == reflect.Bool && f.Bool()
}
