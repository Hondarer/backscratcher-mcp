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
	authFailed audit.Tally
}

func NewTarget() (*Target, error) {
	secret := make([]byte, 32)
	if _, err := rand.Read(secret); err != nil {
		return nil, err
	}
	t := &Target{token: hex.EncodeToString(secret)}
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
	t.authFailed.SetRecord(func(count int) { al.Event("proxy_auth_failed", "count", count) })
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
	t.server = &http.Server{Handler: t, ReadHeaderTimeout: dialTimeout, IdleTimeout: server, MaxHeaderBytes: 32 * 1024}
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
	ctx, cancel := context.WithTimeout(r.Context(), dialTimeout)
	kind := channel.KindHTTP
	if r.Method == "CONNECT" {
		kind = channel.KindConnect
	}
	c, err := t.conn.Dial(ctx, kind, host, port, 0)
	cancel()
	note := ""
	if err == nil {
		note = channel.OpenReason(c)
	}
	t.auditConnect(kind, host, port, err, note)
	if err != nil {
		code := dialStatus(err)
		if err == channel.ErrLimit {
			// A limit reached on the bridge is already recorded there.
			t.conn.Report("limit", channel.Frame{Kind: kind, Host: host, Port: port})
		}
		http.Error(w, http.StatusText(code), code)
		return
	}
	defer c.Close()
	if r.Method == "CONNECT" {
		serveConnect(w, c, t.idle)
		return
	}
	serveRequest(w, r, c, host, port, t.idle)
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
// for both the body idle and the server's between-request timeout. A disabled timeout
// sets no body or relay deadline and keeps the between-request timeout at serverIdleDisabled.
func idleFromPeer(c *channel.Conn) (body, server time.Duration) {
	body, server = DefaultIdleTimeout, DefaultIdleTimeout
	d, ok := c.PeerProxyIdle()
	if !ok {
		return body, server
	}
	if d <= 0 {
		return 0, serverIdleDisabled
	}
	return d, d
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

// serveRequest sends one plain HTTP request over stream c and copies the response back.
func serveRequest(w http.ResponseWriter, r *http.Request, c net.Conn, host string, port int, idle time.Duration) {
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
	r.Body = &requestBody{ReadCloser: r.Body, rc: rc, idle: idle}
	stripHop(r.Header)
	r.RequestURI = ""
	r.URL = &url.URL{Scheme: "http", Host: net.JoinHostPort(host, strconv.Itoa(port)), Path: r.URL.Path, RawPath: r.URL.RawPath, RawQuery: r.URL.RawQuery}
	tr := &http.Transport{Proxy: nil, DisableKeepAlives: true, ResponseHeaderTimeout: dialTimeout, DialContext: func(context.Context, string, string) (net.Conn, error) { return c, nil }}
	defer tr.CloseIdleConnections()
	resp, err := tr.RoundTrip(r)
	if err != nil {
		http.Error(w, "connection from bridge failed", http.StatusBadGateway)
		return
	}
	defer resp.Body.Close()
	stripHop(resp.Header)
	for k, v := range resp.Header {
		w.Header()[k] = v
	}
	w.WriteHeader(resp.StatusCode)
	if _, err = io.Copy(&responseWriter{ResponseWriter: w, rc: rc, idle: idle}, &idleBody{ReadCloser: resp.Body, c: c, idle: idle}); err != nil {
		// Returning normally would end the response as if it were complete, so the client would
		// take a short body for the whole one. Aborting closes the client connection without the
		// end of the response, whether reading from the bridge or writing to the client failed.
		panic(http.ErrAbortHandler)
	}
}

// auditConnect records the stream opened for one proxy request (one HTTP request or CONNECT, as the
// proxy does not reuse streams). Only the destination and the result are recorded, never paths,
// queries, headers, bodies or credentials. A 502 when the bridge fails to connect after the stream
// is established looks like any response here, so the record shows only the stream's result: the
// bridge answers a failure to connect before the stream is established with its code.
func (t *Target) auditConnect(kind, host string, port int, err error, note string) {
	if t.audit == nil {
		return
	}
	result, reason := channel.Allowed, channel.ReasonEstablished
	if err != nil {
		result, reason = channel.Describe(channel.Code(err))
	} else if note != "" {
		reason = note
	}
	t.audit.Event("proxy_connect", "kind", kind, "host", host, "port", port, "result", result, "reason", reason)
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
