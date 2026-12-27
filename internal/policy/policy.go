// Package policy enforces startup restrictions on tool exposure, paths, commands, network
// destinations, environment variables, and output redaction.
//
// The zero Options (see Unrestricted) restrict nothing. The target is stricter by default: it sets
// ReadOnly unless --allow-write is given. Path and network checks apply to tool arguments only;
// child processes started via exec tools can access the host directly, so strict sandboxing
// requires disabling the exec group with --tools.
package policy

import (
	"cmp"
	"context"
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

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// Options configures startup restrictions.
type Options struct {
	// Tools selects exposed tools (e.g., "all,-admin,-exec_sudo"; empty means "all").
	Tools string
	// ReadOnly hides tools that modify the host, limits net_request_http and net_exchange to
	// read-only use, and refuses write transfers. The target sets it unless --allow-write is given.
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
	// DenyPrivate refuses connections to loopback, link-local, private, and unspecified
	// addresses (--deny-private), including an address a permitted host name resolves to.
	// The default is off, so loopback and private networks stay reachable.
	DenyPrivate bool
	// DenyUnresolved refuses net_request_http through a proxy when the destination name
	// cannot be resolved locally, if DenyPrivate is set (--deny-unresolved). Without
	// DenyPrivate there is no deny range and the flag does nothing. The default is off:
	// the request is sent and the audit log records that the ranges were not checked.
	DenyUnresolved bool
	// UnsetEnv excludes matching environment variable globs from child processes.
	UnsetEnv []string
	// Redact masks common secrets (keys, tokens, passwords) in tool output.
	Redact bool
	// RedactPatterns specifies additional regular expressions to mask in tool output.
	RedactPatterns []string
}

// Policy holds compiled restrictions. Create it with New, or with Unrestricted for no restriction:
// the zero value selects no tools, so Enabled reports false for every tool.
type Policy struct {
	ReadOnly bool

	tools   selector
	confirm selector

	writeRoots []string
	readRoots  []string

	allowCommands []string
	denyCommands  []*regexp.Regexp

	allowHosts HostRules
	// denyHosts is set only when DenyPrivate is on. Empty leaves addresses unrestricted.
	denyHosts      HostRules
	denyPrivate    bool
	denyUnresolved bool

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
	if p.allowHosts, err = ParseHostRules("--allow-host", opt.AllowHosts, true); err != nil {
		return nil, err
	}
	// Kept even when DenyPrivate is off. With an empty deny list ResolveDeny reports no
	// ranges, so the flag does nothing until a deny range exists.
	p.denyUnresolved = opt.DenyUnresolved
	if opt.DenyPrivate {
		// Merged as deny CIDRs so CheckHost and DialContext reject a resolved private
		// address even when a host-name allow rule matched the name.
		p.denyHosts = PrivateHostRules()
		p.denyPrivate = true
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

// Constraints returns only the categories, never the configured values.
// sockets is separate from hosts: only --allow-host applies to Unix sockets (see CheckUnixSocket).
func (p *Policy) Constraints() (paths, commands, hosts, sockets bool) {
	return p.writeRoots != nil || p.readRoots != nil, len(p.allowCommands) > 0 || len(p.denyCommands) > 0, !p.allowHosts.Empty() || p.denyPrivate || p.denyUnresolved, !p.allowHosts.Empty()
}

// Summary returns active restrictions as (label, value) pairs.
func (p *Policy) Summary() [][2]string {
	var out [][2]string
	if p.tools.spec != "all" {
		out = append(out, [2]string{"Tool selection", p.tools.spec})
	}
	if p.ReadOnly {
		out = append(out, [2]string{"Read-only (default)", "the target was started without --allow-write; tools that change the host are not available"})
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
	if !p.allowHosts.Empty() {
		out = append(out, [2]string{"Allowed network destinations", p.allowHosts.String()})
	}
	if p.denyPrivate {
		out = append(out, [2]string{"Denied private destinations", p.denyHosts.String()})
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

// CheckWriteEntry verifies that changing the directory entry pth itself (removing, replacing,
// renaming or creating it) is permitted. The parent directory is resolved, the final element is not:
// a link is judged by the directory that holds it and by its name, never by its target. Use it for
// every operation that changes an entry itself, such as remove, rename, replace by rename, or
// creating a link. A write through a link (to the content of the file it points to) changes the
// target, not the entry, and is checked with CheckWrite.
//
// When the final element is not a link, the result is the same as CheckWrite. A link that points to
// an allowed root is an entry of its own directory like any other link: changing it is permitted only
// when that directory is allowed (paths below the link are still judged by its target).
func (p *Policy) CheckWriteEntry(pth string) error {
	clean, err := CleanEntry(pth)
	if err != nil {
		return err
	}
	if p.writeRoots == nil {
		return nil
	}
	pth = clean
	abs, err := filepath.Abs(cmp.Or(pth, "."))
	if err != nil {
		return err
	}
	if fi, err := os.Lstat(abs); err != nil || !isLink(abs, fi) {
		return checkPath(pth, p.writeRoots, "write")
	}
	dir := filepath.Dir(abs)
	if dir == abs { // a root is never a link entry worth splitting
		return checkPath(pth, p.writeRoots, "write")
	}
	return checkResolved(filepath.Join(resolveExisting(dir), filepath.Base(abs)), abs, p.writeRoots, "write")
}

// CleanEntry returns pth in the cleaned form that an operation on a directory entry must use
// (no trailing separator unless pth is a root). A trailing separator (or a final "." element) makes
// the OS follow a symbolic link, so "link/" names the link's target directory while the cleaned
// "link" names the link entry; checking one and operating on the other would bypass the policy.
// A path that has such a trailing part and whose cleaned form is a link is rejected, so the policy
// check and the operation always act on the same entry.
func CleanEntry(pth string) (string, error) {
	clean := filepath.Clean(cmp.Or(pth, "."))
	if clean == filepath.Dir(clean) { // a root, or a bare volume
		return clean, nil
	}
	trimmed := strings.TrimRight(pth, `/\`)
	if runtime.GOOS != "windows" {
		trimmed = strings.TrimRight(pth, "/")
	}
	trailing := trimmed != pth || filepath.Base(trimmed) == "."
	if !trailing {
		return clean, nil
	}
	if fi, err := os.Lstat(clean); err == nil && isLink(clean, fi) {
		return "", failure.Errorf(failure.Denied, "policy: %q has a trailing path separator and %s is a symbolic link; name the link without the trailing separator to change the link itself", pth, clean)
	}
	return clean, nil
}

// checkPath verifies that pth lies under one of roots; nil roots permit any path.
func checkPath(pth string, roots []string, kind string) error {
	if roots == nil {
		return nil
	}
	abs, err := filepath.Abs(cmp.Or(pth, "."))
	if err != nil {
		return err
	}
	return checkResolved(resolveExisting(abs), abs, roots, kind)
}

// checkResolved verifies that real (the resolved form of abs) lies under one of roots.
func checkResolved(real, abs string, roots []string, kind string) error {
	for _, r := range roots {
		if Within(real, r) {
			return nil
		}
	}
	return failure.Errorf(failure.Denied, "policy: %s access to %s is not allowed (allowed: %s)", kind, abs, listOrNone(roots))
}

// resolveRoot converts r to a symlink-resolved absolute path.
func resolveRoot(r string) (string, error) {
	if r == "" {
		return "", failure.Errorf(failure.Invalid, "empty path")
	}
	abs, err := filepath.Abs(r)
	if err != nil {
		return "", err
	}
	return resolveExisting(abs), nil
}

// maxLinkDepth bounds how many symbolic links resolveExisting follows (the Linux limit is 40).
const maxLinkDepth = 40

// resolveExisting resolves symlinks (and, on Windows, directory junctions) in the deepest existing prefix of abs and appends the remaining suffix,
// so not-yet-created paths are checked against their resolved parent directory.
//
// A link (a symbolic link or, on Windows, a directory junction) whose target does not exist cannot be
// resolved by evalExisting, yet a write through it can create the target. Such a link is therefore
// followed by hand, so that the path is judged by where a write would land, not by the link's own name.
func resolveExisting(abs string) string {
	rest := ""
	cur := filepath.Clean(abs)
	links := 0
	seen := map[string]bool{}
	for {
		if r, err := evalExisting(cur); err == nil {
			if rest == "" {
				return r
			}
			return filepath.Join(r, rest)
		}
		if fi, err := os.Lstat(cur); err == nil && isLink(cur, fi) && links < maxLinkDepth {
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
				return failure.Errorf(failure.Denied, "policy: program %q is not the %q found in PATH; give the program name alone, or the path of the program PATH finds", prog, baseName(prog))
			}
			if !slices.ContainsFunc(p.allowCommands, func(g string) bool {
				ok, _ := path.Match(g, name)
				return ok
			}) {
				return failure.Errorf(failure.Denied, "policy: program %q is not allowed (allowed: %s). Shell command lines need the shell itself (%s) to be allowed; use argv to run an allowed program directly",
					name, strings.Join(p.allowCommands, ", "), strings.Join(proc.AllShells(), ", "))
			}
		}
	}
	for _, re := range p.denyCommands {
		if re.MatchString(text) {
			return failure.Errorf(failure.Denied, "policy: command matches denied pattern %q", re.String())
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

// dangerousEnv lists the environment variables that change how a program is found or loaded, or
// that make it run other code (dynamic loader, shell startup, interpreter options). With
// --allow-command, an agent must not set them: the allowed program name would no longer mean the
// allowed program. Names compare case-insensitively on every OS, which is stricter than needed on Unix.
var dangerousEnv = []string{
	"PATH", "PATHEXT", "LD_PRELOAD", "LD_LIBRARY_PATH", "LD_AUDIT", "LD_DYNAMIC_WEAK",
	"DYLD_INSERT_LIBRARIES", "DYLD_LIBRARY_PATH", "DYLD_FRAMEWORK_PATH", "BASH_ENV", "ENV", "IFS",
	"GIT_SSH_COMMAND", "GIT_EXEC_PATH", "NODE_OPTIONS", "PYTHONPATH", "PYTHONSTARTUP", "PERL5OPT",
	"RUBYOPT", "COMSPEC", "PSMODULEPATH",
}

// DangerousEnv reports whether name is an environment variable that --allow-command protects.
func DangerousEnv(name string) bool {
	return slices.ContainsFunc(dangerousEnv, func(d string) bool { return strings.EqualFold(d, name) })
}

// RestrictsCommands reports whether --allow-command is configured.
func (p *Policy) RestrictsCommands() bool { return len(p.allowCommands) > 0 }

// CheckEnvNames rejects names of dangerous environment variables (see DangerousEnv) when
// --allow-command is configured. what describes the source of the names in the error.
func (p *Policy) CheckEnvNames(what string, names []string) error {
	if !p.RestrictsCommands() {
		return nil
	}
	var bad []string
	for _, n := range names {
		if DangerousEnv(n) {
			bad = append(bad, n)
		}
	}
	if len(bad) == 0 {
		return nil
	}
	slices.Sort(bad)
	return failure.Errorf(failure.Denied, "policy: %s may not set %s while --allow-command is configured (these variables change how programs are found or loaded; the administrator sets them with --init-command)",
		what, strings.Join(slices.Compact(bad), ", "))
}

// CheckEnv rejects env when it sets a dangerous variable and --allow-command is configured.
func (p *Policy) CheckEnv(env map[string]string) error {
	names := make([]string, 0, len(env))
	for k := range env {
		names = append(names, k)
	}
	return p.CheckEnvNames("env", names)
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

// DenyPrivate reports whether --deny-private is on.
func (p *Policy) DenyPrivate() bool { return p != nil && p.denyPrivate }

// DenyUnresolved reports whether --deny-unresolved is on. It changes a proxied request
// only when the deny list has a CIDR range (DenyPrivate).
func (p *Policy) DenyUnresolved() bool { return p != nil && p.denyUnresolved }

// ResolveDeny reports whether the deny list has a CIDR range and whether host can be
// resolved on this machine. See HostRules.ResolveDeny.
func (p *Policy) ResolveDeny(host string) (hasRanges, unresolvable bool) {
	return p.ResolveDenyWith(NewResolution(host))
}

// ResolveDenyWith is ResolveDeny for the host of res (see HostRules.ResolveDenyWith).
func (p *Policy) ResolveDenyWith(res *Resolution) (hasRanges, unresolvable bool) {
	if p == nil {
		return false, false
	}
	return p.denyHosts.ResolveDenyWith(res)
}

// CheckHost verifies that connecting to host:port is permitted. --deny-private is applied
// first and wins over an allow rule: a name is refused when any address it resolves to is
// inside a private range. An allow list, when set, is then applied as usual (see HostRules.Match).
// A connection that only a CIDR rule permits, and every connection when --deny-private is set, must be
// made with DialContext (or a Dialer whose Control is Control), which checks the address actually
// connected to.
func (p *Policy) CheckHost(host string, port int) error {
	return p.CheckHostWith(NewResolution(host), port)
}

// CheckHostWith is CheckHost for the host of res, so that a caller that also calls ResolveDenyWith
// resolves the name once for the decision.
func (p *Policy) CheckHostWith(res *Resolution, port int) error {
	if p.denyHosts.TouchesWith(res, port) {
		return failure.Errorf(failure.Denied, "policy: connection to %s is denied (denied: %s)", net.JoinHostPort(res.host, strconv.Itoa(port)), p.denyHosts)
	}
	if p.allowHosts.Empty() {
		return nil
	}
	return p.allowHosts.CheckWith(res, port)
}

// Control returns a net.Dialer Control function that enforces --allow-host and --deny-private
// on the address actually connected to. A host-name allow rule does not exempt that address
// from --deny-private: the deny check still runs. It returns nil when nothing is restricted.
func (p *Policy) Control(host string, port int) func(network, address string, c syscall.RawConn) error {
	if p == nil {
		return nil
	}
	return Controls(p.allowHosts.Control(host, port), p.denyHosts.DenyControl())
}

// DialContext connects to addr like net.Dialer.DialContext and, after CheckHost has accepted the
// destination, applies Control to the address actually connected to. addr must be host:port with a
// numeric port: the checks need the number, so anything else is refused without connecting. The path of
// a Unix socket has no port; its callers check the path before (CheckUnixSocket).
func (p *Policy) DialContext(ctx context.Context, network, addr string) (net.Conn, error) {
	if network == "unix" {
		return DialContext(ctx, net.Dialer{}, nil, network, addr)
	}
	host, ps, err := net.SplitHostPort(addr)
	if err != nil {
		return nil, err
	}
	port, err := strconv.Atoi(ps)
	if err != nil {
		return nil, failure.Errorf(failure.Denied, "policy: the port of %s must be a number", addr)
	}
	return DialContext(ctx, net.Dialer{}, p.Control(host, port), network, addr)
}

// CheckUnixSocket checks whether connecting to a Unix domain socket is allowed.
func (p *Policy) CheckUnixSocket(sock string) error {
	if p.allowHosts.Empty() || p.allowHosts.MatchUnix(sock) {
		return nil
	}
	return failure.Errorf(failure.Denied, "policy: connection to unix socket %s is not allowed (allowed: %s)", sock, p.allowHosts)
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
