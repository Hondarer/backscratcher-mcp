package session

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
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
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	target "github.com/hondarer/backscratcher-mcp/internal/server"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
	"github.com/hondarer/backscratcher-mcp/internal/transfer"
)

// logTargetArg is the argument that makes this test binary an in-process target. It writes
// os.Args[2] to standard error before serving MCP, so a detached session's log records the marker.
const logTargetArg = "bs-session-log-target"

// exitDelayEnv makes the detached session process of this test binary wait this long (a
// time.ParseDuration value) after the session has ended and before it exits. It keeps the
// inherited log handle open after session stop has returned, as a slow exit would.
const exitDelayEnv = "BS_SESSION_TEST_EXIT_DELAY"

// TestMain lets the test binary act as the detached session process and as its target.
func TestMain(m *testing.M) {
	if ran, code := sessionenv.Serve(); ran {
		os.Exit(code)
	}
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "session":
			code := Main(os.Args[2:], cmdline.IO{Stdin: os.Stdin, Stdout: os.Stdout, Stderr: os.Stderr})
			if d, err := time.ParseDuration(os.Getenv(exitDelayEnv)); err == nil && os.Getenv(envChild) == "1" {
				time.Sleep(d)
			}
			os.Exit(code)
		case logTargetArg:
			os.Exit(runLogTarget())
		}
	}
	os.Exit(testutil.RunIsolated(m))
}

func runLogTarget() int {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "bs-session-log-target: marker is required")
		return 2
	}
	fmt.Fprintln(os.Stderr, os.Args[2])
	cfg := config.Default()
	cfg.LogFile = ""
	al, _ := audit.Open("")
	pol, err := target.NewPolicy(cfg, nil, al)
	if err != nil {
		return 1
	}
	sess := target.Session{Policy: pol, Audit: al, Transfer: transfer.NewTarget(transfer.TargetOptions{Policy: pol, Audit: al})}
	s, closeServer := target.New(cfg, sess)
	defer closeServer()
	// The bridge of the session negotiates the channel for file transfers.
	var opts channel.Options
	sess.Transfer.Register(&opts)
	_ = s.Run(context.Background(), channel.Target(&mcp.StdioTransport{}, opts))
	return 0
}

func runSession(args ...string) (code int, stdout, stderr string) {
	var out, errOut bytes.Buffer
	code = Main(args, cmdline.IO{Stdout: &out, Stderr: &errOut})
	return code, out.String(), errOut.String()
}

