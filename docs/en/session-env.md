# Session environment

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/session-env.md](../ja/session-env.md)) is the single source of truth (SSOT) and takes precedence if they differ.

The session environment carries environment variables set by a setup script into later commands in the same `backscratcher` session. Use it for MSVC Build Tools on Windows (`vcvars64.bat`), a Linux project's `env.sh`, and similar setup scripts.

The setup can be specified in two ways:

- After connecting, the agent or user calls `env_init`.
- The administrator specifies it with `backscratcher --mcp` startup options (`--init-shell`, `--init-command`, `--init-timeout`) (startup initialization). Every `exec_run` and `job_start` then gets the session environment from the start of the connection, even if the agent never calls `env_init`.

## How it works

`env_init` runs the setup command once in the selected shell. It records the environment immediately before and after the command and keeps the difference as the session environment. Keeping a diff rather than a full environment lets later processes retain their own base environment while applying the setup's additions, changes, and removals.

```mermaid
flowchart LR
    A["env_init"] --> B["Capture environment before setup in the same shell"]
    B --> C["Setup command"]
    C --> D["Capture environment after setup in the same shell"]
    D --> E["Store environment diff"]
    E --> F["exec_run / job_start"]
    F --> G["Apply diff to base environment"]
```

Figure: Initialize and apply a session environment

`backscratcher` itself records the environment variables: the shell that runs the setup command also starts `backscratcher` as a writer, which writes the environment of that moment to a file. Standard output is not used to carry environment variables, avoiding interference from banners and character encodings. The writer emits nothing on standard output; it saves the result as JSON in a temporary directory accessible only to the owner.

The baseline is captured after shell startup and immediately before the setup command. Variables added by shell startup (such as pwsh adding its own directory to `PATH`) therefore do not appear in the diff. Automatically configured proxy and DNS variables also normally do not appear because they are the same before and after setup.

## Usage

### MCP

First check `session_env` in `sys_get_info`. If it is already initialized, inspect the shell and variable names instead of proposing the same setup again. Ask the user which setup script to run before calling `env_init`; do not guess its path.

Pass `command`, which does the setup, to `env_init`. Optionally pass the `shell` that runs it (default: the default shell), `cwd`, `timeout_sec`, and `output_charset`. For a typical MSVC installation, call the batch file through `cmd`:

```json
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","cwd":"C:\\src","timeout_sec":120}
```

Use the syntax for the selected shell. These examples use generic script names; ask the user which file to use in the actual environment.

Table: Example command for each shell

| `shell` | Example `command` |
|---|---|
| `cmd` | `call "C:\BuildTools\VC\Auxiliary\Build\vcvars64.bat"` |
| `powershell` | `. .\env.ps1` |
| `pwsh` | `. ./env.ps1` |
| `sh` | `. ./env.sh` |
| `bash` | `. ./env.sh` |

To set up MSVC from PowerShell, check for a PowerShell initialization method such as `Enter-VsDevShell` in the user's installation. Run `.bat` files with `cmd` and the `call` command.

On success, the result has `applied: true` and the names of added, changed, and removed variables (`added`, `changed`, and `removed`). Values are not included in the response or `sys_get_info`. To inspect a value, read it individually with `exec_run`.

