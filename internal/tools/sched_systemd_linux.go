package tools

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

// schedSystemd lists the systemd timers with the schedule from the timer and the last result of the
// service it starts.
func (d *Deps) schedSystemd(ctx context.Context) ([]SchedJob, []string, error) {
	var entries []timerEntry
	res, err := d.runTool(ctx, systemctl(false, "list-timers", "--all", "--output=json"), false)
	if err != nil {
		return nil, nil, err
	}
	if res.ExitCode == 0 {
		entries, err = parseTimersJSON(res.Stdout)
	}
	if res.ExitCode != 0 || err != nil {
		// Older systemd has no JSON output for list-timers: read the table.
		if res, err = d.runTool(ctx, systemctl(false, "list-timers", "--all"), false); err != nil {
			return nil, nil, err
		}
		if res.ExitCode != 0 {
			return nil, nil, fmt.Errorf("systemctl list-timers: %s", strings.TrimSpace(res.Stderr+res.Stdout))
		}
		entries = parseTimersTable(res.Stdout)
	}
	if len(entries) == 0 {
		return nil, nil, nil
	}
	var warnings []string
	show := func(props string, units []string) map[string]map[string]string {
		argv := append(systemctl(false, "show", "--property="+props, "--"), units...)
		r, err := d.runTool(ctx, argv, false)
		if err != nil || r.ExitCode != 0 {
			if err == nil {
				err = errors.New(strings.TrimSpace(r.Stderr))
			}
			warnings = append(warnings, "systemctl show: "+err.Error())
			return nil
		}
		return parseShowBlocks(r.Stdout)
	}
	var timers, services []string
	for _, e := range entries {
		timers = append(timers, e.unit)
		if e.activate != "" {
			services = append(services, e.activate)
		}
	}
	timerProps := show("Id,TimersCalendar,TimersMonotonic", timers)
	svcProps := show("Id,Result,ExecMainStatus,ExecStart", services)
	var jobs []SchedJob
	for _, e := range entries {
		j := SchedJob{Source: "systemd", Name: e.unit, Unit: e.activate, NextRun: e.next, LastRun: e.last}
		j.Schedule = timerSchedule(timerProps[e.unit])
		j.LastResult, j.Command = serviceResult(svcProps[e.activate])
		jobs = append(jobs, j)
	}
	return jobs, warnings, nil
}
