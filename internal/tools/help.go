package tools

import (
	"cmp"
	"context"
	"embed"
	"fmt"
	"os"
	"os/user"
	"runtime"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// helpFS embeds the per-topic agent usage guides.
//
//go:embed help/*.md
var helpFS embed.FS

// helpTopics lists the help topics in display order.
var helpTopics = []string{"overview", "files", "edit", "search", "commands", "jobs", "network", "admin", "transfer", "encoding", "windows", "policy", "limits"}

// helpResourcePrefix is the MCP resource URI prefix for help topics.
const helpResourcePrefix = "backscratcher://help/"

// HelpGetInput defines arguments for the help_get tool.
type HelpGetInput struct {
	Topic string `json:"topic,omitempty" jsonschema:"overview (default), files, edit, search, commands, jobs, network, admin, transfer, encoding, windows, policy, limits, or all"`
}

func (d *Deps) helpGet(_ context.Context, _ *mcp.CallToolRequest, in HelpGetInput) (*mcp.CallToolResult, any, error) {
	topic := cmp.Or(in.Topic, "overview")
	var text string
	switch {
	case topic == "all":
		parts := []string{d.hostSummary()}
		for _, t := range helpTopics {
			parts = append(parts, helpText(t))
		}
		text = strings.Join(parts, "\n\n")
	case slices.Contains(helpTopics, topic):
		text = d.helpTopic(topic)
	default:
		return nil, nil, fmt.Errorf("unknown topic %q (use one of: %s, all)", topic, strings.Join(helpTopics, ", "))
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: text}}}, nil, nil
}

func helpText(topic string) string {
	b, err := helpFS.ReadFile("help/" + topic + ".md")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// helpTopic returns a single topic, prefixed with the host summary for overview and limits.
func (d *Deps) helpTopic(topic string) string {
	if topic == "overview" || topic == "limits" {
		return d.hostSummary() + "\n\n" + helpText(topic)
	}
	return helpText(topic)
}

// registerHelp registers each help topic as an MCP resource.
func registerHelp(s *mcp.Server, d *Deps) {
	for _, t := range helpTopics {
		uri := helpResourcePrefix + t
		title := strings.TrimPrefix(strings.SplitN(helpText(t), "\n", 2)[0], "# ")
		s.AddResource(&mcp.Resource{
			URI:         uri,
			Name:        "help-" + t,
			Title:       title,
			Description: "backscratcher usage guide: " + title,
			MIMEType:    "text/markdown",
		}, func(context.Context, *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
			text := d.helpTopic(t)
			return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: uri, MIMEType: "text/markdown", Text: text}}}, nil
		})
	}
}

// hostSummary formats the target host and server configuration as Markdown.
func (d *Deps) hostSummary() string {
	host, _ := os.Hostname()
	cwd, _ := os.Getwd()
	name := ""
	if u, err := user.Current(); err == nil {
		name = u.Username
	}
	var sb strings.Builder
	sb.WriteString("# This host\n\n")
	fmt.Fprintf(&sb, "| Item | Value |\n|---|---|\n")
	for _, kv := range [][2]string{
		{"Host", fmt.Sprintf("%s (%s/%s)", host, runtime.GOOS, runtime.GOARCH)},
		{"User", name},
		{"Working directory", cwd},
		{"Default shell for exec_run", d.DefaultShell},
		{"Console encoding (commands)", textenc.Console().Name},
		{"File encoding (system)", textenc.File().Name},
		{"Output limit per call", exactSize(d.Cfg.MaxOutputBytes)},
		{"Command timeout (default / max)", fmt.Sprintf("%s / %s", d.Cfg.DefaultTimeout, d.Cfg.MaxTimeout)},
		{"Tool groups", strings.Join(d.enabledGroups(), ", ")},
	} {
		fmt.Fprintf(&sb, "| %s | `%s` |\n", kv[0], kv[1])
	}
	if r := d.Policy.Summary(); len(r) > 0 {
		sb.WriteString("\n## Restrictions\n\n| Rule | Value |\n|---|---|\n")
		for _, kv := range r {
			fmt.Fprintf(&sb, "| %s | `%s` |\n", kv[0], kv[1])
		}
	} else {
		sb.WriteString("\nNo policy restrictions are set; tools operate with the full permissions of the host user.\n")
	}
	return strings.TrimSpace(sb.String())
}

