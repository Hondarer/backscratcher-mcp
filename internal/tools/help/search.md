# Searching

## Glob syntax (search_find pattern, search_grep include and exclude, search_find exclude, fs_manifest include)

- Patterns without `/` match the **base name**: `*.go`, `*.{yml,yaml}`, `Makefile`.
- Patterns with `/` match the **path relative to `path`**: `src/**/*.ts`, `**/test/*.py`, `cmd/*/main.go`.
- `*` and `?` match within a single path segment, `**` matches zero or more directories, `[abc]` matches a character class, and `{a,b}` matches alternatives.
- On Windows, matching is case-insensitive and accepts `\` as a path separator.
- `exclude` (`search_grep` and `search_find`) is a list of these globs. A matching file is skipped. A matching directory is skipped together with everything under it. The search root itself is not excluded. An entry that matches both the positive glob (`include`, or `search_find`'s `pattern`) and `exclude` is skipped. An invalid pattern returns an error beginning with `exclude:`. `fs_manifest` has no `exclude` argument.
- `exclude_dirs` (`search_grep`, `search_find`, and `fs_manifest`) skips directories by name anywhere below the search root. The root itself is not skipped, even when `path` is `.git` or a directory inside it such as `.git/hooks`.

| `exclude_dirs` | Names skipped below the root |
|---|---|
| omitted | `.git`, `.hg`, `.svn` |
| a non-empty array, such as `["node_modules"]` | `.git`, `.hg`, `.svn`, and the given names |
| `[]` | none |
| `path` is `.git`, or a directory inside it such as `.git/hooks` | the root itself is not skipped; names below it follow the rows above |

To search inside `.git`, `.hg`, or `.svn`, set `path` to that directory, or pass `exclude_dirs: []`.

- When `path` links to a directory (symbolic link, or junction on Windows), that link is followed and results stay under `path` as given; links below `path` are not followed.
- `search_find` and `search_grep` honor `.gitignore` files in the searched tree, parent repositories, and `.git/info/exclude`. Pass `gitignore: false` to include ignored files (build outputs, `node_modules`, logs).

## search_find

Recursively finds files and directories matching a glob. `type` filters by `file` or `dir`. `sort: "mtime"` orders results newest first.

Set `details: true` to return `entries` and an empty `paths` array. Each entry has `path` (the same form as `paths`), `type`, `size`, `mode`, and `mod_time`, in the same form as one `fs_list` entry (`path` replaces `name`). Omit `details`, or pass `false`, and the result is `paths` only (`entries` is omitted). Sorting, the result cap, `offset`, `truncated`, and `next_offset` do not change. The output size limit applies to `entries`. An entry whose information cannot be read is omitted and counted in `skipped`.

## search_grep

Patterns use Go RE2 regular expression syntax (no lookahead, lookbehind, or backreferences). Set `literal: true` for exact substring matching without escaping, and `ignore_case: true` for case-insensitive matching.

| output_mode | Returns |
|---|---|
| `content` (default) | `matches`: path, line number, and line text, plus surrounding lines when `context`, `before`, or `after` is set |
| `files` | `files`: paths of matching files only (fastest for initial discovery) |
| `count` | `files`: path and matching line count per file |

- `max_matches` (default 200, at most 2000) caps matching lines in `content` mode and matching files in `files` or `count` mode. Results also stop at the output limit. `truncated: true` comes with `next_offset` and `next_cursor`; pass `next_offset` as `offset` to continue (the search is read again from the start), or `next_cursor` as `cursor` (with the other arguments unchanged except `max_matches`) to continue without reading the earlier files. `cursor` with `offset`, a malformed `cursor`, or a `cursor` from a search with different arguments is an error. A removed `cursor` path continues from the next path. `context`, `before` and `after` are capped at 50 lines.
- `group_by_file: true` (`content` mode only) returns `files` of `path`, `charset` and `matches` (`line`, `end_line`, `text`, `before`, `after`) instead of `matches`; `max_matches` still counts matching lines, and a page can end inside a file.
- `invert_match: true` returns the lines that do not match `pattern` (`grep -v`; not with `multiline`).
- Binary files (containing NUL bytes) and files larger than `max_file_bytes` (default 10 MiB) are skipped.
- Each reported line is cut at `max_line_bytes` (default 500, at most half the server output limit). Raise it to see long lines whole.
- Context lines are not repeated: when the context of neighboring matches overlaps, each line is reported once. `files_scanned` counts the files opened and searched as text; skipped binary files and unreadable entries go to `skipped`.
- Long searches send progress notifications when the client supplies a progress token.
- A line longer than 1 MiB (minified JavaScript, one-line JSON) is matched on its first 1 MiB only, and the search continues with the next line. `long_line_files` counts such files; a match beyond the first 1 MiB of such a line is missed, so check those files with `fs_read` if needed.
- Lines are decoded individually (see topic `encoding`), allowing UTF-8 patterns to match Shift_JIS or EUC-JP files; `charset` on a match reports the source encoding when converted.
- By default, patterns match within a single line. With `multiline: true`, the pattern runs against the entire file, `.` matches newlines, `^` and `$` match line boundaries, and each match returns `line`, `end_line`, and the matched text. `multiline: true` skips files over 32 MiB (`skipped_large`).

Recommended workflow: run `output_mode: "files"` to locate candidate files, then `output_mode: "content"` with `context: 3` on relevant files, then `fs_read` with `line_start` for surrounding code.
