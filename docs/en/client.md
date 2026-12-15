# backscratcher Client Subcommands Reference

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/client.md](../ja/client.md)) is the single source of truth (SSOT) and takes precedence if they differ.

This document defines the client-side subcommands (`bridge`, `connect`, `session`, `call`, `tools`).  
For target startup options, restrictions (policy), MCP server behavior, and the audit log, see the [Reference](reference.md); for tool inputs and outputs, see the [Tools Reference](tools.md).

## Contents

- [Transfer with the local machine (bridge)](#transfer-with-the-local-machine-bridge)
- [SSH route proxy (connect)](#ssh-route-proxy-connect)
- [Use from the shell (session, call, tools)](#use-from-the-shell-session-call-tools)

## Transfer with the local machine (bridge)

`backscratcher bridge` is a client-side relay subcommand. It acts as an MCP server toward the agent, spawns the command that connects to `backscratcher` on the target, and adds tools for file transfer, port forwarding, and HTTP proxying between the local machine and the target.

```mermaid
---
title: bridge configuration
---
flowchart TB
    subgraph client ["Client"]
        agent["Agent"]
        bridge["backscratcher bridge"]
        local["Local files"]
    end
    subgraph target ["Target"]
        remote["backscratcher --mcp"]
        files["Target files"]
    end
    agent -->|"MCP (stdio)"| bridge
    bridge -->|"MCP (stdio of nested ssh)"| remote
    bridge -->|"transfer_push, transfer_pull"| local
    remote --> files
```

Figure: Configuration of bridge

### Syntax

```text
backscratcher bridge [options] -- COMMAND [ARGS...]
```

`COMMAND` is the command that starts `backscratcher --mcp` on the target. The standard error of `COMMAND` is passed through directly to the standard error of `bridge`.

| Option | Value | Description |
|---|---|---|
| `--transfer-allow-path` | Directory (repeatable) | Local directories that file transfers may read and write |
| `--transfer-allow-read-path` | Directory (repeatable) | Local directories that `transfer_push` may read |
| `--no-transfer` | None | Relay only, without adding the file transfer tools (`transfer_push`, `transfer_pull`) |
| `--keepalive` | Duration (default `30s`) | Sends a channel ping after this idle time. `0` disables it (it has no effect on a relay that uses no channel) |
| `--keepalive-timeout` | Duration (default `30s`) | Closes the session when no frame arrives within this time after a ping. It must be positive while `--keepalive` is enabled |
| `--proxy`, `--proxy-allow-host` | None, `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Enable the [HTTP proxy through the client](client-proxy.md) and allow destinations |
| `--remote-dns` | None | Resolve target names on the client; target also requires `--remote-dns` ([remote-dns](remote-dns.md)) |
| `--remote-dns-allow-host`, `--remote-dns-deny-host` | `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Allow and deny names resolved on the client. Deny wins. Requires `--remote-dns`. Empty lists leave resolution unrestricted |
| `--proxy-deny-host` | `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Explicit proxy denies; takes precedence over allow |
| `--proxy-deny-private` | None | Refuse proxy destinations that are loopback, link-local, private, or unspecified, including an address a permitted host name resolves to. Requires `--proxy`. `proxy_rules_update` cannot remove it |
| `--proxy-deny-unresolved` | None | When a CIDR deny rule or `--proxy-deny-private` is set, refuse an upstream-proxied destination whose name cannot be resolved locally. When omitted, the request is sent and the target `proxy_connect` `reason` is `unresolved: denied ranges not checked`. With no deny range it does nothing. Requires `--proxy`. Stays in force after `proxy_rules_update` |
| `--proxy-idle-timeout` | Duration (such as `30m`) | Idle timeout of the client proxy: a `CONNECT` tunnel or a plain HTTP body with no traffic for this long is closed on both ends. Default `5m`; `0` disables it. A positive value below 1 second and a negative value are errors. Requires `--proxy` ([Limits and shutdown](client-proxy.md#limits-and-shutdown)) |
| `--proxy-allow-rule-updates` | None | Expose `proxy_rules_update` for replacing session-local rules without restarting ([details](client-proxy.md#proxy_rules_update-bridge)) |
| `--forward-local`, `--forward-remote` | `[BIND:]PORT:HOST:HOSTPORT` (repeatable) | Persistent local and remote forwards ([Port forwarding](port-forward.md)) |
| `--forward-socks` | `[BIND:]PORT` (repeatable) | Persistent SOCKS5 proxy (requires `--forward-local-allow-host`) |
| `--forward-local-allow-host`, `--forward-remote-allow-host` | `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Destinations allowed for `forward_open` and SOCKS5 |
| `--forward-local-deny-host`, `--forward-remote-deny-host` | `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Destinations denied for `forward_open` and SOCKS5; takes precedence over allow |
| `--forward-local-deny-private` | None | Refuse local-forward and SOCKS5 destinations that are loopback, link-local, private, or unspecified, including an address the target resolves, and enforce that when the target connects |

Table: Options of bridge

### Relay

- When the target and the bridge have different versions, the bridge prints `backscratcher: version mismatch: bridge <version>, target <version>; update both to the same release` on standard error, appends it to `instructions` in the `initialize` response, and keeps relaying ([Updating in the Operations Guide](operations.md#updating)).
- Target tools and resources are published with the same names, descriptions, and schemas, and tool calls, progress notifications (`progressToken`), cancellation notifications, log notifications, and confirmation requests (`--confirm`) are relayed transparently.
- `instructions` in the `initialize` response combines the target's guidance with instructions for the `bridge` tools.
- `bridge` connects to the target with the client name `backscratcher-bridge`. `fs_read` with `content_encoding: base64` is subject to `--redact` and `--max-output` whichever way the call arrived (directly, through `bridge`, or through `session`). Transfer bytes do not pass through `fs_read`, so that check does not apply to them.
- When the target session disconnects, `bridge` also exits.
- Unless `--no-transfer` is set, `bridge` negotiates `internal/channel` (protocol v3 raw binary framing) whether or not a proxy, a port forward, or remote-dns is enabled. The feature name is `file_transfer` and the stream kind is `transfer` (up to 16 concurrent transfer streams; out of the 64-stream session total, 8 slots are reserved exclusively for `remote-dns`, leaving up to 56 slots for non-DNS kinds combined). One stream carries one operation (`manifest`, `push`, `pull`, `stat`, `mkdir`, `symlink`, or `remove`). File bytes are raw chunks of 256 KiB. The transfer does not call the MCP tools `fs_read`, `fs_write`, or `fs_manifest`. Older targets using protocol v2 or earlier are rejected at startup with an update error. If the target does not negotiate `file_transfer` (`fs_manifest` and `fs_read` are not both enabled), startup stops and does not fall back to the MCP file tools. Use the same release on both ends, enable the files tools on the target (`--tools`), or pass `--no-transfer`. A direct MCP connection without `bridge`, or a `--no-transfer` relay without proxy, forwarding, or remote-dns, stays plain JSON-RPC and uses neither `transfer` streams nor keepalive. A warning that only the version strings differ does not stop the relay.
- Sessions that negotiate a channel enable channel-layer keepalive by default (`--keepalive 30s`, `--keepalive-timeout 30s`). After `--keepalive` of inactivity, `bridge` sends a `PING` frame and closes the session as half-open if neither a `PONG` nor any other frame arrives within `--keepalive-timeout` (`--keepalive 0` disables keepalive).
- On the target, each operation is checked against the tool it stands for (`manifest` as `fs_manifest`, `pull` as `fs_read`, `stat` as `fs_stat`, `push` as `fs_write`, `mkdir` as `fs_mkdir`, `symlink` as `fs_symlink`, `remove` as `fs_remove`). `--read-only` refuses the write operations. When `--confirm` applies to one of those tools, the operation is refused, because a transfer cannot ask. `--allow-path` still applies.

### transfer_push

Transfers a local file or directory to the target.

| Argument | Type | Required | Description |
|---|---|---|---|
| `local_path` | string | Yes | Local path (relative paths are resolved against the working directory of `bridge`) |
| `remote_path` | string | Yes | Target path (for a single file, an existing directory or a trailing `/` places the file inside that directory under its original name) |
| `overwrite` | boolean | | Replace files and symbolic links that differ from the source |
| `exclude` | string[] | | Globs of file, directory and symbolic link names to exclude (for example `[".git", "node_modules", "*.pyc"]`) |
| `dry_run` | boolean | | Preview file and link transfers and the number of directories to create without changing the destination |
| `delete` | boolean | | In a directory transfer, delete destination files, directories and symbolic links that the source does not have (see [Deleting entries only at the destination](#deleting-entries-only-at-the-destination)). Ignored for a single file |
| `parallel` | integer | | Number of concurrent file transfers (1 to 16; `4` when omitted) |

Table: Arguments of transfer_push

Before anything is sent, the bytes the push is expected to write (files missing on the target or differing in size, plus the largest existing file of the same size) are compared with the free space of the file system holding the destination or its nearest existing parent. Free space is `available_bytes` from the transfer `stat` operation (the same field as `fs_stat`). A target that does not report free space is not checked. If the bytes do not fit, the call fails without writing anything (not checked with `dry_run`).

When `local_path` or `remote_path` is a symbolic link (or, on Windows, a junction) to a directory, only that path itself is followed and the directory it points to is transferred. Symbolic links below it are not followed. A single file sent to a `remote_path` that links to a directory is placed inside that directory under its own name.

Both `transfer_push` and `transfer_pull` preserve the modification times of transferred files to the precision supported by the destination file system. Directory modification times are not preserved. Files reported as `unchanged` or `exists` keep their existing modification times. A `dry_run` leaves the destination untouched.

A directory transfer creates every directory at the destination that `exclude` does not skip, including directories that hold only excluded files or symbolic links.

- A directory with a file to transfer below it (at any depth) is created by writing the file (`make_dirs` in step 3).
- A directory without a file to transfer below it is created with the transfer `mkdir` operation before the files are transferred, if the target does not have it. When the source root holds no regular file, the destination root is created too. Whether the target has a directory is decided from `dirs` of the destination listing and from the parent directories of its files.
- The mode of created directories follows the target's umask. Directory modification times are not preserved.
- A directory that cannot be created (a file with the same name exists, the path is outside the allowed paths, and so on) is reported as an `error` entry with its path in `files` and counted in `failed`. The other directories and the files are still transferred.
- With `dry_run`, no directory is created, and `dirs` reports the number that would be created.
- Files, directories and links that exist only at the destination are deleted only with `delete`.

During directory transfers, `transfer_push` and `transfer_pull` apply these rules to symbolic links that `exclude` does not skip.

- Both tools recreate relative links that stay inside the source root, even if the target is missing. After all files have transferred, `transfer_push` creates the links with the transfer `symlink` operation on the remote host and `transfer_pull` creates them locally. Neither tool follows links to copy their contents, even for directory links. Links are created after the files so that no file write goes through a link just created, and so that on Windows a link to a directory gets its kind while its target exists.
- A target starting with `/` or `\` or containing a drive prefix produces `skipped` with `link target is absolute` in `error`. If resolving `.` and `..` relative to the link's parent would leave the source root, the result is `skipped` with `link target is outside the source root`. This check works on the text only, without looking at the file system, because the target may not exist yet and may be on the other host.
- `transfer_pull` checks the link paths and link text that the remote host returns locally, with the same rules. A link path outside the destination or denied by `--transfer-allow-path` gets an `error` entry.
- An existing link with identical text after converting path separators to `/` is `unchanged`. Replacing a link with a different link, a file with a link, or a link with a file requires `overwrite: true`. Otherwise the result is `exists`. A link cannot replace a directory. The result is `error` regardless of `overwrite`.
- A created link is `sent`, or `would-send` in a `dry_run` preview. If creation fails, for example because a write rule denies access, the link gets an `error` entry and counts toward `failed`. Other transfers continue.
- When the destination runs Windows, the user on the remote host (`transfer_push`) or local machine (`transfer_pull`) needs administrator privileges or Windows Developer Mode enabled there. Without either, link creation returns `error`.

Each file is transferred as follows:

1. The SHA-256 of any existing target file is checked with the transfer `manifest` operation; if it matches, the file is skipped (`unchanged`), and if it differs while `overwrite` is `false`, the file is skipped (`exists`). The target drops entries that match `exclude` before it walks or hashes them. `bridge` applies the same exclusion locally.
2. The same listing shows whether the partial file `<destination>.backscratcher-part` exists on the target (a single-file transfer lists that partial file on its own). When the partial file is not empty, is not larger than the local file, and the SHA-256 the target computed matches the SHA-256 of the same length at the start of the local file, sending continues from that position (resume). When the prefix does not match, or there is no partial file, or it is empty or larger than the local file, the file is sent from the start. When a nonempty partial file matches the whole local file, no content is sent again.
3. One `push` stream sends raw chunks of 256 KiB to `<destination>.backscratcher-part`. The modification time is `mod_time` on the request (RFC 3339); the target sets it after verification. On Linux the executable bit is `mode` on the request (it is not sent on Windows). Parent directories are created by `make_dirs` on the request; their mode follows the target's umask, not the local directories.
4. The target verifies the SHA-256 of the whole partial file against the value on the request and, when they match, renames it to the final path. A resumed file is also verified as a whole.

When a transfer fails because the call is cancelled or the session with the target is lost (the channel or `ssh` ends), the partial file is kept, and the next transfer of the same file continues it in step 2. Other failures (write or read errors, a verification mismatch, a failed rename) remove the partial file.

| Output | Type | Description |
|---|---|---|
| `source`, `destination` | string | Source and destination paths |
| `transferred`, `unchanged`, `failed` | integer | Files and links transferred (or planned when `dry_run` is set), unchanged, and failed (`exists` + `error`, including directories that could not be created) |
| `bytes` | integer | Total bytes transferred |
| `dirs` | integer | Directories without a file to transfer below them that this call created (or would create with `dry_run`). Directories that already existed and directories created as parents of files are not counted. Returned also when 0 |
| `deleted` | integer | Entries deleted by `delete` (or that would be deleted with `dry_run`). Present even when 0 |
| `files` | object[] | File and link results (`path`, `bytes`, `link_target`, `result` [`sent`/`unchanged`/`exists`/`would-send`/`deleted`/`would-delete`/`skipped`/`error`], `error`, `resumed_bytes`). When there are more than 500 entries, every `unchanged` entry is omitted, then `sent` and `would-send` entries from the end, and `truncated: true` is set. `exists`, `error`, `skipped`, `deleted` and `would-delete` entries stay; when they alone exceed 500, the entries after the 500th are omitted. A directory that could not be created is included as an `error` entry with its path (`.` for the destination root) |
| `files[].link_target` | string | Link text with `/` separators, present only for symbolic links. Each link has `bytes` set to 0 |
| `files[].resumed_bytes` | integer | Bytes not transferred again because the transfer continued a partial file (only when it continued one; omitted when the file was transferred from the start) |
| `duration_ms` | integer | Elapsed time (milliseconds) |

Table: Output of transfer_push and transfer_pull

#### Deleting entries only at the destination

With `delete: true`, a directory transfer deletes, after every file and link has been transferred, the entries below the destination root that meet all of these conditions:

- The entry is a file, a directory or a symbolic link. Special entries such as FIFOs, sockets, devices and Windows junctions are not deleted.
- The source has no entry at the same path. Source entries reported as `skipped` (links that are absolute or point outside the root, special files) and, for `transfer_pull`, the entries in `others` of the target listing count as present.
- The entry is not below the path of a source entry that is not a directory (a file, a link, a `skipped` entry or an `others` entry). For example, when the source `www/shared` is a `skipped` link and the destination `www/shared` is a directory, nothing below it is deleted.
- No element of the path matches `exclude`.
- The entry is not a partial file (ending in `.backscratcher-part`).

When the path of a destination entry differs from the path of a source entry only in letter case (Unicode simple case folding) and Unicode normalization (both compared in NFC), the entry is not deleted, and `files` gets a row with that `path`, `result` `skipped` and the reason in `error`. Nothing below it is deleted either. On a file system that ignores case or normalization (Windows NTFS, macOS APFS), both paths name the same entry. The rule is the same on every OS.

Entries are deleted one at a time, deepest first, without recursion. A symbolic link is deleted itself, not its target. A directory that holds an entry to keep is kept and gets no row. `transfer_push` deletes with the transfer `remove` operation on the target and `transfer_pull` deletes locally. `transfer_pull` checks each entry itself (the resolved directory that holds the link, and its name; not where the link points) against `--transfer-allow-path` for writing and reports entries that fail as `error`. When the destination root of `transfer_pull` is a link to a directory (or, on Windows, a junction), the directory it points to is examined. Directories that match `exclude` are not walked.

For `transfer_push`, the transfer `remove` operation on the target checks the directory that holds the link and the link name against `--allow-path`, not where the link points. When the target runs with `--allow-path`, a link placed inside it that points outside can be deleted; a link placed outside it cannot be deleted, even when it points inside, and its row is `error` and counts toward `failed`.

Nothing is deleted, and the first row of `files` has `path` `.`, `result` `skipped` and the reason in `error`, when either of these applies:

- `failed` is 1 or more (`exists` and `error`, including directories and links that could not be created).
- The source or destination listing is incomplete (`skipped` of the target listing is 1 or more, or the local destination could not be walked, including an entry that vanished during the walk). The listing itself has no size limit.

Deleted entries appear in `files` as `deleted`, and entries that `dry_run` would delete as `would-delete`; `deleted` returns their number. Neither counts toward `failed`. An entry that cannot be deleted is `error` and counts toward `failed`. Check the plan with `dry_run` before deleting.

### transfer_pull

Transfers a file or directory from the target to the local machine. Arguments and output match [`transfer_push`](#transfer_push) (`local_path` is the destination).

Directories are created locally by the same rule as `transfer_push`. The directories in `dirs` of the target listing that `exclude` does not skip and that have no file to fetch below them are created before the files are fetched, if they do not exist locally. When the target root holds no file, the local destination root is created too. Their mode is `0755` with the local umask applied. When something other than a directory exists with the same name, an `error` entry is reported. For symbolic links, the bridge filters the listing's `links` by `exclude` and checks each target locally using the same rules as `transfer_push`.

Each file is transferred as follows:

1. The SHA-256 hashes are checked with the transfer `manifest` operation on the target; if an existing local file matches, the file is skipped (`unchanged`), and if it differs while `overwrite` is `false`, the file is skipped (`exists`). The target drops entries that match `exclude` before it walks or hashes them. `bridge` applies the same exclusion locally.
2. The local partial file `<local destination>.backscratcher-part` is checked. When it is not empty and not larger than the size in the listing, its SHA-256 (`prefix_sha256`) is sent to the target and reading continues from that length. When the start does not match the file on the target, the partial file is truncated and the read starts over. When there is no partial file, the file is read from the start. When it is empty or larger than the size in the listing, the partial file is removed and the file is read from the start. When the partial file already has the size in the listing, nothing is read and the transfer goes on to verification.
3. One `pull` stream receives raw chunks of 256 KiB and appends them to the partial file.
4. The SHA-256 of the whole partial file is verified against the listing and, when the received hash is present, against that hash too. When they match, the bridge applies the source permissions (except on Windows) and sets the partial file's modification time from `mod_time` in the listing before renaming it to its final path. If `mod_time` is missing or invalid, or setting the time fails, the bridge removes the partial file and reports `error` for that file. A resumed file is also verified as a whole. If it does not match, the partial file is removed and the file fails (the next transfer reads it from the start).

When a transfer fails because the call is cancelled or the session with the target is lost (the channel or `ssh` ends), the partial file is kept, and the next transfer of the same file continues it in step 2. Other failures (read or write errors, a verification mismatch, a failed rename) remove the partial file.

The bridge checks each file, directory and link path returned by the remote host locally. It rejects absolute paths and paths that use `..` to leave the destination with an `error` entry. It also checks write access under `--transfer-allow-path` for each path and reports `error` if an existing link would lead outside the allowed directories. When a file replaces an entry, or a link is created or replaced, the check is on the entry itself (the resolved directory that holds it, and its name), not on where the replaced link points. A link placed outside the allowed directories cannot be changed, even when it points inside; a link placed inside them that points outside is replaced as a link only.

### Client HTTP proxy, port forwarding, and name resolution

When the corresponding options are enabled on both `bridge` and the target, `bridge` multiplexes HTTP/HTTPS proxy traffic, TCP / SOCKS5 port forwarding, and client-side name resolution over the existing SSH session's standard I/O channel.

- **Client HTTP proxy**: For startup options (`--proxy`, `--proxy-allow-host`, `--proxy-deny-host`, `--proxy-deny-private`, `--proxy-allow-rule-updates`, `--permit-proxy`), `proxy_status` and `proxy_rules_update` tools, environment variable precedence, and limits, see [HTTP proxy through the client](client-proxy.md).
- **Port forwarding**: For local forwards, remote forwards, SOCKS5, startup options (including `--forward-local-deny-private`), permission matching, `forward_open`, `forward_close`, and `forward_status` tools, and limits, see [Port forwarding over SSH stdio](port-forward.md).
- **Client-side name resolution (`remote-dns`)**: For `getaddrinfo` relaying on Linux/glibc targets, the loopback DNS server on Windows targets, `--remote-dns` on both ends, `--remote-dns-allow-host` and `--remote-dns-deny-host` on `bridge`, `--remote-dns-library`, `--remote-dns-fallback`, `--remote-dns-listen`, and `--remote-dns-configure` on the target, and limitations, see [Client-side name resolution (remote-dns)](remote-dns.md).

## SSH route proxy (connect)

`backscratcher connect` is a subcommand for `ssh` `ProxyCommand` that relays the SSH connection itself through an authenticated HTTP proxy (the SSH route proxy). It uses the same executable on the local machine as `bridge`, and within HTTP proxy features it is compatible with the arguments and environment variables of the Git for Windows `connect` command.

```text
backscratcher connect [-d] [-w SECONDS] [--password-file PATH] -H [http://][USER@]PROXY[:PORT] HOST PORT
```

| Item | Description |
| --- | --- |
| Arguments | `-H` (SSH route proxy; required, default port 80), `-w` (limit until the `CONNECT` response; default 30 seconds, `0` for no limit), `--password-file`, `-d` (diagnostics), `-V` (prints the version to standard output), `-h`, `--help` or `help` as the first argument (prints the help to standard output) |
| Environment variables | User name: `HTTP_PROXY_USER`, `CONNECT_USER`. Password: `HTTP_PROXY_PASSWORD`, `CONNECT_PASSWORD`. `HTTP_PROXY` is not read |
| Authentication | When a user name is given, Basic authentication is included from the first request. A 407 response fails without retrying |
| Exit code | 0 when relaying ends, 1 on failure (prints the reason on a single line to standard error), 2 on wrong arguments (prints a one-line error and a short usage to standard error), 5 when Ctrl+C stops the password prompt |

Table: Summary of backscratcher connect

See [SSH route proxy](ssh-proxy.md) for Host blocks, credentials and password file permissions, the mapping from Tera Term settings, and the verified scope.

## Use from the shell (session, call, tools)

These subcommands let agents that cannot register MCP servers use the target's tools through shell commands. `session start` keeps the same relay as `bridge` running on the local machine and serves MCP on a Unix domain socket; `call` and `tools` connect to the session through the socket each time they run. See [Using backscratcher from agents without MCP](cli-without-mcp.md) for procedures, tools that need confirmation, and the verified scope.

```text
backscratcher session start [--session NAME] [--detach] [--idle-timeout DURATION] [bridge-options] -- COMMAND...
backscratcher session status [--session NAME]
backscratcher session stop [--session NAME]
backscratcher session list
backscratcher session logs [--session NAME] [--previous] [--tail N] [--follow]
backscratcher session approve [--session NAME]
backscratcher call TOOL [--session NAME] [--json FILE] [--quiet] [KEY=VALUE | KEY:=JSON ...]
backscratcher tools [--session NAME] [--schema] [--instructions] [TOOL ...]
```

| Item | Description |
| --- | --- |
| `session start` | Accepts all `bridge` options. `--session` (default `$BACKSCRATCHER_SESSION`, or `default` when it is not set; 1 to 32 letters, digits, `.`, `_` or `-`), `--detach` (start in the background and print the state as JSON once connected; on failure print the log to standard error and exit with code 1. Output is written to `NAME.log`. Starting the same name again renames the existing `NAME.log` to `NAME.log.1`, replacing an older `NAME.log.1`, and then creates a new log. If the rename fails, `NAME.log` is truncated and the session still starts), `--idle-timeout` (end when no client has been connected for this long; by default the session does not end), `--connect-timeout` (limit for connecting to the target; default `60s`, `0` for no limit). `call` and `tools` on a connecting session fail at once with exit code 4, and `stop` also ends a connecting session |
| `session status`, `stop`, `list` | `status` prints the state as one line of JSON and `list` one line per running session. `stop` asks the session to end and waits until it has. Without the session, `status` and `stop` exit with code 4. When `NAME.log` exists, the message ends with `backscratcher session logs --session NAME`. `--session` defaults to the environment variable `BACKSCRATCHER_SESSION`, then `default` |
| `session approve` | Answers the confirmation questions of a detached session in a terminal. It runs only when standard input and standard output are terminals, and otherwise exits with status 2. It connects to the session socket (control request `approve`), receives the questions, asks `y` / `n` with the same display as a foreground session and returns the answers. A question whose call is cancelled is withdrawn from the display. A question that arrived before it connected is shown when it connects. Only one `approve` runs at a time; a second one exits with status 1. Ctrl+C ends it with status 0. Status 4 when there is no such session or the connection is lost; status 1 for a foreground session |
| `session logs` | Prints a detached session's `NAME.log` to standard output, exactly as it was written. The session does not have to be running. `--previous` prints the previous log, `NAME.log.1`. When there is no such log, it prints `no log of session "NAME"` (`no previous log of session "NAME"` with `--previous`) to standard error and exits with code 1. `--session` defaults as for `status`. `--tail N` prints only the last `N` lines (0 or more; a last line without a newline counts as a line). `--follow` keeps printing appended output and, when the session ends, prints the rest and exits with code 0. It exits with code 0 at once for a session that is not running, and with code 5 when interrupted. `--follow` with `--previous` is a usage error (exit code 2) |
| `call` | `TOOL` comes right after `call`. Arguments: `KEY=VALUE` (converted to the type in the input schema; repeat for elements of a string array. For a string array, a value that starts with `[` and reads as a JSON array of strings is still one element, and a note on standard error says that `KEY:=` passes it as a JSON array), `KEY=@FILE` (contents of a file; UTF-8 text only), `KEY=@-` (contents of standard input; one key only), `KEY:=JSON` (the value is read as JSON and checked against the type in the input schema: array, object, number, integer, boolean or string; a mismatch is a usage error that names the key and the expected type. `KEY:=@FILE` reads the JSON from a file and `KEY:=@-` from standard input. Mixing `KEY=VALUE` and `KEY:=JSON` for one key, or repeating `KEY:=`, is a usage error), `--json FILE` (`-` for standard input). Prints the tool's JSON result as one line to standard output and progress to standard error. An interrupt cancels the call on the target |
| Exit codes of `call` | 0 success, 1 tool error, 2 wrong usage (including unknown tools and arguments that do not fit the input schema; the tool is not called), 4 no session or the connection was lost, 5 interrupted |
| `tools` | Prints one line per tool with its name and the first sentence of its description. `--schema` prints full descriptions and input schemas as JSON, `--instructions` the guidance for agents |
| Confirmation (`--confirm`) | A session started in the foreground with a terminal on standard input and standard error asks in that terminal. A foreground session without a terminal fails matching tools. A session started with `--detach` holds the call of a matching tool until `session approve` answers it; the call is declined (it fails) when no `approve` is connected, when nobody answers within 5 minutes, or when the call is cancelled. Answers attached by clients are not passed to the target. A line typed before the question was shown (a `y` typed ahead for an ssh prompt, for example) is not an answer: the terminal's unread input is discarded before the question, and a line read before the question was shown is dropped |
| Socket | `$XDG_RUNTIME_DIR/backscratcher/sessions` (Linux), `backscratcher-UID/sessions` in the temporary directory (Linux without `XDG_RUNTIME_DIR`), `/tmp/backscratcher-UID/sessions` (macOS), `%LOCALAPPDATA%\backscratcher\sessions` (Windows). `BACKSCRATCHER_SESSION_DIR` overrides it. Without `BACKSCRATCHER_SESSION_DIR`, a session whose socket path in the default directory exceeds 103 bytes uses `/tmp/backscratcher-UID/sessions` (except on Windows), with its state and log files in the same directory. The choice is made per name, and `session list` looks at both directories. A path that is still too long there, or with `BACKSCRATCHER_SESSION_DIR` set, is an error. Created for the current user only; directories other users can use are rejected |

Table: Overview of backscratcher session, call and tools

The session state that `session status`, `session list`, and `session start --detach` print as JSON has the following fields.

| Field | Type | Description |
| --- | --- | --- |
| `name` | string | Session name |
| `state` | string | `connecting` (connecting to the target) or `ready` (tools can be called) |
| `pid` | integer | Process ID of the session |
| `started` | string | Start time (RFC 3339) |
| `mode` | string | `foreground` (started in the foreground) or `detached` (started with `--detach`) |
| `confirm` | string | How tools that need confirmation are handled: `terminal` (asked in the starting terminal), `approve` (a detached session; it waits for `session approve`) or `refuse` (they fail) |
| `version` | string | Version of the local `backscratcher` |
| `remote_version` | string | Version of the target `backscratcher`; omitted until `ready` |
| `command` | array | Command that connects to the target (the arguments after `--`) |
| `socket` | string | Path of the session socket |
| `log` | string | Absolute path of a detached session's `NAME.log`. Omitted for a foreground session. Read it with `session logs` |
| `clients` | integer | Number of connected clients |
| `idle_timeout` | string | Value of `--idle-timeout` (Go duration format, for example `30m0s`); omitted when not set |

Table: Session state JSON

### Verified scope and limitations

The verified scope and limitations of the items below follow. For the other items, see [Using the CLI from agents that cannot register MCP](cli-without-mcp.md#verified-scope).

| Target | Status | Method and environment |
| --- | --- | --- |
| Default name of `session start` (`BACKSCRATCHER_SESSION`); `KEY:=JSON` types, type mismatches, `@FILE`, `@-`, the mixing error and the note | Verified | Automated tests (`internal/session`, `internal/cli`). Linux (WSL2, amd64, Go 1.27.5) |
| Switching for long socket paths, the errors when the fallback is still too long or `BACKSCRATCHER_SESSION_DIR` is set, and `session list` looking at both directories | Verified | Automated tests (`internal/session`, Unix-like systems only). Linux (WSL2, amd64, Go 1.27.5) |
| `session approve`: approval, decline, the 5-minute timeout (shortened in tests), call cancellation, a second `approve`, exit status 2 without a terminal | Verified | Automated tests (`internal/session`; the pseudo-terminal comes from `internal/pty`). Linux (WSL2, amd64, Go 1.27.5) |
| Long-path switching and `session approve` in a pseudo-terminal on macOS | Unverified | None |
| Interactive `session approve` on Windows (including ConPTY) | Unverified | Only the exit status without a terminal is checked by an automated test; the pseudo-terminal test is skipped on Windows |

Table: Verified scope of the additions in client.md

- The terminal check of `session approve` keeps an agent's `call` from approving by mistake. It does not stop a program that fakes a terminal, or one that connects to the socket itself and sends the `approve` request.
- A detached session keeps the confirmation questions in its own process. When the session ends, calls that are waiting fail.
- `session approve` cannot be used with a foreground session, which asks in its own terminal.
- Windows has no switching for long socket paths.
- The type check of `KEY:=JSON` looks only at the `type` of the input schema. Other constraints (`enum` and the like) are checked by the validation against the whole input schema before the call.

`session`, `call` and `tools` print their results to standard output. Only `--mcp` and `bridge` reserve standard output for MCP messages.

