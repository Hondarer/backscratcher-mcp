<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-16 02:23:58 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-backlog.md` (対策元の残課題一覧)
下流文書: `261215-backlog-iteration20-discussion.md`、`261215-backlog-iteration20-lightadr.md`、`261215-backlog-iteration20-design.md`、`261215-backlog-iteration20-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261215 残課題対策 20 全体管理

ファイル名: `261215-backlog-iteration20-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261215-backlog-iteration20-discussion.md](261215-backlog-iteration20-discussion.md)) に、決定事項は簡易 ADR ([261215-backlog-iteration20-lightadr.md](261215-backlog-iteration20-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261215-backlog-iteration20`

検討用 Markdown の版: 2

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元残課題一覧 (`261213-broad-review-backlog.md`) の未着手課題と候補群の調査、対策元 `backlog.md` の開始記録、および初回決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261215-backlog-iteration20-discussion.md#q-001-本案件の対象範囲)〜[Q-003](261215-backlog-iteration20-discussion.md#q-003-検証範囲とリリース方針)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1: Q-001〜Q-003)
    - ✅ 1.4. 回答検証、簡易 ADR (`LADR-002`〜`LADR-004`)・対策元 `backlog.md` (7 課題 検討中) 反映
    - ✅ 1.5. 7 課題の現行実装の調査と版 2 の確認項目 ([Q-004](261215-backlog-iteration20-discussion.md#q-004-bl-046-コンテナーの調査の手段)〜[Q-009](261215-backlog-iteration20-discussion.md#q-009-bl-045-cli-の配列引数の-json)) の作成。`BL-042` は確認項目を作らず最終仕様で定める
    - ✅ 1.6. ユーザー回答の受付と記録 (版 2: Q-004〜Q-009)
    - ✅ 1.7. 版 2 回答検証、簡易 ADR (`LADR-005`〜`LADR-010`) 反映、第 1 ゲート通過判定
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261215-backlog-iteration20-design.md](261215-backlog-iteration20-design.md)) の作成
    - ✅ 3.2. ユーザーの承認の受付 (2026-12-15 22:13 承認)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 (この案件の記録と対策元 `backlog.md`) の PR 作成・CI 確認・`main` へのマージ (PR #316)
    - ✅ 4.2. フェーズ 1 (`BL-046`、`BL-047`、`BL-048`) の委譲・レビュー (worktree `wt-20a`)
    - ✅ 4.3. フェーズ 2 (`BL-042`、`BL-043`、`BL-044`、`BL-045`) の委譲・レビュー (worktree `wt-20b`、4.2 と並行)
    - ✅ 4.4. フェーズ 1 のドキュメント (日英、埋め込みヘルプ) の更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ (PR #317)
    - ✅ 4.5. フェーズ 2 のドキュメントの更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ (PR #318)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート・終了処理。2026-12-16 02:23 JST 承認。リリース `v20261216.0.0`)

## 対象と参照資料

対象成果物: フェーズ 1 (調査ツールの追加) は `internal/tools/` の新しいツール、フェーズ 2 (`session` と CLI の改善) は `internal/session/`・`internal/cli/`。関連ドキュメント (`docs/ja/`、`docs/en/`、`internal/tools/help/`) (根拠: [Q-001](261215-backlog-iteration20-discussion.md#q-001-本案件の対象範囲))

今回の対象範囲: 対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の、フェーズ 1 **`BL-046`** (コンテナー)・**`BL-047`** (定期ジョブ)・**`BL-048`** (一括取得と初動の調査)、フェーズ 2 **`BL-042`** (`session start` の環境変数)・**`BL-043`** (ソケットのパスの長さ)・**`BL-044`** (切り離したセッションでの確認)・**`BL-045`** (CLI の JSON の引数) の 7 課題 ([LADR-002](261215-backlog-iteration20-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))

書き込み可能な検討文書: この文書、検討用 Markdown ([261215-backlog-iteration20-discussion.md](261215-backlog-iteration20-discussion.md))、簡易 ADR ([261215-backlog-iteration20-lightadr.md](261215-backlog-iteration20-lightadr.md))、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))、最終仕様 ([261215-backlog-iteration20-design.md](261215-backlog-iteration20-design.md))

参照資料と版: `main` (`317253d`、最終仕様の作成時)、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))

## 質問一覧

各 Q の本文は検討用 Markdown ([261215-backlog-iteration20-discussion.md](261215-backlog-iteration20-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261215-backlog-iteration20-discussion.md#q-001-本案件の対象範囲) | 本案件の対象範囲 | 解決済み | なし | [LADR-002](261215-backlog-iteration20-lightadr.md#ladr-002-本案件の対象範囲とフェーズ) |
| [Q-002](261215-backlog-iteration20-discussion.md#q-002-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | なし | [LADR-003](261215-backlog-iteration20-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) |
| [Q-003](261215-backlog-iteration20-discussion.md#q-003-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | Q-001 | [LADR-004](261215-backlog-iteration20-lightadr.md#ladr-004-検証範囲とリリース方針) |
| [Q-004](261215-backlog-iteration20-discussion.md#q-004-bl-046-コンテナーの調査の手段) | BL-046 コンテナーの調査の手段 | 解決済み | Q-001 | [LADR-005](261215-backlog-iteration20-lightadr.md#ladr-005-bl-046-コンテナーの調査) |
| [Q-005](261215-backlog-iteration20-discussion.md#q-005-bl-047-定期ジョブの一覧の形) | BL-047 定期ジョブの一覧の形 | 解決済み | Q-001 | [LADR-006](261215-backlog-iteration20-lightadr.md#ladr-006-bl-047-定期ジョブの一覧) |
| [Q-006](261215-backlog-iteration20-discussion.md#q-006-bl-048-一括取得の形) | BL-048 一括取得の形 | 解決済み | Q-001 | [LADR-007](261215-backlog-iteration20-lightadr.md#ladr-007-bl-048-一括取得と初動の調査) |
| [Q-007](261215-backlog-iteration20-discussion.md#q-007-bl-043-長いソケットのパスの扱い) | BL-043 長いソケットのパスの扱い | 解決済み | Q-001 | [LADR-008](261215-backlog-iteration20-lightadr.md#ladr-008-bl-043-長いソケットのパス) |
| [Q-008](261215-backlog-iteration20-discussion.md#q-008-bl-044-切り離したセッションでの確認) | BL-044 切り離したセッションでの確認 | 解決済み | Q-001 | [LADR-009](261215-backlog-iteration20-lightadr.md#ladr-009-bl-044-切り離したセッションでの確認) |
| [Q-009](261215-backlog-iteration20-discussion.md#q-009-bl-045-cli-の配列引数の-json) | BL-045 CLI の配列引数の JSON | 解決済み | Q-001 | [LADR-010](261215-backlog-iteration20-lightadr.md#ladr-010-bl-045-cli-の-json-の引数) |

## 対象成果物と合意版

最終仕様の設計書: [261215-backlog-iteration20-design.md](261215-backlog-iteration20-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (2026-12-15 22:03、全確認項目が解決済み)

最終仕様の合意版 (第 2 ゲート): 2026-12-15 22:04:56 JST 版 (2026-12-15 22:13 承認)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-15 21:55 | 案件の開始・WBS 1.1〜1.2 完了 | 前案件 `261215-backlog-iteration19` の第 3 ゲート承認 (`v20261215.5.0` 発行) に続き、ユーザーより次案件の決定の指示 (「次の案件を決める作業を始めて。」) を受領。未着手課題 (優先度「中」19 件、「低」15 件) と候補群を調査し、簡易 ADR (`LADR-001`) と検討用 Markdown (版 1、Q-001〜Q-003) を作成。対策元 `backlog.md` に継続案件を記録し、ユーザー回答待ちへ移行 |
| 2026-12-15 21:59 | WBS 1.3〜1.5 完了・1.6 着手 | 版 1 (Q-001〜Q-003) のユーザー回答 (ファイルへの記入。Q-001 は A と C、Q-002・Q-003 は A) を受付・記録。簡易 ADR (`LADR-002`〜`LADR-004`) と対策元 `backlog.md` (7 課題 検討中) を更新。7 課題の現行実装を調査し、検討用 Markdown 版 2 として Q-004〜Q-009 を追記 (`BL-042` は確認項目を作らない)。ユーザー回答待ちへ移行 |
| 2026-12-15 22:03 | WBS 1.6〜1.7、2 完了 (第 1 ゲート自動通過) | 版 2 (Q-004〜Q-009) のユーザー回答 (ファイルへの記入。すべて A) を受付・記録。簡易 ADR (`LADR-005`〜`LADR-010`) を作成。全確認項目が解決済みで、第 1 ゲートを自動通過 |
| 2026-12-15 22:04 | WBS 3.1 完了・3.2 着手 | 最終仕様を作成 (`BL-042` は確認項目なしでこの仕様で定める)。ユーザーの承認待ちへ移行 |
| 2026-12-15 22:13 | WBS 3 完了 (第 2 ゲート承認)・4.1〜4.3 着手 | ユーザーより最終仕様の承認 (「最終仕様を承認します。」) を受領。計画文書の PR を作成し、`kiro-cli` (`auto`) にフェーズ 1 (worktree `wt-20a`) とフェーズ 2 (`wt-20b`) を並行委譲。対策元 `backlog.md` の 7 課題を対応中に更新 |
| 2026-12-15 22:50 | WBS 4.1〜4.3 完了・4.4 着手 | 計画文書の PR #316 を CI 全 14 ジョブ通過後にマージ。両フェーズを受領・レビュー。フェーズ 1: Windows のタスク スケジューラーは COM を使わず `schtasks` だけで読む (外部のモジュールなしの COM が難しいため。最終仕様からの逸脱を推進役の判断で採用)、`batch_call` の対象は読み取り専用の注釈を持つツールだけ (外部と通信する `net_request_http`・`net_exchange` を除く)、名前付きパイプは標準ライブラリだけで接続し `go.mod` は不変。実際のエンジンのテストが、コンテナーのない CI のランナーでは飛ばされるため、`docker` があれば busybox のコンテナーを起動して一覧とログを確かめるよう修正。フェーズ 2: `approve` の答えは制御の要求の接続だけから受け取ることを確認。`client.md` の独自の小見出しの検証済みの範囲と制限を、`cli-without-mcp.md` の既存の節へ移し、方法と環境を CI に修正。両フェーズで `gofmt`、4 OS の `go vet`、`go test ./...`、新しいテストの `-race -count=3`、`make check` 通過 |
| 2026-12-15 23:19 | WBS 4.4 完了・4.5 着手 | フェーズ 1 の実装 PR #317 の初回の CI で macOS の 2 ジョブが失敗 (`triage` のテストが、macOS で未対応の `disk_list` の成功を前提にしていた)。テストを OS ごとの期待に修正。CI の記録で、実際のエンジンと定期ジョブのテストが飛ばされずに通ったこと (Ubuntu の Docker、systemd 259 の JSON の出力、Windows Server 2025 のタスク スケジューラー) を確かめ、日英のドキュメントの検証済みの範囲を更新。再実行で CI 全 14 ジョブ通過、`main` へマージ (`eca4dd8`)。フェーズ 2 を `main` へ取り込み直し (競合なし)、3 OS の `go vet`、文書と CLI のテストの通過を確認して、実装 PR を作成 |
| 2026-12-16 02:21 | WBS 4 完了・5 着手 | フェーズ 2 の実装 PR #318 の初回の CI で macOS の 2 ジョブが失敗 (長いソケットのパスのテストが、テストの根を macOS の長い `$TMPDIR` の下に作っていたため、切り替え先も上限を超えた)。テストの根を `/tmp` の下に修正。macOS の CI で `session approve` の疑似端末のテストが実行され通過したことを確認。再実行で CI 全 14 ジョブ通過、`main` へマージ (`f2a3a86`)。worktree `wt-20a`・`wt-20b` と実装ブランチを削除。成果物の承認 (第 3 ゲート) 待ちへ移行 |
| 2026-12-16 02:23 | 第 3 ゲート承認・案件完了 | ユーザーより成果物の承認と版の見直しの指示 (「iteration20 の成果物を承認。日が変わったのでバージョンは見直し」) を受領。日付が変わったため、版を `v20261215.6.0` から `v20261216.0.0` (その日の最初のリリース) に改め、`main` `f2a3a86` から GitHub Release を発行。対象 7 課題がすべて対応済となったため、案件の記録を `docs/prompts/past/` へ移動 |

## 反映と検証の記録

| 対象 | 反映先 | 検証 |
| --- | --- | --- |
| 計画文書 (記録 4 件と対策元 `backlog.md`) | PR #316 (`main` `1969a37`) | CI 全 14 ジョブ通過 |
| `BL-046` (`container_list`・`container_logs`) | PR #317 (`main` `eca4dd8`) | Unix ソケットの模擬の Engine API による単体テスト、CI の Ubuntu (amd64、arm64) の Docker でテストが起動したコンテナーの一覧とログ、手元の Podman 4.9.4 (rootless) |
| `BL-047` (`sched_list`) | PR #317 | 用意した cron の木と記録した `systemctl`・`schtasks` の出力による単体テスト、CI の Ubuntu (systemd 259 の JSON) と Windows Server 2025 のタスク スケジューラーでの実測、手元の systemd 239 (表の出力) |
| `BL-048` (`batch_call`・`triage`) | PR #317 | 単体テスト (結果の順、対象外と確認の要るツールの `error`、ポリシー・秘匿・監査ログ、出力の上限の配分、取り消し、`triage` の OS ごとの結果) |
| `BL-042`〜`BL-045` (`session start` の既定の名前、長いソケットのパス、`session approve`、`KEY:=JSON`) | PR #318 (`main` `f2a3a86`) | 単体テスト (疑似端末による `approve` の承認・拒否・時間切れ・取り消し、長いパスの切り替え、`KEY:=JSON` の各型)。macOS と Linux の CI での疑似端末のテストの実行、`internal/session`・`internal/cli` の `-race -count=3` |
| ドキュメント (日英 `tools.md`、`client.md`、`cli-without-mcp.md`、`reference.md`、`README.md`、埋め込みヘルプ) | PR #317、PR #318 | リンク検査、文字コード検査、検証済みの範囲と制限の記載 |
| 全体 | PR #317 の head `5ce523c`、PR #318 の head `2d54d3c` | `gofmt`、4 OS の `go vet`、`go test ./...`、`make check`、CI 全 14 ジョブ通過 |

Table: 反映と検証の記録
