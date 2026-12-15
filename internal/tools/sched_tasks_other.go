//go:build !windows

package tools

import (
	"context"
	"errors"
)

func (d *Deps) schedWindows(context.Context) ([]SchedJob, []string, error) {
	return nil, nil, errors.New("the Task Scheduler is available on Windows only")
}
