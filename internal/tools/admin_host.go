//go:build linux || windows

package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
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
