package tools

import (
	"context"
	"fmt"
	"strings"
)

// schedWindows lists the tasks of the Task Scheduler with schtasks (the COM interface is not used).
func (d *Deps) schedWindows(ctx context.Context) ([]SchedJob, []string, error) {
	res, err := d.runTool(ctx, schtasksArgs, false)
	if err != nil {
		return nil, nil, err
	}
	if res.ExitCode != 0 {
		return nil, nil, fmt.Errorf("schtasks: %s", strings.TrimSpace(res.Stderr+res.Stdout))
	}
	jobs, err := parseSchtasks(res.Stdout)
	return jobs, nil, err
}
