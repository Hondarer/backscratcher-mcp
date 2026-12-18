package tools

import "github.com/modelcontextprotocol/go-sdk/mcp"

// registerSystemInvestigation registers the read-only investigation tools of the network and admin
// groups that report what the host is doing: connections, network configuration and process details.
func registerSystemInvestigation(r *Registry, d *Deps) {
	add(r, groupNet, &mcp.Tool{
		Name:  "net_list_connections",
		Title: "Network connections",
		Description: "List active TCP and UDP connections on the remote host (like ss or netstat) with local and remote address, state, owning pid and process name, " +
			"plus a summary of connection counts per state (ESTABLISHED, TIME_WAIT, CLOSE_WAIT, ...). " +
			"Filter by proto, state, port (local or remote) or pid; page with max_entries and offset. Other users' processes may require root. Linux and Windows only.",
		Annotations: readOnly(),
	}, d.netListConnections)
	add(r, groupNet, &mcp.Tool{
		Name:  "net_get_config",
		Title: "Network configuration",
		Description: "Get the routing table (routes), DNS resolver settings (dns_servers, search_domains) and hosts file entries of the remote host. " +
			"Routes are paged with max_routes and offset; the DNS settings and hosts entries come with the first page. Linux and Windows only.",
		Annotations: readOnly(),
	}, d.netGetConfig)
	add(r, groupAdmin, &mcp.Tool{
		Name:  "proc_inspect",
		Title: "Inspect process",
		Description: "Inspect one process by pid in detail: ppid, name, user, state, executable path, working directory, command line, threads, CPU time, rss/vsz/swap memory, cgroup " +
			"and open file descriptors (type and target, paged with max_fds and offset). " +
			"sample_ms (100 to 5000) also measures cpu_percent (100 = one full CPU); the call fails if the process exits meanwhile. " +
			"Linux reads /proc; Windows reports what Win32 offers and names the rest in unsupported_fields. Fields of other users' processes may need root.",
		Annotations: readOnly(),
	}, d.procInspect)
}
