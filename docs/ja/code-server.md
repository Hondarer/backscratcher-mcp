# 接続先への code-server の導入

> [!NOTE]
> この文書が正本です。英訳は [../en/code-server.md](../en/code-server.md) にあります。内容が一致しない場合は日本語版が優先されます。

インターネットに接続できない閉鎖環境の接続先へ、`backscratcher` を通じて [code-server](https://github.com/coder/code-server) (ブラウザーで動作する VS Code) を導入・起動し、[ポート転送](port-forward.md) 経由で接続元のブラウザーから開く手順を説明します。初回導入時には、既定の設定と拡張機能もあわせて適用します。

一連の手順は `backscratcher-code-server` スキル (`.agents/skills/backscratcher-code-server/`) にまとめられており、エージェントが MCP ツールを使って自動実行します。  
この文書では、事前の準備、導入される内容、および運用上の注意点を説明します。

CLI 型 AI コーディング エージェントを接続先へ配置してターミナルから利用する構成と検証状況は、[隔離環境への CLI 型 AI コーディング エージェントの導入](coding-agents.md) を参照してください。

デスクトップ版 VS Code (Remote - SSH 拡張機能) と、その GitHub サインインをそのまま使いたい場合 (Linux 接続先で `/usr/sbin/sshd` が利用可能な場合) は、[VS Code Remote - SSH での接続先の利用](vscode-remote-ssh.md) を参照してください。  
ブラウザーだけで完結させたい場合、Windows 接続先や `sshd` のないコンテナーを使う場合、MCP 切断時の自動停止や [`remote-dns`](remote-dns.md) が必要な場合は、本書の code-server を使用します。

## 概要

```mermaid
sequenceDiagram
    participant U as 利用者 (ブラウザー)
    participant A as エージェント (接続元)
    participant T as 接続先 (backscratcher)
    A->>A: download (配布アーカイブと既定拡張機能の取得・SHA-256 照合)
    A->>T: transfer_push (スクリプト、既定設定、アーカイブ、拡張機能)
    A->>T: exec_run: install (初回は既定設定と拡張機能も導入)
    A->>A: transfer_pull (設定ファイルを接続元へ取得)
    A->>T: job_start: start (127.0.0.1:8000〜8079 の空きポートで起動)
    A->>T: forward_open (ローカル転送)
    A->>U: URL と設定ファイルのパスを案内
    U->>T: http://127.0.0.1:<接続元のポート>/ (ローカル転送経由)
```

Figure: code-server の導入と起動の流れ

- 接続先はインターネットへ接続しません。配布アーカイブと拡張機能は接続元で取得し、SHA-256 ハッシュを照合したうえで接続先へ転送します。接続先でも展開・導入前に同じ SHA-256 ハッシュを再照合します。
- code-server は接続先の `127.0.0.1` のポート 8000〜8079 のうち、最初に空いているポートのみで待ち受け、ローカル転送を介して接続元から接続します ([待ち受けポート](#待ち受けポート))。接続元の待ち受けポートは自動で割り当てられます。
- code-server とポート転送は、MCP セッションの終了とともに停止します ([接続中だけ動作する](user-guide.md#接続中だけ動作する))。

## 対象環境

接続先は Linux x86_64、Linux arm64 (aarch64)、Windows amd64 を対象とします。  
Windows arm64 は対象外です (code-server の公式リリースに配布バイナリが存在しないため)。  
対象とする code-server のバージョンは 4.144.0 (VS Code 1.144.0 相当) です。

- **Linux の接続先**: `bash`、`tar`、`gzip`、`sha256sum`、`od`、`uname`、`tr`、`df`、`tail`、`cut` が必要です (`python3` や `curl` は不要です)。code-server 同梱の Node.js は glibc を必要とするため、Alpine Linux など musl ベースの環境では動作しません。`install` スクリプトは、glibc が存在しない場合や `HOME` に書き込めない場合、アーカイブを展開する前にエラーで停止します。
- **Windows の接続先**: Windows PowerShell 5.1 または PowerShell 7 と、OS 標準の `tar.exe` を使用します。
- **接続元**: Linux、macOS、Windows に対応します。Linux と macOS の接続元では取得処理に `curl` と `python3` を使用します。
- **コンテナー**: `podman exec -i` 等で接続した稼働中の Linux コンテナー内にも導入できます。コンテナー固有の条件は [コンテナーへの接続](container.md) を参照してください。

## 事前の準備 (登録コマンド)

ローカル転送を使用するため、MCP サーバーの登録コマンドに次のオプションを指定してください。  
登録内容を変更した場合は、エージェントから MCP サーバーへ再接続してください。

Table: 必要なオプション

| 場所 | オプション | 内容 |
| --- | --- | --- |
| 接続先 | `--allow-write`、`--permit-forward-local` | 導入のための書き込みとコマンドの実行、およびローカル転送を許可する。`--allow-host` を併用している場合は `127.0.0.1:80[0-7]?` も許可に含める |
| `bridge` | `--forward-local-allow-host '127.0.0.1:80[0-7]?'` | エージェントが `forward_open` で開ける宛先を、接続先の code-server 用ポート (8000〜8079) に限定する |

```bash
backscratcher bridge --forward-local-allow-host '127.0.0.1:80[0-7]?' \
    -- ssh -T target /path/to/backscratcher --mcp --allow-write --permit-forward-local
```

- `80[0-7]?` は許可規則のポート glob であり、8000〜8079 に一致します。シェルに展開されないよう引用符で囲んでください。
- スクリプトと配布物の転送に `bridge` の `transfer_push` を使用するため、`--allow-write` を指定していない (既定の読み取り専用の) 接続先や `--no-transfer` を指定した `bridge` では使用できません。導入は接続先を変更するため、接続先を `--allow-write` 付きで起動してください。
- 必要なオプションが不足している場合、エージェントは処理を中断し、追加すべきオプションを案内します。

## 待ち受けポート

`start` スクリプトは接続先の `127.0.0.1` のポート 8000〜8079 を順に調べ、最初に空いているポートで code-server を起動します。  
エージェントは code-server が出力する `HTTP server listening on http://127.0.0.1:<ポート>/` からポート番号を読み取り、そのポートへのローカル転送を開きます。

- ポート 8000〜8079 がすべて使用中の場合は、`no free port in 8000-8079 on 127.0.0.1` を出力して終了します。
- 環境変数 `CODE_SERVER_PORT` を指定すると、そのポートのみを使用します (使用中の場合はエラーで終了します)。
- 空き確認から待ち受け開始までの間に別プロセスが同じポートを取得した場合、code-server は `EADDRINUSE` で終了し、エージェントが `start` を再実行します。
- `bridge` の許可規則が `127.0.0.1:8000` のみになっており、ポート 8000 が使用中だった場合は、別ポートで起動した code-server への転送が拒否されます。その場合、エージェントは code-server を停止し、許可規則を `'127.0.0.1:80[0-7]?'` に変更して再接続するよう案内します。

### Windows の接続先でフォルダーを開く

Windows の接続先では、開くフォルダーを URL で指定します。  
`start.ps1` が出力する `workspace URL path: /?folder=%2FC%3A%2FUsers%2Falice` の形のパスを、接続元の URL (`http://127.0.0.1:<接続元のポート>`) に続けて開いてください。

code-server の Windows 版は、起動時に渡したフォルダーを `?folder=C:\Users\alice` の形にして転送するため、ブラウザーがフォルダーを開けません (`filesystem プロバイダーを解決できません`)。  
そのため `start.ps1` はフォルダーを code-server に渡さず、ルートの URL は空のウィンドウを開きます。

UNC パスのフォルダーには対応しません。

## 同じ接続先ユーザーへの複数の MCP 接続

複数の接続元から同じ接続先ユーザーで接続する場合、導入済みの code-server バイナリを共有し、各 MCP 接続から `job_start` で別々の code-server プロセスを起動できます。  
接続先のサービス設定を変更する必要はありません。

```mermaid
flowchart TB
    A["接続元 A / MCP 接続 A"] -->|"ポート転送"| PA["code-server プロセス A<br/>127.0.0.1:8000"]
    B["接続元 B / MCP 接続 B"] -->|"ポート転送"| PB["code-server プロセス B<br/>127.0.0.1:8001"]
    subgraph User["接続先の同じ OS ユーザー"]
        PA
        PB
        Binary["共有バイナリ"]
        Data["共有設定・パスワード<br/>ユーザーデータ・拡張機能"]
        PA -.-> Binary
        PB -.-> Binary
        PA <--> Data
        PB <--> Data
    end
```

Figure: 同じ接続先ユーザーへの複数 MCP 接続の構成

- 各プロセスは 8000〜8079 の別々の空きポートで待ち受け、各接続元は自分のポート転送経由でブラウザーから利用します。たとえば、接続元 A は接続先のポート 8000、接続元 B はポート 8001 を使用します。`CODE_SERVER_PORT` で同じポートを指定すると、後から起動する側はエラーになります。
- MCP 接続が終了すると、その接続で起動した code-server とポート転送が停止します。他の MCP 接続で起動した code-server は引き続き動作します。
- code-server の設定ファイル (ログイン パスワードを含む)、ユーザー データ、拡張機能の保存先は共有します。同じ接続先ユーザーの権限で動作するため、設定・拡張機能の変更や同じファイルへの編集は他の接続にも影響します。ブラウザーごとに利用できても、利用者ごとに分離された環境にはなりません。

導入は最初に一度行い、以降の接続では起動とポート転送を行ってください。  
利用中の共有バイナリやデータに影響する更新・削除は、すべての接続で code-server を停止してから行ってください。

## パスワード

code-server はパスワード認証を有効にして起動します。  
パスワードは初回導入時に接続先でランダム生成 (48 桁の 16 進文字列) され、設定ファイル `config.yaml` に保存されます。

- パスワードはツール結果に出力されないため、エージェントとの会話履歴には残りません。
- エージェントは `transfer_pull` で設定ファイルを接続元の `~/.config/backscratcher-code-server/<接続先名>/config.yaml` (Windows の接続元では `%USERPROFILE%\.config\backscratcher-code-server\<接続先名>\config.yaml`) へコピーし、そのファイル パスのみを利用者へ案内します。ファイル内の `password:` 行に記載された値がログイン パスワードです。
- `<接続先名>` は、利用者が接続先を呼ぶ名前です。エージェントに登録した MCP サーバーの名前 (例: `backscratcher-target`)、`backscratcher session` で使う場合 ([MCP を登録できないエージェントからの CLI での利用](cli-without-mcp.md)) はセッションの名前 (例: `default`) を使います。その名前で接続先を区別できない場合 (複数の接続先に同じ名前を使っている場合など) は、エージェントが利用者と短い名前を決めます。
- 接続先の設定ファイルは、所有者のみが読み取れる権限で作成されます。
- ブラウザーのログイン セッションは接続元のポート番号ごとに保持されます。転送を開き直してポート番号が変わった場合は、再度ログインしてください。

## 既定の設定と拡張機能

スキルの `defaults/` ディレクトリにあるファイルが、`install` の実行時に、次の表の条件に従って接続先の code-server へ適用されます。  
これらのファイルは利用者が事前に編集できます。

Table: 既定の設定と拡張機能

| ファイル | 配置先 (code-server のユーザー データ配下) | 適用条件 |
| --- | --- | --- |
| `defaults/User/settings.json` | `User/settings.json` | 配置先にファイルが存在しない場合のみ |
| `defaults/Machine/settings.json` | `Machine/settings.json` | 配置先にファイルが存在しない場合のみ |
| `defaults/extensions.txt` | 拡張機能ディレクトリ | 記録ファイル `.backscratcher-code-server-defaults` にない拡張機能のみ |

同梱されている設定の主な項目と前提条件は次のとおりです (前提条件を満たさない環境でも該当設定が無視されるだけで、エラーにはなりません)。

Table: 同梱されている設定

| 設定項目 | 前提条件 |
| --- | --- |
| カラー テーマ `Visual Studio Dark - C++` | 拡張機能 `ms-vscode.cpptools-themes` (既定の拡張機能に含まれる) |
| フォント `UDEV Gothic HSRFJPDOCEM` (15px) | 既定ではコメント アウトされており、コメントを外すと有効になる。接続元のブラウザー環境で該当フォントが利用可能であること |
| PlantUML JAR のパス (`plantuml.jar`、`markdown-preview-enhanced.plantumlJarPath`) | 既定では、設定と、それを使う拡張機能 (`defaults/extensions.txt` の `jebbs.plantuml` と `shd101wyy.markdown-preview-enhanced`) の両方がコメント アウトされており、コメントを外すと有効になる。接続先に該当 JAR ファイルが配置されていること |
| ワークスペース信頼確認の無効化、Git 自動フェッチ、空白文字の表示、差分での行末空白比較 | なし |

### 表示言語

既定の表示言語は英語です。  
日本語などで使う場合は、`install` に `--locale <言語>` (Windows では `-Locale <言語>`) を指定します (例: `install.sh --locale ja`)。  
指定した言語は `User/argv.json` の `locale` に書き込まれ、初回の起動からその言語で表示されます。  
翻訳は導入済みの Language Pack から接続先で生成するため、接続先と接続元のどちらにもネットワーク接続は必要ありません。

Table: 表示言語の指定

| 項目 | 内容 |
| --- | --- |
| 指定できる言語 | `en` (`en-us` などの `en-*` を含む) と、導入済みの Language Pack がある言語。既定の拡張機能には日本語 Language Pack (`MS-CEINTL.vscode-language-pack-ja`) が含まれる。ほかの言語は、その Language Pack を `defaults/extensions.txt` に加えて `download` からやり直す |
| Language Pack がない言語を指定した場合 | `no language pack for <言語> is installed` で停止し、表示言語は変わらない |
| 指定しない場合 | 既存の設定を変えない。新規の導入では英語 |
| 英語に戻す | `--locale en` を指定するか、`User/argv.json` を削除する |

- `install` は導入済みの Language Pack をユーザー データの `languagepacks.json` に登録します (code-server の `--install-extension` 単体では登録されないため)。導入後はコマンド パレットの「Configure Display Language」(「表示言語を構成する」) からもオフラインのまま切り替えられます (`User/argv.json` が更新され、再起動後に反映されます)。
- 言語選択一覧では、サーバー プロセス自身の言語 (英語) と比較される仕様のため、実際の表示言語にかかわらず「English (Current)」と付記されますが、選択した言語へ正常に切り替わります。
- ログイン画面、Welcome ページの code-server 独自欄 (Next Up)、および Language Pack (1.131.0) より新しい VS Code 1.144.0 の一部文言は英語で表示されます。

### 拡張機能の取得

`extensions.txt` には 1 行に 1 件ずつ `publisher.name` または `publisher.name@version` を記述します (`#` 以降はコメント)。  
接続元の `download` スクリプトが、接続先のアーキテクチャーごとに Open VSX から拡張機能を取得します。

1. 接続先プラットフォーム (`linux-x64`、`linux-arm64`、`win32-x64`) 向けのパッケージを探し、なければ全プラットフォーム共通 (`universal`) のパッケージを選択します。
2. プレリリース版を除外し、`@version` 指定があればそのバージョンを、なければ VS Code 1.144.0 に対応する最新バージョンを選択します。
3. Open VSX が公開する SHA-256 ハッシュと照合してから保存し、選択したバージョンと SHA-256 を `packages/extensions/<種類>/resolved-extensions.txt` に記録します。
4. 該当する拡張機能が見つからない場合は警告を出してスキップし、記録ファイルにコメントとして理由を残します。

接続先の `install` スクリプトは、記録された SHA-256 ハッシュを照合したうえでオフラインで拡張機能を導入し、導入した拡張機能の ID をユーザー データ内の記録ファイル `.backscratcher-code-server-defaults` に 1 行ずつ追記します。  
記録ファイルにある拡張機能は、次回以降の `install` で導入しません。  
`download` がスキップした拡張機能は記録しないため、その拡張機能を含む配布物で `install` を再実行すると導入されます。  
途中で失敗した場合は、導入済みの分だけが記録され、残りは次回の `install` 実行時に再試行されます。  
空の記録ファイルは、何も記録していないものとして扱います。

### 既定値へのリセット

一度適用された設定や拡張機能は、利用者が code-server 上で変更・削除した後に `install` を再実行しても上書き・復元されません。  
既定の状態に戻したい場合は、接続先のユーザー データ内にある `User/settings.json`、`Machine/settings.json`、および記録ファイル `.backscratcher-code-server-defaults` のうちリセットしたい対象を削除してから `install` を再実行してください。  
特定の拡張機能だけを戻す場合は、記録ファイルからその ID の行を削除します。

## 個別の拡張機能の追加導入

閉鎖環境の code-server は、そのままでは拡張機能マーケットプレース (Open VSX) へ接続できません。  
追加の拡張機能を導入する場合は、次のいずれかの方法を使用します。

- **`.vsix` ファイルの転送**: 接続元に用意した `.vsix` ファイルをエージェントが接続先へ転送し、`install --extension <ファイル>` で導入します。
- **[クライアント経由 HTTP プロキシ](client-proxy.md) の利用**: 接続先の `--permit-proxy` と `bridge` の `--proxy` を有効にし、`--proxy-allow-host open-vsx.org:443` と `--proxy-allow-host openvsx.eclipsecontent.org:443` を指定します (カンマ区切りで 1 つの `--proxy-allow-host` にまとめることもできます)。code-server は `HTTPS_PROXY` 経由でマーケットプレースに接続するため、`install --extension <ID>` でもブラウザー上の拡張機能ビューからでも導入できます。

`HTTPS_PROXY` または `HTTP_PROXY` が設定されている場合、`start` は `NO_PROXY` に `127.0.0.1`、`localhost`、`::1` を加えて code-server を起動します。  
このため、ターミナルと拡張機能から接続先自身 (`127.0.0.1`、`localhost`) への要求はプロキシを通りません。

ブラウザーの拡張機能ビューを使用する場合、操作によって通信元が異なります。

Table: 拡張機能ビューの通信経路

| 操作 | 通信元 | 必要な接続経路 |
| --- | --- | --- |
| 検索、詳細の表示 | 接続元のブラウザー | ブラウザーから `open-vsx.org` および `openvsx.eclipsecontent.org` へ直接接続できること (`bridge` のプロキシは経由しません) |
| インストール | 接続先の code-server | 上記 2 件の `--proxy-allow-host` による接続先中継プロキシ |

- 特定の発行元の拡張機能を初めてインストールする際は、発行元を信頼するかどうかの確認ダイアログが表示されます。
- `bridge` の `proxy_status` に拒否された宛先として `mobile.events.data.microsoft.com` (テレメトリ通信) が記録されることがありますが、拡張機能の検索・インストールには影響しません。

## 拡張ホストとエージェント ホストでの接続元の名前解決

Linux の接続先の拡張ホストとエージェント ホストでも接続元の名前解決を使う場合は、[remote-dns の専用コピー モード](remote-dns.md#code-server-の拡張エージェント-ホストへの適用) を参照してください。このモードは、明示的に選択した場合だけ使われます。

このモードでは、`start.sh` が、対応する配布物の専用コピー (`code-server-<バージョン>-remote-dns-v1`) を作り、専用コピーにだけパッチを適用します。パッチは、拡張ホストなどの子プロセスを起動する直前に、セッションの DNS アダプターを設定し直す処理を加えます。  
通常の起動では、元の配布物を使用します。

## 停止とアンインストール

- **停止**: エージェントが `forward_close` と `job_stop` を実行します (MCP セッションの終了時にも自動停止します)。
- **アンインストール**: `job_stop` の後に `uninstall` スクリプトを実行します。既定では code-server 本体のみを削除し、設定ファイル、ユーザー データ、拡張機能、転送済みキットは残します。`--purge` (Windows では `-Purge`) を指定すると、これらもすべて削除します。Linux では、`start.sh` が作ることがあるセッション用のソケット (`$XDG_RUNTIME_DIR/backscratcher-code-server-ipc.sock`、または `/tmp/backscratcher-code-server-<uid>/` のフォルダー) も削除します。
- **接続元のファイル**: `uninstall` は、接続元のファイルを削除しません。パスワードを含む `~/.config/backscratcher-code-server/<接続先名>/config.yaml` と、`download` が取得した `packages/` のアーカイブと拡張機能は、不要になった時点で利用者が削除してください (エージェントは、削除の前に利用者に確認します)。

接続先でのファイル配置先は次のとおりです。  
[code-server-launcher](https://github.com/Hondarer/code-server-launcher) とは別名 (`backscratcher-code-server`) のディレクトリを使用するため、同一接続先に launcher 版の code-server が導入されていても互いに影響しません。

Table: 接続先のファイル配置

| 用途 | Linux | Windows |
| --- | --- | --- |
| 転送したファイル一式 (kit) | `~/.local/share/backscratcher-code-server/kit/` | `%LOCALAPPDATA%\backscratcher-code-server\kit\` |
| code-server 本体 | `~/.local/lib/backscratcher-code-server/code-server-<バージョン>/` | `%LOCALAPPDATA%\backscratcher-code-server\code-server-<バージョン>\` |
| 設定ファイル | `~/.config/backscratcher-code-server/config.yaml` | `%USERPROFILE%\.config\backscratcher-code-server\config.yaml` |
| ユーザー データ | `~/.local/share/backscratcher-code-server/user-data/` | `%LOCALAPPDATA%\backscratcher-code-server\user-data\` |
| 拡張機能 | `~/.local/share/backscratcher-code-server/extensions/` | `%LOCALAPPDATA%\backscratcher-code-server\extensions\` |
| セッション用ソケット | ユーザー データ内の `code-server-ipc.sock`。パス長が Unix ドメイン ソケットの上限 (107 バイト) を超える場合は `$XDG_RUNTIME_DIR/backscratcher-code-server-ipc.sock` (`XDG_RUNTIME_DIR` 未設定時は `/tmp/backscratcher-code-server-<uid>/ipc.sock`) | 名前付きパイプ (ファイルは作成されない) |

上記のほか、code-server と拡張機能は他の VS Code 系製品と共有するディレクトリに小さなファイル (合計数十 KB) を作成する場合があります (`~/.vscode-oss-shared/`、`~/.copilot/logs/`、`~/.cache/Microsoft/`、`~/.local/state/crossnote/` など。Windows では `%USERPROFILE%` 配下)。  
これらは共有領域であるため `--purge` でも削除しません。  
code-server が既定パスに出力する `coder-logs` と `heartbeat` は `--purge` で削除されます。

## 必要なディスク容量

code-server 4.144.0 と既定の拡張機能 3 件を導入した場合の、接続先のディスク使用量の目安です。  
code-server と拡張機能は第三者が管理し、版によって大きさが変わるため、値は 100 MiB 単位で切り上げた概算値です。  
Linux x86_64 と Windows amd64 で同じ値です。

Table: 接続先のディスク使用量 (概算値)

| 配置先 | 使用量 (概算) |
| --- | --- |
| キット (配布アーカイブ、拡張機能、スクリプト) | 約 300 MiB |
| code-server 本体、拡張機能、ユーザー データ (設定) | 約 700 MiB |
| 合計 | 約 1,000 MiB |

- 配置先のディレクトリは [停止とアンインストール](#停止とアンインストール) の表のとおりです。キット、本体、拡張機能、ユーザー データは同じファイル システム (Linux はホーム ディレクトリ、Windows は `%LOCALAPPDATA%` のドライブ) に置かれます。
- 導入中の一時的な使用量のピークは合計値と同じです (展開した本体は同じファイル システム上で移動するため、二重には使用しません)。
- 起動後はログとキャッシュが増えます。ヘッドレス起動での計測では 1 MiB 未満でしたが、ブラウザーでの利用や追加の拡張機能に応じて増加します。
- 導入前に、ホーム ディレクトリ (Windows は `%LOCALAPPDATA%`) のファイル システムに **約 1 GiB** の空きが必要です。スキルは転送前に `fs_stat` の `available_bytes` で空き容量を確認し、`transfer_push` も転送前に確認します。`install` は展開前に本体などの導入に必要な空き (`version.env` の `CODE_SERVER_INSTALL_MIB`、768 MiB) を確認し、足りなければ何も展開せずに終了します。
- キットのスクリプトと拡張機能は、導入後も残ります (拡張機能の再適用に使用します)。不要な場合は `--purge` 付きのアンインストールで削除します。
- `install` は、導入に成功すると、使った配布アーカイブ (約 300 MiB) をキットの `packages/` から削除します。本体を再導入する場合は、アーカイブを転送し直します。

## 版の更新

`version.env` の版を上げると、接続先には新しい版の隣に次のものが残り、`install` はさらに 768 MiB の空きを要求します。

- 古い版の本体 (約 700 MiB)
- 古い版の本体の複製 (`-remote-dns-v1`)。[接続元の名前解決](#拡張ホストとエージェント-ホストでの接続元の名前解決) のために `start.sh` が作った場合に残ります。
- 古い版の配布アーカイブ。転送した後に、その版の `install` が成功していない場合に残ります。

更新の手順は次のとおりです。

1. 新しい版で、`download`、キットの転送、`install` を実行します (code-server が動作中の場合は `job_stop` で停止してから実行します)。
2. 新しい版を起動し、フォワード越しのログイン画面と、使用する拡張機能の動作を確かめます。
3. 動作を確かめてから、`install.sh --prune` (Windows では `install.ps1 -Prune`) を実行します。導入した版 (と、その版の `-remote-dns-v1` の複製) 以外の `code-server-*` の本体と、ほかの版の配布アーカイブを削除します。設定、ユーザー データ、拡張機能は残ります。`--prune` は、code-server の動作中は実行を拒否します。元の版へ戻す可能性がある間は、`--prune` を付けずに `install` を実行します。
4. 接続元の `packages/` から、古い版のアーカイブを削除します。

## 転送サイズと所要時間の目安

開発環境 (WSL) で SSH を介さず `bridge` と接続先 `backscratcher` を直接接続して測定した参考値です。  
実際の所要時間は SSH 経路の回線帯域に依存します (`transfer_push` はプロトコル v3 の生バイナリ ストリームで送信するため、フレーミングのオーバーヘッドは 32 KiB チャンクあたり 16 バイト、約 0.05% です)。

Table: 転送サイズと所要時間 (測定値)

| 項目 | Linux x86_64 | Windows amd64 |
| --- | --- | --- |
| 配布アーカイブ | 約 300 MiB、16 秒 | 約 300 MiB、17 秒 |
| 既定の拡張機能 (3 件) | 1.4 MB | 1.4 MB |
| `install` (展開と拡張機能の導入) | 9 秒 | 未計測 |

2 回目以降の転送では、SHA-256 が一致する未変更ファイルはスキップされます。

## ターミナルからのコピーと Edge の入力ヒント表示

- **Copilot CLI からのコピー**: 通常のターミナルではコピーできても、Copilot CLI 内では `Copied` と表示されるだけでクリップボードが更新されない場合があります。マウスを有効にしたままコピーするには、コマンド パレットから `Terminal: Select All` と `Terminal: Copy Selection` を順に実行してください (詳細は [Copilot CLI のコピーが動作しない場合](coding-agents.md#copilot-cli-のコピーが動作しない場合) を参照)。
- **Edge のカーソル付近の青いドット・ペン表示**: Microsoft Edge の「文書作成支援」がターミナル入力欄に表示するアイコンです。非表示にするには `edge://settings/languages` を開き、「文書作成支援」内の「**文章作成のヒントを表示する**」をオフにしてください (上位の「文書作成支援を使用する」はオンのままで構いません)。

## セキュリティ上の注意

- code-server の内蔵ターミナルやファイル操作は `backscratcher` を経由しません。そのため、`backscratcher` の次の制限と記録は、いずれも適用されません。
    - ポリシー制限 (`--allow-command`、`--allow-path`、`--deny-command` など)
    - 伏せ字 (`--redact`)
    - 確認 (`--confirm`)
    - 操作ログへの記録 (接続先の操作ログに記録されるのは、ポート転送の接続 `forward_connect` のみです)
- 接続先に制限 (`sys_get_info` の `restrictions`。伏せ字と確認を含む) が設定されている場合、エージェントは項目の種類によらず、制限と記録が適用されないことを説明し、利用者の明示的な承認を得てから処理を進めます。
- 接続先の管理者は `--permit-forward-local` の許可有無によって、code-server へのポート転送の経路を制御できます。
- 接続元の待ち受けポートには接続認証がないため、接続元のマシン上の他ユーザーからも接続可能です。code-server のパスワード認証は無効化しないでください。
- code-server は接続先の `127.0.0.1` のみで待ち受けるため、接続先の外部ネットワークからは直接アクセスできません。

## 保守

スキルのスクリプト群は [code-server-launcher](https://github.com/Hondarer/code-server-launcher) の `download`、`install`、`start`、`uninstall` をベースに `backscratcher` 向けの拡張を加えたものです。  
既定の設定と拡張機能リストは `code-server-container` の既定値と共通です。  
バージョンの更新手順は [開発ガイド](development.md#code-server-導入スキルの保守) を参照してください。

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| Linux x86_64 接続先での導入・起動・ポート転送・ブラウザー操作 | 検証済 | Linux x86_64 実機および Podman コンテナー (Oracle Linux 9・10.2、`debian:stable-slim`)、code-server 4.144.0 |
| スキルのスクリプトの自動テスト (`tests/extensions.test.sh`、`tests/install-prune.test.sh`) | 検証済 | CI の Oracle Linux 8、9、10 のコンテナー (amd64 の `ubuntu-latest`、arm64 の `ubuntu-24.04-arm`) |
| Linux arm64 (aarch64) の code-server 4.144.0 の配布物と既定の拡張機能の取得、SHA-256 の照合、`install.sh` が使う関数による選択 | 検証済 | 接続元の Oracle Linux 8.10 (WSL 2、x86_64) で `scripts/linux/download.sh linux-arm64` を実行し、`version.env` と GitHub のリリースの SHA-256 に一致することを確認。選択は、`uname -m` が `aarch64` を返す環境を模して、`install.sh` が使う `scripts/lib/common.sh` の関数で確認 |
| Linux arm64 (aarch64) 接続先での実機動作 (表示言語を含む) | 未検証 | なし |
| Windows amd64 接続先での導入・起動・ポート転送・ブラウザー操作 | 検証済 | Windows 11 Enterprise (ビルド 26300、amd64) の Hyper-V 仮想マシン、Windows PowerShell 5.1、code-server 4.144.0 |
| 同じ接続先ユーザーへの複数の MCP 接続 (ポート 8000・8001 での同時起動、片方の `job_stop` 後の継続応答、終了後に `node.exe` が残らないこと) | 検証済 | Windows 11 Enterprise (ビルド 26300、amd64) の仮想マシン |
| 表示言語 (Linux: 初回日本語起動 `--locale ja`、コマンド パレットからの日英相互切り替え、未導入言語 `--locale fr` のエラー停止) | 検証済 | Oracle Linux 10.2 / x86_64 の Podman コンテナー (`--network none`、クライアント経由プロキシなし)、code-server 4.144.0、Chrome for Testing 148 (`127.0.0.1` 以外への通信を遮断) |
| `languagepacks.json` の生成と `argv.json` の書き込み (コメント・既存項目の保持、地域付きタグ、不正指定の拒否) | 検証済 | 自動テスト (`tests/language-packs.test.mjs`) |
| 表示言語 (Windows: `install.ps1 -Locale` による登録・書き込み・`-Locale fr` エラー停止、ブラウザーの日本語表示、`workspace URL path`、統合ターミナルの PowerShell 5.1 日本語入出力、日英切り替え) | 検証済 | Windows 11 Enterprise (ビルド 26300、amd64) の Hyper-V 仮想マシン (インターネットへの経路なし)、Windows PowerShell 5.1、code-server 4.144.0、ホストの Chrome からローカル転送経由で操作 (管理者・Users・Power Users の 3 通り。日英切り替えは管理者で確認) |
| 管理者でない接続ユーザー (Users、Power Users) の Windows 接続先での `install.ps1 -Locale` (`ja`・`fr`)、`start.ps1` と `/login`、実行中の `uninstall.ps1` 拒否、`job_stop` | 検証済 | 同上 (接続ユーザーを Administrators から外した状態) |
| クライアント経由 HTTP プロキシでの追加拡張機能導入 (`install --extension <ID>` およびブラウザーの拡張機能ビュー) | 検証済 | Linux x86_64 環境、code-server 4.144.0 |
| Windows Server 接続先、macOS の接続元 | 未検証 | なし |

## 制限

- Windows arm64 の接続先、および Alpine Linux など musl ベースの Linux 環境は対象外です。
- Windows の接続先では、UNC パスのフォルダーには対応しません。
- 同じ接続先ユーザーへの複数の MCP 接続は、設定ファイル、パスワード、ユーザー データ、拡張機能を共有するため、利用者ごとの分離環境にはなりません。
- code-server の内蔵ターミナルやファイル操作は `backscratcher` を経由しないため、ポリシー制限、伏せ字 (`--redact`)、確認 (`--confirm`)、操作ログの対象外です。
- `--allow-write` を指定していない接続先や `--no-transfer` を指定した `bridge` では、`transfer_push` を使えないため導入できません。
- Language Pack を導入しても、ログイン画面、Welcome ページの code-server 独自欄 (Next Up)、および Language Pack (1.131.0) より新しい VS Code 1.144.0 の一部文言は英語で表示されます。
