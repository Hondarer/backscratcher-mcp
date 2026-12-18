<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-17 21:54:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
下流文書: `261217-channel-compression-discussion.md`、`261217-channel-compression-lightadr.md`、`261217-channel-compression-design.md`、`261217-channel-compression-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261217 チャネルの圧縮 全体管理

ファイル名: `261217-channel-compression-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261217-channel-compression-discussion.md](261217-channel-compression-discussion.md)) に、決定事項は簡易 ADR ([261217-channel-compression-lightadr.md](261217-channel-compression-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261217-channel-compression`

検討用 Markdown の版: 1

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. チャネルのプロトコル (`internal/channel` のフレーム、`HELLO`、送信中の量と公平な分配) と依存 (`go.mod`) の調査、決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261217-channel-compression-discussion.md#q-001-推進体制と委譲方針)〜[Q-012](261217-channel-compression-discussion.md#q-012-圧縮の状態の表示)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録
    - ✅ 1.4. 回答検証、簡易 ADR (`lightadr.md`) 反映 (`LADR-002`〜`LADR-007`)、WBS 見直し
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261217-channel-compression-design.md](261217-channel-compression-design.md)) の作成
    - ✅ 3.2. 受入条件と整合性の確認
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート。2026-12-17 19:31 承認)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 (この案件の記録) の PR 作成・CI 確認・`main` へのマージ (PR #346)
    - ✅ 4.2. チャネルの圧縮の実装 (`internal/channel`、`bridge` と接続先のオプション) と単体テスト
    - ✅ 4.3. 正本ドキュメント (`docs/ja/`、`docs/en/`) と埋め込みヘルプへの反映
    - ✅ 4.4. 局所テスト、機械的検証、計測 (Q-002 の回答による)
    - ✅ 4.5. 実装 PR の CI 確認・`main` へのマージ、受入条件への適合確認 (PR #351)
    - ✅ 4.6. 簡易 ADR (`lightadr.md`) の最終確認と残課題一覧 (`backlog.md`) の再構築と整理 (残課題は「反映と検証の記録」に記載)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 成果物の承認の受付 (第 3 ゲート・終了処理。2026-12-17 21:54 承認。既定で圧縮を有効のまま (Q-007 B) とし、不安定なテストの対策のマージ後に `261217-default-read-only` と同じリリースに含める)

## 対象と参照資料

対象成果物: `internal/channel/` (フレームの圧縮と `HELLO` の交渉)、`internal/bridge/` と接続先の起動オプション (`internal/server/` などの該当箇所)、`backscratcher session status`、`docs/ja/`・`docs/en/` (`client.md`、`reference.md`、`development.md` ほか) と埋め込みヘルプ

今回の対象範囲: `bridge` と接続先の `backscratcher` のあいだのチャネルで、SSH の圧縮によらず、両端で圧縮を制御できるようにすること ([LADR-001](261217-channel-compression-lightadr.md#ladr-001-案件の起点と要求))

書き込み可能な検討文書: この文書、検討用 Markdown ([261217-channel-compression-discussion.md](261217-channel-compression-discussion.md))、簡易 ADR ([261217-channel-compression-lightadr.md](261217-channel-compression-lightadr.md))、残課題一覧 (`261217-channel-compression-backlog.md`、必要時)

参照資料と版: `main` (`0b09d91`、リリース `v20261217.0.1`)、`internal/channel/wire.go`・`hello.go`・`protocol.go`・`options.go`・`channel.go`、[docs/ja/development.md](../../ja/development.md) のチャネルの説明、[docs/ja/client.md](../../ja/client.md) の `bridge` のオプション

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | ユーザーの指示 ([LADR-001](261217-channel-compression-lightadr.md#ladr-001-案件の起点と要求)) |
| 範囲・境界 | 確認済み | [Q-005](261217-channel-compression-discussion.md#q-005-圧縮するフレームの種類)、[Q-006](261217-channel-compression-discussion.md#q-006-圧縮の有無を決める仕組み)、[Q-012](261217-channel-compression-discussion.md#q-012-圧縮の状態の表示) |
| 入力・根拠 | 確認済み | 参照資料と版のとおり |
| 整合性・依存関係 | 確認済み | [Q-003](261217-channel-compression-discussion.md#q-003-圧縮の単位)、[Q-004](261217-channel-compression-discussion.md#q-004-圧縮の方式)、[Q-008](261217-channel-compression-discussion.md#q-008-旧版との互換の保ち方)、[Q-009](261217-channel-compression-discussion.md#q-009-送信中の量と公平な分配の数え方) |
| 実現性・例外 | 確認済み | [Q-007](261217-channel-compression-discussion.md#q-007-圧縮の既定値)、[Q-010](261217-channel-compression-discussion.md#q-010-圧縮に伴う安全性の扱い)、[Q-011](261217-channel-compression-discussion.md#q-011-圧縮の強さと小さなフレームの扱い) |
| 受入条件・検証 | 確認済み | [Q-001](261217-channel-compression-discussion.md#q-001-推進体制と委譲方針)、[Q-002](261217-channel-compression-discussion.md#q-002-検証範囲とリリース方針) |

## 質問一覧

各 Q の本文は検討用 Markdown ([261217-channel-compression-discussion.md](261217-channel-compression-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261217-channel-compression-discussion.md#q-001-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | なし | [LADR-002](261217-channel-compression-lightadr.md#ladr-002-推進体制と委譲方針) |
| [Q-002](261217-channel-compression-discussion.md#q-002-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | なし | [LADR-003](261217-channel-compression-lightadr.md#ladr-003-検証範囲とリリース方針) |
| [Q-003](261217-channel-compression-discussion.md#q-003-圧縮の単位) | 圧縮の単位 | 解決済み | Q-005, Q-010 | [LADR-004](261217-channel-compression-lightadr.md#ladr-004-圧縮の形式と対象) |
| [Q-004](261217-channel-compression-discussion.md#q-004-圧縮の方式) | 圧縮の方式 | 解決済み | なし | [LADR-004](261217-channel-compression-lightadr.md#ladr-004-圧縮の形式と対象) |
| [Q-005](261217-channel-compression-discussion.md#q-005-圧縮するフレームの種類) | 圧縮するフレームの種類 | 解決済み | Q-003, Q-011 | [LADR-004](261217-channel-compression-lightadr.md#ladr-004-圧縮の形式と対象) |
| [Q-006](261217-channel-compression-discussion.md#q-006-圧縮の有無を決める仕組み) | 圧縮の有無を決める仕組み | 解決済み | Q-007, Q-008 | [LADR-005](261217-channel-compression-lightadr.md#ladr-005-圧縮の制御と既定値とレベル) |
| [Q-007](261217-channel-compression-discussion.md#q-007-圧縮の既定値) | 圧縮の既定値 | 解決済み | なし | [LADR-005](261217-channel-compression-lightadr.md#ladr-005-圧縮の制御と既定値とレベル) |
| [Q-008](261217-channel-compression-discussion.md#q-008-旧版との互換の保ち方) | 旧版との互換の保ち方 | 解決済み | Q-012 | [LADR-006](261217-channel-compression-lightadr.md#ladr-006-旧版との互換と量の数え方) |
| [Q-009](261217-channel-compression-discussion.md#q-009-送信中の量と公平な分配の数え方) | 送信中の量と公平な分配の数え方 | 解決済み | なし | [LADR-006](261217-channel-compression-lightadr.md#ladr-006-旧版との互換と量の数え方) |
| [Q-010](261217-channel-compression-discussion.md#q-010-圧縮に伴う安全性の扱い) | 圧縮に伴う安全性の扱い | 解決済み | Q-003 | [LADR-004](261217-channel-compression-lightadr.md#ladr-004-圧縮の形式と対象) |
| [Q-011](261217-channel-compression-discussion.md#q-011-圧縮の強さと小さなフレームの扱い) | 圧縮の強さと小さなフレームの扱い | 解決済み | なし | [LADR-005](261217-channel-compression-lightadr.md#ladr-005-圧縮の制御と既定値とレベル) |
| [Q-012](261217-channel-compression-discussion.md#q-012-圧縮の状態の表示) | 圧縮の状態の表示 | 解決済み | Q-008 | [LADR-007](261217-channel-compression-lightadr.md#ladr-007-圧縮の状態の表示) |

## 対象成果物と合意版

最終仕様の設計書: `261217-channel-compression-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 1 (2026-12-17 19:12 自動通過)

最終仕様の合意版 (第 2 ゲート): [261217-channel-compression-design.md](261217-channel-compression-design.md) (2026-12-17 19:31 承認)

更新予定の成果物: `internal/channel/`、`internal/bridge/`、`cmd/backscratcher/`、`internal/session/`、`docs/ja/`・`docs/en/` の `client.md`・`reference.md`・`development.md`、埋め込みヘルプ ([最終仕様](261217-channel-compression-design.md#ドキュメントの更新))

受入条件: [最終仕様の受入条件](261217-channel-compression-design.md#受入条件) のとおり

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-17 11:45 | 案件の開始・WBS 1.1〜1.2 完了 | ユーザーの質問 (「内部プロトコルで、ペイロードの圧縮には対応していますか?」) に、チャネルには圧縮がなく、SSH の圧縮は利用者の SSH の設定次第であることを回答。続いてユーザーより新しい案件の指示 (「新たな案件として開始。ssh 経路の圧縮によらず、エンドポイント同士で圧縮を制御できるように。」) を受領し、`LADR-001` を作成。フレームの形式、`HELLO` の交渉 (知らない機能名は拒否、知らない JSON の項目は無視)、送信中の量と公平な分配の数え方、既存の依存 (`klauspost/compress`) を調べ、確認項目 (Q-001〜Q-012) を 1 つの版にまとめて作成 |
| 2026-12-17 19:12 | 回答の記録・第 1 ゲート自動通過・最終仕様の作成 | 19:06 にユーザーより「回答済」の通知。Q-001〜Q-012 の回答を記録 (Q-007 と Q-011 は推奨と異なる B: 既定で有効、`bridge` でレベルを選べる)。矛盾はなく、`LADR-002`〜`LADR-007` を作成して第 1 ゲートを自動通過。最終仕様 (`design.md`) を作成し、第 2 ゲートの承認を依頼 |
| 2026-12-17 19:31 | 第 2 ゲート承認・作業の着手 | ユーザーより「261217-channel-compression, 261217-default-read-only を承認します。作業に着手してください。」を受領。計画文書の PR (WBS 4.1) に着手 |
| 2026-12-17 19:34 | 計画文書の PR・実装の委譲 | 計画文書の PR #346 を作成。WBS 4.2〜4.3 を worktree `wt-26cc` (ブランチ `feat/channel-compression`) で `kiro-cli` (`auto`) に委譲。19:34 にユーザーより「小さい作業は、codex の GPT-6.3-Astra (effort は基本は low。必要に応じて Medium) に委譲してください。5 時間リミットに注意。」を受領し、レビューでの手直しなどの小さい作業は `codex` に委譲する |
| 2026-12-17 20:19 | 計画文書のマージ・実装の完了とレビュー | PR #346 を `main` へマージ。`kiro-cli` の実装 (WBS 4.2〜4.3) が完了し、レビューに着手。圧縮器の窓の大きさを絞る手直しを `codex` (`gpt-6.3-astra`、low) に委譲。計測では、回線を絞らない場合に圧縮の CPU が上限になり、テキストの転送が圧縮なしの毎秒 1 GiB 超から `default` で毎秒約 78 MiB に下がった (遅い回線 (毎秒 1 MiB) では時間が約 4 分の 1)。既定で有効 (Q-007 B) の扱いは第 3 ゲートで改めて判断を依頼する |
| 2026-12-17 21:49 | 実装 PR のマージ・第 3 ゲートの依頼 | 実装 PR #351 を CI 全 14 ジョブ通過後に `main` へマージ。反映と検証の記録を作成し、成果物の承認を依頼 |
| 2026-12-17 21:54 | 第 3 ゲート承認・完了 | ユーザーより「261217-channel-compression の成果も承認します。既定で圧縮は有効としてください。」を受領。既定で圧縮を有効のまま (Q-007 B) とし、不安定なテストの対策のマージ後に `261217-default-read-only` と同じリリースに含める。記録を `docs/prompts/past/` へ移して完了 |

## 反映と検証の記録

| 項目 | 対応箇所 | 検証 |
| --- | --- | --- |
| フレームごとの zstd 圧縮、`HELLO` の交渉、`--compress`、`--no-compress`、`session status` の `compression` | `internal/channel/compress.go` ほか、`internal/bridge`、`internal/session`、`cmd/backscratcher` (PR #351) | 単体テスト (交渉、旧版の相手、受信検査、窓とメーターの数え方)、実プロセス間の交渉、`make check`、`go test -race`、CI 全 14 ジョブ |
| 計測 | [docs/ja/client.md](../../ja/client.md)、`docs/en/client.md`、`scripts/measure-forward-share.sh` | WSL2 (Linux 6.18、amd64、Xeon Gold 6254、Go 1.27.5)。遅い回線 (毎秒 1 MiB) でテキストの時間が約 4 分の 1、16 MiB の乱数とテキストのポート転送で 37.7 秒 → 21.0 秒。抑えない回線ではテキストが圧縮なし毎秒 1 GiB 超、`default` 毎秒約 78 MiB (CPU が上限)。各条件 1 回 |
| 文書 | `docs/ja`・`docs/en` の client.md、reference.md、development.md、埋め込みヘルプ | `go test ./internal/doclinks/`、CI |

レビューでの手直し: 圧縮器の窓を、1 回に圧縮する最大の大きさ (`splitSize`、64 KiB) に限定 (`codex`)。

未完了・残課題:

- 既定で有効 (Q-007 B) のままにするかは、第 3 ゲートで有効のままと決定。抑えない回線では圧縮の CPU が上限になり、テキストの転送が遅くなる (文書に `--compress off` の使い分けを記載)。
- Windows、macOS、arm64 での実行と計測は未検証 (文書に「未検証」と記載)。計測は各条件 1 回で、ばらつきを見ていない。
