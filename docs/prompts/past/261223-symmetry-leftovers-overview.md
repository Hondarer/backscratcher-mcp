<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-24 04:56:17 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261223-symmetry-followup-backlog.md`
下流文書: `261223-symmetry-leftovers-discussion.md`、`261223-symmetry-leftovers-lightadr.md`、`261223-symmetry-leftovers-design.md`、`261223-symmetry-leftovers-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261223 残課題 4 件の対処 全体管理

## 案件の識別

検討 ID: 未設定

検討用 Markdown の版: 2

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (`BL-004`〜`BL-007` の現状の確認と再現)
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261223-symmetry-leftovers-discussion.md#q-001-待つ間の接続のリセットを-net_check-でどう報告するか)、[Q-002](261223-symmetry-leftovers-discussion.md#q-002-送信する-net_exchange-の待つ間のリセットをどう報告するか)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録
    - ✅ 1.4. 回答検証、簡易 ADR (`lightadr.md`) 反映、WBS 見直し
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 (`261223-symmetry-leftovers-design.md`) の作成
    - ✅ 3.2. 受入条件と整合性の確認
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. `BL-004` (`internal/tools/help/jobs.md`、`internal/tools/help/commands.md`、`internal/tools/exec.go`、テスト)
    - ✅ 4.2. `BL-005` (`internal/tools/net_tls.go`、テスト、`internal/tools/net_exchange.go`、`internal/tools/help/network.md`、`docs/ja/tools.md`、`docs/en/tools.md`)
    - ✅ 4.3. `BL-006` (`internal/remotedns/resolver.go`)
    - ✅ 4.4. `BL-007` (`.agents/skills/backscratcher-code-server/SKILL.md`)
    - ✅ 4.5. テストと機械的検証
    - ✅ 4.6. 受入条件への適合確認、簡易 ADR の最終確認、残課題一覧の整理
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 成果物の承認の受付 (第 3 ゲート・終了処理)

## 対象と参照資料

対象成果物: 作業 WBS の 4.1〜4.4 に挙げたファイル (最終仕様で確定)

今回の対象範囲: [261223-symmetry-followup-backlog.md](261223-symmetry-followup-backlog.md) に残る `BL-004`〜`BL-007` の 4 件

書き込み可能な検討文書: この文書、[検討用 Markdown](261223-symmetry-leftovers-discussion.md)、[簡易 ADR](261223-symmetry-leftovers-lightadr.md)、残課題一覧 (必要時)、対策元の [261223-symmetry-followup-backlog.md](261223-symmetry-followup-backlog.md)

参照資料と版: ブランチ `fix/symmetry-followup` の `f52a577` のコードと文書

Table: 現状の確認

