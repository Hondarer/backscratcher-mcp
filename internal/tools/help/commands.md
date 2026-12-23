# Running commands

## exec_run

Runs a command to completion and returns `exit_code`, `stdout`, `stderr`, and `duration_ms`. A non-zero `exit_code` is a normal result, not a tool error.

- `command` runs in a shell (`sh` on Linux, `default_shell` from `sys_get_info` on Windows), supporting pipes, redirects, and `&&`.
- `argv` runs a program directly without a shell, avoiding quoting and globbing; prefer it for spaces, quotes, or untrusted input.
- `shell` overrides the shell: `sh`, `bash`, or `pwsh` on Linux; `cmd`, `powershell`, or `pwsh` on Windows.
- Each call spawns a new process, so `cd` and `export` do not persist; pass `cwd` and `env` instead.
- Standard input is closed unless `stdin` is set, so prompts fail immediately instead of hanging. Pass non-interactive flags (`-y`, `--batch`, `DEBIAN_FRONTEND=noninteractive`) or use a `stdin_open` job (topic `jobs`).
- `timeout_sec` caps execution time (default: the server default `--timeout`; max: `--max-timeout`, larger values are an error). On timeout, the process tree is killed and `timed_out: true` is returned with output collected so far.
- At the `--max-exec` limit, `exec_run` and `exec_sudo` fail immediately without waiting: `too many running commands (16/16, --max-exec); wait for one to finish`. If background jobs are running, the message appends `, or stop a background job with job_stop:` and lists them as `id (command)`. See topic `limits`.
- Output exceeding the server limit keeps head and tail separated by an omission marker and sets `stdout_truncated: true`. Filter verbose output (`| tail -n 100`, `--quiet`) or redirect to a file and read it with `fs_read`.
- Output is decoded to UTF-8 via `output_charset` (default `auto`; topic `encoding`).
- With a progress token, `exec_run` and `exec_sudo` emit progress notifications every second (elapsed time, output byte count, latest line). Canceling kills the process tree immediately.

## exec_sudo (Linux)

- Runs `sudo -n -- sh -c <command>` (with `-u <user>` when `user` is set) and counts toward `--max-exec` with the same limit error as `exec_run`.
- Without `password`, it never prompts and fails with `"a password is required"` if no NOPASSWD sudoers rule matches. When sudoers allows only specific paths/arguments, invoke `sudo` via `exec_run` with `argv: ["sudo", "-n", "/usr/bin/systemctl", "restart", "app"]`.
- Timeout or cancellation kills the root command through `sudo` using the same authentication. If it still remains alive, the result sets `left_running: true` with its `pid`; inform the user because it may keep running as root.
- When the user explicitly provides a sudo password, pass it in `password` (never pass one unprompted). backscratcher runs `sudo -A` with itself as askpass helper: `sudo` gets the password only when prompting, the command never sees it on stdin, the audit log omits it, and matching text in output becomes `[REDACTED]`. If lingering processes stay in the command's group, the password is kept in memory only (never on disk) to kill them with `sudo -A` at session end, and dropped within ~10 seconds after they exit.
- Because `proc_kill`, `svc_status`, `svc_control`, and `log_query` with `sudo: true` do not accept a password, use `exec_sudo` when one is required (or a `pty` job for programs prompting on a terminal).

## Choosing an execution tool

| Scenario | Tool |
|---|---|
| Completes within a minute without interactive input | `exec_run` |
| Builds, test suites, downloads, servers, `tail -f` | `job_start` + `job_read` |
| Programs reading piped stdin interactively | `job_start` (`stdin_open: true`) + `job_write` |
| Password prompts, REPLs, `ssh`, `top`, or terminal-only programs | `job_start` (`pty: true`) + `job_write` |
| Set up or clear environment variables shared by later commands | `env_init`, `env_clear` |
| Reading or modifying files | `fs_*` tools instead of `cat`, `sed -i`, or `echo >` |

When a job finishes, check `timed_out: true` (stopped by `timeout_sec`; `signal` is present only if `job_stop` sent one before the timeout), `signal` (last signal sent while running, including default `kill`), or `exit_code` (exited on its own). See topic `jobs`.

## env_init and env_clear

Because each `exec_run` or `job_start` spawns a fresh process, setup scripts such as `vcvars64.bat` or `. ./env.sh` do not persist. `env_init` runs a setup command once and stores the added, changed, or removed environment variables (the session environment) for subsequent `exec_run` and `job_start` calls until `env_clear`, another `env_init`, or connection end. `exec_sudo` and admin tools do not use it.

- `command` runs in `shell` (default: `default_shell` in `sys_get_info`) and must match its syntax (e.g. `shell: "cmd"`, `command: "call \"C:\\Program Files\\...\\vcvars64.bat\""`; `shell: "bash"`, `command: ". ./env.sh"`; or `shell: "powershell"` with `Enter-VsDevShell`).
- Each call starts from the host's original environment and replaces the previous session environment, so repeating setup does not grow `PATH`. Combine setups on one line (`call a.bat && call b.bat`).
- Only environment variables persist—not `cwd`, shell functions, aliases, or shell options.
- On non-zero exit, timeout, or cancellation, the session environment stays unchanged and the result has `applied: false` with `exit_code`, `stdout`, and `stderr`. Fix and retry. A batch file exiting 0 despite errors counts as success.
- On success, the result lists changed variable names (never values). Inspect values with `exec_run` (e.g. `echo %PATH%` or `echo $PATH`); `sys_get_info` shows `session_env`.
- Startup setup (`--init-shell`, `--init-command`, `--init-timeout`) runs in the background once the client connects. `session_env.state` in `sys_get_info` is `initializing` while running (`exec_run`, `job_start`, `env_init`, and `env_clear` wait without charging the wait to `timeout_sec`), `failed` after failure (`exec_run` and `job_start` error with the reason until `env_init` succeeds or `env_clear` runs), and `ready` otherwise. `session_env.source` is `startup` or `env_init`.
- Before proposing setup, check `sys_get_info`'s `session_env`; if the needed environment is already initialized, do not propose it again. Ask the user which setup script to run, describe the exact command, and wait for agreement before calling `env_init`. Never guess its path: locate it with `search_find` or ask the user.
- Under `--allow-command`, `env_init` rejects changes to `PATH` and other loader, shell-startup, or interpreter variables (and commands keep the baseline `PATH`). The session environment is shared across all calls on this backscratcher connection (including every `backscratcher call` in one CLI session).
