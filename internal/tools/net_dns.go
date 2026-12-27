package tools

import (
	"context"
	"errors"
	"net"
	"net/netip"
	"slices"
	"strconv"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// dnsTypeNames are the record types net_check accepts in dns_types.
var dnsTypeNames = []string{"A", "AAAA", "CNAME", "MX", "TXT", "SRV", "NS", "PTR"}

// DNSMX is an MX record in dns_records.
type DNSMX struct {
	Host string `json:"host"`
	Pref uint16 `json:"pref"`
}

// DNSSRV is an SRV record in dns_records.
type DNSSRV struct {
	Target   string `json:"target"`
	Port     uint16 `json:"port"`
	Priority uint16 `json:"priority"`
	Weight   uint16 `json:"weight"`
}

// normalizeDNSTypes upper-cases the types, drops duplicates and rejects unknown ones.
func normalizeDNSTypes(types []string) ([]string, error) {
	var out []string
	seen := map[string]bool{}
	for _, t := range types {
		u := strings.ToUpper(strings.TrimSpace(t))
		if !slices.Contains(dnsTypeNames, u) {
			return nil, failure.Errorf(failure.Invalid, "unknown dns_types value %q (use %s)", t, strings.Join(dnsTypeNames, ", "))
		}
		if !seen[u] {
			seen[u] = true
			out = append(out, u)
		}
	}
	return out, nil
}

// parseNameserver parses IP or IP:port (default port 53; IPv6 as [::1]:53 or ::1) into host and port.
func parseNameserver(s string) (host string, port int, err error) {
	s = strings.TrimSpace(s)
	if a, perr := netip.ParseAddr(strings.Trim(s, "[]")); perr == nil && !strings.Contains(s, "]:") {
		return a.String(), 53, nil
	}
	h, ps, serr := net.SplitHostPort(s)
	if serr != nil {
		return "", 0, failure.Errorf(failure.Invalid, "nameserver %q must be IP or IP:port", s)
	}
	a, perr := netip.ParseAddr(h)
	if perr != nil {
		return "", 0, failure.Errorf(failure.Invalid, "nameserver %q: the host must be an IP address", s)
	}
	port, perr = strconv.Atoi(ps)
	if perr != nil || port < 1 || port > 65535 {
		return "", 0, failure.Errorf(failure.Invalid, "nameserver %q: bad port", s)
	}
	return a.String(), port, nil
}

// dnsResolver returns the Go resolver for the name server (host:port as JoinHostPort), or, when ns is
// empty, one that asks the name servers of the OS configuration. Dials to ns go through the policy.
func (d *Deps) dnsResolver(ns string) *net.Resolver {
	return &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, addr string) (net.Conn, error) {
			if ns == "" {
				return (&net.Dialer{}).DialContext(ctx, network, addr)
			}
			host, ps, _ := net.SplitHostPort(ns)
			port, _ := strconv.Atoi(ps)
			return policy.DialContext(ctx, net.Dialer{}, d.Policy.Control(host, port), network, ns)
		},
	}
}

// lookupDNS asks for each type. A type that fails goes to errs; the others continue.
func lookupDNS(ctx context.Context, r *net.Resolver, host string, types []string) (records map[string]any, errs map[string]string) {
	records, errs = map[string]any{}, map[string]string{}
	for _, t := range types {
		var v any
		var n int
		var err error
		switch t {
		case "A", "AAAA":
			var ips []net.IP
			network := map[string]string{"A": "ip4", "AAAA": "ip6"}[t]
			if ips, err = r.LookupIP(ctx, network, host); err == nil || len(ips) > 0 {
				s := make([]string, len(ips))
				for i, ip := range ips {
					s[i] = ip.String()
				}
				v, n = s, len(s)
			}
		case "CNAME":
			var c string
			// The resolver reports the queried name itself when it has no CNAME record.
			if c, err = r.LookupCNAME(ctx, host); err == nil && strings.TrimSuffix(c, ".") != strings.TrimSuffix(host, ".") {
				v, n = []string{c}, 1
			}
		case "MX":
			var mx []*net.MX
			mx, err = r.LookupMX(ctx, host)
			s := make([]DNSMX, len(mx))
			for i, m := range mx {
				s[i] = DNSMX{Host: m.Host, Pref: m.Pref}
			}
			v, n = s, len(s)
		case "TXT":
			var s []string
			s, err = r.LookupTXT(ctx, host)
			v, n = s, len(s)
		case "SRV":
			var srv []*net.SRV
			_, srv, err = r.LookupSRV(ctx, "", "", host)
			s := make([]DNSSRV, len(srv))
			for i, x := range srv {
				s[i] = DNSSRV{Target: x.Target, Port: x.Port, Priority: x.Priority, Weight: x.Weight}
			}
			v, n = s, len(s)
		case "NS":
			var ns []*net.NS
			ns, err = r.LookupNS(ctx, host)
			s := make([]string, len(ns))
			for i, x := range ns {
				s[i] = x.Host
			}
			v, n = s, len(s)
		case "PTR":
			if _, perr := netip.ParseAddr(host); perr != nil {
				errs[t] = "PTR is only queried for an IP address target"
				continue
			}
			var s []string
			s, err = r.LookupAddr(ctx, host)
			v, n = s, len(s)
		}
		switch {
		case n > 0:
			records[t] = v
		case err != nil:
			errs[t] = err.Error()
		default:
			errs[t] = "no records"
		}
	}
	if len(records) == 0 {
		records = nil
	}
	if len(errs) == 0 {
		errs = nil
	}
	return records, errs
}

// dialResolved connects to the addresses in turn, applying the policy to each address actually
// connected to (the host-name rules still apply to host).
func (d *Deps) dialResolved(ctx context.Context, host string, port int, addrs []string) (net.Conn, error) {
	var errs []error
	for _, a := range addrs {
		c, err := policy.DialContext(ctx, net.Dialer{}, d.Policy.Control(host, port), "tcp", net.JoinHostPort(a, strconv.Itoa(port)))
		if err == nil {
			return c, nil
		}
		errs = append(errs, err)
		if ctx.Err() != nil {
			break
		}
	}
	return nil, errors.Join(errs...)
}
