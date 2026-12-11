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

- File data streams directly between `bridge` and `backscratcher` in 1 MiB chunks without passing through the model context. Each destination file is written to a temporary path, verified by SHA-256, and renamed into place.
- Transfers resume automatically: when a transfer is cancelled or the connection is lost, the partial file `<destination>.backscratcher-part` stays (on the target for `transfer_push`, on the local machine for `transfer_pull`), and the next transfer of the same file sends only the rest. `transfer_push` continues only if the partial file matches the start of the local file (otherwise it starts over). `transfer_pull` continues a partial file that is not larger than the remote file; if the remote file changed meanwhile, that transfer fails the final SHA-256 check and removes the partial file, and the next one starts over. `resumed_bytes` in its entry of `files` reports the bytes that were not transferred again. Other errors remove the partial file. A partial file left by a transfer you give up stays until you delete it.
- Files with matching SHA-256 hashes are skipped (`unchanged`), so repeated calls transfer only modified files. Existing files that differ are skipped and reported as `exists` unless `overwrite: true`. `dry_run: true` previews actions without transferring bytes.
- Up to `parallel` files (default 4, max 16) transfer concurrently while preserving result order.
- `bridge` offers the transfer tools only when the remote `backscratcher` has every tool, input, and output that transfers use. When it is older, `bridge` stops at startup and names what is missing; update `backscratcher` on the remote host, or start `bridge` with `--no-transfer`.
- `transfer_push` compares the bytes it would write with the free space at the destination before sending and fails without writing anything if they do not fit. For other large placements (for example `net_request_http` with `save_to`, or files written with `fs_write`), check `available_bytes` of `fs_stat` on the destination directory first.
- Transferred files keep their source modification times to the precision of the destination file system. Files reported as `unchanged` keep their existing modification times. Executable permissions are preserved between Linux hosts. Directory modification times are not preserved.
- A directory transfer creates every directory that `exclude` does not skip, including directories without files or with only excluded files or symbolic links. Directories that hold files to transfer are created by writing the files; the others are created before the files. `dirs` counts the directories this call created that way (or would create with `dry_run`); existing directories are not counted. A directory that cannot be created (for example, a file with the same name exists) is an `error` entry in `files` and counts in `failed`; the rest is still transferred. Created directories get their mode from the umask of the destination host.
- Symbolic links are not transferred, except that a `local_path` or `remote_path` that links to a directory is followed. Files and directories that exist only at the destination are not deleted.
- If `transfer_push` and `transfer_pull` are not listed, the server was registered without `backscratcher bridge`.

## Without bridge

Transfer small files through `fs_read` and `fs_write` (contents pass through the model context):

- Text files: `fs_read` then `fs_write`.
- Binary files: read chunks with `fs_read` (`content_encoding: "base64"`, `offset`, `max_bytes`), write chunks with `fs_write` (`content_encoding: "base64"`, `offset`), and verify SHA-256 hashes with `fs_manifest`.
- Remote downloads: if the remote host can reach the URL directly, download it on the host with `net_request_http` (`save_to`).
