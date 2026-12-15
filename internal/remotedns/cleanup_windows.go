//go:build windows

package remotedns

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/sys/windows/registry"
)

type ruleClass int

const (
	ruleForeign ruleClass = iota
	ruleMalformed
	ruleStale
	ruleLive
)

// errVolatileDelete is a failure to delete an empty volatile DnsPolicyConfig key.
// cleanStale ignores it, matching the previous cleanup; the explicit cleanup reports it.
var errVolatileDelete = errors.New("remove volatile DnsPolicyConfig key")

// flushDNSCache flushes the OS resolver cache. Tests replace it.
var flushDNSCache = func() { procDnsFlushCache.Call() }

// removeLoopbackRoute removes the metric-9999 ActiveStore loopback default route.
// It returns a change line only when a route was removed. Tests replace it.
var removeLoopbackRoute = func(ctx context.Context) ([]string, error) {
	out, err := runPowerShell(ctx, fmt.Sprintf(routeCleanup, routeMetric))
	return splitLines(out), err
}

// routeCleanup removes the loopback default route and prints a line only when one was removed,
// so an absent route is not reported as a change.
const routeCleanup = `$ErrorActionPreference = 'Stop'
$metric = %d
$lo = (Get-NetIPAddress -AddressFamily IPv4 -IPAddress 127.0.0.1).InterfaceIndex
foreach ($r in @(Get-NetRoute -AddressFamily IPv4 -DestinationPrefix 0.0.0.0/0 -InterfaceIndex $lo -PolicyStore ActiveStore -ErrorAction SilentlyContinue | Where-Object RouteMetric -eq $metric)) {
	$r | Remove-NetRoute -Confirm:$false
	'removed stale loopback default route'
}
`

type classifiedRule struct {
	name  string
	class ruleClass
	pid   uint32
}

// classifyComment classifies an NRPT Comment. A pid suffix that does not parse is malformed
// (cleanStale deletes those; cleanup leaves them). A parsed pid whose process image is self is live.
func classifyComment(comment, self string) (ruleClass, uint32) {
	if comment == ruleComment {
		return ruleStale, 0
	}
	rest, ok := strings.CutPrefix(comment, ruleComment+" pid=")
	if !ok {
		return ruleForeign, 0
	}
	n, err := strconv.ParseUint(rest, 10, 32)
	if err != nil {
		return ruleMalformed, 0
	}
	if processName(uint32(n)) == self {
		return ruleLive, uint32(n)
	}
	return ruleStale, uint32(n)
}

// listClassified reads every rule. A missing key is an empty list. A subkey that cannot be
// opened is skipped, as cleanStale used to skip it.
func listClassified(self string) ([]classifiedRule, error) {
	parent, err := registry.OpenKey(nrptRoot, nrptPath, registry.ENUMERATE_SUB_KEYS|registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer parent.Close()
	names, err := parent.ReadSubKeyNames(-1)
	if err != nil {
		return nil, err
	}
	var out []classifiedRule
	for _, n := range names {
		k, err := registry.OpenKey(parent, n, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		comment, _, _ := k.GetStringValue("Comment")
		k.Close()
		class, pid := classifyComment(comment, self)
		out = append(out, classifiedRule{name: n, class: class, pid: pid})
	}
	return out, nil
}

// sweepRules deletes rules for which drop is true. Live rules are returned and not deleted.
// Foreign rules, and malformed rules when drop declines them, stay without being reported.
func sweepRules(self string, drop func(ruleClass) bool) (changes []string, left []keptRule, err error) {
	rules, err := listClassified(self)
	if err != nil {
		return nil, nil, err
	}
	if len(rules) == 0 {
		return nil, nil, nil
	}
	parent, err := registry.OpenKey(nrptRoot, nrptPath, registry.ALL_ACCESS)
	if errors.Is(err, registry.ErrNotExist) {
		return nil, nil, nil
	}
	if err != nil {
		return nil, nil, err
	}
	defer parent.Close()
	for _, r := range rules {
		switch {
		case r.class == ruleLive:
			left = append(left, keptRule{Name: r.name, PID: r.pid})
		case drop(r.class):
			if err := registry.DeleteKey(parent, r.name); err != nil {
				if errors.Is(err, registry.ErrNotExist) {
					continue
				}
				return changes, left, fmt.Errorf("remove stale NRPT rule %s: %w", r.name, err)
			}
			changes = append(changes, "removed stale NRPT rule "+r.name)
		}
	}
	return changes, left, nil
}

func liveOwners(self string) ([]keptRule, error) {
	rules, err := listClassified(self)
	if err != nil {
		return nil, err
	}
	var left []keptRule
	for _, r := range rules {
		if r.class == ruleLive {
			left = append(left, keptRule{Name: r.name, PID: r.pid})
		}
	}
	return left, nil
}

// removeEmptyVolatileKey deletes nrptPath when it has no subkeys and is volatile.
func removeEmptyVolatileKey() (string, error) {
	parent, err := registry.OpenKey(nrptRoot, nrptPath, registry.ALL_ACCESS)
	if errors.Is(err, registry.ErrNotExist) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	names, nerr := parent.ReadSubKeyNames(-1)
	volatile := isVolatile(parent)
	parent.Close()
	if nerr != nil {
		return "", nerr
	}
	if len(names) > 0 || !volatile {
		return "", nil
	}
	if err := registry.DeleteKey(nrptRoot, nrptPath); err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return "", nil
		}
		return "", fmt.Errorf("%w: %w", errVolatileDelete, err)
	}
	return "removed stale volatile DnsPolicyConfig key", nil
}

