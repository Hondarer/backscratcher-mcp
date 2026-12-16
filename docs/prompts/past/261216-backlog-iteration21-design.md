<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-16 10:45:23 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261216-backlog-iteration21-overview.md`、`261216-backlog-iteration21-discussion.md`、`261216-backlog-iteration21-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261216 残課題対策 21 最終仕様

ファイル名: `261216-backlog-iteration21-design.md`

## 概要

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の導入スクリプトの改善と、構造化データの照会の 5 課題を、2 つのフェーズで対処します ([LADR-002](261216-backlog-iteration21-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))。

| フェーズ | 課題 | 内容 | 主な変更対象 |
| --- | --- | --- | --- |
| 1 | `BL-039` | 永続パスへの配置 (`--persistent`) | `.agents/skills/backscratcher-connect/scripts/` (`deploy.sh`、`status.sh`、`uninstall.sh`、`target.sh`) |
| 1 | `BL-040` | 空白を含む Windows のユーザー名での導入 | `target.sh`、`ssh-windows` のテストと CI のジョブ |
| 1 | `BL-041` | Linux の初回の導入の SSH の接続の削減 | `deploy.sh`、`ssh-e2e` のテスト |
| 2 | `BL-017` | 構造化データの照会 (`data_query`) | `internal/tools/` の新しいファイル、`go.mod` |
| 2 | `BL-018` | SQLite の照会 (`sqlite_query`) | 同上 |

Table: 対象課題

