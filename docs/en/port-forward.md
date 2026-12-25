# Port forwarding over SSH stdio

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/port-forward.md](../ja/port-forward.md)) is the single source of truth (SSOT) and takes precedence if they differ.

In environments where SSH port forwarding (`-L`, `-R`, `-D`) is unavailable, `backscratcher` can forward TCP ports using only the standard input and output of the existing SSH session. It shares the multiplexed channel with the [HTTP proxy through the client](client-proxy.md). This feature is disabled by default.

## Kinds of forwards

Table: Kinds of forwards

| Kind | Listens on | Connects from | `ssh` equivalent | Example use case |
| --- | --- | --- | --- | --- |
| Local forward | Client (`bridge`) | Target | `-L` | Open a development server running on the target in a local browser |
| Remote forward | Target | Client (`bridge`) | `-R` | Let target applications connect to a database or Git server reachable from the client |
| SOCKS5 | Client (`bridge`) | Target (destination per connection) | `-D` | Browse the target's internal network from a local browser |

For a practical example of local forwarding, see [Injecting code-server](code-server.md), which installs code-server on a closed-network target and opens it in a local browser.

```mermaid
flowchart LR
    subgraph client ["Client"]
        app1["Local application"]
        bridge["backscratcher bridge"]
        dst2["Destination reachable from client"]
    end
    subgraph target ["Target"]
        remote["backscratcher --mcp"]
        dst1["Destination reachable from target"]
        app2["Target application"]
    end
    app1 -->|"local forward, SOCKS5"| bridge
    bridge <-->|"SSH stdio"| remote
    remote --> dst1
    app2 -->|"remote forward"| remote
    bridge --> dst2
```

Figure: Paths of local forwarding, SOCKS5, and remote forwarding

Targets are supported on Linux and Windows; `bridge` is supported on Linux, Windows, and macOS.

## Startup

Forward options on `bridge` request forwarding features, and permission options on the target allow each direction:

```bash
backscratcher bridge \
    --forward-local 8080:localhost:3000 \
    --forward-remote 15432:db.client.example:5432 \
    --forward-socks 1080 --forward-local-allow-host '*.internal.example' \
    -- ssh -T target /path/to/backscratcher --mcp --permit-forward-local --permit-forward-remote
```

### Bridge options

