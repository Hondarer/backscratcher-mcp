<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-25 16:11:45 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
下流文書: `261224-comment-inventory-discussion.md`、`261224-comment-inventory-lightadr.md`、`261224-comment-inventory-validation.md`、`261224-comment-inventory-design.md`、`261224-comment-inventory-backlog.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261224 文書とコメントの棚卸 全体管理

## 案件の識別

検討 ID: `261224-comment-inventory`

検討用 Markdown の版: 6

状態: 実施中

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。フェーズ 4 の項目は、回答に応じて見直します。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対象の規模、既存の規則、`agy` のモデルと利用枠の確認
    - ✅ 1.2. 小さい範囲 (`internal/policy`) での `agy` の試行と、利用枠の消費量の計測
    - ✅ 1.3. `agy` による棚卸の調査の前半 (27 分担のうち 14 分担)
    - ✅ 1.4. 前半の指摘の照合 (引用は全件、内容は 37 件) と、[調査の記録](261224-comment-inventory-validation.md) の作成
    - ✅ 1.5. 課題・論点の抽出と確認項目 ([Q-001](261224-comment-inventory-discussion.md#q-001-指摘のうち直す範囲)〜[Q-005](261224-comment-inventory-discussion.md#q-005-修正の担当)) の作成 (版 1)
    - ✅ 1.6. ユーザー回答 (Q-001〜Q-005) の受付と記録
    - ✅ 1.7. 回答検証、簡易 ADR (`lightadr.md`) 反映、WBS 見直し
    - ✅ 1.8. 前半の指摘のうち、内容が未照合の 120 件の照合
    - ✅ 1.9. 回答と照合から出た追加の論点 ([Q-006](261224-comment-inventory-discussion.md#q-006-fs_copy-のディレクトリの権限)〜[Q-011](261224-comment-inventory-discussion.md#q-011-windows-のソケット一覧のプロセス名)) の確認 (版 3)
    - ✅ 1.10. `agy` による棚卸の調査の後半 (残りの 13 分担。1 つずつ実行)
    - ✅ 1.11. 後半の指摘の照合と記録
    - ✅ 1.12. 後半の照合から出た追加の論点 ([Q-012](261224-comment-inventory-discussion.md#q-012-windows-の-svc_control-の-restart)〜[Q-015](261224-comment-inventory-discussion.md#q-015-日本語の-windows-での-dns-の設定の取得)) の確認 (版 5)
    - ✅ 1.13. 残課題の対策を加える依頼の受付、前提確認、複製での事前検証
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([`261224-comment-inventory-design.md`](261224-comment-inventory-design.md)) の作成
    - ✅ 3.2. 受入条件と整合性の確認
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
    - ✅ 3.4. 最終仕様の改版 (残課題の対策の追加)
    - ✅ 3.5. 改版した最終仕様の承認の受付 (第 2 ゲート)
- 🔁️ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 製品の動作の変更とテスト: ファイルの操作
    - ✅ 4.2. 製品の動作の変更とテスト: サービスとコンテナー
    - ✅ 4.3. 製品の動作の変更とテスト: ネットワークの情報
    - ✅ 4.4. 製品の動作の変更とテスト: remote-dns
    - ✅ 4.5. 製品の動作の変更とテスト: コマンドと内部の処理、既存のテストの修正
    - ✅ 4.6. 文章だけの修正 (エージェントに分担) と差分の確認
    - ✅ 4.7. 検証の記載の修正 (arm64 の配布物の再確認を含む)
    - ✅ 4.8. テストと機械的検証 (Windows、Linux)
    - ✅ 4.9. コミット、push、PR の作成、CI の確認
    - 🔁️ 4.10. 残課題の対策の反映、検証、push、CI の確認 (改版の承認後) ← **CURRENT**
    - ⏸️ 4.11. 受入条件への適合確認、簡易 ADR の最終確認、残課題一覧の整理
- ⏸️ 5. 成果物の承認の受付 (第 3 ゲート)
    - ⏸️ 5.1. 成果物・検証結果・残課題の提示
    - ⏸️ 5.2. 成果物の承認の受付 (第 3 ゲート・終了処理)

## 対象と参照資料

対象成果物: 照合で妥当と確かめた指摘がある文書、コメント、テスト、製品のコード ([LADR-003](261224-comment-inventory-lightadr.md#ladr-003-指摘のうち直す範囲)、[LADR-006](261224-comment-inventory-lightadr.md#ladr-006-コードやテストの動作に関わる指摘の扱い))。ファイルの一覧は最終仕様で定める

今回の対象範囲: `docs/prompts/past/` を除くすべての Markdown と、すべてのソース コードのコメント ([LADR-001](261224-comment-inventory-lightadr.md#ladr-001-案件の対象と進め方))

書き込み可能な検討文書: この文書、検討用 Markdown (`discussion.md`)、簡易 ADR (`lightadr.md`)、調査の記録 (`validation.md`)、残課題一覧 (`backlog.md`)

参照資料と版: `main` (`23ec44d`)、[AGENTS.md](../../../AGENTS.md)、[docs/ja/development.md](../../ja/development.md)

Table: 対象の規模

| 区分 | ファイル数 | 行数 | 大きさ | コメントの行数 |
| --- | --- | --- | --- | --- |
| `docs/ja/` | 17 | 10,146 | 610[KB] | - |
| `docs/en/` | 17 | 10,114 | 933[KB] | - |
| そのほかの Markdown (`docs/prompts/` を除く) | 22 | 2,447 | 257[KB] | - |
| `docs/prompts/past/` の Markdown | 267 | 112,131 | 5,555[KB] | - |
| Go | 650 | 109,464 | 約 3,560[KB] | 約 7,230 |
| スクリプト、ワークフローなど | 77 | 約 10,650 | 約 480[KB] | 約 1,650 |

大きさは文字数を 1,024 で割った値です。コメントの行数は、行頭がコメントの記号の行を数えた概数で、行末のコメントを含みません。

## 調査の進め方

`agy` 1.6.3 を `gemini-helium-xhigh`、書き込みをしない plan モード、非対話で実行します。リポジトリは一時ディレクトリに複製した `23ec44d` を読ませ、結果は決まった形式の JSON で受け取ります。

- **観点**: コードとの矛盾 (`incorrect`)、古い記述 (`stale`)、参照切れ (`broken-ref`)、日英や文書の間の食い違い (`mismatch`)、重複 (`duplicate`)、`AGENTS.md` の規則への違反 (`rule`)、誤解を招く記述 (`unclear`)、必要な説明の不足 (`missing`) の 8 つです。
- **読む範囲**: Markdown、本体のコード、スクリプトは全文を読みます。Go のテストは、コメントの前 1 行から後 7 行までの抜粋を読み、足りない場合に元のファイルを開きます。例外は `internal/policy` で、テストも全文を読みました。
- **順序**: 利用者が読む文書、本体のコード、スクリプト、テストの順です。
- **利用枠の上限**: 5 時間の枠は残り 22% を下回ったら回復を待ちます。前半の調査では週間の枠を 10% 程度残しました。後半は使い切ってよく、並行させずに 1 分担ずつ実行します ([LADR-002](261224-comment-inventory-lightadr.md#ladr-002-週間の利用枠を残す量))。
- **過去の記録**: `docs/prompts/past/` は調べません ([LADR-004](261224-comment-inventory-lightadr.md#ladr-004-過去の記録の扱い))。

Table: 利用枠の計測

| 分担 | 対象 | 所要時間 | 指摘 | 週間の枠の残り | 5 時間の枠の残り |
| --- | --- | --- | --- | --- | --- |
| 開始前 | - | - | - | 41% | 100% |
| 試行 | `internal/policy` の 16 件 | 185[秒] | 11 | 39% | 96% |
| `doc04` | `client.md` の日英 | 238[秒] | 24 | 36% | 84% |
| `src02` | `internal/channel` などの本体のコード 29 件 | 174[秒] | 17 | 34% | 74% |
| `tst01` | テストの抜粋 90 件 | 157[秒] | 8 | 32% | 67% |

前半の 14 分担を終えた時点の残りは、週間の枠が 13%、5 時間の枠が 73% です。後半の 13 分担は、週間の枠の残り 13% から 5% までの間に終わりました (1 分担あたり 1% 未満)。指摘の集計と照合の結果は [調査の記録](261224-comment-inventory-validation.md) にあります。

## 観点別の確認

Table: 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [Q-001](261224-comment-inventory-discussion.md#q-001-指摘のうち直す範囲) |
| 範囲・境界 | 確認済み | [Q-002](261224-comment-inventory-discussion.md#q-002-過去の記録の扱い)、[Q-004](261224-comment-inventory-discussion.md#q-004-コードやテストの動作に関わる指摘の扱い)、[Q-006](261224-comment-inventory-discussion.md#q-006-fs_copy-のディレクトリの権限)〜[Q-011](261224-comment-inventory-discussion.md#q-011-windows-のソケット一覧のプロセス名)、[Q-012](261224-comment-inventory-discussion.md#q-012-windows-の-svc_control-の-restart)〜[Q-015](261224-comment-inventory-discussion.md#q-015-日本語の-windows-での-dns-の設定の取得) は回答済み |
| 入力・根拠 | 確認済み | 全分担の調査と、全件の照合が完了 ([調査の記録](261224-comment-inventory-validation.md)) |
| 整合性・依存関係 | 確認済み | [Q-002](261224-comment-inventory-discussion.md#q-002-過去の記録の扱い) は規則と整合。製品の動作の変更 ([Q-004](261224-comment-inventory-discussion.md#q-004-コードやテストの動作に関わる指摘の扱い)) で変わる文書とテストを確認した。アダプターの動作が変わるため、版の印を上げる |
| 実現性・例外 | 確認済み | `agy` の調査は、週間の利用枠の中で全分担が完了 (「調査の進め方」)。[Q-003](261224-comment-inventory-discussion.md#q-003-直し始める時期)、[Q-005](261224-comment-inventory-discussion.md#q-005-修正の担当) は回答済み |
| 受入条件・検証 | 確認済み | [Q-001](261224-comment-inventory-discussion.md#q-001-指摘のうち直す範囲) は回答済み。受入条件は [最終仕様](261224-comment-inventory-design.md#受入条件) に定めた |

## 質問一覧

Table: 質問一覧

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261224-comment-inventory-discussion.md#q-001-指摘のうち直す範囲) | 指摘のうち直す範囲 | 解決済み | なし | [LADR-003](261224-comment-inventory-lightadr.md#ladr-003-指摘のうち直す範囲) |
| [Q-002](261224-comment-inventory-discussion.md#q-002-過去の記録の扱い) | 過去の記録の扱い | 解決済み | なし | [LADR-004](261224-comment-inventory-lightadr.md#ladr-004-過去の記録の扱い) |
| [Q-003](261224-comment-inventory-discussion.md#q-003-直し始める時期) | 直し始める時期 | 解決済み | Q-001 | [LADR-005](261224-comment-inventory-lightadr.md#ladr-005-直し始める時期) |
| [Q-004](261224-comment-inventory-discussion.md#q-004-コードやテストの動作に関わる指摘の扱い) | コードやテストの動作に関わる指摘の扱い | 解決済み | Q-001 | [LADR-006](261224-comment-inventory-lightadr.md#ladr-006-コードやテストの動作に関わる指摘の扱い) |
| [Q-005](261224-comment-inventory-discussion.md#q-005-修正の担当) | 修正の担当 | 解決済み | Q-001 | [LADR-007](261224-comment-inventory-lightadr.md#ladr-007-修正の担当) |
| [Q-006](261224-comment-inventory-discussion.md#q-006-fs_copy-のディレクトリの権限) | fs_copy のディレクトリの権限 | 解決済み | Q-004 | [LADR-008](261224-comment-inventory-lightadr.md#ladr-008-fs_copy-のディレクトリの権限) |
| [Q-007](261224-comment-inventory-discussion.md#q-007-アダプターを使えないときの通知) | アダプターを使えないときの通知 | 解決済み | Q-004 | [LADR-009](261224-comment-inventory-lightadr.md#ladr-009-アダプターを使えないときの通知) |
| [Q-008](261224-comment-inventory-discussion.md#q-008-archive_read-が途中で切れた行を返すときの続きの位置) | archive_read が途中で切れた行を返すときの続きの位置 | 解決済み | Q-004 | [LADR-010](261224-comment-inventory-lightadr.md#ladr-010-archive_read-の続きの位置) |
| [Q-009](261224-comment-inventory-discussion.md#q-009-call-の---json-に-null-を渡したとき) | call の --json に null を渡したとき | 解決済み | Q-004 | [LADR-011](261224-comment-inventory-lightadr.md#ladr-011-call-の---json-に-null-を渡したとき) |
| [Q-010](261224-comment-inventory-discussion.md#q-010-backscratcher_dns_trace-が空文字列のとき) | BACKSCRATCHER_DNS_TRACE が空文字列のとき | 解決済み | Q-004 | [LADR-012](261224-comment-inventory-lightadr.md#ladr-012-backscratcher_dns_trace-が空文字列のとき) |
| [Q-011](261224-comment-inventory-discussion.md#q-011-windows-のソケット一覧のプロセス名) | Windows のソケット一覧のプロセス名 | 解決済み | Q-004 | [LADR-013](261224-comment-inventory-lightadr.md#ladr-013-windows-のソケット一覧のプロセス名) |
| [Q-012](261224-comment-inventory-discussion.md#q-012-windows-の-svc_control-の-restart) | Windows の svc_control の restart | 解決済み | Q-004 | [LADR-014](261224-comment-inventory-lightadr.md#ladr-014-windows-の-svc_control-の-restart) |
| [Q-013](261224-comment-inventory-discussion.md#q-013-container_logs-のログが-64-mib-を超えたとき) | container_logs のログが 64 MiB を超えたとき | 解決済み | Q-004 | [LADR-015](261224-comment-inventory-lightadr.md#ladr-015-container_logs-のログが-64-mib-を超えたとき) |
| [Q-014](261224-comment-inventory-discussion.md#q-014-svc_list-の-state-に渡せる値) | svc_list の state に渡せる値 | 解決済み | Q-004 | [LADR-016](261224-comment-inventory-lightadr.md#ladr-016-svc_list-の-state-に渡せる値) |
| [Q-015](261224-comment-inventory-discussion.md#q-015-日本語の-windows-での-dns-の設定の取得) | 日本語の Windows での DNS の設定の取得 | 解決済み | Q-004 | [LADR-017](261224-comment-inventory-lightadr.md#ladr-017-日本語の-windows-での-dns-の設定の取得) |

## 対象成果物と合意版

最終仕様の設計書: [`261224-comment-inventory-design.md`](261224-comment-inventory-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 6

最終仕様の合意版 (第 2 ゲート): 2026-12-25 14:05 に承認。残課題の対策を加えた改版は 2026-12-25 15:54 に承認

更新予定の成果物: [最終仕様の「対象」](261224-comment-inventory-design.md#対象) のとおり

受入条件: [最終仕様の「受入条件」](261224-comment-inventory-design.md#受入条件) のとおり

## 経緯

Table: 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-24 07:03 | 案件の開始 | 依頼を受け、ブランチ `docs/comment-inventory` を作成。全体管理文書と簡易 ADR を作成し、`agy` の試行を開始 |
| 2026-12-24 07:18 | 試行と計測の完了 | 指摘の質と利用枠の消費量を確認し、残りの分担の調査を開始 (「調査の進め方」) |
| 2026-12-24 07:21 | 利用枠の指示 | 週間の枠を 10% 程度残す指示を受け、分担を始める条件を残り 14% 以上に変更 |
| 2026-12-24 12:21 | 進捗の確認 | 27 分担のうち 11 分担が完了し、指摘は 192 件。引用は、すべて対象のファイルにあることを確認。週間の枠の残りは 16% |
| 2026-12-24 12:39 | 前半の調査の完了と質問の提示 | 週間の枠の残りが 13% になり、14 分担を終えて停止。指摘は 247 件 (日英の重複を除いて 157 件)。[調査の記録](261224-comment-inventory-validation.md) と検討用 Markdown (版 1、Q-001〜Q-005) を作成 |
| 2026-12-25 07:05 | 回答の受領と WBS 見直し | Q-001〜Q-005 の回答 (Q-004 は B、ほかは A) を記録し、LADR-003〜LADR-007 に反映。製品のコードを対象に加え、未照合の 120 件の照合を後半の調査より先に始める |
| 2026-12-25 07:11 | 前半の照合の完了と追加の質問 | 120 件は、妥当 98、一部妥当 13、採用しない 9。前半の 157 件の照合が終わった ([調査の記録](261224-comment-inventory-validation.md))。動作に関わる論点から Q-006〜Q-011 を作成 (版 3) |
| 2026-12-25 07:20 | 追加の質問の回答の受領 | Q-006〜Q-011 の回答 (すべて A) を記録し、LADR-008〜LADR-013 に反映 (版 4)。次の項目 1.10 は、`agy` の週間の枠が戻る 2026-12-27 08:32 まで待つ |
| 2026-12-25 07:37 | 後半の調査の開始 | 週間の枠を使い切ってよいという指示を受け、残りの 13 分担を 1 つずつ実行 (週間の枠の残りは 13%) |
| 2026-12-25 07:55 | 後半の調査の途中経過 | `doc01b`、`src01`、`src03`〜`src05` の 5 分担が完了し、指摘は 84 件 (日英の重複を除いて 70 件)。引用はすべて原文と一致。週間の枠の残りは 9%。残りの 8 分担の調査を続け、終わった分担の照合を並行して開始 |
| 2026-12-25 08:22 | 全分担の調査の完了 | 後半の 13 分担が完了し、27 分担の調査が終わった。週間の枠の残りは 5%。後半の指摘は 187 件 (日英の重複を除いて 173 件) で、引用はすべて原文と一致。70 件の照合が終わり、残りの 103 件の照合を開始 |
| 2026-12-25 08:26 | 後半の照合の完了と追加の質問 | 後半の 173 件は、妥当 149、一部妥当 14、採用しない 10。全 330 件の照合が終わった (妥当 281、一部妥当 28、採用しない 21)。動作に関わる論点から Q-012〜Q-015 を作成 (版 5) |
| 2026-12-25 14:01 | 追加の質問の回答の受領 | Q-012〜Q-015 の回答 (すべて A) を記録し、LADR-014〜LADR-017 に反映 (版 6) |
| 2026-12-25 14:04 | 第 1 ゲートの通過 | 全 15 件の質問が解決済みで、簡易 ADR の決定と一致することを確認した。合意版は検討用 Markdown の版 6。最終仕様を作成 |
| 2026-12-25 14:04 | 最終仕様の提示 | 最終仕様を提示し、第 2 ゲートの承認を依頼 |
| 2026-12-25 14:05 | 最終仕様の承認 | 変更への着手、ブランチの push、PR の作成を含めて承認を受けた。製品の動作の変更に着手 |
| 2026-12-25 14:29 | 動作の変更とテストを実施 | 4.1〜4.5 を終えた。加えたテストが変更前のコードで失敗することと、Linux の全テストの成功を確認。Windows の全テストは 1 件を除いて成功し、その 1 件 (`TestNetAndJobListsFitOutputLimit`) は並行実行の負荷によるもので、単独では成功。`Policy.DialContext` の検査は、Unix ソケットへの接続 (`net_exchange`) を妨げないよう TCP と UDP に限った |
| 2026-12-25 14:52 | 文章の修正と確認 | effort low のエージェント 8 つの結果と差分をすべて読み、範囲外の変更がないことを確かめた。担当外として挙がった箇所は claude code が直した |
| 2026-12-25 14:52 | 検証の記載の修正 | code-server の arm64 の配布物の取得、照合、選択を WSL で確かめた。Grok は配布元と照合していないと書いた |
| 2026-12-25 14:52 | テストと機械的検証 | Windows と Linux の全テスト、`make check` のほかの検査、スキルのテスト (Oracle Linux 8、9、10)、日本語の表記の検査が成功。実機で `net_get_config` と `net_list_listeners` を確かめた |
| 2026-12-25 15:08 | 残課題の対策の依頼 | 「この場で推進可能な残課題はまとめてやっつけてほしい」という指示を受けた。承認済みの最終仕様の範囲外を含むため、最終仕様を改版して承認を受ける。それまではリポジトリの成果物を変えず、一時ディレクトリの複製で実装と検査を先に行う |
| 2026-12-25 15:21 | PR の CI の成功 | PR #377 の CI (`2064616`) は、すべてのジョブが成功した |
| 2026-12-25 15:21 | 複製での事前検証 | 残課題の対策を一時ディレクトリの複製で実装し、Windows の対象の 4 パッケージ、Linux の全テスト、スキルのテスト (Oracle Linux 8、9、10) が成功した。作業の初めに、編集用のスクリプトの書き込み先の誤りで、承認前のリポジトリの `admin_windows.go` と `common.sh` を書き換えた。コミットする前に気付き、差分を複製へ移して、リポジトリの 2 ファイルを元に戻した |
| 2026-12-25 15:21 | 改版した最終仕様の提示 | 残課題の対策を加えた最終仕様を提示し、第 2 ゲートの承認を依頼 |
| 2026-12-25 15:54 | 改版した最終仕様の承認 | リポジトリへの反映、コミット、push (PR #377 への追加) を含めて承認を受けた。残課題の対策の反映に着手 |
| 2026-12-25 16:01 | 残課題の対策のコミットと push | 残課題ごとの 6 件のコミット (`3a3077b`〜`a0ec4f6`) を PR #377 に加えた。Windows と Linux の全テスト、`make check` のほかの検査、スキルのテストは成功。データ競合の検査と CI は実行中 |
| 2026-12-25 16:11 | tasklist の拒否の確認 | CI のログで `tasklist` の行に ssh の警告が出ていたため、`tasklist` のエラーを出すように直した (`cd022b8`)。`Access denied` を確かめ、文書を `検証済` に改めた。残課題一覧を整理し、残る課題は 1 件 (BL-005) になった |

## 反映と検証の記録

指摘ごとの反映の結果は [調査の記録](261224-comment-inventory-validation.md#反映の結果) に、残した課題 1 件は [残課題一覧](261224-comment-inventory-backlog.md) にあります。

Table: 受入条件への適合

| 受入条件 | 結果 | 根拠 |
| --- | --- | --- |
| 309 件の反映の記録 | 適合 | 採用した 309 件のすべてに結果があることを、記録を作るスクリプトで確認した |
| 製品の動作の変更 | 適合 | 加えたテスト 14 組が、変更前のコードで失敗し、変更後のコードで成功した |
| Windows と Linux での検査 | 適合 | Windows 11 は合格 1181 件、省略 74 件。Linux (WSL 2 の Oracle Linux 8.10) は合格 1299 件、省略 28 件。どちらも失敗は 0 件。`make check` のほかの検査も Linux で成功した |
| 日本語の Windows 11 の実機 | 適合 | `net_get_config` の DNS サーバー 3 件が OS の設定と一致した。`net_list_listeners` は 211 件のすべてにプロセス名を返した |
| 日本語の表記の検査 | 適合 | 変更した文書を検査し、`docs/ja/code-server.md` の 2 か所を直した。調査の記録に残る指摘は、原文の引用と `agy` の文である |
| 日英の一致 | 適合 | 変更した箇所を、日英の差分で読み比べた |
| 残課題の対策 | 適合 | BL-001 と BL-002 のテストは変更前のコードで失敗し、変更後のコードで成功した。BL-006 のプロファイルのテストは、ほかの SID の書き込み権限があるこの PC の既定の一時ディレクトリで、変更前は 6 件が失敗し、変更後は成功した。BL-003 の 2 つの検査は `make check` に含まれ、成功した。BL-004 は、抑えない回線で数えた量が 685,355,432 バイトから 454,697,684〜461,566,908 バイトに減った。BL-005 のプロセス名は、CI の接続で `tasklist` が `Access denied` になることとあわせて確かめた |
| 残課題の対策の後の全検査 | 適合 | Windows 11 は合格 1181 件、省略 75 件。Linux は合格 1299 件、省略 28 件。どちらも失敗は 0 件。データ競合の検査、`make check` のほかの検査、スキルのテスト 39 件も成功した |
| PR の CI | 確認中 | 309 件の反映を push した時点 (`2064616`) の CI は、すべてのジョブが成功した。残課題の対策を push した後に、もう一度確かめる |
