// Package channel multiplexes TCP-like streams beside MCP on the bridge's SSH stdio session.
//
// Peers exchange backscratcher/channel/* JSON-RPC notifications that never reach the SDK.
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
	"cmp"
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

	// The writer's bytes sent per class (see writer), and when the write in progress started
	// (UnixNano, 0 while none is), for the stall watch.
	sent    [2]int64
	writing atomic.Int64

	// In-flight accounting (see flight.go). Writer side: the sizes of the messages written and not
	// yet acked, guarded by flightMu; gateSince is when the writer began to wait for acks (UnixNano,
	// 0 while it does not) and ackAt when an ack last arrived, both for the stall watch.
	flightMu    sync.Mutex
	flight      []int
	flightBytes int
	sentMsgs    int64
	ackedMsgs   int64
	gateSince   atomic.Int64
	ackAt       atomic.Int64
	ackWake     chan struct{}
	// Reader side: messages read, bytes since the last ack, the count to report (ackOut), and the
	// count last reported (ackSent, writer only). partial holds a message being reassembled.
	recvMsgs  int64
	recvSince int
	ackOut    atomic.Int64
	ackSent   int64
	partial   []byte
}

// Classes of what the writer sends besides control frames.
const (
	classMCP  = 0 // MCP messages and frames sent with send
	classData = 1 // window updates and stream data
	// Frames that count in neither class. Control frames count in flight; acks do not.
	classControl = -1
	classAck     = -2
)

// writeStall is how long a write may make no progress before the session is closed.
const writeStall = 30 * time.Second

const (
	// fairLag is the most credit a class keeps while it has nothing to send: enough to bridge the
	// moment between two frames of a stream, too little to take the link for long when it returns.
	fairLag = 1 << 20
	// dataGrace is how long the writer waits for the next data frame when it has just sent data and
	// data is behind. A stream queues its next frame only after its last one is written, so the data
	// queue is empty for a moment after every frame.
	dataGrace = time.Millisecond
)

