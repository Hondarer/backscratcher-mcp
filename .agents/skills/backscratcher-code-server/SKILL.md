---
name: backscratcher-code-server
description: Inject code-server into a backscratcher target (including closed networks without internet access), start it on the target's loopback, and open it in the user's browser through backscratcher port forwarding. It also installs default settings where none exist and default extensions not applied before. Use for requests such as "put code-server on target", "open VS Code in the browser for target", or "remove code-server from target".
---

# Injecting code-server into a backscratcher target

Install code-server on the target using archives fetched on the client, start it on `127.0.0.1` on the target (binding to the first free port in `8000`–`8079`), and forward a local port to it. The target needs no internet access; every file is verified by SHA-256 on the client and again on the target.

This skill operates through the `backscratcher` MCP tools of a session started with `backscratcher bridge`. Without MCP, run each tool as `backscratcher call TOOL` with the same arguments, and add the registration options this skill asks for to `backscratcher session start` instead (see the `backscratcher-cli` skill). To deploy `backscratcher` itself, use the `backscratcher-connect` skill. The target may also be a Linux container reached via `podman exec -i` or a similar command (`docs/en/container.md`).

Below, `$SKILL` refers to the directory containing this `SKILL.md` (`.agents/skills/backscratcher-code-server` in the repository). The user documentation is in `docs/en/code-server.md`.

## CLI coding agents

For deploying Copilot, agy, Claude Code, Codex, or Grok into the terminal, use the sibling `backscratcher-coding-agents` skill and see `docs/en/coding-agents.md`, whose verified scope lists the verified CLI versions and environments. That skill does not bundle CLI installers. Keep code-server setup in this skill and CLI deployment in the dedicated skill.

- **Client HTTP proxy**: when a CLI needs outbound access through the client, enable `--permit-proxy` on the target and `--proxy` with the required `--proxy-allow-host` rules on the bridge before starting code-server. Terminal children normally inherit the proxy environment.
- **Remote DNS (Linux/glibc)**: see [remote-dns](../../../docs/en/remote-dns.md). Enable `--remote-dns` on both ends before startup; the `backscratcher-connect` skill deploys the CI-built adapter and reports the `--remote-dns-library` path (see its Optional remote DNS section). Executed commands receive the adapter automatically.
- **Extension and agent hosts (`LD_PRELOAD` sanitization)**: some VS Code extension and agent hosts remove `LD_PRELOAD`. For user-requested DNS integration there on supported Linux distributions, use the explicit patched-copy mode below; normal startup preserves sanitization. Do not remove the sanitizer or restore arbitrary preload libraries.

## Folder layout

Table: Folder layout

