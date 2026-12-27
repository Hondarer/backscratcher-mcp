package tools

import (
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"mime"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// ---- net_request_http ----

// NetRequestHTTPInput is the input of net_request_http.
type NetRequestHTTPInput struct {
	URL                  string            `json:"url" jsonschema:"request URL, e.g. http://localhost:8080/health (host is ignored when unix_socket is set)"`
	Method               string            `json:"method,omitempty" jsonschema:"HTTP method (default GET)"`
	Headers              map[string]string `json:"headers,omitempty" jsonschema:"request headers, e.g. {\"Authorization\": \"Bearer ...\", \"Content-Type\": \"application/json\"}"`
	Body                 string            `json:"body,omitempty" jsonschema:"request body"`
	BodyEncoding         string            `json:"body_encoding,omitempty" jsonschema:"text (default, UTF-8) or base64"`
	BodyFile             string            `json:"body_file,omitempty" jsonschema:"remote file path to send as the request body (mutually exclusive with body)"`
	UnixSocket           string            `json:"unix_socket,omitempty" jsonschema:"Unix domain socket path to connect to instead of the URL host, e.g. /var/run/docker.sock"`
	ConnectTo            string            `json:"connect_to,omitempty" jsonschema:"HOST:PORT to connect to instead of the URL host and port, e.g. 10.0.0.5:443 or [::1]:443; SNI, certificate verification and the Host header keep the URL host name; connects directly (no proxy); --allow-host is checked against this destination; cannot be combined with unix_socket or a proxy other than none"`
	TimeoutSec           int               `json:"timeout_sec,omitempty" jsonschema:"overall timeout in seconds (default: server command timeout; max: --max-timeout, larger values are an error)"`
	NoRedirects          bool              `json:"no_redirects,omitempty" jsonschema:"return 3xx responses without following redirects"`
	Insecure             bool              `json:"insecure,omitempty" jsonschema:"skip TLS certificate verification"`
	CACert               string            `json:"ca_cert,omitempty" jsonschema:"remote PEM file with additional trusted CA certificates"`
	ClientCert           string            `json:"client_cert,omitempty" jsonschema:"remote PEM client certificate for mTLS (requires client_key)"`
	ClientKey            string            `json:"client_key,omitempty" jsonschema:"remote PEM private key for client_cert"`
	Proxy                string            `json:"proxy,omitempty" jsonschema:"proxy URL, or none for direct connection (default: HTTP_PROXY/HTTPS_PROXY/NO_PROXY)"`
	ResponseBodyEncoding string            `json:"response_body_encoding,omitempty" jsonschema:"auto (default: text for textual media types, a declared non-UTF-8 charset, or valid UTF-8 when no media type is sent; else base64; text is returned up to the output limit, base64 up to 3/4 of it), text or base64"`
	MaxBytes             int               `json:"max_bytes,omitempty" jsonschema:"max response body bytes to return (default and max: server output limit for text, 3/4 of it for base64; larger values are an error, also with save_to, which does not otherwise use it)"`
	SaveTo               string            `json:"save_to,omitempty" jsonschema:"save a 2xx response body atomically (temp file + rename) to this remote file path instead of returning it; non-2xx responses fail without saving"`
}

// HandlerChecks reports that the handler checks each destination, including redirects, or the Unix socket.
func (NetRequestHTTPInput) HandlerChecks() handlerChecks {
	return handlerChecks{hosts: true, sockets: true}
}

// AuditArgs redacts the body, the user information of the URL and proxy, and sensitive headers for audit logging.
func (in NetRequestHTTPInput) AuditArgs() any {
	in.Body = redactedLen(in.Body)
	in.URL = hideSensitiveQuery(hideUserInfo(in.URL))
	in.Proxy = hideUserInfo(in.Proxy)
	h := map[string]string{}
	for k, v := range in.Headers {
		if sensitiveHeader(k) {
			v = redactedLen(v)
		}
		h[k] = v
	}
	in.Headers = h
	return in
}

// sensitiveHeader reports whether a request header probably carries a credential: a name containing
// token, key, secret, auth, password, passwd, session, credential or jwt (Authorization, Proxy-Authorization, X-Api-Key, X-Auth-Token, ...), or a cookie.
func sensitiveHeader(name string) bool {
	n := strings.ToLower(name)
	if n == "cookie" {
		return true
	}
	for _, s := range []string{"token", "key", "secret", "auth", "password", "passwd", "session", "credential", "jwt", "api-key"} {
		if strings.Contains(n, s) {
			return true
		}
	}
	return false
}

// userInfoRE matches a URL's scheme and the user information that ends at the last @ of its authority.
var userInfoRE = regexp.MustCompile(`^([A-Za-z][A-Za-z0-9+.-]*://)[^/?#]*@`)

// hideUserInfo replaces the user name and password of a URL (user:password@host) with ***.
func hideUserInfo(s string) string { return userInfoRE.ReplaceAllString(s, "${1}***@") }

// sensitiveQueryKeys are the substrings that mark a URL query parameter as carrying a credential.
var sensitiveQueryKeys = []string{"token", "key", "secret", "pass", "password", "auth", "sig", "signature", "credential", "session"}

// sensitiveQueryParam reports whether a query parameter name probably carries a credential (case-insensitive substring match).
func sensitiveQueryParam(name string) bool {
	if u, err := url.QueryUnescape(name); err == nil {
		name = u
	}
	n := strings.ToLower(name)
	for _, s := range sensitiveQueryKeys {
		if strings.Contains(n, s) {
			return true
		}
	}
	return false
}

// hideSensitiveQuery replaces the values of sensitive query parameters in a URL with ***. The rest of the
// URL is kept byte for byte.
func hideSensitiveQuery(s string) string {
	q := strings.IndexByte(s, '?')
	if q < 0 {
		return s
	}
	end := len(s)
	if h := strings.IndexByte(s[q:], '#'); h >= 0 {
		end = q + h
	}
	pairs := strings.Split(s[q+1:end], "&")
	for i, p := range pairs {
		if k, _, ok := strings.Cut(p, "="); ok && sensitiveQueryParam(k) {
			pairs[i] = k + "=***"
		}
	}
	return s[:q+1] + strings.Join(pairs, "&") + s[end:]
}

// PathArgs passes the target files read and written to the policy check.
func (in NetRequestHTTPInput) PathArgs() (read, write []string) {
	for _, p := range []string{in.BodyFile, in.CACert, in.ClientCert, in.ClientKey} {
		if p != "" {
			read = append(read, p)
		}
	}
	return read, nil
}

// EntryPathArgs passes the file saved to, which a rename replaces as an entry (a link is replaced, not written through).
func (in NetRequestHTTPInput) EntryPathArgs() []string {
	if in.SaveTo != "" {
		return []string{in.SaveTo}
	}
	return nil
}

// NetRequestHTTPOutput is the output of net_request_http.
type NetRequestHTTPOutput struct {
	Status                int                 `json:"status"`
	StatusText            string              `json:"status_text"`
	Proto                 string              `json:"proto"`
	Headers               map[string]string   `json:"headers" jsonschema:"response headers (multiple values joined with , )"`
	HeadersMulti          map[string][]string `json:"headers_multi,omitempty" jsonschema:"values of each response header that has two or more (e.g. Set-Cookie), as arrays; headers holds them joined"`
	ResponseBody          string              `json:"response_body,omitempty"`
	ResponseBodyEncoding  string              `json:"response_body_encoding,omitempty" jsonschema:"text or base64"`
	ResponseBodyCharset   string              `json:"response_body_charset,omitempty" jsonschema:"set when the text response_body was converted to UTF-8 from this charset"`
	ResponseBodyBytes     *int64              `json:"response_body_bytes,omitempty" jsonschema:"size of the whole body: Content-Length (omitted when the server does not send it), or the bytes saved with save_to"`
	ResponseBodyTruncated bool                `json:"response_body_truncated,omitempty" jsonschema:"the body was longer than max_bytes; only the first max_bytes were received and returned"`
	TimedOut              bool                `json:"timed_out,omitempty" jsonschema:"timeout_sec ran out while the body was arriving; body holds what had arrived"`
	SavedTo               string              `json:"saved_to,omitempty"`
	FinalURL              string              `json:"final_url,omitempty" jsonschema:"set when redirects were followed"`
	Redirects             []string            `json:"redirects,omitempty"`
	TLS                   *TLSInfo            `json:"tls,omitempty"`
	DurationMs            int64               `json:"duration_ms"`
	// auditReason is recorded when an unresolved destination name was sent through a proxy.
	// It is not part of the tool result.
	auditReason string
}

// AuditSummary reports the HTTP status for the audit log, and the unresolved-name note when one was recorded.
func (o NetRequestHTTPOutput) AuditSummary() map[string]any {
	m := map[string]any{"status": o.Status}
	if o.auditReason != "" {
		m["reason"] = o.auditReason
	}
	return m
}

func (d *Deps) netRequestHTTP(ctx context.Context, req *mcp.CallToolRequest, in NetRequestHTTPInput) (*mcp.CallToolResult, NetRequestHTTPOutput, error) {
	// The arguments are checked before the request is sent.
	timeout, err := d.Cfg.TimeoutArg("timeout_sec", in.TimeoutSec, time.Second, d.Cfg.DefaultTimeout)
	if err != nil {
		return nil, NetRequestHTTPOutput{}, err
	}
	lim, err := d.bodyLimits(in)
	if err != nil {
		return nil, NetRequestHTTPOutput{}, err
	}
	method := strings.ToUpper(cmp.Or(in.Method, http.MethodGet))
	if d.Policy.ReadOnly && (!slices.Contains([]string{"GET", "HEAD", "OPTIONS"}, method) || in.SaveTo != "") {
		return nil, NetRequestHTTPOutput{}, failure.Errorf(failure.Denied, "policy: the target is read-only (started without --allow-write), so net_request_http allows only GET, HEAD and OPTIONS without save_to")
	}
	if in.SaveTo != "" {
		// The file is replaced as an entry: use the cleaned form, so the policy check and the rename act on one entry.
		saveTo, err := policy.CleanEntry(in.SaveTo)
		if err != nil {
			return nil, NetRequestHTTPOutput{}, err
		}
		in.SaveTo = saveTo
	}
	u, err := url.Parse(in.URL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || (u.Host == "" && in.UnixSocket == "") {
		return nil, NetRequestHTTPOutput{}, failure.Errorf(failure.Invalid, "url must be an absolute http or https URL: %q", in.URL)
	}
	ct, err := parseConnectTo(in, u)
	if err != nil {
		return nil, NetRequestHTTPOutput{}, err
	}
	var note string
	if ct != nil {
		// The allow rules apply to the destination actually connected to, not to the URL host.
		// connect_to dials directly, so an unresolved name is not a proxy question.
		err = d.Policy.CheckHost(ct.host, ct.port)
	} else {
		note, err = d.checkURL(u, in)
	}
	if err != nil {
		return nil, NetRequestHTTPOutput{}, err
	}

	tr, err := d.httpTransport(in, u, ct)
	if err != nil {
		return nil, NetRequestHTTPOutput{}, err
	}
	defer tr.CloseIdleConnections()

	var out NetRequestHTTPOutput
	out.auditReason = note
	client := &http.Client{Transport: tr, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		if in.NoRedirects {
			return http.ErrUseLastResponse
		}
		if len(via) >= 10 {
			return errors.New("stopped after 10 redirects")
		}
		// A hop to the URL's own host and port is connected to connect_to, which was checked above.
		if ct == nil || !ct.appliesTo(r.URL) {
			hop, err := d.checkURL(r.URL, in)
			if err != nil {
				return err
			}
			if hop != "" {
				out.auditReason = hop
			}
		}
		out.Redirects = append(out.Redirects, r.URL.String())
		return nil
	}}

	parent := ctx
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	body, err := requestBody(in)
	if err != nil {
		return nil, NetRequestHTTPOutput{}, err
	}
	if c, ok := body.(io.Closer); ok {
		defer c.Close()
	}
	hreq, err := newRequest(ctx, method, u, body, in.Headers)
	if err != nil {
		return nil, NetRequestHTTPOutput{}, err
	}

	start := time.Now()
	resp, err := client.Do(hreq)
	if err != nil {
		return nil, NetRequestHTTPOutput{}, err
	}
	defer resp.Body.Close()
	out.Status, out.StatusText, out.Proto = resp.StatusCode, http.StatusText(resp.StatusCode), resp.Proto
	out.Headers = map[string]string{}
	for k, v := range resp.Header {
		out.Headers[k] = strings.Join(v, ", ")
		if len(v) >= 2 {
			if out.HeadersMulti == nil {
				out.HeadersMulti = map[string][]string{}
			}
			out.HeadersMulti[k] = slices.Clone(v)
		}
	}
	if len(out.Redirects) > 0 {
		out.FinalURL = resp.Request.URL.String()
	}
	if resp.TLS != nil {
		out.TLS = tlsInfo(resp.TLS, resp.Request.URL.Hostname(), tr.TLSClientConfig)
	}

	pr := d.progress(ctx, req)
	if in.SaveTo != "" {
		err = d.saveBody(ctx, resp, in.SaveTo, pr, &out)
	} else {
		err = d.readBody(resp, lim, &out)
		// A timeout while the body arrives returns what arrived; a cancel of the call is an error.
		if err != nil && ctx.Err() == context.DeadlineExceeded && parent.Err() == nil {
			out.TimedOut, err = true, nil
		}
	}
	out.DurationMs = time.Since(start).Milliseconds()
	if err != nil {
		return nil, NetRequestHTTPOutput{}, err
	}
	return nil, out, nil
}

// httpTransport builds the transport for one request: TLS options, the proxy (environment, the
// client proxy, an explicit URL or none) and an optional Unix socket.
func (d *Deps) httpTransport(in NetRequestHTTPInput, u *url.URL, ct *connectTo) (*http.Transport, error) {
	tlsConf, err := tlsArgs{Insecure: in.Insecure, CACert: in.CACert, ClientCert: in.ClientCert, ClientKey: in.ClientKey}.config()
	if err != nil {
		return nil, err
	}
	tr := &http.Transport{TLSClientConfig: tlsConf, Proxy: envProxy, ForceAttemptHTTP2: true}
	if d.Proxy != nil {
		tr.Proxy = d.Proxy.Proxy
	}
	switch in.Proxy {
	case "":
	case "none":
		tr.Proxy = nil
	default:
		pu, err := url.Parse(in.Proxy)
		if err != nil {
			return nil, fmt.Errorf("proxy: %w", err)
		}
		// The request is sent to the proxy, so the proxy is a destination the allow-host policy covers.
		if pu.Hostname() == "" {
			return nil, failure.Errorf(failure.Invalid, "proxy: %q has no host", in.Proxy)
		}
		port := cmp.Or(pu.Port(), defaultPort(pu.Scheme), "80")
		n, _ := strconv.Atoi(port)
		if err := d.Policy.CheckHost(pu.Hostname(), n); err != nil {
			return nil, err
		}
		tr.Proxy = http.ProxyURL(pu)
	}
	if in.UnixSocket != "" {
		tr.Proxy = nil
		tr.DialContext = func(ctx context.Context, _, _ string) (net.Conn, error) {
			var dl net.Dialer
			return dl.DialContext(ctx, "unix", in.UnixSocket)
		}
		return tr, nil
	}
	if ct != nil {
		// Only the connection to the URL's host and port is redirected; other hosts (redirects) are
		// dialed as usual, after the policy check of the redirect hop.
		tr.Proxy = nil
		target := ct.addr()
		tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
			if strings.EqualFold(addr, ct.origin) {
				return d.Policy.DialContext(ctx, network, target)
			}
			return d.Policy.DialContext(ctx, network, addr)
		}
		return tr, nil
	}
	// --allow-host is checked on the URL by name. The connection is then made to the address the name
	// resolves to at that moment, so the policy checks that address too (CIDR rules). A proxy chosen
	// from the environment or the client proxy was not checked by name and is connected to as is;
	// an explicit proxy argument was checked above and is treated like the destination.
	var viaProxy sync.Map
	if in.Proxy == "" && tr.Proxy != nil {
		next := tr.Proxy
		tr.Proxy = func(r *http.Request) (*url.URL, error) {
			pu, err := next(r)
			if pu != nil {
				viaProxy.Store(proxyDialAddr(pu), true)
			}
			return pu, err
		}
	}
	tr.DialContext = func(ctx context.Context, network, addr string) (net.Conn, error) {
		if _, ok := viaProxy.Load(addr); ok {
			var dl net.Dialer
			return dl.DialContext(ctx, network, addr)
		}
		return d.Policy.DialContext(ctx, network, addr)
	}
	return tr, nil
}

