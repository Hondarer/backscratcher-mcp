# Files

## fs_read

| Mode | Arguments | Next chunk |
|---|---|---|
| Text lines (source code, configs) | `line_start` (1-based), `max_lines` (default 2000, max 100000; larger values are an error), optional `line_numbers: true` | `next_line` |
| Text byte range (large logs) | `offset`, `max_bytes` (max: the server output limit; larger values are an error) | `next_offset` |
| Binary byte range | `content_encoding: "base64"`, `offset`, `max_bytes` (max: 3/4 of the output limit; larger values are an error) | `next_offset` |
| Last lines of a text file (logs) | `tail_lines` (max 100000; larger values are an error) | none (`eof: true`) |

- Without `line_start`, text is read from byte `offset` (default 0) up to the output limit. Byte-range reads never split a multibyte character; any trailing partial character waits for `next_offset`. If `max_bytes` cannot hold even one whole character at the position, the call fails and names the width needed (`max_bytes 1 is too small for the character at offset 0 (3 bytes); use at least 3`); call again from the same `offset` with that width.
- `tail_lines` scans backward from EOF (cheap for large logs), applies to text only, and cannot be combined with `line_start` or `offset`. With `line_numbers: true`, original line numbers are kept; if the lines exceed the output limit, the oldest are dropped and `truncated` is set.
- Negative `offset` reads the tail from a byte distance (e.g. `offset: -65536` for the last 64 KiB; `|offset| > size` starts at byte 0). `next_offset` is absolute from byte 0. Text mode skips an incomplete leading character; `base64` returns raw bytes. Cannot be combined with `line_start`, and errors on size-0 files with content (such as `/proc`).
- `eof: true` means reading stopped at EOF (a range ending exactly on the last byte reports `eof` on the next empty read). `truncated: true` means the output limit cut the range you asked for, including a returned line that is cut; continue with `next_line` (the next line to request, never before `line_start`) or `next_offset`. A read without `max_bytes` asks for "up to the output limit", so stopping there is not `truncated`: `eof: false` and `next_offset` say the file goes on.
- `sha256` (lowercase hex of raw bytes, before charset conversion and BOM removal) is returned only when reading the whole file from byte 0 with `eof: true` and not `truncated` (a negative `offset` counts as byte 0 only when `|offset| >= size`). Partial reads omit it—including `offset > 0`, `line_start > 1`, `tail_lines`, `truncated`, and the follow-up empty read after an exact-end range. For large files read in parts, use `fs_manifest`.
- Only regular files are read (named pipes, sockets, and devices are refused). Size-0 files (such as in `/proc`) are still read to EOF.
- `line_numbers: true` prefixes each line with its number and a tab (`     12\t...`), like `cat -n`. Exclude this prefix from `fs_edit` and `fs_write`.
- Reports `charset`, `bom`, and `newline`.

## File resources

- Template `backscratcher://file/{path}` (offered when `fs_read` is enabled) reads from byte 0 up to the output limit with the same policy checks, redaction, and audit log as `fs_read`. Escape every character in the absolute path except letters, digits, and `-._~` as `%XX` (e.g. `backscratcher://file/%2Fetc%2Fhostname`, `backscratcher://file/C%3A%5CWindows%5Cwin.ini`).
- If the body it returns (up to the output limit) is valid UTF-8 without NUL bytes, it returns `text` (MIME type from extension, default `text/plain`); otherwise `blob`. A character cut at the end of the body is completed from up to 3 more bytes of the file; one cut by the end of the file makes it a `blob`. Truncated results set `_meta.truncated: true` (continue via `fs_read` with `offset`).
- Missing files return "resource not found"; directories, special files, relative paths, and denied paths return an error. If `fs_read` requires `--confirm`, resource reads are refused; call `fs_read` instead.
- `completion/complete` on `path` returns directory entries matching the prefix (directories end with a separator; max 100, then `hasMore`).

## fs_write

- `mode`: `overwrite` (default), `append`, or `create` (fails if the file exists).
- `offset`: writes at a byte offset without truncating (for resuming transfers or patching binaries). Incompatible with `append`.
- `make_dirs: true` creates missing parent directories. `perm` (e.g. `"0755"`) sets permissions on new files on Linux.
- By default, existing files are truncated and rewritten in place, preserving owner, permissions, and links. `atomic: true` (also in `fs_edit`; requires `mode: "overwrite"` with no `offset`) writes a temporary file and renames it over the target so running services never see a partial file. It preserves permissions and owner (failing if ownership cannot be preserved; on Windows neither is preserved and the file inherits the ACL of its directory), follows symlinks, and drops ACLs, extended attributes, and hard links.
- `content_encoding: "base64"` writes raw bytes; otherwise `content` is text converted via `charset`, `newline` (`keep`, `lf`, `crlf`, `cr`; omit to keep the original), and `bom` (topic `encoding`).
- `mod_time` sets modification and access times after a successful write using RFC 3339 with time zone and optional fractional seconds (e.g. `2026-11-01T09:00:00+09:00` or `2026-11-01T00:00:00.123456789Z`), inclusive between `1677-09-22T00:00:00Z` and `2262-04-11T00:00:00Z` (precision depends on the file system). Validation errors leave the file untouched:
  - unparseable: `invalid mod_time "<value>" (use RFC 3339, for example 2026-11-01T09:00:00Z)`
  - out of range: `invalid mod_time "<value>" (out of range: use a time between 1677-09-22 and 2262-04-11)`
  - post-write OS failure (written content remains): `set mod_time: <OS error>`
