# Session environment

`env_init` carries environment variables set by a setup script into later commands in the same `host-shell` session. Use it for MSVC Build Tools on Windows (`vcvars64.bat`), a Linux project's `env.sh`, and similar setup scripts.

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

`host-shell` itself records the environment variables: the shell that runs the setup command also starts `host-shell` as a writer, which writes the environment of that moment to a file. Standard output is not used to carry environment variables, avoiding interference from banners and character encodings. The writer emits nothing on standard output; it saves the result as JSON in a temporary directory accessible only to the owner.

The baseline is captured after shell startup and immediately before the setup command. Variables added by shell startup (such as pwsh adding its own directory to `PATH`) therefore do not appear in the diff. Automatically configured proxy and DNS variables also normally do not appear because they are the same before and after setup.

## Usage

### MCP

First check `session_env` in `sys_get_info`. If it is already initialized, inspect the shell and variable names instead of proposing the same setup again. Ask the user which setup script to run before calling `env_init`; do not guess its path.

Pass `command`, which runs in the selected shell, and optionally `shell`, `cwd`, `timeout_sec`, and `output_encoding` to `env_init`. For a typical MSVC installation, call the batch file through `cmd`:

```json
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","cwd":"C:\\src","timeout_sec":120}
```

Use the syntax for the selected shell. These examples use generic script names; ask the user which file to use in the actual environment.

| `shell` | Example `command` |
|---|---|
| `cmd` | `call "C:\BuildTools\VC\Auxiliary\Build\vcvars64.bat"` |
| `powershell` | `. .\env.ps1` |
| `pwsh` | `. ./env.ps1` |
| `sh` | `. ./env.sh` |
| `bash` | `. ./env.sh` |

To set up MSVC from PowerShell, check for a PowerShell initialization method such as `Enter-VsDevShell` in the user's installation. Run `.bat` files with `cmd` and the `call` command.

On success, the result has `applied: true` and the names of added, changed, and removed variables (`added`, `changed`, and `removed`). Values are not included in the response or `sys_get_info`. To inspect a value, read it individually with `exec_run`.

Later `exec_run` and `job_start` calls use the session environment. The working directory, shell functions, aliases, and shell options do not carry over; pass `cwd` to each call as needed. The environment is shared by the whole connection.

### CLI

Keep a connection open with `host-shell session start`, then call `env_init` through `host-shell call` using that same session. To avoid PowerShell quoting rules breaking JSON, use `--json -` with standard input.

```powershell
@'
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","cwd":"C:\\src","timeout_sec":120}
'@ | host-shell call env_init --json -
@'
{"argv":["cl","/nologo","example.c"]}
'@ | host-shell call exec_run --json -
```

`host-shell call` shares the environment with calls using the same session name. Stopping the session with `host-shell session stop` discards the environment. See [Using host-shell from agents without MCP](cli-without-mcp.md) for the CLI session and call procedure.

## Behavior

- Each `env_init` starts from the host's original environment and replaces the previous session environment on success. To combine setups, put them in one `env_init` command. Repeating initialization does not accumulate `PATH` entries.
- If setup exits non-zero, times out, is cancelled, or its environment cannot be captured, the previous session environment is unchanged. The result includes the exit code, standard output, standard error, and reason.
- A setup command that reports an error but exits with code 0 is treated as successful.
- `env_clear` discards the stored diff. Processes already running keep the environment they started with.
- When `env_init` is exposed, `sys_get_info` returns `session_env` with the initialization status, shell, initialization time (RFC 3339), and added, changed, and removed variable names.

Child process environments are composed in this order:

```mermaid
flowchart LR
    A["host-shell environment"] --> B["Session environment"]
    B --> C["Automatic proxy and DNS settings"]
    C --> D["--unset-env"]
    D --> E["Call env"]
```

Figure: Environment application order for child processes

The session environment applies to `exec_run` and `job_start` (including pseudo-terminal jobs). It is not applied to `exec_sudo`, admin tools, or `env_init` itself. Later proxy and DNS settings take precedence, variables matching `--unset-env` are removed, and the call's `env` is applied last.

The diff ignores names starting with `=`, `PWD`, `OLDPWD`, `SHLVL`, `_`, `HOST_SHELL_ENV_CAPTURE`, `HOST_SHELL_ENV_CAPTURE_EXE`, `PSModulePath`, and `PSExecutionPolicyPreference`. Name comparisons are case-sensitive on Linux and case-insensitive on Windows. Entries containing invalid UTF-8 are treated as unchanged. Added, changed, and removed names are returned in sorted order.

## Restrictions and audit

`env_init` has the same restrictions as `exec_run`. `--allow-command` must allow the shell itself, and `--deny-command` checks the original command text before capture commands are added. `--allow-path` and `--allow-read-path` check `cwd` as a read path. `--unset-env` applies to both the setup process and subsequent child environments. `--read-only` hides both `env_init` and `env_clear`.

Changing `PATH` through the session environment can make a name allowed by `--allow-command` (for example, `cl`) refer to a same-named executable in another location. This also applies when `PATH` is changed with the `env` argument to `exec_run`; a session environment affects all later executions. `--allow-command` is not an OS permission boundary.

The audit log records `session_env_init` and `session_env_clear`. Initialization records include the shell, result, and variable names or failure reason. Environment variable values are not recorded. However, the setup command itself is recorded as an ordinary `tool_call` argument, so do not put secrets in its command text.

## Verified scope

| Target | Status | Method and environment |
|---|---|---|
| Automated tests (Windows) | Verified | Ran `go test ./...` on Windows 11 x86_64, including session environment tests with Windows PowerShell 5.1 and pwsh 7.7 |
| Automated tests (Linux) | Verified | Ran Linux/amd64 test binaries (`CGO_ENABLED=0`) under WSL on Oracle Linux 8 x86_64 |
| CI (Ubuntu, Windows, macOS) | Unverified | GitHub Actions three-OS matrix verification |
| Real MSVC environment import | Verified | On a Windows 11 (x64) machine with the target started directly without SSH (`host-shell session start -- host-shell --mcp`): imported a `cmd` batch file (CRLF line endings) that sets up MSVC with `env_init`, then built and ran a program with MSVC 19.50 `cl.exe` through `powershell`, `cmd` and `argv`; also checked re-initialization, keeping the environment on failure, `env_clear`, and that the audit log contains no values |
| SSH from a real Linux machine | Unverified | Import `source env.sh` over SSH from a Linux machine |
| arm64 | Unverified | Real-machine verification on arm64 |
| SSH to a Windows target | Unverified | Real-machine verification over SSH to a Windows target |
| Real macOS machine | Unverified | Verification on a macOS machine |

## Limitations

- Only environment variables carry over. The working directory, functions, aliases, shell options, and unexported shell variables do not.
- The session environment is shared by the connection and is not isolated per caller.
- It does not apply to `exec_sudo` or admin tools.
- If `host-shell` is forcibly terminated, its temporary directory may remain. The directory is created with owner-only access.
