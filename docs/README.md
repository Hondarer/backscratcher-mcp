# backscratcher documentation

[English](#english) | [日本語](#日本語)

## English

**The Japanese documents in [`ja/`](ja/) are the single source of truth (SSOT)**, and [`en/`](en/) contains English translations. If they differ, the Japanese version takes precedence.

Table: Documents

| Document | English | Japanese (SSOT) | Contents |
|---|---|---|---|
| User Guide | [en/user-guide.md](en/user-guide.md) | [ja/user-guide.md](ja/user-guide.md) | Architecture, binary deployment, SSH route checks, agent registration, usage examples, troubleshooting |
| Operations Guide | [en/operations.md](en/operations.md) | [ja/operations.md](ja/operations.md) | Security model, restriction options, dedicated user and key, pinning the startup command, sudo configuration, audit log management |
| Reference | [en/reference.md](en/reference.md) | [ja/reference.md](ja/reference.md) | Startup options, policy restrictions, MCP specification, audit log format, limitations |
| Tools Reference | [en/tools.md](en/tools.md) | [ja/tools.md](ja/tools.md) | Common specification of all tools, encodings and line endings, tool list, tool inputs and outputs |
| Client Subcommands Reference | [en/client.md](en/client.md) | [ja/client.md](ja/client.md) | Client-side subcommands (`bridge`, `connect`, `session`, `call`, `tools`, `profile`, `register`) |
| Session environment | [en/session-env.md](en/session-env.md) | [ja/session-env.md](ja/session-env.md) | Importing setup-script environment variables into later commands, startup initialization, policy interactions |
| Development Guide | [en/development.md](en/development.md) | [ja/development.md](ja/development.md) | Building, source layout, design rules, adding tools, process management, testing, releases |
| Using backscratcher from agents without MCP | [en/cli-without-mcp.md](en/cli-without-mcp.md) | [ja/cli-without-mcp.md](ja/cli-without-mcp.md) | Using the tools through shell commands when the agent cannot register MCP servers (`backscratcher session`, `backscratcher call`, `backscratcher tools`) |
| SSH route proxy | [en/ssh-proxy.md](en/ssh-proxy.md) | [ja/ssh-proxy.md](ja/ssh-proxy.md) | Connecting over SSH through an authenticated HTTP proxy (`backscratcher connect`), and distinguishing the three kinds of proxy |
| Storing SSH passwords | [en/ssh-password.md](en/ssh-password.md) | [ja/ssh-password.md](ja/ssh-password.md) | Connecting to password-authenticated SSH servers from agents, scripts, and VS Code (`backscratcher ssh-pass`, `backscratcher ssh`, `ProxyJump`) |
| HTTP proxy through the client | [en/client-proxy.md](en/client-proxy.md) | [ja/client-proxy.md](ja/client-proxy.md) | Routing target HTTP/HTTPS traffic through the bridge's network |
| Port forwarding | [en/port-forward.md](en/port-forward.md) | [ja/port-forward.md](ja/port-forward.md) | Local forwards, remote forwards, and SOCKS5 over SSH stdio |
| Remote DNS | [en/remote-dns.md](en/remote-dns.md) | [ja/remote-dns.md](ja/remote-dns.md) | Optional client-side name resolution over the existing MCP connection (Linux/glibc `getaddrinfo`, or a loopback DNS server on Windows) |
| CLI coding agents | [en/coding-agents.md](en/coding-agents.md) | [ja/coding-agents.md](ja/coding-agents.md) | Deploying CLI coding agents and validating authentication and API access through the client proxy |
| Injecting code-server | [en/code-server.md](en/code-server.md) | [ja/code-server.md](ja/code-server.md) | Installing code-server with default settings and extensions on a closed-network target and opening it via a local forward |
| VS Code Remote - SSH | [en/vscode-remote-ssh.md](en/vscode-remote-ssh.md) | [ja/vscode-remote-ssh.md](ja/vscode-remote-ssh.md) | Connecting local VS Code to a target through a user-mode sshd and a local forward, with the VS Code Server placed offline and pinned to the client version |
| Connecting into containers | [en/container.md](en/container.md) | [ja/container.md](ja/container.md) | Deploying and registering `backscratcher` inside a running Podman, Docker, or Kubernetes container via `exec -i` |

When updating documentation, edit the Japanese version first and update the English version in the same change.

## 日本語

**[`ja/`](ja/) の日本語版を正本** とし、[`en/`](en/) に英訳を配置しています。日本語版と英語版で内容が一致しない場合は、日本語版が優先されます。

Table: 文書

| 文書 | 日本語 (正本) | 英語 | 内容 |
|---|---|---|---|
| 利用ガイド | [ja/user-guide.md](ja/user-guide.md) | [en/user-guide.md](en/user-guide.md) | 仕組み、バイナリ配置、SSH 経路の確認、エージェントへの登録、利用例、トラブルシューティング |
| 運用ガイド | [ja/operations.md](ja/operations.md) | [en/operations.md](en/operations.md) | セキュリティ設計、制限オプション、専用ユーザーと鍵、起動コマンドの固定、sudo 設定、操作ログ管理 |
| リファレンス | [ja/reference.md](ja/reference.md) | [en/reference.md](en/reference.md) | 起動オプション、ポリシーによる制限、MCP 仕様、操作ログ形式、制限事項 |
| ツール リファレンス | [ja/tools.md](ja/tools.md) | [en/tools.md](en/tools.md) | 全ツール共通の仕様、文字コードと改行、ツール一覧、各ツールの入出力 |
| クライアント サブコマンド リファレンス | [ja/client.md](ja/client.md) | [en/client.md](en/client.md) | 接続元で使うサブコマンド (`bridge`、`connect`、`session`、`call`、`tools`、`profile`、`register`) |
| セッション環境 | [ja/session-env.md](ja/session-env.md) | [en/session-env.md](en/session-env.md) | セットアップ スクリプトの環境変数の取り込み、起動時の初期化、制限オプションとの関係 |
| 開発ガイド | [ja/development.md](ja/development.md) | [en/development.md](en/development.md) | ビルド、ソース構成、設計規約、ツールの追加手順、プロセス管理、テスト、リリース |
| MCP を登録できないエージェントからの CLI での利用 | [ja/cli-without-mcp.md](ja/cli-without-mcp.md) | [en/cli-without-mcp.md](en/cli-without-mcp.md) | MCP サーバーを登録できないエージェントからのシェルのコマンドでの利用 (`backscratcher session`、`backscratcher call`、`backscratcher tools`) |
| SSH 経路プロキシ | [ja/ssh-proxy.md](ja/ssh-proxy.md) | [en/ssh-proxy.md](en/ssh-proxy.md) | 認証付き HTTP プロキシを経由した SSH 接続 (`backscratcher connect`) と、3 つのプロキシの区別 |
| SSH のパスワードの保存 | [ja/ssh-password.md](ja/ssh-password.md) | [en/ssh-password.md](en/ssh-password.md) | パスワード認証の SSH サーバーへの、エージェント・スクリプト・VS Code からの接続 (`backscratcher ssh-pass`、`backscratcher ssh`、`ProxyJump`) |
| クライアント経由 HTTP プロキシ | [ja/client-proxy.md](ja/client-proxy.md) | [en/client-proxy.md](en/client-proxy.md) | 接続先の HTTP/HTTPS 通信を bridge のネットワークで中継 |
| ポート転送 | [ja/port-forward.md](ja/port-forward.md) | [en/port-forward.md](en/port-forward.md) | SSH stdio 経由のローカル転送・リモート転送・SOCKS5 |
| 接続元を使う名前解決 | [ja/remote-dns.md](ja/remote-dns.md) | [en/remote-dns.md](en/remote-dns.md) | 名前解決を既存の MCP 接続で接続元へ中継する任意機能 (Linux/glibc の `getaddrinfo`、Windows ではループバックの DNS サーバー) |
| CLI 型 AI コーディング エージェントの導入 | [ja/coding-agents.md](ja/coding-agents.md) | [en/coding-agents.md](en/coding-agents.md) | CLI 型 AI コーディング エージェントの配置とクライアント経由プロキシによる認証・API 通信の検証 |
| code-server の導入 | [ja/code-server.md](ja/code-server.md) | [en/code-server.md](en/code-server.md) | 閉鎖環境の接続先への code-server・既定設定・拡張機能の導入とローカル転送での利用 |
| VS Code Remote - SSH での利用 | [ja/vscode-remote-ssh.md](ja/vscode-remote-ssh.md) | [en/vscode-remote-ssh.md](en/vscode-remote-ssh.md) | ユーザー権限の sshd とローカル転送による接続元の VS Code からの接続、VS Code Server のオフライン配置と、その VS Code の版への固定 |
| コンテナーへの接続 | [ja/container.md](ja/container.md) | [en/container.md](en/container.md) | 稼働中の Podman、Docker、Kubernetes コンテナー内への `exec -i` による `backscratcher` の配置と登録 |

文書を変更する際は正本の日本語版を変更し、同じ変更で英語版へ反映します。
