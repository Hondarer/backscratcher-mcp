package sshpass

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/term"
)

const usage = `usage: backscratcher ssh-pass COMMAND [options] [ARGS...]

Store SSH login passwords per USER@HOST. USER@HOST is what ssh shows in its prompt
"USER@HOST's password:" or "(USER@HOST) Password:": the user name and the host name after
~/.ssh/config is applied (HostName, or HostKeyAlias when set). The host name is not
case-sensitive.

The stored passwords are supplied to ssh through SSH_ASKPASS by backscratcher bridge and
backscratcher session start, and by the wrappers "backscratcher ssh [SSH ARGS...]" and
"backscratcher scp [SCP ARGS...]". Links or copies of backscratcher named ssh and scp in a
directory of their own run the same wrappers (for VS Code's remote.SSH.path). OpenSSH 8.5 or
later is required; for earlier versions see BACKSCRATCHER_SSH_ASKPASS_LEGACY in the
documentation.

The password directory is BACKSCRATCHER_SSH_PASSWORD_DIR, or the default per-user directory.

Exit status: 0 success, 1 failure, 2 wrong usage, 5 interrupted.
`

const setUsage = `usage: backscratcher ssh-pass set [--stdin] USER@HOST

Store the password for USER@HOST, prompted on the terminal without echo, or read from the first
line of standard input with --stdin.
`

const deleteUsage = `usage: backscratcher ssh-pass delete USER@HOST

Remove the stored password for USER@HOST.
`

const listUsage = `usage: backscratcher ssh-pass list

List the USER@HOST that have a stored password, marking those that a server rejected (they
are not sent again).
`

const dirUsage = `usage: backscratcher ssh-pass dir

Show the directory that holds the passwords (BACKSCRATCHER_SSH_PASSWORD_DIR, or the default
per-user directory).
`

// Main runs backscratcher ssh-pass with the arguments after "ssh-pass" and returns the exit code.
func Main(args []string, cio cmdline.IO) int {
	g := cmdline.Group{Prog: "backscratcher ssh-pass", Usage: usage, Commands: []cmdline.Command{
		{Name: "set", Summary: "store the password for USER@HOST", Run: setMain},
		{Name: "delete", Summary: "remove the stored password for USER@HOST", Run: deleteMain},
		{Name: "list", Summary: "list the USER@HOST that have a stored password", Run: listMain},
		{Name: "dir", Summary: "show the directory that holds the passwords", Run: dirMain},
	}}
	return g.Run(args, cio)
}

// parse parses the options of a command that takes want positional arguments.
func parse(fs *cmdline.Flags, args []string, want int, cio cmdline.IO) ([]string, int, bool) {
	fs.Interleave = true
	pos, code, ok := fs.Parse(args, cio)
	switch {
	case !ok:
		return nil, code, false
	case len(pos) < want:
		return nil, fs.Fail(cio, "USER@HOST is required"), false
	case len(pos) > want:
		return nil, fs.Fail(cio, "unexpected argument %q", pos[want]), false
	}
	return pos, cmdline.ExitOK, true
}

// fail prints err and returns its exit code: 5 for an interrupted prompt, otherwise 1.
func fail(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "backscratcher ssh-pass: %v\n", err)
	if errors.Is(err, term.ErrInterrupted) {
		return cmdline.ExitInterrupted
	}
	return cmdline.ExitFailure
}

func setMain(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher ssh-pass set", setUsage)
	fromStdin := fs.Bool("stdin", false, "read the password from the first line of standard input")
	pos, code, ok := parse(fs, args, 1, cio)
	if !ok {
		return code
	}
	norm, err := NormalizeKey(pos[0])
	if err != nil {
		return fs.Fail(cio, "%v", err)
	}
	var pw string
	if *fromStdin {
		line, err := bufio.NewReader(cio.Stdin).ReadString('\n')
		if err != nil && !errors.Is(err, io.EOF) {
			return fail(cio.Stderr, err)
		}
		pw = strings.TrimRight(line, "\r\n")
	} else {
		var ok bool
		pw, ok, err = term.PromptPassword(fmt.Sprintf("Password for %s: ", norm))
		switch {
		case err != nil:
			return fail(cio.Stderr, err)
		case !ok:
			return fail(cio.Stderr, errors.New("a terminal is required to enter the password (or use --stdin)"))
		}
	}
	if err := Set(norm, pw); err != nil {
		return fail(cio.Stderr, err)
	}
	return cmdline.ExitOK
}

func deleteMain(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher ssh-pass delete", deleteUsage)
	pos, code, ok := parse(fs, args, 1, cio)
	if !ok {
		return code
	}
	if _, err := NormalizeKey(pos[0]); err != nil {
		return fs.Fail(cio, "%v", err)
	}
	found, err := Delete(pos[0])
	if err != nil {
		return fail(cio.Stderr, err)
	}
	if !found {
		return fail(cio.Stderr, fmt.Errorf("no password is stored for %s", pos[0]))
	}
	return cmdline.ExitOK
}

func listMain(args []string, cio cmdline.IO) int {
	if _, code, ok := parse(cmdline.NewFlags("backscratcher ssh-pass list", listUsage), args, 0, cio); !ok {
		return code
	}
	keys, err := List()
	if err != nil {
		return fail(cio.Stderr, err)
	}
	for _, k := range keys {
		if Rejected(k) {
			fmt.Fprintf(cio.Stdout, "%s\trejected (replace it with ssh-pass set)\n", k)
		} else {
			fmt.Fprintln(cio.Stdout, k)
		}
	}
	return cmdline.ExitOK
}

func dirMain(args []string, cio cmdline.IO) int {
	if _, code, ok := parse(cmdline.NewFlags("backscratcher ssh-pass dir", dirUsage), args, 0, cio); !ok {
		return code
	}
	d, err := Dir()
	if err != nil {
		return fail(cio.Stderr, err)
	}
	fmt.Fprintln(cio.Stdout, d)
	return cmdline.ExitOK
}
