package session

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/bridge"
	"github.com/hondarer/backscratcher-mcp/internal/version"
)

// serveOptions configures serve.
type serveOptions struct {
	Name    string
	Bridge  bridge.Options
	Remote  mcp.Transport // starts or reaches backscratcher on the target
	Mode    string        // foreground or detached, for State
	Confirm *prompter     // nil: a detached session holds the question for session approve, any other refuses
	// ApproveTimeout is how long a detached session holds a question; 0 means 5 minutes.
	ApproveTimeout time.Duration
	Idle           time.Duration // 0 keeps the session without clients
	Connect        time.Duration // limit for connecting to the target; 0 is none
	Log            io.Writer     // diagnostics and the ready line
	Verbose        bool          // also log the use of the kept tools/list result to Log
}

// server is a running session.
type server struct {
	opt      serveOptions
	ln       net.Listener
	ready    chan struct{}
	approver *approver          // set for a detached session without a prompter
	relay    *bridge.Relay      // set before ready is closed
	done     chan string        // receives the reason the session should end
	stop     context.CancelFunc // cancels the session, also while it connects
	idle     *time.Timer

	mu    sync.Mutex
	state State
}

// serve runs a session until ctx ends, a client asks it to stop, it stays idle, or the target
// disconnects. Only a target disconnect returns an error.
func serve(ctx context.Context, opt serveOptions) error {
	sock, statePath, logPath, err := paths(opt.Name)
	if err != nil {
		return err
	}
	lock, err := lockSession(filepath.Join(filepath.Dir(sock), opt.Name+".lock"))
	if errors.Is(err, errLocked) {
		return fmt.Errorf("session %q is already running; stop it with: backscratcher session stop --session %s", opt.Name, opt.Name)
	}
	if err != nil {
		return err
	}
	defer lock.Close()
	// A socket left by a session that ended abruptly no longer accepts connections.
	if err := os.Remove(sock); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	ln, err := net.Listen("unix", sock)
	if err != nil {
		return fmt.Errorf("listen on %s: %w", sock, err)
	}
	s := &server{opt: opt, ln: ln, ready: make(chan struct{}), done: make(chan string, 1)}
	s.state = State{
		Name: opt.Name, State: "connecting", PID: os.Getpid(), Started: time.Now().UTC().Truncate(time.Second),
		Mode: opt.Mode, Confirm: "refuse", Version: version.Version, Command: opt.Bridge.Command, Socket: sock,
	}
	switch {
	case opt.Confirm != nil:
		s.state.Confirm = "terminal"
	case opt.Mode == "detached":
		s.approver = newApprover(opt.ApproveTimeout)
		s.state.Confirm = "approve"
	}
	if opt.Idle > 0 {
		s.state.IdleTimeout = opt.Idle.String()
	}
	if opt.Mode == "detached" {
		// A foreground session writes to the terminal and has no log file.
		s.state.Log = logPath
		if abs, err := filepath.Abs(logPath); err == nil {
			s.state.Log = abs
		}
	}
	// Remove the files before closing, so that they are gone once the socket stops accepting
	// connections (session stop waits for that). The listener does not unlink on close: by then
	// a new session with the same name may own the path.
	if ul, ok := ln.(*net.UnixListener); ok {
		ul.SetUnlinkOnClose(false)
	}
	defer func() {
		_ = os.Remove(statePath)
		removed := os.Remove(sock) == nil
		ln.Close()
		if !removed {
			_ = os.Remove(sock)
		}
	}()
	s.writeState(statePath)

	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s.stop = cancel
	go s.accept(ctx)

	local := bridge.Local{Confirm: refuseConfirm, Reconnecting: func(reconnecting bool, recovery string) {
		// session status shows reconnecting while the connection to the target is re-established.
		s.mu.Lock()
		if reconnecting {
			s.state.State = "reconnecting"
		} else {
			s.state.State = "ready"
			s.state.EnvironmentRecovery = recovery
		}
		s.mu.Unlock()
		s.writeState(statePath)
	}}
	if opt.Verbose {
		local.Verbose = func(msg string) { fmt.Fprintf(opt.Log, "backscratcher: session %q: %s\n", opt.Name, msg) }
	}
	switch {
	case opt.Confirm != nil:
		local.Confirm = opt.Confirm.confirm
	case s.approver != nil:
		local.Confirm = s.approver.confirm
	}
	var timedOut atomic.Bool
	var limit *time.Timer
	if opt.Connect > 0 {
		limit = time.AfterFunc(opt.Connect, func() { timedOut.Store(true); cancel() })
		defer limit.Stop()
	}
	// connectFailure reports a stop requested while connecting, or the connect timeout.
	// err is nil when the target has answered but the timer has already fired (Stop
	// returned false). The callback may not have stored timedOut yet; the session still
	// ends with the timeout. A stop already queued in s.done still wins over it.
	connectFailure := func(err error) error {
		select {
		case reason := <-s.done:
			fmt.Fprintf(opt.Log, "backscratcher: session %q stopped while connecting: %s\n", opt.Name, reason)
			return nil
		default:
		}
		if err == nil || timedOut.Load() {
			return fmt.Errorf("session %q did not connect within %s", opt.Name, opt.Connect)
		}
		return err
	}
	relay, err := bridge.Open(ctx, opt.Bridge, opt.Remote, local)
	if err != nil {
		return connectFailure(err)
	}
	defer relay.Close()
	s.relay = relay
	// Under the lock, so that no one sees the state ready before clients are accepted, and clients
	// that arrive at once are counted only after the idle timer exists. The connect timer stops
	// here: it applies only while the session is connecting.
	s.mu.Lock()
	if limit != nil && !limit.Stop() {
		s.mu.Unlock()
		return connectFailure(nil)
	}
	s.state.State, s.state.RemoteVersion = "ready", relay.RemoteVersion()
	if opt.Idle > 0 {
		// Clients are counted only after the session is ready, so none is connected yet.
		s.idle = time.AfterFunc(opt.Idle, func() { s.end("no client for " + opt.Idle.String()) })
	}
	close(s.ready)
	s.mu.Unlock()
	s.writeState(statePath)
	fmt.Fprintf(opt.Log, "backscratcher: session %q is ready (target backscratcher %s). Use backscratcher call and backscratcher tools; stop it with: backscratcher session stop --session %s\n", opt.Name, relay.RemoteVersion(), opt.Name)

	remote := make(chan error, 1)
	go func() { remote <- relay.Wait() }()
	select {
	case <-ctx.Done():
		fmt.Fprintf(opt.Log, "backscratcher: session %q stopped\n", opt.Name)
		return nil
	case reason := <-s.done:
		fmt.Fprintf(opt.Log, "backscratcher: session %q stopped: %s\n", opt.Name, reason)
		return nil
	case err := <-remote:
		// The target went away: the error carries bridge.ErrDisconnected for exit status 4.
		switch {
		case err == nil:
			err = bridge.ErrDisconnected
		case !errors.Is(err, bridge.ErrDisconnected):
			err = fmt.Errorf("%w: %w", bridge.ErrDisconnected, err)
		}
		return fmt.Errorf("session %q ended: %w", opt.Name, err)
	}
}

