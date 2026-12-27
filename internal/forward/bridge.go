package forward

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"slices"
	"strconv"
	"sync"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// dialTimeout bounds connecting a forwarded connection.
const dialTimeout = 30 * time.Second

// Event is a connection result in forward_status.
type Event struct {
	channel.ConnEvent
	ForwardID uint64 `json:"forward_id"`
	Direction string `json:"direction"`
}

// Connection is an open forwarded connection in forward_status.
type Connection struct {
	channel.OpenConnection
	ForwardID uint64 `json:"forward_id"`
	Direction string `json:"direction" jsonschema:"local, remote or socks"`
}

// Info describes one forward.
type Info struct {
	ForwardID         uint64 `json:"forward_id"`
	Direction         string `json:"direction" jsonschema:"local, remote or socks"`
	Persistent        bool   `json:"persistent" jsonschema:"defined by bridge options; forward_close cannot close it"`
	ListenAddress     string `json:"listen_address" jsonschema:"on this machine for local and socks, on the target for remote"`
	ListenPort        int    `json:"listen_port"`
	Host              string `json:"host,omitempty" jsonschema:"destination (local: as seen from the target; remote: as seen from this machine)"`
	Port              int    `json:"port,omitempty"`
	ActiveConnections int    `json:"active_connections"`
}

// OpenInput is the input of forward_open.
type OpenInput struct {
	Direction     string `json:"direction" jsonschema:"local (listen here, connect from the target), remote (listen on the target, connect from here) or socks (SOCKS5 here, connect from the target)"`
	ListenAddress string `json:"listen_address,omitempty" jsonschema:"127.0.0.1 (default) or ::1"`
	ListenPort    int    `json:"listen_port,omitempty" jsonschema:"listen port; 0 (default) picks a free port"`
	Host          string `json:"host,omitempty" jsonschema:"destination host; required for local and remote, not allowed for socks"`
	Port          int    `json:"port,omitempty" jsonschema:"destination port; required for local and remote, not allowed for socks"`
}

// CloseInput is the input of forward_close.
type CloseInput struct {
	ForwardID uint64 `json:"forward_id"`
}

// StatusInput is the input of forward_status.
type StatusInput = channel.PageInput

// Status is the output of forward_status.
type Status struct {
	State            string   `json:"state"`
	Forwards         []Info   `json:"forwards"`
	LocalAllowHosts  []string `json:"local_allow_hosts" jsonschema:"--forward-local-allow-host rules for tool-created local forwards and SOCKS destinations"`
	RemoteAllowHosts []string `json:"remote_allow_hosts" jsonschema:"--forward-remote-allow-host rules for tool-created remote forwards"`
	LocalDenyHosts   []string `json:"local_deny_hosts" jsonschema:"--forward-local-deny-host rules; they override the allow rules for tool-created local forwards and SOCKS destinations. --forward-local-deny-private CIDRs are included when that flag is on"`
	RemoteDenyHosts  []string `json:"remote_deny_hosts" jsonschema:"--forward-remote-deny-host rules; they override the allow rules for tool-created remote forwards"`
	// LocalDenyPrivate reports --forward-local-deny-private. Its ranges are part of local_deny_hosts
	// and are sent to the target, which enforces them on the address it dials.
	LocalDenyPrivate bool         `json:"local_deny_private,omitempty" jsonschema:"--forward-local-deny-private is on; loopback, link-local, private and unspecified addresses are refused for local forwards and SOCKS, including on the target"`
	Connections      []Connection `json:"connections" jsonschema:"open forwarded connections of every forward, in connection_id order"`
	channel.Recent[Event]
}

type forward struct {
	id         uint64
	spec       Spec
	persistent bool
	listener   net.Listener // local and SOCKS forwards, within the connection limit
	mu         sync.Mutex
	conns      map[net.Conn]struct{} // every socket and stream to close with the forward
	active     int                   // forwarded connections
	closed     bool
}

func (f *forward) track(c net.Conn) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed {
		return false
	}
	f.conns[c] = struct{}{}
	return true
}
func (f *forward) untrack(c net.Conn) {
	f.mu.Lock()
	delete(f.conns, c)
	f.mu.Unlock()
}
func (f *forward) count(delta int) {
	f.mu.Lock()
	f.active += delta
	f.mu.Unlock()
}

