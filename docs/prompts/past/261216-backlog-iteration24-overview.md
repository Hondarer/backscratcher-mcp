<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-16 17:26:26 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-backlog.md` (対策元の残課題一覧)
下流文書: `261216-backlog-iteration24-discussion.md`、`261216-backlog-iteration24-lightadr.md`、`261216-backlog-iteration24-design.md`、`261216-backlog-iteration24-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261216 残課題対策 24 全体管理

ファイル名: `261216-backlog-iteration24-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261216-backlog-iteration24-discussion.md](261216-backlog-iteration24-discussion.md)) に、決定事項は簡易 ADR ([261216-backlog-iteration24-lightadr.md](261216-backlog-iteration24-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261216-backlog-iteration24`

検討用 Markdown の版: 2

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元残課題一覧 (`261213-broad-review-backlog.md`) の未着手課題と候補群の調査、対策元 `backlog.md` の開始記録、および初回決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261216-backlog-iteration24-discussion.md#q-001-本案件の対象範囲)〜[Q-003](261216-backlog-iteration24-discussion.md#q-003-検証範囲とリリース方針)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1: Q-001〜Q-003)
    - ✅ 1.4. 回答検証、簡易 ADR 反映 (`LADR-002`〜`LADR-004`)、対象課題の詳細な確認項目 (版 2: Q-004〜Q-008) の作成
    - ✅ 1.5. ユーザー回答の受付と記録 (版 2: Q-004〜Q-008)
    - ✅ 1.6. 回答検証と簡易 ADR 反映 (`LADR-005`〜`LADR-009`)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261216-backlog-iteration24-design.md](261216-backlog-iteration24-design.md)) の作成
    - ✅ 3.2. 最終仕様の承認の受付
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 (この案件の記録と対策元 `backlog.md`) の PR 作成・CI 確認・`main` へのマージ (PR #330)
    - ✅ 4.2. 先行案件 `261216-backlog-iteration23` の実装のマージを待つ (PR #331、#332)
    - ✅ 4.3. フェーズ 1 (`BL-055`、`BL-056`、`BL-057`) の委譲・レビュー (worktree `wt-24a`)
    - ✅ 4.4. フェーズ 2 (`BL-054`、`BL-062`) の委譲・レビュー (worktree `wt-24b`、4.3 と並行)
    - ✅ 4.5. フェーズ 1 のドキュメントの更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ (PR #334)
    - ✅ 4.6. フェーズ 2 のドキュメントの更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ (PR #335)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート・終了処理。2026-12-16 17:26 JST 承認。リリース `v20261216.4.0`)

## 対象と参照資料

対象成果物: `internal/cli/`、`internal/session/`、`cmd/backscratcher/` (フェーズ 1、`BL-055`〜`BL-057`)、`Makefile`、開発の文書、`internal/tools/`・`internal/bridge/` の大きなファイル (フェーズ 2、`BL-054`、`BL-062`)

今回の対象範囲: 対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の `BL-054`、`BL-055`、`BL-056`、`BL-057`、`BL-062` ([LADR-002](261216-backlog-iteration24-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))

書き込み可能な検討文書: この文書、検討用 Markdown ([261216-backlog-iteration24-discussion.md](261216-backlog-iteration24-discussion.md))、簡易 ADR ([261216-backlog-iteration24-lightadr.md](261216-backlog-iteration24-lightadr.md))、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))、最終仕様 ([`261216-backlog-iteration24-design.md`](261216-backlog-iteration24-design.md))

参照資料と版: `main` (`f8da727` 以降)、先行案件 `261216-backlog-iteration23` の計画文書、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))

## 質問一覧

