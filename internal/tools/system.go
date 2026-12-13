package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/user"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/askpass"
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
	if in.Command == "" {
		return nil, proc.Result{}, errors.New("command is required")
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
	// The timeout and cancellation kill the root command through sudo the same way.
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
	res, err := proc.Run(ctx, d.procSpec(CommandSpec{Argv: argv, Cwd: in.Cwd, Env: env}), proc.Options{
		Groups:    d.groups(),
		Elevate:   elevate,
		Stdin:     stdin,
		Output:    output,
		Timeout:   d.Cfg.ClampTimeout(in.TimeoutSec),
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
	Restrictions        []string                `json:"restrictions,omitempty" jsonschema:"active policy restrictions configured on this server"`
	// DenyPrivate reports --deny-private. Omitted when off, so a default snapshot is unchanged
	// and loopback and private networks stay reachable.
	DenyPrivate bool            `json:"deny_private,omitempty" jsonschema:"--deny-private is on; loopback, link-local, private and unspecified addresses are refused, including an address a permitted host name resolves to"`
	SessionEnv  *SessionEnvInfo `json:"session_env,omitempty"`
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

func (d *Deps) sysGetInfo(context.Context, *mcp.CallToolRequest, struct{}) (*mcp.CallToolResult, SysGetInfoOutput, error) {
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
	out.ToolGroups = d.enabledGroups()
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
		if d.groupEnabled(g[0]) {
			out = append(out, g[0])
		}
	}
	return out
}

// ProcListInput is the input of proc_list.
type ProcListInput struct {
	Filter       string `json:"filter,omitempty" jsonschema:"case-insensitive name or command line substring"`
	PID          int    `json:"pid,omitempty" jsonschema:"root pid (returns this process and its descendants)"`
	MaxProcesses int    `json:"max_processes,omitempty" jsonschema:"max processes to return (default 500)"`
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
}

// ProcListOutput is the output of proc_list.
type ProcListOutput struct {
	Processes []Process `json:"processes"`
	Total     int       `json:"total" jsonschema:"matching processes before max limit"`
	Truncated bool      `json:"truncated,omitempty" jsonschema:"stopped at max"`
}

// procList lists processes from /proc on Linux and the Windows API on Windows, ordered by pid.
func (d *Deps) procList(ctx context.Context, _ *mcp.CallToolRequest, in ProcListInput) (*mcp.CallToolResult, ProcListOutput, error) {
	all, err := listProcesses(ctx)
	if err != nil {
		return nil, ProcListOutput{}, err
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
	out := ProcListOutput{Total: len(all)}
	if maxProcs := orDefaultInt(in.MaxProcesses, 500); len(all) > maxProcs {
		all, out.Truncated = all[:maxProcs], true
	}
	out.Processes = all
	return nil, out, nil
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
