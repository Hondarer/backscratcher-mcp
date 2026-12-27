package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"regexp"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// Waits between reconnect attempts: the first, doubled after each failed attempt up to the longest.
// Tests shorten them.
var (
	reconnectFirstWait = time.Second
	reconnectLongest   = 30 * time.Second
	reconnectSleep     = sleep
)

// errReconnecting is the error of a call made while the connection to the target is being
// re-established. The call is not waited for; the agent retries it.
var errReconnecting = failure.Temporary(failure.Reconnecting).Wrap(errors.New("target disconnected; reconnecting (the connection to the target was lost and is being re-established; retry shortly; jobs that were running on the target do not survive a reconnect)"))

// jobHint is added to the error of a job that is not found once the connection has been
// re-established: its process on the target ended with the old connection.
const jobHint = " (the job may have ended because the connection to the target was lost and re-established; jobs on the target do not survive a reconnect)"

var jobNotFound = regexp.MustCompile(`job "[^"]*" not found`)

// fatalReconnect is a failure that retrying does not cure: the target is not what the session was
// built for.
type fatalReconnect struct{ error }

func (e fatalReconnect) Unwrap() error { return e.error }

// reconnector re-establishes the connection to the target after a loss (--reconnect).
//
// What returns after a reconnect: the tool list and version are checked against those of the old
// connection (the registered tools stay as they are); the channel is negotiated again, which
// attaches remote-dns and the proxy again (their rules live on this side) and listens on the target
// for the remote forwards again; the last successful env_init is called again with the same
// arguments. Jobs started on the target (with job_start) and the session environment of
// anything but env_init do not return.
type reconnector struct {
	r            *Relay
	opt          Options
	wrap         func(mcp.Transport) mcp.Transport
	transferConn *atomic.Pointer[channel.Conn]
	tools        string // the tool list of the first connection, as JSON
	version      string
	// firstWait, longest and sleep are the package's values when the relay opened.
	firstWait, longest time.Duration
	sleep              func(context.Context, time.Duration) bool

	reconnecting atomic.Bool
	reconnects   atomic.Int64 // completed reconnects

	mu  sync.Mutex          // guards version and env
	env *mcp.CallToolParams // the last successful env_init

	done chan struct{}
	err  error // why the relay ended; set before done is closed
}

func newReconnector(r *Relay, opt Options, wrap func(mcp.Transport) mcp.Transport, transferConn *atomic.Pointer[channel.Conn], tools []*mcp.Tool, version string) *reconnector {
	sig, _ := toolsSignature(tools)
	return &reconnector{r: r, opt: opt, wrap: wrap, transferConn: transferConn, tools: sig, version: version, firstWait: reconnectFirstWait, longest: reconnectLongest, sleep: reconnectSleep, done: make(chan struct{})}
}

// toolsSignature describes a tool list in a form that compares equal for equal lists.
func toolsSignature(tools []*mcp.Tool) (string, error) {
	b, err := json.Marshal(tools)
	return string(b), err
}

func (rc *reconnector) active() bool { return rc.reconnecting.Load() }

// wait waits until reconnecting is given up or the relay is closed.
func (rc *reconnector) wait() error {
	<-rc.done
	return rc.err
}

func (rc *reconnector) finish(err error) {
	rc.err = err
	close(rc.done)
}

// run watches the connection and replaces it when it is lost, until it gives up or ctx ends.
func (rc *reconnector) run(ctx context.Context) {
	for {
		cs := rc.r.cs.Load()
		lost := cs.Wait()
		if lost == nil || errors.Is(lost, io.EOF) {
			lost = ErrDisconnected
		}
		if ctx.Err() != nil {
			rc.finish(ErrDisconnected)
			return
		}
		if err := rc.recover(ctx, cs, lost); err != nil {
			rc.finish(err)
			return
		}
	}
}

