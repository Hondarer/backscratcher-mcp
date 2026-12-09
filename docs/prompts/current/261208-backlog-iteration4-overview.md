<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-10 08:17 JST
最終更新エージェント: claude code (back-main-wsl、session_01KJc53QAim6qMCffmtcktoD。前の更新は back-wsl、session_01KJc53TTm23iHoEaZWZ8FUL。フェーズ 1 の調査、質問の作成、回答の検証、最終仕様の作成は副エージェント Fable 5.2。作業の実施は claude code と kiro-cli)
稼働 OS: Linux (WSL)
上流文書: ../past/261208-backlog-iteration3-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261208-backlog-iteration4-discussion.md (検討用 Markdown)、261208-backlog-iteration4-lightadr.md (簡易 ADR)、261208-backlog-iteration4-design.md (最終仕様)、261208-backlog-iteration4-backlog.md (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261208 残課題対策 4 全体管理

ファイル名: `261208-backlog-iteration4-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261208-backlog-iteration4-discussion.md`) に、決定事項は簡易 ADR (`261208-backlog-iteration4-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261208-backlog-iteration4`

検討用 Markdown の版: 1

状態: 合意フローは完了 (第 3 ゲートで成果物を承認)。残課題は `261208-backlog-iteration4-backlog.md` の BL-152〜BL-163

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔄 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

作業 WBS の 4 は、最終仕様の 1.4 の順序のとおりです。第 2 ゲートで承認されなかった章の項目は、実施しません。括弧の中の数字は、最終仕様の節です。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元 `261208-backlog-iteration3-backlog.md` の 14 件の現状の確認 (`main` の `cce23f3` のコードと文書、CI の実行 48020896142 のログ) と分類 (群 P、R、S、T、U、V)。対策元のメタ情報 (下流文書) を更新
    - ✅ 1.2. 論点の抽出と確認項目 (Q-001〜Q-016) の作成 (版 1)。簡易 ADR (LADR-001) と、この案件の残課題一覧 (調査で見つけた BL-150、BL-151) の作成
    - ✅ 1.3. Q-001〜Q-016 の回答の受付と記録 (2026-12-08 19:41 JST、Tetsuo Honda。検討用 Markdown への保存)
    - ✅ 1.4. 回答に基づく前提・制約の検証 (各 Q の Assessment)、簡易 ADR への決定事項の反映 (LADR-001〜LADR-008)、対策元 `backlog.md` の 14 件の状態の更新 (検討中)。追加の Q はなし
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手。未解決の Q と懸念がなくなった時点で通過とし、ユーザーへの承認の確認は行わない)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認 (Q-001〜Q-016 がすべて解決済み)
    - ✅ 2.2. 方針・前提条件の合意確定 (簡易 ADR の各決定と、解決済みの Q の回答またはユーザーの明示的な指示との一致の確認)
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261208-backlog-iteration4-design.md` の作成 (群ごとの章、PR ごとの仕様、担当、受入条件、知見の反映先)。対策元 `backlog.md` の 14 件を「対応中」に更新。この案件の残課題一覧に BL-152、BL-153 を追加
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認 (Q の回答と簡易 ADR の決定との照合、`go test ./internal/doclinks`、`make check-encoding`)
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート。承認は、最終仕様の第 2 章から第 7 章の章 (群) ごとに受け付ける)。全章を承認
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 検討文書の PR の作成とマージ (この案件の文書と、対策元 `backlog.md` の更新)。#196
    - ✅ 4.2. REL-01: リリース (PR #185 まで。最終仕様の 1.5)。担当: claude code。`v20261208.1.0`
    - ✅ 4.3. PR-01: BL-124、BL-150: `sudo` ジョブの `use_pty` の無効の実行と、接続の終了時のテスト (2.2)。担当: kiro-cli (`claude-opus-5.5`)。#199
    - ✅ 4.4. PR-02: BL-119、BL-144: スキルのテストの Oracle Linux 9 と arm64 (2.3)。担当: kiro-cli (`auto`)。#203
    - ✅ 4.5. PR-03: BL-144: SSH 経由の接続と配置を、CI の amd64 と arm64 で動かす (2.4)。担当: kiro-cli (`claude-opus-5.5`)。#209
    - ✅ 4.6. PR-04: BL-123: `probe.sh` のオプションの値 (2.5)。担当: kiro-cli (`auto`)。#212
    - ✅ 4.7. PR-05: BL-145、BL-123: CI の Windows Server への SSH 経由の接続 (2.6)。担当: kiro-cli (`claude-opus-5.5`)。#213 (Windows PowerShell 5.1 は Q-017、Q-018 により `\"` と書く既存の規則で確認)
    - ✅ 4.8. PR-06: BL-146: kind での `kubectl` の接続 (2.7)。担当: kiro-cli (`auto`)。#214
    - ✅ 4.9. PR-07: BL-119: VS Code スキルの手順の全体 (2.8)。担当: claude code。#215
    - ✅ 4.10. PR-08: BL-111、BL-151: 遅い SSH の経路での計測。最初に、帯域を絞る中継の実現性を確かめる (2.9)。担当: claude code。#205 (BL-111 は基準 2 を満たさず次フェーズへ転記)
    - ✅ 4.11. PR-09: BL-144、BL-145、BL-146: 閉じる項目の文書の整理 (3.2)。担当: kiro-cli (`auto`)。#217
    - ✅ 4.12. PR-10: BL-048: `net_exchange` と `net_check` の TLS の引数 (4.2)。担当: kiro-cli (`auto`)。#197
    - ✅ 4.13. PR-11: BL-048: `net_request_http` の `connect_to` (4.3)。担当: kiro-cli (`auto`)。#202
    - ✅ 4.14. PR-12: BL-049: 接続別の情報 (5.2)。担当: kiro-cli (`claude-opus-5.5`)。#201、#206
    - ✅ 4.15. PR-13: BL-050: `dns_status` と操作ログ (5.3)。担当: kiro-cli (`auto`)。#208
    - ✅ 4.16. PR-14: BL-113: ポート転送の拒否の規則 (5.4)。担当: kiro-cli (`auto`)。#204
    - ✅ 4.17. PR-15: BL-051: remote-dns のフォールバック (6.2)。担当: kiro-cli (`claude-opus-5.5`)。#210
    - ✅ 4.18. PR-16: BL-045: `transfer_push` の再開 (7.3)。担当: kiro-cli (`claude-opus-5.5`)。#200
    - ✅ 4.19. PR-17: BL-045: `transfer_pull` の再開 (7.4)。担当: kiro-cli (`claude-opus-5.5`)。#207
    - ✅ 4.20. PR-18: BL-123、BL-145: `test-bed` での確認 (W-13、W-15、W-17) と文書への反映 (3.3)。担当: claude code。#216。W-17 (b) は合格、W-17 (a) は制限へ、W-13 と W-15 は前提がなく未実施 (BL-162、BL-163)
    - ✅ 4.21. PR-19: BL-119、BL-146、BL-147: ユーザーの確認 (M-01〜M-20) の準備、ユーザーへの通知、結果の記録と文書への反映 (3.4)。担当: ユーザー、claude code。M-01〜M-20 の結果がそろった (M-13 は 2026-12-10 06:29 に合格)。文書への反映は #218。結果は検証の記録 `261208-backlog-iteration4-validation.md`
    - ✅ 4.22. REL-02: リリース (この案件の変更。1.5)。担当: claude code。`v20261210.0.0`
    - ✅ 4.23. 正本ドキュメントおよびコード コメントへの永続的知見の反映の確認 (最終仕様の第 8 章。各 PR に含める)。第 8 章の 12 件すべてが反映先 (日英の文書、ヘルプ、コード コメント) にあることを確認
    - ✅ 4.24. 受入条件への適合確認 (全作業の完了確認) と機械的検証 (`go test ./internal/doclinks`、`make check-encoding`、CI)。各 PR は受入条件の確認と CI の全ジョブの成功の後にマージ済み。`main` (`1318e0f`) の CI が成功。`go test ./internal/doclinks` と `make check-encoding` が成功
    - ✅ 4.25. 簡易 ADR の最終確認 (各決定が案件終了時点の決定を示し、経緯が時系列にそろっていることの確認)。実施中に解決した Q-017、Q-018 と、実施中のユーザーの指示 3 件を LADR-008 に反映
    - ✅ 4.26. 残課題一覧 (`261208-backlog-iteration4-backlog.md`) の再構築と整理、対策元 `backlog.md` の最終状態の確定 (未対処の項目の転記を含む)。この案件の残課題一覧から、案件の中で解消した BL-150 (#199) と BL-151 (#205) を除き、12 件 (BL-152〜BL-163) にした。対策元の 14 件の最終状態を確定 (対応済み 13 件のうち 5 件は残りを BL-161〜BL-163 へ転記、BL-111 は次フェーズへ転記で BL-155)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示 (2026-12-10 07:55)
    - ✅ 5.2. 成果物の承認の受付。2026-12-10 ユーザーの承認「承認。」
    - ✅ 5.3. すべての項目が解決済み、クローズ、次フェーズへ転記のいずれかになった対策元 (`261208-backlog-iteration3`) の記録の `past/` への移動。対策元の 14 件がすべて対応済みまたは次フェーズへ転記になったため、`261208-backlog-iteration3-*.md` の 5 件を `past/` へ移動し、移動で切れたリンクの参照先を直した (`go test ./internal/doclinks` が成功)

## 対象と参照資料

対象成果物: 最終仕様の各節の「変えるファイル」のとおり (製品のコード、テスト、CI、スキルのスクリプト、日英の文書)。第 2 ゲートで承認された章の範囲に限る

今回の対象範囲: 6 群のすべて (LADR-002)。[261208-backlog-iteration3-backlog.md](../past/261208-backlog-iteration3-backlog.md) の 14 件 (BL-045、BL-048、BL-049、BL-050、BL-051、BL-113、BL-111、BL-124、BL-119、BL-123、BL-144、BL-145、BL-146、BL-147) と、この案件の調査で見つけた BL-150、BL-151 です。BL-045 と BL-048 のうち、実施しない範囲は、この案件の残課題一覧の BL-152、BL-153 にあります。

書き込み可能な検討文書: この文書、検討用 Markdown、簡易 ADR、残課題一覧。対策元の `261208-backlog-iteration3-backlog.md` は、継続作業の状況を随時更新できます。

参照資料と版:

- `261208-backlog-iteration3-backlog.md` (整理済み、14 件)
- リポジトリ `main` (案件の開始の時点は `cce23f3`)。最新のリリースは `v20261208.0.0` (PR #175 まで)。開いている PR と Issue はなし
- `AGENTS.md` の文書規約 (UTF-8 / LF、文書は最終仕様だけを書く、検証済みの範囲は「検証済」「未検証」、日本語版を先に編集して英語版へ同時に反映)、`docs/ja/development.md`
- agree-before-implement スキル (`/home/user/c-modernization-kit/app/general/.agents/skills/agree-before-implement`)
- 前の案件の記録: `261208-backlog-iteration3-*.md` (`docs/prompts/current/`)、`261207-multi-agent-iteration2-*.md` (`docs/prompts/past/`)
- 実行環境: WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2、amd64、Oracle Linux 8.10)。Go はモジュール キャッシュの go1.27.3、podman 4.9.4 (rootless)。`tc` と `pv` はなし。`python3`、`nc` はあり
- CI の実行環境 (`main` の実行 48020896142): `test` は `ubuntu-latest`、`ubuntu-24.04-arm`、`windows-latest`、`macos-latest`、`macos-26-intel`。`sudo` は `ubuntu-latest` (sudo-rs 0.2.13) と `ubuntu-24.04` (Sudo version 1.9.15p5)。`skills` は `ubuntu-latest`、`skills-windows` は `windows-latest`。`dns-lib` は amd64 と arm64
- Windows 側のセッション: back-win (非昇格の Windows 11、Windows PowerShell 5.1 と PowerShell 7.7.0)
- Hyper-V の仮想マシン `test-bed`: この案件では、いつ使ってもよい (Q-015 の回答。LADR-001)。WSL の `~/.ssh/config` の `Host test-bed` で接続する
- 委譲先: kiro-cli 3.9.0 (WSL。モデルは `auto` と `claude-opus-5.5`)
- macOS の実機: なし

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 解決済み | 対策元の残課題の次の対策。6 群のすべてを対象にする (Q-001。LADR-002) |
| 範囲・境界 | 解決済み | 課題の中の範囲は Q-004 (A、B、C)、Q-010 (A、B)、Q-012 (表のとおり)。実施しない範囲は BL-152、BL-153。リリースは 2 回 (Q-003。LADR-003) |
| 入力・根拠 | 解決済み | 14 件の現状は `main` (`cce23f3`) と CI のログで確認済み (各 Q の Context と Assessment)。確認できなかった点は、最初の実行で確かめる扱いで合意 (Q-012、Q-013) |
| 整合性・依存関係 | 解決済み | 進め方は前の案件を引き継ぎ、委譲先は kiro-cli と claude code (Q-002。LADR-001)。既存の引数、出力、規則との整合は Q-005〜Q-009、Q-011 で決定。イベントの規則の文言を変える (Q-006) |
| 実現性・例外 | 解決済み | ランナーでの実現性と、帯域を絞る中継の実現性は、最初の実行で確かめ、できない場合は Q を追加する (最終仕様の 10.2)。`test-bed` は了承済み (Q-015)。ユーザーの確認は、必要な時点で通知する (Q-016) |
| 受入条件・検証 | 解決済み | PR ごとの受入条件は、最終仕様の各節。第 2 ゲートで確定 |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261208-backlog-iteration4-discussion.md#q-001-今回の対象とする課題群) | 今回の対象とする課題群 | 解決済み | Q-002〜Q-016 | LADR-002 |
| [Q-002](261208-backlog-iteration4-discussion.md#q-002-前の案件の進め方の引き継ぎ) | 前の案件の進め方の引き継ぎ | 解決済み | Q-001、Q-015 | LADR-001 |
| [Q-003](261208-backlog-iteration4-discussion.md#q-003-未リリースの互換性のない変更のリリースの時期) | 未リリースの互換性のない変更のリリースの時期 | 解決済み | Q-001 | LADR-003 |
| [Q-004](261208-backlog-iteration4-discussion.md#q-004-bl-048-で実施する範囲) | BL-048 で実施する範囲 (群 P) | 解決済み | Q-001、Q-005 | LADR-004 |
| [Q-005](261208-backlog-iteration4-discussion.md#q-005-bl-048-の-connect_to-の形) | BL-048 の connect_to の形 (群 P) | 解決済み | Q-004 | LADR-004 |
| [Q-006](261208-backlog-iteration4-discussion.md#q-006-bl-049-の接続別の情報の形) | BL-049 の接続別の情報の形 (群 R) | 解決済み | Q-001、Q-007 | LADR-005 |
| [Q-007](261208-backlog-iteration4-discussion.md#q-007-bl-050-の診断手段の範囲) | BL-050 の診断手段の範囲 (群 R) | 解決済み | Q-001、Q-006、Q-009 | LADR-005 |
| [Q-008](261208-backlog-iteration4-discussion.md#q-008-bl-113-の拒否の規則の扱い) | BL-113 の拒否の規則の扱い (群 R) | 解決済み | Q-001 | LADR-005 |
| [Q-009](261208-backlog-iteration4-discussion.md#q-009-bl-051-のフォールバックの形) | BL-051 のフォールバックの形 (群 S) | 解決済み | Q-001、Q-007 | LADR-006 |
| [Q-010](261208-backlog-iteration4-discussion.md#q-010-bl-045-で実施する範囲) | BL-045 で実施する範囲 (群 T) | 解決済み | Q-001、Q-011 | LADR-007 |
| [Q-011](261208-backlog-iteration4-discussion.md#q-011-bl-045-の再開の動作) | BL-045 の再開の動作 (群 T) | 解決済み | Q-010 | LADR-007 |
| [Q-012](261208-backlog-iteration4-discussion.md#q-012-検証の項目の分類) | 検証の項目の分類 (群 U、V) | 解決済み | Q-001、Q-013〜Q-016 | LADR-008 |
| [Q-013](261208-backlog-iteration4-discussion.md#q-013-bl-111-の計測の条件と合格の基準) | BL-111 の計測の条件と合格の基準 (群 U) | 解決済み | Q-012 | LADR-008 |
| [Q-014](261208-backlog-iteration4-discussion.md#q-014-bl-124-の接続の終了時の扱い) | BL-124 の接続の終了時の扱い (群 U) | 解決済み | Q-012 | LADR-008 |
| [Q-015](261208-backlog-iteration4-discussion.md#q-015-test-bed-の利用) | test-bed の利用 (群 V) | 解決済み | Q-002、Q-012 | LADR-001、LADR-008 |
| [Q-016](261208-backlog-iteration4-discussion.md#q-016-ユーザーの操作が要る検証の扱い) | ユーザーの操作が要る検証の扱い (群 V) | 解決済み | Q-012、Q-015 | LADR-008 |
| [Q-017](261208-backlog-iteration4-discussion.md#q-017-windows-powershell-51-が既定のシェルの接続先でのオプションの値の二重引用符) | Windows PowerShell 5.1 が既定のシェルの接続先での、オプションの値の二重引用符 (PR-05) | 解決済み | Q-012、Q-018 | LADR-008 |
| [Q-018](261208-backlog-iteration4-discussion.md#q-018-シェルに依存しない起動オプションの渡し方の追加) | シェルに依存しない起動オプションの渡し方の追加 | 解決済み | Q-017 | LADR-008 (BL-154) |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261208-backlog-iteration4-design.md` (作成済み。第 2 ゲートで全章を承認)

検討用 Markdown の合意版 (第 1 ゲート): 1 (Q-001〜Q-016 がすべて解決済み。2026-12-08 19:41 の回答で通過。ユーザーへの承認の確認は行わない)

最終仕様 (design.md) の合意版 (第 2 ゲート): 2026-12-08 19:57 に全章を承認。承認は、章 (群) ごとに受け付ける。章ごとの状態は次のとおり

| 章 | 群 | 状態 |
| --- | --- | --- |
| 2 | 群 U (この環境で実施する検証) | 承認 |
| 3 | 群 V (実施できない検証の扱い) | 承認 |
| 4 | 群 P (BL-048) | 承認 |
| 5 | 群 R (BL-049、BL-050、BL-113) | 承認 |
| 6 | 群 S (BL-051) | 承認 |
| 7 | 群 T (BL-045) | 承認 |

第 1 章 (共通の進め方。リリースを含む)、第 8 章、第 9 章は、最初に承認された章とあわせて有効になる。

更新予定の成果物: 最終仕様の各節の「変えるファイル」のとおり

受入条件: 最終仕様の各節の「受入条件」のとおり

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-08 18:43 | 案件の開始 | ユーザーの依頼 (back-wsl の claude code を通じた伝達): 次の対策の案件の計画を Fable で立てる。時間がかかってよい。フェーズ 1 (情報収集と質問) を副エージェント Fable 5.2 が実施。全体管理文書、検討用 Markdown、簡易 ADR (LADR-001)、残課題一覧を作成。対策元の 14 件を `main` (`cce23f3`) と CI のログで確かめ直し、群 P、R、S、T、U、V に分類。Q-001〜Q-016 を提示。対策元のメタ情報 (下流文書) を更新。対策元の各項目の状態は、Q-001 の回答で対象が決まるまで変えない (依頼元の指示)。作業 WBS の 1.1 と 1.2 は、副エージェントが続けて実施し、この文書の作成の時点でまとめて記録した |
| 2026-12-08 18:44 | 委譲先の変更 | ユーザーの指示「これからの委譲先はkiro-cliと自身にしましょう」。LADR-001 の委譲の規則と、Q-002 の Context を書き換えた (grok と agy は使わない) |
| 2026-12-08 19:41 | Q-001〜Q-016 の回答 | ユーザーが検討用 Markdown に回答を保存 (back-wsl の claude code からも伝達)。すべて推奨の選択肢。推奨のない Q-015 は A (補足「いつ利用してもよい。」)、Q-016 は A (補足「実施が必要な際は、ユーザーに通知してください。」) |
| 2026-12-08 19:54 | 回答の検証、第 1 ゲートの通過、最終仕様の作成 | 副エージェント Fable 5.2 が、各 Q の Assessment を記録して解決済みに変更。追加の Q はなし。簡易 ADR に LADR-002〜LADR-008 を追加し、LADR-001 を更新。未解決の Q と懸念がなくなったため、第 1 ゲートを通過 (検討用 Markdown の合意版は 1)。対策元の 14 件を「検討中」、続けて最終仕様の作成の時点で「対応中」に更新。最終仕様 `261208-backlog-iteration4-design.md` を作成 (PR は 19 個、リリースは 2 回)。この案件の残課題一覧に BL-152、BL-153 を追加。作業 WBS の 4 を PR ごとに展開。第 2 ゲートの承認待ち |
| 2026-12-08 19:57 | 第 2 ゲートの通過 | ユーザーの承認「すべての章を承認します。」(第 2 章〜第 7 章)。実施に着手 |
| 2026-12-08 20:07 | 4.1 と REL-01 | 案件の記録の PR #196 をマージ。リリース `v20261208.1.0` を公開し、`SHA256SUMS` と `gh attestation verify` で確かめた。互換性のない変更 (`exclude_dirs`) をリリース ノートの先頭に書いた |
| 2026-12-08 20:25 | PR-10 と計画外の修正 | #197 (PR-10) をマージ。レビューで、`https://` の宛先の `net_check` が TLS の引数を拒否する不具合を直した。macOS の CI の `TestEndReason` の失敗から、`Signal` の記録の競合を見つけ、#198 (計画外) で直してマージ。この修正は REL-01 に含まれない |
| 2026-12-08 20:38 | PR-01 | #199 をマージ。パスワードの要る `sudo` のジョブが、接続の終了から 50 ミリ秒以内に終わることを、sudo-rs 0.2.13 と Sudo 1.9.15p5、`use_pty` の有無の 4 通りで確かめた |
| 2026-12-08 20:56 | PR-16 と PR-12 | #200 (PR-16) と #201 (PR-12) をマージ。PR-16 は `macos-26-intel` の失敗から、転送のエラーが `ErrConnectionClosed` を包まない問題を見つけ、`callError` で直した。podman の Oracle Linux 10 で、256 MiB の push の途中で ssh を切り、続きから完了して SHA-256 が一致した |
| 2026-12-08 21:14 | PR-14 | #204 をマージ |
| 2026-12-08 21:21 | 計画外のテストの修正 | #201 の後に時々落ちるようになった 2 つのテストを、#206 で直してマージ |
| 2026-12-08 21:37 | PR-11、PR-02、PR-08、PR-17、PR-13 | #202、#203、#205、#207、#208 をマージ。PR-08 は基準 2 (送信の割合 20% 以上) を満たさず、測った値は 6.5%。最終仕様のとおり、該当の行を「未検証」にし、BL-111 を次フェーズへ転記する。PR-17 は podman で 64 MiB の時点で ssh を切り、続きから完了した |
| 2026-12-08 21:39 | PR-03 と PR-15 の委譲 | kiro-cli (`claude-opus-5.5`) に依頼。どちらも 21:56 ごろ完了 |
| 2026-12-09 05:30 | ユーザーの確認の開始 | ユーザーの VS Code のコミットを受け取り、podman の Oracle Linux 9 のコンテナーに VS Code スキルの手順で接続先を用意した。結果は検証の記録の「PR-19 ユーザーの確認」 |
| 2026-12-09 06:38 | M-06 の開始 | ユーザーが m-iso の VS Code のウィンドウを閉じた。09:48 に確かめる |
| 2026-12-09 06:12 ごろ | ユーザーの指示 | M-03 の再起動の部分は「vscodeを全部閉じるのはかなり後になるので、backlogでもいいです」 |
| 2026-12-09 06:27 ごろ | ユーザーの指示 | 「M-07, 19 は未検証のまま残して。時間があるときに取り組む」 |
| 2026-12-09 07:21 ごろ | test-bed の起動 | ユーザーの許可「test-bed の仮想マシンはあなたたちが起動してよい」。claude code が `Start-VM` で起動し、M-12 を実施。終了の後、NRPT 規則が残らないことを確かめた。仮想マシンは起動したまま |
| 2026-12-09 07:35 | ユーザーの側の片付け | claude code が、ユーザーの側で片付けが要るもの (ssh の設定、鍵、VS Code の設定、各サービスのサインインの許可) を示した。ユーザーの許可で鍵などの 6 ファイルを削除。ユーザーが `~/.ssh/config` の 2 つの Host ブロックと VS Code の設定 (`remote.SSH.path`、`update.mode`、`remote.SSH.remotePlatform`) を削除し、claude code が残っていないことを確かめた。GitHub の許可は M-13 まで残す |
| 2026-12-09 07:40 | PR-03 と PR-15 の PR | #209 (レビューで remote-dns の行を Linux の表へ移した) と #210 を作成。CI 待ち |
| 2026-12-09 07:50 | 全体管理文書の更新 | ユーザーの指摘「overview が更新されていないように見える」。第 2 ゲートの後の進捗を、この文書に反映していなかった。作業 WBS、経緯、反映と検証の記録を追記 |
| 2026-12-09 07:50 | PR-15 のマージと PR-03 の修正 | #210 を、レビューと CI の全ジョブの成功の後にマージ。#209 は `skills (ubuntu-latest)` の shellcheck (SC2016、`ssh-e2e.test.sh` の 131 行目) で失敗したため、claude code が抑止の注記を足して push |
| 2026-12-09 07:52 | 対策元の残課題一覧の更新 | ユーザーの指摘を受けて、遅れていた対策元 `261208-backlog-iteration3-backlog.md` の状態を更新。BL-045、BL-048、BL-049、BL-050、BL-051、BL-113、BL-124 を「対応済み」、BL-111 を「次フェーズへ転記」とし、BL-119、BL-144、BL-146、BL-147 に途中の経過を追記 |
| 2026-12-09 07:55 | スキルの振り返り | ユーザーの依頼で、作業実施中に記録を更新しなかった事例の振り返りと、agree-before-implement スキルの改善の候補 5 件を、c-modernization-kit の `app/general/docs/prompts/current/261209-agree-before-implement-progress-retro-backlog.md` に記録 (未コミット、ユーザーが精査) |
| 2026-12-09 07:59 | PR-03 の版の照合 | #209 の CI の全ジョブが成功。`skills` ジョブのログでは、コンテナーは両方のランナーで Oracle Linux Server 10.3 (openssh-server 9.9p1)、手元の ssh は `ubuntu-24.04-arm` が OpenSSH 9.6p1、`ubuntu-latest` が OpenSSH 10.2p1。文書の arm64 の行が「Oracle Linux 10.2」と書いていたため、10.3 に直して push。remote-dns の行の検査 (`getent ahosts`、`dns_status`) は両方のランナーで ok |
| 2026-12-09 08:08 | PR-03 のマージと PR-04 の委譲 | 再実行の CI の全ジョブが成功し、#209 をマージ。PR-04 を kiro-cli (`auto`) に依頼 |
| 2026-12-09 08:12 | PR-04 の PR | kiro-cli が 08:11 に完了。claude code がレビューし (指摘なし。値は変わらずに届き、`probe.sh` の引用の修正は不要)、#212 を作成 |
| 2026-12-09 08:22 | PR-04 のマージと PR-05 の委譲 | #212 の CI の全ジョブが成功。両方のランナーのログで、新しい確認が ok、コンテナーが Oracle Linux Server 10.3 であることを確かめてマージ。08:23 に PR-05 を kiro-cli (`claude-opus-5.5`) に依頼。Windows の CI はローカルで動かせないため、push と CI の結果による修正は claude code が行う |
| 2026-12-09 08:40 | PR-05 の下書きの PR | kiro-cli が 08:40 に完了。文書の Windows と OpenSSH の版は `<FROM-CI-LOG>` の仮の値。claude code が ci.yml をレビューし、#213 を下書きで作成して CI を実行。`client-proxy.md` の行は、ジョブがプロキシを使わないため「未検証」のまま (最終仕様の 2.6 節の 4 のとおり) |
| 2026-12-09 08:47 | PR-05 の 1 回目の CI | `windows-latest` は Windows Server 2025 Datacenter 10.0.26100.33828、sshd は OpenSSH_for_Windows_9.5p2、手元の ssh は Git for Windows の OpenSSH_10.6p1。cmd は全項目が合格。Windows PowerShell 5.1 では、`--allow-path` の値の `"q"` が `q` で届いた (最終仕様の 2.5 節の受入条件の停止条件)。PowerShell 7 と bash は、前のシェルの失敗で残ったバイナリのため `deploy.sh` が `up to date` になり、確認できなかった。claude code がテストを直し (失敗したシェルの残したバイナリを消す)、再実行。結果がそろった後に、ユーザーに扱いを確認する |
| 2026-12-09 08:55 | PR-05 の 2 回目の CI と Q-017 | cmd、PowerShell 7.6.10、Git for Windows の bash 5.3.15 は全項目が合格。Windows PowerShell 5.1.26100 だけ、値の `"` が抜けて届く。最終仕様の 2.5 節の停止条件のため、作業を止め、検討用 Markdown に Q-017 を追加してユーザーに確認 |
| 2026-12-09 09:48 | M-06 | m-iso の VS Code のウィンドウを閉じた 06:38 から 3 時間 10 分の後、このスキルの VS Code のプロセスは 0 件、外部のプロセスも 0 件。`status.sh` は終了コード 0。合格 |
| 2026-12-09 18:27 | Q-017 の回答と Q-018 | ユーザーの回答「そもそもの話、外部から環境ごとに違う引数の与え方をすることは避けたいが、backscratcher内部でエスケープするなどして差異を吸収することはできないのか」。内部での吸収は一般にできないことを説明し、起動オプションを Base64 で渡す機能の扱いを Q-018 として追加 |
| 2026-12-09 18:29 | Q-018 の回答と残課題の追加 | ユーザーが B (残課題にする) を選択。Q-017 と Q-018 を解決済みにし、PR-05 を再開。残課題一覧に BL-154 (シェルに依存しない起動オプションの渡し方) を追加。あわせて、遅れていた BL-155 (送信の先読み、BL-111 の転記)、BL-156 (mTLS の無応答)、BL-157〜BL-161 (ユーザーの確認で見つかった課題と残った項目) を追加 |
| 2026-12-09 18:30 | PR-05 の修正 | claude code が、Windows PowerShell 5.1 のときだけ値の `"` を `\"` と書いて渡すようにテストを直し、文書の仮の値を CI のログの版 (Windows Server 2025 Datacenter 10.0.26100.33828、OpenSSH_for_Windows 9.5p2、Git for Windows の OpenSSH 10.6p1) で埋め、`user-guide.md` の制限に Windows PowerShell 5.1 の書き方を追加して push。3 回目の CI の待ち |
| 2026-12-09 18:40 | PR-05 のマージと PR-06 の委譲 | 3 回目の CI の全 14 ジョブが成功。`ssh-windows` は 4 つのシェルがすべて PASS で、ログの版 (Windows Server 2025 Datacenter 10.0.26100.33828、OpenSSH_for_Windows 9.5p2、OpenSSH 10.6p1) が文書と一致することを確かめ、#213 をマージ。18:41 に PR-06 を kiro-cli (`auto`) に依頼 |
| 2026-12-09 18:43 | PR-06 の下書きの PR | kiro-cli が 18:43 に完了。kind は、ランナーになければ v0.33.0 を取得し、リリースが公開する `kind-linux-amd64.sha256sum` の SHA-256 と照合する。文書の kind と Kubernetes の版は `<FROM-CI-LOG>` の仮の値。最終仕様の `backscratcher bridge` の代わりに、同じ bridge を動かす `session start --detach` を使う (`docker-engine.test.sh` と同じ)。claude code が CI の手順をレビューし、#214 を下書きで作成 |
| 2026-12-09 18:51 | PR-07 の実施と PR | claude code が、手元の podman で VS Code スキルの手順の全体を OL9 と OL10 で実施し (詳細は反映と検証の記録)、文書の行を加えて #215 を作成。1 回目と 2 回目の実行は、接続先の umask が `0022` で最終仕様の条件 (`umask 002`) に合わなかったため、sshd の PAM に `pam_umask usergroups` を加えて実行し直した |
| 2026-12-09 18:55 | PR-06 の CI | #214 の CI の全 14 ジョブが成功。`skills (ubuntu-latest)` のログで、kind v0.33.0 (ランナーに導入済みのため、取得と照合の手順は動かなかった)、Kubernetes の server v1.37.0、`kubectl` v1.37.3、`sys_get_info`、`exec_run`、`fs_read` の ok を確かめ、文書の仮の値を埋めて push |
| 2026-12-09 19:02 | PR-07 のマージ | #215 の CI の全 14 ジョブが成功し、マージ |
| 2026-12-09 19:04 | PR-18 の実施と PR | claude code が test-bed で W-13、W-15、W-17 を実施 (詳細は反映と検証の記録)。W-17 (b) は合格、W-17 (a) は確かめた動作を `remote-dns.md` の制限に書いた。W-13 (test-bed に WSL がない) と W-15 (SSH のセッションで `winget` が `--proxy` なしでも失敗する) は、最終仕様の 3.3 節のとおり実施せず、残課題一覧に BL-162、BL-163 を追加。#216 を作成。W-17 (b) で作った利用者は削除したが、プロファイルのハイブが読み込まれたままで、プロファイルとフォルダーの削除が残る |
| 2026-12-09 19:05 | PR-06 のマージと PR-09 の委譲 | #214 の再実行の CI の全 14 ジョブが成功し、マージ。19:06 に PR-09 を kiro-cli (`auto`) に依頼 (W-16 の `winget` の部分は、W-15 が未実施のため「未検証」のまま残す) |
| 2026-12-09 19:14 | PR-18 のマージと PR-09 の PR | #216 の CI の全 14 ジョブが成功し、マージ。kiro-cli が PR-09 を 19:13 に完了。claude code が差分をレビューし (最終仕様の 3.2 節の表のとおり)、`main` に載せ直して #217 を作成 |
| 2026-12-09 19:19 | test-bed の一時の利用者のプロファイルの削除 | プロファイルのハイブが読み込まれたままで消せなかったため、claude code が test-bed を再起動 (`shutdown /r`)。再起動の後、`Loaded=False` で `Remove-CimInstance` が成功し、プロファイルと `C:\Users\bsnonadmin` がないことを確かめた |
| 2026-12-09 19:23 | PR-09 のマージ | #217 の CI の全 14 ジョブが成功し、マージ。対策元の BL-144、BL-145、BL-146 に、閉じた項目と理由を記載。次は PR-19 の文書への反映 |
| 2026-12-10 06:16 | Windows update による中断からの再開 | ユーザーの依頼「Windows update により作業が中断した。back-sub-winと調停し作業を再開して。」。claude code (back-main-wsl) が back-sub-win (z8g4-base-snazzy-oasis) に確かめ、back-sub-win に担当中の作業と未 push の変更がないことを確認。分担は、back-main-wsl が PR-19 の文書への反映と記録の更新、back-sub-win が Windows 側の確認 (いまは依頼なし) で合意。WSL の再起動で止まっていた m-bas と m-iso を起動し直した |
| 2026-12-10 06:29 | M-13 | ユーザーの許可 (claude code が実行する) を得て、m-iso で `copilot -p "hello"` を実行し、合格。これで M-01〜M-20 の結果がそろった |
| 2026-12-10 06:32 | PR-19 の PR | claude code が文書 (日英) に M-01〜M-20 の結果を反映し、#218 を作成。M-02 と M-03 は、検証済の行と未検証の行に分けた。M-04、M-07、M-19 の行は変えない (残りは BL-161)。M-12 で見つかった `Invoke-WebRequest` の制限は、最終仕様の範囲外のため BL-160 に残した |
| 2026-12-10 06:35 | サインインの許可の扱い | ユーザーの指示「サインインの許可はそのまま放置しても問題ないので、そのままにします。」。GitHub などの各サービスのサインインの許可は取り消さない |
| 2026-12-10 06:49 | PR-19 のマージと片付け | #218 の 1 回目の CI は、文書に書いた VS Code の agent host の起動引数 (`--type=...`) を、文書の名前の検査 (`TestDocumentsUseReferenceNames`) がオプションの名前と見なして失敗。その記述を削り、2 回目の CI の全 14 ジョブが成功し、マージ。最終仕様の 3.4 節のとおり、確認に使ったコンテナー (m-ol9、m-iso、m-bas) と Podman のネットワーク (m-int、m-ext) を削除。次は REL-02 |
| 2026-12-10 07:41 | REL-02 | マージの後の `main` (`1318e0f`) の CI は、`test (macos-26-intel)` が `actions/setup-go` のステップで失敗 (テストは実行されていない)。そのジョブだけを再実行して成功し、全ジョブが成功。最終仕様の 1.5 節のとおり、`gh release create v20261210.0.0 --target main` で公開。リリース ノートは英語と日本語で、remote-dns のアダプターの印 v2 の注意、`job_stop` のシグナルの記録の修正 (#198)、PR ごとの追加 (#197、#200〜#202、#204、#207、#208、#210、#212) を記載 |
| 2026-12-10 07:54 | 知見の反映、受入、簡易 ADR の確認 | 作業 WBS の 4.23〜4.25 を完了。簡易 ADR の LADR-008 に、Q-017、Q-018 の決定 (Windows PowerShell 5.1 では `\"` と書く既存の規則、BL-154 への持ち越し) と、実施中のユーザーの指示 (M-03 の再起動と M-07、M-19 の扱い、サインインの許可を残すこと) を追加。質問一覧の Q-017、Q-018 の反映先を LADR-008 に変更。次は 4.26 (残課題一覧の整理) |
| 2026-12-10 07:55 | 残課題一覧の整理 | 作業 WBS の 4.26 を完了。対策元の BL-119、BL-123、BL-144〜BL-147 を「対応済み」にし、残りを BL-161〜BL-163 へ転記した旨を経緯に追記。この案件の残課題一覧から BL-150、BL-151 (案件の中で解消) を除いた。第 3 ゲートの提示へ |
| 2026-12-10 08:03 | 第 3 ゲートの通過 | ユーザーの承認「承認。」(成果物と、残課題 BL-152〜BL-163)。対策元 `261208-backlog-iteration3` の記録を `past/` へ移動し、記録の PR (#211) をマージする |
| 2026-12-10 08:17 | 記録の時刻の訂正 | 2026-12-10 の経緯、反映と検証の記録、メタ情報の最終更新日時のうち、実際より後の時刻で書いていた行を、対話の記録、コミット、GitHub の時刻に合わせて訂正。残課題一覧の本文の整理状態を「整理済み」に訂正 |

## 反映と検証の記録

フェーズ 1 の調査で行った確認を記録します。作業の後の対応箇所、検証結果、未完了項目は、作業の実施の後に追記します。

| 日時 (JST) | 対象 | 結果 |
| --- | --- | --- |
| 2026-12-08 18:43 | 対策元の 6 件の機能追加の現状 (`main` の `cce23f3` の読解) | BL-045、BL-048、BL-049、BL-050、BL-051、BL-113 は、どれも未解決。行番号は対策元の記載から変わっている。現在の行番号は、検討用 Markdown の Q-004〜Q-011 の Context に記載。BL-050 は、上限による拒否の記録 (`bridge` の標準エラーと、操作ログの `remote_dns_limit`) だけが、対策元の記載の後に加わっている |
| 2026-12-08 18:43 | 知らない引数の扱い (`dist/backscratcher-linux-amd64`、`v20261207.0.0-75-g496fc71-dirty`、WSL) | `--mcp --finish-on-eof` に `fs_stat` を存在しない引数付きで呼ぶと、`validating "arguments": validating root: unexpected additional properties ["no_such_arg"]` のエラーになる (Q-003 の根拠) |
| 2026-12-08 18:43 | 未リリースの変更 (`git log v20261208.0.0..HEAD`) | 製品のコードの変更は、BL-039 (`3d3415d`)、BL-046 (`c893947`)、PR #184 (`cbb5256`)、PR #185 (`c25e241`。互換性のない変更)。ほかは、テスト、CI、文書 |
| 2026-12-08 18:43 | CI の `sudo` ジョブのログ (実行 48020896142。`main` の `cce23f3`) | `sudo (ubuntu-24.04)`: `Sudo version 1.9.15p5`。`use_pty` を足した後の `sudo -l -U bstest` は `env_reset, mail_badpass, secure_path=..., use_pty, timestamp_timeout=0, use_pty`。先頭の `use_pty` はランナーの既定で、1 回目の実行も `use_pty` ありで動いている。`sudo (ubuntu-latest)`: `sudo-rs 0.2.13-0ubuntu1.2`。`sudo -l -U` は Defaults を表示しない。どちらも、テストは 2 回とも PASS。残課題一覧の BL-150 に記録 |
| 2026-12-08 18:43 | 文書の検証済みの範囲の抜けの発見 | `docs/ja/port-forward.md` の「上限と終了」は、MCP との共存と遅い回線の動作を書いているが、検証済みの範囲の表に対応する行がない (日英とも)。残課題一覧の BL-151 に記録 |
| 2026-12-08 18:43 | 文書の「未検証」の行の集計 (`docs/ja`) | 検証の課題 (BL-119、BL-123、BL-144〜BL-147) が引く行は、いまも「未検証」のまま。小項目ごとの扱いの案は、検討用 Markdown の Q-012 の表 (W-01〜W-23) |
| 2026-12-08 18:43 | 確認できなかった点 | (1) 帯域を絞る中継を `ssh` の `ProxyCommand` に挟む方法の実現性。作業用ディレクトリーで、利用者の権限の sshd を使って試そうとしたが、実行が許可されなかった。(2) CI の `windows-latest` で OpenSSH のサーバーを起動できるか、既定のシェルを変えられるか。(3) CI の `ubuntu-latest` に kind があるか。(4) sudo-rs の `use_pty` の既定。(5) `test-bed` の現在の利用の状況。(1)〜(4) は、選ばれた場合に最初の実行で確かめる |
| 2026-12-08 19:54 | 回答の後の前提の確認 | kiro-cli 3.9.0 が `--no-interactive`、`--trust-all-tools`、`--model` を受け付け、モデルの一覧に `auto` と `claude-opus-5.5` があること (`kiro-cli chat --help`、`--list-models`)。事前にビルドした名前解決アダプターがリポジトリにないこと (`git ls-files` に `.so` はなし)。`forward_status` の既存の項目が `local_allow_hosts`、`remote_allow_hosts` であること (`internal/forward/bridge.go:61-62`)。WSL の `~/.ssh/config` に `Host test-bed` があること (接続は試していない)。リリースが Release の公開で作られること (`docs/ja/development.md` の「リリース」) |
| 2026-12-08 19:54 | 最終仕様の作成の後の機械的な検査 | `go test ./internal/doclinks` と `make check-encoding` が成功 |
| 2026-12-08 20:07 | REL-01 | `v20261208.1.0` の `SHA256SUMS` (`sha256sum -c`) と `gh attestation verify` が成功 |
| 2026-12-08 20:25〜21:37 | 各 PR のマージの条件 | すべて、claude code のレビューと CI の全ジョブの成功の後にマージ (#197〜#208) |
| 2026-12-08 21:37 | マージの後の `main` の CI | 成功 |
| 2026-12-09 05:30〜07:35 | ユーザーの確認 M-01〜M-20 | 合格 13、一部 2 (M-02、M-03)、未検証 3 (M-04、M-07、M-19)、確認待ち 2 (M-06、M-13)。詳細と見つかった 6 件の課題は、検証の記録 |
| 2026-12-10 06:29 | M-13 (認証の、有効期限の後の維持) | 合格。サインインの約 24 時間後に、m-iso でクライアント経由のプロキシだけを通して応答が返った。最終の結果は、合格 15、一部 2、未検証 3。詳細は検証の記録 |
| 2026-12-10 06:32 | PR-19 (#218) の機械的な検査 | `go test ./internal/doclinks` と `make check-encoding` が成功 |
| 2026-12-10 07:48 | REL-02 | `v20261210.0.0` に `backscratcher-mcp-v20261210.0.0-bin.tar.gz`、`backscratcher-mcp-v20261210.0.0-bin.zip`、`SHA256SUMS` がある。`sha256sum -c SHA256SUMS` が 2 件とも OK。`gh attestation verify` が 2 件とも成功 (署名者は `.github/workflows/release.yml@refs/tags/v20261210.0.0`) |
| 2026-12-09 07:40 | PR-03 のローカルの実行 | `BACKSCRATCHER_TEST_RUNTIME=podman` で `ssh-e2e.test.sh` が成功 (アダプターなし、remote-dns は省略)。PR-15 は `go test ./internal/remotedns ./cmd/backscratcher ./internal/tools ./internal/doclinks`、`make vet-cross`、`make check-encoding` が成功 |
| 2026-12-09 18:50 | PR-07: VS Code スキルの手順の全体 (W-05) | 手元は WSL2 の `backscratcher` (`main` の `b567536` を `make build`)。接続先は Podman の `oraclelinux:9` (Oracle Linux Server 9.8、openssh-server-9.9p1-17.0.1.el9_9) と `oraclelinux:10` (Oracle Linux Server 10.2、openssh-server-9.9p1-34.0.1.el10_3) に、openssh-server と procps-ng を入れ、利用者 `bstest` (利用者ごとのグループ)、sshd の PAM に `session optional pam_umask.so usergroups` を加えたコンテナー。`exec_run` の `umask` は `0002`。手順: `session start --detach --forward-local-allow-host 127.0.0.1:2222 -- ssh -T ... ~/bin/backscratcher --mcp --permit-forward-local` → `sys_get_info` (`permit_forward_local` true) → `exec_run` (前提の確認) → `fs_stat` (空き) → `exec_run` (キットのディレクトリ。700) → `transfer_push` 3 回 (scripts/linux 6 ファイル、scripts/lib 1 ファイル、packages 4 ファイル。すべて sent) → `exec_run` `place.sh` (終了コード 0、`placed Stable-fd90a6de...`) → `fs_remove` (packages) → `ssh-key.sh key` (WSL2) → `exec_run` `authorize.sh add` → `ssh-key.sh trust` → `job_start` `start.sh` → `job_read` → `forward_open` (local、42251/42252 → 127.0.0.1:2222) → Host ブロックの `ssh` で接続 (`BACKSCRATCHER_VSCODE_SKILL=1`) し、`~/.vscode-server/cli/servers/Stable-<C>/server/node` を起動 → `status.sh` (`running server: Stable-<C>`、`VS Code processes of this skill: 1`) → `cleanup.sh` (`left: 0`) → `status.sh` (`this skill: 0`、`outside: 0`)。両方の版で成功し、文書の手順と実際の違いはなかった |
| 2026-12-09 18:57 | PR-18 の前提 (test-bed) | Windows 11 Enterprise 10.0.26300.9974、sshd 9.5.6.4 (OpenSSH_for_Windows 9.5p2)、`DefaultShell` 未設定 (cmd)、昇格したセッション (Administrators)、`winget` v1.29.380、`pwsh` なし。`wsl.exe -l -v` は「Linux 用 Windows サブシステムがインストールされていません」で、ディストリビューションなし。手元から test-bed へは、`~/.ssh/config` の `ProxyCommand` (Windows 側の中継) を通る |
| 2026-12-09 18:58 | PR-18 W-15 `winget` の `--proxy` | 変える前: `winget --info` の管理者の設定は `ProxyCommandLineOptions` Disabled。REL-01 の `session start --proxy --proxy-allow-host 'cdn.winget.microsoft.com:443,*.winget.microsoft.com:443,storeedgefd.dsx.mp.microsoft.com:443'` (接続先は `--permit-proxy`) のセッションで、`winget settings --enable ProxyCommandLineOptions` の後、`winget search --id 7zip.7zip --exact --source winget --accept-source-agreements --disable-interactivity --proxy <中継プロキシの URL>` は `0x8a15000f : Data required by the source is missing` で失敗し、`proxy_status` のイベントは 0 件。`--proxy` なしでも同じエラー。`winget source update --name winget` は成功したが、検索は同じエラー。`winget settings --disable ProxyCommandLineOptions` で戻し、Disabled を確かめた。前提 (SSH のセッションで `winget` が動くこと) がないため未実施とし、BL-163 に残す |
| 2026-12-09 18:59 | PR-18 W-17 (a) 単一ラベルの名前 | 手元の `/etc/hosts` だけにある `ip6-allnodes` (`ff02::1`) を使用。remote-dns なしでは、NRPT 規則 0 件で、`Resolve-DnsName` と `ping` は「DNS 名がありません」。REL-01 の `session start --remote-dns -- ssh -T test-bed ... --mcp --remote-dns --remote-dns-listen 127.0.0.1:53 --remote-dns-configure` で、揮発性の NRPT 規則 1 件が追加された状態: 既定の `Resolve-DnsName ip6-allnodes` と `ping -n 1 ip6-allnodes` は解決できない。`Resolve-DnsName ip6-allnodes -DnsOnly`、`-Server 127.0.0.1 -DnsOnly`、`Resolve-DnsName ip6-allnodes.` (末尾のドット) は `AAAA ff02::1`。`ping ip6-allnodes.` は解決できない。ドットを含む `Z8G4-Base.localdomain` は、`Resolve-DnsName` と `ping` の両方で `127.0.1.1`。セッションの終了後、NRPT 規則 0 件、backscratcher のプロセス 0 件 |
| 2026-12-09 19:01 | PR-18 W-17 (b) 管理者でない利用者のパスワード認証 | 作る前に利用者 `bsnonadmin` がないことを確かめ、手元で作ったランダムなパスワード (記録しない) で `New-LocalUser` し、Users (S-1-5-32-545) だけに追加。`sshd_config` は `Match Group administrators` だけで、パスワード認証は既定で有効。手元は WSL2 の OpenSSH 8.0p1 で、`BACKSCRATCHER_SSH_ASKPASS_LEGACY=1`、`BACKSCRATCHER_SSH_PASSWORD_DIR` を作業用のディレクトリにして `backscratcher ssh-pass set --stdin`。公開鍵認証を無効にした ssh の設定で、`backscratcher ssh` が `Medium Mandatory Level` でログオン。REL-01 の connect スキルで、`BACKSCRATCHER_SSH="backscratcher ssh"` により `detect.sh` (`windows-amd64`、`shell=cmd`)、`deploy.sh` (`C:/Users/bsnonadmin/AppData/Local/Temp/backscratcher/backscratcher.exe`)、`status.sh` (`consistent`)、`probe.sh` (`OK`)、`session start` 経由の `sys_get_info` (`DESKTOP-7OL5R8O\bsnonadmin`) と `exec_run` (`whoami`、Medium)、`uninstall.sh` (`removed`) がすべて成功。片付け: 手元の保存したパスワードとファイルを削除。利用者は削除したが、プロファイルはハイブが読み込まれたまま (`Loaded=True`、この利用者のプロセスはなし) で、`Remove-CimInstance` が「別のプロセスが使用中」で失敗。後で再度削除する |
| 未完了 | 残る作業 | なし (この案件の記録は、残課題一覧の項目がすべて解決または転記されるまで `current/` に置く) |
