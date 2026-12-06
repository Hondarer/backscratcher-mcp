# backscratcher リファレンス

> [!NOTE]
> この文書が正本です。英訳は [../en/reference.md](../en/reference.md) にあります。内容が一致しない場合は日本語版が優先されます。

`backscratcher` の起動オプション、MCP サーバー仕様、各ツールの入出力、プロセス管理と操作ログの仕様を定義します。  
導入手順と利用例は [利用ガイド](user-guide.md)、安全な運用設計は [運用ガイド](operations.md) を参照してください。

## 目次

- [起動](#起動)
- [制限 (方針)](#制限-方針)
- [MCP サーバーとしての振る舞い](#mcp-サーバーとしての振る舞い)
- [全ツール共通の仕様](#全ツール共通の仕様)
- [文字コードと改行](#文字コードと改行)
- [ツール一覧](#ツール一覧)
- [使い方の案内](#使い方の案内)
- [コマンド実行](#コマンド実行)
- [セッション環境](#セッション環境)
- [長時間の実行 (ジョブ)](#長時間の実行-ジョブ)
- [ファイル操作](#ファイル操作)
- [検索](#検索)
- [差分の確認](#差分の確認)
- [特権実行](#特権実行)
- [環境情報](#環境情報)
- [ネットワーク](#ネットワーク)
- [管理](#管理)
- [Windows のレジストリ](#windows-のレジストリ)
- [手元との転送 (bridge)](#手元との転送-bridge)
- [SSH 経路プロキシ (connect)](#ssh-経路プロキシ-connect)
- [シェルからの利用 (session、call、tools)](#シェルからの利用-sessioncalltools)
- [プロセスの起動と終了](#プロセスの起動と終了)
- [操作ログ](#操作ログ)
- [制限事項](#制限事項)

## 起動

### 書式

```text
backscratcher --mcp [options]                      (接続先)
backscratcher bridge [bridge-options] -- COMMAND...  (ローカル)
backscratcher connect [options] -H PROXY HOST PORT   (ローカル、ssh の ProxyCommand)
backscratcher ssh-pass set|delete|list|dir [USER@HOST]  (ローカル、SSH のパスワードの保存)
backscratcher ssh|scp [引数...]                     (ローカル、保存したパスワードを使う ssh・scp)
backscratcher session start|status|stop|list [...]  (ローカル、MCP を使わないエージェント向けのセッション)
backscratcher call TOOL [KEY=VALUE ...]             (ローカル、セッションのツールの呼び出し)
backscratcher tools [--schema] [TOOL ...]           (ローカル、セッションのツールの一覧)
backscratcher help [COMMAND]                        (ヘルプ)
backscratcher version
backscratcher --version
```

`--mcp` 指定時のみ、MCP サーバーとして標準入出力で待ち受けます。  
`bridge` はローカル側で接続先の `backscratcher` を中継するサブコマンドです ([手元との転送 (bridge)](#手元との転送-bridge) を参照)。  
`connect` は、SSH 接続を SSH 経路プロキシ (HTTP の `CONNECT`) 経由で中継する `ssh` の `ProxyCommand` 用のサブコマンドです ([SSH 経路プロキシ (connect)](#ssh-経路プロキシ-connect) を参照)。  
`ssh-pass` は、パスワード認証の SSH サーバー向けにパスワードを保存するサブコマンドです。`bridge` (が起動する `ssh`) と `backscratcher ssh` は、保存したパスワードを `SSH_ASKPASS` で `ssh` へ渡します。`backscratcher ssh`・`backscratcher scp` は `ssh`・`scp` の代わりに使うラッパーで、実行ファイルを `ssh`・`scp` という名前で置くとサブコマンドなしで同じ動作になります (VS Code の `remote.SSH.path` 用)。詳細は [SSH のパスワードの保存 (ssh-pass)](ssh-password.md) を参照してください。  
`session`、`call`、`tools` は、MCP サーバーを登録できないエージェントがシェルのコマンドで接続先のツールを使うためのサブコマンドです ([シェルからの利用 (session、call、tools)](#シェルからの利用-sessioncalltools) を参照)。  
`--mcp`、`--version`、サブコマンドのいずれも指定しない場合は、誤りの 1 行と短い使い方を標準エラーに出力して終了コード 2 で終了します。ヘルプと終了コードは、すべてのサブコマンドで共通です ([ヘルプと終了コード](#ヘルプと終了コード) を参照)。

### ヘルプと終了コード

`backscratcher help`、`backscratcher -h`、`backscratcher --help` は、サブコマンドの一覧と `--mcp` のオプションを標準出力に出します。各サブコマンドのヘルプは、`backscratcher help COMMAND`、`backscratcher COMMAND help`、`backscratcher COMMAND --help` (または `-h`) で標準出力に出ます。`session` と `ssh-pass` の子コマンドも同じです (例: `backscratcher session list --help`)。`bridge` と `session start` では、起動するコマンドの前 (`--` より前) の `help`、`-h`、`--help` だけをヘルプの要求として扱います。`backscratcher version` と `backscratcher --version` は、版を標準出力に出します。ヘルプと版の表示の終了コードは 0 です。

使い方の誤り (未知のオプション、サブコマンド、ツール、値の誤り、引数の不足) は、誤りの 1 行と短い使い方を標準エラーに出し、終了コード 2 で終了します。

すべてのサブコマンド (`--mcp` を含む) の終了コードは次のとおりです。0 以外の値は 1〜125 の範囲で、3 は使いません (Windows の `abort()` が使う値のため)。

| 終了コード | 意味 |
|---|---|
| 0 | 成功。明示的なヘルプと版の表示を含む。`--mcp`、`bridge`、フォアグラウンドの `session start` が SIGINT・SIGTERM で停止した場合も 0 |
| 1 | 実行時の失敗 (ツールが報告したエラーを含む) |
| 2 | 使い方の誤り |
| 4 | セッションがない、またはセッションや接続先との接続が切れた |
| 5 | 割り込み (Ctrl+C で `call` の呼び出しを取り消した、`session start --detach` の接続を待つ間に止めた、パスワードの問い合わせを止めた) |

`backscratcher ssh`・`backscratcher scp` は、この表の例外です。終了コードは `ssh`・`scp` の終了コードで、ラッパー自身が失敗した場合 (`ssh`・`scp` が見つからないなど) は、`ssh` 自身の失敗と同じ 255 です ([SSH のパスワードの保存 (ssh-pass)](ssh-password.md) を参照)。

### オプション

値を取らないオプション (値の欄が「なし」のもの) に値を続けたり、値の中に空白を入れたりすると、その位置以降のオプションを解釈できません。余った引数がある場合は、その引数を示すエラーで起動を中止します (--mcp --read-only true --allow-path /srv/app など)。

| オプション | 値 | 既定値 | 内容 |
|---|---|---|---|
| `--mcp` | なし | | MCP サーバーとして標準入出力で待ち受ける |
| `--version` | なし | | バージョンを標準出力に出力して終了する |
| `--finish-on-eof` | なし | | 標準入力の終端に達したとき、読み取り済みの要求の応答をすべて書いてから終了する ([入出力と終了](#入出力と終了)) |
| `--log-file` | パス | [操作ログ](#操作ログ) を参照 | 操作ログの基準パス (拡張子の直前に日付を挿入したファイルへ出力) |
| `--no-log` | なし | | 操作ログを記録しない (`--log-file` より優先) |
| `--max-output` | バイト数 (1024 以上) | `65536` | 1 出力あたりのサイズ上限 |
| `--timeout` | 時間 (例: `90s`、`5m`) | `1m` | コマンド実行タイムアウトの既定値 |
| `--max-timeout` | 時間 | `30m` | ツール引数で指定できるタイムアウトの上限 (`--timeout` 以上) |
| `--windows-shell` | `cmd`、`powershell`、`pwsh` | `powershell` | Windows で `shell` 省略時に使用する既定シェル |
| `--init-command` | コマンド ライン | | 接続後に 1 回、バックグラウンドで実行するセットアップ。変更された環境変数を `env_init` と同じセッション環境に保存する ([セッション環境](session-env.md#起動時の初期化)) |
| `--init-shell` | Windows: `cmd`、`powershell`、`pwsh`。Linux: `sh`、`bash`、`pwsh` | 既定シェル | `--init-command` を解釈するシェル (`--init-command` が必要) |
| `--init-timeout` | 時間 (0 より大きい) | `--timeout` の値 | `--init-command` の上限時間 (`--init-command` が必要。`--max-timeout` で切り詰める) |
| `--tools` | グループ名・ツール名 (カンマ区切り) | `all` | 公開するツール ([制限 (方針)](#制限-方針) を参照) |
| `--read-only` | なし | | 接続先を変更するツールを非公開にする |
| `--confirm` | グループ名・ツール名、`destructive` | なし | 実行前に利用者の確認を求めるツール |
| `--allow-path` | ディレクトリ (複数指定可) | なし | ファイル系ツールで読み書きを許可するディレクトリ |
| `--allow-read-path` | ディレクトリ (複数指定可) | なし | ファイル系ツールで読み取りのみを許可するディレクトリ |
| `--allow-command` | プログラム名 glob (カンマ区切り、複数指定可) | なし | 起動を許可するプログラム |
| `--deny-command` | 正規表現 (複数指定可) | なし | 実行を拒否するコマンド ライン パターン |
| `--allow-host` | 宛先 (カンマ区切り、複数指定可) | なし | ネットワーク ツールで接続を許可する宛先 |
| `--unset-env` | 環境変数名 glob (カンマ区切り、複数指定可) | なし | 子プロセスへ引き継がない環境変数 |
| `--redact` | なし | | ツール出力に含まれる既知パターンの機密情報を伏せ字化する |
| `--redact-pattern` | 正規表現 (複数指定可) | なし | 追加で伏せ字化する正規表現パターン |
| `--permit-proxy` | なし | | bridge の `--proxy` と組み合わせて [クライアント経由 HTTP プロキシ](client-proxy.md) を有効にする |
| `--remote-dns` | なし | 無効 | Linux/glibc の `getaddrinfo` を接続元へ中継する。両端で指定 ([remote-dns](remote-dns.md)) |
| `--remote-dns-library` | パス | 自動ビルド | 対象 ABI 用の事前ビルド済みアダプター。`--remote-dns` が必要 |
| `--remote-dns-listen` | ループバックの `IP:ポート` | 無効 | A と AAAA の問い合わせに接続元経由で答える DNS サーバーをこのアドレスで動かす (例: `127.0.0.1:53`)。`--remote-dns` が必要で、Windows では必須 ([Windows の接続先](remote-dns.md#windows-の接続先)) |
| `--remote-dns-configure` | なし | 無効 | Windows の接続先で、OS の名前解決を `--remote-dns-listen` (ポート 53) へ向ける設定を、起動時に追加し終了時に削除する。追加するのは揮発性のレジストリ キーの NRPT 規則と、IPv4 のデフォルト ルートがなければ ActiveStore のループバックのデフォルト ルートで、どちらも再起動で消える。接続先の `backscratcher` が強制終了された場合は、次回の起動か再起動まで残る。マシン全体に影響するので、指定前に利用者の承諾が必要。昇格済みの管理者セッションが必要 ([手順 (自動設定)](remote-dns.md#手順-自動設定)) |
| `--permit-forward-local` | なし | | bridge のローカル転送と SOCKS5 による接続先からの発信を許可する ([ポート転送](port-forward.md)) |
| `--permit-forward-remote` | なし | | bridge のリモート転送による接続先のループバックでの待ち受けを許可する ([ポート転送](port-forward.md)) |
| `--forward-remote-allow-port` | `PORT` または `PORT-PORT` (カンマ区切り、複数指定可) | なし (制限しない) | リモート転送で待ち受けるポート番号を限る。`--permit-forward-remote` が必要 ([ポート転送](port-forward.md)) |

Table: 起動オプション

オプションは `-mcp` のように単一ハイフンでも指定できます。  
未知のオプション、型不一致の値、範囲外の値、不正な正規表現を指定した場合は、理由と短い使い方を標準エラーに出力して終了コード 2 で終了します。

### 入出力と終了

| 項目 | 振る舞い |
|---|---|
| 標準入力 | MCP の JSON-RPC メッセージを 1 行 1 件で受信する |
| 標準出力 | MCP の JSON-RPC メッセージのみを出力する (それ以外は一切出力しない) |
| 標準エラー | 起動失敗などの診断メッセージを出力する |
| 作業ディレクトリ | 起動時のカレント ディレクトリ (SSH 経由時は通常ユーザーのホーム ディレクトリ) |
| 標準入力の終端 | 既定では SSH の切断として扱い、処理中の要求をキャンセルして終了する。`--finish-on-eof` を指定した場合は、読み取り済みの要求の応答をすべて書いてから終了する (各ツールのタイムアウトまで待つ) |
| 正常終了 | 標準入力の終端、または SIGINT・SIGTERM 受信時 (終了コード 0) |
| 異常終了 | 応答を書いていない要求を残して標準入力の終端に達した場合は、件数を標準エラーに出力して終了コード 1 で終了する |
| 終了時処理 | 実行中の全ジョブとコマンドを停止し、ポート転送・クライアント経由 HTTP プロキシ・名前解決 (`remote-dns`) の待ち受けを閉じる (プロキシの URL ファイルおよび `remote-dns` の一時ディレクトリも削除する) |

Table: 入出力と終了

1 つの SSH セッションが 1 つの `backscratcher` プロセスに対応します。複数のエージェントから同時接続した場合は独立したプロセスとして動作し、ジョブ等の状態は共有しません。

## 制限 (方針)

制限オプションを指定しない場合、`backscratcher` は全ツールを公開し、接続ユーザーの権限で制限なく動作します。  
オプションで指定した項目のみを制限し、適用中の制限は [`sys_get_info`](#sys_get_info) の `restrictions`、`help_get` 先頭の表、初期化応答の `instructions` でエージェントへ通知します。制限に違反する呼び出しは実行せず、`policy:` で始まるエラーを返します。

### ツールの選択 (--tools)

ツールは次のグループに分類されます。`help_get` と `sys_get_info` (`core` グループ) は常に公開されます。

| グループ | ツール |
|---|---|
| `files` | `fs_list`、`fs_stat`、`fs_read`、`fs_edit`、`fs_write`、`fs_mkdir`、`fs_move`、`fs_copy`、`fs_remove`、`fs_manifest` |
| `search` | `search_grep`、`search_find` |
| `exec` | `exec_run`、`exec_sudo`、`job_start`、`job_read`、`job_write`、`job_stop`、`job_list`、`env_init`、`env_clear` |
| `net` | `net_request_http`、`net_exchange`、`net_check`、`net_list_listeners`、`net_list_interfaces` |
| `admin` | `proc_list`、`proc_kill`、`svc_list`、`svc_status`、`svc_control`、`log_query`、`disk_list`、`reg_read`、`reg_write`、`reg_delete` |

Table: ツールのグループ

`--tools` にはグループ名、ツール名、`all`、`destructive` (変更系ツール)、`readonly` (読み取り系ツール) をカンマ区切りで指定し、左から順に評価します。先頭の `-` は除外、`+` (または接頭辞なし) は追加を表します。OS 固有ツール (`exec_sudo`、`reg_*`) の名前は非対応 OS 上でもエラーにならず指定できます (非対応 OS では公開されません)。

| 指定 | 公開されるツール |
|---|---|
| `all` (既定値) | 全ツール |
| `files,search` | ファイル操作・検索ツールのみ |
| `all,-admin,-exec_sudo` | 管理ツールと `exec_sudo` を除く全ツール |
| `files,exec,-fs_remove` | ファイル操作・コマンド実行ツールから `fs_remove` を除いたもの |

Table: --tools の例

### 読み取り専用 (--read-only)

`readOnlyHint` 注釈を持たないツールを非公開にします。ただし `net_request_http` と `net_exchange` は次の制限付きで公開します。

- `net_request_http`: メソッドは `GET`、`HEAD`、`OPTIONS` のみ許可し、`save_to` は使用不可
- `net_exchange`: `send` は使用不可 (接続先が先に送信するデータの受信のみ)

`--read-only` と `--tools` は MCP ツールの公開範囲の指定であり、[クライアント経由 HTTP プロキシ](client-proxy.md) と [ポート転送](port-forward.md) の通信を制限しません。ポート転送は `--permit-forward-local`、`--permit-forward-remote` を指定した場合だけ許可されます。`--read-only` の接続先でも、`--permit-forward-local` を指定するとローカル転送で接続先のサービスへ書き込めます。

### 利用者の確認 (--confirm)

指定したツールの呼び出し時に MCP の elicitation で利用者に承認を求め、承認された場合のみ実行します (指定書式は `--tools` と同じ)。

- プロトコル バージョン `2026-07-28` のクライアントには、multi round-trip requests (SEP-2322) に従い確認要求 (`inputRequests`) を結果として返します。クライアントが回答を添えて同一呼び出しを再送すると実行します (起動ごとの秘密鍵で署名した `requestState` により、同一ツール・同一引数の再送のみを有効とします)。
- その他の対応プロトコル バージョンのクライアントには、SDK が `elicitation/create` を送信して回答を受け取り、処理を継続します。
- 確認メッセージに載せる引数 (JSON) は約 1000 バイトまでです。超える場合は先頭と末尾を残して中間を省き、`... [N bytes omitted] ...` として省いたバイト数を示します。省かれた中間は確認の画面では見えないため、長い引数を持つ呼び出しは、必要に応じて引数を分けて確認できるようにしてください。
- クライアントが elicitation 非対応の場合は実行せずにエラーを返します。
- 確認要求の発生は操作ログに `<ツール名> (confirmation requested)` として記録されます。
- [シェルからの利用](#シェルからの利用-sessioncalltools) では、前面で起動したセッションがその端末で利用者に確認します。切り離したセッションと端末のないセッションでは、対象のツールはエラーになります。

### ファイルの場所 (--allow-path、--allow-read-path)

ファイル パスを受け取る引数を検査します。

| 分類 | 読み取りとして検査 | 書き込みとして検査 |
|---|---|---|
| ファイル操作 | `fs_list`、`fs_stat`、`fs_read`、`fs_manifest` の `path`、`fs_copy` の `source` | `fs_edit`、`fs_write`、`fs_mkdir`、`fs_remove` の `path`、`fs_move` の `source`・`destination`、`fs_copy` の `destination` |
| 検索 | `search_grep`、`search_find` の `path` | |
| コマンド実行 | `exec_run`、`job_start`、`exec_sudo`、`env_init` の `cwd` | |
| ネットワーク | `net_request_http` の `body_file`、`ca_cert`、`client_cert`、`client_key` | `net_request_http` の `save_to` |

Table: 場所の検査の対象

- 読み取りは `--allow-path` または `--allow-read-path` の配下で許可し、書き込みは `--allow-path` の配下のみで許可します (`--allow-read-path` のみ指定時は全パスへの書き込みを拒否します)。
- 判定前に絶対パスへ変換し、既存部分のシンボリック リンクを解決します。許可ディレクトリ外を指すシンボリック リンク経由のアクセスは拒否します。リンク先がまだ存在しないシンボリック リンクも、書き込みでは新しいファイルがリンク先に作られるため、リンクを 1 段ずつたどった先の場所で判定します (たどる段数は 40 までです)。
- Windows では大文字・小文字を区別せずに比較します。

### コマンド (--allow-command、--deny-command)

`exec_run`、`job_start`、`exec_sudo`、`env_init` で起動するプログラムを検査します。

- `--allow-command` 指定時は、起動プログラム名 (ベース名。Windows では小文字化し `.exe` 等の拡張子を除いた名前) がいずれかの glob に一致する必要があります。`argv[0]` にディレクトリを含める場合 (`/usr/bin/git` など) は、`backscratcher` の `PATH` で同じ名前を解決したファイルと同一のファイルである場合に限り許可します (`/tmp/git` や `./git` は拒否します)。
- `command` (シェル コマンド ライン) を使用する場合は、シェル自体 (`sh`、`bash`、`cmd`、`powershell`、`pwsh`) が許可されている必要があります。シェルを許可するとシェル経由で任意のプログラムを起動できるため、実行プログラムを絞る場合はシェルを許可せず `argv` を使用させます。
- `exec_sudo` には `sudo` と `sh` の両方の許可が必要です。
- Linux では、管理ツールにも適用します。`svc_list`、`svc_status`、`svc_control` は `systemctl`、`log_query` は `journalctl`、`sudo` を指定した `proc_kill` は `kill` を起動するため、`sudo` を指定した呼び出しでは `sudo` も、これらのプログラムとともに許可が必要です (root で実行している場合は `sudo` を起動しないため不要です)。ユニット名は `--` の後に渡します。Windows の管理ツールは外部プログラムを起動しないため、対象外です。
- `--deny-command` はコマンド ライン (`argv` の場合は空白連結文字列) が正規表現に一致する呼び出しを拒否します (表記変更で回避可能なため、誤操作防止用です)。検査するのは起動するコマンドだけで、シェルへの標準入力 (`stdin`) や実行中のジョブへの入力 (`job_write` の `input`) は検査しません。

### ネットワークの宛先 (--allow-host)

`net_request_http` (リダイレクト先を含む)、`net_exchange`、`net_check` の接続先を検査します。

| 書式 | 意味 |
|---|---|
| `localhost`、`*.internal` | ホスト名の glob (全ポート許可) |
| `api.internal:443`、`*:80` | ホスト名とポートの glob |
| `10.0.0.0/8`、`10.0.0.0/8:5432` | CIDR 範囲 (ホスト名指定時は解決された全 IP アドレスが範囲内であること) |
| `unix:/var/run/*.sock` | Unix ドメイン ソケット パスの glob |

Table: --allow-host の書き方

CIDR 範囲だけで許可された宛先は、名前の検査に加えて、接続の直前に、実際に接続する IP アドレスも検査します。名前解決の結果が検査の時点と接続の時点で異なっても (DNS リバインディングなど)、範囲外のアドレスへは接続しません。ホスト名の規則に一致した宛先は、接続するアドレスを制限しません。環境変数やクライアント経由のプロキシを経由する要求では、プロキシへの接続は検査せず、要求先の URL を検査します。接続先側のポート転送 (`forward_open` と SOCKS5) の宛先にも同じ検査を適用し、この検査で拒否した接続は、名前で拒否した場合と同じく「許可されていない」(`not_allowed`、SOCKS5 の応答は 0x02、操作ログは `denied`) として報告します。

### 環境変数 (--unset-env)

`exec_run`、`job_start`、`exec_sudo`、および管理ツールが起動する子プロセスから、指定した glob に一致する環境変数を除外します (例: `--unset-env 'AWS_*,*TOKEN*'`)。`env_init` の初期化プロセスにも適用し、セッション環境に取り込まれた変数も後続の子プロセスへ渡す前に除外します。ツール引数の `env` で明示指定された変数はそのまま渡されます。環境の適用順は [環境変数と標準入力](#環境変数と標準入力) を参照してください。

### 伏せ字 (--redact、--redact-pattern)

ツール結果の全文字列 (`structuredContent` と `content`) から機密情報パターンを検出し、`[REDACTED]` に置換します。

| 種別 | 対象パターン例 |
|---|---|
| 秘密鍵 PEM | `-----BEGIN ... PRIVATE KEY-----` から `-----END ... PRIVATE KEY-----` までの本文 |
| 認証ヘッダー | `Authorization: Bearer ...` |
| キーと値のペア | `password=...`、`api_key: ...`、`DB_PASSWORD=...`、`"token": "..."` の値部分 |
| URL 認証情報 | `https://user:password@host` のパスワード部分 |
| 既知トークン | AWS アクセス キー ID、GitHub・Slack トークン、`sk-...`、JWT |

Table: 伏せ字にする形

`--redact-pattern` で追加の正規表現を指定できます (`--redact` 単独指定なしでも有効)。  
`fs_read` の `content_encoding: base64` は、読み取った範囲の内容が伏せ字のパターンに一致する場合に拒否します (`bridge` の転送を除く)。base64 では伏せ字にできないためです。読み取りの範囲を分けて、パターンが分割されるようにすると、この検査を回避できます。  
伏せ字化されたファイル内容をそのまま `fs_write` で書き戻すと `[REDACTED]` がファイルに書き込まれるため、`help_get` の `policy` トピックでエージェントに注意喚起しています。

### 制限の限界

これらの制限はツール引数に対する検査であり、OS の権限境界ではありません。

- `exec` グループを公開している場合、起動されたコマンドはファイルやネットワークへ直接アクセスできます。アクセス範囲を厳密に制限するには `--tools` で `exec` を除外するか、`--allow-command` で実行可能プログラムを限定してください。
- セッション環境または `exec_run` の `env` で `PATH` を変更すると、`--allow-command` で許可した名前が別の場所の同名プログラムを指す場合があります。セッション環境の変更は後続のすべての `exec_run` と `job_start` に及びます。
- `--deny-command` は、起動するコマンドの文字列だけを検査します。シェルへの標準入力 (`stdin`) や `job_write` の `input` に書いたコマンドは検査しません。`--deny-command` を権限境界として使わないでください。
- 伏せ字は、結果の文字列に対するパターン照合です。`fs_read` の base64 読み取りは内容が一致するときに拒否しますが、`offset` と `max_bytes` でパターンを分割した読み取りや、`exec_run` で内容を変換して出力する方法は防げません。
- 強制力のある権限境界が必要な場合は、`backscratcher` を最小権限の専用 OS ユーザーで実行してください ([運用ガイド](operations.md) を参照)。

## MCP サーバーとしての振る舞い

| 項目 | 内容 |
|---|---|
| 通信方式 | stdio (改行区切り JSON-RPC 2.0) |
| プロトコル バージョン | `2024-11-05`、`2025-03-26`、`2025-06-18`、`2025-11-25`、`2026-07-28` (クライアント要求に応じて選択) |
| サーバー名 | `backscratcher` |
| 機能 (capabilities) | `tools`、`resources`、`logging` |
| 進捗通知 | リクエストに `progressToken` がある場合、`exec_run`・`exec_sudo` は 1 秒間隔、`net_request_http` の `save_to` は受信に応じて `notifications/progress` を送信 |
| キャンセル処理 | `notifications/cancelled` 受信時に要求処理を中断し、実行中コマンドをプロセス ツリーごと強制終了 |
| 利用者確認 | `--confirm` 対象ツールで elicitation を使用 ([利用者の確認](#利用者の確認---confirm)) |
| 受信メッセージ上限 | 1 メッセージあたり 16 MiB |
| 使用 SDK | [modelcontextprotocol/go-sdk](https://github.com/modelcontextprotocol/go-sdk) v1.8.0 |

Table: MCP サーバーの仕様

### エージェントへの案内

エージェントが外部ドキュメントを参照せずに MCP の情報だけで利用できるよう、4 層で案内を提供します。

| 層 | 内容 | 取得タイミング |
|---|---|---|
| 初期化応答の `instructions` | 接続先ホスト名、OS・アーキテクチャー、作業ディレクトリ、既定シェル・文字コード、出力上限・タイムアウト、公開ツールの選択方法、各呼び出しが独立プロセスである旨、ビルド ツール環境を取り込む `env_init` の案内、および適用中の制限 | 接続時 |
| ツールの `title`・`description` | ツールの役割、使用場面、併用するツール | `tools/list` 取得時 |
| 入出力スキーマの `description` | 各引数の意味、既定値、分割読み取りの継続方法 | `tools/list` 取得時 |
| [`help_get`](#help_get) ツールとリソース | トピック別の手順、引数例、Windows の注意点、各種上限 | 必要に応じた呼び出し時 |

Table: エージェントへの案内

案内文とエラー メッセージはエージェント向けに英語で記述し、エラー発生時に次の対処を判断できる情報 (例: `fs_edit` で複数箇所に一致した際の行番号と `replace_all` の案内) を含めます。`help_get` の内容は MCP リソース (`backscratcher://help/<topic>`、`text/markdown`) としても公開します。

## 全ツール共通の仕様

### 結果の形式

ツール結果は `structuredContent` に JSON オブジェクトとして返し、同一 JSON の文字列を `content` のテキストにも格納します。各ツールの出力スキーマは `tools/list` の `outputSchema` で公開されます。  
例外として、`help_get` は Markdown テキストのみを `content` に返し、`outputSchema` を持ちません。

### エラー

次の場合は結果の `isError` を `true` とし、`content` のテキストにエラー理由を返します。

- 引数がスキーマに適合しない場合 (必須引数の欠落、型不一致、未定義引数の指定)
- ファイル不在や権限不足など、操作自体が失敗した場合
- コマンドを起動できなかった場合 (実行ファイル不在、非対応シェルの指定など)

コマンド起動後に 0 以外の終了コードで終了した場合は `isError: false` となるため、結果の `exit_code` で成否を判定してください。

### パスの解釈

パスは接続先マシン上で解釈され、相対パスは `backscratcher` の作業ディレクトリを起点とします。Windows では `/` と `\` の両方を使用できます。結果に含まれるパスは、特記がない限り絶対パスで返します。

### 出力の上限

すべてのツールに出力サイズまたは件数の上限を設けています。バイト上限の既定値は 64 KiB (`--max-output` で変更可能) です。

| ツール | 上限の単位 | 上限超過時の動作 |
|---|---|---|
| `exec_run`、`exec_sudo` | 標準出力・標準エラーの各ストリーム | 先頭と末尾を半分ずつ残して省略マーカーを挿入し、`stdout_truncated` 等を `true` にする |
| `job_read` | 1 回の読み取りバイト数 | `next_offset` から継続読み取り可能 |
| `fs_read` | 1 回の読み取りバイト数・行数 | `truncated: true` と次回読み取り位置 (`next_offset` / `next_line`) を返す |
| `proc_list` | 出力全体 | 先頭と末尾を残して省略マーカーを挿入する |
| `net_request_http` | レスポンス本文 | 先頭のみを返し `response_body_truncated: true` にする (`save_to` 使用時は上限なし) |
| `net_exchange` | 受信データ | 上限到達時点で受信を打ち切り `truncated: true` にする |
| `log_query` | 出力全体 | 古いログ項目から除外し `truncated: true` にする |
| `fs_list`、`search_*`、`fs_manifest`、`reg_read` | 出力全体と、引数で指定した最大件数 | 上限に収まる件までを返し、`truncated: true` と続きの位置 `next_offset` を返す。`offset` に `next_offset` を渡すと続きを読める |

Table: 出力の上限

一覧と検索のツール (`fs_list`、`search_grep`、`search_find`、`fs_manifest`、`reg_read`) は、結果の各件を JSON にしたときのサイズを積算し、`--max-output` を超える件の手前で止めます。1 件で上限を超える場合も、最初の 1 件は返します。続きを読む呼び出しは走査を最初からやり直すため、対象が変わらない限り同じ順序で続きを返します。件数の引数は、上限 (`max_entries` と `max_results` は 10000、`max_matches` は 2000、`max_files` は 20000) を超える値を上限に切り詰めます。`bridge` が `transfer_pull` のために呼ぶ `fs_manifest` には、出力の上限と `max_files` の上限を適用しません。

省略マーカーの形式は次のとおりです。

```text

... [backscratcher: 123456 bytes omitted] ...

```

### 文字コード

ツールの入出力テキストは常に UTF-8 です。接続先のコマンド出力やファイルが UTF-8 以外の場合は、`backscratcher` が UTF-8 と相互変換します ([文字コードと改行](#文字コードと改行) を参照)。

### ツールの注釈

各ツールにはエージェント側の承認制御の目安として MCP ツール注釈を付与しています。

| 注釈 | 対象ツール |
|---|---|
| `readOnlyHint: true` | `help_get`、`job_read`、`job_list`、`fs_list`、`fs_stat`、`fs_read`、`search_grep`、`search_find`、`fs_manifest`、`sys_get_info`、`proc_list`、`net_check`、`net_list_listeners`、`net_list_interfaces`、`svc_list`、`svc_status`、`log_query`、`disk_list`、`reg_read` |
| `destructiveHint: false`、`idempotentHint: true` | `fs_mkdir` |
| `destructiveHint: false`、`idempotentHint: true` | `env_clear` |
| `destructiveHint: true` | `exec_run`、`job_start`、`job_write`、`job_stop`、`env_init`、`fs_edit`、`fs_write`、`fs_move`、`fs_copy`、`fs_remove`、`exec_sudo`、`net_request_http`、`net_exchange`、`proc_kill`、`svc_control`、`reg_write`、`reg_delete` |

Table: ツールの注釈

外部ネットワークへ作用しうる `net_request_http`、`net_exchange`、`net_check` のみ `openWorldHint: true`、それ以外は `false` です。

## 文字コードと改行

MCP 通信は常に UTF-8 で行い、接続先の文字コード (Shift_JIS、EUC-JP、UTF-16 など) や改行コードとの差異は `backscratcher` が接続先側で吸収します。

引数と出力の名前は、次の規則にそろえています。文字コード (Shift_JIS など) を表すものは `charset` または `<対象>_charset` (`output_charset`、`stdout_charset` など) です。値のバイト列を文字列でどう表すか (`text`、`base64`、出力では `auto`) を表すものは `<対象のフィールド>_encoding` (`content_encoding`、`body_encoding`、`response_body_encoding` など) です。`<対象のフィールド>_encoding` に文字コードの名前を渡すと、文字コードの引数を案内するエラーになります。

### 接続先の既定の文字コード

自動判定 (`auto`) および `system` 指定では、用途に応じて次の 2 種類の既定文字コードを使用します。

| 種類 | 用途 | Windows | Linux |
|---|---|---|---|
| コンソール | コマンド出力と標準入力 | OEM コード ページ (`GetOEMCP`) | ロケールの文字コード |
| ファイル | テキスト ファイルの読み書き・検索 | ANSI コード ページ (`GetACP`) | ロケールの文字コード |

Table: 接続先の既定の文字コード

日本語 Windows では両方とも Shift_JIS (CP932) です (Windows の「ワールド ワイド言語サポートで Unicode UTF-8 を使用」が有効な場合は UTF-8)。  
Linux では環境変数 `LC_ALL`、`LC_CTYPE`、`LANG` の優先順で最初に設定されている値から `.` 以降の文字コード名を取得します (例: `ja_JP.eucJP` は EUC-JP。文字コード部がない `C`・`POSIX` や未設定時は UTF-8)。  
実際の値は [`sys_get_info`](#sys_get_info) の `console_charset` と `file_charset` で確認できます。

### 文字コードの指定

文字コード指定引数 (`output_charset`、`stdin_charset`、`charset`) には次の値を指定できます。

| 値 | 意味 |
|---|---|
| `auto` | 自動判定 (読み取り系引数のみ指定可能、省略時の既定値) |
| `utf-8` | UTF-8 (無変換) |
| `system` | 接続先の既定文字コード |
| エンコーディング名 | `shift_jis`、`euc-jp`、`iso-2022-jp`、`utf-16le`、`utf-16be`、`gbk`、`gb18030`、`big5`、`euc-kr`、`windows-1252` など |
| コード ページ番号 | `cp932`、`932`、`cp437`、`cp65001` など |

Table: 文字コードの指定

大文字・小文字は区別しません。[WHATWG Encoding Standard](https://encoding.spec.whatwg.org/#names-and-labels) の名称・別名 (`sjis`、`windows-31j`、`latin1` など) に加え、`eucjp`、`ujis` 等の慣用名に対応します (`shift_jis` は Windows-31J / CP932 として扱います)。

### 自動判定

読み取り時の自動判定は次の順序で行います。

1. 先頭に BOM (UTF-8、UTF-16LE、UTF-16BE) があればその文字コードを採用し、BOM 自体は結果から除きます。
2. BOM がなくても先頭バイト列が UTF-16 の特徴を満たせば UTF-16LE または UTF-16BE と判定します。
3. 有効な UTF-8 バイト列であれば UTF-8 とします。
4. いずれでもなければ接続先の既定文字コードとして変換します。

コマンド出力 (`exec_run`、`job_start`、`exec_sudo`)、`search_grep`、および `fs_read` の行範囲読み取りでは、手順 3・4 の判定を行単位で行うため、UTF-8 と Shift_JIS が混在する出力も正しく変換できます (`fs_read` のバイト範囲読み取りでは読み取り範囲全体で判定します)。

BOM なし UTF-16 の判定は、先頭最大 4096 バイト (コマンド出力では最初の 64 バイト到着時点または終了時点) を 2 バイト単位で検査し、次の全条件を満たす場合に UTF-16 とみなします。

- 両バイトが 0 の単位 (`U+0000`) が 1% 以下
- 片方のバイトが 0 の単位が 5% 以上 (0 が出現する側で LE / BE を決定)
- 反対側のバイトが 0 の単位が 2% 以下 (短文を考慮し 1 単位までは許容)
- サロゲート ペアがすべて正しい組み合わせになっている

ASCII 文字や改行を含む UTF-16 テキストはこの条件を満たし、バイナリや圧縮データは除外されます。改行や ASCII 文字を含まない短い和文のみの UTF-16 は自動判定できない場合があるため、`charset` を明示してください。

UTF-8 以外から変換した場合は、変換元の文字コードを `stdout_charset`、`stderr_charset`、`charset` のフィールドで返します。いずれの文字コードでも解釈できない不正バイト列は置換文字 (`U+FFFD`) に置き換えます。

### 文字の分断の防止

分割読み取りを行うツールでは、チャンク境界でマルチバイト文字を分断しません。末尾の不完全なバイト列は次回読み取り位置 (`next_offset`) に回し、`exec_run` 等の出力切り詰め時も境界の分断文字を除去してから省略マーカーを挿入します。

### 改行

読み取り時は改行コードを変換せず、CRLF も LF もそのまま返します。`fs_read` は内容に含まれる改行種別を `newline` (`lf`、`crlf`、`cr`、`mixed`) で返します。  
`fs_write` の `newline` に `lf` または `crlf` を指定すると、書き込み時に改行コードを統一します。`fs_read` が返した `charset`、`bom`、`newline` を `fs_write` に渡すことで元のファイル形式を維持できます。

### 変換の対象

| ツール | 引数 | 既定値 |
|---|---|---|
| `exec_run`、`job_start`、`exec_sudo` | `output_charset` (標準出力・標準エラー) | `auto` (コンソール) |
| | `stdin_charset` (標準入力) | `utf-8` (Windows の PowerShell は [シェル](#シェル) を参照) |
| `job_write` | (`job_start` の `stdin_charset` を継承) | `job_start` と同じ |
| `proc_list` | なし | `auto` (コンソール) |
| `fs_read` (`text`) | `charset` | `auto` (ファイル) |
| `fs_edit` | `charset` | `auto` (ファイル。読み取り時の文字コード・BOM・改行で書き戻す) |
| `fs_write` (`text`) | `charset`、`newline`、`bom` | `utf-8`、`keep` (無変換)、`false` (BOM なし) |
| `search_grep` | `charset` | `auto` (ファイル) |

Table: 文字コードの変換の対象

`base64` モードでの読み書き時は、文字コードも改行コードも変換しません。

## ツール一覧

| 分類 | ツール | 内容 |
|---|---|---|
| 使い方の案内 | [`help_get`](#help_get) | エージェント向けの使い方を返す |
| コマンド実行 | [`exec_run`](#exec_run) | コマンドを実行し、終了を待って結果を返す |
| | [`env_init`](#セッション環境) | セットアップ コマンドの環境変数の差分をセッションに適用する |
| | [`env_clear`](#セッション環境) | セッション環境を消去する |
| 長時間の実行 | [`job_start`](#job_start) | コマンドをバックグラウンド ジョブとして開始する |
| | [`job_read`](#job_read) | ジョブの出力と状態を取得する |
| | [`job_write`](#job_write) | ジョブの標準入力へデータを送る |
| | [`job_stop`](#job_stop) | ジョブにシグナルを送るか強制終了する |
| | [`job_list`](#job_list) | ジョブ一覧を取得する |
| ファイル操作 | [`fs_list`](#fs_list) | ディレクトリ内の項目一覧を取得する |
| | [`fs_stat`](#fs_stat) | ファイルまたはディレクトリの属性を取得する |
| | [`fs_read`](#fs_read) | ファイルを読み取る |
| | [`fs_edit`](#fs_edit) | ファイル内の文字列を置換する |
| | [`fs_write`](#fs_write) | ファイルへ書き込む |
| | [`fs_mkdir`](#fs_mkdir) | ディレクトリを作成する |
| | [`fs_move`](#fs_move) | ファイルやディレクトリを移動・リネームする |
| | [`fs_copy`](#fs_copy) | ファイルやディレクトリをコピーする |
| | [`fs_remove`](#fs_remove) | ファイルやディレクトリを削除する |
| 検索 | [`search_grep`](#search_grep) | ファイル内容を正規表現または文字列で検索する |
| | [`search_find`](#search_find) | ファイル名・パスを glob で検索する |
| 差分の確認 | [`fs_manifest`](#fs_manifest) | ファイルの SHA-256 ハッシュ一覧を取得する |
| 特権実行 | [`exec_sudo`](#exec_sudo) | `sudo` でコマンドを実行する (Linux のみ) |
| 環境情報 | [`sys_get_info`](#sys_get_info) | 接続先の環境情報、公開ツール グループ、適用中の制限を取得する |
| ネットワーク | [`net_request_http`](#net_request_http) | 接続先から HTTP / HTTPS リクエストを送信する |
| | [`net_exchange`](#net_exchange) | 接続先から TCP / TLS / Unix ソケットで送受信する |
| | [`net_check`](#net_check) | 名前解決、TCP 接続、TLS 証明書を並行検査する |
| | [`net_list_listeners`](#net_list_listeners) | 待ち受け中のポートと所有プロセスを一覧する |
| | [`net_list_interfaces`](#net_list_interfaces) | ネットワーク インターフェイスを一覧する |
| 管理 | [`proc_list`](#proc_list) | プロセス一覧を取得する |
| | [`proc_kill`](#proc_kill) | プロセスへシグナルを送るか終了させる |
| | [`svc_list`](#svc_list) | サービス一覧を取得する |
| | [`svc_status`](#svc_status) | 1 つのサービスの状態と詳細を返す |
| | [`svc_control`](#svc_control) | サービスの起動・停止・再起動などを行う |
| | [`log_query`](#log_query) | システム ログ (journald / イベント ログ) を検索・取得する |
| | [`disk_list`](#disk_list) | ディスク使用量を取得する |
| Windows のレジストリ | [`reg_read`](#reg_read) | レジストリ キー・値を読み取る (Windows のみ) |
| | [`reg_write`](#reg_write) | レジストリ キー・値を書き込む (Windows のみ) |
| | [`reg_delete`](#reg_delete) | レジストリ キー・値を削除する (Windows のみ) |
| 手元との転送 | [`transfer_push`](#transfer_push) | ローカルから接続先へファイルを転送する (`bridge` 経由時のみ) |
| | [`transfer_pull`](#transfer_pull) | 接続先からローカルへファイルを転送する (`bridge` 経由時のみ) |
| クライアント経由プロキシ | [`proxy_status`](client-proxy.md#proxy_status-bridge) | クライアント経由 HTTP プロキシの状態と接続履歴を返す (`bridge` で `--proxy` 指定時のみ) |
| | [`proxy_rules_update`](client-proxy.md#proxy_rules_update-bridge) | クライアント経由 HTTP プロキシの許可・拒否ルールを更新する (`bridge` で `--proxy --proxy-allow-rule-updates` 指定時のみ) |
| ポート転送 | [`forward_status`](port-forward.md#ツール-bridge) | 転送の一覧と接続結果の履歴を返す (`bridge` で転送の指定がある場合のみ) |
| | [`forward_open`](port-forward.md#ツール-bridge) | ポート転送を作成する (`bridge` で許可規則がある場合のみ) |
| | [`forward_close`](port-forward.md#ツール-bridge) | `forward_open` で作成した転送を閉じる (`bridge` で許可規則がある場合のみ) |

Table: ツール一覧

[`--tools`](#ツールの選択---tools) および [`--read-only`](#読み取り専用---read-only) で公開されたツールのみが一覧に含まれます。以降の表で「必須」列が空欄の引数は省略可能です。

## 使い方の案内

### help_get

エージェント向けの使い方を Markdown テキストで返します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `topic` | string | | トピック名。省略時は `overview`、`all` 指定時は全トピックを連結して返す |

Table: help の引数

| topic | 内容 |
|---|---|
| `overview` | 仕組み、ツール早見表、推奨手順 (先頭に接続先サマリーを付与) |
| `files` | `fs_read`、`fs_write`、ファイル操作ツール、`fs_manifest` |
| `edit` | `fs_edit` の使い方と置換規則 |
| `search` | glob 構文、`search_grep` の出力モード、`search_find` |
| `commands` | `exec_run`、`exec_sudo`、`env_init`、`env_clear`、ツールの使い分け |
| `jobs` | バックグラウンド ジョブ、待機条件 (`until`、`idle_ms`)、入力送信、疑似端末、シグナル |
| `network` | `net_*` ツールの使い方と引数例 |
| `admin` | プロセス、サービス、システム ログ、ディスク、レジストリ操作 |
| `transfer` | `transfer_push`、`transfer_pull`、および `bridge` なしでの分割転送 |
| `encoding` | 文字コードと改行コードの扱い |
| `windows` | Windows 接続先での注意点、MSVC Build Tools の環境設定 |
| `policy` | 制限オプションとエージェント動作への影響、`env_init` と `PATH` の注意点 |
| `limits` | 出力上限、タイムアウト、エラー処理、操作ログ (先頭に接続先サマリーを付与) |

Table: help の topic

接続先サマリーには、ホスト名、OS・アーキテクチャー、ユーザー、作業ディレクトリ、既定シェル、既定文字コード、出力上限、タイムアウト、公開ツール グループ表、および適用中の制限表が含まれます。未知の `topic` を指定した場合は有効なトピック一覧を添えてエラーを返します。  
各トピックは MCP リソース `backscratcher://help/<topic>` としても読み取れます。

## コマンド実行

### exec_run

コマンドを実行し、終了を待って結果を返します。シェル コマンド ラインを渡す `command` と、シェルを介さず直接起動する `argv` のいずれか一方を指定します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `command` | string | ※ | シェルに渡すコマンド ライン |
| `argv` | string[] | ※ | シェルを介さず起動するプログラムと引数 (先頭要素がプログラム) |
| `shell` | string | | `command` を解釈するシェル。省略時は OS 既定シェル ([シェル](#シェル) を参照) |
| `cwd` | string | | 作業ディレクトリ。省略時は `backscratcher` の作業ディレクトリ |
| `env` | object | | 追加・上書きする環境変数 (キーと値のマップ) |
| `stdin` | string | | 標準入力へ渡すテキスト (書き込み後にクローズ。省略時は空入力) |
| `timeout_sec` | integer | | タイムアウト秒数。省略時は `--timeout`、上限は `--max-timeout` |
| `output_charset` | string | | 標準出力・標準エラーの文字コード。省略時は `auto` ([文字コードの指定](#文字コードの指定)) |
| `stdin_charset` | string | | `stdin` の変換先文字コード。省略時は `utf-8`。Windows の PowerShell に `utf-8` 以外を指定した場合は、PowerShell がそのコード ページで読む前提で渡す ([シェル](#シェル))。`auto` は指定不可 |

Table: exec_run の引数 (※ `command` と `argv` のいずれか一方が必須)

呼び出しごとに新しいプロセスを起動するため、前回の `cd` や環境変数変更は引き継がれません (`cwd` と `env` で指定してください)。環境を後の実行へ引き継ぐ必要があるセットアップ スクリプト (`vcvars64.bat` や `env.sh` など) には、`env_init` を使います。

### セッション環境

セットアップ スクリプトが設定する環境変数を後続の実行へ引き継ぐには `env_init` を使います。引数は `command` (必須)、`shell`、`cwd`、`timeout_sec`、`output_charset` です。セットアップの成功時は `applied` と追加・変更・削除された名前を返し、失敗時は `applied: false`、`reason`、終了コードと出力を返します。環境変数の値は応答しません。

```json
{"shell":"bash","command":". ./env.sh","cwd":"/srv/app","timeout_sec":120}
```

`env_init` は成功時に前のセッション環境を置き換えます。失敗時は前の状態を保ちます。セッション環境は `exec_run` と `job_start` (疑似端末を含む) に適用し、`env_clear` または接続終了まで同じ接続内で共有します。`exec_sudo`、管理ツール、`env_init` 自身には適用しません。初期化コマンドを実行する前に利用者へ使うスクリプトを確認し、パスを推測しないでください。既存の状態は `sys_get_info` の `session_env` で確認できます。詳細は [セッション環境](session-env.md) を参照してください。

`env_clear` は引数なしで、`cleared` と消去した変数数 `variables` を返します。すでに空の場合も成功し、`cleared: false` になります。

| `env_init` の出力 | 型 | 内容 |
|---|---|---|
| `applied` | boolean | 新しい環境を適用したか |
| `reason` | string | 失敗理由。失敗時に返す |
| `message` | string | 次の対応、または変更がなかった場合の補足 |
| `added`、`changed`、`removed` | string[] | 適用時の変数名。値は含まず、空配列も返す |
| `exit_code`、`stdout`、`stderr` | integer、string、string | 初期化コマンドの結果 |

Table: env_init の主な出力

| reason | 内容 |
|---|---|
| `exit_code` | コマンドまたは後処理が失敗。出力を確認して修正する |
| `timed_out` | タイムアウト。`timeout_sec` を増やすかコマンドを簡素化する |
| `cancelled` | 呼び出しが中断された |
| `capture_failed` | 終了コード 0 だが環境を取得できなかった |

Table: env_init の失敗理由

| 出力 | 型 | 内容 |
|---|---|---|
| `exit_code` | integer | 終了コード (シグナル終了時等は `-1`) |
| `stdout` | string | 標準出力 |
| `stderr` | string | 標準エラー |
| `stdout_truncated` | boolean | 標準出力が切り詰められた場合に `true` |
| `stderr_truncated` | boolean | 標準エラーが切り詰められた場合に `true` |
| `stdout_charset` | string | 標準出力を UTF-8 以外から変換した場合の元文字コード |
| `stderr_charset` | string | 標準エラーを UTF-8 以外から変換した場合の元文字コード |
| `timed_out` | boolean | タイムアウトにより強制終了した場合に `true` |
| `cancelled` | boolean | クライアントのキャンセル要求により強制終了した場合に `true` |
| `left_running` | boolean | 強制終了しようとしたコマンドが終わらず、接続先に残っている可能性がある場合に `true` (`exec_sudo` と、`sudo` を指定した管理ツールで起こりうる) |
| `pid` | integer | `left_running` の場合に、残っている可能性があるプロセスの ID |
| `duration_ms` | integer | 実行時間 (ミリ秒) |

Table: exec_run の出力

タイムアウト時は子孫プロセスを含めて強制終了し、それまでの出力と `timed_out: true` を返します。  
リクエストに `progressToken` がある場合は 1 秒ごとに `notifications/progress` (経過秒数、出力バイト数、最終行) を送ります。最終行は、結果と同じく出力エンコーディングで UTF-8 に変換した文字列で、`--redact` と `--redact-pattern` による伏せ字を適用します (`exec_sudo` の `password` も伏せます)。`notifications/cancelled` 受信時は即座にプロセス ツリーを強制終了します。

```json
{"command": "systemctl status nginx --no-pager", "timeout_sec": 10}
```

```json
{"argv": ["git", "-C", "/srv/app", "log", "-5", "--oneline"]}
```

```json
{"command": "Get-Service | Where-Object Status -eq Running", "shell": "powershell"}
```

```json
{"command": "dir C:\\work", "shell": "cmd"}
```

## 長時間の実行 (ジョブ)

ビルドやログ監視など長時間を要するコマンドは、バックグラウンド ジョブとして実行します。

```mermaid
---
title: ジョブの状態
---
stateDiagram-v2
    direction LR
    [*] --> running : job_start
    note right of running
        job_stop
        (kill 以外のシグナル)
        は running に戻る
    end note
    running --> ended : コマンド終了
    running --> ended : job_stop、タイムアウト、<br/>backscratcher 終了
    ended --> [*] : 終了済みジョブが<br/>50 件を超過、または<br/>backscratcher 終了
```

- ジョブ ID は `job-1`、`job-2` のように `backscratcher` プロセスごとに連番で採番します。
- 入出力方式はパイプ接続 (既定) と疑似端末接続 (`pty: true`) の 2 種類です。
- 標準出力と標準エラーは単一ストリームに統合し、UTF-8 変換後に保持します (`offset` や `output_bytes` は変換後 UTF-8 のバイト数です)。
- 出力リング バッファーは直近の少なくとも `--max-output` の 4 倍 (既定 256 KiB) を保持し、それを超えた古い出力から破棄します。
- 終了済みジョブは直近 50 件まで保持し、超過分は古いものから破棄します。
- `backscratcher` プロセス終了時 (SSH 切断時) には実行中の全ジョブが停止します。

### job_start

コマンドをバックグラウンドで起動し、ジョブ状態を即座に返します。引数は [`exec_run`](#exec_run) の引数に次の項目を追加したものです (`timeout_sec` 省略時は無制限、指定時も `--max-timeout` の制限を受けません)。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `stdin_open` | boolean | | 標準入力を開いたままにし、[`job_write`](#job_write) で後から送信できるようにする (`stdin` 指定時は初期入力として送信) |
| `pty` | boolean | | 疑似端末を割り当てて起動する |
| `cols` | integer | | `pty` の端末列数 (省略時は `120`) |
| `rows` | integer | | `pty` の端末行数 (省略時は `40`) |

Table: job_start に固有の引数

#### 疑似端末 (pty)

`pty: true` を指定すると、疑似端末を割り当ててコマンドを起動します。端末を要求するプログラム (`sudo`、`ssh`、REPL、`top`、パイプ接続時に出力をバッファリングするプログラムなど) に使用します。

| 項目 | Linux | Windows |
|---|---|---|
| 実装 | pty (新規セッションを作成し制御端末に設定) | ConPTY (Windows 10 1809 / Windows Server 2019 以降) |
| 環境変数 | `TERM` 未設定時に `xterm-256color` を設定 | 変更なし |
| PowerShell | | `-NonInteractive` を付けずに起動 (`Read-Host` 等が利用可能) |

Table: 疑似端末

- 標準出力・標準エラーは端末出力として統合され、入力は常に開いた状態で起動します。
- コマンド終了後も子孫プロセスが端末を開いている場合は、最大 2 秒待ってから端末を閉じます。
- 出力は仮想端末エミュレーター (`github.com/charmbracelet/x/vt`) にも入力され、`job_read` の `screen: true` で現在の画面状態を取得できます。カーソル位置照会などの端末クエリにも仮想端末が応答します。

出力スキーマは [ジョブの状態](#ジョブの状態) です。

### job_read

ジョブの出力を指定オフセットから読み取り、現在のジョブ状態とともに返します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `id` | string | ○ | ジョブ ID |
| `offset` | integer | | 読み取り開始位置 (開始からの累積バイト数。継続時は前回の `next_offset`、負値は末尾からのバイト数を指定) |
| `max_bytes` | integer | | 最大読み取りバイト数 (省略時および上限は `--max-output`) |
| `wait_sec` | integer | | 最大待機秒数 (上限 300 秒。ジョブ終了時は即座に戻る) |
| `until` | string | | `offset` 以降の出力がこの正規表現に一致するまで待機する。照合の対象は、`offset` 以降でリング バッファーに残っている出力の全体 |
| `idle_ms` | integer | | 出力到着後、このミリ秒間新しい出力が途絶えるまで待機する |
| `raw` | boolean | | `pty` ジョブで端末制御シーケンスを除去せずにそのまま返す |
| `screen` | boolean | | `pty` ジョブでストリーム出力ではなく現在の端末画面を返す |

Table: job_read の引数

`wait_sec` のみを指定した場合は、`offset` 以降に新しい出力が到着した時点で戻ります。  
`pty` ジョブの出力は既定で次の整形を行ってから返し (`until` の照合も整形後テキストに対して行います)、`raw: true` 指定時のみ未加工で返します。

- 色、カーソル移動、ウィンドウ タイトル等の ANSI エスケープ シーケンスを除去
- CRLF を LF に統一し、行途中の CR による上書き (プログレス バー等) は最終表示内容のみを残す
- バック スペースで直前文字を消去し、タブ・改行以外の制御文字を除去
- チャンク末尾で途切れたエスケープ シーケンスは手前までを返し、`next_offset` をそのシーケンスの先頭に設定

| 出力 | 型 | 内容 |
|---|---|---|
| `status` | object | [ジョブの状態](#ジョブの状態) |
| `matched` | boolean | `until` の正規表現に一致した場合に `true` |
| `output` | string | 読み取った出力 |
| `next_offset` | integer | 次回の読み取り開始位置 |
| `more` | boolean | `next_offset` 以降に未読出力が残っている場合に `true` |
| `dropped` | integer | `offset` より前でリング バッファーから破棄されたバイト数 |
| `cursor_row`、`cursor_col` | integer | `screen: true` の場合のカーソル行・列 (0 始まり) |

Table: job_read の出力

#### 画面の状態 (screen)

`screen: true` を指定すると、`top`、`vi`、`less` などの全画面プログラム向けに、現在の端末画面 (`rows` 行、末尾空白除去済み) を改行区切りで `output` に返し、カーソル位置を `cursor_row`、`cursor_col` に返します。`offset` と `max_bytes` は無視され、`wait_sec`、`until`、`idle_ms` の待機完了時点の画面と累積バイト数 (`next_offset`) を返します (`pty` 以外のジョブではエラーになります)。

```json
{"id": "job-3", "screen": true, "wait_sec": 5, "idle_ms": 500}
```

### job_write

`stdin_open` または `pty` で起動したジョブへ入力を送信します。入力のクローズや PTY の端末サイズ変更も行えます。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `id` | string | ○ | ジョブ ID |
| `input` | string | | 送信するテキスト (改行は自動付与されないため、行送信時は末尾に `\n` を含める) |
| `close` | boolean | | `input` 送信後に標準入力を閉じる (`pty` ジョブでは Linux は Ctrl-D、Windows は Ctrl-Z + Enter を送信) |
| `cols`、`rows` | integer | | `pty` ジョブの端末サイズを変更する (両方指定が必要) |

Table: job_write の引数 (`input`、`close`、`cols` と `rows` のいずれかが必須)

| 出力 | 型 | 内容 |
|---|---|---|
| `status` | object | [ジョブの状態](#ジョブの状態) |
| `bytes_written` | integer | 書き込んだバイト数 (文字コード変換後) |

Table: job_write の出力

`input` は `job_start` の `stdin_charset` に変換して送信します。子プロセスが読み取らず 10 秒以内に書き込みが完了しない場合はエラーを返します (残りはバックグラウンドで送信を継続します)。  
`pty` ジョブでは制御キーを文字コードとして送信します (Ctrl-C は `\u0003`、Ctrl-D は `\u0004`、Esc は `\u001b`、上矢印は `\u001b[A`)。

```json
{"id": "job-3", "input": "y\n"}
```

```json
{"id": "job-4", "input": "\u0003"}
```

### job_stop

ジョブにシグナルを送るかプロセス ツリーごと強制終了し、終了を待ってから状態を返します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `id` | string | ○ | ジョブ ID |
| `signal` | string | | `kill` (既定)、または Linux で `interrupt`、`terminate`、`hangup`、`quit`、`stop`、`continue`、`usr1`、`usr2` (`pty` ジョブでは Windows でも `interrupt` が利用可能) |
| `wait_sec` | integer | | 終了待機秒数 (省略時は `5`) |

Table: job_stop の引数

| signal | 動作 |
|---|---|
| `kill` | 子孫プロセスを含めて強制終了する ([終了のさせ方](#終了のさせ方)) |
| `interrupt` (`pty` ジョブ) | 端末へ Ctrl-C を送信する (Linux / Windows 共通) |
| その他 (Linux) | ジョブのプロセス グループへシグナルを送信する |

Table: job_stop のシグナル

`kill` 以外のシグナルではプロセスが終了しない場合があるため、返却された `status.running` を確認してください。終了済みジョブに対する `kill` はエラーになりませんが、それ以外のシグナルはエラーになります。

### job_list

現在のセッションで開始した全ジョブの状態を開始順に返します (引数なし)。

| 出力 | 型 | 内容 |
|---|---|---|
| `jobs` | object[] | [ジョブの状態](#ジョブの状態) の配列 |

Table: job_list の出力

### ジョブの状態

| 項目 | 型 | 内容 |
|---|---|---|
| `id` | string | ジョブ ID |
| `command` | string | 実行コマンド (`argv` 指定時は空白連結文字列) |
| `pid` | integer | プロセス ID |
| `pty` | boolean | 疑似端末ジョブの場合に `true` |
| `running` | boolean | 実行中の場合に `true` |
| `stdin_open` | boolean | 標準入力が開いており `job_write` 可能な場合に `true` |
| `exit_code` | integer | 終了コード (終了時のみ) |
| `signal` | string | 直近の `job_stop` で送信したシグナル (`kill` を除く) |
| `output_charset` | string | 出力を UTF-8 以外から変換した場合の元文字コード |
| `error` | string | プロセス待機処理で発生したエラー (通常は省略) |
| `started_at` | string | 開始時刻 (RFC 3339) |
| `ended_at` | string | 終了時刻 (RFC 3339、終了時のみ) |
| `output_bytes` | integer | これまでの累積出力バイト数 |

Table: ジョブの状態

## ファイル操作

### fs_list

ディレクトリ内の項目を名前順で返します。シンボリック リンクはリンク自体の情報を返し、リンク先はたどりません。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | | ディレクトリのパス (省略時は作業ディレクトリ) |
| `max_entries` | integer | | 最大取得件数 (省略時は `1000`、上限は `10000`) |
| `offset` | integer | | 読み飛ばす件数 (前回の `next_offset` を渡すと続きを返す) |

Table: fs_list の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | ディレクトリの絶対パス |
| `entries` | object[] | 項目配列 (`name`、`type` [`file`/`dir`/`symlink`/`other`]、`size`、`mode`、`mod_time` [RFC 3339]) |
| `truncated` | boolean | `max_entries` または出力の上限で打ち切った場合に `true` |
| `next_offset` | integer | 打ち切った場合の続きの位置 |

Table: fs_list の出力

### fs_stat

ファイルまたはディレクトリの属性を返します。対象がシンボリック リンクの場合は、既定ではリンク自体の属性を返し、`follow` を指定するとリンク先の属性を返します (`stat -L` と同じ)。Windows のジャンクションも、`follow` でリンク先をたどります。シンボリック リンクのリンク先 (`link_target`) は、`follow` によらず返します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | 対象パス |
| `follow` | boolean | | リンクをたどり、リンク先の属性を返す。リンク先が存在しない場合はエラー (`missing_ok` の指定時は `exists: false`) |
| `missing_ok` | boolean | | パスが存在しない場合も成功し、`exists: false` を返す ([`fs_remove`](#fs_remove) の `missing_ok` と同じ意味)。省略時は、存在しないパスはエラー |

Table: fs_stat の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 絶対パス |
| `exists` | boolean | パスが存在するか。`false` になるのは `missing_ok` の指定時だけで、そのとき `entry` と `available_bytes` は省略する |
| `entry` | object | 属性 ([`fs_list`](#fs_list) の要素と同一形式) |
| `link_target` | string | シンボリック リンクのリンク先 (`follow` でリンク先が存在しない場合も返す) |
| `available_bytes` | integer | パスを含むファイル システムで接続ユーザーが使用できる空き容量 (取得できない場合は省略)。大きなファイルを配置する前の確認に使用する |

Table: fs_stat の出力

### fs_read

ファイルを読み取ります。引数に応じて次の 3 モードで動作します。

| モード | 指定方法 | 用途 |
|---|---|---|
| 行範囲 (テキスト) | `line_start` を指定 (`content_encoding: "text"`) | ソース コードやログの特定行範囲を読む |
| バイト範囲 (テキスト) | `line_start` を省略 (`content_encoding: "text"`) | 先頭または指定オフセットから順に読む |
| バイト範囲 (base64) | `content_encoding: "base64"` を指定 | バイナリ ファイルをそのまま読み取る |

Table: fs_read の読み方

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | ファイルのパス |
| `content_encoding` | string | | `content` の表し方。`text` (既定、`charset` で復号) または `base64` (バイト列のまま) |
| `charset` | string | | `text` モード時の文字コード (省略時は `auto`、[文字コードの指定](#文字コードの指定)) |
| `line_start` | integer | | 読み取り開始行 (1 始まり。指定時は `offset` と `max_bytes` を無視) |
| `max_lines` | integer | | 読み取る行数 (省略時は `2000`) |
| `line_numbers` | boolean | | 各行の先頭に 6 桁右寄せの行番号とタブを付与する (`line_start` 指定時のみ有効) |
| `offset` | integer | | 読み取り開始バイト位置 (省略時は `0`) |
| `max_bytes` | integer | | 最大読み取りバイト数 (省略時は上限まで) |

Table: fs_read の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 絶対パス |
| `size` | integer | ファイル システムが報告するファイル サイズ (バイト)。`/proc` のファイルなど、サイズを報告しないファイルでは `0` |
| `content_encoding` | string | `text` または `base64` |
| `charset` | string | `text` モードで使用した文字コード (`fs_write` に渡して形式を維持可能) |
| `bom` | boolean | 先頭に BOM がある場合に `true` (BOM 自体は `content` に含めない) |
| `newline` | string | `content` 内の改行種別 (`lf`、`crlf`、`cr`、`mixed`) |
| `content` | string | 読み取った内容 |
| `eof` | boolean | 読み取りがファイル末尾で止まった場合に `true`。要求した範囲がちょうど末尾で終わった場合は `false` で、次の読み取りが空の `content` と `true` を返す |
| `next_offset` | integer | バイト範囲モードでの次回読み取り開始位置 |
| `next_line` | integer | 行範囲モードでの次回読み取り開始行 (`eof: false` の場合のみ) |
| `truncated` | boolean | 要求範囲の途中で出力上限に達した場合に `true` |

Table: fs_read の出力

- 読み取るのは通常のファイルだけです。ディレクトリ、名前付きパイプ (FIFO)、ソケット、デバイスは、開かずにエラーを返します。
- ファイル末尾は、`size` ではなく実際の読み取りで判定します。そのため、`/proc` のファイルのようにサイズを `0` と報告するファイルも末尾まで読め、読み取りの間に追記されたファイルは追記分まで読みます。
- `text` モードでは UTF-8 変換後のサイズで `--max-output` まで読み取ります。行範囲モードでは上限手前の行までを返し、1 行で上限を超える場合はその行を切り詰めて次行へ進めます。上限を超える部分はメモリに保持せずに読み捨てるため、改行のない大きなファイルでもメモリの使用量は `--max-output` 程度に収まります。
- `base64` モードではエンコード後サイズが `--max-output` に収まるよう、`--max-output` の 3/4 (既定 48 KiB) まで読み取ります。
- `line_numbers: true` で付与される行番号接頭辞 (`     12\t`) はファイル内容ではないため、`fs_edit` や `fs_write` には渡さないでください。

```json
{"path": "/var/log/nginx/error.log", "line_start": 1, "max_lines": 200}
```

```json
{"path": "C:/work/script.bat", "charset": "shift_jis", "line_start": 1}
```

```json
{"path": "C:/tools/app.exe", "content_encoding": "base64", "offset": 0}
```

### fs_write

ファイルへ書き込みます。既存ファイルの部分変更には、ファイル全体を再送する `fs_write` ではなく [`fs_edit`](#fs_edit) を使用してください。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | ファイルのパス |
| `content` | string | ○ | 書き込む内容 |
| `content_encoding` | string | | `content` の表し方。`text` (既定、`charset` で符号化) または `base64` (バイト列のまま) |
| `charset` | string | | `text` モード時の文字コード (省略時は `utf-8`、`auto` は指定不可) |
| `newline` | string | | `text` モード時の改行変換: `keep` (既定、無変換)、`lf`、`crlf` |
| `bom` | boolean | | 先頭に BOM を付与する (`utf-8`、`utf-16le`、`utf-16be` かつファイル先頭への書き込み時のみ有効) |
| `mode` | string | | `overwrite` (既定)、`append`、`create` |
| `offset` | integer | | 書き込み開始バイト位置 (ファイルを切り詰めず指定範囲のみを上書き) |
| `make_dirs` | boolean | | 親ディレクトリが存在しない場合に作成する。Linux では `0755` から umask の分を除いた権限 (`umask 022` と `002` では `0755`、`027` では `0750`、`077` では `0700`)。Windows では親フォルダーのアクセス許可を継承する |
| `perm` | string | | 新規作成時の 8 進数パーミッション (例: `0600`、既定 `0644`。Windows では無視) |
| `atomic` | boolean | | 一時ファイルへ書き込んでからリネームで置き換える (`mode: "overwrite"` かつ `offset` 未指定時のみ有効) |

Table: fs_write の引数

| mode | `offset` 未指定時 | `offset` 指定時 |
|---|---|---|
| `overwrite` (既定) | なければ作成し、あれば切り詰めて全体を書き換える | なければ作成し、切り詰めずに `offset` から書き込み長のみを上書きする |
| `append` | なければ作成し、あれば末尾へ追記する | 指定不可 (エラー) |
| `create` | なければ作成し、既存ならエラーにする | なければ作成して `offset` から書き込み、既存ならエラーにする |

Table: fs_write の mode と offset

`offset` に `0` を指定した場合も、未指定時と異なりファイルを切り詰めません。ファイル末尾より後ろの `offset` を指定すると、末尾から `offset` までが 0 バイトで埋められます。  
`text` モードでは改行変換、文字コード変換、BOM 付与の順に処理し、`charset` で表現できない文字が含まれる場合は文字と位置を示してエラーとし、ファイルへは書き込みません。

#### 原子的な置き換え (atomic)

既定の `overwrite` は既存ファイルをその場で書き換えるため、所有者・権限・リンク関係は維持されますが、書き込み中や中断時に不完全な内容が見えることがあります。  
`atomic: true` を指定すると (`fs_write` および `fs_edit`)、次の手順で原子的に置き換えます。

1. 対象がシンボリック リンクの場合はリンク先の実体ファイルを対象とします。
2. 同一ディレクトリに一時ファイル (`.<名前>.backscratcher-tmp-<乱数>`) を作成し、内容を書き込んで `fsync` します。新規作成では、`atomic` を指定しない場合と同じく、`perm` (既定 `0644`) から umask の分を除いた権限で作成します。
3. 既存ファイルを置き換える場合は、モード・所有者・グループを引き継ぎます。setgid のディレクトリなどで一時ファイルの所有者やグループが元のファイルと異なる場合も、元に合わせます (非 root で所有者が異なる等で引き継げない場合は一時ファイルを削除してエラーにします)。
4. リネームで対象ファイルを置き換えます (失敗時は一時ファイルを削除します)。

ACL、拡張属性、ハード リンクは引き継がれません。Windows では他プロセスが開いているファイルを置き換えられない場合があります。

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 絶対パス |
| `bytes_written` | integer | 書き込んだバイト数 |
| `size` | integer | 書き込み後のファイル サイズ (バイト) |

Table: fs_write の出力

```json
{"path": "/srv/data/image.bin", "content": "AAECAw==", "content_encoding": "base64", "offset": 1048576}
```

```json
{"path": "C:/work/run.bat", "content": "@echo off\necho 完了\n", "charset": "shift_jis", "newline": "crlf"}
```

### fs_edit

既存ファイル内の完全一致する文字列を置換します。ファイルの文字コード、BOM、改行コードを判定し、同じ形式で書き戻します。  
単一置換 (`old_string` と `new_string`) または複数置換 (`edits`) のいずれか一方を指定します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | ファイルのパス |
| `old_string` | string | ※ | 置換対象の文字列 (空白、インデント、改行を含め完全一致が必要) |
| `new_string` | string | | 置換後の文字列 (空文字列で削除) |
| `replace_all` | boolean | | 全一致箇所を置換する (省略時は一意に 1 箇所のみ一致しなければエラー) |
| `edits` | object[] | ※ | 複数置換の配列 (`old_string`、`new_string`、`replace_all`)。先頭から順に前の置換結果へ適用する |
| `charset` | string | | ファイルの文字コード (省略時は `auto`) |
| `dry_run` | boolean | | 置換結果の検証と抜粋生成のみを行い、ファイルへは書き込まない |
| `atomic` | boolean | | 一時ファイル経由で原子的に置き換える ([`fs_write`](#原子的な置き換え-atomic) と同じ) |

Table: fs_edit の引数 (※ `old_string` と `edits` のいずれか一方が必須)

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 絶対パス |
| `replacements` | integer | 置換した総箇所数 |
| `lines` | integer[] | 置換後の各箇所の開始行番号 (最大 50 件) |
| `snippet` | string | 置換箇所と前後 2 行の行番号付き抜粋 (最大 80 行) |
| `charset` | string | 読み書きに使用した文字コード |
| `bom` | boolean | BOM の有無 (元の状態を維持) |
| `newline` | string | 置換後の改行種別 |
| `size` | integer | 置換後のファイル サイズ (バイト) |
| `sha256` | string | 置換後のファイルの SHA-256 |
| `dry_run` | boolean | `dry_run` 指定時に `true` |

Table: fs_edit の出力

- いずれかの置換が失敗した場合はファイルを一切変更しません。
- `old_string` が見つからない場合、行前後の空白を除けば一致する行があればその行番号をエラーに含めます。複数箇所に一致して `replace_all` が未指定の場合は一致行番号 (最大 10 件) を返します。
- CRLF ファイルでは `old_string`・`new_string` 内の LF を CRLF として照合・書き込みします。
- 文字コードはファイル全体で単一のものとして判定し、デコード後に再エンコードして元バイト列と一致しない場合 (混在エンコーディングなど) は破損防止のためエラーにします。
- 対象ファイルの上限は 32 MiB です。

```json
{"path": "/etc/app/config.yml", "old_string": "  port: 8080\n", "new_string": "  port: 9090\n"}
```

```json
{"path": "src/main.c", "edits": [
  {"old_string": "#include <stdio.h>\n", "new_string": "#include <stdio.h>\n#include <string.h>\n"},
  {"old_string": "MAX_LEN 64", "new_string": "MAX_LEN 256", "replace_all": true}
]}
```

### fs_mkdir

ディレクトリを作成します (親ディレクトリも再帰的に作成します)。権限は `fs_write` の `make_dirs` と同じです (Linux では `0755` から umask の分を除いた権限)。すでにディレクトリが存在する場合はエラーにならず `created: false` を返し、同名ファイルが存在する場合はエラーにします。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | 作成するディレクトリのパス |

Table: fs_mkdir の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 絶対パス |
| `created` | boolean | 新規作成した場合に `true`、既存だった場合に `false` |

Table: fs_mkdir の出力

### fs_move

ファイルまたはディレクトリを移動・リネームします。ファイル システム (Windows ではドライブ) をまたぐ場合は、[`fs_copy`](#fs_copy) と同じ方法でコピーした後に移動元を削除します。コピーの前に空き容量を確かめ、コピーが取り消しや失敗で途中で終わった場合は、作ったものを消して移動元を残します。コピーが完了した後の移動元の削除は、取り消しで止めません (移動先と移動元の両方が欠けた状態を作らないためです)。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `source` | string | ○ | 移動元のパス |
| `destination` | string | ○ | 移動先のパス (親ディレクトリではなく移動後の完全パス) |
| `overwrite` | boolean | | 移動先に既存ファイルがある場合に上書きする (移動先がディレクトリの場合はエラー) |
| `make_dirs` | boolean | | 移動先の親ディレクトリが存在しない場合に作成する (権限は `fs_write` の `make_dirs` と同じ) |

Table: fs_move の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `source` | string | 移動元の絶対パス |
| `destination` | string | 移動先の絶対パス |
| `copied` | boolean | ファイル システムをまたぎコピーと削除で移動した場合に `true` |

Table: fs_move の出力

### fs_copy

ファイルをコピーします。`recursive: true` を指定するとディレクトリを再帰的にコピーします。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `source` | string | ○ | コピー元のパス |
| `destination` | string | ○ | コピー先のパス (コピー後の完全パス) |
| `recursive` | boolean | | ディレクトリをコピーする場合に必須 |
| `overwrite` | boolean | | コピー先の既存ファイルを上書きする (ディレクトリ同士の場合は内容をマージする)。コピー先にあるシンボリック リンクは、リンク先へ書き込まず、リンクを削除してファイルに置き換える。コピー先の同名の項目がファイルまたはシンボリック リンクで、コピー元がディレクトリの場合はエラー |
| `make_dirs` | boolean | | コピー先の親ディレクトリが存在しない場合に作成する (権限は `fs_write` の `make_dirs` と同じ) |

Table: fs_copy の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `source` | string | コピー元の絶対パス |
| `destination` | string | コピー先の絶対パス |
| `files` | integer | コピーしたファイル数 |
| `dirs` | integer | 作成したディレクトリ数 |
| `symlinks` | integer | 再作成したシンボリック リンク数 |
| `bytes` | integer | コピーした総バイト数 |

Table: fs_copy の出力

ファイルのパーミッションと更新時刻を引き継ぎ、シンボリック リンクは同じリンク先を指すリンクとして再作成します (通常ファイル・ディレクトリ・シンボリック リンク以外の特殊ファイルはスキップします)。コピー先がコピー元ディレクトリの内部にある場合はエラーにします。

- コピーの前に、コピー元のファイルの合計の大きさとコピー先の空き容量を比べ、足りない場合は何も書かずにエラーにします。
- 呼び出しの取り消しは、ファイルの間と、ファイルの書き込みの途中 (1 MiB ごと) で確かめます。
- 取り消しや失敗で途中で終わった場合は、この呼び出しで新しく作ったファイル、ディレクトリ、シンボリック リンクを、作った順の逆に削除します。
- `overwrite` で既存のファイルを置き換える場合は、同じディレクトリの一時ファイル (`.<名前>.backscratcher-tmp-<乱数>`) に書いてから名前を変えます。名前を変える前に止まった場合は、元のファイルが残ります。名前を変えた後のファイルは、途中で終わっても元に戻りません。

### fs_remove

ファイル、シンボリック リンク、ディレクトリを削除します。ファイル システムのルート (`/`、`C:\` 等) および `backscratcher` 実行ユーザーのホーム ディレクトリ自体の削除は拒否します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | 削除対象のパス (シンボリック リンクはリンク自体を削除) |
| `recursive` | boolean | | 空でないディレクトリを削除する場合に必須 |
| `missing_ok` | boolean | | 対象が存在しない場合もエラーにしない |

Table: fs_remove の引数

`recursive` の削除は、項目ごとに呼び出しの取り消しを確かめます。取り消した場合は、それまでに削除した項目は戻りません。

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 絶対パス |
| `removed` | boolean | 削除した場合に `true` (`missing_ok` で不在だった場合は `false`) |
| `type` | string | 削除した対象の種類 (`file`、`dir`、`symlink`、`other`) |

Table: fs_remove の出力

## 検索

`search_grep`、`search_find`、`fs_manifest` は指定ディレクトリ配下を名前順で再帰走査します。

- `path` がディレクトリへのシンボリック リンク (Windows ではジャンクションも) の場合は、`path` だけをたどってリンク先のディレクトリを走査します。結果のパスは `path` を基準とします (例: `/var/www/current -> releases/42` の `path` に `/var/www/current` を指定すると、`/var/www/current/app.js` を返します)。
- `path` より下のシンボリック リンクはたどりません。
- `exclude_dirs` に指定されたディレクトリ名 (省略時は `[".git", ".hg", ".svn"]`、空配列 `[]` 指定時は除外なし) には降りません。
- 権限不足等で読み取れなかった項目はスキップし、件数を `skipped` に返します。
- 結果のパスは引数の `path` を基準とした形式で返します (`path` が相対パスなら結果も相対パス)。

### glob

`search_grep`・`fs_manifest` の `include`、および `search_find` の `pattern` で使用する glob 構文は次のとおりです (Windows では大文字・小文字を区別せず、`\` も区切りとして扱います)。

| 書式 | 意味 |
|---|---|
| `/` を含まない (`*.go`) | ベース名 (パスの末尾要素) と照合 |
| `/` を含む (`src/**/*.ts`) | `path` からの相対パス (`/` 区切り、先頭の `./` は無視) と照合 |
| `*`、`?` | 単一パス要素内の任意文字列・任意 1 文字 |
| `**` | 0 個以上のディレクトリ階層 (`**/test/*.py`) |
| `[abc]`、`[a-z]` | 文字クラス |
| `{a,b}` | いずれかの文字列 (`*.{yml,yaml}`、入れ子不可) |

Table: glob の構文

### search_grep

ファイル内容を正規表現またはリテラル文字列で検索します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `pattern` | string | ○ | 正規表現 ([RE2 構文](https://github.com/google/re2/wiki/Syntax)、後方参照・先読みは非対応) |
| `path` | string | | 検索対象のディレクトリまたはファイル (省略時は作業ディレクトリ) |
| `include` | string | | 対象ファイルの [glob](#glob) (例: `*.go`、`src/**/*.ts`) |
| `exclude_dirs` | string[] | | 走査から除外するディレクトリ名 |
| `gitignore` | boolean | | `.gitignore` 対象を除外する (省略時は `true`、[.gitignore の扱い](#gitignore-の扱い)) |
| `ignore_case` | boolean | | 大文字・小文字を区別しない |
| `literal` | boolean | | `pattern` をメタ文字なしの固定文字列として検索する |
| `output_mode` | string | | `content` (既定、一致行と前後行)、`files` (一致ファイル パスのみ)、`count` (ファイル別一致行数) |
| `context` | integer | | `content` モードで一致行の前後に含める行数 (`grep -C`、上限は `50`) |
| `before`、`after` | integer | | 一致行の前・後に含める行数 (`context` より優先、`grep -B` / `-A`、上限は `50`) |
| `max_matches` | integer | | 最大取得件数 (`content` は一致行数、`files`・`count` はファイル数。省略時は `200`、上限は `2000`) |
| `offset` | integer | | 読み飛ばす件数 (前回の `next_offset` を渡すと続きを返す) |
| `max_file_bytes` | integer | | このサイズを超えるファイルをスキップする (省略時は 10 MiB) |
| `charset` | string | | ファイルの文字コード (省略時は `auto`) |
| `multiline` | boolean | | 複数行にまたがるパターンをファイル全体に対して照合する |

Table: search_grep の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `matches` | object[] | `content` モード時の一致配列 (`path`、`line`、`end_line` [`multiline` 時]、`text` [最大 500 バイト]、`before`、`after`、`charset`) |
| `files` | object[] | `files`・`count` モード時の一致ファイル配列 (`path`、`count`) |
| `files_scanned` | integer | 検査したファイル数 |
| `files_matched` | integer | 一致があったファイル数 |
| `skipped` | integer | 読み取れなかった項目数 |
| `skipped_large` | integer | サイズ上限超過でスキップしたファイル数 |
| `long_line_files` | integer | 1 MiB を超える行があり、その行の 1 MiB より後ろを照合しなかったファイル数 (0 の場合は省略) |
| `truncated` | boolean | `max_matches` または出力の上限で打ち切った場合に `true` |
| `next_offset` | integer | 打ち切った場合の続きの位置 |

Table: search_grep の出力

通常ファイル以外、先頭 8000 バイトに NUL を含むバイナリ ファイル (UTF-16 BOM 付きまたは `charset` に UTF-16 指定時を除く)、`max_file_bytes` 超過ファイル、および `gitignore: true` 時の無視対象ファイルはスキップします。1 MiB を超える行は、先頭の 1 MiB だけで照合し、残りを読み捨てて次の行から検索を続けます (該当するファイルの数を `long_line_files` に返します)。

#### 複数の行にまたがる検索 (multiline)

`multiline: true` 指定時はファイル全体を UTF-8 に変換し、RE2 の `(?sm)` モード (`.` が改行にも一致、`^`・`$` が各行頭・行末に一致) で照合します。一致ごとに開始行 (`line`)、終了行 (`end_line`)、一致テキスト (`text`、最大 500 バイト) を返します (空文字一致は除外、32 MiB 超過ファイルは `skipped_large` に計上)。

```json
{"pattern": "func \\w+\\(ctx context\\.Context.*?\\n\\}", "path": "/srv/app", "include": "*.go", "multiline": true}
```

```json
{"pattern": "TODO", "path": "/srv/app", "include": "*.{c,h}", "output_mode": "count"}
```

```json
{"pattern": "connect(", "literal": true, "path": "/srv/app/src", "context": 3}
```

### .gitignore の扱い

`search_grep` と `search_find` は既定 (`gitignore: true`) で次の規則ファイルを順に評価し、無視対象をスキップします (グローバルの `core.excludesFile` は読み取りません)。

1. リポジトリの `.git/info/exclude` (検索起点がリポジトリ内の場合)
2. リポジトリ ルート (`.git` があるディレクトリ) から検索起点までの各階層の `.gitignore`
3. 走査中に降りる各ディレクトリの `.gitignore`

深い階層の規則および同一ファイル内の後方の行が優先されます (`!pattern` による否定、`pattern/` によるディレクトリ限定、`**` に対応。無視されたディレクトリ自体には降りないため、その内部のファイルを `!` で復活させることはできません)。

### search_find

ファイル名または相対パスが [glob](#glob) に一致する項目を検索します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `pattern` | string | | glob パターン (省略時は全項目) |
| `path` | string | | 検索起点ディレクトリ (省略時は作業ディレクトリ) |
| `type` | string | | `file`、`dir`、または省略 (両方) |
| `exclude_dirs` | string[] | | 走査から除外するディレクトリ名 |
| `gitignore` | boolean | | `.gitignore` 対象を除外する (省略時は `true`) |
| `sort` | string | | `path` (既定、走査順) または `mtime` (更新日時の新しい順、最大 10 万件まで収集してソート) |
| `max_results` | integer | | 最大取得件数 (省略時は `1000`、上限は `10000`) |
| `offset` | integer | | 読み飛ばす件数 (`mtime` ソート時はソート後の位置。前回の `next_offset` を渡すと続きを返す) |

Table: search_find の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `paths` | string[] | 一致したパスの配列 (`path` 自体は含めない) |
| `skipped` | integer | 読み取れなかった項目数 |
| `truncated` | boolean | `max_results`、出力の上限、または `mtime` ソート時の 10 万件上限で打ち切った場合に `true` |
| `next_offset` | integer | `max_results` または出力の上限で打ち切った場合の続きの位置 |

Table: search_find の出力

## 差分の確認

### fs_manifest

指定ディレクトリ配下の通常ファイル (または単一ファイル) の相対パス、サイズ、パーミッション、SHA-256 ハッシュの一覧を返します。ローカルのソース ツリーとハッシュを比較し、差分ファイルのみを特定する用途に使用します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | | 基準ディレクトリまたは単一ファイル (省略時は作業ディレクトリ) |
| `include` | string | | 対象ファイルの [glob](#glob) |
| `exclude_dirs` | string[] | | 走査から除外するディレクトリ名 (省略時は `[".git", ".hg", ".svn"]`) |
| `max_files` | integer | | 最大取得ファイル数 (省略時は `2000`、上限は `20000`) |
| `offset` | integer | | 読み飛ばすファイル数 (前回の `next_offset` を渡すと続きを返す) |

Table: fs_manifest の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `root` | string | 基準ディレクトリの絶対パス |
| `files` | object[] | ファイル情報の配列 (`path` [常に `/` 区切り]、`size`、`mode` [8 進数文字列]、`sha256` [小文字 16 進数]) |
| `skipped` | integer | 読み取れなかった項目数 |
| `truncated` | boolean | `max_files` または出力の上限で打ち切った場合に `true` |
| `next_offset` | integer | 打ち切った場合の続きの位置 |

Table: fs_manifest の出力

## 特権実行

### exec_sudo

Linux の接続先で `sudo` 経由のコマンドを実行します (Windows では公開されません)。出力スキーマは [`exec_run`](#exec_run) と同一です。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `command` | string | ○ | 実行するコマンド ライン |
| `user` | string | | 実行ユーザー (省略時は `root`) |
| `cwd` | string | | 作業ディレクトリ |
| `stdin` | string | | コマンドの標準入力へ渡すテキスト |
| `password` | string | | `sudo` パスワード (`sudo` が要求した場合のみ askpass 経由で渡す) |
| `timeout_sec` | integer | | タイムアウト秒数 (省略時は `--timeout`、上限は `--max-timeout`) |
| `output_charset`、`stdin_charset` | string | | 入出力の文字コード ([`exec_run`](#exec_run) と同じ) |

Table: exec_sudo の引数

`password` 省略時は `sudo -n [-u <user>] -- sh -c '<command>'` を実行します。パスワードが必要な設定の場合はエラー終了し、`stderr` にメッセージが返ります。特定コマンドのみを `NOPASSWD` で許可している環境では、`exec_sudo` ではなく `exec_run` の `argv` で `sudo -n` を直接呼び出してください ([運用ガイド](operations.md#sudo-の設定) を参照)。

```json
{"argv": ["sudo", "-n", "/usr/bin/systemctl", "restart", "nginx"]}
```

#### パスワードを渡す場合

`password` 指定時は、`backscratcher` 自身を `SUDO_ASKPASS` ヘルパーとして `sudo -A [-u <user>] -- sh -c '<command>'` を実行します。

1. 呼び出しごとに権限 `0700` の一時ディレクトリと権限 `0600` の名前付きパイプ (FIFO) を作成し、パスワードを最大 3 回分書き込みます。
2. `SUDO_ASKPASS` に `backscratcher` のパス、`BACKSCRATCHER_ASKPASS` に FIFO のパスを設定して `sudo` を起動します (環境変数自体にはパスワードを含めません)。
3. `sudo` がパスワードを要求したときのみヘルパーが起動して FIFO から 1 行読み取って返し、終了後に FIFO と一時ディレクトリを削除します。

これにより `NOPASSWD` 環境や認証キャッシュ有効時でも、実行コマンドの標準入力にパスワードが混入しません。操作ログには `password: "<redacted>"` と記録され、出力 (`stdout`、`stderr`) にパスワード文字列が含まれた場合も `--redact` の有無にかかわらず `[REDACTED]` に置換されます。

## 環境情報

### sys_get_info

接続先の環境情報、公開ツール グループ、適用中のポリシー制限を返します (引数なし)。

| 出力 | 型 | 内容 |
|---|---|---|
| `os`、`arch` | string | OS (`linux` / `windows`) とアーキテクチャー (`amd64` / `arm64`) |
| `hostname` | string | ホスト名 |
| `user`、`uid` | string | ユーザー名 (Windows は `DOMAIN\user`) と UID (Windows は SID) |
| `home`、`cwd` | string | ホーム ディレクトリと `backscratcher` の作業ディレクトリ |
| `path_separator` | string | パス区切り文字 (`/` または `\`) |
| `default_shell` | string | `exec_run` の既定シェル |
| `console_charset`、`file_charset` | string | コンソールとテキスト ファイルの既定文字コード ([接続先の既定の文字コード](#接続先の既定の文字コード)) |
| `num_cpu` | integer | 論理 CPU 数 |
| `pid`、`executable` | integer、string | `backscratcher` のプロセス ID と実行ファイル パス |
| `version`、`go_version` | string | `backscratcher` のバージョンとビルド時の Go バージョン |
| `tool_groups` | string[] | 公開中のツール グループ一覧 |
| `restrictions` | string[] | 適用中の制限一覧 (`項目: 値`、制限がない場合は省略) |
| `permit_proxy`、`proxy_url_file` | boolean、string | クライアント経由 HTTP プロキシの有効状態と認証 URL ファイルのパス |
| `remote_dns`、`remote_dns_library`、`remote_dns_socket` | boolean、string、string | DNS 中継の有効状態とセッション専用アダプター・ソケットのパス |
| `remote_dns_listen` | string | DNS サーバーの待ち受けアドレス (`--remote-dns-listen` 指定時のみ) |
| `session_env` | object | `env_init` が公開されている場合、または `--init-command` が指定されている場合の状態 (`state`: `initializing`、`ready`、`failed`。`source`: `startup`、`env_init`)、初期化の有無 (`initialized`)、シェル (`shell`)、初期化の時刻 (`initialized_at`、RFC 3339)、追加・変更・削除された名前 (`added`、`changed`、`removed`。値は含まない) |
| `remote_dns_configured` | string[] | `--remote-dns-configure` が行った OS の設定の変更 (終了時に元へ戻す) |
| `permit_forward_local`、`permit_forward_remote` | boolean | 接続先で許可されたポート転送の方向 (`--permit-forward-local`、`--permit-forward-remote`) |
| `remote_forwards` | object[] | 接続先で待ち受け中のリモート転送 (`forward_id`、`address`)。待ち受けがない場合は省略 |

Table: sys_get_info の出力

## ネットワーク

ネットワーク ツールはすべて接続先マシンから通信を発信します (`localhost` は接続先自身を指します)。宛先は [`--allow-host`](#ネットワークの宛先---allow-host) で制限できます。

### net_request_http

HTTP / HTTPS リクエストを送信し、ステータス、ヘッダー、レスポンス本文を返します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `url` | string | ○ | リクエスト URL (`http` または `https`) |
| `method` | string | | HTTP メソッド (省略時は `GET`) |
| `headers` | object | | リクエスト ヘッダー (`Host` も指定可能) |
| `body` | string | | リクエスト本文 (`body_file` と排他) |
| `body_encoding` | string | | `text` (既定、UTF-8) または `base64` |
| `body_file` | string | | リクエスト本文として送信する接続先ファイルのパス |
| `unix_socket` | string | | 接続先とする Unix ドメイン ソケットのパス (例: `/var/run/docker.sock`) |
| `timeout_sec` | integer | | タイムアウト秒数 (省略時は `--timeout`、上限は `--max-timeout`) |
| `no_redirects` | boolean | | リダイレクトを追跡せず 3xx 応答をそのまま返す (既定は最大 10 回追跡) |
| `insecure` | boolean | | TLS 証明書の検証をスキップする |
| `ca_cert` | string | | 追加で信頼する CA 証明書 (PEM) の接続先パス |
| `client_cert`、`client_key` | string | | mTLS 用クライアント証明書・秘密鍵 (PEM) の接続先パス |
| `proxy` | string | | プロキシ URL または `none` (省略時は環境変数 `HTTP_PROXY` 等に従う)。URL を指定した場合、そのプロキシも `--allow-host` の検査の対象になる |
| `response_body_encoding` | string | | `auto` (既定)、`text`、`base64` |
| `max_bytes` | integer | | レスポンス本文の最大取得バイト数 (省略時および上限は `--max-output`)。これを超える本文は、上限で受信をやめる |
| `save_to` | string | | レスポンス本文を結果に含めず接続先ファイルへ保存する (サイズ上限なし)。同じディレクトリの一時ファイルに書き、本文をすべて受信してから名前を変えるため、途中で失敗した場合は保存先が元のまま残る。`Content-Length` が保存先の空き容量を超える場合は保存前にエラー。2xx 以外の応答は保存せず、`HTTP <状態コード>: not saved to <パス>` と本文の先頭 (出力の上限まで) のエラーにする |

Table: net_request_http の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `status`、`status_text`、`proto` | integer、string、string | ステータス コード、ステータス文字列、プロトコル (`HTTP/1.1` 等) |
| `headers` | object | レスポンス ヘッダー (複数値は `, ` で連結) |
| `response_body`、`response_body_encoding`、`response_body_charset` | string | 本文、本文の表し方 (`text` / `base64`)、変換元文字コード |
| `response_body_bytes` | integer | 本文全体の大きさ。`Content-Length` が分かる場合はその値 (分からない場合は省略)、`save_to` では保存したバイト数 |
| `response_body_truncated` | boolean | 本文が `max_bytes` を超え、先頭の `max_bytes` だけを受信して返した場合に `true` |
| `timed_out` | boolean | 本文の受信中に `timeout_sec` を過ぎた場合に `true`。`response_body` はそれまでに受信した本文 (状態行とヘッダーを受け取る前の時間切れはエラー) |
| `saved_to` | string | `save_to` の保存先絶対パス |
| `final_url`、`redirects` | string、string[] | リダイレクト追跡時の最終 URL と経由 URL 一覧 |
| `tls` | object | TLS バージョンとサーバー証明書情報 (`subject`、`issuer`、`dns_names`、`not_before`、`not_after`、`days_left`、`verified`、`verify_error`) |
| `duration_ms` | integer | 所要時間 (ミリ秒) |

Table: net_request_http の出力

```json
{"url": "http://localhost:8080/health"}
```

```json
{"url": "http://localhost/v1.43/containers/json", "unix_socket": "/var/run/docker.sock"}
```

### net_exchange

TCP、TLS、または Unix ドメイン ソケットで接続してデータを送受信します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `host` | string | | ホスト名または IP アドレス (省略時は `localhost`) |
| `port` | integer | ※ | ポート番号 |
| `unix_socket` | string | ※ | `host`・`port` の代わりに接続する Unix ドメイン ソケットのパス |
| `tls`、`insecure` | boolean | | TLS 接続の使用有無と証明書検証スキップ |
| `send`、`send_encoding` | string | | 接続後に送信するデータと形式 (`text` [既定] / `base64`) |
| `close_write` | boolean | | 送信後に書き込み側を half-close する |
| `until` | string | | 受信データがこの正規表現に一致した時点で受信を終了する |
| `idle_ms` | integer | | 無通信待機ミリ秒数 (省略時は `1000`) |
| `timeout_sec` | integer | | 全体タイムアウト秒数 (省略時は `10`) |
| `max_bytes` | integer | | 最大受信バイト数 |
| `received_encoding` | string | | `auto` (既定、有効な UTF-8 なら `text`、それ以外は `base64`)、`text`、`base64` |

Table: net_exchange の引数 (※ `port` と `unix_socket` のいずれか一方が必須)

出力は `remote_addr`、`sent_bytes`、`received`、`received_encoding`、`received_bytes`、`matched`、`closed_by_peer`、`truncated`、`tls`、`duration_ms` です。

```json
{"port": 6379, "send": "PING\r\n", "until": "\r\n"}
```

### net_check

複数の宛先に対して名前解決、TCP 接続、TLS ハンドシェイク・証明書確認を並行実行します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `targets` | string[] | ○ | 宛先配列 (最大 100 件。`host:port`、`host` [名前解決のみ]、または URL [`https://` は TLS も検査]) |
| `tls` | boolean | | 全宛先で TLS ハンドシェイクと証明書検査を行う |
| `timeout_ms` | integer | | 宛先ごとのタイムアウト (ミリ秒、省略時は `5000`) |

Table: net_check の引数

出力の `results` 各要素には `target`、`host`、`port`、`addresses`、`dns_ms`、`connected`、`connect_ms`、`tls` ([`net_request_http`](#net_request_http) と同一形式)、`error` が含まれます。

### net_list_listeners

待ち受け中の TCP・UDP ソケットと所有プロセスを返します (Linux は `/proc/net/{tcp,tcp6,udp,udp6}` と `/proc/<pid>/fd`、Windows は `netstat -ano` と `tasklist` から取得)。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `port` | integer | | 指定ポート番号のみに絞り込む |
| `protocol` | string | | `tcp` または `udp` |
| `process` | string | | プロセス名にこの文字列を含むもののみ (大文字・小文字区別なし) |

Table: net_list_listeners の引数

出力の `listeners` 各要素は `protocol` (`tcp`、`tcp6`、`udp`、`udp6`)、`address`、`port`、`pid`、`process` です (Linux で非 root 実行時は他ユーザー所有プロセスの `pid` が空になり、`note` にその旨が入ります)。

### net_list_interfaces

ネットワーク インターフェイスの一覧 (各要素は `name`、`index`、`mtu`、`mac`、`flags`、`addresses` [CIDR 表記]) を `interfaces` に返します (引数なし)。

## 管理

プロセス、サービス、システム ログ、ディスクを OS 共通の形式で扱うツール群 (`admin` グループ) です。

### proc_list

プロセス一覧を返します (Linux は `/proc`、Windows は Win32 API、macOS は `ps` から取得)。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `filter` | string | | プロセス名またはコマンド ラインにこの文字列を含むもののみ (大文字・小文字区別なし) |
| `pid` | integer | | 指定 PID とその子孫プロセスのみを返す |
| `max_processes` | integer | | 最大取得件数 (省略時は `500`) |

Table: proc_list の引数

| 項目 | 型 | 内容 | Linux | Windows |
|---|---|---|---|---|
| `pid`、`ppid` | integer | プロセス ID と親プロセス ID | `/proc/<pid>/stat` | Toolhelp |
| `name` | string | プロセス名 | `/proc/<pid>/stat` (`comm`) | 実行ファイル名 |
| `command_line` | string | コマンド ライン | `/proc/<pid>/cmdline` | `NtQueryInformationProcess` |
| `user` | string | 実行ユーザー | `/proc/<pid>/status` (UID 解決) | プロセス トークン (`DOMAIN\user`) |
| `state` | string | プロセス状態 (`R`、`S`、`D`、`Z`、`T` 等) | `/proc/<pid>/stat` | なし |
| `start_time` | string | 開始時刻 (RFC 3339) | `/proc/<pid>/stat` | `GetProcessTimes` |
| `memory_bytes` | integer | 物理メモリ使用量 (RSS / ワーキング セット) | `/proc/<pid>/statm` | `GetProcessMemoryInfo` |

Table: proc_list の項目

出力は `processes` (PID 順)、`total` (絞り込み後の総数)、`truncated` です。権限不足等で取得できないフィールドは省略されます。

### proc_kill

指定した PID のプロセスにシグナルを送るか終了させます (`job_start` で起動したジョブには [`job_stop`](#job_stop) を使用してください)。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `pid` | integer | ○ | プロセス ID |
| `signal` | string | | Linux: `terminate` (既定)、`kill`、`interrupt`、`hangup`、`quit`、`stop`、`continue`、`usr1`、`usr2`。Windows: `kill` (既定、これのみ) |
| `tree` | boolean | | 子孫プロセスも含めて対象にする (Linux は `/proc` 走査。Windows は `TerminateProcess` で、Toolhelp のスナップショットから探した子孫を終了させる) |
| `sudo` | boolean | | Linux で `sudo -n kill` を使用する |

Table: proc_kill の引数

出力は `signaled` (シグナルを送った PID の配列。`tree: true` では、子孫を含め、シグナルを送ったすべての PID) と `exited` (3 秒以内にプロセスが消滅した場合に `true`) です。

### svc_list

サービスの一覧を `services` に返します (最大 2000 件、超過時は `truncated: true`)。Linux は `systemctl list-units` と `list-unit-files`、Windows はサービス コントロール マネージャー (管理者権限不要の読み取り権のみ) から取得します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `filter` | string | | サービス名または説明にこの文字列を含むもののみ (大文字・小文字区別なし) |
| `state` | string | | `running`、`stopped`、`failed`、`all` (既定) |
| `user` | boolean | | Linux でユーザーの systemd ユニット (`systemctl --user`) を対象にする |

Table: svc_list の引数

| 項目 | Linux | Windows |
|---|---|---|
| `name`、`description` | ユニット名 (`nginx.service`) と説明 | サービス名と表示名 |
| `state` | `running`、`stopped`、`failed`、`starting`、`stopping` | `running`、`stopped`、`starting`、`stopping`、`paused` |
| `sub_state` | systemd の SUB 状態 (`running`、`exited`、`dead` 等) | |
| `start_mode` | `enabled`、`disabled`、`static`、`masked` 等 | `auto`、`delayed-auto`、`manual`、`disabled` |
| `pid` | | プロセス ID |

Table: svc_list の項目

### svc_status

1 つのサービスの状態と詳細を返します。読み取り専用のツールで、`--read-only` でも使え、`--confirm destructive` の確認の対象になりません。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `name` | string | ○ | サービス名 (Windows では表示名ではなくサービス名) |
| `user` | boolean | | Linux でユーザーのユニットを対象にする |
| `sudo` | boolean | | Linux で `sudo -n systemctl status` を使用する (root 以外でシステムのユニットのログ行を表示する) |

Table: svc_status の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `service` | object | [`svc_list`](#svc_list) と同一形式の状態 |
| `properties` | object | 詳細プロパティ (Linux は `FragmentPath`、`MainPID`、`Result` 等、Windows は `BinaryPath`、`Account`、`Dependencies`、`ExitCode` 等) |
| `status_text` | string | Linux の `systemctl status --lines=20` 出力 |

Table: svc_status の出力

### svc_control

単一サービスの起動・停止等の操作を行い、操作後の状態を返します。状態を見るだけの場合は [`svc_status`](#svc_status) を使います。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `name` | string | ○ (`daemon-reload` 以外) | サービス名 (Windows では表示名ではなくサービス名)。`daemon-reload` では指定しない |
| `action` | string | ○ | 両 OS: `start`、`stop`、`restart`、`enable`、`disable`。Linux: `reload`、`mask`、`unmask`、`reset-failed`、`daemon-reload`。Windows: `pause`、`continue`。OS に合わない操作は、使える操作を示すエラー |
| `user` | boolean | | Linux でユーザーのユニットを対象にする |
| `sudo` | boolean | | Linux で `sudo -n systemctl ...` を使用する |
| `wait_sec` | integer | | 操作の完了を待つ秒数 (省略時は `30`、上限は `--max-timeout`)。Linux は `systemctl` をこの時間を上限に実行し、Windows は目的の状態になるまで待つ |

Table: svc_control の引数

| 出力 | 型 | 内容 |
|---|---|---|
| `service`、`properties`、`status_text` | | 操作後の状態 ([`svc_status`](#svc_status) の出力と同一)。`daemon-reload` では返さない |
| `in_progress` | boolean | `wait_sec` までに操作が終わらなかった場合に `true`。`service` はその時点の状態で、サービスの管理機構 (systemd、Service Control Manager) は操作を続ける |
| `output` | string | 操作コマンドの出力 |

Table: svc_control の出力

| 対象 | 検証状況 | 方法と環境 |
|---|---|---|
| Linux のシステム ユニット (`sudo: true`) の `start`、`stop`、`mask`、`unmask`、`reset-failed`、`daemon-reload`、起動に失敗したユニットのエラー、`wait_sec` の時間切れの `in_progress` | 検証済 | 自動テスト (テスト専用のユニットを `/run/systemd/system` に置く)。CI の ubuntu-latest (systemd 259) |
| Linux の `--user` の `daemon-reload` | 検証済 | 自動テスト。CI の ubuntu-latest |
| Windows の `pause` と `continue` | 検証済 | Windows 11 (ビルド 26300.9974、amd64) の仮想マシンへ ssh (OpenSSH_for_Windows 9.5p2) で接続し、昇格した管理者の `backscratcher` から `seclogon` に対して実行 |
| Windows の実際のサービスでの時間切れ (`in_progress`) | 未検証 | 待ちの判定だけ自動テスト |

Table: svc_control の検証状況

### log_query

システム ログ (Linux は `journalctl -o json`、Windows は `wevtutil qe /f:RenderedXml`) を構造化配列で返します (古い順、末尾が最新)。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `unit` | string | | Linux: systemd ユニット名。Windows: イベント プロバイダー (ソース) 名 |
| `log` | string | | Windows: チャネル名 (`System` [既定]、`Application`、`Security`、`Setup` 等)。Linux: `kernel` 指定でカーネル ログのみ |
| `since`、`until` | string | | 開始・終了時刻 (`30m`、`2h`、`1d` 等の相対時間、`2026-10-30 09:00`、または RFC 3339) |
| `priority` | string | | 最低重要度 (Linux: `emerg`〜`debug`、Windows: `critical`、`error`、`warning`、`information`、`verbose`) |
| `event_id` | integer | | Windows のイベント ID |
| `grep` | string | | メッセージ本文に対する正規表現フィルター (大文字・小文字区別なし) |
| `max_entries` | integer | | 最新からの最大取得件数 (省略時は `100`、上限 `2000`) |
| `timeout_sec` | integer | | ログを読む時間の上限 (省略時は `--timeout`、上限は `--max-timeout`) |
| `user`、`sudo` | boolean | | Linux でユーザー ジャーナルの参照、`sudo -n journalctl` の使用 |

Table: log_query の引数

`grep` を指定した場合は、新しい側から 1000 件ずつさかのぼってログを読み、`max_entries` 件が一致するか、`since` (省略時はログの先頭) に達したら止めます。Linux は `journalctl --reverse` と `__CURSOR`、Windows は `wevtutil qe /rd:true` と `EventRecordID` で続きを読みます。`grep` を指定しない場合は、新しい側から `max_entries` 件だけを読みます。

出力の `entries` 各要素は `time` (RFC 3339)、`priority`、`source`、`pid`、`event_id` (Windows)、`message` です。出力サイズ上限を超える場合は古い項目から除外し `truncated: true` にします。`scanned` は読んだ項目の数です。`timeout_sec` までに読み終えられなかった場合は、それまでに一致した項目と `incomplete: true` を返します。

### disk_list

ファイル システム (Linux) またはドライブ (Windows) のディスク使用量を返します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `all` | boolean | | Linux で疑似ファイル システム (`proc`、`sysfs`、`cgroup` 等) も含める |

Table: disk_list の引数

出力の `disks` 各要素は `mount`、`device` (Linux)、`type`、`total_bytes`、`used_bytes`、`free_bytes`、`used_percent`、`total`、`free` です。

## Windows のレジストリ

Windows 接続先でのみ公開されるツール群 (`admin` グループ) です。  
キーはルート (`HKLM`、`HKCU`、`HKCR`、`HKU`、`HKCC`、または `HKEY_LOCAL_MACHINE` 等) から記述し、区切り文字には `\` と `/` の両方を使用できます。`view` に `"64"` または `"32"` を指定すると、64 ビット Windows 上で対象の WOW64 レジストリ ビューにアクセスします。

### reg_read

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `key` | string | ○ | レジストリ キーのパス |
| `value` | string | | 読み取る値の名前 (空文字列は既定値、省略時はサブキー一覧と全値を返す) |
| `view` | string | | `"64"` または `"32"` |
| `offset` | integer | | 一覧で読み飛ばす件数 (サブキー、値の順に数える。前回の `next_offset` を渡すと続きを返す) |

Table: reg_read の引数

出力は `key`、`subkeys`、`values` (`name`、`type`、`data`、`expanded`、`data_truncated`)、`truncated`、`next_offset` です。一覧は出力の上限で打ち切り、`truncated: true` と続きの位置 `next_offset` を返します。出力の上限の半分を超える値のデータは切り詰め、`data_truncated: true` を付けます (文字列は文字の境界で、`REG_MULTI_SZ` は後ろの文字列を除いて、バイナリは base64 にする前のバイト列で切り詰めます)。型ごとの `data` 表現は次のとおりです。

| type | data の形式 |
|---|---|
| `REG_SZ`、`REG_EXPAND_SZ` | 文字列 (`REG_EXPAND_SZ` は環境変数展開後の値を `expanded` にも格納) |
| `REG_MULTI_SZ` | 文字列配列 (`string[]`) |
| `REG_DWORD`、`REG_QWORD` | 数値 |
| その他 (`REG_BINARY` 等) | base64 文字列 |

Table: レジストリの値の形

### reg_write

レジストリ値を作成・更新します (キーが存在しない場合は作成します)。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `key` | string | ○ | レジストリ キーのパス |
| `value` | string | | 値の名前 (空文字列は既定値、省略時はキーの作成のみ) |
| `type` | string | | `REG_SZ` (既定)、`REG_EXPAND_SZ`、`REG_MULTI_SZ`、`REG_DWORD`、`REG_QWORD`、`REG_BINARY` |
| `data` | any | | 書き込む値 |
| `view` | string | | `"64"` または `"32"` |

Table: reg_write の引数

出力は `key`、`created_key`、`value` です。

### reg_delete

レジストリ値またはキーを削除します (ルート キー自体の削除は拒否します)。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `key` | string | ○ | レジストリ キーのパス |
| `value` | string | | 削除する値の名前 (空文字列は既定値、省略時はキー自体を削除) |
| `recursive` | boolean | | サブキーを含めてキーを再帰削除する (未指定時はサブキーがあるとエラー) |
| `view` | string | | `"64"` または `"32"` |

Table: reg_delete の引数

削除した値またはキーのパスを `deleted` に返します (値を削除した場合は `キー\値の名前`)。

## 手元との転送 (bridge)

`backscratcher bridge` はクライアント側で動作する中継サブコマンドです。エージェントに対して MCP サーバーとして振る舞い、子プロセスとして起動した接続先の `backscratcher` と中継しつつ、ローカル・接続先間のファイル転送ツールを追加します。

```mermaid
---
title: bridge の構成
---
flowchart TB
    subgraph client ["クライアント"]
        agent["エージェント"]
        bridge["backscratcher bridge"]
        local["ローカル ファイル"]
    end
    subgraph target ["接続先"]
        remote["backscratcher --mcp"]
        files["接続先ファイル"]
    end
    agent -->|"MCP (stdio)"| bridge
    bridge -->|"MCP (ssh 入れ子の stdio)"| remote
    bridge -->|"transfer_push、transfer_pull"| local
    remote --> files
```

### 書式

```text
backscratcher bridge [options] -- COMMAND [ARGS...]
```

`COMMAND` には接続先の `backscratcher --mcp` を起動するコマンドを指定します。`COMMAND` の標準エラー出力はそのまま `bridge` の標準エラーへ転送されます。

| オプション | 値 | 内容 |
|---|---|---|
| `--transfer-allow-path` | ディレクトリ (複数指定可) | ファイル転送でローカル側の読み書きを許可するディレクトリ |
| `--transfer-allow-read-path` | ディレクトリ (複数指定可) | `transfer_push` での読み取りのみを許可するローカル ディレクトリ |
| `--no-transfer` | なし | 転送ツール (`transfer_push`、`transfer_pull`) を追加せず中継のみを行う |
| `--proxy`、`--proxy-allow-host` | なし、`HOST[:PORT]` または `CIDR[:PORT]` (カンマ区切り、複数指定可) | [クライアント経由 HTTP プロキシ](client-proxy.md) を有効にし、宛先を許可する |
| `--remote-dns` | なし | 接続先の `--remote-dns` と組み合わせて接続元で名前解決する ([remote-dns](remote-dns.md)) |
| `--proxy-deny-host` | `HOST[:PORT]` または `CIDR[:PORT]` (カンマ区切り、複数指定可) | プロキシの明示的な拒否宛先。許可より優先 |
| `--proxy-allow-rule-updates` | なし | セッション内の規則を再起動なしで置き換える `proxy_rules_update` を公開 ([詳細](client-proxy.md#proxy_rules_update-bridge)) |
| `--forward-local`、`--forward-remote` | `[BIND:]PORT:HOST:HOSTPORT` (複数指定可) | 常設のローカル転送・リモート転送 ([ポート転送](port-forward.md)) |
| `--forward-socks` | `[BIND:]PORT` (複数指定可) | 常設の SOCKS5 (`--forward-local-allow-host` が必要) |
| `--forward-local-allow-host`、`--forward-remote-allow-host` | `HOST[:PORT]` または `CIDR[:PORT]` (カンマ区切り、複数指定可) | `forward_open` と SOCKS5 で許可する宛先 |

Table: bridge のオプション

### 中継

- 接続先と bridge の版が違う場合は、`backscratcher: version mismatch: bridge <版>, target <版>; update both to the same release` を標準エラーに出し、`initialize` の応答の `instructions` の末尾にも加えて、中継を続けます ([運用ガイドの更新](operations.md#更新))。
- 接続先のツールとリソースを同一の名前・説明・スキーマで公開し、呼び出し・進捗通知 (`progressToken`)・キャンセル通知・ログ通知・確認要求 (`--confirm`) を透過的に中継します。
- 初期化応答の `instructions` には、接続先の案内文にファイル転送ツールの案内を追記して返します。
- 接続先へはクライアント名 `backscratcher-bridge` で接続し、このクライアント名からの `fs_read` (`base64`) に限り 1 回あたり最大 1 MiB のチャンク読み取りが許可されます。
- 接続先とのセッションが切断された場合、`bridge` も終了します。
- 転送ツールを追加する場合は、起動時に、接続先が転送に必要なツール (`fs_read`、`fs_write`、`fs_stat`、`fs_manifest`、`fs_move`、`fs_remove`) を公開し、転送が使う入力 (`fs_stat` の `follow` と `missing_ok` など) をすべて持つことを、入力スキーマで確かめます。満たさない場合は、足りないツールや入力を示して起動を止めます。旧版の接続先は、接続先の `backscratcher` を `bridge` と同じ版に更新するか、`--no-transfer` で使います。

### transfer_push

ローカルのファイルまたはディレクトリを接続先へ転送します。

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `local_path` | string | ○ | ローカルのパス (相対パスは `bridge` の作業ディレクトリ基準) |
| `remote_path` | string | ○ | 接続先のパス (単一ファイル転送時に既存ディレクトリまたは末尾 `/` を指定した場合はその配下に同名で配置) |
| `overwrite` | boolean | | 内容が異なる既存ファイルを上書きする (同一内容のファイルは常に転送を省略) |
| `exclude` | string[] | | 除外するファイル・ディレクトリ名の glob 配列 (例: `[".git", "node_modules", "*.pyc"]`) |
| `dry_run` | boolean | | 転送を行わず対象ファイルの一覧のみを返す |
| `parallel` | integer | | 同時転送ファイル数 (1〜16、省略時は `4`) |

Table: transfer_push の引数

転送を始める前に、書き込む見込みのバイト数 (接続先にないファイルとサイズが異なるファイルの合計に、同サイズの既存ファイルのうち最大のものを加えた値) と、転送先 (または存在する最も近い親ディレクトリ) を含むファイル システムの空き容量 (`fs_stat` の `available_bytes`) を比較し、足りない場合は何も書き込まずにエラーを返します (`dry_run` 時は確認しません)。

`local_path` と `remote_path` は、ディレクトリへのシンボリック リンク (Windows ではジャンクションも) の場合、そのパスだけをたどってリンク先のディレクトリを転送します。それより下のシンボリック リンクはたどりません。単一ファイルを、ディレクトリへのリンクである `remote_path` へ送った場合は、リンク先のディレクトリの中に同名で配置します。

各ファイルは次の手順で転送されます (失敗時は `.backscratcher-part` を削除し、空ディレクトリとシンボリック リンクはスキップします)。

1. 接続先の `fs_manifest` で既存ファイルの SHA-256 を確認し、一致すれば転送を省略 (`unchanged`)、不一致かつ `overwrite: false` ならスキップ (`exists`) します。
2. `<転送先>.backscratcher-part` へ 1 MiB 単位で `fs_write` (`base64`、`offset`) を呼び出して書き込みます (初回書き込み時にローカルの実行権限 `perm` を反映)。転送先のディレクトリは `make_dirs` で作られ、権限は手元のディレクトリによらず、接続先の umask で決まります (`fs_write` の `make_dirs` と同じ)。
3. `fs_manifest` で SHA-256 を照合し、一致したら `fs_move` で本来のファイル名へリネームします。

| 出力 | 型 | 内容 |
|---|---|---|
| `source`、`destination` | string | 転送元と転送先のパス |
| `transferred`、`unchanged`、`failed` | integer | 転送ファイル数 (`dry_run` 時は予定数)、未変更スキップ数、失敗数 (`exists` + `error`) |
| `bytes` | integer | 転送した総バイト数 |
| `files` | object[] | ファイル別の結果 (`path`、`bytes`、`result` [`sent`/`unchanged`/`exists`/`would-send`/`skipped`/`error`]、`error`。500 件超過時は `unchanged` を省略し `truncated: true`) |
| `duration_ms` | integer | 所要時間 (ミリ秒) |

Table: transfer_push と transfer_pull の出力

### transfer_pull

接続先のファイルまたはディレクトリをローカルへ転送します。引数と出力は [`transfer_push`](#transfer_push) と同一です (`local_path` が転送先になります)。接続先の `fs_manifest` で SHA-256 を確認し、未変更ファイルを除いて `fs_read` (`base64`) で 1 MiB 単位に `<ローカル転送先>.backscratcher-part` へ読み出し、SHA-256 照合と権限反映の後にリネームします。

接続先を信頼しません。接続先が返したファイルのパスが転送先の外を指す場合 (`..` を含む、絶対パスなど) は、そのファイルを `error` として転送しません。ファイルごとに `--transfer-allow-path` を検査するため、転送先の中にあるシンボリック リンクを経由して許可範囲の外へ書き込むこともできません。

### クライアント経由 HTTP プロキシ・ポート転送・名前解決

`bridge` と接続先の双方で対応するオプションを有効にした場合、既存の SSH セッションの標準入出力上で HTTP / HTTPS プロキシ、TCP ポート転送、および接続元を使う名前解決を行います。

- **クライアント経由 HTTP プロキシ**: 起動オプション (`--proxy`、`--proxy-allow-host`、`--proxy-allow-rule-updates`、`--permit-proxy`)、`proxy_status`・`proxy_rules_update` ツール、環境変数の優先順位、および上限については [クライアント経由 HTTP プロキシ](client-proxy.md) を参照してください。
- **ポート転送**: ローカル転送、リモート転送、SOCKS5 の起動オプション、要求と許可の照合、`forward_open`・`forward_close`・`forward_status` ツール、および上限については [SSH stdio 経由のポート転送](port-forward.md) を参照してください。
- **接続元を使う名前解決 (`remote-dns`)**: Linux/glibc 接続先での `getaddrinfo` 中継、Windows 接続先でのループバック DNS サーバー、両端の `--remote-dns` と接続先の `--remote-dns-library`・`--remote-dns-listen`・`--remote-dns-configure`、および制約については [接続元を使う名前解決 (remote-dns)](remote-dns.md) を参照してください。

## SSH 経路プロキシ (connect)

`backscratcher connect` は、SSH 接続そのものを認証付きの HTTP プロキシ (SSH 経路プロキシ) 経由で中継する、`ssh` の `ProxyCommand` 用のサブコマンドです。ローカル側で `bridge` と同じ実行ファイルを使用します。Git for Windows の `connect` と、HTTP プロキシの範囲で引数・環境変数に互換性があります。

```text
backscratcher connect [-d] [-w SECONDS] [--password-file PATH] -H [http://][USER@]PROXY[:PORT] HOST PORT
```

| 項目 | 内容 |
| --- | --- |
| 引数 | `-H` (SSH 経路プロキシ。必須、既定のポートは 80)、`-w` (接続から `CONNECT` の応答までの上限。既定 30 秒、`0` で上限なし)、`--password-file`、`-d` (診断)、`-V` (バージョンを標準出力に出す)、`-h`、`--help`、最初の引数の `help` (ヘルプを標準出力に出す) |
| 環境変数 | ユーザー名: `HTTP_PROXY_USER`、`CONNECT_USER`。パスワード: `HTTP_PROXY_PASSWORD`、`CONNECT_PASSWORD`。`HTTP_PROXY` は参照しない |
| 認証 | ユーザー名がある場合は最初の要求から Basic 認証を付与する。407 は再送せずに失敗とする |
| 終了コード | 中継終了時は 0、失敗時は 1 (理由を標準エラーに 1 行で出力する)、引数の誤りは 2 (誤りの 1 行と短い使い方を標準エラーに出力する)、パスワードの問い合わせを Ctrl+C で止めた場合は 5 |

Table: backscratcher connect の概要

Host ブロックの書き方、資格情報とパスワード ファイルの権限、Tera Term の設定との対応、検証済みの範囲は [SSH 経路プロキシ](ssh-proxy.md) を参照してください。

## シェルからの利用 (session、call、tools)

MCP サーバーを登録できないエージェントが、シェルのコマンドで接続先のツールを使うためのサブコマンドです。`session start` が手元で `bridge` と同じ中継を常駐させ、Unix ドメイン ソケットで MCP を待ち受けます。`call` と `tools` は、実行のたびにソケットでセッションに接続します。手順、確認が必要なツールの扱い、検証済みの範囲は [MCP を登録できないエージェントからの CLI での利用](cli-without-mcp.md) を参照してください。

```text
backscratcher session start [--session NAME] [--detach] [--idle-timeout DURATION] [bridge-options] -- COMMAND...
backscratcher session status [--session NAME]
backscratcher session stop [--session NAME]
backscratcher session list
backscratcher call TOOL [--session NAME] [--json FILE] [--quiet] [KEY=VALUE ...]
backscratcher tools [--session NAME] [--schema] [--instructions] [TOOL ...]
```

| 項目 | 内容 |
| --- | --- |
| `session start` | `bridge` のオプションをすべて受け付ける。`--session` (既定 `default`。英数字、`.`、`_`、`-` の 1〜32 文字)、`--detach` (切り離して起動し、接続できた時点で状態を JSON で出力して戻る。失敗時はログを標準エラーに出力して終了コード 1)、`--idle-timeout` (クライアントの接続がない状態が続いたら終了。既定は終了しない)、`--connect-timeout` (接続先への接続の時間制限。既定 `60s`、`0` で無制限)。接続中のセッションへの `call` と `tools` は待たずに終了コード 4 で終わり、`stop` は接続中のセッションも終了させる |
| `session status`、`stop`、`list` | `status` は状態を 1 行の JSON で、`list` は動作中のセッションを 1 行に 1 つ出力する。`stop` は終了を要求し、終了するまで待つ。セッションがない場合、`status` と `stop` は終了コード 4 で終わる。`--session` の既定は環境変数 `BACKSCRATCHER_SESSION`、それもなければ `default` |
| `call` | `TOOL` は `call` の直後に置く。引数は `KEY=VALUE` (入力スキーマの型に変換。文字列の配列は繰り返しで要素を追加)、`KEY=@FILE` (ファイルの内容。UTF-8 のテキストに限る)、`KEY=@-` (標準入力の内容。1 つのキーだけ)、`--json FILE` (`-` は標準入力)。結果のツールの JSON を 1 行で標準出力に、進捗を標準エラーに出力する。割り込みで接続先の処理をキャンセルする |
| `call` の終了コード | 0 成功、1 ツールのエラー、2 使い方の誤り (未知のツール、入力スキーマに合わない引数を含む。ツールは呼ばない)、4 セッションに接続できない・接続が切れた、5 割り込み |
| `tools` | ツール名と説明の最初の文を 1 行に 1 つ出力する。`--schema` は説明の全文と入力スキーマを JSON で、`--instructions` はエージェントへの案内を出力する |
| 確認 (`--confirm`) | 前面で起動し、標準入力と標準エラーが端末であるセッションが、その端末で尋ねる。それ以外のセッションでは対象のツールをエラーにする。クライアントが添えた答えは接続先へ渡さない。質問を表示する前に端末へ入力した行 (ssh の問い合わせを見越して入力した `y` など) は、答えとして扱わない (質問の前に端末の未読の入力を破棄し、質問の表示より前に読んだ行は捨てる) |
| ソケット | `$XDG_RUNTIME_DIR/backscratcher/sessions` (Linux)、一時ディレクトリの `backscratcher-UID/sessions` (Linux で `XDG_RUNTIME_DIR` がない場合)、`/tmp/backscratcher-UID/sessions` (macOS)、`%LOCALAPPDATA%\backscratcher\sessions` (Windows)。`BACKSCRATCHER_SESSION_DIR` で変更できる。本人だけが使える権限で作り、他の利用者が使えるディレクトリは拒否する |

Table: backscratcher session、call、tools の概要

`session status`、`session list`、`session start --detach` が出力するセッションの状態の JSON は、次のフィールドを持ちます。

| フィールド | 型 | 内容 |
| --- | --- | --- |
| `name` | string | セッションの名前 |
| `state` | string | `connecting` (接続先へ接続中) または `ready` (ツールを呼べる) |
| `pid` | integer | セッションのプロセス ID |
| `started` | string | 開始時刻 (RFC 3339) |
| `mode` | string | `foreground` (前面で起動) または `detached` (`--detach` で切り離して起動) |
| `confirm` | string | 確認が必要なツールの扱い。`terminal` (起動した端末で尋ねる) または `refuse` (エラーにする) |
| `version` | string | 手元の `backscratcher` の版 |
| `remote_version` | string | 接続先の `backscratcher` の版。`ready` になるまでは省略 |
| `command` | array | 接続先へ接続するコマンド (`--` の後の引数) |
| `socket` | string | セッションのソケットのパス |
| `clients` | integer | 接続中のクライアントの数 |
| `idle_timeout` | string | `--idle-timeout` の値 (Go の時間の書式。例: `30m0s`)。指定しない場合は省略 |

Table: セッションの状態の JSON

`session`、`call`、`tools` は結果を標準出力に出力します。標準出力を MCP の通信だけに使うのは `--mcp` と `bridge` です。

## プロセスの起動と終了

### シェル

`command` 引数は `shell` で選択されたシェルへ次の形式で渡されます。

| shell | 対応 OS | 起動形式 |
|---|---|---|
| `sh` | Linux (既定) | `sh -c '<command>'` |
| `bash` | Linux | `bash -c '<command>'` |
| `cmd` | Windows | `"%ComSpec%" /d /s /c "<command>"` |
| `powershell` | Windows (既定) | `powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -OutputFormat Text -Command "$input \| . ([ScriptBlock]::Create(...<base64>...))"` |
| `pwsh` | Windows、Linux | `pwsh -NoProfile -NonInteractive -ExecutionPolicy Bypass -OutputFormat Text -Command "$input \| . ([ScriptBlock]::Create(...<base64>...))"` |

Table: シェルの起動の形

Windows の既定シェルを PowerShell にしているのは、コマンド ラインを UTF-16LE の base64 で渡すことで `cmd` や SSH の引用符解釈の影響を排除し、出力を UTF-8 に統一できるためです。  
`-Command` には base64 スクリプトを復元して実行する短いローダーのみを渡し、標準入力を `$input` として現在のスコープで実行します。Windows PowerShell 5.1 は `-EncodedCommand` 指定時にエラー・警告・進行状況を CLIXML (XML) で標準エラーへ出力するため、`-EncodedCommand` は使用しません。

スクリプトの前には次の処理が付加されます。

| 処理 | 目的 |
|---|---|
| `$ProgressPreference = 'SilentlyContinue'` | 進行状況 (初回のモジュール読み込み、`Invoke-WebRequest` など) を出力しない |
| `if ($PSStyle) { $PSStyle.OutputRendering = 'PlainText' }` | PowerShell 7 の色制御シーケンスを出力しない (5.1 では無処理) |
| `[Console]::OutputEncoding = [System.Text.Encoding]::UTF8` | PowerShell の出力を UTF-8 に統一する |

Table: PowerShell のスクリプトの前に付加する処理

エラーは標準エラーへ、`Write-Warning` の警告は標準出力へ、いずれもプレーン テキストで出力されます (`-Command` の動作)。  
PowerShell 実行時は末尾に終了コード決定処理が付加され、Linux の `sh -c` と同様の規則で終了コードを決定します。

| 最後に実行した文の結果 | 終了コード |
|---|---|
| 成功 (`$?` が真) | `0` |
| 失敗、かつネイティブ コマンドが `$LASTEXITCODE` に非 0 を設定 | `$LASTEXITCODE` |
| 失敗、かつ `$LASTEXITCODE` が 0 または未設定 (コマンドレット失敗) | `1` |
| `exit N` による終了 | `N` |
| 終了エラー (`throw` など) による停止 | `1` |

Table: PowerShell の終了コード

PowerShell から呼び出した Shift_JIS 出力のネイティブ コマンドが文字化けする場合は `"shell": "cmd"` を指定してください (`cmd` には `/d` を付けて AutoRun を無効化し、コマンド ラインをそのまま渡します)。

#### Windows の PowerShell の標準入力

PowerShell は標準入力 (`$input`) を起動時コンソールの入力コード ページで読み取るため、スクリプト内で `[Console]::InputEncoding` を変更しても `$input` には反映されません。  
そのため `backscratcher` は非表示コンソールを作成して入出力コード ページを 65001 (UTF-8) に設定し、PowerShell をこのコンソール上で起動します。これにより、接続先のコード ページによらず任意の Unicode 文字を `stdin` で渡せます。

| 条件 | `stdin_charset` の既定 | PowerShell が使用するコンソール |
|---|---|---|
| `stdin_charset` 省略、または `utf-8` | `utf-8` | `backscratcher` のコンソール (65001) |
| `stdin_charset` に `utf-8` 以外を指定 | 指定値 | PowerShell 自身のコンソール (コード ページ不変) |
| `backscratcher` の標準入出力がコンソール (端末から直接起動した場合) | `shell` 指定時は `system`、`argv` 指定時は `utf-8` | PowerShell 自身のコンソール |

Table: Windows の PowerShell の標準入力

- 対象は `shell` が `powershell` または `pwsh` の呼び出しと、`argv` の先頭が `powershell` または `pwsh` (`.exe` やディレクトリの有無を問わない) の呼び出しです。`argv` の引数は変更しません。`pty` ジョブは ConPTY を使用するため対象外です。
- 非表示コンソールは初回 PowerShell 起動時に 1 回だけ作成します (約 100 ms)。端末から直接起動した場合は、利用者のコンソールのコード ページを変更しないよう作成しません。
- `cmd` とその他のネイティブ コマンドは、各自のコンソール (OEM コード ページ) で動作します。
- 日本語などの環境では、`backscratcher` のコンソール (コード ページ 65001) 上で動作する PowerShell やそこから起動したネイティブ コマンドのメッセージが英語になる場合があります (コンソールのコード ページで UI 言語を表現できない場合に Windows が英語メッセージへ切り替えるため)。

### argv による起動

`argv` 指定時はシェルを介さずに実行ファイルを直接起動します (`PATH` 検索に対応し、Windows では MSVC 標準規則で引数をエスケープします)。

### 環境変数と標準入力

子プロセスの環境は `backscratcher` の環境、セッション環境、プロキシと DNS の自動設定、`--unset-env` の除外処理、`env` 引数の順に組み立てます。`env_init` 自身はセッション環境を使わず、初期化は毎回 `backscratcher` の元の環境から始めます。`argv` では、実行ファイル名をこの組み立て後の子プロセス環境の `PATH` (Windows では `PATHEXT` も) で解決します。

`stdin` 省略時の標準入力は空 (`/dev/null` または `NUL`) であり、`backscratcher` 自身の標準入出力 (MCP 通信路) が子プロセスへ継承されることはありません。

### セッション環境の取り込み

`env_init` は、同じシェル内で初期化コマンドの直前と直後に `backscratcher` の書き出し役を呼び、環境変数の差分を保存します。書き出し役は `BACKSCRATCHER_ENV_CAPTURE` と固定引数 `__capture-env-before` または `__capture-env` の両方で起動を判定します。これにより、環境変数だけを引き継いだ入れ子の `backscratcher` が誤って書き出し役になることを防ぎます。実行ファイルと出力先のパスは環境変数で渡すため、シェル固有のパス引用を避けられます。

書き出し役は標準出力へ何も書かず、所有者だけがアクセスできる `backscratcher-envcapture-*` 一時ディレクトリに `before.json` と `after.json` を作ります。ファイルは `O_EXCL`、権限 0600 で作成され、読み取り上限は 8 MiB です。JSON は `version: 1`、環境オブジェクト `env`、無効な UTF-8 のため除外した項目数 `skipped` を持ちます。通常の終了時はディレクトリを削除します。`backscratcher` が強制終了された場合は残ることがあります。

比較では `=` で始まる名前、`PWD`、`OLDPWD`、`SHLVL`、`_`、`BACKSCRATCHER_ENV_CAPTURE`、`BACKSCRATCHER_ENV_CAPTURE_EXE`、`PSModulePath`、`PSExecutionPolicyPreference` を無視します。シェルが設定する値や書き出し用の値を後続プロセスへ混ぜないためです。Windows では名前の大文字小文字を区別せず、Linux では区別します。シェル起動後の直前の環境を起点にするため、起動時に追加された変数も差分には入りません。

`cmd` は `%BACKSCRATCHER_ENV_CAPTURE_EXE%` を使って 1 行で呼び出し、PowerShell と sh は改行で前後の呼び出しを分けます。セットアップが非 0 で終了した場合や、後の書き出しが行われなかった場合は新しい差分を適用しません。環境変数だけを保持するため、作業ディレクトリやシェルの関数は引き継ぎません。仕様と制限は [セッション環境](session-env.md) を参照してください。

### 終了のさせ方

タイムアウト、キャンセル、`job_stop` (`kill`)、および `backscratcher` 終了時には、子孫プロセスを含めて強制終了します。コマンドが終わった後も、そのコマンドが背景で起動したプロセス (`server &` など) は接続中は動き続け、接続の終了時に終了します。

| OS | 強制終了の方法 | 捕捉できないプロセス |
|---|---|---|
| Linux | 新規プロセス グループ (`pty` は新規セッション) で起動し、起動したグループとセッションを記録する。グループ全体 (`pty` はセッションのすべてのプロセス) へ `SIGKILL` を送信する。接続の終了時と、終了済みのジョブへの `job_stop` では、記録したグループに残ったプロセスも終了させる | `setsid` 等で別プロセス グループ・セッションへ離脱したプロセス |
| Windows | `TerminateProcess` で起動したプロセスを終了させ、Toolhelp のスナップショットから子孫 (親より後に作成されたプロセス) を探して終了させる | 親プロセスが先に終了してツリーから孤立した子孫プロセス (`backscratcher` 終了時は Job Object により終了) |

Table: 終了のさせ方

macOS では、pty のジョブも、セッションのすべてのプロセスではなく、最初のプロセス グループだけを終了させます。グループの ID は、属するプロセスがすべて終わると別のプロセスに再び使われる場合があるため、記録は空になったグループを取り除きます。空になってから取り除くまでの間に ID が再利用された場合は、無関係なプロセスへ `SIGKILL` を送る可能性が残ります。

`exec_sudo` と、`sudo` を指定した管理ツールのコマンドは root で動くため、`backscratcher` を実行する利用者からはシグナルを送れません。そのため、タイムアウトとキャンセルでは、起動と同じ認証 (`sudo -A` または `sudo -n`) の `kill -KILL -- -<グループ>` でグループ全体を終了させます。接続の終了時と、終了済みのジョブへの `job_stop` では、`sudo -n` を使います (`password` の askpass は呼び出しの終了時に片付けるためです)。そのため、`sudo` にパスワードが必要な接続先では、接続の終了時にコマンドが残る場合があります。強制終了の後、4 秒待っても終わらないコマンドは、待つのをやめて、`left_running: true` とその `pid` を結果に返します。`sudo` を通した終了が失敗し、`sudo` 自身だけが終わってコマンドがグループに残った場合も、同じく `left_running: true` を返します。`sudo` の `use_pty` が有効で、コマンドが別のセッションに入った場合は、グループへの終了が届かず、コマンドが残ります。

| 対象 | 検証状況 | 方法と環境 |
|---|---|---|
| `exec_sudo` のタイムアウトとキャンセル、接続の終了時の、root のコマンドの終了 | 検証済 | 自動テスト (CI の ubuntu-latest と macos-latest、パスワードなしの `sudo`) |
| パスワードが必要な `sudo` での、タイムアウトとキャンセルの終了 (`sudo -A` での kill) | 検証済 | 自動テスト (CI の ubuntu-latest。sudo-rs 0.2.13、パスワードが必要な利用者、sudoers の `timestamp_timeout=0`) |
| `use_pty` を有効にした `sudo` での、`exec_sudo` のタイムアウトとキャンセルの終了 | 検証済 | 同上の sudoers に `Defaults use_pty` を加えた実行。sudo-rs が `timestamp_timeout` と `use_pty` を適用したかは、個別には確かめていない |
| `left_running` を返すこと (kill が失敗した場合) | 検証済 | 自動テスト (kill の手段を何もしないコマンドに差し替えたもの)。CI の ubuntu-latest (パスワードなしとパスワードありの `sudo`) と macos-latest |
| パスワードが必要な `sudo` での、接続の終了時の終了 | 未検証 | 制限 (コマンドが残る場合がある) のとおり |
| `pty` のジョブから起動した `sudo` と `use_pty` | 未検証 | |

Table: sudo のコマンドの終了の検証状況

`backscratcher` 自体が強制終了された場合 (`kill -9`、SSH セッション断など) も、次の仕組みで子プロセスの残留を防ぎます。

| OS | 仕組み | 残留しうるケース |
|---|---|---|
| Linux | 直接の子プロセスに `PR_SET_PDEATHSIG(SIGKILL)` を設定 | 直接の子が終了しても停止しない孫プロセス |
| Windows | 起動時に `backscratcher` 自身を `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` 付き Job Object に入れ、全子孫プロセスを自動所属させる | なし (Job Object からの離脱は不可) |

Table: backscratcher が終了したときのコマンドの扱い

`backscratcher` は、起動した処理をセッションの終了後に残す手段を提供しません。セッションの終了後も動作し続けるデーモンやサービスを構築する使い方は対象外です ([利用ガイドの接続中だけ動作する](user-guide.md#接続中だけ動作する))。  
コマンド終了後も子孫プロセスが出力パイプを開き続けている場合は、最大 2 秒待機してからパイプを閉じて結果を返します。

## 操作ログ

`backscratcher` は、ツールの呼び出しと、プロキシとポート転送の通信を、接続先のログ ファイルへ 1 行 1 件の JSON Lines 形式で記録します。

### 保存先

| OS | 既定の基準パス |
|---|---|
| Linux | `$XDG_STATE_HOME/backscratcher/audit.log` (`XDG_STATE_HOME` 未設定時は `~/.local/state/backscratcher/audit.log`) |
| Windows | `%LOCALAPPDATA%\backscratcher\audit.log` |

Table: 操作ログの既定の基準パス

ログは接続先のローカル日付ごとに `<基準名>-YYYY-MM-DD<拡張子>` (例: `audit-2026-10-31.log`) へ出力されます。

- 当日分に加えて新しい順に 5 日分を保持し、それより古い `<基準名>-YYYY-MM-DD<拡張子>` ファイルを起動時および日付切り替え時に自動削除します (日付なし `audit.log` は削除対象外です)。
- ディレクトリは権限 `0700`、ログ ファイルは権限 `0600` で作成し、1 レコードごとにオープン・追記・クローズするため複数セッションで同時書き込みしても行が混在しません。
- ログ ファイルを開けない場合、`backscratcher` は起動に失敗します (記録不要な場合は `--no-log` を指定します)。

### 形式

```json
{"time":"2026-10-30T08:15:42.42+09:00","level":"INFO","msg":"tool_call","tool":"fs_read","args":{"path":"/nonexistent"},"duration_ms":0,"is_error":true,"error":"open /nonexistent: no such file or directory"}
```

| msg | 記録タイミング | フィールド |
|---|---|---|
| `server_start` | 起動時 | `version`、`pid` |
| `tool_call` | ツール呼び出し完了時 (ポリシー拒否時および `<ツール名> (confirmation requested)` を含む) | `tool`、`args`、`duration_ms`、`is_error`、`error` (エラー時) |
| `server_stop` | 終了時 | `error` (正常終了時は `<nil>`) |
| `session_env_init` | 起動時の初期化または `env_init` の完了時 | `source` (`startup` / `env_init`)、`shell`、`result` (`applied` / `failed`)、適用時は `added`、`changed`、`removed` (変数名の配列)、失敗時は `reason`。値と起動時の初期化のコマンドは記録しない |
| `session_env_clear` | `env_clear` 完了時 | `cleared`、`variables` (消去した変数の数) |
| `proxy_connect` | クライアント経由プロキシの 1 つの要求 (HTTP の要求または `CONNECT`) の接続の結果 | `kind` (`http` / `connect`)、`host`、`port`、`result` (`allowed` / `denied` / `failed`)、`reason` (`proxy_status` の `reason` と同じ固定の文字列)。パス、クエリー、ヘッダー、本文、認証情報は記録しない |
| `proxy_auth_failed` | クライアント経由プロキシの認証の失敗 (最初の 1 件は直ちに、以降は 1 分ごとと接続の終了時にまとめて記録) | `count` (まとめた失敗の件数)。要求された宛先は記録しない |
| `remote_dns_limit` | remote-dns の問い合わせを同時に処理する数の上限 (64) による拒否 (最初の 1 件は直ちに、以降は 1 分ごとと接続の終了時にまとめて記録) | `count` (まとめた拒否の件数)。問い合わせたホスト名は記録しない |
| `forward_connect` | ローカル転送または SOCKS5 の 1 つの接続の結果 | `direction` (`local` / `socks`)、`forward_id`、`host`、`port`、`result` (`allowed` / `denied` / `failed`)、`reason` |
| `forward_listen` | リモート転送の待ち受けの開始の結果 | `forward_id`、`address`、`result` (`ok` / `denied` / `failed`)、`reason` |
| `forward_unlisten` | リモート転送の待ち受けの終了時 | `forward_id`、`address` |

Table: 操作ログの記録

### 記録しない値

`args` にはツール引数が記録されますが、機密保護とログ肥大化防止のため次のフィールドはマスクされます。

| ツール | 引数 | 記録される値 |
|---|---|---|
| `exec_run`、`job_start`、`exec_sudo` | `stdin` | `<N chars>` |
| `exec_run`、`job_start` | `env` の値 (名前は記録) | `<N chars>` |
| `exec_sudo` | `password` | `<redacted>` |
| `job_write` | `input` | `<N chars>` |
| `fs_edit` | `old_string`、`new_string` (`edits` 内も含む) | `<N chars>` |
| `fs_write` | `content` | `<N chars, sha256 ...>` |
| `net_request_http` | `body`、および `headers` のうち `Cookie` と、名前に `token`、`key`、`secret`、`auth` を含むもの (大文字と小文字は区別しない。`Authorization`、`Proxy-Authorization`、`X-Api-Key` など) の値 | `<N chars>` |
| `net_request_http` | `url` と `proxy` のユーザー情報 (`user:password@`) | `***@` |
| `net_exchange` | `send` | `<N chars>` |

Table: 操作ログで置き換える値

`command` と `argv`、および `net_request_http` の URL のクエリ文字列はそのまま記録されるため、パスワードやトークン等の機密値はコマンド ラインや URL に含めず、`stdin` や `headers` 等で渡してください。

## 制限事項

- 疑似端末は `job_start` の `pty: true` でのみ利用可能です (`exec_run` は非対話パイプ実行)。全画面プログラム (`vi`、`top` 等) の表示は `job_read` の `screen: true` で取得してください。
- 文字コードの自動判定は BOM、UTF-16 のバイト分布、および UTF-8 妥当性のみを検査し、Shift_JIS と EUC-JP 等の非 UTF-8 文字コード同士は区別しません。接続先の既定文字コードと異なるファイルを扱う場合は `charset` を明示してください。
- まれに非 UTF-8 の短いバイト列が UTF-8 として妥当なバイト並びになり文字化けする場合があります。その場合は `output_charset` や `charset` を明示してください。
- `net_list_listeners`、`svc_list`、`svc_status`、`svc_control`、`log_query`、`disk_list` は Linux と Windows のみ対応です (Linux のサービス・ログ操作は systemd 環境を前提とします)。
- 起動オプションによる制限 (ポリシー) はツール引数の検査であり、OS の権限境界ではありません ([制限の限界](#制限の限界) を参照)。
- セッション環境が保持するのは環境変数の差分です。`backscratcher` が強制終了された場合は、書き出し用の一時ディレクトリが残ることがあります。
- `--init-command` の文字列はプロセスの一覧から見える場合があるため、秘密の値を含めないでください。`env_init` と `env_clear` を公開しない構成では、起動時の初期化の失敗から接続中に回復できません。
- 対応 OS は Go 1.26 の要件に基づき Windows 10 / Windows Server 2016 以降 (`pty` は Windows 10 1809 / Windows Server 2019 以降)、Linux カーネル 3.2 以降、macOS 12 以降 (`bridge` のみ) です。
