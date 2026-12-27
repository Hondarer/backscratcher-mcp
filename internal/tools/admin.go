package tools

import (
	"cmp"
	"context"
	"fmt"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/bytesize"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

func registerAdmin(r *Registry, d *Deps) {
	add(r, groupAdmin, &mcp.Tool{
		Name:  "proc_list",
		Title: "List processes",
		Description: "List running processes with pid, ppid, name, command line, user, state, start time, memory, CPU time and threads, ordered by pid (sort: memory, cpu, cpu_percent or start_time). " +
			"sample_ms (100 to 5000) measures cpu_percent of each process over that time (100 = one full CPU like top; sort cpu_percent needs it). " +
			"filter matches name or command line by substring; user and state filter by owner and state; pid keeps one process and its descendants. " +
			"Stops at max_processes or the output limit: continue with offset=next_offset. Use proc_kill to end a process.",
		Annotations: readOnly(),
	}, d.procList)
	add(r, groupAdmin, &mcp.Tool{
		Name:  "proc_kill",
		Title: "Signal or kill process",
		Description: "Send a signal to a process by pid (Linux: terminate by default, kill, interrupt, hangup, ...; Windows: kill). " +
			"tree includes all descendants; sudo sends as root via sudo -n on Linux. Use job_stop for jobs started by backscratcher.",
		Annotations: destructive(),
	}, d.procKill)
	add(r, groupAdmin, &mcp.Tool{
		Name:  "svc_list",
		Title: "List services",
		Description: "List services with state and start mode: systemd units on Linux (user for --user units), Windows services on Windows. " +
			"Filter by name/description substring and state (running, stopped, failed, starting, stopping, paused).",
		Annotations: readOnly(),
	}, d.svcList)
	add(r, groupAdmin, &mcp.Tool{
		Name:  "svc_status",
		Title: "Service status",
		Description: "Show one service in detail: state, start mode, main pid, unit or service properties (executable path, account, ...) and, on Linux, systemctl status with recent log lines. " +
			"Uses systemctl on Linux (user for --user units, sudo for log lines of system units when not root) and Service Control Manager on Windows. Use svc_control to change a service.",
		Annotations: readOnly(),
	}, d.svcStatus)
	add(r, groupAdmin, &mcp.Tool{
		Name:  "svc_control",
		Title: "Control service",
		Description: "Change a service: start, stop, restart, enable, disable; on Linux also reload, mask, unmask, reset-failed and daemon-reload (no name); on Windows also pause and continue. " +
			"Uses systemctl on Linux (sudo for system units when not root, user for --user units) and Service Control Manager on Windows (needs elevation for most changes). " +
			"Waits up to wait_sec and returns the status after the action, with in_progress when the action had not finished; use svc_status to only look.",
		Annotations: destructive(),
	}, d.svcControl)
	add(r, groupAdmin, &mcp.Tool{
		Name:  "log_query",
		Title: "Query system logs",
		Description: "Read structured system log entries: systemd journal on Linux (unit, priority, log \"kernel\"), Windows Event Log on Windows (log, unit as provider, priority, event_id). " +
			"since accepts durations (30m, 2h, 1d) or timestamps; grep filters messages by regex (case_sensitive for an exact case). Oldest first. " +
			"next_cursor (when older entries may remain) passed as cursor with the same filters reads the older entries. " +
			"fields returns structured fields per entry (Linux: journal names such as _COMM, _EXE, _BOOT_ID, * for all; Windows: Computer, UserID, Task, Opcode, Keywords, EventData names). " +
			"With a progress token, it reports the number of entries read (no total). " +
			"For plain log files use fs_read or search_grep.",
		Annotations: readOnly(),
	}, d.logQuery)
	add(r, groupAdmin, &mcp.Tool{
		Name:  "disk_list",
		Title: "Disk usage",
		Description: "List mounted file systems (Linux) or drives (Windows) with type, total, used and free space, used percent as df reports it, and on Linux inodes and the read-only flag. " +
			"all includes pseudo file systems. Continue a truncated list with offset=next_offset. " +
			"io_stats adds per-device I/O counters (devices, first page only: Linux /proc/diskstats, Windows physical drives); " +
			"with sample_ms (100 to 5000) also bytes and operations per second and util_percent.",
		Annotations: readOnly(),
	}, d.diskList)

	if r.onOS("windows") {
		add(r, groupAdmin, &mcp.Tool{
			Name:  "reg_read",
			Title: "Read registry",
			Description: "Read a Windows registry key (subkeys and values, or one value via value). Keys use roots HKLM, HKCU, HKCR, HKU, HKCC " +
				"(e.g. HKLM\\SOFTWARE\\Microsoft\\Windows NT\\CurrentVersion). view 32 or 64 selects the WOW64 view.",
			Annotations: readOnly(),
		}, d.regRead)
		add(r, groupAdmin, &mcp.Tool{
			Name:  "reg_write",
			Title: "Write registry",
			Description: "Create or set a Windows registry value (creating the key if missing), or omit value to only create the key. " +
				"type: REG_SZ (default), REG_EXPAND_SZ, REG_MULTI_SZ (string array), REG_DWORD, REG_QWORD (non-negative integer), REG_BINARY (base64).",
			Annotations: destructive(),
		}, d.regWrite)
		add(r, groupAdmin, &mcp.Tool{
			Name:        "reg_delete",
			Title:       "Delete registry",
			Description: "Delete a Windows registry value (with value) or key (recursive deletes subkeys).",
			Annotations: destructive(),
		}, d.regDelete)
	}
}

// ---- proc_kill ----

// ProcKillInput is the input of proc_kill.
type ProcKillInput struct {
	PID    int    `json:"pid" jsonschema:"process id (see proc_list)"`
	Signal string `json:"signal,omitempty" jsonschema:"Linux: terminate (default), kill, interrupt, hangup, quit, stop, continue, usr1, usr2. Windows: kill (default)"`
	Tree   bool   `json:"tree,omitempty" jsonschema:"also signal all descendant processes"`
	Sudo   bool   `json:"sudo,omitempty" jsonschema:"Linux: send as root via sudo -n (for other users' processes; if sudo needs a password, use exec_sudo)"`
}

// ProcKillOutput is the output of proc_kill.
type ProcKillOutput struct {
	Signaled []int `json:"signaled" jsonschema:"process ids signaled (with tree, descendants included)"`
	Exited   bool  `json:"exited" jsonschema:"process exited within 3 seconds"`
}

func (d *Deps) procKill(ctx context.Context, _ *mcp.CallToolRequest, in ProcKillInput) (*mcp.CallToolResult, ProcKillOutput, error) {
	if in.PID <= 0 {
		return nil, ProcKillOutput{}, failure.Errorf(failure.Invalid, "pid is required")
	}
	sig := in.Signal
	if sig == "" {
		sig = "terminate"
		if runtime.GOOS == "windows" {
			sig = "kill"
		}
	}
	pids, err := killProcess(ctx, d, in, sig)
	if err != nil {
		return nil, ProcKillOutput{}, err
	}
	out := ProcKillOutput{Signaled: pids}
	for range 30 {
		if !proc.Alive(in.PID) {
			out.Exited = true
			break
		}
		select {
		case <-ctx.Done():
			return nil, out, nil
		case <-time.After(100 * time.Millisecond):
		}
	}
	return nil, out, nil
}

// ---- svc_list / svc_control ----

// svcListStates are the values of the state argument of svc_list, on every OS.
var svcListStates = []string{"running", "stopped", "failed", "starting", "stopping", "paused", "all"}

// SvcListInput is the input of svc_list.
type SvcListInput struct {
	Filter string `json:"filter,omitempty" jsonschema:"case-insensitive name or description substring"`
	State  string `json:"state,omitempty" jsonschema:"running, stopped, failed, starting, stopping, paused (Windows) or all (default)"`
	User   bool   `json:"user,omitempty" jsonschema:"Linux: list user systemd units (systemctl --user)"`
	Offset int    `json:"offset,omitempty" jsonschema:"matching services to skip; pass next_offset to continue a truncated listing"`
}

// Service is the state of a service.
type Service struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	State       string `json:"state" jsonschema:"running, stopped, failed, starting, stopping, paused (Windows) or native state"`
	SubState    string `json:"sub_state,omitempty" jsonschema:"Linux: systemd sub-state (running, exited, dead, ...)"`
	StartMode   string `json:"start_mode,omitempty" jsonschema:"Linux: enabled, disabled, static, masked, ...; Windows: auto, delayed-auto, manual, disabled"`
	PID         int    `json:"pid,omitempty"`
}

