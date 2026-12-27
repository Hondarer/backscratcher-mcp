# backscratcher クライアント サブコマンド リファレンス

> [!NOTE]
> この文書が正本です。英訳は [../en/client.md](../en/client.md) にあります。内容が一致しない場合は日本語版が優先されます。

接続元で動作するサブコマンド (`bridge`、`connect`、`session`、`call`、`tools`、`profile`、`register`、`doctor`) の仕様を定義します。  
接続先の起動オプション、制限 (方針)、MCP サーバー仕様、操作ログは [リファレンス](reference.md)、各ツールの入出力は [ツール リファレンス](tools.md) を参照してください。

## 目次

- [接続元との転送 (bridge)](#接続元との転送-bridge)
- [SSH 経路プロキシ (connect)](#ssh-経路プロキシ-connect)
- [シェルからの利用 (session、call、tools)](#シェルからの利用-sessioncalltools)
- [接続先のプロファイル (profile)](#接続先のプロファイル-profile)
- [登録コマンドの生成 (register)](#登録コマンドの生成-register)
- [検証済みの範囲](#検証済みの範囲)
- [制限](#制限)

## 接続元との転送 (bridge)

`backscratcher bridge` は接続元で動作する中継サブコマンドです。エージェントに対して MCP サーバーとして振る舞い、子プロセスとして起動した接続先の `backscratcher` と中継しつつ、オプションに応じて、ファイル転送、ポート転送、クライアント経由 HTTP プロキシ、remote-dns (`dns_status`) のツールを追加します。

```mermaid
---
title: bridge の構成
---
flowchart TB
    subgraph client ["接続元"]
        agent["エージェント"]
        bridge["backscratcher bridge"]
        local["接続元のファイル"]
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

Figure: bridge の構成

### 書式

```text
backscratcher bridge [options] -- COMMAND [ARGS...]
backscratcher bridge --profile NAME [options] [-- COMMAND [ARGS...]]
```

`COMMAND` には接続先の `backscratcher --mcp` を起動するコマンドを指定します。`COMMAND` の標準エラー出力はそのまま `bridge` の標準エラーへ転送されます。

Table: bridge のオプション

| オプション | 値 | 内容 |
|---|---|---|
| `--profile` | プロファイルの名前 | [接続先のプロファイル](#接続先のプロファイル-profile) の `bridge` のオプションと `command` を使う。ほかのオプションはプロファイルの後に加える |
| `--transfer-allow-path` | ディレクトリ (複数指定可) | ファイル転送で読み書きを許可する接続元のディレクトリ |
| `--transfer-allow-read-path` | ディレクトリ (複数指定可) | `transfer_push` での読み取りのみを許可する接続元のディレクトリ |
| `--no-transfer` | なし | 転送ツール (`transfer_push`、`transfer_pull`) を追加せず中継のみを行う |
| `--keepalive` | 時間 (既定 `30s`) | チャネルが無通信のままこの時間が過ぎると ping を送る。`0` で無効にする (チャネルを使わない中継では動作しない) |
| `--keepalive-timeout` | 時間 (既定 `30s`) | ping の後、この時間のうちにフレームが届かなければセッションを閉じる。`--keepalive` が有効なときは正の値が必要 |
| `--compress` | `off`・`fastest`・`default`・`better` (既定 `default`) | チャネルのフレームの圧縮のレベルを要求する。`off` は要求しない。接続先が対応していない場合と断った場合は、圧縮せずに接続する ([チャネルの圧縮](#チャネルの圧縮---compress)) |
| `--proxy`、`--proxy-allow-host` | なし、`HOST[:PORT]` または `CIDR[:PORT]` (カンマ区切り、複数指定可) | [クライアント経由 HTTP プロキシ](client-proxy.md) を有効にし、宛先を許可する |
| `--remote-dns` | なし | 接続先の `--remote-dns` と組み合わせて接続元で名前解決する ([remote-dns](remote-dns.md)) |
| `--remote-dns-allow-host`、`--remote-dns-deny-host` | `HOST[:PORT]` または `CIDR[:PORT]` (カンマ区切り、複数指定可) | 接続元で解決する名前の許可と拒否。拒否が優先。`--remote-dns` が必要。両方とも空なら制限しない |
| `--proxy-deny-host` | `HOST[:PORT]` または `CIDR[:PORT]` (カンマ区切り、複数指定可) | プロキシの明示的な拒否宛先。許可より優先 |
| `--proxy-deny-private` | なし | プロキシの接続先のうち、ループバック、リンク ローカル、プライベート、未指定アドレス (`0.0.0.0/8`、`::/128`) を拒否する。許可したホスト名の解決先も含む。`--proxy` が必要。`proxy_rules_update` では解除できない |
| `--proxy-deny-unresolved` | なし | CIDR の拒否規則または `--proxy-deny-private` があるとき、インターネット向けプロキシ経由の宛先のうち、接続元で名前を解決できないものを拒否する。未指定のときは通し、接続先の `proxy_connect` の `reason` に `unresolved: denied ranges not checked` を記録する。拒否範囲がなければ何もしない。`--proxy` が必要。`proxy_rules_update` では解除できない |
| `--proxy-idle-timeout` | 時間 (`30m` など) | クライアント経由 HTTP プロキシの無通信タイムアウト。`CONNECT` の中継と平文の HTTP の本文が、この時間だけ通信がないと両端で閉じる。既定は `5m`、`0` で無効。1 秒未満の正の値と負の値は誤り。`--proxy` が必要 ([上限と終了](client-proxy.md#上限と終了)) |
| `--proxy-allow-rule-updates` | なし | セッション内の規則を再起動なしで置き換える `proxy_rules_update` を公開 ([詳細](client-proxy.md#proxy_rules_update-bridge)) |
| `--forward-local`、`--forward-remote` | `[BIND:]PORT:HOST:HOSTPORT` (複数指定可) | 常設のローカル転送・リモート転送 ([ポート転送](port-forward.md)) |
| `--forward-socks` | `[BIND:]PORT` (複数指定可) | 常設の SOCKS5 (`--forward-local-allow-host` が必要) |
| `--forward-local-allow-host` | `HOST[:PORT]` または `CIDR[:PORT]` (カンマ区切り、複数指定可) | `forward_open` のローカル転送と SOCKS5 で許可する宛先 |
| `--forward-remote-allow-host` | `HOST[:PORT]` または `CIDR[:PORT]` (カンマ区切り、複数指定可) | `forward_open` のリモート転送で許可する宛先 |
| `--forward-local-deny-host` | `HOST[:PORT]` または `CIDR[:PORT]` (カンマ区切り、複数指定可) | `forward_open` のローカル転送と SOCKS5 で拒否する宛先。許可より優先。CIDR の規則は常設のローカル転送にも適用 |
| `--forward-remote-deny-host` | `HOST[:PORT]` または `CIDR[:PORT]` (カンマ区切り、複数指定可) | `forward_open` のリモート転送で拒否する宛先。許可より優先 |
| `--forward-local-deny-private` | なし | ローカル転送と SOCKS5 の宛先のうち、ループバック、リンク ローカル、プライベート、未指定アドレス (`0.0.0.0/8`、`::/128`) を拒否する。接続先が解決したアドレスも含め、接続先の発信時に強制する |
| `--reconnect` | なし | 接続の確立の後に接続先との接続が切れたとき (`COMMAND` の終了、チャネルの切断、キープ アライブの時間切れ)、`COMMAND` を起動し直して状態を戻す ([再接続](#再接続---reconnect))。指定しない場合は、切断で終了コード 4 で終わる |
| `--reconnect-timeout` | 時間 (既定 `5m`) | 最初の切断からこの時間が過ぎても再接続できなければ、終了コード 4 で終わる。正の値のみ。`--reconnect` が必要 |
| `--log-file` | パス | [接続元の監査ログ](#接続元の監査ログ) の基準パス。既定は Linux `~/.local/state/backscratcher/bridge-audit.log` (`XDG_STATE_HOME` があればその下)、macOS `~/Library/Logs/backscratcher/bridge-audit.log`、Windows `%LOCALAPPDATA%\backscratcher\bridge-audit.log` |
| `--log-max-bytes` | バイト数 (既定 `52428800`) | 接続元の監査ログの 1 日分のファイルが切り替わる大きさ。`0` は上限なし。意味は接続先の `--log-max-bytes` と同じ |
| `--no-log` | なし | 接続元の監査ログを記録しない |

### 中継

- 接続先と bridge の版が違う場合は、`backscratcher: version mismatch: bridge <版>, target <版>; update both to the same release` を標準エラーに出し、`initialize` の応答の `instructions` の末尾にも加えて、中継を続けます ([運用ガイドの更新](operations.md#更新))。
- 接続先のツールとリソースを同一の名前・説明・スキーマで公開し、呼び出し・進捗通知 (`progressToken`)・キャンセル通知・ログ通知・確認要求 (`--confirm`) を透過的に中継します。
- 接続先の初期化の結果にある機能に応じて、次の MCP の機能も中継します。
    - Prompts (`prompts`): 接続の時点の `prompts/list` の一覧を同じ名前と引数で公開し、`prompts/get` を接続先へ送ります。
    - Resource Templates: `resources/templates/list` の一覧 (`backscratcher://file/{path}`) を公開し、テンプレートに合う URI の `resources/read` を接続先へ送ります。
    - Completions (`completions`): `completion/complete` を接続先へ送ります。
    - Logging (`logging`): 接続と再接続の後に、接続先へ `logging/setLevel` (`info`) を送ります。接続先の `notifications/message` は接続元のすべてのセッションへ送り、各セッションは、その MCP クライアントが `logging/setLevel` で設定した水準で絞ります (設定していないセッションには送りません)。接続先が通知する事象と水準は [リファレンスのログの通知](reference.md#ログの通知) を参照してください。
- 初期化応答の `instructions` には、接続先の案内文に、有効な `bridge` のツール (ファイル転送、クライアント経由 HTTP プロキシ、ポート転送、remote-dns) の案内を追記して返します。
- 接続先へは、MCP クライアントの名前 `backscratcher-bridge` で接続します。
- `fs_read` の `content_encoding: base64` は、直接の呼び出し、`bridge`、`session` のいずれでも `--redact` と `--max-output` の対象です。転送のバイト列は `fs_read` を通さないため、`--redact` と `--max-output` は適用されません。
- 接続先とのセッションが切断された場合、`--reconnect` を指定していなければ `bridge` も終了します。
- `tools/list` で構成を見分けられます。`transfer_push` と `transfer_pull` があれば、`bridge` 経由で転送が有効です。これらがなく `proxy_status` などの `bridge` のツールがあれば `--no-transfer` の `bridge` です。どちらもなければ、直接接続か、`bridge` のツールがない構成です。
- `--no-transfer` を指定しない場合、プロキシ、ポート転送、remote-dns の有無にかかわらず `internal/channel` (プロトコル v3: 生バイナリ フレーミング) を交渉します。
    - 機能名は `file_transfer`、ストリームの種別は `transfer` です (同時上限 16 ストリーム。セッション全体の同時上限 64 のうち 8 枠は `remote-dns` 専用に予約され、非 DNS 種別の合計上限は 56 です)。
    - 1 つのストリームで 1 つの操作 (`manifest`、`push`、`pull`、`stat`、`mkdir`、`symlink`、`remove`) を扱い、ファイルの中身は 256 KiB の生のバイト列で送ります。MCP の `fs_read`、`fs_write`、`fs_manifest` は使いません。
    - 旧版 (プロトコル v2 以前) の接続先とは接続できず、起動時に両端の更新を促すエラーで停止します。接続先が `file_transfer` を出さない場合 (`--tools` で `fs_manifest` と `fs_read` のどちらかが無効な場合) は、MCP のファイル ツールへ切り替えず起動を止めます。接続先で両方を有効にする (`--tools`) か、`--no-transfer` を指定します。版の文字列が違うだけの警告は中継を止めません。
    - `bridge` を使わない直接の MCP 接続や、`--no-transfer` 単独 (プロキシ・ポート転送・remote-dns なし) の中継はプレーンな JSON-RPC のままで、`transfer` のストリームやキープ アライブは使いません。
- チャネルを交渉するセッションでは、既定でチャネル層のキープ アライブ (`--keepalive 30s`、`--keepalive-timeout 30s`) が有効です。無通信が `--keepalive` 続くと `bridge` から `PING` フレームを送り、`--keepalive-timeout` 以内に接続先から `PONG` または任意のフレームが届かない場合はハーフ オープンとみなしてセッションを閉じます (`--keepalive 0` で無効化できます)。
- 接続先では、各操作を対応するツールの公開範囲で検査します (`manifest` は `fs_manifest`、`pull` は `fs_read`、`stat` は `fs_stat`、`push` は `fs_write`、`mkdir` は `fs_mkdir`、`symlink` は `fs_symlink`、`remove` は `fs_remove`)。読み取り専用の接続先 (`--allow-write` なし。既定) では書き込みの操作を `the target is read-only (started without --allow-write), so transfers cannot <op>` のエラーで拒否します。それらのツールに `--confirm` が付いている場合、接続先は転送の途中で利用者に確認を求めることができないため、その操作を拒否します。`--allow-path` は各操作に適用します。

### transfer_push

接続元のファイルまたはディレクトリを接続先へ転送します。

Table: transfer_push の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `local_path` | string | ○ | 接続元のパス (相対パスは `bridge` の作業ディレクトリ基準) |
| `remote_path` | string | ○ | 接続先のパス (単一ファイル転送時に既存ディレクトリまたは末尾 `/` を指定した場合はその配下に同名で配置) |
| `overwrite` | boolean | | 転送元と異なるファイルやシンボリック リンクを置き換える |
| `exclude` | string[] | | 除外するファイル、ディレクトリ、シンボリック リンクの名前の glob 配列 (例: `[".git", "node_modules", "*.pyc"]`) |
| `dry_run` | boolean | | 転送先を変更せず、ファイルとリンクの転送予定と作成予定のディレクトリ数を返す |
| `delete` | boolean | | ディレクトリの転送で、転送元にないファイル、ディレクトリ、シンボリック リンクを転送先から削除する ([転送先にだけある項目の削除](#転送先にだけある項目の削除))。単一ファイルの転送では無視する |
| `parallel` | integer | | 同時転送ファイル数 (1〜16、省略時は `4`) |

転送を始める前に、書き込む見込みのバイト数と転送先の空き容量を比較します。足りない場合は何も書き込まずにエラーを返します (`dry_run` 時は確認しません)。

- 書き込む見込みのバイト数は、接続先にないファイルとサイズが異なるファイルの合計に、同サイズの既存ファイルのうち最大のものを加えた値です。
- 空き容量は、転送先 (または存在する最も近い親ディレクトリ) を含むファイル システムの値で、転送の `stat` が返す `available_bytes` (`fs_stat` と同じ項目) です。空き容量を報告しない接続先は検査しません。

`local_path` と `remote_path` は、ディレクトリへのシンボリック リンク (Windows ではジャンクションも) の場合、そのパスだけをたどってリンク先のディレクトリを転送します。それより下のシンボリック リンクはたどりません。単一ファイルを、ディレクトリへのリンクである `remote_path` へ送った場合は、リンク先のディレクトリの中に同名で配置します。

`transfer_push` と `transfer_pull` は、転送したファイルの更新時刻を、転送先のファイル システムが扱える精度で保持します。ディレクトリの更新時刻は保持しません。`unchanged` と `exists` のファイルは更新時刻もそのままです。`dry_run` は転送先を変更しません。

ディレクトリの転送は、`exclude` に当たらないディレクトリを、すべて転送先に作ります。中身が、除外に当たるファイルだけのディレクトリや、シンボリック リンクだけのディレクトリも作ります。

- 転送するファイルを下 (子孫を含む) に持つディレクトリは、ファイルの書き込み (この節の後半にある、各ファイルの転送の手順 3 の `make_dirs`) が作ります。
- 転送するファイルを下に持たないディレクトリは、ファイルの転送の前に、接続先にないものを転送の `mkdir` で作ります。転送元のルートが通常のファイルを 1 つも持たない場合は、転送先のルートも作ります。接続先にあるかは、転送先の一覧の `dirs` と、ファイルの親のディレクトリで判定します。
- 作るディレクトリの権限は、接続先の umask で決まります。ディレクトリの更新時刻は保持しません。
- 作れなかったディレクトリ (同じ名前のファイルがある、許可パスの外など) は、`files` にそのパスの `error` の行を出し、`failed` に数えます。ほかのディレクトリとファイルの転送は続けます。
- `dry_run` はディレクトリを作らず、作る予定の数を `dirs` に返します。
- 転送先にだけあるファイル、ディレクトリ、リンクは、`delete` を指定した場合だけ削除します。

`transfer_push` と `transfer_pull` は、ディレクトリの転送で、`exclude` に当たらないシンボリック リンクを次の規則で扱います。

- 転送元のルート内を指す相対リンクは、リンク先の存在にかかわらず、すべてのファイルの転送後に同じリンクの文字列で作ります。`transfer_push` は接続先の転送の `symlink` を使い、`transfer_pull` は接続元で作ります。リンク先がディレクトリでも、リンクをたどって中身を転送することはありません。
- リンクをファイルの後に作るのは、作ったばかりのリンクを、ファイルの書き込みが経由しないようにするためです。また、Windows では、ディレクトリへのリンクの種類を、リンク先があるときに決めるためです。
- リンク先が `/` または `\` で始まるかドライブ名を持つ場合は `skipped` とし、`error` に `link target is absolute` を返します。リンクを置くディレクトリを基準に `.` と `..` を整理してルートの外に出る場合は、`skipped` とし、`link target is outside the source root` を返します。この判定は、ファイル システムを参照せず、文字列の上で行います。リンク先は、まだないことも、別のホストにあることもあるためです。
- `transfer_pull` は、接続先が返すリンクのパスとリンクの文字列を、接続元で同じ規則で検査します。リンクのパスが転送先の外を指す場合と、`--transfer-allow-path` で拒否される場合は `error` です。
- 転送先に同名のリンクがあり、`/` 区切りにしたリンクの文字列が一致する場合は `unchanged` です。文字列が異なる場合、ファイルをリンクで置き換える場合、リンクをファイルで置き換える場合は、`overwrite: true` なら置き換え、そうでなければ `exists` とします。ディレクトリをリンクで置き換えることはできず、`overwrite` によらず `error` です。
- リンクを作った場合は `sent`、`dry_run` で作成を予定する場合は `would-send` です。許可規則や権限などで作れない場合は、そのリンクを `error` として `failed` に数え、ほかの転送を続けます。
- 転送先が Windows の場合、接続先 (`transfer_push`) または接続元 (`transfer_pull`) のユーザーに管理者権限があるか、転送先で開発者モードが有効である必要があります。どちらも満たさない場合、リンクの作成は `error` になります。

各ファイルは次の手順で転送されます。

1. 接続先の転送の `manifest` で既存ファイルの SHA-256 を確認し、一致すれば転送を省略 (`unchanged`)、不一致かつ `overwrite: false` ならスキップ (`exists`) します。`exclude` に当たる項目は、接続先が走査とハッシュの前に除きます。`bridge` も接続元で同じ除外を適用します。
2. 接続先に部分ファイル `<転送先>.backscratcher-part` があるかを、同じ一覧で確かめます (単一ファイルの転送では、その部分ファイルだけの一覧を取ります)。部分ファイルが空でなく、接続元のファイル以下の大きさで、接続先が計算した SHA-256 が接続元のファイルの先頭の同じ長さの SHA-256 と一致する場合は、その位置から続きを送ります (再開)。一致しない場合、部分ファイルがない場合、空の場合、接続元のファイルより大きい場合は、先頭から送ります。空でない部分ファイルが接続元のファイルの全体と一致する場合、内容は再送しません。
3. 1 つの `push` のストリームで、`<転送先>.backscratcher-part` へ 256 KiB 単位の生のバイト列を送ります。更新時刻は要求の `mod_time` (RFC 3339) で渡し、接続先が照合の後に設定します。接続元が Windows 以外の場合は、ファイルの権限 (`rwx` の 9 ビット) を要求の `mode` で渡します。接続先が Windows 以外の場合は、それを部分ファイルに設定し、`mode` がなければ `0644` にします。接続先が Windows の場合は反映しません。親ディレクトリは要求の `make_dirs` で作られ、権限は接続元のディレクトリによらず、接続先の umask で決まります。
4. 接続先が部分ファイルの全体の SHA-256 を要求の値と照合し、一致したら本来のファイル名へリネームします。再開したファイルも、全体を照合します。

呼び出しのキャンセルと、接続先とのセッションの切断 (チャネルまたは `ssh` の終了) で失敗した場合は、部分ファイルを残します。同じファイルの次の転送は、手順 2 で続きから送ります。それ以外の失敗 (書き込みまたは読み取りのエラー、照合の不一致、リネームの失敗) では、部分ファイルを削除します。

Table: transfer_push と transfer_pull の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `source`、`destination` | string | 転送元と転送先のパス |
| `transferred`、`unchanged`、`failed` | integer | 転送したファイルとリンクの数 (`dry_run` 時は予定数)、変更のなかったファイルとリンクの数、失敗数 (`exists` + `error`。作れなかったディレクトリを含む) |
| `bytes` | integer | 転送した総バイト数 |
| `dirs` | integer | この呼び出しで作った、転送するファイルを下に持たないディレクトリの数 (`dry_run` 時は予定数)。すでにあったディレクトリと、ファイルの親として作られたディレクトリは数えない。0 の場合も出力する |
| `deleted` | integer | `delete` で削除した項目の数 (`dry_run` 時は予定数)。0 の場合も出力する |
| `files` | object[] | ファイルとリンクごとの結果 (`path`、`bytes`、`link_target`、`result` [`sent`/`unchanged`/`exists`/`would-send`/`deleted`/`would-delete`/`skipped`/`error`]、`error`、`resumed_bytes`)。作れなかったディレクトリは、そのパス (転送先のルートは `.`) の `error` の行として含む |
| `truncated` | boolean | `files` の行を省略した場合に `true` (`false` のときは省略) |
| `files[].link_target` | string | シンボリック リンクの行だけに付く、`/` 区切りのリンクの文字列。リンクの `bytes` は 0 |
| `files[].resumed_bytes` | integer | 再開によって転送せずに済んだバイト数 (部分ファイルの続きから転送した場合だけ。先頭から転送した場合は省略) |
| `duration_ms` | integer | 所要時間 (ミリ秒) |

`files` が 500 件を超える場合は、`unchanged` の行をすべて、続いて `sent` と `would-send` の行を後ろから省略し、`truncated: true` を返します。`exists`、`error`、`skipped`、`deleted`、`would-delete` の行は残し、それだけで 500 件を超える場合は 501 件目以降を省略します。

`truncated` が `true` のとき、`files` は一部です。`transferred`、`unchanged`、`failed`、`deleted`、`bytes` は、省略した行も含めて全件を数えます。`delete` を伴う大きな転送の削除予定を確かめるときは、`exclude` で範囲を分けて、再び `dry_run` で確かめてください。

#### 転送先にだけある項目の削除

`delete: true` を指定したディレクトリの転送は、ファイルとリンクの転送がすべて終わった後に、転送先のルートの下の項目のうち、次のすべてに当たるものを削除します。

- ファイル、ディレクトリ、シンボリック リンクのどれかである。FIFO、ソケット、デバイス、Windows のジャンクションなどの特殊な項目は削除しません。
- 転送元に同じパスの項目がない。`skipped` になった転送元の項目 (絶対パスやルートの外を指すリンク、特殊なファイル) と、`transfer_pull` では接続先の一覧の `others` の項目 (FIFO、ソケット、デバイス、Windows のジャンクション。[`fs_manifest`](tools.md#fs_manifest) の出力を参照) も、転送元にあるものとして扱います。
- 転送元のディレクトリでない項目 (ファイル、リンク、`skipped` の項目、`others` の項目) と同じパスの下にない。たとえば転送元の `www/shared` が `skipped` のリンクで、転送先の `www/shared` がディレクトリの場合は、その下を削除しません。
- パスのどの要素も `exclude` に当たらない。
- 部分ファイル (`.backscratcher-part` で終わる) でない。

転送先の項目のパスが、転送元のどれかの項目のパスと、大文字と小文字の違い (Unicode の単純な大文字小文字の畳み込み) と Unicode の正規化 (NFC にそろえる) の違いだけで異なる場合は、その項目を削除せず、`path` がその項目、`result` が `skipped`、`error` が理由の行を出します。その下の項目も削除しません。大文字と小文字や正規化を区別しないファイル システム (Windows の NTFS、macOS の APFS) では、両方が同じ項目を指すためです。この規則はすべての OS で同じです。

削除は深いものから 1 つずつ、再帰なしで行います。シンボリック リンクは、リンク自体を削除します。残す項目を下に持つディレクトリは削除せず、行も出しません。`exclude` に当たるディレクトリの下は調べません。

`transfer_pull` は、接続元で削除します。削除する項目そのもの (リンクを置くディレクトリの解決したパスと名前。リンク先ではない) に `--transfer-allow-path` の書き込みの検査を行い、通らない項目は `error` とします。転送先のルートが、ディレクトリを指すリンク (Windows ではジャンクションも) の場合は、リンク先のディレクトリの下を調べます。

`transfer_push` は、接続先の転送の `remove` で削除します。接続先を `--allow-path` 付きで起動している場合、`remove` は、リンクを置くディレクトリとリンクの名前に `--allow-path` の検査を行います。判定に使うのはリンクの場所だけで、リンクの指す先は見ません。許可の内に置かれたリンクは、許可の外を指していても削除できます。許可の外に置かれたリンクは削除できず、`error` の行になって `failed` に数えます。

次のどれかに当たる場合は 1 件も削除せず、`files` の最初の行に、`path` が `.`、`result` が `skipped`、`error` が理由の行を 1 つ出します。

- `failed` が 1 以上 (`exists` と `error`。作れなかったディレクトリとリンクを含む)。
- 転送元または転送先の一覧が不完全 (接続先の一覧の `skipped` が 1 以上、または接続元の転送先の走査の失敗。走査の間に消えた項目による失敗を含みます)。一覧そのものに件数の上限はありません。

削除した項目は `deleted`、`dry_run` で削除を予定する項目は `would-delete` の行として `files` に出し、数を `deleted` に返します。どちらも `failed` には数えません。削除に失敗した項目は `error` として `failed` に数えます。先に `dry_run` で削除の予定を確かめてから実行してください。

### transfer_pull

接続先のファイルまたはディレクトリを接続元へ転送します。引数と出力は [`transfer_push`](#transfer_push) と同一です (`local_path` が転送先になります)。

ディレクトリは、`transfer_push` と同じ規則で接続元に作ります。接続先の一覧の `dirs` のうち、`exclude` に当たらず、取得するファイルを下に持たないものを、接続元にない場合に、ファイルの転送の前に作ります。接続先のルートがファイルを 1 つも持たない場合は、接続元の転送先のルートも作ります。権限は `0755` に接続元の umask を適用したものです。同じ名前の、ディレクトリでないものがある場合は、`error` の行を出します。シンボリック リンクは、接続先の一覧の `links` から `exclude` に当たるものを除き、接続元で `transfer_push` と同じ規則でリンク先の文字列を検査します。

各ファイルは次の手順で転送されます。

1. 接続先の転送の `manifest` で SHA-256 を確認し、接続元の既存ファイルと一致すれば転送を省略 (`unchanged`)、不一致かつ `overwrite: false` ならスキップ (`exists`) します。`exclude` に当たる項目は、接続先が走査とハッシュの前に除きます。`bridge` も接続元で同じ除外を適用します。
2. 接続元の部分ファイル `<接続元の転送先>.backscratcher-part` を調べます。部分ファイルが空でなく、一覧の大きさ以下の場合は、その長さの SHA-256 (`prefix_sha256`) を接続先へ送り、続きを読みます。接続先の先頭と一致しない場合は、部分ファイルを切り詰めて先頭から読み直します。部分ファイルがない場合は先頭から読みます。空の場合と一覧の大きさより大きい場合は、部分ファイルを削除して先頭から読みます。部分ファイルが一覧の大きさと同じ場合は、読み出さずに照合へ進みます。
3. 1 つの `pull` のストリームで、256 KiB 単位の生のバイト列を受け取り、部分ファイルに追記します。
4. 部分ファイルの全体の SHA-256 を一覧の値と、受信したハッシュ (ある場合) の両方と照合し、一致したら接続先の権限を反映し (Windows 以外)、部分ファイルの更新時刻を一覧の `mod_time` に設定してから、本来のファイル名へリネームします。`mod_time` がない場合、解釈できない場合、時刻を設定できない場合は、部分ファイルを削除し、そのファイルを `error` にします。再開したファイルも、全体を照合します。一致しない場合は、部分ファイルを削除してエラーにします (次の転送は先頭から読みます)。

呼び出しのキャンセルと、接続先とのセッションの切断 (チャネルまたは `ssh` の終了) で失敗した場合は、部分ファイルを残します。同じファイルの次の転送は、手順 2 で続きから読みます。それ以外の失敗 (読み取りまたは書き込みのエラー、照合の不一致、リネームの失敗) では、部分ファイルを削除します。

接続先が返すファイル、ディレクトリ、リンクの配置先は接続元で検査します。絶対パスや `..` で転送先の外に出るパスは `error` とし、作成しません。配置先ごとに `--transfer-allow-path` の書き込み許可も検査し、既存のリンクをたどって許可範囲の外に出る場合も `error` とします。ファイルを置き換える場合と、リンクを作る、または置き換える場合の検査は、配置先の項目そのもの (リンクを置くディレクトリの解決したパスと名前) で行います。判定に使うのはリンクの場所だけで、置き換えるリンクのリンク先は見ません。許可の内に置かれたリンクは、許可の外を指していても、リンクだけを置き換えます。許可の外に置かれたリンクは、許可の内を指していても変えられません。

### 接続元の監査ログ

`bridge` と `session` は、接続元で処理する操作を JSON Lines で記録します。`session` は、フォアグラウンドでの起動 (`--detach` を付けない起動) と `--detach` のどちらでも記録します。既定で記録します (`--no-log` で止めます)。形式、日ごとの切り替え、直近 5 日の保持、`--log-max-bytes` による大きさの上限は、接続先の操作ログと同じです ([操作ログの管理](operations.md#操作ログの管理))。ファイルは所有者だけが読める権限で作ります。既定の保存先を開けない場合は、標準エラーに警告を出して記録せずに続けます。`--log-file` で指定した保存先を開けない場合は、起動に失敗します。

Table: 接続元の監査ログ

| 項目 | 内容 |
| --- | --- |
| 記録する操作 | `connect`、`disconnect`、`reconnect` (接続の開始・終了・切断・再接続)、`transfer_push`、`transfer_pull` (`delete` の指定を含む)、`forward_open`、`forward_close` (常設の転送の開始と終了を含む)、`forward_relisten` (再接続の後に接続先で待ち受け直せなかった転送)、`proxy_rules_update`、`remote_dns_start`、`remote_dns_stop`、`confirm` (`session approve` とフォアグラウンドのセッションでの確認の答え) |
| 各記録の項目 | `time` (時刻)、`session_id`、`pid`、`session` (セッションの名前。`bridge` は空)、`target` (`COMMAND` の要約: オプション以外の語、つまり経路のホスト名と接続先のパス。`ssh` のオプションとその値は含めない)、`operation` (操作)、`call_id`、`args` (引数)、`result` (結果の要約)、`is_error` と `error` (成功・失敗と理由)、`duration_ms` (所要時間) |
| 伏せる値 | 引数、結果、エラーの文字列は、接続先の `--redact` と同じ規則 (秘密鍵、トークン、`password=` などの組み) で伏せ字にする。接続元の監査ログでは、この規則を常に有効にする |

- 接続先に中継するだけのツールの呼び出しは記録しません。それは接続先の操作ログに残ります。接続元の監査ログと接続先の操作ログは、役割が違います。
- 書き込みに失敗しても操作は失敗しません。標準エラーへの警告は 1 分に 1 回までで、標準出力 (MCP の通信) には書きません。

### 再接続 (--reconnect)

`--reconnect` を指定すると、接続の確立の後に接続先との接続が切れた場合 (`COMMAND` の終了、チャネルの切断、`--keepalive-timeout` による切断)、`COMMAND` を起動し直します。最初の接続の失敗は対象にせず、`bridge` と `session start` はそのまま失敗します。待ち時間は 1 秒から倍にして 30 秒までとし、最初の切断から `--reconnect-timeout` (既定 `5m`) を過ぎたら、終了コード 4 で終わります。

- 再接続の間のツールの呼び出し、`resources/read`、`prompts/get`、`completion/complete` は、待たずに `target disconnected; reconnecting` を含むエラーを返します。`tools/list`、`resources/list`、`resources/templates/list`、`prompts/list` は、切断の前の一覧を返します。
- 再接続の後、次の順に状態を戻します。

Table: 再接続の後の再適用

| 順 | 状態 | 再適用 |
| --- | --- | --- |
| 1 | 版の確認とツールの一覧 | 切断の前と同じかを確かめる。違う場合は再接続を失敗として終える (終了コード 4) |
| 2 | remote-dns | チャネルの交渉をやり直し、接続先の設定を送り直す |
| 3 | プロキシ | プロキシの規則 (`proxy_rules_update` の後の規則を含む) は接続元にあり、新しいチャネルで引き続き使う |
| 4 | ポートの転送 | 接続元で待ち受ける転送は保ち、接続先で待ち受ける転送 (`forward_open` で作ったものを含む) は同じポートで開き直す。開けないものは記録して飛ばす |
| 5 | `env_init` | 成功した最後の `env_init` の呼び出しを、同じ引数でもう一度呼び出す。`env_clear` の後は呼ばない。失敗しても再接続は続ける |

- 版の確認は、チャネルの交渉と `initialize` の後に行います。remote-dns、プロキシ、ポートの転送はチャネルの交渉の中で戻り、その後にファイル転送の経路と `env_init` を戻します。
- 接続先で動いていたジョブ (`job_start` で起動したもの) は戻りません。再接続の後の `job_list` や `job_read` などでそのジョブが見つからない場合のエラーの文に、接続の切断で終わった可能性を加えます。`env_init` 以外のセッション環境も戻りません。
- 再接続の開始・成功・失敗は、標準エラー (切り離したセッションは `session logs`)、接続元の監査ログ、MCP クライアントへの `notifications/message` (警告。MCP クライアントが `logging/setLevel` で受け取る水準を設定している場合) に記録します。
- `session status` の `state` は、再接続の間 `reconnecting` です。
- 再接続では `COMMAND` を端末のない状態で起動します。パスワードの入力が要る経路では、`backscratcher ssh-pass` で保存したパスワードを使える場合だけ再接続できます。端末からの入力は待ちません。

### チャネルの圧縮 (--compress)

`bridge` と接続先の `backscratcher` のあいだのチャネルは、フレームのペイロードを zstd で圧縮できます。SSH の圧縮 (`ssh -C`) とは別の仕組みで、`bridge` が要求し、接続先が対応していれば従います。両端が対応していれば既定で有効です。

- 圧縮するのは `MCP`・`MCP_PART`・`DATA` のフレームのペイロードで、フレームごとに独立して圧縮します (フレームのあいだで文脈を共有しません)。256 バイト未満のペイロードと、圧縮しても小さくならないペイロードは、そのまま送ります。
- `--compress off|fastest|default|better` でレベルを選びます (既定 `default`)。`off` は圧縮を要求しません。接続先は、自分が送る向きにも `bridge` が要求したレベルを使います。知らない値はエラーで起動を中止します (`--compress must be off, fastest, default or better`)。プロファイルの `bridge` には `"--compress", "off"` のように書けます。プロファイルとコマンド ラインの両方で指定した場合は、コマンド ラインの値を使います ([接続先のプロファイル](#接続先のプロファイル-profile))。
- 接続先は、起動コマンドに `--no-compress` を付けると圧縮を断ります ([接続先のオプション](reference.md#オプション))。
- 片方が旧版の組み合わせでは圧縮せずに接続し、回線のバイト列は変わりません。`bridge` は接続先の旧版を `HELLO` に `compression` がないことで判断します。
- `bridge` は、チャネルの交渉が終わるたびに (`--reconnect` での接続し直しを含む)、標準エラー出力に 1 行を出します。
    - 使う場合: `backscratcher: channel compression: zstd (level default)`
    - 使わない場合: `backscratcher: channel compression: off (<理由>)`。理由は `--compress off`、`the target does not support compression (older backscratcher)`、`the target refuses compression (--no-compress)`、`no common method` のいずれかです。
- `session status` の JSON の `compression` に、状態と、送受信したバイト数を示します ([セッションの状態の JSON](#セッションの状態の-json))。
- 送信中の量の上限、MCP とデータの公平な分配、書き込みの停滞の監視は、回線のバイト数 (圧縮後) で数えます。ストリームごとの流量制御の窓は展開後のバイト数で数えます。展開後の大きさは、`DATA` と `MCP_PART` は 32 KiB、`MCP` は 64 MiB までで、超えるペイロードと壊れたペイロードは、プロトコル違反として接続を切ります。プロトコルは [開発ガイド](development.md#多重化チャネルとプロキシ転送名前解決の構成) を参照してください。

#### 使い分けの目安

速さと縮み方の数値は、[計測の結果](#計測の結果) によります。

- 既定の `default` が適しているのは、遅い回線 (VPN、モバイル回線、多段の SSH など) で、テキスト (ログ、ソース、設定、JSON) を運ぶ場合です。回線のバイト数は約 4 分の 1 になります。
- `--compress off` にするのは、次の場合です。
    - 回線が速く、1 つのストリームの転送の速さが圧縮の速さ (`default` で約 78 MiB/s、`fastest` で約 95 MiB/s) を超える場合。同じ LAN や同じ機器の仮想マシンなど。圧縮が転送の速さの上限になります。この場合は `fastest` でも遅くなる場合があります。
    - 運ぶ中身がほとんど圧縮済み (画像、動画、アーカイブ、暗号化されたファイル) の場合。回線のバイト数は変わらず、CPU の時間だけが加わります。
    - SSH の圧縮 (`ssh -C`、`Compression yes`) を有効にしている場合。二重に圧縮することになり、利点がありません。
- 接続先の CPU が乏しい場合は、接続先の起動コマンドに `--no-compress` を付けます。接続先は展開と圧縮の両方を行います。
- レベルは、`fastest` と `default` の差が小さいため、既定のままで足ります。`better` は、速い回線では遅くなるため、遅い回線でテキストを大量に運ぶ場合に限ります。

#### 計測の結果

環境: Linux (WSL2、カーネル 6.18.58.1-microsoft-standard-WSL2)、amd64、Intel Xeon Gold 6254 (3.10 GHz、論理 72 コア)、Go 1.27.5、`internal/channel` のプロセス内の計測 (`TestCompressionOnLinks`)。回線は、遅い回線が 1 MiB/s に抑えた書き込み (データは 4 MiB)、速い回線が抑えない書き込み (データは 32 MiB) です。1 通りにつき 1 回の計測で、時間は単一のストリームまたは MCP の流れの、最後のバイトが届くまでです。テキストは、ログ行の形 (時刻、ホスト名、可変の数値) の文章で、MCP の JSON は 1 メッセージが約 32 KiB の `result` の文字列にそれを入れたものです。縮み方は中身で変わります。

Table: 圧縮のレベルごとの回線のバイト数と時間 (プロセス内)

| 負荷 | 回線 | レベル | 回線のバイト数 | 時間 (ミリ秒) |
| --- | --- | --- | --- | --- |
| MCP の JSON のテキスト | 遅い (1 MiB/s) | `off` | 4,196,764 | 4,138 |
| MCP の JSON のテキスト | 遅い (1 MiB/s) | `fastest` | 998,908 | 1,062 |
| MCP の JSON のテキスト | 遅い (1 MiB/s) | `default` | 1,003,442 | 1,097 |
| MCP の JSON のテキスト | 遅い (1 MiB/s) | `better` | 976,697 | 1,126 |
| テキストのファイル (`transfer`) | 遅い (1 MiB/s) | `off` | 4,196,403 | 4,147 |
| テキストのファイル (`transfer`) | 遅い (1 MiB/s) | `fastest` | 998,395 | 1,117 |
| テキストのファイル (`transfer`) | 遅い (1 MiB/s) | `default` | 1,002,083 | 1,141 |
| テキストのファイル (`transfer`) | 遅い (1 MiB/s) | `better` | 974,491 | 1,192 |
| 乱数 (縮まない) | 遅い (1 MiB/s) | `off` | 4,196,403 | 4,143 |
| 乱数 (縮まない) | 遅い (1 MiB/s) | `fastest` | 4,196,403 | 4,151 |
| 乱数 (縮まない) | 遅い (1 MiB/s) | `default` | 4,196,403 | 4,151 |
| 乱数 (縮まない) | 遅い (1 MiB/s) | `better` | 4,196,403 | 4,192 |
| MCP の JSON のテキスト | 速い (抑えない) | `off` | 33,574,095 | 252 |
| MCP の JSON のテキスト | 速い (抑えない) | `fastest` | 7,991,055 | 505 |
| MCP の JSON のテキスト | 速い (抑えない) | `default` | 8,027,370 | 601 |
| MCP の JSON のテキスト | 速い (抑えない) | `better` | 7,813,125 | 939 |
| テキストのファイル (`transfer`) | 速い (抑えない) | `off` | 33,570,867 | 27 |
| テキストのファイル (`transfer`) | 速い (抑えない) | `fastest` | 7,986,787 | 337 |
| テキストのファイル (`transfer`) | 速い (抑えない) | `default` | 8,016,307 | 409 |
| テキストのファイル (`transfer`) | 速い (抑えない) | `better` | 7,795,571 | 578 |
| 乱数 (縮まない) | 速い (抑えない) | `off` | 33,570,867 | 23 |
| 乱数 (縮まない) | 速い (抑えない) | `fastest` | 33,570,867 | 69 |
| 乱数 (縮まない) | 速い (抑えない) | `default` | 33,570,867 | 79 |
| 乱数 (縮まない) | 速い (抑えない) | `better` | 33,570,867 | 133 |

- テキストは、どのレベルでも回線のバイト数が約 24% になります。遅い回線では時間が約 4 分の 1 になり、レベルによる差は 1 割ほどで、回線のバイト数の差も 3% ほどです。
- 縮まない乱数は、フレームを圧縮せずに送るため、回線のバイト数は変わりません。圧縮を試みる CPU の時間だけが加わります (遅い回線では時間の差は約 1%)。
- 抑えない回線 (メモリ上の接続) では、圧縮にかかる CPU の時間の分だけ、転送の時間が延びます。1 つのストリームのテキストの転送は、`off` が 1 GiB/s を超えるのに対し、`fastest` が約 95 MiB/s、`default` が約 78 MiB/s、`better` が約 55 MiB/s です。
- 1 フレームの圧縮の費用の計測 (`TestCompressionThreshold`、`default`) では、ログ行のテキストのフレームは 256 バイトで縮まず (271 バイトになる)、384 バイトで約 30%、1,024 バイトで約半分になります。繰り返しの多い JSON は 192 バイトから縮みます。圧縮に 1.5 から 5 マイクロ秒、展開に 0.2 から 2 マイクロ秒かかります。この結果を踏まえて、しきい値を 256 バイトにしています。

コンテナーの sshd を通す計測 (`scripts/measure-forward-share.sh`) の結果です。環境: 同じ開発機 (amd64、Podman、Oracle Linux 10 のコンテナーの OpenSSH 9.9p1)、両方向を 1 MiB/s に抑える `ProxyCommand` の中継、16 MiB の乱数のファイルの `transfer_push` (`parallel` 4) と、同じ向きのポート転送 (ログ行のテキスト) を同時に流します。`link` は中継が接続元からコンテナーへ通したバイト数、`fwdbytes` は受信側が受け取ったテキストのバイト数 (圧縮前) です。

Table: sshd 経由の計測 (1 MiB/s)

| `--compress` | `link` (バイト) | `fwdbytes` (バイト) | 転送の時間 (秒) | `session status` の `sent_bytes` と `sent_wire_bytes` |
| --- | --- | --- | --- | --- |
| `off` | 40,431,616 | 23,663,616 | 37.7 | 45,407,544 と 45,407,544 |
| `default` | 22,921,216 | 27,524,096 | 21.0 | 64,194,872 と 27,500,017 |

乱数のファイルは縮まないため、`default` では同じ時間に多くのテキストが通り、乱数のファイルの転送が先に終わります (時間が 37.7 秒から 21.0 秒)。

中継を抑えない (速さ `0`、64 MiB の乱数のファイルとテキストのポート転送) 場合の `link` は、`off` が 459,355,088 バイト (1.0 秒)、`default` が 108,267,420 バイト (0.6 秒) でした。この中継は Python の `ProxyCommand` で、抑えない場合の上限は中継の速さです。

### クライアント経由 HTTP プロキシ・ポート転送・名前解決

`bridge` と接続先の双方で対応するオプションを有効にした場合、既存の SSH セッションの標準入出力上で HTTP / HTTPS プロキシ、TCP ポート転送、および接続元を使う名前解決を行います。オプション、ツール、上限は、次の文書を参照してください。

- **クライアント経由 HTTP プロキシ**: [クライアント経由 HTTP プロキシ](client-proxy.md)
- **ポート転送** (ローカル転送、リモート転送、SOCKS5): [SSH stdio 経由のポート転送](port-forward.md)
- **接続元を使う名前解決 (`remote-dns`)**: [接続元を使う名前解決 (remote-dns)](remote-dns.md)

## SSH 経路プロキシ (connect)

`backscratcher connect` は、SSH 接続そのものを認証付きの HTTP プロキシ (SSH 経路プロキシ) 経由で中継する、`ssh` の `ProxyCommand` 用のサブコマンドです。接続元で `bridge` と同じ実行ファイルを使用します。Git for Windows の `connect` と、HTTP プロキシの範囲で引数・環境変数に互換性があります。

```text
backscratcher connect [-d] [-w SECONDS] [--password-file PATH] -H [http://][USER@]PROXY[:PORT] HOST PORT
```

Table: backscratcher connect の引数

| 引数 | 内容 |
| --- | --- |
| `-H` | SSH 経路プロキシ。必須。既定のポートは 80 |
| `-w` | 接続から `CONNECT` の応答までの上限。既定 30 秒、`0` で上限なし |
| `--password-file` | パスワード ファイル ([SSH 経路プロキシ](ssh-proxy.md)) |
| `-d` | 診断 |
| `-V` | バージョンを標準出力に出す |
| `-h`、`--help`、最初の引数の `help` | ヘルプを標準出力に出す |

Table: backscratcher connect の概要

| 項目 | 内容 |
| --- | --- |
| 環境変数 | ユーザー名: `HTTP_PROXY_USER`、`CONNECT_USER`。パスワード: `HTTP_PROXY_PASSWORD`、`CONNECT_PASSWORD`。`HTTP_PROXY` は参照しない |
| 認証 | ユーザー名がある場合は最初の要求から Basic 認証を付与する。407 は再送せずに失敗とする |
| 終了コード | 中継終了時は 0、失敗時は 1 (理由を標準エラーに 1 行で出力する)、引数の誤りは 2 (誤りの 1 行と短い使い方を標準エラーに出力する)、パスワードの問い合わせを Ctrl+C で止めた場合は 5 |

Host ブロックの書き方、資格情報とパスワード ファイルの権限、Tera Term の設定との対応、検証済みの範囲は [SSH 経路プロキシ](ssh-proxy.md) を参照してください。

## シェルからの利用 (session、call、tools)

MCP サーバーを登録できないエージェントが、シェルのコマンドで接続先のツールを使うためのサブコマンドです。`session start` が接続元で `bridge` と同じ中継を常駐させ、Unix ドメイン ソケットで MCP を待ち受けます。`call` と `tools` は、実行のたびにソケットでセッションに接続します。手順、確認が必要なツールの扱い、検証済みの範囲は [MCP を登録できないエージェントからの CLI での利用](cli-without-mcp.md) を参照してください。

```text
backscratcher session start [--session NAME] [--detach] [--connect-timeout DURATION] [--idle-timeout DURATION] [--verbose] [bridge-options] -- COMMAND...
backscratcher session status [--session NAME]
backscratcher session stop [--session NAME]
backscratcher session list
backscratcher session logs [--session NAME] [--previous] [--tail N] [--follow]
backscratcher session approve [--session NAME]
backscratcher call TOOL [--session NAME]... [--json FILE] [--quiet] [--json-errors] [--pretty] [--field KEY] [KEY=VALUE | KEY:=JSON ...]
backscratcher tools [--session NAME] [--schema] [--instructions] [TOOL ...]
```

Table: backscratcher session、call、tools の概要

| コマンド | 内容 |
| --- | --- |
| `session start` | セッションを開始する ([セッションの開始](#セッションの開始-session-start)) |
| `session status`、`stop`、`list` | セッションの状態を出力する、セッションを終了する、動作中のセッションを一覧にする ([セッションの状態と終了](#セッションの状態と終了-session-statusstoplist)) |
| `session approve` | 切り離したセッションの確認の質問に、端末で答える ([確認への回答](#確認への回答-session-approve)) |
| `session logs` | 切り離したセッションのログを出力する ([ログの出力](#ログの出力-session-logs)) |
| `call` | ツールを呼び出す ([ツールの呼び出し](#ツールの呼び出し-call)) |
| `tools` | ツール名と説明の最初の文を 1 行に 1 つ出力する。`--schema` は説明の全文と入力スキーマを JSON で、`--instructions` はエージェントへの案内を出力する |

`--session` の既定は、どのコマンドでも環境変数 `BACKSCRATCHER_SESSION`、それもなければ `default` です。

### セッションの開始 (session start)

`session start` は、`bridge` のオプションをすべて受け付けます。加えて、次のオプションを使えます。

Table: session start のオプション

| オプション | 内容 |
| --- | --- |
| `--session` | セッションの名前。英数字、`.`、`_`、`-` の 1〜32 文字 |
| `--detach` | 切り離して起動し、接続できた時点で状態を JSON で出力して戻る。失敗時はログを標準エラーに出力して終了コード 1 |
| `--idle-timeout` | MCP クライアントの接続がない状態が続いたら終了。既定は終了しない |
| `--connect-timeout` | 接続先への接続の時間制限。既定 `60s`、`0` で無制限 |
| `--verbose` | 保持した `tools/list` の結果の使用、取得し直し、破棄をセッションのログに記録する ([ツールの一覧の保持](cli-without-mcp.md#ツールの一覧の保持)) |

接続先への接続が完了していないセッション (`state` が `connecting`) に対する `call` と `tools` は、待たずに終了コード 4 で終わります。`stop` は、このセッションも終了させます。

`--detach` を付けない場合、セッションはフォアグラウンドで動きます。`--detach` で切り離したセッションの出力は、`NAME.log` に書きます。同じ名前で再び始めると、既存の `NAME.log` を `NAME.log.1` へ改名してから新しいログを作ります。古い `NAME.log.1` は置き換えます。改名に失敗したときは、`NAME.log` を切り詰めて開始します。

### セッションの状態と終了 (session status、stop、list)

- `status` は状態を 1 行の JSON で、`list` は動作中のセッションを 1 行に 1 つ出力します ([セッションの状態の JSON](#セッションの状態の-json))。
- `stop` は終了を要求し、終了するまで待ちます。
- セッションがない場合、`status` と `stop` は終了コード 4 で終わります。`NAME.log` がある場合は、このときのエラー メッセージの末尾に `backscratcher session logs --session NAME` を示します。

### 確認への回答 (session approve)

`session approve` は、切り離したセッションの確認の質問に、端末で答えるコマンドです。セッションのソケットに接続して (制御の要求 `approve`) 質問を受け取り、フォアグラウンドのセッションと同じ表示で `y` / `n` を尋ねて答えを返します。

- 標準入力と標準出力が端末の場合だけ動き、そうでなければ終了コード 2 で終わります。
- 接続する前に出た質問は、接続した時点で表示します。質問を取り下げられた (呼び出しがキャンセルされた) 場合は、表示を取り下げます。
- 同時に動かせる `approve` は 1 つで、2 つ目は終了コード 1 で終わります。
- フォアグラウンドのセッション (`--detach` なしで起動したもの) に対しては、終了コード 1 で終わります。
- セッションがない場合と、接続が切れた場合は、終了コード 4 で終わります。
- Ctrl+C を押すと、終了コード 0 で終わります。

### ログの出力 (session logs)

`session logs` は、切り離したセッションの `NAME.log` を、書かれたとおりに標準出力へ出します。セッションが動いていなくても読めます。ログがない場合は、標準エラーに `no log of session "NAME"` (`--previous` では `no previous log of session "NAME"`) を出して、終了コード 1 で終わります。

Table: session logs のオプション

| オプション | 内容 |
| --- | --- |
| `--previous` | 直前のログ `NAME.log.1` を出す |
| `--tail N` | 末尾の `N` 行 (0 以上。末尾に改行のない行も 1 行) だけを出す |
| `--follow` | 追記を出し続け、セッションの終了で残りを出して終了コード 0 で終わる。動いていないセッションではすぐ終了コード 0、割り込みで終了コード 5 で終わる。`--previous` との同時指定は使い方の誤り (終了コード 2) |

### ツールの呼び出し (call)

`TOOL` は `call` の直後に置いてください。`--session` を複数回指定すると、読み取り専用のツールを複数のセッションで呼び出せます (終了コードなどの詳細は [複数のセッションでの呼び出し](cli-without-mcp.md#複数のセッションでの呼び出し))。引数は、次の書式で渡します。各書式の詳細は [ツールの呼び出し](cli-without-mcp.md#ツールの呼び出し) を参照してください。

Table: call の引数の書式

| 書式 | 内容 |
| --- | --- |
| `KEY=VALUE` | 入力スキーマの型に変換する。文字列の配列は、繰り返しで要素を追加する。`[` で始まり JSON の文字列の配列として読める値も 1 要素として扱い、標準エラーに `KEY:=` を案内する |
| `KEY=@FILE` | ファイルの内容を値にする。UTF-8 のテキストに限る |
| `KEY=@-` | 標準入力の内容を値にする。1 つのキーだけに使える |
| `KEY:=JSON` | JSON として読み、入力スキーマの配列・オブジェクト・数値・整数・真偽値・文字列と照合する。`KEY:=@FILE`、`KEY:=@-` も使える。不一致は、キーと期待する型を示す使い方の誤りになる |
| `--json FILE` | 引数全体を JSON で渡す。`-` は標準入力 |

同じキーでの `KEY=VALUE` と `KEY:=JSON` の混在と、`KEY:=` の繰り返しは、使い方の誤りです。

結果の JSON を 1 行で標準出力に、進捗を標準エラーに出力します。`--pretty` は字下げした JSON を、`--field KEY` は最上位のキーの値だけを出力します。割り込みで、接続先の処理をキャンセルします。

Table: call の終了コード

| 終了コード | 内容 |
| --- | --- |
| 0 | 成功 |
| 1 | ツールのエラー。`--field` で、結果にキーがない場合と、テキストだけの結果の場合を含む |
| 2 | 使い方の誤り。未知のツールと、入力スキーマに合わない引数を含む。ツールは呼ばない |
| 4 | セッションに接続できない、または接続が切れた |
| 5 | 割り込み |

### 確認が必要なツールの扱い (--confirm)

接続先の `--confirm` で確認が必要なツールの扱いは、セッションの起動方法で決まります。

Table: 起動方法ごとの確認の扱い

| 起動方法 | 扱い |
| --- | --- |
| フォアグラウンドで起動し、標準入力と標準エラーが端末である | その端末で尋ねる |
| フォアグラウンドで起動し、標準入力と標準エラーのどちらかが端末でない | 対象のツールをエラーにする |
| `--detach` で切り離して起動した | 対象のツールの呼び出しを保留し、`session approve` が答えるまで待つ |

- `--detach` で切り離したセッションは、5 分以内に答えがない場合 (`approve` が 5 分以内に接続しない場合を含む) と、呼び出しがキャンセルされた場合に、呼び出しを拒否します (エラーを返します)。
- MCP クライアントが添えた答えは、接続先へ渡しません。
- 質問を表示する前に端末へ入力した行 (ssh の問い合わせを見越して入力した `y` など) は、答えとして扱いません。質問の前に端末の未読の入力を破棄し、質問の表示より前に読んだ行も破棄します。

### ソケットの場所

Table: ソケットの既定の場所

| OS | ディレクトリ |
| --- | --- |
| Linux | `$XDG_RUNTIME_DIR/backscratcher/sessions`。`XDG_RUNTIME_DIR` がない場合は、一時ディレクトリの `backscratcher-UID/sessions` |
| macOS | `/tmp/backscratcher-UID/sessions`。`XDG_RUNTIME_DIR` がある場合は、Linux と同じ |
| Windows | `%LOCALAPPDATA%\backscratcher\sessions` |

場所は `BACKSCRATCHER_SESSION_DIR` で変更できます。ディレクトリは本人だけが使える権限で作り、ほかのユーザーが使えるディレクトリは拒否します。

ソケットのパスは 103 バイトまでです。`BACKSCRATCHER_SESSION_DIR` がなく、既定のディレクトリでのパスがこれを超える名前のセッションは、`/tmp/backscratcher-UID/sessions` に置きます (Windows を除きます)。状態とログも同じディレクトリに置きます。切り替えは名前ごとで、`session list` は両方のディレクトリを見ます。切り替え先でも超える場合と、`BACKSCRATCHER_SESSION_DIR` で指定したディレクトリで超える場合は、エラーです。

### セッションの状態の JSON

`session status`、`session list`、`session start --detach` が出力するセッションの状態の JSON は、次のフィールドを持ちます。

Table: セッションの状態の JSON

| フィールド | 型 | 内容 |
| --- | --- | --- |
| `name` | string | セッションの名前 |
| `state` | string | `connecting` (接続先へ接続中)、`ready` (ツールを呼べる)、または `reconnecting` (`--reconnect` で接続を戻している間) |
| `pid` | integer | セッションのプロセス ID |
| `started` | string | 開始時刻 (RFC 3339) |
| `mode` | string | `foreground` (フォアグラウンドで起動) または `detached` (`--detach` で切り離して起動) |
| `confirm` | string | 確認が必要なツールの扱い。`terminal` (起動した端末で尋ねる)、`approve` (切り離したセッション。`session approve` の答えを待つ) または `refuse` (エラーにする) |
| `version` | string | 接続元の `backscratcher` の版 |
| `remote_version` | string | 接続先の `backscratcher` の版。`ready` になるまでは省略 |
| `command` | array | 接続先へ接続するコマンド (`--` の後の引数) |
| `socket` | string | セッションのソケットのパス |
| `log` | string | 切り離したセッションの `NAME.log` の絶対パス。フォアグラウンドのセッションでは省略する。内容は `session logs` で読む |
| `clients` | integer | 接続中の MCP クライアントの数 |
| `idle_timeout` | string | `--idle-timeout` の値 (Go の時間の書式。例: `30m0s`)。指定しない場合は省略 |
| `compression` | object | チャネルの圧縮の状態 ([チャネルの圧縮](#チャネルの圧縮---compress))。`ready` になるまでは省略。フィールドは次の表のとおり |

Table: compression のフィールド

| フィールド | 内容 |
| --- | --- |
| `method` | `zstd`、または使わない場合は `none` |
| `level` | 使う場合の `fastest`・`default`・`better` |
| `reason` | 使わない場合の理由。標準エラーの行と同じ文 |
| `sent_bytes`、`sent_wire_bytes` | 送った `MCP`・`MCP_PART`・`DATA` のペイロードの、圧縮前と回線上のバイト数の合計 |
| `received_bytes`、`received_wire_bytes` | 受け取ったペイロードの、展開後と回線上のバイト数の合計 |

`method`・`level`・`reason` は今の接続の交渉の結果です。バイト数はセッションの開始からの合計で、`--reconnect` で接続し直しても続けて数えます。圧縮を使わない接続でも数え、このとき 2 つの値は同じになります。`MCP`・`MCP_PART`・`DATA` 以外のフレーム (制御、ACK、窓の更新) は数えません。

`session`、`call`、`tools` は結果を標準出力に出力します。標準出力を MCP の通信だけに使うのは `--mcp` と `bridge` です。

## 接続診断と復旧の確認

`backscratcher doctor --profile NAME` はプロファイルの読み込み、権限、引数を接続元だけで検査します。たとえば、`--remote-dns` なしで `--remote-dns-allow-host` を指定すると、`profile` の段階で失敗します。接続コマンドの起動可否やポートの空き状況は検査しません。

`--connect` を加えると、設定したコマンドを起動し、MCP の初期化と `tools/list` の最終ページまでを 30 秒以内に確認します。認証、起動時の初期化、ネットワーク設定が実行されるため、信頼できる設定を使ってください。ツール呼び出しや常駐セッションの作成は行いません。標準出力には段階ごとの結果 (`ok`、`failed`、`skipped`) と取得したツール数を出力します。

失敗した場合は、理由を標準エラーに出力します。接続の失敗では、起動したコマンド (`ssh` など) の標準エラーの末尾 4 KiB も `command:` に続けて示します。いずれも組み込みの伏せ字を適用し、制御文字を除きます。接続先が JSON-RPC エラーを返した場合はコードだけを示します。終了コードは正常 0、失敗 1、使い方の誤り 2、接続喪失 4、割り込み 5 です。

転送が有効なら、読み取り専用でも `transfer_push` の `dry_run=true` が使えます。`would-send` は差分からの予測であり、書き込み権限や空き容量は保証しません。実転送は操作ごとの検査を受けるため、`failed` と `files` を確認してください。`--no-transfer` で転送を無効にできます。再接続中の転送は、ほかのツールと同じく `RECONNECTING` で拒否します。

監査の `reapplied` に `env_init` を含めるのは適用を確認できたときだけです。適用できなかった場合は、警告と監査の `environment_recovery_reason` に、終了コードまたは失敗の種類 (`timed_out`、`POLICY_DENIED` など) を示します。コマンドの出力と環境変数の値は含めません。

`session status` の `environment_recovery` は直近に完了した再接続の結果です。初回 (再接続前) は省略され、`reconnecting` の間は完了を待ちます。保存した設定がなければ `not_needed`、`env_init` がエラーなく `applied=true` を返せば `applied`、それ以外は `failed` です。`ready` でも環境が戻っていない場合があります。警告、監査ログ、`sys_get_info` の `session_env` で現在の状態を確認し、必要に応じて `env_init` を実行してください。手動の設定で復旧記録は変わりません。成功した最後の設定だけを保存し、`env_clear` が成功すると消去します。

## 接続先のプロファイル (profile)

接続先ごとの `bridge` の起動方法 (経路、接続元のオプション、接続先のオプション) を 1 つの JSON ファイルに書いて名前を付け、`--profile` で使います。長い `COMMAND` と起動オプションを、`bridge`、`session start`、[登録コマンド](#登録コマンドの生成-register) で繰り返さずに済みます。

```text
backscratcher bridge --profile NAME [OPTIONS] [-- COMMAND]
backscratcher session start --profile NAME [OPTIONS] [-- COMMAND]
backscratcher profile list
backscratcher profile show NAME
backscratcher profile dir
```

Table: 接続先のプロファイル

| 項目 | 内容 |
| --- | --- |
| 置き場所 | `os.UserConfigDir()` の `backscratcher/profiles/NAME.json` (Linux は `~/.config/`、macOS は `~/Library/Application Support/`、Windows は `%APPDATA%\`)。環境変数 `BACKSCRATCHER_PROFILE_DIR` で変えられる |
| 名前 | 英数字と `.`、`_`、`-` だけ。先頭は英数字 |
| 内容 | `{ "command": [...], "bridge": [...], "target": [...], "description": "..." }`。キーは次の表のとおりで、未知のキーはエラー |
| `bridge --profile NAME`、`session start --profile NAME` | プロファイルの内容で起動する。`--profile` は 1 回だけ指定できる |
| `profile list` | 名前と `description` を、タブ区切りで 1 行に 1 つ出力する。使えないファイルは、説明の代わりに理由を出す |
| `profile show NAME` | ファイルの場所、内容、`target` の `--args-b64` の値、組み立てたコマンド ラインを出力する |
| `profile dir` | 置き場所を出力する |

Table: プロファイルのキー

| キー | 内容 |
| --- | --- |
| `command` | 必須。経路と接続先の起動。`--mcp` までを書く |
| `bridge` | 接続元の `bridge` のオプション。コマンド ラインに書けるものを 1 要素ずつ書く (`--` と `--profile` は書けない) |
| `target` | 接続先の `backscratcher` のオプション |
| `description` | `profile list` に出す説明 |

- プロファイルの `bridge` のオプションの後に、コマンド ラインのオプションを加えます。値を 1 つだけ取るオプション (`--keepalive` など) はコマンド ラインが優先し、繰り返せるオプション (`--forward-remote-allow-host` など) は両方を使います。`bridge` のオプションの一覧はプロファイルに持たないため、`bridge` に加わったオプションはそのままプロファイルに書けます。
- コマンド ラインで `-- COMMAND` を指定した場合は、プロファイルの `command` を使いません。このとき `target` のオプションも使いません (`target` は `command` が起動する接続先のためのものです)。`--profile` を使うときは、`COMMAND` を `--` の後に書いてください。`--` なしで書いた `COMMAND` は、プロファイルの `command` と混ざって誤りになります。
- `target` のオプションは、`backscratcher args encode` と同じ実装で `--args-b64` にして、`command` の末尾に加えます。空白、引用符、`$`、`\` を含む値も、シェルを通らずにそのまま接続先へ届きます。
- ファイルは、自分または root が所有し、グループとほかのユーザーが書けないことを確かめます (OpenSSH が `~/.ssh/config` に行う検査と同じです)。条件を満たさない場合はエラーにします。ファイルを読む前に名前を検査し、`..` やパスの区切りを含む名前は拒否します。
- プロファイルにパスワードなどの秘密の値は書きません。SSH のパスワードは [`ssh-pass`](ssh-password.md) で保存します。ファイルは、ほかのユーザーが読めても検査を通ります。
- `session start --detach` は、起動した時点のプロファイルの内容を、切り離したセッションへそのまま渡します。

## 登録コマンドの生成 (register)

`backscratcher register` は、エージェントへ `bridge` を登録するコマンドや設定を標準出力に表示します。実行も、ファイルの書き込みもしません。

```text
backscratcher register --agent AGENT --name NAME [--bridge PATH] --profile PROFILE [BRIDGE_OPTIONS] [-- COMMAND [TARGET_OPTIONS]]
backscratcher register --agent AGENT --name NAME [--bridge PATH] [BRIDGE_OPTIONS] -- COMMAND [TARGET_OPTIONS]
```

Table: register の --agent

| `--agent` | 表示 |
| --- | --- |
| `claude` | `claude mcp add NAME -- ...` のコマンド。接続元の OS のシェルの規則で引用する (Windows は PowerShell、それ以外は POSIX のシェル) |
| `codex` | `~/.codex/config.toml` の `[mcp_servers.NAME]` のテーブル |
| `copilot` | Copilot CLI の `mcp-config.json` の `mcpServers` の項目 (`type` は `local`、`tools` は `["*"]`) |
| `vscode` | `.vscode/mcp.json` の `servers` の項目 (`type` は `stdio`) |
| `agy` | Antigravity の MCP の設定の `mcpServers` の項目 |
| `json` | 汎用の `{ "command", "args" }` |

- `NAME` は、英数字、`_`、`-` だけで、先頭は英数字です。
- `--bridge` を省くと、今動いている `backscratcher` の絶対パスを登録します。
- `--profile` を指定すると、`bridge --profile PROFILE` を登録する形を表示します。プロファイルを読み、存在と検査 (名前、ファイルの権限、内容) を確かめます。`BRIDGE_OPTIONS` と `-- COMMAND` を加えた場合は、登録するコマンド ラインに、そのままの順で加えます。
- `COMMAND` は最初の `--mcp` までで、その後ろを接続先のオプションとして扱います。接続先のオプションのうち、空白、引用符、`$`、`\`、`,` など英数字と `_ @ % + = : . / -` 以外の文字を含むものが 1 つでもあれば、接続先のオプションをすべて 1 つの `--args-b64` にします (オプションとその値は分けられないためです)。値は `backscratcher args encode` と同じです。
- JSON と TOML の文字列は、それぞれの規則でエスケープします。シェルのコマンドは、空白や特殊な文字を含む語を一重引用符で囲みます (POSIX のシェルは語の中の `'` を `'\''` に、PowerShell は `''` にします)。PowerShell で、引用した最初の語は `&` を前に付けます。
- 書式は、[利用ガイド](user-guide.md) とスキル `backscratcher-connect` の例 (`claude`、`vscode`) に合わせています。`codex`、`copilot`、`agy` の書式は、各エージェントの公開されている設定の形に従ったもので、この文書の例にはありません ([検証済みの範囲](#検証済みの範囲))。

## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 診断、復旧判定 | 検証済 | 自動テスト (WSL、Oracle Linux 8.10、amd64、glibc 2.28、Go 1.27.5) |
| 接続元の監査ログ: 各操作の記録の項目、秘密の値の伏せ字、`--no-log`、`--log-file`、書き込みの失敗での継続、中継するだけの呼び出しを記録しないこと、`session approve` の答えの記録 | 検証済 | 自動テスト (`internal/bridge`、`internal/session`、`internal/audit`)。CI (GitHub Actions の `ubuntu-latest`、`ubuntu-24.04-arm` (arm64 の Linux)、`windows-latest` (Windows Server 2025)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)、Go 1.27.5) |
| チャネルの圧縮: 各レベルの交渉、`--compress off`、接続先の `--no-compress`、`compression` を返さない旧版の接続先と送らない旧版の `bridge`、知らないレベルと共通の方式がない場合、`MCP`・`MCP_PART`・`DATA` の往復、しきい値と縮まないフレーム、`flagCompressed` の不正 (未交渉、対象外の種類、展開後の上限、壊れたペイロード)、回線のバイト数と展開後のバイト数の数え方、標準エラーの行、`session status` の `compression` (再接続の後の合計を含む)、`--compress` の値の検査 | 検証済 | 自動テスト (`internal/channel`、`internal/bridge`、`internal/session`、`cmd/backscratcher`。`backscratcher` の実プロセスどうしの接続を含む)。Linux (WSL2、amd64、Go 1.27.5) |
| 転送結果の省略 (`would-delete` の行 501 件が `truncated: true` と 500 行になり、`deleted` が 501 を数えること) | 検証済 | 自動テスト (`internal/bridge`)。Linux (amd64)、Go 1.27.5 |
| チャネルの圧縮の自動テストの、Windows、macOS、arm64 での実行 | 未検証 | なし |
| チャネルの圧縮の計測 (プロセス内、1 MiB/s の回線と抑えない回線) と、sshd 経由の計測 (1 MiB/s と抑えない回線) | 検証済 | Linux (WSL2、amd64、Intel Xeon Gold 6254、Go 1.27.5)。sshd 経由は Podman の Oracle Linux 10 のコンテナー (OpenSSH 9.9p1) |
| チャネルの圧縮の計測 (Windows、macOS、arm64、実際の WAN) | 未検証 | なし |
| 再接続: 切断からの回復、待ち時間の延び方 (1 秒から 30 秒)、時間切れの終了、再接続の間のエラー、版とツールの一覧の違いでの失敗、remote-dns・プロキシの規則・転送・`env_init` の再適用、ジョブのエラーの文、`--reconnect` なしの振る舞い、`session status` の `reconnecting` | 検証済 | 自動テスト (`internal/bridge`、`internal/session`。プロセス内の接続先で接続を切る)。CI は上と同じ。`ubuntu-latest` は `-race` を含む |
| sshd 経由の再接続 (ssh のプロセスを強制終了し、新しい `ssh` で呼び出しが戻ること、`env_init` の再適用、接続元の監査ログの `reconnect`) | 検証済 | CI (`skills` ジョブの `ssh-e2e.test.sh`)。`ubuntu-latest` (amd64) と `ubuntu-24.04-arm` (arm64) の Docker Engine で動かす Oracle Linux 10 のコンテナーの sshd (OpenSSH 9.9p1) に、ランナーの OpenSSH のクライアントから鍵認証で接続。Linux (WSL、Oracle Linux 8.10、amd64、OpenSSH 8.0p1 のクライアント、Podman) でも実行 |
| 中継する MCP の機能: `prompts/list` と `prompts/get`、`resources/templates/list` とファイルの `resources/read`、`completion/complete`、再接続の間のエラー、接続先への `logging/setLevel` (接続と再接続の後) と、接続元のセッションの水準による絞り込み | 検証済 | 自動テスト (`internal/bridge`。プロセス内の接続先)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5)。`ubuntu-latest` は `-race` を含む |
| 各 MCP クライアント (Claude Code、Codex、Copilot CLI、VS Code、Antigravity) での、`bridge` 経由の Prompts、Resource Templates、Completions、ログの通知の表示と操作 | 未検証 | なし |
| 多要素認証やパスワードの入力が要る経路での再接続 | 未検証 | なし |
| 多段の SSH の実環境での再接続 | 未検証 | なし |
| Windows と macOS の接続元から sshd 経由の再接続 | 未検証 | なし (自動テストはプロセス内の接続先を使う) |
| プロファイルの読み込み (未知のキー、名前の検査、必須の `command`、`bridge` の `--` と `--profile` の拒否、ファイルの権限の検査)、オプションの合成と優先、`-- COMMAND` による上書き、`target` の `--args-b64`、`profile list`・`show`・`dir`、`bridge --profile` と `session start --profile` の誤りの終了コード | 検証済 | 自動テスト (`internal/profile`、`cmd/backscratcher`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5)。ファイルの権限の検査のテストは、Windows では実行しない |
| 実際の `backscratcher --mcp` を接続先にした `bridge --profile` (`command` の起動、`target` のオプションの反映と、`--allow-write` なしの読み取り専用、`bridge` の `--no-transfer` の反映、`-- COMMAND` による置き換え) | 検証済 | 自動テスト (`cmd/backscratcher`、ビルドした `backscratcher` を接続先の代わりに起動する)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| `session start --detach --profile` による実際のセッションの開始 | 未検証 | なし (引数の展開は `bridge` と同じ実装で、誤りの終了コードだけを自動テストで確かめている) |
| Windows でのプロファイルのファイルの権限 (DACL) の検査 | 未検証 | なし (検査に使う `ownerdir.OpenTrusted` は `internal/ownerdir` の自動テストで確かめているが、プロファイルを通しては試験していない) |
| `register` の各 `--agent` の出力 (ゴールデン ファイル)、`--profile`、空白・引用符・`$`・`\` を含む接続先のオプションの `--args-b64`、POSIX のシェルと PowerShell の引用、JSON と TOML のエスケープ、使い方の誤り、スキルの例との一致 (`claude`、`vscode`) | 検証済 | 自動テスト (`cmd/backscratcher`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5)。PowerShell の引用は、文字列の生成だけを確かめる |
| 生成したコマンドや設定を各エージェント (Claude Code、Codex、Copilot CLI、VS Code、Antigravity) に登録して動かすこと | 未検証 | なし |
| PowerShell で `claude mcp add NAME -- ...` の `--` が引数として渡ること | 未検証 | なし |
| `codex`、`copilot`、`agy` の書式が各エージェントの現在の版の設定と一致すること | 未検証 | なし (このリポジトリの文書に例がないため、各エージェントの公開されている設定の形に従った) |

## 制限

- チャネルの圧縮は、フレームごとに独立して圧縮します。同じフレームに秘密と攻撃者の選んだデータが入る場合は、圧縮後の大きさから中身を推測される余地が残ります。回線は SSH で暗号化されます。
- 速い回線では、圧縮の CPU の時間の分だけ応答と転送が遅くなる場合があります ([使い分けの目安](#使い分けの目安))。
- 接続先で動いていたジョブ、`env_init` 以外のセッション環境、再接続の間に送った呼び出しは戻りません。再接続の間の呼び出しは、エージェントが再試行します。
- 再接続は、版とツールの一覧が切断の前と同じ接続先にだけ戻ります。接続先を別のオプションや版で起動し直した場合は、`bridge` を起動し直してください。
- パスワードの入力が要る経路は、`backscratcher ssh-pass` でパスワードを保存していなければ再接続できません ([再接続](#再接続---reconnect))。
- Windows の接続元では、再接続で起動する `ssh` を端末から切り離せません (Unix の `setsid` に当たる処理がありません)。保存したパスワードがない経路で、`ssh` が端末に問い合わせる場合があります。
- Prompts と Resource Templates の一覧は、接続の時点のものです。接続先が一覧の変更を通知しても、`bridge` の一覧は変わりません。
- `bridge` が接続先に設定するログの水準は `info` に固定です。接続元の MCP クライアントが `debug` を設定しても、接続先の `info` より低い通知は届きません。
- 接続元の監査ログは、接続元で処理する操作だけを記録します。接続先で処理される操作は、接続先の操作ログで確かめます。
- 接続元の監査ログは、ユーザーの権限で書き込まれます。エージェント自身による改ざんを防ぐには、外部のログ収集基盤へ転送してください。
- プロファイルの `bridge` は、1 要素が 1 つの引数です。`--keepalive 5s` は 2 要素 (`"--keepalive", "5s"`) に分けて書きます。真偽値のオプション (値を取らないもの) は、プロファイルにあるものをコマンド ラインで取り消せません。
- プロファイルの置き場所の親のディレクトリの権限は検査しません。検査するのはファイルだけです。
- `register` は、設定ファイルを書き換えず、エージェントも起動しません。`bridge` を挟まない登録 (`ssh ... --mcp` の直接の登録) は生成しません。
- `register` は、`COMMAND` に `--mcp` がない場合、すべてを `COMMAND` として扱い、接続先のオプションを `--args-b64` にしません。
- PowerShell の引用は、語を一重引用符で囲む方法です。二重引用符を含む語を外部コマンドへ渡すときの扱いは、Windows PowerShell 5.1 と PowerShell 7 で異なります。接続先のオプションは `--args-b64` にするため、この影響を受けるのは `COMMAND` と `BRIDGE_OPTIONS` に二重引用符を含める場合だけです。
