package tools

import (
	"cmp"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/user"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/askpass"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
	"github.com/hondarer/backscratcher-mcp/internal/version"
)

// ExecSudoInput is the input of exec_sudo.
type ExecSudoInput struct {
	Command    string `json:"command" jsonschema:"shell command line run via sudo sh -c"`
	User       string `json:"user,omitempty" jsonschema:"target user (default: root)"`
	Cwd        string `json:"cwd,omitempty" jsonschema:"working directory"`
	Stdin      string `json:"stdin,omitempty" jsonschema:"text written to command stdin"`
	Password   string `json:"password,omitempty" jsonschema:"sudo password provided by the user (passed to sudo only via askpass, never to the command or logs)"`
	TimeoutSec int    `json:"timeout_sec,omitempty" jsonschema:"timeout in seconds"`
	IOCharset
}

// AuditArgs redacts Stdin and Password for audit logging.
func (in ExecSudoInput) AuditArgs() any {
	in.Stdin = redactedLen(in.Stdin)
	if in.Password != "" {
		in.Password = "<redacted>"
	}
	return in
}

// execSudo runs a command via sudo: using sudo -n when Password is empty, or sudo -A with the
// built-in askpass helper (see askpass.Serve) so the password is never exposed to the command's stdin.
func (d *Deps) execSudo(ctx context.Context, req *mcp.CallToolRequest, in ExecSudoInput) (*mcp.CallToolResult, proc.Result, error) {
	timeout, err := d.Cfg.TimeoutArg("timeout_sec", in.TimeoutSec, time.Second, d.Cfg.DefaultTimeout)
	if err != nil {
		return nil, proc.Result{}, err
	}
	if in.Command == "" {
		return nil, proc.Result{}, failure.Errorf(failure.Invalid, "command is required")
	}
	argv := []string{"sudo", "-n"}
	var env map[string]string
	if in.Password != "" {
		var cleanup func()
		var err error
		// Keep the askpass FIFO alive until proc.Run finishes, including elevatedKill on cancellation.
		if env, cleanup, err = askpass.Env(in.Password); err != nil {
			return nil, proc.Result{}, fmt.Errorf("prepare the password for sudo: %w", err)
		}
		defer cleanup()
		argv = []string{"sudo", "-A"}
	}
	// The timeout and cancellation kill the command through sudo the same way, but always as root:
	// this argv is copied before -u is added.
	elevate := &proc.Elevation{Argv: slices.Clone(argv), Env: env, Password: in.Password}
	if in.User != "" {
		argv = append(argv, "-u", in.User)
	}
	argv = append(argv, "--", "sh", "-c", in.Command)
	output, stdin, _, err := in.resolve(in.Stdin, textenc.UTF8)
	if err != nil {
		return nil, proc.Result{}, err
	}
	prog := d.progress(ctx, req)
	if prog != nil && in.Password != "" {
		// Progress shows the last output line, which must not carry the password either.
		redact := prog.mask
		prog.mask = func(s string) string {
			return strings.ReplaceAll(redact(s), in.Password, "[REDACTED]")
		}
	}
	tap, stop := watchOutput(prog, output)
	defer stop()
	// Take a slot before the process starts. Do not wait when full.
	release, err := d.acquireExec()
	if err != nil {
		return nil, proc.Result{}, err
	}
	defer release()
	res, err := proc.Run(ctx, d.procSpec(CommandSpec{Argv: argv, Cwd: in.Cwd, Env: env}), proc.Options{
		Groups:    d.groups(),
		Elevate:   elevate,
		Stdin:     stdin,
		Output:    output,
		Timeout:   timeout,
		MaxOutput: d.Cfg.MaxOutputBytes,
		OnOutput:  tap,
	})
	if in.Password != "" {
		// Whatever --redact says, the password never appears in the result.
		res.Stdout = strings.ReplaceAll(res.Stdout, in.Password, "[REDACTED]")
		res.Stderr = strings.ReplaceAll(res.Stderr, in.Password, "[REDACTED]")
	}
	return nil, res, err
}

