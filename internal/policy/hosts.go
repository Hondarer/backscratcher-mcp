package policy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/netip"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
)

// HostRules are destination rules, as given to --allow-host on the target and to the destination
// rules of the bridge (--proxy-allow-host, --proxy-deny-host, --forward-local-allow-host,
// --forward-remote-allow-host, proxy_rules_update). Each rule is a host glob or a CIDR with an
// optional port glob (HOST[:PORT], [IPv6]:PORT, CIDR[:PORT]), or, where Unix domain sockets are
// destinations, unix:PATH-GLOB. Host names are compared case-insensitively in one spelling (see
// normalizeHost). A CIDR rule matches an IP address given as the destination, and a name every
// address of which (resolved on this machine) lies in the range.
type HostRules struct {
	rules []hostRule
}

type hostRule struct {
	spec string
	host string // normalized host glob; "" for CIDR and unix rules
	cidr *net.IPNet
	port string
	unix string
}

// ParseHostRules parses the values of option: each value holds one rule or several separated by
// commas. unix permits unix: rules; without it they are refused, the destinations being TCP.
func ParseHostRules(option string, values []string, unix bool) (HostRules, error) {
	var rs HostRules
	for _, v := range values {
		for s := range strings.SplitSeq(v, ",") {
			// Spaces around a comma are dropped; a control character is an error, not trimmed.
			s = strings.Trim(s, " ")
			r, err := parseHostRule(s, unix)
			if err != nil {
				return HostRules{}, fmt.Errorf("invalid %s rule %q: %w", option, s, err)
			}
			rs.rules = append(rs.rules, r)
		}
	}
	return rs, nil
}

func parseHostRule(s string, unix bool) (hostRule, error) {
	r := hostRule{spec: s}
	if p, ok := strings.CutPrefix(s, "unix:"); ok {
		if !unix {
			return r, errors.New("unix: rules are not accepted here, the destinations are TCP host:port")
		}
		if _, err := path.Match(p, ""); err != nil || p == "" {
			return r, errors.New("invalid unix socket path glob")
		}
		r.unix = p
		return r, nil
	}
	if s == "" || strings.ContainsAny(s, "\r\n\t @") {
		return r, errors.New("give a host glob or CIDR with an optional :PORT")
	}
	host, port := s, ""
	if h, pt, err := net.SplitHostPort(s); err == nil {
		host, port = h, pt
	} else if strings.Count(s, ":") == 1 && !strings.Contains(s, "/") {
		h, pt, _ := strings.Cut(s, ":")
		host, port = h, pt
	}
	if host == "" || strings.HasSuffix(s, ":") {
		return r, errors.New("empty host or port")
	}
	if port != "" {
		if _, err := path.Match(port, "443"); err != nil {
			return r, errors.New("invalid port glob")
		}
	}
	r.port = port
	if _, n, err := net.ParseCIDR(host); err == nil {
		r.cidr = n
		return r, nil
	}
	if strings.Contains(host, "/") {
		return r, errors.New("invalid CIDR")
	}
	r.host = normalizeHost(host)
	if r.host == "" {
		return r, errors.New("empty host")
	}
	if _, err := path.Match(r.host, "example.com"); err != nil {
		return r, errors.New("invalid host glob")
	}
	return r, nil
}

// normalizeHost puts a destination host (or a rule's host glob) into one canonical spelling, so that
// a rule matches every spelling of the same destination: lower case, no brackets, no trailing root
// dot, and an IP address in its shortest form with an IPv4-mapped IPv6 address as plain IPv4.
func normalizeHost(h string) string {
	h = strings.ToLower(strings.Trim(h, "[]"))
	h = strings.TrimSuffix(h, ".")
	if a, err := netip.ParseAddr(h); err == nil {
		return a.Unmap().String()
	}
	return h
}

// LookupIP resolves the names that are compared with CIDR rules. Tests replace it.
var LookupIP = net.LookupIP

// Empty reports whether there are no rules.
func (rs HostRules) Empty() bool { return len(rs.rules) == 0 }

// Specs returns the rules as given, one per rule.
func (rs HostRules) Specs() []string {
	s := make([]string, len(rs.rules))
	for i, r := range rs.rules {
		s[i] = r.spec
	}
	return s
}

