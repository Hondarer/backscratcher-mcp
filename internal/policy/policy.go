// Package policy enforces startup restrictions on tool exposure, paths, commands, network
// destinations, environment variables, and output redaction.
//
// By default, nothing is restricted. Path and network checks apply to tool arguments only;
// child processes started via exec tools can access the host directly, so strict sandboxing
// requires disabling the exec group with --tools.
package policy

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"

	"github.com/hondarer/remote-hands-mcp/internal/proc"
)

// Options configures startup restrictions.
type Options struct {
	// Tools selects exposed tools (e.g., "all,-admin,-exec_sudo"; empty means "all").
	Tools string
	// ReadOnly hides tools that modify the host.
	ReadOnly bool
	// Confirm selects tools requiring user confirmation (MCP elicitation) per call.
	Confirm string
	// AllowPaths restricts file read/write access to these directories (empty means unrestricted).
	AllowPaths []string
	// AllowReadPaths allows read-only file access under these directories.
	AllowReadPaths []string
	// AllowCommands restricts execution to matching program name globs (empty means unrestricted).
	AllowCommands []string
	// DenyCommands rejects command lines matching any of these regular expressions.
	DenyCommands []string
	// AllowHosts restricts network tools to matching destinations (empty means unrestricted).
	AllowHosts []string
	// UnsetEnv excludes matching environment variable globs from child processes.
	UnsetEnv []string
	// Redact masks common secrets (keys, tokens, passwords) in tool output.
	Redact bool
	// RedactPatterns specifies additional regular expressions to mask in tool output.
	RedactPatterns []string
}

// Policy holds compiled restrictions; the zero value imposes none.
type Policy struct {
	ReadOnly bool

	tools   selector
	confirm selector

	writeRoots []string
	readRoots  []string

	allowCommands []string
	denyCommands  []*regexp.Regexp

	allowHosts []hostRule

	unsetEnv []string

	redact []redaction
}

// New validates opt and compiles a Policy. known maps tool names to their group names.
func New(opt Options, known map[string]string) (*Policy, error) {
	p := &Policy{ReadOnly: opt.ReadOnly}
	var err error
	if p.tools, err = parseSelector(cmp.Or(opt.Tools, "all"), known); err != nil {
		return nil, fmt.Errorf("tools: %w", err)
	}
	if opt.Confirm != "" {
		if p.confirm, err = parseSelector(opt.Confirm, known); err != nil {
			return nil, fmt.Errorf("confirm: %w", err)
		}
	}
	for _, r := range opt.AllowPaths {
		root, err := resolveRoot(r)
		if err != nil {
			return nil, fmt.Errorf("allow-path: %w", err)
		}
		p.writeRoots = append(p.writeRoots, root)
		p.readRoots = append(p.readRoots, root)
	}
	for _, r := range opt.AllowReadPaths {
		root, err := resolveRoot(r)
		if err != nil {
			return nil, fmt.Errorf("allow-read-path: %w", err)
		}
		p.readRoots = append(p.readRoots, root)
	}
	if len(p.readRoots) > 0 && len(p.writeRoots) == 0 {
		// With only read-only roots configured, disallow all writes.
		p.writeRoots = []string{}
	}
	for _, c := range opt.AllowCommands {
		if _, err := path.Match(c, ""); err != nil {
			return nil, fmt.Errorf("allow-command %q: %w", c, err)
		}
		p.allowCommands = append(p.allowCommands, normalizeProgram(c))
	}
	for _, c := range opt.DenyCommands {
		re, err := regexp.Compile(c)
		if err != nil {
			return nil, fmt.Errorf("deny-command: %w", err)
		}
		p.denyCommands = append(p.denyCommands, re)
	}
	for _, h := range opt.AllowHosts {
		r, err := parseHostRule(h)
		if err != nil {
			return nil, fmt.Errorf("allow-host %q: %w", h, err)
		}
		p.allowHosts = append(p.allowHosts, r)
	}
	for _, e := range opt.UnsetEnv {
		if _, err := path.Match(e, ""); err != nil {
			return nil, fmt.Errorf("unset-env %q: %w", e, err)
		}
		p.unsetEnv = append(p.unsetEnv, e)
	}
	if opt.Redact {
		p.redact = builtinRedactions()
	}
	for _, r := range opt.RedactPatterns {
		re, err := regexp.Compile(r)
		if err != nil {
			return nil, fmt.Errorf("redact-pattern: %w", err)
		}
		p.redact = append(p.redact, redaction{re: re, repl: "[REDACTED]"})
	}
	return p, nil
}