// PathArgs passes the working directory to the policy check as a read target.
func (in ExecSudoInput) PathArgs() (read, write []string) {
	return CommandSpec{Cwd: in.Cwd}.PathArgs()
}

// CommandArgs passes sudo and the shell sudo starts to the policy check.
func (in ExecSudoInput) CommandArgs(string) (programs []string, text string) {
	return []string{"sudo", "sh"}, in.Command
}

// SysGetInfoOutput is the output of sys_get_info.
type SysGetInfoOutput struct {
	RemoteDNS        bool   `json:"remote_dns"`
	RemoteDNSLibrary string `json:"remote_dns_library,omitempty"`
	RemoteDNSSocket  string `json:"remote_dns_socket,omitempty"`
	RemoteDNSListen  string `json:"remote_dns_listen,omitempty" jsonschema:"loopback address of the DNS server answering A/AAAA through the bridge (--remote-dns-listen)"`
	// RemoteDNSFallback is true when the adapter resolves names the bridge does not know on this host.
	RemoteDNSFallback bool `json:"remote_dns_fallback,omitempty" jsonschema:"a name the bridge answers as not found is resolved by this host's own resolver (--remote-dns-fallback); omitted when off"`
	// RemoteDNSAdapterError is why the preload adapter is not in use on this Linux target.
	RemoteDNSAdapterError string `json:"remote_dns_adapter_error,omitempty" jsonschema:"why the preload adapter is not in use (no cc or glibc headers, musl, an unusable --remote-dns-library); remote-dns then relays only through --remote-dns-listen. Omitted when the adapter is in use"`
	// RemoteDNSInactive is true when nothing relays lookups.
	RemoteDNSInactive bool `json:"remote_dns_inactive,omitempty" jsonschema:"true when the adapter is unavailable and --remote-dns-listen is not set, so remote-dns is not active and no remote-dns environment variables are set"`
	// RemoteDNSConfigured lists the OS resolver changes made for --remote-dns-configure; they are undone on exit.
	RemoteDNSConfigured []string `json:"remote_dns_configured,omitempty" jsonschema:"OS resolver changes made for this session (--remote-dns-configure), undone when it ends"`
	PermitProxy         bool     `json:"permit_proxy" jsonschema:"HTTP/HTTPS of this host can go through the bridge (--permit-proxy)"`
	ProxyURLFile        string   `json:"proxy_url_file,omitempty"`
	// Port forwarding permitted by this host; remote forwards are addresses the bridge listens on here.
	PermitForwardLocal  bool                    `json:"permit_forward_local" jsonschema:"the bridge's local forwards and SOCKS5 may connect from this host (--permit-forward-local)"`
	PermitForwardRemote bool                    `json:"permit_forward_remote" jsonschema:"the bridge's remote forwards may listen on this host (--permit-forward-remote)"`
	RemoteForwards      []forward.RemoteForward `json:"remote_forwards,omitempty" jsonschema:"remote forwards listening on this host; connect to address to reach the bridge's destination"`
	OS                  string                  `json:"os"`
	Arch                string                  `json:"arch"`
	Hostname            string                  `json:"hostname"`
	User                string                  `json:"user"`
	UID                 string                  `json:"uid"`
	Home                string                  `json:"home"`
	Cwd                 string                  `json:"cwd"`
	PathSep             string                  `json:"path_separator"`
	DefaultShell        string                  `json:"default_shell"`
	ConsoleCharset      string                  `json:"console_charset" jsonschema:"default command I/O charset (system for output_charset/stdin_charset)"`
	FileCharset         string                  `json:"file_charset" jsonschema:"default text file charset (system for charset)"`
	NumCPU              int                     `json:"num_cpu"`
	PID                 int                     `json:"pid"`
	Executable          string                  `json:"executable"`
	Version             string                  `json:"version" jsonschema:"backscratcher version"`
	GoVersion           string                  `json:"go_version"`
	ToolGroups          []string                `json:"tool_groups" jsonschema:"enabled tool groups in this session (see help)"`
	Capabilities        map[string]Capability   `json:"capabilities,omitempty" jsonschema:"target tool publication and conditional checks; not authorization for a particular request"`
	Restrictions        []string                `json:"restrictions,omitempty" jsonschema:"active policy restrictions configured on this server"`
	// DenyPrivate reports --deny-private. Omitted when off, so a default snapshot is unchanged
	// and loopback and private networks stay reachable.
	DenyPrivate bool            `json:"deny_private,omitempty" jsonschema:"--deny-private is on; loopback, link-local, private and unspecified addresses are refused, including an address a permitted host name resolves to"`
	SessionEnv  *SessionEnvInfo `json:"session_env,omitempty"`

	// Host details. Each is omitted when the OS or the permissions give no value.
	OSDistro               string      `json:"os_distro,omitempty" jsonschema:"Linux: PRETTY_NAME of /etc/os-release; Windows: product name and build"`
	Kernel                 string      `json:"kernel,omitempty" jsonschema:"Linux: uname -sr equivalent; Windows: NT version and build"`
	UptimeSec              int64       `json:"uptime_sec,omitempty" jsonschema:"seconds since the host booted"`
	Now                    string      `json:"now,omitempty" jsonschema:"current time of the host (RFC 3339)"`
	Timezone               string      `json:"timezone,omitempty" jsonschema:"local time zone name and UTC offset, e.g. JST (+09:00)"`
	LoadAvg                []float64   `json:"load_avg,omitempty" jsonschema:"Linux: 1, 5 and 15 minute load averages"`
	Memory                 *SysMemory  `json:"memory,omitempty" jsonschema:"physical memory and swap of the host (Linux, Windows)"`
	CgroupMemoryLimitBytes int64       `json:"cgroup_memory_limit_bytes,omitempty" jsonschema:"Linux: memory limit at the top of /sys/fs/cgroup (in a container, usually that of the container) when finite and below the host memory; the limit of the cgroup of this process is cgroup.memory_max_bytes"`
	CPUUsage               *CPUUsage   `json:"cpu_usage,omitempty" jsonschema:"CPU time by kind over sample_ms, in percent of all CPUs; only with sample_ms (Linux, Windows)"`
	SampledMS              int64       `json:"sampled_ms,omitempty" jsonschema:"measured period in milliseconds; only when cpu_usage was measured"`
	Cgroup                 *CgroupInfo `json:"cgroup,omitempty" jsonschema:"Linux: cgroup of this process (usage, OOM counts, CPU and pids limits); each item is omitted when unreadable"`
}