// close stops listening and ends every connection of the forward.
func (f *forward) close() {
	f.mu.Lock()
	f.closed = true
	conns := f.conns
	f.conns = map[net.Conn]struct{}{}
	f.mu.Unlock()
	if f.listener != nil {
		f.listener.Close()
	}
	for c := range conns {
		c.Close()
	}
}

// Manager is the bridge side: it owns listeners, tool-created forwards and diagnostics.
type Manager struct {
	allowLocal, allowRemote policy.HostRules
	denyLocal, denyRemote   policy.HostRules // override the allow rules
	// localDenyPrivate is --forward-local-deny-private. The ranges are merged into denyLocal.
	localDenyPrivate bool
	history          channel.History[Event]
	established      channel.OpenTable[openConnection]
	// dial connects remote forwards to their destinations on this machine, never through a proxy.
	dial    func(ctx context.Context, network, addr string) (net.Conn, error)
	timeout time.Duration

	listenMu sync.Mutex // keeps remote forward IDs increasing in listen order
	mu       sync.Mutex
	next     uint64
	pending  int
	forwards map[uint64]*forward
	peer     channel.Peer
	ids      *channel.ConnectionIDs // shared with the other features once registered
	shutdown bool

	// reconnect is set by SetReconnect: the manager then outlives the connection it was attached to.
	// skipped receives each remote forward that could not be listened on again. setups counts the
	// connections whose remote forwards were listened on; attached tells that the local listeners
	// accept.
	reconnect bool
	skipped   func(Info, error)
	setups    int
	attached  bool
}

// openConnection is an established connection of forward f.
type openConnection struct {
	traffic *channel.Traffic
	f       *forward
}

// NewManager validates persistent forwards and tool rules. The deny rules override the allow rules
// for forward_open and SOCKS destinations. The bridge checks persistent forwards against neither, but
// the target applies the CIDR deny rules of denyLocal to persistent local forwards too (see open);
// no destination rule applies to persistent remote forwards.
func NewManager(specs []Spec, allowLocal, allowRemote, denyLocal, denyRemote []string) (*Manager, error) {
	local, err := policy.ParseHostRules("--forward-local-allow-host", allowLocal, false)
	if err != nil {
		return nil, err
	}
	remote, err := policy.ParseHostRules("--forward-remote-allow-host", allowRemote, false)
	if err != nil {
		return nil, err
	}
	dLocal, err := policy.ParseHostRules("--forward-local-deny-host", denyLocal, false)
	if err != nil {
		return nil, err
	}
	dRemote, err := policy.ParseHostRules("--forward-remote-deny-host", denyRemote, false)
	if err != nil {
		return nil, err
	}
	if len(specs) > channel.MaxForwards {
		return nil, fmt.Errorf("at most %d forwards per session", channel.MaxForwards)
	}
	m := &Manager{allowLocal: local, allowRemote: remote, denyLocal: dLocal, denyRemote: dRemote, forwards: map[uint64]*forward{}, dial: (&net.Dialer{}).DialContext, timeout: dialTimeout, ids: new(channel.ConnectionIDs)}
	for _, s := range specs {
		if s.Direction == SOCKS && local.Empty() {
			return nil, errors.New("--forward-socks requires --forward-local-allow-host (use '*' to allow every destination)")
		}
		m.next++
		m.forwards[m.next] = &forward{id: m.next, spec: s, persistent: true, conns: map[net.Conn]struct{}{}}
	}
	return m, nil
}

// PinLocalPrivateDeny merges PrivateHostRules into the local deny rules. Call it before the
// manager is shared. The ranges stay in local_deny_hosts and are sent on every local and SOCKS
// dial so the target enforces them on the address it connects to. Persistent forwards are not
// checked on the bridge, but a CIDR in the merged list is still enforced on the target.
func (m *Manager) PinLocalPrivateDeny() {
	if m.localDenyPrivate {
		return
	}
	m.localDenyPrivate = true
	m.denyLocal = m.denyLocal.Merge(policy.PrivateHostRules())
}

// Enabled reports whether any persistent forward or allow rule was given. Deny rules alone enable
// nothing.
func (m *Manager) Enabled() bool { return len(m.forwards) > 0 || m.Tools() }

// Tools reports whether forward_open and forward_close are available.
func (m *Manager) Tools() bool { return !m.allowLocal.Empty() || !m.allowRemote.Empty() }

func (m *Manager) wants(directions ...string) bool {
	for _, f := range m.forwards {
		if slices.Contains(directions, f.spec.Direction) {
			return true
		}
	}
	return false
}

