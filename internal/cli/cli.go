package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/signal"
	"slices"
	"strings"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/session"
	"github.com/hondarer/backscratcher-mcp/internal/version"
)

// Exit codes of backscratcher call and backscratcher tools (see cmdline).
const (
	exitOK          = cmdline.ExitOK
	exitToolError   = cmdline.ExitFailure     // the tool reported an error
	exitUsage       = cmdline.ExitUsage       // wrong usage, including an unknown tool or argument
	exitSession     = cmdline.ExitNoSession   // no session, or the session or target connection was lost
	exitInterrupted = cmdline.ExitInterrupted // interrupted; the call was cancelled on the target
)

const callUsage = `usage: backscratcher call TOOL [--session NAME] [--json FILE] [--quiet] [KEY=VALUE | KEY:=JSON ...]

Call a tool of a running backscratcher session (see backscratcher session --help) and print the
tool's JSON result on one line. TOOL comes first, so that agent permission rules can allow
"backscratcher call fs_read" separately from other tools. List the tools with backscratcher tools.

Arguments:
  KEY=VALUE     converted to the type of KEY in the tool's input schema: strings as they are,
                integers, numbers and true/false to their types, arrays and objects as JSON.
                For an array of strings, repeat KEY=VALUE to add one element each time.
  KEY:=JSON     a JSON value (array, object, number, true/false, string), checked against
                the type of KEY. KEY:=@FILE reads the JSON from a file, KEY:=@- from standard
                input. For an array of strings, KEY:='["a","b"]' passes the array at once;
                KEY=VALUE and KEY:=JSON cannot be mixed for one KEY
  KEY=@FILE     the contents of a local file (JSON unless KEY takes a string); write @@ for a
                value that starts with @. The file must be UTF-8 text: send binary files
                with transfer_push, or pass base64 with encoding=base64
  KEY=@-        the same, read from standard input (one KEY per call, counting KEY:=@-; not with --json -).
                For a file named -, write @./-
  --json FILE   a JSON object with the arguments; "-" reads standard input. KEY=VALUE
                replaces its keys

Progress goes to standard error unless --quiet. Ctrl+C cancels the call on the target.

Arguments are checked against the whole input schema of the tool before it is called.

Exit status: 0 success, 1 the tool reported an error (printed to standard error), 2 wrong
usage (including arguments that do not fit the schema), 4 no session or the connection was
lost, 5 interrupted.

Example:
  backscratcher call exec_run command='uname -a'
  backscratcher call fs_write path=/tmp/a.txt content=@a.txt
  backscratcher call exec_run argv:='["sh","-c","echo hi"]'
  backscratcher call exec_run --json - <<'EOF'
  {"argv": ["sh", "-c", "echo \"$HOME\""]}
  EOF
`

const toolsUsage = `usage: backscratcher tools [--session NAME] [--schema] [--instructions] [TOOL ...]

List the tools of a running backscratcher session: one line per tool with its name and the
first sentence of its description. --schema prints the full descriptions and input schemas
as JSON; --instructions prints the usage notes an MCP client would receive. For detailed
help on the target, run: backscratcher call help_get

Exit status: 0 success, 1 failure, 2 wrong usage (including an unknown tool), 4 no session or
the connection was lost.
`

