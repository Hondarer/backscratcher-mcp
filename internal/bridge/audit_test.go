package bridge

import (
	"context"
	"errors"
	"flag"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// openTestAudit opens a local audit log in a new directory and returns it with its base path.
func openTestAudit(t *testing.T, session string) (*audit.Logger, string) {
	t.Helper()
	base := filepath.Join(t.TempDir(), "bridge-audit.log")
	al, err := audit.OpenLocal(base, 0, "session", session, "target", "hop1 /opt/bs/backscratcher")
	if err != nil {
		t.Fatal(err)
	}
	return al, base
}

// auditRecords returns the records of the daily files of base.
func auditRecords(t *testing.T, base string) []map[string]any {
	t.Helper()
	return testutil.ParseAuditLog(t, testutil.ReadAuditLog(t, base))
}

// findOps returns the records of operation op.
func findOps(records []map[string]any, op string) []map[string]any {
	var out []map[string]any
	for _, r := range records {
		if r["operation"] == op {
			out = append(out, r)
		}
	}
	return out
}

func TestAuditLocalOperations(t *testing.T) {
	al, base := openTestAudit(t, "work")
	// The log is read after the bridge has stopped (cleanups run last in first out).
	t.Cleanup(func() {
		records := auditRecords(t, base)
		for _, op := range []string{"connect", "transfer_push", "disconnect"} {
			if len(findOps(records, op)) != 1 {
				t.Errorf("operation %s recorded %d times in %v", op, len(findOps(records, op)), records)
			}
		}
		if c := findOps(records, "connect"); len(c) == 1 {
			if c[0]["session"] != "work" || c[0]["target"] != "hop1 /opt/bs/backscratcher" || c[0]["session_id"] == "" || c[0]["time"] == nil {
				t.Errorf("connect record = %v", c[0])
			}
		}
		if p := findOps(records, "transfer_push"); len(p) == 1 {
			args, _ := p[0]["args"].(map[string]any)
			res, _ := p[0]["result"].(map[string]any)
			if args["local_path"] == nil || res["transferred"] != float64(1) || p[0]["is_error"] != false || p[0]["duration_ms"] == nil {
				t.Errorf("transfer_push record = %v", p[0])
			}
			if strings.Contains(args["remote_path"].(string), "hunter2") || !strings.Contains(args["remote_path"].(string), "[REDACTED]") {
				t.Errorf("a secret in the arguments was not masked: %v", args)
			}
		}
		// A call that is only relayed is recorded by the target, not here.
		for _, r := range records {
			if op, _ := r["operation"].(string); op == "sys_get_info" || op == "fs_read" || r["tool"] != nil {
				t.Errorf("relayed call recorded: %v", r)
			}
		}
	})
	pol, err := policy.New(policy.Options{Redact: true}, nil)
	if err != nil {
		t.Fatal(err)
	}
	al.SetMask(pol.RedactString)
	cs := connectBridge(t, policy.Options{}, Options{Audit: al}, nil)
	testutil.Call[map[string]any](t, cs, "sys_get_info", nil)
	src := filepath.Join(t.TempDir(), "a.txt")
	if err := os.WriteFile(src, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	dest := filepath.Join(t.TempDir(), "password=hunter2")
	testutil.Call[map[string]any](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": dest})
}

func TestAuditFailedTransfer(t *testing.T) {
	al, base := openTestAudit(t, "")
	t.Cleanup(func() {
		p := findOps(auditRecords(t, base), "transfer_pull")
		if len(p) != 1 || p[0]["is_error"] != true || p[0]["error"] == nil {
			t.Errorf("failed pull record = %v", p)
		}
	})
	cs := connectBridge(t, policy.Options{}, Options{Audit: al}, nil)
	testutil.CallErr(t, cs, "transfer_pull", map[string]any{"local_path": filepath.Join(t.TempDir(), "x"), "remote_path": filepath.Join(t.TempDir(), "missing")})
}

func TestAuditProxyRulesUpdate(t *testing.T) {
	al, base := openTestAudit(t, "")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	g, err := clientproxy.NewGateway([]string{"initial.example:443"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := mcp.NewServer(&mcp.Implementation{Name: "t"}, nil)
	registerProxyTools(srv, g, true, al)
	cs := testutil.Connect(t, srv, nil)
	testutil.Call[clientproxy.Rules](t, cs, "proxy_rules_update", map[string]any{"expected_revision": 1, "allow_hosts": []string{"*.example.com:443"}, "deny_hosts": []string{}})
	if res, err := cs.CallTool(ctx, &mcp.CallToolParams{Name: "proxy_rules_update", Arguments: map[string]any{"expected_revision": 1, "allow_hosts": []string{}, "deny_hosts": []string{}}}); err != nil || !res.IsError {
		t.Fatalf("stale update: %v %v", res, err)
	}
	rs := findOps(auditRecords(t, base), "proxy_rules_update")
	if len(rs) != 2 || rs[0]["is_error"] != false || rs[1]["is_error"] != true {
		t.Fatalf("records = %v", rs)
	}
	if args := rs[0]["args"].(map[string]any); args["allow_hosts"].([]any)[0] != "*.example.com:443" {
		t.Errorf("args = %v", args)
	}
	if rs[0]["result"].(map[string]any)["rules_revision"] != float64(2) {
		t.Errorf("result = %v", rs[0]["result"])
	}
}

func TestAuditForwardsAndDNS(t *testing.T) {
	al, base := openTestAudit(t, "")
	opt := Options{Audit: al, RemoteDNS: true, ForwardLocalAllowHosts: []string{"127.0.0.1"},
		Forwards: []forward.Spec{{Direction: forward.Local, Bind: "127.0.0.1", Host: "127.0.0.1", HostPort: 9}}}
	cs, err := connectForward(t, true, false, opt)
	if err != nil {
		t.Fatal(err)
	}
	info := testutil.Call[forward.Info](t, cs, "forward_open", map[string]any{"direction": "local", "host": "127.0.0.1", "port": 9})
	testutil.Call[map[string]any](t, cs, "forward_close", map[string]any{"forward_id": info.ForwardID})
	cs.Close()
	testutil.WaitFor(t, 5*time.Second, "the stop of the bridge is recorded", func() bool {
		return len(findOps(auditRecords(t, base), "disconnect")) == 1
	})
	rs := auditRecords(t, base)
	if got := len(findOps(rs, "forward_open")); got != 2 { // the persistent forward at the start, and the tool's
		t.Errorf("forward_open recorded %d times: %v", got, rs)
	}
	if got := len(findOps(rs, "forward_close")); got != 2 { // the tool's, and the persistent forward at the stop
		t.Errorf("forward_close recorded %d times: %v", got, rs)
	}
	for _, op := range []string{"remote_dns_start", "remote_dns_stop"} {
		if len(findOps(rs, op)) != 1 {
			t.Errorf("%s recorded %d times", op, len(findOps(rs, op)))
		}
	}
}

func TestAuditConfirm(t *testing.T) {
	al, base := openTestAudit(t, "s")
	r := &Relay{audit: al}
	ask := r.auditedConfirm(func(context.Context, *mcp.ElicitParams) (*mcp.ElicitResult, error) {
		return &mcp.ElicitResult{Action: "decline"}, nil
	})
	if _, err := ask(context.Background(), &mcp.ElicitParams{Message: "remove /tmp/x?"}); err != nil {
		t.Fatal(err)
	}
	refuse := r.auditedConfirm(func(context.Context, *mcp.ElicitParams) (*mcp.ElicitResult, error) {
		return nil, errors.New("no terminal")
	})
	_, _ = refuse(context.Background(), &mcp.ElicitParams{Message: "again"})
	rs := findOps(auditRecords(t, base), "confirm")
	if len(rs) != 2 || rs[0]["result"].(map[string]any)["action"] != "decline" || rs[0]["args"].(map[string]any)["message"] != "remove /tmp/x?" || rs[1]["error"] != "no terminal" {
		t.Fatalf("records = %v", rs)
	}
}

func TestOpenAuditOptions(t *testing.T) {
	dir := t.TempDir()
	var warned []string
	warn := func(s string) { warned = append(warned, s) }

	// --no-log writes nothing, wherever the file would be.
	if al, err := OpenAudit(Options{NoLog: true, LogFile: filepath.Join(dir, "no.log")}, "", warn); al != nil || err != nil {
		t.Fatalf("--no-log: %v %v", al, err)
	}
	if _, err := os.Stat(filepath.Join(dir, "no.log")); err == nil {
		t.Error("--no-log created a file")
	}

	// --log-file selects the destination; the daily file is named after it.
	path := filepath.Join(dir, "sub", "mine.log")
	al, err := OpenAudit(Options{LogFile: path, Command: []string{"ssh", "-o", "ProxyCommand=secret", "-p", "2222", "hop1", "/x/backscratcher", "--mcp"}}, "s1", warn)
	if err != nil || al == nil {
		t.Fatal(al, err)
	}
	al.Record(audit.Call{Name: "x", Args: map[string]string{"k": "token=abc123"}})
	rs := auditRecords(t, path)
	if len(rs) != 1 || rs[0]["session"] != "s1" || rs[0]["operation"] != "x" || strings.Contains(rs[0]["target"].(string), "ProxyCommand") || strings.Contains(rs[0]["target"].(string), "2222") {
		t.Fatalf("records = %v", rs)
	}
	if strings.Contains(rs[0]["args"].(map[string]any)["k"].(string), "abc123") {
		t.Errorf("secret not masked: %v", rs[0])
	}
	matches, _ := filepath.Glob(filepath.Join(dir, "sub", "mine-*.log"))
	if len(matches) != 1 {
		t.Errorf("daily files = %v", matches)
	}
	if runtime.GOOS != "windows" {
		if fi, err := os.Stat(matches[0]); err != nil || fi.Mode().Perm() != 0o600 {
			t.Errorf("file mode = %v, %v", fi, err)
		}
	}

	// A --log-file that cannot be opened is an error; the default location only warns.
	file := filepath.Join(dir, "file")
	os.WriteFile(file, nil, 0o600)
	if _, err := OpenAudit(Options{LogFile: filepath.Join(file, "x", "a.log")}, "", warn); err == nil {
		t.Error("an unusable --log-file was accepted")
	}
	t.Setenv("HOME", file)
	t.Setenv("USERPROFILE", file)
	t.Setenv("XDG_STATE_HOME", file)
	t.Setenv("LOCALAPPDATA", file)
	if al, err := OpenAudit(Options{}, "", warn); al != nil || err != nil || len(warned) != 1 {
		t.Errorf("unusable default: %v %v %v", al, err, warned)
	}
}

func TestDefaultLocalFile(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("USERPROFILE", home)
	t.Setenv("XDG_STATE_HOME", "")
	t.Setenv("LOCALAPPDATA", filepath.Join(home, "local"))
	want := map[string]string{
		"linux":   filepath.Join(home, ".local", "state", "backscratcher", "bridge-audit.log"),
		"darwin":  filepath.Join(home, "Library", "Logs", "backscratcher", "bridge-audit.log"),
		"windows": filepath.Join(home, "local", "backscratcher", "bridge-audit.log"),
	}
	if w, ok := want[runtime.GOOS]; ok && audit.DefaultLocalFile() != w {
		t.Errorf("default = %q, want %q", audit.DefaultLocalFile(), w)
	}
}

// A log that cannot be written never fails the operation, and its warning does not reach standard output.
func TestAuditWriteFailureContinues(t *testing.T) {
	al, base := openTestAudit(t, "")
	// Replace the daily file with a directory: later writes fail.
	files, _ := filepath.Glob(strings.TrimSuffix(base, ".log") + "-*.log")
	if len(files) != 1 {
		t.Fatal(files)
	}
	os.Remove(files[0])
	if err := os.Mkdir(files[0], 0o755); err != nil {
		t.Fatal(err)
	}
	cs := connectBridge(t, policy.Options{}, Options{Audit: al}, nil)
	src := filepath.Join(t.TempDir(), "a.txt")
	os.WriteFile(src, []byte("x"), 0o644)
	out := testutil.Call[transferOut](t, cs, "transfer_push", map[string]any{"local_path": src, "remote_path": filepath.Join(t.TempDir(), "r")})
	if out.Transferred != 1 {
		t.Fatalf("transfer failed with an unwritable log: %+v", out)
	}
}

func TestTargetSummary(t *testing.T) {
	for _, tc := range []struct {
		command []string
		want    string
	}{
		{[]string{"ssh", "-T", "hop1", "ssh", "-T", "target", "/tmp/bs/backscratcher", "--mcp"}, "ssh hop1 ssh target /tmp/bs/backscratcher"},
		{[]string{"/usr/bin/ssh", "-p", "2222", "-i", "key", "-o", "X=y", "host", "bs", "--mcp"}, "ssh host bs"},
		{nil, ""},
	} {
		if got := TargetSummary(tc.command); got != tc.want {
			t.Errorf("TargetSummary(%v) = %q, want %q", tc.command, got, tc.want)
		}
	}
	if got := TargetSummary([]string{"ssh", strings.Repeat("h", 500)}); len(got) > maxTargetSummary+3 {
		t.Errorf("summary is %d bytes", len(got))
	}
}

func TestReconnectOptionChecks(t *testing.T) {
	for _, tc := range []struct {
		args []string
		bad  string
	}{
		{[]string{"--reconnect-timeout", "1m"}, "requires --reconnect"},
		{[]string{"--reconnect", "--reconnect-timeout", "0s"}, "positive"},
		{[]string{"--log-max-bytes", "-1"}, "negative"},
		{[]string{"--reconnect", "--reconnect-timeout", "2m"}, ""},
		{[]string{"--reconnect"}, ""},
		{nil, ""},
	} {
		var opt Options
		fs := newTestFlags(&opt)
		err := fs.Parse(tc.args)
		if err == nil {
			err = opt.CheckReconnect()
		}
		if (tc.bad == "") != (err == nil) || err != nil && !strings.Contains(err.Error(), tc.bad) {
			t.Errorf("%v: err = %v, want %q", tc.args, err, tc.bad)
		}
	}
}

func newTestFlags(opt *Options) *flag.FlagSet {
	fs := flag.NewFlagSet("bridge", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opt.AddFlags(fs)
	return fs
}
