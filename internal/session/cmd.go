package session

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"os/signal"
	"syscall"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/bridge"
	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/profile"
	"github.com/hondarer/backscratcher-mcp/internal/term"
)

const usage = `usage: backscratcher session COMMAND [options]

Keep a bridge to a target running on this machine for agents that cannot register MCP
servers. Agents then use the target through the shell:

  backscratcher tools                               list the tools
  backscratcher call TOOL [KEY=VALUE ...]           call a tool (see backscratcher call --help)

Without --session, every command that takes it uses $BACKSCRATCHER_SESSION or "default".

Exit status: 0 success, 1 failure, 2 wrong usage, 4 no session or the connection to the target
was lost, 5 interrupted.
`

const startUsage = `usage: backscratcher session start [--session NAME] [--detach] [--idle-timeout DURATION] [--connect-timeout DURATION] [--verbose] [bridge options] -- COMMAND [ARGS...]
       backscratcher session start --profile NAME [--session NAME] [--detach] [other options] [-- COMMAND [ARGS...]]

Start a session. COMMAND starts backscratcher on the target, as for backscratcher bridge, for
example:

  backscratcher session start --detach -- ssh -T target /tmp/backscratcher-1000/backscratcher --mcp

--profile NAME reads the profile NAME as backscratcher bridge --profile does (see
backscratcher profile list).

The session runs in the foreground until Ctrl+C. --detach starts it in the background and
returns when it is connected. A session that has not connected within --connect-timeout (60s)
ends; while it connects, calls fail at once and session stop ends it.

Tools that the target requires confirmation for (--confirm) ask in the terminal of a
foreground session. A session started with --detach holds the call until backscratcher session
approve answers it in a terminal (5 minutes at most). A foreground session without a terminal
refuses them.

Exit status: 0 when the session ends on Ctrl+C or SIGTERM or session stop (--detach: when it is
connected), 1 on a failure, 2 on wrong usage, 4 when the connection to the target is lost,
5 when Ctrl+C interrupts --detach before the session is connected.

--detach writes the session's output to NAME.log in the session directory. An existing NAME.log
is renamed to NAME.log.1 (replacing an older NAME.log.1) before the new log is created. One
previous log is kept. If the rename fails, NAME.log is truncated and the session still starts.
Read either file with backscratcher session logs.

The session keeps the target's tools/list result and answers backscratcher call and
backscratcher tools from it. The result is dropped when the target sends
notifications/tools/list_changed and when the connection is re-established (--reconnect); the
next request fetches it again. --verbose logs each use, fetch and drop.
`

const statusUsage = `usage: backscratcher session status [--session NAME]

Print the state of the session as one line of JSON, with "compression" (the channel compression and the
bytes sent and received) once the session is ready. Exit status 4 when no such session runs.
`

const stopUsage = `usage: backscratcher session stop [--session NAME]

Stop the session. Exit status 4 when no such session runs.
`

const listUsage = `usage: backscratcher session list

Print the state of each running session as one line of JSON.
`

const logsUsage = `usage: backscratcher session logs [--session NAME] [--previous] [--tail N] [--follow]

Print the log of a detached session (NAME.log) to standard output, exactly as it was written.
The session does not have to be running. --previous prints the previous log (NAME.log.1).
Without --session, the name is $BACKSCRATCHER_SESSION or "default".

--tail N prints only the last N lines (N >= 0; a last line without a newline counts as a line).
--follow keeps printing what is appended. It ends with exit status 0 after the rest is printed
when the session ends, or at once when the session is not running. It cannot be used with
--previous. With --tail 0 it prints only what is appended.

Exit status: 0 when the log was printed, 1 when there is no such log, 2 on wrong usage,
5 when --follow was interrupted.
`

