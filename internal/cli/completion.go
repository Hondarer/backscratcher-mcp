package cli

import (
	"context"
	"embed"
	"fmt"
	"io"
	"regexp"
	"slices"
	"sort"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/bridge"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/session"
	targettools "github.com/hondarer/backscratcher-mcp/internal/tools"
	"github.com/hondarer/backscratcher-mcp/internal/version"
)

// The completion scripts are thin: they pass the words of the command line to the hidden command
// backscratcher __complete and offer its output, one candidate per line. All candidate logic is
// in this file.

//go:embed completion/*
var completionScripts embed.FS

// completionShells maps the shell names to their script files.
var completionShells = []struct{ name, file string }{
	{"bash", "completion/backscratcher.bash"},
	{"zsh", "completion/backscratcher.zsh"},
	{"fish", "completion/backscratcher.fish"},
	{"powershell", "completion/backscratcher.ps1"},
}

const completionUsage = `usage: backscratcher completion bash|zsh|fish|powershell

Print the completion script of a shell to standard output. The script completes the commands and
options of backscratcher and, for backscratcher call and backscratcher tools, the tool names
and (for call) the argument names as KEY=. The tools come from the session that call would use
(--session NAME on the command line, the first one when there are several, $BACKSCRATCHER_SESSION,
else "default") when it is running, and from the tools built into backscratcher otherwise
(bridge tools have no argument keys in the built-in list). Completion never starts a session and
waits at most 0.4 seconds for it.

Load the script (see the documentation for details):

  bash        add to ~/.bashrc:                 source <(backscratcher completion bash)
  zsh         add to ~/.zshrc (after compinit): source <(backscratcher completion zsh)
  fish        run once:                         backscratcher completion fish > ~/.config/fish/completions/backscratcher.fish
  powershell  add to $PROFILE:                  backscratcher completion powershell | Out-String | Invoke-Expression

Exit status: 0 success, 2 wrong usage (no shell or an unknown shell).
`

// Completion runs backscratcher completion and returns the exit code.
func Completion(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher completion", completionUsage)
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	if len(rest) == 0 {
		return fs.Fail(cio, "a shell is required (bash, zsh, fish or powershell)")
	}
	if len(rest) > 1 {
		return fs.Fail(cio, "unexpected argument %q", rest[1])
	}
	for _, sh := range completionShells {
		if sh.name == rest[0] {
			b, err := completionScripts.ReadFile(sh.file)
			if err != nil {
				fmt.Fprintf(cio.Stderr, "backscratcher completion: %v\n", err)
				return cmdline.ExitFailure
			}
			_, _ = cio.Stdout.Write(b)
			return cmdline.ExitOK
		}
	}
	return fs.Fail(cio, "unknown shell %q (use bash, zsh, fish or powershell)", rest[0])
}

// sessionWait is how long the running session may take to list its tools. The rest of the time
// is left for the built-in list, which answers when the session does not.
const sessionWait = 400 * time.Millisecond

// Complete returns the hidden command backscratcher __complete --cur=WORD [WORD ...]. WORD are
// the words of the command line after the program name and before the word being completed, and
// --cur holds the word being completed (possibly empty; it is an option so that a shell that
// drops empty arguments still passes it). root returns the table of commands to complete. The
// candidates are written one per line; nothing is written when there are none, which lets the
// shell fall back to file names. The exit status is always 0.
func Complete(root func() *cmdline.Group) func([]string, cmdline.IO) int {
	return func(args []string, cio cmdline.IO) int {
		cur := ""
		if len(args) > 0 && strings.HasPrefix(args[0], "--cur=") {
			cur, args = strings.TrimPrefix(args[0], "--cur="), args[1:]
		}
		// Only the session can make completion wait, and it is given sessionWait. The rest is local
		// work (the help of the commands, the built-in tool list), which always finishes, so it has no
		// limit of its own: a limit there would drop every candidate on a slow machine.
		c := &completer{root: root(), sessionTools: sessionToolList, sessionWait: sessionWait}
		for _, s := range c.candidates(args, cur) {
			fmt.Fprintln(cio.Stdout, s)
		}
		return cmdline.ExitOK
	}
}