| Path | Contents |
|---|---|
| `version.env` | code-server version, bundled VS Code version, target port range (`8000`–`8079`), disk space `install` needs (`CODE_SERVER_INSTALL_MIB`), and SHA-256 of each release archive |
| `defaults/User/settings.json`, `defaults/Machine/settings.json` | Default settings, installed only where no settings file exists |
| `defaults/extensions.txt` | Default extensions (`publisher.name` or `publisher.name@version`, one per line) |
| `packages/` | Release archives and `extensions/<TYPE>/` (VSIX files and `resolved-extensions.txt`) fetched by `download` (not tracked in Git) |
| `scripts/linux/download.sh`, `scripts/windows/download.ps1` | Client: fetch and verify the release archive and default extensions for target `TYPE` |
| `scripts/linux/install.sh`, `scripts/windows/install.ps1` | Target: perform offline installation, generate the configuration, and apply the default settings and extensions that are not applied yet; delete the release archive after a successful install; `--prune` / `-Prune` also deletes other versions |
| `scripts/linux/start.sh`, `scripts/windows/start.ps1` | Target: run code-server in the foreground on the first free port in `127.0.0.1:8000-8079` (via `job_start`) |
| `scripts/linux/prepare-remote-dns.sh`, `scripts/linux/remote-dns/` | Optional pinned DNS integration: build/verify an independent patched copy, retaining the original installation |
| `scripts/linux/uninstall.sh`, `scripts/windows/uninstall.ps1` | Target: remove code-server (`--purge` / `-Purge` also removes settings, data, extensions, the kit, code-server's `coder-logs` and `heartbeat`, and the session socket folder) |

`TYPE` is `linux-amd64`, `linux-arm64`, or `windows-amd64`. Other targets (such as Windows arm64) are not supported. Linux arm64 has not been verified on physical hardware.

## Rules

- Never read, print, or paste the code-server password or credential-bearing proxy URLs. `install` does not print the password; copy the configuration file to the client with `transfer_pull` and tell the user its local path.
- Do not modify the user's registration command or reconnect on your own; show the user the required changes.
- Keep code-server bound to `127.0.0.1` so it is reachable only through the port forward.
- If the user mentions a proxy without clarifying whether they mean the SSH route proxy, the internet proxy, or the target relay proxy, ask before changing anything (see "Which proxy the user means" in the `backscratcher-connect` skill).

## Procedure

### 1. Check prerequisites

1. Call `sys_get_info` and map `os`/`arch` to `TYPE` (`linux`/`amd64` -> `linux-amd64`, `linux`/`arm64` -> `linux-arm64`, `windows`/`amd64` -> `windows-amd64`). Stop and inform the user if the target is unsupported.
2. Verify that `permit_forward_local` is `true` and that `bridge` publishes `forward_open`. If either is missing, stop and ask the user to add the following options to their registration command and reconnect (quote the glob so the shell does not expand it):
   - target: `--allow-write`, `--permit-forward-local` (and allow `127.0.0.1:80[0-7]?` if the target uses `--allow-host`)
   - bridge: `--forward-local-allow-host '127.0.0.1:80[0-7]?'` (ports 8000–8079)

   ```text
   backscratcher bridge --forward-local-allow-host '127.0.0.1:80[0-7]?' -- ssh -T target /path/to/backscratcher --mcp --allow-write --permit-forward-local
   ```

3. The installation kit is transferred with `transfer_push`. If `bridge` does not publish `transfer_push` (for example, when started with `--no-transfer`), stop and inform the user. If `restrictions` in `sys_get_info` lists `Read-only (default)`, the target was started without `--allow-write`: `bridge` still starts, but `transfer_push` and the installation commands are refused, so stop and ask the user to restart the target with `--allow-write`.
4. If `restrictions` in `sys_get_info` is non-empty, whatever its entries are (including only `--redact` or `--confirm`), explain that code-server's built-in terminal and file access do not go through `backscratcher`: none of its restrictions (for example `--allow-command`, `--allow-path`, etc.), redaction or confirmation applies there, and those operations are not recorded in the `backscratcher` audit log. Proceed only after receiving the user's explicit approval.
5. On Linux targets, code-server requires glibc and a writable home directory; `install.sh` checks both before extracting. Musl-based distributions such as Alpine containers are not supported.
6. Check free disk space before sending anything. Call `fs_stat` on the target user's home directory (Linux) or `LOCALAPPDATA` (Windows; retrieve it with `exec_run` `echo $env:LOCALAPPDATA`) and read `available_bytes`. Installation needs about 1 GiB there (approximately: kit about 300 MiB plus about 700 MiB for code-server, extensions, and user data; see "Required disk space" in `docs/en/code-server.md`). If less is available, stop and tell the user how much is free and how much is needed. `transfer_push` and `install` also refuse when space runs short, but checking first avoids a partial kit.
7. Ask the user which directory code-server should open (default: the target user's home directory, `home` in `sys_get_info`).

### 2. Fetch on the client

Run on the client (the machine running the agent and `bridge`):

```sh
"$SKILL"/scripts/linux/download.sh TYPE          # Linux and macOS clients (requires curl and python3)
```

```powershell
powershell -NoProfile -ExecutionPolicy Bypass -File "$SKILL\scripts\windows\download.ps1" TYPE   # Windows clients
```

Every request goes through `curl` (`curl.exe` from `System32` on Windows), which uses the internet proxy from `HTTPS_PROXY` (`HTTP_PROXY`, `ALL_PROXY`, and `NO_PROXY` for exclusions). `curl.exe` does not read the Windows system proxy setting, so set `HTTPS_PROXY` in the session that runs `download.ps1`. Failed requests are retried 3 times.

Already verified files are skipped quickly. Report any skipped extensions (warnings and `# skipped` lines in `packages/extensions/TYPE/resolved-extensions.txt`) to the user.

### 3. Send the kit

The kit directory on the target is `<home>/.local/share/backscratcher-code-server/kit` on Linux and `<LOCALAPPDATA>\backscratcher-code-server\kit` on Windows (retrieve `LOCALAPPDATA` with `exec_run` `echo $env:LOCALAPPDATA`). Use `transfer_push` with `overwrite: true` for each item:

Table: Files to send

| `local_path` | `remote_path` |
|---|---|
| `$SKILL/version.env` | `<kit>/version.env` |
| `$SKILL/defaults` | `<kit>/defaults` |
| `$SKILL/scripts/lib` (all targets; `install` uses `language-packs.mjs`) | `<kit>/scripts/lib` |
| `$SKILL/scripts/linux` (Linux targets) or `$SKILL/scripts/windows` (Windows targets) | `<kit>/scripts/linux` or `<kit>/scripts/windows` |
| `$SKILL/packages/code-server-<version>-TYPE.tar.gz` | `<kit>/packages/` |
| `$SKILL/packages/extensions/TYPE` | `<kit>/packages/extensions/TYPE` |

The release archive is about 300 MiB and the default extensions are about 1.5 MiB; let the user know the initial transfer takes some time. Unchanged files are skipped on subsequent runs. If `transfer_push` reports `not enough space on the target`, stop and relay the message.

### 4. Install

Run with `exec_run` and `timeout_sec: 900`:

- Linux: `argv: ["bash", "<kit>/scripts/linux/install.sh"]`
- Windows: `argv: ["powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "<kit>\\scripts\\windows\\install.ps1"]`

Display language:

- The default is English. Use another language only when requested; if unspecified, ask once before installing and keep English unless the user chooses another.
- To set a language, append `--locale <language>` (Windows: `-Locale <language>`), for example `--locale ja` for Japanese.
- The kit includes the Japanese Language Pack. For other languages, add the Language Pack to `defaults/extensions.txt` and rerun `download` before sending the kit; `install` stops with `no language pack for <language> is installed` if none is available.
- `install` registers installed Language Packs (`languagepacks.json`) on every run, so the language works offline from the first start.
- To change it later, rerun `install` with `--locale` (takes effect on restart) or use "Configure Display Language" in code-server; do not open marketplace access for this. That menu always marks English as "(Current)", which is a code-server display issue; the selection still works.

What `install` does:

- Checks that `CODE_SERVER_INSTALL_MIB` (768 MiB, in `version.env`) is free before extracting, and exits without extracting if not.
- Verifies and extracts the archive, then creates the configuration file with a newly generated password (never printed).
- Copies each default settings file that does not exist yet.
- Installs the default extensions whose IDs are not in the `.backscratcher-code-server-defaults` record file yet, and records each ID.
- After a successful install, deletes this version's release archive from `<kit>/packages/` (about 300 MiB), because it is no longer needed.

Relay any errors—such as missing utilities (`tar`, `gzip`, `sha256sum`, `od`, `df`), `not enough disk space`, missing glibc, or an unwritable `HOME`—directly to the user.

### 5. Copy the configuration to the client

Use `transfer_pull` to copy `<home>/.config/backscratcher-code-server/config.yaml` (Windows: `<USERPROFILE>\.config\backscratcher-code-server\config.yaml`) to `~/.config/backscratcher-code-server/<target name>/config.yaml` on the client, and run `chmod 600` on it on Linux and macOS clients. Do not read the file contents.

`<target name>` is the name the user calls the target by: the name of the MCP server registered with the agent (for example `backscratcher-target`), or, when the target is used through `backscratcher session` (the `backscratcher-cli` skill), the session name (for example `default`). If that name does not tell targets apart (for example, the same name is used for several targets), agree on a short name with the user.

### 6. Start and forward

1. Start code-server with `job_start` and `env: {"CODE_SERVER_WORKSPACE": "<folder>"}`:
   - Linux: `argv: ["bash", "<kit>/scripts/linux/start.sh"]`
   - Windows: `argv: ["powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", "<kit>\\scripts\\windows\\start.ps1"]`
2. Wait with `job_read` (`wait_sec: 60`, `until: "HTTP server listening on"`) and extract the target port from the `HTTP server listening on http://127.0.0.1:<port>/` line. `start` selects the first free port in `8000`–`8079` (set `CODE_SERVER_PORT` in `env` to pin a specific port).
   - If the job exits early because another process claimed the port (`EADDRINUSE`), run `start` again.
   - If it exits with `no free port` or any other error, show its output to the user.
3. Call `forward_open` with `direction: "local"`, `host: "127.0.0.1"`, `port: <port>`, and `listen_port` omitted.
   - If `bridge` rejects the destination (for example, when registered with `127.0.0.1:8000` while port 8000 was already in use), stop code-server with `job_stop` and ask the user to update the rule to `--forward-local-allow-host '127.0.0.1:80[0-7]?'` (along with the target's `--allow-host`, if used) and reconnect.
4. Report the local URL `http://127.0.0.1:<listen_port>/` and the local path of the copied `config.yaml` (its `password:` line contains the login password).
   - Windows: report `http://127.0.0.1:<listen_port><path>` instead, with `<path>` taken from the `workspace URL path: <path>` line of `start.ps1` (for example `/?folder=%2FC%3A%2FUsers%2Falice`). `start.ps1` does not pass the folder to code-server, because code-server on Windows redirects to a folder URL the browser cannot open; the plain root URL opens an empty window.

Browser login sessions are scoped to the local port, so the user may need to log in again in a later session.

### Optional: remote DNS in extension and agent hosts (Linux)

Use only when the user requests this integration. See [remote-dns](../../../docs/en/remote-dns.md) for the exact scope and validation status.

- **Prerequisites**: both ends must run backscratcher with `--remote-dns`, and `sys_get_info.remote_dns` must be `true`. Let backscratcher supply `BACKSCRATCHER_DNS_LIBRARY` and `BACKSCRATCHER_DNS_SOCKET`; do not invent paths or reuse another session's metadata.
- **Enabling**: ensure the target kit has the current `scripts/linux` directory (including `prepare-remote-dns.sh` and `remote-dns/`), and add `BACKSCRATCHER_CODE_SERVER_REMOTE_DNS: "1"` to the `job_start` environment for `start.sh`. The script validates the live DNS session and prepares or verifies the sibling `code-server-<version>-remote-dns-v1` copy (reserve about 800 MiB of additional free space).
  - Supports the pinned official Linux amd64/arm64 archives of `CODE_SERVER_VERSION` in `version.env`; arm64 runtime remains unverified.
  - Unknown versions, modified files, unsafe session metadata, or a changed patched copy must fail rather than be overwritten or bypassed.
- **Scope and tracing**: the patch restores only the session DNS adapter after sanitization at four child-start boundaries; other dangerous variables stay removed. It cannot cover browser Web extensions or every extension-specific child-launch mechanism.
  - Per the remote-dns guide's verified scope, in the in-editor Chat the Copilot harness (Copilot SDK) `web_fetch` resolves through the hook in `copilot-runtime`; the Local harness offers no web page fetch tool in code-server. Name resolution by other SDK internals or by extensions in the extension host is unverified.
  - With `BACKSCRATCHER_DNS_TRACE=1`, `copilot-runtime` lookups appear in the `start.sh` job output as `[CLI subprocess] backscratcher-dns: getaddrinfo <host> ...`; diff the output around an action to attribute them.
  - When reporting, distinguish HTTP startup, library mapping in a process (`/proc/<pid>/maps`), and actual DNS calls; they establish different facts.
- **Windows targets**: this mode does not exist and is not needed. With the OS resolver routed to the loopback DNS server (`--remote-dns-configure`; see the `backscratcher-connect` skill), the extension host and terminal child processes resolve names through the client without changes to code-server. Do not set `BACKSCRATCHER_CODE_SERVER_REMOTE_DNS` on Windows.
- **Isolation and lifecycle**: existing code-server processes do not acquire this mode. For a separate validation instance, use separate ports, user data, and session sockets; do not restart unrelated sessions or share a running user-data directory, and stop its job/forward after testing. Omit the flag or set it to `0` on a later normal start to select the original distribution. The dedicated copy stays on disk until normal uninstall; do not delete it while another session uses it.

### 7. Extensions

- User-supplied `.vsix` file: upload it to the kit directory with `transfer_push`, then run `install` with `--extension <kit path>` (Windows: `-Extension`).
- Marketplace extension fetched via the client: see "Installing additional extensions" in `docs/en/code-server.md`.

### 8. Stop and remove

- Stop: call `forward_close` and `job_stop` (both also stop automatically when the MCP session ends).
- Remove: after stopping code-server with `job_stop`, run `uninstall.sh` (Windows: `uninstall.ps1`) via `exec_run`. Pass `--purge` (`-Purge`) only if the user also wants settings, user data, extensions, the kit directory, the `coder-logs` folder and `heartbeat` file that code-server writes in its shared data folder (Linux: `${XDG_DATA_HOME:-~/.local/share}/code-server/`, Windows: `%LOCALAPPDATA%\code-server\Data\`), and (Linux) the session socket folder that `start.sh` may have created (`/tmp/backscratcher-code-server-<uid>/` and `$XDG_RUNTIME_DIR/backscratcher-code-server-ipc.sock`) removed.
- Client-side files: after removing code-server, tell the user these files on the client remain and ask before deleting them: `~/.config/backscratcher-code-server/<target name>/` (contains the login password in `config.yaml`) and the fetched archives and extensions under `$SKILL/packages/`. Delete them only when the user agrees. Keep `packages/` while other targets or a later reinstall still need it.

### After a version update

When `version.env` changes to a new code-server version, each target keeps the old installation (about 700 MiB) next to the new one, and `install` asks for another 768 MiB. Two more items can remain:

- The `-remote-dns-v1` copy of the old installation, if `start.sh` created one.
- The old release archive, if it was sent but `install` of that version did not succeed (a successful `install` deletes it).

1. Run steps 2 to 4 for the new version (`download`, send the kit, `install`). Stop the running code-server with `job_stop` before `install`.
2. Start the new version (step 6) and check that it works: the login page responds through the forward, and the extensions you rely on load.
3. Only then run `install.sh --prune` (Windows: `install.ps1 -Prune`) via `exec_run`. It deletes every `code-server-*` installation and release archive of other versions (the current version and its `-remote-dns-v1` copy stay) and refuses to run while code-server is running, so stop it with `job_stop` first. Settings, user data, and extensions are kept. Run `install` without `--prune` if you may need to roll back.
4. On the client, delete archives of old versions from `$SKILL/packages/` (the new version's archive can stay until the next `download`).

To reapply the initial defaults, delete `User/settings.json`, `Machine/settings.json`, or the `.backscratcher-code-server-defaults` record file in the user data directory, and run `install` again. The record file lists the default extensions applied so far, one ID per line; delete a line to reapply that extension. Default extensions that `download` skipped are not recorded, so `install` with a kit that has them installs them.
