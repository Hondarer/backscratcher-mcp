<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-03 14:36:56 JST
最終更新エージェント: kiro cli / セッション ID: sess_cf01d6c2-9274-4444-bedf-2d91ca8b4a9f
稼働 OS: Windows
上流文書: ../past/261203-review-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261203-review-remediation-discussion.md (検討用 Markdown)、261203-review-remediation-lightadr.md (簡易 ADR)、261203-review-remediation-design.md (最終仕様)。最終仕様 (261203-review-remediation-design.md)、この案件の残課題一覧 (261203-review-remediation-backlog.md) は未作成です。作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。このファイルと、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容と差分を確認して実施済みの範囲を特定してから再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261203 レビュー残課題の対策 全体管理

ファイル名: `261203-review-remediation-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、出典を管理します。質問と回答の本文は検討用 Markdown (`261203-review-remediation-discussion.md`) に、決定事項は簡易 ADR (`261203-review-remediation-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261203-review-remediation`

検討用 Markdown の版: 5

状態: 完了

## 作業 WBS と進捗管理

この案件の作業 WBS です。対策元は [../past/261203-review-backlog.md](../past/261203-review-backlog.md) です。Q&A のターンごとに必要に応じて見直します。小項目 1 件ごとに、着手直前 (🔁️ への更新と `← **CURRENT**` の付け替え) と完了直後 (✅ への更新と親項目の状態の再判定) に更新します。対策する課題の範囲は、[Q-001](261203-review-remediation-discussion.md#q-001-今回の案件で対策する課題の範囲) の回答で確定するため、フェーズ 3 の項目は範囲の確定後に具体化します。

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求の調査 (`docs/prompts/current/261203-review-backlog.md`、`AGENTS.md`、`agree-before-implement` スキルの読解。対策元の先頭メタ情報への継続案件の追記)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目の作成 ([Q-001](261203-review-remediation-discussion.md#q-001-今回の案件で対策する課題の範囲)、[Q-002](261203-review-remediation-discussion.md#q-002-linux-固有の課題の検証方法)、[Q-003](261203-review-remediation-discussion.md#q-003-作業の単位とブランチの扱い))
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (Q-001〜Q-028 が解決済み)
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR (`261203-review-remediation-lightadr.md`) への決定事項の反映、対策元 `../past/261203-review-backlog.md` の対象課題の状態更新
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート)
    - ✅ 2.1. 全論点に対する未解決事項および追加質問の確認
    - ✅ 2.2. 方針・前提条件の合意確定
- ✅ 3. 最終仕様の作成と承認の受付
    - ✅ 3.1. `261203-review-remediation-design.md` の作成 (対策元 `../past/261203-review-backlog.md` に確定した対策方針を随時反映)
    - ✅ 3.2. 最終仕様における網羅性と整合性の確認
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. BL-007 起動オプションの余った引数 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.2. BL-001 transfer_pull のマニフェストのパス (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.3. BL-005 proxy 引数の検査 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.4. BL-006 CIDR 規則の接続先の検査 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.5. BL-015 プロキシの拒否規則の正規化 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.6. BL-002 リンク先が未作成のリンクの検査 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.7. BL-003 fs_copy の上書き先のリンク (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.8. BL-014 許可コマンドの照合 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.9. BL-013 管理ツールと許可コマンドの検査 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.10. BL-010 進捗通知の伏せ字と文字コード変換 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.11. BL-011 操作ログの機密の値 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.12. BL-012 伏せ字と base64 の読み取り (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.13. BL-018 確認メッセージの切り詰め (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.14. BL-004 OpenSSH 8.4 の問い合わせの方式 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.15. BL-016 保存した SSH パスワードの権限 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.16. BL-017 パスワードを 1 回だけ送る制御 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.17. BL-019 クライアント側コマンドの入力検査と自己再実行 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.18. BL-008 session の確認の先行入力 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.19. BL-009 Windows の既存ディレクトリの扱い (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.20. BL-063 deploy.sh のハッシュの照合 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.21. BL-065 pgrep のない接続先 (修正、回帰テスト、文書、PR の CI 成功とマージ、対策元の一覧の更新)
    - ✅ 4.22. 検討文書を docs 用ブランチでコミットしてマージ (全課題のマージの後)
    - ✅ 4.23. 受入条件への適合確認 (全作業の完了確認)
    - ✅ 4.24. 簡易 ADR (`lightadr.md`) の最終確認
    - ✅ 4.25. この案件の `261203-review-remediation-backlog.md` の再構築と整理 (未対処項目の転記、対策元の最終状態の確認)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物、検証結果、残課題の提示
    - ✅ 5.2. 成果物の承認の受付

## 対象と参照資料

対象成果物: 未確認 (範囲の確定後に記載)

今回の対象範囲: BL-001〜BL-019、BL-063、BL-065 の 21 件 (LADR-001)

書き込み可能な検討文書: この文書、検討用 Markdown (`261203-review-remediation-discussion.md`)、簡易 ADR (`261203-review-remediation-lightadr.md`)。あわせて、対策元の `../past/261203-review-backlog.md` と、この案件の `261203-review-remediation-backlog.md` は、段階に関わらず更新できます。

参照資料と版:

- [../past/261203-review-backlog.md](../past/261203-review-backlog.md): 98 件。基準は `main` のコミット `ca98221`。作業ツリーに変更はなく、この一覧だけが未追跡です。
- `AGENTS.md`: 文字コード (UTF-8、BOM なし、LF)、ビルド出力、文書規約。日本語版を先に編集し、同じコミットで英語版へ反映します。
- `docs/en/development.md` の設計規約: 未確認 (範囲の確定後に読む)

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [Q-001](261203-review-remediation-discussion.md#q-001-今回の案件で対策する課題の範囲) |
| 範囲・境界 | 未解決 | Q-001、Q-003、Q-004 は確認済み。Q-005、Q-006 も確認済み。[Q-003](261203-review-remediation-discussion.md#q-003-作業の単位とブランチの扱い) |
| 入力・根拠 | 確認済み | 対策元の一覧は読了。コミット `ca98221` から作業ツリーに変更がないことを `git status` で確認 |
| 整合性・依存関係 | 未解決 | 範囲の確定後に、対象課題ごとの規約との整合を確認 |
| 実現性・例外 | 確認済み | [Q-002](261203-review-remediation-discussion.md#q-002-linux-固有の課題の検証方法) |
| 受入条件・検証 | 未解決 | Q-002 は確認済み。受入条件は範囲確定後の最終仕様で定める |

## 質問一覧

質問の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261203-review-remediation-discussion.md#q-001-今回の案件で対策する課題の範囲) | 今回の案件で対策する課題の範囲 | 解決済み | なし | LADR-001 |
| [Q-002](261203-review-remediation-discussion.md#q-002-linux-固有の課題の検証方法) | Linux 固有の課題の検証方法 | 解決済み | Q-001 (対象課題による) | LADR-002 |
| [Q-003](261203-review-remediation-discussion.md#q-003-作業の単位とブランチの扱い) | 作業の単位とブランチの扱い | 解決済み | Q-004 | LADR-003 |
| [Q-004](261203-review-remediation-discussion.md#q-004-main-へのマージ方法と実施者) | main へのマージ方法と実施者 | 解決済み | Q-003 | LADR-003 |
| [Q-005](261203-review-remediation-discussion.md#q-005-検討文書と一覧の更新のコミット方法) | 検討文書と一覧の更新のコミット方法 | 解決済み | Q-003 | LADR-004 |
| [Q-006](261203-review-remediation-discussion.md#q-006-一覧の恒久対応案を基本方針にするか) | 一覧の恒久対応案を基本方針にするか | 解決済み | Q-001 | LADR-005 |
| [Q-007](261203-review-remediation-discussion.md#q-007-bl-006-の接続先ホストの検査方式) | BL-006 の接続先ホストの検査方式 | 解決済み | Q-006 | LADR-006 |
| [Q-008](261203-review-remediation-discussion.md#q-008-bl-009-の-windows-の既存ディレクトリの扱い) | BL-009 の Windows の既存ディレクトリの扱い | 解決済み | Q-006 | LADR-007 |
| [Q-009](261203-review-remediation-discussion.md#q-009-bl-012-の伏せ字と-base64-の読み取り) | BL-012 の伏せ字と base64 の読み取り | 解決済み | Q-006 | LADR-008 |
| [Q-010](261203-review-remediation-discussion.md#q-010-bl-013-の管理ツールの-sudo-実行と許可コマンドの検査) | BL-013 の管理ツールの sudo 実行と許可コマンドの検査 | 解決済み | Q-006 | LADR-009 |
| [Q-011](261203-review-remediation-discussion.md#q-011-bl-014-のディレクトリを含む-argv0-の許可) | BL-014 のディレクトリを含む argv[0] の許可 | 解決済み | Q-006、Q-012 | LADR-010 |
| [Q-012](261203-review-remediation-discussion.md#q-012-bl-014-の拒否コマンドの標準入力への適用) | BL-014 の拒否コマンドの標準入力への適用 | 解決済み | Q-011 | LADR-010 |
| [Q-013](261203-review-remediation-discussion.md#q-013-bl-018-の確認メッセージの切り詰め) | BL-018 の確認メッセージの切り詰め | 解決済み | Q-006 | LADR-011 |
| [Q-014](261203-review-remediation-discussion.md#q-014-bl-065-の-pgrep-がない接続先への対応) | BL-065 の pgrep がない接続先への対応 | 解決済み | Q-006 | LADR-012 |
| [Q-015](261203-review-remediation-discussion.md#q-015-bl-001-transfer_pull-のマニフェストのパスの検査) | BL-001 transfer_pull のマニフェストのパスの検査 | 解決済み | Q-006 | LADR-013 |
| [Q-016](261203-review-remediation-discussion.md#q-016-bl-002-リンク先が未作成のリンクの書き込み検査) | BL-002 リンク先が未作成のリンクの書き込み検査 | 解決済み | Q-006 | LADR-014 |
| [Q-017](261203-review-remediation-discussion.md#q-017-bl-003-fs_copy-の上書き先のリンクの扱い) | BL-003 fs_copy の上書き先のリンクの扱い | 解決済み | Q-006 | LADR-015 |
| [Q-018](261203-review-remediation-discussion.md#q-018-bl-004-openssh-84-のパスワード問い合わせの方式) | BL-004 OpenSSH 8.4 のパスワード問い合わせの方式 | 解決済み | Q-006 | LADR-016 |
| [Q-019](261203-review-remediation-discussion.md#q-019-bl-005-net_request_http-の-proxy-引数の検査) | BL-005 net_request_http の proxy 引数の検査 | 解決済み | Q-006 | LADR-017 |
| [Q-020](261203-review-remediation-discussion.md#q-020-bl-007-起動オプションの余った引数の扱い) | BL-007 起動オプションの余った引数の扱い | 解決済み | Q-006 | LADR-018 |
| [Q-021](261203-review-remediation-discussion.md#q-021-bl-008-session-の確認で質問前の入力を承認にしない方式) | BL-008 session の確認で質問前の入力を承認にしない方式 | 解決済み | Q-006 | LADR-019 |
| [Q-022](261203-review-remediation-discussion.md#q-022-bl-010-進捗通知の伏せ字と文字コード変換) | BL-010 進捗通知の伏せ字と文字コード変換 | 解決済み | Q-006 | LADR-020 |
| [Q-023](261203-review-remediation-discussion.md#q-023-bl-011-操作ログの機密の値の扱い) | BL-011 操作ログの機密の値の扱い | 解決済み | Q-006 | LADR-021 |
| [Q-024](261203-review-remediation-discussion.md#q-024-bl-015-プロキシの拒否規則の宛先の正規化) | BL-015 プロキシの拒否規則の宛先の正規化 | 解決済み | Q-006 | LADR-022 |
| [Q-025](261203-review-remediation-discussion.md#q-025-bl-016-保存した-ssh-パスワードの権限の検査) | BL-016 保存した SSH パスワードの権限の検査 | 解決済み | Q-006 | LADR-023 |
| [Q-026](261203-review-remediation-discussion.md#q-026-bl-017-パスワードを-1-回だけ送る制御の失敗時の動作) | BL-017 パスワードを 1 回だけ送る制御の失敗時の動作 | 解決済み | Q-006 | LADR-024 |
| [Q-027](261203-review-remediation-discussion.md#q-027-bl-019-クライアント側コマンドの入力検査と自己再実行) | BL-019 クライアント側コマンドの入力検査と自己再実行 | 解決済み | Q-006 | LADR-025 |
| [Q-028](261203-review-remediation-discussion.md#q-028-bl-063-deploysh-のハッシュの照合の時点) | BL-063 deploy.sh のハッシュの照合の時点 | 解決済み | Q-006 | LADR-026 |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261203-review-remediation-design.md` (作成済み、承認待ち)

