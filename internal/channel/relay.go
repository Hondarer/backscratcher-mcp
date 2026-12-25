package channel

import (
	"context"
	"errors"
	"io"
	"net"
	"os"
	"sync/atomic"
	"time"
)

// Answer describes how to answer an incoming stream with an outbound connection.
type Answer struct {
	Timeout time.Duration                               // bounds Dial
	Dial    func(ctx context.Context) (net.Conn, error) // opens the outbound connection
	Failed  func(err error) string                      // records a dial failure and returns the reject code
	// Hold, when set, claims the outbound connection before the stream is accepted. A non-empty
	// code rejects the stream; release runs once the relay has ended.
	Hold  func(external net.Conn) (release func(), code string)
	Relay func(stream, external net.Conn) // runs once the stream is accepted; both are closed afterwards
}

// Answer dials for in and, once connected, accepts the stream and relays it.
func (in *Incoming) Answer(ctx context.Context, a Answer) {
	dialCtx, cancel := context.WithTimeout(ctx, a.Timeout)
	external, err := a.Dial(dialCtx)
	cancel()
	if err != nil {
		in.Reject(a.Failed(err))
		return
	}
	defer external.Close()
	if a.Hold != nil {
		release, code := a.Hold(external)
		if code != "" {
			in.Reject(code)
			return
		}
		defer release()
	}
	stream, err := in.Accept()
	if err != nil {
		return
	}
	defer stream.Close()
	a.Relay(stream, external)
}

// RelayOptions tunes Relay.
type RelayOptions struct {
	// Idle closes both connections after this long without traffic in either direction; 0 disables it.
	Idle time.Duration
	// Linger closes both connections when one direction has ended and the other has not ended
	// within this time; 0 waits for both.
	Linger time.Duration
	// Traffic, when set, counts the bytes written in each direction and when data last went
	// through, while the relay runs.
	Traffic *Traffic
}

// Relay copies both directions between a and b, passing half-closes on, until both directions
// end, then closes both. b is the destination side: Traffic counts a to b as bytes to the
// destination. A copy error closes both connections, ending the other direction too. When the error
// shows that a connection was cut off (a TCP reset, or a stream the peer aborted), both are closed
// with Abort, so that the cut is passed on instead of looking like a normal end. The ends caused by
// Idle and Linger close normally.
//
// Relay returns why it ended: ReasonClosedByPeer when both directions ended normally (or Linger
// cut the second one short), ReasonReset for a cut-off connection or another copy error, ReasonIdle
// for Idle, and "" when a connection was closed on this side while it relayed, which the caller
// tells apart (see EndReason). A stream that the peer aborted is ReasonReset even when a close on
// this side came first.
func Relay(a, b net.Conn, o RelayOptions) string {
	wrap := func(c net.Conn) (io.Reader, io.Writer) { return c, c }
	if o.Idle > 0 {
		touch := func() {
			deadline := time.Now().Add(o.Idle)
			a.SetDeadline(deadline)
			b.SetDeadline(deadline)
		}
		touch()
		wrap = func(c net.Conn) (io.Reader, io.Writer) {
			return &activityReader{Reader: c, touch: touch}, &activityWriter{Writer: c, touch: touch}
		}
	}
	// The first decided reason wins; the error that a close of both connections causes in the other
	// direction does not replace it.
	var ended atomic.Pointer[string]
	settle := func(reason string) { ended.CompareAndSwap(nil, &reason) }
	done := make(chan struct{}, 2)
	half := func(dst, src net.Conn, count *atomic.Int64) {
		_, w := wrap(dst)
		r, _ := wrap(src)
		if o.Traffic != nil {
			w = &countingWriter{Writer: w, n: count, last: &o.Traffic.last}
		}
		if _, err := io.Copy(w, r); err != nil {
			settle(EndReason(err))
			if abortive(err) {
				Abort(a)
				Abort(b)
			}
			a.Close()
			b.Close()
		} else if !CloseWrite(dst) {
			dst.Close()
		}
		done <- struct{}{}
	}
	var toB, toA *atomic.Int64
	if o.Traffic != nil {
		toB, toA = &o.Traffic.toDestination, &o.Traffic.fromDestination
	}
	go half(b, a, toB)
	go half(a, b, toA)
	<-done
	if o.Linger > 0 {
		select {
		case <-done:
		case <-time.After(o.Linger):
			settle(ReasonClosedByPeer)
			a.Close()
			b.Close()
			<-done
		}
	} else {
		<-done
	}
	a.Close()
	b.Close()
	settle(ReasonClosedByPeer)
	reason := *ended.Load()
	// A close on this side can come first when the caller closes the other connection as soon as a
	// stream ends; an abort that the peer sent is still a cut-off connection.
	if reason == "" && (PeerAborted(a) || PeerAborted(b)) {
		reason = ReasonReset
	}
	return reason
}

