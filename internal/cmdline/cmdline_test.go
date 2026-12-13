package cmdline

import (
	"bytes"
	"fmt"
	"io"
	"slices"
	"strings"
	"testing"
)

func TestExitCodes(t *testing.T) {
	// Non-zero codes stay within 1 to 125, and 3 is never used: Windows abort() exits with 3.
	codes := []int{ExitOK, ExitFailure, ExitUsage, ExitNoSession, ExitInterrupted}
	if slices.Contains(codes, 3) {
		t.Fatal("exit code 3 is reserved for Windows abort()")
	}
	for _, code := range codes {
		if code < 0 || code > 125 {
			t.Errorf("exit code %d is outside 0 to 125", code)
		}
	}
	if ExitOK != 0 || ExitFailure != 1 || ExitUsage != 2 || ExitNoSession != 4 || ExitInterrupted != 5 {
		t.Fatalf("exit codes = %v, want 0, 1, 2, 4, 5", codes)
	}
}

func TestGroupRun(t *testing.T) {
	var ran []string
	g := &Group{
		Prog:  "backscratcher demo",
		Usage: "usage: backscratcher demo COMMAND\n\nDemo commands.\n",
		Commands: []Command{
			{Name: "one", Summary: "the first", Run: func(args []string, cio IO) int {
				ran = append([]string{"one"}, args...)
				fmt.Fprintln(cio.Stdout, "one:"+strings.Join(args, ","))
				return ExitOK
			}},
			{Name: "two", Summary: "the second", Run: func(args []string, cio IO) int {
				ran = append([]string{"two"}, args...)
				fmt.Fprintln(cio.Stderr, "two failed")
				return ExitFailure
			}},
		},
		Options: func(w io.Writer) { fmt.Fprintln(w, "  -mcp\n    \tserve MCP") },
	}

	t.Run("dispatch", func(t *testing.T) {
		ran = nil
		stdout, stderr, code := runGroup(g, "one", "a", "b")
		if code != ExitOK || !slices.Equal(ran, []string{"one", "a", "b"}) {
			t.Fatalf("code=%d ran=%v", code, ran)
		}
		if stdout != "one:a,b\n" || stderr != "" {
			t.Fatalf("stdout=%q stderr=%q", stdout, stderr)
		}
	})

	t.Run("command exit code", func(t *testing.T) {
		_, stderr, code := runGroup(g, "two")
		if code != ExitFailure {
			t.Fatalf("code=%d, want %d", code, ExitFailure)
		}
		if !strings.Contains(stderr, "two failed") {
			t.Fatalf("stderr=%q", stderr)
		}
	})

	t.Run("help", func(t *testing.T) {
		for _, arg := range []string{"help", "-h", "--help", "-help"} {
			stdout, stderr, code := runGroup(g, arg)
			if code != ExitOK {
				t.Fatalf("%s: code=%d, want %d", arg, code, ExitOK)
			}
			if stderr != "" {
				t.Fatalf("%s: stderr=%q", arg, stderr)
			}
			for _, want := range []string{"usage: backscratcher demo COMMAND", "commands:", "one", "the first", "two", "the second", "Run 'backscratcher demo help COMMAND'", "options:", "-mcp"} {
				if !strings.Contains(stdout, want) {
					t.Errorf("%s: help missing %q\n%s", arg, want, stdout)
				}
			}
		}
	})

	t.Run("help command", func(t *testing.T) {
		for _, args := range [][]string{{"help", "one"}, {"--help", "one"}, {"-h", "one"}, {"-help", "one"}} {
			ran = nil
			stdout, stderr, code := runGroup(g, args...)
			if code != ExitOK || stderr != "" {
				t.Fatalf("%v: code=%d stderr=%q", args, code, stderr)
			}
			if !slices.Equal(ran, []string{"one", "--help"}) || stdout != "one:--help\n" {
				t.Fatalf("%v: ran=%v stdout=%q", args, ran, stdout)
			}
		}
	})

	t.Run("unknown command", func(t *testing.T) {
		stdout, stderr, code := runGroup(g, "nope")
		if code != ExitUsage || stdout != "" {
			t.Fatalf("code=%d stdout=%q, want exit %d", code, stdout, ExitUsage)
		}
		if !strings.Contains(stderr, `unknown command "nope"`) || !strings.Contains(stderr, "Run 'backscratcher demo --help'") {
			t.Fatalf("stderr=%q", stderr)
		}
	})

	t.Run("help unknown command", func(t *testing.T) {
		_, stderr, code := runGroup(g, "help", "nope")
		if code != ExitUsage || !strings.Contains(stderr, `unknown command "nope"`) {
			t.Fatalf("code=%d stderr=%q", code, stderr)
		}
	})

	t.Run("missing command", func(t *testing.T) {
		stdout, stderr, code := runGroup(g)
		if code != ExitUsage || stdout != "" || !strings.Contains(stderr, "a command is required") {
			t.Fatalf("code=%d stdout=%q stderr=%q", code, stdout, stderr)
		}
	})

	t.Run("default", func(t *testing.T) {
		var got []string
		g.Default = func(args []string, cio IO) int {
			got = append([]string(nil), args...)
			fmt.Fprintln(cio.Stdout, "default")
			return ExitOK
		}
		t.Cleanup(func() { g.Default = nil })
		stdout, _, code := runGroup(g, "nope", "-x")
		if code != ExitOK || stdout != "default\n" || !slices.Equal(got, []string{"nope", "-x"}) {
			t.Fatalf("unknown: code=%d stdout=%q got=%v", code, stdout, got)
		}
		stdout, _, code = runGroup(g)
		if code != ExitOK || stdout != "default\n" || len(got) != 0 {
			t.Fatalf("empty: code=%d stdout=%q got=%#v", code, stdout, got)
		}
		ran = nil
		_, _, code = runGroup(g, "one")
		if code != ExitOK || !slices.Equal(ran, []string{"one"}) {
			t.Fatalf("named command bypassed Default: code=%d ran=%v", code, ran)
		}
	})
}

