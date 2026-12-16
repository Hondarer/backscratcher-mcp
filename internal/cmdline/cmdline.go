// Package cmdline holds the conventions of the backscratcher command line: the exit codes, the
// tables of subcommands with their help, and the parsing of options. Every subcommand follows
// them, so that help, usage errors and exit codes behave the same everywhere. It depends on no
// other package of this module.
package cmdline

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"slices"
	"strings"
)

// Exit codes of every subcommand, including the server. Non-zero codes stay within 1 to 125 and
// 3 is never used: Windows abort() exits with 3.
const (
	ExitOK          = 0 // success; also explicit help and the version
	ExitFailure     = 1 // a failure while running, including an error reported by a tool
	ExitUsage       = 2 // wrong usage: an unknown option, command or tool, a bad value or missing argument
	ExitNoSession   = 4 // no session, or the connection to the session or the target was lost
	ExitInterrupted = 5 // interrupted (Ctrl+C) before the work ended; a call is cancelled on the target
)

// IO is the standard input, output and error of a command.
type IO struct {
	Stdin          io.Reader
	Stdout, Stderr io.Writer
}

// Command is one entry of a table of subcommands.
type Command struct {
	Name    string
	Summary string // one line for the list of commands
	Run     func(args []string, io IO) int
	// Hidden leaves the command out of the list of commands in the help (internal commands).
	Hidden bool
}

// IsHelp reports whether arg asks for help: help, -h, -help or --help.
func IsHelp(arg string) bool {
	return arg == "help" || arg == "-h" || arg == "-help" || arg == "--help"
}

// Group runs one of its commands, chosen by the first argument.
type Group struct {
	Prog     string // the command line up to the group, e.g. "backscratcher session"
	Usage    string // the help text before the list of commands; starts with "usage:" lines
	Commands []Command
	// Default runs when the first argument is not a command name (the server options of the root
	// command). Without it, a missing or unknown command is a usage error.
	Default func(args []string, io IO) int
	// Options, when set, prints the options of Default at the end of the help.
	Options func(w io.Writer)
}

// Run runs the command named by args[0] with the rest of args. "help" (or -h, --help) prints the
// help of the group to standard output; "help COMMAND" prints the help of COMMAND.
func (g *Group) Run(args []string, io IO) int {
	if len(args) > 0 && IsHelp(args[0]) {
		if len(args) > 1 {
			if c := g.find(args[1]); c != nil {
				return c.Run([]string{"--help"}, io)
			}
			return g.Fail(io, "unknown command %q", args[1])
		}
		g.PrintHelp(io.Stdout)
		return ExitOK
	}
	if len(args) > 0 {
		if c := g.find(args[0]); c != nil {
			return c.Run(args[1:], io)
		}
	}
	if g.Default != nil {
		return g.Default(args, io)
	}
	if len(args) == 0 {
		return g.Fail(io, "a command is required")
	}
	return g.Fail(io, "unknown command %q", args[0])
}

func (g *Group) find(name string) *Command {
	for i := range g.Commands {
		if g.Commands[i].Name == name {
			return &g.Commands[i]
		}
	}
	return nil
}

// PrintHelp writes the usage text, the list of commands and the options.
func (g *Group) PrintHelp(w io.Writer) {
	fmt.Fprint(w, g.Usage)
	fmt.Fprint(w, "\ncommands:\n")
	width := 0
	for _, c := range g.Commands {
		if !c.Hidden {
			width = max(width, len(c.Name))
		}
	}
	for _, c := range g.Commands {
		if c.Hidden {
			continue
		}
		fmt.Fprintf(w, "  %-*s  %s\n", width, c.Name, c.Summary)
	}
	fmt.Fprintf(w, "\nRun '%s help COMMAND' for the help of a command.\n", g.Prog)
	if g.Options != nil {
		fmt.Fprint(w, "\noptions:\n")
		g.Options(w)
	}
}

