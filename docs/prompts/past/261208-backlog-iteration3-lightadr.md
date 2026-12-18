<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-08 08:17:43 JST
最終更新エージェント: claude code (back-wsl、session_01KJc53TTm23iHoEaZWZ8FUL。フェーズ 1 の調査、質問の作成、回答の記録は副エージェント Fable 5.2)
稼働 OS: Linux (WSL)
上流文書: 261208-backlog-iteration3-overview.md (全体管理文書)、261208-backlog-iteration3-discussion.md (検討用 Markdown)。削除されている場合があります。
下流文書: 261208-backlog-iteration3-design.md (最終仕様)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。存在しない場合は、この文書を単体の決定事項の記録として扱います。この文書は正式な ADR ではありません。正式な ADR への転記はユーザーが必要時に行うため、エージェントは依頼なしに転記や正式な ADR の作成・更新を行わないでください。この文書は、決定 1 件ごとの記載を方針変更のたびに書き換え、案件終了時点の決定を示します。
-->

# 261208 残課題対策 3 簡易 ADR

ファイル名: `261208-backlog-iteration3-lightadr.md`

この文書は、検討で得られた事実、ユーザーの選択とコメント、およびそれらに基づく決定事項を、決定 1 件ごとにまとめた簡易 ADR です。正式な ADR ではなく、対案の比較や決定の影響の評価は記載していません。  
各決定の「決定」は、方針が変わるたびに書き換え、常に最新の決定だけを示します。変更の推移は「経緯」に時系列で記録します。