// CgroupInfo is the cgroup (v2, v1 or hybrid) that this process belongs to. Pointer fields are omitted
// when the value cannot be read, so a measured 0 is still reported. Limits are the smallest finite
// value from the process's cgroup up to the mount root.
type CgroupInfo struct {
	Version            string   `json:"version" jsonschema:"v2, v1, or hybrid (v1 controllers mixed with a v2 hierarchy)"`
	Path               string   `json:"path,omitempty" jsonschema:"cgroup path of this process"`
	MemoryCurrentBytes *uint64  `json:"memory_current_bytes,omitempty"`
	MemoryMaxBytes     *uint64  `json:"memory_max_bytes,omitempty" jsonschema:"finite memory limit"`
	OOMEvents          *uint64  `json:"oom_events,omitempty" jsonschema:"times the memory limit was hit (v2 only)"`
	OOMKillEvents      *uint64  `json:"oom_kill_events,omitempty" jsonschema:"processes killed by the OOM killer"`
	CPULimit           *float64 `json:"cpu_limit,omitempty" jsonschema:"CPUs usable (quota / period), finite only"`
	CPUThrottledCount  *uint64  `json:"cpu_throttled_count,omitempty"`
	CPUThrottledMs     *uint64  `json:"cpu_throttled_ms,omitempty"`
	PidsCurrent        *uint64  `json:"pids_current,omitempty"`
	PidsMax            *uint64  `json:"pids_max,omitempty" jsonschema:"finite pids limit"`
}

