# backscratcher ツール リファレンス

> [!NOTE]
> この文書が正本です。英訳は [../en/tools.md](../en/tools.md) にあります。内容が一致しない場合は日本語版が優先されます。

`backscratcher` の全ツール共通の仕様、文字コードと改行、ツール一覧、および各ツールの入出力を定義します。  
起動オプション、制限 (方針)、MCP サーバー仕様、操作ログは [リファレンス](reference.md)、接続元で使うサブコマンド (`bridge`、`connect`、`session`、`call`、`tools`) は [クライアント サブコマンド リファレンス](client.md) を参照してください。

## 目次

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
- [一括取得](#一括取得)
- [Windows のレジストリ](#windows-のレジストリ)
- [検証済みの範囲](#検証済みの範囲)
- [制限](#制限)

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

### パスの検査

接続先の `backscratcher` は、起動オプション `--allow-path` または `--allow-read-path` を指定した場合、ツールの引数のパスが許可したディレクトリの配下にあるかを、操作の前に検査します。許可されていないパスでは、操作せずにエラーを返します。  
各ツールの説明にある「読み取りとして検査」と「書き込みとして検査」は、この検査で使う規則を表します。

- **読み取りとして検査**: `--allow-path` または `--allow-read-path` の配下を許可します。
- **書き込みとして検査**: `--allow-path` の配下だけを許可します。

どちらも、シンボリック リンク (Windows ではジャンクションを含む) を解決したパスで判定します。

ただし、項目そのものを作成、置き換え、改名、削除する操作では、書き込みの検査で項目のリンクをたどりません。項目を置くディレクトリ (リンクを解決したパス) と項目の名前で許可を判定し、項目がリンクの場合も、リンク先は判定に使いません。  
この規則の対象は、`fs_move` の `source` と `destination`、`fs_copy` の `destination`、`fs_symlink` と `fs_remove` の `path`、`net_request_http` の `save_to` です。

検査の対象になる引数の一覧と規則の詳細は、[ファイルの場所](reference.md#ファイルの場所---allow-path--allow-read-path) を参照してください。

### 対象の照合

`--confirm` で確認を求めるツールのうち、書き込み先または項目そのものを操作するパスを含むものは、確認を求めた時点の対象の状態を記録し、その状態に承認を結び付けます。対象は次のとおりです。

- 書き込み先: `fs_write`、`fs_edit`、`fs_mkdir`、`fs_chmod` の `path`
- 項目: `fs_move` の `source` と `destination`、`fs_copy` の `destination`、`fs_symlink` と `fs_remove` の `path`、`net_request_http` の `save_to`

`fs_copy` の `source` は読み取りであり、この照合の対象ではありません。

尋ねるときは、シンボリック リンクをたどらずに各パスの状態を取得します。  
記録する項目は次のとおりです。

- すべての対象: 有無、種類 (通常ファイル、ディレクトリ、シンボリック リンク、その他)、同一性 (Unix はデバイスと inode、Windows はボリューム シリアル番号とファイル インデックス)
- 通常ファイルとシンボリック リンク: 上記に加え、サイズと更新時刻 (ディレクトリは中の項目が変わると更新時刻が変わるため記録しない)
- シンボリック リンク: 上記に加え、参照先の文字列

この状態は、起動ごとの秘密鍵で署名する承認状態に含めます。  
確認の文言 (`allow NAME with ARGS?`) は変わりません。

承認を付けた再送では、パスの検査のあと、同じ方法で状態を取り直します。  
1 項目でも違えば実行せず、`the target <パス> changed while waiting for confirmation; call again to confirm the current target` を返します (`<パス>` は引数のパスです)。  
その確認のトークンは使用済みになります。

確認の有無にかかわらず、パスの検査のあと、操作の直前に、対象が検査したときと同じかを確かめます。違えば操作せず、`the target <パス> changed after it was checked; nothing was changed` を返します。

- `fs_write` と `fs_edit` の通常の書き込みは、Unix では解決したパスを `O_NOFOLLOW` で開き、開いたファイルの同一性を検査した同一性と照合します。Windows では開いたハンドルの同一性を照合します。書き込みのパスはシンボリック リンクをたどるため、照合する同一性はリンク先のファイルです。
- `fs_write` と `fs_edit` の置き換え (`atomic: true`) は、一時ファイルを作ったあと、置き換える直前に置き換え先の同一性を照合します。
- `net_request_http` の `save_to` は、最後のシンボリック リンクをたどらずに開き、開いた対象の同一性を照合してから名前を変えます。
- `fs_mkdir`、`fs_move`、`fs_chmod`、`fs_symlink`、`fs_remove`、`fs_copy` のコピー先は、操作の直前に同一性と種類を照合します。照合する対象は、`fs_mkdir` と `fs_chmod` ではシンボリック リンクをたどった先、`fs_move`、`fs_symlink`、`fs_remove` と `fs_copy` のコピー先では、リンクをたどらない項目そのものです。

### 出力の上限

すべてのツールに出力サイズまたは件数の上限を設けています。  
バイト上限の既定値は 64 KiB (`--max-output` で変更可能) です。  
`truncated` と、名前が `_truncated` で終わる項目は、結果が上限で省略されていることを示します。続きの取得方法はツールごとに次の表のとおりです。

Table: 出力の上限

| ツール | 上限の単位 | 上限超過時の動作 |
|---|---|---|
| `exec_run`、`exec_sudo` | 標準出力・標準エラーの各ストリーム | 先頭と末尾を半分ずつ残して省略マーカーを挿入し、`stdout_truncated` 等を `true` にする |
| `job_read` | 1 回の読み取りバイト数 | `next_offset` から継続読み取り可能 |
| `fs_read` | 1 回の読み取りバイト数・行数 | 上限までを返し、続きの位置 `next_offset` (バイト範囲) または `next_line` (行範囲) を返す。続きがあるかは `eof` で判断する。`truncated: true` は、指定した範囲を出力の上限で返しきれない場合だけ。`tail_lines` は古い行を除いて `truncated: true` にし、続きの位置は返さない ([`fs_read`](#fs_read)) |
| `proc_list` | `max_processes` (既定 500) 件と出力全体 | その件数または出力の上限で打ち切り、`truncated: true`、続きの位置 `next_offset`、`total` (絞り込み後の総数) を返す |
| `svc_list` | 2000 件と出力全体 | その件数または出力の上限で打ち切り、`truncated: true` と `next_offset` を返す |
| `fs_diff` | 差分のバイト数 (`max_bytes`、既定と上限は出力の上限。超えるとエラー) | ハンクの境界 (最初のハンクだけで上限を超える場合は、行の境界) で打ち切り、`truncated: true` を返す |
| `archive_read` | 出力全体と展開バイト数 (`max_decompressed_bytes`、既定 32 MiB。引数に指定できるのは 64 MiB までで、超える値はエラー) | `truncated: true` と続きの行 `next_line_start` を返す。展開バイト数の上限で止まった場合は `warning` も返し、続きを読むには `max_decompressed_bytes` を増やす (`tail_lines` 指定時はエラー) |
| `net_request_http` | レスポンス本文 | 先頭のみを返し `response_body_truncated: true` にする (`save_to` 使用時は上限なし) |
| `net_exchange` | 受信データ | 上限到達時点で受信を打ち切り `truncated: true` にする |
| `log_query` | 出力全体 | 古いログ項目から除外し `truncated: true` にする。返した項目があれば `next_cursor` も返し、`cursor` に渡すと、除外した項目から続きを読める |
| `container_logs` | 出力全体 | 古い行から除外し `truncated: true` にする。エンジンの応答が 64 MiB を超えるとエラー |
| `container_list`、`sched_list` | 出力全体 | 上限に収まる件までを返し `truncated: true` にする。続きを読む引数はないため、`filter` (`sched_list` は `source` も) で絞る |
| `data_query`、`sqlite_query` | `max_results`、`max_rows` の件数と出力全体 | 上限に収まる件までを返し `truncated: true` にする。続きを読む引数はないため、式や SQL で絞る |
| `fs_list`、`search_*`、`fs_manifest`、`reg_read`、`archive_list`、`log_read_file`、`net_list_listeners`、`net_list_interfaces`、`net_list_connections`、`net_get_config` (`routes`)、`disk_list`、`job_list` | 出力全体と、引数で指定した最大件数 (`reg_read`、`net_list_listeners`、`net_list_interfaces`、`disk_list`、`job_list` には件数の引数がなく、出力全体だけ) | 上限に収まる件までを返し、`truncated: true` と続きの位置 `next_offset` を返す。`offset` に `next_offset` を渡すと続きを読める |

- **上限の判定**: 一覧と検索のツール (`fs_list`、`search_grep`、`search_find`、`fs_manifest`、`reg_read`、`proc_list`、`svc_list`、`net_list_listeners`、`net_list_interfaces`、`net_list_connections`、`net_get_config`、`disk_list`、`job_list`、`archive_list`、`log_read_file`) は、結果の各件を JSON にしたときのサイズを積算し、`--max-output` を超える件の手前で止めます。1 件で上限を超える場合も、最初の 1 件は返します。
- **続きの取得**: `offset` を渡す呼び出しは走査を最初からやり直すため、対象が変わらない限り同じ順序で続きを返します。`search_grep` は `next_cursor` も返し、`cursor` に渡すと、返し終えたファイルを読み直さずに続きを返します。`proc_inspect` は `open_fds` を `max_fds` と `offset` で同様に分割し、続きがあれば `fds_truncated: true` と `next_offset` を返します。返った件数が要求より小さいことだけでは、最後まで読んだことにはなりません。続きがあるかは `truncated` と `next_offset` で判断します。
- **引数の範囲**: 上限を超える値と負の値は、上限まで下げずに入力エラーにします ([引数の範囲](#引数の範囲))。
- **`help_get`**: `help_get` のトピックには出力の上限を適用しません。全体を読むときは、`overview` のトピックの一覧から個別のトピックを読みます。
- **例外**: `bridge` が `transfer_pull` のために呼び出す `fs_manifest` には、出力の上限と `max_files` の上限を適用しません。

省略マーカーの形式は次のとおりです。

```text

... [backscratcher: 123456 bytes omitted] ...

```

#### 引数の範囲

数値の引数が範囲の外にある場合は、何も実行せずに入力エラーを返します。

- **上限を超える値**: 上限まで下げずにエラーにします。エラーの文には、引数の名前、上限、指定した値を入れます (例: `max_entries must be at most 10000: 20000`)。上限をサーバーの設定で決める引数は、設定の名前も入れます (例: `timeout_sec must be at most 1800 (--max-timeout): 3600`、`max_bytes must be at most 65536 (--max-output): 100000`)。
- **負の値**: エラーの文に、引数の名前と指定した値を入れます (例: `max_lines must not be negative: -1`)。負の値に意味があるのは `fs_read` と `job_read` の `offset` だけで、末尾からの位置を表します。
- **`0`**: 省略と同じで、既定値を使います。ただし、`fs_du` の `depth`、`fs_diff` の `context_lines`、`fs_write` の `offset` では、省略と区別して `0` をそのまま使います。
- **`sample_ms`**: 範囲の外の値には、上の形ではなく、専用のエラーの文を返します ([計測の引数 sample_ms](#計測の引数-sample_ms))。

同じ引数名でも、上限がツールで違うものがあります。  
各引数の上限は、各ツールの引数の表と、`help_get` の各トピックにあります。入力スキーマには、上限の記載がない引数もあります。

Table: 件数の引数の上限

| 引数 | ツール | 上限 |
|---|---|---|
| `max_entries` | `fs_list`、`archive_list` | 10000 |
| | `net_list_connections` | 5000 |
| | `log_query` | 2000 |
| `max_results` | `search_find`、`data_query` | 10000 |
| `max_matches` | `search_grep`、`log_read_file` | 2000 |
| `max_files` | `fs_manifest` | 20000 |
| `max_routes` | `net_get_config` | 2000 |

### 文字コード

ツールの入出力テキストは常に UTF-8 です。接続先のコマンド出力やファイルが UTF-8 以外の場合は、`backscratcher` が UTF-8 と相互変換します ([文字コードと改行](#文字コードと改行) を参照)。

### ツールの注釈

各ツールにはエージェント側の承認制御の目安として MCP ツール注釈を付与しています。

Table: ツールの注釈

| 注釈 | 対象ツール |
|---|---|
| `readOnlyHint: true` | `help_get`、`job_read`、`job_list`、`fs_list`、`fs_stat`、`fs_du`、`data_query`、`sqlite_query`、`fs_read`、`search_grep`、`search_find`、`fs_manifest`、`sys_get_info`、`proc_list`、`net_check`、`net_list_listeners`、`net_list_interfaces`、`svc_list`、`svc_status`、`log_query`、`disk_list`、`reg_read`、`fs_diff`、`archive_list`、`archive_read`、`log_read_file`、`net_list_connections`、`net_get_config`、`proc_inspect`、`container_list`、`container_logs`、`sched_list`、`batch_call` |
| `destructiveHint: false`、`idempotentHint: true` | `fs_mkdir`、`env_clear` |
| `destructiveHint: true` | `exec_run`、`job_start`、`job_write`、`job_stop`、`env_init`、`fs_edit`、`fs_write`、`fs_chmod`、`fs_move`、`fs_copy`、`fs_symlink`、`fs_remove`、`exec_sudo`、`net_request_http`、`net_exchange`、`proc_kill`、`svc_control`、`reg_write`、`reg_delete` |

外部ネットワークへ作用しうる `net_request_http`、`net_exchange`、`net_check` のみ `openWorldHint: true`、それ以外は `false` です。

## 文字コードと改行

MCP 通信は常に UTF-8 で行い、接続先の文字コード (Shift_JIS、EUC-JP、UTF-16 など) や改行コードとの差異は `backscratcher` が接続先側で吸収します。

引数と出力の名前は、次の規則にそろえています。

- 文字コード (Shift_JIS など): `charset` または `<対象>_charset` (`output_charset`、`stdout_charset` など)
- 値のバイト列の文字列での表し方 (`text`、`base64`、出力では `auto`): `<対象のフィールド>_encoding` (`content_encoding`、`body_encoding`、`response_body_encoding` など)

`<対象のフィールド>_encoding` に文字コードの名前を渡すと、文字コードの引数を案内するエラーになります。

### 接続先の既定の文字コード

自動判定 (`auto`) および `system` 指定では、用途に応じて次の 2 種類の既定文字コードを使用します。

Table: 接続先の既定の文字コード

| 種類 | 用途 | Windows | Linux |
|---|---|---|---|
| コンソール | コマンド出力と標準入力 | OEM コード ページ (`GetOEMCP`) | ロケールの文字コード |
| ファイル | テキスト ファイルの読み書き・検索 | ANSI コード ページ (`GetACP`) | ロケールの文字コード |

日本語 Windows では両方とも Shift_JIS (CP932) です (Windows の「ワールド ワイド言語サポートで Unicode UTF-8 を使用」が有効な場合は UTF-8)。  
Linux では環境変数 `LC_ALL`、`LC_CTYPE`、`LANG` の優先順で最初に設定されている値から `.` 以降の文字コード名を取得します (例: `ja_JP.eucJP` は EUC-JP。文字コード部がない `C`・`POSIX` や未設定時は UTF-8)。  
実際の値は [`sys_get_info`](#sys_get_info) の `console_charset` と `file_charset` で確認できます。

### 文字コードの指定

文字コード指定引数 (`output_charset`、`stdin_charset`、`charset`) には次の値を指定できます。

Table: 文字コードの指定

| 値 | 意味 |
|---|---|
| `auto` | 自動判定 (読み取り系引数のみ指定可能、省略時の既定値) |
| `utf-8` | UTF-8 (無変換) |
| `system` | 接続先の既定文字コード |
| エンコーディング名 | `shift_jis`、`euc-jp`、`iso-2022-jp`、`utf-16le`、`utf-16be`、`gbk`、`gb18030`、`big5`、`euc-kr`、`windows-1252` など |
| コード ページ番号 | `cp932`、`932`、`cp437`、`cp65001` など |

大文字・小文字は区別しません。  
[WHATWG Encoding Standard](https://encoding.spec.whatwg.org/#names-and-labels) の名称・別名 (`sjis`、`windows-31j`、`latin1` など) に加え、`eucjp`、`ujis` 等の慣用名に対応します (`shift_jis` は Windows-31J / CP932 として扱います)。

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
`fs_write` の `newline` は `keep`、`lf`、`crlf`、`cr`、`mixed` を受け付けます。`mixed` は `keep` と同じで、変換しません。`lf`、`crlf`、`cr` は、CRLF、LF、単独の CR のどれも指定した改行コードに変換します。`fs_read` が返した `charset` と `bom` を `fs_write` に渡し、`newline` を省略すると、元のファイルの改行コードを保ったまま書き換えられます。

### 変換の対象

Table: 文字コードの変換の対象

| ツール | 引数 | 既定値 |
|---|---|---|
| `exec_run`、`job_start`、`exec_sudo` | `output_charset` (標準出力・標準エラー) | `auto` (コンソール) |
| | `stdin_charset` (標準入力) | `utf-8`。Windows で `shell` (省略時は既定のシェル) が `powershell` または `pwsh` のとき、端末から直接起動したときと UTF-8 コンソールの用意に失敗したときは `system`。`argv` と `pty` の既定は `utf-8` ([シェル](development.md#シェル)) |
| `job_write` | (`job_start` の `stdin_charset` を継承) | `job_start` と同じ |
| `proc_list` | なし | `auto` (コンソール) |
| `fs_read` (`text`) | `charset` | `auto` (ファイル) |
| `fs_edit` | `charset` | `auto` (ファイル。読み取り時の文字コード・BOM・改行で書き戻す) |
| `fs_write` (`text`) | `charset`、`newline`、`bom` | `utf-8`、`keep` (無変換)、`false` (BOM なし) |
| `search_grep` | `charset` | `auto` (ファイル) |

`base64` モードでの読み書き時は、文字コードも改行コードも変換しません。

## 公開状態とページの続き

`sys_get_info.capabilities` の各ツールの `available` は接続先での公開状態です。`conditional` は読み取り専用 (`read_only`)、パス (`path`)、コマンド (`command`)、宛先 (`host`)、利用者確認 (`confirm`) のうち適用される条件を示します。`host` は、`--allow-host` で制限されるコンテナー エンジンへの接続 (`container_list`、`container_logs`) にも付きます。`path` は、Linux の `sched_list` が読む cron ファイルにも付きます。非公開または条件なしでは省略します。項目がない旧版では未確認です。個々の引数での許可や bridge のツールは保証しません。`help_get` の `overview` と `limits` で `batch_call` の `triage` の各操作の可否を実行前に確認できます。

一覧の `page_limit_reason` は次の項目が入らなかった理由です。件数は `items`、出力量は `bytes` で、同時なら件数を優先します。先頭の 1 件は大きくても返します。独立した一覧には `fds_page_limit_reason`、`hosts_page_limit_reason` などを使います。

`search_find` と `fs_manifest` は `next_cursor` を同じ接続先プロセスと同じ条件で `cursor` に渡すか、`next_offset` を `offset` に渡して続けます。ページ件数は変更できます。`cursor` と 0 以外の `offset` は併用できません。パス順は親を先にしたディレクトリ走査順です。マニフェストは種類別配列を通して位置を数え、`include` 指定時は通常ファイルだけを扱います。`cursor_warning=position_changed` は前の境界の消失、種類や順序の変化を検出したことを表します。走査中の変更によって重複や欠落が生じる場合があります。

`search_find` の `mtime` は走査順の先頭 10 万候補を更新日時の降順、同時刻なら走査順に並べます。10 万件を超えた候補を除外すると `candidates_truncated=true` になり、全体の最新順は保証できません。`truncated=true` でも `next_cursor` と `next_offset` がどちらもなければ、それ以上のページはありません。`details` の有無で 1 ページの件数が変わる場合があります。

## ツール一覧

Table: ツール一覧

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
| | [`fs_du`](#fs_du) | ディレクトリ ツリーの容量を集計する |
| | [`data_query`](#data_query) | 構造化データのファイルを jq の式で照会する |
| | [`sqlite_query`](#sqlite_query) | SQLite のデータベースを読み取り専用で照会する |
| | [`fs_read`](#fs_read) | ファイルを読み取る |
| | [`fs_edit`](#fs_edit) | ファイル内の文字列を置換する |
| | [`fs_write`](#fs_write) | ファイルへ書き込む |
| | [`fs_mkdir`](#fs_mkdir) | ディレクトリを作成する |
| | [`fs_move`](#fs_move) | ファイルやディレクトリを移動・リネームする |
| | [`fs_copy`](#fs_copy) | ファイルやディレクトリをコピーする |
| | [`fs_symlink`](#fs_symlink) | シンボリック リンクを作成する |
| | [`fs_remove`](#fs_remove) | ファイルやディレクトリを削除する |
| | [`fs_chmod`](#fs_chmod) | 既存のファイルやディレクトリのモードを変える (Windows 以外) |
| | [`archive_list`](#archive_list) | 圧縮した tar を含むアーカイブ内の項目を、展開せずに一覧する |
| | [`archive_read`](#archive_read) | アーカイブ内のファイルを、展開せずに読み取る・検索する |
| 検索 | [`search_grep`](#search_grep) | ファイル内容を正規表現または文字列で検索する |
| | [`search_find`](#search_find) | ファイル名・パスを glob で検索する |
| 差分の確認 | [`fs_manifest`](#fs_manifest) | ファイルの SHA-256 ハッシュ、ディレクトリ、シンボリック リンクの一覧を取得する |
| | [`fs_diff`](#fs_diff) | 2 つのテキスト ファイルの unified diff を返す |
| 特権実行 | [`exec_sudo`](#exec_sudo) | `sudo` でコマンドを実行する (Linux のみ) |
| 環境情報 | [`sys_get_info`](#sys_get_info) | 接続先の環境情報、CPU 使用率の内訳、cgroup の情報、公開ツール グループ、適用中の制限を取得する |
| ネットワーク | [`net_request_http`](#net_request_http) | 接続先から HTTP / HTTPS リクエストを送信する |
| | [`net_exchange`](#net_exchange) | 接続先から TCP / TLS / Unix ソケットで送受信する |
| | [`net_check`](#net_check) | 名前解決、TCP 接続、TLS 証明書を並行検査する |
| | [`net_list_listeners`](#net_list_listeners) | 待ち受け中のポートと所有プロセスを一覧する |
| | [`net_list_interfaces`](#net_list_interfaces) | ネットワーク インターフェイスを一覧する |
| | [`net_list_connections`](#net_list_connections) | TCP・UDP の接続を状態別の件数と合わせて一覧する |
| | [`net_get_config`](#net_get_config) | ルーティング テーブル、DNS 設定、hosts を取得する |
| 管理 | [`proc_list`](#proc_list) | プロセス一覧を取得する |
| | [`proc_inspect`](#proc_inspect) | 1 つのプロセスの詳細 (メモリ、CPU 時間と使用率、cgroup、開いているファイル記述子) を返す |
| | [`proc_kill`](#proc_kill) | プロセスへシグナルを送るか終了させる |
| | [`svc_list`](#svc_list) | サービス一覧を取得する |
| | [`svc_status`](#svc_status) | 1 つのサービスの状態と詳細を返す |
| | [`svc_control`](#svc_control) | サービスの起動・停止・再起動などを行う |
| | [`log_query`](#log_query) | システム ログ (journald / イベント ログ) を検索・取得する |
| | [`log_read_file`](#log_read_file) | ログ ファイル (平文と圧縮) を末尾指定や正規表現で読み、時刻でまとめる・絞り込む |
| | [`disk_list`](#disk_list) | ディスク使用量とデバイスごとの I/O 統計を取得する |
| | [`container_list`](#container_list) | Docker・Podman のコンテナーを一覧する |
| | [`container_logs`](#container_logs) | コンテナーのログを末尾指定や正規表現で読む |
| | [`sched_list`](#sched_list) | cron、systemd のタイマー、タスク スケジューラーの定期ジョブを一覧する |
| 一括取得 | [`batch_call`](#batch_call) | 読み取り専用のツールをまとめて実行する。`triage` でホストの初動の調査 |
| Windows のレジストリ | [`reg_read`](#reg_read) | レジストリ キー・値を読み取る (Windows のみ) |
| | [`reg_write`](#reg_write) | レジストリ キー・値を書き込む (Windows のみ) |
| | [`reg_delete`](#reg_delete) | レジストリ キー・値を削除する (Windows のみ) |
| 接続元との転送 | [`transfer_push`](client.md#transfer_push) | 接続元から接続先へファイルを転送する (`bridge` 経由時のみ) |
| | [`transfer_pull`](client.md#transfer_pull) | 接続先から接続元へファイルを転送する (`bridge` 経由時のみ) |
| クライアント経由プロキシ | [`proxy_status`](client-proxy.md#proxy_status-bridge) | クライアント経由 HTTP プロキシの状態と接続履歴を返す (`bridge` で `--proxy` 指定時のみ) |
| | [`proxy_rules_update`](client-proxy.md#proxy_rules_update-bridge) | クライアント経由 HTTP プロキシの許可・拒否ルールを更新する (`bridge` で `--proxy --proxy-allow-rule-updates` 指定時のみ) |
| remote-dns | [`dns_status`](remote-dns.md#dns_status-bridge) | remote-dns の状態と問い合わせ結果の履歴を返す (`bridge` で `--remote-dns` 指定時のみ) |
| ポート転送 | [`forward_status`](port-forward.md#ツール-bridge) | 転送の一覧と接続結果の履歴を返す (`bridge` で転送の指定がある場合のみ) |
| | [`forward_open`](port-forward.md#ツール-bridge) | ポート転送を作成する (`bridge` で許可規則がある場合のみ) |
| | [`forward_close`](port-forward.md#ツール-bridge) | `forward_open` で作成した転送を閉じる (`bridge` で許可規則がある場合のみ) |

全 OS を合わせて接続先のツールは 54 個、`bridge` のツールは 8 個で、合計 62 個です。公開するツールは OS と起動オプションによって異なります。

[`--tools`](reference.md#ツールの選択---tools) および [`--allow-write`](reference.md#読み取り専用-既定) の有無 (既定は読み取り専用) に応じて公開されたツールのみが一覧に含まれます。以降の表で「必須」列が空欄の引数は省略可能です。

## 使い方の案内

### help_get

エージェント向けの使い方を Markdown テキストで返します。

Table: help の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `topic` | string | | トピック名。省略時は `overview`。`all` は受け付けず入力エラーにする |

Table: help の topic

| topic | 内容 |
|---|---|
| `overview` | 仕組み、ツール早見表、推奨手順 (先頭に接続先サマリーを付与) |
| `files` | `fs_read`、`fs_write`、`fs_chmod`、ファイル操作ツール、`fs_manifest` |
| `edit` | `fs_edit` の使い方と置換規則 |
| `search` | glob 構文、`search_grep` の出力モード、`search_find` |
| `commands` | `exec_run`、`exec_sudo`、`env_init`、`env_clear`、ツールの使い分け |
| `jobs` | バックグラウンド ジョブ、待機条件 (`until`、`idle_ms`)、入力送信、疑似端末、シグナル |
| `network` | `net_*` ツール、クライアント経由 HTTP プロキシ、remote-dns、ポート転送 |
| `admin` | プロセス、サービス、システム ログ、ディスク、レジストリ操作 |
| `transfer` | `transfer_push`、`transfer_pull`、および `bridge` なしでの分割転送 |
| `encoding` | 文字コードと改行コードの扱い |
| `windows` | Windows 接続先での注意点、MSVC Build Tools の環境設定 |
| `policy` | 制限オプションとエージェント動作への影響、`env_init` と `PATH` の注意点 |
| `limits` | 出力上限、タイムアウト、エラー処理、操作ログ (先頭に接続先サマリーを付与) |

接続先サマリーには、ホスト名、OS・アーキテクチャー、ユーザー、作業ディレクトリ、既定シェル、既定文字コード、出力上限、タイムアウト、公開ツール グループ表、および適用中の制限表が含まれます。未知の `topic` を指定した場合は有効なトピック一覧を添えてエラーを返します。  
各トピックは MCP リソース `backscratcher://help/<topic>` としても読み取れます。

## コマンド実行

### exec_run

コマンドを実行し、終了を待って結果を返します。シェル コマンド ラインを渡す `command` と、シェルを介さず直接起動する `argv` のいずれか一方を指定します。

Table: exec_run の引数 (※ `command` と `argv` のいずれか一方が必須)

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `command` | string | ※ | シェルに渡すコマンド ライン |
| `argv` | string[] | ※ | シェルを介さず起動するプログラムと引数 (先頭要素がプログラム) |
| `shell` | string | | `command` を解釈するシェル。省略時は OS 既定シェル ([シェル](development.md#シェル) を参照) |
| `cwd` | string | | 作業ディレクトリ。省略時は `backscratcher` の作業ディレクトリ |
| `env` | object | | 追加・上書きする環境変数 (キーと値のマップ) |
| `stdin` | string | | 標準入力へ渡すテキスト (書き込み後にクローズ。省略時は空入力) |
| `timeout_sec` | integer | | タイムアウト秒数。省略時は `--timeout`、上限は `--max-timeout` (超えるとエラー) |
| `output_charset` | string | | 標準出力・標準エラーの文字コード。省略時は `auto` ([文字コードの指定](#文字コードの指定)) |
| `stdin_charset` | string | | `stdin` の変換先文字コード (省略時は `utf-8`。例外は表の下を参照)。`auto` は指定不可 |

Windows の PowerShell では、`stdin_charset` を次のように扱います ([シェル](development.md#シェル))。

- `shell` が `powershell` または `pwsh` の場合 (`shell` を省略し、既定のシェルがこれらの場合を含む) は、`backscratcher` を端末から直接起動したときと、UTF-8 コンソールの用意に失敗したときに、省略時の既定が `system` になります。
- `argv` の先頭が PowerShell の場合と、`pty` を指定した場合は、省略時の既定は `utf-8` です。
- `utf-8` 以外を明示した場合は、`stdin` をその文字コードに変換して渡し、PowerShell は自身のコンソールで読み取ります。

呼び出しごとに新しいプロセスを起動するため、前回の `cd` や環境変数変更は引き継がれません (`cwd` と `env` で指定してください)。環境を後の実行へ引き継ぐ必要があるセットアップ スクリプト (`vcvars64.bat` や `env.sh` など) には、`env_init` を使います。

Table: exec_run の出力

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
| `cancelled` | boolean | MCP クライアントのキャンセル要求により強制終了した場合に `true` |
| `left_running` | boolean | 強制終了しようとしたコマンドが終わらず、接続先に残っている可能性がある場合に `true` (`exec_sudo` と、`sudo` を指定した管理ツールで起こりうる) |
| `pid` | integer | `left_running` の場合に、残っている可能性があるプロセスの ID |
| `duration_ms` | integer | 実行時間 (ミリ秒) |

タイムアウト時は子孫プロセスを含めて強制終了し、それまでの出力と `timed_out: true` を返します。  
リクエストに `progressToken` がある場合は、1 秒ごとに `notifications/progress` (経過秒数、出力バイト数、最終行) を送ります。  
最終行は、結果と同じく `output_charset` に従って UTF-8 に変換した文字列で、`--redact` と `--redact-pattern` による伏せ字を適用します (`exec_sudo` の `password` も伏せます)。  
`notifications/cancelled` 受信時は即座にプロセス ツリーを強制終了します。

実行中の `exec_run` と `exec_sudo` が `--max-exec` (既定 `16`。`0` は無制限) に達していると、プロセスを起動せず、待たずにエラーを返します。  
調査ツールが内部で起動する固定コマンドは数えません。  
実行中のジョブがあるときは、エラーの文に、[`job_start`](#job_start) の上限と同じ形の一覧と `job_stop` の案内を続けます。

```text
too many running commands (16/16, --max-exec); wait for one to finish, or stop a background job with job_stop: job-0123456789abcdef0123456789abcdef-3 (make test)
```

括弧内の 2 つの数は、実行中の件数と `--max-exec` の値です。  
実行中のジョブがないときは、一覧と `job_stop` の案内を省きます。

```text
too many running commands (16/16, --max-exec); wait for one to finish
```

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

### セッション環境

セットアップ スクリプトが設定する環境変数を後続の実行へ引き継ぐには `env_init` を使います。  
引数は `command` (必須)、`shell`、`cwd`、`timeout_sec` (省略時は `--timeout`、上限は `--max-timeout`。超えるとエラー)、`output_charset` です。  
セットアップの成功時は `applied` と追加・変更・削除された変数名を返し、失敗時は `applied: false`、`reason`、終了コード、出力を返します。環境変数の値は返しません。

```json
{"shell":"bash","command":". ./env.sh","cwd":"/srv/app","timeout_sec":120}
```

`env_init` は成功時に前のセッション環境を置き換え、失敗時は前の状態を保ちます。  
セッション環境は `exec_run` と `job_start` (疑似端末を含む) に適用し、`env_clear` または接続終了まで同じ接続内で共有します。`exec_sudo`、管理ツール、`env_init` 自身には適用しません。  
エージェントは、初期化コマンドを実行する前に、使用するスクリプトを利用者へ確認してください。パスを推測しないでください。  
既存の状態は `sys_get_info` の `session_env` で確認できます。詳細は [セッション環境](session-env.md) を参照してください。

`env_clear` は引数なしで、`cleared` と消去した変数数 `variables` を返します。すでに空の場合も成功し、`cleared: false` になります。

Table: env_init の主な出力

| `env_init` の出力 | 型 | 内容 |
|---|---|---|
| `applied` | boolean | 新しい環境を適用したか |
| `reason` | string | 失敗理由。失敗時に返す |
| `message` | string | 次の対応、または変更がなかった場合の補足 |
| `added`、`changed`、`removed` | string[] | 適用時の変数名。値は含まず、空配列も返す |
| `exit_code`、`stdout`、`stderr` | integer、string、string | 初期化コマンドの結果 |

Table: env_init の失敗理由

| reason | 内容 |
|---|---|
| `exit_code` | コマンドまたは後処理が失敗。出力を確認して修正する |
| `timed_out` | タイムアウト。`timeout_sec` を増やすかコマンドを簡素化する |
| `cancelled` | 呼び出しが中断された |
| `capture_failed` | 終了コード 0 だが環境を取得できなかった |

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
    ended --> [*] : 終了済みジョブが<br/>50 件を超過 (終了の古い順)、または<br/>backscratcher 終了
```

Figure: ジョブの状態遷移

- ジョブ ID は接続先のジョブ管理開始時に生成する 128 ビットの乱数 (16 進数 32 桁) と連番を含みます。`job_start` が返した `id` 全体を使います。再接続後は `job_list` で確認します。旧形式の ID は使えません。連番を切り出すスクリプトを修正し、接続先も更新してください。
- 入出力方式はパイプ接続 (既定) と疑似端末接続 (`pty: true`) の 2 種類です。
- 標準出力と標準エラーは単一ストリームに統合し、UTF-8 変換後に保持します (`offset` や `output_bytes` は変換後 UTF-8 のバイト数です)。
- 出力リング バッファーは直近の少なくとも `--max-output` の 4 倍 (既定 256 KiB) を保持し、それを超えた古い出力から破棄します。
- 終了済みジョブは、終了の新しい順に最大 50 件まで保持します。ジョブが終了した時点で、超過分を終了の古いものから破棄します。実行中のジョブは破棄しません。破棄したジョブの ID を指定したツールは、`not found` のエラーを返します。
- `backscratcher` プロセス終了時 (SSH 切断時) には実行中の全ジョブが停止します。

### job_start

コマンドをバックグラウンドで起動し、ジョブ状態を即座に返します。引数は [`exec_run`](#exec_run) の引数に次の項目を追加したものです (`timeout_sec` は、省略時と `0` が無制限、指定した値の上限は `--max-timeout` で、超えるとエラーです)。

実行中のジョブが `--max-jobs` (既定 `32`。`0` は無制限) に達していると、プロセスを起動せず、待たずにエラーを返します。  
疑似端末のジョブを含み、終了済みジョブは数えません。

```text
too many running jobs (32/32, --max-jobs); stop one with job_stop: job-0123456789abcdef0123456789abcdef-3 (make test), job-0123456789abcdef0123456789abcdef-7 (tail -f /var/log/syslog)
```

括弧内の 2 つの数は、実行中の件数と `--max-jobs` の値です。  
実行中のジョブは開始順に `ジョブ ID (コマンド)` で並び、コマンドが 60 文字を超えるときは 60 文字で切って末尾に `...` を付けます。10 件を超える分は、一覧のあとに `, and N more (see job_list)` と付けます。

Table: job_start に固有の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `stdin_open` | boolean | | 標準入力を開いたままにし、[`job_write`](#job_write) で後から送信できるようにする (`stdin` 指定時は初期入力として送信) |
| `pty` | boolean | | 疑似端末を割り当てて起動する |
| `cols` | integer | | `pty` の端末列数 (省略時は `120`、上限は `1024`。超えるとエラー) |
| `rows` | integer | | `pty` の端末行数 (省略時は `40`、上限は `1024`。超えるとエラー) |

#### 疑似端末 (pty)

`pty: true` を指定すると、疑似端末を割り当ててコマンドを起動します。端末を要求するプログラム (`sudo`、`ssh`、REPL、`top`、パイプ接続時に出力をバッファリングするプログラムなど) に使用します。

Table: 疑似端末

| 項目 | Linux | Windows |
|---|---|---|
| 実装 | pty (新規セッションを作成し制御端末に設定) | ConPTY (Windows 10 1809 / Windows Server 2019 以降) |
| 環境変数 | `TERM` 未設定時に `xterm-256color` を設定 | 変更なし |
| PowerShell | | `-NonInteractive` を付けずに起動 (`Read-Host` 等が利用可能) |

- 標準出力・標準エラーは端末出力として統合され、入力は常に開いた状態で起動します。
- コマンド終了後も子孫プロセスが端末を開いている場合は、最大 3 秒待ってから端末を閉じます。
- 出力は仮想端末エミュレーター (`charm.land/cvt`) にも入力され、`job_read` の `screen: true` で現在の画面状態を取得できます。カーソル位置照会などの端末クエリにも仮想端末が応答します。

出力スキーマは [ジョブの状態](#ジョブの状態) です。

### job_read

ジョブの出力を指定オフセットから読み取り、現在のジョブ状態とともに返します。

Table: job_read の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `id` | string | ○ | ジョブ ID |
| `offset` | integer | | 読み取り開始位置 (開始からの累積バイト数。継続時は前回の `next_offset`、負値は末尾からのバイト数を指定) |
| `max_bytes` | integer | | 最大読み取りバイト数 (省略時および上限は `--max-output`。超えるとエラー) |
| `wait_sec` | integer | | 最大待機秒数 (上限 300 秒で、超えるとエラー。ジョブ終了時は即座に戻る) |
| `until` | string | | `offset` 以降の新しい出力がこの正規表現に一致するまで待機する。照合の対象は、その新しい出力と、その手前の最大 64 KiB (`offset` より前には戻らない)。`wait_sec` に 1 以上の指定が必要で、ない場合はエラー |
| `idle_ms` | integer | | 出力到着後、このミリ秒間新しい出力が途絶えるまで待機する (上限は `--max-timeout` で、超えるとエラー)。`wait_sec` に 1 以上の指定が必要で、ない場合はエラー。`until` と同時に指定すると、`until` だけを使う |
| `raw` | boolean | | `pty` ジョブで端末制御シーケンスを除去せずにそのまま返す |
| `screen` | boolean | | `pty` ジョブでストリーム出力ではなく現在の端末画面を返す |

リクエストに `progressToken` があり、`wait_sec` で待つ場合は、待っている間、1 秒ごとに `notifications/progress` を送ります。  
`progress` は経過秒数、`total` は待機秒数 (`wait_sec`、上限 300)、`message` は待機中であることを示します。  
待たずに戻る呼び出しと、`wait_sec` を指定しない呼び出しは通知を送りません。

`wait_sec` のみを指定した場合は、`offset` 以降に新しい出力が到着した時点で戻ります。  
ジョブの終了を待つには、`status.running` が `false` になるまで `next_offset` を次の `offset` に渡して呼び直します。  
`pty` ジョブの出力は既定で次の整形を行ってから返し (`until` の照合も整形後テキストに対して行います)、`raw: true` 指定時のみ未加工で返します。  
`raw` を指定しない場合は、`wait_sec` のみの待機と `idle_ms` の待機も整形後のテキストの増減で判断します。端末制御シーケンスだけの出力 (Windows の ConPTY がプログラムの出力の前に送る端末の設定など) では戻りません。  
`screen: true` の場合は、端末制御シーケンスでも画面が変わるため、`until` の照合と待機の判断を、どちらも整形前の出力で行います。

- 色、カーソル移動、ウィンドウ タイトル等の ANSI エスケープ シーケンスを除去
- CRLF を LF に統一し、行途中の CR による上書き (プログレス バー等) は最終表示内容のみを残す
- バック スペースで直前文字を消去し、タブ・改行以外の制御文字を除去
- チャンク末尾で途切れたエスケープ シーケンスは手前までを返し、`next_offset` をそのシーケンスの先頭に設定

Table: job_read の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `status` | object | [ジョブの状態](#ジョブの状態) |
| `matched` | boolean | `until` の正規表現に一致した場合に `true` |
| `output` | string | 読み取った出力 |
| `next_offset` | integer | 次回の読み取り開始位置 |
| `more` | boolean | `next_offset` 以降に未読出力が残っている場合に `true` |
| `dropped` | integer | `offset` より前でリング バッファーから破棄されたバイト数 |
| `cursor_row`、`cursor_col` | integer | `screen: true` の場合のカーソル行・列 (0 始まり) |

#### 画面の状態 (screen)

`screen: true` を指定すると、`top`、`vi`、`less` などの全画面プログラム向けに、現在の端末画面 (`rows` 行、末尾空白除去済み) を改行区切りで `output` に返し、カーソル位置を `cursor_row`、`cursor_col` に返します。  
`offset` と `max_bytes` は無視され、`wait_sec`、`until`、`idle_ms` の待機完了時点の画面と累積バイト数 (`next_offset`) を返します (`pty` 以外のジョブではエラーになります)。

```json
{"id": "job-0123456789abcdef0123456789abcdef-3", "screen": true, "wait_sec": 5, "idle_ms": 500}
```

### job_write

`stdin_open` または `pty` で起動したジョブへ入力を送信します。入力のクローズや PTY の端末サイズ変更も行えます。

Table: job_write の引数 (`input`、`close`、`cols` と `rows` のいずれかが必須)

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `id` | string | ○ | ジョブ ID |
| `input` | string | | 送信するテキスト (改行は自動付与されないため、行送信時は末尾に `\n` を含める) |
| `close` | boolean | | `input` 送信後に標準入力を閉じる (`pty` ジョブでは Linux は Ctrl-D、Windows は Ctrl-Z + Enter を送信) |
| `cols`、`rows` | integer | | `pty` ジョブの端末サイズを変更する (両方指定が必要。それぞれ上限は `1024` で、超えるとエラー。エラーのときは端末の大きさを変えない) |

Table: job_write の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `status` | object | [ジョブの状態](#ジョブの状態) |
| `bytes_written` | integer | 書き込んだバイト数 (文字コード変換後) |

`input` は `job_start` の `stdin_charset` に変換して送信します。  
新しい `input` は、前の入力 (`job_start` の `stdin` を含む) を書き終えてから送ります。前の入力を待つ時間と新しい `input` を書く時間は、合わせて 10 秒までです。  
この 10 秒が過ぎるまでに前の入力がまだ書き終わっていないときは、何も送らず、次のエラーを返します。`N` は書き込み中のバイト数 (文字コード変換後) です。

```text
the previous input is still being written (N bytes pending); retry after the process reads it, or close stdin with close
```

書き込み中に `close` を指定すると、EOF を予約して直ちに戻ります。  
予約した EOF は、その入力を書き終えたあとで送ります。送り終えるまで `status.stdin_open` は `true` です。  
`input` と `close` を同時に指定したときの `close` は、次の 2 つの場合で扱いが異なります。

- 書き込みを試みた後にタイムアウトした場合 (前の入力が書き終わらない場合を含む): `close` は予約され、呼び出しは `input` のエラーを返します。
- 書き込みの前の検査に失敗した場合 (たとえば `stdin_charset` で表せない文字を含む場合): 何も実行せず、`close` は予約しません。端末の大きさも変えません。文字コードの変換エラーには `close was not applied` が付きます。

呼び出しが取り消されたときは、前の入力が書き終わるのを待つのをやめ、取り消しのエラーを返します。何も送らず、書き込み中の入力は止めません。`close` を同時に指定していれば、その EOF は予約します。

プロセスが 10 秒以内に入力を読み終えないときは、残りをバックグラウンドで書き続け、次のエラーを返します。

```text
the process did not read its input within 10s; the rest is written in the background (send close to add EOF after it)
```

`job_stop` でプロセスを終了させるとき (`kill`) と、ジョブが終了するときは、書き込みの完了を待たずに標準入力を閉じます。疑似端末では、端末へ EOF を書き込まずに、未送信の入力を破棄します。

`pty` ジョブでは制御キーを文字コードとして送信します (Ctrl-C は `\u0003`、Ctrl-D は `\u0004`、Esc は `\u001b`、上矢印は `\u001b[A`)。

```json
{"id": "job-0123456789abcdef0123456789abcdef-3", "input": "y\n"}
```

```json
{"id": "job-0123456789abcdef0123456789abcdef-4", "input": "\u0003"}
```

### job_stop

ジョブにシグナルを送るかプロセス ツリーごと強制終了し、終了を待ってから状態を返します。

Table: job_stop の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `id` | string | ○ | ジョブ ID |
| `signal` | string | | `kill` (既定)、または Linux で `interrupt`、`terminate`、`hangup`、`quit`、`stop`、`continue`、`usr1`、`usr2` (`pty` ジョブでは Windows でも `interrupt` が利用可能) |
| `wait_sec` | integer | | 終了待機秒数 (省略時は `5`、上限は `--max-timeout`。超えるとエラー) |

Table: job_stop のシグナル

| signal | 動作 |
|---|---|
| `kill` | 子孫プロセスを含めて強制終了する ([終了のさせ方](development.md#終了のさせ方)) |
| `interrupt` (`pty` ジョブ) | 端末へ Ctrl-C を送信する (Linux / Windows 共通) |
| その他 (Linux) | ジョブのプロセス グループへシグナルを送信する |

`kill` 以外のシグナルではプロセスが終了しない場合があるため、返却された `status.running` を確認してください。終了済みジョブに対する `kill` はエラーになりませんが、それ以外のシグナルはエラーになります。

返る状態の `signal` と `timed_out` の決まり方は、[ジョブの状態](#ジョブの状態) を参照してください。

### job_list

現在のセッションで開始した全ジョブの状態を開始順に返します。

Table: job_list の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `offset` | integer | | 読み飛ばす件数 (前回の `next_offset` を渡すと続きを返す) |

Table: job_list の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `jobs` | object[] | [ジョブの状態](#ジョブの状態) の配列 |
| `truncated` | boolean | 出力の上限で打ち切った場合に `true` |
| `next_offset` | integer | 打ち切った場合の続きの位置 |

`bridge` や `session` が `--reconnect` で接続を戻した場合、接続先で動いていたジョブは戻らないため、`job_list` に現れません。`job_read` などでそのジョブが見つからないときのエラーの文には、接続の切断で終わった可能性が加わります ([再接続](client.md#再接続---reconnect))。

### ジョブの状態

Table: ジョブの状態

| 項目 | 型 | 内容 |
|---|---|---|
| `id` | string | ジョブ ID |
| `command` | string | 実行コマンド (`argv` 指定時は空白連結文字列) |
| `pid` | integer | プロセス ID |
| `pty` | boolean | 疑似端末ジョブの場合に `true` |
| `running` | boolean | 実行中の場合に `true` |
| `stdin_open` | boolean | 標準入力がまだ閉じていない場合に `true` (EOF を予約しただけで、まだ送っていない間も含む) |
| `exit_code` | integer | 終了コード (終了時のみ) |
| `timed_out` | boolean | `job_start` の `timeout_sec` の時間切れで終了させた場合に `true` |
| `signal` | string | 動いているジョブへ `job_stop` が最後に送ったシグナル (`kill` を含む)。終了しているジョブへの `job_stop` では変わらない |
| `output_charset` | string | 出力を UTF-8 以外から変換した場合の元文字コード |
| `error` | string | プロセス待機処理で発生したエラー (通常は省略) |
| `started_at` | string | 開始時刻 (RFC 3339) |
| `ended_at` | string | 終了時刻 (RFC 3339、終了時のみ) |
| `output_bytes` | integer | これまでの累積出力バイト数 |

終了したジョブの理由は `timed_out` と `signal` で分かります。

- `timed_out` が `true` のときは、`job_start` の `timeout_sec` の時間切れで終了しています。時間切れの後に `job_stop` を呼んでも、`timed_out` は `true` のままで、`signal` は変わりません。`signal` が付くのは、時間切れの前に `job_stop` が `interrupt` などのシグナルを送っていた場合だけです。
- `signal` があるときは、動いているジョブに `job_stop` が送った最後のシグナルです。引数の `signal` を省いた場合と `kill` を指定した場合は、どちらも `kill` になります。すでに終了しているジョブへの `job_stop` は、`signal` を変えません。
- どちらもないときは、コマンドが自ら終了しています。成否は `exit_code` で判断します。

## ファイル操作

### fs_list

ディレクトリ内の項目を名前順で返します。シンボリック リンクはリンク自体の情報を返し、リンク先はたどりません。

Table: fs_list の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | | ディレクトリのパス (省略時は作業ディレクトリ) |
| `max_entries` | integer | | 最大取得件数 (省略時は `1000`、上限は `10000`。超えるとエラー) |
| `offset` | integer | | 読み飛ばす件数 (前回の `next_offset` を渡すと続きを返す) |

Table: fs_list の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | ディレクトリの絶対パス |
| `entries` | object[] | 項目配列 (`name`、`type` [`file`/`dir`/`symlink`/`other`]、`size`、`mode`、`mod_time` [RFC 3339]) |
| `truncated` | boolean | `max_entries` または出力の上限で打ち切った場合に `true` |
| `next_offset` | integer | 打ち切った場合の続きの位置 |

ディレクトリは分割して読み、分割ごとと項目ごとに呼び出しの取り消しを確かめます。取り消した場合は、部分的な一覧ではなく取り消しのエラーを返します。`offset` で読み飛ばす項目の属性は取得しません。

### fs_stat

ファイルまたはディレクトリの属性を返します。  
対象がシンボリック リンクの場合は、既定ではリンク自体の属性を返し、`follow` を指定するとリンク先の属性を返します (`stat -L` と同じ)。Windows のジャンクションも、`follow` でリンク先をたどります。  
シンボリック リンクのリンク先 (`link_target`) は、`follow` によらず返します。

Table: fs_stat の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | 対象パス |
| `follow` | boolean | | リンクをたどり、リンク先の属性を返す。リンク先が存在しない場合はエラー (`missing_ok` の指定時は `exists: false`) |
| `missing_ok` | boolean | | パスが存在しない場合も成功し、`exists: false` を返す ([`fs_remove`](#fs_remove) の `missing_ok` と同じ意味)。省略時は、存在しないパスはエラー |

Table: fs_stat の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 絶対パス |
| `exists` | boolean | パスが存在するか。`false` になるのは `missing_ok` の指定時だけで、そのとき `entry` と `available_bytes` は省略する |
| `entry` | object | 属性 ([`fs_list`](#fs_list) の要素と同一形式) |
| `link_target` | string | シンボリック リンクのリンク先 (`follow` でリンク先が存在しない場合も返す) |
| `available_bytes` | integer | パスを含むファイル システムで接続ユーザーが使用できる空き容量 (取得できない場合は省略)。大きなファイルを配置する前の確認に使用する |

### fs_du

ディレクトリ ツリーの容量を `du` のように集計します。ディレクトリごとの合計 (`entries`) と、起点のディレクトリの合計 (`total`) を返します。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: fs_du の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | 集計の起点のパス。読み取りとして検査する ([パスの検査](#パスの検査))。ディレクトリへのシンボリック リンクは、[検索](#検索) のツールと同じくたどる |
| `depth` | integer | | `entries` に入れるディレクトリの深さ (起点のディレクトリが `0`。省略時は `1`、上限は `10`。超えるとエラー)。集計自体はすべての深さを数える |
| `top` | integer | | `entries` に返す件数 (大きい順。省略時は `20`、上限は `1000`。超えるとエラー) |
| `apparent` | boolean | | `true` で見かけの大きさ (ファイルの長さ) を数える。省略時は実際に使うブロック (`du` の既定)。Windows では常に `true` として扱う |
| `cross_filesystems` | boolean | | `true` で別のファイル システムに入る。省略時は入らない (`du -x` 相当)。Windows では指定しても変わらない |
| `timeout_sec` | integer | | 集計の時間の上限 (秒)。省略時はサーバーのコマンドの時間制限 (`--timeout`)、上限は `--max-timeout`。超えるとエラー |

Table: fs_du の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 起点の絶対パス |
| `entries` | object[] | `depth` までの各ディレクトリ (起点を含む) の `path`、`bytes`、`files`、`dirs`。その下すべての合計で、`bytes` の大きい順に `top` 件 (同じ大きさはパス順) |
| `total` | object | 起点の合計 (`bytes`、`files`、`dirs`) |
| `incomplete` | boolean | 時間切れで集計を途中で止めた場合に `true`。その時点までの値を返す |
| `errors` | integer | 読めなかったディレクトリとファイルの数。読み取りのポリシーで拒否したディレクトリを含む。最初の 5 件のパスを `warnings` に入れる |
| `apparent` | boolean | 使った数え方 (`true` は見かけの大きさ、`false` は使うブロック) |
| `warnings` | string[] | 読めなかったパスと理由 |

- `files` は、ディレクトリ以外の項目 (通常のファイル、シンボリック リンク、そのほか) の数、`dirs` は、その下にあるディレクトリの数です (そのディレクトリ自身は数えません)。`bytes` には、各ディレクトリ自身の大きさも含めます。
- シンボリック リンク (Windows のジャンクションと再解析ポイントを含む) はたどらず、リンク自体の大きさを数えます。起点がシンボリック リンクの場合だけたどります。
- Linux と macOS では、同じファイル (デバイスと inode) へのハード リンクを 1 回だけ数えます。Windows ではハード リンクを判別しないため、同じファイルへのリンクもそれぞれ数えます。Windows の `bytes` は見かけの大きさです。
- 起点より下にある、読み取りのポリシーで拒否されるディレクトリは、数えずに `errors` に含めます。`path` が通常のファイルの場合は、そのファイルを `total` に数え、`entries` は空です。
- 時間の上限と取り消しは、ディレクトリを 1 つ読むごとと、ディレクトリ内の項目ごとに確かめます。呼び出しを取り消した場合は、部分的な集計ではなく取り消しのエラーを返します。
- 全 OS で動作します。

```json
{"path": "/var/log", "depth": 2, "top": 10}
```

### data_query

JSON、JSONL、YAML、CSV、TSV、INI のファイルを読み、jq の式で照会します。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: data_query の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | 読むファイル。読み取りとして検査する ([パスの検査](#パスの検査)) |
| `query` | string | | jq の式 (省略時は `.`) |
| `format` | string | | `auto` (省略時)、`json`、`jsonl`、`yaml`、`csv`、`tsv`、`ini`。`auto` は拡張子 (`.json`、`.jsonl`・`.ndjson`、`.yaml`・`.yml`、`.csv`、`.tsv`、`.ini`・`.conf`・`.cfg`) で決め、決まらない場合は JSON として読めれば JSON、そうでなければ YAML とする |
| `header` | boolean | | CSV・TSV で、先頭の行を見出しとして使う (省略時は `true`) |
| `max_results` | integer | | 返す結果の最大数 (省略時は `100`、上限は `10000`。超えるとエラー) |

Table: data_query の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `format` | string | 読んだ形式 |
| `results` | array | jq の式が出した値の配列 |
| `count` | integer | 返した結果の数 |
| `truncated` | boolean | 結果の数か出力の上限で打ち切った場合に `true` |

jq の式への入力は、形式によって次のとおりです。

Table: data_query の入力

| 形式 | jq の式への入力 |
|---|---|
| JSON | 文書の値 |
| JSONL | 各行の値の配列 (空の行は飛ばす。読めない行は、その行番号を含むエラー) |
| YAML | 文書が 1 つならその値、複数なら値の配列、なければ `null`。キーは文字列にする。日時は RFC 3339 の文字列にする |
| CSV・TSV | `header: true` なら見出しをキーにしたオブジェクトの配列、`false` なら文字列の配列の配列。値は文字列のまま。`header: true` で見出しと項目数が違う行はエラー |
| INI | セクション名をキー、セクション内のキーと値のオブジェクトを値にしたオブジェクト。値は文字列のまま。読み方の詳細は表の下を参照 |

- INI では、最初のセクションより前のキーを最上位に置きます。同じキーは後のものを使い、同じ名前のセクションは 1 つにまとめます。キーと値の区切りは `=` (なければ `:`) です。`;` と `#` で始まる行はコメントとして無視します。
- 読むファイルは通常のファイルで、大きさの上限は 32 MiB です。超える場合はエラーにします。UTF-8 の BOM は読み飛ばします。
- jq の `$ENV` と `env` は空の値を返し、`input` と `inputs` はエラーにします。ファイルの外 (環境変数、ほかのファイル) は読めません。
- 式の評価は、ツールの取り消しと 30 秒の時間の上限で打ち切り、エラーを返します。
- jq は [gojq](https://github.com/itchyny/gojq) で評価するため、jq 本体と細部が異なることがあります。
- 全 OS で動作します。

```json
{"path": "/etc/app/config.yaml", "query": ".servers[] | select(.port > 8000) | .name"}
```

### sqlite_query

SQLite のデータベースを読み取り専用で照会します。`--allow-write` を指定しない既定の状態でも公開します。

Table: sqlite_query の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | データベースのファイル。読み取りとして検査する ([パスの検査](#パスの検査)) |
| `sql` | string | | 1 つの読み取りの文。省略するとスキーマを返す |
| `params` | array | | `?` に当てはめる値 (文字列、数値、真偽値、`null`) |
| `max_rows` | integer | | 返す行の最大数 (省略時は `100`、上限は `10000`。超えるとエラー) |
| `row_counts` | boolean | | スキーマを返す場合に、表ごとの行数を数える (省略時は `false`。大きな表では時間がかかる) |

Table: sqlite_query の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `tables` | object[] | `sql` を省略した場合のスキーマ。`sqlite_schema` の `name`、`type`、`tbl_name`、`sql`。`row_counts` が `true` なら表に `row_count` |
| `columns` | string[] | `sql` を指定した場合の列の名前 |
| `rows` | array[] | 各行は値の配列。BLOB は、大きさと先頭 16 バイトの 16 進の文字列 (`blob(4 bytes) 0x00010203`) |
| `count` | integer | 返した行 (スキーマでは項目) の数 |
| `truncated` | boolean | 行の数か出力の上限で打ち切った場合に `true` |
| `immutable` | boolean | `immutable=1` で開いた場合に `true` (下記) |

- データベースは `mode=ro` で開き、`PRAGMA query_only` を有効にします。さらに SQLite の認可機構 (authorizer) で、読み取り以外の操作をすべて拒否します。許すのは `SELECT`、列の読み取り、関数、再帰、読み取りだけの `PRAGMA` (`table_info`、`index_list`、`foreign_key_list`、`user_version`、`page_count` など) です。
- 読み取りの文 (`SELECT`、`WITH`、`VALUES`、`EXPLAIN`、読み取りの `PRAGMA`) 以外と、複数の文はエラーにします。
- `ATTACH` は、別のファイルを読むことでパスの検査を迂回できるため、使えません。使っている `modernc.org/sqlite` は `SQLITE_LIMIT_ATTACHED` を公開しないため、文の先頭の語の検査と、認可機構による拒否で止めます。`load_extension` も拒否します。
- WAL のデータベースで、`-shm` のファイルを作れないために `mode=ro` で開けない場合は、`immutable=1` で開き直し、結果に `immutable: true` を付けます。この場合、WAL に残る変更は結果に含まれません。
- 問い合わせは、ツールの取り消しと 30 秒の時間の上限で打ち切り、エラーを返します。
- 存在しないパスのデータベースは作りません。
- 全 OS で動作します。

```json
{"path": "/var/lib/app/app.db", "sql": "SELECT name FROM users WHERE id > ?", "params": [10], "max_rows": 20}
```

### fs_read

ファイルを読み取ります。引数に応じて次の 4 モードで動作します。

Table: fs_read の読み方

| モード | 指定方法 | 用途 |
|---|---|---|
| 行範囲 (テキスト) | `line_start` を指定 (`content_encoding: "text"`) | ソース コードやログの特定行範囲を読む |
| バイト範囲 (テキスト) | `line_start` を省略 (`content_encoding: "text"`) | 先頭、指定したバイト位置、または負の `offset` による末尾から読む |
| バイト範囲 (base64) | `content_encoding: "base64"` を指定 | バイナリ ファイルをそのまま読み取る |
| 末尾の行 (テキスト) | `tail_lines` を指定 (`content_encoding: "text"`) | ログの最後の数行を読む |

同じ読み取りは、MCP の Resource Template `backscratcher://file/{path}` でも行えます (先頭から出力の上限まで。[リファレンスのファイルの Resource Template](reference.md#ファイルの-resource-template))。

Table: fs_read の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | ファイルのパス |
| `content_encoding` | string | | `content` の表し方。`text` (既定、`charset` で復号) または `base64` (バイト列のまま) |
| `charset` | string | | `text` モード時の文字コード (省略時は `auto`、[文字コードの指定](#文字コードの指定)) |
| `line_start` | integer | | 読み取り開始行 (1 始まり。負の値はエラー。0 以上の `offset` と `max_bytes` は無視する。負の `offset` との併用はエラー) |
| `max_lines` | integer | | 読み取る行数 (省略時は `2000`、上限は `100000`。超えるとエラー) |
| `line_numbers` | boolean | | 各行の先頭に 6 桁右寄せの行番号とタブを付与する (`line_start` または `tail_lines` の指定時のみ有効) |
| `tail_lines` | integer | | ファイル末尾の `N` 行を返す (上限は `100000`。超えるとエラー。`text` のみ。`line_start`、`offset` との併用はエラー)。詳細は表の下を参照 |
| `offset` | integer | | 読み取り開始バイト位置 (省略時は `0`)。負の値は末尾からの位置 (`job_read` の `offset` と同じ。詳細は表の下を参照) |
| `max_bytes` | integer | | 最大読み取りバイト数 (省略時は上限まで。上限は出力の上限 (`base64` は 3/4) で、超えるとエラー)。`text` で、指定した位置の完全な 1 文字が入らない幅はエラー |

Table: fs_read の出力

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
| `next_offset` | integer | バイト範囲モードでの次回読み取り開始位置 (ファイル先頭からのバイト位置。0 以上。負の `offset` のあとでも、この値をそのまま次の `offset` に渡せる) |
| `next_line` | integer | 行範囲モードで次に要求すべき行 (`line_start` 以上。`eof: false` の場合のみ) |
| `truncated` | boolean | 指定した範囲を出力の上限で返しきれなかった場合だけ `true` (詳細は表の下を参照) |
| `sha256` | string | ファイル全体の SHA-256 (小文字の 16 進 64 文字)。先頭から末尾まで読み切った場合だけ返す (条件は表の下を参照) |

- 読み取るのは通常のファイルだけです。ディレクトリ、名前付きパイプ (FIFO)、ソケット、デバイスは、開かずにエラーを返します。開いた後にも種別を確かめ、置き換えられた場合も読みません。エラーの文は `<path> is <種別>; fs_read reads regular files only` の形です (例: `/dev/null is a character device; fs_read reads regular files only`)。
- ファイル末尾は、`size` ではなく実際の読み取りで判定します。そのため、`/proc` のファイルのようにサイズを `0` と報告するファイルも末尾まで読め、読み取りの間に追記されたファイルは追記分まで読みます。
- `text` モードでは UTF-8 変換後のサイズで `--max-output` まで読み取ります。行範囲モードでは上限手前の行までを返し、1 行で上限を超える場合はその行を切り詰めて次行へ進めます。上限を超える部分は読みながら破棄し、メモリに保持しないため、改行のない大きなファイルでもメモリの使用量は `--max-output` 程度に収まります。
- `base64` モードではエンコード後サイズが `--max-output` に収まるよう、`--max-output` の 3/4 (既定 48 KiB) まで読み取ります。
- `truncated` は、行範囲モードと `tail_lines` で、返した行のどれかの一部を出力の上限で保持できなかった場合 (多バイト文字の途中で切って削った分を含む) にも `true` にします。1 行がちょうど上限の長さで改行だけが残らない場合も同じです。
- `max_bytes` を省略した読み取りは「出力の上限まで」が範囲なので、上限で止まっても `truncated` は `false` です。続きがあることは `eof: false` と `next_offset` で分かります。例外として、Shift_JIS などのファイルで、UTF-8 に変換した結果が出力の上限を超える場合は `true` になります。この場合も `next_offset` から続きを読めます。
- 行範囲モードは、`max_lines` に達するまでの行数を、返した行で数えます。そのため、`line_start` や `max_lines` に非常に大きな値を渡しても、オーバーフローしません。`line_start` がファイルの行数より大きい場合は、空の `content` と `eof: true` を返します。
- `text` のバイト範囲で、指定した位置から完全な 1 文字も `max_bytes` に入らない場合は、入力エラーを返し、位置は進めません。文に必要な最小の幅を入れます (例: `max_bytes 1 is too small for the character at offset 0 (3 bytes); use at least 3`)。同じ位置から幅を広げて呼び直すと、文字を正しく復元できます。
- 呼び出しを取り消すと、読み取りを途中で止め、部分的な結果ではなく取り消しのエラーを返します (開いたファイルは閉じます)。
- `line_numbers: true` で付与される行番号接頭辞 (`     12\t`) はファイル内容ではないため、`fs_edit` や `fs_write` には渡さないでください。
- `sha256` は、ファイルのバイト列 (文字コードの変換と BOM の除去の前) から計算し、`text` と `base64` のどちらでも返します。返した値は、続く `fs_write` や `fs_edit` の `expect_sha256` に渡せます。分割して読んだ大きなファイルの値は [`fs_manifest`](#fs_manifest) で得ます。
- 1 回の呼び出しで先頭から末尾まで読み切り、`eof` が `true` で `truncated` でない場合だけ `sha256` を返します。次のどちらかに当たる読み取りでは省きます。
    - 先頭から読んでいない読み取り: 1 以外の `line_start`、先頭以外の `offset`、`tail_lines` を指定した場合です。負の `offset` は、絶対値がファイル サイズ以上で先頭からの読み取りになったときだけ、先頭とみなします。
    - 末尾まで読んでいない読み取り: `max_bytes` がファイル サイズとちょうど同じ場合も、`eof` が `false` になるため省きます。その次の空の読み取りも、先頭からではないため省きます。
- `tail_lines` は、末尾から逆向きに走査するため、大きなログでも軽く動作します。走査は末尾から約 32 MiB までです。そこまでに `N` 行に達しない場合は、`N` 行より少ない行を返して `truncated` を `true` にします。このとき、走査を止めた位置から 1 MiB 以内に改行がなければ、先頭の行は途中から始まります。`line_numbers` と併用すると、ファイル内の行番号を付けます。出力の上限に収まらないときは、古い行から除き、`truncated` を `true` にします。結果は `eof: true` で、`next_line` と `next_offset` は返しません。サイズを報告しないファイル (`/proc` など) と UTF-16 は、先頭から読んで最後の `N` 行を残します。
- 負の `offset` は、末尾から `-offset` バイトの位置を読み取り開始にします。絶対値がファイル サイズ以上のときは先頭から読みます。`text` では、その位置が文字の途中なら先頭の不完全な文字を飛ばします (UTF-8 と Shift_JIS を含む)。`base64` では飛ばさず、バイト列のまま返します。`next_offset` は常に先頭からの位置です。
- 負の `offset` は、次の場合にエラーを返します。
    - `line_start` と併用した場合: `offset: a negative offset cannot be combined with line_start`
    - サイズを報告しないファイル (`/proc` など。`size` が 0 で内容があるもの) の場合: `offset: a negative offset needs a file that reports its size`。内容が空でサイズが 0 のファイルは、このエラーになりません。

```json
{"path": "/var/log/nginx/error.log", "line_start": 1, "max_lines": 200}
```

```json
{"path": "/var/log/app.log", "offset": -65536}
```

```json
{"path": "/var/log/app.log", "tail_lines": 100, "line_numbers": true}
```

```json
{"path": "C:/work/script.bat", "charset": "shift_jis", "line_start": 1}
```

```json
{"path": "C:/tools/app.exe", "content_encoding": "base64", "offset": 0}
```

### fs_write

ファイルへ書き込みます。既存ファイルの部分変更には、ファイル全体を再送する `fs_write` ではなく [`fs_edit`](#fs_edit) を使用してください。

Table: fs_write の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | ファイルのパス |
| `content` | string | ○ | 書き込む内容 |
| `content_encoding` | string | | `content` の表し方。`text` (既定、`charset` で符号化) または `base64` (バイト列のまま) |
| `charset` | string | | `text` モード時の文字コード (省略時は `utf-8`、`auto` は指定不可) |
| `newline` | string | | `text` モード時の改行変換: `keep` (既定、無変換)、`lf`、`crlf`、`cr`、`mixed` (`keep` と同じ)。`lf`、`crlf`、`cr` は単独の CR も変換する |
| `bom` | boolean | | 先頭に BOM を付与する (`utf-8`、`utf-16le`、`utf-16be` かつファイル先頭への書き込み時のみ有効) |
| `mode` | string | | `overwrite` (既定)、`append`、`create` |
| `offset` | integer | | 書き込み開始バイト位置 (ファイルを切り詰めず指定範囲のみを上書き) |
| `make_dirs` | boolean | | 親ディレクトリが存在しない場合に作成する (権限は表の下を参照) |
| `perm` | string | | 新規作成時の 8 進数パーミッション (例: `0600`、既定 `0644`。Windows では無視) |
| `atomic` | boolean | | 一時ファイルへ書き込んでからリネームで置き換える (`mode: "overwrite"` かつ `offset` 未指定時のみ有効) |
| `mod_time` | string | | 書き込み成功後に設定する更新時刻とアクセス時刻。RFC 3339 形式 (例: `2026-11-01T09:00:00+09:00`)。範囲とエラーは表の下を参照 |
| `expect_sha256` | string | | 現在のファイル全体の SHA-256 (16 進 64 文字。大文字と小文字は区別しない)。違うときは書き込まない。省略または空なら照合しない (照合の時点とエラーは表の下を参照) |

Table: fs_write の mode と offset

| mode | `offset` 未指定時 | `offset` 指定時 |
|---|---|---|
| `overwrite` (既定) | なければ作成し、あれば切り詰めて全体を書き換える | なければ作成し、切り詰めずに `offset` から書き込み長のみを上書きする |
| `append` | なければ作成し、あれば末尾へ追記する | 指定不可 (エラー) |
| `create` | なければ作成し、既存ならエラーにする | なければ作成して `offset` から書き込み、既存ならエラーにする |

`offset` に `0` を指定した場合も、未指定時と異なりファイルを切り詰めません。ファイル末尾より後ろの `offset` を指定すると、末尾から `offset` までが 0 バイトで埋められます。  
`text` モードでは改行変換、文字コード変換、BOM 付与の順に処理し、`charset` で表現できない文字が含まれる場合は文字と位置を示してエラーとし、ファイルへは書き込みません。

`make_dirs` で作るディレクトリの権限は、Linux では `0755` から umask の分を除いたものです (`umask 022` と `002` では `0755`、`027` では `0750`、`077` では `0700`)。Windows では親フォルダーのアクセス許可を継承します。

`expect_sha256` は、`mode` の値と `offset` の有無にかかわらず、書き込みより前、かつ `--confirm` の確認より前に照合します。次の場合は、書き込まずにエラーを返します。

- 値が違うとき: `file changed: sha256 is <現在の値>, expected <指定した値>` (`<現在の値>` は小文字、`<指定した値>` は渡した文字列)
- ファイルがないとき: `expect_sha256: file does not exist`
- 64 文字の 16 進でないとき: `expect_sha256: must be 64 hexadecimal characters`
- `mode: "create"` と併用したとき: ファイルがあれば `expect_sha256` を付けない `create` と同じエラー、ファイルがなければ `expect_sha256: file does not exist` (どちらもファイルを作らない)

照合は検出の仕組みで、排他の仕組みではありません。照合と書き込みの間に起きた変更は防げません。

`mod_time` には、秒の小数部とタイム ゾーンを指定できます (例: `2026-11-01T00:00:00.123456789Z`)。範囲は UTC の `1677-09-22T00:00:00Z` から `2262-04-11T00:00:00Z` まで (両端を含む) で、精度はファイル システムによります。  
`mod_time` を解釈できない場合は `invalid mod_time "<値>" (use RFC 3339, for example 2026-11-01T09:00:00Z)` を返します。  
範囲外の場合は `invalid mod_time "<値>" (out of range: use a time between 1677-09-22 and 2262-04-11)` を返し、どちらもファイルへは書き込みません。  
書き込み後に時刻を設定できなかった場合は、内容は書き込まれた状態で `set mod_time: <OS のエラー>` を返します。

#### 原子的な置き換え (atomic)

既定の `overwrite` は既存ファイルをその場で書き換えるため、所有者・権限・リンク関係は維持されますが、書き込み中や中断時に不完全な内容が見えることがあります。  
`atomic: true` を指定すると (`fs_write` および `fs_edit`)、次の手順で原子的に置き換えます。

1. 対象がシンボリック リンクの場合はリンク先の実体ファイルを対象とします。
2. 同一ディレクトリに一時ファイル (`.<名前>.backscratcher-tmp-<乱数>`) を作成し、内容を書き込んで `fsync` します。新規作成では、`atomic` を指定しない場合と同じく、`perm` (既定 `0644`) から umask の分を除いた権限で作成します。
3. Linux と macOS で既存ファイルを置き換える場合は、モード・所有者・グループを引き継ぎます。setgid のディレクトリなどで一時ファイルの所有者やグループが元のファイルと異なる場合も、元に合わせます (非 root で所有者が異なる等で引き継げない場合は一時ファイルを削除してエラーにします)。Windows では引き継がず、ACL は親ディレクトリから継承します。
4. リネームで対象ファイルを置き換えます (失敗時は一時ファイルを削除します)。

ACL、拡張属性、ハード リンクは引き継がれません。Windows では他プロセスが開いているファイルを置き換えられない場合があります。

Table: fs_write の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 絶対パス |
| `bytes_written` | integer | 書き込んだバイト数 |
| `size` | integer | 書き込み後のファイル サイズ (バイト) |
| `sha256` | string | 書き込み後のファイル全体の SHA-256 (小文字の 16 進 64 文字)。`offset` を指定したときと `mode` が `append` のときは省く |

```json
{"path": "/srv/data/image.bin", "content": "AAECAw==", "content_encoding": "base64", "offset": 1048576}
```

```json
{"path": "C:/work/run.bat", "content": "@echo off\necho 完了\n", "charset": "shift_jis", "newline": "crlf"}
```

### fs_edit

既存ファイル内の完全一致する文字列を置換します。ファイルの文字コード、BOM、改行コードを判定し、同じ形式で書き戻します。  
単一置換 (`old_string` と `new_string`) または複数置換 (`edits`) のいずれか一方を指定します。

Table: fs_edit の引数 (※ `old_string` と `edits` のいずれか一方が必須)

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
| `expect_sha256` | string | | 現在のファイル全体の SHA-256 (16 進 64 文字。大文字と小文字は区別しない)。`dry_run` でも照合する (詳細は表の下を参照) |

Table: fs_edit の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 絶対パス |
| `replacements` | integer | 置換した総箇所数 |
| `lines` | integer[] | 置換後の各箇所の開始行番号 (最大 50 件。50 件のときは、それ以上が省かれたか判別できない) |
| `snippet` | string | 置換箇所の抜粋。各変更の前後 2 行を含めて最大 80 行。行番号付き |
| `charset` | string | 読み書きに使用した文字コード |
| `bom` | boolean | BOM の有無 (元の状態を維持) |
| `newline` | string | 置換後の改行種別 |
| `size` | integer | 置換後のファイル サイズ (バイト) |
| `sha256` | string | 編集後のバイト列 (書き込む BOM と符号化後の内容。`dry_run` では書き込む予定のバイト列) の SHA-256。書き込みに成功した値は、次の `fs_edit` の `expect_sha256` に渡せる |
| `diff` | string | 編集前後のテキストの unified diff (前後 3 行。`dry_run` でも返す。大きい場合の扱いは表の下を参照) |
| `dry_run` | boolean | `dry_run` 指定時に `true` |

- いずれかの置換が失敗した場合はファイルを一切変更しません。
- `old_string` が見つからない場合、行の前後の空白と、行の中の連続する空白の違いを除けば一致する行があれば、その行番号をエラーに含めます。複数箇所に一致して `replace_all` が未指定の場合は一致行番号 (最大 10 件) を返します。
- CRLF ファイルでは `old_string`・`new_string` 内の LF を CRLF として照合・書き込みします。
- 文字コードはファイル全体で単一のものとして判定し、デコード後に再エンコードして元バイト列と一致しない場合 (混在エンコーディングなど) は破損防止のためエラーにします。
- 対象ファイルの上限は 32 MiB です。
- `diff` が出力の上限の半分に収まらないときは、末尾に `... (diff truncated)` を付けて打ち切ります。差が大きい場合は、最小でない 1 つのブロックの置換として返すことがあります。
- `expect_sha256` の照合は、`fs_edit` が読んだバイト列で、`--confirm` の確認より前に行います。追加の読み取りはしません。エラーの文は [`fs_write`](#fs_write) の `expect_sha256` と同じです。
- 照合は検出の仕組みで、排他の仕組みではありません。照合と書き込みの間に起きた変更は防げません。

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

Table: fs_mkdir の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | 作成するディレクトリのパス |

Table: fs_mkdir の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 絶対パス |
| `created` | boolean | 新規作成した場合に `true`、既存だった場合に `false` |

### fs_move

ファイルまたはディレクトリを移動・リネームします。  
ファイル システム (Windows ではドライブ) をまたぐ場合は、[`fs_copy`](#fs_copy) と同じ方法でコピーした後に移動元を削除します。  
コピーの前に空き容量を確かめ、コピーが取り消しや失敗で途中で終わった場合は、作ったものを削除して移動元を残します。  
コピーが完了した後の移動元の削除は、取り消しで止めません (移動先と移動元の両方が失われる状態を防ぐためです)。

Table: fs_move の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `source` | string | ○ | 移動元のパス |
| `destination` | string | ○ | 移動先のパス (親ディレクトリではなく移動後の完全パス) |
| `overwrite` | boolean | | 移動先に既存ファイルがある場合に上書きする (移動先がディレクトリの場合はエラー) |
| `make_dirs` | boolean | | 移動先の親ディレクトリが存在しない場合に作成する (権限は `fs_write` の `make_dirs` と同じ) |

Table: fs_move の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `source` | string | 移動元の絶対パス |
| `destination` | string | 移動先の絶対パス |
| `copied` | boolean | ファイル システムをまたぎコピーと削除で移動した場合に `true` |

`source` と `destination` は、どちらもリンクをたどらずに、書き込みとして検査します ([パスの検査](#パスの検査))。

### fs_copy

ファイルをコピーします。`recursive: true` を指定するとディレクトリを再帰的にコピーします。

Table: fs_copy の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `source` | string | ○ | コピー元のパス |
| `destination` | string | ○ | コピー先のパス (コピー後の完全パス) |
| `recursive` | boolean | | ディレクトリをコピーする場合に必須 |
| `overwrite` | boolean | | コピー先の既存ファイルを上書きする (ディレクトリ同士の場合は内容をマージする)。シンボリック リンクなどの扱いは表の下を参照 |
| `make_dirs` | boolean | | コピー先の親ディレクトリが存在しない場合に作成する (権限は `fs_write` の `make_dirs` と同じ) |

Table: fs_copy の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `source` | string | コピー元の絶対パス |
| `destination` | string | コピー先の絶対パス |
| `files` | integer | コピーしたファイル数 |
| `dirs` | integer | 作成したディレクトリ数 |
| `symlinks` | integer | 再作成したシンボリック リンク数 |
| `bytes` | integer | コピーした総バイト数 |

`source` は読み取りとして検査します。`destination` は、リンクをたどらずに、書き込みとして検査します ([パスの検査](#パスの検査))。  
ディレクトリのコピーで、`overwrite` によりコピー先の中の項目を置き換える場合も、置き換える項目のリンクはたどりません。

ファイルのパーミッションと更新時刻、ディレクトリのパーミッションを引き継ぎ (ディレクトリの更新時刻は引き継ぎません)、シンボリック リンクは同じリンク先を指すリンクとして再作成します。ディレクトリの中にある、通常ファイル・ディレクトリ・シンボリック リンク以外の特殊ファイルはスキップし、`source` 自体が特殊ファイルの場合はエラーにします。コピー先がコピー元ディレクトリの内部にある場合はエラーにします。

- Linux と macOS では、コピーするファイルと新しく作るディレクトリに、umask によらず、コピー元と同じパーミッション (所有者、グループ、その他の `rwx`) を設定します。厳しい umask (`077` など) を設定していても、コピー元で許可していれば、ほかのユーザーが読めるファイルとディレクトリができます。ディレクトリには、コピーに必要な所有者の権限 (`0700`) を加えます。すでにあるディレクトリと、`make_dirs` で作る親ディレクトリには適用しません。パーミッションを設定できないファイル システムでも、コピーはエラーにしません。
- `overwrite` の指定時、コピー先にあるシンボリック リンクは、リンク先へ書き込まず、リンクを削除してファイルに置き換えます。コピー先の同名の項目がファイルまたはシンボリック リンクで、コピー元がディレクトリの場合はエラーにします。
- コピーの前に、コピー元のファイルの合計の大きさとコピー先の空き容量を比べ、足りない場合は何も書かずにエラーにします。
- リクエストに `progressToken` がある場合は、コピーの間、`notifications/progress` を送ります。`progress` はコピーしたバイト数、`total` は事前に数えた通常ファイルの合計のバイト数、`message` はコピー中のファイルの名前 (パスの最後の要素) です。最初の通知はすぐに送り、続きは 1 秒に 1 回まで、コピーの完了時の通知は間隔にかかわらず送ります。失敗や取り消しで終わった場合は、完了の通知を送りません。
- 呼び出しの取り消しは、ファイルの間と、ファイルの書き込みの途中 (1 MiB ごと) で確かめます。
- 取り消しや失敗で途中で終わった場合は、この呼び出しで新しく作ったファイル、ディレクトリ、シンボリック リンクを、作った順の逆に削除します。
- `overwrite` で既存のファイルを置き換える場合は、同じディレクトリの一時ファイル (`.<名前>.backscratcher-tmp-<乱数>`) に書いてから名前を変えます。名前を変える前に止まった場合は、元のファイルが残ります。名前を変えた後のファイルは、途中で終わっても元に戻りません。

### fs_symlink

既存のディレクトリにシンボリック リンクを作成します。親ディレクトリがない場合はエラーになります。必要に応じて [`fs_mkdir`](#fs_mkdir) で先に作成してください。

Table: fs_symlink の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | 作成するリンクのパス |
| `target` | string | ○ | リンクに書き込む文字列。相対パスまたは絶対パスを `/` 区切りで指定する。Windows では `/` を `\` に変換する |
| `overwrite` | boolean | | `path` にあるファイルやリンクを削除してから作成する。省略時は既存の項目があるとエラー |

Table: fs_symlink の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 作成したリンクの絶対パス |
| `target` | string | リンクに書き込んだ文字列 (Windows では区切りの変換後) |
| `replaced` | boolean | 既存の項目を置き換えた場合だけ `true` |

- `path` がディレクトリの場合は `overwrite` にかかわらずエラーです。ディレクトリへのリンクはリンク自体を置き換えられます。
- `path` は、リンクをたどらずに、書き込みとして検査します ([パスの検査](#パスの検査))。`target` は検査しません。リンクをたどって書き込むときに、リンクを解決したパスを検査します。
- 既定の読み取り専用では公開せず、`--allow-write` で公開します。
- Windows では、接続先のユーザーに管理者の権限があるか、開発者モードが有効である必要があります。権限がない場合は OS のエラーにこの案内を添えて返します。

### fs_remove

ファイル、シンボリック リンク、ディレクトリを削除します。ファイル システムのルート (`/`、`C:\` 等) および `backscratcher` 実行ユーザーのホーム ディレクトリ自体の削除は拒否します。

Table: fs_remove の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | 削除対象のパス (シンボリック リンクはリンク自体を削除) |
| `recursive` | boolean | | 空でないディレクトリを削除する場合に必須 |
| `missing_ok` | boolean | | 対象が存在しない場合もエラーにしない |

`recursive` の削除は、項目ごとに呼び出しの取り消しを確かめます。取り消した場合は、それまでに削除した項目は戻りません。

`path` は、リンクをたどらずに、書き込みとして検査します ([パスの検査](#パスの検査))。  
そのため、許可の内に置かれ許可の外を指すリンクは、リンクだけを削除でき、リンク先は変わりません。許可の外に置かれたリンクは、許可の内を指していても削除できません。  
`recursive` でディレクトリを削除する場合は、そのディレクトリを検査し、中の項目は個別に検査しません。

Table: fs_remove の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 絶対パス |
| `removed` | boolean | 削除した場合に `true` (`missing_ok` で不在だった場合は `false`) |
| `type` | string | 削除した対象の種類 (`file`、`dir`、`symlink`、`other`) |

### fs_chmod

既存のファイルまたはディレクトリのモードを変えます。Windows では登録しません。

Table: fs_chmod の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | 対象のパス。シンボリック リンクの場合はリンク先のモードを変える |
| `perm` | string | ○ | 8 進のモード。`fs_write` の `perm` と同じ書式と範囲 (例: `0755`) |

Table: fs_chmod の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | 引数の絶対パス (シンボリック リンクでもリンク先ではなく引数のパス) |
| `mode` | string | 変更後のモード。`fs_stat` の `mode` と同じ書式 (例: `-rwxr-xr-x`)。シンボリック リンクではリンク先のモード |

- 対象が存在しない場合、およびシンボリック リンクのリンク先が存在しない場合はエラーです。
- 所有者とグループの変更、再帰的な変更、記号の書式 (`u+x`) はできません。
- `perm` が 8 進として解釈できない場合は `invalid perm` で始まるエラーになります。
- 既定の読み取り専用では公開せず、`--allow-write` で公開します。`--confirm destructive` の対象です。`path` は書き込みとして検査します ([パスの検査](#パスの検査))。呼び出しは操作ログに記録します。

```json
{"path": "/opt/tools/run.sh", "perm": "0755"}
```

### archive_list

`.tar`、`.tar.gz` (`.tgz`)、`.tar.bz2` (`.tbz2`、`.tbz`)、`.tar.zst` (`.tzst`)、`.tar.xz` (`.txz`)、`.zip` のアーカイブの項目を、展開せずに一覧します。ディスクには何も書きません。  
形式は拡張子で決め、拡張子で決められないときは内容で判定します。圧縮した tar は、拡張子の示す形式と内容が違う場合はエラーにします。  
変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: archive_list の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | アーカイブのパス (`.tar`、`.tar.gz`/`.tgz`、`.tar.bz2`/`.tbz2`/`.tbz`、`.tar.zst`/`.tzst`、`.tar.xz`/`.txz`、`.zip`) |
| `glob` | string | | 一致する項目だけを返す。`/` を含まないパターンは基本名 (`*.log`)、`/` を含むパターンは項目名の全体 (`logs/**/*.txt`) に一致する ([glob](#glob)) |
| `max_entries` | integer | | 最大取得件数 (省略時は `1000`、上限は `10000`。超えるとエラー) |
| `offset` | integer | | 読み飛ばす件数 (前回の `next_offset` を渡すと続きを返す) |

Table: archive_list の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path` | string | アーカイブのパス |
| `format` | string | `tar`、`tar.gz`、`tar.bz2`、`tar.zst`、`tar.xz`、`zip` |
| `entries` | object[] | 項目の配列 (`name`、`type` [`file`/`dir`/`symlink`/`hardlink`/`other`]、`size` [展開後のバイト数]、`compressed_size` [zip のみ]、`mode`、`mod_time`、`link_target`) |
| `total_entries` | integer | アーカイブ全体で `glob` に一致する項目数 (`incomplete` のときは数えた分) |
| `truncated` | boolean | `max_entries` または出力の上限で打ち切った場合に `true` |
| `next_offset` | integer | 打ち切った場合の続きの位置 |
| `incomplete` | boolean | アーカイブを最後まで読めなかった場合 (破損、または圧縮した tar の展開後が 1 GiB を超える場合) に `true`。理由は `warnings` |
| `warnings` | string[] | 警告 |

- `name` は、アーカイブに保存されている名前のままです。`../` や絶対パスを含む場合があります。何も展開しないため、項目名によるパスの逸脱は起きません。
- 全 OS で動作します。`path` は読み取りとして検査します ([パスの検査](#パスの検査))。

```json
{"path": "/var/backups/logs.tar.gz", "glob": "**/*.log", "max_entries": 100}
```

### archive_read

アーカイブ内の 1 つのファイル (`entry`)、または単独の `.gz`・`.bz2`・`.zst`・`.xz` ファイル (`entry` なし) を、展開せずに行単位で読み取るか、正規表現で検索します。ディレクトリとシンボリック リンクの項目はたどりません。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: archive_read の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ○ | アーカイブ (`.tar`、`.tar.gz`、`.tgz`、`.tar.bz2`、`.tbz2`、`.tbz`、`.tar.zst`、`.tzst`、`.tar.xz`、`.txz`、`.zip`) または単独の `.gz`・`.bz2`・`.zst`・`.xz` ファイル |
| `entry` | string | | [`archive_list`](#archive_list) が返す項目名 (先頭の `./` は無視する)。アーカイブでは必須、単独の圧縮ファイルでは省略 |
| `line_start` | integer | | 開始行 (1 始まり、省略時は `1`)。`grep` 指定時は検索を始める行。`tail_lines` との併用はエラー |
| `max_lines` | integer | | 返す行数。`grep` 指定時は一致した行数 (省略時は `2000`、上限は `100000`。超えるとエラー) |
| `tail_lines` | integer | | 末尾の `N` 行を返す (上限は `10000`。超えるとエラー)。項目の全体が `max_decompressed_bytes` に収まる必要がある。`grep` 指定時はその行だけを検索する。`line_start` との併用はエラー |
| `line_numbers` | boolean | | 各行の先頭に行番号とタブを付ける (`fs_edit` に渡す前に取り除く) |
| `grep` | string | | 一致する行だけを `matches` に返す正規表現 (Go RE2) |
| `case_sensitive` | boolean | | `grep` で大文字と小文字を区別する (省略時は区別しない) |
| `charset` | string | | 文字コード (省略時は `auto`、[文字コードの指定](#文字コードの指定)) |
| `max_decompressed_bytes` | integer | | この展開バイト数で展開を止める (省略時は 32 MiB、上限は 64 MiB。超えるとエラー)。展開すると極端に大きくなる zip や圧縮ファイル (zip 爆弾など) への対策 |

Table: archive_read の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path`、`entry` | string | 指定したパスと項目名 |
| `content` | string | 読み取った行 (各行は改行で終わる。`grep` 指定時は返さない) |
| `matches` | object[] | `grep` 指定時の一致行 (`line`、`text`) |
| `line_start` | integer | 返した先頭の行番号 |
| `lines_returned` | integer | 返した行数 |
| `eof` | boolean | 項目の末尾まで読んだ場合に `true` |
| `truncated` | boolean | 出力の上限または `max_decompressed_bytes` で打ち切った場合に `true` |
| `next_line_start` | integer | 続きを読む行 (`line_start` に渡す。続きがある場合のみ) |
| `charset` | string | テキストを読んだ文字コード |
| `decompressed_bytes` | integer | この呼び出しで展開した項目のバイト数 |
| `warning` | string | 警告 |

- 展開は `max_decompressed_bytes` で止まります。それを超える項目は、そこまでを返して `truncated` を `true` にします。行の途中で止まった場合は、その行の途中までを返し、`next_line_start` をその行の番号にします。`max_decompressed_bytes` を増やしてそこから読むと、行の全体を返します。同じ値のまま `next_line_start` から読んでも、同じ位置で止まるため先へ進めません。`tail_lines` 指定時は、途中までを返さず、エラーにします。
- 圧縮形式の判定は、アーカイブでは拡張子、拡張子のない単独のファイルでは先頭のバイトです。単独の圧縮ファイルは、拡張子の示す形式と内容が違う場合にエラーにします。
- zstd はウィンドウの大きさ、xz は辞書の大きさが 64 MiB を超える入力をエラーにします。zstd の展開は 1 つの goroutine で行います。
- 全 OS で動作します。`path` は読み取りとして検査します ([パスの検査](#パスの検査))。

```json
{"path": "/var/backups/logs.tar.gz", "entry": "app/error.log", "tail_lines": 100}
```

```json
{"path": "/var/log/app.log.1.gz", "grep": "ERROR|FATAL"}
```

## 検索

`search_grep`、`search_find`、`fs_manifest` は指定ディレクトリ配下を名前順で再帰走査します。

- `path` がディレクトリへのシンボリック リンク (Windows ではジャンクションも) の場合は、`path` だけをたどってリンク先のディレクトリを走査します。結果のパスは `path` を基準とします (例: `/var/www/current -> releases/42` の `path` に `/var/www/current` を指定すると、`/var/www/current/app.js` を返します)。
- `path` より下のシンボリック リンクはたどりません。
- 権限不足等で読み取れなかった項目はスキップし、件数を `skipped` に返します。
- 結果のパスは引数の `path` を基準とした形式で返します (`path` が相対パスなら結果も相対パス)。

`exclude_dirs` は、名前が一致するディレクトリには降りません。検索の起点そのものは除外しません (`path` が `.git` や `.git/hooks` のように、除外する名前そのもの、またはその中である場合を含みます)。起点より下には、次の表を適用します。

Table: exclude_dirs の規則

| 呼び出し | 除外するディレクトリ名 |
|---|---|
| `exclude_dirs` を省く | `.git`、`.hg`、`.svn` |
| `exclude_dirs: ["node_modules"]` (空でない配列) | `.git`、`.hg`、`.svn` と、指定した名前 |
| `exclude_dirs: []` (空の配列) | なし |
| `path: ".git"`、`path: ".git/hooks"` (起点が除外する名前、またはその中) | 起点そのものは除外しない。起点より下には上の 3 行を適用する |

既定で除外されるディレクトリ (`.git`、`.hg`、`.svn`) の中を検索するには、`path` をそのディレクトリにするか、`exclude_dirs: []` を渡します。

### glob

`search_grep`・`fs_manifest` の `include`、`search_grep` と `search_find` の `exclude`、および `search_find` の `pattern` で使用する glob 構文は次のとおりです (Windows では大文字・小文字を区別せず、`\` も区切りとして扱います)。

Table: glob の構文

| 書式 | 意味 |
|---|---|
| `/` を含まない (`*.go`) | ベース名 (パスの末尾要素) と照合 |
| `/` を含む (`src/**/*.ts`) | `path` からの相対パス (`/` 区切り、先頭の `./` は無視) と照合 |
| `*`、`?` | 単一パス要素内の任意文字列・任意 1 文字 |
| `**` | 0 個以上のディレクトリ階層 (`**/test/*.py`) |
| `[abc]`、`[a-z]` | 文字クラス |
| `{a,b}` | いずれかの文字列 (`*.{yml,yaml}`、入れ子不可) |

`exclude` は、この glob の配列です。一致したファイルは飛ばし、一致したディレクトリは配下ごと飛ばします。  
検索の起点そのものは除外しません。`include` または `search_find` の `pattern` と `exclude` の両方に一致する項目も飛ばします。  
書式が違う場合は `exclude:` で始まるエラーを返します。`fs_manifest` に `exclude` はありません。

### search_grep

ファイル内容を正規表現またはリテラル文字列で検索します。

Table: search_grep の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `pattern` | string | ○ | 正規表現 ([RE2 構文](https://github.com/google/re2/wiki/Syntax)、後方参照・先読みは非対応) |
| `path` | string | | 検索対象のディレクトリまたはファイル (省略時は作業ディレクトリ) |
| `include` | string | | 対象ファイルの [glob](#glob) (例: `*.go`、`src/**/*.ts`) |
| `exclude` | string[] | | 除外する [glob](#glob) の配列 (書式は `include` と同じ。一致したファイルは飛ばし、一致したディレクトリは配下ごと飛ばす。`include` と両方に一致する項目も飛ばす。起点そのものは除外しない) |
| `exclude_dirs` | string[] | | 追加で除外するディレクトリ名 (既定の `.git`、`.hg`、`.svn` に加える。`[]` は何も除外しない。規則は [検索](#検索) の「exclude_dirs の規則」の表を参照) |
| `gitignore` | boolean | | `.gitignore` 対象を除外する (省略時は `true`、[.gitignore の扱い](#gitignore-の扱い)) |
| `ignore_case` | boolean | | 大文字・小文字を区別しない |
| `literal` | boolean | | `pattern` をメタ文字なしの固定文字列として検索する |
| `invert_match` | boolean | | `pattern` に一致しない行を返す (`grep -v`。`multiline` との併用はエラー) |
| `max_line_bytes` | integer | | 返す行テキストの最大バイト数。超える行は切り詰める (省略時は `500`、上限は出力の上限の半分で最大 1 MiB。超えるとエラー) |
| `output_mode` | string | | `content` (既定、一致行と前後行)、`files` (一致ファイル パスのみ)、`count` (ファイル別一致行数) |
| `context` | integer | | `content` モードで一致行の前後に含める行数 (`grep -C`、上限は `50`。超えるとエラー) |
| `before`、`after` | integer | | 一致行の前・後に含める行数 (`context` より優先、`grep -B` / `-A`、上限は `50`。超えるとエラー) |
| `max_matches` | integer | | 最大取得件数 (`content` は一致行数、`files`・`count` はファイル数。省略時は `200`、上限は `2000`。超えるとエラー) |
| `offset` | integer | | 読み飛ばす件数 (前回の `next_offset` を渡すと、先頭から読み直して続きを返す)。`cursor` と同時に指定するとエラー |
| `cursor` | string | | 前回の `next_cursor`。ほかの引数を前回と同じにして渡すと、前のファイルを読まずに続きを返す。`offset` と同時に指定するとエラー |
| `group_by_file` | boolean | | `content` モードの結果を、ファイルごとにまとめて `files` に返す (`matches` は出力しない)。`content` 以外の `output_mode` との併用はエラー |
| `max_file_bytes` | integer | | このサイズを超えるファイルをスキップする (省略時は 10 MiB。`multiline` のときの上限は 32 MiB で、超えるとエラー) |
| `charset` | string | | ファイルの文字コード (省略時は `auto`) |
| `multiline` | boolean | | 複数行にまたがるパターンをファイル全体に対して照合する |

Table: search_grep の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `matches` | object[] | `content` モード時の一致配列 (`path`、`line`、`end_line` [`multiline` 時]、`text` [最大 `max_line_bytes` バイト、既定 500]、`before`、`after`、`charset`) |
| `files` | object[] | `files`・`count` モード時の一致ファイル配列 (`path`、`count`)。`group_by_file` では、ファイルごとの配列 (`path`、`charset`、`matches` [`line`、`end_line`、`text`、`before`、`after`]) |
| `files_scanned` | integer | 開いてテキストとして検索したファイル数 (スキップしたバイナリ ファイルと読み取れなかった項目は含めない) |
| `files_matched` | integer | 一致があったファイル数 |
| `skipped` | integer | 読み取れなかった項目数とスキップしたバイナリ ファイル数 (`files_scanned` に数えない) |
| `skipped_large` | integer | サイズ上限超過でスキップしたファイル数 |
| `long_line_files` | integer | 1 MiB を超える行があり、その行の 1 MiB より後ろを照合しなかったファイル数 (0 の場合は省略。`multiline` では数えない) |
| `truncated` | boolean | `max_matches` または出力の上限で打ち切った場合に `true` |
| `next_offset` | integer | 打ち切った場合の続きの位置 |
| `next_cursor` | string | 打ち切った場合の続きを指す不透明な文字列。最後に返した結果の位置を保持する |

通常ファイル以外、先頭 8000 バイトに NUL を含むバイナリ ファイル (`charset` に UTF-16 を指定した場合と、`auto` で BOM または内容から UTF-16 と判定した場合を除く)、`max_file_bytes` 超過ファイル、および `gitignore: true` 時の無視対象ファイルはスキップします。  
1 MiB を超える行は、先頭の 1 MiB だけで照合し、残りを破棄して次の行から検索を続けます (該当するファイルの数を `long_line_files` に返します)。`multiline: true` では、この制限はなく、ファイル全体を照合します。

`context`、`before`、`after` を指定した場合、隣り合う一致の前後行が重なるときは、各行を 1 回だけ返します (先の一致が返した行を、次の一致の `before` に重ねて返しません)。

検索が長引くときは、MCP クライアントが進行状況トークンを渡していれば、進行状況通知で検索したファイル数と一致したファイル数を知らせます。

#### 続きの取得 (cursor)

結果を打ち切ると、`next_offset` と `next_cursor` を返します。`next_cursor` を `cursor` に渡すと、最後に返した結果の次から続きを返します。`offset` は先頭から読み直しますが、`cursor` は、そのパスより前のファイルを開きません (ディレクトリの一覧は読みます)。

- `cursor` は、最後に返した結果のファイルのパス、`content` モードではそのファイルの中の行、検索の条件の要約値を持ちます。`files` と `count` では、そのパスの次のファイルから続けます。
- 走査は名前順 (ディレクトリごとに名前を並べる順) です。`cursor` の後でファイルが増減しても、この順でパスの位置を決め直して続けます。`cursor` のパスが消えていれば、その次のパスから読みます。
- `max_matches`、`offset`、`cursor`、`group_by_file` を除く引数 (`pattern`、`path`、絞り込み、`output_mode`、`context` など) が `cursor` を作った呼び出しと違うと、エラーです。壊れた `cursor` もエラーです。
- `group_by_file` の `max_matches` は、一致行の数で数えます。ページの終わりがファイルの途中になることがあり、続きは同じファイルから始まります。

```json
{"pattern": "TODO", "path": "/srv/app", "max_matches": 100, "group_by_file": true}
```

#### 複数の行にまたがる検索 (multiline)

`multiline: true` 指定時はファイル全体を UTF-8 に変換し、RE2 の `(?sm)` モード (`.` が改行にも一致、`^`・`$` が各行頭・行末に一致) で照合します。  
一致ごとに開始行 (`line`)、終了行 (`end_line`)、一致テキスト (`text`、最大 `max_line_bytes` バイト、既定 500) を返します (空文字一致は除外、32 MiB 超過ファイルは `skipped_large` に計上)。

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

深い階層の規則および同一ファイル内の後方の行が優先されます。  
`!pattern` による否定、`pattern/` によるディレクトリ限定、`**` に対応します。  
無視されたディレクトリ自体には降りないため、その内部のファイルを `!` で復活させることはできません。

### search_find

ファイル名または相対パスが [glob](#glob) に一致する項目を検索します。

Table: search_find の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `pattern` | string | | glob パターン (省略時は全項目) |
| `path` | string | | 検索起点ディレクトリ (省略時は作業ディレクトリ) |
| `type` | string | | `file` (シンボリック リンクなどを含む、ディレクトリ以外のすべての項目)、`dir`、または省略 (両方)。`entries` の `type` の `file` (通常ファイルだけ) とは範囲が違う |
| `exclude` | string[] | | 除外する [glob](#glob) の配列 (書式は `pattern` と同じ。一致したファイルは飛ばし、一致したディレクトリは配下ごと飛ばす。`pattern` と両方に一致する項目も飛ばす。起点そのものは除外しない) |
| `exclude_dirs` | string[] | | 追加で除外するディレクトリ名 (既定の `.git`、`.hg`、`.svn` に加える。`[]` は何も除外しない。規則は [検索](#検索) の「exclude_dirs の規則」の表を参照) |
| `gitignore` | boolean | | `.gitignore` 対象を除外する (省略時は `true`) |
| `details` | boolean | | `true` のとき `entries` を返し、`paths` は空の配列にする (省略時は `false`) |
| `sort` | string | | `path` (既定、走査順) または `mtime` (更新日時の新しい順、走査順で先頭の 10 万件が対象) |
| `max_results` | integer | | 最大取得件数 (省略時は `1000`、上限は `10000`。超えるとエラー) |
| `cursor` | string | | 前回の `next_cursor`。0 以外の `offset` と併用不可 |
| `offset` | integer | | 読み飛ばす件数 (`mtime` ソート時はソート後の位置。前回の `next_offset` を渡すと続きを返す) |

Table: search_find の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `paths` | string[] | 一致したパスの配列 (`path` 自体は含めない)。`details: true` のときは空の配列 |
| `entries` | object[] | `details: true` のときの一致項目 (`path`、`type`、`size`、`mode`、`mod_time`)。書式は [`fs_list`](#fs_list) の項目と同じで、`name` の代わりに `path` (`paths` と同じ表記)。情報を読めなかった項目は含めず `skipped` に数える。省略時と `false` では出力しない |
| `skipped` | integer | 読み取れなかった項目数 (`details: true` では、情報を読めなかった一致項目も含む) |
| `truncated` | boolean | `max_results`、出力の上限、または `mtime` ソート時の 10 万件上限で打ち切った場合に `true` |
| `page_limit_reason` | string | 件数 (`items`) または出力量 (`bytes`) |
| `next_cursor` | string | 同じ条件で続けるための値 |
| `cursor_warning` | string | 再開点の変化を検出すると `position_changed` |
| `candidates_truncated` | boolean | `mtime` で 10 万件を超える候補を除外した場合に `true` |
| `next_offset` | integer | `max_results` または出力の上限で打ち切った場合の続きの位置 |

`details: true` のときも並べ替えと件数の上限は同じです。出力のバイト数の上限を `entries` に適用するため、続きの位置が変わる場合があります。

## 差分の確認

### fs_manifest

指定ディレクトリ配下の通常ファイル (または単一ファイル) の相対パス、サイズ、パーミッション、SHA-256 ハッシュ、更新時刻の一覧と、配下のディレクトリ、シンボリック リンク、それ以外の特殊な項目の一覧を返します。接続元のソース ツリーとハッシュを比較し、差分ファイルのみを特定する用途や、ファイルのないディレクトリを含めてツリーを写す用途に使用します。

Table: fs_manifest の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | | 基準ディレクトリまたは単一ファイル (省略時は作業ディレクトリ) |
| `include` | string | | 対象ファイルの [glob](#glob) |
| `exclude_dirs` | string[] | | 追加で除外するディレクトリ名 (既定の `.git`、`.hg`、`.svn` に加える。`[]` は何も除外しない。規則は [検索](#検索) の「exclude_dirs の規則」の表を参照) |
| `max_files` | integer | | 最大取得件数。ファイル、ディレクトリ、シンボリック リンク、`others` の項目を合わせて数える (`include` を指定した場合はファイルだけ)。省略時は `2000`、上限は `20000`。超えるとエラー |
| `cursor` | string | | 前回の `next_cursor`。0 以外の `offset` と併用不可 |
| `offset` | integer | | 読み飛ばす件数。`max_files` と同じく数える (前回の `next_offset` を渡すと続きを返す) |

Table: fs_manifest の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `root` | string | 基準ディレクトリの絶対パス |
| `files` | object[] | ファイル情報の配列 (`path` [常に `/` 区切り]、`size`、`mode` [8 進数文字列]、`sha256` [小文字 16 進数]、`mod_time` [RFC 3339 の UTC。秒の小数部がある場合は付ける]) |
| `dirs` | string[] | 基準ディレクトリより下のディレクトリの、基準ディレクトリからの相対パス (常に `/` 区切り)。基準ディレクトリ自身は含めない |
| `links` | object[] | 基準ディレクトリより下のシンボリック リンクの配列。`path` は基準ディレクトリからの相対パス、`target` はリンクの文字列 (どちらも `/` 区切り) |
| `others` | string[] | 基準ディレクトリより下の、通常のファイル、ディレクトリ、シンボリック リンクのどれでもない項目 (FIFO、ソケット、デバイス、Windows のジャンクション) の、基準ディレクトリからの相対パス (常に `/` 区切り) |
| `skipped` | integer | 読み取れなかった項目数 |
| `truncated` | boolean | `max_files` または出力の上限で打ち切った場合に `true` |
| `page_limit_reason` | string | 件数 (`items`) または出力量 (`bytes`) |
| `next_cursor` | string | 同じ条件で続けるための値 |
| `cursor_warning` | string | 再開点の変化を検出すると `position_changed` |
| `next_offset` | integer | 打ち切った場合の続きの位置 |

走査で入ったディレクトリは `dirs` に、たどらずに読み取ったシンボリック リンクは `links` に入ります。  
`exclude_dirs` は一致するディレクトリとその配下を除外します。同名のリンクは除外しません。  
Windows のジャンクションなど、シンボリック リンク以外の再解析ポイントは `links` に含めず、`others` に入れます。`others` の項目は、読み取らず、たどりません。リンクの文字列を読めない場合は `skipped` に数えます。

ファイル、ディレクトリ、シンボリック リンク、`others` の項目を走査順に並べ、`max_files`、出力の上限、`offset`、`next_offset` にまとめて数えます。  
`truncated` が `true` の場合は、4 つの配列の続きを `offset` に `next_offset` を渡して取得します。  
`include` を指定した場合と `path` がファイルの場合は、`dirs`、`links`、`others` は空の配列で、ファイルだけを数えます。

`fs_manifest` の `mod_time` は UTC で、秒の小数部がある場合は付けて返します。一方、`fs_stat` と `fs_list` の `mod_time` は、接続先のタイム ゾーンで秒までを返します。

### fs_diff

2 つのテキスト ファイルを比較し、unified diff を返します。何も書き込みません。変更には [`fs_edit`](#fs_edit) を使います。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: fs_diff の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path_a` | string | ○ | 1 つ目 (旧) のファイル |
| `path_b` | string | ○ | 2 つ目 (新) のファイル |
| `context_lines` | integer | | 各変更の前後に付ける行数 (省略時は `3`、上限は `50`。超えるとエラー) |
| `ignore_whitespace` | boolean | | 行頭・行末・連続する空白とタブ、改行コードの違いを無視する |
| `charset` | string | | 両方のファイルの文字コード (省略時は `auto`、[文字コードの指定](#文字コードの指定)) |
| `max_bytes` | integer | | 返す差分の最大バイト数 (省略時と上限は出力の上限。超えるとエラー)。先頭のファイル名の 2 行は、これを超えても返す |

Table: fs_diff の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `path_a`、`path_b` | string | 指定したパス |
| `identical` | boolean | 差がない場合に `true` (`ignore_whitespace` 指定時は、空白以外に差がない場合) |
| `diff` | string | unified diff (差がない場合は空) |
| `hunks` | integer | `diff` に含まれるハンク数 (差分の行を 1 行も返せない場合は `0`) |
| `truncated` | boolean | `max_bytes` で、ハンクの境界 (最初のハンクだけで上限を超える場合は、行の境界) で打ち切った場合に `true` |
| `approximate` | boolean | 差が大きく、最小の差分ではなく、異なる範囲をまとめて置き換える差分にした場合に `true` |

- 各ファイルの上限は 32 MiB、行数の上限は 200 万行です。先頭 8000 バイトに NUL バイトを含むファイルは、バイナリとして拒否します (`charset` に UTF-16 を指定した場合と、`auto` で BOM または内容から UTF-16 と判定した場合を除く)。
- 末尾に改行がない最終行は、`\ No newline at end of file` で示します。`ignore_whitespace` 指定時は、末尾の改行の有無を差とみなしません。
- 全 OS で動作します。`path_a` と `path_b` は、どちらも読み取りのパスとして検査します ([パスの検査](#パスの検査))。

```json
{"path_a": "/etc/app/config.yml.orig", "path_b": "/etc/app/config.yml", "context_lines": 5}
```

## 特権実行

### exec_sudo

Linux の接続先で `sudo` 経由のコマンドを実行します (Windows では公開されません)。出力スキーマは [`exec_run`](#exec_run) と同一です。

Table: exec_sudo の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `command` | string | ○ | 実行するコマンド ライン |
| `user` | string | | 実行ユーザー (省略時は `root`) |
| `cwd` | string | | 作業ディレクトリ |
| `stdin` | string | | コマンドの標準入力へ渡すテキスト |
| `password` | string | | `sudo` パスワード (`sudo` が要求した場合のみ askpass 経由で渡す) |
| `timeout_sec` | integer | | タイムアウト秒数 (省略時は `--timeout`、上限は `--max-timeout`。超えるとエラー) |
| `output_charset`、`stdin_charset` | string | | 入出力の文字コード ([`exec_run`](#exec_run) と同じ) |

`password` 省略時は `sudo -n [-u <user>] -- sh -c '<command>'` を実行します。  
パスワードが必要な設定の場合はエラー終了し、`stderr` にメッセージが返ります。  
特定コマンドのみを `NOPASSWD` で許可している環境では、`exec_sudo` ではなく `exec_run` の `argv` で `sudo -n` を直接呼び出してください ([運用ガイド](operations.md#sudo-の設定) を参照)。

`--max-exec` の上限に達しているときは、[`exec_run`](#exec_run) と同じく、待たずに `too many running commands (16/16, --max-exec); wait for one to finish` のエラーを返します。  
数の意味と、実行中のジョブがあるときの続きは [`exec_run`](#exec_run) のとおりです。

`exec_run` で `sudo -n` を直接呼び出す例:

```json
{"argv": ["sudo", "-n", "/usr/bin/systemctl", "restart", "nginx"]}
```

#### パスワードを渡す場合

`password` 指定時は、`backscratcher` 自身を `SUDO_ASKPASS` ヘルパーとして `sudo -A [-u <user>] -- sh -c '<command>'` を実行します。

1. 呼び出しごとに権限 `0700` の一時ディレクトリと権限 `0600` の名前付きパイプ (FIFO) を作成します。パスワードはあらかじめ書き込まず、`sudo` が問い合わせるたびに 1 行ずつ渡します (最大 3 回)。
2. `SUDO_ASKPASS` に `backscratcher` のパス、`BACKSCRATCHER_ASKPASS` に FIFO のパスを設定して `sudo` を起動します (環境変数自体にはパスワードを含めません)。
3. `sudo` がパスワードを要求したときのみヘルパーが起動して FIFO から 1 行読み取って返します。FIFO と一時ディレクトリは、コマンドの終了後 (時間切れや取り消しの場合は、その終了処理の後) に削除します。

これにより `NOPASSWD` 環境や認証キャッシュ有効時でも、実行コマンドの標準入力にパスワードが混入しません。操作ログには `password: "<redacted>"` と記録され、出力 (`stdout`、`stderr`) にパスワード文字列が含まれた場合も `--redact` の有無にかかわらず `[REDACTED]` に置換されます。

## 環境情報

### sys_get_info

接続先の環境情報、公開ツール グループ、適用中のポリシー制限を返します。`sample_ms` を指定すると、ホスト全体の CPU 使用率の内訳も返します。

Table: sys_get_info の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `sample_ms` | integer | | `cpu_usage` を計測する時間 (ミリ秒)。省略または `0` では計測しない。詳細は [計測の引数 sample_ms](#計測の引数-sample_ms) |

Table: sys_get_info の出力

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
| `capabilities` | object | 接続先でのツール別の公開状態と条件 |
| `restrictions` | string[] | 適用中の制限一覧 (`項目: 値`、制限がない場合は省略) |
| `deny_private` | boolean | `--deny-private` が有効なときだけ `true`。無効なときはこのキーはない |
| `permit_proxy`、`proxy_url_file` | boolean、string | クライアント経由 HTTP プロキシの有効状態と認証 URL ファイルのパス |
| `remote_dns`、`remote_dns_library`、`remote_dns_socket` | boolean、string、string | DNS 中継の有効状態とセッション専用アダプター・ソケットのパス |
| `remote_dns_listen` | string | DNS サーバーの待ち受けアドレス (`--remote-dns-listen` 指定時のみ) |
| `remote_dns_adapter_error` | string | Linux の接続先でアダプターを使っていない理由 (アダプターを用意できない場合だけ。`--remote-dns-require` を指定した場合は起動時にエラーで停止する) |
| `remote_dns_inactive` | boolean | アダプターがなく `--remote-dns-listen` もないため、remote-dns が何も中継していない (`true` のときだけ出力) |
| `remote_dns_fallback` | boolean | 接続元が「名前がない」と答えた名前を接続先の名前解決で引く (`--remote-dns-fallback` 指定時のみ `true` として出力) |
| `session_env` | object | `env_init` が公開されている場合、または `--init-command` が指定されている場合の状態 (`state`: `initializing`、`ready`、`failed`。`source`: `startup`、`env_init`)、初期化の有無 (`initialized`)、シェル (`shell`)、初期化の時刻 (`initialized_at`、RFC 3339)、追加・変更・削除された名前 (`added`、`changed`、`removed`。値は含まない) |
| `remote_dns_configured` | string[] | `--remote-dns-configure` が行った OS の設定の変更 (Windows: NRPT 規則など。Linux: `/etc/resolv.conf` の書き換え。終了時に元へ戻す) |
| `permit_forward_local`、`permit_forward_remote` | boolean | 接続先で許可されたポート転送の方向 (`--permit-forward-local`、`--permit-forward-remote`) |
| `remote_forwards` | object[] | 接続先で待ち受け中のリモート転送 (`forward_id`、`address`)。待ち受けがない場合は省略 |
| `os_distro` | string | Linux: `/etc/os-release` の `PRETTY_NAME`。Windows: 製品名とビルド |
| `kernel` | string | Linux: `uname -sr` 相当。Windows: NT のバージョンとビルド |
| `uptime_sec` | integer | 起動からの秒数 |
| `now`、`timezone` | string | 接続先の現在時刻 (RFC 3339) と、タイム ゾーン名と UTC からのずれ (例: `JST (+09:00)`) |
| `load_avg` | number[] | Linux: 1、5、15 分のロード アベレージ |
| `memory` | object | 物理メモリとスワップ (`total_bytes`、`available_bytes`、`used_bytes`、`swap_total_bytes`、`swap_free_bytes`。Linux と Windows) |
| `cgroup_memory_limit_bytes` | integer | Linux: `/sys/fs/cgroup` の最上位のメモリ上限 (コンテナーの中では、通常はそのコンテナーの上限。有限で、ホストのメモリより小さい場合のみ)。プロセスが属する cgroup の上限は `cgroup.memory_max_bytes` で確認する |
| `cpu_usage` | object | `sample_ms` を指定した場合のホスト全体の CPU 使用率の内訳 (Linux、Windows)。[cpu_usage](#cpu_usage) を参照 |
| `sampled_ms` | integer | `cpu_usage` を計測した実際の時間 (ミリ秒)。`cpu_usage` があるときのみ |
| `cgroup` | object | Linux: このプロセスが属する cgroup の使用量と上限。[cgroup](#cgroup) を参照 |

`os_distro` 以降の項目は、OS が値を提供しない場合や、権限不足で値を取得できない場合は省略します。macOS では `now` と `timezone` のみ返します。

#### cpu_usage

値はすべての CPU を合わせた時間に対する割合 (%) で、小数第 1 位に丸めます。`sample_ms` を指定しない場合や、読み取れない OS では `cpu_usage` を省略します。

Table: cpu_usage の項目

| 項目 | 内容 | Linux (`/proc/stat` の `cpu` 行) | Windows (`GetSystemTimes`) |
|---|---|---|---|
| `user_percent` | ユーザー モードの時間 | `user` + `nice` | user |
| `system_percent` | カーネルの時間 | `system` + `irq` + `softirq` | kernel − idle |
| `iowait_percent` | I/O の完了待ちの時間 | `iowait` | 省略 |
| `steal_percent` | ハイパーバイザーに取られた時間 | `steal` | 省略 |
| `idle_percent` | 空きの時間 | `idle` | idle |
| `busy_percent` | 使われていた時間 | 100 − `idle_percent` − `iowait_percent` | 100 − `idle_percent` |

- Linux の `guest` と `guest_nice` は `user` と `nice` に含まれているため、二重に数えません。
- `/proc/stat` の列が少ない古いカーネルでは、ない列を 0 として扱い、その項目 (`iowait_percent`、`steal_percent`) を省略します。

#### cgroup

Linux で、このプロセスが属する cgroup の使用量、OOM の回数、CPU とプロセス数の上限を返します。計測は不要で、常に返します。

Table: cgroup の項目

| 項目 | 内容 | cgroup v2 | cgroup v1 |
|---|---|---|---|
| `version` | `v2`、`v1`、`hybrid` (v1 のコントローラーと v2 の階層が混在) | | |
| `path` | このプロセスが属する cgroup の位置 | `/proc/self/cgroup` の `0::` の行 | `memory` コントローラーの行 |
| `memory_current_bytes` | メモリの使用量 | `memory.current` | `memory.usage_in_bytes` |
| `memory_max_bytes` | メモリの上限 (有限のとき) | `memory.max` | `memory.limit_in_bytes` |
| `oom_events` | メモリの上限に達し、割り当てに失敗しそうになった回数 | `memory.events` の `oom` | 省略 |
| `oom_kill_events` | OOM で終了させられたプロセスの数 | `memory.events` の `oom_kill` | `memory.oom_control` の `oom_kill` (カーネル 4.13 以降) |
| `cpu_limit` | CPU 何個分まで使えるか (有限のとき) | `cpu.max` の quota ÷ period | `cpu.cfs_quota_us` ÷ `cpu.cfs_period_us` |
| `cpu_throttled_count`、`cpu_throttled_ms` | CPU の上限で止められた回数と時間 | `cpu.stat` の `nr_throttled`、`throttled_usec` | `cpu.stat` の `nr_throttled`、`throttled_time` (ns) |
| `pids_current`、`pids_max` | プロセス数と上限 (上限は有限のとき) | `pids.current`、`pids.max` | 同じ名前のファイル |

値は次の順で決めます。

1. `/proc/self/mountinfo` から、`cgroup2` のマウントと、`cgroup` (v1) のマウントごとのコントローラーを調べ、`version` を決めます。
2. `/proc/self/cgroup` から、このプロセスの位置 (`path`) を調べます。マウントの下にその位置がない場合 (cgroup namespace のないコンテナーなど) は、マウントの最上位を使います。
3. 上限 (`memory_max_bytes`、`cpu_limit`、`pids_max`) は、その位置からマウントの最上位まで上の階層をたどり、最も小さい有限の値を返します。使用量と回数は、その位置の値を返します。
4. 読めないファイル、ないコントローラー、解釈できない値は、その項目だけを省略します。何も読めなければ `cgroup` 自体を省略します。

Windows とそのほかの OS では、`cgroup` を省略します。

### 計測の引数 sample_ms

`sys_get_info`、`proc_list`、`proc_inspect`、`disk_list`、`net_list_interfaces` は、整数の引数 `sample_ms` で、割合や速度を計測できます。

- 省略または `0` のときは計測せず、すぐに答えます。
- 指定できる値は `100` から `5000` です。範囲外の値は `sample_ms must be 0 or between 100 and 5000` のエラーです。
- 計測は、1 回目の読み取り、`sample_ms` ミリ秒の待機、2 回目の読み取りの順に行い、差を実際に経過した時間 (単調時計) で割ります。呼び出しは、その時間だけ待ってから答えます。
- 待っている間に呼び出しが取り消された場合は、取り消しのエラーで終わります。
- 計測した出力には、実際の計測時間を `sampled_ms` (ミリ秒) で付けます。
- 割合と速度は、小数第 1 位に丸めます。

## ネットワーク

ネットワーク ツールはすべて接続先マシンから通信を発信します (`localhost` は接続先自身を指します)。宛先は [`--allow-host`](reference.md#ネットワークの宛先---allow-host) で制限できます。

### net_request_http

HTTP / HTTPS リクエストを送信し、ステータス、ヘッダー、レスポンス本文を返します。

Table: net_request_http の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `url` | string | ○ | リクエスト URL (`http` または `https`) |
| `method` | string | | HTTP メソッド (省略時は `GET`) |
| `headers` | object | | リクエスト ヘッダー (`Host` も指定可能) |
| `body` | string | | リクエスト本文 (`body_file` と排他) |
| `body_encoding` | string | | `text` (既定、UTF-8) または `base64` |
| `body_file` | string | | リクエスト本文として送信する接続先ファイルのパス |
| `unix_socket` | string | | 接続先とする Unix ドメイン ソケットのパス (例: `/var/run/docker.sock`) |
| `connect_to` | string | | URL のホストとポートへの接続先を置き換える `HOST:PORT` (IPv6 は `[::1]:443`)。例: `10.0.0.5:443` |
| `timeout_sec` | integer | | タイムアウト秒数 (省略時は `--timeout`、上限は `--max-timeout`。超えるとエラー) |
| `no_redirects` | boolean | | リダイレクトを追跡せず 3xx 応答をそのまま返す (既定は最大 10 回追跡) |
| `insecure` | boolean | | TLS 証明書の検証をスキップする |
| `ca_cert` | string | | 追加で信頼する CA 証明書 (PEM) の接続先パス |
| `client_cert`、`client_key` | string | | mTLS 用クライアント証明書・秘密鍵 (PEM) の接続先パス |
| `proxy` | string | | プロキシ URL または `none` (省略時は環境変数 `HTTP_PROXY` 等に従う)。URL を指定した場合、そのプロキシも `--allow-host` の検査の対象になる |
| `response_body_encoding` | string | | `auto` (既定)、`text`、`base64` |
| `max_bytes` | integer | | レスポンス本文の最大取得バイト数。本文がこれを超える場合は、その上限で受信をやめる。省略時の値と上限は、この表の下の「本文の大きさの上限」の表を参照 (上限を超えるとエラー) |
| `save_to` | string | | レスポンス本文を結果に含めず接続先ファイルへ保存する (サイズ上限なし)。同じディレクトリの一時ファイルに書き、本文をすべて受信してから名前を変えるため、途中で失敗した場合は保存先が元のまま残る。保存先がリンクの場合は、リンクを置き換え、リンク先へは書かない (許可の検査は、リンクを置くディレクトリとリンクの名前で行う)。名前を変える直前に、[対象の照合](#対象の照合) の同一性を確かめる。`Content-Length` が保存先の空き容量を超える場合は保存前にエラー。2xx 以外の応答は保存せず、`HTTP <状態コード>: not saved to <パス>` と本文の先頭 (出力の上限まで) のエラーにする |

受信する本文と返す本文の大きさの上限は、`response_body_encoding` によって異なります。出力の上限は `--max-output` の値です。

Table: 本文の大きさの上限

| `response_body_encoding` | `max_bytes` の省略時の値と上限 (受信する大きさの上限) | 返す本文の上限 |
|---|---|---|
| `text` | 出力の上限 | `max_bytes` |
| `base64` | 出力の上限の 3/4 | `max_bytes` |
| `auto` で、テキストと判定した場合 | 出力の上限 | `max_bytes` |
| `auto` で、バイナリと判定して base64 で返す場合 | 出力の上限 | `max_bytes` と、出力の上限の 3/4 の小さい方 |

base64 で返す本文を 3/4 までにするのは、base64 の出力を出力の上限に収めるためです。  
返す本文の上限を超えた場合は、先頭の上限までを返し、`response_body_truncated` を `true` にします。

`connect_to` を指定すると、次の規則で接続します。

- URL のホストとポート (省略時はスキームの既定のポート) への TCP 接続を、指定した宛先へ向けます。
- SNI、証明書の検証、`Host` ヘッダーには URL のホスト名を使い、プロキシ (環境変数を含む) を通さずに直接接続します。
- `unix_socket` との併用、`none` 以外の `proxy` との併用、`HOST:PORT` でない形式、1〜65535 でないポートは引数のエラーです。
- `--allow-host` は、URL のホストではなく実際に接続する宛先 (`connect_to` のホストとポート。名前の場合は解決したアドレスも) と照合します。
- リダイレクトで URL と同じホストとポートへ戻る場合は `connect_to` の宛先へ接続します。ほかのホストまたはポートへ移る場合は `connect_to` を使わず、通常の要求と同じ許可規則の検査後にその宛先へ接続します。

プロキシ経由かどうかで、宛先検査の対象が異なります。

- **プロキシ経由** (環境変数、クライアント経由のプロキシ、または `proxy` 引数): 接続先の `backscratcher` が、要求先のホスト名を宛先の規則と照合します。CIDR 範囲の規則 (`--deny-private` を含む) は、接続先で名前を解決したアドレスと照合します。プロキシが解決して接続するアドレスは検査しません。
- **直接接続** (`unix_socket`、`connect_to`、`proxy` が `none`、プロキシを使わない要求): 接続するアドレスを検査します。
- **`--deny-private` と `--deny-unresolved`**: `--deny-private` があり、プロキシ経由のホスト名を接続先で解決できないとき (名前解決の失敗、またはアドレスが空の応答) は、`--deny-unresolved` を指定していれば拒否します (エラー: `cannot resolve <ホスト> locally to check it against the denied ranges (--deny-unresolved); the upstream proxy would resolve it`)。指定していなければ要求を渡し、操作ログの `tool_call` の `result.reason` に `unresolved: denied ranges not checked` を記録します (ツールの応答には含めません)。
- **対象外とリダイレクト**: リテラルの IP アドレスはこの扱いには入らず、`--deny-private` がなければ `--deny-unresolved` は何もしません。リダイレクト先も同じ検査をします。解決できない宛先を通したときは `result.reason` を記録し、複数の宛先を通したときは、最後に通した宛先のものを記録します。

Table: net_request_http の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `status`、`status_text`、`proto` | integer、string、string | ステータス コード、ステータス文字列、プロトコル (`HTTP/1.1` 等) |
| `headers` | object | レスポンス ヘッダー (複数値は `, ` で連結) |
| `headers_multi` | object | 同じ名前の値が 2 つ以上あるヘッダー (`Set-Cookie` など) の、名前をキー、値の配列を値とするオブジェクト。該当がなければ省略。名前は `headers` と同じ正規形 |
| `response_body`、`response_body_encoding`、`response_body_charset` | string | 本文、本文の表し方 (`text` / `base64`)、変換元文字コード |
| `response_body_bytes` | integer | 本文全体の大きさ。`Content-Length` が分かる場合はその値 (分からない場合は省略)、`save_to` では保存したバイト数 |
| `response_body_truncated` | boolean | 本文が上限を超え、先頭の上限までだけを返した場合に `true` (上限は、引数の表の下の「本文の大きさの上限」の表を参照) |
| `timed_out` | boolean | 本文の受信中に `timeout_sec` を過ぎた場合に `true`。`response_body` はそれまでに受信した本文 (状態行とヘッダーを受け取る前の時間切れはエラー) |
| `saved_to` | string | `save_to` の保存先絶対パス |
| `final_url`、`redirects` | string、string[] | リダイレクト追跡時の最終 URL と経由 URL 一覧 |
| `tls` | object | TLS バージョンとサーバー証明書情報 (`cipher_suite`、`alpn`、`subject`、`issuer`、`dns_names`、`ip_sans`、`sha256`、`not_before`、`not_after`、`days_left`、`verified`、`verify_error`)。項目は [TLS の項目](#tls-の項目) を参照 |
| `duration_ms` | integer | 所要時間 (ミリ秒) |

```json
{"url": "http://localhost:8080/health"}
```

```json
{"url": "http://localhost/v1.43/containers/json", "unix_socket": "/var/run/docker.sock"}
```

### net_exchange

TCP、TLS、または Unix ドメイン ソケットで接続してデータを送受信します。

Table: net_exchange の引数 (※ `port` と `unix_socket` のいずれか一方が必須)

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `host` | string | | ホスト名または IP アドレス (省略時は `localhost`) |
| `port` | integer | ※ | ポート番号 |
| `unix_socket` | string | ※ | `host`・`port` の代わりに接続する Unix ドメイン ソケットのパス |
| `tls`、`insecure` | boolean | | TLS 接続の使用有無と証明書検証スキップ |
| `ca_cert` | string | | `tls: true` で、システムのルート証明書に加えて信頼する CA 証明書 (PEM) の接続先パス |
| `client_cert`、`client_key` | string | | `tls: true` で、相互 TLS に使うクライアント証明書と秘密鍵 (PEM) の接続先パス (組で指定) |
| `server_name` | string | | `tls: true` で、SNI に送る名前と証明書の検証に使う名前 (省略時は `host`) |
| `send`、`send_encoding` | string | | 接続後に送信するデータと形式 (`text` [既定] / `base64`) |
| `close_write` | boolean | | 送信後に書き込み側を half-close する |
| `until` | string | | 受信データがこの正規表現に一致した時点で受信を終了する |
| `idle_ms` | integer | | 無通信待機ミリ秒数 (省略時は `1000`、上限は `--max-timeout`。超えるとエラー) |
| `timeout_sec` | integer | | 全体タイムアウト秒数 (省略時は `10`、上限は `--max-timeout`。超えるとエラー) |
| `max_bytes` | integer | | 最大受信バイト数 (省略時と上限は出力の上限の 3/4。超えるとエラー) |
| `received_encoding` | string | | `auto` (既定、有効な UTF-8 なら `text`、それ以外は `base64`)、`text`、`base64` |

`ca_cert`、`client_cert`、`client_key`、`server_name` は `tls: true` の場合だけ指定できます。  
`client_cert` と `client_key` は片方だけ指定するとエラーです。3 つのファイルは、[`net_request_http`](#net_request_http) と同じく、読み取りのパスとして検査します ([パスの検査](#パスの検査))。  
`insecure` が偽の場合は、システムのルート証明書と `ca_cert` で、`server_name` (省略時は `host`) を検証します。

TCP、TLS、Unix ドメイン ソケットに対応し、UDP と、平文で始めて途中で TLS に切り替える STARTTLS には対応しません。

TLS のハンドシェイクの後の読み取りで TLS のアラートを受けた場合は、`closed_by_peer` にせず、アラートを示すエラー (例: `remote error: tls: certificate required`) を返します。  
相互 TLS のサーバーがクライアント証明書を拒否した場合は、TLS 1.3 ではこのエラーになります。  
TLS 1.3 でサーバーがクライアント証明書を求めた場合は、送信の前に、[`net_check`](#net_check) と同じ時間だけ拒否を待ちます (拒否の後に送信すると、接続がリセットされてアラートが失われる場合があるため)。TLS 1.2 では拒否がハンドシェイクのエラー (`tls handshake: ...`) になります。

正常な終了、時間切れ、TLS のアラートのどれでもない読み取りエラー (接続のリセットや中断など) で受信が終わると、それまでに受信したデータを `received` に返し、`read_error` に OS のエラー メッセージを入れます (`closed_by_peer` は設定しません)。  
文面は OS によって異なります (例: Linux は `read: connection reset by peer`、Windows は `wsarecv: An existing connection was forcibly closed by the remote host.`)。

TLS 1.3 でサーバーがクライアント証明書を求め、送信前の待ち時間を含めて 1 バイトも受信せずにこの読み取りエラーが起きた場合は、証明書を拒否された可能性を示すツール エラーを返します。送信の前の待ち時間に起きた場合は、`send` のデータを送りません。  
例: `connection reset by the server after the TLS handshake (the server may have rejected the client certificate): read: connection reset by peer`

Table: net_exchange の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `remote_addr` | string | 接続した相手のアドレス |
| `sent_bytes` | integer | 送信したバイト数 |
| `received` | string | 受信したデータ (`received_encoding` の形式) |
| `received_encoding` | string | `received` の形式 (`text` / `base64`) |
| `received_bytes` | integer | 受信したバイト数 (base64 にする前の大きさ) |
| `matched` | boolean | 受信したデータが `until` に一致した場合に `true`。一致しない場合は省略 |
| `closed_by_peer` | boolean | 相手が接続を正常に閉じて受信が終わった場合に `true`。それ以外は省略 |
| `read_error` | string | 正常な終了、時間切れ、TLS のアラートのどれでもない読み取りエラーで受信が終わった場合の、OS のエラー メッセージ。それ以外は省略 |
| `truncated` | boolean | 受信したデータが `max_bytes` に達した場合に `true`。それ以外は省略 |
| `tls` | object | `tls: true` の場合の TLS の情報 ([`net_request_http`](#net_request_http) と同一形式)。TLS を使わない場合は省略 |
| `duration_ms` | integer | 接続を含む所要時間 (ミリ秒) |

```json
{"port": 6379, "send": "PING\r\n", "until": "\r\n"}
```

### net_check

複数の宛先に対して名前解決、TCP 接続、TLS ハンドシェイク・証明書確認を並行実行します。

Table: net_check の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `targets` | string[] | ○ | 宛先配列 (最大 100 件。`host:port`、`host` [名前解決のみ]、または URL [`https://` は TLS も検査]) |
| `tls` | boolean | | 全宛先で TLS ハンドシェイクと証明書検査を行う |
| `ca_cert` | string | | TLS を使う場合に、システムのルート証明書に加えて信頼する CA 証明書 (PEM) の接続先パス。`verified` と `verify_error` の判定に使う |
| `client_cert`、`client_key` | string | | TLS を使う場合に、相互 TLS に使うクライアント証明書と秘密鍵 (PEM) の接続先パス (組で指定) |
| `server_name` | string | | TLS を使う場合に、SNI に送る名前と証明書の検証に使う名前 (省略時は各宛先のホスト)。すべての宛先に適用する |
| `tls_chain` | boolean | | `tls: true` (または `https://` の宛先) で、`tls.chain` にサーバーが送った証明書の連なりを加える |
| `dns_types` | string[] | | 各宛先のホストに問い合わせるレコード種別 (`A`、`AAAA`、`CNAME`、`MX`、`TXT`、`SRV`、`NS`、`PTR`。大文字・小文字区別なし)。未知の種別はエラー |
| `nameserver` | string | | 問い合わせ先のネーム サーバー (`IP` または `IP:ポート`。既定のポートは `53`。IPv6 は `[::1]:53` または `::1`) |
| `timeout_ms` | integer | | 宛先ごとのタイムアウト (ミリ秒、省略時は `5000`、上限は `--max-timeout`。超えるとエラー) |

`ca_cert`、`client_cert`、`client_key`、`server_name` は、`tls: true` の場合か、`https://` の宛先がある場合だけ指定できます。  
`client_cert` と `client_key` は片方だけ指定するとエラーです。3 つのファイルは、読み取りのパスとして検査します ([パスの検査](#パスの検査))。  
検証に失敗しても接続は続け、結果は `tls` の `verified` と `verify_error` に入ります。

TCP と TLS に対応し、Unix ドメイン ソケット、UDP、および平文で始めて途中で TLS に切り替える STARTTLS には対応しません。

TLS 1.3 でサーバーがクライアント証明書を求めた場合だけ、ハンドシェイクの後に読み取りを待ち、拒否のアラートを検出します。  
クライアント証明書を求めないサーバーと TLS 1.2 では待ちません。`client_cert` を指定した場合は、求められたときにその証明書を送ります。

- **待つ時間**: その宛先の TCP 接続にかかった時間 (`connect_ms`) の 2 倍 (下限 100 ミリ秒、上限 1 秒、`timeout_ms` の残りまで)
- **アラート受信時**: `error` に理由 (例: `remote error: tls: certificate required`) を入れる (`tls` の情報は残る)
- **切断時**: 相手が何も送らずに接続を閉じた場合は `error` に `connection closed by the server after the TLS handshake` を入れる (`tls` の情報は残る)
- **リセットなどの読み取りエラー時**: `error` に、証明書を拒否された可能性を示す文と OS のエラー メッセージ (例: `connection reset by the server after the TLS handshake (the server may have rejected the client certificate): read: connection reset by peer`) を入れる (`tls` の情報は残る)
- **成功時**: 待つ時間の中でデータが届いた場合と、何も起きずに待つ時間が過ぎた場合は、成功とする (`error` を入れない)

`tls_chain` は、TLS を使わない呼び出しではエラーです。`net_check` は ALPN で `h2` と `http/1.1` を提示します。

出力の `results` は、`targets` と同じ順の配列です。各要素には次の項目が含まれます。

Table: net_check の出力 (`results` の各要素)

| 出力 | 型 | 内容 |
|---|---|---|
| `target` | string | `targets` に指定した宛先 |
| `host` | string | 宛先のホスト |
| `port` | integer | 宛先のポート。名前解決のみの宛先では省略 |
| `addresses` | string[] | 解決した IP アドレス。解決できなかった場合と、名前解決の前に失敗した場合 (宛先の拒否など) は省略 |
| `dns_ms` | integer | 名前解決にかかった時間 (ミリ秒) |
| `nameserver` | string | 問い合わせ先のネーム サーバー (`ホスト:ポート`)。引数 `nameserver` を指定しない場合は省略 |
| `dns_records`、`dns_errors` | object | `dns_types` を指定した場合の、種別ごとの値と失敗の理由 ([DNS のレコード種別と問い合わせ先](#dns-のレコード種別と問い合わせ先))。該当する種別がない場合は省略 |
| `connected` | boolean | TCP 接続に成功したかどうか。名前解決のみの宛先と、接続を試みる前に失敗した場合は省略 |
| `connect_ms` | integer | TCP 接続にかかった時間 (ミリ秒)。接続を試みなかった場合と、1 ミリ秒未満の場合は省略 |
| `tls` | object | TLS ハンドシェイクに成功した場合の TLS の情報 ([`net_request_http`](#net_request_http) と同一形式。`tls_chain: true` のときは `chain` を加える)。それ以外は省略 |
| `error` | string | 失敗の理由 (`dns_types` の種別ごとの失敗は `dns_errors` に入れる)。失敗がない場合は省略 |

#### DNS のレコード種別と問い合わせ先

- `dns_types` を指定すると、各結果の `dns_records` に、種別をキー、値の配列を値とするオブジェクトを入れます。`MX` の要素は `{ host, pref }` (`pref` の昇順)、`SRV` の要素は `{ target, port, priority, weight }`、ほかの種別は文字列です。`TXT` は、1 件のレコードの文字列を連結して 1 要素にします。`PTR` は、宛先のホストが IP アドレスのときだけ問い合わせます。
- 種別ごとの失敗 (該当するレコードがない場合を含む) は、`dns_errors` に、種別をキー、理由を値として入れます。ほかの種別と、TCP と TLS の検査は続けます。名前解決 (A・AAAA) が失敗した場合も、`dns_types` の問い合わせは行い、結果の `error` に名前解決の失敗を入れます。`CNAME` は、別名でない名前では `dns_errors` に入ります。
- `nameserver` を指定すると、`dns_types` の問い合わせと、TCP の接続先を決める A・AAAA の解決の両方を、そのネーム サーバーに対する Go の DNS の実装 (UDP。切り詰められた応答は TCP で再試行) で行い、解決したアドレスへ接続します。
- `nameserver` を指定しない場合、`dns_types` の問い合わせは OS の設定のネーム サーバーに対する Go の実装で行い、A・AAAA の解決と接続は、`dns_types` を指定しない場合と同じく OS の名前解決を使います。このため、`dns_types` の `A`・`AAAA` と `addresses` が異なることがあります。
- `nameserver` は通信の宛先として、[`--allow-host` と `--deny-private`](reference.md#ネットワークの宛先---allow-host) の検査の対象です。拒否された場合は、問い合わせをせずに呼び出し全体がエラーです。実際に接続するアドレスも検査します。

```json
{"targets": ["example.com:443"], "dns_types": ["A", "MX", "TXT"], "nameserver": "192.0.2.53"}
```

#### TLS の項目

`tls` には、次の項目が常に加わります。`net_request_http` と `net_exchange` の `tls` も同じ項目を返します。

Table: tls に常に加わる項目

| 項目 | 内容 |
|---|---|
| `cipher_suite` | 合意した暗号スイートの名前 (例: `TLS_AES_128_GCM_SHA256`) |
| `alpn` | 合意したアプリケーション プロトコル (例: `h2`)。合意しなかった場合は省略。`net_exchange` は ALPN を提示しないため、省略する |
| `ip_sans` | リーフ証明書の IP アドレスの SAN |
| `sha256` | リーフ証明書の SHA-256 の指紋 (16 進、小文字、コロンなし) |

`tls_chain: true` のときは、`tls.chain` にサーバーが送った順の証明書の配列を返します。各要素は `subject`、`issuer`、`not_before`、`not_after`、`sha256`、`is_ca` です。サーバーが送った証明書だけで、信頼するルートから補った証明書は含みません。

### net_list_listeners

待ち受け中の TCP・UDP ソケットと所有プロセスを返します (Linux は `/proc/net/{tcp,tcp6,udp,udp6}` と `/proc/<pid>/fd`、Windows は `netstat -ano` とプロセスのスナップショット (Toolhelp API) から取得)。

Table: net_list_listeners の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `port` | integer | | 指定ポート番号のみに絞り込む |
| `protocol` | string | | `tcp` または `udp` |
| `process` | string | | プロセス名にこの文字列を含むもののみ (大文字・小文字区別なし) |
| `offset` | integer | | 読み飛ばす件数 (並べ替え後。前回の `next_offset` を渡すと続きを返す) |

出力は `listeners`、`note`、`truncated`、`next_offset` です。  
出力の上限で打ち切った場合は `truncated: true` と続きの位置 `next_offset` を返します。  
`listeners` の各要素は `protocol` (`tcp`、`tcp6`、`udp`、`udp6`)、`address`、`port`、`pid`、`process` です。  
Linux で非 root 実行時は他ユーザー所有プロセスの `pid` と `process` を省略し、`note` にその旨が入ります。  
Windows でプロセスの一覧を取得できない場合は `process` を省略し、`note` にその理由が入ります。

Linux は、プロセスごとに `/proc/<pid>/fd` を読み、待ち受けのソケットの inode に一致するものだけを記録します (待ち受けがない場合はプロセスを読みません)。  
複数のプロセスが同じソケットを共有する場合 (nginx の worker など)、`pid` と `process` には最も小さい PID のプロセスを入れ、`processes` (`{ pid, process }` の配列、PID の昇順) にすべてのプロセスを入れます。  
1 プロセスだけの場合は `processes` を省略します。Windows は OS が 1 つの PID だけを返すため、`processes` は返しません。

### net_list_interfaces

ネットワーク インターフェイスの一覧 (各要素は `name`、`index`、`mtu`、`mac`、`flags`、`addresses` [CIDR 表記]、`stats`) を `interfaces` に返します。  
`offset` (読み飛ばす件数) を指定でき、出力の上限で打ち切った場合は `truncated: true` と続きの位置 `next_offset` を返します。

Table: net_list_interfaces の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `offset` | integer | | 読み飛ばす件数 (前回の `next_offset` を渡すと続きを返す) |
| `sample_ms` | integer | | `stats` の速度を計測する時間 (ミリ秒)。省略または `0` では累積値のみ ([計測の引数 sample_ms](#計測の引数-sample_ms)) |

`stats` は累積値で、常に付けます。

Table: stats の項目 (累積値)

| 項目 | Linux (`/sys/class/net/<名前>/statistics/`) | Windows (`GetIfEntry2Ex` の `MIB_IF_ROW2`) |
|---|---|---|
| `rx_bytes`、`tx_bytes` | `rx_bytes`、`tx_bytes` | `InOctets`、`OutOctets` |
| `rx_packets`、`tx_packets` | `rx_packets`、`tx_packets` | `InUcastPkts` + `InNUcastPkts`、`OutUcastPkts` + `OutNUcastPkts` |
| `rx_errors`、`tx_errors` | `rx_errors`、`tx_errors` | `InErrors`、`OutErrors` |
| `rx_dropped`、`tx_dropped` | `rx_dropped`、`tx_dropped` | `InDiscards`、`OutDiscards` |

- `sample_ms` を指定すると、各 `stats` に `rx_bytes_per_sec`、`tx_bytes_per_sec`、`rx_packets_per_sec`、`tx_packets_per_sec` (1 秒あたり) を加え、出力に `sampled_ms` を付けます。2 回の読み取りの両方にあり、カウンターが減っていないインターフェイスだけに速度を付けます。
- 読めないインターフェイスと、`stats` に対応しない OS (macOS など) では、`stats` を省略します。

### net_list_connections

確立済みを含む TCP・UDP の接続を、`ss` や `netstat` のように返します (Linux は `/proc/net/{tcp,tcp6,udp,udp6}` と `/proc/<pid>/fd`、Windows は `netstat -ano` とプロセスのスナップショット (Toolhelp API) から取得)。  
Linux と Windows のみで、その他の OS ではエラーを返します。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: net_list_connections の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `proto` | string | | `all` (既定)、`tcp`、`udp` (IPv4 と IPv6) |
| `state` | string | | 状態で絞り込む (大文字・小文字区別なし。`ESTABLISHED`、`TIME_WAIT`、`CLOSE_WAIT`、`SYN_SENT`、`LISTEN` 等) |
| `port` | integer | | ローカルまたはリモートのポートがこの値のものだけ |
| `pid` | integer | | このプロセスが所有するものだけ |
| `max_entries` | integer | | 最大取得件数 (省略時は `500`、上限は `5000`。超えるとエラー) |
| `offset` | integer | | 読み飛ばす件数 (前回の `next_offset` を渡すと続きを返す) |

Table: net_list_connections の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `connections` | object[] | 接続の配列 (`proto` [`tcp`/`tcp6`/`udp`/`udp6`]、`local_addr`、`local_port`、`remote_addr`、`remote_port`、`state`、`pid`、`process`)。`proto`、ローカル ポート、リモート ポート、アドレスの順に並べる。接続されていない UDP の `state` は `UNCONN`。Linux で複数のプロセスが同じソケットを共有する場合、`pid` と `process` はそのうちの 1 つで、最も小さい PID とは限らない |
| `summary` | object | `proto`、`port`、`pid` で絞り込んだ後の、状態ごとの接続数 (`state` の絞り込みは適用しない。ある状態を調べている間も、状態の分布が分かる) |
| `total` | integer | すべての条件に一致した接続数 |
| `truncated` | boolean | `max_entries` または出力の上限で打ち切った場合に `true` |
| `next_offset` | integer | 打ち切った場合の続きの位置 |
| `note` | string | 補足 (Linux で非 root 実行時に他ユーザーの所有者が分からない場合や、Windows でプロセスの一覧を取得できない場合など) |

```json
{"state": "CLOSE_WAIT", "port": 8080}
```

### net_get_config

ルーティング テーブル、DNS リゾルバーの設定、hosts ファイルの項目を返します (Linux は `/proc/net/route`、`/proc/net/ipv6_route`、`/etc/resolv.conf`、`/etc/hosts`、Windows は `route print`、`GetAdaptersAddresses` (動作中のアダプターの DNS の設定)、`hosts` ファイル)。  
Linux と Windows のみで、その他の OS ではエラーを返します。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: net_get_config の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `max_routes` | integer | | `routes` の最大件数 (省略時は `200`、上限は `2000`。超えるとエラー) |
| `offset` | integer | | 読み飛ばす経路の件数 (前回の `next_offset` を渡すと続きを返す)。DNS 設定と hosts の項目は先頭のページだけに含める |

Table: net_get_config の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `routes` | object[] | 経路の配列 (`family` [`ipv4`/`ipv6`]、`destination`、`gateway`、`mask` [IPv4]、`prefix_len`、`interface`、`metric`、`flags` [Linux]) |
| `total_routes` | integer | 経路の総数 |
| `dns_servers`、`search_domains` | string[] | DNS サーバーと検索ドメイン |
| `hosts_entries` | object[] | hosts の項目 (`ip`、`names`) |
| `hosts_truncated` | boolean | 出力の上限の半分に収めるため `hosts_entries` を切った場合に `true` |
| `truncated` | boolean | `max_routes` または出力の上限で `routes` を打ち切った場合に `true` |
| `next_offset` | integer | 打ち切った場合の続きの位置 |
| `note` | string | 補足 (Windows でアダプターの DNS の設定を取得できない場合など) |

## 管理

プロセス、サービス、システム ログ、ディスク、コンテナー、定期ジョブを OS 共通の形式で扱うツール群 (`admin` グループ) です。

### proc_list

プロセス一覧を返します (Linux は `/proc`、Windows は Win32 API、macOS は `ps` から取得)。

Table: proc_list の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `filter` | string | | プロセス名またはコマンド ラインにこの文字列を含むもののみ (大文字・小文字区別なし) |
| `pid` | integer | | 指定 PID とその子孫プロセスのみを返す |
| `user` | string | | 実行ユーザー名にこの文字列を含むもののみ (大文字・小文字区別なし) |
| `state` | string | | プロセス状態がこの文字列で始まるもののみ (大文字・小文字区別なし。Linux の `R`、`S`、`D`、`Z`、`T` 等) |
| `sort` | string | | 並び順。`pid` (既定、昇順)、`memory` (物理メモリが大きい順)、`cpu` (CPU 時間が長い順)、`start_time` (古い順)、`cpu_percent` (現在の使用率が高い順。`sample_ms` が必要)。同値は PID 順 |
| `max_processes` | integer | | 最大取得件数 (省略時は `500`。出力の上限のほかに上限はない。負の値はエラー) |
| `offset` | integer | | 読み飛ばす件数 (絞り込みと並べ替えの後。前回の `next_offset` を渡すと続きを返す) |
| `sample_ms` | integer | | 各プロセスの `cpu_percent` を計測する時間 (ミリ秒)。省略または `0` では計測しない ([計測の引数 sample_ms](#計測の引数-sample_ms)) |

Table: proc_list の項目

| 項目 | 型 | 内容 | Linux | Windows |
|---|---|---|---|---|
| `pid`、`ppid` | integer | プロセス ID と親プロセス ID | `/proc/<pid>/stat` | Toolhelp |
| `name` | string | プロセス名 | `/proc/<pid>/stat` (`comm`) | 実行ファイル名 |
| `command_line` | string | コマンド ライン | `/proc/<pid>/cmdline` | `NtQueryInformationProcess` |
| `user` | string | 実行ユーザー | `/proc/<pid>/status` (UID 解決) | プロセス トークン (`DOMAIN\user`) |
| `state` | string | プロセス状態 (`R`、`S`、`D`、`Z`、`T` 等) | `/proc/<pid>/stat` | なし |
| `start_time` | string | 開始時刻 (RFC 3339) | `/proc/<pid>/stat` | `GetProcessTimes` |
| `memory_bytes` | integer | 物理メモリ使用量 (RSS / ワーキング セット) | `/proc/<pid>/statm` | `GetProcessMemoryInfo` |
| `vsz_bytes` | integer | 仮想メモリ サイズ (Windows はコミット済みのプライベート メモリ) | `/proc/<pid>/statm` | `GetProcessMemoryInfo` |
| `cpu_time_ms` | integer | 累積の CPU 時間 (ユーザー + カーネル、ミリ秒) | `/proc/<pid>/stat` | `GetProcessTimes` |
| `threads` | integer | スレッド数 | `/proc/<pid>/stat` | Toolhelp |
| `cpu_percent` | number | `sample_ms` の間の CPU 使用率 (CPU 1 個分を 100 とする) | `/proc/<pid>/stat` の `utime` + `stime` の差 | `GetProcessTimes` の差 |

出力は `processes` (`sort` の順)、`total` (絞り込み後の総数)、`truncated`、`next_offset` です。  
`max_processes` または出力の上限で打ち切った場合は `truncated: true` と続きの位置 `next_offset` を返します。  
`cpu_time_ms`、`threads`、`vsz_bytes` は macOS では返しません。権限不足等で取得できないフィールドは省略されます。

`sample_ms` を指定すると、出力に計測の実際の時間 `sampled_ms` を付けます。  
各プロセスの `cpu_percent` は、CPU 1 個分を 100 とした割合です (`top` と同じ。複数の CPU を使うプロセスは 100 を超えます)。  
PID の再利用を区別するため、2 回の読み取りの両方にあり、PID と開始時刻が一致するプロセスだけに `cpu_percent` を付けます。  
計測の間に起動したプロセスと、CPU 時間を読めないプロセス (権限不足) は `cpu_percent` を省略し、計測の間に終了したプロセスは返しません。  
`sort: cpu_percent` を `sample_ms` なしで指定すると、`sort cpu_percent requires sample_ms` のエラーです。

### proc_inspect

1 つのプロセスを PID で指定し、詳細を返します。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。  
Linux では `/proc`、Windows では Win32 API から取得します。  
その他の OS ではエラーを返し、`proc_list` か `exec_run` で `ps`、`lsof -p` を使うよう案内します。

Table: proc_inspect の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `pid` | integer | ○ | プロセス ID (正の値) |
| `include_fds` | boolean | | 開いているファイル記述子を一覧する (省略時は `true`) |
| `max_fds` | integer | | `open_fds` の最大件数 (省略時は `200`、上限は `2000`。超えるとエラー) |
| `offset` | integer | | 読み飛ばす `open_fds` の件数 (前回の `next_offset` を渡すと続きを返す) |
| `sample_ms` | integer | | `cpu_percent` を計測する時間 (ミリ秒)。省略または `0` では計測しない ([計測の引数 sample_ms](#計測の引数-sample_ms)) |

Table: proc_inspect の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `pid`、`ppid`、`name` | integer、integer、string | プロセス ID、親プロセス ID、プロセス名 |
| `user`、`state` | string | 実行ユーザー、プロセス状態 (Windows の `state` なし) |
| `exe`、`cwd`、`command_line` | string | 実行ファイルのパス、作業ディレクトリ (Windows なし)、コマンド ライン |
| `threads` | integer | スレッド数 |
| `cpu_time_ms` | integer | 累積の CPU 時間 (ユーザー + カーネル、ミリ秒) |
| `cpu_percent` | number | `sample_ms` の間の CPU 使用率 (CPU 1 個分を 100 とする。複数の CPU を使うと 100 を超える)。CPU 時間を読めない場合は省略 |
| `sampled_ms` | integer | 計測の実際の時間 (ミリ秒)。`sample_ms` を指定した場合のみ |
| `rss_bytes`、`vsz_bytes`、`swap_bytes` | integer | 物理メモリ (Windows はワーキング セット)、仮想メモリ (Windows はコミット済みのプライベート メモリ)、スワップ (Windows なし) |
| `cgroup` | string | Linux: cgroup のパス |
| `open_fds` | object[] | 開いているファイル記述子 (`fd`、`type` [`file`/`socket`/`pipe`/`anon_inode`/`other`]、`target`) |
| `total_fds` | integer | 開いているファイル記述子の総数 |
| `fds_truncated` | boolean | `max_fds` または出力の上限で `open_fds` を打ち切った場合に `true` |
| `next_offset` | integer | 打ち切った場合の続きの位置 (`offset` に渡す) |
| `unsupported_fields` | string[] | その OS が返せない項目、または権限不足で読めなかった項目 (値は 0 または空) |
| `note` | string | 補足 |

- Linux で他ユーザーのプロセスの `exe`、`cwd`、`open_fds` などを読むには root が必要です。読めない項目は `unsupported_fields` に入ります。
- Windows は状態の文字、作業ディレクトリ、スワップ、cgroup、ファイル記述子の一覧を返さず、`unsupported_fields` に名前を入れます。
- 存在しない PID はエラーです。`sample_ms` の計測中にプロセスが終了した場合 (PID が別のプロセスに再利用された場合を含む) は、`process <pid> exited during sampling` のエラーです。

```json
{"pid": 1234, "max_fds": 50}
```

### proc_kill

指定した PID のプロセスにシグナルを送るか終了させます (`job_start` で起動したジョブには [`job_stop`](#job_stop) を使用してください)。

Table: proc_kill の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `pid` | integer | ○ | プロセス ID |
| `signal` | string | | Linux: `terminate` (既定)、`kill`、`interrupt`、`hangup`、`quit`、`stop`、`continue`、`usr1`、`usr2`。Windows: `kill` (既定、これのみ) |
| `tree` | boolean | | 子孫プロセスも含めて対象にする (Linux は `/proc` 走査。Windows は `TerminateProcess` で、Toolhelp のスナップショットから探した子孫を終了させる) |
| `sudo` | boolean | | Linux で `sudo -n kill` を使用する |

出力は `signaled` (シグナルを送った PID の配列。`tree: true` では、子孫を含め、シグナルを送ったすべての PID) と `exited` (3 秒以内にプロセスが消滅した場合に `true`) です。

### svc_list

サービスの一覧を `services` に返します (最大 2000 件。2000 件または出力の上限で打ち切った場合は `truncated: true` と続きの位置 `next_offset` を返します)。  
Linux は `systemctl list-units` と `list-unit-files`、Windows はサービス コントロール マネージャー (管理者権限不要の読み取り権のみ) から取得します。

Table: svc_list の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `filter` | string | | サービス名または説明にこの文字列を含むもののみ (大文字・小文字区別なし) |
| `state` | string | | 状態で絞り込む。`running`、`stopped`、`failed`、`starting`、`stopping`、`paused` (Windows)、`all` (既定)。それ以外の値はエラー |
| `user` | boolean | | Linux でユーザーの systemd ユニット (`systemctl --user`) を対象にする |
| `offset` | integer | | 読み飛ばす件数 (前回の `next_offset` を渡すと続きを返す) |

Table: svc_list の項目

| 項目 | Linux | Windows |
|---|---|---|
| `name`、`description` | ユニット名 (`nginx.service`) と説明 | サービス名と表示名 |
| `state` | `running`、`stopped`、`failed`、`starting`、`stopping` | `running`、`stopped`、`starting`、`stopping`、`paused` |
| `sub_state` | systemd の SUB 状態 (`running`、`exited`、`dead` 等) | |
| `start_mode` | `enabled`、`disabled`、`static`、`masked` 等 | `auto`、`delayed-auto`、`manual`、`disabled` |
| `pid` | | プロセス ID |

### svc_status

1 つのサービスの状態と詳細を返します。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも使え、`--confirm destructive` の確認の対象になりません。

Table: svc_status の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `name` | string | ○ | サービス名 (Windows では表示名ではなくサービス名) |
| `user` | boolean | | Linux でユーザーのユニットを対象にする |
| `sudo` | boolean | | Linux で `sudo -n systemctl status` を使用する (root 以外でシステムのユニットのログ行を表示する) |

Table: svc_status の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `service` | object | [`svc_list`](#svc_list) と同一形式の状態 |
| `properties` | object | 詳細プロパティ (Linux は `FragmentPath`、`MainPID`、`Result` 等、Windows は `BinaryPath`、`Account`、`Dependencies`、`ExitCode` 等。サービス固有のエラーで終了した場合は `ExitCode` が `1066` で、`ServiceSpecificExitCode` にその値) |
| `status_text` | string | Linux の `systemctl status --lines=20` 出力 |

### svc_control

単一サービスの起動・停止等の操作を行い、操作後の状態を返します。状態を見るだけの場合は [`svc_status`](#svc_status) を使います。

Table: svc_control の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `name` | string | ○ (`daemon-reload` 以外) | サービス名 (Windows では表示名ではなくサービス名)。`daemon-reload` では指定しない |
| `action` | string | ○ | 両 OS: `start`、`stop`、`restart`、`enable`、`disable`。Linux: `reload`、`mask`、`unmask`、`reset-failed`、`daemon-reload`。Windows: `pause`、`continue`。OS に合わない操作は、使える操作を示すエラー |
| `user` | boolean | | Linux でユーザーのユニットを対象にする |
| `sudo` | boolean | | Linux で `sudo -n systemctl ...` を使用する |
| `wait_sec` | integer | | 操作の完了を待つ秒数 (省略時は `30`、上限は `--max-timeout`。超えるとエラー)。Linux は `systemctl` をこの時間を上限に実行し、Windows は目的の状態になるまで待つ (`restart` は、停止と開始を合わせた時間) |

Table: svc_control の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `service`、`properties`、`status_text` | | 操作後の状態 ([`svc_status`](#svc_status) の出力と同一)。`daemon-reload` では返さない |
| `in_progress` | boolean | `wait_sec` までに操作が終わらなかった場合に `true`。`service` はその時点の状態で、サービスの管理機構 (systemd、Service Control Manager) は操作を続ける |
| `output` | string | 操作コマンドの出力 |

Windows の `restart` は、`wait_sec` までに停止が終わらない場合、開始を指示せずにエラーを返します。停止は続くため、[`svc_status`](#svc_status) で停止を確かめてから、`start` を実行します。

Windows では、目的の状態になる前にサービスが止まると、`wait_sec` の残りを待たずに結果を返します。

- 0 以外の終了コードで止まった場合は、終了コードを含むエラーを返します。原因は [`log_query`](#log_query) で調べます。
- `start` と `restart` で、終了コード 0 で止まった場合 (仕事を終えて自分で終わるサービス) は、成功を返します。`service` の `state` は `stopped` です。
- 停止の途中のサービスに `start` を実行した場合は、開始していないことを示すエラーを返します。`start` をやり直します。

### log_query

システム ログ (Linux は `journalctl -o json`、Windows は `wevtutil qe /f:RenderedXml`) を構造化配列で返します (古い順、末尾が最新)。

Table: log_query の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `unit` | string | | Linux: systemd ユニット名。Windows: イベント プロバイダー (ソース) 名 |
| `log` | string | | Windows: チャネル名 (`System` [既定]、`Application`、`Security`、`Setup` 等)。Linux: `kernel` 指定でカーネル ログのみ |
| `since`、`until` | string | | 開始・終了時刻 (`30m`、`2h`、`1d` 等の相対時間、`2026-10-30 09:00`、または RFC 3339) |
| `priority` | string | | 最低重要度 (Linux: `emerg`〜`debug`、Windows: `critical`、`error`、`warning`、`information`、`verbose`) |
| `event_id` | integer | | Windows のイベント ID |
| `grep` | string | | メッセージ本文に対する正規表現フィルター (省略時は大文字・小文字を区別しない) |
| `case_sensitive` | boolean | | `true` で `grep` を大文字・小文字を区別して照合する (Linux、Windows。省略時は `false`) |
| `max_entries` | integer | | 最新からの最大取得件数 (省略時は `100`、上限は `2000`。超えるとエラー) |
| `cursor` | string | | 前回の結果の `next_cursor`。その位置より古い項目から読む |
| `fields` | string[] | | 各項目に `fields` として付ける構造化フィールドの名前。`["*"]` はすべて ([構造化フィールド](#log_query-の構造化フィールド)) |
| `timeout_sec` | integer | | ログを読む時間の上限 (省略時は `--timeout`、上限は `--max-timeout`。超えるとエラー) |
| `user`、`sudo` | boolean | | Linux でユーザー ジャーナルの参照、`sudo -n journalctl` の使用 |

`grep` を指定した場合は、新しい側から 1000 件ずつさかのぼってログを読み、`max_entries` 件が一致するか、`since` (省略時はログの先頭) に達したら止めます。  
Linux は `journalctl --reverse` と `__CURSOR`、Windows は `wevtutil qe /rd:true` と `EventRecordID` で続きを読みます。  
`grep` を指定しない場合は、新しい側から `max_entries` 件だけを読みます。

出力の `entries` 各要素は `time` (RFC 3339)、`priority`、`source`、`pid`、`event_id` (Windows)、`message`、`fields` (`fields` を指定したとき) です。  
出力サイズ上限を超える場合は古い項目から除外し `truncated: true` にします。  
`scanned` は読んだ項目の数です。`timeout_sec` までに読み終えられなかった場合は、それまでに一致した項目と `incomplete: true` を返します。

リクエストに `progressToken` がある場合は、`grep` で何ページも読む間、読んだ項目の数を `progress` にした `notifications/progress` を送ります (全体の数は分からないため、`total` は送りません)。  
読み終えたときに、読んだ項目の数の通知を 1 回、間隔にかかわらず送ります。読んだ項目が 0 件の場合は送りません。

#### log_query の続きの取得

- 出力の `next_cursor` は、返した最も古い項目の位置で、それより古い項目が残っている可能性があるときだけ返します (Linux はジャーナルの `__CURSOR`、Windows はイベントの `EventRecordID`)。`cursor` に渡すと、その位置より古い項目から読みます。
- `truncated: true` (出力の上限で古い項目を除外した場合) の `next_cursor` は、除外せずに返した最も古い項目の位置で、除外した項目は次の呼び出しで読めます。`incomplete: true` のときも、返した最も古い項目の位置を返します。
- `unit`、`since`、`until`、`priority`、`log`、`grep` などの絞り込みは、続きの呼び出しでも同じ値を渡します。
- Linux は、最初に `journalctl --version` を 1 回だけ起動して systemd のバージョンを調べ、プロセスの終了まで保持します (`sudo` の有無に関係なく同じ値を使う)。バージョンが 250 以上なら `journalctl --reverse -n N` で最新の `N` 件を直接読みます。バージョンが 250 未満、または判定できない場合は、`journalctl --reverse -n 1` で最新の項目の `__CURSOR` を取ってから読みます (systemd 239 は `--reverse -n N` が最新の `N`-1 件を落とすため)。

#### log_query の構造化フィールド

引数 `fields` を指定すると、出力の各項目に、フィールド名をキー、文字列を値とするオブジェクト `fields` を付けます。項目にない名前は省略し、1 つも該当しない項目には `fields` を付けません。`["*"]` はすべてのフィールドで、名前との併記もできます。名前の数は 100 までです。

- Linux: `journalctl -o json` のフィールド名 (`_COMM`、`_EXE`、`_BOOT_ID`、`_HOSTNAME`、`CONTAINER_NAME`、`_SYSTEMD_UNIT` など)。`*` は、`__CURSOR`・`__REALTIME_TIMESTAMP`・`__MONOTONIC_TIMESTAMP` と、バイナリの値 (JSON で数値の配列になるもの) を返しません。名前で指定したフィールドは、これらも返します (バイナリは文字列に変換)。複数の値があるフィールドは、値を改行で連結します。
- Windows: `Computer`、`UserID` (SID)、`Task`、`Opcode`、`Keywords` (いずれも表示名ではなく、`System` の値そのもの) と、`EventData` の名前付きの値 (`Data Name="..."`)。名前のない `Data` は、名前のないものの順に `Data1`、`Data2` … とします。値が空のものは省略します。

### log_read_file

ログ ファイルを読み取り、または検索します。  
平文と、gzip・bzip2・zstd・xz (`.gz`、`.bz2`、`.zst`、`.xz`。拡張子ではなく先頭のバイトで判定) に対応します。  
複数のファイルを時刻の順にまとめることも、時刻で絞り込むこともできます。  
システム ログ (journald、イベント ログ) には [`log_query`](#log_query) を使います。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: log_read_file の引数 (※ `path` と `paths` のいずれか 1 つ以上が必須。`cursor` を指定する場合は省略できる)

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `path` | string | ※ | ログ ファイル、または glob (`/var/log/app.log*`。ワイルドカードは最後のパス区間に置く) |
| `paths` | string[] | ※ | `path` の後に、指定した順に読む追加のファイルまたは glob |
| `tail_lines` | integer | | 各ファイルの末尾の `N` 行だけを残す (上限は `10000`。超えるとエラー)。`grep` はその行から選ぶ |
| `grep` | string | | 行を選ぶ正規表現 (Go RE2、先読み・後方参照は非対応)。省略時はすべての行を返す |
| `invert_match` | boolean | | `grep` に一致しない行を選ぶ (`grep -v`) |
| `case_sensitive` | boolean | | `grep` で大文字と小文字を区別する (省略時は区別しない) |
| `before`、`after` | integer | | 一致行の前・後に付ける行数 (上限は `50`。超えるとエラー) |
| `max_matches` | integer | | 返す行数 (省略時は `200`、上限は `2000`。超えるとエラー) |
| `offset` | integer | | 読み飛ばす行数 (前回の `next_offset` を渡すと続きを返す) |
| `charset` | string | | 文字コード (省略時は `auto`、[文字コードの指定](#文字コードの指定)) |
| `max_line_bytes` | integer | | 返す各行を切り詰めるバイト数 (省略時は `500`、上限は出力の上限の半分。超えるとエラー) |
| `follow` | boolean | | 追跡を始める。通常の結果に加えて、各ファイルの末尾の位置を `cursor` で返す |
| `cursor` | string | | 前回の結果の `cursor`。その位置より後の追記だけを読む |
| `wait_ms` | integer | | `cursor` と合わせて指定し、追記がなければ最大この時間待つ (省略時は `0` で待たない。上限は `60000` と `--timeout` の小さいほうで、超えるとエラー) |
| `merge` | boolean | | すべてのファイルの行を時刻の順にまとめて返す。各 `matches` に `time` を付ける |
| `since`、`until` | string | | 時刻の絞り込み (`since` 以後、`until` 以前)。形式は [`log_query`](#log_query) と同じ (相対の `30m`・`2h`・`1d`、`2026-10-30 09:00`、RFC 3339)。タイム ゾーンのない時刻は、接続先のタイム ゾーンの時刻とみなす。`since` が `until` より後の場合はエラー |
| `time_format` | string | | 行の先頭の時刻の形式 (省略時は `auto`)。`auto`、`rfc3339`、`iso`、`syslog`、`apache`、または Go の時刻の書式 (`2006-01-02 15:04:05`)。`merge`・`since`・`until` を指定しない場合は適用しない |

Table: log_read_file の出力

| 出力 | 型 | 内容 |
|---|---|---|
| `matches` | object[] | 選んだ行 ([`search_grep`](#search_grep) の `matches` と同じ形式。`path`、`line`、`text`、`before`、`after`、`charset`)。`merge`・`since`・`until` の指定時は、`time` (RFC 3339、タイム ゾーン付き) も付く |
| `files_scanned` | integer | テキストとして読んだファイル数 |
| `skipped` | integer | 走査しなかったファイル数 (バイナリ、読み取れない、破損、時刻を判定できない、追跡できない。`tail_lines` 指定時に展開が上限に達した圧縮ファイルを含む)。理由は `warnings` (追跡できない形式のファイルは `events`) |
| `warnings` | string[] | 警告 |
| `truncated` | boolean | `max_matches` または出力の上限で打ち切った場合に `true` |
| `next_offset` | integer | 打ち切った場合の続きの位置 (`cursor` を指定した呼び出しでは返さず、続きは返した `cursor` で読む) |
| `cursor` | string | `follow` または `cursor` の指定時に、次の呼び出しへそのまま渡す値 |
| `events` | object[] | `follow` または `cursor` の指定時の、ファイルごとの出来事 (`path`、`event`、`message`)。`event` は `rotated`、`truncated`、`error` |

- glob に一致したファイルは、更新時刻の古い順 (同じ時刻は名前順) に読みます。ローテートされたログが時系列で並びます。明示した `path` と `paths` は指定した順です。重複は除きます。1 回の呼び出しで走査できるファイルは 1000 個までで、超える場合は glob を絞るエラーになります。
- 圧縮ファイルは 1 ファイルあたり 256 MiB まで展開します。超えた場合は、残りを走査せず `warnings` に記します。zstd のウィンドウと xz の辞書の大きさは 64 MiB までで、超える入力は破損と同じに扱います。
- 全 OS で動作します。`path` と `paths` は読み取りのパスとして検査します ([パスの検査](#パスの検査))。glob は、一致した各ファイルを開く前に検査します。`cursor` の中のパスも、読む前に同じ検査をします。

#### log_read_file の追跡

`follow` で最初の結果と `cursor` を受け取り、`cursor` を渡して追記だけを繰り返し読みます。

- `cursor` は、対象のファイルごとの「パス、ファイルの識別 (Linux と macOS は device と inode、Windows はボリュームのシリアル番号とファイル ID)、バイト位置」を符号化した不透明な文字列です。値を解釈せず、そのまま次の呼び出しに渡します。
- `follow` の最初の呼び出しは、`tail_lines` などの指定どおりの通常の結果を返し、各ファイルの最後の完結した行の後を `cursor` に入れます。
- `cursor` を指定した呼び出しは、`path`・`paths` を省略すると `cursor` の中のパスを読みます。`path`・`paths` を指定した場合は、`cursor` にないファイルを末尾から追跡します (新しく現れたファイルの既存の内容は返しません)。`tail_lines` は適用しません。`offset` を指定するとエラーです。
- 追記の待ちは、各ファイルの大きさを 250 ミリ秒ごとに調べ、どれかに追記があればすぐに読みます。待つ間に呼び出しが取り消された場合は、取り消しのエラーで終わります。`wait_ms` は `cursor` がないとエラーです。`wait_ms` の上限は `60000` と、サーバーのコマンドの時間制限 (`--timeout`) の小さいほうで、超える値はエラーです (例: `wait_ms must be at most 30000 (--timeout): 40000`)。
- パスのファイルの識別が `cursor` と違う場合は `rotated`、識別が同じで大きさが `cursor` の位置より小さい場合は `truncated` を `events` に入れ、新しいファイルの先頭から読みます。名前を変えられた古いファイルの残り (ローテーションの直前の追記) は読みません。
- 改行で終わっていない末尾の行は返さず、次の呼び出しで行が完結してから返します。
- 開けないファイルは `warnings` に記し、`cursor` の位置を保ちます。
- `grep`、`invert_match`、`case_sensitive`、`before`、`after`、`charset`、`max_line_bytes` は追記にも適用します。行番号は、ファイルの先頭からの番号を引き継ぎます。
- `cursor` を指定した呼び出しで `max_matches` または出力の上限を超えた場合は、返した最後の行 (`after` の行を含む) の直後を `cursor` にして `truncated: true` を返します。続きは `cursor` を渡して読みます。
- `follow` の最初の呼び出しで上限を超えた場合も、`cursor` は各ファイルの最後の完結した行の後です。返しきれなかった行は `cursor` では読めないため、`cursor` を指定せずに、`next_offset` を `offset` に渡して読みます。
- 圧縮ファイル (`.gz`、`.bz2`、`.zst`、`.xz`) と UTF-16 のファイルは追跡できません。`follow` と `cursor` で指定した場合は、そのファイルの `events` に `event: "error"` を入れ、`cursor` に含めません。

```json
{"path": "/var/log/app.log*", "grep": "ERROR|timeout", "tail_lines": 500, "before": 2}
```

#### log_read_file の時系列のまとめと時刻の絞り込み

`merge`、`since`、`until` のいずれかを指定すると、各行の時刻を読み、時刻で並べ、または絞り込みます。

- **時刻の判定**: 行の先頭 (先頭の空白と `[` を除く) から時刻を読みます。`auto` は、ファイルごとに最初の 50 行で最初に一致した形式を、そのファイルに使います (順に `rfc3339`、`iso`、`apache`、`syslog`)。タイム ゾーンのない時刻は、接続先のタイム ゾーンで解釈します。
- **形式**: `rfc3339` は `2026-12-15T20:38:52+09:00` (小数部は `.` と `,`)、`iso` は `2026-12-15 20:38:52` (`T` も可。小数部は `.` と `,`)、`syslog` は `Dec 15 20:38:52`、`apache` は `15/Dec/2026:20:38:52 +0900` です。Go の書式を指定する場合は、行の先頭がその書式に一致する必要があります。
- **年のない時刻** (`syslog` と、年のない Go の書式): ファイルの更新時刻の年とします。更新時刻より後の月日になる場合は前の年とします。
- **時刻のない行**: スタック トレースの続きなど、時刻を読めない行は直前の時刻の行に属するものとし、その行と一緒に並べ、絞り込みます。ファイルの先頭の時刻のない行は、そのファイルの最初の時刻とみなします。
- **時刻を判定できないファイル**: 最初の 50 行に時刻を読める行がないファイルは、結果から除き、`skipped` に数えて `warnings` に記します (エラーにしません。1 つのファイルだけを指定した場合も同じ)。
- **`merge`**: 各ファイルを順に読みながら、時刻の小さい順にまとめます。同じ時刻はファイルの指定の順、同じファイルは行の順です。`grep`、`invert_match`、`max_matches`、`offset`、`next_offset` は、まとめた後の並びに適用します。`before` と `after` は、同じファイルの前後の行です。`tail_lines` は、各ファイルの末尾の `N` 行に適用してからまとめます。同時に開くファイルは 64 個までで、超える場合はエラーです。
- **`since`・`until` だけ**: `merge` なしでも使えます。ファイルの順は変えず、各ファイルの行を絞り込み、`time` を付けます。`tail_lines` は絞り込みの前に適用します。
- `merge`、`since`、`until` と、`follow`・`cursor` の同時の指定はエラーです。
- `merge` の `charset` は、結果を返した時点で最後まで読み終えたファイルの行にだけ付きます。

```json
{"paths": ["/var/log/app/api.log", "/var/log/app/worker.log"], "merge": true, "since": "2h", "grep": "ERROR", "before": 2}
```

### disk_list

ファイル システム (Linux) またはドライブ (Windows) のディスク使用量を返します。

Table: disk_list の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `all` | boolean | | Linux で疑似ファイル システム (`proc`、`sysfs`、`cgroup` 等) も含める |
| `offset` | integer | | 読み飛ばす件数 (前回の `next_offset` を渡すと続きを返す) |
| `io_stats` | boolean | | `disks` とは別に、ブロック デバイスごとの I/O 統計 `devices` を返す (Linux、Windows) |
| `sample_ms` | integer | | `io_stats` と合わせて指定し、速度と `util_percent` を計測する時間 (ミリ秒)。省略または `0` では累積値のみ ([計測の引数 sample_ms](#計測の引数-sample_ms))。`io_stats` なしで指定すると `sample_ms requires io_stats` のエラー |

出力の `disks` 各要素には次の項目が含まれます。

- 共通: `mount`、`device` (Linux)、`type`、`total_bytes`、`used_bytes`、`free_bytes`、`used_percent`、`total`、`free`
- Linux のみ: `inodes_total`、`inodes_free`、`inodes_used_percent`、`read_only` (`ro` でマウント)。`inodes_total` は、inode を持たないファイル システムでは省略する

`used_percent` は `df` と同じ計算 (`使用量 / (使用量 + 現在のユーザーが使える空き) × 100`、小数第 1 位まで。分母が 0 のときは 0) で、予約ブロックは使用にも空きにも数えません。  
出力の上限で打ち切った場合は `truncated: true` と続きの位置 `next_offset` を返します。

`io_stats: true` の場合、出力に `devices` を加えます。`devices` は `disks` の分割 (`offset`) とは別で、最初のページ (`offset` が 0) だけに付けます。各要素の累積値は次のとおりです。

Table: devices の項目 (累積値)

| 項目 | 内容 | Linux (`/proc/diskstats`) | Windows (`IOCTL_DISK_PERFORMANCE`) |
|---|---|---|---|
| `name` | デバイス名 | `sda`、`nvme0n1p1` など | `PhysicalDrive0` など |
| `reads`、`writes` | 完了した読み書きの回数 (累積) | 1 列目、5 列目 | `ReadCount`、`WriteCount` |
| `read_bytes`、`write_bytes` | 読み書きしたバイト数 (累積) | セクター数 × 512 | `BytesRead`、`BytesWritten` |
| `read_time_ms`、`write_time_ms` | 読み書きにかかった時間 (累積、ミリ秒) | 4 列目、8 列目 | `ReadTime`、`WriteTime` (100 ns 単位をミリ秒に換算) |
| `io_time_ms` | I/O を処理していた時間 (累積、ミリ秒) | 10 列目 | 省略 |
| `in_progress` | 処理中の I/O の数 | 9 列目 | `QueueDepth` |

Linux の列の番号は、`/proc/diskstats` の各行のデバイス名より後ろの列を 1 から数えたものです (カーネルの文書 `Documentation/admin-guide/iostats.rst` の Field 1〜Field 10)。

`sample_ms` も指定すると、各デバイスに次の項目を加え、出力に計測の実際の時間 `sampled_ms` を付けます。

Table: devices の項目 (速度)

| 項目 | 内容 |
|---|---|
| `read_bytes_per_sec`、`write_bytes_per_sec` | 1 秒あたりの読み書きのバイト数 |
| `reads_per_sec`、`writes_per_sec` | 1 秒あたりの読み書きの回数 |
| `util_percent` | I/O を処理していた時間の割合 (Linux は `io_time_ms` の差、Windows は 100 − `IdleTime` の割合) |

- Linux は、`ram*` と、すべての値が 0 の `loop*` を除きます (`all: true` ならすべて返します)。パーティションも返します。マウントとの対応は、`disks[].device` (`/dev/sda1`) と `devices[].name` (`sda1`) で取れます。
- Windows は `\\.\PhysicalDrive0` から順に、開けなくなるまで (最大 64 台) 読みます。性能カウンターが無効な環境などで読めない場合は、`devices` を空にし、理由を `io_stats_error` に入れます。

### container_list

Docker と Podman の Engine API (互換 API) に `GET` の要求だけを送り、コンテナーを一覧します。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: container_list の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `socket` | string | | Unix ソケットのパス、または Windows の名前付きパイプ (`//./pipe/docker_engine`)。省略時は、Linux と macOS で `/var/run/docker.sock`、`/run/podman/podman.sock`、`$XDG_RUNTIME_DIR/podman/podman.sock`、`~/.docker/run/docker.sock` の順に、存在するものを使う。Windows は `//./pipe/docker_engine` |
| `all` | boolean | | `true` で停止したコンテナーも返す (既定 `false`) |
| `filter` | string | | 名前とイメージの部分一致 (大文字・小文字を区別しない) |

出力は `containers`、`runtime`、`api_version`、`socket`、`truncated` です。

Table: container_list の出力

| 出力 | 内容 |
|---|---|
| `containers` | `id` (先頭 12 文字)、`names`、`image`、`state`、`status`、`health`、`restart_count`、`created` (RFC 3339、UTC)、`ports` (`0.0.0.0:8080->80/tcp` の形)、`labels` |
| `runtime` | `docker` または `podman` (`/version` の応答から判定) |
| `api_version` | Engine API のバージョン |
| `socket` | 使った接続先 |
| `truncated` | 出力の上限で打ち切った場合に `true`。`filter` で絞り込む |

- `health` と `restart_count` は、一覧の後にコンテナーごとの `inspect` で取ります。動作中のコンテナーだけが対象で、50 件を超える場合は最初の 50 件です。`health` はヘルス チェックのあるコンテナーだけに付きます。
- `socket` は、[`net_request_http`](#net_request_http) の `unix_socket` と同じく、`--allow-host` の `unix:` の規則で検査します。Windows の名前付きパイプも、`//./pipe/名前` の形で同じ規則と照合します。
- ソケットに接続できない場合は、エンジンが動いていないか、権限が足りないことを示すエラーを返します (Docker は `docker` グループへの所属、Podman はユーザーのソケットが必要です)。
- 要求の時間の上限は、サーバーのコマンドの既定の時間 (`--timeout`) です。
- Engine API のソケットへの接続は、そのホストの root と同等の権限につながります。ツールは `GET` だけを送りますが、`--allow-host` の `unix:` の規則で接続先を制限できます。
- containerd (`crictl`、`ctr`) と Kubernetes は対象外です。

```json
{"all": true, "filter": "nginx"}
```

### container_logs

1 つのコンテナーのログを Engine API で読みます (`GET` のみ)。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: container_logs の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `container` | string | ○ | コンテナーの ID (先頭の一部も可) または名前 |
| `socket` | string | | `container_list` と同じ |
| `tail_lines` | integer | | 末尾の行数 (既定 `200`、最大 `10000`。超えるとエラー) |
| `since`、`until` | string | | 時刻の範囲。`log_query` と同じ形式 (`30m`、`2h`、`1d`、`2026-10-30 09:00`、RFC 3339) |
| `grep` | string | | 行を絞り込む正規表現 (Go RE2)。`tail_lines` で取った行の中から選ぶ |
| `case_sensitive` | boolean | | `grep` で大文字・小文字を区別する (既定 `false`) |
| `timestamps` | boolean | | `true` で各行に `time` (エンジンが記録した時刻) を付ける |
| `charset` | string | | ログの文字コード (既定 `auto`。`log_read_file` と同じ) |
| `max_line_bytes` | integer | | 返す 1 行の最大バイト数 (既定 `500`、上限は出力の上限の半分。超えるとエラー) |

- 出力は `lines` (`stream` (`stdout` または `stderr`)、`time`、`text`) と `truncated` です。TTY のコンテナーのログは標準出力と標準エラー出力が分かれないため、`stream` を省きます。
- 出力の上限を超える場合は、古い行から除外して `truncated: true` を返します。
- エンジンの応答が 64 MiB を超える場合は、エラーです。`tail_lines` を減らすか、`since` で範囲を絞ります。
- 存在しないコンテナーは、`container_list` の使用を案内するエラーです。`container` は ID または名前に使える文字 (英数字、`_`、`.`、`-`) だけを受け付けます。
- 接続先の検査、時間の上限、対象外の範囲は `container_list` と同じです。

```json
{"container": "web", "tail_lines": 100, "grep": "error|timeout", "since": "1h"}
```

### sched_list

定期ジョブ (cron、systemd のタイマー、Windows のタスク スケジューラー) を一覧します。変更を行わないツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: sched_list の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `source` | string | | `all` (既定)、`cron`、`systemd`、`windows`。その OS で使えない値はエラー |
| `filter` | string | | `name`、`unit`、`command`、`actions` の部分一致 (大文字・小文字を区別しない) |

出力は `jobs`、`warnings`、`truncated` です。`jobs` の各要素は次の項目を持ち、該当しない項目は省きます。

Table: sched_list の出力の項目

| 項目 | 内容 |
|---|---|
| `source` | `cron`、`systemd`、`windows` |
| `name` | cron はファイル名、systemd はタイマー、Windows はフォルダーを含むタスク名 |
| `schedule` | 書かれたままの予定。cron は 5 つの時刻の項目または `@daily`、`@reboot` など、systemd は `OnCalendar=...`、Windows はトリガーの要約 |
| `command` | 実行するコマンド。systemd はサービスの `ExecStart` |
| `unit` | systemd: タイマーが起動するユニット |
| `actions` | Windows: タスクが実行するプログラムと引数 |
| `user` | 実行ユーザー |
| `enabled` | 有効かどうか (ソースが示す場合だけ) |
| `next_run`、`last_run` | 次回と前回の実行時刻 (systemd は RFC 3339。ただし、`systemctl` の表の出力を読む場合、タイム ゾーンの略称が `backscratcher` のローカルのものと違う時刻は、日時と略称を元の表記のまま返す。Windows は `schtasks` が表示する形式のまま) |
| `last_result` | systemd: サービスの `Result` と `ExecMainStatus` (0 以外の場合)。Windows: 結果のコード (16 進) |
| `file` | cron: 定義しているファイル |

- **cron (Linux)**: `/etc/crontab`、`/etc/cron.d/*` (ユーザーの列あり)、ユーザーの crontab (`/var/spool/cron/crontabs/*`、`/var/spool/cron/*`。ファイル名がユーザー名)、`/etc/cron.{hourly,daily,weekly,monthly}/*` (実行できるファイルを `schedule` の `@hourly` などとして返す) を読みます。環境変数の行とコメントは除きます。`next_run` は計算せず、`schedule` は書かれたままを返します。読めないファイルとディレクトリは `warnings` に入れ、各ファイルは読み取りのポリシー (`--allow-path` など) で検査します。
- **systemd (Linux)**: `systemctl list-timers --all` (JSON の出力が使えるバージョンでは JSON、そうでなければ表) で `name`、`unit`、`next_run`、`last_run` を取り、`systemctl show` で `schedule` と、サービスの前回の結果を取ります。`systemctl` を起動するため、コマンドのポリシー (`--allow-command`、`--deny-command`) の対象です。
- **Windows**: `schtasks /query /fo csv /v` で全フォルダーのタスクを列挙します。列の見出しは表示言語で変わるため、列の位置で読みます。複数のトリガーや操作があるタスクは、`schedule` と `actions` にまとめます。`schtasks` を起動するため、コマンドのポリシーの対象です。
- `source` が `all` のとき、ソースの 1 つが失敗しても、ほかのソースの結果を返し、失敗は `warnings` に入れます。`source` を指定した場合は、失敗をエラーにします。
- macOS は使える `source` がなく、ツールは未対応のエラーを返します。

```json
{"source": "systemd", "filter": "backup"}
```

## 一括取得

### batch_call

読み取り専用のツールを 1 回の呼び出しでまとめて実行します。`core` グループのツールで、`--allow-write` を指定しない既定の状態でも公開します。

Table: batch_call の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `calls` | object[] | | `[{ "tool": "...", "args": {...} }]`。1〜20 件 |
| `preset` | string | | `triage`。`calls` と同時の指定はエラー |

`calls` と `preset` のどちらか一方が必要です。出力は `results: [{ tool, result, error }]` で、指定の順に返します。`result` は各ツールの構造化された出力で、失敗した件は `error` に理由を入れます。ほかの件の実行には影響しません。

- **対象のツール**: 読み取り専用の注釈 (`readOnlyHint`) が付いたツールのうち、今のサーバーで有効なものです。`batch_call` 自身と、`--tools` で無効なツール、今の OS にないツール、変更系のツール、`net_request_http` と `net_exchange` は対象外で、その件の `error` になります。
- **実行**: 各件は、単独の呼び出しと同じ処理 (引数の検査、ポリシー、`--redact`、操作ログ、取り消し) を通ります。操作ログには件ごとに、そのツールの名前の記録が残ります。確認 (`--confirm`) が要るツールは、確認を尋ねられないため、その件の `error` にします。同時に 4 件まで実行します。呼び出しが取り消されると、実行中の件も取り消されます。
- **出力の上限**: 各件の出力の上限は、サーバーの出力の上限 (`--max-output`) を件数で割った値です (最小 4 KiB。`--max-output` が 4 KiB 未満なら、その値)。各ツールが、その上限で `truncated` や `next_offset` を返します。続きが要る場合は、そのツールを単独で呼びます。
- **`triage`**: 次の 5 件を実行する、ホストの初動の調査です。OS で未対応のツールの件は `error` になり、ほかの件は返します。

Table: triage の内容

| ツール | 引数 |
|---|---|
| `sys_get_info` | `sample_ms: 1000` |
| `disk_list` | なし |
| `proc_list` | `sort: "cpu_percent"`、`sample_ms: 1000`、`max_processes: 15` |
| `net_list_listeners` | なし |
| `log_query` | `since: "1h"`、`priority: "err"` (Windows では `"error"`)、`max_entries: 50` |

```json
{"calls": [{"tool": "fs_read", "args": {"path": "/etc/os-release"}}, {"tool": "disk_list"}]}
```

## Windows のレジストリ

Windows 接続先でのみ公開されるツール群 (`admin` グループ) です。  
キーはルート (`HKLM`、`HKCU`、`HKCR`、`HKU`、`HKCC`、または `HKEY_LOCAL_MACHINE` 等) から記述し、区切り文字には `\` と `/` の両方を使用できます。  
`view` に `"64"` または `"32"` を指定すると、64 ビット Windows 上で対象の WOW64 レジストリ ビューにアクセスします。

### reg_read

レジストリ キーのサブキーの一覧と値、または指定した 1 つの値を読み取ります。

Table: reg_read の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `key` | string | ○ | レジストリ キーのパス |
| `value` | string | | 読み取る値の名前 (空文字列は既定値、省略時はサブキー一覧と全値を返す) |
| `view` | string | | `"64"` または `"32"` |
| `offset` | integer | | 一覧で読み飛ばす件数 (サブキー、値の順に数える。前回の `next_offset` を渡すと続きを返す) |

出力は `key`、`subkeys`、`values` (`name`、`type`、`data`、`expanded`、`data_truncated`)、`truncated`、`next_offset` です。  
一覧は出力の上限で打ち切り、`truncated: true` と続きの位置 `next_offset` を返します。  
出力の上限の半分を超える値のデータは切り詰め、`data_truncated: true` を付けます。文字列は文字の境界で切り詰め、`REG_MULTI_SZ` は後ろの文字列を除きます (先頭の文字列だけで上限の半分を超える場合は、その文字列を文字の境界で切り詰めて、1 つだけ返します)。バイナリは、base64 にした後の長さが出力の上限の半分に収まるように、元のバイト列 (出力の上限の約 3/8) で切り詰めます。

型ごとの `data` 表現は次のとおりです。

Table: レジストリの値の形

| type | data の形式 |
|---|---|
| `REG_SZ`、`REG_EXPAND_SZ` | 文字列 (`REG_EXPAND_SZ` は環境変数展開後の値を `expanded` にも格納) |
| `REG_MULTI_SZ` | 文字列配列 (`string[]`) |
| `REG_DWORD`、`REG_QWORD` | 数値 |
| その他 (`REG_BINARY` 等) | base64 文字列 |

### reg_write

レジストリ値を作成・更新します (キーが存在しない場合は作成します)。

Table: reg_write の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `key` | string | ○ | レジストリ キーのパス |
| `value` | string | | 値の名前 (空文字列は既定値、省略時はキーの作成のみ) |
| `type` | string | | `REG_SZ` (既定)、`REG_EXPAND_SZ`、`REG_MULTI_SZ`、`REG_DWORD`、`REG_QWORD`、`REG_BINARY` |
| `data` | any | | 書き込む値 |
| `view` | string | | `"64"` または `"32"` |

出力は `key`、`created_key`、`value` です。

### reg_delete

レジストリ値またはキーを削除します (ルート キー自体の削除は拒否します)。

Table: reg_delete の引数

| 引数 | 型 | 必須 | 内容 |
|---|---|---|---|
| `key` | string | ○ | レジストリ キーのパス |
| `value` | string | | 削除する値の名前 (空文字列は既定値、省略時はキー自体を削除) |
| `recursive` | boolean | | サブキーを含めてキーを再帰削除する (未指定時はサブキーがあるとエラー) |
| `view` | string | | `"64"` または `"32"` |

削除した値またはキーのパスを `deleted` に返します (値を削除した場合は `キー\値の名前`)。

## 検証済みの範囲

次の表は、主に次のツールと項目を対象としています。

- **調査用のツール**: `fs_diff`、`archive_list`、`archive_read`、`log_read_file`、`net_list_connections`、`net_get_config`、`proc_inspect`
- **拡張した項目**: `sys_get_info` のホスト情報、`proc_list`、`disk_list`、`fs_read` の `tail_lines`、`fs_edit` の `diff`、`search_grep`、一覧ツールの `offset` による分割
- **計測・DNS・TLS・待ち受け**: `sys_get_info` の `cpu_usage` と `cgroup`、`proc_list` と `proc_inspect` の `cpu_percent`、`disk_list` の `io_stats`、`net_list_interfaces` の `stats`、`net_check` の `dns_types`・`nameserver`・TLS の項目、`net_list_listeners` の `processes`
- **実行制御と検査**: ジョブとコマンドの同時実行の上限、`job_write` の未完了の書き込み、`job_read` の `until` の照合、対象の照合、プロキシ経由で解決できない宛先名

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
|---|---|---|
| カーソル、件数と出力量の境界、公開状態 | 検証済 | 自動テスト (WSL, Oracle Linux 8.10, amd64, glibc 2.28, Go 1.27.5) |
| Linux での上記すべてのツールと項目 | 検証済 | CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、glibc、Go 1.27.5) および自動テスト (`go test -race ./internal/tools ./internal/server`) |
| OS 共通の処理 (`fs_diff`、`archive_list`、`archive_read`、`log_read_file`、`fs_read` の `tail_lines`、`fs_edit` の `diff`、一覧の分割) の Windows と macOS での動作 | 検証済 | CI (`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| Windows の `net_list_connections`、`net_get_config`、`proc_inspect`、`sys_get_info` のホスト情報、`proc_list` の `cpu_time_ms`・`threads`・`vsz_bytes` | 検証済 | CI (`windows-latest` (Windows Server 2025)、Go 1.27.5) |
| Linux の musl 環境 | 未検証 | なし |
| `net_request_http` の `auto` の上限 (base64 の上限より大きく出力の上限より小さいテキストを切らないこと、出力の上限を超えるテキストの切り詰め、同じ大きさのバイナリの base64 の上限での切り詰めと `max_bytes`) と `headers_multi` (カンマを含む複数の `Set-Cookie`、単一の値のヘッダーを含めないこと、該当がないときの省略) | 検証済 | `httptest` のサーバーによる自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| `search_grep` の `cursor` と `next_cursor` (`offset` による続きと一致すること、前のファイルを開かないこと、走査順での位置、ファイルの増減と `cursor` のパスの削除、条件の違う `cursor`・壊れた `cursor`・`offset` との同時指定のエラー、`multiline` で同じ行に複数の一致があるとき) と `group_by_file` (形、`content` 以外のエラー、ファイルの途中で終わるページの続き) | 検証済 | 用意した木による自動テスト (`internal/tools`)。CI は `net_request_http` の `auto` の上限の行と同じ |
| `cursor` を使う続きの取得の、巨大な木での速度 | 未検証 | なし |
| `log_read_file` の追跡 (`follow`、`cursor`、`wait_ms`。追記の読み取り、行の途中の扱い、`rotated` と `truncated`、待ちと取り消し、`max_matches` を超えたときの `cursor`、`.gz` のエラー、`cursor` のパスの検査、引数の検査) | 検証済 | 自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| `log_query` の `cursor` と `next_cursor` (Linux: 記録した `journalctl` の出力によるページの継続、`next_cursor` の有無。Windows: `EventRecordID` による継続) | 検証済 | 自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、Go 1.27.5) |
| `journalctl --version` の判定と、systemd 250 以上での `--reverse -n 1` の省略 | 検証済 | 自動テスト (`internal/tools`。バージョン 239、249、250、判定できない出力)。CI (`ubuntu-latest` (amd64))。実際のジャーナルで `journalctl --reverse -n N` が最新の `N` 件を返すことの確認は、`journalctl` がない、またはジャーナルが空の環境では省く |
| systemd 250 未満の実環境での `log_query` | 未検証 | なし |
| `log_query` の `fields` と `case_sensitive` (記録した JSON と RenderedXml による名前の指定、`*` の除外の規則、`Data1`、`Data2` …) | 検証済 | 自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、Go 1.27.5) |
| 実際のジャーナルとイベント ログの項目が `fields` で返ること | 未検証 | なし |
| `sample_ms` の範囲の検査と取り消し、`cpu_usage` (`/proc/stat` と `GetSystemTimes` の差からの割合、列が少ない古い形式)、`cpu_percent` と `sort: cpu_percent` (PID の再利用と計測中の起動・終了の扱い、CPU を使う子プロセスでの実測)、`disk_list` の `io_stats` (`/proc/diskstats` の解釈と除外の規則、速度と `util_percent`、`devices` の実測) | 検証済 | 自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、Go 1.27.5) |
| `net_list_interfaces` の `stats` と `sample_ms` (用意した `/sys/class/net` の木と `MIB_IF_ROW2` の値からの変換、速度の計算とカウンターの減少の扱い、実際のインターフェイスでの値が負でないこと) | 検証済 | 自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、Go 1.27.5) |
| `net_check` の `dns_types` と `nameserver` (A、AAAA、CNAME、MX、TXT、SRV、NS、PTR、種別ごとの失敗、切り詰められた応答の TCP での再試行、解決したアドレスへの接続、未知の種別と不正な `nameserver`、`--deny-private` による拒否) | 検証済 | テスト中に起動する、127.0.0.1 の UDP と TCP の DNS サーバーによる自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| `net_check` の `dns_types` の、`nameserver` を指定しない OS の設定のネーム サーバーへの問い合わせ、外部のネーム サーバーへの問い合わせ | 未検証 | なし |
| `tls` の `cipher_suite`、`alpn`、`ip_sans`、`sha256`、`tls_chain` の `chain` (`h2` と `http/1.1` の合意、サーバーが送る証明書の順、`is_ca`) | 検証済 | `httptest` の TLS サーバーによる自動テスト (`internal/tools`)。CI は `net_check` の `dns_types` の行と同じ |
| `net_list_listeners` の Linux での、プロセスごとの走査と `processes` (複数のプロセスが共有するソケット、同じソケットを複数の FD で持つ場合、持ち主のない待ち受け、存在しない `/proc`) | 検証済 | 用意した `/proc` の木を使う自動テスト (`internal/tools`)。実際の待ち受けでの `pid` の確認は、CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、Go 1.27.5) |
| 実際の nginx の worker など、実環境で複数のプロセスが共有するソケットの `processes` | 未検証 | なし |
| `tasklist` が拒否される接続 (管理者でないユーザーの SSH など) での、Windows の `net_list_listeners` と `net_list_connections` の `process` | 検証済 | CI (`ssh-windows` ジョブの `ssh-windows-space.test.sh`、Windows Server 2025)。グループ `Users` と `openssh users` のユーザーの SSH 接続で、`tasklist` が `Access denied` になり、sshd のソケットの `process` が返ることを確認 |
| macOS での `net_list_interfaces` の `stats` の省略 | 未検証 | なし |
| `sys_get_info` の `cgroup` (cgroup v2) | 検証済 | 自動テストと CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)) |
| `sys_get_info` の `cgroup` の cgroup v1、hybrid、cgroup namespace のないコンテナー、上の階層の上限、読めない項目の省略 | 検証済 | 用意した `mountinfo`、`/proc/self/cgroup`、cgroup のファイルの木を使う自動テスト (`internal/tools`)。実環境では未検証 |
| 実際に `steal` が発生する仮想マシンでの `cpu_usage` の `steal_percent` | 未検証 | なし |
| cgroup v1 と hybrid の実環境での `cgroup` | 未検証 | なし |
| 性能カウンターが無効な Windows での `disk_list` の `io_stats_error` | 未検証 | なし |
| macOS とそのほかの OS での `cpu_usage`、`cpu_percent`、`cgroup` の省略 | 未検証 | なし |
| `--max-jobs` と `--max-exec` (既定値、`0` で無制限、上限での即時エラー、終了済みジョブを数えないこと、調査ツールの内部コマンドを数えないこと) | 検証済 | 自動テスト (`internal/config`、`internal/jobs`、`internal/tools`、`cmd/backscratcher`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| `job_write` の未完了の書き込み (前の入力を待ち時間の範囲で待つこと、待ち時間内に書き終わらないときのエラー、`close` による EOF の予約、`input` と `close` の同時指定、`job_stop` とジョブ終了が書き込みを待たないこと) | 検証済 | 自動テスト (`internal/jobs`、`internal/tools`)。CI は `--max-jobs` と `--max-exec` の行と同じ |
| 終了済みジョブの保持 (80 件の同時終了で 50 件になること、先に開始して最後に終了したジョブが残ること、実行中のジョブを破棄しないこと、破棄したジョブの `not found` のエラー) | 検証済 | 自動テスト (`internal/jobs`)。Linux (amd64)、Go 1.27.5 |
| `job_write` の取り消しと検査の順序 (取り消しが前の入力の待ちだけを終えること、変換できない `input` で端末の大きさと `close` が変わらないこと、疑似端末の入力を閉じると EOF が届くこと) | 検証済 | 自動テスト (`internal/jobs`、`internal/tools`)。Linux (amd64)、Go 1.27.5 |
| `job_read` の、出力の到着による待機と、`until` の照合範囲 (新しい出力と手前の最大 64 KiB) | 検証済 | 自動テスト (`internal/limit`、`internal/tools`)。CI は `--max-jobs` と `--max-exec` の行と同じ |
| `--confirm` の承認を尋ねた時点の対象の状態 (有無、種類、同一性、通常ファイルとシンボリック リンクのサイズと更新時刻、リンクの参照先) との照合。確認の有無にかかわらず、`fs_write`、`fs_edit`、`fs_mkdir`、`fs_chmod`、`fs_move`、`fs_copy` のコピー先、`fs_symlink`、`fs_remove`、`net_request_http` の `save_to` の操作直前に行う同一性の確認 | 検証済 | 自動テスト (`internal/tools`)。Linux。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5)。Unix の `O_NOFOLLOW` は Linux と macOS の CI |
| Windows で開いたハンドルの同一性の照合 | 検証済 | 自動テスト (`internal/tools`)。CI (`windows-latest`、Windows Server 2025) |
| プロキシ経由の `net_request_http` の `--deny-unresolved` (既定は通し、`result.reason` に `unresolved: denied ranges not checked` を記録する。指定すると拒否する。`--deny-private` がなければ何もしない) | 検証済 | 自動テスト (`internal/tools`、`internal/server`、`internal/policy`)。CI は `--max-jobs` と `--max-exec` の行と同じ |
| `fs_du` (`depth`、`top`、`total`、`apparent`、既定の読み取り専用と `--tools` での公開、読み取りのポリシーによる拒否、シンボリック リンクをたどらないこと、取り消しのエラーと時間切れの `incomplete`、引数の検査) | 検証済 | 自動テスト (`internal/tools`、`internal/server`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| `fs_du` の、同じファイルへのハード リンクを 1 回だけ数えること | 検証済 | 自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| `fs_du` の Windows での動作 (見かけの大きさの集計。ハード リンクは数え分けない) | 検証済 | 自動テスト (`internal/tools`)。CI (`windows-latest` (Windows Server 2025)、Go 1.27.5)。リンクの作成には権限が要るため、リンクの項目はテストで省く |
| `fs_du` の、ブロック数による `bytes` の `du` との一致、別のファイル システムに入らないこと (`cross_filesystems`)、非常に大きな木での時間 | 未検証 | なし |
| `data_query` (JSON、JSONL、YAML、CSV、TSV、INI の読み取り、`auto` の判定、jq の式、`max_results` による打ち切り、`$ENV` と `env` が空であること、`input` と `inputs` のエラー、32 MiB の上限、時間切れと取り消し、既定の読み取り専用での公開、読み取りのポリシーによる拒否、引数の検査) | 検証済 | 自動テスト (`internal/tools`、`internal/server`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| `sqlite_query` (行の取得、`params`、`max_rows`、スキーマと `row_counts`、書き込み・複数の文・`ATTACH`・書き込みの `PRAGMA` の拒否と、データベースが変わらないこと、時間切れ、既定の読み取り専用での公開、読み取りのポリシーによる拒否、引数の検査) | 検証済 | 自動テスト (`internal/tools`、`internal/server`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| `sqlite_query` の、`-shm` を作れない WAL のデータベースでの `immutable=1` による読み取り | 検証済 | 自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、Go 1.27.5)。Windows と macOS では、ディレクトリの権限による再現ができないため、テストを飛ばす |
| `sqlite_query` の、`-shm` を作れない WAL のデータベースの、Windows と macOS での読み取り、WAL に変更が残るデータベース、32 MiB を超える `data_query` の入力 (疎なファイルを作れない環境)、破損したデータベース | 未検証 | なし |
| `log_read_file`、`archive_list`、`archive_read` の bzip2・zstd・xz (内容による形式の判定、`.tar.bz2`・`.tbz2`・`.tbz`・`.tar.zst`・`.tzst`・`.tar.xz`・`.txz` の一覧と読み取り、単独の `.bz2`・`.zst`・`.xz`、拡張子と内容の不一致、壊れた入力、zstd のウィンドウと xz の辞書の上限) | 検証済 | 自動テスト (`internal/tools`。`.bz2` は `bzip2` で作ってリポジトリに置いたデータ、`.zst` と `.xz` はテストの中で作ったデータ)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| 実際の `tar`、`zstd`、`xz`、`bzip2` コマンドが作るアーカイブのうち、上のテスト用のデータ以外 | 未検証 | なし |
| `log_read_file` の `merge`、`since`、`until`、`time_format` (各形式の時刻の判定、年のない `syslog` の年の補い、時刻のない行の扱い、複数ファイルのまとめの順、`tail_lines` との組み合わせ、時刻を判定できないファイルの `warnings`、`follow` との同時の指定のエラー) | 検証済 | 自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| `log_read_file` の、接続先のタイム ゾーンが UTC 以外の環境での、タイム ゾーンのない時刻の解釈 | 未検証 | なし |
| `container_list` と `container_logs` (Unix ソケットで待ち受ける Engine API の模擬サーバーによる、Docker と Podman の判定、一覧と `inspect` の `health`・`restart_count`、`filter`、多重化したログと TTY のログ、`since`・`grep`・`timestamps`、出力の上限での古い行の除外、64 MiB を超える応答のエラー、`GET` 以外を送らないこと、ポリシーによる拒否、接続できない場合と応答しない場合の取り消し、引数の検査) | 検証済 | 自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5)。`windows-latest` では引数の検査とポリシーによる拒否だけを実行し、模擬サーバーの試験は省く |
| Linux の Podman 4.9.4 (rootless、`$XDG_RUNTIME_DIR/podman/podman.sock`) での `container_list` と `container_logs` (`stdout` と `stderr` の区別、`timestamps`) | 検証済 | 実機 (Oracle Linux 8.10、x86_64)。自動テストの `TestContainerLive` は、到達できるエンジンがあれば実行し、なければ省く |
| Docker での `container_list` と `container_logs` (テストが起動した busybox のコンテナーの一覧とログ) | 検証済 | 自動テスト (`TestContainerLive`。`docker` があればコンテナーを起動して確かめる)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64) のランナーの Docker、Go 1.27.5) |
| 実際のコンテナーの、64 MiB を超えるログでの `container_logs` のエラー (約 79 MB のログ。`tail_lines` を減らすと読めること) | 検証済 | 実機 (WSL2 の Oracle Linux 8.10、x86_64、Podman 4.9.4 (rootless)) |
| Windows の名前付きパイプ (`//./pipe/docker_engine`) での接続、Windows の Docker | 未検証 | なし (標準ライブラリの `os.OpenFile` でパイプを開く実装で、Windows 上では動かしていない) |
| `sched_list` の cron (用意したファイルの木による `/etc/crontab`・`/etc/cron.d` のユーザーの列、環境変数の行とコメントの除外、`@reboot` などの特別な文字列、ユーザーの crontab、`/etc/cron.<期間>` の実行できるファイル、読めないファイル、読み取りのポリシーによる拒否) | 検証済 | 自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、Go 1.27.5)。Windows と macOS では省く |
| `sched_list` の systemd (記録した `systemctl list-timers` の JSON と表、`systemctl show` の `TimersCalendar`・`TimersMonotonic`・`Result`・`ExecMainStatus`・`ExecStart` の解析) と Windows (記録した `schtasks /query /fo csv /v` の解析: 複数のトリガーと操作、見出しの繰り返し、16 進の結果) の解析、引数の検査と macOS のエラー | 検証済 | 自動テスト (`internal/tools`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| Linux の systemd 239 の実機での `sched_list` (表の出力と、`systemctl show`) | 検証済 | 実機 (Oracle Linux 8.10、x86_64)。自動テストの `TestSchedLive` は、`systemctl` が使えれば実行し、使えなければ省く |
| `sched_list` の systemd の JSON の出力 (systemd 259) と、Windows のタスク スケジューラー (英語の表示の `schtasks`) の実際のジョブ | 検証済 | 自動テスト (`TestSchedLive`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、Go 1.27.5) |
| Windows のタスク スケジューラーの、日本語など英語以外の表示言語での `schtasks` の出力 | 未検証 | なし |
| `batch_call` (指定の順の結果、対象外・未知のツール・自身・変更系のツールの `error`、引数の検査、ポリシーと `--redact`、件ごとの操作ログ、確認が要るツールの拒否、出力の上限の配分、取り消し、既定の読み取り専用での公開、`triage` の 5 件) | 検証済 | 自動テスト (`internal/server`)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| `fs_copy`、`log_query`、`job_read` の進捗の通知 (`progressToken` の有無、`fs_copy` の全体のバイト数と完了の通知とファイルの名前、`log_query` の読んだ項目の数と `total` を送らないこと、`job_read` の待機中の通知と待たない呼び出しで通知しないこと) | 検証済 | 自動テスト (`internal/tools`。`log_query` は模擬のログの読み取りで `scanLog` を直接呼び出す)。CI (`ubuntu-latest` (amd64)、`ubuntu-24.04-arm` (arm64)、`windows-latest` (Windows Server 2025)、`macos-latest` (arm64)、`macos-26-intel` (amd64)、Go 1.27.5) |
| 実際のジャーナルとイベント ログの読み取りでの `log_query` の進捗の通知 | 未検証 | なし |
| 各エージェントの MCP クライアントが進捗の通知を表示すること | 未検証 | なし |
| `fs_read` の長い行の欠落の通知 (`line_start` と `tail_lines` の両方で、1 行が出力の上限を超える場合と、上限の位置が 3 バイトと 4 バイトの文字の途中に当たる場合の `truncated` と `sha256` の省略、範囲より前の長い行は報告しないこと) | 検証済 | 自動テスト (`internal/tools`)。Linux (amd64)、Go 1.27.5 |
| `fs_read` の `text` のバイト範囲で、1 文字が `max_bytes` に入らない場合のエラー (「日本語」の `max_bytes` 1 と 2、`offset` 付き、Shift_JIS、ファイルの末尾で途切れた文字) と、広げた幅での復元 | 検証済 | 自動テスト (`internal/tools`)。Linux (amd64)、Go 1.27.5 |
| `fs_read` の `line_start` に `int` の最大値、`max_lines` に上限 (100000) を渡した場合、`next_line` が `line_start` 以上であること | 検証済 | 自動テスト (`internal/tools`)。Linux (amd64)、Go 1.27.5 |
| 数値引数の範囲の規則 (上限を超える値と負の値が、引数の名前・上限・値を含む入力エラーになること、上限と `0` が受け付けられること。時間、バイト数・行数、件数、`cols`・`rows` の各表の引数、`job_start` の明示した `timeout_sec`、`fs_read` の `max_bytes` 65537・`max_lines` 100001・負の `line_start`、9223372037 秒以上の `timeout_sec`、`job_start` と `job_write` の `cols` 70000 と、`job_write` が端末の大きさを変えないこと、`log_read_file` の `wait_ms` の上限、負の `offset`) | 検証済 | 自動テスト (`internal/tools`、`internal/config`)。Linux (amd64)、Go 1.27.5 |
| `--init-timeout` が `--max-timeout` を超える場合の起動時のエラー | 検証済 | 自動テスト (`internal/config`、`cmd/backscratcher`)。Linux (amd64)、Go 1.27.5 |
| `fs_read` の `truncated` と `sha256` (上限を超える `max_bytes` 65537 がエラーで、全文の返却に `truncated` が付かないこと、上限までの `max_bytes` で続きがあるファイル、`max_bytes` の省略、`text` と `base64`) | 検証済 | 自動テスト (`internal/tools`、`internal/server`)。Linux (amd64)、Go 1.27.5 |
| 取り消した呼び出しが取り消しのエラーを返すこと (`fs_read` の各モードと行・末尾・改行数の読み取り、`fs_list`、`fs_stat`、`fs_manifest`、`search_grep` の行の走査と `multiline`、`fs_du`、`fs_diff`、`fs_edit`、`data_query`、パスの補完) | 検証済 | 自動テスト (`internal/tools`、`internal/wire`)。Linux (amd64)、Go 1.27.5 |
| `fs_write` の `newline` (`cr` と `mixed` を `fs_read` の値のまま渡して元のバイト列を保つこと、`lf`、`crlf`、`cr` が CRLF、LF、単独の CR のすべてを変換すること) | 検証済 | 自動テスト (`internal/textenc`、`internal/tools`)。Linux (amd64)、Go 1.27.5 |
| `fs_stat` と `fs_list` などの種別 (`file`、`dir`、`symlink`、`other`) の判定 | 検証済 | 自動テスト (`internal/fswalk`)。Linux (amd64)、Go 1.27.5 |
| Windows の `reg_read` と `reg_delete` の取り消し (取り消し済みの呼び出しが、値の一覧、値の指定、サブキーだけのキーの読み取りと、値、キー、再帰の削除で取り消しのエラーを返し、何も削除しないこと、一覧を読んだ後の取り消し、再帰の削除の途中の取り消しで残りのキーと指定したキーが残ること) | 検証済 | 自動テスト (`internal/tools`)。CI (`windows-latest` (Windows Server 2025、amd64)、Go 1.27.5) |
| 読み取り中に取り消した場合の、巨大なファイルでの応答時間 | 未検証 | なし |
| `svc_control` の、Linux のシステム ユニット (`sudo: true`) の `start`、`stop`、`mask`、`unmask`、`reset-failed`、`daemon-reload`、起動に失敗したユニットのエラー、`wait_sec` の時間切れの `in_progress` | 検証済 | 自動テスト (テスト専用のユニットを `/run/systemd/system` に置く)。CI の ubuntu-latest (systemd 259) |
| `svc_control` の、Linux の `--user` の `daemon-reload` | 検証済 | 自動テスト。CI の ubuntu-latest |
| `svc_control` の、Windows の `pause` と `continue` | 検証済 | Windows 11 (ビルド 26300.9974、amd64) の仮想マシンへ ssh (OpenSSH_for_Windows 9.5p2) で接続し、昇格した管理者の `backscratcher` から `seclogon` に対して実行 |
| `svc_control` の、Windows の実際のサービスでの時間切れ (`stop` の `in_progress` と、`restart` のエラー) | 検証済 | 自動テスト (テスト専用のサービスを登録する)。CI の windows-latest (Windows Server 2025) |
| `svc_control` の、開始の途中で終了する Windows のサービスのエラー (`start`、`restart`)、終了コード 0 で終わるサービスの `start`、停止の途中での `start` のエラー | 検証済 | 同上 |
| `svc_control` の `pause` と `continue` の、途中で止まった Windows のサービスのエラー | 検証済 | 自動テスト (用意した状態の並びを使う)。実際のサービスでは未検証 |
| `svc_control` の `restart` の、停止に時間のかかる既存の Windows のサービス | 検証済 | Windows 11 Enterprise (ビルド 26300、x64、Hyper-V の仮想マシン) へ SSH で接続し、IIS の `W3SVC` を、応答に 15 秒かかる ASP の要求の処理中に再起動した。`wait_sec` が既定の 30 では、要求が終わるまで約 15 秒待って開始した。`wait_sec: 3` では、停止が終わらず開始していないことを示すエラーになり、停止した後は、`start` を実行するまで `stopped` のままだった |

## 制限

- `cpu_usage` と `cpu_percent` は Linux と Windows のみ、`cgroup` は Linux のみです。そのほかの OS では、これらの項目を省略します。`disk_list` は、そのほかの OS ではツール自体が未対応のエラーを返します。
- Windows は、`iowait_percent`、`steal_percent`、`io_time_ms` を返しません。
- Linux の CPU 時間はクロック ティック単位のため、短い `sample_ms` では `cpu_usage` と `cpu_percent` の粒度が粗くなります。
- `net_list_interfaces` の `stats` は Linux と Windows のみです ([`net_list_interfaces`](#net_list_interfaces))。
- `net_check` の `nameserver` は IP アドレスのみで、ホスト名は指定できません。DNS の問い合わせは UDP (切り詰められた応答は TCP) のみで、DoT と DoH は対象外です。`nameserver` を指定した A・AAAA の解決は Go の実装で、OS の名前解決 (キャッシュ、systemd-resolved、Windows の NRPT など) と結果が異なることがあります。hosts ファイルの扱いは、Go の実装が OS の設定から決めます。
- `net_check` の `alpn` は、`net_check` が提示する `h2` と `http/1.1` の範囲で合意した結果です。
- `net_list_listeners` の `processes` は、Linux で読めるプロセスだけが対象です (非 root では他ユーザーのプロセスを含みません)。待ち受けのソケットを共有する別のプロセスを見つけるため、すべてのプロセスの `/proc/<pid>/fd` を読みます。
- Windows の `disk_list` の `devices` は、最大 64 台です ([`disk_list`](#disk_list))。
- `net_list_connections`、`net_get_config`、`proc_inspect` は Linux と Windows のみです。その他の OS (macOS) ではエラーを返し、代わりに使うコマンドを案内します。
- `proc_inspect` は、Windows では返さない項目があり、Linux で他ユーザーのプロセスの詳細を読むには root が必要です ([`proc_inspect`](#proc_inspect))。
- `archive_list` と `archive_read` は、アーカイブを書き込まず、展開もしません。圧縮した tar の走査は展開後 1 GiB で止まり (`incomplete`)、`archive_read` の展開は 64 MiB までです。`.7z`、`.rar` は扱いません。単独の `.bz2`・`.zst`・`.xz` も `.gz` と同じ上限で読みます。zstd のウィンドウと xz の辞書の大きさは 64 MiB までで、超える入力はエラーにします。
- `log_read_file` は 1 回に 1000 ファイルまで、圧縮ファイルは 1 ファイルあたり展開後 256 MiB までです。`merge` は 64 ファイルまでです。
- `log_read_file` の追跡は、圧縮ファイルと UTF-16 のファイルを扱いません。ローテーションの直前に古いファイルへ書かれた行は読みません。`cursor` の位置はバイト位置のため、ファイルを書き換えても同じ大きさと識別のままなら、変更を検出できません。
- `log_query` の `next_cursor` は、古い項目が残っている可能性があるときに返すため、最後のページが全件でぴったり埋まる場合は、次の呼び出しが空の結果になります。
- `log_query` の `cursor` を使う続きの取得では、ログの内容が呼び出しの間に消えた (ジャーナルの回収、イベント ログの上書き) と、続きが欠けることがあります。
- `log_read_file` の `merge`・`since`・`until` は、行の先頭の時刻だけを読みます。行の途中の時刻、複数行にまたがる形式 (JSON の行の中の時刻など)、最初の 50 行に時刻がないファイルは扱いません。ファイルの中で時刻が前後している場合も、ファイルの行の順を保つため、結果全体は時刻の順になりません。`merge` は 64 ファイルを同時に開き、`tail_lines` 指定時は各ファイルの末尾の行を (最大 `10000` 行) 保持します。
- `fs_du` の `bytes` は、実際に使うブロックの場合、ファイル システムの報告するブロック数 (512 バイト単位) の合計です。Windows、およびブロック数を報告しない環境では、見かけの大きさです。ハード リンクの判定のため、複数のリンクがあるファイルの識別子を保持します。
- `data_query` は、ファイル全体をメモリに読んでから式を評価します。式の評価の途中の結果は、メモリの使用量を制限しません。`input_filename`、`now`、`debug`、`stderr` など、jq の組み込みのうち gojq が持つものはそのまま使えます。
- `data_query` の CSV・TSV の値はすべて文字列で、数値や真偽値には変換しません。INI の値も同じです。INI の引用符、行をまたぐ値、変数の展開は扱いません。
- `sqlite_query` は、データベースを書き換えず、`-wal` が残る場合はその内容を読みます。`immutable=1` で開いた場合は、WAL に残る変更を読みません。読み取りだけの接続でも、WAL のデータベースを開くと、`-shm` のファイルを作ることがあります。
- `sqlite_query` は、1 つの文だけを実行します。文の中の関数 (`random()` など) の呼び出しは止めません。仮想表のモジュールは `modernc.org/sqlite` に含まれるものだけを使えます。
- `fs_diff` は 32 MiB を超えるファイルと、バイナリ ファイルを比較しません。
- `fs_copy` の進捗の通知の `total` は、コピーの前に数えた通常ファイルの大きさの合計です。コピーの間にファイルが大きくなると、`progress` が `total` を超えることがあります。1 MiB より小さいファイルのコピーは、1 つのファイルの中では通知を分けません。
- `job_read` の進捗の通知は、`wait_sec` で待っている間だけです。待っている間に新しい出力が届いても、出力の内容や量は通知に含めません。
- `log_query` の進捗の通知は、`grep` で複数のページを読む場合だけ途中経過を送ります。`grep` を指定しない場合は、読み終えた時点の 1 回だけです。
- 一覧ツールの続きの取得は、結果を最初から集め直して `offset` で読み飛ばします。呼び出しの間に対象が変わると、続きが前の結果とずれることがあります。
- `search_grep` の `cursor` は、前のファイルを開かずに、ディレクトリの一覧は読みます。続きを返す位置は、`cursor` を作った時点のパスと行で決まるため、呼び出しの間に同じファイルの前の部分の行が増減すると、続きが重複したり欠けたりします。
- `search_grep` の `cursor` は、検索の条件を要約値で照合します。ファイルの内容までは照合しません。
- `net_request_http` の `auto` で、`Content-Type` が文字コードを宣言したテキストは、UTF-8 に変換した結果が出力の上限を超えることがあります。
- `job_read` の `until` では、64 KiB を超えてまたがる一致は検出できないことがあります。
- `until` の照合範囲は行の途中から始まることがあります。`(?m)` を付けない `^` は、出力の途中に一致することがあります。
- Windows では、標準入力のパイプでブロックしている書き込みは、標準入力を閉じても中断しません。バックグラウンドの書き込みは、プロセスが終了したときに終わります。`job_write` はその書き込みを呼び出しの待ち時間の範囲で待ち、`job_stop` は待ちません。
- [対象の照合](#対象の照合) は、対象のパスそのものの付け替えを防ぎます。親ディレクトリを付け替えた場合は防げません。照合からシステム コールまでの間に対象が変わった場合も防げません。
- 承認時点の照合は、シンボリック リンクについてはリンク自身の有無、種類、同一性、サイズ、更新時刻、参照先の文字列を見ます。リンクの参照先の内容が変わっても、リンク自身が変わらなければ、この照合では見えません。
- プロキシ経由の `net_request_http` では、接続先の `backscratcher` が解決したアドレスと、プロキシが解決して接続するアドレスが同じである保証はありません。`--deny-unresolved` を指定しても、アドレスが異なる場合は防げません。
- `container_list` と `container_logs` は、containerd (`crictl`、`ctr`) と Kubernetes に対応しません。Engine API のソケットへの接続は、そのホストの root と同等の権限につながります ([`container_list`](#container_list))。
- `container_logs` は、応答全体を最大 64 MiB まで読んでから行に分けます。64 MiB を超える応答はエラーです。`tail_lines` は最大 `10000` で、続きを読む引数 (`offset`) はありません。出力の上限を超えるときは、古い行を除外します。
- `container_list` の `health` と `restart_count` は、動作中の最初の 50 件だけです。出力の上限で打ち切ったときの続きを読む引数はなく、`filter` で絞ります。
- Windows の名前付きパイプは、標準ライブラリの `os.OpenFile` で開きます (専用のライブラリは使いません)。パイプがすべて使用中のときは約 1 秒再試行して、エラーにします。
- `sched_list` の cron は Linux だけです。cron の `schedule` は書かれたままで、`next_run` と `last_run` は返しません。`/etc/cron.<期間>` のファイルは、実行できるものを `@hourly` などの予定として返し、`run-parts` の名前の規則 (拡張子のあるファイルの除外など) は適用しません。
- `sched_list` の Windows は、COM を使わず `schtasks /query /fo csv /v` を使います。`next_run` と `last_run` は `schtasks` が表示する形式 (地域の設定による) のままで、`enabled` は英語と日本語の表示だけを判定します。ほかの表示言語では省きます。
- `sched_list` の systemd はシステムのタイマーだけで、ユーザーのタイマー (`systemctl --user`) は対象外です。`schedule` は `OnCalendar` などの指定を `systemctl show` の表示のまま返します。
- `batch_call` は、読み取り専用の注釈が付いたツールだけを実行し、確認 (`--confirm`) が要るツールは実行しません。1 回の呼び出しは 20 件までで、各件の出力の上限は、件数が多いほど小さくなります ([`batch_call`](#batch_call))。