// connectTo is a parsed connect_to argument. origin is the host:port of the request URL it replaces.
type connectTo struct {
	host   string
	port   int
	origin string
}

func (c *connectTo) addr() string { return net.JoinHostPort(c.host, strconv.Itoa(c.port)) }

// urlAddr returns the host:port the transport dials for u.
func urlAddr(u *url.URL) string {
	return net.JoinHostPort(u.Hostname(), cmp.Or(u.Port(), defaultPort(u.Scheme), "80"))
}

// appliesTo reports whether u has the host and port that connect_to replaces.
func (c *connectTo) appliesTo(u *url.URL) bool { return strings.EqualFold(urlAddr(u), c.origin) }

// parseConnectTo validates connect_to (HOST:PORT) and its combinations. It returns nil when unset.
func parseConnectTo(in NetRequestHTTPInput, u *url.URL) (*connectTo, error) {
	if in.ConnectTo == "" {
		return nil, nil
	}
	if in.UnixSocket != "" {
		return nil, failure.Errorf(failure.Invalid, "connect_to cannot be combined with unix_socket")
	}
	if in.Proxy != "" && in.Proxy != "none" {
		return nil, failure.Errorf(failure.Invalid, "connect_to connects directly and cannot be combined with proxy (use none or omit it)")
	}
	host, ps, err := net.SplitHostPort(in.ConnectTo)
	if err != nil || host == "" {
		return nil, failure.Errorf(failure.Invalid, "connect_to must be HOST:PORT (IPv6 as [::1]:443): %q", in.ConnectTo)
	}
	port, err := strconv.Atoi(ps)
	if err != nil || port < 1 || port > 65535 {
		return nil, failure.Errorf(failure.Invalid, "connect_to port must be 1-65535: %q", in.ConnectTo)
	}
	return &connectTo{host, port, urlAddr(u)}, nil
}

