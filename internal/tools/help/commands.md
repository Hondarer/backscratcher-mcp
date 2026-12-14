# Running commands

## exec_run

Runs a command to completion and returns `exit_code`, `stdout`, `stderr`, and `duration_ms`. A non-zero `exit_code` is returned as a normal result rather than a tool error.

- `command` runs in a shell (`sh` on Linux, `default_shell` from `sys_get_info` on Windows) and supports pipes, redirects, and `&&`.
- `argv` executes a program directly without a shell, avoiding quoting and globbing. Prefer `argv` when arguments contain spaces, quotes, or untrusted input.
- `shell` overrides the shell: `sh`, `bash`, or `pwsh` on Linux; `cmd`, `powershell`, or `pwsh` on Windows.
- Each call spawns a new process; `cd` and `export` do not persist across calls. Pass `cwd` and `env` instead.
- Standard input is closed unless `stdin` is set, so interactive prompts fail immediately instead of hanging. Pass non-interactive flags (`-y`, `--batch`, `DEBIAN_FRONTEND=noninteractive`) or run a job with `stdin_open` (see topic `jobs`).
- `timeout_sec` caps execution time (subject to the server default and maximum). On timeout, the entire process tree is killed and the call returns `timed_out: true` with the output collected so far.
- At the `--max-exec` limit, `exec_run` and `exec_sudo` fail at once and do not wait: `too many running commands (16/16, --max-exec); wait for one to finish`. The numbers are how many calls are running and the limit. While background jobs are running, the error continues `, or stop a background job with job_stop:` and names them as `id (command)`. See topic `limits`.
- Output exceeding the server limit retains the head and tail separated by an omission marker and sets `stdout_truncated: true`. Filter verbose commands (`| tail -n 100`, `--quiet`) or redirect output to a file and read it with `fs_read`.
- Output is decoded to UTF-8 using `output_charset` (default `auto`; see topic `encoding`).
- When the client supplies a progress token, `exec_run` and `exec_sudo` emit progress notifications every second (elapsed time, output byte count, and latest line). Canceling the request kills the process tree immediately.

## exec_sudo (Linux)

Runs `sudo -n -- sh -c <command>` (with `-u <user>` when `user` is set). It counts toward `--max-exec` and returns the same limit error as `exec_run`. Without `password`, `exec_sudo` never prompts and fails with `"a password is required"` if no NOPASSWD sudoers rule matches. When sudoers restricts NOPASSWD to specific command paths and arguments, invoke `sudo` directly via `exec_run` with `argv: ["sudo", "-n", "/usr/bin/systemctl", "restart", "app"]`.

A timeout or cancellation kills the root command through sudo, with the same authentication. If it still does not end, the result has `left_running: true` and its `pid`; tell the user, since it may keep running as root on the host.

When the user provides a sudo password, pass it in `password`. backscratcher then runs `sudo -A` with itself as the askpass helper: `sudo` receives the password only when it prompts, the target command never sees it on stdin, the audit log omits it, and any occurrence in command output is replaced with `[REDACTED]`. If the command leaves processes running in its group, backscratcher keeps the password in memory only (never on disk) while they run, to kill them with `sudo -A` when the connection ends; it drops the password within about 10 seconds after they end. Pass `password` only when explicitly provided by the user. Because `proc_kill`, `svc_status`, `svc_control`, and `log_query` with `sudo: true` do not accept a password, use `exec_sudo` when a password is required. Programs that prompt on a terminal can also run in a `pty` job (`job_start` with `pty: true`, then `job_write`).

## Choosing an execution tool

| Scenario | Tool |
|---|---|
| Completes within a minute without interactive input | `exec_run` |
| Builds, test suites, downloads, servers, `tail -f` | `job_start` + `job_read` |
| Programs reading piped stdin interactively | `job_start` (`stdin_open: true`) + `job_write` |
| Password prompts, REPLs, `ssh`, `top`, or terminal-only programs | `job_start` (`pty: true`) + `job_write` |
| Set up or clear environment variables shared by later commands | `env_init`, `env_clear` |
| Reading or modifying files | `fs_*` tools instead of `cat`, `sed -i`, or `echo >` |

A background job reports why it ended in its status. `timed_out: true` means `timeout_sec` stopped it (`signal` is absent, including after a later `job_stop`). `signal` is the last signal `job_stop` sent while the job was running, including the default `kill`. When neither field is set, the command exited on its own; read `exit_code`. See topic `jobs`.

## env_init and env_clear

Each `exec_run` or `job_start` call is a separate process, so a setup script such as `vcvars64.bat` or `. ./env.sh` run inside one command does not affect the next call. `env_init` runs the setup command once and keeps the environment variables it adds, changes or removes (the session environment). `exec_run` and `job_start` then start every process with them, until `env_clear`, the next `env_init`, or the end of this connection. `exec_sudo` and the admin tools do not use them.

- `command` runs in `shell` (default: `default_shell` in `sys_get_info`) and must be written for it. Examples: `shell: "cmd"`, `command: "call \"C:\\Program Files\\...\\vcvars64.bat\""`; `shell: "bash"`, `command: ". ./env.sh"`; or `shell: "powershell"` with `Enter-VsDevShell`.
- Each call starts from the host's original environment and replaces the previous session environment. Repeating a setup does not grow `PATH`. To combine setups, put them in one command line (`call a.bat && call b.bat`).
- Only environment variables carry over: not the working directory (pass `cwd` as usual), shell functions, aliases or shell options.
- If the command exits non-zero, times out or is cancelled, the session environment is unchanged and the result has `applied: false` with `exit_code`, `stdout` and `stderr`. Read them, fix the command, and call again. A batch file that exits 0 despite errors counts as success.
- A successful result lists the names (never the values) of the variables that were added, changed or removed. To check a value, run `exec_run` (for example `echo %PATH%` or `echo $PATH`). `sys_get_info` shows `session_env`.
- The server may also run a setup at startup (`--init-shell`, `--init-command`, `--init-timeout`), in the background once the client connects. `sys_get_info`'s `session_env.state` is `initializing` while it runs (`exec_run`, `job_start`, `env_init` and `env_clear` wait for it, without counting the wait against `timeout_sec`), `failed` after it failed (`exec_run` and `job_start` then return an error with the reason until a successful `env_init` or `env_clear`), and `ready` otherwise. `session_env.source` tells whether the environment comes from `startup` or `env_init`.
- Before proposing setup, check `sys_get_info`'s `session_env`; if the needed environment is already initialized, do not propose it again. Ask the user which setup script to run, describe the exact command, and wait for agreement before calling `env_init`. Never guess its path: find it with `search_find` or ask the user.
- When the policy sets `--allow-command`, a changed `PATH` can make an allowed name point to another program. The environment is shared by every call that uses this backscratcher connection (for example every `backscratcher call` of one CLI session).
