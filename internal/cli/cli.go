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
	"github.com/hondarer/backscratcher-mcp/internal/failure"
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

const callUsage = `usage: backscratcher call TOOL [--session NAME]... [--json FILE] [--json-errors] [--quiet] [--pretty] [--field KEY] [KEY=VALUE | KEY:=JSON ...]

Call a tool of a running backscratcher session (see backscratcher session --help) and print the
tool's JSON result on one line. TOOL comes first, so that agent permission rules can allow
"backscratcher call fs_read" separately from other tools. List the tools with backscratcher tools.

Arguments:
  KEY=VALUE     converted to the type of KEY in the tool's input schema: strings as they are,
                integers, numbers and true/false to their types, arrays and objects as JSON.
                For an array of strings, repeat KEY=VALUE to add one element each time.
  KEY:=JSON     a JSON value (array, object, number, true/false, string), checked against
                the type of KEY. KEY:=@FILE reads the UTF-8 JSON from a file, KEY:=@- from
                standard input. For an array of strings, KEY:='["a","b"]' passes the array at
                once; KEY=VALUE and KEY:=JSON cannot be mixed for one KEY
  KEY=@FILE     the contents of a local file (JSON unless KEY takes a string); write @@ for a
                value that starts with @. The file must be UTF-8 text: send binary files
                with transfer_push, or pass base64 with encoding=base64
  KEY=@-        the same, read from standard input (one KEY per call, counting KEY:=@-; not with --json -).
                For a file named -, write @./-
  --json FILE   a JSON object with the arguments; "-" reads standard input. KEY=VALUE and
                KEY:=JSON replace its keys

Output:
  --pretty      print the JSON result indented by 2 spaces (no HTML escaping)
  --field KEY   print only the top-level key KEY of the structured result: a string as it is
                (without quotes, with a trailing newline added if missing), any other value as
                JSON (indented with --pretty). A text-only result, a non-object structured
                result, or a missing KEY exits with status 1 and writes the reason (and
                available keys, if any) to standard error

Several sessions: repeat --session NAME (a comma is part of the name, not a separator) to call
a read-only tool in each session at once (up to 8 at a time). Every session must have the tool,
and it must be marked read-only (readOnlyHint); otherwise nothing is called and the exit status
is 2. This keeps one command from changing many targets by mistake. The output is one JSON
object keyed by session name; each value is what a single call prints as JSON (a text-only
result is a JSON string), and a session that failed has {"error": "..."}. --pretty indents the
whole object and --field KEY applies to each session's value (strings are JSON strings with no
added newline).

--json-errors suppresses progress and logs. A failure writes one JSON line with error, code
and retry to standard error. Individual failures after multi-session dispatch stay on stdout.
Progress and log messages go to standard error unless --quiet or --json-errors. Ctrl+C cancels the call on the
target.

Arguments are checked against the whole input schema of the tool before it is called.

Exit status: 0 success, 1 the tool reported an error (printed to standard error), 2 wrong
usage (including arguments that do not fit the schema), 4 no session or the connection was
lost, 5 interrupted. With --field, 1 also when the result has no such key or is not a JSON
object. With several sessions: 0 all succeeded, 1 any call failed (tool errors included),
2 wrong usage in any session (takes precedence over 4; nothing is called), 4 any session is
missing (nothing is called), 5 interrupted.

Example:
  backscratcher call exec_run command='uname -a'
  backscratcher call exec_run --field stdout command='uname -a'
  backscratcher call fs_write path=/tmp/a.txt content=@a.txt
  backscratcher call sys_get_info --session web1 --session web2 --pretty
  backscratcher call exec_run argv:='["sh","-c","echo hi"]'
  backscratcher call exec_run --json - <<'EOF'
  {"argv": ["sh", "-c", "echo \"$HOME\""]}
  EOF
`

const toolsUsage = `usage: backscratcher tools [--session NAME] [--schema] [--instructions] [TOOL ...]

List the tools of a running backscratcher session: one line per tool with its name and the
first sentence of its description. --schema prints the full descriptions and input schemas
as JSON; --instructions prints the usage notes an MCP client would receive (ignoring TOOL and
--schema). For detailed help on the target, run: backscratcher call help_get

Exit status: 0 success, 1 failure, 2 wrong usage (including an unknown tool), 4 no session or
the connection was lost.
`