// SysMemory is the memory of the host in bytes.
type SysMemory struct {
	TotalBytes     uint64 `json:"total_bytes"`
	AvailableBytes uint64 `json:"available_bytes" jsonschema:"memory available to start new work without swapping"`
	UsedBytes      uint64 `json:"used_bytes" jsonschema:"total_bytes - available_bytes"`
	SwapTotalBytes uint64 `json:"swap_total_bytes"`
	SwapFreeBytes  uint64 `json:"swap_free_bytes"`
}

// SessionEnvInfo reports the names and metadata of the current session environment.
type SessionEnvInfo struct {
	State         string   `json:"state" jsonschema:"initializing while startup initialization runs, failed after it failed, otherwise ready"`
	Source        string   `json:"source,omitempty" jsonschema:"startup or env_init: what the state comes from; omitted before any initialization"`
	Initialized   bool     `json:"initialized"`
	Shell         string   `json:"shell,omitempty"`
	InitializedAt string   `json:"initialized_at,omitempty"`
	Added         []string `json:"added,omitempty"`
	Changed       []string `json:"changed,omitempty"`
	Removed       []string `json:"removed,omitempty"`
}

// MarshalJSON emits metadata and name arrays only when an environment is initialized.
func (info SessionEnvInfo) MarshalJSON() ([]byte, error) {
	type infoJSON struct {
		State         string    `json:"state"`
		Source        string    `json:"source,omitempty"`
		Initialized   bool      `json:"initialized"`
		Shell         string    `json:"shell,omitempty"`
		InitializedAt string    `json:"initialized_at,omitempty"`
		Added         *[]string `json:"added,omitempty"`
		Changed       *[]string `json:"changed,omitempty"`
		Removed       *[]string `json:"removed,omitempty"`
	}
	value := infoJSON{State: info.State, Source: info.Source, Initialized: info.Initialized}
	if info.Initialized {
		value.Shell = info.Shell
		value.InitializedAt = info.InitializedAt
		value.Added = namePointer(info.Added)
		value.Changed = namePointer(info.Changed)
		value.Removed = namePointer(info.Removed)
	}
	return json.Marshal(value)
}

// SysGetInfoInput is the input of sys_get_info.
type SysGetInfoInput struct {
	SampleMS int `json:"sample_ms,omitempty" jsonschema:"measure the host CPU usage over this many milliseconds (100 to 5000) and return cpu_usage; 0 or omitted: no measurement"`
}

