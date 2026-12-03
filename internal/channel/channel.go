// Package channel multiplexes TCP-like streams beside MCP on the bridge's SSH stdio session.
//
// Peers exchange remote-hands/channel/* JSON-RPC notifications that never reach the SDK.
// Negotiation runs before MCP initialization: the bridge sends hello with the features it
// requests, the target answers hello with the features it permits, the bridge may then set
// up persistent remote forwards with listen/listen_result, and both sides exchange ready.
// A requested feature the target does not permit, or an HTTP proxy enabled on one side only,
// fails both peers at startup.
//
// Either side may open streams. The bridge numbers its streams with odd IDs and the target
// with even IDs, so concurrent opens never collide. The target can only ask the bridge to dial
// remote forwards the bridge registered with listen; it never names a destination itself.
//
// The features built on the channel (package clientproxy and package forward) share its helpers:
// Incoming.Answer and Relay connect and relay streams, Describe maps failure codes to the
// results and fixed reasons they record, and History, Peer and Recent back their status tools.
package channel

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type packet struct {
	msg  jsonrpc.Message
	done chan error
}

// Conn is a negotiated channel; it implements mcp.Connection for the SDK.
type Conn struct {
	base       mcp.Connection
	ctx        context.Context
	cancel     context.CancelFunc
	opt        Options
	bridge     bool
	features   map[string]bool
	high, data chan packet
	messages   chan jsonrpc.Message
	ready      chan struct{}
	readyOnce  sync.Once
	mu         sync.Mutex
	openMu     sync.Mutex
	streams    map[uint64]*stream
	opened     uint64 // own streams opened; guarded by openMu
	lastOwn    atomic.Uint64
	lastPeer   uint64 // reader only
	once       sync.Once

	// Bridge: remote forwards announced with listen (true while listening), pending results, and
	// listens cancelled before their result arrived (the late result is dropped).
	// Target: active listeners. Both: the last forward ID seen, which must increase.
	fwMu        sync.Mutex
	forwards    map[uint64]bool
	listens     map[uint64]chan Frame
	abandoned   map[uint64]bool
	lastForward uint64

	// Control frames waiting for the writer (see emit) and the streams with window credit to return
	// (see grant). wake tells the writer that one of them grew.
	ctlMu   sync.Mutex
	ctl     []jsonrpc.Message
	windows map[uint64]*stream
	wake    chan struct{}
}

func newConn(ctx context.Context, base mcp.Connection, opt Options, bridge bool) *Conn {
	ctx, cancel := context.WithCancel(ctx)
	return &Conn{base: base, ctx: ctx, cancel: cancel, opt: opt, bridge: bridge, high: make(chan packet, 32), data: make(chan packet, 128), messages: make(chan jsonrpc.Message, 16), ready: make(chan struct{}), streams: map[uint64]*stream{}, forwards: map[uint64]bool{}, listens: map[uint64]chan Frame{}, abandoned: map[uint64]bool{}, windows: map[uint64]*stream{}, wake: make(chan struct{}, 1)}
}

func (c *Conn) start() *Conn {
	go func() { <-c.ctx.Done(); c.Close() }()
	for _, fn := range c.opt.attach {
		fn(c)
	}
	return c
}

// Has reports whether a feature was negotiated.
func (c *Conn) Has(feature string) bool { return c.features[feature] }

// Done is closed when the session ends.
func (c *Conn) Done() <-chan struct{} { return c.ctx.Done() }

// Active returns the number of open streams.
func (c *Conn) Active() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return len(c.streams)
}

func (c *Conn) isReady() bool {
	select {
	case <-c.ready:
		return true
	default:
		return false
	}
}

func (c *Conn) send(kind string, f Frame) error {
	return c.queue(notification(kind, f), kind == "data")
}
func (c *Conn) queue(msg jsonrpc.Message, data bool) error {
	return c.queueContext(c.ctx, msg, data)
}
func (c *Conn) queueContext(ctx context.Context, msg jsonrpc.Message, data bool) error {
	p := packet{msg: msg, done: make(chan error, 1)}
	q := c.high
	if data {
		q = c.data
	}
	select {
	case q <- p:
	case <-ctx.Done():
		return ctx.Err()
	case <-c.ctx.Done():
		return io.ErrClosedPipe
	}
	select {
	case err := <-p.done:
		return err
	case <-ctx.Done():
		return ctx.Err()
	case <-c.ctx.Done():
		return io.ErrClosedPipe
	}
}

