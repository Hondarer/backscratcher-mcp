# Background jobs

1. `job_start` takes the same arguments as `exec_run` and returns `id` (e.g. `job-0123456789abcdef0123456789abcdef-1`) immediately. Pass the complete opaque ID unchanged. Jobs do not survive reconnects. Check `job_list` again. Jobs have no time limit unless `timeout_sec` is set (omitted or 0 is unlimited; max `--max-timeout`, larger values are an error). At `--max-jobs` running jobs (including pty jobs; finished jobs do not count), it fails immediately without waiting: `too many running jobs (32/32, --max-jobs); stop one with job_stop: job-0123456789abcdef0123456789abcdef-3 (make test), job-0123456789abcdef0123456789abcdef-7 (tail -f /var/log/syslog)`. It lists up to 10 running jobs in start order as `id (command)` (commands over 60 characters end with `...`), appending `, and N more (see job_list)` if more exist. See topic `limits`.
2. `job_read` with `offset: 0` returns combined stdout/stderr and `next_offset`. Pass `next_offset` as `offset` for incremental reads, or a negative `offset` (e.g. `-4000`) for the tail. With `wait_sec`, `job_read` returns as soon as any output arrives after `offset`; repeat with `next_offset` until `status.running` is `false` and `more` is `false`. A finished job can still return `more: true`.
3. When the job exits, `status.running` becomes `false` and `status.exit_code` is populated.
4. `job_stop` terminates the job and its children, including backgrounded processes left after exit (on Linux, those still in its process group). `job_list` shows active jobs plus up to 50 finished jobs in this session: the ones that ended most recently. When a job ends, the earliest-ended finished jobs beyond 50 are dropped; running jobs are never dropped.

Session lifecycle:

- On a normal disconnect or exit (standard input ends, or `SIGINT`, `SIGTERM`, or `SIGHUP`, for example an SSH disconnect), the recorded process group is stopped, including children and backgrounded processes (`server &`) still in it.
- If backscratcher is killed abruptly (`kill -9`), the same processes are stopped: on Linux by a watcher process started with the first command (`bs-group-watch` in `proc_list`; leave it running), on Windows by the Job Object. Processes that left the job with `setsid` remain, as on a normal exit, and so do root processes of `exec_sudo` with a `password` (Linux). Check with `proc_list` and `net_list_listeners`.
- Do not detach processes to outlive the session (`nohup`, `setsid`, `systemd-run`, scheduled tasks); tell the user if a task needs a resident service. Managing existing services with `svc_control` remains available.
- After a bridge/session `--reconnect`, prior target jobs are gone (`job_list` omits them; `job_read` reports not found with a note that the job may have ended with the connection). Restart the work.

## Waiting for output conditions

`job_read` with `wait_sec` (max 300; larger values are an error) blocks until a condition is met or the job exits (with a progress token, reports elapsed and total seconds once per second):

| Arguments | Returns when |
|---|---|
| `wait_sec` only | Any new output arrives |
| `until: "Listening on"` | New output after `offset` matches the regex (`matched: true`), searched across new output plus up to 64 KiB before it (never before `offset`) |
| `until: "\\$ $"` or `">>> $"` | A shell or REPL prompt appears at the end of output |
| `idle_ms: 500` | New output arrives and remains quiet for 500 ms (max `--max-timeout` in ms; larger values are an error) |

- For `pty` jobs without `raw`, control sequences are stripped first; control sequences alone do not end a `wait_sec` or `idle_ms` wait. With `screen: true` they do, and `until` matches the output before stripping.
- An `until` match spanning more than 64 KiB may be missed, and because the window can start mid-line, `^` without `(?m)` can match mid-output.

## Standard input

Start with `stdin_open: true` (pipe) or `pty: true` (pseudo-terminal), then call `job_write`:

