# Port forwarding over SSH stdio

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/port-forward.md](../ja/port-forward.md)) is the single source of truth (SSOT) and takes precedence if they differ.

In environments where SSH port forwarding (`-L`, `-R`, `-D`) is unavailable, `backscratcher` can forward TCP ports using only the standard input and output of the existing SSH session. It shares the multiplexed channel with the [HTTP proxy through the client](client-proxy.md). This feature is disabled by default.

## Kinds of forwards

| Kind | Listens on | Connects from | `ssh` equivalent | Example use case |
| --- | --- | --- | --- | --- |
| Local forward | Client (`bridge`) | Target | `-L` | Open a development server running on the target in a local browser |
| Remote forward | Target | Client (`bridge`) | `-R` | Let target applications connect to a database or Git server reachable from the client |
| SOCKS5 | Client (`bridge`) | Target (destination per connection) | `-D` | Browse the target's internal network from a local browser |

Table: Kinds of forwards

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

Only TCP traffic is supported (Unix domain sockets and UDP are not forwarded). Targets are supported on Linux and Windows; `bridge` is supported on Linux, Windows, and macOS.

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

| Option | Value | Description |
| --- | --- | --- |
| `--forward-local` | `[BIND:]PORT:HOST:HOSTPORT` | Persistent local forward: listens on local `PORT` and connects from the target to `HOST:HOSTPORT` |
| `--forward-remote` | `[BIND:]PORT:HOST:HOSTPORT` | Persistent remote forward: listens on target `PORT` and connects from the client to `HOST:HOSTPORT` |
| `--forward-socks` | `[BIND:]PORT` | Persistent SOCKS5 proxy listening on local `PORT` |
| `--forward-local-allow-host` | `HOST[:PORT]`, `CIDR[:PORT]` (comma-separated) | Destination allow rule for local forwards opened via `forward_open` and for SOCKS5 connections |
| `--forward-remote-allow-host` | `HOST[:PORT]`, `CIDR[:PORT]` (comma-separated) | Destination allow rule for remote forwards opened via `forward_open` |
| `--forward-local-deny-host` | `HOST[:PORT]`, `CIDR[:PORT]` (comma-separated) | Destination deny rule for local forwards opened via `forward_open` and for SOCKS5 connections. Takes precedence over the allow rules |
| `--forward-local-deny-private` | None | Refuse local-forward and SOCKS5 destinations that are loopback, link-local, private, or unspecified. Off by default. Enforced when the target connects |
| `--forward-remote-deny-host` | `HOST[:PORT]`, `CIDR[:PORT]` (comma-separated) | Destination deny rule for remote forwards opened via `forward_open`. Takes precedence over the allow rules |

Table: Bridge forward options (repeatable, except `--forward-local-deny-private`)