// proxyDialAddr returns the host:port the transport dials for the proxy URL pu.
func proxyDialAddr(pu *url.URL) string {
	port := pu.Port()
	if port == "" {
		switch pu.Scheme {
		case "https":
			port = "443"
		case "socks5", "socks5h":
			port = "1080"
		default:
			port = "80"
		}
	}
	return net.JoinHostPort(pu.Hostname(), port)
}

// newRequest builds the request with headers (a Host header sets the request host) and the
// length of a file body.
func newRequest(ctx context.Context, method string, u *url.URL, body io.Reader, headers map[string]string) (*http.Request, error) {
	hreq, err := http.NewRequestWithContext(ctx, method, u.String(), body)
	if err != nil {
		return nil, err
	}
	for k, v := range headers {
		if strings.EqualFold(k, "Host") {
			hreq.Host = v
			continue
		}
		hreq.Header.Set(k, v)
	}
	if f, ok := body.(*os.File); ok {
		if st, err := f.Stat(); err == nil {
			hreq.ContentLength = st.Size()
		}
	}
	return hreq, nil
}

// envProxy is the proxy taken from the environment. http.ProxyFromEnvironment caches that
// environment for the life of the process, so tests replace envProxy. The dial and the
// unresolved-name check both use it, and so see the same choice.
var envProxy = http.ProxyFromEnvironment