| 課題 | 確認した事実 | 方法 |
| --- | --- | --- |
| [BL-004](261223-symmetry-followup-backlog.md#bl-004-時間切れのジョブの-signal-の説明) | `interrupt` を送った後に時間切れになったジョブは、`timed_out` が `true` で、`signal` は `interrupt` のまま。その後の `job_stop` でも変わらない。`internal/tools/help/commands.md` の 37 行も、`signal` がないと説明している | Windows 11 の `pty` ジョブで実行 |
| [BL-005](261223-symmetry-followup-backlog.md#bl-005-net_check-での接続のリセットの扱い) | 待つ間にリセットされると、`net_check` は 40 回とも成功と報告した。`net_exchange` は、`send` がない場合は 40 回とも証明書の拒否の可能性を示すエラー、`send` がある場合は 40 回とも `send: write tcp ...` のエラーを返した | クライアント証明書を求め、ハンドシェイクの後にリセットする TLS 1.3 のサーバーを使うテスト (Windows 11) |
| [BL-006](261223-symmetry-followup-backlog.md#bl-006-問い合わせの上限の記録についてのコメント) | `internal/remotedns` の接続先側には、上限の拒否を `bridge` に通知する処理 (`Report`) がない。通知するのは HTTP プロキシとリモート転送だけ | コードの検索 |
| [BL-007](261223-symmetry-followup-backlog.md#bl-007-code-server-スキルの古いアーカイブの説明) | `install.sh` と `install.ps1` は、成功するとその版のアーカイブを削除する。`-remote-dns-v1` の複製も、`start.sh` が作った場合だけ残るが、172 行は必ず残るように読める | スクリプトの読解 |

## 観点別の確認

Table: 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | 対策元の残課題一覧の「本来あるべき姿」 |
| 範囲・境界 | 確認済み | [Q-002](261223-symmetry-leftovers-discussion.md#q-002-送信する-net_exchange-の待つ間のリセットをどう報告するか) |
| 入力・根拠 | 確認済み | 「現状の確認」の表 |
| 整合性・依存関係 | 確認済み | [Q-001](261223-symmetry-leftovers-discussion.md#q-001-待つ間の接続のリセットを-net_check-でどう報告するか) |
| 実現性・例外 | 確認済み | [Q-001](261223-symmetry-leftovers-discussion.md#q-001-待つ間の接続のリセットを-net_check-でどう報告するか)、[Q-002](261223-symmetry-leftovers-discussion.md#q-002-送信する-net_exchange-の待つ間のリセットをどう報告するか) |
| 受入条件・検証 | 確認済み | [最終仕様](261223-symmetry-leftovers-design.md#受入条件) |

## 質問一覧

Table: 質問一覧

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261223-symmetry-leftovers-discussion.md#q-001-待つ間の接続のリセットを-net_check-でどう報告するか) | 待つ間の接続のリセットを net_check でどう報告するか | 解決済み | `BL-005` | [LADR-002](261223-symmetry-leftovers-lightadr.md#ladr-002-net_check-での待つ間のリセットの報告) |
| [Q-002](261223-symmetry-leftovers-discussion.md#q-002-送信する-net_exchange-の待つ間のリセットをどう報告するか) | 送信する net_exchange の待つ間のリセットをどう報告するか | 解決済み | `BL-005`、Q-001 | [LADR-003](261223-symmetry-leftovers-lightadr.md#ladr-003-送信する-net_exchange-の待つ間のリセットの報告) |

## 対象成果物と合意版

最終仕様の設計書: [261223-symmetry-leftovers-design.md](261223-symmetry-leftovers-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 2

最終仕様の合意版 (第 2 ゲート): 承認済み (2026-12-23)

更新予定の成果物: 作業 WBS の 4.1〜4.4 に挙げたファイル

受入条件: [最終仕様](261223-symmetry-leftovers-design.md#受入条件) の 7 項目

## 経緯

Table: 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-23 22:18 | 案件の開始 | ユーザーの指示「現在の残件の対処を始めて」により、残課題 4 件の対処を開始。現状を確認し、質問 2 件を作成 |
| 2026-12-23 22:24 | 回答の受領と第 1 ゲートの通過 | Q-001 と Q-002 はどちらも A。未解決の事項がないことを確認 |
| 2026-12-23 22:24 | 最終仕様の作成 | 第 2 ゲートの承認を依頼 |
| 2026-12-23 22:42 | 第 2 ゲートの承認 | ユーザーが最終仕様を承認。作業を開始 |
| 2026-12-23 22:48 | 作業の実施 | 4 件を直し、PR #376 を作成。CI の結果待ち |
| 2026-12-23 23:27 | 第 3 ゲートの承認の依頼 | CI の全ジョブが成功。受入条件 7 項目に適合し、残課題はない |
| 2026-12-24 04:56 | 第 3 ゲートの承認 | ユーザーが成果物を承認し、記録の移動、PR #376 のマージ、リリースの公開を指示。残課題はなく、案件を終了 |

## 反映と検証の記録

Table: 検証の記録

| 対象 | 結果 | 方法 |
| --- | --- | --- |
| `BL-004` | 時間切れの前に送った `terminate` が残り、その後の `job_stop` でも変わらない | `go test ./internal/jobs` (Linux (WSL)、パイプと疑似端末) |
| `BL-005` | 修正前は `net_check` と、`send` を指定した `net_exchange` のテストが失敗し、修正後は 30 回続けて成功 | `go test ./internal/tools` (Windows 11、Linux (WSL)) |
| Go の検査 | `go vet ./...` と `go test ./...` がすべて成功 | Windows 11 (権限を絞った一時フォルダーを使用) |
| 日本語の表記とリンク | 指摘 0 件 | `text_style_jp.py --dry-run`、`go test ./internal/doclinks` |

Table: 受入条件との照合

| 番号 | 結果 |
| --- | --- |
| 1 | 適合。テストは Linux (WSL) と、CI の Linux と macOS で成功 |
| 2〜6 | 適合 |
| 7 | 適合。この PC の `go vet` と `go test`、PR #376 の CI の全ジョブが成功 (`cb16372`) |

受信の処理 (`receive`) も、時間切れの判定とエラーの文の取り出しに、待つ処理と共通の関数を使うようにしました。結果は変わりません。