// Register requests the forwarding directions on the bridge's channel options.
func (m *Manager) Register(opt *channel.Options) {
	if !m.allowLocal.Empty() || m.wants(Local, SOCKS) {
		opt.Enable(channel.ForwardLocal)
	}
	if !m.allowRemote.Empty() || m.wants(Remote) {
		opt.Enable(channel.ForwardRemote)
		opt.Handle(channel.KindForward, m.openRemote)
	}
	m.ids = opt.ConnectionIDs()
	opt.OnReport(m.report)
	opt.Setup = m.setup
	opt.OnAttach(m.attach)
}

// Bind listens persistent local and SOCKS forwards; call it before starting the target.
func (m *Manager) Bind() error {
	for _, f := range m.sorted() {
		if f.spec.Direction == Remote {
			continue
		}
		if err := m.listenLocal(f); err != nil {
			m.Close()
			return fmt.Errorf("--forward-%s on %s: %w", f.spec.Direction, f.spec.Address(), err)
		}
	}
	return nil
}

// listenLocal listens a local or SOCKS forward on this machine and records the bound port. A
// connection beyond the connection limit is closed and recorded.
func (m *Manager) listenLocal(f *forward) error {
	l, err := net.Listen("tcp", f.spec.Address())
	if err != nil {
		return err
	}
	f.listener = channel.NewLimiterMax(channel.MaxNonDNSStreams, func() {
		m.record(f, m.ids.Next(), channel.SideBridge, f.spec.Host, f.spec.HostPort, channel.Denied, channel.ReasonLimit)
	}).Listen(l, nil)
	f.spec.Port = l.Addr().(*net.TCPAddr).Port
	return nil
}

// listenRemote asks the target to listen a remote forward and records the bound port.
// The error carries only the fixed failure description.
func (f *forward) listenRemote(ctx context.Context, c *channel.Conn) error {
	port, err := c.Listen(ctx, f.id, f.spec.Bind, f.spec.Port)
	if err != nil {
		return errors.New(listenError(err))
	}
	f.spec.Port = port
	return nil
}

// SetReconnect keeps the forwards when the connection to the target is lost, for a bridge that
// reconnects (--reconnect). Local listeners stay bound. After the next connection is set up, every
// remote forward, those of forward_open included, listens on the target again at the port it had;
// one that cannot is reported to skipped (which may be nil) and left out. Call it before the
// manager is registered.
func (m *Manager) SetReconnect(skipped func(Info, error)) {
	m.mu.Lock()
	m.reconnect, m.skipped = true, skipped
	m.mu.Unlock()
}

func (m *Manager) setup(ctx context.Context, c *channel.Conn) error {
	m.listenMu.Lock()
	defer m.listenMu.Unlock()
	m.mu.Lock()
	again := m.reconnect && m.setups > 0
	m.setups++
	m.mu.Unlock()
	for _, f := range m.sorted() {
		if f.spec.Direction != Remote {
			continue
		}
		if err := f.listenRemote(ctx, c); err != nil {
			if again && ctx.Err() == nil {
				// The forward stays registered, but nothing listens for it on the target.
				if m.skipped != nil {
					m.skipped(f.info(), err)
				}
				continue
			}
			return fmt.Errorf("--forward-remote on target %s: listen failed: %s", f.spec.Address(), err)
		}
	}
	return nil
}

func (m *Manager) attach(c *channel.Conn) {
	m.peer.Attach(c)
	m.mu.Lock()
	first, keep := !m.attached, m.reconnect
	m.attached = true
	m.mu.Unlock()
	if first {
		for _, f := range m.sorted() {
			if f.listener != nil {
				go m.accept(f)
			}
		}
	}
	if !keep {
		go func() { <-c.Done(); m.Close() }()
	}
}

// Close ends every forward; it runs when the session ends.
func (m *Manager) Close() {
	m.mu.Lock()
	m.shutdown = true
	fs := make([]*forward, 0, len(m.forwards))
	for _, f := range m.forwards {
		fs = append(fs, f)
	}
	m.mu.Unlock()
	for _, f := range fs {
		f.close()
	}
}

func (m *Manager) sorted() []*forward {
	m.mu.Lock()
	defer m.mu.Unlock()
	fs := make([]*forward, 0, len(m.forwards))
	for _, f := range m.forwards {
		fs = append(fs, f)
	}
	slices.SortFunc(fs, func(a, b *forward) int { return int(a.id) - int(b.id) })
	return fs
}