```json
{"id": "job-0123456789abcdef0123456789abcdef-3", "input": "y\n"}
{"id": "job-0123456789abcdef0123456789abcdef-3", "close": true}
```

- `input` is sent verbatim (append `\n` for a line). `close: true` closes stdin (EOF / Ctrl-D). `stdin_charset` from `job_start` applies to `job_write`.
- Within its 10-second wait, new `input` waits for earlier input (including `stdin` from `job_start`) to finish writing, then sends after it. If earlier input is still pending at 10 s, nothing is sent and it fails: `the previous input is still being written (N bytes pending); retry after the process reads it, or close stdin with close`.
- `close` while input is pending queues EOF immediately and returns; `status.stdin_open` stays true until EOF is sent. Combined `input` + `close`: if `input` times out after the write was attempted, `close` is still queued. If a check before the write fails (for example, a character that `stdin_charset` cannot represent), nothing runs, `close` is not queued, and the terminal size is not changed; the error ends with `close was not applied`.
- If the process does not finish reading `input` within 10 s, the call returns `the process did not read its input within 10s; the rest is written in the background (send close to add EOF after it)`.
- `job_stop` (`kill`) and job exit close stdin immediately without waiting: on a pty, pending input is dropped and EOF is not written; on Windows, a blocked stdin pipe write ends when the process exits.

## Pseudo-terminal (pty)

`pty: true` runs in a pseudo-terminal (Linux pty, Windows ConPTY) for programs needing a tty: `sudo`/`ssh` password prompts, REPLs (`python`, `node`, `psql`), full-screen tools (`top`), installers, and programs that buffer or suppress piped output.

- stdout and stderr share one stream; input is always open.
- By default, `job_read` strips ANSI color/cursor escapes and collapses `\r` overwrites. Pass `raw: true` for unmodified bytes.
- For full-screen apps (`top`, `vi`, `less`, menu installers), pass `screen: true` to get the rendered grid (one line per row) plus `cursor_row` and `cursor_col`; pair with `wait_sec` and `idle_ms` to wait for redraws to settle.
- Send control characters with `job_write`: `\u0003` (Ctrl-C), `\u0004` (Ctrl-D), `\u001b` (Esc), `\u001b[A` (Up arrow), `\t` (Tab), or `\r` (Enter when CR is expected). Resize with `cols` and `rows` (default 120x40; max 1024 each, larger values are an error and leave the terminal unchanged).
- Typical cycle: send input with `job_write`, then call `job_read` with `wait_sec: 30, idle_ms: 500` or `until` matching the prompt.
- On Linux, `TERM` defaults to `xterm-256color` unless overridden in `env`.

## Signals and output buffering

`job_stop` accepts `signal`:

- `kill` (default): kills the entire process tree immediately and records `signal` as `kill` while running.
- Linux signals (`interrupt`, `terminate`, `hangup`, `quit`, `stop`, `continue`, `usr1`, `usr2`): sent to the job's process group, recorded as `signal`; `job_stop` waits up to `wait_sec` (default 5; max `--max-timeout`, larger values are an error) and returns updated status.
- `pty` jobs (Linux and Windows): `interrupt` writes Ctrl-C (`\u0003`) to the terminal.

Each job buffers the most recent output up to 4x the server output limit. Older bytes discarded when output outpaces reading are reported in `dropped`; `more: true` means additional buffered output remains after `next_offset`. Without `pty: true`, many programs block-buffer piped stdout or disable prompts; pass unbuffered flags (`python -u`, `stdbuf -oL`) or use `pty: true`.

## How a job ended

When `status.running` is `false`:

- `timed_out: true`: stopped by `timeout_sec` on `job_start`. `signal` is present only if `job_stop` sent one (such as `interrupt`) before the timeout; a later `job_stop` changes neither field.
- `signal`: last signal `job_stop` sent while running, including default `kill` (`job_stop` after exit does not change `signal`).
- Neither set: exited on its own; read `exit_code`.
