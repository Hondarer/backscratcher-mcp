# Network

All network tools execute **on the remote host**: `localhost` refers to the remote host, and any destination reachable from the host is accessible without port forwarding.

## net_request_http

```json
{"url": "http://localhost:8080/health"}
{"url": "https://api.internal/v1/items", "method": "POST",
 "headers": {"Content-Type": "application/json", "Authorization": "Bearer ..."},
 "body": "{\"name\": \"x\"}"}
{"url": "http://localhost/v1.43/containers/json", "unix_socket": "/var/run/docker.sock"}
{"url": "https://svc.internal/health", "connect_to": "10.0.0.5:443", "ca_cert": "/etc/pki/internal-ca.pem"}
{"url": "https://example.com/big.tar.gz", "save_to": "/tmp/big.tar.gz"}
```

- Returns `status`, `headers` (multiple values joined with `, `), `headers_multi` (the values of each header that has two or more, such as `Set-Cookie`, as arrays; omitted when none), and `response_body`. Text responses (JSON, HTML, etc.) are returned as UTF-8 text and binary responses as base64 (`response_body_encoding` overrides detection). Receiving stops at the output limit; with `auto`, text is returned up to that limit, and a body returned as base64 is cut at 3/4 of it (`response_body_truncated: true`; `response_body_bytes` gives the full size when the server sends `Content-Length`). A timeout while the body arrives returns what arrived with `timed_out: true`. Use `save_to` to stream responses of any size to a remote file, then inspect it with `fs_read` or `search_grep`; only a complete 2xx body is saved (through a temporary file), and other statuses fail with `HTTP <status>: not saved to <path>` and the start of the body.
- Follows up to 10 redirects unless `no_redirects: true`. `insecure: true` accepts self-signed or unverified certificates; `ca_cert`, `client_cert`, and `client_key` specify PEM files on the remote host.
- `connect_to` (`HOST:PORT`, IPv6 as `[::1]:443`) sends the connection for the URL host and port to another destination, while SNI, certificate verification, and `Host` keep the URL host name. It connects directly (no proxy) and cannot be combined with `unix_socket` or a `proxy` other than `none`. `--allow-host` is matched against that destination (and its resolved address), not the URL host. A redirect to another host or port does not use `connect_to`.
- A proxied request (from `HTTP_PROXY` or `HTTPS_PROXY`, the client proxy, or the `proxy` argument) checks the request host name against local resolution. It does not check the address the proxy connects to. `unix_socket`, `connect_to`, and `proxy` `"none"` connect directly. When `--deny-private` is set and that name cannot be resolved locally (lookup failure, or no addresses), `--deny-unresolved` refuses it with `cannot resolve <host> locally to check it against the denied ranges (--deny-unresolved); the upstream proxy would resolve it`. Without the flag the request is sent and the tool call records `result.reason` `unresolved: denied ranges not checked`. A literal IP is not unresolved. The flag does nothing when `--deny-private` is off. Redirects are checked the same way; the recorded reason is that of the last unresolved destination that was sent on.
- Honors `HTTP_PROXY`, `HTTPS_PROXY`, and `NO_PROXY` on the remote host; `proxy: "none"` bypasses proxies.
- `save_to` checks the destination's identity immediately before the rename, with or without `--confirm`. A change returns `the target <path> changed after it was checked; nothing was changed` and leaves the destination as it was.
- `body_file` streams a remote file as the request body.
- For HTTPS requests, `tls` reports the server certificate and verification status, plus `cipher_suite`, `alpn` (when negotiated), `ip_sans`, and the leaf `sha256` fingerprint.

## net_exchange

Connects to a TCP (or TLS) endpoint, optionally sends data, and reads until `until` matches, `idle_ms` of silence elapses (default 1000), the peer closes the connection, or `max_bytes` is reached.

```json
{"port": 6379, "send": "PING\r\n", "until": "\\r\\n"}
{"host": "mail.internal", "port": 25}
{"host": "db.internal", "port": 5432, "tls": true, "insecure": true}
{"host": "10.0.0.5", "port": 8443, "tls": true, "server_name": "svc.internal", "ca_cert": "/etc/pki/internal-ca.pem"}
```

