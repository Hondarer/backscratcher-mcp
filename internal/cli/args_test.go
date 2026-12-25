package cli

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

var testSchema = map[string]any{
	"type": "object",
	"properties": map[string]any{
		"path":    map[string]any{"type": "string"},
		"count":   map[string]any{"type": "integer"},
		"ratio":   map[string]any{"type": "number"},
		"force":   map[string]any{"type": "boolean"},
		"argv":    map[string]any{"type": "array", "items": map[string]any{"type": "string"}},
		"ports":   map[string]any{"type": "array", "items": map[string]any{"type": "integer"}},
		"env":     map[string]any{"type": "object"},
		"maybe":   map[string]any{"type": []any{"null", "integer"}},
		"anyting": map[string]any{},
	},
}

func TestBuildArgs(t *testing.T) {
	s, err := parseSchema(testSchema)
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{"a.txt": "line 1\nline 2\n", "env.json": `{"A":"1"}`, "bad.json": "x"}
	read := func(name string) ([]byte, error) {
		if v, ok := files[name]; ok {
			return []byte(v), nil
		}
		return nil, errors.New("no such file")
	}
	tests := []struct {
		base  map[string]any
		pairs []string
		want  map[string]any
		err   string
	}{
		{pairs: []string{"path=/tmp/a b", "count=3", "ratio=0.5", "force=true", "maybe=7"},
			want: map[string]any{"path": "/tmp/a b", "count": int64(3), "ratio": 0.5, "force": true, "maybe": int64(7)}},
		{pairs: []string{"path=a=b"}, want: map[string]any{"path": "a=b"}},
		{pairs: []string{"path="}, want: map[string]any{"path": ""}},
		{pairs: []string{"argv=sh", "argv=-c", "argv=echo [1]"}, want: map[string]any{"argv": []any{"sh", "-c", "echo [1]"}}},
		{pairs: []string{"ports=[80,443]", "env={\"A\":\"1\"}"}, want: map[string]any{"ports": []any{int64(80), int64(443)}, "env": map[string]any{"A": "1"}}},
		{pairs: []string{"path=@a.txt", "env=@env.json", "argv=@a.txt"}, want: map[string]any{"path": "line 1\nline 2\n", "env": map[string]any{"A": "1"}, "argv": []any{"line 1\nline 2\n"}}},
		{pairs: []string{"path=@@literal"}, want: map[string]any{"path": "@literal"}},
		{pairs: []string{"anyting=12", "maybe=1"}, want: map[string]any{"anyting": int64(12), "maybe": int64(1)}},
		{pairs: []string{"anyting=[9007199254740993,0.5]"}, want: map[string]any{"anyting": []any{int64(9007199254740993), 0.5}}},
		{pairs: []string{"anyting=plain words"}, want: map[string]any{"anyting": "plain words"}},
		{base: map[string]any{"path": "x", "count": 1.0}, pairs: []string{"count=2"}, want: map[string]any{"path": "x", "count": int64(2)}},
		{pairs: []string{"bogus=1"}, err: "unknown argument \"bogus\"; the tool takes: anyting, argv, count"},
		{pairs: []string{"novalue"}, err: "not KEY=VALUE"},
		{pairs: []string{"=x"}, err: "not KEY=VALUE"},
		{pairs: []string{"count=x"}, err: "not an integer"},
		{pairs: []string{"ratio=x"}, err: "not a number"},
		{pairs: []string{"force=yes"}, err: "not true or false"},
		{pairs: []string{"env=x"}, err: "not JSON (object expected)"},
		{pairs: []string{"env=@bad.json"}, err: "the file is not JSON"},
		{pairs: []string{"path=@missing"}, err: "no such file"},
		{pairs: []string{"path=a", "path=b"}, err: "more than once"},
	}
	for _, tc := range tests {
		got, _, err := buildArgsHints(s, tc.base, tc.pairs, read, nil)
		if tc.err != "" {
			if err == nil || !strings.Contains(err.Error(), tc.err) {
				t.Errorf("%v: error %v, want %q", tc.pairs, err, tc.err)
			}
			continue
		}
		if err != nil {
			t.Errorf("%v: %v", tc.pairs, err)
			continue
		}
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%v: got %#v, want %#v", tc.pairs, got, tc.want)
		}
	}
}

