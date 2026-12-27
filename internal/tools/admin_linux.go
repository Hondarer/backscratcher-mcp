package tools

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/procfs"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// ---- proc_kill ----

func killProcess(ctx context.Context, d *Deps, in ProcKillInput, sig string) ([]int, error) {
	pid := in.PID
	pids := []int{pid}
	if in.Tree {
		pids = append(pids, descendants(pid)...)
	}
	if in.Sudo {
		name, err := proc.KillName(sig)
		if err != nil {
			return nil, err
		}
		argv := []string{"kill", "-s", name}
		for _, p := range pids {
			argv = append(argv, strconv.Itoa(p))
		}
		res, err := d.runTool(ctx, argv, true)
		if err != nil {
			return nil, err
		}
		if res.ExitCode != 0 {
			return nil, fmt.Errorf("kill: %s", strings.TrimSpace(res.Stderr))
		}
		return pids, nil
	}
	var done []int
	for _, p := range pids {
		if err := proc.Signal(p, sig); err != nil {
			if p == pid {
				return done, err
			}
			continue // Descendants may already have exited.
		}
		done = append(done, p)
	}
	return done, nil
}

// descendants returns all descendant PIDs of pid using /proc/<pid>/stat parent links.
func descendants(pid int) []int {
	pids, _ := procfs.PIDs()
	parents := make(map[int]int, len(pids))
	for _, p := range pids {
		if st, ok := procfs.ReadStat(p); ok {
			parents[p] = st.PPID
		}
	}
	return descendantPIDs(parents, pid)
}

// ---- svc_list / svc_control ----

// CommandArgs passes the sudo and kill that proc_kill starts with sudo to the command policy.
// Without sudo the signal is sent directly and no program is started.
func (in ProcKillInput) CommandArgs(string) ([]string, string) {
	if !in.Sudo {
		return nil, ""
	}
	return adminCommand([]string{"kill", "-s", cmp.Or(in.Signal, "terminate"), strconv.Itoa(in.PID)}, true, os.Geteuid())
}

// CommandArgs passes the systemctl that svc_list starts to the command policy.
func (in SvcListInput) CommandArgs(string) ([]string, string) {
	return adminCommand(systemctl(in.User, "list-units"), false, os.Geteuid())
}

// CommandArgs passes the systemctl (and sudo) that svc_status starts to the command policy.
func (in SvcStatusInput) CommandArgs(string) ([]string, string) {
	return adminCommand(systemctl(in.User, "status", "--", in.Name), in.Sudo, os.Geteuid())
}

// CommandArgs passes the systemctl (and sudo) that svc_control starts to the command policy.
func (in SvcControlInput) CommandArgs(string) ([]string, string) {
	return adminCommand(controlArgs(in), in.Sudo, os.Geteuid())
}

// serviceActions are the svc_control actions on Linux.
var serviceActions = []string{"start", "stop", "restart", "reload", "enable", "disable", "mask", "unmask", "reset-failed", "daemon-reload"}

// controlArgs builds the systemctl command line of a svc_control action.
func controlArgs(in SvcControlInput) []string {
	if in.Action == "daemon-reload" {
		return systemctl(in.User, "daemon-reload")
	}
	return systemctl(in.User, in.Action, "--", in.Name)
}

// CommandArgs passes the journalctl (and sudo) that log_query starts to the command policy.
func (in LogQueryInput) CommandArgs(string) ([]string, string) {
	argv, err := journalArgs(in)
	if err != nil {
		argv = []string{"journalctl"} // The call fails on its own; only the program matters here.
	}
	return adminCommand(argv, in.Sudo, os.Geteuid())
}

// systemctl builds a systemctl command line. Put "--" before a unit name so that it cannot be taken for an option.
func systemctl(user bool, args ...string) []string {
	argv := []string{"systemctl"}
	if user {
		argv = append(argv, "--user")
	}
	return append(append(argv, "--no-pager"), args...)
}