Supports TCP, TLS, and Unix domain sockets only; no UDP and no STARTTLS. On targets with `openssl`, use `exec_run` with `openssl s_client -starttls <protocol>` to check STARTTLS. With TLS 1.3, a rejected client certificate is returned as an error such as `remote error: tls: certificate required`; with TLS 1.2 it is a `tls handshake` error.

A normal close sets `closed_by_peer`, while a reset or other read error sets `read_error` to the OS message and preserves the data read so far in `received`. A timeout sets neither field. If a TLS 1.3 server requested a client certificate and the read fails this way with zero bytes received (including the wait before sending), the tool returns an error such as `connection reset by the server after the TLS handshake (the server may have rejected the client certificate): read: connection reset by peer`.

With `tls: true`, `ca_cert` (PEM, trusted in addition to the system roots), `client_cert` plus `client_key` (PEM, for mTLS), and `server_name` (SNI and the name verified; default `host`) can be given. They are files on the remote host, subject to the path check, and are an error without `tls: true`.

## net_check

Probes multiple targets in parallel: `host:port` (DNS + TCP connect), `host` (DNS only), or URLs.

```json
{"targets": ["db.internal:5432", "https://example.com", "cache:6379", "registry.npmjs.org"], "tls": true}
```

`ca_cert`, `client_cert`, `client_key`, and `server_name` (with `tls: true` or an `https://` target) work as in `net_exchange` and apply to all targets; `ca_cert` and `server_name` decide `verified` and `verify_error`. A failed verification does not stop the check. Like `net_exchange`, it supports TCP, TLS, and Unix domain sockets only; no UDP and no STARTTLS. With TLS 1.3, if the server requests a client certificate, the check waits briefly (100 ms to 1 s) after the handshake and puts a rejection such as `remote error: tls: certificate required` in `error`, keeping the `tls` details. It offers ALPN `h2` and `http/1.1`. `tls_chain: true` adds `tls.chain`, the certificates in the order the server sent them (`subject`, `issuer`, `not_before`, `not_after`, `sha256`, `is_ca`).

`dns_types` (`A`, `AAAA`, `CNAME`, `MX`, `TXT`, `SRV`, `NS`, `PTR`) adds `dns_records` (type to values; `MX` as `{host, pref}`, `SRV` as `{target, port, priority, weight}`; `PTR` only for an IP address target) and `dns_errors` (type to reason; the other types and the TCP and TLS checks continue). An unknown type is an error. `nameserver` (`IP` or `IP:port`, default port 53) sends the `dns_types` queries and the A and AAAA resolution of the TCP destination to that server over UDP (TCP for a truncated answer) and is checked against `--allow-host` and `--deny-private`; a refusal fails the call. Without `nameserver`, `dns_types` asks the name servers of the OS configuration, and the TCP destination is resolved by the OS as before.

```json
{"targets": ["example.com:443"], "dns_types": ["A", "MX"], "nameserver": "192.0.2.53", "tls": true, "tls_chain": true}
```

Each entry returns `addresses`, `dns_ms`, `connected`, `connect_ms`, certificate details with `days_left` and `verified` (when `tls: true` or for `https://` URLs), and `error` (connection refused, timeout, unknown host, etc.).

## net_list_listeners, net_list_interfaces

`net_list_listeners` lists listening TCP and UDP sockets with `pid` and process name (filtered by `port`, `protocol`, or `process`). On Linux, processes owned by other users appear only when backscratcher runs as root. When several processes share a socket, `pid` and `process` are the lowest PID and `processes` lists all of them by PID (omitted for a single process).
`net_list_interfaces` lists network interfaces with IP addresses, MAC address, MTU, flags, and cumulative `stats` (`rx_bytes`, `tx_bytes`, `rx_packets`, `tx_packets`, `rx_errors`, `tx_errors`, `rx_dropped`, `tx_dropped`; omitted where unreadable or unsupported, such as macOS). `sample_ms` (100 to 5000) adds `rx_bytes_per_sec`, `tx_bytes_per_sec`, `rx_packets_per_sec`, and `tx_packets_per_sec` to each `stats` and `sampled_ms` to the result. Both stop at the output limit with `truncated: true` and `next_offset`; pass it as `offset` to continue.