// checkURL checks whether the policy allows the URL's destination. When the request goes
// through a proxy and a deny range is set, a name this machine cannot resolve is refused
// if --deny-unresolved is on, and otherwise noted for the audit log. note is empty when
// the request is unchanged.
func (d *Deps) checkURL(u *url.URL, in NetRequestHTTPInput) (note string, err error) {
	if in.UnixSocket != "" {
		return "", d.Policy.CheckUnixSocket(in.UnixSocket)
	}
	port := cmp.Or(u.Port(), defaultPort(u.Scheme), "80")
	n, _ := strconv.Atoi(port)
	host := u.Hostname()
	// The checks of this request share one resolution of the name.
	res := policy.NewResolution(host)
	if err := d.Policy.CheckHostWith(res, n); err != nil {
		return "", err
	}
	pu := d.hopProxy(in, u)
	if pu == nil {
		return "", nil
	}
	has, unresolved := d.Policy.ResolveDenyWith(res)
	if !has || !unresolved {
		return "", nil
	}
	if d.Policy.DenyUnresolved() {
		return "", policy.UnresolvedDenyError(host, "--deny-unresolved")
	}
	return policy.UnresolvedAuditReason, nil
}

// hopProxy is the upstream proxy for u, chosen the same way as httpTransport: a Unix socket,
// connect_to, or proxy "none" is direct. An explicit proxy URL is used when it parses and
// has a host; a malformed proxy is left for httpTransport to report. Otherwise the client
// proxy or the environment is asked. A nil URL, or an error from that function, is direct.
func (d *Deps) hopProxy(in NetRequestHTTPInput, u *url.URL) *url.URL {
	if in.UnixSocket != "" || in.ConnectTo != "" || in.Proxy == "none" {
		return nil
	}
	if in.Proxy != "" {
		pu, err := url.Parse(in.Proxy)
		if err != nil || pu == nil || pu.Hostname() == "" {
			return nil
		}
		return pu
	}
	var fn func(*http.Request) (*url.URL, error)
	if d.Proxy != nil {
		fn = d.Proxy.Proxy
	} else {
		fn = envProxy
	}
	if fn == nil {
		return nil
	}
	pu, err := fn(&http.Request{URL: u})
	if err != nil || pu == nil {
		return nil
	}
	return pu
}