// record adds the one event of connection attempt id. side is where a denial or failure was decided.
func (m *Manager) record(f *forward, id uint64, side, host string, port int, result, reason string) {
	// Reasons are fixed strings; forwarded data is never recorded.
	m.history.Add(func(seq uint64) Event {
		return Event{ConnEvent: channel.NewConnEvent(seq, id, side, host, port, result, reason), ForwardID: f.id, Direction: f.spec.Direction}
	})
	log.Printf("forward: id=%d connection=%d direction=%s host=%q port=%d result=%s side=%s reason=%s", f.id, id, f.spec.Direction, host, port, result, side, reason)
}

// relay records the established connection id of f to host:port, relays a to b (the destination
// side) while listing it in connections, and records its closed event.
func (m *Manager) relay(f *forward, id uint64, host string, port int, a, b net.Conn) {
	m.record(f, id, "", host, port, channel.Allowed, channel.ReasonEstablished)
	t := channel.NewTraffic(id, host, port)
	m.established.Put(id, openConnection{traffic: t, f: f})
	reason := pipe(a, b, t)
	m.established.Delete(id)
	// Closing the forward or ending the session closes the connections on this side. Relay does not
	// tell which of the two it was, so that is decided here; a connection that ended for another
	// reason at the same time is also recorded as session ended or forward closed.
	switch {
	case m.ended():
		reason = channel.ReasonSessionEnded
	case f.isClosed():
		reason = channel.ReasonForwardClosed
	case reason == "":
		reason = channel.ReasonClosedByPeer
	}
	var e Event
	m.history.Add(func(seq uint64) Event {
		e = Event{ConnEvent: t.Close(seq, reason), ForwardID: f.id, Direction: f.spec.Direction}
		return e
	})
	log.Printf("forward: id=%d connection=%d direction=%s host=%q port=%d result=%s reason=%s duration_ms=%d bytes_to_destination=%d bytes_from_destination=%d", f.id, id, f.spec.Direction, host, port, channel.Closed, reason, *e.DurationMS, *e.BytesToDestination, *e.BytesFromDestination)
}

// ended reports whether the session has ended.
func (m *Manager) ended() bool {
	m.mu.Lock()
	shutdown := m.shutdown
	m.mu.Unlock()
	return shutdown || m.peer.Ended()
}

func (f *forward) isClosed() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.closed
}

// openSide tells where the failure of a stream the bridge opened to the target was decided.
func openSide(err error) string {
	if channel.FromPeer(err) {
		return channel.SideTarget
	}
	return channel.SideBridge
}

func (m *Manager) lookup(id uint64) *forward {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.forwards[id]
}

// report records the connection limit reached for a remote forward, on the target when it accepted
// the connection or on the bridge when the target opened the stream.
func (m *Manager) report(kind, side string, f channel.Frame) {
	if kind != "limit" || f.Forward == 0 || f.Kind != "" && f.Kind != channel.KindForward {
		return
	}
	if fw := m.lookup(f.Forward); fw != nil && fw.spec.Direction == Remote {
		m.record(fw, m.ids.Next(), side, fw.spec.Host, fw.spec.HostPort, channel.Denied, channel.ReasonLimit)
	}
}

func (m *Manager) accept(f *forward) {
	for {
		c, err := f.listener.Accept()
		if err != nil {
			return
		}
		go m.serve(f, c)
	}
}

func (m *Manager) serve(f *forward, c net.Conn) {
	defer c.Close()
	if !f.track(c) {
		return
	}
	defer f.untrack(c)
	f.count(1)
	defer f.count(-1)
	id := m.ids.Next()
	if f.spec.Direction == SOCKS {
		m.socks(f, id, c)
		return
	}
	remote, err := m.open(f, channel.KindForward, f.spec.Host, f.spec.HostPort)
	if err != nil {
		result, reason := channel.Describe(channel.Code(err))
		m.record(f, id, openSide(err), f.spec.Host, f.spec.HostPort, result, reason)
		return
	}
	if f.track(remote) {
		defer f.untrack(remote)
	} else {
		// The forward closed while the stream opened: the connection is established and ends at once.
		remote.Close()
	}
	m.relay(f, id, f.spec.Host, f.spec.HostPort, c, remote)
}

