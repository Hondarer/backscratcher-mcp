package main

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"flag"
	"io"
	"reflect"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

func b64JSON(t *testing.T, enc *base64.Encoding, v any) string {
	t.Helper()
	data, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return enc.EncodeToString(data)
}

// --args-b64 is replaced in its place by the options it holds, alongside ordinary options, more
// than once, as one argument or two, with or without padding and with both Base64 alphabets.
func TestExpandArgsB64(t *testing.T) {
	// "?>" and "~?" give "+" and "/" in standard Base64 and "-" and "_" in URL-safe Base64; the
	// single element needs padding.
	special := []string{"?>~?"}
	if s := b64JSON(t, base64.StdEncoding, special); !strings.ContainsAny(s, "+/") || !strings.HasSuffix(s, "=") {
		t.Fatalf("test value %q lacks + or / or padding", s)
	}
	for _, tc := range []struct {
		name string
		args []string
		want []string
	}{
		{"with other options", []string{"--mcp", "--args-b64", b64JSON(t, base64.RawURLEncoding, []string{"--init-command", "call a b"}), "--read-only"},
			[]string{"--mcp", "--init-command", "call a b", "--read-only"}},
		{"several", []string{"--args-b64", b64JSON(t, base64.RawURLEncoding, []string{"--mcp"}), "--tools", "all", "--args-b64", b64JSON(t, base64.RawURLEncoding, []string{"--allow-path", "/a b"})},
			[]string{"--mcp", "--tools", "all", "--allow-path", "/a b"}},
		{"= form", []string{"--mcp", "--args-b64=" + b64JSON(t, base64.RawURLEncoding, []string{"--no-log"})},
			[]string{"--mcp", "--no-log"}},
		{"single hyphen", []string{"--mcp", "-args-b64", b64JSON(t, base64.RawURLEncoding, []string{"--no-log"})},
			[]string{"--mcp", "--no-log"}},
		{"standard with padding", []string{"--args-b64", b64JSON(t, base64.StdEncoding, special)}, special},
		{"standard without padding", []string{"--args-b64", b64JSON(t, base64.RawStdEncoding, special)}, special},
		{"URL-safe with padding", []string{"--args-b64", b64JSON(t, base64.URLEncoding, special)}, special},
		{"URL-safe without padding", []string{"--args-b64", b64JSON(t, base64.RawURLEncoding, special)}, special},
		{"empty array", []string{"--mcp", "--args-b64", b64JSON(t, base64.RawURLEncoding, []string{})}, []string{"--mcp"}},
		{"value of another option is kept", []string{"--mcp", "--init-command=--args-b64"}, []string{"--mcp", "--init-command=--args-b64"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := expandArgsB64(tc.args)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(got, tc.want) && !(len(got) == 0 && len(tc.want) == 0) {
				t.Fatalf("expandArgsB64(%q) = %q, want %q", tc.args, got, tc.want)
			}
		})
	}
}

// Each error of --args-b64 is a usage error: one message line and exit status 2.
func TestArgsB64Errors(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		want string
	}{
		{"not Base64", []string{"--mcp", "--args-b64", "!!!"}, "not Base64"},
		{"bad padding", []string{"--mcp", "--args-b64", "WyJ4Il0==="}, "not Base64"},
		{"not JSON", []string{"--mcp", "--args-b64", base64.RawURLEncoding.EncodeToString([]byte("--mcp"))}, "not a JSON array of strings"},
		{"not an array", []string{"--mcp", "--args-b64", b64JSON(t, base64.RawURLEncoding, "--mcp")}, "not a JSON array of strings"},
		{"null", []string{"--mcp", "--args-b64", b64JSON(t, base64.RawURLEncoding, nil)}, "not a JSON array of strings"},
		{"number element", []string{"--mcp", "--args-b64", b64JSON(t, base64.RawURLEncoding, []any{"--max-output", 2048})}, "element 2 is not a string"},
		{"null element", []string{"--mcp", "--args-b64", b64JSON(t, base64.RawURLEncoding, []any{nil})}, "element 1 is not a string"},
		{"nested", []string{"--mcp", "--args-b64", b64JSON(t, base64.RawURLEncoding, []string{"--args-b64", "x"})}, "cannot be nested"},
		{"nested = form", []string{"--mcp", "--args-b64", b64JSON(t, base64.RawURLEncoding, []string{"--args-b64=x"})}, "cannot be nested"},
		{"no value", []string{"--mcp", "--args-b64"}, "--args-b64 needs a value"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := expandArgsB64(tc.args); err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("expandArgsB64(%q) error = %v, want %q", tc.args, err, tc.want)
			}
			var out, errOut bytes.Buffer
			code := root().Run(tc.args, cmdline.IO{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut})
			first, _, _ := strings.Cut(errOut.String(), "\n")
			if code != cmdline.ExitUsage || out.Len() != 0 || !strings.Contains(first, tc.want) {
				t.Fatalf("exit %d, stdout %q, stderr %q; want exit 2 and %q on the first line", code, out.String(), errOut.String(), tc.want)
			}
		})
	}
}

