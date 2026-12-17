# HTTP proxy through the client

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/client-proxy.md](../ja/client-proxy.md)) is the single source of truth (SSOT) and takes precedence if they differ.

When a target machine cannot reach external networks directly, HTTP proxy-aware applications on the target can route HTTP and HTTPS traffic through the client-side `bridge` network. Traffic shares the existing SSH standard input/output session without requiring SSH port forwarding. This feature is disabled by default. For non-HTTP TCP traffic or connections in the opposite direction, use [port forwarding](port-forward.md).

Because this feature does not use `sshd` forwarding, `sshd` settings such as `no-port-forwarding` and `AllowTcpForwarding no` do not block it. It is available only when the target is started with `--permit-proxy`.

## Startup

Enable the feature explicitly on both ends and specify destination allow rules on `bridge`:

```bash
backscratcher bridge --proxy --proxy-allow-host 'packages.example.com:443' -- \
    ssh -T target /path/to/backscratcher --mcp --permit-proxy
```

- Pass `--proxy` and one or more `--proxy-allow-host` flags on `bridge`, and `--permit-proxy` on the target.
- `--proxy` requires at least one `--proxy-allow-host` rule.
- Enabling only one side, running mismatched versions on the two ends, or passing an invalid allow rule causes startup to fail.
- `--no-transfer` can be used alongside `--proxy`.
- Repeatable `--proxy-deny-host HOST[:PORT]` supplies explicit deny rules. Deny takes precedence when both lists match. Rules and hosts are compared regardless of letter case, a trailing dot (`example.com.`), and the spelling of an IP address (IPv6 shorthand, the IPv4-mapped form `::ffff:127.0.0.1`, and so on).
- `--proxy-deny-private` (no value) requires `--proxy` and is off by default. When set, it pins loopback, link-local, private, and unspecified addresses into the deny rules. A permitted host name is still refused when any address it resolves to, or the address actually connected to, lies in those ranges. `proxy_rules_update` cannot remove the pin. Left unset, those addresses and static addresses on a closed network stay reachable.
- `--proxy-deny-unresolved` (no value) requires `--proxy` and is off by default. When a deny range is set (a CIDR deny rule, or `--proxy-deny-private`), it refuses an upstream-proxied destination whose name cannot be resolved locally. When omitted, the request is sent and the target `proxy_connect` `reason` is `unresolved: denied ranges not checked`. With no deny range it does nothing. `proxy_rules_update` cannot remove it. See [Routing and restrictions](#routing-and-restrictions).
- `--proxy-idle-timeout DURATION` (for example `30m`) requires `--proxy`. A `CONNECT` tunnel or a plain HTTP body with no traffic in either direction for this long is closed. The default is `5m`; `0` disables it. A positive value below 1 second and a negative value are startup errors. The value is sent to the target when the channel starts, and both ends use it. Raise it for responses that stay silent for a long time, such as LLM streaming responses and SSE. See [Limits and shutdown](#limits-and-shutdown).
- Add `--proxy-allow-rule-updates` to permit session-local changes over MCP. Without it, the update tool is not exposed.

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

- **Destination allow rules**: Like `--allow-host` on the target, `--proxy-allow-host` and `--proxy-deny-host` accept a host name glob or a CIDR range with an optional port (for example, `packages.example.com:443`, `*.example.com:443` or `10.0.0.0/8:443`), several rules separated by commas. The destinations are TCP, so `unix:` rules are refused with the reason. A host name rule checks the requested host name. A CIDR rule allows a destination given as an IP address and a host name whose every address, resolved on the `bridge` machine, lies in the range. The address actually connected to is checked only when `bridge` connects directly. Through an upstream proxy (`HTTP_PROXY`, `HTTPS_PROXY`; a destination that matches `NO_PROXY` is connected to directly), the destination name is checked against local resolution, and the address the proxy resolves and connects to is not checked. A CIDR deny rule denies a name when any resolved address lies in the range. When a deny range is set (a CIDR deny rule, or `--proxy-deny-private`) and an upstream-proxied name cannot be resolved locally (the lookup fails, or it returns no addresses), `--proxy-deny-unresolved` refuses the request. The error is `cannot resolve <host> locally to check it against the denied ranges (--proxy-deny-unresolved); the upstream proxy would resolve it`. The client receives the same HTTP 403 as any other denied destination, with the body `Forbidden` (`CONNECT` is refused too). When the flag is omitted, the request is sent on and the target audit log records `proxy_connect` with `reason` `unresolved: denied ranges not checked` (`result` is `allowed`). A literal IP address is not treated this way. A name-only deny rule with no CIDR is not treated this way either. With no deny range, `--proxy-deny-unresolved` does nothing. Private IP addresses are not blocked unless `--proxy-deny-private` is set. When it is set, the ten CIDRs in [Network destinations](reference.md#network-destinations---allow-host) are pinned into the deny rules and listed in `deny_hosts`. `proxy_status` includes `deny_private` as true, and omits the field when the option is off.
- **Client environment variables**: `bridge` honors the client's `HTTP_PROXY`, `HTTPS_PROXY`, and `NO_PROXY` environment variables (and their lowercase variants) at startup, so internet proxies are supported. Target environment variables are never copied to the client. Failed relay connections do not fall back to direct connections or retry automatically.
- **Target child process environment**: Processes started on the target via `exec_run` and `job_start` first receive the session environment, then have `HTTP_PROXY` and `HTTPS_PROXY` (and their lowercase variants) set to the target relay proxy URL while keeping `NO_PROXY`. Automatic DNS settings, `--unset-env`, and per-call `env` arguments are applied afterward in that order (environment variable names on Windows are case-insensitive).
- **Precedence in tools**: An explicit `proxy` argument (a proxy URL or `none`) in `net_request_http` takes precedence; when omitted, the target relay proxy and `NO_PROXY` apply (`unix_socket` requests always connect directly). `exec_sudo` follows `sudo`'s own environment preservation rules, so proxy variables are not guaranteed to propagate automatically.
- **Scope of restrictions**: This feature does not isolate all OS-level networking. Because `CONNECT` can carry arbitrary TCP streams to allowed ports, permit only the specific hosts and ports required. Any `--allow-host` rules on the target continue to apply to the `net_*` tools.

### Distinguishing DNS failures from denied destinations

This is an HTTP proxy, not a relay for the target OS's DNS queries. When an application sends a hostname to the proxy, resolution happens on the client side (or through the configured internet proxy route). Thus HTTP/HTTPS can work through the proxy even when `getaddrinfo` or `nslookup` fails in a container without networking. For Linux/glibc programs that call `getaddrinfo` before connecting to the proxy, combine this feature with [client-side name resolution (remote-dns)](remote-dns.md) (`--remote-dns`).

`destination not allowed` in `proxy_status` means the destination allowlist rejected the request; it is not a DNS error (HTTP returns 403, and HTTPS receives 403 for `CONNECT`). A refusal by `--proxy-deny-unresolved` is also HTTP 403, but the `proxy_status` `reason` is that error text. Compare requests to allowed hosts, denied hosts and ports, and application errors.

### Windows targets

On Windows targets, PowerShell 7 `Invoke-WebRequest`, git and Python `urllib.request` use the relay proxy with `HTTPS_PROXY` alone. The following two clients need extra options.

| Client | Symptom | Remedy |
|---|---|---|
| `curl.exe` (bundled with Windows, Schannel TLS) | `CONNECT` succeeds, but certificate revocation endpoints (CRL, OCSP) are unreachable and the request fails with `CRYPT_E_REVOCATION_OFFLINE` (exit code 35) | Pass `--ssl-revoke-best-effort` (skips the check when it cannot complete). To keep revocation checks, allow the certificate authority's CRL and OCSP destinations with `--proxy-allow-host` |
| Windows PowerShell 5.1 `Invoke-WebRequest` and `Invoke-RestMethod` | They ignore `HTTPS_PROXY`, resolve the name on the target, and fail | Pass `-Proxy` and `-ProxyCredential` (below) |

Table: Clients that need extra options on Windows targets

```powershell
$u = [Uri]$env:HTTPS_PROXY
$user, $pass = $u.UserInfo.Split(':', 2)
$cred = New-Object PSCredential($user, (ConvertTo-SecureString ([Uri]::UnescapeDataString($pass)) -AsPlainText -Force))
Invoke-WebRequest -UseBasicParsing -Proxy "http://$($u.Authority)" -ProxyCredential $cred https://api.github.com/zen
```

The proxy URL contains credentials; do not print the variable's value.

- When the target `backscratcher.exe` was started from PowerShell 7, Windows PowerShell 5.1 started from it inherits the PowerShell 7 `PSModulePath`, and `ConvertTo-SecureString` above fails with "module could not be loaded". Set `PSModulePath` to the machine value (the result of `[Environment]::GetEnvironmentVariable('PSModulePath','Machine')`) in the `env` of `exec_run`.
- PowerShell 7 sends the first request without credentials and resends it with credentials after a 407. Each request therefore records one `proxy_status` event with `reason` `authentication` and `result` `failed`. The request itself succeeds.
- `winget` does not use `HTTPS_PROXY` and does not go through the relay proxy. The `--proxy` option of `winget` (available when the admin setting `ProxyCommandLineOptions` is enabled) cannot use the relay proxy either: the downloader of `winget` (WinINet) does not accept a proxy URL with credentials and fails with `InternetOpen() failed.` (`0x80070057`).

## Authentication and diagnostics

The target relay proxy binds only to an ephemeral port on IPv4 loopback (`127.0.0.1`) and requires a session-specific proxy authentication token.

- Other processes running under the same OS user can read the authenticated proxy URL from the file path reported in `proxy_url_file` of `sys_get_info`. Do not paste the contents of that file into conversations or general logs.
- The URL file is created with user-only permissions and removed on normal exit or disconnection (startup fails if user-only permissions cannot be set). Even if a file remains after a forced termination, its token is invalid in subsequent sessions.
- Session tokens are masked automatically in tool results, audit logs, and progress notifications.

### proxy_status (bridge)

Use the read-only `proxy_status` tool on `bridge` to inspect the proxy state and any denied destinations or failure reasons:

```json
{"after_seq": 0, "max_events": 20}
```

- **Inputs**: `after_seq` (non-negative integer, default `0`) and `max_events` (1–100, default `20`).
- **Outputs**: `enabled`, `state`, `idle_timeout_ms` (the idle timeout in milliseconds; `0` when disabled), `allow_hosts`, `deny_hosts`, `deny_private` (`true` when `--proxy-deny-private` is set, omitted when it is off), `deny_unresolved` (`true` when `--proxy-deny-unresolved` is set, omitted when it is off), `rules_revision`, `connections`, `active_connections`, `events`, `next_seq`, and `truncated`.
- `connections` is the array of established connections that are open (HTTP request streams and `CONNECT`), in ascending `connection_id` order. It cannot exceed the non-DNS concurrent connection limit (56), so it is never truncated. Each entry has `connection_id` (the same as `connection_id` in the events), the destination `host` and `port`, the establishment time `opened` (RFC 3339), the time since establishment `age_ms`, the time since data last went through in either direction `idle_ms` (both in milliseconds), the bytes sent toward the destination `bytes_to_destination`, and the bytes returned from it `bytes_from_destination`. For an HTTP request stream, the byte counts are the request bytes that `bridge` read from the stream and the response bytes it wrote to the stream (headers included), totaled over every request sent on the stream.
- Each entry in `events` contains `seq`, `time`, `connection_id`, `side`, `host`, `port`, `result` (`allowed` / `denied` / `failed` / `closed`), `reason`, and `count` (when consecutive authentication failures are aggregated). The event rule is: an attempt of one connection (an HTTP request stream or a `CONNECT`) has one event, established (`allowed`) or failed (`denied`, `failed`), and an established connection has one more event, `closed`, when it ends. Failed and denied connections have no `closed` event. `allowed` means the connection was established; for an HTTP request stream it is decided when the response to the first request arrives. An HTTP request stream also carries later requests to the same destination ([Plain HTTP connection reuse](#plain-http-connection-reuse)). When a later request on a stream is refused by the destination rules, one `denied` event is recorded with a new `connection_id`, and the stream is closed.
- A `closed` event has the same `connection_id`, `host`, and `port` as the established event, plus the end reason (`reason`), the time from establishment to the end `duration_ms` (milliseconds), `bytes_to_destination`, and `bytes_from_destination`. Passing the `seq` of the established event as `after_seq` reads only the events after it (including `closed`).
- `connection_id` is numbered when the attempt starts, from one counter shared with port forwarding, and is set for refusals at the limit and authentication failures too. `side` is where a denial or failure was decided (`bridge` or `target`) and is omitted for `allowed` and `closed`.
- `reason` is a fixed string, except that an attempt refused by `--proxy-deny-unresolved` because the name could not be resolved records `cannot resolve <host> locally to check it against the denied ranges (--proxy-deny-unresolved); the upstream proxy would resolve it`. When the request is sent on, the established `reason` on `bridge` stays `connection established`. Other attempt events use `connection established`, `destination not allowed`, `connection limit reached`, `authentication` (`count` holds the number of consecutive failures), `connection refused`, `host unreachable`, `name not resolved`, `connection timeout`, or `connection failed`. `closed` events use one of the following:

| `reason` | Meaning |
| --- | --- |
| `closed by peer` | Either end closed normally. For an HTTP request stream this includes the end after a `Connection: close` response has been sent |
| `connection reset` | The connection ended with a forced disconnect or a read or write error |
| `idle timeout` | The idle limit (`--proxy-idle-timeout`, 5 minutes by default) closed it. For an HTTP request stream, reading the request body or writing the response made no progress for that long, or the wait for the next request exceeded 90 seconds (or the idle timeout when it is shorter) |
| `session ended` | The end of the MCP session closed it |

Table: closed event reasons

- Up to the latest 100 events are kept and returned in ascending `seq` order. Pass `next_seq` as `after_seq` on subsequent calls to read new events. `truncated` indicates that older events were dropped or more events remain after the returned page.
- The same metadata is written to `bridge` standard error. Request bodies, URL paths and query strings, and credentials are never included in diagnostics.
- When a destination is denied, inspect `host`, `port`, and `reason` and allow only destinations authorized by the user. With the update tool enabled, use the procedure below without reconnecting. Otherwise change startup options and reconnect. The agent must not widen access on its own.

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

- Returns the updated `allow_hosts`, `deny_hosts`, and `rules_revision` (build the full replacement lists from the current rules returned by `proxy_status`).
- Validates all input rules before atomically replacing them. Invalid rules or a stale revision leave the state unchanged (re-read `proxy_status` on conflict).
- Deny (`deny_hosts`) takes precedence over allow (`allow_hosts`). An empty `allow_hosts` rejects all new connections.
- Ranges pinned by `--proxy-deny-private` are not duplicated when `deny_hosts` repeats them, and they are not removed when `deny_hosts` omits them. The update replaces only the deny rules other than the pin. `--proxy-deny-unresolved` stays in force across the update.
- Updated rules apply to new relay connections and to every later request on a plain HTTP stream. In-flight requests and established `CONNECT` tunnels are not disconnected. Plain HTTP streams waiting between requests are closed.
- Changes apply only in memory for the current session (`bridge` logs the revision and both lists to standard error). Configuration files are not modified; subsequent sessions revert to the startup options.
- Applies only to the client HTTP/HTTPS proxy; target `--allow-host`, port forwarding rules, and `remote-dns` settings are unchanged.

### Target audit log

The target's audit log records the following entries:

- `proxy_connect`: Recorded for each HTTP request or `CONNECT` tunnel with the request kind (`http` / `connect`), destination host and port, result (`allowed` / `denied` / `failed`), and reason. HTTP requests also carry `stream_reused` (`true` for a request sent on a held stream); such a request records the same reason as the request that opened the stream. URL paths and queries, headers, bodies, and credentials are omitted. Because the result reflects opening the relay stream to `bridge`, an HTTP request whose connection from `bridge` later fails (returning HTTP 502) is still logged as `allowed`. When an upstream-proxied name could not be resolved locally and the request was sent on without checking the deny ranges, `reason` is `unresolved: denied ranges not checked` (`result` is `allowed`). When `--proxy-deny-unresolved` refuses it, `reason` is `destination not allowed`.
- `proxy_auth_failed`: Counts proxy authentication failures (HTTP 407). The first failure is logged immediately with count 1; subsequent failures are aggregated and logged once per minute, with any remaining count flushed when the session ends. Destination hosts of unauthenticated requests are not logged.

## Plain HTTP connection reuse

Plain HTTP (`http://`) requests are sent over reused connections.

```text
User's app ──(1 connection)── target proxy ──(stream)── bridge ──(destination connection)── destination
```

- **Target**: For each connection from a user's app, the target holds at most one stream, to the destination (host and port) of the last request. A next request to the same destination goes on that stream; a different destination closes the held stream and opens a new one. There is at most one plain HTTP stream per user connection, and different connections never share streams.
- **`bridge`**: Within one stream, the connection to the destination (or upstream proxy) is kept alive and reused. It closes when the stream closes. The address is checked on every new connection.
- **Destination check**: `bridge` checks the destination allow and deny rules and `--proxy-deny-unresolved` again before sending every later request on a stream. A refused request gets 403 with `Connection: close`, and the stream is closed.
- **End of the hold**: The held stream closes when the user's connection closes, when the request or response has `Connection: close`, when no next request arrives within 90 seconds (or `--proxy-idle-timeout` when it is shorter), when `proxy_rules_update` changes the rules (only streams waiting between requests), on a communication error, and when the session ends.
- **Request right after a close**: When `bridge` has just closed the held stream, a request without a body is sent once more on a new stream. A request with a body is not sent again and gets 502.
- `CONNECT` (HTTPS) uses one tunnel and is not part of this reuse.

## Limits and shutdown

- **Concurrency**: A session supports up to 64 concurrent streams in total, with 8 slots reserved exclusively for [remote-dns](remote-dns.md); the HTTP proxy, [port forwarding](port-forward.md), and file transfers share up to 56 non-DNS streams. The proxy listener on the target also accepts up to 56 connections, unauthenticated and idle ones included, and answers more with `503`. Refusals at the limit are recorded as `proxy_status` events (`connection limit reached`) and on the standard error of `bridge`.
- **Flow control**: A data frame carries up to 32 KiB of raw binary payload (no Base64), and each stream direction has a 512 KiB flow-control window. Control frames and keepalive take priority, and MCP messages share the link fairly by bytes with stream data.
- **Timeouts**: Connections from `bridge`, and the headers of the first HTTP request and of responses, time out after 30 seconds, and graceful shutdown waits up to 5 seconds. The idle timeout is `bridge`'s `--proxy-idle-timeout` (5 minutes by default, `0` disables it) and applies to `CONNECT` tunnels and plain HTTP bodies on both ends. With an older `bridge` that does not send the value, the target uses 5 minutes. Between plain HTTP requests, a stream waits 90 seconds (or the idle timeout when it is shorter).
- **HTTP error status codes**: Denied destinations return `403`, authentication failures return `407`, reaching the stream limit returns `503`, failed connections from `bridge` return `502`, and connection timeouts return `504`. Errors after a `CONNECT` tunnel is established close the stream. Disconnecting the MCP session closes the loopback listener and all active relay connections.
- **Truncated responses**: When the body of a plain HTTP (`http://`) response is cut off during the relay (SSH disconnection, the destination server closing the connection, or a timeout), the proxy closes the client connection without marking the end of the response. The client command receives an error saying that the response ended early, and never takes a short body for a complete response. A response whose destination server gives neither a length nor a chunked end, and marks the end of the body by closing the connection, cannot be told apart when it is cut off. The proxy keeps sending the request body to the destination after it starts writing the response, so destinations that answer before receiving the whole request body also work.
- **Relationship to MCP restriction flags**: `--tools` and the read-only mode (no `--allow-write`) on the target govern which MCP tools are published; they do not restrict traffic passing through the HTTP proxy. Control proxy access via explicit enablement on both ends and `--proxy-allow-host` rules on `bridge`.

## Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Target relay proxy, allow/deny rules (including CIDR), `--proxy-deny-private` (unrestricted by default; the pin cannot be removed by `proxy_rules_update`), authentication, concurrency limit, `proxy_status` (including `connections`, `closed` events with their end reasons, and `deny_private`), `proxy_rules_update`, audit log, closing the client connection when a plain HTTP response is cut off (chunked, with `Content-Length`, and when the channel to `bridge` closes), relaying a response that arrives before the request body is fully sent | Verified | Automated tests (`internal/clientproxy`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) |
| `--proxy-deny-unresolved` (by default the request is sent and the target `proxy_connect` `reason` is `unresolved: denied ranges not checked`; with the flag it is refused; with no deny range it does nothing; `proxy_rules_update` cannot remove it; `deny_unresolved` in `proxy_status`). A direct connection checks the address connected to; an upstream proxy checks only local resolution. A lookup failure and an empty address list are both unresolved | Verified | Automated tests (`internal/clientproxy`). The CI matrix is the row above |
| `--proxy-idle-timeout` (default, `0` disables, startup errors for out-of-range values and without `--proxy`), sending it to the target in `hello` (5 minutes with an older `bridge` that sends no value), closing an idle `CONNECT` and plain HTTP body with a short value, no close with `0`, `idle_timeout_ms` in `proxy_status` | Verified | Automated tests (`internal/clientproxy`, `internal/channel`, `internal/bridge`). CI as in the row above |
| Plain HTTP connection reuse (requests from one user connection to the same destination use one stream, a different destination uses another stream, separate user connections do not share, destination connection reuse on `bridge`, 403 and a `denied` event from the check of later requests, `proxy_rules_update` closing waiting streams, `Connection: close`, the wait for the next request, resending a bodyless request, `stream_reused` and the inherited reason in `proxy_connect`) | Verified | Automated tests (`internal/clientproxy`). CI as in the row above |
| Relaying through an internet proxy (`HTTPS_PROXY` on `bridge`): `net_request_http` and `curl` fetching `api.github.com`, 403 for disallowed destinations | Verified | Podman container target with no external route, relayed through Squid 6.10 (Basic authentication with URL-encoded credentials in the URL) |
| Windows target HTTPS requests via `curl.exe` (`--ssl-revoke-best-effort`) and Windows PowerShell 5.1 (`-Proxy`, `-ProxyCredential`) to allowed `api.github.com:443` and 403 for disallowed destinations | Verified | Windows 11 Enterprise (build 26300, amd64), curl 8.21.0 (Schannel), Windows PowerShell 5.1.26100 |
| HTTPS requests on Windows targets with `HTTPS_PROXY` alone via PowerShell 7 `Invoke-WebRequest`, git `ls-remote` and Python `urllib.request` to allowed destinations (`api.github.com:443`, `github.com:443`) and 403 for disallowed destinations. Replacing `PSModulePath` for PowerShell 5.1, the 407 event per PowerShell 7 request, and `winget` not using `HTTPS_PROXY` | Verified | Windows 11 Pro for Workstations (10.0.26300.10075, amd64). Target: `backscratcher.exe --mcp --permit-proxy` on the same machine. PowerShell 7.7.0, Windows PowerShell 5.1.26100.10068, git 2.56.0.windows.3, Python 3.14.3, winget v1.30.310 |
| On a Windows target, Windows PowerShell 5.1 `Invoke-WebRequest` without `-Proxy`, which does not use the environment variables, does not go through the proxy | Verified | A Windows 11 Enterprise (10.0.26300, amd64) target connected with `--proxy --proxy-allow-host github.com:443`; `exec_run` fetched `https://github.com`. With outbound traffic allowed, `curl.exe` and `Invoke-WebRequest` both returned 200, and `proxy_status` recorded only the `curl.exe` connection. With the default outbound action of every Windows Firewall profile set to Block, `curl.exe` returned 200 and `Invoke-WebRequest` failed to connect. curl 8.23.0 (Schannel), Windows PowerShell 5.1.26100 |
| Failure of `winget --proxy` with the relay proxy URL on Windows targets (`InternetOpen() failed.`, `0x80070057`). `winget search` in an SSH session, including the registration of the source package `Microsoft.Winget.Source` | Verified | Windows 11 Enterprise (10.0.26300, 26H2, amd64) reached through an OpenSSH SSH session, run with `exec_run` (Windows PowerShell 5.1) of `bridge --proxy --proxy-allow-host cdn.winget.microsoft.com:443`. With `ProxyCommandLineOptions` enabled, a source download was triggered by `winget source update --proxy <URL>` after `winget source reset --force`. No `proxy_status` events. winget v1.30.320 (`Microsoft.DesktopAppInstaller` 1.30.319.0) |
| `winget --proxy` with a proxy that requires no authentication | Unverified | None (the relay proxy always requires authentication) |
| SSH connections to arm64 Linux (CI `ubuntu-24.04-arm`, sshd in an Oracle Linux 10 container, OpenSSH 9.9p1) | Verified | CI (`ssh-e2e.test.sh` in the `skills` job). The runner's OpenSSH 9.6p1 client connects through a port published on `127.0.0.1` to sshd (OpenSSH 9.9p1) in an Oracle Linux 10.3 container on Docker Engine on `ubuntu-24.04-arm`. Runs `detect.sh`, `deploy.sh`, `status.sh`, and `probe.sh` of the connect skill, and through `session start` calls `sys_get_info` (architecture `arm64`), `exec_run`, `fs_write` and `fs_read`, `transfer_push` (1 MiB, matching SHA-256), `env_init` (seen by the next `exec_run`), a local forward with `forward_open`, the HTTP proxy through the client (one request from `curl` in the container to a local listener, and its `proxy_status` event), and `getaddrinfo` with `--remote-dns` (`getent ahosts`) with `dns_status`. The same steps also run on `ubuntu-latest` (amd64) |
| macOS clients (beyond automated tests), SSH connections to Windows Server real machines, SSH connections to arm64 Windows real machines | Unverified | None |

Table: Verified scope

## Limitations

- Supports standard HTTP proxy requests and `CONNECT` tunnels only. TLS is neither decrypted nor re-signed, and target OS DNS queries are not relayed (combine with [remote-dns](remote-dns.md) when target-side name resolution is needed).
- Does not isolate all OS-level networking; `CONNECT` can carry arbitrary TCP streams to allowed ports.
- Failed relay connections do not fall back to direct connections or retry automatically.
- Through an internet proxy, `bridge` cannot check the name resolution performed by the internet proxy against CIDR rules.
- An address resolved locally is not guaranteed to be the address the upstream proxy connects to. Resolvers can answer differently by location, or change the answer between lookups. Resolving outside the deny range does not stop the proxy from connecting to a different address. `--proxy-deny-unresolved` does not close that gap.
- `--tools` and the read-only mode (no `--allow-write`) on the target do not restrict proxy traffic, and `exec_sudo` does not necessarily inherit proxy environment variables.
- The byte counts in `connections` and `closed` events are the bytes that `bridge` relayed. They do not show that the bytes reached the destination.
- Non-DNS concurrent streams are capped at 56 per session (out of 64 total, with 8 reserved for remote-dns). Disconnecting the MCP session closes the loopback listener and all active relay connections.
- The proxy carries only the traffic of programs that use the environment variables (`HTTP_PROXY`, `HTTPS_PROXY`) or are given the proxy as an argument. Traffic that does not use them (Windows PowerShell 5.1 `Invoke-WebRequest` and `Invoke-RestMethod` use the Windows system proxy setting unless `-Proxy` is given) bypasses the proxy: it goes out directly on a target that can reach the outside, and fails on a target that cannot. The proxy allow rules do not apply to it.
- With the idle timeout disabled (`0`), a `CONNECT` tunnel or plain HTTP body whose peer stopped responding stays until either end closes or the session ends, and keeps using a slot of the non-DNS concurrent connection limit.
- `--proxy-idle-timeout` reaches only a target of the same version. An older target uses 5 minutes on its side.
- A request with a body sent right after `bridge` closed the held plain HTTP stream is not sent again and gets 502.
- The clients whose behavior was checked are those in the verified scope table. Other HTTP clients work as long as they follow the proxy environment variables or settings, but they have not been checked individually.
- Internet proxies that require authentication other than Basic (such as NTLM) are not supported.
- `winget` cannot go through the relay proxy (it does not use `HTTPS_PROXY`, and `--proxy` does not accept a URL with credentials). The target must reach the destinations of `winget` directly.
- `winget` writes the URL given to `--proxy`, credentials included, in plain text to its diagnostic logs (`%LOCALAPPDATA%\Packages\Microsoft.DesktopAppInstaller_8wekyb3d8bbwe\LocalState\DiagOutputDir`). Do not pass the relay proxy URL to `--proxy`. The token stops working when the session ends, but the logs remain.
- In an SSH session, `winget` downloads and registers the source package (`Microsoft.Winget.Source`) on its first run when the package is not registered for the user. This registration can fail in an SSH session and end with `0x8a15000f`. The conditions that decide success or failure have not been determined.
