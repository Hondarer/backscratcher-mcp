package channel

import (
	"cmp"
	"slices"
	"sync"
	"sync/atomic"
	"time"
)

// Parts shared by the bridge's status tools (proxy_status, forward_status, dns_status) and by the
// audit records of the features that ride on the channel.

// Results recorded for a connection attempt in diagnostics and audit logs. Closed is the second
// event of an established connection, recorded when it ends (status tools only).
const (
	Allowed = "allowed"
	Denied  = "denied"
	Failed  = "failed"
	Closed  = "closed"
)

// Fixed reasons shared by port forwarding and the client proxy. Reasons never carry raw network
// errors, which could contain credentials.
const (
	ReasonEstablished = "connection established"
	ReasonNotAllowed  = "destination not allowed"
	ReasonLimit       = "connection limit reached"
)

// Fixed reasons of the closed event of an established connection.
const (
	ReasonClosedByPeer  = "closed by peer"   // either end closed normally
	ReasonReset         = "connection reset" // a connection was cut off, or a read or write failed
	ReasonIdle          = "idle timeout"     // the HTTP proxy's limit on time without traffic
	ReasonForwardClosed = "forward closed"   // forward_close, or the end of the forward
	ReasonSessionEnded  = "session ended"
)

// Describe maps a failure code to the result and the fixed reason recorded for it.
func Describe(code string) (result, reason string) {
	switch code {
	case CodeNotAllowed:
		return Denied, ReasonNotAllowed
	case CodeLimit:
		return Denied, ReasonLimit
	case CodeClosed:
		return Denied, ReasonForwardClosed
	case CodeRefused:
		return Failed, "connection refused"
	case CodeUnreachable:
		return Failed, "host unreachable"
	case CodeNoName:
		return Failed, "name not resolved"
	case CodeTimeout:
		return Failed, "connection timeout"
	}
	return Failed, "connection failed"
}

// EventHead starts every status event with its sequence number and time.
type EventHead struct {
	Seq  uint64 `json:"seq"`
	Time string `json:"time"`
}

// NewEventHead stamps the event numbered seq with the current time.
func NewEventHead(seq uint64) EventHead {
	return EventHead{Seq: seq, Time: time.Now().Format(time.RFC3339)}
}

// Outcome is the destination and result of one connection attempt (see Describe).
type Outcome struct {
	Host   string `json:"host,omitempty"`
	Port   int    `json:"port,omitempty"`
	Result string `json:"result" jsonschema:"allowed, denied or failed for an attempt; closed for the end of an established connection"`
	Reason string `json:"reason"`
}

// Traffic is an established connection that a status tool lists while it is open: its
// destination, when it was established, and the bytes relayed in each direction with the time the
// last ones went through. The counters are atomic so that counting adds no lock to the relay.
type Traffic struct {
	ID              uint64
	Host            string
	Port            int
	opened          atomic.Int64 // UnixNano
	last            atomic.Int64 // UnixNano of the last data in either direction
	toDestination   atomic.Int64
	fromDestination atomic.Int64
}

// NewTraffic starts the record of connection id to host:port, established now.
func NewTraffic(id uint64, host string, port int) *Traffic {
	t := &Traffic{ID: id, Host: host, Port: port}
	t.Start()
	return t
}

// Start marks the connection established now; the bytes counted before are kept.
func (t *Traffic) Start() {
	now := time.Now().UnixNano()
	t.opened.Store(now)
	t.last.Store(now)
}

// Count adds bytes relayed outside Relay, to or from the destination.
func (t *Traffic) Count(toDestination, fromDestination int) {
	now := time.Now().UnixNano()
	if toDestination > 0 {
		t.toDestination.Add(int64(toDestination))
		t.last.Store(now)
	}
	if fromDestination > 0 {
		t.fromDestination.Add(int64(fromDestination))
		t.last.Store(now)
	}
}

// OpenConnection is an entry of a status tool's connections list.
type OpenConnection struct {
	ConnectionID         uint64 `json:"connection_id" jsonschema:"the connection_id of the connection's events"`
	Host                 string `json:"host,omitempty" jsonschema:"destination host"`
	Port                 int    `json:"port,omitempty" jsonschema:"destination port"`
	Opened               string `json:"opened" jsonschema:"when the connection was established (RFC 3339)"`
	AgeMS                int64  `json:"age_ms" jsonschema:"milliseconds since the connection was established"`
	IdleMS               int64  `json:"idle_ms" jsonschema:"milliseconds since data last went through in either direction"`
	BytesToDestination   int64  `json:"bytes_to_destination" jsonschema:"bytes relayed to the destination"`
	BytesFromDestination int64  `json:"bytes_from_destination" jsonschema:"bytes relayed back from the destination"`
}