// recover re-establishes the connection that cs had, lost for the reason lost. It returns an error when
// it gives up or ctx ends.
func (rc *reconnector) recover(ctx context.Context, old *mcp.ClientSession, lost error) error {
	r := rc.r
	began := time.Now()
	deadline := began.Add(rc.opt.ReconnectTimeout)
	rc.reconnecting.Store(true)
	if r.local.Reconnecting != nil {
		r.local.Reconnecting(true, "")
	}
	r.mu.Lock()
	r.lost = true
	at := r.connAt
	r.mu.Unlock()
	r.record("disconnect", nil, at, lost, map[string]any{"reason": "lost"})
	rc.warn(fmt.Sprintf("connection to the target lost (%v); reconnecting for up to %s", lost, rc.opt.ReconnectTimeout))
	go old.Close() // reaps the old command; closing waits for it

	wait := rc.firstWait
	for attempt := 1; ; attempt++ {
		remaining := time.Until(deadline)
		if remaining <= 0 {
			return rc.giveUp(began, attempt-1, errors.New("--reconnect-timeout passed"))
		}
		if !rc.sleep(ctx, min(wait, remaining)) {
			return ErrDisconnected
		}
		// The connection lives as long as the context it is made with, so a context that ends with the
		// attempt cannot be used. A timer cancels the attempt at the deadline instead.
		actx, cancel := context.WithCancel(ctx)
		timer := time.AfterFunc(time.Until(deadline), cancel)
		recovery := envRecovery{state: "not_needed"}
		cs, applied, err := rc.attempt(actx, &recovery)
		if err != nil || !timer.Stop() {
			cancel()
			if err == nil {
				cs.Close()
				err = errors.New("--reconnect-timeout passed")
			}
		}
		if err == nil {
			rc.r.cs.Store(cs)
			rc.r.dropTools("reconnected")
			if ctx.Err() != nil {
				cs.Close()
				return ErrDisconnected
			}
			r.mu.Lock()
			r.lost, r.connAt = false, time.Now()
			r.mu.Unlock()
			rc.reconnects.Add(1)
			rc.reconnecting.Store(false)
			if r.local.Reconnecting != nil {
				r.local.Reconnecting(false, recovery.state)
			}
			result := map[string]any{"reapplied": applied, "environment_recovery": recovery.state}
			if recovery.reason != "" {
				result["environment_recovery_reason"] = recovery.reason
			}
			r.record("reconnect", map[string]any{"attempts": attempt}, began, nil, result)
			if recovery.state == "failed" {
				rc.warn(fmt.Sprintf("env_init was not applied after reconnecting (%s); check the environment before running commands", recovery.reason))
			}
			rc.warn(fmt.Sprintf("reconnected to the target after %s (%d attempt(s)); jobs that were running on the target do not survive", time.Since(began).Round(time.Millisecond), attempt))
			return nil
		}
		var fatal fatalReconnect
		if errors.As(err, &fatal) {
			return rc.giveUp(began, attempt, err)
		}
		if ctx.Err() != nil {
			return ErrDisconnected
		}
		log.Printf("bridge: reconnect attempt %d failed: %v", attempt, err)
		wait = min(wait*2, rc.longest)
	}
}

func (rc *reconnector) giveUp(began time.Time, attempts int, why error) error {
	err := fmt.Errorf("%w: reconnecting failed after %s: %v", ErrDisconnected, time.Since(began).Round(time.Millisecond), why)
	rc.r.record("reconnect", map[string]any{"attempts": attempts}, began, why, nil)
	rc.warn("reconnecting to the target failed: " + why.Error())
	return err
}

// attempt starts COMMAND again and applies the state in this order: the version and tool list are
// compared with the old ones; remote-dns, the proxy rules and the remote forwards, which the
// channel negotiation attaches and listens again (the manager skips a forward that cannot listen
// and reports it); the transfers move to the new channel; the last successful env_init is called
// again. applied names what was re-applied, in that order.
func (rc *reconnector) attempt(ctx context.Context, recovery *envRecovery) (*mcp.ClientSession, []string, error) {
	r := rc.r
	redial := rc.opt.Redial
	if redial == nil {
		command := rc.opt.Command
		redial = func() mcp.Transport { return commandTransport(command, true) }
	}
	cs, err := r.newRemoteClient().Connect(ctx, rc.wrap(redial()), nil)
	if err != nil {
		return nil, nil, fmt.Errorf("connect to remote backscratcher: %w", err)
	}
	ok := false
	defer func() {
		if !ok {
			cs.Close()
		}
	}()

	rc.mu.Lock()
	want := rc.version
	rc.mu.Unlock()
	if got := remoteVersion(cs.InitializeResult()); got != want {
		return nil, nil, fatalReconnect{fmt.Errorf("the target now runs version %s, not %s", got, want)}
	}
	var tools []*mcp.Tool
	for tool, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return nil, nil, fmt.Errorf("list remote tools: %w", err)
		}
		tools = append(tools, tool)
	}
	// The new target starts without a log level, so it sends no log messages until it is set.
	setTargetLogLevel(ctx, cs)
	if sig, err := toolsSignature(tools); err != nil || sig != rc.tools {
		return nil, nil, fatalReconnect{errors.New("the target's tool list changed (its options differ from before)")}
	}
	applied := []string{"version", "tools"}
	if r.dns != nil {
		applied = append(applied, "remote-dns")
	}
	if r.opt.Proxy {
		applied = append(applied, "proxy")
	}
	if r.forwards.Enabled() {
		applied = append(applied, "forward")
	}
	if r.xfer != nil {
		if err := r.xfer.rebind(rc.transferConn.Load()); err != nil {
			return nil, nil, fatalReconnect{err}
		}
		applied = append(applied, "transfer")
	}
	rc.mu.Lock()
	env := rc.env
	rc.mu.Unlock()
	if env != nil {
		// A failure is reported and does not end the reconnect: the session works without it.
		res, err := cs.CallTool(ctx, env)
		if err != nil {
			if cs.Ping(ctx, &mcp.PingParams{}) != nil {
				return nil, nil, errors.New("lost connection during environment recovery")
			}
		}
		if err != nil || !envApplied(res) {
			*recovery = envRecovery{"failed", envFailure(res, err)}
		} else {
			recovery.state = "applied"
			applied = append(applied, "env_init")
		}
	}
	ok = true
	return cs, applied, nil
}