// Main runs backscratcher session and returns the exit code.
func Main(args []string, cio cmdline.IO) int {
	g := cmdline.Group{Prog: "backscratcher session", Usage: usage, Commands: []cmdline.Command{
		{Name: "start", Summary: "start a session (in the foreground, or in the background with --detach)", Run: startMain},
		{Name: "status", Summary: "print the state of a session", Run: func(args []string, cio cmdline.IO) int { return controlMain("status", statusUsage, args, cio) }},
		{Name: "stop", Summary: "stop a session", Run: func(args []string, cio cmdline.IO) int { return controlMain("stop", stopUsage, args, cio) }},
		{Name: "list", Summary: "print the states of the running sessions", Run: listMain},
		{Name: "approve", Summary: "answer the confirmation questions of a detached session (in a terminal)", Run: approveMain},
		{Name: "logs", Summary: "print the log of a detached session", Run: logsMain},
	}}
	return g.Run(args, cio)
}

const sessionHelp = "session name (default: $BACKSCRATCHER_SESSION or \"default\")"

// controlMain runs session status or session stop.
func controlMain(command, help string, args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher session "+command, help)
	fs.Interleave = true
	name := fs.String("session", "", sessionHelp)
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	if len(rest) > 0 {
		return fs.Fail(cio, "unexpected argument %q", rest[0])
	}
	n := Name(*name)
	if command == "stop" {
		if err := stop(n, 30*time.Second); err != nil {
			return failure(cio.Stderr, err)
		}
		return cmdline.ExitOK
	}
	st, err := Status(n)
	if err != nil {
		return failure(cio.Stderr, err)
	}
	_ = writeJSONLine(cio.Stdout, st)
	return cmdline.ExitOK
}

func listMain(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher session list", listUsage)
	fs.Interleave = true
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	if len(rest) > 0 {
		return fs.Fail(cio, "unexpected argument %q", rest[0])
	}
	states, err := list()
	if err != nil {
		return failure(cio.Stderr, err)
	}
	for _, st := range states {
		_ = writeJSONLine(cio.Stdout, st)
	}
	return cmdline.ExitOK
}

// followInterval is how often --follow checks the session and reads appended data.
const followInterval = 200 * time.Millisecond

// logsMain prints a detached session's log. The session does not have to be running.
func logsMain(args []string, cio cmdline.IO) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return logsRun(ctx, args, cio)
}

// logsRun implements logsMain. Cancelling ctx stands for an interrupt of --follow.
//
// While --follow runs, the log is never replaced (NAME.log renamed to NAME.log.1): a second
// session start with the same name fails while the session runs, and --follow ends when the
// session ends. So the opened file stays the one being appended to.
func logsRun(ctx context.Context, args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher session logs", logsUsage)
	fs.Interleave = true
	name := fs.String("session", "", sessionHelp)
	previous := fs.Bool("previous", false, "print the previous log (NAME.log.1) instead of NAME.log")
	tail := fs.Int("tail", 0, "print only the last N lines (N >= 0)")
	follow := fs.Bool("follow", false, "keep printing appended output until the session ends")
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	if len(rest) > 0 {
		return fs.Fail(cio, "unexpected argument %q", rest[0])
	}
	tailSet := false
	fs.Visit(func(f *flag.Flag) { tailSet = tailSet || f.Name == "tail" })
	if tailSet && *tail < 0 {
		return fs.Fail(cio, "--tail must be 0 or more, got %d", *tail)
	}
	if *follow && *previous {
		return fs.Fail(cio, "--follow cannot be used with --previous")
	}
	n := Name(*name)
	path, err := sessionLog(n, *previous)
	if err != nil {
		return failure(cio.Stderr, err)
	}
	f, err := openLog(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			if *previous {
				fmt.Fprintf(cio.Stderr, "backscratcher: no previous log of session %q\n", n)
			} else {
				fmt.Fprintf(cio.Stderr, "backscratcher: no log of session %q\n", n)
			}
			return cmdline.ExitFailure
		}
		return failure(cio.Stderr, err)
	}
	defer f.Close()
	if tailSet {
		start, err := tailOffset(f, *tail)
		if err == nil {
			_, err = f.Seek(start, io.SeekStart)
		}
		if err != nil {
			return failure(cio.Stderr, err)
		}
	}
	if _, err := io.Copy(cio.Stdout, f); err != nil {
		return failure(cio.Stderr, err)
	}
	if !*follow {
		return cmdline.ExitOK
	}
	tick := time.NewTicker(followInterval)
	defer tick.Stop()
	for {
		// Judge the end before the last read, so output written before the end is not missed.
		_, serr := Status(n)
		ended := errors.As(serr, new(*NotRunningError))
		if _, err := io.Copy(cio.Stdout, f); err != nil {
			return failure(cio.Stderr, err)
		}
		if ended {
			return cmdline.ExitOK
		}
		if serr != nil {
			// The state cannot be judged (as session status would fail): stop instead of following forever.
			fmt.Fprintf(cio.Stderr, "backscratcher: %v\n", serr)
			return cmdline.ExitFailure
		}
		select {
		case <-ctx.Done():
			return cmdline.ExitInterrupted
		case <-tick.C:
		}
	}
}

