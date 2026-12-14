<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-15 07:39:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-backlog.md` (対策元の残課題一覧)
下流文書: `261215-backlog-iteration15-discussion.md`、`261215-backlog-iteration15-lightadr.md`、`261215-backlog-iteration15-design.md`、`261215-backlog-iteration15-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261215 残課題対策 15 全体管理

ファイル名: `261215-backlog-iteration15-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261215-backlog-iteration15-discussion.md](261215-backlog-iteration15-discussion.md)) に、決定事項は簡易 ADR ([261215-backlog-iteration15-lightadr.md](261215-backlog-iteration15-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261215-backlog-iteration15`

検討用 Markdown の版: 3

状態: 作業中

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元残課題一覧 (`261213-broad-review-backlog.md`) と優先度「高」未着手課題の現行コード (`internal/clientproxy/`、`internal/tools/net_http.go`、`internal/tools/edit.go`・`policy.go`、`internal/remotedns/osconfig_windows.go`、`internal/sshpass/`) の調査、対策元 `backlog.md` の開始記録、および初回決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261215-backlog-iteration15-discussion.md#q-001-本案件の対象範囲)〜[Q-003](261215-backlog-iteration15-discussion.md#q-003-検証範囲とリリース方針)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1: Q-001〜Q-003)
    - ✅ 1.4. 回答検証、簡易 ADR (`LADR-002`〜`LADR-004`)・対策元 `backlog.md` (`BL-002`・`BL-003`・`BL-009` 検討中) 反映、WBS 見直し
    - ✅ 1.5. `BL-002`・`BL-003`・`BL-009` の現行実装の調査 (並行調査) と版 2 の確認項目 ([Q-004](261215-backlog-iteration15-discussion.md#q-004-bl-002-上流プロキシ経由で手元で名前解決できない宛先の扱い)〜[Q-008](261215-backlog-iteration15-discussion.md#q-008-bl-009-呼び出し元の判定に失敗したときの動作)) の作成
    - ✅ 1.6. ユーザー回答の受付と記録 (版 2: Q-004〜Q-008)
    - ✅ 1.7. 版 2 回答検証、簡易 ADR (`LADR-005`〜`LADR-007`) 反映、第 1 ゲート通過判定 (版 3)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認 (Q-001〜Q-008 全件解決済み・全 6 観点確認済み)
    - ✅ 2.2. 方針確定・簡易 ADR (`LADR-001`〜`LADR-007`) 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261215-backlog-iteration15-design.md](261215-backlog-iteration15-design.md)) の作成および対策元 `backlog.md` の状態更新
    - ✅ 3.2. 受入条件と整合性の確認 (`check-encoding`・リンク検査)
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート: 2026-12-15 07:39 JST 承認)
- 🔁️ 4. 承認された最終仕様に従った作業の実施
    - 🔁️ 4.1. 計画文書 PR 作成・CI 通過・`main` マージ ← **CURRENT**
    - ⏸️ 4.2. `BL-002` 実装 (`--proxy-deny-unresolved`・`--deny-unresolved`、監査ログ記録、テスト) とレビュー
    - ⏸️ 4.3. `BL-003` 実装 (承認状態への対象の状態の結び付け、実行直前の同一性確認、テスト) とレビュー
    - ⏸️ 4.4. `BL-009` 実装 (呼び出し元の実行ファイル判定、判定失敗時の動作、テスト) とレビュー
    - ⏸️ 4.5. `docs/ja/`・`docs/en/`・埋め込みヘルプの更新とレビュー
    - ⏸️ 4.6. ローカル `make check`・実装 PR 作成・CI 全 14 ジョブ通過確認・`main` マージ
    - ⏸️ 4.7. 受入条件への適合確認・簡易 ADR 最終確認・対策元 `backlog.md` (`対応済`) 更新・残課題一覧の整理
- ⏸️ 5. 成果物の承認の受付 (第 3 ゲート)
    - ⏸️ 5.1. 成果物・検証結果・残課題の提示
    - ⏸️ 5.2. 成果物の承認の受付 (第 3 ゲート・終了処理)

## 対象と参照資料

