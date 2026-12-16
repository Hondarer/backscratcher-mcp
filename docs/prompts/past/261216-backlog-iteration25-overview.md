<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-16 19:25:11 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-backlog.md` (対策元の残課題一覧)
下流文書: `261216-backlog-iteration25-discussion.md`、`261216-backlog-iteration25-lightadr.md`、`261216-backlog-iteration25-design.md` (未作成)、`261216-backlog-iteration25-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書と最新の検討用 Markdown、対象成果物の実態を照合し、作業 WBS の `← **CURRENT**` (並行待機時は `🔁️`) から再開します。
-->

# 261216 残課題対策 25 全体管理

ファイル名: `261216-backlog-iteration25-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown ([261216-backlog-iteration25-discussion.md](261216-backlog-iteration25-discussion.md)) に、決定事項は簡易 ADR ([261216-backlog-iteration25-lightadr.md](261216-backlog-iteration25-lightadr.md)) に記載します。

## 案件の識別

検討 ID: `261216-backlog-iteration25`

検討用 Markdown の版: 1

状態: 完了

## 作業 WBS と進捗管理

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる末端項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 対策元残課題一覧 (`261213-broad-review-backlog.md`) の未着手課題の調査、対策元 `backlog.md` の開始記録、および決定 `LADR-001`、`LADR-002` (対象範囲。ユーザーの指示。`BL-064` の追加を含む) の作成
    - ✅ 1.2. 課題・論点の抽出と確認項目 ([Q-001](261216-backlog-iteration25-discussion.md#q-001-推進体制と委譲方針)〜[Q-007](261216-backlog-iteration25-discussion.md#q-007-bl-049-複数ホストの横断の形)) の作成
    - ✅ 1.3. ユーザー回答の受付と記録 (版 1: Q-001〜Q-007)
    - ✅ 1.4. 回答検証と簡易 ADR 反映 (`LADR-003`〜`LADR-009`)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 自動通過。合意版は検討用 Markdown の版 1)
- ✅ 3. 最終仕様 (`design.md`) の作成と承認の受付 (第 2 ゲート)
    - ✅ 3.1. 最終仕様 ([261216-backlog-iteration25-design.md](261216-backlog-iteration25-design.md)) の作成
    - ✅ 3.2. ユーザーの承認の受付 (2026-12-16 17:42 JST 承認)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 計画文書 (この案件の記録と対策元 `backlog.md`) の PR 作成・CI 確認・`main` へのマージ (PR #339)
    - ✅ 4.2. フェーズ 1 (`BL-050`〜`BL-053`) の委譲・レビュー (worktree `wt-25a`)
    - ✅ 4.3. フェーズ 2 (`BL-049`) の委譲・レビュー (worktree `wt-25b`)
    - ✅ 4.4. フェーズ 3 (`BL-064`) の委譲・レビュー (worktree `wt-25c`)
    - ✅ 4.5. 各フェーズのドキュメントの更新、ローカル検証、実装 PR の CI 全 14 ジョブ確認・マージ (PR #341、#342、#340)
    - ✅ 4.6. 第 3 ゲートの承認の後に見つかった `main` の CI の不安定なテストの修正 (`BL-065`。ユーザーの指示。PR #344)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート・終了処理。2026-12-17 05:37 JST 承認。リリース `v20261217.0.0`)
## 対象と参照資料

対象成果物: `internal/server/`、`internal/bridge/` (フェーズ 1、`BL-050`〜`BL-053`)、`internal/cli/`、`cmd/backscratcher/` (フェーズ 2、`BL-049`)、`.github/workflows/ci.yml`・`scripts/check-completion.sh` (フェーズ 3、`BL-064`)、`internal/askpass/` と不安定なテスト (`BL-065`)、`docs/ja/`・`docs/en/` と埋め込みヘルプ

今回の対象範囲: 対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の `BL-049`、`BL-050`、`BL-051`、`BL-052`、`BL-053`、`BL-064` ([LADR-002](261216-backlog-iteration25-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))、`BL-065` (第 3 ゲートの承認の後にユーザーの指示で追加)。`BL-063` はユーザーの画面の操作が要るため対象外

書き込み可能な検討文書: この文書、検討用 Markdown ([261216-backlog-iteration25-discussion.md](261216-backlog-iteration25-discussion.md))、簡易 ADR ([261216-backlog-iteration25-lightadr.md](261216-backlog-iteration25-lightadr.md))、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))、最終仕様 ([261216-backlog-iteration25-design.md](261216-backlog-iteration25-design.md))

参照資料と版: `main` (`d1f41b5` 以降。記録は PR #336、#337 のマージ後の `main` に合わせる)、先行案件 `261216-backlog-iteration24` の計画文書と実装の PR (#334、#335)、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md))

## 質問一覧

各 Q の本文は検討用 Markdown ([261216-backlog-iteration25-discussion.md](261216-backlog-iteration25-discussion.md)) にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261216-backlog-iteration25-discussion.md#q-001-推進体制と委譲方針) | 推進体制と委譲方針 | 解決済み | なし | [LADR-003](261216-backlog-iteration25-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) |
| [Q-002](261216-backlog-iteration25-discussion.md#q-002-検証範囲とリリース方針) | 検証範囲とリリース方針 | 解決済み | なし | [LADR-004](261216-backlog-iteration25-lightadr.md#ladr-004-検証範囲とリリース方針) |
| [Q-003](261216-backlog-iteration25-discussion.md#q-003-bl-050-調査の手順-prompts-の範囲) | BL-050 調査の手順 (Prompts) の範囲 | 解決済み | なし | [LADR-005](261216-backlog-iteration25-lightadr.md#ladr-005-bl-050-調査の手順-prompts) |
| [Q-004](261216-backlog-iteration25-discussion.md#q-004-bl-051-resource-templates-の範囲) | BL-051 Resource Templates の範囲 | 解決済み | なし | [LADR-006](261216-backlog-iteration25-lightadr.md#ladr-006-bl-051-resource-templates) |
| [Q-005](261216-backlog-iteration25-discussion.md#q-005-bl-052-completions-の範囲) | BL-052 Completions の範囲 | 解決済み | Q-003, Q-004 | [LADR-007](261216-backlog-iteration25-lightadr.md#ladr-007-bl-052-completions) |
| [Q-006](261216-backlog-iteration25-discussion.md#q-006-bl-053-logging-の通知の範囲) | BL-053 Logging の通知の範囲 | 解決済み | なし | [LADR-008](261216-backlog-iteration25-lightadr.md#ladr-008-bl-053-logging-の通知) |
| [Q-007](261216-backlog-iteration25-discussion.md#q-007-bl-049-複数ホストの横断の形) | BL-049 複数ホストの横断の形 | 解決済み | なし | [LADR-009](261216-backlog-iteration25-lightadr.md#ladr-009-bl-049-複数ホストの横断) |

## 対象成果物と合意版

最終仕様の設計書: [261216-backlog-iteration25-design.md](261216-backlog-iteration25-design.md)

検討用 Markdown の合意版 (第 1 ゲート): 版 1 (Q-001〜Q-007)

最終仕様の合意版 (第 2 ゲート): `261216-backlog-iteration25-design.md` (2026-12-16 17:42 JST 承認)

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-16 15:51 | 案件の開始・WBS 1.1〜1.2 完了 | ユーザーより次案件の計画の指示 (「iteration25を。作業内容としてユーザーが介在しなくていいものは全部処置したい。」) を受領。未着手課題 (優先度「低」6 件) のうち、画面の操作が要る `BL-063` を除く 5 課題を対象とする `LADR-002` を作成。MCP の機能の SDK の対応と既存の中継 (ヘルプの Resources、`notifications/message`) を調べ、推進体制、検証範囲、各課題の振る舞いの確認項目 (Q-001〜Q-007) を 1 つの版にまとめて作成。対策元 `backlog.md` の対象 5 課題を「検討中」に更新 |
| 2026-12-16 17:26 | 対象の追加 (`BL-064`) | 先行案件 `261216-backlog-iteration24` の残課題の確認で、CI で確かめられるのに未検証のシェルの補完 (zsh、fish、macOS の bash・zsh、Git Bash) を報告。ユーザーの指示 (「zsh・fish・macOS・Git Bash での補完の確認を CI に加える作業を、新しい課題 BL-064 として iteration25 の対象に加えてよい」) により、対策元 `backlog.md` に `BL-064` (検討中) を加え、`LADR-002` の対象をフェーズ 3 を含む 6 課題に更新。振る舞いは課題の推奨対応策のとおりで、確認項目は加えない |
| 2026-12-16 17:30 | WBS 1〜2 完了・最終仕様の作成 | ユーザーより回答の記入の通知 (「…discussion.md を書いた」) を受領。Q-001〜Q-007 はすべて推奨の A。`LADR-003`〜`LADR-009` を作成し、第 1 ゲートを自動で通過。接続先の Logging は SDK の動作で `setLevel` の前は送られず、`bridge` が接続先へ水準を指定していないことを確認し、最終仕様に `bridge` の `setLevel` を含めた。最終仕様を作成し、ユーザーへ承認を依頼 |
| 2026-12-16 17:42 | 第 2 ゲート承認・WBS 4 開始 | ユーザーより最終仕様の承認 (「承認」) を受領。計画文書の PR を作成し、フェーズ 1〜3 を別々の worktree で `kiro-cli` (`auto`) へ並行して委譲 |
| 2026-12-16 19:25 | WBS 4 完了・第 3 ゲート待ち | 3 つのフェーズを `kiro-cli` (`auto`) から受け取りレビュー。ローカルの `gofmt`、4 OS の `go vet`、`go test ./...`、`make check` を確認 (2 つの worktree の確認を同時に動かしたため、systemd のジャーナルを使う既存のテスト `TestLogQuerySinceStopsAndPages` が互いの記録を読んで失敗。単独では通過)。フェーズ 1 の PR #341 とフェーズ 2 の PR #342 は CI 全 14 ジョブ成功でマージ。フェーズ 3 の PR #340 は、追加した確認が先行案件 `261216-backlog-iteration24` の補完の不具合を 2 件検出 (macOS の bash 3.2 で、引用した配列の切り出しが `IFS` の改行でつながり、2 語以上の後の候補が出ない。fish で候補とともにファイル名が出る)。補完のスクリプトとゴールデンのファイルを修正し、CI 全 14 ジョブ成功でマージ (`e09960f`)。CI のログで、Linux (amd64、arm64) の bash・zsh・fish、macOS (2 つのランナー) の bash 3.2・zsh、Windows の Git Bash と PowerShell の補完の確認がすべて `ok` であることを確認。ユーザーへ成果物の承認を依頼 |
| 2026-12-17 05:37 | 第 3 ゲート承認・リリースの失敗 | ユーザーより成果物の承認 (「承認」) を受領。JST の日付が変わったため、タグを `v20261217.0.0` として `main` `7a0378e` (PR #343 のマージ) から GitHub Release を発行。リリースのワークフローの `dns-lib` ジョブが Docker Hub からの `almalinux:8.10` の取得で失敗 (回数の制限 (429) と認証の失敗)。再実行も同じ失敗 |
| 2026-12-17 07:03 | 対象の追加 (`BL-065`) | リリースの失敗を調べる中で、`main` への push の CI が時間に依存するテスト 4 件 (`TestAskpass`、`TestSlowAcksKeepSession`、`TestSearchFindDetails`、`TestFsReadTailLinesProc`) でときどき失敗していることを報告。ユーザーの指示 (「不安定なテストはこのまま対策を」) で `BL-065` として対象に加え、原因を調べて PR #344 で修正。`askpass` の FIFO の置き換えの順序の競合は、`exec_sudo` の 2 回目以降のパスワードの受け渡しにも関わる |
| 2026-12-17 07:42 | リリース・案件完了 | Docker Hub の回復を待ってリリースのワークフローを再実行し、成功。GitHub Release `v20261217.0.0` (`main` `7a0378e`) の資産 3 件 (`tar.gz`、`zip`、`SHA256SUMS`) を確認。`BL-065` の修正 (PR #344、`58f7d0f`) はこのリリースに含まれず、次のリリースに入る。対象 7 課題がすべて対応済となったため、案件の記録を `docs/prompts/past/` へ移動 |

## 反映と検証の記録

| 対象 | 反映先 | 検証 |
| --- | --- | --- |
| 計画文書 (記録 4 件と対策元 `backlog.md`) | PR #339 | CI 全 14 ジョブ通過 |
| `BL-050` (Prompts) | PR #341 | 単体テスト (有効なツールに応じた登録、本文のツールの名前の実在、`bridge` 経由の取得) |
| `BL-051` (Resource Template) | PR #341 | 単体テスト (テキストと `blob`、上限、ポリシーの拒否、確認が要る設定での拒否、伏せ字、操作ログ、`bridge` 経由) |
| `BL-052` (Completions) | PR #341 | 単体テスト (パスの候補、上限と `hasMore`、`since` の候補、`bridge` 経由) |
| `BL-053` (Logging の通知) | PR #341 | 単体テスト (各事象と水準、`setLevel` の前は送らないこと、抑止、`bridge` の `setLevel` と中継)。各 MCP クライアントでの表示は未検証 |
| `BL-049` (複数の `--session` の `call`) | PR #342 | 単体テスト (`-race` を含む。結果の形、片方の失敗、読み取りでないツールの拒否、終了コード) |
| `BL-064` (CI の補完の確認) と補完の修正 | PR #340 | CI のログで、Linux の bash・zsh・fish、macOS の bash 3.2・zsh、Git Bash、PowerShell 5.1・7 の確認が `ok` |
| `BL-065` (不安定なテスト) | PR #344 | ローカルで 4 OS の `go vet`、`TestAskpass` の 30 回の繰り返しと `-race` での 10 回、対象 4 パッケージの全テスト。CI 全 14 ジョブ通過 |

Table: 反映と検証の記録