各 Q の本文は検討用 Markdown ([261216-backlog-iteration24-discussion.md](261216-backlog-iteration24-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261216-backlog-iteration24-discussion.md#q-001-本案件の対象範囲) | 本案件の対象範囲 | 解決済み | なし | LADR-002 |
| [Q-002](261216-backlog-iteration24-discussion.md#q-002-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | なし | LADR-003 |
| [Q-003](261216-backlog-iteration24-discussion.md#q-003-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | Q-001 | LADR-004 |
| [Q-004](261216-backlog-iteration24-discussion.md#q-004-bl-055-call-の出力の整形) | BL-055 call の出力の整形 | 解決済み | Q-001 | LADR-005 |
| [Q-005](261216-backlog-iteration24-discussion.md#q-005-bl-056-toolslist-のキャッシュ) | BL-056 tools/list のキャッシュ | 解決済み | Q-001 | LADR-006 |
| [Q-006](261216-backlog-iteration24-discussion.md#q-006-bl-057-シェルの補完) | BL-057 シェルの補完 | 解決済み | Q-001, Q-005 | LADR-007 |
| [Q-007](261216-backlog-iteration24-discussion.md#q-007-bl-054-バイナリの大きさと更新) | BL-054 バイナリの大きさと更新 | 解決済み | Q-001 | LADR-008 |
| [Q-008](261216-backlog-iteration24-discussion.md#q-008-bl-062-大きな実装ファイルの分割の範囲) | BL-062 大きな実装ファイルの分割の範囲 | 解決済み | Q-001 | LADR-009 |

## 対象成果物と合意版

最終仕様の設計書: [261216-backlog-iteration24-design.md](261216-backlog-iteration24-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (Q-001〜Q-008 解決済み、2026-12-16 12:37 自動通過)

最終仕様の合意版 (第 2 ゲート): [261216-backlog-iteration24-design.md](261216-backlog-iteration24-design.md) (2026-12-16 12:40 承認)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-16 12:28 | 案件の開始・WBS 1.1〜1.2 完了 | 先行案件 `261216-backlog-iteration23` の実装と並行して、ユーザーより次案件の計画の指示 (「iteration24を計画して」) を受領。未着手課題 (優先度「低」11 件) と候補群を調査し、簡易 ADR (`LADR-001`) と検討用 Markdown (版 1、Q-001〜Q-003) を作成。対策元 `backlog.md` に継続案件を記録し、ユーザー回答待ちへ移行 |
| 2026-12-16 12:33 | WBS 1.3〜1.4 完了 | ユーザーより版 1 の回答 (「回答した」) を受領。Q-001 は A と B、Q-002 と Q-003 は A。`LADR-002`〜`LADR-004` を作成し、CLI の出力とスキーマの取得、バイナリの大きさ (linux/amd64 で約 22.7 MB)、大きなファイルの行数を調べて版 2 の確認項目 (Q-004〜Q-008) を追加。対策元 `backlog.md` の対象 5 課題を「検討中」に更新 |
| 2026-12-16 12:37 | WBS 1〜2 完了・第 2 ゲート待ち | ユーザーより版 2 の回答 (「回答した」) を受領。Q-004〜Q-008 はすべて A (推奨)。`LADR-005`〜`LADR-009` を作成。第 1 ゲートを自動通過し、最終仕様を作成。ユーザーへ最終仕様の承認を依頼 |
| 2026-12-16 12:40 | 第 2 ゲート承認 | ユーザーより最終仕様の承認 (「承認」) を受領。WBS 4 を具体化し、対策元 `backlog.md` の対象 5 課題を「対応中」に更新。実装は先行案件 `261216-backlog-iteration23` のマージの後に開始 |
| 2026-12-16 14:27 | WBS 4.1〜4.2 完了 | 計画文書の PR #330 をマージ。先行案件の実装のマージ (PR #331、#332) を確認。worktree `wt-24a` (`feat/cli-pretty-cache-completion`) と `wt-24b` (`refactor/split-files-size`) を作成し、`kiro-cli` (`auto`) へ両フェーズを並行して委譲 |
| 2026-12-16 16:04 | WBS 4 完了・第 3 ゲート待ち | 2 つのフェーズを `kiro-cli` (`auto`) から受け取りレビュー。ローカルの `gofmt`、4 OS の `go vet`、`go test ./...`、`make check`、bash の補完の読み込みの確認を通過。フェーズ 2 の PR #335 は CI 全 14 ジョブ成功でマージ (分割の前後で `go doc -all` の出力が同一)。フェーズ 1 の PR #334 は、CI の `-race` のビルドで補完の候補がすべて捨てられる失敗 (補完の処理全体の 1 秒の上限が、組み込みのツールの一覧の作成まで打ち切っていた) を、時間の上限をセッションへの問い合わせ (0.4 秒) だけにして修正 (最終仕様の「1 秒を上限」からの変更。文書も同じ内容に修正)。CI 全 14 ジョブ成功でマージ (`233e0d9`)。CI のログで bash (amd64、arm64) と PowerShell 5.1・7 の補完の確認が動いたことを確認 (zsh と fish はランナーにないため飛ばされる)。ユーザーへ成果物の承認を依頼 |
| 2026-12-16 17:26 | 第 3 ゲート承認・案件完了 | ユーザーより成果物の承認 (「iteration24の成果を承認」) を受領。`main` `27f751b` (PR #337 のマージ) から GitHub Release `v20261216.4.0` を発行し、資産 3 件 (`tar.gz`、`zip`、`SHA256SUMS`) を確認。承認の前の残課題の確認で、CI で確かめられるのに未検証のシェルの補完 (zsh、fish、macOS、Git Bash) を `BL-064` として後続案件 `261216-backlog-iteration25` へ引き継ぎ。対象 5 課題がすべて対応済となったため、案件の記録を `docs/prompts/past/` へ移動 |

## 反映と検証の記録

| 対象 | 反映先 | 検証 |
| --- | --- | --- |
| 計画文書 (記録 4 件と対策元 `backlog.md`) | PR #330 | CI 全 14 ジョブ通過 |
| `BL-055` (`call --pretty`、`--field`) | PR #334 | 単体テスト |
| `BL-056` (`tools/list` の保持) | PR #334 | 単体テスト (2 回目の問い合わせで接続先へ送らないこと、`list_changed` と再接続の後の取り直し) |
| `BL-057` (シェルの補完) | PR #334 | 単体テストとゴールデンのファイル、CI の `test` ジョブで bash (`ubuntu-latest`、`ubuntu-24.04-arm`) と PowerShell 5.1・7 (`windows-latest`) に補完を読み込んで候補を確認。zsh と fish は未検証 |
| `BL-054` (`make size`) | PR #335 | ローカルで `make size` を実行 (linux/amd64 で約 22.6 MB、`modernc.org/sqlite` が約 15%) |
| `BL-062` (大きなファイルの分割) | PR #335 | 既存のテストの通過、`go doc -all` の出力の一致、各ファイルが 1,000 行未満 |

Table: 反映と検証の記録
