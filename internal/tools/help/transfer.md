# Transferring files

## With backscratcher bridge (recommended)

When the MCP server is registered via `backscratcher bridge` on the local machine, two transfer tools are available:

- `transfer_push`: copies a local file or directory to the remote host.
- `transfer_pull`: copies a remote file or directory to the local machine.

```json
{"local_path": "dist/app.tar.gz", "remote_path": "/opt/app/releases/"}
{"local_path": "src", "remote_path": "/srv/app/src", "overwrite": true, "exclude": [".git", "node_modules"]}
{"local_path": "logs", "remote_path": "/var/log/app"}
```

- File data streams directly between `bridge` and `backscratcher` over a dedicated stream of the bridge connection, one continuous stream per file, without passing through the model context. The data is never masked or limited by `--redact` or `--max-output`. Each destination file is written to a temporary path, verified by SHA-256, and renamed into place. The target applies its own `--allow-path` and `--allow-read-path` rules and read-only mode (the default; `--allow-write` permits writes) to every transfer operation and records them in its audit log.
- Transfers resume automatically: when a transfer is cancelled or the connection is lost, the partial file `<destination>.backscratcher-part` stays (on the target for `transfer_push`, on the local machine for `transfer_pull`), and the next transfer of the same file sends only the rest. `transfer_push` continues only if the partial file matches the start of the local file (otherwise it starts over). `transfer_pull` continues a partial file that is not larger than the remote file and starts over when the start of the remote file differs from the partial file; if the remote file changes during the transfer, the transfer fails the final SHA-256 check and removes the partial file, and the next one starts over. `resumed_bytes` in its entry of `files` reports the bytes that were not transferred again. Other errors remove the partial file. A partial file left by a transfer you give up stays until you delete it.
- Files with matching SHA-256 hashes are skipped (`unchanged`), so repeated calls transfer only modified files. Existing files that differ are skipped and reported as `exists` unless `overwrite: true`. `dry_run: true` previews actions without transferring bytes.
- Up to `parallel` files (default 4, max 16) transfer concurrently while preserving result order.
- `bridge` offers the transfer tools only when the remote `backscratcher` negotiates the `file_transfer` feature of the bridge connection. When the remote is another release, or its file tools are disabled with `--tools`, `bridge` stops at startup and says so; update `backscratcher` on both the local machine and the remote host to the same release, or start `bridge` with `--no-transfer`. A remote started with `--confirm` for a file tool that transfers use (`fs_write`, `fs_mkdir`, `fs_symlink`, `fs_remove`) refuses those transfer operations, since they cannot ask the user.
- `transfer_push` compares the bytes it would write with the free space at the destination before sending and fails without writing anything if they do not fit. For other large placements (for example `net_request_http` with `save_to`, or files written with `fs_write`), check `available_bytes` of `fs_stat` on the destination directory first.
- Transferred files keep their source modification times to the precision of the destination file system. Files reported as `unchanged` keep their existing modification times. Executable permissions are preserved between Linux hosts. Directory modification times are not preserved.
- A directory transfer creates every directory that `exclude` does not skip, including directories without files or with only excluded files or symbolic links. Directories that hold files to transfer are created by writing the files; the others are created before the files. `dirs` counts the directories this call created that way (or would create with `dry_run`); existing directories are not counted. A directory that cannot be created (for example, a file with the same name exists) is an `error` entry in `files` and counts in `failed`; the rest is still transferred. Created directories get their mode from the umask of the destination host.
- A `local_path` or `remote_path` that links to a directory is followed. Files, directories and links that exist only at the destination are deleted only with `delete` (see below).
- If `transfer_push` and `transfer_pull` are not listed, the server was registered without `backscratcher bridge`.

### Symbolic links in directory transfers

- Both tools honor `exclude` and recreate relative symbolic links inside the source root without following them, even for directory links or missing targets. After all files have transferred, `transfer_push` calls `fs_symlink` on the remote host and `transfer_pull` creates the links locally. Creating links last keeps file writes from going through a new link, and on Windows lets a directory link get its kind while its target exists.
- A target starting with `/` or `\` or a drive prefix produces `skipped` with `link target is absolute` in `error`. If resolving `.` and `..` from the link's parent would leave the source root, the reason is `link target is outside the source root`. The check is on the text only; the target may not exist yet or may be on the other host.
- `transfer_pull` checks the link targets in `fs_manifest` locally. A link path outside the destination or denied by `--transfer-allow-path` gets an `error` entry.
- Matching link text with `/` separators gives `unchanged`. Replacing a different link, a link with a file, or a file with a link requires `overwrite: true`. Otherwise the result is `exists`. Replacing a directory with a link always gives `error`.
- Link entries in `files` carry `link_target` and zero `bytes`. Created links (`sent`) and planned links (`would-send` with `dry_run`) count toward `transferred`. Matching links count toward `unchanged`. Both `exists` and `error` count toward `failed`. Other transfers continue if link creation fails.
- On Windows, the destination user needs administrator privileges or Windows Developer Mode to create links. This applies on the remote host for `transfer_push` and on the local machine for `transfer_pull`. Without either, link creation returns `error`.

### Deleting entries only at the destination

```json
{"local_path": "site", "remote_path": "/srv/www", "delete": true, "dry_run": true, "exclude": ["uploads"]}
```

- With `delete: true`, a directory transfer deletes destination files, directories and symbolic links that the source does not have, after every file and link has been transferred. Entries whose path has an element matching `exclude` and partial files are kept, and so are directories that hold them. Links are deleted themselves. Special entries (FIFOs, sockets, devices, Windows junctions) are never deleted. A single-file transfer ignores `delete`.
- Source entries reported as `skipped`, and for `transfer_pull` the remote `others` of `fs_manifest`, count as present. Nothing below a source entry that is not a directory is deleted (for example, a destination directory `www/shared` where the source `www/shared` is a skipped absolute link).
- A destination entry whose path differs from a source path only in letter case or Unicode normalization (NFC) is kept, with everything below it, and gets a `skipped` row naming the source path. This applies on every OS, because NTFS and APFS may treat both paths as one entry.
- Nothing is deleted when `failed` is 1 or more or a listing is incomplete (unreadable entries, or a local destination that could not be walked); the first row of `files` is a `skipped` row with path `.` that gives the reason.
- Rows are `deleted` (or `would-delete` with `dry_run`), counted in `deleted`. Run with `dry_run` first to review the list. Above 500 rows, `unchanged` rows are omitted first, then `sent` and `would-send` rows, so failures, skipped rows and deletions stay.
- `transfer_pull` checks each entry itself (not where a link points) against `--transfer-allow-path` and reports a denied entry as `error`. `transfer_push` deletes with `fs_remove`, which checks the directory that holds the link and the link name, not where the link points: on a target started with `--allow-path`, a link placed inside it can be deleted even if it points outside, and a link placed outside it cannot be deleted and gets an `error` row counted in `failed`.

## Without bridge

Transfer small files through `fs_read` and `fs_write` (contents pass through the model context):

- Text files: `fs_read` then `fs_write`.
- Binary files: read chunks with `fs_read` (`content_encoding: "base64"`, `offset`, `max_bytes`), write chunks with `fs_write` (`content_encoding: "base64"`, `offset`), and verify SHA-256 hashes with `fs_manifest`.
- Remote downloads: if the remote host can reach the URL directly, download it on the host with `net_request_http` (`save_to`).
