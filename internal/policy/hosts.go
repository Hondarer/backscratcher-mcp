package policy

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"net"
	"net/netip"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unicode"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// privateCIDRs are the loopback, link-local (including the instance metadata
// service), private, and unspecified ranges added by --deny-private,
// --proxy-deny-private, and --forward-local-deny-private. Nothing applies them
// unless one of those flags is set. An IPv4-mapped IPv6 address is unmapped and
// an IPv6 zone is stripped before a range is compared (see parseIP and UnmapIP).
var privateCIDRs = []string{
	"127.0.0.0/8",
	"::1/128",
	"169.254.0.0/16",
	"fe80::/10",
	"10.0.0.0/8",
	"172.16.0.0/12",
	"192.168.0.0/16",
	"fc00::/7",
	"0.0.0.0/8",
	"::/128",
}

// privateRules is privateCIDRs parsed once. The literals are valid CIDRs.
var privateRules = func() HostRules {
	rs, err := ParseHostRules("--deny-private", privateCIDRs, false)
	if err != nil {
		panic("policy: private host rules: " + err.Error())
	}
	return rs
}()

// PrivateHostRules returns the ranges in privateCIDRs, with no port, so they
// match every port. Callers merge them into a deny list; the zero policy does not.
func PrivateHostRules() HostRules { return privateRules }