For the full list of `bridge` options, see [Syntax in the Client Subcommand Reference](client.md#syntax). The options used for port forwarding are:

Table: Bridge forward options (repeatable, except `--forward-local-deny-private`)

| Option | Value | Description |
| --- | --- | --- |
| `--forward-local` | `[BIND:]PORT:HOST:HOSTPORT` | Persistent local forward: listens on local `PORT` and connects from the target to `HOST:HOSTPORT` |
| `--forward-remote` | `[BIND:]PORT:HOST:HOSTPORT` | Persistent remote forward: listens on target `PORT` and connects from the client to `HOST:HOSTPORT` |
| `--forward-socks` | `[BIND:]PORT` | Persistent SOCKS5 proxy listening on local `PORT` |
| `--forward-local-allow-host` | `HOST[:PORT]`, `CIDR[:PORT]` (comma-separated) | Destination allow rule for local forwards opened via `forward_open` and for SOCKS5 connections |
| `--forward-remote-allow-host` | `HOST[:PORT]`, `CIDR[:PORT]` (comma-separated) | Destination allow rule for remote forwards opened via `forward_open` |
| `--forward-local-deny-host` | `HOST[:PORT]`, `CIDR[:PORT]` (comma-separated) | Destination deny rule for local forwards opened via `forward_open` and for SOCKS5 connections. Takes precedence over the allow rules |
| `--forward-local-deny-private` | None | Refuse local-forward and SOCKS5 destinations that are loopback, link-local, private, or unspecified (`0.0.0.0/8`, `::/128`). Off by default. Enforced when the target connects |
| `--forward-remote-deny-host` | `HOST[:PORT]`, `CIDR[:PORT]` (comma-separated) | Destination deny rule for remote forwards opened via `forward_open`. Takes precedence over the allow rules |

#### Address and port rules

- `BIND` may only be `127.0.0.1` (default) or `[::1]`. Connections from external hosts are not accepted.
- Setting `PORT` to `0` selects an available port automatically; check `forward_status` for the assigned port.
- Enclose IPv6 `HOST` addresses in brackets, such as `[2001:db8::1]`.
- `--forward-socks` requires at least one `--forward-local-allow-host` rule (pass `--forward-local-allow-host '*'` explicitly to allow all destinations).
- If any persistent forward fails to bind (for example, when a port is already in use on either the client or the target), startup fails.

#### Allow/deny rules and persistent forwards

- **Allow rule syntax**: Uses the same syntax as `--proxy-allow-host`: a host name glob or CIDR range with an optional port, comma-separated (`unix:` rules are rejected). Ports also support globs; for example, `'127.0.0.1:80[0-7]?'` matches 8000–8079 (quote the rule so the shell does not expand it).
- **Allow CIDR rules**: A destination given as an IP address is allowed when the address lies in the range. A destination given as a host name is allowed when every address, resolved on the `bridge` machine, lies in the range.
- **Number of name resolutions**: The deny and allow checks for one connection resolve the destination name once and judge the same set of addresses. The result is not kept across connections.
- **Deny rule syntax and precedence**: Uses the same syntax and repetition as `--proxy-deny-host`. A destination matching both an allow rule (even `'*'`) and a deny rule is denied. Host name rules match the host name, and CIDR rules deny a destination when any address resolved on the `bridge` machine lies in the range. Deny rules without allow rules do not enable `forward_open` or SOCKS5 in that direction.
- **Rejection replies**: A denied `forward_open` returns the same error as a destination matching no allow rule. A denied SOCKS5 connection is recorded as `destination not allowed` (`side` `bridge`, `result` `denied`) and answered with reply code `0x02`.
- **`--forward-local-deny-private`**: Off by default, leaving loopback, link-local, private, unspecified (`0.0.0.0/8`, `::/128`), and closed-network static addresses reachable. When set, it adds those CIDRs to the deny rules for local forwards and SOCKS5 (not remote forwards).
- **Target `deny_cidrs` enforcement**: For local forwards and SOCKS5 (including persistent local forwards), only the CIDR deny rules are sent to the target as `deny_cidrs` on channel `open`; host name deny rules stay on `bridge`. The target checks `deny_cidrs` after its `--allow-host` check. It does not connect when the `deny_cidrs` values cannot be parsed, and it refuses the connection when an address of the destination or the address actually connected to lies in a `deny_cidrs` range. Both are recorded as `destination not allowed` (`side` `target`).
- **Persistent forwards**: Because `--forward-local` and `--forward-remote` are explicitly authorized by the startup command itself, `bridge` does not check them at startup against `--forward-local-allow-host`, `--forward-remote-allow-host`, or the deny rules. For persistent local forwards, the CIDR deny rules are the only rules of `bridge` that apply, and the target checks them on each connection. For persistent remote forwards, the CIDR deny rules do not apply either.

Which side checks the destination, and against what, depends on the kind of forward.

Table: Destination checks by kind of forward

| Forward | Check on `bridge` | Check on the target |
| --- | --- | --- |
| Local forward opened with `forward_open` | Allow and deny rules, when the forward is created | The target's `--allow-host` and `--deny-private`, and the `deny_cidrs` received from `bridge`, for every connection |
| SOCKS5 | Allow and deny rules, for every connection | Same as above |
| Persistent local forward | None | Same as above |
| Remote forward opened with `forward_open` | Allow and deny rules, when the forward is created. The IP address actually connected to against the CIDR rules, for every connection (the deny CIDR rules always; the allow CIDR rules only when the destination matches no host name allow rule) | None |
| Persistent remote forward | None | None |

### Target options

For the full list of target options, see [Options in the Reference](reference.md#options). The options used for port forwarding are:

Table: Target permission options

| Option | Description |
| --- | --- |
| `--permit-forward-local` | Permits local forwards and SOCKS5 (outbound connections from the target). Takes no value |
| `--permit-forward-remote` | Permits remote forwards (loopback listeners on the target). Takes no value |
| `--forward-remote-allow-port PORT[-PORT]` | Restricts target listening ports for remote forwards to the specified ranges (similar to `ssh` `PermitListen`). Repeatable and comma-separated; requires `--permit-forward-remote` |

- Outbound connections from the target for local forwards and SOCKS5 are also checked against `--allow-host` and `--deny-private` on the target (when both are omitted, the target's options do not restrict outbound destinations).
- Target listening ports for remote forwards are unrestricted unless `--forward-remote-allow-port` is set. When set, listening outside the allowed ranges is rejected (persistent remote forwards fail at startup; `forward_open` returns a tool error). Active ranges are reported under `restrictions` in `sys_get_info`.

  ```bash
  backscratcher --mcp --permit-forward-remote --forward-remote-allow-port 15432,20000-20099
  ```

- When port `0` (automatic assignment) is requested while `--forward-remote-allow-port` is set, the target searches the ranges in the order given, each from its lowest port, and assigns the first free port. It fails if none is free.
- The default read-only mode (no `--allow-write`) and `--tools` do not restrict port forwarding. Even on a read-only target, enabling `--permit-forward-local` allows a local forward to write to target services (such as a database). Do not enable forwarding permission options when read-only mode must act as a strict boundary.
- Forwarding permission options are independent of `--permit-proxy`.

### Matching requests and permissions

Table: Requests and permissions

| `bridge` option (request) | Required target option (permission) |
| --- | --- |
| `--forward-local`, `--forward-socks`, `--forward-local-allow-host` | `--permit-forward-local` |
| `--forward-remote`, `--forward-remote-allow-host` | `--permit-forward-remote` |

- Requesting a feature on `bridge` without the corresponding target permission fails startup and names the missing target flag in the error message.
- Enabling a permission flag on the target when `bridge` does not request that feature leaves the feature inactive and starts normally. Administrators can therefore include permission flags in `authorized_keys` `command=` entries ahead of time.
- When `bridge` requests no relay features, the session runs as standard MCP.
- Different versions of the channel protocol on the two ends also fail startup. When only the `backscratcher` versions differ, a warning is printed and the relay continues. Deploy the same version on both ends.

## Tools (bridge)

For the full list of tools, see [Tool list in the Tools Reference](tools.md#tool-list). The tools used for port forwarding are:

Table: Forward tools

| Tool | Published when | Description |
| --- | --- | --- |
| `forward_status` | Any persistent forward or allow rule is specified | Lists active forwards, allow rules, open connections, and recent connection events |
| `forward_open` | At least one allow rule (`--forward-local-allow-host` or `--forward-remote-allow-host`) is specified | Opens a new port forward |
| `forward_close` | At least one allow rule (`--forward-local-allow-host` or `--forward-remote-allow-host`) is specified | Closes a forward created by `forward_open` and terminates its active connections |

### forward_open and forward_close

`forward_open` accepts `direction` (`local`, `remote`, or `socks`), `listen_address` (`127.0.0.1` or `::1`, default `127.0.0.1`), `listen_port` (default `0`), and `host` and `port` (required for `local` and `remote`, disallowed for `socks`). It returns `forward_id` and the bound listen address and port:

```json
{"direction": "local", "host": "localhost", "port": 3000}
```

- Destinations must match `--forward-local-allow-host` for `local` and `socks`, or `--forward-remote-allow-host` for `remote`. A direction without allow rules cannot be opened dynamically.
- Persistent forwards configured at startup cannot be closed with `forward_close`.
- When a `remote` `forward_open` is cancelled before the target answers, `bridge` closes the listener on the target and discards the late answer. The MCP session stays open.

### forward_status

- **Inputs**: Like `proxy_status`, `after_seq` and `max_events` (1–100, default `20`; `0` is the same as omitting it).
- **Outputs**: `state`, `forwards` (`forward_id`, `direction`, `persistent`, `listen_address`, `listen_port`, `host`, `port`, `active_connections`), `local_allow_hosts`, `remote_allow_hosts`, `local_deny_hosts`, `remote_deny_hosts` (empty arrays when unset), `local_deny_private` (`true` when `--forward-local-deny-private` is set; omitted when off; pinned ranges are included in `local_deny_hosts`), `connections`, `active_connections`, `events`, `next_seq`, and `truncated`.

`connections` is the array of open established forwarded connections (including persistent forwards) in ascending `connection_id` order. It never exceeds the non-DNS concurrent connection limit (56), so it is never truncated.

Table: connections fields

| Field | Meaning |
| --- | --- |
| `connection_id` | Connection number (matching `connection_id` in events) |
| `forward_id`, `direction` | Forward number and direction (`local`, `remote`, `socks`) |
| `host`, `port` | Destination |
| `opened` | Establishment time (RFC 3339) |
| `age_ms` | Time since establishment (milliseconds) |
| `idle_ms` | Time since data last flowed in either direction (milliseconds) |
| `bytes_to_destination`, `bytes_from_destination` | Bytes sent toward and returned from the destination |

Each entry in `events` contains the fields shared with `proxy_status` (`seq`, `time`, `connection_id`, `side`, `host`, `port`, `result` (`allowed` / `denied` / `failed` / `closed`), and `reason`) plus `forward_id` and `direction`, retaining the latest 100 events.

- Each connection attempt produces one established (`allowed`) or failed (`denied` / `failed`) event.
- When an established connection ends, one `closed` event is recorded with the same `connection_id`, `forward_id`, `direction`, `host`, and `port`, plus `reason`, `duration_ms` (milliseconds), `bytes_to_destination`, and `bytes_from_destination`. Passing the established event's `seq` as `after_seq` reads only subsequent events (including `closed`). Failed and denied connections have no `closed` event.

`connection_id` is assigned at attempt start from a counter shared with the HTTP proxy, including for limit refusals. `side` identifies where a denial or failure was decided (`bridge` or `target`) and is omitted for `allowed` and `closed`. `reason` is one of the following fixed strings:

Table: forward_status reasons

| `reason` | Meaning |
| --- | --- |
| `connection established` | The connection was established (`allowed`) |
| `destination not allowed` | Blocked by an allow or deny rule on `bridge` (`side` `bridge`), or by the target's `--allow-host`, its `--deny-private`, or `deny_cidrs` enforced by the target (`side` `target`) |
| `connection limit reached` | The session concurrent connection limit was reached |
| `forward closed` | The forward closed before establishment (`denied`), or an established connection ended due to `forward_close` or the forward ending (`closed`) |
| `unsupported SOCKS request` | Received an unsupported SOCKS command or version |
| `connection refused`, `host unreachable`, `name not resolved`, `connection timeout`, `connection failed` | Outbound connection to the destination failed |
| `closed by peer` | Either end closed the established connection normally (`closed`) |
| `connection reset` | The established connection ended with a forced disconnect or a read/write error (`closed`) |
| `session ended` | The established connection ended because the MCP session ended (`closed`) |

The same events are written to `bridge` standard error. Forwarded payload data is never logged.

## SOCKS5

- Only the SOCKS5 `CONNECT` command is supported (`BIND`, `UDP ASSOCIATE`, and SOCKS4 / 4a receive error replies).
- Destinations may use IPv4 addresses, IPv6 addresses, or domain names. Because domain names are resolved on the target, use `socks5h://` with tools such as `curl`:

  ```bash
  curl --proxy socks5h://127.0.0.1:1080 http://intranet.internal.example/
  ```

- No authentication is required (authentication method `0x00` only).
- SOCKS5 reply codes are `0x02` when denied by allow rules, `0x04` when DNS resolution fails or the host is unreachable, `0x05` when the connection is refused, and `0x06` when the 30-second connection timeout expires.

## Security

- Listeners on both ends bind only to loopback (`127.0.0.1` or `::1`). Because loopback listeners do not authenticate callers, other OS users on the same host can connect to them, just as with `ssh` `-L`, `-R`, and `-D`.
- Because port forwarding does not use `sshd` forwarding, `sshd` settings such as `no-port-forwarding` and `AllowTcpForwarding no` do not block it. Target administrators permit forwarding with `--permit-forward-local` / `--permit-forward-remote` and prohibit it by omitting those flags from `command=` in `authorized_keys`.
- The target's audit log records remote forward listener startups, shutdowns, and refusals (`forward_listen`, `forward_unlisten`) as well as outbound connections for local forwards and SOCKS5 (`forward_connect`, including direction, destination, and result).
- `sys_get_info` reports the permitted forwarding directions (`permit_forward_local`, `permit_forward_remote`) and any active remote forward listeners (`remote_forwards`) on the target.

## Limits and shutdown

- **Concurrent connections**: A session supports up to 64 concurrent connections across port forwarding, the [HTTP proxy through the client](client-proxy.md), and [remote-dns](remote-dns.md) combined. Out of those 64 slots, 8 are reserved exclusively for `remote-dns`, so port forwarding, the HTTP proxy, and file transfers share up to 56 non-DNS connections. File transfers are further capped at 16.
- **Limit per listener**: Each local forward and SOCKS5 listener accepts up to 56 connections; extras are closed and recorded as `connection limit reached` (`side` `bridge`). A remote forward connection refused at the limit on the target has `side` `target`.
- **Forwards (listeners)**: A session supports at most 16 active forwards (persistent forwards and `forward_open` combined).
- **Timeouts**: Establishing a connection to a destination times out after 30 seconds. Established forwarded connections have no idle timeout and stay open until either peer closes the connection, `forward_close` is called, or the MCP session ends.
- **Half-close**: TCP half-closes are propagated to the peer socket on the other end.
- **Cut-off connections**: When the connection on one end is cut off (a TCP reset), the connection on the other end is also reset rather than closed normally (FIN), so an interrupted download never looks complete. With an older `backscratcher` on the other end that does not pass resets on, the cut arrives as a normal close.
- **Connections the other end closed**: Writing to a connection that the other end has closed fails at once, and the connection's slot is freed once previously received data has been read.
- **Session disconnection**: When the MCP session disconnects, all listeners and active connections on both ends close immediately. With `--reconnect` on `bridge`, the listeners on the client stay open, and the listeners on the target are opened again after the reconnection ([Reconnect](client.md#reconnect---reconnect)).
- **Sharing with MCP**: Forwarded connections keep moving during a large file transfer, and MCP responses keep moving under heavy forwarded traffic. Forwarded data and MCP messages (tool calls and results) share the SSH standard input and output fairly by bytes sent. File transfers such as `transfer_push` travel on streams like forwarded data, so they share the link stream by stream.
- **Limits on bytes sent**: Each stream has a limit on the bytes that can be sent without confirmation from the receiver (the flow-control window). The window is 512 KiB. Separately, when bytes written but not yet reported as read by the peer reach 1 MiB, the writer waits for the peer's report (preventing buffers in front of the link, such as the ssh pipe, from filling with a large file transfer and delaying window updates). MCP messages over 64 KiB are sent in parts of 32 KiB.
- **Slow links**: A write ends the session only when it makes no progress at all for 30 seconds, which means the peer has stopped reading. On a slow link, writing one message may take longer than 30 seconds; the session stays up while the write keeps moving.

## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Spec parsing, persistent local/remote forwards, SOCKS5 (IPv4/IPv6/domain names, reject replies, timeouts), `forward_open`/`forward_close`/`forward_status` (paging, `connections`, `closed` events and end reasons), IPv6 listeners, remote listen port ranges, CIDR refusal, deny rules (`--forward-local-deny-host`, `--forward-remote-deny-host`, `--forward-local-deny-private`: name/CIDR/port, precedence over allow, host names unchecked for persistent forwards at startup, target `deny_cidrs` enforcement, `local_deny_hosts`/`remote_deny_hosts`/`local_deny_private`), listener concurrency limit, reset propagation, audit log (`forward_unlisten`) | Verified | Automated tests (`internal/forward`). CI (GitHub Actions: `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) and Linux (WSL, including `-race`) |
| `session start` and `forward_open` local and remote forwards against a Podman container target | Verified | Client: WSL2 (Oracle Linux 8.10); target: Podman 4.9.4 `python:3-alpine` container (Alpine 3.24, `--network none`), `podman exec -i`. HTTP requests reach target `127.0.0.1:8080` (local forward) and client `127.0.0.1:18080` (remote forward); `forward_status` records `connection established` |
| `session start` and `forward_open` local and remote forwards against a Windows target | Verified | Windows 11 Pro for Workstations (10.0.26300, amd64); same-machine `backscratcher --mcp` started after `--` of `session start`. HTTP requests reach target `127.0.0.1:8080` (local forward) and client `127.0.0.1:18080` (remote forward via `exec_run` `curl.exe`); `forward_status` records `connection established` |
| `session start` and `forward_open` local and remote forwards to a Windows target on another machine over SSH | Verified | Client: WSL2; target: Hyper-V VM running Windows 11 Enterprise (10.0.26300, amd64), OpenSSH `sshd` (default shell cmd), `ssh -T`. HTTP requests reach target `127.0.0.1:8080` (PowerShell `TcpListener`, local forward) and client `127.0.0.1:18080` (remote forward via `exec_run` `Invoke-WebRequest`); `forward_status` records `connection established` |
| Fair sending of MCP and data, and watch on stalled writes | Verified | Automated tests (`internal/channel`: `TestMCPAndDataShareTheLink`, `TestWriteStallWatch`, `TestWriterWaitsForAcks`, `TestLargeMessageInParts`, `TestStallWatchWithoutAcks`). CI (GitHub Actions: `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) |
| Coexistence of MCP and data on a real slow SSH path | Verified | Client: WSL2 (Oracle Linux 8.10, OpenSSH 8.0p1); target: Oracle Linux 10.3 container on Podman 4.9.4 (OpenSSH 9.9p1). `session start` with a bidirectional rate-limiting relay in `ProxyCommand`. Measured 3 times each without compression (`--compress off`) by `scripts/measure-forward-share.sh`. On a 1 MiB/s link, a `transfer_push` of one 16 MiB file took 37.6 to 37.7 seconds, while a local forward in the same direction carried 57.7 to 58.5% of link bytes. On an unlimited link, a `transfer_push` of one 64 MiB file took 0.9 to 1.0 seconds (forward carried 87.3 to 90.6%) |
| MCP responses and large writes on a real slow SSH path | Verified | Same client and rate-limiting relay; the target container was Oracle Linux 10.2. On a 1 MiB/s link, during a 64 MiB `transfer_push` (`parallel` 4), 10 `backscratcher call fs_stat` calls took 1.3 seconds for the first and ~0.34 seconds for the other 9 (including process startup). On a 32 KiB/s link, a 1 MiB `fs_write` succeeded in 26 seconds with the session open |
| SSH connections to arm64 Linux (CI `ubuntu-24.04-arm`; same steps on `ubuntu-latest`) | Verified | CI (`ssh-e2e.test.sh` in `skills` job). Runner OpenSSH 9.6p1 connects via `127.0.0.1` published port to sshd (OpenSSH 9.9p1) in an Oracle Linux 10.3 container on Docker Engine. Runs connect skill `detect.sh`, `deploy.sh`, `status.sh`, `probe.sh`, and via `session start`: `sys_get_info` (`arm64`), `exec_run`, `fs_write`, `fs_read`, `transfer_push` (1 MiB, matching SHA-256), `env_init` (seen by next `exec_run`), `forward_open` local forward, HTTP proxy (container `curl` to local listener, `proxy_status` event), and `--remote-dns` `getaddrinfo` (`getent ahosts`) with `dns_status` |
| SSH connections to Windows Server 2025 (CI `windows-latest`) | Verified | CI (`ssh-windows.test.sh` in `ssh-windows` job). On `windows-latest` (Windows Server 2025 Datacenter, 10.0.26100.33828), starts OpenSSH server (OpenSSH_for_Windows 9.5p2) and registers the runner administrator's test key in `administrators_authorized_keys`; Git for Windows bash connects to `127.0.0.1` via OpenSSH client (OpenSSH 10.6p1). With sshd `DefaultShell` set in turn to unset (cmd), Windows PowerShell 5.1, PowerShell 7, and Git for Windows bash, each run executes connect skill `detect.sh`, `deploy.sh`, `status.sh`, `probe.sh`, `uninstall.sh`, and via `session start`: `sys_get_info`, `exec_run`, `fs_write`, `fs_read`, `env_init` (applied to next `exec_run`), and `forward_open` local forward (one request to a local listener) |
| Real-machine connections from a macOS client (beyond automated tests), SSH connections to arm64 Windows real machines | Unverified | None |

## Limitations

- Only TCP is supported (Unix domain sockets and UDP are not supported).
- Connections to the listening ports are not authenticated ([Security](#security)).
- For remote forwards, `bridge` connects directly over TCP and does not use `HTTP_PROXY` or `HTTPS_PROXY`.
- The read-only mode (no `--allow-write`) and `--tools` on the target do not restrict port forwarding ([Target options](#target-options)).
- SOCKS5 supports only the `CONNECT` command without authentication ([SOCKS5](#socks5)).
- For local forwards and SOCKS5, only the CIDR deny rules are also checked on the target ([Allow/deny rules and persistent forwards](#allowdeny-rules-and-persistent-forwards)). Host name deny rules apply to the name `bridge` resolved and not to a name the target resolves to a different address. To restrict by address, use a CIDR deny rule or `--allow-host` on the target. By default, private addresses and loopback are not refused.
- Byte counts in `connections` and `closed` events are the bytes `bridge` relayed. For local forwards and SOCKS5, they include bytes sent by `bridge` that were lost on the target side before reaching the destination.
- On a real slow SSH path, forwarded data and file transfers share the link stream by stream. While the forward carries heavy traffic, `transfer_push` slows accordingly (37.7 seconds for one 16 MiB file on a 1 MiB/s link without compression in the Verified scope environment, while the local forward carries about 60% of the link bytes). The limit on bytes in front of the link (1 MiB) and the window size cap what one round trip can carry, more so the longer the round trip of a fast link.
- The receiving side keeps a buffer of the window size (512 KiB) for each stream (32 MiB for 64 connections). A `backscratcher` with a different protocol version (such as mixing v2 or earlier with v3) cannot connect and fails during negotiation with an update prompt.
- The number of forwards (listeners) and concurrent connections per session is limited. Without `--reconnect`, disconnecting the MCP session closes all listeners and connections ([Limits and shutdown](#limits-and-shutdown)).
