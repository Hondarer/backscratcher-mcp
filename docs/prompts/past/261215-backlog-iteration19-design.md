<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-15 20:43:46 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261215-backlog-iteration19-overview.md`、`261215-backlog-iteration19-discussion.md`、`261215-backlog-iteration19-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261215 残課題対策 19 最終仕様

ファイル名: `261215-backlog-iteration19-design.md`

## 概要

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の HTTP と検索の改善、ファイルとログの調査の拡張の 6 課題を、2 つのフェーズで対処します ([LADR-002](261215-backlog-iteration19-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))。実装は前案件 `261215-backlog-iteration18` の第 3 ゲートの後に始めます ([LADR-001](261215-backlog-iteration19-lightadr.md#ladr-001-案件の起点と対策元残課題一覧))。

| フェーズ | 課題 | 内容 | 主な変更対象 |
| --- | --- | --- | --- |
| 1 | `BL-033` | `net_request_http` の `auto` のテキストの上限 | `internal/tools/net_http.go` |
| 1 | `BL-034` | 複数値のレスポンス ヘッダー | 同上 |
| 1 | `BL-035` | `search_grep` の `cursor` とファイルごとのまとまり | `internal/tools/search.go` |
| 2 | `BL-022` | 容量の集計 (`fs_du`) | `internal/tools/` の新しいファイル |
| 2 | `BL-023` | `.bz2`・`.zst`・`.xz` | `internal/tools/log_file.go`、`archive.go`、`go.mod` |
| 2 | `BL-024` | ログの時系列のマージと時刻の絞り込み | `internal/tools/log_file.go`、新しいファイル (時刻の判定) |

Table: 対象課題

決定の根拠は [LADR-005](261215-backlog-iteration19-lightadr.md#ladr-005-bl-034-複数値のレスポンス-ヘッダー)〜[LADR-009](261215-backlog-iteration19-lightadr.md#ladr-009-bl-024-複数のログの時系列のマージ) です。`BL-033` は確認項目を作らず、この仕様で定めます。

既定の動作 (新しい引数を指定しない呼び出しの出力) は、`BL-033` (テキストの応答をより多く返す)、`BL-034` (`headers_multi` の追加) と `BL-023` (新しい圧縮形式を読める) を除き、変えません。

## フェーズ 1: HTTP と検索の改善

### テキストの応答の上限 (BL-033)

- `response_body_encoding: "auto"` では、応答をサーバーの出力の上限 (`max_output_bytes`) まで読みます (`max_bytes` を指定した場合はその小さい方)。今は base64 の上限 (出力の上限の 3/4) で読み取りを止めています。
- 読んだ内容がテキストと判定された場合 (今と同じ判定)、出力の上限までをテキストで返します。
- バイナリと判定され base64 で返す場合は、base64 の上限で切り詰め、`response_body_truncated` を `true` にします。上限を超えた部分の受信は、今と同じく読み取りの時点で止めません (出力の上限までは受信する) が、出力は base64 の上限を超えません。
- `"text"` と `"base64"` を指定した場合の動作は変えません。

### 複数値のレスポンス ヘッダー (BL-034)

- 出力に `headers_multi` (名前から値の配列) を追加します。同じ名前の値が 2 つ以上あるヘッダーだけを入れ、該当がなければ出力しません。
- `headers` は今のまま (同じ名前の値を `, ` で結合) です。名前の正規化 (`Set-Cookie` などの Go の正規形) は `headers` と同じです。

### search_grep の cursor とファイルごとのまとまり (BL-035)

- **`cursor` と `next_cursor`**: 結果が切り詰められた場合 (`truncated: true`)、`next_offset` に加えて `next_cursor` (不透明な文字列) を返します。`cursor` に渡すと、続きを返します。
    - `cursor` は、最後に返した結果のファイルのパス、そのファイルの中の位置 (`content` は行、`files`・`count` はファイル単位)、検索の条件 (`pattern`、`path`、絞り込みの引数、`output_mode` など) の要約値を持ちます。
    - 走査は `filepath.WalkDir` の辞書順のため、続きは `cursor` のパスより前のファイルを読まずに飛ばします (ディレクトリの一覧は読む)。
    - `cursor` の後でファイルが増減した場合も、辞書順で位置を決め直して続けます。`cursor` のパスが消えていれば、その次のパスから読みます。
    - 条件の要約値が今の呼び出しと違う `cursor` はエラーにします。`cursor` と `offset` の同時の指定はエラーです。不正な `cursor` はエラーです。
- **`offset`**: 今のまま残します (先頭から読み直す)。
- **`group_by_file`**: `true` で、`output_mode: "content"` の結果を `files` (`[{ path, charset, matches: [{ line, end_line, text, before, after }] }]`) で返し、`matches` は出力しません。`content` 以外の `output_mode` との組み合わせはエラーです。件数の上限 (`max_matches`) は、今と同じく一致の行の数で数えます。

## フェーズ 2: ファイルとログの調査の拡張

### 容量の集計 (BL-022)

新しいツール `fs_du` を追加します。読み取りだけのツールで、`--read-only` でも公開します。

| 引数 | 内容 |
| --- | --- |
| `path` | 集計する木の根 (必須)。読み取りのポリシー (`Policy.CheckRead`) で検査する |
| `depth` | `entries` に入れるディレクトリの深さ (根を 0。既定 1、最大 10)。集計自体はすべての深さを数える |
| `top` | `entries` を大きい順に何件返すか (既定 20、最大 1000) |
| `apparent` | `true` で見かけの大きさ (ファイルの長さ) を数える。既定 `false` は実際に使うブロック (`du` の既定) |
| `cross_filesystems` | `true` で別のファイル システムに入る。既定 `false` (`du -x` 相当) |
| `timeout_sec` | 集計の時間の上限 (既定はサーバーのコマンドの既定の時間、上限はコマンドの最大の時間) |

Table: fs_du の引数

| 出力 | 内容 |
| --- | --- |
| `entries` | `[{ path, bytes, files, dirs }]`。`depth` までの各ディレクトリ (根を含む) の、その下すべての合計。`bytes` の大きい順に `top` 件 |
| `total` | `{ bytes, files, dirs }` (根の合計) |
| `incomplete` | 時間切れまたは取り消しで集計を途中で止めた場合に `true`。その時点までの値を返す |
| `errors` | 読めなかったディレクトリとファイルの数。最初の数件のパスを `warnings` に入れる |
| `apparent` | 使った数え方 |

Table: fs_du の出力

- シンボリック リンク (Windows のジャンクションと再解析ポイントを含む) はたどらず、リンク自体の大きさを数えます。根がシンボリック リンクの場合は、既存の `fswalk.Walk` と同じくたどります。
- Linux と macOS では、同じファイル (デバイスと inode) へのハード リンクを 1 回だけ数えます。Windows では数え分けず、`bytes` は見かけの大きさです (`apparent` を常に `true` として扱い、出力の `apparent` で示す)。
- 読み取りのポリシーで拒否される木の下のディレクトリは数えず、`errors` に含めます。
- 時間の上限と取り消しは、ディレクトリを 1 つ読むごとに確かめます。

### 圧縮形式 (BL-023)

- **形式の判定**: 先頭のバイトで判定します (gzip `1f 8b`、bzip2 `BZh`、zstd `28 b5 2f fd`、xz `fd 37 7a 58 5a 00`)。
- **`log_read_file`**: `.gz` と同じく、`.bz2`・`.zst`・`.xz` (内容で判定) を展開して読みます。展開後の上限 (1 ファイル 256 MiB) と、上限を超えた場合の `warnings` は `.gz` と同じです。追跡 (`follow`、`cursor`) の対象外である点も `.gz` と同じです。
- **`archive_list`・`archive_read`**: `.tar.bz2`・`.tbz2`・`.tbz`、`.tar.zst`・`.tzst`、`.tar.xz`・`.txz` を `.tar.gz` と同じく扱います (形式は拡張子で選び、内容が違えばエラー)。`archive_read` は単独の `.bz2`・`.zst`・`.xz` (`entry` なし) も `.gz` と同じく読みます。展開の上限は既存の `.tar.gz` と同じです。
- **依存**: `compress/bzip2` (標準)、`github.com/klauspost/compress/zstd`、`github.com/ulikunitz/xz` を使います。zstd は展開の並行を 1 にし、窓の大きさの上限 (64 MiB) を設けます。xz は辞書の大きさの上限 (64 MiB) を設けます。上限を超える入力はエラーにします。
- `govulncheck` (`make check`) の通過とライセンス (BSD-3-Clause) の確認を受入条件に含めます。リポジトリにはサードパーティーのライセンスの一覧がないため、新しく作らず、`go.mod` の記載で示します。

### ログの時系列のマージと時刻の絞り込み (BL-024)

`log_read_file` に次の引数を追加します。

| 引数 | 内容 |
| --- | --- |
| `merge` | `true` で、すべてのファイルの行を時刻の順にまとめて返す |
| `since`・`until` | 時刻の絞り込み。形式は `log_query` と同じ (相対の `30m`・`2h`・`1d`、`2026-10-30 09:00`、RFC 3339) |
| `time_format` | 行の時刻の形式。`auto` (既定)、`rfc3339`、`iso` (`2026-12-15 20:38:52`、小数部は `.` と `,`)、`syslog` (`Dec 15 20:38:52`)、`apache` (`15/Dec/2026:20:38:52 +0900`)、または Go の時刻の書式 (`2006-01-02 ...`) |

Table: log_read_file の追加の引数

- **時刻の判定**: 行の先頭 (先頭の空白と `[` を除く) から時刻を読みます。`auto` は、ファイルごとに最初の 50 行で最初に一致した既知の形式を、そのファイルに使います。時間帯のない時刻は接続先の現地の時間帯で解釈します。年のない `syslog` は、ファイルの更新時刻の年とし、更新時刻より後の月日になる場合は前の年とします。
- **時刻のない行**: スタック トレースの続きなど、時刻を読めない行は直前の時刻の行に属するものとし、その行と一緒に並べ、絞り込みます。ファイルの先頭の時刻のない行は、そのファイルの最初の時刻を持つものとします。
- **時刻を判定できないファイル**: `merge`・`since`・`until` のいずれかを指定した場合、結果から除き、`warnings` に入れます (エラーにしない)。
- **`merge`**: 各ファイルを順に読みながら、時刻の小さい順にまとめます (同じ時刻はファイルの指定の順、同じファイルは行の順)。各 `Match` に `time` (RFC 3339、時間帯つき) を付けます。`grep`・`invert_match`・`before`・`after` (同じファイルの前後の行)・`max_matches`・`offset`・`next_offset` は、まとめた後の並びに当てます。`tail_lines` は各ファイルの末尾 N 行に当ててからまとめます。同時に開くファイルは 64 までで、超える場合はエラーです。
- **`since`・`until` だけ**: `merge` なしでも使えます。ファイルの順は変えず、各ファイルの行を絞り込み、`time` を付けます。
- `follow`・`cursor` と、`merge`・`since`・`until` の同時の指定はエラーです。

## ドキュメントの更新

日本語版 (`docs/ja/`) を先に更新し、同じコミットで英語版 (`docs/en/`) に反映します。

| 文書 | 内容 |
| --- | --- |
| `tools.md` | `net_request_http` (`auto` の上限、`headers_multi`)、`search_grep` (`cursor`、`next_cursor`、`group_by_file`)、`fs_du` (新しい節)、`log_read_file` (圧縮形式、`merge`、`since`、`until`、`time_format`、`time`)、`archive_list`・`archive_read` (圧縮形式)。検証済みの範囲と制限 |
| ツールの一覧と `--read-only`・`--tools` の説明 | `fs_du` の追加 (ツールの数を書いている文書があれば更新) |
| `internal/tools/help/` | 該当するツールの説明 |
| ツールの説明文 | 新しいツール、引数と出力 |

Table: ドキュメントの更新

## テスト

| 対象 | テスト |
| --- | --- |
| `BL-033` | `httptest` による、base64 の上限より大きく出力の上限より小さいテキストの応答が切り詰められないこと、同じ大きさのバイナリが base64 の上限で切り詰められること |
| `BL-034` | 複数の `Set-Cookie` (値にカンマを含む) の `headers_multi`、単一の値のヘッダーが `headers_multi` に入らないこと |
| `BL-035` | `cursor` による続きの結果が `offset` による続きと一致すること、前のファイルを読まないこと (読んだファイルの数)、ファイルの増減、条件の違う `cursor`・不正な `cursor`・`offset` との同時の指定、`group_by_file` の形と `content` 以外との組み合わせ |
| `BL-022` | 用意した木での `depth`・`top`・`total`、ハード リンク (Linux、macOS)、シンボリック リンクをたどらないこと、`apparent`、ポリシーの拒否、時間切れの `incomplete`、取り消し。`--read-only` での公開 |
| `BL-023` | テストの中で作る `.bz2`・`.zst`・`.xz` のログとアーカイブの読み取り、形式の判定、展開の上限、壊れた入力、拡張子と内容の不一致 (`.bz2` はテスト用のデータをリポジトリに置く。Go の標準ライブラリに圧縮がないため) |
| `BL-024` | 各形式の時刻の判定、年のない syslog の年の補い、時刻のない行の扱い、複数ファイルのまとめの順、`since`・`until`、`tail_lines` との組み合わせ、判定できないファイルの `warnings`、`follow` との同時の指定のエラー |

Table: テスト

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` (`govulncheck` を含む) が通過すること。加える外部のモジュールのライセンスを確認すること
3. 各フェーズの PR 上の GitHub Actions CI 全 14 ジョブが通過すること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプが最終仕様と一致し、`AGENTS.md` の文書規約に適合していること。CI で確認できない環境の項目は「未検証」と記載すること
5. 問題がなければ両フェーズの完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映します。実装は前案件 `261215-backlog-iteration18` の第 3 ゲートの後に始めます。
- フェーズ 1、フェーズ 2 は、それぞれ実装用のブランチ (別の worktree) で課題ごとにコミットし、別の PR にします。変更するファイルは重ならないため、並行して実装し、フェーズ 1 から順にマージします。
- 作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います。
- 各 PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| `search_grep` の `cursor` の意味と、ファイルの増減での扱い | `docs/ja/tools.md` (英語版も)、`internal/tools/search.go` のコード コメント |
| `fs_du` の数え方 (ブロック、ハード リンク、Windows の違い) | `docs/ja/tools.md` (英語版も) |
| 行の時刻の判定の規則 (年と時間帯の補い、時刻のない行) | `docs/ja/tools.md` (英語版も)、時刻の判定のコード コメント |

Table: 永続的知見の反映計画
