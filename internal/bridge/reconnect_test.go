package bridge

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	xfer "github.com/hondarer/backscratcher-mcp/internal/transfer"
	"github.com/hondarer/backscratcher-mcp/internal/version"
)

// sysInfoWorks reports whether a call to the target succeeds.
func sysInfoWorks(cs *mcp.ClientSession) bool {
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "sys_get_info"})
	return err == nil && !res.IsError
}

// callError returns the error text of a call of sys_get_info, or "" when it works.
func callError(cs *mcp.ClientSession) string {
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "sys_get_info"})
	switch {
	case err != nil:
		return err.Error()
	case res.IsError:
		return testutil.Text(res)
	}
	return ""
}

func TestReconnectRestoresTheConnection(t *testing.T) {
	waits := fastReconnect(t)
	f := newCutTarget(t)
	al, base := openTestAudit(t, "r")
	var states []bool
	var smu sync.Mutex
	var messages []string
	var mmu sync.Mutex
	cs, r := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute, Audit: al},
		Local{Reconnecting: func(b bool, _ string) { smu.Lock(); states = append(states, b); smu.Unlock() }},
		&mcp.ClientOptions{LoggingMessageHandler: func(_ context.Context, req *mcp.LoggingMessageRequest) {
			mmu.Lock()
			messages = append(messages, string(req.Params.Level)+": "+req.Params.Data.(string))
			mmu.Unlock()
		}})
	if err := cs.SetLoggingLevel(context.Background(), &mcp.SetLoggingLevelParams{Level: "warning"}); err != nil {
		t.Fatal(err)
	}
	if !sysInfoWorks(cs) {
		t.Fatal("the first call failed")
	}
	tools := testutil.ToolNames(t, cs)

	release := f.holdDials()
	f.cut()
	// Calls during the reconnect fail at once with the reconnecting error, and the list stays.
	var msg string
	waitUntil(t, "calls report the reconnect", func() bool { msg = callError(cs); return strings.Contains(msg, "target disconnected; reconnecting") })
	_, before := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: "sys_get_info"})
	_, after := r.rc.after(t.Context(), &mcp.CallToolParams{Name: "sys_get_info"}, nil, mcp.ErrConnectionClosed)
	if failure.Cause(before) != (failure.Info{Code: failure.Reconnecting, Retry: "yes"}) || failure.Cause(after) != failure.Uncertain(failure.Reconnecting) {
		t.Errorf("before %v %v after %v", before, failure.Cause(before), failure.Cause(after))
	}
	// Transfers do not go through callTool, and are refused in the same way.
	for _, name := range []string{"transfer_push", "transfer_pull"} {
		res, err := cs.CallTool(t.Context(), &mcp.CallToolParams{Name: name, Arguments: map[string]any{"local_path": t.TempDir(), "remote_path": t.TempDir()}})
		if err != nil || !res.IsError || failure.Result(res) != failure.Temporary(failure.Reconnecting) {
			t.Errorf("%s while reconnecting: %+v %v", name, res, err)
		}
	}
	if got := testutil.ToolNames(t, cs); !slices.Equal(got, tools) {
		t.Errorf("tool list while reconnecting differs: %v", got)
	}
	if _, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: "backscratcher://help/transfer"}); err == nil || !strings.Contains(err.Error(), "reconnecting") {
		t.Errorf("resource read while reconnecting: %v", err)
	}
	release()
	waitUntil(t, "calls work again", func() bool { return sysInfoWorks(cs) })
	if f.connections() != 2 {
		t.Errorf("%d connections", f.connections())
	}
	smu.Lock()
	if !slices.Equal(states, []bool{true, false}) {
		t.Errorf("reconnecting states = %v", states)
	}
	smu.Unlock()
	if len(*waits) == 0 || (*waits)[0] != time.Second {
		t.Errorf("waits = %v", *waits)
	}
	mmu.Lock()
	joined := strings.Join(messages, "\n")
	mmu.Unlock()
	waitUntil(t, "the client is told", func() bool {
		mmu.Lock()
		defer mmu.Unlock()
		joined = strings.Join(messages, "\n")
		return strings.Contains(joined, "reconnected to the target")
	})
	if !strings.Contains(joined, "warning: ") || !strings.Contains(joined, "reconnecting for up to 1m0s") {
		t.Errorf("notifications = %q", joined)
	}

	// Transfers use the new connection.
	src := t.TempDir() + "/a.txt"
	writeFile(t, src, "hello")
	out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": t.TempDir() + "/r.txt"})
	if out.Transferred != 1 {
		t.Errorf("transfer after reconnect: %+v", out)
	}

	r.Close()
	rs := auditRecords(t, base)
	var disconnect, reconnect map[string]any
	for _, rec := range rs {
		switch rec["operation"] {
		case "disconnect":
			if rec["error"] != nil {
				disconnect = rec
			}
		case "reconnect":
			reconnect = rec
		}
	}
	if disconnect == nil || disconnect["result"].(map[string]any)["reason"] != "lost" {
		t.Errorf("no record of the loss in %v", rs)
	}
	if reconnect == nil || reconnect["is_error"] != false || reconnect["args"].(map[string]any)["attempts"] == nil {
		t.Fatalf("no record of the reconnect in %v", rs)
	}
	reapplied := reconnect["result"].(map[string]any)["reapplied"].([]any)
	if reapplied[0] != "version" || reapplied[1] != "tools" {
		t.Errorf("reapplied = %v", reapplied)
	}
	if n := len(findOps(rs, "connect")); n != 1 {
		t.Errorf("connect recorded %d times", n)
	}
}

