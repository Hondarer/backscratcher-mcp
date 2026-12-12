# Files

## fs_read

| Mode | Arguments | Next chunk |
|---|---|---|
| Text lines (source code, configs) | `line_start` (1-based), `max_lines` (default 2000), optional `line_numbers: true` | `next_line` |
| Text byte range (large logs) | `offset`, `max_bytes` | `next_offset` |
| Binary byte range | `content_encoding: "base64"`, `offset`, `max_bytes` | `next_offset` |

- Without `line_start`, text is read from byte `offset` (default 0) up to the output limit.
- `eof: true` indicates that reading stopped at the end of the file; a range that ends exactly at the end reports it on the next (empty) read. `truncated: true` indicates the output limit cut the requested range; continue from `next_line` or `next_offset`.
- When the call reads the whole file from the start, `eof` is true, and the result is not `truncated`, `sha256` is the SHA-256 of the raw file bytes (before charset conversion and BOM removal), as lowercase hex. Pass it as `expect_sha256` to `fs_write` or `fs_edit`. A partial read omits `sha256`: a non-zero `offset`, a line range that does not start at line 1, a read that does not reach `eof`, or `truncated`. A negative `offset` counts as the start only when its absolute value is at least the file size, so the read begins at byte 0; a tail read omits `sha256`. A range that ends exactly on the last byte reports `eof` only on the next read, which is not from the start, so that call omits `sha256` too. For a large file read in parts, take the hash from `fs_manifest`.
- Only regular files are read; named pipes, sockets, and devices are refused. Files that report size 0 (such as in `/proc`) are still read to their end.
- `line_numbers: true` prefixes each line with its number and a tab (`     12\t...`), like `cat -n`. The prefix is not part of the file; do not include it in `fs_edit` or `fs_write`.
- The result reports `charset`, `bom`, and `newline`. Byte-range reads never split a multibyte character; any trailing partial character is left for `next_offset`.
- To read the tail of a large log, pass a negative `offset` (for example `offset: -65536` reads the last 64 KiB). If the absolute value is greater than the file size, reading starts at byte 0. `next_offset` is an absolute position from the start of the file, so pass it unchanged to continue. In text mode, an incomplete character at the start of the range is skipped. `base64` returns the bytes as they are. A negative `offset` cannot be combined with `line_start`. A file that reports size 0 but has content (such as a file in `/proc`) returns an error.

## fs_write

- `mode`: `overwrite` (default), `append`, or `create` (fails if the file already exists).
- `offset`: writes at a byte offset without truncating (for resuming transfers or patching binary data). Cannot be combined with `append`.
- `make_dirs: true` creates missing parent directories. `perm` (e.g. `"0755"`) sets permissions on new files on Linux.
- By default, an existing file is truncated and rewritten in place, preserving owner, permissions, and links. `atomic: true` (also supported in `fs_edit`) writes a temporary file and renames it over the target so running services never observe a partially written file. It preserves permissions and owner (failing if ownership cannot be preserved), follows symlinks, and drops ACLs, extended attributes, and hard links. Supported only with `mode: "overwrite"` and no `offset`.
- `content_encoding: "base64"` writes raw bytes. Otherwise `content` is text and can be converted using `charset`, `newline` (`lf` or `crlf`), and `bom`. See topic `encoding`.
- Optional `mod_time` sets both modification and access time after a successful write. Use RFC 3339 with a time zone and optional fractional seconds (e.g. `2026-11-01T09:00:00+09:00` or `2026-11-01T00:00:00.123456789Z`). The range is `1677-09-22T00:00:00Z` through `2262-04-11T00:00:00Z`, inclusive. Precision depends on the file system.
- An unparseable `mod_time` returns `invalid mod_time "<value>" (use RFC 3339, for example 2026-11-01T09:00:00Z)`. A value outside the range returns `invalid mod_time "<value>" (out of range: use a time between 1677-09-22 and 2262-04-11)`. Both errors leave the file untouched. If setting the time fails after a successful write, the written content remains and the tool returns `set mod_time: <OS error>`.
- Optional `expect_sha256` (64 hex digits, either case) must match the current file. The check runs for every `mode` and any `offset`, before the write and before `--confirm`. A mismatch returns `file changed: sha256 is <current>, expected <specified>` and does not write. A missing file returns `expect_sha256: file does not exist` and is not created. A value that is not 64 hex digits returns `expect_sha256: must be 64 hexadecimal characters`. With `mode: "create"`, an existing file still returns the create error, and a missing file returns the missing-file error, so the call does not create the file.
- A write that replaces the whole file returns `sha256` of the bytes on disk. `append` and any `offset` omit it.
- The check detects a change and does not lock the file. A change between the check and the write is not prevented.
- Large files: send the first chunk with `mode: "overwrite"` and subsequent chunks with `mode: "append"` or `offset`, then verify the SHA-256 with `fs_manifest`. A partial read does not return `sha256`; use `fs_manifest` for that hash and pass it as `expect_sha256`.

