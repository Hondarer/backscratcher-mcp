//go:build !windows

package tools

import (
	"context"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

func (d *Deps) schedWindows(context.Context) ([]SchedJob, []string, error) {
	return nil, nil, failure.Errorf(failure.Unsupported, "the Task Scheduler is available on Windows only")
}
