<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-12 08:45:30 JST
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
| BL-182 | CI で、記録のなかった断続的なテストの失敗が 4 件ある | 作業中摘出 / テスト | 中 | 対応済 (PR #245〜#248、#252〜#255)。経緯: 対応中 (今回の対象。[Q-005](261211-backlog-iteration8-discussion.md#q-005-bl-182-記録のなかった断続的な失敗の扱い) は A) |
| BL-183 | CI の `skills-windows` ジョブで、PSScriptAnalyzer の取得が失敗した | 作業中摘出 / CI | 低 | 対応済 (PR #243)。経緯: 対応中 (今回の対象。[Q-006](261211-backlog-iteration8-discussion.md#q-006-bl-183-psscriptanalyzer-の取得の失敗の扱い) は A) |
| BL-184 | ユーザーの確認で残った項目 (M-04、M-07 の Linux、M-19) | 過去 backlog からの転記 / 検証 | 低 | 先送り |
| BL-185 | Windows で、書き込みの許可規則 (`--allow-path`、`--transfer-allow-path`) の検査が、ジャンクションをたどらない | 作業中摘出 / 安全 | 中 | 対応済 (PR #249)。経緯: 対応中 (今回の対象。[Q-030](261211-backlog-iteration8-discussion.md#q-030-bl-185-windows-のジャンクションと書き込みの許可規則の扱い) は A。PR-11) |
| BL-186 | `status.sh` の agent host の supervisor の版のずれの警告が未検証 | 作業中摘出 / 検証 | 低 | 対応済 (OPS-03 で確認。文書は PR #251)。経緯: 対応中 (今回の対象。[Q-032](261211-backlog-iteration8-discussion.md#q-032-m-02-の版のずれの警告をこの案件で確かめる方法) は A) |
| BL-187 | `session stop` が、セッションのプロセスの終了を待たずに戻り、文書 (「終了するまで待つ」) とずれる | 作業中摘出 / 実装 | 低 | 対応済 (PR #255)。経緯: 対応中 (今回の対象。[Q-033](261211-backlog-iteration8-discussion.md#q-033-session-stop-がセッションのプロセスの終了を待たないことの直し方) は A) |
| BL-188 | Windows の `KillTree` で、一覧の取得と開く間に PID が再利用されると、無関係のプロセスを止めうる | 作業中摘出 / 実装 | 中 | 対応済 (PR #254)。経緯: 対応中 (今回の対象。[Q-040](261211-backlog-iteration8-discussion.md#q-040-killtree-の一覧の取得と開く間の-pid-の再利用) は A。PR-14) |
| BL-189 | `fs_remove` が、シンボリック リンクを消すときも、リンクの指す先で許可を検査する | 作業中摘出 / 安全 | 低 | 先送り ([Q-036](261211-backlog-iteration8-discussion.md#q-036-pr-03-接続先の許可の外を指すリンクの削除-transfer_push) は C) |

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
- **扱い**: 2026-12-11 18:23 JST の回答 ([Q-006](261211-backlog-iteration8-discussion.md#q-006-bl-183-psscriptanalyzer-の取得の失敗の扱い) は A) で、取得の再試行を CI の定義に加えると決まりました。補足は「3回程度、リトライを入れる。」です。2026-12-12 07:26 JST の回答 ([Q-022](261211-backlog-iteration8-discussion.md#q-022-psscriptanalyzer-の取得の再試行の回数) と [Q-019](261211-backlog-iteration8-discussion.md#q-019-psscriptanalyzer-の取得の再試行の間隔) は A) で、最初の取得を含めて最大 3 回、間隔 10 秒と決まりました。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml` の `skills-windows` ジョブ
- **放置した場合のリスク**: 同じ失敗のたびに、手で再実行が要ります。

### 推奨される対応策

- **恒久対応案**: 取得を数回まで再試行します。または、外の要因の一時の失敗として容認します。
- **参考情報**: run 48699677887

## BL-184 ユーザーの確認で残った項目 (M-04、M-07 の Linux、M-19)

### 概要と問題点

- **現状の事象**: ユーザーの確認で、次が確かめられていません。M-04: 接続中の版の更新を求める通知 (`docs/ja/vscode-remote-ssh.md` の「接続中の版の更新要求」)。M-07 の Linux: Linux の VS Code (同「`ssh-key.sh`」)。M-19: 実際の Azure OpenAI のリソース (`docs/ja/coding-agents.md` の「実際の Azure OpenAI との通信と応答」)。
- **本来あるべき姿**: 各項目が確かめられ、文書の行が「検証済」になります。

### 経緯と見送り理由

- **摘出契機**: `261208-backlog-iteration4` のユーザーの確認 (M-01〜M-20) で残りました。ユーザーの指示「M-07, 19 は未検証のまま残して。時間があるときに取り組む」があります。
- **今回の見送り理由**: 2026-12-11 18:23 JST の回答 ([Q-003](261211-backlog-iteration8-discussion.md#q-003-bl-180-ユーザーの確認で残った項目の扱い) は B) で、この 3 項目は先送りと決まったためです ([LADR-001](261211-backlog-iteration8-lightadr.md#ladr-001-残課題の扱いの決め方))。同じ BL-180 の M-02 と M-03 はこの案件の対象で、M-07 の macOS は閉じました。
- **転記元**: 対策元 [261211-backlog-iteration7-backlog.md](261211-backlog-iteration7-backlog.md) の BL-180 です。

### 影響範囲とリスク

- **影響対象**: `docs/*/vscode-remote-ssh.md`、`docs/*/coding-agents.md` の「未検証」の行
- **放置した場合のリスク**: 該当の行は「未検証」のまま残ります。

### 推奨される対応策

- **恒久対応案**: M-04 はクライアントとサーバーの版が合わない状態を作って確かめます。M-07 の Linux は Linux の VS Code を用意して確かめます。M-19 は Azure の契約とリソースが要ります。ユーザーの都合のよい時期に実施します。
- **参考情報**: [261208-backlog-iteration4-validation.md](../past/261208-backlog-iteration4-validation.md) の「PR-19 ユーザーの確認」

## BL-186 `status.sh` の agent host の supervisor の版のずれの警告が未検証

- **現状の事象**: `status.sh` の警告 `agent host of code-<C> runs Stable-<A>, not its own commit` は、M-02 で、ずれた状態を作れず確かめていません。`docs/*/vscode-remote-ssh.md` の「`status.sh` の agent host の supervisor の版のずれの警告」の行は「未検証」です。自動試験にもこの検査の試験はありません。
- **本来あるべき姿**: 警告がずれた状態で出ることが確かめられ、文書の行が「検証済」になります。
- **摘出契機**: この案件の OPS-01 (M-02) と PR-09。
- **影響対象**: `.agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/status.sh`、`docs/*/vscode-remote-ssh.md`
- **推奨される対応策**: [Q-032](261211-backlog-iteration8-discussion.md#q-032-m-02-の版のずれの警告をこの案件で確かめる方法) で決めます。

## BL-187 `session stop` が、セッションのプロセスの終了を待たずに戻る

- **現状の事象**: `stop` (`internal/session/session.go`) は、ソケットが接続を受けなくなった時点で戻ります。セッションのプロセスは、その後にロックとログのハンドルを閉じて終了します。文書 (`docs/*/cli-without-mcp.md`、`docs/*/client.md`) は「終了するまで待つ」と述べています。
- **本来あるべき姿**: 文書と実装の動作が一致します。
- **摘出契機**: この案件の PR-10 の調査 (kiro-cli)。Windows でログの名前の変更が失敗した原因の一部です (ログの側は PR-10 で解消)。
- **影響対象**: `internal/session/session.go`、`docs/*/cli-without-mcp.md`、`docs/*/client.md`
- **推奨される対応策**: [Q-033](261211-backlog-iteration8-discussion.md#q-033-session-stop-がセッションのプロセスの終了を待たないことの直し方) で決めます。

## BL-188 Windows の `KillTree` で、一覧の取得と開く間に PID が再利用されると、無関係のプロセスを止めうる

- **現状の事象**: `internal/proc/proc_windows.go` の `killDescendants` は、スナップショットで親が同じ PID を子とし、`OpenProcess` で開いて、作成時刻が親以降なら止めます。スナップショットと `OpenProcess` の間に子が終わり、その PID が無関係の新しいプロセスに渡ると、そのプロセスは条件を通り、止められます。
- **本来あるべき姿**: 止めるのは、実際に木の中にあるプロセスだけです。
- **摘出契機**: この案件の PR-12 のレビューの補助 (kiro-cli)。PR-12 より前からある事象です。
- **影響対象**: `internal/proc/proc_windows.go`
- **推奨される対応策**: [Q-040](261211-backlog-iteration8-discussion.md#q-040-killtree-の一覧の取得と開く間の-pid-の再利用) で決めます。

## BL-189 `fs_remove` が、シンボリック リンクを消すときも、リンクの指す先で許可を検査する

### 概要と問題点

- **現状の事象**: `fs_remove` (`internal/tools/policy.go` の `CheckWrite` と `resolveExisting`) は、パスのシンボリック リンクをたどって許可を検査します。`--allow-path /srv/www` の接続先で、`/srv/www/outlink -> /etc` を消そうとすると拒否されます。リンクの削除はリンクを置くディレクトリだけを変え、リンク先は変えません。`transfer_push` の `delete` は、このリンクを `error` の行にします (`transfer_pull` は親のディレクトリで検査するので消せます)。
- **本来あるべき姿**: リンクの削除は、リンクを置くディレクトリの許可で判断します。

### 経緯と見送り理由

- **摘出契機**: この案件の PR-03 のレビューの補助 (kiro-cli)。
- **今回の見送り理由**: [Q-036](261211-backlog-iteration8-discussion.md#q-036-pr-03-接続先の許可の外を指すリンクの削除-transfer_push) は C で、安全の検査の規則の変更は、転送以外の使い方にも効くため、別に扱うと決まったためです。この案件では、文書に非対称を書きました。

### 影響範囲とリスク

- **影響対象**: `fs_remove`、`transfer_push` の `delete`、`docs/*/tools.md`
- **放置した場合のリスク**: 許可の外を指すリンクを、`fs_remove` と `transfer_push` の `delete` で消せません (消さない側で、データは失われません)。

### 推奨される対応策

- **恒久対応案**: `fs_remove` で、パスがシンボリック リンク (Windows ではジャンクションを含む) の場合は、親のディレクトリで `CheckWrite` を行います。安全の検査のテスト (リンクの先が許可の外、リンク自体が許可の外) を加えます。