func (d *Deps) sysGetInfo(ctx context.Context, _ *mcp.CallToolRequest, in SysGetInfoInput) (*mcp.CallToolResult, SysGetInfoOutput, error) {
	if err := validateSampleMS(in.SampleMS); err != nil {
		return nil, SysGetInfoOutput{}, err
	}
	out := SysGetInfoOutput{
		OS:             runtime.GOOS,
		Arch:           runtime.GOARCH,
		PathSep:        string(os.PathSeparator),
		DefaultShell:   d.DefaultShell,
		ConsoleCharset: textenc.Console().Name,
		FileCharset:    textenc.File().Name,
		NumCPU:         runtime.NumCPU(),
		PID:            os.Getpid(),
		Version:        version.Version,
		GoVersion:      runtime.Version(),
	}
	if d.DNS != nil {
		out.RemoteDNS = true
		out.RemoteDNSLibrary = d.DNS.Library
		out.RemoteDNSSocket = d.DNS.Socket
		out.RemoteDNSListen = d.DNS.Listen
		out.RemoteDNSConfigured = d.DNS.Configured
		out.RemoteDNSFallback = d.DNS.Fallback
		out.RemoteDNSAdapterError = d.DNS.AdapterError
		out.RemoteDNSInactive = d.DNS.Inactive
	}
	if d.Proxy != nil {
		out.PermitProxy = true
		out.ProxyURLFile = d.Proxy.File
	}
	if d.Forward != nil {
		info := d.Forward.Info()
		out.PermitForwardLocal, out.PermitForwardRemote, out.RemoteForwards = info.Local, info.Remote, info.RemoteForwards
	}
	out.Hostname, _ = os.Hostname()
	out.Cwd, _ = os.Getwd()
	out.Home, _ = os.UserHomeDir()
	out.Executable, _ = os.Executable()
	if u, err := user.Current(); err == nil {
		out.User, out.UID = u.Username, u.Uid
	}
	now := time.Now()
	zone, _ := now.Zone()
	out.Now = now.Format(time.RFC3339)
	out.Timezone = fmt.Sprintf("%s (%s)", zone, now.Format("-07:00"))
	collectHostInfo(&out)
	if in.SampleMS > 0 {
		a, b, elapsed, err := sampleTwice(ctx, in.SampleMS, func(context.Context) (cpuTimes, error) { return readCPUTimes() })
		switch {
		case ctx.Err() != nil:
			return nil, SysGetInfoOutput{}, ctx.Err()
		case err == nil:
			if usage, ok := cpuUsageBetween(a, b); ok {
				out.CPUUsage, out.SampledMS = usage, sampledMS(elapsed)
			}
		}
	}
	out.ToolGroups = d.enabledGroups()
	out.Capabilities = d.capabilities
	out.DenyPrivate = d.Policy.DenyPrivate()
	if d.Enabled("env_init") || d.Cfg.InitCommand != "" {
		out.SessionEnv = &SessionEnvInfo{State: sessionenv.StateReady}
		if d.SessionEnv != nil {
			info := d.SessionEnv.Info()
			out.SessionEnv.State, out.SessionEnv.Source = info.State, info.Source
			if snapshot := info.Snapshot; snapshot != nil {
				out.SessionEnv.Initialized = true
				out.SessionEnv.Shell = snapshot.Shell
				out.SessionEnv.InitializedAt = snapshot.CreatedAt.Format(time.RFC3339)
				out.SessionEnv.Added = nameSlice(snapshot.Added)
				out.SessionEnv.Changed = nameSlice(snapshot.Changed)
				out.SessionEnv.Removed = nameSlice(snapshot.Removed)
			}
		}
	}
	for _, kv := range d.Policy.Summary() {
		out.Restrictions = append(out.Restrictions, kv[0]+": "+kv[1])
	}
	if d.Forward != nil {
		if p := d.Forward.Info().RemotePorts; p != nil {
			out.Restrictions = append(out.Restrictions, "Allowed remote forward ports: "+p.String())
		}
	}
	return nil, out, nil
}

// enabledGroups returns the names of the groups with exposed tools.
func (d *Deps) enabledGroups() []string {
	var out []string
	for _, g := range groups {
		if d.groupEnabled(g) {
			out = append(out, g)
		}
	}
	return out
}

// ProcListInput is the input of proc_list.
type ProcListInput struct {
	Filter       string `json:"filter,omitempty" jsonschema:"case-insensitive name or command line substring"`
	PID          int    `json:"pid,omitempty" jsonschema:"root pid (returns this process and its descendants)"`
	MaxProcesses int    `json:"max_processes,omitempty" jsonschema:"max processes to return (default 500; no cap other than the output limit; negative values are an error)"`
	Sort         string `json:"sort,omitempty" jsonschema:"order: pid (default, ascending), memory (largest resident set first), cpu (most CPU time first), cpu_percent (highest current usage first; needs sample_ms) or start_time (oldest first); ties by pid"`
	User         string `json:"user,omitempty" jsonschema:"case-insensitive owner name substring"`
	State        string `json:"state,omitempty" jsonschema:"state filter (case-insensitive prefix of the state, e.g. R, S, D, Z, T on Linux)"`
	Offset       int    `json:"offset,omitempty" jsonschema:"matching processes to skip (after sorting); pass next_offset to continue a truncated listing"`
	SampleMS     int    `json:"sample_ms,omitempty" jsonschema:"measure cpu_percent of each process over this many milliseconds (100 to 5000); 0 or omitted: no measurement"`
}