func writeFile(t *testing.T, path, data string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

// The waits double from one second up to 30 seconds, and a failed first connection is not retried.
func TestReconnectBackoff(t *testing.T) {
	waits := fastReconnect(t)
	f := newCutTarget(t)
	cs, _ := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Hour}, Local{}, nil)
	f.failDials.Store(8)
	f.cut()
	waitUntil(t, "calls work again", func() bool { return sysInfoWorks(cs) })
	want := []time.Duration{1, 2, 4, 8, 16, 30, 30, 30, 30}
	for i := range want {
		want[i] *= time.Second
	}
	if !slices.Equal(*waits, want) {
		t.Errorf("waits = %v, want %v", *waits, want)
	}
}

func TestReconnectFirstConnectionIsNotRetried(t *testing.T) {
	fastReconnect(t)
	f := newCutTarget(t)
	f.failDials.Store(1)
	_, err := Open(context.Background(), Options{Reconnect: true, ReconnectTimeout: time.Minute, Redial: f.Redial}, f.Redial(), Local{})
	if err == nil || !strings.Contains(err.Error(), "connection refused") {
		t.Fatalf("Open: %v", err)
	}
	if f.dials.Load() != 1 {
		t.Errorf("%d dials", f.dials.Load())
	}
}

// After --reconnect-timeout the relay ends with the error that makes the exit status 4.
func TestReconnectTimeout(t *testing.T) {
	fastReconnect(t)
	f := newCutTarget(t)
	al, base := openTestAudit(t, "")
	_, r := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: 200 * time.Millisecond, Audit: al}, Local{}, nil)
	f.failDials.Store(1 << 20)
	start := time.Now()
	f.cut()
	done := make(chan error, 1)
	go func() { done <- r.Wait() }()
	select {
	case err := <-done:
		if !errors.Is(err, ErrDisconnected) || !strings.Contains(err.Error(), "--reconnect-timeout") {
			t.Errorf("Wait = %v", err)
		}
		if d := time.Since(start); d < 150*time.Millisecond || d > 5*time.Second {
			t.Errorf("gave up after %v", d)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("reconnecting did not stop")
	}
	r.Close()
	recs := findOps(auditRecords(t, base), "reconnect")
	if len(recs) != 1 || recs[0]["is_error"] != true {
		t.Errorf("reconnect records = %v", recs)
	}
}

