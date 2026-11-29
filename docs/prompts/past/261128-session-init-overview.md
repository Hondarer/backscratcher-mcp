<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-11-29 10:49:32 JST
最終更新エージェント: kiro
稼働 OS: Windows
上流文書: なし
下流文書: `261128-session-init-discussion.md` (検討用 Markdown)、`261128-session-init-lightadr.md` (簡易 ADR)、`261128-session-init-design.md` (最終仕様)、`261128-session-init-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキル (c-modernization-kit リポジトリの `app/general/.agents/skills/agree-before-implement/SKILL.md`) を読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 接続後の初期化処理 (セッション環境の取り込み) 全体管理

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261128-session-init-discussion.md`) に、決定事項は簡易 ADR (`261128-session-init-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: 261128-session-init

検討用 Markdown の版: 4

状態: 完了 (第 3 ゲート通過。記録は `docs/prompts/past/` に移動)

## 作業 WBS と進捗管理

この案件の作業 WBS です。各ゲートの通過・承認および作業の進行に従って、小項目 (末端項目) 1 件ごとに着手直前と完了直後にこの文書を更新します。フェーズ 3 の対象ファイルは、版 1 の回答で合意した方式に基づく見込みです。最終仕様の作成時に確定します。

作業体制として、Claude Code が指揮とレビューを担い、調査と実装の小項目は agy に移譲します。移譲先のモデルは難易度で選び、高い項目は `gemini-4-neon-high`、中程度の項目は `gemini-4-neon-medium`、低い項目は `gemini-4-hydrogen-high` とします。Gemini の利用枠が尽きているあいだは、`claude-sonnet-5-5-high`、`claude-sonnet-5-5-medium`、`claude-sonnet-5-5-low` で代わりを務めさせ、Sonnet の利用枠も尽きた場合は codex (`codex exec`、推論の強さで難易度を表す) に切り替えます ([LADR-002](261128-session-init-lightadr.md#ladr-002-作業体制と-agy-への移譲))。各項目の括弧内のモデルは移譲先の目安で、着手時に難易度を判定し直します。ただし作業 WBS の 4 は、ユーザーの指示により、難易度に関わらず codex の `gpt-6-luna` を推論の強さ `xhigh` で使います。agy の成果物は、Claude Code がレビューしてから次の項目へ進みます。

凡例: ⏸️ 未着手、🔄 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (agy に移譲: 実行方式の解析は neon-high、正本文書と影響範囲の洗い出しは neon-medium、vcvars64.bat と環境取り込みの一般的な方法の整理は hydrogen-high。Claude Code が結果をコードと照合してレビュー)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目 ([Q-001](261128-session-init-discussion.md#q-001-実現方式) から [Q-019](261128-session-init-discussion.md#q-019-ツールの名前と引数の決め方)) の作成 (agy neon-medium による質問票のレビューと、Claude Code による指摘の確認・反映を含む)
    - ✅ 1.3. 版 1 の回答の受付と記録 ([Q-001](261128-session-init-discussion.md#q-001-実現方式) から [Q-019](261128-session-init-discussion.md#q-019-ツールの名前と引数の決め方)、回答者 Tetsuo Honda、2026-11-28 08:50:54 JST)
    - ✅ 1.4. 版 1 の回答の検証、簡易 ADR (`261128-session-init-lightadr.md`) への決定事項の反映 (LADR-003 から LADR-009)、残課題一覧への見送り事項の記録 (BL-001)、WBS の見直し (エージェントが用途を提案できる案内の項目 4.5 と 4.6 を追加)
    - ✅ 1.5. 版 2 の回答の受付と記録 ([Q-020](261128-session-init-discussion.md#q-020-受入検証での接続先の起動方法)、回答者 Tetsuo Honda、2026-11-28 08:59:45 JST)
    - ✅ 1.6. 版 2 の回答の検証と簡易 ADR への反映 ([Q-011](261128-session-init-discussion.md#q-011-受入検証の環境) と [Q-020](261128-session-init-discussion.md#q-020-受入検証での接続先の起動方法) を解決済みにし、LADR-010 を記録)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認 (Q-001 から Q-020 がすべて解決済み、6 観点がすべて確認済み)
    - ✅ 2.2. 方針・前提条件の合意確定 (簡易 ADR の LADR-001 から LADR-010 が、根拠となった解決済み Q の回答またはユーザーの明示的な指示と一致することを確認)
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261128-session-init-design.md` の作成 (ツールの名前と引数、消去の手段の形、環境変数の適用順位、失敗時の扱い、エージェントへの案内の記載内容、知見の反映計画を含む。下書きは agy claude-sonnet-5-5-high (Gemini の利用枠が尽きているため代替)、Claude Code がレビュー)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認 (Claude Code が簡易 ADR の各決定とコードに照らしてレビューし、公開物から私的なパスを除く、`call` なしのバッチの扱い、`PSModulePath` と `PSExecutionPolicyPreference` を比較の対象外とする、の 3 点を修正)
    - ✅ 3.3. 対話セッションにおける最終仕様 (design.md) の承認の受付 (第 2 ゲート: 作業着手の合意。2026-11-28 09:44 JST に版 1 の承認を受領)
- ⚠️ 4. 承認された最終仕様に従った作業の実施 (作業ブランチ `feature/session-init`。各項目は codex の `gpt-6-luna` を `xhigh` で使い、Claude Code がレビュー)
    - ✅ 4.1. 環境の取得 (書き出し役としての `host-shell` の起動を `cmd/host-shell/main.go` に、差分の計算を `internal/proc/` などに追加) (neon-high)
    - ✅ 4.2. セッション環境の保持と適用 (`internal/tools/exec.go` の `procSpec`、`internal/tools/tools.go`、`internal/server/server.go`) (neon-high)
    - ✅ 4.3. 初期化ツールと消去の手段の追加 (`internal/tools/` の新規ファイル、`internal/tools/policy.go` の制限、`internal/audit/` の専用の記録) (neon-high)
    - ✅ 4.4. テストの追加 (`internal/server/server_test.go`、`internal/server/powershell_test.go`、`internal/proc/` のテストほか。Windows の `cmd`、`powershell`、`pwsh` と Linux の `sh`、`bash` で確認) (neon-medium)
    - ✅ 4.5. エージェントが用途を利用者に提案できる MCP の案内 (接続時の `instructions` を組み立てる `internal/tools/help.go`、`help_get` の話題 `internal/tools/help/commands.md` と `internal/tools/help/windows.md`、初期化ツールの説明。例: Windows の接続先でビルドを頼まれ、`cl` などが `PATH` に見つからないときに、初期化を提案する) (neon-medium)
    - ✅ 4.6. エージェントが用途を利用者に提案できるスキルの更新 (`.agents/skills/host-shell-connect/SKILL.md` の接続後の案内、`.agents/skills/host-shell-cli/SKILL.md` の `session start` 後の初期化の手順。`.agents/skills/host-shell-coding-agents/SKILL.md` など他のスキルの要否は最終仕様で示す) (neon-medium)
    - ✅ 4.7. 正本ドキュメントへの反映 (`docs/ja/reference.md`、`docs/ja/user-guide.md`、`docs/ja/cli-without-mcp.md` ほか。`docs/ja/` を先に変更し、同じコミットで `docs/en/` に反映。必要に応じて `README.md`) (日本語は neon-medium、英語版への反映は hydrogen-high)
    - ⚠️ 4.8. 局所テストおよび機械的検証 (`go vet`、`go test`、CI の 3 OS) (hydrogen-high。決まったコマンドの実行のため Claude Code が直接実行) (未確認: CI の 3 OS。ブランチの push 後に GitHub Actions の結果で確認する。push はユーザーの判断を得てから行う)
    - ✅ 4.9. 受入検証 ([Q-011](261128-session-init-discussion.md#q-011-受入検証の環境) と [Q-020](261128-session-init-discussion.md#q-020-受入検証での接続先の起動方法) で合意した環境。`Add-VSBT-Env-x64.cmd` を取り込み、`cl.exe` でビルドできることを確認。記録は `docs/prompts/past/261128-session-init-validation.md`) (実行は neon-medium、判定は Claude Code)
    - ⚠️ 4.10. 受入条件への適合確認 (全作業の完了確認) (未確認: 受入条件のうち CI の 3 OS での自動テストだけが未確認。ほかの 4 条件は確認済み)
    - ✅ 4.11. 簡易 ADR (`261128-session-init-lightadr.md`) の最終確認 (LADR-007 を決まった名前に書き換え、各決定が案件終了時点の決定を示し、経緯が時系列にそろっていることを確認)
    - ✅ 4.12. 残課題一覧 (`261128-session-init-backlog.md`) の再構築と整理 (BL-001 と BL-002 の 2 件。整理済み)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 対話セッションにおける成果物の承認の受付 (承認ではなく、追加の課題として BL-001 を今の案件で検討する指示を受領 (2026-11-28 13:54 JST)。成果物の承認は 9 でまとめて受け付ける)
- ✅ 6. BL-001 (起動オプションでの初期化の指定) の追加検討
    - ✅ 6.1. 指摘への対応と作業ツリーのコミット (`help_get` の `windows` に LF だけの `.cmd` の注意を追加し、セッション環境の機能一式を `feature/session-init` にコミット。push はしない)
    - ✅ 6.2. 前提条件の調査 (起動の流れ、MCP の最初のやり取りとの関係、`authorized_keys` の `command=` での固定。agy の `gemini-4-neon-high` に移譲し、Claude Code が `probe.sh` と `job_start` の記述をコードで確認)
    - ✅ 6.3. 明確化のための確認項目の作成 (検討用 Markdown の版 4、[Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機) から [Q-036](261128-session-init-discussion.md#q-036-起動時の初期化の受入検証))
    - ✅ 6.4. 回答の受付と記録、簡易 ADR への反映
- ✅ 7. 前提合意 (第 1 ゲート)、最終仕様の改訂 (版 4)、承認の受付 (第 2 ゲート)
    - ✅ 7.1. 第 1 ゲートの確認 (Q-022 から Q-036 と簡易 ADR の照合)、検討用 Markdown の合意版を版 4 とする
    - ✅ 7.2. `261128-session-init-design.md` の版 4 の作成と受入条件・整合性の確認
    - ✅ 7.3. 最終仕様版 4 の第 2 ゲート承認の受付 (2026-11-29 09:50 JST に版 4 の承認を受領)
- ✅ 8. 承認された最終仕様に従った作業の実施 (対象は最終仕様の版 4 で確定。CI の 3 OS の確認を含む)
    - ✅ 8.1. 起動オプションと起動初期化の実装 (`cmd/host-shell/main.go`、`internal/config/config.go`、`internal/server/server.go`、`internal/tools/env.go`、`sys_get_info` の `state` と `source`、操作ログ。ビルドと `go vet` が成功。動作は 8.3 のテストで確認)
    - ✅ 8.2. `probe.sh` の起動引数の引用 (接続先シェル向けの引用。`HOST_SHELL_PROBE_QUOTE` で `posix`、`cmd`、`powershell` を選ぶ)
    - ✅ 8.3. テストの追加 (`internal/server/session_env_startup_test.go` ほか、起動オプションのテスト、`probe.sh` のテスト。Windows の `go test ./...` 全 22 パッケージが成功)
    - ✅ 8.4. MCP の案内とスキルの更新 (`help.go`、`help_get` の話題、`host-shell-connect`、`host-shell-cli`)
    - ✅ 8.5. 正本ドキュメントへの反映 (`session-env.md`、`reference.md`、`operations.md`、`user-guide.md`、`cli-without-mcp.md`、`development.md`、`README.md` の日英)
    - ✅ 8.6. 局所テストおよび機械的検証 (`go vet`、`go test`、CI の 3 OS) (Windows 11 の `gofmt`、`go vet`、`go test ./...` に加え、PR #11 の GitHub Actions で Ubuntu、Windows、macOS の `go test` と Ubuntu の `go test -race` が成功。初回は `-race` で `env_init` のタイムアウトの試験が 1 秒に収まらず失敗し、試験の `timeout_sec` を 5 に直した)
    - ✅ 8.7. 受入検証 (起動時初期化。記録は `261128-session-init-validation.md`。手順 1 から 5 がすべて検証済)
    - ✅ 8.8. 受入条件への適合確認、簡易 ADR と残課題一覧の最終確認 (受入条件をすべて満たすことを確認。LADR-011 に第 2 ゲート前の追記を反映。残課題一覧は BL-001、BL-002 とも解消済み)
- ✅ 9. 成果物の承認の受付 (第 3 ゲート。セッション環境と BL-001 をまとめて受け付ける)
    - ✅ 9.1. 成果物・検証結果・残課題の提示
    - ✅ 9.2. 対話セッションにおける成果物の承認の受付 (2026-11-29 JST に承認を受領。コミット、CI の確認、main へのマージ、記録の `docs/prompts/past/` への移動の指示を受領)

## 対象と参照資料

対象成果物: 接続先の `host-shell --mcp` に、接続後の初期化処理 (MSVC の `vcvars64.bat`、Linux の `source env.sh` などで設定される環境変数を、以後のコマンド実行へ引き継ぐ機能) を加えるソース コード、テスト、正本ドキュメント、エージェント向けの案内

今回の対象範囲: Windows と Linux の接続先。MCP 経由の利用と、CLI (`host-shell session` / `call`) 経由の利用の両方。接続後の `env_init` に加え、起動オプションでの初期化と `probe.sh` の起動引数処理を含みます

書き込み可能な検討文書: この文書、検討用 Markdown (`261128-session-init-discussion.md`)、簡易 ADR (`261128-session-init-lightadr.md`)、残課題一覧 (`261128-session-init-backlog.md`)

参照資料と版: main ブランチ 9c7d34e 時点の次の資料

- [internal/tools/exec.go](../../../internal/tools/exec.go) (`exec_run` の説明、`procSpec` の `EnvFilter`)
- [internal/proc/proc.go](../../../internal/proc/proc.go) (`Command`、`mergeEnv`)
- [internal/server/server.go](../../../internal/server/server.go)、[internal/tools/tools.go](../../../internal/tools/tools.go) (接続中に生存する部品)
- [docs/ja/reference.md](../../ja/reference.md) (`exec_run`、`環境変数と標準入力`、`--unset-env`)
- [docs/ja/client-proxy.md](../../ja/client-proxy.md)、[docs/ja/remote-dns.md](../../ja/remote-dns.md) (子プロセスへの環境変数の自動設定と適用順位)
- [docs/ja/development.md](../../ja/development.md) (設計上の約束)
- [docs/ja/cli-without-mcp.md](../../ja/cli-without-mcp.md) (CLI のセッション)

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | ユーザーの依頼 ([LADR-001](261128-session-init-lightadr.md#ladr-001-案件の目的と対象))、案内の指示 ([LADR-009](261128-session-init-lightadr.md#ladr-009-エージェントが用途を提案できる案内)) |
| 範囲・境界 | 確認済み | [Q-002](261128-session-init-discussion.md#q-002-初期化を指定する方法)、[Q-003](261128-session-init-discussion.md#q-003-引き継ぐ状態の範囲)、[Q-008](261128-session-init-discussion.md#q-008-セッション環境を適用するツール)、[Q-013](261128-session-init-discussion.md#q-013-初期化で使えるシェル)、[Q-014](261128-session-init-discussion.md#q-014-セッション環境の共有範囲)、[Q-019](261128-session-init-discussion.md#q-019-ツールの名前と引数の決め方)、[Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機)、[Q-026](261128-session-init-discussion.md#q-026-起動オプションの形)、[Q-029](261128-session-init-discussion.md#q-029-起動時の環境と-env_initenv_clear-の関係)、[Q-034](261128-session-init-discussion.md#q-034-probesh-で確かめる範囲)、[Q-035](261128-session-init-discussion.md#q-035-probesh-の引数の引用)。BL-001 の追加範囲は [LADR-007](261128-session-init-lightadr.md#ladr-007-初期化の指定方法と名前の決め方) と [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) に反映 |
| 入力・根拠 | 確認済み | 参照資料と版に記載したコード、正本文書、検討用 Markdown の回答 |
| 整合性・依存関係 | 確認済み | [Q-005](261128-session-init-discussion.md#q-005-環境変数の適用順位)、[Q-009](261128-session-init-discussion.md#q-009-初期化に適用する制限)、[Q-010](261128-session-init-discussion.md#q-010-ツールの応答に含める内容)、[Q-016](261128-session-init-discussion.md#q-016-初期化を実行するプロセスの環境)、[Q-018](261128-session-init-discussion.md#q-018-操作ログに記録する内容)、[Q-030](261128-session-init-discussion.md#q-030-起動時の初期化に適用する制限)、[Q-031](261128-session-init-discussion.md#q-031-sys_get_info-で起動時の初期化を示す条件)、[Q-033](261128-session-init-discussion.md#q-033-起動時の初期化の操作ログ)。Q-002 は初回の対象範囲で BL-001 へ見送った判断であり、今回の追加検討で起動オプションを決定したため、回答間の矛盾はありません ([LADR-007](261128-session-init-lightadr.md#ladr-007-初期化の指定方法と名前の決め方)) |
| 実現性・例外 | 確認済み | [Q-001](261128-session-init-discussion.md#q-001-実現方式)、[Q-004](261128-session-init-discussion.md#q-004-環境変数の取得方法)、[Q-006](261128-session-init-discussion.md#q-006-初期化を繰り返したときの扱い)、[Q-007](261128-session-init-discussion.md#q-007-初期化に失敗したときの扱い)、[Q-012](261128-session-init-discussion.md#q-012-セッション環境を消去する手段)、[Q-015](261128-session-init-discussion.md#q-015-初期化と他の実行が重なったときの扱い)、[Q-017](261128-session-init-discussion.md#q-017-取り込んだ環境の保持の形)、[Q-021](261128-session-init-discussion.md#q-021-シェルの起動による変化の扱い)、[Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機) から [Q-029](261128-session-init-discussion.md#q-029-起動時の環境と-env_initenv_clear-の関係)、[Q-032](261128-session-init-discussion.md#q-032-初期化中の-sys_get_info-の応答)。決定は [LADR-003](261128-session-init-lightadr.md#ladr-003-実現方式と引き継ぐ範囲)、[LADR-004](261128-session-init-lightadr.md#ladr-004-環境の取得と保持)、[LADR-006](261128-session-init-lightadr.md#ladr-006-繰り返し失敗消去並行実行の扱い)、[LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| 受入条件・検証 | 確認済み | [Q-011](261128-session-init-discussion.md#q-011-受入検証の環境)、[Q-020](261128-session-init-discussion.md#q-020-受入検証での接続先の起動方法)、[Q-036](261128-session-init-discussion.md#q-036-起動時の初期化の受入検証) ([LADR-010](261128-session-init-lightadr.md#ladr-010-受入検証の環境と方法)、[LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復)) |## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261128-session-init-discussion.md#q-001-実現方式) | 実現方式 | 解決済み | なし | [LADR-003](261128-session-init-lightadr.md#ladr-003-実現方式と引き継ぐ範囲) |
| [Q-002](261128-session-init-discussion.md#q-002-初期化を指定する方法) | 初期化を指定する方法 | 解決済み | [Q-001](261128-session-init-discussion.md#q-001-実現方式) | [LADR-007](261128-session-init-lightadr.md#ladr-007-初期化の指定方法と名前の決め方) |
| [Q-003](261128-session-init-discussion.md#q-003-引き継ぐ状態の範囲) | 引き継ぐ状態の範囲 | 解決済み | [Q-001](261128-session-init-discussion.md#q-001-実現方式) | [LADR-003](261128-session-init-lightadr.md#ladr-003-実現方式と引き継ぐ範囲) |
| [Q-004](261128-session-init-discussion.md#q-004-環境変数の取得方法) | 環境変数の取得方法 | 解決済み | [Q-001](261128-session-init-discussion.md#q-001-実現方式)、[Q-013](261128-session-init-discussion.md#q-013-初期化で使えるシェル) | [LADR-004](261128-session-init-lightadr.md#ladr-004-環境の取得と保持) |
| [Q-005](261128-session-init-discussion.md#q-005-環境変数の適用順位) | 環境変数の適用順位 | 解決済み | [Q-001](261128-session-init-discussion.md#q-001-実現方式) | [LADR-005](261128-session-init-lightadr.md#ladr-005-環境変数の適用順位) |
| [Q-006](261128-session-init-discussion.md#q-006-初期化を繰り返したときの扱い) | 初期化を繰り返したときの扱い | 解決済み | [Q-001](261128-session-init-discussion.md#q-001-実現方式) | [LADR-006](261128-session-init-lightadr.md#ladr-006-繰り返し失敗消去並行実行の扱い) |
| [Q-007](261128-session-init-discussion.md#q-007-初期化に失敗したときの扱い) | 初期化に失敗したときの扱い | 解決済み | [Q-001](261128-session-init-discussion.md#q-001-実現方式) | [LADR-006](261128-session-init-lightadr.md#ladr-006-繰り返し失敗消去並行実行の扱い) |
| [Q-008](261128-session-init-discussion.md#q-008-セッション環境を適用するツール) | セッション環境を適用するツール | 解決済み | [Q-001](261128-session-init-discussion.md#q-001-実現方式) | [LADR-003](261128-session-init-lightadr.md#ladr-003-実現方式と引き継ぐ範囲) |
| [Q-009](261128-session-init-discussion.md#q-009-初期化に適用する制限) | 初期化に適用する制限 | 解決済み | [Q-002](261128-session-init-discussion.md#q-002-初期化を指定する方法) | [LADR-008](261128-session-init-lightadr.md#ladr-008-制限応答操作ログ) |
| [Q-010](261128-session-init-discussion.md#q-010-ツールの応答に含める内容) | ツールの応答に含める内容 | 解決済み | [Q-017](261128-session-init-discussion.md#q-017-取り込んだ環境の保持の形) | [LADR-008](261128-session-init-lightadr.md#ladr-008-制限応答操作ログ) |
| [Q-011](261128-session-init-discussion.md#q-011-受入検証の環境) | 受入検証の環境 | 解決済み | [Q-020](261128-session-init-discussion.md#q-020-受入検証での接続先の起動方法) | [LADR-010](261128-session-init-lightadr.md#ladr-010-受入検証の環境と方法) |
| [Q-021](261128-session-init-discussion.md#q-021-シェルの起動による変化の扱い) | シェルの起動による変化の扱い | 解決済み | [Q-017](261128-session-init-discussion.md#q-017-取り込んだ環境の保持の形) | [LADR-004](261128-session-init-lightadr.md#ladr-004-環境の取得と保持) |
| [Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機) | 起動時の初期化を実行する時機 | 解決済み | なし | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-023](261128-session-init-discussion.md#q-023-起動時の初期化を始める時点) | 起動時の初期化を始める時点 | 解決済み | [Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機) | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-024](261128-session-init-discussion.md#q-024-起動時の初期化が失敗したときの扱い) | 起動時の初期化が失敗したときの扱い | 解決済み | [Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機) | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-025](261128-session-init-discussion.md#q-025-起動時の初期化の失敗から回復する手段) | 起動時の初期化の失敗から回復する手段 | 解決済み | [Q-024](261128-session-init-discussion.md#q-024-起動時の初期化が失敗したときの扱い) | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-026](261128-session-init-discussion.md#q-026-起動オプションの形) | 起動オプションの形 | 解決済み | なし | [LADR-007](261128-session-init-lightadr.md#ladr-007-初期化の指定方法と名前の決め方)、[LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-027](261128-session-init-discussion.md#q-027-起動時の初期化のタイムアウト) | 起動時の初期化のタイムアウト | 解決済み | [Q-026](261128-session-init-discussion.md#q-026-起動オプションの形) | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-028](261128-session-init-discussion.md#q-028-初期化を待つ時間と-timeout_sec-の関係) | 初期化を待つ時間と timeout_sec の関係 | 解決済み | [Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機) | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-029](261128-session-init-discussion.md#q-029-起動時の環境と-env_initenv_clear-の関係) | 起動時の環境と env_init、env_clear の関係 | 解決済み | [Q-025](261128-session-init-discussion.md#q-025-起動時の初期化の失敗から回復する手段) | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-030](261128-session-init-discussion.md#q-030-起動時の初期化に適用する制限) | 起動時の初期化に適用する制限 | 解決済み | なし | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-031](261128-session-init-discussion.md#q-031-sys_get_info-で起動時の初期化を示す条件) | sys_get_info で起動時の初期化を示す条件 | 解決済み | なし | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-032](261128-session-init-discussion.md#q-032-初期化中の-sys_get_info-の応答) | 初期化中の sys_get_info の応答 | 解決済み | [Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機)、[Q-031](261128-session-init-discussion.md#q-031-sys_get_info-で起動時の初期化を示す条件) | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-033](261128-session-init-discussion.md#q-033-起動時の初期化の操作ログ) | 起動時の初期化の操作ログ | 解決済み | なし | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-034](261128-session-init-discussion.md#q-034-probesh-で確かめる範囲) | probe.sh で確かめる範囲 | 解決済み | [Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機) | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-035](261128-session-init-discussion.md#q-035-probesh-の引数の引用) | probe.sh の引数の引用 | 解決済み | [Q-026](261128-session-init-discussion.md#q-026-起動オプションの形) | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-036](261128-session-init-discussion.md#q-036-起動時の初期化の受入検証) | 起動時の初期化の受入検証 | 解決済み | [Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機) | [LADR-011](261128-session-init-lightadr.md#ladr-011-起動時の初期化の動作と失敗回復) |
| [Q-012](261128-session-init-discussion.md#q-012-セッション環境を消去する手段) | セッション環境を消去する手段 | 解決済み | [Q-006](261128-session-init-discussion.md#q-006-初期化を繰り返したときの扱い)、[Q-007](261128-session-init-discussion.md#q-007-初期化に失敗したときの扱い) | [LADR-006](261128-session-init-lightadr.md#ladr-006-繰り返し失敗消去並行実行の扱い) |
| [Q-013](261128-session-init-discussion.md#q-013-初期化で使えるシェル) | 初期化で使えるシェル | 解決済み | [Q-004](261128-session-init-discussion.md#q-004-環境変数の取得方法) | [LADR-004](261128-session-init-lightadr.md#ladr-004-環境の取得と保持) |
| [Q-014](261128-session-init-discussion.md#q-014-セッション環境の共有範囲) | セッション環境の共有範囲 | 解決済み | [Q-001](261128-session-init-discussion.md#q-001-実現方式) | [LADR-003](261128-session-init-lightadr.md#ladr-003-実現方式と引き継ぐ範囲) |
| [Q-015](261128-session-init-discussion.md#q-015-初期化と他の実行が重なったときの扱い) | 初期化と他の実行が重なったときの扱い | 解決済み | [Q-014](261128-session-init-discussion.md#q-014-セッション環境の共有範囲) | [LADR-006](261128-session-init-lightadr.md#ladr-006-繰り返し失敗消去並行実行の扱い) |
| [Q-016](261128-session-init-discussion.md#q-016-初期化を実行するプロセスの環境) | 初期化を実行するプロセスの環境 | 解決済み | [Q-005](261128-session-init-discussion.md#q-005-環境変数の適用順位)、[Q-017](261128-session-init-discussion.md#q-017-取り込んだ環境の保持の形) | [LADR-004](261128-session-init-lightadr.md#ladr-004-環境の取得と保持) |
| [Q-017](261128-session-init-discussion.md#q-017-取り込んだ環境の保持の形) | 取り込んだ環境の保持の形 | 解決済み | [Q-016](261128-session-init-discussion.md#q-016-初期化を実行するプロセスの環境) | [LADR-004](261128-session-init-lightadr.md#ladr-004-環境の取得と保持) |
| [Q-018](261128-session-init-discussion.md#q-018-操作ログに記録する内容) | 操作ログに記録する内容 | 解決済み | [Q-010](261128-session-init-discussion.md#q-010-ツールの応答に含める内容) | [LADR-008](261128-session-init-lightadr.md#ladr-008-制限応答操作ログ) |
| [Q-019](261128-session-init-discussion.md#q-019-ツールの名前と引数の決め方) | ツールの名前と引数の決め方 | 解決済み | [Q-002](261128-session-init-discussion.md#q-002-初期化を指定する方法)、[Q-012](261128-session-init-discussion.md#q-012-セッション環境を消去する手段) | [LADR-007](261128-session-init-lightadr.md#ladr-007-初期化の指定方法と名前の決め方) |
| [Q-020](261128-session-init-discussion.md#q-020-受入検証での接続先の起動方法) | 受入検証での接続先の起動方法 | 解決済み | [Q-011](261128-session-init-discussion.md#q-011-受入検証の環境) | [LADR-010](261128-session-init-lightadr.md#ladr-010-受入検証の環境と方法) |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261128-session-init-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 4 (2026-11-29 08:50 JST に全 Q の解決と簡易 ADR の一致を確認)

最終仕様 (design.md) の合意版 (第 2 ゲート): 版 4 (2026-11-29 09:50 JST に承認)。版 3 は 2026-11-28 11:23 JST に承認。版 2 は 2026-11-28 10:11 JST に再承認。版 1 は 2026-11-28 09:44 JST に承認

更新予定の成果物: 作業 WBS の 4.1 から 4.7 に記載したソース コード、テスト、MCP の案内、スキル、正本ドキュメント (最終仕様で確定)

受入条件: 次のすべてを満たすことです (詳細は最終仕様で定めます)。CI の 3 OS での自動テストを除く条件は確認済みです。

- 簡易 ADR の LADR-003 から LADR-008 の振る舞いを確かめる自動テストが、CI の 3 OS (Ubuntu、Windows、macOS) で成功すること
- この Windows PC で `host-shell session start -- host-shell --mcp` として起動した接続先に、`Add-VSBT-Env-x64.cmd` を初期化として取り込み、`exec_run` (`powershell`、`cmd`、`argv`) で `cl.exe` によるビルドが成功すること
- エージェントがこの用途を利用者に提案できる記載が、MCP の案内とスキルにあること (LADR-009)
- 正本ドキュメント (`docs/ja/` と `docs/en/`) に、機能の仕様、制限の限界、検証済の範囲が記載されていること

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-11-28 08:15 | 案件の開始 | ユーザーの依頼を受け、agy (neon-high、neon-medium、hydrogen-high) に読み取り専用の調査を移譲 |
| 2026-11-28 08:35 | 調査結果のレビューと質問の作成 | 全体管理文書、検討用 Markdown (版 1)、簡易 ADR を作成 |
| 2026-11-28 08:43 | 質問票のレビューと反映 | agy (neon-medium) が質問票をレビュー。Claude Code が指摘をコードで確認し、事実の訂正、相対リンクの階層の訂正、Q-010 の分割 ([Q-018](261128-session-init-discussion.md#q-018-操作ログに記録する内容))、抜けていた論点 ([Q-013](261128-session-init-discussion.md#q-013-初期化で使えるシェル) から [Q-019](261128-session-init-discussion.md#q-019-ツールの名前と引数の決め方)) の追加を反映。回答の受付前のため、版は 1 のまま |
| 2026-11-28 08:50 | 版 1 の回答の受付 | [Q-001](261128-session-init-discussion.md#q-001-実現方式) から [Q-019](261128-session-init-discussion.md#q-019-ツールの名前と引数の決め方) に回答。18 件を解決済み、[Q-011](261128-session-init-discussion.md#q-011-受入検証の環境) を未解決とした |
| 2026-11-28 08:55 | 作業 WBS の見直し | エージェントが用途を利用者に提案できるよう MCP の案内とスキルを更新する指示を受け、作業 WBS に 4.5 と 4.6 を追加 ([LADR-009](261128-session-init-lightadr.md#ladr-009-エージェントが用途を提案できる案内)) |
| 2026-11-28 08:55 | 版 2 の質問の追加 | 決定事項を簡易 ADR (LADR-003 から LADR-009) に記録し、残課題一覧 (BL-001) を作成。[Q-020](261128-session-init-discussion.md#q-020-受入検証での接続先の起動方法) を追加し、検討用 Markdown を版 2 とした |
| 2026-11-28 08:59 | 版 2 の回答の受付 | [Q-020](261128-session-init-discussion.md#q-020-受入検証での接続先の起動方法) に回答。[Q-011](261128-session-init-discussion.md#q-011-受入検証の環境) と合わせて解決済みにし、LADR-010 を記録 |
| 2026-11-28 09:00 | 第 1 ゲートの通過 | 全 Q の解決と 6 観点の確認を終え、合意版を版 2 として最終仕様の作成に着手 |
| 2026-11-28 09:05 | 作業の中断 | 最終仕様の下書きを agy (neon-high) に移譲したが、利用枠の上限 (code 429) で失敗。neon-medium と hydrogen-high も同じ状態のため、3.1 をブロック中にした |
| 2026-11-28 09:10 | 作業の再開 | ユーザーの指示で agy の Claude Sonnet を代替に使うことにし ([LADR-002](261128-session-init-lightadr.md#ladr-002-作業体制と-agy-への移譲))、最終仕様の下書きを `claude-sonnet-5-5-high` に移譲 |
| 2026-11-28 09:15 | 最終仕様の作成 | agy (`claude-sonnet-5-5-high`) の下書きを Claude Code がレビュー・修正し、`261128-session-init-design.md` (版 1) を作成。第 2 ゲートの承認を依頼 |
| 2026-11-28 09:44 | 第 2 ゲートの通過 | 最終仕様 (版 1) の承認を受領。作業 WBS の 4 は codex の `gpt-6-luna` (`xhigh`) で進める ([LADR-002](261128-session-init-lightadr.md#ladr-002-作業体制と-agy-への移譲))。作業ブランチ `feature/session-init` を作成して 4.1 に着手 |
| 2026-11-28 10:01 | 作業の中断と最終仕様の訂正 | codex が 4.1 の実測で仕様との食い違いを報告。Claude Code が再現し、`cmd /c` の行ではバッチを `call` なしで呼んでも行の残りが実行されることを確認。この記述は最終仕様の作成時に Claude Code がレビューで加えた誤り。最終仕様を版 2 に訂正し、承認を依頼 |
| 2026-11-28 10:11 | 最終仕様の再承認と作業の再開 | 最終仕様 (版 2) の再承認を受領し、4.1 を再開 |
| 2026-11-28 10:26 | 4.1 の実装完了と追加の質問 | codex が最終仕様版 2 のとおりに 4.1 を実装し、Claude Code がレビュー。実測で pwsh 7 が起動時に `PATH` を変えることが分かり、Claude Code が再現を確認。[Q-021](261128-session-init-discussion.md#q-021-シェルの起動による変化の扱い) を追加し、検討用 Markdown を版 3 とした |
| 2026-11-28 10:40 | 回答の受付 | [Q-021](261128-session-init-discussion.md#q-021-シェルの起動による変化の扱い) に対話で回答 (A)。オーバーヘッドを実測して回答。実測の過程で `Add-VSBT-Env-x64.cmd` の改行が LF だけで `cmd` で動かないことが分かった |
| 2026-11-28 11:23 | 最終仕様版 3 の承認と作業の再開 | ユーザーの指示により、受入検証は CRLF にしたコピーで行い、元のファイルの修正は BL-002 に記録。最終仕様を版 3 (比較の起点を初期化の直前の書き出しにする) とし、承認を受けて 4.1 の修正を再開 |
| 2026-11-28 13:38 | 作業の実施と受入検証 | 4.1 から 4.9 を実施。受入検証は 2 回目の起動環境 (Visual Studio の開発環境変数を除いたもの) ですべての手順が検証済。手順 7 から 9 は Claude Code が再実行して確認。第 3 ゲートの承認を依頼 |
| 2026-11-28 13:54 | 第 3 ゲートでの追加の課題 | ユーザーの指示で、BL-001 を今の案件の検討に戻って扱う。`help_get` の `windows` に LF だけの `.cmd` の注意を加え、作業ツリーをコミット (push はしない)。作業 WBS に 6 から 9 を追加 |
| 2026-11-28 14:03 | BL-001 の調査と質問の作成 | agy (`gemini-4-neon-high`) の調査を Claude Code がレビューし、[Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機) から [Q-036](261128-session-init-discussion.md#q-036-起動時の初期化の受入検証) を追加。検討用 Markdown を版 4 とした |
| 2026-11-29 08:32 | BL-002 の解消 | devbin-win の PR #5 (`.cmd` を CRLF にし、生成する `Add-VSBT-Env-*.cmd` も CRLF で書き出す) のマージを確認し、ユーザーの判断で BL-002 を解消とした |
| 2026-11-29 08:33 | BL-001 の回答の受付 | [Q-022](261128-session-init-discussion.md#q-022-起動時の初期化を実行する時機) から [Q-036](261128-session-init-discussion.md#q-036-起動時の初期化の受入検証) の A を記録し、回答の整合性を確認。LADR-007 を更新し、LADR-011 を追加 |
| 2026-11-29 08:50 | 第 1 ゲート通過 | 全 36 件の Q が解決済みで、6 観点を確認済み。簡易 ADR が回答と一致することを確認し、検討用 Markdown の合意版を版 4 として最終仕様版 4 の作成に着手 |
| 2026-11-29 09:43 | 最終仕様版 4 の追記 | 承認前の確認で、受入検証の手順 4 を CRLF のコピーにし、「対象外と制限」に、起動オプションの文字列が見えること、`env_init` が非公開の構成で回復できないこと、起動初期化の寿命・再試行・出力・`--confirm` の扱いを追記した。版は 4 のまま |
| 2026-11-29 09:50 | 第 2 ゲートの通過 | 最終仕様版 4 の承認を受領し、作業 WBS の 8 に着手 |
| 2026-11-29 10:11 | 作業の実施と受入検証 | 8.1 から 8.8 を実施。CI の 3 OS だけが未確認。第 3 ゲートの承認を依頼 |
| 2026-11-29 10:35 | 第 3 ゲートの通過 | 成果物の承認を受領。残課題一覧は解消済みとして残し、記録を `docs/prompts/past/` に移す |

## 反映と検証の記録

### 4.1 環境の取得

- 対応箇所: `internal/sessionenv/` (新規: 書き出し役、一時ディレクトリ、差分の計算、`Snapshot`)、`internal/proc/capture.go`、`env_lookup.go`、`lookup_windows.go`、`lookup_unix.go` (新規)、`internal/proc/proc.go` (`Environment` の切り出し、argv を子プロセスの `PATH` で解決)、`cmd/host-shell/main.go` と `internal/testutil/testutil.go` (`sessionenv.Serve` の呼び出し)
- 検証結果 (Windows 11、go1.27.4): `go build ./...`、`go vet ./...`、`go test ./...`、`gofmt -l .` が成功
- 実測 (この PC): Go の `exec.Command` は argv を親の `PATH` で解決する (子プロセスの `PATH` での解決に変更して確認)。`os.Environ()` に `=` で始まる名前はない。PowerShell の連結は Windows PowerShell 5.1.26100.10068 と pwsh 7.7.0 で、成功、コマンドレットの失敗、ネイティブ コマンドの終了コード 7、`exit 9` のすべてが期待どおり。`cmd` で `%HOST_SHELL_ENV_CAPTURE_EXE%` はバッチの実行前に展開され、`call` の有無に関わらず書き出し役が動く。何もしない初期化で変わる変数は `cmd` と Windows PowerShell 5.1 ではなし、pwsh 7 では `PATH`。Linux の `sh` と `bash` は CI で確認する
- 最終仕様版 3 への対応: つなぎ方を `WrapCapture` (初期化の直前と後に書き出す) に改め、書き出し先を `before.json` と `after.json` にした。pwsh 7 で `PATH` から自分の場所を除いて起動し、起動時に `WindowsApps\Microsoft.PowerShell_8wekyb3d8bbwe` が足されても差分が空になることをテストで確認。argv の解決の関数に説明のコメントを加えた。Claude Code が `go vet ./...` と `internal/proc`、`internal/sessionenv`、`cmd/host-shell` のテストを再実行して成功を確認

### 4.2 セッション環境の保持と適用

- 対応箇所: `internal/sessionenv/store.go` (新規: `Store`、`Get`、`Replace`、`Clear`、`Lock`)、`internal/tools/exec.go` (`withSessionEnv` を `exec_run` と `job_start` だけに適用)、`internal/tools/tools.go` (`Deps.SessionEnv`)、`internal/server/server.go` (`Session.SessionEnv`。渡されない場合は `New` で作成)
- 検証結果 (Windows 11、go1.27.4): `go build ./...`、`go vet ./...`、`go test ./...`、`gofmt -l .` が成功
- 未完了: `go test -race` は、この PC に C コンパイラがないため未実施。CI の Linux で確認する

### 4.3 初期化ツールと消去の手段の追加

- 対応箇所: `internal/tools/env.go` (新規: `env_init`、`env_clear`、制限の検査、操作ログの `session_env_init` と `session_env_clear`)、`internal/tools/system.go` (`sys_get_info` の `session_env`)、`internal/tools/catalog_test.go`、`internal/tools/env_test.go`、`internal/tools/main_test.go`
- 検証結果 (Windows 11、go1.27.4): `go build ./...`、`go vet ./...`、`go test ./...`、`gofmt -l .` が成功。MCP 経由の手動の確認で、`cmd` の `env_init` で設定した変数が、後の `exec_run` で見えた (`applied=true`、`added=[HOST_SHELL_MANUAL_43]`、`stdout="visible"`)

### 4.4 テストの追加

- 対応箇所: `internal/server/session_env_test.go`、`session_env_unix_test.go`、`session_env_windows_test.go`、`session_env_policy_test.go`、`session_env_audit_test.go` (新規)、`internal/server/server_test.go` と `internal/cli/cli_test.go` (更新)。製品のコードの修正はなし
- 検証結果 (Windows 11、go1.27.4): `go test ./...` が成功 (`internal/server` 45.5 秒)。Windows PowerShell 5.1 と pwsh 7.7.0 の両方の場合を含む
- 検証結果 (Linux): この PC の WSL (Oracle Linux 8、x86_64) で、Windows 上で作った Linux 用のテスト バイナリ (`GOOS=linux`、`CGO_ENABLED=0`) を実行し、`internal/sessionenv`、`proc`、`tools`、`server`、`cli` が成功。`sh`、`bash`、pwsh の初期化を含む。最初の実行で CLI のテストが Linux でも `cmd` を使っていたため失敗し、テストを直して再実行した

### 4.5 エージェントが用途を利用者に提案できる MCP の案内

- 対応箇所: `internal/tools/help.go` (`instructions` に、`env_init` の公開時だけ提案の流れの 1 項目と、`exec_run` の項目の 1 文)、`internal/tools/help/commands.md`、`windows.md`、`policy.md`、`overview.md`、`limits.md`、`internal/tools/exec.go` (`exec_run` の説明に 1 文)、`internal/tools/help_env_test.go` (新規)
- 検証結果 (Windows 11、go1.27.4): `go build ./...`、`go vet ./...`、`go test ./...`、`gofmt -l .` が成功。Claude Code が `instructions` の文面と `windows`、`policy` の話題を確認し、`session_env` を先に確かめること、利用者にスクリプトを尋ねて同意を得てから実行すること、私的なパスを含まないことを確認
- 提案 (未反映): 改行が LF だけの `.cmd` を `cmd` が読み違える点 (BL-002 で判明) を `windows` の話題に加えるかを、第 3 ゲートで確認する

### 4.6 エージェントが用途を利用者に提案できるスキルの更新

- 対応箇所: `.agents/skills/host-shell-connect/SKILL.md` (登録の確認の後の段落、節 `Optional build tool environment`、`Report` の 1 項目)、`.agents/skills/host-shell-cli/SKILL.md` (節 `Set up a build environment`、`Permissions` の注意)。他のスキルは変更なし
- 検証結果: `go test ./...` が成功。スキルのスクリプトの実行権限の検査 (19 件) が成功。CLI の例は `bash -n` と引数の解釈で確認。Claude Code が追記の文面を確認

### 4.7 正本ドキュメントへの反映

- 対応箇所: `docs/ja/session-env.md` と `docs/en/session-env.md` (新規)、`reference.md`、`user-guide.md`、`cli-without-mcp.md`、`operations.md`、`development.md`、`client-proxy.md`、`remote-dns.md` (日英)、`README.md`、`docs/README.md`。コードのコメントだけの追加 (`cmd/host-shell/main.go`、`internal/sessionenv/sessionenv.go`、`internal/proc/proc.go`、`capture.go`、`internal/tools/exec.go`、`env.go`)
- 検証結果: 追加した行に、全角の括弧とコロン、水平線、私的なパスや端末名、`docs/prompts` へのリンク、経緯の言葉がないことを検索で確認。相対リンクの解決を確認。Claude Code が `session-env.md` を読み、日本語版の CLI の例で `exec_run` の入力が抜けていた点と、「書き出し役」の説明の不足を日英とも修正
- 未完了: 「検証済みの範囲」の CI と実際の MSVC の取り込みは未検証のまま。4.9 と CI の結果で更新する

### 4.8 局所テストおよび機械的検証

- 検証結果 (Windows 11、go1.27.4): `go build ./...`、`go vet ./...`、`gofmt -l .`、`git diff --check`、`go test ./...` (全 22 パッケージ) が成功
- 検証結果 (Linux): `GOOS=linux` の `go vet ./...` が成功。テスト バイナリを作れた 22 パッケージを WSL (Oracle Linux 8、x86_64) で実行し、21 パッケージが成功。`cmd/host-shell` の 3 件 (`TestForwardStdio`、`TestForwardStdioPermissions`、`TestProxyStdio`) は、テストの中で `go build` を呼び、WSL に Go がないため失敗 (`exec: "go": executable file not found`)。今回の変更とは関係しない
- 未確認: CI の 3 OS (Ubuntu、Windows、macOS)

### 4.9 受入検証

- 記録: `docs/prompts/past/261128-session-init-validation.md`
- 検証結果: この PC (Windows 11、x64) で、SSH を使わず接続先を直接起動し、CRLF にした `Add-VSBT-Env-x64.cmd` のコピーを `env_init` で取り込んだ。`powershell`、`cmd`、`argv` の 3 通りで `cl.exe` (MSVC 19.50) によるビルドと実行、再初期化で `PATH` が伸びないこと、失敗する初期化の後も環境が保たれること、`env_clear`、操作ログに値が残らないこと、一時ディレクトリが残らないことを確認。`env_init` の所要は約 470 ミリ秒
- 経過: 1 回目は起動環境に Visual Studio の開発環境変数が残っており、`INCLUDE` などが `changed` と判定された (判定は正しい)。2 回目は起動環境からそれらの変数を除いた。手順 7 の最初の確認は、確認用のコマンド (PowerShell 5.1 での `&&`) の誤りで失敗したため、Claude Code が正しいコマンドで手順 7 から 9 を再実行した
- 正本への反映: `docs/ja/session-env.md` と `docs/en/session-env.md` の「実際の MSVC 環境の取り込み」を検証済に更新

### 6.1 指摘への対応

- 対応箇所: `internal/tools/help/windows.md` (改行が LF だけの `.cmd` を `cmd` が読み違え、`applied: true` でも期待した変数が入らない場合があることと、その確かめ方)
- 検証結果: `go test ./internal/tools/...` が成功

### 8 BL-001 (起動時の初期化) の実施

- 対応箇所: `internal/config/config.go` (`InitShell`、`InitCommand`、`InitTimeout`、検査、`StartupInitTimeout`)、`cmd/host-shell/main.go` (3 オプション)、`internal/sessionenv/store.go` (`state`、`source`、失敗理由、待機の障壁)、`internal/tools/env.go` (`planEnvInit` と `captureEnv` への分割、`RunStartupInit`、`waitStartup`、`startupError`)、`internal/tools/exec.go` (`exec_run` と `job_start` の待機と失敗時のエラー)、`internal/tools/system.go` (`session_env` の `state` と `source`)、`internal/server/server.go` (受信ミドルウェアで最初の要求を受けたときに開始、停止関数で取り消して待つ)、`.agents/skills/host-shell-connect/scripts/probe.sh` (`HOST_SHELL_PROBE_QUOTE`)
- テスト: `internal/server/session_env_startup_test.go`、`internal/sessionenv/store_state_test.go`、`cmd/host-shell/init_test.go`、`cmd/host-shell/probe_test.go` と `.agents/skills/host-shell-connect/tests/probe.test.sh` (新規)、`internal/tools/help_env_test.go` (更新)
- 実装時の確認: 使用している go-sdk v1.8.0 がこの PC のインメモリ接続で取り決める MCP の版 `2026-07-28` では、クライアントが `notifications/initialized` を送らず、`InitializedHandler` は呼ばれなかった。そのため、開始の契機を「接続後に最初の要求 (通常は `initialize`) を受けたとき」とした。`initialize` は応答を返した後に開始し、それ以外の要求は処理の前に開始する。最終仕様の「MCP の接続が成立してチャネルが使えるようになった後」の範囲内の実装の選択
- 検証結果 (Windows 11、go1.27.4): `gofmt -l .` が空、`go vet ./...` (windows、`GOOS=linux`、`GOOS=darwin`) が成功、`go test ./...` 全 22 パッケージが成功。追加・変更したテキスト ファイルは UTF-8 (BOM なし)、LF
- 受入検証: `261128-session-init-validation.md` の「起動時の初期化の受入検証」。手順 1 から 5 がすべて検証済。Windows PowerShell 5.1 から渡す値の二重引用符は `\"` と書く必要があることを確認し、`session-env.md` に記載した
- 正本への反映: `docs/ja/` と `docs/en/` の `session-env.md`、`reference.md`、`operations.md`、`user-guide.md`、`cli-without-mcp.md`、`development.md`、`README.md`、`help_get` の話題、`instructions`、両スキル
- CI: PR #11 の GitHub Actions で 3 OS の `go test` と Ubuntu の `go test -race` が成功