// Process describes one running process. Fields unavailable on the OS or inaccessible due to permissions are omitted.
type Process struct {
	PID         int    `json:"pid"`
	PPID        int    `json:"ppid"`
	Name        string `json:"name"`
	CommandLine string `json:"command_line,omitempty"`
	User        string `json:"user,omitempty"`
	State       string `json:"state,omitempty" jsonschema:"Linux: R running, S sleeping, D uninterruptible sleep, Z zombie, T stopped, ..."`
	StartTime   string `json:"start_time,omitempty" jsonschema:"RFC 3339"`
	MemoryBytes uint64 `json:"memory_bytes,omitempty" jsonschema:"resident set size (working set on Windows)"`
	CPUTimeMs   uint64 `json:"cpu_time_ms,omitempty" jsonschema:"accumulated user + kernel CPU time in milliseconds (Linux, Windows)"`
	Threads     int    `json:"threads,omitempty" jsonschema:"number of threads (Linux, Windows)"`
	VSZBytes    uint64 `json:"vsz_bytes,omitempty" jsonschema:"virtual memory size (Linux); private committed memory on Windows"`
	// CPUPercent is set only with sample_ms, for a process that existed during the whole sampling.
	CPUPercent *float64 `json:"cpu_percent,omitempty" jsonschema:"CPU used over sample_ms in percent of one CPU (100 = one full CPU, more with several; like top); only with sample_ms"`

	// Counters for cpu_percent: the exact CPU time, and a start time that tells a reused pid apart.
	// cpuOK is false when the OS did not let the caller read the CPU time.
	cpuNs    uint64
	startKey uint64
	cpuOK    bool
}