検討用 Markdown の合意版 (第 1 ゲート): 版 5

最終仕様 (design.md) の合意版 (第 2 ゲート): 承認済み (実装で確定した細部は、最終仕様と簡易 ADR の注記に反映済み)

更新予定の成果物: 上記の「対応箇所」の表のとおり

受入条件: 最終仕様の「受入条件」(21 件が CI 成功後にマージされていること、回帰テスト、日本語版と英語版の文書、`go vet`・`gofmt`・`go test`、対策元の一覧の最終状態、この案件の残課題一覧)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-03 07:30 | 案件の開始 | 全体管理文書と検討用 Markdown を作成し、対策元 `../past/261203-review-backlog.md` の先頭メタ情報に継続案件を追記 |
| 2026-12-03 07:36 | 回答の受領 | Q-001 (範囲) と Q-002 (検証方法) が解決済み。対策元 `../past/261203-review-backlog.md` の 21 件を「検討中」に更新。Q-003 の補足が選択肢と食い違うため未解決とし、Q-004 を追加 |
| 2026-12-03 07:50 | 回答の受領 | Q-004 が解決済み。Q-003 も解決済み (LADR-003)。BL ごとの方針の確認のため、Q-005〜Q-014 を追加 |
| 2026-12-03 08:05 | 回答の受領 | Q-005、Q-007〜Q-014 が解決済み (LADR-004、006〜012)。Q-006 は選択肢 B (14 件を個別の Q で確認する) のため、Q-015〜Q-028 を追加。Q-006 は解決済み (LADR-005) |
| 2026-12-03 08:20 | 回答の受領 | Q-015〜Q-028 が解決済み (LADR-013〜026)。未解決の Q はなし |
| 2026-12-03 08:45 | 第 1 ゲートの通過 | 全 Q が解決済みで、残懸念なし。最終仕様の作成に着手 |
| 2026-12-03 08:55 | 最終仕様の作成 | 261203-review-remediation-design.md を作成し、第 2 ゲートの承認を受付 |
| 2026-12-03 08:00 | 第 2 ゲートの通過 | 最終仕様を承認。実装に着手 (BL-007 から) |
| 2026-12-03 12:17 | 全 21 課題のマージが完了|BL-007 から BL-065 まで (PR #13〜#33) を CI 成功後に main へマージし、ブランチを削除 |
| 2026-12-03 12:19 | 全作業の完了確認|受入条件に適合。この案件の残課題一覧 (261203-review-remediation-backlog.md、83 件) を作成し、対策元の一覧の 77 件を「次フェーズへ転記」に更新 |
| 2026-12-03 14:36 | 第 3 ゲートの通過 | 成果物を承認 (ユーザーの「承認します」)。案件の合意フローを完了 |
| 2026-12-03 14:36 | 第 3 ゲートの通過 | 成果物を承認 (ユーザーの「承認します」)。案件の合意フローを完了 |

## 反映と検証の記録

### 対応箇所

課題ごとに 1 つの PR (`fix/bl-NNN-…` のブランチ) で `main` へマージしました。PR の番号と主な変更先は次のとおりです。

| 順 | 課題 | PR | 主な変更先 |
| --- | --- | --- | --- |
| 1 | BL-007 | #13 | `cmd/remote-hands/main.go` |
| 2 | BL-001 | #14 | `internal/bridge/transfer.go` |
| 3 | BL-005 | #15 | `internal/tools/net_http.go` |
| 4 | BL-006 | #16 | `internal/policy/policy.go`、`internal/tools/net_*.go`、`internal/forward/target.go` |
| 5 | BL-015 | #17 | `internal/policy/names.go` |
| 6 | BL-002 | #18 | `internal/policy/policy.go` (`resolveExisting`) |
| 7 | BL-003 | #19 | `internal/tools/fsops.go` (BL-002 のリンクの循環の打ち切りを含む) |
| 8 | BL-014 | #20 | `internal/policy/policy.go` (`isPathProgram`) |
| 9 | BL-013 | #21 | `internal/tools/admin_linux.go`、`admin_host.go` |
| 10 | BL-010 | #22 | `internal/tools/progress.go`、`system.go` |
| 11 | BL-011 | #23 | `internal/tools/exec.go`、`net_http.go` |
| 12 | BL-012 | #24 | `internal/tools/files.go` |
| 13 | BL-018 | #25 | `internal/tools/policy.go` |
| 14 | BL-004 | #26 | `internal/sshpass/env.go` |
| 15 | BL-016 | #27 | `internal/sshpass/store.go`、`protect_*.go`、`internal/ownerdir/ownerdir.go` |
| 16 | BL-017 | #28 | `internal/sshpass/askpass.go` |
| 17 | BL-019 | #29 | `internal/routeproxy/routeproxy.go`、`internal/sshpass/ssh.go` |
| 18 | BL-008 | #30 | `internal/session/confirm.go`、`flush_*.go` |
| 19 | BL-009 | #31 | `internal/ownerdir/restrict_windows.go` |
| 20 | BL-063 | #32 | `.agents/skills/remote-hands-connect/scripts/deploy.sh` |
| 21 | BL-065 | #33 | `.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/*.sh` |

文書は、動作や仕様が変わった課題について、`docs/ja/` と `docs/en/` の同じ箇所を同じ PR で更新しました (`reference.md`、`cli-without-mcp.md`、`client-proxy.md`、`ssh-password.md`、`ssh-proxy.md`、`development.md`、`vscode-remote-ssh.md`、ヘルプ `help/policy.md`・`help/limits.md`、各スキルの `SKILL.md`)。

### 検証結果

| 項目 | 結果 | 方法・環境 |
| --- | --- | --- |
| 21 件の PR の CI | すべて成功 | GitHub Actions の `test` (ubuntu-latest、windows-latest、macos-latest)、`dns-lib` (amd64、arm64)、`build`。失敗した PR (#19、#21、#27、#32) は、原因を修正して同じ PR に追加し、再実行して成功しました。記録用の docs の PR (#34〜#37) は、無関係な既存のテストの不安定さ (BL-105) で失敗した場合に、失敗したジョブを再実行して成功しました |
| `go vet ./...`、`gofmt -l cmd internal`、`go test ./...` | 成功 | Windows 11、go1.27.4、`main` の最新 (ローカル)。Linux と macOS 向けの `go vet` も、PR ごとに実行 |
| 回帰テスト | 各課題に追加 | 課題ごとの記録は、対策元の一覧の「継続作業での経緯と対処」を参照 |
| Linux 固有の課題 (BL-002、BL-003、BL-016、BL-017、BL-013、BL-065 など) | CI の ubuntu-latest で実行して成功 | 開発機は Windows のため、ローカルでは実行していません |

### 未検証の項目

実機などが必要で、この案件では検証しなかった範囲を、[261203-review-remediation-backlog.md](261203-review-remediation-backlog.md) の BL-099〜BL-105 に記録しました。

- 実際の端末での先行入力の破棄 (BL-008、BL-099)
- Windows で別の利用者が所有するフォルダーの拒否 (BL-009、BL-100)
- OpenSSH 8.4 の実機 (BL-004、BL-101)
- `deploy.sh` の Windows の分岐 (BL-063、BL-102)
- ポート転送の接続経路のテスト (BL-006、BL-103)
- `exec_sudo` の進捗でのパスワードの置換のテスト (BL-010、BL-104)
- 時間に依存するテストの不安定さ (BL-105)

### 未完了項目

なし。
