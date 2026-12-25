# HTTP proxy through the client

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/client-proxy.md](../ja/client-proxy.md)) is the single source of truth (SSOT) and takes precedence if they differ.

When a target machine cannot reach external networks directly, HTTP proxy-aware applications on the target can route HTTP and HTTPS traffic through the client-side `bridge` network. Traffic shares the existing SSH standard input/output session without requiring SSH port forwarding. This feature is disabled by default. For non-HTTP TCP traffic or connections in the opposite direction, use [port forwarding](port-forward.md).

Because this feature does not use `sshd` forwarding, `sshd` settings such as `no-port-forwarding` and `AllowTcpForwarding no` do not block it. It is available only when the target is started with `--permit-proxy`.

In this document, the *internet proxy* (or upstream proxy) is the proxy that `bridge` uses to reach the internet, and the *target relay proxy* is the proxy that listens on `127.0.0.1` of the target and relays to `bridge` ([Three proxies](ssh-proxy.md#three-proxies)). `the upstream proxy` in a `reason` means the internet proxy.

## Startup

Enable the feature explicitly on both ends and specify destination allow rules on `bridge`:

```bash
backscratcher bridge --proxy --proxy-allow-host 'packages.example.com:443' -- \
    ssh -T target /path/to/backscratcher --mcp --permit-proxy
```

- Pass `--proxy` and one or more `--proxy-allow-host` flags (repeatable) on `bridge`, and `--permit-proxy` on the target.
- Enabling only one side, running different channel protocol versions on the two ends, or passing an invalid allow rule causes startup to fail. When only the `backscratcher` versions differ, a warning is printed and startup continues.
- `--no-transfer` can be used alongside `--proxy`.
- Repeatable `--proxy-deny-host HOST[:PORT]` supplies explicit deny rules.
- `--proxy-deny-private` (no value, requires `--proxy`, off by default) pins loopback, link-local, private, and unspecified addresses (`0.0.0.0/8`, `::/128`) into the deny rules. `proxy_rules_update` cannot remove the pin.
- `--proxy-deny-unresolved` (no value, requires `--proxy`, off by default) refuses an upstream-proxied destination whose name cannot be resolved locally when a deny range is set. `proxy_rules_update` cannot remove it. See [Destination allow and deny rules](#destination-allow-and-deny-rules).
- `--proxy-idle-timeout DURATION` (for example `30m`, requires `--proxy`) sets the idle timeout for `CONNECT` tunnels and plain HTTP bodies. Default is `5m`; `0` disables it. Positive values below 1 second and negative values are startup errors. See [Limits and shutdown](#limits-and-shutdown).
- Add `--proxy-allow-rule-updates` to permit session-local rule changes over MCP. Without it, the update tool is not exposed.

For the full list of options, see [Syntax in the Client Subcommand Reference](client.md#syntax) for `bridge` and [Options in the Reference](reference.md#options) for the target.

```mermaid
flowchart LR
    subgraph Target["Target"]
        App["Application"] --> Proxy["127.0.0.1<br/>Authenticated HTTP proxy"]
    end
    subgraph Client["Local client"]
        Bridge["bridge<br/>Destination allow rules"]
        InternetProxy["When an internet proxy is configured"]
    end
    Proxy <-->|"SSH stdio / Binary Framing (v3)"| Bridge
    Bridge <--> External["External server"]
    Bridge <--> InternetProxy
    InternetProxy <--> External
```

Figure: Traffic path of the HTTP proxy through the client

Both standard HTTP proxy requests and `CONNECT` tunnels are supported. TLS traffic is neither decrypted nor re-signed. Targets are supported on Linux and Windows; `bridge` is supported on Linux, Windows, and macOS.

## Routing and restrictions

### Destination allow and deny rules

Like `--allow-host` on the target, `--proxy-allow-host` and `--proxy-deny-host` accept a host name glob or a CIDR range with an optional port (for example, `packages.example.com:443`, `*.example.com:443`, or `10.0.0.0/8:443`), with several rules separated by commas.

- **Precedence**: A destination that matches both an allow rule and a deny rule is denied.
- **Normalization**: Rules and hosts are compared regardless of letter case, a trailing dot (`example.com.`), and the spelling of an IP address (IPv6 shorthand, the IPv4-mapped form `::ffff:127.0.0.1`, and so on).
- **`unix:` rules**: Because destinations are TCP, they are refused with the reason.
- **Host name rules**: Check the requested host name.
- **Allow CIDR rules**: Permit a destination when every IP address of the destination lies in the range of one rule. Several rules that only together cover all the addresses do not permit it. For a host name, the addresses resolved on the `bridge` machine are judged.
- **Deny CIDR rules**: Deny a destination when any of its IP addresses lies in the range. For a host name, the addresses resolved on the `bridge` machine are judged, as for the allow CIDR rules.
- **Number of name resolutions**: The decision for one request (deny, allow, and the check for a name that cannot be resolved locally) resolves the destination name once and judges the same set of addresses. The result is not kept across connections: later requests and the re-check at connection time resolve again.
- **Direct connections and upstream proxies**: The address actually connected to is checked only when `bridge` connects directly. Through an upstream proxy (`HTTP_PROXY`, `HTTPS_PROXY`; a destination matching `NO_PROXY` is connected to directly), the destination name is checked against local resolution, and the address the upstream proxy resolves and connects to is not checked.
- **`--proxy-deny-private`**: Left unset, loopback, link-local, private, and unspecified addresses (`0.0.0.0/8`, `::/128`) and static addresses on a closed network stay reachable. When set, it pins the ten CIDRs in [Network destinations](reference.md#network-destinations---allow-host) into the deny rules, lists them in `deny_hosts`, and refuses even a permitted host name if any resolved address or the address actually connected to lies in those ranges. `proxy_status` includes `deny_private` as `true`, and omits the field when the option is off.
- **`--proxy-deny-unresolved`**: Refuses a request that goes through the upstream proxy when a deny range is set (a CIDR deny rule, or `--proxy-deny-private`) and the destination name cannot be resolved locally. This covers a lookup failure and an empty address list.
    - **When set**: It returns the same HTTP `403` as other denied destinations (body `Forbidden`). `CONNECT` is refused too. `proxy_status` records `cannot resolve <host> locally to check it against the denied ranges (--proxy-deny-unresolved); the upstream proxy would resolve it` as `reason`.
    - **When omitted**: The request is sent on. The target audit log records `proxy_connect` with `result` `allowed` and `reason` `unresolved: denied ranges not checked`.
    - **Not covered**: It does nothing for literal IP addresses, name-only deny rules with no CIDR, or configurations with no deny range.

### Environment variables and scope

- **Client environment variables**: `bridge` honors the client's `HTTP_PROXY`, `HTTPS_PROXY`, and `NO_PROXY` environment variables (and their lowercase variants) at startup, so internet proxies are supported. Target environment variables are never copied to the client. Failed relay connections do not fall back to direct connections or retry automatically.
- **Target child process environment**: Processes started on the target via `exec_run` and `job_start` first receive the session environment, then have `HTTP_PROXY` and `HTTPS_PROXY` (and their lowercase variants) set to the target relay proxy URL while keeping `NO_PROXY`. Automatic DNS settings, `--unset-env`, and per-call `env` arguments are applied afterward in that order (environment variable names on Windows are case-insensitive).
- **Precedence in tools**: An explicit `proxy` argument (a proxy URL or `none`) in `net_request_http` takes precedence; when omitted, the target relay proxy and `NO_PROXY` apply (requests with `unix_socket` or `connect_to` always connect directly). `exec_sudo` follows `sudo`'s own environment preservation rules, so proxy variables are not guaranteed to propagate automatically.
- **Scope of restrictions**: This feature does not isolate all OS-level networking. Because `CONNECT` can carry arbitrary TCP streams to allowed ports, permit only the specific hosts and ports required. Any `--allow-host` rules on the target continue to apply to the `net_*` tools.

### Distinguishing DNS failures from denied destinations

This is an HTTP proxy, not a relay for the target OS's DNS queries. When an application sends a hostname to the proxy, resolution happens on the client side (or through the configured internet proxy route). Thus HTTP/HTTPS can work through the proxy even when `getaddrinfo` or `nslookup` fails in a container without networking. For Linux/glibc programs that call `getaddrinfo` before connecting to the proxy, combine this feature with [client-side name resolution (remote-dns)](remote-dns.md) (`--remote-dns`).

`destination not allowed` in `proxy_status` means the destination allowlist rejected the request; it is not a DNS error (HTTP returns `403`, and HTTPS receives `403` for `CONNECT`). A refusal by `--proxy-deny-unresolved` also returns HTTP `403`, with the error text noted above recorded as `proxy_status` `reason`. Compare requests to allowed hosts, denied hosts and ports, and application errors.

### Windows targets

On Windows targets, PowerShell 7 `Invoke-WebRequest`, git, and Python `urllib.request` use the relay proxy with `HTTPS_PROXY` alone. The following two clients need extra options.

Table: Clients that need extra options on Windows targets

| Client | Symptom | Remedy |
|---|---|---|
| `curl.exe` (bundled with Windows, Schannel TLS) | `CONNECT` succeeds, but certificate revocation endpoints (CRL, OCSP) are unreachable and the request fails with `CRYPT_E_REVOCATION_OFFLINE` (exit code 35) | Pass `--ssl-revoke-best-effort` (skips the check when it cannot complete). To keep revocation checks, allow the certificate authority's CRL and OCSP destinations with `--proxy-allow-host` |
| Windows PowerShell 5.1 `Invoke-WebRequest` and `Invoke-RestMethod` | They ignore `HTTPS_PROXY`, resolve the name on the target, and fail | Pass `-Proxy` and `-ProxyCredential` (below) |

```powershell
$u = [Uri]$env:HTTPS_PROXY
$user, $pass = $u.UserInfo.Split(':', 2)
$cred = New-Object PSCredential($user, (ConvertTo-SecureString ([Uri]::UnescapeDataString($pass)) -AsPlainText -Force))
Invoke-WebRequest -UseBasicParsing -Proxy "http://$($u.Authority)" -ProxyCredential $cred https://api.github.com/zen
```

The proxy URL contains credentials; do not print the variable's value.

- When the target `backscratcher.exe` was started from PowerShell 7, Windows PowerShell 5.1 started from it inherits the PowerShell 7 `PSModulePath`, and `ConvertTo-SecureString` above fails with "module could not be loaded". Set `PSModulePath` to the machine value (the result of `[Environment]::GetEnvironmentVariable('PSModulePath','Machine')`) in the `env` of `exec_run`.
- PowerShell 7 sends the first request without credentials and resends it with credentials after a `407`. Each request therefore records one `proxy_status` event with `reason` `authentication` and `result` `failed`, while the request itself succeeds.
- `winget` does not use `HTTPS_PROXY` and does not go through the relay proxy. The `--proxy` option of `winget` (enabled by the admin setting `ProxyCommandLineOptions`) cannot use the relay proxy either because its downloader (WinINet) rejects proxy URLs with credentials and fails with `InternetOpen() failed.` (`0x80070057`).

## Authentication and diagnostics

The target relay proxy binds only to an ephemeral port on IPv4 loopback (`127.0.0.1`) and requires a session-specific proxy authentication token.

- Other processes running under the same OS user can read the authenticated proxy URL from the file path reported in `proxy_url_file` of `sys_get_info`. Do not paste the contents of that file into conversations or general logs.
- The URL file is created with user-only permissions and removed on normal exit or disconnection (startup fails if user-only permissions cannot be set). Even if a file remains after a forced termination, its token is invalid in subsequent sessions.
- Session tokens are masked in tool results, audit logs, and progress notifications, whether or not `--redact` is given.

### proxy_status (bridge)

Use the read-only `proxy_status` tool on `bridge` to inspect the proxy state and any denied destinations or failure reasons:

```json
{"after_seq": 0, "max_events": 20}
```

- **Inputs**: `after_seq` (non-negative integer, default `0`) and `max_events` (1–100, default `20`; `0` is the same as omitting it).
- **Outputs**: The fields in the following table.

Table: proxy_status output

| Field | Meaning | Omitted when |
| --- | --- | --- |
| `enabled` | Whether the proxy is enabled (always `true`) | Never |
| `state` | State of the session (`ready` or `disconnected`) | Never |
| `idle_timeout_ms` | Idle timeout in milliseconds; `0` when disabled | Never |
| `allow_hosts` | Destination allow rules | Never |
| `deny_hosts` | Destination deny rules, including the ranges pinned by `--proxy-deny-private` | Never |
| `deny_private` | `true` when `--proxy-deny-private` is set | Off |
| `deny_unresolved` | `true` when `--proxy-deny-unresolved` is set | Off |
| `rules_revision` | Revision number of the rules | Never |
| `connections` | Open established connections | Never |
| `active_connections` | Number of open streams of the session (other features such as port forwarding included) | Never |
| `events` | History of connection events | Never |
| `next_seq` | Value to pass as `after_seq` to fetch what follows | Never |
| `truncated` | Whether there are dropped or unreturned events | Never |

`connections` is the array of open established connections (HTTP request streams and `CONNECT`) in ascending `connection_id` order. It never exceeds the non-DNS concurrent connection limit (56), so it is never truncated. Each entry contains:

- `connection_id` (matching `connection_id` in events), destination `host` and `port`, `opened` (RFC 3339), `age_ms` (milliseconds since establishment), and `idle_ms` (milliseconds since data last flowed in either direction).
- `bytes_to_destination` and `bytes_from_destination`. For an HTTP request stream, these are the request bytes read from the stream and response bytes written to the stream by `bridge` (headers included), totaled over every request on the stream.

`events` retains up to the latest 100 entries in ascending `seq` order, each containing `seq`, `time`, `connection_id`, `side`, `host`, `port`, `result` (`allowed` / `denied` / `failed` / `closed`), `reason`, and `count` (normally `1`; the number of failures in an event that merges consecutive authentication failures). Pass `next_seq` as `after_seq` on subsequent calls to fetch new events; `truncated` indicates dropped or unreturned events.

- Each connection attempt (HTTP request stream or `CONNECT`) produces one established (`allowed`) or failed (`denied` / `failed`) event. For an HTTP request stream, `allowed` is determined when the response to the first request arrives.
- When an established connection ends, one `closed` event is recorded with the same `connection_id`, `host`, and `port`, plus `reason`, `duration_ms` (milliseconds), `bytes_to_destination`, and `bytes_from_destination`. Passing the established event's `seq` as `after_seq` reads only subsequent events (including `closed`). Failed and denied connections have no `closed` event.
- If a later request on an HTTP request stream is denied by destination rules, one `denied` event is recorded with a new `connection_id`, and the stream is closed ([Plain HTTP connection reuse](#plain-http-connection-reuse)).
- `connection_id` is assigned at attempt start from a counter shared with port forwarding, including for limit refusals and authentication failures. `side` identifies where a denial or failure was decided (`bridge` or `target`) and is omitted for `allowed` and `closed`.

The `reason` of a connection attempt event (`allowed`, `denied`, `failed`) is one of the following fixed strings.

Table: Connection attempt event reasons

| `reason` | Meaning |
| --- | --- |
| `connection established` | The connection was established (`allowed`) |
| `destination not allowed` | The destination matches no allow rule, or matches a deny rule (`denied`) |
| `connection limit reached` | The concurrent connection limit was reached (`denied`) |
| `authentication` | Authentication to the target relay proxy failed (`failed`). `count` holds consecutive failures |
| `connection refused`, `host unreachable`, `name not resolved`, `connection timeout`, `connection failed` | The connection to the destination failed (`failed`) |

Only the `reason` of an attempt refused by `--proxy-deny-unresolved` (`denied`) contains the destination name: `cannot resolve <host> locally to check it against the denied ranges (--proxy-deny-unresolved); the upstream proxy would resolve it`. When the same destination is allowed through, the established `reason` on `bridge` stays `connection established`.

The `reason` of a `closed` event is one of the following.

Table: closed event reasons

| `reason` | Meaning |
| --- | --- |
| `closed by peer` | Either end closed normally. For an HTTP request stream, includes closing after a `Connection: close` response |
| `connection reset` | Ended with a forced disconnect or a read/write error |
| `idle timeout` | Closed by the idle timeout (`--proxy-idle-timeout`, 5 minutes by default). For an HTTP request stream, reading the request body or writing the response stalled for that long, or waiting for the next request exceeded 90 seconds (or the idle timeout when shorter) |
| `session ended` | Closed when the MCP session ended |

The same metadata is written to `bridge` standard error. Request bodies, URL paths and query strings, and credentials are never included in diagnostics. When a destination is denied, inspect `host`, `port`, and `reason` and allow only destinations authorized by the user. With the update tool enabled, apply changes without reconnecting; otherwise change startup options and reconnect. The agent must not widen access on its own.

### proxy_rules_update (bridge)

Starting `bridge` with `--proxy --proxy-allow-rule-updates` exposes `proxy_rules_update` to change destination allow and deny rules during the session. No additional target option is needed. This does not enable a proxy that was disabled at startup.

1. Read `allow_hosts`, `deny_hosts`, and `rules_revision` from `proxy_status` (initial revision `1`).
2. Submit **both complete replacement lists**, including existing rules to retain, with the observed revision. This is not a patch/add API. Only make user-authorized changes.

```json
{
  "expected_revision": 1,
  "allow_hosts": ["api.github.com:443", "hondarer-soft.com:443"],
  "deny_hosts": []
}
```

- Returns the updated `allow_hosts`, `deny_hosts`, and `rules_revision`.
- Validates all input rules before atomically replacing them. Invalid rules or a stale revision leave the state unchanged (re-read `proxy_status` on conflict).
- Deny (`deny_hosts`) takes precedence over allow (`allow_hosts`). An empty `allow_hosts` rejects all new connections.
- Ranges pinned by `--proxy-deny-private` are neither duplicated when repeated in `deny_hosts` nor removed when omitted; the update replaces only the other deny rules. `--proxy-deny-unresolved` likewise stays in force across updates.
- Updated rules apply to new relay connections and to every later request on a plain HTTP stream. In-flight requests and established `CONNECT` tunnels are not disconnected, while plain HTTP streams waiting between requests are closed.
- Changes apply only in memory for the current session (`bridge` logs the revision and both lists to standard error). Configuration files are not modified; subsequent sessions revert to the startup options.
- Applies only to the client HTTP/HTTPS proxy; target `--allow-host`, port forwarding rules, and `remote-dns` settings are unchanged.

### Target audit log

The target's audit log records the following entries:

- `proxy_connect`: Recorded for each HTTP request or `CONNECT` tunnel.
    - **Recorded**: The request kind (`http` / `connect`), destination host and port, result (`allowed` / `denied` / `failed`), and reason. HTTP requests also carry `stream_reused` (`true` for a reused held stream) and inherit the reason of the request that opened the stream.
    - **Not recorded**: URL paths and queries, headers, bodies, and credentials.
    - **`allowed` for an HTTP request**: `allowed` means that the relay stream to `bridge` was opened, not that the connection to the destination succeeded. A request whose connection from `bridge` later fails (HTTP `502`) is still logged as `allowed`.
    - **Destination name that cannot be resolved locally**: When an upstream-proxied name could not be resolved locally and passed without checking deny ranges, `reason` is `unresolved: denied ranges not checked` (`result` is `allowed`). When `--proxy-deny-unresolved` refuses it, `reason` is `destination not allowed`.
- `proxy_auth_failed`: Counts proxy authentication failures (HTTP `407`). The first failure is logged immediately with count 1; subsequent failures are aggregated and logged once per minute, with any remainder flushed when the session ends. Destination hosts of unauthenticated requests are not logged.

## Plain HTTP connection reuse

Plain HTTP (`http://`) requests are sent over reused connections.

```text
User's app -- (1 connection) -- target proxy -- (stream) -- bridge -- (destination connection) -- destination
```

- **Target**: For each connection from a user's app, the target holds at most one stream, to the destination (host and port) of the last request. Subsequent requests to the same destination reuse that stream; a different destination closes the held stream and opens a new one. There is at most one plain HTTP stream per user connection, and different connections never share streams.
- **`bridge`**: Within one stream, the connection to the destination (or upstream proxy) is kept alive and reused. It closes when the stream closes. The address actually connected to is checked on every new direct connection to the destination.
- **Destination check**: `bridge` checks the destination allow and deny rules and `--proxy-deny-unresolved` again before sending every later request on a stream. A refused request gets `403` with `Connection: close`, and the stream is closed.
- **End of the hold**: The held stream closes on client disconnect, a request or response with `Connection: close`, waiting longer than 90 seconds for the next request (or `--proxy-idle-timeout` when shorter), rule changes via `proxy_rules_update` (only streams waiting between requests), a communication error, or session end.
- **Request right after a close**: When `bridge` has just closed the held stream, a request without a body is resent once on a new stream. A request with a body is not resent and gets `502`.
- `CONNECT` (HTTPS) uses one tunnel and is not part of this reuse.

## Limits and shutdown

- **Concurrency**: A session supports up to 64 concurrent streams in total, with 8 slots reserved exclusively for [remote-dns](remote-dns.md); the HTTP proxy, [port forwarding](port-forward.md), and file transfers share up to 56 non-DNS streams. The proxy listener on the target also accepts up to 56 connections, unauthenticated and idle ones included, and answers more with `503`. Refusals at the limit are recorded as `proxy_status` events (`connection limit reached`) and on `bridge` standard error.
- **Flow control**: A data frame carries up to 32 KiB of raw binary payload (no Base64), and each stream direction has a 512 KiB flow-control window. Control frames and keepalive take priority, and MCP messages share the link fairly by bytes with stream data.
- **Timeouts**: Connections from `bridge`, and the headers of the first HTTP request and of responses, time out after 30 seconds, and graceful shutdown waits up to 5 seconds. The idle timeout (`--proxy-idle-timeout`, 5 minutes by default, `0` disables it) is sent to the target when the channel starts and applies to `CONNECT` tunnels and plain HTTP bodies on both ends (raise it for long silences such as LLM streaming responses and SSE). With an older `bridge` that does not send the value, the target uses 5 minutes. Between plain HTTP requests, a stream waits 90 seconds (or the idle timeout when shorter).
- **HTTP error status codes**: Denied destinations return `403`, authentication failures return `407`, reaching the stream limit returns `503`, failed connections from `bridge` return `502`, and connection timeouts return `504`. Errors after a `CONNECT` tunnel is established close the stream. Disconnecting the MCP session closes the loopback listener and all active relay connections.
- **Truncated responses**: When the body of a plain HTTP (`http://`) response is cut off during the relay (SSH disconnection, destination server closing the connection, or timeout), the proxy closes the client connection without marking the end of the response so a short body is never taken for a complete response. A response whose destination server gives neither a length nor a chunked end, and marks the end by closing the connection, cannot be distinguished when cut off. The proxy also keeps sending the request body after it starts writing the response, so destinations that answer before receiving the whole request body work as well.
- **Relationship to MCP restriction flags**: `--tools` and the read-only mode (no `--allow-write`) on the target govern which MCP tools are published; they do not restrict traffic passing through the HTTP proxy. Control proxy access via explicit enablement on both ends and `--proxy-allow-host` rules on `bridge`.

## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Relay proxy, allow/deny rules (including CIDR), `--proxy-deny-private` (unrestricted by default; pin not removable by `proxy_rules_update`), authentication, concurrency limit, `proxy_status` (`connections`, `closed` reasons, `deny_private`), `proxy_rules_update`, audit log, closing client connection on truncated plain HTTP responses (chunked, `Content-Length`, `bridge` channel close), relaying responses arriving before request body finishes | Verified | Automated tests (`internal/clientproxy`). CI (GitHub Actions: `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) |
| `--proxy-deny-unresolved` (sent by default with `proxy_connect` `reason` `unresolved: denied ranges not checked`; refused with flag; no-op without deny range; not removable by `proxy_rules_update`; `deny_unresolved` in `proxy_status`), direct-connection address check and upstream-proxy local-resolution check (both lookup failure and empty response) | Verified | Automated tests (`internal/clientproxy`). CI as in the row above |
| Name resolution in the decision for one request (resolved once, deny and allow judge the same addresses, nothing kept across connections, several rules covering together do not permit, lookup failure) | Verified | Automated test (`internal/policy`, `internal/clientproxy`) |
| `--proxy-idle-timeout` (default, `0` disables, startup errors for out-of-range and without `--proxy`), `hello` propagation (5 minutes with older `bridge`), closing idle `CONNECT`/plain HTTP body with short value, no close with `0`, `idle_timeout_ms` in `proxy_status` | Verified | Automated tests (`internal/clientproxy`, `internal/channel`, `internal/bridge`). CI as in the row above |
| Plain HTTP connection reuse (one stream per destination, new stream on destination change, no sharing across user connections, destination reuse on `bridge`, `403` and `denied` event on later checks, `proxy_rules_update` closing waiting streams, `Connection: close`, next-request wait, resending bodyless request, `stream_reused` and inherited reason in `proxy_connect`) | Verified | Automated tests (`internal/clientproxy`). CI as in the row above |
| Relaying through an internet proxy (`HTTPS_PROXY` on `bridge`): `net_request_http` and `curl` fetching `api.github.com`, `403` for disallowed destinations | Verified | Podman container target with no external route, relayed through Squid 6.10 (Basic auth, URL-encoded credentials in URL) |
| Windows target HTTPS requests via `curl.exe` (`--ssl-revoke-best-effort`) and Windows PowerShell 5.1 (`-Proxy`, `-ProxyCredential`) to `api.github.com:443` and `403` for disallowed destinations | Verified | Windows 11 Enterprise (build 26300, amd64), curl 8.21.0 (Schannel), Windows PowerShell 5.1.26100 |
| HTTPS requests on Windows targets with `HTTPS_PROXY` alone via PowerShell 7 `Invoke-WebRequest`, git `ls-remote`, and Python `urllib.request` to `api.github.com:443` / `github.com:443` and `403` for disallowed destinations; PS 5.1 `PSModulePath` replacement, per-request `407` event for PS 7, and `winget` ignoring `HTTPS_PROXY` | Verified | Windows 11 Pro for Workstations (10.0.26300.10075, amd64). Target: `backscratcher.exe --mcp --permit-proxy` on the same machine. PowerShell 7.7.0, Windows PowerShell 5.1.26100.10068, git 2.56.0.windows.3, Python 3.14.3, winget v1.30.310 |
| Windows PowerShell 5.1 `Invoke-WebRequest` without `-Proxy` (no env vars) bypassing the proxy on a Windows target | Verified | Windows 11 Enterprise (10.0.26300, amd64), `--proxy --proxy-allow-host github.com:443`, `exec_run` fetching `https://github.com`. With outbound allowed, both `curl.exe` and `Invoke-WebRequest` returned 200 and `proxy_status` recorded only `curl.exe`. With all firewall profiles defaulting to Block outbound, `curl.exe` returned 200 and `Invoke-WebRequest` failed to connect. curl 8.23.0 (Schannel), Windows PowerShell 5.1.26100 |
| `winget --proxy` failure with relay proxy URL on Windows targets (`InternetOpen() failed.`, `0x80070057`), `winget search` in SSH session (including `Microsoft.Winget.Source` registration) | Verified | Windows 11 Enterprise (10.0.26300, 26H2, amd64), OpenSSH session, `bridge --proxy --proxy-allow-host cdn.winget.microsoft.com:443`, `exec_run` (Windows PowerShell 5.1). With `ProxyCommandLineOptions` enabled, ran `winget source reset --force` and `winget source update --proxy <URL>`, confirming no `proxy_status` events. winget v1.30.320 (`Microsoft.DesktopAppInstaller` 1.30.319.0) |
| `winget --proxy` with a proxy requiring no authentication | Unverified | None (the relay proxy always requires authentication) |
| SSH connections to arm64 Linux (CI `ubuntu-24.04-arm`; same steps on `ubuntu-latest`) | Verified | CI (`ssh-e2e.test.sh` in `skills` job). Runner OpenSSH 9.6p1 connects via `127.0.0.1` published port to sshd (OpenSSH 9.9p1) in an Oracle Linux 10.3 container on Docker Engine. Runs connect skill `detect.sh`, `deploy.sh`, `status.sh`, `probe.sh`, and via `session start`: `sys_get_info` (`arm64`), `exec_run`, `fs_write`, `fs_read`, `transfer_push` (1 MiB, matching SHA-256), `env_init` (seen by next `exec_run`), `forward_open` local forward, HTTP proxy (container `curl` to local listener, `proxy_status` event), and `--remote-dns` `getaddrinfo` (`getent ahosts`) with `dns_status` |
| macOS clients (beyond automated tests), SSH connections to Windows Server real machines and arm64 Windows real machines | Unverified | None |

## Limitations

- Supports standard HTTP proxy requests and `CONNECT` tunnels only. TLS is neither decrypted nor re-signed, and target OS DNS queries are not relayed (combine with [remote-dns](remote-dns.md) when target-side name resolution is needed).
- Does not isolate all OS-level networking; `CONNECT` can carry arbitrary TCP streams to allowed ports.
- Failed relay connections do not fall back to direct connections or retry automatically.
- Through an internet proxy, `bridge` cannot check the proxy's name resolution against CIDR rules. An address resolved locally is not guaranteed to match the address the upstream proxy connects to (resolvers differ by location or across lookups), and `--proxy-deny-unresolved` does not close that gap.
- `--tools` and the read-only mode (no `--allow-write`) on the target do not restrict proxy traffic, and `exec_sudo` does not necessarily inherit proxy environment variables.
- Byte counts in `connections` and `closed` events are the bytes `bridge` relayed and do not prove arrival at the destination.
- Non-DNS concurrent streams are capped at 56 per session (out of 64 total, with 8 reserved for remote-dns). Disconnecting the MCP session closes the loopback listener and all active relay connections.
- The proxy carries only traffic of programs that use the environment variables (`HTTP_PROXY`, `HTTPS_PROXY`) or are given the proxy as an argument. Traffic that does not use them (Windows PowerShell 5.1 `Invoke-WebRequest` and `Invoke-RestMethod` use the Windows system proxy setting unless `-Proxy` is given) bypasses the proxy: it goes out directly on a target with external access and fails on one without. Proxy allow rules do not apply to it.
- With the idle timeout disabled (`0`), an unresponsive `CONNECT` tunnel or plain HTTP body remains until either end closes or the session ends, continuing to occupy a non-DNS concurrent connection slot.
- `--proxy-idle-timeout` reaches only a target of the same version; an older target uses 5 minutes on its side.
- A request with a body sent right after `bridge` closed the held plain HTTP stream is not resent and gets `502`.
- The clients whose behavior was checked are listed in the Verified scope table. Other HTTP clients work as long as they follow proxy environment variables or settings, but have not been checked individually.
- Internet proxies requiring authentication other than Basic (such as NTLM) are not supported.
- `winget` cannot go through the relay proxy (it ignores `HTTPS_PROXY` and `--proxy` rejects URLs with credentials). The target must reach `winget` destinations directly.
- `winget` writes the URL given to `--proxy`, credentials included, in plain text to its diagnostic logs (`%LOCALAPPDATA%\Packages\Microsoft.DesktopAppInstaller_8wekyb3d8bbwe\LocalState\DiagOutputDir`). Do not pass the relay proxy URL to `--proxy` (the token stops working when the session ends, but the logs remain).
- In an SSH session, `winget` downloads and registers the source package (`Microsoft.Winget.Source`) on its first run if unregistered for the user, which can fail with `0x8a15000f`. The conditions determining success or failure have not been determined.
