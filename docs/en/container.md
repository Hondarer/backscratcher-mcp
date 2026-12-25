# Connecting into containers

> [!NOTE]
> This is an English translation. The Japanese version ([../ja/container.md](../ja/container.md)) is the single source of truth (SSOT) and takes precedence if they differ.

`backscratcher` runs not only on SSH targets, but also inside running Linux containers (Podman, Docker, and Kubernetes Pods). Because `bridge` simply uses the standard input and output of the command after `--` as its transport channel, passing `podman exec -i` or a similar command instead of `ssh` connects directly to `backscratcher` inside the container.

```mermaid
flowchart LR
    A[Agent] -->|stdio| B[backscratcher bridge]
    B -->|"podman exec -i (stdio)"| C[backscratcher in container]
    B -->|"ssh -T hop1 podman exec -i (stdio)"| C
```

Figure: Connection architecture for containers

For features shared with SSH targets, see the [User Guide](user-guide.md).

## Supported environments

- Only Linux containers (Podman, Docker, Kubernetes Pods) are supported (Windows containers are not supported).
- Because `backscratcher` is statically linked, it runs on both glibc-based and musl-based images (such as Alpine Linux).
- The deployment and verification scripts (`.agents/skills/backscratcher-connect/scripts/`) require `sh` along with `uname`, `id`, `dirname`, `basename`, `ls`, `sha256sum`, `mkdir`, `rmdir`, `chmod`, `mv`, `cat`, `rm`, `cut`, `sed`, `df`, `head`, `tail`, and `tr` inside the container. For minimal images without a shell, see [Containers without a shell](#containers-without-a-shell).

## Specifying the route

The scripts in the `backscratcher-connect` skill accept one container, only as the final element of the comma-separated `ROUTE` argument (after any SSH jump hosts).

Table: Container route elements

| Final route element | Executed command | Environment variable for extra flags |
| --- | --- | --- |
| `podman:<container>` | `podman exec -i ... <container> sh -c <command>` | `BACKSCRATCHER_PODMAN_OPTS` (e.g., `--user dev`) |
| `docker:<container>` | `docker exec -i ... <container> sh -c <command>` | `BACKSCRATCHER_DOCKER_OPTS` (e.g., `--user dev`) |
| `kubectl:<pod>` | `kubectl exec -i ... <pod> -- sh -c <command>` | `BACKSCRATCHER_KUBECTL_OPTS` (e.g., `-n app -c web --context prod`) |

- For example, `podman:web` targets a local container, while `hop1,podman:web` connects to `hop1` over SSH and runs `podman exec -i` there.
- Values in the `BACKSCRATCHER_*_OPTS` environment variables are split on whitespace, just like `BACKSCRATCHER_SSH_OPTS`.

```bash
scripts/detect.sh podman:web
scripts/deploy.sh podman:web linux-amd64
scripts/probe.sh podman:web /tmp/backscratcher-0/backscratcher
BACKSCRATCHER_KUBECTL_OPTS='-n app -c web' scripts/deploy.sh kubectl:web-0 linux-amd64
```

## Deployment

As on SSH targets, `deploy.sh` tries `/tmp/backscratcher-<uid>/backscratcher` first and falls back to `.local/bin/backscratcher` (relative to the home directory). When the container's default user is `root`, the binary is placed at `/tmp/backscratcher-0/backscratcher`. With `--persistent` (`deploy.sh`, `status.sh`, `uninstall.sh`), only the second candidate, `.local/bin/backscratcher`, is used.

- If the container's root file system is read-only or `/tmp` is mounted `noexec`, pass a writable, executable volume path as the third argument to `deploy.sh`.
- Recreating a container removes any files not stored on a persistent volume (restarting a container with `podman restart` or `docker restart` preserves them). Redeploy `backscratcher` after recreating the container.
- Check the deployment with `scripts/status.sh podman:web` and remove it with `scripts/uninstall.sh podman:web` (add `--purge` to remove the audit log as well); see [Removing](user-guide.md#removing) and [Checking the target](user-guide.md#checking-the-target).
- Placement with `deploy.sh` and removal with `uninstall.sh` also work when `backscratcher` on the target runs without `--allow-write` (read-only, the default).

## Registration commands

After `--` on `bridge`, specify the `exec -i` command that launches `backscratcher --mcp` inside the container, including any user or namespace flags used in the route:

```bash
claude mcp add backscratcher-web -- ~/.local/bin/backscratcher bridge -- podman exec -i web /tmp/backscratcher-0/backscratcher --mcp
claude mcp add backscratcher-web -- ~/.local/bin/backscratcher bridge -- docker exec -i --user dev web /tmp/backscratcher-1000/backscratcher --mcp
claude mcp add backscratcher-web -- ~/.local/bin/backscratcher bridge -- kubectl exec -i -n app -c web web-0 -- /tmp/backscratcher-1000/backscratcher --mcp
claude mcp add backscratcher-web -- ~/.local/bin/backscratcher bridge -- ssh -T -o BatchMode=yes hop1 podman exec -i web /tmp/backscratcher-0/backscratcher --mcp
```

> [!IMPORTANT]
> Always pass `-i` to `exec`, and never pass `-t`. Allocating a pseudo-terminal corrupts the MCP JSON-RPC stream.

Append policy restriction options (`--allow-write`, `--allow-path`, etc.) after `--mcp`, just as on SSH targets. The target is read-only by default; to use tools that change the target, such as `exec_run` and `fs_write`, add `--allow-write` after `--mcp`.

## Caveats

- **Container user**: `backscratcher` runs as the default user of `exec` (the image's `USER`, which is often `root`). To run with reduced privileges, pass `--user` (or configure `securityContext` in Kubernetes).
- **Process lifetime**: When the MCP session closes, `backscratcher` and any background jobs started via `job_start` terminate and leave no lingering processes in the container.
- **Pod networking and namespaces**: Containers in the same Pod share a network namespace, so opening a local forward to `127.0.0.1:<port>` with `forward_open` can reach services running in sibling containers in the same Pod. Because PID namespaces are not shared by default, processes in sibling containers do not appear in `proc_list`.
- **Audit log**: By default, the audit log is written inside the container (`~/.local/state/backscratcher/`) and is lost when the container is recreated. Pass `--log-file` pointing to a mounted volume to persist audit logs across container recreations.
- **Privilege model**: Anyone who can run `podman exec` or `docker exec` can already execute arbitrary commands inside the container; `backscratcher` does not grant additional privileges.

## Containers without a shell

In minimal images without `sh` (such as distroless images), the automated deployment scripts cannot run. Copy the binary into the container and register it manually:

```bash
podman cp .agents/skills/backscratcher-connect/bin/backscratcher-linux-amd64 web:/tmp/backscratcher
podman exec web /tmp/backscratcher --version
claude mcp add backscratcher-web -- ~/.local/bin/backscratcher bridge -- podman exec -i web /tmp/backscratcher --mcp
```

- For Docker, use `docker cp`. Note that `kubectl cp` requires `tar` inside the container and therefore cannot copy binaries into distroless Pods.
- File (`fs_*`) and search (`search_*`) tools work normally without a shell, whereas shell commands in `exec_run` (`command`) and code-server injection require a shell. `exec_run` without a shell (with `argv`) and changes such as `fs_write` require `--allow-write` on the target.

## Using code-server

You can also [inject code-server](code-server.md) into a running container using the `backscratcher-code-server` skill. The procedure is identical to SSH targets, subject to the following container-specific requirements:

Table: Requirements for running code-server in a container

| Requirement | Details |
| --- | --- |
| glibc | The Node.js runtime bundled with code-server requires glibc. Musl-based images such as Alpine Linux are unsupported (`install` stops before extraction) |
| Required commands | `bash`, `tar`, `gzip`, `sha256sum`, `od`, `uname`, `tr`, `df`, `tail`, and `cut` must be present in the container (Alpine does not include `bash` by default) |
| `HOME` | Configuration, user data, and extensions are stored under `HOME`, which must be set and point to a writable directory |
| Persistence | Mount a volume at `HOME` if you want settings and extensions to survive container recreation |

code-server binds to the first free port in 8000–8079 on `127.0.0.1` inside the container. Because each container has its own network namespace, port 8000 is typically selected.

## Verified scope

Table: Verified scope

| Target | Status | Method and environment |
| --- | --- | --- |
| Deployment and connection with Podman | Verified | Podman 4.9.4 (rootless) |
| Deployment and connection with Docker (Podman's Docker-compatible CLI `docker`) | Verified | Podman 4.9.4 Docker-compatible CLI |
| Docker (Docker Engine) | Verified | CI (GitHub Actions `ubuntu-latest` Docker Engine 29.4.2, and `ubuntu-24.04-arm` (arm64) Docker Engine 28.0.4; `debian:stable-slim`). Place the Linux `backscratcher` for the host architecture (amd64 or arm64) with `docker cp`, then call `exec_run` and `fs_read` through `session start --detach` and `docker exec -i` |
| `kubectl` (generated command syntax) | Verified | Generated command syntax check |
| `kubectl` (Kubernetes cluster) | Verified | CI (GitHub Actions `ubuntu-latest`, amd64; kind v0.33.0, Kubernetes v1.37.0 (`kubectl` v1.37.3), `debian:stable-slim`). `kubectl cp` places the Linux `backscratcher` in a Pod, and `session start --detach` through `kubectl exec -i` calls `sys_get_info`, `exec_run`, and `fs_read` |
| Reaching a sibling container service in the same Pod via `forward_open` | Verified | Podman Pod |
| code-server installation, startup, port forwarding, login, and default settings/extensions inside containers | Verified | Podman containers (Oracle Linux 9, `debian:stable-slim`) |
| Stopping code-server installation on musl images (detecting missing `bash` and missing glibc) | Verified | Podman container (`alpine:3.22`) |
| `deploy.sh` → `status.sh` → `uninstall.sh` of the connect skill (nothing of the deployment remains) | Verified | Oracle Linux 8 and 10 containers on Podman 4.9.4 (rootless) |

## Limitations

- Only Linux containers are supported (Windows containers are out of scope).
- A container element may appear only at the end of `ROUTE`.
- Minimal images without `sh` (such as distroless) cannot use the deployment scripts, shell commands in `exec_run` (`command`), or code-server injection (`kubectl cp` also requires `tar` inside the container).
- Binaries and default audit logs stored outside persistent volumes are lost when the container is recreated.
- Running code-server inside a container requires glibc, `bash`, `tar`, `gzip`, `sha256sum`, `od`, `uname`, `tr`, `df`, `tail`, `cut`, and a writable `HOME`; musl-based images such as Alpine Linux are not supported.
- Passing `-t` (pseudo-terminal allocation) to `exec` corrupts the MCP JSON-RPC stream (always pass `-i` only).