// toolInfo is a tool as completion needs it.
type toolInfo struct {
	name string
	keys []string // top-level keys of the input schema
}

// completer computes the candidates for a command line.
type completer struct {
	root *cmdline.Group
	// sessionTools lists the tools of the running session, or fails when it does not run.
	sessionTools func(ctx context.Context, name string) ([]toolInfo, error)
	sessionWait  time.Duration
}

// option is an option of a command, as its help lists it.
type option struct {
	name  string
	value bool // takes a value
}

// commandHelp is what the help of a command (or group) says that completion needs.
type commandHelp struct {
	commands []string // for a group
	options  []option
}

var optionLine = regexp.MustCompile(`^  --?([A-Za-z0-9][A-Za-z0-9._-]*)(?: (\S+))?$`)

// helpOf reads the commands and options from the help of the command at path. The options come
// from the command's FlagSet, which prints them with PrintDefaults. The help of the commands in
// passThrough is never requested: ssh and scp would run the program, and the help of connect has no
// list of options to read.
func (c *completer) helpOf(path []string) commandHelp {
	var h commandHelp
	if len(path) > 0 && slices.Contains(passThrough, path[0]) {
		return h
	}
	var out strings.Builder
	c.root.Run(append(slices.Clone(path), "--help"), cmdline.IO{Stdin: strings.NewReader(""), Stdout: &out, Stderr: io.Discard})
	section := ""
	for line := range strings.SplitSeq(out.String(), "\n") {
		switch {
		case line == "commands:" || line == "options:":
			section = strings.TrimSuffix(line, ":")
			continue
		case line == "":
			section = ""
			continue
		}
		switch section {
		case "commands":
			if f := strings.Fields(line); len(f) > 0 && strings.HasPrefix(line, "  ") {
				h.commands = append(h.commands, f[0])
			}
		case "options":
			if m := optionLine.FindStringSubmatch(line); m != nil {
				h.options = append(h.options, option{name: m[1], value: m[2] != ""})
			}
		}
	}
	return h
}

// passThrough are the commands that do not use cmdline.Flags: ssh and scp hand every argument to
// another program, and connect parses its arguments itself (package routeproxy).
var passThrough = []string{"ssh", "scp", "connect"}

func (h commandHelp) option(name string) (option, bool) {
	for _, o := range h.options {
		if o.name == name {
			return o, true
		}
	}
	return option{}, false
}

// candidates returns the sorted candidates for cur, after the words.
func (c *completer) candidates(words []string, cur string) []string {
	var path []string // the commands the words select
	h := c.helpOf(nil)
	var positional []string // words of the command that are not options
	helpMode := false       // after "help"
	sessionOpt := ""
	curIsValue := false // the last word is an option that takes a value, so cur is that value
	for i := 0; i < len(words); i++ {
		w := words[i]
		if w == "--" {
			positional = append(positional, words[i+1:]...)
			break
		}
		if len(w) > 1 && w[0] == '-' {
			name, value, hasValue := strings.Cut(strings.TrimLeft(w, "-"), "=")
			if hasValue {
				if name == "session" && sessionOpt == "" {
					sessionOpt = value // with several --session, the first one
				}
				continue
			}
			if o, known := h.option(name); known && o.value {
				if i+1 < len(words) {
					if name == "session" && sessionOpt == "" {
						sessionOpt = words[i+1]
					}
					i++
				} else {
					curIsValue = true
				}
			}
			continue
		}
		if len(positional) == 0 && len(h.commands) > 0 {
			if w == "help" {
				helpMode = true
				continue
			}
			if !helpMode && slices.Contains(h.commands, w) {
				path = append(path, w)
				h = c.helpOf(path)
				continue
			}
		}
		positional = append(positional, w)
	}
	// The word before cur is an option that takes a value: no candidates (the shell completes
	// file names).
	if curIsValue {
		return nil
	}
	switch {
	case strings.HasPrefix(cur, "-"):
		var out []string
		for _, o := range h.options {
			out = append(out, "--"+o.name)
		}
		return filter(out, cur)
	case len(h.commands) > 0 && len(positional) == 0 && helpMode:
		return filter(h.commands, cur)
	case len(h.commands) > 0 && len(positional) == 0:
		return filter(append(slices.Clone(h.commands), "help"), cur)
	}
	if len(path) == 1 && (path[0] == "call" || path[0] == "tools") {
		return c.toolCandidates(path[0], positional, cur, sessionOpt)
	}
	return nil
}

