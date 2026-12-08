package remotedns

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type fixedResolver struct{}

func (fixedResolver) LookupIP(_ context.Context, network, host string) ([]net.IP, error) {
	if host == "missing.invalid" {
		return nil, &net.DNSError{IsNotFound: true}
	}
	if network == "ip6" {
		return []net.IP{net.ParseIP("2001:db8::1")}, nil
	}
	return []net.IP{net.ParseIP("192.0.2.1"), net.ParseIP("192.0.2.1")}, nil
}
func (fixedResolver) LookupCNAME(context.Context, string) (string, error) {
	return "canonical.example.", nil
}

func TestResolverProtocol(t *testing.T) {
	for _, tc := range []struct{ family, host, want string }{
		{"4", "example.invalid", "OK 1 canonical.example\n4 192.0.2.1\n"},
		{"6", "example.invalid", "OK 1 canonical.example\n6 2001:db8::1\n"},
		{"0", "missing.invalid", "ERR NONAME\n"},
		{"99", "example.invalid", "ERR FAMILY\n"},
	} {
		a, b := net.Pipe()
		done := make(chan struct{})
		go func() { defer close(done); defer b.Close(); serve(context.Background(), b, tc.host, fixedResolver{}) }()
		a.SetDeadline(time.Now().Add(time.Second))
		io.WriteString(a, tc.family+"\n")
		got, err := io.ReadAll(a)
		a.Close()
		<-done
		if err != nil || string(got) != tc.want {
			t.Fatalf("%+v: %q %v", tc, got, err)
		}
	}
}

// adapterUnderTest returns the prebuilt adapter to test (empty to compile one with cc) after checking
// the tools the hook tests need; it skips the test where they are missing and no adapter is given.
func adapterUnderTest(t *testing.T) string {
	t.Helper()
	if runtime.GOOS != "linux" {
		t.Skip("Linux/glibc adapter")
	}
	// CI sets this to a release adapter so it is exercised instead of a freshly compiled one.
	prebuilt := os.Getenv("BACKSCRATCHER_TEST_DNS_LIBRARY")
	required := []string{"python3"}
	if prebuilt == "" {
		required = append(required, "cc")
	}
	for _, name := range required {
		if _, err := exec.LookPath(name); err != nil {
			if prebuilt != "" {
				t.Fatal(name + " unavailable to test " + prebuilt)
			}
			t.Skip(name + " unavailable")
		}
	}
	return prebuilt
}

