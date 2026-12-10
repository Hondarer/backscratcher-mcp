<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-04 06:56:18 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53UEPtP1wYgwi5Bc6WA
稼働 OS: Windows
上流文書: ../past/261203-review-remediation-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261203-remediation-phase2-discussion.md (検討用 Markdown)、261203-remediation-phase2-lightadr.md (簡易 ADR)、261203-remediation-phase2-design.md (最終仕様)、261203-remediation-phase2-backlog.md (残課題一覧)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261203 残課題対策 第 2 期 全体管理

ファイル名: `261203-remediation-phase2-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261203-remediation-phase2-discussion.md`) に、決定事項は簡易 ADR (`261203-remediation-phase2-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261203-remediation-phase2`

検討用 Markdown の版: 4

状態: 完了

## 作業 WBS と進捗管理

この案件の作業 WBS です。対策元は [261203-review-remediation-backlog.md](../past/261203-review-remediation-backlog.md) です。対策する課題の範囲は [Q-001](261203-remediation-phase2-discussion.md#q-001-今回の案件で対策する課題の範囲) の回答で確定するため、フェーズ 3 の項目は範囲の確定後に課題ごとに具体化します。小項目 1 件ごとに、着手直前 (🔁️ への更新と `← **CURRENT**` の付け替え) と完了直後 (✅ への更新と親項目の状態の再判定) に更新します。

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求の調査 (`261203-review-remediation-backlog.md` の 84 件、前案件の簡易 ADR、`AGENTS.md`、`agree-before-implement` スキルの読解。対策元の先頭メタ情報への継続案件の追記)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目の作成 ([Q-001](261203-remediation-phase2-discussion.md#q-001-今回の案件で対策する課題の範囲)〜[Q-006](261203-remediation-phase2-discussion.md#q-006-前案件の-pr-38-の扱い))
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (Q-001〜Q-031 が解決済み)
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR (`261203-remediation-phase2-lightadr.md`) への決定事項の反映、対策元 `261203-review-remediation-backlog.md` の対象課題の状態更新 (LADR-001〜014 に反映済み。対策元の 9 件に方針を反映済み)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート)
    - ✅ 2.1. 全論点に対する未解決事項および追加質問の確認 (Q-001〜Q-031 がすべて解決済み。未回答・未解決の Q はなし)
    - ✅ 2.2. 方針・前提条件の合意確定 (LADR-001〜014。検討用 Markdown の版 4 を合意版とする)
- ✅ 3. 最終仕様の作成と承認の受付
    - ✅ 3.1. `261203-remediation-phase2-design.md` の作成 (対策元 `261203-review-remediation-backlog.md` の 9 件を対応中に更新し、最終仕様へのリンクを追記)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認 (LADR-001〜014 との一致、課題ごとと全体の受入条件、知見の反映計画を確認)
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. BL-064 改行と文字コードの保証 (ci/bl-064-line-endings)
    - ✅ 4.2. BL-105 不安定なテストの修正 (fix/bl-105-flaky-tests)
    - ✅ 4.3. BL-077 スキルのテストと静的検査の CI (ci/bl-077-skill-checks)
    - ✅ 4.4. BL-103 CIDR 規則で拒否した接続の分類 (fix/bl-103-cidr-not-allowed)
    - ✅ 4.5. BL-104 exec_sudo の伏せ字のテスト (fix/bl-104-sudo-progress-test)
    - ✅ 4.6. BL-020 切断後に残るプロセスの終了 (fix/bl-020-leftover-processes)
    - ✅ 4.7. BL-023 制御フレームの送信 (fix/bl-023-control-frames)
    - ✅ 4.8. BL-024 ストリームの中断の伝達 (fix/bl-024-stream-abort)
    - ✅ 4.9. BL-031 一覧と検索の出力の制限 (fix/bl-031-output-limits)
    - ✅ 4.10. 受入条件への適合確認 (全作業の完了確認)
    - ✅ 4.11. 簡易 ADR (`lightadr.md`) の最終確認
    - ✅ 4.12. この案件の `261203-remediation-phase2-backlog.md` の再構築と整理 (未対処項目の転記、対策元の最終状態の確認)
    - ✅ 4.13. 検討文書と対策元の一覧のコミットとマージ (docs/remediation-phase2-records)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物、検証結果、残課題の提示
    - ✅ 5.2. 成果物の承認の受付

## 対象と参照資料

対象成果物: `.gitattributes`、`.github/workflows/ci.yml`、`.agents/skills/**` のスクリプト、`internal/` の `proc`、`procfs` (新規)、`jobs`、`pty`、`server`、`session`、`channel`、`policy`、`forward`、`tools`、`tools/help`、`docs/ja/` と `docs/en/` (`reference.md`、`user-guide.md`、`development.md`)、`AGENTS.md`

今回の対象範囲: BL-020、BL-023、BL-024、BL-031、BL-064、BL-077、BL-103、BL-104、BL-105 の 9 件 (LADR-001)

書き込み可能な検討文書: この文書、検討用 Markdown (`261203-remediation-phase2-discussion.md`)、簡易 ADR (`261203-remediation-phase2-lightadr.md`)。あわせて、対策元の `261203-review-remediation-backlog.md` と、この案件の `261203-remediation-phase2-backlog.md` は、段階に関わらず更新できます。

参照資料と版:

- [../past/261203-review-remediation-backlog.md](../past/261203-review-remediation-backlog.md): 84 件 (BL-020〜BL-062、BL-064、BL-066〜BL-105)。9 件を対応済み、75 件をこの案件の残課題一覧へ転記済み。前案件の記録とともに ``docs/prompts/past/`` へ移動済み。
- [../past/261203-review-remediation-lightadr.md](../past/261203-review-remediation-lightadr.md): 前案件の進め方の決定 (LADR-002〜LADR-005)。
- `main` のコミット `5425048` (PR #38 のマージ後の origin/main)。
- `AGENTS.md`: 文字コード (UTF-8、BOM なし、LF)、ビルド出力、文書規約。日本語版を先に編集し、同じコミットで英語版へ反映します。
- `docs/ja/development.md` の設計規約: 範囲の確定後に、対象課題に関わる箇所を読みます。

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [Q-001](261203-remediation-phase2-discussion.md#q-001-今回の案件で対策する課題の範囲) |
| 範囲・境界 | 確認済み | [Q-001](261203-remediation-phase2-discussion.md#q-001-今回の案件で対策する課題の範囲)、[Q-006](261203-remediation-phase2-discussion.md#q-006-前案件の-pr-38-の扱い) |
| 入力・根拠 | 確認済み | 対策元の一覧は整理済み。各課題の「確認方法」が推定・読解の項目は、対策の前に再現を確かめる (対策元の再開手順) |
| 整合性・依存関係 | 確認済み | Q-007〜Q-030 の各回答で、他の Q との矛盾がないことを確認。旧版との相互接続 (Q-012、Q-018) と通信の形式の維持 (Q-010、Q-011) を確認 |
| 実現性・例外 | 確認済み | [Q-002](261203-remediation-phase2-discussion.md#q-002-linux-と-macos-に固有の課題の検証方法) |
| 受入条件・検証 | 確認済み | [Q-002](261203-remediation-phase2-discussion.md#q-002-linux-と-macos-に固有の課題の検証方法)、[Q-031](261203-remediation-phase2-discussion.md#q-031-bl-077-直すと動作が変わる警告の扱い)。検証の方法 (Go の回帰テストと CI) と静的検査の合格の条件が確定。課題ごとの受入条件は最終仕様で定める |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261203-remediation-phase2-discussion.md#q-001-今回の案件で対策する課題の範囲) | 今回の案件で対策する課題の範囲 | 解決済み | なし | LADR-001 |
| [Q-002](261203-remediation-phase2-discussion.md#q-002-linux-と-macos-に固有の課題の検証方法) | Linux と macOS に固有の課題の検証方法 | 解決済み | Q-001 | LADR-002 |
| [Q-003](261203-remediation-phase2-discussion.md#q-003-ブランチとコミットとマージの方法) | ブランチとコミットとマージの方法 | 解決済み | Q-006 | LADR-003 |
| [Q-004](261203-remediation-phase2-discussion.md#q-004-検討文書と一覧の更新のコミット方法) | 検討文書と一覧の更新のコミット方法 | 解決済み | Q-003 | LADR-004 |
| [Q-005](261203-remediation-phase2-discussion.md#q-005-課題ごとの対策方針の確認の進め方) | 課題ごとの対策方針の確認の進め方 | 解決済み | Q-001 | LADR-005 |
| [Q-006](261203-remediation-phase2-discussion.md#q-006-前案件の-pr-38-の扱い) | 前案件の PR #38 の扱い | 解決済み | Q-003 | LADR-003 |
| [Q-007](261203-remediation-phase2-discussion.md#q-007-bl-020-残ったプロセスを終了させる仕組み) | BL-020 残ったプロセスを終了させる仕組み | 解決済み | なし | LADR-006 |
| [Q-008](261203-remediation-phase2-discussion.md#q-008-bl-020-残ったプロセスを終了させる時点) | BL-020 残ったプロセスを終了させる時点 | 解決済み | Q-007 | LADR-006 |
| [Q-009](261203-remediation-phase2-discussion.md#q-009-bl-020-pty-ジョブの終了の範囲) | BL-020 PTY ジョブの終了の範囲 | 解決済み | Q-007 | LADR-006 |
| [Q-010](261203-remediation-phase2-discussion.md#q-010-bl-023-制御フレームが失われない仕組み) | BL-023 制御フレームが失われない仕組み | 解決済み | Q-011 | LADR-007 |
| [Q-011](261203-remediation-phase2-discussion.md#q-011-bl-023-window-フレームの扱い) | BL-023 window フレームの扱い | 解決済み | Q-010 | LADR-007 |
| [Q-012](261203-remediation-phase2-discussion.md#q-012-bl-024-中断の伝え方) | BL-024 中断の伝え方 | 解決済み | Q-013、Q-014 | LADR-008 |
| [Q-013](261203-remediation-phase2-discussion.md#q-013-bl-024-中断を受けた後の読み取り) | BL-024 中断を受けた後の読み取り | 解決済み | Q-012 | LADR-008 |
| [Q-014](261203-remediation-phase2-discussion.md#q-014-bl-024-tcp-の相手への中断の伝達) | BL-024 TCP の相手への中断の伝達 | 解決済み | Q-012 | LADR-008 |
| [Q-015](261203-remediation-phase2-discussion.md#q-015-bl-031-出力のバイト数の制限の方式) | BL-031 出力のバイト数の制限の方式 | 解決済み | Q-016、Q-017 | LADR-009 |
| [Q-016](261203-remediation-phase2-discussion.md#q-016-bl-031-続きの読み方) | BL-031 続きの読み方 | 解決済み | Q-015 | LADR-009 |
| [Q-017](261203-remediation-phase2-discussion.md#q-017-bl-031-件数の引数の上限) | BL-031 件数の引数の上限 | 解決済み | Q-015 | LADR-009 |
| [Q-018](261203-remediation-phase2-discussion.md#q-018-bl-031-fs_manifest-と-bridge-の呼び出し) | BL-031 fs_manifest と bridge の呼び出し | 解決済み | Q-015 | LADR-009 |
| [Q-019](261203-remediation-phase2-discussion.md#q-019-bl-031-reg_read-の制限) | BL-031 reg_read の制限 | 解決済み | Q-015、Q-016 | LADR-009 |
| [Q-020](261203-remediation-phase2-discussion.md#q-020-bl-031-の-pr-の分け方) | BL-031 の PR の分け方 | 解決済み | Q-003 | LADR-009 |
| [Q-021](261203-remediation-phase2-discussion.md#q-021-bl-064-改行の規則の内容) | BL-064 改行の規則の内容 | 解決済み | なし | LADR-010 |
| [Q-022](261203-remediation-phase2-discussion.md#q-022-bl-064-docsenreferencemd-に紛れた-cr-の修正) | BL-064 docs/en/reference.md に紛れた CR の修正 | 解決済み | Q-021、Q-023 | LADR-010 |
| [Q-023](261203-remediation-phase2-discussion.md#q-023-bl-064-文字コードの検査の範囲) | BL-064 文字コードの検査の範囲 | 解決済み | Q-022 | LADR-010 |
| [Q-024](261203-remediation-phase2-discussion.md#q-024-bl-077-ci-に加える検査) | BL-077 CI に加える検査 | 解決済み | Q-023、Q-025 | LADR-011 |
| [Q-025](261203-remediation-phase2-discussion.md#q-025-bl-077-既存の警告の扱い) | BL-077 既存の警告の扱い | 解決済み | Q-024、Q-031 | LADR-011 |
| [Q-026](261203-remediation-phase2-discussion.md#q-026-bl-103-実アドレスで拒否した接続の分類) | BL-103 実アドレスで拒否した接続の分類 | 解決済み | なし | LADR-012 |
| [Q-027](261203-remediation-phase2-discussion.md#q-027-bl-104-パスワードを伏せることのテストの方式) | BL-104 パスワードを伏せることのテストの方式 | 解決済み | なし | LADR-013 |
| [Q-028](261203-remediation-phase2-discussion.md#q-028-bl-105-testidletimeout-の直し方) | BL-105 TestIdleTimeout の直し方 | 解決済み | Q-029 | LADR-014 |
| [Q-029](261203-remediation-phase2-discussion.md#q-029-bl-105-testnegotiationrules-の直し方) | BL-105 TestNegotiationRules の直し方 | 解決済み | Q-028、Q-030 | LADR-014 |
| [Q-030](261203-remediation-phase2-discussion.md#q-030-bl-105-ほかの時間に依存するテストの扱い) | BL-105 ほかの時間に依存するテストの扱い | 解決済み | Q-028、Q-029 | LADR-014 |
| [Q-031](261203-remediation-phase2-discussion.md#q-031-bl-077-直すと動作が変わる警告の扱い) | BL-077 直すと動作が変わる警告の扱い | 解決済み | Q-025 | LADR-011 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261203-remediation-phase2-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 4 (2026-12-04 01:02 JST の回答の記録後。Q-001〜Q-031 が解決済み)

最終仕様 (design.md) の合意版 (第 2 ゲート): 2026-12-04 01:09 JST 作成の版を承認 (2026-12-04 01:12 JST、Tetsuo Honda の対話セッションでの「承認」)

成果物の合意版 (第 3 ゲート): PR #39〜#47 のマージ後の `main` (記録は PR #48 のマージ コミット `05bbb3b`) を、最終仕様との差異 (BL-023 の送信の優先順位と保留の上限 4096 件、BL-024 の受け付け済みの書き込みの扱いと文書の反映先、BL-031 の `reg_write` への適用、BL-077 の 2 つのライブラリーでのファイル全体の SC2034 の指示) を含めて承認 (2026-12-04 06:56 JST、Tetsuo Honda の対話セッションでの「承認」)

更新予定の成果物: 最終仕様の「課題の順序」の表のとおり (課題ごとに 1 ブランチ、1 コミット)

受入条件: 最終仕様の課題ごとの「受入条件」と「全体の受入条件」

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-03 14:40 | 案件の開始 | 全体管理文書と検討用 Markdown を作成し、対策元 `261203-review-remediation-backlog.md` の先頭メタ情報に継続案件を追記。Q-001〜Q-006 を提示 |
| 2026-12-03 14:43 | 回答の受領 | Q-001〜Q-006 が解決済み (LADR-001〜005)。対策元の 9 件を検討中に更新。PR #38 の CI が BL-105 と同じ不安定さで失敗したため、失敗したジョブを再実行 |
| 2026-12-03 14:54 | 質問の追加 | LADR-005 に従い、9 件の課題ごとの方針の Q-007〜Q-030 を追加 (検討用 Markdown の版 3)。調査で `docs/en/reference.md` の単独の CR を新たに確認し、Q-022 で扱いを確認 |
| 2026-12-03 14:58 | PR #38 のマージ | 再実行で CI がすべて成功し、PR #38 が `main` にマージされた (マージ コミット `5425048`)。作業ツリーを `main` に切り替え (LADR-003) |
| 2026-12-04 00:43 | 回答の受領 | Q-007〜Q-030 が解決済み (LADR-006〜014)。Q-025 は推奨と異なる A (既存の警告をすべて直す) で、指摘どおりに直すと動作が変わる箇所の扱いが決まらないため、Q-031 を追加 (検討用 Markdown の版 4)。対策元の 9 件に方針を反映 |
| 2026-12-04 01:02 | 回答の受領と第 1 ゲートの通過 | Q-031 が解決済み (A、補足「機能は変えない」を LADR-011 に反映)。未回答・未解決の Q がなく、第 1 ゲートを通過 (合意版は検討用 Markdown の版 4)。最終仕様の作成に着手 |
| 2026-12-04 01:09 | 最終仕様の作成 | `261203-remediation-phase2-design.md` を作成。作業 WBS のフェーズ 4 を課題ごとに具体化。対策元の 9 件を対応中に更新。第 2 ゲートの承認を依頼 |
| 2026-12-04 01:12 | 第 2 ゲートの通過 | 最終仕様の承認を受領。課題の作業 (BL-064 から) に着手 |
| 2026-12-04 01:31 | BL-064 の完了 | PR #39 をマージ (`4f1670f`)。CI の文字コードの検査が CR で失敗することを一時的なコミットで確認。対策元の BL-064 を対応済みに更新 |
| 2026-12-04 01:44 | BL-105 の完了 | PR #40 をマージ (`015956b`)。対策元の BL-105 を対応済みに更新 |
| 2026-12-04 02:05 | BL-077 の完了 | PR #41 をマージ (`d101cd9`)。無効化のコメントは計 10 か所で、最終仕様の上限 (10 か所を超えたら確認) に収まった。対策元の BL-077 を対応済みに更新 |
| 2026-12-04 02:19 | BL-103 の完了 | PR #42 をマージ (`eaf6985`)。対策元の BL-103 を対応済みに更新 |
| 2026-12-04 02:31 | BL-104 の完了 | PR #43 をマージ (`21d4d9a`)。対策元の BL-104 を対応済みに更新 |
| 2026-12-04 02:48 | BL-020 の完了 | PR #44 をマージ (`2db823c`)。対策元の BL-020 を対応済みに更新 |
| 2026-12-04 03:02 | BL-023 の完了 | PR #45 をマージ (`94f306c`)。最終仕様の送信の優先順位 (保留リスト、window、優先キュー、データ) のうち、window と優先キューの順序を入れ替えた (飢餓状態の回避)。保留の上限 4096 件を追加。対策元の BL-023 を対応済みに更新 |
| 2026-12-04 03:39 | BL-024 の完了 | PR #46 をマージ (`ba03caa`)。文書の反映先を最終仕様の `reference.md` から `port-forward.md` に変更 (転送の詳細の記載先のため)。対策元の BL-024 を対応済みに更新 |
| 2026-12-04 03:56 | BL-031 の完了 | PR #47 をマージ (`bab52e6`)。`reg_write` の応答にも値の切り詰めを適用 (最終仕様の範囲を補足)。対策元の BL-031 を対応済みに更新 |
| 2026-12-04 03:57 | 受入条件の確認 | 9 件の PR (#39〜#47) がマージ済みで、課題のブランチは削除済み (案件外の既存ブランチ `feature/rename-remote-hands` は対象外)。各課題の受入条件を満たすことを確認。変更した文書に未検証の記載は残っていない |
| 2026-12-04 03:57 | 簡易 ADR の最終確認 | LADR-001〜014 が実装と一致することを確認。LADR-011 (無効化はその行に付ける) に対し、2 つのライブラリーの SC2034 はファイル全体への指示とした (第 3 ゲートで提示)。最終仕様との差分は、BL-023 の送信の優先順位、保留の上限 4096 件、BL-024 の文書の反映先、BL-031 の `reg_write` への適用 |
| 2026-12-04 03:59 | 残課題一覧の作成 | `261203-remediation-phase2-backlog.md` を作成 (転記 75 件、新規 BL-106 の 1 件、容認した限界 5 件)。対策元の一覧の 75 件を「次フェーズへ転記」に更新。対策元の全項目が対応済みまたは転記済みとなったため、前案件 261203-review-remediation の記録 5 件を `docs/prompts/past/` へ移動し、相互のリンクを更新 |
| 2026-12-04 04:08 | 記録のマージ | PR #48 をマージ (`05bbb3b`)。第 3 ゲートのため、成果物、検証結果、残課題を提示 |
| 2026-12-04 06:56 | 第 3 ゲートの通過 | 最終仕様との差異を含めて、成果物の承認を受領。作業 WBS がすべて完了し、この案件の合意フローを完了。残課題 76 件は `261203-remediation-phase2-backlog.md` に残るため、この案件の記録は `current/` に置いたまま |

## 反映と検証の記録

課題ごとの反映先と検証の結果です。課題の詳細な対処は、対策元の一覧 ([../past/261203-review-remediation-backlog.md](../past/261203-review-remediation-backlog.md)) の各項目の「継続作業での経緯と対処」に記録しています。

| 課題 | PR とマージ コミット | 検証 |
| --- | --- | --- |
| BL-064 | #39 `4f1670f` | `git add --renormalize .` で差分なし。CR を含む一時的なコミットで、CI の文字コードの検査が失敗することを確認 (run 47148684544) |
| BL-105 | #40 `015956b` | 追加したテストが修正前に失敗することを確認。CI の全ジョブが成功 |
| BL-077 | #41 `d101cd9` | 既存の指摘 (shellcheck 44 件、PSScriptAnalyzer 5 件) を CI で取得して修正。`remote.sh` は変更前の版と経路ごとに比較。Oracle Linux 8 と 10 のコンテナーのテストが成功 |
| BL-103 | #42 `eaf6985` | 追加したテストが修正前に失敗することを確認 (SOCKS5 の応答 1) |
| BL-104 | #43 `21d4d9a` | 伏せ字の処理を外した一時的なコミットで、ubuntu-latest でテストが失敗することを確認 (run 47161108564)。本番の CI でテストが省略されずに成功 |
| BL-020 | #44 `2db823c` | グループの終了を無効にした一時的なコミットで、追加した 6 件のテストが ubuntu-latest と macos-latest で失敗することを確認 (run 47164409511) |
| BL-023 | #45 `94f306c` | 対策元の再現手順のテストが修正前に `control queue full` で失敗。window フレームの数は 1024 から 258 に減少 |
| BL-024 | #46 `ba03caa` | `TestPeerCloseReleasesWriterAndSlot` が `main` で失敗することを一時的な作業ツリーで確認。追加したテストを Windows で 40 回連続で実行して競合を検出し修正。CI の全ジョブが 2 回続けて成功 |
| BL-031 | #47 `bab52e6` | 8[KiB] の上限で 5 つのツールが複数ページに分かれ、続きを含めて全件を返すことを確認。bridge の免除を外すと `transfer_pull` が失敗することを確認 |

Table: 課題ごとの反映と検証

検証は、Windows 11 の開発機での `go vet` (Windows、Linux、macOS 向け)、`gofmt`、`go test` と、CI (ubuntu-latest、windows-latest、macos-latest、`dns-lib`、`skills`、`skills-windows`) で行いました。Linux と macOS に固有の動作は CI だけで確認しており、実機では確認していません。

最終仕様と異なる実装、または最終仕様を補った実装は次のとおりです。第 3 ゲートで提示します。

- BL-023: 送信の優先順位を、保留リスト、優先キュー、window フレーム、データの順にしました。最終仕様は window フレームを優先キューより前に置いていましたが、受信中のストリームが window フレームを絶えず生み、優先キューの `open` が送られなくなりました (追加したテストで検出)。
- BL-023: 異常な相手への備えとして、制御フレームの保留が 4096 件に達したら、セッションを閉じるようにしました。最終仕様にない追加です。
- BL-024: 文書の反映先を、`reference.md` ではなく、ポート転送の詳細を書く `port-forward.md` にしました。
- BL-024: 相手の終了で失敗させるのは、ストリームが受け付けられなかった書き込みだけにしました。受け付け済みの書き込みまで失敗させると、remote DNS の要求と応答が間欠的に失敗しました (CI の Linux で検出)。
- BL-031: 値の切り詰めを、`reg_read` に加えて `reg_write` の応答 (保存した値) にも適用しました。
- BL-077: 2 つのライブラリー (`common.sh`) の SC2034 (読み込む側で使う変数) は、行ごとではなく、ファイル全体への無効化の指示 (理由付き) にしました。行ごとにすると 9 か所になります。無効化の指示は全体で 10 か所です。
