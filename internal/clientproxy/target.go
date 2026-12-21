package clientproxy

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

type Target struct {
	URL         string
	File        string
	token, auth string
	listener    net.Listener
	server      *http.Server
	conn        *channel.Conn
	// idle is the body and CONNECT relay limit taken from the bridge hello.
	// 0 disables it. http.Server.IdleTimeout is chosen separately (see idleFromPeer).
	idle  time.Duration
	dir   string
	once  sync.Once
	audit *audit.Logger
	// authFailed aggregates authentication failures for the audit log. The requested destination is
	// not recorded, as a request that fails authentication is untrusted.
	authFailed *audit.Tally
	// holds maps each accepted client connection to the one plain HTTP stream it may reuse.
	holds sync.Map
	// streamWrap, when set, wraps a plain HTTP stream immediately after Dial. Tests use it to
	// fail the next write on a stream the transport is about to reuse. Production leaves it nil.
	streamWrap func(net.Conn) net.Conn
}

func NewTarget() (*Target, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	t := &Target{token: hex.EncodeToString(secret)}
	t.authFailed = audit.NewTally(func(count int) {
		if t.audit != nil {
			t.audit.Event("proxy_auth_failed", "count", count)
		}
	})
	t.auth = "Basic " + base64.StdEncoding.EncodeToString([]byte("backscratcher:"+t.token))
	l, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	// Unauthenticated and idle connections count toward the limit too.
	t.listener = channel.NewLimiterMax(channel.MaxNonDNSStreams, func() {
		if t.conn != nil {
			t.conn.Report("limit", channel.Frame{})
		}
	}).Listen(l, func(c net.Conn) {
		c.SetWriteDeadline(time.Now().Add(time.Second))
		io.WriteString(c, "HTTP/1.1 503 Service Unavailable\r\nContent-Length: 0\r\nConnection: close\r\n\r\n")
	})
	t.URL = "http://backscratcher:" + t.token + "@" + l.Addr().String()
	t.dir, err = os.MkdirTemp("", "backscratcher-proxy-")
	if err != nil {
		l.Close()
		return nil, err
	}
	if err = ownerdir.Restrict(t.dir); err != nil {
		t.Close()
		return nil, err
	}
	t.File = filepath.Join(t.dir, "proxy-url")
	if err = os.WriteFile(t.File, []byte(t.URL+"\n"), 0600); err != nil {
		t.Close()
		return nil, err
	}
	return t, nil
}

// SetAudit records the proxy's streams and authentication failures in the target's audit log.
func (t *Target) SetAudit(al *audit.Logger) {
	t.audit = al
}

// Register permits the HTTP proxy on the target's channel options.
func (t *Target) Register(opt *channel.Options) {
	opt.Enable(channel.HTTPProxy)
	opt.OnAttach(t.attach)
}
func (t *Target) attach(c *channel.Conn) {
	t.conn = c
	body, server := idleFromPeer(c)
	t.idle = body
	t.server = &http.Server{
		Handler: t, ReadHeaderTimeout: dialTimeout, IdleTimeout: server, MaxHeaderBytes: 32 * 1024,
		ConnContext: t.connContext, ConnState: t.connState,
	}
	go func() { t.server.Serve(t.listener) }()
	go func() { <-c.Done(); t.Close() }()
}
func (t *Target) Close() {
	t.once.Do(func() {
		if t.listener != nil {
			t.listener.Close()
		}
		if t.server != nil {
			t.server.Close()
		}
		if t.dir != "" {
			os.RemoveAll(t.dir)
		}
		t.authFailed.Close()
	})
}
func (t *Target) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Proxy-Authorization")), []byte(t.auth)) != 1 {
		// Authentication failures do not reveal the requested host or credentials.
		t.conn.Report("auth_failed", channel.Frame{})
		t.authFailed.Add()
		w.Header().Set("Proxy-Authenticate", `Basic realm="backscratcher"`)
		http.Error(w, "proxy authentication required", http.StatusProxyAuthRequired)
		return
	}
	host, port, msg := destination(r)
	if msg != "" {
		http.Error(w, msg, http.StatusBadRequest)
		return
	}
	h := holdFrom(r)
	if r.Method == "CONNECT" {
		// The tunnel replaces any plain stream this client connection was holding.
		if h != nil {
			h.invalidate()
		}
		t.serveConnectRequest(w, r, host, port)
		return
	}
	if h == nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	t.servePlain(w, r, h, host, port)
}