// Without --reconnect a lost connection ends the relay as before, and calls fail without the
// reconnecting message.
func TestNoReconnectKeepsTheOldBehavior(t *testing.T) {
	f := newCutTarget(t)
	cs, r := startRelay(t, f, Options{}, Local{}, nil)
	f.cut()
	done := make(chan error, 1)
	go func() { done <- r.Wait() }()
	select {
	case err := <-done:
		if !errors.Is(err, ErrDisconnected) {
			t.Errorf("Wait = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the relay did not end")
	}
	if msg := callError(cs); msg == "" || strings.Contains(msg, "reconnecting") {
		t.Errorf("call error = %q", msg)
	}
	if f.dials.Load() != 1 {
		t.Errorf("%d dials", f.dials.Load())
	}
}

// A target of another version, or with other tools, ends the reconnect.
func TestReconnectChecksVersionAndTools(t *testing.T) {
	for _, tc := range []struct {
		name  string
		tweak func(conn int, cfg *config.Config)
		want  string
	}{
		{"tools", func(conn int, cfg *config.Config) {
			if conn > 0 {
				cfg.Policy = policy.Options{Tools: "all,-exec_run"}
			}
		}, "tool list changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fastReconnect(t)
			f := newCutTarget(t)
			f.tweak = tc.tweak
			_, r := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute}, Local{}, nil)
			f.cut()
			done := make(chan error, 1)
			go func() { done <- r.Wait() }()
			select {
			case err := <-done:
				if !errors.Is(err, ErrDisconnected) || !strings.Contains(err.Error(), tc.want) {
					t.Errorf("Wait = %v", err)
				}
			case <-time.After(10 * time.Second):
				t.Fatal("the relay did not end")
			}
			if f.connections() != 2 {
				t.Errorf("%d connections (a refused target is not tried again)", f.connections())
			}
		})
	}
}

// A target that reports another version than the one before the loss ends the reconnect.
func TestReconnectVersionMismatch(t *testing.T) {
	fastReconnect(t)
	f := newCutTarget(t)
	_, r := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute}, Local{}, nil)
	r.rc.mu.Lock()
	r.rc.version = "0.0.0-before"
	r.rc.mu.Unlock()
	f.cut()
	done := make(chan error, 1)
	go func() { done <- r.Wait() }()
	select {
	case err := <-done:
		if !errors.Is(err, ErrDisconnected) || !strings.Contains(err.Error(), "now runs version "+version.Version) {
			t.Errorf("Wait = %v", err)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("the relay did not end")
	}
}

// The last successful env_init is called again with the same arguments, and an env_clear cancels it.
func TestReconnectReappliesEnvInit(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses a POSIX shell command")
	}
	fastReconnect(t)
	f := newCutTarget(t)
	cs, _ := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute}, Local{}, nil)
	out := testutil.Call[struct {
		Applied bool   `json:"applied"`
		Reason  string `json:"reason"`
		Stderr  string `json:"stderr"`
	}](t, cs, "env_init", map[string]any{"command": "export BS_RECONNECT_TEST=kept", "shell": "sh"})
	if !out.Applied {
		t.Fatalf("env_init: %+v", out)
	}
	read := func() string {
		return strings.TrimSpace(testutil.Call[struct {
			Stdout string `json:"stdout"`
		}](t, cs, "exec_run", map[string]any{"command": "printf %s \"$BS_RECONNECT_TEST\"", "shell": "sh"}).Stdout)
	}
	if read() != "kept" {
		t.Fatal("env_init has no effect")
	}
	f.cut()
	waitUntil(t, "calls work again", func() bool { return sysInfoWorks(cs) })
	if got := read(); got != "kept" {
		t.Errorf("after the reconnect BS_RECONNECT_TEST = %q", got)
	}
	testutil.Call[map[string]any](t, cs, "env_clear", nil)
	f.cut()
	waitUntil(t, "calls work again", func() bool { return f.connections() == 3 && sysInfoWorks(cs) })
	if got := read(); got != "" {
		t.Errorf("after env_clear and a reconnect BS_RECONNECT_TEST = %q", got)
	}
}

// A job that is not found after a reconnect is said to be possibly gone with the connection.
func TestReconnectJobNotFoundHint(t *testing.T) {
	fastReconnect(t)
	f := newCutTarget(t)
	cs, _ := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute}, Local{}, nil)
	missing := func() string {
		return testutil.CallErr(t, cs, "job_read", map[string]any{"id": "j-none"})
	}
	if msg := missing(); !strings.Contains(msg, "not found") || strings.Contains(msg, "reconnect") {
		t.Fatalf("before the reconnect: %q", msg)
	}
	f.cut()
	waitUntil(t, "calls work again", func() bool { return sysInfoWorks(cs) })
	if msg := missing(); !strings.Contains(msg, "not found") || !strings.Contains(msg, "connection to the target was lost") {
		t.Errorf("after the reconnect: %q", msg)
	}
}

