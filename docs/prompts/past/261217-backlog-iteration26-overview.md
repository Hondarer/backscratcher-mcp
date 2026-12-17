<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-17 20:18:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
下流文書: `261217-backlog-iteration26-discussion.md`、`261217-backlog-iteration26-lightadr.md`、`261217-backlog-iteration26-design.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261217 残課題対策 26 全体管理

ファイル名: `261217-backlog-iteration26-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261217-backlog-iteration26-discussion.md](261217-backlog-iteration26-discussion.md)) に、決定事項は簡易 ADR ([261217-backlog-iteration26-lightadr.md](261217-backlog-iteration26-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261217-backlog-iteration26`

検討用 Markdown の版: 1

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. `BL-063` の記録、先行案件 `261213-backlog-iteration12` の検証の手順、手元の環境 (WSLg、Podman のイメージ) の調査、決定 `LADR-001` の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261217-backlog-iteration26-discussion.md#q-001-推進体制と役割の分担)〜[Q-006](261217-backlog-iteration26-discussion.md#q-006-結果の扱いとリリース)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録
    - ✅ 1.4. 回答検証、簡易 ADR (`lightadr.md`) 反映 (`LADR-002`〜`LADR-005`)、WBS 見直し
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261217-backlog-iteration26-design.md](261217-backlog-iteration26-design.md)) の作成
    - ✅ 3.2. 受入条件と整合性の確認
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート。2026-12-17 19:35 承認)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 (この案件の記録) の PR 作成・CI 確認・`main` へのマージ (PR #346)
    - ✅ 4.2. 環境の準備 (クライアント、接続先、1.134.0 の配置)
    - ✅ 4.3. 利用者による画面の通知の確認と操作、状態の記録
    - ✅ 4.4. 正本ドキュメント (`docs/ja/`、`docs/en/`) への反映と PR の CI 確認・`main` へのマージ (PR #347)
    - ✅ 4.5. 環境の後片付け、簡易 ADR の最終確認と対策元残課題一覧の更新
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 成果物の承認の受付 (第 3 ゲート・終了処理。2026-12-17 20:18 承認。リリースなし)

## 対象と参照資料

対象成果物: `docs/ja/vscode-remote-ssh.md`、`docs/en/vscode-remote-ssh.md` (検証済みの範囲、必要なら「版の固定」の節)、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の `BL-063`

今回の対象範囲: `BL-063` (VS Code 版の更新要求におけるクライアント画面通知の確認) ([LADR-001](261217-backlog-iteration26-lightadr.md#ladr-001-案件の起点と対象))

書き込み可能な検討文書: この文書、検討用 Markdown ([261217-backlog-iteration26-discussion.md](261217-backlog-iteration26-discussion.md))、簡易 ADR ([261217-backlog-iteration26-lightadr.md](261217-backlog-iteration26-lightadr.md))、対策元残課題一覧の `BL-063`

参照資料と版: `main` (`0b09d91`、リリース `v20261217.0.1`)、[261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md#bl-063-vs-code-版の更新要求におけるクライアント画面通知の確認)、[261213-backlog-iteration12-design.md](../past/261213-backlog-iteration12-design.md)、[docs/ja/vscode-remote-ssh.md](../../ja/vscode-remote-ssh.md)

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | ユーザーの指示 ([LADR-001](261217-backlog-iteration26-lightadr.md#ladr-001-案件の起点と対象)) |
| 範囲・境界 | 確認済み | [Q-005](261217-backlog-iteration26-discussion.md#q-005-確認する構成)、[Q-006](261217-backlog-iteration26-discussion.md#q-006-結果の扱いとリリース) |
| 入力・根拠 | 確認済み | 参照資料と版のとおり |
| 整合性・依存関係 | 確認済み | [Q-002](261217-backlog-iteration26-discussion.md#q-002-クライアントの-vs-code)、[Q-003](261217-backlog-iteration26-discussion.md#q-003-クライアントの版)、[Q-004](261217-backlog-iteration26-discussion.md#q-004-接続先の環境) |
| 実現性・例外 | 確認済み | [Q-006](261217-backlog-iteration26-discussion.md#q-006-結果の扱いとリリース) (想定と違った場合) |
| 受入条件・検証 | 確認済み | [Q-001](261217-backlog-iteration26-discussion.md#q-001-推進体制と役割の分担)、[Q-006](261217-backlog-iteration26-discussion.md#q-006-結果の扱いとリリース) |

## 質問一覧

各 Q の本文は検討用 Markdown ([261217-backlog-iteration26-discussion.md](261217-backlog-iteration26-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261217-backlog-iteration26-discussion.md#q-001-推進体制と役割の分担) | 推進体制と役割の分担 | 解決済み | なし | [LADR-002](261217-backlog-iteration26-lightadr.md#ladr-002-推進体制と役割の分担) |
| [Q-002](261217-backlog-iteration26-discussion.md#q-002-クライアントの-vs-code) | クライアントの VS Code | 解決済み | Q-003 | [LADR-003](261217-backlog-iteration26-lightadr.md#ladr-003-確認の環境) |
| [Q-003](261217-backlog-iteration26-discussion.md#q-003-クライアントの版) | クライアントの版 | 解決済み | Q-002 | [LADR-003](261217-backlog-iteration26-lightadr.md#ladr-003-確認の環境) |
| [Q-004](261217-backlog-iteration26-discussion.md#q-004-接続先の環境) | 接続先の環境 | 解決済み | なし | [LADR-003](261217-backlog-iteration26-lightadr.md#ladr-003-確認の環境) |
| [Q-005](261217-backlog-iteration26-discussion.md#q-005-確認する構成) | 確認する構成 | 解決済み | なし | [LADR-004](261217-backlog-iteration26-lightadr.md#ladr-004-確認する構成) |
| [Q-006](261217-backlog-iteration26-discussion.md#q-006-結果の扱いとリリース) | 結果の扱いとリリース | 解決済み | なし | [LADR-005](261217-backlog-iteration26-lightadr.md#ladr-005-結果の扱いとリリース) |

## 対象成果物と合意版

最終仕様の設計書: `261217-backlog-iteration26-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 1 (2026-12-17 19:34 自動通過)

最終仕様の合意版 (第 2 ゲート): [261217-backlog-iteration26-design.md](261217-backlog-iteration26-design.md) (2026-12-17 19:35 承認)

更新予定の成果物: `docs/ja/vscode-remote-ssh.md`、`docs/en/vscode-remote-ssh.md` ([最終仕様](261217-backlog-iteration26-design.md#6-文書の変更))

受入条件: [最終仕様の受入条件](261217-backlog-iteration26-design.md#7-受入条件) のとおり

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-17 19:14 | 案件の開始・WBS 1.1〜1.2 完了 | ユーザーより「ユーザーが対応可能になったので、BL-063 を進めたい。」(19:06) を受領し、`LADR-001` を作成。`BL-063` の記録、先行案件 `261213-backlog-iteration12` の検証の手順、手元の WSLg と Podman のイメージを調べ、確認項目 (Q-001〜Q-006) を作成 |
| 2026-12-17 19:34 | 回答の記録・第 1 ゲート自動通過・最終仕様の作成 | 19:32 にユーザーより「書いた」の通知。Q-001〜Q-006 はすべて推奨の A。着手の時点の最新の stable が 1.151.0 であることと、1.134.0 の CLI を取得できることを確かめ、`LADR-002`〜`LADR-005` を作成して第 1 ゲートを自動通過。最終仕様 (`design.md`) を作成し、第 2 ゲートの承認を依頼。19:34 のユーザーの指示 (小さい作業は `codex` の `gpt-6.3-astra` へ委譲) は、本案件では Q-001 の回答 (委譲しない) を優先 |
| 2026-12-17 19:35 | 第 2 ゲート承認・作業の着手 | ユーザーより「261217-backlog-iteration26 を承認します。」を受領。計画文書は PR #346 に含めて反映し、並行して環境の準備 (WBS 4.2) に着手 |
| 2026-12-17 19:42 | 環境の準備の完了 (WBS 4.2) | 1.151.0 のソースで、クライアントの示す版が `1.0.0`・`0.10.0`・`0.9.0` (複数のチャットの提供元が有効なら `1.2.0` も) で、1.134.0 の agent host (`0.8.0`、`0.x` は minor まで一致する版だけ) と合わないことを確認。1.151.0 の CLI に `VSCODE_CLI_INITIAL_AH_VERSION` があり、1.134.0 のサーバーに agent host があることを確認。`--network none` のコンテナー 2 つ (`bs-it26-off`、`bs-it26-on`) を `podman exec` 経由のセッションで接続し、両方の版を `place.sh` で配置して、1.151.0 のラッパーを 1.134.0 に固定。ON はクライアント経由 HTTP プロキシで更新の取得先を許可。作業用の鍵と SSH の設定を作り、`~/.ssh/config` の先頭に目印付きの `Include` を一時的に追加。クライアント 1.151.0 を専用のプロファイルで起動 |
| 2026-12-17 19:50 | 画面の確認の完了 (WBS 4.3) | ユーザーの操作と画面の写しで確認。両構成で、Agents ウィンドウの接続は失敗し、通知 `Cannot connect to <HOST>: Client offered protocol versions [1.0.0, 0.10.0, 0.9.0], none of which are compatible with this server's version 0.8.0 (server accepts ^0.8.0).` と「Update Server」「Show Options」が出た。OFF: 「Update Server」の後に `Updating it26-off...`、agent host のログに更新の確認の失敗、1.134.0 のまま、画面は `it26-off is already on the latest version.` で接続できず (接続し直しても同じ)。ON: `Updating it26-on...: Restarting in 2s...` の後に 1.151.0 のサーバーへ移り (`lru.json` の先頭も 1.151.0、`status.sh` は終了コード 0)、接続先の一覧で `it26-on` は「Connected」、`it26-off` は「Update required」。「Show Options」の内容は確かめていない |
| 2026-12-17 19:53 | 文書の反映・後片付け (WBS 4.4〜4.5) | `docs/ja/vscode-remote-ssh.md`・`docs/en/vscode-remote-ssh.md` の「版の固定」の節に通知と「Update Server」の振る舞いを加え、検証済みの範囲の行を追加 (PR #347)。クライアント、セッション、コンテナーを止めて削除し、`~/.ssh/config` を控えから戻し、取得した配布物を削除 |
| 2026-12-17 20:11 | 文書の PR のマージ・第 3 ゲートの依頼 | PR #346 (計画文書) と PR #347 (文書、CI 全 14 ジョブ通過) を `main` へマージ。対策元残課題一覧の `BL-063` を対応済とし、成果物の承認を依頼 |
| 2026-12-17 20:18 | 第 3 ゲート承認・完了 | ユーザーより「261217-backlog-iteration26 の成果物を承認します。」を受領。記録を `docs/prompts/past/` へ移して完了 (リリースなし) |

## 反映と検証の記録

| 項目 | 対応箇所 | 検証 |
| --- | --- | --- |
| 画面の通知と「Update Server」の振る舞い | [docs/ja/vscode-remote-ssh.md](../../ja/vscode-remote-ssh.md)、`docs/en/vscode-remote-ssh.md` の「版の固定」と検証済みの範囲 (PR #347) | 実機 (WSLg の Linux 版 VS Code 1.151.0、Oracle Linux 10 のコンテナー 2 つ)、CI 全 14 ジョブ |

未完了: 「Show Options」の内容は確かめていません (文書に「未検証」と記載)。
