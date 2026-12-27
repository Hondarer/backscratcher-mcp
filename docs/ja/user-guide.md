# backscratcher 利用ガイド

> [!NOTE]
> この文書が正本です。英訳は [../en/user-guide.md](../en/user-guide.md) にあります。内容が一致しない場合は日本語版が優先されます。

`backscratcher` を接続先に配置してエージェントから利用するまでの手順と、用途別の使い方を説明します。  
各ツールの入出力仕様は [ツール リファレンス](tools.md)、起動オプションと制限は [リファレンス](reference.md)、安全な運用設計は [運用ガイド](operations.md) を参照してください。

## 目次

- [仕組み](#仕組み)
- [必要なもの](#必要なもの)
- [実行ファイルの入手](#実行ファイルの入手)
- [接続先への配置](#接続先への配置)
- [SSH の経路の確認](#ssh-の経路の確認)
- [エージェントへの登録](#エージェントへの登録)
- [動作の確認](#動作の確認)
- [使い方](#使い方)
- [トラブルシューティング](#トラブルシューティング)
- [検証済みの範囲](#検証済みの範囲)
- [制限](#制限)

## 仕組み

`backscratcher` は操作対象のマシン (接続先) に配置する MCP サーバーです。  
エージェントを動かすマシン (以下、接続元) では、「SSH で `backscratcher` を起動するコマンド」を MCP の stdio サーバーとしてエージェントに登録します。MCP の stdio 方式は子プロセスの標準入出力で JSON-RPC メッセージを送受信するため、SSH セッションの標準入出力がそのまま通信路になります。

```mermaid
---
title: backscratcher の配置構成
---
flowchart TB
    subgraph client ["接続元"]
        agent["エージェント"]
        ssh0["ssh"]
    end
    subgraph jump ["中継サーバー"]
        ssh1["ssh"]
    end
    subgraph target ["接続先 (Windows / Linux)"]
        bs["backscratcher"]
        os["シェル / OS"]
    end
    agent -->|"stdio (MCP)"| ssh0
    ssh0 -->|"SSH セッション"| ssh1
    ssh1 -->|"SSH セッション (stdio)"| bs
    bs -->|"プロセス起動、ファイル操作"| os
```

Figure: backscratcher の配置構成

中継サーバーを経由する場合も、SSH のポート転送 (`-L`、`-R`、`-D`、`ProxyJump`、`-W`) や SFTP は、この構成では使用しません。中継サーバー上で次の `ssh` を入れ子で起動するため、sshd の `AllowTcpForwarding no` の影響を受けずに接続できます。WSL の Linux へ接続する場合だけは、`ProxyJump` を使う構成を推奨します ([WSL の Linux への接続](#wsl-の-linux-への接続))。

接続元から最初の接続先までの SSH 接続そのものが認証付きの HTTP プロキシを通る環境 (Tera Term のプロキシ設定で接続している環境など) では、`~/.ssh/config` の Host ブロックの `ProxyCommand` に `backscratcher connect` を指定します。手順は [SSH 経路プロキシ](ssh-proxy.md) を参照してください。

SSH で接続先の `backscratcher` を起動する構成には、次の利点があります。

- MCP セッション中は 1 本の SSH 接続を維持するため、多段接続でもツール呼び出しごとの再接続遅延が発生しません。
- Windows と Linux の差異 (シェル、引用符、パス表記) を `backscratcher` が吸収するため、エージェントは同一のツールを同じ引数形式で呼び出せます。
- 出力上限、タイムアウト、操作ログを接続先で一元管理できます。

### bridge を挟む構成

接続元で `backscratcher bridge` を挟むと、接続先との間でファイルやディレクトリを直接転送できます。

```mermaid
---
title: bridge を挟む構成
---
flowchart TB
    subgraph client ["接続元"]
        agent["エージェント"]
        bridge["backscratcher bridge"]
        ssh0["ssh"]
        local["接続元のファイル"]
    end
    subgraph target ["接続先 (Windows / Linux)"]
        bs["backscratcher --mcp"]
    end
    agent -->|"stdio (MCP)"| bridge
    bridge -->|"stdio (MCP)"| ssh0
    ssh0 -->|"SSH セッション (多段可)"| bs
    bridge -->|"transfer_push、transfer_pull"| local
```

Figure: bridge を挟む構成

`bridge` は接続先の `backscratcher` が公開するツールをそのまま中継しつつ、`transfer_push` (接続元から接続先へ) と `transfer_pull` (接続先から接続元へ) を追加します。  
ファイル内容は `bridge` と接続先の `backscratcher` 間で直接転送され、エージェントのコンテキストを経由しないため、大容量ファイルやディレクトリ全体も転送できます。さらに、両端で明示的に有効化すると、同じ SSH セッション上で [クライアント経由 HTTP プロキシ](client-proxy.md)、[ポート転送](port-forward.md)、[接続元を使う名前解決 (remote-dns)](remote-dns.md) も利用できます。  
`bridge` は接続先と同じ実行ファイルのサブコマンドであり、接続元の OS (Linux、Windows、macOS) 向けのバイナリを使用します。

### 接続中だけ動作する

`backscratcher` は MCP セッション (SSH 接続) が続いている間だけ接続先で動作し、接続が切れると、自身が起動したプロセスや開いた待ち受けを可能な限り終了・削除してから終了します。  
常駐プロセスや待ち受けポートを接続先に残さないため、接続先のリソース (プロセス、メモリ、ポート) を占有するのは利用している間だけです。利用していない間に、`backscratcher` を経由して接続先を操作する経路も残りません。

```mermaid
flowchart TD
    Start["MCP 接続開始"] --> Active["接続中: コマンド・ジョブ実行<br/>許可された転送・プロキシを利用"]
    Active --> Detect["切断を検知 / サーバー終了"]
    Detect --> Cleanup["起動したプロセスを可能な限り終了<br/>待ち受け・中継接続を閉じる<br/>プロキシ URL ファイルを削除"]
    Cleanup --> Exit["backscratcher 終了"]
    Exit --> Remain["配置済み実行ファイル・操作ログ<br/>作成・変更したファイルは残る"]
```

Figure: 接続開始から切断時の後片付けまでの流れ

Table: 切断時に片付けるもの

| 切断時に片付けるもの | 内容 |
|---|---|
| コマンドとジョブ | `exec_run`、`exec_sudo`、`job_start` で起動したプロセスを、子孫プロセスを含めて終了する。コマンドが背景で起動して接続中は動き続けていたプロセス (`server &` など) も終了する |
| ポート転送 | 接続先のリモート転送の待ち受け、`bridge` 側のローカル転送と SOCKS5 の待ち受け、および確立中の接続を閉じる |
| クライアント経由 HTTP プロキシ | 接続先のループバックの待ち受けと中継中の接続を閉じ、認証情報を含む URL ファイルを削除する |
| 接続元を使う名前解決 (`remote-dns`) | 接続先の UNIX ドメイン ソケットを閉じ、アダプターを配置したセッション用一時ディレクトリを削除する。`--remote-dns-listen` の DNS サーバーを停止し、`--remote-dns-configure` で変更した OS の名前解決の設定 (Linux の `/etc/resolv.conf`、Windows の NRPT の規則) を元に戻す |

切断を検知する方法、プロセスを終了させる仕組み、および切断後も残ることがあるプロセスについては、[切断時のプロセスの終了](#切断時のプロセスの終了) を参照してください。

切断後に接続先に残るのは、配置した実行ファイル、操作ログ、およびツールで作成・変更したファイルです。

切断後もプロセスやサービスを動かし続ける使い方 (常駐サービスの構築など) は `backscratcher` の対象外です。`svc_control` による既存サービスの起動・停止などの管理操作は対象に含みますが、`backscratcher` から起動した処理をセッションの終了後に残す手段は提供しません。

## 必要なもの

リリース版の `backscratcher` は静的リンクした単一の実行ファイルで、glibc、Node.js、Python などのランタイムは不要です。対応する範囲は、Linux カーネル 3.2 以降 (musl を使う Alpine Linux を含む) と、Windows 10 / Windows Server 2016 以降です。動作を確認した環境と未検証の環境は、[検証済みの範囲](#検証済みの範囲) を参照してください。

Table: 必要なもの

| 場所 | 要件 |
|---|---|
| 接続元 | MCP の stdio サーバーに対応したエージェント (Claude Code、VS Code GitHub Copilot など) と OpenSSH クライアント。`bridge` を使う場合は接続元の OS 用の `backscratcher` (Linux、Windows、macOS 13 以降) |
| 中継サーバー | OpenSSH クライアント・サーバー、および次段へ接続するための認証手段 (鍵など) |
| 接続先 | OpenSSH サーバー、および Windows 10 / Windows Server 2016 以降または Linux カーネル 3.2 以降 (amd64 / arm64) |

> [!NOTE]
> Linux 上で [VS Code Server](vscode-remote-ssh.md) や [code-server](code-server.md) を利用する場合は、`backscratcher` 本体とは別に、それぞれに同梱された Node.js が動作する glibc が必要です。

エージェントが起動する `ssh` は対話的なパスワード入力に応答できないため、各段の SSH 認証は公開鍵や `ssh-agent` 等でパスワード入力なしに通過する必要があります。パスワード認証のサーバーがある場合は、パスワードを `backscratcher ssh-pass` で保存すると `bridge` が `ssh` に渡します ([SSH のパスワードの保存 (ssh-pass)](ssh-password.md) を参照)。

## 実行ファイルの入手

OS とアーキテクチャーごとに、外部依存のない単一バイナリを提供します。

Table: 実行ファイル

| OS とアーキテクチャー | ファイル | 用途 |
|---|---|---|
| Linux (x86_64) | `backscratcher-linux-amd64` | 接続先、接続元 (`bridge`) |
| Linux (aarch64) | `backscratcher-linux-arm64` | 接続先、接続元 (`bridge`) |
| Windows (x64) | `backscratcher-windows-amd64.exe` | 接続先、接続元 (`bridge`) |
| Windows (ARM64) | `backscratcher-windows-arm64.exe` | 接続先、接続元 (`bridge`) |
| macOS (Intel) | `backscratcher-darwin-amd64` | 接続元 (`bridge`) |
| macOS (Apple シリコン) | `backscratcher-darwin-arm64` | 接続元 (`bridge`) |

同一のバイナリが、接続先では `--mcp` で MCP サーバーとして、接続元では `bridge` サブコマンドで中継プロセスとして動作します。macOS は接続先には対応していません。スキル backscratcher-connect の `detect.sh` は、macOS の接続先をエラーにします。  
ソースからビルドする場合は Go 1.26 以降で次を実行すると、`dist/` に 6 種類のバイナリが生成されます (詳細は [開発ガイド](development.md) を参照)。

```bash
make dist
```

## 接続先への配置

`.agents/skills/backscratcher-connect` スキルの `scripts/deploy.sh` を使うと、SSH 経由の配置を自動で行えます。スクリプトを使わない場合は、[SSH だけで送る](#ssh-だけで送る) の手順で配置してください。  
稼働中のコンテナー内に配置する場合は、[コンテナーへの接続](container.md) を参照してください。

### スクリプトで配置する

スキルのディレクトリ (`.agents/skills/backscratcher-connect`) で、`detect.sh` を実行して接続先の種類を調べ、1 行目に表示された種類 (`linux-amd64` など) を `deploy.sh` に渡してください。`deploy.sh` は、スキルの `bin/` にある実行ファイルを送ります。

```bash
scripts/detect.sh hop1,target
scripts/deploy.sh hop1,target linux-amd64
```

`deploy.sh` は、[配置する場所](#配置する場所) の優先順で配置、権限確認、SHA-256 照合、起動確認を自動実行します。`ssh` のオプションとして解釈されるのを防ぐため、経路 (`hop1,target` など) の各要素は先頭を `-` にできません。glibc の Linux 接続先では、[接続元を使う名前解決](remote-dns.md) 用のアダプターも同じディレクトリに配置します。

Linux の接続先への配置が成功する場合、`deploy.sh` が実行する遠隔コマンドは次の 3 回です (同じバイナリがすでにある場合は転送を省きます)。`detect.sh` と `probe.sh` を合わせると、初回の配置は 5 回、すでに同じバイナリがある場合は 4 回です。

1. **準備**: ユーザー ID、候補ごとの親ディレクトリの検査と空き容量、既存ファイルの SHA-256、glibc の動的ローダーの有無を確認します。
2. **転送**: 送る必要があるファイルだけを 1 つの標準入力で送り、各ファイルを `.new` に書いて SHA-256 を照合してから置き換えます。
3. **確認**: `--version` の実行とアダプターの読み込みを確認します。

### 配置する場所

接続先のシステム領域を変更しないよう、接続ユーザーが所有するパスへ次の優先順で配置することを推奨します。

Table: 配置する場所

| 接続先 | 1. 一時ディレクトリ (推奨) | 2. ホーム ディレクトリ |
|---|---|---|
| Linux | `/tmp/backscratcher-<uid>/backscratcher` | `.local/bin/backscratcher` (ホームからの相対パス) |
| Windows | `%TEMP%/backscratcher/backscratcher.exe` | `%LOCALAPPDATA%/Programs/backscratcher/backscratcher.exe` |

`<uid>` は接続先ユーザーの UID (`id -u`) です。以降の説明では `/tmp/backscratcher-1000/backscratcher` と、`%TEMP%` が `C:/Users/alice/AppData/Local/Temp` の場合の `C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe` を例にします。

#### 場所の選び方

- `/tmp` が `noexec` マウントされている場合や、Windows の実行制限 (AppLocker など) で一時ディレクトリから起動できない場合は、2 番目のホーム ディレクトリ配下に配置してください (`deploy.sh` は、1 番目の場所で起動できないと、自動で 2 番目を試します)。
- `/tmp` と `%TEMP%` の内容は再起動や定期削除で消去されることがあります。消去された場合は同じパスへ再配置してください (エージェントへの登録設定はそのまま使用できます)。
- `deploy.sh`、`status.sh`、`uninstall.sh` に `--persistent` を付けると、2 番目の場所だけを使い、1 番目は試しません。繰り返し使う接続先や、再起動後も使う接続先で使ってください。既定の 2 か所以外を使う場合は、`REMOTE_PATH` (`deploy.sh` では 3 番目の引数) にパスを指定してください。`REMOTE_PATH` を指定した場合、`--persistent` は意味を持ちません。
- `/opt` などのシステム領域は、管理者が専用ユーザーを用意して運用する場合に使用します ([運用ガイド](operations.md))。
- SSH の各段と接続先のシェルでコマンド ラインが再解釈されるため、配置先のパスには、英数字と `.`、`_`、`/`、`:`、`~`、`+`、`@`、`-` (Windows の接続先では `\` も) だけを使い、先頭を `-` にしないでください。

#### Linux の接続先での注意

- 手動で配置する場合は、ほかのユーザーによるバイナリの差し替えを防ぐため、`/tmp/backscratcher-<uid>` を、自身の所有かつ権限 `700` で作成してください (`deploy.sh` は自動で行います)。
- `/tmp` の配置先が消去されている間は、接続先のほかのユーザーが同名ディレクトリを作成して偽の実行ファイルを配置できるため、信頼できないユーザーがログインする環境では 2 番目の `.local/bin/backscratcher` を使用してください。
- `.local/bin/backscratcher` は、sshd がホーム ディレクトリを作業ディレクトリとしてコマンドを起動するため相対パスのまま使用できます (`~` は接続元のシェルに展開されるため使用しないでください)。

#### Windows の接続先での注意

- `%TEMP%` や `%LOCALAPPDATA%` に空白が含まれる場合 (ユーザー名に空白がある場合など) は、スクリプトが同じ PowerShell の呼び出しの中で 8.3 形式の短い名前 (例: `C:/Users/TESTUS~1/AppData/Local/Temp`) に変換して使います。表示する配置先と MCP の登録に使うパスは、この短い名前の形です。
- 短い名前がない場合 (ボリュームで 8.3 形式の名前が無効の場合) は、スクリプトはその場所を候補から除外し、除外したことを標準エラーに出力します。両方を除外した場合は、空白を含まないパスを `REMOTE_PATH` に指定するよう求めて終了します。

#### deploy.sh が配置しない場合

`deploy.sh` は、[場所の選び方](#場所の選び方) に示した文字以外を含むパスと、先頭が `-` のパスには配置しません。Linux の接続先では、配置先の親ディレクトリが次のどれかに当たる場合も配置しません。

- シンボリック リンクである。
- 所有者が本人でも `root` でもない。
- ほかのユーザーが書き込める。

グループが書き込めるディレクトリは、グループが本人の主グループで、その名前がユーザー名と同じ (RHEL 系のユーザーごとのグループ) 場合だけ使います。Oracle Linux 8 では、`/etc/profile` がユーザーごとのグループのユーザーに `umask 002` を設定するため、ユーザーが作った `~/.local/bin` は `775` になります。

### SSH だけで送る

SFTP やポート転送が使えない環境でも、SSH セッションの標準入力経由でバイナリを転送できます。転送後は必ず SHA-256 ハッシュを接続元のファイルと照合してください。

#### Linux の接続先 (直接接続)

```bash
ssh target id -u
ssh target 'mkdir -m 700 /tmp/backscratcher-1000 && cat > /tmp/backscratcher-1000/backscratcher && chmod 755 /tmp/backscratcher-1000/backscratcher' \
    < dist/backscratcher-linux-amd64
ssh target sha256sum /tmp/backscratcher-1000/backscratcher
sha256sum dist/backscratcher-linux-amd64
```

`mkdir -m 700` はディレクトリがすでに存在すると失敗します。再配置する際は、`ls -ld /tmp/backscratcher-1000` で所有者が自分自身かつ権限が `drwx------` であることを確認したうえで、`mkdir` を除いて転送してください。

#### Linux の接続先 (中継サーバー経由)

```bash
ssh hop1 "ssh target 'mkdir -m 700 /tmp/backscratcher-1000 && cat > /tmp/backscratcher-1000/backscratcher && chmod 755 /tmp/backscratcher-1000/backscratcher'" \
    < dist/backscratcher-linux-amd64
ssh hop1 "ssh target sha256sum /tmp/backscratcher-1000/backscratcher"
```

外側の `"..."` は接続元のシェル、内側の `'...'` は中継サーバーのシェルで解釈されます。リダイレクト (`>`) が接続先で解釈されるよう内側の引用符内に記述してください。

#### Windows の接続先

sshd の既定シェルが `cmd` の場合の手順です。既定シェルが PowerShell の場合は、`deploy.sh` を使ってください。

```bash
ssh target "echo %TEMP%"
recv=$(cat <<'EOF'
powershell -NoProfile -NonInteractive -Command "$ErrorActionPreference='Stop'; $p='C:\Users\alice\AppData\Local\Temp\backscratcher\backscratcher.exe'; New-Item -ItemType Directory -Force (Split-Path $p) | Out-Null; $o=[IO.File]::Create($p); $s=[Console]::OpenStandardInput(); $h=$s.GetType().GetField('_handle', [Reflection.BindingFlags]'NonPublic,Instance').GetValue($s); try { $i=New-Object IO.FileStream($h, [IO.FileAccess]::Read, 65536, $true) } catch { $i=$s }; try { $i.CopyTo($o) } finally { $o.Close() }; (Get-FileHash $p).Hash"
EOF
)
ssh target "$recv" < dist/backscratcher-windows-amd64.exe
sha256sum dist/backscratcher-windows-amd64.exe
```

接続先の Windows PowerShell 5.1 が標準入力をそのままファイルへ書き込み、最後に SHA-256 を表示します。`$p` を配置先のパスに置き換えてください。ヒアドキュメントで変数 `recv` に入れているのは、コマンドに含まれる `'` と `$` を接続元のシェルに解釈させないためです。ハッシュが表示されない場合は、sshd の既定シェル設定 (レジストリ キー `HKLM\SOFTWARE\OpenSSH` の `DefaultShell`) が `cmd` であることを確認してください。

Windows の OpenSSH (Win32-OpenSSH) は、コマンドの標準入力に非同期 I/O 用のパイプ (`FILE_FLAG_OVERLAPPED` 付き) を渡します。このパイプを同期的に読むと (たとえば `[Console]::OpenStandardInput()` からの単純な `CopyTo` や、ほかの .NET Framework プログラム)、約 128 KiB で読み取りが止まります。上の手順は同じハンドルを非同期の `FileStream` として開き直して読むため停止せず、同期 I/O 用のハンドルで開けない場合は通常の読み取りに戻ります。

`deploy.sh` と `detect.sh` は、Windows の接続先へのコマンドを PowerShell のスクリプトとして組み立て、UTF-16LE の Base64 にして `powershell -NoProfile -NonInteractive -EncodedCommand <BASE64>` の 1 行で送ります。引用符、`%`、`$` を含まないため、sshd の既定シェル (`DefaultShell`) が `cmd` でも PowerShell でも同じ意味になります。`detect.sh` は Windows の接続先の 2 行目に既定シェル (`shell=cmd` または `shell=powershell`。後者は Windows PowerShell と PowerShell 7 (`pwsh`) の両方を表します) を表示します。

### 更新する

新しい版へは、`deploy.sh` を再び実行して入れ替えられます。`deploy.sh` による入れ替えと `uninstall.sh` による削除は SSH のコマンドで行うため、既定の読み取り専用の接続先でも使えます。

一度 `backscratcher` を配置した後は、新しい版を `fs_write` または `transfer_push` で転送し、`exec_run` で置き換えることもできます。`fs_write` では `content_encoding: base64` を指定し、先頭を `offset` なしの `mode: "overwrite"`、続きを `mode: "append"` で書き、置き換える前に `fs_manifest` で SHA-256 を照合してください。この手順は MCP のツールを使うため、接続先を `--allow-write` 付きで起動している場合だけ使えます。

Windows では実行中の `backscratcher.exe` を上書きできません。`deploy.sh` で入れ替える場合は、エージェントの接続を閉じてから実行してください。MCP のツールで更新する場合は、別名で転送し、次回接続前にリネームしてください。

### 取り除く

`.agents/skills/backscratcher-connect/scripts/uninstall.sh [--purge] [--persistent] ROUTE [REMOTE_PATH]` が、`deploy.sh` が配置したものを削除します。`REMOTE_PATH` を省くと、`deploy.sh` の既定の 2 か所を対象にします。`--persistent` を付けると、2 番目の場所だけを対象にします。

```bash
scripts/uninstall.sh hop1,target
scripts/uninstall.sh --purge hop1,target /opt/backscratcher/backscratcher
```

- 既定で削除するのは、実行ファイル、`.new` の残り、名前解決のアダプター (`libbackscratcher_dns.so` と `.new`、Linux のみ) です。これらの置き場のディレクトリは、空で、名前が `backscratcher` で始まる場合だけ削除します (`~/.local/bin` は残ります)。
- `--purge` を付けると、利用者のデータも削除します。操作ログ (Linux は `${XDG_STATE_HOME:-~/.local/state}/backscratcher/audit*.log`、Windows は `%LOCALAPPDATA%\backscratcher\audit*.log`) と、`backscratcher session` のセッションの状態 (`sessions` ディレクトリ) です。
- `--log-file` で別の場所に出力した操作ログは削除しません。
- `REMOTE_PATH` の実行ファイルは、名前が `backscratcher` で始まるか、`--version` が `backscratcher <版>` を出力する場合だけ削除します。それ以外は `kept` と表示して残します。
- 削除した項目を `removed:`、失敗した項目を `failed:` の行で表示します。失敗があれば終了コードは 1 です。何も見つからない場合は `nothing to remove` と表示し、終了コードは 0 です。
- Windows で実行中の `backscratcher.exe` は削除できません (`failed:`)。接続を閉じてから、`uninstall.sh` を実行し直してください。
- エージェントの登録は、エージェント側で削除してください (Claude Code は `claude mcp remove <名前>`)。

### 接続先の確認

配置後、SSH 経由で起動できることを確認してください。

```bash
ssh -T target /tmp/backscratcher-1000/backscratcher --version
ssh -T target C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe --version
```

`backscratcher <版>` と出力されれば配置完了です。

`scripts/status.sh [--persistent] ROUTE [REMOTE_PATH]` は、接続元の bridge の版、スキルの `bin/VERSION`、接続先の実行ファイルが `--version` で報告する版を並べて表示し、最終行に `status: consistent` または `status: differs: <違い>` を表示します。版が同じでも接続先の SHA-256 が `bin/` の実行ファイルと異なる場合は違いとして示します。接続先に配置がない場合や実行できない場合の終了コードは 1 で、接続先は変更しません。

接続元の bridge には、環境変数 `BACKSCRATCHER_BRIDGE` の実行ファイルを使い、設定がなければ `PATH` 上の `backscratcher` を使います。`--persistent` を付けると、2 番目の既定の場所だけを調べます。

`deploy.sh` の最終行の版も、`bin/VERSION` ではなく接続先の実行ファイルが報告した値です。`bin/VERSION` と異なる場合は、標準エラーに `version differs` 行を出力します。

#### probe.sh でのオプションの受け渡し

`probe.sh` は、英数字と `_@%+=:,./-` だけからなるオプションをそのまま渡します。空白、引用符、`$`、`\` などの文字を含むオプションや空のオプションは、その位置で `--args-b64 STRING` に置き換え、連続するものは 1 つの `--args-b64` にまとめます ([オプションを Base64 で渡す (--args-b64)](reference.md#オプションを-base64-で渡す---args-b64))。たとえば `--tools all --init-command 'call a b'` は `--tools all --init-command --args-b64 <"call a b" の 1 要素>` になり、接続先と中継のログイン シェルの種類によらず同じ値として届きます。

- `STRING` は、接続元の `backscratcher` (環境変数 `BACKSCRATCHER_BRIDGE` の実行ファイル、なければ `PATH` 上の `backscratcher`) の `args encode` で生成します。
- 置き換えが必要なオプションがあるのに接続元の `backscratcher` が見つからない場合は、`NG:` で始まるエラーを出力し、終了コード 1 で終了します。置き換えが不要な場合は接続元の `backscratcher` を使用しません。
- 環境変数 `BACKSCRATCHER_PROBE_QUOTE` を空でない値で設定した場合は、値は `--args-b64` で渡すため不要である旨のエラーを出力し、終了コード 2 で終了します。
- 環境変数 `BACKSCRATCHER_PROBE_INFO=1` を設定すると、`tools/list` に続けて `sys_get_info` を呼び出し、`sys_get_info:` 行の次の行に応答を表示します。オプションの値が意図どおりに届いたかを確認できます。

## SSH の経路の確認

### 疑似端末を割り当てない

SSH の各段には `-T` を指定し、疑似端末を割り当てないでください (`~/.ssh/config` で `RequestTTY` を `yes` や `force` にしている場合も同様です)。疑似端末が割り当てられると、改行変換やエコー バックによって JSON-RPC 通信が破損します。

### 接続先のシェルが余計な出力をしない

sshd は接続先ユーザーのログイン シェル経由でコマンドを起動します。シェルの初期化ファイル (`.bashrc`、`.profile` など) が非対話実行時にも標準出力へ文字列を出力すると、JSON-RPC 通信が破損します。次のコマンドで何も出力されないことを確認してください。

```bash
ssh -T target true | od -c | head
ssh -T hop1 ssh -T target true | od -c | head
```

何か出力される場合は、非対話実行時に出力しないよう初期化ファイルを修正してください。bash では `.bashrc` の先頭に次の行を記述します。

```bash
case $- in *i*) ;; *) return;; esac
```

### Windows の接続元の ssh と設定ファイル

接続元が Windows の場合、2 つの `ssh` が別の設定ファイルを読むことがあります。

- スキルのスクリプト (`remote.sh` など) は Git for Windows の `sh` で動き、そこから起動する `ssh` は Git for Windows の OpenSSH です。この `ssh` は `$HOME/.ssh/config` と `$HOME/.ssh/known_hosts` を読みます。`HOME` は、環境変数や Git for Windows の設定によって、Windows のユーザー プロファイル (`%USERPROFILE%`) と違うフォルダーになる場合があります。
- エージェントが起動する登録コマンドの `ssh` は、`PATH` で最初に見つかる `ssh` で、ふつうは Windows の OpenSSH (`C:\Windows\System32\OpenSSH\ssh.exe`) です。この `ssh` は `%USERPROFILE%\.ssh\config` と `%USERPROFILE%\.ssh\known_hosts` を読みます。

2 つが別のファイルを読むと、同じ Host 名でも接続先、ユーザー、鍵、ProxyJump が変わります。スクリプトの確認は通るのに登録した接続が失敗する (またはその逆の) 原因になります。2 つの `ssh` の版が違うと、片方だけが知る設定項目 (OpenSSH 10 の `WarnWeakCrypto` など) で、もう片方が `Bad configuration option` で止まることもあります。

確かめるには、Git for Windows の `sh` と、コマンド プロンプトか PowerShell の両方で、使われる `ssh` と、その `ssh` が Host 名から決定した設定を表示してください。

```bash
# Git for Windows の sh
command -v ssh; echo "$HOME"
ssh -G target | grep -E '^(hostname|user|port|proxyjump|proxycommand|identityfile|userknownhostsfile) '
```

```powershell
# コマンド プロンプトか PowerShell
where.exe ssh
ssh -G target | Select-String '^(hostname|user|port|proxyjump|proxycommand|identityfile|userknownhostsfile) '
```

`hostname`、`user`、`port`、`proxyjump`、`proxycommand`、`identityfile`、`userknownhostsfile` の行が違う場合は、次のどちらかでそろえてください。

- Git for Windows の `HOME` をユーザー プロファイルにします (環境変数 `HOME` を `%USERPROFILE%` にします)。
- Host の設定と known_hosts を、両方のファイルにそろえます。

片方の版だけが知る設定項目は、ファイルの先頭 (最初の `Host` より前) に `IgnoreUnknown <項目名>` を書くと、もう片方は読み飛ばします。OpenSSH は、接続先に一致しない `Host` の設定の項目も確かめるため、`IgnoreUnknown` を `Host` の設定の中に書くと、ほかの接続先への接続 (ProxyJump の次の段を含む) で `Bad configuration option` になります。

### 中継サーバーの認証

入れ子接続では中継サーバー上の `ssh` が次段へ接続するため、各中継サーバーに次段への認証鍵を配置するか、各段に `-A` を指定して接続元の `ssh-agent` を転送してください (`-A` を使う場合は各中継サーバーの `sshd_config` で `AllowAgentForwarding yes` が必要です)。1 段目のサーバーがパスワード認証で、2 段目へは 1 段目のサーバー上の鍵で入る構成も、[SSH のパスワードの保存 (ssh-pass)](ssh-password.md) の構成 B で使えます。

### 接続用のスクリプト

多段接続や起動オプションが長い場合は、接続元に接続用ラッパー スクリプトを作成してエージェントに登録すると管理しやすくなります。

```bash
#!/bin/sh
# hop1 経由で target の backscratcher に接続する
exec ssh -T -o BatchMode=yes -o ServerAliveInterval=30 hop1 \
    ssh -T -o BatchMode=yes -o ServerAliveInterval=30 target \
    /tmp/backscratcher-1000/backscratcher --mcp
```

CodeBlock: `~/bin/backscratcher-target` (Linux / macOS の接続元)

```bat
@echo off
rem hop1 経由で target の backscratcher に接続する
ssh -T -o BatchMode=yes -o ServerAliveInterval=30 hop1 ssh -T -o BatchMode=yes -o ServerAliveInterval=30 target C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe --mcp
```

CodeBlock: `C:\Users\me\bin\backscratcher-target.cmd` (Windows の接続元)

`BatchMode=yes` は認証失敗時にパスワード入力待ちで停止せず即座にエラー終了させ、`ServerAliveInterval` は無通信時の経路切断を防ぎます。

`backscratcher` の起動オプションは `--mcp` の後ろに続けて指定してください。

```text
/tmp/backscratcher-1000/backscratcher --mcp --max-output 131072 --timeout 2m
C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe --mcp --windows-shell cmd
```

## エージェントへの登録

組織のポリシーなどで MCP サーバーを登録できないエージェントは、シェルのコマンドで同じツールを使えます。[MCP を登録できないエージェントからの CLI での利用](cli-without-mcp.md) を参照してください。

コンテナー内の `backscratcher` を登録するコマンドについては、[コンテナーへの接続](container.md#登録コマンド) を参照してください。

`backscratcher register` は、このセクションの登録のコマンドや設定を、実行せずに表示します。長い経路は、[接続先のプロファイル](client.md#接続先のプロファイル-profile) に書いて `--profile` で指定できます。

```bash
backscratcher register --agent claude --name backscratcher --bridge ~/.local/bin/backscratcher -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
backscratcher register --agent vscode --name backscratcher --profile target1
```

`--agent` は `claude`、`codex`、`copilot`、`vscode`、`agy`、`json` です ([登録コマンドの生成](client.md#登録コマンドの生成-register))。

### Claude Code

#### bridge を挟む場合 (推奨)

```bash
claude mcp add backscratcher -- ~/.local/bin/backscratcher bridge -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
```

#### bridge を挟まない場合

```bash
claude mcp add backscratcher -- ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
```

`~/.local/bin/backscratcher` は接続元の OS 用の実行ファイル (例: macOS Apple シリコンなら `backscratcher-darwin-arm64`) の配置パスです。  
制限オプション ([運用ガイド](operations.md#制限のオプション)) は接続先の `--mcp` の後ろに、接続元の転送許可パス制限は `bridge` の後ろに `--transfer-allow-path DIR` として指定してください。

#### 接続用スクリプトを使う場合

```bash
claude mcp add backscratcher -- ~/bin/backscratcher-target
```

`--scope project` を付けるとプロジェクトの `.mcp.json` に保存され、チーム内で共有できます。複数の接続先を扱う場合は `backscratcher-web01`、`backscratcher-db01` のように別名で登録してください。

Claude Code で読み取り専用ツールのみを自動許可する場合は、`.claude/settings.json` に次を設定してください。

```json
{
  "permissions": {
    "allow": [
      "mcp__backscratcher__help_get",
      "mcp__backscratcher__sys_get_info",
      "mcp__backscratcher__proc_list",
      "mcp__backscratcher__disk_list",
      "mcp__backscratcher__svc_list",
      "mcp__backscratcher__svc_status",
      "mcp__backscratcher__log_query",
      "mcp__backscratcher__net_check",
      "mcp__backscratcher__net_list_listeners",
      "mcp__backscratcher__net_list_interfaces",
      "mcp__backscratcher__fs_list",
      "mcp__backscratcher__fs_stat",
      "mcp__backscratcher__fs_read",
      "mcp__backscratcher__search_grep",
      "mcp__backscratcher__search_find",
      "mcp__backscratcher__fs_manifest",
      "mcp__backscratcher__job_read",
      "mcp__backscratcher__job_list"
    ]
  }
}
```

CodeBlock: `.claude/settings.json`

### VS Code

```json
{
  "servers": {
    "backscratcher": {
      "type": "stdio",
      "command": "C:/Users/alice/AppData/Local/Programs/backscratcher/backscratcher.exe",
      "args": ["bridge", "--", "ssh", "-T", "hop1", "ssh", "-T", "target", "C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe", "--mcp"]
    }
  }
}
```

CodeBlock: `.vscode/mcp.json`

`bridge` を挟まない場合は `command` を `"ssh"`、`args` を `["-T", "hop1", "ssh", "-T", "target", "C:/Users/alice/AppData/Local/Temp/backscratcher/backscratcher.exe", "--mcp"]` にしてください。接続用スクリプトを使う場合は `command` にスクリプトのパスを指定し、`args` を空にしてください。

### そのほかのエージェント

MCP の stdio サーバーに対応する任意のエージェントで同様に利用できます。`backscratcher bridge -- ssh ... backscratcher --mcp` (または `ssh ... backscratcher --mcp`) を起動コマンドとして登録してください。

## 動作の確認

### エージェントを使わずに確かめる

初期化リクエストを 1 行送り、JSON-RPC 応答が返ることを確認してください。`--finish-on-eof` を付けると、標準入力が閉じても応答を書いてから終了します。付けない場合は、標準入力の終端を SSH の切断として扱い、応答せずに終了コード 1 で終了します。

```bash
printf '%s\n' '{"jsonrpc":"2.0","id":1,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"check","version":"0"}}}' \
    | ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp --finish-on-eof
```

`{"jsonrpc":"2.0","id":1,"result":{...,"serverInfo":{"name":"backscratcher",...}}}` が 1 行返れば正常です。この行より前に別の文字列が出力される場合は、[接続先のシェルが余計な出力をしない](#接続先のシェルが余計な出力をしない) を確認してください。

[MCP Inspector](https://github.com/modelcontextprotocol/inspector) を使うと、ブラウザー画面から各ツールを対話的に試行できます。

```bash
npx @modelcontextprotocol/inspector ssh -T hop1 ssh -T target /tmp/backscratcher-1000/backscratcher --mcp
```

### エージェントから確かめる

エージェントに「backscratcher の sys_get_info を呼び出して、接続先の OS とホスト名を教えて」と指示し、接続先のホスト名が返ることを確認してください。

## 用途別の接続プロファイル

ホスト名 `target` と `/path/to/backscratcher` を実際の値に置き換えます。保存先と権限は [プロファイルの説明](client.md) を参照してください。`command` は `--mcp` まで、接続先の引数は `target` に書きます。

### 閲覧と検索

転送に必要な `fs_manifest` を公開しないため、bridge に `--no-transfer` を指定します。

```json
{
  "command": ["ssh", "-T", "target", "/path/to/backscratcher", "--mcp"],
  "bridge": ["--no-transfer"],
  "target": ["--tools", "fs_read,search_grep,fs_list,search_find,fs_stat"]
}
```

### 開発 (編集とコマンド実行)

```json
{
  "command": ["ssh", "-T", "target", "/path/to/backscratcher", "--mcp"],
  "target": ["--allow-write", "--tools", "files,search,exec_run,job_start,job_read,job_list,job_write,job_stop"]
}
```

開発用はファイルの変更・削除と接続ユーザーの権限での実行を許します。ツールの選択は起動したプログラムの動作を制限しません。`help_get`、`sys_get_info`、`batch_call` は常に公開されます。ほかの公開名は OS と設定で変わり、bridge は転送などのツールを追加します。`backscratcher tools` で確認してください。

## 使い方

エージェントは初期化応答の案内 (`instructions`)、各ツールの説明、`help_get` ツールを参照して自律的にツールを選択するため、利用者がツールの使い方を指示する必要はありません。

### エージェントへの案内

`backscratcher` は MCP のプロトコル情報だけで使い方を把握できるよう、次の情報をエージェントへ提供します。

- 初期化応答の `instructions`: 接続先のホスト名、OS、既定シェル、文字コード、出力上限、ツールの選択方法、および適用中のポリシー制限。
- ツールと引数の説明 (`description`): 各ツールの役割、使い分け、分割読み取りの継続方法。
- `help_get` ツールとリソース: トピック別 (`files`、`edit`、`search`、`jobs`、`network`、`admin`、`transfer`、`policy` など) の手順、引数例、Windows 固有の注意点。同一内容を MCP リソース `backscratcher://help/<topic>` としても公開します。

この案内には、ビルド ツールが見つからない場合の進め方も含まれます。エージェントは `sys_get_info` の `session_env` を確認し、初期化済み (起動時の初期化を含む) なら同じスクリプトを提案し直しません。`state` が `failed` なら失敗の理由を利用者に示します。未初期化でセットアップが必要な場合は、どのスクリプトを使うか利用者に尋ねてから `env_init` を提案します。スクリプトのパスは推測しません。

エージェントが適切なツールを選択できない場合は、「backscratcher の help を読んでから作業して」と指示してください (Claude Code では `@` でリソースを会話に添付することも可能です)。

### 調査する

Table: 調査の例

| 指示の例 | 主に使用されるツール |
|---|---|
| 接続先の OS、ディスク空き容量、稼働中サービスを調べて | `sys_get_info`、`disk_list`、`svc_list` |
| nginx が直近 1 時間に出力した警告ログを表示して | `log_query` (`unit`、`since`、`priority`) |
| 接続先の `localhost:8080/health` にアクセスして | `net_request_http` |
| DB サーバーのポート 5432 への疎通と TLS 証明書の有効期限を確認して | `net_check` (`tls`) |
| ポート 8080 を待ち受けているプロセスを特定して | `net_list_listeners` |
| `/var/log/app` 内で本日の ERROR を含む行を探して | `search_find` (`sort: mtime`)、`search_grep` |
| `nginx.conf` の `server` ブロックを読んで説明して | `search_grep` (`context`)、`fs_read` |
| リポジトリ内で `connect(` を呼び出している C ファイル数を数えて | `search_grep` (`literal`、`output_mode: count`) |
| 稼働中の Java プロセス数を確認して | `proc_list` |

大きなファイルは `fs_read` の `line_start` と `max_lines` で必要な行範囲だけを読み取ります。「ログの末尾 200 行を読んで」のように範囲を指定すると効率的です。

### 接続元に用意しておくと効果的な情報と資材

`backscratcher` 自体は接続先の OS やツール仕様を案内しますが、接続経路や接続先固有の構成・資材を接続元のワークスペースに整理・用意しておくと、接続準備や往復の探索を減らしてより的確に導入・調査・操作できます。

- **SSH 接続経路・ネットワーク構成・認証方法**: `backscratcher` の配置・登録 (`backscratcher-connect` スキルを使う場合を含む) や接続先からさらに別ホスト・コンテナーへ入る際には、接続経路をエージェントに伝える必要があります。次の項目を事前に整理しておくと、導入から調査まで円滑に進められます。パスワードなどの秘密の値は記載しないでください。
    - 中継サーバーの段数とホスト名
    - コンテナー名とランタイム (`podman` / `docker` / `kubectl`)
    - 各段の認証方式 (`~/.ssh/config` の Host 名や鍵ファイルのパス、`sudo` の要否など)
    - 接続先のネットワーク構成 (外部通信・DNS の有無、クライアント経由プロキシやポート転送の要否)
- **ファイル システムの構成**: アプリケーションの配置先、設定ファイルやログのパス、systemd ユニット名や Windows サービス名などを接続元の指示書 (`AGENTS.md`、`CLAUDE.md` など) に記載しておくと、ディレクトリ探索を省いて直接対象を読み取れます ([制限のオプション](operations.md#制限のオプション) の `--allow-path` や `--allow-read-path` でアクセス範囲を限定している環境では特に有効です)。
- **接続先に用意された調査用コマンド**: 接続先固有の診断コマンド、運用スクリプト、管理 CLI のパスと使い方を接続元に明記しておくと、エージェントが汎用コマンドを組み合わせる代わりに定型の調査手順をそのまま実行できます (`--allow-command` で許可した専用コマンドだけを使わせる運用とも組み合わせられます)。また、接続元で管理している調査用スクリプトやツールを `transfer_push` で接続先の一時ディレクトリへ送り込んで実行することもできます。
- **調査のためのソース コード**: 接続先にビルド済みバイナリのみが配置されている場合でも、接続元に該当する版のソース コードを置いておけば、接続先で取得したログやスタック トレースをそのソース コードと照合して原因を特定できます。

接続先にもソース ツリーや設定ファイル一式が存在する場合は、`fs_manifest` で SHA-256 ハッシュを比較し、接続元と差分のあるファイルだけを読み取れます。

```text
接続先の /srv/app/src の fs_manifest を取得して接続元の ./src の SHA-256 と比較し、
異なるファイルだけを fs_read で読んで差分を説明して。
```

`fs_manifest` のパス区切りは常に `/` に正規化されるため、Windows の接続先とも同じ形式で比較できます。

### 変更する

接続先を変更するツールは、接続先を `--allow-write` 付きで起動した場合だけ公開されます (既定は読み取り専用)。

Table: 変更の例

| 指示の例 | 主に使用されるツール |
|---|---|
| 設定ファイルの `max_connections` を 200 に変更して | `fs_read`、`fs_edit` |
| 関数名をソース全体で一括置換して | `search_grep` (`output_mode: files`)、`fs_edit` (`replace_all`) |
| サービスを再起動して状態を確認して | `svc_control` (`restart`、Linux では `sudo`) |
| 暴走しているプロセスを停止して | `proc_list`、`proc_kill` |
| レジストリ値を変更して (Windows) | `reg_read`、`reg_write` |
| スクリプトを接続先の `/opt/tools/` に配置して実行権限を付与して | `fs_mkdir`、`fs_write` (`perm`) |
| 既存のスクリプトに実行権限を付与して | `fs_chmod` (`perm`。Windows 以外) |
| 既存のディレクトリにシンボリック リンクを作成して | `fs_symlink` |
| 古いログを `archive` に移動し、1 年以上前のログを削除して | `search_find`、`fs_move`、`fs_remove` |

既存ファイルの変更には `fs_edit` が使用されます。変更箇所の前後文字列のみを送受信するため通信量が少なく、文字コード・BOM・改行コードも維持されます。結果には変更箇所前後の行番号付き抜粋が含まれるため、ファイルを再読込せずに結果を確認できます。  
ファイルの移動・コピー・削除は OS 非依存の `fs_move`、`fs_copy`、`fs_remove` で実行されます。

接続先の変更を伴うツールには、`fs_mkdir` と `env_clear` を除いて `destructiveHint: true` の注釈が付与されています ([ツールの注釈](tools.md#ツールの注釈))。エージェント側で実行前承認を有効にすることを推奨します。

### 時間のかかる処理

ビルド、テスト、大容量コピーなど数十秒以上を要する処理は、バックグラウンド ジョブとして実行します。「ジョブとして実行し、完了まで出力を追跡して」と指示すると、エージェントは `job_start` で起動し、`job_read` の `wait_sec` で出力を待機しながら読み進めます。  
なお、`exec_run` で実行した場合も MCP クライアントが進捗通知に対応していれば経過時間と最終行が通知され、キャンセル時にはプロセス ツリーごと停止します。

```text
job_start   {"command": "make -C /srv/app test"}             -> {"id": "job-0123456789abcdef0123456789abcdef-1", "running": true, ...}
job_read    {"id": "job-0123456789abcdef0123456789abcdef-1", "offset": 0, "wait_sec": 20}     -> {"output": "...", "next_offset": 4096, ...}
job_read    {"id": "job-0123456789abcdef0123456789abcdef-1", "offset": 4096, "wait_sec": 20}  -> {"output": "...", "next_offset": 8192, "more": true, "status": {"running": false, "exit_code": 0}}
job_read    {"id": "job-0123456789abcdef0123456789abcdef-1", "offset": 8192, "wait_sec": 20}  -> {"output": "...", "next_offset": 9000, "more": false, "status": {"running": false, "exit_code": 0}}
```

終了したジョブでも `more: true` が返ることがあります。`status.running` が `false` で、かつ `more` が `false` になるまで、エージェントは `next_offset` を次の `offset` にして読みます。  
`dropped` が 0 でないときは、リング バッファーより古い出力が破棄されています。破棄された出力はもう読めません。

対話入力を求めるプログラムは、エージェントが `job_start` の `stdin_open` で標準入力を開いたまま起動し、`job_write` で入力を送ります。  
疑似端末を要するプログラム (`sudo`、`ssh`、`python`、`psql` などの REPL) は、エージェントが `pty: true` で起動し、`job_read` の `until` でプロンプトを待ってから `job_write` で入力を送ります。

```text
job_start  {"command": "psql -h db.internal app", "pty": true}       -> {"id": "job-0123456789abcdef0123456789abcdef-2", "pty": true, ...}
job_read   {"id": "job-0123456789abcdef0123456789abcdef-2", "wait_sec": 20, "until": "Password.*: $"}  -> {"matched": true, ...}
job_write  {"id": "job-0123456789abcdef0123456789abcdef-2", "input": "********\n"}
job_read   {"id": "job-0123456789abcdef0123456789abcdef-2", "wait_sec": 20, "until": "app=> $"}        -> {"matched": true, ...}
job_write  {"id": "job-0123456789abcdef0123456789abcdef-2", "input": "select count(*) from users;\n"}
job_read   {"id": "job-0123456789abcdef0123456789abcdef-2", "wait_sec": 20, "idle_ms": 500}            -> {"output": " count \n-------\n  4213\n..."}
```

`job_stop` は既定でジョブを強制終了します。Linux では `signal` に `interrupt` 等を指定して終了シグナルを送ることができます。`pty` ジョブでは、Linux でも Windows でも `interrupt` で Ctrl-C を送信します。

SSH セッションが切断されると実行中のジョブはすべて停止します ([接続中だけ動作する](#接続中だけ動作する))。ジョブの完了は接続している間に確認してください。

### 切断時のプロセスの終了

切断は、標準入力の終了のほか、`SIGINT`、`SIGTERM`、`SIGHUP` (端末付きのセッションの切断) でも検知し、同じ片付けを行います。Unix では `SIGPIPE` を無視するため、`sshd` が先に終了した後の標準出力・標準エラーへの書き込みでも、片付けを省いて終了することはありません。ジョブは、すべてを同時に終了させ始めてから、まとめて終了を待ちます。

`backscratcher` は、Linux では、起動したコマンドのプロセス グループを記録しておき、通常の切断と終了ではそれを止めます。Windows では、`backscratcher` の終了時に Job Object が、起動したコマンドとその子孫のプロセスを止めます。

`backscratcher` 自体が突然終了した場合 (`kill -9` など) も、`server &` のような背景プロセスを含めて、同じプロセスを止めます。Linux では、最初のコマンドのときに起動する監視用の小さなプロセス (`bs-group-watch`) が、Windows では Job Object が止めます。監視用のプロセスは、`backscratcher` が終わると自身も終わります。

次のプロセスは残ることがあります。残っていないかは `proc_list` と `net_list_listeners` で確認してください ([開発ガイドの終了のさせ方](development.md#終了のさせ方))。

- Linux で、`setsid` などによって自らプロセス グループを離脱したプロセス (通常の切断でも残ります)。
- Linux で突然終了したときの、パスワードが要る `sudo` で起動した root のプロセス。
- Linux で、ジョブの中の `sudo` が終わった後に残った root のプロセス (通常の切断でも残ります)。
- Linux で、監視用のプロセスも同時に `kill -9` で止められたとき (`pkill -9 -f backscratcher` など) の、背景プロセス。
- 監視用のプロセスを使えない Linux で突然終了した場合と、Job Object を使えない Windows で終了した場合 (通常の切断を含む) の、背景プロセス。このときは、`warning: commands may outlive backscratcher if it is killed` を標準エラーに出します。

### ファイルを転送する

`bridge` を挟んで登録している場合は、「接続元の `dist/` を接続先の `/srv/app/dist` に転送して」「接続先の `/var/log/app` を接続元の `logs/` に取得して」と指示すると、`transfer_push` と `transfer_pull` が使用されます。

- ファイル内容はエージェントのコンテキストを通りません。`bridge` と接続先の `backscratcher` が 256 KiB 単位で送受信し、受け取った側が SHA-256 を照合した後に本来の名前へリネームします。
- 転送前に接続先の空き容量を確認し、足りない場合は何も書き込まずに中止します。そのほかの方法で大きなファイルを配置する場合も、`fs_stat` の `available_bytes` で事前に空き容量を確認できます。
- 転送先に同一内容のファイルが存在する場合は転送を省略するため、再実行すると差分同期として動作します。
- 転送先に内容の異なるファイルが存在する場合は、`overwrite: true` を指定しない限り上書きしません。`exclude` で `.git` や `node_modules` 等を除外でき、転送したファイルの更新時刻と Linux の実行権限も維持されます。

接続先から直接到達できる URL のファイルは、`net_request_http` の `save_to` で接続先へ直接ダウンロードできます。

`bridge` を使わない場合も、`fs_read` (`content_encoding: base64` と `offset`) と `fs_write` (`content_encoding: base64`) で分割転送できますが、データがエージェントのコンテキストを通過するため数 MB 程度までの利用にとどめてください。`fs_write` は、先頭を `offset` なしの `mode: "overwrite"`、続きを `mode: "append"` で書きます。先頭をこのように書いた場合は、中断しても `fs_stat` の `size` の位置から `offset` を指定して再開できます。`offset` を指定した書き込みは既存の内容を切り詰めず、`sha256` も返さないため、再開と部分的な更新だけに使い、最後に `fs_manifest` で SHA-256 を照合してください。

### ポート転送・HTTP プロキシ・名前解決と開発環境の導入

SSH のポート転送 (`-L`、`-R`、`-D`) や外部通信・外部 DNS が使えない環境でも、`bridge` と接続先の双方で明示的に有効化すると、既存の SSH セッションの標準入出力上で通信中継や開発環境の導入を行えます。

- **[ポート転送](port-forward.md)**: ローカル転送 (`--forward-local`)、リモート転送 (`--forward-remote`)、SOCKS5 (`--forward-socks`)、およびツール `forward_open` による動的な転送を提供します。
- **[クライアント経由 HTTP プロキシ](client-proxy.md)**: 接続先から外部へ直接通信できない場合に、HTTP プロキシ対応アプリケーションの HTTP / HTTPS 通信を `bridge` 側のネットワーク経由で中継します (`--proxy`、`--proxy-allow-host`、`--permit-proxy`)。
- **[接続元を使う名前解決 (remote-dns)](remote-dns.md)**: プロキシを使う前に `getaddrinfo` で宛先ホスト名を解決してしまう Linux/glibc 上のプログラムに対し、名前解決を `bridge` 側へ中継します (`--remote-dns`)。
- **閉鎖環境への IDE・エージェント導入**: 上記の転送・プロキシ・ファイル転送を組み合わせて、ブラウザーで開く [code-server の導入](code-server.md)、接続元のデスクトップ版 VS Code から接続する [VS Code Remote - SSH 接続](vscode-remote-ssh.md)、および [CLI 型 AI コーディング エージェントの導入](coding-agents.md) をオフライン接続先で行えます。

### 文字コードと改行

接続先が Shift_JIS や EUC-JP 環境であっても、`backscratcher` が接続先側で UTF-8 と相互変換するため、エージェントは常に UTF-8 で読み書きできます。

- コマンド出力、ファイル読み取り、検索は UTF-8 かどうかを自動判定し、非 UTF-8 であれば接続先の既定文字コードとして UTF-8 へ変換します。
- ファイル書き込み (`fs_write`) は既定で UTF-8 を出力します。文字コードを変える場合は `charset`、改行コードを統一する場合は `newline` を指定します。
- `fs_edit` による部分置換では、元ファイルの文字コード、BOM、改行コードを自動維持します。`fs_write` でファイル全体を上書きする場合も、`fs_read` が返した `charset`、`bom`、`newline` を渡せば元の形式を維持できます。

### Windows の接続先

- `exec_run` と `job_start` の既定シェルは PowerShell です。`cmd` 構文を使う場合は呼び出しごとに `"shell": "cmd"` を指定するか、起動オプション `--windows-shell cmd` で既定シェルを変更します。
- PowerShell コマンドは base64 で渡されるため、SSH や `cmd` による引用符解釈の影響を受けません。エラーと警告はプレーン テキストで返ります (警告は標準出力)。
- `cmd` やネイティブ コマンドの Shift_JIS 出力は自動で UTF-8 に変換され、元の文字コード名が `stdout_charset` に返ります。
- `exec_sudo` は存在しません。管理者権限を要する操作 (サービス変更、HKLM レジストリ書き込みなど) は、管理者アカウントで起動した `backscratcher` から実行してください。
- サービス (`svc_list`、`svc_status`、`svc_control`)、イベント ログ (`log_query`)、レジストリ (`reg_read`、`reg_write`、`reg_delete`) を専用ツールで直接操作できます。
- `pty` ジョブは ConPTY を使用します (Windows 10 1809 / Windows Server 2019 以降)。
- `job_stop`、`proc_kill`、タイムアウトによる終了は、Windows API (`TerminateProcess`) で直接行います。ジョブとタイムアウト、`tree: true` を指定した `proc_kill` では、子孫のプロセスも終了します。

#### MSVC Build Tools の環境

`cl`、`link`、`nmake`、`msbuild` が見つからず、ビルドに MSVC Build Tools が必要な場合、エージェントは、どの初期化スクリプトを使うかを利用者に確認してから `env_init` を提案します。一般的なインストールでは `vswhere.exe` でインストール先を確認し、`VC\Auxiliary\Build\vcvars64.bat` を `shell: "cmd"` と `call` で実行します。管理者は、接続先の起動オプション `--init-shell cmd --init-command "call ..."` で、接続ごとに自動で取り込ませることもできます ([起動時の初期化](session-env.md#起動時の初期化))。

```json
{"shell":"cmd","command":"call \"C:\\BuildTools\\VC\\Auxiliary\\Build\\vcvars64.bat\"","timeout_sec":120}
```

環境は同じ接続の `exec_run` と `job_start` に適用されます。作業ディレクトリは引き継がれないため、エージェントは各ビルド呼び出しに `cwd` を指定します。詳細は [セッション環境](session-env.md) を参照してください。

#### 管理者でない接続ユーザー

接続ユーザーが管理者でなくても (Users または Power Users)、`backscratcher` の配置と主なツールは使えます。ただし、SSH の接続はネットワーク ログオンになるため、Windows はサービスの管理 (SCM)、イベント ログ、CIM/WMI へのアクセスを拒否します。この制限は `backscratcher` 以外のコマンド (`sc.exe`、`Get-Service`、`Get-CimInstance`、`Get-Net*`、`taskkill`) にも同じように掛かります。

Table: 管理者でない接続ユーザーで使える範囲

| 対象 | 管理者でない接続ユーザーでの結果 |
|---|---|
| 配置 (`deploy.sh`、[SSH だけで送る](#ssh-だけで送る) の手順)、`probe.sh` | 成功する |
| `exec_run`、`job_start` (ConPTY を含む)、ファイル操作、`transfer_push`・`transfer_pull` | 成功する |
| `job_stop`、`proc_kill`、タイムアウトによる終了 | 成功する (子孫のプロセスを含む) |
| `proc_list`、`net_list_listeners`、`disk_list`、`reg_read`、HKCU への `reg_write`・`reg_delete` | 成功する |
| HKLM への `reg_write` | 拒否される |
| `svc_list`、`svc_status`、`svc_control` | 拒否される (`open service control manager: Access is denied.`) |
| `log_query` | `System` と `Application` を含めて拒否される |
| クライアント経由 HTTP プロキシ、ローカル転送、リモート転送 | 成功する |
| code-server の導入、起動、停止 | 成功する |
| `remote-dns` のループバックの DNS サーバー | 成功する。OS の名前解決を向ける設定 (`--remote-dns-configure`、手動設定の手順) は管理者権限が必要で、拒否される |

#### WSL の Linux への接続

Windows の接続先で WSL 2 の Linux を使う場合は、WSL の中で sshd を動かし、Windows の sshd を中継 (ProxyJump) にして接続する構成を推奨します。接続元から見ると WSL は通常の Linux の SSH 接続先になるため、スキル backscratcher-connect のスクリプト (`detect.sh`、`deploy.sh`、`probe.sh`) と登録の手順をそのまま使えます。Windows の sshd の公開鍵認証をそのまま使い、WSL のポートを外部に開く必要もありません。

```mermaid
flowchart LR
    Client["接続元<br/>ssh (ProxyJump)"] -->|"SSH (22)"| WinSSHD["Windows の sshd"]
    WinSSHD -->|"TCP 転送<br/>127.0.0.1:2222"| WSLSSHD["WSL の sshd"]
    WSLSSHD --> BS["backscratcher (Linux)"]
```

Figure: Windows の sshd を経由した WSL への接続構成

準備は次のとおりです。WSL の中のコマンドは root で実行してください。Windows の接続先からは `wsl -d <ディストリビューション> -u root -- ...` で実行できます。

1. WSL に `openssh-server` を導入します。接続先からインターネットへ出られない場合は、WSL の中で `backscratcher` を `--permit-proxy` 付きで起動し、`bridge` で配布元 (Ubuntu では `archive.ubuntu.com:80` と `security.ubuntu.com:80`) だけを許可して `apt-get install openssh-server` を実行できます。
2. 待ち受けのポートと認証方式を設定し、systemd を有効にします。

   ```bash
   printf 'Port 2222\nPasswordAuthentication no\nKbdInteractiveAuthentication no\n' > /etc/ssh/sshd_config.d/10-backscratcher-wsl.conf
   printf '\n[boot]\nsystemd=true\n' >> /etc/wsl.conf
   ```

3. 接続するユーザーの `~/.ssh/authorized_keys` に公開鍵を置きます (ディレクトリは 700、ファイルは 600)。
4. Windows のユーザー フォルダーの `.wslconfig` で、WSL の自動停止を止めます。既定では、最後のセッションが終わると 15 秒ほどでディストリビューションが止まり、sshd の待ち受けも消えます。

   ```ini
   [general]
   instanceIdleTimeout=-1

   [wsl2]
   vmIdleTimeout=-1
   ```

5. `wsl --shutdown` の後に WSL を一度起動し (`wsl -d <ディストリビューション> -- true`)、`systemctl is-active ssh.socket` が `active` であることを確認します。Ubuntu 24.04 はソケット起動のため、`Port` の値から `ssh.socket` が作られます。
6. WSL の sshd のホスト鍵 (`/etc/ssh/ssh_host_ed25519_key.pub`) を、Windows の接続先を経由して取得し、接続元の known_hosts に `[127.0.0.1]:2222 ssh-ed25519 ...` の形で登録します。

接続元の `~/.ssh/config` の例です。Windows の sshd は `AllowTcpForwarding` が有効 (既定) である必要があります。

```text
Host win-target
    HostName 192.0.2.10
    User alice

Match host wsl-target exec "ssh -n win-target wsl.exe -d ubuntu --exec true"

Host wsl-target
    HostName 127.0.0.1
    Port 2222
    User alice
    ProxyJump win-target
```

以降は `wsl-target` を通常の Linux の接続先として扱います (例: `scripts/deploy.sh wsl-target linux-amd64`)。設定の要点は次のとおりです。

- `Match ... exec` の行は、`wsl-target` に接続するたびに Windows の接続先で WSL を起動します。Windows の再起動後は、誰かが WSL を起動するまで sshd が待ち受けないため、この行がないと接続できません (`Connection closed by UNKNOWN port 65535` で失敗する)。WSL が止まっている場合は接続に 12 秒ほど、動いている場合も 1 秒ほど余分にかかります。Windows 側に自動起動の設定は残りません。
- `Match ... exec` の中の ssh には、接続元の ssh に渡した `-F` が引き継がれません。設定ファイルを `-F` で指定する場合は、`exec` の中の ssh にも同じ `-F` を書いてください。Windows の接続元では、パスの区切りを `/` にしてください。ProxyJump が中継用の ssh に渡すパスから `\` が失われるためです。
- `ProxyCommand` で WSL の起動と `ssh -W` を `&&` でつなぐ方法は使えません。OpenSSH が `ProxyCommand` の先頭に `exec` を付けるため、最初の ssh の出力が SSH の通信として扱われます。
- `HostName` は `localhost` ではなく `127.0.0.1` にしてください。ミラー モードのネットワーク (`networkingMode=mirrored`) では、Windows から `::1` の 2222 番に接続しても WSL の sshd が応答せず、`localhost` が `::1` に解決されると接続できません。NAT モード (既定) では、どちらの書き方でも接続できます。
- WSL を起動し直すと `/tmp` が空になり、`deploy.sh` が置いた `/tmp/backscratcher-<uid>/backscratcher` も消えます。Linux を再起動した後と同じく、`deploy.sh` を実行し直してください。

ミラー モードでは、WSL の sshd が Windows の IP アドレスでも待ち受けますが、ネットワークからの直接の接続は Hyper-V ファイアウォールが既定で遮断します (WSL の `DefaultInboundAction` が `Block`)。直接接続するには `New-NetFirewallHyperVRule` で受信を許可する規則が必要で、これは Windows に残る設定です。ProxyJump を使えば、この規則は不要です。

sshd を用意できない場合は、Windows の sshd から `wsl.exe` を挟んで起動することもできます。

```bash
ssh -T win-target wsl -d ubuntu -- /home/alice/.local/bin/backscratcher --mcp
```

この経路でも標準入出力は欠けずに届きますが、スキルのスクリプトは使えません。中継の Windows の `cmd` が、シングル クォートの中の `|`、`>`、`&&` を `wsl.exe` に渡す前に解釈するためです (`sh -c 'a | b'` が分割される)。配置は Windows 側の `transfer_push` で送ってから WSL の中で `/mnt/c/...` からコピーし、コマンドはダブル クォートで囲むか base64 にして渡してください。

## トラブルシューティング

Table: トラブルシューティング

| 症状 | 原因と対処 |
|---|---|
| エージェントが「接続できない」「サーバーが終了した」と表示する | 接続元で同じコマンドに `--version` を付けて実行し、SSH 経路とバイナリ配置を確認する。`--mcp` の指定漏れも確認する |
| 初期化時に JSON 解析エラーになる | 接続先シェルの初期化ファイルが標準出力へ文字を出力している ([確認手順](#接続先のシェルが余計な出力をしない)) |
| 接続が応答せず停止する | 経路途中でパスワードやホスト鍵確認を待機している。接続元で一度 `ssh hop1 ssh target` を実行してホスト鍵を登録し、`BatchMode=yes` を指定する |
| 疑似端末の警告が表示される、改行が崩れる | 各段の `ssh` に `-T` を指定し、`~/.ssh/config` の `RequestTTY` 設定を確認する |
| 起動直後に `open audit log` エラーで終了する | 操作ログの保存先に書き込めない。`--log-file` で書き込み可能なパスを指定するか、`--no-log` を指定する |
| `sudo: a password is required` が返る | sudoers に `NOPASSWD` 規則がない ([運用ガイド](operations.md#sudo-の設定))。パスワードを渡す場合は `exec_sudo` の `password` 引数を使用する |
| ツールが `policy:` で始まるエラーを返す | 接続先の起動オプションで制限されている。`sys_get_info` の `restrictions` で制限内容を確認する |
| `--confirm` 対象ツールが `cannot ask the user` で失敗する | エージェントが MCP の elicitation に対応していない。`--confirm` を外し、エージェント側の承認機能を使用する |
| `transfer_push`、`transfer_pull` がツール一覧にない | `bridge` を挟まずに登録しているか、`bridge` に `--no-transfer` を指定している。接続先で `fs_manifest` または `fs_read` が無効な場合は、一覧から省かれるのではなく、`bridge` が起動時にエラーを出力して終了する |
| `bridge` が `remote backscratcher disconnected` で終了する | 接続先との SSH セッションが切断された。エージェントの MCP ログ (`bridge` の標準エラー) に出力された `ssh` のエラーを確認する |
| コマンドが `timed_out` で停止する | `timeout_sec` を増やすか (`--max-timeout` が上限)、`job_start` でジョブとして実行する |
| 日本語が文字化けする | `sys_get_info` の `console_charset` と `file_charset` を確認し、既定と異なる文字コードの場合は `output_charset` や `charset` を明示する ([ツール リファレンスの文字コードと改行](tools.md#文字コードと改行)) |
| Windows で `backscratcher.exe` が削除される、または起動できない | ウイルス対策ソフトによる誤検知の可能性があるため、除外設定またはコード署名を検討する |
| Windows の管理者アカウントで公開鍵認証が通らない | Windows OpenSSH サーバーは Administrators グループ所属ユーザーの公開鍵を `C:\ProgramData\ssh\administrators_authorized_keys` から読み取る |

原因が特定できない場合は、接続先の操作ログ ([リファレンスの操作ログ](reference.md#操作ログ)) で失敗したツール呼び出しとエラー内容を確認してください。

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 公開ツールの選択 | 検証済 | 自動テスト (WSL、Oracle Linux 8.10、amd64、glibc 2.28、Go 1.27.5) |
| Windows 接続先への `detect.sh`、`deploy.sh` (新規配置、`up to date`、途中切断時に既存ファイル不変・`.new` 非残存)、`probe.sh` (空白と `"` を含むオプション)、ProxyJump 経由の `backscratcher session` (`sys_get_info`・`exec_run`) | 検証済 | Windows 11 (ビルド 26300.9974、amd64) Hyper-V 仮想マシン、Windows PowerShell 5.1.26100、OpenSSH_for_Windows 9.5p2 (`DefaultShell` が `cmd`、Windows PowerShell、PowerShell 7.7.0 の各場合) |
| Windows 接続先への約 13 MiB の標準入力転送 (SHA-256 一致、標準入力が遅れて届く場合) | 検証済 | Windows 11 Enterprise (ビルド 26300、amd64)、Windows PowerShell 5.1.26100、OpenSSH_for_Windows 9.5p2 |
| Windows の接続元での `ssh -G` 確認、`HOME=%USERPROFILE%` による設定一致、先頭の `IgnoreUnknown WarnWeakCrypto` | 検証済 | Windows 11 (ビルド 26300、amd64)、Git for Windows OpenSSH_10.6p1 と OpenSSH_for_Windows 9.5p2 |
| 管理者でない Windows 接続ユーザー (Users のみ、Power Users 所属) での各ツール・プロキシ・転送・code-server・remote-dns | 検証済 | Windows 11 Enterprise (ビルド 26300、amd64) の仮想マシン (両構成で同じ結果) |
| WSL の sshd と ProxyJump (NAT モード、`localhost`・`127.0.0.1`、`.wslconfig` 設定後の再接続)、Windows 再起動・`wsl --shutdown` 後の `Match ... exec` 起動、ミラー モード (`networkingMode=mirrored`)、`wsl.exe` を挟む経路 | 検証済 | Windows 11 Enterprise (ビルド 26300) Hyper-V 仮想マシン、WSL 3.0.3、Ubuntu 24.04 (systemd、openssh-server 9.6p1)。接続元は Git for Windows OpenSSH 10.6p1 と Windows OpenSSH 9.5p1 |
| Windows 接続先で既定シェルが Git for Windows の bash の場合の `detect.sh` (2 行目が `shell=unknown (<DefaultShell の値>)`)、`probe.sh` (オプション値の確認を含む)、`deploy.sh`、`status.sh`、`uninstall.sh` と `session start` での接続 | 検証済 | CI (`ssh-windows` ジョブの `ssh-windows.test.sh`)。`windows-latest` (Windows Server 2025 Datacenter、10.0.26100.33828)、OpenSSH_for_Windows 9.5p2 (`DefaultShell` を `C:\Program Files\Git\bin\bash.exe` に設定)。同じランナーの Git for Windows の bash から `127.0.0.1` に接続 |
| Windows のシェル (cmd、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash) が中継の入れ子の経路 | 検証済 | CI (`ssh-windows` ジョブの `ssh-windows.test.sh`)。`windows-latest` (Windows Server 2025 Datacenter、10.0.26100.33828)、OpenSSH_for_Windows 9.5p2。`DefaultShell` を 4 つのシェルの順に切り替え、`HOST,HOST` (中継と接続先が同じ sshd・同じシェル) で直接配置済みの `backscratcher.exe` に対し `probe.sh` と `BACKSCRATCHER_PROBE_INFO=1` (空白、`"`、`'`、`$`、`\` を含む `--allow-path` の一致) を確認。中継 ssh は cmd/PowerShell で OpenSSH_for_Windows 9.5p2、Git for Windows の bash で OpenSSH 10.6p1。入れ子経路での `detect.sh`、`deploy.sh`、`status.sh`、`uninstall.sh` は未確認 |
| WSL 2 を中継または接続先にする入れ子の経路 | 未検証 | なし |
| Linux (amd64・arm64)、Windows Server 2025、macOS (arm64・amd64) での主なツール・bridge の自動テスト | 検証済 | 自動テスト (`go test ./...`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)) |
| arm64・amd64 の Linux への SSH 経由の接続 (Oracle Linux 10 のコンテナーの sshd、OpenSSH 9.9p1) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`、`ubuntu-24.04-arm` と `ubuntu-latest`)。Docker Engine 上の Oracle Linux 10.3 コンテナー (sshd OpenSSH 9.9p1) にランナーの OpenSSH 9.6p1 から `127.0.0.1` 公開ポートで接続。connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh` と、`session start` 経由の `sys_get_info` (`ubuntu-24.04-arm` ではアーキテクチャーが `arm64`)、`exec_run`、`fs_write`・`fs_read`、`transfer_push` (1 MiB、SHA-256 一致)、`env_init` (次の `exec_run` への反映)、`forward_open` のローカル転送、クライアント経由 HTTP プロキシ (`curl` から接続元の待ち受けへの 1 回の要求と `proxy_status`)、`--remote-dns` (`getent ahosts` と `dns_status`) を確認 |
| `probe.sh` のオプションの値 (空白や `"`、`'`、`$`、`\` を含む) が `--args-b64` でそのまま `backscratcher` に届くこと (bash、zsh、dash。直接接続と、中継 1 台および 2 台の入れ子) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`、`ubuntu-latest` と `ubuntu-24.04-arm`)。`BACKSCRATCHER_PROBE_INFO=1` の `probe.sh` で、接続元の `backscratcher` (同じバイナリ) が作った `--args-b64` の `--allow-path` を SSH 経由で渡し、`sys_get_info` が同じパスを報告することを確認。Oracle Linux 10.3 (直接: bash、zsh / 入れ子: bash → zsh、bash → zsh → zsh)、Debian 13 (直接: dash / 入れ子: dash → dash、dash → dash → dash)。入れ子は同一コンテナーの別ユーザーへループバックで接続 |
| `probe.sh` の `--args-b64` への置き換え (引用不要はそのまま、連続する引用必要オプションは 1 つに統合、`args decode` で空白・`"`・`'`・`$`・`\`・空・改行・非 ASCII が復元)、接続元の `backscratcher` 不在時の `NG:` と終了コード 1、`BACKSCRATCHER_PROBE_QUOTE` 設定時の終了コード 2、`BACKSCRATCHER_PROBE_INFO` の有無による要求差分 | 検証済 | スタブ テスト (`tests/probe.test.sh`。接続元の `backscratcher` はテスト用ビルド)。`go test ./cmd/backscratcher` (WSL2 Oracle Linux 8.10、amd64、Go 1.27.4) と、CI の Oracle Linux 8・9・10 コンテナー (`ubuntu-latest` amd64、`ubuntu-24.04-arm` arm64) |
| `probe.sh` の値の受け渡し (bash、zsh、dash 以外の POSIX のシェルの接続先、中継 3 台以上の経路) | 未検証 | なし |
| Windows Server 2025 への SSH 経由の接続と配置 (OpenSSH_for_Windows 9.5p2) | 検証済 | CI (`ssh-windows` ジョブの `ssh-windows.test.sh`)。`windows-latest` (Windows Server 2025 Datacenter、10.0.26100.33828) の OpenSSH_for_Windows 9.5p2 (`administrators_authorized_keys` に管理者テスト鍵を登録) に、同じランナーの Git for Windows の OpenSSH 10.6p1 で `127.0.0.1` へ接続。`DefaultShell` を未設定 (cmd)、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash の順に切り替え、`detect.sh`、`deploy.sh`、`status.sh`、`probe.sh`、`uninstall.sh` と、`session start` 経由の `sys_get_info`、`exec_run`、`fs_write`・`fs_read`、`env_init` (次の `exec_run` への反映)、`forward_open` のローカル転送 (接続元の待ち受けへの 1 回の要求) を確認 |
| `probe.sh` のオプションの値 (空白や `"`、`'`、`$`、`\` を含む) が `--args-b64` でそのまま `backscratcher` に届くこと (cmd、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash) | 検証済 | CI (`ssh-windows` ジョブの `ssh-windows.test.sh`、Windows Server 2025)。`BACKSCRATCHER_PROBE_INFO=1` の `probe.sh` で、`ssh-e2e.test.sh` と同じ `--allow-path` の値を全シェル同一の書き方で接続元の `backscratcher.exe` (同じバイナリ) の `--args-b64` として渡し、4 種類の `DefaultShell` すべてで `sys_get_info` が同じパスを報告することを確認 (Windows が付けるドライブ名と `\` 区切りへの置換を除く) |
| 管理者でない接続ユーザーのパスワード認証でのログオン (`backscratcher ssh` と `ssh-pass` で保存したパスワード) での `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh`、`uninstall.sh` と、`session start` 経由の `sys_get_info`、`exec_run` | 検証済 | Hyper-V 仮想マシンの Windows 11 Enterprise (10.0.26300.9974)、OpenSSH_for_Windows 9.5p2 (既定のシェルは cmd)。Users にだけ属するローカル ユーザー (整合性レベルは Medium) に、WSL2 (Oracle Linux 8.10、OpenSSH 8.0p1、`BACKSCRATCHER_SSH_ASKPASS_LEGACY=1`) から公開鍵認証を無効にしてパスワード認証で接続。backscratcher v20261208.1.0 |
| Windows ドメイン ユーザー、arm64 の Windows 実機への SSH 経由の接続と配置手順、その他の OpenSSH の版 | 未検証 | なし |
| `--persistent` (`deploy.sh`、`status.sh`、`uninstall.sh`。2 番目の場所だけを使うこと、`REMOTE_PATH` との併用、引数の誤り、Windows の接続先の既定の場所) | 検証済 | テストを実行するマシンのシェルで接続先を代用するスタブのテスト (`tests/deploy.test.sh`、`tests/deploy-targets.test.sh`、`tests/status.test.sh`、`tests/uninstall.test.sh`、`tests/target.test.sh`)。`ssh-e2e.test.sh` での Linux の `deploy.sh --persistent` → `status.sh --persistent` → `uninstall.sh --persistent` (CI の `ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、Oracle Linux 10 のコンテナーの sshd) |
| Windows の接続先で空白を含む `%TEMP%`・`%LOCALAPPDATA%` の 8.3 形式の短い名前への変換の結果の扱い (変換した値の使用、短い名前がない候補を飛ばすこと、すべて使えない場合の終了、1 回の遠隔のコマンド) | 検証済 | テストを実行するマシンのシェルで接続先を代用するスタブのテスト (`tests/target.test.sh`、`tests/deploy-targets.test.sh`)。PowerShell のスクリプト自体はスタブでは実行しない |
| 空白を含む名前の Windows のユーザー (`BS Test`) への SSH 経由の `deploy.sh`、`status.sh`、`probe.sh`、`uninstall.sh` (既定の場所と `--persistent`) | 検証済 | CI (`ssh-windows` ジョブの `ssh-windows-space.test.sh`、Windows Server 2025、Windows PowerShell 5.1、既定のシェルは cmd)。ローカル ユーザー `BS Test` (グループ `Users` と、`sshd_config` の `AllowGroups` にある `openssh users`) をプロファイルとともに作り、公開鍵認証で接続し、`C:\Users\BS Test` の短い名前 `C:\Users\BSTEST~1` の下の `%TEMP%` と `%LOCALAPPDATA%\Programs` に配置・確認・取り除きを行う。ユーザーを作成できない場合や短い名前がない場合は `SKIPPED` と警告を出力してスキップ |
| Linux の接続先への `deploy.sh` の遠隔コマンド回数 (準備、転送、確認の 3 回。`detect.sh`・`deploy.sh`・`probe.sh` の SSH 接続は初回 5 回以下、同一バイナリ既配置時 4 回以下)、`head -c` 不在時のファイル別転送、転送切断・SHA-256 不一致・実行不可時の後始末 | 検証済 | テストを実行するマシンのシェルで接続先を代用するスタブのテスト (`tests/deploy.test.sh`、`tests/deploy-targets.test.sh`)。`ssh-e2e.test.sh` が `BACKSCRATCHER_SSH` のラッパーで SSH 接続数を計測 (CI の `ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、Oracle Linux 10 のコンテナーの sshd) |
| `uninstall.sh` (`--purge` あり・なし)、`status.sh`、`deploy.sh` の版の表示 | 検証済 | スタブ テスト (`tests/uninstall.test.sh`、`tests/status.test.sh`、`tests/deploy.test.sh`。`go test` と、CI の Oracle Linux 8・9・10 のコンテナー (`ubuntu-latest` amd64、`ubuntu-24.04-arm` arm64))。Podman 4.9.4 (rootless) の Oracle Linux 8・10 のコンテナーを接続先にした `deploy.sh` → `status.sh` → `uninstall.sh` (名前解決のアダプターあり・なし) |
| Windows の接続先と SSH の経路を通した `deploy.sh` → `status.sh` → `probe.sh` → `uninstall.sh` (`--purge` あり・なし、実行中の `backscratcher.exe` は `failed:` と終了コード 1、`--purge` なしでは操作ログが残る、失敗の理由の日本語表示) | 検証済 | WSL2 から SSH で接続した Hyper-V 仮想マシンの Windows 11 Enterprise (10.0.26300、amd64、日本語)、OpenSSH の `sshd` (既定のシェルは cmd)、Windows PowerShell 5.1。検証の後に配置物が残らないことを確認 |
| 古い OS (Linux カーネル 3.x の配布物、Windows Server 2016、macOS 13) での動作 | 未検証 | なし |

## 制限

- Windows への PowerShell 標準入力配置手順は SSH 経由の標準入力を対象としており、接続先のローカルでファイルから標準入力を与える使い方は対象外です。
- sshd の既定のシェルが Windows PowerShell 5.1 の Windows の接続先で、`--args-b64` を使わない登録の設定に起動オプションの値を直接書く場合、値の中の `"` は、`\"` と書かないと `backscratcher` に届きません。`--args-b64` で渡す場合 ([オプションを Base64 で渡す (--args-b64)](reference.md#オプションを-base64-で渡す---args-b64))、`probe.sh` (値を `--args-b64` で渡す)、cmd、PowerShell 7、Git for Windows の bash では、書き分けは要りません。
- Windows では実行中の `backscratcher.exe` を上書きできません ([更新する](#更新する))。
- Windows の接続先で、`%TEMP%` や `%LOCALAPPDATA%` の空白を含む部分を 8.3 形式の短い名前に変換できるのは、ボリュームで 8.3 形式の名前が有効な場合だけです ([Windows の接続先での注意](#windows-の接続先での注意))。
- Linux の接続先への遠隔のコマンドを 3 回にまとめるのは、成功する場合だけです。第 1 候補で失敗して第 2 候補を試す場合や、転送が途中で切れた場合などの失敗の経路では、後始末や次の候補のために回数が増えます。Windows の接続先と、`status.sh`、`uninstall.sh` の回数は、まとめていません。
- 接続先に `head -c` がない場合は、バイナリとアダプターをファイルごとに送るため、遠隔のコマンドが 1 回増えます。
- Windows の管理者でない接続ユーザーでは、`svc_control`、`log_query`、`--remote-dns-configure` などの管理者権限が必要な操作は拒否されます。
- `wsl.exe` を挟む経路では、`backscratcher-connect` スキルのスクリプトは使用できません ([WSL の Linux への接続](#wsl-の-linux-への接続))。
- 中継のシェルが cmd または PowerShell の場合、`remote.sh` が中継に渡す次段のホスト名とコマンドは、英数字と `_@%+=:,./-` と空白だけでできている必要があります。ほかの文字を含むものは単一引用符で囲んで渡すため、POSIX のシェルの中継でだけ正しく解釈されます。`probe.sh` のオプションの値は `--args-b64` で渡るため、この制約を受けません。cmd の中継では、`%名前%` の形の部分が環境変数の値に展開されます。PowerShell の中継では、`,` を含む語 (配列として解釈され得る) と `@` で始まる語 (スプラット) が、文字どおりに渡らない可能性があります (未確認)。
- `BACKSCRATCHER_SSH_OPTS` は、各中継のシェルにそのまま渡ります。どの中継のシェルも変えない文字で書いてください (Windows のパスは、区切りを `/` にしてください)。