## net_list_connections

Lists active TCP and UDP connections (like `ss` or `netstat`) with `local_addr`, `local_port`, `remote_addr`, `remote_port`, `state`, and the owning `pid` and `process`. `summary` counts connections per state (ESTABLISHED, TIME_WAIT, CLOSE_WAIT, ...) after the `proto`, `port`, and `pid` filters, so one call shows the distribution even when `state` selects one state.

- Filters: `proto` (`all` default, `tcp`, `udp`), `state` (case-insensitive), `port` (local or remote), `pid`. `max_entries` (default 500, at most 5000) and `offset` page the result; `total` is the number of matches.
- Linux and Windows only. On Linux, the owner of other users' sockets appears only when backscratcher runs as root.

## net_get_config

Returns the routing table (`routes`: `family`, `destination`, `gateway`, `prefix_len`, `interface`, `metric`, ...), `dns_servers`, `search_domains`, and `hosts_entries` of the host. `max_routes` (default 200, at most 2000) and `offset` page `routes`; the DNS settings and hosts entries come with the first page only. `hosts_truncated: true` means `hosts_entries` was cut to fit.

- Linux and Windows only. Read-only.

## Client proxy

When the target is started with `--permit-proxy` and `bridge` is started with `--proxy` and `--proxy-allow-host HOST[:PORT]`, proxy-aware HTTP/HTTPS programs on this host can reach external networks through the client over the existing SSH stdio stream. Both sides must enable the feature. HTTP requests and `CONNECT` tunnels are supported without TLS interception. Ordinary `exec_run` and `job_start` calls inherit `HTTP_PROXY` and `HTTPS_PROXY` automatically; per-call `env` settings and explicit `proxy` / `"none"` arguments in `net_request_http` take precedence, `NO_PROXY` remains effective, and `sudo` follows its own environment preservation rules. Use the bridge's `proxy_status` tool to inspect denied hosts, ports, and failure reasons, and the open proxied connections (`connections`: destination, `opened`, `age_ms`, `idle_ms`, `bytes_to_destination`, `bytes_from_destination`); this host's audit log also records each proxied request's destination and result (`proxy_connect`, with `stream_reused` for plain HTTP). Plain HTTP requests from one client connection to the same destination reuse one bridge stream (kept up to 90 s between requests); the bridge checks the destination again for every request, and `proxy_rules_update` closes streams idle between requests. A `CONNECT` tunnel or plain HTTP body with no traffic for the bridge's `--proxy-idle-timeout` (default 5 minutes, `0` disables; shown as `idle_timeout_ms` in `proxy_status`) is closed. `sys_get_info` reports only the credential URL file path (`proxy_url_file`); never print or paste its contents. Destination rules match requested host names rather than resolved IP addresses.

## Remote DNS

With `--remote-dns` on both ends, programs started by `exec_run` and `job_start` on a Linux/glibc target resolve names through the bridge (`sys_get_info`: `remote_dns`, `remote_dns_library`, `remote_dns_socket`). Names that exist only in this host's `/etc/hosts` or internal DNS fail with "name not found" unless this host was started with `--remote-dns-fallback` (`sys_get_info`: `remote_dns_fallback: true`): then a name the bridge answers as not found is resolved by this host's own `getaddrinfo`. The bridge's answer wins when it knows the name, and a timeout or relay failure never falls back. `dns_status` on the bridge records the bridge's result, so a name resolved by the fallback appears as `not_found`. The fallback is not available on Windows.