func TestReconnectReattachesForwards(t *testing.T) {
	fastReconnect(t)
	echo, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer echo.Close()
	go func() {
		for {
			c, err := echo.Accept()
			if err != nil {
				return
			}
			go func() { defer c.Close(); io.Copy(c, c) }()
		}
	}()
	echoPort := echo.Addr().(*net.TCPAddr).Port
	ping := func(port int) error {
		c, err := net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", strconv.Itoa(port)), time.Second)
		if err != nil {
			return err
		}
		defer c.Close()
		c.SetDeadline(time.Now().Add(5 * time.Second))
		if _, err := c.Write([]byte("ping")); err != nil {
			return err
		}
		b := make([]byte, 4)
		if _, err := io.ReadFull(c, b); err != nil || string(b) != "ping" {
			return errors.New("no echo")
		}
		return nil
	}

	f := newCutTarget(t)
	f.local, f.remote = true, true
	al, base := openTestAudit(t, "")
	opt := Options{Reconnect: true, ReconnectTimeout: time.Minute, Audit: al,
		ForwardLocalAllowHosts: []string{"127.0.0.1"}, ForwardRemoteAllowHosts: []string{"127.0.0.1"},
		Forwards: []forward.Spec{
			{Direction: forward.Local, Bind: "127.0.0.1", Host: "127.0.0.1", HostPort: echoPort},
			{Direction: forward.Remote, Bind: "127.0.0.1", Host: "127.0.0.1", HostPort: echoPort},
		}}
	cs, r := startRelay(t, f, opt, Local{}, nil)
	fromTool := testutil.Call[forward.Info](t, cs, "forward_open", map[string]any{"direction": "remote", "host": "127.0.0.1", "port": echoPort})
	status := testutil.Call[forward.Status](t, cs, "forward_status", nil)
	ports := map[uint64]int{}
	var localPort int
	for _, fw := range status.Forwards {
		ports[fw.ForwardID] = fw.ListenPort
		if fw.Direction == forward.Local {
			localPort = fw.ListenPort
		}
	}
	for id, p := range ports {
		if err := ping(p); err != nil {
			t.Fatalf("forward %d before the cut: %v", id, err)
		}
	}

	f.cut()
	waitUntil(t, "calls work again", func() bool { return sysInfoWorks(cs) })
	// The local listener was kept; every remote forward listens on the target again at its port.
	for id, p := range ports {
		waitUntil(t, "forward "+strconv.FormatUint(id, 10)+" works again", func() bool { return ping(p) == nil })
	}
	status = testutil.Call[forward.Status](t, cs, "forward_status", nil)
	if status.State != "ready" || len(status.Forwards) != 3 {
		t.Errorf("status = %+v", status)
	}
	for _, fw := range status.Forwards {
		if fw.ListenPort != ports[fw.ForwardID] {
			t.Errorf("forward %d moved from port %d to %d", fw.ForwardID, ports[fw.ForwardID], fw.ListenPort)
		}
	}
	_ = localPort

	// A remote forward that cannot listen again is recorded and skipped, and the session goes on.
	release := f.holdDials()
	f.cut()
	busy, err := net.Listen("tcp4", net.JoinHostPort("127.0.0.1", strconv.Itoa(ports[fromTool.ForwardID])))
	if err != nil {
		t.Skipf("the freed port cannot be taken: %v", err)
	}
	defer busy.Close()
	release()
	waitUntil(t, "calls work again", func() bool { return sysInfoWorks(cs) })
	r.Close()
	skipped := findOps(auditRecords(t, base), "forward_relisten")
	if len(skipped) == 0 || skipped[0]["is_error"] != true {
		t.Errorf("no record of the skipped forward: %v", skipped)
	}
}

