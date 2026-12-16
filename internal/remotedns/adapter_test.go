package remotedns

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestWithNetDNSCgo(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"", "netdns=cgo"},
		{"  ", "netdns=cgo"},
		{"http2debug=1", "http2debug=1,netdns=cgo"},
		{"netdns=go", "netdns=go"},
		{"a=1,netdns=go+2", "a=1,netdns=go+2"},
		{"netdnsx=1", "netdnsx=1,netdns=cgo"},
	} {
		if got := WithNetDNSCgo(tc.in); got != tc.want {
			t.Errorf("WithNetDNSCgo(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestGoDebugOnlyWithAdapter(t *testing.T) {
	base := []string{"A=1", "GODEBUG=x=1", "B=2"}
	if got := (&Target{}).GoDebug(base); strings.Join(got, " ") != strings.Join(base, " ") {
		t.Errorf("without the adapter: %q", got)
	}
	on := &Target{Library: "/lib/x.so"}
	if got := strings.Join(on.GoDebug(base), " "); got != "A=1 B=2 GODEBUG=x=1,netdns=cgo" {
		t.Errorf("with the adapter: %q", got)
	}
	if got := strings.Join(on.GoDebug([]string{"A=1"}), " "); got != "A=1 GODEBUG=netdns=cgo" {
		t.Errorf("no GODEBUG: %q", got)
	}
	if got := strings.Join(on.GoDebug([]string{"GODEBUG=netdns=go"}), " "); got != "GODEBUG=netdns=go" {
		t.Errorf("user netdns: %q", got)
	}
}

func TestRequireIsLinuxOnly(t *testing.T) {
	if runtime.GOOS == "linux" {
		t.Skip("--remote-dns-require applies on Linux")
	}
	if _, err := NewTarget(context.Background(), TargetOptions{Require: true, Listen: "127.0.0.1:0"}); err == nil || !strings.Contains(err.Error(), "--remote-dns-require") {
		t.Fatalf("err = %v", err)
	}
}

// A library that fails the check does not stop the target unless --remote-dns-require is set.
func TestAdapterUnavailableContinues(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the preload adapter is Linux only")
	}
	bad := filepath.Join(t.TempDir(), "bad.so")
	if err := os.WriteFile(bad, []byte("not an ELF library"), 0600); err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if tg, err := NewTarget(ctx, TargetOptions{Library: bad, Require: true}); err == nil {
		tg.Close()
		t.Fatal("--remote-dns-require accepted an unusable library")
	}

	// Without a listener nothing relays lookups: inactive, and no remote-dns environment variables.
	tg, err := NewTarget(ctx, TargetOptions{Library: bad})
	if err != nil {
		t.Fatal(err)
	}
	defer tg.Close()
	if tg.AdapterError == "" || !tg.Inactive || tg.Library != "" || tg.Socket != "" {
		t.Fatalf("target = %+v", tg)
	}
	if !strings.Contains(tg.Notice(), "not active") || !strings.Contains(tg.Notice(), "remote DNS library") {
		t.Errorf("notice = %q", tg.Notice())
	}
	env := []string{"A=1", "LD_PRELOAD=/x.so"}
	if got := tg.Environment(env); strings.Join(got, " ") != "A=1 LD_PRELOAD=/x.so" {
		t.Errorf("environment = %q", got)
	}
	if got := tg.GoDebug(env); len(got) != len(env) {
		t.Errorf("GODEBUG added without the adapter: %q", got)
	}

	// With a listener the DNS server still works, and dns_status carries the reason.
	lt, err := NewTarget(ctx, TargetOptions{Library: bad, Listen: "127.0.0.1:0"})
	if err != nil {
		t.Fatal(err)
	}
	defer lt.Close()
	if lt.AdapterError == "" || lt.Inactive || lt.Listen == "" {
		t.Fatalf("target = %+v", lt)
	}
	logFile := openAudit(t, lt)
	g := connect(t, lt, statusResolver{})
	st, err := g.Status(StatusInput{})
	if err != nil || !strings.Contains(st.Notice, "without the preload adapter") || !strings.Contains(st.Notice, "remote DNS library") {
		t.Fatalf("status = %+v, %v", st, err)
	}
	conn := dialUDP(t, lt.Listen)
	conn.Write(query(t, "ok.invalid.", dnsmessage.TypeA))
	if _, err := conn.Read(make([]byte, 512)); err != nil {
		t.Fatal(err)
	}
	if text := readAudit(t, logFile); !strings.Contains(text, `"msg":"remote_dns_adapter_unavailable"`) {
		t.Errorf("audit log lacks the adapter record: %s", text)
	}
}

// A host with musl and no glibc is refused before any compilation.
func TestMuslHost(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux only")
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "ld-musl-x.so.1"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	oldMusl, oldGlibc := muslLoaders, glibcLoaders
	muslLoaders, glibcLoaders = []string{filepath.Join(dir, "ld-musl-*.so.1")}, []string{filepath.Join(dir, "ld-linux-*")}
	t.Cleanup(func() { muslLoaders, glibcLoaders = oldMusl, oldGlibc })
	if _, err := prepare(context.Background(), t.TempDir(), ""); err != errMusl {
		t.Fatalf("err = %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "ld-linux-x.so.2"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := prepare(context.Background(), t.TempDir(), "/nonexistent.so"); err == nil || err == errMusl {
		t.Fatalf("with glibc present: %v", err)
	}
}

func dialUDP(t *testing.T, addr string) interface {
	Write([]byte) (int, error)
	Read([]byte) (int, error)
} {
	t.Helper()
	c, err := net.Dial("udp", addr)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	c.SetDeadline(time.Now().Add(5 * time.Second))
	return c
}

func readAudit(t *testing.T, logFile string) string {
	t.Helper()
	return testutil.ReadAuditLog(t, logFile)
}
