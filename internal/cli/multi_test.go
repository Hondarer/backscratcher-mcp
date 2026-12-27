package cli

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/session"
	"github.com/hondarer/backscratcher-mcp/internal/version"
)

type fakeIn struct {
	Text string `json:"text,omitempty"`
}

type fakeOut struct {
	Who  string `json:"who"`
	Text string `json:"text,omitempty"`
	N    int    `json:"n"`
}

// runFake runs a target with the tools echo, boom, plain and (unless "nowrite" is an argument)
// write, which is not read-only. "nohere" leaves out the tool only_here. The first argument is the
// name the tools report; "boom" makes the tool boom fail; the file named by FAKE_WRITE_LOG gets a line for every call of write.
func runFake(args []string) int {
	who := args[0]
	s := mcp.NewServer(&mcp.Implementation{Name: "fake-" + who, Version: version.Version}, nil)
	ro := &mcp.ToolAnnotations{ReadOnlyHint: true}
	mcp.AddTool(s, &mcp.Tool{Name: "echo", Description: "Report the name.", Annotations: ro},
		func(_ context.Context, _ *mcp.CallToolRequest, in fakeIn) (*mcp.CallToolResult, fakeOut, error) {
			return nil, fakeOut{Who: who, Text: in.Text, N: 7}, nil
		})
	mcp.AddTool(s, &mcp.Tool{Name: "boom", Description: "Fail on some sessions.", Annotations: ro},
		func(_ context.Context, _ *mcp.CallToolRequest, in fakeIn) (*mcp.CallToolResult, fakeOut, error) {
			if slices.Contains(args, "boom") {
				return nil, fakeOut{}, errors.New("boom from " + who)
			}
			return nil, fakeOut{Who: who}, nil
		})
	s.AddTool(&mcp.Tool{Name: "plain", Description: "Text only.", Annotations: ro, InputSchema: map[string]any{"type": "object"}},
		func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
			return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "plain " + who}}}, nil
		})
	if !slices.Contains(args, "nowrite") {
		mcp.AddTool(s, &mcp.Tool{Name: "write", Description: "Writes."},
			func(_ context.Context, _ *mcp.CallToolRequest, in fakeIn) (*mcp.CallToolResult, fakeOut, error) {
				if f := os.Getenv("FAKE_WRITE_LOG"); f != "" {
					if fh, err := os.OpenFile(f, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
						fh.WriteString(who + "\n")
						fh.Close()
					}
				}
				return nil, fakeOut{Who: who}, nil
			})
	}
	if !slices.Contains(args, "nohere") {
		mcp.AddTool(s, &mcp.Tool{Name: "only_here", Description: "Not in every session.", Annotations: ro},
			func(_ context.Context, _ *mcp.CallToolRequest, in fakeIn) (*mcp.CallToolResult, fakeOut, error) {
				return nil, fakeOut{Who: who}, nil
			})
	}
	_ = s.Run(context.Background(), channel.Target(&mcp.StdioTransport{}, channel.Options{}))
	return 0
}

// startFake starts a detached session name whose target is the fake with the given arguments.
func startFake(t *testing.T, name string, extra ...string) {
	t.Helper()
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	args := append([]string{"start", "--detach", "--session", name, "--idle-timeout", "10m", "--no-transfer", "--", self, fakeArg, name}, extra...)
	if r := sessionCmd(args...); r.code != 0 {
		t.Fatalf("session start %s: %+v", name, r)
	}
	t.Cleanup(func() { sessionCmd("stop", "--session", name) })
}

