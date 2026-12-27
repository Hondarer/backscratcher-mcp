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

	"github.com/hondarer/backscratcher-mcp/internal/failure"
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
	Topic string `json:"topic,omitempty" jsonschema:"overview (default), files, edit, search, commands, jobs, network, admin, transfer, encoding, windows, policy, limits"`
}

func (d *Deps) helpGet(_ context.Context, _ *mcp.CallToolRequest, in HelpGetInput) (*mcp.CallToolResult, any, error) {
	topic := cmp.Or(in.Topic, "overview")
	if !slices.Contains(helpTopics, topic) {
		return nil, nil, failure.Errorf(failure.Invalid, "unknown topic %q; use one of: %s", topic, strings.Join(helpTopics, ", "))
	}
	return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: d.helpTopic(topic)}}}, nil, nil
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
		return d.hostSummary() + "\n\n" + helpText(topic) + d.triageHelp()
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
	fmt.Fprintf(&sb, "backscratcher executes all operations on remote host %q (%s/%s; working directory %q). Paths, programs, network, and environment belong to that host; local files are not accessible to its general tools (a bridge with transfer adds tools for local files).\n",
		host, runtime.GOOS, runtime.GOARCH, cwd)
	fmt.Fprintf(&sb, "Defaults: exec_run shell %q; console encoding %s; file encoding %s; output limit %s per call; command timeout %s (max %s).\n",
		d.DefaultShell, textenc.Console().Name, textenc.File().Name,
		exactSize(d.Cfg.MaxOutputBytes), d.Cfg.DefaultTimeout, d.Cfg.MaxTimeout)
	if d.DNS != nil && d.DNS.Library != "" {
		sb.WriteString("\nRemote DNS enabled: " + d.dnsInjectors() + " a Linux/glibc getaddrinfo adapter using LD_PRELOAD. Some VS Code child hosts remove it; custom DNS APIs are not covered. HTTP proxy destination rules still apply separately. It also sets GODEBUG=netdns=cgo (unless GODEBUG already names netdns) so cgo-built Go programs use it; CGO_ENABLED=0 Go programs, Node.js dns.resolve*, musl and static programs are not covered.\n")
	}
	if d.DNS != nil && d.DNS.AdapterError != "" {
		fmt.Fprintf(&sb, "\nRemote DNS adapter unavailable (%s); started without it (sys_get_info: remote_dns_adapter_error).", d.DNS.AdapterError)
		if d.DNS.Inactive {
			sb.WriteString(" remote-dns is NOT active: nothing relays lookups and no remote-dns environment variables are set (restart with --remote-dns-listen 127.0.0.1:53, plus --remote-dns-configure as root on Linux or as administrator on Windows with the user's approval).\n")
		} else {
			sb.WriteString(" Only the DNS server relays lookups.\n")
		}
	}
	if d.DNS != nil && d.DNS.Listen != "" && len(d.DNS.Configured) > 0 {
		fmt.Fprintf(&sb, "\nRemote DNS server on %s answers A/AAAA queries through the bridge. --remote-dns-configure added volatile OS resolver settings routing to it (%s); backscratcher removes them on exit, and if it is killed they remain until the next start with the option, backscratcher remote-dns cleanup or a restart (Linux: /etc/resolv.conf is restored only if nothing else changed it). HTTP proxy destination rules still apply separately.\n", d.DNS.Listen, strings.Join(d.DNS.Configured, "; "))
	} else if d.DNS != nil && d.DNS.Listen != "" {
		fmt.Fprintf(&sb, "\nRemote DNS server on %s answers A/AAAA queries through the bridge for every local process that queries it. It changes no OS setting: the OS resolver uses it only after an administrator routes queries there (Windows, as administrator: --remote-dns-configure with the user's approval, or the NRPT procedure in help_get topic windows; Linux, as root: --remote-dns-configure with port 53 and the user's approval; otherwise point each program at it, for example Node.js dns.setServers). HTTP proxy destination rules still apply separately.\n", d.DNS.Listen)
	}
	if d.Proxy != nil {
		fmt.Fprintf(&sb, "\nClient proxy enabled; credential URL file: %s. Use proxy_status on the bridge to diagnose denied destinations.\n", d.Proxy.File)
	}
	sb.WriteString("\nWorkflow:\n- Call sys_get_info first.\n")
	for _, line := range d.workflowLines() {
		sb.WriteString("- " + line + "\n")
	}
	sb.WriteString("- All text is UTF-8; host encodings are converted automatically. Results exceeding the output limit are truncated and flagged; narrow the request.\n")
	if r := d.Policy.Summary(); len(r) > 0 {
		sb.WriteString("\nActive policy restrictions (disallowed calls fail with a policy: error; do not attempt workarounds):\n")
		for _, kv := range r {
			fmt.Fprintf(&sb, "- %s: %s\n", kv[0], kv[1])
		}
	}
	if d.Policy.ReadOnly {
		sb.WriteString("\nThis target was started read-only: changing files, running commands, session environment changes, and write transfers need the target option --allow-write. Do not try workarounds; tell the user.\n")
	}
	fmt.Fprintf(&sb, "\nCall the help_get tool (topics: %s) for details and examples.", strings.Join(helpTopics, ", "))
	return sb.String()
}

