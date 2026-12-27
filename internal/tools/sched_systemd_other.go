//go:build !linux

package tools

import (
	"context"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

func (d *Deps) schedSystemd(context.Context) ([]SchedJob, []string, error) {
	return nil, nil, failure.Errorf(failure.Unsupported, "systemd timers are available on Linux only")
}
