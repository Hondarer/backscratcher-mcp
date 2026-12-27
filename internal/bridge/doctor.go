package bridge

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"
	"unicode"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/profile"
)

type diagnosis struct {
	initialized bool
	tools       int
}

// doctorStderrBytes is how much of the end of the command's standard error a failure shows.
const doctorStderrBytes = 4096

// tailBuffer keeps the last doctorStderrBytes written to it.
type tailBuffer struct {
	mu   sync.Mutex
	data []byte
}

func (t *tailBuffer) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.data = append(t.data, p...)
	if extra := len(t.data) - doctorStderrBytes; extra > 0 {
		t.data = append([]byte(nil), t.data[extra:]...)
	}
	return len(p), nil
}

func (t *tailBuffer) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	return string(t.data)
}

// doctorCause returns the text of err to show. The message of a JSON-RPC error is written by the
// target, so only its code is shown.
func doctorCause(err error) string {
	var rpc *jsonrpc.Error
	if errors.As(err, &rpc) {
		return fmt.Sprintf("the target answered with JSON-RPC error %d", rpc.Code)
	}
	return err.Error()
}

// doctorLines masks secrets in text as the local audit log does, drops control characters (the
// text can come from the target) and returns the lines that are not empty.
func doctorLines(text string) []string {
	if pol, err := policy.New(policy.Options{Redact: true}, nil); err == nil {
		text = pol.RedactString(text)
	}
	var lines []string
	for line := range strings.Lines(strings.ToValidUTF8(text, "?")) {
		line = strings.TrimSpace(strings.Map(func(r rune) rune {
			switch {
			case r == '\t':
				return ' '
			case !unicode.IsPrint(r):
				return -1
			}
			return r
		}, line))
		if line != "" {
			lines = append(lines, line)
		}
	}
	return lines
}

// Doctor checks the profile offline unless the user explicitly requests a live probe.
func Doctor(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher doctor", "usage: backscratcher doctor --profile NAME [--connect]\n\nCheck a profile locally. --connect runs the configured command (including its startup actions), initializes MCP and lists tools.\nStandard output shows the result of each stage. The reason of a failure goes to standard error.\n")
	name := fs.String("profile", "", "connection profile")
	live := fs.Bool("connect", false, "run the configured connection command")
	rest, code, ok := fs.Parse(args, cio)
	if !ok {
		return code
	}
	if *name == "" || len(rest) != 0 {
		return fs.Fail(cio, "expected --profile NAME and optional --connect")
	}
	stages := []string{"profile", "command", "initialize", "tools/list"}
	passed := 0
	var report diagnosis
	failed := false
	defer func() {
		for i, stage := range stages {
			state := "skipped"
			if i < passed {
				state = "ok"
				if stage == "tools/list" {
					state += fmt.Sprintf(" (%d)", report.tools)
				}
			} else if failed && i == passed {
				state = "failed"
			}
			fmt.Fprintf(cio.Stdout, "%s: %s\n", stage, state)
		}
	}()
	fail := func(exit int, err error) int {
		failed = true
		fmt.Fprintf(cio.Stderr, "backscratcher doctor: %s failed: %s\n", stages[passed], strings.Join(doctorLines(doctorCause(err)), " "))
		return exit
	}
	p, err := profile.Load(*name)
	if err != nil {
		return fail(cmdline.ExitFailure, err)
	}
	var opt Options
	flags := flag.NewFlagSet("bridge", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	opt.AddFlags(flags)
	if err := flags.Parse(p.Bridge); err != nil {
		return fail(cmdline.ExitFailure, fmt.Errorf("bridge options: %w", err))
	}
	if flags.NArg() != 0 {
		return fail(cmdline.ExitFailure, errors.New("bridge options: only options are allowed"))
	}
	opt.Command = p.TargetCommand()
	if opt.Command[0] == "" {
		return fail(cmdline.ExitFailure, errors.New("command: the program is empty"))
	}
	setup, err := opt.prepare()
	if err != nil {
		return fail(cmdline.ExitFailure, err)
	}
	passed++
	if !*live {
		return cmdline.ExitOK
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	proc := commandTransport(opt.Command, false)
	var stderr tailBuffer
	proc.cmd.Stderr = &stderr
	relay, err := setup.open(ctx, opt, proc, Local{probe: &report})
	if proc.cmd.Process != nil {
		passed++
	}
	if report.initialized {
		passed++
	}
	if err != nil {
		code := cmdline.ExitFailure
		switch {
		case errors.Is(ctx.Err(), context.Canceled):
			code = cmdline.ExitInterrupted
		case errors.Is(err, ErrDisconnected) || errors.Is(err, io.EOF):
			code = cmdline.ExitNoSession
		}
		fail(code, err)
		// The command (ssh, for example) says on its standard error why it could not connect.
		for _, line := range doctorLines(stderr.String()) {
			fmt.Fprintf(cio.Stderr, "  command: %s\n", line)
		}
		return code
	}
	relay.Close()
	passed = len(stages)
	return cmdline.ExitOK
}
