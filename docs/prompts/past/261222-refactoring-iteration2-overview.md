<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-22 15:04:13 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53Q5mrPWqKn1DY9c5Xs
稼働 OS: Linux (WSL)
上流文書: `261221-refactoring-iteration1-backlog.md` (対策元)
下流文書: `261222-refactoring-iteration2-discussion.md`、`261222-refactoring-iteration2-lightadr.md`、`261222-refactoring-iteration2-design.md`、`261222-refactoring-iteration2-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261222 コード調査残課題対策 2 全体管理

## 案件の識別

検討 ID: `261222-refactoring-iteration2`

検討用 Markdown の版: 2

状態: 完了 (リリースは、この記録のマージ後に `main` から公開)

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元の 4 件の読解、過去の残課題一覧に引き継ぎ漏れがないことの確認、コードの調査と実測、対策元の状態の更新 (検討中)
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261222-refactoring-iteration2-discussion.md#q-001-bl-001-転送を使えないときのエラーの文)〜[Q-006](261222-refactoring-iteration2-discussion.md#q-006-リリースの扱い)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 2。Q-004 は B、ほかは A)
    - ✅ 1.4. 回答検証、簡易 ADR (`lightadr.md`) 反映 (`LADR-003`〜`LADR-008`)、WBS 見直し
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261222-refactoring-iteration2-design.md](261222-refactoring-iteration2-design.md)) の作成
    - ✅ 3.2. 受入条件と整合性の確認、対策元の状態の更新 (対応中)
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. BL-001 転送のエラー (`internal/bridge/transfer.go`)。[#368](https://github.com/Hondarer/backscratcher-mcp/pull/368) (2026-12-22 07:43 にマージ)
    - ✅ 4.2. BL-002 レジストリの取り消し (`internal/tools/registry_windows.go`)。[#369](https://github.com/Hondarer/backscratcher-mcp/pull/369) (2026-12-22 07:43 にマージ)
    - ✅ 4.3. BL-003 帯域の測定 (`internal/channel/share_test.go`)。[#371](https://github.com/Hondarer/backscratcher-mcp/pull/371) (2026-12-22 08:34 にマージ)
    - ✅ 4.4. BL-004 突然終了したときの監視用のプロセス (`internal/proc`、`internal/jobs`)。[#370](https://github.com/Hondarer/backscratcher-mcp/pull/370) (2026-12-22 08:20 にマージ)
    - ✅ 4.5. 正本ドキュメント (`docs/ja/` → `docs/en/`)・内蔵ヘルプへの永続的知見の反映
    - ✅ 4.6. 局所テストおよび機械的検証 (`make check`、CI) の実施
    - ✅ 4.7. 受入条件への適合確認
    - ✅ 4.8. 簡易 ADR (`lightadr.md`) の最終確認と対策元の更新 (対応済み)
    - ✅ 4.9. 残課題一覧 (`backlog.md`) の再構築と整理 (新しい残課題がないため作成しない)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.3. 終了処理 (記録の移動)。リリース `v20261222.0.0` (`LADR-008`) はこの記録のマージ後に公開し、結果は GitHub の Release に残す

## 対象と参照資料

対象成果物: `internal/bridge/transfer.go`、`internal/tools/registry_windows.go`、`internal/channel/share_test.go`、`internal/proc` と `internal/jobs`、関連する `docs/ja/`・`docs/en/`・`internal/tools/help/`

今回の対象範囲: [261221-refactoring-iteration1-backlog.md](261221-refactoring-iteration1-backlog.md) の 4 件 (`BL-001`〜`BL-004`)。リポジトリの未対応の残課題はこの 4 件だけです

書き込み可能な検討文書: この文書、検討用 Markdown (`discussion.md`)、簡易 ADR (`lightadr.md`)、残課題一覧 (`backlog.md`、必要時)、対策元の残課題一覧

参照資料と版: `main` (`e661b80`)、[261221-refactoring-iteration1-backlog.md](261221-refactoring-iteration1-backlog.md)、[docs/ja/development.md](../../ja/development.md)、[docs/ja/client.md](../../ja/client.md)、`AGENTS.md`

## 観点別の確認

Table: 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | 対策元の各課題の「本来あるべき姿」と、ユーザーの依頼 (`LADR-001`) |
| 範囲・境界 | 確認済み | [Q-002](261222-refactoring-iteration2-discussion.md#q-002-bl-002-レジストリの取り消しの対処の範囲)、[Q-004](261222-refactoring-iteration2-discussion.md#q-004-bl-004-突然終了した後に残るプロセスの扱い)、[Q-006](261222-refactoring-iteration2-discussion.md#q-006-リリースの扱い) |
| 入力・根拠 | 確認済み | 対策元の 4 件の事実をコード、過去のリリース、実測で確認済み |
| 整合性・依存関係 | 確認済み | [Q-001](261222-refactoring-iteration2-discussion.md#q-001-bl-001-転送を使えないときのエラーの文)、[Q-003](261222-refactoring-iteration2-discussion.md#q-003-bl-003-mcp-の負荷の数え方) |
| 実現性・例外 | 確認済み | [Q-002](261222-refactoring-iteration2-discussion.md#q-002-bl-002-レジストリの取り消しの対処の範囲)、[Q-004](261222-refactoring-iteration2-discussion.md#q-004-bl-004-突然終了した後に残るプロセスの扱い) |
| 受入条件・検証 | 確認済み | [Q-002](261222-refactoring-iteration2-discussion.md#q-002-bl-002-レジストリの取り消しの対処の範囲)、[Q-005](261222-refactoring-iteration2-discussion.md#q-005-bl-004-実測のテストの残し方) |

## 質問一覧

Table: 質問一覧

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261222-refactoring-iteration2-discussion.md#q-001-bl-001-転送を使えないときのエラーの文) | BL-001 転送を使えないときのエラーの文 | 解決済み | なし | `LADR-003` |
| [Q-002](261222-refactoring-iteration2-discussion.md#q-002-bl-002-レジストリの取り消しの対処の範囲) | BL-002 レジストリの取り消しの対処の範囲 | 解決済み | なし | `LADR-004` |
| [Q-003](261222-refactoring-iteration2-discussion.md#q-003-bl-003-mcp-の負荷の数え方) | BL-003 MCP の負荷の数え方 | 解決済み | なし | `LADR-005` |
| [Q-004](261222-refactoring-iteration2-discussion.md#q-004-bl-004-突然終了した後に残るプロセスの扱い) | BL-004 突然終了した後に残るプロセスの扱い | 解決済み | Q-005 | `LADR-006` |
| [Q-005](261222-refactoring-iteration2-discussion.md#q-005-bl-004-実測のテストの残し方) | BL-004 実測のテストの残し方 | 解決済み | Q-004 | `LADR-007` |
| [Q-006](261222-refactoring-iteration2-discussion.md#q-006-リリースの扱い) | リリースの扱い | 解決済み | なし | `LADR-008` |

## 対象成果物と合意版

最終仕様の設計書: [261222-refactoring-iteration2-design.md](261222-refactoring-iteration2-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 2

最終仕様の合意版 (第 2 ゲート): 承認済み (2026-12-22)

更新予定の成果物: 最終仕様の「永続的な知見の反映計画」と各課題の節に記載

受入条件: 最終仕様の「受入条件」の 6 項目

## 経緯

Table: 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-22 06:26 | 案件の開始 | ユーザーより「すべての残課題を消化する案件を開始して」を受領 (06:26 は最初の確認コマンドの時刻)。`LADR-001` を作成 |
| 2026-12-22 06:33 | 調査と確認項目の作成 | 対策元の前提を 3 点訂正 (BL-001 の原因は 1 つだけ、`reg_read` に再帰はない、帯域の測定は効率とバイト数をすでに出力している)。BL-004 はスクラッチの複製で実測し、残る条件を 1 つ追加で発見。検討用 Markdown の版 1 (Q-001〜Q-006) を作成 |
| 2026-12-22 06:34 | 委譲ルールの変更 | ユーザーの指示により、委譲先を Claude Code の Sonnet 5.6 と Opus 5.6 に変更 (日時は記録時)。`LADR-002` を作成 |
| 2026-12-22 06:38 | 回答の受領 | Q-001〜Q-006 の回答を受領 (検討用 Markdown の保存時刻)。Q-004 は推奨と異なる B |
| 2026-12-22 06:40 | 第 1 ゲートの通過と最終仕様の作成 | 残る懸念がないことを確認。最終仕様を作成し、対策元の 4 件を「対応中」に更新。第 2 ゲートの承認待ち |
| 2026-12-22 06:43 | 第 2 ゲートの承認と実装の開始 | ユーザーより「着手。」を受領 (日時は記録時)。4 件の実装を並行して委譲 (BL-001 は Sonnet 5.6 low、BL-002 と BL-003 は Opus 5.6 medium、BL-004 は Opus 5.6 xhigh) |
| 2026-12-22 07:43 | PR 3 件のマージ (WBS 4.1、4.2) | 計画の記録 [#366](https://github.com/Hondarer/backscratcher-mcp/pull/366)、BL-001 [#368](https://github.com/Hondarer/backscratcher-mcp/pull/368)、BL-002 [#369](https://github.com/Hondarer/backscratcher-mcp/pull/369) をマージ。BL-001 の委譲先は、別名の指定のため Sonnet 5.6 ではなく Sonnet 5.5 で動作 (本セッションがレビュー済み) |
| 2026-12-22 07:44 | 時々失敗するテストの修正 | #366 の CI (`ubuntu-24.04-arm`) で、変更と無関係の `TestProcInspectSelf` が失敗。自分自身の開いているファイルの数が変わらない前提だったため、子プロセスを調べる形に修正 ([#367](https://github.com/Hondarer/backscratcher-mcp/pull/367)、日時は記録時) |
| 2026-12-22 07:56 | テストの修正のマージ | [#367](https://github.com/Hondarer/backscratcher-mcp/pull/367) をマージ。1 回目の CI は GitHub の実行環境との通信の切断で失敗し、再実行で 14 件が通過 |
| 2026-12-22 08:02 | PR の作成 (WBS 4.4) | BL-004 をレビューし、[#370](https://github.com/Hondarer/backscratcher-mcp/pull/370) を作成。144 個の空のループの負荷の下で 1,700 件の試行に失敗なし。監視用のプロセスを無効にするとテストが失敗することを確認 |
| 2026-12-22 08:07 | 帯域の測定 (WBS 4.3) | ほかの負荷がない状態で 3 回測定。効率は両方の行で 100.0%。同じ誤りがあった `scripts/measure-forward-share.sh` のコメントも修正 |
| 2026-12-22 08:20 | PR 4 のマージ (WBS 4.4) | BL-004 [#370](https://github.com/Hondarer/backscratcher-mcp/pull/370) をマージ |
| 2026-12-22 08:34 | BL-003 のマージ (WBS 4.3) | [#371](https://github.com/Hondarer/backscratcher-mcp/pull/371) をマージ |
| 2026-12-22 08:35 | 受入条件・文書・残課題の確認 (WBS 4.5〜4.9) | 受入条件 1〜6 に適合。文書の確認で、`docs/ja/port-forward.md` にプロトコルが今の形式になる前の測定値と説明 (「等分は約 38%」、分割の大きさなど) が残っていたため、sshd 経由で測り直して訂正。簡易 ADR は実装と一致し、変更なし。新しい残課題はなく、リリースの条件 (`LADR-008`) を満たす見込み |
| 2026-12-22 09:15 | 時々失敗するテストの修正 (2 件目) | [#372](https://github.com/Hondarer/backscratcher-mcp/pull/372) の CI (`macos-26-intel`) で、変更と無関係の `TestKeepaliveRegularTrafficResetsTheTimer` が失敗。CI の機械の一時的な停止を考慮していなかったため、通信が途切れなかった回だけで判定する形に修正し、[#373](https://github.com/Hondarer/backscratcher-mcp/pull/373) をマージ (日時は記録時)。直近の CI の失敗を調べ、未対処の失敗がほかにないことを確認 |
| 2026-12-22 15:04 | 第 3 ゲートの承認と終了処理 (WBS 5) | ユーザーより「承認。公開して」を受領 (日時は記録時)。成果物とリリース `v20261222.0.0` の公開が承認された。この案件の記録と対策元の残課題一覧を `docs/prompts/past/` へ移した。残課題はない |

## 反映と検証の記録

Table: 反映と検証の記録

| PR | 課題 | 検証 | 未完了 |
| --- | --- | --- | --- |
| [#368](https://github.com/Hondarer/backscratcher-mcp/pull/368) | BL-001 | `make check`、CI 14 件、実際の実行ファイルでのエラーの文、過去のリリースとの接続 | なし |
| [#369](https://github.com/Hondarer/backscratcher-mcp/pull/369) | BL-002 | CI 14 件。`windows-latest` で `TestRegReadCancelled`、`TestRegDeleteCancelled`、`TestRegDeleteCancelledPartway` が実行されて通ったことをログで確認 | なし |
| [#367](https://github.com/Hondarer/backscratcher-mcp/pull/367) | 時々失敗するテスト (`TestProcInspectSelf`) | CI 14 件。ファイルの数が変わり続ける状況での 50 回を含む反復 | なし |
| [#370](https://github.com/Hondarer/backscratcher-mcp/pull/370) | BL-004 | `make check`、CI 14 件。amd64 と arm64 で新しいテスト 20 件がスキップなしで通ったことをログで確認。高い負荷の下で 1,700 件の試行に失敗なし | なし |
| [#371](https://github.com/Hondarer/backscratcher-mcp/pull/371) | BL-003 | `make check`、CI 14 件。ほかの負荷がない状態で 3 回測定し、効率は両方の行で 100.0% | なし |
| [#372](https://github.com/Hondarer/backscratcher-mcp/pull/372) | 文書の訂正と記録 | `make check`、CI、sshd 経由の測定 (圧縮なしで 3 回ずつ) | なし |
| [#373](https://github.com/Hondarer/backscratcher-mcp/pull/373) | 時々失敗するテスト (`TestKeepaliveRegularTrafficResetsTheTimer`) | CI 14 件。180 回の反復、実装を壊すと失敗すること、200 ms の停止を入れても通ること | なし |