Later `exec_run` and `job_start` calls use the session environment. Pass `cwd` to each call as needed. For what does not carry over and for how the environment is shared, see [Limitations](#limitations).

### CLI

Keep a connection open with `backscratcher session start`, then call `env_init` through `backscratcher call` using that same session. PowerShell quoting rules can drop the double quotes of JSON passed as an argument. To avoid this, use `--json -` with standard input.

```powershell
@'
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","cwd":"C:\\src","timeout_sec":120}
'@ | backscratcher call env_init --json -
@'
{"argv":["cl","/nologo","example.c"]}
'@ | backscratcher call exec_run --json -
```

`backscratcher call` shares the environment with calls using the same session name. Stopping the session with `backscratcher session stop` discards the environment. See [Using backscratcher from agents without MCP](cli-without-mcp.md) for the CLI session and call procedure.

### Startup initialization

With the setup given as `backscratcher --mcp` startup options, backscratcher initializes automatically once per connection (see [Options in the Reference](reference.md#options) for all target options).

Table: Startup initialization options

| Option | Description |
|---|---|
| `--init-command` | Setup command line. Specifying it enables startup initialization. Write it as for the `command` of `env_init` |
| `--init-shell` | Shell that interprets `--init-command`: `cmd`, `powershell` or `pwsh` on Windows; `sh`, `bash` or `pwsh` on Linux. Default: the default shell |
| `--init-timeout` | Time limit of the initialization (for example `2m`). Default: `--timeout`. A value above `--max-timeout` is a startup error |

`--init-shell` and `--init-timeout` require `--init-command`.

```powershell
backscratcher --mcp --init-shell cmd --init-command "call C:\tools\setup-msvc.cmd" --init-timeout 2m
```

Pass values that contain spaces or quotes with `--args-b64`, made by `backscratcher args encode`. For how it works and the rules, see [Passing options in Base64 (--args-b64)](reference.md#passing-options-in-base64---args-b64).

On the local machine, run `backscratcher args encode` with the options after `--`. Quote the values by the rules of the local shell.

```console
$ backscratcher args encode -- --init-shell cmd --init-command 'call "C:\tools\setup dir\env.cmd"'
WyItLWluaXQtc2hlbGwiLCJjbWQiLCItLWluaXQtY29tbWFuZCIsImNhbGwgXCJDOlxcdG9vbHNcXHNldHVwIGRpclxcZW52LmNtZFwiIl0
```

Use the printed line as the value of `--args-b64` on the target's command line. Options that need no quoting (such as `--init-timeout 2m`) can be written as they are next to `--args-b64`. In the JSON configuration of an MCP client, give them as elements of `args`.

```json
{
  "servers": {
    "backscratcher": {
      "type": "stdio",
      "command": "C:/Users/alice/AppData/Local/Programs/backscratcher/backscratcher.exe",
      "args": ["bridge", "--", "ssh", "-T", "hop1", "ssh", "-T", "target", "C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe", "--mcp", "--init-timeout", "2m", "--args-b64", "WyItLWluaXQtc2hlbGwiLCJjbWQiLCItLWluaXQtY29tbWFuZCIsImNhbGwgXCJDOlxcdG9vbHNcXHNldHVwIGRpclxcZW52LmNtZFwiIl0"]
    }
  }
}
```

CodeBlock: `.vscode/mcp.json`

`backscratcher args decode` prints each option of a value as a JSON string, one per line, so you can check that the value is what you intended.

> [!IMPORTANT]
> When you write a value directly instead of with `--args-b64`, quote it so that it stays one argument through every shell on the way. On a target whose sshd default shell is Windows PowerShell 5.1, and when passing the value from Windows PowerShell 5.1 as an argument of a native command, double quotes inside the value do not reach the child process, so write them as `\"` (for example `--init-command 'call \"C:\tools\setup dir\env.cmd\"'`).

The initialization starts in the background after the client connects and its first request (normally `initialize`) arrives. The first MCP responses do not wait for it.

- Until it finishes, `exec_run`, `job_start`, `env_init`, and `env_clear` wait without starting. While waiting they report progress, and cancelling the call ends only the wait (the initialization continues). The wait does not count against the tool's `timeout_sec`.
- Other tools such as `sys_get_info`, file, and search tools do not wait.
- On success, the result is stored in the same single session environment as `env_init`. A later `env_init` replaces it and `env_clear` removes it.
- On failure (non-zero exit, timeout, or capture failure), the connection stays open. `exec_run` and `job_start` run no command and return an error with the reason, including a summary of standard error with `--redact` applied. A successful `env_init`, or `env_clear`, recovers (a failing `env_init` changes nothing).
- If the connection closes before initialization finishes, its process tree is stopped and its temporary directory removed.
- Initialization is not retried automatically.

`session_env` in `sys_get_info` shows the state:

Table: Fields of session_env in sys_get_info

| Field | Description |
|---|---|
| `state` | `initializing` (startup initialization running), `failed` (startup initialization failed and has not been recovered), `ready` (otherwise) |
| `source` | Where the current state comes from: `startup` or `env_init`. Omitted before any initialization and after `env_clear` |
| `initialized` | `true` when the session environment is not empty |
| `shell` | Shell used for the setup. Returned only when `initialized` is `true` |
| `initialized_at` | Initialization time (RFC 3339). Returned only when `initialized` is `true` |
| `added`, `changed`, `removed` | Names of the added, changed, and removed environment variables. Returned only when `initialized` is `true` |

## Behavior

- Each `env_init` starts from `backscratcher`'s original environment and replaces the previous session environment on success. To combine setups, put them in one `env_init` command. Repeating initialization does not accumulate `PATH` entries.
- If setup exits non-zero, times out, is cancelled, or its environment cannot be captured, the previous session environment is unchanged, and the result includes the exit code, standard output, standard error, and reason.
- A setup command that reports an error but exits with code 0 is treated as successful.
- `env_clear` discards the stored diff. Processes already running keep the environment they started with.
- When `env_init` is exposed, or startup initialization is configured, `sys_get_info` returns `session_env`. For its fields, see the table in [Startup initialization](#startup-initialization).

Child process environments are composed in this order:

```mermaid
flowchart LR
    A["backscratcher environment"] --> B["Session environment"]
    B --> C["Automatic proxy and DNS settings"]
    C --> D["--unset-env"]
    D --> E["Call env"]
```

Figure: Environment application order for child processes

The session environment applies to `exec_run` and `job_start` (including pseudo-terminal jobs). It is not applied to `exec_sudo`, admin tools, or `env_init` itself. Later proxy and DNS settings take precedence, variables matching `--unset-env` are removed, and the call's `env` is applied last.

The diff ignores names starting with `=`, `PWD`, `OLDPWD`, `SHLVL`, `_`, `BACKSCRATCHER_ENV_CAPTURE`, `BACKSCRATCHER_ENV_CAPTURE_EXE`, `PSModulePath`, and `PSExecutionPolicyPreference`. Name comparisons are case-sensitive on Linux and case-insensitive on Windows. Entries containing invalid UTF-8 are treated as unchanged, and added, changed, and removed names are returned in sorted order.

## Restrictions and audit

`env_init` has the same restrictions as `exec_run`. `--allow-command` must allow the shell itself, and `--deny-command` checks the original command text before capture commands are added. `--allow-path` and `--allow-read-path` check `cwd` as a read path. `--unset-env` applies to both the setup process and subsequent child environments. The default read-only mode (without `--allow-write`) hides both `env_init` and `env_clear`.

Startup initialization is administrator configuration given at startup: tool-call restrictions (`--tools`, `--allow-write`, `--confirm`, `--allow-command`, `--deny-command`, `--allow-path`, `--allow-read-path`) do not apply to it. `--unset-env` applies to the initialization process and later child processes, and `--redact` applies to the failure reason.

While `--allow-command` is set, `env_init` returns an error and leaves the session environment unchanged if its setup command adds, changes, or removes a variable that affects how executables are found and loaded, such as `PATH`, `PATHEXT`, `LD_PRELOAD`, or `LD_LIBRARY_PATH` (the list is in [Allowed commands and environment variables](operations.md#allowed-commands-and-environment-variables)). A call to `exec_run` or `job_start` that sets the same variables in `env` is rejected too.

Startup initialization (`--init-command`) is trusted as administrator configuration, and its `PATH` changes are used as the baseline `PATH`. While `--allow-command` is set, a program started with `argv` can only be the executable that the baseline `PATH` resolves its name to. Any other file is rejected. `--allow-command` is not an OS permission boundary; if a shell is allowed, `PATH` can be changed inside the shell.

The audit log records `session_env_init` and `session_env_clear`. Initialization records include the origin (`source`: `startup` or `env_init`), shell, result, and variable names or failure reason. Environment variable values and the startup initialization command are not recorded. However, the `env_init` command is recorded as an ordinary `tool_call` argument, so do not put secrets in its command text.

## Environment after reconnection

The `environment_recovery` field of `session status` reports the last completed reconnect. It is initially absent. Wait while `reconnecting`. It is `not_needed` without saved settings, `applied` when `env_init` returns `applied=true` without an error, and `failed` otherwise. Even when `ready`, check warnings, the audit log and `session_env` in `sys_get_info` before rerunning `env_init` if needed. Manual setup leaves this record intact. Only the last successful setup is saved. A successful `env_clear` removes it.

## Verified scope

Table: Verified scope of the session environment

| Target | Status | Method and environment |
|---|---|---|
| Reapplying the environment on reconnect | Verified | Automated tests (WSL, Oracle Linux 8.10, amd64, glibc 2.28, Go 1.27.5) |
| Automated tests (Windows) | Verified | `go test ./...` on Windows 11 x86_64 (including session environment tests with Windows PowerShell 5.1 and pwsh 7.7) |
| Automated tests (Linux) | Verified | Linux/amd64 test binaries (`CGO_ENABLED=0`) under WSL on Oracle Linux 8 x86_64 |
| CI (Ubuntu, Windows, macOS) | Verified | GitHub Actions: `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), and `macos-26-intel` (amd64 macOS) running `go test ./...` (`ubuntu-latest` also runs `go test -race ./...`) |
| Startup initialization (automated tests) | Verified | `go test ./...` on Windows 11 x86_64 (in-memory MCP: start after connection, waiting, state, failure/recovery, restrictions, audit records, option parsing, `probe.sh` quoting) |
| Passing startup options with spaces or quotes through `--args-b64` (automated tests) | Verified | `go test ./cmd/backscratcher`. Output of `backscratcher args encode` passed to `--args-b64` restores `--init-command` and other values containing spaces, `"`, `'`, `$`, `\`, newlines, and non-ASCII characters. WSL2 (Oracle Linux 8.10, amd64), Go 1.27.4 |
| Startup initialization (real machine) | Verified | Windows 11 (x64) real machine, target started directly without SSH (`backscratcher session start -- backscratcher --mcp --init-shell cmd --init-command ...`), MSVC `cmd` batch file (CRLF) in a directory with spaces: `sys_get_info` returned `initializing` without waiting; earlier `exec_run` waited and built with MSVC 19.44 `cl.exe` (`powershell`, `cmd`, `argv`); failure returned error with reason (`--redact` applied); `env_init`/`env_clear` recovered; audit records; `probe.sh` did not wait |
| Pinning with `command=` in `authorized_keys` | Verified | WSL2 `ssh -T` to a Podman container (Oracle Linux 10.2, OpenSSH 9.9p1, backscratcher v20261208.0.0 linux-amd64); confirmed startup options (`--allow-write`, `--redact`, etc.) can be pinned with `command=` in `authorized_keys` and `ForceCommand` in `sshd_config` |
| Failure with `env_init` and `env_clear` hidden | Verified | Automated test (in-memory MCP). CI (GitHub Actions: `ubuntu-latest`, `ubuntu-24.04-arm` (arm64 Linux), `windows-latest` (Windows Server 2025), `macos-latest` (`macos-26-arm64`, arm64), `macos-26-intel` (amd64 macOS)) and Linux (WSL2) |
| Real MSVC environment import | Verified | Windows 11 (x64) real machine, target started directly without SSH (`backscratcher session start -- backscratcher --mcp`): imported MSVC `cmd` batch file (CRLF) via `env_init`, built and ran with MSVC 19.50 `cl.exe` (`powershell`, `cmd`, `argv`); checked re-initialization, keeping environment on failure, `env_clear`, and no values in audit log |
| SSH to a Linux target | Verified | WSL2 `ssh -T` to a Podman container (Oracle Linux 10.2, OpenSSH 9.9p1, backscratcher v20261208.0.0 linux-amd64): adding env var and updating `PATH` via `env_init`, propagation to `exec_run`/`job_start`, clearing with `env_clear`, and no persistence after `session stop` reconnect (unverified on a real Linux machine) |
| SSH connections to arm64 Linux (CI `ubuntu-24.04-arm`; same steps on `ubuntu-latest`) | Verified | CI (`ssh-e2e.test.sh` in `skills` job). Runner OpenSSH 9.6p1 connects via `127.0.0.1` published port to sshd (OpenSSH 9.9p1) in an Oracle Linux 10.3 container on Docker Engine. Runs connect skill `detect.sh`, `deploy.sh`, `status.sh`, `probe.sh`, and via `session start`: `sys_get_info` (`arm64`), `exec_run`, `fs_write`, `fs_read`, `transfer_push` (1 MiB, matching SHA-256), `env_init` (seen by next `exec_run`), `forward_open` local forward, HTTP proxy (container `curl` to local listener, `proxy_status` event), and `--remote-dns` `getaddrinfo` (`getent ahosts`) with `dns_status` |
| SSH to an arm64 Windows real machine | Unverified | None |
| SSH connections to Windows Server 2025 (CI `windows-latest`) | Verified | CI (`ssh-windows.test.sh` in `ssh-windows` job). On `windows-latest` (Windows Server 2025 Datacenter, 10.0.26100.33828), starts OpenSSH server (OpenSSH_for_Windows 9.5p2) and registers the runner administrator's test key in `administrators_authorized_keys`; Git for Windows bash connects to `127.0.0.1` via OpenSSH client (OpenSSH 10.6p1). With sshd `DefaultShell` set in turn to unset (cmd), Windows PowerShell 5.1, PowerShell 7, and Git for Windows bash, each run executes connect skill `detect.sh`, `deploy.sh`, `status.sh`, `probe.sh`, `uninstall.sh`, and via `session start`: `sys_get_info`, `exec_run`, `fs_write`, `fs_read`, `env_init` (applied to next `exec_run`), and `forward_open` local forward (one request to a local listener) |
| Real macOS machine | Unverified | None |

## Limitations

- Only environment variables carry over. The working directory, functions, aliases, shell options, and unexported shell variables do not.
- The session environment is shared by the connection and is not isolated per caller.
- If `backscratcher` is forcibly terminated, its temporary directory may remain. The directory is created with owner-only access.
- `--init-command` is a startup argument of `backscratcher`, so other users of the same target may see it in the process list (`ps`, Task Manager, and so on). Do not put secrets (passwords, tokens) directly in `--init-command`; reference them from inside the script or from a file only the owner can read.
- When the default read-only mode (no `--allow-write`) or `--tools` hides `env_init` and `env_clear`, a failed startup initialization cannot be recovered during the connection: `exec_run` and `job_start` keep returning errors. Fix the setup or the options and restart `backscratcher --mcp`. In such configurations, check after connecting that `session_env.state` is not `failed`.
- Startup initialization is not subject to user confirmation through `--confirm`. If confirmation is required, use `env_init` instead of the startup options.
- Standard output and standard error of startup initialization are not returned, except for the summary in a failure reason. To see them, run the same command with `env_init`.
- `probe.sh` (in the `backscratcher-connect` skill) checks only that the startup options are accepted; it does not wait for the initialization to finish.
