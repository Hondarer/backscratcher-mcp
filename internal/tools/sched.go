package tools

import (
	"context"
	"fmt"
	"runtime"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

func registerSched(r *Registry, d *Deps) {
	add(r, groupAdmin, &mcp.Tool{
		Name:  "sched_list",
		Title: "List scheduled jobs",
		Description: "List scheduled jobs with schedule, command, user, enabled state and, where the source knows them, next and last run and last result. " +
			"source: all (default), cron (Linux: /etc/crontab, /etc/cron.d, user crontabs, /etc/cron.hourly|daily|weekly|monthly), systemd (Linux: systemd timers, with the result of the service they start) " +
			"or windows (Task Scheduler: all folders). filter matches name, unit, command and actions by case-insensitive substring. Linux and Windows only; a value the OS does not have is an error. " +
			"Cron schedules are returned as written (next_run is not computed). Unreadable files are reported in warnings.",
		Annotations: readOnly(),
	}, d.schedList)
}

// SchedListInput is the input of sched_list.
type SchedListInput struct {
	Source string `json:"source,omitempty" jsonschema:"all (default), cron, systemd or windows; Linux has cron and systemd, Windows has windows"`
	Filter string `json:"filter,omitempty" jsonschema:"case-insensitive substring of the name, unit, command or actions"`
}

// HandlerChecks reports that the handler checks each cron file, which only Linux has.
func (SchedListInput) HandlerChecks() handlerChecks {
	return handlerChecks{paths: runtime.GOOS == "linux"}
}

// CommandArgs passes the program that sched_list starts to the command policy: systemctl on Linux
// for the systemd source and schtasks on Windows. Reading cron files starts nothing.
func (in SchedListInput) CommandArgs(string) ([]string, string) {
	switch {
	case runtime.GOOS == "linux" && (in.Source == "" || in.Source == "all" || in.Source == "systemd"):
		return []string{"systemctl"}, "systemctl --no-pager list-timers --all"
	case runtime.GOOS == "windows" && (in.Source == "" || in.Source == "all" || in.Source == "windows"):
		return []string{"schtasks"}, strings.Join(schtasksArgs, " ")
	}
	return nil, ""
}

// SchedJob is one scheduled job.
type SchedJob struct {
	Source     string   `json:"source" jsonschema:"cron, systemd or windows"`
	Name       string   `json:"name" jsonschema:"cron: the file name; systemd: the timer unit; windows: the task name with its folder"`
	Schedule   string   `json:"schedule,omitempty" jsonschema:"as written: cron fields or @daily, systemd OnCalendar=..., Windows trigger summary"`
	Command    string   `json:"command,omitempty"`
	Unit       string   `json:"unit,omitempty" jsonschema:"systemd: the unit the timer starts"`
	Actions    []string `json:"actions,omitempty" jsonschema:"windows: programs and arguments the task runs"`
	User       string   `json:"user,omitempty"`
	Enabled    *bool    `json:"enabled,omitempty" jsonschema:"only where the source tells"`
	NextRun    string   `json:"next_run,omitempty"`
	LastRun    string   `json:"last_run,omitempty"`
	LastResult string   `json:"last_result,omitempty" jsonschema:"systemd: service result and exit status; windows: result code in hexadecimal"`
	File       string   `json:"file,omitempty" jsonschema:"cron: the file that defines the job"`
}

// SchedListOutput is the output of sched_list.
type SchedListOutput struct {
	Jobs            []SchedJob `json:"jobs"`
	Warnings        []string   `json:"warnings,omitempty"`
	PageLimitReason string     `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool       `json:"truncated,omitempty" jsonschema:"stopped at the output limit; narrow the list with source or filter"`
}

// AuditSummary reports how many jobs were returned.
func (o SchedListOutput) AuditSummary() map[string]any {
	return map[string]any{"jobs": len(o.Jobs), "warnings": len(o.Warnings)}
}

func (d *Deps) schedList(ctx context.Context, _ *mcp.CallToolRequest, in SchedListInput) (*mcp.CallToolResult, SchedListOutput, error) {
	out := SchedListOutput{Jobs: []SchedJob{}}
	source, err := enumArg("source", in.Source, "all", "all", "cron", "systemd", "windows")
	if err != nil {
		return nil, out, err
	}
	var supported []string
	switch runtime.GOOS {
	case "linux":
		supported = []string{"cron", "systemd"}
	case "windows":
		supported = []string{"windows"}
	default:
		return nil, out, failure.Errorf(failure.Unsupported, "sched_list is supported on Linux (cron, systemd) and Windows (Task Scheduler), not on "+runtime.GOOS+"; use exec_run with the OS commands instead")
	}
	if source != "all" && !slices.Contains(supported, source) {
		return nil, out, failure.Errorf(failure.Unsupported, "source %q is not available on %s (use all or %s)", source, runtime.GOOS, strings.Join(supported, " or "))
	}
	var jobs []SchedJob
	for _, src := range supported {
		if source != "all" && source != src {
			continue
		}
		var got []SchedJob
		var warns []string
		var err error
		switch src {
		case "cron":
			got, warns = d.readCron("/")
		case "systemd":
			got, warns, err = d.schedSystemd(ctx)
		case "windows":
			got, warns, err = d.schedWindows(ctx)
		}
		out.Warnings = append(out.Warnings, warns...)
		if err != nil {
			if source != "all" {
				return nil, out, err
			}
			out.Warnings = append(out.Warnings, fmt.Sprintf("%s: %v", src, err))
		}
		jobs = append(jobs, got...)
	}
	filter := strings.ToLower(in.Filter)
	var matched []SchedJob
	for _, j := range jobs {
		if filter == "" || strings.Contains(strings.ToLower(j.Name+"\n"+j.Unit+"\n"+j.Command+"\n"+strings.Join(j.Actions, "\n")), filter) {
			matched = append(matched, j)
		}
	}
	out.Jobs, out.Truncated, _, out.PageLimitReason = pageSlice(matched, 0, 0, d.Cfg.MaxOutputBytes)
	return nil, out, nil
}