- `expect_sha256` (64 hex digits, either case) checks the current file for every `mode` and any `offset`, before writing and before `--confirm` (without locking against a concurrent change between check and write):
  - mismatch (no write): `file changed: sha256 is <current>, expected <specified>`
  - missing (not created): `expect_sha256: file does not exist`
  - invalid format: `expect_sha256: must be 64 hexadecimal characters`
  - With `mode: "create"`, an existing file returns the create error and a missing file returns the missing-file error, so no file is created.
- Returns `sha256` of the bytes on disk only when replacing the whole file (`append` and `offset` omit it).
- Large files: write the first chunk with `mode: "overwrite"` and subsequent chunks with `mode: "append"` (no `offset`; use `offset` only to resume or update part of a file), then verify with `fs_manifest` or `expect_sha256` (also use `fs_manifest` to obtain `expect_sha256` after partial reads).

## fs_edit

Replaces exact text in an existing file and returns a unified `diff` (also on `dry_run`, truncated with a marker if needed). See topic `edit`.

## Directories and file operations

| Tool | Behavior |
|---|---|
| `fs_list` | Lists one directory (non-recursive). Use `search_find` for recursion. Continues with `offset: next_offset` |
| `fs_stat` | Returns type, size, mode, `mod_time` (of the final symlink itself, or target with `follow: true`, like `stat -L`), `link_target`, and `available_bytes` (check before large writes). `missing_ok: true` returns `exists: false` instead of an error |
| `fs_du` | Sums directory tree usage like `du`: `entries` (down to `depth` default 1, largest `bytes` first, `top` default 20, max 1000; `depth` max 10; larger values are an error) and `total` (`bytes`, `files`, `dirs`). `bytes` counts allocated blocks (`apparent: true` counts file lengths, always on Windows). Stays on one file system unless `cross_filesystems: true`; counts hard links once (non-Windows); skips symlinks below root. `timeout_sec` expiry returns partial sums with `incomplete: true`; unreadable or denied directories and files count in `errors` |
| `data_query` | Queries JSON, JSONL, YAML, CSV, TSV, or INI with a jq expression. See below |
| `sqlite_query` | Runs one read-only SQL statement or lists schema on a SQLite file. See below |
| `fs_mkdir` | Creates the directory and parents. Existing directories return `created: false` |
| `fs_move` | Renames or moves to full path `destination`. `overwrite` replaces a file, never a directory. Across file systems, copies like `fs_copy` then deletes source |
| `fs_copy` | Copies a file, or directory with `recursive: true`, recreating symlinks unfollowed. Permissions are those of the source regardless of the umask (not on Windows); file mtimes are kept, directory mtimes are not. `overwrite` replaces files via a temporary file and merges directories. Checks free space first; failed/cancelled copies clean up. Progress token reports copied/total bytes and file name |
| `fs_symlink` | Creates a symbolic link in an existing directory. See below |
| `fs_remove` | Deletes a file or directory (`recursive: true` for non-empty directories). Refuses file system roots and home. `missing_ok` ignores missing paths. Cancellation stops recursive deletion; already-deleted items stay deleted |
| `fs_chmod` | Changes octal mode `perm` (e.g. `0755`, no symbolic modes like `u+x`) of an existing file or directory (follows symlinks; non-recursive; no owner/group change) |

- `data_query`: `format: auto` picks by extension, then JSON, then YAML. Runs jq `query` (default `.`) and returns `results` (max `max_results`, default 100, max 10000; larger values are an error) with `truncated`. JSONL and multi-document YAML become arrays; CSV/TSV become string-valued objects keyed by header (`header: false` gives string arrays); INI becomes sections of strings. `$ENV`, `env`, `input`, and `inputs` yield nothing or error. Refuses files over 32 MiB; stops after 30 seconds.
- `sqlite_query`: opens read-only and runs one statement (`SELECT`, `WITH`, `VALUES`, `EXPLAIN`, or read-only `PRAGMA`) with `?` placeholders from `params`. Returns `columns`, `rows` (BLOBs show size and first bytes), `count`, and `truncated` (above `max_rows`, default 100, up to 10000). Without `sql`, returns `tables` (`name`, `type`, `tbl_name`, `sql`; `row_counts: true` adds `row_count`). Refuses writes, multiple statements, `ATTACH`, and extensions. A WAL database whose `-shm` cannot be created is opened with `immutable: true` (uncheckpointed WAL changes are missing). Stops after 30 seconds.