func TestHookThroughChannelAndCleanup(t *testing.T) {
	prebuilt := adapterUnderTest(t)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	target, err := NewTarget(ctx, TargetOptions{Library: prebuilt})
	if err != nil {
		t.Fatal(err)
	}
	defer target.Close()
	if st, err := os.Stat(target.Library); err != nil || st.Mode().Perm()&077 != 0 {
		t.Fatalf("adapter permissions: %v %v", st, err)
	}
	copyTarget, err := NewTarget(ctx, TargetOptions{Library: target.Library})
	if err != nil {
		t.Fatalf("prebuilt adapter: %v", err)
	}
	copyTarget.Close()
	if _, err := os.Stat(target.Library); err != nil {
		t.Fatalf("prebuilt original removed: %v", err)
	}
	bad := filepath.Join(t.TempDir(), "invalid.so")
	if err := os.WriteFile(bad, []byte("not an ELF library"), 0600); err != nil {
		t.Fatal(err)
	}
	if badTarget, err := NewTarget(ctx, TargetOptions{Library: bad}); err == nil {
		badTarget.Close()
		t.Fatal("accepted an invalid adapter")
	}
	// An adapter of an older version (marker v1) is refused, not loaded with a different contract.
	lib, err := os.ReadFile(target.Library)
	if err != nil {
		t.Fatal(err)
	}
	const marker = "backscratcher_dns_adapter_v2" // adapterMarker, defined on Linux only
	if !bytes.Contains(lib, []byte(marker)) {
		t.Fatalf("adapter lacks %s", marker)
	}
	old := filepath.Join(t.TempDir(), "v1.so")
	if err := os.WriteFile(old, bytes.ReplaceAll(lib, []byte(marker), []byte("backscratcher_dns_adapter_v1")), 0700); err != nil {
		t.Fatal(err)
	}
	if oldTarget, err := NewTarget(ctx, TargetOptions{Library: old}); err == nil {
		oldTarget.Close()
		t.Fatal("accepted an adapter v1")
	} else if !strings.Contains(err.Error(), "adapter v2") {
		t.Fatalf("adapter v1: %v", err)
	}
	var to, bo channel.Options
	target.Register(&to)
	// Deterministic source-side resolver; all target traffic still crosses the channel.
	RegisterGateway(&bo).resolver = fixedResolver{}
	a, b := mcp.NewInMemoryTransports()
	done := make(chan error, 1)
	var remote mcp.Connection
	go func() { var e error; remote, e = channel.Target(a, to).Connect(ctx); done <- e }()
	bridge, err := channel.Client(b, bo).Connect(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer bridge.Close()
	if err = <-done; err != nil {
		t.Fatal(err)
	}
	defer remote.Close()
	code := `import socket,concurrent.futures,subprocess,sys,os
r=socket.getaddrinfo('example.invalid',443,socket.AF_INET,socket.SOCK_STREAM,0,socket.AI_CANONNAME)
assert r[0][3]=='canonical.example',r
assert r[0][4]==('192.0.2.1',443),r
assert socket.getaddrinfo('example.invalid',80,socket.AF_INET6)[0][4][0]=='2001:db8::1'
assert socket.getaddrinfo('127.0.0.1',80)[0][4][0]=='127.0.0.1'
assert socket.getaddrinfo('localhost',80)
try: socket.getaddrinfo('missing.invalid',443)
except socket.gaierror as e: assert e.errno==socket.EAI_NONAME,e
else: raise AssertionError('NXDOMAIN')
try: socket.getaddrinfo('example.invalid',443,0,0,0,socket.AI_NUMERICHOST)
except socket.gaierror: pass
else: raise AssertionError('NUMERICHOST')
with concurrent.futures.ThreadPoolExecutor(max_workers=8) as p:
 assert all(p.map(lambda _: socket.getaddrinfo('example.invalid',443)[0][4][0]=='192.0.2.1',range(24)))
subprocess.run([sys.executable,'-c',"import socket; assert socket.getaddrinfo('example.invalid',443)[0][4][0]=='192.0.2.1'"],check=True)
os.environ['BACKSCRATCHER_DNS_SOCKET']='/nonexistent/backscratcher.sock'
try: socket.getaddrinfo('example.invalid',443)
except socket.gaierror as e: assert e.errno==socket.EAI_AGAIN,e
else: raise AssertionError('unavailable relay')
print('native adapter, concurrency, child inheritance, and errors passed')`
	cmd := exec.CommandContext(ctx, "python3", "-c", code)
	cmd.Env = target.Environment(os.Environ())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("hook: %v\n%s", err, out)
	}
	// Exercise the actual native adapter after a Node child environment is sanitized.
	if node, err := exec.LookPath("node"); err == nil {
		helper, err := filepath.Abs("../../.agents/skills/backscratcher-code-server/scripts/linux/remote-dns/session.mjs")
		if err != nil {
			t.Fatal(err)
		}
		script := `
import {pathToFileURL} from 'node:url';
import {spawnSync} from 'node:child_process';
import assert from 'node:assert/strict';
const {applyBackscratcherRemoteDNS}=await import(pathToFileURL(process.argv[1]));
const env={...process.env};
delete env.LD_PRELOAD; delete env.NODE_OPTIONS;
applyBackscratcherRemoteDNS(env);
const childScript = [
 "import dns from 'node:dns/promises';",
 "import assert from 'node:assert/strict';",
 "assert.equal((await dns.lookup('example.invalid')).address,'192.0.2.1');",
 "assert.ok(process.report.getReport().sharedObjects.includes(process.env.BACKSCRATCHER_DNS_LIBRARY));",
 "console.log('sanitized Node child loaded adapter and resolved through channel');"
].join('\n');
const child=spawnSync(process.execPath,['--input-type=module','-e',childScript],{env,encoding:'utf8'});
assert.equal(child.status,0,child.stderr);
console.log(child.stdout);`
		cmd := exec.CommandContext(ctx, node, "--input-type=module", "-e", script, helper)
		cmd.Env = append(target.Environment(os.Environ()), "BACKSCRATCHER_CODE_SERVER_REMOTE_DNS=1")
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("Node reinjection: %v\n%s", err, out)
		}
	}
	dir := filepath.Dir(target.Socket)
	bridge.Close()
	target.Close()
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatalf("session directory remains: %v", err)
	}
	if prebuilt != "" {
		if _, err := os.Stat(prebuilt); err != nil {
			t.Fatalf("prebuilt original removed: %v", err)
		}
	}
}

