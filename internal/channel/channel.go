// Package channel multiplexes TCP-like streams beside MCP on the bridge's SSH stdio session.
//
// Peers exchange binary frames (protocol v3): a fixed 16-byte big-endian header (type, flags,
// reserved, stream ID, payload length) and a payload. MCP messages and stream data travel as raw
// bytes; low-frequency control frames carry JSON. The byte stream of each direction starts with an
// 8-byte preamble whose first byte, NUL, cannot start a JSON text, so the target tells the channel
// from plain MCP by reading one byte. Frames never reach the SDK except MCP messages.
//
// Negotiation runs before MCP initialization: the bridge sends the preamble and hello with the
// features it requests, the target answers with the features it permits, the bridge may then set
// up persistent remote forwards with listen/listen_result, and both sides exchange ready.
// A requested feature the target does not permit, or an HTTP proxy or remote DNS enabled on one
// side only, fails both peers at startup.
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
	"bufio"
	"cmp"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"log"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
)

type packet struct {
	f    frame
	done chan error
}

// Conn is a negotiated channel; it implements mcp.Connection for the SDK.
type Conn struct {
	s        io.Closer
	br       *bufio.Reader
	bw       *bufio.Writer
	ctx      context.Context
	cancel   context.CancelFunc
	opt      Options
	bridge   bool
	features map[string]bool
	// peerProxyIdle is proxy_idle from the peer hello: 0 absent, -1 disabled, else seconds.
	peerProxyIdle int
	// peerNotice is notice from the peer hello.
	peerNotice string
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
	ctl     []frame
	imm     []frame // pings and pongs, sent ahead of everything and outside the in-flight limit
	windows map[uint64]*stream
	wake    chan struct{}

	// Keepalive: when a frame last arrived (UnixNano), the monotonic frame counter, a nudge for the
	// watcher, and counters of the pings and pongs handled (tests).
	lastRecv   atomic.Int64
	recvCount  atomic.Uint64
	recvNotify chan struct{}
	pings      atomic.Int64
	pongs      atomic.Int64

	// The writer's bytes sent per class (see writer), and when the write in progress started
	// (UnixNano, 0 while none is), for the stall watch.
	sent    [2]int64
	writing atomic.Int64

	// In-flight accounting (see flight.go). Writer side: the sizes of the frames written and not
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
	// Reader side: frames read, bytes since the last ack, the count to report (ackOut), and the
	// count last reported (ackSent, writer only). partial holds a message being reassembled.
	recvMsgs  int64
	recvSince int
	ackOut    atomic.Int64
	ackSent   int64
	partial   []byte
	rbuf      []byte

	// z holds the compression state; it is set up during negotiation, before the reader and the
	// writer start, and not changed afterwards.
	z *compression
	// helloComp is the compression field of the hello this side writes.
	helloComp *CompressionHello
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

// newConn returns a connection over s. br is the buffered reader over s when the caller already
// read from it.
func newConn(ctx context.Context, s io.ReadWriteCloser, br *bufio.Reader, opt Options, bridge bool) *Conn {
	ctx, cancel := context.WithCancel(ctx)
	if br == nil && s != nil {
		br = bufio.NewReaderSize(s, ioBufferSize)
	}
	c := &Conn{s: s, br: br, bw: bufio.NewWriterSize(s, ioBufferSize), ctx: ctx, cancel: cancel, opt: opt, bridge: bridge, high: make(chan packet, 32), data: make(chan packet, 128), messages: make(chan jsonrpc.Message, 16), ready: make(chan struct{}), streams: map[uint64]*stream{}, forwards: map[uint64]bool{}, listens: map[uint64]chan Frame{}, abandoned: map[uint64]bool{}, windows: map[uint64]*stream{}, wake: make(chan struct{}, 1), ackWake: make(chan struct{}, 1), recvNotify: make(chan struct{}, 1)}
	c.z = newCompression(opt)
	c.lastRecv.Store(nowNano())
	return c
}

func (c *Conn) start() *Conn {
	go func() { <-c.ctx.Done(); c.Close() }()
	for _, fn := range c.opt.attach {
		fn(c)
	}
	return c
}

// Compression returns the state of compression of the connection and the totals of its stats.
func (c *Conn) Compression() CompressionStatus { return c.z.status() }

// Has reports whether a feature was negotiated.
func (c *Conn) Has(feature string) bool { return c.features[feature] }

// PeerProxyIdle reports the client-proxy idle timeout from the peer's hello.
// ok is false when proxy_idle was absent; the target then uses 5 minutes.
// A duration of 0 with ok true means the peer disabled the timeout (proxy_idle -1).
// Otherwise the duration is proxy_idle whole seconds.
func (c *Conn) PeerProxyIdle() (time.Duration, bool) {
	if c == nil || c.peerProxyIdle == 0 {
		return 0, false
	}
	if c.peerProxyIdle < 0 {
		return 0, true
	}
	secs := int64(c.peerProxyIdle)
	if secs > maxProxyIdleSeconds {
		secs = maxProxyIdleSeconds
	}
	return time.Duration(secs) * time.Second, true
}

// PeerNotice returns the notice in the peer's hello ("" when there is none).
func (c *Conn) PeerNotice() string {
	if c == nil {
		return ""
	}
	return c.peerNotice
}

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
	return c.queue(newFrame(kind, f), false)
}