// SvcListOutput is the output of svc_list.
type SvcListOutput struct {
	Services        []Service `json:"services"`
	PageLimitReason string    `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool      `json:"truncated,omitempty" jsonschema:"stopped at 2000 services or the output limit; continue with offset=next_offset"`
	NextOffset      int       `json:"next_offset,omitempty" jsonschema:"offset of the first service not returned (only when truncated)"`
}

func (d *Deps) svcList(ctx context.Context, _ *mcp.CallToolRequest, in SvcListInput) (*mcp.CallToolResult, SvcListOutput, error) {
	if err := nonNegativeArg("offset", in.Offset); err != nil {
		return nil, SvcListOutput{}, err
	}
	state := cmp.Or(in.State, "all")
	if !slices.Contains(svcListStates, state) {
		return nil, SvcListOutput{}, failure.Errorf(failure.Invalid, "unknown state %q (use one of %s)", in.State, strings.Join(svcListStates, ", "))
	}
	all, err := listServices(ctx, d, in.User)
	if err != nil {
		return nil, SvcListOutput{}, err
	}
	var matched []Service
	filter := strings.ToLower(in.Filter)
	for _, s := range all {
		if filter != "" && !strings.Contains(strings.ToLower(s.Name+" "+s.Description), filter) {
			continue
		}
		if state != "all" && s.State != state {
			continue
		}
		matched = append(matched, s)
	}
	var out SvcListOutput
	out.Services, out.Truncated, out.NextOffset, out.PageLimitReason = pageSlice(matched, in.Offset, 2000, d.Cfg.MaxOutputBytes)
	return nil, out, nil
}

// SvcStatusInput is the input of svc_status.
type SvcStatusInput struct {
	Name string `json:"name" jsonschema:"service name: systemd unit (nginx or nginx.service) or Windows service name (not display name)"`
	User bool   `json:"user,omitempty" jsonschema:"Linux: user unit (systemctl --user)"`
	Sudo bool   `json:"sudo,omitempty" jsonschema:"Linux: run systemctl status via sudo -n (shows log lines of system units when not root)"`
}

// SvcStatusOutput is the output of svc_status.
type SvcStatusOutput struct {
	Service    Service           `json:"service"`
	Properties map[string]string `json:"properties,omitempty" jsonschema:"unit or service properties (executable path, account, main pid, ...)"`
	StatusText string            `json:"status_text,omitempty" jsonschema:"Linux: systemctl status output with recent log lines"`
}

func (d *Deps) svcStatus(ctx context.Context, _ *mcp.CallToolRequest, in SvcStatusInput) (*mcp.CallToolResult, SvcStatusOutput, error) {
	if in.Name == "" {
		return nil, SvcStatusOutput{}, failure.Errorf(failure.Invalid, "name is required")
	}
	out, err := controlService(ctx, d, SvcControlInput{Name: in.Name, User: in.User, Sudo: in.Sudo}, "status", d.Cfg.DefaultTimeout)
	if err != nil {
		return nil, SvcStatusOutput{}, err
	}
	return nil, SvcStatusOutput{Service: *out.Service, Properties: out.Properties, StatusText: out.StatusText}, nil
}

// SvcControlInput is the input of svc_control.
type SvcControlInput struct {
	Name    string `json:"name,omitempty" jsonschema:"service name: systemd unit (nginx or nginx.service) or Windows service name (not display name); required except for daemon-reload"`
	Action  string `json:"action" jsonschema:"start, stop, restart, enable or disable; Linux also reload, mask, unmask, reset-failed and daemon-reload (without name); Windows also pause and continue"`
	User    bool   `json:"user,omitempty" jsonschema:"Linux: user unit (systemctl --user)"`
	Sudo    bool   `json:"sudo,omitempty" jsonschema:"Linux: run systemctl via sudo -n (needed for system units when not root; if sudo needs a password, use exec_sudo)"`
	WaitSec int    `json:"wait_sec,omitempty" jsonschema:"seconds to wait for the action to finish (default 30; max: the server's maximum timeout (--max-timeout), larger values are an error); when it runs out the result has in_progress; on Windows, a restart that has not stopped the service by then is an error and starts nothing, and a service that fails to start is an error at once"`
}

// SvcControlOutput is the output of svc_control.
type SvcControlOutput struct {
	Service    *Service          `json:"service,omitempty" jsonschema:"the service after the action (not with daemon-reload)"`
	InProgress bool              `json:"in_progress,omitempty" jsonschema:"wait_sec ran out before the action finished; service is the state at that moment and the service manager goes on with the action"`
	Properties map[string]string `json:"properties,omitempty" jsonschema:"unit or service properties (executable path, account, main pid, ...)"`
	StatusText string            `json:"status_text,omitempty" jsonschema:"Linux: systemctl status output with recent log lines"`
	Output     string            `json:"output,omitempty" jsonschema:"control command output"`
}

func (d *Deps) svcControl(ctx context.Context, _ *mcp.CallToolRequest, in SvcControlInput) (*mcp.CallToolResult, SvcControlOutput, error) {
	if serviceActions == nil {
		return nil, SvcControlOutput{}, errAdminUnsupported
	}
	wait, err := d.Cfg.TimeoutArg("wait_sec", in.WaitSec, time.Second, 30*time.Second)
	if err != nil {
		return nil, SvcControlOutput{}, err
	}
	actions := strings.Join(serviceActions, ", ")
	switch {
	case in.Action == "" || in.Action == "status":
		return nil, SvcControlOutput{}, failure.Errorf(failure.Invalid, "action is required (%s); to look at a service, use svc_status", actions)
	case !slices.Contains(serviceActions, in.Action):
		return nil, SvcControlOutput{}, failure.Errorf(failure.Invalid, "unknown action %q on %s (use %s)", in.Action, runtime.GOOS, actions)
	case in.Action == "daemon-reload" && in.Name != "":
		return nil, SvcControlOutput{}, failure.Errorf(failure.Invalid, "daemon-reload applies to all units; leave name empty")
	case in.Action != "daemon-reload" && in.Name == "":
		return nil, SvcControlOutput{}, failure.Errorf(failure.Invalid, "name is required")
	}
	out, err := controlService(ctx, d, in, in.Action, wait)
	if err != nil {
		return nil, SvcControlOutput{}, err
	}
	return nil, out, nil
}

// errAdminUnsupported is the error of the administrative tools on other OSes.
var errAdminUnsupported = failure.Errorf(failure.Unsupported, "this tool is supported on Linux and Windows; use exec_run with the OS commands instead")

// ---- log_query ----

// LogQueryInput is the input of log_query.
type LogQueryInput struct {
	Unit          string   `json:"unit,omitempty" jsonschema:"Linux: systemd unit (e.g. nginx); Windows: event provider (source) name"`
	Log           string   `json:"log,omitempty" jsonschema:"Windows: event log channel: System (default), Application, Security, Setup or a full channel name. Linux: kernel for kernel messages only"`
	Since         string   `json:"since,omitempty" jsonschema:"entries newer than a relative duration (30m, 2h, 1d) or timestamp (2026-10-30 09:00, RFC3339)"`
	Until         string   `json:"until,omitempty" jsonschema:"entries older than this (same formats as since)"`
	Priority      string   `json:"priority,omitempty" jsonschema:"minimum severity: Linux emerg, alert, crit, err, warning, notice, info, debug; Windows critical, error, warning, information, verbose"`
	EventID       int      `json:"event_id,omitempty" jsonschema:"Windows: filter by event id"`
	Grep          string   `json:"grep,omitempty" jsonschema:"case-insensitive regex (unless case_sensitive is true) to match message; the log is searched newest first, back to since or its start, until max_entries entries match"`
	MaxEntries    int      `json:"max_entries,omitempty" jsonschema:"max entries, newest kept (default 100, max 2000; larger values are an error)"`
	TimeoutSec    int      `json:"timeout_sec,omitempty" jsonschema:"seconds to read the log (default: server command timeout; max: --max-timeout, larger values are an error); when it runs out, the entries found so far are returned with incomplete"`
	User          bool     `json:"user,omitempty" jsonschema:"Linux: user journal (journalctl --user)"`
	Sudo          bool     `json:"sudo,omitempty" jsonschema:"Linux: run journalctl via sudo -n (to read system journal without journal group; if sudo needs a password, use exec_sudo)"`
	Fields        []string `json:"fields,omitempty" jsonschema:"structured fields to return in each entry's fields (missing ones are left out); [\"*\"] returns all. Linux: journal field names (_COMM, _EXE, _BOOT_ID, _HOSTNAME, CONTAINER_NAME, _SYSTEMD_UNIT, ...; * leaves out __CURSOR, the timestamps and binary values). Windows: Computer, UserID, Task, Opcode, Keywords and the named EventData values (unnamed Data are Data1, Data2, ...)"`
	CaseSensitive bool     `json:"case_sensitive,omitempty" jsonschema:"match grep case-sensitively (default false)"`
	Cursor        string   `json:"cursor,omitempty" jsonschema:"next_cursor of the previous result: read the entries older than it. Pass all arguments that select the log and its entries again unchanged (unit, log, event_id, grep, user and so on)"`
}

// LogEntry is one log entry.
type LogEntry struct {
	Time     string            `json:"time"`
	Priority string            `json:"priority"`
	Source   string            `json:"source,omitempty" jsonschema:"unit or syslog identifier (Linux), provider (Windows)"`
	PID      int               `json:"pid,omitempty"`
	EventID  int               `json:"event_id,omitempty"`
	Message  string            `json:"message"`
	Fields   map[string]string `json:"fields,omitempty" jsonschema:"with fields: the requested structured fields of the entry"`

	// cursor is the position of the entry in the log: the journal __CURSOR (Linux) or the
	// EventRecordID (Windows). It is the source of next_cursor.
	cursor string
}

// LogQueryOutput is the output of log_query.
type LogQueryOutput struct {
	Entries    []LogEntry `json:"entries"`
	Truncated  bool       `json:"truncated,omitempty" jsonschema:"oldest entries were dropped to fit the output limit"`
	Scanned    int        `json:"scanned" jsonschema:"entries read from the log"`
	Incomplete bool       `json:"incomplete,omitempty" jsonschema:"timeout_sec ran out before the search reached since or the start of the log; entries holds the matches found so far"`
	NextCursor string     `json:"next_cursor,omitempty" jsonschema:"position of the oldest returned entry, present when older entries may remain (also after truncated or incomplete); pass it as cursor with the same filters to read them"`
}

// maxLogQueryEntries is the largest max_entries of log_query.
const maxLogQueryEntries = 2000

func (d *Deps) logQuery(ctx context.Context, req *mcp.CallToolRequest, in LogQueryInput) (*mcp.CallToolResult, LogQueryOutput, error) {
	maxEntries, err := boundedArg("max_entries", in.MaxEntries, 100, maxLogQueryEntries, "")
	if err != nil {
		return nil, LogQueryOutput{}, err
	}
	in.MaxEntries = maxEntries
	timeout, err := d.Cfg.TimeoutArg("timeout_sec", in.TimeoutSec, time.Second, d.Cfg.DefaultTimeout)
	if err != nil {
		return nil, LogQueryOutput{}, err
	}
	grep, err := compileGrep(in.Grep, in.CaseSensitive)
	if err != nil {
		return nil, LogQueryOutput{}, err
	}
	if _, err := newFieldSet(in.Fields); err != nil {
		return nil, LogQueryOutput{}, err
	}
	read, err := logPager(d, in)
	if err != nil {
		return nil, LogQueryOutput{}, err
	}
	scanCtx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	size := in.MaxEntries
	if grep != nil {
		size = logPageSize
	}
	scan, err := scanLog(scanCtx, read, in.Cursor, in.MaxEntries, size, grep, d.progress(ctx, req))
	entries, scanned, incomplete := scan.Entries, scan.Scanned, scan.Incomplete
	if err == nil && incomplete && ctx.Err() != nil {
		err = ctx.Err() // the call was cancelled; only the timeout returns a partial result
	}
	if err != nil {
		return nil, LogQueryOutput{}, err
	}
	out := LogQueryOutput{Entries: entries, Scanned: scanned, Incomplete: incomplete}
	if out.Entries == nil {
		out.Entries = []LogEntry{}
	}
	more := scan.More
	// Drop oldest entries when exceeding MaxOutputBytes.
	total := 0
	for i := len(out.Entries) - 1; i >= 0; i-- {
		total += len(out.Entries[i].Message) + 100
		for k, v := range out.Entries[i].Fields {
			total += len(k) + len(v) + 8
		}
		if total > d.Cfg.MaxOutputBytes {
			out.Entries = out.Entries[i+1:]
			out.Truncated, more = true, true
			break
		}
	}
	if more && len(out.Entries) > 0 {
		out.NextCursor = out.Entries[0].cursor // the dropped entries are older: the next call reads them
	}
	return nil, out, nil
}

// maxLogFields is the most names in the fields argument of log_query.
const maxLogFields = 100

// fieldSet is the structured fields that log_query returns: all of them, or the named ones.
type fieldSet struct {
	all   bool
	names map[string]bool
}

// newFieldSet builds the set of the fields argument. It returns nil when no field is wanted.
func newFieldSet(fields []string) (*fieldSet, error) {
	if len(fields) == 0 {
		return nil, nil
	}
	if len(fields) > maxLogFields {
		return nil, failure.Errorf(failure.Invalid, "fields has %d names; at most %d", len(fields), maxLogFields)
	}
	fs := &fieldSet{names: map[string]bool{}}
	for _, f := range fields {
		switch {
		case f == "":
			return nil, failure.Errorf(failure.Invalid, "fields must not contain an empty name")
		case f == "*":
			fs.all = true
		default:
			fs.names[f] = true
		}
	}
	return fs, nil
}

// named reports whether name was asked for by name.
func (fs *fieldSet) named(name string) bool { return fs != nil && fs.names[name] }

// logTimeout is how long one read of the log may take: what is left of the deadline of ctx, which
// logQuery sets from timeout_sec, so that a timeout_sec longer than the server's command timeout is
// honored. Without a deadline it is the server's command timeout.
func (d *Deps) logTimeout(ctx context.Context) time.Duration {
	if dl, ok := ctx.Deadline(); ok {
		return max(time.Until(dl), time.Millisecond)
	}
	return d.Cfg.DefaultTimeout
}

// logPageSize is how many entries a search with grep reads from the log at a time.
const logPageSize = 1000

// logPage reads up to n entries, newest first, that are older than the entry at cursor (from the
// newest entry when cursor is ""), and returns the cursor of the oldest entry it read.
type logPage func(ctx context.Context, n int, cursor string) ([]LogEntry, string, error)

// logScan is the result of scanLog.
type logScan struct {
	Entries    []LogEntry // the matches, newest last
	Scanned    int        // entries read
	Incomplete bool       // ctx ended the search
	More       bool       // older entries may remain
}

// scanLog reads pages of size entries newest first, starting below the entry at start (from the
// newest entry when start is ""), and keeps those that match grep (all when grep is nil), until
// lines match, the log ends, or ctx ends (incomplete). Without grep it reads one page.
func scanLog(ctx context.Context, read logPage, start string, lines, size int, grep *regexp.Regexp, pr *progress) (logScan, error) {
	var res logScan
	var out []LogEntry
	cursor := start
	for len(out) < lines {
		page, next, err := read(ctx, size, cursor)
		if err != nil {
			if ctx.Err() == nil {
				return logScan{Scanned: res.Scanned}, err
			}
			res.Incomplete = true
			break
		}
		for i, e := range page {
			res.Scanned++
			if grep == nil || grep.MatchString(e.Message) {
				if out = append(out, e); len(out) == lines {
					res.More = i < len(page)-1 || (len(page) == size && next != "")
					break
				}
			}
		}
		if grep == nil || len(page) < size || next == "" {
			break
		}
		cursor = next
		// The total is not known, so only the number of entries read is sent.
		pr.report(float64(res.Scanned), 0, fmt.Sprintf("read %d entries", res.Scanned), false)
	}
	if res.Scanned > 0 {
		pr.report(float64(res.Scanned), 0, fmt.Sprintf("read %d entries", res.Scanned), true)
	}
	if res.Incomplete {
		res.More = len(out) > 0
	}
	slices.Reverse(out)
	res.Entries = out
	return res, nil
}

// ---- disk_list ----

// DiskListInput is the input of disk_list.
type DiskListInput struct {
	All    bool `json:"all,omitempty" jsonschema:"Linux: include pseudo file systems (proc, sysfs, cgroup, ...)"`
	Offset int  `json:"offset,omitempty" jsonschema:"file systems to skip; pass next_offset to continue a truncated listing"`

	IOStats  bool `json:"io_stats,omitempty" jsonschema:"also return I/O statistics per block device (devices), on the first page only"`
	SampleMS int  `json:"sample_ms,omitempty" jsonschema:"with io_stats: measure rates and util_percent over this many milliseconds (100 to 5000); 0 or omitted: cumulative counters only"`
}

// Disk is the usage of a file system.
type Disk struct {
	Mount       string  `json:"mount"`
	Device      string  `json:"device,omitempty"`
	Type        string  `json:"type,omitempty"`
	TotalBytes  uint64  `json:"total_bytes"`
	UsedBytes   uint64  `json:"used_bytes"`
	FreeBytes   uint64  `json:"free_bytes" jsonschema:"space available to the current user"`
	UsedPercent float64 `json:"used_percent" jsonschema:"df-compatible: used / (used + free space available to the current user) * 100, 0 when that is 0"`
	Total       string  `json:"total" jsonschema:"human-readable total"`
	Free        string  `json:"free" jsonschema:"human-readable free space"`
	// Inode and mount flag fields are filled on Linux only; they are omitted elsewhere.
	InodesTotal       uint64   `json:"inodes_total,omitempty" jsonschema:"Linux: total inodes (omitted when the file system has none)"`
	InodesFree        *uint64  `json:"inodes_free,omitempty" jsonschema:"Linux: free inodes"`
	InodesUsedPercent *float64 `json:"inodes_used_percent,omitempty" jsonschema:"Linux: used inodes in percent"`
	ReadOnly          bool     `json:"read_only,omitempty" jsonschema:"Linux: mounted read-only (the ro mount option)"`
}

// DiskListOutput is the output of disk_list.
type DiskListOutput struct {
	Disks []Disk `json:"disks"`
	// Devices is present (even when empty) only with io_stats on the first page.
	Devices         *[]DiskDevice `json:"devices,omitempty" jsonschema:"block devices with cumulative I/O counters; with sample_ms also rates (Linux: /proc/diskstats; Windows: physical drives)"`
	IOStatsError    string        `json:"io_stats_error,omitempty" jsonschema:"why devices is empty"`
	SampledMS       int64         `json:"sampled_ms,omitempty" jsonschema:"measured period in milliseconds; only when devices were sampled"`
	PageLimitReason string        `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool          `json:"truncated,omitempty" jsonschema:"stopped at the output limit; continue with offset=next_offset"`
	NextOffset      int           `json:"next_offset,omitempty" jsonschema:"offset of the first file system not returned (only when truncated)"`
}