// Unrestricted returns a Policy with no restriction.
func Unrestricted() *Policy {
	p, _ := New(Options{}, nil)
	return p
}

// Tool describes a tool for tool selection and confirmation rules.
type Tool struct {
	Name     string
	Group    string
	ReadOnly bool // the tool does not change the host; the "destructive" selector skips it
}

// Enabled reports whether the tool is exposed.
func (p *Policy) Enabled(t Tool) bool { return p.tools.match(t.Name, t.Group, !t.ReadOnly) }

// NeedsConfirm reports whether the tool needs user confirmation before it runs.
func (p *Policy) NeedsConfirm(t Tool) bool { return p.confirm.match(t.Name, t.Group, !t.ReadOnly) }

// Summary returns active restrictions as (label, value) pairs.
func (p *Policy) Summary() [][2]string {
	var out [][2]string
	if p.tools.spec != "all" {
		out = append(out, [2]string{"Tool selection", p.tools.spec})
	}
	if p.ReadOnly {
		out = append(out, [2]string{"Read-only", "tools that change the host are not available"})
	}
	if p.confirm.spec != "" {
		out = append(out, [2]string{"Confirmation required", p.confirm.spec})
	}
	if p.writeRoots != nil {
		out = append(out, [2]string{"Writable paths", listOrNone(p.writeRoots)})
		out = append(out, [2]string{"Readable paths", listOrNone(p.readRoots)})
	}
	if len(p.allowCommands) > 0 {
		out = append(out, [2]string{"Allowed programs", strings.Join(p.allowCommands, ", ")})
	}
	if len(p.denyCommands) > 0 {
		var s []string
		for _, re := range p.denyCommands {
			s = append(s, re.String())
		}
		out = append(out, [2]string{"Denied commands", strings.Join(s, ", ")})
	}
	if len(p.allowHosts) > 0 {
		var s []string
		for _, h := range p.allowHosts {
			s = append(s, h.spec)
		}
		out = append(out, [2]string{"Allowed network destinations", strings.Join(s, ", ")})
	}
	if len(p.unsetEnv) > 0 {
		out = append(out, [2]string{"Environment not passed to commands", strings.Join(p.unsetEnv, ", ")})
	}
	if len(p.redact) > 0 {
		out = append(out, [2]string{"Secrets in output", "redacted"})
	}
	return out
}

func listOrNone(s []string) string {
	if len(s) == 0 {
		return "(none)"
	}
	return strings.Join(s, ", ")
}

// ---- Tool selection ----

// selector evaluates comma-separated tool/group expressions (e.g., "all,-admin,net,-exec_sudo") left to right.
type selector struct {
	spec  string
	items []selItem
}

type selItem struct {
	remove bool
	name   string
}

const (
	selAll         = "all"
	selDestructive = "destructive" // tools that may modify the target
	selReadOnly    = "readonly"    // tools that do not modify the target
)

