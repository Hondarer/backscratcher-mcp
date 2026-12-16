# backscratcher overview

backscratcher runs **on the remote host** over SSH stdio (including multi-hop routes) and executes every operation there. Without port forwarding, SFTP, or secondary connections, these tools are the only interface to the host.

- Paths, programs, environment variables, and permissions belong to the remote host and the user running backscratcher. Local files are not visible.
- All text sent and received is UTF-8. Host encodings (Shift_JIS, EUC-JP, UTF-16, etc.) are converted on the remote host. See topic `encoding`.
- Each call returns at most the server output limit. Larger results are truncated and flagged with `truncated` or `stdout_truncated`. Narrow the request instead of retrying the same call.
- Tool errors include a message explaining what to change.
- The administrator may restrict tools, paths, commands, or network destinations. See `sys_get_info` (`tool_groups`, `restrictions`) and topic `policy`; rejected calls state the reason.

## Tools at a glance

| Task | Tool |
|---|---|
| Read these usage guides by topic | `help_get` |
| Inspect host OS, shell, encodings, and user; CPU usage (`sample_ms`) and cgroup limits | `sys_get_info` |
| List a directory | `fs_list` |
| Find files by name or path glob (`**/*.py`) | `search_find` |
| Search file contents (regex, context lines) | `search_grep` |
| Read a text file by lines, the last lines (`tail_lines`), or any file by byte range | `fs_read` |
| Replace exact text in a file (the result includes a unified `diff`) | `fs_edit` |
| Create or overwrite a file, append, write at an offset | `fs_write` |
| Create directories, move, copy, delete | `fs_mkdir`, `fs_move`, `fs_copy`, `fs_remove` |
| Create a symbolic link | `fs_symlink` |
| Change the mode of an existing file or directory | `fs_chmod` |
| File attributes | `fs_stat` |
| Disk usage of a directory tree (like `du`) | `fs_du` |
| Query a JSON, JSONL, YAML, CSV, TSV, or INI file with a jq expression | `data_query` |
| Query a SQLite database (read-only SQL, or its schema) | `sqlite_query` |
| Compare file hashes, directories, and symbolic links | `fs_manifest` |
| Compare two text files as a unified diff | `fs_diff` |
| List or read files inside `.tar`, `.tar.gz`, `.tar.bz2`, `.tar.zst`, `.tar.xz`, `.zip`, or a single `.gz`, `.bz2`, `.zst`, `.xz` without extracting | `archive_list`, `archive_read` |
| Run a command and wait | `exec_run` |
| Long-running or interactive commands | `job_start`, `job_read`, `job_write`, `job_stop`, `job_list` |
| Set up environment variables for later commands | `env_init` |
| Clear the session environment | `env_clear` |
| Interactive terminal programs (password prompts, REPLs, ssh) | `job_start` with `pty` |
| Run as root (Linux, requires a NOPASSWD sudoers rule) | `exec_sudo` |
| Send HTTP requests from the host | `net_request_http` |
| Send and receive over raw TCP/TLS (Redis, SMTP, etc.) | `net_exchange` |
| Check DNS (record types, `nameserver`), ports, and certificates (cipher, ALPN, chain) | `net_check` |
| Listening ports (all processes sharing a socket), network interfaces with traffic counters (`sample_ms` for rates) | `net_list_listeners`, `net_list_interfaces` |
| Active TCP and UDP connections with state counts | `net_list_connections` |
| Routing table, DNS settings, hosts entries | `net_get_config` |
| List or signal processes (`sample_ms` measures `cpu_percent`; `sort: cpu_percent`) | `proc_list`, `proc_kill` |
| Inspect one process (memory, CPU time and `cpu_percent`, cgroup, open file descriptors) | `proc_inspect` |
| Services (systemd, Windows services) | `svc_list`, `svc_status`, `svc_control` |
| System logs (journald, Windows Event Log) | `log_query` |
| Application log files, plain or compressed (`.gz`, `.bz2`, `.zst`, `.xz`), with tail and grep, merged by time or filtered with `since` and `until` | `log_read_file` |
| Disk space and per-device I/O statistics (`io_stats`, `devices`) | `disk_list` |
| Docker and Podman containers, and their logs (tail, grep, `since`) | `container_list`, `container_logs` |
| Scheduled jobs: cron, systemd timers, Windows Task Scheduler | `sched_list` |
| Several read-only tools in one call; `preset: triage` is a first look at a host | `batch_call` |
| Windows registry | `reg_read`, `reg_write`, `reg_delete` |
| Transfer files between local and remote hosts (requires `backscratcher bridge`) | `transfer_push`, `transfer_pull` |
| Client proxy state and destination rules (requires `bridge --proxy`) | `proxy_status` |
| Change the client proxy's destination rules for this session (requires `bridge --proxy --proxy-allow-rule-updates`) | `proxy_rules_update` |
| Port forward state and recent connections (requires a `bridge` forward option: `--forward-local`, `--forward-remote`, `--forward-local-allow-host`, or `--forward-remote-allow-host`) | `forward_status` |
| remote-dns lookups that reached the bridge, with the result and reason of each (requires `bridge --remote-dns`) | `dns_status` |
| Open and close port forwards (requires `bridge --forward-local-allow-host` or `--forward-remote-allow-host`) | `forward_open`, `forward_close` |

