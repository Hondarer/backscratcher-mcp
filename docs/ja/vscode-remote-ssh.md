# VS Code Remote - SSH での接続先の利用

> [!NOTE]
> この文書が正本です。英訳は [../en/vscode-remote-ssh.md](../en/vscode-remote-ssh.md) にあります。内容が一致しない場合は日本語版が優先されます。

デスクトップ版 VS Code (Remote - SSH 拡張機能) から、`backscratcher` の Linux 接続先のファイルを編集し、ターミナルや Copilot Chat を使う手順を説明します。  
接続先がインターネットに接続できない閉鎖環境でも使えます。

一連の手順は `backscratcher-vscode-remote-ssh` スキル (`.agents/skills/backscratcher-vscode-remote-ssh/`) にまとめられており、エージェントが MCP ツールを使って実行します。  
この文書では、構成、事前の準備、配置される内容、版の更新、および制限を説明します。  
配置は `transfer_push` と `exec_run` を使うため、接続先を `--allow-write` 付きで起動する必要があります (既定の読み取り専用の接続先では行えません)。

ブラウザーだけで VS Code を使いたい場合、Windows 接続先や `/usr/sbin/sshd` のないコンテナーを使う場合、または MCP 切断時の自動停止や [`remote-dns`](remote-dns.md) が必要な場合は、[code-server の導入](code-server.md) を参照してください。

## 用途

- 接続先のシステムの sshd でポート転送や scp (sftp) が禁止されており、Remote - SSH で直接接続できない環境で、デスクトップ版 VS Code から接続先を編集する。
- 接続先がインターネットに接続できない環境で、VS Code Server を接続元から配置して使う。
- VS Code に組み込まれた Copilot Chat を、接続先のファイルとターミナルに対して使う (通信は接続元のネットワークを経由します)。

> [!IMPORTANT]
> この構成は、接続先のユーザーの権限で 2 つ目の sshd (以下、内側の sshd) を起動します。内側の sshd を通る接続には、システムの sshd の方針 (転送や scp の禁止) が適用されません。内側の sshd はシェルとポート転送を提供するため、`backscratcher` の制限 (読み取り専用、`--allow-command`、`--allow-path` など) も適用されず、その操作は `backscratcher` の操作ログに残りません。接続先の管理者が認めている環境でだけ使ってください。

## 構成

```mermaid
sequenceDiagram
    participant V as VS Code (Remote - SSH)
    participant A as エージェントと bridge (接続元)
    participant T as 接続先 (backscratcher)
    participant S as 内側の sshd (127.0.0.1:2222)
    A->>A: fetch (VS Code の commit の CLI とサーバーを取得し、SHA-256 を照合)
    A->>T: transfer_push、exec_run: place.sh (配置と版の固定)
    A->>T: exec_run: authorize.sh add (公開鍵の登録)
    A->>T: job_start: start.sh (後片付け、設定の作り直し、sshd の起動)
    T->>S: sshd -D
    A->>A: forward_open (接続元の LISTEN_PORT → 接続先の 127.0.0.1:2222)
    V->>S: SSH (専用の鍵、ローカル転送経由)
    S->>T: VS Code Server (配置済みの版)
```

Figure: VS Code Remote - SSH での接続の流れ

- 内側の sshd は、接続先の `127.0.0.1:2222` でだけ待ち受けます。接続元からは、`backscratcher` の [ポート転送](port-forward.md) を通じて届きます。
- VS Code Server の CLI とサーバーは、接続元で VS Code と同じ commit のものを取得し、SHA-256 を照合してから転送します。接続先でも配置の前に同じ値を照合します。接続先からの取得は行いません。
- 接続先の通信 (Copilot Chat、Marketplace など) は、[クライアント経由 HTTP プロキシ](client-proxy.md) を使う場合だけ、接続元のネットワークを経由します。

## 対象環境

Table: 対象環境

| 項目 | 条件 |
| --- | --- |
| 接続先 | Linux (glibc)、x64 または arm64 (arm64 は未検証)。musl の環境 (Alpine など) は対象外 |
| 接続先のコマンド | `/usr/sbin/sshd` と `ssh-keygen` (OpenSSH のサーバーのパッケージ)、`tar`、`gzip`、`sha256sum`、`df`、`ps` (procps。`status.sh` が使う)。プロセスは `/proc` を読んで探すため、`pgrep` と `pkill` は不要。システムの sshd が動いている必要はなく、root 権限も不要 |
| 接続先の空き容量 | 版ごとに約 1 GiB (転送する配布物 226 MiB と、展開後の 675 MiB) |
| VS Code を動かすマシン | VS Code、Remote - SSH 拡張機能、OpenSSH クライアント (`ssh`、`ssh-keygen`) |
| 接続元での取得 | Linux・macOS: `curl` と `sha256sum` (または `shasum`)。Windows: Windows PowerShell 5.1 以降 |

エージェントと bridge を動かすマシン (接続元) と、VS Code を動かすマシンは別でも構いません (例: VS Code は Windows、エージェントは WSL)。  
接続元の転送の待ち受けに、VS Code を動かすマシンから `127.0.0.1` で届く必要があります。  
WSL2 の場合は、WSL の localhost 転送で届きます。

## 事前の準備 (登録コマンド)

ポート転送とファイル転送を使います。  
登録コマンドには次のオプションが必要です。

Table: 必要なオプション

| 起動する側 | オプション |
| --- | --- |
| 接続先 | `--allow-write`、`--permit-forward-local` (`--allow-host` を使う場合は `127.0.0.1:2222` も許可する) |
| bridge | `--forward-local-allow-host '127.0.0.1:2222'` |

```text
backscratcher bridge --forward-local-allow-host '127.0.0.1:2222' -- ssh -T target /path/to/backscratcher --mcp --allow-write --permit-forward-local
```