// String lists the rules for messages.
func (rs HostRules) String() string { return strings.Join(rs.Specs(), ", ") }

func (r hostRule) portMatches(ps string) bool {
	if r.port == "" {
		return true
	}
	ok, _ := path.Match(r.port, ps)
	return ok
}

// byName reports whether a host-name rule permits h:ps, h being normalized.
func (rs HostRules) byName(h, ps string) bool {
	for _, r := range rs.rules {
		if r.unix != "" || r.cidr != nil || !r.portMatches(ps) {
			continue
		}
		if ok, _ := path.Match(r.host, h); ok {
			return true
		}
	}
	return false
}

// parseIP parses s as an IP address in the form the rules compare: without an IPv6 zone
// (fe80::1%eth0 is judged as fe80::1) and with an IPv4-mapped address as IPv4. It returns nil when
// s is not an address.
func parseIP(s string) net.IP {
	a, err := netip.ParseAddr(s)
	if err != nil {
		return nil
	}
	return net.IP(a.WithZone("").Unmap().AsSlice())
}

// addresses returns the IP addresses of h: h itself when it is one, otherwise its resolution.
func addresses(h string) []net.IP {
	if ip := parseIP(h); ip != nil {
		return []net.IP{ip}
	}
	ips, _ := LookupIP(h)
	return ips
}

// Match reports whether a rule permits host:port: a host-name rule matching the name, or a CIDR rule
// containing every address of host. A name is resolved only when a CIDR rule could decide.
func (rs HostRules) Match(host string, port int) bool {
	h, ps := normalizeHost(host), strconv.Itoa(port)
	if rs.byName(h, ps) {
		return true
	}
	var ips []net.IP
	resolved := false
	for _, r := range rs.rules {
		if r.cidr == nil || !r.portMatches(ps) {
			continue
		}
		if !resolved {
			ips, resolved = addresses(h), true
		}
		if len(ips) > 0 && !slices.ContainsFunc(ips, func(ip net.IP) bool { return !r.cidr.Contains(ip) }) {
			return true
		}
	}
	return false
}

// Touches reports whether a rule matches host:port or any address of host, for deny rules: a CIDR
// rule that contains one of the addresses of a name matches it.
func (rs HostRules) Touches(host string, port int) bool {
	h, ps := normalizeHost(host), strconv.Itoa(port)
	if rs.byName(h, ps) {
		return true
	}
	var ips []net.IP
	resolved := false
	for _, r := range rs.rules {
		if r.cidr == nil || !r.portMatches(ps) {
			continue
		}
		if !resolved {
			ips, resolved = addresses(h), true
		}
		if slices.ContainsFunc(ips, r.cidr.Contains) {
			return true
		}
	}
	return false
}

// Check returns an error naming the rules unless Match permits host:port.
func (rs HostRules) Check(host string, port int) error {
	if rs.Match(host, port) {
		return nil
	}
	return fmt.Errorf("policy: connection to %s is not allowed (allowed: %s)", net.JoinHostPort(normalizeHost(host), strconv.Itoa(port)), rs)
}

// Control returns a net.Dialer Control function that enforces the rules on the address actually
// connected to, for a destination host:port that Match has accepted: a name can resolve differently
// when it is connected to than when it was checked. A destination permitted by a host-name rule is
// not restricted further. Otherwise each address the dialer tries must lie within a CIDR rule whose
// port matches. It returns nil when nothing is to be checked.
func (rs HostRules) Control(host string, port int) func(network, address string, c syscall.RawConn) error {
	if rs.Empty() || rs.byName(normalizeHost(host), strconv.Itoa(port)) {
		return nil
	}
	return func(network, address string, _ syscall.RawConn) error {
		a, pt, err := net.SplitHostPort(address)
		if err != nil {
			return &notAllowedError{fmt.Sprintf("policy: connection to %s is not allowed: %v", address, err)}
		}
		if ip := parseIP(a); ip != nil {
			for _, r := range rs.rules {
				if r.cidr != nil && r.portMatches(pt) && r.cidr.Contains(ip) {
					return nil
				}
			}
		}
		return &notAllowedError{fmt.Sprintf("policy: connection to %s (%s) is not allowed (allowed: %s)", address, host, rs)}
	}
}

