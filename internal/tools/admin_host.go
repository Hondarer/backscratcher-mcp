//go:build linux || windows

package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// Helpers for the administrative tools that have Linux and Windows implementations.

// runTool runs an administrative command with the server's command timeout (see runToolFor).
func (d *Deps) runTool(ctx context.Context, argv []string, sudo bool) (proc.Result, error) {
	return d.runToolFor(ctx, argv, sudo, d.Cfg.DefaultTimeout)
}

// runToolFor runs an administrative command for at most timeout, prefixed with sudo -n when sudo is
// set (sudo applies on Linux only). It goes through procSpec so the policy environment filter and
// proxy environment apply.
func (d *Deps) runToolFor(ctx context.Context, argv []string, sudo bool, timeout time.Duration) (proc.Result, error) {
	var elevate *proc.Elevation
	if sudo && os.Geteuid() != 0 {
		argv = append([]string{"sudo", "-n", "--"}, argv...)
		elevate = &proc.Elevation{Argv: []string{"sudo", "-n"}} // to kill it as root, too
	}
	if _, err := exec.LookPath(argv[0]); err != nil {
		return proc.Result{}, fmt.Errorf("%s is not available on this host: %w", argv[0], err)
	}
	spec := d.procSpec(CommandSpec{Argv: argv})
	return proc.Run(ctx, spec, proc.Options{
		Groups:    d.groups(),
		Elevate:   elevate,
		Output:    textenc.Choice{Auto: true, Enc: textenc.Console()},
		Timeout:   timeout,
		MaxOutput: 32 << 20,
	})
}

// adminCommand returns what the command policy checks for an administrative command that runTool
// starts: the programs (sudo included when runTool would add it) and the command line.
func adminCommand(argv []string, sudo bool, euid int) (programs []string, text string) {
	if sudo && euid != 0 {
		return []string{"sudo", argv[0]}, strings.Join(append([]string{"sudo", "-n", "--"}, argv...), " ")
	}
	return []string{argv[0]}, strings.Join(argv, " ")
}

// parseSince parses a relative duration ("30m", "2h", "1d") or timestamp.
func parseSince(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if n, ok := strings.CutSuffix(s, "d"); ok {
		if days, err := strconv.Atoi(n); err == nil {
			return time.Now().Add(-time.Duration(days) * 24 * time.Hour), nil
		}
	}
	if dur, err := time.ParseDuration(s); err == nil {
		return time.Now().Add(-dur), nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("cannot parse time %q (use 30m, 2h, 1d or 2026-10-30 09:00)", s)
}
