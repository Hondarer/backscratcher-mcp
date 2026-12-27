# backscratcher-mcp

[English](#english) | [日本語](#日本語)

## English

`backscratcher` is an MCP server **deployed on the target machine (Windows / Linux) and accessed over the standard input and output of SSH or a similar channel**.  
Even where port forwarding and SFTP are unavailable, coding agents such as Claude Code and GitHub Copilot can inspect and operate remote machines over a plain SSH session.

This repository provides a single binary, a standard I/O multiplexing bridge, deployment automation skills, and documentation that records verified scope and practical guidance across representative network and OS configurations.

```text
agent --stdio(MCP)--> ssh -T hop1 ssh -T target backscratcher --mcp
```

Unlike typical SSH MCP servers that invoke `ssh` per operation on the client side, `backscratcher` runs directly on the target machine.

Table: Comparison with client-side SSH MCP servers

| | Client-side SSH MCP | backscratcher |
|---|---|---|
| Where it runs | On the machine that runs the agent | On the target machine |
| SFTP | Usually used for file transfer | Not used |
| Port forwarding | Often required for tunnels and some transfers | Not required |
| `AllowTcpForwarding no` | Routes that depend on forwarding stop there | Nested `ssh -T` reaches the target |
| Windows and encodings | Quote handling and character encodings remain the caller's responsibility | Handled on the target (PowerShell quoting, Shift_JIS, EUC-JP) |
| Session | Often opens a new SSH connection per call | Keeps one SSH connection for the whole MCP session |

### Supported configurations

`backscratcher` operates over any command that provides an 8-bit clean standard input/output stream to the target. Placing `backscratcher bridge` on the client side multiplexes file transfers, TCP/SOCKS5 port forwarding, an HTTP/HTTPS proxy through the client, and remote name resolution (`remote-dns`) over that single stdio stream.

```mermaid
flowchart TB
    subgraph Client["Client (Linux / macOS / Windows)"]
        Agent["Coding Agent (Claude Code, Copilot, etc.)"]
        Browser["Browser / Local VS Code"]
        LocalRes["Local Files / External Network & DNS"]
        Bridge["backscratcher bridge"]
        Agent <-->|"stdio (MCP)"| Bridge
        Browser <-->|"127.0.0.1 (--forward-local / forward_open)"| Bridge
        LocalRes <-->|"transfer_push/pull, --proxy, --remote-dns"| Bridge
    end

    subgraph Route["Transport (single stdio stream; multi-hop SSH & container exec)"]
        RouteProxy["SSH Route Proxy (optional):<br/>ProxyCommand backscratcher connect"]
        Hop1["Jump Host 1: ssh -T<br/>(works with AllowTcpForwarding no)"]
        RouteProxy <-->|"CONNECT tunnel"| Hop1
        HopN["Jump Host N / Container Host:<br/>ssh -T or podman / docker / kubectl exec -i"]
        Hop1 <-->|"SSH stdio (nested ssh -T, 0..N hops)"| HopN
    end

    subgraph Target["Target (Linux / Windows / Container)"]
        BS["backscratcher --mcp"]
        OS["Shell / PTY Jobs / Files / Services"]
        ProxyDNS["Loopback HTTP Proxy & remote-dns"]
        Apps["code-server<br/>Inner sshd + VS Code Server<br/>CLI Coding Agents (Copilot CLI, etc.)"]
        BS --> OS
        BS --> ProxyDNS
        BS <-->|"Loopback forward"| Apps
        Apps -->|"HTTPS_PROXY / DNS"| ProxyDNS
    end

    Bridge <-->|"MCP + Multiplexed Channel (stdio)"| RouteProxy
    HopN <-->|"stdio"| BS
```

Figure: Overview of supported configurations and multiplexed traffic paths

Table: Supported configurations

| Configuration | Route / Mechanism | Documentation |
|---|---|---|
| Direct or multi-hop SSH | `ssh -T [hop1 ssh -T ...] target backscratcher --mcp` (works even with `AllowTcpForwarding no` and no SFTP) | [User Guide](docs/en/user-guide.md) |
| Agents without MCP support | `backscratcher session start [--detach] -- ssh -T target backscratcher --mcp`, then `backscratcher tools` and `backscratcher call` from the shell | [Using backscratcher from agents without MCP](docs/en/cli-without-mcp.md) |
| SSH through an authenticated HTTP proxy | `ProxyCommand backscratcher connect -H user@proxy:port --password-file FILE %h %p` in `~/.ssh/config` (equivalent to Tera Term proxy settings) | [SSH route proxy](docs/en/ssh-proxy.md) |
| Running containers | `[ssh -T host] podman\|docker\|kubectl exec -i <container> backscratcher --mcp` | [Connecting into containers](docs/en/container.md) |
| Direct file transfer & TCP forwarding | `backscratcher bridge` (`transfer_push`, `transfer_pull`, `--forward-local`, `--forward-remote`, `--forward-socks`, `forward_open`) | [Client Subcommands Reference](docs/en/client.md#transfer-with-the-local-machine-bridge), [Port forwarding](docs/en/port-forward.md) |
| Outbound HTTP/HTTPS & DNS from isolated targets | Loopback HTTP proxy (`--proxy`, `--permit-proxy`, `proxy_rules_update`) and client-side name resolution (`--remote-dns`: Linux/glibc `getaddrinfo` relay, or a loopback DNS server on Windows) | [HTTP proxy through the client](docs/en/client-proxy.md), [Remote DNS](docs/en/remote-dns.md) |
| Browser VS Code on closed-network targets | Offline `code-server` on `127.0.0.1:8000-8079` via local forwarding (Linux glibc & Windows targets) | [Injecting code-server](docs/en/code-server.md) |
| Local desktop VS Code on closed-network targets | Offline VS Code Server + user-mode `sshd` on `127.0.0.1:2222` via local forwarding (Linux glibc targets) | [VS Code Remote - SSH](docs/en/vscode-remote-ssh.md) |
| CLI coding agents on isolated targets | CLI agent (such as Copilot CLI) using the client HTTP proxy and `remote-dns` | [CLI coding agents](docs/en/coding-agents.md) |

### Features

#### Connection and lifecycle

- **No port forwarding or SFTP required**: Operates solely over the standard input and output of an SSH or container `exec -i` session. Nested `ssh` traverses jump hosts even when `AllowTcpForwarding no` is set.
- **Support for older and minimal environments**: Runs as a single statically linked binary without glibc, Node.js, or Python on Linux kernel 3.2 or later (including musl-based Alpine Linux) and on Windows 10 / Windows Server 2016 or later.
- **Single persistent session**: Keeps one SSH connection for the entire MCP session, avoiding per-call connection overhead across multi-hop routes.
- **Session-scoped target resources**: On disconnect, terminates started commands and jobs with their descendants and closes forwarding, proxy, and `remote-dns` listeners and temporary files. Keeping services running after disconnect is out of scope.
- **Shell access for agents without MCP**: `backscratcher session` maintains the connection locally so `backscratcher tools` and `backscratcher call` expose the same tools as JSON commands, with `--confirm` prompts in the user's terminal.

#### Inspection and operation tools

- **Cross-platform normalization**: Absorbs shell, quoting, path, and character encoding differences between Windows and Linux on the target, including PowerShell quoting and Shift_JIS / EUC-JP conversion to UTF-8. Writing supports explicit encoding, BOM, and line endings.
- **File, search, and OS administration primitives**: Provides string replacement (`fs_edit`), `**` globs, grep with context and counts, file move/copy/delete, and unified management for services (systemd / Windows services), logs (journald / Event Log), processes, disks, and the Windows registry.
- **Interactive PTY and session environments**: Runs terminal programs (`sudo`, `ssh`, REPLs) in `pty` jobs (Linux pty / Windows ConPTY) with regex (`until`), idle (`idle_ms`), and virtual screen (`screen: true`) support. `env_init` and `--init-command` import setup-script variables such as `vcvars64.bat` or `env.sh` for later `exec_run` and `job_start` calls.
- **Network diagnostics**: Includes HTTP requests (`net_request_http`, including Unix-socket Docker APIs), TCP send/receive (`net_exchange`), DNS/connectivity/certificate checks (`net_check`), and listener inspection (`net_list_listeners`).
- **Progress notifications, cancellation, and self-describing guidance**: Streams MCP progress notifications for long operations, cancels running work on request, and supplies initialize instructions, tool descriptions, and `help_get`.

#### Multiplexed transfers and closed-network workflows

- **Direct file transfer**: With `backscratcher bridge`, `transfer_push` and `transfer_pull` transfer files and directories without passing contents through the agent context, checking free space, verifying SHA-256 hashes, and skipping unchanged files.
- **Port forwarding, HTTP proxy, and remote DNS**: When explicitly enabled on both ends, `backscratcher bridge` multiplexes bidirectional TCP forwarding, SOCKS5, an authenticated HTTP/HTTPS proxy (with optional `proxy_rules_update`), and client-side name resolution (`--remote-dns`) over the same stdio stream.
- **Closed-network IDE and agent skills**: Bundled agent skills automate offline deployment of `code-server`, `VS Code Remote - SSH`, and CLI coding agents onto targets without direct internet access.

#### Safety and governance

- **Startup policy restrictions**: Read-only by default; `--allow-write` runs with the connecting user's permissions. Options restrict tool groups, allowed paths/commands/hosts, user confirmation, and secret redaction.
- **Output limits, timeouts, and audit logs**: Truncates large outputs while preserving head and tail, enforces timeouts, and logs every tool call on the target.

### Tools

The target is read-only by default. Tools that modify the target (`exec_run`, `fs_write`, `fs_edit`, and others) are exposed only when the target runs with `--allow-write`. When transfers are enabled, the bridge offers `transfer_push` with `dry_run=true` even on read-only targets. `would-send` predicts a difference. Actual writes require permission.

Table: Tools provided

| Category | Tools |
|---|---|
| Usage guidance | `help_get` |
| Command execution | `exec_run` |
| Session environment | `env_init`, `env_clear` |
| Long-running jobs | `job_start`, `job_read`, `job_write`, `job_stop`, `job_list` |
| File operations | `fs_list`, `fs_stat`, `fs_du`, `data_query`, `sqlite_query`, `fs_read`, `fs_edit`, `fs_write`, `fs_mkdir`, `fs_move`, `fs_copy`, `fs_symlink`, `fs_remove`, `fs_chmod` (not on Windows), `archive_list`, `archive_read` |
| Search | `search_grep`, `search_find` |
| Diff inspection | `fs_manifest`, `fs_diff` |
| Privileged execution | `exec_sudo` (Linux only) |
| Environment info | `sys_get_info` |
| Batch calls | `batch_call` |
| Network | `net_request_http`, `net_exchange`, `net_check`, `net_list_listeners`, `net_list_interfaces`, `net_list_connections`, `net_get_config` |
| Administration | `proc_list`, `proc_kill`, `svc_list`, `svc_status`, `svc_control`, `log_query`, `log_read_file`, `proc_inspect`, `disk_list`, `container_list`, `container_logs`, `sched_list` |
| Windows registry | `reg_read`, `reg_write`, `reg_delete` (Windows only) |
| File transfer | `transfer_push`, `transfer_pull` (via `backscratcher bridge`) |
| Client network | `proxy_status`, `proxy_rules_update`, `forward_status`, `forward_open`, `forward_close`, `dns_status` (via `backscratcher bridge`, when enabled) |

### Bundled agent skills

The repository includes skills under `.agents/skills/` to automate deployment and remote development setup:

Table: Bundled agent skills

| Skill | Purpose |
|---|---|
| [`backscratcher-connect`](.agents/skills/backscratcher-connect/SKILL.md) | Verifies the SSH or container `exec -i` route, detects target OS/architecture/libc, deploys the `backscratcher` binary (and optional `remote-dns` adapter), and outputs the MCP registration command (or hands off to `backscratcher-cli`) |
| [`backscratcher-cli`](.agents/skills/backscratcher-cli/SKILL.md) | Uses a prepared target through shell commands when the agent cannot use MCP: starts a `backscratcher session`, runs `backscratcher tools` and `backscratcher call`, and stops the session |
| [`backscratcher-code-server`](.agents/skills/backscratcher-code-server/SKILL.md) | Fetches `code-server` and default extensions on the client, installs them offline on the target (with display locale setup and optional `remote-dns` patched-copy mode), starts `code-server` on `127.0.0.1`, and opens a local forward |
| [`backscratcher-vscode-remote-ssh`](.agents/skills/backscratcher-vscode-remote-ssh/SKILL.md) | Fetches the VS Code Server matching the local VS Code commit, pins it offline on a Linux target, starts a user-mode `sshd` on `127.0.0.1:2222`, and configures local `VS Code Remote - SSH` via a local forward |
| [`backscratcher-coding-agents`](.agents/skills/backscratcher-coding-agents/SKILL.md) | Guides deployment and step-by-step validation of CLI coding agents (Copilot CLI, agy, Claude Code, Codex, Grok) on isolated targets using the client HTTP proxy and `remote-dns` |

### Quick start

1. Build the binaries (requires Go 1.26 or later).

    ```bash
    make dist
    ```

2. Deploy the executable to the target over SSH standard input without SFTP. Place it under your own `/tmp/backscratcher-<uid>/` to avoid modifying system directories. Replace `1000` in the example commands with the UID returned by `id -u` on the target.

    ```bash
    ssh target 'mkdir -m 700 /tmp/backscratcher-1000 && cat > /tmp/backscratcher-1000/backscratcher && chmod 755 /tmp/backscratcher-1000/backscratcher' \
        < dist/backscratcher-linux-amd64
    ssh -T target /tmp/backscratcher-1000/backscratcher --version
    ```

3. Register the server with your agent. Placing the local binary in front as `bridge` enables `transfer_push` and `transfer_pull`.

    ```bash
    claude mcp add backscratcher -- /path/to/backscratcher bridge -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
    ```

    Without `bridge`, register the `ssh` command directly.

    ```bash
    claude mcp add backscratcher -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
    ```

    These commands start a read-only target; add `--allow-write` after `--mcp` when the agent must modify files or run commands. Always pass `-T` to every SSH hop to disable pseudo-terminal allocation.

4. Ask the agent to "check the target's OS with sys_get_info of backscratcher".

#### Using skills or release archives

Steps 2 and 3 can be delegated to the `.agents/skills/backscratcher-connect` skill; `make dist` copies the built binaries into the skill's `bin/` directory.

Prebuilt archives (`backscratcher-mcp-<tag>-bin.zip` and `.tar.gz`, keeping the leading `v` in `<tag>`) and `SHA256SUMS` are published on GitHub Releases. The archives contain the prebuilt binaries and the remote DNS adapters in both `dist/` and `.agents/skills/backscratcher-connect/bin/`.

Verify downloads with `sha256sum -c SHA256SUMS --ignore-missing` and `gh attestation verify <archive> --repo Hondarer/backscratcher-mcp` (see [Verifying downloaded archives](docs/en/development.md#verifying-downloaded-archives)).

To get better results from the agent, organize the SSH route, target layout, target diagnostic commands, and relevant source code in your local workspace (see [Preparing target information and sources on the client](docs/en/user-guide.md#preparing-target-information-and-sources-on-the-client)).

### Documentation

Documentation lives under [`docs/`](docs/README.md). The **Japanese documents (`docs/ja/`)** are the single source of truth (SSOT), and `docs/en/` contains English translations. Each guide covers procedures, verified scope (OS, CPU, libc, and product versions), and known limitations.

Table: Documentation

| Document | Contents |
|---|---|
| [User Guide](docs/en/user-guide.md) | Architecture, binary deployment, SSH route checks, agent registration, usage examples, troubleshooting |
| [Operations Guide](docs/en/operations.md) | Security model, restriction options, dedicated user and key, pinning the startup command, sudo configuration, audit log management |
| [Reference](docs/en/reference.md) | Startup options, policy restrictions, MCP specification, audit log format, limitations |
| [Tools Reference](docs/en/tools.md) | Common specification of all tools, encodings and line endings, tool list, tool inputs and outputs |
| [Client Subcommands Reference](docs/en/client.md) | Client-side subcommands (`bridge`, `connect`, `session`, `call`, `tools`, `profile`, `register`) |
| [Session environment](docs/en/session-env.md) | Importing setup-script environment variables into later commands, startup initialization, policy interactions |
| [Development Guide](docs/en/development.md) | Building, source layout, design rules, adding tools, process management, testing, releases |
| [Using backscratcher from agents without MCP](docs/en/cli-without-mcp.md) | Using the tools through shell commands when the agent cannot register MCP servers (`backscratcher session`, `backscratcher call`, `backscratcher tools`) |
| [SSH route proxy](docs/en/ssh-proxy.md) | Connecting over SSH through an authenticated HTTP proxy (`backscratcher connect`), and distinguishing the three kinds of proxy |
| [Storing SSH passwords](docs/en/ssh-password.md) | Connecting to password-authenticated SSH servers from agents, scripts, and VS Code (`backscratcher ssh-pass`, `backscratcher ssh`, `ProxyJump`) |
| [HTTP proxy through the client](docs/en/client-proxy.md) | Routing target HTTP/HTTPS traffic through the bridge's network |
| [Port forwarding](docs/en/port-forward.md) | Local forwards, remote forwards, and SOCKS5 over SSH stdio |
| [Remote DNS](docs/en/remote-dns.md) | Optional client-side name resolution over the existing MCP connection (Linux/glibc `getaddrinfo`, or a loopback DNS server on Windows) |
| [CLI coding agents](docs/en/coding-agents.md) | Deploying CLI coding agents and validating authentication and API access through the client proxy |
| [Injecting code-server](docs/en/code-server.md) | Installing code-server with default settings and extensions on a closed-network target and opening it via a local forward |
| [VS Code Remote - SSH](docs/en/vscode-remote-ssh.md) | Connecting local VS Code to a target through a user-mode sshd and a local forward, with the VS Code Server placed offline and pinned to the client version |
| [Connecting into containers](docs/en/container.md) | Deploying and registering `backscratcher` inside a running Podman, Docker, or Kubernetes container via `exec -i` |

### Security

Over SSH, `backscratcher` runs with the connecting user's permissions and requires no extra OS privileges or externally reachable listening port. Existing SSH authentication, OS file permissions, and `sudoers` rules continue to apply, and startup options (`--allow-write`, `--tools`, `--allow-path`, `--confirm`) narrow what an agent can invoke.

Optional [client HTTP proxy](docs/en/client-proxy.md), [port forwarding](docs/en/port-forward.md), and [remote DNS](docs/en/remote-dns.md) run over the MCP channel rather than `sshd` forwarding, so `no-port-forwarding` and `AllowTcpForwarding no` do not block them. All three are disabled by default and require explicit target flags (`--permit-proxy`, `--permit-forward-local`, `--permit-forward-remote`, `--remote-dns`); omit those flags from `command=` in `authorized_keys` to prohibit them. See the [Operations Guide](docs/en/operations.md) for details and [SECURITY.md](SECURITY.md) for reporting vulnerabilities.

### Changelog

Release notes for each version are published on [GitHub Releases](https://github.com/Hondarer/backscratcher-mcp/releases), with breaking changes listed at the top.

### License

This repository is licensed under the MIT License. See [LICENSE](LICENSE) for the full text.

## 日本語

`backscratcher` は、**接続先マシン (Windows / Linux) に配置し、SSH などの標準入出力経由で使用する** MCP サーバーです。  
ポート転送や SFTP が使えない環境でも、Claude Code や GitHub Copilot などのコーディング エージェントから、プレーンな SSH セッションだけで遠隔マシンを調査・操作できます。

本リポジトリは、単一バイナリ、標準入出力の多重化ブリッジ、導入自動化スキルに加え、代表的な構成での検証済みの範囲と実践的な知見をまとめた文書を提供します。

```text
エージェント --stdio(MCP)--> ssh -T hop1 ssh -T target backscratcher --mcp
```

エージェントを動かすマシン (以下、接続元) で `ssh` を起動する一般的な SSH 系 MCP サーバーとは異なり、`backscratcher` 自体は接続先マシン上で動作します。

Table: 接続元で動く SSH 系 MCP との違い

| | 接続元で動く SSH 系 MCP | backscratcher |
|---|---|---|
| 実行場所 | エージェントと同じマシン | 接続先マシン |
| SFTP | ファイル転送に使うことが多い | 使わない |
| ポート転送 | トンネルや一部の転送に必要になることが多い | 不要 |
| `AllowTcpForwarding no` | 転送に依存する経路はそこで止まる | `ssh -T` の入れ子で接続先まで届く |
| Windows と文字コード | 引用符と文字コードの差には、呼び出し側で対処する | 接続先で吸収する (PowerShell の引用符、Shift_JIS、EUC-JP) |
| セッション | 呼び出しのたびに SSH 接続を開くことが多い | MCP セッションの間、SSH は 1 本のまま |

### サポートされる構成

`backscratcher` は、接続先との間で 8 ビット透過の標準入出力を確保できる任意のコマンド経路で動作します。接続元で `backscratcher bridge` を挟むと、単一の標準入出力ストリーム上にファイル転送、TCP / SOCKS5 ポート転送、クライアント経由 HTTP/HTTPS プロキシ、および接続元を使う名前解決 (`remote-dns`) を多重化できます。

```mermaid
flowchart TB
    subgraph Client["接続元 (Linux / macOS / Windows)"]
        Agent["コーディング エージェント (Claude Code, Copilot など)"]
        Browser["ブラウザー / 接続元の VS Code"]
        LocalRes["接続元のファイル / 外部ネットワーク・DNS"]
        Bridge["backscratcher bridge"]
        Agent <-->|"stdio (MCP)"| Bridge
        Browser <-->|"127.0.0.1 (--forward-local / forward_open)"| Bridge
        LocalRes <-->|"transfer_push/pull, --proxy, --remote-dns"| Bridge
    end

    subgraph Route["通信経路 (単一の stdio ストリーム・多段 SSH / コンテナー exec 対応)"]
        RouteProxy["SSH 経路プロキシ (任意):<br/>ProxyCommand backscratcher connect"]
        Hop1["中継サーバー 1: ssh -T<br/>(AllowTcpForwarding no でも通過可能)"]
        RouteProxy <-->|"CONNECT トンネル"| Hop1
        HopN["中継サーバー N / コンテナー ホスト:<br/>ssh -T または podman / docker / kubectl exec -i"]
        Hop1 <-->|"SSH stdio (ssh -T の入れ子で 0〜N 段中継)"| HopN
    end

    subgraph Target["接続先 (Linux / Windows / コンテナー)"]
        BS["backscratcher --mcp"]
        OS["シェル / PTY ジョブ / ファイル / サービス"]
        ProxyDNS["ループバック HTTP プロキシ・remote-dns"]
        Apps["code-server<br/>内側の sshd + VS Code Server<br/>CLI 型コーディング エージェント (Copilot CLI など)"]
        BS --> OS
        BS --> ProxyDNS
        BS <-->|"ループバック転送"| Apps
        Apps -->|"HTTPS_PROXY / DNS"| ProxyDNS
    end

    Bridge <-->|"MCP + 多重化チャネル (stdio)"| RouteProxy
    HopN <-->|"stdio"| BS
```

Figure: サポートされる構成と多重化チャネルの通信経路

Table: サポートされる構成

| 構成 | 経路・仕組み | 参照文書 |
|---|---|---|
| 直接または多段の SSH 接続 | `ssh -T [hop1 ssh -T ...] target backscratcher --mcp` (`AllowTcpForwarding no` や SFTP 無効環境でも動作) | [利用ガイド](docs/ja/user-guide.md) |
| MCP を使えないエージェント | `backscratcher session start [--detach] -- ssh -T target backscratcher --mcp` を起動し、シェルから `backscratcher tools` と `backscratcher call` で利用 | [MCP を登録できないエージェントからの CLI での利用](docs/ja/cli-without-mcp.md) |
| 認証付き HTTP プロキシ経由の SSH 接続 | `~/.ssh/config` の Host ブロックに `ProxyCommand backscratcher connect -H user@proxy:port --password-file FILE %h %p` を指定 (Tera Term のプロキシ設定に相当) | [SSH 経路プロキシ](docs/ja/ssh-proxy.md) |
| 稼働中のコンテナーへの接続 | `[ssh -T host] podman\|docker\|kubectl exec -i <container> backscratcher --mcp` | [コンテナーへの接続](docs/ja/container.md) |
| ファイル直接転送・TCP ポート転送 | `backscratcher bridge` (`transfer_push`、`transfer_pull`、`--forward-local`、`--forward-remote`、`--forward-socks`、`forward_open`) | [クライアント サブコマンド リファレンス](docs/ja/client.md#接続元との転送-bridge)、[ポート転送](docs/ja/port-forward.md) |
| 閉鎖環境からの HTTP/HTTPS 通信・名前解決 | ループバック HTTP プロキシ (`--proxy`、`--permit-proxy`、`proxy_rules_update`) と接続元を使う名前解決 (`--remote-dns`。Linux/glibc の `getaddrinfo` 中継、Windows ではループバックの DNS サーバー) | [クライアント経由 HTTP プロキシ](docs/ja/client-proxy.md)、[接続元を使う名前解決](docs/ja/remote-dns.md) |
| 閉鎖環境でのブラウザー版 VS Code | `code-server` (`127.0.0.1:8000-8079`) をオフライン導入し、ローカル転送経由で利用 (Linux glibc / Windows 接続先) | [code-server の導入](docs/ja/code-server.md) |
| 閉鎖環境でのデスクトップ版 VS Code | VS Code Server とユーザー権限の `sshd` (`127.0.0.1:2222`) をオフライン配置し、ローカル転送経由で接続 (Linux glibc 接続先) | [VS Code Remote - SSH での利用](docs/ja/vscode-remote-ssh.md) |
| 隔離環境での CLI 型 AI コーディング エージェント | クライアント経由 HTTP プロキシと `remote-dns` を通じて認証・推論 API を利用 (Copilot CLI など) | [CLI 型 AI コーディング エージェントの導入](docs/ja/coding-agents.md) |

### 特長

#### 接続と動作期間

- **ポート転送・SFTP 不要**: SSH セッションやコンテナー `exec -i` の標準入出力だけで動作します。中継サーバーが `AllowTcpForwarding no` でも、`ssh` の入れ子で多段接続できます。
- **古い環境・軽量環境への対応**: 静的リンクした単一の実行ファイルで動作するため、glibc、Node.js、Python などのランタイムが不要です。Linux カーネル 3.2 以降 (musl ベースの Alpine Linux を含む) と Windows 10 / Windows Server 2016 以降に対応します。
- **単一セッションの維持**: MCP セッション中は 1 本の SSH 接続を維持するため、多段接続でもツール呼び出しごとの接続遅延が発生しません。
- **接続中だけの動作**: 切断時に、起動したコマンドやジョブを子孫プロセスごと終了し、ポート転送・プロキシ・`remote-dns` の待ち受けや一時ファイルも閉じます。切断後もサービスを動かし続ける使い方は対象外です。
- **MCP を使えないエージェントからの利用**: `backscratcher session` が接続元で接続を保ち、`backscratcher tools` と `backscratcher call` で同じツールを JSON 出力のシェル コマンドとして利用できます (`--confirm` のツールは利用者の端末で確認)。

#### 調査・操作ツール

- **OS・文字コードの差異吸収**: シェル、引用符、パスの違いに加え、Shift_JIS や EUC-JP の出力・ファイルを接続先側で UTF-8 へ変換します。書き込み時の文字コード、BOM、改行コードも指定できます。
- **ファイル・検索・OS 管理の統一操作**: 文字列置換 (`fs_edit`)、`**` 対応 glob、前後行・件数付き grep、ファイル操作、サービス (systemd / Windows サービス)・ログ (journald / イベント ログ)・プロセス・ディスク・Windows レジストリの管理を共通の形式で提供します。
- **疑似端末 (PTY) とセッション環境**: 端末を要するプログラム (`sudo`、`ssh`、REPL など) を `pty` ジョブ (Linux pty / Windows ConPTY) で実行でき、正規表現に一致する出力までの待機 (`until`)、出力が止まるまでの待機 (`idle_ms`)、仮想端末画面の取得 (`screen: true`) に対応します。また、`env_init` や `--init-command` で `vcvars64.bat` や `env.sh` などの環境変数を後続の `exec_run` と `job_start` へ引き継げます。
- **ネットワーク診断**: HTTP リクエスト (`net_request_http`、Unix ソケットの Docker API を含む)、TCP 送受信 (`net_exchange`)、名前解決・疎通・証明書確認 (`net_check`)、待ち受けポート一覧 (`net_list_listeners`) を備えます。
- **進捗通知・キャンセル・使い方の案内**: 長時間処理の進捗を MCP 通知で送り、要求のキャンセルで処理を停止します。初期化応答、ツール説明、`help_get` により、エージェント自身が適切なツールを選択できます。

#### 多重化転送と閉鎖環境向けワークフロー

- **直接ファイル転送**: 接続元で `backscratcher bridge` を挟むと、`transfer_push` と `transfer_pull` でエージェントのコンテキストを経由せずにファイルやディレクトリを転送できます。空き容量の確認、SHA-256 照合、同一内容の省略を行います。
- **ポート転送・HTTP プロキシ・名前解決**: 両端で有効化すると、`backscratcher bridge` が同じ標準入出力上で双方向の TCP ポート転送、SOCKS5、認証付き HTTP/HTTPS プロキシ (`proxy_rules_update` による規則更新に対応)、および接続元を使う名前解決 (`--remote-dns`) を提供します。
- **閉鎖環境向けスキル**: 同梱のエージェント スキルで、インターネットに出られない接続先への `code-server`、`VS Code Remote - SSH`、CLI 型 AI コーディング エージェントの導入・検証を自動化できます。

#### 安全性と運用

- **起動オプションによる制限**: 既定は読み取り専用で、`--allow-write` を指定すると接続ユーザーの権限で動作します。公開ツール グループ、許可パス、許可コマンド、接続先ホスト、事前確認、機密情報の伏せ字化を起動オプションで制限できます。
- **出力上限・タイムアウト・操作ログ**: 大きな出力は先頭と末尾を残して切り詰め、タイムアウトで処理を打ち切り、全ツール呼び出しを接続先のログに記録します。

### ツール

接続先は既定で読み取り専用です。接続先を変更するツール (`exec_run`、`fs_write`、`fs_edit` など) は、接続先を `--allow-write` 付きで起動したときだけ公開します。転送が有効なら、読み取り専用でも bridge の `transfer_push` で `dry_run=true` を使えます。`would-send` は差分の予測です。実際の書き込みには許可が必要です。

Table: 提供するツール

| 分類 | ツール |
|---|---|
| 使い方の案内 | `help_get` |
| コマンド実行 | `exec_run` |
| セッション環境 | `env_init`、`env_clear` |
| 長時間ジョブ | `job_start`、`job_read`、`job_write`、`job_stop`、`job_list` |
| ファイル操作 | `fs_list`、`fs_stat`、`fs_du`、`data_query`、`sqlite_query`、`fs_read`、`fs_edit`、`fs_write`、`fs_mkdir`、`fs_move`、`fs_copy`、`fs_symlink`、`fs_remove`、`fs_chmod` (Windows 以外)、`archive_list`、`archive_read` |
| 検索 | `search_grep`、`search_find` |
| 差分確認 | `fs_manifest`、`fs_diff` |
| 特権実行 | `exec_sudo` (Linux のみ) |
| 環境情報 | `sys_get_info` |
| 一括取得 | `batch_call` |
| ネットワーク | `net_request_http`、`net_exchange`、`net_check`、`net_list_listeners`、`net_list_interfaces`、`net_list_connections`、`net_get_config` |
| 管理 | `proc_list`、`proc_kill`、`svc_list`、`svc_status`、`svc_control`、`log_query`、`log_read_file`、`proc_inspect`、`disk_list`、`container_list`、`container_logs`、`sched_list` |
| Windows レジストリ | `reg_read`、`reg_write`、`reg_delete` (Windows のみ) |
| ファイル転送 | `transfer_push`、`transfer_pull` (`backscratcher bridge` 経由時) |
| 接続元の通信 | `proxy_status`、`proxy_rules_update`、`forward_status`、`forward_open`、`forward_close`、`dns_status` (`backscratcher bridge` で有効にした場合) |

### 同梱スキル

`.agents/skills/` に次のエージェント スキルを同梱しており、バイナリ配置や閉鎖環境向け開発環境の構築を自動化できます。

Table: 同梱スキル

| スキル | 内容 |
|---|---|
| [`backscratcher-connect`](.agents/skills/backscratcher-connect/SKILL.md) | SSH またはコンテナー `exec -i` の経路確認、接続先の OS・アーキテクチャー・libc 判定、`backscratcher` バイナリ (および任意の `remote-dns` アダプター) の配置、MCP 登録コマンドの生成 (または `backscratcher-cli` への引き継ぎ) |
| [`backscratcher-cli`](.agents/skills/backscratcher-cli/SKILL.md) | MCP を使えないエージェント向けのシェル操作。`backscratcher session` の開始、`backscratcher tools` と `backscratcher call` によるツール呼び出し、セッションの終了 |
| [`backscratcher-code-server`](.agents/skills/backscratcher-code-server/SKILL.md) | 接続元で `code-server` と既定拡張機能を取得してオフライン導入 (表示言語の設定や `remote-dns` 専用コピー モードを含む)、`127.0.0.1` での起動とローカル転送 |
| [`backscratcher-vscode-remote-ssh`](.agents/skills/backscratcher-vscode-remote-ssh/SKILL.md) | 接続元の VS Code の commit に対応する VS Code Server のオフライン配置・固定、ユーザー権限の `sshd` (`127.0.0.1:2222`) とローカル転送による接続 |
| [`backscratcher-coding-agents`](.agents/skills/backscratcher-coding-agents/SKILL.md) | 隔離環境の接続先への CLI 型 AI コーディング エージェント (Copilot CLI、agy、Claude Code、Codex、Grok) の配置と、HTTP プロキシ・`remote-dns` 経由の段階的な確認 |

### クイック スタート

1. ビルドします (Go 1.26 以降)。

    ```bash
    make dist
    ```

2. SFTP を使わずに SSH の標準入力経由で接続先に実行ファイルを配置します。システム領域を変更しないよう、自分専用の `/tmp/backscratcher-<uid>/` に配置します。コマンド例の `1000` は、接続先で `id -u` が返す UID に置き換えてください。

    ```bash
    ssh target 'mkdir -m 700 /tmp/backscratcher-1000 && cat > /tmp/backscratcher-1000/backscratcher && chmod 755 /tmp/backscratcher-1000/backscratcher' \
        < dist/backscratcher-linux-amd64
    ssh -T target /tmp/backscratcher-1000/backscratcher --version
    ```

3. エージェントに登録します。接続元の実行ファイルを `bridge` として挟むと、`transfer_push` と `transfer_pull` も利用できます。

    ```bash
    claude mcp add backscratcher -- /path/to/backscratcher bridge -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
    ```

    `bridge` を使わない場合は、`ssh` から始まるコマンドを直接登録します。

    ```bash
    claude mcp add backscratcher -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
    ```

    上記の登録コマンドは読み取り専用の接続先を起動します。エージェントにファイルの変更やコマンド実行を許可する場合は、`--mcp` の後ろに `--allow-write` を追加してください。SSH の各段には `-T` を指定し、疑似端末を割り当てないでください。

4. エージェントに「backscratcher の sys_get_info で接続先の OS を確認して」と指示します。

#### スキルやリリース アーカイブの利用

手順 2〜3 は `.agents/skills/backscratcher-connect` スキルに任せられます。`make dist` を実行すると、スキルの `bin/` に実行ファイルが複製されます。

GitHub Release では、タグ名の先頭の `v` を残したアーカイブ (`backscratcher-mcp-<tag>-bin.zip`、`.tar.gz`) と `SHA256SUMS` を公開しており、`dist/` と `.agents/skills/backscratcher-connect/bin/` の両方に実行ファイルと名前解決アダプターを同梱しています。

ダウンロードしたアーカイブは `sha256sum -c SHA256SUMS --ignore-missing` と `gh attestation verify <アーカイブ> --repo Hondarer/backscratcher-mcp` で検証できます ([ダウンロードしたアーカイブの検証](docs/ja/development.md#ダウンロードしたアーカイブの検証))。

エージェントを効果的に活用するには、SSH 接続経路、接続先のファイル システム構成、調査用コマンド、および関連ソース コードを接続元のワークスペースに整理しておくことを推奨します ([接続元に用意しておくと効果的な情報と資材](docs/ja/user-guide.md#接続元に用意しておくと効果的な情報と資材))。

### ドキュメント

文書は [`docs/`](docs/README.md) にあります。**日本語版 (`docs/ja/`)** が正本であり、`docs/en/` に英訳を配置しています。各文書には手順だけでなく、検証済みの範囲 (OS・CPU・libc・製品の版) と制限事項を記載しています。

Table: ドキュメント

| 文書 | 内容 |
|---|---|
| [利用ガイド](docs/ja/user-guide.md) | 仕組み、バイナリ配置、SSH 経路の確認、エージェントへの登録、利用例、トラブルシューティング |
| [運用ガイド](docs/ja/operations.md) | セキュリティ設計、制限オプション、専用ユーザーと鍵、起動コマンドの固定、sudo 設定、操作ログ管理 |
| [リファレンス](docs/ja/reference.md) | 起動オプション、ポリシーによる制限、MCP 仕様、操作ログ形式、制限事項 |
| [ツール リファレンス](docs/ja/tools.md) | 全ツール共通の仕様、文字コードと改行、ツール一覧、各ツールの入出力 |
| [クライアント サブコマンド リファレンス](docs/ja/client.md) | 接続元で使うサブコマンド (`bridge`、`connect`、`session`、`call`、`tools`、`profile`、`register`) |
| [セッション環境](docs/ja/session-env.md) | セットアップ スクリプトの環境変数の取り込み、起動時の初期化、制限オプションとの関係 |
| [開発ガイド](docs/ja/development.md) | ビルド、ソース構成、設計規約、ツールの追加手順、プロセス管理、テスト、リリース |
| [MCP を登録できないエージェントからの CLI での利用](docs/ja/cli-without-mcp.md) | MCP サーバーを登録できないエージェントからのシェルのコマンドでの利用 (`backscratcher session`、`backscratcher call`、`backscratcher tools`) |
| [SSH 経路プロキシ](docs/ja/ssh-proxy.md) | 認証付き HTTP プロキシを経由した SSH 接続 (`backscratcher connect`) と、3 つのプロキシの区別 |
| [SSH のパスワードの保存](docs/ja/ssh-password.md) | パスワード認証の SSH サーバーへの、エージェント・スクリプト・VS Code からの接続 (`backscratcher ssh-pass`、`backscratcher ssh`、`ProxyJump`) |
| [クライアント経由 HTTP プロキシ](docs/ja/client-proxy.md) | 接続先の HTTP/HTTPS 通信を bridge のネットワークで中継 |
| [ポート転送](docs/ja/port-forward.md) | SSH stdio 経由のローカル転送・リモート転送・SOCKS5 |
| [接続元を使う名前解決](docs/ja/remote-dns.md) | 名前解決を既存の MCP 接続で接続元へ中継する任意機能 (Linux/glibc の `getaddrinfo`、Windows ではループバックの DNS サーバー) |
| [CLI 型 AI コーディング エージェントの導入](docs/ja/coding-agents.md) | CLI 型 AI コーディング エージェントの配置とクライアント経由プロキシによる認証・API 通信の検証 |
| [code-server の導入](docs/ja/code-server.md) | 閉鎖環境の接続先への code-server・既定設定・拡張機能の導入とローカル転送での利用 |
| [VS Code Remote - SSH での利用](docs/ja/vscode-remote-ssh.md) | ユーザー権限の sshd とローカル転送による接続元の VS Code からの接続、VS Code Server のオフライン配置と、その VS Code の版への固定 |
| [コンテナーへの接続](docs/ja/container.md) | 稼働中の Podman、Docker、Kubernetes コンテナー内への `exec -i` による `backscratcher` の配置と登録 |

### 安全性

SSH 経由で使用する `backscratcher` は、通常の SSH 接続と同じユーザー権限で動作し、追加の OS 権限や外部から接続可能な待ち受けポートを必要としません。既存の SSH 認証、OS のファイル権限、sudoers による制御がそのまま適用されるほか、起動オプション (`--allow-write`、`--tools`、`--allow-path`、`--confirm`) で操作範囲を絞り込めます。

任意の [クライアント経由 HTTP プロキシ](docs/ja/client-proxy.md)、[ポート転送](docs/ja/port-forward.md)、[接続元を使う名前解決](docs/ja/remote-dns.md) は `sshd` の転送機能ではなく MCP の通信路を使用するため、`sshd` の `no-port-forwarding` や `AllowTcpForwarding no` では制限されません。いずれも既定では無効であり、接続先で `--permit-proxy`、`--permit-forward-local`、`--permit-forward-remote`、`--remote-dns` を指定した場合にのみ有効になります。禁止する場合は、`authorized_keys` の `command=` にこれらのオプションを指定しないでください。詳細は [運用ガイド](docs/ja/operations.md)、脆弱性の報告方法は [SECURITY.md](SECURITY.md) を参照してください。

### 変更履歴

版ごとの変更履歴は [GitHub Releases](https://github.com/Hondarer/backscratcher-mcp/releases) のリリース ノートに記載しています。互換性のない変更はリリース ノートの先頭に明記します。

### ライセンス

本リポジトリは MIT License のもとで公開しています。全文は [LICENSE](LICENSE) を参照してください。
