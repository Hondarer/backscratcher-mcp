# Administration

## Processes

- `proc_list` returns process objects with `pid`, `ppid`, `name`, `command_line`, `user`, `state`, `start_time`, `memory_bytes`, `vsz_bytes`, `cpu_time_ms`, and `threads`. `filter` matches process name or command line; `user` matches the owner; `state` matches the state prefix (`R`, `S`, `D`, `Z`, `T` on Linux); `pid` returns a single process and its descendants (linked via `ppid`). `sort` is `pid` (default), `memory`, `cpu`, `start_time` (oldest first), or `cpu_percent` (needs `sample_ms`). `sample_ms` (100 to 5000) measures `cpu_percent` of each process over that time (100 = one full CPU, like `top`); the call waits that long and the result carries `sampled_ms`. `max_processes` (default 500) caps the result count; a truncated result carries `next_offset` for `offset`.
- `proc_inspect` shows one process by `pid` in detail: `exe`, `cwd`, `command_line`, `threads`, `cpu_time_ms`, `rss_bytes`, `vsz_bytes`, `swap_bytes`, `cgroup`, and `open_fds` (`fd`, `type`, `target`; paged by `max_fds`, default 200, and `offset`, with `total_fds` and `fds_truncated`). `include_fds: false` skips the descriptors. `sample_ms` (100 to 5000) adds `cpu_percent` and `sampled_ms`; it is an error if the process exits during sampling. Linux reads `/proc`; Windows lists what it cannot report in `unsupported_fields`. Details of other users' processes may need root.
- `proc_kill` sends a signal to `pid`: `terminate` (default), `kill`, `interrupt`, `hangup`, etc. on Linux; `kill` on Windows. `tree: true` signals all descendants. On Linux, `sudo: true` signals via `sudo -n`. To stop a job started with `job_start`, use `job_stop` instead.

## Services

- `svc_list` lists services with `state` (`running`, `stopped`, `failed`, etc.), `start_mode` (`enabled`/`disabled` on Linux; `auto`/`manual`/`disabled` on Windows), and `pid`. Filter with `filter` and `state`. A truncated list carries `next_offset` for `offset`.
- `svc_status` returns the status and details of one service (recent `systemctl status` log lines on Linux). It is read-only, so it is available in the default read-only mode and needs no confirmation.
- `svc_control` performs `action` (required: `start`, `stop`, `restart`, `enable` or `disable`; on Linux also `reload`, `mask`, `unmask`, `reset-failed` and `daemon-reload` without `name`; on Windows also `pause` and `continue`), waits up to `wait_sec` (default 30) and returns the resulting service status. When the action has not finished by then, the result has `in_progress: true` with the current state; check again with `svc_status`.
- Linux: managing system units requires root. Pass `sudo: true` (runs `sudo -n`, requiring a NOPASSWD rule) unless backscratcher runs as root, or pass `user: true` for user units (`systemctl --user`).
- Windows: modifying services requires an elevated session.

## Logs

`log_query` returns structured log entries (`time`, `priority`, `source`, `pid`, `message`) in chronological order (newest last). With a progress token it reports the number of entries read, without a total.

```json
{"unit": "nginx", "since": "1h", "priority": "warning"}
{"log": "kernel", "since": "30m"}
{"log": "Application", "unit": "MSSQLSERVER", "priority": "error", "max_entries": 50}
{"log": "System", "event_id": 7036, "since": "1d", "grep": "stopped"}
```

- Linux queries the systemd journal (`journalctl`). Users outside the `systemd-journal` and `adm` groups see only their own entries unless `sudo: true` is set.
- Windows queries the Event Log (`wevtutil`), where `log` is the log or channel name and `unit` is the provider.
- `since` and `until` accept relative durations (`30m`, `2h`, `1d`) or timestamps. `grep` filters messages by regular expression (case-insensitive unless `case_sensitive: true`) and searches the log newest first, 1000 entries at a time, back to `since` or the start of the log until `max_entries` entries match. `scanned` tells how many entries were read; when `timeout_sec` runs out first, the matches so far come back with `incomplete: true`.
- `next_cursor` is the position of the oldest returned entry, present when older entries may remain (also after `truncated` or `incomplete`). Pass it as `cursor`, with the same filters, to read the entries older than it.
- `fields` adds a `fields` map to each entry: `["_COMM", "_EXE"]` on Linux (journal field names; `["*"]` returns all but `__CURSOR`, the timestamps, and binary values), `["Computer", "UserID", "Task", "Opcode", "Keywords"]` or the names of `EventData` values on Windows (an unnamed `Data` is `Data1`, `Data2`, ...). Fields an entry lacks are left out.
- For application log files, use `log_read_file`, `fs_read` with `tail_lines`, or `search_grep`.