// KEY=@FILE and KEY=@- refuse bytes that are not UTF-8, which JSON would replace with U+FFFD.
func TestBuildArgsRefusesInvalidUTF8(t *testing.T) {
	s, err := parseSchema(testSchema)
	if err != nil {
		t.Fatal(err)
	}
	binary := string([]byte{0x89, 'P', 'N', 'G', 0xff, 0xfe})
	read := func(string) ([]byte, error) { return []byte(binary), nil }
	stdin := func() ([]byte, error) { return []byte(binary), nil }
	for _, pairs := range [][]string{{"path=@logo.png"}, {"argv=@logo.png"}, {"env=@logo.png"}, {"anyting=@logo.png"}, {"path=@-"}} {
		_, _, err := buildArgsHints(s, nil, pairs, read, stdin)
		if err == nil || !strings.Contains(err.Error(), "not valid UTF-8") || !strings.Contains(err.Error(), "transfer_push") {
			t.Errorf("%v: %v", pairs, err)
		}
	}
}

func TestBuildArgsReadsStandardInput(t *testing.T) {
	s, err := parseSchema(testSchema)
	if err != nil {
		t.Fatal(err)
	}
	read := func(name string) ([]byte, error) { return []byte("file " + name), nil }
	stdin := func() ([]byte, error) { return []byte("from stdin\n"), nil }
	got, _, err := buildArgsHints(s, nil, []string{"path=@-", "argv=@./-"}, read, stdin)
	if err != nil {
		t.Fatal(err)
	}
	if want := map[string]any{"path": "from stdin\n", "argv": []any{"file ./-"}}; !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, want %#v", got, want)
	}
	if got, _, err := buildArgsHints(s, nil, []string{"env=@-"}, read, func() ([]byte, error) { return []byte(`{"A":"1"}`), nil }); err != nil || !reflect.DeepEqual(got["env"], map[string]any{"A": "1"}) {
		t.Fatalf("JSON from stdin: %#v, %v", got, err)
	}
	if _, _, err := buildArgsHints(s, nil, []string{"path=@-", "argv=@-"}, read, stdin); err == nil || !strings.Contains(err.Error(), "already read by path=@-") {
		t.Errorf("two @-: %v", err)
	}
	if _, _, err := buildArgsHints(s, nil, []string{"path=@-"}, read, nil); err == nil || !strings.Contains(err.Error(), "already read by --json -") {
		t.Errorf("@- with --json -: %v", err)
	}
}

// --json keeps the exact value of integers beyond the precision of float64.
func TestReadArgsFileKeepsIntegers(t *testing.T) {
	args, err := readArgsFile("-", func() ([]byte, error) { return []byte(`{"n": 9007199254740993, "r": 0.5, "a": [1]}`), nil })
	if err != nil {
		t.Fatal(err)
	}
	if args["n"] != int64(9007199254740993) || args["r"] != 0.5 || !reflect.DeepEqual(args["a"], []any{int64(1)}) {
		t.Errorf("args = %#v", args)
	}
	for _, bad := range []string{`null`, `[1]`, `{"a": 1} {}`, `{`} {
		if _, err := readArgsFile("-", func() ([]byte, error) { return []byte(bad), nil }); err == nil {
			t.Errorf("%s: no error", bad)
		}
	}
}

func TestFirstSentence(t *testing.T) {
	for in, want := range map[string]string{
		"Read a file. Line mode: more.": "Read a file.",
		"No period":                     "No period",
		"Spans\n  lines. Next.":         "Spans lines.",
		"Version 1.2 is fine. Next.":    "Version 1.2 is fine.",
	} {
		if got := firstSentence(in); got != want {
			t.Errorf("firstSentence(%q) = %q, want %q", in, got, want)
		}
	}
}
