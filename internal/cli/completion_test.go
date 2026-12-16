package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/session"
)

// testRoot is a table of commands like the real one, without the commands that start programs.
func testRoot() *cmdline.Group {
	return &cmdline.Group{
		Prog:  "backscratcher",
		Usage: "usage: backscratcher COMMAND\n",
		Commands: []cmdline.Command{
			{Name: "session", Summary: "sessions", Run: session.Main},
			{Name: "call", Summary: "call a tool", Run: Call},
			{Name: "tools", Summary: "list the tools", Run: Tools},
			{Name: "completion", Summary: "completion script", Run: Completion},
			{Name: "ssh", Summary: "run ssh", Run: func([]string, cmdline.IO) int { panic("completion must not run ssh") }},
			{Name: "__complete", Hidden: true, Run: Complete(testRoot)},
		},
	}
}

func complete(t *testing.T, c *completer, line string) []string {
	t.Helper()
	// The last word is the one being completed; a line that ends with a space completes "".
	words := strings.Split(line, " ")
	cur := words[len(words)-1]
	return c.candidates(words[:len(words)-1], cur)
}

func newCompleter(list func(context.Context, string) ([]toolInfo, error)) *completer {
	return &completer{root: testRoot(), sessionTools: list, sessionWait: 100 * time.Millisecond}
}

func noSession(context.Context, string) ([]toolInfo, error) { return nil, errors.New("no session") }

func TestCompletionGolden(t *testing.T) {
	for shell, file := range map[string]string{"bash": "completion.bash.golden", "zsh": "completion.zsh.golden", "fish": "completion.fish.golden", "powershell": "completion.powershell.golden"} {
		want, err := os.ReadFile("testdata/" + file)
		if err != nil {
			t.Fatal(err)
		}
		var out, errOut bytes.Buffer
		if code := Completion([]string{shell}, cmdline.IO{Stdout: &out, Stderr: &errOut}); code != 0 || errOut.Len() != 0 {
			t.Errorf("completion %s: exit %d, stderr %q", shell, code, errOut.String())
		}
		if out.String() != string(want) {
			t.Errorf("completion %s differs from testdata/%s", shell, file)
		}
		if strings.Contains(out.String(), "\r") {
			t.Errorf("completion %s has a carriage return", shell)
		}
		if !strings.Contains(out.String(), "__complete") {
			t.Errorf("completion %s does not call __complete", shell)
		}
	}
}

func TestCompletionUsageErrors(t *testing.T) {
	for _, args := range [][]string{nil, {"tcsh"}, {"bash", "zsh"}} {
		var out, errOut bytes.Buffer
		code := Completion(args, cmdline.IO{Stdout: &out, Stderr: &errOut})
		if code != cmdline.ExitUsage || out.Len() != 0 || !strings.Contains(errOut.String(), "usage: backscratcher completion") {
			t.Errorf("%v: exit %d, stdout %q, stderr %q", args, code, out.String(), errOut.String())
		}
	}
	var out bytes.Buffer
	if code := Completion([]string{"--help"}, cmdline.IO{Stdout: &out, Stderr: &out}); code != 0 || !strings.Contains(out.String(), "source <(backscratcher completion bash)") {
		t.Errorf("--help: exit %d\n%s", code, out.String())
	}
}

func TestCompleteCommandsAndOptions(t *testing.T) {
	c := newCompleter(noSession)
	for _, tc := range []struct {
		line string
		want []string
	}{
		{"", []string{"call", "completion", "help", "session", "ssh", "tools"}},
		{"c", []string{"call", "completion"}},
		{"session ", []string{"approve", "help", "list", "logs", "start", "status", "stop"}},
		{"session st", []string{"start", "status", "stop"}},
		{"session logs --", []string{"--follow", "--previous", "--session", "--tail"}},
		{"session start --det", []string{"--detach"}},
		{"call x --p", []string{"--pretty"}},
		{"call x --f", []string{"--field"}},
		{"tools --", []string{"--instructions", "--schema", "--session"}},
		{"call fs_read --session ", nil},
		{"call fs_read --json ", nil},
		{"call fs_read --session=x --q", []string{"--quiet"}},
		{"help ", []string{"call", "completion", "session", "ssh", "tools"}},
		{"ssh -", nil},
		{"completion ", nil},
		{"nosuch ", nil},
	} {
		if got := complete(t, c, tc.line); !slices.Equal(got, tc.want) {
			t.Errorf("%q: got %v, want %v", tc.line, got, tc.want)
		}
	}
}

