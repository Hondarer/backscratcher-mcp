<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-16 13:27:04 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-backlog.md` (対策元の残課題一覧)
下流文書: `261216-backlog-iteration23-discussion.md`、`261216-backlog-iteration23-lightadr.md`、`261216-backlog-iteration23-design.md`、`261216-backlog-iteration23-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261216 残課題対策 23 全体管理

ファイル名: `261216-backlog-iteration23-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261216-backlog-iteration23-discussion.md](261216-backlog-iteration23-discussion.md)) に、決定事項は簡易 ADR ([261216-backlog-iteration23-lightadr.md](261216-backlog-iteration23-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261216-backlog-iteration23`

検討用 Markdown の版: 2

状態: 作業中

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元残課題一覧 (`261213-broad-review-backlog.md`) の未着手課題と候補群の調査、対策元 `backlog.md` の開始記録、および初回決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261216-backlog-iteration23-discussion.md#q-001-本案件の対象範囲)〜[Q-003](261216-backlog-iteration23-discussion.md#q-003-検証範囲とリリース方針)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1: Q-001〜Q-003)
    - ✅ 1.4. 回答検証、簡易 ADR 反映 (`LADR-002`〜`LADR-004`)、対象課題の詳細な確認項目 (版 2: Q-004〜Q-007) の作成
    - ✅ 1.5. ユーザー回答の受付と記録 (版 2: Q-004〜Q-007)
    - ✅ 1.6. 回答検証と簡易 ADR 反映 (`LADR-005`〜`LADR-008`)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261216-backlog-iteration23-design.md](261216-backlog-iteration23-design.md)) の作成
    - ✅ 3.2. 最終仕様の承認の受付
