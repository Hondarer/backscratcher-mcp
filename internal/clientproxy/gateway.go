// Package clientproxy carries authenticated HTTP proxy traffic over the client channel.
package clientproxy

import (
	"bufio"
	"context"
	"crypto/tls"
	"encoding/base64"
	"errors"
	"io"
	"log"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// Timeouts of proxied connections.
const (
	dialTimeout = 30 * time.Second // connecting, reading request headers and awaiting responses
	// DefaultIdleTimeout closes a CONNECT tunnel or a plain HTTP body that carries
	// no traffic for this long. It is the default of --proxy-idle-timeout and of a
	// target whose bridge omits proxy_idle. A disabled limit is a zero Gateway.idle,
	// not this value; dialTimeout stays in force either way.
	DefaultIdleTimeout = 5 * time.Minute
	// serverIdleDisabled is the longest plain-HTTP keep-alive window, and the target
	// http.Server.IdleTimeout when the proxy idle limit is disabled. The wait between
	// requests on one client connection stays finite.
	serverIdleDisabled = 90 * time.Second
)

// keepAliveWindow is how long a plain HTTP stream may sit idle between requests.
// It is serverIdleDisabled, or the idle timeout when that limit is enabled and shorter.
// Body and CONNECT relay deadlines stay on idle itself; a disabled idle (0) does not
// shorten this window.
func keepAliveWindow(idle time.Duration) time.Duration {
	if idle > 0 && idle < serverIdleDisabled {
		return idle
	}
	return serverIdleDisabled
}

// reasonAuth records proxy requests that failed authentication on the target.
const reasonAuth = "authentication"

// Event is a connection result in proxy_status.
type Event struct {
	channel.ConnEvent
	Count int `json:"count,omitempty" jsonschema:"authentication failures merged into this event"`
}

// StatusInput is the input of proxy_status.
type StatusInput = channel.PageInput

// Status is the output of proxy_status.
type Status struct {
	Enabled bool   `json:"enabled"`
	State   string `json:"state"`
	// IdleTimeoutMS is the idle limit in milliseconds. 0 means it is disabled.
	IdleTimeoutMS int64 `json:"idle_timeout_ms" jsonschema:"milliseconds without traffic after which a CONNECT tunnel or a plain HTTP body is closed, on both ends; 0 when disabled"`
	Rules
	Connections []channel.OpenConnection `json:"connections" jsonschema:"open proxied connections (HTTP request streams and CONNECT tunnels), in connection_id order"`
	channel.Recent[Event]
}

// Gateway is the bridge side of the HTTP proxy: it checks destinations and connects on the client network.
type Gateway struct {
	rules atomic.Pointer[ruleSet]
	// pinnedDeny is --proxy-deny-private. proxy_rules_update replaces ruleSet.deny only;
	// pinned ranges are merged back on every check, dial, and status snapshot.
	pinnedDeny policy.HostRules
	// denyUnresolved is --proxy-deny-unresolved. It is not part of the dynamic rule set,
	// so proxy_rules_update leaves it in force, as it does for pinnedDeny.
	denyUnresolved bool
	history        channel.History[Event]
	peer           channel.Peer
	ids            *channel.ConnectionIDs // shared with the other features once registered
	proxy          func(*http.Request) (*url.URL, error)
	tlsConfig      *tls.Config
	established    channel.OpenTable[*channel.Traffic]
	// idle is the single idle limit on this side for CONNECT relays and plain HTTP
	// bodies. 0 disables it: no deadline is set. The default is DefaultIdleTimeout.
	// GatewayOptions and tests set it before connections run; dialTimeout is separate.
	// The plain-HTTP keep-alive window is keepAliveWindow(idle), not idle itself.
	idle time.Duration
	// idleMu guards idlePlain, the plain HTTP streams waiting for the next request
	// header. proxy_rules_update closes those and leaves a stream that is inside a
	// request, and every CONNECT tunnel, alone.
	idleMu    sync.Mutex
	idlePlain map[net.Conn]struct{}
}

// GatewayOptions configures proxy destination rules. DenyPrivate pins PrivateHostRules into
// every deny check. The default leaves private and loopback addresses reachable.
// DenyUnresolved refuses a destination name this machine cannot resolve when the request
// goes through an upstream proxy and a deny range is set. The default sends that request
// and records that the ranges were not checked.
//
// IdleTimeout is how long a CONNECT tunnel or a plain HTTP body may go without traffic
// before it is closed. 0 means the default (DefaultIdleTimeout, 5 minutes). NoIdleTimeout
// disables the limit, and then IdleTimeout is ignored: no deadline is set on those
// transfers. Dial and header timeouts stay at dialTimeout either way. A negative
// IdleTimeout is rejected. A positive value below one second is kept on this side;
// the hello carries whole seconds, at least one.
type GatewayOptions struct {
	Allow          []string
	Deny           []string
	DenyPrivate    bool
	DenyUnresolved bool
	IdleTimeout    time.Duration
	NoIdleTimeout  bool
}

// NewGateway initializes proxy destination rules; runtime changes are session-local.
func NewGateway(allow, deny []string) (*Gateway, error) {
	return NewGatewayWith(GatewayOptions{Allow: allow, Deny: deny})
}

// NewGatewayWith initializes proxy destination rules from opt.
func NewGatewayWith(opt GatewayOptions) (*Gateway, error) {
	if len(opt.Allow) == 0 {
		return nil, errors.New("--proxy requires --proxy-allow-host")
	}
	parsed, err := parseRules(opt.Allow, opt.Deny)
	if err != nil {
		return nil, err
	}
	parsed.revision = 1
	var pinned policy.HostRules
	if opt.DenyPrivate {
		pinned = policy.PrivateHostRules()
		parsed.deny = parsed.deny.Without(pinned)
	}
	idle := DefaultIdleTimeout
	switch {
	case opt.NoIdleTimeout:
		idle = 0
	case opt.IdleTimeout < 0:
		return nil, errors.New("proxy idle timeout must not be negative")
	case opt.IdleTimeout > 0:
		idle = opt.IdleTimeout
	}
	gateway := &Gateway{pinnedDeny: pinned, denyUnresolved: opt.DenyUnresolved, ids: new(channel.ConnectionIDs), proxy: snapshotProxy(), tlsConfig: &tls.Config{MinVersion: tls.VersionTLS12}, idle: idle}
	gateway.rules.Store(parsed)
	return gateway, nil
}

// effectiveDeny is the deny list that is enforced: the dynamic rules plus pinned private ranges.
func (g *Gateway) effectiveDeny(user policy.HostRules) policy.HostRules {
	if g == nil {
		return user
	}
	return user.Merge(g.pinnedDeny)
}

// Register enables the HTTP proxy on the bridge's channel options.
func (g *Gateway) Register(opt *channel.Options) {
	opt.Enable(channel.HTTPProxy)
	// 0 announces the limit as disabled (proxy_idle -1). A positive value is
	// announced in whole seconds; this side still enforces g.idle exactly.
	opt.SetProxyIdle(g.idle)
	opt.Handle(channel.KindHTTP, g.open)
	opt.Handle(channel.KindConnect, g.open)
	g.ids = opt.ConnectionIDs()
	opt.OnReport(g.report)
	opt.OnAttach(g.peer.Attach)
}

// allowed reports whether the rules permit host:port, as a decision of its own.
func (g *Gateway) allowed(host string, port int) bool {
	return g.allowedWith(policy.NewResolution(host), port)
}

// allowedWith is allowed for the destination of res. The deny and allow checks share res, so they
// judge the same addresses.
func (g *Gateway) allowedWith(res *policy.Resolution, port int) bool {
	rules := g.rules.Load()
	return !g.effectiveDeny(rules.deny).TouchesWith(res, port) && rules.allow.MatchWith(res, port)
}

// report records the connection limit and authentication failures of proxy requests: reported by
// the target, or the stream limit reached on the bridge when the target opened a proxy stream.
func (g *Gateway) report(kind, side string, f channel.Frame) {
	if f.Forward != 0 || f.Kind != "" && f.Kind != channel.KindHTTP && f.Kind != channel.KindConnect {
		return
	}
	switch kind {
	case "limit":
		g.record(g.ids.Next(), side, f.Host, f.Port, channel.Denied, channel.ReasonLimit)
	case "auth_failed":
		g.record(g.ids.Next(), side, "", 0, channel.Failed, reasonAuth)
	}
}

// record adds the one event of connection attempt id. side is where a denial or failure was
// decided. Consecutive authentication failures are merged into one event with a count.
func (g *Gateway) record(id uint64, side, host string, port int, result, reason string) {
	// Reasons are fixed strings, never raw network errors containing credentials.
	if reason == reasonAuth && g.history.Merge(func(last *Event) bool {
		if last.Reason != reason {
			return false
		}
		last.Count++
		return true
	}) {
		return
	}
	g.history.Add(func(seq uint64) Event {
		return Event{ConnEvent: channel.NewConnEvent(seq, id, side, host, port, result, reason), Count: 1}
	})
	log.Printf("proxy: connection=%d host=%q port=%d result=%s side=%s reason=%s", id, host, port, result, side, reason)
}

// opened records the established connection id to host:port and lists it in connections. Bytes
// counted in t before, on an HTTP request stream, are kept.
func (g *Gateway) opened(t *channel.Traffic) {
	g.record(t.ID, "", t.Host, t.Port, channel.Allowed, channel.ReasonEstablished)
	t.Start()
	g.established.Put(t.ID, t)
}

// closed removes connection t from connections and records its closed event. reason "" is a
// connection closed on this side, by the end of the session or by the other end of the relay.
func (g *Gateway) closed(t *channel.Traffic, reason string) {
	g.established.Delete(t.ID)
	if g.peer.Ended() {
		reason = channel.ReasonSessionEnded
	} else if reason == "" {
		reason = channel.ReasonClosedByPeer
	}
	var e Event
	g.history.Add(func(seq uint64) Event {
		e = Event{ConnEvent: t.Close(seq, reason), Count: 1}
		return e
	})
	log.Printf("proxy: connection=%d host=%q port=%d result=%s reason=%s duration_ms=%d bytes_to_destination=%d bytes_from_destination=%d", t.ID, t.Host, t.Port, channel.Closed, reason, *e.DurationMS, *e.BytesToDestination, *e.BytesFromDestination)
}

// failed records a connection from the bridge that failed and returns its code.
func (g *Gateway) failed(id uint64, in *channel.Incoming, err error) string {
	code := channel.DialCode(err)
	result, reason := channel.Describe(code)
	g.record(id, channel.SideBridge, in.Host, in.Port, result, reason)
	return code
}

// Status returns the proxy state, destination rules, open connections and recent connection events.
func (g *Gateway) Status(in StatusInput) (Status, error) {
	state, recent, err := channel.Snapshot(&g.history, &g.peer, in)
	if err != nil {
		return Status{}, err
	}
	o := Status{Enabled: true, State: state, IdleTimeoutMS: g.idle.Milliseconds(), Rules: g.snapshot(g.rules.Load()), Connections: []channel.OpenConnection{}, Recent: recent}
	now := time.Now()
	for _, t := range g.established.List() {
		o.Connections = append(o.Connections, t.Snapshot(now))
	}
	return o, nil
}
func (g *Gateway) open(ctx context.Context, in *channel.Incoming) {
	id := g.ids.Next()
	// One decision resolves the destination name at most once: the deny, allow and unresolved-name
	// checks all use res.
	res := policy.NewResolution(in.Host)
	if !channel.ValidDestination(in.Host, in.Port) || !g.allowedWith(res, in.Port) {
		g.record(id, channel.SideBridge, in.Host, in.Port, channel.Denied, channel.ReasonNotAllowed)
		in.Reject(channel.CodeNotAllowed)
		return
	}
	// Decided before Accept: a plain HTTP stream is accepted before the destination is
	// dialed, and the target reads the note when Dial returns, for its proxy_connect record.
	if err, note := g.unresolvedWith(res, in.Host, in.Port, in.Kind); err != nil {
		g.record(id, channel.SideBridge, in.Host, in.Port, channel.Denied, err.Error())
		in.Reject(channel.CodeNotAllowed)
		return
	} else if note != "" {
		in.SetOpenReason(note)
	}
	if in.Kind == channel.KindHTTP {
		conn, err := in.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		g.serveHTTP(ctx, conn, in, id)
		return
	}
	in.Answer(ctx, channel.Answer{
		Timeout: dialTimeout,
		Dial: func(ctx context.Context) (net.Conn, error) {
			return g.connect(ctx, in.Host, in.Port)
		},
		Failed: func(err error) string { return g.failed(id, in, err) },
		Hold: func(external net.Conn) (func(), string) {
			stop := context.AfterFunc(ctx, func() { external.Close() })
			return func() { stop() }, ""
		},
		Relay: func(stream, external net.Conn) {
			t := channel.NewTraffic(id, in.Host, in.Port)
			g.opened(t)
			g.closed(t, g.tunnel(stream, external, t))
		},
	})
}

// serveHTTP sends the plain HTTP requests of one stream to f's destination and reuses one
// connection to that destination for requests on the stream. The first request decides the
// first event of the connection: established when a response arrives, failed otherwise. An
// established stream gets its closed event when it ends. Bytes counted for the stream are the
// total of every request on it.
func (g *Gateway) serveHTTP(ctx context.Context, stream net.Conn, f *channel.Incoming, id uint64) {
	recorded := false
	t := channel.NewTraffic(id, f.Host, f.Port)
	c := &countedConn{Conn: stream, t: t}
	reason := channel.ReasonClosedByPeer
	waiting := false
	defer func() {
		if waiting {
			g.setIdlePlain(stream, false)
		}
		if recorded {
			// ctx ends when the client closes the stream, which fails a response in progress with
			// whatever error the transport reports.
			if channel.PeerAborted(stream) {
				reason = channel.ReasonReset
			} else if ctx.Err() != nil {
				reason = ""
			}
			g.closed(t, reason)
		}
	}()
	target := net.JoinHostPort(f.Host, strconv.Itoa(f.Port))
	tr := &http.Transport{
		Proxy: g.proxy, MaxIdleConnsPerHost: 1, IdleConnTimeout: keepAliveWindow(g.idle),
		TLSClientConfig: g.tlsConfig.Clone(), ResponseHeaderTimeout: dialTimeout,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if addr == target {
				return g.dialDirect(ctx, f.Host, f.Port)
			}
			// The internet proxy. open already applied the unresolved-name rule; repeat it
			// in case the proxy or the resolution changed before this dial.
			if err := g.refuseUnresolved(f.Host, f.Port, channel.KindHTTP); err != nil {
				return nil, err
			}
			return (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, network, addr)
		},
	}
	defer tr.CloseIdleConnections()
	headerLimit := &io.LimitedReader{R: c, N: 32*1024 + 1}
	br := bufio.NewReader(headerLimit)
	first := true
	for {
		headerLimit.N = 32*1024 + 1
		// The first request has dialTimeout to arrive. It is not an idle stream: closing it
		// from proxy_rules_update would fail the request open already allowed. A later request
		// must arrive within the keep-alive window. While that wait is blocked, the stream is
		// idle and proxy_rules_update closes it. Past the window the stream ends as idle
		// (or whatever EndReason reports).
		wait := dialTimeout
		if !first {
			wait = keepAliveWindow(g.idle)
			g.setIdlePlain(stream, true)
			waiting = true
		}
		c.SetReadDeadline(time.Now().Add(wait))
		req, err := http.ReadRequest(br)
		if waiting {
			g.setIdlePlain(stream, false)
			waiting = false
		}
		if err != nil || headerLimit.N == 0 {
			reason = channel.EndReason(err)
			if err == nil {
				reason = channel.ReasonReset // request headers over the limit
			}
			return
		}
		headerLimit.N = 1<<63 - 1
		c.SetReadDeadline(time.Time{})
		// open checked the destination once. Rules can change while the stream is held, so
		// every later request is checked again. A refusal is its own attempt: a new connection
		// id, then the stream ends.
		if !first {
			if why, deny := g.denyReused(f.Host, f.Port); deny {
				g.record(g.ids.Next(), channel.SideBridge, f.Host, f.Port, channel.Denied, why)
				io.WriteString(c, "HTTP/1.1 403 Forbidden\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
				return
			}
		}
		first = false
		req.Body = &idleBody{ReadCloser: req.Body, c: c, idle: g.idle}
		req.RequestURI = ""
		req.URL.Scheme = "http"
		req.URL.Host = net.JoinHostPort(f.Host, strconv.Itoa(f.Port))
		req.Host = req.URL.Host
		req = req.WithContext(ctx)
		stripHop(req.Header)
		resp, err := tr.RoundTrip(req)
		if err != nil {
			if !recorded {
				g.failed(id, f, err)
			}
			reason = channel.EndReason(err)
			if reason == channel.ReasonClosedByPeer {
				reason = channel.ReasonReset // the destination ended before a response
			}
			io.WriteString(c, "HTTP/1.1 502 Bad Gateway\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
			return
		}
		if !recorded {
			recorded = true
			g.opened(t)
		}
		stripHop(resp.Header)
		err = resp.Write(&idleWriter{Conn: c, idle: g.idle})
		resp.Body.Close()
		if err != nil {
			reason = channel.EndReason(err)
			return
		}
		if req.Close || resp.Close {
			return
		}
	}
}

// denyReused reports why a request after the first on a plain HTTP stream is refused.
// The destination was allowed when the stream opened; allow and deny rules, and the
// unresolved-name rule, may have changed since.
func (g *Gateway) denyReused(host string, port int) (reason string, deny bool) {
	res := policy.NewResolution(host)
	if !g.allowedWith(res, port) {
		return channel.ReasonNotAllowed, true
	}
	if err, _ := g.unresolvedWith(res, host, port, channel.KindHTTP); err != nil {
		return err.Error(), true
	}
	return "", false
}

// setIdlePlain records that a plain HTTP stream is waiting for its next request header.
func (g *Gateway) setIdlePlain(c net.Conn, idle bool) {
	g.idleMu.Lock()
	defer g.idleMu.Unlock()
	if g.idlePlain == nil {
		g.idlePlain = make(map[net.Conn]struct{})
	}
	if idle {
		g.idlePlain[c] = struct{}{}
		return
	}
	delete(g.idlePlain, c)
}

// closeIdlePlain closes plain HTTP streams waiting for a request header.
// A stream inside a request is not in the set, and CONNECT tunnels never are.
func (g *Gateway) closeIdlePlain() {
	g.idleMu.Lock()
	conns := make([]net.Conn, 0, len(g.idlePlain))
	for c := range g.idlePlain {
		conns = append(conns, c)
	}
	g.idlePlain = nil
	g.idleMu.Unlock()
	for _, c := range conns {
		c.Close()
	}
}

// dialDirect connects to host:port from this machine and refuses an address that the rules do not
// permit: a name can resolve differently when it is connected to than when it was checked.
func (g *Gateway) dialDirect(ctx context.Context, host string, port int) (net.Conn, error) {
	rules := g.rules.Load()
	// Allow Control is nil when a host-name rule matched. DenyControl still refuses a
	// private address, including ranges pinned by --proxy-deny-private.
	control := policy.Controls(rules.allow.Control(host, port), g.effectiveDeny(rules.deny).DenyControl())
	return policy.DialContext(ctx, net.Dialer{Timeout: dialTimeout}, control, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
}

func (g *Gateway) connect(ctx context.Context, host string, port int) (net.Conn, error) {
	target := net.JoinHostPort(host, strconv.Itoa(port))
	req := &http.Request{URL: &url.URL{Scheme: "https", Host: target}}
	if err := g.refuseUnresolved(host, port, channel.KindConnect); err != nil {
		return nil, err
	}
	pu, err := g.proxy(req)
	if err != nil {
		return nil, err
	}
	d := &net.Dialer{Timeout: dialTimeout}
	if pu == nil {
		return g.dialDirect(ctx, host, port)
	}
	if pu.Scheme != "http" && pu.Scheme != "https" {
		return nil, errors.New("unsupported internet proxy")
	}
	addr := pu.Host
	if pu.Port() == "" {
		p := "80"
		if pu.Scheme == "https" {
			p = "443"
		}
		addr = net.JoinHostPort(pu.Hostname(), p)
	}
	c, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, err
	}
	ok := false
	defer func() {
		if !ok {
			c.Close()
		}
	}()
	c.SetDeadline(time.Now().Add(dialTimeout))
	if pu.Scheme == "https" {
		conf := g.tlsConfig.Clone()
		conf.ServerName = pu.Hostname()
		tc := tls.Client(c, conf)
		if err = tc.HandshakeContext(ctx); err != nil {
			return nil, err
		}
		c = tc
	}
	r := &http.Request{Method: "CONNECT", URL: &url.URL{Opaque: target}, Host: target, Header: make(http.Header)}
	if pu.User != nil {
		pass, _ := pu.User.Password()
		r.Header.Set("Proxy-Authorization", "Basic "+base64.StdEncoding.EncodeToString([]byte(pu.User.Username()+":"+pass)))
	}
	if err = r.Write(c); err != nil {
		return nil, err
	}
	br := bufio.NewReader(c)
	resp, err := http.ReadResponse(br, r)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != 200 {
		return nil, errors.New("internet proxy rejected CONNECT")
	}
	c.SetDeadline(time.Time{})
	ok = true
	return &bufferedConn{Conn: c, r: br}, nil
}

type bufferedConn struct {
	net.Conn
	r *bufio.Reader
}

func (c *bufferedConn) Read(b []byte) (int, error) { return c.r.Read(b) }
func (c *bufferedConn) CloseWrite() error {
	channel.CloseWrite(c.Conn)
	return nil
}

// tunnel relays a proxied connection. Traffic in either direction keeps both halves open for
// idle, and once one direction ends the other has 5 seconds to finish. A non-positive idle
// disables the limit and clears any deadline already set, so a disabled timeout does not expire.
func tunnel(a, b net.Conn, idle time.Duration) {
	if idle <= 0 {
		a.SetDeadline(time.Time{})
		b.SetDeadline(time.Time{})
	}
	channel.Relay(a, b, channel.RelayOptions{Idle: idle, Linger: 5 * time.Second})
}

// tunnel relays a CONNECT tunnel to its destination side b as the package tunnel does, with the
// gateway's idle timeout, counting the bytes in t, and returns why it ended.
func (g *Gateway) tunnel(a, b net.Conn, t *channel.Traffic) string {
	if g.idle <= 0 {
		a.SetDeadline(time.Time{})
		b.SetDeadline(time.Time{})
	}
	return channel.Relay(a, b, channel.RelayOptions{Idle: g.idle, Linger: 5 * time.Second, Traffic: t})
}

// countedConn counts the bytes of an HTTP request stream: read from the client as bytes to the
// destination, written back as bytes from it.
type countedConn struct {
	net.Conn
	t *channel.Traffic
}

func (c *countedConn) Read(b []byte) (int, error) {
	n, err := c.Conn.Read(b)
	c.t.Count(n, 0)
	return n, err
}

func (c *countedConn) Write(b []byte) (int, error) {
	n, err := c.Conn.Write(b)
	c.t.Count(0, n)
	return n, err
}

type idleWriter struct {
	net.Conn
	idle time.Duration
}

func (w *idleWriter) Write(b []byte) (int, error) {
	armIdle(w.SetWriteDeadline, w.idle)
	return w.Conn.Write(b)
}

// armIdle sets a deadline idle from now when idle is positive. A disabled timeout
// does not set one: time.Now().Add(0) would expire immediately.
func armIdle(set func(time.Time) error, idle time.Duration) {
	if idle > 0 {
		set(time.Now().Add(idle))
	}
}

func stripHop(h http.Header) {
	for _, v := range h.Values("Connection") {
		for _, k := range strings.Split(v, ",") {
			h.Del(strings.TrimSpace(k))
		}
	}
	for _, k := range []string{"Connection", "Proxy-Connection", "Keep-Alive", "Proxy-Authenticate", "Proxy-Authorization", "TE", "Trailer", "Transfer-Encoding", "Upgrade"} {
		h.Del(k)
	}
}

// unresolved reports a destination name this machine cannot resolve when a deny range is
// set and the request would go through an upstream proxy. err refuses the request
// (--proxy-deny-unresolved). note is the proxy_connect audit reason when the request is
// sent on instead.
//
// An address resolved here can still differ from the address the upstream proxy connects
// to (split DNS, or a resolver that changes its answer). That difference cannot be closed
// from this process.
func (g *Gateway) unresolved(host string, port int, kind string) (err error, note string) {
	return g.unresolvedWith(policy.NewResolution(host), host, port, kind)
}

// unresolvedWith is unresolved for the host of res, the resolution of this decision: the checks of
// one request share it, and a later decision (a dial after open) makes its own.
func (g *Gateway) unresolvedWith(res *policy.Resolution, host string, port int, kind string) (err error, note string) {
	if g == nil {
		return nil, ""
	}
	has, bad := g.effectiveDeny(g.rules.Load().deny).ResolveDenyWith(res)
	if !has || !bad || !g.usesUpstream(host, port, kind) {
		return nil, ""
	}
	if g.denyUnresolved {
		return policy.UnresolvedDenyError(host, "--proxy-deny-unresolved"), ""
	}
	return nil, policy.UnresolvedAuditReason
}

// refuseUnresolved repeats the denial of unresolved for a dial that happens after open.
// With the flag off the request is sent on; open already recorded the audit note.
func (g *Gateway) refuseUnresolved(host string, port int, kind string) error {
	if g == nil || !g.denyUnresolved {
		return nil
	}
	err, _ := g.unresolved(host, port, kind)
	return err
}

// usesUpstream reports whether this request is sent to the upstream proxy rather than dialed
// on this machine. The scheme matches serveHTTP (http) and connect (https), so NO_PROXY is
// applied to the same URL those paths build. A proxy function that fails, or that returns no
// URL, is a direct connection.
func (g *Gateway) usesUpstream(host string, port int, kind string) bool {
	if g == nil || g.proxy == nil {
		return false
	}
	scheme := "http"
	if kind == channel.KindConnect {
		scheme = "https"
	}
	pu, err := g.proxy(&http.Request{URL: &url.URL{Scheme: scheme, Host: net.JoinHostPort(host, strconv.Itoa(port))}})
	return err == nil && pu != nil
}

// snapshotProxy avoids the process-wide cache in http.ProxyFromEnvironment.
func snapshotProxy() func(*http.Request) (*url.URL, error) {
	hp, sp, np := firstEnv("HTTP_PROXY", "http_proxy"), firstEnv("HTTPS_PROXY", "https_proxy"), firstEnv("NO_PROXY", "no_proxy")
	return func(r *http.Request) (*url.URL, error) {
		if bypass(r.URL, np) {
			return nil, nil
		}
		raw := hp
		if r.URL.Scheme == "https" {
			raw = sp
		}
		if raw == "" {
			return nil, nil
		}
		if !strings.Contains(raw, "://") {
			raw = "http://" + raw
		}
		u, err := url.Parse(raw)
		if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") {
			return nil, errors.New("invalid internet proxy configuration")
		}
		return u, nil
	}
}

type idleBody struct {
	io.ReadCloser
	c    net.Conn
	idle time.Duration
}

func (b *idleBody) Read(p []byte) (int, error) {
	armIdle(b.c.SetReadDeadline, b.idle)
	return b.ReadCloser.Read(p)
}