func TestEnvironment(t *testing.T) {
	target := Target{Library: "/private/adapter.so", Socket: "/private/dns.sock"}
	got := strings.Join(target.Environment([]string{"X=1", "LD_PRELOAD=/existing.so", "BACKSCRATCHER_DNS_SOCKET=old", "BACKSCRATCHER_DNS_LIBRARY=old"}), "\n")
	if got != "X=1\nLD_PRELOAD=/private/adapter.so /existing.so\nBACKSCRATCHER_DNS_SOCKET=/private/dns.sock\nBACKSCRATCHER_DNS_LIBRARY=/private/adapter.so" {
		t.Fatal(got)
	}
}

// Names that only the target knows, from a line of its /etc/hosts. CI adds the line to the build
// container and the runner before the adapter tests; elsewhere the fallback test is skipped without it.
const (
	fallbackAddress = "198.51.100.7"
	fallbackName    = "backscratcher-fallback.test" // the bridge answers: no such name
	fallbackSlow    = "backscratcher-slow.test"     // the bridge times out
	fallbackShadow  = "backscratcher-shadow.test"   // the bridge resolves it to 192.0.2.1
)

func hostsHasFallbackNames() bool {
	f, err := os.Open("/etc/hosts")
	if err != nil {
		return false
	}
	defer f.Close()
	names := map[string]bool{}
	for sc := bufio.NewScanner(f); sc.Scan(); {
		fields := strings.Fields(strings.SplitN(sc.Text(), "#", 2)[0])
		if len(fields) > 1 && fields[0] == fallbackAddress {
			for _, n := range fields[1:] {
				names[n] = true
			}
		}
	}
	return names[fallbackName] && names[fallbackSlow] && names[fallbackShadow]
}

// fallbackResolver is the bridge's network: it knows only the shadow name, and never answers for the slow one.
type fallbackResolver struct{}

