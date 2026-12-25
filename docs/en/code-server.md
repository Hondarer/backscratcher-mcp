# Injecting code-server into a target

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/code-server.md](../ja/code-server.md)) is the single source of truth (SSOT) and takes precedence if they differ.

This guide explains how to install and start [code-server](https://github.com/coder/code-server) (VS Code in the browser) on a target machine in a closed network without internet access through `backscratcher`, and open it in a local browser via [port forwarding](port-forward.md). On the initial installation, default settings and extensions are also applied.

The workflow is packaged in the `backscratcher-code-server` skill (`.agents/skills/backscratcher-code-server/`), which the agent executes automatically using MCP tools.  
This document covers the required preparation, what gets installed, and operational caveats.

For deploying CLI coding agents and running them in the terminal, see [Deploying CLI coding agents in an isolated environment](coding-agents.md) for the architecture and validation status.

To use your local desktop VS Code (Remote - SSH extension) and local GitHub sign-in directly on a Linux target with `/usr/sbin/sshd`, see [Using a target with VS Code Remote - SSH](vscode-remote-ssh.md).  
Choose code-server (this guide) when you want a browser-only workflow, when the target is Windows or a container without `sshd`, or when you need automatic shutdown on MCP disconnect or [`remote-dns`](remote-dns.md).

## Overview

```mermaid
sequenceDiagram
    participant U as User (browser)
    participant A as Agent (client)
    participant T as Target (backscratcher)
    A->>A: download (fetch release archive and default extensions, verify SHA-256)
    A->>T: transfer_push (scripts, default settings, archive, extensions)
    A->>T: exec_run: install (first install also applies default settings and extensions)
    A->>A: transfer_pull (copy config.yaml to client)
    A->>T: job_start: start (bind first free port in 127.0.0.1:8000-8079)
    A->>T: forward_open (local forward)
    A->>U: Report URL and local config.yaml path
    U->>T: http://127.0.0.1:<client port>/ (over local forward)
```

Figure: Deployment and startup flow of code-server

- The target never connects to the internet. Release archives and extensions are downloaded on the client, verified by SHA-256, and transferred to the target, where the same SHA-256 hashes are verified again before extraction and installation.
- code-server listens only on `127.0.0.1` on the target, selecting the first free port in the range 8000–8079 ([Listening port](#listening-port)), and is accessed from the client through a local port forward. The client listening port is assigned automatically.
- Both code-server and the port forward terminate when the MCP session ends ([Runs only while connected](user-guide.md#runs-only-while-connected)).

## Supported targets

Supported targets are Linux x86_64, Linux arm64 (aarch64), and Windows amd64.  
Windows arm64 is not supported because upstream code-server releases do not provide a Windows arm64 build.  
The bundled code-server version is 4.144.0 (based on VS Code 1.144.0).

- **Linux targets**: Require `bash`, `tar`, `gzip`, `sha256sum`, `od`, `uname`, `tr`, `df`, `tail`, and `cut` (`python3` and `curl` are not required on the target). Because the Node.js runtime bundled with code-server requires glibc, musl-based distributions such as Alpine Linux are not supported. The `install` script stops before extracting the archive if glibc is absent or `HOME` is not writable.
- **Windows targets**: Use Windows PowerShell 5.1 or PowerShell 7 with the built-in OS `tar.exe`.
- **Clients**: Supported on Linux, macOS, and Windows. Linux and macOS clients use `curl` and `python3` during the download step.
- **Containers**: code-server can also be injected into a running Linux container connected via `podman exec -i` or similar. See [Connecting into containers](container.md) for container-specific requirements.

## Preparation (registration command)

Because code-server is accessed through a local port forward, include the following options in the MCP server registration command.  
After updating the registration, reconnect to the MCP server in your agent.

Table: Required options

| Side | Option | Description |
| --- | --- | --- |
| Target | `--allow-write`, `--permit-forward-local` | Permits the writes and commands of the installation, and local port forwarding. If `--allow-host` is also set on the target, include `127.0.0.1:80[0-7]?` |
| `bridge` | `--forward-local-allow-host '127.0.0.1:80[0-7]?'` | Restricts destinations that the agent can open with `forward_open` to code-server's port range (8000–8079) on the target |

```bash
backscratcher bridge --forward-local-allow-host '127.0.0.1:80[0-7]?' \
    -- ssh -T target /path/to/backscratcher --mcp --allow-write --permit-forward-local
```

- `80[0-7]?` is a port glob matching ports 8000–8079. Quote the argument so the shell does not expand it.
- Because scripts and packages are uploaded using `transfer_push` on `bridge`, targets started without `--allow-write` (the default read-only mode) or bridges started with `--no-transfer` cannot be used. The installation changes the target, so start it with `--allow-write`.
- If a required option is missing, the agent stops and tells you which option to add.

## Listening port

The `start` script checks ports 8000 through 8079 on the target's `127.0.0.1` in order and launches code-server on the first free port.  
The agent parses the bound port from code-server's `HTTP server listening on http://127.0.0.1:<port>/` log line and opens a local forward to that port.

- If all ports in 8000–8079 are in use, `start` exits with `no free port in 8000-8079 on 127.0.0.1`.
- Setting the `CODE_SERVER_PORT` environment variable pins a single port (and fails if that port is already in use).
- If another process binds the chosen port between the availability check and startup, code-server exits with `EADDRINUSE` and the agent runs `start` again.
- If `bridge` was registered with an allow rule for `127.0.0.1:8000` only and port 8000 is already in use, forwarding to the fallback port is rejected. In that case, the agent stops code-server and asks you to update the rule to `'127.0.0.1:80[0-7]?'` and reconnect.

### Opening a folder on a Windows target

On Windows targets, the folder to open is given in the URL.  
Append the path that `start.ps1` prints as `workspace URL path: /?folder=%2FC%3A%2FUsers%2Falice` to the client URL (`http://127.0.0.1:<client port>`), and open it.

The Windows build of code-server redirects a folder given at startup to `?folder=C:\Users\alice`, which the browser cannot open ("unable to resolve filesystem provider").  
For this reason, `start.ps1` does not pass the folder to code-server, and the root URL opens an empty window.

Folders on UNC paths are not supported.

## Multiple MCP connections using the same target user

When multiple clients connect as the same target user, they can share the installed code-server binary and launch a separate code-server process with `job_start` from each MCP connection.  
No changes to the target's service configuration are required.

```mermaid
flowchart TB
    A["Client A / MCP connection A"] -->|"Port forward"| PA["code-server process A<br/>127.0.0.1:8000"]
    B["Client B / MCP connection B"] -->|"Port forward"| PB["code-server process B<br/>127.0.0.1:8001"]
    subgraph User["Same target OS user"]
        PA
        PB
        Binary["Shared binary"]
        Data["Shared settings and password<br/>User data and extensions"]
        PA -.-> Binary
        PB -.-> Binary
        PA <--> Data
        PB <--> Data
    end
```

Figure: Layout of multiple MCP connections to the same target user

- Each process listens on a different free port in 8000–8079, and each client accesses it in a browser through its own port forward. For example, client A uses target port 8000 and client B uses port 8001. If both pin the same port with `CODE_SERVER_PORT`, the later launch fails.
- When an MCP connection ends, the code-server process and port forward started by that connection stop. Processes started by other MCP connections continue running.
- The code-server configuration file (including the login password), user data, and extensions directory are shared. All processes run with the same target user's permissions, so changes to settings, extensions, or the same files affect other connections too. Separate browser access does not provide an isolated environment for each user.

Install once before starting this workflow, then start code-server and open a port forward from subsequent connections.  
Stop code-server in all connections before updating or removing shared binaries or data.

## Password

code-server runs with password authentication enabled.  
A random 48-digit hexadecimal password is generated on the target during the first installation and saved in `config.yaml`.

- Because the password is never printed in tool output, it does not enter the agent conversation history.
- The agent copies `config.yaml` via `transfer_pull` to `~/.config/backscratcher-code-server/<target name>/config.yaml` on the client (`%USERPROFILE%\.config\backscratcher-code-server\<target name>\config.yaml` on Windows clients) and reports only that file path. Use the value on the `password:` line to log in.
- `<target name>` is the name the user calls the target by: the name of the MCP server registered with the agent (for example `backscratcher-target`), or the session name (for example `default`) when the target is used through `backscratcher session` ([Using backscratcher from agents without MCP](cli-without-mcp.md)). If that name does not tell targets apart (for example, the same name is used for several targets), the agent agrees on a short name with the user.
- On the target, `config.yaml` is created with permissions readable only by its owner.
- Browser login cookies are scoped to the client port. If reopening a forward assigns a different client port, log in again.

## Default settings and extensions

Files under `defaults/` in the skill directory are applied to code-server on the target when `install` runs, under the conditions in the following table.  
You can customize these files before running the skill.

Table: Default settings and extensions

| File | Target location (under code-server user data) | Condition |
| --- | --- | --- |
| `defaults/User/settings.json` | `User/settings.json` | Applied only if the target file does not exist |
| `defaults/Machine/settings.json` | `Machine/settings.json` | Applied only if the target file does not exist |
| `defaults/extensions.txt` | Extensions directory | Only extensions not listed in the record file `.backscratcher-code-server-defaults` |

The main bundled settings and their prerequisites are listed below (if a prerequisite is absent, the setting simply has no effect and causes no error):

Table: Bundled settings

| Setting | Prerequisite |
| --- | --- |
| Color theme `Visual Studio Dark - C++` | The `ms-vscode.cpptools-themes` extension (included in the default extensions) |
| Font `UDEV Gothic HSRFJPDOCEM` (15px) | Commented out by default; uncomment it to use it. The font is installed on the client machine running the browser |
| PlantUML JAR paths (`plantuml.jar`, `markdown-preview-enhanced.plantumlJarPath`) | Both the settings and the extensions that use them (`jebbs.plantuml` and `shd101wyy.markdown-preview-enhanced` in `defaults/extensions.txt`) are commented out by default; uncomment them to use them. The JAR file exists at that path on the target |
| Workspace trust disabled, Git auto-fetch, visible whitespace, trailing whitespace in diffs | None |

### Display language

The default display language is English.  
To use Japanese or another language, pass `--locale <language>` to `install` (Windows: `-Locale <language>`), for example `install.sh --locale ja`.  
The language is written to `locale` in `User/argv.json`, and code-server shows it from the first start.  
Translations are generated on the target from the installed Language Pack, so neither the target nor the client needs network access.

Table: Specifying the display language

| Item | Behavior |
| --- | --- |
| Languages you can specify | `en` (including `en-*` such as `en-us`) and languages with an installed Language Pack. The default extensions include the Japanese Language Pack (`MS-CEINTL.vscode-language-pack-ja`). For other languages, add their Language Pack to `defaults/extensions.txt` and start again from `download` |
| A language without a Language Pack | Stops with `no language pack for <language> is installed`; the display language is unchanged |
| Not specified | Leaves the existing setting unchanged; a new installation starts in English |
| Back to English | Pass `--locale en` or delete `User/argv.json` |

- `install` registers installed Language Packs in `languagepacks.json` in the user data directory (because code-server's `--install-extension` alone does not register them). After installation, you can also switch between installed languages offline using "Configure Display Language" in the Command Palette (which updates `User/argv.json` and takes effect after restart).
- The language picker always labels English as "English (Current)" because the server process compares against its own locale (always English), but selecting another language switches the UI properly.
- The login screen, code-server's own section of the Welcome page (Next Up), and some newer strings in VS Code 1.144.0 (newer than Language Pack 1.131.0) remain in English.

### Fetching extensions

`extensions.txt` lists one extension per line as `publisher.name` or `publisher.name@version` (text after `#` is treated as a comment).  
On the client, the `download` script fetches extensions from Open VSX for the target platform:

1. It looks for a build matching the target platform (`linux-x64`, `linux-arm64`, `win32-x64`) and falls back to the platform-independent (`universal`) build if none exists.
2. Excluding pre-release versions, it selects the specified `@version` or the latest version compatible with VS Code 1.144.0.
3. It verifies the package against the SHA-256 digest published by Open VSX before saving, and records the resolved version and SHA-256 in `packages/extensions/<type>/resolved-extensions.txt`.
4. Extensions that cannot be found are skipped with a warning and noted as a comment in `resolved-extensions.txt`.

On the target, `install` verifies each recorded SHA-256 hash, installs the extensions offline, and adds the ID of each installed extension to the record file `.backscratcher-code-server-defaults` in the user data directory, one per line.  
Extensions in the record file are not installed by later `install` runs.  
Extensions that `download` skipped are not recorded, so running `install` again with a kit that has them installs them.  
If installation fails partway, only the installed extensions are recorded, and the next `install` run retries the rest.  
An empty record file is taken as recording nothing.

### Restoring defaults

Settings modified in code-server and extensions uninstalled by the user are not overwritten or restored when `install` runs again.  
To restore the defaults, delete whichever of `User/settings.json`, `Machine/settings.json`, or the record file `.backscratcher-code-server-defaults` you want to reset in the target's user data directory, then re-run `install`.  
To restore a single extension, delete its ID line from the record file.

## Installing additional extensions

In a closed network, code-server cannot reach the Open VSX marketplace directly.  
Use either of the following approaches to install additional extensions:

- **Uploading a `.vsix` file**: Have the agent upload a `.vsix` file from the client and install it with `install --extension <file>`.
- **Using the [HTTP proxy through the client](client-proxy.md)**: Enable `--permit-proxy` on the target and `--proxy` on `bridge` with `--proxy-allow-host open-vsx.org:443` and `--proxy-allow-host openvsx.eclipsecontent.org:443` (one `--proxy-allow-host` with comma-separated values also works). Because code-server uses `HTTPS_PROXY` to reach the marketplace, both `install --extension <ID>` and installing from the Extensions view in the browser work.

When `HTTPS_PROXY` or `HTTP_PROXY` is set, `start` adds `127.0.0.1`, `localhost`, and `::1` to `NO_PROXY` before starting code-server.  
Requests from terminals and extensions to the target itself (`127.0.0.1`, `localhost`) therefore do not go through the proxy.

When using the Extensions view in the browser, different operations originate from different sides:

Table: Connectivity for the Extensions view

| Operation | Origin | Required connectivity |
| --- | --- | --- |
| Searching and viewing extension details | Client browser | Direct access from the browser to `open-vsx.org` and `openvsx.eclipsecontent.org` (does not pass through the `bridge` proxy) |
| Installing an extension | Target code-server | The two `--proxy-allow-host` rules above on `bridge` |

- Installing an extension from a publisher for the first time prompts you to trust the publisher.
- `proxy_status` on `bridge` may report `mobile.events.data.microsoft.com` (telemetry) as denied; extension search and installation work without it.

## Client-side name resolution in extension and agent hosts

To use client-side name resolution in the extension and agent hosts of a Linux target as well, see the [patched-copy mode of remote-dns](remote-dns.md#extension-and-agent-hosts-in-code-server). This mode is used only when you select it explicitly.

In this mode, `start.sh` makes an independent copy (`code-server-<version>-remote-dns-v1`) of a supported distribution and patches only that copy. The patch sets the session's DNS adapter again just before child processes such as the extension host start.  
Normal startup uses the original distribution.

## Stopping and uninstalling

- **Stopping**: The agent calls `forward_close` and `job_stop` (both also stop automatically when the MCP session ends).
- **Uninstalling**: Run `uninstall` after `job_stop`. By default, `uninstall` removes only the code-server binary directory while keeping configuration, user data, extensions, and the uploaded kit. Pass `--purge` (`-Purge` on Windows) to remove all of them. On Linux, `--purge` also removes the session socket that `start.sh` may have created (`$XDG_RUNTIME_DIR/backscratcher-code-server-ipc.sock`, or the folder `/tmp/backscratcher-code-server-<uid>/`).
- **Client-side files**: `uninstall` does not delete files on the client. The user deletes `~/.config/backscratcher-code-server/<target name>/config.yaml` (it contains the password) and the archives and extensions that `download` fetched into `packages/` when they are no longer needed (the agent asks the user before deleting them).

File locations on the target are listed below.  
Because `backscratcher-code-server` uses its own directory names separate from [code-server-launcher](https://github.com/Hondarer/code-server-launcher), it does not conflict with a launcher-installed instance on the same machine.

Table: File locations on the target

| Purpose | Linux | Windows |
| --- | --- | --- |
| Uploaded kit | `~/.local/share/backscratcher-code-server/kit/` | `%LOCALAPPDATA%\backscratcher-code-server\kit\` |
| code-server binary | `~/.local/lib/backscratcher-code-server/code-server-<version>/` | `%LOCALAPPDATA%\backscratcher-code-server\code-server-<version>\` |
| Configuration file | `~/.config/backscratcher-code-server/config.yaml` | `%USERPROFILE%\.config\backscratcher-code-server\config.yaml` |
| User data | `~/.local/share/backscratcher-code-server/user-data/` | `%LOCALAPPDATA%\backscratcher-code-server\user-data\` |
| Extensions | `~/.local/share/backscratcher-code-server/extensions/` | `%LOCALAPPDATA%\backscratcher-code-server\extensions\` |
| Session socket | `code-server-ipc.sock` inside user data; if that path exceeds the Unix domain socket limit (107 bytes), `$XDG_RUNTIME_DIR/backscratcher-code-server-ipc.sock`, or `/tmp/backscratcher-code-server-<uid>/ipc.sock` when `XDG_RUNTIME_DIR` is unset | Named pipe (no file created) |

In addition to the paths above, code-server and its extensions may create small files (a few tens of kilobytes in total) in directories shared with other VS Code-based tools (`~/.vscode-oss-shared/`, `~/.copilot/logs/`, `~/.cache/Microsoft/`, `~/.local/state/crossnote/`, etc.; under `%USERPROFILE%` on Windows).  
Because those directories are shared, `--purge` leaves them intact, while removing `coder-logs` and `heartbeat` written by code-server.

## Required disk space

The table below gives the disk usage on the target with code-server 4.144.0 and the three default extensions.  
code-server and the extensions are maintained by third parties and their size changes with each version, so the values are approximations rounded up to 100 MiB.  
They are the same for Linux x86_64 and Windows amd64.

Table: Disk usage on the target (approximate)

| Location | Usage (approximate) |
| --- | --- |
| Kit (release archive, extensions, scripts) | about 300 MiB |
| code-server, extensions, and user data (settings) | about 700 MiB |
| Total | about 1,000 MiB |

- The directories are listed in [Stopping and uninstalling](#stopping-and-uninstalling). The kit, code-server, extensions, and user data share one file system (the home directory on Linux, the drive of `%LOCALAPPDATA%` on Windows).
- The peak usage during installation equals the total: the extracted tree is moved within the same file system, never held twice.
- Logs and caches grow after startup. A headless start added less than 1 MiB, but browser use and additional extensions add more.
- Installation needs **about 1 GiB** free on the file system of the home directory (Windows: `%LOCALAPPDATA%`). The skill checks it with `available_bytes` of `fs_stat` before sending the kit, and `transfer_push` checks before transferring. `install` checks the space it needs for code-server and the rest (`CODE_SERVER_INSTALL_MIB` in `version.env`, 768 MiB) before extracting and exits without extracting anything if it is short.
- The scripts and extensions of the kit stay after installation (they are used to reapply extensions). Remove it with an uninstall using `--purge` when it is no longer needed.
- After a successful install, `install` deletes the release archive it used (about 300 MiB) from the kit's `packages/`. To reinstall code-server, transfer the archive again.

## Updating the version

When the version in `version.env` is raised, the following stay on the target next to the new version, and `install` asks for another 768 MiB of free space.

- The old code-server installation (about 700 MiB)
- The copy of the old installation (`-remote-dns-v1`). It stays when `start.sh` made it for [client-side name resolution](#client-side-name-resolution-in-extension-and-agent-hosts).
- The release archive of the old version. It stays when `install` of that version has not succeeded since the archive was transferred.

To update:

1. Run `download`, send the kit, and run `install` for the new version (stop a running code-server with `job_stop` first).
2. Start the new version and check the login page through the forward and the extensions you use.
3. After that check, run `install.sh --prune` (Windows: `install.ps1 -Prune`). It deletes every `code-server-*` installation other than the installed version (and its `-remote-dns-v1` copy), and the release archives of other versions. Settings, user data, and extensions stay. `--prune` refuses to run while code-server is running. While you may still roll back, run `install` without `--prune`.
4. Delete the archives of old versions from `packages/` on the client.

## Transfer size and time

The table below shows reference measurements taken in a development environment (WSL) with `bridge` connected directly to `backscratcher` without SSH.  
Actual transfer times depend on the bandwidth of your SSH route (`transfer_push` sends raw binary streams over protocol v3, so framing overhead is only 16 bytes per 32 KiB chunk, about 0.05%).

Table: Transfer size and time (measured)

| Step | Linux x86_64 | Windows amd64 |
| --- | --- | --- |
| Release archive | about 300 MiB, 16 s | about 300 MiB, 17 s |
| Default extensions (3) | 1.4 MB | 1.4 MB |
| `install` (extraction and extension setup) | 9 s | Not measured |

On subsequent runs, unchanged files with matching SHA-256 hashes are skipped.

## Copying from the terminal and Edge writing hints

- **Copying from Copilot CLI**: Copying may work in an ordinary terminal while Copilot CLI shows `Copied` without updating the clipboard. To copy while keeping mouse support enabled, run `Terminal: Select All` followed by `Terminal: Copy Selection` from the Command Palette (see [Clipboard copying fails only inside Copilot CLI](coding-agents.md#clipboard-copying-fails-only-inside-copilot-cli) for details).
- **Blue dot or pencil near the cursor in Edge**: Microsoft Edge's Writing assistance may display a blue dot or pencil icon in the terminal input area. To hide it, open `edge://settings/languages` and turn off **Show writing hints** under **Writing assistance** (the parent **Use writing assistance** toggle can remain enabled).

## Security considerations

- Operations performed inside code-server's built-in terminal and file explorer do not go through `backscratcher`. None of the following restrictions and records of `backscratcher` therefore applies to them.
    - Policy restrictions (`--allow-command`, `--allow-path`, `--deny-command`, etc.)
    - Redaction (`--redact`)
    - Confirmation (`--confirm`)
    - Recording in the audit log (only the port-forward connection `forward_connect` is logged on the target)
- When the target has any restriction (`restrictions` in `sys_get_info`, including redaction and confirmation), the agent explains, whatever the entries are, that these restrictions and records do not apply, and asks for explicit user approval before proceeding.
- Target administrators control whether the port-forward path to code-server is available via `--permit-forward-local`.
- Because the local listening port on the client does not authenticate callers, other local users on the client machine can connect to it. Do not disable code-server's password authentication.
- code-server binds exclusively to `127.0.0.1` on the target and is not reachable from the target's external network interfaces.

## Maintenance

The skill scripts are adapted from `download`, `install`, `start`, and `uninstall` in [code-server-launcher](https://github.com/Hondarer/code-server-launcher), and the default settings and extension list match `code-server-container`.  
For instructions on updating the bundled code-server version, see the [Development Guide](development.md#maintaining-the-code-server-injection-skill).

## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Linux x86_64 targets (installation, startup, port forwarding, browser operation) | Verified | Linux x86_64 target machine and Podman containers (Oracle Linux 9 / 10.2, `debian:stable-slim`), code-server 4.144.0 |
| Automated tests of the skill scripts (`tests/extensions.test.sh`, `tests/install-prune.test.sh`) | Verified | CI Oracle Linux 8, 9, and 10 containers (amd64 on `ubuntu-latest`, arm64 on `ubuntu-24.04-arm`) |
| Download of the Linux arm64 (aarch64) archive of code-server 4.144.0 and the default extensions, SHA-256 check, and selection with the functions `install.sh` uses | Verified | Ran `scripts/linux/download.sh linux-arm64` on an Oracle Linux 8.10 client (WSL 2, x86_64) and confirmed that the SHA-256 matches `version.env` and the GitHub release. The selection was checked with the functions of `scripts/lib/common.sh` that `install.sh` uses, with `uname -m` made to return `aarch64` |
| Linux arm64 (aarch64) runtime on a target machine (including display language) | Unverified | None |
| Windows amd64 targets (installation, startup, port forwarding, browser operation) | Verified | Windows 11 Enterprise (build 26300, amd64) Hyper-V virtual machine, Windows PowerShell 5.1, code-server 4.144.0 |
| Multiple MCP connections using the same target user (concurrent startup on ports 8000 and 8001, continued response after `job_stop` on one, no leftover `node.exe` after disconnect) | Verified | Windows 11 Enterprise (build 26300, amd64) virtual machine |
| Display language on Linux (first-start Japanese UI `--locale ja`, offline switching via Command Palette, error stop on uninstalled `--locale fr`) | Verified | Oracle Linux 10.2 / x86_64 Podman container (`--network none`, no client proxy), code-server 4.144.0, Chrome for Testing 148 (requests other than to `127.0.0.1` blocked) |
| Generating `languagepacks.json` and writing `argv.json` (preserving comments and existing keys, regional tags, rejecting malformed input) | Verified | Automated tests (`tests/language-packs.test.mjs`) |
| Display language on Windows (`install.ps1 -Locale` registration, `argv.json` update, `-Locale fr` error stop, Japanese browser UI, `workspace URL path`, PowerShell 5.1 Japanese I/O, Japanese/English switching) | Verified | Windows 11 Enterprise (build 26300, amd64) Hyper-V virtual machine (no route to the internet), Windows PowerShell 5.1, code-server 4.144.0, operated from Chrome on the host through a local forward (administrator, Users only, and Power Users; language switching checked as administrator) |
| Non-administrator connecting user (Users, Power Users) on Windows targets (`install.ps1 -Locale` `ja`/`fr`, `start.ps1` and `/login`, refusal of `uninstall.ps1` while running, `job_stop`) | Verified | Same (connecting user removed from Administrators) |
| Installing additional extensions through the client HTTP proxy (`install --extension <ID>` and browser Extensions view) | Verified | Linux x86_64 environment, code-server 4.144.0 |
| Windows Server targets, macOS clients | Unverified | None |

## Limitations

- Windows arm64 targets and musl-based Linux environments such as Alpine Linux are not supported.
- On Windows targets, folders on UNC paths are not supported.
- Multiple MCP connections using the same target user share configuration, password, user data, and extensions, so they do not provide per-user isolation.
- Operations inside code-server's built-in terminal and file explorer do not pass through `backscratcher`, so policy restrictions, redaction (`--redact`), confirmation (`--confirm`), and audit logging do not apply.
- Targets started without `--allow-write` or bridges started with `--no-transfer` cannot deploy code-server because `transfer_push` is unavailable.
- Even with a Language Pack installed, the login screen, code-server's Welcome page section ("Next Up"), and some newer strings in VS Code 1.144.0 (newer than Language Pack 1.131.0) remain in English.