// Call runs backscratcher call and returns the exit code.
func Call(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher call", callUsage)
	fs.Interleave = true
	structured := fs.Bool("json-errors", false, "emit structured error, code and retry fields and suppress progress")
	var sessions sessionList
	fs.Var(&sessions, "session", "session name (default: $BACKSCRATCHER_SESSION or \"default\"); repeat for several sessions (read-only tools only)")
	jsonFile := fs.String("json", "", "read the arguments as a JSON object from FILE (\"-\": standard input)")
	quiet := fs.Bool("quiet", false, "do not print progress and log messages")
	pretty := fs.Bool("pretty", false, "print the JSON result indented by 2 spaces")
	field := fs.String("field", "", "print only this top-level key of the structured result")
	switch {
	case len(args) > 0 && cmdline.IsHelp(args[0]):
		fs.PrintHelp(cio.Stdout)
		return exitOK
	case len(args) == 0:
		return fs.Fail(cio, "TOOL is required")
	case strings.HasPrefix(args[0], "-"):
		return fs.Fail(cio, "TOOL must come first")
	}
	tool := args[0]
	stderr := cio.Stderr
	var capture strings.Builder
	cio.Stderr = &capture
	pairs, code, ok := fs.Parse(args[1:], cio)
	if !ok && code == exitUsage {
		// A bad flag may precede --json-errors. Let the same parser consume
		// the remaining options, discarding any further diagnostics. The
		// interleaved parser already separated the positional tail after --.
		for rest := fs.Args(); len(rest) > 0; rest = fs.Args() {
			fs.Parse(rest, cmdline.IO{Stdout: io.Discard, Stderr: io.Discard})
			if len(fs.Args()) >= len(rest) {
				break
			}
		}
	}
	var detail *callError
	if *structured {
		detail = &callError{}
		*quiet = true
	} else {
		cio.Stderr = stderr
		if capture.Len() > 0 {
			fmt.Fprint(stderr, capture.String())
		}
	}
	if ok {
		code = runCall(cio, tool, sessions, pairs, *jsonFile, *quiet, *pretty, *field, detail)
	}
	if detail == nil {
		return code
	}
	if code != exitOK && (capture.Len() != 0 || code != exitToolError || detail.Code != "") {
		detail.Error = strings.TrimSpace(capture.String())
		if code == exitUsage {
			detail.Error, _, _ = strings.Cut(detail.Error, "\n")
		}
		if detail.Error == "" {
			detail.Error = "the tool reported an error"
		}
		if detail.Code == "" {
			detail.Info = defaultCause(code)
		}
		_ = encodeJSON(stderr, detail, false)
	}
	return code
}

type callError struct {
	failure.Info
	Error    string               `json:"error"`
	Sessions map[string]callError `json:"sessions,omitempty"`
}

func defaultCause(code int) failure.Info {
	if code == exitUsage {
		return failure.Reject(failure.Invalid)
	}
	if code == exitSession {
		return failure.Uncertain(failure.Disconnected)
	}
	return failure.Uncertain(failure.Unknown)
}

