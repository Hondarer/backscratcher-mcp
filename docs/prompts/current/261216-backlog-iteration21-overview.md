<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-16 08:20:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-backlog.md` (対策元の残課題一覧)
下流文書: `261216-backlog-iteration21-discussion.md`、`261216-backlog-iteration21-lightadr.md`、`261216-backlog-iteration21-design.md`、`261216-backlog-iteration21-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261216 残課題対策 21 全体管理

ファイル名: `261216-backlog-iteration21-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261216-backlog-iteration21-discussion.md](261216-backlog-iteration21-discussion.md)) に、決定事項は簡易 ADR ([261216-backlog-iteration21-lightadr.md](261216-backlog-iteration21-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261216-backlog-iteration21`

検討用 Markdown の版: 2

状態: 作業中

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- 🔁️ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元残課題一覧 (`261213-broad-review-backlog.md`) の未着手課題と候補群の調査、対策元 `backlog.md` の開始記録、および初回決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261216-backlog-iteration21-discussion.md#q-001-本案件の対象範囲)〜[Q-003](261216-backlog-iteration21-discussion.md#q-003-検証範囲とリリース方針)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1: Q-001〜Q-003)
    - ✅ 1.4. 回答検証、簡易 ADR 反映 (`LADR-002`〜`LADR-004`)、対象課題の詳細な確認項目 (版 2: Q-004〜Q-008) の作成
    - ✅ 1.5. ユーザー回答の受付と記録 (版 2: Q-004〜Q-008)
    - ✅ 1.6. 回答検証と簡易 ADR 反映 (`LADR-005`〜`LADR-009`)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261216-backlog-iteration21-design.md](261216-backlog-iteration21-design.md)) の作成
    - ✅ 3.2. 最終仕様の承認の受付
- 🔁️ 4. 承認された最終仕様に従った作業の実施
    - 🔁️ 4.1. 計画文書 (この案件の記録と対策元 `backlog.md`) の PR 作成・CI 確認・`main` へのマージ ← **CURRENT**
    - ⏸️ 4.2. フェーズ 1 (`BL-039`、`BL-040`、`BL-041`) の委譲・レビュー (worktree `wt-21a`)
    - ⏸️ 4.3. フェーズ 2 (`BL-017`、`BL-018`) の委譲・レビュー (worktree `wt-21b`、4.2 と並行)
    - ⏸️ 4.4. フェーズ 1 のドキュメント (日英、`SKILL.md`) の更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ
    - ⏸️ 4.5. フェーズ 2 のドキュメント (日英、埋め込みヘルプ) の更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ
- ⏸️ 5. 成果物の承認の受付 (第 3 ゲート)

## 対象と参照資料

対象成果物: `.agents/skills/backscratcher-connect/` (スクリプト、`SKILL.md`、テスト)、`.github/workflows/ci.yml`、`internal/tools/`、`go.mod`、`docs/ja/`・`docs/en/` と埋め込みヘルプ

今回の対象範囲: フェーズ 1 (導入スクリプトの改善) の `BL-039`、`BL-040`、`BL-041` と、フェーズ 2 (構造化データの照会) の `BL-017`、`BL-018` ([LADR-002](261216-backlog-iteration21-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))

書き込み可能な検討文書: この文書、検討用 Markdown ([261216-backlog-iteration21-discussion.md](261216-backlog-iteration21-discussion.md))、簡易 ADR ([261216-backlog-iteration21-lightadr.md](261216-backlog-iteration21-lightadr.md))、対策元残課題一覧 ([261213-broad-review-backlog.md](261213-broad-review-backlog.md))、最終仕様 ([261216-backlog-iteration21-design.md](261216-backlog-iteration21-design.md))

参照資料と版: `main` (`f2a3a86`)、対策元残課題一覧 ([261213-broad-review-backlog.md](261213-broad-review-backlog.md))

## 質問一覧