func TestCallSeveralSessions(t *testing.T) {
	shortDir(t)
	writeLog := filepath.Join(t.TempDir(), "writes.log")
	t.Setenv("FAKE_WRITE_LOG", writeLog)
	startFake(t, "a")
	startFake(t, "b", "boom")
	startFake(t, "c", "nohere")

	mixedError := call("", "boom", "--session", "a", "--session", "b", "--json-errors", "--pretty")
	var failures map[string]json.RawMessage
	var item callError
	if mixedError.code != exitToolError || mixedError.stderr != "" || json.Unmarshal([]byte(mixedError.stdout), &failures) != nil || json.Unmarshal(failures["b"], &item) != nil || item.Code != "UNKNOWN" || item.Retry != "unknown" {
		t.Error(mixedError)
	}
	pre := call("", "echo", "--session", "missing1", "--session", "missing2", "--json-errors")
	if pre.code != exitSession || pre.stdout != "" || strings.Count(pre.stderr, "\n") != 1 || json.Unmarshal([]byte(pre.stderr), &item) != nil || len(item.Sessions) != 2 {
		t.Error(pre)
	}
	// Argument checks come before anything that needs a session.
	if r := call("", "echo", "--session", "a", "--session", "a"); r.code != exitUsage || !strings.Contains(r.stderr, "twice") {
		t.Errorf("same session twice: %+v", r)
	}
	if r := call("", "echo", "--session", "a", "--session", ""); r.code != exitUsage {
		t.Errorf("empty name: %+v", r)
	}
	// --session=A,B is one name, not two.
	if r := call("", "echo", "--session=a,b"); r.code != exitSession || !strings.Contains(r.stderr, `"a,b"`) {
		t.Errorf("comma in a name: %+v", r)
	}

	// One session prints as before.
	if r := call("", "echo", "--session", "a"); r.code != 0 || r.stdout != `{"n":7,"who":"a"}`+"\n" {
		t.Errorf("one session: %+v", r)
	}

	// Two sessions: one object keyed by name, in one line.
	r := call("", "echo", "--session", "a", "--session", "b", "text=hi", "--quiet")
	var got map[string]fakeOut
	if r.code != 0 || strings.Count(r.stdout, "\n") != 1 || json.Unmarshal([]byte(r.stdout), &got) != nil ||
		got["a"] != (fakeOut{"a", "hi", 7}) || got["b"] != (fakeOut{"b", "hi", 7}) || len(got) != 2 {
		t.Errorf("echo in two sessions: %+v", r)
	}

	// --pretty indents the whole object.
	if r := call("", "echo", "--session", "a", "--session", "b", "--pretty", "--quiet"); r.code != 0 || !strings.HasPrefix(r.stdout, "{\n  \"a\": {\n    \"n\": 7,\n    \"who\": \"a\"") {
		t.Errorf("--pretty: %+v", r)
	}

	// --field applies to each session's value: a string as it is, a number as a number.
	var fields map[string]any
	if r := call("", "echo", "--session", "a", "--session", "b", "--field", "who", "--quiet"); r.code != 0 || json.Unmarshal([]byte(r.stdout), &fields) != nil || fields["a"] != "a" || fields["b"] != "b" {
		t.Errorf("--field who: %+v", r)
	}
	if r := call("", "echo", "--session", "a", "--session", "b", "--field", "n", "--quiet"); r.code != 0 || r.stdout != `{"a":7,"b":7}`+"\n" {
		t.Errorf("--field n: %+v", r)
	}
	// A key that is missing is an error of that session, and the exit status is 1.
	if r := call("", "echo", "--session", "a", "--session", "b", "--field", "nokey", "--quiet"); r.code != exitToolError || !strings.Contains(r.stdout, `"error":"--field nokey`) {
		t.Errorf("--field nokey: %+v", r)
	}

	// A text-only result is a JSON string.
	if r := call("", "plain", "--session", "a", "--session", "b", "--quiet"); r.code != 0 || r.stdout != `{"a":"plain a","b":"plain b"}`+"\n" {
		t.Errorf("plain: %+v", r)
	}

	// One failing session: its value is {"error": ...}, the other is kept, the exit status is 1.
	r = call("", "boom", "--session", "a", "--session", "b", "--quiet")
	var mixed map[string]json.RawMessage
	if r.code != exitToolError || json.Unmarshal([]byte(r.stdout), &mixed) != nil || !strings.Contains(string(mixed["b"]), `"error":"boom from b"`) || !strings.Contains(string(mixed["a"]), `"who":"a"`) {
		t.Errorf("boom: %+v", r)
	}

	// A tool that is missing in one session: nothing is called, exit status 2.
	if r := call("", "only_here", "--session", "a", "--session", "c", "--quiet"); r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, `session "c"`) || !strings.Contains(r.stderr, "unknown tool") {
		t.Errorf("tool missing in one session: %+v", r)
	}
	// A tool that is not read-only: nothing is called, in any session.
	if r := call("", "write", "--session", "a", "--session", "b", "--quiet"); r.code != exitUsage || r.stdout != "" || !strings.Contains(r.stderr, "read-only") {
		t.Errorf("write in two sessions: %+v", r)
	}
	if _, err := os.Stat(writeLog); err == nil {
		t.Error("write was called")
	}
	// The same tool in one session still works.
	if r := call("", "write", "--session", "a", "--quiet"); r.code != 0 {
		t.Errorf("write in one session: %+v", r)
	}
	if b, _ := os.ReadFile(writeLog); string(b) != "a\n" {
		t.Errorf("write log: %q", b)
	}

	// A session that is missing: exit status 4, and the others are not called.
	if r := call("", "echo", "--session", "a", "--session", "nobody", "--quiet"); r.code != exitSession || r.stdout != "" || !strings.Contains(r.stderr, `no session "nobody"`) {
		t.Errorf("missing session: %+v", r)
	}
	// Arguments that do not fit the schema: exit status 2, nothing printed.
	if r := call("", "echo", "--session", "a", "--session", "b", "text:=5", "--quiet"); r.code != exitUsage || r.stdout != "" {
		t.Errorf("bad argument: %+v", r)
	}
	// Standard input is shared by the sessions.
	if r := call(`{"text": "from stdin"}`, "echo", "--session", "a", "--session", "b", "--json", "-", "--quiet"); r.code != 0 || strings.Count(r.stdout, `"text":"from stdin"`) != 2 {
		t.Errorf("--json -: %+v", r)
	}
}

// With several --session, completion takes the tool names from the first one.
func TestCompleteToolsFromFirstSession(t *testing.T) {
	t.Setenv(session.EnvName, "")
	c := newCompleter(func(_ context.Context, name string) ([]toolInfo, error) {
		return []toolInfo{{name + "_tool", nil}}, nil
	})
	for _, line := range []string{"call --session first --session second ", "call --session=first --session second ", "call --session first --session=second "} {
		if got := complete(t, c, line); !slices.Equal(got, []string{"first_tool"}) {
			t.Errorf("%q: %v", line, got)
		}
	}
}
