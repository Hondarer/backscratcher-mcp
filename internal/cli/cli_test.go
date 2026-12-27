package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
	"github.com/hondarer/backscratcher-mcp/internal/server"
	"github.com/hondarer/backscratcher-mcp/internal/session"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
	"github.com/hondarer/backscratcher-mcp/internal/transfer"
)

const (
	targetArg = "hs-cli-test-target"
	silentArg = "hs-cli-test-silent" // a target that never answers and ends when its input closes
	fakeArg   = "hs-cli-test-fake"   // a small target with a few read-only tools and one that writes
)

// TestMain lets the test binary act as the target backscratcher --mcp (with targetArg) and as the
// background process of backscratcher session start --detach, which runs this executable again.
func TestMain(m *testing.M) {
	if ran, code := sessionenv.Serve(); ran {
		os.Exit(code)
	}
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case targetArg:
			os.Exit(runTarget())
		case fakeArg:
			os.Exit(runFake(os.Args[2:]))
		case silentArg:
			io.Copy(io.Discard, os.Stdin)
			os.Exit(0)
		case "session":
			os.Exit(session.Main(os.Args[2:], cmdline.IO{Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr}))
		}
	}
	os.Exit(m.Run())
}

func runTarget() int {
	cfg := config.Default()
	cfg.LogFile = ""
	al, _ := audit.Open("")
	pol, err := server.NewPolicy(cfg, nil, al)
	if err != nil {
		return 1
	}
	sess := server.Session{Policy: pol, Audit: al, Transfer: transfer.NewTarget(transfer.TargetOptions{Policy: pol, Audit: al})}
	s, closeServer := server.New(cfg, sess)
	defer closeServer()
	// The bridge of the session negotiates the channel for file transfers.
	var opts channel.Options
	sess.Transfer.Register(&opts)
	_ = s.Run(context.Background(), channel.Target(&mcp.StdioTransport{}, opts))
	return 0
}

func shortDir(t *testing.T) {
	t.Helper()
	dir, err := os.MkdirTemp("", "hs")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	// A directory given in EnvDir that already exists must be one only the user can use.
	if err := ownerdir.Restrict(dir); err != nil {
		t.Fatal(err)
	}
	t.Setenv(session.EnvDir, dir)
	t.Setenv(session.EnvName, "")
}

func targetCommand(t *testing.T) []string {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	return []string{self, targetArg}
}

type result struct {
	code           int
	stdout, stderr string
}

func call(stdin string, args ...string) result {
	var out, errOut bytes.Buffer
	code := Call(args, cmdline.IO{Stdin: strings.NewReader(stdin), Stdout: &out, Stderr: &errOut})
	return result{code, out.String(), errOut.String()}
}

func tools(args ...string) result {
	var out, errOut bytes.Buffer
	code := Tools(args, cmdline.IO{Stdout: &out, Stderr: &errOut})
	return result{code, out.String(), errOut.String()}
}

func sessionCmd(args ...string) result {
	var out, errOut bytes.Buffer
	code := session.Main(args, cmdline.IO{Stdout: &out, Stderr: &errOut})
	return result{code, out.String(), errOut.String()}
}