func TestParse(t *testing.T) {
	t.Run("help", func(t *testing.T) {
		for _, args := range [][]string{{"help"}, {"help", "ignored"}, {"-h"}, {"--help"}, {"-help"}} {
			fs, _, _ := exampleFlags(false)
			stdout, stderr, pos, code, ok := parseFlags(fs, args)
			if ok || code != ExitOK || stderr != "" || pos != nil {
				t.Fatalf("%v: ok=%v code=%d pos=%v stderr=%q", args, ok, code, pos, stderr)
			}
			for _, want := range []string{"usage: backscratcher example", "options:", "-name", "-v"} {
				if !strings.Contains(stdout, want) {
					t.Errorf("%v: help missing %q\n%s", args, want, stdout)
				}
			}
		}
	})

	t.Run("unknown flag", func(t *testing.T) {
		for _, interleave := range []bool{false, true} {
			fs, _, _ := exampleFlags(interleave)
			stdout, stderr, pos, code, ok := parseFlags(fs, []string{"-unknown"})
			if ok || code != ExitUsage || pos != nil || stdout != "" {
				t.Fatalf("interleave=%v: ok=%v code=%d pos=%v stdout=%q", interleave, ok, code, pos, stdout)
			}
			if !strings.Contains(stderr, "not defined") || !strings.Contains(stderr, "Run 'backscratcher example --help'") {
				t.Fatalf("interleave=%v: stderr=%q", interleave, stderr)
			}
		}
	})

	t.Run("non-interleaved stops at the first positional", func(t *testing.T) {
		fs, verbose, name := exampleFlags(false)
		_, stderr, pos, code, ok := parseFlags(fs, []string{"-v", "-name", "zed", "cmd", "-v", "--", "-x"})
		if !ok || code != ExitOK || stderr != "" {
			t.Fatalf("ok=%v code=%d stderr=%q", ok, code, stderr)
		}
		if !*verbose || *name != "zed" || !slices.Equal(pos, []string{"cmd", "-v", "--", "-x"}) {
			t.Fatalf("verbose=%v name=%q pos=%v", *verbose, *name, pos)
		}
	})

	t.Run("non-interleaved double dash", func(t *testing.T) {
		fs, verbose, _ := exampleFlags(false)
		_, stderr, pos, code, ok := parseFlags(fs, []string{"-v", "--", "-not", "cmd"})
		if !ok || code != ExitOK || stderr != "" || !*verbose || !slices.Equal(pos, []string{"-not", "cmd"}) {
			t.Fatalf("ok=%v code=%d verbose=%v pos=%v stderr=%q", ok, code, *verbose, pos, stderr)
		}
	})
}