// connContext attaches the per-connection plain HTTP hold before the server handles the connection.
func (t *Target) connContext(ctx context.Context, c net.Conn) context.Context {
	h := &clientHold{t: t}
	t.holds.Store(c, h)
	return context.WithValue(ctx, plainConnKey{}, h)
}

// connState drops the held plain stream when the client connection is finished.
// StateIdle is the keep-alive wait and leaves the stream in place.
func (t *Target) connState(c net.Conn, state http.ConnState) {
	if state != http.StateClosed && state != http.StateHijacked {
		return
	}
	v, ok := t.holds.LoadAndDelete(c)
	if !ok {
		return
	}
	v.(*clientHold).close()
}

func holdFrom(r *http.Request) *clientHold {
	h, _ := r.Context().Value(plainConnKey{}).(*clientHold)
	return h
}

// serveConnectRequest dials a CONNECT stream and tunnels it. CONNECT is not kept for a later request.
func (t *Target) serveConnectRequest(w http.ResponseWriter, r *http.Request, host string, port int) {
	ctx, cancel := context.WithTimeout(r.Context(), dialTimeout)
	c, err := t.conn.Dial(ctx, channel.KindConnect, host, port, 0)
	cancel()
	note := ""
	if err == nil {
		note = channel.OpenReason(c)
	}
	t.auditConnect(channel.KindConnect, host, port, err, note, nil)
	if err != nil {
		t.failDial(w, channel.KindConnect, host, port, err)
		return
	}
	defer c.Close()
	serveConnect(w, c, t.idle)
}

func (t *Target) failDial(w http.ResponseWriter, kind, host string, port int, err error) {
	code := dialStatus(err)
	if err == channel.ErrLimit {
		// A limit reached on the bridge is already recorded there.
		t.conn.Report("limit", channel.Frame{Kind: kind, Host: host, Port: port})
	}
	http.Error(w, http.StatusText(code), code)
}

// destination returns the host and port a proxy request asks for, or the message of a 400 reply.
func destination(r *http.Request) (host string, port int, msg string) {
	host, port = r.URL.Host, 80
	if r.Method == "CONNECT" {
		host, port = r.Host, 443
	}
	h, p, err := net.SplitHostPort(host)
	if err == nil {
		host = h
		if port, err = strconv.Atoi(p); err != nil {
			return "", 0, "invalid port"
		}
	} else if strings.Contains(host, ":") {
		return "", 0, "invalid destination"
	}
	if !channel.ValidDestination(host, port) {
		return "", 0, "invalid destination"
	}
	if r.Method != "CONNECT" && (r.URL.Scheme != "http" || !strings.EqualFold(r.Host, r.URL.Host)) {
		return "", 0, "invalid HTTP proxy destination"
	}
	return host, port, ""
}

// dialStatus maps a failed stream open to the HTTP status of the proxy reply.
func dialStatus(err error) int {
	switch channel.Code(err) {
	case channel.CodeNotAllowed:
		return http.StatusForbidden
	case channel.CodeLimit:
		return http.StatusServiceUnavailable
	case channel.CodeTimeout:
		return http.StatusGatewayTimeout
	}
	return http.StatusBadGateway
}