func waitReady(t *testing.T, name string) {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for time.Now().Before(deadline) {
		if st, err := session.Status(name); err == nil && st.State == "ready" {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("session %q did not become ready", name)
}

func TestCallAndTools(t *testing.T) {
	shortDir(t)
	done := make(chan result, 1)
	go func() { done <- sessionCmd(append([]string{"start", "--session", "e", "--"}, targetCommand(t)...)...) }()
	waitReady(t, "e")
	t.Setenv(session.EnvName, "e")

	if r := call("", "sys_get_info"); r.code != 0 || !strings.Contains(r.stdout, `"os":`) || strings.Count(r.stdout, "\n") != 1 {
		t.Errorf("sys_get_info: %+v", r)
	}
	for _, tc := range []struct {
		args []string
		want string
		exit int
	}{
		{[]string{"fs_read", "path=" + filepath.Join(t.TempDir(), "missing")}, "TARGET_NOT_FOUND", exitToolError},
		{[]string{"fs_read", "bogus=1"}, "INVALID_ARGUMENT", exitUsage},
		{[]string{"search_find", "cursor=bad"}, "INVALID_ARGUMENT", exitToolError},
		{[]string{"no_such_tool"}, "UNKNOWN", exitUsage},
		{[]string{"sys_get_info", "--bad-option"}, "INVALID_ARGUMENT", exitUsage},
	} {
		r := call("", append(tc.args, "--json-errors", "--pretty")...)
		var v callError
		if r.code != tc.exit || r.stdout != "" || strings.Count(r.stderr, "\n") != 1 || json.Unmarshal([]byte(r.stderr), &v) != nil || v.Code != tc.want || v.Retry != "no" || v.Error == "" || strings.Contains(v.Error, "usage:") {
			t.Errorf("%v: %+v", tc, r)
		}
	}
	if r := call("", "sys_get_info", "--json-errors", "--pretty", "--field", "os"); r.code != 0 || r.stderr != "" || strings.TrimSpace(r.stdout) != runtime.GOOS {
		t.Error(r)
	}
	f := filepath.Join(t.TempDir(), "a.txt")
	src := filepath.Join(t.TempDir(), "src.txt")
	os.WriteFile(src, []byte("from a file <&>\n"), 0o644)
	if r := call("", "fs_write", "path="+f, "content=@"+src); r.code != 0 {
		t.Fatalf("fs_write: %+v", r)
	}
	r := call(`{"path": "`+filepath.ToSlash(f)+`"}`, "fs_read", "--json", "-", "--quiet")
	var read struct {
		Content string `json:"content"`
	}
	if r.code != 0 || json.Unmarshal([]byte(r.stdout), &read) != nil || read.Content != "from a file <&>\n" {
		t.Errorf("fs_read: %+v", r)
	}
	if r := call("", "fs_read", "path="+filepath.Join(t.TempDir(), "missing")); r.code != exitToolError || r.stderr == "" || r.stdout != "" {
		t.Errorf("fs_read of a missing file: %+v", r)
	}
	if r := call("", "no_such_tool"); r.code != exitUsage || !strings.Contains(r.stderr, "backscratcher tools") {
		t.Errorf("unknown tool: %+v", r)
	}
	if r := call("", "fs_read", "bogus=1"); r.code != exitUsage || !strings.Contains(r.stderr, "path") {
		t.Errorf("unknown argument: %+v", r)
	}
	// Arguments that do not fit the input schema are refused before the tool runs.
	unwritten := filepath.Join(t.TempDir(), "unwritten.txt")
	for _, c := range []struct {
		stdin string
		args  []string
	}{
		{"", []string{"fs_write", "path=" + unwritten}},                                                        // content is required
		{`{"path": "` + filepath.ToSlash(unwritten) + `", "content": 5}`, []string{"fs_write", "--json", "-"}}, // wrong type
		{`{"path": "` + filepath.ToSlash(unwritten) + `", "content": "x", "bogus": 1}`, []string{"fs_write", "--json", "-"}},
	} {
		if r := call(c.stdin, c.args...); r.code != exitUsage || r.stderr == "" {
			t.Errorf("%v %s: %+v", c.args, c.stdin, r)
		}
	}
	if _, err := os.Stat(unwritten); err == nil {
		t.Error("a refused call wrote the file")
	}
	if r := call("", "--session", "e", "fs_read"); r.code != exitUsage || !strings.Contains(r.stderr, "TOOL must come first") {
		t.Errorf("options before TOOL: %+v", r)
	}
	if r := call("", "sys_get_info", "--session", "nobody"); r.code != exitSession || !strings.Contains(r.stderr, "no session \"nobody\"") {
		t.Errorf("missing session: %+v", r)
	}

	if r := tools(); r.code != 0 || !strings.Contains(r.stdout, "exec_run ") || !strings.Contains(r.stdout, "transfer_push ") {
		t.Errorf("tools: %+v", r)
	}
	var schemas []struct {
		Name        string         `json:"name"`
		InputSchema map[string]any `json:"inputSchema"`
	}
	if r := tools("--schema", "fs_read"); r.code != 0 || json.Unmarshal([]byte(r.stdout), &schemas) != nil || len(schemas) != 1 || schemas[0].InputSchema["properties"] == nil {
		t.Errorf("tools --schema: %+v", r)
	}
	if r := tools("--instructions"); r.code != 0 || !strings.Contains(r.stdout, "transfer_push") {
		t.Errorf("tools --instructions: %+v", r)
	}
	if r := tools("nosuch"); r.code != exitUsage {
		t.Errorf("tools nosuch: %+v", r)
	}

	if r := sessionCmd("stop"); r.code != 0 {
		t.Fatalf("stop: %+v", r)
	}
	select {
	case r := <-done:
		if r.code != 0 || !strings.Contains(r.stderr, "is ready") {
			t.Errorf("session start: %+v", r)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("session did not stop")
	}
	if r := call("", "sys_get_info"); r.code != exitSession {
		t.Errorf("call after stop: %+v", r)
	}
}

func TestCallSessionEnvironmentAcrossCalls(t *testing.T) {
	shortDir(t)
	name := "env-44"
	target := targetCommand(t)
	args := append([]string{"start", "--detach", "--session", name, "--idle-timeout", "10m", "--"}, target...)
	started := sessionCmd(args...)
	if started.code != 0 {
		t.Fatalf("session start: %+v", started)
	}
	t.Cleanup(func() { sessionCmd("stop", "--session", name) })
	t.Setenv(session.EnvName, name)

	variable := "BACKSCRATCHER_CLI_44"
	shell := "sh"
	setup := "export " + variable + "='cli-session-value'"
	check := `printf '%s' "$` + variable + `"`
	if runtime.GOOS == "windows" {
		shell = "cmd"
		setup = `set "` + variable + `=cli-session-value"`
		check = "echo %" + variable + "%"
	}
	initArgs, err := json.Marshal(map[string]string{"shell": shell, "command": setup})
	if err != nil {
		t.Fatal(err)
	}
	initCall := call(string(initArgs), "env_init", "--json", "-", "--quiet")
	var init struct {
		Applied bool     `json:"applied"`
		Added   []string `json:"added"`
	}
	if initCall.code != 0 || json.Unmarshal([]byte(initCall.stdout), &init) != nil || !init.Applied || !strings.Contains(strings.Join(init.Added, ","), variable) || strings.Contains(initCall.stdout, "cli-session-value") {
		t.Fatalf("env_init call: %+v decoded=%+v", initCall, init)
	}

	runArgs, err := json.Marshal(map[string]string{"shell": shell, "command": check})
	if err != nil {
		t.Fatal(err)
	}
	runCall := call(string(runArgs), "exec_run", "--json", "-", "--quiet")
	var run struct {
		ExitCode int    `json:"exit_code"`
		Stdout   string `json:"stdout"`
	}
	if runCall.code != 0 || json.Unmarshal([]byte(runCall.stdout), &run) != nil || run.ExitCode != 0 || strings.TrimSpace(run.Stdout) != "cli-session-value" {
		t.Fatalf("exec_run after env_init: %+v decoded=%+v", runCall, run)
	}
}

func TestDetach(t *testing.T) {
	shortDir(t)
	r := sessionCmd(append([]string{"start", "--detach", "--session", "d", "--idle-timeout", "10m", "--"}, targetCommand(t)...)...)
	var st session.State
	if r.code != 0 || json.Unmarshal([]byte(r.stdout), &st) != nil || st.Mode != "detached" || st.State != "ready" || st.Confirm != "approve" || st.PID == os.Getpid() {
		t.Fatalf("start --detach: %+v", r)
	}
	t.Cleanup(func() { sessionCmd("stop", "--session", "d") })
	if r := sessionCmd(append([]string{"start", "--detach", "--session", "d", "--"}, targetCommand(t)...)...); r.code == 0 || !strings.Contains(r.stderr, "already running") {
		t.Errorf("second start: %+v", r)
	}
	if r := call("", "sys_get_info", "--session", "d"); r.code != 0 {
		t.Errorf("call: %+v", r)
	}
	if r := sessionCmd("list"); r.code != 0 || !strings.Contains(r.stdout, `"name":"d"`) {
		t.Errorf("list: %+v", r)
	}
	if r := sessionCmd("stop", "--session", "d"); r.code != 0 {
		t.Errorf("stop: %+v", r)
	}
	if r := sessionCmd("status", "--session", "d"); r.code == 0 {
		t.Errorf("status after stop: %+v", r)
	}
}

// A leftover NAME.log is named in the error, without its contents. A missing log keeps the old sentence.
func TestCallMentionsALeftoverLog(t *testing.T) {
	shortDir(t)
	dir := os.Getenv(session.EnvDir)
	const name = "left"
	const marker = "secret-log-marker-should-not-appear"
	if err := os.WriteFile(filepath.Join(dir, name+".log"), []byte(marker+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	want := "backscratcher: no session \"left\" is running; start one with: backscratcher session start --session left --detach -- COMMAND...; the last detached session left a log: backscratcher session logs --session left\n"
	if r := call("", "sys_get_info", "--session", name); r.code != exitSession || r.stdout != "" || r.stderr != want || strings.Contains(r.stderr, marker) {
		t.Fatalf("call: %+v", r)
	}
	if r := tools("--session", name); r.code != exitSession || r.stdout != "" || r.stderr != want || strings.Contains(r.stderr, marker) {
		t.Fatalf("tools: %+v", r)
	}
	plain := "backscratcher: no session \"nobody\" is running; start one with: backscratcher session start --session nobody --detach -- COMMAND...\n"
	if r := call("", "sys_get_info", "--session", "nobody"); r.code != exitSession || r.stdout != "" || r.stderr != plain || strings.Contains(r.stderr, "session logs") {
		t.Fatalf("call without a log: %+v", r)
	}
}

func TestDetachFailure(t *testing.T) {
	shortDir(t)
	r := sessionCmd("start", "--detach", "--session", "f", "--", filepath.Join(t.TempDir(), "no-such-command"))
	if r.code != 1 || !strings.Contains(r.stderr, "ended before it was ready") {
		t.Errorf("start --detach with a bad command: %+v", r)
	}
}

// A session that is still connecting refuses calls at once, ends on session stop, and ends by
// itself after --connect-timeout.
func TestConnectingSession(t *testing.T) {
	shortDir(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	done := make(chan result, 1)
	go func() { done <- sessionCmd("start", "--session", "h", "--", self, silentArg) }()
	for deadline := time.Now().Add(20 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if st, err := session.Status("h"); err == nil && st.State == "connecting" {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("the session did not start connecting")
		}
	}
	called := make(chan result, 1)
	go func() { called <- call("", "sys_get_info", "--session", "h") }()
	select {
	case r := <-called:
		if r.code != exitSession || !strings.Contains(r.stderr, "is connecting") {
			t.Errorf("call while connecting: %+v", r)
		}
	case <-time.After(10 * time.Second):
		t.Error("call waited for a connecting session")
	}
	stopped := make(chan result, 1)
	go func() { stopped <- sessionCmd("stop", "--session", "h") }()
	select {
	case r := <-stopped:
		if r.code != 0 {
			t.Errorf("stop while connecting: %+v", r)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("stop did not end a connecting session")
	}
	if r := <-done; r.code != 0 {
		t.Errorf("session start after stop: %+v", r)
	}

	start := time.Now()
	r := sessionCmd("start", "--session", "t", "--connect-timeout", "1s", "--", self, silentArg)
	if r.code != 1 || !strings.Contains(r.stderr, `session "t" did not connect within 1s`) || time.Since(start) > 15*time.Second {
		t.Errorf("--connect-timeout 1s: %+v after %v", r, time.Since(start))
	}
}

func TestJSONErrorsOption(t *testing.T) {
	for _, args := range [][]string{{"--field", "--json-errors"}, {"--json", "--json-errors"}, {"--session", "--json-errors"}, {"arg=--json-errors"}, {"--", "--json-errors"}, {"--json-errors=0"}, {"--json-errors", "--json-errors=FALSE"}} {
		r := call("", append([]string{"x", "--bad-option"}, args...)...)
		if r.code != exitUsage || json.Valid([]byte(r.stderr)) {
			t.Errorf("%v: %+v", args, r)
		}
	}
	for _, flag := range []string{"--json-errors", "--json-errors=1", "--json-errors=TRUE", "-json-errors=t"} {
		for _, args := range [][]string{{"x", flag, "--bad-option"}, {"x", "--bad-option", "--another-bad-option", flag}} {
			r := call("", args...)
			var detail callError
			if r.code != exitUsage || json.Unmarshal([]byte(r.stderr), &detail) != nil || !strings.Contains(detail.Error, "bad-option") {
				t.Errorf("%v: %+v", args, r)
			}
		}
	}
}
