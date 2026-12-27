# backscratcher overview

backscratcher runs **on the remote host** over SSH stdio (including multi-hop routes). Without port forwarding, SFTP, or secondary connections, these tools are the only interface to the host.

- Paths, programs, environment variables, and permissions belong to the remote host and user running backscratcher; the target's general tools cannot access local files (use `transfer_push` and `transfer_pull` when `tools/list` shows them; topic `transfer`).
- All text sent and received is UTF-8. Host encodings (Shift_JIS, EUC-JP, UTF-16, etc.) convert on the remote host (topic `encoding`).
- Results are capped at the server output limit and flagged with `truncated` or `stdout_truncated`; narrow the request instead of retrying verbatim.
- Tool errors explain what to change.
- Recommendations in this help name tools that a connection may not expose. Check `tools/list` before using a tool, and do not call one that is absent.
- Administrators may restrict tools, paths, commands, or network destinations (`sys_get_info`: `tool_groups`, `restrictions`, `capabilities`; topic `policy`). Check `available` and `conditional` for each target tool. Rejected calls state the reason. Inspect `_meta` under `backscratcher/error` for `code` and `retry`. Check execution state before retrying when `retry` is `unknown`.

## Tools at a glance

| Task | Tool |
|---|---|
| Read these usage guides by topic | `help_get` |
| Host OS, shell, encodings, user, CPU usage (`sample_ms`), cgroup limits | `sys_get_info` |
| List a directory | `fs_list` |
| Find files by name or path glob (`**/*.py`) | `search_find` |
| Search file contents (regex, context lines) | `search_grep` |
| Read text lines, tail (`tail_lines`), or byte ranges | `fs_read` |
| Replace exact text in a file (returns unified `diff`) | `fs_edit` |
| Create, overwrite, append, or write at an offset | `fs_write` |
| Create directories, move, copy, delete | `fs_mkdir`, `fs_move`, `fs_copy`, `fs_remove` |
| Create a symbolic link | `fs_symlink` |
| Change the mode of an existing file or directory | `fs_chmod` |
| File attributes | `fs_stat` |
| Disk usage of a directory tree (like `du`) | `fs_du` |
| Query JSON, JSONL, YAML, CSV, TSV, or INI with jq | `data_query` |
| Query a SQLite database (read-only SQL or schema) | `sqlite_query` |
| Compare file hashes, directories, and symlinks | `fs_manifest` |
| Compare two text files as a unified diff | `fs_diff` |
| List or read `.tar`, `.tar.gz`, `.tar.bz2`, `.tar.zst`, `.tar.xz`, `.zip`, or single `.gz`/`.bz2`/`.zst`/`.xz` without extracting | `archive_list`, `archive_read` |
| Run a command and wait | `exec_run` |
| Long-running or interactive commands | `job_start`, `job_read`, `job_write`, `job_stop`, `job_list` |
| Set up environment variables for later commands | `env_init` |
| Clear the session environment | `env_clear` |
| Interactive terminal programs (password prompts, REPLs, ssh) | `job_start` with `pty` |
| Run as root (Linux, needs a NOPASSWD sudoers rule or a user-provided `password`) | `exec_sudo` |
| Send HTTP requests from the host | `net_request_http` |
| Raw TCP/TLS exchange (Redis, SMTP, etc.) | `net_exchange` |
| Check DNS (`nameserver`, record types), ports, and TLS certificates | `net_check` |
| Listening ports and network interfaces (`sample_ms` for rates) | `net_list_listeners`, `net_list_interfaces` |
| Active TCP and UDP connections with state counts | `net_list_connections` |
| Routing table, DNS settings, hosts entries | `net_get_config` |
| List or signal processes (`sample_ms` for `cpu_percent`) | `proc_list`, `proc_kill` |
| Inspect one process (memory, CPU, cgroup, open fds) | `proc_inspect` |
| Services (systemd, Windows services) | `svc_list`, `svc_status`, `svc_control` |
| System logs (journald, Windows Event Log) | `log_query` |
| Application logs, plain or compressed (`.gz`, `.bz2`, `.zst`, `.xz`), with tail, grep, merge, `since`/`until` | `log_read_file` |
| Disk space and per-device I/O stats (`io_stats`, `devices`) | `disk_list` |
| Docker/Podman containers and logs (tail, grep, `since`) | `container_list`, `container_logs` |
| Scheduled jobs (cron, systemd timers, Task Scheduler) | `sched_list` |
| Run several read-only tools at once (`preset: triage`) | `batch_call` |
| Windows registry | `reg_read`, `reg_write`, `reg_delete` |
| Transfer files between local and remote hosts (requires `backscratcher bridge` without `--no-transfer`) | `transfer_push`, `transfer_pull` |
| Client proxy state and destination rules (`bridge --proxy`) | `proxy_status` |
| Update client proxy rules for this session (`bridge --proxy --proxy-allow-rule-updates`) | `proxy_rules_update` |
| Port forward state and recent connections (requires `bridge` `--forward-local`, `--forward-remote`, `--forward-local-allow-host`, or `--forward-remote-allow-host`) | `forward_status` |
| remote-dns lookups reaching the bridge with results and reasons (`bridge --remote-dns`) | `dns_status` |
| Open and close port forwards (`bridge --forward-local-allow-host` or `--forward-remote-allow-host`) | `forward_open`, `forward_close` |

