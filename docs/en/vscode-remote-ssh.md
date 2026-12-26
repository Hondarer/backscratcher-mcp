# Using a target with VS Code Remote - SSH

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/vscode-remote-ssh.md](../ja/vscode-remote-ssh.md)) is the single source of truth (SSOT) and takes precedence if they differ.

This guide describes how to edit files on a Linux `backscratcher` target from your local VS Code (the Remote - SSH extension), and how to use its terminal and Copilot Chat there.  
It also works when the target is in a closed network without internet access.

The procedure is packaged as the `backscratcher-vscode-remote-ssh` skill (`.agents/skills/backscratcher-vscode-remote-ssh/`), which an agent runs with the MCP tools.  
This guide covers the architecture, preparation, what is placed on the target, version updates, and limitations.  
Because placement uses `transfer_push` and `exec_run`, start the target with `--allow-write` (it cannot be performed on a default read-only target).

To use VS Code in a browser instead, or when the target is Windows, a container without `/usr/sbin/sshd`, or requires automatic shutdown on MCP disconnect or [`remote-dns`](remote-dns.md), see [Injecting code-server](code-server.md).

## Use cases

- Edit a target from your local VS Code when the target's system sshd forbids port forwarding or scp (sftp), so that Remote - SSH cannot connect to it directly.
- Place the VS Code Server from the client on a target that cannot reach the internet.
- Use the Copilot Chat built into VS Code on the target's files and terminal (traffic goes through the client's network).

> [!IMPORTANT]
> This setup starts a second sshd with the target user's privileges and uses that inner SSH to work around the system sshd policy (forbidden forwarding or scp). The inner sshd provides a shell and port forwarding, so `backscratcher` restrictions (the read-only mode, `--allow-command`, `--allow-path`, and so on) do not apply to it, and its actions are not recorded in the `backscratcher` audit log. Use it only where the target's administrator permits it.

## Architecture

```mermaid
sequenceDiagram
    participant V as VS Code (Remote - SSH)
    participant A as Agent and bridge (client)
    participant T as Target (backscratcher)
    participant S as Inner sshd (127.0.0.1:2222)
    A->>A: fetch (CLI and server of the client commit, SHA-256 verified)
    A->>T: transfer_push, exec_run: place.sh (placement and version pinning)
    A->>T: exec_run: authorize.sh add (register the public key)
    A->>T: job_start: start.sh (cleanup, regenerate the config, start sshd)
    T->>S: sshd -D
    A->>A: forward_open (local LISTEN_PORT -> target 127.0.0.1:2222)
    V->>S: SSH (dedicated key, through the local forward)
    S->>T: VS Code Server (placed version)
```

Figure: Connection flow with VS Code Remote - SSH

- The inner sshd listens only on `127.0.0.1:2222` on the target. The client reaches it through `backscratcher` [port forwarding](port-forward.md).
- The VS Code CLI and server of the client's commit are fetched on the client, verified by SHA-256, and transferred. The target verifies the same values again before placing them. Nothing is downloaded on the target.
- Target traffic (Copilot Chat, the Marketplace, and so on) goes through the client's network only when the [HTTP proxy through the client](client-proxy.md) is used.

## Requirements

Table: Requirements

| Item | Requirement |
| --- | --- |
| Target | Linux (glibc), x64 or arm64 (arm64 is unverified). Musl environments (such as Alpine) are not supported |
| Target commands | `/usr/sbin/sshd` and `ssh-keygen` (OpenSSH server package), `tar`, `gzip`, `sha256sum`, `df`, `ps` (procps; `status.sh` uses it). The scripts find processes by reading `/proc`, so `pgrep` and `pkill` are not needed. The system sshd does not need to run, and no root privileges are needed |
| Target free space | About 1 GiB per version (226 MiB transferred and 675 MiB extracted) |
| Machine running VS Code | VS Code, the Remote - SSH extension, and the OpenSSH client (`ssh`, `ssh-keygen`) |
| Fetching on the client | Linux and macOS: `curl` and `sha256sum` (or `shasum`). Windows: Windows PowerShell 5.1 or later |

The machine running the agent and bridge may differ from the machine running VS Code (for example, VS Code on Windows and the agent in WSL).  
The machine running VS Code must reach the local forward on `127.0.0.1`; with WSL2, WSL's localhost forwarding provides this.

## Preparation (registration command)

The skill uses port forwarding and file transfer.  
The registration command needs these options:

Table: Required options

| Side | Option |
| --- | --- |
| Target | `--allow-write`, `--permit-forward-local` (also allow `127.0.0.1:2222` if the target uses `--allow-host`) |
| bridge | `--forward-local-allow-host '127.0.0.1:2222'` |

```text
backscratcher bridge --forward-local-allow-host '127.0.0.1:2222' -- ssh -T target /path/to/backscratcher --mcp --allow-write --permit-forward-local
```

