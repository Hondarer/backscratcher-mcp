package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

func completeLine(t *testing.T, cur string, words ...string) []string {
	t.Helper()
	var out, errOut bytes.Buffer
	code := root().Run(append([]string{"__complete", "--cur=" + cur}, words...), cmdline.IO{Stdout: &out, Stderr: &errOut})
	if code != 0 || errOut.Len() != 0 {
		t.Fatalf("__complete %v: exit %d, stderr %q", words, code, errOut.String())
	}
	return strings.Fields(out.String())
}

// The candidates come from the real table of commands and the FlagSet of each command.
func TestCompletionOfTheRealCommands(t *testing.T) {
	dir, err := os.MkdirTemp("", "rc")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	t.Setenv("BACKSCRATCHER_SESSION_DIR", filepath.Join(dir, "s"))
	t.Setenv("BACKSCRATCHER_SESSION", "")

	commands := completeLine(t, "")
	for _, c := range root().Commands {
		if c.Hidden {
			if slices.Contains(commands, c.Name) {
				t.Errorf("the hidden command %s is offered", c.Name)
			}
			continue
		}
		if !slices.Contains(commands, c.Name) {
			t.Errorf("command %s is not offered: %v", c.Name, commands)
		}
	}
	for _, name := range []string{"completion", "call", "tools", "session"} {
		if !slices.Contains(commands, name) {
			t.Errorf("%s is not offered", name)
		}
	}
	var help bytes.Buffer
	root().PrintHelp(&help)
	if strings.Contains(help.String(), "__complete") {
		t.Error("the help lists the hidden command")
	}

	for _, tc := range []struct {
		words []string
		cur   string
		want  string
	}{
		{[]string{"call", "fs_read"}, "--json-e", "--json-errors"},
		{[]string{"doctor"}, "--con", "--connect"},
		{[]string{"call", "fs_read"}, "--pr", "--pretty"},
		{[]string{"call", "fs_read"}, "--fi", "--field"},
		{[]string{"session", "start"}, "--rec", "--reconnect"},
		{[]string{"session", "start"}, "--verb", "--verbose"},
		{[]string{"bridge"}, "--forward-local-deny-p", "--forward-local-deny-private"},
		{[]string{"tools"}, "--sch", "--schema"},
		{[]string{"session"}, "sta", "start"},
		{[]string{"call"}, "fs_rea", "fs_read"},
		{[]string{"call", "fs_read"}, "pa", "path="},
	} {
		if got := completeLine(t, tc.cur, tc.words...); !slices.Contains(got, tc.want) {
			t.Errorf("%v %q: %v does not offer %s", tc.words, tc.cur, got, tc.want)
		}
	}
	// ssh and scp hand their arguments to the real programs: completion must not run them.
	if got := completeLine(t, "-", "ssh"); len(got) != 0 {
		t.Errorf("ssh: %v", got)
	}
}

// Every command that is not a pass-through prints its help (and so its options) without side effects.
func TestEveryCommandHasHelpForCompletion(t *testing.T) {
	for _, c := range root().Commands {
		if c.Hidden || slices.Contains([]string{"ssh", "scp", "connect"}, c.Name) {
			continue
		}
		var out, errOut bytes.Buffer
		if code := root().Run([]string{c.Name, "--help"}, cmdline.IO{Stdout: &out, Stderr: &errOut}); code != 0 || !strings.HasPrefix(out.String(), "usage:") {
			t.Errorf("%s --help: exit %d, %q", c.Name, code, out.String())
		}
	}
}