func listServices(ctx context.Context, d *Deps, user bool) ([]Service, error) {
	res, err := d.runTool(ctx, systemctl(user, "list-units", "--type=service", "--all", "--plain", "--no-legend"), false)
	if err != nil {
		return nil, err
	}
	if res.ExitCode != 0 {
		return nil, fmt.Errorf("systemctl: %s", strings.TrimSpace(res.Stderr+res.Stdout))
	}
	byName := map[string]*Service{}
	var out []*Service
	for _, line := range strings.Split(res.Stdout, "\n") {
		f := strings.Fields(strings.TrimLeft(line, "●* "))
		if len(f) < 4 {
			continue
		}
		s := &Service{Name: f[0], State: serviceState(f[2], f[3]), SubState: f[3], Description: strings.Join(f[4:], " ")}
		byName[s.Name] = s
		out = append(out, s)
	}
	// Include unloaded unit files and their enablement state from list-unit-files.
	if res, err := d.runTool(ctx, systemctl(user, "list-unit-files", "--type=service", "--plain", "--no-legend"), false); err == nil && res.ExitCode == 0 {
		for _, line := range strings.Split(res.Stdout, "\n") {
			f := strings.Fields(line)
			if len(f) < 2 || strings.HasSuffix(f[0], "@.service") {
				continue
			}
			if s, ok := byName[f[0]]; ok {
				s.StartMode = f[1]
			} else {
				s := &Service{Name: f[0], State: "stopped", SubState: "dead", StartMode: f[1]}
				byName[s.Name] = s
				out = append(out, s)
			}
		}
	}
	slices.SortFunc(out, func(a, b *Service) int { return strings.Compare(a.Name, b.Name) })
	list := make([]Service, len(out))
	for i, s := range out {
		list[i] = *s
	}
	return list, nil
}

// serviceState maps systemd states to OS-independent names.
func serviceState(active, sub string) string {
	switch active {
	case "active":
		if sub == "exited" {
			return "stopped"
		}
		return "running"
	case "inactive":
		return "stopped"
	case "failed":
		return "failed"
	case "activating", "reloading":
		return "starting"
	case "deactivating":
		return "stopping"
	}
	return active
}

// controlService runs systemctl for the action, for at most wait: then systemctl is ended and the
// result has in_progress, while systemd goes on with the job. It returns the state of the unit
// afterwards (none for daemon-reload). The action "status" (svc_status) changes nothing: it only
// reads the state and does not use wait.
func controlService(ctx context.Context, d *Deps, in SvcControlInput, action string, wait time.Duration) (SvcControlOutput, error) {
	var out SvcControlOutput
	if action != "status" {
		in.Action = action
		res, err := d.runToolFor(ctx, controlArgs(in), in.Sudo, wait)
		if err != nil {
			return out, err
		}
		out.Output = strings.TrimSpace(res.Stdout + res.Stderr)
		switch {
		case res.TimedOut:
			out.InProgress = true
		case res.ExitCode != 0:
			hint := ""
			if !in.Sudo && !in.User && os.Geteuid() != 0 && strings.Contains(out.Output, "auth") {
				hint = " (system units need root: set sudo)"
			}
			return out, fmt.Errorf("systemctl %s %s failed (exit %d): %s%s", action, in.Name, res.ExitCode, out.Output, hint)
		}
		if action == "daemon-reload" {
			return out, nil // there is no unit to show
		}
	}
	res, err := d.runTool(ctx, systemctl(in.User, "show",
		"--property=Id,Description,LoadState,ActiveState,SubState,UnitFileState,MainPID,ExecMainStartTimestamp,FragmentPath,User,Result,NRestarts", "--", in.Name), false)
	if err != nil {
		return out, err
	}
	props := map[string]string{}
	for _, line := range strings.Split(res.Stdout, "\n") {
		if k, v, ok := strings.Cut(line, "="); ok && v != "" {
			props[k] = v
		}
	}
	if props["LoadState"] == "not-found" {
		return out, failure.Errorf(failure.Missing, "unit %s not found", in.Name)
	}
	pid, _ := strconv.Atoi(props["MainPID"])
	out.Service = &Service{
		Name: cmp.Or(props["Id"], in.Name), Description: props["Description"],
		State: serviceState(props["ActiveState"], props["SubState"]), SubState: props["SubState"],
		StartMode: props["UnitFileState"], PID: pid,
	}
	out.Properties = props
	if st, err := d.runTool(ctx, systemctl(in.User, "status", "--lines=20", "--", in.Name), in.Sudo); err == nil {
		out.StatusText = strings.TrimSpace(st.Stdout)
	}
	return out, nil
}

// ---- log_query ----

var journalPriorities = []string{"emerg", "alert", "crit", "err", "warning", "notice", "info", "debug"}

// reverseFixedVersion is the first systemd version from which journalctl --reverse -n N is trusted
// to return the newest N entries. systemd 239 drops the newest N-1 of them; the bug is gone well
// before this version, which is chosen on the safe side. Older or unknown versions use the
// cursor of the newest entry (see logPager).
const reverseFixedVersion = 250

