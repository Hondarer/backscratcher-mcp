<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-15 16:34:04 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-backlog.md` (対策元の残課題一覧)
下流文書: `261215-backlog-iteration16-discussion.md`、`261215-backlog-iteration16-lightadr.md`、`261215-backlog-iteration16-design.md` (案件の `backlog.md` は残課題なしのため作成せず)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261215 残課題対策 16 全体管理

ファイル名: `261215-backlog-iteration16-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261215-backlog-iteration16-discussion.md](261215-backlog-iteration16-discussion.md)) に、決定事項は簡易 ADR ([261215-backlog-iteration16-lightadr.md](261215-backlog-iteration16-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261215-backlog-iteration16`

検討用 Markdown の版: 2

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元残課題一覧 (`261213-broad-review-backlog.md`) と候補課題の現行コード (`internal/remotedns/osconfig_windows.go`、`internal/clientproxy/gateway.go`・`target.go`) の調査、対策元 `backlog.md` の開始記録、および初回決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261215-backlog-iteration16-discussion.md#q-001-本案件の対象範囲)〜[Q-003](261215-backlog-iteration16-discussion.md#q-003-検証範囲とリリース方針)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1: Q-001〜Q-003)
    - ✅ 1.4. 回答検証、簡易 ADR (`LADR-002`〜`LADR-004`)・対策元 `backlog.md` (`BL-007`・`BL-014`・`BL-015` 検討中) 反映、WBS 見直し
    - ✅ 1.5. `BL-007`・`BL-014`・`BL-015` の現行実装の調査と版 2 の確認項目 ([Q-004](261215-backlog-iteration16-discussion.md#q-004-bl-007-異常終了時に残る名前解決の設定の回復方法)〜[Q-006](261215-backlog-iteration16-discussion.md#q-006-bl-014-平文-http-の-keep-alive-の範囲)) の作成
    - ✅ 1.6. ユーザー回答の受付と記録 (版 2: Q-004〜Q-006)
    - ✅ 1.7. 版 2 回答検証、簡易 ADR (`LADR-005`〜`LADR-007`) 反映、第 1 ゲート通過判定
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様の作成および対策元 `backlog.md` の状態更新 (`BL-007`・`BL-014`・`BL-015` 対応中)
    - ✅ 3.2. 受入条件と整合性の確認 (`check-encoding`・リンク検査)
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 (この案件の記録と対策元 `backlog.md`) の PR 作成・CI 確認・`main` へのマージ (PR #302)
    - ✅ 4.2. 実装用ブランチ (worktree) の作成と `BL-015` (`--proxy-idle-timeout`、`hello` の `proxy_idle`、`proxy_status` の `idle_timeout_ms`) の委譲・レビュー (`f31e98c`)
    - ✅ 4.3. `BL-014` (平文 HTTP のストリームと宛先への接続の再利用、要求ごとの検査と記録) の委譲・レビュー (`63f4097`)
    - ✅ 4.4. `BL-007` (見張りのプロセス、`remote-dns cleanup`、共通の掃除処理) の委譲・レビュー (別 worktree で 4.3 と並行、`1b0cead`)
    - ✅ 4.5. ドキュメント (日英、埋め込みヘルプ、ツールの説明文) の更新
    - 🔁️ 4.6. ローカル検証 (`gofmt`、各 OS の `go vet`、`go test ./...`、`-race`、`make check`) と実装 PR の作成・CI 全 14 ジョブ確認・マージ (PR #303、`211b349`)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示 (残課題なし。案件の `backlog.md` は作成せず)
    - ✅ 5.2. 成果物の承認の受付 (第 3 ゲート・終了処理。2026-12-15 16:34 JST 承認。リリース `v20261215.2.0`)

## 対象と参照資料

対象成果物: `internal/remotedns/` (Windows の名前解決の設定)、`internal/clientproxy/`、`internal/bridge/`、`cmd/backscratcher/`、関連ドキュメント (`docs/ja/`、`docs/en/`、`internal/tools/help/`) (根拠: [Q-001](261215-backlog-iteration16-discussion.md#q-001-本案件の対象範囲))

今回の対象範囲: 対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の **`BL-007`** (Windows `--remote-dns-configure` の異常終了時の NRPT 残留)、**`BL-014`** (クライアント プロキシの平文 HTTP の Keep-Alive)、**`BL-015`** (クライアント プロキシのアイドルタイムアウトの設定) の 3 課題 ([LADR-002](261215-backlog-iteration16-lightadr.md#ladr-002-本案件の対象範囲))

書き込み可能な検討文書: この文書、検討用 Markdown ([261215-backlog-iteration16-discussion.md](261215-backlog-iteration16-discussion.md))、簡易 ADR ([261215-backlog-iteration16-lightadr.md](261215-backlog-iteration16-lightadr.md))、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))、最終仕様 (`261215-backlog-iteration16-design.md`、第 1 ゲート後)、残課題一覧 (`261215-backlog-iteration16-backlog.md`、必要時)

参照資料と版: `main` (`c03dde9`)、`v20261215.1.0`、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [LADR-001](261215-backlog-iteration16-lightadr.md#ladr-001-案件の起点と対策元残課題一覧) (対策元残課題の消化) |
| 範囲・境界 | 確認済み | [Q-001](261215-backlog-iteration16-discussion.md#q-001-本案件の対象範囲) ([LADR-002](261215-backlog-iteration16-lightadr.md#ladr-002-本案件の対象範囲)) |
| 入力・根拠 | 確認済み | `main` (`c03dde9`)、[261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md) |
| 整合性・依存関係 | 確認済み | [Q-004](261215-backlog-iteration16-discussion.md#q-004-bl-007-異常終了時に残る名前解決の設定の回復方法)〜[Q-006](261215-backlog-iteration16-discussion.md#q-006-bl-014-平文-http-の-keep-alive-の範囲) |
| 実現性・例外 | 確認済み | [Q-002](261215-backlog-iteration16-discussion.md#q-002-推進体制と委譲方針) ([LADR-003](261215-backlog-iteration16-lightadr.md#ladr-003-推進体制と委譲順序および事前承認))。異常時 (見張りのプロセスも終了する場合) は [Q-004](261215-backlog-iteration16-discussion.md#q-004-bl-007-異常終了時に残る名前解決の設定の回復方法) |
| 受入条件・検証 | 確認済み | [Q-003](261215-backlog-iteration16-discussion.md#q-003-検証範囲とリリース方針) ([LADR-004](261215-backlog-iteration16-lightadr.md#ladr-004-検証範囲とリリース方針)) |

## 質問一覧

各 Q の本文は検討用 Markdown ([261215-backlog-iteration16-discussion.md](261215-backlog-iteration16-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261215-backlog-iteration16-discussion.md#q-001-本案件の対象範囲) | 本案件の対象範囲 | 解決済み | なし | [LADR-002](261215-backlog-iteration16-lightadr.md#ladr-002-本案件の対象範囲) |
| [Q-002](261215-backlog-iteration16-discussion.md#q-002-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | なし | [LADR-003](261215-backlog-iteration16-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) |
| [Q-003](261215-backlog-iteration16-discussion.md#q-003-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | Q-001 | [LADR-004](261215-backlog-iteration16-lightadr.md#ladr-004-検証範囲とリリース方針) |
| [Q-004](261215-backlog-iteration16-discussion.md#q-004-bl-007-異常終了時に残る名前解決の設定の回復方法) | BL-007 異常終了時に残る名前解決の設定の回復方法 | 解決済み | Q-001 | [LADR-005](261215-backlog-iteration16-lightadr.md#ladr-005-bl-007-異常終了時の名前解決の設定の回復) |
| [Q-005](261215-backlog-iteration16-discussion.md#q-005-bl-015-クライアント-プロキシのアイドルタイムアウトの設定方法) | BL-015 クライアント プロキシのアイドルタイムアウトの設定方法 | 解決済み | Q-001 | [LADR-006](261215-backlog-iteration16-lightadr.md#ladr-006-bl-015-クライアント-プロキシのアイドルタイムアウトの設定) |
| [Q-006](261215-backlog-iteration16-discussion.md#q-006-bl-014-平文-http-の-keep-alive-の範囲) | BL-014 平文 HTTP の Keep-Alive の範囲 | 解決済み | Q-001 | [LADR-007](261215-backlog-iteration16-lightadr.md#ladr-007-bl-014-平文-http-の接続の再利用) |

## 対象成果物と合意版

最終仕様の設計書: [261215-backlog-iteration16-design.md](261215-backlog-iteration16-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (2026-12-15 14:12、Q-001〜Q-006 解決済み)

最終仕様の合意版 (第 2 ゲート): 2026-12-15 14:15:34 JST 版 (2026-12-15 14:18 承認)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-15 12:47 | 案件の開始 | 前案件 `261215-backlog-iteration15` の完了 (`v20261215.1.0` 発行) に続き、ユーザーより次案件の開始指示 (「次の案件を進めましょう」) を受領。全体管理文書を作成し、WBS 1.1 (対策元残課題一覧と候補課題の現行コードの調査) を実施 |
| 2026-12-15 12:47 | WBS 1.1・1.2 完了・1.3 着手 | 簡易 ADR ([LADR-001](261215-backlog-iteration16-lightadr.md#ladr-001-案件の起点と対策元残課題一覧)) と検討用 Markdown (版 1、Q-001〜Q-003) を作成し、対策元 `backlog.md` に継続案件を記録。ユーザー回答待ちへ移行 |
| 2026-12-15 12:56 | WBS 1.3〜1.5 完了・1.6 着手 | 版 1 (Q-001〜Q-003) のユーザー回答 (「3件ともA,A,Aで。」) を受付・記録。簡易 ADR (`LADR-002`〜`LADR-004`) と対策元 `backlog.md` (`BL-007`・`BL-014`・`BL-015` 検討中) を更新。3 課題の現行実装を調査し、検討用 Markdown 版 2 として [Q-004](261215-backlog-iteration16-discussion.md#q-004-bl-007-異常終了時に残る名前解決の設定の回復方法)〜[Q-006](261215-backlog-iteration16-discussion.md#q-006-bl-014-平文-http-の-keep-alive-の範囲) を追記。ユーザー回答待ちへ移行 |
| 2026-12-15 14:15 | WBS 1.6〜3.2 完了・3.3 着手 | 版 2 ([Q-004](261215-backlog-iteration16-discussion.md#q-004-bl-007-異常終了時に残る名前解決の設定の回復方法)〜[Q-006](261215-backlog-iteration16-discussion.md#q-006-bl-014-平文-http-の-keep-alive-の範囲)) のユーザー回答 (「A, A, A で」) を受付・記録し、簡易 ADR (`LADR-005`〜`LADR-007`) を作成。Q-005 の Context の誤り (`--proxy-max-conns` は存在しない) を Assessment で訂正。全 Q 解決により第 1 ゲートを自動通過。最終仕様 ([261215-backlog-iteration16-design.md](261215-backlog-iteration16-design.md)) を作成し、対策元 `backlog.md` (`BL-007`・`BL-014`・`BL-015` 対応中) を更新。第 2 ゲートの承認待ちへ移行 |
| 2026-12-15 14:18 | 第 2 ゲート承認・WBS 4 着手 | ユーザーより最終仕様の承認 (「承認します」) を受領。WBS 4 を具体化し、計画文書の PR (4.1) に着手 |
| 2026-12-15 14:30 | WBS 4.1 完了・4.2 着手 | 計画文書の PR #302 が CI 全 14 ジョブ通過、`main` へマージ (`27829b7`)。実装用 worktree (`feat/proxy-idle-reuse-dns-cleanup`) を作成し、`BL-015` を `grok` へ委譲 |
| 2026-12-15 14:58 | WBS 4.2 完了・4.3/4.4 並行着手 | `BL-015` をレビュー・検証 (`gofmt`、4 OS の `go vet`、`-race -count=3`、`cmd` のテスト) してコミット (`f31e98c`、`client.md` 日英のオプション表を含む)。`BL-014` を同じ worktree で、`BL-007` を別 worktree (`tmp/bl007`) で `grok` へ並行委譲 |
| 2026-12-15 15:56 | WBS 4.3〜4.5 完了・4.6 着手 | `BL-007` をレビューし、見張りのプロセスの準備完了待ちが Windows の無名パイプで使えない読み取り期限 (`SetReadDeadline`) に依存していた不具合を修正してコミット。`BL-014` をレビューし、ストリームを再利用した要求の `proxy_connect` の理由が欠ける点を修正してテストを追加 (`63f4097`)。`BL-007` を同じブランチへ取り込み (`1b0cead`)、ドラフト PR #303 で CI 全 14 ジョブ通過 (Windows の Job からの離脱のテストは skip せず通過)。日英ドキュメントと埋め込みヘルプを更新し、ローカルの `make check` 通過。PR #303 を準備完了にして CI 待ち |
| 2026-12-15 16:08 | WBS 4 完了・5.1 着手 | PR #303 (ドキュメントを含む `3a73219`) が CI 全 14 ジョブ通過、`main` へマージ (`211b349`)。成果物を提示し、第 3 ゲートの承認とリリースの判断を依頼 |
| 2026-12-15 16:34 | 第 3 ゲート承認・案件完了 | ユーザーより成果物の承認 (「承認」) を受領 (リリース版名は提示した `v20261215.2.0`)。対策元 `backlog.md` の `BL-007`・`BL-014`・`BL-015` を対応済 (PR #303) とし、記録を `docs/prompts/past/` へ移して、リリース `v20261215.2.0` を発行 |

## 反映と検証の記録

| 対象 | 検証 | 結果 |
| --- | --- | --- |
| `BL-015`、`BL-014`、`BL-007` の実装 (PR #303) | `gofmt`、`go vet` (linux、windows、darwin、freebsd)、`go test ./...`、`-race -count=3` (`clientproxy`、`bridge`、`channel`)、`make check` | 通過 |
| 同上 | PR #303 の CI 全 14 ジョブ (Windows の Job からの離脱とレジストリのテストを含む) | 通過 |
| 日英ドキュメントと埋め込みヘルプ | リンク検査 (`internal/doclinks`)、`check-encoding`、オプション表の同期テスト (`cmd/backscratcher`) | 通過 |
