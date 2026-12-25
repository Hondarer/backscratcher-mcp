package channel

import (
	"context"
	"errors"
	"net"
	"os"
	"sync"
	"sync/atomic"
	"syscall"
)

// Parts shared by every feature that carries connections over the channel (the HTTP proxy, port
// forwarding and remote-dns): connection events, connection IDs, the concurrent connection limit and
// the classification of connection failures.

// Sides of the session, recorded where a denial or a failure was decided.
const (
	SideBridge = "bridge"
	SideTarget = "target"
)

// ConnEvent is a connection event in a bridge status tool. Each attempt has one event with its
// result: allowed when the connection was established, denied or failed otherwise. An established
// connection has a second event, closed, when it ends, with the same connection_id, the reason
// (ReasonClosedByPeer, ReasonReset, ReasonIdle, ReasonForwardClosed or ReasonSessionEnded), its
// duration and the bytes relayed. Denied and failed attempts have no closed event.
type ConnEvent struct {
	EventHead
	ConnectionID uint64 `json:"connection_id" jsonschema:"unique in the session across features, numbered when the attempt starts"`
	Side         string `json:"side,omitempty" jsonschema:"bridge or target: where a denial or failure was decided; omitted when allowed or closed"`
	Outcome
	DurationMS           *int64 `json:"duration_ms,omitempty" jsonschema:"closed events only: milliseconds from establishment to the end"`
	BytesToDestination   *int64 `json:"bytes_to_destination,omitempty" jsonschema:"closed events only: bytes relayed to the destination"`
	BytesFromDestination *int64 `json:"bytes_from_destination,omitempty" jsonschema:"closed events only: bytes relayed back from the destination"`
}

// NewConnEvent builds the event numbered seq. side is dropped for an allowed or closed connection.
func NewConnEvent(seq, id uint64, side, host string, port int, result, reason string) ConnEvent {
	if result == Allowed || result == Closed {
		side = ""
	}
	return ConnEvent{EventHead: NewEventHead(seq), ConnectionID: id, Side: side, Outcome: Outcome{Host: host, Port: port, Result: result, Reason: reason}}
}

// ConnectionIDs numbers the connection attempts of a session, for every feature from one counter.
type ConnectionIDs struct{ n atomic.Uint64 }

// Next returns the ID of a new attempt.
func (c *ConnectionIDs) Next() uint64 { return c.n.Add(1) }

// ConnectionIDs returns the counter shared by the features registered on o.
func (o *Options) ConnectionIDs() *ConnectionIDs {
	if o.ids == nil {
		o.ids = new(ConnectionIDs)
	}
	return o.ids
}

// Limiter bounds the connections that a listener of a feature serves at once. record
// is called for each connection refused at the limit.
type Limiter struct {
	active atomic.Int32
	limit  int32
	record func()
}

// NewLimiter returns a limiter that calls record when it refuses a connection; record may be nil.
func NewLimiter(record func()) *Limiter { return NewLimiterMax(MaxStreams, record) }

// NewLimiterMax is NewLimiter with a limit of its own. Listeners of the features that cannot use
// the streams reserved for name resolution pass MaxNonDNSStreams.
func NewLimiterMax(limit int, record func()) *Limiter {
	return &Limiter{limit: int32(limit), record: record}
}

// Acquire takes a place for a connection. At the limit it calls record and reports false; otherwise
// release gives the place back and may be called more than once.
func (l *Limiter) Acquire() (release func(), ok bool) {
	if l.active.Add(1) > l.limit {
		l.active.Add(-1)
		if l.record != nil {
			l.record()
		}
		return nil, false
	}
	var once sync.Once
	return func() { once.Do(func() { l.active.Add(-1) }) }, true
}

// Listen wraps ln so that Accept returns only connections within the limit. A connection beyond it
// is passed to refuse, when set, to answer it, and is then closed. Closing an accepted connection
// gives its place back.
func (l *Limiter) Listen(ln net.Listener, refuse func(net.Conn)) net.Listener {
	return &limitedListener{Listener: ln, l: l, refuse: refuse}
}

type limitedListener struct {
	net.Listener
	l      *Limiter
	refuse func(net.Conn)
}

func (ll *limitedListener) Accept() (net.Conn, error) {
	for {
		c, err := ll.Listener.Accept()
		if err != nil {
			return nil, err
		}
		release, ok := ll.l.Acquire()
		if !ok {
			if ll.refuse != nil {
				ll.refuse(c)
			}
			c.Close()
			continue
		}
		return &limitedConn{Conn: c, release: release}, nil
	}
}

type limitedConn struct {
	net.Conn
	release func()
}

func (c *limitedConn) Close() error {
	err := c.Conn.Close()
	c.release()
	return err
}

// CloseWrite half-closes the connection when it supports that.
func (c *limitedConn) CloseWrite() error {
	CloseWrite(c.Conn)
	return nil
}

// FromPeer reports whether err is the peer's answer to a stream this side opened with Dial, so
// that the peer decided the failure. This side's own limit (ErrLimit), a timeout or the end of the
// session are decided here.
func FromPeer(err error) bool {
	var e *Error
	return errors.As(err, &e) && e.peer
}

// notAllowed is implemented by an error of a connection that destination rules refused: when it was
// connected (policy's Control functions), or before that because its name could not be resolved
// (policy.UnresolvedDenyError, for --proxy-deny-unresolved).
type notAllowed interface{ NotAllowed() bool }

// DialCode classifies a failure to connect into a fixed code.
func DialCode(err error) string {
	var na notAllowed
	var dns *net.DNSError
	var errno syscall.Errno
	switch {
	case errors.As(err, &na) && na.NotAllowed():
		return CodeNotAllowed
	case errors.Is(err, context.DeadlineExceeded) || os.IsTimeout(err):
		return CodeTimeout
	case errors.As(err, &dns):
		return CodeNoName
	case errors.As(err, &errno):
		// 10061, 10051 and 10065 are the Windows WSAECONNREFUSED, WSAENETUNREACH and WSAEHOSTUNREACH.
		switch errno {
		case syscall.ECONNREFUSED, 10061:
			return CodeRefused
		case syscall.ENETUNREACH, syscall.EHOSTUNREACH, 10051, 10065:
			return CodeUnreachable
		}
	}
	return CodeFailed
}

// ListenCode classifies a failure to listen into a fixed code.
func ListenCode(err error) string {
	var errno syscall.Errno
	if errors.As(err, &errno) {
		// 10048 and 10013 are the Windows WSAEADDRINUSE and WSAEACCES.
		switch errno {
		case syscall.EADDRINUSE, 10048:
			return CodeInUse
		case syscall.EACCES, 10013:
			return CodePermission
		}
	}
	return CodeFailed
}
