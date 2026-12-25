package forward

import (
	"context"
	"net"
	"slices"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// RemoteForward is a remote forward listening on the target.
type RemoteForward struct {
	ForwardID uint64 `json:"forward_id"`
	Address   string `json:"address"`
}

// TargetInfo is the forwarding state reported by sys_get_info.
type TargetInfo struct {
	Local          bool
	Remote         bool
	RemoteForwards []RemoteForward
	// RemotePorts limits the ports remote forwards listen on; nil permits any port.
	RemotePorts policy.Ports
}

// Target is the target side: it connects local forwards and SOCKS, and listens remote forwards.
type Target struct {
	local, remote bool
	ports         policy.Ports
	policy        *policy.Policy
	audit         *audit.Logger
	dial          func(ctx context.Context, network, addr string) (net.Conn, error)
	timeout       time.Duration
	mu            sync.Mutex
	listeners     map[uint64]*targetListener
	// unlistenMu serializes unlisten so that Close can wait for one a closed connection started.
	unlistenMu sync.Mutex
}

type targetListener struct {
	addr string
	l    net.Listener
}

// TargetOptions configures a Target.
type TargetOptions struct {
	Local       bool           // permit local forwards and SOCKS (--permit-forward-local)
	Remote      bool           // permit remote forwards (--permit-forward-remote)
	RemotePorts policy.Ports   // ports remote forwards may listen on (--forward-remote-allow-port); nil permits any
	Policy      *policy.Policy // applies --allow-host to destinations
	Audit       *audit.Logger
}

// NewTarget creates the target side of port forwarding.
func NewTarget(opt TargetOptions) *Target {
	return &Target{local: opt.Local, remote: opt.Remote, ports: opt.RemotePorts, policy: opt.Policy, audit: opt.Audit, dial: opt.Policy.DialContext, timeout: dialTimeout, listeners: map[uint64]*targetListener{}}
}

// Register permits the directions on the target's channel options.
func (t *Target) Register(opt *channel.Options) {
	if t.local {
		opt.Enable(channel.ForwardLocal)
		opt.Handle(channel.KindForward, t.open)
		opt.Handle(channel.KindSOCKS, t.open)
	}
	if t.remote {
		opt.Enable(channel.ForwardRemote)
		opt.Listen = t.listen
		opt.Unlisten = t.unlisten
	}
}

func (t *Target) auditEvent(msg string, attrs ...any) {
	if t.audit != nil {
		t.audit.Event(msg, attrs...)
	}
}

// open connects a local forward or SOCKS stream from the bridge to its destination.
func (t *Target) open(ctx context.Context, in *channel.Incoming) {
	direction := Local
	if in.Kind == channel.KindSOCKS {
		direction = SOCKS
	}
	recordConnect := func(result, reason string) {
		t.auditEvent("forward_connect", "direction", direction, "forward_id", in.Forward, "host", in.Host, "port", in.Port, "result", result, "reason", reason)
	}
	// The local policy and the bridge's CIDRs judge the same addresses of the name: it is resolved
	// once for this connection.
	res := policy.NewResolution(in.Host)
	if t.policy != nil {
		if err := t.policy.CheckHostWith(res, in.Port); err != nil {
			recordConnect(channel.Denied, channel.ReasonNotAllowed)
			in.Reject(channel.CodeNotAllowed)
			return
		}
	}
	// CIDRs the bridge asked us to enforce. A name it allowed can resolve differently here.
	// An unparsable list fails closed: the dial must not proceed without the check.
	bridgeDeny, err := bridgeDenyRules(in.DenyCIDRs)
	if err != nil || bridgeDeny.TouchesWith(res, in.Port) {
		recordConnect(channel.Denied, channel.ReasonNotAllowed)
		in.Reject(channel.CodeNotAllowed)
		return
	}
	in.Answer(ctx, channel.Answer{
		Timeout: t.timeout,
		Dial: func(ctx context.Context) (net.Conn, error) {
			return t.dialDestination(ctx, in.Host, in.Port, bridgeDeny)
		},
		Failed: func(err error) string {
			// Denied when the target policy (--allow-host, --deny-private) or a CIDR from the bridge
			// refused the address actually connected to, failed otherwise.
			code := channel.DialCode(err)
			recordConnect(channel.Describe(code))
			return code
		},
		Relay: func(stream, external net.Conn) {
			recordConnect(channel.Allowed, channel.ReasonEstablished)
			pipe(stream, external, nil)
		},
	})
}

// bridgeDenyRules parses CIDRs the bridge attached to an open. Empty is no extra deny.
func bridgeDenyRules(specs []string) (policy.HostRules, error) {
	if len(specs) == 0 {
		return policy.HostRules{}, nil
	}
	return policy.ParseCIDRRules(specs)
}

// dialDestination connects to host:port. With no bridge CIDRs it uses t.dial, which is the
// target policy (and what tests replace). Bridge CIDRs are applied with the policy control
// on the address actually dialed, including when a host-name allow rule matched the name.
func (t *Target) dialDestination(ctx context.Context, host string, port int, bridgeDeny policy.HostRules) (net.Conn, error) {
	addr := net.JoinHostPort(host, strconv.Itoa(port))
	if bridgeDeny.Empty() {
		return t.dial(ctx, "tcp", addr)
	}
	var base func(network, address string, c syscall.RawConn) error
	if t.policy != nil {
		base = t.policy.Control(host, port)
	}
	control := policy.Controls(base, bridgeDeny.DenyControl())
	return policy.DialContext(ctx, net.Dialer{Timeout: t.timeout}, control, "tcp", addr)
}

func (t *Target) listen(c *channel.Conn, id uint64, bind string, port int) (int, error) {
	addr := net.JoinHostPort(bind, strconv.Itoa(port))
	if port != 0 && !t.ports.Contains(port) {
		t.auditEvent("forward_listen", "forward_id", id, "address", addr, "result", channel.Denied, "reason", "listen port not allowed")
		return 0, &channel.Error{Code: channel.CodeNotAllowed}
	}
	l, err := t.bind(bind, port)
	if err != nil {
		code := channel.ListenCode(err)
		t.auditEvent("forward_listen", "forward_id", id, "address", addr, "result", channel.Failed, "reason", dialFailure(code))
		return 0, &channel.Error{Code: code}
	}
	addr = l.Addr().String()
	t.mu.Lock()
	t.listeners[id] = &targetListener{addr: addr, l: l}
	t.mu.Unlock()
	t.auditEvent("forward_listen", "forward_id", id, "address", addr, "result", "ok", "reason", "listening")
	go func() {
		<-c.Done()
		t.unlisten(id)
	}()
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go t.serve(c, id, conn)
		}
	}()
	return l.Addr().(*net.TCPAddr).Port, nil
}

