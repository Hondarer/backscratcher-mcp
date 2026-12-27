# backscratcher リファレンス

> [!NOTE]
> この文書が正本です。英訳は [../en/reference.md](../en/reference.md) にあります。内容が一致しない場合は日本語版が優先されます。

`backscratcher` の起動オプション、制限 (方針)、MCP サーバーとしての振る舞い、操作ログ、制限事項を定義します。  
導入手順と利用例は [利用ガイド](user-guide.md)、安全な運用設計は [運用ガイド](operations.md) を参照してください。

関連するリファレンスは次の文書に分かれています。

- [ツール リファレンス](tools.md): 全ツール共通の仕様、文字コードと改行、ツール一覧、各ツールの入出力
- [クライアント サブコマンド リファレンス](client.md): 接続元との転送 (`bridge`)、SSH 経路プロキシ (`connect`)、シェルからの利用 (`session`、`call`、`tools`)
- [開発ガイド: プロセスの起動と終了](development.md#プロセスの起動と終了): シェルの起動形式、PowerShell の標準入力、`argv` による起動、環境変数、セッション環境の取り込み、終了のさせ方

## 目次

- [起動](#起動)
- [制限 (方針)](#制限-方針)
- [MCP サーバーとしての振る舞い](#mcp-サーバーとしての振る舞い)
- [操作ログ](#操作ログ)
- [検証済みの範囲](#検証済みの範囲)
- [制限](#制限)

## 起動

### 書式

```text
backscratcher --mcp [options]                      (接続先)
backscratcher bridge [bridge-options] -- COMMAND...  (接続元)
backscratcher bridge --profile NAME [bridge-options] [-- COMMAND...]  (接続元、プロファイルを使う)
backscratcher connect [options] -H PROXY HOST PORT   (接続元、ssh の ProxyCommand)
backscratcher ssh-pass set|delete|list|dir [USER@HOST]  (接続元、SSH のパスワードの保存)
backscratcher ssh|scp [引数...]                     (接続元、保存したパスワードを使う ssh・scp)
backscratcher session start|status|stop|list|approve|logs [...]  (接続元、MCP を使わないエージェント向けのセッション)
backscratcher call TOOL [--session NAME]... [--json-errors] [--pretty] [--field KEY] [KEY=VALUE ...]  (接続元、セッションのツールの呼び出し)
backscratcher tools [--schema] [TOOL ...]           (接続元、セッションのツールの一覧)
backscratcher args encode|decode [...]              (接続元と接続先、--args-b64 の値の作成と確認)
backscratcher profile list|show|dir [NAME]          (接続元、接続先のプロファイル)
backscratcher doctor --profile NAME [--connect]     (接続元、プロファイルと接続の診断)
backscratcher register --agent AGENT --name NAME [...]  (接続元、エージェントへの登録のコマンドや設定の表示)
backscratcher remote-dns cleanup                    (Windows と Linux の接続先、--remote-dns-configure の設定の片付け)
backscratcher completion bash|zsh|fish|powershell   (接続元、シェルの補完のスクリプトの表示)
backscratcher help [COMMAND]                        (ヘルプ)
backscratcher version
backscratcher --version
```

`--mcp` 指定時のみ、MCP サーバーとして標準入出力で待ち受けます。各サブコマンドの役割は次のとおりです。

- **`bridge`**: 接続元で、接続先の `backscratcher` を中継するサブコマンドです ([接続元との転送 (bridge)](client.md#接続元との転送-bridge))。`bridge` と `session start` は、接続元で処理する操作を [接続元の監査ログ](client.md#接続元の監査ログ) (`--log-file`、`--log-max-bytes`、`--no-log`) に記録し、`--reconnect` と `--reconnect-timeout` で切断後に接続を戻せます ([再接続](client.md#再接続---reconnect))。
- **`connect`**: SSH 接続を SSH 経路プロキシ (HTTP の `CONNECT`) 経由で中継する、`ssh` の `ProxyCommand` 用サブコマンドです ([SSH 経路プロキシ (connect)](client.md#ssh-経路プロキシ-connect))。
- **`ssh-pass`、`ssh`、`scp`**: `ssh-pass` はパスワード認証の SSH サーバー向けにパスワードを保存します。`bridge`、`session start`、`backscratcher ssh` は、起動する `ssh` へ、保存したパスワードを `SSH_ASKPASS` で渡します。`backscratcher ssh`・`backscratcher scp` は `ssh`・`scp` のラッパーで、実行ファイルを `ssh`・`scp` の名前で置くとサブコマンドなしで同じ動作になります (VS Code の `remote.SSH.path` 用)。詳細は [SSH のパスワードの保存 (ssh-pass)](ssh-password.md) を参照してください。
- **`session`、`call`、`tools`**: MCP サーバーを登録できないエージェントが、シェルのコマンドで接続先のツールを使うためのサブコマンドです ([シェルからの利用 (session、call、tools)](client.md#シェルからの利用-sessioncalltools))。`call` の出力の形は、`--pretty` (字下げした JSON) と `--field KEY` (最上位のキーの値だけ) で変えられます。`--session NAME` を複数回指定すると、複数のセッションで読み取りのツールだけを呼び出し、セッション名をキーとする 1 つの JSON オブジェクトで返します。この場合の終了コードは [複数のセッションでの呼び出し](cli-without-mcp.md#複数のセッションでの呼び出し) を参照してください。`session start --verbose` は保持したツールの一覧の使用をセッションのログに記録します。
- **`completion`**: bash、zsh、fish、PowerShell の補完スクリプトを標準出力へ出力します (使い方は [シェルの補完](cli-without-mcp.md#シェルの補完))。シェルの指定がない場合と未知のシェルは終了コード 2 です。
- **`args`**: `--args-b64` の値を作るサブコマンドです ([オプションを Base64 で渡す (--args-b64)](#オプションを-base64-で渡す---args-b64))。
- **`profile`、`register`**: `profile` は接続先ごとの `bridge` の起動方法を書いたプロファイルを扱い、`bridge --profile` と `session start --profile` で使います。`register` はエージェントへ `bridge` を登録するコマンドや設定を表示します (実行しません)。詳細は [接続先のプロファイル (profile)](client.md#接続先のプロファイル-profile) と [登録コマンドの生成 (register)](client.md#登録コマンドの生成-register) を参照してください。
- **`doctor`**: プロファイルを検査し、`--connect` を指定すると接続先への接続も確認します ([接続診断と復旧の確認](client.md#接続診断と復旧の確認))。
- **`remote-dns cleanup`**: Windows と Linux の接続先で、強制終了した `--remote-dns-configure` のサーバーが残した名前解決の設定を片付けます。Windows では昇格済みの管理者セッション、Linux では root が必要です ([強制終了からの回復](remote-dns.md#強制終了からの回復)、[`/etc/resolv.conf` の書き換え](remote-dns.md#etcresolvconf-の書き換え---remote-dns-configure))。

`--mcp`、`--version`、サブコマンドのいずれも指定しない場合は、誤りの 1 行と短い使い方を標準エラーに出力して終了コード 2 で終了します。ヘルプと終了コードは、すべてのサブコマンドで共通です ([ヘルプと終了コード](#ヘルプと終了コード))。

### ヘルプと終了コード

`backscratcher help`、`backscratcher -h`、`backscratcher --help` は、サブコマンドの一覧と `--mcp` のオプションを標準出力に出力します。各サブコマンドのヘルプは、`backscratcher help COMMAND`、`backscratcher COMMAND help`、`backscratcher COMMAND --help` (または `-h`) で標準出力に出力します。`session` と `ssh-pass` の子コマンドも同じです (例: `backscratcher session list --help`)。`bridge` と `session start` では、起動するコマンドの前 (`--` より前) の `help`、`-h`、`--help` だけをヘルプの要求として扱います。`backscratcher version` と `backscratcher --version` は、バージョンを標準出力に出力します。ヘルプとバージョンの表示の終了コードは 0 です。

使い方の誤り (未知のオプション、サブコマンド、ツール、値の誤り、引数の不足) は、誤りの 1 行と短い使い方を標準エラーに出力し、終了コード 2 で終了します。

すべてのサブコマンド (`--mcp` を含む) の終了コードは次のとおりです。0 以外の値は 1〜125 の範囲で、3 は使いません (Windows の `abort()` が使う値のため)。

Table: 終了コード

| 終了コード | 意味 |
|---|---|
| 0 | 成功。明示的なヘルプとバージョンの表示を含む。`--mcp`、`bridge`、フォアグラウンドの `session start` が SIGINT・SIGTERM で停止した場合と、Unix で `--mcp` が SIGHUP で停止した場合も 0 |
| 1 | 実行時の失敗 (ツールが報告したエラーを含む) |
| 2 | 使い方の誤り |
| 4 | セッションがない、またはセッションや接続先との接続が切れた |
| 5 | 割り込み (Ctrl+C で `call` の呼び出しを取り消した、`session start --detach` の接続を待つ間に止めた、パスワードの問い合わせを止めた) |

`backscratcher ssh`・`backscratcher scp` は、この表の例外です。終了コードは `ssh`・`scp` の終了コードで、ラッパー自身が失敗した場合 (`ssh`・`scp` が見つからないなど) は、`ssh` 自身の失敗と同じ 255 です ([SSH のパスワードの保存 (ssh-pass)](ssh-password.md) を参照)。

### オプション

値を取らないオプション (値の欄が「なし」のもの) に値を続けたり、値の中に空白を入れたりすると、その位置以降のオプションを解釈できません。余った引数がある場合は、その引数を示すエラーで起動を中止します (例: `--mcp --allow-write true --allow-path /srv/app`)。

Table: 起動オプション

| オプション | 値 | 既定値 | 内容 |
|---|---|---|---|
| `--mcp` | なし | | MCP サーバーとして標準入出力で待ち受ける |
| `--version` | なし | | バージョンを標準出力に出力して終了する |
| `--args-b64` | JSON の文字列の配列の Base64 (複数指定可) | | 配列の要素を、その位置に置いたオプションとして扱う ([オプションを Base64 で渡す (--args-b64)](#オプションを-base64-で渡す---args-b64)) |
| `--no-compress` | なし | | `bridge` が要求するチャネルの圧縮を断り、圧縮せずに接続する (CPU の乏しい接続先など)。接続先の `backscratcher --mcp` の起動コマンド (プロファイル、`register` の登録コマンド、`authorized_keys` の `command=` に記述したもの) に指定する ([チャネルの圧縮](client.md#チャネルの圧縮---compress)) |
| `--finish-on-eof` | なし | | 標準入力の終端に達したとき、読み取り済みの要求の応答をすべて書いてから終了する ([入出力と終了](#入出力と終了)) |
| `--log-file` | パス | [操作ログ](#操作ログ) を参照 | 操作ログの基準パス (拡張子の直前に日付を挿入したファイルへ出力) |
| `--no-log` | なし | | 操作ログを記録しない (`--log-file` より優先) |
| `--log-max-bytes` | バイト数 (0 以上) | `52428800` (50 MiB) | 当日のログがこの大きさに達すると、同じ日の連番ファイルへ切り替える。`0` は大きさの上限なし ([操作ログ](#操作ログ)) |
| `--max-output` | バイト数 (1024 以上) | `65536` | 1 出力あたりのサイズ上限 |
| `--max-jobs` | 0 以上の整数 (`0` = 無制限) | `32` | 実行中の `job_start` ジョブ数 (PTY ジョブを含む。終了済みは数えない) ([制限のオプション](operations.md#制限のオプション)) |
| `--max-exec` | 0 以上の整数 (`0` = 無制限) | `16` | 実行中の `exec_run`・`exec_sudo` 呼び出し数 (調査ツールが内部で起動する固定コマンドは数えない) ([制限のオプション](operations.md#制限のオプション)) |
| `--timeout` | 時間 (例: `90s`、`5m`) | `1m` | `timeout_sec` を省略したときのタイムアウト |
| `--max-timeout` | 時間 | `30m` | ツールの時間の引数 (`timeout_sec`、`wait_sec`、`idle_ms`、`timeout_ms`。`job_start` の明示した `timeout_sec` を含む) の上限 (`--timeout` 以上)。`job_read` の `wait_sec` だけは対象外で、上限は 300 秒で固定。超える値は入力エラー ([引数の範囲の規則](tools.md#出力の上限)) |
| `--windows-shell` | `cmd`、`powershell`、`pwsh` | `powershell` | Windows で `shell` 省略時に使用する既定シェル |
| `--init-command` | コマンド ライン | | 接続後に 1 回、バックグラウンドで実行するセットアップ。変更された環境変数を `env_init` と同じセッション環境に保存する ([セッション環境](session-env.md#起動時の初期化)) |
| `--init-shell` | Windows: `cmd`、`powershell`、`pwsh`。Linux: `sh`、`bash`、`pwsh` | 既定シェル | `--init-command` を解釈するシェル (`--init-command` が必要) |
| `--init-timeout` | 時間 (0 より大きい) | `--timeout` の値 | `--init-command` の上限時間 (`--init-command` が必要。`--max-timeout` を超えると起動時のエラー) |
| `--tools` | グループ名・ツール名 (カンマ区切り) | `all` | 公開するツール ([制限 (方針)](#制限-方針) を参照) |
| `--allow-write` | なし | | 接続先を変更するツールを公開し、書き込みの転送を許す。指定しない場合は読み取り専用 ([読み取り専用 (既定)](#読み取り専用-既定) を参照) |
| `--confirm` | グループ名・ツール名、`destructive` | なし | 実行前に利用者の確認を求めるツール |
| `--allow-path` | ディレクトリ (複数指定可) | なし | ファイル系ツールで読み書きを許可するディレクトリ |
| `--allow-read-path` | ディレクトリ (複数指定可) | なし | ファイル系ツールで読み取りのみを許可するディレクトリ |
| `--allow-command` | プログラム名 glob (カンマ区切り、複数指定可) | なし | 起動を許可するプログラム |
| `--deny-command` | 正規表現 (複数指定可) | なし | 実行を拒否するコマンド ライン パターン |
| `--allow-host` | 宛先 (カンマ区切り、複数指定可) | なし | ネットワーク ツールで接続を許可する宛先 |
| `--deny-private` | なし | なし (制限しない) | ループバック、リンク ローカル、プライベート、未指定アドレス (`0.0.0.0/8`、`::/128`) への接続を拒否する。許可したホスト名の解決先も含む ([ネットワークの宛先](#ネットワークの宛先---allow-host)) |
| `--deny-unresolved` | なし | なし | `--deny-private` があるとき、プロキシ経由の `net_request_http` (環境変数、クライアント経由のプロキシ、または `proxy` 引数) で、宛先名を接続先で解決できない場合に拒否する。未指定のときは通し、操作ログに記録する。`--deny-private` がなければ何もしない ([ネットワークの宛先](#ネットワークの宛先---allow-host)) |
| `--unset-env` | 環境変数名 glob (カンマ区切り、複数指定可) | なし | 子プロセスへ引き継がない環境変数 |
| `--redact` | なし | | ツール出力に含まれる既知パターンの機密情報を伏せ字化する |
| `--redact-pattern` | 正規表現 (複数指定可) | なし | 追加で伏せ字化する正規表現パターン |
| `--permit-proxy` | なし | | bridge の `--proxy` と組み合わせて [クライアント経由 HTTP プロキシ](client-proxy.md) を有効にする |
| `--remote-dns` | なし | 無効 | Linux/glibc の `getaddrinfo` を接続元へ中継する。両端で指定 ([remote-dns](remote-dns.md)) |
| `--remote-dns-library` | パス | 自動ビルド | 対象 ABI 用の事前ビルド済みアダプター。`--remote-dns` が必要。検査に通らない場合は、`--remote-dns-require` がなければアダプターなしで続ける |
| `--remote-dns-require` | なし | 無効 | Linux の接続先で、アダプターを用意できない場合 (`cc` や glibc のヘッダーがない、musl、検査に通らない `--remote-dns-library`) に、アダプターなしで続けず、起動時にエラーで停止する。指定しない場合は、理由を記録して続ける。`--remote-dns` が必要で、Linux 以外の接続先ではエラー ([アダプターが働かない Linux の接続先](remote-dns.md#アダプターが働かない-linux-の接続先)) |
| `--remote-dns-fallback` | なし | 無効 | Linux の接続先で、接続元が「名前がない」と答えた名前だけを、接続先の本来の `getaddrinfo` で解決する。時間切れと中継の失敗ではフォールバックしない。`--remote-dns` が必要で、Linux 以外の接続先ではエラー ([接続先の名前解決へのフォールバック](remote-dns.md#接続先の名前解決へのフォールバック)) |
| `--remote-dns-listen` | ループバックの `IP:ポート` | 無効 | A と AAAA の問い合わせに接続元経由で答える DNS サーバーをこのアドレスで動かす (例: `127.0.0.1:53`)。`--remote-dns` が必要で、Windows では必須。Linux ではアダプターの有無によらず使える ([Windows の接続先](remote-dns.md#windows-の接続先)、[アダプターが働かない Linux の接続先](remote-dns.md#アダプターが働かない-linux-の接続先)) |
| `--remote-dns-configure` | なし | 無効 | OS の名前解決を接続元経由に切り替え、終了時に元へ戻す。マシン全体に影響するため、指定前に利用者の承諾が必要。`--remote-dns-listen` は、ポート 53 のループバック アドレスにする。Linux では root が必要 ([`/etc/resolv.conf` の書き換え](remote-dns.md#etcresolvconf-の書き換え---remote-dns-configure))。Windows では昇格済みの管理者セッションが必要 ([手順 (自動設定)](remote-dns.md#手順-自動設定)) |
| `--permit-forward-local` | なし | | bridge のローカル転送と SOCKS5 による接続先からの発信を許可する ([ポート転送](port-forward.md)) |
| `--permit-forward-remote` | なし | | bridge のリモート転送による接続先のループバックでの待ち受けを許可する ([ポート転送](port-forward.md)) |
| `--forward-remote-allow-port` | `PORT` または `PORT-PORT` (カンマ区切り、複数指定可) | なし (制限しない) | リモート転送で待ち受けるポート番号を限る。`--permit-forward-remote` が必要 ([ポート転送](port-forward.md)) |

オプションは `-mcp` のように単一ハイフンでも指定できます。  
未知のオプション、型不一致の値、範囲外の値、不正な正規表現を指定した場合は、理由と短い使い方を標準エラーに出力して終了コード 2 で終了します。

### オプションを Base64 で渡す (--args-b64)

`--args-b64 STRING` (または `--args-b64=STRING`) は、空白や引用符を含む値を、途中のシェル (各 `ssh -T` の中継と接続先のログイン シェル) の種類によらず、そのまま接続先の `backscratcher` に届けるためのオプションです。`STRING` は、オプションを並べた JSON の文字列の配列 (例: `["--init-command","call \"C:\\x y\\a.cmd\""]`) を Base64 にしたもので、英数字、`-`、`_` だけからなるため、どのシェルでも引用せずに書けます。

- オプションを解析する前に、各 `--args-b64` をその位置で配列の要素に展開します。ほかのオプションとの併用と、複数の `--args-b64` の指定ができます。展開した後のコマンド ラインは、ほかのオプションと同じ規則で解析します。
- Base64 は、標準の文字 (`+`、`/`) と URL 安全の文字 (`-`、`_`) のどちらも受け付け、末尾の `=` はあってもなくても受け付けます。
- 次の場合は、誤りの 1 行と短い使い方を標準エラーに出力して終了コード 2 で終了します: Base64 として読めない、JSON の文字列の配列でない (配列でない、文字列以外の要素がある)、配列の要素に `--args-b64` (または `--args-b64=` で始まる要素) がある、`--args-b64` の後に値がない。

値の作成と確認には、接続元の `backscratcher args` を使ってください。`args` は OS によらず動き、接続先でも使えます。

```text
backscratcher args encode -- OPTION...
backscratcher args decode STRING
```

- `encode` は、`--` の後の引数を JSON の文字列の配列にし、URL 安全でパディングなしの Base64 にした文字列だけを標準出力に 1 行で出力します。`--` がない場合と、`--` の後に引数がない場合は、終了コード 2 で終了します。
- `decode` は、`STRING` を `--args-b64` と同じ規則で読み、各要素を JSON の文字列の表記 (`"..."`) で 1 行に 1 つ出力します。改行を含む値も 1 行に収まります。`--args-b64` と同じ誤りの場合は、終了コード 2 で終了します。

```console
$ backscratcher args encode -- --init-shell cmd --init-command 'call "C:\tools\setup dir\env.cmd"'
WyItLWluaXQtc2hlbGwiLCJjbWQiLCItLWluaXQtY29tbWFuZCIsImNhbGwgXCJDOlxcdG9vbHNcXHNldHVwIGRpclxcZW52LmNtZFwiIl0
$ backscratcher args decode WyItLWluaXQtc2hlbGwiLCJjbWQiLCItLWluaXQtY29tbWFuZCIsImNhbGwgXCJDOlxcdG9vbHNcXHNldHVwIGRpclxcZW52LmNtZFwiIl0
"--init-shell"
"cmd"
"--init-command"
"call \"C:\\tools\\setup dir\\env.cmd\""
```

### 入出力と終了

Table: 入出力と終了

| 項目 | 振る舞い |
|---|---|
| 標準入力 | MCP の JSON-RPC メッセージを 1 行 1 件で受信する |
| 標準出力 | MCP の JSON-RPC メッセージのみを出力する (それ以外は一切出力しない) |
| 標準エラー | 起動失敗などの診断メッセージを出力する |
| 作業ディレクトリ | 起動時のカレント ディレクトリ (SSH 経由時は通常ユーザーのホーム ディレクトリ) |
| 標準入力の終端 | 既定では SSH の切断として扱い、処理中の要求をキャンセルして終了する。`--finish-on-eof` を指定した場合は、読み取り済みの要求の応答をすべて書いてから終了する (各ツールのタイムアウトまで待つ) |
| 正常終了 | 標準入力の終端、または SIGINT・SIGTERM (Unix では SIGHUP も) 受信時 (終了コード 0) |
| 異常終了 | 応答を書いていない要求を残して標準入力の終端に達した場合は、件数を標準エラーに出力して終了コード 1 で終了する |
| 終了時処理 | 実行中の全ジョブとコマンドを停止し、ポート転送・クライアント経由 HTTP プロキシ・名前解決 (`remote-dns`) の待ち受けを閉じる (プロキシの URL ファイルおよび `remote-dns` の一時ディレクトリも削除する) |

1 つの SSH セッションが 1 つの `backscratcher` プロセスに対応します。複数のエージェントから同時接続した場合は独立したプロセスとして動作し、ジョブ等の状態は共有しません。

## 制限 (方針)

既定では、`backscratcher` は読み取り専用で動作し、接続先を変更するツールを公開しません ([読み取り専用 (既定)](#読み取り専用-既定))。`--allow-write` だけを指定した場合は、全ツールを公開し、接続ユーザーの権限で制限なく動作します。  
オプションで指定した項目のみを制限し、適用中の制限は [`sys_get_info`](tools.md#sys_get_info) の `restrictions`、トピックを省略した [`help_get`](tools.md#help_get) (`overview`) または `limits` の先頭の表、初期化応答の `instructions` でエージェントへ通知します。`policy` トピックはフラグの説明だけで、その表は付きません。制限に違反する呼び出しは実行せず、`policy:` で始まるエラーを返します。

### ツールの選択 (--tools)

ツールは次のグループに分類されます。`help_get`、`sys_get_info`、`batch_call` (`core` グループ) は常に公開されます。

Table: ツールのグループ

| グループ | ツール |
|---|---|
| `files` | `fs_list`、`fs_stat`、`fs_du`、`data_query`、`sqlite_query`、`fs_read`、`fs_edit`、`fs_write`、`fs_mkdir`、`fs_move`、`fs_copy`、`fs_symlink`、`fs_remove`、`fs_chmod`、`fs_manifest`、`fs_diff`、`archive_list`、`archive_read` |
| `search` | `search_grep`、`search_find` |
| `exec` | `exec_run`、`exec_sudo`、`job_start`、`job_read`、`job_write`、`job_stop`、`job_list`、`env_init`、`env_clear` |
| `net` | `net_request_http`、`net_exchange`、`net_check`、`net_list_listeners`、`net_list_interfaces`、`net_list_connections`、`net_get_config` |
| `admin` | `proc_list`、`proc_kill`、`svc_list`、`svc_status`、`svc_control`、`log_query`、`log_read_file`、`proc_inspect`、`disk_list`、`container_list`、`container_logs`、`sched_list`、`reg_read`、`reg_write`、`reg_delete` |

`--tools` にはグループ名、ツール名、`all`、`destructive` (変更系ツール)、`readonly` (読み取り系ツール) をカンマ区切りで指定し、左から順に評価します。先頭の `-` は除外、`+` (または接頭辞なし) は追加を表します。OS 固有ツール (`exec_sudo`、`fs_chmod`、`reg_*`) の名前は非対応 OS 上でもエラーにならず指定できます (非対応 OS では公開されません)。

Table: --tools の例

| 指定 | 公開されるツール |
|---|---|
| `all` (既定値) | 全ツール |
| `files,search` | ファイル操作・検索ツールのみ |
| `all,-admin,-exec_sudo` | 管理ツールと `exec_sudo` を除く全ツール |
| `files,exec,-fs_remove` | ファイル操作・コマンド実行ツールから `fs_remove` を除いたもの |

### 読み取り専用 (既定)

接続先は既定で読み取り専用です。`--allow-write` を指定したときだけ、接続先を変更するツールを公開します。誤った操作や、エージェントの意図しない変更を、既定で防ぐための設計です。

読み取り専用のとき、`readOnlyHint` 注釈を持たないツールを非公開にし、`transfer_push` などの書き込みの転送 (`push`、`mkdir`、`symlink`、`remove`) を `the target is read-only (started without --allow-write), so transfers cannot <op>` のエラーで拒みます。ただし `net_request_http` と `net_exchange` は次の制限付きで公開します。

- `net_request_http`: メソッドは `GET`、`HEAD`、`OPTIONS` のみ許可し、`save_to` は使用不可
- `net_exchange`: `send` は使用不可 (接続先が先に送信するデータの受信のみ)

読み取り専用で動いているとき、接続先は `initialize` の応答の `instructions` に次の案内を加えます。

- ファイルの変更、コマンドの実行、セッション環境の変更、書き込みの転送には、接続先の起動オプション `--allow-write` が必要なこと
- 回避を試みず、利用者に伝えること

`sys_get_info` の `restrictions` と、トピックを省略した `help_get` (`overview`) または `limits` の制限の表には、`Read-only (default)` の項目を示します。`policy` トピックにはこの表は付きません。

`--allow-write` を指定した場合も、`--tools`、`--allow-path`、`--confirm` などの制限は適用されます。

`--allow-write` の有無と `--tools` は MCP ツールの公開範囲の指定であり、[クライアント経由 HTTP プロキシ](client-proxy.md) と [ポート転送](port-forward.md) の通信を制限しません。ポート転送は `--permit-forward-local`、`--permit-forward-remote` を指定した場合だけ許可されます。読み取り専用の接続先でも、`--permit-forward-local` を指定するとローカル転送で接続先のサービスへ書き込めます。

`backscratcher` の初期配置、入れ替え、削除は、既定の読み取り専用でも行えます ([運用ガイドの更新](operations.md#更新))。

### 利用者の確認 (--confirm)

指定したツールの呼び出し時に MCP の elicitation で利用者に承認を求め、承認された場合のみ実行します (指定書式は `--tools` と同じ)。`destructive` は `readOnlyHint` 注釈を持たない変更系のツールすべてです。`fs_chmod` (Windows では公開しません) のほか、`fs_mkdir` や `env_clear` のように `destructiveHint` が偽のツールも含みます。

- プロトコル バージョン `2026-07-28` の MCP クライアントには、multi round-trip requests (SEP-2322) に従い確認要求 (`inputRequests`) を結果として返します。MCP クライアントが回答を添えて同一呼び出しを再送すると実行します (起動ごとの秘密鍵で署名した `requestState` により、同一ツール・同一引数と、尋ねた時点の対象の状態の再送のみを有効とします。[対象の照合](tools.md#対象の照合))。
- その他の対応プロトコル バージョンの MCP クライアントには、SDK が `elicitation/create` を送信して回答を受け取り、処理を継続します。
- 確認メッセージに載せる引数 (JSON) は約 1000 バイトまでです。超える場合は先頭と末尾を残して中間を省き、`... [N bytes omitted] ...` として省いたバイト数を示します。省かれた中間は確認の画面では見えないため、長い引数を持つ呼び出しは、必要に応じて引数を分けて確認できるようにしてください。
- MCP クライアントが elicitation 非対応の場合は実行せずにエラーを返します。
- 確認要求の発生は操作ログに `<ツール名> (confirmation requested)` として記録されます。
- [シェルからの利用](client.md#シェルからの利用-sessioncalltools) では、フォアグラウンドで起動したセッションがその端末で利用者に確認します。端末のないフォアグラウンドのセッションでは、対象のツールはエラーになります。切り離したセッションは、別の端末での `session approve` の答えを待ちます。

### ファイルの場所 (--allow-path、--allow-read-path)

ファイル パスを受け取る引数を検査します。

Table: 場所の検査の対象

| 分類 | 読み取りとして検査 | 書き込みとして検査 |
|---|---|---|
| ファイル操作 | `fs_list`、`fs_stat`、`fs_du`、`data_query`、`sqlite_query`、`fs_read`、`fs_manifest`、`archive_list`、`archive_read` の `path`、`fs_diff` の `path_a`・`path_b`、`fs_copy` の `source` | `fs_edit`、`fs_write`、`fs_mkdir`、`fs_symlink`、`fs_remove`、`fs_chmod` の `path`、`fs_move` の `source`・`destination`、`fs_copy` の `destination` |
| 検索 | `search_grep`、`search_find` の `path` | |
| ログ | `log_read_file` の `path`・`paths` (glob は、一致した各ファイルを開く前に検査) | |
| コマンド実行 | `exec_run`、`job_start`、`exec_sudo`、`env_init` の `cwd` | |
| ネットワーク | `net_request_http` の `body_file`、`net_request_http`・`net_exchange`・`net_check` の `ca_cert`、`client_cert`、`client_key` | `net_request_http` の `save_to` |

- 読み取りは `--allow-path` または `--allow-read-path` の配下で許可し、書き込みは `--allow-path` の配下のみで許可します (`--allow-read-path` のみ指定時は全パスへの書き込みを拒否します)。
- 判定前に絶対パスへ変換し、既存部分のシンボリック リンクを解決します。Windows では、ディレクトリのジャンクションも同じく解決します。許可ディレクトリ外を指すシンボリック リンクやジャンクション経由のアクセスは拒否します。
- リンク先がまだ存在しないシンボリック リンクも、書き込みでは新しいファイルがリンク先に作られるため、リンクを 1 段ずつたどった先の場所で判定します (たどる段数は 40 までです)。
- 項目そのものを変える操作 (削除、改名と移動、改名による置き換え、リンクの作成と置き換え) の書き込みは、リンクを置くディレクトリ (解決したもの) とリンクの名前で判定し、リンク先では判定しません。`fs_remove` の `path`、`fs_symlink` の `path`、`fs_move` の `source` と `destination`、`fs_copy` の `destination`、`net_request_http` の `save_to` が対象です。
    - 許可ディレクトリの外にあるリンクは、リンク先が許可ディレクトリの中でも変更できません。
    - 許可ディレクトリの中にあるリンクは、リンク先が許可ディレクトリの外でも、リンク自体を変更できます (リンク先は変わりません)。
- リンクを通る書き込み (`fs_write`、`fs_edit`、`fs_chmod` など、リンク先の内容や権限を変える操作) は、上のとおりリンク先で判定します。
- Windows では大文字・小文字を区別せずに比較します。

### コマンド (--allow-command、--deny-command)

`exec_run`、`job_start`、`exec_sudo`、`env_init` で起動するプログラムを検査します。

- `--allow-command` 指定時は、起動プログラム名 (ベース名。Windows では小文字化し `.exe` 等の拡張子を除いた名前) がいずれかの glob に一致する必要があります。`argv[0]` にディレクトリを含める場合 (`/usr/bin/git` など) は、`backscratcher` の `PATH` で同じ名前を解決したファイルと同一のファイルである場合に限り許可します (`/tmp/git` や `./git` は拒否します)。
- `command` (シェル コマンド ライン) を使用する場合は、シェル自体 (`sh`、`bash`、`cmd`、`powershell`、`pwsh`) が許可されている必要があります。シェルを許可するとシェル経由で任意のプログラムを起動できるため、実行プログラムを絞る場合はシェルを許可せず、`argv` を使用させてください。
- `exec_sudo` には `sudo` と `sh` の両方の許可が必要です。
- Linux では、管理ツールにも適用します。`svc_list`、`svc_status`、`svc_control` は `systemctl`、`log_query` は `journalctl`、`source` が省略、`all`、`systemd` のいずれかの `sched_list` は `systemctl`、`sudo` を指定した `proc_kill` は `kill` を起動するため、これらのプログラムの許可が必要です。`sudo` を指定した呼び出しでは、`sudo` の許可も必要です (root で実行している場合は `sudo` を起動しないため不要です)。ユニット名は `--` の後に渡します。
- Windows の管理ツールで対象になるのは `log_query` と `sched_list` です。`log_query` は `wevtutil`、`source` が省略、`all`、`windows` のいずれかの `sched_list` は `schtasks` を起動するため、これらのプログラムの許可が必要です。
- `--deny-command` はコマンド ライン (`argv` の場合は空白連結文字列) が正規表現に一致する呼び出しを拒否します (表記変更で回避可能なため、誤操作防止用です)。検査するのは起動するコマンドだけで、シェルへの標準入力 (`stdin`) や実行中のジョブへの入力 (`job_write` の `input`) は検査しません。

### ネットワークの宛先 (--allow-host)

`net_request_http` (リダイレクト先を含む)、`net_exchange`、`net_check` の接続先を検査します。

Table: --allow-host の書き方

| 書式 | 意味 |
|---|---|
| `localhost`、`*.internal` | ホスト名の glob (全ポート許可) |
| `api.internal:443`、`*:80` | ホスト名とポートの glob |
| `10.0.0.0/8`、`10.0.0.0/8:5432` | CIDR 範囲 (ホスト名指定時は解決された全 IP アドレスが範囲内であること) |
| `unix:/var/run/*.sock` | Unix ドメイン ソケット パスの glob |

CIDR 範囲だけで許可された宛先は、名前の検査に加えて、直接接続する直前に実際に接続する IP アドレスも検査します。名前解決の結果が検査の時点と接続の時点で異なっても (DNS リバインディングなど)、範囲外のアドレスへは接続しません。ホスト名の規則に一致した宛先は、`--deny-private` を指定しない限り、接続するアドレスを制限しません。

環境変数、クライアント経由のプロキシ、または `proxy` 引数のプロキシを経由する `net_request_http` では、要求先のホスト名を接続先の名前解決の結果と照合します。環境変数とクライアント経由のプロキシへの接続そのものは検査しませんが、`proxy` 引数の URL は `--allow-host` の対象です。`unix_socket`、`connect_to`、`proxy` が `none` の要求は直接接続です。プロキシが解決して接続するアドレスは検査しません。

拒否範囲 (`--deny-private`) があり、そのホスト名を接続先で解決できないとき (名前解決の失敗、またはアドレスが空の応答) は、`--deny-unresolved` を指定していれば拒否し、エラーは `cannot resolve <ホスト> locally to check it against the denied ranges (--deny-unresolved); the upstream proxy would resolve it` です。指定していなければ要求を渡し、操作ログの `tool_call` の `result.reason` に `unresolved: denied ranges not checked` を記録します (ツールの応答には含めません)。リテラルの IP アドレスはこの扱いには入りません。`--deny-private` がなければ `--deny-unresolved` は何もしません。リダイレクト先も同じ検査をします。解決できないまま要求を渡した宛先が複数ある場合は、最後の宛先についての `result.reason` を記録します。

接続先側のポート転送 (`forward_open` と SOCKS5) の宛先にも直接接続の検査を適用します。この検査で拒否した接続は、名前で拒否した場合と同じく「許可されていない」(`not_allowed`、SOCKS5 の応答は 0x02、操作ログは `denied`) として報告します。

`--deny-private` (値なし) は既定で無効です。指定すると、ループバック、リンク ローカル (インスタンス メタデータ サービスを含む)、プライベート、未指定アドレス (`0.0.0.0/8`、`::/128`) への接続を拒否します。対象はネットワーク ツール (`net_request_http` のリダイレクト先を含む、`net_exchange`、`net_check`) と、接続先から発信するローカル転送および SOCKS5 です。許可したホスト名でも、解決したアドレスのどれか、または実際に接続するアドレスが次の範囲に入れば拒否します。拒否は許可より優先します。IPv4 射影の IPv6 アドレス (`::ffff:10.0.0.1` など) は射影を外し、IPv6 のゾーン ID (`fe80::1%eth0` など) は除いてから比較します。

Table: --deny-private が拒否する範囲

| CIDR |
|---|
| `127.0.0.0/8` |
| `::1/128` |
| `169.254.0.0/16` |
| `fe80::/10` |
| `10.0.0.0/8` |
| `172.16.0.0/12` |
| `192.168.0.0/16` |
| `fc00::/7` |
| `0.0.0.0/8` |
| `::/128` |

既定では、これらの範囲 (ループバックを含む) への接続も、閉鎖網の固定 IP への接続も拒否しません。`exec_run` などで起動した子プロセスの接続は、このオプションでは制限しません。有効なときは `sys_get_info` の最上位に `deny_private` を `true` で出力します。無効なときはこの項目を出力しません。

### 環境変数 (--unset-env)

`exec_run`、`job_start`、`exec_sudo`、および管理ツールが起動する子プロセスから、指定した glob に一致する環境変数を除外します (例: `--unset-env 'AWS_*,*TOKEN*'`)。`env_init` の初期化プロセスにも適用し、セッション環境に取り込まれた変数も後続の子プロセスへ渡す前に除外します。ツール引数の `env` で明示指定された変数はそのまま渡されます。環境の適用順は [環境変数と標準入力](development.md#環境変数と標準入力) を参照してください。

### 伏せ字 (--redact、--redact-pattern)

ツール結果の全文字列 (`structuredContent` と `content`) から機密情報パターンを検出し、`[REDACTED]` に置換します。

Table: 伏せ字にする形

| 種別 | 対象パターン例 |
|---|---|
| 秘密鍵 PEM | `-----BEGIN ... PRIVATE KEY-----` から `-----END ... PRIVATE KEY-----` までの本文 |
| 認証ヘッダー | `Authorization: Bearer ...` |
| キーと値のペア | `password=...`、`api_key: ...`、`DB_PASSWORD=...`、`"token": "..."` の値部分 |
| URL 認証情報 | `https://user:password@host` のパスワード部分 |
| 既知トークン | AWS アクセス キー ID、GitHub・Slack トークン、`sk-...`、JWT |

`--redact-pattern` で追加の正規表現を指定できます (`--redact` 単独指定なしでも有効)。  
`fs_read` の `content_encoding: base64` は、呼び出しの経路 (直接、`bridge`、`session`) によらず、読み取った範囲の内容が伏せ字のパターンに一致する場合に拒否します。base64 では伏せ字にできないためです。`--max-output` の上限も同様に適用します。この検査で防げない場合は [制限の限界](#制限の限界) を参照してください。  
伏せ字化されたファイル内容をそのまま `fs_write` で書き戻すと `[REDACTED]` がファイルに書き込まれるため、`help_get` の `policy` トピックでエージェントに注意喚起しています。

### 制限の限界

これらの制限はツール引数に対する検査であり、OS の権限境界ではありません。

- `exec` グループを公開している場合、起動されたコマンドはファイルやネットワークへ直接アクセスできます。アクセス範囲を厳密に制限するには `--tools` で `exec` を除外するか、`--allow-command` で実行可能プログラムを限定してください。
- `--allow-command` を指定すると、`env` 引数と `env_init` による `PATH` などの変更を拒否します ([許可コマンドと環境変数](operations.md#許可コマンドと環境変数))。`exec_run` と `job_start` は起動時の `PATH` (`--init-command` による変更を含む) を使い、`argv[0]` がその `PATH` で見つかるファイルと違う場合は実行しません。ただし、許可したプログラムがさらに起動するプログラムは検査しません。
- `--deny-command` は、起動するコマンドの文字列だけを検査するため、権限境界として使わないでください ([コマンド](#コマンド---allow-command--deny-command))。
- 伏せ字は、結果の文字列に対するパターン照合です。`fs_read` の base64 読み取りは内容が一致するときに拒否しますが、`offset` と `max_bytes` でパターンを分割した読み取りや、`exec_run` で内容を変換して出力する方法は防げません。
- 強制力のある権限境界が必要な場合は、`backscratcher` を最小権限の専用 OS ユーザーで実行してください ([運用ガイド](operations.md) を参照)。

## MCP サーバーとしての振る舞い

Table: MCP サーバーの仕様

| 項目 | 内容 |
|---|---|
| 通信方式 | stdio (改行区切り JSON-RPC 2.0) |
| プロトコル バージョン | `2024-11-05`、`2025-03-26`、`2025-06-18`、`2025-11-25`、`2026-07-28` (MCP クライアントの要求に応じて選択) |
| サーバー名 | `backscratcher` |
| 機能 (capabilities) | `tools`、`resources`、`prompts`、`completions`、`logging` (`prompts` は調査の手順を 1 つ以上登録した場合だけ) |
| 進捗通知 | 対応 (下の進捗通知の表を参照) |
| キャンセル処理 | `notifications/cancelled` 受信時に要求処理を中断し、実行中コマンドをプロセス ツリーごと強制終了 |
| 利用者確認 | `--confirm` 対象ツールで elicitation を使用 ([利用者の確認](#利用者の確認---confirm)) |
| 受信メッセージ上限 | 1 メッセージあたり 16 MiB |
| 使用 SDK | [modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk) v1.9.1 |

`notifications/progress` は、リクエストに `progressToken` がある呼び出しだけが送ります。対象の呼び出しは、次の 2 つの表と、その間の段落のとおりです。多くの通知は約 1 秒に 1 回です。`total` が 0 より大きいときだけ、MCP クライアントは完了率 (`progress` / `total`) を示せます。接続先のツールと `bridge` の転送は、別の表です。

Table: 接続先の進捗通知

| ツール | 条件 | `progress` の意味 | `total` の意味 |
|---|---|---|---|
| `exec_run`、`exec_sudo` | コマンドの実行中 | 経過秒数 | 0 |
| `job_read` | `wait_sec` で待っている間 (`wait_sec` がなければ通知しない) | 経過秒数 | 待機の秒数 |
| `fs_copy` | コピーの間 | コピーしたバイト数 | コピーの前に数えた通常ファイルの合計バイト数 |
| `net_request_http` | `save_to` へ保存している間 | 受信したバイト数 | `Content-Length`。長さが分からないときは 0 |
| `log_query` | ログを読んでいる間 | 読んだ件数 | 0 |
| `search_grep` | 検索の間 | 通知の回数 | 0 (`message` に走査したファイル数がある) |
| `search_find`、`fs_manifest` | 走査の間 | 訪れた件数 | 0 |
| `archive_list`、`archive_read` | エントリを読んでいる間 | エントリ数 | 0 |
| `log_read_file` | ログ ファイルを読んでいる間 | 読んだ行数 (`message` は `file <番号> of <総数>: <パス>`。`merge` で読んでいる途中は `reading log files`) | 0 |
| `env_init` | 初期化コマンドの実行中 | 経過秒数 | 0 |

`exec_run`、`job_start`、`env_init`、`env_clear` は、起動時の初期化 (`--init-command`) の完了を待つ間も、経過秒数を `progress` にし、`total` は 0 です。

Table: bridge の転送の進捗通知

| ツール | 条件 | `progress` の意味 | `total` の意味 |
|---|---|---|---|
| `transfer_push`、`transfer_pull` | 転送の間 | 転送したバイト数 | ファイルの合計バイト数 |

### エージェントへの案内

エージェントが外部ドキュメントを参照せずに MCP の情報だけで利用できるよう、4 層で案内を提供します。

Table: エージェントへの案内

| 層 | 内容 | 取得タイミング |
|---|---|---|
| 初期化応答の `instructions` | 接続先ホスト名、OS・アーキテクチャー、作業ディレクトリ、既定シェル・文字コード、出力上限・タイムアウト、公開ツールの選択方法、各呼び出しが独立プロセスである旨、ビルド ツール環境を取り込む `env_init` の案内、および適用中の制限 | 接続時 |
| ツールの `title`・`description` | ツールの役割、使用場面、併用するツール | `tools/list` 取得時 |
| 入出力スキーマの `description` | 各引数の意味、既定値、分割読み取りの継続方法 | `tools/list` 取得時 |
| [`help_get`](tools.md#help_get) ツールとリソース | トピック別の手順、引数例、Windows の注意点、各種上限 | 必要に応じた呼び出し時 |

案内文とエラー メッセージはエージェント向けに英語で記述し、エラー発生時に次の対処を判断できる情報 (例: `fs_edit` で複数箇所に一致した際の行番号と `replace_all` の案内) を含めます。`help_get` の内容は MCP リソース (`backscratcher://help/<topic>`、`text/markdown`) としても公開します。

### 調査の手順 (Prompts)

接続先は、よくある調査の手順を MCP の Prompts として登録します。本文は英語で、どの読み取りのツールをどの順で、どの引数で使うかを書いた 1 つのメッセージ (`user`) です。

Table: 調査の手順

| 名前 | 引数 | 使うツール (順に) |
| --- | --- | --- |
| `investigate_high_cpu` | `pid` (任意。1 以上の整数。既定は CPU の使用率の最も高いプロセス) | `sys_get_info`、`proc_list`、`proc_inspect` |
| `investigate_disk_full` | `path` (任意。既定は接続先のルート: Windows は `%SystemDrive%\`、それ以外は `/`) | `disk_list`、`fs_du`、`search_find` |
| `investigate_network` | `host` (必須)、`port` (任意。1 から 65535) | `net_get_config`、`net_list_interfaces`、`net_check`、`net_list_connections`、`net_list_listeners` |
| `investigate_service_failure` | `service` (必須)、`since` (任意。既定は `1h`。補完の候補は `15m`、`1h`、`24h`。`log_query` の `since` と同じ書式) | `svc_status`、`log_query`、`svc_list` |

- 使うツールが 1 つでも公開されていない場合 (`--tools`、OS にないツール) は、その手順を登録しません。手順は読み取りのツールだけを使うため、既定の読み取り専用でも 4 つとも登録します。
- 引数の値は、1 行で 255 バイト以下、制御文字とバッククォートを含まないものに限ります。必須の引数がない場合、数値の引数が範囲の外の場合、`since` を読めない場合は、`prompts/get` がエラーを返します。

### ファイルの Resource Template

`fs_read` (`files` のグループ) を公開している場合、接続先は Resource Template `backscratcher://file/{path}` を登録します。`{path}` は絶対パスで、英数字と `-._~` 以外の文字 (`/`、`:`、`\`、空白、非 ASCII を含む) を `%XX` (UTF-8 のバイトごと) にエスケープします (例: `backscratcher://file/%2Fetc%2Fhostname`、`backscratcher://file/C%3A%5CWindows%5Cwin.ini`)。Windows のパスは `C:/...` と `C:\...` のどちらでも構いません。

- 読み取りは `fs_read` と同じ処理を通します: ポリシーの読み取りの検査 (`--allow-path`、`--allow-read-path`)、通常のファイルだけを読む検査 (開く前と、開いた後の 2 回)、出力の上限 (`--max-output`)、伏せ字 (`--redact`、`--redact-pattern`)、操作ログ。
- `--confirm` で `fs_read` が確認の対象の場合は、読み取りを拒否します (Resources には確認の往復がないため)。この場合は、`fs_read` ツールを呼び出してください。
- 返す本文 (出力の上限まで。UTF-8 の BOM は除く) が UTF-8 として妥当で NUL を含まないファイルは `text` で返します。不正なバイトを含むファイルなど、それ以外のファイルは `blob` (base64) で返します。判定は、ファイルを 1 回だけ開いて読んだバイトで行います。
- 本文の末尾で途切れた文字は、続きを最大 3 バイト読んで確かめます。ファイルの末尾で途切れた文字を含むファイルは `blob` にします。
- MIME の種類は、拡張子の固定の表から決めます (`.json` は `application/json`、`.md` は `text/markdown` など)。`text` で返すファイルでは、テキストでない種類や表にない拡張子を `text/plain` にします。`blob` で返すファイルでは、表にない拡張子を `application/octet-stream` にします。
- 伏せ字を設定している場合、`blob` の内容が伏せ字のパターンに一致するときは、`fs_read` の `content_encoding: base64` と同じく読み取りを拒否します。
- 出力の上限で切れた場合は、内容に行を加えずに、結果と内容の `_meta` に `truncated: true` を入れます。続きを読むには、`fs_read` で `offset` を指定してください。
- 存在しないパスは「Resource が見つからない」(`-32002`) のエラー、ディレクトリ、通常のファイルでないもの、相対パス、ポリシーで拒否したパスは理由を書いたエラーを返します。
- 操作ログには、`tool` を `resources/read`、`args` を URI として記録します。

### 補完 (Completions)

接続先は `completion/complete` に答えます。

Table: 補完の候補

| 参照 | 引数 | 候補 |
| --- | --- | --- |
| `ref/resource` の `backscratcher://file/{path}` | `path` | 値の最後の区切り (`/`、Windows は `\` も) までをディレクトリとして読み、名前が残りで始まる項目 (名前の順)。ディレクトリ (ディレクトリへのリンクを含む) には末尾に区切りを付ける。ポリシーで読めない項目は返さない。最大 100 件で、超える場合は `hasMore` を `true` にする。候補はエスケープしないパス |
| `ref/prompt` の `investigate_service_failure` | `since` | `15m`、`1h`、`24h` のうち、値で始まるもの |

- ディレクトリを読めない場合、値が絶対パスでない場合、`fs_read` を公開していない場合は、候補なしです。Windows では名前の大文字と小文字を区別しません。
- ほかの引数は候補なしです。

### ログの通知

接続先は、次の事象を `notifications/message` で通知します。`logger` は `backscratcher`、`data` は `event` (事象の種類)、`tool` (ツールの名前。Resource の読み取りは `resources/read`、事象によっては空)、`message` (英語の短い説明) を持つオブジェクトです。値には伏せ字 (`--redact`、`--redact-pattern`、クライアント経由プロキシの資格情報) を適用します。

Table: ログの通知

| 事象 | `event` | 水準 | 送り先 |
| --- | --- | --- | --- |
| ポリシーによる拒否 (ツールの呼び出し、Resource の読み取り) | `policy_denied` | `warning` | 要求のセッション |
| 出力の上限への到達 (結果の `truncated` が真、Resource の `_meta.truncated`) | `output_limit` | `info` | 要求のセッション |
| 伏せ字の適用 (結果、エラーの文、Resource の内容のどこかを伏せた) | `redaction` | `info` | 要求のセッション |
| remote-dns の不調 (アダプターを使えない、中継した問い合わせの失敗) | `remote_dns` | `warning` | すべてのセッション |
| ジョブの異常な終了 (0 以外の終了コード、シグナル、`timeout_sec` での停止) | `job_abnormal_end` | `warning` | すべてのセッション |

- MCP クライアントが `logging/setLevel` で水準を設定するまでは送りません。設定した水準より低い通知も送りません。プロトコル `2026-07-28` の要求が `_meta` に水準 (`io.modelcontextprotocol/logLevel`) を持つ場合、その要求の中の事象はその水準で絞ります。
- 同じ種類の事象は 10 秒に 1 回までです。間に起きた同じ種類の事象は通知しません (操作ログには記録します)。
- アダプターを使えない remote-dns は、MCP クライアントが水準を設定した時点で通知します。`bridge` を経由する場合は、`bridge` が `dns_status` の `notice` と同じ内容を、MCP クライアントのセッションごとに、最初に水準を設定した時点で 1 回通知します。
- セッションの終了で止めたジョブは通知しません。

## 操作ログ

`backscratcher` は、ツールの呼び出しと、プロキシとポート転送の通信を、接続先のログ ファイルへ 1 行 1 件の JSON Lines 形式で記録します。

### 保存先

Table: 操作ログの既定の基準パス

| OS | 既定の基準パス |
|---|---|
| Linux | `$XDG_STATE_HOME/backscratcher/audit.log` (`XDG_STATE_HOME` 未設定時は `~/.local/state/backscratcher/audit.log`) |
| Windows | `%LOCALAPPDATA%\backscratcher\audit.log` |

ログは接続先のローカル日付ごとに `<基準名>-YYYY-MM-DD<拡張子>` (例: `audit-2026-10-31.log`) へ出力されます。

- 当日分に加えて新しい順に 5 日分を保持し、それより古い `<基準名>-YYYY-MM-DD<拡張子>` と、同じ日の連番 (`<基準名>-YYYY-MM-DD.1<拡張子>` から `.5` まで) を、起動時および日付切り替え時に自動削除します (日付なし `audit.log` は削除対象外です)。削除に失敗したファイルは、次の日の削除でやり直します。
- `--log-max-bytes` は、当日のファイルの大きさの上限です。既定は `52428800` (50 MiB) です。`0` は大きさの上限なしです。負の値は起動時に拒否します (`log-max-bytes must not be negative`)。
- 上限が 0 より大きく、空でない当日のファイルに次のレコードを追加すると上限を超えるとき、同じ日の連番へ切り替えます。`.5` を削除し、`.4` から `.1` までの番号を 1 つずつ増やしてから、現在のファイルを `.1` へ移します (例: `audit-2026-10-31.1.log`)。リネームに失敗した場合 (別プロセスが同時に切り替えている、Windows でファイルが開かれているなど) は、そのレコードを当日の現在のファイルへ追記します。
- ディレクトリがない場合は、所有者だけが使えるディレクトリを作ります (Unix では権限 `0700`、Windows では所有者だけの DACL)。すでにあるディレクトリは検査するだけで、権限は変えず、起動も拒否しません。所有者以外が使える場合は、標準エラーに `warning: audit log directory is not private` を出力します。
- 新しく作るログ ファイルは Unix では権限 `0600` で開き、続けて所有者だけに制限します (Windows では所有者だけの DACL)。すでにあるファイルは ACL を書き換えずに追記します。
- 1 レコードごとにオープン・追記・クローズするため、複数セッションで同時に書き込んでも行が混在しません。
- 起動時にログ ファイルを開けない場合、`backscratcher` は起動に失敗します。記録が不要な場合は `--no-log` を指定してください。
- 書き込みに失敗してもツール呼び出しは失敗しません。標準エラーへ `warning: audit log write failed: ...` を 1 分に 1 回まで出力します。

### 形式

すべてのレコードは `time`、`level`、`msg` に加え、そのプロセスの `session_id` (16 バイトを 16 進 32 文字にしたもの。乱数を得られない場合は時刻から作った同じ長さの値) と `pid` (プロセス ID) を持ちます。

```json
{"time":"2026-10-30T08:15:42.42+09:00","level":"INFO","msg":"tool_call","session_id":"0123456789abcdef0123456789abcdef","pid":4242,"tool":"fs_read","call_id":7,"args":{"path":"/nonexistent"},"duration_ms":0,"is_error":true,"error":"open /nonexistent: no such file or directory"}
```

Table: 操作ログの記録

| msg | 記録タイミング | フィールド |
|---|---|---|
| `server_start` | 起動時 | `version`、`uid`、`user` (ユーザー名を取得できた場合。できない場合は数値の `uid` のみ)、`ssh_connection` (`SSH_CONNECTION` がある場合だけ) |
| `session_init` | MCP クライアントを識別できた最初の要求のあと (1 回) | `client_name`、`client_version`。`server_start` には付けない |
| `tool_call` | ツール呼び出しの完了時 (ポリシー拒否、および `<ツール名> (confirmation requested)` を含む)。ファイルの Resource の読み取りは `tool` が `resources/read`、`args` が URI | `tool`、`call_id`、`args`、`duration_ms`、`is_error`、`error` (エラー時)、`result` (下の要約があるとき) |
| `server_stop` | 終了時 | `error` (正常終了時は `<nil>`) |
| `session_env_init` | 起動時の初期化または `env_init` の完了時 | `source` (`startup` / `env_init`)、`shell`、`result` (`applied` / `failed`)、適用時は `added`、`changed`、`removed` (変数名の配列)、失敗時は `reason`。値と起動時の初期化のコマンドは記録しない |
| `session_env_clear` | `env_clear` 完了時 | `cleared`、`variables` (消去した変数の数) |
| `proxy_connect` | クライアント経由プロキシの 1 つの要求 (HTTP の要求または `CONNECT`) の接続の結果 | `kind` (`http` / `connect`)、`host`、`port`、`result` (`allowed` / `denied` / `failed`)、`reason` (`proxy_status` の `reason` と同じ固定の文字列。インターネット向けプロキシ経由で宛先名を接続元で解決できず、拒否範囲を検査せずに通したときは `unresolved: denied ranges not checked`)、`stream_reused` (HTTP の要求だけ。保持していたストリームを使った要求は `true`)。パス、クエリ、ヘッダー、本文、認証情報は記録しない |
| `proxy_auth_failed` | クライアント経由プロキシの認証の失敗 (最初の 1 件は直ちに、以降は 1 分ごとと接続の終了時にまとめて記録) | `count` (まとめた失敗の件数)。要求された宛先は記録しない |
| `remote_dns_limit` | remote-dns の問い合わせを同時に処理する数の上限 (64) と、チャネルのストリームの上限による接続先での拒否 (最初の 1 件は直ちに、以降は 1 分ごとと接続の終了時にまとめて記録) | `count` (まとめた拒否の件数)。問い合わせたホスト名は記録しない |
| `remote_dns_adapter_unavailable` | Linux の接続先でアダプターを用意できず、アダプターなしで続けるとき (1 回) | `reason` (理由)、`inactive` (`--remote-dns-listen` もなく、何も中継されない場合は `true`) |
| `remote_dns_note` | Linux の `--remote-dns-configure` が `/etc/resolv.conf` を元へ戻した結果、または戻さなかった理由 (ほかから変えられていた場合、強制終了後の片付け) | `message` |
| `remote_dns_lookup` | remote-dns の問い合わせ 1 件の結果 | `name`、`family` (`any` / `ipv4` / `ipv6`)、`result` (`resolved` / `not_found` / `failed` / `denied`)、`reason` (`dns_status` と同じ固定の文字列。中継できなかった場合は `failed` と `lookup failed`)。解決したアドレスは記録しない |
| `forward_connect` | ローカル転送または SOCKS5 の 1 つの接続の結果 | `direction` (`local` / `socks`)、`forward_id`、`host`、`port`、`result` (`allowed` / `denied` / `failed`)、`reason` |
| `forward_listen` | リモート転送の待ち受けの開始の結果 | `forward_id`、`address`、`result` (`ok` / `denied` / `failed`)、`reason` |
| `forward_unlisten` | リモート転送の待ち受けの終了時 | `forward_id`、`address` |
| `transfer_manifest`、`transfer_pull`、`transfer_push`、`transfer_stat`、`transfer_mkdir`、`transfer_symlink`、`transfer_remove` | 接続先の転送ストリームの 1 操作の完了時 | `path`、`bytes`、`duration_ms`、`result` (`ok` / `interrupted` / `error`)、`sha256` (ある場合)、`error` (失敗時)。`call_id` は付かない |

`tool_call` の `call_id` は、そのプロセスの呼び出しごとに 1 から 1 ずつ増えます。確認を MCP クライアントへ返した呼び出しは、`tool` を `<ツール名> (confirmation requested)` として、その `call_id` で記録し、`result` は付けません。MCP クライアントが答えを付けて送り直した呼び出しは別の呼び出しであり、新しい `call_id` を受けます。どちらも同じ `session_id` です。同じ呼び出しの中で確認が終わった場合は、実行のレコードだけを記録します。

`result` は、呼び出しがエラーを返さず、出力が短い要約を持つときだけ付けます。

Table: result に記録する項目

| ツール | 項目 |
|---|---|
| `exec_run`、`exec_sudo`、`env_init` | `exit_code`。時間切れのときは `timed_out`、キャンセルのときは `cancelled` も付ける |
| `net_request_http` | `status`。解決できない宛先名をプロキシへ渡したときは `reason` (`unresolved: denied ranges not checked`) も付ける |
| `fs_write` | `bytes_written` |
| `fs_edit` | `replacements` |
| `fs_du` | `bytes`、`files`、`dirs` |
| `fs_diff` | `identical`、`hunks` |
| `data_query` | `format`、`count` |
| `sqlite_query` | `count` |
| `archive_list` | `format`、`entries` (返した件数)、`total_entries` |
| `archive_read` | `lines_returned`、`decompressed_bytes` |
| `log_read_file` | `files_scanned`、`matches` (件数) |
| `sched_list` | `jobs` (件数)、`warnings` (件数) |
| `container_list` | `containers` (件数)、`runtime` |
| `container_logs` | `lines` (行数) |

表にないツール (`job_start`、`proc_kill`、`svc_*`、`log_query`、`disk_list` など) の `tool_call` には `result` を付けません。`env_init` が変えた変数の名前は `session_env_init` の側に記録します。

### 記録しない値

`args` にはツール引数が記録されますが、機密保護とログ肥大化防止のため次のフィールドはマスクされます。

Table: 操作ログで置き換える値

| ツール | 引数 | 記録される値 |
|---|---|---|
| `exec_run`、`job_start`、`exec_sudo` | `stdin` | `<N chars>` |
| `exec_run`、`job_start` | `env` の値 (名前は記録) | `<N chars>` |
| `exec_sudo` | `password` | `<redacted>` |
| `job_write` | `input` | `<N chars>` |
| `fs_edit` | `old_string`、`new_string` (`edits` 内も含む) | `<N chars>` |
| `fs_write` | `content` | `<N chars, sha256 ...>` |
| `reg_write` | `data` | `<N bytes, sha256 ...>` |
| `net_request_http` | `body`、および `headers` のうち `Cookie` と、名前に `token`、`key`、`secret`、`auth`、`password`、`passwd`、`session`、`credential`、`jwt`、`api-key` を含むもの (大文字と小文字は区別しない。`Authorization`、`Proxy-Authorization`、`X-Api-Key` など) の値 | `<N chars>` |
| `net_request_http` | `url` と `proxy` のユーザー情報 (`user:password@`) | `scheme://***@` |
| `net_request_http` | `url` のクエリのうち、名前に `token`、`key`、`secret`、`pass`、`password`、`auth`、`sig`、`signature`、`credential`、`session` を含むもの (大文字と小文字は区別せず、パーセント復号した名前で判定) の値 | `***` (名前と、それ以外のクエリ、URL の残りのバイト列はそのまま) |
| `net_check` | `targets` の URL のユーザー情報 | `scheme://***@` |
| `net_exchange` | `send` | `<N chars>` |

上の置き換えのあと、`--redact` または `--redact-pattern` のパターンがある場合、またはクライアント経由プロキシを使っている場合は、ツール出力と同じ伏せ字を操作ログにも適用します。対象はイベントのメッセージ、属性、`args`、`result`、エラー文字列です。プロキシを使っているときは、その資格情報もマスクします。パターンもプロキシもない場合は、この追加の伏せ字は使いません。

`command` と `argv` はそのまま記録されます。`net_request_http` の URL も、上のユーザー情報とクエリの値以外はそのまま記録されます。パスワードやトークン等の機密値はコマンド ラインや URL に含めず、`stdin` や `headers` 等で渡してください。

## 呼び出しの失敗と再試行

`backscratcher call TOOL --json-errors` は通常の進捗とログを抑えます。`--json-errors=1` や `--json-errors=true` でも有効にできます。`--` の後や別のオプションの値にある `--json-errors` は出力形式を変えません。

単一の失敗や実行前の失敗は、標準エラーに `error`、`code`、`retry` を持つ JSON を 1 行だけ出力します。複数の事前検査の詳細は `sessions` に入ります。実行後の個別失敗は、標準出力のセッションごとの値に含めます。`--field` は成功時の値に、`--pretty` は標準出力に適用します。終了コードは変わりません。`exec_run` 内のコマンドの終了コードは結果の `exit_code` で確認します。

MCP の `isError` では `_meta` の `backscratcher/error`、捕捉可能な JSON-RPC エラーでは `data` の同じキー、`batch_call` では失敗した各項目に `code` と `retry` が入ります。`retry=yes` は再接続中や、実行数の上限 (`--max-exec`、`--max-jobs`) への到達など、実行前の一時的な拒否で、回復後に再送できる場合です。`no` は入力や権限、対象の再確認が必要です。`unknown` は送信後の切断などで再送の安全性が不明なため、まず実行状態を確認してください。自動再送はしません。

Table: 原因コード

| コード | 意味 |
| --- | --- |
| `INVALID_ARGUMENT` | 引数不正、または対象の種類や状態に合わない指定 (既存のファイルへの新規作成、編集箇所の不一致など) |
| `TOOL_DISABLED` | 公開設定による除外 |
| `UNSUPPORTED_OS` | OS が非対応 |
| `POLICY_DENIED` | 操作制限による拒否 |
| `RECONNECTING` | 再接続中 |
| `DISCONNECTED` | 接続喪失 |
| `TIMEOUT` | 時間切れ |
| `FILE_CHANGED` | ファイルの照合不一致 |
| `TARGET_NOT_FOUND` | 対象なし |
| `OUTPUT_LIMIT` | 出力上限による失敗 |
| `UNKNOWN` | 原因不明、またはほかのコードに当てはまらない失敗 (実行数の上限、空き容量の不足など) |

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 原因と再試行の伝達 | 検証済 | 自動テスト (WSL、Oracle Linux 8.10、amd64、glibc 2.28、Go 1.27.5) |
| 既定の読み取り専用 (`--allow-write` なしでの変更系ツールの非公開、書き込みの転送のエラー、`net_request_http` と `net_exchange` の制限、`instructions` の案内、`restrictions` と `help_get` の表示)、`--allow-write` でのツールの公開と `--tools`・`--allow-path`・`--confirm` との組み合わせ | 検証済 | 自動テスト (`go test ./cmd/backscratcher ./internal/policy ./internal/server ./internal/transfer ./internal/bridge`)。Linux (amd64) |
| 全パッケージの単体・結合テスト (起動オプション、ポリシー、ツール、セッション環境、操作ログ、bridge、session、CLI) | 検証済 | 自動テスト (`go test ./...`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)。`ubuntu-latest` は `-race` を含む) |
| `--deny-private` (既定は制限しない)、操作ログの `session_id` と `pid`、`call_id`、`result`、`--log-max-bytes` による当日の切り替え、所有者だけのファイル権限 | 検証済 | 自動テスト (`go test ./internal/policy ./internal/audit ./internal/server ./internal/tools`)。CI の行列は上の行と同じ |
| パスワードが必要な `exec_sudo`、systemd システム ユニットの `svc_control` | 検証済 | CI (GitHub Actions)。`exec_sudo` は `ubuntu-latest` (sudo-rs) と `ubuntu-24.04` (従来の sudo)、`svc_control` は `ubuntu-latest` |
| Windows 固有機能 (ConPTY、Windows サービス、イベント ログ、レジストリ、DACL) | 検証済 | CI (GitHub Actions の `windows-latest`、Windows Server 2025) および Windows 11 (amd64) 実機・仮想マシン |
| macOS での `bridge` および接続元のサブコマンドの自動テスト | 検証済 | CI (GitHub Actions の `macos-latest` (`macos-26-arm64`、arm64) と `macos-26-intel` (amd64 の macOS)) |
| macOS 実機での SSH 接続 (自動テスト以外) | 未検証 | なし |
| arm64 の Linux への SSH 経由の接続 (CI の `ubuntu-24.04-arm`、Oracle Linux 10 のコンテナーの sshd、OpenSSH 9.9p1) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`)。`ubuntu-24.04-arm` の Docker Engine で動かす Oracle Linux 10.3 のコンテナーの sshd (OpenSSH 9.9p1) に、ランナーの OpenSSH 9.6p1 のクライアントから `127.0.0.1` に公開したポートで接続。connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh` の実行と、`session start` 経由の `sys_get_info` (アーキテクチャーが `arm64`)、`exec_run`、`fs_write` と `fs_read`、`transfer_push` (1 MiB、SHA-256 の一致)、`env_init` (次の `exec_run` への反映)、`forward_open` のローカル転送、クライアント経由の HTTP プロキシ (コンテナーの `curl` から接続元の待ち受けへの 1 回の要求と、`proxy_status` のイベント)、`--remote-dns` での `getaddrinfo` (`getent ahosts`) と `dns_status`。`ubuntu-latest` (amd64) でも同じ手順を実行 |
| Windows Server 2025 への SSH 経由の接続 (CI の `windows-latest`、同じランナーの sshd、OpenSSH_for_Windows 9.5p2) | 検証済 | CI (`ssh-windows` ジョブの `ssh-windows.test.sh`)。`windows-latest` (Windows Server 2025 Datacenter、10.0.26100.33828) で OpenSSH のサーバー (OpenSSH_for_Windows 9.5p2) を起動し、ランナーの管理者ユーザーのテスト用の鍵を `administrators_authorized_keys` に登録して、同じランナーの Git for Windows の bash から、Git for Windows の OpenSSH のクライアント (OpenSSH 10.6p1) で `127.0.0.1` に接続。sshd の既定のシェル (`DefaultShell`) を、未設定 (cmd)、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash の順に変え、それぞれで connect スキルの `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh`、`uninstall.sh` の実行と、`session start` 経由の `sys_get_info`、`exec_run`、`fs_write` と `fs_read`、`env_init` (次の `exec_run` への反映)、`forward_open` のローカル転送 (接続元の待ち受けへの 1 回の要求) |
| arm64 実機 (Windows・macOS) への SSH 経由の接続 (自動テスト以外) | 未検証 | なし |
| `--args-b64` の展開と誤り、`backscratcher args` の `encode` と `decode` の往復 (空白、`"`、`'`、`$`、`\`、改行、非 ASCII を含む値) | 検証済 | 自動テスト (`go test ./cmd/backscratcher`)。WSL2 (Oracle Linux 8.10、amd64)、Go 1.27.4 |
| `--args-b64` の値の SSH 経由の受け渡し (接続先のシェルが cmd、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash、POSIX のシェルの bash、zsh、dash。直接接続と中継 1 台の入れ子。Windows のシェルの入れ子は、中継と接続先が同じシェル) | 検証済 | CI (`ssh-windows` ジョブの `ssh-windows.test.sh`、Windows Server 2025 の OpenSSH_for_Windows 9.5p2 の `DefaultShell` を未設定 (cmd)、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash の順に変更し、それぞれで直接接続と、同じ sshd を 2 回通る入れ子 (中継の ssh は cmd と PowerShell では OpenSSH_for_Windows 9.5p2、Git for Windows の bash では OpenSSH 10.6p1)。`skills` ジョブの `ssh-e2e.test.sh`、`ubuntu-latest` と `ubuntu-24.04-arm` の Oracle Linux 10.3 (OpenSSH 9.9p1) への直接接続 (bash、zsh) と入れ子 (bash → zsh)、Debian 13 への直接接続 (dash) と入れ子 (dash → dash)。入れ子では同じコンテナーの別ユーザーにループバックで接続)。スキル backscratcher-connect の `probe.sh` が、空白、`"`、`'`、`$`、`\` を含む `--allow-path` の値を `--args-b64` で渡し、`sys_get_info` が同じパスを報告する |
| `--args-b64` の値の SSH 経由の受け渡し (中継 2 台の経路。bash から zsh を経て zsh、dash から dash を経て dash) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`、`ubuntu-latest` と `ubuntu-24.04-arm`) と開発環境の Podman 4.9.4 (WSL2、Oracle Linux 8.10)。Oracle Linux 10.3 (CI) と 10.2 (開発環境) (OpenSSH 9.9p1) の `e2e-hop` (bash) → `e2e-hop2` (zsh) → `e2e-zsh` (zsh)、Debian 13 の `e2e-hop` (dash) → `e2e-hop2` (dash) → `e2e-dash` (dash)。各中継は同じコンテナーの別ユーザーにループバックで接続し、`remote.sh` の中継の書式 (`hop1,hop2,target`) で指定する。`probe.sh` が、中継 1 台の経路と同じ `--allow-path` の値を `--args-b64` で渡し、`sys_get_info` が同じパスを報告する |
| `--args-b64` の値の SSH 経由の受け渡し (bash、zsh、dash 以外の POSIX のシェルの接続先と中継) | 未検証 | なし |
| 調査の手順: 公開するツールに応じた登録と非登録、`prompts/get` の引数の検査と本文、本文のツールの名前が `tools.Definitions()` にあること | 検証済 | 自動テスト (`go test ./internal/tools ./internal/server`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| ファイルの Resource Template: `text` と `blob`、MIME の種類、上限で切れた場合の `_meta.truncated`、ポリシーと `--confirm` による拒否、ディレクトリと存在しないパス、伏せ字、操作ログ、返す本文で決める `text` と `blob` の判定 (8191 バイトの後に不正なバイト、文字の途中で途切れた本文の末尾、ファイルの末尾で途切れた文字、出力の上限をまたぐ文字)、名前付きパイプの拒否 | 検証済 | 自動テスト (`go test ./internal/server`)。CI の行列は上の行と同じ |
| 補完: パスの候補 (前方一致、ディレクトリの区切り、ポリシーで読めない項目の除外、100 件と `hasMore`)、`since` の候補 | 検証済 | 自動テスト (`go test ./internal/server`)。CI の行列は上の行と同じ。ディレクトリの外へのリンクの除外は、シンボリック リンクを作れる環境だけ |
| ログの通知: 各事象の `event` と水準、`logging/setLevel` の前は送らないこと、水準による絞り込み、伏せ字、10 秒に 1 回までの抑止、すべてのセッションへの通知、正常に終わったジョブを通知しないこと | 検証済 | 自動テスト (`go test ./internal/tools ./internal/server ./internal/remotedns`)。CI の行列は上の行と同じ |
| 実際の remote-dns の不調 (アダプターを使えない Linux の接続先、`bridge` の名前解決の失敗) の通知 | 未検証 | なし (自動テストは接続のない問い合わせの失敗と、通知の部品で確かめる) |
| 各 MCP クライアント (Claude Code、Codex、Copilot CLI、VS Code、Antigravity) での Prompts、Resource Templates、Completions、ログの通知の表示と操作 | 未検証 | なし |

## 制限

- 疑似端末は `job_start` の `pty: true` でのみ利用可能です (`exec_run` は非対話パイプ実行)。全画面プログラム (`vi`、`top` 等) の表示は `job_read` の `screen: true` で取得してください。
- 文字コードの自動判定は BOM、UTF-16 のバイト分布、および UTF-8 妥当性のみを検査し、Shift_JIS と EUC-JP 等の非 UTF-8 文字コード同士は区別しません。接続先の既定文字コードと異なるファイルを扱う場合は `charset` を明示してください。
- まれに非 UTF-8 の短いバイト列が UTF-8 として妥当なバイト並びになり文字化けする場合があります。その場合は `output_charset` や `charset` を明示してください。
- `net_list_listeners`、`svc_list`、`svc_status`、`svc_control`、`log_query`、`disk_list` は Linux と Windows のみ対応です (Linux のサービス・ログ操作は systemd 環境を前提とします)。
- 起動オプションによる制限 (ポリシー) は、OS の権限境界ではありません ([制限の限界](#制限の限界))。
- 書き込みに失敗した操作ログのレコードは回復しません ([保存先](#保存先))。
- キャンセルまたは切断で終わった転送の部分ファイル (`<転送先>.backscratcher-part`) は、`transfer_push` では接続先に、`transfer_pull` では接続元に残ります。同じファイルの次の転送が成功すると、本来のファイルに置き換わります。転送をやめた場合は、利用者が削除してください ([transfer_push](client.md#transfer_push)、[transfer_pull](client.md#transfer_pull))。
- `transfer_pull` の中断の後に接続先のファイルが変わった場合は、次の転送が照合の不一致で 1 回エラーになり、部分ファイルが削除されます。その次の転送で、最初から受け取ります。
- セッション環境が保持するのは環境変数の差分です。`backscratcher` が強制終了された場合は、書き出し用の一時ディレクトリが残ることがあります。
- SSH 経由の `--args-b64` の受け渡しは、中継 2 台までの経路で確かめています。中継 3 台以上の経路は未検証です。
- `--args-b64` は値を符号化するだけで、隠しません。Base64 の値は誰でもデコードでき、プロセスの一覧から見える場合があるため、秘密の値を含めないでください。
- 調査の手順は、手順を示す文を返すだけで、ツールを呼びません。ツールを呼ぶのはエージェントです。
- ファイルの Resource Template は、`fs_read` の既定の読み取り (先頭から、出力の上限まで) だけを行い、`offset`、`line_start`、`charset` などの指定はできません。UTF-8 でないテキスト (Shift_JIS など) は `blob` で返します ([ファイルの Resource Template](#ファイルの-resource-template))。
- パスの補完は 1 つのディレクトリの項目だけを返し、`~` や環境変数を展開しません。
- ログの通知は、MCP の Logging の機能 (プロトコル `2026-07-28` で非推奨、廃止までの期間は動作) を使います。抑止した事象は通知されないため、すべての事象を確かめるには操作ログを参照してください ([ログの通知](#ログの通知))。
- `--init-command` の文字列はプロセスの一覧から見える場合があるため、秘密の値を含めないでください。`env_init` と `env_clear` を公開しない構成では、起動時の初期化の失敗から接続中に回復できません。
- 対応 OS は Windows 10 / Windows Server 2016 以降 (`pty` は Windows 10 1809 / Windows Server 2019 以降)、Linux カーネル 3.2 以降、macOS 13 以降 (接続元のサブコマンドだけ。接続先としては対応しません) です。
