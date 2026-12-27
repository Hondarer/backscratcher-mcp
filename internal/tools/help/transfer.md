# Transferring files

Check `tools/list` to tell the configuration apart:

Table: Transfer configuration

| `tools/list` shows | Configuration |
| --- | --- |
| `transfer_*` | `backscratcher bridge` with transfer enabled |
| no `transfer_*`, but `proxy_status` or other `bridge` tools | `bridge --no-transfer` |
| neither | direct connection, or `bridge` without those tools |

## With backscratcher bridge (recommended)

When registered via `backscratcher bridge`, two transfer tools are exposed:

- `transfer_push`: copies a local file or directory to the remote host. A read-only target allows a preview (`dry_run: true`). `would-send` predicts differences without guaranteeing permission or space. Inspect `failed` and `files` after a transfer.
- `transfer_pull`: copies a remote file or directory to the local machine.

```json
{"local_path": "dist/app.tar.gz", "remote_path": "/opt/app/releases/"}
{"local_path": "src", "remote_path": "/srv/app/src", "overwrite": true, "exclude": [".git", "node_modules"]}
{"local_path": "logs", "remote_path": "/var/log/app"}
```

- Streaming and policy: data flows directly between `bridge` and `backscratcher` over a dedicated stream (one continuous stream per file), bypassing model context, `--redact`, and `--max-output`. Each destination writes to a temporary file, verifies SHA-256, and renames into place. The target enforces its `--allow-path`, `--allow-read-path`, read-only mode (`--allow-write` enables writes), and audit logging.
- Resuming: cancellation or disconnect leaves `<destination>.backscratcher-part` (remote for `transfer_push`, local for `transfer_pull`), and the next transfer sends only the remainder (`resumed_bytes` in `files`). `transfer_push` resumes only if the partial matches the start of the local file (else restarts). `transfer_pull` resumes if the partial is no larger than the remote file and restarts if the remote prefix differs; if the remote file changes mid-transfer, SHA-256 verification fails and deletes the partial. Other errors also delete the partial; abandoned partials stay until removed.
- Deduplication and concurrency: matching SHA-256 skips the file (`unchanged`, keeping its existing mtime). Differing existing files report `exists` unless `overwrite: true`. `dry_run: true` previews without transferring bytes. Up to `parallel` files (default 4, max 16) transfer concurrently while preserving result order.
- Feature negotiation: requires the remote `backscratcher` to negotiate `file_transfer`. `bridge` fails at startup, with `feature file_transfer` in the error, when the remote leaves it out, which happens only when `--tools` disables `fs_manifest` or `fs_read` on the remote; enable both tools or pass `--no-transfer`. A remote with an older protocol fails earlier, in the channel negotiation, with an update error. A release mismatch alone only adds a `version mismatch` warning to the `instructions` and does not stop the session. A remote requiring `--confirm` on `fs_write`, `fs_mkdir`, `fs_symlink`, or `fs_remove` refuses those transfer operations because it cannot prompt.
- Free space and metadata: `transfer_push` checks destination free space first and fails before writing if insufficient (for `net_request_http` `save_to` or `fs_write`, check `available_bytes` via `fs_stat`). File mtimes are preserved to destination precision; Linux executable bits are preserved between Linux hosts; directory mtimes are not preserved.
- Directories: a symlinked `local_path` or `remote_path` directory is followed. Directory transfers create every non-excluded directory (including empty ones or ones holding only excluded files or symlinks); dirs with files are created by writing the files, others beforehand. `dirs` counts directories created this way (or planned on `dry_run`), excluding existing ones. Creation failures (e.g. a file with the same name) record an `error` entry in `files` and increment `failed` without stopping other transfers. New directories inherit the destination umask. Entries only at the destination are deleted only with `delete` (see below).

### Symbolic links in directory transfers

- Both tools honor `exclude` and recreate relative symlinks inside the source root unfollowed (including directory links and dangling targets). Links are created last (`transfer_push` via `fs_symlink`, `transfer_pull` locally) so file writes cannot follow a new link and Windows can set directory-link type once targets exist.
- Targets starting with `/`, `\`, or a drive prefix become `skipped` with `error`: `link target is absolute`. Targets whose `.`/`..` resolution leaves the source root become `skipped` with `link target is outside the source root`. Checks inspect text only; targets need not exist.
- `transfer_pull` validates `fs_manifest` link targets locally; targets outside the destination or denied by `--transfer-allow-path` produce `error`.
- Matching link text (`/` separators) reports `unchanged`. Replacing a differing link, a link with a file, or a file with a link requires `overwrite: true` (else `exists`); replacing a directory with a link always produces `error`.
- Link rows carry `link_target` and `0` `bytes`. `sent` / `would-send` count toward `transferred`, matching links toward `unchanged`, and `exists` / `error` toward `failed` (failures do not halt other transfers).
- On Windows, the destination user needs administrator privileges or Developer Mode (remote for `transfer_push`, local for `transfer_pull`), otherwise link creation returns `error`.

### Deleting entries only at the destination

```json
{"local_path": "site", "remote_path": "/srv/www", "delete": true, "dry_run": true, "exclude": ["uploads"]}
```

- With `delete: true` (ignored for single-file transfers), directory transfers remove destination files, directories, and symlinks absent from the source after all files and links transfer. Excluded paths, partial files, their parent directories, and special entries (FIFOs, sockets, devices, Windows junctions) are kept. Links themselves are deleted, not their targets.
- Source `skipped` entries (and remote `others` from `fs_manifest` for `transfer_pull`) count as present; nothing beneath a non-directory source entry is deleted (e.g. destination `www/shared` when source `www/shared` is a skipped absolute link).
- Destination paths differing from a source path only in case or Unicode normalization (NFC) are kept with their contents and logged as `skipped` naming the source path (on every OS, because NTFS/APFS may alias them).
- Deletion is skipped if `failed >= 1` or any listing is incomplete (unreadable entries or unwalkable local destination); the first row in `files` is `skipped` at path `.` with the reason.
- Rows report `deleted` (or `would-delete` on `dry_run`), counted in `deleted` (preview with `dry_run` first). Above 500 rows, `unchanged` rows are dropped first, then `sent`/`would-send`; failure, `skipped`, and deletion rows beyond 500 are omitted too, and `truncated` is `true`. Counters (`deleted`, `failed`, ...) count every entry, but `files` is partial. To check a large delete, preview again with `dry_run` in ranges split with `exclude`.
- Policy checks: `transfer_pull` checks each entry itself (not link targets) against `--transfer-allow-path` (`error` if denied). `transfer_push` calls `fs_remove`, which checks the parent directory and link name (not target): under `--allow-path`, an inside link pointing outside can be deleted, while an outside link cannot (`error`, counted in `failed`).

## Without bridge

Transfer small files through `fs_read` and `fs_write` (content passes through model context):

- Text files: `fs_read`, then `fs_write`.
- Binary files: chunked `fs_read` (with `max_bytes`) and `fs_write` with `content_encoding: "base64"`. Write the first chunk with `mode: "overwrite"` and no `offset` (this truncates a stale tail), later chunks with `mode: "append"`. Finally verify with `fs_manifest` or `expect_sha256`; a size check alone does not detect a stale tail. Use `offset` only to resume or update part of a file; it never truncates, and an offset write returns no `sha256`.
- Remote downloads: if reachable from the remote host, download directly with `net_request_http` (`save_to`).