// PeerAborted reports whether c is a stream that the peer aborted.
func PeerAborted(c net.Conn) bool {
	s, ok := c.(*streamConn)
	if !ok {
		return false
	}
	s.s.flowMu.Lock()
	defer s.s.flowMu.Unlock()
	return s.s.aborted
}

// EndReason classifies how a read or a write of a relayed connection ended: ReasonClosedByPeer for
// a normal end (nil or io.EOF), ReasonIdle for a deadline, "" for a connection closed on this side
// (or a write to a stream the peer has closed), and ReasonReset otherwise.
func EndReason(err error) string {
	switch {
	case err == nil || errors.Is(err, io.EOF):
		return ReasonClosedByPeer
	case errors.Is(err, os.ErrDeadlineExceeded):
		return ReasonIdle
	case errors.Is(err, net.ErrClosed) || errors.Is(err, io.ErrClosedPipe) || errors.Is(err, context.Canceled):
		return ""
	}
	return ReasonReset
}

// countingWriter counts the bytes written through it and stamps when the last ones went through.
type countingWriter struct {
	io.Writer
	n    *atomic.Int64
	last *atomic.Int64
}

func (w *countingWriter) Write(b []byte) (int, error) {
	n, err := w.Writer.Write(b)
	if n > 0 {
		w.n.Add(int64(n))
		w.last.Store(time.Now().UnixNano())
	}
	return n, err
}

// Successful traffic in either direction refreshes the idle deadline of both connections.
type activityReader struct {
	io.Reader
	touch func()
}

func (r *activityReader) Read(b []byte) (int, error) {
	n, err := r.Reader.Read(b)
	if n > 0 {
		r.touch()
	}
	return n, err
}

type activityWriter struct {
	io.Writer
	touch func()
}

func (w *activityWriter) Write(b []byte) (int, error) {
	n, err := w.Writer.Write(b)
	if n > 0 {
		w.touch()
	}
	return n, err
}

// CloseWrite half-closes c when it supports that (TCP connections and channel streams) and
// reports whether it did.
func CloseWrite(c net.Conn) bool {
	cw, ok := c.(interface{ CloseWrite() error })
	if ok {
		cw.CloseWrite()
	}
	return ok
}

// abortive reports whether a copy error shows that a connection was cut off, rather than closed on
// this side, ended by a deadline or canceled.
func abortive(err error) bool {
	return !errors.Is(err, os.ErrDeadlineExceeded) && !errors.Is(err, net.ErrClosed) && !errors.Is(err, io.ErrClosedPipe) &&
		!errors.Is(err, context.Canceled)
}

// Abort closes c so that its peer sees the connection cut off: a channel stream sends a close with
// CodeAborted, and a TCP connection (also when wrapped, as by TLS) is reset. Other connections are
// closed normally.
func Abort(c net.Conn) {
	if s, ok := c.(interface{ Abort() error }); ok {
		s.Abort()
		return
	}
	for inner := c; inner != nil; {
		switch x := inner.(type) {
		case *net.TCPConn:
			x.SetLinger(0)
			inner = nil
		case interface{ NetConn() net.Conn }:
			inner = x.NetConn()
		default:
			inner = nil
		}
	}
	c.Close()
}