func requestBody(in NetRequestHTTPInput) (io.Reader, error) {
	switch {
	case in.BodyFile != "" && in.Body != "":
		return nil, failure.Errorf(failure.Invalid, "body and body_file are mutually exclusive")
	case in.BodyFile != "":
		return os.Open(in.BodyFile)
	case in.Body == "":
		return nil, nil
	}
	b, err := decodeData("body", in.BodyEncoding, "", in.Body)
	if err != nil {
		return nil, err
	}
	return bytes.NewReader(b), nil
}

// bodyLimits are the checked response body arguments of net_request_http.
type bodyLimits struct {
	enc      string // response_body_encoding with its default
	maxBytes int    // bytes of the body to read
	b64Max   int    // bytes of a body returned as base64
}

// bodyLimits checks response_body_encoding and max_bytes. max_bytes is at most the output limit
// (3/4 of it for base64). auto reads up to the output limit so that a textual body is returned up to
// that limit; a body judged binary is cut to the base64 budget afterwards (decodeBody).
func (d *Deps) bodyLimits(in NetRequestHTTPInput) (bodyLimits, error) {
	enc, err := dataEncodingArg("response_body", in.ResponseBodyEncoding, "auto", "", "auto", "text", "base64")
	if err != nil {
		return bodyLimits{}, err
	}
	limit, setting := d.Cfg.MaxOutputBytes, "--max-output"
	if enc == "base64" {
		limit, setting = d.base64Budget(), "3/4 of --max-output"
	}
	maxBytes, err := boundedArg("max_bytes", in.MaxBytes, limit, limit, setting)
	if err != nil {
		return bodyLimits{}, err
	}
	return bodyLimits{enc: enc, maxBytes: maxBytes, b64Max: min(maxBytes, d.base64Budget())}, nil
}