// idleFromPeer reads the bridge hello. An absent proxy_idle keeps the 5 minute default
// for the body and CONNECT relay. The server's between-request timeout is the keep-alive
// window: serverIdleDisabled, or the body idle when that limit is enabled and shorter.
// A disabled timeout sets no body or relay deadline and keeps the window at serverIdleDisabled.
func idleFromPeer(c *channel.Conn) (body, server time.Duration) {
	body = DefaultIdleTimeout
	if d, ok := c.PeerProxyIdle(); ok {
		if d <= 0 {
			body = 0
		} else {
			body = d
		}
	}
	return body, keepAliveWindow(body)
}

// serveConnect answers CONNECT and tunnels the client connection through stream c.
func serveConnect(w http.ResponseWriter, c net.Conn, idle time.Duration) {
	hj, ok := w.(http.Hijacker)
	if !ok {
		http.Error(w, "hijacking unavailable", http.StatusInternalServerError)
		return
	}
	local, buf, err := hj.Hijack()
	if err != nil {
		return
	}
	defer local.Close()
	if _, err = buf.WriteString("HTTP/1.1 200 Connection Established\r\n\r\n"); err != nil {
		return
	}
	if buf.Flush() != nil {
		return
	}
	tunnel(&bufferedConn{Conn: local, r: buf.Reader}, c, idle)
}

// servePlain sends a plain HTTP request on the client connection's held stream when the
// destination matches, and otherwise opens a new stream. Several requests to one destination
// share that stream. A bodyless request is sent again once when the held stream fails before
// a new dial, which is what happens when the bridge has just closed it.
func (t *Target) servePlain(w http.ResponseWriter, r *http.Request, h *clientHold, host string, port int) {
	rc := http.NewResponseController(w)
	// By default the HTTP/1 server closes the request body once the response headers are written.
	// The transport below may still be reading the body then (at least its final read for the end),
	// and a failed read makes it close the stream, which cuts the response. Full duplex keeps the
	// body readable while the response is copied. The listener serves HTTP/1 only, so this does not
	// fail in practice.
	if err := rc.EnableFullDuplex(); err != nil {
		http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		return
	}
	r.Body = &requestBody{ReadCloser: r.Body, rc: rc, idle: t.idle}
	stripHop(r.Header)
	r.RequestURI = ""
	r.URL = &url.URL{Scheme: "http", Host: net.JoinHostPort(host, strconv.Itoa(port)), Path: r.URL.Path, RawPath: r.URL.RawPath, RawQuery: r.URL.RawQuery}
	var retry *http.Request
	if bodylessRequest(r) {
		retry = replayBodyless(r)
	}
	tr, ds := h.prepare(host, port)
	if tr == nil {
		http.Error(w, "connection from bridge failed", http.StatusBadGateway)
		return
	}
	resp, err := tr.RoundTrip(r)
	if err != nil && retry != nil && ds.count() == 0 {
		// The transport retries a reused bodyless request only when the write sent no bytes.
		// A stream the bridge already closed can still accept some of the write into its buffer.
		// One new stream covers that case. A request that carried a body is not sent again.
		h.invalidate()
		tr, ds = h.prepare(host, port)
		if tr == nil {
			http.Error(w, "connection from bridge failed", http.StatusBadGateway)
			return
		}
		resp, err = tr.RoundTrip(retry)
	}
	n, dialErr, note := ds.snapshot()
	reused := n == 0
	if reused {
		note = h.heldNote()
	}
	if err != nil {
		if n > 0 && dialErr != nil {
			t.auditConnect(channel.KindHTTP, host, port, dialErr, note, boolPtr(false))
			h.invalidate()
			t.failDial(w, channel.KindHTTP, host, port, dialErr)
			return
		}
		// The stream was already established, or the reuse failed after it was. The record
		// shows that result; the client still gets 502 because this request was not answered.
		t.auditConnect(channel.KindHTTP, host, port, nil, note, boolPtr(reused))
		h.invalidate()
		http.Error(w, "connection from bridge failed", http.StatusBadGateway)
		return
	}
	t.auditConnect(channel.KindHTTP, host, port, nil, note, boolPtr(reused))
	t.writeProxied(w, r, resp, h, rc)
}

