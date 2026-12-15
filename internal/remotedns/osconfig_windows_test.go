//go:build windows

package remotedns

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// These tests share nrptRoot, nrptPath, and the route and flush hooks, so they must not run in parallel.
// They use a key under HKCU and never the machine NRPT key or the real route and cache functions.

type routeRecorder struct {
	calls int
	flush int
	lines []string
	err   error
}

func (r *routeRecorder) install(t *testing.T) {
	t.Helper()
	prevRoute, prevFlush := removeLoopbackRoute, flushDNSCache
	removeLoopbackRoute = func(context.Context) ([]string, error) {
		r.calls++
		return append([]string{}, r.lines...), r.err
	}
	flushDNSCache = func() { r.flush++ }
	t.Cleanup(func() {
		removeLoopbackRoute = prevRoute
		flushDNSCache = prevFlush
	})
}

func withTestRegistry(t *testing.T) {
	t.Helper()
	var b [8]byte
	if _, err := rand.Read(b[:]); err != nil {
		t.Fatal(err)
	}
	basePath := fmt.Sprintf(`Software\backscratcher-test-%x`, b)
	base, _, err := registry.CreateKey(registry.CURRENT_USER, basePath, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	base.Close()
	prevRoot, prevPath := nrptRoot, nrptPath
	prevRoute, prevFlush := removeLoopbackRoute, flushDNSCache
	nrptRoot = registry.CURRENT_USER
	nrptPath = basePath + `\DnsPolicyConfig`
	if nrptRoot != registry.CURRENT_USER || nrptPath == `SYSTEM\CurrentControlSet\Services\Dnscache\Parameters\DnsPolicyConfig` {
		t.Fatal("test registry path escaped the sandbox")
	}
	// A test that forgets its recorder must not run the real route or cache functions.
	removeLoopbackRoute = func(context.Context) ([]string, error) {
		t.Errorf("removeLoopbackRoute called without a recorder")
		return nil, errors.New("route hook not installed")
	}
	flushDNSCache = func() { t.Errorf("flushDNSCache called without a recorder") }
	t.Cleanup(func() {
		nrptRoot, nrptPath = prevRoot, prevPath
		removeLoopbackRoute, flushDNSCache = prevRoute, prevFlush
		if parent, err := registry.OpenKey(registry.CURRENT_USER, basePath+`\DnsPolicyConfig`, registry.ALL_ACCESS); err == nil {
			if names, err := parent.ReadSubKeyNames(-1); err == nil {
				for _, n := range names {
					registry.DeleteKey(parent, n)
				}
			}
			parent.Close()
		}
		registry.DeleteKey(registry.CURRENT_USER, basePath+`\DnsPolicyConfig`)
		registry.DeleteKey(registry.CURRENT_USER, basePath)
	})
}

func testSelf(t *testing.T) string {
	t.Helper()
	self, err := executableBase()
	if err != nil {
		t.Fatal(err)
	}
	if got := processName(uint32(os.Getpid())); got != self {
		t.Fatalf("processName(%d) = %q, want %q", os.Getpid(), got, self)
	}
	return self
}

func unusedPIDs(t *testing.T, n int) []uint32 {
	t.Helper()
	var out []uint32
	for pid := uint32(0xFFFF0000); len(out) < n && pid > 0xFFFF0000-40000; pid-- {
		h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
		if err != nil {
			out = append(out, pid)
			continue
		}
		windows.CloseHandle(h)
	}
	if len(out) < n {
		t.Fatalf("found %d unused pids, want %d", len(out), n)
	}
	return out
}

func ruleName(n byte) string {
	var id [16]byte
	id[0] = n
	id[15] = n
	return formatRuleName(id)
}

// createPolicy creates DnsPolicyConfig and closes it, so a later delete is not blocked by this process.
func createPolicy(t *testing.T, volatile bool) {
	t.Helper()
	var (
		k   registry.Key
		err error
	)
	if volatile {
		k, _, err = createVolatileKey(nrptRoot, nrptPath)
	} else {
		k, _, err = registry.CreateKey(nrptRoot, nrptPath, registry.ALL_ACCESS)
	}
	if err != nil {
		t.Fatal(err)
	}
	got := isVolatile(k)
	k.Close()
	if got != volatile {
		t.Fatalf("DnsPolicyConfig volatile = %v, want %v", got, volatile)
	}
}

func putRule(t *testing.T, name, comment string, volatile bool) {
	t.Helper()
	parent, err := registry.OpenKey(nrptRoot, nrptPath, registry.ALL_ACCESS)
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	var k registry.Key
	if volatile {
		k, _, err = createVolatileKey(parent, name)
	} else {
		k, _, err = registry.CreateKey(parent, name, registry.ALL_ACCESS)
	}
	if err != nil {
		t.Fatal(err)
	}
	defer k.Close()
	if err := k.SetStringValue("Comment", comment); err != nil {
		t.Fatal(err)
	}
}

func subkeyNames(t *testing.T) []string {
	t.Helper()
	parent, err := registry.OpenKey(nrptRoot, nrptPath, registry.ENUMERATE_SUB_KEYS)
	if errors.Is(err, registry.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	defer parent.Close()
	names, err := parent.ReadSubKeyNames(-1)
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(names)
	return names
}

func policyExists(t *testing.T) bool {
	t.Helper()
	k, err := registry.OpenKey(nrptRoot, nrptPath, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false
	}
	if err != nil {
		t.Fatal(err)
	}
	k.Close()
	return true
}

func assertNames(t *testing.T, want ...string) {
	t.Helper()
	got := subkeyNames(t)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Fatalf("rules = %q, want %q", got, want)
	}
}

const routeLine = "removed stale loopback default route"

func TestCleanupResolverStaleRules(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{lines: []string{routeLine}}
	rec.install(t)
	self := testSelf(t)
	dead := unusedPIDs(t, 2)
	createPolicy(t, true)
	bare := ruleName(1)
	owned := ruleName(2)
	putRule(t, bare, ruleComment, true)
	putRule(t, owned, fmt.Sprintf("%s pid=%d", ruleComment, dead[0]), true)

	changes, left, err := cleanupResolver(context.Background(), self)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Fatalf("left %+v", left)
	}
	assertNames(t)
	if policyExists(t) {
		t.Fatal("volatile parent remains")
	}
	if rec.calls != 1 || rec.flush != 1 {
		t.Fatalf("route calls %d, flush %d", rec.calls, rec.flush)
	}
	for _, want := range []string{
		"removed stale NRPT rule " + bare,
		"removed stale NRPT rule " + owned,
		"removed stale volatile DnsPolicyConfig key",
		routeLine,
	} {
		if !slices.Contains(changes, want) {
			t.Errorf("changes %q lack %q", changes, want)
		}
	}
}

