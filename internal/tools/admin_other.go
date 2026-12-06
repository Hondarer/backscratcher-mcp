//go:build !linux && !windows

package tools

import (
	"context"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// serviceActions is nil: services are managed on Linux and Windows only.
var serviceActions []string

func killProcess(_ context.Context, _ *Deps, in ProcKillInput, sig string) ([]int, error) {
	if in.Sudo {
		return nil, errAdminUnsupported
	}
	return []int{in.PID}, proc.Signal(in.PID, sig)
}

func listServices(context.Context, *Deps, bool) ([]Service, error) { return nil, errAdminUnsupported }

func controlService(context.Context, *Deps, SvcControlInput, string, time.Duration) (SvcControlOutput, error) {
	return SvcControlOutput{}, errAdminUnsupported
}

func logPager(*Deps, LogQueryInput) (logPage, error) { return nil, errAdminUnsupported }

func listDisks(bool) ([]Disk, error) { return nil, errAdminUnsupported }
