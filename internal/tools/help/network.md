# Network

All network tools run **on the remote host**: `localhost` is the remote host, and anything reachable from it requires no port forwarding.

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

- Response fields: `status`, `headers` (multi-value headers joined with `, `), `headers_multi` (arrays for headers with two or more values, e.g. `Set-Cookie`; omitted if none), and `response_body`. For HTTPS, `tls` reports certificate details, verification status, `cipher_suite`, `alpn` (when negotiated), `ip_sans`, and leaf `sha256` fingerprint.
- Encoding and limits: text (JSON, HTML, etc.) returns as UTF-8 and binary as base64 (`response_body_encoding` overrides detection). Reading stops at the output limit; `max_bytes` above it is an error (with `auto`, base64 cuts at 3/4 of the limit), setting `response_body_truncated: true` (`response_body_bytes` gives full size when `Content-Length` is sent). A timeout during the body returns partial data with `timed_out: true`.
- `save_to` and `body_file`: `save_to` streams a response of any size to a remote file (2xx only, via a temporary file; other statuses fail with `HTTP <status>: not saved to <path>` and the start of the body). Destination identity is re-checked right before rename (with or without `--confirm`); a change returns `the target <path> changed after it was checked; nothing was changed` and leaves the destination intact. `body_file` streams a remote file as the request body.
- Redirects and TLS: follows up to 10 redirects unless `no_redirects: true`. `insecure: true` skips certificate verification; `ca_cert`, `client_cert`, and `client_key` name PEM files on the remote host.
- `connect_to` (`HOST:PORT`, IPv6 as `[::1]:443`): sends the connection there while keeping the URL host for SNI, verification, and `Host`. Connects directly (no proxy), cannot combine with `unix_socket` or `proxy` other than `none`, and matches `--allow-host` against the `connect_to` destination (and its resolved address). Redirects to another host or port do not use `connect_to`.
- Proxies: honors `HTTP_PROXY`, `HTTPS_PROXY`, and `NO_PROXY` on the remote host; `proxy: "none"` bypasses proxies. Proxied requests (via env vars, client proxy, or `proxy`) check the requested host name via local resolution—not the address the proxy reaches (`unix_socket`, `connect_to`, and `proxy: "none"` connect directly).
- Under `--deny-private`, if a proxied host name (not a literal IP) cannot be resolved locally (lookup failure or no addresses), `--deny-unresolved` refuses it with `cannot resolve <host> locally to check it against the denied ranges (--deny-unresolved); the upstream proxy would resolve it`. Without `--deny-unresolved`, the request proceeds and records `result.reason` `unresolved: denied ranges not checked`. Redirects are checked the same way (recording the last unresolved destination sent on). `--deny-unresolved` has no effect when `--deny-private` is off.

## net_exchange

Connects to a TCP (or TLS) endpoint, optionally sends data, and reads until `until` matches, `idle_ms` of silence elapses (default 1000), the peer closes, or `max_bytes` is reached. `timeout_sec` (default 10) and `idle_ms` are capped by `--max-timeout`, and `max_bytes` by 3/4 of the output limit; larger values are an error.

```json
{"port": 6379, "send": "PING\r\n", "until": "\\r\\n"}
{"host": "mail.internal", "port": 25}
{"host": "db.internal", "port": 5432, "tls": true, "insecure": true}
{"host": "10.0.0.5", "port": 8443, "tls": true, "server_name": "svc.internal", "ca_cert": "/etc/pki/internal-ca.pem"}
```

- Protocols: TCP, TLS, and Unix domain sockets only (no UDP or STARTTLS; use `exec_run` with `openssl s_client -starttls <protocol>` when `openssl` is installed).
- TLS options (require `tls: true`; path-checked remote files): `ca_cert` (PEM added to system roots), `client_cert` + `client_key` (PEM for mTLS), and `server_name` (SNI and verification name; default `host`).
- Errors and closing: rejected client certificates return an error such as `remote error: tls: certificate required` (TLS 1.3) or a `tls handshake` error (TLS 1.2). A normal close sets `closed_by_peer`; a reset/read error sets `read_error` to the OS message while keeping `received` (timeouts set neither). If a TLS 1.3 server requested a client certificate and the read fails with zero bytes received (including the wait before sending), it returns `connection reset by the server after the TLS handshake (the server may have rejected the client certificate): read: connection reset by peer` (or similar).

## net_check

Probes multiple targets in parallel: `host:port` (DNS + TCP connect), `host` (DNS only), or URLs. Returns `addresses`, `dns_ms`, `connected`, `connect_ms`, certificate details with `days_left` and `verified` (for `tls: true` or `https://`), and `error`.

```json
{"targets": ["db.internal:5432", "https://example.com", "cache:6379", "registry.npmjs.org"], "tls": true}
{"targets": ["example.com:443"], "dns_types": ["A", "MX"], "nameserver": "192.0.2.53", "tls": true, "tls_chain": true}
```

