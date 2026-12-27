package cli

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/session"
)

// maxParallelSessions is the most sessions that backscratcher call connects to or calls at once.
const maxParallelSessions = 8

// sessionList is the value of a --session option that may be repeated. A comma is part of a
// name, not a separator.
type sessionList []string

func (l *sessionList) String() string { return strings.Join(*l, " ") }

func (l *sessionList) Set(v string) error {
	*l = append(*l, v)
	return nil
}

// callMulti calls the tool in every session and prints one JSON object keyed by the session name.
//
// Several sessions are limited to read-only tools (readOnlyHint true in every session). A call
// that changes things would then reach many targets with one command, and a mistyped session
// list or a wrong tool or argument could change all of them before the first failure is seen.
// Reading is repeatable and does no harm, so it is the only kind allowed across sessions; to
// change a target, call its session alone.
//
// Nothing is called until every session is connected, has the tool, marks it read-only and
// accepts the arguments. A session that is missing gives exit status 4 and a wrong usage gives 2
// (2 first, because retrying after starting the session would fail again), both without any
// call. After that, a failing session does not stop the others: it gets {"error": "..."} and
// the exit status is 1.
func callMulti(ctx context.Context, cio cmdline.IO, tool string, names []string, pairs []string, jsonFile string, quiet, pretty bool, field string, detail *callError) int {
	stdin := cio.Stdin
	stderr := &lockedWriter{w: cio.Stderr}
	seen := map[string]bool{}
	for _, n := range names {
		if n == "" {
			fmt.Fprintln(stderr, "backscratcher call: --session needs a name when it is repeated")
			return exitUsage
		}
		if seen[n] {
			fmt.Fprintf(stderr, "backscratcher call: --session %q is given twice\n", n)
			return exitUsage
		}
		seen[n] = true
	}

	// Standard input is read once and shared by the sessions.
	var stdinOnce sync.Once
	var stdinData []byte
	var stdinErr error
	readStdin := func() ([]byte, error) {
		stdinOnce.Do(func() { stdinData, stdinErr = io.ReadAll(stdin) })
		return stdinData, stdinErr
	}
	var base map[string]any
	if jsonFile != "" {
		var err error
		if base, err = readArgsFile(jsonFile, readStdin); err != nil {
			fmt.Fprintf(stderr, "backscratcher call: %v\n", err)
			return exitUsage
		}
	}
	var stdinFn func() ([]byte, error) = readStdin
	if jsonFile == "-" {
		stdinFn = nil
	}

	type target struct {
		name    string
		problem callError
		cs      *mcp.ClientSession
		args    map[string]any
		code    int // exit code of the preparation when it failed
	}
	targets := make([]*target, len(names))
	forEach(len(names), func(i int) {
		tg := &target{name: names[i]}
		targets[i] = tg
		var diagnostic strings.Builder
		var w io.Writer = &prefixWriter{w: stderr, prefix: "[" + tg.name + "] "}
		if detail != nil {
			w = &diagnostic
		}
		cs, code := connect(ctx, session.Name(tg.name), quiet, w)
		if cs == nil {
			tg.code = code
			tg.problem = callError{Info: defaultCause(code), Error: strings.TrimSpace(diagnostic.String())}
			return
		}
		tg.cs = cs
		fail := func(code int, format string, a ...any) {
			tg.problem = callError{Info: defaultCause(code), Error: fmt.Sprintf(format, a...)}
			if detail == nil {
				fmt.Fprintf(stderr, "backscratcher call %s: session %q: %s\n", tool, tg.name, tg.problem.Error)
			}
			tg.code = code
		}
		t, err := findTool(ctx, cs, tool)
		if err != nil {
			fail(report(io.Discard, err), "%v", err)
			tg.problem.Info = reportCause(err)
			return
		}
		if t.Annotations == nil || !t.Annotations.ReadOnlyHint {
			fail(exitUsage, "%s is not marked read-only (readOnlyHint); several sessions are for read-only tools only, so call it in one session", tool)
			tg.problem.Info = failure.Reject(failure.Denied)
			return
		}
		s, err := parseSchema(t.InputSchema)
		if err != nil {
			fail(exitSession, "input schema of %s: %v", tool, err)
			return
		}
		args, hints, err := buildArgsHints(s, base, pairs, os.ReadFile, stdinFn)
		if err == nil {
			if detail != nil {
				hints = nil
			}
			for _, h := range hints {
				fmt.Fprintf(stderr, "backscratcher call %s: session %q: %s\n", tool, tg.name, h)
			}
			err = validateArgs(t.InputSchema, args)
		}
		if err != nil {
			fail(exitUsage, "%v", err)
			return
		}
		tg.args = args
	})
	defer func() {
		for _, tg := range targets {
			if tg != nil && tg.cs != nil {
				tg.cs.Close()
			}
		}
	}()
	if ctx.Err() != nil {
		fmt.Fprintf(stderr, "backscratcher call: interrupted; %s was not called\n", tool)
		return exitInterrupted
	}
	code := exitOK
	for _, tg := range targets {
		switch {
		case tg.code == exitUsage:
			code = exitUsage
		case tg.code != exitOK && code != exitUsage:
			code = tg.code
		}
	}
	if code != exitOK {
		if detail != nil {
			detail.Sessions = map[string]callError{}
			for _, tg := range targets {
				if tg.code == exitOK {
					continue
				}
				detail.Sessions[tg.name] = tg.problem
				if detail.Code == "" {
					detail.Info = tg.problem.Info
				} else if detail.Info != tg.problem.Info {
					detail.Info = failure.Uncertain(failure.Unknown)
				}
			}
		}
		fmt.Fprintf(stderr, "backscratcher call: %s was not called in any session\n", tool)
		return code
	}

	results := make([]any, len(targets))
	failed := make([]bool, len(targets))
	forEach(len(targets), func(i int) {
		tg := targets[i]
		params := &mcp.CallToolParams{Name: tool, Arguments: tg.args}
		if !quiet {
			params.SetProgressToken("backscratcher-call")
		}
		res, err := tg.cs.CallTool(ctx, params)
		v, err := sessionValue(res, err, field)
		if err != nil {
			failed[i] = true
			v = map[string]string{"error": err.Error()}
			if detail != nil {
				info := failure.Cause(err)
				if res != nil && res.IsError {
					info = failure.Result(res)
				}
				v = callError{Info: info, Error: err.Error()}
			}
		}
		results[i] = v
	})
	if ctx.Err() != nil {
		fmt.Fprintf(stderr, "backscratcher call: interrupted; %s was cancelled on the targets\n", tool)
		return exitInterrupted
	}
	out := make(map[string]any, len(targets))
	for i, tg := range targets {
		out[tg.name] = results[i]
		if failed[i] {
			code = exitToolError
		}
	}
	if err := encodeJSON(cio.Stdout, out, pretty); err != nil {
		fmt.Fprintf(stderr, "backscratcher call: %v\n", err)
		return exitToolError
	}
	return code
}