Where the adapter cannot be prepared (no `cc` or glibc headers, musl such as Alpine, an unusable `--remote-dns-library`), a Linux target continues without it and says why in `sys_get_info` (`remote_dns_adapter_error`, and `remote_dns_inactive: true` when nothing relays lookups) and in `dns_status` (`notice`); `--remote-dns-require` makes it fail at startup instead. `--remote-dns-listen` runs the DNS server on Linux too (programs that read `/etc/resolv.conf`, or are pointed at it, resolve through the bridge). As root, `--remote-dns-listen 127.0.0.1:53 --remote-dns-configure` rewrites the content of `/etc/resolv.conf` in place for the whole target and restores it on exit if nothing else changed it; get the user's approval first, because every user and service on the target then resolves through the bridge. A `CGO_ENABLED=0` Go program, Node.js `dns.resolve*`, musl programs and static programs are not relayed by the adapter. `exec_run` and `job_start` add `GODEBUG=netdns=cgo` while the adapter is in use (unless `GODEBUG` already names `netdns`).

## Port forwarding

When SSH port forwarding is unavailable, `bridge` can forward TCP ports over the same SSH stdio session. Listeners bind only to loopback (`127.0.0.1` or `::1`) and do not authenticate local connections, similar to `ssh -L` / `-R` / `-D`.

- Local forward (`bridge --forward-local`, or `forward_open` with `direction: "local"`): listens on the client machine and connects from this host (for example, to open a web server running on this host in the user's local browser).
- Remote forward (`bridge --forward-remote`, or `forward_open` with `direction: "remote"`): listens on this host and connects directly from the client machine without using proxies. Programs on this host connect to the loopback address listed under `remote_forwards` in `sys_get_info`.
- SOCKS5 (`bridge --forward-socks`, or `forward_open` with `direction: "socks"`): supports `CONNECT` without authentication; use `socks5h://` so name resolution happens on this host.

This host must permit each direction with `--permit-forward-local` (for local forwards and SOCKS5) or `--permit-forward-remote`; `sys_get_info` reports `permit_forward_local` and `permit_forward_remote`. `--forward-remote-allow-port` can restrict which ports remote forwards may bind on this host (`sys_get_info` lists allowed ports under `restrictions`, port `0` selects a free port within the allowed set, and disallowed ports fail with `listen port not allowed by target`). Outbound connections from this host respect `--allow-host`, whereas read-only mode (the default) and `--tools` do not restrict forwarding. `forward_open` and `forward_close` are published only when `bridge` has `--forward-local-allow-host` or `--forward-remote-allow-host` rules. `bridge --forward-local-deny-host` and `--forward-remote-deny-host` (same syntax as `--proxy-deny-host`) deny destinations that the allow rules would permit, for `forward_open` and SOCKS5 connections but not for persistent forwards; a denied `forward_open` fails like a destination that no allow rule matches, and a denied SOCKS5 connection is a `denied` event `destination not allowed` with `side` `bridge`. A host name that the target resolves into a denied CIDR range cannot be denied for local forwards and SOCKS5; use `--allow-host` on the target for that. Use `forward_status` on the bridge to list active forwards and inspect denied or failed connections. A session supports up to 64 concurrent streams (shared with the client proxy and remote-dns) and 16 active forwards; each local or SOCKS5 listener also accepts up to 64 connections. `forward_status` also lists the open forwarded connections in `connections` (`connection_id`, `forward_id`, `direction`, destination, `opened`, `age_ms`, `idle_ms`, `bytes_to_destination`, `bytes_from_destination`). In `forward_status` and `proxy_status` events, each connection attempt has one event, established (`allowed`) or failed (`denied`, `failed`), and `side` tells whether a denial or failure was decided on the bridge or on this host. An established connection has one more event, `result: "closed"`, when it ends, with the same `connection_id`, `duration_ms`, `bytes_to_destination`, `bytes_from_destination`, and a fixed `reason`: `closed by peer`, `connection reset`, `idle timeout` (client proxy only), `forward closed`, or `session ended`. Pass the established event's `seq` as `after_seq` to read only what came after it.
