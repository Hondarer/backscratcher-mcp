package bridge

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/profile"
)

type diagnosis struct {
	initialized bool
	tools       int
}

// Doctor checks the profile offline unless the user explicitly requests a live probe.
func Doctor(args []string, cio cmdline.IO) int {
	fs := cmdline.NewFlags("backscratcher doctor", "usage: backscratcher doctor --profile NAME [--connect]\n\nCheck a profile locally. --connect runs the configured command (including its startup actions), initializes MCP and lists tools.\n")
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
	fail := func(exit int) int {
		failed = true
		fmt.Fprintf(cio.Stderr, "backscratcher doctor: %s failed\n", stages[passed])
		return exit
	}
	p, err := profile.Load(*name)
	if err != nil {
		return fail(cmdline.ExitFailure)
	}
	var opt Options
	flags := flag.NewFlagSet("bridge", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	opt.AddFlags(flags)
	if flags.Parse(p.Bridge) != nil || flags.NArg() != 0 {
		return fail(cmdline.ExitFailure)
	}
	opt.Command = p.TargetCommand()
	if opt.Command[0] == "" {
		return fail(cmdline.ExitFailure)
	}
	setup, err := opt.prepare()
	if err != nil {
		return fail(cmdline.ExitFailure)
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
	proc.cmd.Stderr = io.Discard
	relay, err := setup.open(ctx, opt, proc, Local{probe: &report})
	if proc.cmd.Process != nil {
		passed++
	}
	if report.initialized {
		passed++
	}
	if err != nil {
		if errors.Is(ctx.Err(), context.Canceled) {
			return fail(cmdline.ExitInterrupted)
		}
		if errors.Is(err, ErrDisconnected) || errors.Is(err, io.EOF) {
			return fail(cmdline.ExitNoSession)
		}
		return fail(cmdline.ExitFailure)
	}
	relay.Close()
	passed = len(stages)
	return cmdline.ExitOK
}