`log_read_file` reads plain-text and compressed (gzip, bzip2, zstd, xz: `.gz`, `.bz2`, `.zst`, `.xz`, detected by content) log files: one `path`, a glob (`/var/log/app.log*`, wildcards in the last path segments), or a `paths` list. Files from a glob are read oldest first by modification time, so rotated logs come in time order.

`merge: true` returns the lines of all files (at most 64) in time order, and `since` and `until` (same formats as `log_query`) keep the lines in a time range; both add `time` to each match. The time is read from the start of each line (`time_format`: `auto`, `rfc3339`, `iso`, `syslog`, `apache`, or a Go layout such as `2006-01-02 15:04:05`; `auto` uses the first format that reads a line in the first 50 lines of each file). A line without a time (a stack trace) belongs to the line before it. A file with no readable time is left out with a warning. `grep`, `max_matches` and `offset` apply to the merged order, `before` and `after` to lines of the same file, and `tail_lines` to each file first. They cannot be combined with `follow` or `cursor`.

```json
{"path": "/var/log/app.log", "tail_lines": 200, "grep": "error|timeout"}
{"path": "/var/log/app.log*", "grep": "heartbeat", "invert_match": true, "max_matches": 100}
```

- `tail_lines` (at most 10000) keeps the last lines of each file; `grep` (Go RE2, case-insensitive unless `case_sensitive`) then selects lines, with `before` and `after` context (at most 50). `invert_match: true` selects the lines that do not match. Without `grep`, every line is returned.
- `max_matches` (default 200, at most 2000), `offset`, `truncated`, and `next_offset` page the result. `max_line_bytes` (default 500) clips each returned line. A `.gz` file is decompressed up to 256 MiB; past that the rest is not scanned and `warnings` says so (with `tail_lines` the file counts in `skipped`, because its last lines are unknown). One call scans at most 1000 files.
- Encodings are auto-detected like `fs_read` (`charset`). `files_scanned` counts the files read.
- To follow a log, call with `follow: true`: the result also has a `cursor` (the end of each plain file). Pass it back as `cursor` (`path` and `paths` may then be omitted) to read only the lines appended since; `wait_ms` (up to 60000, capped by the server command timeout) waits for an append. Files in `path` or `paths` that the cursor lacks are followed from their end. A line without a newline at its end waits until it is complete. `events` reports `rotated` (a different file at the path) and `truncated` (the file became shorter), and the file is then read from its start; the rest of the renamed file is not read. `.gz` and UTF-16 files cannot be followed (`events` has `error`). When `max_matches` stops a call, `cursor` points just after the last returned line, so the next call continues without a gap. `tail_lines` and `offset` do not apply with `cursor`.

## Disks

`disk_list` lists mounted file systems (Linux) or drives (Windows) with total, used, and free bytes. `used_percent` matches `df`: used / (used + space available to the current user). On Linux it also reports `inodes_total`, `inodes_free`, `inodes_used_percent`, and `read_only`. A truncated list carries `next_offset` for `offset`. `io_stats: true` adds `devices` (first page only): cumulative `reads`, `writes`, `read_bytes`, `write_bytes`, times, and `in_progress` per block device (Linux `/proc/diskstats`, Windows physical drives; `io_stats_error` says why it is empty). With `sample_ms` (100 to 5000) each device also gets `*_per_sec` rates and `util_percent`, and the result carries `sampled_ms`.

## Host metrics

`sys_get_info` also reports `os_distro`, `kernel`, `uptime_sec`, `now`, `timezone`, and `memory` (`total_bytes`, `available_bytes`, `used_bytes`, `swap_total_bytes`, `swap_free_bytes`). On Linux it adds `load_avg`, `cgroup_memory_limit_bytes` in a container with a limit, and `cgroup` (`version`, `path`, memory usage and limit, `oom_events`, `oom_kill_events`, `cpu_limit`, CPU throttling, `pids_current`, `pids_max`). With `sample_ms` (100 to 5000) it measures `cpu_usage` (`user_percent`, `system_percent`, `iowait_percent`, `steal_percent`, `idle_percent`, `busy_percent`, in percent of all CPUs; Windows has no `iowait_percent` or `steal_percent`) and `sampled_ms`. Fields the OS does not provide are omitted.

## Containers