// envRecovery is what became of the saved env_init on a new connection.
type envRecovery struct{ state, reason string }

// envFailure names why env_init was not applied by its exit code or the kind of the failure only: the
// output and the error text can hold values of the environment or the setup command.
func envFailure(res *mcp.CallToolResult, err error) string {
	switch {
	case err != nil:
		return failure.Cause(err).Code
	case res == nil:
		return failure.Unknown
	case res.IsError:
		return failure.Result(res).Code
	}
	m, _ := res.StructuredContent.(map[string]any)
	// Only the values that env_init defines are copied from the target.
	switch reason, _ := m["reason"].(string); reason {
	case "exit_code":
		// A client may decode numbers as json.Number or float64.
		if code, err := strconv.Atoi(fmt.Sprint(m["exit_code"])); err == nil {
			return fmt.Sprintf("exit code %d", code)
		}
	case "timed_out", "cancelled", "capture_failed":
		return reason
	}
	return "not confirmed by the target"
}

// after post-processes the outcome of a call that went to the target: it remembers env_init, turns
// the failure of a connection that was just lost into the reconnecting error, and says in the error
// of a missing job that it may be gone with the connection.
func (rc *reconnector) after(ctx context.Context, p *mcp.CallToolParams, res *mcp.CallToolResult, err error) (*mcp.CallToolResult, error) {
	if err != nil {
		if ctx.Err() == nil && (rc.active() || errors.Is(err, mcp.ErrConnectionClosed)) {
			return nil, failure.Uncertain(failure.Reconnecting).Wrap(errReconnecting)
		}
		if rc.reconnects.Load() > 0 && jobNotFound.MatchString(err.Error()) {
			return nil, fmt.Errorf("%w%s", err, jobHint)
		}
		return res, err
	}
	if res == nil {
		return res, err
	}
	switch {
	case p.Name == "env_init" && !res.IsError && envApplied(res):
		rc.mu.Lock()
		rc.env = &mcp.CallToolParams{Name: p.Name, Arguments: p.Arguments}
		rc.mu.Unlock()
	case p.Name == "env_clear" && !res.IsError:
		rc.mu.Lock()
		rc.env = nil
		rc.mu.Unlock()
	case res.IsError && rc.reconnects.Load() > 0:
		for _, c := range res.Content {
			if t, ok := c.(*mcp.TextContent); ok && jobNotFound.MatchString(t.Text) {
				t.Text += jobHint
			}
		}
	}
	return res, nil
}

// envApplied reports whether an env_init result says the session environment was applied.
func envApplied(res *mcp.CallToolResult) bool {
	if res == nil || res.IsError {
		return false
	}
	m, ok := res.StructuredContent.(map[string]any)
	if !ok {
		return false
	}
	applied, _ := m["applied"].(bool)
	return applied
}

// warn records a reconnect event in the log (standard error) and tells the local clients with a
// warning message.
func (rc *reconnector) warn(msg string) {
	log.Printf("bridge: %s", msg)
	r := rc.r
	r.mu.Lock()
	sessions := make([]*mcp.ServerSession, 0, len(r.sessions))
	for ss := range r.sessions {
		sessions = append(sessions, ss)
	}
	r.mu.Unlock()
	for _, ss := range sessions {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		_ = ss.Log(ctx, &mcp.LoggingMessageParams{Level: "warning", Logger: "backscratcher", Data: msg})
		cancel()
	}
}

// sleep waits for d and reports false when ctx ended first.
func sleep(ctx context.Context, d time.Duration) bool {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
		return true
	case <-ctx.Done():
		return false
	}
}