func newConn(ctx context.Context, base mcp.Connection, opt Options, bridge bool) *Conn {
	ctx, cancel := context.WithCancel(ctx)
	return &Conn{base: base, ctx: ctx, cancel: cancel, opt: opt, bridge: bridge, high: make(chan packet, 32), data: make(chan packet, 128), messages: make(chan jsonrpc.Message, 16), ready: make(chan struct{}), streams: map[uint64]*stream{}, forwards: map[uint64]bool{}, listens: map[uint64]chan Frame{}, abandoned: map[uint64]bool{}, windows: map[uint64]*stream{}, wake: make(chan struct{}, 1), ackWake: make(chan struct{}, 1)}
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

// awaitReady waits for the peer's ready and reports whether it arrived. The reader closes ready
// before it ends the session, so a ready that arrived wins over the end of the session even when
// both are seen at once.
func (c *Conn) awaitReady() bool {
	select {
	case <-c.ready:
		return true
	case <-c.ctx.Done():
		return c.isReady()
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

// writer sends control frames (emit) first. The rest is two classes: MCP (the high queue: MCP
// messages and frames sent with send) and data (window updates, then stream data). When both have
// something to send, the class that has sent fewer bytes goes next, so a stream of large MCP
// messages cannot starve the streams, nor the streams MCP. A class with nothing to send keeps at
// most fairLag of credit.
func (c *Conn) writer() {
	defer c.Close()
	go c.watchWrites()
	var high, data *packet
	var pieces *parts // the rest of the MCP message in high, when it is sent in parts
	var window jsonrpc.Message
	grace := time.NewTimer(dataGrace)
	defer grace.Stop()
	lastData := false
	for {
		if msg := c.nextControl(); msg != nil {
			if c.write(msg, classControl) != nil {
				return
			}
			continue
		}
		if msg := c.nextAck(); msg != nil {
			if c.write(msg, classAck) != nil {
				return
			}
			continue
		}
		if c.gated() {
			// Too much is in flight: wait for the peer's acks. Control frames and acks still go out.
			if c.gateSince.Load() == 0 {
				c.gateSince.Store(nowNano())
			}
			select {
			case <-c.ctx.Done():
				return
			case <-c.wake:
			case <-c.ackWake:
			}
			continue
		}
		c.gateSince.Store(0)
		if high == nil {
			select {
			case p := <-c.high:
				high = &p
			default:
			}
		}
		if window == nil {
			window = c.nextWindow()
		}
		if window == nil && data == nil {
			select {
			case p := <-c.data:
				data = &p
			default:
			}
		}
		if high != nil && window == nil && data == nil && lastData && c.sent[classData] < c.sent[classMCP] {
			grace.Reset(dataGrace)
			select {
			case p := <-c.data:
				data = &p
			case <-grace.C:
			}
		}
		hasData := window != nil || data != nil
		if high == nil {
			c.sent[classMCP] = max(c.sent[classMCP], c.sent[classData]-fairLag)
		}
		if !hasData {
			c.sent[classData] = max(c.sent[classData], c.sent[classMCP]-fairLag)
		}
		switch {
		case high != nil && (!hasData || c.sent[classMCP] <= c.sent[classData]):
			msg, last := high.msg, true
			if pieces == nil {
				pieces = split(msg)
			}
			if pieces != nil {
				msg, last = pieces.next()
			}
			err := c.write(msg, classMCP)
			lastData = false
			if err != nil || last {
				high.done <- err
				high, pieces = nil, nil
				if err != nil {
					return
				}
			}
		case window != nil:
			if c.write(window, classData) != nil {
				return
			}
			window, lastData = nil, true
		case data != nil:
			err := c.write(data.msg, classData)
			data.done <- err
			if data, lastData = nil, true; err != nil {
				return
			}
		default:
			select {
			case <-c.ctx.Done():
				return
			case <-c.wake:
			case p := <-c.high:
				high = &p
			case p := <-c.data:
				data = &p
			}
		}
	}
}

// write sends one message and adds the bytes it took (or one, without a Meter) to class.
func (c *Conn) write(msg jsonrpc.Message, class int) error {
	m := c.opt.Meter
	var before int64
	if m != nil {
		before = m.Written()
	}
	if class != classAck {
		c.flightAdd(msgSize(msg)) // before the write: the peer's ack may arrive before it returns
	}
	c.writing.Store(nowNano())
	err := c.base.Write(c.ctx, msg)
	c.writing.Store(0)
	n := int64(1)
	if m != nil {
		n = m.Written() - before
	}
	if class >= 0 {
		c.sent[class] += n
	}
	return err
}

// watchWrites closes the session when a write makes no progress for writeStall: the peer has
// stopped reading. A write that keeps moving, however long, is left alone.
func (c *Conn) watchWrites() {
	stall := cmp.Or(c.opt.stall, writeStall)
	tick := time.NewTicker(stall / 4)
	defer tick.Stop()
	for {
		select {
		case <-c.ctx.Done():
			return
		case <-tick.C:
		}
		// A write moves while the link takes bytes; a wait for acks moves while acks arrive.
		last := max(c.writing.Load(), c.gateSince.Load())
		if last == 0 {
			continue
		}
		last = max(last, c.ackAt.Load())
		if m := c.opt.Meter; m != nil {
			last = max(last, m.progressed())
		}
		if time.Since(time.Unix(0, last)) > stall {
			log.Printf("client channel: a write made no progress for %v; closing the session", stall)
			c.Close()
			return
		}
	}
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
			limit := 24 * 1024
			if req.Method == prefix+"part" {
				limit = 8 * frameSize // a part of frameSize bytes with every character escaped
			}
			if req.ID.IsValid() || len(req.Params) > limit {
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
			if req.Method != prefix+"ack" {
				c.counted(msg)
			}
		} else {
			if !c.isReady() || c.partial != nil {
				log.Printf("client channel protocol error: MCP message before ready or inside parts")
				return
			}
			select {
			case c.messages <- msg:
			case <-c.ctx.Done():
				return
			}
			c.counted(msg)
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
	case "ack":
		return c.flightAck(f.Received)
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
	if kind == "part" {
		return c.handlePart(f)
	}
	if kind == "limit" || kind == "auth_failed" {
		if !c.bridge {
			return errors.New("unexpected report")
		}
		c.reportAll(kind, SideTarget, f)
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
	if f.Kind == KindTransfer {
		return c.features[FileTransfer] && f.Host == "" && f.Port == 0 && f.Forward == 0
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
			c.reportAll("limit", SideBridge, f)
		}
		return c.emit("open_result", Frame{ID: f.ID, Error: CodeLimit})
	}
	in := &Incoming{ID: f.ID, Kind: f.Kind, Host: f.Host, Port: f.Port, Forward: f.Forward, DenyCIDRs: f.DenyCIDRs, s: s}
	fn := c.opt.open[f.Kind]
	if fn == nil {
		in.Reject(CodeFailed)
		return nil
	}
	go fn(s.networkCtx, in)
	return nil
}

// reportAll passes a notice to every handler registered with OnReport.
func (c *Conn) reportAll(kind, side string, f Frame) {
	for _, fn := range c.opt.report {
		fn(kind, side, f)
	}
}

// handlePart adds a part to the MCP message being reassembled and delivers the message with its
// last part.
func (c *Conn) handlePart(f Frame) error {
	if f.Data == "" || len(c.partial)+len(f.Data) > maxMessage {
		return errors.New("invalid part")
	}
	c.partial = append(c.partial, f.Data...)
	if f.More {
		return nil
	}
	msg, err := jsonrpc.DecodeMessage(c.partial)
	c.partial = nil
	if err != nil {
		return errors.New("invalid part")
	}
	select {
	case c.messages <- msg:
	case <-c.ctx.Done():
	}
	return nil
}

func nowNano() int64 { return time.Now().UnixNano() }
