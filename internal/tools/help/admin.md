# Administration

## Processes

- `proc_list`: returns `pid`, `ppid`, `name`, `command_line`, `user`, `state`, `start_time`, `memory_bytes`, `vsz_bytes`, `cpu_time_ms`, and `threads`.
  - Filters: `filter` (name or command line), `user` (owner), `state` (prefix; `R`, `S`, `D`, `Z`, `T` on Linux), and `pid` (process plus descendants via `ppid`).
  - Sorting and sampling: `sort` is `pid` (default), `memory`, `cpu`, `start_time` (oldest first), or `cpu_percent` (requires `sample_ms`). `sample_ms` (100 to 5000) waits and measures `cpu_percent` (100 = one full CPU, like `top`), adding `sampled_ms`.
  - Paging: `max_processes` defaults to 500; a truncated result carries `next_offset` for `offset`.
- `proc_inspect`: returns details for one `pid`: `exe`, `cwd`, `command_line`, `threads`, `cpu_time_ms`, `rss_bytes`, `vsz_bytes`, `swap_bytes`, `cgroup`, and `open_fds` (`fd`, `type`, `target`).
  - `open_fds` is paged by `max_fds` (default 200, max 2000; larger values are an error) and `offset`, with `total_fds` and `fds_truncated`; pass `include_fds: false` to skip descriptors.
  - `sample_ms` (100 to 5000) adds `cpu_percent` and `sampled_ms`, and errors if the process exits during sampling.
  - Linux reads `/proc`; Windows lists unavailable fields in `unsupported_fields`. Inspecting other users' processes may require root.
- `proc_kill`: sends a signal to `pid` (`terminate` default, `kill`, `interrupt`, `hangup`, etc. on Linux; `kill` on Windows). `tree: true` signals all descendants; on Linux, `sudo: true` signals via `sudo -n`. Use `job_stop` for `job_start` jobs.

## Services

- `svc_list`: lists services with `state` (`running`, `stopped`, `failed`, etc.), `start_mode` (`enabled`/`disabled` on Linux; `auto`/`manual`/`disabled` on Windows), and `pid`. Supports `filter`, `state` (`running`, `stopped`, `failed`, `starting`, `stopping`, `paused`, or `all`; anything else is an error), and paging via `offset`/`next_offset`.
- `svc_status`: returns status and details for one service (recent `systemctl status` log lines on Linux). Read-only, so it works in default read-only mode without confirmation.
- `svc_control`: runs `action` (required: `start`, `stop`, `restart`, `enable`, `disable`; Linux also supports `reload`, `mask`, `unmask`, `reset-failed`, and `daemon-reload` without `name`; Windows also supports `pause`, `continue`). Waits up to `wait_sec` (default 30; max `--max-timeout`, larger values are an error) and returns the resulting status; if unfinished, sets `in_progress: true` with current state (re-check with `svc_status`). On Windows, a `restart` whose stop does not finish within `wait_sec` is an error and starts nothing: wait for `stopped` in `svc_status`, then use `start`. A service that stops with an error instead of running is an error with its exit code, without waiting for the rest of `wait_sec`; one that ends by itself with exit code 0 is a success with `state` `stopped`.
- Privileges: on Linux, system units require root—pass `sudo: true` (`sudo -n`, needs a NOPASSWD rule) unless backscratcher runs as root, or `user: true` for user units (`systemctl --user`). On Windows, modifications require an elevated session.

## Logs

`log_query` returns structured entries (`time`, `priority`, `source`, `pid`, `message`) chronologically (newest last). With a progress token it reports entries read, without a total.

```json
{"unit": "nginx", "since": "1h", "priority": "warning"}
{"log": "kernel", "since": "30m"}
{"log": "Application", "unit": "MSSQLSERVER", "priority": "error", "max_entries": 50}
{"log": "System", "event_id": 7036, "since": "1d", "grep": "stopped"}
```

- Sources: Linux queries `journalctl` (users outside `systemd-journal` and `adm` see only their own entries unless `sudo: true`); Windows queries Event Log (`wevtutil`), with `log` as channel/log name and `unit` as provider.
- Filtering: `since` and `until` accept relative durations (`30m`, `2h`, `1d`) or timestamps. `grep` matches messages by regex (case-insensitive unless `case_sensitive: true`), scanning newest first in 1000-entry batches back to `since` or log start until `max_entries` match. `scanned` reports entries read; if `timeout_sec` (max `--max-timeout`) expires first, matches so far return with `incomplete: true`.
- Paging: `next_cursor` marks the oldest returned entry when older entries may remain (including after `truncated` or `incomplete`). Pass it as `cursor` with the same filters to read older entries.
- Extra fields: `fields` adds a `fields` map per entry—journal field names on Linux (e.g. `["_COMM", "_EXE"]`, or `["*"]` for all except `__CURSOR`, timestamps, and binary values), or `["Computer", "UserID", "Task", "Opcode", "Keywords"]` / `EventData` names on Windows (unnamed `Data` becomes `Data1`, `Data2`, ...). Missing fields are omitted.
- For application log files, use `log_read_file`, `fs_read` (`tail_lines`), or `search_grep`.

