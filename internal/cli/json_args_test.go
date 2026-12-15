package cli

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func TestBuildArgsJSON(t *testing.T) {
	s, err := parseSchema(testSchema)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"list.json": `["a","b"]`, "bad.json": "{", "env.json": `{"A":"1"}`}
	read := func(name string) ([]byte, error) {
		if v, ok := files[name]; ok {
			return []byte(v), nil
		}
		return nil, errors.New("no such file")
	}
	stdin := func() ([]byte, error) { return []byte(`[80,443]`), nil }
	tests := []struct {
		pairs []string
		want  map[string]any
		err   string
	}{
		{pairs: []string{`argv:=["sh","-c","echo [1]"]`}, want: map[string]any{"argv": []any{"sh", "-c", "echo [1]"}}},
		{pairs: []string{`env:={"A":"1"}`, "count:=3", "ratio:=0.5", "force:=false", `path:="x y"`},
			want: map[string]any{"env": map[string]any{"A": "1"}, "count": int64(3), "ratio": 0.5, "force": false, "path": "x y"}},
		{pairs: []string{"ratio:=2"}, want: map[string]any{"ratio": int64(2)}},
		{pairs: []string{"count:=2.0"}, want: map[string]any{"count": 2.0}},
		{pairs: []string{"maybe:=null"}, want: map[string]any{"maybe": nil}},
		{pairs: []string{"anyting:=[1,{}]"}, want: map[string]any{"anyting": []any{int64(1), map[string]any{}}}},
		{pairs: []string{"argv:=@list.json", "env:=@env.json"}, want: map[string]any{"argv": []any{"a", "b"}, "env": map[string]any{"A": "1"}}},
		{pairs: []string{"ports:=@-"}, want: map[string]any{"ports": []any{int64(80), int64(443)}}},
		{pairs: []string{"argv:=x"}, err: "argument argv: the value is not valid JSON"},
		{pairs: []string{"argv:=@bad.json"}, err: "argument argv: the file is not valid JSON"},
		{pairs: []string{"argv:=@nofile"}, err: "argument argv: no such file"},
		{pairs: []string{"argv:={}"}, err: "argument argv: the value is an object (array expected)"},
		{pairs: []string{"env:=[]"}, err: "argument env: the value is an array (object expected)"},
		{pairs: []string{"count:=\"3\""}, err: "argument count: the value is a string (integer expected)"},
		{pairs: []string{"count:=1.5"}, err: "argument count: the value is a number (integer expected)"},
		{pairs: []string{"force:=1"}, err: "argument force: the value is an integer (boolean expected)"},
		{pairs: []string{"path:=3"}, err: "argument path: the value is an integer (string expected)"},
		{pairs: []string{"count:=null"}, err: "argument count: the value is null (integer expected)"},
		{pairs: []string{"argv=a", `argv:=["b"]`}, err: "argument argv: KEY=VALUE and argv:=JSON cannot be mixed"},
		{pairs: []string{`argv:=["b"]`, "argv=a"}, err: "argument argv: KEY=VALUE and argv:=JSON cannot be mixed"},
		{pairs: []string{`argv:=["b"]`, `argv:=["c"]`}, err: "cannot be given twice"},
		{pairs: []string{`bogus:=1`}, err: "unknown argument \"bogus\""},
		{pairs: []string{`:=1`}, err: "not KEY=VALUE or KEY:=JSON"},
	}
	for _, tt := range tests {
		got, _, err := buildArgsHints(s, nil, tt.pairs, read, stdin)
		if tt.err != "" {
			if err == nil || !strings.Contains(err.Error(), tt.err) {
				t.Errorf("%q: error = %v, want %q", tt.pairs, err, tt.err)
			}
			continue
		}
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%q = %#v, %v; want %#v", tt.pairs, got, err, tt.want)
		}
	}
}

func TestBuildArgsJSONStdinOnce(t *testing.T) {
	s, _ := parseSchema(testSchema)
	stdin := func() ([]byte, error) { return []byte(`[]`), nil }
	_, _, err := buildArgsHints(s, nil, []string{"argv:=@-", "ports=@-"}, nil, stdin)
	if err == nil || !strings.Contains(err.Error(), "standard input is already read by argv=@-") {
		t.Errorf("error = %v", err)
	}
	_, _, err = buildArgsHints(s, nil, []string{"argv:=@-"}, nil, nil)
	if err == nil || !strings.Contains(err.Error(), "already read by --json -") {
		t.Errorf("error = %v", err)
	}
}

func TestBuildArgsStringListHint(t *testing.T) {
	s, _ := parseSchema(testSchema)
	for _, c := range []struct {
		pairs []string
		hint  bool
	}{
		{[]string{`argv=["a","b"]`}, true},
		{[]string{`argv=[]`}, true},
		{[]string{`argv=[1,2]`}, false}, // not strings
		{[]string{`argv=[a`}, false},    // not JSON
		{[]string{`argv=echo ["a"]`}, false},
		{[]string{`path=["a"]`}, false}, // not a list of strings
		{[]string{`ports=[1]`}, false},
	} {
		got, hints, err := buildArgsHints(s, nil, c.pairs, nil, nil)
		if err != nil {
			t.Fatal(err)
		}
		if (len(hints) == 1) != c.hint || len(hints) > 1 {
			t.Errorf("%q: hints = %q", c.pairs, hints)
		}
		if c.hint {
			if !strings.Contains(hints[0], "argv:=") {
				t.Errorf("hint = %q", hints[0])
			}
			// The value stays one element.
			if l, _ := got["argv"].([]any); len(l) != 1 {
				t.Errorf("argv = %#v", got["argv"])
			}
		}
	}
}
