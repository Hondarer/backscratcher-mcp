package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// SinceCandidates are the values offered for the since argument of investigate_service_failure.
var SinceCandidates = []string{"15m", "1h", "24h"}

// maxPromptValue is the longest argument value a prompt accepts.
const maxPromptValue = 255

// promptSpec is one investigation procedure: its MCP definition, the tools its text uses and the
// function that writes the text. A prompt is registered only when every tool in tools is enabled.
type promptSpec struct {
	prompt *mcp.Prompt
	tools  []string
	body   func(args map[string]string) (string, error)
}

// prompts lists the investigation procedures in display order. Every procedure uses read-only tools.
func prompts() []promptSpec {
	return []promptSpec{
		{
			prompt: &mcp.Prompt{
				Name:        "investigate_high_cpu",
				Title:       "Investigate high CPU usage",
				Description: "Steps to find which process uses the CPU of the target host and why, using read-only tools.",
				Arguments:   []*mcp.PromptArgument{{Name: "pid", Description: "process id to start from (default: the busiest process)"}},
			},
			tools: []string{"sys_get_info", "proc_list", "proc_inspect"},
			body:  highCPUBody,
		},
		{
			prompt: &mcp.Prompt{
				Name:        "investigate_disk_full",
				Title:       "Investigate a full disk",
				Description: "Steps to find what fills a disk of the target host, using read-only tools.",
				Arguments:   []*mcp.PromptArgument{{Name: "path", Description: "directory to examine (default: the root of the target)"}},
			},
			tools: []string{"disk_list", "fs_du", "search_find"},
			body:  diskFullBody,
		},
		{
			prompt: &mcp.Prompt{
				Name:        "investigate_network",
				Title:       "Investigate a network problem",
				Description: "Steps to find why the target host cannot reach a host (and port), using read-only tools.",
				Arguments: []*mcp.PromptArgument{
					{Name: "host", Description: "host name or address that cannot be reached", Required: true},
					{Name: "port", Description: "TCP port to check (default: name resolution only)"},
				},
			},
			tools: []string{"net_get_config", "net_list_interfaces", "net_check", "net_list_connections", "net_list_listeners"},
			body:  networkBody,
		},
		{
			prompt: &mcp.Prompt{
				Name:        "investigate_service_failure",
				Title:       "Investigate a failed service",
				Description: "Steps to find why a service on the target host failed, using read-only tools.",
				Arguments: []*mcp.PromptArgument{
					{Name: "service", Description: "service name (systemd unit or Windows service name)", Required: true},
					{Name: "since", Description: "how far back to read the log: " + strings.Join(SinceCandidates, ", ") + " (default 1h)"},
				},
			},
			tools: []string{"svc_status", "log_query", "svc_list"},
			body:  serviceFailureBody,
		},
	}
}

// registerPrompts adds the investigation procedures whose tools are all enabled.
func registerPrompts(s *mcp.Server, d *Deps) {
	for _, p := range prompts() {
		if !slices.ContainsFunc(p.tools, func(t string) bool { return !d.Enabled(t) }) {
			s.AddPrompt(p.prompt, func(_ context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
				text, err := p.body(req.Params.Arguments)
				if err != nil {
					return nil, fmt.Errorf("prompt %s: %w", p.prompt.Name, err)
				}
				return &mcp.GetPromptResult{
					Description: p.prompt.Description,
					Messages:    []*mcp.PromptMessage{{Role: "user", Content: &mcp.TextContent{Text: text}}},
				}, nil
			})
		}
	}
}

// promptValue returns the argument name after checking that it is one line of printable text, so
// that a value cannot add instructions of its own to the procedure.
func promptValue(args map[string]string, name string) (string, error) {
	v := strings.TrimSpace(args[name])
	if len(v) > maxPromptValue {
		return "", failure.Errorf(failure.Invalid, "%s is longer than %d bytes", name, maxPromptValue)
	}
	if strings.ContainsFunc(v, func(r rune) bool { return unicode.IsControl(r) || r == '`' }) {
		return "", failure.Errorf(failure.Invalid, "%s must be one line without control characters or backquotes", name)
	}
	return v, nil
}