func TestReconnectReattachesProxyAndDNS(t *testing.T) {
	fastReconnect(t)
	f := newCutTarget(t)
	f.proxy, f.dns = true, true
	cs, _ := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute, RemoteDNS: true, Proxy: true,
		ProxyAllowHosts: []string{"allowed.example:443"}, ProxyAllowRuleUpdates: true}, Local{}, nil)
	status := testutil.Call[clientproxy.Status](t, cs, "proxy_status", nil)
	rules := testutil.Call[clientproxy.Rules](t, cs, "proxy_rules_update", map[string]any{"expected_revision": status.Revision, "allow_hosts": []string{"later.example:443"}, "deny_hosts": []string{}})

	f.cut()
	waitUntil(t, "calls work again", func() bool { return sysInfoWorks(cs) })
	status = testutil.Call[clientproxy.Status](t, cs, "proxy_status", nil)
	if status.State != "ready" || status.Revision != rules.Revision || len(status.AllowHosts) != 1 || status.AllowHosts[0] != "later.example:443" {
		t.Errorf("proxy_status after the reconnect: %+v", status)
	}
	// A request through the new target's proxy reaches this side over the new connection and is denied by the rules.
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "net_request_http", Arguments: map[string]any{"url": "http://denied.example", "proxy": f.currentProxy().URL}})
	if err != nil || res.IsError {
		t.Fatalf("request: %v %v", err, res)
	}
	status = testutil.Call[clientproxy.Status](t, cs, "proxy_status", nil)
	if len(status.Events) == 0 || status.Events[0].Result != "denied" {
		t.Errorf("no denial through the new connection: %+v", status.Events)
	}
	dns := testutil.Call[remotedns.Status](t, cs, "dns_status", nil)
	if dns.State != "ready" {
		t.Errorf("dns_status after the reconnect: %+v", dns)
	}
}

func TestReconnectStaleJob(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses cat")
	}
	fastReconnect(t)
	f := newCutTarget(t)
	cs, _ := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute}, Local{}, nil)
	start := func() string {
		return testutil.Call[struct{ ID string }](t, cs, "job_start", map[string]any{"argv": []string{"cat"}, "stdin_open": true}).ID
	}
	old := start()
	f.cut()
	waitUntil(t, "new target", func() bool { return f.connections() == 2 && sysInfoWorks(cs) })
	id := start()
	if old == id || len(id) != 38 {
		t.Fatalf("ids %q, %q", old, id)
	}
	for _, tool := range []string{"job_read", "job_write", "job_stop"} {
		args := map[string]any{"id": old}
		if tool == "job_write" {
			args["input"] = "stale"
		}
		if msg := testutil.CallErr(t, cs, tool, args); !strings.Contains(msg, "not found") {
			t.Fatal(msg)
		}
	}
	testutil.Call[any](t, cs, "job_write", map[string]any{"id": id, "input": "new\n"})
	got := testutil.Call[struct{ Output string }](t, cs, "job_read", map[string]any{"id": id, "wait_sec": 3, "until": "new"})
	if got.Output != "new\n" {
		t.Fatal(got)
	}
	testutil.Call[any](t, cs, "job_stop", map[string]any{"id": id})
}

func TestReconnectUnapplied(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses sh")
	}
	fastReconnect(t)
	f := newCutTarget(t)
	al, base := openTestAudit(t, "recovery")
	state := make(chan string, 1)
	cs, _ := startRelay(t, f, Options{Reconnect: true, ReconnectTimeout: time.Minute, Audit: al}, Local{Reconnecting: func(b bool, s string) {
		if !b {
			state <- s
		}
	}}, nil)
	dir := t.TempDir()
	args := map[string]any{"cwd": dir, "shell": "sh", "command": "test ! -e fail && export BS_TEST=kept"}
	if !testutil.Call[struct{ Applied bool }](t, cs, "env_init", args).Applied {
		t.Fatal("initial setup")
	}
	if err := os.WriteFile(dir+"/fail", nil, 0600); err != nil {
		t.Fatal(err)
	}
	f.cut()
	select {
	case v := <-state:
		if v != "failed" {
			t.Fatal(v)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("no recovery")
	}
	waitUntil(t, "audit", func() bool { return len(findOps(auditRecords(t, base), "reconnect")) > 0 })
	for _, record := range auditRecords(t, base) {
		if record["operation"] == "reconnect" {
			result := record["result"].(map[string]any)
			if result["environment_recovery"] != "failed" || result["environment_recovery_reason"] != "exit code 1" || slices.Contains(result["reapplied"].([]any), any("env_init")) {
				t.Fatal(result)
			}
		}
	}
	if err := os.Remove(dir + "/fail"); err != nil {
		t.Fatal(err)
	}
	if !testutil.Call[struct{ Applied bool }](t, cs, "env_init", args).Applied {
		t.Fatal("manual recovery failed")
	}
	if !sysInfoWorks(cs) {
		t.Fatal("lost connection")
	}
}

