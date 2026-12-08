package tools

import (
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"os"
	"time"
)

// TLSInfo describes the TLS connection and the peer's certificate.
type TLSInfo struct {
	Version     string   `json:"version"`
	Subject     string   `json:"subject,omitempty"`
	Issuer      string   `json:"issuer,omitempty"`
	DNSNames    []string `json:"dns_names,omitempty"`
	NotBefore   string   `json:"not_before,omitempty"`
	NotAfter    string   `json:"not_after,omitempty"`
	DaysLeft    int      `json:"days_left,omitempty"`
	Verified    bool     `json:"verified"`
	VerifyError string   `json:"verify_error,omitempty"`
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
			return fmt.Errorf("%s requires tls: true", n.name)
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
			return nil, fmt.Errorf("ca_cert: no certificates found in %s", a.CACert)
		}
		c.RootCAs = pool
	}
	if a.ClientCert != "" || a.ClientKey != "" {
		if a.ClientCert == "" || a.ClientKey == "" {
			return nil, errors.New("client_cert and client_key must be given together")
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
	info := &TLSInfo{Version: tls.VersionName(cs.Version)}
	if len(cs.PeerCertificates) == 0 {
		return info
	}
	leaf := cs.PeerCertificates[0]
	info.Subject = leaf.Subject.String()
	info.Issuer = leaf.Issuer.String()
	info.DNSNames = leaf.DNSNames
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