- 🔁️ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 (この案件の記録と対策元 `backlog.md`) の PR 作成・CI 確認・`main` へのマージ (PR #329)
    - ✅ 4.2. フェーズ 1 (`BL-016`) の委譲・レビュー (worktree `wt-23a`)
    - ✅ 4.3. フェーズ 2 (`BL-058`〜`BL-061`) の委譲・レビュー (worktree `wt-23b`、4.2 と並行)
    - 🔁️ 4.4. フェーズ 1 のドキュメントの更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ (PR #331) ← **CURRENT**
    - 🔁️ 4.5. フェーズ 2 のドキュメントの更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ (PR #332)
- ⏸️ 5. 成果物の承認の受付 (第 3 ゲート)

## 対象と参照資料

対象成果物: `internal/remotedns/`、remote-dns の文書 (フェーズ 1、`BL-016`)、`.github/workflows/`、`Makefile`、`internal/term/`、開発の文書 (フェーズ 2、`BL-058`〜`BL-061`)

今回の対象範囲: 対策元残課題一覧 ([261213-broad-review-backlog.md](261213-broad-review-backlog.md)) の `BL-016`、`BL-058`、`BL-059`、`BL-060`、`BL-061` ([LADR-002](261216-backlog-iteration23-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))

書き込み可能な検討文書: この文書、検討用 Markdown ([261216-backlog-iteration23-discussion.md](261216-backlog-iteration23-discussion.md))、簡易 ADR ([261216-backlog-iteration23-lightadr.md](261216-backlog-iteration23-lightadr.md))、対策元残課題一覧 ([261213-broad-review-backlog.md](261213-broad-review-backlog.md))、最終仕様 ([`261216-backlog-iteration23-design.md`](261216-backlog-iteration23-design.md))

参照資料と版: `main` (`4dc1851` 以降)、先行案件 `261216-backlog-iteration22` の計画文書と実装の PR (#325、#326)、対策元残課題一覧 ([261213-broad-review-backlog.md](261213-broad-review-backlog.md))

## 質問一覧

各 Q の本文は検討用 Markdown ([261216-backlog-iteration23-discussion.md](261216-backlog-iteration23-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261216-backlog-iteration23-discussion.md#q-001-本案件の対象範囲) | 本案件の対象範囲 | 解決済み | なし | LADR-002 |
| [Q-002](261216-backlog-iteration23-discussion.md#q-002-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | なし | LADR-003 |
| [Q-003](261216-backlog-iteration23-discussion.md#q-003-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | Q-001 | LADR-004 |
| [Q-004](261216-backlog-iteration23-discussion.md#q-004-bl-016-remote-dns-が効かない-linux-の環境への対策) | BL-016 remote-dns が効かない Linux の環境への対策 | 解決済み | Q-001 | LADR-005 |
| [Q-005](261216-backlog-iteration23-discussion.md#q-005-bl-059-テストのカバレッジの計測) | BL-059 テストのカバレッジの計測 | 解決済み | Q-001 | LADR-006 |
| [Q-006](261216-backlog-iteration23-discussion.md#q-006-bl-060-python-のスクリプトの静的検査) | BL-060 Python のスクリプトの静的検査 | 解決済み | Q-001 | LADR-007 |
| [Q-007](261216-backlog-iteration23-discussion.md#q-007-bl-061-上流のツールの版の固定と更新の方法) | BL-061 上流のツールの版の固定と更新の方法 | 解決済み | Q-001, Q-006 | LADR-008 |

## 対象成果物と合意版

最終仕様の設計書: [261216-backlog-iteration23-design.md](261216-backlog-iteration23-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (Q-001〜Q-007 解決済み、2026-12-16 12:20 自動通過)

最終仕様の合意版 (第 2 ゲート): [261216-backlog-iteration23-design.md](261216-backlog-iteration23-design.md) (2026-12-16 12:21 承認)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-16 11:34 | 案件の開始・WBS 1.1〜1.2 完了 | 先行案件 `261216-backlog-iteration22` の実装と並行して、ユーザーより次案件の計画の指示 (「iteration23の計画を並行着手して」) を受領。未着手課題 (優先度「中」1 件、「低」15 件) と候補群を調査し、簡易 ADR (`LADR-001`) と検討用 Markdown (版 1、Q-001〜Q-003) を作成。対策元 `backlog.md` に継続案件を記録し、ユーザー回答待ちへ移行 |
| 2026-12-16 12:14 | WBS 1.3〜1.4 完了 | ユーザーより版 1 の回答 (「回答した」) を受領。Q-001 は A と B、Q-002 と Q-003 は A。`LADR-002`〜`LADR-004` を作成し、版 2 の確認項目 (Q-004〜Q-007) を追加。対策元 `backlog.md` の対象 5 課題を「検討中」に更新 |
| 2026-12-16 12:20 | WBS 1〜2 完了・第 2 ゲート待ち | ユーザーより版 2 の回答 (「回答した」) を受領。Q-004 は B、Q-005〜Q-007 は A (いずれも推奨)。`LADR-005`〜`LADR-008` を作成。第 1 ゲートを自動通過し、最終仕様を作成。ユーザーへ最終仕様の承認を依頼 |
| 2026-12-16 12:21 | 第 2 ゲート承認 | ユーザーより最終仕様の承認 (「承認」) を受領。WBS 4 を具体化し、対策元 `backlog.md` の対象 5 課題を「対応中」に更新。worktree `wt-23a` (`feat/remote-dns-linux-fallback`) と `wt-23b` (`ci/coverage-python-pins`) を作成し、`kiro-cli` (`auto`) へ両フェーズを並行して委譲。計画文書の PR は、先行案件の記録の移動の後に作成 |
| 2026-12-16 13:27 | WBS 4.1〜4.3 完了 | 計画文書の PR #329 をマージ。2 つのフェーズを `kiro-cli` (`auto`) から受け取りレビュー。CI の確認のスクリプトが CI 以外でも利用者の `/etc/hosts` を書き換え得る点と、`/etc/resolv.conf` を戻せなかった場合に保存した元の中身を消す点を修正。ローカルの `gofmt`、4 OS の `go vet`、`go test ./...`、`-race`、`make check` (`ruff`、`go tool govulncheck` を含む) と、Podman の Alpine のコンテナーでの remote-dns の確認を通過。PR #331 (フェーズ 1)、#332 (フェーズ 2) を作成し CI を確認中 |

## 反映と検証の記録

まだありません。