func TestEnvApplied(t *testing.T) {
	for _, r := range []*mcp.CallToolResult{nil, {}, {StructuredContent: map[string]any{"applied": "true"}}, {StructuredContent: map[string]any{"applied": true}, IsError: true}} {
		if envApplied(r) {
			t.Fatal(r)
		}
	}
}

// A transfer that loses the connection may have written on the target, so it is not safe to repeat.
func TestTransferLosesConnection(t *testing.T) {
	r := &Relay{rc: &reconnector{}}
	tr := &transfer{reconnector: func() *reconnector { return r.rc }}
	call := func(cause error) failure.Info {
		_, _, err := tr.audited("transfer_push", func(context.Context, *mcp.CallToolRequest, TransferInput) (*mcp.CallToolResult, TransferOutput, error) {
			return nil, TransferOutput{}, cause
		})(t.Context(), nil, TransferInput{})
		return failure.Cause(err)
	}
	lost := &xfer.ConnError{Err: failure.Uncertain(failure.Disconnected).Wrap(io.EOF)}
	if got := call(lost); got != failure.Uncertain(failure.Reconnecting) {
		t.Errorf("lost: %+v", got)
	}
	if got := call(failure.Errorf(failure.Denied, "policy")); got != failure.Reject(failure.Denied) {
		t.Errorf("refused: %+v", got)
	}
	r.rc = nil
	if got := call(lost); got != failure.Uncertain(failure.Disconnected) {
		t.Errorf("without --reconnect: %+v", got)
	}
}

func TestEnvFailure(t *testing.T) {
	result := func(m map[string]any) *mcp.CallToolResult { return &mcp.CallToolResult{StructuredContent: m} }
	refused := &mcp.CallToolResult{IsError: true, Meta: mcp.Meta{failure.Key: map[string]any{"code": failure.Denied, "retry": "no"}}, Content: []mcp.Content{&mcp.TextContent{Text: "secret-value"}}}
	for _, tt := range []struct {
		res  *mcp.CallToolResult
		err  error
		want string
	}{
		{nil, context.DeadlineExceeded, failure.Timeout},
		{nil, nil, failure.Unknown},
		{refused, nil, failure.Denied},
		{result(map[string]any{"reason": "exit_code", "exit_code": 7.0, "stderr": "secret-value"}), nil, "exit code 7"},
		{result(map[string]any{"reason": "exit_code", "exit_code": json.Number("7")}), nil, "exit code 7"},
		{result(map[string]any{"reason": "exit_code", "exit_code": "secret-value"}), nil, "not confirmed by the target"},
		{result(map[string]any{"reason": "timed_out", "exit_code": -1.0}), nil, "timed_out"},
		{result(map[string]any{"reason": "secret-value"}), nil, "not confirmed by the target"},
		{&mcp.CallToolResult{}, nil, "not confirmed by the target"},
	} {
		if got := envFailure(tt.res, tt.err); got != tt.want {
			t.Errorf("%+v %v: %q, want %q", tt.res, tt.err, got, tt.want)
		}
	}
}

// Options that Open refuses before it connects are recorded like a connection that fails.
func TestSetupFailureIsAudited(t *testing.T) {
	for name, opt := range map[string]Options{
		"proxy":    {ProxyAllowHosts: []string{"a.example"}},
		"transfer": {TransferAllowPaths: []string{""}},
	} {
		al, base := openTestAudit(t, name)
		opt.Audit = al
		if _, err := Open(t.Context(), opt, nil, Local{}); err == nil {
			t.Fatalf("%s: accepted", name)
		}
		if rs := findOps(auditRecords(t, base), "connect"); len(rs) != 1 || rs[0]["error"] == nil {
			t.Errorf("%s: %v", name, rs)
		}
		al.Close()
	}
}
