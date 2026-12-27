package tools

import (
	"cmp"
	"context"
	"crypto/tls"
	"net"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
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
	TLSChain   bool     `json:"tls_chain,omitempty" jsonschema:"with TLS: add tls.chain, the certificates in the order the server sent them (subject, issuer, not_before, not_after, sha256, is_ca)"`
	DNSTypes   []string `json:"dns_types,omitempty" jsonschema:"record types to query for each target host: A, AAAA, CNAME, MX, TXT, SRV, NS, PTR (PTR only for an IP address target); results in dns_records"`
	Nameserver string   `json:"nameserver,omitempty" jsonschema:"IP or IP:port (default port 53) of the name server for dns_types and for resolving the TCP destination; checked against the destination policy"`
	TimeoutMs  int      `json:"timeout_ms,omitempty" jsonschema:"per-target timeout in ms (default 5000; max: --max-timeout, larger values are an error)"`
}

// HandlerChecks reports that the handler checks each destination, including the hops of a proxy.
func (NetCheckInput) HandlerChecks() handlerChecks { return handlerChecks{hosts: true} }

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
	Target     string            `json:"target"`
	Host       string            `json:"host"`
	Port       int               `json:"port,omitempty"`
	Addresses  []string          `json:"addresses,omitempty" jsonschema:"resolved IP addresses"`
	DNSMs      int64             `json:"dns_ms"`
	Nameserver string            `json:"nameserver,omitempty" jsonschema:"name server used (host:port), when the nameserver argument was given"`
	DNSRecords map[string]any    `json:"dns_records,omitempty" jsonschema:"with dns_types: record type to values (strings; MX as {host, pref}; SRV as {target, port, priority, weight})"`
	DNSErrors  map[string]string `json:"dns_errors,omitempty" jsonschema:"with dns_types: record type to the reason it failed"`
	Connected  *bool             `json:"connected,omitempty" jsonschema:"TCP connection succeeded (absent for DNS-only targets)"`
	ConnectMs  int64             `json:"connect_ms,omitempty"`
	TLS        *TLSInfo          `json:"tls,omitempty"`
	Error      string            `json:"error,omitempty"`
}

// NetCheckOutput is the output of net_check.
type NetCheckOutput struct {
	Results []NetCheckResult `json:"results"`
}

func (d *Deps) netCheck(ctx context.Context, _ *mcp.CallToolRequest, in NetCheckInput) (*mcp.CallToolResult, NetCheckOutput, error) {
	if len(in.Targets) == 0 {
		return nil, NetCheckOutput{}, failure.Errorf(failure.Invalid, "targets is required")
	}
	if len(in.Targets) > 100 {
		return nil, NetCheckOutput{}, failure.Errorf(failure.Invalid, "at most 100 targets")
	}
	timeout, err := d.Cfg.TimeoutArg("timeout_ms", in.TimeoutMs, time.Millisecond, 5*time.Second)
	if err != nil {
		return nil, NetCheckOutput{}, err
	}
	types, err := normalizeDNSTypes(in.DNSTypes)
	if err != nil {
		return nil, NetCheckOutput{}, err
	}
	var ns string
	if in.Nameserver != "" {
		nh, np, err := parseNameserver(in.Nameserver)
		if err != nil {
			return nil, NetCheckOutput{}, err
		}
		// The name server is a destination like any other: a refusal fails the whole call.
		if err := d.Policy.CheckHost(nh, np); err != nil {
			return nil, NetCheckOutput{}, err
		}
		ns = net.JoinHostPort(nh, strconv.Itoa(np))
	}
	// Without a name server, A and AAAA come from the OS resolver as before; dns_types always uses
	// the Go resolver (the name servers of the OS configuration unless one was given).
	resolver, typesResolver := net.DefaultResolver, d.dnsResolver(ns)
	if ns != "" {
		resolver = typesResolver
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
	if in.TLSChain && !useTLS {
		return nil, NetCheckOutput{}, failure.Errorf(failure.Invalid, "tls_chain requires tls: true")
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
	tlsConf.NextProtos = []string{"h2", "http/1.1"}
	out := NetCheckOutput{Results: make([]NetCheckResult, len(in.Targets))}
	done := make(chan struct{})
	for i, t := range in.Targets {
		go func() {
			out.Results[i] = d.checkTarget(ctx, t, in.TLS, tlsConf, in.ServerName, in.TLSChain, timeout, dnsCheck{resolver: resolver, typesResolver: typesResolver, types: types, nameserver: ns})
			done <- struct{}{}
		}()
	}
	for range in.Targets {
		<-done
	}
	return nil, out, nil
}

// dnsCheck is how net_check resolves: resolver for the A and AAAA lookup of the TCP destination
// (the OS resolver unless a name server was given), typesResolver for dns_types.
type dnsCheck struct {
	resolver, typesResolver *net.Resolver
	types                   []string
	nameserver              string
}

func (d *Deps) checkTarget(ctx context.Context, target string, useTLS bool, tlsConf *tls.Config, serverName string, wantChain bool, timeout time.Duration, dc dnsCheck) NetCheckResult {
	r := NetCheckResult{Target: target, Nameserver: dc.nameserver}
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
	addrs, err := dc.resolver.LookupHost(ctx, host)
	r.DNSMs = time.Since(start).Milliseconds()
	if len(dc.types) > 0 {
		r.DNSRecords, r.DNSErrors = lookupDNS(ctx, dc.typesResolver, host, dc.types)
	}
	if err != nil {
		r.Error = err.Error()
		return r
	}
	r.Addresses = addrs
	if port == 0 {
		return r
	}
	start = time.Now()
	var conn net.Conn
	if dc.nameserver != "" {
		// Connect to the addresses the given name server returned, not to a name the OS resolves.
		conn, err = d.dialResolved(ctx, host, port, addrs)
	} else {
		conn, err = d.Policy.DialContext(ctx, "tcp", net.JoinHostPort(host, strconv.Itoa(port)))
	}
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
		if wantChain {
			info.Chain = tlsChain(tc.ConnectionState().PeerCertificates)
		}
		if requested.Load() && tc.ConnectionState().Version == tls.VersionTLS13 {
			if _, err := clientCertVerdict(ctx, tc, time.Duration(r.ConnectMs)*time.Millisecond); err != nil {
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
				return "", 0, false, failure.Errorf(failure.Invalid, "bad port %q", p)
			}
		}
		return h, n, false, nil
	}
	return strings.Trim(t, "[]"), 0, false, nil
}