Prefer `fs_list`, `fs_stat`, `fs_mkdir`, `fs_move`, `fs_copy`, and `fs_remove` over shell commands (`rm -rf`, `Remove-Item`, `mv`, `copy`) for identical Linux/Windows behavior. `fs_chmod` is not registered on Windows.

## Comparing two files: fs_diff

`fs_diff` compares `path_a` (old) and `path_b` (new), returning a unified `diff` with `hunks` hunks without writing anything. Both paths require read access; available in default read-only mode.

- `context_lines` (default 3, max 50; larger values are an error) sets context per hunk. `ignore_whitespace: true` ignores leading, trailing, repeated whitespace, line-ending differences, and a missing final newline.
- `charset` (default `auto`) decodes both files (BOM, then UTF-8, then host file code page). Binary files (a NUL byte in the first 8000 bytes, unless read as UTF-16) and files over 32 MiB are refused.
- `identical: true` means no difference (with empty `diff`). `truncated: true` means `diff` was cut at `max_bytes`, at a hunk boundary or, when the first hunk alone is longer, at a line boundary (default and max: server output limit; larger values are an error). `approximate: true` means the diff replaced a heavily changed region wholesale instead of computing a minimal diff.

## Looking inside archives: archive_list and archive_read

Reads archives without extracting to disk (read-checked; available in default read-only mode). Formats (chosen by extension; mismatched content errors): `.tar`, `.tar.gz` (`.tgz`), `.tar.bz2` (`.tbz2`, `.tbz`), `.tar.zst` (`.tzst`), `.tar.xz` (`.txz`), and `.zip`. `archive_read` also reads a single `.gz`, `.bz2`, `.zst`, or `.xz` file when `entry` is omitted. Symlinks and directories are never followed, and entry names are reported verbatim (they may contain `../` or absolute paths).

- `archive_list`: returns `entries` (`name`, `type`, `size`, `compressed_size` for zip, `mode`, `mod_time`, `link_target`), `format`, and `total_entries`. `glob` matches base name (`*.log`) or full entry name if it contains `/` (`logs/**/*.txt`). Paged by `max_entries` (default 1000, max 10000; larger values are an error) and `offset`. `incomplete: true` means reading stopped early (damaged archive, or compressed tar expanding past 1 GiB); see `warnings`.
- `archive_read`: reads one `entry` (as listed by `archive_list`) as text via `line_start`, `max_lines` (default 2000, max 100000), `line_numbers`, `tail_lines` (max 10000), or `grep` (Go RE2, case-insensitive unless `case_sensitive`, returning `matches` with line numbers). Continue `truncated` output with `line_start: next_line_start`. Encoding is auto-detected like `fs_read` (`charset`).
- Bomb protection: stops at `max_decompressed_bytes` per entry (default 32 MiB, max 64 MiB; larger values are an error), setting `truncated` and reporting `decompressed_bytes`. If it stops inside a line, `next_line_start` is that same line: raise the limit and read on from it. `tail_lines` requires the full entry to fit under that cap.

## Creating symbolic links with fs_symlink

- Supply `path` for the new link and literal `target` (use `/` separators; Windows converts them to `\`). Create missing parent directories with `fs_mkdir` first.
- Existing entries error unless `overwrite: true` (removes a file or link, including a directory link, before creating the new link). Existing directories always error.
- Returns absolute `path`, `target` as written, and `replaced` (true only when replacing).
- Write policy applies to `path` (as in `fs_write`); `target` is unchecked, and writing through the link checks the resolved path. Hidden in default read-only mode (without `--allow-write`).
- On Windows, requires administrator privileges or Developer Mode (privilege errors state this).

## Comparing directory trees: fs_manifest

Returns relative path, size, permissions, SHA-256, and `mod_time` (UTC RFC 3339 with fractional seconds when present, unlike `fs_stat`/`fs_list` which use second precision in the target's time zone) for every regular file under a directory (filtered by `include`) or for one file. Compare hashes against local files to find differences.

- `dirs`: subdirectories below the root (including empty ones) with `/` separators. `exclude_dirs` skips matching directories and their contents.
- `links`: unfollowed symlinks below the root as root-relative `path` and `target` (`/` separators), even if matching `exclude_dirs`. Unreadable link targets increment `skipped`.
- `others`: root-relative paths (`/` separators) of non-regular, non-directory, non-symlink entries (FIFOs, sockets, devices, Windows junctions and other non-symlink reparse points), neither read nor followed.
- All four arrays share one walk-order sequence for `max_files`, the output limit, `offset`, and `next_offset`; pass `next_offset` as `offset` when `truncated` is true. With `include` or a single-file `path`, `dirs`, `links`, and `others` are empty and only files count.
