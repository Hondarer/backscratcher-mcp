<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-06 23:55:00 JST
最終更新エージェント: kiro (Kiro CLI) / セッション ID: sess_e51a7950-eb03-4540-b3c3-e1c12ed9f624
稼働 OS: Linux (WSL)
上流文書: 261206-wsl-auto-remediation-backlog.md の BL-117 (対策元の残課題一覧)、../past/261202-remote-hands-rename-lightadr.md (先例)。いずれも削除されている場合があります。
下流文書: `261206-backscratcher-rename-discussion.md` (検討用 Markdown)、`261206-backscratcher-rename-lightadr.md` (簡易 ADR)、`261206-backscratcher-rename-design.md` (最終仕様)。残課題一覧は、未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261206 backscratcher 改名 全体管理

ファイル名: `261206-backscratcher-rename-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261206-backscratcher-rename-discussion.md`) に、決定事項は簡易 ADR (`261206-backscratcher-rename-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261206-backscratcher-rename`

検討用 Markdown の版: 2

状態: 作業の実施中 (第 2 ゲート通過)

## 作業 WBS と進捗管理

凡例: ⏸ 未着手、🔄 実施中、🚫 ブロック中、⚠ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (BL-117、先例 `261202-remote-hands-rename-*`、名前の出現数、リリースとマージの手順の確認)
    - ✅ 1.2. 論点の抽出と確認項目 (Q-001〜Q-011) の作成
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR への決定事項の反映、対策元 `backlog.md` の継続作業状況の更新
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ✅ 2.2. 方針・前提条件の合意確定
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261206-backscratcher-rename-design.md` の作成
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
- 🔄 4. 承認された最終仕様に従った作業の実施
    - 🔄 4.1. 作業ブランチ `feature/rename-backscratcher` の作成と、検討文書の別コミット ← **CURRENT**
    - ⏸ 4.2. 6 ディレクトリの改名 (`git mv`。別コミット)
    - ⏸ 4.3. 変換表に従った内容の置換と `gofmt` (別コミット)
    - ⏸ 4.4. 文書 (`README.md`、`docs/ja/`、`docs/en/`、各 `SKILL.md`) の整合の確認
    - ⏸ 4.5. 検証 1〜11 の実施 (旧名の残存、ビルド、テスト、配布物、スキルのテスト、パス長、接続の確認、リンク)
    - ⏸ 4.6. PR の作成、CI の結果の確認、マージ
    - ⏸ 4.7. GitHub リポジトリのリネーム (実行直前にユーザーへ確認)、`origin` の変更
    - ⏸ 4.8. 新しいリリースの下書きの作成、ユーザーの確認、公開、成果物の確認
    - ⏸ 4.9. BL-117 の最終状態の記録、簡易 ADR の最終確認、残課題の確認
    - ⏸ 4.10. 検討文書の `docs/prompts/past/` への移動 (別コミット、作業ブランチと PR、マージ)
- ⏸ 5. 成果物の承認の受付 (第 3 ゲート)
    - ⏸ 5.1. 成果物・検証結果・残課題の提示
    - ⏸ 5.2. 成果物の承認の受付

## 対象と参照資料

対象成果物: `docs/prompts/` を除く追跡ファイルのすべて (約 274 ファイル)、6 ディレクトリの名前、GitHub のリポジトリ名、新しいリリース

今回の対象範囲: プロジェクトの名前を `remote-hands-mcp` から `backscratcher-mcp` に変える ([BL-117](261206-wsl-auto-remediation-backlog.md#bl-117-プロジェクトの名前を-backscratcher-mcp-に変える))。ユーザーの指示は「名称変更をやりたい。目標はシンプルである。質問合意後の作業時間はかかってもよい。」です。範囲の細部は、Q で確認します。

書き込み可能な検討文書: この文書、検討用 Markdown、簡易 ADR。対策元の `261206-wsl-auto-remediation-backlog.md` は、継続作業の状況を随時更新できます。

参照資料と版:

- `261206-wsl-auto-remediation-backlog.md` の BL-117 (リポジトリ `main` の `a5c5ecd` 時点)
- 先例: `docs/prompts/past/261202-remote-hands-rename-*` (`host-shell` から `remote-hands` への改名)
- `AGENTS.md` の文書規約 (`docs/prompts/past/` は更新しない。日本語版を先に編集し、同じコミットで英語版に反映する。正本は UTF-8 / LF)
- 名前の出現数: Q-001 の Context (`git grep` の集計)
- 直近の CI (run 47660168079): すべてのジョブが成功

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [Q-001](261206-backscratcher-rename-discussion.md#q-001-改名の範囲)、[Q-002](261206-backscratcher-rename-discussion.md#q-002-コマンドと製品の呼称) |
| 範囲・境界 | 確認済み (Q-011) | [Q-001](261206-backscratcher-rename-discussion.md#q-001-改名の範囲)、[Q-009](261206-backscratcher-rename-discussion.md#q-009-利用者の環境に残る旧名の扱い) |
| 入力・根拠 | 確認済み | 上記の参照資料 |
| 整合性・依存関係 | 確認済み (Q-010、Q-011) | [Q-003](261206-backscratcher-rename-discussion.md#q-003-派生形の変換規則)、[Q-004](261206-backscratcher-rename-discussion.md#q-004-互換性) (`AGENTS.md` の規則、先例との整合を含む) |
| 実現性・例外 | 確認済み (検証は最終仕様で具体化) | [Q-005](261206-backscratcher-rename-discussion.md#q-005-作業の終点)、[Q-007](261206-backscratcher-rename-discussion.md#q-007-検証の範囲) (パス長の上限、GitHub のリネーム) |
| 受入条件・検証 | 確認済み (最終仕様で受入条件を具体化) | [Q-007](261206-backscratcher-rename-discussion.md#q-007-検証の範囲) |

## 質問一覧

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261206-backscratcher-rename-discussion.md#q-001-改名の範囲) | 改名の範囲 | 解決済み | なし | [LADR-001](261206-backscratcher-rename-lightadr.md) |
| [Q-002](261206-backscratcher-rename-discussion.md#q-002-コマンドと製品の呼称) | コマンドと製品の呼称 | 解決済み | Q-001 | [LADR-001](261206-backscratcher-rename-lightadr.md) |
| [Q-003](261206-backscratcher-rename-discussion.md#q-003-派生形の変換規則) | 派生形の変換規則 | 解決済み | Q-002 | [LADR-001](261206-backscratcher-rename-lightadr.md) |
| [Q-004](261206-backscratcher-rename-discussion.md#q-004-互換性) | 互換性 | 解決済み | Q-001 | [LADR-002](261206-backscratcher-rename-lightadr.md) |
| [Q-005](261206-backscratcher-rename-discussion.md#q-005-作業の終点) | 作業の終点 | 解決済み | Q-004、Q-006 | [LADR-003](261206-backscratcher-rename-lightadr.md) |
| [Q-006](261206-backscratcher-rename-discussion.md#q-006-作業の進め方) | 作業の進め方 | 解決済み | Q-005 | [LADR-004](261206-backscratcher-rename-lightadr.md) |
| [Q-007](261206-backscratcher-rename-discussion.md#q-007-検証の範囲) | 検証の範囲 | 解決済み | Q-003 | [LADR-005](261206-backscratcher-rename-lightadr.md) |
| [Q-008](261206-backscratcher-rename-discussion.md#q-008-リリースの作成) | リリースの作成 | 解決済み | Q-005 | [LADR-006](261206-backscratcher-rename-lightadr.md) |
| [Q-009](261206-backscratcher-rename-discussion.md#q-009-利用者の環境に残る旧名の扱い) | 利用者の環境に残る旧名の扱い | 解決済み | Q-004 | [LADR-007](261206-backscratcher-rename-lightadr.md) |
| [Q-010](261206-backscratcher-rename-discussion.md#q-010-pr-のマージ方式) | PR のマージ方式 | 解決済み | Q-006 | [LADR-004](261206-backscratcher-rename-lightadr.md) |
| [Q-011](261206-backscratcher-rename-discussion.md#q-011-旧名の記載を許す範囲) | 旧名の記載を許す範囲 | 解決済み | Q-004、Q-007、Q-008、Q-009 | [LADR-008](261206-backscratcher-rename-lightadr.md) |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261206-backscratcher-rename-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (Q-001〜Q-011 が解決済み)

最終仕様 (design.md) の合意版 (第 2 ゲート): 承認済み (2026-12-06)

更新予定の成果物: 上記の対象成果物

受入条件: [261206-backscratcher-rename-design.md](261206-backscratcher-rename-design.md) の「受入条件」

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-06 23:35 | 案件の開始 | ユーザーの指示により、BL-117 の継続作業として全体管理文書と検討用 Markdown を作成。先例の改名の決定を踏まえ、Q-001〜Q-009 を作成 |
| 2026-12-06 23:40 | Q-001〜Q-009 の回答 | 全問が回答された (Q-006 は「その他」)。ユーザーが対話で「破壊的変更で良く、移行後は移行前の名前に一切依存しない」と補足。[LADR-001〜LADR-007](261206-backscratcher-rename-lightadr.md) に反映。確認事項として Q-010 (マージ方式)、Q-011 (旧名の記載を許す範囲) を追加 |
| 2026-12-06 23:38 | Q-010、Q-011 の回答 | Q-010 はマージ コミット、Q-011 は旧名を過去の記録・リリース ノート・検討文書にだけ残す (A)。[LADR-004、LADR-008](261206-backscratcher-rename-lightadr.md) に反映。残懸念がないため第 1 ゲートを通過 |
| 2026-12-06 23:55 | 最終仕様の作成 | [261206-backscratcher-rename-design.md](261206-backscratcher-rename-design.md) を作成。第 2 ゲートの承認を依頼 |
| 2026-12-06 23:58 | 第 2 ゲートの通過 | 最終仕様が承認された。作業の実施に着手 |

## 反映と検証の記録

未着手。
