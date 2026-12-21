<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-22 06:08:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53Q5mrPWqKn1DY9c5Xs
稼働 OS: Linux (WSL)
上流文書: `261221-refactoring-backlog.md` (対策元)
下流文書: `261221-refactoring-iteration1-discussion.md`、`261221-refactoring-iteration1-lightadr.md`、`261221-refactoring-iteration1-design.md`、`261221-refactoring-iteration1-backlog.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261221 コード調査残課題対策 1 全体管理

ファイル名: `261221-refactoring-iteration1-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261221-refactoring-iteration1-discussion.md](261221-refactoring-iteration1-discussion.md)) に、決定事項は簡易 ADR ([261221-refactoring-iteration1-lightadr.md](261221-refactoring-iteration1-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261221-refactoring-iteration1`

検討用 Markdown の版: 5

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元の残課題一覧 (`BL-001`〜`BL-038`) の読解、調査時点 (`9956673`) と現在の `main` (`835abcf`) のコード差分なしの確認、方針が分かれる箇所のコードの確認、対策元の状態の更新 (検討中)
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261221-refactoring-iteration1-discussion.md#q-001-本案件の対象範囲)〜[Q-045](261221-refactoring-iteration1-discussion.md#q-045-bl-019-ホスト照合の共通化)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1)
    - ✅ 1.4. 回答検証、簡易 ADR (`lightadr.md`) 反映 (`LADR-001`〜`LADR-010`)、WBS 見直し
    - ✅ 1.5. 指摘の網羅的な再確認と BL-005 の対象の調査 (委譲先 5 件で並行実施。Q-012 の補足)。38 件とも不当なものはなし (BL-008、013、015、017、034 は一部妥当: 事実は正しく、範囲や価値の評価が異なる)。追加の不具合: `fs_read` の `truncated` の誤報と `sha256` の欠落 (`max_bytes` が出力の上限を超える場合)、疑似端末の `cols`・`rows` の 16 ビットの折り返し、`ClampTimeout` のあふれ、`job_write` の変換エラーの前に端末の大きさを変える、`processInput.Close` が冪等でない、`tools.md` の件数の上限の記述の誤り
    - ✅ 1.6. 追加の確認項目 ([Q-046](261221-refactoring-iteration1-discussion.md#q-046-max_lines-の上限の値)〜[Q-049](261221-refactoring-iteration1-discussion.md#q-049-上限を超える指定の扱いの統一)) の回答の受付と記録 (版 2、版 3 で記録)
    - ✅ 1.7. 版 2 の回答検証 (`LADR-011` を作成) と再確認の結果の反映 (判断が要る点を Q-050〜Q-054 に追加)
    - ✅ 1.8. 追加の確認項目 ([Q-050](261221-refactoring-iteration1-discussion.md#q-050-bl-002-と-bl-012-の形式判定の標本)〜[Q-054](261221-refactoring-iteration1-discussion.md#q-054-拒否と許可の名前解決の共有)) の回答の受付と記録 (版 5。Q-052 は C (1024)、ほかは A)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認 (Q-001〜Q-054 がすべて解決。Q-031 は Q-047 で解決)
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認 (`LADR-001`〜`LADR-012`)・合意版記録 (版 5)
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)) の作成
    - ✅ 3.2. 受入条件と整合性の確認、対策元の全課題を対応中に更新
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート。2026-12-21 23:05 に承認)
- ✅ 4. 承認された最終仕様に従った作業の実施 (PR の構成は最終仕様の「PR の構成と順序」の 7 つ)
    - ✅ 4.1. 再確認用の worktree (`/home/user/bs-wt/it1-verify-1`〜`5`) の削除と、計画の記録の PR (1) の作成・CI 確認・`main` へのマージ ([#356](https://github.com/Hondarer/backscratcher-mcp/pull/356)、23:29 にマージ)
    - ✅ 4.2. 対象成果物の作成・更新
        - ✅ 4.2.1. PR 2 ファイルの読み取り (BL-001〜005、012、`truncated` の誤報、取り消し)。[#357](https://github.com/Hondarer/backscratcher-mcp/pull/357) (2026-12-21 23:59 にマージ)
        - ✅ 4.2.2. PR 3 引数の範囲 (上限と負の数の規則、BL-023、`cols`・`rows`、`ClampTimeout`)。[#358](https://github.com/Hondarer/backscratcher-mcp/pull/358) (2026-12-22 00:48 にマージ)
        - ✅ 4.2.3. PR 4 ジョブ (BL-014、017、020〜022、037、`job_write` の待ち)。[#360](https://github.com/Hondarer/backscratcher-mcp/pull/360) (2026-12-22 02:00 にマージ)
        - ✅ 4.2.4. PR 5 書き込みと転送 (BL-009、011、028、029、032、033)。[#361](https://github.com/Hondarer/backscratcher-mcp/pull/361) (2026-12-22 02:32 にマージ)
        - ✅ 4.2.5. PR 6 内蔵ヘルプと初期化 (BL-024〜027、030、031、034〜036、038)。[#362](https://github.com/Hondarer/backscratcher-mcp/pull/362) (2026-12-22 03:00 にマージ)
        - ✅ 4.2.6. PR 7 保守の整理。[#359](https://github.com/Hondarer/backscratcher-mcp/pull/359) (2026-12-22 01:27 にマージ) (BL-006〜008、010、013、015、016、018、019)
    - ✅ 4.3. 正本ドキュメント (`docs/ja/` → `docs/en/`)・内蔵ヘルプへの永続的知見の反映
    - ✅ 4.4. 局所テストおよび機械的検証 (`make check`、CI) の実施 (PR 2〜7 の CI 各 14 件が通過)
    - ✅ 4.5. 受入条件への適合確認
    - ✅ 4.6. 簡易 ADR (`lightadr.md`) の最終確認と対策元残課題一覧の更新
    - ✅ 4.7. 残課題一覧 (`backlog.md`) の再構築と整理 ([261221-refactoring-iteration1-backlog.md](../current/261221-refactoring-iteration1-backlog.md)、4 件)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 成果物の承認の受付 (第 3 ゲート・終了処理)

## 対象と参照資料

対象成果物: 対策元の各課題の「参照箇所」に挙げたコード (`internal/`、`.agents/skills/backscratcher-connect/scripts/`)、正本の文書 (`docs/ja/`、`docs/en/`、`README.md`)、内蔵ヘルプ (`internal/tools/help/`)、および対策元残課題一覧 ([261221-refactoring-backlog.md](261221-refactoring-backlog.md)) の各課題の状態

今回の対象範囲: `BL-001`〜`BL-038` の対処計画 ([LADR-001](261221-refactoring-iteration1-lightadr.md#ladr-001-案件の起点と対象))。課題ごとの範囲は [Q-001](261221-refactoring-iteration1-discussion.md#q-001-本案件の対象範囲) と課題ごとの Q で確定します。

書き込み可能な検討文書: この文書、検討用 Markdown ([261221-refactoring-iteration1-discussion.md](261221-refactoring-iteration1-discussion.md))、簡易 ADR ([261221-refactoring-iteration1-lightadr.md](261221-refactoring-iteration1-lightadr.md))、本案件の残課題一覧 (必要時)、対策元残課題一覧の状態と継続作業の記録

参照資料と版: `main` (`835abcf`。コードは調査時点の `9956673` と同じ)、[261221-refactoring-backlog.md](261221-refactoring-backlog.md)、[docs/ja/development.md](../../ja/development.md) (設計規則)、`AGENTS.md`

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | ユーザーの指示 ([LADR-001](261221-refactoring-iteration1-lightadr.md#ladr-001-案件の起点と対象))、評価の軸 ([LADR-003](261221-refactoring-iteration1-lightadr.md#ladr-003-評価の軸)) |
| 範囲・境界 | 確認済み | 38 件すべてと再確認で見つかった不具合 ([Q-001](261221-refactoring-iteration1-discussion.md#q-001-本案件の対象範囲)、[LADR-001](261221-refactoring-iteration1-lightadr.md#ladr-001-案件の起点と対象))。取り消しの確認の範囲 ([Q-051](261221-refactoring-iteration1-discussion.md#q-051-取り消しを確認する範囲))、形式判定 ([Q-050](261221-refactoring-iteration1-discussion.md#q-050-bl-002-と-bl-012-の形式判定の標本)) |
| 入力・根拠 | 確認済み | 参照資料と版のとおり (対策元の調査とコードの差分なし) |
| 整合性・依存関係 | 確認済み | 指摘の再確認は完了 (WBS 1.5)。上限を超える指定と負の数は入力エラー ([LADR-011](261221-refactoring-iteration1-lightadr.md#ladr-011-上限を超える指定の扱い)、[LADR-012](261221-refactoring-iteration1-lightadr.md#ladr-012-負の数の指定の扱い))。名前解決の共有 ([Q-054](261221-refactoring-iteration1-discussion.md#q-054-拒否と許可の名前解決の共有))。PR の順序は最終仕様のとおり |
| 実現性・例外 | 確認済み | 委譲先と git 操作は [LADR-002](261221-refactoring-iteration1-lightadr.md#ladr-002-委譲先の候補)、[LADR-004](261221-refactoring-iteration1-lightadr.md#ladr-004-prマージリリーステスト)。[Q-002](261221-refactoring-iteration1-discussion.md#q-002-委譲先の割り当て)〜[Q-004](261221-refactoring-iteration1-discussion.md#q-004-grok-の利用上限)、[Q-006](261221-refactoring-iteration1-discussion.md#q-006-リリースの扱い) |
| 受入条件・検証 | 確認済み | 回帰テストの追加 ([LADR-004](261221-refactoring-iteration1-lightadr.md#ladr-004-prマージリリーステスト))。受入条件は最終仕様の「受入条件」と下の「対象成果物と合意版」 |

## 質問一覧

各 Q の本文は検討用 Markdown ([261221-refactoring-iteration1-discussion.md](261221-refactoring-iteration1-discussion.md)) にあります。「依存・関連」は対象の課題 ID です。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261221-refactoring-iteration1-discussion.md#q-001-本案件の対象範囲) | 本案件の対象範囲 | 解決済み | なし | [LADR-001](261221-refactoring-iteration1-lightadr.md#ladr-001-案件の起点と対象) |
| [Q-002](261221-refactoring-iteration1-discussion.md#q-002-委譲先の割り当て) | 委譲先の割り当て | 解決済み | なし | [LADR-002](261221-refactoring-iteration1-lightadr.md#ladr-002-委譲先の候補) |
| [Q-003](261221-refactoring-iteration1-discussion.md#q-003-sonnet-と-opus-の実行経路) | sonnet と opus の実行経路 | 解決済み | なし | [LADR-002](261221-refactoring-iteration1-lightadr.md#ladr-002-委譲先の候補) |
| [Q-004](261221-refactoring-iteration1-discussion.md#q-004-grok-の利用上限) | grok の利用上限 | 解決済み | なし | [LADR-002](261221-refactoring-iteration1-lightadr.md#ladr-002-委譲先の候補) |
| [Q-005](261221-refactoring-iteration1-discussion.md#q-005-pr-の単位とマージ) | PR の単位とマージ | 解決済み | なし | [LADR-004](261221-refactoring-iteration1-lightadr.md#ladr-004-prマージリリーステスト) |
| [Q-006](261221-refactoring-iteration1-discussion.md#q-006-リリースの扱い) | リリースの扱い | 解決済み | なし | [LADR-004](261221-refactoring-iteration1-lightadr.md#ladr-004-prマージリリーステスト) |
| [Q-007](261221-refactoring-iteration1-discussion.md#q-007-不具合の再現テストの追加) | 不具合の再現テストの追加 | 解決済み | なし | [LADR-004](261221-refactoring-iteration1-lightadr.md#ladr-004-prマージリリーステスト) |
| [Q-008](261221-refactoring-iteration1-discussion.md#q-008-bl-001-長い行の欠落の通知方法) | BL-001 長い行の欠落の通知方法 | 解決済み | BL-001 | [LADR-005](261221-refactoring-iteration1-lightadr.md#ladr-005-ファイルの読み取りの修正) |
| [Q-009](261221-refactoring-iteration1-discussion.md#q-009-bl-002-標本末尾の-utf-8-判定) | BL-002 標本末尾の UTF-8 判定 | 解決済み | BL-002 | [LADR-005](261221-refactoring-iteration1-lightadr.md#ladr-005-ファイルの読み取りの修正) |
| [Q-010](261221-refactoring-iteration1-discussion.md#q-010-bl-003-1-文字が読み取り幅に収まらない場合) | BL-003 1 文字が読み取り幅に収まらない場合 | 解決済み | BL-003 | [LADR-005](261221-refactoring-iteration1-lightadr.md#ladr-005-ファイルの読み取りの修正) |
| [Q-011](261221-refactoring-iteration1-discussion.md#q-011-bl-004-行範囲の終了位置のあふれ) | BL-004 行範囲の終了位置のあふれ | 解決済み | BL-004、Q-046、Q-049 | [LADR-005](261221-refactoring-iteration1-lightadr.md#ladr-005-ファイルの読み取りの修正)、[LADR-011](261221-refactoring-iteration1-lightadr.md#ladr-011-上限を超える指定の扱い) |
| [Q-012](261221-refactoring-iteration1-discussion.md#q-012-bl-005-取り消しを確認する対象) | BL-005 取り消しを確認する対象 | 解決済み | BL-005 | [LADR-001](261221-refactoring-iteration1-lightadr.md#ladr-001-案件の起点と対象)、[LADR-005](261221-refactoring-iteration1-lightadr.md#ladr-005-ファイルの読み取りの修正) |
| [Q-013](261221-refactoring-iteration1-discussion.md#q-013-bl-012-形式判定と本文取得の同一ハンドル化) | BL-012 形式判定と本文取得の同一ハンドル化 | 解決済み | BL-012 | [LADR-005](261221-refactoring-iteration1-lightadr.md#ladr-005-ファイルの読み取りの修正) |
| [Q-014](261221-refactoring-iteration1-discussion.md#q-014-bl-006-記録関数の途中変更の契約) | BL-006 記録関数の途中変更の契約 | 解決済み | BL-006、Q-048 | [LADR-006](261221-refactoring-iteration1-lightadr.md#ladr-006-監査集計の初期化) |
| [Q-015](261221-refactoring-iteration1-discussion.md#q-015-bl-007-newtally-の扱い) | BL-007 NewTally の扱い | 解決済み | BL-007、Q-048 | [LADR-006](261221-refactoring-iteration1-lightadr.md#ladr-006-監査集計の初期化) |
| [Q-016](261221-refactoring-iteration1-discussion.md#q-016-bl-020-終了済みジョブの古さの基準) | BL-020 終了済みジョブの古さの基準 | 解決済み | BL-020 | [LADR-007](261221-refactoring-iteration1-lightadr.md#ladr-007-ジョブの修正と説明) |
| [Q-017](261221-refactoring-iteration1-discussion.md#q-017-bl-021-終了待ちと出力回収の説明) | BL-021 終了待ちと出力回収の説明 | 解決済み | BL-021 | [LADR-007](261221-refactoring-iteration1-lightadr.md#ladr-007-ジョブの修正と説明) |
| [Q-018](261221-refactoring-iteration1-discussion.md#q-018-bl-022-強制終了時の説明の分け方) | BL-022 強制終了時の説明の分け方 | 解決済み | BL-022 | [LADR-007](261221-refactoring-iteration1-lightadr.md#ladr-007-ジョブの修正と説明) |
| [Q-019](261221-refactoring-iteration1-discussion.md#q-019-bl-023-job_start-の時間上限) | BL-023 job_start の時間上限 | 解決済み | BL-023、Q-049 | [LADR-007](261221-refactoring-iteration1-lightadr.md#ladr-007-ジョブの修正と説明)、[LADR-011](261221-refactoring-iteration1-lightadr.md#ladr-011-上限を超える指定の扱い) |
| [Q-020](261221-refactoring-iteration1-discussion.md#q-020-bl-037-入力変換失敗時の-close) | BL-037 入力変換失敗時の close | 解決済み | BL-037 | [LADR-007](261221-refactoring-iteration1-lightadr.md#ladr-007-ジョブの修正と説明) |
| [Q-021](261221-refactoring-iteration1-discussion.md#q-021-bl-014-job_write-のコメント修正) | BL-014 job_write のコメント修正 | 解決済み | BL-014 | [LADR-007](261221-refactoring-iteration1-lightadr.md#ladr-007-ジョブの修正と説明) |
| [Q-022](261221-refactoring-iteration1-discussion.md#q-022-bl-017-標準入力処理の分離) | BL-017 標準入力処理の分離 | 解決済み | BL-017 | [LADR-007](261221-refactoring-iteration1-lightadr.md#ladr-007-ジョブの修正と説明) |
| [Q-023](261221-refactoring-iteration1-discussion.md#q-023-bl-028-分割転送の手順) | BL-028 分割転送の手順 | 解決済み | BL-028 | [LADR-008](261221-refactoring-iteration1-lightadr.md#ladr-008-書き込みと転送) |
| [Q-024](261221-refactoring-iteration1-discussion.md#q-024-bl-029-読んだ改行種別の書き込み) | BL-029 読んだ改行種別の書き込み | 解決済み | BL-029 | [LADR-008](261221-refactoring-iteration1-lightadr.md#ladr-008-書き込みと転送) |
| [Q-025](261221-refactoring-iteration1-discussion.md#q-025-bl-032-転送ツールの有無による診断) | BL-032 転送ツールの有無による診断 | 解決済み | BL-032 | [LADR-008](261221-refactoring-iteration1-lightadr.md#ladr-008-書き込みと転送) |
| [Q-026](261221-refactoring-iteration1-discussion.md#q-026-bl-033-転送結果の省略の説明) | BL-033 転送結果の省略の説明 | 解決済み | BL-033 | [LADR-008](261221-refactoring-iteration1-lightadr.md#ladr-008-書き込みと転送) |
| [Q-027](261221-refactoring-iteration1-discussion.md#q-027-bl-009-転送結果の構築関数の引数) | BL-009 転送結果の構築関数の引数 | 解決済み | BL-009 | [LADR-008](261221-refactoring-iteration1-lightadr.md#ladr-008-書き込みと転送) |
| [Q-028](261221-refactoring-iteration1-discussion.md#q-028-bl-011-ファイル種別変換の共有) | BL-011 ファイル種別変換の共有 | 解決済み | BL-011 | [LADR-008](261221-refactoring-iteration1-lightadr.md#ladr-008-書き込みと転送) |
| [Q-029](261221-refactoring-iteration1-discussion.md#q-029-bl-030-初期化時の推奨の生成) | BL-030 初期化時の推奨の生成 | 解決済み | BL-030 | [LADR-009](261221-refactoring-iteration1-lightadr.md#ladr-009-内蔵ヘルプ初期化文書) |
| [Q-030](261221-refactoring-iteration1-discussion.md#q-030-bl-031-policy-トピックでの現在の制限) | BL-031 policy トピックでの現在の制限 | 解決済み | BL-031 | [LADR-009](261221-refactoring-iteration1-lightadr.md#ladr-009-内蔵ヘルプ初期化文書) |
| [Q-031](261221-refactoring-iteration1-discussion.md#q-031-bl-034-topic-all-の扱い) | BL-034 topic all の扱い | 回答済み | BL-034、Q-047 | [LADR-009](261221-refactoring-iteration1-lightadr.md#ladr-009-内蔵ヘルプ初期化文書) |
| [Q-032](261221-refactoring-iteration1-discussion.md#q-032-bl-035-件数上限の説明) | BL-035 件数上限の説明 | 解決済み | BL-035 | [LADR-009](261221-refactoring-iteration1-lightadr.md#ladr-009-内蔵ヘルプ初期化文書) |
| [Q-033](261221-refactoring-iteration1-discussion.md#q-033-bl-036-windows-の標準入力の説明) | BL-036 Windows の標準入力の説明 | 解決済み | BL-036 | [LADR-009](261221-refactoring-iteration1-lightadr.md#ladr-009-内蔵ヘルプ初期化文書) |
| [Q-034](261221-refactoring-iteration1-discussion.md#q-034-bl-038-一括置換の上限の説明) | BL-038 一括置換の上限の説明 | 解決済み | BL-038 | [LADR-009](261221-refactoring-iteration1-lightadr.md#ladr-009-内蔵ヘルプ初期化文書) |
| [Q-035](261221-refactoring-iteration1-discussion.md#q-035-bl-024-deny_private-の出力表) | BL-024 deny_private の出力表 | 解決済み | BL-024 | [LADR-009](261221-refactoring-iteration1-lightadr.md#ladr-009-内蔵ヘルプ初期化文書) |
| [Q-036](261221-refactoring-iteration1-discussion.md#q-036-bl-025-使用-sdk-の版と照合) | BL-025 使用 SDK の版と照合 | 解決済み | BL-025 | [LADR-009](261221-refactoring-iteration1-lightadr.md#ladr-009-内蔵ヘルプ初期化文書) |
| [Q-037](261221-refactoring-iteration1-discussion.md#q-037-bl-026-進捗通知の説明) | BL-026 進捗通知の説明 | 解決済み | BL-026 | [LADR-009](261221-refactoring-iteration1-lightadr.md#ladr-009-内蔵ヘルプ初期化文書) |
| [Q-038](261221-refactoring-iteration1-discussion.md#q-038-bl-027-帯域測定の説明) | BL-027 帯域測定の説明 | 解決済み | BL-027 | [LADR-009](261221-refactoring-iteration1-lightadr.md#ladr-009-内蔵ヘルプ初期化文書) |
| [Q-039](261221-refactoring-iteration1-discussion.md#q-039-bl-008-テスト専用関数の整理) | BL-008 テスト専用関数の整理 | 解決済み | BL-008 | [LADR-010](261221-refactoring-iteration1-lightadr.md#ladr-010-保守の整理) |
| [Q-040](261221-refactoring-iteration1-discussion.md#q-040-bl-010-検索式の変換の共有) | BL-010 検索式の変換の共有 | 解決済み | BL-010 | [LADR-010](261221-refactoring-iteration1-lightadr.md#ladr-010-保守の整理) |
| [Q-041](261221-refactoring-iteration1-discussion.md#q-041-bl-013-接続スキルの候補選択の共有) | BL-013 接続スキルの候補選択の共有 | 解決済み | BL-013 | [LADR-010](261221-refactoring-iteration1-lightadr.md#ladr-010-保守の整理) |
| [Q-042](261221-refactoring-iteration1-discussion.md#q-042-bl-015-ブリッジのファイル分割) | BL-015 ブリッジのファイル分割 | 解決済み | BL-015 | [LADR-010](261221-refactoring-iteration1-lightadr.md#ladr-010-保守の整理) |
| [Q-043](261221-refactoring-iteration1-discussion.md#q-043-bl-016-検索の再開条件の集約) | BL-016 検索の再開条件の集約 | 解決済み | BL-016 | [LADR-010](261221-refactoring-iteration1-lightadr.md#ladr-010-保守の整理) |
| [Q-044](261221-refactoring-iteration1-discussion.md#q-044-bl-018-優先フレーム送信の補助関数) | BL-018 優先フレーム送信の補助関数 | 解決済み | BL-018 | [LADR-010](261221-refactoring-iteration1-lightadr.md#ladr-010-保守の整理) |
| [Q-045](261221-refactoring-iteration1-discussion.md#q-045-bl-019-ホスト照合の共通化) | BL-019 ホスト照合の共通化 | 解決済み | BL-019 | [LADR-010](261221-refactoring-iteration1-lightadr.md#ladr-010-保守の整理) |
| [Q-046](261221-refactoring-iteration1-discussion.md#q-046-max_lines-の上限の値) | max_lines の上限の値 | 解決済み | BL-004、Q-011、Q-049 | [LADR-005](261221-refactoring-iteration1-lightadr.md#ladr-005-ファイルの読み取りの修正)、[LADR-011](261221-refactoring-iteration1-lightadr.md#ladr-011-上限を超える指定の扱い) |
| [Q-047](261221-refactoring-iteration1-discussion.md#q-047-topic-all-の最終像) | topic all の最終像 | 解決済み | BL-034、Q-031 | [LADR-009](261221-refactoring-iteration1-lightadr.md#ladr-009-内蔵ヘルプ初期化文書) |
| [Q-048](261221-refactoring-iteration1-discussion.md#q-048-記録関数を初期化で固定するか) | 記録関数を初期化で固定するか | 解決済み | BL-006、BL-007、Q-014、Q-015 | [LADR-006](261221-refactoring-iteration1-lightadr.md#ladr-006-監査集計の初期化) |
| [Q-049](261221-refactoring-iteration1-discussion.md#q-049-上限を超える指定の扱いの統一) | 上限を超える指定の扱いの統一 | 解決済み | Q-011、Q-019、Q-046 | [LADR-007](261221-refactoring-iteration1-lightadr.md#ladr-007-ジョブの修正と説明)、[LADR-011](261221-refactoring-iteration1-lightadr.md#ladr-011-上限を超える指定の扱い) |
| [Q-050](261221-refactoring-iteration1-discussion.md#q-050-bl-002-と-bl-012-の形式判定の標本) | BL-002 と BL-012 の形式判定の標本 | 解決済み | BL-002、BL-012、Q-009、Q-013 | [LADR-005](261221-refactoring-iteration1-lightadr.md#ladr-005-ファイルの読み取りの修正) |
| [Q-051](261221-refactoring-iteration1-discussion.md#q-051-取り消しを確認する範囲) | 取り消しを確認する範囲 | 解決済み | BL-005、Q-012 | [LADR-005](261221-refactoring-iteration1-lightadr.md#ladr-005-ファイルの読み取りの修正) |
| [Q-052](261221-refactoring-iteration1-discussion.md#q-052-端末の大きさの上限) | 端末の大きさの上限 | 解決済み | Q-049 | [LADR-011](261221-refactoring-iteration1-lightadr.md#ladr-011-上限を超える指定の扱い) |
| [Q-053](261221-refactoring-iteration1-discussion.md#q-053-負の数の指定の扱い) | 負の数の指定の扱い | 解決済み | BL-004、Q-011、Q-049 | [LADR-012](261221-refactoring-iteration1-lightadr.md#ladr-012-負の数の指定の扱い) |
| [Q-054](261221-refactoring-iteration1-discussion.md#q-054-拒否と許可の名前解決の共有) | 拒否と許可の名前解決の共有 | 解決済み | BL-019、Q-045 | [LADR-010](261221-refactoring-iteration1-lightadr.md#ladr-010-保守の整理) |

## 対象成果物と合意版

最終仕様の設計書: [261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 5 (2026-12-21 23:00 に自動通過)

最終仕様の合意版 (第 2 ゲート): 2026-12-21 23:03 版 (23:05 に承認)

更新予定の成果物: `internal/` (`tools`、`jobs`、`config`、`pty`、`audit`、`bridge`、`transfer`、`fswalk`、`policy`、`clientproxy`、`remotedns`、`channel`、`cli`)、`internal/tools/help/`、`.agents/skills/backscratcher-connect/scripts/` (`target.sh`、`status.sh`、`uninstall.sh`、`deploy.sh`)、`docs/ja/`・`docs/en/` (`tools.md`、`reference.md`、`development.md`、`user-guide.md`、`client.md`)、対策元の残課題一覧の状態

受入条件: 最終仕様の「受入条件」の 6 項目 (全件の対処、回帰テスト、上限の文言と切り詰めの撤去、`make check` と CI の全通過、日英の文書と内蔵ヘルプの一致、対策元の全件の対応済み)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-21 08:50 | 案件の開始 | ユーザーより (受領時刻は未取得。08:50 は本セッションで最初に取得した時刻)「agree-before-implement スキルを利用し、docs/prompts/current/261221-refactoring-backlog.md の対処計画を進めたい。Q&Aは多くてもよいので、自走できる範囲を多く消化する方針で、サブエージェントには grok, kiro-cli の auto や sonnet, opus を利用してください。」を受領。`LADR-001`、`LADR-002` を作成 |
| 2026-12-21 09:05 | 確認項目の提示 (WBS 1.1〜1.2 完了) | 対策元の 38 件を読み、コードの差分がないことと方針が分かれる箇所を確認。確認項目 (Q-001〜Q-045) を作成し、対策元の全課題を検討中に更新 |
| 2026-12-21 18:01 | 回答の受領 (版 1) | ユーザーより「回答した。変更量は優先すべき条件ではなく、最終像がシンプルで堅牢、かつ一般的な道具に対して想起しやすい挙動やドキュメントであることを優先して回答をチェックしてください。」を受領 (ファイルの更新は 18:00)。`LADR-003` (評価の軸) を作成 |
| 2026-12-21 18:05 | 指摘の再確認の委譲 (WBS 1.5 着手) | Q-012 の補足に従い、5 つの作業用 worktree (`/home/user/bs-wt/it1-verify-1`〜`5`) で再確認を委譲。読み取り (BL-001〜005、012 と BL-005 の対象の網羅調査) とジョブ (BL-014、017、020〜023、037 と上限の扱いの一覧) は `kiro-cli` の `claude-sonnet-5.5`、転送 (BL-009、011、028、029、032、033) と保守 (BL-006〜008、010、013、015、016、018、019) は `kiro-cli` の `auto`、文書 (BL-024〜027、030、031、034〜036、038) は `grok`。`grok -p "/usage"` は応答がなく利用率は未確認 |
| 2026-12-21 18:08 | 回答の記録と追加の確認項目の提示 (版 2) | Q-001〜Q-045 の回答を記録し (Q-011、Q-014、Q-019 は未解決、Q-031 は回答済み)、`LADR-001`〜`LADR-010` に反映。追加の確認項目 Q-046〜Q-049 を作成 |
| 2026-12-21 18:10 | 回答の受領と記録 (版 3) | ユーザーより「記載しました」を受領 (ファイルの更新は 18:09)。Q-046 は B (100,000)、Q-047〜Q-049 は A。Q-011、Q-014、Q-019 を解決済みにし、`LADR-011` (上限を超える指定の扱い) を作成。全 Q が解決し、残る懸念は指摘の再確認 (WBS 1.5) の結果のみ |
| 2026-12-21 18:24 | 指摘の再確認の完了 (WBS 1.5) | 5 件の委譲先の報告を受領 (最後は `grok`、18:24)。38 件とも不当なものはなく、BL-008、013、015、017、034 は一部妥当。追加の不具合 6 件と、判断の要る点 5 件を確認 |
| 2026-12-21 18:28 | 追加の確認項目の提示 (版 4) | 再確認で判断が要る点を Q-050〜Q-054 として追加 |
| 2026-12-21 22:56 | 回答の受領と記録 (版 5) | ユーザーより「記載しました」を受領 (ファイルの更新は 22:55)。Q-050、Q-051、Q-053、Q-054 は A、Q-052 は C (「1024。」)。Q-009、Q-012、Q-013 に補足と経緯を追記し、`LADR-005`、`LADR-010`、`LADR-011` を更新、`LADR-012` (負の数の指定の扱い) を作成 |
| 2026-12-21 23:00 | 第 1 ゲートの自動通過 | 全 6 観点が確認済みで、未解決の Q がなく、簡易 ADR が回答と一致することを確認 |
| 2026-12-21 23:03 | 最終仕様の作成 (WBS 3.1〜3.2) | [261221-refactoring-iteration1-design.md](261221-refactoring-iteration1-design.md) を作成し、対策元の 38 件を対応中に更新。回答から導いた点 (上限のない時間の引数への `--max-timeout` の適用、`archive_read` の `max_lines` の上限、`lf`・`crlf` の単独の CR の変換、内蔵ヘルプへの出力の上限の不適用) を明記。第 2 ゲートの承認を依頼 |
| 2026-12-21 23:05 | 最終仕様の承認 (第 2 ゲート) | ユーザーより「承認します。」を受領。フェーズ 4 に着手 |
| 2026-12-21 23:29 | 計画の記録のマージ (WBS 4.1) | 再確認用の worktree 5 つを削除 (差分は委譲用に写した対策元のみ)。[#356](https://github.com/Hondarer/backscratcher-mcp/pull/356) の CI 14 件が通過し、マージ |
| 2026-12-21 23:30 | PR 2 の作成 (WBS 4.2.1) | `kiro-cli` の `claude-sonnet-5.5` に委譲 (BL-001・003・004 も同じ `files_read.go` を大きく変えるため、まとめて委譲)。差分をレビューし `make check` が通過。[#357](https://github.com/Hondarer/backscratcher-mcp/pull/357) を作成。`fs_du` の取り消しは部分結果ではなくエラーを返すよう変更 (時間切れの `incomplete` は維持。文書の記述と一致) |
| 2026-12-21 23:59 | PR 2 のマージ (WBS 4.2.1) | [#357](https://github.com/Hondarer/backscratcher-mcp/pull/357) の CI 14 件が通過し、マージ |
| 2026-12-22 00:10 | PR 3 の作成 (WBS 4.2.2) | `kiro-cli` の `claude-sonnet-5.5` に委譲。差分をレビューし、`main` に追従して `make check` が通過。[#358](https://github.com/Hondarer/backscratcher-mcp/pull/358) を作成。BL-023 の文書と内蔵ヘルプもこの PR で反映したため、BL-023 は PR 4 を待たず対応済み。設計の表の外の引数 (一覧の負の `offset`、`bridge` の `max_events`) も同じ規則にそろえた |
| 2026-12-22 00:10 | PR 7 の委譲 (WBS 4.2.6) | 前半 (BL-006〜008、010、013) を `kiro-cli` の `auto`、後半 (BL-015、016、018、019) を `claude-sonnet-5.5` に委譲。前半はレビュー済み (`deploy.sh` の明示したパスは終了値が変わるため共通化の対象外) |
| 2026-12-22 00:30 | PR 3 の CI の失敗と修正 | Windows の `TestFsDuTimeoutIsIncomplete` (1 ns の時間切れがタイマーの粗さで集計の終了より遅れる) と、macOS の `svc_control` の範囲のテスト (未対応の OS のエラーが先に返る) が失敗。`fs_du` の時間切れを要求の受付から数えるよう直し、範囲のテストを Linux と Windows に限定 |
| 2026-12-22 00:48 | PR 3 のマージ (WBS 4.2.2) | [#358](https://github.com/Hondarer/backscratcher-mcp/pull/358) の CI 14 件が通過し、マージ |
| 2026-12-22 00:58 | PR 7 の作成 (WBS 4.2.6) | 後半の名前解決の共有は、ゲートウェイに加えて `net_request_http` とポート転送にも適用 (1 つの要求で拒否と許可を判定する箇所)。`main` への追従で `search_grep.go` と `admin.go` の競合を解消し、`make check` が通過。[#359](https://github.com/Hondarer/backscratcher-mcp/pull/359) を作成 |
| 2026-12-22 00:58 | PR 4〜6 の進捗 | PR 4 はコードを `claude-sonnet-5.5`、文書 (BL-021、022) を `grok` に委譲し、レビュー済み (検証済みの範囲の環境を補足)。PR 5 は `kiro-cli` の `auto` に委譲し、レビュー済み (`fs_edit` の CRLF の照合でも単独の CR を変換するようになる)。PR 6 はコードを `kiro-cli` の `auto` に委譲 |
| 2026-12-22 01:27 | PR 7 のマージ (WBS 4.2.6) | [#359](https://github.com/Hondarer/backscratcher-mcp/pull/359) の CI 14 件が通過し、マージ |
| 2026-12-22 01:27 | PR 4 の記録 (WBS 4.2.3) | [#360](https://github.com/Hondarer/backscratcher-mcp/pull/360) を `main` に追従 (競合なし)。PR 6 は文書 (BL-024、026、027、031、035、036、038) を `grok` に委譲し、レビュー済み。BL-027 の MCP の行の効率と生のバイト数は、文書の測定値に含まれないため加えず、残課題とする |
| 2026-12-22 02:00 | PR 4 のマージ (WBS 4.2.3) | [#360](https://github.com/Hondarer/backscratcher-mcp/pull/360) の CI 14 件が通過し、マージ |
| 2026-12-22 02:09 | PR 5 の作成 (WBS 4.2.4) | `main` に追従 (競合なし) し、`make check` が通過。[#361](https://github.com/Hondarer/backscratcher-mcp/pull/361) を作成 |
| 2026-12-22 02:32 | PR 5 のマージ (WBS 4.2.4) | [#361](https://github.com/Hondarer/backscratcher-mcp/pull/361) の CI 14 件が通過し、マージ |
| 2026-12-22 02:40 | PR 6 の作成 (WBS 4.2.5) | `main` に追従 (競合なし) し、`make check` が通過。[#362](https://github.com/Hondarer/backscratcher-mcp/pull/362) を作成 |
| 2026-12-22 02:42 | 反映・受入条件・簡易 ADR・残課題の確認 (WBS 4.3、4.5〜4.7) | 反映計画の各反映先が PR 2〜7 で更新済み。受入条件 1〜3、5、6 に適合 (上限まで下げる補助関数と廃止した関数が残らないこと、文書に先頭 8 KiB と切り詰めの記述が残らないこと、主な入力の回帰テストがあることを検索で確認)。4 は #362 の CI を待つ。簡易 ADR は実装と一致し、変更なし (PR 3 の一覧のツールの負の `offset` のエラーは LADR-012 の範囲)。残課題一覧を作成 (4 件: 転送を使えない理由のエラーの分割、Windows のレジストリの取り消しの実行確認、帯域の測定の MCP の行、疑似端末のジョブの SIGHUP を無視するプロセス) |
| 2026-12-22 03:00 | PR 6 のマージとフェーズ 4 の完了 (WBS 4.2.5、4.4) | [#362](https://github.com/Hondarer/backscratcher-mcp/pull/362) の CI 14 件が通過し、マージ。受入条件 4 に適合。作業用の worktree とブランチを削除。第 3 ゲートの提示へ進む |
| 2026-12-22 03:44 | `fs_du` の時間切れのテストの修正 | 記録の PR [#363](https://github.com/Hondarer/backscratcher-mcp/pull/363) の CI で、Windows の `TestFsDuTimeoutIsIncomplete` が失敗 (小さな木の集計が、粗いタイマーの 1 ns の時間切れより先に終わる)。テスト用の仕掛けで各ディレクトリの読み取りの前に待ち、時間切れを確実にした。CI 14 件が通過し、マージ |
| 2026-12-22 06:08 | 第 3 ゲートの承認と終了処理 (WBS 5) | ユーザーより「承認します」を受領。この案件の記録と対策元の残課題一覧を `docs/prompts/past/` へ移した。新たな残課題一覧 `261221-refactoring-iteration1-backlog.md` は `docs/prompts/current/` に残す |

## 反映と検証の記録

| PR | 対応した課題 | 検証 | 未完了 |
| --- | --- | --- | --- |
| [#356](https://github.com/Hondarer/backscratcher-mcp/pull/356) | 計画の記録 | リンクの検査、CI 14 件 | なし |
| [#357](https://github.com/Hondarer/backscratcher-mcp/pull/357) | BL-001、002、003、012、`truncated` の誤報、BL-004 (上限以外)、BL-005 (`job_write` の待ち以外) | `make check`、回帰テスト (`files_read_bounds_test.go`、`cancel_reads_test.go`、`file_resource_body_test.go`、`wire_test.go`)。`reg_read`・`reg_delete` の取り消しは Windows 向けのビルドの検査のみ (実行は未検証) | BL-004 の上限 (PR 3)、BL-005 の `job_write` の待ち (PR 4) |
| [#358](https://github.com/Hondarer/backscratcher-mcp/pull/358) | 引数の範囲の規則、BL-004 の上限、BL-023、`cols`・`rows`、`ClampTimeout`、`tools.md` の上限の記述 | `make check`、`GOOS=windows go vet ./...`、`arg_ranges_test.go` (上限 + 1 と -1 のエラー、上限ちょうどと 0)。Windows の疑似端末の大きさのテストは未実行 | なし |
| [#359](https://github.com/Hondarer/backscratcher-mcp/pull/359) | BL-006、007、008、010、013、015、016、018、019 | `make check`、`GOOS=windows go vet ./...`、`go test ./internal/channel/`、新しいテスト (`tally_test.go`、`process_test.go`、`search_cursor_property_test.go`、`hosts_resolve_test.go`、`resolution_test.go`、`grep_pattern_test.go`) | なし |
| [#360](https://github.com/Hondarer/backscratcher-mcp/pull/360) | BL-014、017、020、021、022、037、BL-005 の `job_write` の待ち | `make check`、`GOOS=windows go vet ./...`、新しいテスト (`jobs_prune_test.go`、`jobs_stdin_test.go`、`jobs_pty_test.go`、`exec_jobwrite_encode_test.go`)。突然終了したときの子孫の表は再確認での実測 (Linux amd64、WSL2) | なし |
| [#361](https://github.com/Hondarer/backscratcher-mcp/pull/361) | BL-009、011、028、029、032、033 | `make check`、`GOOS=windows go vet ./...`、新しいテスト (改行の変換表と往復、削除の予定 501 行、`fswalk.Kind` の表) | なし |
| [#362](https://github.com/Hondarer/backscratcher-mcp/pull/362) | BL-024、025、026、027、030、031、034、035、036、038 | `make check`、`GOOS=windows go vet ./...`、新しいテスト (`TestInstructionsRecommendOnlyExposedTools`、`TestReferenceSDKVersion`、`TestHelp` の `all`) | BL-027 の MCP の行の効率と生のバイト数は残課題 BL-003 |
