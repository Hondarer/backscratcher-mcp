package cli

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/session"
)

func structured(v any) *mcp.CallToolResult { return &mcp.CallToolResult{StructuredContent: v} }

func TestPrettyResult(t *testing.T) {
	res := structured(map[string]any{"a": "<&>", "b": []any{1, 2}})
	var out bytes.Buffer
	if err := printResult(&out, res, false); err != nil || out.String() != `{"a":"<&>","b":[1,2]}`+"\n" {
		t.Errorf("compact: %q %v", out.String(), err)
	}
	out.Reset()
	want := "{\n  \"a\": \"<&>\",\n  \"b\": [\n    1,\n    2\n  ]\n}\n"
	if err := printResult(&out, res, true); err != nil || out.String() != want {
		t.Errorf("pretty: %q %v", out.String(), err)
	}
	// Text-only results are printed as they are.
	out.Reset()
	text := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "hello"}}}
	if err := printResult(&out, text, true); err != nil || out.String() != "hello\n" {
		t.Errorf("text: %q %v", out.String(), err)
	}
}

func TestFieldOutput(t *testing.T) {
	res := structured(map[string]any{
		"s":   "line",
		"nl":  "already\n",
		"n":   float64(42),
		"big": float64(1234567890123),
		"t":   true,
		"nil": nil,
		"o":   map[string]any{"x": "<1>"},
		"e":   "",
	})
	for _, c := range []struct {
		key    string
		pretty bool
		want   string
	}{
		{"s", false, "line\n"},
		{"s", true, "line\n"},
		{"nl", false, "already\n"},
		{"e", false, "\n"},
		{"n", false, "42\n"},
		{"big", false, "1234567890123\n"},
		{"t", false, "true\n"},
		{"nil", false, "null\n"},
		{"o", false, "{\"x\":\"<1>\"}\n"},
		{"o", true, "{\n  \"x\": \"<1>\"\n}\n"},
	} {
		var out bytes.Buffer
		if err := printField(&out, res, c.key, c.pretty); err != nil || out.String() != c.want {
			t.Errorf("--field %s pretty=%v: %q %v, want %q", c.key, c.pretty, out.String(), err, c.want)
		}
	}
}

func TestFieldErrors(t *testing.T) {
	var out bytes.Buffer
	err := printField(&out, structured(map[string]any{"b": 1, "a": 2}), "zz", false)
	if err == nil || !strings.Contains(err.Error(), "available: a, b") || out.Len() != 0 {
		t.Errorf("missing key: %v %q", err, out.String())
	}
	text := &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: "x"}}}
	if err := printField(&out, text, "a", false); err == nil || !strings.Contains(err.Error(), "text only") {
		t.Errorf("text only: %v", err)
	}
	if err := printField(&out, structured([]any{1}), "a", false); err == nil || !strings.Contains(err.Error(), "not a JSON object") {
		t.Errorf("array: %v", err)
	}
}

// --pretty and --field through a running session.
func TestCallPrettyAndField(t *testing.T) {
	shortDir(t)
	done := make(chan result, 1)
	go func() { done <- sessionCmd(append([]string{"start", "--session", "pf", "--"}, targetCommand(t)...)...) }()
	waitReady(t, "pf")
	t.Setenv(session.EnvName, "pf")

	compact := call("", "sys_get_info")
	pretty := call("", "sys_get_info", "--pretty")
	if compact.code != 0 || pretty.code != 0 || !strings.HasPrefix(pretty.stdout, "{\n  \"") || strings.Count(pretty.stdout, "\n") < 3 {
		t.Fatalf("--pretty: %+v", pretty)
	}
	// Values such as the time differ between calls; the pretty output is the same JSON object.
	var p, c map[string]any
	if json.Unmarshal([]byte(pretty.stdout), &p) != nil || json.Unmarshal([]byte(compact.stdout), &c) != nil || len(p) != len(c) || p["os"] != c["os"] {
		t.Errorf("--pretty changed the content:\n%s\n%s", pretty.stdout, compact.stdout)
	}
	if r := call("", "sys_get_info", "--field", "os"); r.code != 0 || strings.Contains(r.stdout, `"`) || strings.Count(r.stdout, "\n") != 1 {
		t.Errorf("--field os: %+v", r)
	}
	if r := call("", "sys_get_info", "--field", "no_such_key"); r.code != exitToolError || r.stdout != "" || !strings.Contains(r.stderr, "available:") || !strings.Contains(r.stderr, "os") {
		t.Errorf("--field of a missing key: %+v", r)
	}
	if r := call("", "fs_read", "--field", "content", "path="+t.TempDir()+"/missing"); r.code != exitToolError || r.stdout != "" || r.stderr == "" || strings.Contains(r.stderr, "--field") {
		t.Errorf("tool error with --field: %+v", r)
	}
	if r := sessionCmd("stop"); r.code != 0 {
		t.Fatalf("stop: %+v", r)
	}
	<-done
}