- TLS: TCP, TLS, and Unix sockets only (no UDP or STARTTLS). `ca_cert`, `client_cert`, `client_key`, and `server_name` (with `tls: true` or `https://`) work as in `net_exchange` and apply to all targets; `ca_cert` and `server_name` govern `verified` and `verify_error` (verification failure does not stop the check). Offers ALPN `h2` and `http/1.1`. Under TLS 1.3 with a client-cert request, waits briefly (100 ms to 1 s) post-handshake and puts a rejection (e.g. `remote error: tls: certificate required`) or a reset (`connection reset by the server after the TLS handshake (the server may have rejected the client certificate): ...`) in `error`, keeping `tls` details. `tls_chain: true` adds `tls.chain` in server order (`subject`, `issuer`, `not_before`, `not_after`, `sha256`, `is_ca`).
- DNS records: `dns_types` (`A`, `AAAA`, `CNAME`, `MX`, `TXT`, `SRV`, `NS`, `PTR`) adds `dns_records` (`MX`: `{host, pref}`; `SRV`: `{target, port, priority, weight}`; `PTR`: IP targets only) and `dns_errors` (other types and TCP/TLS checks continue; unknown types error).
- `nameserver` (`IP` or `IP:port`, default port 53) sends `dns_types` and TCP A/AAAA lookups there over UDP (TCP if truncated), checked against `--allow-host` and `--deny-private` (refusal fails the call). Without it, OS configuration is used.

## net_list_listeners, net_list_interfaces

- `net_list_listeners`: lists listening TCP/UDP sockets with `pid` and process name (filtered by `port`, `protocol`, or `process`). On Linux, other users' processes appear only as root. Shared sockets set `pid`/`process` to the lowest PID and list all owners by PID in `processes` (omitted for a single process).
- `net_list_interfaces`: lists interfaces with IPs, MAC, MTU, flags, and cumulative `stats` (`rx_bytes`, `tx_bytes`, `rx_packets`, `tx_packets`, `rx_errors`, `tx_errors`, `rx_dropped`, `tx_dropped`; omitted if unreadable/unsupported, e.g. macOS). `sample_ms` (100 to 5000) adds `rx_bytes_per_sec`, `tx_bytes_per_sec`, `rx_packets_per_sec`, `tx_packets_per_sec`, and `sampled_ms`.
- Both stop at the output limit with `truncated: true` and `next_offset` for `offset`.

## net_list_connections

Lists active TCP/UDP connections (like `ss`/`netstat`) with `local_addr`, `local_port`, `remote_addr`, `remote_port`, `state`, `pid`, and `process`. `summary` counts per state (`ESTABLISHED`, `TIME_WAIT`, `CLOSE_WAIT`, ...) after `proto`, `port`, and `pid` filters even when `state` narrows the list.

- Filters: `proto` (`all` default, `tcp`, `udp`), `state` (case-insensitive), `port` (local or remote), `pid`. Paged by `max_entries` (default 500, max 5000; larger values are an error) and `offset`; `total` is the match count.
- Linux and Windows only. On Linux, other users' sockets show owners only as root.

## net_get_config

Returns routing table (`routes`: `family`, `destination`, `gateway`, `prefix_len`, `interface`, `metric`, ...), `dns_servers`, `search_domains`, and `hosts_entries`. `max_routes` (default 200, max 2000; larger values are an error) and `offset` page `routes`; DNS and hosts appear on the first page only. `hosts_truncated: true` indicates `hosts_entries` was cut.

- Linux and Windows only. Read-only.

## Client proxy

- Enabling: requires `--permit-proxy` on the target plus `--proxy` and `--proxy-allow-host HOST[:PORT]` on `bridge`. Routes proxy-aware HTTP/HTTPS traffic through the client over SSH stdio without TLS interception (`HTTP` requests and `CONNECT` tunnels).
- Precedence: `exec_run` and `job_start` inherit `HTTP_PROXY` and `HTTPS_PROXY` automatically; per-call `env` and explicit `proxy` / `"none"` in `net_request_http` override them. `NO_PROXY` applies, and `sudo` follows its own env rules. Destination rules match requested host names, not resolved IPs.
- Secrets: `sys_get_info` exposes only the credential URL file path (`proxy_url_file`); never print or paste its contents.
- Reuse and timeouts: plain HTTP from one client connection to the same destination reuses one bridge stream (kept up to 90 s idle), re-checking the destination on every request; `proxy_rules_update` closes idle streams. A `CONNECT` tunnel or plain HTTP body idle for `--proxy-idle-timeout` (default 5 min, `0` disables; `idle_timeout_ms` in `proxy_status`) is closed.
- Diagnostics: `proxy_status` on the bridge shows denied hosts/ports, failure reasons, and open `connections` (destination, `opened`, `age_ms`, `idle_ms`, `bytes_to_destination`, `bytes_from_destination`). The target audit log records each proxied request as `proxy_connect` (with `stream_reused` for plain HTTP).

