---
name: backscratcher-connect
description: Deploy, update, or verify backscratcher (an MCP server running on the SSH target or inside a podman, docker or Kubernetes container) over SSH or container exec, and prepare the agent registration command, or the backscratcher session command for agents that cannot use MCP. Use for requests such as "put backscratcher on target", "make target operable over MCP through hop1", "put backscratcher into the web container", or "update backscratcher".
---

# Preparing a backscratcher connection

Deploy `backscratcher` to the target machine or container, verify that it starts as an MCP server over the SSH route or container exec, and prepare how the agent connects to it: an MCP registration command, or, for agents that cannot use MCP, a `backscratcher session` command (the `backscratcher-cli` skill).  
Do not start the MCP server in this skill; the agent starts it after registration.

Below, `$SKILL` refers to the directory containing `SKILL.md` (`.agents/skills/backscratcher-connect` in the repository).

## Folder layout

| Path | Contents |
|---|---|
| `scripts/` | Scripts for route checks, environment detection, deployment, and startup verification |
| `bin/backscratcher-linux-amd64`, `bin/backscratcher-linux-arm64` | Linux executables |
| `bin/backscratcher-windows-amd64.exe`, `bin/backscratcher-windows-arm64.exe` | Windows executables |
| `bin/backscratcher-darwin-amd64`, `bin/backscratcher-darwin-arm64` | macOS executables (used locally for `backscratcher bridge`) |
| `bin/libbackscratcher_dns-linux-amd64.so`, `bin/libbackscratcher_dns-linux-arm64.so` | Remote DNS adapters built and tested by CI (release archives; `make dns-lib` builds the host architecture). `deploy.sh` places the matching one beside the Linux binary for [remote DNS](#optional-remote-dns) |
| `bin/VERSION` | Executable version |

Table: Folder layout

If `bin/` is missing or outdated, run `make dist` at the repository root (requires Go 1.26 or later; copies `dist/` to `bin/`).  
Without the repository, use `backscratcher-mcp-<version>/.agents/skills/backscratcher-connect/` from the GitHub Release archive `backscratcher-mcp-<version>-bin.zip` or `.tar.gz` (ask the user to obtain the archive).

## Scripts

No script uses SFTP or port forwarding.

| Script | Description |
|---|---|
| `remote.sh ROUTE COMMAND` | Runs `COMMAND` on the target over nested `ssh` hops (and `exec -i` into a container when the route ends with one) and forwards standard input |
| `detect.sh ROUTE` | Prints the target environment type (`linux-amd64`, `linux-arm64`, `windows-amd64`, `windows-arm64`); on Windows a second line names the default shell of `sshd` (`shell=cmd`, or `shell=powershell` for both Windows PowerShell and PowerShell 7 `pwsh`). macOS targets are rejected |
| `deploy.sh [--persistent] ROUTE TYPE [REMOTE_PATH]` | Transfers the `TYPE` executable from `bin/` over the route's standard input (on Windows, Windows PowerShell 5.1 reads it asynchronously, because synchronous reads stall on the pipe OpenSSH provides), verifies its SHA-256 on the temporary file before it replaces the target file (a transfer that was cut off or damaged is removed and an installed binary stays), and checks startup. Skips transfer if an identical file exists; removes the file if startup fails. Tries default locations in order when `REMOTE_PATH` is omitted (`--persistent`: only the second one). On a Linux target it takes three connections (prepare, transfer, verify). On glibc Linux targets, also places the remote DNS adapter beside it as `libbackscratcher_dns.so` and checks that the target can preload it |
| `status.sh [--persistent] ROUTE [REMOTE_PATH]` | Lists the version of the local bridge (`$BACKSCRATCHER_BRIDGE`, else `backscratcher` on `PATH`), `bin/VERSION`, and the version that the binary on the target reports with `--version`, and ends with `status: consistent` or `status: differs: ...` (also when the target binary has another SHA-256 than the one in `bin/`). Exit status 1 when nothing runs on the target. Changes nothing |
| `uninstall.sh [--purge] [--persistent] ROUTE [REMOTE_PATH]` | Removes what `deploy.sh` placed (binary, `.new` file, the DNS adapter, and the directory when it is empty and named `backscratcher*`); with `--purge` also the audit log files and the session state. Without `REMOTE_PATH` it cleans both default locations (`--persistent`: only the second one) |
| `ps.sh` | Helper sourced by `detect.sh`, `deploy.sh`, `status.sh` and `uninstall.sh`: `ps_encode` turns a PowerShell script into `powershell -NoProfile -NonInteractive -EncodedCommand <BASE64>`, which works whether the default shell of `sshd` on Windows is `cmd` or PowerShell (needs `iconv` and `base64` locally) |
| `target.sh` | Helper sourced by `deploy.sh`, `status.sh` and `uninstall.sh`: the check of a target path, the default install paths (on Windows, converted to 8.3 short names when the path has a space), and the target type to OS mapping |
| `probe.sh ROUTE REMOTE_PATH [OPTIONS...]` | Sends MCP `initialize` and `tools/list` requests to `backscratcher` on the target and verifies the responses. With `BACKSCRATCHER_PROBE_INFO=1` it also calls `sys_get_info` and prints the response |

Table: Scripts

Specify `ROUTE` as a comma-separated list of jump hosts and the target from the local side (for example `hop1,target`, or `target` for a direct connection).  
Host names defined in `~/.ssh/config` are supported. Each hop connects with `-T -o BatchMode=yes` (override with `BACKSCRATCHER_SSH_OPTS`).  
With `BACKSCRATCHER_SSH="/path/to/backscratcher ssh"`, the first hop runs through the `backscratcher ssh` wrapper with `-o BatchMode=no`, so passwords stored with `backscratcher ssh-pass` are used for it (see [SSH password authentication](#ssh-password-authentication)).  
A jump host's shell may be a POSIX `sh` compatible shell, cmd, or PowerShell. With cmd or PowerShell, the next hop name and the command must consist only of letters, digits, `_@%+=:,./-` and spaces (`remote.sh` single-quotes anything else, which only a POSIX shell reads); `probe.sh` passes option values with `--args-b64`, so they are not limited. `BACKSCRATCHER_SSH_OPTS` reaches each jump host's shell as it is.

On a Windows local machine the scripts run in the Git for Windows `sh`, whose `ssh` reads `$HOME/.ssh/config`; the registration command usually runs the Windows OpenSSH `ssh`, which reads `%USERPROFILE%\.ssh\config`. Before the route check, compare `ssh -G <host>` from both. If they differ, show the user the difference and ask them to align the files or `HOME` (see "The ssh and its configuration on a Windows client" in `docs/en/user-guide.md`); do not edit either file yourself.

The last element of `ROUTE` may be a container instead of an SSH host; see [Containers](#containers).

## Procedure

### Information needed

Determine the following items from the user's request and ask only about unclear items.

| Item | Example | Default |
|---|---|---|
| Route (`ROUTE`) | `hop1,target` | None (always confirm) |
| Location (`REMOTE_PATH`) | `/tmp/backscratcher-1000/backscratcher` | Omitted (`deploy.sh` tries default candidates in order). For a target that is used repeatedly or after a reboot, use `--persistent` |
| Registration name | `backscratcher-target` | `backscratcher-<target host name>` |
| `backscratcher` options | `--timeout 2m`, `--windows-shell cmd`, restriction options | None (unrestricted) |
| Whether to use `bridge` | Enables file transfer between the local machine and the target | Use `bridge` |
| SSH route proxy | Proxy host and port, proxy user name, password file path (never the password) | None. Ask when the user mentions a proxy; see [SSH route proxy](#ssh-route-proxy) |
| Password-authenticated hops | Which hops use password authentication, and whether the second hop is entered from the first hop with the first hop's key (nested) or by the client (`ProxyJump`) | None. Ask when the user mentions passwords; see [SSH password authentication](#ssh-password-authentication) |

Table: Information needed

The target is read-only by default: tools that change the target (`exec_run`, `fs_write`, `transfer_push` and so on) need the target option `--allow-write` after `--mcp`. Add `--allow-write` to the registration command when the user wants the agent to change files or run commands, and add other restriction options (such as `--tools` or `--allow-path`) only when requested by the user. See [Options](../../../docs/en/reference.md#options) and [Restrictions (policy)](../../../docs/en/reference.md#restrictions-policy) in `docs/en/reference.md` for the full list of target options and tool groups, and [Syntax](../../../docs/en/client.md#syntax) in `docs/en/client.md` for `bridge` options.

#### Location

To avoid modifying system directories on the target, place the binary in a user-owned temporary directory or under the home directory. When `REMOTE_PATH` is omitted, `deploy.sh` tries the following candidates in order.

| Target | 1. Temporary directory | 2. Home directory |
|---|---|---|
| Linux | `/tmp/backscratcher-<uid>/backscratcher` | `.local/bin/backscratcher` (relative to home) |
| Windows | `%TEMP%/backscratcher/backscratcher.exe` | `%LOCALAPPDATA%/Programs/backscratcher/backscratcher.exe` |

Table: Default locations

`--persistent` (`deploy.sh`, `status.sh`, `uninstall.sh`) uses only the second candidate and does not try the first. Use it for a target that you use repeatedly or after a reboot, because the first candidate is in a temporary directory that a reboot or cleanup may empty. `status.sh --persistent` and `uninstall.sh --persistent` look only at that location. With `REMOTE_PATH`, `--persistent` has no effect.

- If `/tmp` is mounted `noexec`, execution policies (such as AppLocker) block startup, directory permissions are unsafe, or the file system has less free space than the binary (about 12 MiB), `deploy.sh` falls back to the second candidate. The free space is checked before anything is written.
- The `/tmp` directory is created with mode `700` to prevent replacement by other users. Symbolic links, directories owned by other users, and directories writable by others are rejected. A group-writable directory is accepted only when its group is the user's primary group named after the user (the user private group of RHEL-family systems, where `umask 002` makes `~/.local/bin` mode `775`).
- Use system directories such as `/opt`, `/usr/local`, or `C:/` only when explicitly requested (`sudo` is not used).
- Files in `/tmp` and `%TEMP%` may be removed on reboot or by periodic cleanup (such as `systemd-tmpfiles`). If removed, rerun the deployment procedure (agent registration does not change).
- On Linux, if `/tmp/backscratcher-<uid>` is deleted, another local user could recreate it with a fake binary. On multi-user systems with untrusted users, specify `.local/bin/backscratcher` explicitly (`deploy.sh ROUTE TYPE .local/bin/backscratcher`).
- Use only letters, digits and `.`, `_`, `/`, `:`, `~`, `+`, `@`, `-` (and `\` on Windows) in the path, and do not start it with `-`. Other paths are skipped.
- If `%TEMP%` or `%LOCALAPPDATA%` on a Windows target contains a space (such as a space in the user name), the script converts it to its 8.3 short name (for example `C:/Users/TESTUS~1/...`) in the same PowerShell call, and the printed and registered path is the short-name form. A candidate that has no short name (the volume has 8.3 names disabled) is skipped with a message; give a path without spaces as `REMOTE_PATH` if both are skipped.
- `.local/bin/backscratcher` can be registered as a relative path because `sshd` starts commands in the user's home directory (avoid `~`, which the local shell would expand).

### Which proxy the user means

The documentation and skills distinguish three proxies (`docs/en/ssh-proxy.md` defines them):

| Term | What it is | Where it is configured |
|---|---|---|
| SSH route proxy | HTTP proxy that the SSH connection itself passes through (equivalent to the proxy settings of Tera Term) | `ProxyCommand` with `backscratcher connect` in the client's `~/.ssh/config` |
| Internet proxy | Client-side proxy that `bridge` uses to reach the internet | `HTTP_PROXY` / `HTTPS_PROXY` / `NO_PROXY` in the environment of `bridge` |
| Target relay proxy | Proxy on `127.0.0.1` of the target that relays to `bridge` | `--proxy` on `bridge`, `--permit-proxy` on the target ([Optional client HTTP proxy](#optional-client-http-proxy)) |

Table: Three proxies

If the user mentions a proxy without making clear which of these is meant, ask before changing anything. Show the three terms and where each is configured, and ask whether SSH itself passes through the proxy, whether the local machine needs it to reach the internet, and whether applications on the target need to reach the internet.

### SSH route proxy

When SSH from the local machine to the first hop must pass through an authenticated HTTP proxy (HTTP `CONNECT` with Basic or no authentication), see `docs/en/ssh-proxy.md`:

1. Ask for the proxy host and port, the proxy user name, and the password file path (default `~/.ssh/<name>.pass`; on Windows `%USERPROFILE%\.ssh\<name>.pass`). Never ask for the password itself, and never put it in a command line, a file you write, or the conversation.
2. Show the user a Host block for the first hop and let the user add it to `~/.ssh/config`; do not edit that file yourself. Use the absolute path of the local `backscratcher` binary (the same executable used for `bridge`), with `/` as the path separator on Windows:

    ```text
    Host target
        HostName 10.0.0.5
        ProxyCommand /home/alice/.local/bin/backscratcher connect -H alice@proxy.example.com:8080 --password-file /home/alice/.ssh/proxy.pass %h %p
        ServerAliveInterval 30
    ```

3. Ask the user to create the password file using the commands in "Creating a password file" of `docs/en/ssh-proxy.md`. `backscratcher connect` rejects files writable by other users.
4. Use the Host name in `ROUTE` and in the registration command; the scripts and registration command need no other changes. Only the section from the local machine to the first hop is supported (nested hops and `ProxyJump` after it work); proxies between later hops are not supported.
5. If the route check fails, inspect the `backscratcher connect:` line on standard error and follow the troubleshooting table in `docs/en/ssh-proxy.md`. A 407 response is final: do not retry with the same credentials, because repeated failures can lock the proxy account. Ask the user to check the password file instead.

`backscratcher connect` never reads `HTTP_PROXY`; configure the internet proxy and the SSH route proxy separately even when they use the same server.

### SSH password authentication

When a hop uses SSH password authentication (password or keyboard-interactive with a `Password:` prompt), see `docs/en/ssh-password.md`. The client's OpenSSH must be 8.5 or later (`ssh -V`); for earlier versions, point the user to "OpenSSH before 8.5" in that document and do not enable it yourself.

1. Decide the layout with the user:
    - **Layout A** (every password hop is authenticated by the client): later hops use `ProxyJump` in `~/.ssh/config`, and `ROUTE` is the target alone (for example `target2`). Nested routes cannot use stored passwords after the first hop.
    - **Layout B** (only the first hop uses a password; the second hop is entered with a key or hostbased authentication on the first hop): `ROUTE` is nested (for example `hop1,target3`). The client takes no part in the second hop's authentication.
2. Show the user the Host blocks and let the user add them to `~/.ssh/config`; do not edit that file yourself. Keep `NumberOfPasswordPrompts` at its default.
3. Ask the user to register the host keys by connecting once in a terminal (`ssh target2 true`), and to store each password with `backscratcher ssh-pass set USER@HOST` (`USER@HOST` as in the `USER@HOST's password:` prompt, after `HostName`). Never ask for the passwords, and never put them in a command line, a file you write, or the conversation. `backscratcher ssh-pass list` shows what is stored.
4. Run the scripts with `BACKSCRATCHER_SSH` set to the local `backscratcher` and `ssh`:

    ```bash
    export BACKSCRATCHER_SSH="/path/to/backscratcher ssh"
    "$SKILL"/scripts/remote.sh target2 true | od -c | head
    ```

5. In the registration command, do not give `-o BatchMode=yes` to the first `ssh` (it disables password authentication); keep it for `ssh` on jump hosts in layout B: `/path/to/backscratcher bridge -- ssh -T hop1 ssh -T -o BatchMode=yes target3 ...`. `bridge` passes the stored passwords to the `ssh` it starts.
6. If `backscratcher askpass: the stored password for USER@HOST was rejected` appears, the password is not sent again until replaced. Do not retry; ask the user to run `backscratcher ssh-pass set USER@HOST`.

### Checking the SSH route

```bash
"$SKILL"/scripts/remote.sh hop1,target true | od -c | head
```

- Empty output means the route is clean. On Windows targets `true` is not a `cmd` command; its error goes to standard error and the check still works.
- Any output means a shell startup file on a jump host or the target writes to standard output during non-interactive sessions, which corrupts MCP communication. Ask the user to silence non-interactive output in their startup file and stop (for bash, add `case $- in *i*) ;; *) return;; esac` at the top of `.bashrc`).
- On authentication errors (`Permission denied`, `Host key verification failed`), ask the user to configure passwordless SSH for each hop, or to store the passwords as in [SSH password authentication](#ssh-password-authentication), and stop.

### Detecting the target environment

```bash
"$SKILL"/scripts/detect.sh hop1,target
```

Pass the first line (for example `linux-amd64`) as `TYPE` in the next step. On Windows the second line names the default shell of `sshd` (`shell=cmd`, `shell=powershell` for Windows PowerShell and PowerShell 7, or `shell=unknown (...)` for another shell).  
macOS targets are not supported (`macOS targets are not supported: ...`): backscratcher runs on macOS only as the local `bridge`. If detection fails otherwise, ask the user for the OS and architecture.  
Verify that the corresponding binary exists in `$SKILL/bin/`. If missing, build or obtain it as described in [Folder layout](#folder-layout).

### Deploying the binary

Initial placement, replacement and removal work with the default read-only target: `deploy.sh` and `uninstall.sh` operate over SSH (or container exec) through `remote.sh` and never use MCP, so the target option `--allow-write` does not matter. Replacing `backscratcher` with MCP tools (`transfer_push`, `fs_remove` and so on) works only against a target started with `--allow-write`.

Before writing to the target, show the user the route, version (`bin/VERSION`), environment type, and target path, and obtain their consent.

```bash
"$SKILL"/scripts/deploy.sh hop1,target linux-amd64
```

The final line shows the version that the binary on the target reports with `--version`, not `bin/VERSION`; if they differ, `version differs: ...` goes to standard error (tell the user, and rebuild `bin/` or redeploy as needed).  
Use the path printed in `deployed: <location>` or `up to date: <location>` for subsequent steps and registration (the examples below use `/tmp/backscratcher-1000/backscratcher`).  
To specify a path explicitly, pass it as the third argument.

- `up to date`: An identical binary already exists; transfer was skipped.
- `deployed`: Transfer and SHA-256 verification succeeded.
- `could not install`: Placement at that path failed (when using default candidates, the script tries the next candidate).
- `could not determine %TEMP% and %LOCALAPPDATA%` (Windows): `powershell` did not run on the target (for example, it is blocked by policy). Ask the user to place the binary another way.
- `skipped <path>: the path may contain only ...`: The path has a character outside the allowed set or starts with `-`. Ask the user for another path.
- `unsafe directory (...)`: The parent directory is a symbolic link, is owned by another user, is writable by others, or is writable by a group that is not the user's private group. Ask the user for another location, or ask them to remove the write permission (`chmod g-w` or `chmod o-w`) if the directory is theirs.
- `cannot run`: The binary failed to start and was removed.
- `skipped %TEMP%: ...` / `skipped %LOCALAPPDATA%: ...` (Windows): the path has a space and the target has no short name for it. If both are skipped, the script ends with `no usable default location on the target`: ask the user for a path without spaces that they own and pass it as `REMOTE_PATH`.
- `no default location worked`: Ask the user for a writable user-owned path and rerun with it as the third argument.
- On Windows, a running `backscratcher.exe` cannot be overwritten. Disconnect the active agent session and rerun.

On Linux, a line about the remote DNS adapter precedes the final line. Keep it for [remote DNS](#optional-remote-dns); it never makes the deployment fail.

- `dns adapter deployed: <path>` / `dns adapter up to date: <path>`: The adapter is beside the binary and loads on the target. `<path>` is absolute; use it as `--remote-dns-library`.
- `dns adapter unavailable: no libbackscratcher_dns-<TYPE>.so in bin/`: `bin/` came from `make dist` alone. Use a release archive or run `make dns-lib` on a matching Linux machine, then rerun `deploy.sh`. Otherwise `--remote-dns` compiles the adapter on the target, which needs `cc` and glibc headers.
- `dns adapter unavailable: the target has no glibc`: The preload adapter cannot be used on this target (for example Alpine/musl). Remote DNS can still relay lookups through the loopback DNS server of `--remote-dns-listen` (see [Optional remote DNS](#optional-remote-dns)).
- `dns adapter unavailable: the target cannot preload it (...)`: The adapter was removed again. Report the loader message to the user; `--remote-dns` would need `cc` on the target.

### Checking startup

```bash
"$SKILL"/scripts/remote.sh hop1,target '/tmp/backscratcher-1000/backscratcher --version'
"$SKILL"/scripts/probe.sh hop1,target /tmp/backscratcher-1000/backscratcher
```

`status.sh hop1,target` lists the versions of the local bridge, `bin/VERSION` and the target, and ends with `status: consistent` or `status: differs: ...`. Run it also when the user asks whether the target is up to date.  
`probe.sh` printing `OK:` with tool names such as `sys_get_info` confirms the server works.  
If startup options will be used at registration, append the same options to `probe.sh` to verify them. Write them the same way for every target: values with spaces or quotes (or other characters such as `$` and `\`) are passed automatically with `--args-b64`, made by the local `backscratcher args encode` (`$BACKSCRATCHER_BRIDGE`, else `backscratcher` on `PATH`), so they reach the target unchanged whatever the login shells of the target and the hops are. Without a local `backscratcher`, such options stop `probe.sh` with `NG:`. It checks only that the options are accepted and does not wait for `--init-command` to finish. Set `BACKSCRATCHER_PROBE_INFO=1` to also call `sys_get_info` after `tools/list`; the response follows a `sys_get_info:` line, so you can check the values the options produced (for example `restrictions`).  
If `NG:` is printed, follow the error message.  
An `open audit log` error means the audit log path is not writable; specify a writable path with `--log-file` or disable logging with `--no-log`.

### Presenting the registration command

Choose how the agent connects:

- **MCP**: the agent can register MCP servers. Continue with this section.
- **Shell commands**: the agent cannot use MCP servers, for example because an organization policy disables them, but can run shell commands. Continue with the `backscratcher-cli` skill (`.agents/skills/backscratcher-cli`). Its `backscratcher session start` command takes the same options and COMMAND as the `bridge` registration below. The optional features at the end of this skill apply to it in the same way.

If it is unclear which applies, ask the user.

Present the registration command and configuration to the user; run registration commands only if the user asks.

Generate the text with `backscratcher register`, which only prints it (nothing is run or written):

```bash
backscratcher register --agent AGENT --name NAME [--bridge /path/to/backscratcher] [BRIDGE_OPTIONS] -- COMMAND [TARGET_OPTIONS]
backscratcher register --agent AGENT --name NAME [--bridge /path/to/backscratcher] --profile PROFILE
```

`AGENT` is `claude` (a `claude mcp add` command, quoted for the shell of this machine), `codex` (the `[mcp_servers.NAME]` table of `~/.codex/config.toml`), `copilot` (the `mcpServers` entry of Copilot CLI's `mcp-config.json`), `vscode` (the `servers` entry of `.vscode/mcp.json`), `agy` (the `mcpServers` entry of Antigravity) or `json` (a generic `{ "command", "args" }`). `COMMAND` is the nested `ssh -T` command up to `--mcp`; options after `--mcp` are target options, and when one holds a space, a quote, `$`, `\` or the like they are all written as one `--args-b64` value so that they reach the target unchanged. Without `--bridge` it registers the running `backscratcher`; pass the absolute path of the copy described below. With `--profile PROFILE` it registers `bridge --profile PROFILE` (see `backscratcher profile list`); the profile must exist. Use `json` when the agent is not listed. The `codex`, `copilot` and `agy` formats are unverified against those agents: tell the user to check the result against the agent's documentation.

Nested `ssh -T` commands start `backscratcher` on the target.  
By default, run `backscratcher bridge` locally in front of `ssh` to relay target tools and enable file transfer (`transfer_push`, `transfer_pull`).

For the local `bridge` binary, specify the absolute path of the matching executable in `$SKILL/bin/` (check with `uname -sm`: `backscratcher-linux-amd64` for Linux x86_64, `backscratcher-darwin-arm64` for macOS arm64, `.exe` for Windows). To keep the registered path stable across skill updates, copy the binary to `~/.local/bin/backscratcher` or a similar location first. Replace that copy whenever the skill's `bin/` is updated, and deploy the same version to the target: when the versions differ, the bridge prints `backscratcher: version mismatch: bridge <version>, target <version>; update both to the same release` and adds it to the instructions. Tell the user about such a notice and offer to update the side that is behind.

The examples below show what `register` prints. Claude Code (with `bridge`):

```bash
claude mcp add backscratcher-target -- /path/to/backscratcher bridge -- ssh -T -o BatchMode=yes hop1 ssh -T -o BatchMode=yes target /tmp/backscratcher-1000/backscratcher --mcp
```

Claude Code (without `bridge`):

```bash
claude mcp add backscratcher-target -- ssh -T -o BatchMode=yes hop1 ssh -T -o BatchMode=yes target /tmp/backscratcher-1000/backscratcher --mcp
```

JSON-configured agents such as VS Code (`.vscode/mcp.json`):

```json
{
  "servers": {
    "backscratcher-target": {
      "type": "stdio",
      "command": "/path/to/backscratcher",
      "args": ["bridge", "--", "ssh", "-T", "-o", "BatchMode=yes", "hop1", "ssh", "-T", "-o", "BatchMode=yes", "target", "/tmp/backscratcher-1000/backscratcher", "--mcp"]
    }
  }
}
```

Append target restriction options after `--mcp`. To restrict local transfer paths, add `--transfer-allow-path DIR` after `bridge`.

After registration, instruct the user to reload the MCP server in their agent (in Claude Code, run `/mcp` or restart) and verify that `sys_get_info` returns the target's host name and OS.

If build tools need a setup script (for example MSVC Build Tools on Windows or a project's `env.sh` on Linux), see "Optional build tool environment": the user may either fix it in the registration command with startup options, or call `env_init` after connecting. Do not add startup options unless the user asks for them.

## WSL on Windows targets

When the user wants to use Linux in WSL 2 on a Windows target, recommend running sshd inside WSL and reaching it with the Windows sshd as a ProxyJump host; WSL is then an ordinary Linux route and every script here works unchanged. Follow "Connecting to Linux in WSL" in `docs/en/user-guide.md` for the setup (port, systemd, `.wslconfig` idle timeouts, host key) and the client config: `HostName 127.0.0.1` (mirrored networking does not answer on `::1`) and a `Match host <wsl> exec "ssh -n <windows> wsl.exe -d <distribution> --exec true"` line, without which the connection fails after Windows restarts because WSL is not running. After WSL restarts `/tmp` is empty, so run `deploy.sh` again. Without sshd in WSL, `ssh -T <windows> wsl -d <distribution> -- <backscratcher> --mcp` works for registration, but `remote.sh`, `detect.sh`, `deploy.sh`, and `probe.sh` cannot target it (the Windows `cmd` hop interprets `|`, `>`, and `&&`); place the binary manually as that section describes.

## Containers

`backscratcher` can also run inside a running Linux container, reached via the container runtime's `exec -i` subcommand instead of SSH (see `docs/en/container.md`).

| Last `ROUTE` element | Command executed | Extra options (environment variable) |
|---|---|---|
| `podman:CONTAINER` | `podman exec -i ... CONTAINER sh -c COMMAND` | `BACKSCRATCHER_PODMAN_OPTS` (e.g. `--user dev`) |
| `docker:CONTAINER` | `docker exec -i ... CONTAINER sh -c COMMAND` | `BACKSCRATCHER_DOCKER_OPTS` (e.g. `--user dev`) |
| `kubectl:POD` | `kubectl exec -i ... POD -- sh -c COMMAND` | `BACKSCRATCHER_KUBECTL_OPTS` (e.g. `-n app -c web`) |

Table: Container route elements

- Examples: `podman:web` (a container on the local machine), `hop1,podman:web` (a container on `hop1`). A container element is allowed only as the final element of `ROUTE`.
- `podman` is verified on a real environment; `docker` is verified via Podman's Docker-compatible CLI; Docker Engine and `kubectl` are CI-verified (see `docs/en/container.md`). Windows containers are not supported.
- The deployment scripts (`detect.sh`, `deploy.sh`, `probe.sh`) work unchanged. Skip SSH-specific checks (shell startup files and SSH authentication). Default installation paths inside the container are `/tmp/backscratcher-<uid>/backscratcher`, followed by `.local/bin/backscratcher`.
- The container must provide `sh` and basic utilities (`uname`, `id`, `dirname`, `ls`, `sha256sum`, `mkdir`, `chmod`, `mv`, `cat`, `rm`). For containers without a shell (such as distroless images), the scripts cannot be used; show the user the manual `podman cp` / `docker cp` steps in `docs/en/container.md` (`kubectl cp` requires `tar` inside the container).
- Files placed inside a container are lost when the container is recreated (though preserved across restarts); rerun deployment after recreation.

Registration commands start `backscratcher` directly with `exec -i` (always pass `-i` and never `-t`, as allocating a TTY corrupts the JSON-RPC stream). Include the same extra runtime options used in the route:

```bash
claude mcp add backscratcher-web -- /path/to/backscratcher bridge -- podman exec -i web /tmp/backscratcher-0/backscratcher --mcp
claude mcp add backscratcher-web -- /path/to/backscratcher bridge -- docker exec -i --user dev web /tmp/backscratcher-1000/backscratcher --mcp
claude mcp add backscratcher-web -- /path/to/backscratcher bridge -- kubectl exec -i -n app -c web web-0 -- /tmp/backscratcher-1000/backscratcher --mcp
claude mcp add backscratcher-web -- /path/to/backscratcher bridge -- ssh -T -o BatchMode=yes hop1 podman exec -i web /tmp/backscratcher-0/backscratcher --mcp
```

## Uninstalling

`uninstall.sh` works with the default read-only target, because it runs over SSH and not through MCP.

When asked to remove `backscratcher`, run `uninstall.sh` instead of building `rm` or `Remove-Item` commands yourself:

```bash
"$SKILL"/scripts/uninstall.sh hop1,target
```

- Pass the path given to `deploy.sh` as `REMOTE_PATH`, or `--persistent` if `deploy.sh --persistent` placed it; without either, both default locations are cleaned (`/tmp/backscratcher-<uid>/`, `.local/bin/backscratcher` on Linux; `%TEMP%/backscratcher/`, `%LOCALAPPDATA%/Programs/backscratcher/` on Windows).
- It removes the binary, a leftover `.new` file, the remote DNS adapter (Linux), and the directory when it is empty and its name starts with `backscratcher`. The audit log and the session state stay.
- Ask the user whether to delete the audit log and the session state too, and add `--purge` only if they agree. Audit logs that `--log-file` put elsewhere are not removed; ask where they are.
- It prints `removed:`, `failed:` and `kept` lines. `failed:` (exit status 1) on Windows usually means a running `backscratcher.exe`: close the agent connection and run it again. `kept (not a backscratcher binary)` means `REMOTE_PATH` points at another program; check the path with the user.
- Check the result with `status.sh` (it reports `not installed`), and show how to unregister the server from the agent (`claude mcp remove <name>` in Claude Code).

## Report

When finished, report the following items together:

- Route and target environment type
- Installation path, version, SHA-256, and whether the binary was newly deployed (`deployed`) or already current (`up to date`)
- On Linux, the `dns adapter` result (path, or why it is unavailable)
- `probe.sh` result (version and number of published tools)
- Registration command (with or without `bridge` and any restriction options) and how to reload the MCP server, or, without MCP, the `backscratcher session start` command and the session state (`backscratcher-cli` skill)
- If used, the startup options (`--init-shell`, `--init-command`, `--init-timeout`) and `session_env` (`state`, `source`), or the `env_init` result (`applied`, `added`, `changed`); variable names only, never values

## Optional client HTTP proxy

When proxy-aware programs on the target need outbound HTTP/HTTPS access through the local client network (the target relay proxy), see `docs/en/client-proxy.md`. If the local machine itself reaches the internet through a proxy, also set `HTTPS_PROXY` (the internet proxy) in the environment of `bridge`, for example with `claude mcp add -e HTTPS_PROXY=...` (or the `env` field of a JSON configuration); warn the user that credentials in that URL remain in plain text in the agent's MCP configuration. Pass `--permit-proxy` to the target `backscratcher` and `--proxy` with explicit `--proxy-allow-host HOST[:PORT]` rules to `bridge`. Traffic is multiplexed over the existing SSH stdio stream without SSH port forwarding. Use `proxy_status` to diagnose denied requests, and never broaden user-approved host rules autonomously. `sys_get_info` reports the path to the user-only credential URL file (`proxy_url_file`); never print or paste its contents. Leave this feature disabled unless requested by the user.

## Optional remote DNS

When the user asks for client-side name resolution on a Linux target (for example a CLI that fails with `failed to lookup address information` on a target without DNS), see `docs/en/remote-dns.md`. The user does not need to build or transfer anything: use the adapter that `deploy.sh` placed and reported (`dns adapter deployed: <path>` or `up to date`).

- Add `--remote-dns` to `bridge` (before `--`).
- Add `--remote-dns --remote-dns-library <path>` after `--mcp`, with `<path>` copied from the `dns adapter` line.
- If the adapter is unavailable because `bin/` lacks it, the target may still compile one: add only `--remote-dns` on both ends if the target has `cc` (check with `remote.sh ROUTE 'command -v cc'`). Otherwise explain the reason from the `dns adapter` line and leave remote DNS disabled.
- `bridge` is required. Do not pass `--remote-dns` options to `probe.sh` (without a bridge, startup stops with `bridge must enable --remote-dns`); probe without them.
- Redeploying with `deploy.sh` updates the adapter at the same path, so registration does not change.

```bash
claude mcp add backscratcher-target -- /path/to/backscratcher bridge --remote-dns -- ssh -T -o BatchMode=yes target /tmp/backscratcher-1000/backscratcher --mcp --remote-dns --remote-dns-library /tmp/backscratcher-1000/libbackscratcher_dns.so
```

After reloading, verify that `sys_get_info` reports `remote_dns: true`. Remote DNS permits arbitrary client-side lookups independently of HTTP proxy rules. Leave it disabled unless requested by the user.

A Linux target that cannot use the adapter (musl such as Alpine, no `cc`, an unusable library) continues without it and reports the reason in `sys_get_info` (`remote_dns_adapter_error`; `remote_dns_inactive: true` when nothing relays lookups); `--remote-dns-require` makes it stop at startup instead. To relay lookups there, add `--remote-dns-listen 127.0.0.1:53` after `--mcp`. As root, `--remote-dns-configure` also rewrites `/etc/resolv.conf` in place so every program on the target resolves through the bridge (it is restored on exit if nothing else changed it, and after a kill at the next start with the option or by `backscratcher remote-dns cleanup`); ask the user and obtain explicit approval first, as for Windows below. Without root, point each program at the listen address (for example Node.js `dns.setServers`). See "Linux targets where the adapter does not work" in `docs/en/remote-dns.md`.

Windows targets have no adapter. Add `--remote-dns --remote-dns-listen 127.0.0.1:53` after `--mcp` (and `--remote-dns` to `bridge`); `sys_get_info` then reports `remote_dns_listen`. The OS resolver uses this loopback DNS server only through an NRPT rule, and Windows `getaddrinfo` also needs an IPv4 default route; both change name resolution for the whole machine (see "Windows targets" in `docs/en/remote-dns.md`). `--remote-dns-configure` makes backscratcher add the rule (and a loopback default route when there is no IPv4 default route) at startup and remove them on exit. Both are volatile: the rule lives in a volatile registry key and the route in the ActiveStore, so nothing is written to disk and a restart clears them. If the target backscratcher is killed, they remain until the next start with the option cleans them up or the machine restarts.

Before adding `--remote-dns-configure` to a registration, or running the manual NRPT or route commands through `exec_run`, ask the user and obtain explicit approval. Tell them that while the settings exist they change name resolution for every user and service on the target machine (lookups by OS services such as Windows Defender and Windows Update are relayed to the client network too), which settings are added, and that they remain until the next start or a restart if backscratcher is killed. Use the volatile manual procedure in `docs/en/remote-dns.md`, never `Add-DnsClientNrptRule`, which writes a persistent rule. Never add the option or run those commands on your own judgment, and do not treat approval for an earlier session or another target as approval. Without approval, register without `--remote-dns-configure` and only show the user the manual procedure. The option needs an administrator connecting with an elevated token (the default for administrators over Windows OpenSSH public key authentication). After connecting, verify `remote_dns_configured` in `sys_get_info`.

```bash
claude mcp add backscratcher-target -- /path/to/backscratcher bridge --remote-dns -- ssh -T -o BatchMode=yes target C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe --mcp --remote-dns --remote-dns-listen 127.0.0.1:53 --remote-dns-configure
```

## Optional port forwarding

When the user asks for port forwarding in an environment where SSH port forwarding is unavailable, see `docs/en/port-forward.md`. Pass `--forward-local [BIND:]PORT:HOST:HOSTPORT` (listen locally, connect from the target), `--forward-remote` (listen on the target, connect from the client), or `--forward-socks [BIND:]PORT` (with `--forward-local-allow-host` rules) to `bridge`. Add `--forward-local-allow-host` or `--forward-remote-allow-host HOST[:PORT]` when the agent should be able to open forwards dynamically with `forward_open`. The target must also permit each direction with `--permit-forward-local` or `--permit-forward-remote`. Listeners bind to loopback only and do not authenticate local connections. Use `forward_status` to diagnose issues, and never broaden user-approved rules autonomously. Leave port forwarding disabled unless requested by the user.

## Optional code-server

When the user wants to run code-server (VS Code in the browser) on the target, use the `backscratcher-code-server` skill (`.agents/skills/backscratcher-code-server`). Its registration command requires `--allow-write` and `--permit-forward-local` on the target and `--forward-local-allow-host '127.0.0.1:80[0-7]?'` on `bridge` (code-server binds to the first free port in `8000`–`8079`); see `docs/en/code-server.md`.

## Optional build tool environment

When the user wants to build on the target with a toolchain that needs a setup script (MSVC Build Tools on Windows, or a project's `env.sh` on Linux), there are two ways:

- **Startup option** (the administrator fixes the environment): append `--init-command` (and optionally `--init-shell`, `--init-timeout`) after `--mcp` in the registration command, for example `--init-shell cmd --init-command "call C:\tools\setup-msvc.cmd"`. Quote the value for each shell it passes through (every `ssh -T` hop and the target's login shell; in JSON `args`, give it as one element). backscratcher runs it in the background once the client connects; `exec_run`, `job_start`, `env_init` and `env_clear` wait for it. Do not put secrets in it: the command line of `backscratcher` is visible in the target's process list.
- **After connecting**: call `env_init` once (with `backscratcher call env_init` through `backscratcher-cli`).

First check `sys_get_info`'s `session_env`. `state` is `initializing` while the startup setup runs, `failed` if it failed (tell the user the reason; a successful `env_init` or `env_clear` recovers if they are exposed, otherwise the server must be restarted with a corrected option), and `ready` otherwise; `source` is `startup` or `env_init`. If the needed environment is already initialized and sufficient, do not propose setup again. Never guess a script path. Ask the user which script to use, name the shell and exact command, and wait for agreement before calling `env_init`.

Propose it to the user instead of running it on your own:

> `cl` is not on PATH on this Windows target. Visual Studio Build Tools is installed (found with vswhere). Shall I run `call "...\VC\Auxiliary\Build\vcvars64.bat"` with `env_init` (shell `cmd`)? Later `exec_run` calls, in any shell or with `argv`, will then see that environment until `env_clear`.

- The environment lives as long as the connection (one `backscratcher --mcp` process) and is shared by every call that uses it. `env_init` replaces it (including one set at startup); `env_clear` removes it.
- Only environment variables carry over. Pass the project directory as `cwd` of `exec_run`.
- `env_init` runs an arbitrary command, so it is subject to the same restrictions as `exec_run` (`--allow-command`, `--confirm`, and the default read-only mode without `--allow-write`). The startup option is administrator configuration and is not subject to them (only `--unset-env` and `--redact` apply). Changing `PATH` can make an `--allow-command` name point to another program.
- `probe.sh` checks that the startup options are accepted; it does not wait for the initialization. Check `session_env` after connecting.