// tailOffset returns the offset where the last n lines of f start. Lines end with "\n"; a last
// line without one counts as a line. It returns 0 when f has n lines or fewer.
func tailOffset(f *os.File, n int) (int64, error) {
	size, err := f.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, err
	}
	if n == 0 {
		return size, nil
	}
	const chunk = 64 * 1024
	buf := make([]byte, chunk)
	pos := size
	seen := 0
	first := true // the last byte is a line terminator, not the start of another line
	for pos > 0 {
		l := int64(chunk)
		if pos < l {
			l = pos
		}
		pos -= l
		b := buf[:l]
		if _, err := f.ReadAt(b, pos); err != nil {
			return 0, err
		}
		for i := len(b) - 1; i >= 0; i-- {
			if first {
				first = false
				if b[i] == '\n' {
					continue
				}
			}
			if b[i] == '\n' {
				seen++
				if seen == n {
					return pos + int64(i) + 1, nil
				}
			}
		}
	}
	return 0, nil
}

// failure prints err and returns its exit code: 4 when no session runs or the target
// connection was lost, otherwise 1.
func failure(stderr io.Writer, err error) int {
	fmt.Fprintf(stderr, "backscratcher: %v\n", err)
	if errors.As(err, new(*NotRunningError)) || errors.Is(err, bridge.ErrDisconnected) {
		return cmdline.ExitNoSession
	}
	return cmdline.ExitFailure
}

func startMain(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher session start", startUsage)
	option := fs.String("session", "", "session name: 1 to 32 letters, digits, '.', '_' or '-' (default: $BACKSCRATCHER_SESSION or \"default\")")
	detach := fs.Bool("detach", false, "run the session in the background; print its state when it is connected")
	idle := fs.Duration("idle-timeout", 0, "end the session when no client has been connected for this long (default: never)")
	verbose := fs.Bool("verbose", false, "also log in the session log when tools/list is answered from the kept result, fetched again or dropped")
	connect := fs.Duration("connect-timeout", 60*time.Second, "end the session when it has not connected to the target within this time (0: no limit)")
	var opt bridge.Options
	opt.AddFlags(fs.FlagSet)
	fs.String("profile", "", "connection profile NAME; its options and COMMAND are used (expanded before the options are parsed)")
	args, err := profile.Expand(args)
	if err != nil {
		return fs.Fail(cio, "%v", err)
	}
	command, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	opt.Command = command
	if len(opt.Command) == 0 {
		return fs.Fail(cio, "COMMAND is required")
	}
	if err := opt.CheckKeepalive(); err != nil {
		return fs.Fail(cio, "%v", err)
	}
	if err := opt.CheckReconnect(); err != nil {
		return fs.Fail(cio, "%v", err)
	}
	name := Name(*option)
	if err := checkName(name); err != nil {
		return fs.Fail(cio, "%v", err)
	}
	if *idle < 0 || *connect < 0 {
		return fs.Fail(cio, "--idle-timeout and --connect-timeout must not be negative")
	}
	child := os.Getenv(envChild) == "1"
	if *detach && !child {
		return startBackground(name, args, cio.Stdout, cio.Stderr)
	}

	if opt.Audit, err = bridge.OpenAudit(opt, name, func(msg string) { fmt.Fprintln(cio.Stderr, msg) }); err != nil {
		fmt.Fprintf(cio.Stderr, "backscratcher: %v\n", err)
		return cmdline.ExitFailure
	}
	defer opt.Audit.Close()
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	so := serveOptions{Name: name, Bridge: opt, Remote: bridge.Command(opt.Command), Mode: "foreground", Idle: *idle, Connect: *connect, Log: cio.Stderr, Verbose: *verbose}
	if child {
		so.Mode = "detached"
	} else if term.IsTerminal(os.Stdin) && term.IsTerminal(os.Stderr) {
		so.Confirm = newPrompter(name, os.Stdin, os.Stderr)
	}
	if err := serve(ctx, so); err != nil {
		return failure(cio.Stderr, err)
	}
	return cmdline.ExitOK
}