## Remote DNS

- Adapter and fallback: with `--remote-dns` on both ends, `exec_run` and `job_start` on Linux/glibc resolve names through the bridge (`sys_get_info`: `remote_dns`, `remote_dns_library`, `remote_dns_socket`). Names only in local `/etc/hosts` or internal DNS fail as "name not found" unless `--remote-dns-fallback` is set (`sys_get_info`: `remote_dns_fallback: true`), which falls back to local `getaddrinfo` only on not-found answers (bridge wins when known; timeouts and relay errors never fall back). `dns_status` records the bridge's `not_found` result. Fallback is unavailable on Windows.
- Unavailable adapter: without `cc`/glibc headers, on musl (e.g. Alpine), or with an unusable `--remote-dns-library`, Linux continues without it, reporting why in `sys_get_info` (`remote_dns_adapter_error`, plus `remote_dns_inactive: true` when nothing relays lookups) and `dns_status` (`notice`). `--remote-dns-require` fails at startup instead.
- Listener and system config: `--remote-dns-listen` also runs a DNS server on Linux for programs pointed at it or reading `/etc/resolv.conf`. As root, `--remote-dns-listen 127.0.0.1:53 --remote-dns-configure` rewrites `/etc/resolv.conf` in place for the whole target and restores it on exit if unchanged; obtain user approval first, because all users and services then resolve through the bridge.
- Coverage: `CGO_ENABLED=0` Go, Node.js `dns.resolve*`, musl, and static binaries bypass the adapter. While active, `exec_run` and `job_start` set `GODEBUG=netdns=cgo` unless `GODEBUG` already specifies `netdns`.

## Port forwarding

`bridge` can forward TCP ports over the SSH stdio session without SSH port forwarding. Listeners bind only to loopback (`127.0.0.1` or `::1`) without authenticating local clients (like `ssh -L` / `-R` / `-D`).

- Local forward (`bridge --forward-local`, or `forward_open` `direction: "local"`): listens on client, connects from this host (e.g. open a remote web server locally).
- Remote forward (`bridge --forward-remote`, or `forward_open` `direction: "remote"`): listens on this host, connects directly from client without proxies. Remote programs connect to `remote_forwards` in `sys_get_info`.
- SOCKS5 (`bridge --forward-socks`, or `forward_open` `direction: "socks"`): unauthenticated `CONNECT` only; use `socks5h://` to resolve names on this host.
- Target permissions: requires `--permit-forward-local` (for local and SOCKS5) or `--permit-forward-remote` (`sys_get_info`: `permit_forward_local`, `permit_forward_remote`). `--forward-remote-allow-port` restricts bound ports on this host (`restrictions` in `sys_get_info`; port `0` picks a free allowed port; disallowed ports fail with `listen port not allowed by target`). Outbound connections honor `--allow-host`; read-only mode and `--tools` do not restrict forwarding.
- Dynamic rules and deny lists: `forward_open` and `forward_close` are exposed only with `bridge` `--forward-local-allow-host` or `--forward-remote-allow-host`. `--forward-local-deny-host` and `--forward-remote-deny-host` (same syntax as `--proxy-deny-host`) block allowed destinations for `forward_open` and SOCKS5 (not persistent forwards): a denied `forward_open` fails like an unmatched allow rule, and a denied SOCKS5 connection logs a `denied` event (`destination not allowed`, `side`: `bridge`). CIDR rules from `--forward-local-deny-host` and `--forward-local-deny-private` are forwarded to the target (`deny_cidrs`) and enforced against the address the target actually dials; host-name deny rules are checked on the bridge.
- Limits: up to 64 concurrent streams per session (8 reserved for remote-dns, so non-DNS features share 56; file transfers are further capped at 16), 16 active forwards, and 56 connections per local/SOCKS5 listener.
- Status and events: `forward_status` lists active forwards, denied/failed attempts, and open `connections` (`connection_id`, `forward_id`, `direction`, destination, `opened`, `age_ms`, `idle_ms`, `bytes_to_destination`, `bytes_from_destination`). In both `forward_status` and `proxy_status`, each attempt logs `allowed`, `denied`, or `failed` with `side` (bridge or this host). Established connections emit one more event (`result: "closed"`) with `connection_id`, `duration_ms`, `bytes_to_destination`, `bytes_from_destination`, and a fixed `reason` (`closed by peer`, `connection reset`, `idle timeout` [client proxy only], `forward closed`, or `session ended`). Pass `seq` as `after_seq` to read subsequent events.