// bind listens on port. With permitted ranges, port 0 takes the first free port in them, in the
// order given, so that the bridge's default of port 0 still works without knowing the ranges.
// Only busy ports are skipped; any other failure ends the search.
func (t *Target) bind(host string, port int) (net.Listener, error) {
	if port != 0 || t.ports == nil {
		return net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	}
	var err error
	for _, r := range t.ports {
		for p := r.Lo; p <= r.Hi; p++ {
			var l net.Listener
			if l, err = net.Listen("tcp", net.JoinHostPort(host, strconv.Itoa(p))); err == nil || channel.ListenCode(err) != channel.CodeInUse {
				return l, err
			}
		}
	}
	return nil, err
}

// serve hands a connection accepted on a remote forward to the bridge, which picks the destination.
func (t *Target) serve(c *channel.Conn, id uint64, conn net.Conn) {
	defer conn.Close()
	// The bridge answers within its own 30 second connect timeout; this only bounds a stalled peer.
	ctx, cancel := context.WithTimeout(context.Background(), 2*t.timeout)
	stream, err := c.Dial(ctx, channel.KindForward, "", 0, id)
	cancel()
	if err != nil {
		if err == channel.ErrLimit {
			c.Report("limit", channel.Frame{Forward: id})
		}
		return
	}
	defer stream.Close()
	pipe(conn, stream, nil)
}

func (t *Target) unlisten(id uint64) {
	t.unlistenMu.Lock()
	defer t.unlistenMu.Unlock()
	t.mu.Lock()
	tl := t.listeners[id]
	delete(t.listeners, id)
	t.mu.Unlock()
	if tl != nil {
		tl.l.Close()
		t.auditEvent("forward_unlisten", "forward_id", id, "address", tl.addr)
	}
}

// Info returns the permitted directions and listening remote forwards.
func (t *Target) Info() TargetInfo {
	t.mu.Lock()
	defer t.mu.Unlock()
	info := TargetInfo{Local: t.local, Remote: t.remote, RemoteForwards: []RemoteForward{}, RemotePorts: t.ports}
	for id, tl := range t.listeners {
		info.RemoteForwards = append(info.RemoteForwards, RemoteForward{ForwardID: id, Address: tl.addr})
	}
	slices.SortFunc(info.RemoteForwards, func(a, b RemoteForward) int { return int(a.ForwardID) - int(b.ForwardID) })
	return info
}

// Close stops all remote forward listeners. When it returns, every listener's forward_unlisten
// record has been written, including one that a closed connection's goroutine was writing.
func (t *Target) Close() {
	t.mu.Lock()
	ids := make([]uint64, 0, len(t.listeners))
	for id := range t.listeners {
		ids = append(ids, id)
	}
	t.mu.Unlock()
	for _, id := range ids {
		t.unlisten(id)
	}
	// A goroutine that removed a listener before the snapshot still holds unlistenMu until it has
	// recorded forward_unlisten; taking the lock waits for it.
	t.unlistenMu.Lock()
	t.unlistenMu.Unlock() //lint:ignore SA2001 the empty critical section waits for a running unlisten
}