Listing tools (`fs_list`, `search_find`, `search_grep`, `archive_list`, `proc_list`, `svc_list`, `disk_list`, `job_list`, `net_list_listeners`, `net_list_interfaces`, `net_list_connections`, `net_get_config`, `log_read_file`, `container_list`, and others) page identically: when `truncated: true`, pass `next_offset` as `offset`.

Tools appear only when their tool group is enabled (`tool_groups` in `sys_get_info`).

## Recommended workflow

1. Call `sys_get_info` once to check `os`, `default_shell`, `cwd`, `home`, and encodings.
2. Locate files with `search_find` and `search_grep` instead of `ls -R` or `grep -r` via `exec_run`: they enforce output limits, behave identically on Linux and Windows, and convert encodings.
3. Read targeted ranges with `fs_read` (`line_start` + `line_numbers: true`), or log ends with `tail_lines`.
4. Edit with `fs_edit` (preserves encoding, BOM, and line endings; fails safely on missing/ambiguous targets; returns `diff`). Use `fs_write` only for new files or full rewrites.
5. Run commands with `exec_run`. If a toolchain command is missing, check `sys_get_info.session_env` and its `state` first; if already initialized and sufficient (e.g. startup setup), do not propose setup again. Otherwise ask which setup script to use, propose the exact command, and wait for agreement before calling `env_init`. Never guess the script path. Use `job_start` for commands lasting over a minute or needing interactive/terminal input (`pty`).
6. Inspect host services directly via `net_request_http` against `localhost` (no port forwarding), and check `log_query`, `log_read_file`, or `svc_status`. For misbehaving processes, use `proc_list` (`sort`), then `proc_inspect`, `net_list_connections`, and `net_get_config`.

## Prompts, file resources, completion and log messages

- Prompts `investigate_high_cpu` (`pid`), `investigate_disk_full` (`path`), `investigate_network` (`host`, `port`), and `investigate_service_failure` (`service`, `since`) provide read-only investigation steps. Each appears only when all tools it uses are enabled.
- Resource template `backscratcher://file/{path}` reads a file like `fs_read` (topic `files`).
- `completion/complete` suggests paths for `{path}` and `15m`, `1h`, `24h` for `since`.
- After `logging/setLevel`, log messages (logger `backscratcher`; data `event`, `tool`, `message`) report policy denials, output truncation, redaction, remote-dns trouble, and abnormally ended jobs (topic `limits`).

## Topics

Call `help_get` with `topic` set to one of: `overview`, `files`, `edit`, `search`, `commands`, `jobs`, `network`, `admin`, `transfer`, `encoding`, `windows`, `policy`, `limits`. `help_get` topics are not subject to the output limit; read the whole help topic by topic from this list (there is no `all` topic).
