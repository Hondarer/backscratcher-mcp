# Character encodings and line endings

All MCP requests and responses use UTF-8; backscratcher converts encodings on the remote host.

Fields named `charset` or `*_charset` identify a character encoding. Fields named `<field>_encoding` (`content_encoding`, `body_encoding`, `response_body_encoding`, ...) specify field representation: `text`, `base64`, or (for outputs) `auto`. Base64 content (`content_encoding: "base64"`) is never converted.

## Values for output_charset, stdin_charset, and charset

| Value | Behavior |
|---|---|
| `auto` | Default for reading. Uses a BOM when present, or UTF-16 detected from ASCII NUL bytes; preserves valid UTF-8, otherwise falls back to the host default. Evaluated per line for command output and search |
| `utf-8` | No conversion |
| `system` | Host default: `console_charset` for commands, `file_charset` for files (see `sys_get_info`) |
| Encoding name | `shift_jis` (`cp932`, `sjis`), `euc-jp`, `iso-2022-jp`, `gbk`, `gb18030`, `big5`, `euc-kr`, `windows-1252`, `iso-8859-1`, `utf-16le`, `utf-16be`, `cp437`, `65001`, etc. |

## Commands

- `output_charset` (default `auto`) decodes stdout and stderr. When converted, `stdout_charset` and `stderr_charset` (or `status.output_charset` for jobs) report the detected source encoding.
- `stdin_charset` encodes `stdin` and `job_write` input. The default is `utf-8`. On Windows, a PowerShell `shell` (`powershell` or `pwsh`, not a `pty` job) runs in a windowless UTF-8 console when `stdin_charset` is omitted or `utf-8`, so stdin arrives intact (messages from PowerShell and programs it runs may then be in English). An explicit `stdin_charset` other than `utf-8` uses that code page and PowerShell's own console. Started directly from a terminal, a PowerShell `shell` defaults to `system` and `argv` defaults to `utf-8`. A failed UTF-8 console setup falls back the same way (`system` for the shell, `utf-8` for `argv`). A `pty` job is outside that console and defaults to `utf-8`.

## Files

- `fs_read` and `search_grep` default to `auto` and report `charset`; `fs_read` also reports `bom` and `newline` (`lf`, `crlf`, `cr`, `mixed`).
- `fs_edit` detects and preserves the file's encoding, BOM, and line endings.
- `fs_write` writes UTF-8 unless `charset` is set. To preserve an existing file's format on a full rewrite, pass `charset` and `bom` from `fs_read`, and omit `newline` to keep the original line endings. Characters unrepresentable in `charset` (e.g. emoji in Shift_JIS) fail without modifying the file.
- `newline` is `keep` (default, also `mixed`), `lf`, `crlf`, or `cr`. `lf`, `crlf`, and `cr` convert CRLF, LF, and lone CR alike in `content` before writing. The `newline` that `fs_read` reports describes the content; it is not an instruction for `fs_write`.
- BOM-less UTF-16 is auto-detected only when ASCII characters or line breaks are present; specify `utf-16le` or `utf-16be` explicitly for short CJK-only BOM-less UTF-16 text.