// writer sends, in this order of priority: control frames (emit), the high queue (MCP messages and
// frames sent with send), window updates (grant) and stream data. Window updates come after the high
// queue because receiving streams produce them all the time and would otherwise starve it.
func (c *Conn) writer() {
	defer c.Close()
	for {
		msg := c.nextControl()
		if msg == nil {
			select {
			case p := <-c.high:
				err := c.write(p.msg)
				p.done <- err
				if err != nil {
					return
				}
				continue
			default:
			}
			msg = c.nextWindow()
		}
		if msg != nil {
			if c.write(msg) != nil {
				return
			}
			continue
		}
		// Nothing of higher priority waits: send data, or wait for anything to send.
		var p packet
		select {
		case <-c.ctx.Done():
			return
		case <-c.wake:
			continue
		case p = <-c.high:
		case p = <-c.data:
		}
		err := c.write(p.msg)
		p.done <- err
		if err != nil {
			return
		}
	}
}

// write sends one message, closing the session if the peer does not take it within 30 seconds.
func (c *Conn) write(msg jsonrpc.Message) error {
	timer := time.AfterFunc(30*time.Second, func() { c.Close() })
	err := c.base.Write(c.ctx, msg)
	timer.Stop()
	return err
}

// nextControl returns the oldest waiting control frame, or nil.
func (c *Conn) nextControl() jsonrpc.Message {
	c.ctlMu.Lock()
	defer c.ctlMu.Unlock()
	if len(c.ctl) == 0 {
		return nil
	}
	msg := c.ctl[0]
	c.ctl[0] = nil
	c.ctl = c.ctl[1:]
	return msg
}

// nextWindow returns a window update that returns all the credit gathered for one stream, or nil.
func (c *Conn) nextWindow() jsonrpc.Message {
	c.ctlMu.Lock()
	defer c.ctlMu.Unlock()
	for id, s := range c.windows {
		delete(c.windows, id)
		n := s.pendingWindow
		s.pendingWindow = 0
		select {
		case <-s.closed:
			continue // the peer ignores credit for a closed stream
		default:
		}
		if n > 0 {
			return notification("window", Frame{ID: id, Bytes: n})
		}
	}
	return nil
}

// notify wakes the writer for new control frames or window credit.
func (c *Conn) notify() {
	select {
	case c.wake <- struct{}{}:
	default:
	}
}

// grant returns n bytes of receive credit for s to the peer. Credit gathered while the writer is busy
// goes out as one window frame, so each stream has at most one window update waiting and the
// receiving side never waits for the writer. The total never exceeds windowSize, which the peer checks.
func (c *Conn) grant(s *stream, n int) {
	c.ctlMu.Lock()
	s.pendingWindow += n
	c.windows[s.id] = s
	c.ctlMu.Unlock()
	c.notify()
}
func (c *Conn) reader() {
	defer c.Close()
	for {
		msg, err := c.base.Read(c.ctx)
		if err != nil {
			return
		}
		if req, ok := msg.(*jsonrpc.Request); ok && strings.HasPrefix(req.Method, prefix) {
			if req.ID.IsValid() || len(req.Params) > 24*1024 {
				return
			}
			var f Frame
			if json.Unmarshal(req.Params, &f) != nil {
				return
			}
			if err = c.handle(strings.TrimPrefix(req.Method, prefix), f); err != nil {
				log.Printf("client channel protocol error: %v", err)
				return
			}
		} else {
			if !c.isReady() {
				log.Printf("client channel protocol error: MCP message before ready")
				return
			}
			select {
			case c.messages <- msg:
			case <-c.ctx.Done():
				return
			}
		}
	}
}
func (c *Conn) Read(ctx context.Context) (jsonrpc.Message, error) {
	select {
	case m := <-c.messages:
		return m, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	case <-c.ctx.Done():
		return nil, io.EOF
	}
}
func (c *Conn) Write(ctx context.Context, m jsonrpc.Message) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return c.queueContext(ctx, m, false)
	}
}
func (c *Conn) SessionID() string { return c.base.SessionID() }
func (c *Conn) Close() error {
	c.once.Do(func() {
		c.cancel()
		c.base.Close()
		c.mu.Lock()
		ss := make([]*stream, 0, len(c.streams))
		for _, s := range c.streams {
			ss = append(ss, s)
		}
		c.mu.Unlock()
		for _, s := range ss {
			s.stop()
		}
	})
	return nil
}

// maxControlBacklog bounds the control frames waiting for the writer. Legitimate traffic stays far
// below it (about one frame per stream and forward); a peer that makes this side answer faster than
// the connection carries the answers ends the session instead of growing the backlog without limit.
const maxControlBacklog = 4096