// HostRules are destination rules, as given to --allow-host on the target and to the destination
// rules of the bridge (the allow-host and deny-host options of --proxy, --forward-local,
// --forward-remote and --remote-dns, and proxy_rules_update). Each rule is a host glob or a CIDR with
// an optional port glob (HOST[:PORT], [IPv6]:PORT, CIDR[:PORT]), or, where Unix domain sockets are
// destinations, unix:PATH-GLOB. Host names are compared case-insensitively in one spelling (see
// normalizeHost). A CIDR rule matches an IP address given as the destination, and a name by its
// addresses (resolved on this machine): an allow rule (Match) when all of them lie in the range, a
// deny rule (Touches) when at least one does.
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
			// Spaces around a comma are dropped; a control character anywhere is an error, not trimmed.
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
	if strings.ContainsFunc(s, unicode.IsControl) {
		return r, errors.New("a control character is not allowed")
	}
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
	if s == "" || strings.ContainsAny(s, " @") {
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

// CIDRSpecs returns the CIDR rules as given, omitting host-name and unix rules.
// Nil when there is no CIDR rule. Port globs that were part of the rule are kept.
func (rs HostRules) CIDRSpecs() []string {
	var s []string
	for _, r := range rs.rules {
		if r.cidr != nil {
			s = append(s, r.spec)
		}
	}
	return s
}

// Merge returns rs followed by the rules of more, skipping a rule whose spec is
// already present. Neither receiver is modified.
func (rs HostRules) Merge(more HostRules) HostRules {
	if more.Empty() {
		return rs
	}
	if rs.Empty() {
		return more
	}
	seen := make(map[string]bool, len(rs.rules)+len(more.rules))
	rules := make([]hostRule, 0, len(rs.rules)+len(more.rules))
	for _, r := range append(append([]hostRule{}, rs.rules...), more.rules...) {
		if seen[r.spec] {
			continue
		}
		seen[r.spec] = true
		rules = append(rules, r)
	}
	return HostRules{rules: rules}
}

// Without returns rs without rules whose spec is also in drop.
func (rs HostRules) Without(drop HostRules) HostRules {
	if drop.Empty() || rs.Empty() {
		return rs
	}
	skip := make(map[string]bool, len(drop.rules))
	for _, r := range drop.rules {
		skip[r.spec] = true
	}
	var keep []hostRule
	for _, r := range rs.rules {
		if !skip[r.spec] {
			keep = append(keep, r)
		}
	}
	return HostRules{rules: keep}
}

// NameMatches reports whether a host-name rule matches host:port. CIDR rules are ignored,
// so a name can be judged before it is resolved.
func (rs HostRules) NameMatches(host string, port int) bool {
	return rs.byName(normalizeHost(host), strconv.Itoa(port))
}

// HasCIDR reports whether any rule is a CIDR.
func (rs HostRules) HasCIDR() bool {
	return slices.ContainsFunc(rs.rules, func(r hostRule) bool { return r.cidr != nil })
}

// ContainsIP reports whether a CIDR rule whose port matches contains ip.
// ip is unmapped first, so an IPv4-mapped address is compared as IPv4.
func (rs HostRules) ContainsIP(ip net.IP, port int) bool {
	ip = UnmapIP(ip)
	if ip == nil {
		return false
	}
	ps := strconv.Itoa(port)
	for _, r := range rs.rules {
		if r.cidr != nil && r.portMatches(ps) && r.cidr.Contains(ip) {
			return true
		}
	}
	return false
}

// maxCIDRRules bounds a CIDR list taken from the peer.
const maxCIDRRules = 256

// ParseCIDRRules parses specs as CIDR rules (optional :port). A host glob, a unix rule,
// or a list longer than maxCIDRRules is an error, so a peer cannot sneak a name rule
// into a list that is enforced only on addresses.
func ParseCIDRRules(specs []string) (HostRules, error) {
	if len(specs) > maxCIDRRules {
		return HostRules{}, errors.New("too many CIDR rules")
	}
	for _, s := range specs {
		if len(s) > 256 {
			return HostRules{}, fmt.Errorf("deny-cidrs: %q is too long", s)
		}
	}
	rs, err := ParseHostRules("deny-cidrs", specs, false)
	if err != nil {
		return HostRules{}, err
	}
	for _, r := range rs.rules {
		if r.cidr == nil {
			return HostRules{}, fmt.Errorf("deny-cidrs: %q is not a CIDR", r.spec)
		}
	}
	return rs, nil
}

// UnmapIP returns ip with an IPv4-mapped IPv6 address written as IPv4.
// It returns nil when ip is not a valid address. Zones are not part of net.IP;
// parseIP strips a zone from an address string.
func UnmapIP(ip net.IP) net.IP {
	if len(ip) == 0 {
		return nil
	}
	a, ok := netip.AddrFromSlice(ip)
	if !ok {
		return nil
	}
	return net.IP(a.Unmap().AsSlice())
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

// Resolution is the addresses of one destination name within one decision. The first use resolves
// the name (a literal IP address needs no lookup) and later uses see the same answer, so the deny
// and the allow checks of one request judge the same addresses even when the resolver would answer
// differently a second time. Create one for each decision and do not keep it across connections:
// nothing is cached beyond it.
type Resolution struct {
	host string // normalized
	once sync.Once
	ips  []net.IP
	err  error
}

// NewResolution returns the resolution of host for one decision. It looks nothing up until a rule
// needs the addresses.
func NewResolution(host string) *Resolution { return &Resolution{host: normalizeHost(host)} }

// lookup returns the addresses of the host, with the error of the lookup. The host itself is the
// only address when it is an IP address.
func (r *Resolution) lookup() ([]net.IP, error) {
	r.once.Do(func() {
		if ip := parseIP(r.host); ip != nil {
			r.ips = []net.IP{ip}
			return
		}
		r.ips, r.err = LookupIP(r.host)
	})
	return r.ips, r.err
}

// addresses returns the addresses of the host; a failed lookup gives none.
func (r *Resolution) addresses() []net.IP {
	ips, _ := r.lookup()
	return ips
}

// cidrRules enumerates the CIDR rules whose port matches ps, each with the addresses of res. The name
// is resolved when the first such rule is reached, so a name that a host-name rule decided, or that
// no CIDR rule could decide, is not looked up.
func (rs HostRules) cidrRules(res *Resolution, ps string) iter.Seq2[*net.IPNet, []net.IP] {
	return func(yield func(*net.IPNet, []net.IP) bool) {
		for _, r := range rs.rules {
			if r.cidr == nil || !r.portMatches(ps) {
				continue
			}
			if !yield(r.cidr, res.addresses()) {
				return
			}
		}
	}
}

// coversAll reports whether n contains every address, and there is at least one.
func coversAll(n *net.IPNet, ips []net.IP) bool {
	return len(ips) > 0 && !slices.ContainsFunc(ips, func(ip net.IP) bool { return !n.Contains(ip) })
}

// touchesAny reports whether n contains at least one of the addresses.
func touchesAny(n *net.IPNet, ips []net.IP) bool {
	return slices.ContainsFunc(ips, n.Contains)
}

// Match reports whether a rule permits host:port: a host-name rule matching the name, or a CIDR rule
// containing every address of host. A name is resolved only when a CIDR rule could decide. Several
// rules that together cover the addresses do not permit them; one rule must cover all of them.
func (rs HostRules) Match(host string, port int) bool {
	return rs.MatchWith(NewResolution(host), port)
}

// MatchWith is Match for the host of res, which carries the addresses already resolved for this
// decision.
func (rs HostRules) MatchWith(res *Resolution, port int) bool {
	ps := strconv.Itoa(port)
	if rs.byName(res.host, ps) {
		return true
	}
	for n, ips := range rs.cidrRules(res, ps) {
		if coversAll(n, ips) {
			return true
		}
	}
	return false
}

// Touches reports whether a rule matches host:port or any address of host, for deny rules: a CIDR
// rule that contains one of the addresses of a name matches it.
func (rs HostRules) Touches(host string, port int) bool {
	return rs.TouchesWith(NewResolution(host), port)
}

// TouchesWith is Touches for the host of res, which carries the addresses already resolved for this
// decision.
func (rs HostRules) TouchesWith(res *Resolution, port int) bool {
	ps := strconv.Itoa(port)
	if rs.byName(res.host, ps) {
		return true
	}
	for n, ips := range rs.cidrRules(res, ps) {
		if touchesAny(n, ips) {
			return true
		}
	}
	return false
}

// ResolveDeny reports whether rs contains a CIDR deny range and whether host can be resolved
// on this machine so those ranges can be compared with its addresses.
// hasRanges is false when rs has no CIDR rule. unresolvable is then false and no lookup is
// performed. A literal IP is never unresolvable. A name is unresolvable when lookup fails or
// returns no addresses.
//
// When the connection is made through an upstream proxy, that proxy resolves the name itself.
// An address resolved here can still differ from the address the proxy connects to: the two
// resolvers can answer differently (split DNS), or a resolver can change its answer between
// lookups (rebinding). That difference cannot be closed from this process.
func (rs HostRules) ResolveDeny(host string) (hasRanges, unresolvable bool) {
	return rs.ResolveDenyWith(NewResolution(host))
}

// ResolveDenyWith is ResolveDeny for the host of res, which carries the addresses already resolved
// for this decision. Unlike the checks of Match and Touches, a failed lookup is told apart from
// a name with no matching range.
func (rs HostRules) ResolveDenyWith(res *Resolution) (hasRanges, unresolvable bool) {
	if !rs.HasCIDR() {
		return false, false
	}
	ips, err := res.lookup()
	return true, err != nil || len(ips) == 0
}

// UnresolvedAuditReason is recorded when a proxied destination name cannot be resolved locally,
// a deny range is configured, and the deny-unresolved flag is off. The request is sent on, and
// the denied ranges are not checked against an address.
const UnresolvedAuditReason = "unresolved: denied ranges not checked"

// UnresolvedDenyError refuses that request. flag is the option that refused it, dashes included
// (--proxy-deny-unresolved on the bridge, --deny-unresolved on the target).
func UnresolvedDenyError(host, flag string) error {
	return &unresolvedError{fmt.Sprintf("cannot resolve %s locally to check it against the denied ranges (%s); the upstream proxy would resolve it", host, flag)}
}

// unresolvedError is a destination the rules refuse because its name cannot be resolved where
// the deny ranges are checked. NotAllowed lets channel.DialCode classify it.
type unresolvedError struct{ msg string }

func (e *unresolvedError) Error() string    { return e.msg }
func (e *unresolvedError) NotAllowed() bool { return true }

// Check returns an error naming the rules unless Match permits host:port.
func (rs HostRules) Check(host string, port int) error {
	return rs.CheckWith(NewResolution(host), port)
}

// CheckWith is Check for the host of res, which carries the addresses already resolved for this
// decision.
func (rs HostRules) CheckWith(res *Resolution, port int) error {
	if rs.MatchWith(res, port) {
		return nil
	}
	return failure.Errorf(failure.Denied, "policy: connection to %s is not allowed (allowed: %s)", net.JoinHostPort(res.host, strconv.Itoa(port)), rs)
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
