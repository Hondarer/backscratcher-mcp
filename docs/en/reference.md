# backscratcher Reference

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/reference.md](../ja/reference.md)) is the single source of truth (SSOT) and takes precedence if they differ.

This document defines the startup options, restrictions (policy), MCP server behavior, audit log, and limitations of `backscratcher`.  
For installation and usage examples, see the [User Guide](user-guide.md); for security and operational design, see the [Operations Guide](operations.md).

Related reference material is split into the following documents:

- [Tools Reference](tools.md) — Common specification of all tools, encodings and line endings, tool list, and inputs and outputs of each tool
- [Client Subcommands Reference](client.md) — Transfer with the local machine (`bridge`), SSH route proxy (`connect`), and use from the shell (`session`, `call`, `tools`)
- [Development Guide: Starting and ending processes](development.md#starting-and-ending-processes) — Shell invocation, PowerShell standard input, starting with `argv`, environment variables, capturing a session environment, and how processes are ended

## Contents

- [Starting](#starting)
- [Restrictions (policy)](#restrictions-policy)
- [Behavior as an MCP server](#behavior-as-an-mcp-server)
- [Audit log](#audit-log)
- [Verified scope](#verified-scope)
- [Limitations](#limitations)

## Starting

### Syntax

```text
backscratcher --mcp [options]                      (target)
backscratcher bridge [bridge-options] -- COMMAND...  (local)
backscratcher bridge --profile NAME [bridge-options] [-- COMMAND...]  (local, uses a profile)
backscratcher connect [options] -H PROXY HOST PORT   (local, ProxyCommand of ssh)
backscratcher ssh-pass set|delete|list|dir [USER@HOST]  (local, stores SSH passwords)
backscratcher ssh|scp [ARGS...]                     (local, ssh and scp with the stored passwords)
backscratcher session start|status|stop|list|approve|logs [...]  (local, sessions for agents without MCP)
backscratcher call TOOL [--session NAME]... [--json-errors] [--pretty] [--field KEY] [KEY=VALUE ...]  (local, calls a tool of a session)
backscratcher tools [--schema] [TOOL ...]           (local, lists the tools of a session)
backscratcher args encode|decode [...]              (local and target, makes and checks --args-b64 values)
backscratcher profile list|show|dir [NAME]          (local, connection profiles)
backscratcher doctor --profile NAME [--connect]     (local, diagnoses a profile and its connection)
backscratcher register --agent AGENT --name NAME [...]  (local, prints the command or setting that registers it in an agent)
backscratcher remote-dns cleanup                    (Windows and Linux targets, cleans up --remote-dns-configure settings)
backscratcher completion bash|zsh|fish|powershell   (local, prints the completion script of a shell)
backscratcher help [COMMAND]                        (help)
backscratcher version
backscratcher --version
```

`--mcp` starts the process as an MCP server listening on standard input and output. The roles of the other subcommands are:

- **`bridge`**: Local relay subcommand that connects to `backscratcher` on the target ([Transfer with the local machine (bridge)](client.md#transfer-with-the-local-machine-bridge)). `bridge` and `session start` record locally handled operations in the [local audit log](client.md#local-audit-log) (`--log-file`, `--log-max-bytes`, `--no-log`), and `--reconnect` and `--reconnect-timeout` restore the connection after a loss ([Reconnect](client.md#reconnect---reconnect)).
- **`connect`**: Subcommand for the `ProxyCommand` of `ssh` that relays the SSH connection through an SSH route proxy (HTTP `CONNECT`) ([SSH route proxy (connect)](client.md#ssh-route-proxy-connect)).
- **`ssh-pass`, `ssh`, `scp`**: `ssh-pass` stores passwords for password-authenticated SSH servers. `bridge` and `session start` (for the `ssh` they start) and `backscratcher ssh` pass stored passwords to `ssh` through `SSH_ASKPASS`. `backscratcher ssh` and `backscratcher scp` wrap `ssh` and `scp`; placed under the names `ssh` and `scp`, the executable behaves the same without the subcommand (for VS Code's `remote.SSH.path`). See [Storing SSH passwords (ssh-pass)](ssh-password.md).
- **`session`, `call`, `tools`**: Let agents that cannot register MCP servers use the target's tools through shell commands ([Use from the shell (session, call, tools)](client.md#use-from-the-shell-session-call-tools)). `call` changes output shape with `--pretty` (indented JSON) and `--field KEY` (value of a top-level key only). Given `--session NAME` more than once, it calls only read-only tools in several sessions and prints one JSON object keyed by session name. For the exit codes in this case, see [Calling in several sessions](cli-without-mcp.md#calling-in-several-sessions). `session start --verbose` records use of the kept tool list in the session log.
- **`completion`**: Prints the completion script for bash, zsh, fish, or PowerShell to standard output (see [Shell completion](cli-without-mcp.md#shell-completion)). A missing or unknown shell exits with code 2.
- **`args`**: Makes values for `--args-b64` ([Passing options in Base64 (--args-b64)](#passing-options-in-base64---args-b64)).
- **`profile`, `register`**: `profile` handles profiles describing how `bridge` is started for a target, used by `bridge --profile` and `session start --profile`. `register` prints the command or setting that registers `bridge` in an agent (it runs nothing). See [Connection profiles (profile)](client.md#connection-profiles-profile) and [Generating registration commands (register)](client.md#generating-registration-commands-register).
- **`doctor`**: Checks a profile and, with `--connect`, the connection to the target ([Connection diagnostics and recovery](client.md#connection-diagnostics-and-recovery)).
- **`remote-dns cleanup`**: On a Windows or Linux target, removes resolver settings left by a `--remote-dns-configure` server that was killed. Needs an elevated administrator session on Windows and root on Linux ([Recovery from a forced exit](remote-dns.md#recovery-from-a-forced-exit), [Rewriting `/etc/resolv.conf`](remote-dns.md#rewriting-etcresolvconf---remote-dns-configure)).

If none of `--mcp`, `--version` and a subcommand is given, `backscratcher` prints a one-line error and a short usage to standard error and exits with code 2. Help and exit codes are the same for every subcommand (see [Help and exit codes](#help-and-exit-codes)).

### Help and exit codes

`backscratcher help`, `backscratcher -h` and `backscratcher --help` print the list of subcommands and the options of `--mcp` to standard output. The help of each subcommand is printed to standard output by `backscratcher help COMMAND`, `backscratcher COMMAND help` and `backscratcher COMMAND --help` (or `-h`). The same holds for the commands of `session` and `ssh-pass` (for example `backscratcher session list --help`). For `bridge` and `session start`, only `help`, `-h` and `--help` before the command to start (before `--`) ask for help. `backscratcher version` and `backscratcher --version` print the version to standard output. Help and the version exit with code 0.

A usage error (an unknown option, subcommand or tool, a bad value, a missing argument) prints a one-line error and a short usage to standard error and exits with code 2.

The exit codes of every subcommand (including `--mcp`) are as follows. Non-zero values stay within 1 to 125, and 3 is not used (Windows `abort()` uses it).

Table: Exit codes

| Exit code | Meaning |
|---|---|
| 0 | Success, including explicit help and the version. Also when `--mcp`, `bridge` or a foreground `session start` stops on SIGINT or SIGTERM, and when `--mcp` stops on SIGHUP on Unix |
| 1 | A failure while running (including an error reported by a tool) |
| 2 | Wrong usage |
| 4 | No session, or the connection to the session or the target was lost |
| 5 | Interrupted (Ctrl+C cancelled a `call`, stopped `session start --detach` while it waited for the connection, or stopped a password prompt) |

`backscratcher ssh` and `backscratcher scp` are the exception to this table. Their exit code is that of `ssh` and `scp`, and a failure of the wrapper itself (for example when `ssh` or `scp` is not found) exits with 255, as a failure of `ssh` itself does (see [Storing SSH passwords (ssh-pass)](ssh-password.md)).

### Options

Options whose value column is "None" take no value, and a value must not contain a space. A stray argument stops option parsing, so the options after it could not be interpreted; backscratcher therefore refuses to start and names the extra argument (for example `--mcp --allow-write true --allow-path /srv/app`).

Table: Startup options

| Option | Value | Default | Description |
|---|---|---|---|
| `--mcp` | None | | Run as an MCP server over standard input and output |
| `--version` | None | | Print the version to standard output and exit |
| `--args-b64` | Base64 of a JSON array of strings (repeatable) | | Treat the elements of the array as options placed at its position ([Passing options in Base64 (--args-b64)](#passing-options-in-base64---args-b64)) |
| `--no-compress` | None | | Refuses the channel compression that `bridge` asks for and connects without compressing (for a target with little CPU). Put it in the command that starts `backscratcher --mcp` on the target (the one in the profile, in the registration command that `register` generates, or in `command=` of `authorized_keys`) ([Channel compression](client.md#channel-compression---compress)) |
| `--finish-on-eof` | None | | At the end of standard input, write the responses to all requests already read before exiting ([Input, output and exit](#input-output-and-exit)) |
| `--log-file` | Path | See [Audit log](#audit-log) | Base path for the audit log (written to a daily file with the date inserted before the extension) |
| `--no-log` | None | | Disable audit logging (takes precedence over `--log-file`) |
| `--log-max-bytes` | Bytes (0 or more) | `52428800` (50 MiB) | Rotate the day's log to numbered files of the same day when it reaches this size. `0` means no size limit ([Audit log](#audit-log)) |
| `--max-output` | Bytes (1024 or more) | `65536` | Maximum output size per call |
| `--max-jobs` | Integer, 0 or more (`0` = no limit) | `32` | Maximum number of running `job_start` jobs, including PTY jobs (finished jobs are not counted) ([Restriction options](operations.md#restriction-options)) |
| `--max-exec` | Integer, 0 or more (`0` = no limit) | `16` | Maximum number of `exec_run` and `exec_sudo` calls running at once (fixed commands that investigation tools start internally are not counted) ([Restriction options](operations.md#restriction-options)) |
| `--timeout` | Duration (e.g., `90s`, `5m`) | `1m` | Timeout used when `timeout_sec` is omitted |
| `--max-timeout` | Duration | `30m` | Cap of every time argument of the tools (`timeout_sec`, `wait_sec`, `idle_ms`, `timeout_ms`, including the specified `timeout_sec` of `job_start`); it must be at least `--timeout`. Only `wait_sec` of `job_read` is not covered: its cap is fixed at 300 seconds. A larger value is an input error ([argument ranges](tools.md#output-limits)) |
| `--windows-shell` | `cmd`, `powershell`, `pwsh` | `powershell` | Default shell on Windows when `shell` is omitted |
| `--init-command` | Command line | | Setup run once in the background after the client connects; the environment variables it changes are stored in the same session environment as `env_init` ([Session environment](session-env.md#startup-initialization)) |
| `--init-shell` | Windows: `cmd`, `powershell`, `pwsh`. Linux: `sh`, `bash`, `pwsh` | Default shell | Shell that interprets `--init-command` (requires `--init-command`) |
| `--init-timeout` | Duration (greater than 0) | Value of `--timeout` | Time limit of `--init-command` (requires `--init-command`; a value above `--max-timeout` is a startup error) |
| `--tools` | Group and tool names (comma-separated) | `all` | Tools to publish (see [Restrictions (policy)](#restrictions-policy)) |
| `--allow-write` | None | | Publish the tools that modify the target and allow write transfers. Without it the target is read-only (see [Read-only (default)](#read-only-default)) |
| `--confirm` | Group and tool names, `destructive` | None | Tools that require user confirmation before execution |
| `--allow-path` | Directory (repeatable) | None | Directories that file tools may read and write |
| `--allow-read-path` | Directory (repeatable) | None | Directories that file tools may read (read-only) |
| `--allow-command` | Program name globs (comma-separated, repeatable) | None | Programs allowed to execute |
| `--deny-command` | Regular expression (repeatable) | None | Command line patterns to reject |
| `--allow-host` | Destinations (comma-separated, repeatable) | None | Network destinations that network tools may connect to |
| `--deny-private` | None | None (unrestricted) | Refuse connections to loopback, link-local, private, and unspecified addresses (`0.0.0.0/8`, `::/128`), including an address a permitted host name resolves to ([Network destinations](#network-destinations---allow-host)) |
| `--deny-unresolved` | None | None | With `--deny-private`, refuse a proxied `net_request_http` (an environment proxy, the client proxy, or the `proxy` argument) whose destination name cannot be resolved on the target. When omitted, the request is sent and noted in the audit log. With no `--deny-private` it does nothing ([Network destinations](#network-destinations---allow-host)) |
| `--unset-env` | Environment variable name globs (comma-separated, repeatable) | None | Environment variables excluded from child processes |
| `--redact` | None | | Mask secrets matching known patterns in tool output |
| `--redact-pattern` | Regular expression (repeatable) | None | Additional regular expression patterns to mask |
| `--permit-proxy` | None | | Enables the [HTTP proxy through the client](client-proxy.md) when paired with `--proxy` on `bridge` |
| `--remote-dns` | None | Disabled | Relay Linux/glibc `getaddrinfo` to the client; enable at both ends ([remote-dns](remote-dns.md)) |
| `--remote-dns-library` | Path | Build automatically | Prebuilt adapter matching target ABI; requires `--remote-dns`. A library that fails the check does not stop startup unless `--remote-dns-require` is given; the target continues without the adapter |
| `--remote-dns-require` | None | Disabled | On Linux targets, stop at startup with an error when the adapter cannot be prepared (no `cc` or glibc headers, musl, a `--remote-dns-library` that fails the check) instead of continuing without it. Without it the reason is recorded and the target continues. Requires `--remote-dns`; an error on targets other than Linux ([Linux targets where the adapter does not work](remote-dns.md#linux-targets-where-the-adapter-does-not-work)) |
| `--remote-dns-fallback` | None | Disabled | On Linux targets, resolve only the names the client answers as not existing with the target's own `getaddrinfo`; timeouts and relay failures do not fall back. Requires `--remote-dns`; an error on targets other than Linux ([Fallback to the target's resolver](remote-dns.md#fallback-to-the-targets-resolver)) |
| `--remote-dns-listen` | Loopback `IP:port` | Disabled | Run a DNS server on this address that answers A and AAAA queries through the client (for example `127.0.0.1:53`); requires `--remote-dns` and is required on Windows; on Linux it works with or without the adapter ([Windows targets](remote-dns.md#windows-targets), [Linux targets where the adapter does not work](remote-dns.md#linux-targets-where-the-adapter-does-not-work)) |
| `--remote-dns-configure` | None | Disabled | Routes OS name resolution through the client and undoes the change on exit. It affects the whole machine, so the user's approval is required before passing it. `--remote-dns-listen` must be a loopback address with port 53. Linux requires root ([Rewriting `/etc/resolv.conf`](remote-dns.md#rewriting-etcresolvconf---remote-dns-configure)). Windows requires an elevated administrator session ([Procedure (automatic configuration)](remote-dns.md#procedure-automatic-configuration)) |
| `--permit-forward-local` | None | | Permits local forwards and SOCKS5 connections originating from the target via `bridge` ([Port forwarding](port-forward.md)) |
| `--permit-forward-remote` | None | | Permits remote forwards listening on the target's loopback via `bridge` ([Port forwarding](port-forward.md)) |
| `--forward-remote-allow-port` | `PORT` or `PORT-PORT` (comma-separated, repeatable) | None (unrestricted) | Restricts target listening ports for remote forwards; requires `--permit-forward-remote` ([Port forwarding](port-forward.md)) |

Options may also be specified with a single hyphen, such as `-mcp`.  
Passing an unknown flag, a value of the wrong type, an out-of-range value or an invalid regular expression prints the reason and a short usage to standard error and exits with code 2.

### Passing options in Base64 (--args-b64)

`--args-b64 STRING` (or `--args-b64=STRING`) delivers values that contain spaces or quotes unchanged to `backscratcher` on the target, whatever shells lie on the way (each `ssh -T` hop and the target's login shell). `STRING` is the Base64 of a JSON array of strings listing the options (for example `["--init-command","call \"C:\\x y\\a.cmd\""]`). It consists of letters, digits, `-` and `_` only, so it needs no quoting in any shell.

- Before the options are parsed, each `--args-b64` is replaced, in its place, by the elements of its array. It can be combined with other options and given more than once. The command line after the replacement is parsed by the same rules as other options.
- Both the standard (`+`, `/`) and the URL-safe (`-`, `_`) Base64 characters are accepted, with or without trailing `=` padding.
- backscratcher prints a one-line error and a short usage to standard error and exits with code 2 when the value is not Base64, is not a JSON array of strings (not an array, or an element that is not a string), has an element that is `--args-b64` (or starts with `--args-b64=`), or when `--args-b64` has no value.

Make and check the value with `backscratcher args` on the local machine. `args` works the same on every OS and can also be used on the target.

```text
backscratcher args encode -- OPTION...
backscratcher args decode STRING
```

- `encode` makes the arguments after `--` a JSON array of strings and prints only its URL-safe Base64 without padding, on one line, to standard output. Without `--`, or with no argument after it, it exits with code 2.
- `decode` reads `STRING` by the same rules as `--args-b64` and prints each element as a JSON string (`"..."`), one per line. A value that contains a newline also fits on one line. On the same errors as `--args-b64`, it exits with code 2.

```console
$ backscratcher args encode -- --init-shell cmd --init-command 'call "C:\tools\setup dir\env.cmd"'
WyItLWluaXQtc2hlbGwiLCJjbWQiLCItLWluaXQtY29tbWFuZCIsImNhbGwgXCJDOlxcdG9vbHNcXHNldHVwIGRpclxcZW52LmNtZFwiIl0
$ backscratcher args decode WyItLWluaXQtc2hlbGwiLCJjbWQiLCItLWluaXQtY29tbWFuZCIsImNhbGwgXCJDOlxcdG9vbHNcXHNldHVwIGRpclxcZW52LmNtZFwiIl0
"--init-shell"
"cmd"
"--init-command"
"call \"C:\\tools\\setup dir\\env.cmd\""
```

### Input, output and exit

Table: Input, output and exit

| Item | Behavior |
|---|---|
| Standard input | Reads newline-delimited MCP JSON-RPC messages |
| Standard output | Writes only MCP JSON-RPC messages (never writes any other output) |
| Standard error | Writes diagnostic messages such as startup errors |
| Working directory | Current working directory at startup (typically the user's home directory over SSH) |
| End of standard input | By default treated as an SSH disconnect: requests in progress are cancelled and `backscratcher` exits. With `--finish-on-eof`, it writes the responses to all requests already read first (waiting up to each tool's timeout) |
| Normal exit | At the end of standard input, or upon receiving `SIGINT` or `SIGTERM` (on Unix also `SIGHUP`) (exit code 0) |
| Abnormal exit | When standard input ends with requests left unanswered, `backscratcher` prints their number to standard error and exits with code 1 |
| Cleanup on exit | Terminates all running jobs and commands and closes port forwarding, client proxy, and `remote-dns` listeners (also deleting the proxy URL file and the `remote-dns` temporary directory) |

Each SSH session runs an independent `backscratcher` process. Concurrent connections from multiple agents do not share background jobs or other in-memory state.

## Restrictions (policy)

By default, `backscratcher` is read-only and does not publish the tools that change the target ([Read-only (default)](#read-only-default)). With `--allow-write` and no other option, it publishes all tools and runs with the full permissions of the connecting user.  
Only explicitly configured policies are enforced. Active restrictions are reported to the agent via `restrictions` in [`sys_get_info`](tools.md#sys_get_info), the table at the top of [`help_get`](tools.md#help_get) when the topic is omitted (`overview`) or is `limits`, and `instructions` in the `initialize` response. The `policy` topic explains the flags only and does not include that table. Tool calls that violate a policy are rejected before execution with an error prefixed by `policy:`.

### Choosing tools (--tools)

Tools are organized into the following groups. `help_get`, `sys_get_info` and `batch_call` (the `core` group) are always published.

Table: Tool groups

| Group | Tools |
|---|---|
| `files` | `fs_list`, `fs_stat`, `fs_du`, `data_query`, `sqlite_query`, `fs_read`, `fs_edit`, `fs_write`, `fs_mkdir`, `fs_move`, `fs_copy`, `fs_symlink`, `fs_remove`, `fs_chmod`, `fs_manifest`, `fs_diff`, `archive_list`, `archive_read` |
| `search` | `search_grep`, `search_find` |
| `exec` | `exec_run`, `exec_sudo`, `job_start`, `job_read`, `job_write`, `job_stop`, `job_list`, `env_init`, `env_clear` |
| `net` | `net_request_http`, `net_exchange`, `net_check`, `net_list_listeners`, `net_list_interfaces`, `net_list_connections`, `net_get_config` |
| `admin` | `proc_list`, `proc_kill`, `svc_list`, `svc_status`, `svc_control`, `log_query`, `log_read_file`, `proc_inspect`, `disk_list`, `container_list`, `container_logs`, `sched_list`, `reg_read`, `reg_write`, `reg_delete` |

`--tools` accepts comma-separated group names, tool names, `all`, `destructive` (mutating tools), and `readonly` (read-only tools), evaluated from left to right. A leading `-` excludes matching tools, while `+` (or no prefix) includes them. OS-specific tool names (`exec_sudo`, `fs_chmod`, `reg_*`) are accepted without error on all platforms and are published only on supported operating systems.

Table: Examples of --tools

| Value | Published tools |
|---|---|
| `all` (default) | All tools |
| `files,search` | File and search tools only |
| `all,-admin,-exec_sudo` | All tools except administration tools and `exec_sudo` |
| `files,exec,-fs_remove` | File and command execution tools except `fs_remove` |

### Read-only (default)

The target is read-only by default. Only `--allow-write` publishes the tools that modify the target. This design prevents mistaken operations and changes the agent did not intend, by default.

In read-only mode the target hides tools that do not carry the `readOnlyHint` annotation and refuses write transfers (`push`, `mkdir`, `symlink`, `remove`, for example through `transfer_push`) with the error `the target is read-only (started without --allow-write), so transfers cannot <op>`. `net_request_http` and `net_exchange` remain available under the following restrictions:

- `net_request_http`: Only `GET`, `HEAD`, and `OPTIONS` methods are permitted, and `save_to` is disabled
- `net_exchange`: `send` is disabled (only receiving server-initiated data is permitted)

While it runs read-only, the target adds the following guidance to the `instructions` of the `initialize` result:

- Changing files, running commands, session environment changes and write transfers need the target option `--allow-write`
- The agent must not try workarounds but tell the user

The `restrictions` of `sys_get_info`, and the restrictions table of `help_get` when the topic is omitted (`overview`) or is `limits`, list a `Read-only (default)` entry. The `policy` topic does not include that table.

With `--allow-write`, `--tools`, `--allow-path`, `--confirm` and the other restrictions still apply.

Whether `--allow-write` is given, and `--tools`, control published MCP tools only; they do not restrict traffic over the [HTTP proxy through the client](client-proxy.md) or [port forwarding](port-forward.md). Port forwarding is enabled only when `--permit-forward-local` or `--permit-forward-remote` is set. Even on a read-only target, enabling `--permit-forward-local` allows a local forward to write to target services.

Initial placement, replacement and removal of `backscratcher` work with a read-only target ([Updating in the Operations Guide](operations.md#updating)).

### User confirmation (--confirm)

Prompts the user for approval via MCP elicitation before running matching tools, and executes the call only if approved (accepts the same selector syntax as `--tools`). `destructive` is every mutating tool, that is, every tool without the `readOnlyHint` annotation. It includes `fs_chmod` (not published on Windows) and also tools whose `destructiveHint` is false, such as `fs_mkdir` and `env_clear`.

- For clients using protocol version `2026-07-28`, `backscratcher` returns an `inputRequests` confirmation prompt in the tool result per SEP-2322 (multi round-trip requests). When the client resends the call with the user's response, `backscratcher` verifies the HMAC-signed `requestState` (bound to a per-startup secret, the tool name, the exact arguments, and the state of the targets when the user was asked; see [Checking the target](tools.md#checking-the-target)) before executing the tool.
- For clients on other supported protocol versions, the SDK sends an `elicitation/create` request to the client and waits for the response before continuing.
- The arguments (JSON) shown in the confirmation message are limited to about 1000 bytes. A longer value keeps its start and end, with the middle replaced by `... [N bytes omitted] ...` stating how much was left out. The omitted middle is not visible in the confirmation, so split calls with very long arguments if you need to see everything.
- If the client does not support elicitation, matching tool calls fail with an error without executing.
- Confirmation prompts are logged in the audit log as `<tool name> (confirmation requested)`.
- When the target is [used from the shell](client.md#use-from-the-shell-session-call-tools), a session started in the foreground asks the user in its terminal. In a foreground session without a terminal, matching tools fail with an error. A detached session waits for `session approve` in another terminal.

### File locations (--allow-path, --allow-read-path)

Validates file path arguments passed to tools.

Table: What the location checks cover

| Category | Checked for read access | Checked for write access |
|---|---|---|
| File operations | `path` in `fs_list`, `fs_stat`, `fs_du`, `data_query`, `sqlite_query`, `fs_read`, `fs_manifest`, `archive_list`, `archive_read`; `path_a` and `path_b` in `fs_diff`; `source` in `fs_copy` | `path` in `fs_edit`, `fs_write`, `fs_mkdir`, `fs_symlink`, `fs_remove`, `fs_chmod`; `source` and `destination` in `fs_move`; `destination` in `fs_copy` |
| Search | `path` in `search_grep`, `search_find` | |
| Logs | `path` and `paths` in `log_read_file` (a glob is checked for each matched file before it is opened) | |
| Running commands | `cwd` in `exec_run`, `job_start`, `exec_sudo`, `env_init` | |
| Network | `body_file` in `net_request_http`; `ca_cert`, `client_cert`, `client_key` in `net_request_http`, `net_exchange`, and `net_check` | `save_to` in `net_request_http` |

- Read operations are permitted under both `--allow-path` and `--allow-read-path`, whereas write operations are permitted only under `--allow-path` (specifying only `--allow-read-path` blocks all writes).
- Paths are converted to absolute paths and existing symbolic links are resolved before validation. On Windows, directory junctions are resolved the same way. Access through symbolic links or junctions pointing outside allowed directories is rejected.
- A symbolic link whose target does not exist yet is also followed, one link at a time (up to 40), and judged by where the write would create the file.
- Writes that change a directory entry itself (removing, renaming and moving, replacing by rename, creating or replacing a link) are judged by the directory that holds the entry (resolved) and the entry's name, not by where a link points. This applies to `path` in `fs_remove` and `fs_symlink`, `source` and `destination` in `fs_move`, `destination` in `fs_copy`, and `save_to` in `net_request_http`.
    - A link placed outside the allowed directories cannot be changed, even when it points inside.
    - A link placed inside them can be changed even when it points outside; only the link changes, not its target.
- A write through a link (`fs_write`, `fs_edit`, `fs_chmod` and other operations that change the content or mode of the target) is judged by the target, as described above.
- Path comparisons on Windows are case-insensitive.

### Commands (--allow-command, --deny-command)

Validates programs launched by `exec_run`, `job_start`, `exec_sudo`, and `env_init`.

- When `--allow-command` is set, the base name of the executable (on Windows, lowercased and stripped of extensions such as `.exe`) must match at least one configured glob. When `argv[0]` includes a directory (such as `/usr/bin/git`), it is allowed only if it is the same file that `backscratcher` finds for that name through `PATH` (`/tmp/git` and `./git` are rejected).
- Using `command` (shell command lines) requires the shell itself (`sh`, `bash`, `cmd`, `powershell`, `pwsh`) to be allowed. Because allowing a shell permits running arbitrary commands through it, omit shells from `--allow-command` and have the agent pass `argv` when restricting runnable binaries.
- `exec_sudo` requires both `sudo` and `sh` to be allowed.
- On Linux this also applies to the administrative tools. `svc_list`, `svc_status`, and `svc_control` start `systemctl`, `log_query` starts `journalctl`, `sched_list` starts `systemctl` when `source` is omitted, `all` or `systemd`, and `proc_kill` with `sudo` starts `kill`, so these programs need to be allowed. A call with `sudo` also needs `sudo` to be allowed (not when running as root, which starts no `sudo`). Unit names are passed after `--`.
- Of the administrative tools on Windows, `log_query` and `sched_list` are covered. `log_query` starts `wevtutil`, and `sched_list` starts `schtasks` when `source` is omitted, `all` or `windows`, so these programs need to be allowed.
- `--deny-command` rejects calls whose command string (or space-joined `argv`) matches a regular expression. Because command strings can be rephrased, use `--deny-command` as a safeguard against accidental commands rather than a security boundary. Only the command that is launched is checked; standard input to a shell (`stdin`) and input to a running job (`input` of `job_write`) are not.

### Network destinations (--allow-host)

Validates target destinations in `net_request_http` (including redirect targets), `net_exchange`, and `net_check`.

Table: How to write --allow-host

| Format | Meaning |
|---|---|
| `localhost`, `*.internal` | Host name glob (all ports allowed) |
| `api.internal:443`, `*:80` | Host name and port globs |
| `10.0.0.0/8`, `10.0.0.0/8:5432` | CIDR range (for host names, every resolved IP address must fall within the range) |
| `unix:/var/run/*.sock` | Unix domain socket path glob |

A destination permitted only by a CIDR range is checked by name and, just before a direct connection, again at the IP address actually connected to. Even if a name resolves differently when it is checked and when it is connected to (DNS rebinding, for example), no connection is made to an address outside the range. A destination matched by a host name rule is not restricted by address unless `--deny-private` is set.

A `net_request_http` that goes through a proxy from the environment, the client proxy, or the `proxy` argument checks the request host name against name resolution on the target. The connection to an environment proxy or the client proxy is not checked, while a `proxy` argument URL is checked against `--allow-host`. `unix_socket`, `connect_to`, and `proxy` set to `none` connect directly. The address the proxy resolves and connects to is not checked.

When a deny range is set (`--deny-private`) and that host name cannot be resolved on the target (the lookup fails, or it returns no addresses), `--deny-unresolved` refuses the request with `cannot resolve <host> locally to check it against the denied ranges (--deny-unresolved); the upstream proxy would resolve it`. When the flag is omitted, the request is sent and `result.reason` of the `tool_call` record in the audit log is `unresolved: denied ranges not checked` (the tool result does not include it). A literal IP address is not treated this way. With no `--deny-private`, `--deny-unresolved` does nothing. Redirects are checked the same way. When requests to several unresolved destinations are sent on, `result.reason` is that of the last one.

The direct-connection check also applies to the destinations of port forwarding on the target (`forward_open` and SOCKS5). A connection it refuses is reported as not allowed (`not_allowed`, SOCKS5 reply 0x02, `denied` in the audit log), the same as a destination refused by name.

`--deny-private` (no value) is off by default. When set, it refuses connections to loopback, link-local (including the instance metadata service), private, and unspecified addresses (`0.0.0.0/8`, `::/128`). It applies to the network tools (`net_request_http`, including redirect targets, `net_exchange`, and `net_check`) and to local forwards and SOCKS5 that connect from the target. A permitted host name is still refused when any address it resolves to, or the address actually connected to, lies in one of the following ranges. The refusal wins over an allow rule. An IPv4-mapped IPv6 address (such as `::ffff:10.0.0.1`) is unmapped, and an IPv6 zone ID (such as `fe80::1%eth0`) is stripped, before the comparison.

Table: Ranges refused by --deny-private

| CIDR |
|---|
| `127.0.0.0/8` |
| `::1/128` |
| `169.254.0.0/16` |
| `fe80::/10` |
| `10.0.0.0/8` |
| `172.16.0.0/12` |
| `192.168.0.0/16` |
| `fc00::/7` |
| `0.0.0.0/8` |
| `::/128` |

Left unset, neither these ranges (loopback included) nor static addresses on a closed network are refused. Connections made by child processes of `exec_run` and the other command tools are not restricted by this option. When it is on, `sys_get_info` includes a top-level `deny_private` of true. The field is omitted when the option is off.

### Environment variables (--unset-env)

Removes environment variables matching the specified globs from child processes spawned by `exec_run`, `job_start`, `exec_sudo`, and administration tools (for example, `--unset-env 'AWS_*,*TOKEN*'`). It also applies to the `env_init` setup process and removes matching variables imported into the session environment before they reach later child processes. Variables explicitly passed via the tool's `env` argument are preserved. See [Environment variables and standard input](development.md#environment-variables-and-standard-input) for the application order.

### Masking (--redact, --redact-pattern)

Scans all strings in tool results (`structuredContent` and `content`) and replaces detected secrets with `[REDACTED]`.

Table: What is masked

| Kind | Example patterns |
|---|---|
| PEM private keys | Body between `-----BEGIN ... PRIVATE KEY-----` and `-----END ... PRIVATE KEY-----` |
| Authorization headers | `Authorization: Bearer ...` |
| Key-value pairs | Values in `password=...`, `api_key: ...`, `DB_PASSWORD=...`, `"token": "..."` |
| URL credentials | Password portion of `https://user:password@host` |
| Known tokens | AWS access key IDs, GitHub and Slack tokens, `sk-...`, JWTs |

`--redact-pattern` registers custom regular expressions (effective even without `--redact`).  
`fs_read` with `content_encoding: base64` is refused when the bytes it would return match a masking pattern, whichever way the call arrived (directly, through `bridge`, or through `session`), because base64 cannot be masked. The `--max-output` limit applies the same way. For what this check does not prevent, see [Limits of the restrictions](#limits-of-the-restrictions).  
Because writing redacted file output back via `fs_write` would overwrite secrets with literal `[REDACTED]`, the `policy` topic in `help_get` warns agents against doing so.

### Limits of the restrictions

Policy flags validate tool arguments only; they do not enforce OS-level sandboxing.

- When the `exec` group is enabled, spawned commands can access files and the network directly. To enforce strict boundaries, exclude `exec` via `--tools` or restrict runnable executables via `--allow-command`.
- With `--allow-command`, changes to `PATH` and similar variables through the `env` argument and `env_init` are refused ([Allowed commands and environment variables](operations.md#allowed-commands-and-environment-variables)). `exec_run` and `job_start` use the `PATH` of startup (including changes by `--init-command`), and do not run an `argv[0]` that differs from the file found through that `PATH`. However, programs that an allowed program starts in turn are not checked.
- `--deny-command` checks only the command string that is launched, so do not rely on it as a security boundary ([Commands](#commands---allow-command---deny-command)).
- Masking is a pattern match on the result strings. A base64 read by `fs_read` is refused when its content matches, but a read that splits the pattern with `offset` and `max_bytes`, or a command run through `exec_run` that transforms the content before printing it, is not prevented.
- Where hard privilege isolation is required, run `backscratcher` under a dedicated low-privilege OS user (see the [Operations Guide](operations.md)).

## Behavior as an MCP server

Table: MCP server specification

| Item | Description |
|---|---|
| Transport | stdio (newline-delimited JSON-RPC 2.0) |
| Protocol versions | `2024-11-05`, `2025-03-26`, `2025-06-18`, `2025-11-25`, `2026-07-28` (negotiated per client request) |
| Server name | `backscratcher` |
| Capabilities | `tools`, `resources`, `prompts`, `completions`, `logging` (`prompts` only when at least one investigation procedure is registered) |
| Progress notifications | Supported (see the progress notification tables below) |
| Cancellation | Receiving `notifications/cancelled` aborts the active request and kills any spawned command together with its process tree |
| User confirmation | Uses MCP elicitation for tools matching `--confirm` ([User confirmation](#user-confirmation---confirm)) |
| Incoming message limit | 16 MiB per message |
| SDK | [modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk) v1.9.1 |

Only a call whose request includes `progressToken` sends `notifications/progress`. The calls that send it are listed in the following two tables and in the paragraph between them. Most notifications are about once a second. A client can show a completion rate (`progress` / `total`) only when `total` is greater than 0. Target tools and `bridge` transfers are separate tables.

Table: Progress notifications on the target

| Tool | Condition | Meaning of `progress` | Meaning of `total` |
|---|---|---|---|
| `exec_run`, `exec_sudo` | While the command runs | Elapsed seconds | 0 |
| `job_read` | While waiting with `wait_sec` (no notification without `wait_sec`) | Elapsed seconds | Wait seconds |
| `fs_copy` | During the copy | Bytes copied | Total bytes of regular files counted before the copy |
| `net_request_http` | While saving to `save_to` | Bytes received | `Content-Length`, or 0 when the length is unknown |
| `log_query` | While reading the log | Entries read | 0 |
| `search_grep` | During the search | Number of notifications | 0 (the message includes how many files were scanned) |
| `search_find`, `fs_manifest` | During the walk | Entries visited | 0 |
| `archive_list`, `archive_read` | While reading entries | Number of entries | 0 |
| `log_read_file` | While reading log files | Lines read (the message is `file <number> of <total>: <path>`, or `reading log files` while `merge` reads) | 0 |
| `env_init` | While the setup command runs | Elapsed seconds | 0 |

`exec_run`, `job_start`, `env_init`, and `env_clear` also report elapsed seconds as `progress`, with `total` 0, while they wait for startup initialization (`--init-command`) to finish.

Table: Progress notifications for bridge transfers

| Tool | Condition | Meaning of `progress` | Meaning of `total` |
|---|---|---|---|
| `transfer_push`, `transfer_pull` | During the transfer | Bytes transferred | Total bytes of the files |

### Guidance for the agent

To allow agents to operate effectively using only MCP protocol metadata without external documentation, `backscratcher` provides guidance at four levels:

Table: Guidance for the agent

| Layer | Content | When provided |
|---|---|---|
| `instructions` in `initialize` result | Target host name, OS and architecture, working directory, default shell and encodings, output limit and timeouts, tool selection rules, process isolation per call, guidance to import build-tool environments with `env_init`, and active policy restrictions | At session initialization |
| Tool `title` and `description` | Purpose of each tool, when to prefer it, and related tools | On `tools/list` |
| Input and output schema `description` | Meaning and default of each field, and how to paginate partial reads | On `tools/list` |
| [`help_get`](tools.md#help_get) tool and resources | Topic-specific workflows, argument examples, Windows caveats, and server limits | On demand |

Guidance and error messages are written in English for agents and include actionable recovery hints (for example, reporting matching line numbers and suggesting `replace_all` when `fs_edit` matches multiple occurrences). Each `help_get` topic is also exposed as an MCP resource (`backscratcher://help/<topic>`, `text/markdown`).

### Investigation procedures (Prompts)

The target registers common investigation procedures as MCP Prompts. Each body is one English message (`user`) that says which read-only tools to use, in which order, with which arguments.

Table: Investigation procedures

| Name | Arguments | Tools used (in order) |
| --- | --- | --- |
| `investigate_high_cpu` | `pid` (optional; an integer of 1 or more; default: the process with the highest CPU usage) | `sys_get_info`, `proc_list`, `proc_inspect` |
| `investigate_disk_full` | `path` (optional; default: the root of the target, `%SystemDrive%\` on Windows and `/` elsewhere) | `disk_list`, `fs_du`, `search_find` |
| `investigate_network` | `host` (required), `port` (optional; 1 to 65535) | `net_get_config`, `net_list_interfaces`, `net_check`, `net_list_connections`, `net_list_listeners` |
| `investigate_service_failure` | `service` (required), `since` (optional; default `1h`; completion candidates `15m`, `1h`, `24h`; the same formats as `since` of `log_query`) | `svc_status`, `log_query`, `svc_list` |

- A procedure is not registered when any tool it uses is not exposed (`--tools`, tools the OS does not have). The procedures use read-only tools only, so all four are registered in the default read-only mode.
- Argument values are limited to one line of at most 255 bytes without control characters or backquotes. `prompts/get` returns an error when a required argument is missing, a number is out of range, or `since` cannot be parsed.

### File Resource Template

When `fs_read` (the `files` group) is exposed, the target registers the Resource Template `backscratcher://file/{path}`. `{path}` is an absolute path in which every character other than letters, digits and `-._~` (including `/`, `:`, `\`, spaces and non-ASCII characters) is escaped as `%XX` (per UTF-8 byte), for example `backscratcher://file/%2Fetc%2Fhostname` or `backscratcher://file/C%3A%5CWindows%5Cwin.ini`. A Windows path may be written as `C:/...` or `C:\...`.

- A read goes through the same processing as `fs_read`: the policy read check (`--allow-path`, `--allow-read-path`), the check that only regular files are read (before opening and again after), the output limit (`--max-output`), redaction (`--redact`, `--redact-pattern`) and the audit log.
- When `--confirm` makes `fs_read` require confirmation, the read is refused (Resources have no confirmation round trip). Use the `fs_read` tool.
- A file whose returned body (up to the output limit, after a UTF-8 byte order mark) is valid UTF-8 without NUL bytes is returned as `text`. Any other file, such as one with an invalid byte, is returned as a `blob` (base64). The decision is made on the bytes read from a file that is opened once.
- A character cut at the end of the body is checked by reading up to 3 more bytes. A file whose last character is cut by the end of the file is returned as a `blob`.
- The MIME type comes from a fixed table of extensions (`.json` is `application/json`, `.md` is `text/markdown`, and so on). For a file returned as `text`, a type that is not text and an extension not in the table give `text/plain`. For a `blob`, an extension not in the table gives `application/octet-stream`.
- With redaction configured, a `blob` whose content matches a redaction pattern is refused, as `content_encoding: base64` of `fs_read` is.
- When the output limit cuts the file, no line is added to the content; `truncated: true` is set in `_meta` of the result and of the content. Read on with `offset` of `fs_read`.
- A path that does not exist returns the "resource not found" error (`-32002`). A directory, a file that is not regular, a relative path and a path the policy denies return an error with the reason.
- The audit log records the read with `tool` set to `resources/read` and `args` set to the URI.

### Completions

The target answers `completion/complete`.

Table: Completion candidates

| Reference | Argument | Candidates |
| --- | --- | --- |
| `ref/resource` `backscratcher://file/{path}` | `path` | The value up to its last separator (`/`, and `\` on Windows) is read as a directory, and the entries whose names start with the rest are returned (in name order). A directory (including a link to one) gets a trailing separator. Entries the policy does not let `fs_read` read are left out. At most 100 are returned; when there are more, `hasMore` is `true`. Candidates are paths, not escaped |
| `ref/prompt` `investigate_service_failure` | `since` | Those of `15m`, `1h`, `24h` that start with the value |

- There are no candidates when the directory cannot be read, the value is not an absolute path, or `fs_read` is not exposed. On Windows names are compared without regard to case.
- Other arguments have no candidates.

### Log notifications

The target reports the following events with `notifications/message`. `logger` is `backscratcher`, and `data` is an object with `event` (the kind of event), `tool` (the tool name; `resources/read` for a resource read; empty for some events) and `message` (a short English description). Values are redacted (`--redact`, `--redact-pattern`, the client proxy credential).

Table: Log notifications

| Event | `event` | Level | Sent to |
| --- | --- | --- | --- |
| Policy denial (a tool call, a resource read) | `policy_denied` | `warning` | The session of the request |
| Output limit reached (`truncated` of the result is true, `_meta.truncated` of a resource) | `output_limit` | `info` | The session of the request |
| Redaction applied (something in the result, the error text or the resource content was masked) | `redaction` | `info` | The session of the request |
| remote-dns trouble (the adapter is unavailable, a relayed lookup failed) | `remote_dns` | `warning` | Every session |
| Abnormal end of a job (non-zero exit code, signal, stop by `timeout_sec`) | `job_abnormal_end` | `warning` | Every session |

- Nothing is sent until the client sets a level with `logging/setLevel`, and notifications below that level are not sent. When a request of protocol `2026-07-28` carries a level in `_meta` (`io.modelcontextprotocol/logLevel`), the events inside that request are filtered by that level.
- Events of the same kind are sent at most once per 10 seconds. Events of that kind in between are not reported (the audit log still records the calls).
- remote-dns without its adapter is reported when the client sets a level. Through `bridge`, the bridge reports the same text as `notice` of `dns_status`, once per client session, when that session first sets a level.
- Jobs stopped because the session ends are not reported.

## Audit log

`backscratcher` records tool calls and the traffic of the proxy and port forwards to a log file on the target in JSON Lines format (one JSON object per line).

### Location

Table: Default base path of the audit log

| OS | Default base path |
|---|---|
| Linux | `$XDG_STATE_HOME/backscratcher/audit.log` (`~/.local/state/backscratcher/audit.log` when `XDG_STATE_HOME` is unset) |
| Windows | `%LOCALAPPDATA%\backscratcher\audit.log` |

Logs are written to daily files named `<base name>-YYYY-MM-DD<extension>` (for example `audit-2026-10-31.log`) based on the target's local date.

- In addition to the current day's file, the 5 most recent daily files are retained. Older `<base name>-YYYY-MM-DD<extension>` files, and the numbered siblings of those days (`<base name>-YYYY-MM-DD.1<extension>` through `.5`), are deleted automatically at startup and on date rollover (an undated `audit.log` file is never deleted). A file that could not be removed is tried again on the next day's prune.
- `--log-max-bytes` is the size limit of the current day's file. The default is `52428800` (50 MiB). `0` means no size limit. A negative value is rejected at startup (`log-max-bytes must not be negative`).
- When the limit is greater than 0 and appending the next record to a non-empty file of the day would pass it, that file rotates to numbered siblings of the same day. Generation `.5` is removed, the numbers of `.4` through `.1` each go up by one, and the current file then becomes `.1` (for example `audit-2026-10-31.1.log`). If a rename fails (another process is rotating at the same time, or the file is open on Windows), the record is appended to the current file of the day.
- When the directory is missing, backscratcher creates one that only the owner can use (mode `0700` on Unix, an owner-only DACL on Windows). An existing directory is only checked: its permissions are not changed and startup is not refused. When someone other than the owner can use it, standard error receives `warning: audit log directory is not private`.
- A log file created for the record is opened at mode `0600` and then restricted to the owner (an owner-only DACL on Windows). An existing file is appended without rewriting its ACL.
- Each record opens, appends, and closes the file, so lines do not interleave when several sessions write at once.
- If the log file cannot be opened at startup, `backscratcher` refuses to start (pass `--no-log` when audit logging is not needed).
- A later write failure does not fail the tool call. Standard error receives `warning: audit log write failed: ...` at most once a minute.

### Format

Every record has `time`, `level`, and `msg`, plus the `session_id` of the process (16 bytes as 32 hexadecimal characters; a time-based value of the same length when random bytes are unavailable) and `pid` (the process ID).

```json
{"time":"2026-10-30T08:15:42.42+09:00","level":"INFO","msg":"tool_call","session_id":"0123456789abcdef0123456789abcdef","pid":4242,"tool":"fs_read","call_id":7,"args":{"path":"/nonexistent"},"duration_ms":0,"is_error":true,"error":"open /nonexistent: no such file or directory"}
```

Table: Audit log records

| msg | When recorded | Fields |
|---|---|---|
| `server_start` | At startup | `version`, `uid`, `user` (when the account can be looked up; otherwise the numeric `uid` only), `ssh_connection` (only when `SSH_CONNECTION` is set) |
| `session_init` | After the first request that identifies the client (once) | `client_name`, `client_version`. Not fields of `server_start` |
| `tool_call` | When a tool call finishes (including a policy denial and `<tool name> (confirmation requested)`). A read of a file resource has `tool` set to `resources/read` and `args` set to the URI | `tool`, `call_id`, `args`, `duration_ms`, `is_error`, `error` (on error), `result` (when a summary below exists) |
| `server_stop` | At exit | `error` (`<nil>` on normal exit) |
| `session_env_init` | When startup initialization or `env_init` finishes | `source` (`startup` / `env_init`), `shell`, `result` (`applied` / `failed`), `added`, `changed`, and `removed` (arrays of variable names) on success, or `reason` on failure; no values and no startup initialization command |
| `session_env_clear` | When `env_clear` finishes | `cleared`, `variables` (the number of removed variables) |
| `proxy_connect` | The connection result of one client proxy request (an HTTP request or `CONNECT`) | `kind` (`http` / `connect`), `host`, `port`, `result` (`allowed` / `denied` / `failed`), `reason` (the fixed strings of `proxy_status`, or `unresolved: denied ranges not checked` when an upstream-proxied name could not be resolved on the connecting machine and the request was sent on without checking the deny ranges), `stream_reused` (HTTP requests only; `true` for a request sent on a held stream); no paths, queries, headers, bodies, or credentials |
| `proxy_auth_failed` | Client proxy authentication failures (the first at once, later ones every minute and when the connection ends) | `count` (the number of failures in the record); the requested destination is not recorded |
| `remote_dns_limit` | remote-dns queries that the target refused at the limit of queries served at once (64) or at the channel stream limit; the first at once, later ones once a minute and when the session ends | `count` (refusals aggregated); queried names are not recorded |
| `remote_dns_adapter_unavailable` | A Linux target continues without the adapter because it could not be prepared (once) | `reason`, `inactive` (`true` when `--remote-dns-listen` is not given either and nothing is relayed) |
| `remote_dns_note` | The result of restoring `/etc/resolv.conf` for Linux `--remote-dns-configure`, or why it was not restored (changed by something else, clean-up after a forced exit) | `message` |
| `remote_dns_lookup` | The result of one remote-dns lookup | `name`, `family` (`any` / `ipv4` / `ipv6`), `result` (`resolved` / `not_found` / `failed` / `denied`), `reason` (the same fixed strings as `dns_status`; `failed` with `lookup failed` when the lookup could not be relayed). Resolved addresses are not recorded |
| `forward_connect` | The result of one local-forward or SOCKS5 connection | `direction` (`local` / `socks`), `forward_id`, `host`, `port`, `result` (`allowed` / `denied` / `failed`), `reason` |
| `forward_listen` | The result of starting to listen for a remote forward | `forward_id`, `address`, `result` (`ok` / `denied` / `failed`), `reason` |
| `forward_unlisten` | When listening for a remote forward ends | `forward_id`, `address` |
| `transfer_manifest`, `transfer_pull`, `transfer_push`, `transfer_stat`, `transfer_mkdir`, `transfer_symlink`, `transfer_remove` | When one transfer-stream operation finishes on the target | `path`, `bytes`, `duration_ms`, `result` (`ok` / `interrupted` / `error`), `sha256` (when present), `error` (on failure). No `call_id` |

`call_id` on `tool_call` starts at 1 and increases by 1 for each invocation in the process. A call that returns a confirmation request to the client is recorded with `tool` set to `<tool name> (confirmation requested)`, that `call_id`, and no `result`. The client's resend is a new invocation and receives a new `call_id`. Both share `session_id`. When confirmation finishes inside the same invocation, only the execution record is written.

`result` is recorded only when the call returns no error and the output carries a short summary.

Table: Fields recorded in result

| Tool | Fields |
|---|---|
| `exec_run`, `exec_sudo`, `env_init` | `exit_code`, and also `timed_out` on a timeout or `cancelled` on cancellation |
| `net_request_http` | `status`, and also `reason` (`unresolved: denied ranges not checked`) when an unresolved destination name was sent through a proxy |
| `fs_write` | `bytes_written` |
| `fs_edit` | `replacements` |
| `fs_du` | `bytes`, `files`, `dirs` |
| `fs_diff` | `identical`, `hunks` |
| `data_query` | `format`, `count` |
| `sqlite_query` | `count` |
| `archive_list` | `format`, `entries` (number returned), `total_entries` |
| `archive_read` | `lines_returned`, `decompressed_bytes` |
| `log_read_file` | `files_scanned`, `matches` (count) |
| `sched_list` | `jobs` (count), `warnings` (count) |
| `container_list` | `containers` (count), `runtime` |
| `container_logs` | `lines` (count) |

The `tool_call` of a tool that is not in the table (`job_start`, `proc_kill`, `svc_*`, `log_query`, `disk_list`, and others) has no `result`. The names of variables `env_init` changed are recorded on `session_env_init`.

### Values not recorded

`args` records the tool arguments, with the following fields masked to protect secrets and keep log files compact:

Table: Values replaced in the audit log

| Tool | Argument | Recorded value |
|---|---|---|
| `exec_run`, `job_start`, `exec_sudo` | `stdin` | `<N chars>` |
| `exec_run`, `job_start` | Values of `env` (names are recorded) | `<N chars>` |
| `exec_sudo` | `password` | `<redacted>` |
| `job_write` | `input` | `<N chars>` |
| `fs_edit` | `old_string`, `new_string` (including inside `edits`) | `<N chars>` |
| `fs_write` | `content` | `<N chars, sha256 ...>` |
| `reg_write` | `data` | `<N bytes, sha256 ...>` |
| `net_request_http` | `body`, plus the values of `headers` named `Cookie` or whose names contain `token`, `key`, `secret`, `auth`, `password`, `passwd`, `session`, `credential`, `jwt`, or `api-key` (case-insensitive; for example `Authorization`, `Proxy-Authorization`, `X-Api-Key`) | `<N chars>` |
| `net_request_http` | User information (`user:password@`) in `url` and `proxy` | `scheme://***@` |
| `net_request_http` | Values of query parameters whose names contain `token`, `key`, `secret`, `pass`, `password`, `auth`, `sig`, `signature`, `credential`, or `session` (case-insensitive, on the query-unescaped name) | `***` (the name, the other query parameters, and the rest of the URL stay byte for byte) |
| `net_check` | User information in URL `targets` | `scheme://***@` |
| `net_exchange` | `send` | `<N chars>` |

After those replacements, when `--redact` or `--redact-pattern` has any pattern, or when the client proxy is in use, the audit log applies the same masking as tool output. The mask covers the event message, attributes, `args`, `result`, and error text. When the proxy is in use, its credential is masked too. With neither patterns nor a proxy, this extra mask is not applied.

`command` and `argv` are logged as given. The `net_request_http` URL is logged as given except for the user information and query values above. Do not pass secrets such as passwords or tokens on the command line or in a URL; pass them via `stdin` or `headers` instead.

## Call failures and retries

`backscratcher call TOOL --json-errors` suppresses progress and logs. Both `--json-errors=1` and `--json-errors=true` enable this mode. Passing `--json-errors` after `--` or as another option’s value leaves the output format unchanged.

A single failure or preflight failure writes one JSON line with `error`, `code` and `retry` to standard error. Multiple preflight details appear under `sessions`. After execution, individual failures appear in the result on standard output under their session names. `--field` selects successful values and `--pretty` formats standard output. Exit codes stay the same. Check `exit_code` separately for commands inside `exec_run`.

Find `code` and `retry` under `backscratcher/error` in `_meta` for MCP `isError` results or in JSON-RPC `data` when available. Failed `batch_call` entries carry both fields directly. `retry=yes` indicates a temporary refusal before execution, such as a reconnect in progress or a full limit (`--max-exec`, `--max-jobs`). The same request is safe to send again after recovery. For `no` review inputs, permissions or targets. For `unknown` check execution state first, especially after losing a response. There is no automatic replay.

Table: Cause codes

| Code | Meaning |
| --- | --- |
| `INVALID_ARGUMENT` | Invalid arguments, or a request that does not fit the type or state of its target (creating a file that exists, an edit whose text is not found) |
| `TOOL_DISABLED` | Excluded by configuration |
| `UNSUPPORTED_OS` | Unsupported OS |
| `POLICY_DENIED` | Policy refusal |
| `RECONNECTING` | Reconnecting |
| `DISCONNECTED` | Connection lost |
| `TIMEOUT` | Deadline exceeded |
| `FILE_CHANGED` | File mismatch |
| `TARGET_NOT_FOUND` | Target missing |
| `OUTPUT_LIMIT` | Output limit prevented a result |
| `UNKNOWN` | Insufficient information, or a failure that no other code covers (a full execution limit, insufficient disk space) |

## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Cause and retry propagation | Verified | Automated tests (WSL, Oracle Linux 8.10, amd64, glibc 2.28, Go 1.27.5) |
| Default read-only mode (hiding the modifying tools without `--allow-write`, the error of a write transfer, the limits of `net_request_http` and `net_exchange`, the note in `instructions`, the display in `restrictions` and `help_get`) and publishing the tools with `--allow-write` together with `--tools`, `--allow-path` and `--confirm` | Verified | Automated tests (`go test ./cmd/backscratcher ./internal/policy ./internal/server ./internal/transfer ./internal/bridge`). Linux (amd64) |
| Unit and integration tests across all packages (startup options, policy, tools, session environment, audit log, bridge, session, CLI) | Verified | Automated tests (`go test ./...`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS); `ubuntu-latest` includes `-race`) |
| `--deny-private` (unrestricted by default), audit-log `session_id` and `pid`, `call_id`, `result`, same-day rotation with `--log-max-bytes`, and owner-only file permissions | Verified | Automated tests (`go test ./internal/policy ./internal/audit ./internal/server ./internal/tools`). The CI matrix is the row above |
| Password-authenticated `exec_sudo` and systemd system unit `svc_control` | Verified | CI (GitHub Actions). `exec_sudo` on `ubuntu-latest` (sudo-rs) and `ubuntu-24.04` (traditional sudo), `svc_control` on `ubuntu-latest` |
| Windows-specific features (ConPTY, Windows services, event logs, registry, DACL) | Verified | CI (GitHub Actions `windows-latest`, Windows Server 2025) and Windows 11 (amd64) real/virtual machines |
| Automated tests of `bridge` and local subcommands on macOS | Verified | CI (GitHub Actions `macos-latest` (`macos-26-arm64`, arm64) and `macos-26-intel` (amd64 macOS)) |
| Real-machine SSH connections from macOS (beyond automated tests) | Unverified | None |
| SSH connections to arm64 Linux (CI `ubuntu-24.04-arm`, sshd in an Oracle Linux 10 container, OpenSSH 9.9p1) | Verified | CI (`ssh-e2e.test.sh` in the `skills` job). The runner's OpenSSH 9.6p1 client connects through a port published on `127.0.0.1` to sshd (OpenSSH 9.9p1) in an Oracle Linux 10.3 container on Docker Engine on `ubuntu-24.04-arm`. Runs `detect.sh`, `deploy.sh`, `status.sh`, and `probe.sh` of the connect skill, and through `session start` calls `sys_get_info` (architecture `arm64`), `exec_run`, `fs_write` and `fs_read`, `transfer_push` (1 MiB, matching SHA-256), `env_init` (seen by the next `exec_run`), a local forward with `forward_open`, the HTTP proxy through the client (one request from `curl` in the container to a local listener, and its `proxy_status` event), and `getaddrinfo` with `--remote-dns` (`getent ahosts`) with `dns_status`. The same steps also run on `ubuntu-latest` (amd64) |
| SSH connections to Windows Server 2025 (CI `windows-latest`, sshd on the same runner, OpenSSH_for_Windows 9.5p2) | Verified | CI (`ssh-windows.test.sh` in the `ssh-windows` job). On `windows-latest` (Windows Server 2025 Datacenter, 10.0.26100.33828), the OpenSSH server (OpenSSH_for_Windows 9.5p2) is started and the test key of the runner's administrator user is registered in `administrators_authorized_keys`; Git for Windows bash on the same runner connects to `127.0.0.1` with the Git for Windows OpenSSH client (OpenSSH 10.6p1). With the default shell of sshd (`DefaultShell`) set in turn to unset (cmd), Windows PowerShell 5.1, PowerShell 7, and Git for Windows bash, each run executes `detect.sh`, `deploy.sh`, `status.sh`, `probe.sh`, and `uninstall.sh` of the connect skill, and through `session start` calls `sys_get_info`, `exec_run`, `fs_write` and `fs_read`, `env_init` (applied to the next `exec_run`), and a local forward with `forward_open` (one request to a local listener) |
| Real-machine SSH connections to arm64 real machines (Windows, macOS) (beyond automated tests) | Unverified | None |
| `--args-b64` expansion and errors, and the round trip through `encode` and `decode` of `backscratcher args` (values with spaces, `"`, `'`, `$`, `\`, newlines and non-ASCII characters) | Verified | Automated tests (`go test ./cmd/backscratcher`). WSL2 (Oracle Linux 8.10, amd64), Go 1.27.4 |
| Passing `--args-b64` values over SSH (target shell cmd, Windows PowerShell 5.1, PowerShell 7, Git for Windows bash, POSIX shells bash, zsh and dash, with direct and single-hop nested routes; for the Windows shells, the jump host and the target of the nested route use the same shell) | Verified | CI (`ssh-windows.test.sh` in the `ssh-windows` job: `DefaultShell` of OpenSSH_for_Windows 9.5p2 on Windows Server 2025 set in turn to unset (cmd), Windows PowerShell 5.1, PowerShell 7 and Git for Windows bash, each with a direct route and a nested route through the same sshd twice (the ssh on the jump host is OpenSSH_for_Windows 9.5p2 for cmd and PowerShell, and OpenSSH 10.6p1 for Git for Windows bash). `ssh-e2e.test.sh` in the `skills` job: on `ubuntu-latest` and `ubuntu-24.04-arm`, direct routes (bash and zsh) and a nested route (bash to zsh) on Oracle Linux 10.3 (OpenSSH 9.9p1), and direct (dash) and nested (dash to dash) routes on Debian 13. Nested routes connect over loopback to a separate user in the same container). `probe.sh` of the backscratcher-connect skill passes an `--allow-path` value with spaces, `"`, `'`, `$` and `\` as `--args-b64`, and `sys_get_info` reports the same path |
| Passing `--args-b64` values over SSH (routes with two intermediate hops: bash to zsh to zsh, and dash to dash to dash) | Verified | CI (`ssh-e2e.test.sh` in the `skills` job, on `ubuntu-latest` and `ubuntu-24.04-arm`) and local Podman 4.9.4 (WSL2, Oracle Linux 8.10). On Oracle Linux 10.3 (CI) and 10.2 (local) (OpenSSH 9.9p1), `e2e-hop` (bash) to `e2e-hop2` (zsh) to `e2e-zsh` (zsh); on Debian 13, `e2e-hop` (dash) to `e2e-hop2` (dash) to `e2e-dash` (dash). Each hop connects over loopback to a separate user in the same container, and the route is given in the `remote.sh` hop syntax (`hop1,hop2,target`). `probe.sh` passes the same `--allow-path` value as the single-hop route as `--args-b64`, and `sys_get_info` reports the same path |
| Passing `--args-b64` values over SSH (targets and jump hosts with POSIX shells other than bash, zsh and dash) | Unverified | None |
| Investigation procedures: registration according to the exposed tools, argument checks and bodies of `prompts/get`, tool names in the bodies existing in `tools.Definitions()` | Verified | Automated tests (`go test ./internal/tools ./internal/server`). CI (`ubuntu-latest` (amd64), `ubuntu-24.04-arm` (arm64), `windows-latest` (Windows Server 2025), `macos-latest` (arm64), `macos-26-intel` (amd64), Go 1.27.5) |
| File Resource Template: `text` and `blob`, MIME types, `_meta.truncated` at the output limit, refusal by the policy and by `--confirm`, directories and missing paths, redaction, audit log, the `text` and `blob` decision made on the returned body (an invalid byte after 8191 bytes, the end of the body cut inside a character, a character cut by the end of the file, a character that spans the output limit), refusal of a named pipe | Verified | Automated tests (`go test ./internal/server`). Same CI matrix as the row above |
| Completions: path candidates (prefix match, directory separator, leaving out entries the policy denies, 100 entries and `hasMore`), `since` candidates | Verified | Automated tests (`go test ./internal/server`). Same CI matrix as the row above. Leaving out a link out of the allowed directory is checked only where symbolic links can be created |
| Log notifications: `event` and level of each event, nothing before `logging/setLevel`, filtering by level, redaction, at most once per 10 seconds, notification of every session, no notification for a job that ended normally | Verified | Automated tests (`go test ./internal/tools ./internal/server ./internal/remotedns`). Same CI matrix as the row above |
| Notifications of real remote-dns trouble (a Linux target without the adapter, a failed lookup on the `bridge` side) | Unverified | None (automated tests use a lookup without a connection and the notification parts) |
| Display and use of Prompts, Resource Templates, Completions and log notifications in each MCP client (Claude Code, Codex, Copilot CLI, VS Code, Antigravity) | Unverified | None |

## Limitations

- Pseudo-terminals are supported only via `job_start` with `pty: true` (`exec_run` always runs non-interactively over pipes). To inspect full-screen programs (`vi`, `top`, etc.), use `job_read` with `screen: true`.
- Automatic encoding detection checks only BOMs, UTF-16 byte distribution, and UTF-8 validity; it does not distinguish between non-UTF-8 encodings such as Shift_JIS and EUC-JP. When reading or writing files in an encoding other than the target's default, specify `charset` explicitly.
- A short non-UTF-8 byte sequence may occasionally happen to be valid UTF-8 and appear garbled; in that case, specify `output_charset` or `charset` explicitly.
- `net_list_listeners`, `svc_list`, `svc_status`, `svc_control`, `log_query`, and `disk_list` are supported only on Linux and Windows (service and log tools on Linux require systemd).
- Startup restriction flags (policy options) do not enforce OS-level sandboxing ([Limits of the restrictions](#limits-of-the-restrictions)).
- An audit log record that could not be written is not recovered ([Location](#location)).
- A partial file of a transfer that ended by cancellation or disconnection (`<destination>.backscratcher-part`) stays on the target for `transfer_push` and on the local machine for `transfer_pull`. The next successful transfer of the same file replaces it with the final file. When you give up the transfer, delete it yourself ([transfer_push](client.md#transfer_push), [transfer_pull](client.md#transfer_pull)).
- When the remote file changes after an interrupted `transfer_pull`, the next transfer fails once with a verification mismatch and removes the partial file. The transfer after it fetches the file from the start.
- The session environment stores only environment variable differences. If `backscratcher` is forcibly terminated, the temporary capture directory may remain.
- Passing `--args-b64` over SSH has been verified for routes with up to two intermediate hops. Routes with three or more are unverified.
- `--args-b64` only encodes values; it does not hide them. Anyone can decode the Base64 value, and it may be visible in the process list, so do not put secrets in it.
- An investigation procedure only returns text that describes the steps; it calls no tool. The agent calls the tools.
- The file Resource Template performs only the default read of `fs_read` (from the start, up to the output limit). `offset`, `line_start`, `charset` and the like cannot be given. Text that is not UTF-8 (Shift_JIS and so on) is returned as a `blob` ([File Resource Template](#file-resource-template)).
- Path completion returns the entries of one directory and does not expand `~` or environment variables.
- Log notifications use the MCP Logging feature (deprecated in protocol `2026-07-28`, working during the deprecation period). Suppressed events are not reported, so check every event in the audit log ([Log notifications](#log-notifications)).
- The `--init-command` string may be visible in the process list, so do not put secrets in it. When `env_init` and `env_clear` are not exposed, a failed startup initialization cannot be recovered during the connection.
- Supported operating systems are Windows 10 / Windows Server 2016 or later (`pty` requires Windows 10 1809 / Windows Server 2019 or later), Linux kernel 3.2 or later, and macOS 13 or later (local subcommands only; not supported as a target).
