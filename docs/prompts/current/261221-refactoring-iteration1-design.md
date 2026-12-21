<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-21 23:02:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53Q5mrPWqKn1DY9c5Xs
稼働 OS: Linux (WSL)
上流文書: `261221-refactoring-iteration1-overview.md`、`261221-refactoring-iteration1-discussion.md`、`261221-refactoring-iteration1-lightadr.md` (削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261221 コード調査残課題対策 1 最終仕様

ファイル名: `261221-refactoring-iteration1-design.md`

コード調査で見つかった課題 `BL-001`〜`BL-038` (38 件) と、指摘を再確認したときに見つかった不具合への対処を定めます。課題の ID は対策元の残課題一覧 (`261221-refactoring-backlog.md`) の ID です。

## 目的と範囲

- 38 件すべてに対処し、見送る課題はありません。再確認で見つかった不具合も、この案件で直します。
- 方針は、最終的な形が単純で堅牢になり、一般的な道具の利用者が想起しやすい挙動と文書になることを基準に選んでいます。変更量や、既存の呼び出しとの互換は基準にしていません。
- リリースはしません。成果は `main` へのマージまでです。

> [!IMPORTANT]
> 上限を超える引数と負の数の引数は、黙って上限や既定値に変えるのをやめ、入力エラーにします ([引数の範囲の規則](#引数の範囲の規則))。いままで上限を超える値を渡していたクライアントは、エラーになります。エラーの文に上限の値を入れるので、それを見て直せます。

## 引数の範囲の規則

すべてのツールの数値の引数に、次の規則を適用します。

1. **上限を超える値は入力エラー**: 上限を超える値は、上限まで下げずに入力エラーにします。何も実行せず、文には引数の名前、上限、指定した値を入れます。例: `max_entries must be at most 10000: 20000`。上限がサーバーの設定で決まる引数は、設定の名前も入れます。例: `timeout_sec must be at most 1800 (--max-timeout): 3600`、`max_bytes must be at most 65536 (--max-output): 100000`。
2. **負の値は入力エラー**: 負の値は入力エラーにします。例: `max_lines must not be negative: -1`。例外は、負の値に意味を定めた `fs_read` の `offset` と `job_read` の `offset` だけです。どちらも末尾からの位置を表します。
3. **0 は省略と同じ**: 0 は省略と同じ扱いで、既定値を使います。`job_start` の `timeout_sec` は、省略と 0 が「無制限」です。
4. **範囲の検査は副作用の前に行う**: 範囲の検査は、端末の大きさの変更や入力の送信などの副作用より前に済ませます。エラーのときは、どの副作用も起こしません。
5. **共通の部品で検査する**: 検査は共通の補助関数で行います。`internal/tools/args.go` の `orDefaultInt`、`clampMax`、`clampCapped` と、`pager.go` の `countArg` の切り詰めを置き換えます。時間の引数は `internal/config` の関数で検査します。その関数は秒のまま比較してから `time.Duration` に変換するので、あふれは起きません (いまの `ClampTimeout` は、9223372037 秒以上で負の時間になります)。
6. **文言をそろえる**: 「`must be between 0 and N`」の形の既存のエラーは、規則 1 と 2 の文言に改めます。下限が 1 より大きい引数は既存の文言を保ちます。`sample_ms` (0 または 100〜5000) がその例です。

上限を下げたことを知らせる報告はなくします。いま、それに当たるのは `fs_read` の `truncated` だけで、`clampCapped` の戻り値を流用しています。`truncated` は、返した結果が出力の上限で途切れたことだけを表すようにします。

### 上限を適用する引数

いま上限まで下げている引数 (表の「現在」が「下げる」) と、上限がない引数 (「なし」) を、すべて規則 1 の対象にします。すでにエラーにしている引数 (「エラー」) は、文言だけを規則 6 に合わせます。

Table: 時間の引数

| ツール・引数 | 上限 | 現在 |
| --- | --- | --- |
| `exec_run`、`exec_sudo`、`env_init`、`fs_du`、`net_request_http`、`log_query` の `timeout_sec` | `--max-timeout` | 下げる |
| `job_start` の `timeout_sec` (省略と 0 は無制限) | `--max-timeout` | なし |
| `svc_control` の `wait_sec` | `--max-timeout` | 下げる |
| `net_exchange` の `timeout_sec`、`idle_ms` | `--max-timeout` | なし |
| `net_check` の `timeout_ms` | `--max-timeout` | なし |
| `job_stop` の `wait_sec` | `--max-timeout` | なし (大きな値であふれる) |
| `job_read` の `idle_ms` | `--max-timeout` | なし |
| `job_read` の `wait_sec` | 300 | 下げる |
| `log_read_file` の `wait_ms` | 60000 と `--timeout` の小さいほう | 60000 超はエラー、`--timeout` 超は下げる |
| `--init-timeout` (起動オプション) | `--max-timeout` (超えると起動時のエラー) | 下げる |

> [!NOTE]
> 文書 (`--max-timeout` の説明) は、この値を「ツール引数で指定できるタイムアウトの上限」と定めています。`job_start` の明示した `timeout_sec` にも適用することにしたため、いまどの上限にも従っていない時間の引数 (`net_exchange`、`net_check`、`job_stop`、`job_read` の `idle_ms`) にも、同じ上限を適用します。ジョブの省略時の無制限は残すので、開発サーバーのような長時間のジョブの用途は妨げません。

Table: バイト数・行数の引数

| ツール・引数 | 上限 | 現在 |
| --- | --- | --- |
| `fs_read` の `max_lines`、`tail_lines` | 100,000 | なし |
| `archive_read` の `max_lines` | 100,000 (`fs_read` と同じ意味の引数のため) | なし |
| `fs_read` の `max_bytes` | `--max-output` (`base64` は 3/4) | 下げる (`truncated` を誤報) |
| `job_read` の `max_bytes` | `--max-output` | 下げる |
| `net_request_http` の `max_bytes` | `--max-output` (`base64` は 3/4) | 下げる |
| `net_exchange` の `max_bytes` | `--max-output` の 3/4 | 下げる |
| `fs_diff` の `max_bytes` | `--max-output` | 下げる |
| `fs_diff` の `context_lines` | 50 | 下げる |
| `archive_read` の `max_decompressed_bytes` | 64 MiB | 下げる |
| `archive_read`、`log_read_file`、`container_logs` の `tail_lines` | 10,000 | 下げる |
| `search_grep` の `max_file_bytes` (`multiline` のとき) | 32 MiB | 下げる |
| `search_grep`、`log_read_file`、`container_logs` の `max_line_bytes` | `--max-output` の半分 (`search_grep` は最大 1 MiB) | 下げる |
| `search_grep` の `context`、`before`、`after` | 50 | 下げる |
| `log_read_file` の `before`、`after` | 50 | 下げる |

Table: 件数の引数

| ツール・引数 | 上限 | 現在 |
| --- | --- | --- |
| `fs_list`、`archive_list` の `max_entries` | 10,000 | 下げる |
| `search_find` の `max_results` | 10,000 | 下げる |
| `fs_manifest` の `max_files` | 20,000 | 下げる |
| `search_grep`、`log_read_file` の `max_matches` | 2,000 | 下げる |
| `net_get_config` の `max_routes` | 2,000 | 下げる |
| `net_list_connections` の `max_entries` | 5,000 | 下げる |
| `log_query` の `max_entries` | 2,000 | 下げる |
| `proc_inspect` の `max_fds` | 2,000 | 下げる |
| `fs_du` の `top` (1,000)、`depth` (10) | 表のとおり | エラー |
| `data_query` の `max_results`、`sqlite_query` の `max_rows` | 10,000 | エラー |

Table: その他の引数

| ツール・引数 | 上限 | 現在 |
| --- | --- | --- |
| `job_start`、`job_write` の `cols`、`rows` | それぞれ 1024 | なし (16 ビットで折り返す) |
| `net_check` の `targets` (100)、`batch_call` の `calls` (20)、`log_query` の `fields` (100)、`log_read_file` の `merge` (64) | 表のとおり | エラー (文言は現状のまま) |

- `bridge` が `transfer_pull` のために呼ぶ `fs_manifest` は、いまと同じく、出力の上限と `max_files` の上限を適用しません。
- 内蔵ヘルプ (`help_get`) の本文は出力の上限を適用しません。1 つのトピックは最大でも 14 KB 程度です。全トピックを連結する `topic: "all"` は廃止します ([内蔵ヘルプ・初期化・文書](#内蔵ヘルプ初期化文書))。

## 取り消しの確認

時間がかかり得る処理は、すべて要求の取り消し (`context`) に応じます。取り消された要求は、部分結果を成功として返さず、`context` のエラーを返します。開いたファイルは閉じます。始まっている 1 回の OS 呼び出しが戻るまでの待ちは、中断の対象外です。

Table: 取り消しの確認を加える処理

| 処理 | 確認の位置 |
| --- | --- |
| `fs_read` の行の読み取り (`readLines`、`readLine` の長い行の読み捨て) | 読み取りを既存の `ctxReader` (`internal/tools/textlines.go`) で包む |
| `fs_read` の末尾の読み取り (`tailStart` の後方走査、`countNewlines`、`readTail`。`/proc` と UTF-16 の前方経路を含む) | チャンクごと、または `ctxReader` |
| `fs_list` | `os.ReadDir` を `f.ReadDir(n)` の分割読み取りにし、分割ごとと項目ごとに確かめる。`offset` で読み飛ばす項目の `Info()` は省く |
| `fs_stat` | 入口で 1 回 |
| `fs_manifest` の 1 ファイルのハッシュの計算 (`wire.HashFile`) | 読み取りを `ctxReader` で包む |
| `search_grep` の 1 ファイル内の行の走査と、`multiline` の読み込み | 読み取りを `ctxReader` で包む |
| `fs_du` の 1 ディレクトリ内の項目の走査 | 項目ごと |
| `fs_diff`、`fs_edit`、`data_query` のファイルの読み込み (最大 32 MiB) | 読み取りを `ctxReader` で包む |
| `reg_read` (Windows) | 値ごと |
| `reg_delete` の再帰削除 (Windows) | 再帰の各キーの前 (`fs_remove` と同じ。途中で取り消すと一部だけ削除された状態になり得る) |
| `job_write` の、先行する書き込みの完了の待ち (最大 10 秒) | 待ちの `select` に `ctx.Done()` を加える (取り消しは待ちだけを終え、送信を始めた入力は止めない) |
| パスの補完 (`Complete`) | 分割読み取りの間 |
| リソースの形式判定 | [ファイルの読み取り](#ファイルの読み取り) の 1 回の読み取りに含める |

## ファイルの読み取り

### 長い行の欠落の通知 (BL-001)

- `readLine` は、保持しなかった入力があったかどうか (多バイト文字の途中で切って削った分を含む) を返します。`readLines` と `readTail` は、同じ補助関数でこれを判定します。
- 行の指定と末尾の指定のどちらでも、返した行のどれかが欠けていれば `truncated: true` にし、`sha256` を付けません。
- `keep = MaxOutputBytes+1` で 1 バイト多く保持する工夫は、欠落の有無を直接返すことで不要にします。

### 形式の判定と本文の取得 (BL-002、BL-012)

- ファイルリソース (`backscratcher://file/{path}`) は、ファイルを 1 回だけ開きます。返す本文 (出力の上限まで) を読み、そのバイトで `text` か `blob` かを決めます。先頭 8 KiB の標本を別に読む処理 (`looksLikeText`) と、開き直しはなくします。
- 判定: UTF-8 として妥当で NUL を含まなければ `text`、それ以外は `blob` です。本文の末尾で途切れた文字だけ、続きを最大 3 バイト読んで確かめます。不正なバイト、およびファイルの末尾で途切れた文字は `blob` にします。
- 開いた後に `f.Stat()` で種別を確かめます。通常のファイルでなければ拒否し、FIFO で止まらないようにします。
- `fsRead` を、パスを開く入口と、開いたファイルを読む本体に分けます。ポリシーの検査、開く前後の種別の検査、閉じる処理、操作ログ、伏せ字は入口に置き、リソースと `fs_read` で共有します。
- 種別のエラーの文言を 1 つの形にそろえます: `<path> is <種別>; <tool> reads regular files only`。いま、`regularFile` と `requireRegular` で文言が異なっています。

### 1 文字が読み取り幅に収まらない場合 (BL-003)

`text` の範囲の読み取りで、指定した位置から完全な 1 文字も `max_bytes` に入らないときは、入力エラーを返します。位置は進めません。文には、必要な最小の幅を入れます。例: `max_bytes 1 is too small for the character at offset 0 (3 bytes); use at least 3`。同じ位置から幅を広げて呼び直すと、文字を正しく復元できます。

### 行の範囲のあふれ (BL-004)

- 終了の判定は、開始行と件数の和ではなく、返した行の数で行います (`archive_read` と同じ形)。和があふれないので、`line_start` が大きい場合も正しく動きます。
- `next_line` は、常に次に要求すべき行 (`line_start` 以上) を返します。
- `max_lines` と `tail_lines` の上限は 100,000 です。負の `line_start` は入力エラーです ([引数の範囲の規則](#引数の範囲の規則))。

### truncated の誤報と sha256 の欠落 (再確認で発見)

いま、出力の上限を超える `max_bytes` を指定すると、全文を返しても `truncated: true` になり、`sha256` が付きません。上限を超える `max_bytes` は入力エラーになり、`clampCapped` の流用もなくなるので、この誤報は起きなくなります。`truncated` は、指定した範囲を出力の上限で返しきれなかったときだけ `true` にします。`max_bytes` を省略した読み取りは「出力の上限まで」が指定した範囲なので、上限で止まっても `truncated` は `false` です。続きがあることは `eof: false` と `next_offset` で分かります。

## ジョブ

### 終了済みジョブの保持 (BL-020)

- 終了済みのジョブは、終了の新しい順に最大 50 件を残します。
- 整理はジョブの終了時に行い、完了の通知 (`close(j.done)`) と同じ `Manager.mu` の区間で行います。`Start` からの整理はなくします。
- 終了の順は `Manager` が持ちます (`Job.mu` を取らずに済ませ、ロックの順序の問題を作らない)。実行中のジョブは対象外です。
- 状態遷移図、本文、内蔵ヘルプの説明をそろえます。

### 出力の回収の手順 (BL-021)

内蔵ヘルプ (`jobs.md`) の案内を「`status.running` が `false`、かつ `more` が `false` になるまで `next_offset` から読む」に改めます。利用ガイドの例に、終了済みで `more: true` が返る応答と、その次の読み取りを加えます。`dropped` が 0 でないときの扱いも書きます。

### 突然終了したときの子孫 (BL-022)

- 内蔵ヘルプから「`backscratcher` 自体が強制終了されても全ジョブと子孫が終了する」という断定を削ります。
- 通常の切断・終了と、突然の終了 (`kill -9` など) を分けて説明します。通常の切断・終了では、記録したプロセスグループ全体を止めます。突然の終了で保証するのは、Linux ではパイプで接続したジョブの直接の子、Windows では Job Object 内の全子孫です。Linux のパイプのジョブでは、`server &` のような背景プロセスが残り得ます。確認には `proc_list` と `net_list_listeners` を使います。
- 開発ガイドの表を実測に合わせます。Linux の疑似端末のジョブでは、親が突然終了したときに孫も止まりました (SIGHUP によると推測。SIGHUP を無視するプロセスは未検証)。
- macOS は接続先の対象外なので、内蔵ヘルプの macOS への言及を削ります。

### 時間の上限 (BL-023)

- `job_start` の明示した `timeout_sec` にも `--max-timeout` を適用し、超える値は入力エラーにします。省略と 0 は無制限のままです。
- 時間の引数の検査と変換は `internal/config` の共通の関数で行い、あふれをなくします ([引数の範囲の規則](#引数の範囲の規則))。
- 文書: `--max-timeout` はツールの時間の引数すべての上限、`--timeout` は省略時の値、`--init-timeout` は起動時の初期化の時間だと区別して書きます。内蔵ヘルプ (`commands.md`) の「既定値と上限で制限される」も、省略時の値と上限に分けて書きます。

### 入力の変換に失敗したとき (BL-037 と再確認で発見)

- `job_write` は、文字コードの変換と範囲の検査を、端末の大きさの変更より前に行います。いまは変換エラーを返す前に端末の大きさを変えています。
- 書き込みの前の検査で失敗した呼び出しは、何も実行しません。端末の大きさも変えず、`close` も予約しません。
- 書き込みを試みた後のタイムアウトでは、いまと同じく `close` を予約します (一部が送られた可能性があり、再送すると重複するため)。
- 文書の「拒否された場合も `close` は予約される」の「拒否」を、上の 2 つの場合に言い換えます。変換エラーのときは、エラーの文に「`close` は適用していない」と加えます。

### job_write のコメント (BL-014)

送信したかどうかの事実は、`Job.Write` の doc コメントの 1 か所にまとめます。経路は 4 つで、先行する書き込みが終わらないときは未送信、書き込みを始めてから期限が切れたときは送信を続けている、入力が閉じているときは未送信、書き込みの I/O エラーでは一部を送った可能性があります。`jobWrite` のコメントは、`close` は常に予約する (`CloseStdin` は進行中の書き込みの後に EOF を送る) という 1 文にします。

### 標準入力の処理の分離 (BL-017)

- 標準入力の関数群 (`Write` から `forceCloseStdin` まで) を、専用のファイル (`internal/jobs/stdin.go`) へ移します。挙動は変えません。BL-020 の後に行います。
- ロックの順序をコメントに書きます: `Manager.mu` と `stdinMu` を同時に持つ経路はありません。
- 疑似端末で入力を閉じると EOF が届くことを、自動テストに加えます。

## 書き込みと転送

### 分割転送の手順 (BL-028)

`offset` の意味は変えません。位置を指定した書き込みは、`pwrite` や `dd conv=notrunc` と同じく切り詰めません。内蔵ヘルプ (`transfer.md`) の手順を次のように改め、`files.md` の手順と一致させます。

1. 最初の断片は `mode: "overwrite"` で、`offset` を付けない。
2. 2 つ目以降の断片は `mode: "append"`。
3. 最後に `fs_manifest` か `expect_sha256` で照合する (サイズだけの照合では、古い末尾の混入を検出できない)。

`offset` は、再開と部分的な更新の場合だけに使います。

### 改行の種別 (BL-029)

- `fs_write` の `newline` は、`keep`、`lf`、`crlf`、`cr`、`mixed` を受け付けます。`mixed` は `keep` と同じ意味です。`fs_read` が返す `newline` の値は、どれもそのまま渡せます。
- `lf`、`crlf`、`cr` は、CRLF、LF、単独の CR のどれも、指定した種別に変換します。いまの `lf` と `crlf` は単独の CR を変換しないので、「改行を正規化する」という説明と合っていません。
- 内蔵ヘルプの案内: `fs_read` の `charset` と `bom` を渡します。`newline` は省略すると元の改行を保ちます。

> [!NOTE]
> `cr` を加えると変換の規則を定め直す必要があるため、`lf` と `crlf` の規則も同時にそろえます。`unix2dos` などの変換の道具の利用者は、どの改行も指定した種別になると想起します。

### 転送ツールの有無による診断 (BL-032)

内蔵ヘルプ (`transfer.md`、`overview.md`) と初期化の案内の診断を、次の表にまとめます。

Table: 転送の構成の見分け方

| `tools/list` の内容 | 構成 |
| --- | --- |
| `transfer_*` がある | `bridge` 経由で、転送が有効 |
| `transfer_*` がなく、`proxy_status` などの `bridge` のツールがある | `bridge` の `--no-transfer` |
| どちらもない | 直接接続、または `bridge` のツールがない構成 |

版の違いの警告は `instructions` の `version mismatch` で見分け、続けて使えます。起動に失敗する原因は `file_transfer` 機能の交渉の失敗で、エラーの文の `feature file_transfer` で見分けます。「手元のファイルは扱えない」という案内は、接続先の一般のツールに限った表現に直します。

### 転送結果の省略 (BL-033)

内蔵ヘルプに次を書きます。失敗、`skipped`、削除の行だけで 500 行を超えると、501 行目以降は省略されます。`deleted` や `failed` などの件数は全件を数えます。`truncated: true` の `files` は一部です。`TransferOutput` の `truncated` と `files` のスキーマの説明にも同じことを書きます。削除を伴う大きな同期を確かめるときは、`exclude` で範囲を分けて再びプレビューします。

### 転送結果の構築関数 (BL-009)

- `refuse`、`finish`、`ok` と、`stat`、`mkdir`、`symlink`、`remove` から、使っていない `*frameWriter` の引数を外します。
- `run` のコメントを「戻り値はまだ送っていない。`Serve` が操作ログを記録した後に送る」に直します。

### ファイル種別の表記 (BL-011)

種別の変換 (`file`、`dir`、`symlink`、`other`) を `internal/fswalk` に 1 つだけ置き、定数にします。`internal/tools` と `internal/transfer` は、どちらもこれを使います。

## 内蔵ヘルプ・初期化・文書

### 初期化の案内の推奨 (BL-030)

- `Instructions` の推奨は、関連するツールごとに分けます。複数のツールを使う手順 (`job_start` と `job_read` など) は、手順のツールがすべて公開されているときだけ勧めます。
- 代わりのツールの名前 (`fs_edit` の横の `fs_write` など) は、公開されているものだけ残します。
- remote DNS の案内 (`exec_run`、`job_start`) も、公開されているかを確かめます。
- 内蔵ヘルプ (`overview.md`) の推奨手順には、使う前に `tools/list` を確かめることを書きます。

### policy トピックと現在の制限 (BL-031)

`policy` トピックとリファレンスでは、現在の制限は `sys_get_info`、またはトピックを省略した `help_get` で読むと示します。`policy.md` の冒頭の文と、リファレンスの「`help_get` の先頭に出る」の範囲を、実際に表が付くトピック (`overview`、`limits`) に合わせます。

### 全トピックの取得 (BL-034)

- `help_get` の `topic: "all"` を廃止します。指定されたら、許容するトピックの一覧を示す入力エラーにします。
- 全体を読みたいときは、`overview` のトピックの一覧から個別のトピックを読みます。
- ツールの説明、入力スキーマ、文書から `all` を除きます。内蔵ヘルプは出力の上限を適用しないことを、`limits` と文書の「出力の上限」に書きます。

### その他の文書と内蔵ヘルプ (BL-024〜027、035、036、038)

Table: 文書と内蔵ヘルプの修正

| 課題 | 修正 |
| --- | --- |
| BL-024 | `sys_get_info` の出力の表に `deny_private` (真偽値。有効なときだけ `true`、無効なときは項目自体がない) を加える |
| BL-025 | リファレンスの使用 SDK を `go.mod` の版 (v1.9.1) に合わせ、両者の一致を確かめるテストを加える。サイズの表の値は再測定までいまの版のラベルのまま残す |
| BL-026 | 進捗の通知を、ツール、条件、`progress` の意味、`total` の意味の表にする。接続先と `bridge` を分け、`search_grep` (通知の回数)、`search_find`、`fs_manifest`、`archive_*`、`log_read_file`、`env_init` を含める。`total` が 0 のときは完了率を出せないと書く |
| BL-027 | 帯域の測定の割合は、リンクのバイト数に対する別々の計数で、足して 100% にはならないと書く。分母と各分子の観測点、測定窓の両端で通信中のメッセージがあることも書く。MCP の行にも効率と生のバイト数を示す |
| BL-035 | 内蔵ヘルプ (`limits.md`) と文書の件数の上限にツールの名前を付け、個別の上限はトピックか入力スキーマを見るよう案内する。続きの判断は件数ではなく `truncated` と `next_offset` で行うと書く |
| BL-036 | Windows の標準入力の説明 (`windows.md`、`encoding.md`、`tools.md`) を、開発ガイドの条件の表 (シェル、`argv`、疑似端末、`stdin_charset` の指定、端末からの直接の起動) と一致させる。端末から直接起動してシェルを使うときの既定は `system` |
| BL-038 | 内蔵ヘルプ (`edit.md`) と `fs_edit` の出力スキーマに、`replacements` は総数、`lines` は最大 50 件の開始行、`snippet` は前後 2 行を含めて最大 80 行と書く。`lines` が 50 件のときは打ち切りか判別できないことも書く |

### 出力の上限の記述の誤り (再確認で発見)

`tools.md` の「件数引数の上限」は、`max_entries` を一律 10000 としています。実際は `net_list_connections` が 5000、`log_query` が 2000 です。`data_query` の `max_results` は切り詰めずにエラーにしています。この節は、[引数の範囲の規則](#引数の範囲の規則) の説明 (上限を超える値と負の値は入力エラー、各引数の上限は各ツールの表) に書き換えます。

## 保守の整理

挙動は変えません。ただし、BL-015 の不具合の修正と BL-019 の名前解決の共有は、挙動を改めます。

Table: 保守の整理

| 課題 | 整理の内容 |
| --- | --- |
| BL-006、BL-007 | `audit.Tally` は `NewTally(record)` で記録関数を固定し、`SetRecord` を削除する。nil を渡した集計は何も記録しない。利用元の 2 か所 (`internal/clientproxy/target.go`、`internal/remotedns/target.go`) を移す。記録関数はロックを持ったまま呼ぶので `Add` を呼んではならない、という契約もコメントに書く |
| BL-008 | 本体で使わない転送関数 (`buildArgs`、`grepFile`、`grepFileMultiline`) を削除し、テストから本体の関数を直接呼ぶ。件数を返す関数 (`runningCount`、`idlePlainCount`) は `_test.go` へ移す。`RegisterGateway` は削除し、テストは `RegisterGatewayRules(opt, policy.HostRules{}, policy.HostRules{})` を呼ぶ。`FileResourceURI` は別のパッケージのテストが使うので残し、テストとクライアント向けの URI の構築だとコメントに書く |
| BL-010 | 検索式の変換 (空なら作らない、`case_sensitive` でなければ `(?i)`) を 1 つの関数にし、`archive.go`、`container.go`、`log_file.go`、`admin.go` の 4 か所で使う。エラーの文言は `invalid grep (Go RE2 syntax): ...` にそろえる |
| BL-013 | 接続スキルの候補の選択 (検査、警告、終了値 2 と 1) を `target.sh` の `select_paths` にまとめ、`status.sh`、`uninstall.sh`、`deploy.sh` で使う。確認は最初の 1 件、削除は全件という使い方の違いは呼び出し側に残す |
| BL-015 | `commandTransport` 以下を `internal/bridge/process.go` へ移す。`sync.Once` を `processInput` の側へ移し、`Close` を冪等にする (2 回目も 1 回目と同じ結果を返す)。入力の `Close` に失敗しても、子プロセスの `Wait` と停止へ進んで回収する |
| BL-016 | 先に、ページを連結した結果が一括取得と一致することを確かめるテスト (複数行の有無、`group_by_file` の有無、`max_matches` を変える) を加える。その後、カーソルの形式・消費・生成を `grep_cursor.go` へ移す |
| BL-018 | 優先フレームの送信 (`nextImmediate` と `nextControl`) を補助関数 `flushPriority() (sent bool, err error)` にまとめる。候補の選択の後の 2 回目の確認は残す |
| BL-019 | 先に、許可と拒否の照合のテスト (名前の一致、ポートの不一致、二重スタック、複数の規則、名前解決の失敗) を加える。その後、ポートの合う CIDR 規則を名前解決つきで列挙する関数と、述語 2 つ (全アドレスを覆う、どれか 1 つが含まれる) に分ける。さらに、1 回の接続の判定の中で名前解決を 1 回にし、拒否と許可の規則が同じアドレスの集合で判定する。接続をまたいで結果を保存はしない |

> [!NOTE]
> BL-019 の名前解決の共有は、拒否の検査と許可の検査の間で DNS の応答が変わり、別のアドレスを見て判定する食い違いをなくすためです。この端末から直接つなぐ場合は、接続の時点でも実際の接続先のアドレスを規則で検査しています。上流のプロキシへ送る場合は、その検査がないため、共有が判定の一貫性の要になります。

## PR の構成と順序

PR は次の 7 つです。前の PR を `main` にマージしてから、次の PR のブランチを作ります。ファイルが重ならない PR は並行して作業してよく、マージの前に `main` へ追従します。

Table: PR の構成

| 順 | PR (ブランチ) | 含む課題 |
| --- | --- | --- |
| 1 | 計画の記録 (`docs/refactoring-it1-plan`) | この案件の記録 (`docs/prompts/current/` の 5 文書と対策元の状態) |
| 2 | ファイルの読み取り (`fix/it1-reads`) | BL-001〜005、BL-012、`truncated` の誤報、取り消しの確認 (`job_write` の待ちを除く) |
| 3 | 引数の範囲 (`fix/it1-arg-ranges`) | 引数の範囲の規則、BL-023 のコード、`ClampTimeout` のあふれ、`cols`・`rows` の上限、`tools.md` の上限の記述 |
| 4 | ジョブ (`fix/it1-jobs`) | BL-014、017、020〜022、037、BL-023 の文書、`job_write` の待ちの取り消し、端末の大きさの変更の順序 |
| 5 | 書き込みと転送 (`fix/it1-transfer`) | BL-009、011、028、029、032、033 |
| 6 | 内蔵ヘルプと初期化 (`fix/it1-help`) | BL-024〜027、030、031、034〜036、038 |
| 7 | 保守の整理 (`refactor/it1-maintenance`) | BL-006〜008、010、013、015、016、018、019 |

- 各 PR は、本セッションがレビューし、CI がすべて通ってからマージします。ブランチ、コミット、push、PR、マージは確認を挟まずに進めます。
- コミットは英語の Conventional Commits の形にし、文書は `docs/ja/` を先に直して、同じコミットで `docs/en/` に反映します。

## 委譲の計画

本セッションは推進、レビュー、git 操作、記録を担います。委譲先は、PR ごとの作業用 worktree (`/home/user/bs-wt/it1-<領域>`) で、この最終仕様の該当の節に従って実装します。委譲先には `docs/prompts/` を編集させません。

Table: 委譲先

| 作業 | 委譲先 |
| --- | --- |
| 文書、内蔵ヘルプ、コメントだけの修正 (BL-021、022 の文書、024、026、027、028、031〜033、035、036、038、BL-014) | `grok` (週間の利用枠の 80% まで。超えたら `kiro-cli` の `auto`) |
| 単独の関数の不具合の修正と小さな整理 (BL-001、003、004、`truncated`、BL-006〜011、013、025 のテスト、029、030、034、037) | `kiro-cli` の `auto` |
| 複数の処理にまたがる変更、並行処理、通信の順序 (BL-002・012、BL-005 の取り消し、引数の範囲の規則、BL-015〜020、BL-019 の名前解決の共有、`job_write` の待ち) | `kiro-cli` の `claude-sonnet-5.5` |
| 品質が続けて足りないときの引き上げ、最終レビューの補助 | `kiro-cli` の `claude-opus-5.5` |

品質が続けて足りないときは、1 段上の委譲先へ回します。

## 受入条件

1. 38 件と再確認で見つかった不具合のすべてに、この最終仕様のとおり対処している。
2. 挙動を変える課題ごとに、完了条件の入力を含む回帰テストがある。主な入力は次のとおり。
   - BL-001: a×65536 + 「日abc」の行
   - BL-002: a×8191 + 0xFF、a×8190 + E6 97 + a×100
   - BL-003: 「日本語」を `max_bytes` 1 と 2 で読む
   - BL-004: `max_lines` に MaxInt、`line_start` に MaxInt
   - `truncated` の誤報: 10 バイトのファイルに `max_bytes` 65537 (入力エラーになる)
   - BL-005: 取り消した `ctx` での `fs_read` と `fs_list`
   - BL-020: 80 件を並列に終える
   - BL-037: `cols`・`rows` と変換できない入力を同時に指定する
   - `cols=70000`
   - 9223372037 秒の `timeout_sec`
   - BL-029: `cr` と `mixed` の往復
   - BL-015: `Close` を 2 回呼ぶ
   - 引数の範囲の規則: 上限 + 1 と -1 が入力エラーになり、上限ちょうどと 0 は受け付ける
3. 引数の範囲の規則の対象の引数 ([上限を適用する引数](#上限を適用する引数)) が、すべてエラーの文に上限を示す。黙って下げる処理が残っていない (`clampMax`、`clampCapped`、`countArg` の切り詰めがない)。
4. `make check` が手元で通り、各 PR の CI のジョブ (Linux amd64・arm64、Windows、macOS) がすべて通る。
5. 日英の文書と内蔵ヘルプが、変えた挙動と一致している。各機能の文書の `## 検証済みの範囲` に、加えたテストを記載している。
6. 対策元の 38 件の状態が「対応済み」になり、各課題に継続作業の記録がある。

## 永続的な知見の反映計画

Table: 反映先

| 反映先 | 反映する内容 |
| --- | --- |
| `docs/ja/tools.md` → `docs/en/tools.md` | 「出力の上限」の節に引数の範囲の規則を書く。各ツールの引数の表に上限と「超えるとエラー」を書く。`fs_read` (`truncated`、`max_lines`、`tail_lines`、文字が幅に収まらないときのエラー)、`job_start`・`job_write` (`cols`・`rows`、`timeout_sec`、`close` の予約の条件)、`fs_write` (`newline`)、`help_get` (`all` の廃止)、`sys_get_info` (`deny_private`)、`fs_edit` の出力 |
| `docs/ja/reference.md` → `docs/en/reference.md` | `--max-timeout`・`--timeout`・`--init-timeout` の区別。リソースの形式の判定 (返す本文で判定)。使用 SDK の版。進捗の通知の表。現在の制限の確認先 |
| `docs/ja/development.md` → `docs/en/development.md` | 長時間処理のキャンセル対応の方針に、ファイルの読み取り、ディレクトリの走査、待ちを加える。引数の範囲の規則を設計規則に加える。突然終了したときの子孫の表を実測に合わせる。帯域の測定の読み方 |
| `docs/ja/user-guide.md` → `docs/en/user-guide.md` | `job_read` の出力の回収の例 (`more: true`)。突然終了したときの子孫 |
| `docs/ja/client.md` → `docs/en/client.md` | 転送の構成の見分け方。転送結果の省略 |
| `internal/tools/help/*.md` | `jobs.md`、`commands.md`、`files.md`、`transfer.md`、`encoding.md`、`windows.md`、`limits.md`、`overview.md`、`policy.md`、`edit.md` を、上の各節のとおりに改める |
| コード コメント | `Job.Write` の送信の経路、`stdin.go` のロックの順序、`Tally` の記録関数の契約、転送の `run` の戻り値、`FileResourceURI` の用途、`flushPriority` の意図 |
| 入力スキーマ (`jsonschema`) | 上限と既定値を、規則のとおりの説明 (`max N; larger values are an error`) にそろえる |

## 課題と対処の対応

Table: 課題と節と PR の対応

| 課題 | 節 | PR |
| --- | --- | --- |
| BL-001 | [長い行の欠落の通知](#長い行の欠落の通知-bl-001) | 2 |
| BL-002、BL-012 | [形式の判定と本文の取得](#形式の判定と本文の取得-bl-002bl-012) | 2 |
| BL-003 | [1 文字が読み取り幅に収まらない場合](#1-文字が読み取り幅に収まらない場合-bl-003) | 2 |
| BL-004 | [行の範囲のあふれ](#行の範囲のあふれ-bl-004) | 2 (上限は 3) |
| BL-005 | [取り消しの確認](#取り消しの確認) | 2 (`job_write` の待ちは 4) |
| BL-006、007、008、010、013、015、016、018、019 | [保守の整理](#保守の整理) | 7 |
| BL-009 | [転送結果の構築関数](#転送結果の構築関数-bl-009) | 5 |
| BL-011 | [ファイル種別の表記](#ファイル種別の表記-bl-011) | 5 |
| BL-014 | [job_write のコメント](#job_write-のコメント-bl-014) | 4 |
| BL-017 | [標準入力の処理の分離](#標準入力の処理の分離-bl-017) | 4 |
| BL-020 | [終了済みジョブの保持](#終了済みジョブの保持-bl-020) | 4 |
| BL-021 | [出力の回収の手順](#出力の回収の手順-bl-021) | 4 |
| BL-022 | [突然終了したときの子孫](#突然終了したときの子孫-bl-022) | 4 |
| BL-023 | [時間の上限](#時間の上限-bl-023) | 3 (コード)、4 (文書) |
| BL-024〜027、035、036、038 | [その他の文書と内蔵ヘルプ](#その他の文書と内蔵ヘルプ-bl-024027035036038) | 6 |
| BL-028 | [分割転送の手順](#分割転送の手順-bl-028) | 5 |
| BL-029 | [改行の種別](#改行の種別-bl-029) | 5 |
| BL-030 | [初期化の案内の推奨](#初期化の案内の推奨-bl-030) | 6 |
| BL-031 | [policy トピックと現在の制限](#policy-トピックと現在の制限-bl-031) | 6 |
| BL-032 | [転送ツールの有無による診断](#転送ツールの有無による診断-bl-032) | 5 |
| BL-033 | [転送結果の省略](#転送結果の省略-bl-033) | 5 |
| BL-034 | [全トピックの取得](#全トピックの取得-bl-034) | 6 |
| BL-037 | [入力の変換に失敗したとき](#入力の変換に失敗したとき-bl-037-と再確認で発見) | 4 |
| 再確認で発見: `truncated` の誤報 | [truncated の誤報と sha256 の欠落](#truncated-の誤報と-sha256-の欠落-再確認で発見) | 2 |
| 再確認で発見: `cols`・`rows` の折り返し、`ClampTimeout` のあふれ、`tools.md` の上限の記述 | [引数の範囲の規則](#引数の範囲の規則) | 3 |
| 再確認で発見: `processInput.Close` | [保守の整理](#保守の整理) (BL-015) | 7 |