func parseSelector(spec string, known map[string]string) (selector, error) {
	s := selector{spec: spec}
	groups := map[string]bool{}
	for _, g := range known {
		groups[g] = true
	}
	for f := range strings.SplitSeq(spec, ",") {
		f = strings.TrimSpace(f)
		if f == "" {
			continue
		}
		it := selItem{}
		if strings.HasPrefix(f, "-") || strings.HasPrefix(f, "+") {
			it.remove = f[0] == '-'
			f = f[1:]
		}
		it.name = f
		_, isTool := known[f]
		if known != nil && !isTool && !groups[f] && f != selAll && f != selDestructive && f != selReadOnly {
			return selector{}, fmt.Errorf("unknown tool or group %q", f)
		}
		s.items = append(s.items, it)
	}
	return s, nil
}

func (s selector) match(tool, group string, destructive bool) bool {
	on := false
	for _, it := range s.items {
		hit := it.name == selAll || it.name == tool || it.name == group ||
			(it.name == selDestructive && destructive) || (it.name == selReadOnly && !destructive)
		if hit {
			on = !it.remove
		}
	}
	return on
}

// ---- Paths ----

// CheckRead verifies that reading pth is permitted.
func (p *Policy) CheckRead(pth string) error { return checkPath(pth, p.readRoots, "read") }

// CheckWrite verifies that writing pth is permitted.
func (p *Policy) CheckWrite(pth string) error { return checkPath(pth, p.writeRoots, "write") }

// checkPath verifies that pth lies under one of roots; nil roots permit any path.
func checkPath(pth string, roots []string, kind string) error {
	if roots == nil {
		return nil
	}
	abs, err := filepath.Abs(cmp.Or(pth, "."))
	if err != nil {
		return err
	}
	real := resolveExisting(abs)
	for _, r := range roots {
		if Within(real, r) {
			return nil
		}
	}
	return fmt.Errorf("policy: %s access to %s is not allowed (allowed: %s)", kind, abs, listOrNone(roots))
}

// resolveRoot converts r to a symlink-resolved absolute path.
func resolveRoot(r string) (string, error) {
	if r == "" {
		return "", errors.New("empty path")
	}
	abs, err := filepath.Abs(r)
	if err != nil {
		return "", err
	}
	return resolveExisting(abs), nil
}

// maxLinkDepth bounds how many symbolic links resolveExisting follows (the Linux limit is 40).
const maxLinkDepth = 40

// resolveExisting resolves symlinks in the deepest existing prefix of abs and appends the remaining suffix,
// so not-yet-created paths are checked against their resolved parent directory.
//
// A symbolic link whose target does not exist cannot be resolved by EvalSymlinks, yet opening it with
// O_CREATE creates the target. Such a link is therefore followed by hand, so that the path is judged
// by where a write would land, not by the link's own name.
func resolveExisting(abs string) string {
	rest := ""
	cur := filepath.Clean(abs)
	links := 0
	seen := map[string]bool{}
	for {
		if r, err := filepath.EvalSymlinks(cur); err == nil {
			if rest == "" {
				return r
			}
			return filepath.Join(r, rest)
		}
		if fi, err := os.Lstat(cur); err == nil && fi.Mode()&os.ModeSymlink != 0 && links < maxLinkDepth {
			if seen[cur] {
				// A link loop never lets a write land anywhere; stop before resolving it again,
				// which is slow on Windows.
				return filepath.Clean(abs)
			}
			seen[cur] = true
			if target, err := os.Readlink(cur); err == nil {
				links++
				if !filepath.IsAbs(target) {
					// A relative target is relative to the link's directory as it really is.
					target = filepath.Join(resolveExisting(filepath.Dir(cur)), target)
				}
				cur = filepath.Clean(target)
				continue
			}
		}
		parent := filepath.Dir(cur)
		if parent == cur {
			return filepath.Clean(abs)
		}
		rest = filepath.Join(filepath.Base(cur), rest)
		cur = parent
	}
}

// Within reports whether p is root or below it; paths compare case-insensitively on Windows.
func Within(p, root string) bool {
	if runtime.GOOS == "windows" {
		p, root = strings.ToLower(p), strings.ToLower(root)
	}
	rel, err := filepath.Rel(root, p)
	return err == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}

// ---- Commands ----