func runCall(cio cmdline.IO, tool string, sessions sessionList, pairs []string, jsonFile string, quiet, pretty bool, field string, detail *callError) int {
	stdin, stdout, stderr := cio.Stdin, cio.Stdout, cio.Stderr
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(sessions) > 1 {
		return callMulti(ctx, cio, tool, sessions, pairs, jsonFile, quiet, pretty, field, detail)
	}
	name := ""
	if len(sessions) == 1 {
		name = sessions[0]
	}
	cs, code := connect(ctx, session.Name(name), quiet, stderr)
	if cs == nil {
		return code
	}
	defer cs.Close()

	t, err := findTool(ctx, cs, tool)
	if err != nil {
		if detail != nil {
			detail.Info = reportCause(err)
		}
		return report(stderr, err)
	}
	s, err := parseSchema(t.InputSchema)
	if err != nil {
		if detail != nil {
			detail.Info = failure.Uncertain(failure.Unknown)
		}
		fmt.Fprintf(stderr, "backscratcher call: input schema of %s: %v\n", tool, err)
		return exitSession
	}
	var base map[string]any
	if jsonFile != "" {
		if base, err = readArgsFile(jsonFile, func() ([]byte, error) { return io.ReadAll(stdin) }); err != nil {
			fmt.Fprintf(stderr, "backscratcher call: %v\n", err)
			return exitUsage
		}
	}
	readStdin := func() ([]byte, error) { return io.ReadAll(stdin) }
	if jsonFile == "-" {
		readStdin = nil
	}
	callArgs, hints, err := buildArgsHints(s, base, pairs, os.ReadFile, readStdin)
	if err == nil {
		if detail != nil {
			hints = nil
		}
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
	if !quiet {
		params.SetProgressToken("backscratcher-call")
	}
	res, err := cs.CallTool(ctx, params)
	if ctx.Err() != nil {
		fmt.Fprintf(stderr, "backscratcher call: interrupted; %s was cancelled on the target\n", tool)
		return exitInterrupted
	}
	if err != nil {
		if detail != nil {
			detail.Info = reportCause(err)
		}
		return report(stderr, err)
	}
	if res.IsError {
		if detail != nil {
			detail.Info = failure.Result(res)
		}
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				fmt.Fprintln(stderr, tc.Text)
			}
		}
		return exitToolError
	}
	if field != "" {
		if err := printField(stdout, res, field, pretty); err != nil {
			fmt.Fprintf(stderr, "backscratcher call %s: %v\n", tool, err)
			return exitToolError
		}
		return exitOK
	}
	if err := printResult(stdout, res, pretty); err != nil {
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

// report prints err and returns its exit code: a usageError (an unknown tool) is wrong usage, and
// errors the session or the tool returned are tool errors; anything else means the connection failed.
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

// encodeJSON writes v as JSON followed by a newline, without HTML escaping, indented by two
// spaces when pretty is set.
func encodeJSON(w io.Writer, v any, pretty bool) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	if pretty {
		enc.SetIndent("", "  ")
	}
	return enc.Encode(v)
}

// printField prints the top-level key of the structured result: a string as it is, with a
// newline added when it has none, any other value as JSON. It returns an error that names the
// reason and the available keys when the result has no such key.
func printField(w io.Writer, res *mcp.CallToolResult, key string, pretty bool) error {
	v, err := fieldValue(res, key)
	if err != nil {
		return err
	}
	if str, ok := v.(string); ok {
		if !strings.HasSuffix(str, "\n") {
			str += "\n"
		}
		_, err := io.WriteString(w, str)
		return err
	}
	return encodeJSON(w, v, pretty)
}

// fieldValue returns the top-level key of the structured result: a string, or any other value
// decoded from JSON with its numbers kept as written.
func fieldValue(res *mcp.CallToolResult, key string) (any, error) {
	if res.StructuredContent == nil {
		return nil, fmt.Errorf("--field %s: the tool returned text only, without a structured result", key)
	}
	// The result may be a decoded value or typed data; normalize it to a JSON object.
	b, err := json.Marshal(res.StructuredContent)
	if err != nil {
		return nil, err
	}
	var obj map[string]json.RawMessage
	if err := json.Unmarshal(b, &obj); err != nil {
		return nil, fmt.Errorf("--field %s: the structured result is not a JSON object", key)
	}
	raw, ok := obj[key]
	if !ok {
		keys := make([]string, 0, len(obj))
		for k := range obj {
			keys = append(keys, k)
		}
		slices.Sort(keys)
		return nil, fmt.Errorf("--field %s: no such top-level key in the result (available: %s)", key, strings.Join(keys, ", "))
	}
	var str string
	if raw[0] == '"' && json.Unmarshal(raw, &str) == nil {
		return str, nil
	}
	var v any
	dec := json.NewDecoder(strings.NewReader(string(raw)))
	dec.UseNumber() // keep numbers as written
	if err := dec.Decode(&v); err != nil {
		return nil, err
	}
	return v, nil
}

// printResult prints the structured result as one line of JSON (indented with pretty), or the
// text content when the tool returns no structured result.
func printResult(w io.Writer, res *mcp.CallToolResult, pretty bool) error {
	if res.StructuredContent != nil {
		return encodeJSON(w, res.StructuredContent, pretty)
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

func reportCause(err error) failure.Info {
	var usage *usageError
	if errors.As(err, &usage) {
		return failure.Reject(failure.Unknown)
	}
	return failure.Cause(err)
}