## fs_edit

Replaces exact text in an existing file. See topic `edit`.

## Directories and file operations

| Tool | Behavior |
|---|---|
| `fs_list` | Lists one directory (non-recursive). Use `search_find` for recursive listings. Stops at the output limit; continue with `offset: next_offset` |
| `fs_stat` | Returns type, size, mode, and modification time of a final symlink itself, or of what it points to with `follow: true` (like `stat -L`), plus `link_target` and `available_bytes` (free space on its file system; check it before placing large files). `missing_ok: true` returns `exists: false` for a missing path instead of an error |
| `fs_mkdir` | Creates the directory and parents. Existing directories succeed with `created: false` |
| `fs_move` | Renames or moves to the full path `destination`. `overwrite` replaces a file, never a directory. Across file systems copies like `fs_copy`, then deletes the source |
| `fs_copy` | Copies a file, or a directory with `recursive: true`. Recreates symlinks without following them. `overwrite` replaces files (through a temporary file) and merges directories. Checks free space first; a cancelled or failed copy removes what it created |
| `fs_symlink` | Creates a symbolic link in an existing directory. See below for replacement rules and Windows privileges |
| `fs_remove` | Deletes a file or directory (`recursive: true` required for non-empty directories). Refuses file system roots and the home directory. `missing_ok` ignores missing paths. A cancel stops a recursive delete; what is deleted stays deleted |
| `fs_chmod` | Changes the mode of an existing file or directory. `perm` is octal, the same form as `fs_write` (for example `0755`). A symbolic link changes the target. Not registered on Windows. It does not change the owner or group, does not apply recursively, and does not accept a symbolic mode such as `u+x` |

Prefer `fs_list`, `fs_stat`, `fs_mkdir`, `fs_move`, `fs_copy`, and `fs_remove` over running `rm -rf`, `Remove-Item`, `mv`, or `copy` via `exec_run`; their behavior is identical on Linux and Windows. `fs_chmod` is not registered on Windows.

## Creating symbolic links with fs_symlink

- Supply `path` for the new link and `target` for its literal text. Use `/` separators in relative or absolute targets. Windows converts them to `\`. Create missing parents with `fs_mkdir` first.
- An existing entry causes an error unless you set `overwrite: true`. This removes a file or link (including a link to a directory) before creating the new link. A directory always causes an error.
- The result gives the absolute `path`, the `target` as written, and `replaced` (true only for a replacement).
- Write rules apply to `path` as for `fs_write`. The tool leaves `target` unchecked. A write through the link checks the resolved path. Read-only mode hides `fs_symlink`.
- Windows requires administrator privileges or Developer Mode. A privilege error includes this guidance.

## Comparing directory trees: fs_manifest

Returns the relative path, size, permissions, SHA-256, and `mod_time` of every regular file under a directory (filtered by `include`) or of a single file. The modification time is RFC 3339 in UTC with fractional seconds when present. The `mod_time` from `fs_stat` and `fs_list` has second precision and uses the target's time zone. Compare the manifest hashes with local files to identify the files that differ.

- `dirs` lists directories entered below the root, including empty directories, as relative paths with `/` separators. `exclude_dirs` skips matching directories and their contents.
- `links` lists symbolic links below the root without following them. Each entry has a root-relative `path` and the link text in `target`, both with `/` separators. Links matching names in `exclude_dirs` are included. Windows junctions and other non-symlink reparse points are listed in `others` instead. Unreadable link text increments `skipped`.
- `others` lists the root-relative paths (with `/` separators) of entries that are not regular files, directories, or symbolic links: FIFOs, sockets, devices, and Windows junctions. They are not read or followed.
- Files, directories, links, and others share one sequence in walk order for `max_files`, the output limit, `offset`, and `next_offset`. When `truncated` is true, pass `next_offset` as `offset` to continue all four arrays. With `include` or a file as `path`, `dirs`, `links`, and `others` are empty arrays and only files count.