// CheckCommand verifies that all executed programs/shells and the full command line text are permitted.
func (p *Policy) CheckCommand(programs []string, text string) error {
	if len(p.allowCommands) > 0 {
		for _, prog := range programs {
			name := normalizeProgram(baseName(prog))
			if hasDir(prog) && !isPathProgram(prog) {
				return fmt.Errorf("policy: program %q is not the %q found in PATH; give the program name alone, or the path of the program PATH finds", prog, baseName(prog))
			}
			if !slices.ContainsFunc(p.allowCommands, func(g string) bool {
				ok, _ := path.Match(g, name)
				return ok
			}) {
				return fmt.Errorf("policy: program %q is not allowed (allowed: %s). Shell command lines need the shell itself (%s) to be allowed; use argv to run an allowed program directly",
					name, strings.Join(p.allowCommands, ", "), strings.Join(proc.AllShells(), ", "))
			}
		}
	}
	for _, re := range p.denyCommands {
		if re.MatchString(text) {
			return fmt.Errorf("policy: command matches denied pattern %q", re.String())
		}
	}
	return nil
}

// hasDir reports whether a program name contains a directory part.
func hasDir(prog string) bool { return strings.ContainsAny(prog, `/\`) }

// isPathProgram reports whether prog, a program given with a directory part, is the very file that PATH
// resolves its name to. A name is allowed by its base name, so without this a file of an allowed name
// placed anywhere (such as /tmp/git) would be allowed too.
func isPathProgram(prog string) bool {
	given, err := exec.LookPath(prog)
	if err != nil {
		return false
	}
	found, err := exec.LookPath(baseName(prog))
	if err != nil {
		return false
	}
	a, err := os.Stat(given)
	if err != nil {
		return false
	}
	b, err := os.Stat(found)
	return err == nil && os.SameFile(a, b)
}

// baseName returns the final path element across both '/' and '\' separators.
func baseName(p string) string {
	if i := strings.LastIndexAny(p, `/\`); i >= 0 {
		return p[i+1:]
	}
	return p
}

// normalizeProgram lowercases program names and strips executable extensions on Windows.
func normalizeProgram(name string) string {
	if runtime.GOOS != "windows" {
		return name
	}
	name = strings.ToLower(name)
	for _, ext := range []string{".exe", ".cmd", ".bat", ".com"} {
		if strings.HasSuffix(name, ext) {
			return strings.TrimSuffix(name, ext)
		}
	}
	return name
}

// ---- Environment variables ----

// FilterEnv removes environment variables (KEY=VALUE) matching UnsetEnv.
func (p *Policy) FilterEnv(env []string) []string {
	if len(p.unsetEnv) == 0 {
		return env
	}
	out := env[:0:0]
	for _, kv := range env {
		k, _, _ := strings.Cut(kv, "=")
		if !p.envUnset(k) {
			out = append(out, kv)
		}
	}
	return out
}

// FiltersEnv reports whether FilterEnv removes anything.
func (p *Policy) FiltersEnv() bool { return len(p.unsetEnv) > 0 }

func (p *Policy) envUnset(name string) bool {
	for _, g := range p.unsetEnv {
		n := name
		if runtime.GOOS == "windows" {
			n, g = strings.ToUpper(n), strings.ToUpper(g)
		}
		if ok, _ := path.Match(g, n); ok {
			return true
		}
	}
	return false
}

// ---- Network ----

// hostRule matches an allowed network destination: a host glob or CIDR with optional port glob,
// or a "unix:" socket path glob.
type hostRule struct {
	spec string
	host string
	cidr *net.IPNet
	port string
	unix string
}

func parseHostRule(s string) (hostRule, error) {
	r := hostRule{spec: s}
	if p, ok := strings.CutPrefix(s, "unix:"); ok {
		r.unix = p
		return r, nil
	}
	host, port := s, ""
	if h, pt, err := net.SplitHostPort(s); err == nil {
		host, port = h, pt
	} else if strings.Count(s, ":") == 1 && !strings.Contains(s, "/") {
		return r, err
	}
	if _, n, err := net.ParseCIDR(host); err == nil {
		r.cidr = n
	} else {
		r.host = strings.ToLower(host)
		if _, err := path.Match(r.host, ""); err != nil {
			return r, err
		}
	}
	r.port = port
	return r, nil
}

// CheckHost verifies that connecting to host:port is permitted.
// Against a CIDR rule, every IP address that a hostname resolves to must fall within the subnet.
// A connection that only a CIDR rule permits must be made with DialContext (or a Dialer whose Control
// is Control), which checks the address actually connected to: a name can resolve differently when
// it is connected to than when it was checked here.
func (p *Policy) CheckHost(host string, port int) error {
	if len(p.allowHosts) == 0 {
		return nil
	}
	h := strings.ToLower(strings.Trim(host, "[]"))
	ps := strconv.Itoa(port)
	if p.allowedByName(h, ps) {
		return nil
	}
	var ips []net.IP
	resolved := false
	for _, r := range p.allowHosts {
		if r.unix != "" || r.cidr == nil || !portMatches(r, ps) {
			continue
		}
		if !resolved {
			resolved = true
			if ip := net.ParseIP(h); ip != nil {
				ips = []net.IP{ip}
			} else {
				ips, _ = LookupIP(h)
			}
		}
		if len(ips) > 0 && !slices.ContainsFunc(ips, func(ip net.IP) bool { return !r.cidr.Contains(ip) }) {
			return nil
		}
	}
	return fmt.Errorf("policy: connection to %s is not allowed (allowed: %s)", net.JoinHostPort(h, ps), p.hostList())
}

// LookupIP resolves the names that CheckHost compares with CIDR rules. Tests replace it.
var LookupIP = net.LookupIP

func portMatches(r hostRule, ps string) bool {
	if r.port == "" {
		return true
	}
	ok, _ := path.Match(r.port, ps)
	return ok
}

// allowedByName reports whether a host-name rule (not a CIDR or unix rule) permits h:ps, h being lower case.
func (p *Policy) allowedByName(h, ps string) bool {
	for _, r := range p.allowHosts {
		if r.unix != "" || r.cidr != nil || !portMatches(r, ps) {
			continue
		}
		if ok, _ := path.Match(r.host, h); ok {
			return true
		}
	}
	return false
}

// Control returns a net.Dialer Control function that enforces --allow-host on the address actually
// connected to, for a destination host:port that CheckHost has accepted. A destination permitted by a
// host-name rule is not restricted further. Otherwise only CIDR rules permit it, and each address the
// dialer tries must lie within a CIDR rule whose port matches. It returns nil when nothing is restricted.
func (p *Policy) Control(host string, port int) func(network, address string, c syscall.RawConn) error {
	if p == nil || len(p.allowHosts) == 0 {
		return nil
	}
	h := strings.ToLower(strings.Trim(host, "[]"))
	ps := strconv.Itoa(port)
	if p.allowedByName(h, ps) {
		return nil
	}
	return func(network, address string, _ syscall.RawConn) error {
		a, pt, err := net.SplitHostPort(address)
		if err != nil {
			return &notAllowedError{fmt.Sprintf("policy: connection to %s is not allowed: %v", address, err)}
		}
		if ip := net.ParseIP(a); ip != nil {
			for _, r := range p.allowHosts {
				if r.cidr != nil && portMatches(r, pt) && r.cidr.Contains(ip) {
					return nil
				}
			}
		}
		return &notAllowedError{fmt.Sprintf("policy: connection to %s (%s) is not allowed (allowed: %s)", address, host, p.hostList())}
	}
}

// ErrNotAllowed matches (with errors.Is) the error of a connection that Control refused because
// --allow-host does not permit the address actually connected to.
var ErrNotAllowed = errors.New("destination not allowed")

// notAllowedError is the error Control returns; it keeps the detailed message and matches ErrNotAllowed.
type notAllowedError struct{ msg string }

func (e *notAllowedError) Error() string        { return e.msg }
func (e *notAllowedError) Is(target error) bool { return target == ErrNotAllowed }

// DialContext connects to addr like net.Dialer.DialContext and, after CheckHost has accepted the
// destination, applies Control to the address actually connected to.
func (p *Policy) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	d := net.Dialer{}
	if host, ps, err := net.SplitHostPort(addr); err == nil {
		if port, err := strconv.Atoi(ps); err == nil {
			d.Control = p.Control(host, port)
		}
	}
	return d.DialContext(ctx, network, addr)
}

// CheckUnixSocket checks whether connecting to a Unix domain socket is allowed.
func (p *Policy) CheckUnixSocket(sock string) error {
	if len(p.allowHosts) == 0 {
		return nil
	}
	for _, r := range p.allowHosts {
		if r.unix != "" {
			if ok, _ := path.Match(r.unix, sock); ok {
				return nil
			}
		}
	}
	return fmt.Errorf("policy: connection to unix socket %s is not allowed (allowed: %s)", sock, p.hostList())
}

func (p *Policy) hostList() string {
	var s []string
	for _, r := range p.allowHosts {
		s = append(s, r.spec)
	}
	return strings.Join(s, ", ")
}

// ---- Redaction ----

type redaction struct {
	re   *regexp.Regexp
	repl string
}

// builtinRedactions returns regular expressions for common secret formats, preserving key names
// and delimiters while masking secret values.
func builtinRedactions() []redaction {
	r := func(expr, repl string) redaction { return redaction{re: regexp.MustCompile(expr), repl: repl} }
	return []redaction{
		r(`-----BEGIN ([A-Z0-9 ]*)PRIVATE KEY-----[\s\S]*?-----END [A-Z0-9 ]*PRIVATE KEY-----`, "-----BEGIN ${1}PRIVATE KEY-----[REDACTED]-----END ${1}PRIVATE KEY-----"),
		r(`(?i)(authorization:\s*(?:bearer|basic|token)\s+)[^\s"']+`, "${1}[REDACTED]"),
		r(`\b(?:AKIA|ASIA)[0-9A-Z]{16}\b`, "[REDACTED]"),
		r(`\bgh[pousr]_[A-Za-z0-9]{36,}\b`, "[REDACTED]"),
		r(`\bgithub_pat_[A-Za-z0-9_]{40,}\b`, "[REDACTED]"),
		r(`\bxox[abposr]-[A-Za-z0-9-]{10,}\b`, "[REDACTED]"),
		r(`\bsk-[A-Za-z0-9_-]{20,}\b`, "[REDACTED]"),
		r(`\beyJ[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\.[A-Za-z0-9_-]{8,}\b`, "[REDACTED]"),
		r(`(?i)\b([A-Za-z0-9_.-]*(?:password|passwd|pwd|secret|token|api[_-]?key|access[_-]?key|private[_-]?key)["']?\s*[:=]\s*["']?)[^\s"',;&]+`, "${1}[REDACTED]"),
		r(`(?i)\b([a-z][a-z0-9+.-]*://[^\s:/@]+:)[^\s@/]+@`, "${1}[REDACTED]@"),
	}
}

// AddSecret masks session credentials independently of optional redaction.
func (p *Policy) AddSecret(secret string) {
	if secret != "" {
		p.redact = append(p.redact, redaction{re: regexp.MustCompile(regexp.QuoteMeta(secret)), repl: "[REDACTED]"})
	}
}

// Redacting reports whether any redaction is configured.
func (p *Policy) Redacting() bool { return len(p.redact) > 0 }

// RedactString masks the secrets in s.
func (p *Policy) RedactString(s string) string {
	for _, r := range p.redact {
		s = r.re.ReplaceAllString(s, r.repl)
	}
	return s
}
