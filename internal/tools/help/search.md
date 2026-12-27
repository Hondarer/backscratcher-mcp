# Searching

For `search_find` and `fs_manifest`, use `next_cursor` as `cursor` on the same target process and query, or `next_offset` as `offset`. Page size may change. A `position_changed` cursor warning means the boundary changed. Concurrent changes can cause omissions or duplicates. `page_limit_reason` is `items` or `bytes`. With `mtime` only the first 100,000 matches in walk order compete, ties keep walk order. `candidates_truncated` means further matches were excluded. Stop when neither continuation is present.

## Glob syntax (search_find pattern, search_grep include and exclude, search_find exclude, fs_manifest include)

- Without `/`, patterns match the **base name**: `*.go`, `*.{yml,yaml}`, `Makefile`.
- With `/`, patterns match the **path relative to `path`**: `src/**/*.ts`, `**/test/*.py`, `cmd/*/main.go`.
- Wildcards: `*` and `?` (within one segment), `**` (zero or more directories), `[abc]` (character class), `{a,b}` (alternatives).
- On Windows, matching is case-insensitive and accepts `\` as a separator.
- `exclude` (`search_grep`, `search_find`; not `fs_manifest`): list of globs. Matching files and directories (with their contents) are skipped, except the search root itself; `exclude` overrides positive globs (`include`, or `search_find`'s `pattern`). Invalid patterns return an error starting with `exclude:`.
- `exclude_dirs` (`search_grep`, `search_find`, `fs_manifest`): skips directories by name anywhere below the root, never the root itself.

| `exclude_dirs` | Names skipped below the root |
|---|---|
| omitted | `.git`, `.hg`, `.svn` |
| non-empty array (e.g. `["node_modules"]`) | `.git`, `.hg`, `.svn`, plus listed names |
| `[]` | none |
| `path` is `.git` or inside it (e.g. `.git/hooks`) | root is kept; subdirectories follow the rows above |

To search inside `.git`, `.hg`, or `.svn`, set `path` to that directory or pass `exclude_dirs: []`.

- If `path` is a symlink (or Windows junction) to a directory, it is followed and results stay under `path` as given; links below `path` are not followed.
- `search_find` and `search_grep` honor `.gitignore` in the searched tree, parent repositories, and `.git/info/exclude`; pass `gitignore: false` to include ignored files (build outputs, `node_modules`, logs).

## search_find

Recursively finds files and directories matching a glob. `type` filters by `file` or `dir`; `sort: "mtime"` sorts newest first.

With `details: true`, `paths` is empty and `entries` holds `{path, type, size, mode, mod_time}` (same form as `fs_list`, with `path` replacing `name`). When omitted or `false`, only `paths` is returned (`entries` is omitted). Sorting, result cap, `offset`, `truncated`, `next_offset`, and output limits apply unchanged; unreadable entries are omitted and counted in `skipped`.

## search_grep

Uses Go RE2 regex syntax (no lookahead, lookbehind, or backreferences). Pass `literal: true` for exact substring matching without escaping, and `ignore_case: true` for case-insensitive matching.

| output_mode | Returns |
|---|---|
| `content` (default) | `matches`: path, line number, line text, plus context when `context`, `before`, or `after` is set |
| `files` | `files`: matching file paths only (fastest for discovery) |
| `count` | `files`: path and matching line count per file |

- Limits: `max_matches` (default 200, max 2000; larger values are an error) caps matching lines (`content`) or matching files (`files`/`count`). `context`, `before`, and `after` are at most 50 lines (larger values are an error) (overlapping context lines are emitted once).
- Pagination: `truncated: true` returns both `next_offset` and `next_cursor`. Pass `next_offset` as `offset` (re-scans from the start) or `next_cursor` as `cursor` with identical arguments except `max_matches` and `group_by_file` (skips earlier files). Combining `cursor` with `offset`, malformed cursors, or mismatched arguments error; a removed cursor path continues at the next path.
- Modes: `group_by_file: true` (`content` only) returns `files` of `{path, charset, matches}` (`line`, `end_line`, `text`, `before`, `after`); `max_matches` still counts lines, so a page may end mid-file. `invert_match: true` returns non-matching lines (`grep -v`; incompatible with `multiline`).
- Skips and clipping: binary files (NUL bytes) and files over `max_file_bytes` (default 10 MiB) are skipped. Each line is clipped at `max_line_bytes` (default 500, max half the server output limit and 1 MiB; larger values are an error). `files_scanned` counts searched text files; skipped binaries and unreadable entries count in `skipped`.
- Long lines: lines over 1 MiB (e.g. minified JS, single-line JSON) are matched only in their first 1 MiB and counted in `long_line_files`; inspect with `fs_read` if matches may occur later.
- Encodings and multiline: lines decode individually (topic `encoding`), so UTF-8 patterns match Shift_JIS/EUC-JP files (`charset` reports conversions). With `multiline: true`, patterns run across the whole file (`.` matches newlines, `^`/`$` match line boundaries), returning `line`, `end_line`, and matched text; files over 32 MiB are skipped (`skipped_large`).
- Long searches emit progress notifications when a progress token is supplied.

Recommended workflow: run `output_mode: "files"` to find candidates, then `output_mode: "content"` with `context: 3`, then `fs_read` with `line_start` for full context.