func TestSessionLogsMissing(t *testing.T) {
	shortDir(t)
	t.Setenv(EnvName, "ghost")

	code, stdout, stderr := runSession("logs")
	if code != cmdline.ExitFailure || stdout != "" || stderr != "backscratcher: no log of session \"ghost\"\n" {
		t.Fatalf("logs: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	code, stdout, stderr = runSession("logs", "--previous")
	if code != cmdline.ExitFailure || stdout != "" || stderr != "backscratcher: no previous log of session \"ghost\"\n" {
		t.Fatalf("logs --previous: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	plain := "backscratcher: no session \"ghost\" is running; start one with: backscratcher session start --session ghost --detach -- COMMAND...\n"
	for _, cmd := range []string{"status", "stop"} {
		code, stdout, stderr = runSession(cmd)
		if code != cmdline.ExitNoSession || stdout != "" || stderr != plain {
			t.Errorf("%s: code=%d stdout=%q stderr=%q", cmd, code, stdout, stderr)
		}
	}
	code, _, stderr = runSession("logs", "extra")
	if code != cmdline.ExitUsage || !strings.Contains(stderr, "unexpected argument") {
		t.Errorf("extra argument: code=%d stderr=%q", code, stderr)
	}
	code, stdout, stderr = runSession("logs", "--help")
	if code != cmdline.ExitOK || stderr != "" || !strings.Contains(stdout, "--previous") {
		t.Errorf("logs --help: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	code, stdout, _ = runSession("help")
	if code != cmdline.ExitOK || !strings.Contains(stdout, "logs") {
		t.Errorf("session help: code=%d stdout=%q", code, stdout)
	}
}

func TestSessionLogsAndPrevious(t *testing.T) {
	dir := shortDir(t)
	t.Setenv(EnvName, "")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const name = "log1"
	t.Cleanup(func() { runSession("stop", "--session", name) })
	logPath := filepath.Join(dir, name+".log")
	absLog, err := filepath.Abs(logPath)
	if err != nil {
		t.Fatal(err)
	}

	start := func(marker string) State {
		t.Helper()
		code, stdout, stderr := runSession("start", "--detach", "--session", name, "--idle-timeout", "10m", "--", self, logTargetArg, marker)
		if code != cmdline.ExitOK {
			t.Fatalf("start %s: code=%d stderr=%s stdout=%s", marker, code, stderr, stdout)
		}
		var st State
		if json.Unmarshal([]byte(stdout), &st) != nil || st.Mode != "detached" || st.State != "ready" || st.Log != absLog {
			t.Fatalf("start %s state: %s", marker, stdout)
		}
		return st
	}
	stop := func() {
		t.Helper()
		if code, _, stderr := runSession("stop", "--session", name); code != cmdline.ExitOK {
			t.Fatalf("stop: code=%d stderr=%s", code, stderr)
		}
	}

	start("marker-one")
	code, stdout, stderr := runSession("status", "--session", name)
	var status State
	if code != cmdline.ExitOK || json.Unmarshal([]byte(stdout), &status) != nil || status.Log != absLog {
		t.Fatalf("status: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	code, stdout, stderr = runSession("list")
	var listed State
	if code != cmdline.ExitOK || json.Unmarshal([]byte(stdout), &listed) != nil || listed.Name != name || listed.Log != absLog {
		t.Fatalf("list: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	stop()

	if _, err := os.Stat(logPath + ".1"); !os.IsNotExist(err) {
		t.Fatalf("previous log after the first session: %v", err)
	}
	first, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(first, []byte("marker-one\n")) || !bytes.Contains(first, []byte("is ready")) {
		t.Fatalf("first log:\n%s", first)
	}
	code, stdout, stderr = runSession("logs", "--session", name)
	if code != cmdline.ExitOK || stdout != string(first) || stderr != "" {
		t.Fatalf("logs: code=%d equal=%v stderr=%q stdout=%q", code, stdout == string(first), stderr, stdout)
	}

	hint := "backscratcher: no session \"log1\" is running; start one with: backscratcher session start --session log1 --detach -- COMMAND...; the last detached session left a log: backscratcher session logs --session log1\n"
	for _, args := range [][]string{{"status", "--session", name}, {"stop", "--session", name}} {
		code, stdout, stderr = runSession(args...)
		if code != cmdline.ExitNoSession || stdout != "" || stderr != hint || strings.Contains(stderr, "marker-one") {
			t.Errorf("%v: code=%d stdout=%q stderr=%q", args, code, stdout, stderr)
		}
	}

	start("marker-two")
	stop()
	code, stdout, stderr = runSession("logs", "--session", name, "--previous")
	if code != cmdline.ExitOK || stdout != string(first) || stderr != "" {
		t.Fatalf("logs --previous: code=%d equal=%v stderr=%q", code, stdout == string(first), stderr)
	}
	prev, err := os.ReadFile(logPath + ".1")
	if err != nil || string(prev) != string(first) {
		t.Fatalf("NAME.log.1: %v equal=%v", err, string(prev) == string(first))
	}
	second, err := os.ReadFile(logPath)
	if err != nil || !bytes.Contains(second, []byte("marker-two\n")) || bytes.Contains(second, []byte("marker-one")) {
		t.Fatalf("second log: %v\n%s", err, second)
	}
	if got := logNames(t, dir, name); len(got) != 2 || got[0] != name+".log" || got[1] != name+".log.1" {
		t.Fatalf("log files after two starts: %v", got)
	}
	if runtime.GOOS != "windows" {
		for _, path := range []string{logPath, logPath + ".1"} {
			fi, err := os.Stat(path)
			if err != nil || fi.Mode().Perm() != 0o600 {
				t.Errorf("%s mode: %v %v", path, fi, err)
			}
		}
	}

	// A third start replaces NAME.log.1 with the second log. Only one previous generation remains.
	start("marker-three")
	stop()
	code, stdout, stderr = runSession("logs", "--previous", "--session", name)
	if code != cmdline.ExitOK || stdout != string(second) || stderr != "" {
		t.Fatalf("logs --previous after a third start: code=%d equal=%v stderr=%q", code, stdout == string(second), stderr)
	}
	if got := logNames(t, dir, name); len(got) != 2 || got[0] != name+".log" || got[1] != name+".log.1" {
		t.Fatalf("log files after three starts: %v", got)
	}
}

// TestSessionStopWaitsForExit checks that session stop returns only after the session process
// has exited, not only after its socket has closed.
func TestSessionStopWaitsForExit(t *testing.T) {
	shortDir(t)
	t.Setenv(EnvName, "")
	t.Setenv(exitDelayEnv, "1500ms")
	const name = "waits"
	pid := startDetachedTarget(t, name, "marker-wait")
	t.Cleanup(func() { waitExited(pid, 15*time.Second) })
	begin := time.Now()
	if code, _, stderr := runSession("stop", "--session", name); code != cmdline.ExitOK {
		t.Fatalf("stop: code=%d stderr=%s", code, stderr)
	}
	if proc.Alive(pid) {
		t.Fatalf("session process %d is still alive when stop returned after %s", pid, time.Since(begin))
	}
}

// TestSessionPreviousLogWhileStoppedSessionExits starts a session again while the stopped one
// still holds its log open. The previous log must still be kept as NAME.log.1. On Windows this
// needs the log to be opened with FILE_SHARE_DELETE. A stop with a time limit shorter than the
// exit delay fails while the process still runs, and the next start comes after its socket has
// closed.
func TestSessionPreviousLogWhileStoppedSessionExits(t *testing.T) {
	dir := shortDir(t)
	t.Setenv(EnvName, "")
	t.Setenv(exitDelayEnv, "4s")
	const name = "exiting"
	logPath := filepath.Join(dir, name+".log")
	var pids []int
	// Runs before shortDir removes the directory, which fails on Windows while a file is open.
	t.Cleanup(func() {
		runSession("stop", "--session", name)
		for _, pid := range pids {
			waitExited(pid, 15*time.Second)
		}
	})
	startStop := func(marker string) {
		t.Helper()
		pid := startDetachedTarget(t, name, marker)
		pids = append(pids, pid)
		const limit = time.Second
		want := fmt.Sprintf("session %q did not stop within %s", name, limit)
		if err := stop(name, limit); err == nil || err.Error() != want {
			t.Fatalf("stop %s with a limit shorter than the exit delay: %v", marker, err)
		}
		deadline := time.Now().Add(10 * time.Second)
		for {
			conn, err := Dial(name)
			if err != nil {
				break
			}
			conn.Close()
			if time.Now().After(deadline) {
				t.Fatalf("socket of %s still accepts connections after stop", marker)
			}
			time.Sleep(50 * time.Millisecond)
		}
		if !proc.Alive(pid) {
			t.Fatalf("session process %d of %s exited before the delay; the test does not hold the log open", pid, marker)
		}
	}

	startStop("marker-one")
	startStop("marker-two")
	prev, errPrev := os.ReadFile(logPath + ".1")
	cur, errCur := os.ReadFile(logPath)
	if errPrev != nil || errCur != nil || !bytes.Contains(prev, []byte("marker-one\n")) ||
		!bytes.Contains(cur, []byte("marker-two\n")) || bytes.Contains(cur, []byte("marker-one")) {
		t.Fatalf("logs after a start while the stopped session exits: files=%v\nNAME.log.1 (%v):\n%s\nNAME.log (%v):\n%s",
			logNames(t, dir, name), errPrev, prev, errCur, cur)
	}
	code, stdout, stderr := runSession("logs", "--previous", "--session", name)
	if code != cmdline.ExitOK || stdout != string(prev) || stderr != "" {
		t.Fatalf("logs --previous: code=%d equal=%v stderr=%q", code, stdout == string(prev), stderr)
	}
}

// TestSessionPreviousLogReplacedWhileOpen starts a session again while a reader holds NAME.log.1
// open, as session logs --previous piped to a pager does. NAME.log.1 must then hold the log of
// the session before. On Windows this needs renameLog to replace NAME.log.1 with POSIX
// semantics; os.Rename fails with access denied, and NAME.log would be truncated instead.
func TestSessionPreviousLogReplacedWhileOpen(t *testing.T) {
	dir := shortDir(t)
	t.Setenv(EnvName, "")
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const name = "reader"
	logPath := filepath.Join(dir, name+".log")
	var pids []int
	var held *os.File
	// Runs before shortDir removes the directory, which fails on Windows while a file is open.
	t.Cleanup(func() {
		if held != nil {
			held.Close()
		}
		runSession("stop", "--session", name)
		deadline := time.Now().Add(15 * time.Second)
		for _, pid := range pids {
			for proc.Alive(pid) && time.Now().Before(deadline) {
				time.Sleep(50 * time.Millisecond)
			}
		}
	})
	startStop := func(marker string) {
		t.Helper()
		code, stdout, stderr := runSession("start", "--detach", "--session", name, "--idle-timeout", "10m", "--", self, logTargetArg, marker)
		var st State
		if code != cmdline.ExitOK || json.Unmarshal([]byte(stdout), &st) != nil || st.PID == 0 {
			t.Fatalf("start %s: code=%d stderr=%s stdout=%s", marker, code, stderr, stdout)
		}
		pids = append(pids, st.PID)
		if code, _, stderr := runSession("stop", "--session", name); code != cmdline.ExitOK {
			t.Fatalf("stop %s: code=%d stderr=%s", marker, code, stderr)
		}
	}

	startStop("marker-one")
	startStop("marker-two")
	held, err = openLog(logPath + ".1")
	if err != nil {
		t.Fatal(err)
	}
	startStop("marker-three")
	prev, errPrev := os.ReadFile(logPath + ".1")
	cur, errCur := os.ReadFile(logPath)
	if errPrev != nil || errCur != nil || !bytes.Contains(prev, []byte("marker-two\n")) || bytes.Contains(prev, []byte("marker-one")) ||
		!bytes.Contains(cur, []byte("marker-three\n")) || bytes.Contains(cur, []byte("marker-two")) {
		t.Fatalf("logs after a start while NAME.log.1 is open: files=%v\nNAME.log.1 (%v):\n%s\nNAME.log (%v):\n%s",
			logNames(t, dir, name), errPrev, prev, errCur, cur)
	}
	// The reader still reads the log it opened.
	old, err := io.ReadAll(held)
	if err != nil || !bytes.Contains(old, []byte("marker-one\n")) {
		t.Fatalf("held NAME.log.1: %v\n%s", err, old)
	}
}

// startDetachedTarget starts a detached session of this test binary as the target, which writes
// marker to the log, and returns the PID of the session process.
func startDetachedTarget(t *testing.T, name, marker string) int {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	code, stdout, stderr := runSession("start", "--detach", "--session", name, "--idle-timeout", "10m", "--", self, logTargetArg, marker)
	var st State
	if code != cmdline.ExitOK || json.Unmarshal([]byte(stdout), &st) != nil || st.PID == 0 {
		t.Fatalf("start %s: code=%d stderr=%s stdout=%s", marker, code, stderr, stdout)
	}
	return st.PID
}

// waitExited waits up to limit for the process to exit.
func waitExited(pid int, limit time.Duration) {
	deadline := time.Now().Add(limit)
	for proc.Alive(pid) && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
}

func logNames(t *testing.T, dir, name string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	prefix := name + ".log"
	for _, e := range entries {
		if e.Name() == prefix || strings.HasPrefix(e.Name(), prefix) {
			names = append(names, e.Name())
		}
	}
	return names
}

func TestForegroundSessionOmitsLog(t *testing.T) {
	shortDir(t)
	const name = "fg"
	startServe(t, serveOptions{Name: name, Remote: backscratcher(t, policy.Options{})})
	st, err := Status(name)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode != "foreground" || st.Log != "" {
		t.Fatalf("status = %+v", st)
	}
	code, stdout, stderr := runSession("status", "--session", name)
	if code != cmdline.ExitOK || stderr != "" || jsonHas(t, stdout, "log") {
		t.Fatalf("foreground status: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	code, stdout, stderr = runSession("list")
	if code != cmdline.ExitOK || stderr != "" || jsonHas(t, stdout, "log") || !strings.Contains(stdout, `"name":"`+name+`"`) {
		t.Fatalf("foreground list: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
}

func jsonHas(t *testing.T, line, key string) bool {
	t.Helper()
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(line), &m); err != nil {
		t.Fatal(err)
	}
	_, ok := m[key]
	return ok
}

// writeLog writes NAME.log (or NAME.log.1) in the session directory.
func writeLog(t *testing.T, dir, file, text string) string {
	t.Helper()
	path := filepath.Join(dir, file)
	if err := os.WriteFile(path, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestSessionLogsTail(t *testing.T) {
	dir := shortDir(t)
	t.Setenv(EnvName, "")
	writeLog(t, dir, "tl.log", "a\nb\nc\n")
	writeLog(t, dir, "tl.log.1", "x\ny\nz")
	writeLog(t, dir, "nonl.log", "a\nb\nc")
	writeLog(t, dir, "empty.log", "")
	big := strings.Repeat("0123456789\n", 20000) // spans several read chunks
	writeLog(t, dir, "big.log", big)
	for _, c := range []struct {
		args []string
		want string
	}{
		{[]string{"--session", "tl", "--tail", "0"}, ""},
		{[]string{"--session", "tl", "--tail", "1"}, "c\n"},
		{[]string{"--session", "tl", "--tail", "2"}, "b\nc\n"},
		{[]string{"--session", "tl", "--tail", "3"}, "a\nb\nc\n"},
		{[]string{"--session", "tl", "--tail", "100"}, "a\nb\nc\n"},
		{[]string{"--session", "tl"}, "a\nb\nc\n"},
		{[]string{"--session", "nonl", "--tail", "1"}, "c"},
		{[]string{"--session", "nonl", "--tail", "2"}, "b\nc"},
		{[]string{"--session", "nonl", "--tail", "9"}, "a\nb\nc"},
		{[]string{"--session", "nonl", "--tail", "0"}, ""},
		{[]string{"--session", "empty", "--tail", "3"}, ""},
		{[]string{"--session", "tl", "--previous", "--tail", "1"}, "z"},
		{[]string{"--session", "tl", "--previous", "--tail", "2"}, "y\nz"},
		{[]string{"--session", "big", "--tail", "15000"}, strings.Repeat("0123456789\n", 15000)},
	} {
		code, stdout, stderr := runSession(append([]string{"logs"}, c.args...)...)
		if code != cmdline.ExitOK || stdout != c.want || stderr != "" {
			t.Errorf("logs %v: code=%d stdout=%q stderr=%q, want %q", c.args, code, stdout, stderr, c.want)
		}
	}
	for _, v := range []string{"-1", "abc", "1.5", ""} {
		code, stdout, stderr := runSession("logs", "--session", "tl", "--tail", v)
		if code != cmdline.ExitUsage || stdout != "" || stderr == "" {
			t.Errorf("--tail %q: code=%d stdout=%q stderr=%q", v, code, stdout, stderr)
		}
	}
}

// startPlainSession runs a foreground session of the name. stop ends it and waits for it.
func startPlainSession(t *testing.T, name string) (stop func()) {
	t.Helper()
	opt := serveOptions{Name: name, Remote: backscratcher(t, policy.Options{}), Mode: "detached", Log: io.Discard}
	opt.Bridge.Command = []string{"test"}
	ctx, cancel := context.WithCancel(context.Background())
	done, finished := make(chan error, 1), make(chan struct{})
	go func() { done <- serve(ctx, opt); close(finished) }()
	waitReady(t, name, done)
	stopped := false
	stop = func() {
		if stopped {
			return
		}
		stopped = true
		cancel()
		select {
		case <-finished:
		case <-time.After(10 * time.Second):
			t.Error("session did not stop")
		}
	}
	t.Cleanup(stop)
	return stop
}

func waitOutput(t *testing.T, out *syncBuffer, want string) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for out.String() != want {
		if time.Now().After(deadline) {
			t.Fatalf("output = %q, want %q", out.String(), want)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func TestSessionLogsFollow(t *testing.T) {
	dir := shortDir(t)
	t.Setenv(EnvName, "")
	const name = "fol"
	logPath := writeLog(t, dir, name+".log", "one\ntwo\n")
	stop := startPlainSession(t, name)

	var out, errOut syncBuffer
	codeCh := make(chan int, 1)
	go func() {
		codeCh <- logsRun(context.Background(), []string{"--session", name, "--follow", "--tail", "1"}, cmdline.IO{Stdout: &out, Stderr: &errOut})
	}()
	waitOutput(t, &out, "two\n")

	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString("three\n"); err != nil {
		t.Fatal(err)
	}
	waitOutput(t, &out, "two\nthree\n")
	select {
	case code := <-codeCh:
		t.Fatalf("follow ended while the session runs: code=%d", code)
	default:
	}

	// Output written just before the session ends is printed before follow ends with 0.
	if _, err := f.WriteString("four\n"); err != nil {
		t.Fatal(err)
	}
	stop()
	select {
	case code := <-codeCh:
		if code != cmdline.ExitOK || out.String() != "two\nthree\nfour\n" || errOut.String() != "" {
			t.Fatalf("follow: code=%d stdout=%q stderr=%q", code, out.String(), errOut.String())
		}
	case <-time.After(10 * time.Second):
		t.Fatal("follow did not end after the session ended")
	}
}

func TestSessionLogsFollowTailZero(t *testing.T) {
	dir := shortDir(t)
	t.Setenv(EnvName, "")
	const name = "fol0"
	logPath := writeLog(t, dir, name+".log", "old\n")
	stop := startPlainSession(t, name)
	var out syncBuffer
	codeCh := make(chan int, 1)
	go func() {
		codeCh <- logsRun(context.Background(), []string{"--session", name, "--follow", "--tail", "0"}, cmdline.IO{Stdout: &out, Stderr: io.Discard})
	}()
	time.Sleep(2 * followInterval)
	f, err := os.OpenFile(logPath, os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	f.WriteString("new\n")
	waitOutput(t, &out, "new\n")
	stop()
	if code := <-codeCh; code != cmdline.ExitOK || out.String() != "new\n" {
		t.Fatalf("code=%d stdout=%q", code, out.String())
	}
}

func TestSessionLogsFollowNotRunning(t *testing.T) {
	dir := shortDir(t)
	t.Setenv(EnvName, "")
	writeLog(t, dir, "gone.log", "a\nb\nc\n")
	done := make(chan struct{})
	var code int
	var stdout, stderr string
	go func() {
		defer close(done)
		var out, errOut bytes.Buffer
		code = logsRun(context.Background(), []string{"--session", "gone", "--follow", "--tail", "2"}, cmdline.IO{Stdout: &out, Stderr: &errOut})
		stdout, stderr = out.String(), errOut.String()
	}()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("follow of a session that is not running did not end")
	}
	if code != cmdline.ExitOK || stdout != "b\nc\n" || stderr != "" {
		t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
	code, stdout, stderr = runSession("logs", "--session", "nolog", "--follow")
	if code != cmdline.ExitFailure || stdout != "" || stderr != "backscratcher: no log of session \"nolog\"\n" {
		t.Fatalf("missing log: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}
}

func TestSessionLogsFollowUsageAndInterrupt(t *testing.T) {
	dir := shortDir(t)
	t.Setenv(EnvName, "")
	const name = "intr"
	writeLog(t, dir, name+".log", "x\n")
	writeLog(t, dir, name+".log.1", "y\n")
	code, stdout, stderr := runSession("logs", "--session", name, "--follow", "--previous")
	if code != cmdline.ExitUsage || stdout != "" || !strings.Contains(stderr, "--follow") {
		t.Fatalf("--follow --previous: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	stop := startPlainSession(t, name)
	defer stop()
	ctx, cancel := context.WithCancel(context.Background())
	var out syncBuffer
	codeCh := make(chan int, 1)
	go func() {
		codeCh <- logsRun(ctx, []string{"--session", name, "--follow"}, cmdline.IO{Stdout: &out, Stderr: io.Discard})
	}()
	waitOutput(t, &out, "x\n")
	cancel()
	select {
	case code := <-codeCh:
		if code != cmdline.ExitInterrupted {
			t.Fatalf("code=%d, want %d", code, cmdline.ExitInterrupted)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("follow did not end after the interrupt")
	}
}