// writeProxied copies a plain HTTP response to the client. A Connection: close on either
// side drops the held stream after the body. A short body aborts the client connection.
func (t *Target) writeProxied(w http.ResponseWriter, r *http.Request, resp *http.Response, h *clientHold, rc *http.ResponseController) {
	defer resp.Body.Close()
	stripHop(resp.Header)
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	w.WriteHeader(resp.StatusCode)
	stream := h.streamConn()
	if stream == nil {
		panic(http.ErrAbortHandler)
	}
	_, err := io.Copy(&responseWriter{ResponseWriter: w, rc: rc, idle: t.idle}, &idleBody{ReadCloser: resp.Body, c: stream, idle: t.idle})
	if err != nil {
		// Returning normally would end the response as if it were complete, so the client would
		// take a short body for the whole one. Aborting closes the client connection without the
		// end of the response, whether reading from the bridge or writing to the client failed.
		panic(http.ErrAbortHandler)
	}
	if r.Close || resp.Close {
		h.invalidate()
		return
	}
	// A body read leaves a deadline on the stream. The keep-alive wait uses its own window,
	// and the next request must not inherit that deadline.
	h.clearDeadline()
}

func bodylessRequest(r *http.Request) bool {
	return r.ContentLength == 0 && len(r.TransferEncoding) == 0
}

// replayBodyless is the single retry of a request that had no body. The original body may
// already have been closed by the failed attempt.
func replayBodyless(r *http.Request) *http.Request {
	out := r.Clone(r.Context())
	out.Body = http.NoBody
	out.ContentLength = 0
	out.TransferEncoding = nil
	out.GetBody = nil
	out.RequestURI = ""
	return out
}

func boolPtr(v bool) *bool { return &v }

// plainConnKey is the context key of the client connection's *clientHold.
type plainConnKey struct{}

// clientHold is the one plain HTTP stream a client connection keeps for its last destination.
type clientHold struct {
	t      *Target
	mu     sync.Mutex
	closed bool
	host   string
	port   int
	stream net.Conn
	tr     *http.Transport
	dials  *dialState
	// note is the open note of the held stream (for example an unresolved destination), so a
	// request that reuses the stream records the same reason as the request that opened it.
	note string
}

// dialState counts streams DialContext opened for one request. n stays 0 when the request
// reused the held stream. err and note are from a dial that failed or from the open note.
type dialState struct {
	mu   sync.Mutex
	n    int
	err  error
	note string
}

