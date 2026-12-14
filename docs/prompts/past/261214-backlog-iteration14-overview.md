<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-15 06:29:37 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-backlog.md` (対策元の残課題一覧)
下流文書: `261214-backlog-iteration14-discussion.md`、`261214-backlog-iteration14-lightadr.md`、`261214-backlog-iteration14-design.md`、`261214-backlog-iteration14-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261214 残課題対策 14 全体管理

ファイル名: `261214-backlog-iteration14-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261214-backlog-iteration14-discussion.md](261214-backlog-iteration14-discussion.md)) に、決定事項は簡易 ADR ([261214-backlog-iteration14-lightadr.md](261214-backlog-iteration14-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261214-backlog-iteration14`

検討用 Markdown の版: 5

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元残課題一覧 (`261213-broad-review-backlog.md`) と優先度「高」未着手課題の現行コード (`internal/jobs/`、`internal/tools/exec.go`、`internal/tools/edit.go`、`internal/sshpass/`) の調査、対策元 `backlog.md` の開始記録、および初回決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261214-backlog-iteration14-discussion.md#q-001-本案件の対象範囲)〜[Q-003](261214-backlog-iteration14-discussion.md#q-003-検証範囲とリリース方針)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1: Q-001〜Q-003)
    - ✅ 1.4. 回答検証、簡易 ADR (`LADR-002`〜`LADR-004`)・対策元 `backlog.md` (`BL-004`〜`BL-006` 検討中) 反映、WBS 見直し
    - ✅ 1.5. 版 2 の確認項目 ([Q-004](261214-backlog-iteration14-discussion.md#q-004-bl-004-上限オプションの構成と対象ツール)〜[Q-009](261214-backlog-iteration14-discussion.md#q-009-kiro-cli-と-claude-の利用上限)) の作成
    - ✅ 1.6. ユーザー回答の受付と記録 (版 2: Q-004〜Q-009)
    - ✅ 1.7. 版 2 回答検証、簡易 ADR (`LADR-003` 更新、`LADR-005`〜`LADR-007`) 反映、第 1 ゲート通過判定 (版 3)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認 (Q-001〜Q-009 全件解決済み・全 6 観点確認済み)
    - ✅ 2.2. 方針確定・簡易 ADR (`LADR-001`〜`LADR-007`) 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261214-backlog-iteration14-design.md](261214-backlog-iteration14-design.md)) の作成および対策元 `backlog.md` の状態更新
    - ✅ 3.2. 受入条件と整合性の確認 (`check-encoding`・リンク検査)
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート: 2026-12-14 21:17 JST 承認)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 PR 作成・CI 通過・`main` マージ (PR #289、`e43c32a`)
    - ✅ 4.2. `BL-004` 実装 (`--max-jobs`・`--max-exec`、上限到達時エラー、テスト) とレビュー (`grok` 実装・レビュー済、コミット `e848fb8`)
    - ✅ 4.3. `BL-005` 実装 (標準入力の状態管理、EOF 予約、強制クローズ、テスト) とレビュー (`grok` 実装・レビュー後に PTY 強制クローズを修正、コミット `2607bb7`)
    - ✅ 4.4. `BL-006` 実装 (`Ring.Changed`・`OutputArrived`、通知駆動待機、64 KiB 増分照合、テスト) とレビュー (`grok` 実装・レビュー済、コミット `6a880c8`)
    - ✅ 4.5. `docs/ja/`・`docs/en/`・埋め込みヘルプの更新とレビュー (`grok` 実装・レビュー済、コミット `698ca58`)
    - ✅ 4.6. ローカル `make check`・実装 PR 作成・CI 全 14 ジョブ通過確認・`main` マージ (PR #290、`5bbfe5b`)
    - ✅ 4.7. 受入条件への適合確認・簡易 ADR 最終確認・対策元 `backlog.md` (`対応済`) 更新・残課題一覧の整理 (`261214-backlog-iteration14-backlog.md` に BL-001 の 1 件)
    - ✅ 4.8. 本案件の残課題 `BL-001` (`TestNetCheckNoCertRequestDoesNotWait` の `-race` 時の失敗) の原因調査と対策 (Fable 調査・修正、レビュー済、コミット `549722f`)
    - ✅ 4.9. `BL-001` 対策のレビュー・ローカル検証・PR 作成・CI 全 14 ジョブ通過確認・`main` マージ (PR #296、`3061e92`)
    - ✅ 4.10. 作業中に摘出した本案件の残課題 `BL-002` (`job_start` の初期入力直後の `job_write` の誤エラー) の方針確認 ([Q-010](261214-backlog-iteration14-discussion.md#q-010-bl-005-の初期入力直後の-job_write-の競合): 案 A)
    - ✅ 4.11. `BL-002` の実装・レビュー・日英ドキュメントとヘルプの更新・PR 作成・CI 全 14 ジョブ通過確認・`main` マージ (`grok` 実装・レビュー済、コミット `c7734e6`、PR #297、`6817954`)
    - ✅ 4.12. 受入条件への再適合確認・簡易 ADR (`LADR-006`) 更新・対策元 `backlog.md` (`BL-005`) 更新・残課題一覧の整理 (`BL-001`・`BL-002` とも対応済みで残渣なしのため `261214-backlog-iteration14-backlog.md` を削除)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 追加対応 (`BL-001`・`BL-002`) 後の成果物・検証結果・残課題の再提示
    - ✅ 5.3. 成果物の承認の受付 (第 3 ゲート: 2026-12-15 06:29 JST 承認) およびリリース判断 (`v20261215.0.0` を発行)

## 対象と参照資料

対象成果物: `internal/jobs/`、`internal/limit/`、`internal/tools/exec.go`、`internal/config/`、`cmd/backscratcher/`、関連ドキュメント (`docs/ja/`、`docs/en/`、`internal/tools/help/`)

今回の対象範囲: 作業中に摘出した本案件の残課題 **`BL-001`** (`TestNetCheckNoCertRequestDoesNotWait` の `-race` 時の失敗) と **`BL-002`** (`job_start` の初期入力直後の `job_write` の誤エラー) (第 3 ゲートで追加、[LADR-002](261214-backlog-iteration14-lightadr.md#ladr-002-本案件の対象範囲)) と、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の **`BL-004`** (`exec_run` と `job_start` の同時実行数・アクティブジョブ数上限)、**`BL-005`** (`Job.Write` タイムアウト後の `stdinMu` 占有解消)、**`BL-006`** (`job_read` の 50 ms ポーリングのイベント駆動化) の 3 課題 ([LADR-002](261214-backlog-iteration14-lightadr.md#ladr-002-本案件の対象範囲))

書き込み可能な検討文書: この文書、検討用 Markdown ([261214-backlog-iteration14-discussion.md](261214-backlog-iteration14-discussion.md))、簡易 ADR ([261214-backlog-iteration14-lightadr.md](261214-backlog-iteration14-lightadr.md))、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))、残課題一覧 (`261214-backlog-iteration14-backlog.md`、必要時)

参照資料と版: `main` (`329f709`)、`v20261214.1.0`、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [LADR-001](261214-backlog-iteration14-lightadr.md#ladr-001-案件の起点と対策元残課題一覧) (対策元残課題の消化) |
| 範囲・境界 | 確認済み | [Q-001](261214-backlog-iteration14-discussion.md#q-001-本案件の対象範囲) ([LADR-002](261214-backlog-iteration14-lightadr.md#ladr-002-本案件の対象範囲)) |
| 入力・根拠 | 確認済み | `main` (`329f709`)、[261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md) |
| 整合性・依存関係 | 確認済み | [Q-004](261214-backlog-iteration14-discussion.md#q-004-bl-004-上限オプションの構成と対象ツール)〜[Q-008](261214-backlog-iteration14-discussion.md#q-008-bl-006-job_read-の-until-判定範囲) ([LADR-005](261214-backlog-iteration14-lightadr.md#ladr-005-同時実行数とジョブ数の上限)・[LADR-006](261214-backlog-iteration14-lightadr.md#ladr-006-書き込み未完了時の後続操作)・[LADR-007](261214-backlog-iteration14-lightadr.md#ladr-007-job_read-のイベント駆動待機と-until-照合範囲)) |
| 実現性・例外 | 確認済み | [Q-002](261214-backlog-iteration14-discussion.md#q-002-推進体制と委譲方針) ([LADR-003](261214-backlog-iteration14-lightadr.md#ladr-003-推進体制と委譲順序および事前承認))、[Q-007](261214-backlog-iteration14-discussion.md#q-007-bl-005-書き込み未完了時の後続操作)、[Q-009](261214-backlog-iteration14-discussion.md#q-009-kiro-cli-と-claude-の利用上限) ([LADR-003](261214-backlog-iteration14-lightadr.md#ladr-003-推進体制と委譲順序および事前承認)・[LADR-006](261214-backlog-iteration14-lightadr.md#ladr-006-書き込み未完了時の後続操作)) |
| 受入条件・検証 | 確認済み | [Q-003](261214-backlog-iteration14-discussion.md#q-003-検証範囲とリリース方針) ([LADR-004](261214-backlog-iteration14-lightadr.md#ladr-004-検証範囲とリリース方針)) |

## 質問一覧

各 Q の本文は検討用 Markdown ([261214-backlog-iteration14-discussion.md](261214-backlog-iteration14-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261214-backlog-iteration14-discussion.md#q-001-本案件の対象範囲) | 本案件の対象範囲 | 解決済み | なし | [LADR-002](261214-backlog-iteration14-lightadr.md#ladr-002-本案件の対象範囲) |
| [Q-002](261214-backlog-iteration14-discussion.md#q-002-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | Q-009 | [LADR-003](261214-backlog-iteration14-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) |
| [Q-003](261214-backlog-iteration14-discussion.md#q-003-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | Q-001 | [LADR-004](261214-backlog-iteration14-lightadr.md#ladr-004-検証範囲とリリース方針) |
| [Q-004](261214-backlog-iteration14-discussion.md#q-004-bl-004-上限オプションの構成と対象ツール) | BL-004 上限オプションの構成と対象ツール | 解決済み | Q-001、Q-005 | [LADR-005](261214-backlog-iteration14-lightadr.md#ladr-005-同時実行数とジョブ数の上限) |
| [Q-005](261214-backlog-iteration14-discussion.md#q-005-bl-004-上限の既定値) | BL-004 上限の既定値 | 解決済み | Q-004、Q-006 | [LADR-005](261214-backlog-iteration14-lightadr.md#ladr-005-同時実行数とジョブ数の上限) |
| [Q-006](261214-backlog-iteration14-discussion.md#q-006-bl-004-上限到達時の挙動) | BL-004 上限到達時の挙動 | 解決済み | Q-005 | [LADR-005](261214-backlog-iteration14-lightadr.md#ladr-005-同時実行数とジョブ数の上限) |
| [Q-007](261214-backlog-iteration14-discussion.md#q-007-bl-005-書き込み未完了時の後続操作) | BL-005 書き込み未完了時の後続操作 | 解決済み | Q-001 | [LADR-006](261214-backlog-iteration14-lightadr.md#ladr-006-書き込み未完了時の後続操作) |
| [Q-008](261214-backlog-iteration14-discussion.md#q-008-bl-006-job_read-の-until-判定範囲) | BL-006 job_read の until 判定範囲 | 解決済み | Q-001 | [LADR-007](261214-backlog-iteration14-lightadr.md#ladr-007-job_read-のイベント駆動待機と-until-照合範囲) |
| [Q-009](261214-backlog-iteration14-discussion.md#q-009-kiro-cli-と-claude-の利用上限) | kiro-cli と claude の利用上限 | 解決済み | Q-002 | [LADR-003](261214-backlog-iteration14-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) |
| [Q-010](261214-backlog-iteration14-discussion.md#q-010-bl-005-の初期入力直後の-job_write-の競合) | BL-005 の初期入力直後の job_write の競合 | 解決済み | Q-007 | [LADR-006](261214-backlog-iteration14-lightadr.md#ladr-006-書き込み未完了時の後続操作) |

## 対象成果物と合意版

最終仕様の設計書: [261214-backlog-iteration14-design.md](261214-backlog-iteration14-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 3 (2026-12-14 21:13 JST。Q-001〜Q-009 がすべて解決済み)

最終仕様の合意版 (第 2 ゲート): 2026-12-14 21:17 JST に承認

更新予定の成果物: `internal/jobs/`、`internal/limit/`、`internal/tools/exec.go`、`internal/config/`、`cmd/backscratcher/`、関連ドキュメント (`docs/ja/`、`docs/en/`、`internal/tools/help/`)

受入条件:
1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. PR 上の GitHub Actions CI 全 14 ジョブが通過すること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプが最終仕様と一致し、`AGENTS.md` の文書規約に適合していること
5. 問題がなければ案件完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-14 21:02 | 案件の開始 | 全体管理文書を作成し、WBS 1.1 (対策元残課題一覧と現行コードの調査) に着手 |
| 2026-12-14 21:04 | WBS 1.1・1.2 完了・1.3 着手 | 簡易 ADR ([LADR-001](261214-backlog-iteration14-lightadr.md#ladr-001-案件の起点と対策元残課題一覧)) と検討用 Markdown (版 1、Q-001〜Q-003) を作成し、対策元 `backlog.md` に継続案件を記録。ユーザー回答待ちへ移行 |
| 2026-12-14 21:06 | WBS 1.3 完了・1.4 着手 | 版 1 (Q-001〜Q-003) のユーザー回答を受付・記録。対象を `BL-004`〜`BL-006` に確定 |
| 2026-12-14 21:09 | WBS 1.4・1.5 完了・1.6 着手 | 簡易 ADR (`LADR-002`〜`LADR-004`) と対策元 `backlog.md` (`BL-004`〜`BL-006` 検討中) を更新。版 2 (Q-004〜Q-009) を追記し、ユーザー回答待ちへ移行 |
| 2026-12-14 21:11 | WBS 1.6 完了・1.7 着手 | 版 2 (Q-004〜Q-009) のユーザー回答を受付・記録 |
| 2026-12-14 21:13 | 第 1 ゲート自動通過・3.1 着手 | 簡易 ADR (`LADR-003` 更新、`LADR-005`〜`LADR-007`) を反映。全 9 問解決済み・全 6 観点確認済み・簡易 ADR 一致を確認し、第 1 ゲートを自動通過 (合意版: 版 3)。最終仕様の作成へ着手 |
| 2026-12-14 21:14 | WBS 3.1・3.2 完了・3.3 着手 | 最終仕様 ([261214-backlog-iteration14-design.md](261214-backlog-iteration14-design.md)) を作成し、対策元 `backlog.md` (`BL-004`〜`BL-006` 対応中) を更新。第 2 ゲート (最終仕様の承認待ち) へ移行 |
| 2026-12-14 21:17 | 第 2 ゲート承認・4.1 着手 | ユーザーより最終仕様の承認を受領 (「承認」)。フェーズ 4 の WBS を具体化し、計画文書 PR の作成へ着手 |
| 2026-12-14 21:30 | WBS 4.1 完了・4.2 委譲中 | 計画文書 PR #289 の CI 全 14 ジョブ通過を確認して `main` へマージ (`e43c32a`)。worktree (`feat/job-resource-guards`) を作成し、WBS 4.2 (`BL-004`) を `grok` へ委譲 (委譲時の起動オプション誤り 3 回を修正して再実行) |
| 2026-12-14 21:55 | WBS 4.2 完了・4.3 委譲中 | `grok` による WBS 4.2 (`BL-004`) が完了。差分レビュー、`gofmt`・クロス OS `vet`・全パッケージ `go test`・`internal/jobs` の `-race` 通過を確認し、`feat/job-resource-guards` (`e848fb8`) へコミット。WBS 4.3 (`BL-005`) を `grok` へ委譲 |
| 2026-12-14 22:24 | WBS 4.3 完了・4.4 委譲中 | `grok` による WBS 4.3 (`BL-005`) をレビューし、PTY ジョブの強制クローズで端末へ EOF を書き込みブロックし得る点を修正 (強制クローズでは PTY 入力を閉じずに手放す)。`gofmt`・クロス OS `vet`・全パッケージ `go test`・`-race` 通過を確認し、`2607bb7` へコミット。WBS 4.4 (`BL-006`) を `grok` へ委譲 |
| 2026-12-14 23:01 | WBS 4.4 完了・4.5 委譲中 | `grok` による WBS 4.4 (`BL-006`) をレビューし、`gofmt`・クロス OS `vet`・全パッケージ `go test`・`internal/limit`・`internal/jobs`・ジョブ系 `internal/tools` の `-race` 通過を確認して `6a880c8` へコミット。`main` でも失敗する既存の時間判定テスト (`TestNetCheckNoCertRequestDoesNotWait` の `-race` 時) を残課題一覧 (`261214-backlog-iteration14-backlog.md` の BL-001) へ記録。WBS 4.5 (ドキュメント) を `grok` へ委譲 |
| 2026-12-14 23:22 | WBS 4.5 完了・4.6 着手 | `grok` による WBS 4.5 (日英ドキュメント・埋め込みヘルプ) をレビューし `698ca58` へコミット。ローカル `make check` 通過 (`shellcheck` は未導入のため省略され CI で確認)。`feat/job-resource-guards` を push し、実装 PR #290 を作成して CI 監視を開始 |
| 2026-12-14 23:34 | WBS 4.6・4.7 完了・第 3 ゲート提示 | PR #290 の CI 全 14 ジョブ通過を確認して `main` へマージ (`5bbfe5b`)。受入条件 1〜4 の適合と簡易 ADR (`LADR-001`〜`LADR-007`) の最終整合を確認し、対策元 `backlog.md` の `BL-004`〜`BL-006` を対応済へ更新、本案件の残課題一覧を整理済み (BL-001 の 1 件) とした。第 3 ゲート (成果物承認とリリース判断) へ移行 |
| 2026-12-15 04:56 | 第 3 ゲートでの追加対応・4.8 着手 | ユーザーより本案件の残課題 `BL-001` の深掘りと対策を本案件で行う指示と Fable 利用の許可を受領 (「レースコンディションの深掘りと対策を本案件で行うこと Fable 利用を許可します」)。簡易 ADR (`LADR-002`・`LADR-003`) を更新し、WBS 4.8〜4.10 を追加。予備確認で `-race -count=5` の初回のみ失敗 (229 ms) し 2 回目以降は通過することを確認。WBS 4.8 を Fable へ委譲 |
| 2026-12-15 05:15 | WBS 4.8 完了・4.9 着手 | Fable の調査で、本番コードに競合状態はなく、プロセス内初回の `x509.SystemCertPool()` 読み込み (`-race` 下で約 190〜210 ms) が絶対時間しきい値 (100 ms) を超えることが原因と判明 (システム証明書プールを空にすると修正前のテストも通過することを再現確認)。判定待ちを差し替え可能な変数 `clientCertVerdict` 経由にし、テストを待機回数の計数に変更。変異確認 (証明書要求なしでも待つ改変でテスト失敗)・`make check` 通過を確認し `549722f` へコミット。PR #296 を作成し CI 監視を開始 |
| 2026-12-15 05:28 | WBS 4.10 着手・Q-010 提示 | PR #296 の CI で `test (macos-latest)` の `TestJobStdin` が失敗 (`BL-001` とは無関係)。`job_start` の初期入力を書くゴルーチンが動く前に届いた `job_write` が誤って `previous input is still being written` となる `BL-005` の回帰と判明し、ローカルで再現 (`GOMAXPROCS=1` で 95/100、`-cpu 2`・`-cpu 8` で 0/100)。残課題一覧に `BL-002` を追加し、方針の確認として検討用 Markdown 版 4 に [Q-010](261214-backlog-iteration14-discussion.md#q-010-bl-005-の初期入力直後の-job_write-の競合) を追記。PR #296 の失敗ジョブを再実行 |
| 2026-12-15 05:37 | WBS 4.9・4.10 完了・4.11 着手 | PR #296 の失敗ジョブ再実行で CI 全 14 ジョブ通過を確認し `main` へマージ (`3061e92`)、本案件の残課題 `BL-001` を対応済へ更新。Q-010 のユーザー回答 (A) を受付・記録し、簡易 ADR (`LADR-006`) を更新。`BL-002` の実装に着手 |
| 2026-12-15 06:16 | WBS 4.11 PR 作成 | `grok` による `BL-002` (`job_write` が前の書き込みの完了を自分の待ち時間内で待つ、待ち手の通知チャネル、日英ドキュメントとヘルプ) をレビュー。クロス OS `vet`、`internal/jobs` の `-race -count=10 -cpu 1,4`、`TestJobStdin` の `-count=200 -cpu 1,2` (修正前は `-cpu 1` で 95/100 失敗) とローカル `make check` の通過を確認し `c7734e6` へコミット。PR #297 を作成し CI 監視を開始 |
| 2026-12-15 06:28 | WBS 4.11・4.12 完了・第 3 ゲート再提示 | PR #297 の CI 全 14 ジョブ通過を確認して `main` へマージ (`6817954`)。受入条件 1〜4 への再適合と簡易 ADR (`LADR-001`〜`LADR-007`) の最終整合を確認し、対策元 `backlog.md` の `BL-005` に追加修正を追記。本案件の残課題 `BL-001`・`BL-002` はいずれも対応済みで残渣がないため残課題一覧を削除。検討用 Markdown の版を Q-010 回答反映分として 5 に更新。第 3 ゲート (成果物承認とリリース判断) を再提示 |
| 2026-12-15 06:29 | 第 3 ゲート承認・案件完了 | ユーザーより成果物の承認とリリース指示を受領 (「承認。リリースは、日付が変わったので、v20261215.0.0 です。」)。本案件の残課題がないため記録を `docs/prompts/past/` へ移動し、GitHub Release `v20261215.0.0` を発行 |

## 反映と検証の記録

- **計画文書 PR #289 (`docs/iteration14-plan`)**: CI 全 14 ジョブ通過、`main` へマージ完了 (`e43c32a`)。
- **実装 PR #290 (`feat/job-resource-guards`)**: `BL-004` (`e848fb8`)・`BL-005` (`2607bb7`)・`BL-006` (`6a880c8`)・日英ドキュメントと埋め込みヘルプ (`698ca58`) の 4 コミット。ローカル `make check` (`shellcheck` は未導入のため省略) および GitHub Actions CI 全 14 ジョブ (Linux amd64/arm64・Windows・macOS arm64/amd64・`sudo` 2 種・`skills` 3 種・`ssh-windows`・`dns-lib` 2 種・`build`) 通過、`main` へマージ完了 (`5bbfe5b`)。
- **`BL-001` 対策 PR #296 (`fix/tls-nocert-wait-test`)**: `549722f` の 1 コミット。ローカル `make check` 通過。CI の `test (macos-latest)` が `BL-002` の競合で 1 回失敗し、再実行で全 14 ジョブ通過、`main` へマージ完了 (`3061e92`)。
- **`BL-002` 対策 PR #297 (`fix/job-write-wait-previous`)**: `c7734e6` の 1 コミット (`job_write` が前の書き込みの完了を自分の待ち時間内で待つ、日英ドキュメントと埋め込みヘルプ)。ローカル `make check`、`TestJobStdin` の `-count=200 -cpu 1,2` (修正前は `-cpu 1` で 95/100 失敗)、`internal/jobs` の `-race -count=10 -cpu 1,4` 通過。CI 全 14 ジョブ通過、`main` へマージ完了 (`6817954`)。
- **本案件の残課題**: `BL-001` (PR #296) と `BL-002` (PR #297) はいずれも対応済みで、残渣はありません (残課題一覧は削除)。
- **受入条件**: 1 (テスト追加・通過)、2 (`make check`)、3 (PR #290・#296・#297 の CI 全 14 ジョブ)、4 (日英ドキュメント・埋め込みヘルプの一致、`doclinks`・`docsync` 通過) を満たす。5 (GitHub Release) は第 3 ゲートの承認を受けて `v20261215.0.0` を発行。
