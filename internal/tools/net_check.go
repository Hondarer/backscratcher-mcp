package tools

import (
	"cmp"
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---- net_check ----

// NetCheckInput is the input of net_check.
type NetCheckInput struct {
	Targets    []string `json:"targets" jsonschema:"targets to check: host:port (DNS + TCP), host (DNS only), or URL (https implies tls); IPv6 as [::1]:443"`
	TLS        bool     `json:"tls,omitempty" jsonschema:"perform a TLS handshake on each port and report certificate details"`
	CACert     string   `json:"ca_cert,omitempty" jsonschema:"with TLS (tls or an https:// target): remote PEM file with additional trusted CA certificates, used for verified and verify_error"`
	ClientCert string   `json:"client_cert,omitempty" jsonschema:"with TLS: remote PEM client certificate for mTLS (requires client_key)"`
	ClientKey  string   `json:"client_key,omitempty" jsonschema:"with TLS: remote PEM private key for client_cert"`
	ServerName string   `json:"server_name,omitempty" jsonschema:"with TLS: name sent as SNI and verified, for all targets (default each target host)"`
	TimeoutMs  int      `json:"timeout_ms,omitempty" jsonschema:"per-target timeout in ms (default 5000)"`
}

// AuditArgs hides the user information of URL targets (user:password@host) for audit logging.
func (in NetCheckInput) AuditArgs() any {
	targets := make([]string, len(in.Targets))
	for i, t := range in.Targets {
		targets[i] = hideUserInfo(t)
	}
	in.Targets = targets
	return in
}

// PathArgs passes the certificate files read to the policy check.
func (in NetCheckInput) PathArgs() (read, write []string) {
	return tlsFileArgs(in.CACert, in.ClientCert, in.ClientKey), nil
}

// NetCheckResult is the result for one destination.
type NetCheckResult struct {
	Target    string   `json:"target"`
	Host      string   `json:"host"`
	Port      int      `json:"port,omitempty"`
	Addresses []string `json:"addresses,omitempty" jsonschema:"resolved IP addresses"`
	DNSMs     int64    `json:"dns_ms"`
	Connected *bool    `json:"connected,omitempty" jsonschema:"TCP connection succeeded (absent for DNS-only targets)"`
	ConnectMs int64    `json:"connect_ms,omitempty"`
	TLS       *TLSInfo `json:"tls,omitempty"`
	Error     string   `json:"error,omitempty"`
}

// NetCheckOutput is the output of net_check.
type NetCheckOutput struct {
	Results []NetCheckResult `json:"results"`
}

func (d *Deps) netCheck(ctx context.Context, _ *mcp.CallToolRequest, in NetCheckInput) (*mcp.CallToolResult, NetCheckOutput, error) {
	if len(in.Targets) == 0 {
		return nil, NetCheckOutput{}, errors.New("targets is required")
	}
	if len(in.Targets) > 100 {
		return nil, NetCheckOutput{}, errors.New("at most 100 targets")
	}
	ta := tlsArgs{Insecure: true, CACert: in.CACert, ClientCert: in.ClientCert, ClientKey: in.ClientKey, ServerName: in.ServerName}
	// An https:// target uses TLS without tls: true, so it also accepts the TLS arguments.
	useTLS := in.TLS
	for _, t := range in.Targets {
		if _, _, isTLS, err := parseTarget(t); err == nil && isTLS {
			useTLS = true
		}
	}
	if err := ta.requireTLS(useTLS); err != nil {
		return nil, NetCheckOutput{}, err
	}
	var tlsConf *tls.Config
	if useTLS {
		var err error
		// A failed verification does not stop the handshake; verified and verify_error report it.
		if tlsConf, err = ta.config(); err != nil {
			return nil, NetCheckOutput{}, err
		}
	}
	if tlsConf == nil {
		tlsConf = &tls.Config{InsecureSkipVerify: true}
	}
	timeout := time.Duration(orDefaultInt(in.TimeoutMs, 5000)) * time.Millisecond
	out := NetCheckOutput{Results: make([]NetCheckResult, len(in.Targets))}
	done := make(chan struct{})
	for i, t := range in.Targets {
		go func() {
			out.Results[i] = d.checkTarget(ctx, t, in.TLS, tlsConf, in.ServerName, timeout)
			done <- struct{}{}
		}()
	}
	for range in.Targets {
		<-done
	}
	return nil, out, nil
}

func (d *Deps) checkTarget(ctx context.Context, target string, useTLS bool, tlsConf *tls.Config, serverName string, timeout time.Duration) NetCheckResult {
	r := NetCheckResult{Target: target}
	host, port, isTLS, err := parseTarget(target)
	if err != nil {
		r.Error = err.Error()
		return r
	}
	r.Host, r.Port = host, port
	useTLS = useTLS || isTLS
	if err := d.Policy.CheckHost(host, port); err != nil {
		r.Error = err.Error()
		return r
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	start := time.Now()
	addrs, err := net.DefaultResolver.LookupHost(ctx, host)
	r.DNSMs = time.Since(start).Milliseconds()
	if err != nil {
		r.Error = err.Error()
		return r
	}
	r.Addresses = addrs
	if port == 0 {
		return r
	}
	start = time.Now()
	conn, err := d.Policy.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	r.ConnectMs = time.Since(start).Milliseconds()
	ok := err == nil
	r.Connected = &ok
	if err != nil {
		r.Error = err.Error()
		return r
	}
	defer conn.Close()
	if useTLS {
		// Detect whether the server requests a client certificate. Return the configured one, if any.
		var requested atomic.Bool
		tc, info, err := handshakeTLS(ctx, conn, host, serverName, clientCertRequestConfig(tlsConf, &requested))
		if err != nil {
			r.Error = err.Error()
			return r
		}
		r.TLS = info
		if requested.Load() && tc.ConnectionState().Version == tls.VersionTLS13 {
			if _, err := waitClientCertVerdict(ctx, tc, time.Duration(r.ConnectMs)*time.Millisecond); err != nil {
				r.Error = err.Error()
			}
		}
	}
	return r
}

// parseTarget splits a net_check destination into host, port (0 if absent) and whether to use TLS.
func parseTarget(t string) (host string, port int, isTLS bool, err error) {
	if strings.Contains(t, "://") {
		u, err := url.Parse(t)
		if err != nil {
			return "", 0, false, err
		}
		host = u.Hostname()
		ps := cmp.Or(u.Port(), defaultPort(u.Scheme))
		if ps == "" {
			if p, err := net.LookupPort("tcp", u.Scheme); err == nil {
				ps = strconv.Itoa(p)
			}
		}
		port, _ = strconv.Atoi(ps)
		return host, port, u.Scheme == "https", nil
	}
	if h, p, err := net.SplitHostPort(t); err == nil {
		n, err := strconv.Atoi(p)
		if err != nil {
			if n, err = net.LookupPort("tcp", p); err != nil {
				return "", 0, false, fmt.Errorf("bad port %q", p)
			}
		}
		return h, n, false, nil
	}
	return strings.Trim(t, "[]"), 0, false, nil
}
