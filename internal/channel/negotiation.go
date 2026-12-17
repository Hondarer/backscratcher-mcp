package channel

import (
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var errConnClosed = errors.New("the connection closed")
var errNoAnswer = errors.New("target closed or did not answer; ensure backscratcher is the same version on both ends (update the binaries on this machine and the target) and the target permits the requested features")
var errNotV3 = errors.New("peer does not support channel protocol v3 (possibly an older backscratcher); update backscratcher on both ends")
var errOlder = errors.New("peer uses an older channel protocol (v2 or earlier); update backscratcher on both ends")

func (t *transport) Connect(ctx context.Context) (mcp.Connection, error) {
	s, err := openStream(ctx, t.base)
	if err != nil {
		return nil, err
	}
	if t.bridge {
		return t.connectBridge(ctx, s)
	}
	return t.connectTarget(ctx, s)
}

func negotiationError(err error) error { return fmt.Errorf("client channel negotiation: %w", err) }

// noAnswer reports that the target did not complete the negotiation. It keeps the cause, so that a
// slow or missing answer (the negotiation timeout or the caller's deadline) can be told apart from a
// target that closed the connection.
func noAnswer(cause error, expired *atomic.Bool) error {
	if expired.Load() {
		cause = fmt.Errorf("no answer within %v", negotiationTimeout)
	}
	if cause == nil {
		return errNoAnswer
	}
	return fmt.Errorf("%w (%v)", errNoAnswer, cause)
}

// writeHello writes the preamble and the hello frame. proxy_idle is included when
// this side asked for the HTTP proxy and SetProxyIdle recorded a value.
func (c *Conn) writeHello(features []string) error {
	if _, err := c.bw.Write(magicV3[:]); err != nil {
		return err
	}
	f := Frame{Version: version, Features: features, Notice: c.opt.notice, Compression: c.helloComp}
	if c.opt.proxyIdle != 0 && slices.Contains(features, HTTPProxy) {
		f.ProxyIdle = c.opt.proxyIdle
	}
	return writeWire(c.bw, newFrame("hello", f))
}

// readHello reads the peer's preamble and hello frame. ioFailed tells that the stream failed or
// ended, as opposed to the peer sending something wrong.
func (c *Conn) readHello() (f Frame, ioFailed bool, err error) {
	var pre [8]byte
	if _, err = io.ReadFull(c.br, pre[:]); err != nil {
		return f, true, err
	}
	if err = checkPreamble(pre); err != nil {
		return f, false, err
	}
	var buf []byte
	hf, err := readWire(c.br, &buf)
	if err != nil {
		var pe *errProtocol
		return f, !errors.As(err, &pe), err
	}
	f, err = expectHello(hf)
	return f, false, err
}

func (t *transport) connectBridge(ctx context.Context, s io.ReadWriteCloser) (mcp.Connection, error) {
	c := newConn(ctx, s, nil, t.opt, true)
	if t.opt.Compress != "" {
		c.helloComp = &CompressionHello{Methods: []string{CompressionMethod}, Level: normalizeLevel(t.opt.Compress)}
	}
	var expired atomic.Bool
	timer := time.AfterFunc(negotiationTimeout, func() { expired.Store(true); s.Close() })
	defer timer.Stop()
	// A caller that gives up ends the blocking reads and writes of the negotiation.
	defer context.AfterFunc(ctx, func() { s.Close() })()
	fail := func(err error) (mcp.Connection, error) {
		c.Close()
		return nil, negotiationError(err)
	}
	if err := c.writeHello(t.opt.Features); err != nil {
		return fail(noAnswer(cmp.Or(ctx.Err(), err), &expired))
	}
	first, err := c.br.Peek(1)
	if err != nil {
		return fail(noAnswer(cmp.Or(ctx.Err(), err), &expired))
	}
	if first[0] != magicV3[0] {
		return fail(errNotV3)
	}
	f, ioFailed, err := c.readHello()
	if err != nil {
		if ioFailed {
			err = noAnswer(cmp.Or(ctx.Err(), err), &expired)
		}
		return fail(err)
	}
	c.peerProxyIdle = f.ProxyIdle
	c.peerNotice = f.Notice
	if err = match(t.opt.Features, f.Features, true); err != nil {
		return fail(err)
	}
	c.z.bridgeNegotiated(t.opt.Compress, f.Compression)
	c.features = negotiated(t.opt.Features, f.Features)
	go c.writer()
	go c.reader()
	if t.opt.Setup != nil {
		if err = t.opt.Setup(ctx, c); err != nil {
			return fail(err)
		}
	}
	// The target answers ready only after it read ours, so its ready completes the negotiation even
	// when the session ends before this goroutine sees the send finish: a target that closes right
	// after it answered must not be reported as one that did not answer.
	if err = c.send("ready", Frame{}); err != nil && !c.isReady() {
		return fail(noAnswer(cmp.Or(ctx.Err(), err), &expired))
	}
	if !c.awaitReady() {
		return fail(noAnswer(cmp.Or(ctx.Err(), errConnClosed), &expired))
	}
	if t.opt.Keepalive > 0 {
		go c.watchKeepalive()
	}
	return c.start(), nil
}

// readCloser reads from the buffered reader that already holds bytes of the stream and closes the stream.
type readCloser struct {
	io.Reader
	io.Closer
}

func (t *transport) connectTarget(ctx context.Context, s io.ReadWriteCloser) (mcp.Connection, error) {
	br := bufio.NewReaderSize(s, ioBufferSize)
	// A caller that gives up ends the blocking reads of the negotiation.
	defer context.AfterFunc(ctx, func() { s.Close() })()
	permitted := set(t.opt.Features)
	// The HTTP proxy and remote DNS require a channel-aware bridge; forwarding alone keeps plain MCP usable.
	required := permitted[HTTPProxy] || permitted[RemoteDNS]
	var timer *time.Timer
	if required {
		timer = time.AfterFunc(negotiationTimeout, func() { s.Close() })
	}
	stop := func() {
		if timer != nil {
			timer.Stop()
		}
	}
	fail := func(err error) (mcp.Connection, error) {
		stop()
		s.Close()
		return nil, negotiationError(err)
	}
	missing := func() (mcp.Connection, error) {
		if permitted[RemoteDNS] {
			return fail(errors.New("bridge must enable --remote-dns"))
		}
		return fail(errors.New("bridge did not enable the HTTP proxy (--proxy) required by --permit-proxy"))
	}
	// plain continues as ordinary MCP over the stream, replaying what br holds.
	plain := func() mcp.Connection {
		conn, _ := (&mcp.IOTransport{Reader: readCloser{br, s}, Writer: s}).Connect(ctx)
		return conn
	}
	first, err := br.Peek(1)
	if err != nil {
		if required {
			return missing()
		}
		stop()
		return &peeked{Connection: plain(), err: err}, nil
	}
	if first[0] != magicV3[0] {
		conn := plain()
		msg, err := conn.Read(ctx)
		if err != nil {
			if required {
				return missing()
			}
			stop()
			return &peeked{Connection: conn, err: err}, nil
		}
		if req, ok := msg.(*jsonrpc.Request); ok && (strings.HasPrefix(req.Method, "backscratcher/channel/") || strings.HasPrefix(req.Method, "backscratcher/proxy/")) {
			return fail(errOlder)
		}
		if required {
			return missing()
		}
		stop()
		return &peeked{Connection: conn, first: msg}, nil
	}
	c := newConn(ctx, s, br, t.opt, false)
	failConn := func(err error) (mcp.Connection, error) {
		c.Close()
		return fail(err)
	}
	f, _, err := c.readHello()
	if err != nil {
		return failConn(err)
	}
	c.peerProxyIdle = f.ProxyIdle
	c.helloComp = c.z.targetAnswer(t.opt, f.Compression)
	stop()
	timer = time.AfterFunc(negotiationTimeout, func() { s.Close() })
	defer timer.Stop()
	// Answer even on mismatch so the bridge can name the missing option.
	if err = c.writeHello(t.opt.Features); err != nil {
		return failConn(err)
	}
	if err = match(f.Features, t.opt.Features, false); err != nil {
		return failConn(err)
	}
	c.features = negotiated(f.Features, t.opt.Features)
	go c.writer()
	go c.reader()
	// The bridge sends ready last, so a bridge that closes right after it has completed the
	// negotiation.
	if !c.awaitReady() {
		c.Close()
		return nil, negotiationError(errors.New("bridge closed during negotiation"))
	}
	return c.start(), nil
}

// negotiated returns the features that are in use: those the bridge requested. FileTransfer is the
// one feature that the target may leave out without failing the negotiation, so it is in use only
// when both ends list it.
func negotiated(requested, permitted []string) map[string]bool {
	features := set(requested)
	if !slices.Contains(permitted, FileTransfer) {
		delete(features, FileTransfer)
	}
	return features
}