// errConnecting is the JSON-RPC error code for a client of a session that is still connecting.
const errConnecting = -32002

// errLocked reports that another process holds the lock of a session.
var errLocked = errors.New("locked")

// lockSession opens the lock file of a session and locks it exclusively for as long as the
// session runs. The OS releases the lock when the process ends, however it ends, so the file is
// never removed.
func lockSession(path string) (*os.File, error) {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return nil, err
	}
	if err := lockExclusive(f); err != nil {
		f.Close()
		return nil, err
	}
	return f, nil
}

// refuseConfirm answers confirmation requests in a foreground session without a terminal.
func refuseConfirm(context.Context, *mcp.ElicitParams) (*mcp.ElicitResult, error) {
	return nil, errors.New("this tool needs the user's confirmation, but this session cannot ask: it was started in the foreground without a terminal. Ask the user to run backscratcher session start in a terminal, where the session asks them, or with --detach and answer with backscratcher session approve")
}

// end asks the session to end. A session that is still connecting is cancelled, so that it stops
// waiting for the target.
func (s *server) end(reason string) {
	select {
	case s.done <- reason:
	default:
	}
	select {
	case <-s.ready:
	default:
		s.stop()
	}
}

func (s *server) writeState(path string) {
	s.mu.Lock()
	b, _ := json.MarshalIndent(s.state, "", "  ")
	s.mu.Unlock()
	tmp := path + ".tmp"
	if os.WriteFile(tmp, append(b, '\n'), 0600) == nil {
		_ = os.Rename(tmp, path)
	}
}

