<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-04 11:31:02 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53UEPtP1wYgwi5Bc6WA
稼働 OS: Windows
上流文書: ../past/261203-remediation-phase2-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261204-remediation-phase3-discussion.md (検討用 Markdown)、261204-remediation-phase3-lightadr.md (簡易 ADR)、261204-remediation-phase3-design.md (最終仕様)、261204-remediation-phase3-backlog.md (残課題一覧)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261204 残課題対策 第 3 期 全体管理

ファイル名: `261204-remediation-phase3-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261204-remediation-phase3-discussion.md`) に、決定事項は簡易 ADR (`261204-remediation-phase3-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261204-remediation-phase3`

検討用 Markdown の版: 3

状態: 完了

## 作業 WBS と進捗管理

この案件の作業 WBS です。対策元は [261203-remediation-phase2-backlog.md](../past/261203-remediation-phase2-backlog.md) です。対策する課題の範囲は [Q-001](261204-remediation-phase3-discussion.md#q-001-今回の案件で対策する課題の範囲) の回答で確定するため、フェーズ 4 の項目は、最終仕様の「課題の順序」に従って課題ごとに具体化しました。各課題の完了時に、対策元の該当項目を対応済みに更新します。小項目 1 件ごとに、着手直前 (🔁️ への更新と `← **CURRENT**` の付け替え) と完了直後 (✅ への更新と親項目の状態の再判定) に更新します。

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求の調査 (`261203-remediation-phase2-backlog.md` の 76 件と現在のコードの照合、前案件の簡易 ADR、`AGENTS.md`、`agree-before-implement` スキルの読解。対策元の先頭メタ情報への継続案件の追記)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目の作成 ([Q-001](261204-remediation-phase3-discussion.md#q-001-今回の案件で対策する課題の範囲)〜[Q-017](261204-remediation-phase3-discussion.md#q-017-bl-073-鍵の登録の指定の形))
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (Q-001〜Q-017 が解決済み)
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR (`261204-remediation-phase3-lightadr.md`) への決定事項の反映、対策元 `261203-remediation-phase2-backlog.md` の対象課題の状態更新 (LADR-001〜016 に反映済み。対策元の 11 件に方針を反映済み)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート)
    - ✅ 2.1. 全論点に対する未解決事項および追加質問の確認 (Q-001〜Q-017 がすべて解決済み。未回答・未解決の Q はなし)
    - ✅ 2.2. 方針・前提条件の合意確定 (LADR-001〜016。検討用 Markdown の版 3 を合意版とする)
- ✅ 3. 最終仕様の作成と承認の受付
    - ✅ 3.1. `261204-remediation-phase3-design.md` の作成 (対策元の対象課題を対応中に更新し、最終仕様へのリンクを追記)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認 (LADR-001〜016 との一致、課題ごとと全体の受入条件、知見の反映計画を確認)
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. BL-025 取り消したリモート転送の後始末 (fix/bl-025-cancel-listen)
    - ✅ 4.2. BL-040 call の値のファイルと標準入力 (fix/bl-040-call-file-values)
    - ✅ 4.3. BL-029 と BL-030 fs_read の読み取り (fix/bl-029-030-fs-read)
    - ✅ 4.4. BL-032 起点がリンクの走査 (fix/bl-032-linked-roots)
    - ✅ 4.5. BL-033 search_grep の長い行 (fix/bl-033-grep-long-lines)
    - ✅ 4.6. BL-038 サービスの状態の取得 (fix/bl-038-svc-status)
    - ✅ 4.7. BL-022 シグナルによる終了と後始末 (fix/bl-022-signals)
    - ✅ 4.8. BL-021 sudo のコマンドの終了 (fix/bl-021-sudo-kill)
    - ✅ 4.9. BL-067 既定の拡張機能の適用の記録 (fix/bl-067-extension-record)
    - ✅ 4.10. BL-073 鍵の登録の指定の形 (fix/bl-073-authorize-keys)
    - ✅ 4.11. 受入条件への適合確認 (全作業の完了確認)
    - ✅ 4.12. 簡易 ADR (`lightadr.md`) の最終確認
    - ✅ 4.13. この案件の `261204-remediation-phase3-backlog.md` の再構築と整理 (未対処項目の転記、対策元の最終状態の確認)
    - ✅ 4.14. 検討文書と対策元の一覧のコミットとマージ (docs/remediation-phase3-records)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物、検証結果、残課題の提示
    - ✅ 5.2. 成果物の承認の受付

## 対象と参照資料

対象成果物: `cmd/remote-hands/main.go`、`internal/` の `proc`、`jobs`、`tools` (`system.go`、`admin*.go`、`files.go`、`search.go`、`tools.go`、`help/`)、`channel` (`listen.go`)、`bridge` (`transfer.go`)、`cli` (`args.go`)、`.agents/skills/remote-hands-code-server/scripts/**`、`.agents/skills/remote-hands-vscode-remote-ssh/` (`scripts/linux/authorize.sh`、`SKILL.md`)、`docs/ja/` と `docs/en/` の該当箇所。課題ごとの方針の確定後に、最終仕様で確定します

今回の対象範囲: BL-021、BL-022、BL-025、BL-029、BL-030、BL-032、BL-033、BL-038、BL-040、BL-067、BL-073 の 11 件 (LADR-001)

書き込み可能な検討文書: この文書、検討用 Markdown (`261204-remediation-phase3-discussion.md`)、簡易 ADR (`261204-remediation-phase3-lightadr.md`)。あわせて、対策元の `261203-remediation-phase2-backlog.md` と、この案件の `261204-remediation-phase3-backlog.md` は、段階に関わらず更新できます。

参照資料と版:

- [261203-remediation-phase2-backlog.md](../past/261203-remediation-phase2-backlog.md): 76 件 (前案件から転記した 75 件と BL-106)。容認した限界 5 件は課題ではないため対象外です。11 件を対応済み、65 件をこの案件の残課題一覧へ転記済み。前案件の記録とともに `docs/prompts/past/` へ移動済み。
- [261203-remediation-phase2-lightadr.md](../past/261203-remediation-phase2-lightadr.md): 前案件の進め方の決定 (LADR-002〜LADR-005)。
- `main` のコミット `92139b7` (PR #49 のマージ後)。
- `AGENTS.md`: 文字コード (UTF-8、BOM なし、LF)、ビルド出力、文書規約。日本語版を先に編集し、同じコミットで英語版へ反映します。

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [Q-001](261204-remediation-phase3-discussion.md#q-001-今回の案件で対策する課題の範囲) |
| 範囲・境界 | 確認済み | [Q-001](261204-remediation-phase3-discussion.md#q-001-今回の案件で対策する課題の範囲) (11 件)。互換性を維持しない変更は LADR-006 に従い、[Q-013](261204-remediation-phase3-discussion.md#q-013-bl-038-svc_control-の-status-の扱い)、[Q-015](261204-remediation-phase3-discussion.md#q-015-bl-040-標準入力から値を読む指定の追加)、[Q-016](261204-remediation-phase3-discussion.md#q-016-bl-067-既定の拡張機能の適用の記録)、[Q-017](261204-remediation-phase3-discussion.md#q-017-bl-073-鍵の登録の指定の形) で確定。PR の単位の例外は [Q-009](261204-remediation-phase3-discussion.md#q-009-bl-029-と-bl-030-の-pr-の分け方) で確定 |
| 入力・根拠 | 確認済み | 対策元の一覧は整理済み。76 件を現在のコード (`92139b7`) と照合し、完全に解決済みの項目はないことを確認 (読解による。再現は未確認)。「確認方法」が推定・読解の項目は、対策の前に再現を確かめる (対策元の再開手順) |
| 整合性・依存関係 | 確認済み | Q-003〜Q-017 の回答で、他の Q と LADR-006 との矛盾がないことを確認。Q-015 は推奨と異なる B で、Q-014 の検査を標準入力の値にも適用して整合させる。旧版の接続先との相互接続は、BL-025 の対策 (接続先の変更なし) で維持される |
| 実現性・例外 | 確認済み | 実機が要る課題は範囲外 (LADR-001)。異常時の動作は [Q-004](261204-remediation-phase3-discussion.md#q-004-bl-021-終了できない場合の結果)、[Q-005](261204-remediation-phase3-discussion.md#q-005-bl-022-sighup-を受けたときの動作)、[Q-008](261204-remediation-phase3-discussion.md#q-008-bl-030-拒否するファイルの種類)、[Q-011](261204-remediation-phase3-discussion.md#q-011-bl-033-長い行の扱い) で確定 |
| 受入条件・検証 | 確認済み | 検証の方法は LADR-002。BL-021 は再現の確認を先に行う ([Q-003](261204-remediation-phase3-discussion.md#q-003-bl-021-sudo-のコマンドを終了させる方法))。課題ごとの受入条件は最終仕様で定める |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261204-remediation-phase3-discussion.md#q-001-今回の案件で対策する課題の範囲) | 今回の案件で対策する課題の範囲 | 解決済み | なし | LADR-001 |
| [Q-002](261204-remediation-phase3-discussion.md#q-002-前案件の進め方の引き継ぎ) | 前案件の進め方の引き継ぎ | 解決済み | Q-001 | LADR-002、LADR-003、LADR-004、LADR-005 |
| [Q-003](261204-remediation-phase3-discussion.md#q-003-bl-021-sudo-のコマンドを終了させる方法) | BL-021 sudo のコマンドを終了させる方法 | 解決済み | Q-004 | LADR-007 |
| [Q-004](261204-remediation-phase3-discussion.md#q-004-bl-021-終了できない場合の結果) | BL-021 終了できない場合の結果 | 解決済み | Q-003 | LADR-007 |
| [Q-005](261204-remediation-phase3-discussion.md#q-005-bl-022-sighup-を受けたときの動作) | BL-022 SIGHUP を受けたときの動作 | 解決済み | なし | LADR-008 |
| [Q-006](261204-remediation-phase3-discussion.md#q-006-bl-025-取り消したリモート転送の後始末) | BL-025 取り消したリモート転送の後始末 | 解決済み | なし | LADR-009 |
| [Q-007](261204-remediation-phase3-discussion.md#q-007-bl-029-ファイルの終端の判定) | BL-029 ファイルの終端の判定 | 解決済み | Q-008、Q-009 | LADR-010 |
| [Q-008](261204-remediation-phase3-discussion.md#q-008-bl-030-拒否するファイルの種類) | BL-030 拒否するファイルの種類 | 解決済み | Q-007、Q-009 | LADR-010 |
| [Q-009](261204-remediation-phase3-discussion.md#q-009-bl-029-と-bl-030-の-pr-の分け方) | BL-029 と BL-030 の PR の分け方 | 解決済み | Q-002、Q-007、Q-008 | LADR-010 |
| [Q-010](261204-remediation-phase3-discussion.md#q-010-bl-032-起点がリンクの場合に返すパス) | BL-032 起点がリンクの場合に返すパス | 解決済み | なし | LADR-011 |
| [Q-011](261204-remediation-phase3-discussion.md#q-011-bl-033-長い行の扱い) | BL-033 長い行の扱い | 解決済み | なし | LADR-012 |
| [Q-012](261204-remediation-phase3-discussion.md#q-012-bl-038-読み取り専用でのサービスの状態の取得) | BL-038 読み取り専用でのサービスの状態の取得 | 解決済み | Q-013 | LADR-013 |
| [Q-013](261204-remediation-phase3-discussion.md#q-013-bl-038-svc_control-の-status-の扱い) | BL-038 svc_control の status の扱い | 解決済み | Q-012 | LADR-013 |
| [Q-014](261204-remediation-phase3-discussion.md#q-014-bl-040-utf-8-の検査の対象) | BL-040 UTF-8 の検査の対象 | 解決済み | Q-015 | LADR-014 |
| [Q-015](261204-remediation-phase3-discussion.md#q-015-bl-040-標準入力から値を読む指定の追加) | BL-040 標準入力から値を読む指定の追加 | 解決済み | Q-014 | LADR-014 |
| [Q-016](261204-remediation-phase3-discussion.md#q-016-bl-067-既定の拡張機能の適用の記録) | BL-067 既定の拡張機能の適用の記録 | 解決済み | なし | LADR-015 |
| [Q-017](261204-remediation-phase3-discussion.md#q-017-bl-073-鍵の登録の指定の形) | BL-073 鍵の登録の指定の形 | 解決済み | なし | LADR-016 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261204-remediation-phase3-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 3 (2026-12-04 07:59 JST の回答の記録後。Q-001〜Q-017 が解決済み)

最終仕様 (design.md) の合意版 (第 2 ゲート): 2026-12-04 08:04 JST 作成の版を承認 (2026-12-04 08:06 JST、Tetsuo Honda の対話セッションでの「承認」)

更新予定の成果物: 最終仕様の「課題の順序」の表のとおり (10 本の PR。BL-029 と BL-030 は 1 本)

成果物の合意版 (第 3 ゲート): PR #50〜#52、#54、#56〜#58、#61〜#63 のマージ後の `main` (記録は PR #64 のマージ コミット `9e6974c`) を、最終仕様との差異 (BL-021 の待ち時間を 4[s] としたこと、BL-021 の再現が root のコマンドの残留だけだったこと、BL-067 と BL-073 の修正前の失敗の確かめ方、BL-040 の着手の順序) を含めて承認 (2026-12-04 11:31 JST、Tetsuo Honda の対話セッションでの「承認」)

受入条件: 最終仕様の課題ごとの「受入条件」と「全体の受入条件」

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-04 07:10 | 案件の開始 | 全体管理文書と検討用 Markdown を作成し、対策元 `261203-remediation-phase2-backlog.md` の先頭メタ情報に継続案件を追記。76 件を現在のコードと照合し、Q-001 と Q-002 を提示 |
| 2026-12-04 07:42 | 回答の受領 | Q-001、Q-002 が解決済み (LADR-001〜005)。対策範囲は 11 件。対策元の 11 件を検討中に更新 |
| 2026-12-04 07:47 | 質問の追加 | LADR-005 に従い、11 件の課題ごとの方針の Q-003〜Q-016 を追加 (検討用 Markdown の版 2) |
| 2026-12-04 07:54 | 質問の再生成 | 回答の記録中に、ユーザーの対話での指示 (「すみませんが Q-003 以降の discussion ファイルを再生成してください。理想の最終系を優先し、互換性は維持しないことを優先して、より効率的な実装を目指す観点で」、続けて「今回に限り再生成で良い」) を受領。版 2 の Q-003〜Q-016 の回答 (すべて A) は採用せず、推奨の基準を LADR-006 に変えて、Q-003〜Q-017 を同じ番号から作り直した (検討用 Markdown の版 3)。過去の Q を新しい Q-ID で再質問する原則の、ユーザーが認めた今回限りの例外 |
| 2026-12-04 07:59 | 回答の受領と第 1 ゲートの通過 | Q-003〜Q-017 が解決済み (LADR-007〜016)。Q-015 は推奨と異なる B (`KEY=@-` を加える)。対策元の 11 件に方針を反映。未回答・未解決の Q がなく、第 1 ゲートを通過 (合意版は検討用 Markdown の版 3)。最終仕様の作成に着手 |
| 2026-12-04 08:04 | 最終仕様の作成 | `261204-remediation-phase3-design.md` を作成。作業 WBS のフェーズ 4 を課題ごとに具体化。対策元の 11 件を対応中に更新。第 2 ゲートの承認を依頼 |
| 2026-12-04 08:06 | 第 2 ゲートの通過 | 最終仕様の承認を受領。課題の作業 (BL-025 から) に着手 |
| 2026-12-04 08:17 | BL-025 の完了 | PR #50 をマージ (`430ee3e`)。対策元の BL-025 を対応済みに更新 |
| 2026-12-04 08:26 | BL-040 の完了 | PR #51 をマージ (`9c5b2d2`)。対策元の BL-040 を対応済みに更新 |
| 2026-12-04 08:40 | BL-029 と BL-030 の完了 | PR #52 をマージ (`016af43`)。一時的な PR #53 で修正前の失敗を確認して閉じた。対策元の BL-029 と BL-030 を対応済みに更新 |
| 2026-12-04 08:54 | BL-032 の完了 | PR #54 をマージ (`de093e6`)。一時的な PR #55 で修正前の失敗を確認して閉じた。範囲外の事象を、この案件の残課題一覧 (`261204-remediation-phase3-backlog.md`、新規作成) に BL-107 として記録。対策元の BL-032 を対応済みに更新 |
| 2026-12-04 09:06 | BL-033 の完了 | PR #56 をマージ (`d331261`)。対策元の BL-033 を対応済みに更新 |
| 2026-12-04 09:20 | BL-038 の完了 | PR #57 をマージ (`1f01a58`)。対策元の BL-038 を対応済みに更新 |
| 2026-12-04 09:33 | BL-022 の完了 | PR #58 をマージ (`ee92084`)。一時的な PR #59 で修正前の失敗を確認して閉じた。対策元の BL-022 を対応済みに更新 |
| 2026-12-04 10:23 | BL-021 の完了 | 一時的な PR #60 で再現を確認して閉じた。PR #61 をマージ (`d2ecd3f`)。待ち時間を最終仕様の 2[s] ではなく 4[s] とした (通常のコマンドの誤検出を避けるため。第 3 ゲートで提示)。PR #61 は push で CI が起動しない事象が 2 回あり、PR の閉じ直しで起動した。対策元の BL-021 を対応済みに更新 |
| 2026-12-04 10:44 | BL-067 の完了 | PR #62 をマージ (`5ac4c6e`)。テスト スクリプトの実行権限の不足で CI が失敗したため、同じコミットを修正。ubuntu-latest の `TestNegotiationRules` の間欠的な失敗 (変更と無関係) は失敗したジョブの再実行で成功し、残課題一覧に BL-108 として記録。BL-021 の未検証の範囲を BL-109 として記録。対策元の BL-067 を対応済みに更新 |
| 2026-12-04 10:56 | BL-073 の完了 | PR #63 をマージ (`27f9540`)。対策元の BL-073 を対応済みに更新。全 11 件の作業を完了 |
| 2026-12-04 10:57 | 受入条件の確認 | 10 本の PR (#50〜#52、#54、#56〜#58、#61〜#63) がマージ済みで、課題のブランチと一時的な PR (#53、#55、#59、#60) のブランチは削除済み (案件外の既存ブランチ `feature/rename-remote-hands` は対象外)。各課題の受入条件を満たすことを確認。変更した文書に残る「未検証」は、CI で確かめられない範囲 (パスワードが必要な sudo、`use_pty`、`left_running`、Windows の `install.ps1`) だけ |
| 2026-12-04 10:57 | 簡易 ADR の最終確認 | LADR-001〜016 が実装と一致することを確認。最終仕様との差異は、BL-021 の待ち時間 (2[s] ではなく 4[s]) |
| 2026-12-04 10:58 | 残課題一覧の整理 | `261204-remediation-phase3-backlog.md` を整理済みに再構築 (転記 65 件、作業中に判明した BL-107〜BL-109 の 3 件、容認した限界 4 件)。対策元の一覧の 65 件を「次フェーズへ転記」に更新。対策元の全項目が対応済みまたは転記済みとなったため、前案件 261203-remediation-phase2 の記録 5 件を `docs/prompts/past/` へ移動し、相互のリンクを更新 (`past/` の前々案件の記録の、移動で壊れたリンクも修正) |
| 2026-12-04 11:07 | 記録のマージ | PR #64 をマージ (`9e6974c`)。第 3 ゲートのため、成果物、検証結果、残課題を提示 |
| 2026-12-04 11:31 | 第 3 ゲートの通過 | 最終仕様との差異を含めて、成果物の承認を受領。作業 WBS がすべて完了し、この案件の合意フローを完了。残課題 68 件は `261204-remediation-phase3-backlog.md` に残るため、この案件の記録は `current/` に置いたまま |

## 反映と検証の記録

課題ごとの反映先と検証の結果です。課題の詳細な対処は、対策元の一覧 ([261203-remediation-phase2-backlog.md](../past/261203-remediation-phase2-backlog.md)) の各項目の「継続作業での経緯と対処」に記録しています。

Table: 課題ごとの反映と検証

| 課題 | PR とマージ コミット | 検証 |
| --- | --- | --- |
| BL-025 | #50 `430ee3e` | `TestCancelledListen` が修正前に失敗することを確認 (Windows)。CI の全ジョブが成功 |
| BL-040 | #51 `9c5b2d2` | UTF-8 の検査を無効にした実装で `TestBuildArgsRefusesInvalidUTF8` が失敗することを確認 (Windows)。CI の全ジョブが成功 |
| BL-029、BL-030 | #52 `016af43` | 修正前の実装で追加した 4 件のテストが失敗することを、一時的な PR #53 の ubuntu-latest で確認 (32[MiB] の行で 129[MiB] を確保、名前付きパイプで戻らない、`/proc` が空)。CI の全ジョブが成功 |
| BL-032 | #54 `de093e6` | 修正前の実装で、ジャンクション (Windows) とシンボリック リンク (一時的な PR #55 の ubuntu-latest、macos-latest) の起点で 4 つのツールが 0 件になり失敗することを確認。CI の全ジョブが成功 |
| BL-033 | #56 `d331261` | `TestGrepLongLine` が修正前に失敗することを確認 (Windows)。CI の全ジョブが成功 |
| BL-038 | #57 `1f01a58` | `TestSvcStatus` と `TestToolSelection` が修正前に失敗することを確認 (Windows)。CI の全ジョブが成功 |
| BL-022 | #58 `ee92084` | 修正前の実装で、`SIGHUP` と `SIGPIPE` のテスト (ubuntu-latest、macos-latest) と `StopAll` のテスト (ubuntu-latest、約 6[s]) が失敗することを一時的な PR #59 で確認。CI の全ジョブが成功 |
| BL-021 | #61 `d2ecd3f` | 一時的な PR #60 で、修正前に root のコマンドが残ることを ubuntu-latest と macos-latest で確認。修正後に 3 件のテストが両方で成功。CI の全ジョブが成功 |
| BL-067 | #62 `5ac4c6e` | 以前の印の処理で `tests/extensions.test.sh` が 6 件失敗することを確認 (手元の bash)。CI の Oracle Linux 8 と 10 のコンテナーで成功。CI の全ジョブが成功 (ubuntu-latest は再実行) |
| BL-073 | #63 `27f9540` | 書き換えたテストが CI の Oracle Linux 8 と 10 で成功 (以前の `authorize.sh` は `add` の形を受け付けないため、修正前は失敗する)。CI の全ジョブが成功 |

検証は、Windows 11 の開発機での `go vet` (Windows、Linux、macOS 向け)、`gofmt`、`go test`、スキルのシェルのテストと、CI (ubuntu-latest、windows-latest、macos-latest、`dns-lib`、`skills`、`skills-windows`) で行いました。Linux と macOS に固有の動作は CI だけで確認しており、実機では確認していません。修正前の実装での失敗を CI で確かめる場合は、テストだけを `main` に載せた一時的な draft PR (#53、#55、#59、#60) を使い、確認後に閉じてブランチを削除しました。

最終仕様と異なる実装、または最終仕様を補った実装は次のとおりです。第 3 ゲートで提示します。

- BL-021: 終了の処理の後に待つ時間を、最終仕様の 2[s] ではなく 4[s] (`waitDelay` の 2 倍) にしました。子孫が出力を握っている通常のコマンドも `waitDelay` (2[s]) の後に終わるため、2[s] では誤って `left_running` を返します。
- BL-021: 再現の確認では、呼び出しが戻らない事象は再現せず、root のコマンドが残る事象だけが再現しました。再現した事象に対して、最終仕様の対策を行いました。
- BL-032: `transfer_pull` と `transfer_push` の `remote_path` (接続先側) がリンクの場合は、明示的なエラーになり、対象外のまま残課題 (BL-107) にしました。
- BL-067 と BL-073: 修正前の失敗は、BL-067 は手元の bash で以前の処理を再現して確かめ、BL-073 はテストの形 (`add`) が以前のスクリプトで受け付けられないことで確かめました (CI の一時的な PR は使っていません)。
- BL-022: `StopAll` のテストは、`setsid` のある Linux だけで実行します。
- 進め方: BL-040 の変更の一部を、作業 WBS で BL-025 を完了にする前に、作業ツリーで書き始めました (コミットは BL-025 のマージの後)。