- `container_list` lists containers through the Docker or Podman Engine API (`GET` requests only): `id`, `names`, `image`, `state`, `status`, `health`, `restart_count`, `created`, `ports`, `labels`, with `runtime` (`docker` or `podman`) and `api_version`. `all: true` includes stopped containers; `filter` matches names and image by substring. `health` and `restart_count` are filled for the first 50 running containers.
- `container_logs` reads the logs of one `container` (ID, a leading part of it, or name): the last `tail_lines` lines (default 200, at most 10000), `since` and `until` (as in `log_query`), `grep` (Go RE2, case-insensitive unless `case_sensitive`), `timestamps` for `time` on each line, and `max_line_bytes`. Lines carry `stream` (`stdout` or `stderr`), except for a container with a TTY. When the output limit is exceeded, the oldest lines are dropped and `truncated` is set.
- `socket` is a Unix socket path, or on Windows a named pipe (`//./pipe/docker_engine`). By default the first existing of `/var/run/docker.sock`, `/run/podman/podman.sock`, `$XDG_RUNTIME_DIR/podman/podman.sock` and `~/.docker/run/docker.sock` is used. The socket is checked against the `unix:` rules of `--allow-host`. A permission error means the user needs access to the engine socket (the `docker` group, or Podman's own socket). Access to the socket is root-equivalent on the host.
- containerd (`crictl`, `ctr`) and Kubernetes are not covered; use `exec_run`.

## Scheduled jobs

`sched_list` lists scheduled jobs with `source`, `name`, `schedule`, `command`, `unit`, `actions`, `user`, `enabled`, `next_run`, `last_run`, `last_result` and `file` (fields that do not apply are omitted). `source` is `all` (default), `cron`, `systemd` or `windows`; a value the OS does not have is an error, and macOS is not supported. `filter` matches name and command by substring.

- cron (Linux): `/etc/crontab`, `/etc/cron.d/*`, user crontabs and `/etc/cron.{hourly,daily,weekly,monthly}/*` (returned with `@hourly` and so on). `schedule` is as written and `next_run` is not computed. Unreadable files go to `warnings`.
- systemd (Linux): timers from `systemctl list-timers --all`, with `schedule` (`OnCalendar=...`) and the `last_result` of the service the timer starts.
- Windows: Task Scheduler tasks of all folders (`schtasks /query /fo csv /v`), with `last_result` as a hexadecimal code.

## Batch calls

`batch_call` runs up to 20 read-only tools in one call: `calls` is `[{"tool": "fs_read", "args": {...}}]` and the result is `results: [{tool, result, error}]` in the same order. A call that fails, or names a tool that is unknown, not enabled, not read-only or `batch_call` itself, gets an `error` and does not stop the others. Each call is checked, redacted and audited like the same tool called alone. A tool that needs confirmation (`--confirm`) cannot be called in a batch. Four calls run at a time, and the output limit is divided between the calls (at least 4 KiB each), so each tool truncates its own result: to read more, call that tool alone with `offset`.

`preset: "triage"` (without `calls`) runs `sys_get_info` (`sample_ms: 1000`), `disk_list`, `proc_list` (`sort: cpu_percent`, `sample_ms: 1000`, `max_processes: 15`), `net_list_listeners` and `log_query` (`since: 1h`, `priority: err`, `max_entries: 50`). Calls for tools the OS does not support get an `error`.

```json
{"preset": "triage"}
{"calls": [{"tool": "svc_status", "args": {"name": "nginx"}}, {"tool": "log_query", "args": {"unit": "nginx", "since": "1h"}}]}
```

## Windows registry

```json
{"key": "HKLM\\SOFTWARE\\Microsoft\\Windows NT\\CurrentVersion", "value": "ProductName"}
{"key": "HKCU\\Software\\MyApp", "value": "Level", "type": "REG_DWORD", "data": 3}
{"key": "HKCU\\Software\\MyApp", "recursive": true}
```

- `reg_read` reads a named `value`, or lists subkeys and all values when `value` is omitted. Values are returned as a string, string array (`REG_MULTI_SZ`), number (`REG_DWORD`, `REG_QWORD`), or base64 string (binary). `expanded: true` expands `%VARS%` in `REG_EXPAND_SZ` values. A listing stops at the output limit with `truncated: true` and `next_offset` (pass it as `offset` to continue); data longer than half the output limit is cut and marked `data_truncated`.
- `reg_write` sets a value (creating the key if needed) or creates the key alone when `value` is omitted.
- `reg_delete` deletes a value (`value`) or a key (`recursive: true` required when subkeys exist).
- `view` (`64` or `32`) selects the WOW64 registry view.
