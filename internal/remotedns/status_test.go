package remotedns

import (
	"bufio"
	"context"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"golang.org/x/net/dns/dnsmessage"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// statusResolver resolves every name the way its prefix says.
type statusResolver struct{ block chan struct{} }

func (r statusResolver) LookupIP(ctx context.Context, network, host string) ([]net.IP, error) {
	switch {
	case strings.HasPrefix(host, "missing."):
		return nil, &net.DNSError{IsNotFound: true}
	case strings.HasPrefix(host, "slow."):
		return nil, &net.DNSError{IsTimeout: true}
	case strings.HasPrefix(host, "broken."):
		return nil, &net.DNSError{Err: "server misbehaving"}
	case strings.HasPrefix(host, "hold.") && r.block != nil:
		<-r.block
	}
	return []net.IP{net.ParseIP("192.0.2.1"), net.ParseIP("192.0.2.2")}, nil
}
func (statusResolver) LookupCNAME(context.Context, string) (string, error) { return "", nil }

type want struct{ name, family, result, reason string }

func checkEvents(t *testing.T, g *Gateway, wants ...want) []Event {
	t.Helper()
	st, err := g.Status(StatusInput{})
	if err != nil {
		t.Fatal(err)
	}
	if st.State != "ready" || len(st.Events) != len(wants) {
		t.Fatalf("state %q, %d events: %+v", st.State, len(st.Events), st.Events)
	}
	for i, w := range wants {
		e := st.Events[i]
		if e.Name != w.name || e.Family != w.family || e.Result != w.result || e.Reason != w.reason || e.Seq != uint64(i+1) || e.Time == "" {
			t.Errorf("event %d = %+v, want %+v", i, e, w)
		}
		if (e.Result == ResultResolved) != (e.Addresses != nil) || (e.Addresses != nil && *e.Addresses != 2) {
			t.Errorf("event %d addresses: %+v", i, e)
		}
	}
	return st.Events
}

func auditLines(t *testing.T, logFile string) []string {
	t.Helper()
	text := testutil.ReadAuditLog(t, logFile)
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if strings.Contains(l, `"msg":"remote_dns_lookup"`) {
			out = append(out, l)
		}
	}
	return out
}

func openAudit(t *testing.T, target *Target) string {
	t.Helper()
	logFile := filepath.Join(t.TempDir(), "audit.log")
	al, err := audit.Open(logFile)
	if err != nil {
		t.Fatal(err)
	}
	target.SetAudit(al)
	return logFile
}

func checkAudit(t *testing.T, lines []string, wants ...want) {
	t.Helper()
	if len(lines) != len(wants) {
		t.Fatalf("%d audit records, want %d: %q", len(lines), len(wants), lines)
	}
	for i, w := range wants {
		for _, part := range []string{`"name":"` + w.name + `"`, `"family":"` + w.family + `"`, `"result":"` + w.result + `"`, `"reason":"` + w.reason + `"`} {
			if !strings.Contains(lines[i], part) {
				t.Errorf("audit record %d lacks %s: %s", i, part, lines[i])
			}
		}
	}
}

// Every lookup through the DNS server reaches dns_status and the target's audit log with the fixed
// result and reason. The target sees only a failure, so a timeout on the bridge is a plain lookup
// failure in its audit log.
func TestStatusAndAuditThroughDNSServer(t *testing.T) {
	target := newTarget()
	target.ctx, target.cancel = context.WithCancel(context.Background())
	s, err := listenStub("127.0.0.1:0", target.ask)
	if err != nil {
		t.Fatal(err)
	}
	target.stub, target.Listen = s, s.addr
	t.Cleanup(target.Close)
	logFile := openAudit(t, target)
	g := connect(t, target, statusResolver{})
	uc, err := net.Dial("udp", target.Listen)
	if err != nil {
		t.Fatal(err)
	}
	defer uc.Close()
	for _, name := range []string{"ok.invalid.", "missing.invalid.", "slow.invalid.", "broken.invalid."} {
		uc.SetDeadline(time.Now().Add(5 * time.Second))
		uc.Write(query(t, name, dnsmessage.TypeA))
		if _, err := uc.Read(make([]byte, 512)); err != nil {
			t.Fatal(name, err)
		}
	}
	// A miss for one family is checked once more for any family before the name counts as missing.
	checkEvents(t, g,
		want{"ok.invalid", "ipv4", "resolved", "resolved"},
		want{"missing.invalid", "ipv4", "not_found", "name not found"},
		want{"missing.invalid", "any", "not_found", "name not found"},
		want{"slow.invalid", "ipv4", "failed", "lookup timeout"},
		want{"broken.invalid", "ipv4", "failed", "lookup failed"})
	checkAudit(t, auditLines(t, logFile),
		want{"ok.invalid", "ipv4", "resolved", "resolved"},
		want{"missing.invalid", "ipv4", "not_found", "name not found"},
		want{"missing.invalid", "any", "not_found", "name not found"},
		want{"slow.invalid", "ipv4", "failed", "lookup failed"},
		want{"broken.invalid", "ipv4", "failed", "lookup failed"})
}

