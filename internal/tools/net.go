package tools

import (
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func registerNet(r *Registry, d *Deps) {
	add(r, groupNet, &mcp.Tool{
		Name:  "net_request_http",
		Title: "HTTP request",
		Description: "Send an HTTP(S) request from the remote host and return status, headers and body (for localhost services, internal APIs, health checks, or metrics without port forwarding). " +
			"Supports any method (read-only mode allows only GET, HEAD and OPTIONS without save_to), headers, body (text, base64 or body_file), unix_socket (e.g. Docker), connect_to, proxy, save_to (2xx only, atomic temp file + rename) for large downloads, and TLS options (insecure, ca_cert, client_cert/client_key).",
		Annotations: network(false),
	}, d.netRequestHTTP)
	add(r, groupNet, &mcp.Tool{
		Name:  "net_exchange",
		Title: "TCP exchange",
		Description: "Open a TCP (optionally TLS) or Unix socket connection from the remote host, send optional data, and read the response " +
			"(for Redis, SMTP/FTP banners, memcached, or raw protocol checks). " +
			"Stops reading on until (regex), idle_ms of silence, peer close, or max_bytes. " +
			"On a read error such as a reset, received holds any data read and read_error gives the cause. " +
			"A TLS alert or a read error with no data after a TLS 1.3 client certificate request is a tool error. Read-only mode disallows send.",
		Annotations: network(false),
	}, d.netExchange)
	add(r, groupNet, &mcp.Tool{
		Name:  "net_check",
		Title: "Check reachability",
		Description: "Check DNS resolution, TCP connectivity, and optional TLS certificates in parallel from the remote host, returning timings and certificate details. " +
			"Targets accept host:port, host (DNS only) or URLs. dns_types adds DNS records per type (dns_records, dns_errors) and nameserver (IP or IP:port, policy-checked) selects the DNS server for them and for the TCP destination. TLS results include cipher_suite, alpn, ip_sans and sha256; tls_chain adds the certificate chain.",
		Annotations: network(true),
	}, d.netCheck)
	add(r, groupNet, &mcp.Tool{
		Name:        "net_list_listeners",
		Title:       "Listening ports",
		Description: "List listening TCP and UDP sockets on the remote host with owning pid and process name (other users' processes may require root). Filter by port, protocol or process. On Linux, processes lists every process sharing a socket (pid and process match the lowest-pid owner).",
		Annotations: readOnly(),
	}, d.netListListeners)
	add(r, groupNet, &mcp.Tool{
		Name:        "net_list_interfaces",
		Title:       "Network interfaces",
		Description: "List network interfaces on the remote host with IP addresses, MAC address, MTU, flags and cumulative traffic counters (stats). sample_ms (100-5000) adds per-second rates and sampled_ms.",
		Annotations: readOnly(),
	}, d.netListInterfaces)
}
