# backscratcher Client Subcommands Reference

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/client.md](../ja/client.md)) is the single source of truth (SSOT) and takes precedence if they differ.

This document defines the client-side subcommands (`bridge`, `connect`, `session`, `call`, `tools`, `profile`, `register`, `doctor`).  
For target startup options, restrictions (policy), MCP server behavior, and the audit log, see the [Reference](reference.md); for tool inputs and outputs, see the [Tools Reference](tools.md).

## Contents

- [Transfer with the local machine (bridge)](#transfer-with-the-local-machine-bridge)
- [SSH route proxy (connect)](#ssh-route-proxy-connect)
- [Use from the shell (session, call, tools)](#use-from-the-shell-session-call-tools)
- [Connection profiles (profile)](#connection-profiles-profile)
- [Generating registration commands (register)](#generating-registration-commands-register)
- [Verified scope](#verified-scope)
- [Limitations](#limitations)

## Transfer with the local machine (bridge)

`backscratcher bridge` is a client-side relay subcommand. It acts as an MCP server toward the agent, spawns the command that connects to `backscratcher` on the target, and, depending on its options, adds tools for file transfer, port forwarding, the HTTP proxy through the client, and remote-dns (`dns_status`).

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
backscratcher bridge --profile NAME [options] [-- COMMAND [ARGS...]]
```

`COMMAND` is the command that starts `backscratcher --mcp` on the target. The standard error of `COMMAND` is passed through directly to the standard error of `bridge`.

Table: Options of bridge

| Option | Value | Description |
|---|---|---|
| `--profile` | Profile name | Use the `bridge` options and `command` of the [profile](#connection-profiles-profile). The other options are added after those of the profile |
| `--transfer-allow-path` | Directory (repeatable) | Local directories that file transfers may read and write |
| `--transfer-allow-read-path` | Directory (repeatable) | Local directories that `transfer_push` may read |
| `--no-transfer` | None | Relay only, without adding the file transfer tools (`transfer_push`, `transfer_pull`) |
| `--keepalive` | Duration (default `30s`) | Sends a channel ping after this idle time. `0` disables it (it has no effect on a relay that uses no channel) |
| `--keepalive-timeout` | Duration (default `30s`) | Closes the session when no frame arrives within this time after a ping. It must be positive while `--keepalive` is enabled |
| `--compress` | `off`, `fastest`, `default` or `better` (default `default`) | Asks for compression of the channel frames at this level. `off` does not ask. The connection is made without compression when the target does not support it or refuses it ([Channel compression](#channel-compression---compress)) |
| `--proxy`, `--proxy-allow-host` | None, `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Enable the [HTTP proxy through the client](client-proxy.md) and allow destinations |
| `--remote-dns` | None | Resolve target names on the client; target also requires `--remote-dns` ([remote-dns](remote-dns.md)) |
| `--remote-dns-allow-host`, `--remote-dns-deny-host` | `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Allow and deny names resolved on the client. Deny wins. Requires `--remote-dns`. Empty lists leave resolution unrestricted |
| `--proxy-deny-host` | `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Explicit proxy denies; takes precedence over allow |
| `--proxy-deny-private` | None | Refuse proxy destinations that are loopback, link-local, private, or unspecified (`0.0.0.0/8`, `::/128`), including an address a permitted host name resolves to. Requires `--proxy`. `proxy_rules_update` cannot remove it |
| `--proxy-deny-unresolved` | None | When a CIDR deny rule or `--proxy-deny-private` is set, refuse an upstream-proxied destination whose name cannot be resolved locally. When omitted, the request is sent and the target `proxy_connect` `reason` is `unresolved: denied ranges not checked`. With no deny range it does nothing. Requires `--proxy`. Stays in force after `proxy_rules_update` |
| `--proxy-idle-timeout` | Duration (such as `30m`) | Idle timeout of the client proxy: a `CONNECT` tunnel or a plain HTTP body with no traffic for this long is closed on both ends. Default `5m`; `0` disables it. A positive value below 1 second and a negative value are errors. Requires `--proxy` ([Limits and shutdown](client-proxy.md#limits-and-shutdown)) |
| `--proxy-allow-rule-updates` | None | Expose `proxy_rules_update` for replacing session-local rules without restarting ([details](client-proxy.md#proxy_rules_update-bridge)) |
| `--forward-local`, `--forward-remote` | `[BIND:]PORT:HOST:HOSTPORT` (repeatable) | Persistent local and remote forwards ([Port forwarding](port-forward.md)) |
| `--forward-socks` | `[BIND:]PORT` (repeatable) | Persistent SOCKS5 proxy (requires `--forward-local-allow-host`) |
| `--forward-local-allow-host` | `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Destinations allowed for local forwards opened with `forward_open` and for SOCKS5 |
| `--forward-remote-allow-host` | `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Destinations allowed for remote forwards opened with `forward_open` |
| `--forward-local-deny-host` | `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Destinations denied for local forwards opened with `forward_open` and for SOCKS5; takes precedence over allow. CIDR rules also apply to persistent local forwards |
| `--forward-remote-deny-host` | `HOST[:PORT]` or `CIDR[:PORT]` (comma-separated, repeatable) | Destinations denied for remote forwards opened with `forward_open`; takes precedence over allow |
| `--forward-local-deny-private` | None | Refuse local-forward and SOCKS5 destinations that are loopback, link-local, private, or unspecified (`0.0.0.0/8`, `::/128`), including an address the target resolves, and enforce that when the target connects |
| `--reconnect` | None | When the connection to the target is lost after it was established (`COMMAND` exits, the channel closes, or the keepalive times out), start `COMMAND` again and restore the state ([Reconnect](#reconnect---reconnect)). Without it, a loss ends with exit code 4 |
| `--reconnect-timeout` | Duration (default `5m`) | Exit with code 4 when the connection is not back this long after the first loss. Positive values only. Requires `--reconnect` |
| `--log-file` | Path | Base path of the [local audit log](#local-audit-log). Default: `~/.local/state/backscratcher/bridge-audit.log` on Linux (under `XDG_STATE_HOME` when it is set), `~/Library/Logs/backscratcher/bridge-audit.log` on macOS, `%LOCALAPPDATA%\backscratcher\bridge-audit.log` on Windows |
| `--log-max-bytes` | Bytes (default `52428800`) | Size at which a day's local audit log file rotates; `0` means no limit. Same meaning as the target's `--log-max-bytes` |
| `--no-log` | None | Do not write the local audit log |

### Relay

- When the target and the bridge have different versions, the bridge prints `backscratcher: version mismatch: bridge <version>, target <version>; update both to the same release` on standard error, appends it to `instructions` in the `initialize` response, and keeps relaying ([Updating in the Operations Guide](operations.md#updating)).
- Target tools and resources are published with the same names, descriptions, and schemas, and tool calls, progress notifications (`progressToken`), cancellation notifications, log notifications, and confirmation requests (`--confirm`) are relayed transparently.
- Depending on the capabilities in the target's initialize result, the following MCP features are relayed too.
    - Prompts (`prompts`): the `prompts/list` list at connection time is published with the same names and arguments, and `prompts/get` is sent to the target.
    - Resource Templates: the `resources/templates/list` list (`backscratcher://file/{path}`) is published, and `resources/read` of a URI that matches a template is sent to the target.
    - Completions (`completions`): `completion/complete` is sent to the target.
    - Logging (`logging`): after connecting and after each reconnect, `bridge` sends `logging/setLevel` (`info`) to the target. The target's `notifications/message` goes to every local session, and each session filters it by the level its client set with `logging/setLevel` (a session without a level gets none). For the events and levels the target reports, see [Log notifications in the Reference](reference.md#log-notifications).
- `instructions` in the `initialize` response combines the target's guidance with instructions for the enabled `bridge` tools (file transfer, the HTTP proxy through the client, port forwarding, and remote-dns).
- `bridge` connects to the target with the client name `backscratcher-bridge`.
- `fs_read` with `content_encoding: base64` is subject to `--redact` and `--max-output` whichever way the call arrived (directly, through `bridge`, or through `session`). Transfer bytes do not pass through `fs_read`, so `--redact` and `--max-output` do not apply to them.
- When the target session disconnects and `--reconnect` is not set, `bridge` also exits.
- `tools/list` tells the configuration apart. With `transfer_push` and `transfer_pull`, the session goes through `bridge` with transfer enabled. Without them but with `bridge` tools such as `proxy_status`, it is `bridge --no-transfer`. With neither, the connection is direct or a `bridge` without those tools.
- Unless `--no-transfer` is set, `bridge` negotiates `internal/channel` (protocol v3 raw binary framing) whether or not a proxy, a port forward, or remote-dns is enabled.
    - The feature name is `file_transfer` and the stream kind is `transfer` (up to 16 concurrent transfer streams; out of the 64-stream session total, 8 slots are reserved exclusively for `remote-dns`, leaving up to 56 slots for non-DNS kinds combined).
    - One stream carries one operation (`manifest`, `push`, `pull`, `stat`, `mkdir`, `symlink`, or `remove`). File bytes are raw chunks of 256 KiB. The transfer does not call the MCP tools `fs_read`, `fs_write`, or `fs_manifest`.
    - Older targets using protocol v2 or earlier are rejected at startup with an update error. If the target does not offer `file_transfer` (`--tools` disables `fs_manifest` or `fs_read`), startup stops and does not fall back to the MCP file tools. Enable both tools on the target (`--tools`), or pass `--no-transfer`. A warning that only the version strings differ does not stop the relay.
    - A direct MCP connection without `bridge`, or a `--no-transfer` relay without proxy, forwarding, or remote-dns, stays plain JSON-RPC and uses neither `transfer` streams nor keepalive.
- Sessions that negotiate a channel enable channel-layer keepalive by default (`--keepalive 30s`, `--keepalive-timeout 30s`). After `--keepalive` of inactivity, `bridge` sends a `PING` frame and closes the session as half-open if neither a `PONG` nor any other frame arrives within `--keepalive-timeout` (`--keepalive 0` disables keepalive).
- On the target, each operation is checked against the tool it stands for (`manifest` as `fs_manifest`, `pull` as `fs_read`, `stat` as `fs_stat`, `push` as `fs_write`, `mkdir` as `fs_mkdir`, `symlink` as `fs_symlink`, `remove` as `fs_remove`). A read-only target (no `--allow-write`, the default) refuses the write operations with the error `the target is read-only (started without --allow-write), so transfers cannot <op>`. When `--confirm` applies to one of those tools, the operation is refused, because the target cannot ask the user for confirmation during a transfer. `--allow-path` still applies.

### transfer_push

Transfers a local file or directory to the target.

Table: Arguments of transfer_push

| Argument | Type | Required | Description |
|---|---|---|---|
| `local_path` | string | Yes | Local path (relative paths are resolved against the working directory of `bridge`) |
| `remote_path` | string | Yes | Target path (for a single file, an existing directory or a trailing `/` places the file inside that directory under its original name) |
| `overwrite` | boolean | | Replace files and symbolic links that differ from the source |
| `exclude` | string[] | | Globs of file, directory and symbolic link names to exclude (for example `[".git", "node_modules", "*.pyc"]`) |
| `dry_run` | boolean | | Preview file and link transfers and the number of directories to create without changing the destination |
| `delete` | boolean | | In a directory transfer, delete destination files, directories and symbolic links that the source does not have (see [Deleting entries only at the destination](#deleting-entries-only-at-the-destination)). Ignored for a single file |
| `parallel` | integer | | Number of concurrent file transfers (1 to 16; `4` when omitted) |

Before anything is sent, the bytes the push is expected to write are compared with the free space at the destination. If the bytes do not fit, the call fails without writing anything (not checked with `dry_run`).

- The expected bytes are the total of the files missing on the target or differing in size, plus the largest existing file of the same size.
- The free space is that of the file system holding the destination or its nearest existing parent, taken from `available_bytes` of the transfer `stat` operation (the same field as `fs_stat`). A target that does not report free space is not checked.

When `local_path` or `remote_path` is a symbolic link (or, on Windows, a junction) to a directory, only that path itself is followed and the directory it points to is transferred. Symbolic links below it are not followed. A single file sent to a `remote_path` that links to a directory is placed inside that directory under its own name.

Both `transfer_push` and `transfer_pull` preserve the modification times of transferred files to the precision supported by the destination file system. Directory modification times are not preserved. Files reported as `unchanged` or `exists` keep their existing modification times. A `dry_run` leaves the destination untouched.

A directory transfer creates every directory at the destination that `exclude` does not skip, including directories that hold only excluded files and directories that hold only symbolic links.

- A directory with a file to transfer below it (at any depth) is created by writing the file (`make_dirs` in step 3 of the steps for each file, later in this section).
- A directory without a file to transfer below it is created with the transfer `mkdir` operation before the files are transferred, if the target does not have it. When the source root holds no regular file, the destination root is created too. Whether the target has a directory is decided from `dirs` of the destination listing and from the parent directories of its files.
- The mode of created directories follows the target's umask. Directory modification times are not preserved.
- A directory that cannot be created (a file with the same name exists, the path is outside the allowed paths, and so on) is reported as an `error` entry with its path in `files` and counted in `failed`. The other directories and the files are still transferred.
- With `dry_run`, no directory is created, and `dirs` reports the number that would be created.
- Files, directories and links that exist only at the destination are deleted only with `delete`.

During directory transfers, `transfer_push` and `transfer_pull` apply these rules to symbolic links that `exclude` does not skip.

- Both tools recreate relative links that stay inside the source root, even if the target is missing. After all files have transferred, `transfer_push` creates the links with the transfer `symlink` operation on the remote host and `transfer_pull` creates them locally. Neither tool follows links to copy their contents, even for directory links.
- Links are created after the files so that no file write goes through a link just created. In addition, on Windows a link to a directory gets its kind while its target exists.
- A target starting with `/` or `\` or containing a drive prefix produces `skipped` with `link target is absolute` in `error`. If resolving `.` and `..` relative to the link's parent would leave the source root, the result is `skipped` with `link target is outside the source root`. This check works on the text only, without looking at the file system, because the target may not exist yet and may be on the other host.
- `transfer_pull` checks the link paths and link text that the remote host returns locally, with the same rules. A link path outside the destination or denied by `--transfer-allow-path` gets an `error` entry.
- An existing link with identical text after converting path separators to `/` is `unchanged`. Replacing a link with a different link, a file with a link, or a link with a file requires `overwrite: true`. Otherwise the result is `exists`. A link cannot replace a directory. The result is `error` regardless of `overwrite`.
- A created link is `sent`, or `would-send` in a `dry_run` preview. If creation fails, for example because a write rule denies access, the link gets an `error` entry and counts toward `failed`. Other transfers continue.
- When the destination runs Windows, the user on the remote host (`transfer_push`) or local machine (`transfer_pull`) needs administrator privileges or Windows Developer Mode enabled there. Without either, link creation returns `error`.

Each file is transferred as follows:

1. The SHA-256 of any existing target file is checked with the transfer `manifest` operation; if it matches, the file is skipped (`unchanged`), and if it differs while `overwrite` is `false`, the file is skipped (`exists`). The target drops entries that match `exclude` before it walks or hashes them. `bridge` applies the same exclusion locally.
2. The same listing shows whether the partial file `<destination>.backscratcher-part` exists on the target (a single-file transfer lists that partial file on its own). When the partial file is not empty, is not larger than the local file, and the SHA-256 the target computed matches the SHA-256 of the same length at the start of the local file, sending continues from that position (resume). When the prefix does not match, or there is no partial file, or it is empty or larger than the local file, the file is sent from the start. When a nonempty partial file matches the whole local file, no content is sent again.
3. One `push` stream sends raw chunks of 256 KiB to `<destination>.backscratcher-part`. The modification time is `mod_time` on the request (RFC 3339); the target sets it after verification. When the local machine is not Windows, the file's permission bits (the 9 `rwx` bits) are `mode` on the request. A target other than Windows sets them on the partial file, or `0644` when there is no `mode`; a Windows target ignores them. Parent directories are created by `make_dirs` on the request; their mode follows the target's umask, not the local directories.
4. The target verifies the SHA-256 of the whole partial file against the value on the request and, when they match, renames it to the final path. A resumed file is also verified as a whole.

When a transfer fails because the call is cancelled or the session with the target is lost (the channel or `ssh` ends), the partial file is kept, and the next transfer of the same file continues it in step 2. Other failures (write or read errors, a verification mismatch, a failed rename) remove the partial file.

Table: Output of transfer_push and transfer_pull

| Output | Type | Description |
|---|---|---|
| `source`, `destination` | string | Source and destination paths |
| `transferred`, `unchanged`, `failed` | integer | Files and links transferred (or planned when `dry_run` is set), unchanged, and failed (`exists` + `error`, including directories that could not be created) |
| `bytes` | integer | Total bytes transferred |
| `dirs` | integer | Directories without a file to transfer below them that this call created (or would create with `dry_run`). Directories that already existed and directories created as parents of files are not counted. Returned also when 0 |
| `deleted` | integer | Entries deleted by `delete` (or that would be deleted with `dry_run`). Present even when 0 |
| `files` | object[] | File and link results (`path`, `bytes`, `link_target`, `result` [`sent`/`unchanged`/`exists`/`would-send`/`deleted`/`would-delete`/`skipped`/`error`], `error`, `resumed_bytes`). A directory that could not be created is included as an `error` entry with its path (`.` for the destination root) |
| `truncated` | boolean | `true` when entries were omitted from `files` (omitted when `false`) |
| `files[].link_target` | string | Link text with `/` separators, present only for symbolic links. Each link has `bytes` set to 0 |
| `files[].resumed_bytes` | integer | Bytes not transferred again because the transfer continued a partial file (only when it continued one; omitted when the file was transferred from the start) |
| `duration_ms` | integer | Elapsed time (milliseconds) |

When `files` has more than 500 entries, every `unchanged` entry is omitted, then `sent` and `would-send` entries from the end, and `truncated: true` is set. `exists`, `error`, `skipped`, `deleted` and `would-delete` entries stay; when they alone exceed 500, the entries after the 500th are omitted.

When `truncated` is `true`, `files` is partial. `transferred`, `unchanged`, `failed`, `deleted`, and `bytes` still count every entry, including omitted ones. To check a large `delete`, preview again with `dry_run` in ranges split with `exclude`.

#### Deleting entries only at the destination

With `delete: true`, a directory transfer deletes, after every file and link has been transferred, the entries below the destination root that meet all of these conditions:

- The entry is a file, a directory or a symbolic link. Special entries such as FIFOs, sockets, devices and Windows junctions are not deleted.
- The source has no entry at the same path. Source entries reported as `skipped` (links that are absolute or point outside the root, special files) and, for `transfer_pull`, the entries in `others` of the target listing (FIFOs, sockets, devices and Windows junctions; see the output of [`fs_manifest`](tools.md#fs_manifest)) count as present.
- The entry is not below the path of a source entry that is not a directory (a file, a link, a `skipped` entry or an `others` entry). For example, when the source `www/shared` is a `skipped` link and the destination `www/shared` is a directory, nothing below it is deleted.
- No element of the path matches `exclude`.
- The entry is not a partial file (ending in `.backscratcher-part`).

When the path of a destination entry differs from the path of a source entry only in letter case (Unicode simple case folding) and Unicode normalization (both compared in NFC), the entry is not deleted, and `files` gets a row with that `path`, `result` `skipped` and the reason in `error`. Nothing below it is deleted either. On a file system that ignores case or normalization (Windows NTFS, macOS APFS), both paths name the same entry. The rule is the same on every OS.

Entries are deleted one at a time, deepest first, without recursion. A symbolic link is deleted itself, not its target. A directory that holds an entry to keep is kept and gets no row. Directories that match `exclude` are not walked.

`transfer_pull` deletes locally. It checks each entry itself (the resolved directory that holds the link, and its name; not where the link points) against `--transfer-allow-path` for writing and reports entries that fail as `error`. When the destination root is a link to a directory (or, on Windows, a junction), the directory it points to is examined.

`transfer_push` deletes with the transfer `remove` operation on the target. When the target runs with `--allow-path`, `remove` checks the directory that holds the link and the link name against it. Only the location of the link decides, not where it points. A link placed inside the allowed directories can be deleted even when it points outside. A link placed outside them cannot be deleted; its row is `error` and counts toward `failed`.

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

The bridge checks each file, directory and link path returned by the remote host locally. It rejects absolute paths and paths that use `..` to leave the destination with an `error` entry. It also checks write access under `--transfer-allow-path` for each path and reports `error` if an existing link would lead outside the allowed directories. When a file replaces an entry, or a link is created or replaced, the check is on the entry itself (the resolved directory that holds it, and its name). Only the location of the link decides, not where the replaced link points. A link placed inside the allowed directories is replaced as a link only, even when it points outside. A link placed outside them cannot be changed, even when it points inside.

### Local audit log

`bridge` and `session` record the operations they handle on this machine as JSON Lines. `session` records them both in the foreground (started without `--detach`) and with `--detach`. Recording is on by default (`--no-log` turns it off). The format, the daily switch, the retention of the last 5 days, and the size limit of `--log-max-bytes` are the same as in the target's audit log ([Managing the audit log](operations.md#managing-the-audit-log)). Files are created readable only by their owner. When the default location cannot be opened, a warning goes to standard error and recording is off; when the location given with `--log-file` cannot be opened, startup fails.

Table: Local audit log

| Item | Content |
| --- | --- |
| Recorded operations | `connect`, `disconnect`, `reconnect` (start, end, loss and reconnection of the connection), `transfer_push`, `transfer_pull` (including the `delete` argument), `forward_open`, `forward_close` (including the start and end of persistent forwards), `forward_relisten` (a forward that could not listen on the target again after a reconnect), `proxy_rules_update`, `remote_dns_start`, `remote_dns_stop`, `confirm` (answers of `session approve` and of the foreground prompt) |
| Fields of a record | `time`, `session_id`, `pid`, `session` (session name; empty for `bridge`), `target` (a summary of `COMMAND`: the words that are not options, that is the host names of the hops and the path on the target; `ssh` options and their values are left out), `operation`, `call_id`, `args`, `result` (a summary), `is_error` and `error` (success or failure with the reason), `duration_ms` |
| Masked values | Strings in the arguments, the result and the error are masked by the same rules as the target's `--redact` (private keys, tokens, `password=` pairs and the like). The local log always applies them |

- Tool calls that are only relayed to the target are not recorded here; the target's audit log has them. The two logs have different roles.
- A failed write does not fail the operation. The warning on standard error is limited to one per minute, and nothing is written to standard output (the MCP channel).

### Reconnect (--reconnect)

With `--reconnect`, when the connection to the target is lost after it was established (`COMMAND` exits, the channel closes, or `--keepalive-timeout` expires), `COMMAND` is started again. A failure of the first connection is not retried; `bridge` and `session start` just fail. The wait starts at 1 second and doubles up to 30 seconds; when `--reconnect-timeout` (default `5m`) has passed since the first loss, `bridge` exits with code 4.

- Tool calls, `resources/read`, `prompts/get` and `completion/complete` made during the reconnect fail at once with an error that contains `target disconnected; reconnecting`. `tools/list`, `resources/list`, `resources/templates/list` and `prompts/list` return the lists from before the loss.
- After the reconnect, the state is restored in this order.

Table: State re-applied after a reconnect

| Order | State | Re-applied by |
| --- | --- | --- |
| 1 | Version and tool list | Compared with those before the loss. When they differ, the reconnect fails (exit code 4) |
| 2 | remote-dns | The channel is negotiated again, which sends the target's settings again |
| 3 | Proxy | The proxy rules (including those after `proxy_rules_update`) are kept on this machine and used on the new channel |
| 4 | Port forwards | Local listeners stay bound; forwards that listen on the target (including those made with `forward_open`) listen again on the same port. One that cannot is recorded and skipped |
| 5 | `env_init` | The last successful `env_init` call is made again with the same arguments. Not made after `env_clear`. A failure does not stop the reconnect |

- The version is checked after the channel negotiation and `initialize`. remote-dns, the proxy and the port forwards are restored within the channel negotiation, then the file-transfer path and `env_init`.
- Jobs that ran on the target (started with `job_start`) do not return. When a job is not found by `job_list`, `job_read` and the like after a reconnect, the error text says that the job may have ended because the connection was lost. Session environment other than `env_init` does not return either.
- The start, success and failure of a reconnect are recorded on standard error (`session logs` for a detached session), in the local audit log, and sent to the MCP client as a `notifications/message` warning (when the client has set the level it receives with `logging/setLevel`).
- `state` in `session status` is `reconnecting` during a reconnect.
- A reconnect starts `COMMAND` without a terminal. On a route that asks for a password, it reconnects only when the password was saved with `backscratcher ssh-pass`; it does not wait for input at a terminal.

### Channel compression (--compress)

The channel between `bridge` and the target `backscratcher` can compress frame payloads with zstd. It is separate from SSH compression (`ssh -C`): `bridge` asks for it and the target follows when it supports it. It is on by default when both ends support it.

- The payloads of `MCP`, `MCP_PART` and `DATA` frames are compressed, each frame on its own (no context is shared between frames). A payload under 256 bytes, and a payload that does not get smaller, is sent as it is.
- `--compress off|fastest|default|better` selects the level (default `default`). `off` does not ask for compression. The target uses the level that `bridge` asked for in the direction it sends, too. An unknown value stops startup with an error (`--compress must be off, fastest, default or better`). A profile's `bridge` can hold it as `"--compress", "off"`. When both the profile and the command line set it, the value of the command line is used ([Connection profiles](#connection-profiles-profile)).
- The target refuses compression when its start command has `--no-compress` ([target options](reference.md#options)).
- A pair where one end is an older version connects without compression, and the bytes on the wire do not change. `bridge` recognizes an older target by a `HELLO` without `compression`.
- After each channel negotiation (including each reconnect with `--reconnect`), `bridge` writes one line to standard error.
    - In use: `backscratcher: channel compression: zstd (level default)`
    - Not in use: `backscratcher: channel compression: off (<reason>)`. The reason is one of `--compress off`, `the target does not support compression (older backscratcher)`, `the target refuses compression (--no-compress)` and `no common method`.
- The `compression` object in the JSON of `session status` shows the state and the bytes sent and received ([Session state JSON](#session-state-json)).
- The in-flight limit, the fair share between MCP and data, and the write stall watch count wire bytes (after compression). The flow-control window of each stream counts decompressed bytes. The decompressed size is limited to 32 KiB for `DATA` and `MCP_PART` and 64 MiB for `MCP`; a payload over it, and a payload that cannot be decompressed, is a protocol violation and closes the connection. For the protocol, see the [development guide](development.md#multiplexed-channel-proxy-port-forwarding-and-remote-dns-architecture).

#### When to use which

The figures for speed and size come from the [measurements](#measurements).

- Keep the default `default` on a slow link (a VPN, a mobile link, multi-hop SSH) that carries text (logs, source, configuration, JSON). The wire bytes go down to about a quarter.
- Use `--compress off` when:
    - The link is fast and the speed of one stream is above the compression speed (about 78 MiB/s with `default`, about 95 MiB/s with `fastest`), for example the same LAN or a virtual machine on the same host. Compression then caps the transfer speed; even `fastest` can be slower.
    - The data is already compressed (images, video, archives, encrypted files). The wire bytes do not change and only CPU time is added.
    - SSH compression (`ssh -C`, `Compression yes`) is on. The data would be compressed twice with no gain.
- When the target has little CPU, add `--no-compress` to the target's start command. The target does both the decompression and the compression.
- The difference between `fastest` and `default` is small, so the default is enough. Use `better` only on a slow link that carries a lot of text, because it is slower on a fast link.

#### Measurements

Environment: Linux (WSL2, kernel 6.18.58.1-microsoft-standard-WSL2), amd64, Intel Xeon Gold 6254 (3.10 GHz, 72 logical cores), Go 1.27.5, the in-process measurement of `internal/channel` (`TestCompressionOnLinks`). The slow link is writes limited to 1 MiB/s (4 MiB of data); the fast link is writes without a limit (32 MiB of data). Each combination was measured once. The time runs until the last byte arrives, for one stream or one flow of MCP messages. The text is log-line text (a timestamp, a host name and varying numbers); the MCP JSON puts it in the `result` string of messages of about 32 KiB each. How much data shrinks depends on its content.

Table: Wire bytes and time by compression level (in process)

| Load | Link | Level | Wire bytes | Time (ms) |
| --- | --- | --- | --- | --- |
| MCP JSON text | slow (1 MiB/s) | `off` | 4,196,764 | 4,138 |
| MCP JSON text | slow (1 MiB/s) | `fastest` | 998,908 | 1,062 |
| MCP JSON text | slow (1 MiB/s) | `default` | 1,003,442 | 1,097 |
| MCP JSON text | slow (1 MiB/s) | `better` | 976,697 | 1,126 |
| Text file (`transfer`) | slow (1 MiB/s) | `off` | 4,196,403 | 4,147 |
| Text file (`transfer`) | slow (1 MiB/s) | `fastest` | 998,395 | 1,117 |
| Text file (`transfer`) | slow (1 MiB/s) | `default` | 1,002,083 | 1,141 |
| Text file (`transfer`) | slow (1 MiB/s) | `better` | 974,491 | 1,192 |
| Random data (does not shrink) | slow (1 MiB/s) | `off` | 4,196,403 | 4,143 |
| Random data (does not shrink) | slow (1 MiB/s) | `fastest` | 4,196,403 | 4,151 |
| Random data (does not shrink) | slow (1 MiB/s) | `default` | 4,196,403 | 4,151 |
| Random data (does not shrink) | slow (1 MiB/s) | `better` | 4,196,403 | 4,192 |
| MCP JSON text | fast (no limit) | `off` | 33,574,095 | 252 |
| MCP JSON text | fast (no limit) | `fastest` | 7,991,055 | 505 |
| MCP JSON text | fast (no limit) | `default` | 8,027,370 | 601 |
| MCP JSON text | fast (no limit) | `better` | 7,813,125 | 939 |
| Text file (`transfer`) | fast (no limit) | `off` | 33,570,867 | 27 |
| Text file (`transfer`) | fast (no limit) | `fastest` | 7,986,787 | 337 |
| Text file (`transfer`) | fast (no limit) | `default` | 8,016,307 | 409 |
| Text file (`transfer`) | fast (no limit) | `better` | 7,795,571 | 578 |
| Random data (does not shrink) | fast (no limit) | `off` | 33,570,867 | 23 |
| Random data (does not shrink) | fast (no limit) | `fastest` | 33,570,867 | 69 |
| Random data (does not shrink) | fast (no limit) | `default` | 33,570,867 | 79 |
| Random data (does not shrink) | fast (no limit) | `better` | 33,570,867 | 133 |

- Text goes down to about 24% of the wire bytes at every level. On the slow link the time drops to about a quarter; the levels differ by about 10% in time and about 3% in wire bytes.
- Random data does not shrink, so frames are sent uncompressed and the wire bytes do not change. Only the CPU time of trying to compress is added (about 1% of the time on the slow link).
- On a link without a limit (an in-memory connection), the CPU time of compression is the slowness. The text transfer of one stream is over 1 GiB/s with `off`, about 95 MiB/s with `fastest`, about 78 MiB/s with `default` and about 55 MiB/s with `better`.
- The cost of compressing one frame (`TestCompressionThreshold`, `default`) shows that a frame of log-line text does not shrink at 256 bytes (it becomes 271 bytes), shrinks by about 30% at 384 bytes and by about half at 1,024 bytes. Repetitive JSON shrinks from 192 bytes. Compression takes 1.5 to 5 microseconds and decompression 0.2 to 2 microseconds. The threshold is 256 bytes in light of these results.

The measurement through the sshd of a container (`scripts/measure-forward-share.sh`). Environment: the same development machine (amd64, Podman, OpenSSH 9.9p1 in an Oracle Linux 10 container), a `ProxyCommand` relay that limits both directions to 1 MiB/s, and a `transfer_push` of a 16 MiB random file (`parallel` 4) run together with a port forward in the same direction (log-line text). `link` is the bytes the relay passed from this machine to the container; `fwdbytes` is the bytes of text the receiver got (before compression).

Table: Measurement through sshd (1 MiB/s)

| `--compress` | `link` (bytes) | `fwdbytes` (bytes) | Transfer time (s) | `sent_bytes` and `sent_wire_bytes` of `session status` |
| --- | --- | --- | --- | --- |
| `off` | 40,431,616 | 23,663,616 | 37.7 | 45,407,544 and 45,407,544 |
| `default` | 22,921,216 | 27,524,096 | 21.0 | 64,194,872 and 27,500,017 |

The random file does not shrink, so with `default` more text passes in the same time and the transfer of the random file ends sooner (37.7 s down to 21.0 s).

With an unlimited relay (rate `0`, a 64 MiB random file and a text port forward), `link` was 459,355,088 bytes (1.0 s) with `off` and 108,267,420 bytes (0.6 s) with `default`. The relay is a Python `ProxyCommand`, so the limit of the unlimited case is the speed of the relay.

### Client HTTP proxy, port forwarding, and name resolution

When the corresponding options are enabled on both `bridge` and the target, `bridge` multiplexes HTTP/HTTPS proxy traffic, TCP / SOCKS5 port forwarding, and client-side name resolution over the existing SSH session's standard I/O channel. For the options, tools, and limits, see these documents.

- **Client HTTP proxy**: [HTTP proxy through the client](client-proxy.md)
- **Port forwarding** (local forwards, remote forwards, SOCKS5): [Port forwarding over SSH stdio](port-forward.md)
- **Client-side name resolution (`remote-dns`)**: [Client-side name resolution (remote-dns)](remote-dns.md)

## SSH route proxy (connect)

`backscratcher connect` is a subcommand for `ssh` `ProxyCommand` that relays the SSH connection itself through an authenticated HTTP proxy (the SSH route proxy). It uses the same executable on the local machine as `bridge`, and within HTTP proxy features it is compatible with the arguments and environment variables of the Git for Windows `connect` command.

```text
backscratcher connect [-d] [-w SECONDS] [--password-file PATH] -H [http://][USER@]PROXY[:PORT] HOST PORT
```

Table: Arguments of backscratcher connect

| Argument | Description |
| --- | --- |
| `-H` | SSH route proxy. Required. Default port 80 |
| `-w` | Limit from connecting until the `CONNECT` response. Default 30 seconds, `0` for no limit |
| `--password-file` | Password file ([SSH route proxy](ssh-proxy.md)) |
| `-d` | Diagnostics |
| `-V` | Prints the version to standard output |
| `-h`, `--help`, or `help` as the first argument | Prints the help to standard output |

Table: Summary of backscratcher connect

| Item | Description |
| --- | --- |
| Environment variables | User name: `HTTP_PROXY_USER`, `CONNECT_USER`. Password: `HTTP_PROXY_PASSWORD`, `CONNECT_PASSWORD`. `HTTP_PROXY` is not read |
| Authentication | When a user name is given, Basic authentication is included from the first request. A 407 response fails without retrying |
| Exit code | 0 when relaying ends, 1 on failure (prints the reason on a single line to standard error), 2 on wrong arguments (prints a one-line error and a short usage to standard error), 5 when Ctrl+C stops the password prompt |

See [SSH route proxy](ssh-proxy.md) for Host blocks, credentials and password file permissions, the mapping from Tera Term settings, and the verified scope.

## Use from the shell (session, call, tools)

These subcommands let agents that cannot register MCP servers use the target's tools through shell commands. `session start` keeps the same relay as `bridge` running on the local machine and serves MCP on a Unix domain socket; `call` and `tools` connect to the session through the socket each time they run. See [Using backscratcher from agents without MCP](cli-without-mcp.md) for procedures, tools that need confirmation, and the verified scope.

```text
backscratcher session start [--session NAME] [--detach] [--connect-timeout DURATION] [--idle-timeout DURATION] [--verbose] [bridge-options] -- COMMAND...
backscratcher session status [--session NAME]
backscratcher session stop [--session NAME]
backscratcher session list
backscratcher session logs [--session NAME] [--previous] [--tail N] [--follow]
backscratcher session approve [--session NAME]
backscratcher call TOOL [--session NAME]... [--json FILE] [--quiet] [--json-errors] [--pretty] [--field KEY] [KEY=VALUE | KEY:=JSON ...]
backscratcher tools [--session NAME] [--schema] [--instructions] [TOOL ...]
```

Table: Overview of backscratcher session, call and tools

| Command | Description |
| --- | --- |
| `session start` | Starts a session ([Starting a session](#starting-a-session-session-start)) |
| `session status`, `stop`, `list` | Print the state of a session, end a session, and list the running sessions ([State and end of a session](#state-and-end-of-a-session-session-status-stop-list)) |
| `session approve` | Answers the confirmation questions of a detached session in a terminal ([Answering confirmations](#answering-confirmations-session-approve)) |
| `session logs` | Prints the log of a detached session ([Printing the log](#printing-the-log-session-logs)) |
| `call` | Calls a tool ([Calling tools](#calling-tools-call)) |
| `tools` | Prints one line per tool with its name and the first sentence of its description. `--schema` prints full descriptions and input schemas as JSON, `--instructions` the guidance for agents |

In every command, `--session` defaults to the environment variable `BACKSCRATCHER_SESSION`, then `default`.

### Starting a session (session start)

`session start` accepts all `bridge` options. It also has the following options.

Table: Options of session start

| Option | Description |
| --- | --- |
| `--session` | Session name: 1 to 32 letters, digits, `.`, `_` or `-` |
| `--detach` | Starts in the background and prints the state as JSON once connected; on failure prints the log to standard error and exits with code 1 |
| `--idle-timeout` | End when no MCP client has been connected for this long. By default the session does not end |
| `--connect-timeout` | Limit for connecting to the target. Default `60s`, `0` for no limit |
| `--verbose` | Record the use, refetching and dropping of the kept `tools/list` result in the session log ([Kept tool list](cli-without-mcp.md#kept-tool-list)) |

`call` and `tools` on a session that is still connecting to the target fail at once with exit code 4. `stop` also ends such a session.

Without `--detach`, the session runs in the foreground. The output of a session detached with `--detach` is written to `NAME.log`. Starting the same name again renames the existing `NAME.log` to `NAME.log.1` and creates a new log. An older `NAME.log.1` is replaced. If the rename fails, `NAME.log` is truncated and the session still starts.

### State and end of a session (session status, stop, list)

- `status` prints the state as one line of JSON and `list` one line per running session ([Session state JSON](#session-state-json)).
- `stop` asks the session to end and waits until it has.
- Without the session, `status` and `stop` exit with code 4. When `NAME.log` exists, the error message then ends with `backscratcher session logs --session NAME`.

### Answering confirmations (session approve)

`session approve` answers the confirmation questions of a detached session in a terminal. It connects to the session socket (control request `approve`), receives the questions, asks `y` / `n` with the same display as a foreground session and returns the answers.

- It runs only when standard input and standard output are terminals, and otherwise exits with code 2.
- A question that arrived before it connected is shown when it connects. A question whose call is cancelled is withdrawn from the display.
- Only one `approve` runs at a time; a second one exits with code 1.
- For a foreground session (one started without `--detach`), it exits with code 1.
- When there is no such session or the connection is lost, it exits with code 4.
- Ctrl+C ends it with code 0.

### Printing the log (session logs)

`session logs` prints a detached session's `NAME.log` to standard output, exactly as it was written. The session does not have to be running. When there is no such log, it prints `no log of session "NAME"` (`no previous log of session "NAME"` with `--previous`) to standard error and exits with code 1.

Table: Options of session logs

| Option | Description |
| --- | --- |
| `--previous` | Prints the previous log, `NAME.log.1` |
| `--tail N` | Prints only the last `N` lines (0 or more; a last line without a newline counts as a line) |
| `--follow` | Keeps printing appended output and, when the session ends, prints the rest and exits with code 0. It exits with code 0 at once for a session that is not running, and with code 5 when interrupted. With `--previous` it is a usage error (exit code 2) |

### Calling tools (call)

Put `TOOL` right after `call`. Giving `--session` more than once calls a read-only tool in several sessions (for the exit codes and other details, see [Calling in several sessions](cli-without-mcp.md#calling-in-several-sessions)). Pass the arguments in the following forms. For the details of each form, see [Calling tools](cli-without-mcp.md#calling-tools).

Table: Forms of the arguments of call

| Form | Description |
| --- | --- |
| `KEY=VALUE` | Converted to the type in the input schema. Repeat it for the elements of a string array. A value starting with `[` that reads as a JSON array of strings is still one element, with a note on standard error pointing to `KEY:=` |
| `KEY=@FILE` | The contents of a file. UTF-8 text only |
| `KEY=@-` | The contents of standard input. One key only |
| `KEY:=JSON` | Parsed as JSON and checked against the schema type: array, object, number, integer, boolean or string. `KEY:=@FILE` and `KEY:=@-` are also supported. A mismatch is a usage error naming the key and expected type |
| `--json FILE` | All the arguments as JSON. `-` for standard input |

Mixing `KEY=VALUE` and `KEY:=JSON` for one key, or repeating `KEY:=`, is a usage error.

`call` prints the tool's JSON result as one line to standard output and progress to standard error. `--pretty` prints indented JSON, and `--field KEY` only the value of a top-level key. An interrupt cancels the call on the target.

Table: Exit codes of call

| Exit code | Description |
| --- | --- |
| 0 | Success |
| 1 | Tool error. Includes a result without the key of `--field` and a text-only result with `--field` |
| 2 | Wrong usage. Includes unknown tools and arguments that do not fit the input schema. The tool is not called |
| 4 | No session, or the connection was lost |
| 5 | Interrupted |

### Handling tools that need confirmation (--confirm)

How a session handles the tools that need confirmation by the target's `--confirm` depends on how the session was started.

Table: Confirmation by how the session was started

| Start | Handling |
| --- | --- |
| In the foreground, with a terminal on standard input and standard error | Asks in that terminal |
| In the foreground, when standard input or standard error is not a terminal | Matching tools fail |
| Detached with `--detach` | Holds the call of a matching tool until `session approve` answers it |

- A session detached with `--detach` declines the call (it fails) when nobody answers within 5 minutes (including when no `approve` connects within that time), or when the call is cancelled.
- Answers attached by MCP clients are not passed to the target.
- A line typed before the question was shown (a `y` typed ahead for an ssh prompt, for example) is not an answer. The terminal's unread input is discarded before the question, and a line read before the question was shown is discarded too.

### Socket location

Table: Default location of the socket

| OS | Directory |
| --- | --- |
| Linux | `$XDG_RUNTIME_DIR/backscratcher/sessions`. Without `XDG_RUNTIME_DIR`, `backscratcher-UID/sessions` in the temporary directory |
| macOS | `/tmp/backscratcher-UID/sessions`. With `XDG_RUNTIME_DIR`, the same as on Linux |
| Windows | `%LOCALAPPDATA%\backscratcher\sessions` |

`BACKSCRATCHER_SESSION_DIR` changes the location. The directory is created for the current user only, and directories other users can use are rejected.

A socket path can have up to 103 bytes. Without `BACKSCRATCHER_SESSION_DIR`, a session whose path in the default directory is longer uses `/tmp/backscratcher-UID/sessions` (except on Windows). Its state and log files are in the same directory. The choice is made per name, and `session list` looks at both directories. A path that is still too long there, or too long in the directory given with `BACKSCRATCHER_SESSION_DIR`, is an error.

### Session state JSON

The session state that `session status`, `session list`, and `session start --detach` print as JSON has the following fields.

Table: Session state JSON

| Field | Type | Description |
| --- | --- | --- |
| `name` | string | Session name |
| `state` | string | `connecting` (connecting to the target), `ready` (tools can be called), or `reconnecting` (the connection is being restored with `--reconnect`) |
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
| `compression` | object | State of [channel compression](#channel-compression---compress); omitted until `ready`. The next table lists its fields |

Table: Fields of compression

| Field | Description |
| --- | --- |
| `method` | `zstd`, or `none` when not in use |
| `level` | `fastest`, `default` or `better` when in use |
| `reason` | Why it is not in use; the same sentence as the line on standard error |
| `sent_bytes`, `sent_wire_bytes` | Totals of the `MCP`, `MCP_PART` and `DATA` payloads sent, before compression and on the wire |
| `received_bytes`, `received_wire_bytes` | Totals of the payloads received, after decompression and on the wire |

`method`, `level` and `reason` are the result of the negotiation of the current connection. The totals run from the start of the session and continue across a reconnect with `--reconnect`. They are counted for a connection without compression too, and the two values are then equal. Frames other than `MCP`, `MCP_PART` and `DATA` (control frames, ACKs and window updates) are not counted.

`session`, `call` and `tools` print their results to standard output. Only `--mcp` and `bridge` reserve standard output for MCP messages.

## Connection diagnostics and recovery

`backscratcher doctor --profile NAME` checks the profile, permissions and arguments locally. For example, specifying `--remote-dns-allow-host` without `--remote-dns` fails at the `profile` stage. The offline check skips command startup and port availability checks.

Adding `--connect` starts the command, initializes MCP and reads all pages of `tools/list` within 30 seconds. Use a trusted profile because authentication, startup actions and network settings take effect. The probe makes no tool calls and creates no persistent session. Standard output shows `ok`, `failed` or `skipped` per stage and the tool count.

The reason of a failure goes to standard error. When the connection fails, the last 4 KiB that the command (such as `ssh`) wrote to its standard error follow as `command:` lines. The built-in redactions apply to both, and control characters are removed. For a JSON-RPC error from the target only the code is shown. Exit codes are 0 for success, 1 for failure, 2 for usage, 4 for connection loss and 5 for interruption.

When transfers are enabled, `transfer_push` accepts `dry_run=true` even on a read-only target. `would-send` predicts a difference and guarantees neither permission nor space. Actual writes undergo individual checks. Inspect `failed` and `files`. Use `--no-transfer` to disable transfers. During a reconnect, transfers are refused with `RECONNECTING` like the other tools.

The audit field `reapplied` includes `env_init` only on confirmed application. Otherwise the warning and the audit field `environment_recovery_reason` give the exit code or the kind of the failure (such as `timed_out` or `POLICY_DENIED`). They contain no command output or environment values.

The `environment_recovery` field of `session status` reports the last completed reconnect. It is initially absent. Wait while `reconnecting`. It is `not_needed` without saved settings, `applied` when `env_init` returns `applied=true` without an error, and `failed` otherwise. Even when `ready`, check warnings, the audit log and `session_env` in `sys_get_info` before rerunning `env_init` if needed. Manual setup leaves this record intact. Only the last successful setup is saved. A successful `env_clear` removes it.

## Connection profiles (profile)

A profile is one JSON file that names how `bridge` is started for a target (the route, the local options and the target options). With `--profile`, `bridge`, `session start` and the [registration command](#generating-registration-commands-register) do not repeat a long `COMMAND` and its startup options.

```text
backscratcher bridge --profile NAME [OPTIONS] [-- COMMAND]
backscratcher session start --profile NAME [OPTIONS] [-- COMMAND]
backscratcher profile list
backscratcher profile show NAME
backscratcher profile dir
```

Table: Connection profiles

| Item | Description |
| --- | --- |
| Location | `backscratcher/profiles/NAME.json` under `os.UserConfigDir()` (Linux `~/.config/`, macOS `~/Library/Application Support/`, Windows `%APPDATA%\`). The environment variable `BACKSCRATCHER_PROFILE_DIR` changes it |
| Name | Letters, digits and `.`, `_`, `-` only, starting with a letter or digit |
| Content | `{ "command": [...], "bridge": [...], "target": [...], "description": "..." }`. The next table lists the keys. An unknown key is an error |
| `bridge --profile NAME`, `session start --profile NAME` | Start with the content of the profile. `--profile` can be given once |
| `profile list` | Prints the name and `description`, separated by a tab, one profile per line. A file that cannot be used shows the reason in place of the description |
| `profile show NAME` | Prints the file, its content, the `--args-b64` value of `target`, and the command line it stands for |
| `profile dir` | Prints the location |

Table: Keys of a profile

| Key | Description |
| --- | --- |
| `command` | Required. The route and the start of the target, up to `--mcp` |
| `bridge` | Options of the local `bridge`, written as on the command line, one argument per element (`--` and `--profile` are not allowed) |
| `target` | Options of the target's `backscratcher` |
| `description` | The text `profile list` shows |

- The options of the command line come after the `bridge` options of the profile. An option that takes one value (such as `--keepalive`) uses the command line's, and a repeatable option (such as `--forward-remote-allow-host`) uses both. The profile has no list of `bridge` options, so an option added to `bridge` can be written in a profile as it is.
- A `-- COMMAND` on the command line replaces the `command` of the profile. The `target` options are then not used either, because they belong to the command the profile starts. When you use `--profile`, write `COMMAND` after `--`. A `COMMAND` written without `--` is mixed with the `command` of the profile and is an error.
- The `target` options are encoded as `--args-b64` by the same code as `backscratcher args encode` and appended to the end of `command`. Values with spaces, quotes, `$` or `\` reach the target unchanged, without passing through a shell.
- The file must be owned by you or root, and the group and others must not be able to write to it (the check OpenSSH makes of `~/.ssh/config`); otherwise it is an error. The name is checked before the file is read, and a name with `..` or a path separator is refused.
- Do not write passwords or other secrets in a profile. Store SSH passwords with [`ssh-pass`](ssh-password.md). Other users may read the file and it still passes the check.
- `session start --detach` passes the content that was read when it started on to the detached session.

## Generating registration commands (register)

`backscratcher register` prints the command or setting that registers `bridge` in an agent. It runs nothing and writes no file.

```text
backscratcher register --agent AGENT --name NAME [--bridge PATH] --profile PROFILE [BRIDGE_OPTIONS] [-- COMMAND [TARGET_OPTIONS]]
backscratcher register --agent AGENT --name NAME [--bridge PATH] [BRIDGE_OPTIONS] -- COMMAND [TARGET_OPTIONS]
```

Table: register --agent

| `--agent` | Output |
| --- | --- |
| `claude` | A `claude mcp add NAME -- ...` command, quoted for the shell of this machine (PowerShell on Windows, a POSIX shell elsewhere) |
| `codex` | The `[mcp_servers.NAME]` table of `~/.codex/config.toml` |
| `copilot` | The `mcpServers` entry of Copilot CLI's `mcp-config.json` (`type` is `local`, `tools` is `["*"]`) |
| `vscode` | The `servers` entry of `.vscode/mcp.json` (`type` is `stdio`) |
| `agy` | The `mcpServers` entry of the MCP settings of Antigravity |
| `json` | A generic `{ "command", "args" }` |

- `NAME` consists of letters, digits, `_` and `-`, and starts with a letter or digit.
- Without `--bridge`, the absolute path of the running `backscratcher` is registered.
- With `--profile`, it prints the form that registers `bridge --profile PROFILE`. It reads the profile and checks that it exists and passes the checks (name, file permissions, content). `BRIDGE_OPTIONS` and `-- COMMAND`, if given, are added to the registered command line as they are, in order.
- `COMMAND` ends at the first `--mcp`, and what follows is read as target options. When any target option contains a character other than letters, digits and `_ @ % + = : . / -` (a space, a quote, `$`, `\`, `,` and the like), all the target options become one `--args-b64` value, because an option and its value cannot be separated. The value is the same as `backscratcher args encode` makes.
- Strings in JSON and TOML are escaped by the rules of each. In a shell command, a word with a space or a special character is enclosed in single quotes (a `'` in the word is written `'\''` in POSIX shells and `''` in PowerShell). In PowerShell, a quoted first word is preceded by `&`.
- The formats of `claude` and `vscode` match the examples of the [User Guide](user-guide.md) and of the `backscratcher-connect` skill. The formats of `codex`, `copilot` and `agy` follow the settings that each agent publishes and have no example in these documents ([Verified scope](#verified-scope)).

## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Diagnostics and recovery decisions | Verified | Automated tests (WSL, Oracle Linux 8.10, amd64, glibc 2.28, Go 1.27.5) |
| Local audit log: the fields of each operation, masking of secret values, `--no-log`, `--log-file`, continuing after a write failure, not recording relayed calls, recording the answer of `session approve` | Verified | Automated tests (`internal/bridge`, `internal/session`, `internal/audit`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS), Go 1.27.5) |
| Channel compression: negotiation at each level, `--compress off`, the target's `--no-compress`, an older target that returns no `compression` and an older `bridge` that sends none, an unknown level and no common method, round trips of `MCP`, `MCP_PART` and `DATA`, the threshold and frames that do not shrink, invalid `flagCompressed` (not negotiated, a frame type that cannot carry it, the decompressed limit, a corrupt payload), the counting of wire bytes and of decompressed bytes, the line on standard error, `compression` in `session status` (including the total after a reconnect), checking of the `--compress` value | Verified | Automated tests (`internal/channel`, `internal/bridge`, `internal/session`, `cmd/backscratcher`, including a connection between real `backscratcher` processes). Linux (WSL2, amd64, Go 1.27.5) |
| Omission of transfer result rows (501 `would-delete` rows giving `truncated: true`, 500 rows, and `deleted` of 501) | Verified | Automated test (`internal/bridge`). Linux (amd64), Go 1.27.5 |
| Running the channel compression tests on Windows, macOS and arm64 | Unverified | None |
| Measurements of channel compression (in process on a 1 MiB/s link and on a link without a limit; through sshd at 1 MiB/s and without a limit) | Verified | Linux (WSL2, amd64, Intel Xeon Gold 6254, Go 1.27.5). Through sshd: an Oracle Linux 10 container in Podman (OpenSSH 9.9p1) |
| Measurements of channel compression on Windows, macOS, arm64 and a real WAN | Unverified | None |
| Reconnect: recovery from a loss, the growth of the wait (1 to 30 seconds), exit at the timeout, errors during the reconnect, failure on a different version or tool list, re-applying remote-dns, proxy rules, forwards and `env_init`, the job error text, behavior without `--reconnect`, `reconnecting` in `session status` | Verified | Automated tests (`internal/bridge`, `internal/session`; the connection to an in-process target is cut). Same CI as above; `ubuntu-latest` includes `-race` |
| Reconnect over sshd (kill the ssh process; calls work again over a new `ssh`; `env_init` re-applied; `reconnect` in the local audit log) | Verified | CI (`ssh-e2e.test.sh` in the `skills` job). Key authentication from the runner's OpenSSH client to the sshd (OpenSSH 9.9p1) of an Oracle Linux 10 container in Docker Engine on `ubuntu-latest` (amd64) and `ubuntu-24.04-arm` (arm64). Also run on Linux (WSL, Oracle Linux 8.10, amd64, OpenSSH 8.0p1 client, Podman) |
| Relayed MCP features: `prompts/list` and `prompts/get`, `resources/templates/list` and `resources/read` of files, `completion/complete`, errors during a reconnect, `logging/setLevel` to the target (after connecting and after a reconnect) and filtering by the level of the local session | Verified | Automated tests (`internal/bridge`, with an in-process target). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5). `ubuntu-latest` includes `-race` |
| Display and use of Prompts, Resource Templates, Completions and log notifications through `bridge` in each MCP client (Claude Code, Codex, Copilot CLI, VS Code, Antigravity) | Unverified | None |
| Reconnect over a route that needs multi-factor authentication or password input | Unverified | None |
| Reconnect over a multi-hop SSH route in a real environment | Unverified | None |
| Reconnect over sshd from a Windows or macOS local machine | Unverified | None (the automated tests use an in-process target) |
| Loading profiles (unknown keys, name checks, the required `command`, refusing `--` and `--profile` in `bridge`, the file permission check), merging and priority of options, overriding with `-- COMMAND`, `--args-b64` of `target`, `profile list`, `show` and `dir`, exit codes of errors of `bridge --profile` and `session start --profile` | Verified | Automated tests (`internal/profile`, `cmd/backscratcher`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5). The tests of the file permission check are skipped on Windows |
| `bridge --profile` with a real `backscratcher --mcp` as the target (starting `command`, the target options of `target` taking effect, with the target read-only without `--allow-write`, `--no-transfer` of `bridge` taking effect, replacement by `-- COMMAND`) | Verified | Automated test (`cmd/backscratcher`; the built `backscratcher` is started in place of the target). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| Starting a real session with `session start --detach --profile` | Unverified | None (the arguments are expanded by the same code as `bridge`; only the exit codes of errors are tested) |
| The file permission check (DACL) of profiles on Windows | Unverified | None (the check uses `ownerdir.OpenTrusted`, which the automated tests of `internal/ownerdir` cover, but it is not tested through profiles) |
| Output of each `register --agent` (golden files), `--profile`, `--args-b64` of target options with spaces, quotes, `$` and `\`, quoting for POSIX shells and PowerShell, escaping for JSON and TOML, usage errors, matching the skill examples (`claude`, `vscode`) | Verified | Automated test (`cmd/backscratcher`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5). The PowerShell quoting is checked as generated strings only |
| Registering the generated commands and settings in each agent (Claude Code, Codex, Copilot CLI, VS Code, Antigravity) and running them | Unverified | None |
| `--` of `claude mcp add NAME -- ...` reaching the command as an argument in PowerShell | Unverified | None |
| The formats of `codex`, `copilot` and `agy` matching the settings of the current version of each agent | Unverified | None (the documents have no example, so they follow the settings each agent publishes) |

## Limitations

- Channel compression compresses each frame on its own, so a little about the content can still be inferred from the compressed size when one frame holds both a secret and data the attacker chose. The link is encrypted by SSH.
- On a fast link, responses and transfers can be slower by the CPU time of compression ([When to use which](#when-to-use-which)).
- Jobs that ran on the target, session environment other than `env_init`, and calls made during the reconnect do not return. The agent retries a call made during the reconnect.
- A reconnect returns only to a target with the same version and tool list as before the loss. When the target was started again with other options or a different version, start `bridge` again.
- A route that needs password input cannot reconnect unless the password was saved with `backscratcher ssh-pass` ([Reconnect](#reconnect---reconnect)).
- On a Windows local machine, the `ssh` that a reconnect starts cannot be detached from the terminal (there is no counterpart of Unix `setsid`). On a route without a saved password, `ssh` may ask at the terminal.
- The lists of Prompts and Resource Templates are those at connection time. When the target reports that a list changed, the list of `bridge` does not change.
- The log level that `bridge` sets on the target is fixed at `info`. When a local client sets `debug`, notifications below `info` on the target still do not arrive.
- The local audit log records only the operations handled on this machine. The target's audit log has the operations handled on the target.
- The local audit log is written with the user's privileges. To prevent tampering by the agent, forward it to an external log collection system.
- An element of `bridge` in a profile is one argument. Write `--keepalive 5s` as two elements (`"--keepalive", "5s"`). A boolean option (one that takes no value) set in a profile cannot be cancelled on the command line.
- The permissions of the directory that holds the profiles are not checked; only the file is.
- `register` does not rewrite settings files and does not start agents. It does not generate a registration without `bridge` (registering `ssh ... --mcp` directly).
- When `COMMAND` has no `--mcp`, `register` treats everything as `COMMAND` and does not turn target options into `--args-b64`.
- The PowerShell quoting encloses words in single quotes. How a word that contains double quotes is passed to an external command differs between Windows PowerShell 5.1 and PowerShell 7. Target options become `--args-b64`, so this affects only double quotes in `COMMAND` and `BRIDGE_OPTIONS`.