// rotateLog renames an existing detached-session log to path+".1", replacing an older previous
// log. renameLog describes when a file that is still open can be replaced. The renamed file keeps
// its mode and owner. A failed rename leaves path in place.
func rotateLog(path string) {
	if _, err := os.Lstat(path); err != nil {
		return
	}
	_ = renameLog(path, path+".1")
}

// startBackground starts this command again as a detached process and waits until the session
// is connected, or prints its log and fails when it ends first.
func startBackground(name string, args []string, stdout, stderr io.Writer) int {
	_, _, logPath, err := paths(name)
	if err != nil {
		fmt.Fprintf(stderr, "backscratcher: %v\n", err)
		return 1
	}
	if st, err := Status(name); err == nil {
		fmt.Fprintf(stderr, "backscratcher: session %q is already running (pid %d); stop it with: backscratcher session stop --session %s\n", name, st.PID, name)
		return 1
	}
	self, err := os.Executable()
	if err != nil {
		fmt.Fprintf(stderr, "backscratcher: %v\n", err)
		return 1
	}
	// Keep one previous generation. A failed rename leaves NAME.log to be truncated below, so a
	// log that cannot be kept does not stop the session. The renamed file keeps the mode and
	// owner of NAME.log; the new log is created the same way. On Windows, createLog opens the
	// log with FILE_SHARE_DELETE, so that a process still holding it (a stopped session that has
	// not exited yet) does not make the next rename fail, and renameLog replaces a NAME.log.1
	// that such a process or a reader still holds, except where it falls back to os.Rename.
	rotateLog(logPath)
	logFile, err := createLog(logPath)
	if err != nil {
		fmt.Fprintf(stderr, "backscratcher: %v\n", err)
		return 1
	}
	defer logFile.Close()
	cmd, err := startDetached(func() *exec.Cmd {
		cmd := proc.Local(context.Background(), self, append([]string{"session", "start"}, args...)...)
		cmd.Env = append(os.Environ(), envChild+"=1")
		cmd.Stdin, cmd.Stdout, cmd.Stderr = nil, logFile, logFile // detached: no terminal
		return cmd
	})
	if err != nil {
		fmt.Fprintf(stderr, "backscratcher: start the session: %v\n", err)
		return 1
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	tick := time.NewTicker(100 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-exited:
			var log []byte
			if f, err := openLog(logPath); err == nil {
				log, _ = io.ReadAll(f)
				f.Close()
			}
			fmt.Fprintf(stderr, "backscratcher: session %q ended before it was ready. Its log (%s):\n%s", name, logPath, log)
			return 1
		case <-ctx.Done():
			_ = cmd.Process.Kill()
			fmt.Fprintf(stderr, "backscratcher: interrupted; session %q was not started\n", name)
			return cmdline.ExitInterrupted
		case <-tick.C:
			st, err := Status(name)
			if err == nil && st.PID == cmd.Process.Pid && st.State == "ready" {
				_ = writeJSONLine(stdout, st)
				return 0
			}
		}
	}
}