// journalVersion caches the systemd version for the life of the process, whether or not sudo is used.
var journalVersion struct {
	mu   sync.Mutex
	done bool
	v    int
}

// systemdVersion returns the systemd version that journalctl --version reports, or 0 when it cannot
// be determined. journalctl is started once; a cancelled call is not remembered.
func (d *Deps) systemdVersion(ctx context.Context) int {
	journalVersion.mu.Lock()
	defer journalVersion.mu.Unlock()
	if journalVersion.done {
		return journalVersion.v
	}
	res, err := d.runToolFor(ctx, []string{"journalctl", "--version"}, false, d.logTimeout(ctx))
	if ctx.Err() != nil {
		return 0
	}
	journalVersion.done = true
	if err == nil && res.ExitCode == 0 {
		journalVersion.v = parseSystemdVersion(res.Stdout)
	}
	return journalVersion.v
}

// parseSystemdVersion reads the version from the first line of journalctl --version ("systemd 255
// (255.4-1ubuntu8)"), and returns 0 for any other output.
func parseSystemdVersion(out string) int {
	line, _, _ := strings.Cut(out, "\n")
	rest, ok := strings.CutPrefix(strings.TrimSpace(line), "systemd ")
	if !ok {
		return 0
	}
	word, _, _ := strings.Cut(rest, " ")
	v, err := strconv.Atoi(word)
	if err != nil || v < 0 {
		return 0
	}
	return v
}

// logPager reads the journal newest first (journalctl --reverse), continuing below the oldest entry
// read so far by its __CURSOR (or below the cursor of the call). Before systemd 250 (see
// reverseFixedVersion), journalctl --reverse -n n drops the newest n-1 entries on 239, so the first
// page starts from the cursor of the newest entry and includes that entry. The newest entry is found
// with journalctl --reverse -n 1, which is exact for n=1 (journalctl -n 1 without --reverse returns
// nothing with --until on 239). From 250 on, the first page is read directly with --reverse -n n.
//
// journalctl 239 refuses --since together with --cursor, so since is not passed to journalctl.
// The pager stops at the first entry older than since instead (and returns an empty cursor, which
// ends the paging).
func logPager(d *Deps, in LogQueryInput) (logPage, error) {
	base, err := journalArgs(in)
	if err != nil {
		return nil, err
	}
	fields, err := newFieldSet(in.Fields)
	if err != nil {
		return nil, err
	}
	var since time.Time
	if in.Since != "" {
		if since, err = parseSince(in.Since); err != nil {
			return nil, err
		}
	}
	failed := func(err error) error {
		return fmt.Errorf("%w (read log files with fs_read or search_grep instead, e.g. /var/log/syslog or /var/log/messages)", err)
	}
	return func(ctx context.Context, n int, cursor string) ([]LogEntry, string, error) {
		first := cursor == ""
		argv := append(slices.Clone(base), "--reverse")
		if first && d.systemdVersion(ctx) >= reverseFixedVersion {
			argv = append(argv, "-n", strconv.Itoa(n))
		} else if first {
			head, err := d.runToolFor(ctx, append(slices.Clone(argv), "-n", "1"), in.Sudo, d.logTimeout(ctx))
			if ctx.Err() != nil {
				return nil, "", ctx.Err()
			}
			if err != nil {
				return nil, "", failed(err)
			}
			cursor = firstCursor(head.Stdout)
			if cursor == "" {
				if head.ExitCode != 0 {
					return nil, "", fmt.Errorf("journalctl failed (exit %d): %s", head.ExitCode, strings.TrimSpace(head.Stderr))
				}
				return nil, "", nil
			}
			argv = append(argv, "--cursor", cursor, "-n", strconv.Itoa(n))
		} else {
			// The entry at the cursor comes first and is dropped.
			argv = append(argv, "--cursor", cursor, "-n", strconv.Itoa(n+1))
		}
		res, err := d.runToolFor(ctx, argv, in.Sudo, d.logTimeout(ctx))
		if ctx.Err() != nil {
			return nil, "", ctx.Err()
		}
		if err != nil {
			return nil, "", failed(err)
		}
		var page []LogEntry
		last := ""
		sc := bufio.NewScanner(strings.NewReader(res.Stdout))
		sc.Buffer(make([]byte, 1<<20), 16<<20)
		for sc.Scan() {
			e, cur, ok := journalEntryFields(sc.Bytes(), fields)
			if !ok || (!first && cur == cursor) {
				continue
			}
			if !since.IsZero() && journalTime(sc.Bytes()).Before(since) {
				last = "" // older entries are out of range: end the paging
				break
			}
			e.cursor = cur
			page, last = append(page, e), cur
		}
		if len(page) == 0 && res.ExitCode != 0 {
			return nil, "", fmt.Errorf("journalctl failed (exit %d): %s", res.ExitCode, strings.TrimSpace(res.Stderr))
		}
		return page, last, nil
	}, nil
}