Listing tools (`fs_list`, `search_find`, `search_grep`, `archive_list`, `proc_list`, `svc_list`, `disk_list`, `job_list`, `net_list_listeners`, `net_list_interfaces`, `net_list_connections`, `net_get_config`, `log_read_file`, `container_list`, and others) page the same way: when the result has `truncated: true`, pass `next_offset` as `offset` to get the next page.

Tools are exposed only when their tool group is enabled (`tool_groups` in `sys_get_info`).

## Recommended workflow

1. Call `sys_get_info` once to check `os`, `default_shell`, `cwd`, `home`, and the encodings.
2. Locate code with `search_find` and `search_grep` instead of `ls -R` or `grep -r` via `exec_run`: the dedicated tools enforce output limits, work identically on Linux and Windows, and convert encodings.
3. Read needed ranges with `fs_read` using `line_start` and `line_numbers: true`. Read the end of a log with `tail_lines`.
4. Edit with `fs_edit`, which preserves encoding, BOM, and line endings, fails safely when the target text is missing or ambiguous, and returns the unified `diff` of the change. Use `fs_write` only for new files or full rewrites.
5. Build, test, and run with `exec_run`. If a toolchain command is missing, first check `sys_get_info.session_env` and its `state`; if it is already initialized and sufficient (possibly by a startup setup), do not propose setup again. Otherwise ask the user which setup script to use, propose the exact command, and wait for agreement before using `env_init`. Never guess the script path. Use `job_start` for commands taking over a minute or requiring interactive input (`pty` when a terminal is required).
6. Inspect host services directly: call `net_request_http` against `localhost` without port forwarding, and check logs and state with `log_query`, `log_read_file`, or `svc_status`. For a misbehaving process, use `proc_list` (`sort`) then `proc_inspect`, `net_list_connections`, and `net_get_config`.

## Prompts, file resources, completion and log messages

- Prompts `investigate_high_cpu` (`pid`), `investigate_disk_full` (`path`), `investigate_network` (`host`, `port`) and `investigate_service_failure` (`service`, `since`) return step-by-step procedures that use read-only tools only. A prompt is offered only when all the tools it uses are enabled.
- The resource template `backscratcher://file/{path}` reads a file as `fs_read` does (topic `files`).
- `completion/complete` offers paths for `{path}` and `15m`, `1h`, `24h` for `since`.
- After the client sets a level with `logging/setLevel`, log messages (logger `backscratcher`, data `event`, `tool`, `message`) report policy denials, results cut at the output limit, redaction, remote-dns trouble and jobs that ended abnormally (topic `limits`).

## Topics

Call `help_get` with `topic` set to one of: `overview`, `files`, `edit`, `search`, `commands`,
`jobs`, `network`, `admin`, `transfer`, `encoding`, `windows`, `policy`, `limits`.