func (d *Deps) readBody(resp *http.Response, lim bodyLimits, out *NetRequestHTTPOutput) error {
	enc, maxBytes, b64Max := lim.enc, lim.maxBytes, lim.b64Max
	if resp.ContentLength >= 0 {
		out.ResponseBodyBytes = &resp.ContentLength
	}
	// Read one byte past the limit to learn whether there is more, then stop receiving.
	buf, readErr := io.ReadAll(io.LimitReader(resp.Body, int64(maxBytes)+1))
	if len(buf) > maxBytes {
		buf, out.ResponseBodyTruncated = buf[:maxBytes], true
	}
	if err := d.decodeBody(buf, enc, b64Max, resp, out); err != nil {
		return err
	}
	return readErr
}

// decodeBody puts buf into out as text or base64 according to enc and the Content-Type: auto
// chooses text for a textual media type, a declared charset other than UTF-8, or valid UTF-8 when
// there is no media type. Text in a declared charset is decoded from it. A body that auto returns
// as base64 is cut to b64Max bytes and marked truncated.
func (d *Deps) decodeBody(buf []byte, enc string, b64Max int, resp *http.Response, out *NetRequestHTTPOutput) error {
	mediaType, params, _ := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	charset := strings.ToLower(params["charset"])
	foreign := charset != "" && charset != "utf-8" && charset != "us-ascii"
	isText := func() bool {
		return foreign || textual(mediaType) || (mediaType == "" && textenc.ValidTruncated(buf))
	}
	if out.ResponseBodyTruncated && (enc == "text" || enc == "auto" && isText()) {
		buf = buf[:len(buf)-textenc.IncompleteTail(buf)]
	}
	out.ResponseBody, out.ResponseBodyEncoding = encodeData(buf, enc, isText)
	if out.ResponseBodyEncoding == "base64" && len(buf) > b64Max {
		buf, out.ResponseBodyTruncated = buf[:b64Max], true
		out.ResponseBody = base64.StdEncoding.EncodeToString(buf)
	}
	if out.ResponseBodyEncoding == "base64" {
		if err := d.screenBase64(buf); err != nil {
			out.ResponseBody, out.ResponseBodyEncoding = "", ""
			return err
		}
	}
	if out.ResponseBodyEncoding == "text" && foreign {
		if e, err := textenc.Lookup(charset); err == nil && !e.IsUTF8() {
			out.ResponseBody = e.Decode(buf)
			out.ResponseBodyCharset = e.Name
		}
	}
	return nil
}