func (d *dialState) record(err error, note string) {
	if d == nil {
		return
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	d.n++
	if err != nil {
		if d.err == nil {
			d.err = err
		}
		return
	}
	d.note = note
}

func (d *dialState) count() int {
	if d == nil {
		return 0
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.n
}

func (d *dialState) snapshot() (n int, err error, note string) {
	if d == nil {
		return 0, nil, ""
	}
	d.mu.Lock()
	defer d.mu.Unlock()
	return d.n, d.err, d.note
}

// prepare returns the transport for host:port, replacing the held stream when the destination
// changed. The returned dial state counts dials of the request that is about to run.
func (h *clientHold) prepare(host string, port int) (*http.Transport, *dialState) {
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		return nil, nil
	}
	ds := &dialState{}
	h.dials = ds
	if h.tr != nil && h.host == host && h.port == port {
		stream := h.stream
		tr := h.tr
		h.mu.Unlock()
		if stream != nil {
			stream.SetDeadline(time.Time{})
		}
		return tr, ds
	}
	stream := h.stream
	old := h.tr
	h.stream = nil
	h.tr = nil
	h.host, h.note = "", ""
	h.port = 0
	h.mu.Unlock()
	closeHeld(stream, old)
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.closed {
		return nil, nil
	}
	tr := h.newTransport(host, port)
	h.tr = tr
	h.host = host
	h.port = port
	return tr, ds
}

func (h *clientHold) newTransport(host string, port int) *http.Transport {
	return &http.Transport{
		Proxy:                 nil,
		MaxIdleConnsPerHost:   1,
		MaxConnsPerHost:       1,
		IdleConnTimeout:       keepAliveWindow(h.t.idle),
		ResponseHeaderTimeout: dialTimeout,
		DialContext: func(ctx context.Context, network, addr string) (net.Conn, error) {
			return h.dial(ctx, host, port)
		},
	}
}

func (h *clientHold) dial(ctx context.Context, host string, port int) (net.Conn, error) {
	h.mu.Lock()
	ds := h.dials
	closed := h.closed
	h.mu.Unlock()
	if closed {
		err := net.ErrClosed
		if ds != nil {
			ds.record(err, "")
		}
		return nil, err
	}
	dialCtx, cancel := context.WithTimeout(ctx, dialTimeout)
	c, err := h.t.conn.Dial(dialCtx, channel.KindHTTP, host, port, 0)
	cancel()
	note := ""
	if err == nil {
		// OpenReason only sees the stream Dial returned. Wrap after reading it.
		note = channel.OpenReason(c)
		if h.t.streamWrap != nil {
			c = h.t.streamWrap(c)
		}
		c.SetDeadline(time.Time{})
	}
	if ds != nil {
		ds.record(err, note)
	}
	if err != nil {
		return nil, err
	}
	h.mu.Lock()
	if h.closed {
		h.mu.Unlock()
		c.Close()
		return nil, net.ErrClosed
	}
	prev := h.stream
	h.stream = c
	h.note = note
	h.mu.Unlock()
	if prev != nil && prev != c {
		prev.Close()
	}
	return c, nil
}

// invalidate drops the held stream so the next plain request dials again.
// The client connection itself stays up.
func (h *clientHold) invalidate() {
	h.drop(false)
}

// close drops the held stream because the client connection is gone.
func (h *clientHold) close() {
	h.drop(true)
}

func (h *clientHold) drop(permanent bool) {
	h.mu.Lock()
	if permanent {
		if h.closed {
			h.mu.Unlock()
			return
		}
		h.closed = true
	}
	stream := h.stream
	tr := h.tr
	h.stream = nil
	h.tr = nil
	h.host, h.note = "", ""
	h.port = 0
	h.mu.Unlock()
	closeHeld(stream, tr)
}

func closeHeld(stream net.Conn, tr *http.Transport) {
	if stream != nil {
		stream.Close()
	}
	if tr != nil {
		tr.CloseIdleConnections()
	}
}

func (h *clientHold) heldNote() string {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.note
}

func (h *clientHold) streamConn() net.Conn {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.stream
}

func (h *clientHold) clearDeadline() {
	h.mu.Lock()
	stream := h.stream
	h.mu.Unlock()
	if stream != nil {
		stream.SetDeadline(time.Time{})
	}
}

// auditConnect records one proxy request. Plain HTTP is one record per request, including a
// request that reused a held stream (stream_reused). CONNECT omits stream_reused. Only the
// destination and the result are recorded, never paths, queries, headers, bodies or credentials.
// A 502 when the bridge fails to connect after the stream is established looks like any response
// here, so the record shows only the stream's result: the bridge answers a failure to connect
// before the stream is established with its code.
func (t *Target) auditConnect(kind, host string, port int, err error, note string, reused *bool) {
	if t.audit == nil {
		return
	}
	result, reason := channel.Allowed, channel.ReasonEstablished
	if err != nil {
		result, reason = channel.Describe(channel.Code(err))
	} else if note != "" {
		reason = note
	}
	attrs := []any{"kind", kind, "host", host, "port", port, "result", result, "reason", reason}
	if reused != nil {
		attrs = append(attrs, "stream_reused", *reused)
	}
	t.audit.Event("proxy_connect", attrs...)
}

func (t *Target) Secret() string { return t.token }

// Mask removes this session's credentials even when optional output redaction is off.
func (t *Target) Mask(s string) string {
	for _, v := range []string{base64.StdEncoding.EncodeToString([]byte(t.URL + "\n")), base64.StdEncoding.EncodeToString([]byte(t.URL)), t.URL, t.auth, strings.TrimPrefix(t.auth, "Basic "), t.token} {
		if v != "" {
			s = strings.ReplaceAll(s, v, "[REDACTED]")
		}
	}
	return s
}

// Environment overlays inherited proxy variables; callers apply their policy filter afterwards.
func (t *Target) Environment(base []string) []string {
	out := make([]string, 0, len(base)+4)
	for _, kv := range base {
		k, _, _ := strings.Cut(kv, "=")
		if strings.EqualFold(k, "http_proxy") || strings.EqualFold(k, "https_proxy") {
			continue
		}
		out = append(out, kv)
	}
	keys := []string{"HTTP_PROXY", "HTTPS_PROXY"}
	if runtime.GOOS != "windows" {
		keys = append(keys, "http_proxy", "https_proxy")
	}
	for _, k := range keys {
		out = append(out, k+"="+t.URL)
	}
	return out
}

// Proxy uses the per-session route without the standard library's global environment cache.
func (t *Target) Proxy(r *http.Request) (*url.URL, error) {
	if bypass(r.URL, firstEnv("NO_PROXY", "no_proxy")) {
		return nil, nil
	}
	return url.Parse(t.URL)
}
func firstEnv(a, b string) string {
	if v := os.Getenv(a); v != "" {
		return v
	}
	return os.Getenv(b)
}
func bypass(u *url.URL, list string) bool {
	h := strings.ToLower(u.Hostname())
	if h == "localhost" || net.ParseIP(h) != nil && net.ParseIP(h).IsLoopback() {
		return true
	}
	for _, r := range strings.Split(list, ",") {
		r = strings.ToLower(strings.TrimSpace(r))
		if r == "*" {
			return true
		}
		if r == "" {
			continue
		}
		if _, n, err := net.ParseCIDR(r); err == nil {
			if n.Contains(net.ParseIP(h)) {
				return true
			}
			continue
		}
		rh, rp := splitHostPort(r)
		port := u.Port()
		if port == "" {
			port = "80"
			if u.Scheme == "https" {
				port = "443"
			}
		}
		if rp != "" && rp != port {
			continue
		}
		subOnly := strings.HasPrefix(rh, "*.") || strings.HasPrefix(rh, ".")
		rh = strings.TrimPrefix(strings.TrimPrefix(rh, "*."), ".")
		if (!subOnly && h == rh) || strings.HasSuffix(h, "."+rh) {
			return true
		}
	}
	return false
}

type requestBody struct {
	io.ReadCloser
	rc   *http.ResponseController
	idle time.Duration
}

func (b *requestBody) Read(p []byte) (int, error) {
	armIdle(b.rc.SetReadDeadline, b.idle)
	return b.ReadCloser.Read(p)
}

type responseWriter struct {
	http.ResponseWriter
	rc   *http.ResponseController
	idle time.Duration
}

func (w *responseWriter) Write(p []byte) (int, error) {
	armIdle(w.rc.SetWriteDeadline, w.idle)
	n, err := w.ResponseWriter.Write(p)
	if err == nil {
		err = w.rc.Flush()
	}
	return n, err
}

// splitHostPort splits a NO_PROXY entry HOST[:PORT], accepting bracketed IPv6 hosts.
func splitHostPort(r string) (string, string) {
	if h, p, err := net.SplitHostPort(r); err == nil {
		return strings.Trim(h, "[]"), p
	}
	if strings.Count(r, ":") == 1 {
		h, p, _ := strings.Cut(r, ":")
		return h, p
	}
	return strings.Trim(r, "[]"), ""
}
