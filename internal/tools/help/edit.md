# Editing files with fs_edit

`fs_edit` replaces exact text in an existing file while preserving encoding, BOM, and line endings. All edits in a call are validated before writing; if any edit fails, the file is unchanged.

## Single edit

```json
{"path": "/srv/app/config.yml", "old_string": "  port: 8080\n", "new_string": "  port: 9090\n"}
```

## Multiple edits in one call

```json
{"path": "src/main.c", "edits": [
  {"old_string": "#include <stdio.h>\n", "new_string": "#include <stdio.h>\n#include <string.h>\n"},
  {"old_string": "MAX_LEN 64", "new_string": "MAX_LEN 256", "replace_all": true}
]}
```

Edits apply sequentially; each operates on the result of the previous one.

## Rules

- `old_string` must match **exactly**, including indentation (tabs vs spaces) and trailing spaces. Copy it from `fs_read` without the `line_numbers` prefix.
- `old_string` must match **exactly once** unless `replace_all: true`. Multiple matches return an error listing line numbers; add surrounding context to disambiguate.
- If `old_string` is missing and a region differs only in whitespace, the error reports that line number. Re-read and retry.
- `\n` in `old_string` and `new_string` automatically matches and writes CRLF in CRLF files.
- Set `new_string` to `""` to delete `old_string`.
- `atomic: true` writes a temporary file and renames it over the target (as in `fs_write`; topic `files`). Use it for files read by running processes.
- `dry_run: true` validates edits and returns `snippet` and `diff` without writing; `expect_sha256` is still checked.
- `expect_sha256` (64 hex digits, either case) checks the SHA-256 of the file as read, before `--confirm` (including on `dry_run`), without re-reading. Errors leave the file unchanged:
  - mismatch: `file changed: sha256 is <current>, expected <specified>`
  - missing file: `expect_sha256: file does not exist`
  - invalid format: `expect_sha256: must be 64 hexadecimal characters`
- Supply `expect_sha256` from a whole-file `fs_read`, `fs_manifest` (for files read in parts), or the previous `fs_edit` write. This check detects changes; it does not lock the file against a concurrent change between check and write.

## Result

- `replacements` is the total number of replacements.
- `lines` holds at most 50 start lines in the updated file. When `lines` has 50 entries, that count cannot tell whether more were cut.
- `snippet` has at most 80 lines, including 2 context lines around each change, with line numbers (avoiding a follow-up `fs_read`).
- `diff`: unified diff of the change (also on `dry_run`), cut with a truncation marker if it does not fit.
- `sha256`, `size`, `charset`, `bom`, and `newline` of the edited bytes. After a write, pass `sha256` as `expect_sha256` to the next `fs_edit`. On `dry_run`, `sha256` reflects the hypothetical output, not the unchanged file.

## Alternatives to fs_edit

- New files or full rewrites: `fs_write`.
- Binary files: `fs_write` with `content_encoding: "base64"` and `offset`.
- Files over 32 MiB: `fs_write` with `offset`.