func TestParseInterleaved(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		wantPos []string
		wantV   bool
		wantN   string
		wantErr string
	}{
		{name: "flags between positionals", args: []string{"a", "-v", "b", "-name", "zed", "c"}, wantPos: []string{"a", "b", "c"}, wantV: true, wantN: "zed"},
		{name: "value that looks like a flag", args: []string{"a", "-name", "-zed", "b"}, wantPos: []string{"a", "b"}, wantN: "-zed"},
		{name: "double dash keeps later dash args", args: []string{"file", "--", "-v", "-name", "zed"}, wantPos: []string{"file", "-v", "-name", "zed"}},
		{name: "double dash at the start", args: []string{"--", "-v", "-x"}, wantPos: []string{"-v", "-x"}},
		{name: "double dash only", args: []string{"--"}, wantPos: nil},
		{name: "second double dash is positional", args: []string{"-v", "--", "--", "-name"}, wantPos: []string{"--", "-name"}, wantV: true},
		{name: "flags before double dash", args: []string{"-v", "-name", "zed", "--", "-v", "-name"}, wantPos: []string{"-v", "-name"}, wantV: true, wantN: "zed"},
		{name: "interleaved flags before double dash", args: []string{"a", "-v", "b", "-name", "zed", "--", "-v", "c"}, wantPos: []string{"a", "b", "-v", "c"}, wantV: true, wantN: "zed"},
		{name: "equals value is double dash", args: []string{"-name=--", "a", "-v"}, wantPos: []string{"a"}, wantV: true, wantN: "--"},
		{name: "no args", args: nil, wantPos: nil},
		{name: "double dash ends options before a flag value", args: []string{"-name", "--", "zed"}, wantErr: "flag needs an argument"},
		{name: "unknown flag between positionals", args: []string{"a", "-unknown", "b"}, wantErr: "not defined"},
		{name: "help after a positional", args: []string{"a", "--help"}, wantErr: "help"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			fs, verbose, name := exampleFlags(true)
			stdout, stderr, pos, code, ok := parseFlags(fs, tc.args)
			if tc.wantErr == "help" {
				if ok || code != ExitOK || stderr != "" || !strings.Contains(stdout, "usage: backscratcher example") {
					t.Fatalf("ok=%v code=%d stdout=%q stderr=%q", ok, code, stdout, stderr)
				}
				return
			}
			if tc.wantErr != "" {
				if ok || code != ExitUsage || stdout != "" || !strings.Contains(stderr, tc.wantErr) {
					t.Fatalf("ok=%v code=%d stdout=%q stderr=%q, want %q", ok, code, stdout, stderr, tc.wantErr)
				}
				if !strings.Contains(stderr, "Run 'backscratcher example --help'") {
					t.Fatalf("stderr=%q", stderr)
				}
				return
			}
			if !ok || code != ExitOK || stderr != "" || stdout != "" {
				t.Fatalf("ok=%v code=%d stdout=%q stderr=%q", ok, code, stdout, stderr)
			}
			if *verbose != tc.wantV || *name != tc.wantN || !slices.Equal(pos, tc.wantPos) {
				t.Fatalf("verbose=%v name=%q pos=%v, want verbose=%v name=%q pos=%v", *verbose, *name, pos, tc.wantV, tc.wantN, tc.wantPos)
			}
		})
	}
}

func exampleFlags(interleave bool) (*Flags, *bool, *string) {
	fs := NewFlags("backscratcher example", "usage: backscratcher example [options] [ARG ...]\n\nExample command.\n")
	fs.Interleave = interleave
	verbose := fs.Bool("v", false, "verbose")
	name := fs.String("name", "", "a name")
	return fs, verbose, name
}

func parseFlags(fs *Flags, args []string) (stdout, stderr string, pos []string, code int, ok bool) {
	var out, err bytes.Buffer
	pos, code, ok = fs.Parse(args, IO{Stdout: &out, Stderr: &err})
	return out.String(), err.String(), pos, code, ok
}

func runGroup(g *Group, args ...string) (stdout, stderr string, code int) {
	var out, err bytes.Buffer
	code = g.Run(args, IO{Stdout: &out, Stderr: &err})
	return out.String(), err.String(), code
}