// textual reports whether the body should be returned as text.
func textual(mediaType string) bool {
	switch {
	case strings.HasPrefix(mediaType, "text/"):
		return true
	case strings.HasSuffix(mediaType, "+json"), strings.HasSuffix(mediaType, "+xml"):
		return true
	}
	return slices.Contains([]string{"application/json", "application/xml", "application/javascript",
		"application/x-www-form-urlencoded", "application/yaml", "application/x-yaml", "application/x-ndjson",
		"application/problem+json", "application/graphql"}, mediaType)
}

// saveBody writes a 2xx response body to path through a temporary file beside it, renamed over
// path once the whole body has arrived; on any failure path stays as it was. Other responses are
// not saved: the error carries the status and the start of the body.
func (d *Deps) saveBody(ctx context.Context, resp *http.Response, path string, pr *progress, out *NetRequestHTTPOutput) error {
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		head, _ := io.ReadAll(io.LimitReader(resp.Body, int64(d.Cfg.MaxOutputBytes)))
		head = head[:len(head)-textenc.IncompleteTail(head)]
		return fmt.Errorf("HTTP %d: not saved to %s: %s", resp.StatusCode, path, strings.ToValidUTF8(string(head), "�"))
	}
	if err := checkSpace(path, resp.ContentLength); err != nil {
		return err
	}
	f, err := createTemp(path, 0o666)
	if err != nil {
		return err
	}
	done := false
	defer func() {
		if !done {
			f.Close()
			os.Remove(f.Name())
		}
	}()
	total := float64(max(resp.ContentLength, 0))
	var n int64
	buf := make([]byte, 256<<10)
	for {
		k, rerr := resp.Body.Read(buf)
		if k > 0 {
			if _, err := f.Write(buf[:k]); err != nil {
				return err
			}
			n += int64(k)
			pr.report(float64(n), total, fmt.Sprintf("%d bytes downloaded", n), false)
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	if err := f.Close(); err != nil {
		return err
	}
	// The save replaces the directory entry. Identify it without following a final
	// symlink, then rename. The descriptor is closed before the rename; the gap after
	// that close is the one described at the top of target.go (openat would be required to close it).
	if err := guardOpen(ctx, path); err != nil {
		return err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return err
	}
	done = true
	out.ResponseBodyBytes = &n
	out.SavedTo = absPath(path)
	return nil
}