func TestCompleteToolsFromBuiltin(t *testing.T) {
	c := newCompleter(noSession)
	if got := complete(t, c, "call fs_re"); !slices.Equal(got, []string{"fs_read", "fs_remove"}) {
		t.Errorf("tool names: %v", got)
	}
	if got := complete(t, c, "call transfer_p"); !slices.Equal(got, []string{"transfer_pull", "transfer_push"}) {
		t.Errorf("bridge tool names: %v", got)
	}
	if got := complete(t, c, "call fs_read pa"); !slices.Equal(got, []string{"path="}) {
		t.Errorf("keys: %v", got)
	}
	if got := complete(t, c, "call fs_read path=x max_"); !slices.Equal(got, []string{"max_bytes=", "max_lines="}) {
		t.Errorf("keys: %v", got)
	}
	if got := complete(t, c, "call fs_read path=x path"); len(got) != 0 {
		t.Errorf("a key already given: %v", got)
	}
	if got := complete(t, c, "call fs_read path="); len(got) != 0 {
		t.Errorf("a value: %v", got)
	}
	if got := complete(t, c, "call no_such_tool "); len(got) != 0 {
		t.Errorf("keys of an unknown tool: %v", got)
	}
	if got := complete(t, c, "tools sys_get_info sys_"); len(got) != 0 {
		t.Errorf("tools repeats a name: %v", got)
	}
	if got := complete(t, c, "tools sys_get_info fs_rea"); !slices.Equal(got, []string{"fs_read"}) {
		t.Errorf("tools: %v", got)
	}
}

// The tools come from the session that call selects, and the built-in list is used when the
// session cannot answer.
func TestCompleteToolsFromSession(t *testing.T) {
	t.Setenv(session.EnvName, "")
	var asked []string
	list := func(_ context.Context, name string) ([]toolInfo, error) {
		asked = append(asked, name)
		return []toolInfo{{"only_here", []string{"alpha", "beta"}}}, nil
	}
	c := newCompleter(list)
	if got := complete(t, c, "call "); !slices.Equal(got, []string{"only_here"}) {
		t.Errorf("session tools: %v", got)
	}
	if got := complete(t, c, "call only_here "); !slices.Equal(got, []string{"alpha=", "beta="}) {
		t.Errorf("session keys: %v", got)
	}
	complete(t, c, "call --session work ")
	complete(t, c, "tools --session=other ")
	t.Setenv(session.EnvName, "fromenv")
	complete(t, c, "call ")
	if want := []string{"default", "default", "work", "other", "fromenv"}; !slices.Equal(asked, want) {
		t.Errorf("sessions asked: %v, want %v", asked, want)
	}
}

// The built-in list answers after the wait for the session even when the session does not answer.
func TestCompleteTimeLimit(t *testing.T) {
	hang := func(ctx context.Context, _ string) ([]toolInfo, error) {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	c := newCompleter(hang)
	start := time.Now()
	got := complete(t, c, "call fs_re")
	if !slices.Equal(got, []string{"fs_read", "fs_remove"}) || time.Since(start) > c.sessionWait+5*time.Second {
		t.Errorf("got %v after %v", got, time.Since(start))
	}
}

// __complete prints one candidate per line, and takes the word to complete from --cur.
func TestCompleteCommand(t *testing.T) {
	t.Setenv(session.EnvName, "")
	shortDir(t)
	run := func(args ...string) result {
		var out, errOut bytes.Buffer
		code := Complete(testRoot)(args, cmdline.IO{Stdout: &out, Stderr: &errOut})
		return result{code, out.String(), errOut.String()}
	}
	if r := run("--cur=ses"); r.code != 0 || r.stdout != "session\n" || r.stderr != "" {
		t.Errorf("--cur=ses: %+v", r)
	}
	if r := run("--cur=", "session"); r.code != 0 || !strings.HasPrefix(r.stdout, "approve\nhelp\n") {
		t.Errorf("session: %+v", r)
	}
	if r := run("--cur=--s", "call", "fs_read"); r.stdout != "--session\n" {
		t.Errorf("--cur=--s: %+v", r)
	}
	// No session runs: the built-in tools answer, and no session is started.
	if r := run("--cur=fs_rea", "call"); r.stdout != "fs_read\n" {
		t.Errorf("call: %+v", r)
	}
	if _, err := session.Status(session.DefaultName); err == nil {
		t.Error("completion started a session")
	}
}

// A running session answers with its own tools; --session and $BACKSCRATCHER_SESSION select it.
func TestCompleteWithRunningSession(t *testing.T) {
	shortDir(t)
	done := make(chan result, 1)
	go func() { done <- sessionCmd(append([]string{"start", "--session", "cs", "--"}, targetCommand(t)...)...) }()
	waitReady(t, "cs")
	defer func() {
		sessionCmd("stop", "--session", "cs")
		<-done
	}()
	c := newCompleter(sessionToolList)
	if got := complete(t, c, "call --session cs transfer_pus"); !slices.Equal(got, []string{"transfer_push"}) {
		t.Errorf("--session: %v", got)
	}
	if got := complete(t, c, "call --session=cs fs_read pa"); !slices.Equal(got, []string{"path="}) {
		t.Errorf("--session=: %v", got)
	}
	t.Setenv(session.EnvName, "cs")
	if got := complete(t, c, "call sys_get_i"); !slices.Equal(got, []string{"sys_get_info"}) {
		t.Errorf("environment: %v", got)
	}
	// Another session name is not running: the built-in list answers.
	if got := complete(t, c, "call --session nobody fs_re"); !slices.Equal(got, []string{"fs_read", "fs_remove"}) {
		t.Errorf("not running: %v", got)
	}
}
