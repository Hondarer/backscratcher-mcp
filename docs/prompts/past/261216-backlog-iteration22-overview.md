<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-16 12:19:31 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-backlog.md` (対策元の残課題一覧)
下流文書: `261216-backlog-iteration22-discussion.md`、`261216-backlog-iteration22-lightadr.md`、`261216-backlog-iteration22-design.md`、`261216-backlog-iteration22-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261216 残課題対策 22 全体管理

ファイル名: `261216-backlog-iteration22-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261216-backlog-iteration22-discussion.md](261216-backlog-iteration22-discussion.md)) に、決定事項は簡易 ADR ([261216-backlog-iteration22-lightadr.md](261216-backlog-iteration22-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261216-backlog-iteration22`

検討用 Markdown の版: 2

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元残課題一覧 (`261213-broad-review-backlog.md`) の未着手課題と候補群の調査、対策元 `backlog.md` の開始記録、および初回決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261216-backlog-iteration22-discussion.md#q-001-本案件の対象範囲)〜[Q-003](261216-backlog-iteration22-discussion.md#q-003-検証範囲とリリース方針)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1: Q-001〜Q-003)
    - ✅ 1.4. 回答検証、簡易 ADR 反映 (`LADR-002`〜`LADR-004`)、対象課題の詳細な確認項目 (版 2: Q-004〜Q-008) の作成
    - ✅ 1.5. ユーザー回答の受付と記録 (版 2: Q-004〜Q-008)
    - ✅ 1.6. 回答検証と簡易 ADR 反映 (`LADR-005`〜`LADR-009`)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261216-backlog-iteration22-design.md](261216-backlog-iteration22-design.md)) の作成
    - ✅ 3.2. 最終仕様の承認の受付
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 (この案件の記録と対策元 `backlog.md`) の PR 作成・CI 確認・`main` へのマージ (PR #323)
    - ✅ 4.2. 先行案件 `261216-backlog-iteration21` の実装のマージを待つ
    - ✅ 4.3. フェーズ 1 (`BL-011`、`BL-013`) の委譲・レビュー (worktree `wt-22a`)
    - ✅ 4.4. フェーズ 2 (`BL-036`、`BL-037`、`BL-038`) の委譲・レビュー (worktree `wt-22b`、4.3 と並行)
    - ✅ 4.5. フェーズ 1 のドキュメントの更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ (PR #325)
    - ✅ 4.6. フェーズ 2 のドキュメントの更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ (PR #326)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート・終了処理。2026-12-16 12:19 JST 承認。リリース `v20261216.2.0`)

## 対象と参照資料

対象成果物: `internal/bridge/`、`internal/session/`、`internal/audit/`、`internal/tools/`、`cmd/backscratcher/`、`.agents/skills/backscratcher-connect/`、`docs/ja/`・`docs/en/` と埋め込みヘルプ

今回の対象範囲: フェーズ 1 (接続の継続と証跡) の `BL-011`、`BL-013` と、フェーズ 2 (クライアントの使い勝手) の `BL-036`、`BL-037`、`BL-038`。`BL-010` は実装せず今のまま運用 ([LADR-002](261216-backlog-iteration22-lightadr.md#ladr-002-本案件の対象範囲とフェーズ)、[LADR-005](261216-backlog-iteration22-lightadr.md#ladr-005-bl-010-ssh-のパスワードの保存先))

書き込み可能な検討文書: この文書、検討用 Markdown ([261216-backlog-iteration22-discussion.md](261216-backlog-iteration22-discussion.md))、簡易 ADR ([261216-backlog-iteration22-lightadr.md](261216-backlog-iteration22-lightadr.md))、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))、最終仕様 ([261216-backlog-iteration22-design.md](261216-backlog-iteration22-design.md))

参照資料と版: `main` (`1a5c804`)、先行案件 `261216-backlog-iteration21` の計画文書 (PR #320 でマージ済み)、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))

## 質問一覧

各 Q の本文は検討用 Markdown ([261216-backlog-iteration22-discussion.md](261216-backlog-iteration22-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261216-backlog-iteration22-discussion.md#q-001-本案件の対象範囲) | 本案件の対象範囲 | 解決済み | なし | [LADR-002](261216-backlog-iteration22-lightadr.md#ladr-002-本案件の対象範囲とフェーズ) |
| [Q-002](261216-backlog-iteration22-discussion.md#q-002-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | なし | [LADR-003](261216-backlog-iteration22-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) |
| [Q-003](261216-backlog-iteration22-discussion.md#q-003-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | Q-001 | [LADR-004](261216-backlog-iteration22-lightadr.md#ladr-004-検証範囲とリリース方針) |
| [Q-004](261216-backlog-iteration22-discussion.md#q-004-bl-010-ssh-のパスワードの保存先) | BL-010 SSH のパスワードの保存先 | 解決済み | Q-001 | [LADR-005](261216-backlog-iteration22-lightadr.md#ladr-005-bl-010-ssh-のパスワードの保存先) |
| [Q-005](261216-backlog-iteration22-discussion.md#q-005-bl-011-クライアント側の監査ログ) | BL-011 クライアント側の監査ログ | 解決済み | Q-001 | [LADR-006](261216-backlog-iteration22-lightadr.md#ladr-006-bl-011-クライアント側の監査ログ) |
| [Q-006](261216-backlog-iteration22-discussion.md#q-006-bl-013-ssh-の切断時の再接続) | BL-013 SSH の切断時の再接続 | 解決済み | Q-001 | [LADR-007](261216-backlog-iteration22-lightadr.md#ladr-007-bl-013-ssh-の切断時の再接続) |
| [Q-007](261216-backlog-iteration22-discussion.md#q-007-bl-037-接続先のプロファイル) | BL-037 接続先のプロファイル | 解決済み | Q-001 | [LADR-008](261216-backlog-iteration22-lightadr.md#ladr-008-bl-037-接続先のプロファイル) |
| [Q-008](261216-backlog-iteration22-discussion.md#q-008-bl-038-登録コマンドの生成) | BL-038 登録コマンドの生成 | 解決済み | Q-001 | [LADR-009](261216-backlog-iteration22-lightadr.md#ladr-009-bl-038-登録コマンドの生成) |

## 対象成果物と合意版

最終仕様の設計書: [261216-backlog-iteration22-design.md](261216-backlog-iteration22-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (Q-001〜Q-008 解決済み、2026-12-16 08:55 自動通過)

最終仕様の合意版 (第 2 ゲート): [261216-backlog-iteration22-design.md](261216-backlog-iteration22-design.md) (2026-12-16 08:53 承認)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-16 08:30 | 案件の開始・WBS 1.1〜1.2 完了 | 先行案件 `261216-backlog-iteration21` の実装の開始と並行して、ユーザーより次案件の記録の作成の指示 (「並行して iteration22 の案件ファイルを作成して」) を受領。未着手課題 (優先度「中」7 件、「低」15 件) と候補群を調査し、簡易 ADR (`LADR-001`) と検討用 Markdown (版 1、Q-001〜Q-003) を作成。対策元 `backlog.md` に継続案件を記録し、ユーザー回答待ちへ移行 |
| 2026-12-16 08:45 | WBS 1.3〜1.4 完了 | ユーザーより版 1 の回答 (Q-001: A と B、Q-002: A、Q-003: A) を受領 (ファイルへの記入。対話で「書きました」と通知)。`LADR-002`〜`LADR-004` を作成。対象 6 課題のコード (`sshpass` の保存、`bridge` の終了、進捗の仕組み、`args encode`、登録の手順) を調べ、版 2 の確認項目 (Q-004〜Q-008) を作成。`BL-036` は確認項目を作らず最終仕様で定める |
| 2026-12-16 08:55 | WBS 1.5〜3.1 完了 | ユーザーより版 2 の回答 (Q-004: D「現状のままでの一定のセキュリティは担保されている。このままの運用でよい。」、Q-005〜Q-008: A) を受領 (ファイルへの記入。対話で「記入済」と通知)。`LADR-005`〜`LADR-009` を作成し、`BL-010` を実装の対象から外す旨を `LADR-002` に追記。未解決の Q がないため第 1 ゲートを自動通過し、最終仕様 ([261216-backlog-iteration22-design.md](261216-backlog-iteration22-design.md)) を作成。第 2 ゲートの承認待ちへ移行 |
| 2026-12-16 08:53 | 第 2 ゲート承認 | ユーザーより最終仕様の承認 (「iteration22 の最終仕様を承認します」) を受領。WBS 4 を具体化し、対策元 `backlog.md` の対象 5 課題を「対応中」に更新。計画文書の PR を作成。実装は先行案件のマージの後に開始 |
| 2026-12-16 11:48 | WBS 4.1〜4.5 完了 | 計画文書の PR #323 をマージ。先行案件のマージ (PR #321、#322、#324) を確認。2 つのフェーズを `kiro-cli` (`auto`) に worktree `wt-22a`・`wt-22b` で並行して委譲し、レビューで、テストが利用者の手元の監査ログへ書き込む問題を見つけて修正 (`testutil.RunIsolated`、`ssh-e2e` の `XDG_STATE_HOME`)。フェーズ 2 をフェーズ 1 の上に積み、`client.md` の検証済みの範囲と制限を 1 つにまとめた。フェーズ 1 の PR #325 は CI 全 14 ジョブ成功でマージ。フェーズ 2 の PR #326 を `main` に向け直して CI を確認中 |
| 2026-12-16 12:07 | WBS 4 完了・第 3 ゲート待ち | フェーズ 2 の PR #326 は CI 全 14 ジョブ成功でマージ。ユーザーへ成果物の承認を依頼 |
| 2026-12-16 12:19 | 第 3 ゲート承認・案件完了 | ユーザーより成果物の承認とリリースの指示 (「iteration22 の成果物（PR #325・#326 でマージした内容）を承認し、リリース v20261216.2.0 の発行を行ってください。」) を受領。`main` `4dc1851` から GitHub Release `v20261216.2.0` を発行し、資産 3 件 (`tar.gz`、`zip`、`SHA256SUMS`) を確認。対象 5 課題がすべて対応済となったため、案件の記録を `docs/prompts/past/` へ移動 |

## 反映と検証の記録

| 対象 | 反映先 | 検証 |
| --- | --- | --- |
| `BL-011` 手元の監査ログ、`BL-013` 再接続 | PR #325 | ローカル (`gofmt`、4 OS の `go vet`、`go test ./...`、`-race -count=3`、`make check`)、CI 全 14 ジョブ。`skills` ジョブ (`ubuntu-latest`、`ubuntu-24.04-arm`) の `ssh-e2e.test.sh` で再接続の確認が実行されたことをログで確認 |
| `BL-036` 進捗の通知、`BL-037` プロファイル、`BL-038` 登録コマンドの生成 | PR #326 | ローカル (同上。フェーズ 1 の上で `go test ./...`)、CI 全 14 ジョブ |