`log_read_file` reads plain-text and compressed (gzip, bzip2, zstd, xz: `.gz`, `.bz2`, `.zst`, `.xz`, detected by content) log files: a single `path`, a glob (`/var/log/app.log*`, wildcards in the last segments), or `paths`. Globs are read oldest first by modification time so rotated logs stay in order.

```json
{"path": "/var/log/app.log", "tail_lines": 200, "grep": "error|timeout"}
{"path": "/var/log/app.log*", "grep": "heartbeat", "invert_match": true, "max_matches": 100}
```

- Selection and limits: `tail_lines` (max 10000; larger values are an error) keeps each file's last lines; `grep` (Go RE2, case-insensitive unless `case_sensitive`) then filters with `before`/`after` context (max 50; larger values are an error), or `invert_match: true` for non-matching lines. Without `grep`, all lines are returned. `max_matches` (default 200, max 2000; larger values are an error), `offset`, `truncated`, and `next_offset` page results; `max_line_bytes` (default 500, max half the output limit; larger values are an error) clips each line.
- File caps and encoding: one call scans at most 1000 files and reports `files_scanned`. Encodings are auto-detected like `fs_read` (`charset`). Each compressed file (`.gz`, `.bz2`, `.zst`, `.xz`) is decompressed up to 256 MiB; past that, the remainder is skipped with a warning (or counted in `skipped` with `tail_lines`, because its last lines are unknown).
- Time ordering and filtering: `merge: true` interleaves up to 64 files in time order, and `since`/`until` (same formats as `log_query`) filter by time range; both add `time` to each match and cannot be combined with `follow` or `cursor`. Timestamps are parsed from line starts via `time_format` (`auto`, `rfc3339`, `iso`, `syslog`, `apache`, or a Go layout such as `2006-01-02 15:04:05`; `auto` picks the first format matching within the first 50 lines of each file). Timeless lines (e.g. stack traces) attach to the previous line; files with no readable timestamp are skipped with a warning. `grep`, `max_matches`, and `offset` apply to the merged order; `before`/`after` stay within the same file; `tail_lines` applies per file first.
- Following: `follow: true` returns a `cursor` at the end of each plain file; pass it back as `cursor` (`path`/`paths` may be omitted) to read only newly appended lines, waiting up to `wait_ms` (max 60000 and the server command timeout `--timeout`; larger values are an error). New files in `path`/`paths` start from their end. Incomplete trailing lines wait until terminated by a newline. `events` reports `rotated` (replaced file) or `truncated` (shortened file), after which reading restarts at byte 0 (the remainder of a renamed file is not read). Compressed (`.gz`, `.bz2`, `.zst`, `.xz`) and UTF-16 files cannot be followed (`events` has `error`). When `max_matches` stops a call, `cursor` points just after the last returned line. `tail_lines` and `offset` do not apply with `cursor`.

## Disks

- `disk_list`: lists mounted file systems (Linux) or drives (Windows) with total, used, and free bytes; `used_percent` matches `df` (`used / (used + available to current user)`). Linux adds `inodes_total`, `inodes_free`, `inodes_used_percent`, and `read_only`. Truncated lists carry `next_offset` for `offset`.
- I/O stats: `io_stats: true` adds `devices` (first page only) with cumulative `reads`, `writes`, `read_bytes`, `write_bytes`, times, and `in_progress` (Linux `/proc/diskstats`, Windows physical drives; `io_stats_error` explains if empty). `sample_ms` (100 to 5000) adds `*_per_sec` rates, `util_percent`, and `sampled_ms`.

## Host metrics