func TestCleanupResolverKeepsLiveAndForeign(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{lines: []string{routeLine}}
	rec.install(t)
	self := testSelf(t)
	dead := unusedPIDs(t, 1)[0]
	createPolicy(t, true)
	live := ruleName(1)
	stale := ruleName(2)
	foreign := ruleName(3)
	malformed := ruleName(4)
	emptyPid := ruleName(5)
	prefix := ruleName(6)
	putRule(t, live, fmt.Sprintf("%s pid=%d", ruleComment, uint32(os.Getpid())), true)
	putRule(t, stale, fmt.Sprintf("%s pid=%d", ruleComment, dead), true)
	putRule(t, foreign, "not-backscratcher", true)
	putRule(t, malformed, ruleComment+" pid=nope", true)
	putRule(t, emptyPid, ruleComment+" pid=", true)
	putRule(t, prefix, "backscratcher-remote-dns-other", true)

	changes, left, err := cleanupResolver(context.Background(), self)
	if err != nil {
		t.Fatal(err)
	}
	assertNames(t, live, foreign, malformed, emptyPid, prefix)
	if !policyExists(t) {
		t.Fatal("parent was removed")
	}
	if rec.calls != 0 {
		t.Fatalf("route was called %d times", rec.calls)
	}
	if rec.flush != 1 {
		t.Fatalf("flush %d", rec.flush)
	}
	if len(left) != 1 || left[0].Name != live || left[0].PID != uint32(os.Getpid()) {
		t.Fatalf("left %+v", left)
	}
	if !slices.Contains(changes, "removed stale NRPT rule "+stale) {
		t.Fatalf("changes %q", changes)
	}
	if slices.Contains(changes, routeLine) {
		t.Fatalf("route line in %q", changes)
	}
}

func TestCleanupResolverNonVolatileParentStays(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{lines: []string{routeLine}}
	rec.install(t)
	self := testSelf(t)
	createPolicy(t, false)
	name := ruleName(1)
	putRule(t, name, ruleComment, false)

	changes, left, err := cleanupResolver(context.Background(), self)
	if err != nil {
		t.Fatal(err)
	}
	if len(left) != 0 {
		t.Fatalf("left %+v", left)
	}
	assertNames(t)
	if !policyExists(t) {
		t.Fatal("non-volatile parent was removed")
	}
	if rec.calls != 1 || rec.flush != 1 {
		t.Fatalf("route calls %d, flush %d", rec.calls, rec.flush)
	}
	if slices.Contains(changes, "removed stale volatile DnsPolicyConfig key") {
		t.Fatalf("parent reported removed: %q", changes)
	}
}

