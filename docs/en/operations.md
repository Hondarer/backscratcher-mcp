# backscratcher Operations Guide

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/operations.md](../ja/operations.md)) is the single source of truth (SSOT) and takes precedence if they differ.

This guide covers permission design, restriction options, and audit log management for operating `backscratcher` safely.  
For initial setup, see the [User Guide](user-guide.md); for detailed specifications, see the [Reference](reference.md).

## Contents

- [Security model](#security-model)
- [Dedicated user and key](#dedicated-user-and-key)
- [Restriction options](#restriction-options)
- [Pinning the command to start](#pinning-the-command-to-start)
- [Configuring sudo](#configuring-sudo)
- [Approval on the agent side](#approval-on-the-agent-side)
- [Managing the audit log](#managing-the-audit-log)
- [Updating](#updating)
- [Checklist before operation](#checklist-before-operation)
- [Verified scope](#verified-scope)
- [Limitations](#limitations)

## Security model

By default, `backscratcher` is read-only. With `--allow-write` it runs with the full permissions of the connecting user, and exposing it to an agent with `--allow-write` and without other restriction options grants the same access as an SSH login under that user.

In production, combine the following four layers.

Table: Security layers

| Layer | Mechanism | Protection |
|---|---|---|
| Target OS | Dedicated user, file permissions, `sudoers` rules | Enforced boundary of allowed operations |
| backscratcher | [Restriction options](#restriction-options) | Published tools, allowed paths, allowed commands, destination hosts, user confirmation |
| Agent | Pre-execution approval for mutating tools | Prevention of unintended changes |
| Audit | `backscratcher` audit log | Auditing and tracing executed operations |

MCP tool checks operate within the OS permission boundary. Actions performed by a CLI in the terminal do not pass through MCP tools.

```mermaid
flowchart TB
    Agent["Local agent"] --> MCP["MCP tool call"]
    subgraph Target["Target OS user permissions / container boundary"]
        MCP --> Policy["backscratcher restrictions and confirmation"]
        Policy --> Tool["Permitted tool handler"]
        Tool --> Resources["Files, processes, and network"]
        Tool -.-> Audit["Audit log"]
        Terminal["CLI in code-server terminal"] --> Resources
    end
```

Figure: Relationship between MCP tool checks and OS permission boundaries

`backscratcher` runs only while connected and cleans up the processes and listeners it started, as far as possible, when the connection ends ([Runs only while connected](user-guide.md#runs-only-while-connected)). `backscratcher` itself neither listens on a port nor stays resident, so it leaves no path to reach the target through `backscratcher` while it is not in use. A program that detaches itself from `backscratcher` can leave processes behind (for example, [Ending and removal of VS Code Remote - SSH](vscode-remote-ssh.md#ending-and-removal)).

## Dedicated user and key

Create a dedicated OS user for the agent on the target with minimal privileges.

- For investigation only, use an unprivileged user with read access to logs and source files.
- Grant write access via group permissions or ACLs only to directories that require modification.
- Grant administrator privileges for specific commands via [Configuring sudo](#configuring-sudo).

Generate a dedicated SSH key for the agent, separate from personal or other service keys. Revoking this key blocks new connections from the agent. It does not end sessions that are already connected; disconnect them separately.

```bash
ssh-keygen -t ed25519 -f ~/.ssh/id_backscratcher -C "backscratcher agent"
```

Configure the dedicated key per target in the client's `~/.ssh/config`.

```text
Host target
    HostName 192.0.2.10
    User bsagent
    IdentityFile ~/.ssh/id_backscratcher
    IdentitiesOnly yes
    RequestTTY no
```

CodeBlock: `~/.ssh/config` (client)

When connecting through a jump host, add the corresponding next-hop configuration to `~/.ssh/config` on the jump host.

## Restriction options

Startup options limit the operations allowed through `backscratcher`. The target is read-only by default. Tools that change the target and write transfers need `--allow-write`. Other unspecified items remain unrestricted, except for the limits on running jobs and commands (`--max-jobs`, `--max-exec`). See [Options](reference.md#options) and [Restrictions (policy)](reference.md#restrictions-policy) in the Reference.

Running jobs and commands have the following limits. The defaults apply when the options are omitted. `0` means no limit. A call at the limit fails at once and does not wait.

- `--max-jobs` (default `32`): running `job_start` jobs, including pseudo-terminal jobs. Finished jobs are not counted. The error names the running jobs and tells the caller to stop one with [`job_stop`](tools.md#job_stop) ([`job_start`](tools.md#job_start)).
- `--max-exec` (default `16`): running `exec_run` and `exec_sudo` calls. Fixed commands that investigation tools start internally are not counted. The error tells the caller to wait for a running command to finish, or, when background jobs are running, to stop one with [`job_stop`](tools.md#job_stop) ([`exec_run`](tools.md#exec_run)).

`env_init` belongs to the `exec` group and has the same `--allow-command`, `--deny-command`, `--allow-path`, `--unset-env`, and `--redact` restrictions as `exec_run`. It is hidden in the default read-only mode (`--allow-write` publishes it). To hide both environment tools, specify `--tools 'all,-env_init,-env_clear'`.

Setting `--allow-command` does not disable `env_init`, but the selected shell itself must be allowed. For the environment variables that cannot be changed while `--allow-command` is set, and for how startup initialization (`--init-command`) is treated, see [Allowed commands and environment variables](#allowed-commands-and-environment-variables).

Table: Examples of restriction options

| Use case | Example options |
|---|---|
| Troubleshooting only (no changes) | None (the default read-only mode) |
| Reading logs and configs only | `--tools files,search --allow-read-path /var/log --allow-read-path /etc/app` |
| Development in a specific directory | `--allow-write --tools files,search,exec --allow-path /srv/app --allow-command git,make,go,npm,node` |
| Require user confirmation before changes | `--confirm destructive` |
| Block external network connections | `--allow-host localhost,127.0.0.1,::1,unix:/var/run/*.sock` |
| Refuse loopback and private addresses (only when needed) | `--deny-private` on the target. Also pass `--deny-unresolved` to the target to refuse a proxied destination name that cannot be resolved on the target. To refuse them for the proxy and local forwards, pass `--proxy-deny-private`, `--proxy-deny-unresolved`, and `--forward-local-deny-private` to `bridge` ([Restricting network destinations](#restricting-network-destinations)) |
| Suppress secrets in output and child environments | `--redact --unset-env 'AWS_*,*TOKEN*,*SECRET*,*PASSWORD*'` |

Keep the following points in mind when configuring restriction options.

- Restrictions validate tool arguments only. If the `exec` group (`exec_run`, etc.) is published, spawned commands can access arbitrary files and network destinations. To enforce strict boundaries, exclude `exec` via `--tools` or restrict allowed binaries via `--allow-command` (allowing shells such as `sh` or `powershell`, or programs that can start other commands such as `make`, `npm`, or `node`, permits arbitrary command execution).
- For operations that change an entry itself (`fs_remove`, `fs_move`, the destination of `fs_copy`, `fs_symlink`, and `save_to` of `net_request_http`), a path to a symbolic link that ends with a path separator (`/`, or `\` on Windows) is rejected, because a trailing separator makes the OS follow the link. Name the link without the trailing separator.
- A `unix:` rule of `--allow-host` matches the socket path both as given and with symbolic links resolved, so a link inside an allowed directory cannot reach a socket outside it.
- `--deny-command` matches command line strings against regular expressions and can be bypassed by rephrasing commands. Use it as a safeguard against accidental commands, not as a security boundary.
- Pin startup options in the target's `authorized_keys` as shown in [Pinning the command to start](#pinning-the-command-to-start) so users and agents cannot override them.
- When restricting access with `--allow-path` or `--allow-command`, documenting the target's directory layout and diagnostic commands in the client workspace—and keeping the relevant source code locally—lets the agent investigate directly within those boundaries ([Preparing target information and sources on the client](user-guide.md#preparing-target-information-and-sources-on-the-client)).

### Confirmation by the user (--confirm)

`--confirm` requires an MCP client that supports MCP elicitation. With a client that does not support it, every covered tool returns an error.

When the target is [used from the shell](cli-without-mcp.md#tools-that-need-confirmation), a foreground session asks in the user's terminal. For a detached session, the user answers by running `session approve` in another terminal. The agent itself runs `backscratcher call`, so answers from that side are not accepted.

- **Confirmation token**: For each confirmation request, `backscratcher` on the target issues a one-time token (valid for 10 minutes) bound to the tool name and arguments. Resending a call with a used or expired token is not treated as confirmed; the user is asked again.
- **Judging the answer**: An answer without a boolean `approve` is refused rather than treated as approval.

### Masking (--redact)

`--redact` masks only secrets matching known patterns. Protect sensitive files from being read using OS file permissions.

- **Scope**: Masking applies to error messages as well as tool output (for example, the error of `net_request_http` with `save_to` that carries the body of a non-2xx response).
- **base64 output**: Output returned as base64 (`fs_read`, `net_request_http`, `net_exchange`, and `REG_BINARY` of `reg_read` on Windows) cannot be masked, so when the content matches a masking pattern, the call returns an error instead of base64. Fetch it as text to get it masked and returned.
- **Paths to `fs_read`**: `fs_read` with `content_encoding: base64` is checked this way whichever way the call arrived (directly, through `bridge`, or through `session`).

### Restricting network destinations

The default read-only mode (no `--allow-write`) and `--tools` govern published MCP tools only; they do not restrict the traffic in the following table. When enabling that traffic, narrow its scope with the options on `bridge` and on the target together.

Table: Options that narrow the scope, by kind of traffic

| Traffic | Option on `bridge` | Option on the target |
| --- | --- | --- |
| [HTTP proxy through the client](client-proxy.md) | `--proxy-allow-host` (destinations) | None (`--allow-host` restricts only the requests of `net_request_http` among the proxy traffic) |
| Local forwards and SOCKS5 of [port forwarding](port-forward.md) | `--forward-local-allow-host` (destinations) | `--allow-host` (destinations) |
| Remote forwards of [port forwarding](port-forward.md) | `--forward-remote-allow-host` (destinations) | `--forward-remote-allow-port` (listening ports) |
| [Client-side name resolution (remote-dns)](remote-dns.md) | `--remote-dns-allow-host`, `--remote-dns-deny-host` (names to resolve) | None |

- Persistent forwards given with `--forward-local` and `--forward-remote` are not checked against the allow rules of `bridge` ([Allow/deny rules and persistent forwards](port-forward.md#allowdeny-rules-and-persistent-forwards)).
- When both `--remote-dns-allow-host` and `--remote-dns-deny-host` are empty, the client resolves any name. Enable `--remote-dns` only when it is needed.

#### Refusing loopback and private addresses

The options that refuse connections to loopback, link-local, and private addresses are separate for each kind of traffic. All are off by default.

Table: Options that refuse loopback and private addresses

| Option | Given on | Traffic covered |
| --- | --- | --- |
| `--deny-private` | The target | Network tools (`net_request_http`, `net_exchange`, `net_check`), and local forwards and SOCKS5 connecting from the target |
| `--proxy-deny-private` | `bridge` | HTTP proxy through the client |
| `--forward-local-deny-private` | `bridge` | Local forwards and SOCKS5 |

- Left unset, they do not refuse loopback (`127.0.0.1`, `::1`), link-local addresses, private addresses, or static addresses on a closed network.
- When set, they refuse the ten CIDRs in [Network destinations](reference.md#network-destinations---allow-host). A permitted host name is refused too when an address it resolves to lies in these ranges. A refusal wins over an allow rule.
- Connections made by child processes of `exec_run` and the other command tools are not restricted by `--deny-private`.
- When compared with the CIDR of deny rules such as `--proxy-deny-host`, an IPv6 address with a zone ID (`fe80::1%eth0`) is judged by the address without the zone ID. When the destination is connected to directly, the address actually connected to is checked too, and is refused when it cannot be parsed as an address.

#### Refusing destinations whose name cannot be resolved

For a request that goes through a proxy, a destination name that cannot be resolved cannot be checked against the denied ranges. To refuse such destinations too, set the following options.

- **`net_request_http` on the target**: Set `--deny-unresolved` with `--deny-private`. `backscratcher` on the target refuses a destination name that cannot be resolved on the target.
- **The proxy on `bridge`**: Set `--proxy-deny-unresolved`. For a request that goes through the internet proxy (`HTTP_PROXY` and `HTTPS_PROXY` in the environment of `bridge`), `bridge` refuses a destination name that cannot be resolved on the client. The denied ranges are given with `--proxy-deny-private` or a CIDR deny rule (`--proxy-deny-host`).

With no deny range, neither option does anything. When a deny range is set and `--deny-unresolved` or `--proxy-deny-unresolved` is omitted, the request to an unresolvable destination is sent and the target's audit log keeps `unresolved: denied ranges not checked`.

## Allowed commands and environment variables

While `--allow-command` is set, environment variables are handled as follows so that an agent cannot swap the executable that an allowed name refers to.

- **`env` of a call is rejected**: an `exec_run` or `job_start` call whose `env` contains any of the following variables (names are matched case-insensitively) is rejected without starting the command: `PATH`, `PATHEXT`, `LD_PRELOAD`, `LD_LIBRARY_PATH`, `LD_AUDIT`, `LD_DYNAMIC_WEAK`, `DYLD_INSERT_LIBRARIES`, `DYLD_LIBRARY_PATH`, `DYLD_FRAMEWORK_PATH`, `BASH_ENV`, `ENV`, `IFS`, `GIT_SSH_COMMAND`, `GIT_EXEC_PATH`, `NODE_OPTIONS`, `PYTHONPATH`, `PYTHONSTARTUP`, `PERL5OPT`, `RUBYOPT`, `COMSPEC`, `PSMODULEPATH`. These variables change how commands are found, how the dynamic loader works, and what an interpreter loads at startup.
- **`env_init` is restricted**: if the setup command of `env_init` adds, changes, or removes any of these variables, `env_init` returns an error and the session environment stays as it was. Other variables are applied as before.
- **`--init-command` is trusted configuration**: startup initialization (`--init-command`) is treated as administrator configuration and is not subject to tool-call restrictions; only `--unset-env` and `--redact` apply to it. It may also change these variables. The `PATH` changed by `--init-command` becomes the baseline `PATH` (the target host's `PATH` with the `--init-command` changes applied). While `--allow-command` is set, the `PATH` of child processes of `exec_run` and `job_start` is always this baseline, also after `env_init` or `env_clear`.
- **Resolution of `argv` is verified**: a program started with `argv` is rejected unless the executable resolved in the child environment is the same file (as the OS judges it, including hard links and symbolic links) as the executable that the baseline `PATH` resolves the same name to.

`--allow-command` is not an OS permission boundary. If a shell (`sh`, `powershell`, and so on) is allowed, environment variables can be set freely inside the shell. See [Session environment](session-env.md#restrictions-and-audit) for details.

## Pinning the command to start

Setting `command=` in the target's `authorized_keys` restricts the dedicated key to running `backscratcher`.  
Even if the key is compromised, interactive shell access and commands outside `backscratcher` are blocked, and all tool calls are recorded in the audit log. `command=` alone does not block `sshd` features such as port forwarding, so add `no-port-forwarding`, `no-agent-forwarding`, `no-X11-forwarding`, and `no-pty` as in the following examples.

> [!IMPORTANT]
> `backscratcher`'s [HTTP proxy through the client](client-proxy.md), [port forwarding](port-forward.md), and [client-side name resolution (remote-dns)](remote-dns.md) do not use `sshd` forwarding, so `no-port-forwarding` and `AllowTcpForwarding no` do not block them. They are available only when the target is started with `--permit-proxy`, `--permit-forward-local`, `--permit-forward-remote`, or `--remote-dns`. To prohibit them, omit these options from `command=`.

```text
command="/opt/backscratcher/backscratcher --mcp",no-pty,no-port-forwarding,no-agent-forwarding,no-X11-forwarding ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `~bsagent/.ssh/authorized_keys` (Linux target)

```text
command="C:/tools/backscratcher.exe --mcp",no-pty,no-port-forwarding,no-agent-forwarding,no-X11-forwarding ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `C:\Users\bsagent\.ssh\authorized_keys` (Windows target)

Permission for forwarding can be pinned with `command=` too. The following example permits remote forwards only, listening on port 15432.

```text
command="/opt/backscratcher/backscratcher --mcp --permit-forward-remote --forward-remote-allow-port 15432",no-pty,no-port-forwarding,no-agent-forwarding,no-X11-forwarding ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `~bsagent/.ssh/authorized_keys` (permitting remote forwards only, listening on port 15432)

With `command=`, any command supplied by the client is ignored and `backscratcher` always starts (the agent registration command only needs `ssh -T target`).  
Including [restriction options](#restriction-options) in `command=` prevents the client from removing them.

```text
command="/opt/backscratcher/backscratcher --mcp --redact",no-pty,no-port-forwarding,no-agent-forwarding,no-X11-forwarding ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `~bsagent/.ssh/authorized_keys` (pinned to read-only)

A `command=` without `--allow-write` pins the target to read-only. To allow writes, include `--allow-write` in `command=`, for example `command="/opt/backscratcher/backscratcher --mcp --allow-write --redact"`.

`bridge` and `session start` also start against a read-only target, and `transfer_pull` works. Write transfers such as `transfer_push` are refused per operation with the error `the target is read-only (started without --allow-write), so transfers cannot <op>`.

`--read-only` cannot be given. It stops startup with the following error (exit code 2). Because the target is read-only by default, remove `--read-only`. For a target that must change files, run commands or accept write transfers, give `--allow-write`.

```text
--read-only was removed: the target is read-only by default; remove --read-only (use --allow-write to enable tools that change the target)
```

`no-pty` disables PTY allocation for the SSH session itself without affecting pseudo-terminals created by `backscratcher` for `pty` jobs.  
To prepare a build tool environment for every connection, the [startup initialization](session-env.md#startup-initialization) options can also be written in `command=`. The target's login shell interprets the `command=` value, so quote values with spaces inside the double quotes (write a double quote inside `authorized_keys` as `\"`).

```text
command="/opt/backscratcher/backscratcher --mcp --init-shell bash --init-command \". /opt/sdk/env.sh\"",no-pty,no-port-forwarding,no-agent-forwarding,no-X11-forwarding ssh-ed25519 AAAA... backscratcher agent
```

CodeBlock: `~bsagent/.ssh/authorized_keys` (initializing at startup)

The `--init-command` string is visible in the process list, so do not put secrets in it. When the default read-only mode (no `--allow-write`) or `--tools` hides `env_init` and `env_clear`, a failed initialization cannot be recovered during the connection.

With `--allow-write` and no other restriction options, `backscratcher` can run arbitrary commands with the connecting user's permissions. Enforce upper privilege bounds via the OS user and `sudoers`.

To pin the command per user in `sshd_config`, use `ForceCommand`.

```text
Match User bsagent
    ForceCommand /opt/backscratcher/backscratcher --mcp
    DisableForwarding yes
    PermitTTY no
```

CodeBlock: `/etc/ssh/sshd_config` (Linux target)

`DisableForwarding yes` disables all forwarding: TCP, Unix domain socket, agent, and X11.

## Configuring sudo

`exec_sudo` can run commands without a `NOPASSWD` rule when given the `password` argument.  
However, the password string passes through the agent and LLM service. To operate without passing passwords, configure `NOPASSWD` rules in `sudoers` for specific commands.

The password is supplied via askpass only when `sudo` prompts for it and is never written to the command's standard input or the audit log ([exec_sudo in the Tools Reference](tools.md#exec_sudo)). Each time `sudo` asks, askpass hands the password over as one line (up to 3 times); no copy of the password waits in the FIFO while the command runs. A password containing a line break (`\n`, `\r`) is rejected before execution.

The `sudo` option on administration tools (`proc_kill`, `svc_status`, `svc_control`, `log_query`) only supports passwordless `sudo -n`.

### Allowing specific commands (recommended)

List allowed commands by absolute path.

```text
bsagent ALL=(root) NOPASSWD: /usr/bin/systemctl status *, /usr/bin/systemctl restart nginx, /usr/bin/journalctl *
```

CodeBlock: `/etc/sudoers.d/bsagent`

> [!WARNING]
> `*` in sudoers matches any arguments. `systemctl` and `journalctl` also start a pager when they have a terminal, and depending on their version and settings, a root shell may be opened from the pager. To narrow what is allowed, fix the arguments instead of using `*`, or add `NOEXEC` (`NOPASSWD: NOEXEC:`) so that an allowed command cannot start another command (this works only for dynamically linked commands). With fixed arguments, the `sudo` option of the administration tools may be refused because its arguments do not match.

Have the agent invoke `sudo -n` via `argv` in `exec_run`.

```json
{"argv": ["sudo", "-n", "/usr/bin/systemctl", "restart", "nginx"]}
```

Because `exec_sudo` executes `sudo -n -- sh -c '<command>'` internally, it cannot be used with `sudoers` rules that permit only specific commands.

### Allowing all commands

Using `exec_sudo` with `NOPASSWD` requires allowing `sh`, which grants full root access. Restrict this to test environments where full root access is acceptable.

```text
bsagent ALL=(root) NOPASSWD: ALL
```

CodeBlock: `/etc/sudoers.d/bsagent`

Always edit `sudoers` files with `visudo -f /etc/sudoers.d/bsagent` to validate syntax.

## Approval on the agent side

Mutating tools except `fs_mkdir` and `env_clear` carry the `destructiveHint` annotation, and read-only tools carry `readOnlyHint` ([Tools Reference](tools.md#tool-annotations)).  
Configure the agent to require user approval before running at least the following tools:

- `exec_run`, `job_start`, `job_write`, `job_stop`
- `fs_edit`, `fs_write`, `fs_chmod`, `fs_move`, `fs_copy`, `fs_symlink`, `fs_remove`
- `exec_sudo`, `env_init`
- `net_request_http`, `net_exchange` (can send outbound requests from the target)
- `proc_kill`, `svc_control`, `reg_write`, `reg_delete`
- `transfer_push`, `transfer_pull`, `forward_close` (when using `bridge`)
- `proxy_rules_update` (when `--proxy-allow-rule-updates` is given to `bridge`)

If the agent does not support per-tool approval, or to enforce approval on the target side, pass `--confirm destructive`.  
`fs_mkdir` only creates new directories without modifying existing data, so it sets `destructiveHint: false`.

See the [User Guide](user-guide.md#claude-code) for an example of Claude Code approval settings.  
Because read-only tools can still read sensitive files, restrict readable paths via OS user permissions and `--allow-read-path`.

## Managing the audit log

### Location

The default base path for the audit log is shown below (override with `--log-file`).  
The active log file inserts the target's local date before the extension (for example, `audit-2026-10-31.log`).

Table: Default base path of the audit log

| OS | Default base path |
|---|---|
| Linux | `~/.local/state/backscratcher/audit.log` (under `XDG_STATE_HOME` when it is set) |
| Windows | `%LOCALAPPDATA%\backscratcher\audit.log` |

The audit log is written with the connecting user's permissions. To prevent tampering by the agent, forward logs to an external log collector.

### Daily files and retention

`backscratcher` rotates log files daily by the target's local date, retains the current day plus the 5 most recent days, and automatically deletes older files (no `logrotate` configuration is needed).  
When the day's file reaches `--log-max-bytes` (default `52428800`, 50 MiB; `0` means no size limit), it rotates to numbered siblings of the same day (`.1` through `.5`). At most five siblings are kept per day: beyond that, the oldest one is deleted even on the same day. Siblings are also deleted with the day once it is older than 5 days.  
Each record opens, appends to, and closes the file, preventing interleaved lines across concurrent sessions. A log file created for a record is readable by the owner only. A write failure does not fail the tool call; standard error receives a warning at most once a minute.  
For retention beyond 5 days or beyond the limit of one day (the current file and five numbered siblings), forward logs to an external log management system.

Undated `audit.log` files are not deleted automatically; remove them manually if unneeded.

### Forwarding and monitoring

The audit log uses JSON Lines format (one JSON object per line), allowing collectors such as rsyslog (`imfile`) and Fluent Bit to ingest `audit-*.log` directly.

Example `jq` queries:

```bash
# Failed tool calls
jq -c 'select(.msg == "tool_call" and .is_error)' audit-*.log

# Mutating tool calls
jq -c 'select(.tool | IN("exec_run", "exec_sudo", "job_start", "job_write", "job_stop", "env_init", "fs_edit", "fs_write", "fs_chmod", "fs_mkdir", "fs_move", "fs_copy", "fs_symlink", "fs_remove", "net_request_http", "net_exchange", "proc_kill", "svc_control", "reg_write", "reg_delete"))' audit-*.log

# Transfers that write to the target (transfer_push of bridge and the like)
jq -c 'select(.msg | IN("transfer_push", "transfer_mkdir", "transfer_symlink", "transfer_remove"))' audit-*.log
```

### What is recorded

Command lines (`command`, `argv`) and file paths are logged in full.  
Every record includes `session_id` and `pid`, and `tool_call` also includes `call_id`. When a call returns no error, `result` includes `exit_code` for `exec_run`, `exec_sudo`, and `env_init`, `status` for `net_request_http`, `bytes_written` for `fs_write`, and `replacements` for `fs_edit`.  
The following contents are not recorded as they are.

- **Written contents** (`content` of `fs_write`, `data` of `reg_write`): only a length and a SHA-256 hash.
- **Replacement strings** (`old_string`, `new_string` of `fs_edit`) and **standard input** (`stdin`, `input` of `job_write`): only a character count.
- **URL of `net_request_http`**: user information and the values of query parameters that look like credentials are hidden.

See [Audit log in the Reference](reference.md#audit-log) for details.

### Local audit log

`bridge` and `session` record the operations they handle on this machine (the start, end, loss and reconnection of the connection, `transfer_push` and `transfer_pull`, the start and end of port forwards, `proxy_rules_update`, the start and end of remote-dns, and the answers to confirmations) in a local audit log. Its role differs from the target's audit log: tool calls that are only relayed to the target are not recorded locally; the target's audit log has them.

Table: Default base path of the local audit log

| OS | Default base path |
|---|---|
| Linux | `~/.local/state/backscratcher/bridge-audit.log` (under `XDG_STATE_HOME` when it is set) |
| macOS | `~/Library/Logs/backscratcher/bridge-audit.log` |
| Windows | `%LOCALAPPDATA%\backscratcher\bridge-audit.log` |

`--log-file` changes the location, `--log-max-bytes` the size limit, and `--no-log` stops recording. The daily switch, the retention of 5 days, the numbered files, the permissions and the handling of write failures are the same as in the target's audit log. Secret values are masked by the same rules as the target's `--redact`. For the fields and the list of operations, see [Local audit log](client.md#local-audit-log).

## Updating

1. Transfer the new executable to the target under a temporary name ([Updating in the User Guide](user-guide.md#updating)).
2. Verify its SHA-256 hash against the local binary.
3. Stop the agent's MCP connection (on Windows, a running `backscratcher.exe` cannot be overwritten).
4. Replace the executable.
5. Verify the new version with `--version` and reconnect the agent.

Initial placement, replacement and removal also work with a read-only target. `deploy.sh` (initial placement and replacement) and `uninstall.sh` (removal) of the backscratcher-connect skill operate the target with SSH commands through `remote.sh` and do not go through MCP, so the target option `--allow-write` does not matter. Replacing `backscratcher` with MCP tools (`transfer_push`, `fs_remove`, and so on) works only against a target started with `--allow-write`.

`scripts/deploy.sh` of the backscratcher-connect skill performs the transfer, the SHA-256 check, the replacement of the executable, and the version check automatically (steps 1, 2 and 4, and the version check of step 5). It does not stop or resume connections. It sends the binary again only when the SHA-256 of the binary on the target differs from the one in the skill's `bin/`, and skips the transfer when they are the same ([Deploying in the User Guide](user-guide.md#deploying-to-the-target)).

Update the local `backscratcher` (bridge and session) to the same version as the target. When you update `bin/` of the backscratcher-connect skill, also replace the executables copied from it (such as `~/.local/bin/backscratcher`). If only one side is updated, options and tool inputs may not match, and startup or calls may fail.

In particular, protocol v3 (raw binary framing) is incompatible with protocol v2 and earlier, so mixing them fails during channel negotiation and requires updating both ends together. Direct MCP connections that do not use the channel, and relays given only `--no-transfer`, keep working as plain JSON-RPC even in this combination, provided that the target is started with neither `--permit-proxy` nor `--remote-dns`.

After initializing with the target, the bridge compares its own version with the target's (the same string as `--version`). When they differ, it prints the following line on standard error (the session log for session) and appends the same notice to the instructions for the agent (`instructions`). It keeps running. Versions are compared only as strings; which one is newer is not decided.

```text
backscratcher: version mismatch: bridge <bridge version>, target <target version>; update both to the same release
```

### Updating across a rename

The product has been renamed twice: from `host-shell` to `remote-hands` (starting with tag `v20261202.0.0`), and from `remote-hands` to `backscratcher` (starting with tag `v20261207.0.0`). Neither rename keeps compatibility with the previous name. When updating from an earlier name to `backscratcher`, switch both ends and your configuration according to the following two tables.

In the following items, only the product name changes. `<product>` is `host-shell`, `remote-hands`, or `backscratcher`.

Table: Items in which only the product name changes

| Item | Name or path |
| --- | --- |
| Executable name | `<product>` / `<product>.exe` |
| Release archive name | `<product>-mcp-<version>-bin.{tar.gz,zip}` |
| Audit log location | Linux: `$XDG_STATE_HOME/<product>/audit.log` (default `~/.local/state/<product>/audit.log`) / Windows: `%LOCALAPPDATA%\<product>\audit.log` |
| Session state location | Linux: `$XDG_RUNTIME_DIR/<product>/sessions` (`<product>-<uid>/sessions` under the temp directory if unset) / macOS: same as Linux (`/tmp/<product>-<uid>/sessions` if `$XDG_RUNTIME_DIR` is unset) / Windows: `%LOCALAPPDATA%\<product>\sessions` |
| SSH password store | Linux: `~/.config/<product>/ssh-passwords` (`$XDG_CONFIG_HOME` preferred) / macOS: `~/Library/Application Support/<product>/ssh-passwords` / Windows: `%AppData%\<product>\ssh-passwords` |
| Default target deployment path (`deploy.sh` in the connect skill) | Linux: `/tmp/<product>-<uid>/<product>`, `.local/bin/<product>` / Windows: `%TEMP%/<product>/<product>.exe`, `%LOCALAPPDATA%/Programs/<product>/<product>.exe` |
| Skill directories | `.agents/skills/<product>-{connect,cli,code-server,vscode-remote-ssh,coding-agents}` |
| code-server skill installation directories (target) | `~/.local/lib/<product>-code-server`, `~/.local/share/<product>-code-server`, `~/.config/<product>-code-server` |
| VS Code Remote - SSH skill installation directories (target) | `~/.local/share/<product>-vscode-remote-ssh`, `~/.vscode-server/<product>-cli` |
| Example MCP registration name and help resource URI | Example `<product>`, `<product>://help/...` |

The environment variable prefix, the name resolution adapter filename, and the skill environment variable prefix change individually as follows.

Table: Items that change individually

| Item | host-shell (through `v20261129.0.0`) | remote-hands (`v20261202.0.0`) | backscratcher (current) |
| --- | --- | --- | --- |
| Environment variable prefix | `HOST_SHELL_*` | `REMOTE_HANDS_*` | `BACKSCRATCHER_*` |
| Name resolution adapter filename (release / target) | `libhostshell_dns-linux-<arch>.so` / `libhostshell_dns.so` | `libremotehands_dns-linux-<arch>.so` / `libremotehands_dns.so` | `libbackscratcher_dns-linux-<arch>.so` / `libbackscratcher_dns.so` |
| Skill environment variable prefix (code-server / VS Code Remote - SSH) | `HSCS_*` / `HSVR_*` | `HSCS_*` / `HSVR_*` | `BSCS_*` / `BSVR_*` |

Follow these steps to update across a rename:

1. **Update both ends together**: Because the versions under the old names do not support channel protocol v3 (raw binary framing), updating only the agent side (`bridge` or `session`) or only the target (`--mcp`) prevents them from connecting. Stop all active MCP connections and resident sessions, then deploy the `backscratcher` executables to both the client and the target (including the name resolution adapter `libbackscratcher_dns.so` on Linux targets). If the startup command is pinned in `authorized_keys` (`command=`) or `sshd_config` (`ForceCommand`), update the path and executable name there as well.
2. **Re-register the MCP server**: Remove the old MCP server registration from the agent and register it again with the `backscratcher` executable and the new server name. Update any agent approval rules or settings that reference the old registration name or help resource URI (`backscratcher://help/...`).
3. **Rename environment variables**: Old prefixes (`HOST_SHELL_*`, `REMOTE_HANDS_*`) and old skill prefixes (`HSCS_*`, `HSVR_*`) are not read. Update shell profiles, MCP registration configs, wrapper scripts, and CI settings to `BACKSCRATCHER_*`, `BSCS_*`, and `BSVR_*`.
4. **Move or re-register stored data**:
    - **Audit log**: To keep existing logs together, move `audit-*.log` files from the old directory to the new directory, and update the ingest path in external log collectors (such as rsyslog or Fluent Bit).
    - **Sessions**: Stop resident sessions started with the old binary and start new ones with `backscratcher session start` (state files and sockets are created in the new directory, so no move is needed).
    - **SSH passwords**: On Linux and macOS, either move the files from the old directory to the new directory (keeping owner-only permissions) or re-register them with `backscratcher ssh-pass set`. On Windows, DPAPI protection includes the product name in its entropy, so files moved from an old directory cannot be decrypted; re-register them with `backscratcher ssh-pass set`.
5. **Remove old artifacts**: After verifying connections and operation with `backscratcher`, remove leftover files under the old names on both the client and the target: old executables (such as under `~/.local/bin/` or the default target deployment paths), old name resolution adapters (`libhostshell_dns.so`, `libremotehands_dns.so`), old skill directories (`.agents/skills/host-shell-*`, `.agents/skills/remote-hands-*`), old session and password directories, and old installation directories of the code-server and VS Code Remote - SSH skills.

## Checklist before operation

- [ ] Created a dedicated OS user and SSH key for the agent
- [ ] Verified the dedicated user's file read and write permissions
- [ ] Decided whether the target needs `--allow-write` and selected the other restriction options (`--tools`, `--allow-path`, etc.)
- [ ] Restricted `sudoers` rules to required commands only
- [ ] Pinned the startup command and restriction options via `command=` in `authorized_keys` or `ForceCommand` in `sshd_config`
- [ ] Passed `-T` to every SSH hop and verified that non-interactive shells produce no extra output on standard output
- [ ] Configured pre-execution approval for mutating tools in the agent
- [ ] Configured the audit log path and external log forwarding if long-term retention is required

## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Restriction options (`--allow-write` or its absence, `--tools`, `--allow-path`, `--allow-read-path`, `--allow-command`, `--deny-command`, `--allow-host`, `--unset-env`, `--confirm`, `--redact`) and audit logging | Verified | Automated tests (`internal/policy`, `internal/server`, `internal/audit`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) |
| `--deny-private` (unrestricted by default), `--proxy-deny-private`, `--forward-local-deny-private`, `--remote-dns-allow-host`, `--remote-dns-deny-host`, `--log-max-bytes`, and `--redact` on base64 `fs_read` on every path | Verified | Automated tests (`internal/policy`, `internal/audit`, `internal/clientproxy`, `internal/forward`, `internal/remotedns`, `internal/bridge`, `internal/tools`). The CI matrix is the row above |
| `env` and `env_init` restrictions while `--allow-command` is set, verification of the `argv` resolution against the `PATH` baseline of `--init-command`, one-time `--confirm` tokens, `--redact` on error messages and base64 output, and the askpass hand-over of `exec_sudo` | Verified | Automated tests (`internal/policy`, `internal/proc`, `internal/askpass`, `internal/tools`, `internal/server`). Linux (WSL2, amd64), Go 1.27.5. Not run on Windows or macOS |
| `--redact` on the base64 output of `REG_BINARY` in `reg_read` on Windows | Unverified | Cross-compilation and static checks for Windows only |
| Password-authenticated `exec_sudo` (authentication, timeout, cancellation, with and without `use_pty`) | Verified | CI (GitHub Actions `ubuntu-latest`) |
| Pinning the startup command via `command=` in `authorized_keys` or `ForceCommand` in `sshd_config` | Verified | Connected from WSL2 via `ssh -T` and `session start --no-transfer` to a Podman container (Oracle Linux 10.2, OpenSSH 9.9p1, backscratcher v20261208.0.0 linux-amd64). Pinned to the default read-only mode (and `--redact` for `command=`), and confirmed that even when the client passes different options or another command, the pinned command runs, `fs_write` and `exec_run` are not exposed, and `fs_read` works |
| Startup initialization failure when the default read-only mode or `--tools` hides `env_init` and `env_clear` | Verified | Automated test (in-memory MCP connection). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) and Linux (WSL2) |
| `--max-jobs` (default 32; running `job_start` jobs, including pseudo-terminal jobs; finished jobs excluded) and `--max-exec` (default 16; running `exec_run` and `exec_sudo` calls; fixed commands started internally by investigation tools excluded). `0` means no limit, and calls at the limit fail immediately without waiting | Verified | Automated tests (`internal/config`, `internal/jobs`, `internal/tools`, `cmd/backscratcher`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) |

## Limitations

- Startup restriction options validate tool arguments rather than acting as an OS permission boundary; enforce hard boundaries with dedicated OS users, file permissions, and `sudoers`.
- `--deny-command` matches the command-line string by regular expression and can be bypassed by changing phrasing; do not rely on it as a security boundary.
- `--confirm` requires an MCP client that supports MCP elicitation, or a `backscratcher session` whose confirmation the user can answer in a terminal ([Confirmation by the user](#confirmation-by-the-user---confirm)).
- `--redact` masks known secret patterns only; protect sensitive files with OS file permissions.
- The environment variable restrictions under `--allow-command` prevent swapping the executable that an allowed name refers to; they are not an OS permission boundary. If a shell is allowed, environment variables can be set inside the shell.
- The default read-only mode and `--tools` do not restrict traffic through the client HTTP proxy, port forwarding, or `remote-dns`. `--deny-private`, `--proxy-deny-private`, `--forward-local-deny-private`, `--remote-dns-allow-host`, and `--remote-dns-deny-host` are off by default. Left unset, they do not refuse loopback, private addresses, static addresses on a closed network, or arbitrary name resolution.
- Audit logs are written with the connecting user's permissions and kept for the current day plus 5 days, and for numbered siblings of the same day (`.1` through `.5`) rotated past `--log-max-bytes` (50 MiB by default). A write failure does not fail the tool call. Forward the logs externally to prevent tampering or retain them longer.
- Using `exec_sudo` with `NOPASSWD` requires permitting `sh`, effectively granting full root access; the `sudo` option on administrative tools supports `sudo -n` only.