// dnsInjectors names the exposed tools that start commands with the DNS adapter.
func (d *Deps) dnsInjectors() string {
	l := d.exposed("exec_run", "job_start")
	if len(l) == 0 {
		return "commands started by backscratcher get"
	}
	return strings.Join(l, "/") + " inject"
}

// exposed returns the names that are exposed, in order.
func (d *Deps) exposed(names ...string) []string {
	var out []string
	for _, n := range names {
		if d.Enabled(n) {
			out = append(out, n)
		}
	}
	return out
}

// all reports whether every named tool is exposed.
func (d *Deps) all(names ...string) bool {
	return len(d.exposed(names...)) == len(names)
}

// workflowLines builds the per-tool recommendations of the instructions.
// A tool is named only when it is exposed, and a multi-tool procedure is
// recommended only when every tool in it is exposed.
func (d *Deps) workflowLines() []string {
	var lines []string
	add := func(s string) { lines = append(lines, s) }
	if d.Enabled("search_find") {
		add("Locate files with search_find (globs such as **/*.py) instead of shell find.")
	}
	if d.Enabled("search_grep") {
		add("Search content with search_grep (regex, context lines, output_mode files/count) instead of shell grep.")
	}
	if d.Enabled("fs_read") {
		add("Read files with fs_read: line_start + line_numbers for source code, offset/max_bytes for large files (a negative offset reads the tail), and content_encoding base64 for binary data.")
	}
	if d.Enabled("fs_edit") {
		add("Edit files with fs_edit (exact old_string -> new_string; preserves encoding, BOM, and line endings).")
	}
	if d.Enabled("fs_write") {
		add("Use fs_write for new files or full rewrites.")
	}
	if others := d.exposed("fs_mkdir", "fs_move", "fs_copy", "fs_symlink", "fs_remove"); len(others) > 0 {
		add("Use " + strings.Join(others, "/") + " instead of shell commands.")
	}
	if d.Enabled("fs_chmod") {
		add("Change the mode of an existing file or directory with fs_chmod (octal perm, for example 0755). A symbolic link changes the target.")
	}
	if d.Enabled("exec_run") {
		text := "Run commands with exec_run (pass argv to avoid shell quoting). Each call spawns a new process: pass cwd and env instead of cd/export. stdin is closed unless provided, so interactive prompts fail immediately."
		if d.Enabled("env_init") {
			text += " For a setup script whose environment must persist (for example vcvars64.bat or env.sh), use env_init."
		}
		add(text)
	}
	if d.all("job_start", "job_read") {
		text := "Use job_start/job_read (wait_sec with until or idle_ms) for long-running commands;"
		if d.Enabled("job_write") {
			text += " stdin_open + job_write for piped input;"
		}
		add(text + " pty for terminal-dependent programs (password prompts, REPLs, ssh).")
	} else if d.Enabled("job_start") {
		add("Use job_start for long-running commands; pty for terminal-dependent programs (password prompts, REPLs, ssh).")
	}
	if d.all("job_start", "exec_run", "env_init", "env_clear", "sys_get_info") {
		add("If a build or toolchain command is not found (e.g. cl, link, nmake, or a compiler from env.sh), check sys_get_info session_env instead of retrying with cd/export: if initializing, commands wait; if failed, explain the error and recover with env_init or env_clear; if already initialized and sufficient, do not propose it again. Otherwise ask which script to use, propose env_init with that command, wait for agreement, and never guess its path. Run env_init once (e.g. cmd: call \"C:\\...\\vcvars64.bat\", bash: . ./env.sh); exec_run and job_start inherit it until env_clear.")
	}
	if d.Enabled("net_request_http") {
		add("Access host-reachable services directly with net_request_http (e.g. http://localhost:8080; unix_socket for Docker) without port forwarding.")
	}
	if d.Enabled("net_exchange") {
		add("Use net_exchange for raw TCP/TLS without port forwarding.")
	}
	if d.Enabled("net_check") {
		add("Use net_check for DNS/ports/certificates without port forwarding.")
	}
	if l := d.exposed("svc_list", "svc_status"); len(l) > 0 {
		add("Inspect services with " + strings.Join(l, "/") + ".")
	}
	if d.Enabled("svc_control") {
		add("Change services with svc_control.")
	}
	if d.Enabled("log_query") {
		add("Query logs with log_query.")
	}
	if l := d.exposed("proc_list", "proc_kill"); len(l) > 0 {
		add("Inspect or signal processes with " + strings.Join(l, "/") + ".")
	}
	if d.Enabled("disk_list") {
		add("Check disk usage with disk_list.")
	}
	return lines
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