// ProcListOutput is the output of proc_list.
type ProcListOutput struct {
	Processes       []Process `json:"processes"`
	Total           int       `json:"total" jsonschema:"matching processes before max limit"`
	PageLimitReason string    `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool      `json:"truncated,omitempty" jsonschema:"stopped at max_processes or the output limit; continue with offset=next_offset"`
	NextOffset      int       `json:"next_offset,omitempty" jsonschema:"offset of the first process not returned (only when truncated)"`
	SampledMS       int64     `json:"sampled_ms,omitempty" jsonschema:"measured period in milliseconds; only with sample_ms"`
}

// procList lists processes from /proc on Linux, the Windows API on Windows and ps on other systems,
// ordered by sort (by default by pid).
func (d *Deps) procList(ctx context.Context, _ *mcp.CallToolRequest, in ProcListInput) (*mcp.CallToolResult, ProcListOutput, error) {
	// max_processes has no cap of its own: the output limit bounds the result.
	for name, v := range map[string]int{"max_processes": in.MaxProcesses, "offset": in.Offset, "pid": in.PID} {
		if err := nonNegativeArg(name, v); err != nil {
			return nil, ProcListOutput{}, err
		}
	}
	if err := validateSampleMS(in.SampleMS); err != nil {
		return nil, ProcListOutput{}, err
	}
	if in.SampleMS == 0 && strings.EqualFold(in.Sort, "cpu_percent") {
		return nil, ProcListOutput{}, failure.Errorf(failure.Invalid, "sort cpu_percent requires sample_ms")
	}
	var all []Process
	var sampled int64
	if in.SampleMS > 0 {
		before, after, elapsed, err := sampleTwice(ctx, in.SampleMS, listProcesses)
		if err != nil {
			return nil, ProcListOutput{}, err
		}
		// The second listing is the result: processes that ended are not in it, and those started
		// during the sampling have no first reading and so get no cpu_percent.
		applyCPUPercent(before, after, elapsed)
		all, sampled = after, sampledMS(elapsed)
	} else {
		var err error
		if all, err = listProcesses(ctx); err != nil {
			return nil, ProcListOutput{}, err
		}
	}
	slices.SortFunc(all, func(a, b Process) int { return a.PID - b.PID })
	if in.PID > 0 {
		parents := make(map[int]int, len(all))
		for _, p := range all {
			parents[p.PID] = p.PPID
		}
		keep := map[int]bool{in.PID: true}
		for _, p := range descendantPIDs(parents, in.PID) {
			keep[p] = true
		}
		all = slices.DeleteFunc(all, func(p Process) bool { return !keep[p.PID] })
	}
	if in.Filter != "" {
		f := strings.ToLower(in.Filter)
		all = slices.DeleteFunc(all, func(p Process) bool {
			return !strings.Contains(strings.ToLower(p.Name), f) && !strings.Contains(strings.ToLower(p.CommandLine), f)
		})
	}
	if in.User != "" {
		u := strings.ToLower(in.User)
		all = slices.DeleteFunc(all, func(p Process) bool { return !strings.Contains(strings.ToLower(p.User), u) })
	}
	if in.State != "" {
		s := strings.ToLower(in.State)
		all = slices.DeleteFunc(all, func(p Process) bool { return !strings.HasPrefix(strings.ToLower(p.State), s) })
	}
	if err := sortProcesses(all, in.Sort); err != nil {
		return nil, ProcListOutput{}, err
	}
	out := ProcListOutput{Total: len(all), SampledMS: sampled}
	out.Processes, out.Truncated, out.NextOffset, out.PageLimitReason = pageSlice(all, in.Offset, cmp.Or(in.MaxProcesses, 500), d.Cfg.MaxOutputBytes)
	return nil, out, nil
}

// sortProcesses orders processes (already ordered by pid) by key; the sort is stable, so ties stay by pid.
func sortProcesses(all []Process, key string) error {
	switch strings.ToLower(key) {
	case "", "pid":
	case "memory":
		slices.SortStableFunc(all, func(a, b Process) int { return cmp.Compare(b.MemoryBytes, a.MemoryBytes) })
	case "cpu":
		slices.SortStableFunc(all, func(a, b Process) int { return cmp.Compare(b.CPUTimeMs, a.CPUTimeMs) })
	case "cpu_percent":
		// Highest first; processes without a measurement go last.
		slices.SortStableFunc(all, func(a, b Process) int {
			switch {
			case a.CPUPercent == nil && b.CPUPercent == nil:
				return 0
			case a.CPUPercent == nil:
				return 1
			case b.CPUPercent == nil:
				return -1
			}
			return cmp.Compare(*b.CPUPercent, *a.CPUPercent)
		})
	case "start_time":
		// Compared as times, or as strings when one does not parse; processes without a start time go last.
		slices.SortStableFunc(all, func(a, b Process) int {
			switch {
			case a.StartTime == b.StartTime:
				return 0
			case a.StartTime == "":
				return 1
			case b.StartTime == "":
				return -1
			}
			ta, ea := time.Parse(time.RFC3339, a.StartTime)
			tb, eb := time.Parse(time.RFC3339, b.StartTime)
			if ea != nil || eb != nil {
				return strings.Compare(a.StartTime, b.StartTime)
			}
			return ta.Compare(tb)
		})
	default:
		return failure.Errorf(failure.Invalid, "unknown sort %q (use pid, memory, cpu, cpu_percent or start_time)", key)
	}
	return nil
}

// descendantPIDs returns the descendants of pid, breadth first, from a pid-to-parent map.
func descendantPIDs(parents map[int]int, pid int) []int {
	children := map[int][]int{}
	for p, pp := range parents {
		if p != pp {
			children[pp] = append(children[pp], p)
		}
	}
	for _, c := range children {
		slices.Sort(c)
	}
	var out []int
	seen := map[int]bool{pid: true}
	queue := []int{pid}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		for _, c := range children[p] {
			if !seen[c] {
				seen[c] = true
				out = append(out, c)
				queue = append(queue, c)
			}
		}
	}
	return out
}