// sendData sends stream data and returns once the writer has written it, so b may be reused.
func (c *Conn) sendData(id uint64, b []byte) error {
	return c.queue(c.z.pack(frame{typ: frameData, id: id, payload: b}), true)
}
func (c *Conn) queue(f frame, data bool) error {
	return c.queueContext(c.ctx, f, data)
}
func (c *Conn) queueContext(ctx context.Context, f frame, data bool) error {
	p := packet{f: f, done: make(chan error, 1)}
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

// flushPriority writes one pending ack-class frame (pings, pongs, acks), or else one control frame.
// It reports whether it wrote a frame, in which case the writer starts over so that priority frames
// keep going out first; err is the write error, which ends the writer.
func (c *Conn) flushPriority() (sent bool, err error) {
	if f, ok := c.nextImmediate(); ok {
		return true, c.write(f, classAck)
	}
	if f, ok := c.nextControl(); ok {
		return true, c.write(f, classControl)
	}
	return false, nil
}

// writer sends pings, pongs and acks first, then control frames (emit). The rest is two classes: MCP (the high queue: MCP
// messages and frames sent with send) and data (window updates, then stream data). When both have
// something to send, the class that has sent fewer bytes goes next, so a stream of large MCP
// messages cannot starve the streams, nor the streams MCP. A class with nothing to send keeps at
// most fairLag of credit.
func (c *Conn) writer() {
	defer c.Close()
	go c.watchWrites()
	var high, data *packet
	var pieces *parts // the rest of the MCP message in high, when it is sent in parts
	var window *frame
	grace := time.NewTimer(dataGrace)
	defer grace.Stop()
	lastData := false
	for {
		if sent, err := c.flushPriority(); err != nil {
			return
		} else if sent {
			continue
		}
		if c.gated() {
			// Too much is in flight: wait for the peer's acks. Control frames, acks, pings and pongs
			// still go out.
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
		// Check again after choosing the candidate: a control frame can arrive while the writer waits
		// for one. A close emitted right before a subsequent open (which freed the slot) must precede
		// the open on the wire.
		if sent, err := c.flushPriority(); err != nil {
			return
		} else if sent {
			continue
		}
		switch {
		case high != nil && (!hasData || c.sent[classMCP] <= c.sent[classData]):
			f, last := high.f, true
			if pieces == nil {
				pieces = split(f)
			}
			if pieces != nil {
				f, last = pieces.next()
			}
			err := c.write(f, classMCP)
			lastData = false
			if err != nil || last {
				high.done <- err
				high, pieces = nil, nil
				if err != nil {
					return
				}
			}
		case window != nil:
			if c.write(*window, classData) != nil {
				return
			}
			window, lastData = nil, true
		case data != nil:
			err := c.write(data.f, classData)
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

// write sends one frame and adds the bytes it took to class.
func (c *Conn) write(f frame, class int) error {
	m := c.opt.Meter
	var before int64
	if m != nil {
		before = m.Written()
	}
	wire := f.wireSize()
	if class != classAck {
		c.flightAdd(wire) // before the write: the peer's ack may arrive before it returns
	}
	c.writing.Store(nowNano())
	err := writeWire(c.bw, f)
	c.writing.Store(0)
	n := int64(wire)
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

// nextControl returns the oldest waiting control frame.
func (c *Conn) nextControl() (frame, bool) {
	c.ctlMu.Lock()
	defer c.ctlMu.Unlock()
	if len(c.ctl) == 0 {
		return frame{}, false
	}
	f := c.ctl[0]
	c.ctl[0] = frame{}
	c.ctl = c.ctl[1:]
	if len(c.ctl) == 0 {
		c.ctl = nil
	}
	return f, true
}

// nextImmediate returns the oldest waiting ping or pong, or else an ack for the frames read.
func (c *Conn) nextImmediate() (frame, bool) {
	c.ctlMu.Lock()
	if len(c.imm) > 0 {
		f := c.imm[0]
		c.imm[0] = frame{}
		c.imm = c.imm[1:]
		if len(c.imm) == 0 {
			c.imm = nil
		}
		c.ctlMu.Unlock()
		return f, true
	}
	c.ctlMu.Unlock()
	return c.nextAck()
}

// maxImmediateBacklog bounds the pings and pongs waiting for the writer.
const maxImmediateBacklog = 1024

// sendImmediate queues a ping or pong without waiting.
func (c *Conn) sendImmediate(typ byte, nonce uint64) error {
	select {
	case <-c.ctx.Done():
		return io.ErrClosedPipe
	default:
	}
	c.ctlMu.Lock()
	over := len(c.imm) >= maxImmediateBacklog
	if !over {
		c.imm = append(c.imm, frame{typ: typ, payload: u64(nonce)})
	}
	c.ctlMu.Unlock()
	if over {
		log.Printf("client channel protocol error: %d pings or pongs waiting; closing the session", maxImmediateBacklog)
		c.Close()
		return io.ErrClosedPipe
	}
	c.notify()
	return nil
}

// nextWindow returns a window update that returns all the credit gathered for one stream, or nil.
func (c *Conn) nextWindow() *frame {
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
			return &frame{typ: frameWindow, id: id, payload: u32(uint32(n))}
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
		f, err := readWire(c.br, &c.rbuf)
		if err != nil {
			var pe *errProtocol
			if errors.As(err, &pe) {
				log.Printf("client channel protocol error: %v", err)
			}
			return
		}
		wire := f.wireSize()
		if f.typ == frameMCP || f.typ == frameMCPPart || f.typ == frameData {
			if f, err = c.z.unpack(f, decompressedLimit(f.typ)); err != nil {
				log.Printf("client channel protocol error: %v", err)
				return
			}
		}
		c.lastRecv.Store(nowNano())
		c.recvCount.Add(1)
		select {
		case c.recvNotify <- struct{}{}:
		default:
		}
		if err = c.handle(f); err != nil {
			log.Printf("client channel protocol error: %v", err)
			return
		}
		if !immediate(f.typ) {
			c.counted(wire)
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
	}
	b, err := jsonrpc.EncodeMessage(m)
	if err != nil {
		return err
	}
	if len(b) > maxMessage {
		return errors.New("MCP message too large for the channel")
	}
	return c.queueContext(ctx, c.z.compressMCP(b), false)
}
func (c *Conn) SessionID() string { return "" }
func (c *Conn) Close() error {
	c.once.Do(func() {
		c.cancel()
		if c.s != nil {
			c.s.Close()
		}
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
		c.ctl = append(c.ctl, newFrame(kind, f))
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

func (c *Conn) handle(f frame) error {
	switch f.typ {
	case frameHello:
		return errors.New("unexpected hello")
	case frameAck:
		return c.flightAck(int64(binary.BigEndian.Uint64(f.payload)))
	case framePing:
		c.pings.Add(1)
		return c.sendImmediate(framePong, binary.BigEndian.Uint64(f.payload))
	case framePong:
		c.pongs.Add(1)
		return nil
	case frameReady:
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
	case frameListen, frameUnlisten, frameListenResult:
		fr, err := decodeJSON(f)
		if err != nil {
			return err
		}
		switch f.typ {
		case frameListen:
			if c.bridge || !c.features[ForwardRemote] || c.opt.Listen == nil {
				return errors.New("unexpected listen")
			}
			return c.handleListen(fr)
		case frameUnlisten:
			if c.bridge || !c.features[ForwardRemote] {
				return errors.New("unexpected unlisten")
			}
			return c.handleUnlisten(fr)
		}
		if !c.bridge {
			return errors.New("unexpected listen result")
		}
		return c.handleListenResult(fr)
	}
	if !c.isReady() {
		return fmt.Errorf("frame type %#x before ready", f.typ)
	}
	switch f.typ {
	case frameMCP:
		if c.partial != nil {
			return errors.New("MCP message inside parts")
		}
		return c.deliver(f.payload)
	case frameMCPPart:
		return c.handlePart(f)
	case frameReport:
		fr, err := decodeJSON(f)
		if err != nil {
			return err
		}
		if !c.bridge || (fr.Report != "limit" && fr.Report != "auth_failed") {
			return errors.New("unexpected report")
		}
		c.reportAll(fr.Report, SideTarget, fr)
		return nil
	case frameOpen:
		fr, err := decodeJSON(f)
		if err != nil {
			return err
		}
		return c.handleOpen(fr)
	}
	c.mu.Lock()
	s := c.streams[f.id]
	c.mu.Unlock()
	if s == nil {
		if f.typ == frameClose {
			return nil
		}
		if (c.ownID(f.id) && f.id > c.lastOwn.Load()) || (!c.ownID(f.id) && f.id > c.lastPeer) {
			return errors.New("unknown stream")
		}
		return nil
	}
	return s.handleFrame(f)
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
	s, err := c.newStream(f.ID, f.Kind, true)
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
func (c *Conn) handlePart(f frame) error {
	if len(c.partial)+len(f.payload) > maxMessage {
		return errors.New("MCP message too large")
	}
	c.partial = append(c.partial, f.payload...)
	if f.flags&flagMore != 0 {
		return nil
	}
	b := c.partial
	c.partial = nil
	return c.deliver(b)
}

// deliver decodes an MCP message and passes it to Read.
func (c *Conn) deliver(b []byte) error {
	msg, err := jsonrpc.DecodeMessage(b)
	if err != nil {
		return errors.New("invalid MCP message")
	}
	select {
	case c.messages <- msg:
	case <-c.ctx.Done():
	}
	return nil
}

func nowNano() int64 { return time.Now().UnixNano() }