// cleanupResolver removes stale backscratcher NRPT rules, an empty volatile DnsPolicyConfig key,
// and the loopback route when no running backscratcher owns a rule. Rules owned by a running
// backscratcher are left in place. The cache is flushed when something was removed.
func cleanupResolver(ctx context.Context, self string) (changes []string, left []keptRule, err error) {
	defer func() {
		if len(changes) > 0 {
			flushDNSCache()
		}
	}()
	changes, left, err = sweepRules(self, func(c ruleClass) bool { return c == ruleStale })
	if err != nil {
		return
	}
	msg, kerr := removeEmptyVolatileKey()
	if msg != "" {
		changes = append(changes, msg)
	}
	if kerr != nil {
		err = kerr
		return
	}
	if len(left) > 0 {
		return
	}
	routeChanges, rerr := removeLoopbackRoute(ctx)
	if len(routeChanges) > 0 {
		changes = append(changes, routeChanges...)
	}
	if rerr != nil {
		err = fmt.Errorf("remove loopback default route: %w", rerr)
	}
	return
}

// cleanupWatched removes the rule of one watched process after that process has exited.
func cleanupWatched(spec watchSpec) error {
	self, err := executableBase()
	if err != nil {
		return err
	}
	return cleanupWatchedAs(self, spec)
}

// cleanupWatchedAs is cleanupWatched with the executable name supplied by the caller (tests).
func cleanupWatchedAs(self string, spec watchSpec) error {
	var changed bool
	defer func() {
		if changed {
			flushDNSCache()
		}
	}()
	deleted, err := deleteOwnRule(spec.pid, spec.rule)
	if err != nil {
		return err
	}
	changed = deleted
	msg, err := removeEmptyVolatileKey()
	if msg != "" {
		changed = true
	}
	if err != nil {
		return err
	}
	if !spec.route {
		return nil
	}
	left, err := liveOwners(self)
	if err != nil || len(left) > 0 {
		return err
	}
	lines, err := removeLoopbackRoute(context.Background())
	if len(lines) > 0 {
		changed = true
	}
	return err
}

// deleteOwnRule deletes rule when its Comment is exactly the watched process's marker.
// The name must be the GUID form add writes, so a bad value cannot address another key.
func deleteOwnRule(pid uint32, rule string) (bool, error) {
	if !ruleNamePattern.MatchString(rule) {
		return false, errWatchSpec
	}
	parent, err := registry.OpenKey(nrptRoot, nrptPath, registry.ALL_ACCESS)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	defer parent.Close()
	k, err := registry.OpenKey(parent, rule, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	comment, _, gerr := k.GetStringValue("Comment")
	k.Close()
	if errors.Is(gerr, registry.ErrNotExist) {
		return false, nil
	}
	if gerr != nil {
		return false, gerr
	}
	if comment != fmt.Sprintf("%s pid=%d", ruleComment, pid) {
		return false, nil
	}
	if err := registry.DeleteKey(parent, rule); err != nil {
		if errors.Is(err, registry.ErrNotExist) {
			return false, nil
		}
		return false, fmt.Errorf("remove NRPT rule %s: %w", rule, err)
	}
	return true, nil
}
