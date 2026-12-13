package channel

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var errLegacy = errors.New("peer uses an older channel definition (backscratcher/proxy); update backscratcher on both ends")
var errConnClosed = errors.New("the connection closed")
var errNoAnswer = errors.New("target closed or did not answer; ensure backscratcher is the same version on both ends (update the binaries on this machine and the target) and the target permits the requested features")

func (t *transport) Connect(ctx context.Context) (mcp.Connection, error) {
	base, err := t.base.Connect(ctx)
	if err != nil {
		return nil, err
	}
	if t.bridge {
		return t.connectBridge(ctx, base)
	}
	return t.connectTarget(ctx, base)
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

func (t *transport) connectBridge(ctx context.Context, base mcp.Connection) (mcp.Connection, error) {
	c := newConn(ctx, base, t.opt, true)
	var expired atomic.Bool
	timer := time.AfterFunc(negotiationTimeout, func() { expired.Store(true); base.Close() })
	defer timer.Stop()
	fail := func(err error) (mcp.Connection, error) {
		c.Close()
		return nil, negotiationError(err)
	}
	if err := writeFrame(ctx, base, "hello", Frame{Version: version, Features: t.opt.Features}); err != nil {
		return fail(noAnswer(err, &expired))
	}
	msg, err := base.Read(ctx)
	if err != nil {
		return fail(noAnswer(err, &expired))
	}
	f, err := expectHello(msg)
	if err != nil {
		return fail(err)
	}
	if err = match(t.opt.Features, f.Features, true); err != nil {
		return fail(err)
	}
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
	return c.start(), nil
}

func (t *transport) connectTarget(ctx context.Context, base mcp.Connection) (mcp.Connection, error) {
	permitted := set(t.opt.Features)
	// The HTTP proxy and remote DNS require a channel-aware bridge; forwarding alone keeps plain MCP usable.
	var timer *time.Timer
	if permitted[HTTPProxy] || permitted[RemoteDNS] {
		timer = time.AfterFunc(negotiationTimeout, func() { base.Close() })
	}
	stop := func() {
		if timer != nil {
			timer.Stop()
		}
	}
	fail := func(err error) (mcp.Connection, error) {
		stop()
		base.Close()
		return nil, negotiationError(err)
	}
	msg, err := base.Read(ctx)
	if err != nil {
		if permitted[HTTPProxy] || permitted[RemoteDNS] {
			if permitted[RemoteDNS] {
				return fail(errors.New("bridge must enable --remote-dns"))
			}
			return fail(errors.New("bridge did not enable the HTTP proxy (--proxy) required by --permit-proxy"))
		}
		stop()
		return &peeked{Connection: base, err: err}, nil
	}
	req, _ := msg.(*jsonrpc.Request)
	switch {
	case req != nil && strings.HasPrefix(req.Method, legacyPrefix):
		return fail(errLegacy)
	case req != nil && strings.HasPrefix(req.Method, prefix):
		f, err := expectHello(msg)
		if err != nil {
			return fail(err)
		}
		stop()
		timer = time.AfterFunc(negotiationTimeout, func() { base.Close() })
		defer timer.Stop()
		// Answer even on mismatch so the bridge can name the missing option.
		if err = writeFrame(ctx, base, "hello", Frame{Version: version, Features: t.opt.Features}); err != nil {
			return fail(err)
		}
		if err = match(f.Features, t.opt.Features, false); err != nil {
			return fail(err)
		}
		c := newConn(ctx, base, t.opt, false)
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
	default:
		if permitted[HTTPProxy] || permitted[RemoteDNS] {
			if permitted[RemoteDNS] {
				return fail(errors.New("bridge must enable --remote-dns"))
			}
			return fail(errors.New("bridge did not enable the HTTP proxy (--proxy) required by --permit-proxy"))
		}
		stop()
		return &peeked{Connection: base, first: msg}, nil
	}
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