対象成果物: `internal/clientproxy/`、`internal/tools/net_http.go`、`internal/policy/`、`internal/tools/` の `--confirm` 対象ツール (`policy.go`、`edit.go`、`files.go`、`fsops.go` ほか)、`internal/sshpass/`、関連ドキュメント (`docs/ja/`、`docs/en/`、`internal/tools/help/`) (根拠: [Q-001](261215-backlog-iteration15-discussion.md#q-001-本案件の対象範囲))

今回の対象範囲: 対策元残課題一覧 ([261213-broad-review-backlog.md](261213-broad-review-backlog.md)) の **`BL-002`** (上流プロキシ経由時の CIDR 検査未通過)、**`BL-003`** (`--confirm` 承認待ちから実行までの TOCTOU 窓)、**`BL-009`** (`ssh-askpass` の呼び出し元検証) の 3 課題 ([LADR-002](261215-backlog-iteration15-lightadr.md#ladr-002-本案件の対象範囲))

書き込み可能な検討文書: この文書、検討用 Markdown ([261215-backlog-iteration15-discussion.md](261215-backlog-iteration15-discussion.md))、簡易 ADR ([261215-backlog-iteration15-lightadr.md](261215-backlog-iteration15-lightadr.md))、対策元残課題一覧 ([261213-broad-review-backlog.md](261213-broad-review-backlog.md))、残課題一覧 (`261215-backlog-iteration15-backlog.md`、必要時)

参照資料と版: `main` (`4c0ed75`)、`v20261215.0.0`、対策元残課題一覧 ([261213-broad-review-backlog.md](261213-broad-review-backlog.md))

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [LADR-001](261215-backlog-iteration15-lightadr.md#ladr-001-案件の起点と対策元残課題一覧) (対策元残課題の消化) |
| 範囲・境界 | 確認済み | [Q-001](261215-backlog-iteration15-discussion.md#q-001-本案件の対象範囲) ([LADR-002](261215-backlog-iteration15-lightadr.md#ladr-002-本案件の対象範囲)) |
| 入力・根拠 | 確認済み | `main` (`4c0ed75`)、[261213-broad-review-backlog.md](261213-broad-review-backlog.md) |
| 整合性・依存関係 | 確認済み | [Q-004](261215-backlog-iteration15-discussion.md#q-004-bl-002-上流プロキシ経由で手元で名前解決できない宛先の扱い)〜[Q-008](261215-backlog-iteration15-discussion.md#q-008-bl-009-呼び出し元の判定に失敗したときの動作) ([LADR-005](261215-backlog-iteration15-lightadr.md#ladr-005-上流プロキシ経由で名前解決できない宛先の扱い)・[LADR-006](261215-backlog-iteration15-lightadr.md#ladr-006-承認時点の対象の照合と実行直前の同一性確認)・[LADR-007](261215-backlog-iteration15-lightadr.md#ladr-007-ssh-askpass-の呼び出し元の判定)) |
| 実現性・例外 | 確認済み | [Q-002](261215-backlog-iteration15-discussion.md#q-002-推進体制と委譲方針) ([LADR-003](261215-backlog-iteration15-lightadr.md#ladr-003-推進体制と委譲順序および事前承認))。異常時・境界条件は [Q-004](261215-backlog-iteration15-discussion.md#q-004-bl-002-上流プロキシ経由で手元で名前解決できない宛先の扱い)・[Q-008](261215-backlog-iteration15-discussion.md#q-008-bl-009-呼び出し元の判定に失敗したときの動作) (判定失敗時) と最終仕様の制限で確認 |
| 受入条件・検証 | 確認済み | [Q-003](261215-backlog-iteration15-discussion.md#q-003-検証範囲とリリース方針) ([LADR-004](261215-backlog-iteration15-lightadr.md#ladr-004-検証範囲とリリース方針)) |

## 質問一覧

各 Q の本文は検討用 Markdown ([261215-backlog-iteration15-discussion.md](261215-backlog-iteration15-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261215-backlog-iteration15-discussion.md#q-001-本案件の対象範囲) | 本案件の対象範囲 | 解決済み | なし | [LADR-002](261215-backlog-iteration15-lightadr.md#ladr-002-本案件の対象範囲) |
| [Q-002](261215-backlog-iteration15-discussion.md#q-002-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | なし | [LADR-003](261215-backlog-iteration15-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) |
| [Q-003](261215-backlog-iteration15-discussion.md#q-003-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | Q-001 | [LADR-004](261215-backlog-iteration15-lightadr.md#ladr-004-検証範囲とリリース方針) |
| [Q-004](261215-backlog-iteration15-discussion.md#q-004-bl-002-上流プロキシ経由で手元で名前解決できない宛先の扱い) | BL-002 上流プロキシ経由で手元で名前解決できない宛先の扱い | 解決済み | Q-001 | [LADR-000](261215-backlog-iteration15-lightadr.md#ladr-005-上流プロキシ経由で名前解決できない宛先の扱い) |
| [Q-005](261215-backlog-iteration15-discussion.md#q-005-bl-003-承認時点の対象と実行時の対象の照合) | BL-003 承認時点の対象と実行時の対象の照合 | 解決済み | Q-001、Q-006 | [LADR-000](261215-backlog-iteration15-lightadr.md#ladr-006-承認時点の対象の照合と実行直前の同一性確認) |
| [Q-006](261215-backlog-iteration15-discussion.md#q-006-bl-003-実行中の検査から書き込みまでの間の差し替え対策) | BL-003 実行中の検査から書き込みまでの間の差し替え対策 | 解決済み | Q-005 | [LADR-000](261215-backlog-iteration15-lightadr.md#ladr-006-承認時点の対象の照合と実行直前の同一性確認) |
| [Q-007](261215-backlog-iteration15-discussion.md#q-007-bl-009-ssh-askpass-の呼び出し元の判定方法) | BL-009 ssh-askpass の呼び出し元の判定方法 | 解決済み | Q-001、Q-008 | [LADR-000](261215-backlog-iteration15-lightadr.md#ladr-007-ssh-askpass-の呼び出し元の判定) |
| [Q-008](261215-backlog-iteration15-discussion.md#q-008-bl-009-呼び出し元の判定に失敗したときの動作) | BL-009 呼び出し元の判定に失敗したときの動作 | 解決済み | Q-007 | [LADR-000](261215-backlog-iteration15-lightadr.md#ladr-007-ssh-askpass-の呼び出し元の判定) |

## 対象成果物と合意版

最終仕様の設計書: [261215-backlog-iteration15-design.md](261215-backlog-iteration15-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 3 (2026-12-15 06:52 JST。Q-001〜Q-008 がすべて解決済み)

最終仕様の合意版 (第 2 ゲート): 2026-12-15 07:39 JST に承認

更新予定の成果物: `internal/policy/hosts.go`、`internal/clientproxy/`、`internal/bridge/`、`internal/tools/` (`net_http.go`、`policy.go`、`tools.go`、`edit.go`、`files.go`、`fsops.go`、`atomic.go`)、`internal/config/`、`cmd/backscratcher/`、`internal/sshpass/`、関連ドキュメント (`docs/ja/`、`docs/en/`、`internal/tools/help/`)

受入条件:
1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. PR 上の GitHub Actions CI 全 14 ジョブが通過すること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプが最終仕様と一致し、`AGENTS.md` の文書規約に適合していること
5. 問題がなければ案件完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-15 06:41 | 案件の開始 | 前案件 `261214-backlog-iteration14` の完了 (`v20261215.0.0` 発行) に続き、ユーザーより次案件の開始指示 (「最終確認とReleaseに並行して、次の案件を開始しましょう。」) を受領。全体管理文書を作成し、WBS 1.1 (対策元残課題一覧と現行コードの調査) を実施 |
| 2026-12-15 06:41 | WBS 1.1・1.2 完了・1.3 着手 | 簡易 ADR ([LADR-001](261215-backlog-iteration15-lightadr.md#ladr-001-案件の起点と対策元残課題一覧)) と検討用 Markdown (版 1、Q-001〜Q-003) を作成し、対策元 `backlog.md` に継続案件を記録。ユーザー回答待ちへ移行 |
| 2026-12-15 06:45 | WBS 1.3・1.4 完了・1.5 着手 | 版 1 (Q-001〜Q-003) のユーザー回答 (いずれも A) を受付・記録。簡易 ADR (`LADR-002`〜`LADR-004`) と対策元 `backlog.md` (`BL-002`・`BL-003`・`BL-009` 検討中) を更新。3 課題の現行実装を並行調査中 |
| 2026-12-15 06:47 | WBS 1.5 完了・1.6 着手 | 3 課題の並行調査の結果をもとに、検討用 Markdown 版 2 として [Q-004](261215-backlog-iteration15-discussion.md#q-004-bl-002-上流プロキシ経由で手元で名前解決できない宛先の扱い)〜[Q-008](261215-backlog-iteration15-discussion.md#q-008-bl-009-呼び出し元の判定に失敗したときの動作) を追記。ユーザー回答待ちへ移行 |
| 2026-12-15 06:52 | WBS 1.6 完了・1.7 着手 | 版 2 (Q-004〜Q-008) のユーザー回答 (いずれも推奨案) を受付・記録 |
| 2026-12-15 06:52 | 第 1 ゲート自動通過・3.1 着手 | 簡易 ADR (`LADR-005`〜`LADR-007`) を反映。全 8 問解決済み・全 6 観点確認済み・簡易 ADR 一致を確認し、第 1 ゲートを自動通過 (合意版: 版 3)。最終仕様の作成へ着手 |
| 2026-12-15 06:52 | WBS 3.1・3.2 完了・3.3 着手 | 最終仕様 ([261215-backlog-iteration15-design.md](261215-backlog-iteration15-design.md)) を作成し、対策元 `backlog.md` (`BL-002`・`BL-003`・`BL-009` 対応中) を更新。第 2 ゲート (最終仕様の承認待ち) へ移行 |
| 2026-12-15 07:39 | 第 2 ゲート承認・4.1 着手 | ユーザーより最終仕様の承認を受領 (「承認」)。フェーズ 4 の WBS を具体化し、計画文書 PR の作成へ着手 |

## 反映と検証の記録

- 未実施