Copilot Chat などを使う場合は、さらに [プロキシ経由の通信](#プロキシ経由の通信) のオプションを加えます。

## 手順の概要

スキルは次の順に進めます。  
詳しい手順は `SKILL.md` にあります。

1. **前提の確認**: 接続先の OS、CPU、`sshd` の有無、登録コマンドのオプションを確認します。
2. **commit の確認**: VS Code を動かすマシンで `code --version` を実行し、2 行目の commit (40 桁の 16 進数) を確認します。
3. **取得 (接続元)**: `scripts/client/fetch.sh COMMIT ARCH` (Windows は `fetch.ps1`) で、`packages/<COMMIT>-<ARCH>/` に CLI とサーバーを取得します。照合済みのフォルダーがあれば取得を省きます。
4. **配置 (接続先)**: エージェントが、スクリプトと配布物 (以下、キット) を `transfer_push` で送り、`place.sh` で配置します。配置したあと、エージェントがキットの配布物を削除します。
5. **鍵の登録 (VS Code を動かすマシンごとに初回だけ)**: 次の順に登録します。
    1. VS Code を動かすマシンで `ssh-key.sh key NAME` を実行し、公開鍵を表示します。
    2. 表示された公開鍵を `authorize.sh add` で接続先に登録します。登録すると、内側の sshd のホスト鍵が表示されます。
    3. VS Code を動かすマシンで、表示されたホスト鍵を `ssh-key.sh trust` に渡します。known_hosts が作られ、Host ブロックが表示されます。
    4. 利用者が、表示された Host ブロックを `~/.ssh/config` に追加します ([SSH の設定](#ssh-の設定))。
6. **開始 (backscratcher のセッションごと)**: `start.sh` を `job_start` で起動し、`forward_open` で接続元の `LISTEN_PORT` (既定 42222) を接続先の `127.0.0.1:2222` へ転送します。
7. **接続**: VS Code の「Remote-SSH: Connect to Host...」で `backscratcher-vscode-NAME` に接続します。接続後、`status.sh` で版の固定を確認します。
8. **終了**: セッションを終える前に、`cleanup.sh` で VS Code Server を止めます。

鍵は VS Code を動かすマシンごとに登録します。ほかのマシンの登録済みの鍵は残るため、複数のマシンから同じ接続先を使えます。  
登録済みの鍵とホスト鍵は `authorize.sh list` で表示し、使わなくなったマシンの鍵は `authorize.sh remove` で削除します。

### SSH の設定

`ssh-key.sh trust` (Windows は `ssh-key.ps1 trust`) は、次の形の Host ブロックを表示します。  
`~/.ssh/config` へは、利用者が追加します。  
スクリプトは `~/.ssh/config` を変更しません。

```text
Host backscratcher-vscode-NAME
    HostName 127.0.0.1
    Port 42222
    User <接続先の利用者>
    IdentityFile ~/.ssh/backscratcher-vscode-NAME_ed25519
    IdentitiesOnly yes
    UserKnownHostsFile ~/.ssh/backscratcher-vscode-NAME_known_hosts
    StrictHostKeyChecking yes
```

- 鍵と known_hosts は接続先ごとの専用のファイルで、ほかの SSH の設定と混ざりません。
- known_hosts は `[127.0.0.1]:<LISTEN_PORT>` の形で記録されます。`LISTEN_PORT` を変えたときは、`ssh-key.sh trust` を実行し直します。
- VS Code の設定 `remote.SSH.remotePlatform` に `{"backscratcher-vscode-NAME": "linux"}` を加えると、接続のたびの OS の選択を省けます。
- Windows の Remote - SSH は、`PATH` で最初に見つかる `ssh.exe` を使い、その `ssh` が読む設定ファイルを使います。Git for Windows などの別の `ssh.exe` が Windows の OpenSSH より先にあると、追加した Host ブロックが読まれず、`Could not resolve hostname` で接続できません。PowerShell で `ssh -G backscratcher-vscode-NAME` を実行し、`hostname 127.0.0.1` と `port <LISTEN_PORT>` が表示されることを確かめます。表示されない場合は、VS Code の設定 `remote.SSH.path` に `C:\Windows\System32\OpenSSH\ssh.exe` を指定します。
- VS Code の Agents ウィンドウから接続する場合は、接続先の一覧を `%USERPROFILE%\.ssh\config` (Windows 以外は `~/.ssh/config`) から作り、Host の中身を `PATH` で最初に見つかる `ssh` の `ssh -G` で解決します。この経路は `remote.SSH.path` を使いません。
    - `ssh` が複数ある場合は、`PATH` の順と、最初の `ssh` が読む設定ファイル (その `ssh` の `HOME` の `.ssh/config`) を確かめます。PowerShell の `where.exe ssh` で、`PATH` の順に `ssh` が表示されます (確かめる `PATH` は、VS Code を起動したときのものです)。
    - 最初の `ssh` が読む設定ファイルが `%USERPROFILE%\.ssh\config` と違う場合は、最初の `ssh` の設定ファイルにも同じ Host ブロックを追加し、`IdentityFile` と `UserKnownHostsFile` を絶対パスで記述してください (`UserKnownHostsFile` の `~` は、最初の `ssh` の `HOME` に展開されるため)。追加したら、最初の `ssh` で `ssh -G backscratcher-vscode-NAME` を実行して確かめてください。

## 配置される内容

接続先の配置は次のとおりです。

Table: 接続先に配置される内容

| パス | 内容 |
| --- | --- |
| `~/.vscode-server/code-<COMMIT>` | CLI を起動するラッパー。agent host をこの commit に固定する ([版の固定](#版の固定)) |
| `~/.vscode-server/backscratcher-cli/code-<COMMIT>` | CLI の本体 (`cli-alpine-<ARCH>`。静的リンクのため glibc の環境でも動作する) |
| `~/.vscode-server/cli/servers/Stable-<COMMIT>/server/` | サーバー (`server-linux-<ARCH>` を展開したもの) |
| `~/.vscode-server/cli/servers/lru.json` | 配置済みの版の一覧。先頭は、最後に配置した版か、agent host が最後に使った版 |
| `~/.vscode-server/extensions/`、`~/.vscode-server/data/` | 拡張機能と利用者データ (VS Code Server が作成) |
| `~/.local/share/backscratcher-vscode-remote-ssh/kit/` | スクリプト (`scripts/linux/` と、共有の補助処理 `scripts/lib/`) と、転送した配布物 |
| `~/.local/share/backscratcher-vscode-remote-ssh/sshd/` | 内側の sshd の設定、ホスト鍵、`authorized_keys` (ディレクトリの権限は 700、ファイルは 600) |

`place.sh` は、配置済みの版をもう一度配置するときはサーバーを残し、ラッパーと CLI だけを書き換えます。  
このため、その版のサーバーが動いていても実行できます。

### 内側の sshd の設定

`start.sh` は、backscratcher のセッションごとに次の設定を作り直します。  
設定ファイルは `sshd -t` で検査してから置き換えます。

- `ListenAddress 127.0.0.1`、`Port 2222` (環境変数 `BSVR_SSHD_PORT` で変更可)
- `AllowUsers <接続先の利用者>`、公開鍵認証だけ (`PasswordAuthentication no`、`KbdInteractiveAuthentication no`)
- `AllowTcpForwarding local`、`AllowStreamLocalForwarding local` (Remote - SSH がサーバーへの接続に使う)
- エージェント転送、X11 転送、トンネル、`GatewayPorts`、`PermitUserEnvironment`: 無効
- `Subsystem sftp`: 記述しない (sftp と、SFTP 方式の scp は拒否される)
- `StrictModes yes`: 鍵のファイルのあるディレクトリからホーム ディレクトリまでの所有者と権限が条件を満たす場合だけ、公開鍵認証を受け付けます ([ディレクトリの権限の検査](#ディレクトリの権限の検査))
- `SetEnv`: スキルの印 `BACKSCRATCHER_VSCODE_SKILL=1` ([普段の接続との見分け](#普段の接続との見分け))。プロキシを使う場合は、プロキシの環境変数も書く ([プロキシ経由の通信](#プロキシ経由の通信))

sshd は SSH のセッションを作るときに環境変数を初期化するため、`job_start` の環境は VS Code Server に届きません。必要な環境変数は `SetEnv` で渡します。

### ディレクトリの権限の検査

内側の sshd (`StrictModes yes`) は、鍵のファイル (`authorized_keys`) のあるディレクトリからホーム ディレクトリまでの各ディレクトリが、本人か root の所有で、グループとその他が書き込めない場合だけ、公開鍵認証を受け付けます。  
ユーザーごとのグループでも例外になりません。

スクリプトは、公開鍵認証が拒否されないよう、次のように動作します。

- **スキルのディレクトリ** (`~/.local/share/backscratcher-vscode-remote-ssh` と `sshd`): `authorize.sh` と `start.sh` が `700` にします。
- **その上のディレクトリ** (`~/.local/share`、`~/.local`、ホーム ディレクトリ): `start.sh` が検査します。問題があれば、sshd を起動せずに終了コード 1 で終了し、ディレクトリと `chmod go-w` の案内を表示します。ほかのソフトウェアも使うディレクトリのため、権限は変えません。

`umask 002` の環境 (Oracle Linux 8 などで、ユーザーごとのグループを使うユーザー) では、シェルの `mkdir` で作るディレクトリが `775` になります。  
backscratcher のツール (`transfer_push` など) が作るディレクトリは、`0755` から umask の分を除いた権限で、`umask 002` でも `755` です。  
スキルの手順では、キットの送り方によらないよう、キットを送る前に `umask 022` でスキルのディレクトリを作ります。  
すでに `775` のディレクトリがあって `start.sh` が終了した場合は、利用者が `chmod go-w <ディレクトリ>` を実行してから、`start.sh` を起動し直します。

## プロキシ経由の通信

接続先の VS Code Server、Copilot Chat、ターミナルからの通信は、[クライアント経由 HTTP プロキシ](client-proxy.md) を使う場合だけ接続元のネットワークを経由します。  
接続先を `--permit-proxy`、bridge を `--proxy` と次の `--proxy-allow-host` 付きで起動してから、`start.sh` を起動します。

Table: プロキシの許可先

| 用途 | 許可先 |
| --- | --- |
| Copilot | `github.com:443`、`api.github.com:443`、`*.githubcopilot.com:443`、`copilot-proxy.githubusercontent.com:443` |
| VS Code の「新しい Copilot CLI セッション」による接続先への Copilot CLI の導入 | `gh.io:443`、`raw.githubusercontent.com:443`、`release-assets.githubusercontent.com:443` |
| 接続先での Marketplace からの導入 | `marketplace.visualstudio.com:443`、`*.gallerycdn.vsassets.io:443`、`*.gallery.vsassets.io:443`、`main.vscode-cdn.net:443` |
| Remote - SSH 自身による取得 ([予備の経路](#remote---ssh-自身による取得)) | `update.code.visualstudio.com:443`、`vscode.download.prss.microsoft.com:443` |

- `start.sh` は、セッションのプロキシ (`HTTPS_PROXY` など) と `NO_PROXY=127.0.0.1,localhost,::1` を `SetEnv` で SSH のセッションに渡します。`NO_PROXY` がないと、接続先の内部の通信もプロキシへ送られます。
- プロキシの URL には、セッションごとのトークンが含まれます。動いている VS Code Server は起動したときの URL を使い続けるため、`start.sh` は最初に前のセッションの VS Code Server を止めます。
- 次の宛先への接続は拒否されますが、動作には影響しません: テレメトリ (`mobile.events.data.microsoft.com`、`default.exp-tas.com`、`copilot-telemetry.githubusercontent.com`、Application Insights)、クラウドのメタデータ (`169.254.169.254`、`metadata.google.internal`)。
- 拡張機能の署名の検証は、CRL・OCSP (`crl3.digicert.com:80`、`ocsp.digicert.com:80`) にも接続しようとします。許可しなくても、署名の検証は成功します。
- 接続先の名前解決 ([remote-dns](remote-dns.md)) は使いません。`start.sh` は DNS アダプターの環境変数 (`LD_PRELOAD` と `BACKSCRATCHER_DNS_*`) を SSH のセッションに渡さず、VS Code Server も子プロセスの起動時に `LD_PRELOAD` を除くためです。接続先で自分で名前を解決する機能 (Copilot Chat の Web Fetch など) は失敗します。

プロキシを使わない場合、Copilot Chat は動作しません。拡張機能は、VS Code からの中継で導入できます ([拡張機能と表示言語](#拡張機能と表示言語))。

## 版の固定

VS Code 1.144 では、接続先で agent host (`code-<COMMIT> agent host`) が動き、その下で VS Code Server と Copilot の実行環境 (`copilot-runtime`) が動きます。agent host は、固定しないと次のように動作します。

- 通信できる場合は、最新の stable 版を確認して取得し、VS Code と異なる版のサーバーを動かします。
- 通信できない場合は、`lru.json` の先頭の版を動かします。

`place.sh` が書くラッパー `~/.vscode-server/code-<COMMIT>` は、環境変数 `VSCODE_CLI_INITIAL_AH_VERSION=<COMMIT>` を付けて CLI の本体を起動します。  
Remote - SSH は、VS Code と同じ commit の `code-<COMMIT>` があればそれを起動します。  
このとき、agent host のログ (`~/.vscode-server/cli/agent-host-stable.log`) に `Using initial agent host version override: <COMMIT>` が記録されます。

版の固定が保たれ続けるのは、接続先が更新の取得先 (`update.code.visualstudio.com`) に届かない場合 (オフライン、またはプロキシが許可していない場合) だけです。届く場合は、次の更新の要求か更新の確認が起きるまでしか保たれません。  
`VSCODE_CLI_INITIAL_AH_VERSION` は、agent host が最初に版を解決するときだけ使われます。その後、agent host は次の 2 つの場合に、更新の取得先に最新の stable を問い合わせます。

- **更新の要求**: VS Code が更新を求め、CLI の管理用ソケットへ `POST /upgrade` が送られた場合
- **更新の確認**: agent host の起動から約 6 時間が過ぎた場合

問い合わせた後の動作は、接続先が更新の取得先に届くかどうかで変わります。  
[Remote - SSH 自身による取得](#remote---ssh-自身による取得) の許可先をプロキシに加えると、接続先は更新の取得先に届きます。

Table: 更新の問い合わせの後の動作と版の固定

| 問い合わせ | 届かない場合 | 届く場合 |
| --- | --- | --- |
| 更新の要求 | 確認が失敗し、キャッシュしている版が残る。版の固定は保たれる | 最新の stable を取得して `lru.json` の先頭に置き、約 3 秒後にその版でサーバーを再起動する。版の固定は保たれない |
| 更新の確認 | 確認が失敗し、キャッシュしている版が残る。版の固定は保たれる | 最新の stable を取得して `lru.json` の先頭に置く。動いているサーバーは止まるまで動き続け、次の起動 (次の接続) で最新の stable が動く。版の固定は保たれない |

版が移ったあとの `status.sh` は、更新の要求と更新の確認のどちらで移った場合も警告し、終了コード 1 を返します。

VS Code の示すプロトコルの版を agent host が受け付けない場合 (接続先に古い版を固定している場合) は、Agents ウィンドウからの接続が失敗します。  
その際、`Cannot connect to <HOST>: Client offered protocol versions [...], none of which are compatible with this server's version ...` の通知に「Update Server」と「Show Options」のボタンが出ます。  
接続先の一覧では、その接続先に「Update required」と表示されます。

「Update Server」は更新の要求を送ります。  
接続先が更新の取得先に届く場合は、`Updating <HOST>...: Restarting in 2s...` の後に最新の stable でサーバーを再起動し、接続できるようになります (版の固定は保たれません)。  
届かない場合は、版は変わらず、`<HOST> is already on the latest version.` と表示され、接続できないままです。  
この表示は、接続先が最新の版であることを意味しません。  
VS Code と同じ版を `place.sh` で配置し直してから接続します ([VS Code の更新](#vs-code-の更新))。

`status.sh` は、スキルのプロセス (印のあるもの、[普段の接続との見分け](#普段の接続との見分け)) について、次の場合に警告し、終了コード 1 を返します。

- スキルのプロセスが使う `Stable-*` に、CLI (`code-<COMMIT>`) のない版がある (agent host が取得したと考えられるもの)。
- スキルのプロセスが使う版の `code-<COMMIT>` が `place.sh` のラッパーではなく、`start.sh --commit` でもその版に固定していない。
- スキルの agent host が、自分と異なる commit のサーバーを動かしている。
- スキルのプロセスが動かしているサーバーが、固定された版ではない。

スキルのプロセスが使っていない、ラッパーのない版は、`other: Stable-<COMMIT> ... (not placed by place.sh; not used by this skill)` と表示し、警告にしません。普段の Remote - SSH の接続が取得した版です。版を固定できずに取得された版は、スキルの接続中に `status.sh` を実行すると警告になります。

`VSCODE_CLI_INITIAL_AH_VERSION` は公開されていない環境変数です。将来の VS Code で使われなくなった場合は、`status.sh` の警告で分かります。

## VS Code の更新

接続先がオフラインの場合、VS Code だけが先に更新されると、新しい版のサーバーがないため接続できません。  
新しい版を先に配置してから、VS Code を更新します。  
VS Code の自動更新を止める設定 (`update.mode` を `none`) にしても、配置した版のサーバーで接続できます。

Windows のユーザー インストーラーの VS Code では、`update.mode` を `none` にした時点で、取得済みで適用を待っている更新が取り消されます。  
取り消された更新は、ウィンドウを閉じても適用されません。

1. 新しい commit を確認し、取得と配置を行います。古い VS Code で接続したままでも配置できます。動いているサーバーには影響しません。
2. すべてのウィンドウを閉じて、VS Code を更新します。取得済みの更新は、すべてのウィンドウを閉じたときにだけ適用されます。
3. `start.sh` を起動し直し (同じセッションで動いていれば `job_stop` してから `job_start`)、再接続します。前に接続していたウィンドウには「再接続できません。ウィンドウを再読み込みしてください。」と表示されるので、ウィンドウを再読み込みします。`status.sh` で、新しい版が固定されていることを確認します。
4. 動作を確認したら、`cleanup.sh` を実行してから `place.sh --prune <新しい COMMIT>` で、ほかの版を削除します。

導入済みの拡張機能と言語パックの登録は、版を更新しても引き継がれます。

### Remote - SSH 自身による取得

接続元で配布物を取得できず、接続先がプロキシを使える場合は、Remote - SSH に接続先でサーバーを取得させることもできます。  
[プロキシの許可先](#プロキシ経由の通信) に `update.code.visualstudio.com:443` と `vscode.download.prss.microsoft.com:443` を加え、`start.sh --commit <COMMIT>` で起動します。  
この経路にはラッパーがないため、`--commit` が `SetEnv` で agent host の版を固定します。  
VS Code を更新するたびに、新しい commit で起動し直します。  
更新の取得先を許可しているあいだは、更新の要求か、起動から約 6 時間後の更新の確認があると、版の固定は保たれなくなります ([版の固定](#版の固定))。  
版の固定を保つ場合は、サーバーを取得したあと、この 2 つのホストを許可先から外し、`status.sh` で確認します。

## 拡張機能と表示言語

Table: 拡張機能の導入方法

| 導入の方法 | 条件 |
| --- | --- |
| Marketplace から接続先で取得 | プロキシに Marketplace の許可先が必要 |
| VS Code からの中継 | 接続先が通信できない場合、VS Code は自身が動くマシンで取得して接続先へ送る。プロキシは不要 |
| VSIX ファイル | `transfer_push` で送り、`~/.vscode-server/cli/servers/Stable-<COMMIT>/server/bin/code-server --install-extension <vsix>` で導入する |

- サーバーの表示言語は、VS Code の表示言語に従います。
- VS Code の画面から導入・更新した言語パックは、`~/.vscode-server/data/languagepacks.json` に自動で登録されます。新しい版の翻訳は、サーバーを止めて再接続したあとに使われます。
- プロキシ経由で最初に接続すると、サーバーは VS Code の表示言語の言語パックを Marketplace から自動で導入します。導入は拡張機能ホストの起動後に行われるため、その接続では、接続先の拡張機能の文言 (Git のビューなど) が英語のままです。サーバーを止めて (`start.sh` の起動し直し、または `cleanup.sh`) 再接続すると、表示言語が適用されます。
- `--install-extension` で導入した言語パックは登録されず、英語で表示されます。code-server スキルの `scripts/lib/language-packs.mjs` を、サーバー同梱の `node` で `language-packs.mjs ~/.vscode-server/data ~/.vscode-server/extensions` と実行すると登録されます。

## ターミナルと Copilot

- VS Code のターミナルは、接続先のシェルで動作します。プロキシを使う場合、ターミナルにも `HTTPS_PROXY` と `NO_PROXY` が渡ります。
- ターミナルや Copilot CLI に表示される時刻は、接続先の時刻帯 (`/etc/localtime` または `TZ`) に従います。スキルは `TZ` を渡しません。
- Copilot Chat は、接続先の agent host の下の `copilot-runtime` で動作し、認証は VS Code のサインインを使います。接続先の `~/.copilot` にトークンのファイルは作られません。
- Copilot CLI をターミナルで使う場合は、[CLI 型 AI コーディング エージェントの導入](coding-agents.md) の手順で接続先に転送し、さらに `~/.local/bin/copilot` に実行ファイルかそのリンクを置きます。VS Code 1.144 のターミナルの PATH には、npm から Copilot CLI を導入しようとする `copilot` (`server/bin/copilot-shim`) が加わるため、PATH でそれより先に見つかる場所に置きます。Copilot CLI の認証情報 (`~/.copilot/config.json`) は、サーバーの版を更新しても引き継がれます。

## 終了と削除

backscratcher のセッションを終えると、backscratcher、内側の sshd、SSH のセッション、転送は止まります。一方、VS Code Server、agent host、`copilot-runtime`、ターミナルのシェル、そこで起動したプログラム (Copilot CLI など) は、init の子として残ります。

残ったプロセスは、次の順に終了します。

1. Remote - SSH の再接続の待ち時間 (`remote.SSH.reconnectionGraceTime`、既定は 10800 秒 = 3 時間) が過ぎると、拡張機能ホストが終了し、管理用の接続が破棄されます。
2. その約 5 分後に、サーバー (`ServerLifetime: all consumers inactive, shutting down`) と agent host のサーバーが終了します。ターミナルのシェルと `copilot-runtime` も一緒に終了します。

agent host の supervisor (`code-<COMMIT> ... agent host`) は、このあとも残ります。`cleanup.sh` で止めてください。

待ち時間は、サーバーの起動時に引数 (`--reconnection-grace-time`) で渡されます。設定を変えたあとは、サーバーを止めてから接続し直します。

- **セッションの終了時**: セッションを終える前に `cleanup.sh` を実行します。`start.sh` も、起動時に前のセッションの VS Code Server を止めます。
- **`cleanup.sh` の対象**:
    - コマンド ラインが `$HOME/.vscode-server` で始まるプロセスと、そこから起動したターミナルのシェル (zsh など、bash 以外も含む) のうち、スキルの印があるもの ([普段の接続との見分け](#普段の接続との見分け))。TERM を送り、残ったものに KILL を送ります。
    - 一時ディレクトリ (`TMPDIR`、既定は `/tmp`) の、接続先のユーザーが所有する `code-*` と `vscode-*`。`$HOME/.vscode-server` のプロセスが、印の有無にかかわらず 1 つも残っていないときだけ削除します。
- **`cleanup.sh` の対象外**:
    - 印のないプロセス (普段の Remote - SSH の接続のサーバー)。残る場合は、その数を表示します。
    - ターミナルで起動した `tmux` と `screen` と、その中のシェル。
    - 同じユーザーの別の VS Code (別の HOME の Remote - WSL など) のプロセス。
    - Copilot Chat の拡張機能が Copilot CLI との連携用に作る `/tmp/mcp-<ランダム>/mcp.sock`。名前で、MCP を使うほかのソフトウェアと区別できないため、削除しません。接続を繰り返すと増えるので、必要に応じて利用者が削除してください。
- **削除**:
    - `cleanup.sh --purge` は、`~/.vscode-server` (配置した版、拡張機能、利用者データ) と `~/.local/share/backscratcher-vscode-remote-ssh` (キット、sshd の設定と鍵) も削除します。Copilot CLI と共有する `~/.copilot` は残します。
    - 印のない VS Code Server が動いている場合と、`place.sh` が配置していない版 (ラッパーのない `cli/servers/Stable-*`) がある場合は、`cleanup.sh --purge` は何も削除せずに終了コード 1 で終了し、該当するものを表示します。`start.sh --commit` で Remote - SSH が取得した版も、ラッパーがないためこの扱いになります。
    - 何も削除されなかった場合は、普段の接続で使っていないことを確かめてから、利用者が `~/.vscode-server` を削除してください。その後、`cleanup.sh --purge` をもう一度実行すると、スキルのデータ (キット、sshd の設定と鍵) も削除されます。
    - VS Code を動かすマシンでは、利用者が Host ブロックと `~/.ssh/backscratcher-vscode-NAME_ed25519`、`.pub`、`_known_hosts` を削除してください。

### 普段の接続との見分け

同じ利用者が、このスキルを使わずに、普段の Remote - SSH で同じ接続先へ接続することがあります。  
そのサーバーも同じ `~/.vscode-server` を使うため、スキルのスクリプトは、次の方法で自分のものと見分けます。

- **プロセス**: スキルの sshd は、`SetEnv` でセッションに `BACKSCRATCHER_VSCODE_SKILL=1` を渡します。この変数は、そのセッションから起動した VS Code Server、agent host、ターミナルのシェルに引き継がれ、接続が切れた後も残ります。スクリプトは、`/proc/<PID>/environ` にこの印があるプロセスをスキルのものとして扱います。VS Code Server は接続が切れた後も残るように親プロセスから切り離されるため、親プロセスでは見分けられません。`bash --init-file` 以外の形で起動したターミナルのシェルは、この印に加えて、VS Code がターミナルに設定する `TERM_PROGRAM=vscode` があり、制御端末を持つセッションの先頭であるプロセスとして検出します。
- **版**: `place.sh` が書いたラッパー `~/.vscode-server/code-<COMMIT>` がある版を、スキルが配置した版として扱います。

各スクリプトは、印のないプロセスとラッパーのない版に、次のように対応します。

Table: 印のないプロセスとラッパーのない版への対応

| スクリプト | 印のないプロセス、ラッパーのない版がある場合 |
| --- | --- |
| `start.sh` | 印のないプロセスがあれば、何も止めずに終了コード 1 で終了し、そのプロセスの PID とコマンド ラインを表示する |
| `cleanup.sh` | 印のあるプロセスだけを止め、印のないプロセスは残す |
| `cleanup.sh --purge` | どちらかがあれば、何も削除しない |
| `place.sh --prune` | ラッパーのない版は残す。削除する版から動いているプロセスがあれば、何も削除しない |
| `status.sh` | 印のあるプロセスとないプロセスの数を分けて表示する。ラッパーのない版は、印のあるプロセスが使い、CLI がないか `start.sh --commit` でその版に固定していない場合だけ警告する |

`start.sh` が `VS Code Server started outside this skill is running` で終了した場合は、表示されたプロセスを使っている VS Code のウィンドウ (普段の Remote - SSH の接続) を閉じ、そのサーバーが終了してから、`start.sh` を起動し直します。  
サーバーは、ウィンドウを閉じた後も、再接続の待ち時間のあいだ残ります ([終了と削除](#終了と削除))。  
急ぐ場合は、利用者が、普段の接続で `Remote-SSH: Kill VS Code Server on Host...` を実行するか、表示された PID を止めてください。エージェントが止める場合は、先に利用者に確かめます。  
スキルにはこれらのプロセスを止めるオプションはありません。  
印を付ける前の版のスキルが起動したサーバーも、印がないため同じ扱いになります。

## 検証済みの範囲

表の行に環境を書いていないものは、次の環境で確認しました。

- **接続先**: Podman コンテナー (`--network none`)。Oracle Linux 10.2 / x86_64 / glibc 2.39、OpenSSH 9.9p1。bridge から `podman exec -i` の標準入出力で接続しました。SSH の標準入出力 (`ssh -T`) を経由する接続は、この環境での確認に含みません。
- **接続元**: WSL2 上のエージェントと bridge。
- **VS Code**: Windows の VS Code 1.144.0 (commit `2c33b50b16c472efe58357d1d2a8a5414bc23fbf`) と 1.144.1 (commit `261c84cb1eddf11235f9e2c921425e9663fbe556`)、Remote - SSH 0.128.0、OpenSSH_for_Windows 9.5p2、Windows PowerShell 5.1。

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 事前配置での接続 (オフライン) | 検証済 | 接続先からの取得なしで接続した |
| プロキシ経由での接続 | 検証済 | `SetEnv` でプロキシが渡り、`update.code.visualstudio.com` への接続はなかった |
| 版の固定 | 検証済 | 新しい版を先に配置し、`lru.json` の先頭を新しい版にした状態でも、古い VS Code は自分の版で動いた |
| VS Code の更新 (1.144.0 → 1.144.1) | 検証済 | オフラインとプロキシ経由の両方で確認した |
| 自動更新を止めた VS Code (`update.mode` を `none`) での接続 | 検証済 | Windows 11 の VS Code 1.149.0 (x64) から Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1) へ接続し、配置した版のサーバーで接続できた |
| `update.mode` を `none` にしたとき、すべてのウィンドウを閉じても取得済みの更新が適用されないこと | 検証済 | Windows 11 (ビルド 26300、x64) の VS Code 1.149.0 (ユーザー インストーラー、x64)。更新 (1.150.0) を取得して適用を待つ状態で `update.mode` を `none` にすると、その時点で更新が取り消され、すべてのウィンドウを閉じても、起動し直しても 1.149.0 のままだった。設定を戻した対照では、取得した更新 (1.149.1) が、すべてのウィンドウを閉じたときに適用された |
| `update.mode` を `none` にしたときの取得済みの更新 (macOS、Windows のシステム インストーラー) | 未検証 | なし |
| 古い版の削除 (`--prune`) | 検証済 | 削除後も再接続できた |
| 版の更新の要求 (`POST /upgrade`) での版の固定 | 検証済 | Oracle Linux 9.8 のコンテナー (Podman) で、VS Code CLI 1.149.0 (commit `fd90a6deb021003d28f232fd2199a70348aa3d28`) に固定した agent host の管理用ソケットへ `POST /upgrade` を送った。最新の stable は 1.150.0 (commit `c1c08d4bc39acf595a956a93846b9cd257d466af`)。ネットワークのない構成では、確認が失敗してキャッシュしている 1.149.0 のまま動き、版の固定は保たれ、`status.sh` は終了コード 0 だった。クライアント経由 HTTP プロキシが `update.code.visualstudio.com:443` と `vscode.download.prss.microsoft.com:443` を許可する構成では、1.150.0 を取得して `lru.json` の先頭に置き、約 3 秒後にその版でサーバーを再起動し、`status.sh` は警告して終了コード 1 だった |
| 6 時間ごとの更新の確認での版の固定 | 検証済 | 同じ環境で、agent host の起動から約 6 時間後に、更新の取得先へ問い合わせた。届かない構成では、確認が失敗し、キャッシュしている版が残り、版の固定は保たれ、`status.sh` は終了コード 0 だった。届く構成では、最新の stable を取得して `lru.json` の先頭に置いた。サーバーは止まるまで動き続け、次の起動 (次の接続) で最新の stable が動いた。版の固定は保たれず、`status.sh` は警告して終了コード 1 だった |
| クライアントの要求からの版の更新 (プロトコルの版が合わない場合) | 検証済 | 同じ環境で、スクリプトのクライアントが、agent host の受け付けないプロトコルの版だけを示す `initialize` を送った。agent host はエラー `-32005` を返し、`_meta.vscodeUpgradeMethod` は `_vscodeUpgrade` だった。同じ接続でそれを呼ぶと `POST /upgrade` が送られ、更新の要求 (`POST /upgrade`) の行と同じ結果だった (ネットワークのない構成では版は変わらず、許可した構成では 1.150.0 へ移った)。VS Code 1.142.0 から 1.150.0 まで、受け付けるプロトコルの版の基準は同じ (`1.0.0` と `0.9.0`、互換のための `0.10.0`) のため、リリースされた版どうしでは食い違わない |
| VS Code の画面の通知と「Update Server」(プロトコルの版が合わない場合) | 検証済 | WSL2 の WSLg に表示した Linux 版 VS Code 1.151.0 (x64) の Agents ウィンドウから、Oracle Linux 10 のコンテナー (Podman、OpenSSH 9.9p1) へ接続した。接続先の agent host は、1.151.0 のラッパーの `VSCODE_CLI_INITIAL_AH_VERSION` で 1.134.0 (プロトコルの版 `0.8.0`) に固定した。接続は失敗し、`Client offered protocol versions [1.0.0, 0.10.0, 0.9.0], none of which are compatible with this server's version 0.8.0 (server accepts ^0.8.0).` の通知と「Update Server」「Show Options」のボタンが出た。更新の取得先に届かない構成では、「Update Server」の後に agent host のログに更新の確認の失敗が記録され、1.134.0 のまま動き、画面には `<HOST> is already on the latest version.` と表示され、接続できなかった。クライアント経由 HTTP プロキシで更新の取得先を許可した構成では、`Restarting in 2s...` の後に 1.151.0 のサーバーに移り、接続先の一覧で「Connected」になった |
| 通知の「Show Options」の内容 | 未検証 | なし |
| Remote - SSH 自身による取得 (プロキシ経由・環境変数による版の固定) | 検証済 | プロキシ経由の取得と、環境変数による版の固定を確認 |
| `start.sh --commit` による実機接続 | 検証済 | Windows 11 の VS Code 1.149.0 (x64) から Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1) へ接続。`~/.vscode-server` を退避し、配布物を置かずに `start.sh --commit <COMMIT>` で起動すると、Remote - SSH が接続先でクライアント経由 HTTP プロキシを通して `update.code.visualstudio.com` と `vscode.download.prss.microsoft.com` からサーバーを取得し、接続できた。`status.sh` は取得した版を `unplaced: Stable-<COMMIT> ... (used by this skill, not placed by place.sh)` と表示した。自動試験でも確認 |
| 拡張機能 | 検証済 | Marketplace (プロキシ経由)、VS Code からの中継、VSIX ファイルの 3 つの方法で導入できた |
| 表示言語 | 検証済 | 日本語。画面からの言語パックの更新は自動で登録された。`--install-extension` の場合は登録が必要だった |
| Copilot Chat | 検証済 | プロキシ経由で、チャット、ファイルの読み取り、ターミナルでのコマンド実行が動作した |
| Copilot Chat の Web Fetch | 検証済 | 制限の挙動 (`failed to lookup address information` で失敗すること) を確認 |
| Copilot CLI | 検証済 | 配置、起動、認証、推論、操作、Ctrl-C、リサイズ、Copilot Chat との併用 |
| 「新しい Copilot CLI セッション」による接続先への Copilot CLI の導入 | 検証済 | Windows 11 の VS Code 1.149.0 (x64) から Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1) へ接続。`gh.io:443`、`raw.githubusercontent.com:443`、`release-assets.githubusercontent.com:443` を許可すると導入とセッションの開始が成功し、許可しない場合は導入が `403` で失敗した |
| Windows で `PATH` の先頭に別の `ssh.exe` がある場合の `remote.SSH.path` の指定 | 検証済 | Windows 11 の VS Code 1.149.0 (x64)。`PATH` の先頭に Git for Windows の `ssh.exe` がある状態で `Could not resolve hostname` になり、`remote.SSH.path` に `C:\Windows\System32\OpenSSH\ssh.exe` を指定すると Oracle Linux 9.8 のコンテナーへ接続できた |
| Copilot CLI の Web Fetch | 検証済 | 制限の挙動 (`failed to lookup address information` で失敗し、プロキシへ接続しないこと) を確認 |
| Copilot CLI と VS Code の IDE 連携 (`still waiting on ide` の解消) | 検証済 | Windows 11 の VS Code 1.149.0 (x64) から Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1) へ接続。フォルダーを開いた状態で、統合ターミナルの Copilot CLI の `/ide` が `Connected to Visual Studio Code` と表示した。フォルダーを開いていない場合は `No active IDE workspaces found.` と表示される |
| Remote - SSH の接続 | 検証済 | scp と sftp を使わずに接続した。Remote - SSH のログに scp の記録はなかった |
| sftp と SFTP 方式の scp | 検証済 | `subsystem request failed` で拒否された |
| 従来方式の scp (`scp -O`) | 検証済 | 制限の挙動 (シェルを経由するため拒否できず、送信と受信の両方が成功すること) を確認 |
| 普段の接続との見分け (ssh からの起動とスクリプトの動作) | 検証済 | Oracle Linux 8.10 のコンテナー (OpenSSH 8.0p1、VS Code 1.149.0 の配布物) で、スキルの sshd とシステムの sshd (普段の接続の代わり) の両方から ssh で CLI (`code-<COMMIT> command-shell`)、VS Code Server、シェルを起動して確認。印はスキルの sshd から起動したものにだけ付き、切断後も残る。`start.sh` は何も止めずに終了し、`cleanup.sh` は印のあるものだけを止め、`place.sh --prune` と `cleanup.sh --purge` は普段の接続の版とデータを残す。自動試験 (CI の Oracle Linux 8、9、10 のコンテナー) でも確認 |
| bash 以外のターミナルのシェルの検出 (`cleanup.sh` と `status.sh`) | 検証済 | 自動試験 (CI の Oracle Linux 8、9、10 のコンテナー)。疑似端末で起動した zsh という名前の偽のシェルで、ターミナルのシェルだけを止め、スキルの sshd のログイン シェル、`tmux` の中のシェル、印のないターミナルを残すことを確認 |
| VS Code から開いた zsh と ksh のターミナルの検出 | 検証済 | Windows 11 の VS Code 1.151.1 (x64) から Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1、zsh 5.8、ksh 1.0.6、tmux 3.2a) へ接続。統合ターミナルで開いた zsh と ksh を、`status.sh` がこのスキルのプロセスとして数え、`cleanup.sh` が止めた。統合ターミナルで開いた `tmux` の中の zsh と、VS Code を通さずに開いた zsh は残った |
| 普段の接続との見分け (VS Code からの接続とターミナルのシェルへの引き継ぎ) | 検証済 | Windows 11 の VS Code 1.149.0 (x64) から Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1) へ接続。統合ターミナルの `echo $BACKSCRATCHER_VSCODE_SKILL` が `1`。VS Code Server、agent host、拡張ホスト、ptyHost、`copilot-runtime`、CLI (`command-shell`)、ターミナルの bash の `/proc/<PID>/environ` に印があった |
| `status.sh` の agent host の supervisor の検査 (supervisor がない状態) | 検証済 | Windows 11 の VS Code 1.149.0 (x64) から Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1) へ接続。Copilot Chat のエージェントのセッションと Copilot CLI のセッションのどちらでも、supervisor (`code-<COMMIT> ... agent host`) は起動しなかった (エージェントは agent host の下の `copilot-runtime`、Copilot CLI は ptyHost の下の `copilot` で動いた)。`status.sh` は警告なしで終了コード 0 |
| `status.sh` の agent host の supervisor の検査 (supervisor がある状態) | 検証済 | Windows 11 の VS Code 1.150.0 (x64) の Agents ウィンドウから Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1) へ接続し、接続先に supervisor (`code-<COMMIT> ... agent host`) が起動した。supervisor とその下のプロセスに `BACKSCRATCHER_VSCODE_SKILL=1` があり、`status.sh` は supervisor の行 (`agent host supervisor: code-<COMMIT> (pid ...) runs: <COMMIT>`) を出し、警告なし、終了コード 0 |
| `status.sh` の agent host の supervisor の版のずれの警告 | 検証済 | Oracle Linux 9.8 (x64) のコンテナー (Podman) に 1.150.0 と 1.149.0 を `place.sh` で置き、印を付けた 1.150.0 の CLI の `agent host` を `VSCODE_CLI_INITIAL_AH_VERSION` に 1.149.0 の commit を指定して起動した。WebSocket の接続で 1.149.0 のサーバーが起動し、`status.sh` は supervisor の行と警告 (`agent host of code-<1.150.0> runs Stable-<1.149.0>, not its own commit`) を出し、終了コード 1 だった。VS Code のクライアントは使っていない |
| Agents ウィンドウからの接続 (`PATH` の先頭に別の `ssh` がある場合) | 検証済 | Windows 11 の VS Code 1.150.0 (x64) から Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1) へ接続。`PATH` の先頭に、`HOME` がユーザー プロファイルと違う Git for Windows の `ssh.exe` (OpenSSH 10.6) がある状態で `getaddrinfo ENOTFOUND` になり、その `ssh` の設定ファイルに、鍵と known_hosts を絶対パスで書いた Host ブロックを置くと接続できた |
| Agents ウィンドウからの接続 (macOS の VS Code と、WSL2 以外の Linux の VS Code) | 未検証 | なし |
| `umask 002` の環境での公開鍵認証 | 検証済 | Oracle Linux 8.10 のコンテナー (OpenSSH 8.0p1、`umask 002` のユーザーごとのグループのユーザー、`~/.local` がない状態から) で、手順のとおりにディレクトリを作ってキットを置くと、`~/.local` と `~/.local/share` は `755` になり、スキルの sshd へ公開鍵で接続できた。`~/.local` が `775` のときは、`start.sh` が案内を出して sshd を起動せずに終了し、`chmod go-w` の後は接続できた。自動試験 (CI の Oracle Linux 8、9、10 のコンテナー) でも確認した |
| backscratcher の `transfer_push`、`job_start`、`forward_open` を通した手順の全体 (接続は `ssh` で代替) | 検証済 | Oracle Linux 9.8 (OpenSSH 9.9p1) と Oracle Linux 10.2 (OpenSSH 9.9p1) のコンテナー (`umask 002` のユーザーごとのグループのユーザー。sshd の PAM の `pam_umask` の `usergroups`) に、WSL2 から `ssh -T` を経由する `backscratcher session start` で接続し、`SKILL.md` の手順 1〜5 と 8 をツールだけで実施 (VS Code 1.149.0 の配布物)。`ssh-key.sh` (WSL2) で作った鍵と Host ブロックで、転送したポートのスキルの sshd に `ssh` で接続し、セッションに印 (`BACKSCRATCHER_VSCODE_SKILL=1`) が付くこと、そのセッションから起動した `~/.vscode-server` のプロセスを `status.sh` が「このスキルのプロセス」として数えること、`cleanup.sh` で止まることを確認 |
| 終了後に残るプロセス | 検証済 | セッションの終了後も VS Code Server などが残り、`cleanup.sh` で止まった |
| `cleanup.sh --purge` と再導入 | 検証済 | `--purge` により `~/.vscode-server` とスキルのデータが削除され `~/.copilot` は残ること、および `SKILL.md` の手順による再導入後に接続できることを確認 |
| 待ち時間のあとのサーバーの終了 (`reconnectionGraceTime` 60 秒) | 検証済 | `remote.SSH.reconnectionGraceTime` を 60 秒にして確認 |
| 待ち時間のあとのサーバーの終了 (既定の 3 時間) | 検証済 | Windows 11 の VS Code 1.149.0 (x64) から Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1) へ接続し、`remote.SSH.reconnectionGraceTime` を既定のままにした。ウィンドウを閉じてから 3 時間 10 分の後に、このスキルの VS Code のプロセスと外部のプロセスが 0 件で、`status.sh` が終了コード 0 で終わった |
| `fetch.sh` (WSL) | 検証済 | WSL2 環境で確認 |
| `fetch.sh` (macOS) | 未検証 | macOS 環境での動作 |
| `fetch.ps1` | 検証済 | Windows PowerShell 5.1。結果は `fetch.sh` とバイト単位で一致した |
| `ssh-key.ps1` | 検証済 | Windows PowerShell 5.1。空のパスフレーズの鍵、known_hosts、Host ブロック |
| `ssh-key.sh` (Linux) | 検証済 | WSL2 (Oracle Linux 8.10、OpenSSH 8.0p1) の VS Code 1.150.0 (x64、WSLg で表示) と Remote - SSH 拡張機能 0.128.0 から、Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1) へ、手順 1〜8 で接続。`ssh-key.sh` で作った鍵と known_hosts、表示された Host ブロック (VS Code の `remote.SSH.configFile` で指定した設定ファイルに置いた) で接続し、`sshd` がその鍵で認証したこと、`status.sh` が版の固定を示すこと、`cleanup.sh` で止まることを確認 |
| `ssh-key.sh` (macOS) | 未検証 | 自動試験でのみ確認 |
| arm64 の接続先 | 未検証 | なし |

スクリプトの自動試験 (`tests/scripts.test.sh`、偽の配布物と偽の sshd を使う) は、Oracle Linux 8、9、10 のコンテナーで検証済です。  
CI の `ubuntu-24.04-arm` (arm64) の上のコンテナーでも、同じテストを実行します。  
実行方法は [開発ガイド](development.md#vs-code-remote---ssh-接続スキルの保守) を参照してください。

## 制限

- 内側の sshd はシェルを提供するため、ファイルの転送を完全には防げません。sftp と SFTP 方式の scp は拒否しますが、シェルを経由する従来方式の scp (`scp -O`) や、シェルでのファイルの読み書きは防げません。
- 内側の sshd での操作には、`backscratcher` の制限と操作ログが適用されません。
- 版の固定は、公開されていない環境変数 `VSCODE_CLI_INITIAL_AH_VERSION` に依存します。
- 更新の取得先を許可しているあいだは、更新の要求か、起動から約 6 時間後の更新の確認があると、版の固定は保たれなくなります ([版の固定](#版の固定))。
- 接続先での名前解決を使わないため、接続先で名前を解決する機能 (Web Fetch など) は動作しません。
- VS Code Server は、backscratcher のセッションを終えても、再接続の待ち時間と約 5 分のあいだ残ります。agent host の supervisor は、そのあとも残ります。`cleanup.sh` で止めます。
- VS Code の Agents ウィンドウは、`remote.SSH.path` を使わず、`PATH` で最初に見つかる `ssh` とその設定ファイルで接続先を解決します。
- 接続先は Linux (glibc) だけが対象です。Windows の接続先と musl の環境は対象外です。
- VS Code Server と Remote - SSH の利用には、それぞれのライセンス条項が適用されます。配布物は変更せずに配置します。