// Fail prints the message and the short usage of the group to standard error and returns ExitUsage.
func (g *Group) Fail(io IO, format string, a ...any) int {
	return fail(io.Stderr, g.Prog, synopsis(g.Usage), format, a...)
}

// Flags parses the options and arguments of one command.
type Flags struct {
	*flag.FlagSet
	prog string
	help string
	// Interleave accepts options after and between positional arguments ("--" ends the options).
	// Without it, the first positional argument ends the options, as for a command to run.
	Interleave bool
}

// NewFlags returns the flags of the command prog; help is its help text without the options and
// starts with "usage:" lines.
func NewFlags(prog, help string) *Flags {
	fs := flag.NewFlagSet(prog, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.Usage = func() {}
	return &Flags{FlagSet: fs, prog: prog, help: help}
}

// Parse parses args and returns the positional arguments with ok set. Otherwise it has printed
// the help to standard output (help, -h or --help; help only as the first argument) or a usage
// error to standard error, and returns the exit code with ok unset.
func (f *Flags) Parse(args []string, io IO) (positional []string, code int, ok bool) {
	if len(args) > 0 && args[0] == "help" {
		f.PrintHelp(io.Stdout)
		return nil, ExitOK, false
	}
	var err error
	if f.Interleave {
		positional, err = f.parseInterleaved(args)
	} else {
		err = f.FlagSet.Parse(args)
		positional = f.Args()
	}
	switch {
	case errors.Is(err, flag.ErrHelp):
		f.PrintHelp(io.Stdout)
		return nil, ExitOK, false
	case err != nil:
		return nil, f.Fail(io, "%v", err), false
	}
	return positional, ExitOK, true
}

func (f *Flags) parseInterleaved(args []string) ([]string, error) {
	// FlagSet.Parse consumes a "--" terminator and drops it, so the remainder
	// never starts with "--" and a later argument that starts with "-" is parsed
	// as a flag. Split "--" off before parsing. Flags stay interleaved before it,
	// and every argument after it is positional. The three-index slice keeps the
	// tail out of Parse's slice, whose capacity would otherwise reach past "--".
	var after []string
	if i := slices.Index(args, "--"); i >= 0 {
		after = args[i+1:]
		args = args[:i:i]
	}
	var positional []string
	for {
		if err := f.FlagSet.Parse(args); err != nil {
			return nil, err
		}
		rest := f.Args()
		if len(rest) == 0 {
			return append(positional, after...), nil
		}
		positional = append(positional, rest[0])
		args = rest[1:]
	}
}

// PrintHelp writes the help text and the options.
func (f *Flags) PrintHelp(w io.Writer) {
	fmt.Fprint(w, f.help)
	hasFlags := false
	f.VisitAll(func(*flag.Flag) { hasFlags = true })
	if hasFlags {
		fmt.Fprint(w, "\noptions:\n")
		f.SetOutput(w)
		f.PrintDefaults()
		f.SetOutput(io.Discard)
	}
}

// Fail prints the message and the short usage of the command to standard error and returns
// ExitUsage.
func (f *Flags) Fail(io IO, format string, a ...any) int {
	return fail(io.Stderr, f.prog, synopsis(f.help), format, a...)
}

// Usage prints a usage error for a command that parses its own arguments: the message, the
// usage lines of help and a pointer to the full help. It returns ExitUsage.
func Usage(stderr io.Writer, prog, help, format string, a ...any) int {
	return fail(stderr, prog, synopsis(help), format, a...)
}

func fail(stderr io.Writer, prog, synopsis, format string, a ...any) int {
	fmt.Fprintf(stderr, "%s: %s\n%sRun '%s --help' for details.\n", prog, fmt.Sprintf(format, a...), synopsis, prog)
	return ExitUsage
}

// synopsis returns the "usage:" lines at the start of help, up to the first blank line.
func synopsis(help string) string {
	head, _, _ := strings.Cut(help, "\n\n")
	if head == "" {
		return ""
	}
	return strings.TrimRight(head, "\n") + "\n"
}