- `BIND` may only be `127.0.0.1` (default) or `[::1]`. Connections from external hosts are not accepted.
- Setting `PORT` to `0` selects an available port automatically; check `forward_status` for the assigned port.
- Enclose IPv6 `HOST` addresses in brackets, such as `[2001:db8::1]`.
- Allow rules use the syntax of `--proxy-allow-host`: a host name glob or a CIDR range with an optional port, several separated by commas; `unix:` rules are not accepted. A CIDR rule allows a destination given as an IP address and a host name whose every address, resolved on the `bridge` machine, lies in the range. For remote forwards opened with `forward_open`, the address `bridge` actually connects to is checked too. Local forwards and SOCKS5 connect from the target, where its `--allow-host` also applies.
- Ports are also matched as globs. For example, `'127.0.0.1:80[0-7]?'` matches ports 8000–8079 (quote the rule so the shell does not expand it).
- Deny rules use the same syntax and repetition as `--proxy-deny-host`. A destination matching both an allow rule and a deny rule is denied, even when the allow rule is `'*'`. A deny rule denies a destination it may touch: a host name rule matches the host name, and a CIDR rule denies the destination when any address resolved on the `bridge` machine lies in the range. For remote forwards opened via `forward_open`, the deny CIDR rules also apply to the IP address that `bridge` actually connects to. Deny rules without allow rules do not enable `forward_open` or SOCKS5 in that direction.
- A denied `forward_open` returns the same error as a destination that no allow rule matches. A denied SOCKS5 connection is recorded as the event `destination not allowed` (`side` is `bridge`, `result` is `denied`) and answered with reply code `0x02`.
- Persistent forwards configured via `--forward-local` and `--forward-remote` are explicitly authorized by the startup command itself. At startup, `bridge` does not check them against the allow rules (`--forward-local-allow-host`, `--forward-remote-allow-host`) or against host-name deny rules.
- `--forward-local-deny-private` (no value) is off by default. When set, it adds the loopback, link-local, private, and unspecified CIDRs to the deny rules of local forwards and SOCKS5. Left unset, those addresses and static addresses on a closed network stay reachable. Remote forwards do not receive the pin.
- For local forwards and SOCKS5, only the CIDR deny rules are sent to the target as `deny_cidrs` on the channel `open`, including persistent local forwards. Host-name deny rules stay on `bridge`. After the target's `--allow-host` check, an unparsable `deny_cidrs` list refuses the connection, and a destination that touches a range, or the address actually connected to, is refused (`destination not allowed`, `side` `target`). A forward created with `forward_open` is also refused on `bridge` when the destination touches a deny rule.
- `--forward-socks` requires at least one `--forward-local-allow-host` rule. To allow all destinations, pass `--forward-local-allow-host '*'` explicitly.
- If any persistent forward fails to bind (for example, when a port is already in use on either the client or the target), startup fails.

### Target options