// emit queues a control notification without waiting, for paths that must not block. Control
// frames (close, open_result, listen_result, unlisten, reports) wait in a list of their own that the
// writer sends first, so a busy connection delays them but never drops them; emit fails only once
// the session has ended.
func (c *Conn) emit(kind string, f Frame) error {
	select {
	case <-c.ctx.Done():
		return io.ErrClosedPipe
	default:
	}
	c.ctlMu.Lock()
	over := len(c.ctl) >= maxControlBacklog
	if !over {
		c.ctl = append(c.ctl, notification(kind, f))
	}
	c.ctlMu.Unlock()
	if over {
		log.Printf("client channel protocol error: %d control frames waiting; closing the session", maxControlBacklog)
		c.Close()
		return io.ErrClosedPipe
	}
	c.notify()
	return nil
}

// Report sends a limit or auth_failed notice to the bridge (target only).
func (c *Conn) Report(kind string, f Frame) {
	if !c.bridge {
		c.emit(kind, f)
	}
}

func (c *Conn) ownID(id uint64) bool { return (id%2 == 1) == c.bridge }

func (c *Conn) handle(kind string, f Frame) error {
	switch kind {
	case "ready":
		if c.isReady() {
			return errors.New("duplicate ready")
		}
		if !c.bridge {
			if err := c.send("ready", Frame{}); err != nil {
				return err
			}
		}
		c.readyOnce.Do(func() { close(c.ready) })
		return nil
	case "listen":
		if c.bridge || !c.features[ForwardRemote] || c.opt.Listen == nil {
			return errors.New("unexpected listen")
		}
		return c.handleListen(f)
	case "unlisten":
		if c.bridge || !c.features[ForwardRemote] {
			return errors.New("unexpected unlisten")
		}
		return c.handleUnlisten(f)
	case "listen_result":
		if !c.bridge {
			return errors.New("unexpected listen result")
		}
		return c.handleListenResult(f)
	}
	if !c.isReady() {
		return fmt.Errorf("%s before ready", kind)
	}
	if kind == "limit" || kind == "auth_failed" {
		if !c.bridge {
			return errors.New("unexpected report")
		}
		c.reportAll(kind, f)
		return nil
	}
	if kind == "open" {
		return c.handleOpen(f)
	}
	c.mu.Lock()
	s := c.streams[f.ID]
	c.mu.Unlock()
	if s == nil {
		if kind == "close" {
			return nil
		}
		if (c.ownID(f.ID) && f.ID > c.lastOwn.Load()) || (!c.ownID(f.ID) && f.ID > c.lastPeer) {
			return errors.New("unknown stream")
		}
		return nil
	}
	return s.handleFrame(kind, f)
}

// ValidDestination reports whether host and port form a well-formed stream destination.
func ValidDestination(host string, port int) bool {
	return host != "" && len(host) <= 253 && !strings.ContainsAny(host, "/\\\r\n\t @") && port > 0 && port <= 65535
}

// acceptable reports whether the peer may open a stream of this kind.
func (c *Conn) acceptable(f Frame) bool {
	if c.bridge {
		switch f.Kind {
		case KindDNS:
			return c.features[RemoteDNS] && f.Port == 53 && f.Forward == 0 && ValidDestination(f.Host, f.Port)
		case KindHTTP, KindConnect:
			return c.features[HTTPProxy]
		case KindForward:
			return c.features[ForwardRemote] && f.Forward != 0 && f.Host == "" && f.Port == 0
		}
		return false
	}
	return (f.Kind == KindForward || f.Kind == KindSOCKS) && c.features[ForwardLocal] && f.Forward != 0 && ValidDestination(f.Host, f.Port)
}

func (c *Conn) handleOpen(f Frame) error {
	if f.ID == 0 || c.ownID(f.ID) || f.ID <= c.lastPeer {
		return errors.New("invalid open")
	}
	c.lastPeer = f.ID
	if !c.acceptable(f) {
		return fmt.Errorf("unexpected open of kind %q", f.Kind)
	}
	if c.bridge && f.Kind == KindForward {
		c.fwMu.Lock()
		listening, known := c.forwards[f.Forward]
		c.fwMu.Unlock()
		if !known {
			return errors.New("open for an unregistered forward")
		}
		if !listening {
			// The forward was closed while the target accepted a connection.
			return c.emit("open_result", Frame{ID: f.ID, Error: CodeClosed})
		}
	}
	s, err := c.newStream(f.ID, true)
	if err != nil {
		if c.bridge {
			c.reportAll("limit", f)
		}
		return c.emit("open_result", Frame{ID: f.ID, Error: CodeLimit})
	}
	in := &Incoming{ID: f.ID, Kind: f.Kind, Host: f.Host, Port: f.Port, Forward: f.Forward, s: s}
	fn := c.opt.open[f.Kind]
	if fn == nil {
		in.Reject(CodeFailed)
		return nil
	}
	go fn(s.networkCtx, in)
	return nil
}

// reportAll passes a target report to every handler registered with OnReport.
func (c *Conn) reportAll(kind string, f Frame) {
	for _, fn := range c.opt.report {
		fn(kind, f)
	}
}
