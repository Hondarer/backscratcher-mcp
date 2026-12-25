# コンテナーへの接続

> [!NOTE]
> この文書が正本です。英訳は [../en/container.md](../en/container.md) にあります。内容が一致しない場合は日本語版が優先されます。

`backscratcher` は SSH の接続先だけでなく、稼働中の Linux コンテナー (Podman、Docker、Kubernetes Pod) の内部でも動作します。  
`bridge` は `--` 以降に指定されたコマンドの標準入出力を通信路として使用するだけであるため、`ssh` の代わりに `podman exec -i` 等を指定すればコンテナー内の `backscratcher` にそのまま接続できます。

```mermaid
flowchart LR
    A[エージェント] -->|stdio| B[backscratcher bridge]
    B -->|"podman exec -i (stdio)"| C[コンテナー内の backscratcher]
    B -->|"ssh -T hop1 podman exec -i (stdio)"| C
```

Figure: コンテナーへの接続構成

SSH 接続先と共通の仕様については [利用ガイド](user-guide.md) を参照してください。

## 対象環境

- 対象は Linux コンテナー (Podman、Docker、Kubernetes Pod) です。Windows コンテナーには対応していません。
- `backscratcher` は静的リンクされた単一バイナリであるため、glibc ベースのイメージでも musl ベースのイメージ (Alpine Linux など) でも動作します。
- 配置・確認用スクリプト (`.agents/skills/backscratcher-connect/scripts/`) を使用する場合は、コンテナー内に `sh` および `uname`、`id`、`dirname`、`basename`、`ls`、`sha256sum`、`mkdir`、`rmdir`、`chmod`、`mv`、`cat`、`rm`、`cut`、`sed`、`df`、`head`、`tail`、`tr` が必要です。シェルを含まないコンテナーについては [シェルのないコンテナー](#シェルのないコンテナー) を参照してください。

## 経路の指定

`backscratcher-connect` スキルのスクリプト群では、経路引数 `ROUTE` (中継サーバーと接続先をカンマ区切りで並べたもの) の末尾の要素としてだけ、コンテナーを 1 つ指定できます。

Table: コンテナーの経路要素

| 末尾の要素 | 実行されるコマンド | 追加オプション用の環境変数 |
| --- | --- | --- |
| `podman:<コンテナー>` | `podman exec -i ... <コンテナー> sh -c <コマンド>` | `BACKSCRATCHER_PODMAN_OPTS` (例: `--user dev`) |
| `docker:<コンテナー>` | `docker exec -i ... <コンテナー> sh -c <コマンド>` | `BACKSCRATCHER_DOCKER_OPTS` (例: `--user dev`) |
| `kubectl:<pod>` | `kubectl exec -i ... <pod> -- sh -c <コマンド>` | `BACKSCRATCHER_KUBECTL_OPTS` (例: `-n app -c web --context prod`) |

- たとえば `podman:web` は接続元のコンテナー、`hop1,podman:web` は中継サーバー `hop1` 上のコンテナーを指します (後者は `hop1` まで SSH で接続し、`hop1` 上で `podman exec -i` を実行します)。
- 各環境変数の値は、`BACKSCRATCHER_SSH_OPTS` と同様に空白区切りで展開されます。

```bash
scripts/detect.sh podman:web
scripts/deploy.sh podman:web linux-amd64
scripts/probe.sh podman:web /tmp/backscratcher-0/backscratcher
BACKSCRATCHER_KUBECTL_OPTS='-n app -c web' scripts/deploy.sh kubectl:web-0 linux-amd64
```

## 配置

`deploy.sh` は SSH 接続先と同様に、コンテナー内の `/tmp/backscratcher-<uid>/backscratcher`、`.local/bin/backscratcher` (ホーム ディレクトリからの相対パス) の順で配置を試みます。  
コンテナーの既定ユーザーが `root` の場合は `/tmp/backscratcher-0/backscratcher` に配置されます。  
`deploy.sh`、`status.sh`、`uninstall.sh` に `--persistent` を付けると、2 番目の `.local/bin/backscratcher` だけを使います。

- ルート ファイルシステムが読み取り専用の場合や `/tmp` が `noexec` マウントされている場合は、書き込みと実行が可能なボリューム上のパスを第 3 引数に指定してください。
- コンテナーを再作成すると、ボリューム以外の領域に配置したファイルは消去されます (`podman restart` や `docker restart` による再起動では消去されません)。コンテナーを再作成した際は再度配置してください。
- 配置の状態は `scripts/status.sh podman:web` で、削除は `scripts/uninstall.sh podman:web` (操作ログも削除する場合は `--purge`) で行います。使い方は [取り除く](user-guide.md#取り除く) と [接続先の確認](user-guide.md#接続先の確認) を参照してください。
- `deploy.sh` による配置と `uninstall.sh` による削除は、接続先の `backscratcher` に `--allow-write` を付けない場合 (既定の読み取り専用) でも行えます。

## 登録コマンド

`bridge` の `--` の後ろに、`exec -i` でコンテナー内の `backscratcher` を直接起動するコマンドを指定します。  
実行ユーザーや名前空間などの追加オプションもあわせて指定してください。

```bash
claude mcp add backscratcher-web -- ~/.local/bin/backscratcher bridge -- podman exec -i web /tmp/backscratcher-0/backscratcher --mcp
claude mcp add backscratcher-web -- ~/.local/bin/backscratcher bridge -- docker exec -i --user dev web /tmp/backscratcher-1000/backscratcher --mcp
claude mcp add backscratcher-web -- ~/.local/bin/backscratcher bridge -- kubectl exec -i -n app -c web web-0 -- /tmp/backscratcher-1000/backscratcher --mcp
claude mcp add backscratcher-web -- ~/.local/bin/backscratcher bridge -- ssh -T -o BatchMode=yes hop1 podman exec -i web /tmp/backscratcher-0/backscratcher --mcp
```

> [!IMPORTANT]
> `exec` には必ず `-i` を指定し、`-t` は絶対に指定しないでください。  
> 疑似端末を割り当てると、端末制御シーケンスによって MCP の JSON-RPC 通信が破損します。

ポリシー制限オプション (`--allow-write`、`--allow-path` など) は、SSH 接続先と同様に `--mcp` の後ろに指定します。  
接続先は既定で読み取り専用です。  
`exec_run` や `fs_write` など接続先を変更するツールを使う場合は、`--mcp` の後ろに `--allow-write` を指定します。

## 注意点

- **実行ユーザー**: `backscratcher` は `exec` の既定ユーザー (イメージの `USER`、多くの場合は `root`) の権限で動作します。権限を絞る場合は `--user` (`kubectl` ではコンテナーの `securityContext`) を指定してください。
- **プロセスの寿命**: MCP セッションが終了すると、コンテナー内の `backscratcher` および `job_start` で起動した子プロセスも終了し、コンテナー内には残りません。
- **Pod のネットワークと名前空間**: 同一 Pod 内のコンテナーはネットワーク名前空間を共有するため、`forward_open` で `127.0.0.1:<port>` へ転送すると同じ Pod 内の別コンテナーのサービスにも到達できます。一方、PID 名前空間は既定では共有されないため、別コンテナーのプロセスは `proc_list` には表示されません。
- **操作ログ**: 既定の操作ログはコンテナー内 (`~/.local/state/backscratcher/`) に出力されるため、コンテナーを再作成すると失われます。永続化する場合は `--log-file` でボリューム上のパスを指定してください。
- **権限の範囲**: `podman exec` などを実行できる利用者は、もともとコンテナー内で任意のコマンドを実行する権限があります。`backscratcher` によって新たな権限が付与されることはありません。

## シェルのないコンテナー

distroless イメージなど `sh` を含まないコンテナーでは、配置・確認スクリプト (`deploy.sh` 等) は使用できません。  
次のように手動でバイナリをコピーして登録してください。

```bash
podman cp .agents/skills/backscratcher-connect/bin/backscratcher-linux-amd64 web:/tmp/backscratcher
podman exec web /tmp/backscratcher --version
claude mcp add backscratcher-web -- ~/.local/bin/backscratcher bridge -- podman exec -i web /tmp/backscratcher --mcp
```

- Docker の場合は `docker cp` を使用します。なお、`kubectl cp` はコンテナー内に `tar` を必要とするため、最小構成イメージへの配置には使用できません。
- シェルのないコンテナーでもファイル操作 (`fs_*`) や検索 (`search_*`) などのツールはそのまま利用できますが、`exec_run` でのシェル実行や code-server の導入は行えません。シェルを使わない `exec_run` (`argv` の指定) と `fs_write` などの変更には、接続先の `--allow-write` が要ります。

## code-server の利用

稼働中のコンテナー内にも、`backscratcher-code-server` スキルを使って [code-server を導入](code-server.md) できます。  
手順は SSH 接続先と共通ですが、コンテナー環境では次の条件を満たす必要があります。

Table: コンテナー内で code-server を使用する条件

| 条件 | 内容 |
| --- | --- |
| glibc | code-server 同梱の Node.js は glibc を必要とするため、Alpine Linux など musl ベースのイメージでは動作しない (`install` が展開前に停止する) |
| 必要なコマンド | コンテナー内に `bash`、`tar`、`gzip`、`sha256sum`、`od`、`uname`、`tr`、`df`、`tail`、`cut` が必要 (Alpine には標準で `bash` も含まれない) |
| `HOME` | 設定、ユーザー データ、拡張機能は `HOME` 配下に保存されるため、`HOME` が設定されており書き込み可能なディレクトリである必要がある |
| データの永続化 | コンテナーの再作成後も設定や拡張機能を維持する場合は、`HOME` にボリュームをマウントする |

code-server はコンテナー内の `127.0.0.1` のポート 8000〜8079 のうち最初に空いているポートで待ち受けます。  
コンテナーごとにネットワーク名前空間が分離されているため、通常はポート 8000 が使用されます。

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| Podman での配置・接続 | 検証済 | Podman 4.9.4 (rootless) |
| Docker (Podman の Docker 互換コマンド `docker`) での配置・接続 | 検証済 | Podman 4.9.4 の Docker 互換コマンド |
| Docker (Docker Engine) | 検証済 | CI (GitHub Actions の `ubuntu-latest` の Docker Engine 29.4.2 と、`ubuntu-24.04-arm` (arm64) の Docker Engine 28.0.4。`debian:stable-slim`)。`docker cp` で、ホストと同じアーキテクチャー (amd64 または arm64) の Linux の `backscratcher` を配置し、`docker exec -i` 経由の `session start --detach` で `exec_run` と `fs_read` を呼び出す |
| `kubectl` (生成されるコマンドの構文) | 検証済 | コマンド構文の確認 |
| `kubectl` (Kubernetes クラスター) | 検証済 | CI (GitHub Actions の `ubuntu-latest`、amd64。kind v0.33.0、Kubernetes v1.37.0 (`kubectl` v1.37.3)、`debian:stable-slim`)。`kubectl cp` で Linux の `backscratcher` を Pod に配置し、`kubectl exec -i` 経由の `session start --detach` で `sys_get_info`、`exec_run`、`fs_read` を呼び出す |
| 同一 Pod 内の別コンテナーのサービスへの `forward_open` 到達 | 検証済 | Podman の Pod |
| コンテナー内での code-server 導入・起動・ポート転送・ログイン・既定設定と拡張機能の反映 | 検証済 | Podman コンテナー (Oracle Linux 9、`debian:stable-slim`) |
| musl 環境での code-server 導入停止 (`bash` 不在および glibc 不在の検出) | 検証済 | Podman コンテナー (`alpine:3.22`) |
| connect スキルの `deploy.sh` → `status.sh` → `uninstall.sh` (配置物が残らないこと) | 検証済 | Podman 4.9.4 (rootless) の Oracle Linux 8・10 のコンテナー |

## 制限

- 対象は Linux コンテナーです。Windows コンテナーには対応していません。
- コンテナー要素を指定できるのは経路 (`ROUTE`) の末尾のみです。
- `sh` を含まない最小構成コンテナー (distroless など) では、配置・確認スクリプト、`exec_run` でのシェル実行、code-server の導入は行えません (`kubectl cp` もコンテナー内に `tar` を必要とします)。
- 永続ボリューム以外に配置した実行ファイルや既定の操作ログは、コンテナーを再作成すると失われます。
- コンテナー内で code-server を利用するには glibc、`bash`、`tar`、`gzip`、`sha256sum`、`od`、`uname`、`tr`、`df`、`tail`、`cut`、および書き込み可能な `HOME` が必要です (Alpine Linux など musl ベースのイメージは対象外です)。
- `exec` に `-t` (疑似端末割り当て) を指定すると MCP の JSON-RPC 通信が破損します (`-i` のみを指定してください)。