// firstCursor returns the __CURSOR of the first journalctl -o json entry in out.
func firstCursor(out string) string {
	sc := bufio.NewScanner(strings.NewReader(out))
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		if _, cur, ok := journalEntry(sc.Bytes()); ok && cur != "" {
			return cur
		}
	}
	return ""
}

// journalTime returns the __REALTIME_TIMESTAMP (microseconds) of a journalctl -o json line.
func journalTime(line []byte) time.Time {
	var m struct {
		TS string `json:"__REALTIME_TIMESTAMP"`
	}
	if json.Unmarshal(line, &m) != nil {
		return time.Time{}
	}
	us, err := strconv.ParseInt(m.TS, 10, 64)
	if err != nil {
		return time.Time{}
	}
	return time.UnixMicro(us)
}

// journalArgs builds the journalctl command line without the entry count and without since (see
// logPager). grep is matched in Go,
// because journalctl -g requires PCRE2 build support.
func journalArgs(in LogQueryInput) ([]string, error) {
	if in.EventID != 0 {
		return nil, failure.Errorf(failure.Unsupported, "event_id is for the Windows Event Log")
	}
	argv := []string{"journalctl", "--no-pager", "-o", "json"}
	if in.User {
		argv = append(argv, "--user")
	}
	if in.Unit != "" {
		if in.User {
			argv = append(argv, "--user-unit", in.Unit)
		} else {
			argv = append(argv, "-u", in.Unit)
		}
	}
	switch in.Log {
	case "", "system":
	case "kernel":
		argv = append(argv, "-k")
	default:
		return nil, failure.Errorf(failure.Invalid, "log %q: on Linux use kernel or leave it empty", in.Log)
	}
	if in.Until != "" {
		tm, err := parseSince(in.Until)
		if err != nil {
			return nil, err
		}
		argv = append(argv, "--until", tm.Format("2006-01-02 15:04:05"))
	}
	if in.Priority != "" {
		p := strings.ToLower(in.Priority)
		switch p {
		case "error":
			p = "err"
		case "critical":
			p = "crit"
		case "information":
			p = "info"
		}
		if !slices.Contains(journalPriorities, p) {
			return nil, failure.Errorf(failure.Invalid, "unknown priority %q (use one of: %s)", in.Priority, strings.Join(journalPriorities, ", "))
		}
		argv = append(argv, "-p", p)
	}
	return argv, nil
}

// journalEntry parses one journalctl -o json line and returns its __CURSOR too.
func journalEntry(line []byte) (LogEntry, string, bool) { return journalEntryFields(line, nil) }

// journalAllExcluded are the fields that "*" does not return: the position and the timestamps are
// in the entry already (time) or have no use to the caller.
var journalAllExcluded = map[string]bool{"__CURSOR": true, "__REALTIME_TIMESTAMP": true, "__MONOTONIC_TIMESTAMP": true}