決定の根拠は [LADR-005](261216-backlog-iteration21-lightadr.md#ladr-005-bl-039-永続パスへの配置)〜[LADR-009](261216-backlog-iteration21-lightadr.md#ladr-009-bl-018-sqlite-の照会) です。

既定の動作は、`BL-040` (空白を含む候補を短い名前に変換する) と `BL-041` (遠隔のコマンドの集約) を除き、変えません。スクリプトの引数と出力の形は保ちます。新しいツールはすべて読み取り専用で、`--read-only` でも公開します。

## フェーズ 1: 導入スクリプトの改善

### 永続パスへの配置 (BL-039)

`deploy.sh`、`status.sh`、`uninstall.sh` に `--persistent` を加えます。

```text
deploy.sh [--persistent] ROUTE TYPE [REMOTE_PATH]
status.sh [--persistent] ROUTE [REMOTE_PATH]
uninstall.sh [--purge] [--persistent] ROUTE [REMOTE_PATH]
```

- `--persistent` を付けると、既定の第 2 候補 (Linux `.local/bin/backscratcher`、Windows `%LOCALAPPDATA%\Programs\backscratcher\backscratcher.exe`) だけを使います。第 1 候補は試しません。
- `REMOTE_PATH` を指定した場合は `REMOTE_PATH` を使い、`--persistent` は意味を持ちません (エラーにはしません)。
- 省略時の振る舞い (第 1 候補、第 2 候補の順) は変えません。
- `SKILL.md` の導入の手順に、繰り返し使う接続先や再起動後も使う接続先では `--persistent` を使うことを書きます。

### 空白を含む Windows のユーザー名 (BL-040)

`target.sh` の `default_paths` (Windows) を次のとおりにします。遠隔のコマンドは 1 回のままです。

- `%TEMP%` と `%LOCALAPPDATA%` を求めるのと同じ PowerShell のスクリプトで、空白を含む値を 8.3 形式の短い名前に変換します (`Scripting.FileSystemObject` の `GetFolder(...).ShortPath` など)。変換した結果になお空白が残る場合 (短い名前がない場合) は、その候補を空にします。
- 空になった候補は、`deploy.sh`・`status.sh`・`uninstall.sh` で飛ばし、その旨を標準エラーに出します。
- すべての候補が使えない場合は、今と同じく `REMOTE_PATH` の指定を求めるメッセージで終えます。メッセージには、空白のないパスを指定するよう書きます。
- `safe_path` の許す文字は変えません。配置先として表示するパス (最終行、MCP の登録に使うパス) は、短い名前の形です。
- `--persistent` (`BL-039`) でも同じ変換を使います。

### SSH の接続の削減 (BL-041)

Linux の接続先への `deploy.sh` の遠隔のコマンドを、成功する場合に次の 3 回にまとめます。

| 回 | 内容 |
| --- | --- |
| 準備 | 利用者 ID、候補ごとの親ディレクトリの有無と `safe_dir` の検査と空き容量、既存のバイナリと DNS アダプターの SHA-256、glibc の動的ローダーの有無 |
| 転送 | バイナリと DNS アダプター (送る必要のあるものだけ) を 1 つの標準入力で送り、各ファイルを `.new` に書いて SHA-256 を確かめてから置き換える |
| 確認 | `--version` の実行、DNS アダプターの `LD_PRELOAD` での読み込みの確認、DNS アダプターの絶対パス |

Table: Linux の導入の遠隔のコマンド

- `detect.sh` (1 回) と `probe.sh` (1 回) を合わせ、初回の導入は 5 回です。既に同じバイナリがある場合は転送を省き、4 回です。
- 第 1 候補で失敗した場合に第 2 候補を試すときなど、失敗の経路では回数が増えてもかまいません。
- 1 つの標準入力で複数のファイルを送る場合は、各ファイルの大きさを先に渡し、接続先では `head -c` (GNU coreutils と BusyBox が持つ) で切り分けます。`head -c` がない接続先では、今と同じくファイルごとに送ります。
- 出力 (各行の形、最終行の配置先) と終了コードは変えません。失敗時の後始末 (`.new` の削除、配置した場合の取り除き) も今と同じ条件で行います。
- Windows の接続先の回数は変えなくてかまいません。`status.sh` と `uninstall.sh` の回数も対象外です。

## フェーズ 2: 構造化データの照会

### 構造化データの照会 (BL-017)

`fs` グループに `data_query` を加えます。読み取り専用 (`ReadOnlyHint`) で、`--read-only` でも公開します。

| 引数 | 内容 |
| --- | --- |
| `path` | 対象のファイル (必須)。`fs_read` と同じパスの検査 (`--allow-path` など) を当てる |
| `query` | jq の文法の式 (既定 `.`) |
| `format` | `auto` (既定)、`json`、`jsonl`、`yaml`、`csv`、`tsv`、`ini`。`auto` は拡張子 (`.json`、`.jsonl`・`.ndjson`、`.yaml`・`.yml`、`.csv`、`.tsv`、`.ini`・`.conf`・`.cfg`) で決め、決まらない場合は JSON として読めれば JSON、そうでなければ YAML とする |
| `header` | CSV・TSV で、先頭の行を見出しとして使う (既定 `true`) |
| `max_results` | 返す結果の最大数 (既定 100、最大 10000) |

Table: data_query の引数

- 結果は `format` (判定した形式)、`results` (jq の式が出した値の配列)、`count` (返した数)、`truncated` (数か出力の上限で打ち切った場合 `true`) です。出力の上限は既存のツールと同じです。
- 入力の値は次のとおりです。

| 形式 | jq の式への入力 |
| --- | --- |
| JSON | 文書の値 |
| JSONL | 各行の値の配列 (空の行は飛ばす。読めない行はその行番号を含むエラー) |
| YAML | 文書が 1 つならその値、複数なら値の配列。キーは文字列にする |
| CSV・TSV | `header: true` なら見出しをキーにした対象の配列、`false` なら文字列の配列の配列。値は文字列のまま |
| INI | 節の名前をキー、節の中のキーと値を値にした対象。最初の節より前のキーは最上位に置く。同じキーは後のものを使う。値は文字列のまま |

Table: data_query の入力

- 読むファイルの大きさの上限は 32 MiB とし、超える場合はエラーにします。
- jq の `$ENV`・`env` は空の値を返すようにし (`gojq.WithEnvironLoader`)、`input`・`inputs` はエラーにします。式の評価は、ツールの取り消しと 30 秒の時間の上限で打ち切ります。
- 依存として `github.com/itchyny/gojq` (MIT) と `go.yaml.in/yaml/v3` (MIT と Apache-2.0) を加えます。

### SQLite の照会 (BL-018)

`fs` グループに `sqlite_query` を加えます。読み取り専用 (`ReadOnlyHint`) で、`--read-only` でも公開します。依存として `modernc.org/sqlite` (BSD-3-Clause) を加えます。

| 引数 | 内容 |
| --- | --- |
| `path` | データベースのファイル (必須)。`fs_read` と同じパスの検査を当てる |
| `sql` | 1 つの読み取りの文。省略するとスキーマを返す |
| `params` | `?` に当てはめる値の配列 (文字列、数値、真偽値、`null`) |
| `max_rows` | 返す行の最大数 (既定 100、最大 10000) |
| `row_counts` | スキーマを返す場合に、表ごとの行数を数える (既定 `false`。大きな表では時間がかかる) |

Table: sqlite_query の引数

- `sql` を省略した場合は、`tables` (`sqlite_schema` の `name`、`type`、`tbl_name`、`sql`、`row_counts` が `true` なら `row_count`) を返します。
- `sql` を指定した場合は、`columns`、`rows` (各行は値の配列。BLOB は大きさと先頭の 16 進の表記)、`count`、`truncated` を返します。
- データベースは `mode=ro` で開き、`PRAGMA query_only` を有効にします。読み取りの文 (`SELECT`、`WITH`、`EXPLAIN`、読み取りの `PRAGMA`) 以外と、複数の文はエラーにします。`ATTACH` は、別のファイルを読むことでパスの検査を迂回できるため、使えなくします (SQLite の `SQLITE_LIMIT_ATTACHED` を 0 にするか、文を拒否します)。拡張の読み込みは使えません。
- WAL のデータベースで、`-shm` のファイルを作れないため `mode=ro` で開けない場合は、`immutable=1` で開き直し、結果に `immutable: true` を付けます。この場合、WAL に残る変更は結果に含まれません。
- 問い合わせは、ツールの取り消しと 30 秒の時間の上限で打ち切ります。

## ドキュメントの更新

日本語版 (`docs/ja/`) を先に更新し、同じコミットで英語版 (`docs/en/`) に反映します。

| 文書 | 内容 |
| --- | --- |
| `.agents/skills/backscratcher-connect/SKILL.md` | `--persistent`、空白を含む Windows のユーザー名での短い名前、スクリプトの使い方の表示 |
| 導入の手順を書いている文書 (`user-guide.md`、`operations.md` など、`deploy.sh` の既定の配置先を書いている文書) | `--persistent` と短い名前。検証済みの範囲と制限 |
| `tools.md` | `data_query`、`sqlite_query` (新しい節)。検証済みの範囲と制限 |
| ツールの一覧、`--read-only`・`--tools` の説明、ツールの数を書いている文書 (`README.md`、`reference.md` など) | 新しいツールの追加 |
| `development.md` | 直接の依存の表 (gojq、YAML、SQLite) |
| `internal/tools/help/`、`backscratcher` の使い方の表示 | 該当する説明 |

Table: ドキュメントの更新

## テスト

| 対象 | テスト |
| --- | --- |
| `BL-039` | `deploy.test.sh`・`status.test.sh`・`uninstall.test.sh` (偽の `remote.sh` による) で、`--persistent` が第 2 候補だけを使うこと、`REMOTE_PATH` との併用、引数の誤り。`ssh-e2e` での `--persistent` の導入・確認・取り除き |
| `BL-040` | `target.test.sh` で、空白を含む値の変換、短い名前がない場合に候補を飛ばすこと。`ssh-windows` のジョブで、空白を含む名前のローカルの利用者を作り、その利用者への SSH 接続で導入・`probe.sh`・取り除きを確かめる。ランナーで利用者を作れない場合や短い名前がない場合は、その旨をログに出して飛ばし、ドキュメントに「未検証」と記載する |
| `BL-041` | `ssh-e2e` で `BACKSCRATCHER_SSH` に数える包みを置き、初回の導入 (`detect.sh`、`deploy.sh`、`probe.sh`) が 5 回以下、2 回目が 4 回以下であること。転送が途中で切れた場合、SHA-256 が合わない場合、実行できない場合の後始末 (既存のテスト) が通ること |
| `BL-017` | 各形式の読み込みと `format` の判定、jq の式 (抽出、絞り込み、集約)、`$ENV`・`input` の扱い、`max_results` と出力の上限、ファイルの大きさの上限、読めない行の行番号、パスの検査による拒否、時間の上限 |
| `BL-018` | テストの中で作ったデータベースによるスキーマ (表、ビュー、索引、`row_counts`)、`params`、`max_rows`、BLOB、書き込みの文・複数の文・`ATTACH` の拒否、WAL のデータベースを読み取り専用のディレクトリで開く場合の `immutable`、パスの検査による拒否、時間の上限。Windows と macOS の CI でも通ること |

Table: テスト

## 受入条件

1. 追加・変更した仕様に対応する単体テストとスクリプトのテストが追加され通過すること
2. ローカルの `make check` が通過すること (`govulncheck` を含む)
3. 各フェーズの PR 上の GitHub Actions CI 全 14 ジョブが通過すること。CI のログで、`ssh-windows` の空白を含む名前のテストと `ssh-e2e` の回数の確認が飛ばされずに動いたことを確かめること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプ・`SKILL.md` が最終仕様と一致し、`AGENTS.md` の文書規約に適合していること。CI で確認できない環境の項目 (多段の SSH の実環境、MFA、短い名前を無効にしたボリューム、BusyBox の接続先など) は「未検証」と記載すること
5. 加えたモジュールのライセンス (MIT、Apache-2.0、BSD-3-Clause) を確認し、リリースのバイナリの大きさの増分を PR に記載すること
6. 問題がなければ両フェーズの完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映します。
- フェーズ 1、フェーズ 2 は、それぞれ実装用のブランチ (別の worktree) で課題ごとにコミットし、別の PR にします。変更するファイルは重ならないため、並行して実装し、先に CI を通ったものから順にマージします。
- 作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います。
- 各 PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 配置先のパスを引用せずに埋め込む前提と、空白を含む Windows のパスを短い名前に変換すること | `docs/ja/development.md` (英語版も) の検査の説明、`target.sh` のコード コメント |
| 導入の遠隔のコマンドの回数と、その上限を CI で確かめること | `deploy.sh` のコード コメント、`ssh-e2e.test.sh` |
| `sqlite_query` の読み取り専用の保証 (`mode=ro`、`query_only`、`ATTACH` の禁止) と `immutable` の制限 | `docs/ja/tools.md` (英語版も)、コード コメント |
| `data_query` の jq の環境変数とファイルの入力の扱い | `docs/ja/tools.md` (英語版も)、コード コメント |

Table: 永続的知見の反映計画