For the full list of target options, see [Options in the Reference](reference.md#options). The options used for port forwarding are:

| Option | Description |
| --- | --- |
| `--permit-forward-local` | Permits local forwards and SOCKS5 (outbound connections from the target). Takes no value |
| `--permit-forward-remote` | Permits remote forwards (loopback listeners on the target). Takes no value |
| `--forward-remote-allow-port PORT[-PORT]` | Restricts target listening ports for remote forwards to the specified ranges (similar to `ssh` `PermitListen`). Repeatable and comma-separated; requires `--permit-forward-remote` |

Table: Target permission options

- Outbound connections from the target for local forwards and SOCKS5 are also checked against `--allow-host` on the target (when `--allow-host` is omitted, the target does not restrict outbound destinations).
- Target listening ports for remote forwards are unrestricted unless `--forward-remote-allow-port` is set. When set, listening on ports outside the allowed ranges is rejected (persistent remote forwards fail at startup; `forward_open` returns a tool error). When port `0` (automatic assignment) is requested, the target searches the configured ranges in order from the lowest port and fails if no port is free. Active port ranges are reported under `restrictions` in `sys_get_info`.

  ```bash
  backscratcher --mcp --permit-forward-remote --forward-remote-allow-port 15432,20000-20099
  ```

- The default read-only mode (no `--allow-write`) and `--tools` do not restrict port forwarding. Even on a read-only target, enabling `--permit-forward-local` allows a local forward to write to target services (such as a database). Do not enable forwarding permission options when the read-only mode must act as a strict boundary.
- Forwarding permission options are independent of `--permit-proxy`.

### Matching requests and permissions

| `bridge` option (request) | Required target option (permission) |
| --- | --- |
| `--forward-local`, `--forward-socks`, `--forward-local-allow-host` | `--permit-forward-local` |
| `--forward-remote`, `--forward-remote-allow-host` | `--permit-forward-remote` |

Table: Requests and permissions

- Requesting a feature on `bridge` without the corresponding target permission fails startup and names the missing target flag in the error message.
- Enabling a permission flag on the target when `bridge` does not request that feature leaves the feature inactive and starts normally. Administrators can therefore include permission flags in `authorized_keys` `command=` entries ahead of time.
- When `bridge` requests no relay features, the session runs as standard MCP.
- Mismatched `backscratcher` versions on the two ends also fail startup; deploy the same version on both ends.

## Tools (bridge)

For the full list of tools, see [Tool list in the Tools Reference](tools.md#tool-list). The tools used for port forwarding are:

| Tool | Published when | Description |
| --- | --- | --- |
| `forward_status` | Any persistent forward or allow rule is specified | Lists active forwards, allow rules, open connections, and recent connection events |
| `forward_open` | At least one allow rule (`--forward-local-allow-host` or `--forward-remote-allow-host`) is specified | Opens a new port forward |
| `forward_close` | At least one allow rule (`--forward-local-allow-host` or `--forward-remote-allow-host`) is specified | Closes a forward created by `forward_open` and terminates its active connections |

Table: Forward tools

### forward_open and forward_close

`forward_open` accepts `direction` (`local`, `remote`, or `socks`), `listen_address` (`127.0.0.1` or `::1`, default `127.0.0.1`), `listen_port` (default `0`), and `host` and `port` (required for `local` and `remote`, disallowed for `socks`). It returns `forward_id` and the bound listen address and port:

```json
{"direction": "local", "host": "localhost", "port": 3000}
```

- Destinations must match `--forward-local-allow-host` for `local` and `socks`, or `--forward-remote-allow-host` for `remote`. A direction without allow rules cannot be opened dynamically.
- Persistent forwards configured at startup cannot be closed with `forward_close`.
- When a `remote` `forward_open` is cancelled before the target answers, `bridge` closes the listener on the target and discards the answer that arrives later. The MCP session stays open.

### forward_status

Like `proxy_status`, `forward_status` accepts `after_seq` and `max_events` (1–100, default `20`). It returns `state`, `forwards` (`forward_id`, `direction`, `persistent`, `listen_address`, `listen_port`, `host`, `port`, `active_connections`), `local_allow_hosts`, `remote_allow_hosts`, `local_deny_hosts`, `remote_deny_hosts` (deny rules; empty arrays when none are set), `local_deny_private` (`true` when `--forward-local-deny-private` is set, omitted when it is off; the pinned ranges are included in `local_deny_hosts`), `connections`, `active_connections`, `events`, `next_seq`, and `truncated`.

`connections` is the array of established forwarded connections that are open, in ascending `connection_id` order. It includes the connections of persistent forwards. It cannot exceed the concurrent connection limit (64), so it is never truncated. Each entry has the following fields:

| Field | Meaning |
| --- | --- |
| `connection_id` | Connection number (the same as `connection_id` in the events) |
| `forward_id`, `direction` | Forward number and direction (`local`, `remote`, `socks`) |
| `host`, `port` | Destination |
| `opened` | When the connection was established (RFC 3339) |
| `age_ms` | Time since the connection was established (milliseconds) |
| `idle_ms` | Time since data last went through in either direction (milliseconds) |
| `bytes_to_destination`, `bytes_from_destination` | Bytes sent toward the destination and bytes returned from it |

Table: connections fields

Each entry in `events` contains the fields shared with `proxy_status` (`seq`, `time`, `connection_id`, `side`, `host`, `port`, `result` (`allowed` / `denied` / `failed` / `closed`), and `reason`) plus `forward_id` and `direction`, retaining the latest 100 events. The event rules are:

- A connection attempt has one event: established (`allowed`) or failed (`denied`, `failed`).
- An established connection has one more event, `closed`, when it ends. It has the same `connection_id`, `forward_id`, `direction`, and destination (`host`, `port`) as the established event, plus the end reason (`reason`), the time from establishment to the end (`duration_ms`, milliseconds), `bytes_to_destination`, and `bytes_from_destination`.
- Failed and denied connections have no `closed` event. Passing the `seq` of the established event as `after_seq` reads only the events after it (including `closed`).

`connection_id` is numbered when the attempt starts, from one counter shared with the HTTP proxy, and is set for refusals at the limit too. `side` is where a denial or failure was decided (`bridge` or `target`) and is omitted for `allowed` and `closed`. `reason` is one of the following fixed strings:

| `reason` | Meaning |
| --- | --- |
| `connection established` | The connection was established (`allowed`) |
| `destination not allowed` | Blocked by an allow or deny rule on `bridge` (`side` is `bridge`), by the target's `--allow-host`, or by `deny_cidrs` the target enforces (`side` is `target`) |
| `connection limit reached` | The session concurrent connection limit was reached |
| `forward closed` | The forward was closed before the connection was established (`denied`), or an established connection ended because of `forward_close` or the end of the forward (`closed`) |
| `unsupported SOCKS request` | Received an unsupported SOCKS command or version |
| `connection refused`, `host unreachable`, `name not resolved`, `connection timeout`, `connection failed` | Outbound connection to the destination failed |
| `closed by peer` | Either end closed the established connection normally (`closed`) |
| `connection reset` | The established connection ended with a forced disconnect or a read or write error (`closed`) |
| `session ended` | The established connection ended because the MCP session ended (`closed`) |

Table: forward_status reasons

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
- For remote forwards, `bridge` connects directly to the destination over TCP without using `HTTP_PROXY` or `HTTPS_PROXY`.
- The target's audit log records remote forward listener startups, shutdowns, and refusals (`forward_listen`, `forward_unlisten`) as well as outbound connections for local forwards and SOCKS5 (`forward_connect`, including direction, destination, and result).
- `sys_get_info` reports the permitted forwarding directions (`permit_forward_local`, `permit_forward_remote`) and any active remote forward listeners (`remote_forwards`) on the target.

## Limits and shutdown

- **Concurrent connections**: A session supports up to 64 concurrent connections across port forwarding, the [HTTP proxy through the client](client-proxy.md) and [remote-dns](remote-dns.md) combined. Each local forward and SOCKS5 listener accepts up to 64 connections; one more is closed and recorded as `connection limit reached` with `side` `bridge`. A remote forward connection refused at the limit on the target has `side` `target`.
- **Forwards (listeners)**: A session supports at most 16 active forwards (persistent forwards and `forward_open` combined).
- **Timeouts**: Establishing a connection to a destination times out after 30 seconds. Established forwarded connections have no idle timeout and stay open until either peer closes the connection, `forward_close` is called, or the MCP session ends.
- **Half-close**: TCP half-closes are propagated to the peer socket on the other end.
- **Cut-off connections**: When the connection on one end is cut off (a TCP reset), the connection on the other end is also reset rather than closed normally (FIN), so an interrupted download, for example, never looks complete. With an older `backscratcher` on the other end, which does not pass resets on, the cut arrives as a normal close.
- **Connections the other end closed**: Writing to a connection that the other end has closed fails at once, and the connection's slot is freed once the data received before has been read.
- **Session disconnection**: When the MCP session disconnects, all listeners and active connections on both ends close immediately without automatic reconnection.
- **Sharing with MCP**: Forwarded data and MCP messages (tool calls and results, including file transfers such as `transfer_push`) share the SSH standard input and output fairly by the bytes sent. When the bytes written but not yet reported as read by the peer reach 1 MiB, the writer waits for the peer's report. This keeps the buffers in front of the link (the ssh pipe, for example) from filling with a large file transfer and making window updates wait behind it. Large MCP messages are sent in parts of 16 KiB. The per-stream window is 512 KiB. Forwarded connections keep moving during a large file transfer, and MCP responses keep moving under heavy forwarded traffic.
- **Slow links**: A write ends the session only when it makes no progress at all for 30 seconds, which means the peer has stopped reading. On a slow link, writing one message may take longer than 30 seconds; the session stays up while the write keeps moving.

## Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Spec parsing, persistent local/remote forwards, SOCKS5 (IPv4/IPv6/domain names, reject replies, timeouts), `forward_open`/`forward_close`/`forward_status` (including paging, `connections`, and `closed` events with their end reasons), IPv6 loopback listeners, remote listen port ranges, CIDR refusal, deny rules (`--forward-local-deny-host`, `--forward-remote-deny-host`, `--forward-local-deny-private`: name, CIDR and port, precedence over allow rules, host-name rules not checked for persistent forwards at startup, CIDRs (`deny_cidrs`) enforced when the target connects, `local_deny_hosts`, `remote_deny_hosts`, and `local_deny_private`), listener concurrency limit, reset propagation, audit log (`forward_unlisten`) | Verified | Automated tests (`internal/forward`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) and Linux (WSL, including `-race`) |
| `session start` and `forward_open` local and remote forwards against a Podman container target | Verified | Client: WSL2 (Oracle Linux 8.10); target: a Podman 4.9.4 `python:3-alpine` container (Alpine 3.24, `--network none`) reached with `podman exec -i`. An HTTP request reaches the target's `127.0.0.1:8080` through a local forward and the client's `127.0.0.1:18080` through a remote forward, and `forward_status` records `connection established` |
| `session start` and `forward_open` local and remote forwards against a Windows target | Verified | Windows 11 Pro for Workstations (10.0.26300, amd64). `backscratcher --mcp` on the same machine started directly after `--` of `session start`. An HTTP request reaches the target's `127.0.0.1:8080` through a local forward and the client's `127.0.0.1:18080` through a remote forward (from the target with `curl.exe` via `exec_run`), and `forward_status` records `connection established` |
| `session start` and `forward_open` local and remote forwards to a Windows target on another machine over SSH | Verified | Local side WSL2; target Windows 11 Enterprise (10.0.26300, amd64) in a Hyper-V virtual machine, OpenSSH `sshd` (default shell cmd), connected with `ssh -T`. HTTP requests reach the target's `127.0.0.1:8080` (a PowerShell `TcpListener`) through a local forward and the local `127.0.0.1:18080` through a remote forward (`Invoke-WebRequest` via `exec_run` on the target), and `forward_status` records `connection established` |
| Fair sending of MCP and data, and the watch on writes that make no progress | Verified | Automated tests (`TestMCPAndDataShareTheLink`, `TestWriteStallWatch`, `TestWriterWaitsForAcks`, `TestLargeMessageInParts` and `TestStallWatchWithoutAcks` in `internal/channel`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), and `macos-26-intel` (amd64 macOS)) |
| Coexistence of MCP and data on a real slow SSH path | Verified | Local WSL2 (Oracle Linux 8.10, OpenSSH 8.0p1); target an Oracle Linux 10.2 container on Podman 4.9.4 (OpenSSH 9.9p1). `session start` with a relay in `ProxyCommand` that limits the speed in both directions. On a 1 MiB/s link, during a 16 MiB `transfer_push` (`parallel` 4), a local forward sending data in the same direction carried 41.5% of the bytes on the link (an equal split reads about 38%; `scripts/measure-forward-share.sh`). On an unlimited link, a 64 MiB `transfer_push` took 4.9 seconds (the forward under the same load carried 60.2% of the link) |
| MCP responses, and a large write on a slow link, on a real slow SSH path | Verified | Local WSL2 (Oracle Linux 8.10, OpenSSH 8.0p1); target an Oracle Linux 10.2 container on Podman 4.9.4 (OpenSSH 9.9p1). `session start` with a relay in `ProxyCommand` that limits the speed in both directions. On a 1 MiB/s link, during a 64 MiB `transfer_push` (`parallel` 4), 10 `backscratcher call fs_stat` calls took 1.3 seconds for the first and about 0.34 seconds for the other 9 (including the start of the calling process). On a 32 KiB/s link, a 1 MiB `fs_write` succeeded in 26 seconds, and the session stayed open |
| SSH connections to arm64 Linux (CI `ubuntu-24.04-arm`, sshd in an Oracle Linux 10 container, OpenSSH 9.9p1) | Verified | CI (`ssh-e2e.test.sh` in the `skills` job). The runner's OpenSSH 9.6p1 client connects through a port published on `127.0.0.1` to sshd (OpenSSH 9.9p1) in an Oracle Linux 10.3 container on Docker Engine on `ubuntu-24.04-arm`. Runs `detect.sh`, `deploy.sh`, `status.sh`, and `probe.sh` of the connect skill, and through `session start` calls `sys_get_info` (architecture `arm64`), `exec_run`, `fs_write` and `fs_read`, `transfer_push` (1 MiB, matching SHA-256), `env_init` (seen by the next `exec_run`), a local forward with `forward_open`, the HTTP proxy through the client (one request from `curl` in the container to a local listener, and its `proxy_status` event), and `getaddrinfo` with `--remote-dns` (`getent ahosts`) with `dns_status`. The same steps also run on `ubuntu-latest` (amd64) |
| SSH connections to Windows Server 2025 (CI `windows-latest`, sshd on the same runner, OpenSSH_for_Windows 9.5p2) | Verified | CI (`ssh-windows.test.sh` in the `ssh-windows` job). On `windows-latest` (Windows Server 2025 Datacenter, 10.0.26100.33828), the OpenSSH server (OpenSSH_for_Windows 9.5p2) is started and the test key of the runner's administrator user is registered in `administrators_authorized_keys`; Git for Windows bash on the same runner connects to `127.0.0.1` with the Git for Windows OpenSSH client (OpenSSH 10.6p1). With the default shell of sshd (`DefaultShell`) set in turn to unset (cmd), Windows PowerShell 5.1, PowerShell 7, and Git for Windows bash, each run executes `detect.sh`, `deploy.sh`, `status.sh`, `probe.sh`, and `uninstall.sh` of the connect skill, and through `session start` calls `sys_get_info`, `exec_run`, `fs_write` and `fs_read`, `env_init` (applied to the next `exec_run`), and a local forward with `forward_open` (one request to a local listener) |
| Real-machine connections from a macOS client (beyond automated tests), SSH connections to arm64 Windows real machines | Unverified | None |

Table: Verified scope

## Limitations

- Only TCP is supported (Unix domain sockets and UDP are not supported).
- Listeners on both ends bind only to loopback (`127.0.0.1` or `::1`), but they do not authenticate callers, so other OS users on the same host can connect.
- For remote forwards, `bridge` connects directly over TCP and does not use `HTTP_PROXY` or `HTTPS_PROXY`.
- The read-only mode (no `--allow-write`) and `--tools` on the target do not restrict port forwarding.
- SOCKS5 supports only the `CONNECT` command with authentication method `0x00` (no authentication); `BIND`, `UDP ASSOCIATE`, and SOCKS4 / 4a are not supported.
- For local forwards and SOCKS5, the target connects to the destination. CIDRs from `--forward-local-deny-host` and `--forward-local-deny-private` are sent as `deny_cidrs` and refused both for an address the target resolves and for the address it actually connects to. A host-name deny rule applies to the name `bridge` resolved, and does not apply to a name the target resolves to a different address. To restrict by address, use a CIDR deny rule or `--allow-host` on the target. By default, private addresses and loopback are not refused.
- The byte counts in `connections` and `closed` events are the bytes that `bridge` relayed. For local forwards and SOCKS5, they include bytes that `bridge` sent to the target and that were lost when the connection ended on the target side before they reached the destination.
- On a real slow SSH path, forwarded data shares the link about equally with a large file transfer (41.5% of the link on a 1 MiB/s link, in the environment of the Verified scope table). While the forward carries much data, `transfer_push` is slowed by that share (46.8 seconds for 16 MiB). The limit on what is put in front of the link (1 MiB) and the window size cap what one round trip can carry, more so the longer the round trip of a fast link.
- The receiving side keeps a buffer of the window size (512 KiB) for each stream (32 MiB for 64 connections). A `backscratcher` with a different protocol version (such as mixing v2 or earlier with v3) cannot connect and fails during negotiation with an update prompt.
- A session supports at most 16 active forwards and 64 concurrent streams in total. Out of those 64 slots, 8 are reserved exclusively for `remote-dns`, so port forwarding, the HTTP proxy, and file transfers share up to 56 non-DNS concurrent streams (with file transfers further capped at 16). Disconnecting the MCP session closes all listeners and connections without automatic reconnection.