To use Copilot Chat and similar services, also add the options in [Traffic through the proxy](#traffic-through-the-proxy).

## Procedure overview

The skill proceeds in this order.  
`SKILL.md` has the detailed steps.

1. **Check prerequisites**: the target OS, CPU, the presence of `sshd`, and the registration command options.
2. **Find the commit**: run `code --version` on the machine running VS Code and take the commit (40 hex digits) on the second line.
3. **Fetch (client)**: `scripts/client/fetch.sh COMMIT ARCH` (Windows: `fetch.ps1`) fetches the CLI and server into `packages/<COMMIT>-<ARCH>/`. A folder that already verifies is not fetched again.
4. **Place (target)**: the agent sends the scripts and the distribution (together, the kit) with `transfer_push` and places them with `place.sh`. Then the agent deletes the distribution in the kit.
5. **Register the key (first time per VS Code machine)**: register it in this order.
    1. On the machine running VS Code, run `ssh-key.sh key NAME` to print the public key.
    2. Register the printed public key on the target with `authorize.sh add`. It prints the host key of the inner sshd.
    3. On the machine running VS Code, pass the printed host key to `ssh-key.sh trust`. It writes known_hosts and prints the Host block.
    4. The user adds the printed Host block to `~/.ssh/config` ([SSH configuration](#ssh-configuration)).
6. **Start (every backscratcher session)**: start `start.sh` with `job_start`, and use `forward_open` to forward the local `LISTEN_PORT` (default 42222) to `127.0.0.1:2222` on the target.
7. **Connect**: in VS Code, connect to `backscratcher-vscode-NAME` with "Remote-SSH: Connect to Host...". After connecting, check the version pinning with `status.sh`.
8. **End**: before the session ends, stop the VS Code Server with `cleanup.sh`.

Keys are registered per machine running VS Code. The keys already registered for other machines stay, so several machines can use the same target.  
`authorize.sh list` prints the registered keys and the host key, and `authorize.sh remove` removes the key of a machine no longer used.

### SSH configuration

`ssh-key.sh trust` (Windows: `ssh-key.ps1 trust`) prints a Host block like the following.  
The user adds it to `~/.ssh/config`; the script does not modify `~/.ssh/config`.

```text
Host backscratcher-vscode-NAME
    HostName 127.0.0.1
    Port 42222
    User <target user>
    IdentityFile ~/.ssh/backscratcher-vscode-NAME_ed25519
    IdentitiesOnly yes
    UserKnownHostsFile ~/.ssh/backscratcher-vscode-NAME_known_hosts
    StrictHostKeyChecking yes
```

- The key and known_hosts are dedicated files per target and do not mix with other SSH settings.
- known_hosts records the host as `[127.0.0.1]:<LISTEN_PORT>`. Run `ssh-key.sh trust` again when `LISTEN_PORT` changes.
- Adding `{"backscratcher-vscode-NAME": "linux"}` to the VS Code setting `remote.SSH.remotePlatform` skips the platform prompt on every connection.
- On Windows, Remote - SSH uses the first `ssh.exe` found on `PATH` and the configuration files that `ssh` reads. If another `ssh.exe`, such as the one of Git for Windows, comes before Windows OpenSSH, the added Host block is not read and the connection fails with `Could not resolve hostname`. Run `ssh -G backscratcher-vscode-NAME` in PowerShell and check that it prints `hostname 127.0.0.1` and `port <LISTEN_PORT>`. If it does not, set the VS Code setting `remote.SSH.path` to `C:\Windows\System32\OpenSSH\ssh.exe`.
- When you connect from the VS Code Agents window, it builds the list of hosts from `%USERPROFILE%\.ssh\config` (`~/.ssh/config` on other OSes) and resolves each Host with `ssh -G` of the first `ssh` found on `PATH`. This path does not use `remote.SSH.path`.
    - If there is more than one `ssh`, check the order on `PATH` and the configuration file that the first `ssh` reads (`.ssh/config` under that `ssh`'s `HOME`). `where.exe ssh` in PowerShell lists the `ssh` programs in `PATH` order (the `PATH` that matters is the one VS Code was started with).
    - If that file is not `%USERPROFILE%\.ssh\config`, put the same Host block there too, and write `IdentityFile` and `UserKnownHostsFile` as absolute paths, because `~` in `UserKnownHostsFile` expands to that `ssh`'s `HOME`. Check it by running `ssh -G backscratcher-vscode-NAME` with the first `ssh` on `PATH`.

## What is placed on the target

The following is placed on the target.

Table: What is placed on the target

| Path | Contents |
| --- | --- |
| `~/.vscode-server/code-<COMMIT>` | Wrapper that starts the CLI and pins the agent host to this commit ([Version pinning](#version-pinning)) |
| `~/.vscode-server/backscratcher-cli/code-<COMMIT>` | The CLI itself (`cli-alpine-<ARCH>`; statically linked, so it also runs on glibc systems) |
| `~/.vscode-server/cli/servers/Stable-<COMMIT>/server/` | The server (`server-linux-<ARCH>` extracted) |
| `~/.vscode-server/cli/servers/lru.json` | List of placed versions. The first entry is the version placed last or the one the agent host used last |
| `~/.vscode-server/extensions/`, `~/.vscode-server/data/` | Extensions and user data (created by the VS Code Server) |
| `~/.local/share/backscratcher-vscode-remote-ssh/kit/` | Scripts (`scripts/linux/` and the shared helpers in `scripts/lib/`) and transferred distributions |
| `~/.local/share/backscratcher-vscode-remote-ssh/sshd/` | Inner sshd configuration, host key, and `authorized_keys` (directory mode 700, files 600) |

When `place.sh` places a version that is already placed, it keeps the server and rewrites only the wrapper and the CLI, so it can run while that version's server is running.

### Inner sshd configuration

`start.sh` regenerates the following configuration in every backscratcher session.  
It checks the file with `sshd -t` before replacing the previous one.

- `ListenAddress 127.0.0.1`, `Port 2222` (change it with the environment variable `BSVR_SSHD_PORT`)
- `AllowUsers <target user>`, public key authentication only (`PasswordAuthentication no`, `KbdInteractiveAuthentication no`)
- `AllowTcpForwarding local`, `AllowStreamLocalForwarding local` (Remote - SSH uses them to reach the server)
- Agent forwarding, X11 forwarding, tunnels, `GatewayPorts`, `PermitUserEnvironment`: disabled
- `Subsystem sftp`: not configured (sftp and scp in SFTP mode are refused)
- `StrictModes yes`: public key authentication is accepted only when the owner and mode of every directory from the one holding the key file up to the home directory meet the conditions ([Directory permission checks](#directory-permission-checks))
- `SetEnv`: the skill's mark `BACKSCRATCHER_VSCODE_SKILL=1` ([Telling ordinary connections apart](#telling-ordinary-connections-apart)), and the proxy variables when the proxy is used ([Traffic through the proxy](#traffic-through-the-proxy))

sshd clears the environment when it creates an SSH session, so the `job_start` environment does not reach the VS Code Server. Required variables are passed with `SetEnv`.

### Directory permission checks

The inner sshd (`StrictModes yes`) accepts public key authentication only when every directory from the one holding the key file (`authorized_keys`) up to the home directory is owned by the user or root and is not writable by the group or others.  
A user private group is no exception.

To keep public key authentication from being refused, the scripts behave as follows.

- **The skill's directories** (`~/.local/share/backscratcher-vscode-remote-ssh` and `sshd`): `authorize.sh` and `start.sh` make them mode `700`.
- **The directories above them** (`~/.local/share`, `~/.local`, the home directory): `start.sh` checks them. When one has a problem, it exits with status 1 without starting sshd and prints the directory and a `chmod go-w` hint. It does not change them, because other software uses them too.

With `umask 002` (users with a user private group on Oracle Linux 8 and similar systems), directories made with a shell `mkdir` get mode `775`.  
Directories that backscratcher tools (such as `transfer_push`) create get `0755` less the umask, which is `755` even with `umask 002`.  
The skill's procedure creates the skill's directory with `umask 022` before sending the kit, so that it does not depend on how the kit is sent.  
When such a directory already exists and `start.sh` exits, the user runs `chmod go-w <directory>` and then starts `start.sh` again.

## Traffic through the proxy

Traffic from the VS Code Server, Copilot Chat, and terminals on the target goes through the client's network only when the [HTTP proxy through the client](client-proxy.md) is used.  
Start the target with `--permit-proxy` and the bridge with `--proxy` and the following `--proxy-allow-host` rules before starting `start.sh`.

Table: Proxy allow rules

| Purpose | Allowed destinations |
| --- | --- |
| Copilot | `github.com:443`, `api.github.com:443`, `*.githubcopilot.com:443`, `copilot-proxy.githubusercontent.com:443` |
| Installing Copilot CLI on the target for a VS Code "New Copilot CLI Session" | `gh.io:443`, `raw.githubusercontent.com:443`, `release-assets.githubusercontent.com:443` |
| Installing from the Marketplace on the target | `marketplace.visualstudio.com:443`, `*.gallerycdn.vsassets.io:443`, `*.gallery.vsassets.io:443`, `main.vscode-cdn.net:443` |
| Download by Remote - SSH itself ([fallback](#download-by-remote---ssh-itself)) | `update.code.visualstudio.com:443`, `vscode.download.prss.microsoft.com:443` |

- `start.sh` passes the session's proxy (`HTTPS_PROXY` and related variables) and `NO_PROXY=127.0.0.1,localhost,::1` to SSH sessions with `SetEnv`. Without `NO_PROXY`, internal connections on the target are also sent to the proxy.
- The proxy URL contains a per-session token. A running VS Code Server keeps the URL it started with, so `start.sh` first stops the VS Code Server of the previous session.
- Connections to the following destinations are denied without affecting operation: telemetry (`mobile.events.data.microsoft.com`, `default.exp-tas.com`, `copilot-telemetry.githubusercontent.com`, Application Insights) and cloud metadata (`169.254.169.254`, `metadata.google.internal`).
- Extension signature verification also tries CRL and OCSP (`crl3.digicert.com:80`, `ocsp.digicert.com:80`). Verification succeeds without allowing them.
- Name resolution on the target ([remote-dns](remote-dns.md)) is not used, because `start.sh` does not pass the environment variables of the DNS adapter (`LD_PRELOAD` and `BACKSCRATCHER_DNS_*`) to SSH sessions, and the VS Code Server also removes `LD_PRELOAD` when it starts child processes. Features that resolve names on the target themselves (such as Copilot Chat's Web Fetch) fail.

Without the proxy, Copilot Chat does not work. Extensions can still be installed by relaying them from the client ([Extensions and display language](#extensions-and-display-language)).

## Version pinning

In VS Code 1.144, an agent host (`code-<COMMIT> agent host`) runs on the target, and the VS Code Server and the Copilot runtime (`copilot-runtime`) run under it. Without pinning, the agent host behaves as follows:

- When it can reach the network, it checks for the latest stable version, downloads it, and runs a server of a different version than the client.
- When it cannot, it runs the first version in `lru.json`.

The wrapper `~/.vscode-server/code-<COMMIT>` written by `place.sh` starts the CLI with the environment variable `VSCODE_CLI_INITIAL_AH_VERSION=<COMMIT>`.  
Remote - SSH starts `code-<COMMIT>` for the client's commit when it exists.  
The agent host log (`~/.vscode-server/cli/agent-host-stable.log`) then records `Using initial agent host version override: <COMMIT>`.

The pin keeps holding only when the target cannot reach the update service (`update.code.visualstudio.com`), that is, when it is offline or the proxy does not allow it. When the target can reach it, the pin holds only until the next upgrade request or update check.  
`VSCODE_CLI_INITIAL_AH_VERSION` applies only to the agent host's first version resolution. After that, the agent host asks the update service for the latest stable in these two cases.

- **Upgrade request**: VS Code asks for an update, and `POST /upgrade` is sent to the CLI management socket
- **Update check**: about 6 hours have passed since the agent host started

What happens next depends on whether the target can reach the update service.  
Adding the allowlist in [Download by Remote - SSH itself](#download-by-remote---ssh-itself) to the proxy lets the target reach it.

Table: Behavior after asking the update service, and the pin

| Query | When unreachable | When reachable |
| --- | --- | --- |
| Upgrade request | The check fails and the cached version stays. The pin holds | Downloads the latest stable, puts it first in `lru.json`, and restarts the server on that version about 3 seconds later. The pin does not hold |
| Update check | The check fails and the cached version stays. The pin holds | Downloads the latest stable and puts it first in `lru.json`. The running server keeps running until it stops, and the next server start (the next connection) runs the latest stable. The pin does not hold |

After the version has moved, `status.sh` warns and exits with status 1, whether an upgrade request or the update check moved it.

When the agent host does not accept any protocol version that the client offers (an older version is pinned on the target), connecting from the Agents window fails.  
The window displays the notification `Cannot connect to <HOST>: Client offered protocol versions [...], none of which are compatible with this server's version ...` and the buttons "Update Server" and "Show Options".  
The host list shows "Update required" for that host.

"Update Server" sends an upgrade request.  
When the target can reach the update service, the server restarts on the latest stable after `Updating <HOST>...: Restarting in 2s...` and the connection succeeds (the pin does not hold).  
When it cannot, the version stays, the window shows `<HOST> is already on the latest version.`, and the connection still fails.  
That message does not mean that the target runs the latest version.  
Place the client's version with `place.sh` and connect again (see [Updating VS Code](#updating-vs-code)).

`status.sh` warns and exits with status 1 when, for processes of the skill (those with the mark, see [Telling ordinary connections apart](#telling-ordinary-connections-apart)):

- a `Stable-*` version that they use has no CLI (`code-<COMMIT>`) (the agent host probably downloaded it);
- `code-<COMMIT>` of a version that they use is not a `place.sh` wrapper, and `start.sh --commit` does not pin that version either;
- the skill's agent host runs a server of a commit other than its own;
- a server that they run is not a pinned version.

A version without a wrapper that no process of the skill uses is listed as `other: Stable-<COMMIT> ... (not placed by place.sh; not used by this skill)` without a warning: an ordinary Remote - SSH connection downloaded it. A version downloaded because the pin did not work is reported when `status.sh` runs while the skill's connection is up.

`VSCODE_CLI_INITIAL_AH_VERSION` is an undocumented environment variable. If a future VS Code stops honoring it, `status.sh` reports it.

## Updating VS Code

With an offline target, if only the client is updated first, it cannot connect because no server of the new version exists.  
Place the new version first, then update the client.  
With the setting that disables VS Code's automatic updates (`update.mode` set to `none`), the client still connects to the server of the placed version.

With the user installer of VS Code on Windows, a downloaded update that is waiting to be applied is cancelled as soon as you set `update.mode` to `none`.  
The cancelled update is not applied when the windows are closed.

1. Find the new commit, then fetch and place it. You can place it while the old client is still connected; the running server is not affected.
2. Close all VS Code windows and update VS Code. VS Code applies a downloaded update only when all its windows are closed.
3. Restart `start.sh` (if it is still running in the same session, `job_stop` it first, then `job_start`) and reconnect. A window that was connected before shows "Cannot reconnect. Please reload the window."; reload the window. Check with `status.sh` that the new version is pinned.
4. After confirming that it works, run `cleanup.sh` and then `place.sh --prune <new COMMIT>` to delete the other versions.

Installed extensions and the language pack registration carry over to the new version.

### Download by Remote - SSH itself

When the client cannot fetch distributions and the target can use the proxy, Remote - SSH can download the server on the target.  
Add `update.code.visualstudio.com:443` and `vscode.download.prss.microsoft.com:443` to the [proxy allow rules](#traffic-through-the-proxy) and start with `start.sh --commit <COMMIT>`.  
This route has no wrapper, so `--commit` pins the agent host version with `SetEnv`.  
Restart with the new commit after every client update.  
While the update service is allowed, an upgrade request or the update check about 6 hours after the agent host starts ends the pin ([Version pinning](#version-pinning)).  
If the pin must hold, remove the two hosts from the allowlist after the server is fetched, and check with `status.sh`.

## Extensions and display language

Table: Ways to install extensions

| Method | Condition |
| --- | --- |
| Download from the Marketplace on the target | Requires the Marketplace allow rules on the proxy |
| Relay from the client | When the target cannot reach the network, VS Code downloads the extension on the machine it runs on and sends it to the target. No proxy needed |
| VSIX file | Send it with `transfer_push` and install it with `~/.vscode-server/cli/servers/Stable-<COMMIT>/server/bin/code-server --install-extension <vsix>` |

- The server's display language follows the client's display language.
- Language packs installed or updated from the VS Code UI are registered in `~/.vscode-server/data/languagepacks.json` automatically. A new translation is used after the server is stopped and the client reconnects.
- On the first connection through the proxy, the server installs the language pack for the client's display language from the Marketplace automatically. Because this happens after the extension host starts, strings of extensions on the target (such as the Git view) stay in English during that connection. Stop the server (restart `start.sh` or run `cleanup.sh`) and reconnect to apply the display language.
- Language packs installed with `--install-extension` are not registered, and the UI stays in English. Running `language-packs.mjs ~/.vscode-server/data ~/.vscode-server/extensions` (`scripts/lib/language-packs.mjs` of the code-server skill) with the `node` bundled with the server registers them.

## Terminal and Copilot

- The VS Code terminal runs the target's shell. When the proxy is used, the terminal also receives `HTTPS_PROXY` and `NO_PROXY`.
- Times shown in the terminal and Copilot CLI follow the target's time zone (`/etc/localtime` or `TZ`). The skill does not pass `TZ`.
- Copilot Chat runs in `copilot-runtime` under the agent host on the target and uses the client's sign-in. No token file is created in `~/.copilot` on the target.
- To use Copilot CLI in the terminal, transfer it to the target as described in [Deploying CLI coding agents](coding-agents.md), and also put the executable or a link to it at `~/.local/bin/copilot`. The terminal PATH in VS Code 1.144 includes a `copilot` (`server/bin/copilot-shim`) that tries to install Copilot CLI from npm, so place the real one where PATH finds it first. Copilot CLI's credentials (`~/.copilot/config.json`) carry over when the server version is updated.

## Ending and removal

When the backscratcher session ends, backscratcher, the inner sshd, the SSH session, and the forward stop. The VS Code Server, the agent host, `copilot-runtime`, terminal shells, and programs started in them (such as Copilot CLI) keep running as children of init.

The remaining processes end in this order:

1. When the Remote - SSH reconnection grace time (`remote.SSH.reconnectionGraceTime`, default 10800 seconds = 3 hours) expires, the extension host exits and the management connection is disposed.
2. About 5 minutes later, the server (`ServerLifetime: all consumers inactive, shutting down`) and the agent host's server exit, together with terminal shells and `copilot-runtime`.

The agent host supervisor (`code-<COMMIT> ... agent host`) keeps running after that. Stop it with `cleanup.sh`.

The grace time is passed to the server as an argument (`--reconnection-grace-time`) when it starts. After changing the setting, stop the server and reconnect.

- **At the end of a session**: run `cleanup.sh` before the session ends. `start.sh` also stops the VS Code Server of the previous session when it starts.
- **What `cleanup.sh` affects**:
    - Processes whose command line starts with `$HOME/.vscode-server`, and the terminal shells started from them (bash and others such as zsh), that carry the skill's mark ([Telling ordinary connections apart](#telling-ordinary-connections-apart)). It sends TERM, then KILL to those that remain.
    - `code-*` and `vscode-*` entries owned by the user in the temporary directory (`TMPDIR`, default `/tmp`). They are removed only when no process of `$HOME/.vscode-server` remains, with or without the mark.
- **What `cleanup.sh` does not affect**:
    - Processes without the mark (the server of an ordinary Remote - SSH connection). When some remain, it prints their number.
    - `tmux` and `screen` started in a terminal, and the shells in them.
    - Processes of other VS Code installations of the same user (such as a Remote - WSL server with another HOME).
    - `/tmp/mcp-<random>/mcp.sock`, which the Copilot Chat extension creates for Copilot CLI integration. It is not removed, because its name cannot be told apart from other software that uses MCP. They accumulate over repeated connections; the user removes them when needed.
- **Removal**:
    - `cleanup.sh --purge` also deletes `~/.vscode-server` (placed versions, extensions, user data) and `~/.local/share/backscratcher-vscode-remote-ssh` (kit, sshd configuration and keys). `~/.copilot`, which Copilot CLI shares, is kept.
    - When a VS Code Server without the mark is running, or when there is a version that `place.sh` did not place (a `cli/servers/Stable-*` without a wrapper), `cleanup.sh --purge` deletes nothing, exits with status 1, and prints what it found. A version that Remote - SSH downloaded with `start.sh --commit` has no wrapper either and is treated the same way.
    - When nothing was deleted, the user makes sure that no ordinary connection uses `~/.vscode-server` and then deletes it. Running `cleanup.sh --purge` again after that also deletes the skill's data (kit, sshd configuration and keys).
    - On the machine running VS Code, the user removes the Host block and `~/.ssh/backscratcher-vscode-NAME_ed25519`, `.pub`, and `_known_hosts`.

### Telling ordinary connections apart

The same user may also connect to the same target with an ordinary Remote - SSH connection, without this skill.  
That server uses the same `~/.vscode-server`, so the skill's scripts tell their own processes and versions apart as follows.

- **Processes**: the skill's sshd passes `BACKSCRATCHER_VSCODE_SKILL=1` to its sessions with `SetEnv`. The VS Code Server, the agent host and the terminal shells started from such a session inherit it and keep it after the connection ends. The scripts treat processes with this mark in `/proc/<PID>/environ` as the skill's. The parent process cannot tell them apart, because the VS Code Server detaches from it to outlive the connection. A terminal shell that was not started as `bash --init-file` is found as a process that has, besides this mark, `TERM_PROGRAM=vscode` (which VS Code sets in its terminals) and leads a session with a controlling terminal.
- **Versions**: a version with the wrapper `~/.vscode-server/code-<COMMIT>` written by `place.sh` is treated as placed by the skill.

The scripts handle processes without the mark and versions without a wrapper as follows.

Table: Handling of processes without the mark and versions without a wrapper

| Script | When there are processes without the mark or versions without a wrapper |
| --- | --- |
| `start.sh` | If a process without the mark runs, it stops nothing, exits with status 1, and prints the PID and command line of each such process |
| `cleanup.sh` | Stops only processes with the mark and leaves the others running |
| `cleanup.sh --purge` | Deletes nothing if either exists |
| `place.sh --prune` | Keeps versions without a wrapper. Deletes nothing while a process runs from a version to delete |
| `status.sh` | Prints the numbers of processes with and without the mark separately. Warns about a version without a wrapper only when a process with the mark uses it and it has no CLI or `start.sh --commit` does not pin it |

If `start.sh` exits with `VS Code Server started outside this skill is running`, close the VS Code windows that use the listed processes (the ordinary Remote - SSH connection), wait until that server exits, and start `start.sh` again.  
The server stays for the reconnection grace time after the window closes ([Ending and removal](#ending-and-removal)).  
To hurry, the user runs `Remote-SSH: Kill VS Code Server on Host...` in the ordinary connection or stops the listed PIDs. An agent that stops them asks the user first.  
The skill has no option to stop these processes.  
A server that an earlier version of the skill, without the mark, started is treated the same way.

## Verified scope

Rows of the table that name no environment were verified in this one:

- **Target**: a Podman container (`--network none`), Oracle Linux 10.2 / x86_64 / glibc 2.39, OpenSSH 9.9p1. The bridge connected through the standard I/O of `podman exec -i`; connections through SSH standard I/O (`ssh -T`) are not part of the verification in this environment.
- **Client**: the agent and bridge on WSL2.
- **VS Code**: VS Code 1.144.0 (commit `2c33b50b16c472efe58357d1d2a8a5414bc23fbf`) and 1.144.1 (commit `261c84cb1eddf11235f9e2c921425e9663fbe556`) on Windows, Remote - SSH 0.128.0, OpenSSH_for_Windows 9.5p2, Windows PowerShell 5.1.

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Connecting with placed versions (offline) | Verified | Connected without any download on the target |
| Connecting through the proxy | Verified | `SetEnv` passed the proxy; there was no connection to `update.code.visualstudio.com` |
| Version pinning | Verified | With a newer version placed first and listed first in `lru.json`, the older client still ran its own version |
| Client update (1.144.0 -> 1.144.1) | Verified | Both offline and through the proxy |
| Connection from VS Code with automatic updates disabled (`update.mode` set to `none`) | Verified | From VS Code 1.149.0 (x64) on Windows 11 to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1); connected to the server of the placed version |
| With `update.mode` set to `none`, a downloaded update not being applied when all windows are closed | Verified | VS Code 1.149.0 (user installer, x64) on Windows 11 (build 26300, x64). With an update (1.150.0) downloaded and waiting to be applied, setting `update.mode` to `none` cancelled the update at that moment, and VS Code stayed at 1.149.0 after all windows were closed and after a restart. In the control run with the setting removed, the downloaded update (1.149.1) was applied when all windows were closed |
| A downloaded update with `update.mode` set to `none` (macOS, Windows system installer) | Unverified | None |
| Deleting old versions (`--prune`) | Verified | Reconnected after the deletion |
| Version pinning on an upgrade request (`POST /upgrade`) | Verified | In an Oracle Linux 9.8 container (Podman), `POST /upgrade` was sent to the management socket of an agent host whose VS Code CLI was pinned to 1.149.0 (commit `fd90a6deb021003d28f232fd2199a70348aa3d28`). The latest stable was 1.150.0 (commit `c1c08d4bc39acf595a956a93846b9cd257d466af`). With no network, the check failed, the agent host kept the cached 1.149.0, the pin held, and `status.sh` exited with code 0. With a client-side HTTP proxy allowing `update.code.visualstudio.com:443` and `vscode.download.prss.microsoft.com:443`, it downloaded 1.150.0, put it first in `lru.json`, and restarted the server on that version about 3 seconds later; `status.sh` warned and exited with code 1 |
| Version pinning on the update check every 6 hours | Verified | In the same environment, about 6 hours after the agent host started, it asked the update service. When the service was unreachable, the check failed, the cached version stayed, the pin held, and `status.sh` exited with code 0. When it was reachable, the agent host downloaded the latest stable and put it first in `lru.json`. The server kept running until it stopped, and the next server start (the next connection) ran the latest stable. The pin did not hold, and `status.sh` warned and exited with code 1 |
| Version update from a client request (when the protocol version does not match) | Verified | In the same environment, a script client sent `initialize` offering only a protocol version the agent host does not accept. The agent host returned error `-32005` with `_meta.vscodeUpgradeMethod` `_vscodeUpgrade`. Calling it on the same connection sent `POST /upgrade`, with the same results as the upgrade request (`POST /upgrade`) row (no network: unchanged; allowed: moved to 1.150.0). In VS Code 1.142.0 to 1.150.0 the accepted protocol version baselines are the same (`1.0.0`, `0.9.0`, and `0.10.0` for compatibility), so released versions never mismatch |
| Client notification and "Update Server" (when the protocol version does not match) | Verified | From the Agents window of Linux VS Code 1.151.0 (x64) shown through WSLg on WSL2 to an Oracle Linux 10 container (Podman, OpenSSH 9.9p1). The target's agent host was pinned to 1.134.0 (protocol version `0.8.0`) with `VSCODE_CLI_INITIAL_AH_VERSION` in the 1.151.0 wrapper. The connection failed with the notification `Client offered protocol versions [1.0.0, 0.10.0, 0.9.0], none of which are compatible with this server's version 0.8.0 (server accepts ^0.8.0).` and the buttons "Update Server" and "Show Options". Where the update service was unreachable, after "Update Server" the agent host log recorded a failed update check, 1.134.0 kept running, the window showed `<HOST> is already on the latest version.`, and the connection still failed. Where the client relay HTTP proxy allowed the update service, the server moved to 1.151.0 after `Restarting in 2s...` and the host list showed "Connected" |
| Contents of "Show Options" in the notification | Unverified | None |
| Download by Remote - SSH itself (through the proxy, version pinned by environment variable) | Verified | Download through the proxy and pinning by the environment variable |
| Target connection with `start.sh --commit` | Verified | From VS Code 1.149.0 (x64) on Windows 11 to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1). With `~/.vscode-server` moved aside and no distribution placed, `start.sh --commit <COMMIT>` started the sshd; Remote - SSH downloaded the server on the target from `update.code.visualstudio.com` and `vscode.download.prss.microsoft.com` through the client HTTP proxy and connected. `status.sh` showed the downloaded version as `unplaced: Stable-<COMMIT> ... (used by this skill, not placed by place.sh)`. Also covered by automated tests |
| Extensions | Verified | Installed from the Marketplace (through the proxy), by relay from the client, and from a VSIX file |
| Display language | Verified | Japanese. A language pack update from the UI was registered automatically; `--install-extension` needed registration |
| Copilot Chat | Verified | Chat, reading files, and running commands in the terminal worked through the proxy |
| Copilot Chat Web Fetch | Verified | Confirmed limitation behavior (fails with `failed to lookup address information`) |
| Copilot CLI | Verified | Deployment, startup, authentication, inference, operations, Ctrl-C, resizing, and use alongside Copilot Chat |
| Installing Copilot CLI on the target through a "New Copilot CLI Session" | Verified | VS Code 1.149.0 (x64) on Windows 11 connected to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1). With `gh.io:443`, `raw.githubusercontent.com:443`, and `release-assets.githubusercontent.com:443` allowed, the installation and the session start succeeded; without them the installation failed with `403` |
| Setting `remote.SSH.path` on Windows when another `ssh.exe` comes first on `PATH` | Verified | VS Code 1.149.0 (x64) on Windows 11. With the `ssh.exe` of Git for Windows first on `PATH` the connection failed with `Could not resolve hostname`; with `remote.SSH.path` set to `C:\Windows\System32\OpenSSH\ssh.exe` it connected to the Oracle Linux 9.8 container |
| Copilot CLI Web Fetch | Verified | Confirmed limitation behavior (fails with `failed to lookup address information`; no connection to the proxy is made) |
| Copilot CLI IDE integration with VS Code (resolving `still waiting on ide`) | Verified | From VS Code 1.149.0 (x64) on Windows 11 to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1). With a folder open, `/ide` in Copilot CLI in the integrated terminal showed `Connected to Visual Studio Code`. Without an open folder it shows `No active IDE workspaces found.` |
| Remote - SSH connection | Verified | Connected without scp or sftp; the Remote - SSH log had no scp entries |
| sftp and scp in SFTP mode | Verified | Refused with `subsystem request failed` |
| Legacy scp (`scp -O`) | Verified | Confirmed limitation behavior (goes through the shell and cannot be refused; both upload and download succeed) |
| Telling ordinary connections apart (launch over ssh and script behavior) | Verified | Verified in an Oracle Linux 8.10 container (OpenSSH 8.0p1, VS Code 1.149.0 distribution) by starting the CLI (`code-<COMMIT> command-shell`), the VS Code Server, and a shell over ssh, both through the skill's sshd and through the system sshd (standing in for an ordinary connection). Only those started through the skill's sshd have the mark, and they keep it after disconnecting. `start.sh` exits without stopping anything, `cleanup.sh` stops only marked processes, and `place.sh --prune` and `cleanup.sh --purge` keep the ordinary connection's version and data. Also verified by automated tests (Oracle Linux 8, 9, and 10 containers in CI) |
| Detection of terminal shells other than bash (`cleanup.sh` and `status.sh`) | Verified | Automated tests (CI in Oracle Linux 8, 9 and 10 containers). With fake shells named zsh on pseudo-terminals, only the terminal shell is stopped; a login shell of the skill's sshd, a shell in `tmux` and a terminal without the mark are left |
| Detection of zsh and ksh terminals opened from VS Code | Verified | Connected from VS Code 1.151.1 (x64) on Windows 11 to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1, zsh 5.8, ksh 1.0.6, tmux 3.2a). `status.sh` counted the zsh and ksh opened in the integrated terminal as processes of this skill, and `cleanup.sh` stopped them. A zsh in `tmux` opened in the integrated terminal and a zsh opened without VS Code were left |
| Telling ordinary connections apart (VS Code client connection and inheritance by terminal shells) | Verified | From VS Code 1.149.0 (x64) on Windows 11 to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1). `echo $BACKSCRATCHER_VSCODE_SKILL` in the integrated terminal printed `1`. The mark was in `/proc/<PID>/environ` of the VS Code Server, the agent host, the extension host, the ptyHost, `copilot-runtime`, the CLI (`command-shell`), and the terminal's bash |
| `status.sh` check of the agent host supervisor (no supervisor running) | Verified | From VS Code 1.149.0 (x64) on Windows 11 to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1). Neither a Copilot Chat agent session nor a Copilot CLI session started the supervisor (`code-<COMMIT> ... agent host`); the agent ran as `copilot-runtime` under the agent host, and Copilot CLI as `copilot` under the ptyHost. `status.sh` exited with code 0 and no warning |
| `status.sh` check of the agent host supervisor (supervisor running) | Verified | From the Agents window of VS Code 1.150.0 (x64) on Windows 11 to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1); the supervisor (`code-<COMMIT> ... agent host`) started on the target. The supervisor and the processes under it had `BACKSCRATCHER_VSCODE_SKILL=1`, and `status.sh` printed the supervisor line (`agent host supervisor: code-<COMMIT> (pid ...) runs: <COMMIT>`) with no warning and exit code 0 |
| `status.sh` warning for an agent host supervisor running another version | Verified | In an Oracle Linux 9.8 (x64) container (Podman), 1.150.0 and 1.149.0 were placed with `place.sh`, and the `agent host` of the 1.150.0 CLI was started with the mark and `VSCODE_CLI_INITIAL_AH_VERSION` set to the 1.149.0 commit. A WebSocket connection started the 1.149.0 server, and `status.sh` printed the supervisor line and the warning (`agent host of code-<1.150.0> runs Stable-<1.149.0>, not its own commit`) with exit code 1. No VS Code client was used |
| Connection from the Agents window (another `ssh` first on `PATH`) | Verified | From VS Code 1.150.0 (x64) on Windows 11 to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1). With the `ssh.exe` of Git for Windows (OpenSSH 10.6), whose `HOME` differs from the user profile, first on `PATH`, the connection failed with `getaddrinfo ENOTFOUND`; it connected after a Host block with absolute paths for the key and known_hosts was put in that `ssh`'s configuration file |
| Connection from the Agents window (VS Code on macOS, and on Linux other than WSL2) | Unverified | None |
| Public key authentication with `umask 002` | Verified | In an Oracle Linux 8.10 container (OpenSSH 8.0p1, a user with a user private group and `umask 002`, starting without `~/.local`), creating the directory and placing the kit as the procedure says left `~/.local` and `~/.local/share` at mode `755`, and public key login to the skill's sshd worked. With `~/.local` at `775`, `start.sh` printed the hint and exited without starting sshd; after `chmod go-w` the login worked. Also verified by automated tests (Oracle Linux 8, 9, and 10 containers in CI) |
| The whole procedure through backscratcher `transfer_push`, `job_start`, and `forward_open` (`ssh` in place of the VS Code connection) | Verified | Oracle Linux 9.8 (OpenSSH 9.9p1) and Oracle Linux 10.2 (OpenSSH 9.9p1) containers (a user with `umask 002` and a user private group, through `pam_umask` `usergroups` in the sshd PAM configuration), reached from WSL2 with `backscratcher session start` over `ssh -T`. Steps 1 to 5 and 8 of `SKILL.md` run with the tools only (VS Code 1.149.0 distribution). With the key and Host block from `ssh-key.sh` (WSL2), `ssh` connected to the skill's sshd through the forwarded port; the session carried the marker (`BACKSCRATCHER_VSCODE_SKILL=1`), `status.sh` counted a `~/.vscode-server` process started from that session as a process of this skill, and `cleanup.sh` stopped it |
| Processes left after the session | Verified | The VS Code Server and others remained after the session ended and stopped with `cleanup.sh` |
| `cleanup.sh --purge` and reinstallation | Verified | `--purge` deletes `~/.vscode-server` and the skill data while keeping `~/.copilot`; reinstallation following `SKILL.md` succeeds and connects |
| Server exit after the grace time (`reconnectionGraceTime` 60 s) | Verified | Confirmed with `remote.SSH.reconnectionGraceTime` set to 60 seconds |
| Server exit after the grace time (default 3 hours) | Verified | From VS Code 1.149.0 (x64) on Windows 11 to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1), with `remote.SSH.reconnectionGraceTime` left at the default. 3 hours 10 minutes after the window was closed, no VS Code process of this skill or outside it remained, and `status.sh` exited with code 0 |
| `fetch.sh` (WSL) | Verified | Verified on WSL2 |
| `fetch.sh` (macOS) | Unverified | Behavior on macOS |
| `fetch.ps1` | Verified | Windows PowerShell 5.1. Its output was byte-identical to that of `fetch.sh` |
| `ssh-key.ps1` | Verified | Windows PowerShell 5.1: key with an empty passphrase, known_hosts, Host block |
| `ssh-key.sh` (Linux) | Verified | Connected from VS Code 1.150.0 (x64, shown through WSLg) with the Remote - SSH extension 0.128.0 on WSL2 (Oracle Linux 8.10, OpenSSH 8.0p1) to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1), following steps 1 to 8. Connected with the key and known_hosts created by `ssh-key.sh` and the printed Host block (placed in a configuration file set with the VS Code setting `remote.SSH.configFile`); `sshd` authenticated that key, `status.sh` showed the pinned version, and `cleanup.sh` stopped the server |
| `ssh-key.sh` (macOS) | Unverified | Covered by automated tests only |
| arm64 targets | Unverified | None |

The automated tests of the scripts (`tests/scripts.test.sh`, using fake distributions and a fake sshd) are verified in Oracle Linux 8, 9, and 10 containers.  
The same tests also run in containers on the CI `ubuntu-24.04-arm` (arm64) runner.  
See the [Development Guide](development.md#maintaining-the-vs-code-remote---ssh-skill) for how to run them.

## Limitations

- The inner sshd provides a shell, so file transfer cannot be prevented completely. sftp and scp in SFTP mode are refused, but legacy scp through the shell (`scp -O`) and reading or writing files from the shell are not.
- `backscratcher` restrictions and the audit log do not apply to actions through the inner sshd.
- Version pinning relies on the undocumented environment variable `VSCODE_CLI_INITIAL_AH_VERSION`.
- While the update service is allowed, an upgrade request or the update check about 6 hours after the agent host starts ends the pin ([Version pinning](#version-pinning)).
- Name resolution on the target is not used, so features that resolve names on the target (such as Web Fetch) do not work.
- The VS Code Server keeps running for the reconnection grace time plus about 5 minutes after the backscratcher session ends, and the agent host supervisor keeps running after that. Stop them with `cleanup.sh`.
- The VS Code Agents window does not use `remote.SSH.path`; it resolves the target with the first `ssh` on `PATH` and that `ssh`'s configuration file.
- Only Linux (glibc) targets are supported. Windows targets and musl environments are not.
- Use of the VS Code Server and Remote - SSH is subject to their respective license terms. The distributions are placed without modification.