func (fallbackResolver) LookupIP(ctx context.Context, _, host string) ([]net.IP, error) {
	switch host {
	case fallbackShadow:
		return []net.IP{net.ParseIP("192.0.2.1")}, nil
	case fallbackSlow:
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return nil, &net.DNSError{IsNotFound: true}
}
func (fallbackResolver) LookupCNAME(context.Context, string) (string, error) {
	return "", errors.New("no CNAME")
}

// With --remote-dns-fallback the adapter asks the target's own getaddrinfo only for a name the bridge
// answers as not found; a timeout stays EAI_AGAIN and the bridge's answer wins over /etc/hosts.
// Without it, or with BACKSCRATCHER_DNS_FALLBACK set by the caller alone, the name is EAI_NONAME.
func TestHookFallback(t *testing.T) {
	prebuilt := adapterUnderTest(t)
	if !hostsHasFallbackNames() {
		line := fallbackAddress + " " + fallbackName + " " + fallbackSlow + " " + fallbackShadow
		if os.Getenv("BACKSCRATCHER_TEST_DNS_HOSTS") != "" {
			t.Fatalf("/etc/hosts lacks %q", line)
		}
		t.Skipf("add %q to /etc/hosts to test the fallback", line)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	on, err := NewTarget(ctx, TargetOptions{Library: prebuilt, Fallback: true})
	if err != nil {
		t.Fatal(err)
	}
	defer on.Close()
	off, err := NewTarget(ctx, TargetOptions{Library: on.Library})
	if err != nil {
		t.Fatal(err)
	}
	defer off.Close()
	connect(t, on, fallbackResolver{})
	connect(t, off, fallbackResolver{})
	run := func(target *Target, code string, env ...string) string {
		t.Helper()
		cmd := exec.CommandContext(ctx, "python3", "-c", "import socket\n"+code)
		cmd.Env = target.Environment(append(os.Environ(), env...))
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		if out, err := cmd.Output(); err != nil {
			t.Fatalf("%v\n%s%s", err, out, stderr.Bytes())
		}
		return stderr.String()
	}
	trace := run(on, `
def addrs(name, family=0): return {a[4][0] for a in socket.getaddrinfo(name, 443, family, socket.SOCK_STREAM)}
assert addrs('`+fallbackName+`') == {'`+fallbackAddress+`'}, addrs('`+fallbackName+`')
assert addrs('`+fallbackName+`', socket.AF_INET) == {'`+fallbackAddress+`'}
assert addrs('`+fallbackShadow+`') == {'192.0.2.1'}, addrs('`+fallbackShadow+`')
try: socket.getaddrinfo('`+fallbackSlow+`', 443)
except socket.gaierror as e: assert e.errno == socket.EAI_AGAIN, e
else: raise AssertionError('timeout fell back')`, "BACKSCRATCHER_DNS_TRACE=1")
	if !strings.Contains(trace, "backscratcher-dns: fallback getaddrinfo "+fallbackName+" ") ||
		strings.Contains(trace, "fallback getaddrinfo "+fallbackSlow) || strings.Contains(trace, "fallback getaddrinfo "+fallbackShadow) {
		t.Fatalf("trace:\n%s", trace)
	}
	// The caller's own BACKSCRATCHER_DNS_FALLBACK is replaced, so it cannot enable the fallback.
	run(off, `
try: socket.getaddrinfo('`+fallbackName+`', 443)
except socket.gaierror as e: assert e.errno == socket.EAI_NONAME, e
else: raise AssertionError('fell back without --remote-dns-fallback')`, "BACKSCRATCHER_DNS_FALLBACK=1")
}

func TestFallbackEnvironment(t *testing.T) {
	base := []string{"X=1", "BACKSCRATCHER_DNS_FALLBACK=0"}
	on := Target{Library: "/private/adapter.so", Socket: "/private/dns.sock", Fallback: true}
	if got := strings.Join(on.Environment(base), "\n"); got != "X=1\nLD_PRELOAD=/private/adapter.so\nBACKSCRATCHER_DNS_SOCKET=/private/dns.sock\nBACKSCRATCHER_DNS_LIBRARY=/private/adapter.so\nBACKSCRATCHER_DNS_FALLBACK=1" {
		t.Fatal(got)
	}
	off := Target{Library: "/private/adapter.so", Socket: "/private/dns.sock"}
	if got := strings.Join(off.Environment([]string{"X=1", "BACKSCRATCHER_DNS_FALLBACK=1"}), "\n"); strings.Contains(got, "BACKSCRATCHER_DNS_FALLBACK") {
		t.Fatal(got)
	}
}

func TestFallbackOnlyOnLinux(t *testing.T) {
	if runtime.GOOS == "linux" {
		t.Skip("the fallback is supported here")
	}
	target, err := NewTarget(context.Background(), TargetOptions{Listen: "127.0.0.1:0", Fallback: true})
	if err == nil {
		target.Close()
		t.Fatal("accepted --remote-dns-fallback")
	}
	if !strings.Contains(err.Error(), "--remote-dns-fallback") {
		t.Fatal(err)
	}
}