// sessionValue returns the value of one session in the output: what a single call prints as
// JSON (the structured result, or the text of a text-only result as a JSON string), or with
// field the value of that key. It returns an error for a failed call, a tool error or a result
// without the key.
func sessionValue(res *mcp.CallToolResult, err error, field string) (any, error) {
	if err != nil {
		return nil, err
	}
	if res.IsError {
		var texts []string
		for _, c := range res.Content {
			if tc, ok := c.(*mcp.TextContent); ok {
				texts = append(texts, tc.Text)
			}
		}
		if len(texts) == 0 {
			return nil, fmt.Errorf("the tool reported an error")
		}
		return nil, fmt.Errorf("%s", strings.Join(texts, "\n"))
	}
	if field != "" {
		return fieldValue(res, field)
	}
	if res.StructuredContent != nil {
		return res.StructuredContent, nil
	}
	var parts []string
	for _, c := range res.Content {
		if tc, ok := c.(*mcp.TextContent); ok {
			parts = append(parts, tc.Text)
			continue
		}
		b, err := json.Marshal(c)
		if err != nil {
			return nil, err
		}
		parts = append(parts, string(b))
	}
	return strings.Join(parts, "\n"), nil
}

// forEach runs f(0) ... f(n-1), at most maxParallelSessions at a time, and waits for them.
func forEach(n int, f func(i int)) {
	sem := make(chan struct{}, maxParallelSessions)
	var wg sync.WaitGroup
	for i := range n {
		sem <- struct{}{}
		wg.Add(1)
		go func() {
			defer wg.Done()
			defer func() { <-sem }()
			f(i)
		}()
	}
	wg.Wait()
}

// lockedWriter serializes writes from the sessions that run at once.
type lockedWriter struct {
	mu sync.Mutex
	w  io.Writer
}

func (l *lockedWriter) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.w.Write(p)
}

// prefixWriter puts a prefix before each write, which is one message of progress or of a log.
type prefixWriter struct {
	w      io.Writer
	prefix string
}

func (p *prefixWriter) Write(b []byte) (int, error) {
	if _, err := io.WriteString(p.w, p.prefix+string(b)); err != nil {
		return 0, err
	}
	return len(b), nil
}