// clients adjusts the number of connected MCP clients and the idle timer.
func (s *server) clients(delta int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.state.Clients += delta
	if s.idle == nil {
		return
	}
	if s.state.Clients == 0 {
		s.idle.Reset(s.opt.Idle)
	} else {
		s.idle.Stop()
	}
}

func (s *server) accept(ctx context.Context) {
	for {
		conn, err := s.ln.Accept()
		if err != nil {
			return
		}
		go s.handle(ctx, conn)
	}
}

// handle serves one connection: a control request or an MCP session.
func (s *server) handle(ctx context.Context, conn net.Conn) {
	defer conn.Close()
	br := bufio.NewReader(conn)
	first, err := br.ReadBytes('\n')
	if err != nil {
		return
	}
	var req map[string]any
	if json.Unmarshal(first, &req) == nil {
		if op, ok := req[controlKey].(string); ok {
			if op == "approve" {
				s.approve(ctx, conn, br)
				return
			}
			s.control(conn, op)
			return
		}
	}
	select {
	case <-s.ready:
	default:
		s.refuseConnecting(conn, first, br)
		return
	}
	s.clients(1)
	defer s.clients(-1)
	t := &mcp.IOTransport{Reader: readCloser{io.MultiReader(bytes.NewReader(first), br), conn}, Writer: conn}
	ss, err := s.relay.Connect(ctx, t)
	if err != nil {
		return
	}
	_ = ss.Wait()
}

// refuseConnecting answers every request of an MCP client of a session that is still connecting
// with an error, instead of letting the client wait until the target answers. Clients may try more
// than one request (server/discover, then initialize) before they give up and close.
func (s *server) refuseConnecting(conn net.Conn, first []byte, br *bufio.Reader) {
	_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
	for line := first; ; {
		var req struct {
			ID json.RawMessage `json:"id"`
		}
		if json.Unmarshal(line, &req) == nil && len(req.ID) > 0 {
			_ = writeJSONLine(conn, map[string]any{"jsonrpc": "2.0", "id": req.ID, "error": map[string]any{
				"code":    errConnecting,
				"message": fmt.Sprintf("session %q is connecting to the target; retry when backscratcher session status shows ready", s.opt.Name),
			}})
		}
		var err error
		if line, err = br.ReadBytes('\n'); err != nil {
			return
		}
	}
}

// approve serves the connection of backscratcher session approve.
func (s *server) approve(ctx context.Context, conn net.Conn, br *bufio.Reader) {
	if s.approver == nil {
		_ = writeJSONLine(conn, map[string]string{"error": fmt.Sprintf("session %q does not hold confirmation questions: only a session started with --detach does (a foreground session asks in its own terminal)", s.opt.Name)})
		return
	}
	s.approver.serve(ctx, conn, br)
}

func (s *server) control(conn net.Conn, op string) {
	switch op {
	case "status":
		s.mu.Lock()
		st := s.state
		if st.State != "connecting" && s.relay != nil {
			// The totals are live, so they are read here and not kept in the state file.
			if c, ok := s.relay.Compression(); ok {
				st.Compression = &c
			}
		}
		s.mu.Unlock()
		_ = writeJSONLine(conn, st)
	case "stop":
		_ = writeJSONLine(conn, map[string]string{"state": "stopping"})
		s.end("stop requested")
	default:
		_ = writeJSONLine(conn, map[string]string{"error": fmt.Sprintf("unknown session control request %q", op)})
	}
}

type readCloser struct {
	io.Reader
	io.Closer
}