// diskUsedPercent is the used percentage as df reports it: used / (used + avail) * 100, rounded to
// one decimal place, and 0 when the denominator is 0. avail is the space available to the current
// user, so reserved blocks count as neither used nor available.
func diskUsedPercent(used, avail uint64) float64 {
	den := float64(used) + float64(avail)
	if den == 0 {
		return 0
	}
	return float64(int(float64(used)/den*1000+0.5)) / 10
}

func (d *Deps) diskList(ctx context.Context, _ *mcp.CallToolRequest, in DiskListInput) (*mcp.CallToolResult, DiskListOutput, error) {
	if err := nonNegativeArg("offset", in.Offset); err != nil {
		return nil, DiskListOutput{}, err
	}
	if err := validateSampleMS(in.SampleMS); err != nil {
		return nil, DiskListOutput{}, err
	}
	if in.SampleMS > 0 && !in.IOStats {
		return nil, DiskListOutput{}, failure.Errorf(failure.Invalid, "sample_ms requires io_stats")
	}
	disks, err := listDisks(in.All)
	if err != nil {
		return nil, DiskListOutput{}, err
	}
	for i := range disks {
		dk := &disks[i]
		dk.UsedPercent = diskUsedPercent(dk.UsedBytes, dk.FreeBytes)
		dk.Total, dk.Free = bytesize.Format(dk.TotalBytes), bytesize.Format(dk.FreeBytes)
	}
	var out DiskListOutput
	out.Disks, out.Truncated, out.NextOffset, out.PageLimitReason = pageSlice(disks, in.Offset, 0, d.Cfg.MaxOutputBytes)
	if in.IOStats && in.Offset == 0 {
		devices := []DiskDevice{}
		if in.SampleMS > 0 {
			type reading struct {
				devs   []DiskDevice
				reason string
			}
			a, b, elapsed, err := sampleTwice(ctx, in.SampleMS, func(context.Context) (reading, error) {
				devs, reason := readDiskIO(in.All)
				return reading{devs, reason}, nil
			})
			if err != nil {
				return nil, DiskListOutput{}, err
			}
			devices, out.IOStatsError = b.devs, b.reason
			if a.reason == "" && b.reason == "" {
				applyDiskRates(a.devs, devices, elapsed)
				out.SampledMS = sampledMS(elapsed)
			}
		} else {
			devices, out.IOStatsError = readDiskIO(in.All)
		}
		if devices == nil {
			devices = []DiskDevice{}
		}
		out.Devices = &devices
	}
	return nil, out, nil
}
