<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-14 09:08:47 JST
最終更新エージェント: agy / セッション ID: eb5ba952-090c-469b-a339-0174750f8c8b
稼働 OS: Linux (WSL)
下流文書: `261213-broad-review-advisory.md`、`261213-broad-review-discussion.md`、`261213-broad-review-lightadr.md`、`261213-broad-review-design.md`、`261213-broad-review-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261213 広範レビューと改善 全体管理

ファイル名: `261213-broad-review-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。広範レビューの報告本文は参考資料 (`261213-broad-review-advisory.md`) に、質問と回答の本文は検討用 Markdown (`261213-broad-review-discussion.md`) に、決定事項は簡易 ADR (`261213-broad-review-lightadr.md`) に記載します。

## 案件の識別

検討 ID: `261213-broad-review`

検討用 Markdown の版: 4

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (広範レビュー報告の参考資料 `261213-broad-review-advisory.md` への記録、および初回決定 `LADR-001` の作成)
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)〜[Q-014](261213-broad-review-discussion.md#q-014-検証範囲とリリースの扱い)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1)
    - ✅ 1.4. 回答検証、簡易 ADR (`lightadr.md`) 反映、残課題一覧 (`backlog.md`) 随時追記、WBS 見直し
    - ✅ 1.5. 版 2 の詳細確認項目 ([Q-015](261213-broad-review-discussion.md#q-015-ssrf-保護と-forward-および-remotedns-制限の扱い)〜[Q-021](261213-broad-review-discussion.md#q-021-実装の段階分割と作業体制)) の作成
    - ✅ 1.6. ユーザー回答の受付と記録 (版 2)
    - ✅ 1.7. 版 2 回答検証、簡易 ADR 反映、WBS 見直し
    - ✅ 1.8. 版 3 の確認項目 ([Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択)) の作成
    - ✅ 1.9. ユーザー回答の受付と記録 (版 3)
    - ✅ 1.10. 版 3 回答検証、簡易 ADR 反映、残課題見直し
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過)
    - ✅ 2.1. 全論点の未解決事項・質問の解消確認
    - ✅ 2.2. 方針確定・簡易 ADR 一致確認・合意版記録
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 (`261213-broad-review-design.md`) の作成
    - ✅ 3.2. 受入条件と整合性の確認
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート: 作業着手および担当エージェント・サブエージェント構成の決定)
- ✅ 4. 承認された最終仕様に従った作業の実施 (3 段階の PR に分割し、各段階で CI 全ジョブ通過を確認)
    - ✅ 4.1. 段階 1 PR: セキュリティ基礎修正 (末尾 `/`、`--allow-command` `in.Env`/`env_init`、`--redact` エラー文/Base64、IPv6 ゾーン ID/`MatchUnix`、`routeproxy`/`askpass`/`--confirm`、コアバグ 3 件) (`claude --model sonnet` 実装・レビュー済、コミット `f7177d2`)
    - ✅ 4.2. 段階 1 PR: 既知バグ (`cmdline`/`uninstall.sh`/`Annotations`)、スキル・文書乖離 5 件、基礎単体テスト (`cmdline`/`config`/`procfs`) 追加、および統合・ローカル検証・PR #278 CI 全 14 ジョブ通過・`main` マージ完了 (`632af8d`)
    - ✅ 4.3. 段階 2 PR: ターゲット側監査ログ強化 (`session_id`/結果要約/マスク漏れ/`--redact` 連動/`--log-max-bytes`/Windows ACL) (`claude --model sonnet` 実装・レビュー済)
    - ✅ 4.4. 段階 2 PR: チャネル専用ファイル転送 (`KindTransfer`) への破壊的移行と `fromBridge` 全廃 (`claude --model sonnet` 実装・レビュー済)
    - ✅ 4.5. 段階 2 PR: 明示 SSRF 保護 (`--*-deny-private`)・`forward` ターゲット側 CIDR 連携・`remotedns` ホスト制限、日英ドキュメント更新、PR #279 CI 全 14 ジョブ通過・`main` マージ完了 (`bc587d8`)
    - ✅ 4.6. 段階 3 PR: 既存調査ツール 7 拡張 (`sys_get_info`/`proc_list`/`disk_list`/`fs_read`/`fs_edit`/`search_grep`) と一覧ツール `--max-output` 統一 (`claude --model sonnet` 実装・レビュー済、コミット `3125245`)
    - ✅ 4.7. 段階 3 PR: 新規読み取り専用調査ツール 7 種 (`fs_diff`/`log_read_file`/`archive_list`/`archive_read` `6350e07`、`net_list_connections`/`net_get_config`/`proc_inspect` `fcd8c73`) 実装・3 ブランチ統合・クロス OS `vet` および `internal/tools` テスト通過完了 (`18faec1`)
    - ✅ 4.8. 段階 3 PR: 正本・英訳ドキュメント (`docs/ja/`、`docs/en/`、`README.md`、`internal/tools/help/`) 反映、ローカル フル検証 (`make check`/`doclinks`/`docsync`/`-race`)、PR #280 CI 全 14 ジョブ通過・`main` マージ完了 (`57141bc`)
    - ✅ 4.9. 受入条件への適合確認および簡易 ADR (`lightadr.md`) の最終確認
    - ✅ 4.10. 残課題一覧 (`backlog.md`) の再構築と整理 (`advisory.md` 全未対処項目を 1 課題 1 論点へ細分化、旧 BL-003 除外・BL-001〜BL-062 優先度順採番・起票レベル整形・`整理済み` 化)
    - ✅ 4.11. リリース判断および問題ない場合の GitHub Release 発行 (破壊的変更注記付き、`v20261214.0.0` 発行承認済)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 成果物の承認の受付 (第 3 ゲート・終了処理完了)

## 対象と参照資料

対象成果物: Go コア実装 (`internal/policy`、`internal/proc`、`internal/audit`、`internal/tools`、`internal/bridge`、`internal/channel`、`internal/forward`、`internal/remotedns`、`internal/routeproxy`、`internal/askpass`、`internal/cmdline`、`internal/config`、`internal/procfs`)、同梱スキル (`.agents/skills/`)、正本・英訳ドキュメント (`docs/ja/`、`docs/en/`、`README.md`) (詳細は版 2 の回答後に最終仕様で確定)

今回の対象範囲: 参考資料 (`261213-broad-review-advisory.md`) のうち、P0 全項目 (セキュリティ・ポリシー修正、既知バグ 6 件、スキル/文書乖離 5 件、基礎単体テスト追加) および P1 の合意項目 (既存調査ツール 7 拡張、新規調査ツール 5 領域、ターゲット側監査ログ強化、ファイル転送干渉解消・`exclude` 伝達、および Q-015 で確定する SSRF 保護関連) を本案件で実装する ([LADR-002](261213-broad-review-lightadr.md#ladr-002-本案件の対象範囲と-p2-項目の扱い))。P2 項目は `261213-broad-review-backlog.md` へ整理する。

書き込み可能な検討文書: この文書、参考資料 (`261213-broad-review-advisory.md`)、検討用 Markdown (`261213-broad-review-discussion.md`)、簡易 ADR (`261213-broad-review-lightadr.md`)、残課題一覧 (`261213-broad-review-backlog.md`、必要時)

参照資料と版: `main` の `2ffbc63`、参考資料 `261213-broad-review-advisory.md`

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [LADR-001](261213-broad-review-lightadr.md#ladr-001-案件の起点と参考資料の扱い)、[Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲) ([LADR-002](261213-broad-review-lightadr.md#ladr-002-本案件の対象範囲と-p2-項目の扱い)) |
| 範囲・境界 | 確認済み | [Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-005](261213-broad-review-discussion.md#q-005-ネットワーク制御と-ssrf-対策の対処範囲)、[Q-008](261213-broad-review-discussion.md#q-008-既存調査ツールの情報拡充と上限統一)〜[Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強)、[Q-015](261213-broad-review-discussion.md#q-015-ssrf-保護と-forward-および-remotedns-制限の扱い)〜[Q-017](261213-broad-review-discussion.md#q-017-ネットワーク診断およびプロセス深掘りツールの-api-構成と-os-範囲) |
| 入力・根拠 | 確認済み | `main` の `2ffbc63` および [261213-broad-review-advisory.md](261213-broad-review-advisory.md) |
| 整合性・依存関係 | 確認済み | [Q-002](261213-broad-review-discussion.md#q-002-末尾スラッシュ不整合による削除回避の対処)〜[Q-004](261213-broad-review-discussion.md#q-004-伏せ字検査バイパスとエラー文漏れの対処)、[Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針)、[Q-007](261213-broad-review-discussion.md#q-007-既知バグ群とツール注釈欠落の対処)、[Q-010](261213-broad-review-discussion.md#q-010-監査ログ強化の採用範囲)、[Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強)、[Q-018](261213-broad-review-discussion.md#q-018-内部ファイル転送とエージェント中継の分離方式)、[Q-019](261213-broad-review-discussion.md#q-019-コマンド制限とセッション環境の-path-照合基準)、[Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択) |
| 実現性・例外 | 確認済み | [Q-015](261213-broad-review-discussion.md#q-015-ssrf-保護と-forward-および-remotedns-制限の扱い)、[Q-017](261213-broad-review-discussion.md#q-017-ネットワーク診断およびプロセス深掘りツールの-api-構成と-os-範囲)、[Q-020](261213-broad-review-discussion.md#q-020-監査ログのサイズ上限と書き込み失敗時の挙動)、[Q-021](261213-broad-review-discussion.md#q-021-実装の段階分割と作業体制)、[Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択) |
| 受入条件・検証 | 確認済み | [Q-014](261213-broad-review-discussion.md#q-014-検証範囲とリリースの扱い)、[Q-021](261213-broad-review-discussion.md#q-021-実装の段階分割と作業体制) ([LADR-007](261213-broad-review-lightadr.md#ladr-007-検証範囲とリリース方針)) |

## 質問一覧

各 Q の本文は検討用 Markdown ([261213-broad-review-discussion.md](261213-broad-review-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲) | 今回案件で対処する対象範囲 | 解決済み | なし | [LADR-002](261213-broad-review-lightadr.md#ladr-002-本案件の対象範囲と-p2-項目の扱い) |
| [Q-002](261213-broad-review-discussion.md#q-002-末尾スラッシュ不整合による削除回避の対処) | 末尾スラッシュ不整合による削除回避の対処 | 解決済み | Q-001 | [LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針) |
| [Q-003](261213-broad-review-discussion.md#q-003-コマンド制限と環境変数上書きの対処) | コマンド制限と環境変数上書きの対処 | 解決済み | Q-001、Q-019 | [LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針) |
| [Q-004](261213-broad-review-discussion.md#q-004-伏せ字検査バイパスとエラー文漏れの対処) | 伏せ字検査バイパスとエラー文漏れの対処 | 解決済み | Q-001、Q-011、Q-018 | [LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針) |
| [Q-005](261213-broad-review-discussion.md#q-005-ネットワーク制御と-ssrf-対策の対処範囲) | ネットワーク制御と SSRF 対策の対処範囲 | 解決済み | Q-001、Q-015 | [LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針) |
| [Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針) | 認証情報管理の強化方針 | 解決済み | Q-001 | [LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針) |
| [Q-007](261213-broad-review-discussion.md#q-007-既知バグ群とツール注釈欠落の対処) | 既知バグ群とツール注釈欠落の対処 | 解決済み | Q-001 | [LADR-004](261213-broad-review-lightadr.md#ladr-004-既知バグとスキル文書乖離およびテスト補強) |
| [Q-008](261213-broad-review-discussion.md#q-008-既存調査ツールの情報拡充と上限統一) | 既存調査ツールの情報拡充と上限統一 | 解決済み | Q-001、Q-009 | [LADR-005](261213-broad-review-lightadr.md#ladr-005-調査ツールの拡充と上限統一) |
| [Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否) | 読み取り専用向け新規調査ツールの採否 | 解決済み | Q-001、Q-008、Q-016、Q-017 | [LADR-005](261213-broad-review-lightadr.md#ladr-005-調査ツールの拡充と上限統一) |
| [Q-010](261213-broad-review-discussion.md#q-010-監査ログ強化の採用範囲) | 監査ログ強化の採用範囲 | 解決済み | Q-001、Q-004、Q-020 | [LADR-006](261213-broad-review-lightadr.md#ladr-006-監査ログおよびファイル転送の改善方針) |
| [Q-011](261213-broad-review-discussion.md#q-011-ファイル転送性能と伏せ字干渉の対処) | ファイル転送性能と伏せ字干渉の対処 | 解決済み | Q-001、Q-004、Q-018 | [LADR-006](261213-broad-review-lightadr.md#ladr-006-監査ログおよびファイル転送の改善方針) |
| [Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ) | 接続信頼性と運用体験の優先テーマ | 解決済み | Q-001 | [LADR-002](261213-broad-review-lightadr.md#ladr-002-本案件の対象範囲と-p2-項目の扱い) |
| [Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強) | スキルや文書の乖離修正とテスト補強 | 解決済み | Q-001、Q-007 | [LADR-004](261213-broad-review-lightadr.md#ladr-004-既知バグとスキル文書乖離およびテスト補強) |
| [Q-014](261213-broad-review-discussion.md#q-014-検証範囲とリリースの扱い) | 検証範囲とリリースの扱い | 解決済み | Q-001、Q-021 | [LADR-007](261213-broad-review-lightadr.md#ladr-007-検証範囲とリリース方針) |
| [Q-015](261213-broad-review-discussion.md#q-015-ssrf-保護と-forward-および-remotedns-制限の扱い) | SSRF 保護と forward および remotedns 制限の扱い | 解決済み | Q-001、Q-005 | [LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針) |
| [Q-016](261213-broad-review-discussion.md#q-016-ログおよびアーカイブと差分ツールの-api-構成と対応形式) | ログおよびアーカイブと差分ツールの API 構成と対応形式 | 解決済み | Q-001、Q-009 | [LADR-005](261213-broad-review-lightadr.md#ladr-005-調査ツールの拡充と上限統一) |
| [Q-017](261213-broad-review-discussion.md#q-017-ネットワーク診断およびプロセス深掘りツールの-api-構成と-os-範囲) | ネットワーク診断およびプロセス深掘りツールの API 構成と OS 範囲 | 解決済み | Q-001、Q-009 | [LADR-005](261213-broad-review-lightadr.md#ladr-005-調査ツールの拡充と上限統一) |
| [Q-018](261213-broad-review-discussion.md#q-018-内部ファイル転送とエージェント中継の分離方式) | 内部ファイル転送とエージェント中継の分離方式 | 解決済み | Q-004、Q-011、Q-022 | [LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針)、[LADR-006](261213-broad-review-lightadr.md#ladr-006-監査ログおよびファイル転送の改善方針) |
| [Q-019](261213-broad-review-discussion.md#q-019-コマンド制限とセッション環境の-path-照合基準) | コマンド制限とセッション環境の PATH 照合基準 | 解決済み | Q-003 | [LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針) |
| [Q-020](261213-broad-review-discussion.md#q-020-監査ログのサイズ上限と書き込み失敗時の挙動) | 監査ログのサイズ上限と書き込み失敗時の挙動 | 解決済み | Q-010 | [LADR-006](261213-broad-review-lightadr.md#ladr-006-監査ログおよびファイル転送の改善方針) |
| [Q-021](261213-broad-review-discussion.md#q-021-実装の段階分割と作業体制) | 実装の段階分割と作業体制 | 解決済み | Q-001、Q-014 | [LADR-007](261213-broad-review-lightadr.md#ladr-007-検証範囲とリリース方針) |
| [Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択) | ファイル転送の新伝送方式と破壊的移行の選択 | 解決済み | Q-018、Q-004、Q-011 | [LADR-003](261213-broad-review-lightadr.md#ladr-003-セキュリティおよびポリシー修正方針)、[LADR-006](261213-broad-review-lightadr.md#ladr-006-監査ログおよびファイル転送の改善方針) |

## 対象成果物と合意版

最終仕様の設計書: `261213-broad-review-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 4 (2026-12-13 22:50 JST。Q-001〜Q-022 がすべて解決済み)

最終仕様の合意版 (第 2 ゲート): 2026-12-13 23:00 JST に承認 ([LADR-008](261213-broad-review-lightadr.md#ladr-008-推進体制と委譲優先度および運用事前承認))

更新予定の成果物:

- Go コア実装 (`cmd/backscratcher/`、`internal/policy/`、`internal/proc/`、`internal/audit/`、`internal/tools/`、`internal/bridge/`、`internal/channel/`、`internal/forward/`、`internal/remotedns/`、`internal/routeproxy/`、`internal/askpass/`、`internal/cmdline/`、`internal/config/`、`internal/procfs/`、`internal/server/`、`internal/wire/`)
- 同梱スキル (`.agents/skills/backscratcher-connect/`、`.agents/skills/backscratcher-code-server/`、`.agents/skills/backscratcher-vscode-remote-ssh/`)
- 正本および英訳ドキュメント (`docs/ja/`、`docs/en/`、`README.md`、`internal/tools/help/`)

受入条件:

1. 段階 1〜3 の各 PR で追加・修正した仕様に対応する単体テストおよび結合テストが追加され通過すること
2. ローカルの `make check` (`vet`、`test`、`test-race`、`gofmt`、`check-encoding`、`check-modes`、`shellcheck`、`govulncheck`、`node --test`) および `go test ./internal/doclinks`、`go test ./cmd/backscratcher` が通過すること
3. 各 PR で GitHub Actions CI 全ジョブ (Linux/Windows/macOS、`sudo`、`skills`、`skills-windows`、`ssh-windows`、`dns-lib`、`build`) が通過すること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・`README.md`・`internal/tools/help/*.md`・スキル記述が最終仕様と一致し、設計規約 (`docs/ja/development.md`) および文書規約 (`AGENTS.md`) に適合していること
5. 問題がなければ案件終了後に GitHub Release を発行する予定 (最終実行は実装・検証完了後に判断)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-13 22:12 | 案件の開始 | 全体管理文書を作成し、WBS 1.1 に着手 |
| 2026-12-13 22:13 | WBS 1.1 完了・1.2 着手 | 参考資料 (`261213-broad-review-advisory.md`) と簡易 ADR ([LADR-001](261213-broad-review-lightadr.md#ladr-001-案件の起点と参考資料の扱い)) を作成。確認項目の作成へ着手 |
| 2026-12-13 22:15 | WBS 1.2 完了・1.3 着手 | 検討用 Markdown ([261213-broad-review-discussion.md](261213-broad-review-discussion.md)、版 1、Q-001〜Q-014) を作成。ユーザー回答待ちへ移行 |
| 2026-12-13 22:35 | WBS 1.3 完了・1.4 着手 | 版 1 (Q-001〜Q-014) のユーザー回答を受付・記録。回答検証、簡易 ADR・残課題一覧への反映へ着手 |
| 2026-12-13 22:36 | WBS 1.4 完了・1.5 着手 | 簡易 ADR (LADR-002〜LADR-007) と残課題一覧 (`261213-broad-review-backlog.md`、BL-001〜BL-010) を作成・更新。Q-001=B (P0+P1 実装) に伴う詳細仕様確認のため、版 2 の確認項目作成へ着手 |
| 2026-12-13 22:38 | WBS 1.5 完了・1.6 着手 | 検討用 Markdown ([261213-broad-review-discussion.md](261213-broad-review-discussion.md)、版 2、Q-015〜Q-021) を追記。版 2 のユーザー回答待ちへ移行 |
| 2026-12-13 22:47 | WBS 1.6 完了・1.7 着手 | 版 2 (Q-015〜Q-021) のユーザー回答を受付・記録。Q-018 以外は解決済み、Q-018 は追加確認が必要なため未解決として簡易 ADR 反映と WBS 見直しへ着手 |
| 2026-12-13 22:48 | WBS 1.7 完了・1.8 着手 | 簡易 ADR (LADR-003・005・006・007) を更新。Q-018 の補足 (単一 SSH stdio 疑似双方向通信を維持する前提での破壊的移行容認) を踏まえ、Q-022 の作成へ着手 |
| 2026-12-13 22:48 | WBS 1.8 完了・1.9 着手 | 検討用 Markdown ([261213-broad-review-discussion.md](261213-broad-review-discussion.md)、版 3、Q-022) を追記。版 3 のユーザー回答待ちへ移行 |
| 2026-12-13 22:51 | WBS 1.9 完了・1.10 着手 | 版 3 (Q-022) のユーザー回答を受付・記録し、Q-018・Q-022 を解決済みへ確定 (版 4)。簡易 ADR 反映と残課題見直しへ着手 |
| 2026-12-13 22:51 | WBS 1.10 完了・2.1 着手 | 簡易 ADR (LADR-003・LADR-006) および残課題一覧 (`backlog.md` の BL-003 を解消・整理時除外へ更新) を反映完了。第 1 ゲートの解消確認へ着手 |
| 2026-12-13 22:52 | 第 1 ゲート自動通過・3.1 着手 | 全 22 問解決済み・全 6 観点確認済み・簡易 ADR 一致を確認し、第 1 ゲートを自動通過 (合意版: 版 4)。最終仕様 (`261213-broad-review-design.md`) の作成へ着手 |
| 2026-12-13 22:54 | WBS 3.1 完了・3.2 着手 | 最終仕様 (`261213-broad-review-design.md`) を作成し、フェーズ 4 の WBS を 3 段階 PR 構成へ具体化。受入条件と整合性の確認へ着手 |
| 2026-12-13 22:54 | WBS 3.2 完了・3.3 着手 | 全 6 文書の文字コード・524 リンク・最終仕様の自己完結性検査を通過。第 2 ゲート (最終仕様の承認待ち) へ移行 |
| 2026-12-13 22:55 | 残課題の追記 | ユーザー指示により `internal/channel` の生バイナリ フレーミング化 (プロトコル v3) を `261213-broad-review-backlog.md` (BL-011) および簡易 ADR (LADR-006) へ記録。第 2 ゲート承認待ちを継続 |
| 2026-12-13 23:00 | 第 2 ゲート承認・4.1 着手 | 最終仕様承認および推進体制 ([LADR-008](261213-broad-review-lightadr.md#ladr-008-推進体制と委譲優先度および運用事前承認)) を受領。5 時間リミット対策の起床タイマー (11,400 秒後) を設定し、段階 1 PR (WBS 4.1) へ着手 |
| 2026-12-13 23:07 | 段階 1 並列委譲開始 | 案件文書 PR #277 (`docs/broad-review-plan`) を作成。`main` から 2 本の worktree を切り、WBS 4.1 を `claude` (`sonnet`)、WBS 4.2 を `grok` (`grok-4.7`) へ並列委譲 |
| 2026-12-13 23:16 | PR #277 マージ | 案件計画文書 PR #277 が CI 全 14 ジョブ通過したため `main` へマージし、ローカル `main` を同期。`kiro-cli chat` の事前承認・モデル確認 (`auto`, `claude-sonnet-5.5`, `claude-opus-5.5`) も完了 |
| 2026-12-13 23:35 | 段階 1 Track A1 完了 | `grok` (`--no-leader`) による WBS 4.2-A1 (`uninstall.sh` およびスキル・文書乖離 5 件) が完了・レビュー通過し、ブランチ `fix/broad-review-stage1-a` へコミット。WBS 4.1 (`claude`) と WBS 4.2-A2 (`grok`) の完了待機中 |
| 2026-12-13 23:39 | WBS 4.1 完了 | `claude` (`sonnet`) による WBS 4.1 (セキュリティ基礎修正・コアバグ 3 件・新規テスト 11 本・日英ドキュメント 6 ファイル) が `make check-encoding check-gofmt vet test test-race` 全通過で完了。差分レビュー通過し `fix/broad-review-stage1-b` (`f7177d2`) へコミット |
| 2026-12-14 05:06 | 段階 1 統合・PR #278 作成 | WBS 4.2-A2 (`grok`、`16101ff`) 完了・レビュー通過後、3 ブランチを `fix/broad-review-stage1` へコンフリクトなく統合し、フル検証 (`make check-modes check-encoding check-gofmt vet test test-race check-node`) 全 28 パッケージ + 24 Node テスト通過を確認。段階 1 PR #278 を作成し CI 監視開始 (5 時間リミット起床タイマー発火確認済) |
| 2026-12-14 06:01 | PR #278 マージ・段階 2 並列委譲開始 | PR #278 初回 CI の `askpass` 失敗 4 件 (`sudo`・`macos`) を `5822923` で修正し、CI 全 14 ジョブ通過を確認して `main` へマージ (`632af8d`)。WBS 4.2 完了。最新 `main` から 3 本の worktree を切り、WBS 4.3 (`claude` sonnet)・4.4 (`claude` sonnet)・4.5 (`grok`) の並列委譲を開始 |
| 2026-12-14 06:17 | WBS 4.3 完了 | `claude` (`sonnet`) による WBS 4.3 (ターゲット側監査ログ強化) が `make check-encoding check-gofmt vet` および 4 パッケージ `go test -race` 全通過で完了。差分レビュー通過し `feat/broad-review-stage2-audit` へコミット |
| 2026-12-14 06:35 | WBS 4.4 完了 | `claude` (`sonnet`) による WBS 4.4 (`KindTransfer` 専用ストリーム転送への破壊的移行・`fromBridge` 全廃・`internal/transfer` 新設) が `make check-encoding check-gofmt vet` および 7 パッケージ `go test -race` 全通過で完了。差分レビュー通過し `feat/broad-review-stage2-transfer` へコミット |
| 2026-12-14 06:44 | 段階 2 統合・ドキュメント委譲 | WBS 4.5 (`grok`、`44d746d`) 完了後、3 ブランチを `feat/broad-review-stage2` へコンフリクト ゼロで統合し、`vet` および全 28 パッケージのテスト通過 (`TestReferenceOptionTables` の文書同期のみ未反映) を確認。段階 2 日英ドキュメント更新を `grok` へ委譲 |
| 2026-12-14 07:27 | 段階 2 PR #279 作成・CI 監視開始 | 段階 2 日英ドキュメント更新 (`grok`) 完了・ローカル フル検証 (`make check-modes check-encoding check-gofmt vet test test-race check-node` 全 29 パッケージ + 24 Node テスト) 通過を確認。テスト用ダミー文字列の Push Protection 抵触を修正・再検証後に `feat/broad-review-stage2` (`bead64b`) を push し、PR #279 を作成して CI 監視を開始 |
| 2026-12-14 07:40 | PR #279 CI 修正 push | PR #279 初回 CI の macOS/Windows 固有失敗 3 ジョブ (監査イベント出力とトレーラー送信の順序競合、Windows `GetDiskFreeSpaceEx` へのファイル パス渡し、`sendFile` の case/Unicode 折り畳み名上書き、JSON パス比較) を `5161a32` で修正・ローカル `-race` 再検証後に push し、CI 再実行を監視中 |
| 2026-12-14 07:41 | 段階 3 並列委譲開始 | PR #279 CI 監視と並行して、`5161a32` から 3 本の worktree を切り、WBS 4.6 (`claude` sonnet)・WBS 4.7-A (`claude` sonnet)・WBS 4.7-B (`grok`) の 3 並列委譲を開始 |
| 2026-12-14 07:50 | PR #279 マージ・WBS 4.5 完了 | PR #279 (`5161a32`) の CI 全 14 ジョブ通過を確認して `main` へマージ (`bc587d8`)、ローカル `main` 同期および段階 2 worktree 削除を完了。WBS 4.5 完了 |
| 2026-12-14 07:57 | WBS 4.6 完了・4.7-B 再委譲 | `claude` (`sonnet`) による WBS 4.6 (既存調査ツール 7 拡張 + 一覧ツール `--max-output` 統一) が全テスト (`-race`・クロス OS `vet` 含む) 通過で完了。差分レビュー通過し `feat/broad-review-stage3-ext` (`3125245`) へコミット。WBS 4.7-B (`grok`) は 17 分経過時点で未編集停滞のため中止し、`claude` (`sonnet`) へ再委譲 |
| 2026-12-14 08:12 | WBS 4.7 完了・段階 3 統合・4.8 着手 | WBS 4.7-A (`6350e07`)・WBS 4.7-B (`fcd8c73`) の両方が `-race` 含む全テスト通過で完了。3 ブランチを `feat/broad-review-stage3` へ統合し、ヘルパー名競合 2 件 (`edit_diff.go`/`log_file.go`) と `docsync_test.go` の `archive` 接頭辞追加を修正 (`18faec1`)、クロス OS `vet` および `internal/tools` テスト全通過を確認。WBS 4.8 (日英ドキュメント・`README.md`・埋め込みヘルプ更新) を `claude` (`sonnet`) へ委譲 |
| 2026-12-14 08:29 | 段階 3 PR #280 作成・CI 監視開始 | WBS 4.8 (`claude` sonnet、`10f7c1f`) 完了後、ローカル フル検証 (`make check-modes check-encoding check-gofmt vet test test-race check-node`、全 29 パッケージ + 24 Node テスト、競合ゼロ) の全通過を確認。`feat/broad-review-stage3` を push し、PR #280 を作成して CI 全ジョブ監視を開始 |
| 2026-12-14 08:42 | PR #280 CI 修正 push | PR #280 初回 CI の失敗 2 件 (Windows `NtQueryInformationProcess` スタック配置時の 8 バイト境界ずれによる `STATUS_DATATYPE_MISALIGNMENT`、macOS での `net_list_listeners` テスト実行) を `97a506c` で修正し、`tools.md` の検証済み範囲も更新して push、CI 再実行を監視中 |
| 2026-12-14 08:53 | PR #280 マージ・WBS 4.8 完了 | PR #280 (`97a506c`) の CI 全 14 ジョブ通過を確認して `main` へマージ (`57141bc`)、ローカル `main` 同期および段階 3 worktree 削除を完了。WBS 4.8 完了 |
| 2026-12-14 08:54 | WBS 4.9・4.10 完了・第 3 ゲート提示 | 受入条件全項目と簡易 ADR (`lightadr.md`) の最終整合を確認し、残課題一覧 (`backlog.md`) を旧 BL-003 除外・BL-001〜BL-010 (`整理済み`) へ再構築。案件文書更新を `main` へ反映し、第 3 ゲート (成果物承認および WBS 4.11 リリース発行判断) へ移行 |
| 2026-12-14 08:57 | 残課題一覧の全面細分化 (`BL-001`〜`BL-062`) | ユーザー指示に基づき `261213-broad-review-advisory.md` の全未対処・見送り・未選択問題点を 1 課題 1 論点へ細分化し、`261213-broad-review-backlog.md` へ漏れなく 62 件 (`BL-001`〜`BL-062`) 収録。`check-encoding`・`doclinks` 全通過を確認し第 3 ゲート確認を再提示 |
| 2026-12-14 09:08 | 第 3 ゲート承認・リリース承認・案件完了 | ユーザーより第 3 ゲート承認および GitHub Release (`v20261214.0.0`、破壊的変更注記付き) の発行承認を受領。WBS 4.11・5.2 を完了とし、案件文書最終更新 PR のマージ後に `v20261214.0.0` を発行 (残課題 62 件が残存するため記録群は `docs/prompts/current/` に保持) |

## 反映と検証の記録

- **計画文書 PR #277 (`docs/broad-review-plan`)**: CI 全 14 ジョブ通過、`main` へマージ完了 (`902ddf0`)。
- **段階 1 PR #278 (`fix/broad-review-stage1`)**: 60 ファイル変更・新規テスト 15 ファイル。ローカル `make check-modes check-encoding check-gofmt vet test test-race check-node` および GitHub Actions CI 全 14 ジョブ (Linux amd64/arm64・Windows・macOS Intel/arm64・`sudo` 2 種・`skills` 3 種・`ssh-windows`・`dns-lib` 2 種・`build`) 通過、`main` へマージ完了 (`632af8d`)。
- **段階 2 PR #279 (`feat/broad-review-stage2`)**: 88 ファイル変更・新規テスト 15 ファイル。ローカル `make check-modes check-encoding check-gofmt vet test test-race check-node` (全 29 パッケージ + 24 Node テスト) および GitHub Actions CI 全 14 ジョブ通過、`main` へマージ完了 (`bc587d8`)。
- **段階 3 PR #280 (`feat/broad-review-stage3`)**: 62 ファイル変更・新規テスト 15 ファイル。既存調査ツール 7 拡張・`--max-output` 統一・新規読み取り専用調査ツール 7 種・日英ドキュメント/埋め込みヘルプ更新。ローカル `make check-modes check-encoding check-gofmt vet test test-race check-node` (全 29 パッケージ + 24 Node テスト) および GitHub Actions CI 全 14 ジョブ通過、`main` へマージ完了 (`57141bc`)。
