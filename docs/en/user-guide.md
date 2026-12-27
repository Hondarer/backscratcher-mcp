# backscratcher User Guide

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/user-guide.md](../ja/user-guide.md)) is the single source of truth (SSOT) and takes precedence if they differ.

This guide explains how to deploy `backscratcher` on a target, register it with an agent, and use it for common tasks.  
For tool inputs and outputs, see the [Tools Reference](tools.md); for startup options and restrictions, see the [Reference](reference.md); for security and operational design, see the [Operations Guide](operations.md).

## Contents

- [How it works](#how-it-works)
- [Requirements](#requirements)
- [Getting the executables](#getting-the-executables)
- [Deploying to the target](#deploying-to-the-target)
- [Checking the SSH route](#checking-the-ssh-route)
- [Registering with the agent](#registering-with-the-agent)
- [Verifying the setup](#verifying-the-setup)
- [Usage](#usage)
- [Troubleshooting](#troubleshooting)
- [Verified scope](#verified-scope)
- [Limitations](#limitations)

## How it works

`backscratcher` is an MCP server deployed on the remote machine you want to operate (the target).  
You register the SSH command that starts `backscratcher` with your agent as an MCP stdio server. Because the MCP stdio transport exchanges JSON-RPC messages over the child process's standard input and output, the SSH session's standard input and output serve directly as the MCP channel.

```mermaid
---
title: backscratcher deployment
---
flowchart TB
    subgraph client ["Client"]
        agent["Agent"]
        ssh0["ssh"]
    end
    subgraph jump ["Jump host"]
        ssh1["ssh"]
    end
    subgraph target ["Target (Windows / Linux)"]
        bs["backscratcher"]
        os["Shell / OS"]
    end
    agent -->|"stdio (MCP)"| ssh0
    ssh0 -->|"SSH session"| ssh1
    ssh1 -->|"SSH session (stdio)"| bs
    bs -->|"process start, file operations"| os
```

Figure: Deployment architecture of backscratcher

Even across jump hosts, SSH port forwarding (`-L`, `-R`, `-D`, `ProxyJump`, `-W`) and SFTP are not used in this configuration. Each hop runs a nested `ssh` command, so connections work even when `sshd` sets `AllowTcpForwarding no`. Only for Linux in WSL, a configuration with `ProxyJump` is recommended ([Connecting to Linux in WSL](#connecting-to-linux-in-wsl)).

When the SSH connection itself from the local machine to the first host must pass through an authenticated HTTP proxy (for example, in environments where users connect using the proxy settings of Tera Term), set `backscratcher connect` as `ProxyCommand` in the Host block of `~/.ssh/config`. See [SSH route proxy](ssh-proxy.md) for the procedure.

Starting `backscratcher` on the target over SSH has the following benefits.

- A single SSH connection stays open for the entire MCP session, avoiding per-call reconnection overhead even over multi-hop routes.
- `backscratcher` normalizes differences between Windows and Linux (shells, quoting, path separators), allowing the agent to invoke the same tools with identical arguments.
- Output limits, timeouts, and audit logs are managed centrally on the target.

### Using bridge

Running `backscratcher bridge` on the client side enables direct file and directory transfers between the local machine and the target.

```mermaid
---
title: Configuration with bridge
---
flowchart TB
    subgraph client ["Client"]
        agent["Agent"]
        bridge["backscratcher bridge"]
        ssh0["ssh"]
        local["Local files"]
    end
    subgraph target ["Target (Windows / Linux)"]
        bs["backscratcher --mcp"]
    end
    agent -->|"stdio (MCP)"| bridge
    bridge -->|"stdio (MCP)"| ssh0
    ssh0 -->|"SSH session (multi-hop possible)"| bs
    bridge -->|"transfer_push, transfer_pull"| local
```

Figure: Configuration with bridge

`bridge` relays all tools exposed by the target's `backscratcher` and adds `transfer_push` (local to target) and `transfer_pull` (target to local).  
File contents stream directly between `bridge` and the target's `backscratcher` without passing through the agent context, supporting large files and directory trees. When enabled on both ends, `bridge` also provides an [HTTP proxy through the client](client-proxy.md), [port forwarding](port-forward.md), and [client-side name resolution (remote-dns)](remote-dns.md) over the same SSH session.  
`bridge` is a subcommand of the same `backscratcher` binary; use the executable matching the client OS (Linux, Windows, or macOS).

### Runs only while connected

`backscratcher` runs on the target only while the MCP session (the SSH connection) lasts. When the connection ends, it terminates the processes it started and closes the listeners it opened, as far as possible, before exiting.  
Because it leaves no resident process or listening port behind, `backscratcher` holds target resources (processes, memory, ports) only while you use it, and no path to operate the target through `backscratcher` remains while it is not in use.

```mermaid
flowchart TD
    Start["MCP connection starts"] --> Active["Connected: run commands and jobs<br/>Use permitted forwards and proxy"]
    Active --> Detect["Disconnect detected / server exits"]
    Detect --> Cleanup["Terminate started processes where possible<br/>Close listeners and relayed connections<br/>Remove proxy URL file"]
    Cleanup --> Exit["backscratcher exits"]
    Exit --> Remain["Installed executables, audit logs,<br/>and created or modified files remain"]
```

Figure: Flow from connection start to cleanup on disconnect

Table: Cleaned up on disconnect

| Cleaned up on disconnect | Details |
|---|---|
| Commands and jobs | Terminates processes started by `exec_run`, `exec_sudo`, and `job_start`, including their descendants, and processes that a command started in the background (`server &`, for example) and that kept running while connected |
| Port forwarding | Closes remote forward listeners on the target, local forward and SOCKS5 listeners on `bridge`, and established connections |
| HTTP proxy through the client | Closes the loopback listener on the target and relayed connections, and deletes the URL file that contains the credential |
| Client-side name resolution (`remote-dns`) | Closes the UNIX domain socket on the target and removes the per-session temporary directory containing the adapter. Stops the DNS server of `--remote-dns-listen` and restores the OS name resolution settings changed by `--remote-dns-configure` (`/etc/resolv.conf` on Linux, NRPT rules on Windows) |

For how a disconnect is detected, how processes are ended, and which processes may remain, see [How processes end on disconnect](#how-processes-end-on-disconnect).

After disconnection, only the deployed executable, the audit log, and files created or changed by tools remain on the target.

Keeping processes or services running after disconnection (such as building resident services) is outside the scope of `backscratcher`. Managing existing services with `svc_control` (starting, stopping, and so on) is in scope, but `backscratcher` provides no means to keep what it started running after the session ends.

## Requirements

The `backscratcher` release is a single statically linked executable that needs no glibc, Node.js, Python, or other runtime. It supports Linux kernel 3.2 or later (including musl-based systems such as Alpine Linux) and Windows 10 / Windows Server 2016 or later. For the environments that have and have not been verified, see [Verified scope](#verified-scope).

Table: Requirements

| Location | Requirement |
|---|---|
| Client | An agent supporting MCP stdio servers (Claude Code, VS Code GitHub Copilot, etc.) and the OpenSSH client. Using `bridge` requires the `backscratcher` binary for the client OS (Linux, Windows, or macOS 13+) |
| Jump host | OpenSSH client and server, plus credentials (such as keys) for the next hop |
| Target | OpenSSH server on Windows 10 / Windows Server 2016+ or Linux kernel 3.2+ (`amd64` / `arm64`) |

> [!NOTE]
> If you also use [VS Code Server](vscode-remote-ssh.md) or [code-server](code-server.md) on Linux, those tools separately require a version of glibc compatible with their bundled Node.js.

Because the `ssh` process started by the agent cannot answer interactive password prompts, every hop must authenticate non-interactively via public keys or `ssh-agent`. For password-authenticated servers, store the passwords with `backscratcher ssh-pass` and `bridge` passes them to `ssh` (see [Storing SSH passwords (ssh-pass)](ssh-password.md)).

## Getting the executables

Each OS and architecture uses a single static binary with no external dependencies.

Table: Executables

| OS and architecture | File | Role |
|---|---|---|
| Linux (x86_64) | `backscratcher-linux-amd64` | Target, local (`bridge`) |
| Linux (aarch64) | `backscratcher-linux-arm64` | Target, local (`bridge`) |
| Windows (x64) | `backscratcher-windows-amd64.exe` | Target, local (`bridge`) |
| Windows (ARM64) | `backscratcher-windows-arm64.exe` | Target, local (`bridge`) |
| macOS (Intel) | `backscratcher-darwin-amd64` | Local (`bridge`) |
| macOS (Apple silicon) | `backscratcher-darwin-arm64` | Local (`bridge`) |

The same binary runs as an MCP server on the target with `--mcp` and as a local relay on the client with `bridge`. macOS is not supported as a target; `detect.sh` of the backscratcher-connect skill rejects macOS targets.  
To build all six binaries in `dist/` from source (requires Go 1.26 or later; see the [Development Guide](development.md)):

```bash
make dist
```

## Deploying to the target

`scripts/deploy.sh` of the `.agents/skills/backscratcher-connect` skill automates deployment over SSH. To deploy without the scripts, follow [Sending over SSH only](#sending-over-ssh-only).  
To deploy into a running container, see [Connecting into containers](container.md).

### Deploying with the scripts

In the skill directory (`.agents/skills/backscratcher-connect`), run `detect.sh` to find the type of the target, and pass the type on its first line (such as `linux-amd64`) to `deploy.sh`. `deploy.sh` sends the executable in the skill's `bin/`.

```bash
scripts/detect.sh hop1,target
scripts/deploy.sh hop1,target linux-amd64
```

`deploy.sh` automates candidate selection in the order of [Where to place the binary](#where-to-place-the-binary), permission checks, SHA-256 verification, and startup testing. No element of the route (such as `hop1,target`) may start with `-`, so that none is taken as an `ssh` option. On glibc Linux targets, it also places the adapter for [remote DNS](remote-dns.md) in the same directory.

On success, `deploy.sh` runs three remote commands on a Linux target (skipping the transfer when the same binary is already there). Together with `detect.sh` and `probe.sh`, a first deployment takes five connections and an up-to-date target four.

1. **Prepare**: Checks the user ID, parent directory checks and free space for each candidate, SHA-256 hashes of existing files, and whether glibc's dynamic loader exists.
2. **Transfer**: Sends only the files that need updating in a single standard input stream, writes each to `.new`, verifies its SHA-256 hash, and moves it into place.
3. **Verify**: Runs `--version` and checks that the adapter preloads cleanly.

### Where to place the binary

To avoid modifying system directories on the target, place the binary in a user-owned path in the following order of preference.

Table: Where to place the binary

| Target | 1. Temporary directory (recommended) | 2. Home directory |
|---|---|---|
| Linux | `/tmp/backscratcher-<uid>/backscratcher` | `.local/bin/backscratcher` (relative to home) |
| Windows | `%TEMP%/backscratcher/backscratcher.exe` | `%LOCALAPPDATA%/Programs/backscratcher/backscratcher.exe` |

`<uid>` is the target user's UID (`id -u`). Examples below use `/tmp/backscratcher-1000/backscratcher` on Linux and, where `%TEMP%` is `C:/Users/alice/AppData/Local/Temp`, `C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe` on Windows.

#### Choosing the location

- If `/tmp` is mounted `noexec` or Windows execution policies (such as AppLocker) block binaries in `%TEMP%`, use the home directory path instead (`deploy.sh` tries the second location on its own when the binary does not run in the first).
- Files in `/tmp` and `%TEMP%` may be removed on reboot or by periodic cleanup; redeploy to the same path if removed (agent registration remains unchanged).
- With `--persistent` (`deploy.sh`, `status.sh`, `uninstall.sh`), only the second location is used and the first is not tried. Use it for a target that you use repeatedly or after a reboot. To use a location other than the two defaults, give its path as `REMOTE_PATH` (the third argument of `deploy.sh`). With `REMOTE_PATH`, `--persistent` has no effect.
- System directories such as `/opt` are intended for administrator-managed setups with a dedicated service user ([Operations Guide](operations.md)).
- Command lines are re-parsed at each SSH hop and by the target's shell, so use only letters, digits and `.`, `_`, `/`, `:`, `~`, `+`, `@`, `-` (and `\` on Windows targets) in the installation path, and do not start it with `-`.

#### Notes for Linux targets

- When you deploy manually, create `/tmp/backscratcher-<uid>` owned by your user with mode `700` so other local users cannot replace the binary (`deploy.sh` does this on its own).
- If `/tmp/backscratcher-<uid>` is deleted, another user could create a directory with the same name and plant a fake binary. On multi-user machines with untrusted users, use `.local/bin/backscratcher`.
- `.local/bin/backscratcher` works as a relative path because `sshd` starts commands in the user's home directory (do not use `~`, which is expanded by the local shell).

#### Notes for Windows targets

- When `%TEMP%` or `%LOCALAPPDATA%` contains a space (for example a space in the user name), the scripts convert it to its 8.3 short name (for example `C:/Users/TESTUS~1/AppData/Local/Temp`) in the same PowerShell call. The deployed path that is printed and the path used for MCP registration are the short-name form.
- A location without a short name (8.3 names are disabled on the volume) is skipped with a message on standard error. If both are skipped, the script ends and asks for a path without spaces as `REMOTE_PATH`.

#### When deploy.sh does not deploy

`deploy.sh` does not deploy to a path that contains characters other than those listed in [Choosing the location](#choosing-the-location) or that starts with `-`. On a Linux target, it also does not deploy when the parent directory is in one of these states.

- It is a symbolic link.
- It is owned by someone other than your user and `root`.
- It is writable by others.

A group-writable directory is used only when its group is your primary group and has your user name (the user private group of RHEL-family systems). On Oracle Linux 8, `/etc/profile` sets `umask 002` for users with a private group, so a `~/.local/bin` created by the user has mode `775`.

### Sending over SSH only

When SFTP and port forwarding are unavailable, stream the binary over SSH standard input and verify its SHA-256 hash afterward.

#### Linux target (direct connection)

```bash
ssh target id -u
ssh target 'mkdir -m 700 /tmp/backscratcher-1000 && cat > /tmp/backscratcher-1000/backscratcher && chmod 755 /tmp/backscratcher-1000/backscratcher' \
    < dist/backscratcher-linux-amd64
ssh target sha256sum /tmp/backscratcher-1000/backscratcher
sha256sum dist/backscratcher-linux-amd64
```

`mkdir -m 700` fails if the directory already exists. When redeploying, verify with `ls -ld /tmp/backscratcher-1000` that you own the directory with mode `drwx------`, then transfer without `mkdir`.

#### Linux target (via jump host)

```bash
ssh hop1 "ssh target 'mkdir -m 700 /tmp/backscratcher-1000 && cat > /tmp/backscratcher-1000/backscratcher && chmod 755 /tmp/backscratcher-1000/backscratcher'" \
    < dist/backscratcher-linux-amd64
ssh hop1 "ssh target sha256sum /tmp/backscratcher-1000/backscratcher"
```

The outer `"..."` is parsed by the local shell and the inner `'...'` by the jump host shell. Keep the output redirection (`>`) inside the inner quotes so it runs on the target.

#### Windows target

This procedure applies when `sshd` uses `cmd` as the default shell. With PowerShell as the default shell, use `deploy.sh`.

```bash
ssh target "echo %TEMP%"
recv=$(cat <<'EOF'
powershell -NoProfile -NonInteractive -Command "$ErrorActionPreference='Stop'; $p='C:\Users\alice\AppData\Local\Temp\backscratcher\backscratcher.exe'; New-Item -ItemType Directory -Force (Split-Path $p) | Out-Null; $o=[IO.File]::Create($p); $s=[Console]::OpenStandardInput(); $h=$s.GetType().GetField('_handle', [Reflection.BindingFlags]'NonPublic,Instance').GetValue($s); try { $i=New-Object IO.FileStream($h, [IO.FileAccess]::Read, 65536, $true) } catch { $i=$s }; try { $i.CopyTo($o) } finally { $o.Close() }; (Get-FileHash $p).Hash"
EOF
)
ssh target "$recv" < dist/backscratcher-windows-amd64.exe
sha256sum dist/backscratcher-windows-amd64.exe
```

Windows PowerShell 5.1 on the target writes standard input to the file as is and prints its SHA-256 at the end. Replace `$p` with the destination path. The command goes into the variable `recv` through a here-document so that the local shell does not interpret its `'` and `$`. If no hash is printed, check that the default shell of `sshd` (`DefaultShell` in the registry key `HKLM\SOFTWARE\OpenSSH`) is `cmd`.

OpenSSH for Windows (Win32-OpenSSH) gives the command an asynchronous I/O pipe (opened with `FILE_FLAG_OVERLAPPED`) as standard input. Reading that pipe synchronously (such as a plain `CopyTo` from `[Console]::OpenStandardInput()` or other .NET Framework programs) stalls after about 128 KiB. The procedure above reopens the handle as an asynchronous `FileStream` so it does not stall, falling back to the ordinary read when given a synchronous handle.

`deploy.sh` and `detect.sh` build each command for a Windows target as a PowerShell script, encode it in UTF-16LE Base64, and send it as a single line, `powershell -NoProfile -NonInteractive -EncodedCommand <BASE64>`. Because the line contains no quotes, `%`, or `$`, it has the same meaning whether the default shell of `sshd` (`DefaultShell`) is `cmd` or PowerShell. On Windows targets, `detect.sh` prints the default shell on the second line (`shell=cmd` or `shell=powershell`, where the latter represents both Windows PowerShell and PowerShell 7 (`pwsh`)).

### Updating

To switch to a newer version, run `deploy.sh` again. Replacement with `deploy.sh` and removal with `uninstall.sh` use SSH commands and work with the default read-only target.

Once `backscratcher` is running, you can also upload newer versions via `fs_write` or `transfer_push` and swap the binary with `exec_run`. With `fs_write`, set `content_encoding: base64`, write the first chunk with `mode: "overwrite"` and no `offset` and the later chunks with `mode: "append"`, and check the SHA-256 with `fs_manifest` before the swap. This procedure uses MCP tools, so it works only when the target is started with `--allow-write`.

On Windows, a running `backscratcher.exe` cannot be overwritten in place. When you update with `deploy.sh`, close the agent connection before you run it. When you update with MCP tools, upload to a temporary name and rename it before the next session.

### Removing

`.agents/skills/backscratcher-connect/scripts/uninstall.sh [--purge] [--persistent] ROUTE [REMOTE_PATH]` removes what `deploy.sh` placed. Without `REMOTE_PATH`, it cleans both default locations that `deploy.sh` tries; with `--persistent`, only the second one.

```bash
scripts/uninstall.sh hop1,target
scripts/uninstall.sh --purge hop1,target /opt/backscratcher/backscratcher
```

- By default it removes the executable, a leftover `.new` file, and the remote DNS adapter (`libbackscratcher_dns.so` and its `.new` file, Linux only). The directory that held them is removed only when it is empty and its name starts with `backscratcher` (`~/.local/bin` stays).
- With `--purge` it also removes the user's data: the audit log (`${XDG_STATE_HOME:-~/.local/state}/backscratcher/audit*.log` on Linux, `%LOCALAPPDATA%\backscratcher\audit*.log` on Windows) and the session state of `backscratcher session` (the `sessions` directory).
- An audit log that `--log-file` wrote elsewhere is not removed.
- The executable at `REMOTE_PATH` is removed only if its name starts with `backscratcher` or `--version` prints `backscratcher <version>`. Anything else is reported as `kept` and left in place.
- Removed items are printed as `removed:` lines and failures as `failed:` lines; any failure makes the exit status 1. When nothing is found, it prints `nothing to remove` and exits with 0.
- A running `backscratcher.exe` on Windows cannot be removed (`failed:`). Close the connection and run `uninstall.sh` again.
- Unregister the server in the agent itself (`claude mcp remove <name>` in Claude Code).

### Checking the target

Verify that the binary starts over SSH:

```bash
ssh -T target /tmp/backscratcher-1000/backscratcher --version
ssh -T target C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe --version
```

Printing `backscratcher <version>` confirms deployment.

`scripts/status.sh [--persistent] ROUTE [REMOTE_PATH]` lists the version of the local bridge, the skill's `bin/VERSION`, and the version reported by the target executable via `--version`, ending with `status: consistent` or `status: differs: <what>`. It also flags a target whose SHA-256 differs from the binary in `bin/` even when versions match. The exit status is 1 when nothing is installed or the binary cannot run, and it changes nothing on the target.

The local bridge is the executable named by `BACKSCRATCHER_BRIDGE`, or `backscratcher` on `PATH` when that variable is not set. `--persistent` checks only the second default location.

The last line of `deploy.sh` likewise prints the version reported by the target executable rather than `bin/VERSION`; if the two differ, it writes a `version differs` line to standard error.

#### Passing options with probe.sh

`probe.sh` passes options made only of letters, digits, and `_@%+=:,./-` as they are. Each option with other characters (spaces, quotes, `$`, `\`, and so on) and each empty option is replaced in place by `--args-b64 STRING`, with consecutive ones sharing one `--args-b64` ([Passing options in Base64 (--args-b64)](reference.md#passing-options-in-base64---args-b64)). For example, `--tools all --init-command 'call a b'` becomes `--tools all --init-command --args-b64 <one element "call a b">`, arriving as the same value regardless of the target and jump-host login shells.

- `STRING` is produced by `args encode` of the local `backscratcher` (the executable named by `BACKSCRATCHER_BRIDGE`, or `backscratcher` on `PATH`).
- If an option requires replacement and no local `backscratcher` is found, `probe.sh` prints an error starting with `NG:` and exits with status 1. When no option requires replacement, the local `backscratcher` is not used.
- If `BACKSCRATCHER_PROBE_QUOTE` is set to a non-empty value, `probe.sh` prints an error explaining that it is not needed because values are passed with `--args-b64`, and exits with status 2.
- With `BACKSCRATCHER_PROBE_INFO=1`, `probe.sh` also calls `sys_get_info` after `tools/list` and prints the response on the line after `sys_get_info:`, letting you confirm that option values arrived as intended.

## Checking the SSH route

### Do not allocate a pseudo-terminal

Pass `-T` to every SSH hop to disable pseudo-terminal allocation (also check that `RequestTTY` is not `yes` or `force` in `~/.ssh/config`). Allocating a PTY corrupts JSON-RPC framing through newline translation and echo.

### Keep the target shell quiet

`sshd` invokes commands through the target user's login shell. If shell startup files (`.bashrc`, `.profile`, etc.) write to standard output during non-interactive sessions, JSON-RPC communication breaks. Confirm that the following commands produce no output:

```bash
ssh -T target true | od -c | head
ssh -T hop1 ssh -T target true | od -c | head
```

If any bytes are printed, guard interactive output in the startup files. For bash, place this line at the top of `.bashrc`:

```bash
case $- in *i*) ;; *) return;; esac
```

### The ssh and its configuration on a Windows client

On a Windows local machine, two `ssh` programs may read different configuration files.

- The skill scripts (`remote.sh` and others) run in the Git for Windows `sh`, and the `ssh` they start is the Git for Windows OpenSSH. It reads `$HOME/.ssh/config` and `$HOME/.ssh/known_hosts`. Depending on environment variables and the Git for Windows setup, `HOME` can be a folder other than the Windows user profile (`%USERPROFILE%`).
- The registration command that the agent starts uses the first `ssh` on `PATH`, usually the Windows OpenSSH (`C:\Windows\System32\OpenSSH\ssh.exe`). It reads `%USERPROFILE%\.ssh\config` and `%USERPROFILE%\.ssh\known_hosts`.

When the two read different files, the same Host name can lead to a different host, user, key or ProxyJump. The script checks then pass while the registered connection fails, or the other way round. When the two `ssh` versions differ, an option known to only one of them (such as `WarnWeakCrypto` of OpenSSH 10) can also stop the other with `Bad configuration option`.

To check, print the `ssh` in use and the settings it derives for the Host name, both from the Git for Windows `sh` and from Command Prompt or PowerShell.

```bash
# Git for Windows sh
command -v ssh; echo "$HOME"
ssh -G target | grep -E '^(hostname|user|port|proxyjump|proxycommand|identityfile|userknownhostsfile) '
```

```powershell
# Command Prompt or PowerShell
where.exe ssh
ssh -G target | Select-String '^(hostname|user|port|proxyjump|proxycommand|identityfile|userknownhostsfile) '
```

If the `hostname`, `user`, `port`, `proxyjump`, `proxycommand`, `identityfile` or `userknownhostsfile` lines differ, align them in one of these ways.

- Make the Git for Windows `HOME` the user profile (set the environment variable `HOME` to `%USERPROFILE%`).
- Keep the Host settings and known_hosts the same in both files.

For an option that only one version knows, put `IgnoreUnknown <option>` at the top of the file (before the first `Host`) so that the other version skips it. OpenSSH checks the options of `Host` sections that do not match the destination too, so an `IgnoreUnknown` inside a `Host` section leaves other connections (including the next hop of a ProxyJump) failing with `Bad configuration option`.

### Authentication on jump hosts

In nested SSH connections, each jump host initiates the next `ssh` hop. Either place the next-hop key on each jump host or forward your local `ssh-agent` with `-A` (requires `AllowAgentForwarding yes` in each jump host's `sshd_config`). A first hop that uses password authentication, with the second hop entered by a key on the first hop, is also supported as layout B of [Storing SSH passwords (ssh-pass)](ssh-password.md).

### Connection script

For multi-hop routes or long startup flags, register a local wrapper script with the agent:

```bash
#!/bin/sh
# Connect to backscratcher on target through hop1
exec ssh -T -o BatchMode=yes -o ServerAliveInterval=30 hop1 \
    ssh -T -o BatchMode=yes -o ServerAliveInterval=30 target \
    /tmp/backscratcher-1000/backscratcher --mcp
```

CodeBlock: `~/bin/backscratcher-target` (Linux / macOS client)

```bat
@echo off
rem Connect to backscratcher on target through hop1
ssh -T -o BatchMode=yes -o ServerAliveInterval=30 hop1 ssh -T -o BatchMode=yes -o ServerAliveInterval=30 target C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe --mcp
```

CodeBlock: `C:\Users\me\bin\backscratcher-target.cmd` (Windows client)

`BatchMode=yes` fails immediately instead of hanging on password prompts, and `ServerAliveInterval` prevents idle connection drops.

Pass `backscratcher` options after `--mcp`:

```text
/tmp/backscratcher-1000/backscratcher --mcp --max-output 131072 --timeout 2m
C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe --mcp --windows-shell cmd
```

## Registering with the agent

Agents that cannot register MCP servers, for example because of an organization policy, can use the same tools through shell commands. See [Using backscratcher from agents without MCP](cli-without-mcp.md).

For registration commands targeting `backscratcher` inside a container, see [Connecting into containers](container.md#registration-commands).

`backscratcher register` prints the registration commands and settings of this section without running them. A long route can be written in a [profile](client.md#connection-profiles-profile) and given with `--profile`.

```bash
backscratcher register --agent claude --name backscratcher --bridge ~/.local/bin/backscratcher -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
backscratcher register --agent vscode --name backscratcher --profile target1
```

`--agent` is `claude`, `codex`, `copilot`, `vscode`, `agy` or `json` ([Generating registration commands](client.md#generating-registration-commands-register)).

### Claude Code

#### With bridge (recommended)

```bash
claude mcp add backscratcher -- ~/.local/bin/backscratcher bridge -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
```

#### Without bridge

```bash
claude mcp add backscratcher -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
```

`~/.local/bin/backscratcher` is the client binary (for example, `backscratcher-darwin-arm64` on Apple silicon macOS).  
Place target restriction options ([Operations Guide](operations.md#restriction-options)) after `--mcp`, and local transfer path restrictions after `bridge` as `--transfer-allow-path DIR`.

#### Using a wrapper script

```bash
claude mcp add backscratcher -- ~/bin/backscratcher-target
```

Add `--scope project` to save the configuration in `.mcp.json` for team sharing. When registering multiple targets, give each a distinct server name such as `backscratcher-web01` and `backscratcher-db01`.

To auto-approve read-only tools in Claude Code, add the following to `.claude/settings.json`:

```json
{
  "permissions": {
    "allow": [
      "mcp__backscratcher__help_get",
      "mcp__backscratcher__sys_get_info",
      "mcp__backscratcher__proc_list",
      "mcp__backscratcher__disk_list",
      "mcp__backscratcher__svc_list",
      "mcp__backscratcher__svc_status",
      "mcp__backscratcher__log_query",
      "mcp__backscratcher__net_check",
      "mcp__backscratcher__net_list_listeners",
      "mcp__backscratcher__net_list_interfaces",
      "mcp__backscratcher__fs_list",
      "mcp__backscratcher__fs_stat",
      "mcp__backscratcher__fs_read",
      "mcp__backscratcher__search_grep",
      "mcp__backscratcher__search_find",
      "mcp__backscratcher__fs_manifest",
      "mcp__backscratcher__job_read",
      "mcp__backscratcher__job_list"
    ]
  }
}
```

CodeBlock: `.claude/settings.json`

### VS Code

```json
{
  "servers": {
    "backscratcher": {
      "type": "stdio",
      "command": "C:/Users/alice/AppData/Local/Programs/backscratcher/backscratcher.exe",
      "args": ["bridge", "--", "ssh", "-T", "hop1", "ssh", "-T", "target", "C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe", "--mcp"]
    }
  }
}
```

CodeBlock: `.vscode/mcp.json`

Without `bridge`, set `command` to `"ssh"` and `args` to `["-T", "hop1", "ssh", "-T", "target", "C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe", "--mcp"]`. With a wrapper script, set `command` to the script path and leave `args` empty.

### Other agents

Any MCP client supporting `stdio` servers can register `backscratcher bridge -- ssh ... backscratcher --mcp` (or `ssh ... backscratcher --mcp`) as its server command.

## Verifying the setup

### Without an agent

Send a single `initialize` request and verify that a JSON-RPC response is returned. With `--finish-on-eof`, backscratcher writes the response before it exits at the end of standard input. Without it, the end of standard input counts as an SSH disconnect: backscratcher exits with status 1 without answering.

```bash
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"check","version":"0"}}}' \
    | ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp --finish-on-eof
```

A single line matching `{"jsonrpc":"2.0","id":1,"result":{...,"serverInfo":{"name":"backscratcher",...}}}` confirms normal operation. If any text appears before that line, see [Keep the target shell quiet](#keep-the-target-shell-quiet).

You can also test tools interactively in a browser with [MCP Inspector](https://github.com/modelcontextprotocol/inspector):

```bash
npx @modelcontextprotocol/inspector ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
```

### From the agent

Ask the agent to "call sys_get_info of backscratcher and report the target's OS and host name".

## Profiles by task

Replace the host `target` and `/path/to/backscratcher`. See [profiles](client.md) for location and permissions. End `command` at `--mcp` and put target options in `target`.

### Browse and search

Use `--no-transfer` because the target omits `fs_manifest`, which transfers require.

```json
{
  "command": ["ssh", "-T", "target", "/path/to/backscratcher", "--mcp"],
  "bridge": ["--no-transfer"],
  "target": ["--tools", "fs_read,search_grep,fs_list,search_find,fs_stat"]
}
```

### Development with editing and command execution

```json
{
  "command": ["ssh", "-T", "target", "/path/to/backscratcher", "--mcp"],
  "target": ["--allow-write", "--tools", "files,search,exec_run,job_start,job_read,job_list,job_write,job_stop"]
}
```

The development profile permits changes, deletions and execution as the connected user. Tool selection does not constrain programs once started. The target always exposes `help_get`, `sys_get_info` and `batch_call`. Other names depend on OS and settings. The bridge adds tools such as file transfers. Check `backscratcher tools`.

## Usage

Agents select tools automatically using the initialize `instructions`, tool descriptions, and the `help_get` tool, so you do not need to specify tool names in prompts.

### What the agent is told

`backscratcher` provides built-in guidance over MCP:

- Initialize `instructions`: target host name, OS, default shell, encodings, output limit, tool selection guidelines, and active policy restrictions.
- Tool and argument `description` fields: each tool's role, when to prefer it, and how to paginate reads.
- `help_get` tool and resources: step-by-step usage, argument examples, and Windows notes by topic (`files`, `edit`, `search`, `jobs`, `network`, `admin`, `transfer`, `policy`, etc.), also exposed as `backscratcher://help/<topic>` resources.

This guidance also covers what to do when a build tool is missing. The agent checks `session_env` in `sys_get_info`; when it is initialized (including by startup initialization), the agent does not propose the same setup again. If `state` is `failed`, the agent shows the reason to the user. If setup is needed, the agent asks the user which script to use before proposing `env_init`. It does not guess the script path.

If an agent picks suboptimal tools, prompt it to "read backscratcher's help before working" (in Claude Code, you can also reference resources with `@`).

### Investigating

Table: Investigation examples

| Example prompt | Primary tools used |
|---|---|
| Check the target's OS, free disk space, and running services | `sys_get_info`, `disk_list`, `svc_list` |
| Show warnings logged by nginx in the last hour | `log_query` (`unit`, `since`, `priority`) |
| Request `localhost:8080/health` on the target | `net_request_http` |
| Check connectivity to DB port 5432 and TLS certificate expiration | `net_check` (`tls`) |
| Find the process listening on port 8080 | `net_list_listeners` |
| Find today's ERROR lines in `/var/log/app` | `search_find` (`sort: mtime`), `search_grep` |
| Read and explain the `server` blocks in `nginx.conf` | `search_grep` (`context`), `fs_read` |
| Count C files calling `connect(` in the repository | `search_grep` (`literal`, `output_mode: count`) |
| Count running Java processes | `proc_list` |

For large files, `fs_read` with `line_start` and `max_lines` reads only the requested line range (for example, "read the last 200 lines of the log").

### Preparing target information and sources on the client

While `backscratcher` describes the target OS and its own tools automatically, organizing the connection route along with target-specific context and assets in your local workspace (where the agent runs) streamlines setup, eliminates exploratory round-trips, and makes investigation much more effective:

- **SSH route, network topology, and authentication methods**: Because you need to tell the agent how to reach the target when deploying or registering `backscratcher` (including via the `backscratcher-connect` skill) or when hopping further into internal hosts or containers, organize the following details in advance. Do not write passwords or other secret values.
    - Jump hosts and hop order
    - Container runtime and container names (`podman` / `docker` / `kubectl`)
    - Authentication methods at each hop (`~/.ssh/config` host aliases, key file paths, whether `sudo` is required)
    - Target network constraints (whether outbound internet/DNS is available or client proxy and port forwarding are needed)
- **File system layout**: Documenting application install directories, configuration and log paths, and systemd unit or Windows service names in local agent instructions (`AGENTS.md`, `CLAUDE.md`, etc.) lets the agent read the right paths immediately without scanning directories (especially helpful when [`--allow-path` or `--allow-read-path`](operations.md#restriction-options) restricts accessible directories).
- **Target diagnostic commands and scripts**: Listing the paths and arguments of target-specific diagnostic commands, operational wrappers, or admin CLIs allows the agent to run established procedures directly—and pairs naturally with `--allow-command` policies that permit only approved diagnostic scripts. You can also keep diagnostic scripts on the client and upload them to a temporary directory on the target via `transfer_push`.
- **Source code for investigation**: Even when the target only has compiled binaries deployed, keeping the corresponding source tree on the client lets the agent correlate logs, metrics, and stack traces from the target directly against the local source code.

When both the client and the target have a copy of the source or configuration tree, use `fs_manifest` to compare SHA-256 hashes and read only modified files:

```text
Get the fs_manifest of /srv/app/src on the target, compare it with the SHA-256 of the local ./src,
read only the files that differ with fs_read, and explain the differences.
```

`fs_manifest` normalizes path separators to `/`, making comparisons consistent across Linux and Windows targets.

### Making changes

Tools that change the target are published only when the target is started with `--allow-write` (the default is read-only).

Table: Change examples

| Example prompt | Primary tools used |
|---|---|
| Set `max_connections` to 200 in the config file | `fs_read`, `fs_edit` |
| Rename a function across the source tree | `search_grep` (`output_mode: files`), `fs_edit` (`replace_all`) |
| Restart the service and verify its status | `svc_control` (`restart`, with `sudo` on Linux) |
| Terminate a runaway process | `proc_list`, `proc_kill` |
| Update a registry value (Windows) | `reg_read`, `reg_write` |
| Deploy a script to `/opt/tools/` and mark it executable | `fs_mkdir`, `fs_write` (`perm`) |
| Make an existing script executable | `fs_chmod` (`perm`; not on Windows) |
| Create a symbolic link in an existing directory | `fs_symlink` |
| Move old logs to `archive` and delete logs older than a year | `search_find`, `fs_move`, `fs_remove` |

`fs_edit` modifies existing files in place by sending only the surrounding lines, preserving the file's encoding, BOM, and line endings, and returning a line-numbered snippet so the file does not need to be re-read.  
`fs_move`, `fs_copy`, and `fs_remove` provide OS-independent file management.

Tools that change the target carry `destructiveHint: true`, except `fs_mkdir` and `env_clear` ([Tool annotations](tools.md#tool-annotations)). Enabling pre-execution approval in your agent is recommended.

### Long-running work

Run tasks taking tens of seconds or longer (builds, test suites, large copies) as background jobs. Prompting the agent to "run it as a job and follow its output" starts the command with `job_start` and polls output with `job_read` (`wait_sec`).  
Commands run with `exec_run` also emit progress notifications (elapsed time and latest line) when the client supports them, and kill the entire process tree on cancellation.

```text
job_start   {"command": "make -C /srv/app test"}             -> {"id": "job-0123456789abcdef0123456789abcdef-1", "running": true, ...}
job_read    {"id": "job-0123456789abcdef0123456789abcdef-1", "offset": 0, "wait_sec": 20}     -> {"output": "...", "next_offset": 4096, ...}
job_read    {"id": "job-0123456789abcdef0123456789abcdef-1", "offset": 4096, "wait_sec": 20}  -> {"output": "...", "next_offset": 8192, "more": true, "status": {"running": false, "exit_code": 0}}
job_read    {"id": "job-0123456789abcdef0123456789abcdef-1", "offset": 8192, "wait_sec": 20}  -> {"output": "...", "next_offset": 9000, "more": false, "status": {"running": false, "exit_code": 0}}
```

A finished job can still return `more: true`. The agent keeps passing `next_offset` as `offset` until `status.running` is `false` and `more` is `false`.  
When `dropped` is not 0, output older than the buffer was dropped. It cannot be read again.

For interactive programs over pipes, the agent sets `stdin_open: true` on `job_start` and sends input via `job_write`.  
For programs requiring a terminal (`sudo`, `ssh`, or REPLs such as `python` and `psql`), it sets `pty: true`, waits for prompts with `until` in `job_read`, and sends input with `job_write`.

```text
job_start  {"command": "psql -h db.internal app", "pty": true}       -> {"id": "job-0123456789abcdef0123456789abcdef-2", "pty": true, ...}
job_read   {"id": "job-0123456789abcdef0123456789abcdef-2", "wait_sec": 20, "until": "Password.*: $"}  -> {"matched": true, ...}
job_write  {"id": "job-0123456789abcdef0123456789abcdef-2", "input": "********\n"}
job_read   {"id": "job-0123456789abcdef0123456789abcdef-2", "wait_sec": 20, "until": "app=> $"}        -> {"matched": true, ...}
job_write  {"id": "job-0123456789abcdef0123456789abcdef-2", "input": "select count(*) from users;\n"}
job_read   {"id": "job-0123456789abcdef0123456789abcdef-2", "wait_sec": 20, "idle_ms": 500}            -> {"output": " count \n-------\n  4213\n..."}
```

`job_stop` forcefully kills the job by default. On Linux, `signal` can send signals such as `interrupt` (in `pty` jobs, `interrupt` sends Ctrl-C on both Linux and Windows).

All running jobs terminate when the SSH session disconnects ([Runs only while connected](#runs-only-while-connected)). Check that jobs complete while you are connected.

### How processes end on disconnect

A disconnect is detected from the end of standard input and also from `SIGINT`, `SIGTERM`, and `SIGHUP` (the hangup of a session with a terminal), all with the same cleanup. On Unix, `SIGPIPE` is ignored, so a write to standard output or standard error after `sshd` has gone does not end `backscratcher` without the cleanup. Jobs are all told to end first and then waited for together.

On Linux, `backscratcher` records the process groups of the commands it starts and stops them on a normal disconnect or exit. On Windows, the Job Object stops the commands it started and their descendants when `backscratcher` exits.

When `backscratcher` itself ends abruptly (`kill -9`, for example), the same processes are stopped, including background processes such as `server &`. On Linux, a small watcher process (`bs-group-watch`), started with the first command, stops them; on Windows, the Job Object does. The watcher ends when `backscratcher` has ended.

The following processes may remain. Check with `proc_list` and `net_list_listeners` ([How processes are ended in the Development Guide](development.md#how-processes-are-ended)).

- On Linux, processes that leave their process group on their own, for example with `setsid` (they also remain on a normal disconnect).
- On Linux after an abrupt end, root processes started through a `sudo` that needs a password.
- On Linux, root processes left after a `sudo` inside a job has ended (they also remain on a normal disconnect).
- On Linux, background processes when the watcher is killed with `kill -9` at the same time (`pkill -9 -f backscratcher`, for example).
- Background processes after an abrupt end on Linux when the watcher is not available, and after any end (including a normal disconnect) on Windows when the Job Object is not available. `warning: commands may outlive backscratcher if it is killed` is then written to standard error.

### Transferring files

When registered with `bridge`, prompts such as "transfer local `dist/` to `/srv/app/dist` on the target" or "download `/var/log/app` into the local `logs/` directory" use `transfer_push` and `transfer_pull`.

- File data bypasses the agent context. It streams between `bridge` and `backscratcher` on the target in 256 KiB chunks into a temporary file, and the receiving side verifies its SHA-256 before renaming it to the final name.
- Free space on the target is checked before the transfer starts; if it is insufficient, nothing is written. When placing large files by other means, check the free space first with `available_bytes` of `fs_stat`.
- Identical files at the destination are skipped automatically, allowing repeated runs to act as a differential sync.
- Existing files with different content are skipped unless `overwrite: true` is set. `exclude` filters out patterns such as `.git` or `node_modules`, and transferred files keep their modification times and Linux executable bits.

Files accessible via HTTP/HTTPS from the target can be downloaded directly to a target path using `save_to` in `net_request_http`.

Without `bridge`, files can be transferred in chunks via `fs_read` (`content_encoding: base64` with `offset`) and `fs_write` (`content_encoding: base64`), though this passes data through the agent context and is practical only up to a few megabytes. With `fs_write`, write the first chunk with `mode: "overwrite"` and no `offset`, and the later chunks with `mode: "append"`. When the first chunk was written this way, an interrupted transfer can resume with `offset` at the `size` from `fs_stat`. A write with `offset` does not truncate the existing content and returns no `sha256`, so use it only to resume or to update part of a file, and check the SHA-256 with `fs_manifest` at the end.

### Port forwarding, HTTP proxy, name resolution, and remote IDEs

Even where SSH port forwarding (`-L`, `-R`, `-D`), outbound network access, or external DNS is unavailable, enabling the corresponding options on both `bridge` and the target provides network relaying and remote development environments over the existing SSH session's standard input and output:

- **[Port forwarding](port-forward.md)**: Supports local forwards (`--forward-local`), remote forwards (`--forward-remote`), SOCKS5 (`--forward-socks`), and dynamic forwards via `forward_open`.
- **[HTTP proxy through the client](client-proxy.md)**: Routes HTTP and HTTPS requests from proxy-aware target applications through the `bridge` network (`--proxy`, `--proxy-allow-host`, `--permit-proxy`).
- **[Client-side name resolution (remote-dns)](remote-dns.md)**: Relays `getaddrinfo` name resolution to `bridge` for Linux/glibc programs that resolve destination hostnames before connecting to the HTTP proxy (`--remote-dns`).
- **Deploying IDEs and coding agents to closed-network targets**: Combine file transfers, port forwarding, and the client proxy to [inject code-server](code-server.md) (opened in a local browser), connect local desktop VS Code via [VS Code Remote - SSH](vscode-remote-ssh.md), or run [CLI coding agents](coding-agents.md) on offline targets.

### Encodings and line endings

Even on Shift_JIS or EUC-JP targets, `backscratcher` converts text to and from UTF-8 on the target so the agent always works in UTF-8.

- Command output, file reads, and searches auto-detect UTF-8 and fall back to the target's default encoding when non-UTF-8 bytes are found.
- `fs_write` writes UTF-8 by default; specify `charset` to convert encoding and `newline` to normalize line endings.
- `fs_edit` preserves the original file's encoding, BOM, and line endings automatically. When overwriting an entire file with `fs_write`, pass the `charset`, `bom`, and `newline` values returned by `fs_read` to keep its format.

### Windows targets

- `exec_run` and `job_start` default to PowerShell. To use `cmd` syntax, pass `"shell": "cmd"` per call or start the server with `--windows-shell cmd`.
- PowerShell commands are encoded in base64, avoiding SSH and `cmd` quoting issues. Errors and warnings are returned as plain text (warnings on standard output).
- Shift_JIS output from `cmd` and native binaries is converted to UTF-8 automatically, with the source encoding reported in `stdout_charset`.
- `exec_sudo` is unavailable on Windows. Run privileged operations (service control, `HKLM` registry writes, etc.) from a `backscratcher` instance started under an administrator account.
- Dedicated tools handle Windows services (`svc_list`, `svc_status`, `svc_control`), Event Log (`log_query`), and registry keys (`reg_read`, `reg_write`, `reg_delete`).
- `pty` jobs use ConPTY (Windows 10 1809 / Windows Server 2019 or later).
- `job_stop`, `proc_kill`, and timeouts terminate processes directly through the Windows API (`TerminateProcess`); jobs, timeouts, and `proc_kill` with `tree: true` also terminate descendants.

#### MSVC Build Tools environment

If `cl`, `link`, `nmake`, or `msbuild` is missing and the build requires MSVC Build Tools, the agent asks the user which setup script to use before proposing `env_init`. For a typical installation, locate the installation with `vswhere.exe`, then run `VC\Auxiliary\Build\vcvars64.bat` with `shell: "cmd"` and `call`. Administrators can also have every connection import it automatically with the target startup options `--init-shell cmd --init-command "call ..."` ([Startup initialization](session-env.md#startup-initialization)).

```json
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","timeout_sec":120}
```

The environment applies to `exec_run` and `job_start` in the same connection. The working directory does not carry over, so the agent passes `cwd` to each build call. See [Session environment](session-env.md) for details.

#### Non-administrator connecting users

When the connecting user is not an administrator (Users or Power Users), deployment and the main tools still work. The SSH connection is a network logon, however, so Windows denies access to service management (SCM), the Event Log, and CIM/WMI. The same restriction applies to commands outside `backscratcher` (`sc.exe`, `Get-Service`, `Get-CimInstance`, `Get-Net*`, `taskkill`).

Table: What works for non-administrator connecting users

| Subject | Result for a non-administrator connecting user |
|---|---|
| Deployment (`deploy.sh`, the procedure in [Sending over SSH only](#sending-over-ssh-only)), `probe.sh` | Succeeds |
| `exec_run`, `job_start` (including ConPTY), file operations, `transfer_push` and `transfer_pull` | Succeeds |
| `job_stop`, `proc_kill`, termination on timeout | Succeeds (including descendants) |
| `proc_list`, `net_list_listeners`, `disk_list`, `reg_read`, `reg_write` and `reg_delete` on HKCU | Succeeds |
| `reg_write` on HKLM | Denied |
| `svc_list`, `svc_status`, `svc_control` | Denied (`open service control manager: Access is denied.`) |
| `log_query` | Denied, including `System` and `Application` |
| HTTP proxy through the client, local and remote forwards | Succeeds |
| Installing, starting, and stopping code-server | Succeeds |
| The `remote-dns` loopback DNS server | Succeeds. Routing the OS resolver to it (`--remote-dns-configure`, the manual procedure) needs administrator rights and is refused |

#### Connecting to Linux in WSL

To use a WSL 2 Linux distribution on a Windows target, run sshd inside WSL and connect with the Windows sshd as a jump host (ProxyJump); this is the recommended configuration. From the client, WSL is then an ordinary Linux SSH target, so the backscratcher-connect skill's scripts (`detect.sh`, `deploy.sh`, `probe.sh`) and registration steps work unchanged. It reuses the Windows sshd's public key authentication and does not expose a WSL port to the network.

```mermaid
flowchart LR
    Client["Client<br/>ssh (ProxyJump)"] -->|"SSH (22)"| WinSSHD["Windows sshd"]
    WinSSHD -->|"TCP forward<br/>127.0.0.1:2222"| WSLSSHD["sshd in WSL"]
    WSLSSHD --> BS["backscratcher (Linux)"]
```

Figure: Connection layout to WSL through Windows sshd

Prepare WSL as follows. Run the commands inside WSL as root. From the Windows target, you can run them with `wsl -d <distribution> -u root -- ...`.

1. Install `openssh-server` in WSL. If the target cannot reach the internet, start `backscratcher` inside WSL with `--permit-proxy`, allow only the package sources on `bridge` (for Ubuntu, `archive.ubuntu.com:80` and `security.ubuntu.com:80`), and run `apt-get install openssh-server`.
2. Set the listening port and authentication methods, and enable systemd.

   ```bash
   printf 'Port 2222\nPasswordAuthentication no\nKbdInteractiveAuthentication no\n' > /etc/ssh/sshd_config.d/10-backscratcher-wsl.conf
   printf '\n[boot]\nsystemd=true\n' >> /etc/wsl.conf
   ```

3. Put the public key in the connecting user's `~/.ssh/authorized_keys` (directory 700, file 600).
4. Stop WSL's automatic shutdown in `.wslconfig` in the Windows user's profile folder. By default the distribution stops about 15 seconds after the last session ends, and sshd stops listening with it.

   ```ini
   [general]
   instanceIdleTimeout=-1

   [wsl2]
   vmIdleTimeout=-1
   ```

5. After `wsl --shutdown`, start WSL once (`wsl -d <distribution> -- true`) and check that `systemctl is-active ssh.socket` reports `active`. Ubuntu 24.04 uses socket activation, so `ssh.socket` is generated from the `Port` value.
6. Obtain the WSL sshd host key (`/etc/ssh/ssh_host_ed25519_key.pub`) through the Windows target and add it to the client's known_hosts as `[127.0.0.1]:2222 ssh-ed25519 ...`.

An example `~/.ssh/config` on the client. The Windows sshd must have `AllowTcpForwarding` enabled (the default).

```text
Host win-target
    HostName 192.0.2.10
    User alice

Match host wsl-target exec "ssh -n win-target wsl.exe -d ubuntu --exec true"

Host wsl-target
    HostName 127.0.0.1
    Port 2222
    User alice
    ProxyJump win-target
```

From then on, treat `wsl-target` as an ordinary Linux target (for example `scripts/deploy.sh wsl-target linux-amd64`). The key points of this configuration:

- The `Match ... exec` line starts WSL on the Windows target on every connection to `wsl-target`. After Windows restarts, sshd does not listen until something starts WSL, so without this line the connection fails (`Connection closed by UNKNOWN port 65535`). It adds about 12 seconds when WSL is stopped and about 1 second when it is running. It leaves no autostart setting on Windows.
- The ssh inside `Match ... exec` does not inherit the `-F` given to the client ssh. When you pass the configuration file with `-F`, give the same `-F` to the ssh inside `exec` too. On a Windows client, use `/` as the path separator: the path ProxyJump hands to the jump ssh loses its `\` characters.
- Chaining the WSL start and `ssh -W` with `&&` in `ProxyCommand` does not work. OpenSSH prefixes `ProxyCommand` with `exec`, so the output of the first ssh is taken as the SSH stream.
- Set `HostName` to `127.0.0.1`, not `localhost`. In mirrored networking (`networkingMode=mirrored`), the WSL sshd does not answer connections from Windows to `::1` port 2222, so the connection fails when `localhost` resolves to `::1`. In NAT mode (the default), either form works.
- Restarting WSL empties `/tmp`, which removes `/tmp/backscratcher-<uid>/backscratcher` placed by `deploy.sh`. Run `deploy.sh` again, as after a Linux reboot.

In mirrored mode the WSL sshd also listens on the Windows IP addresses, but the Hyper-V firewall blocks direct connections from the network by default (WSL's `DefaultInboundAction` is `Block`). A direct connection needs an inbound allow rule created with `New-NetFirewallHyperVRule`, which is a setting that stays on Windows. ProxyJump does not need this rule.

If sshd cannot be set up, backscratcher can also be started through `wsl.exe` from the Windows sshd:

```bash
ssh -T win-target wsl -d ubuntu -- /home/alice/.local/bin/backscratcher --mcp
```

Standard input and output arrive intact on this route, but the skill's scripts do not work: the Windows `cmd` in between interprets `|`, `>`, and `&&` inside single quotes before passing them to `wsl.exe` (`sh -c 'a | b'` is split). Place files with `transfer_push` on the Windows side and copy them inside WSL from `/mnt/c/...`, and pass commands in double quotes or as base64.

## Troubleshooting

Table: Troubleshooting

| Symptom | Cause and remedy |
|---|---|
| Agent reports "cannot connect" or "server exited" | Run the registered command locally with `--version` to verify the SSH route and binary path, and confirm `--mcp` is included |
| JSON parse error during initialization | A shell startup file on the target writes to standard output ([how to check](#keep-the-target-shell-quiet)) |
| Connection hangs without responding | An SSH hop is waiting for a password or host key confirmation. Run `ssh hop1 ssh target` interactively once to record host keys, and add `BatchMode=yes` |
| Pseudo-terminal warning or corrupted line breaks | Pass `-T` to every `ssh` hop and check `RequestTTY` in `~/.ssh/config` |
| Server exits immediately with `open audit log` | The audit log directory is not writable. Pass a writable path with `--log-file` or disable logging with `--no-log` |
| `sudo: a password is required` | No `NOPASSWD` rule matches in `sudoers` ([Operations Guide](operations.md#configuring-sudo)). Pass the password via `password` in `exec_sudo` |
| Tool returns an error starting with `policy:` | Blocked by target startup options. Check active rules in `restrictions` of `sys_get_info` |
| Tool covered by `--confirm` fails with `cannot ask the user` | The agent client does not support MCP elicitation. Remove `--confirm` and use agent-side approval settings |
| `transfer_push` and `transfer_pull` are missing | Registered without `bridge`, or `bridge` runs with `--no-transfer`. When `fs_manifest` or `fs_read` is disabled on the target, the tools are not just left out: `bridge` prints an error at startup and exits |
| `bridge` exits with `remote backscratcher disconnected` | The underlying SSH session closed. Inspect the `ssh` error in the agent's MCP log (`bridge` standard error) |
| Command stops with `timed_out` | Increase `timeout_sec` (up to `--max-timeout`) or run the command as a background job with `job_start` |
| Garbled Japanese text | Check `console_charset` and `file_charset` in `sys_get_info`, and specify `output_charset` or `charset` explicitly when files or commands use a non-default encoding ([Encodings and line endings in the Tools Reference](tools.md#encodings-and-line-endings)) |
| `backscratcher.exe` is deleted or blocked on Windows | Antivirus false positive; configure an exclusion or sign the binary |
| Public key authentication fails for a Windows administrator | Windows OpenSSH reads public keys for `Administrators` group members from `C:\ProgramData\ssh\administrators_authorized_keys` |

If the issue persists, inspect the failed tool call and error message in the target's audit log ([Audit log in the Reference](reference.md#audit-log)).

## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Target tool selection | Verified | Automated tests (WSL, Oracle Linux 8.10, amd64, glibc 2.28, Go 1.27.5) |
| Windows target `detect.sh`, `deploy.sh` (new deployment, `up to date`, interrupted transfer leaving installed binary intact and no `.new`), `probe.sh` (options with spaces and `"`), and `backscratcher session` (`sys_get_info`, `exec_run`) over ProxyJump | Verified | Windows 11 (build 26300.9974, amd64) Hyper-V virtual machine, Windows PowerShell 5.1.26100, OpenSSH_for_Windows 9.5p2 (`DefaultShell` set to `cmd`, Windows PowerShell, and PowerShell 7.7.0) |
| Windows target stdin upload of ~13 MiB (matching SHA-256, delayed standard input) | Verified | Windows 11 Enterprise (build 26300, amd64), Windows PowerShell 5.1.26100, OpenSSH_for_Windows 9.5p2 |
| Local Windows `ssh -G` check, aligning config via `HOME=%USERPROFILE%`, and top-level `IgnoreUnknown WarnWeakCrypto` | Verified | Windows 11 (build 26300, amd64), Git for Windows OpenSSH_10.6p1 and OpenSSH_for_Windows 9.5p2 |
| Non-administrator Windows connecting users (Users only and Power Users) across tools, proxy, forwarding, code-server, and remote-dns | Verified | Windows 11 Enterprise (build 26300, amd64) virtual machine (same results for both configurations) |
| sshd in WSL with ProxyJump (NAT mode, `localhost`/`127.0.0.1`, reconnecting after `.wslconfig`), `Match ... exec` startup after Windows restart / `wsl --shutdown`, mirrored networking (`networkingMode=mirrored`), and route through `wsl.exe` | Verified | Windows 11 Enterprise (build 26300) Hyper-V virtual machine, WSL 3.0.3, Ubuntu 24.04 (systemd, openssh-server 9.6p1); client ssh: Git for Windows OpenSSH 10.6p1 and Windows OpenSSH 9.5p1 |
| Windows targets whose default shell is Git for Windows bash: `detect.sh` (second line `shell=unknown (<DefaultShell value>)`), `probe.sh` (including option value check), `deploy.sh`, `status.sh`, `uninstall.sh`, and connecting with `session start` | Verified | CI (`ssh-windows.test.sh` in the `ssh-windows` job). `windows-latest` (Windows Server 2025 Datacenter, 10.0.26100.33828), OpenSSH_for_Windows 9.5p2 (`DefaultShell` set to `C:\Program Files\Git\bin\bash.exe`). Git for Windows bash on the same runner connects to `127.0.0.1` |
| Nested routes with a Windows shell (cmd, Windows PowerShell 5.1, PowerShell 7, Git for Windows bash) as the jump host | Verified | CI (`ssh-windows.test.sh` in the `ssh-windows` job). `windows-latest` (Windows Server 2025 Datacenter, 10.0.26100.33828), OpenSSH_for_Windows 9.5p2. Cycling `DefaultShell` through the four shells over `HOST,HOST` (same sshd and shell for jump host and target), confirmed `probe.sh` and `BACKSCRATCHER_PROBE_INFO=1` (matching `--allow-path` containing a space, `"`, `'`, `$`, and `\`) against `backscratcher.exe` deployed directly. Jump-host ssh: OpenSSH_for_Windows 9.5p2 (cmd/PowerShell), OpenSSH 10.6p1 (Git for Windows bash). `detect.sh`, `deploy.sh`, `status.sh`, and `uninstall.sh` over nested routes are not checked |
| Nested routes with WSL 2 as the jump host or the target | Unverified | None |
| Automated tests of core tools and `bridge` on Linux (amd64, arm64), Windows Server 2025, and macOS (arm64, amd64) | Verified | Automated tests (`go test ./...`). CI (GitHub Actions `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) |
| SSH connections to arm64 and amd64 Linux (sshd in an Oracle Linux 10 container, OpenSSH 9.9p1) | Verified | CI (`ssh-e2e.test.sh` in the `skills` job, `ubuntu-24.04-arm` and `ubuntu-latest`). Runner's OpenSSH 9.6p1 client connects over a port published on `127.0.0.1` to sshd (OpenSSH 9.9p1) in an Oracle Linux 10.3 container on Docker Engine. Runs `detect.sh`, `deploy.sh`, `status.sh`, and `probe.sh`, and through `session start` calls `sys_get_info` (architecture `arm64` on `ubuntu-24.04-arm`), `exec_run`, `fs_write`/`fs_read`, `transfer_push` (1 MiB, matching SHA-256), `env_init` (seen by the next `exec_run`), a local forward with `forward_open`, the client HTTP proxy (one `curl` request to a local listener and `proxy_status`), and `--remote-dns` (`getent ahosts` and `dns_status`) |
| `probe.sh` option values containing spaces and quotes (`"`, `'`, `$`, `\`) reach `backscratcher` unchanged through `--args-b64` (bash, zsh, dash; direct routes and nested routes with one or two intermediate hops) | Verified | CI (`ssh-e2e.test.sh` in the `skills` job, `ubuntu-latest` and `ubuntu-24.04-arm`). `probe.sh` with `BACKSCRATCHER_PROBE_INFO=1` passes `--allow-path` as `--args-b64` built by the local `backscratcher` (same binary) over SSH, and `sys_get_info` reports the same path. Oracle Linux 10.3 (direct: bash, zsh / nested: bash → zsh, bash → zsh → zsh), Debian 13 (direct: dash / nested: dash → dash, dash → dash → dash); nested routes connect over loopback to a separate user in the same container |
| Replacement with `--args-b64` in `probe.sh` (unquoted options kept as is, consecutive quoted options combined into one `--args-b64`, `args decode` restores spaces, `"`, `'`, `$`, `\`, empty values, newlines, and non-ASCII), `NG:` and exit 1 without local `backscratcher`, exit 2 with `BACKSCRATCHER_PROBE_QUOTE`, and requests sent with/without `BACKSCRATCHER_PROBE_INFO` | Verified | Stub test (`tests/probe.test.sh`, test build as local `backscratcher`). `go test ./cmd/backscratcher` (WSL2 Oracle Linux 8.10, amd64, Go 1.27.4) and CI Oracle Linux 8, 9, and 10 containers (`ubuntu-latest` amd64, `ubuntu-24.04-arm` arm64) |
| Passing `probe.sh` values (targets with POSIX shells other than bash, zsh and dash, and routes with three or more intermediate hops) | Unverified | None |
| SSH connections and deployment to Windows Server 2025 (OpenSSH_for_Windows 9.5p2) | Verified | CI (`ssh-windows.test.sh` in the `ssh-windows` job). On `windows-latest` (Windows Server 2025 Datacenter, 10.0.26100.33828), OpenSSH_for_Windows 9.5p2 (`administrators_authorized_keys` holds the admin test key) accepts connections on `127.0.0.1` from Git for Windows OpenSSH 10.6p1 on the same runner. Cycling `DefaultShell` through unset (cmd), Windows PowerShell 5.1, PowerShell 7, and Git for Windows bash, each run executes `detect.sh`, `deploy.sh`, `status.sh`, `probe.sh`, and `uninstall.sh`, and via `session start` calls `sys_get_info`, `exec_run`, `fs_write`/`fs_read`, `env_init` (applied to the next `exec_run`), and a local forward with `forward_open` (one request to a local listener) |
| `probe.sh` option values containing spaces and quotes (`"`, `'`, `$`, `\`) reach `backscratcher` unchanged through `--args-b64` (cmd, Windows PowerShell 5.1, PowerShell 7, Git for Windows bash) | Verified | CI (`ssh-windows.test.sh` in the `ssh-windows` job, Windows Server 2025). `probe.sh` with `BACKSCRATCHER_PROBE_INFO=1` passes the same `--allow-path` value as `ssh-e2e.test.sh`, written identically across all shells, as `--args-b64` from the local `backscratcher.exe` (same binary); all four `DefaultShell` settings report the same path in `sys_get_info` (apart from the drive prefix and `\` separators replacing `/`) |
| Password-authenticated logon of a non-administrator connecting user (password saved with `backscratcher ssh` and `ssh-pass`): `detect.sh`, `deploy.sh`, `status.sh`, `probe.sh`, `uninstall.sh`, and `sys_get_info` and `exec_run` through `session start` | Verified | Windows 11 Enterprise (10.0.26300.9974) Hyper-V virtual machine, OpenSSH_for_Windows 9.5p2 (default shell cmd). A local user only in Users (Medium integrity level), reached from WSL2 (Oracle Linux 8.10, OpenSSH 8.0p1, `BACKSCRATCHER_SSH_ASKPASS_LEGACY=1`) with public key authentication off and password authentication. backscratcher v20261208.1.0 |
| Windows domain users, SSH connections and deployment procedures to arm64 Windows real machines, other OpenSSH versions | Unverified | None |
| `--persistent` (`deploy.sh`, `status.sh`, `uninstall.sh`: only the second location is used, combination with `REMOTE_PATH`, argument errors, the default locations of a Windows target) | Verified | Stub tests that stand in for the target with a local shell (`tests/deploy.test.sh`, `tests/deploy-targets.test.sh`, `tests/status.test.sh`, `tests/uninstall.test.sh`, `tests/target.test.sh`). `deploy.sh --persistent` → `status.sh --persistent` → `uninstall.sh --persistent` in `ssh-e2e.test.sh` (CI `ubuntu-latest` (amd64) and `ubuntu-24.04-arm` (arm64), sshd in an Oracle Linux 10 container) |
| Handling of the result of the 8.3 short-name conversion of a `%TEMP%` or `%LOCALAPPDATA%` with a space on a Windows target (use of the converted value, skipping a candidate without a short name, ending when no candidate is usable, one remote command) | Verified | Stub tests that stand in for the target with a local shell (`tests/target.test.sh`, `tests/deploy-targets.test.sh`). The stubs do not run the PowerShell script itself |
| `deploy.sh`, `status.sh`, `probe.sh` and `uninstall.sh` over SSH to a Windows user whose name contains a space (`BS Test`; default locations and `--persistent`) | Verified | CI (`ssh-windows-space.test.sh` in the `ssh-windows` job, Windows Server 2025, Windows PowerShell 5.1, default shell cmd). Creates local user `BS Test` with profile (groups `Users` and `openssh users` named in `AllowGroups` of `sshd_config`), logs on with public key authentication, and deploys, checks, and removes under `%TEMP%` and `%LOCALAPPDATA%\Programs` below the short name `C:\Users\BSTEST~1` of `C:\Users\BS Test`. Skips with `SKIPPED` and a warning when the runner cannot create the user or has no short names |
| Number of remote commands of `deploy.sh` on a Linux target (three: prepare, transfer, verify; SSH connections of `detect.sh`, `deploy.sh`, and `probe.sh` at most five for a first deployment and four when the same binary is already present), per-file transfer without `head -c`, cleanup after broken transfer, SHA-256 mismatch, or non-runnable binary | Verified | Stub tests that stand in for the target with a local shell (`tests/deploy.test.sh`, `tests/deploy-targets.test.sh`). `ssh-e2e.test.sh` counts SSH connections with a `BACKSCRATCHER_SSH` wrapper (CI `ubuntu-latest` (amd64) and `ubuntu-24.04-arm` (arm64), sshd in an Oracle Linux 10 container) |
| `uninstall.sh` (with and without `--purge`), `status.sh`, and the version display of `deploy.sh` | Verified | Stub tests (`tests/uninstall.test.sh`, `tests/status.test.sh`, `tests/deploy.test.sh`; `go test` and CI Oracle Linux 8, 9, and 10 containers (`ubuntu-latest` amd64, `ubuntu-24.04-arm` arm64)). `deploy.sh` → `status.sh` → `uninstall.sh` against Oracle Linux 8 and 10 containers on Podman 4.9.4 (rootless), with and without the remote DNS adapter |
| `deploy.sh` → `status.sh` → `probe.sh` → `uninstall.sh` (with and without `--purge`; a running `backscratcher.exe` gives `failed:` and exit status 1; without `--purge` the audit log stays; Japanese text in the failure reason) against a Windows target through an SSH route | Verified | Windows 11 Enterprise (10.0.26300, amd64, Japanese) in a Hyper-V virtual machine reached over SSH from WSL2, OpenSSH `sshd` (default shell cmd), Windows PowerShell 5.1. Nothing placed remains afterwards |
| Running on older systems (distributions with Linux kernel 3.x, Windows Server 2016, macOS 13) | Unverified | None |

## Limitations

- The Windows PowerShell standard-input upload procedure targets standard input over SSH; feeding standard input from a local file on the target is out of scope.
- On a Windows target whose sshd default shell is Windows PowerShell 5.1, when a startup option value is written directly in a registration that does not use `--args-b64`, a `"` inside the value reaches `backscratcher` only when written as `\"`. Values passed with `--args-b64` ([Passing options in Base64 (--args-b64)](reference.md#passing-options-in-base64---args-b64)), `probe.sh` (which passes values with `--args-b64`), and cmd, PowerShell 7 and Git for Windows bash need no such change.
- On Windows, a running `backscratcher.exe` cannot be overwritten in place ([Updating](#updating)).
- A Windows path with a space in `%TEMP%` or `%LOCALAPPDATA%` can be converted to a short name only when 8.3 names are enabled on the volume ([Notes for Windows targets](#notes-for-windows-targets)).
- The three remote commands of `deploy.sh` apply to a successful run on a Linux target. A failure path (a first candidate that fails and a second one that is tried, a transfer that breaks) takes more commands for the cleanup or the next candidate. The commands for a Windows target and those of `status.sh` and `uninstall.sh` are not reduced.
- On a target without `head -c`, the binary and the adapter are sent file by file, which adds one remote command.
- Non-administrator connecting users on Windows cannot run privileged operations such as `svc_control`, `log_query`, or `--remote-dns-configure`.
- On the route through `wsl.exe`, `backscratcher-connect` skill scripts cannot be used ([Connecting to Linux in WSL](#connecting-to-linux-in-wsl)).
- When the shell of a jump host is cmd or PowerShell, the next hop name and the command that `remote.sh` passes to it must consist only of letters, digits, `_@%+=:,./-`, and spaces. Text with other characters is passed in single quotes, which only a POSIX shell on the jump host reads correctly. Option values of `probe.sh` are passed with `--args-b64` and are not subject to this rule. On a cmd jump host, a part of the form `%NAME%` is replaced with the value of that environment variable. On a PowerShell jump host, a word that contains `,` (which may be read as an array) and a word that starts with `@` (splatting) may not be passed literally (not checked).
- `BACKSCRATCHER_SSH_OPTS` reaches the shell of each jump host as it is. Write it with characters that no jump host shell changes (use `/` as the separator of a Windows path).