// toolCandidates completes the tool name and, for call, the argument keys.
func (c *completer) toolCandidates(command string, positional []string, cur, sessionOpt string) []string {
	if strings.Contains(cur, "=") {
		return nil // the value of an argument
	}
	list := c.toolList(sessionOpt)
	if command == "tools" || len(positional) == 0 {
		var out []string
		for _, t := range list {
			if command == "tools" && slices.Contains(positional, t.name) {
				continue
			}
			out = append(out, t.name)
		}
		return filter(out, cur)
	}
	var keys []string
	for _, t := range list {
		if t.name == positional[0] {
			keys = t.keys
		}
	}
	var out []string
	for _, k := range keys {
		given := false
		for _, p := range positional[1:] {
			if strings.HasPrefix(p, k+"=") || strings.HasPrefix(p, k+":=") {
				given = true
			}
		}
		if !given {
			out = append(out, k+"=")
		}
	}
	return filter(out, cur)
}

// toolList returns the tools of the session that call would use when it is running, and the
// tools built into backscratcher otherwise.
func (c *completer) toolList(sessionOpt string) []toolInfo {
	ctx, cancel := context.WithTimeout(context.Background(), c.sessionWait)
	defer cancel()
	if list, err := c.sessionTools(ctx, session.Name(sessionOpt)); err == nil && len(list) > 0 {
		return list
	}
	return builtinToolList()
}

// builtinToolList returns the tools of the target (all groups, all OSes) and of the bridge.
func builtinToolList() []toolInfo {
	var out []toolInfo
	seen := map[string]bool{}
	defs, _ := targettools.Definitions()
	for _, t := range defs {
		out = append(out, toolInfo{t.Name, schemaKeys(t.InputSchema)})
		seen[t.Name] = true
	}
	if names, err := bridge.ToolNames(); err == nil {
		for _, n := range names {
			if !seen[n] {
				out = append(out, toolInfo{name: n})
			}
		}
	}
	return out
}

// sessionToolList asks the running session for its tools. It never starts a session.
func sessionToolList(ctx context.Context, name string) ([]toolInfo, error) {
	conn, err := session.Dial(name)
	if err != nil {
		return nil, err
	}
	if d, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(d)
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "backscratcher-completion", Version: version.Version}, nil)
	cs, err := client.Connect(ctx, &mcp.IOTransport{Reader: conn, Writer: conn}, nil)
	if err != nil {
		conn.Close()
		return nil, err
	}
	defer cs.Close()
	var out []toolInfo
	for t, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return nil, err
		}
		out = append(out, toolInfo{t.Name, schemaKeys(t.InputSchema)})
	}
	return out, nil
}

// schemaKeys returns the sorted top-level property names of an input schema.
func schemaKeys(v any) []string {
	s, err := parseSchema(v)
	if err != nil {
		return nil
	}
	keys := make([]string, 0, len(s.Properties))
	for k := range s.Properties {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// filter returns the sorted distinct candidates that start with prefix.
func filter(candidates []string, prefix string) []string {
	var out []string
	for _, s := range candidates {
		if strings.HasPrefix(s, prefix) {
			out = append(out, s)
		}
	}
	sort.Strings(out)
	return slices.Compact(out)
}