各 Q の本文は検討用 Markdown ([261216-backlog-iteration21-discussion.md](261216-backlog-iteration21-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261216-backlog-iteration21-discussion.md#q-001-本案件の対象範囲) | 本案件の対象範囲 | 解決済み | なし | [LADR-002](261216-backlog-iteration21-lightadr.md#ladr-002-本案件の対象範囲とフェーズ) |
| [Q-002](261216-backlog-iteration21-discussion.md#q-002-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | なし | [LADR-003](261216-backlog-iteration21-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) |
| [Q-003](261216-backlog-iteration21-discussion.md#q-003-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | Q-001 | [LADR-004](261216-backlog-iteration21-lightadr.md#ladr-004-検証範囲とリリース方針) |
| [Q-004](261216-backlog-iteration21-discussion.md#q-004-bl-039-永続パスへの配置) | BL-039 永続パスへの配置 | 解決済み | Q-001 | [LADR-005](261216-backlog-iteration21-lightadr.md#ladr-005-bl-039-永続パスへの配置) |
| [Q-005](261216-backlog-iteration21-discussion.md#q-005-bl-040-空白を含む-windows-のユーザー名) | BL-040 空白を含む Windows のユーザー名 | 解決済み | Q-001 | [LADR-006](261216-backlog-iteration21-lightadr.md#ladr-006-bl-040-空白を含む-windows-のユーザー名) |
| [Q-006](261216-backlog-iteration21-discussion.md#q-006-bl-041-ssh-の往復の削減) | BL-041 SSH の往復の削減 | 解決済み | Q-001 | [LADR-007](261216-backlog-iteration21-lightadr.md#ladr-007-bl-041-ssh-の往復の削減) |
| [Q-007](261216-backlog-iteration21-discussion.md#q-007-bl-017-構造化データの照会の文法) | BL-017 構造化データの照会の文法 | 解決済み | Q-001 | [LADR-008](261216-backlog-iteration21-lightadr.md#ladr-008-bl-017-構造化データの照会) |
| [Q-008](261216-backlog-iteration21-discussion.md#q-008-bl-018-sqlite-の照会) | BL-018 SQLite の照会 | 解決済み | Q-001 | [LADR-009](261216-backlog-iteration21-lightadr.md#ladr-009-bl-018-sqlite-の照会) |

## 対象成果物と合意版

最終仕様の設計書: [261216-backlog-iteration21-design.md](261216-backlog-iteration21-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (Q-001〜Q-008 解決済み、2026-12-16 08:20 自動通過)

最終仕様の合意版 (第 2 ゲート): [261216-backlog-iteration21-design.md](261216-backlog-iteration21-design.md) (2026-12-16 08:19 承認)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-16 02:27 | 案件の開始・WBS 1.1〜1.2 完了 | 前案件 `261215-backlog-iteration20` の第 3 ゲート承認 (`v20261216.0.0` 発行) に続き、ユーザーより次案件の計画の指示 (「次の案件を計画して」) を受領。未着手課題 (優先度「中」12 件、「低」15 件) と候補群を調査し、簡易 ADR (`LADR-001`) と検討用 Markdown (版 1、Q-001〜Q-003) を作成。対策元 `backlog.md` に継続案件を記録し、ユーザー回答待ちへ移行 |
| 2026-12-16 08:05 | WBS 1.3〜1.4 完了 | ユーザーより版 1 の回答 (Q-001: A と B、Q-002: A、Q-003: A) を受領 (ファイルへの記入。対話で「書きました」と通知)。`LADR-002`〜`LADR-004` を作成。前案件の片付けの PR #319 をマージ。対象 5 課題のスクリプトとツールの構成を調べ、外部のモジュール (gojq、YAML、SQLite の 2 種) の増分とライセンスを測り、版 2 の確認項目 (Q-004〜Q-008) を作成 |
| 2026-12-16 08:25 | WBS 1.5〜3.1 完了 | ユーザーより版 2 の回答 (Q-004〜Q-008: すべて A) を受領 (ファイルへの記入。対話で「書きました」と通知)。`LADR-005`〜`LADR-009` を作成。未解決の Q がないため第 1 ゲートを自動通過し、最終仕様 ([261216-backlog-iteration21-design.md](261216-backlog-iteration21-design.md)) を作成。第 2 ゲートの承認待ちへ移行 |
| 2026-12-16 08:19 | 第 2 ゲート承認 | ユーザーより最終仕様の承認 (「承認します。」) を受領。WBS 4 を具体化し、対策元 `backlog.md` の対象 5 課題を「対応中」に更新。計画文書の PR を作成 |

## 反映と検証の記録

まだありません。