// journalFields picks the wanted fields out of one journalctl -o json entry. "*" returns every
// field except journalAllExcluded and binary values (a JSON array of numbers); a field asked for by
// name is returned whatever it holds. A field with several values (a JSON array) joins them with
// newlines.
func journalFields(m map[string]any, fs *fieldSet) map[string]string {
	if fs == nil {
		return nil
	}
	out := map[string]string{}
	for name, v := range m {
		if !fs.named(name) && !(fs.all && !journalAllExcluded[name] && !journalBinary(v)) {
			continue
		}
		if list, ok := v.([]any); ok && !journalBinary(v) {
			var parts []string
			for _, item := range list {
				parts = append(parts, journalString(item))
			}
			out[name] = strings.Join(parts, "\n")
			continue
		}
		out[name] = journalString(v)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// journalBinary reports whether v is a binary value: journalctl -o json writes it as an array of
// byte numbers.
func journalBinary(v any) bool {
	list, ok := v.([]any)
	if !ok || len(list) == 0 {
		return false
	}
	for _, item := range list {
		if _, ok := item.(float64); !ok {
			return false
		}
	}
	return true
}

// journalEntryFields is journalEntry that also picks the structured fields fs asks for.
func journalEntryFields(line []byte, fs *fieldSet) (LogEntry, string, bool) {
	var m map[string]any
	if json.Unmarshal(line, &m) != nil {
		return LogEntry{}, "", false
	}
	e := LogEntry{Message: journalString(m["MESSAGE"])}
	if us, err := strconv.ParseInt(journalString(m["__REALTIME_TIMESTAMP"]), 10, 64); err == nil {
		e.Time = time.UnixMicro(us).Format(time.RFC3339)
	}
	if p, err := strconv.Atoi(journalString(m["PRIORITY"])); err == nil && p >= 0 && p < len(journalPriorities) {
		e.Priority = journalPriorities[p]
	}
	e.Source = journalString(m["_SYSTEMD_UNIT"])
	if id := journalString(m["SYSLOG_IDENTIFIER"]); id != "" && (e.Source == "" || !strings.HasPrefix(e.Source, id)) {
		e.Source = strings.TrimSpace(id + " " + e.Source)
	}
	e.PID, _ = strconv.Atoi(journalString(m["_PID"]))
	e.Fields = journalFields(m, fs)
	return e, journalString(m["__CURSOR"]), true
}

// journalString converts a journalctl -o json field (string, number, or byte array for non-printable data) to a string.
func journalString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case []any:
		b := make([]byte, 0, len(x))
		for _, n := range x {
			if f, ok := n.(float64); ok {
				b = append(b, byte(f))
			}
		}
		s, _ := textenc.Console().DecodeUnlessUTF8(b)
		return s
	case float64:
		return strconv.FormatInt(int64(x), 10)
	}
	return ""
}

// ---- disk_list ----

// pseudoFS lists synthetic file systems excluded by default.
var pseudoFS = map[string]bool{
	"proc": true, "sysfs": true, "cgroup": true, "cgroup2": true, "devpts": true, "mqueue": true, "debugfs": true,
	"tracefs": true, "securityfs": true, "pstore": true, "bpf": true, "configfs": true, "fusectl": true,
	"hugetlbfs": true, "autofs": true, "binfmt_misc": true, "rpc_pipefs": true, "nsfs": true, "devtmpfs": true,
	"efivarfs": true, "selinuxfs": true, "ramfs": true, "squashfs": true, "fuse.gvfsd-fuse": true, "fuse.portal": true,
}

func listDisks(all bool) ([]Disk, error) {
	f, err := os.Open("/proc/self/mounts")
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []Disk
	seen := map[string]bool{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		fields := strings.Fields(sc.Text())
		if len(fields) < 3 {
			continue
		}
		dev, mnt, typ := unescapeMount(fields[0]), unescapeMount(fields[1]), fields[2]
		readOnly := len(fields) > 3 && slices.Contains(strings.Split(fields[3], ","), "ro")
		if !all && (pseudoFS[typ] || (typ == "tmpfs" && !strings.HasPrefix(mnt, "/tmp") && mnt != "/dev/shm")) {
			continue
		}
		if seen[mnt] {
			continue
		}
		seen[mnt] = true
		var st syscall.Statfs_t
		if err := syscall.Statfs(mnt, &st); err != nil {
			continue
		}
		bs := uint64(st.Bsize)
		total, free, avail := st.Blocks*bs, st.Bfree*bs, st.Bavail*bs
		if total == 0 && !all {
			continue
		}
		dk := Disk{Mount: mnt, Device: dev, Type: typ, TotalBytes: total, UsedBytes: total - free, FreeBytes: avail, ReadOnly: readOnly}
		if st.Files > 0 {
			// Some file systems (network and virtual ones) report more free inodes than they have.
			inFree := min(uint64(st.Ffree), uint64(st.Files))
			pct := float64(int(float64(uint64(st.Files)-inFree)/float64(st.Files)*1000+0.5)) / 10
			dk.InodesTotal, dk.InodesFree, dk.InodesUsedPercent = uint64(st.Files), &inFree, &pct
		}
		out = append(out, dk)
	}
	return out, sc.Err()
}

// unescapeMount decodes octal escape sequences (such as \040) in /proc/self/mounts.
func unescapeMount(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				sb.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		sb.WriteByte(s[i])
	}
	return sb.String()
}