## 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-案件の開始の条件) | 案件の開始の条件 | 2026-12-08 | 依頼での指示 |
| [LADR-002](#ladr-002-対象とする課題) | 対象とする課題 | 2026-12-08 | [Q-001](261208-backlog-iteration3-discussion.md#q-001-今回の対象とする課題群) |
| [LADR-003](#ladr-003-役割分担と委譲先) | 役割分担と委譲先 | 2026-12-08 | [Q-002](261208-backlog-iteration3-discussion.md#q-002-前の案件の進め方の引き継ぎ) |
| [LADR-004](#ladr-004-承認の単位と-pull-request-と-windows-での検証) | 承認の単位と Pull Request と Windows での検証 | 2026-12-08 | [Q-002](261208-backlog-iteration3-discussion.md#q-002-前の案件の進め方の引き継ぎ) |
| [LADR-005](#ladr-005-群-j-の方針) | 群 J の方針 | 2026-12-08 | [Q-003](261208-backlog-iteration3-discussion.md#q-003-bl-136-の依存の置き換え) |
| [LADR-006](#ladr-006-群-k-の方針) | 群 K の方針 | 2026-12-08 | [Q-004](261208-backlog-iteration3-discussion.md#q-004-bl-039-のジョブの終了理由の形)、[Q-005](261208-backlog-iteration3-discussion.md#q-005-bl-046-の変更の検出の方法)、[Q-006](261208-backlog-iteration3-discussion.md#q-006-bl-047-で追加する小機能)、[Q-007](261208-backlog-iteration3-discussion.md#q-007-bl-047-のモードの変更の形)、[Q-008](261208-backlog-iteration3-discussion.md#q-008-bl-052-の-407-のエラーの文)、[Q-009](261208-backlog-iteration3-discussion.md#q-009-bl-053-のセッションのログの範囲)、[Q-010](261208-backlog-iteration3-discussion.md#q-010-bl-114-の-truncated-の扱い)、[Q-017](261208-backlog-iteration3-discussion.md#q-017-既定の除外の中を検索する手段)、[Q-018](261208-backlog-iteration3-discussion.md#q-018-fs_manifest-の-exclude_dirs-の扱い) |
| [LADR-007](#ladr-007-群-m-の方針) | 群 M の方針 | 2026-12-08 | [Q-011](261208-backlog-iteration3-discussion.md#q-011-群-m-で実施する検証)、[Q-012](261208-backlog-iteration3-discussion.md#q-012-bl-127-の扱い) |
| [LADR-008](#ladr-008-群-n-の方針) | 群 N の方針 | 2026-12-08 | [Q-013](261208-backlog-iteration3-discussion.md#q-013-bl-096-の未検証の項目の分類)、[Q-014](261208-backlog-iteration3-discussion.md#q-014-bl-097-の未実装の制限の分類)、[Q-015](261208-backlog-iteration3-discussion.md#q-015-bl-098-の過去の記録の項目の分類)、[Q-016](261208-backlog-iteration3-discussion.md#q-016-arm64-の-ci-ジョブの追加) |

## LADR-001 案件の開始の条件

決定者: Tetsuo Honda (back-wsl の claude code を通じた伝達)  
最終更新日: 2026-12-08

### 背景と課題

対策元 `261207-multi-agent-iteration2-backlog.md` の 24 件を使って、次の対策の案件を始めます。計画の立て方、第 1 ゲートの扱い、共有している検証の環境の扱いを、案件の開始の時点で決める必要がありました。

### 得られた事実

- 依頼は、back-wsl の claude code が、副エージェント (Fable 5.2) への作業の指示として伝えました。ユーザーの発言の原文は、この文書の作成の時点で副エージェントからは参照できません。
- agree-before-implement スキルは、未解決の Q と懸念がなくなった時点で第 1 ゲートを通過とし、承認の確認を挟まずに最終仕様の作成に着手することを定めています。
- Hyper-V の仮想マシン `test-bed` は、ほかのセッション (watercooler-main-WSL) が使用中です。

### 決定

- この案件の計画 (フェーズ 1 の調査と質問の作成) は、Fable が立てます。速さより、質問の質を優先します。
- 第 1 ゲートは、未解決の Q と懸念がなくなった時点で通過とします。ユーザーへの承認の確認は行いません。
- `test-bed` が必要な作業は、計画に入れる前に、使える時期をユーザーへ確認します。
- 進め方 (役割分担、委譲先、PR の単位、マージ、Windows での検証) は、LADR-003 と LADR-004 に記載します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 07:57 | 依頼での指示 (back-wsl の claude code を通じた伝達) | 選択肢なし | 計画は Fable で立てる。時間がかかってよい。第 1 ゲートは質問と懸念がなくなれば自動で通過とし、承認を求めない。test-bed はほかのセッションが使用中のため、使う作業は事前に確認する (伝達された内容の要旨) | 新規に決定 |

## LADR-002 対象とする課題

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

対策元 `261207-multi-agent-iteration2-backlog.md` の 24 件を、`main` (`c37f407`) のコードと文書で確かめ直して群 J、K、L、M、N、G に分け、今回の対象を決める必要がありました。

### 得られた事実

- 群 J (BL-136)、群 K (6 件)、群 M (6 件)、群 N (3 件) は、WSL、CI、podman、back-win で実施と検証ができます。
- 群 L (6 件) は、BL-045 が転送の手順の再設計になり、BL-051 は C のライブラリの変更で amd64 と arm64 の再ビルドが必要です。
- 群 G (2 件) は、ユーザーによる VS Code の画面の操作と、ほかのセッションが使用中の `test-bed` が必要です。

### 決定

- 対象は次の 16 件です。
    - 群 J: BL-136
    - 群 K: BL-039、BL-046、BL-047、BL-052、BL-053、BL-114
    - 群 M: BL-099、BL-101、BL-111、BL-124、BL-125、BL-127
    - 群 N: BL-096、BL-097、BL-098
- 群 L (BL-045、BL-048、BL-049、BL-050、BL-051、BL-113) と群 G (BL-119、BL-123) は対象外とし、案件の終わりにこの案件の残課題一覧へ転記します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 08:07 | [Q-001](261208-backlog-iteration3-discussion.md#q-001-今回の対象とする課題群) | J、K、M、N (推奨と同じ) | なし | 新規に決定 |

## LADR-003 役割分担と委譲先

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

前の 2 つの案件と同じく、複数のエージェントで作業を進めます。担当と委譲先を決める必要がありました。

### 得られた事実

- 前の案件 (261207-multi-agent-iteration2) の LADR-001 は、低難易度を grok、中難易度と高難易度を codex (上限に達した場合は kiro-cli)、文章を agy (gemini-4-neon-medium) としていました。codex は `--sandbox workspace-write` で起動していました。
- codex は、2026-12-08 06:30 の時点で 5 時間の上限に近い状態でした (前の案件の全体管理文書の経緯)。

### 決定

- 作業の立案、管理、レビューは、claude code (back-wsl) が行います。
- codex は、この案件では使いません。
- 実装は grok に委譲します。grok の利用は、週間の上限の約 80% で止めます。
- grok では能力が足りない課題は、agy (モデル gemini-4-neon-medium) に委譲します。agy の利用は、5 時間の上限の約 80% で止めます。
- 文章は、agy (モデル gemini-4-neon-medium) に委譲します。
- kiro-cli は、委譲先として計画しません (ユーザーの補足に挙がっていないため)。
- 委譲先は、承認を省くオプション (grok の `--always-approve`、agy の `--dangerously-skip-permissions`) で起動します。
- grok と agy の両方が上限に達した場合、または両方で能力が足りない場合の扱いは決まっていません。その時点で作業を止め、ユーザーに確認します。
- 委譲先が報告を残さずに終わった場合は、claude code が残った差分をレビューして仕上げます (前の案件から引き継ぎ)。
- 案件の進行には agree-before-implement スキルを使います。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 08:07 | [Q-002](261208-backlog-iteration3-discussion.md#q-002-前の案件の進め方の引き継ぎ) | A (すべて引き継ぐ。推奨と同じ) | 「codex の利用は今回は控え、grok を利用する。grok も週間リミットの 80%程度でやめたい。gork で能力不足である場合、agy の neon で進めてみる。agy も 5 時間リミットの 80%程度でやめたい。すべてパーミッション制限は外してよい。」 | 前の案件の LADR-001 から決定を作成し、委譲先を補足のとおりに変更 (codex を使わない、実装は grok、能力が足りない場合は agy、承認を省くオプションで起動)。kiro-cli は補足にないため計画から外した |

## LADR-004 承認の単位と Pull Request と Windows での検証

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

対象が 4 群 16 件にわたるため、承認の単位、PR の単位、`main` へのマージの担当、Windows での検証の方法を決める必要がありました。

### 得られた事実

- 前の案件の LADR-003〜LADR-005 は、群ごとの章と章ごとの承認、課題ごとの PR、claude code によるマージ、back-win での Windows の検証を定めていました。
- CI は、ubuntu、windows、macos の `test` ジョブと、`skills`、`skills-windows`、`dns-lib` のジョブで動きます (`.github/workflows/ci.yml`)。

### 決定

- 16 件を 1 つの案件 (`261208-backlog-iteration3`) で扱います。最終仕様は群ごとの章を持ち、第 2 ゲートの承認は章 (群) ごとに受け付け、承認された群から実施します。
- PR は課題ごとに作ります。密接に関係する課題をまとめる場合は、最終仕様に明記します。
- claude code が作った PR は、claude code のレビューで指摘が残っていないことと、CI の全ジョブの成功を条件に、claude code がマージします。dependabot などが作った PR は、この決定の対象外です (PR #158 の扱いは LADR-005)。
- Windows での検証は back-win に依頼します。依頼の内容は claude code が作り、結果は全体管理文書の「反映と検証の記録」に残します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 08:07 | [Q-002](261208-backlog-iteration3-discussion.md#q-002-前の案件の進め方の引き継ぎ) | A (すべて引き継ぐ。推奨と同じ) | 委譲先についての補足だけ (LADR-003 に記載) | 前の案件の LADR-003〜LADR-005 から決定を作成 |

## LADR-005 群 J の方針

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

`github.com/charmbracelet/x/vt` が非推奨になり、`charm.land/cvt` への移行が案内されています (BL-136)。同じモジュールの版を上げる dependabot の PR #158 が開いており、どちらで対処するかを決める必要がありました。

### 得られた事実

- 使っているのは `internal/jobs/screen.go` だけです。
- リポジトリの複製 (go1.27.3、WSL) で、`go get charm.land/cvt@v1.0.0` と import の 1 行の変更の後、`go vet ./...` (Linux、Windows、macOS 向け) は指摘なし、`go test -race ./internal/jobs ./internal/tools` と `go test ./internal/server` (`TestPTYScreen` を含む) は成功しました。バイナリは 14,512,391 バイトから 14,516,487 バイトになりました。
- PR #158 (v0.1.1 → v0.1.2) の変更は、非推奨の表示の追加と `golang.org/x/sys` の更新だけです。
- `govulncheck` と、CI の Windows と macOS での実行は確かめていません。

### 決定

- `charm.land/cvt` v1.0.0 へ置き換えます (import の 1 行と `go.mod`、`go.sum`)。
- PR #158 はマージしません。置き換えのマージの後に dependabot が自動で閉じなければ、claude code が閉じます。
- 受入条件は、CI の全ジョブの成功、`make test-race`、`make check-vulncheck`、`go.mod` に `charmbracelet/x/vt` が残らないことです。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 08:07 | [Q-003](261208-backlog-iteration3-discussion.md#q-003-bl-136-の依存の置き換え) | A (置き換える。推奨と同じ) | なし | 新規に決定 |

## LADR-006 群 K の方針

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

群 K (BL-039、BL-046、BL-047、BL-052、BL-053、BL-114) の、引数、出力、エラーの文、対処の範囲を決める必要がありました。

### 得られた事実

- BL-039: ジョブの状態に時間切れを示す項目がなく、既定の `job_stop` は `signal` を記録しません (`internal/jobs/jobs.go:70`、`:457`)。`exec_run` の結果には `timed_out` があります。
- BL-046: `fs_write` と `fs_edit` に、期待する内容を渡す引数がありません。`fs_edit` の出力には `sha256` があります。`mod_time` は秒までの書式です。
- BL-047: 除外の判定は `internal/tools/search.go:74` の 1 か所で、検索の起点そのものは、名前が `.git` でも除外されません。`exclude_dirs` の動作を確かめる自動テストは、`internal/tools` と `internal/server` にありません。`fs_read` の負の `offset` はエラーになります。除外できるのはディレクトリ名だけで、`exclude_dirs` は指定すると既定値 (`.git`、`.hg`、`.svn`) を置き換えます。空の配列 `[]` は何も除外しません (`docs/ja/tools.md:854`)。`search_find` が返すのは `paths` だけです。既存のファイルのモードを変えるツールがありません。`fs_manifest` も同じ `exclude_dirs` を持ち、`bridge` の `transfer_pull` は `fs_manifest` を `exclude_dirs: []` で呼びます (`internal/bridge/transfer.go:709`)。
- BL-052: 407 の応答の `Proxy-Authenticate` は、デバッグの出力にだけ渡されます (`internal/routeproxy/routeproxy.go:352`)。
- BL-053: 切り離したセッションのログ `NAME.log` は、次の開始で切り詰められます (`internal/session/cmd.go:196`)。動いていないセッションへのエラーの文は固定で、ログの場所を示しません。
- BL-114: `truncated` の意味は `docs/ja/tools.md` の「出力の上限」の表にあります。表の `proc_list` の行は実装と違い、`svc_list` がなく、`internal/tools/help/network.md:16` の項目名は実際の名前と違います。

### 決定

- BL-039: ジョブの状態に `timed_out` (boolean。`timeout_sec` で終了させた場合だけ `true`) を追加し、既定の `job_stop` でも `signal: "kill"` を記録します。`end_reason` は追加しません。
- BL-046: SHA-256 で検出します。`fs_read` の出力に `sha256` (1 回の呼び出しでファイル全体を読んだ場合だけ)、`fs_write` の出力に `sha256` (`offset` の指定と `append` では省く)、`fs_write` と `fs_edit` の入力に `expect_sha256` を追加します。不一致とファイルなしは、書き込まずにエラーにします。省いた場合の動作は変えません。検出であり排他ではないことを、文書の制限に書きます。
- BL-047: 次の 5 つを行います。
    - `fs_read` の `offset` の負の値 (末尾から `-offset` バイト。`line_start` との併用と、大きさを報告しないファイルはエラー)
    - `search_grep` と `search_find` の `exclude` (glob の配列。一致したファイルを飛ばし、一致したディレクトリは配下ごと飛ばす)
    - `search_find` の `details: true` (`entries` を返し、`paths` は空の配列)
    - 新しいツール `fs_chmod` (`path`、`perm`)。`files` グループの変更系のツールとし、Windows では公開しません
    - `exclude_dirs` を既定値への追加に変える (互換性のない変更)。空でない配列は、既定値 (`.git`、`.hg`、`.svn`) に加えて除外します。空の配列 `[]` は、いまと同じく何も除外しません。省いた場合は、既定値だけを除外します。検索の起点そのものは除外しません (`path: ".git"` で中を検索できます)。対象は `search_grep`、`search_find`、`fs_manifest` の 3 つのツールです。`bridge` の `transfer_pull` の呼び出し (`exclude_dirs: []`) は変えません。互換性のない変更は、開発ガイドの規則のとおり、リリース ノートの先頭に明記します
- BL-052: 407 の応答で Basic が 1 つも提示されていない場合だけ、提示された方式と、対応するのは Basic だけであることを示す文にします。既存の 2 つの文と終了コードは変えません。
- BL-053: `session logs [--session NAME] [--previous]`、直前のログの 1 世代の保持 (`NAME.log.1`)、動いていないセッションへのエラーの文への `session logs` の案内 (終了コード 4 は変えず、ログの内容は含めない)、状態の JSON の `log` を追加します。`session dir` と、応答しないソケットの報告は追加しません。
- BL-114: コードは変えません。「出力の上限」の表とヘルプを実装に合わせて直し、BL-138 と BL-139 を同じ PR で扱います。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 08:07 | [Q-004](261208-backlog-iteration3-discussion.md#q-004-bl-039-のジョブの終了理由の形) | A (`timed_out` と `signal: "kill"`。推奨と同じ) | なし | 新規に決定 |
| 2026-12-08 08:07 | [Q-005](261208-backlog-iteration3-discussion.md#q-005-bl-046-の変更の検出の方法) | A (SHA-256。推奨と同じ) | なし | 決定を補足 (BL-046) |
| 2026-12-08 08:07 | [Q-006](261208-backlog-iteration3-discussion.md#q-006-bl-047-で追加する小機能) | A、B、C、D (推奨) と E (`exclude_dirs` を既定値への追加に変える。推奨していない選択肢) | なし | 決定を補足 (BL-047)。E の細部を確認する Q-017 と Q-018 を追加 |
| 2026-12-08 08:07 | [Q-007](261208-backlog-iteration3-discussion.md#q-007-bl-047-のモードの変更の形) | A (新しいツール `fs_chmod`。推奨と同じ) | なし | 決定を補足 (BL-047 のモードの変更の形) |
| 2026-12-08 08:07 | [Q-008](261208-backlog-iteration3-discussion.md#q-008-bl-052-の-407-のエラーの文) | A (Basic が提示されていない場合だけ新しい文。推奨と同じ) | なし | 決定を補足 (BL-052) |
| 2026-12-08 08:07 | [Q-009](261208-backlog-iteration3-discussion.md#q-009-bl-053-のセッションのログの範囲) | A、B、C、D (推奨と同じ) | なし | 決定を補足 (BL-053) |
| 2026-12-08 08:07 | [Q-010](261208-backlog-iteration3-discussion.md#q-010-bl-114-の-truncated-の扱い) | A (コードは変えず、表とヘルプを直す。推奨と同じ) | なし | 決定を補足 (BL-114) |
| 2026-12-08 08:15 | [Q-017](261208-backlog-iteration3-discussion.md#q-017-既定の除外の中を検索する手段) | A (`[]` は何も除外しないまま。空でない配列だけを既定値への追加にする。推奨と同じ) | なし | BL-047 の `exclude_dirs` の決定を確定 (未決定の記述を削除) |
| 2026-12-08 08:15 | [Q-018](261208-backlog-iteration3-discussion.md#q-018-fs_manifest-の-exclude_dirs-の扱い) | A (3 つのツールを同じ規則にする。推奨と同じ) | なし | BL-047 の `exclude_dirs` の対象のツールを確定 |

## LADR-007 群 M の方針

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

群 M (BL-099、BL-101、BL-111、BL-124、BL-125、BL-127) のうち、今回実施する検証と、その方法を決める必要がありました。

### 得られた事実

- WSL の疑似端末で、`tcflush` (`TCIFLUSH`) が未読の入力を捨てることを確認しました。
- `docker.io/library/debian:11` の `openssh-client` は 8.4p1、`sudo` は 1.9.5p2 (従来の sudo) です。CI の ubuntu-latest は `ubuntu-26.04` で、sudo は sudo-rs です。
- CI の windows-latest は Windows Server 2025 です。ランナーでサービスを登録できるか、`ubuntu-24.04` のランナーの sudo の版は、確かめていません。
- BL-127: `GOPROXY=direct go list -m github.com/hondarer/backscratcher-mcp@main` は、WSL (go1.27.3、Git 2.56.0) で 3 回中 3 回失敗しました (`shallow file has changed since we read it`)。`GIT_TRACE` では、タグごとの `git fetch --depth=1` の後に `git maintenance run --auto --detach` が起動していました。環境変数で `maintenance.auto=false` と `gc.auto=0` を指定すると (`GIT_CONFIG_COUNT=2`、`GIT_CONFIG_KEY_0=maintenance.auto`、`GIT_CONFIG_VALUE_0=false`、`GIT_CONFIG_KEY_1=gc.auto`、`GIT_CONFIG_VALUE_1=0`)、2 回中 2 回成功しました。文書に、`go install` でモジュールを取得する手順はありません。

### 決定

- BL-099: `internal/term` に、実際の疑似端末で `FlushInput` が未読の入力を捨てることの自動テストを加えます (WSL と、CI の ubuntu-latest、macos-latest)。Windows は、back-win の実際のコンソール (Windows PowerShell 5.1 と PowerShell 7.7.0) で、ユーザーの手作業の手順で確かめます。同じ手順で、Enter だけでの拒否も確かめます。
- BL-101: podman の Debian 11 のコンテナー (OpenSSH 8.4p1) で、既定では保存済みのパスワードを渡さないことと、`BACKSCRATCHER_SSH_ASKPASS_LEGACY=1` での動作を確かめます。
- BL-124: CI の「Test sudo with a password」の手順を、従来の sudo の環境 (`ubuntu-24.04` のランナー) でも実行するジョブを加え、`pty` のジョブから起動した sudo の自動テストを加えます。パスワードが必要な sudo での接続の終了時の終了は、設計を変えず、未検証のまま制限と対にして残します。
- BL-125: CI の windows-latest に、テスト専用のサービスを置き、`wait_sec` が切れたときの `in_progress` の自動テストを加えます。環境変数を設定した場合だけ実行します。
- BL-111: 今回は実施しません。未検証のまま、この案件の残課題一覧へ転記します。
- BL-127: リポジトリでは対処しません。原因 (Git の自動メンテナンスと、Go の浅い取得の競合と考えられること) と回避の方法 (上の環境変数) をこの記録に残して閉じます。文書への記載と、上流への報告は行いません。
- CI のランナーで実現できない方法 (従来の sudo の版、サービスの登録) があった場合は、Q を追加して扱いを確認します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 08:07 | [Q-011](261208-backlog-iteration3-discussion.md#q-011-群-m-で実施する検証) | A、B、C、D、E、F (推奨と同じ)。G (BL-111) と H (接続の終了時の終了の設計の変更) は選択なし | なし | 新規に決定 |
| 2026-12-08 08:07 | [Q-012](261208-backlog-iteration3-discussion.md#q-012-bl-127-の扱い) | A (リポジトリでは対処しない。推奨と同じ) | なし | 決定を補足 (BL-127) |

## LADR-008 群 N の方針

決定者: Tetsuo Honda  
最終更新日: 2026-12-08

### 背景と課題

群 N (BL-096、BL-097、BL-098) は、未検証の項目、未実装と読める制限、過去の記録に残る項目について、項目ごとの扱いの判断を求めています。扱いと、検証に使う CI の範囲を決める必要がありました。

### 得られた事実

- `main` の `docs/ja` の「未検証」を集め直し、環境ごとに 25 項目 (U-01〜U-25) にまとめました。未実装または不足と読める制限は 17 項目 (L-01〜L-17)、過去の記録にあり文書に記載のない項目は 11 項目 (P-01〜P-11) です。項目の内容は、検討用 Markdown の Q-013〜Q-015 の表にあります。
- CI の windows-latest は Windows Server 2025、macos-latest は `macos-26-arm64` です。`dns-lib.yml` は `ubuntu-24.04-arm` を使っており、`main` の CI で成功しています。
- L-09 (agy と Grok の配布元を「追記します」としている) の記述は、いまの `coding-agents.md` にありません。

### 決定

- BL-096 (未検証の項目):
    - 検証する項目: U-01 (arm64 の Linux での自動テスト)、U-02 (Windows Server 2025 での自動テストの明記)、U-03 (macOS の arm64 での自動テストの明記)、U-04 (`env_init` と `env_clear` を非公開にした構成での起動時の初期化の失敗)、U-05 (`authorized_keys` の `command=` と `ForceCommand` での固定)、U-06 (SSH 経由の Linux の接続先でのセッション環境。podman の sshd のコンテナー)
    - LADR-007 に従う項目: U-07 (OpenSSH 8.4)、U-08 (`svc_control` の時間切れ)、U-09 (sudo の 2 行。接続の終了時の行は未検証のまま)
    - 対象外として制限に書く項目: U-20 (ブラウザーの中の Web 拡張)
    - 維持する項目: U-10〜U-19、U-21〜U-25。文書の「未検証」の行を残し、この案件の残課題一覧には、環境ごとの 5 項目 (macOS の実機、arm64 の実機、Windows の接続先の残り、外部のサービスとサインイン、ユーザーの VS Code の操作) にまとめて転記します
- BL-097 (未実装と読める制限): L-09 は解決済みです。ほかの 16 項目は制限として維持し、実装の候補としての起票はしません。
- BL-098 (過去の記録の項目): P-01〜P-06 は、日英の文書に「未検証」の行を追記します。P-07 は LADR-007 の Windows の手順で確かめます。P-08〜P-11 は何もしません (`AGENTS.md` の規則は変えません)。
- arm64 の CI: `test` ジョブの行列に `ubuntu-24.04-arm` を加えます。`windows-11-arm` は加えません。arm64 でだけ失敗するテストが見つかった場合は、Q を追加して扱いを確認します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-08 08:07 | [Q-013](261208-backlog-iteration3-discussion.md#q-013-bl-096-の未検証の項目の分類) | A (表の既定の分類のとおり。推奨と同じ) | なし | 新規に決定 |
| 2026-12-08 08:07 | [Q-014](261208-backlog-iteration3-discussion.md#q-014-bl-097-の未実装の制限の分類) | A (17 項目のすべてを表のとおり。推奨と同じ) | なし | 決定を補足 (BL-097) |
| 2026-12-08 08:07 | [Q-015](261208-backlog-iteration3-discussion.md#q-015-bl-098-の過去の記録の項目の分類) | A (表の既定の分類のとおり。推奨と同じ) | なし | 決定を補足 (BL-098) |
| 2026-12-08 08:07 | [Q-016](261208-backlog-iteration3-discussion.md#q-016-arm64-の-ci-ジョブの追加) | A (`ubuntu-24.04-arm` を加える。推奨と同じ) | なし | 決定を補足 (arm64 の CI) |
