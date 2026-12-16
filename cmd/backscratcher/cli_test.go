package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

// Every subcommand prints explicit help and the version to standard output with exit status 0,
// and a usage error to standard error with exit status 2; a missing session is exit status 4.
func TestCommandLineConventions(t *testing.T) {
	// The socket path must fit a Unix domain socket, so the session directory is short (macOS
	// gives a long TMPDIR and an even longer t.TempDir).
	dir, err := os.MkdirTemp("", "rh")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(dir) })
	t.Setenv("BACKSCRATCHER_SESSION_DIR", filepath.Join(dir, "s"))
	t.Setenv("BACKSCRATCHER_SESSION", "")
	t.Setenv("BACKSCRATCHER_SSH_PASSWORD_DIR", filepath.Join(t.TempDir(), "pw"))
	const (
		help  = "help"  // usage text on standard output, nothing on standard error
		usage = "usage" // a message and the usage lines on standard error, nothing on standard output
		fail  = "fail"  // a message on standard error, nothing on standard output
	)
	for _, tt := range []struct {
		args []string
		code int
		kind string
		want string // in the output that kind names
	}{
		{nil, cmdline.ExitUsage, usage, "usage: backscratcher --mcp"},
		{[]string{"help"}, 0, help, "commands:"},
		{[]string{"-h"}, 0, help, "-allow-path"},
		{[]string{"--help"}, 0, help, "connect"},
		{[]string{"version"}, 0, help, "backscratcher "},
		{[]string{"--version"}, 0, help, "backscratcher "},
		{[]string{"version", "--help"}, 0, help, "usage: backscratcher version"},
		{[]string{"nosuch"}, cmdline.ExitUsage, usage, `unknown command "nosuch"`},
		{[]string{"--read-only"}, cmdline.ExitUsage, usage, "--mcp is required"},
		{[]string{"--mcp", "--no-such-option"}, cmdline.ExitUsage, usage, "no-such-option"},
		{[]string{"--mcp", "--timeout", "soon"}, cmdline.ExitUsage, usage, "timeout"},
		{[]string{"--mcp", "extra"}, cmdline.ExitUsage, usage, "unexpected argument"},
		{[]string{"help", "session"}, 0, help, "usage: backscratcher session COMMAND"},
		{[]string{"help", "nosuch"}, cmdline.ExitUsage, usage, `unknown command "nosuch"`},

		{[]string{"profile", "help"}, 0, help, "usage: backscratcher profile COMMAND"},
		{[]string{"profile", "show", "--help"}, 0, help, "usage: backscratcher profile show"},
		{[]string{"profile", "nosuch"}, cmdline.ExitUsage, usage, `unknown command "nosuch"`},
		{[]string{"register", "--help"}, 0, help, "usage: backscratcher register"},
		{[]string{"register"}, cmdline.ExitUsage, usage, "--agent is required"},
		{[]string{"bridge", "help"}, 0, help, "usage: backscratcher bridge"},
		{[]string{"bridge", "--help"}, 0, help, "-forward-local"},
		{[]string{"bridge"}, cmdline.ExitUsage, usage, "COMMAND is required"},
		{[]string{"bridge", "--no-such-option", "--", "ssh"}, cmdline.ExitUsage, usage, "no-such-option"},
		{[]string{"bridge", "--forward-local", "bad", "--", "ssh"}, cmdline.ExitUsage, usage, "forward-local"},
		{[]string{"bridge", "--forward-allow-local", "*", "--", "ssh"}, cmdline.ExitUsage, usage, "forward-allow-local"},
		{[]string{"bridge", "--allow-local-path", "/tmp", "--", "ssh"}, cmdline.ExitUsage, usage, "allow-local-path"},
		{[]string{"bridge", "--forward-local-allow-host", "unix:/x", "--", "ssh"}, cmdline.ExitUsage, usage, "TCP"},

		{[]string{"session"}, cmdline.ExitUsage, usage, "a command is required"},
		{[]string{"session", "help"}, 0, help, "status"},
		{[]string{"session", "nosuch"}, cmdline.ExitUsage, usage, `unknown command "nosuch"`},
		{[]string{"session", "list", "--help"}, 0, help, "usage: backscratcher session list"},
		{[]string{"session", "list", "extra"}, cmdline.ExitUsage, usage, "unexpected argument"},
		{[]string{"session", "start", "help"}, 0, help, "--detach"},
		{[]string{"session", "start"}, cmdline.ExitUsage, usage, "COMMAND is required"},
		{[]string{"session", "start", "--session", "bad name", "--", "ssh"}, cmdline.ExitUsage, usage, "bad name"},
		{[]string{"session", "status", "--session", "nobody"}, cmdline.ExitNoSession, fail, `no session "nobody"`},
		{[]string{"session", "stop", "--session", "nobody"}, cmdline.ExitNoSession, fail, `no session "nobody"`},
		{[]string{"session", "status", "--name", "nobody"}, cmdline.ExitUsage, usage, "name"},

		{[]string{"call", "help"}, 0, help, "usage: backscratcher call"},
		{[]string{"call", "--help"}, 0, help, "--json"},
		{[]string{"call", "fs_read", "-h"}, 0, help, "--json"},
		{[]string{"call"}, cmdline.ExitUsage, usage, "TOOL is required"},
		{[]string{"call", "--session", "x", "fs_read"}, cmdline.ExitUsage, usage, "TOOL must come first"},
		{[]string{"call", "fs_read", "--no-such-option"}, cmdline.ExitUsage, usage, "no-such-option"},
		{[]string{"call", "fs_read", "--session", "nobody"}, cmdline.ExitNoSession, fail, `no session "nobody"`},
		{[]string{"tools", "help"}, 0, help, "usage: backscratcher tools"},
		{[]string{"tools", "--no-such-option"}, cmdline.ExitUsage, usage, "no-such-option"},
		{[]string{"tools", "--session", "nobody"}, cmdline.ExitNoSession, fail, `no session "nobody"`},

		{[]string{"ssh-pass", "help"}, 0, help, "usage: backscratcher ssh-pass"},
		{[]string{"ssh-pass", "set", "--help"}, 0, help, "--stdin"},
		{[]string{"ssh-pass", "nosuch"}, cmdline.ExitUsage, usage, `unknown command "nosuch"`},
		{[]string{"ssh-pass", "set"}, cmdline.ExitUsage, usage, "USER@HOST is required"},
		{[]string{"ssh-pass", "delete", "nobody@nowhere"}, cmdline.ExitFailure, fail, "no password"},

		{[]string{"remote-dns"}, cmdline.ExitUsage, usage, "a command is required"},
		{[]string{"remote-dns", "--help"}, 0, help, "usage: backscratcher remote-dns"},
		{[]string{"remote-dns", "help"}, 0, help, "cleanup"},
		{[]string{"help", "remote-dns"}, 0, help, "usage: backscratcher remote-dns"},
		{[]string{"remote-dns", "nosuch"}, cmdline.ExitUsage, usage, `unknown command "nosuch"`},
		{[]string{"remote-dns", "cleanup", "--help"}, 0, help, "usage: backscratcher remote-dns cleanup"},
		{[]string{"remote-dns", "cleanup", "extra"}, cmdline.ExitUsage, usage, "unexpected argument"},

		{[]string{"connect", "help"}, 0, help, "usage: backscratcher connect"},
		{[]string{"connect", "--help"}, 0, help, "usage: backscratcher connect"},
		{[]string{"connect", "-V"}, 0, help, "Version "},
		{[]string{"connect", "-h"}, 0, help, "usage: backscratcher connect"},
		{[]string{"connect", "target", "22"}, cmdline.ExitUsage, usage, "-H is required"},
	} {
		var out, errOut bytes.Buffer
		code := root().Run(tt.args, cmdline.IO{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut})
		name := strings.Join(tt.args, " ")
		if code != tt.code {
			t.Errorf("%q: exit %d, want %d (stderr %q)", name, code, tt.code, errOut.String())
			continue
		}
		switch tt.kind {
		case help:
			if !strings.Contains(out.String(), tt.want) || errOut.Len() != 0 {
				t.Errorf("%q: stdout %q, stderr %q; want %q on standard output", name, out.String(), errOut.String(), tt.want)
			}
		case usage, fail:
			if out.Len() != 0 || !strings.Contains(errOut.String(), tt.want) {
				t.Errorf("%q: stdout %q, stderr %q; want %q on standard error", name, out.String(), errOut.String(), tt.want)
			}
			if tt.kind == usage && !strings.Contains(errOut.String(), "usage: ") {
				t.Errorf("%q: stderr %q lacks the usage lines", name, errOut.String())
			}
		}
	}
}

// The help of the root command lists every command of the table except the hidden ones.
func TestRootHelpListsTheCommands(t *testing.T) {
	var out bytes.Buffer
	root().PrintHelp(&out)
	for _, c := range root().Commands {
		if c.Hidden {
			continue
		}
		if !strings.Contains(out.String(), "\n  "+c.Name+" ") {
			t.Errorf("help lacks %s:\n%s", c.Name, out.String())
		}
	}
}
