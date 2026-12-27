package tools

import (
	"cmp"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"sync/atomic"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// TLSInfo describes the TLS connection and the peer's certificate.
type TLSInfo struct {
	Version     string    `json:"version"`
	CipherSuite string    `json:"cipher_suite,omitempty" jsonschema:"negotiated cipher suite, for example TLS_AES_128_GCM_SHA256"`
	ALPN        string    `json:"alpn,omitempty" jsonschema:"negotiated application protocol, for example h2 (absent when none was negotiated)"`
	Subject     string    `json:"subject,omitempty"`
	Issuer      string    `json:"issuer,omitempty"`
	DNSNames    []string  `json:"dns_names,omitempty"`
	IPSANs      []string  `json:"ip_sans,omitempty" jsonschema:"IP address SANs of the leaf certificate"`
	SHA256      string    `json:"sha256,omitempty" jsonschema:"SHA-256 fingerprint of the leaf certificate (hex, no colons)"`
	NotBefore   string    `json:"not_before,omitempty"`
	NotAfter    string    `json:"not_after,omitempty"`
	DaysLeft    int       `json:"days_left,omitempty"`
	Verified    bool      `json:"verified"`
	VerifyError string    `json:"verify_error,omitempty"`
	Chain       []TLSCert `json:"chain,omitempty" jsonschema:"net_check with tls_chain: the certificates in the order the server sent them"`
}

// TLSCert is one certificate of the chain the server sent.
type TLSCert struct {
	Subject   string `json:"subject"`
	Issuer    string `json:"issuer"`
	NotBefore string `json:"not_before"`
	NotAfter  string `json:"not_after"`
	SHA256    string `json:"sha256" jsonschema:"SHA-256 fingerprint (hex, no colons)"`
	IsCA      bool   `json:"is_ca"`
}

// certSHA256 is the SHA-256 fingerprint of a certificate as lower-case hex.
func certSHA256(c *x509.Certificate) string {
	sum := sha256.Sum256(c.Raw)
	return hex.EncodeToString(sum[:])
}

// tlsChain describes the certificates in the order the server sent them.
func tlsChain(certs []*x509.Certificate) []TLSCert {
	out := make([]TLSCert, len(certs))
	for i, c := range certs {
		out[i] = TLSCert{
			Subject: c.Subject.String(), Issuer: c.Issuer.String(),
			NotBefore: c.NotBefore.Format(time.RFC3339), NotAfter: c.NotAfter.Format(time.RFC3339),
			SHA256: certSHA256(c), IsCA: c.IsCA,
		}
	}
	return out
}

// tlsArgs holds the TLS arguments shared by net_request_http, net_exchange and net_check.
// ServerName is not an argument of net_request_http.
type tlsArgs struct {
	Insecure   bool
	CACert     string
	ClientCert string
	ClientKey  string
	ServerName string
}

// requireTLS rejects the certificate and server name arguments when TLS is not in use.
func (a tlsArgs) requireTLS(useTLS bool) error {
	if useTLS {
		return nil
	}
	for _, n := range []struct{ name, v string }{{"ca_cert", a.CACert}, {"client_cert", a.ClientCert}, {"client_key", a.ClientKey}, {"server_name", a.ServerName}} {
		if n.v != "" {
			return failure.Errorf(failure.Invalid, "%s requires tls: true", n.name)
		}
	}
	return nil
}

// config builds the tls.Config. The server name is set per connection by handshakeTLS.
func (a tlsArgs) config() (*tls.Config, error) {
	c := &tls.Config{InsecureSkipVerify: a.Insecure}
	if a.CACert != "" {
		pem, err := os.ReadFile(a.CACert)
		if err != nil {
			return nil, fmt.Errorf("ca_cert: %w", err)
		}
		pool, err := x509.SystemCertPool()
		if err != nil || pool == nil {
			pool = x509.NewCertPool()
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, failure.Errorf(failure.Invalid, "ca_cert: no certificates found in %s", a.CACert)
		}
		c.RootCAs = pool
	}
	if a.ClientCert != "" || a.ClientKey != "" {
		if a.ClientCert == "" || a.ClientKey == "" {
			return nil, failure.Errorf(failure.Invalid, "client_cert and client_key must be given together")
		}
		cert, err := tls.LoadX509KeyPair(a.ClientCert, a.ClientKey)
		if err != nil {
			return nil, fmt.Errorf("client certificate: %w", err)
		}
		c.Certificates = []tls.Certificate{cert}
	}
	return c, nil
}

// handshakeTLS runs a TLS client handshake over conn and summarizes the result. The name (SNI and
// the name verified) is serverName, or host when serverName is empty.
func handshakeTLS(ctx context.Context, conn net.Conn, host, serverName string, conf *tls.Config) (*tls.Conn, *TLSInfo, error) {
	name := cmp.Or(serverName, host)
	c := conf.Clone()
	c.ServerName = name
	tc := tls.Client(conn, c)
	if err := tc.HandshakeContext(ctx); err != nil {
		return nil, nil, fmt.Errorf("tls handshake: %w", err)
	}
	st := tc.ConnectionState()
	return tc, tlsInfo(&st, name, c), nil
}

// defaultPort returns the port for http and https URLs without an explicit one, otherwise "".
func defaultPort(scheme string) string {
	switch scheme {
	case "https":
		return "443"
	case "http":
		return "80"
	}
	return ""
}

// tlsInfo summarizes the TLS connection. Even when verification was skipped, it shows what verification would have found.
func tlsInfo(cs *tls.ConnectionState, host string, conf *tls.Config) *TLSInfo {
	info := &TLSInfo{Version: tls.VersionName(cs.Version), CipherSuite: tls.CipherSuiteName(cs.CipherSuite), ALPN: cs.NegotiatedProtocol}
	if len(cs.PeerCertificates) == 0 {
		return info
	}
	leaf := cs.PeerCertificates[0]
	info.Subject = leaf.Subject.String()
	info.Issuer = leaf.Issuer.String()
	info.DNSNames = leaf.DNSNames
	for _, ip := range leaf.IPAddresses {
		info.IPSANs = append(info.IPSANs, ip.String())
	}
	info.SHA256 = certSHA256(leaf)
	info.NotBefore = leaf.NotBefore.Format(time.RFC3339)
	info.NotAfter = leaf.NotAfter.Format(time.RFC3339)
	info.DaysLeft = int(time.Until(leaf.NotAfter).Hours() / 24)
	opts := x509.VerifyOptions{DNSName: host, Intermediates: x509.NewCertPool()}
	if conf != nil {
		opts.Roots = conf.RootCAs
	}
	for _, c := range cs.PeerCertificates[1:] {
		opts.Intermediates.AddCert(c)
	}
	if _, err := leaf.Verify(opts); err != nil {
		info.VerifyError = err.Error()
	} else {
		info.Verified = true
	}
	return info
}

// tlsFileArgs returns the non-empty certificate file paths for the policy check.
func tlsFileArgs(paths ...string) []string {
	var out []string
	for _, p := range paths {
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

// isTLSAlert reports whether err is a TLS alert received from the peer. Reads after the handshake
// return it as a *net.OpError with Op "remote error" whose cause is not exported by crypto/tls.
func isTLSAlert(err error) bool {
	var ae tls.AlertError
	if errors.As(err, &ae) {
		return true
	}
	var oe *net.OpError
	return errors.As(err, &oe) && oe.Op == "remote error"
}

// isReadTimeout reports whether a read ended because its deadline passed or its context was canceled.
func isReadTimeout(err error) bool {
	var ne net.Error
	return errors.Is(err, os.ErrDeadlineExceeded) || errors.As(err, &ne) && ne.Timeout()
}

// readErrorCause returns the text of a read error without the connection addresses.
func readErrorCause(err error) string {
	var oe *net.OpError
	if errors.As(err, &oe) {
		return oe.Err.Error()
	}
	return err.Error()
}

// clientCertResetError reports a connection that a TLS 1.3 server which requested a client
// certificate reset without sending data or an alert. cause is the text of the read error.
func clientCertResetError(cause string) error {
	return fmt.Errorf("connection reset by the server after the TLS handshake (the server may have rejected the client certificate): %s", cause)
}

// pendingTLSAlert reads from conn for a short time and returns the TLS alert the peer sent, if any.
func pendingTLSAlert(conn net.Conn) error {
	conn.SetReadDeadline(time.Now().Add(200 * time.Millisecond))
	_, err := conn.Read(make([]byte, 1))
	if isTLSAlert(err) {
		return err
	}
	return nil
}

// clientCertWaitBounds are the lower and upper limits of the wait in waitClientCertVerdict.
const (
	clientCertWaitMin = 100 * time.Millisecond
	clientCertWaitMax = time.Second
)

// waitClientCertVerdict waits after a TLS handshake for the server's verdict on the client
// certificate and returns an error for an alert, a close, or any other read error such as a reset.
// It returns nil when data arrives or nothing happens within the wait (2 times connect, between
// 100 ms and 1 s, within ctx).
//
// Why net_check and net_exchange wait only when TLS 1.3 and a client certificate was requested: in
// TLS 1.3 the client finishes the handshake before the server has verified the client certificate,
// so a rejection arrives as an alert after the handshake succeeded. Without a read, net_check would
// report success for a certificate the server rejects, and net_exchange could lose the alert (see
// the call there, which waits before sending). In TLS 1.2 the rejection fails the handshake itself,
// and a server that did not request a certificate has no verdict to send. Waiting in those cases
// would only delay every call by the wait time, so the tools do not.
//
// A byte of application data read while waiting is returned so that the caller can keep it.
func waitClientCertVerdict(ctx context.Context, conn net.Conn, connect time.Duration) ([]byte, error) {
	wait := min(max(2*connect, clientCertWaitMin), clientCertWaitMax)
	deadline := time.Now().Add(wait)
	if d, ok := ctx.Deadline(); ok && d.Before(deadline) {
		deadline = d
	}
	conn.SetReadDeadline(deadline)
	defer conn.SetReadDeadline(time.Time{})
	b := make([]byte, 1)
	n, err := conn.Read(b)
	switch {
	case n > 0:
		return b[:n], nil
	case err == nil, isReadTimeout(err):
		return nil, nil
	case isTLSAlert(err):
		return nil, err
	case errors.Is(err, io.EOF):
		return nil, errors.New("connection closed by the server after the TLS handshake")
	}
	return nil, clientCertResetError(readErrorCause(err))
}

// clientCertVerdict is waitClientCertVerdict; tests replace it to observe whether a tool waits.
var clientCertVerdict = waitClientCertVerdict

// clientCertRequestConfig returns a copy of conf that sets requested when the server asks for a
// client certificate, and answers with the certificate of conf, if any.
func clientCertRequestConfig(conf *tls.Config, requested *atomic.Bool) *tls.Config {
	c := conf.Clone()
	c.GetClientCertificate = func(*tls.CertificateRequestInfo) (*tls.Certificate, error) {
		requested.Store(true)
		if len(conf.Certificates) > 0 {
			return &conf.Certificates[0], nil
		}
		return &tls.Certificate{}, nil
	}
	return c
}

// prefixConn returns the bytes of prefix before reading from Conn and forwards CloseWrite
// so a server that speaks first can still read the end of the client's request.
type prefixConn struct {
	net.Conn
	prefix []byte
}

func (c *prefixConn) Read(p []byte) (int, error) {
	if len(c.prefix) > 0 {
		n := copy(p, c.prefix)
		c.prefix = c.prefix[n:]
		return n, nil
	}
	return c.Conn.Read(p)
}

func (c *prefixConn) CloseWrite() error {
	if cw, ok := c.Conn.(interface{ CloseWrite() error }); ok {
		return cw.CloseWrite()
	}
	return nil
}