func (m *Manager) open(f *forward, kind, host string, port int) (net.Conn, error) {
	conn := m.peer.Conn()
	if conn == nil {
		return nil, &channel.Error{Code: channel.CodeClosed}
	}
	ctx, cancel := context.WithTimeout(context.Background(), m.timeout)
	defer cancel()
	opt := channel.DialOptions{Kind: kind, Host: host, Port: port, Forward: f.id}
	// Only CIDRs cross the channel. For forward_open and SOCKS, this side has already applied all
	// deny rules; the target resolves the name again and must apply the CIDRs itself. A persistent
	// local forward is not checked on this side, so only the CIDRs apply to it, on the target.
	if kind == channel.KindForward || kind == channel.KindSOCKS {
		opt.DenyCIDRs = m.denyLocal.CIDRSpecs()
	}
	return conn.DialOptions(ctx, opt)
}

// openRemote connects a remote forward accepted on the target to its registered destination.
func (m *Manager) openRemote(ctx context.Context, in *channel.Incoming) {
	f := m.lookup(in.Forward)
	if f == nil || f.spec.Direction != Remote {
		in.Reject(channel.CodeClosed)
		return
	}
	id := m.ids.Next()
	in.Answer(ctx, channel.Answer{
		Timeout: m.timeout,
		Dial: func(ctx context.Context) (net.Conn, error) {
			// A forward opened with forward_open that only a CIDR rule permits is checked again on the
			// address connected to; forwards given as bridge options are not restricted.
			if !f.persistent {
				if control := policy.Controls(m.allowRemote.Control(f.spec.Host, f.spec.HostPort), m.denyRemote.DenyControl()); control != nil {
					return policy.DialContext(ctx, net.Dialer{}, control, "tcp", f.spec.destination())
				}
			}
			return m.dial(ctx, "tcp", f.spec.destination())
		},
		Failed: func(err error) string {
			code := channel.DialCode(err)
			result, reason := channel.Describe(code)
			m.record(f, id, channel.SideBridge, f.spec.Host, f.spec.HostPort, result, reason)
			return code
		},
		Hold: func(external net.Conn) (func(), string) {
			if !f.track(external) {
				return nil, channel.CodeClosed
			}
			f.count(1)
			return func() {
				f.count(-1)
				f.untrack(external)
			}, ""
		},
		Relay: func(stream, external net.Conn) {
			m.relay(f, id, f.spec.Host, f.spec.HostPort, stream, external)
		},
	})
}

// Open creates a forward for forward_open.
func (m *Manager) Open(ctx context.Context, in OpenInput) (Info, error) {
	s := Spec{Direction: in.Direction, Port: in.ListenPort, Host: in.Host, HostPort: in.Port}
	var rules, deny policy.HostRules
	var option string
	switch in.Direction {
	case Local, SOCKS:
		rules, deny, option = m.allowLocal, m.denyLocal, "--forward-local-allow-host"
	case Remote:
		rules, deny, option = m.allowRemote, m.denyRemote, "--forward-remote-allow-host"
	default:
		return Info{}, failure.Errorf(failure.Invalid, "direction must be local, remote or socks")
	}
	if rules.Empty() {
		return Info{}, failure.Errorf(failure.Denied, "%s forwards require bridge %s", in.Direction, option)
	}
	var err error
	if s.Bind, err = listenAddress(in.ListenAddress); err != nil {
		return Info{}, err
	}
	if s.Port < 0 || s.Port > 65535 {
		return Info{}, failure.Errorf(failure.Invalid, "listen_port must be 0 to 65535")
	}
	if in.Direction == SOCKS {
		if in.Host != "" || in.Port != 0 {
			return Info{}, failure.Errorf(failure.Invalid, "host and port are not allowed for socks; SOCKS clients choose destinations per connection")
		}
	} else {
		if s.Host, err = parseHost(bracket(in.Host)); err != nil {
			return Info{}, err
		}
		if s.HostPort < 1 || s.HostPort > 65535 {
			return Info{}, failure.Errorf(failure.Invalid, "port must be 1 to 65535")
		}
		res := policy.NewResolution(s.Host) // the deny and allow checks judge the same addresses
		if deny.TouchesWith(res, s.HostPort) || !rules.MatchWith(res, s.HostPort) {
			return Info{}, failure.Errorf(failure.Denied, "destination %s is not allowed by %s (allowed: %s)", s.destination(), option, rules)
		}
	}
	if err = m.reserve(); err != nil {
		return Info{}, err
	}
	defer m.release()
	conn := m.peer.Conn()
	if conn == nil {
		return Info{}, errors.New("session is not ready")
	}
	f := &forward{spec: s, conns: map[net.Conn]struct{}{}}
	if in.Direction == Remote {
		m.listenMu.Lock()
		defer m.listenMu.Unlock()
		f.id = m.allocate()
		if err := f.listenRemote(ctx, conn); err != nil {
			return Info{}, fmt.Errorf("listen on target %s: %s", s.Address(), err)
		}
	} else {
		if err := m.listenLocal(f); err != nil {
			return Info{}, fmt.Errorf("listen on %s: %w", s.Address(), err)
		}
		f.id = m.allocate()
	}
	m.mu.Lock()
	if m.shutdown {
		m.mu.Unlock()
		f.close()
		return Info{}, errors.New("session ended")
	}
	m.forwards[f.id] = f
	m.mu.Unlock()
	if f.listener != nil {
		go m.accept(f)
	}
	return f.info(), nil
}