// DenyControl returns a net.Dialer Control function that refuses an address within a CIDR rule
// whose port matches, for deny rules; nil when there is no CIDR rule. It fails closed: an address
// that cannot be parsed is refused, since it cannot be shown to lie outside the rules. Unix domain
// sockets are not addresses and are not checked.
func (rs HostRules) DenyControl() func(network, address string, c syscall.RawConn) error {
	if !slices.ContainsFunc(rs.rules, func(r hostRule) bool { return r.cidr != nil }) {
		return nil
	}
	return func(network, address string, _ syscall.RawConn) error {
		if strings.HasPrefix(network, "unix") {
			return nil
		}
		a, pt, err := net.SplitHostPort(address)
		if err != nil {
			return &notAllowedError{fmt.Sprintf("policy: connection to %s is denied: %v (denied: %s)", address, err, rs)}
		}
		ip := parseIP(a)
		if ip == nil {
			return &notAllowedError{fmt.Sprintf("policy: connection to %s is denied: not an IP address (denied: %s)", address, rs)}
		}
		for _, r := range rs.rules {
			if r.cidr != nil && r.portMatches(pt) && r.cidr.Contains(ip) {
				return &notAllowedError{fmt.Sprintf("policy: connection to %s is denied (denied: %s)", address, rs)}
			}
		}
		return nil
	}
}

// Controls joins Control functions, skipping nil ones; nil when none is left.
func Controls(fs ...func(network, address string, c syscall.RawConn) error) func(network, address string, c syscall.RawConn) error {
	fs = slices.DeleteFunc(fs, func(f func(string, string, syscall.RawConn) error) bool { return f == nil })
	if len(fs) == 0 {
		return nil
	}
	return func(network, address string, c syscall.RawConn) error {
		for _, f := range fs {
			if err := f(network, address, c); err != nil {
				return err
			}
		}
		return nil
	}
}

// MatchUnix reports whether a unix: rule matches the socket path. A path (not an abstract socket
// name starting with @) must match both as given (made absolute and cleaned) and with its symbolic
// links resolved, so a link inside an allowed directory cannot reach a socket outside it. A rule is
// also compared in its resolved form (/var/run/*.sock matches /run/x.sock where /var/run is a link).
func (rs HostRules) MatchUnix(sock string) bool {
	if sock == "" || strings.HasPrefix(sock, "@") {
		return rs.matchUnix(sock)
	}
	abs, err := filepath.Abs(sock)
	if err != nil {
		return false
	}
	return rs.matchUnix(filepath.ToSlash(abs)) && rs.matchUnix(filepath.ToSlash(resolveExisting(abs)))
}

// matchUnix compares one spelling of a socket path with the unix: rules.
func (rs HostRules) matchUnix(sock string) bool {
	for _, r := range rs.rules {
		if r.unix == "" {
			continue
		}
		if ok, _ := path.Match(r.unix, sock); ok {
			return true
		}
		if ok, _ := path.Match(resolvedGlob(r.unix), sock); ok {
			return true
		}
	}
	return false
}

// resolvedGlob resolves the symbolic links of the literal directory part of glob (the part before
// the first element with a wildcard).
func resolvedGlob(glob string) string {
	if !strings.HasPrefix(glob, "/") && filepath.VolumeName(glob) == "" {
		return glob
	}
	i := strings.IndexAny(glob, "*?[\\")
	if i < 0 {
		return filepath.ToSlash(resolveExisting(filepath.FromSlash(glob)))
	}
	dir := strings.LastIndex(glob[:i], "/")
	if dir < 0 {
		return glob
	}
	return strings.TrimSuffix(filepath.ToSlash(resolveExisting(filepath.FromSlash(glob[:dir+1]))), "/") + glob[dir:]
}

// notAllowedError is the error of a connection that a Control function refused because the rules
// do not permit the address actually connected to. NotAllowed lets channel.DialCode classify it
// without importing this package.
type notAllowedError struct{ msg string }

func (e *notAllowedError) Error() string    { return e.msg }
func (e *notAllowedError) NotAllowed() bool { return true }

// DialContext connects to addr like net.Dialer.DialContext with control applied to every address
// tried; control may be nil.
func DialContext(ctx context.Context, d net.Dialer, control func(network, address string, c syscall.RawConn) error, network, addr string) (net.Conn, error) {
	d.Control = control
	return d.DialContext(ctx, network, addr)
}