// Call runs backscratcher call and returns the exit code.
func Call(args []string, cio cmdline.IO) int {
	stdin, stdout, stderr := cio.Stdin, cio.Stdout, cio.Stderr
	fs := cmdline.NewFlags("backscratcher call", callUsage)
	fs.Interleave = true
	name := fs.String("session", "", "session name (default: $BACKSCRATCHER_SESSION or \"default\")")
	jsonFile := fs.String("json", "", "read the arguments as a JSON object from FILE (\"-\": standard input)")
	quiet := fs.Bool("quiet", false, "do not print progress and log messages")
	switch {
	case len(args) > 0 && cmdline.IsHelp(args[0]):
		fs.PrintHelp(stdout)
		return exitOK
	case len(args) == 0:
		return fs.Fail(cio, "TOOL is required")
	case strings.HasPrefix(args[0], "-"):
		return fs.Fail(cio, "TOOL must come first")
	}
	tool := args[0]
	pairs, code, ok := fs.Parse(args[1:], cio)
	if !ok {
		return code
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cs, code := connect(ctx, session.Name(*name), *quiet, stderr)
	if cs == nil {
		return code
	}
	defer cs.Close()

	t, err := findTool(ctx, cs, tool)
	if err != nil {
		return report(stderr, err)
	}
	s, err := parseSchema(t.InputSchema)
	if err != nil {
		fmt.Fprintf(stderr, "backscratcher call: input schema of %s: %v\n", tool, err)
		return exitSession
	}
	var base map[string]any
	if *jsonFile != "" {
		if base, err = readArgsFile(*jsonFile, func() ([]byte, error) { return io.ReadAll(stdin) }); err != nil {
			fmt.Fprintf(stderr, "backscratcher call: %v\n", err)
			return exitUsage
		}
	}
	readStdin := func() ([]byte, error) { return io.ReadAll(stdin) }
	if *jsonFile == "-" {
		readStdin = nil
	}
	callArgs, hints, err := buildArgsHints(s, base, pairs, os.ReadFile, readStdin)
	if err == nil {
		for _, h := range hints {
			fmt.Fprintf(stderr, "backscratcher call %s: %s\n", tool, h)
		}
		err = validateArgs(t.InputSchema, callArgs)
	}
	if err != nil {
		fmt.Fprintf(stderr, "backscratcher call %s: %v\n", tool, err)
		return exitUsage
	}

	params := &mcp.CallToolParams{Name: tool, Arguments: callArgs}
	if !*quiet {
		params.SetProgressToken("backscratcher-call")
	}
	res, err := cs.CallTool(ctx, params)
	if ctx.Err() != nil {
		fmt.Fprintf(stderr, "backscratcher call: interrupted; %s was cancelled on the target\n", tool)
		return exitInterrupted
	}
	if err != nil {
		return report(stderr, err)
	}
	if res.IsError {
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				fmt.Fprintln(stderr, tc.Text)
			}
		}
		return exitToolError
	}
	if err := printResult(stdout, res); err != nil {
		fmt.Fprintf(stderr, "backscratcher call: %v\n", err)
		return exitToolError
	}
	return exitOK
}

// Tools runs backscratcher tools and returns the exit code.
func Tools(args []string, cio cmdline.IO) int {
	stdout, stderr := cio.Stdout, cio.Stderr
	fs := cmdline.NewFlags("backscratcher tools", toolsUsage)
	fs.Interleave = true
	name := fs.String("session", "", "session name (default: $BACKSCRATCHER_SESSION or \"default\")")
	withSchema := fs.Bool("schema", false, "print full descriptions and input schemas as JSON")
	instructions := fs.Bool("instructions", false, "print the usage notes of the session")
	names, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	cs, code := connect(ctx, session.Name(*name), true, stderr)
	if cs == nil {
		return code
	}
	defer cs.Close()

	if *instructions {
		fmt.Fprintln(stdout, strings.TrimSpace(cs.InitializeResult().Instructions))
		return exitOK
	}
	var tools []*mcp.Tool
	for t, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return report(stderr, err)
		}
		if len(names) == 0 || slices.Contains(names, t.Name) {
			tools = append(tools, t)
		}
	}
	for _, n := range names {
		if !slices.ContainsFunc(tools, func(t *mcp.Tool) bool { return t.Name == n }) {
			fmt.Fprintf(stderr, "backscratcher tools: unknown tool %q\n", n)
			return exitUsage
		}
	}
	if *withSchema {
		type entry struct {
			Name        string `json:"name"`
			Description string `json:"description"`
			InputSchema any    `json:"inputSchema"`
		}
		out := make([]entry, 0, len(tools))
		for _, t := range tools {
			out = append(out, entry{t.Name, t.Description, t.InputSchema})
		}
		enc := json.NewEncoder(stdout)
		enc.SetEscapeHTML(false)
		enc.SetIndent("", "  ")
		_ = enc.Encode(out)
		return exitOK
	}
	width := 0
	for _, t := range tools {
		width = max(width, len(t.Name))
	}
	for _, t := range tools {
		fmt.Fprintf(stdout, "%-*s  %s\n", width, t.Name, firstSentence(t.Description))
	}
	return exitOK
}