// promptNumber returns an optional integer argument in [1, maxValue], or 0 when it is not given.
func promptNumber(args map[string]string, name string, maxValue int) (int, error) {
	v, err := promptValue(args, name)
	if err != nil || v == "" {
		return 0, err
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 || n > maxValue {
		return 0, failure.Errorf(failure.Invalid, "%s must be an integer from 1 to %d", name, maxValue)
	}
	return n, nil
}

func highCPUBody(args map[string]string) (string, error) {
	pid, err := promptNumber(args, "pid", 1<<31-1)
	if err != nil {
		return "", err
	}
	var sb strings.Builder
	sb.WriteString("Investigate high CPU usage on this host. Use only the read-only tools below, in this order.\n\n")
	sb.WriteString("1. Call `sys_get_info` with sample_ms=1000 to see the host and cpu_usage (user_percent, system_percent, iowait_percent, steal_percent, idle_percent, busy_percent; iowait_percent and steal_percent are Linux-only). High iowait_percent points to disk, high steal_percent to the hypervisor.\n")
	if pid > 0 {
		fmt.Fprintf(&sb, "2. Start from process %d: call `proc_list` with pid=%d to see it and its child processes. Use sort=\"cpu_percent\" and sample_ms=1000 to compare with other processes if needed.\n", pid, pid)
		fmt.Fprintf(&sb, "3. Call `proc_inspect` with pid=%d and sample_ms=1000 for its command line, threads, open files and cpu_percent.\n", pid)
	} else {
		sb.WriteString("2. Call `proc_list` with sort=\"cpu_percent\", sample_ms=1000 and max_processes=10 to find the processes with the highest current CPU usage.\n")
		sb.WriteString("3. Call `proc_inspect` with the pid of the busiest process and sample_ms=1000 for its command line, threads, open files and cpu_percent.\n")
	}
	sb.WriteString("4. Report which process uses the CPU, what it is (command line, owner, parent), whether the usage is steady, and the likely cause. Do not stop or change anything unless the user asks.\n")
	return sb.String(), nil
}

func diskFullBody(args map[string]string) (string, error) {
	path, err := promptValue(args, "path")
	if err != nil {
		return "", err
	}
	if path == "" {
		path = defaultRoot()
	}
	var sb strings.Builder
	sb.WriteString("Investigate why a disk of this host is full. Use only the read-only tools below, in this order.\n\n")
	sb.WriteString("1. Call `disk_list` to see the used_percent and free space of each file system (on Linux, also check inodes_total, inodes_free and inodes_used_percent: a file system can be full by inodes, not bytes).\n")
	fmt.Fprintf(&sb, "2. Call `fs_du` with path=%q, depth=1 and top=20 to find the largest directories; repeat on the largest entry to go deeper. Use cross_filesystems=false (the default) to stay on one file system.\n", path)
	fmt.Fprintf(&sb, "3. Call `search_find` with path=%q, type=\"file\", details=true, sort=\"mtime\" and a pattern such as \"*.log\" or \"*.gz\" to find old logs, archives and large files; check size and mod_time in the entries.\n", path)
	sb.WriteString("4. Report the file system that is full, the directories and files that take the space, and what could be removed or rotated. Do not delete anything unless the user asks.\n")
	return sb.String(), nil
}

func networkBody(args map[string]string) (string, error) {
	host, err := promptValue(args, "host")
	if err != nil {
		return "", err
	}
	if host == "" {
		return "", failure.Errorf(failure.Invalid, "host is required")
	}
	port, err := promptNumber(args, "port", 65535)
	if err != nil {
		return "", err
	}
	target := host
	if port > 0 {
		target = fmt.Sprintf("%s:%d", host, port)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Investigate why this host cannot reach %s. Use only the read-only tools below, in this order.\n\n", target)
	sb.WriteString("1. Call `net_get_config` to read the DNS servers, search domains, routes and hosts entries.\n")
	sb.WriteString("2. Call `net_list_interfaces` to check that an interface is up and has an address. Check in the routes of step 1 that there is a route to the destination.\n")
	if port > 0 {
		fmt.Fprintf(&sb, "3. Call `net_check` with targets=[%q] to check name resolution and the TCP connection (add tls=true for a TLS service). Read the failing step: DNS, connect or TLS.\n", target)
		fmt.Fprintf(&sb, "4. Call `net_list_connections` with port=%d to see the state of connections matching that local or remote port (SYN_SENT means no answer, many CLOSE_WAIT means a program on this host does not close its connections, many TIME_WAIT means connections are opened and closed often, which can use up the local ports).\n", port)
		fmt.Fprintf(&sb, "5. Call `net_list_listeners` with port=%d to see whether this host itself listens on that port (when the destination is this host).\n", port)
	} else {
		fmt.Fprintf(&sb, "3. Call `net_check` with targets=[%q] to check name resolution. Without a port it does not connect: to check the TCP connection (and TLS with tls=true), pass the target as host:port.\n", target)
		sb.WriteString("4. Call `net_list_connections` to see the state of connections (SYN_SENT means no answer, many CLOSE_WAIT means a program on this host does not close its connections, many TIME_WAIT means connections are opened and closed often, which can use up the local ports).\n")
		sb.WriteString("5. Call `net_list_listeners` to see which ports this host listens on (when the destination is this host).\n")
	}
	sb.WriteString("6. Report the first step that fails and the likely cause (DNS, route, firewall, service not listening, TLS). Do not change settings unless the user asks.\n")
	return sb.String(), nil
}

func serviceFailureBody(args map[string]string) (string, error) {
	service, err := promptValue(args, "service")
	if err != nil {
		return "", err
	}
	if service == "" {
		return "", failure.Errorf(failure.Invalid, "service is required")
	}
	since, err := promptValue(args, "since")
	if err != nil {
		return "", err
	}
	if since == "" {
		since = "1h"
	} else if _, err := parseSince(since); err != nil {
		return "", fmt.Errorf("since: %w", err)
	}
	var sb strings.Builder
	fmt.Fprintf(&sb, "Investigate why the service %s failed. Use only the read-only tools below, in this order.\n\n", service)
	fmt.Fprintf(&sb, "1. Call `svc_status` with name=%q for its state, start mode, main process and (on Linux) the latest log lines.\n", service)
	fmt.Fprintf(&sb, "2. Call `log_query` with unit=%q, since=%q and priority=\"warning\" for the log before and after the failure; read the entries around the first error. Widen since, or drop priority, if nothing is found. Page back with next_cursor when it is returned.\n", service, since)
	fmt.Fprintf(&sb, "3. Call `svc_list` with filter=%q (and state=\"failed\" to see other failures) to check related services sharing that name or description, then repeat step 1 for any of them that is not running.\n", service)
	sb.WriteString("4. Report when and how the service failed (exit code, signal, dependency, configuration) and the likely cause. Do not restart or change the service unless the user asks.\n")
	return sb.String(), nil
}

// defaultRoot is where investigate_disk_full starts without a path: the root of the target.
func defaultRoot() string {
	if runtime.GOOS == "windows" {
		if drive := os.Getenv("SystemDrive"); drive != "" {
			return drive + `\`
		}
		return `C:\`
	}
	return string(filepath.Separator)
}