// Instructions builds the MCP initialize instructions for the enabled tools.
func Instructions(d *Deps) string {
	host, _ := os.Hostname()
	cwd, _ := os.Getwd()
	var sb strings.Builder
	fmt.Fprintf(&sb, "backscratcher executes all operations on remote host %q (%s/%s; working directory %q). Paths, programs, network, and environment belong to that host; local files are not accessible.\n",
		host, runtime.GOOS, runtime.GOARCH, cwd)
	fmt.Fprintf(&sb, "Defaults: exec_run shell %q; console encoding %s; file encoding %s; output limit %s per call; command timeout %s (max %s).\n",
		d.DefaultShell, textenc.Console().Name, textenc.File().Name,
		exactSize(d.Cfg.MaxOutputBytes), d.Cfg.DefaultTimeout, d.Cfg.MaxTimeout)
	if d.DNS != nil && d.DNS.Library != "" {
		sb.WriteString("\nRemote DNS enabled: exec_run/job_start inject a Linux/glibc getaddrinfo adapter using LD_PRELOAD. Some VS Code child hosts remove it; custom DNS APIs are not covered. HTTP proxy destination rules still apply separately. It also sets GODEBUG=netdns=cgo (unless GODEBUG already names netdns) so cgo-built Go programs use it; CGO_ENABLED=0 Go programs, Node.js dns.resolve*, musl and static programs are not covered.\n")
	}
	if d.DNS != nil && d.DNS.AdapterError != "" {
		fmt.Fprintf(&sb, "\nRemote DNS adapter unavailable (%s); started without it (sys_get_info: remote_dns_adapter_error).", d.DNS.AdapterError)
		if d.DNS.Inactive {
			sb.WriteString(" remote-dns is NOT active: nothing relays lookups and no remote-dns environment variables are set (restart with --remote-dns-listen 127.0.0.1:53, plus --remote-dns-configure as root with the user's approval).\n")
		} else {
			sb.WriteString(" Only the DNS server relays lookups.\n")
		}
	}
	if d.DNS != nil && d.DNS.Listen != "" && len(d.DNS.Configured) > 0 {
		fmt.Fprintf(&sb, "\nRemote DNS server on %s answers A/AAAA queries through the bridge. --remote-dns-configure added volatile OS resolver settings routing to it (%s); backscratcher removes them on exit, and if it is killed they remain until the next start with the option, backscratcher remote-dns cleanup or a restart (Linux: /etc/resolv.conf is restored only if nothing else changed it). HTTP proxy destination rules still apply separately.\n", d.DNS.Listen, strings.Join(d.DNS.Configured, "; "))
	} else if d.DNS != nil && d.DNS.Listen != "" {
		fmt.Fprintf(&sb, "\nRemote DNS server on %s answers A/AAAA queries through the bridge for every local process that queries it. It changes no OS setting: the OS resolver uses it only after an administrator routes queries there (Windows: --remote-dns-configure, or the NRPT procedure in help_get topic windows; Linux, as root: --remote-dns-configure with port 53; otherwise point each program at it, for example Node.js dns.setServers). HTTP proxy destination rules still apply separately.\n", d.DNS.Listen)
	}
	if d.Proxy != nil {
		fmt.Fprintf(&sb, "\nClient proxy enabled; credential URL file: %s. Use proxy_status on the bridge to diagnose denied destinations.\n", d.Proxy.File)
	}
	sb.WriteString("\nWorkflow:\n- Call sys_get_info first.\n")
	for _, l := range []struct {
		tool, text string
	}{
		{"search_grep", "Locate files with search_find (globs such as **/*.py) and search content with search_grep (regex, context lines, output_mode files/count) instead of shell find/grep."},
		{"fs_read", "Read files with fs_read: line_start + line_numbers for source code, offset/max_bytes for large files (a negative offset reads the tail), and content_encoding base64 for binary data."},
		{"fs_edit", "Edit files with fs_edit (exact old_string -> new_string; preserves encoding, BOM, and line endings). Use fs_write for new files or full rewrites, and fs_mkdir/fs_move/fs_copy/fs_symlink/fs_remove instead of shell commands."},
		{"exec_run", "Run commands with exec_run (pass argv to avoid shell quoting). Each call spawns a new process: pass cwd and env instead of cd/export. stdin is closed unless provided, so interactive prompts fail immediately."},
		{"job_start", "Use job_start/job_read (wait_sec with until or idle_ms) for long-running commands; stdin_open + job_write for piped input; pty for terminal-dependent programs (password prompts, REPLs, ssh)."},
		{"net_request_http", "Access host-reachable services directly with net_request_http (e.g. http://localhost:8080; unix_socket for Docker), net_exchange for raw TCP/TLS, and net_check for DNS/ports/certificates without port forwarding."},
		{"svc_control", "Inspect services with svc_list/svc_status, change them with svc_control, query logs with log_query, inspect or signal processes with proc_list/proc_kill, and check disk usage with disk_list."},
	} {
		if d.Enabled(l.tool) {
			text := l.text
			if l.tool == "exec_run" && d.Enabled("env_init") {
				text += " For a setup script whose environment must persist (for example vcvars64.bat or env.sh), use env_init."
			}
			sb.WriteString("- " + text + "\n")
		}
		if l.tool == "fs_edit" && d.Enabled("fs_chmod") {
			sb.WriteString("- Change the mode of an existing file or directory with fs_chmod (octal perm, for example 0755). A symbolic link changes the target.\n")
		}
		if l.tool == "job_start" && d.Enabled("env_init") {
			sb.WriteString("- If a build or toolchain command is not found (for example cl, link or nmake on Windows, or a compiler that a project's env.sh sets up), do not retry with cd/export in exec_run: first check sys_get_info session_env. If its state is initializing, exec_run and job_start wait for the startup setup; if it is failed, explain the error to the user and recover with env_init or env_clear; do not propose setup again if it is already initialized and sufficient. Otherwise ask the user which script to use, then propose env_init with that command and wait for agreement; never guess its path. After agreement, run env_init once with the setup command (for example shell cmd with call \"C:\\...\\vcvars64.bat\", or bash with . ./env.sh). Then exec_run and job_start use that environment until env_clear, and sys_get_info shows session_env.\n")
		}
	}
	sb.WriteString("- All text is UTF-8; host encodings are converted automatically. Results exceeding the output limit are truncated and flagged; narrow the request.\n")
	if r := d.Policy.Summary(); len(r) > 0 {
		sb.WriteString("\nActive policy restrictions (disallowed calls fail with a policy: error; do not attempt workarounds):\n")
		for _, kv := range r {
			fmt.Fprintf(&sb, "- %s: %s\n", kv[0], kv[1])
		}
	}
	if d.Policy.ReadOnly {
		sb.WriteString("\nThis target was started read-only: changing files, running commands and write transfers need the target option --allow-write. Do not try workarounds; tell the user.\n")
	}
	fmt.Fprintf(&sb, "\nCall the help_get tool (topics: %s) for details and examples.", strings.Join(helpTopics, ", "))
	return sb.String()
}

func exactSize(n int) string {
	switch {
	case n >= 1<<20 && n%(1<<20) == 0:
		return fmt.Sprintf("%d MiB", n>>20)
	case n >= 1<<10 && n%(1<<10) == 0:
		return fmt.Sprintf("%d KiB", n>>10)
	}
	return fmt.Sprintf("%d bytes", n)
}
