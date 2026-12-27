# backscratcher Tools Reference

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/tools.md](../ja/tools.md)) is the single source of truth (SSOT) and takes precedence if they differ.

This document defines the common specification of all tools, encodings and line endings, the tool list, and the inputs and outputs of each tool in `backscratcher`.  
For startup options, restrictions (policy), MCP server behavior, and the audit log, see the [Reference](reference.md); for client-side subcommands (`bridge`, `connect`, `session`, `call`, `tools`), see the [Client Subcommands Reference](client.md).

## Contents

- [Common specification of all tools](#common-specification-of-all-tools)
- [Encodings and line endings](#encodings-and-line-endings)
- [Tool list](#tool-list)
- [Usage guidance](#usage-guidance)
- [Running commands](#running-commands)
- [Session environment](#session-environment)
- [Long-running execution (jobs)](#long-running-execution-jobs)
- [File operations](#file-operations)
- [Search](#search)
- [Checking differences](#checking-differences)
- [Privileged execution](#privileged-execution)
- [Environment information](#environment-information)
- [Network](#network)
- [Administration](#administration)
- [Batch calls](#batch-calls)
- [Windows registry](#windows-registry)
- [Verified scope](#verified-scope)
- [Limitations](#limitations)

## Common specification of all tools

### Result format

Tool results return a structured JSON object in `structuredContent` and the serialized JSON string in `content` (`TextContent`). Each tool's output schema is advertised via `outputSchema` in `tools/list`.  
As an exception, `help_get` returns plain Markdown text in `content` and omits `outputSchema`.

### Errors

A tool result sets `isError: true` with an explanatory message in `content` when:

- Arguments fail schema validation (missing required fields, type mismatches, or unknown fields)
- The underlying operation fails (for example, file not found or permission denied)
- A command process cannot be started (executable not found, unsupported shell, etc.)

If a command starts and exits with a non-zero status, `backscratcher` returns a normal tool result (`isError: false`); inspect `exit_code` to determine whether the command succeeded.

### Path interpretation

All paths are evaluated on the target machine, and relative paths resolve against `backscratcher`'s working directory. On Windows, both `/` and `\` are accepted. Returned paths are absolute unless noted otherwise.

### Path checks

When `backscratcher` on the target is started with `--allow-path` or `--allow-read-path`, it checks before the operation whether each path in the tool arguments is under an allowed directory. For a path that is not allowed, it returns an error without performing the operation.  
"Checked as a read" and "checked as a write" in the description of each tool say which rule this check uses.

- **Checked as a read**: paths under `--allow-path` or `--allow-read-path` are allowed.
- **Checked as a write**: only paths under `--allow-path` are allowed.

Both judge the path after resolving symbolic links (including junctions on Windows).

However, for an operation that creates, replaces, renames, or removes an entry itself, the write check does not follow a link at that entry. It judges by the directory that holds the entry (with links resolved) and the name of the entry; even when the entry is a link, where it points is not used.  
This rule applies to `source` and `destination` of `fs_move`, `destination` of `fs_copy`, `path` of `fs_symlink` and `fs_remove`, and `save_to` of `net_request_http`.

For the list of checked arguments and the detailed rules, see [File locations](reference.md#file-locations---allow-path---allow-read-path).

### Checking the target

When `--confirm` asks for approval of a tool that writes a path or changes a directory entry, the approval is bound to the state of those targets at the time of the question. The targets are:

- Write paths: `path` of `fs_write`, `fs_edit`, `fs_mkdir`, and `fs_chmod`
- Entries: `source` and `destination` of `fs_move`, `destination` of `fs_copy`, `path` of `fs_symlink` and `fs_remove`, and `save_to` of `net_request_http`

`source` of `fs_copy` is a read and is not part of this check.

When asking, each path is recorded without following symbolic links.  
The recorded items are:

- All targets: existence, kind (regular file, directory, symbolic link, or other), and identity (device and inode on Unix; volume serial number and file index on Windows)
- Regular files and symbolic links: in addition, size and modification time (omitted for directories, because creating or deleting an entry inside a directory changes its modification time)
- Symbolic links: in addition, the link text

This state is included in the approval state signed with the per-startup secret.  
The prompt text (`allow NAME with ARGS?`) is unchanged.

On a retry that carries the approval, the paths are checked again and the same snapshot is taken.  
If any item differs, the call is not run and returns `the target <path> changed while waiting for confirmation; call again to confirm the current target` (`<path>` is the path from the arguments).  
That confirmation token is spent.

With or without confirmation, after the path check and immediately before the operation, the target is compared with what was checked. If it differs, the operation is not performed and the call returns `the target <path> changed after it was checked; nothing was changed`.

- An ordinary write of `fs_write` or `fs_edit` opens the resolved path with `O_NOFOLLOW` on Unix and compares the identity of the opened file with the identity that was checked. On Windows it compares the identity of the opened handle. A write path follows symbolic links, so the identity is that of the file the link points to.
- A replacement (`atomic: true` on `fs_write` or `fs_edit`) compares the identity of the destination immediately before the rename, after the temporary file has been created.
- `save_to` of `net_request_http` opens the destination without following a final symbolic link, compares that identity, and then renames.
- `fs_mkdir`, `fs_move`, `fs_chmod`, `fs_symlink`, `fs_remove`, and the destination of `fs_copy` compare identity and kind immediately before the operation. `fs_mkdir` and `fs_chmod` follow symbolic links. `fs_move`, the destination of `fs_copy`, `fs_symlink`, and `fs_remove` name the entry itself and do not follow a link.

### Output limits

Every tool caps its output size or entry count.  
The default byte limit is 64 KiB (configurable via `--max-output`).  
`truncated` and fields whose names end with `_truncated` mean the result is incomplete because a limit was reached; how to read the rest is given for each tool in the table.

Table: Output limits

| Tool | Limit scope | Behavior when exceeded |
|---|---|---|
| `exec_run`, `exec_sudo` | Standard output and standard error streams individually | Retains the first half and last half with an omission marker in between, and sets `stdout_truncated` / `stderr_truncated` to `true` |
| `job_read` | Bytes per call | Continue reading from `next_offset` |
| `fs_read` | Bytes and lines per call | Returns what fits and the continuation position `next_offset` (byte range) or `next_line` (line range). `eof` tells whether there is more. `truncated: true` only means that the output limit cut the range that was asked for. `tail_lines` drops the oldest lines, sets `truncated: true`, and returns no continuation position ([`fs_read`](#fs_read)) |
| `proc_list` | `max_processes` entries (default 500) and total serialized output | Stops at that count or the output limit and returns `truncated: true`, the continuation position `next_offset`, and `total` (the match count after filtering) |
| `svc_list` | 2000 entries and total serialized output | Stops at that count or the output limit and returns `truncated: true` and `next_offset` |
| `fs_diff` | Diff bytes (`max_bytes`; the default and the cap are the output limit; larger values are an error) | Stops at a hunk boundary (at a line boundary when the first hunk alone exceeds the limit) and returns `truncated: true` |
| `archive_read` | Total serialized output and decompressed bytes (`max_decompressed_bytes`, default 32 MiB; the argument is at most 64 MiB, larger values are an error) | Returns `truncated: true` and the continuation line `next_line_start`. When it stops at the decompressed bytes, it also returns `warning`, and reading further needs a larger `max_decompressed_bytes` (with `tail_lines` it is an error) |
| `net_request_http` | Response body | Returns the leading bytes and sets `response_body_truncated: true` (unlimited when `save_to` is used) |
| `net_exchange` | Received bytes | Stops reading at the limit and sets `truncated: true` |
| `log_query` | Total serialized output | Drops the oldest log entries and sets `truncated: true`. When any entry is returned, `next_cursor` is returned too; pass it as `cursor` to continue from the dropped entries |
| `container_logs` | Total serialized output | Drops the oldest lines and sets `truncated: true`. An engine response over 64 MiB is an error |
| `container_list`, `sched_list` | Total serialized output | Returns the entries that fit and sets `truncated: true`. There is no argument to read the rest; narrow the list with `filter` (and `source` for `sched_list`) |
| `data_query`, `sqlite_query` | `max_results` or `max_rows` entries and total serialized output | Returns the entries that fit and sets `truncated: true`. There is no argument to read the rest; narrow the result with the expression or the SQL |
| `fs_list`, `search_*`, `fs_manifest`, `reg_read`, `archive_list`, `log_read_file`, `net_list_listeners`, `net_list_interfaces`, `net_list_connections`, `net_get_config` (`routes`), `disk_list`, `job_list` | Total serialized output and the maximum entry count specified in arguments (`reg_read`, `net_list_listeners`, `net_list_interfaces`, `disk_list`, and `job_list` have no count argument, so only the total serialized output applies) | Returns the entries that fit and sets `truncated: true` with the continuation position `next_offset`; pass it as `offset` to continue |

- **Limit check**: The list and search tools (`fs_list`, `search_grep`, `search_find`, `fs_manifest`, `reg_read`, `proc_list`, `svc_list`, `net_list_listeners`, `net_list_interfaces`, `net_list_connections`, `net_get_config`, `disk_list`, `job_list`, `archive_list`, `log_read_file`) add up the JSON size of each result entry and stop before the entry that would exceed `--max-output`. The first entry is always returned, even when it alone exceeds the limit.
- **Continuation**: A continuation call (`offset`) scans again from the beginning, so it continues in the same order as long as the scanned items do not change. `search_grep` also returns `next_cursor`; passed as `cursor`, it continues without reading the files already returned again. `proc_inspect` pages `open_fds` the same way with `max_fds` and `offset`, and returns `fds_truncated: true` and `next_offset` when more remain. A count smaller than the request does not mean the list ended. Decide whether to continue from `truncated` and `next_offset`.
- **Argument ranges**: A value above the cap and a negative value are input errors; the value is never lowered to the cap ([Argument ranges](#argument-ranges)).
- **`help_get`**: The output limit does not apply to `help_get` topics. To read the whole help, read each topic from the list in `overview`.
- **Exception**: `fs_manifest` calls that the `bridge` makes for `transfer_pull` are exempt from the output limit and the `max_files` cap.

The omission marker has the following format:

```text

... [backscratcher: 123456 bytes omitted] ...

```

#### Argument ranges

When a numeric argument is out of range, nothing runs and the call returns an input error.

- **A value above the cap**: This is an error; the value is never lowered to the cap. The message names the argument, the cap, and the value you gave (for example `max_entries must be at most 10000: 20000`). An argument whose cap comes from a server setting also names the setting (for example `timeout_sec must be at most 1800 (--max-timeout): 3600`, `max_bytes must be at most 65536 (--max-output): 100000`).
- **A negative value**: The message names the argument and the value you gave (for example `max_lines must not be negative: -1`). Only the `offset` of `fs_read` and `job_read` takes a negative value, which counts from the end.
- **`0`**: This is the same as omitting the argument and uses the default. The exceptions are `depth` of `fs_du`, `context_lines` of `fs_diff`, and `offset` of `fs_write`, where `0` is distinct from omission and is used as given.
- **`sample_ms`**: A value out of range returns its own error message instead of the forms above ([The sample_ms argument](#the-sample_ms-argument)).

The same argument name can have a different cap per tool.  
The cap of each argument is in that tool's argument table and in its `help_get` topic. The input schema does not state the cap of every argument.

Table: Caps of count arguments

| Argument | Tool | Cap |
|---|---|---|
| `max_entries` | `fs_list`, `archive_list` | 10000 |
| | `net_list_connections` | 5000 |
| | `log_query` | 2000 |
| `max_results` | `search_find`, `data_query` | 10000 |
| `max_matches` | `search_grep`, `log_read_file` | 2000 |
| `max_files` | `fs_manifest` | 20000 |
| `max_routes` | `net_get_config` | 2000 |

### Encodings

All tool text inputs and outputs use UTF-8. When command output or files on the target use another encoding, `backscratcher` converts to and from UTF-8 automatically (see [Encodings and line endings](#encodings-and-line-endings)).

### Tool annotations

Each tool includes MCP annotations to guide approval policies on the agent side:

Table: Tool annotations

| Annotation | Tools |
|---|---|
| `readOnlyHint: true` | `help_get`, `job_read`, `job_list`, `fs_list`, `fs_stat`, `fs_du`, `data_query`, `sqlite_query`, `fs_read`, `search_grep`, `search_find`, `fs_manifest`, `sys_get_info`, `proc_list`, `net_check`, `net_list_listeners`, `net_list_interfaces`, `svc_list`, `svc_status`, `log_query`, `disk_list`, `reg_read`, `fs_diff`, `archive_list`, `archive_read`, `log_read_file`, `net_list_connections`, `net_get_config`, `proc_inspect`, `container_list`, `container_logs`, `sched_list`, `batch_call` |
| `destructiveHint: false`, `idempotentHint: true` | `fs_mkdir`, `env_clear` |
| `destructiveHint: true` | `exec_run`, `job_start`, `job_write`, `job_stop`, `env_init`, `fs_edit`, `fs_write`, `fs_chmod`, `fs_move`, `fs_copy`, `fs_symlink`, `fs_remove`, `exec_sudo`, `net_request_http`, `net_exchange`, `proc_kill`, `svc_control`, `reg_write`, `reg_delete` |

Only `net_request_http`, `net_exchange`, and `net_check` (which can communicate with external networks) set `openWorldHint: true`; all other tools set `openWorldHint: false`.

## Encodings and line endings

MCP messages always use UTF-8. `backscratcher` handles target encodings (Shift_JIS, EUC-JP, UTF-16, etc.) and line endings on the target machine.

Arguments and outputs follow one naming rule:

- Character encodings (such as Shift_JIS): `charset` or `<target>_charset` (`output_charset`, `stdout_charset`, and so on)
- How the bytes of a value are written as a string (`text`, `base64`, and `auto` for outputs): `<field>_encoding` (`content_encoding`, `body_encoding`, `response_body_encoding`, and so on)

Passing a character encoding name to `<field>_encoding` returns an error pointing to the charset argument.

### Default encodings of the target

Auto-detection (`auto`) and `system` use two target default encodings depending on context:

Table: Default encodings of the target

| Kind | Used for | Windows | Linux |
|---|---|---|---|
| Console | Command output and standard input | OEM code page (`GetOEMCP`) | Locale encoding |
| File | Reading, writing, and searching text files | ANSI code page (`GetACP`) | Locale encoding |

On Japanese Windows, both default to Shift_JIS (CP932), or UTF-8 when "Beta: Use Unicode UTF-8 for worldwide language support" is enabled.  
On Linux, the encoding suffix after `.` is parsed from the first non-empty variable among `LC_ALL`, `LC_CTYPE`, and `LANG` (for example, `ja_JP.eucJP` selects EUC-JP; `C`, `POSIX`, or unset variables default to UTF-8).  
Check `console_charset` and `file_charset` in [`sys_get_info`](#sys_get_info) for the active values.

### Specifying encodings

Encoding arguments (`output_charset`, `stdin_charset`, `charset`) accept:

Table: Specifying encodings

| Value | Meaning |
|---|---|
| `auto` | Auto-detect (valid for read arguments only; default when omitted) |
| `utf-8` | UTF-8 (no conversion) |
| `system` | Target default encoding |
| Encoding name | `shift_jis`, `euc-jp`, `iso-2022-jp`, `utf-16le`, `utf-16be`, `gbk`, `gb18030`, `big5`, `euc-kr`, `windows-1252`, etc. |
| Code page number | `cp932`, `932`, `cp437`, `cp65001`, etc. |

Encoding names are case-insensitive.  
All names and aliases from the [WHATWG Encoding Standard](https://encoding.spec.whatwg.org/#names-and-labels) (`sjis`, `windows-31j`, `latin1`, etc.) as well as common aliases such as `eucjp` and `ujis` are supported (`shift_jis` maps to Windows-31J / CP932).

### Detection

When reading with `auto`, `backscratcher` detects the encoding in the following order:

1. If a BOM (`UTF-8`, `UTF-16LE`, or `UTF-16BE`) is present at the start, use that encoding and strip the BOM from the returned text.
2. Without a BOM, if the leading bytes match the byte distribution of UTF-16, decode as `UTF-16LE` or `UTF-16BE`.
3. If the byte sequence is valid UTF-8, treat it as UTF-8.
4. Otherwise, decode using the target's default encoding.

For command output (`exec_run`, `job_start`, `exec_sudo`), `search_grep`, and line-range reads in `fs_read`, steps 3 and 4 are evaluated per line so output mixing UTF-8 and Shift_JIS decodes cleanly (byte-range reads in `fs_read` evaluate the read chunk as a whole).

BOM-less UTF-16 detection inspects up to the first 4096 bytes (for command output, once the first 64 bytes arrive or the command exits) in 2-byte units and classifies the stream as UTF-16 when all of the following hold:

- Null code units (`0x0000`) make up at most 1% of units
- Code units with `0x00` in one byte position make up at least 5% of units (the byte position containing `0x00` determines LE vs. BE)
- Code units with `0x00` in the opposite byte position make up at most 2% of units (tolerating up to 1 unit in short strings)
- All UTF-16 surrogate pairs are well-formed

UTF-16 text containing ASCII characters or line breaks satisfies these rules, while binary and compressed data are excluded. Very short BOM-less UTF-16 strings consisting solely of CJK characters without ASCII or newlines may not be auto-detected; specify `charset` explicitly in that case.

When conversion from a non-UTF-8 encoding occurs, the detected source encoding is reported in `stdout_charset`, `stderr_charset`, or `charset`. Invalid byte sequences that cannot be decoded are replaced with `U+FFFD`.

### Not splitting characters

Chunked reading tools never split multibyte characters across chunk boundaries. Any incomplete trailing byte sequence is deferred to `next_offset`, and truncated command output strips partial boundary characters before inserting the omission marker.

### Line endings

Reading preserves original line endings (`CRLF` and `LF`) unchanged, and `fs_read` reports the detected line ending style in `newline` (`lf`, `crlf`, `cr`, or `mixed`).  
`newline` in `fs_write` accepts `keep`, `lf`, `crlf`, `cr`, and `mixed`. `mixed` means the same as `keep` (no conversion). `lf`, `crlf`, and `cr` convert CRLF, LF, and lone CR alike to the chosen line ending. Passing the `charset` and `bom` returned by `fs_read` into `fs_write` and omitting `newline` preserves the file's original format, including its line endings.

### What is converted

Table: What encoding conversion covers

| Tool | Argument | Default |
|---|---|---|
| `exec_run`, `job_start`, `exec_sudo` | `output_charset` (stdout and stderr) | `auto` (console) |
| | `stdin_charset` (stdin) | `utf-8`. On Windows, a `shell` of `powershell` or `pwsh` (also as the default shell when `shell` is omitted) defaults to `system` when started directly from a terminal and when UTF-8 console setup fails. `argv` and `pty` default to `utf-8` ([Shells](development.md#shells)) |
| `job_write` | (inherits `stdin_charset` from `job_start`) | Same as `job_start` |
| `proc_list` | None | `auto` (console) |
| `fs_read` (`text`) | `charset` | `auto` (file) |
| `fs_edit` | `charset` | `auto` (file; preserves original encoding, BOM, and line endings on write) |
| `fs_write` (`text`) | `charset`, `newline`, `bom` | `utf-8`, `keep` (unchanged), `false` (no BOM) |
| `search_grep` | `charset` | `auto` (file) |

Reading and writing in `base64` mode transfer raw bytes without encoding or line-ending conversion.

## Availability and paging

In `sys_get_info.capabilities`, `available` indicates publication on the target. The optional `conditional` array lists applicable checks for read-only mode (`read_only`), paths (`path`), commands (`command`), destinations (`host`) and confirmation (`confirm`). `host` also covers the connection to the container engine (`container_list`, `container_logs`), which `--allow-host` restricts, and `path` the cron files that `sched_list` reads on Linux. Hidden tools and tools without conditions omit it. Missing entries on older targets are unknown. Check each request separately. Bridge tools are outside this map. Use `help_get` with `overview` or `limits` to preview eligibility for each `batch_call` operation in `triage`.

Lists report `page_limit_reason` when another item did not fit. Count (`items`) takes precedence over size (`bytes`). The first item fits even when oversized. Independent lists use fields such as `fds_page_limit_reason` and `hosts_page_limit_reason`.

For `search_find` and `fs_manifest` pass `next_cursor` as `cursor` with the same query on the same target process, or pass `next_offset` as `offset`. You can change page size. A cursor excludes a nonzero offset. Path order follows the directory walk with parents first. Manifest arrays share a position across types. With `include` only regular files qualify. `cursor_warning=position_changed` indicates a missing boundary or a change in type or ordering. Concurrent changes can cause omissions or duplicates.

`search_find` with `mtime` orders the first 100,000 matches by descending modification time, breaking ties in walk order. `candidates_truncated=true` means a further candidate was excluded, so the globally newest match may be missing. Stop when no continuation is returned even if `truncated=true`. Using `details` can change the number of entries per page.

## Tool list

Table: Tool list

| Category | Tool | Description |
|---|---|---|
| Usage guidance | [`help_get`](#help_get) | Returns agent usage guidance |
| Running commands | [`exec_run`](#exec_run) | Runs a command to completion and returns its output |
| | [`env_init`](#session-environment) | Applies setup command environment changes to the session |
| | [`env_clear`](#session-environment) | Clears the session environment |
| Long-running execution | [`job_start`](#job_start) | Starts a command in the background |
| | [`job_read`](#job_read) | Reads output and status from a job |
| | [`job_write`](#job_write) | Writes to a job's standard input |
| | [`job_stop`](#job_stop) | Sends a signal to or terminates a job |
| | [`job_list`](#job_list) | Lists active and recent jobs |
| File operations | [`fs_list`](#fs_list) | Lists directory entries |
| | [`fs_stat`](#fs_stat) | Returns file or directory attributes |
| | [`fs_du`](#fs_du) | Adds up the disk usage of a directory tree |
| | [`data_query`](#data_query) | Queries a structured data file with a jq expression |
| | [`sqlite_query`](#sqlite_query) | Queries a SQLite database read-only |
| | [`fs_read`](#fs_read) | Reads file contents |
| | [`fs_edit`](#fs_edit) | Replaces exact strings in a file |
| | [`fs_write`](#fs_write) | Writes or appends to a file |
| | [`fs_mkdir`](#fs_mkdir) | Creates directories |
| | [`fs_move`](#fs_move) | Moves or renames a file or directory |
| | [`fs_copy`](#fs_copy) | Copies a file or directory |
| | [`fs_symlink`](#fs_symlink) | Creates a symbolic link |
| | [`fs_remove`](#fs_remove) | Removes a file or directory |
| | [`fs_chmod`](#fs_chmod) | Changes the mode of an existing file or directory (not on Windows) |
| | [`archive_list`](#archive_list) | Lists the entries of an archive, compressed tars included, without extracting it |
| | [`archive_read`](#archive_read) | Reads or searches a file inside an archive without extracting it |
| Search | [`search_grep`](#search_grep) | Searches file contents by regex or literal string |
| | [`search_find`](#search_find) | Finds files and directories by glob |
| Checking differences | [`fs_manifest`](#fs_manifest) | Lists file hashes, directories, and symbolic links |
| | [`fs_diff`](#fs_diff) | Returns a unified diff of two text files |
| Privileged execution | [`exec_sudo`](#exec_sudo) | Runs a command via `sudo` (Linux only) |
| Environment information | [`sys_get_info`](#sys_get_info) | Returns target OS info, the CPU usage breakdown, cgroup information, enabled tool groups, and active restrictions |
| Network | [`net_request_http`](#net_request_http) | Sends HTTP / HTTPS requests from the target |
| | [`net_exchange`](#net_exchange) | Sends and receives data over TCP, TLS, or Unix sockets |
| | [`net_check`](#net_check) | Checks DNS resolution, TCP connectivity, and TLS certificates in parallel |
| | [`net_list_listeners`](#net_list_listeners) | Lists listening ports and owning processes |
| | [`net_list_interfaces`](#net_list_interfaces) | Lists network interfaces |
| | [`net_list_connections`](#net_list_connections) | Lists TCP and UDP connections with a count per state |
| | [`net_get_config`](#net_get_config) | Gets the routing table, DNS settings, and hosts entries |
| Administration | [`proc_list`](#proc_list) | Lists running processes |
| | [`proc_inspect`](#proc_inspect) | Returns the details of one process (memory, CPU time and usage, cgroup, open file descriptors) |
| | [`proc_kill`](#proc_kill) | Signals or terminates a process |
| | [`svc_list`](#svc_list) | Lists system or user services |
| | [`svc_status`](#svc_status) | Returns the status and details of one service |
| | [`svc_control`](#svc_control) | Starts, stops, restarts, or otherwise changes a service |
| | [`log_query`](#log_query) | Queries system logs (journald / Windows Event Log) |
| | [`log_read_file`](#log_read_file) | Reads log files (plain and compressed) by tail or regular expression, merges them by time, and filters by time |
| | [`disk_list`](#disk_list) | Lists file system or drive usage and the I/O statistics of each device |
| | [`container_list`](#container_list) | Lists Docker and Podman containers |
| | [`container_logs`](#container_logs) | Reads the logs of a container with tail and grep |
| | [`sched_list`](#sched_list) | Lists scheduled jobs: cron, systemd timers and the Task Scheduler |
| Batch calls | [`batch_call`](#batch_call) | Runs read-only tools together; `triage` is a first look at a host |
| Windows registry | [`reg_read`](#reg_read) | Reads Windows registry keys and values (Windows only) |
| | [`reg_write`](#reg_write) | Writes Windows registry keys and values (Windows only) |
| | [`reg_delete`](#reg_delete) | Deletes Windows registry keys and values (Windows only) |
| Transfer with the local machine | [`transfer_push`](client.md#transfer_push) | Uploads local files or directories to the target (`bridge` only) |
| | [`transfer_pull`](client.md#transfer_pull) | Downloads target files or directories to the local machine (`bridge` only) |
| Client HTTP proxy | [`proxy_status`](client-proxy.md#proxy_status-bridge) | Returns client HTTP proxy status and recent connection events (`bridge` with `--proxy` only) |
| | [`proxy_rules_update`](client-proxy.md#proxy_rules_update-bridge) | Updates client HTTP proxy allow and deny rules (`bridge` with `--proxy --proxy-allow-rule-updates` only) |
| remote-dns | [`dns_status`](remote-dns.md#dns_status-bridge) | Returns the remote-dns state and recent lookup results (`bridge` with `--remote-dns` only) |
| Port forwarding | [`forward_status`](port-forward.md#tools-bridge) | Lists port forwards and recent connection events (`bridge` with forwarding enabled only) |
| | [`forward_open`](port-forward.md#tools-bridge) | Opens a new port forward (`bridge` with allow rules only) |
| | [`forward_close`](port-forward.md#tools-bridge) | Closes a forward opened by `forward_open` (`bridge` with allow rules only) |

Across all operating systems, the list covers 62 tools, with 54 on the target and 8 in `bridge`. Availability depends on the OS and startup options.

Only tools enabled by [`--tools`](reference.md#choosing-tools---tools) and by the presence or absence of [`--allow-write`](reference.md#read-only-default) (the target is read-only by default) are advertised. In the tables below, arguments with an empty "Required" column are optional.

## Usage guidance

### help_get

Returns Markdown usage guidance for agents.

Table: Arguments of help

| Argument | Type | Required | Description |
|---|---|---|---|
| `topic` | string | | Topic name (`overview` when omitted; `all` is not accepted and is an input error) |

Table: Topics of help

| topic | Content |
|---|---|
| `overview` | Architecture overview, tool quick reference, and recommended workflow (prefixed with the target host summary) |
| `files` | `fs_read`, `fs_write`, `fs_chmod`, directory/file management tools, and `fs_manifest` |
| `edit` | `fs_edit` usage and replacement rules |
| `search` | Glob syntax, `search_grep` output modes, and `search_find` |
| `commands` | `exec_run`, `exec_sudo`, `env_init`, `env_clear`, and choosing the right execution tool |
| `jobs` | Background jobs, wait conditions (`until`, `idle_ms`), standard input, pseudo-terminals, and signals |
| `network` | `net_*` tools, client HTTP proxy, remote DNS, and port forwarding |
| `admin` | Process, service, system log, disk, and Windows registry tools |
| `transfer` | `transfer_push`, `transfer_pull`, and chunked transfers without `bridge` |
| `encoding` | Character encoding and line-ending conversion |
| `windows` | Notes for Windows targets and setting up the MSVC Build Tools environment |
| `policy` | Policy restriction flags, agent guidance, and `env_init` / `PATH` considerations |
| `limits` | Output limits, timeouts, error handling, and audit logging (prefixed with the target host summary) |

The target host summary includes the host name, OS and architecture, user, working directory, default shell, default encodings, output limit, command timeouts, enabled tool groups, and active policy restrictions. Requesting an unknown `topic` returns an error listing the valid topic names.  
Each topic is also available as an MCP resource at `backscratcher://help/<topic>`.

## Running commands

### exec_run

Runs a command, waits for it to finish, and returns the result. Specify either `command` (a shell command line) or `argv` (started directly without a shell).

Table: Arguments of exec_run (* specify either `command` or `argv`)

| Argument | Type | Required | Description |
|---|---|---|---|
| `command` | string | * | Command line passed to the shell |
| `argv` | string[] | * | Program and arguments started without a shell (the first element is the program) |
| `shell` | string | | Shell that interprets `command` (the OS default shell when omitted; see [Shells](development.md#shells)) |
| `cwd` | string | | Working directory (the working directory of `backscratcher` when omitted) |
| `env` | object | | Environment variables to add or override (a map of keys and values) |
| `stdin` | string | | Text passed to standard input (closed after writing; empty input when omitted) |
| `timeout_sec` | integer | | Timeout in seconds (`--timeout` when omitted; at most `--max-timeout`, larger values are an error) |
| `output_charset` | string | | Encoding of standard output and standard error (`auto` when omitted; see [Specifying encodings](#specifying-encodings)) |
| `stdin_charset` | string | | Encoding to convert `stdin` into (`utf-8` when omitted; see below the table for exceptions). `auto` cannot be specified |

With PowerShell on Windows, `stdin_charset` is handled as follows ([Shells](development.md#shells)).

- When `shell` is `powershell` or `pwsh` (including when `shell` is omitted and the default shell is one of them), the default when omitted is `system` if `backscratcher` is started directly from a terminal or if UTF-8 console setup fails.
- When the first element of `argv` is PowerShell, or `pty` is specified, the default when omitted is `utf-8`.
- With an explicit value other than `utf-8`, `stdin` is converted to that encoding, and PowerShell reads it on its own console.

Each call starts a new process, so a previous `cd` or environment change does not carry over (use `cwd` and `env`). For a setup script whose environment must persist (for example `vcvars64.bat` or `env.sh`), use `env_init`.

Table: Output of exec_run

| Output | Type | Description |
|---|---|---|
| `exit_code` | integer | Exit code (`-1` when terminated by a signal) |
| `stdout` | string | Standard output |
| `stderr` | string | Standard error |
| `stdout_truncated` | boolean | `true` when standard output was truncated |
| `stderr_truncated` | boolean | `true` when standard error was truncated |
| `stdout_charset` | string | Original encoding when standard output was converted from a non-UTF-8 encoding |
| `stderr_charset` | string | Original encoding when standard error was converted from a non-UTF-8 encoding |
| `timed_out` | boolean | `true` when killed due to a timeout |
| `cancelled` | boolean | `true` when killed because the client cancelled the request |
| `left_running` | boolean | `true` when a command being killed did not end and may still be running on the target (possible with `exec_sudo` and with administrative tools given `sudo`) |
| `pid` | integer | With `left_running`, the ID of the process that may still be running |
| `duration_ms` | integer | Execution time (milliseconds) |

On timeout, the command and its descendant processes are killed, and the output collected so far is returned with `timed_out: true`.  
When the request includes a `progressToken`, `notifications/progress` (elapsed seconds, output bytes, and the last line) is sent every second.  
The last line is converted to UTF-8 according to `output_charset`, as in the result, and masked by `--redact` and `--redact-pattern` (and by the `password` of `exec_sudo`).  
On `notifications/cancelled` the process tree is killed immediately.

When the number of running `exec_run` and `exec_sudo` calls has reached `--max-exec` (default `16`; `0` means no limit), the call does not start a process and fails at once, without waiting.  
Fixed commands that investigation tools start internally are not counted.  
While background jobs are running, the error continues with the same job list as the [`job_start`](#job_start) limit and the `job_stop` guidance.

```text
too many running commands (16/16, --max-exec); wait for one to finish, or stop a background job with job_stop: job-0123456789abcdef0123456789abcdef-3 (make test)
```

The two numbers in parentheses are how many calls are running and the value of `--max-exec`.  
When no background job is running, the list and the `job_stop` guidance are omitted.

```text
too many running commands (16/16, --max-exec); wait for one to finish
```

```json
{"command": "systemctl status nginx --no-pager", "timeout_sec": 10}
```

```json
{"argv": ["git", "-C", "/srv/app", "log", "-5", "--oneline"]}
```

```json
{"command": "Get-Service | Where-Object Status -eq Running", "shell": "powershell"}
```

```json
{"command": "dir C:\\work", "shell": "cmd"}
```

### Session environment

Use `env_init` to carry environment variables set by a setup script into later executions.  
Arguments are `command` (required), `shell`, `cwd`, `timeout_sec` (`--timeout` when omitted; at most `--max-timeout`, larger values are an error), and `output_charset`.  
On success it returns `applied` and the names of added, changed, and removed variables; on failure it returns `applied: false`, a `reason`, the exit code, and command output. Variable values are not returned.

```json
{"shell":"bash","command":". ./env.sh","cwd":"/srv/app","timeout_sec":120}
```

On success, `env_init` replaces the previous session environment; on failure it leaves it unchanged.  
The session environment applies to `exec_run` and `job_start` (including pseudo-terminal jobs) and is shared by the connection until `env_clear` or disconnect. It is not applied to `exec_sudo`, admin tools, or `env_init` itself.  
Before running the setup command, the agent must ask the user which script to use and must not guess its path.  
Inspect existing state with `session_env` in `sys_get_info`. See [Session environment](session-env.md) for details.

`env_clear` takes no arguments and returns `cleared` and `variables`, the number of removed variables. It succeeds with `cleared: false` when the environment is already empty.

Table: Main env_init output

| `env_init` output | Type | Description |
|---|---|---|
| `applied` | boolean | Whether the new environment was applied |
| `reason` | string | Failure reason, returned on failure |
| `message` | string | Recovery hint or a note when setup changed no variables |
| `added`, `changed`, `removed` | string[] | Variable names on success; values are omitted and empty arrays are included |
| `exit_code`, `stdout`, `stderr` | integer, string, string | Setup command result |

Table: env_init failure reasons

| reason | Description |
|---|---|
| `exit_code` | The command or after-capture failed; inspect output and fix the command |
| `timed_out` | The command timed out; raise `timeout_sec` or simplify it |
| `cancelled` | The call was interrupted |
| `capture_failed` | The command exited 0 but its environment could not be captured |

## Long-running execution (jobs)

Run long-running commands, such as builds and log monitoring, as background jobs.

```mermaid
---
title: Job states
---
stateDiagram-v2
    direction LR
    [*] --> running : job_start
    note right of running
        job_stop (signal other than kill)
        returns to running
    end note
    running --> ended : command ends
    running --> ended : job_stop, timeout, backscratcher exits
    ended --> [*] : more than 50 finished jobs<br/>(earliest ended first),<br/>or backscratcher exits
```

Figure: Job state transitions

- Job IDs include a random 128-bit prefix (32 hex digits) per target job manager and a sequence number. Pass the entire `id` from `job_start`. Check `job_list` after a disconnect. Update the target and scripts that extract sequence numbers. Old IDs do not identify new jobs.
- Input and output use either pipes (the default) or a pseudo-terminal (`pty: true`).
- Standard output and standard error are merged into a single stream and stored after conversion to UTF-8 (`offset` and `output_bytes` are byte counts of the converted UTF-8).
- The output ring buffer retains at least the most recent four times `--max-output` (256 KiB by default) and discards older output beyond that.
- Up to 50 finished jobs are retained, the ones that ended most recently. When a job ends, the excess is discarded, earliest ended first. Running jobs are never discarded. A tool called with the ID of a discarded job returns a `not found` error.
- When the `backscratcher` process exits (for example, on SSH disconnection), all running jobs are stopped.

### job_start

Starts a command in the background and returns its job status immediately. It accepts the same arguments as [`exec_run`](#exec_run) plus the following (`timeout_sec` has no limit when omitted or `0`; a specified value is at most `--max-timeout`, and a larger one is an error).

When the number of running jobs has reached `--max-jobs` (default `32`; `0` means no limit), the call does not start a process and fails at once, without waiting.  
Pseudo-terminal jobs are included; finished jobs are not counted.

```text
too many running jobs (32/32, --max-jobs); stop one with job_stop: job-0123456789abcdef0123456789abcdef-3 (make test), job-0123456789abcdef0123456789abcdef-7 (tail -f /var/log/syslog)
```

The two numbers in parentheses are how many jobs are running and the value of `--max-jobs`.  
Running jobs are listed in start order as `job id (command)`. A command longer than 60 characters is cut there with `...` appended, and jobs past the first 10 are followed by `, and N more (see job_list)`.

Table: Arguments specific to job_start

| Argument | Type | Required | Description |
|---|---|---|---|
| `stdin_open` | boolean | | Keep standard input open so input can be sent later with [`job_write`](#job_write) (`stdin`, if specified, is sent first) |
| `pty` | boolean | | Start with a pseudo-terminal |
| `cols` | integer | | Number of terminal columns for `pty` (`120` when omitted; at most `1024`, larger values are an error) |
| `rows` | integer | | Number of terminal rows for `pty` (`40` when omitted; at most `1024`, larger values are an error) |

#### Pseudo-terminal (pty)

With `pty: true`, the command is started attached to a pseudo-terminal. Use it for programs that require a terminal (`sudo`, `ssh`, REPLs, `top`, programs that buffer output when connected to a pipe, and so on).

Table: Pseudo-terminal

| Item | Linux | Windows |
|---|---|---|
| Implementation | pty (creates a new session and sets the controlling terminal) | ConPTY (Windows 10 1809 / Windows Server 2019 or later) |
| Environment variables | Sets `TERM` to `xterm-256color` if unset | Unchanged |
| PowerShell | | Started without `-NonInteractive` (`Read-Host` and similar commands work) |

- Standard output and standard error are merged as terminal output, and input remains open.
- If descendant processes keep the terminal open after the command exits, the terminal is closed after waiting up to 3 seconds.
- Output is also fed to a virtual terminal emulator (`charm.land/cvt`), allowing `job_read` with `screen: true` to return the current screen. The virtual terminal also responds to terminal queries such as cursor position requests.

The output schema is [Job status](#job-status).

### job_read

Reads job output starting from the specified offset and returns it along with the current job status.

Table: Arguments of job_read

| Argument | Type | Required | Description |
|---|---|---|---|
| `id` | string | Yes | Job ID |
| `offset` | integer | | Read start offset (cumulative bytes from the start, the previous `next_offset` when continuing, or a negative value to count backward from the end) |
| `max_bytes` | integer | | Maximum bytes to read (defaults to and at most `--max-output`; larger values are an error) |
| `wait_sec` | integer | | Maximum seconds to wait (at most 300 seconds, larger values are an error; returns immediately when the job finishes) |
| `until` | string | | Wait until new output after `offset` matches this regular expression. Matched against that new output and up to 64 KiB before it (not before `offset`). Requires `wait_sec` of 1 or more; without it the call is an error |
| `idle_ms` | integer | | After output arrives, wait until no new output is produced for this many milliseconds (at most `--max-timeout`, larger values are an error). Requires `wait_sec` of 1 or more; without it the call is an error. When `until` is also given, only `until` is used |
| `raw` | boolean | | For `pty` jobs, return raw output without stripping terminal control sequences |
| `screen` | boolean | | For `pty` jobs, return the current terminal screen instead of stream output |

When the request has a `progressToken` and `job_read` waits with `wait_sec`, it sends `notifications/progress` once per second while it waits.  
`progress` is the elapsed seconds, `total` is the seconds it waits (`wait_sec`, at most 300), and `message` says it is waiting.  
A call that does not wait, or that has no `wait_sec`, sends none.

When only `wait_sec` is specified, `job_read` returns as soon as new output arrives after `offset`.  
To wait for the job to end, call it again with `next_offset` as `offset` until `status.running` is `false`.  
For `pty` jobs, output is cleaned up as follows before returning (`until` is also matched against the cleaned text); specify `raw: true` to receive unprocessed output.  
Without `raw`, the `wait_sec`-only wait and the `idle_ms` wait also judge changes in the cleaned text, so output that consists only of terminal control sequences (such as the terminal modes that Windows ConPTY sends before the program writes) does not end them.  
With `screen: true`, control sequences change the screen too, so both matching `until` and judging the waits use the output before the cleanup.

- ANSI escape sequences for colors, cursor movement, window titles, and similar controls are stripped.
- CRLF is normalized to LF, and when a bare CR overwrites earlier text on the same line (such as progress bars), only the final content of the line is kept.
- Backspaces erase the preceding character, and control characters other than tab and newline are stripped.
- If an escape sequence is split at the end of a chunk, output up to just before that sequence is returned and `next_offset` is set to the start of the sequence.

Table: Output of job_read

| Output | Type | Description |
|---|---|---|
| `status` | object | [Job status](#job-status) |
| `matched` | boolean | `true` when the `until` regular expression matched |
| `output` | string | Output read |
| `next_offset` | integer | Offset for the next read |
| `more` | boolean | `true` when unread output remains after `next_offset` |
| `dropped` | integer | Bytes before `offset` that were discarded from the ring buffer |
| `cursor_row`, `cursor_col` | integer | Cursor row and column when `screen: true` is set (0-based) |

#### Screen state (screen)

With `screen: true`, for full-screen programs such as `top`, `vi`, and `less`, `output` returns the current terminal screen (`rows` lines with trailing spaces stripped, joined by newlines), and `cursor_row` and `cursor_col` return the cursor position.  
`offset` and `max_bytes` are ignored, and the screen state and cumulative byte count (`next_offset`) are captured once the wait conditions (`wait_sec`, `until`, `idle_ms`) are met (returns an error for non-`pty` jobs).

```json
{"id": "job-0123456789abcdef0123456789abcdef-3", "screen": true, "wait_sec": 5, "idle_ms": 500}
```

### job_write

Sends input to a job started with `stdin_open` or `pty`. It can also close standard input or resize a PTY terminal.

Table: Arguments of job_write (at least one of `input`, `close`, or `cols` and `rows` is required)

| Argument | Type | Required | Description |
|---|---|---|---|
| `id` | string | Yes | Job ID |
| `input` | string | | Text to send (no newline is added automatically; include a trailing `\n` to send a line) |
| `close` | boolean | | Close standard input after sending `input` (for `pty` jobs, sends Ctrl-D on Linux and Ctrl-Z + Enter on Windows) |
| `cols`, `rows` | integer | | Resize the terminal of a `pty` job (both are required; at most `1024` each, and larger values are an error that leaves the terminal size unchanged) |

Table: Output of job_write

| Output | Type | Description |
|---|---|---|
| `status` | object | [Job status](#job-status) |
| `bytes_written` | integer | Bytes written (after encoding conversion) |

`input` is converted to the `stdin_charset` specified at `job_start` before being sent.  
A new `input` is sent after the earlier input (including `stdin` from `job_start`) has been written. Waiting for the earlier input and writing the new `input` take at most 10 seconds together.  
If the earlier input is still not written when those 10 seconds end, the call sends nothing and fails with the following error. `N` is the number of bytes still being written, after encoding conversion.

```text
the previous input is still being written (N bytes pending); retry after the process reads it, or close stdin with close
```

`close` while a write is in progress reserves EOF and returns at once.  
The reserved EOF is sent after that input has been written; `status.stdin_open` stays `true` until then.  
When `input` and `close` are set together, `close` is handled differently in two cases:

- A timeout after a write was attempted (including an earlier input that is not yet written): `close` is reserved and the call returns the `input` error.
- A check before the write fails (for example, `input` contains a character that `stdin_charset` cannot represent): nothing runs, and `close` is not reserved. The terminal size is not changed either. The charset conversion error ends with `close was not applied`.

When the call is canceled, it stops waiting for the earlier input and returns the cancellation error. It sends nothing and does not stop input that is already being written. If `close` was also set, its EOF is reserved.

If the process does not finish reading the input within 10 seconds, the rest continues to be written in the background and the call returns the following error.

```text
the process did not read its input within 10s; the rest is written in the background (send close to add EOF after it)
```

`job_stop` when it ends the process (`kill`), and the end of the job, close standard input without waiting for the write to finish. On a pseudo-terminal the pending input is dropped and EOF is not written to the terminal.

For `pty` jobs, send control keys as characters (Ctrl-C is `\u0003`, Ctrl-D is `\u0004`, Esc is `\u001b`, and Up arrow is `\u001b[A`).

```json
{"id": "job-0123456789abcdef0123456789abcdef-3", "input": "y\n"}
```

```json
{"id": "job-0123456789abcdef0123456789abcdef-4", "input": "\u0003"}
```

### job_stop

Sends a signal to a job or kills its entire process tree, waits for it to terminate, and returns its status.

Table: Arguments of job_stop

| Argument | Type | Required | Description |
|---|---|---|---|
| `id` | string | Yes | Job ID |
| `signal` | string | | `kill` (default), or on Linux `interrupt`, `terminate`, `hangup`, `quit`, `stop`, `continue`, `usr1`, `usr2` (`interrupt` is also available on Windows for `pty` jobs) |
| `wait_sec` | integer | | Seconds to wait for termination (`5` when omitted; at most `--max-timeout`, larger values are an error) |

Table: Signals of job_stop

| signal | Behavior |
|---|---|
| `kill` | Kills the job together with its descendant processes ([How processes are ended](development.md#how-processes-are-ended)) |
| `interrupt` (`pty` jobs) | Sends Ctrl-C to the terminal (both Linux and Windows) |
| Others (Linux) | Sends the signal to the job's process group |

Signals other than `kill` may not terminate the process, so check `status.running` in the result. Sending `kill` to an already finished job is not an error, whereas other signals return an error.

For how `signal` and `timed_out` of the returned status are set, see [Job status](#job-status).

### job_list

Returns the status of all jobs started in the current session, in the order they were started.

Table: Arguments of job_list

| Argument | Type | Required | Description |
|---|---|---|---|
| `offset` | integer | | Number of entries to skip (pass the previous `next_offset` to continue) |

Table: Output of job_list

| Output | Type | Description |
|---|---|---|
| `jobs` | object[] | Array of [Job status](#job-status) |
| `truncated` | boolean | `true` when stopped at the output limit |
| `next_offset` | integer | Continuation position when truncated |

When `bridge` or `session` has restored the connection with `--reconnect`, jobs that ran on the target do not return and are absent from `job_list`. The error text of `job_read` and the like for such a job says that it may have ended because the connection was lost ([Reconnect](client.md#reconnect---reconnect)).

### Job status

Table: Job status

| Field | Type | Description |
|---|---|---|
| `id` | string | Job ID |
| `command` | string | Command executed (for `argv`, the arguments joined by spaces) |
| `pid` | integer | Process ID |
| `pty` | boolean | `true` for a pseudo-terminal job |
| `running` | boolean | `true` while running |
| `stdin_open` | boolean | `true` while standard input is not yet closed, including while EOF is reserved and not yet sent |
| `exit_code` | integer | Exit code (present only after the job has ended) |
| `timed_out` | boolean | `true` when `timeout_sec` of `job_start` stopped the job |
| `signal` | string | Last signal `job_stop` sent while the job was running, including `kill`. `job_stop` on a job that has already ended does not change it |
| `output_charset` | string | Original encoding when output was converted from a non-UTF-8 encoding |
| `error` | string | Error that occurred while waiting for the process (normally omitted) |
| `started_at` | string | Start time (RFC 3339) |
| `ended_at` | string | End time (RFC 3339; present only after the job has ended) |
| `output_bytes` | integer | Cumulative output bytes produced so far |

`timed_out` and `signal` tell why a job ended.

- `timed_out: true` means `timeout_sec` of `job_start` stopped the job. A later `job_stop` leaves `timed_out` as `true` and does not change `signal`. `signal` is present only when `job_stop` had sent a signal such as `interrupt` before the timeout.
- `signal` is the last signal `job_stop` sent while the job was running. Omitting `signal` or passing `kill` both record `kill`. `job_stop` on a job that has already ended does not change `signal`.
- When neither is set, the command exited on its own. Read `exit_code`.

## File operations

### fs_list

Returns the entries of a directory sorted by name. Symbolic links are reported as links without following their targets.

Table: Arguments of fs_list

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | | Directory path (the working directory when omitted) |
| `max_entries` | integer | | Maximum number of entries (`1000` when omitted, at most `10000`; larger values are an error) |
| `offset` | integer | | Number of entries to skip (pass the previous `next_offset` to continue) |

Table: Output of fs_list

| Output | Type | Description |
|---|---|---|
| `path` | string | Absolute path of the directory |
| `entries` | object[] | Array of entries (`name`, `type` [`file`/`dir`/`symlink`/`other`], `size`, `mode`, `mod_time` [RFC 3339]) |
| `truncated` | boolean | `true` when truncated at `max_entries` or the output limit |
| `next_offset` | integer | Continuation position when truncated |

The directory is read in batches, and cancellation of the call is checked after each batch and for each entry. A cancelled call returns the cancellation error, not a partial listing. The attributes of entries skipped by `offset` are not fetched.

### fs_stat

Returns the attributes of a file or directory.  
For a symbolic link, it returns the attributes of the link itself by default, and those of what it points to with `follow` (like `stat -L`). On Windows, `follow` also follows junctions.  
The target of a symbolic link (`link_target`) is returned either way.

Table: Arguments of fs_stat

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | Target path |
| `follow` | boolean | | Follow a link and return the attributes of what it points to; an error if that does not exist (`exists: false` with `missing_ok`) |
| `missing_ok` | boolean | | Succeed with `exists: false` when the path does not exist (same meaning as `missing_ok` of [`fs_remove`](#fs_remove)). Without it, a missing path is an error |

Table: Output of fs_stat

| Output | Type | Description |
|---|---|---|
| `path` | string | Absolute path |
| `exists` | boolean | Whether the path exists. It is `false` only with `missing_ok`, and `entry` and `available_bytes` are then omitted |
| `entry` | object | Attributes (same format as elements of [`fs_list`](#fs_list)) |
| `link_target` | string | Target of a symbolic link (also returned when `follow` finds nothing at the target) |
| `available_bytes` | integer | Free space available to the connected user on the file system containing the path (omitted when unavailable); use it before placing large files |

### fs_du

Adds up the disk usage of a directory tree like `du`. It returns a total for each directory (`entries`) and for the root (`total`). It is read-only and is also published in the default read-only mode.

Table: Arguments of fs_du

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | Root of the tree to add up. Checked as a read ([Path checks](#path-checks)). A symbolic link to a directory is followed, as in the [search](#search) tools |
| `depth` | integer | | Depth of the directories listed in `entries`, the root being `0` (`1` when omitted, at most `10`; larger values are an error). Every depth is still added up |
| `top` | integer | | Number of entries to return, largest first (`20` when omitted, at most `1000`; larger values are an error) |
| `apparent` | boolean | | `true` counts the apparent size (the file length). By default it counts the blocks actually used (the default of `du`). Always treated as `true` on Windows |
| `cross_filesystems` | boolean | | `true` enters other file systems. By default it does not (like `du -x`). It changes nothing on Windows |
| `timeout_sec` | integer | | Time limit of the count in seconds. The server command timeout (`--timeout`) when omitted, at most `--max-timeout` (larger values are an error) |

Table: Output of fs_du

| Output | Type | Description |
|---|---|---|
| `path` | string | Absolute path of the root |
| `entries` | object[] | `path`, `bytes`, `files`, and `dirs` of each directory down to `depth` (the root included), each the sum of everything below it. The `top` largest by `bytes` (ties by path) |
| `total` | object | The sum of the root (`bytes`, `files`, `dirs`) |
| `incomplete` | boolean | `true` when the time ran out and the count stopped. The values are those reached |
| `errors` | integer | Number of directories and files that could not be read, including directories the read policy refused. The first 5 paths are in `warnings` |
| `apparent` | boolean | How bytes were counted (`true` apparent size, `false` blocks used) |
| `warnings` | string[] | The paths that could not be read, with the reason |

- `files` counts the entries that are not directories (regular files, symbolic links, and others), and `dirs` the directories below (not the directory itself). `bytes` includes the size of each directory itself.
- Symbolic links (including Windows junctions and reparse points) are not followed; the size of the link itself is counted. Only a root that is a symbolic link is followed.
- On Linux and macOS, hard links to the same file (device and inode) are counted once. On Windows, hard links are not detected, so each link to the same file is counted. `bytes` on Windows is the apparent size.
- A directory below the root that the read policy refuses is not counted and is included in `errors`. When `path` is a regular file, that file is counted in `total` and `entries` is empty.
- The time limit and cancellation are checked each time a directory is read and for each entry in it. A cancelled call returns the cancellation error, not a partial count.
- It works on all operating systems.

```json
{"path": "/var/log", "depth": 2, "top": 10}
```

### data_query

Reads a JSON, JSONL, YAML, CSV, TSV, or INI file and queries it with a jq expression. It is read-only and is also published in the default read-only mode.

Table: Arguments of data_query

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | File to read. Checked as a read ([Path checks](#path-checks)) |
| `query` | string | | jq expression (`.` when omitted) |
| `format` | string | | `auto` (when omitted), `json`, `jsonl`, `yaml`, `csv`, `tsv`, `ini`. `auto` decides by extension (`.json`, `.jsonl` and `.ndjson`, `.yaml` and `.yml`, `.csv`, `.tsv`, `.ini` and `.conf` and `.cfg`); when the extension does not decide, the file is JSON if it reads as JSON and YAML otherwise |
| `header` | boolean | | CSV and TSV: use the first row as the keys (`true` when omitted) |
| `max_results` | integer | | Maximum number of results to return (`100` when omitted, at most `10000`; larger values are an error) |

Table: Output of data_query

| Output | Type | Description |
|---|---|---|
| `format` | string | The format the file was read as |
| `results` | array | The values the jq expression produced |
| `count` | integer | Number of results returned |
| `truncated` | boolean | `true` when the result stopped at the number of results or the output limit |

The input of the jq expression depends on the format.

Table: Input of data_query

| Format | Input of the jq expression |
|---|---|
| JSON | The value of the document |
| JSONL | An array of the value of each line (empty lines are skipped; a line that cannot be read is an error naming its line number) |
| YAML | The value when there is one document, an array of the values when there are several, `null` when there is none. Keys are strings. Timestamps are RFC 3339 strings |
| CSV and TSV | With `header: true`, an array of objects keyed by the header; with `false`, an array of arrays of strings. Values stay strings. With `header: true`, a row whose field count differs from the header is an error |
| INI | An object keyed by section name whose values are objects of the keys and values in the section. Values stay strings. See below the table for how the file is read |

- In INI, keys before the first section go to the top level. A repeated key takes the later value, and sections of the same name are merged. The separator between a key and its value is `=` (`:` when there is no `=`). Lines starting with `;` or `#` are comments and are ignored.
- The file must be a regular file of at most 32 MiB; a larger file is an error. A UTF-8 BOM is skipped.
- jq `$ENV` and `env` return an empty value, and `input` and `inputs` are errors. Nothing outside the file (environment variables, other files) can be read.
- Evaluation stops, with an error, on cancellation of the tool and after a time limit of 30 seconds.
- jq is evaluated by [gojq](https://github.com/itchyny/gojq), so details can differ from the jq program.
- It works on all operating systems.

```json
{"path": "/etc/app/config.yaml", "query": ".servers[] | select(.port > 8000) | .name"}
```

### sqlite_query

Queries a SQLite database read-only. It is also published in the default read-only mode.

Table: Arguments of sqlite_query

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | Database file. Checked as a read ([Path checks](#path-checks)) |
| `sql` | string | | One read statement. The schema is returned when omitted |
| `params` | array | | Values for the `?` placeholders (strings, numbers, booleans, `null`) |
| `max_rows` | integer | | Maximum number of rows to return (`100` when omitted, at most `10000`; larger values are an error) |
| `row_counts` | boolean | | When returning the schema, count the rows of each table (`false` when omitted; slow on large tables) |

Table: Output of sqlite_query

| Output | Type | Description |
|---|---|---|
| `tables` | object[] | The schema when `sql` is omitted: `name`, `type`, `tbl_name`, and `sql` of `sqlite_schema`. With `row_counts: true`, tables also have `row_count` |
| `columns` | string[] | Column names when `sql` is given |
| `rows` | array[] | Each row is an array of values. A BLOB is a string of its size and the first 16 bytes in hex (`blob(4 bytes) 0x00010203`) |
| `count` | integer | Number of rows (schema objects for the schema) returned |
| `truncated` | boolean | `true` when the result stopped at the number of rows or the output limit |
| `immutable` | boolean | `true` when the database was opened with `immutable=1` (see below) |

- The database is opened with `mode=ro` and `PRAGMA query_only` is turned on. The SQLite authorizer also denies every operation other than reading. It allows `SELECT`, reading columns, functions, recursion, and read-only `PRAGMA`s (`table_info`, `index_list`, `foreign_key_list`, `user_version`, `page_count`, and so on).
- A statement other than a read statement (`SELECT`, `WITH`, `VALUES`, `EXPLAIN`, a read-only `PRAGMA`) and several statements are errors.
- `ATTACH` is not allowed, because reading another file would bypass the path check. The `modernc.org/sqlite` driver does not expose `SQLITE_LIMIT_ATTACHED`, so it is stopped by checking the first word of the statement and by the authorizer. `load_extension` is also denied.
- When a WAL database cannot be opened with `mode=ro` because its `-shm` file cannot be created, it is opened again with `immutable=1` and the result has `immutable: true`. Changes still in the WAL are not in the result.
- A query stops, with an error, on cancellation of the tool and after a time limit of 30 seconds.
- A database at a path that does not exist is not created.
- It works on all operating systems.

```json
{"path": "/var/lib/app/app.db", "sql": "SELECT name FROM users WHERE id > ?", "params": [10], "max_rows": 20}
```

### fs_read

Reads a file. Depending on the arguments, it operates in one of four modes.

Table: How fs_read reads

| Mode | Selection | Typical use |
|---|---|---|
| Line range (text) | Specify `line_start` (`content_encoding: "text"`) | Reading a specific line range of source code or logs |
| Byte range (text) | Omit `line_start` (`content_encoding: "text"`) | Reading from the start, a byte offset, or the tail with a negative `offset` |
| Byte range (base64) | Specify `content_encoding: "base64"` | Reading raw binary files |
| Last lines (text) | Specify `tail_lines` (`content_encoding: "text"`) | Reading the last few lines of a log |

The same read is available through the MCP Resource Template `backscratcher://file/{path}` (from the start up to the output limit; see [File Resource Template in the Reference](reference.md#file-resource-template)).

Table: Arguments of fs_read

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | File path |
| `content_encoding` | string | | How `content` is written: `text` (default, decoded with `charset`) or `base64` (the bytes as they are) |
| `charset` | string | | Encoding in `text` mode (`auto` when omitted; see [Specifying encodings](#specifying-encodings)) |
| `line_start` | integer | | First line to read (1-based; a negative value is an error). A non-negative `offset` and `max_bytes` are ignored. Combining it with a negative `offset` is an error |
| `max_lines` | integer | | Number of lines to read (`2000` when omitted; at most `100000`, larger values are an error) |
| `line_numbers` | boolean | | Prefix each line with a 6-digit right-aligned line number and a tab (only with `line_start` or `tail_lines`) |
| `tail_lines` | integer | | Return the last `N` lines of the file (at most `100000`, larger values are an error; `text` only; combining it with `line_start` or `offset` is an error). See below the table for details |
| `offset` | integer | | Starting byte offset (`0` when omitted). A negative value is a position from the end (the same meaning as `offset` of `job_read`; see below the table for details) |
| `max_bytes` | integer | | Maximum bytes to read (up to the output limit when omitted; at most the output limit (3/4 of it for `base64`), larger values are an error). In `text`, a width that cannot hold one whole character at the position is an error |

Table: Output of fs_read

| Output | Type | Description |
|---|---|---|
| `path` | string | Absolute path |
| `size` | integer | File size the file system reports (bytes). `0` for files that report no size, such as those in `/proc` |
| `content_encoding` | string | `text` or `base64` |
| `charset` | string | Encoding used in `text` mode (can be passed to `fs_write` to preserve the format) |
| `bom` | boolean | `true` when the file starts with a BOM (the BOM itself is not included in `content`) |
| `newline` | string | Line ending style in `content` (`lf`, `crlf`, `cr`, `mixed`) |
| `content` | string | Content read |
| `eof` | boolean | `true` when reading stopped at the end of the file. When the requested range ends exactly at the end, it is `false`, and the next read returns an empty `content` with `true` |
| `next_offset` | integer | Byte offset for the next read in byte range mode, measured from the start of the file (0 or greater). After a negative `offset`, pass this value unchanged as the next `offset` |
| `next_line` | integer | Next line to request in line range mode (`line_start` or greater; only when `eof: false`) |
| `truncated` | boolean | `true` only when the output limit cut the range that was asked for (see below the table for details) |
| `sha256` | string | SHA-256 of the whole file (lowercase hex, 64 characters). Returned only when the call read the file from its start to its end (see below the table for the conditions) |

- `fs_read` reads regular files only. Directories, named pipes (FIFOs), sockets, and devices return an error without being opened. The type is checked again after opening, so a path replaced in between is not read. The error has the form `<path> is <kind>; fs_read reads regular files only` (for example `/dev/null is a character device; fs_read reads regular files only`).
- The end of the file is determined by reading, not by `size`. Files that report size `0`, such as those in `/proc`, are read to their end, and a file appended to between reads is read including the appended part.
- In `text` mode, `fs_read` reads up to `--max-output` measured after conversion to UTF-8. In line range mode, it returns complete lines up to the limit; if a single line exceeds the limit, that line is truncated and `next_line` advances to the following line. The part beyond the limit is discarded as it is read, so even a large file without newlines takes memory on the order of `--max-output`.
- In `base64` mode, it reads up to 3/4 of `--max-output` (48 KiB by default) so that the base64-encoded size fits within `--max-output`.
- In line range mode and with `tail_lines`, `truncated` is also `true` when part of a returned line could not be kept within the output limit (including the bytes of a multibyte character cut at the limit and dropped). The same applies to a line that is exactly the length of the limit, so that only its newline is left out.
- A read without `max_bytes` asks for "up to the output limit", so stopping there leaves `truncated` as `false`. `eof: false` and `next_offset` show that the file goes on. The exception is a file in an encoding such as Shift_JIS whose text exceeds the output limit after conversion to UTF-8: `truncated` is then `true`. In this case too, reading continues from `next_offset`.
- Line range mode counts the lines it returns until `max_lines` is reached. Very large values of `line_start` and `max_lines` work without overflow. A `line_start` beyond the last line returns an empty `content` with `eof: true`.
- In a `text` byte range, when not even one whole character at the given position fits in `max_bytes`, the call returns an input error and the position does not advance. The message names the smallest width needed (for example `max_bytes 1 is too small for the character at offset 0 (3 bytes); use at least 3`). Calling again from the same position with a wider `max_bytes` restores the character correctly.
- Cancelling the call stops the read and returns the cancellation error, not a partial result (the open file is closed).
- The line number prefix added by `line_numbers: true` (`     12\t`) is not part of the file content; do not include it when passing text to `fs_edit` or `fs_write`.
- `sha256` is computed from the raw file bytes (before charset conversion and BOM removal) and is returned for both `text` and `base64`. The value can be passed as `expect_sha256` to a following `fs_write` or `fs_edit`. For a large file read in parts, take the value from [`fs_manifest`](#fs_manifest).
- `sha256` is returned only when one call read the file from its start to its end, with `eof` being `true` and the result not `truncated`. The following reads omit it.
    - A read that does not begin at the start: `line_start` other than 1, an `offset` other than the start, or `tail_lines`. A negative `offset` counts as the start only when its absolute value is at least the file size, so that reading starts at byte 0.
    - A read that does not reach the end: this includes a read whose `max_bytes` equals the file size, because its `eof` is `false`. The following empty read also omits it, because it is not from the start.
- `tail_lines` scans the file backward from its end, so a large log is cheap. The scan covers about the last 32 MiB. When it does not find `N` lines there, fewer than `N` lines are returned and `truncated` is set to `true`; if there is no newline within 1 MiB of the position where the scan stopped, the first line starts in the middle. With `line_numbers`, lines carry their numbers in the file. When the lines do not fit the output limit, the oldest are dropped and `truncated` is set to `true`. The result has `eof: true` and returns neither `next_line` nor `next_offset`. A file that reports no size (such as one in `/proc`) and UTF-16 are read from the start, keeping the last `N` lines.
- A negative `offset` starts at `-offset` bytes before the end. When the absolute value is at least the file size, reading starts at byte 0. In `text` mode, an incomplete character at that position is skipped (including UTF-8 and Shift_JIS). `base64` does not skip it and returns the bytes as they are. `next_offset` is always a position from the start of the file.
- A negative `offset` returns an error in the following cases.
    - Combined with `line_start`: `offset: a negative offset cannot be combined with line_start`
    - A file that reports no size (such as one in `/proc`, where `size` is 0 but there is content): `offset: a negative offset needs a file that reports its size`. An empty file whose size is 0 does not return this error.

```json
{"path": "/var/log/nginx/error.log", "line_start": 1, "max_lines": 200}
```

```json
{"path": "/var/log/app.log", "offset": -65536}
```

```json
{"path": "/var/log/app.log", "tail_lines": 100, "line_numbers": true}
```

```json
{"path": "C:/work/script.bat", "charset": "shift_jis", "line_start": 1}
```

```json
{"path": "C:/tools/app.exe", "content_encoding": "base64", "offset": 0}
```

### fs_write

Writes to a file. To modify part of an existing file, prefer [`fs_edit`](#fs_edit) over `fs_write`, which resends the entire file.

Table: Arguments of fs_write

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | File path |
| `content` | string | Yes | Content to write |
| `content_encoding` | string | | How `content` is given: `text` (default, encoded with `charset`) or `base64` (the bytes as they are) |
| `charset` | string | | Encoding in `text` mode (`utf-8` when omitted; `auto` cannot be specified) |
| `newline` | string | | Line ending conversion in `text` mode: `keep` (default, no conversion), `lf`, `crlf`, `cr`, `mixed` (same as `keep`). `lf`, `crlf`, and `cr` also convert lone CR |
| `bom` | boolean | | Prepend a BOM (only for `utf-8`, `utf-16le`, and `utf-16be`, and only when writing from the start of the file) |
| `mode` | string | | `overwrite` (default), `append`, `create` |
| `offset` | integer | | Byte offset to start writing at (overwrites only the written byte range without truncating the file) |
| `make_dirs` | boolean | | Create missing parent directories (see below the table for their mode) |
| `perm` | string | | Octal permissions for a newly created file (for example `0600`; `0644` by default; ignored on Windows) |
| `atomic` | boolean | | Write to a temporary file and replace by renaming (only with `mode: "overwrite"` and no `offset`) |
| `mod_time` | string | | Modification and access time to set after a successful write. RFC 3339 (e.g. `2026-11-01T09:00:00+09:00`). See below the table for the range and the errors |
| `expect_sha256` | string | | SHA-256 of the current whole file (64 hex digits; comparison is case-insensitive). On a mismatch the file is not written. Omitted or empty means the check is not performed (see below the table for when it is checked and the errors) |

Table: mode and offset of fs_write

| mode | Without `offset` | With `offset` |
|---|---|---|
| `overwrite` (default) | Creates the file if missing; otherwise truncates and rewrites the entire file | Creates the file if missing; overwrites only the written length starting at `offset` without truncating |
| `append` | Creates the file if missing; otherwise appends to the end | Not allowed (error) |
| `create` | Creates the file if missing; returns an error if it already exists | Creates the file if missing and writes from `offset` (error if it already exists) |

Unlike omitting `offset`, specifying `offset: 0` does not truncate the file. Writing at an `offset` past the end of the file fills the gap with zero bytes.  
In `text` mode, line ending conversion, encoding conversion, and BOM insertion are performed in that order. If the content contains characters that cannot be represented in `charset`, `fs_write` returns an error indicating the character and its position without modifying the file.

On Linux, the mode of the directories that `make_dirs` creates is `0755` less the umask (`0755` with `umask 022` and `002`, `0750` with `027`, `0700` with `077`). On Windows they inherit the access rules of the parent folder.

`expect_sha256` is checked whatever the value of `mode` and with or without `offset`, before the write and before `--confirm`. The following cases return an error without writing.

- The value differs: `file changed: sha256 is <current>, expected <specified>` (`<current>` is lowercase; `<specified>` is the string that was passed)
- The file is missing: `expect_sha256: file does not exist`
- The value is not 64 hex digits: `expect_sha256: must be 64 hexadecimal characters`
- Combined with `mode: "create"`: the same error as `create` without `expect_sha256` when the file exists, and `expect_sha256: file does not exist` when it is missing (neither call creates the file)

The check detects a change and does not lock the file. A change between the check and the write is not prevented.

`mod_time` accepts fractional seconds and a time zone (e.g. `2026-11-01T00:00:00.123456789Z`). The range is `1677-09-22T00:00:00Z` through `2262-04-11T00:00:00Z` in UTC, inclusive, and the precision depends on the file system.  
An unparseable `mod_time` returns `invalid mod_time "<value>" (use RFC 3339, for example 2026-11-01T09:00:00Z)`.  
A value outside the range returns `invalid mod_time "<value>" (out of range: use a time between 1677-09-22 and 2262-04-11)`; both errors leave the file untouched.  
If setting the time fails after a successful write, the written content remains and the tool returns `set mod_time: <OS error>`.

#### Atomic replacement (atomic)

By default, `overwrite` rewrites the existing file in place, which preserves ownership, permissions, and hard links, but leaves partial content visible while writing or if interrupted.  
With `atomic: true` (supported by `fs_write` and `fs_edit`), the file is replaced atomically:

1. If the target path is a symbolic link, the link target is resolved so the underlying file is replaced.
2. A temporary file (`.<name>.backscratcher-tmp-<random>`) is created in the same directory, written, and flushed with `fsync`. A new file is created, as without `atomic`, with `perm` (default `0644`) less the umask.
3. On Linux and macOS, when an existing file is replaced, its permissions, owner, and group are copied to the temporary file, also when the temporary file got another owner or group, for example in a setgid directory (if ownership cannot be preserved—for example, when the file is owned by another user and `backscratcher` is not running as root—the temporary file is removed and an error is returned). On Windows they are not copied, and the ACL is inherited from the parent directory.
4. The temporary file is renamed over the target file (if the rename fails, the temporary file is removed).

ACLs, extended attributes, and hard links are not preserved. On Windows, replacing a file that another process holds open may fail.

Table: Output of fs_write

| Output | Type | Description |
|---|---|---|
| `path` | string | Absolute path |
| `bytes_written` | integer | Bytes written |
| `size` | integer | File size after writing (bytes) |
| `sha256` | string | SHA-256 of the whole file after the write (lowercase hex, 64 characters). Omitted when `offset` is set and when `mode` is `append` |

```json
{"path": "/srv/data/image.bin", "content": "AAECAw==", "content_encoding": "base64", "offset": 1048576}
```

```json
{"path": "C:/work/run.bat", "content": "@echo off\necho 完了\n", "charset": "shift_jis", "newline": "crlf"}
```

### fs_edit

Replaces exact string matches in an existing file. It automatically detects the file's encoding, BOM, and line endings and writes the file back in the same format.  
Specify either a single replacement (`old_string` and `new_string`) or multiple sequential replacements (`edits`).

Table: Arguments of fs_edit (* specify either `old_string` or `edits`)

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | File path |
| `old_string` | string | * | String to replace (must match exactly, including whitespace, indentation, and newlines) |
| `new_string` | string | | Replacement string (an empty string deletes the match) |
| `replace_all` | boolean | | Replace all occurrences (when omitted, returns an error unless `old_string` matches exactly once) |
| `edits` | object[] | * | Array of replacements (`old_string`, `new_string`, `replace_all`), applied sequentially to the result of each preceding edit |
| `charset` | string | | File encoding (`auto` when omitted) |
| `dry_run` | boolean | | Validate the replacements and generate the diff snippet without writing to the file |
| `atomic` | boolean | | Replace atomically via a temporary file (same as [`fs_write`](#atomic-replacement-atomic)) |
| `expect_sha256` | string | | SHA-256 of the current whole file (64 hex digits; comparison is case-insensitive). Checked on `dry_run` as well (see below the table for details) |

Table: Output of fs_edit

| Output | Type | Description |
|---|---|---|
| `path` | string | Absolute path |
| `replacements` | integer | Total number of replacements made |
| `lines` | integer[] | Starting line numbers of each replaced region after editing (at most 50). When `lines` has 50 entries, that count cannot tell whether more were cut |
| `snippet` | string | Line-numbered excerpt of the changes, at most 80 lines including 2 context lines around each change |
| `charset` | string | Encoding used for reading and writing |
| `bom` | boolean | Whether the file has a BOM (preserved from the original file) |
| `newline` | string | Line ending style after editing |
| `size` | integer | File size after editing (bytes) |
| `sha256` | string | SHA-256 of the edited bytes (the BOM and the encoded text that would be written; on `dry_run`, the bytes that would be written). After a successful write, pass this value as `expect_sha256` to the next `fs_edit` |
| `diff` | string | Unified diff between the text before and after the edit, with 3 lines of context (also returned for `dry_run`; see below the table for large changes) |
| `dry_run` | boolean | `true` when `dry_run` was specified |

- If any replacement fails, the file is left untouched.
- If `old_string` is not found verbatim but matches a line when leading and trailing whitespace and differences in repeated whitespace within the line are ignored, the error message reports that line number. If `old_string` matches multiple locations and `replace_all` is not set, the error reports up to 10 matching line numbers.
- In CRLF files, LF line endings in `old_string` and `new_string` match and are written as CRLF.
- Encoding is detected for the file as a whole; if re-encoding the decoded text does not reproduce the original bytes (for example, in a file with mixed encodings), `fs_edit` returns an error to prevent corruption.
- Target files are limited to 32 MiB.
- When `diff` does not fit in half of the output limit, it is cut and ends with `... (diff truncated)`. A very large change may come back as one replaced block that is not minimal.
- `expect_sha256` is checked against the bytes `fs_edit` read, before `--confirm`, with no extra read. The errors are the same as `expect_sha256` of [`fs_write`](#fs_write).
- The check detects a change and does not lock the file. A change between the check and the write is not prevented.

```json
{"path": "/etc/app/config.yml", "old_string": "  port: 8080\n", "new_string": "  port: 9090\n"}
```

```json
{"path": "src/main.c", "edits": [
  {"old_string": "#include <stdio.h>\n", "new_string": "#include <stdio.h>\n#include <string.h>\n"},
  {"old_string": "MAX_LEN 64", "new_string": "MAX_LEN 256", "replace_all": true}
]}
```

### fs_mkdir

Creates a directory (creating parent directories recursively). The mode is the same as for `make_dirs` of `fs_write` (on Linux, `0755` less the umask). If the directory already exists, it succeeds with `created: false`; if a file exists at that path, it returns an error.

Table: Arguments of fs_mkdir

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | Directory path to create |

Table: Output of fs_mkdir

| Output | Type | Description |
|---|---|---|
| `path` | string | Absolute path |
| `created` | boolean | `true` when newly created, `false` when it already existed |

### fs_move

Moves or renames a file or directory.  
Across file systems (or drives on Windows), it copies the source the same way as [`fs_copy`](#fs_copy) and then deletes the original.  
It checks the free space before copying; if the copy is cancelled or fails partway through, it removes what it created and leaves the original intact.  
Once the copy is complete, deleting the original is not stopped by a cancel, so the data is never missing from both places.

Table: Arguments of fs_move

| Argument | Type | Required | Description |
|---|---|---|---|
| `source` | string | Yes | Source path |
| `destination` | string | Yes | Destination path (the full destination path, not the parent directory) |
| `overwrite` | boolean | | Overwrite an existing file at the destination (returns an error if the destination is a directory) |
| `make_dirs` | boolean | | Create missing parent directories of the destination (with the same mode as `make_dirs` of `fs_write`) |

Table: Output of fs_move

| Output | Type | Description |
|---|---|---|
| `source` | string | Absolute path of the source |
| `destination` | string | Absolute path of the destination |
| `copied` | boolean | `true` when moved by copying and deleting across file systems |

`source` and `destination` are both checked as a write without following links ([Path checks](#path-checks)).

### fs_copy

Copies a file, or copies a directory recursively when `recursive: true` is set.

Table: Arguments of fs_copy

| Argument | Type | Required | Description |
|---|---|---|---|
| `source` | string | Yes | Source path |
| `destination` | string | Yes | Destination path (the full destination path) |
| `recursive` | boolean | | Required to copy a directory |
| `overwrite` | boolean | | Overwrite existing files at the destination (directories are merged). See below the table for symbolic links and other cases |
| `make_dirs` | boolean | | Create missing parent directories of the destination (with the same mode as `make_dirs` of `fs_write`) |

Table: Output of fs_copy

| Output | Type | Description |
|---|---|---|
| `source` | string | Absolute path of the source |
| `destination` | string | Absolute path of the destination |
| `files` | integer | Number of files copied |
| `dirs` | integer | Number of directories created |
| `symlinks` | integer | Number of symbolic links recreated |
| `bytes` | integer | Total bytes copied |

`source` is checked as a read. `destination` is checked as a write without following a link ([Path checks](#path-checks)).  
When a directory copy replaces entries inside the destination with `overwrite`, links at the replaced entries are not followed either.

File permissions and modification times and directory permissions are preserved (directory modification times are not), and symbolic links are recreated pointing to the same target. Special files other than regular files, directories, and symbolic links are skipped inside a directory; when `source` itself is a special file, the call returns an error. Specifying a destination inside the source directory returns an error.

- On Linux and macOS, the copied files and the directories created get the permissions of the source (`rwx` for owner, group, and others), whatever the umask is. Even with a strict umask such as `077`, the copy has files and directories that other users can read if the source allows it. Directories also get the owner permissions the copy needs (`0700`). This does not apply to directories that already exist or to parents created by `make_dirs`. On a file system without permissions, the copy does not fail.
- With `overwrite`, a symbolic link at the destination is replaced by the file, not written through to its target. If the source is a directory and the destination has a file or symbolic link of the same name, the copy fails.
- Before copying, the total size of the source files is compared with the free space at the destination; if it does not fit, nothing is written and an error is returned.
- When the request has a `progressToken`, `notifications/progress` is sent during the copy. `progress` is the number of bytes copied, `total` is the total bytes of the regular files counted before the copy, and `message` is the name of the file being copied (the last element of its path). The first notification is sent at once and the others at most once per second; the notification at the end of the copy is sent regardless of the interval. A copy that fails or is cancelled sends no notification at the end.
- Cancellation of the call is checked between files and while writing a file (every 1 MiB).
- When the copy stops early through a cancel or an error, the files, directories and symbolic links this call created are removed, newest first.
- An existing file replaced with `overwrite` is written to a temporary file in the same directory (`.<name>.backscratcher-tmp-<random>`) and then renamed over it. If the copy stops before the rename, the original file remains; a file already renamed stays replaced.

### fs_symlink

Creates a symbolic link in an existing directory. The call fails if the parent directory is missing. Use [`fs_mkdir`](#fs_mkdir) first if needed.

Table: Arguments of fs_symlink

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | Path of the link to create |
| `target` | string | Yes | Literal link text. Supply a relative or absolute path with `/` separators. Windows converts `/` to `\` |
| `overwrite` | boolean | | Remove an existing file or link at `path` before creating the link. By default, any existing entry causes an error |

Table: Output of fs_symlink

| Output | Type | Description |
|---|---|---|
| `path` | string | Absolute path of the created link |
| `target` | string | Link text as written (after separator conversion on Windows) |
| `replaced` | boolean | `true` only when an existing entry was replaced |

- A directory at `path` causes an error even with `overwrite`. For a link to a directory, `overwrite` replaces the link itself.
- `path` is checked as a write without following a link ([Path checks](#path-checks)). The tool leaves `target` unchecked. A write through the link checks the resolved path at the time of the write.
- The default read-only mode (without `--allow-write`) hides this tool.
- Windows requires administrator privileges on the target or Developer Mode. If the user lacks the privilege, the tool returns this guidance with the OS error.

### fs_remove

Deletes files, symbolic links, and directories. Deleting the root of a file system (`/`, `C:\`, and so on) or the home directory of the user running `backscratcher` is refused.

Table: Arguments of fs_remove

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | Path to delete (for a symbolic link, deletes the link itself) |
| `recursive` | boolean | | Required to delete a non-empty directory |
| `missing_ok` | boolean | | Do not return an error if the target does not exist |

A `recursive` removal checks for cancellation of the call before each entry. Entries removed before the cancel stay removed.

`path` is checked as a write without following a link ([Path checks](#path-checks)).  
A link placed inside the allowed directories that points outside can therefore be deleted, and only the link is deleted. A link placed outside them cannot be deleted, even when it points inside.  
When a directory is deleted with `recursive`, the directory is checked and the entries below it are not checked one by one.

Table: Output of fs_remove

| Output | Type | Description |
|---|---|---|
| `path` | string | Absolute path |
| `removed` | boolean | `true` when deleted (`false` when missing with `missing_ok`) |
| `type` | string | Type of entry deleted (`file`, `dir`, `symlink`, `other`) |

### fs_chmod

Changes the mode of an existing file or directory. Not registered on Windows.

Table: Arguments of fs_chmod

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | Path to change. A symbolic link changes the mode of the target |
| `perm` | string | Yes | Octal mode, the same form and range as `perm` of `fs_write` (for example `0755`) |

Table: Output of fs_chmod

| Output | Type | Description |
|---|---|---|
| `path` | string | Absolute path of the argument (for a symbolic link, the argument path, not the target) |
| `mode` | string | Mode after the change, in the same format as `mode` of `fs_stat` (for example `-rwxr-xr-x`). For a symbolic link, the target's mode |

- A missing path is an error, as is a symbolic link whose target is missing.
- Changing the owner or group, changing modes recursively, and a symbolic mode such as `u+x` are not supported.
- A `perm` that is not octal returns an error beginning with `invalid perm`.
- The tool is not published in the default read-only mode; `--allow-write` publishes it. It is subject to `--confirm destructive`. `path` is checked as a write ([Path checks](#path-checks)). The call is recorded in the audit log.

```json
{"path": "/opt/tools/run.sh", "perm": "0755"}
```

### archive_list

Lists the entries of a `.tar`, `.tar.gz` (`.tgz`), `.tar.bz2` (`.tbz2`, `.tbz`), `.tar.zst` (`.tzst`), `.tar.xz` (`.txz`), or `.zip` archive without extracting anything. Nothing is written to disk.  
The format comes from the extension, or from the content when the extension does not decide it. A compressed tar whose content is in another format than its extension says is an error.  
It is read-only and is also published in the default read-only mode.

Table: Arguments of archive_list

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | Path of the archive (`.tar`, `.tar.gz`/`.tgz`, `.tar.bz2`/`.tbz2`/`.tbz`, `.tar.zst`/`.tzst`, `.tar.xz`/`.txz`, `.zip`) |
| `glob` | string | | Return only matching entries. A pattern without `/` matches the base name (`*.log`); a pattern with `/` matches the full entry name (`logs/**/*.txt`) ([glob](#glob)) |
| `max_entries` | integer | | Maximum number of entries (`1000` when omitted, at most `10000`; larger values are an error) |
| `offset` | integer | | Number of entries to skip (pass the previous `next_offset` to continue) |

Table: Output of archive_list

| Output | Type | Description |
|---|---|---|
| `path` | string | Path of the archive |
| `format` | string | `tar`, `tar.gz`, `tar.bz2`, `tar.zst`, `tar.xz`, or `zip` |
| `entries` | object[] | Array of entries (`name`, `type` [`file`/`dir`/`symlink`/`hardlink`/`other`], `size` [uncompressed bytes], `compressed_size` [zip only], `mode`, `mod_time`, `link_target`) |
| `total_entries` | integer | Number of entries matching `glob` in the whole archive (the number counted so far when `incomplete`) |
| `truncated` | boolean | `true` when stopped at `max_entries` or the output limit |
| `next_offset` | integer | Continuation position when truncated |
| `incomplete` | boolean | `true` when the archive could not be read to its end (damaged, or a compressed tar that decompresses to more than 1 GiB). The reason is in `warnings` |
| `warnings` | string[] | Warnings |

- `name` is the name as stored in the archive. It may contain `../` or an absolute path. Because nothing is extracted, an entry name cannot escape a directory.
- It works on all operating systems. `path` is checked as a read ([Path checks](#path-checks)).

```json
{"path": "/var/backups/logs.tar.gz", "glob": "**/*.log", "max_entries": 100}
```

### archive_read

Reads by line, or searches with a regular expression, one file inside an archive (`entry`) or a single `.gz`, `.bz2`, `.zst`, or `.xz` file (no `entry`), without extracting it. Directory and symbolic link entries are never followed. It is read-only and is also published in the default read-only mode.

Table: Arguments of archive_read

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | Yes | Archive (`.tar`, `.tar.gz`, `.tgz`, `.tar.bz2`, `.tbz2`, `.tbz`, `.tar.zst`, `.tzst`, `.tar.xz`, `.txz`, `.zip`) or a single `.gz`, `.bz2`, `.zst`, or `.xz` file |
| `entry` | string | | Entry name as returned by [`archive_list`](#archive_list) (a leading `./` is ignored). Required for archives; omit it for a single compressed file |
| `line_start` | integer | | First line (1-based, `1` when omitted). With `grep`, the first line searched. Combining it with `tail_lines` is an error |
| `max_lines` | integer | | Number of lines to return; with `grep`, the number of matching lines (`2000` when omitted; at most `100000`, larger values are an error) |
| `tail_lines` | integer | | Return the last `N` lines (at most `10000`; larger values are an error). The whole entry must fit in `max_decompressed_bytes`. With `grep`, only those lines are searched. Combining it with `line_start` is an error |
| `line_numbers` | boolean | | Prefix each line with its number and a tab (strip the prefixes before passing text to `fs_edit`) |
| `grep` | string | | Regular expression (Go RE2); only matching lines are returned in `matches` |
| `case_sensitive` | boolean | | Match `grep` case-sensitively (case-insensitive when omitted) |
| `charset` | string | | Encoding (`auto` when omitted, [Specifying encodings](#specifying-encodings)) |
| `max_decompressed_bytes` | integer | | Stop decompressing after this many bytes (default 32 MiB, at most 64 MiB; larger values are an error). Protects against zip and compression bombs |

Table: Output of archive_read

| Output | Type | Description |
|---|---|---|
| `path`, `entry` | string | The specified path and entry name |
| `content` | string | The lines read (each ends with a newline; not returned with `grep`) |
| `matches` | object[] | Matching lines with `grep` (`line`, `text`) |
| `line_start` | integer | Number of the first line returned |
| `lines_returned` | integer | Number of lines returned |
| `eof` | boolean | `true` when the end of the entry was reached |
| `truncated` | boolean | `true` when stopped at the output limit or `max_decompressed_bytes` |
| `next_line_start` | integer | Line to read next (pass it as `line_start`; only when more lines remain) |
| `charset` | string | Encoding the text was read as |
| `decompressed_bytes` | integer | Bytes of the entry decompressed by this call |
| `warning` | string | Warning |

- Decompression stops at `max_decompressed_bytes`. An entry larger than that returns what was read so far with `truncated: true`. When it stops inside a line, the first part of that line is returned and `next_line_start` is the number of that line. Reading from there with a larger `max_decompressed_bytes` returns the whole line. Reading from `next_line_start` with the same value stops at the same position and gets no further. With `tail_lines`, the call returns an error instead of a partial result.
- The compression format is chosen by the extension for an archive, and by the first bytes for a single file without a recognized extension. A single compressed file whose content is in another format than its extension says is an error.
- zstd is decoded on one goroutine, and an input whose window is larger than 64 MiB is an error. For xz, an input whose dictionary is larger than 64 MiB is an error.
- It works on all operating systems. `path` is checked as a read ([Path checks](#path-checks)).

```json
{"path": "/var/backups/logs.tar.gz", "entry": "app/error.log", "tail_lines": 100}
```

```json
{"path": "/var/log/app.log.1.gz", "grep": "ERROR|FATAL"}
```

## Search

`search_grep`, `search_find`, and `fs_manifest` walk the specified directory recursively in name order.

- When `path` is a symbolic link (or, on Windows, a junction) to a directory, only `path` itself is followed and the directory it points to is walked. Result paths are based on `path` (for example, with `/var/www/current -> releases/42`, `path: /var/www/current` returns `/var/www/current/app.js`).
- Symbolic links below `path` are not followed.
- Entries that cannot be read (for example, due to insufficient permissions) are skipped and counted in `skipped`.
- Result paths are returned relative to the `path` argument in the same form (if `path` is relative, result paths are relative as well).

`exclude_dirs` does not enter a directory whose name matches. The search root itself is not skipped, including when `path` is an excluded name or lies inside one (`path: ".git"`, `path: ".git/hooks"`). Directories below the root follow this table.

Table: Rules for exclude_dirs

| Call | Directory names skipped |
|---|---|
| `exclude_dirs` omitted | `.git`, `.hg`, `.svn` |
| `exclude_dirs: ["node_modules"]` (a non-empty array) | `.git`, `.hg`, `.svn`, and the given names |
| `exclude_dirs: []` (an empty array) | none |
| `path: ".git"`, `path: ".git/hooks"` (the root is an excluded name, or lies inside one) | The root itself is not skipped. Directories below it follow the three rows above |

To search inside a directory that is skipped by default (`.git`, `.hg`, `.svn`), set `path` to that directory, or pass `exclude_dirs: []`.

### glob

The glob syntax used in `include` (`search_grep`, `fs_manifest`), `exclude` (`search_grep`, `search_find`), and `pattern` (`search_find`) works as follows (on Windows, matching is case-insensitive and `\` is also treated as a path separator).

Table: Glob syntax

| Pattern | Meaning |
|---|---|
| Without `/` (`*.go`) | Matched against the file's base name (the last path element) |
| With `/` (`src/**/*.ts`) | Matched against the path relative to `path` (`/`-separated; a leading `./` is ignored) |
| `*`, `?` | Any sequence of characters, or any single character, within a single path element |
| `**` | Zero or more directory levels (`**/test/*.py`) |
| `[abc]`, `[a-z]` | Character class |
| `{a,b}` | Any of the comma-separated alternatives (`*.{yml,yaml}`, no nesting) |

`exclude` is an array of these globs. A matching file is skipped, and a matching directory is skipped together with everything under it.  
The search root itself is not excluded. An entry that matches both `include` (or `search_find`'s `pattern`) and `exclude` is skipped.  
An invalid pattern returns an error beginning with `exclude:`. `fs_manifest` has no `exclude` argument.

### search_grep

Searches file contents using a regular expression or literal string.

Table: Arguments of search_grep

| Argument | Type | Required | Description |
|---|---|---|---|
| `pattern` | string | Yes | Regular expression ([RE2 syntax](https://github.com/google/re2/wiki/Syntax); no backreferences or lookahead) |
| `path` | string | | Directory or file to search (the working directory when omitted) |
| `include` | string | | [Glob](#glob) filtering files to search (for example `*.go`, `src/**/*.ts`) |
| `exclude` | string[] | | [Globs](#glob) to skip (same syntax as `include`). A matching file is skipped, and a matching directory is skipped with everything under it. An entry that also matches `include` is skipped. The search root is not excluded |
| `exclude_dirs` | string[] | | Directory names to skip in addition to the defaults (`.git`, `.hg`, `.svn`). `[]` skips nothing. See the "Rules for exclude_dirs" table in [Search](#search) |
| `gitignore` | boolean | | Skip files ignored by `.gitignore` (`true` when omitted; see [Handling of .gitignore](#handling-of-gitignore)) |
| `ignore_case` | boolean | | Case-insensitive matching |
| `literal` | boolean | | Treat `pattern` as a literal string rather than a regular expression |
| `invert_match` | boolean | | Return the lines that do not match `pattern` (`grep -v`; combining it with `multiline` is an error) |
| `max_line_bytes` | integer | | Maximum bytes of each returned line text; longer lines are cut (default `500`, at most half of the output limit and 1 MiB; larger values are an error) |
| `output_mode` | string | | `content` (default; matching lines with context), `files` (paths of matching files only), `count` (match count per file) |
| `context` | integer | | Number of context lines before and after each match in `content` mode (`grep -C`; at most `50`; larger values are an error) |
| `before`, `after` | integer | | Number of context lines before or after each match (overrides `context`; `grep -B` / `-A`; at most `50`; larger values are an error) |
| `max_matches` | integer | | Maximum number of results (matching lines for `content`, files for `files` and `count`; `200` when omitted, at most `2000`; larger values are an error) |
| `offset` | integer | | Number of results to skip (pass the previous `next_offset` to continue; the search is read again from the start). An error together with `cursor` |
| `cursor` | string | | The previous `next_cursor`. With the other arguments the same as before, returns the continuation without reading the earlier files. An error together with `offset` |
| `group_by_file` | boolean | | Return the `content` results grouped per file in `files` (`matches` is not output). An error with an `output_mode` other than `content` |
| `max_file_bytes` | integer | | Skip files larger than this size (10 MiB when omitted; with `multiline`, at most 32 MiB and larger values are an error) |
| `charset` | string | | File encoding (`auto` when omitted) |
| `multiline` | boolean | | Allow patterns to match across multiple lines against the entire file |

Table: Output of search_grep

| Output | Type | Description |
|---|---|---|
| `matches` | object[] | Array of matches in `content` mode (`path`, `line`, `end_line` [with `multiline`], `text` [up to `max_line_bytes` bytes, 500 by default], `before`, `after`, `charset`) |
| `files` | object[] | Array of matching files in `files` and `count` modes (`path`, `count`). With `group_by_file`, an array per file (`path`, `charset`, `matches` [`line`, `end_line`, `text`, `before`, `after`]) |
| `files_scanned` | integer | Number of files opened and searched as text (skipped binary files and unreadable entries are not counted) |
| `files_matched` | integer | Number of files with at least one match |
| `skipped` | integer | Number of entries that could not be read and binary files that were skipped (not counted in `files_scanned`) |
| `skipped_large` | integer | Number of files skipped because they exceeded the size limit |
| `long_line_files` | integer | Number of files with a line longer than 1 MiB whose part after the first 1 MiB was not matched (omitted when 0; not counted with `multiline`) |
| `truncated` | boolean | `true` when truncated at `max_matches` or the output limit |
| `next_offset` | integer | Continuation position when truncated |
| `next_cursor` | string | Opaque string that points to the continuation when truncated. It holds the position of the last result returned |

`search_grep` skips non-regular files, binary files containing a NUL byte in the first 8000 bytes (unless `charset` names UTF-16, or `auto` detects UTF-16 from a BOM or the content), files larger than `max_file_bytes`, and (when `gitignore: true`) files matched by ignore rules.  
A line longer than 1 MiB is matched on its first 1 MiB; the rest of it is discarded and the search continues with the next line (the number of such files is returned in `long_line_files`). With `multiline: true` this limit does not apply and the whole file is matched.

With `context`, `before`, or `after`, when the surrounding lines of neighboring matches overlap, each line is returned once (a line already returned by an earlier match is not repeated in the `before` of the next).

A long search sends progress notifications with the number of files searched and files matched when the client passes a progress token.

#### Continuing a search (cursor)

A truncated result returns `next_offset` and `next_cursor`. Passing `next_cursor` as `cursor` returns the results after the last one returned. `offset` reads the search again from the start, but `cursor` does not open the files before its path (it still reads the directory listings).

- `cursor` holds the path of the file of the last result returned, in `content` mode the line in that file, and a summary of the search conditions. In `files` and `count` modes the search continues with the file after that path.
- The walk is in name order (names sorted within each directory). When files are added or removed after the `cursor` was made, the search finds the position of the path again in this order and continues. When the path of the `cursor` no longer exists, the search reads from the next path.
- An error is returned when any argument except `max_matches`, `offset`, `cursor` and `group_by_file` (such as `pattern`, `path`, the filters, `output_mode` and `context`) differs from the call that made the `cursor`. A malformed `cursor` is also an error.
- With `group_by_file`, `max_matches` counts matching lines. A page can end inside a file, and the continuation starts in the same file.

```json
{"pattern": "TODO", "path": "/srv/app", "max_matches": 100, "group_by_file": true}
```

#### Searching across lines (multiline)

With `multiline: true`, the entire file is converted to UTF-8 and matched in RE2 `(?sm)` mode (`.` matches newlines, and `^` and `$` match the start and end of each line).  
Each match reports its first line (`line`), last line (`end_line`), and matched text (`text`, up to `max_line_bytes` bytes, 500 by default). Empty matches are excluded, and files over 32 MiB are counted in `skipped_large`.

```json
{"pattern": "func \\w+\\(ctx context\\.Context.*?\\n\\}", "path": "/srv/app", "include": "*.go", "multiline": true}
```

```json
{"pattern": "TODO", "path": "/srv/app", "include": "*.{c,h}", "output_mode": "count"}
```

```json
{"pattern": "connect(", "literal": true, "path": "/srv/app/src", "context": 3}
```

### Handling of .gitignore

By default (`gitignore: true`), `search_grep` and `search_find` evaluate the following ignore files in order and skip matching paths (the user's global `core.excludesFile` is not read):

1. `.git/info/exclude` in the repository (when the search starts inside a Git repository)
2. `.gitignore` files at each directory level from the repository root (the directory containing `.git`) down to the search start directory
3. `.gitignore` files in each directory entered during the walk

Rules in deeper directories and on later lines within the same file take precedence. Negation (`!pattern`), directory-only patterns (`pattern/`), and `**` are supported; however, ignored directories are not entered, so files inside an ignored directory cannot be re-included with `!`.

### search_find

Finds files and directories whose name or relative path matches a [glob](#glob).

Table: Arguments of search_find

| Argument | Type | Required | Description |
|---|---|---|---|
| `pattern` | string | | Glob pattern (matches all entries when omitted) |
| `path` | string | | Directory to search from (the working directory when omitted) |
| `type` | string | | `file` (every entry that is not a directory, including symbolic links), `dir`, or omitted (both). This is wider than `file` in the `type` of `entries`, which means a regular file only |
| `exclude` | string[] | | [Globs](#glob) to skip (same syntax as `pattern`). A matching file is skipped, and a matching directory is skipped with everything under it. An entry that also matches `pattern` is skipped. The search root is not excluded |
| `exclude_dirs` | string[] | | Directory names to skip in addition to the defaults (`.git`, `.hg`, `.svn`). `[]` skips nothing. See the "Rules for exclude_dirs" table in [Search](#search) |
| `gitignore` | boolean | | Skip paths ignored by `.gitignore` (`true` when omitted) |
| `details` | boolean | | When `true`, return `entries` and an empty `paths` array (`false` when omitted) |
| `sort` | string | | `path` (default, walk order) or `mtime` (newest first; considers the first 100,000 matches in walk order) |
| `max_results` | integer | | Maximum number of results (`1000` when omitted, at most `10000`; larger values are an error) |
| `cursor` | string | | Previous `next_cursor`, incompatible with a nonzero `offset` |
| `offset` | integer | | Number of paths to skip (after sorting with `mtime`; pass the previous `next_offset` to continue) |

Table: Output of search_find

| Output | Type | Description |
|---|---|---|
| `paths` | string[] | Array of matching paths (`path` itself is not included). Empty when `details` is `true` |
| `entries` | object[] | Matches when `details` is `true` (`path`, `type`, `size`, `mode`, `mod_time`). The form matches an [`fs_list`](#fs_list) entry, with `path` instead of `name` (the same form as `paths`). A match whose information cannot be read is omitted and counted in `skipped`. Omitted when `details` is omitted or `false` |
| `skipped` | integer | Number of entries that could not be read (with `details: true`, also matches whose information could not be read) |
| `truncated` | boolean | `true` when truncated at `max_results`, the output limit, or the 100,000-entry limit when sorting by `mtime` |
| `page_limit_reason` | string | Item cap (`items`) or size cap (`bytes`) |
| `next_cursor` | string | Token to continue the same query |
| `cursor_warning` | string | `position_changed` when the boundary has changed |
| `candidates_truncated` | boolean | `true` when `mtime` excludes candidates beyond the first 100,000 |
| `next_offset` | integer | Continuation position when truncated at `max_results` or the output limit |

With `details: true` the ordering and item cap stay the same. Applying the byte budget to `entries` can change the continuation position.

## Checking differences

### fs_manifest

Returns the relative path, size, permissions, SHA-256 hash, and modification time of regular files under a directory (or for a single file), and the directories, symbolic links, and other special entries below the root. Use it to compare hashes against a local source tree and identify only the files that differ, or to copy a tree including directories that have no files.

Table: Arguments of fs_manifest

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | | Base directory or single file (the working directory when omitted) |
| `include` | string | | [Glob](#glob) filtering files to include |
| `exclude_dirs` | string[] | | Directory names to skip in addition to the defaults (`.git`, `.hg`, `.svn`). `[]` skips nothing. See the "Rules for exclude_dirs" table in [Search](#search) |
| `max_files` | integer | | Maximum number of entries, counting files, directories, symbolic links, and `others` entries together (only files when `include` is set). `2000` when omitted, at most `20000`; larger values are an error |
| `cursor` | string | | Previous `next_cursor`, incompatible with a nonzero `offset` |
| `offset` | integer | | Number of entries to skip, counted as for `max_files` (pass the previous `next_offset` to continue) |

Table: Output of fs_manifest

| Output | Type | Description |
|---|---|---|
| `root` | string | Absolute path of the base directory |
| `files` | object[] | Array of file records (`path` [always `/`-separated], `size`, `mode` [octal string], `sha256` [lowercase hex], `mod_time` [RFC 3339 in UTC with fractional seconds when present]) |
| `dirs` | string[] | Paths of the directories below the base directory, relative to it (always `/`-separated). The base directory itself is excluded |
| `links` | object[] | Symbolic links below the base directory. Each `path` is relative to the base directory and `target` is the link text. Both use `/` separators |
| `others` | string[] | Paths of the entries below the base directory that are not regular files, directories, or symbolic links (FIFOs, sockets, devices, Windows junctions), relative to it (always `/`-separated) |
| `skipped` | integer | Number of entries that could not be read |
| `truncated` | boolean | `true` when truncated at `max_files` or the output limit |
| `page_limit_reason` | string | Item cap (`items`) or size cap (`bytes`) |
| `next_cursor` | string | Token to continue the same query |
| `cursor_warning` | string | `position_changed` when the boundary has changed |
| `next_offset` | integer | Continuation position when truncated |

The walk lists directories it enters in `dirs` and symbolic links in `links` without following them.  
`exclude_dirs` skips matching directories and their contents; links with matching names remain in the result.  
`links` excludes Windows junctions and other reparse points that are not symbolic links; they are listed in `others`. Entries in `others` are neither read nor followed. If the tool cannot read the link text, it increments `skipped`.

Files, directories, symbolic links, and `others` entries form one sequence in walk order and count together toward `max_files`, the output limit, `offset`, and `next_offset`.  
When `truncated` is `true`, pass `next_offset` as `offset` to continue all four arrays.  
With `include` or a file as `path`, `dirs`, `links`, and `others` are empty arrays and only files count.

The `mod_time` from `fs_manifest` is in UTC, with fractional seconds when present. By contrast, the `mod_time` from `fs_stat` and `fs_list` has second precision and uses the target's time zone.

### fs_diff

Compares two text files and returns a unified diff. Nothing is written; use [`fs_edit`](#fs_edit) to change a file. It is read-only and is also published in the default read-only mode.

Table: Arguments of fs_diff

| Argument | Type | Required | Description |
|---|---|---|---|
| `path_a` | string | Yes | First (old) file |
| `path_b` | string | Yes | Second (new) file |
| `context_lines` | integer | | Context lines around each change (`3` when omitted, at most `50`; larger values are an error) |
| `ignore_whitespace` | boolean | | Ignore differences in leading, trailing, and repeated spaces and tabs, and in line endings |
| `charset` | string | | Encoding of both files (`auto` when omitted, [Specifying encodings](#specifying-encodings)) |
| `max_bytes` | integer | | Maximum bytes of diff to return (the default and the cap are the output limit; larger values are an error). The first two lines, with the file names, are returned even over this limit |

Table: Output of fs_diff

| Output | Type | Description |
|---|---|---|
| `path_a`, `path_b` | string | The specified paths |
| `identical` | boolean | `true` when there is no difference (with `ignore_whitespace`, no difference apart from whitespace) |
| `diff` | string | Unified diff (empty when identical) |
| `hunks` | integer | Number of hunks in `diff` (`0` when no line of the difference fits) |
| `truncated` | boolean | `true` when `diff` was cut at `max_bytes`, at a hunk boundary (at a line boundary when the first hunk alone exceeds the limit) |
| `approximate` | boolean | `true` when the files differ so much that the diff replaces the differing region as a whole instead of being a minimal diff |

- Each file is limited to 32 MiB and 2 million lines. A file with a NUL byte in its first 8000 bytes is refused as binary (unless `charset` names UTF-16, or `auto` detects UTF-16 from a BOM or the content).
- A last line without a line ending is marked with `\ No newline at end of file`. With `ignore_whitespace`, a missing final line ending is not a difference.
- It works on all operating systems. Both `path_a` and `path_b` are checked as read paths ([Path checks](#path-checks)).

```json
{"path_a": "/etc/app/config.yml.orig", "path_b": "/etc/app/config.yml", "context_lines": 5}
```

## Privileged execution

### exec_sudo

Runs a command via `sudo` on a Linux target (not published on Windows). The output schema is the same as [`exec_run`](#exec_run).

Table: Arguments of exec_sudo

| Argument | Type | Required | Description |
|---|---|---|---|
| `command` | string | Yes | Command line to run |
| `user` | string | | Target user (`root` when omitted) |
| `cwd` | string | | Working directory |
| `stdin` | string | | Text passed to the command's standard input |
| `password` | string | | `sudo` password (supplied via askpass only when `sudo` prompts for it) |
| `timeout_sec` | integer | | Timeout in seconds (`--timeout` when omitted; at most `--max-timeout`, larger values are an error) |
| `output_charset`, `stdin_charset` | string | | Input and output encodings (same as [`exec_run`](#exec_run)) |

When `password` is omitted, `exec_sudo` runs `sudo -n [-u <user>] -- sh -c '<command>'`.  
If `sudo` requires a password, it exits with an error and returns the message in `stderr`.  
In environments where `NOPASSWD` is granted only to specific commands rather than `sh`, invoke `sudo -n` directly via `argv` of `exec_run` instead of `exec_sudo` (see the [Operations Guide](operations.md#configuring-sudo)).

At the `--max-exec` limit, `exec_sudo` fails at once without waiting, with the same error as [`exec_run`](#exec_run) (`too many running commands (16/16, --max-exec); wait for one to finish`. What the numbers mean, and the continuation while background jobs are running, are the same as [`exec_run`](#exec_run)).

Example of invoking `sudo -n` directly with `exec_run`:

```json
{"argv": ["sudo", "-n", "/usr/bin/systemctl", "restart", "nginx"]}
```

#### Passing a password

When `password` is provided, `exec_sudo` runs `sudo -A [-u <user>] -- sh -c '<command>'` using `backscratcher` itself as the `SUDO_ASKPASS` helper:

1. For each call, it creates a temporary directory with mode `0700` and a named pipe (FIFO) with mode `0600`. The password is not written in advance; it is handed over one line each time `sudo` asks (up to 3 times).
2. It starts `sudo` with `SUDO_ASKPASS` set to the `backscratcher` executable path and `BACKSCRATCHER_ASKPASS` set to the FIFO path (neither environment variable contains the password itself).
3. Only if `sudo` prompts for a password does the helper run, read one line from the FIFO, and return it to `sudo`. The FIFO and temporary directory are removed after the command ends (on a timeout or cancellation, after the command has been terminated).

This ensures the password never leaks into the command's standard input even when `NOPASSWD` is active or credentials are cached. The audit log records `password: "<redacted>"`, and if the password string appears in `stdout` or `stderr`, it is replaced with `[REDACTED]` regardless of whether `--redact` is enabled.

## Environment information

### sys_get_info

Returns information about the target environment, published tool groups, and active policy restrictions. With `sample_ms` it also returns the CPU usage breakdown of the whole host.

Table: Arguments of sys_get_info

| Argument | Type | Required | Description |
|---|---|---|---|
| `sample_ms` | integer | | Time in milliseconds over which to measure `cpu_usage`. Nothing is measured when omitted or `0`. See [The sample_ms argument](#the-sample_ms-argument) |

Table: Output of sys_get_info

| Output | Type | Description |
|---|---|---|
| `os`, `arch` | string | OS (`linux` / `windows`) and architecture (`amd64` / `arm64`) |
| `hostname` | string | Host name |
| `user`, `uid` | string | User name (`DOMAIN\user` on Windows) and UID (SID on Windows) |
| `home`, `cwd` | string | Home directory and current working directory of `backscratcher` |
| `path_separator` | string | Path separator (`/` or `\`) |
| `default_shell` | string | Default shell for `exec_run` |
| `console_charset`, `file_charset` | string | Default encodings for console output and text files ([Default encodings of the target](#default-encodings-of-the-target)) |
| `num_cpu` | integer | Number of logical CPUs |
| `pid`, `executable` | integer, string | Process ID and executable path of `backscratcher` |
| `version`, `go_version` | string | `backscratcher` version and the Go version used to build it |
| `tool_groups` | string[] | Published tool groups |
| `capabilities` | object | Target tool publication and conditions per tool |
| `restrictions` | string[] | Active policy restrictions (`item: value`; omitted when none are set) |
| `deny_private` | boolean | `true` only when `--deny-private` is enabled; the key is absent when it is disabled |
| `permit_proxy`, `proxy_url_file` | boolean, string | Whether the client HTTP proxy is enabled, and the path to its credential URL file |
| `remote_dns`, `remote_dns_library`, `remote_dns_socket` | boolean, string, string | DNS relay state and session adapter/socket paths |
| `remote_dns_listen` | string | Listen address of the DNS server (only with `--remote-dns-listen`) |
| `remote_dns_adapter_error` | string | Why a Linux target does not use the adapter (only when it could not be prepared; with `--remote-dns-require`, startup stops with an error instead) |
| `remote_dns_inactive` | boolean | No adapter and no `--remote-dns-listen`, so remote-dns relays nothing (output only as `true`) |
| `remote_dns_fallback` | boolean | Names the client answers as not existing are resolved by the target's resolver (output as `true` only with `--remote-dns-fallback`) |
| `session_env` | object | When `env_init` is exposed or `--init-command` is set: the state (`state`: `initializing`, `ready`, `failed`; `source`: `startup`, `env_init`), initialization status (`initialized`), shell (`shell`), initialization time (`initialized_at`, RFC 3339), and added, changed, and removed variable names (`added`, `changed`, `removed`; no values) |
| `remote_dns_configured` | string[] | OS setting changes made by `--remote-dns-configure` (Windows: the NRPT rule and so on; Linux: the rewrite of `/etc/resolv.conf`; restored on exit) |
| `permit_forward_local`, `permit_forward_remote` | boolean | Port forwarding directions permitted on the target (`--permit-forward-local`, `--permit-forward-remote`) |
| `remote_forwards` | object[] | Active remote forwards listening on the target (`forward_id`, `address`; omitted when none are active) |
| `os_distro` | string | Linux: `PRETTY_NAME` of `/etc/os-release`. Windows: product name and build |
| `kernel` | string | Linux: equivalent of `uname -sr`. Windows: NT version and build |
| `uptime_sec` | integer | Seconds since boot |
| `now`, `timezone` | string | Current time of the target (RFC 3339), and the time zone name with its UTC offset (for example `JST (+09:00)`) |
| `load_avg` | number[] | Linux: 1, 5, and 15 minute load averages |
| `memory` | object | Physical memory and swap (`total_bytes`, `available_bytes`, `used_bytes`, `swap_total_bytes`, `swap_free_bytes`; Linux and Windows) |
| `cgroup_memory_limit_bytes` | integer | Linux: memory limit at the top of `/sys/fs/cgroup` (inside a container, normally the limit of that container), only when finite and below the host memory. For the limit of the cgroup the process belongs to, see `cgroup.memory_max_bytes` |
| `cpu_usage` | object | The CPU usage breakdown of the whole host over `sample_ms` (Linux, Windows); only with `sample_ms`. See [cpu_usage](#cpu_usage) |
| `sampled_ms` | integer | The time actually measured for `cpu_usage`, in milliseconds; only when `cpu_usage` is present |
| `cgroup` | object | Linux: usage and limits of the cgroup this process belongs to. See [cgroup](#cgroup) |

Fields from `os_distro` onward are omitted when the OS or permissions provide no value. On macOS only `now` and `timezone` are returned.

#### cpu_usage

Each value is a share (%) of the time of all CPUs together, rounded to one decimal place. `cpu_usage` is omitted without `sample_ms` and on an OS that cannot read it.

Table: Fields of cpu_usage

| Field | Description | Linux (`cpu` line of `/proc/stat`) | Windows (`GetSystemTimes`) |
|---|---|---|---|
| `user_percent` | Time in user mode | `user` + `nice` | user |
| `system_percent` | Time in the kernel | `system` + `irq` + `softirq` | kernel − idle |
| `iowait_percent` | Time waiting for I/O to complete | `iowait` | Omitted |
| `steal_percent` | Time taken by the hypervisor | `steal` | Omitted |
| `idle_percent` | Idle time | `idle` | idle |
| `busy_percent` | Time in use | 100 − `idle_percent` − `iowait_percent` | 100 − `idle_percent` |

- On Linux, `guest` and `guest_nice` are already part of `user` and `nice` and are not counted twice.
- On an old kernel whose `/proc/stat` has fewer columns, a missing column counts as 0 and its field (`iowait_percent`, `steal_percent`) is omitted.

#### cgroup

On Linux, returns the usage, OOM counts, and CPU and process-count limits of the cgroup this process belongs to. No sampling is needed; it is always returned.

Table: Fields of cgroup

| Field | Description | cgroup v2 | cgroup v1 |
|---|---|---|---|
| `version` | `v2`, `v1`, or `hybrid` (v1 controllers mixed with a v2 hierarchy) | | |
| `path` | Location of the cgroup this process belongs to | The `0::` line of `/proc/self/cgroup` | The line of the `memory` controller |
| `memory_current_bytes` | Memory usage | `memory.current` | `memory.usage_in_bytes` |
| `memory_max_bytes` | Memory limit (when finite) | `memory.max` | `memory.limit_in_bytes` |
| `oom_events` | Times the memory limit was reached and an allocation was about to fail | `oom` of `memory.events` | Omitted |
| `oom_kill_events` | Processes killed by the OOM killer | `oom_kill` of `memory.events` | `oom_kill` of `memory.oom_control` (kernel 4.13 and later) |
| `cpu_limit` | Number of CPUs that can be used (when finite) | quota ÷ period of `cpu.max` | `cpu.cfs_quota_us` ÷ `cpu.cfs_period_us` |
| `cpu_throttled_count`, `cpu_throttled_ms` | Times and duration the CPU limit stopped the cgroup | `nr_throttled` and `throttled_usec` of `cpu.stat` | `nr_throttled` and `throttled_time` (ns) of `cpu.stat` |
| `pids_current`, `pids_max` | Number of processes and its limit (when finite) | `pids.current`, `pids.max` | Files of the same names |

The values are determined in this order:

1. `/proc/self/mountinfo` gives the `cgroup2` mount and the controllers of each `cgroup` (v1) mount, which decide `version`.
2. `/proc/self/cgroup` gives the location of this process (`path`). When the mount does not contain that location (for example in a container without a cgroup namespace), the top of the mount is used.
3. A limit (`memory_max_bytes`, `cpu_limit`, `pids_max`) is the smallest finite value found from that location up to the top of the mount. Usage and counts are the values at that location.
4. A file that cannot be read, a controller that is absent, or a value that cannot be parsed omits only that field. When nothing can be read, `cgroup` itself is omitted.

On Windows and other operating systems, `cgroup` is omitted.

### The sample_ms argument

`sys_get_info`, `proc_list`, `proc_inspect`, `disk_list`, and `net_list_interfaces` can measure a ratio or a rate with the integer argument `sample_ms`.

- When omitted or `0`, nothing is measured and the tool answers at once.
- The value must be from `100` to `5000`. A value outside that range is the error `sample_ms must be 0 or between 100 and 5000`.
- The measurement reads once, waits `sample_ms` milliseconds, reads again, and divides the difference by the time that actually elapsed (a monotonic clock). The call waits that long before it answers.
- When the call is cancelled during the wait, it ends with the cancellation error.
- A measured output carries the time actually measured as `sampled_ms` (milliseconds).
- Ratios and rates are rounded to one decimal place.

## Network

All network tools originate connections from the target machine (`localhost` refers to the target itself). Destinations can be restricted with [`--allow-host`](reference.md#network-destinations---allow-host).

### net_request_http

Sends an HTTP or HTTPS request and returns the status, headers, and response body.

Table: Arguments of net_request_http

| Argument | Type | Required | Description |
|---|---|---|---|
| `url` | string | Yes | Request URL (`http` or `https`) |
| `method` | string | | HTTP method (`GET` when omitted) |
| `headers` | object | | Request headers (`Host` may also be specified) |
| `body` | string | | Request body (mutually exclusive with `body_file`) |
| `body_encoding` | string | | `text` (default, UTF-8) or `base64` |
| `body_file` | string | | Path of a file on the target to send as the request body |
| `unix_socket` | string | | Path of a Unix domain socket to connect to (for example `/var/run/docker.sock`) |
| `connect_to` | string | | `HOST:PORT` that replaces the connection to the URL host and port (IPv6 as `[::1]:443`). Example: `10.0.0.5:443` |
| `timeout_sec` | integer | | Timeout in seconds (`--timeout` when omitted; at most `--max-timeout`, larger values are an error) |
| `no_redirects` | boolean | | Do not follow redirects; return 3xx responses as-is (follows up to 10 redirects by default) |
| `insecure` | boolean | | Skip TLS certificate verification |
| `ca_cert` | string | | Path on the target to an additional trusted CA certificate (PEM) |
| `client_cert`, `client_key` | string | | Paths on the target to the client certificate and private key (PEM) for mTLS |
| `proxy` | string | | Proxy URL or `none` (uses environment variables such as `HTTP_PROXY` when omitted). A proxy URL is checked against `--allow-host` like the request URL |
| `response_body_encoding` | string | | `auto` (default), `text`, `base64` |
| `max_bytes` | integer | | Maximum response body bytes to return. Receiving stops at this limit. For the default and the maximum, see the "Response body size limits" table below this one (larger values are an error) |
| `save_to` | string | | Save the response body to a file on the target instead of returning it in `response_body` (no size limit). The body is written to a temporary file in the same directory and renamed once it has fully arrived, so a failure leaves the destination as it was. When the destination is a link, the link is replaced and nothing is written through it (the permission check uses the directory that holds the link and its name). Immediately before the rename, identity is checked as in [Checking the target](#checking-the-target). Fails before saving when `Content-Length` exceeds the free space at the destination. A response other than 2xx is not saved; the error is `HTTP <status>: not saved to <path>` with the start of the body (up to the output limit) |

The size limits of the body received and returned depend on `response_body_encoding`. The output limit is the value of `--max-output`.

Table: Response body size limits

| `response_body_encoding` | Default and maximum of `max_bytes` (the most that is received) | Limit of the returned body |
|---|---|---|
| `text` | Output limit | `max_bytes` |
| `base64` | 3/4 of the output limit | `max_bytes` |
| `auto`, when judged to be text | Output limit | `max_bytes` |
| `auto`, when judged to be binary and returned as base64 | Output limit | The smaller of `max_bytes` and 3/4 of the output limit |

A body returned as base64 is limited to 3/4 so that the base64 output fits the output limit.  
When the body exceeds the limit of the returned body, the first bytes up to the limit are returned and `response_body_truncated` is set to `true`.

`connect_to` follows these rules:

- The TCP connection to the URL host and port (the default port of the scheme when omitted) goes to the specified destination.
- SNI, certificate verification, and the `Host` header use the URL host name, and the request connects directly without a proxy (including proxies from the environment).
- Combining it with `unix_socket` or a `proxy` other than `none`, a value that is not `HOST:PORT`, and a port outside 1-65535 are argument errors.
- `--allow-host` is matched against the destination actually connected to (the host and port of `connect_to`, and the resolved address when it is a name), not against the URL host.
- A redirect back to the same host and port connects to the `connect_to` destination; a redirect to another host or port does not use `connect_to` and connects after the same allow-rule check as an ordinary request.

What is checked depends on whether the request goes through a proxy:

- **Proxied requests** (from the environment, the client proxy, or the `proxy` argument): `backscratcher` on the target checks the request host name against the destination rules. CIDR rules (including `--deny-private`) are matched against the addresses the name resolves to on the target. The address the proxy resolves and connects to is not checked.
- **Direct connections** (`unix_socket`, `connect_to`, `proxy` set to `none`, or a request that uses no proxy): checks the address it connects to.
- **`--deny-private` and `--deny-unresolved`**: When `--deny-private` is set and a proxied host name cannot be resolved on the target (lookup failure or empty address list), `--deny-unresolved` refuses the request (`cannot resolve <host> locally to check it against the denied ranges (--deny-unresolved); the upstream proxy would resolve it`). When the flag is omitted, the request is sent and `result.reason` of the `tool_call` in the audit log records `unresolved: denied ranges not checked` (the tool's response does not contain it).
- **Exceptions and redirects**: Literal IP addresses are not treated this way, and with no `--deny-private`, `--deny-unresolved` does nothing. Redirects are checked the same way; when an unresolved destination is sent on, `result.reason` is that of the last such destination.

Table: Output of net_request_http

| Output | Type | Description |
|---|---|---|
| `status`, `status_text`, `proto` | integer, string, string | Status code, status text, and protocol (`HTTP/1.1`, etc.) |
| `headers` | object | Response headers (multiple values joined with `, `) |
| `headers_multi` | object | For each header with two or more values (such as `Set-Cookie`), the name mapped to an array of its values. Omitted when there is none. Names have the same canonical form as `headers` |
| `response_body`, `response_body_encoding`, `response_body_charset` | string | Response body, how it is written (`text` / `base64`), and original character encoding |
| `response_body_bytes` | integer | Size of the whole body: `Content-Length` when the server sends it (omitted otherwise), or the bytes saved with `save_to` |
| `response_body_truncated` | boolean | `true` when the body was longer than the limit and only the first bytes up to the limit were returned (for the limit, see the "Response body size limits" table below the arguments) |
| `timed_out` | boolean | `true` when `timeout_sec` ran out while the body was arriving; `response_body` holds what had arrived (a timeout before the status line and headers is an error) |
| `saved_to` | string | Absolute path of the file written when `save_to` is used |
| `final_url`, `redirects` | string, string[] | Final URL and intermediate redirect URLs when redirects were followed |
| `tls` | object | TLS version and server certificate details (`cipher_suite`, `alpn`, `subject`, `issuer`, `dns_names`, `ip_sans`, `sha256`, `not_before`, `not_after`, `days_left`, `verified`, `verify_error`). See [TLS fields](#tls-fields) |
| `duration_ms` | integer | Elapsed time (milliseconds) |

```json
{"url": "http://localhost:8080/health"}
```

```json
{"url": "http://localhost/v1.43/containers/json", "unix_socket": "/var/run/docker.sock"}
```

### net_exchange

Connects over TCP, TLS, or a Unix domain socket to send and receive data.

Table: Arguments of net_exchange (* specify either `port` or `unix_socket`)

| Argument | Type | Required | Description |
|---|---|---|---|
| `host` | string | | Host name or IP address (`localhost` when omitted) |
| `port` | integer | * | Port number |
| `unix_socket` | string | * | Path of a Unix domain socket to connect to instead of `host` and `port` |
| `tls`, `insecure` | boolean | | Whether to use TLS, and whether to skip certificate verification |
| `ca_cert` | string | | With `tls: true`, path on the target to a CA certificate (PEM) trusted in addition to the system roots |
| `client_cert`, `client_key` | string | | With `tls: true`, paths on the target to the client certificate and private key (PEM) for mTLS (specify both) |
| `server_name` | string | | With `tls: true`, the name sent as SNI and used to verify the certificate (`host` when omitted) |
| `send`, `send_encoding` | string | | Data to send after connecting and its format (`text` [default] / `base64`) |
| `close_write` | boolean | | Half-close the write side after sending |
| `until` | string | | Stop reading once received data matches this regular expression |
| `idle_ms` | integer | | Milliseconds of inactivity before stopping read (`1000` when omitted; at most `--max-timeout`, larger values are an error) |
| `timeout_sec` | integer | | Overall timeout in seconds (`10` when omitted; at most `--max-timeout`, larger values are an error) |
| `max_bytes` | integer | | Maximum bytes to receive (up to 3/4 of the output limit when omitted, and at most that; larger values are an error) |
| `received_encoding` | string | | `auto` (default; `text` if valid UTF-8, otherwise `base64`), `text`, `base64` |

`ca_cert`, `client_cert`, `client_key`, and `server_name` can be given only with `tls: true`.  
Giving only one of `client_cert` and `client_key` is an error. The three files are checked as read paths, as in [`net_request_http`](#net_request_http) ([Path checks](#path-checks)).  
When `insecure` is false, the certificate is verified against the system roots and `ca_cert`, for the name `server_name` (`host` when omitted).

It supports TCP, TLS, and Unix domain sockets only. It does not support UDP, or STARTTLS (starting in plain text and switching to TLS partway through).

When a read after the TLS handshake receives a TLS alert, the tool returns an error that names the alert (for example `remote error: tls: certificate required`) instead of reporting `closed_by_peer`.  
With TLS 1.3, a mutual-TLS server that rejects the client certificate causes this error.  
With TLS 1.3, when the server requests a client certificate, the tool waits for a rejection before sending, for the same time as [`net_check`](#net_check) (sending after a rejection can reset the connection and lose the alert). With TLS 1.2, the rejection is a handshake error (`tls handshake: ...`).

If a read ends with an error other than a normal close, timeout, or TLS alert, such as a reset or an aborted connection, the tool returns the data read so far in `received` and the OS error message in `read_error` (`closed_by_peer` is omitted).  
The message varies by OS (for example, `read: connection reset by peer` on Linux and `wsarecv: An existing connection was forcibly closed by the remote host.` on Windows).

If a TLS 1.3 server requested a client certificate and this read error occurs with zero bytes received (including any data read while waiting before sending), the tool returns an error indicating a possible certificate rejection. If it occurs during the wait before sending, the data in `send` is not sent.  
Example: `connection reset by the server after the TLS handshake (the server may have rejected the client certificate): read: connection reset by peer`

Table: Output of net_exchange

| Output | Type | Description |
|---|---|---|
| `remote_addr` | string | Address of the peer connected to |
| `sent_bytes` | integer | Number of bytes sent |
| `received` | string | Data received (in the format of `received_encoding`) |
| `received_encoding` | string | Format of `received` (`text` / `base64`) |
| `received_bytes` | integer | Number of bytes received (the size before base64 encoding) |
| `matched` | boolean | `true` when the received data matched `until`; omitted otherwise |
| `closed_by_peer` | boolean | `true` when receiving ended because the peer closed the connection normally; omitted otherwise |
| `read_error` | string | OS error message when receiving ended with a read error other than a normal close, timeout, or TLS alert; omitted otherwise |
| `truncated` | boolean | `true` when the received data reached `max_bytes`; omitted otherwise |
| `tls` | object | TLS information with `tls: true` (same format as [`net_request_http`](#net_request_http)); omitted without TLS |
| `duration_ms` | integer | Elapsed time including the connection (milliseconds) |

```json
{"port": 6379, "send": "PING\r\n", "until": "\r\n"}
```

### net_check

Runs DNS resolution, TCP connection checks, and TLS handshakes with certificate verification against multiple targets in parallel.

Table: Arguments of net_check

| Argument | Type | Required | Description |
|---|---|---|---|
| `targets` | string[] | Yes | Array of targets (up to 100; `host:port`, `host` [DNS resolution only], or a URL [`https://` also checks TLS]) |
| `tls` | boolean | | Perform a TLS handshake and certificate check on all targets |
| `ca_cert` | string | | When TLS is used, path on the target to a CA certificate (PEM) trusted in addition to the system roots. Used to decide `verified` and `verify_error` |
| `client_cert`, `client_key` | string | | When TLS is used, paths on the target to the client certificate and private key (PEM) for mTLS (specify both) |
| `server_name` | string | | When TLS is used, the name sent as SNI and used to verify the certificate (each target's host when omitted). Applies to all targets |
| `tls_chain` | boolean | | With `tls: true` (or an `https://` target), add the certificate chain the server sent to `tls.chain` |
| `dns_types` | string[] | | Record types to query for the host of each target (`A`, `AAAA`, `CNAME`, `MX`, `TXT`, `SRV`, `NS`, `PTR`; case-insensitive). An unknown type is an error |
| `nameserver` | string | | Name server to ask (`IP` or `IP:port`; the default port is `53`; IPv6 as `[::1]:53` or `::1`) |
| `timeout_ms` | integer | | Per-target timeout in milliseconds (`5000` when omitted; at most `--max-timeout`, larger values are an error) |

`ca_cert`, `client_cert`, `client_key`, and `server_name` can be given only with `tls: true` or when a target is an `https://` URL.  
Giving only one of `client_cert` and `client_key` is an error. The three files are checked as read paths ([Path checks](#path-checks)).  
A failed verification does not stop the check; the result is in `verified` and `verify_error` of `tls`.

It supports TCP and TLS only. It does not support Unix domain sockets, UDP, or STARTTLS (starting in plain text and switching to TLS partway through).

Only with TLS 1.3 and a server that requests a client certificate does the check wait for a read after the handshake to detect a rejection alert (it does not wait for servers that do not request a client certificate, or with TLS 1.2; when `client_cert` is given, it is sent when requested).

- **Wait duration**: twice the TCP connection time of the target (`connect_ms`), at least 100 ms, at most 1 s, and within the remaining `timeout_ms`
- **Alert received**: `error` holds the reason (for example `remote error: tls: certificate required`); `tls` information is kept
- **Closed without data**: `error` is `connection closed by the server after the TLS handshake`; `tls` information is kept
- **Reset or another read error**: `error` holds a message about a possible certificate rejection followed by the OS error message (for example `connection reset by the server after the TLS handshake (the server may have rejected the client certificate): read: connection reset by peer`); `tls` information is kept
- **Success**: the check succeeds (`error` is not set) when data arrives within the wait, or when the wait passes and nothing happens

`tls_chain` without TLS is an error. `net_check` offers `h2` and `http/1.1` in ALPN.

`results` in the output is an array in the same order as `targets`. Each element contains the following fields.

Table: Output of net_check (each element of `results`)

| Output | Type | Description |
|---|---|---|
| `target` | string | The target given in `targets` |
| `host` | string | Host of the target |
| `port` | integer | Port of the target; omitted for a target with DNS resolution only |
| `addresses` | string[] | Resolved IP addresses; omitted when the resolution failed, and when the check failed before the resolution (such as a refused target) |
| `dns_ms` | integer | Time taken by the name resolution (milliseconds) |
| `nameserver` | string | Name server asked (`host:port`); omitted without the `nameserver` argument |
| `dns_records`, `dns_errors` | object | With `dns_types`, the values and the failure reasons per type ([DNS record types and name server](#dns-record-types-and-name-server)); omitted when there is no such type |
| `connected` | boolean | Whether the TCP connection succeeded; omitted for a target with DNS resolution only, and when the check failed before trying to connect |
| `connect_ms` | integer | Time taken by the TCP connection (milliseconds); omitted when no connection was tried, and when it took less than 1 ms |
| `tls` | object | TLS information when the TLS handshake succeeded (same format as [`net_request_http`](#net_request_http); `chain` is added with `tls_chain: true`); omitted otherwise |
| `error` | string | Reason of the failure (failures per type of `dns_types` go to `dns_errors`); omitted when nothing failed |

#### DNS record types and name server

- With `dns_types`, `dns_records` of each result maps a record type to an array of values. An `MX` element is `{ host, pref }` (ascending `pref`), an `SRV` element is `{ target, port, priority, weight }`, and the other types are strings. The strings of one `TXT` record are joined into one element. `PTR` is queried only when the host of the target is an IP address.
- A failure of one type (including no matching record) goes to `dns_errors`, which maps the type to the reason. The other types and the TCP and TLS checks continue. When the resolution of A and AAAA fails, the `dns_types` queries still run, and `error` of the result holds the resolution failure. `CNAME` of a name that is not an alias goes to `dns_errors`.
- With `nameserver`, both the `dns_types` queries and the A and AAAA resolution that decides the TCP destination are made to that name server by the Go DNS implementation (UDP; a truncated answer is retried over TCP), and the check connects to the resolved addresses.
- Without `nameserver`, the `dns_types` queries are made by the Go implementation to the name servers of the OS configuration. The A and AAAA resolution and the connection use the OS name resolution, as they do without `dns_types`. For this reason `A` and `AAAA` of `dns_types` can differ from `addresses`.
- `nameserver` is a destination and is checked by [`--allow-host` and `--deny-private`](reference.md#network-destinations---allow-host). When it is refused, the whole call is an error and no query is made. The address actually connected to is also checked.

```json
{"targets": ["example.com:443"], "dns_types": ["A", "MX", "TXT"], "nameserver": "192.0.2.53"}
```

#### TLS fields

These fields are always added to `tls`. The `tls` of `net_request_http` and `net_exchange` has the same fields.

Table: Fields always added to tls

| Field | Description |
|---|---|
| `cipher_suite` | Name of the negotiated cipher suite (for example `TLS_AES_128_GCM_SHA256`) |
| `alpn` | Negotiated application protocol (for example `h2`); omitted when none was negotiated. `net_exchange` offers no ALPN, so it omits it |
| `ip_sans` | IP address SANs of the leaf certificate |
| `sha256` | SHA-256 fingerprint of the leaf certificate (hex, lower case, no colons) |

With `tls_chain: true`, `tls.chain` is an array of the certificates in the order the server sent them. Each element has `subject`, `issuer`, `not_before`, `not_after`, `sha256`, and `is_ca`. It holds only what the server sent, not certificates added from a trusted root.

### net_list_listeners

Returns listening TCP and UDP sockets along with the owning processes (read from `/proc/net/{tcp,tcp6,udp,udp6}` and `/proc/<pid>/fd` on Linux, and from `netstat -ano` and a process snapshot (Toolhelp API) on Windows).

Table: Arguments of net_list_listeners

| Argument | Type | Required | Description |
|---|---|---|---|
| `port` | integer | | Filter by port number |
| `protocol` | string | | `tcp` or `udp` |
| `process` | string | | Filter by substring in the process name (case-insensitive) |
| `offset` | integer | | Number of entries to skip (after sorting; pass the previous `next_offset` to continue) |

The output contains `listeners`, `note`, `truncated`, and `next_offset`.  
When it stops at the output limit, it returns `truncated: true` and the continuation position `next_offset`.  
Each element of `listeners` contains `protocol` (`tcp`, `tcp6`, `udp`, `udp6`), `address`, `port`, `pid`, and `process` (on Linux without root privileges, `pid` and `process` are omitted for processes owned by other users, which is noted in `note`).  
When the process list cannot be read on Windows, `process` is omitted and `note` says why.

On Linux, it reads `/proc/<pid>/fd` one process at a time and records only the entries that match the inode of a listening socket (when nothing is listening, it reads no process).  
When several processes share the same socket (such as nginx workers), `pid` and `process` hold the process with the lowest PID, and `processes` (an array of `{ pid, process }` by ascending PID) holds all of them.  
`processes` is omitted when one process holds the socket. Windows does not return `processes`, because the OS returns a single PID.

### net_list_interfaces

Returns the network interfaces in `interfaces` (each with `name`, `index`, `mtu`, `mac`, `flags`, `addresses` [CIDR notation], `stats`).  
`offset` (number of entries to skip) is accepted; when it stops at the output limit it returns `truncated: true` and the continuation position `next_offset`.

Table: Arguments of net_list_interfaces

| Argument | Type | Required | Description |
|---|---|---|---|
| `offset` | integer | | Number of entries to skip (pass the previous `next_offset` to continue) |
| `sample_ms` | integer | | Time in milliseconds over which to measure the rates of `stats`. Only cumulative values when omitted or `0` ([The sample_ms argument](#the-sample_ms-argument)) |

`stats` holds cumulative values and is always present.

Table: Fields of stats (cumulative values)

| Field | Linux (`/sys/class/net/<name>/statistics/`) | Windows (`MIB_IF_ROW2` from `GetIfEntry2Ex`) |
|---|---|---|
| `rx_bytes`, `tx_bytes` | `rx_bytes`, `tx_bytes` | `InOctets`, `OutOctets` |
| `rx_packets`, `tx_packets` | `rx_packets`, `tx_packets` | `InUcastPkts` + `InNUcastPkts`, `OutUcastPkts` + `OutNUcastPkts` |
| `rx_errors`, `tx_errors` | `rx_errors`, `tx_errors` | `InErrors`, `OutErrors` |
| `rx_dropped`, `tx_dropped` | `rx_dropped`, `tx_dropped` | `InDiscards`, `OutDiscards` |

- With `sample_ms`, each `stats` also gets `rx_bytes_per_sec`, `tx_bytes_per_sec`, `rx_packets_per_sec`, and `tx_packets_per_sec` (per second), and the output carries `sampled_ms`. Rates are added only to interfaces present in both reads whose counters did not decrease.
- `stats` is omitted for an interface that cannot be read and on an OS without a source (such as macOS).

### net_list_connections

Returns TCP and UDP connections, including established ones, like `ss` or `netstat` (read from `/proc/net/{tcp,tcp6,udp,udp6}` and `/proc/<pid>/fd` on Linux, and from `netstat -ano` and a process snapshot (Toolhelp API) on Windows).  
It works on Linux and Windows only and returns an error on other operating systems. It is read-only and is also published in the default read-only mode.

Table: Arguments of net_list_connections

| Argument | Type | Required | Description |
|---|---|---|---|
| `proto` | string | | `all` (default), `tcp`, or `udp` (IPv4 and IPv6) |
| `state` | string | | Filter by state (case-insensitive: `ESTABLISHED`, `TIME_WAIT`, `CLOSE_WAIT`, `SYN_SENT`, `LISTEN`, etc.) |
| `port` | integer | | Only connections whose local or remote port is this value |
| `pid` | integer | | Only connections owned by this process |
| `max_entries` | integer | | Maximum number of entries (`500` when omitted, at most `5000`; larger values are an error) |
| `offset` | integer | | Number of entries to skip (pass the previous `next_offset` to continue) |

Table: Output of net_list_connections

| Output | Type | Description |
|---|---|---|
| `connections` | object[] | Array of connections (`proto` [`tcp`/`tcp6`/`udp`/`udp6`], `local_addr`, `local_port`, `remote_addr`, `remote_port`, `state`, `pid`, `process`), ordered by `proto`, local port, remote port, and address. The `state` of an unconnected UDP socket is `UNCONN`. When several processes share a socket on Linux, `pid` and `process` are one of them, not necessarily the one with the lowest PID |
| `summary` | object | Number of connections per state after the `proto`, `port`, and `pid` filters (the `state` filter does not apply, so the distribution stays visible while one state is examined) |
| `total` | integer | Number of connections matching all filters |
| `truncated` | boolean | `true` when stopped at `max_entries` or the output limit |
| `next_offset` | integer | Continuation position when truncated |
| `note` | string | Additional information (for example, when owners are unknown without root on Linux, or when the process list cannot be read on Windows) |

```json
{"state": "CLOSE_WAIT", "port": 8080}
```

### net_get_config

Returns the routing table, DNS resolver settings, and hosts file entries (read from `/proc/net/route`, `/proc/net/ipv6_route`, `/etc/resolv.conf`, and `/etc/hosts` on Linux, and from `route print`, `GetAdaptersAddresses` (the DNS settings of the adapters that are up), and the `hosts` file on Windows).  
It works on Linux and Windows only and returns an error on other operating systems. It is read-only and is also published in the default read-only mode.

Table: Arguments of net_get_config

| Argument | Type | Required | Description |
|---|---|---|---|
| `max_routes` | integer | | Maximum number of `routes` (`200` when omitted, at most `2000`; larger values are an error) |
| `offset` | integer | | Number of routes to skip (pass the previous `next_offset` to continue). The DNS settings and hosts entries are returned with the first page only |

Table: Output of net_get_config

| Output | Type | Description |
|---|---|---|
| `routes` | object[] | Array of routes (`family` [`ipv4`/`ipv6`], `destination`, `gateway`, `mask` [IPv4], `prefix_len`, `interface`, `metric`, `flags` [Linux]) |
| `total_routes` | integer | Total number of routes |
| `dns_servers`, `search_domains` | string[] | DNS servers and search domains |
| `hosts_entries` | object[] | Hosts entries (`ip`, `names`) |
| `hosts_truncated` | boolean | `true` when `hosts_entries` was cut to fit in half of the output limit |
| `truncated` | boolean | `true` when `routes` stopped at `max_routes` or the output limit |
| `next_offset` | integer | Continuation position when truncated |
| `note` | string | Additional information (for example, when the DNS settings of the adapters cannot be read on Windows) |

## Administration

Tools in the `admin` group inspect and manage processes, services, system logs, disks, containers, and scheduled jobs using a consistent schema across operating systems.

### proc_list

Returns the list of running processes (read from `/proc` on Linux, the Win32 API on Windows, and `ps` on macOS).

Table: Arguments of proc_list

| Argument | Type | Required | Description |
|---|---|---|---|
| `filter` | string | | Filter by substring in the process name or command line (case-insensitive) |
| `pid` | integer | | Return only the specified PID and its descendant processes |
| `user` | string | | Filter by substring in the user name (case-insensitive) |
| `state` | string | | Keep processes whose state starts with this string (case-insensitive; `R`, `S`, `D`, `Z`, `T`, etc. on Linux) |
| `sort` | string | | Order: `pid` (default, ascending), `memory` (largest resident set first), `cpu` (most CPU time first), `start_time` (oldest first), `cpu_percent` (highest current usage first; requires `sample_ms`). Ties by PID |
| `max_processes` | integer | | Maximum number of results (`500` when omitted; no cap other than the output limit; a negative value is an error) |
| `offset` | integer | | Number of entries to skip (after filtering and sorting; pass the previous `next_offset` to continue) |
| `sample_ms` | integer | | Time in milliseconds over which to measure `cpu_percent` of each process. Nothing is measured when omitted or `0` ([The sample_ms argument](#the-sample_ms-argument)) |

Table: Fields of proc_list

| Field | Type | Description | Linux | Windows |
|---|---|---|---|---|
| `pid`, `ppid` | integer | Process ID and parent process ID | `/proc/<pid>/stat` | Toolhelp |
| `name` | string | Process name | `/proc/<pid>/stat` (`comm`) | Executable name |
| `command_line` | string | Command line | `/proc/<pid>/cmdline` | `NtQueryInformationProcess` |
| `user` | string | User running the process | `/proc/<pid>/status` (UID resolved) | Process token (`DOMAIN\user`) |
| `state` | string | Process state (`R`, `S`, `D`, `Z`, `T`, etc.) | `/proc/<pid>/stat` | None |
| `start_time` | string | Start time (RFC 3339) | `/proc/<pid>/stat` | `GetProcessTimes` |
| `memory_bytes` | integer | Physical memory usage (RSS / working set) | `/proc/<pid>/statm` | `GetProcessMemoryInfo` |
| `vsz_bytes` | integer | Virtual memory size (committed private memory on Windows) | `/proc/<pid>/statm` | `GetProcessMemoryInfo` |
| `cpu_time_ms` | integer | Accumulated CPU time (user + kernel, milliseconds) | `/proc/<pid>/stat` | `GetProcessTimes` |
| `threads` | integer | Number of threads | `/proc/<pid>/stat` | Toolhelp |
| `cpu_percent` | number | CPU usage over `sample_ms` (100 = one CPU) | Difference of `utime` + `stime` in `/proc/<pid>/stat` | Difference of `GetProcessTimes` |

The output contains `processes` (in the order of `sort`), `total` (total matches after filtering), `truncated`, and `next_offset`.  
When it stops at `max_processes` or the output limit, it returns `truncated: true` and the continuation position `next_offset`.  
`cpu_time_ms`, `threads`, and `vsz_bytes` are not returned on macOS. Fields that cannot be read (for example, due to insufficient permissions) are omitted.

With `sample_ms`, the output also carries the time actually measured as `sampled_ms`.  
`cpu_percent` of a process is a share of one CPU (100 = one full CPU, as in `top`; a process that uses several CPUs exceeds 100).  
To tell a reused PID apart from the same process, `cpu_percent` is set only for a process that appears in both reads with the same PID and start time.  
A process that started during the measurement or whose CPU time cannot be read (insufficient permissions) omits `cpu_percent`; a process that ended during the measurement is not returned.  
`sort: cpu_percent` without `sample_ms` is the error `sort cpu_percent requires sample_ms`.

### proc_inspect

Returns the details of one process specified by PID. It is read-only and is also published in the default read-only mode.  
The details are read from `/proc` on Linux and the Win32 API on Windows.  
On other operating systems it returns an error that points to `proc_list` or `ps` and `lsof -p` through `exec_run`.

Table: Arguments of proc_inspect

| Argument | Type | Required | Description |
|---|---|---|---|
| `pid` | integer | Yes | Process ID (positive) |
| `include_fds` | boolean | | List the open file descriptors (`true` when omitted) |
| `max_fds` | integer | | Maximum number of `open_fds` (`200` when omitted, at most `2000`; larger values are an error) |
| `offset` | integer | | Number of `open_fds` to skip (pass the previous `next_offset` to continue) |
| `sample_ms` | integer | | Time in milliseconds over which to measure `cpu_percent`. Nothing is measured when omitted or `0` ([The sample_ms argument](#the-sample_ms-argument)) |

Table: Output of proc_inspect

| Output | Type | Description |
|---|---|---|
| `pid`, `ppid`, `name` | integer, integer, string | Process ID, parent process ID, and process name |
| `user`, `state` | string | User running the process, and the process state (no `state` on Windows) |
| `exe`, `cwd`, `command_line` | string | Executable path, working directory (none on Windows), and command line |
| `threads` | integer | Number of threads |
| `cpu_time_ms` | integer | Accumulated CPU time (user + kernel, milliseconds) |
| `cpu_percent` | number | CPU usage over `sample_ms` (100 = one CPU; above 100 with several CPUs). Omitted when the CPU time cannot be read |
| `sampled_ms` | integer | The time actually measured, in milliseconds; only with `sample_ms` |
| `rss_bytes`, `vsz_bytes`, `swap_bytes` | integer | Resident memory (working set on Windows), virtual memory (committed private memory on Windows), and swap (none on Windows) |
| `cgroup` | string | Linux: cgroup path |
| `open_fds` | object[] | Open file descriptors (`fd`, `type` [`file`/`socket`/`pipe`/`anon_inode`/`other`], and `target`) |
| `total_fds` | integer | Total number of open file descriptors |
| `fds_truncated` | boolean | `true` when `open_fds` stopped at `max_fds` or the output limit |
| `next_offset` | integer | Continuation position when truncated (pass it as `offset`) |
| `unsupported_fields` | string[] | Fields the OS cannot report, or that the caller was not allowed to read (their values are zero or empty) |
| `note` | string | Additional information |

- On Linux, reading `exe`, `cwd`, `open_fds`, and similar details of another user's process requires root. Fields that cannot be read are listed in `unsupported_fields`.
- On Windows, the state letter, working directory, swap, cgroup, and file descriptor list are not reported and are named in `unsupported_fields`.
- A PID that does not exist is an error. When the process exits during the `sample_ms` measurement (including when its PID is reused by another process), the error is `process <pid> exited during sampling`.

```json
{"pid": 1234, "max_fds": 50}
```

### proc_kill

Sends a signal to or terminates the process with the specified PID (for jobs started with `job_start`, use [`job_stop`](#job_stop)).

Table: Arguments of proc_kill

| Argument | Type | Required | Description |
|---|---|---|---|
| `pid` | integer | Yes | Process ID |
| `signal` | string | | Linux: `terminate` (default), `kill`, `interrupt`, `hangup`, `quit`, `stop`, `continue`, `usr1`, `usr2`. Windows: `kill` (default and only supported value) |
| `tree` | boolean | | Include descendant processes (walks `/proc` on Linux; on Windows, terminates with `TerminateProcess` the descendants found in Toolhelp snapshots) |
| `sudo` | boolean | | Run `sudo -n kill` on Linux |

The output contains `signaled` (array of signaled PIDs; with `tree: true`, every PID signaled, descendants included) and `exited` (`true` if the process exited within 3 seconds).

### svc_list

Returns the list of services in `services` (up to 2000; when it stops at 2000 entries or the output limit, it sets `truncated: true` and returns the continuation position `next_offset`).  
On Linux it queries `systemctl list-units` and `list-unit-files`; on Windows it queries the Service Control Manager with read-only access (no administrator privileges required).

Table: Arguments of svc_list

| Argument | Type | Required | Description |
|---|---|---|---|
| `filter` | string | | Filter by substring in the service name or description (case-insensitive) |
| `state` | string | | Filter by state: `running`, `stopped`, `failed`, `starting`, `stopping`, `paused` (Windows), or `all` (default). Any other value is an error |
| `user` | boolean | | Query user systemd units on Linux (`systemctl --user`) |
| `offset` | integer | | Number of entries to skip (pass the previous `next_offset` to continue) |

Table: Fields of svc_list

| Field | Linux | Windows |
|---|---|---|
| `name`, `description` | Unit name (`nginx.service`) and description | Service name and display name |
| `state` | `running`, `stopped`, `failed`, `starting`, `stopping` | `running`, `stopped`, `starting`, `stopping`, `paused` |
| `sub_state` | systemd SUB state (`running`, `exited`, `dead`, etc.) | |
| `start_mode` | `enabled`, `disabled`, `static`, `masked`, etc. | `auto`, `delayed-auto`, `manual`, `disabled` |
| `pid` | | Process ID |

### svc_status

Returns the status and details of one service. It is a read-only tool: available in the default read-only mode and not subject to `--confirm destructive`.

Table: Arguments of svc_status

| Argument | Type | Required | Description |
|---|---|---|---|
| `name` | string | Yes | Service name (on Windows, the service name rather than the display name) |
| `user` | boolean | | Operate on user systemd units on Linux |
| `sudo` | boolean | | Run `sudo -n systemctl status` on Linux (shows log lines of system units when not root) |

Table: Output of svc_status

| Output | Type | Description |
|---|---|---|
| `service` | object | Service status in the same format as [`svc_list`](#svc_list) |
| `properties` | object | Detailed properties (`FragmentPath`, `MainPID`, `Result`, etc. on Linux; `BinaryPath`, `Account`, `Dependencies`, `ExitCode`, etc. on Windows, where a service that ended with a service-specific error has `ExitCode` `1066` and the value in `ServiceSpecificExitCode`) |
| `status_text` | string | Output of `systemctl status --lines=20` on Linux |

### svc_control

Performs an action such as starting or stopping a single service and returns the status after it. To only look at a service, use [`svc_status`](#svc_status).

Table: Arguments of svc_control

| Argument | Type | Required | Description |
|---|---|---|---|
| `name` | string | Yes (except `daemon-reload`) | Service name (on Windows, the service name rather than the display name). Not given with `daemon-reload` |
| `action` | string | Yes | Both OSes: `start`, `stop`, `restart`, `enable`, `disable`. Linux: `reload`, `mask`, `unmask`, `reset-failed`, `daemon-reload`. Windows: `pause`, `continue`. An action for the other OS is an error that lists the available actions |
| `user` | boolean | | Operate on user systemd units on Linux |
| `sudo` | boolean | | Run `sudo -n systemctl ...` on Linux |
| `wait_sec` | integer | | Seconds to wait for the action to finish (`30` when omitted; at most `--max-timeout`, larger values are an error). Linux runs `systemctl` for at most this long; Windows waits for the target state (for `restart`, the stop and the start together) |

Table: Output of svc_control

| Output | Type | Description |
|---|---|---|
| `service`, `properties`, `status_text` | | Status after the action (same as the output of [`svc_status`](#svc_status)); not returned by `daemon-reload` |
| `in_progress` | boolean | `true` when the action had not finished within `wait_sec`. `service` is the state at that moment, and the service manager (systemd, Service Control Manager) goes on with the action |
| `output` | string | Output of the control command |

On Windows, a `restart` whose stop does not finish within `wait_sec` returns an error and does not start the service. The stop goes on, so check with [`svc_status`](#svc_status) that the service has stopped, and then run `start`.

On Windows, when a service stops before it reaches the requested state, the result returns without waiting for the rest of `wait_sec`.

- When it stopped with an exit code other than 0, an error with the exit code is returned. Look for the cause with [`log_query`](#log_query).
- When it stopped with exit code 0 on `start` or `restart` (a service that ends by itself when its work is done), the action succeeds. `state` of `service` is `stopped`.
- When `start` is run on a service that is stopping, an error says that it was not started. Run `start` again.

### log_query

Queries the system log (`journalctl -o json` on Linux, `wevtutil qe /f:RenderedXml` on Windows) and returns a structured array in chronological order (oldest first, newest last).

Table: Arguments of log_query

| Argument | Type | Required | Description |
|---|---|---|---|
| `unit` | string | | Linux: systemd unit name. Windows: event provider (source) name |
| `log` | string | | Windows: channel name (`System` [default], `Application`, `Security`, `Setup`, etc.). Linux: `kernel` for kernel messages only |
| `since`, `until` | string | | Start and end times (relative durations such as `30m`, `2h`, `1d`, timestamps like `2026-10-30 09:00`, or RFC 3339) |
| `priority` | string | | Minimum severity (Linux: `emerg` through `debug`; Windows: `critical`, `error`, `warning`, `information`, `verbose`) |
| `event_id` | integer | | Windows event ID |
| `grep` | string | | Regular expression filter on the message text (case-insensitive when omitted) |
| `case_sensitive` | boolean | | `true` matches `grep` case-sensitively (Linux and Windows; `false` when omitted) |
| `max_entries` | integer | | Maximum number of most recent entries to return (`100` when omitted, at most `2000`; larger values are an error) |
| `cursor` | string | | `next_cursor` of the previous result: read the entries older than that position |
| `fields` | string[] | | Names of the structured fields to return as `fields` of each entry. `["*"]` returns all ([Structured fields of log_query](#structured-fields-of-log_query)) |
| `timeout_sec` | integer | | Time limit for reading the log (defaults to `--timeout`; at most `--max-timeout`, larger values are an error) |
| `user`, `sudo` | boolean | | Read the user journal on Linux, or run `sudo -n journalctl` |

With `grep`, the log is read newest first, 1000 entries at a time, until `max_entries` entries match or the search reaches `since` (or the start of the log).  
Linux continues with `journalctl --reverse` and `__CURSOR`, Windows with `wevtutil qe /rd:true` and `EventRecordID`.  
Without `grep`, only the newest `max_entries` entries are read.

Each element of `entries` in the output contains `time` (RFC 3339), `priority`, `source`, `pid`, `event_id` (Windows), `message`, and `fields` (when `fields` is given).  
If the output size limit is exceeded, the oldest entries are dropped and `truncated: true` is set.  
`scanned` is the number of entries read. When the reading does not finish within `timeout_sec`, the matches found so far are returned with `incomplete: true`.

When the request has a `progressToken`, `notifications/progress` is sent while `grep` reads many pages, with the number of entries read as `progress` (the total is not known, so `total` is not sent).  
One notification with the number of entries read is sent when the reading ends, regardless of the interval; nothing is sent when no entry was read.

#### Continuing log_query

- `next_cursor` in the output is the position of the oldest returned entry, returned only when older entries may remain (the journal `__CURSOR` on Linux, the event `EventRecordID` on Windows). Pass it as `cursor` to read the entries older than that position.
- With `truncated: true` (the oldest entries were dropped for the output limit), `next_cursor` is the position of the oldest entry that was returned; the dropped entries are read by the next call. With `incomplete: true` it is also the position of the oldest returned entry.
- Pass the same filters (`unit`, `since`, `until`, `priority`, `log`, `grep`, and so on) again in the continuing call.
- On Linux, `journalctl --version` is started once, at the first read, to find the systemd version, and the value is kept until the process ends (the same value is used with or without `sudo`). From version 250, the newest `N` entries are read directly with `journalctl --reverse -n N`. Before 250, or when the version cannot be determined, the `__CURSOR` of the newest entry is taken with `journalctl --reverse -n 1` first (systemd 239 drops the newest `N`-1 entries of `--reverse -n N`).

#### Structured fields of log_query

With `fields`, each entry gets `fields`, a map from name to value (a string). A name the entry does not have is left out, and an entry with none of them has no `fields`. `["*"]` stands for all fields and may be combined with names. At most 100 names are accepted.

- Linux: the field names of `journalctl -o json` (`_COMM`, `_EXE`, `_BOOT_ID`, `_HOSTNAME`, `CONTAINER_NAME`, `_SYSTEMD_UNIT`, and so on). `*` does not return `__CURSOR`, `__REALTIME_TIMESTAMP`, `__MONOTONIC_TIMESTAMP`, or binary values (those that JSON writes as an array of numbers). A field asked for by name is returned even for these (a binary value is converted to a string). A field with several values joins them with newlines.
- Windows: `Computer`, `UserID` (SID), `Task`, `Opcode`, and `Keywords` (each the value of `System` as it is, not a display name), and the named `EventData` values (`Data Name="..."`). A `Data` without a name is `Data1`, `Data2`, ... in the order of the unnamed ones. Empty values are left out.

### log_read_file

Reads or searches log files.  
It handles plain text and gzip, bzip2, zstd, and xz (`.gz`, `.bz2`, `.zst`, `.xz`, detected by the first bytes, not by extension).  
It can also merge several files in time order and filter by time.  
For system logs (journald, Windows Event Log), use [`log_query`](#log_query). It is read-only and is also published in the default read-only mode.

Table: Arguments of log_read_file (* at least one of `path` and `paths` is required unless `cursor` is given)

| Argument | Type | Required | Description |
|---|---|---|---|
| `path` | string | * | Log file or glob (`/var/log/app.log*`; wildcards belong in the last path segments) |
| `paths` | string[] | * | More files or globs, read after `path` in the given order |
| `tail_lines` | integer | | Keep only the last `N` lines of each file (at most `10000`, larger values are an error); `grep` then selects within them |
| `grep` | string | | Regular expression that selects lines (Go RE2; no lookaround or backreferences). Every line is returned when omitted |
| `invert_match` | boolean | | Select the lines that do not match `grep` (`grep -v`) |
| `case_sensitive` | boolean | | Match `grep` case-sensitively (case-insensitive when omitted) |
| `before`, `after` | integer | | Context lines before and after each match (at most `50`; larger values are an error) |
| `max_matches` | integer | | Number of lines to return (`200` when omitted, at most `2000`; larger values are an error) |
| `offset` | integer | | Number of lines to skip (pass the previous `next_offset` to continue) |
| `charset` | string | | Encoding (`auto` when omitted, [Specifying encodings](#specifying-encodings)) |
| `max_line_bytes` | integer | | Bytes at which each returned line is cut (default `500`, at most half of the output limit; larger values are an error) |
| `follow` | boolean | | Start following: besides the normal result, return the end position of each file as `cursor` |
| `cursor` | string | | `cursor` of the previous result: read only what was appended after that position |
| `wait_ms` | integer | | With `cursor`: wait up to this many milliseconds when nothing was appended (`0` when omitted, no wait; at most `60000` and the server command timeout `--timeout`, larger values are an error) |
| `merge` | boolean | | Return the lines of all files in time order. Each match gets `time` |
| `since`, `until` | string | | Time range (from `since`, up to `until`). The formats are those of [`log_query`](#log_query) (relative `30m`, `2h`, `1d`, `2026-10-30 09:00`, RFC 3339). A time without a zone is in the target's time zone. A `since` after `until` is an error |
| `time_format` | string | | Format of the time at the start of a line (`auto` when omitted): `auto`, `rfc3339`, `iso`, `syslog`, `apache`, or a Go time layout (`2006-01-02 15:04:05`). It does not apply without `merge`, `since`, or `until` |

Table: Output of log_read_file

| Output | Type | Description |
|---|---|---|
| `matches` | object[] | Selected lines (the same form as `matches` of [`search_grep`](#search_grep): `path`, `line`, `text`, `before`, `after`, `charset`). With `merge`, `since`, or `until`, also `time` (RFC 3339 with the zone) |
| `files_scanned` | integer | Number of files read as text |
| `skipped` | integer | Number of files not scanned (binary, unreadable, corrupt, no readable time, or cannot be followed; includes a compressed file whose decompression hit the cap when `tail_lines` is set). The reasons are in `warnings` (in `events` for a file whose format cannot be followed) |
| `warnings` | string[] | Warnings |
| `truncated` | boolean | `true` when stopped at `max_matches` or the output limit |
| `next_offset` | integer | Continuation position when truncated (not returned by a call with `cursor`; continue with the returned `cursor`) |
| `cursor` | string | With `follow` or `cursor`: the value to pass unchanged to the next call |
| `events` | object[] | With `follow` or `cursor`: what happened to each file (`path`, `event`, `message`). `event` is `rotated`, `truncated`, or `error` |

- Files matched by a glob are read oldest first by modification time (ties by name), so rotated logs come in time order. Explicit `path` and `paths` keep their order. Duplicates are dropped. One call scans at most 1000 files; a glob that matches more is an error asking you to narrow it.
- A compressed file is decompressed up to 256 MiB. Past that, the rest is not scanned and `warnings` says so. A zstd window or an xz dictionary above 64 MiB is treated like damaged data.
- It works on all operating systems. `path` and `paths` are checked as read paths ([Path checks](#path-checks)). A glob is checked for each matched file before it is opened. The paths inside a `cursor` get the same check before they are read.

#### Following with log_read_file

Get the first result and a `cursor` with `follow`, then pass the `cursor` repeatedly to read only what was appended.

- `cursor` is an opaque string that encodes, for each file, its path, its identity (device and inode on Linux and macOS, volume serial number and file ID on Windows) and the byte position. Do not interpret it; pass it unchanged to the next call.
- The first call with `follow` returns the normal result as specified by `tail_lines` and the other arguments, and puts the position after the last complete line of each file into `cursor`.
- A call with `cursor` reads the paths inside `cursor` when `path` and `paths` are omitted. Files given in `path` or `paths` that the `cursor` does not have are followed from their end (the existing content of a newly appeared file is not returned). `tail_lines` does not apply, and `offset` is an error.
- A wait checks the size of each file every 250 milliseconds and reads as soon as any of them has been appended to. When the call is cancelled during the wait, it ends with the cancellation error. `wait_ms` without `cursor` is an error. `wait_ms` is at most `60000` and at most the server's command time limit (`--timeout`); a larger value is an error (for example `wait_ms must be at most 30000 (--timeout): 40000`).
- When the identity of the file at the path differs from the `cursor`, `events` gets `rotated`; when the identity is the same and the size is below the `cursor` position, it gets `truncated`. Either way the file is read from its start. The rest of the renamed old file (lines appended just before the rotation) is not read.
- A last line that does not end with a newline is not returned; it is returned by a later call once the line is complete.
- A file that cannot be opened is reported in `warnings` and keeps its position in `cursor`.
- `grep`, `invert_match`, `case_sensitive`, `before`, `after`, `charset`, and `max_line_bytes` apply to the appended lines too. Line numbers continue from the start of the file.
- When a call with `cursor` exceeds `max_matches` or the output limit, `cursor` points just after the last returned line (including its `after` lines) and `truncated: true` is returned. Pass the `cursor` to read the rest.
- When the first call with `follow` exceeds a limit, `cursor` is still the position after the last complete line of each file. The lines that were not returned cannot be read with `cursor`; read them without `cursor`, passing `next_offset` as `offset`.
- Compressed files (`.gz`, `.bz2`, `.zst`, `.xz`) and UTF-16 files cannot be followed. With `follow` or `cursor`, such a file gets `event: "error"` in `events` and is left out of `cursor`.

```json
{"path": "/var/log/app.log*", "grep": "ERROR|timeout", "tail_lines": 500, "before": 2}
```

#### Merging by time and filtering with log_read_file

With any of `merge`, `since`, or `until`, the time of each line is read, and the lines are ordered or filtered by it.

- **Finding the time**: the time is read from the start of the line (leading white space and `[` are skipped). `auto` uses, for each file, the first format that reads a line among its first 50 lines (tried in the order `rfc3339`, `iso`, `apache`, `syslog`). A time without a zone is read in the target's time zone.
- **Formats**: `rfc3339` is `2026-12-15T20:38:52+09:00` (fraction with `.` or `,`), `iso` is `2026-12-15 20:38:52` (`T` also accepted; fraction with `.` or `,`), `syslog` is `Dec 15 20:38:52`, and `apache` is `15/Dec/2026:20:38:52 +0900`. With a Go layout, the start of the line must match the layout.
- **Time without a year** (`syslog`, and a Go layout without a year): the year of the file's modification time, or the year before when the date would be later than the modification time.
- **Lines without a time**: a line whose time cannot be read, such as the continuation of a stack trace, belongs to the line before it and is ordered and filtered with it. Lines at the start of a file that have no time take the first time of that file.
- **A file whose time cannot be found**: a file with no readable time in its first 50 lines is left out of the result, counted in `skipped`, and named in `warnings` (it is not an error, also when it is the only file).
- **`merge`**: files are read in turn and merged by time, the smallest first. The same time keeps the order of the files as given, and lines of one file keep their order. `grep`, `invert_match`, `max_matches`, `offset`, and `next_offset` apply to the merged order. `before` and `after` are the lines before and after in the same file. `tail_lines` applies to the last `N` lines of each file before merging. At most 64 files are open at once; more is an error.
- **`since` and `until` alone**: they work without `merge`. The order of the files stays, the lines of each file are filtered, and `time` is added. `tail_lines` applies before the filter.
- Combining `merge`, `since`, or `until` with `follow` or `cursor` is an error.
- With `merge`, `charset` is set only on the lines of files that were read to their end when the result was returned.

```json
{"paths": ["/var/log/app/api.log", "/var/log/app/worker.log"], "merge": true, "since": "2h", "grep": "ERROR", "before": 2}
```

### disk_list

Returns disk usage for mounted file systems (Linux) or drives (Windows).

Table: Arguments of disk_list

| Argument | Type | Required | Description |
|---|---|---|---|
| `all` | boolean | | On Linux, include pseudo file systems (`proc`, `sysfs`, `cgroup`, etc.) |
| `offset` | integer | | Number of entries to skip (pass the previous `next_offset` to continue) |
| `io_stats` | boolean | | Also return `devices`, the I/O statistics of each block device, separately from `disks` (Linux, Windows) |
| `sample_ms` | integer | | With `io_stats`, the time in milliseconds over which to measure rates and `util_percent`. Only cumulative values when omitted or `0` ([The sample_ms argument](#the-sample_ms-argument)). Without `io_stats` it is the error `sample_ms requires io_stats` |

Each element of `disks` in the output contains:

- Common: `mount`, `device` (Linux), `type`, `total_bytes`, `used_bytes`, `free_bytes`, `used_percent`, `total`, `free`
- Linux only: `inodes_total`, `inodes_free`, `inodes_used_percent`, `read_only` (mounted with `ro`); `inodes_total` is omitted for a file system that has no inodes

`used_percent` is computed as `df` does (`used / (used + space available to the current user) × 100`, to one decimal place, and 0 when the denominator is 0); reserved blocks count as neither used nor available.  
When it stops at the output limit it returns `truncated: true` and the continuation position `next_offset`.

With `io_stats: true` the output also has `devices`. It is independent of the paging of `disks` (`offset`) and is attached to the first page only (`offset` of 0). The cumulative fields of each element are:

Table: Fields of devices (cumulative values)

| Field | Description | Linux (`/proc/diskstats`) | Windows (`IOCTL_DISK_PERFORMANCE`) |
|---|---|---|---|
| `name` | Device name | `sda`, `nvme0n1p1`, etc. | `PhysicalDrive0`, etc. |
| `reads`, `writes` | Completed reads and writes (cumulative) | Columns 1 and 5 | `ReadCount`, `WriteCount` |
| `read_bytes`, `write_bytes` | Bytes read and written (cumulative) | Sectors × 512 | `BytesRead`, `BytesWritten` |
| `read_time_ms`, `write_time_ms` | Time spent reading and writing (cumulative, milliseconds) | Columns 4 and 8 | `ReadTime`, `WriteTime` (100 ns units converted to milliseconds) |
| `io_time_ms` | Time spent processing I/O (cumulative, milliseconds) | Column 10 | Omitted |
| `in_progress` | I/Os in flight | Column 9 | `QueueDepth` |

The Linux column numbers count the columns after the device name in each line of `/proc/diskstats`, starting at 1 (Field 1 to Field 10 in the kernel document `Documentation/admin-guide/iostats.rst`).

With `sample_ms` as well, each device gets the following fields, and the output carries the time actually measured as `sampled_ms`.

Table: Fields of devices (rates)

| Field | Description |
|---|---|
| `read_bytes_per_sec`, `write_bytes_per_sec` | Bytes read and written per second |
| `reads_per_sec`, `writes_per_sec` | Reads and writes per second |
| `util_percent` | Share of the time spent processing I/O (Linux: the difference of `io_time_ms`; Windows: the share of 100 − `IdleTime`) |

- On Linux, `ram*` devices and `loop*` devices whose values are all 0 are left out (all are returned with `all: true`). Partitions are returned too. A mount maps to a device through `disks[].device` (`/dev/sda1`) and `devices[].name` (`sda1`).
- On Windows, the drives are read from `\\.\PhysicalDrive0` onward until one cannot be opened (at most 64). When they cannot be read (for example, with the performance counters disabled), `devices` is empty and the reason is in `io_stats_error`.

### container_list

Lists containers by sending only `GET` requests to the Docker or Podman Engine API (the compatible API). It is read-only and also exposed in the default read-only mode.

Table: container_list arguments

| Argument | Type | Required | Description |
|---|---|---|---|
| `socket` | string | | Unix socket path, or on Windows a named pipe (`//./pipe/docker_engine`). By default, on Linux and macOS the first existing of `/var/run/docker.sock`, `/run/podman/podman.sock`, `$XDG_RUNTIME_DIR/podman/podman.sock` and `~/.docker/run/docker.sock`; on Windows `//./pipe/docker_engine` |
| `all` | boolean | | `true` also returns stopped containers (default `false`) |
| `filter` | string | | Case-insensitive substring of the name and the image |

The output is `containers`, `runtime`, `api_version`, `socket` and `truncated`.

Table: container_list output

| Output | Description |
|---|---|
| `containers` | `id` (first 12 characters), `names`, `image`, `state`, `status`, `health`, `restart_count`, `created` (RFC 3339, UTC), `ports` (such as `0.0.0.0:8080->80/tcp`), `labels` |
| `runtime` | `docker` or `podman`, from the response of `/version` |
| `api_version` | Engine API version |
| `socket` | The endpoint that was used |
| `truncated` | `true` when the output limit cut the list; narrow it with `filter` |

- `health` and `restart_count` come from a per-container `inspect` after the list. Only running containers are inspected, the first 50 when there are more. `health` is present only for containers with a health check.
- `socket` is checked with the `unix:` rules of `--allow-host`, like `unix_socket` of [`net_request_http`](#net_request_http). A Windows named pipe is matched against the same rules as `//./pipe/name`.
- When the socket cannot be reached, the error says that the engine is not running or that access is missing (membership in the `docker` group for Docker, the user's own socket for Podman).
- The time limit of a request is the server's default command timeout (`--timeout`).
- Access to an Engine API socket amounts to root on that host. The tool sends only `GET`, and the `unix:` rules of `--allow-host` restrict the endpoint.
- containerd (`crictl`, `ctr`) and Kubernetes are out of scope.

```json
{"all": true, "filter": "nginx"}
```

### container_logs

Reads the logs of one container through the Engine API (`GET` only). It is read-only and also exposed in the default read-only mode.

Table: container_logs arguments

| Argument | Type | Required | Description |
|---|---|---|---|
| `container` | string | Yes | Container ID (a leading part is enough) or name |
| `socket` | string | | As for `container_list` |
| `tail_lines` | integer | | Number of last lines (default `200`, at most `10000`; larger values are an error) |
| `since`, `until` | string | | Time range, in the same formats as `log_query` (`30m`, `2h`, `1d`, `2026-10-30 09:00`, RFC 3339) |
| `grep` | string | | Regular expression (Go RE2) that selects lines, within the lines `tail_lines` returned |
| `case_sensitive` | boolean | | Match `grep` case-sensitively (default `false`) |
| `timestamps` | boolean | | `true` adds `time` (recorded by the engine) to each line |
| `charset` | string | | Encoding of the log text (default `auto`, as for `log_read_file`) |
| `max_line_bytes` | integer | | Maximum bytes of a returned line (default `500`, at most half the output limit; larger values are an error) |

- The output is `lines` (`stream` (`stdout` or `stderr`), `time`, `text`) and `truncated`. A container with a TTY does not separate its streams, so `stream` is omitted.
- When the output limit is exceeded, the oldest lines are dropped and `truncated: true` is returned.
- An engine response over 64 MiB is an error. Lower `tail_lines` or narrow the range with `since`.
- An unknown container is an error that points to `container_list`. `container` accepts only the characters of an ID or name (letters, digits, `_`, `.` and `-`).
- The endpoint check, the time limit and the out-of-scope items are the same as for `container_list`.

```json
{"container": "web", "tail_lines": 100, "grep": "error|timeout", "since": "1h"}
```

### sched_list

Lists scheduled jobs: cron, systemd timers and the Windows Task Scheduler. It is read-only and also exposed in the default read-only mode.

Table: sched_list arguments

| Argument | Type | Required | Description |
|---|---|---|---|
| `source` | string | | `all` (default), `cron`, `systemd` or `windows`. A value the OS does not have is an error |
| `filter` | string | | Case-insensitive substring of `name`, `unit`, `command` or `actions` |

The output is `jobs`, `warnings` and `truncated`. Each job has the following fields; fields that do not apply are omitted.

Table: sched_list job fields

| Field | Description |
|---|---|
| `source` | `cron`, `systemd` or `windows` |
| `name` | cron: the file name; systemd: the timer; Windows: the task name with its folder |
| `schedule` | The schedule as written: cron's five time fields or `@daily`, `@reboot` and so on; systemd `OnCalendar=...`; a summary of the triggers on Windows |
| `command` | The command to run; for systemd, the `ExecStart` of the service |
| `unit` | systemd: the unit the timer starts |
| `actions` | Windows: the programs and arguments the task runs |
| `user` | The user that runs the job |
| `enabled` | Whether the job is enabled (only where the source tells) |
| `next_run`, `last_run` | Next and last run time (RFC 3339 for systemd, except that when the table output of `systemctl` is read, a time whose zone abbreviation differs from the local one of `backscratcher` is returned as printed, with its date and abbreviation; on Windows as `schtasks` prints them) |
| `last_result` | systemd: `Result` of the service and `ExecMainStatus` when not 0; Windows: the result code in hexadecimal |
| `file` | cron: the file that defines the job |

- **cron (Linux)** reads `/etc/crontab`, `/etc/cron.d/*` (with a user column), user crontabs (`/var/spool/cron/crontabs/*` and `/var/spool/cron/*`; the file name is the user) and `/etc/cron.{hourly,daily,weekly,monthly}/*` (executable files, returned with `@hourly` and so on as `schedule`). Environment lines and comments are left out. `next_run` is not computed and `schedule` is returned as written. Files and directories that cannot be read go to `warnings`, and each file is checked against the read policy (`--allow-path` and so on).
- **systemd (Linux)** takes `name`, `unit`, `next_run` and `last_run` from `systemctl list-timers --all` (JSON where the version supports it, otherwise the table), and `schedule` and the last result of the service from `systemctl show`. It starts `systemctl`, so the command policy (`--allow-command`, `--deny-command`) applies.
- **Windows** lists the tasks of all folders with `schtasks /query /fo csv /v`. The column headings depend on the display language, so columns are read by position. A task with several triggers or actions is merged into `schedule` and `actions`. It starts `schtasks`, so the command policy applies.
- With `source` `all`, a failure of one source does not stop the others: it goes to `warnings`. With an explicit `source`, a failure is an error.
- macOS has no usable `source`, and the tool returns an unsupported error.

```json
{"source": "systemd", "filter": "backup"}
```

## Batch calls

### batch_call

Runs read-only tools in one call. It is a `core` group tool and is also exposed in the default read-only mode.

Table: batch_call arguments

| Argument | Type | Required | Description |
|---|---|---|---|
| `calls` | object[] | | `[{ "tool": "...", "args": {...} }]`, 1 to 20 items |
| `preset` | string | | `triage`. Combining it with `calls` is an error |

One of `calls` and `preset` is required. The output is `results: [{ tool, result, error }]` in the order given. `result` is the structured output of the tool; a failed call has the reason in `error` and does not affect the other calls.

- **Tools allowed**: tools with the read-only annotation (`readOnlyHint`) that are enabled on this server. `batch_call` itself, tools disabled by `--tools`, tools the OS does not have, tools that change the target, and `net_request_http` and `net_exchange` are not allowed; such a call gets an `error`.
- **Running**: each call passes through the same processing as a standalone call (argument validation, policy, `--redact`, audit log, cancellation). The audit log has one record per call, under the name of its tool. A tool that needs confirmation (`--confirm`) gets an `error`, because a batch cannot ask the user. Up to 4 calls run at the same time. Cancelling the call cancels the calls that are running.
- **Output limit**: the output limit of each call is the server's output limit (`--max-output`) divided by the number of calls (at least 4 KiB, or the output limit itself when that is smaller than 4 KiB). Each tool returns `truncated` and `next_offset` at that limit. To read more, call that tool alone.
- **`triage`** runs the following five calls, a first look at a host. A call for a tool the OS does not support gets an `error`, and the other calls are returned.

Table: triage contents

| Tool | Arguments |
|---|---|
| `sys_get_info` | `sample_ms: 1000` |
| `disk_list` | none |
| `proc_list` | `sort: "cpu_percent"`, `sample_ms: 1000`, `max_processes: 15` |
| `net_list_listeners` | none |
| `log_query` | `since: "1h"`, `priority: "err"` (`"error"` on Windows), `max_entries: 50` |

```json
{"calls": [{"tool": "fs_read", "args": {"path": "/etc/os-release"}}, {"tool": "disk_list"}]}
```

## Windows registry

Registry tools (in the `admin` group) are published only on Windows targets.  
Specify keys starting from the root hive (`HKLM`, `HKCU`, `HKCR`, `HKU`, `HKCC`, or full names such as `HKEY_LOCAL_MACHINE`); both `\` and `/` are accepted as separators.  
Setting `view` to `"64"` or `"32"` accesses the corresponding WOW64 registry view on 64-bit Windows.

### reg_read

Reads the list of subkeys and the values of a registry key, or one specified value.

Table: Arguments of reg_read

| Argument | Type | Required | Description |
|---|---|---|---|
| `key` | string | Yes | Registry key path |
| `value` | string | | Value name to read (an empty string reads the default value; when omitted, returns all subkeys and values) |
| `view` | string | | `"64"` or `"32"` |
| `offset` | integer | | Number of listing entries to skip (subkeys first, then values; pass the previous `next_offset` to continue) |

The output contains `key`, `subkeys`, `values` (`name`, `type`, `data`, `expanded`, `data_truncated`), `truncated`, and `next_offset`.  
A listing stops at the output limit with `truncated: true` and the continuation position `next_offset`.  
Data of a value longer than half the output limit is cut and marked `data_truncated: true`. Strings are cut at a character boundary, and `REG_MULTI_SZ` by dropping trailing strings (when the first string alone exceeds half the limit, it is cut at a character boundary and returned as the only one). Binary data is cut before base64 encoding, to about 3/8 of the output limit, so that the encoded length fits in half the output limit.

`data` is formatted according to the value type:

Table: Format of registry values

| type | Format of data |
|---|---|
| `REG_SZ`, `REG_EXPAND_SZ` | String (for `REG_EXPAND_SZ`, the value with environment variables expanded is also returned in `expanded`) |
| `REG_MULTI_SZ` | Array of strings (`string[]`) |
| `REG_DWORD`, `REG_QWORD` | Number |
| Others (`REG_BINARY`, etc.) | Base64 string |

### reg_write

Creates or updates a registry value (creating the key if it does not exist).

Table: Arguments of reg_write

| Argument | Type | Required | Description |
|---|---|---|---|
| `key` | string | Yes | Registry key path |
| `value` | string | | Value name (an empty string writes the default value; when omitted, only the key is created) |
| `type` | string | | `REG_SZ` (default), `REG_EXPAND_SZ`, `REG_MULTI_SZ`, `REG_DWORD`, `REG_QWORD`, `REG_BINARY` |
| `data` | any | | Value data to write |
| `view` | string | | `"64"` or `"32"` |

The output contains `key`, `created_key`, and `value`.

### reg_delete

Deletes a registry value or key (deleting a root hive itself is refused).

Table: Arguments of reg_delete

| Argument | Type | Required | Description |
|---|---|---|---|
| `key` | string | Yes | Registry key path |
| `value` | string | | Value name to delete (an empty string deletes the default value; when omitted, deletes the key itself) |
| `recursive` | boolean | | Delete the key and all of its subkeys recursively (without this flag, keys with subkeys return an error) |
| `view` | string | | `"64"` or `"32"` |

Returns the path of the deleted value or key in `deleted` (`key\value name` when a value was deleted).

## Verified scope

The table below mainly covers the following tools and items:

- **Investigation tools**: `fs_diff`, `archive_list`, `archive_read`, `log_read_file`, `net_list_connections`, `net_get_config`, `proc_inspect`
- **Extended items**: host information of `sys_get_info`, `proc_list`, `disk_list`, `tail_lines` of `fs_read`, `diff` of `fs_edit`, `search_grep`, and paging with `offset` in the listing tools
- **Metrics, DNS, TLS, and listeners**: `cpu_usage` and `cgroup` of `sys_get_info`, `cpu_percent` of `proc_list` and `proc_inspect`, `io_stats` of `disk_list`, `stats` of `net_list_interfaces`, `dns_types`, `nameserver`, and the TLS fields of `net_check`, and `processes` of `net_list_listeners`
- **Execution control and checks**: limits on jobs and commands running at once, `job_write` while an earlier write is still pending, the `until` match of `job_read`, checking the target, and destination names that cannot be resolved through a proxy

Table: Verified scope

| Target | Status | Method and environment |
|---|---|---|
| Cursors, item and byte boundaries, availability | Verified | Automated tests (WSL, Oracle Linux 8.10, amd64, glibc 2.28, Go 1.27.5) |
| All of the tools and items above on Linux | Verified | CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), glibc, Go 1.27.5) and automated tests (`go test -race ./internal/tools ./internal/server`) |
| The OS-independent behavior (`fs_diff`, `archive_list`, `archive_read`, `log_read_file`, `tail_lines` of `fs_read`, `diff` of `fs_edit`, paging of the listings) on Windows and macOS | Verified | CI (`windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| `net_list_connections`, `net_get_config`, `proc_inspect`, the host information of `sys_get_info`, and `cpu_time_ms`, `threads`, and `vsz_bytes` of `proc_list` on Windows | Verified | CI (`windows-latest` (Windows Server 2025), Go 1.27.5) |
| Linux with musl | Unverified | None |
| The `auto` limit of `net_request_http` (text between the base64 limit and the output limit is not cut, text over the output limit is cut, binary of the same size is cut at the base64 limit, and `max_bytes`) and `headers_multi` (several `Set-Cookie` values with commas, a single-valued header is not included, omitted when there is none) | Verified | Automated tests with an `httptest` server (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| `cursor` and `next_cursor` of `search_grep` (the same results as continuing with `offset`, earlier files not opened, the position in walk order, files added and removed and a removed `cursor` path, errors for different conditions, a malformed `cursor` and `offset` together with it, several matches on one line with `multiline`) and `group_by_file` (the shape, the error with other than `content`, continuing a page that ends inside a file) | Verified | Automated tests with a prepared tree (`internal/tools`). CI is the same as the row for the `auto` limit of `net_request_http` |
| Speed of continuing with `cursor` on a very large tree | Unverified | None |
| Following with `log_read_file` (`follow`, `cursor`, `wait_ms`: reading appended lines, an unfinished last line, `rotated` and `truncated`, waiting and cancellation, `cursor` when `max_matches` is exceeded, the `.gz` error, the check of the paths in `cursor`, argument checks) | Verified | Automated tests (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| `cursor` and `next_cursor` of `log_query` (Linux: continuing pages and the presence of `next_cursor` with recorded `journalctl` output; Windows: continuing by `EventRecordID`) | Verified | Automated tests (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), Go 1.27.5) |
| The `journalctl --version` detection and skipping `--reverse -n 1` on systemd 250 and later | Verified | Automated tests (`internal/tools`; versions 239, 249, 250, and unreadable output). CI (`ubuntu-latest` (amd64)). The check that `journalctl --reverse -n N` returns the newest `N` entries of the real journal is skipped where `journalctl` is missing or the journal is empty |
| `log_query` on a real systemd older than 250 | Unverified | None |
| `fields` and `case_sensitive` of `log_query` (selecting names, the rules that `*` leaves out, `Data1`, `Data2`, ... with recorded JSON and RenderedXml) | Verified | Automated tests (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), Go 1.27.5) |
| The fields that `fields` returns for entries of a real journal and Event Log | Unverified | None |
| The range check and cancellation of `sample_ms`, `cpu_usage` (ratios from the difference of `/proc/stat` and `GetSystemTimes`, the old format with fewer columns), `cpu_percent` and `sort: cpu_percent` (reused PIDs and processes that start or end during the measurement, a measured CPU-burning child process), and `io_stats` of `disk_list` (parsing of `/proc/diskstats` and the exclusion rules, rates and `util_percent`, measured `devices`) | Verified | Automated tests (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), Go 1.27.5) |
| `stats` and `sample_ms` of `net_list_interfaces` (conversion from a fake `/sys/class/net` tree and from `MIB_IF_ROW2` values, the rate calculation and a decreasing counter, non-negative values on the real interfaces) | Verified | Automated tests (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), Go 1.27.5) |
| `dns_types` and `nameserver` of `net_check` (A, AAAA, CNAME, MX, TXT, SRV, NS, PTR, a failure per type, retry of a truncated answer over TCP, connecting to the resolved address, an unknown type and a malformed `nameserver`, refusal by `--deny-private`) | Verified | Automated tests (`internal/tools`) with a UDP and TCP DNS server on 127.0.0.1 started by the test. CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| `dns_types` of `net_check` against the name servers of the OS configuration (without `nameserver`) and against external name servers | Unverified | None |
| `cipher_suite`, `alpn`, `ip_sans`, and `sha256` of `tls`, and `chain` of `tls_chain` (negotiating `h2` and `http/1.1`, the order the server sends the certificates, `is_ca`) | Verified | Automated tests (`internal/tools`) with an `httptest` TLS server. CI is the same as the row of `dns_types` and `nameserver` of `net_check` |
| `net_list_listeners` on Linux: the per-process scan and `processes` (a socket shared by several processes, one socket on several descriptors, a listener with no owner, a missing `/proc`) | Verified | Automated tests (`internal/tools`) with a fake `/proc` tree. The `pid` of a real listener: CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), Go 1.27.5) |
| `processes` for a socket shared by processes in a real environment, such as nginx workers | Unverified | None |
| `process` of `net_list_listeners` and `net_list_connections` on Windows over a connection where `tasklist` is refused (such as SSH as a user who is not an administrator) | Verified | CI (`ssh-windows-space.test.sh` in the `ssh-windows` job, Windows Server 2025). Over SSH as a user in the groups `Users` and `openssh users`, `tasklist` fails with `Access denied` and the sockets of sshd have `process` |
| Omission of `stats` of `net_list_interfaces` on macOS | Unverified | None |
| `cgroup` of `sys_get_info` on cgroup v2 | Verified | Automated tests and CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64)) |
| `cgroup` of `sys_get_info` on cgroup v1, hybrid, a container without a cgroup namespace, limits of parent directories, and omission of unreadable items | Verified | Automated tests (`internal/tools`) with fake trees of `mountinfo`, `/proc/self/cgroup`, and cgroup files. Not verified on a real host |
| `steal_percent` of `cpu_usage` on a virtual machine with real steal time | Unverified | None |
| `cgroup` on a real cgroup v1 or hybrid host | Unverified | None |
| `io_stats_error` of `disk_list` on Windows with the disk performance counters disabled | Unverified | None |
| Omission of `cpu_usage`, `cpu_percent`, and `cgroup` on macOS and other operating systems | Unverified | None |
| `--max-jobs` and `--max-exec` (defaults, `0` for no limit, an immediate error at the limit, finished jobs not counted, internal commands of investigation tools not counted) | Verified | Automated tests (`internal/config`, `internal/jobs`, `internal/tools`, `cmd/backscratcher`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| A `job_write` while an earlier write is still pending (waiting for that write within the call's wait time, an error when it is still unwritten at the end of the wait, EOF reserved by `close`, `input` and `close` together, and `job_stop` and job end not waiting for the write) | Verified | Automated tests (`internal/jobs`, `internal/tools`). The CI matrix is the `--max-jobs` and `--max-exec` row |
| Retention of finished jobs (80 jobs ending together leave 50, a job that started first and ended last is kept, running jobs are not discarded, and the `not found` error of a discarded job) | Verified | Automated tests (`internal/jobs`). Linux (amd64), Go 1.27.5 |
| `job_write` cancellation and check order (cancellation ends only the wait for the earlier input, an unencodable `input` changes neither the terminal size nor `close`, and closing the input of a pseudo-terminal job delivers EOF) | Verified | Automated tests (`internal/jobs`, `internal/tools`). Linux (amd64), Go 1.27.5 |
| `job_read` waiting on output arrival, and the `until` window (new output and up to 64 KiB before it) | Verified | Automated tests (`internal/limit`, `internal/tools`). The CI matrix is the `--max-jobs` and `--max-exec` row |
| Binding a `--confirm` approval to the target state at the time of the question (existence, kind, identity, and for a regular file or a symbolic link the size, modification time, and link text). Checking identity immediately before `fs_write`, `fs_edit`, `fs_mkdir`, `fs_chmod`, `fs_move`, the destination of `fs_copy`, `fs_symlink`, `fs_remove`, and `save_to` of `net_request_http`, with or without confirmation | Verified | Automated tests (`internal/tools`). Linux. CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5). `O_NOFOLLOW` on Unix is the Linux and macOS CI |
| Comparing the identity of an opened handle on Windows | Verified | Automated tests (`internal/tools`). CI (`windows-latest`, Windows Server 2025) |
| `--deny-unresolved` for a proxied `net_request_http` (by default the request is sent and `result.reason` is `unresolved: denied ranges not checked`; with the flag it is refused; with no `--deny-private` it does nothing) | Verified | Automated tests (`internal/tools`, `internal/server`, `internal/policy`). The CI matrix is the `--max-jobs` and `--max-exec` row |
| `fs_du` (`depth`, `top`, `total`, `apparent`, exposure in the default read-only mode and under `--tools`, refusal by the read policy, symbolic links not followed, the cancellation error and `incomplete` on timeout, argument checks) | Verified | Automated tests (`internal/tools`, `internal/server`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| `fs_du` counting hard links to the same file once | Verified | Automated tests (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| `fs_du` on Windows (apparent-size count; hard links not told apart) | Verified | Automated tests (`internal/tools`). CI (`windows-latest` (Windows Server 2025), Go 1.27.5). Creating links needs a privilege, so the tests leave out link entries there |
| `bytes` of `fs_du` by blocks agreeing with `du`, staying on one file system (`cross_filesystems`), and the time on a very large tree | Unverified | None |
| `data_query` (reading JSON, JSONL, YAML, CSV, TSV, and INI, the `auto` decision, jq expressions, stopping at `max_results`, empty `$ENV` and `env`, errors of `input` and `inputs`, the 32 MiB limit, timeout and cancellation, exposure in the default read-only mode, refusal by the read policy, argument checks) | Verified | Automated tests (`internal/tools`, `internal/server`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| `sqlite_query` (fetching rows, `params`, `max_rows`, the schema and `row_counts`, refusing writes, several statements, `ATTACH`, and writing `PRAGMA`s with the database left unchanged, timeout, exposure in the default read-only mode, refusal by the read policy, argument checks) | Verified | Automated tests (`internal/tools`, `internal/server`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| `sqlite_query` reading a WAL database whose `-shm` file cannot be created with `immutable=1` | Verified | Automated tests (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), Go 1.27.5). On Windows and macOS the test is skipped, because directory permissions do not reproduce the case |
| `sqlite_query` on a WAL database whose `-shm` file cannot be created on Windows and macOS, a database with changes left in the WAL, a `data_query` input over 32 MiB (where a sparse file cannot be made), a damaged database | Unverified | None |
| bzip2, zstd, and xz in `log_read_file`, `archive_list`, and `archive_read` (format detection by content, listing and reading `.tar.bz2`, `.tbz2`, `.tbz`, `.tar.zst`, `.tzst`, `.tar.xz`, `.txz`, single `.bz2`, `.zst`, and `.xz`, an extension that does not match the content, damaged input, the zstd window and xz dictionary limits) | Verified | Automated tests (`internal/tools`; `.bz2` data made with `bzip2` and kept in the repository, `.zst` and `.xz` data made inside the tests). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| Archives made by the real `tar`, `zstd`, `xz`, and `bzip2` commands other than the test data above | Unverified | None |
| `merge`, `since`, `until`, and `time_format` of `log_read_file` (reading each format, filling in the year of a `syslog` time, lines without a time, the order of merged files, the combination with `tail_lines`, `warnings` for a file whose time cannot be found, the error when combined with `follow`) | Verified | Automated tests (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| Reading a time without a zone in a target time zone other than UTC, in `log_read_file` | Unverified | None |
| `container_list` and `container_logs` against a fake Engine API server on a Unix socket: Docker and Podman detection, the list and the `inspect` fields `health` and `restart_count`, `filter`, multiplexed and TTY logs, `since`, `grep` and `timestamps`, dropping the oldest lines at the output limit, the error for a response over 64 MiB, sending no method other than `GET`, rejection by the policy, an unreachable or unresponsive socket and cancellation, argument validation | Verified | Automated test (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5). On `windows-latest` only the argument validation and the policy rejection run and the fake-server tests are skipped |
| `container_list` and `container_logs` against Podman 4.9.4 on Linux (rootless, `$XDG_RUNTIME_DIR/podman/podman.sock`): the `stdout` and `stderr` streams and `timestamps` | Verified | Real machine (Oracle Linux 8.10, x86_64). The automated test `TestContainerLive` runs when an engine is reachable and is skipped otherwise |
| `container_list` and `container_logs` against Docker (the list and logs of a busybox container that the test starts) | Verified | Automated test (`TestContainerLive`, which starts a container when `docker` is present). CI (Docker on the `ubuntu-latest` (amd64) and `ubuntu-24.04-arm` (arm64) runners, Go 1.27.5) |
| The error of `container_logs` for a log over 64 MiB of a real container (a log of about 79 MB, which can be read with a lower `tail_lines`) | Verified | Real machine (Oracle Linux 8.10 on WSL2, x86_64, Podman 4.9.4 (rootless)) |
| Connecting through a Windows named pipe (`//./pipe/docker_engine`) and Docker on Windows | Unverified | None (the pipe is opened with `os.OpenFile` of the standard library and has not been run on Windows) |
| cron in `sched_list` against a prepared file tree: the user column of `/etc/crontab` and `/etc/cron.d`, leaving out environment lines and comments, special strings such as `@reboot`, user crontabs, the executable files of `/etc/cron.<period>`, unreadable files, rejection by the read policy | Verified | Automated test (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), Go 1.27.5). Skipped on Windows and macOS |
| Parsing the recorded JSON and table of `systemctl list-timers`, the `TimersCalendar`, `TimersMonotonic`, `Result`, `ExecMainStatus` and `ExecStart` of `systemctl show`, and the recorded `schtasks /query /fo csv /v` (several triggers and actions, a repeated header, hexadecimal results) in `sched_list`, the argument validation, and the macOS error | Verified | Automated test (`internal/tools`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| `sched_list` on a real machine with systemd 239 (the table output and `systemctl show`) | Verified | Real machine (Oracle Linux 8.10, x86_64). The automated test `TestSchedLive` runs when `systemctl` works and is skipped otherwise |
| `sched_list` with the systemd JSON output (systemd 259) and real jobs of the Windows Task Scheduler (`schtasks` in English) | Verified | Automated test (`TestSchedLive`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), Go 1.27.5) |
| `schtasks` output of the Windows Task Scheduler in display languages other than English | Unverified | None |
| `batch_call`: results in the given order, the `error` for a tool that is not allowed, unknown, itself or changes the target, argument validation, the policy and `--redact`, one audit record per call, refusing a tool that needs confirmation, dividing the output limit, cancellation, exposure in the default read-only mode, and the five calls of `triage` | Verified | Automated test (`internal/server`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| Progress notifications of `fs_copy`, `log_query` and `job_read` (with and without `progressToken`, the total bytes, the notification at the end and the file name of `fs_copy`, the number of entries read and no `total` of `log_query`, the notifications while waiting and no notification without waiting of `job_read`) | Verified | Automated test (`internal/tools`; for `log_query`, `scanLog` is called directly with a simulated log reader). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| Progress notifications of `log_query` with a real journal and Event Log | Unverified | None |
| Display of progress notifications by the client of each agent | Unverified | None |
| Notice of a lost part of a long line by `fs_read` (`truncated` and the omitted `sha256`, with both `line_start` and `tail_lines`, for a line over the output limit and for a limit that falls inside a 3-byte or 4-byte character; a long line before the range is not reported) | Verified | Automated tests (`internal/tools`). Linux (amd64), Go 1.27.5 |
| Error of `fs_read` when one character does not fit in `max_bytes` of a `text` byte range (`max_bytes` 1 and 2 on "日本語", with `offset`, Shift_JIS, a character cut by the end of the file) and restoring it with a wider width | Verified | Automated tests (`internal/tools`). Linux (amd64), Go 1.27.5 |
| `next_line` of `fs_read` being at least `line_start`, with the maximum `int` for `line_start` and the cap (100000) for `max_lines` | Verified | Automated tests (`internal/tools`). Linux (amd64), Go 1.27.5 |
| The argument range rule (a value above the cap and a negative value being input errors that carry the argument, the cap and the value; the cap and `0` being accepted; the time, byte and line, count, and `cols` / `rows` arguments of the tables, the specified `timeout_sec` of `job_start`, `max_bytes` 65537, `max_lines` 100001 and a negative `line_start` of `fs_read`, `timeout_sec` of 9223372037 seconds or more, `cols` 70000 of `job_start` and `job_write` with `job_write` leaving the terminal size unchanged, the `wait_ms` cap of `log_read_file`, negative `offset`) | Verified | Automated tests (`internal/tools`, `internal/config`). Linux (amd64), Go 1.27.5 |
| `--init-timeout` above `--max-timeout` being a startup error | Verified | Automated tests (`internal/config`, `cmd/backscratcher`). Linux (amd64), Go 1.27.5 |
| `truncated` and `sha256` of `fs_read` (`max_bytes` 65537, above the output limit, being an error so that a whole-file read never gets a false `truncated`, a `max_bytes` at the limit on a file that goes on, `max_bytes` omitted, `text` and `base64`) | Verified | Automated tests (`internal/tools`, `internal/server`). Linux (amd64), Go 1.27.5 |
| Cancelled calls returning the cancellation error (every mode of `fs_read` and its line, tail and newline-count readers, `fs_list`, `fs_stat`, `fs_manifest`, the line scan and `multiline` of `search_grep`, `fs_du`, `fs_diff`, `fs_edit`, `data_query`, path completion) | Verified | Automated tests (`internal/tools`, `internal/wire`). Linux (amd64), Go 1.27.5 |
| `newline` of `fs_write` (passing `cr` and `mixed` as `fs_read` reports them and keeping the original bytes; `lf`, `crlf`, and `cr` converting CRLF, LF, and lone CR alike) | Verified | Automated tests (`internal/textenc`, `internal/tools`). Linux (amd64), Go 1.27.5 |
| File kind (`file`, `dir`, `symlink`, `other`) reported by `fs_stat`, `fs_list`, and related tools | Verified | Automated test (`internal/fswalk`). Linux (amd64), Go 1.27.5 |
| Cancellation of `reg_read` and `reg_delete` on Windows (an already cancelled call returns the cancellation error when listing values, reading a named value, and reading a key with only subkeys, and when deleting a value, a key, and a tree, and deletes nothing; cancellation after the listing is read; cancellation partway through a recursive deletion leaves the remaining keys and the specified key) | Verified | Automated tests (`internal/tools`). CI (`windows-latest` (Windows Server 2025, amd64), Go 1.27.5) |
| Response time of a cancelled read of a very large file | Unverified | None |
| `svc_control` on Linux system units (`sudo: true`): `start`, `stop`, `mask`, `unmask`, `reset-failed`, `daemon-reload`, the error of a unit that fails to start, and `in_progress` when `wait_sec` runs out | Verified | Automated tests (test-only units placed under `/run/systemd/system`) on CI ubuntu-latest (systemd 259) |
| `daemon-reload` of `svc_control` on Linux with `--user` | Verified | Automated tests on CI ubuntu-latest |
| `pause` and `continue` of `svc_control` on Windows | Verified | `backscratcher` as an elevated administrator on a Windows 11 (build 26300.9974, amd64) virtual machine over ssh (OpenSSH_for_Windows 9.5p2), on `seclogon` |
| Running out of time in `svc_control` on a real Windows service (`in_progress` of `stop`, and the error of `restart`) | Verified | Automated tests (registering a test-only service). CI windows-latest (Windows Server 2025) |
| `svc_control` on Windows: the error of a service that ends while it starts (`start`, `restart`), `start` of a service that ends with exit code 0, and the error of `start` while the service stops | Verified | Same as above |
| `pause` and `continue` of `svc_control`: the error of a Windows service that stops instead | Verified | Automated tests (with prepared sequences of states). Unverified with a real service |
| `restart` of `svc_control` on an existing Windows service that takes long to stop | Verified | Connected over SSH to Windows 11 Enterprise (build 26300, x64, a Hyper-V virtual machine) and restarted `W3SVC` of IIS while it handled an ASP request that takes 15 seconds to respond. With the default `wait_sec` of 30, it waited about 15 seconds for the request to finish and then started the service. With `wait_sec: 3`, it returned the error that the service did not stop in time and was not started, and once stopped, the service stayed `stopped` until `start` |

## Limitations

- `cpu_usage` and `cpu_percent` work on Linux and Windows only, and `cgroup` on Linux only. On other operating systems these fields are omitted. On other operating systems `disk_list` itself returns an unsupported error.
- Windows does not report `iowait_percent`, `steal_percent`, or `io_time_ms`.
- Linux CPU time has clock-tick resolution, so a short `sample_ms` gives coarse `cpu_usage` and `cpu_percent`.
- `stats` of `net_list_interfaces` works on Linux and Windows only ([`net_list_interfaces`](#net_list_interfaces)).
- `nameserver` of `net_check` takes an IP address only, not a host name. DNS queries use UDP (and TCP for a truncated answer) only; DoT and DoH are out of scope. The A and AAAA resolution with `nameserver` is done by the Go implementation, so its result can differ from the OS name resolution (cache, systemd-resolved, NRPT on Windows). The Go implementation decides from the OS configuration how a hosts file is used.
- `alpn` of `net_check` is the result within the `h2` and `http/1.1` that `net_check` offers.
- `processes` of `net_list_listeners` covers only processes that can be read on Linux (without root, not the processes of other users). To find the other processes that hold a listening socket, it reads `/proc/<pid>/fd` of every process.
- On Windows, `devices` of `disk_list` covers at most 64 drives ([`disk_list`](#disk_list)).
- `net_list_connections`, `net_get_config`, and `proc_inspect` work on Linux and Windows only. On other operating systems (macOS) they return an error that names the commands to use instead.
- On Windows, `proc_inspect` does not report some of the fields. On Linux, details of another user's process need root ([`proc_inspect`](#proc_inspect)).
- `archive_list` and `archive_read` neither write nor extract an archive. Walking a compressed tar stops at 1 GiB of decompressed data (`incomplete`), and `archive_read` decompresses at most 64 MiB. `.7z` and `.rar` are not supported. A single `.bz2`, `.zst`, or `.xz` file is read with the same limits as `.gz`. A zstd window or an xz dictionary above 64 MiB is an error.
- `log_read_file` scans at most 1000 files per call and at most 256 MiB of decompressed data per compressed file. `merge` reads at most 64 files.
- Following with `log_read_file` does not handle compressed and UTF-16 files. Lines written to the old file just before a rotation are not read. A `cursor` position is a byte position, so a file that is rewritten but keeps the same size and identity is not detected as changed.
- `next_cursor` of `log_query` is returned when older entries may remain, so when the last page is filled exactly, the next call returns an empty result.
- Continuing `log_query` with `cursor` can miss entries when the log content disappears between calls (journal vacuuming, Event Log overwriting).
- `merge`, `since`, and `until` of `log_read_file` read only the time at the start of a line. They do not handle a time in the middle of a line, a time inside a multi-line format such as a JSON field, or a file with no time in its first 50 lines. When the times in one file go backwards, the lines keep the file's order, so the whole result is not sorted by time. `merge` opens 64 files at once, and with `tail_lines` it holds the last lines of each file (at most `10000`).
- `bytes` of `fs_du` by blocks is the sum of the block counts the file system reports (in units of 512 bytes). On Windows, and where the block count is not reported, it is the apparent size. To count hard links once, `fs_du` keeps the identity of each file that has several links.
- `data_query` reads the whole file into memory before evaluating the expression. The intermediate results of an expression do not limit memory use. The jq built-ins that gojq has, such as `input_filename`, `now`, `debug`, and `stderr`, work as they are.
- Every CSV and TSV value of `data_query` is a string and is not converted to a number or a boolean. The same holds for INI values. INI quoting, values that span lines, and variable expansion are not handled.
- `sqlite_query` does not change the database, and reads the `-wal` file when one is left. A database opened with `immutable=1` does not read the changes left in the WAL. Even a read-only connection may create the `-shm` file when it opens a WAL database.
- `sqlite_query` runs only one statement. It does not stop calls of functions (such as `random()`) inside the statement. Only the virtual table modules included in `modernc.org/sqlite` are available.
- `fs_diff` does not compare files larger than 32 MiB or binary files.
- Continuing a search with the `cursor` of `search_grep` does not open the earlier files but reads the directory listings. The position is the path and line at the time the `cursor` was made, so lines added or removed in the earlier part of the same file between calls can duplicate or drop results.
- The `cursor` of `search_grep` checks the search conditions through a summary value. It does not check the contents of the files.
- With `auto` in `net_request_http`, text in a charset declared by `Content-Type` can exceed the output limit after conversion to UTF-8.
- The `total` of the `fs_copy` progress notifications is the total size of the regular files counted before the copy. When a file grows during the copy, `progress` can exceed `total`. A file smaller than 1 MiB is copied in one step and is not split into several notifications.
- The progress notifications of `job_read` are sent only while it waits with `wait_sec`. They do not carry the content or amount of output that arrives during the wait.
- The progress notifications of `log_query` report in between only when `grep` reads several pages. Without `grep`, one notification is sent when the reading ends.
- Continuing a listing gathers the result again from the start and skips with `offset`. When the target changes between calls, the continuation can shift from the earlier result.
- A `job_read` `until` match that spans more than 64 KiB can be missed.
- The `until` window can start in the middle of a line, so a `^` anchor without `(?m)` can match in the middle of the output.
- On Windows, a write blocked on the stdin pipe is not interrupted by closing stdin. The background writer ends when the process ends. `job_write` waits for that write only within the call's wait time, and `job_stop` does not wait.
- [Checking the target](#checking-the-target) stops the named path itself from being replaced. It does not stop a parent directory from being replaced. It also does not cover the moment between the check and the system call.
- For a symbolic link, the snapshot taken when asking records the link itself: existence, kind, identity, size, modification time, and link text. A change to the content of the file the link points to is not seen when the link itself is unchanged.
- For a proxied `net_request_http`, the address that `backscratcher` on the target resolves is not guaranteed to be the address the proxy connects to. `--deny-unresolved` does not close that gap.
- `container_list` and `container_logs` do not support containerd (`crictl`, `ctr`) or Kubernetes. Access to an Engine API socket amounts to root on that host ([`container_list`](#container_list)).
- `container_logs` reads the whole response, up to 64 MiB, before it splits lines. A response over 64 MiB is an error. `tail_lines` is at most `10000`, and there is no `offset` to continue. When the output limit is exceeded, the oldest lines are dropped.
- `health` and `restart_count` of `container_list` cover only the first 50 running containers. There is no argument to continue a list cut at the output limit; narrow it with `filter`.
- A Windows named pipe is opened with `os.OpenFile` of the standard library (no dedicated library). When all pipe instances are busy, it retries for about one second and then fails.
- cron in `sched_list` is Linux only. The cron `schedule` is as written, and `next_run` and `last_run` are not returned. The executable files of `/etc/cron.<period>` are returned with schedules such as `@hourly`, without the file-name rules of `run-parts` (such as leaving out files with an extension).
- `sched_list` on Windows uses `schtasks /query /fo csv /v`, not COM. `next_run` and `last_run` stay in the format `schtasks` prints (it depends on the regional settings), and `enabled` recognizes only the English and Japanese displays; it is omitted in other display languages.
- `systemd` in `sched_list` covers system timers only, not user timers (`systemctl --user`). `schedule` is the `OnCalendar` and similar settings as `systemctl show` prints them.
- `batch_call` runs only tools with the read-only annotation and does not run a tool that needs confirmation (`--confirm`). One call accepts at most 20 calls, and the output limit of each call gets smaller as the number of calls grows ([`batch_call`](#batch_call)).