// connect opens an MCP session with the named backscratcher session.
func connect(ctx context.Context, name string, quiet bool, stderr io.Writer) (*mcp.ClientSession, int) {
	conn, err := session.Dial(name)
	if err != nil {
		fmt.Fprintf(stderr, "backscratcher: %v\n", err)
		return nil, exitSession
	}
	copt := &mcp.ClientOptions{}
	if !quiet {
		copt.ProgressNotificationHandler = func(_ context.Context, req *mcp.ProgressNotificationClientRequest) {
			p := req.Params
			switch {
			case p.Message != "" && p.Total > 0:
				fmt.Fprintf(stderr, "progress: %s (%.0f/%.0f)\n", p.Message, p.Progress, p.Total)
			case p.Message != "":
				fmt.Fprintf(stderr, "progress: %s\n", p.Message)
			case p.Total > 0:
				fmt.Fprintf(stderr, "progress: %.0f/%.0f\n", p.Progress, p.Total)
			default:
				fmt.Fprintf(stderr, "progress: %.0f\n", p.Progress)
			}
		}
		copt.LoggingMessageHandler = func(_ context.Context, req *mcp.LoggingMessageRequest) {
			b, _ := json.Marshal(req.Params.Data)
			fmt.Fprintf(stderr, "log (%s): %s\n", req.Params.Level, b)
		}
	}
	client := mcp.NewClient(&mcp.Implementation{Name: "backscratcher-cli", Version: version.Version}, copt)
	cs, err := client.Connect(ctx, &mcp.IOTransport{Reader: conn, Writer: conn}, nil)
	if err != nil {
		conn.Close()
		fmt.Fprintf(stderr, "backscratcher: session %q: %v\n", name, err)
		return nil, exitSession
	}
	return cs, exitOK
}

// findTool returns the named tool of the session.
func findTool(ctx context.Context, cs *mcp.ClientSession, name string) (*mcp.Tool, error) {
	for t, err := range cs.Tools(ctx, nil) {
		if err != nil {
			return nil, err
		}
		if t.Name == name {
			return t, nil
		}
	}
	return nil, &usageError{fmt.Sprintf("unknown tool %q; list the tools with: backscratcher tools", name)}
}

type usageError struct{ msg string }

func (e *usageError) Error() string { return e.msg }

// report prints err and returns its exit code: errors the session or the tool returned are
// tool errors; anything else means the connection failed.
func report(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "backscratcher: %v\n", err)
	var ue *usageError
	var we *jsonrpc.Error
	switch {
	case errors.As(err, &ue):
		return exitUsage
	case errors.As(err, &we):
		return exitToolError
	}
	return exitSession
}

// printResult prints the structured result as one line of JSON, or the text content when the
// tool returns no structured result.
func printResult(w io.Writer, res *mcp.CallToolResult) error {
	if res.StructuredContent != nil {
		enc := json.NewEncoder(w)
		enc.SetEscapeHTML(false)
		return enc.Encode(res.StructuredContent)
	}
	for _, c := range res.Content {
		switch c := c.(type) {
		case *mcp.TextContent:
			if _, err := fmt.Fprintln(w, c.Text); err != nil {
				return err
			}
		default:
			b, err := json.Marshal(c)
			if err != nil {
				return err
			}
			if _, err := fmt.Fprintln(w, string(b)); err != nil {
				return err
			}
		}
	}
	return nil
}

// firstSentence returns the description up to the end of its first sentence.
func firstSentence(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if i := strings.Index(s, ". "); i >= 0 {
		return s[:i+1]
	}
	return s
}