- `sys_get_info`: also reports `os_distro`, `kernel`, `uptime_sec`, `now`, `timezone`, and `memory` (`total_bytes`, `available_bytes`, `used_bytes`, `swap_total_bytes`, `swap_free_bytes`).
- Linux adds `load_avg`, `cgroup_memory_limit_bytes` (when limited: the limit at the top of `/sys/fs/cgroup`, in a container usually its own), and `cgroup` (`version`, `path`, memory usage and limit, `oom_events`, `oom_kill_events`, `cpu_limit`, CPU throttling, `pids_current`, `pids_max`).
- `sample_ms` (100 to 5000) adds `sampled_ms` and `cpu_usage` (`user_percent`, `system_percent`, `iowait_percent`, `steal_percent`, `idle_percent`, `busy_percent` as percent of all CPUs; Windows omits `iowait_percent` and `steal_percent`). Unsupported OS fields are omitted.

## Containers

- `container_list`: queries the Docker or Podman Engine API (`GET` only) and returns `id`, `names`, `image`, `state`, `status`, `health`, `restart_count`, `created`, `ports`, `labels`, `runtime` (`docker` or `podman`), and `api_version`. `all: true` includes stopped containers; `filter` matches names and image by substring. `health` and `restart_count` are populated for the first 50 running containers.
- `container_logs`: reads logs for one `container` (ID, prefix, or name) with `tail_lines` (default 200, max 10000; larger values are an error), `since`/`until` (as in `log_query`), `grep` (Go RE2, case-insensitive unless `case_sensitive`), `timestamps` (adds `time`), and `max_line_bytes`. Lines carry `stream` (`stdout`/`stderr`) except with a TTY. Exceeding the output limit drops oldest lines and sets `truncated`; an engine response over 64 MiB is an error (lower `tail_lines` or set `since`).
- `socket`: Unix socket path, or Windows named pipe (`//./pipe/docker_engine`). Defaults to the first existing of `/var/run/docker.sock`, `/run/podman/podman.sock`, `$XDG_RUNTIME_DIR/podman/podman.sock`, and `~/.docker/run/docker.sock`. Checked against `--allow-host` `unix:` rules. A permission error means the user lacks access to the socket (e.g. `docker` group or Podman's socket); socket access is root-equivalent on the host.
- containerd (`crictl`, `ctr`) and Kubernetes are not covered; use `exec_run`.

## Scheduled jobs

`sched_list` lists jobs with `source`, `name`, `schedule`, `command`, `unit`, `actions`, `user`, `enabled`, `next_run`, `last_run`, `last_result`, and `file` (inapplicable fields omitted). `source` is `all` (default), `cron`, `systemd`, or `windows` (Linux and Windows only; unsupported OS values error). `filter` matches `name`, `unit`, `command`, and `actions` by case-insensitive substring.

- cron (Linux): `/etc/crontab`, `/etc/cron.d/*`, user crontabs, and `/etc/cron.{hourly,daily,weekly,monthly}/*` (reported as `@hourly`, etc.). `schedule` is verbatim and `next_run` is not computed; unreadable files go to `warnings`.
- systemd (Linux): timers from `systemctl list-timers --all`, with `schedule` (`OnCalendar=...`) and the triggered service's `last_result`.
- Windows: Task Scheduler tasks across all folders (`schtasks /query /fo csv /v`), with hexadecimal `last_result`.

## Batch calls

`batch_call` runs up to 20 read-only tools in one call: `calls` is `[{"tool": "fs_read", "args": {...}}]`, returning `results: [{tool, result, error}]` in order.

- Failures, or unknown, disabled, non-read-only, `--confirm`, or nested `batch_call` entries, return an `error` without stopping the other calls. Every call is checked, redacted, and audited individually.
- Four calls run concurrently, dividing the output limit evenly (at least 4 KiB each). Each tool truncates its own result; re-call that tool alone with `offset` to read more.
- `preset: "triage"` (without `calls`) runs `sys_get_info` (`sample_ms: 1000`), `disk_list`, `proc_list` (`sort: cpu_percent`, `sample_ms: 1000`, `max_processes: 15`), `net_list_listeners`, and `log_query` (`since: 1h`, `priority: err` (`error` on Windows), `max_entries: 50`). Tools unsupported on the OS return an `error`.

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

- `reg_read`: reads a named `value`, or lists subkeys and values when `value` is omitted. Types return as string, string array (`REG_MULTI_SZ`), number (`REG_DWORD`, `REG_QWORD`), or base64 (binary). For `REG_EXPAND_SZ`, the output includes an `expanded` field with `%VARS%` expanded (it is an output field, not an input parameter). Listings stop at the output limit with `truncated: true` and `next_offset` for `offset`; values longer than half the output limit are cut with `data_truncated`.
- `reg_write`: sets a value (creating the key if needed), or creates the key alone when `value` is omitted.
- `reg_delete`: deletes a `value` or a key (`recursive: true` required if subkeys exist).
- `view`: `64` or `32` selects the WOW64 registry view.
