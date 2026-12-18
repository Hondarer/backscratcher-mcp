<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-17 21:54:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
下流文書: `261217-default-read-only-discussion.md`、`261217-default-read-only-lightadr.md`、`261217-default-read-only-design.md`、`261217-default-read-only-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261217 既定の読み取り専用化 全体管理

ファイル名: `261217-default-read-only-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261217-default-read-only-discussion.md](261217-default-read-only-discussion.md)) に、決定事項は簡易 ADR ([261217-default-read-only-lightadr.md](261217-default-read-only-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261217-default-read-only`

検討用 Markdown の版: 2

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. `--read-only` の仕様と実装 (`cmd/backscratcher/main.go`、`internal/policy`、`internal/transfer/target.go`)、入れ替えの手順 (`docs/ja/operations.md`、`deploy.sh`) の調査、決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261217-default-read-only-discussion.md#q-001-推進体制と委譲方針)〜[Q-008](261217-default-read-only-discussion.md#q-008-backscratcher-の配置入れ替え削除の経路)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1 の Q-003 への対話の補足を記録し、版 2 で Q-008 を追加)
    - ✅ 1.4. 回答検証、簡易 ADR (`lightadr.md`) 反映 (`LADR-002`〜`LADR-006`)、WBS 見直し
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261217-default-read-only-design.md](261217-default-read-only-design.md)) の作成
    - ✅ 3.2. 受入条件と整合性の確認
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート。2026-12-17 19:31 承認)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 (この案件の記録) の PR 作成・CI 確認・`main` へのマージ (PR #346)
    - ✅ 4.2. 既定の反転の実装 (接続先の起動オプション、ポリシー、案内とエラーの文言) と単体テスト
    - ✅ 4.3. 正本ドキュメント (`docs/ja/`、`docs/en/`)、`SKILL.md`、埋め込みヘルプへの反映
    - ✅ 4.4. 局所テストと機械的検証
    - ✅ 4.5. 実装 PR の CI 確認・`main` へのマージ、受入条件への適合確認 (PR #350)
    - ✅ 4.6. 簡易 ADR (`lightadr.md`) の最終確認と残課題一覧 (`backlog.md`) の再構築と整理 (残課題は「反映と検証の記録」に記載)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 成果物の承認の受付 (第 3 ゲート・終了処理。2026-12-17 21:54 承認。不安定なテスト (`TestLogQueryFirstPageHasNewest`) の対策のマージ後にリリース)

## 対象と参照資料

対象成果物: `cmd/backscratcher/main.go` (起動オプション)、`internal/policy/`、`internal/tools/` と `internal/transfer/` (案内とエラーの文言)、`docs/ja/`・`docs/en/` (`reference.md`、`operations.md`、`user-guide.md`、`client.md` ほか)、`.agents/skills/backscratcher-connect/SKILL.md`、埋め込みヘルプ

今回の対象範囲: 接続先の `backscratcher` を既定で読み取り専用にし、オプションの明示で書き込みを有効にすること。`backscratcher` の初期配置、入れ替え、削除は既定でも許すこと ([LADR-001](261217-default-read-only-lightadr.md#ladr-001-案件の起点と要求))

書き込み可能な検討文書: この文書、検討用 Markdown ([261217-default-read-only-discussion.md](261217-default-read-only-discussion.md))、簡易 ADR ([261217-default-read-only-lightadr.md](261217-default-read-only-lightadr.md))、残課題一覧 (`261217-default-read-only-backlog.md`、必要時)

参照資料と版: `main` (`0b09d91`、リリース `v20261217.0.1`)、[docs/ja/reference.md](../../ja/reference.md) の読み取り専用の節、[docs/ja/operations.md](../../ja/operations.md) の更新の節、並行の案件 `261217-channel-compression`

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | ユーザーの指示 ([LADR-001](261217-default-read-only-lightadr.md#ladr-001-案件の起点と要求)) |
| 範囲・境界 | 確認済み | [Q-008](261217-default-read-only-discussion.md#q-008-backscratcher-の配置入れ替え削除の経路)、[Q-003](261217-default-read-only-discussion.md#q-003-backscratcher-の入れ替えのみ許容の意味)、[Q-007](261217-default-read-only-discussion.md#q-007-手元側-bridge-の書き込みの扱い) |
| 入力・根拠 | 確認済み | 参照資料と版のとおり |
| 整合性・依存関係 | 確認済み | [Q-004](261217-default-read-only-discussion.md#q-004-書き込みを有効にするオプションの名前)、[Q-005](261217-default-read-only-discussion.md#q-005-既存の---read-only-の扱い) |
| 実現性・例外 | 確認済み | [Q-006](261217-default-read-only-discussion.md#q-006-既存の利用者への周知) |
| 受入条件・検証 | 確認済み | [Q-001](261217-default-read-only-discussion.md#q-001-推進体制と委譲方針)、[Q-002](261217-default-read-only-discussion.md#q-002-検証範囲とリリース方針) |

## 質問一覧

各 Q の本文は検討用 Markdown ([261217-default-read-only-discussion.md](261217-default-read-only-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261217-default-read-only-discussion.md#q-001-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | なし | [LADR-002](261217-default-read-only-lightadr.md#ladr-002-推進体制と委譲方針) |
| [Q-002](261217-default-read-only-discussion.md#q-002-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | なし | [LADR-003](261217-default-read-only-lightadr.md#ladr-003-検証範囲とリリース方針) |
| [Q-003](261217-default-read-only-discussion.md#q-003-backscratcher-の入れ替えのみ許容の意味) | 「backscratcher の入れ替えのみ許容」の意味 | 解決済み | Q-007, Q-008 | [LADR-004](261217-default-read-only-lightadr.md#ladr-004-配置と入れ替えと削除の経路) |
| [Q-004](261217-default-read-only-discussion.md#q-004-書き込みを有効にするオプションの名前) | 書き込みを有効にするオプションの名前 | 解決済み | Q-005, Q-006 | [LADR-005](261217-default-read-only-lightadr.md#ladr-005-書き込みのオプションと既存の---read-only) |
| [Q-005](261217-default-read-only-discussion.md#q-005-既存の---read-only-の扱い) | 既存の `--read-only` の扱い | 解決済み | Q-004 | [LADR-005](261217-default-read-only-lightadr.md#ladr-005-書き込みのオプションと既存の---read-only) |
| [Q-006](261217-default-read-only-discussion.md#q-006-既存の利用者への周知) | 既存の利用者への周知 | 解決済み | Q-004 | [LADR-006](261217-default-read-only-lightadr.md#ladr-006-既存の利用者への周知) |
| [Q-007](261217-default-read-only-discussion.md#q-007-手元側-bridge-の書き込みの扱い) | 手元側 (bridge) の書き込みの扱い | 解決済み | Q-003 | [LADR-004](261217-default-read-only-lightadr.md#ladr-004-配置と入れ替えと削除の経路) |
| [Q-008](261217-default-read-only-discussion.md#q-008-backscratcher-の配置入れ替え削除の経路) | backscratcher の配置・入れ替え・削除の経路 | 解決済み | Q-003 | [LADR-004](261217-default-read-only-lightadr.md#ladr-004-配置と入れ替えと削除の経路) |

## 対象成果物と合意版

最終仕様の設計書: `261217-default-read-only-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (2026-12-17 19:13 自動通過)

最終仕様の合意版 (第 2 ゲート): [261217-default-read-only-design.md](261217-default-read-only-design.md) (2026-12-17 19:31 承認)

更新予定の成果物: `cmd/backscratcher/`、`internal/policy/`、`internal/tools/`、`internal/transfer/`、`docs/ja/`・`docs/en/`、`README.md`、`.agents/skills/*/SKILL.md`、埋め込みヘルプ ([最終仕様](261217-default-read-only-design.md#ドキュメントの更新))

受入条件: [最終仕様の受入条件](261217-default-read-only-design.md#受入条件) のとおり

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-17 12:32 | 案件の開始・WBS 1.1〜1.2 完了 | ユーザーより新しい案件の指示 (「もう 1 つ、デフォルトは read-only とし、backscratcher の入れ替えのみ許容して、オプションで明示することで書き込みを可能とするようにしたい。…」) を受領し、`LADR-001` を作成。`--read-only` の仕様と実装、`transfer_push` の拒否、入れ替えの手順 (`deploy.sh` は MCP を使わず SSH で直接配置) を調べ、確認項目 (Q-001〜Q-007) を 1 つの版にまとめて作成。並行の案件 `261217-channel-compression` は回答待ち |
| 2026-12-17 12:34 | 補足の受領・版 2 | ユーザーより Q-003 への補足 (「backscratcher は初期配置や削除も許容」) を受領。`LADR-001` の許す操作に初期配置と削除を加え、Q-003 に補足を記録して未解決とし、経路 (スクリプトか MCP のツールか) を確かめる Q-008 を追加 |
| 2026-12-17 19:13 | 回答の記録・第 1 ゲート自動通過・最終仕様の作成 | 19:10 にユーザーより「書いた」の通知。Q-001〜Q-008 の回答を記録 (Q-003 は A で Q-008 の A と一致、Q-004 は B: `--allow-write`、Q-005 は C: `--read-only` の廃止)。矛盾はなく、`LADR-002`〜`LADR-006` を作成して第 1 ゲートを自動通過。最終仕様 (`design.md`) を作成し、第 2 ゲートの承認を依頼 |
| 2026-12-17 19:31 | 第 2 ゲート承認・作業の着手 | ユーザーより「261217-channel-compression, 261217-default-read-only を承認します。作業に着手してください。」を受領。計画文書の PR (WBS 4.1) に着手 |
| 2026-12-17 19:34 | 計画文書の PR・実装の委譲 | 計画文書の PR #346 を作成。WBS 4.2〜4.3 を worktree `wt-26ro` (ブランチ `feat/default-read-only`) で `kiro-cli` (`auto`) に委譲。19:34 にユーザーより「小さい作業は、codex の GPT-6.3-Astra (effort は基本は low。必要に応じて Medium) に委譲してください。5 時間リミットに注意。」を受領し、レビューでの手直しなどの小さい作業は `codex` に委譲する |
| 2026-12-17 20:19 | 計画文書のマージ・実装の完了とレビュー | PR #346 を `main` へマージ。`kiro-cli` の実装 (WBS 4.2〜4.3) が完了し、レビューに着手。レビューで、`--read-only` で始まる別の名前 (`--read-onlyx` など) も廃止のエラーになる不具合を見つけ、手直しを `codex` (`gpt-6.3-astra`、low) に委譲 |
| 2026-12-17 21:49 | 実装 PR のマージ・第 3 ゲートの依頼 | 実装 PR #350 を CI 全 14 ジョブ通過後に `main` へマージ。反映と検証の記録を作成し、成果物の承認を依頼 |
| 2026-12-17 21:54 | 第 3 ゲート承認・完了 | ユーザーより「261217-default-read-only の成果を承認します。不安定なテスト完了時にリリースする。」を受領。不安定なテスト (`TestLogQueryFirstPageHasNewest`) の対策のマージ後にリリース。記録を `docs/prompts/past/` へ移して完了 |

## 反映と検証の記録

| 項目 | 対応箇所 | 検証 |
| --- | --- | --- |
| 既定の読み取り専用、`--allow-write`、`--read-only` の廃止 (起動を止めるエラー、名前の完全一致) | `cmd/backscratcher/main.go`、`internal/policy`、`internal/server`、`internal/transfer` (PR #350) | 単体テスト、`make check`、`go test -race`、CI 全 14 ジョブ |
| スキルのテストと計測のスクリプト | `.agents/skills/backscratcher-connect/tests/` の Docker、kubectl、SSH、SSH 経由の Windows のテスト、`scripts/measure-forward-share.sh` (書き込みのツールを使う起動にだけ `--allow-write`) | ローカル (Docker、SSH、musl の名前解決) と CI (Windows、Kubernetes を含む) |
| 文書 | README、`docs/ja`・`docs/en` (reference.md、operations.md など)、`SKILL.md`、埋め込みヘルプ | `go test ./internal/doclinks/`、CI。`--read-only` が残るのは operations.md の廃止のエラーと対処の説明だけ |

レビューでの手直し: `--read-only` の判定を名前の完全一致に (`codex`)。CI で、書き込みのツールを使うスキルのテストが `--allow-write` なしで接続先を起動していたため失敗し、テストを直した (`codex`)。code-server、VS Code Remote - SSH、`--init-command` のスキルの例に `--allow-write` を追加。

未完了・残課題:

- リリースは第 3 ゲートで、不安定なテストの対策のマージ後に行うと決定。ノートには互換性のない変更 (既定の反転、`--read-only` の廃止) と移行の手順 (書き込みのツールを使う登録に `--allow-write` を足す、`--read-only` を消す) を書く。
