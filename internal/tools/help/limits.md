# Limits, errors, and audit

- **Output limit.** Each tool result is capped at the server output limit (shown above). Command output retains the head and tail separated by `... [backscratcher: N bytes omitted] ...`. File reads stop at the limit and return continuation fields (`next_line`, `next_offset`, `truncated`). Listings and searches (`fs_list`, `search_grep`, `search_find`, `fs_manifest`, `reg_read`) return the entries that fit with `truncated: true` and `next_offset`; call again with `offset: next_offset` to continue. Count arguments are capped (`max_entries`/`max_results` 10000, `max_matches` 2000, `max_files` 20000, grep context 50 lines).
- **Timeouts.** `exec_run` and `exec_sudo` apply `timeout_sec` or the server default, up to the server maximum. Background jobs run without a timeout unless `timeout_sec` is specified.
- **Input size.** A single MCP message supports up to approximately 16 MiB. Split larger writes into chunks.
- **Errors.** Invalid arguments and failed operations return a tool error describing what to adjust. Commands that exit with a non-zero status return a normal result with `exit_code` set.
- **Terminal.** `exec_run` and standard jobs run without a terminal. Set `pty: true` on `job_start` for programs that require a tty.
- **Progress and cancellation.** Long-running `exec_run`, `exec_sudo`, `net_request_http` downloads, and bridge transfers emit progress notifications when the client provides a progress token. Canceling a request terminates the operation and kills its process tree.
- **Restrictions.** Policy rules may restrict tools, paths, executables, and network targets; see `sys_get_info` and topic `policy`.
- **Session lifecycle.** Background jobs terminate when the MCP session closes. No state persists across sessions.
- **Audit log.** Every tool call is recorded in the host audit log; file contents and stdin are logged by byte size and SHA-256 hash only; values of env, credential headers (names with token, key, secret or auth, and Cookie) and URL user information are masked. Command lines and URL query strings are logged as given.
- **Session environment audit.** The `session_env_init` audit event (with `source` `startup` or `env_init`) records added, changed and removed variable names only, never their values; on failure it records the reason. The startup `--init-command` string is not logged.