// listenError describes a target's listen failure. The bridge does not know the target's
// permitted ports, so a refusal points to where they are reported.
func listenError(err error) string {
	if channel.Code(err) == channel.CodeNotAllowed {
		return "listen port not allowed by target (see sys_get_info restrictions)"
	}
	return err.Error()
}

func bracket(h string) string {
	if ip := net.ParseIP(h); ip != nil && ip.To4() == nil {
		return "[" + h + "]"
	}
	return h
}

func (m *Manager) allocate() uint64 {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.next++
	return m.next
}

func (m *Manager) reserve() error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.forwards)+m.pending >= channel.MaxForwards {
		return failure.Errorf(failure.Invalid, "at most %d forwards per session; close one with forward_close", channel.MaxForwards)
	}
	m.pending++
	return nil
}

func (m *Manager) release() {
	m.mu.Lock()
	m.pending--
	m.mu.Unlock()
}

// CloseForward removes a tool-created forward and ends its connections.
func (m *Manager) CloseForward(id uint64) error {
	conn := m.peer.Conn()
	m.mu.Lock()
	f := m.forwards[id]
	switch {
	case f == nil:
		m.mu.Unlock()
		return failure.Errorf(failure.Missing, "unknown forward_id %d", id)
	case f.persistent:
		m.mu.Unlock()
		return failure.Errorf(failure.Denied, "forward %d is defined by bridge options and cannot be closed", id)
	}
	delete(m.forwards, id)
	m.mu.Unlock()
	if f.spec.Direction == Remote && conn != nil {
		conn.Unlisten(id)
	}
	f.close()
	return nil
}

func (f *forward) info() Info {
	f.mu.Lock()
	active := f.active
	f.mu.Unlock()
	return Info{ForwardID: f.id, Direction: f.spec.Direction, Persistent: f.persistent, ListenAddress: f.spec.Bind, ListenPort: f.spec.Port, Host: f.spec.Host, Port: f.spec.HostPort, ActiveConnections: active}
}

// Status returns forwards, rules, open connections and recent connection events.
func (m *Manager) Status(in StatusInput) (Status, error) {
	state, recent, err := channel.Snapshot(&m.history, &m.peer, in)
	if err != nil {
		return Status{}, err
	}
	o := Status{State: state, Forwards: []Info{}, LocalAllowHosts: m.allowLocal.Specs(), RemoteAllowHosts: m.allowRemote.Specs(), LocalDenyHosts: m.denyLocal.Specs(), RemoteDenyHosts: m.denyRemote.Specs(), LocalDenyPrivate: m.localDenyPrivate, Connections: []Connection{}, Recent: recent}
	for _, f := range m.sorted() {
		o.Forwards = append(o.Forwards, f.info())
	}
	now := time.Now()
	for _, c := range m.established.List() {
		o.Connections = append(o.Connections, Connection{OpenConnection: c.traffic.Snapshot(now), ForwardID: c.f.id, Direction: c.f.spec.Direction})
	}
	return o, nil
}

// Describe summarizes a forward for the bridge's instructions.
func (i Info) Describe() string {
	switch i.Direction {
	case SOCKS:
		return fmt.Sprintf("socks %s", net.JoinHostPort(i.ListenAddress, strconv.Itoa(i.ListenPort)))
	case Remote:
		return fmt.Sprintf("remote target %s -> %s", net.JoinHostPort(i.ListenAddress, strconv.Itoa(i.ListenPort)), net.JoinHostPort(i.Host, strconv.Itoa(i.Port)))
	}
	return fmt.Sprintf("local %s -> target %s", net.JoinHostPort(i.ListenAddress, strconv.Itoa(i.ListenPort)), net.JoinHostPort(i.Host, strconv.Itoa(i.Port)))
}
