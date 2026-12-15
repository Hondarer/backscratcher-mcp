<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-15 20:51:56 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-backlog.md` (対策元の残課題一覧)
下流文書: `261215-backlog-iteration18-discussion.md`、`261215-backlog-iteration18-lightadr.md`、`261215-backlog-iteration18-design.md`、`261215-backlog-iteration18-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261215 残課題対策 18 全体管理

ファイル名: `261215-backlog-iteration18-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261215-backlog-iteration18-discussion.md](261215-backlog-iteration18-discussion.md)) に、決定事項は簡易 ADR ([261215-backlog-iteration18-lightadr.md](261215-backlog-iteration18-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261215-backlog-iteration18`

検討用 Markdown の版: 2

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元残課題一覧 (`261213-broad-review-backlog.md`) の未着手課題と候補群の現行コードの調査、対策元 `backlog.md` の開始記録、および初回決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261215-backlog-iteration18-discussion.md#q-001-本案件の対象範囲)〜[Q-003](261215-backlog-iteration18-discussion.md#q-003-検証範囲とリリース方針)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1: Q-001〜Q-003)
    - ✅ 1.4. 回答検証、簡易 ADR (`LADR-002`〜`LADR-004`)・対策元 `backlog.md` (7 課題 検討中) 反映
    - ✅ 1.5. 7 課題の現行実装の調査と版 2 の確認項目 ([Q-004](261215-backlog-iteration18-discussion.md#q-004-bl-025-ログの追跡の形)〜[Q-009](261215-backlog-iteration18-discussion.md#q-009-bl-026-インターフェイスの統計の出し方)) の作成。`BL-032` は互換を保つ形 (既存の `pid`・`process` を残し、共有するプロセスを `processes` で返す) を最終仕様で定めるため、確認項目を作らない
    - ✅ 1.6. ユーザー回答の受付と記録 (版 2: Q-004〜Q-009)
    - ✅ 1.7. 版 2 回答検証、簡易 ADR (`LADR-005`〜`LADR-010`) 反映、第 1 ゲート通過判定
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様の作成および対策元 `backlog.md` の状態更新 (7 課題 対応中)
    - ✅ 3.2. 受入条件と整合性の確認 (`check-encoding`・リンク検査)
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 (この案件の記録と対策元 `backlog.md`) の PR 作成・CI 確認・`main` へのマージ (PR #308)
    - ✅ 4.2. フェーズ 1 (`BL-025`、`BL-030`、`BL-031`) の委譲・レビュー (worktree `wt-18a`)
    - ✅ 4.3. フェーズ 2 (`BL-026`、`BL-027`、`BL-028`、`BL-032`) の委譲・レビュー (worktree `wt-18b`、4.2 と並行)
    - ✅ 4.4. フェーズ 1 のドキュメント (日英、埋め込みヘルプ) の更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ (PR #310)
    - ✅ 4.5. フェーズ 2 のドキュメントの更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ (PR #311)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート・終了処理。2026-12-15 20:51 JST 承認。リリース `v20261215.4.0`)

## 対象と参照資料

対象成果物: フェーズ 1 (ログ調査) は `internal/tools/` の `admin*.go`・`log_file.go`、フェーズ 2 (ネットワーク調査) は `net_*.go`・`listen_*.go`。関連ドキュメント (`docs/ja/`、`docs/en/`、`internal/tools/help/`) (根拠: [Q-001](261215-backlog-iteration18-discussion.md#q-001-本案件の対象範囲))

今回の対象範囲: 対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の、フェーズ 1 **`BL-025`** (ログの追跡)・**`BL-030`** (`log_query` の続きの取得と起動の削減)・**`BL-031`** (構造化フィールドと `case_sensitive`)、フェーズ 2 **`BL-026`** (インターフェイスの統計)・**`BL-027`** (DNS のレコード種別と問い合わせ先)・**`BL-028`** (TLS の詳細)・**`BL-032`** (待ち受けの走査の最適化と複数 PID) の 7 課題 ([LADR-002](261215-backlog-iteration18-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))

書き込み可能な検討文書: この文書、検討用 Markdown ([261215-backlog-iteration18-discussion.md](261215-backlog-iteration18-discussion.md))、簡易 ADR ([261215-backlog-iteration18-lightadr.md](261215-backlog-iteration18-lightadr.md))、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))、最終仕様 (`261215-backlog-iteration18-design.md`、第 1 ゲート通過後に作成)

参照資料と版: `main` (`b0b11a0`)、`v20261215.3.0`、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))

## 質問一覧

各 Q の本文は検討用 Markdown ([261215-backlog-iteration18-discussion.md](261215-backlog-iteration18-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261215-backlog-iteration18-discussion.md#q-001-本案件の対象範囲) | 本案件の対象範囲 | 解決済み | なし | [LADR-002](261215-backlog-iteration18-lightadr.md#ladr-002-本案件の対象範囲とフェーズ) |
| [Q-002](261215-backlog-iteration18-discussion.md#q-002-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | なし | [LADR-003](261215-backlog-iteration18-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) |
| [Q-003](261215-backlog-iteration18-discussion.md#q-003-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | Q-001 | [LADR-004](261215-backlog-iteration18-lightadr.md#ladr-004-検証範囲とリリース方針) |
| [Q-004](261215-backlog-iteration18-discussion.md#q-004-bl-025-ログの追跡の形) | BL-025 ログの追跡の形 | 解決済み | Q-001 | [LADR-005](261215-backlog-iteration18-lightadr.md#ladr-005-bl-025-ログの追跡) |
| [Q-005](261215-backlog-iteration18-discussion.md#q-005-bl-030-log_query-の続きの取得と追加の起動の削減) | BL-030 log_query の続きの取得と追加の起動の削減 | 解決済み | Q-001 | [LADR-006](261215-backlog-iteration18-lightadr.md#ladr-006-bl-030-log_query-の続きの取得と起動の削減) |
| [Q-006](261215-backlog-iteration18-discussion.md#q-006-bl-031-構造化フィールドと大文字小文字の区別) | BL-031 構造化フィールドと大文字小文字の区別 | 解決済み | Q-001 | [LADR-007](261215-backlog-iteration18-lightadr.md#ladr-007-bl-031-構造化フィールドと大文字小文字の区別) |
| [Q-007](261215-backlog-iteration18-discussion.md#q-007-bl-027-dns-のレコード種別と問い合わせ先) | BL-027 DNS のレコード種別と問い合わせ先 | 解決済み | Q-001 | [LADR-008](261215-backlog-iteration18-lightadr.md#ladr-008-bl-027-dns-のレコード種別と問い合わせ先) |
| [Q-008](261215-backlog-iteration18-discussion.md#q-008-bl-028-tls-の詳細の出し方) | BL-028 TLS の詳細の出し方 | 解決済み | Q-001 | [LADR-009](261215-backlog-iteration18-lightadr.md#ladr-009-bl-028-tls-の詳細) |
| [Q-009](261215-backlog-iteration18-discussion.md#q-009-bl-026-インターフェイスの統計の出し方) | BL-026 インターフェイスの統計の出し方 | 解決済み | Q-001 | [LADR-010](261215-backlog-iteration18-lightadr.md#ladr-010-bl-026-インターフェイスの統計) |

## 対象成果物と合意版

最終仕様の設計書: [261215-backlog-iteration18-design.md](261215-backlog-iteration18-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (2026-12-15 19:11、Q-001〜Q-009 解決済み)

最終仕様の合意版 (第 2 ゲート): 2026-12-15 19:11:21 JST 版 (2026-12-15 19:20 承認)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-15 18:44 | 案件の開始・WBS 1.1〜1.2 完了 | 前案件 `261215-backlog-iteration17` の第 3 ゲート承認 (`v20261215.3.0` 発行) に続き、ユーザーより次案件の計画の指示 (「片付けと並行して、次の計画を作成して」) を受領。未着手課題 (優先度「中」32 件、「低」15 件) と候補群の現行コードを調査し、簡易 ADR (`LADR-001`) と検討用 Markdown (版 1、Q-001〜Q-003) を作成。対策元 `backlog.md` に継続案件を記録し、ユーザー回答待ちへ移行 |
| 2026-12-15 19:04 | WBS 1.3〜1.5 完了・1.6 着手 | 版 1 (Q-001〜Q-003) のユーザー回答 (ファイルへの記入。Q-001 は A と B を選び、補足で「内部フェーズ分けして 1 案件で進行」) を受付・記録。簡易 ADR (`LADR-002`〜`LADR-004`) と対策元 `backlog.md` (7 課題 検討中) を更新。7 課題の現行実装を調査し、検討用 Markdown 版 2 として Q-004〜Q-009 を追記。ユーザー回答待ちへ移行 |
| 2026-12-15 19:11 | WBS 1.6〜3.2 完了・3.3 着手 | 版 2 (Q-004〜Q-009) のユーザー回答 (ファイルへの記入。すべて A) を受付・記録し、簡易 ADR (`LADR-005`〜`LADR-010`) を作成。全 Q 解決により第 1 ゲートを自動通過。最終仕様 ([261215-backlog-iteration18-design.md](261215-backlog-iteration18-design.md)。フェーズ 1 とフェーズ 2 に分けて記載し、`BL-032` は互換を保つ形を定めた) を作成し、対策元 `backlog.md` (7 課題 対応中) を更新。第 2 ゲートの承認待ちへ移行 |
| 2026-12-15 19:20 | 第 2 ゲート承認・WBS 4 着手 | ユーザーより最終仕様の承認 (「承認。」) を受領。WBS 4 を具体化し、計画文書の PR (4.1) と、フェーズ 1・フェーズ 2 の並行の委譲 (4.2、4.3) に着手 |
| 2026-12-15 20:16 | WBS 4.1〜4.3 完了・4.4 着手 | 計画文書の PR #308 を CI 全 14 ジョブ通過後にマージ。`kiro-cli` (`auto`) にフェーズ 1 (worktree `wt-18a`) とフェーズ 2 (`wt-18b`) を並行委譲し、コードとドキュメントを受領。レビューで仕様との一致を確認 (追跡の `cursor` のパスを読み取りのポリシーで検査、版の判定の保持、取り消し)。フェーズ 2 の `BL-032` は、全 inode の発見時点での走査の打ち切り (最終仕様) を行わない: 最小の PID の親プロセスが先に全 inode を見つけるため、打ち切ると共有するプロセスが `processes` から漏れる。推進役の判断で委譲先の実装 (待ち受けがない場合だけ即時に終える) を採用。フェーズ 1 の検証済みの範囲から、制限に当たる行 (ローテーションの直前の追記) を削除。両フェーズで `gofmt`、4 OS の `go vet`、`go test ./...`、新しいテストの `-race -count=3` 通過 (パッケージ全体の `-race -count=3` は Go の既定の 10 分の時間制限を超えるため、新しいテストに絞った)。フェーズ 1 の `make check` 通過 |
| 2026-12-15 20:31 | WBS 4.4 完了・4.5 着手 | フェーズ 1 の実装 PR #310 が CI 全 14 ジョブ通過、`main` へマージ (`2caccd0`)。フェーズ 2 のブランチを `main` へ取り込み直し (競合なし)、`go vet`、リンク検査、新しいテスト、`make check` (取り込み前) の通過を確認して、実装 PR を作成 |
| 2026-12-15 20:44 | WBS 4 完了・5 着手 | フェーズ 2 の実装 PR #311 が CI 全 14 ジョブ通過、`main` へマージ (`2401496`)。worktree `wt-18a`・`wt-18b` と実装ブランチを削除。成果物の承認 (第 3 ゲート) 待ちへ移行 |
| 2026-12-15 20:51 | 第 3 ゲート承認・案件完了 | ユーザーより成果物の承認と発行の判断 (「iteration18 の成果物を承認し、v20261215.4.0 を発行してよい。」) を受領。`main` `2401496` から GitHub Release `v20261215.4.0` を発行。対象 7 課題がすべて対応済となったため、案件の記録を `docs/prompts/past/` へ移動 |

## 反映と検証の記録

| 対象 | 反映先 | 検証 |
| --- | --- | --- |
| 計画文書 (記録 4 件と対策元 `backlog.md`) | PR #308 (`main` `63e712f`) | CI 全 14 ジョブ通過 |
| `BL-025` (`log_read_file` の `follow`・`cursor`・`wait_ms`) | PR #310 (`main` `2caccd0`) | 単体テスト (追記、行の途中、`rotated`・`truncated`、待ちと取り消し、`cursor` のパスのポリシー検査)、新しいテストの `-race -count=3` |
| `BL-030`・`BL-031` (`log_query` の `cursor`・`fields`・`case_sensitive`) | PR #310 | 記録した `journalctl` の出力による単体テスト (版 239・249・250 と判定できない出力)、Windows のランナーでの `EventRecordID` の継続 |
| `BL-026`・`BL-027`・`BL-028`・`BL-032` | PR #311 (`main` `2401496`) | 用意した `/sys/class/net`・`/proc` の木、テスト中の DNS サーバー、`httptest` の TLS サーバーによる単体テスト、Linux と Windows のランナーでの実測、新しいテストの `-race -count=3` |
| ドキュメント (日英 `tools.md`、埋め込みヘルプ) | PR #310、PR #311 | リンク検査、文字コード検査、検証済みの範囲と制限の記載 |
| 全体 | PR #310 の head `17f0164`、PR #311 の head `11fd01a` | `gofmt`、4 OS の `go vet`、`go test ./...`、`make check` (shellcheck は手元に無く省略)、CI 全 14 ジョブ通過 |

Table: 反映と検証の記録