// Snapshot returns the list entry of the connection at now.
func (t *Traffic) Snapshot(now time.Time) OpenConnection {
	opened := time.Unix(0, t.opened.Load())
	last := time.Unix(0, max(t.last.Load(), t.opened.Load()))
	return OpenConnection{
		ConnectionID: t.ID, Host: t.Host, Port: t.Port, Opened: opened.Format(time.RFC3339),
		AgeMS: max(now.Sub(opened).Milliseconds(), 0), IdleMS: max(now.Sub(last).Milliseconds(), 0),
		BytesToDestination: t.toDestination.Load(), BytesFromDestination: t.fromDestination.Load(),
	}
}

// Close builds the closed event numbered seq of the connection, which ended for reason.
func (t *Traffic) Close(seq uint64, reason string) ConnEvent {
	e := NewConnEvent(seq, t.ID, "", t.Host, t.Port, Closed, reason)
	duration := max(time.Since(time.Unix(0, t.opened.Load())).Milliseconds(), 0)
	to, from := t.toDestination.Load(), t.fromDestination.Load()
	e.DurationMS, e.BytesToDestination, e.BytesFromDestination = &duration, &to, &from
	return e
}

// OpenTable holds the established connections of a feature, keyed by connection ID, with a value
// of type T that describes each one.
type OpenTable[T any] struct {
	mu sync.Mutex
	m  map[uint64]T
}

// Put adds or replaces connection id.
func (o *OpenTable[T]) Put(id uint64, v T) {
	o.mu.Lock()
	if o.m == nil {
		o.m = map[uint64]T{}
	}
	o.m[id] = v
	o.mu.Unlock()
}

// Delete removes connection id.
func (o *OpenTable[T]) Delete(id uint64) {
	o.mu.Lock()
	delete(o.m, id)
	o.mu.Unlock()
}

// List returns the connections in connection ID order.
func (o *OpenTable[T]) List() []T {
	o.mu.Lock()
	ids := make([]uint64, 0, len(o.m))
	for id := range o.m {
		ids = append(ids, id)
	}
	slices.SortFunc(ids, cmp.Compare)
	out := make([]T, 0, len(ids))
	for _, id := range ids {
		out = append(out, o.m[id])
	}
	o.mu.Unlock()
	return out
}

// Recent ends a bridge status tool's output: open streams and a page of recent events.
type Recent[T any] struct {
	ActiveConnections int    `json:"active_connections" jsonschema:"open channel streams of the session, all features included"`
	Events            []T    `json:"events"`
	NextSeq           uint64 `json:"next_seq"`
	Truncated         bool   `json:"truncated"`
}

// Snapshot pages h after in.AfterSeq and reports the session state of p.
func Snapshot[T any](h *History[T], p *Peer, in PageInput) (state string, r Recent[T], err error) {
	if r.Events, r.NextSeq, r.Truncated, err = h.Page(in.AfterSeq, in.MaxEvents); err != nil {
		return "", Recent[T]{}, err
	}
	state, r.ActiveConnections = p.State()
	return state, r, nil
}

// PageInput is the paging input of the bridge's status tools.
type PageInput struct {
	AfterSeq  uint64 `json:"after_seq,omitempty"`
	MaxEvents int    `json:"max_events,omitempty" jsonschema:"max events to return (default 20, max 100; larger values are an error)"`
}

// Peer holds the connection a bridge-side component was attached to, for its status tools.
type Peer struct {
	mu sync.Mutex
	c  *Conn
}

// Attach records the session connection.
func (p *Peer) Attach(c *Conn) {
	p.mu.Lock()
	p.c = c
	p.mu.Unlock()
}

// Conn returns the attached connection, or nil before the session is ready.
func (p *Peer) Conn() *Conn {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.c
}

// Ended reports whether the attached session has ended.
func (p *Peer) Ended() bool {
	if c := p.Conn(); c != nil {
		select {
		case <-c.Done():
			return true
		default:
		}
	}
	return false
}

// State reports "ready" and the open stream count while the session is up, else "disconnected".
func (p *Peer) State() (state string, active int) {
	if c := p.Conn(); c != nil {
		select {
		case <-c.Done():
		default:
			return "ready", c.Active()
		}
	}
	return "disconnected", 0
}
