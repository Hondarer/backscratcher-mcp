<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-11 18:27:00 JST
最終更新エージェント: claude code (session_01KJc53T4iC8qNguacpVdfYs)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration8-overview.md (全体管理文書)、261211-backlog-iteration8-discussion.md (検討用 Markdown)、261211-backlog-iteration8-lightadr.md (簡易 ADR)、261211-backlog-iteration7-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: なし
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の途中です。全体管理文書の再開手順に従ってください。
-->

# 261211 残課題対策 8 残課題一覧

ファイル名: `261211-backlog-iteration8-backlog.md`

## 案件の識別

案件名: `261211-backlog-iteration8`  
作成日: `2026-12-11`  
整理状態: 随時追記中

この文書は、案件 `261211-backlog-iteration8` の作業中に気付いた事項と、先送りの決定の記録です。案件の終わりに整理します。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-182 | CI で、記録のなかった断続的なテストの失敗が 4 件ある | 作業中摘出 / テスト | 中 | 対応中 (今回の対象。[Q-005](261211-backlog-iteration8-discussion.md#q-005-bl-182-記録のなかった断続的な失敗の扱い) は A) |
| BL-183 | CI の `skills-windows` ジョブで、PSScriptAnalyzer の取得が失敗した | 作業中摘出 / CI | 低 | 対応中 (今回の対象。[Q-006](261211-backlog-iteration8-discussion.md#q-006-bl-183-psscriptanalyzer-の取得の失敗の扱い) は A) |

## BL-182 CI で、記録のなかった断続的なテストの失敗が 4 件ある

### 概要と問題点

- **現状の事象**: 記録の変更だけのブランチ (コードは `main` と同じ) の CI で、次の 4 件のテストが失敗しました。どの残課題一覧にも記録がありません。
    - `internal/channel` の `TestRelayPassesResetToStream` (`test (ubuntu-latest)` の `go test -race`、run 48180154912): `read "partial", <nil>; want the data and ErrAborted`
    - `internal/server` の `TestStartupInitFailureAndRecovery/env_init` (同、run 48191360967): `audit log lacks the failed startup record`
    - `internal/forward` の `TestConnectionsAndClosedEvents/remote/connection_reset` (`test (ubuntu-latest)`、run 48427860780): 閉じたときのイベントの理由が `connection reset` でなく `closed by peer`
    - `internal/server` の `TestSessionEnvExecAndJobs` (`test (windows-latest)`、run 48701173655): `job_start pty=true output = ""`
- **本来あるべき姿**: テストが、CI で安定して成功すること。実装に不具合があれば直っていること。

### 経緯と見送り理由

- **摘出契機**: 案件 `261211-backlog-iteration8` の棚卸しで、CI の失敗の記録 (2026-12-06 からの 400 回の実行) をテストの名前で調べて見つけました。
- **扱い**: 2026-12-11 18:23 JST の回答 ([Q-005](261211-backlog-iteration8-discussion.md#q-005-bl-182-記録のなかった断続的な失敗の扱い) は A) で、4 件とも今回の対象にし、原因の調査から行うと決まりました。補足は「不安定要素は残しておくべきではない。」です。

### 影響範囲とリスク

- **影響対象**: `internal/channel`、`internal/server`、`internal/forward` のテストと、場合によって実装
- **放置した場合のリスク**: CI とリリースが、変更と無関係に失敗します。実装の問題の場合は、利用者に誤った結果が返ります (たとえば、ConPTY のジョブの出力の取りこぼし)。

### 推奨される対応策

- **恒久対応案**: テストごとに、手元の繰り返し (`-race`、`-count`、CPU を絞った負荷) で再現し、テストの待ち方の問題か、実装の問題かを切り分けて直します。
- **参考情報**: run 48180154912、48191360967、48427860780、48701173655

## BL-183 CI の `skills-windows` ジョブで、PSScriptAnalyzer の取得が失敗した

### 概要と問題点

- **現状の事象**: run 48699677887 の `skills-windows` ジョブが、`Install-Module PSScriptAnalyzer` の `End of Central Directory record could not be found.` (取得した zip の破損) で失敗しました。CI の定義 (`.github/workflows/ci.yml`) には、取得の再試行がありません。
- **本来あるべき姿**: 一時の取得の失敗で、ジョブが失敗しないこと。

### 経緯と見送り理由

- **摘出契機**: 案件 `261211-backlog-iteration8` の棚卸しで見つけました。前の案件では、再実行で通りました。
- **扱い**: 2026-12-11 18:23 JST の回答 ([Q-006](261211-backlog-iteration8-discussion.md#q-006-bl-183-psscriptanalyzer-の取得の失敗の扱い) は A) で、取得の再試行を CI の定義に加えると決まりました。補足は「3回程度、リトライを入れる。」です。回数の数え方と間隔は Q-022 と Q-019 で確認中です。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml` の `skills-windows` ジョブ
- **放置した場合のリスク**: 同じ失敗のたびに、手で再実行が要ります。

### 推奨される対応策

- **恒久対応案**: 取得を数回まで再試行します。または、外の要因の一時の失敗として容認します。
- **参考情報**: run 48699677887