func TestCleanupResolverRouteError(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{err: errors.New("route failed")}
	rec.install(t)
	self := testSelf(t)
	createPolicy(t, true)
	name := ruleName(1)
	putRule(t, name, ruleComment, true)

	_, _, err := cleanupResolver(context.Background(), self)
	if err == nil || !strings.Contains(err.Error(), "route failed") {
		t.Fatalf("err = %v", err)
	}
	assertNames(t)
	if rec.flush != 1 {
		t.Fatalf("flush %d", rec.flush)
	}
}

func TestCleanupResolverNoRulesStillChecksRoute(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{}
	rec.install(t)
	self := testSelf(t)
	changes, left, err := cleanupResolver(context.Background(), self)
	if err != nil {
		t.Fatal(err)
	}
	if len(changes) != 0 || len(left) != 0 {
		t.Fatalf("changes %q left %+v", changes, left)
	}
	if rec.calls != 1 || rec.flush != 0 {
		t.Fatalf("route calls %d, flush %d", rec.calls, rec.flush)
	}
}

func TestCleanupWatchedOwnRuleOnly(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{lines: []string{routeLine}}
	rec.install(t)
	self := testSelf(t)
	dead := unusedPIDs(t, 2)
	createPolicy(t, true)
	own := ruleName(1)
	other := ruleName(2)
	foreign := ruleName(3)
	malformed := ruleName(4)
	putRule(t, own, fmt.Sprintf("%s pid=%d", ruleComment, dead[0]), true)
	putRule(t, other, fmt.Sprintf("%s pid=%d", ruleComment, dead[1]), true)
	putRule(t, foreign, "not-backscratcher", true)
	putRule(t, malformed, ruleComment+" pid=nope", true)

	err := cleanupWatchedAs(self, watchSpec{pid: dead[0], rule: own, route: true})
	if err != nil {
		t.Fatal(err)
	}
	assertNames(t, other, foreign, malformed)
	if !policyExists(t) {
		t.Fatal("parent was removed while other rules remain")
	}
	if rec.calls != 1 || rec.flush != 1 {
		t.Fatalf("route calls %d, flush %d", rec.calls, rec.flush)
	}
}

func TestCleanupWatchedRouteWhenAlone(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{lines: []string{routeLine}}
	rec.install(t)
	self := testSelf(t)
	dead := unusedPIDs(t, 1)[0]
	createPolicy(t, true)
	own := ruleName(1)
	putRule(t, own, fmt.Sprintf("%s pid=%d", ruleComment, dead), true)

	if err := cleanupWatchedAs(self, watchSpec{pid: dead, rule: own, route: true}); err != nil {
		t.Fatal(err)
	}
	assertNames(t)
	if policyExists(t) {
		t.Fatal("volatile parent remains")
	}
	if rec.calls != 1 || rec.flush != 1 {
		t.Fatalf("route calls %d, flush %d", rec.calls, rec.flush)
	}
}

func TestCleanupWatchedLeavesRouteForLiveOwner(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{lines: []string{routeLine}}
	rec.install(t)
	self := testSelf(t)
	dead := unusedPIDs(t, 1)[0]
	createPolicy(t, true)
	own := ruleName(1)
	live := ruleName(2)
	putRule(t, own, fmt.Sprintf("%s pid=%d", ruleComment, dead), true)
	putRule(t, live, fmt.Sprintf("%s pid=%d", ruleComment, uint32(os.Getpid())), true)

	if err := cleanupWatchedAs(self, watchSpec{pid: dead, rule: own, route: true}); err != nil {
		t.Fatal(err)
	}
	assertNames(t, live)
	if rec.calls != 0 || rec.flush != 1 {
		t.Fatalf("route calls %d, flush %d", rec.calls, rec.flush)
	}
}

func TestCleanupWatchedNoRouteFlag(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{lines: []string{routeLine}}
	rec.install(t)
	self := testSelf(t)
	dead := unusedPIDs(t, 1)[0]
	createPolicy(t, true)
	own := ruleName(1)
	putRule(t, own, fmt.Sprintf("%s pid=%d", ruleComment, dead), true)

	if err := cleanupWatchedAs(self, watchSpec{pid: dead, rule: own, route: false}); err != nil {
		t.Fatal(err)
	}
	assertNames(t)
	if policyExists(t) {
		t.Fatal("volatile parent remains")
	}
	if rec.calls != 0 || rec.flush != 1 {
		t.Fatalf("route calls %d, flush %d", rec.calls, rec.flush)
	}
}