// The preload adapter's Unix socket path records the same events. Its line carries the family digit.
func TestStatusAndAuditThroughPreloadSocket(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix socket")
	}
	dir, err := os.MkdirTemp("", "bsdns")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	target := newTarget()
	target.ctx, target.cancel = context.WithCancel(context.Background())
	target.limit = channel.NewLimiter(target.limited.Add)
	sock := filepath.Join(dir, "dns.sock")
	if target.listener, err = net.Listen("unix", sock); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(target.Close)
	logFile := openAudit(t, target)
	g := connect(t, target, statusResolver{})
	for _, tc := range []struct{ line, reply string }{
		{"6 ok.invalid", "OK "},
		{"0 missing.invalid", "ERR NONAME"},
		{"4 slow.invalid", "ERR AGAIN"},
		{"4 broken.invalid", "ERR AGAIN"},
	} {
		c, err := net.Dial("unix", sock)
		if err != nil {
			t.Fatal(err)
		}
		c.SetDeadline(time.Now().Add(5 * time.Second))
		c.Write([]byte(tc.line + "\n"))
		got, _ := bufio.NewReader(c).ReadString('\n')
		c.Close()
		if !strings.HasPrefix(got, tc.reply) {
			t.Fatalf("%q: %q", tc.line, got)
		}
	}
	checkEvents(t, g,
		want{"ok.invalid", "ipv6", "resolved", "resolved"},
		want{"missing.invalid", "any", "not_found", "name not found"},
		want{"slow.invalid", "ipv4", "failed", "lookup timeout"},
		want{"broken.invalid", "ipv4", "failed", "lookup failed"})
	checkAudit(t, auditLines(t, logFile),
		want{"ok.invalid", "ipv6", "resolved", "resolved"},
		want{"missing.invalid", "any", "not_found", "name not found"},
		want{"slow.invalid", "ipv4", "failed", "lookup failed"},
		want{"broken.invalid", "ipv4", "failed", "lookup failed"})
}

// A lookup that finds no stream left on the target is denied for the limit in its audit log, and a
// refusal reported to the bridge is a denied lookup in dns_status.
func TestStatusAndAuditLimit(t *testing.T) {
	target := newTarget()
	target.ctx, target.cancel = context.WithCancel(context.Background())
	t.Cleanup(target.Close)
	logFile := openAudit(t, target)
	block := make(chan struct{})
	g := connect(t, target, statusResolver{block: block})
	var wg sync.WaitGroup
	for range channel.MaxStreams {
		wg.Add(1)
		go func() { defer wg.Done(); target.ask(context.Background(), "0", "hold.invalid") }()
	}
	deadline := time.Now().Add(5 * time.Second)
	for target.conn.Active() < channel.MaxStreams && time.Now().Before(deadline) {
		time.Sleep(10 * time.Millisecond)
	}
	if _, err := target.ask(context.Background(), "4", "over.invalid"); err != channel.ErrLimit {
		t.Fatalf("lookup beyond the limit: %v", err)
	}
	close(block)
	wg.Wait()
	lines := auditLines(t, logFile)
	if len(lines) != channel.MaxStreams+1 {
		t.Fatalf("%d audit records", len(lines))
	}
	var denied int
	for _, l := range lines {
		if strings.Contains(l, `"result":"denied"`) {
			denied++
			checkAudit(t, []string{l}, want{"over.invalid", "ipv4", "denied", "connection limit reached"})
		}
	}
	if denied != 1 {
		t.Fatalf("%d denied records", denied)
	}
	g.report("limit", channel.SideBridge, channel.Frame{Kind: channel.KindDNS, Host: "refused.invalid"})
	g.report("limit", channel.SideTarget, channel.Frame{Kind: channel.KindForward, Host: "not-dns.invalid"})
	st, err := g.Status(StatusInput{AfterSeq: channel.MaxStreams, MaxEvents: 100})
	if err != nil || len(st.Events) != 1 {
		t.Fatalf("%+v %v", st, err)
	}
	if e := st.Events[0]; e.Name != "refused.invalid" || e.Result != "denied" || e.Reason != "connection limit reached" || e.Addresses != nil {
		t.Fatalf("%+v", e)
	}
}

// A request that is not a lookup of a valid name through port 53, or whose family is wrong, is
// denied as an invalid request.
func TestStatusInvalidRequest(t *testing.T) {
	var g Gateway
	a, b := net.Pipe()
	done := make(chan outcome, 1)
	go func() {
		defer b.Close()
		done <- serve(context.Background(), b, "example.invalid", fixedResolver{}, policy.HostRules{}, policy.HostRules{})
	}()
	a.SetDeadline(time.Now().Add(time.Second))
	a.Write([]byte("9\n"))
	bufio.NewReader(a).ReadString('\n')
	a.Close()
	o := <-done
	g.record("example.invalid", o, 0)
	g.record("bad name", outcome{result: ResultDenied, reason: ReasonInvalid}, 0)
	st, err := g.Status(StatusInput{})
	if err != nil || len(st.Events) != 2 || st.State != "disconnected" {
		t.Fatalf("%+v %v", st, err)
	}
	for _, e := range st.Events {
		if e.Result != "denied" || e.Reason != "invalid request" || e.Family != "" {
			t.Fatalf("%+v", e)
		}
	}
}
