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
	"sync/atomic"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// Timeouts of proxied connections.
const (
	dialTimeout = 30 * time.Second // connecting, reading request headers and awaiting responses
	idleTimeout = 5 * time.Minute  // a connection without traffic in either direction is closed
)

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
	Rules
	Connections []channel.OpenConnection `json:"connections" jsonschema:"open proxied connections (HTTP request streams and CONNECT tunnels), in connection_id order"`
	channel.Recent[Event]
}

// Gateway is the bridge side of the HTTP proxy: it checks destinations and connects on the client network.
type Gateway struct {
	rules atomic.Pointer[ruleSet]
	// pinnedDeny is --proxy-deny-private. proxy_rules_update replaces ruleSet.deny only;
	// pinned ranges are merged back on every check, dial, and status snapshot.
	pinnedDeny  policy.HostRules
	history     channel.History[Event]
	peer        channel.Peer
	ids         *channel.ConnectionIDs // shared with the other features once registered
	proxy       func(*http.Request) (*url.URL, error)
	tlsConfig   *tls.Config
	established channel.OpenTable[*channel.Traffic]
	// idle closes a connection without traffic (idleTimeout; tests shorten it).
	idle time.Duration
}

// GatewayOptions configures proxy destination rules. DenyPrivate pins PrivateHostRules into
// every deny check. The default leaves private and loopback addresses reachable.
type GatewayOptions struct {
	Allow       []string
	Deny        []string
	DenyPrivate bool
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
	gateway := &Gateway{pinnedDeny: pinned, ids: new(channel.ConnectionIDs), proxy: snapshotProxy(), tlsConfig: &tls.Config{MinVersion: tls.VersionTLS12}, idle: idleTimeout}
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
	opt.Handle(channel.KindHTTP, g.open)
	opt.Handle(channel.KindConnect, g.open)
	g.ids = opt.ConnectionIDs()
	opt.OnReport(g.report)
	opt.OnAttach(g.peer.Attach)
}
func (g *Gateway) allowed(host string, port int) bool {
	rules := g.rules.Load()
	return !g.effectiveDeny(rules.deny).Touches(host, port) && rules.allow.Match(host, port)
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
	o := Status{Enabled: true, State: state, Rules: g.snapshot(g.rules.Load()), Connections: []channel.OpenConnection{}, Recent: recent}
	now := time.Now()
	for _, t := range g.established.List() {
		o.Connections = append(o.Connections, t.Snapshot(now))
	}
	return o, nil
}
func (g *Gateway) open(ctx context.Context, in *channel.Incoming) {
	id := g.ids.Next()
	if !channel.ValidDestination(in.Host, in.Port) || !g.allowed(in.Host, in.Port) {
		g.record(id, channel.SideBridge, in.Host, in.Port, channel.Denied, channel.ReasonNotAllowed)
		in.Reject(channel.CodeNotAllowed)
		return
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

// serveHTTP sends the plain HTTP requests of stream c to f's destination. The first request decides
// the first event of the connection: established when a response arrives, failed otherwise. An
// established stream gets its closed event when it ends.
func (g *Gateway) serveHTTP(ctx context.Context, stream net.Conn, f *channel.Incoming, id uint64) {
	recorded := false
	t := channel.NewTraffic(id, f.Host, f.Port)
	c := &countedConn{Conn: stream, t: t}
	reason := channel.ReasonClosedByPeer
	defer func() {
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
	tr := &http.Transport{Proxy: g.proxy, DisableKeepAlives: true, TLSClientConfig: g.tlsConfig.Clone(), ResponseHeaderTimeout: dialTimeout,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if addr == target {
				return g.dialDirect(ctx, f.Host, f.Port)
			}
			return (&net.Dialer{Timeout: dialTimeout}).DialContext(ctx, network, addr) // the internet proxy
		}}
	defer tr.CloseIdleConnections()
	headerLimit := &io.LimitedReader{R: c, N: 32*1024 + 1}
	br := bufio.NewReader(headerLimit)
	for {
		headerLimit.N = 32*1024 + 1
		c.SetReadDeadline(time.Now().Add(dialTimeout))
		req, err := http.ReadRequest(br)
		if err != nil || headerLimit.N == 0 {
			reason = channel.EndReason(err)
			if err == nil {
				reason = channel.ReasonReset // request headers over the limit
			}
			return
		}
		headerLimit.N = 1<<63 - 1
		c.SetReadDeadline(time.Time{})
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
// idleTimeout, and once one direction ends the other has 5 seconds to finish.
func tunnel(a, b net.Conn) {
	channel.Relay(a, b, channel.RelayOptions{Idle: idleTimeout, Linger: 5 * time.Second})
}

// tunnel relays a CONNECT tunnel to its destination side b as the package tunnel does, with the
// gateway's idle timeout, counting the bytes in t, and returns why it ended.
func (g *Gateway) tunnel(a, b net.Conn, t *channel.Traffic) string {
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
	w.SetWriteDeadline(time.Now().Add(w.idle))
	return w.Conn.Write(b)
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
	b.c.SetReadDeadline(time.Now().Add(b.idle))
	return b.ReadCloser.Read(p)
}