func TestCleanupWatchedNothingToDo(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{lines: []string{routeLine}}
	rec.install(t)
	self := testSelf(t)
	if err := cleanupWatchedAs(self, watchSpec{pid: unusedPIDs(t, 1)[0], rule: ruleName(1), route: false}); err != nil {
		t.Fatal(err)
	}
	if rec.calls != 0 || rec.flush != 0 {
		t.Fatalf("route calls %d, flush %d", rec.calls, rec.flush)
	}
}

func TestCleanupWatchedMismatchedComment(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{}
	rec.install(t)
	self := testSelf(t)
	dead := unusedPIDs(t, 1)[0]
	createPolicy(t, true)
	name := ruleName(1)
	putRule(t, name, ruleComment, true)

	if err := cleanupWatchedAs(self, watchSpec{pid: dead, rule: name, route: false}); err != nil {
		t.Fatal(err)
	}
	assertNames(t, name)
	if rec.flush != 0 {
		t.Fatalf("flush %d", rec.flush)
	}
}

func TestCleanStaleDeletesMalformed(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{lines: []string{routeLine}}
	rec.install(t)
	self := testSelf(t)
	createPolicy(t, true)
	bare := ruleName(1)
	malformed := ruleName(2)
	foreign := ruleName(3)
	putRule(t, bare, ruleComment, true)
	putRule(t, malformed, ruleComment+" pid=nope", true)
	putRule(t, foreign, "not-backscratcher", true)

	changes, err := cleanStale(self)
	if err != nil {
		t.Fatal(err)
	}
	assertNames(t, foreign)
	if !policyExists(t) {
		t.Fatal("parent was removed while a foreign rule remains")
	}
	if rec.calls != 0 || rec.flush != 0 {
		t.Fatalf("route calls %d, flush %d", rec.calls, rec.flush)
	}
	for _, want := range []string{"removed stale NRPT rule " + bare, "removed stale NRPT rule " + malformed} {
		if !slices.Contains(changes, want) {
			t.Errorf("changes %q lack %q", changes, want)
		}
	}
}

func TestCleanStaleLiveOwnerErrors(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{}
	rec.install(t)
	self := testSelf(t)
	dead := unusedPIDs(t, 1)[0]
	createPolicy(t, true)
	live := ruleName(1)
	stale := ruleName(2)
	putRule(t, live, fmt.Sprintf("%s pid=%d", ruleComment, uint32(os.Getpid())), true)
	putRule(t, stale, fmt.Sprintf("%s pid=%d", ruleComment, dead), true)

	_, err := cleanStale(self)
	if err == nil || !strings.Contains(err.Error(), fmt.Sprintf("%d", os.Getpid())) {
		t.Fatalf("err = %v", err)
	}
	assertNames(t, live)
	if rec.calls != 0 {
		t.Fatalf("route was called")
	}
}

func TestCleanStaleRemovesEmptyVolatile(t *testing.T) {
	withTestRegistry(t)
	rec := &routeRecorder{}
	rec.install(t)
	self := testSelf(t)
	createPolicy(t, true)
	name := ruleName(1)
	putRule(t, name, ruleComment, true)

	changes, err := cleanStale(self)
	if err != nil {
		t.Fatal(err)
	}
	assertNames(t)
	if policyExists(t) {
		t.Fatal("volatile parent remains")
	}
	if rec.calls != 0 {
		t.Fatal("route was called")
	}
	for _, want := range []string{"removed stale NRPT rule " + name, "removed stale volatile DnsPolicyConfig key"} {
		if !slices.Contains(changes, want) {
			t.Errorf("changes %q lack %q", changes, want)
		}
	}
}

func TestServeWatchDispatch(t *testing.T) {
	os.Unsetenv(watchEnv)
	t.Cleanup(func() { os.Unsetenv(watchEnv) })
	ran, code := ServeWatch()
	if ran || code != 0 {
		t.Fatalf("unset ServeWatch() = %v, %d", ran, code)
	}
	t.Setenv(watchEnv, "bad")
	ran, code = ServeWatch()
	if !ran || code != 1 {
		t.Fatalf("invalid ServeWatch() = %v, %d", ran, code)
	}
}