// Values that shells change (spaces, quotes, $, \, newlines, non-ASCII) come back unchanged
// through args encode, then args decode or --args-b64.
func TestArgsEncodeRoundTrip(t *testing.T) {
	opts := []string{
		"--init-command", `call "C:\x y\a.cmd" 'q' $HOME %PATH% \"`,
		"--allow-path", "/srv/a b\nc\td",
		"--deny-command", "日本語 ü <&>",
		"--redact-pattern", "",
	}
	run := func(args ...string) (string, string, int) {
		var out, errOut bytes.Buffer
		code := root().Run(args, cmdline.IO{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut})
		return out.String(), errOut.String(), code
	}
	out, errOut, code := run(append([]string{"args", "encode", "--"}, opts...)...)
	if code != 0 || errOut != "" || strings.Count(out, "\n") != 1 || !strings.HasSuffix(out, "\n") {
		t.Fatalf("encode: exit %d, stdout %q, stderr %q", code, out, errOut)
	}
	encoded := strings.TrimSuffix(out, "\n")
	if strings.ContainsAny(encoded, "+/=") {
		t.Fatalf("encode printed %q; want URL-safe Base64 without padding", encoded)
	}

	out, errOut, code = run("args", "decode", encoded)
	if code != 0 || errOut != "" {
		t.Fatalf("decode: exit %d, stderr %q", code, errOut)
	}
	lines := strings.Split(strings.TrimSuffix(out, "\n"), "\n")
	if len(lines) != len(opts) {
		t.Fatalf("decode printed %d lines, want %d: %q", len(lines), len(opts), out)
	}
	for i, line := range lines {
		var s string
		if err := json.Unmarshal([]byte(line), &s); err != nil || s != opts[i] {
			t.Errorf("line %d = %s (%v), want the JSON string of %q", i+1, line, err, opts[i])
		}
	}

	expanded, err := expandArgsB64([]string{"--mcp", "--args-b64", encoded})
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(expanded, append([]string{"--mcp"}, opts...)) {
		t.Fatalf("expanded = %q", expanded)
	}
	fs := flag.NewFlagSet("backscratcher", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	cfg, _, err := parseFlags(fs, expanded)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.InitCommand != opts[1] || len(cfg.Policy.AllowPaths) != 1 || cfg.Policy.AllowPaths[0] != opts[3] || cfg.Policy.DenyCommands[0] != opts[5] {
		t.Fatalf("config = %+v", cfg)
	}
}

func TestArgsCommandLine(t *testing.T) {
	valid := encodeArgs([]string{"--mcp"})
	for _, tt := range []struct {
		args   []string
		code   int
		stdout string
		stderr string
	}{
		{[]string{"help", "args"}, 0, "usage: backscratcher args encode", ""},
		{[]string{"args", "--help"}, 0, "decode", ""},
		{[]string{"args", "encode", "--help"}, 0, "usage: backscratcher args encode", ""},
		{[]string{"args", "decode", "--help"}, 0, "usage: backscratcher args decode", ""},
		{[]string{"args", "encode", "--", "--help"}, 0, encodeArgs([]string{"--help"}), ""},
		{[]string{"args"}, cmdline.ExitUsage, "", "a command is required"},
		{[]string{"args", "encode"}, cmdline.ExitUsage, "", "-- is required"},
		{[]string{"args", "encode", "--mcp"}, cmdline.ExitUsage, "", "-- is required"},
		{[]string{"args", "encode", "--"}, cmdline.ExitUsage, "", "OPTION is required"},
		{[]string{"args", "decode"}, cmdline.ExitUsage, "", "STRING is required"},
		{[]string{"args", "decode", valid, "x"}, cmdline.ExitUsage, "", "unexpected argument"},
		{[]string{"args", "decode", "!!!"}, cmdline.ExitUsage, "", "not Base64"},
		{[]string{"args", "decode", b64JSON(t, base64.RawURLEncoding, map[string]string{})}, cmdline.ExitUsage, "", "not a JSON array of strings"},
		{[]string{"args", "decode", b64JSON(t, base64.RawURLEncoding, []any{true})}, cmdline.ExitUsage, "", "not a string"},
		{[]string{"args", "decode", b64JSON(t, base64.RawURLEncoding, []string{"--args-b64", valid})}, cmdline.ExitUsage, "", "cannot be nested"},
	} {
		var out, errOut bytes.Buffer
		code := root().Run(tt.args, cmdline.IO{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut})
		name := strings.Join(tt.args, " ")
		if code != tt.code || !strings.Contains(out.String(), tt.stdout) || !strings.Contains(errOut.String(), tt.stderr) ||
			(tt.stdout == "" && out.Len() != 0) || (tt.stderr == "" && errOut.Len() != 0) {
			t.Errorf("%q: exit %d, stdout %q, stderr %q; want exit %d, %q, %q", name, code, out.String(), errOut.String(), tt.code, tt.stdout, tt.stderr)
		}
	}
}
