<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-08 11:41:43 JST
最終更新エージェント: claude code (back-wsl、session_01KJc53TTm23iHoEaZWZ8FUL。継続案件 261208-backlog-iteration3 の開始の記録は副エージェント Fable 5.2)
稼働 OS: Linux (WSL)
上流文書: 261207-multi-agent-iteration2-overview.md (全体管理文書)、261207-multi-agent-iteration2-discussion.md (検討用 Markdown)、261207-multi-agent-iteration2-lightadr.md (簡易 ADR)、261207-multi-agent-iteration2-design.md (最終仕様)、261207-multi-agent-remediation-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: 261208-backlog-iteration3-overview.md (継続案件の全体管理文書)、261208-backlog-iteration3-discussion.md (継続案件の検討用 Markdown)、261208-backlog-iteration3-design.md (継続案件の最終仕様)、261208-backlog-iteration3-backlog.md (継続案件の残課題一覧。未対処の項目の転記先)。継続案件で、24 件のすべての最終の状態を記録しました (解決済み 11 件、クローズ 2 件、次フェーズへ転記 11 件)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。整理状態が「随時追記中」の間は、案件の作業中に気付いた事項を追記します。第 3 ゲートの前に再構築して整理します。
-->

# 261207 複数エージェント対策 2 残課題一覧

ファイル名: `261207-multi-agent-iteration2-backlog.md`

## 案件の識別

案件名: `261207-multi-agent-iteration2`
作成日: `2026-12-07`
整理状態: 整理済み

## 転記元

- [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の 30 件のうち、この案件で対策しなかった 23 件 (前の案件の群 A、F、G)。課題 ID は、転記元のものを維持します。各項目の本文は、転記元からそのまま転記し、「継続作業での経緯と対処」だけを書き換えました。本文のファイルのパスと行番号は、転記元の時点のものです。
- この案件の作業中に見つけた事項のうち、対策しなかった BL-136。BL-137 はこの案件で解決したため、含めません。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-039 | ジョブの終了理由が分からない | 作業中摘出 / 機能追加 | 中 | 解決済み |
| BL-045 | 転送の再開と更新時刻による比較 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-046 | 読み取り後に変更されたファイルの上書き防止 | 作業中摘出 / 機能追加 | 中 | 解決済み |
| BL-047 | ファイルと検索の小機能 | 作業中摘出 / 機能追加 | 中 | 解決済み |
| BL-048 | ネットワーク ツールの TLS 引数の統一と接続先の指定 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-049 | 転送とプロキシの接続別の情報 | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-050 | remote-dns の診断手段 | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-051 | 名前解決アダプターの接続先リゾルバーへのフォールバック | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-052 | 経路プロキシの 407 で提示された認証方式を示す | 作業中摘出 / 機能追加 | 低 | 解決済み |
| BL-053 | 終了したセッションの理由を CLI から確認する | 作業中摘出 / 機能追加 | 中 | 解決済み |
| BL-113 | ポート転送の宛先の拒否の規則がない | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-114 | 出力の truncated の意味がツールによって違う | 作業中摘出 / 整理 | 低 | 解決済み |
| BL-096 | 未検証の項目の受け皿 | 作業中摘出 / 検証 | 中 | 解決済み |
| BL-097 | 制限事項のうち未実装のもの | 作業中摘出 / 機能追加 | 低 | クローズ (対処不要) |
| BL-098 | 過去の記録に残る持ち越し先のない項目 | 過去 backlog からの転記 / 検証 | 中 | 解決済み |
| BL-099 | session の確認で、端末の先行入力の破棄を実際の端末で確認する | 作業中摘出 / 検証 | 中 | 解決済み |
| BL-101 | OpenSSH 8.4 の実機で ssh-pass の既定の無効を確認する | 作業中摘出 / 検証 | 低 | 解決済み |
| BL-111 | MCP とデータの公平な送信を実際の遅い SSH 経路で未検証 | 作業中摘出 / 検証 | 低 | 次フェーズへ転記 |
| BL-124 | sudo のコマンドの終了の残りの範囲 | 作業中摘出 / 検証 | 低 | 次フェーズへ転記 |
| BL-125 | svc_control の Windows の実際のサービスでの時間切れ | 作業中摘出 / 検証 | 低 | 解決済み |
| BL-127 | GOPROXY=direct でのモジュール取得の失敗 | 作業中摘出 / 過去 backlog からの転記 | 低 | クローズ (対処不要) |
| BL-119 | VS Code スキルの実際の接続での未検証の範囲 | 作業中摘出 / 検証 | 中 | 次フェーズへ転記 |
| BL-123 | connect スキルの Windows の未検証の範囲 (BL-121 の残り) | 作業中摘出 / 検証 | 低 | 次フェーズへ転記 |
| BL-136 | 非推奨になった charmbracelet/x/vt の置き換え | 作業中摘出 / 依存関係 | 低 | 解決済み |

## BL-039 ジョブの終了理由が分からない

### 概要と問題点

- **現状の事象**: ジョブの `Status` には、タイムアウトや強制終了を示すフィールドがありません (`internal/jobs/jobs.go:66-80`)。`exec_run` の `proc.Result` には、`timed_out` と `cancelled` があります。`Stop` は `j.signaled` を設定しません (`jobs.go:439-445`)。`job_stop` の既定の `kill` は `Stop` へ回り (`internal/tools/exec.go:464-465`)、他のシグナルは、名前を記録する `Signal` へ回ります (`jobs.go:430-434`)。`jobs.go:187-190` は `ExitError` を捨てるため、`error` も空です。`job_start timeout_sec=600` のビルドが時間切れで終了させられると、`running:false, exit_code:-1` (Windows は 1) になり、異常終了やメモリ不足による強制終了と区別できません。既定のシグナルで `job_stop` した後は、スキーマが「job_stop で最後に送ったシグナル」としている `signal` がありません。
- **本来あるべき姿**: ジョブの状態から、終了の理由 (時間切れ、利用者による停止、自然な終了) が分かります。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。`jobs.go:439-445` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 K。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 3.3 で方針を確定しました。ジョブの状態に `timed_out` を追加し、既定の `job_stop` でも `signal: "kill"` を記録します。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #176 で、ジョブの状態に `timed_out` を追加し、既定の `job_stop` でも `signal: "kill"` を記録するようにしました。解決済みです。

### 影響範囲とリスク

- **影響対象**: `internal/jobs/jobs.go`、`internal/tools/exec.go` の `job_read`・`job_list`・`job_stop`
- **放置した場合のリスク**: エージェントが、タイムアウトを延ばすべき場面で、原因の調査に時間を使います。

### 推奨される対応策

- **恒久対応案**: ジョブに終了の理由 (`timed_out`、`stopped`) を記録し、`Status` で公開します。kill の経路で、`signaled = "kill"` を設定します。
- **参考情報**: `internal/jobs/jobs.go:66-80`、`:187-190`、`:430-445`、`internal/tools/exec.go:464-465`

## BL-045 転送の再開と更新時刻による比較

### 概要と問題点

- **現状の事象**: 転送は、最初の単位を、常に `mode: overwrite` で位置 0 から送ります (`internal/bridge/transfer.go:402-408`)。エラーが起きると、部分ファイルを削除します (`transfer.go:415-417`、`:426`)。ファイルごとに、手元の全体のハッシュを計算し (`transfer.go:314`、`:504`)、`fs_manifest` は、接続先のツリーの全体のハッシュを計算します (`transfer.go:671-673`)。マニフェストに、更新時刻はありません (`internal/wire/wire.go:19-24`)。5[GB] のファイルの 95[%] で SSH が切れると、最初からやり直しになります。bridge は切断で終了するため、孤立した部分ファイルも残ります。変更のない 10[GB] のツリーを再び同期すると、20[GB] を読みます。小さなファイルは、1 つあたり少なくとも 3 回のツール呼び出しの往復がかかります。空のディレクトリとシンボリック リンクを送らないことは、文書化された制限です。更新時刻の保持と、余分なファイルの削除もありません。
- **本来あるべき姿**: 途中で切れた転送は、続きから再開できます。変更のないファイルは、内容を読まずに省略できます。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。機能追加であり、仕様の合意が必要です。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件では対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の同じ課題 ID へ転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`internal/wire/wire.go`、`internal/tools/search.go` の `fs_manifest`、`fs_write` の `offset`
- **放置した場合のリスク**: 不安定な回線で、大きなファイル (code-server のアーカイブは約 225[MiB]) の転送が完了しません。同期のたびに、両端で全ファイルを読みます。

### 推奨される対応策

- **恒久対応案**: 失敗時に部分ファイルを残し、`fs_manifest` の SHA-256 が手元の先頭部分のハッシュと一致する場合に、続きから送ります (`fs_write` は、既に `offset` を受け付けます)。`ManifestEntry` に更新時刻を加えて保持し、サイズと更新時刻による簡易な比較を選べるようにします。
- **参考情報**: `internal/bridge/transfer.go:314`、`:402-426`、`:504`、`:671-673`、`internal/wire/wire.go:19-24`、[リファレンス](../../ja/reference.md) の「手元との転送 (bridge)」

## BL-046 読み取り後に変更されたファイルの上書き防止

### 概要と問題点

- **現状の事象**: `FsEditInput` (`internal/tools/edit.go:30-39`) と `FsWriteInput` (`internal/tools/files.go:410-422`) に、期待するハッシュや更新時刻の引数がありません。`FsReadOutput` (`files.go:209-221`) は、`mod_time` も `sha256` も返しません (`fs_edit` の出力には `sha256` があります。`edit.go:62`)。エージェントが `fs_read` した後に、ビルドや別のセッションがファイルを更新すると、`fs_write` の全体の書き換えは、黙って上書きします。`fs_edit` も、`old_string` が一致すれば、他の変更に気付きません。一般的なコーディング エージェントの編集と書き込みのツールは、読んだ後に変更されていれば失敗します。
- **本来あるべき姿**: 読み取りの時点から変更されたファイルへの書き込みを、呼び出し側が検出できます。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 K。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 3.5 で方針を確定しました。SHA-256 で検出します (`fs_read` と `fs_write` の出力の `sha256`、`fs_write` と `fs_edit` の入力の `expect_sha256`)。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #181 で、`fs_read` と `fs_write` の出力の `sha256` と、`fs_write` と `fs_edit` の入力の `expect_sha256` を加えました。解決済みです。

### 影響範囲とリスク

- **影響対象**: `internal/tools/files.go`、`internal/tools/edit.go`、[リファレンス](../../ja/reference.md) の `fs_read`・`fs_write`・`fs_edit`
- **放置した場合のリスク**: 接続先で並行して動く処理や利用者の変更を、エージェントが気付かずに消します。

### 推奨される対応策

- **恒久対応案**: `fs_read` の出力に `mod_time` を加えます (全体を読んだ場合は、`sha256` も加えます)。`fs_edit` と `fs_write` に、`expect_sha256` または `expect_mod_time` を追加し、不一致なら、書き込まずにエラーにします。
- **参考情報**: `internal/tools/edit.go:30-39`、`:62`、`internal/tools/files.go:209-221`、`:410-422`

## BL-047 ファイルと検索の小機能

### 概要と問題点

- **現状の事象**: エージェントが日常的に使う、次の小機能がありません。1 つ目は、末尾の読み取りです。`fs_read` の `f.ReadAt(buf, start)` は、負の `offset` をエラーにします (`internal/tools/files.go:359`)。`job_read` は、末尾の読み取りに対応しています (`internal/tools/exec.go:369-371`)。`internal/tools/help/files.md:15` は、`fs_stat` との 2 回の呼び出しを案内しています。2 つ目は、ファイル単位の除外です。除外の glob がなく、`exclude_dirs` は、既定値を置き換えます (`internal/tools/search.go:102-103`、`internal/tools/help/search.md:9`)。`*.min.js` を除外できず、`max_matches` を消費します。`exclude_dirs:["node_modules"]` と書くと、`.git` の中も検索されます。3 つ目は、`search_find` の詳細です。返すのは `paths` だけで、種別、サイズ、更新時刻がありません (`search.go:486-490`)。4 つ目は、既存ファイルのモードの変更です。`perm` は新規作成時だけで (`files.go:417`)、既存のファイルのモードを変える手段が、`fs_*` にありません。exec グループを外した構成では、スクリプトに実行権限を付けられません。
- **本来あるべき姿**: ログの末尾の確認、不要なファイルの除外、検索結果の属性の取得、実行権限の付与が、それぞれ 1 回の呼び出しでできます。

### 経緯と見送り理由

- **摘出契機**: ファイル・検索・実行ツールのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 K。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 3.6、3.7 で方針を確定しました。末尾の読み取り、`fs_chmod`、`exclude`、`search_find` の `details` を追加し、`exclude_dirs` を既定値への追加に変えます (互換性のない変更。`[]` は除外なしのまま)。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #184 (末尾の読み取り、`fs_chmod`) と PR #185 (`exclude`、`search_find` の `details`、`exclude_dirs` を既定値への追加に変える互換性のない変更) で対処しました。不完全な先頭の文字を飛ばす処理は、正の `offset` にも適用されます (PR #184 に記載)。解決済みです。

### 影響範囲とリスク

- **影響対象**: `internal/tools/files.go`、`internal/tools/search.go`、`internal/tools/help/files.md`、`help/search.md`
- **放置した場合のリスク**: 往復の回数とコンテキストの消費が増えます。exec グループを外した制限付きの構成の使い勝手が下がります。

### 推奨される対応策

- **恒久対応案**: `fs_read` に負の `offset` を、`search_grep` と `search_find` に除外の glob を、`search_find` に詳細の出力を、既存のファイルへの `perm` の適用 (または `fs_chmod`) を追加します。`exclude_dirs` を既定値への追加に変える場合は、互換性に注意します。BL-031 の `offset` と合わせて設計します。
- **参考情報**: `internal/tools/files.go:359`、`:417`、`internal/tools/search.go:102-103`、`:486-490`、`internal/tools/exec.go:369-371`

## BL-048 ネットワーク ツールの TLS 引数の統一と接続先の指定

### 概要と問題点

- **現状の事象**: TLS の指定が、3 つのネットワーク ツールで異なります。`clientTLS` (`ca_cert`、クライアント証明書) を使うのは、`net_request_http` だけです (`internal/tools/net_tls.go:27-54`)。`handshakeTLS` が受け取るのは、`insecure` と `ServerName: host` だけです (`net_tls.go:57-58`)。`net_exchange` が公開するのは、`tls` と `insecure` だけです (`internal/tools/net_exchange.go:28-29`)。`net_check` は、常に `insecure=true` を使い (`internal/tools/net_check.go:104`)、その後、システムのルート証明書だけで検証します (`net_tls.go:90-93`)。特定のバックエンドが `www.example.com` に対して返す証明書を確かめるために `net_check targets=["10.0.0.5:443"]` を呼ぶと、SNI に「10.0.0.5」を送り、既定の証明書と検証エラーを受け取ります。プライベート CA や相互 TLS のサービスには、`net_exchange` では `insecure` なしで到達できません。`net_request_http` に、接続先を上書きする指定がないため、名前の背後の 1 台への HTTPS には、`insecure` が要ります。STARTTLS (SMTP、IMAP、PostgreSQL) と、`net_check`・`net_exchange` の UDP もありません。
- **本来あるべき姿**: 3 つのツールが、同じ TLS の引数 (`insecure`、`ca_cert`、`client_cert`、`client_key`、`server_name`) を受け付けます。接続するアドレスと、検証する名前を、別々に指定できます。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件では対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の同じ課題 ID へ転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_tls.go`、`net_http.go`、`net_exchange.go`、`net_check.go`
- **放置した場合のリスク**: 負荷分散の背後の個別のノードや、プライベート CA の環境の診断で、`insecure` を使うしかなく、証明書の問題を切り分けられません。

### 推奨される対応策

- **恒久対応案**: TLS の引数を、1 つの埋め込みの構造体にまとめ、1 つの関数で、3 つのツールの設定を作ります。`net_request_http` に `connect_to` を追加します。STARTTLS と UDP は、需要に応じて検討します。
- **参考情報**: `internal/tools/net_tls.go:27-58`、`:90-93`、`internal/tools/net_exchange.go:28-29`、`internal/tools/net_check.go:104`

## BL-049 転送とプロキシの接続別の情報

### 概要と問題点

- **現状の事象**: `forward_status` と `proxy_status` のイベントが持つのは、開始時の結果だけで、`Info` が持つのは、件数だけです (`internal/forward/bridge.go:22-40`、`internal/clientproxy/gateway.go:33-38`)。`Relay` は、`io.Copy` のバイト数を捨て、終了のイベントもありません (`internal/channel/relay.go:75`)。転送にはアイドルの時間制限がないため、枠が埋まったとき (BL-024)、利用者は、どの接続がアイドルか止まっているか、どれだけ開いているか、どれだけ運んだかを知る手段がありません。
- **本来あるべき姿**: 状態のツールで、開いている接続ごとの宛先、経過時間、転送量、終了の原因が分かります。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件では対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の同じ課題 ID へ転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/channel/relay.go`、`internal/forward/bridge.go`、`internal/clientproxy/gateway.go`、`forward_status`、`proxy_status`
- **放置した場合のリスク**: 転送の枠の枯渇や遅延の原因を、利用者もエージェントも特定できません。

### 推奨される対応策

- **恒久対応案**: `Relay` が、方向ごとのバイト数と、終了の原因を返すようにします。終了のイベントを記録し、`Snapshot` に、開いている接続 (ID、宛先、経過時間、バイト数) を載せます。
- **参考情報**: `internal/channel/relay.go:75`、`internal/forward/bridge.go:22-40`、`internal/clientproxy/gateway.go:33-38`

## BL-050 remote-dns の診断手段

### 概要と問題点

- **現状の事象**: remote-dns は、チャネル上の機能のうち、どちらの端にも診断の手段がない、唯一の機能です。bridge 側のリゾルバーには、履歴、ログ、状態のいずれもありません (`internal/remotedns/resolver.go:20-37`)。接続先側の `internal/remotedns/target.go` は、操作ログを使いません (`internal/clientproxy/target.go:229-244` と `internal/forward/target.go:90-92` は使います)。bridge の初期化応答の案内は、DNS に触れません (`internal/bridge/bridge.go:405-423`)。接続先のプログラムが `EAI_AGAIN` を受け取っても、bridge 側のリゾルバーの時間切れ (3[s])、NXDOMAIN、ストリームの上限のどれが原因かを区別できません。唯一の手段は、接続先の標準エラーへの `REMOTE_HANDS_DNS_TRACE` です。接続先が手元のネットワークの名前を引いた記録も残りません。
- **本来あるべき姿**: 名前解決の結果と失敗の理由を、ツールと操作ログで確認できます。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件では対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の同じ課題 ID へ転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/remotedns/resolver.go`、`internal/remotedns/target.go`、`internal/bridge/bridge.go`
- **放置した場合のリスク**: 閉鎖環境での CLI 型エージェントや拡張機能の通信の不調を、切り分けられません。接続先から手元のネットワークへの名前の問い合わせを、後から確認できません。

### 推奨される対応策

- **恒久対応案**: `channel.History` と `Snapshot` を使った `dns_status` ツール (名前、アドレス族、結果) と、接続先側の操作ログのイベントを追加します。
- **参考情報**: `internal/remotedns/resolver.go:20-37`、`internal/remotedns/target.go`、[接続元を使う名前解決](../../ja/remote-dns.md)

## BL-051 名前解決アダプターの接続先リゾルバーへのフォールバック

### 概要と問題点

- **現状の事象**: `LD_PRELOAD` のアダプターは、数値のアドレス、`localhost`、`AI_NUMERICHOST` だけを、本来の `getaddrinfo` へ回します (`internal/remotedns/assets/preload.c:64-68`)。`ERR NONAME` は、`EAI_NONAME` を返します (`preload.c:76`)。`--remote-dns` を指定すると、`exec_run` と `job_start` のすべての子プロセスが、接続先の `/etc/hosts` や内部の DNS だけにある名前を引けなくなります。または、手元のネットワークにある同名のホストを、黙って受け取ります。`docs/ja/remote-dns.md:318`、`:320` に、制限として記載があります。
- **本来あるべき姿**: 手元で解決できなかった名前は、接続先のリゾルバーで解決を試みます (選択式)。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。文書化された制限で、解除の候補です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件では対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の同じ課題 ID へ転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/remotedns/assets/preload.c`、`--remote-dns` を指定した接続先のすべての子プロセス
- **放置した場合のリスク**: `--remote-dns` を有効にすると、接続先の内部の名前に依存するビルドやテストが失敗します。

### 推奨される対応策

- **恒久対応案**: `ERR NONAME` のときに、元の引数で `real_gai` を呼んでから失敗にします。接続先の DNS が応答しない場合に、その時間切れが加わるため、起動オプションで選べる形にします。
- **参考情報**: `internal/remotedns/assets/preload.c:64-76`、`docs/ja/remote-dns.md:317-320`

## BL-052 経路プロキシの 407 で提示された認証方式を示す

### 概要と問題点

- **現状の事象**: `remote-hands connect` は、応答のヘッダーを `debugf(2, ...)` にだけ渡し (`internal/routeproxy/routeproxy.go:335`)、407 のときは、常に「rejected the credentials of USER (407)」を出力します (`routeproxy.go:347-350`)。`docs/ja/ssh-proxy.md:207` は、原因を、誤ったユーザー名またはパスワードとしています。社内のプロキシが Negotiate や NTLM だけを提示する場合 (未対応であることは、`ssh-proxy.md:243` に記載)、利用者は「rejected the credentials」を見て、パスワードを繰り返し入力し、アカウントがロックされる可能性があります。本当の原因は、`-dd` を付けたときだけ見えます。
- **本来あるべき姿**: プロキシが Basic を提示していない場合は、提示された方式と、対応していないことを、エラーで示します。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 K。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 3.4 で方針を確定しました。Basic が提示されていない 407 の場合だけ、新しいエラーの文にします。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #171 で、Basic が提示されていない 407 の場合のエラーの文を加えました。解決済みです。

### 影響範囲とリスク

- **影響対象**: `internal/routeproxy/routeproxy.go`、`docs/ja/ssh-proxy.md`・`docs/en/ssh-proxy.md` のトラブルシューティングの表
- **放置した場合のリスク**: 対応していない認証方式のプロキシで、原因が分からないまま、認証の失敗を重ねます。

### 推奨される対応策

- **恒久対応案**: `readResponse` で、`Proxy-Authenticate` の方式を集めます。Basic が含まれない場合は、「proxy offers only Negotiate, NTLM; remote-hands connect supports Basic」のように報告し、トラブルシューティングの表に行を追加します。
- **参考情報**: `internal/routeproxy/routeproxy.go:335`、`:347-350`、`docs/ja/ssh-proxy.md:207`、`:243`

## BL-053 終了したセッションの理由を CLI から確認する

### 概要と問題点

- **現状の事象**: セッションが終了した後、CLI には、理由へたどる経路がありません。`NotRunningError` の文面は固定です (`internal/session/session.go:121-123`)。`State` (`session.go:48-61`) に、ログのフィールドがありません。`internal/session/cmd.go:171` は、次の開始のときに `NAME.log` を切り詰めます。`list()` (`session.go:168-176`) は、残ったソケットを黙って飛ばします。`session logs` も `session dir` もありません (`ssh-pass` には `dir` があります)。夜間に ssh が切れると、すべての `call` が、終了コード 3 と「no session ... start one with ...」になります。原因 (「remote remote-hands disconnected」や、ssh 自身のエラー) は `NAME.log` にありますが、エージェントは、OS ごとに異なるディレクトリを推測する必要があります (文書の 230 行目は、そこを見るよう案内しています)。再び開始すると、ログは消えます。
- **本来あるべき姿**: セッションが終了した理由を、CLI のコマンドで確認できます。再び開始しても、直前のログが失われません。

### 経緯と見送り理由

- **摘出契機**: クライアント側 CLI のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 K。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 3.8 で方針を確定しました。`session logs`、直前のログの 1 世代の保持、エラーの文の案内、状態の JSON の `log` を追加します。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #173 で、`session logs`、直前のログの保持、エラーの文の案内、状態の JSON の `log` を加えました。解決済みです。

### 影響範囲とリスク

- **影響対象**: `internal/session/session.go`、`internal/session/cmd.go`、`.agents/skills/remote-hands-cli/SKILL.md`、`docs/ja/cli-without-mcp.md`
- **放置した場合のリスク**: MCP を使えないエージェントが、切断の原因を把握できず、同じ失敗を繰り返します。

### 推奨される対応策

- **恒久対応案**: `session logs [--name]` (少なくとも `session dir`) を追加し、`State` にログのパスを載せます。`NAME.log` があるときは、`NotRunningError` に、ログの場所と最後の行を含めます。`session list` は、残った項目を削除するか、報告します。開始時は、直前のログを別名で残します。
- **参考情報**: `internal/session/session.go:48-61`、`:121-123`、`:168-176`、`internal/session/cmd.go:171`

## BL-113 ポート転送の宛先の拒否の規則がない

### 概要と問題点

- **現状の事象**: bridge の HTTP プロキシには、許可の規則 (`--proxy-allow-host`) と拒否の規則 (`--proxy-deny-host`) があります。ポート転送には、許可の規則 (BL-059 の後の名前で `--forward-local-allow-host`、`--forward-remote-allow-host`) だけがあります (`internal/bridge/bridge.go`)。
- **本来あるべき姿**: 未定 (整理の段階で詳細化します)。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-059 の調査 (Q-021 の作成時)。確認方法は読解です。
- **今回の見送り理由**: 機能の追加で、この案件の範囲 (構成の整理) の外のため。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件では対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の同じ課題 ID へ転記しました。

## BL-114 出力の truncated の意味がツールによって違う

### 概要と問題点

- **現状の事象**: `fs_read` の `truncated` は、要求した長さがサーバーの上限で削られたこと、または変換後の大きさが上限に達したことを示します (`internal/tools/files.go:441-446`、`:466`)。`net_exchange` の `truncated` は、受信が要求の `max_bytes` に達したことを示します (`internal/tools/net_exchange.go:115`)。`search_grep`、`proc_list`、`svc_list` などは、件数の上限で一覧を切ったことを示します。
- **本来あるべき姿**: 未定 (整理の段階で詳細化します)。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-060 の調査 (上限の手書きの確認時)。確認方法は読解です。
- **今回の見送り理由**: 対策元の BL-060 の記載の外で、出力の意味の変更になるため。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 K。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 3.2 で方針を確定しました。コードは変えず、「出力の上限」の表とヘルプを実装に合わせて直します。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #172 で、「出力の上限」の表とヘルプを実装に合わせ、項目名の一致を確かめるテストを加えました (コードの動作は変えていません)。解決済みです。

## BL-096 未検証の項目の受け皿

### 概要と問題点

- **現状の事象**: `docs/ja` に、未検証と記載された項目が、約 40 件ありますが、`docs/prompts/current/` に、それを受けるバックログがありませんでした。項目は、次のとおりです。
    - `user-guide.md:212`: Windows の接続先への、標準入力でのバイナリの転送 (手作業の手順と `deploy.sh`) の、Windows Server、arm64、他の版の Win32-OpenSSH
    - `user-guide.md:552`: Windows の、管理者でない接続ユーザーの、ドメイン ユーザー、Windows Server、arm64
    - `client-proxy.md:51`: Basic 以外の認証 (NTLM など) を求める、インターネット側のプロキシ
    - `client-proxy.md:79`: Windows の接続先のクライアントのうち、PowerShell 7 (pwsh) と、`curl.exe`・PowerShell 5.1 以外の HTTP クライアント
    - `code-server.md:40`: Linux arm64 の接続先の実機 (取得、ハッシュ、選択だけを検証済)
    - `code-server.md:167`: Linux arm64 での、表示言語の機能
    - `coding-agents.md:159`、`:225`: `chat.utilityModel`・`chat.utilitySmallModel`
    - `coding-agents.md:163`、`:212`、`:226`: 実際の Azure OpenAI のエンドポイント (ダミーのエンドポイントだけを使用)
    - `coding-agents.md:201`: 期限切れの後の、Copilot CLI の認証
    - `coding-agents.md:206`: 複数の MCP の接続を持つ Copilot CLI
    - `coding-agents.md:232`: agy、Claude Code、Codex、Grok の、取得元の確認、接続先への配置、認証、推論 (手元の `--version` だけ)
    - `coding-agents.md:193`: 通常の TCP の SSH の経路 (確認は、ProxyCommand 経由の `podman exec -i`)
    - `container.md:22`: Docker Engine (Podman の docker 互換の CLI だけ)
    - `container.md:23`: kubectl・Kubernetes (コマンドの書式だけ)
    - `operations.md:136`、`session-env.md:152`: `env_init`・`env_clear` を非公開にした場合の、起動時の初期化の失敗
    - `session-env.md:151`: `authorized_keys` の `command=` による `--init-*` の固定
    - `session-env.md:154`: SSH 経由の Linux の実機
    - `session-env.md:155`: arm64
    - `session-env.md:156`: SSH 経由の Windows の接続先
    - `session-env.md:157`: macOS の実機
    - `cli-without-mcp.md:244`: CLI 経由での、ブラウザーの code-server、手元の VS Code の接続、CLI 型エージェントの認証と推論
    - `cli-without-mcp.md:247`: Windows の手元から、ssh 経由の接続先
    - `cli-without-mcp.md:248`: 自動テストを超える、macOS の手元
    - `ssh-password.md:206`: macOS のクライアントの接続
    - `ssh-proxy.md:237`: macOS の端末でのパスワードの入力
    - `ssh-proxy.md:243`: NTLM のプロキシの手前に置く、cntlm 形式のローカルのプロキシ
    - `remote-dns.md:295`: Windows の接続先での、Copilot CLI・Copilot Chat
    - `remote-dns.md:296`: Windows Server、arm64 (Windows の remote-dns)
    - `remote-dns.md:303`: `web_fetch` 以外の、Copilot SDK の内部と、拡張ホストの中で直接、名前解決する拡張機能
    - `remote-dns.md:304`: arm64 での、専用コピー モード
    - `remote-dns.md:305`: ブラウザーの Web 拡張機能
    - `vscode-remote-ssh.md:47`、`:264`: arm64 の接続先
    - `vscode-remote-ssh.md:177`: VS Code の `update.mode` との組み合わせ
    - `vscode-remote-ssh.md:235`: `ssh -T` を通る経路 (使ったのは `podman exec -i` だけ)
    - `vscode-remote-ssh.md:246`: 接続中に求められる、版の更新
    - `vscode-remote-ssh.md:247`: `start.sh --commit` (自動テストだけ)
    - `vscode-remote-ssh.md:259`: 既定の 3 時間の猶予での、サーバーの終了
    - `vscode-remote-ssh.md:260`: macOS での `fetch.sh`
    - `vscode-remote-ssh.md:263`: Linux・macOS の VS Code での `ssh-key.sh`
    - どこにも記載がないもの: ポート転送 (`port-forward.md` に、検証済みの範囲がありません) と、arm64 の接続先での主なツール (arm64 のバイナリは配布されています。`user-guide.md:131`、`:133`)
- **本来あるべき姿**: 未検証の項目のそれぞれについて、検証する、対象外として文書に明記する、のどちらかが決まっています。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です (`docs/ja` の「未検証」を、すべて集めました)。行番号は、基準のコミットのものです。
- **今回の見送り理由**: 読み取りのみのレビューのため、検証していません。多くは、実機 (arm64、Windows Server、macOS) や、外部のサービスが必要です。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 N。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 5.2 で方針を確定しました。U-01〜U-06 を検証し、U-20 を対象外として制限に書き、ほかは文書の「未検証」の行を維持して、受け皿の 5 項目として転記します。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #169 と #174 (arm64 の CI と U-01〜U-03)、PR #179 (U-04)、PR #182 (U-05、U-06、U-20) で対処しました。「維持」の項目は、文書の「未検証」の行を残し、[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の BL-143〜BL-147 に、必要な環境ごとにまとめて起票しました。解決済みです。

### 影響範囲とリスク

- **影響対象**: `docs/ja/` と `docs/en/` の、各文書の検証済みの範囲
- **放置した場合のリスク**: 配布している arm64 のバイナリや、macOS の bridge が、実機で確かめられないまま、利用されます。未検証の項目が、いつまでも残ります。

### 推奨される対応策

- **恒久対応案**: 項目を、環境ごと (arm64、Windows Server、macOS、外部のサービス) にまとめ、検証の計画を立てます。CI で確かめられるもの (arm64 のランナーでの `go test`、macOS での `fetch.sh` など) は、CI に加えます。検証しないと決めた項目は、制限として、文書に記載します。BL-090 の一覧表と合わせて管理します。
- **参考情報**: 「現状の事象」に挙げた各行、BL-098

## BL-097 制限事項のうち未実装のもの

### 概要と問題点

- **現状の事象**: `docs/ja` の制限の記述のうち、設計上の境界ではなく、未実装の機能と読めるものがあります。レビューの担当の判断による分類は、次のとおりです。
    - 未実装と読めるもの
        - `port-forward.md:39`: TCP だけで、Unix ソケットと UDP の転送がない (過去のバックログで「容認」)
        - `ssh-proxy.md:243`: SOCKS・TELNET、NTLM・Negotiate・Digest、プロキシへの TLS、リダイレクトがない (過去に「対処不要」でクローズ)
        - `ssh-proxy.md:244`: 最初の中継より先の、プロキシがない (クローズ)
        - `ssh-proxy.md:245`、`ssh-password.md:216`: プロキシのパスワードへの SSH_ASKPASS と、OS の資格情報の保存先がない (クローズ)
        - `remote-dns.md:317` の一部: 逆引きと `gethostbyname` がない
        - `vscode-remote-ssh.md:277`: Linux の glibc だけで、Windows の接続先がない
        - `container.md:27`: Windows のコンテナーに対応しない
        - `coding-agents.md:8` (と、`.agents/skills/remote-hands-coding-agents/SKILL.md:8`、`:30`): CLI ごとの、検証済みの導入の手順がなく、「scaffold」である
        - `coding-agents.md:92`: agy・Grok の配布元を「追記します」としている (未了の作業)
    - 不足と読めるもの
        - `remote-dns.md:102`: 接続先が強制終了されると、次の起動か再起動まで、設定が残る (方針は未決定)
        - `vscode-remote-ssh.md:153`、`:275`: VS Code Server に remote-dns がなく、Web Fetch が失敗する (code-server には、専用コピー モードがあります)
        - `vscode-remote-ssh.md:276`: VS Code Server が、`cleanup.sh` まで、セッションより長く残る (「接続中だけリソースを占有」の原則との差)
        - `vscode-remote-ssh.md:228`: `/tmp/mcp-*/mcp.sock` が掃除されない
        - `container.md:87-96`: シェルのないコンテナーは、手作業の複写が必要で、スクリプトを使えない
        - `user-guide.md:621`: `wsl.exe` の経路では、スキルのスクリプトを使えない
        - `session-env.md:166`、`reference.md:1857`: 環境のツールを非公開にした場合に、回復の手段がない
        - `ssh-password.md:214`: 鍵のパスフレーズ、ワンタイム パスワード、パスワード変更の問い合わせに答えない (一部は意図、一部は不足)
    - 設計上の境界、または、避けられないもの
        - `ssh-password.md:213`: 照合がポートを無視する (設計の簡略化)
        - `ssh-password.md:212`: 入れ子の 2 段目では、保存済みパスワードを使えない
        - `remote-dns.md:317` の一部: musl、静的バイナリ、Node の `dns.resolve*` (`LD_PRELOAD` の性質)
        - `remote-dns.md:174`: Windows の DNS サーバーは、A・AAAA (と CNAME) だけに答える
        - `remote-dns.md:236`: ブラウザーの Web 拡張機能と、独自の DNS の API は対象外
        - `vscode-remote-ssh.md:272`: `scp -O` を止められない
        - `vscode-remote-ssh.md:274`: 版の固定が、文書化されていない変数に依存する (受け入れたリスク)
        - `code-server.md:45`: Windows の arm64 は未対応 (上流)
        - `code-server.md:78`: UNC のフォルダーは未対応で、Windows では、フォルダーの URL で回避する (上流の回避策)
        - `session-env.md:161`、`:162`、`cli-without-mcp.md:259`: 運ぶのは環境変数だけで、環境は、すべての呼び出し元で共有される
        - `cli-without-mcp.md:256`、`:258`: 確認は、フォアグラウンドのセッションだけで、切り離したセッションは、対話の認証ができない
        - `reference.md:1851-1854`: pty は `job_start` だけ、UTF-8 以外の文字コードを区別しない、管理ツールは Linux と Windows だけ
        - `client-proxy.md:45`: 規則は、解決後の IP ではなく名前に一致し、CIDR はない
- **本来あるべき姿**: 未実装と不足の項目について、実装する、または、制限として維持する、の判断が、記録されています。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。記述は読解で確認しました。分類は、レビューの担当の判断で、ユーザーの決定ではありません。括弧の中の「容認」「クローズ」は、過去のバックログでの扱いです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。過去にクローズした項目を再び扱うかどうかは、ユーザーの判断が必要です。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 N。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 5.3 で方針を確定しました。L-09 は解決済み、ほかの 16 項目は制限として維持します (コードと文書は変えません)。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): L-09 は解決済み (該当の記述がありません)、ほかの 16 項目は制限として維持します (Q-014、LADR-008)。コードと文書は変えていません。項目ごとの扱いは、継続案件の検討用 Markdown の Q-014 の表にあります。クローズしました。

### 影響範囲とリスク

- **影響対象**: 各機能の実装と、`docs/ja/`・`docs/en/` の制限の記述
- **放置した場合のリスク**: 利用者が必要とする構成 (NTLM のプロキシ、Unix ソケットの転送、Windows の接続先での VS Code Remote など) への対応の判断が、機会ごとの個別の検討になります。

### 推奨される対応策

- **恒久対応案**: 「不足と読めるもの」を優先して、扱いを決めます。特に、`remote-dns.md:102` (強制終了の後に設定が残る) と、`vscode-remote-ssh.md:276` (切断後もサーバーが残る) は、製品の原則に関わります。「未実装と読めるもの」は、需要に応じて判断します。BL-051 と BL-052 は、この一覧の一部への、具体的な対応です。
- **参考情報**: 「現状の事象」に挙げた各行、`docs/prompts/past/261031-port-forward-backlog.md`、`docs/prompts/past/261113-ssh-proxy-backlog.md`

## BL-098 過去の記録に残る持ち越し先のない項目

### 概要と問題点

- **現状の事象**: `docs/prompts/past/` の記録に、持ち越し、見送り、未確認として記録され、受け皿のバックログがない項目があります。レビューの時点で、`docs/prompts/current/` は空でした。バックログのファイルにある項目は、次のとおりです。
    - `261101-code-server-backlog.md:23`、`:53`: BL-001 の arm64 の実機の確認。「容認」とされ、後続のバックログへは、明示的に転記されていません。文書では、未検証のままです (`code-server.md:40`、`:167`)。
    - `261101-code-server-backlog.md:141`: Docker Engine と kubectl は、一部だけ確認。どのバックログにも入っていません。文書は `container.md:22-23` です。
    - `261103-vscode-remote-ssh-backlog.md:7`、`:59`、`:156`: 「接続中の版の更新要求」は、未検証のままクローズ。文書は `vscode-remote-ssh.md:246` です。
    - `261103-vscode-remote-ssh-backlog.md:157`: Copilot CLI が、「ide を待ち続ける」(VS Code の連携)。どの文書にもありません。
    - `261103-vscode-remote-ssh-backlog.md:111`: `update.mode` による緩和は、未検証。文書は `:177` です。
    - `261103-vscode-remote-ssh-backlog.md:212-214`: arm64 の接続先、macOS のクライアント (`fetch.sh` の shasum、`ssh-key.sh`)、Linux の VS Code での `ssh-key.sh`。文書は `:260`、`:263`、`:264` です。
    - `261103-vscode-remote-ssh-backlog.md:238`: 既定の 3 時間の猶予。文書は `:259` です。
    - `261031-port-forward-backlog.md:23`: BL-001 の、Unix ソケット・UDP の転送。「容認」(需要に応じて)。持ち越し先はなく、制限として文書化されています。
    - `261113-ssh-proxy-backlog.md:23-26`: BL-003 から BL-006 (SOCKS・TELNET、Basic 以外の認証、後段の中継のプロキシ、資格情報の保存先)。所有者の判断で、「クローズ (対処不要)」。持ち越し先は、ありません。BL-004 が提案した cntlm での検証は、未検証のままです (`ssh-proxy.md:243`)。
    - すべて解決済みで、持ち越しがないもの: `261031-todo`、`261031-port-forward` の BL-002 から BL-004、`261101-code-server` の BL-002 から BL-004、`261101-code-server-followup`、`261101-session-socket-ci`、`261118-cli-session`、`261128-session-init`
- バックログのファイルがない作業の記録 (未解決の項目が、「残課題」「未確認の項目」「未検証」の節にあるもの) は、次のとおりです。
    - `261105-windows-remote-dns-configure-design.md:56-57`: IPv6 だけの環境と、単一ラベルの名前。どの文書にもありません。
    - `261105-windows-remote-dns-volatile-design.md:50`: 接続先が強制終了された場合の、即時の後始末 (「方針の判断が必要」)。差は、`remote-dns.md:102` に記載されています。
    - `261105-windows-standard-user-validation.md:68`: パスワード認証でのログオンの場合。文書にありません (`user-guide.md:552` が挙げるのは、他の不足だけです)。
    - `261105-windows-ssh-stdin-validation.md:73`、`:75`: 読み取りが止まる場所と、`findstr` では止まらない理由、pwsh 7 の動作。文書にありません。
    - `261105-windows-remaining-validation.md:61`: 統合ターミナルの、最初の表示が遅い原因。文書にありません。
    - `261105-byok-certstore-utility-validation.md:40`: Linux の、エディター内の Chat での、ユーティリティ モデル。文書は、Windows だけを検証済とし (`coding-agents.md:224`)、Linux を未検証として記載していません。
    - `261105-copilot-byok-validation.md:53`: code-server のターミナルでの、BYOK を使う、対話モードの Copilot CLI。文書にありません。
    - `261105-wsl-byok-validation.md:45`: `wsl.exe` の経路への、`remote.sh`・`deploy.sh` の対応。文書化されているのは、制限だけです (`user-guide.md:621`)。
    - `261118-cli-session-validation.md:89`: Windows での、Enter だけによる拒否は、未確認。文書にありません (軽微)。
    - `261128-session-init-validation.md:101-103`: `command=` による固定、環境のツールを非公開にした場合の失敗 (自動テストもなし)、Linux・arm64・SSH 経由の Windows・macOS。文書にはあります (`session-env.md:151-157`) が、バックログは「残課題なし」としています。
    - `261104-windows-remote-dns-design.md:64-65`: Windows での Copilot CLI・Chat、Windows Server・arm64。文書にはあります (`remote-dns.md:295-296`) が、バックログはありません。
    - `261103-copilot-chat-remote-dns-validation.md:44-45`: SDK の内部と、拡張ホストでの名前解決。文書にはあります (`remote-dns.md:303`) が、バックログはありません。
    - `261114-ssh-pass-validation.md:100`: macOS のクライアント。「確かめないことにした (利用者の判断)」。文書にあります (`ssh-password.md:206`)。判断により、クローズ済みです。
    - 改名の作業 (コミット `66417d1`、`75b5143`) には、`docs/prompts` に記録がなく、その残り (BL-093) にも、バックログがありませんでした。
- 構造の面では、過去の約 20 の作業のうち、`-backlog.md` を持つのは 9 つです。残りは、未解決の項目を、設計や検証の記録に置いています。`AGENTS.md` の、記録を `past/` へ移す規則は、バックログを前提に書かれており、これらの項目を対象にしていません。
- **本来あるべき姿**: `AGENTS.md` の規則のとおり、作業の記録が `past/` へ移るのは、バックログのすべての項目が解決するか、別のバックログへ持ち越された後です。未解決の項目は、最新のバックログで把握できます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。`*-backlog.md` は全文を読み、その他の記録は、「持ち越し」「見送り」「未対応」「保留」「TODO」などの語で検索して確認しました (`past/` は、約 2.3 万行あります)。確認方法は読解です。過去の記録は、当時の断面であり、現在のコードや文書と異なる場合があります。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。`past/` の記録は更新しない規則のため、この課題に転記して引き継ぎます。「容認」や「クローズ」とされた項目を再び扱うかどうかは、ユーザーの判断が必要です。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 N。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 5.4 で方針を確定しました。P-01〜P-06 は「未検証」の行を追記し、P-07 は BL-099 の Windows の手順で確かめ、P-08〜P-11 は何もしません。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #182 で P-01〜P-06 の「未検証」の行を追記し、PR #180 の Windows PowerShell 5.1 での確認で P-07 (Enter だけでの拒否) を確かめました。P-08〜P-11 は何もしていません (Q-015)。追記した行は、[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の BL-145〜BL-147 に含めました。解決済みです。

### 影響範囲とリスク

- **影響対象**: `docs/prompts/past/` の各記録が扱った機能 (code-server、VS Code Remote - SSH、Windows の remote-dns、Windows の標準ユーザー、Windows の SSH の標準入力、BYOK、WSL、CLI のセッション、セッション環境)、`AGENTS.md` の「Updating」
- **放置した場合のリスク**: 過去の作業で分かっていた未確認の事項が、どのバックログからも見えなくなります。特に、文書にも記載のない項目 (Copilot CLI の ide 待ち、IPv6 だけの環境、単一ラベルの名前、パスワード認証のログオン、pwsh 7 の動作、Linux のユーティリティ モデル、対話モードの BYOK) は、記録を読み直さない限り、忘れられます。

### 推奨される対応策

- **恒久対応案**: この課題の項目を、BL-096 の未検証の項目と突き合わせ、検証する、制限として文書に書く、対処しない、のいずれかを、項目ごとに決めます。文書に記載のない項目は、未検証または制限として、該当する文書に追記します。`AGENTS.md` の規則に、バックログを持たない作業の、未解決の項目の扱い (設計や検証の記録の「残課題」を、バックログへ転記してから `past/` へ移す) を加えることを検討します。
- **参考情報**: `docs/prompts/past/` の、上に挙げた各ファイルと行、`AGENTS.md` の「Updating」、BL-093、BL-096、BL-097

## BL-099 session の確認で、端末の先行入力の破棄を実際の端末で確認する

### 概要と問題点

BL-008 の対策で、質問の表示前に端末の未読の入力を破棄する (Linux は `tcflush`、macOS は `TIOCFLUSH`、Windows は `FlushConsoleInputBuffer`) ようにしました。自動テストは、偽の端末の入力キューと、読み取り済みの行を時刻で捨てる処理を検証しています。実際の端末 (PTY、Windows の ConPTY とコンソール) で先行入力が破棄されることは、確認していません。

- **現状の事象**: `internal/session/confirm_stale_test.go` は、`prompter.flush` を差し替えた偽の端末で検証しており、`flush_linux.go`、`flush_darwin.go`、`flush_windows.go` の呼び出し自体は実行していません。
- **本来あるべき姿**: 実際の端末で、質問の前に入力した `y` が承認にならないことを、OS ごとに確認します。

### 経緯と見送り理由

- **摘出契機**: 261203-review-remediation の BL の対策で、検証できなかった範囲として判明しました。
- **今回の見送り理由**: 実機または追加の環境が必要で、この案件の範囲 (回帰テストと CI による検証) を超えるためです。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 M。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 4.2 で方針を確定しました。疑似端末での自動テストを加え、Windows は実際のコンソールでの手作業で確かめます。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #180 で、疑似端末での自動テスト (Linux、macOS) を加え、Windows PowerShell 5.1 の実際のコンソールで確かめました。PR #187 で、PowerShell 7.7.0 のコンソールでの結果 (手順 3〜5 合格) を文書に反映しました。解決済みです。

### 影響範囲とリスク

- **影響対象**: `internal/session/flush_*.go`、`remote-hands session` で `--confirm` を使う利用者
- **放置した場合のリスク**: 破棄の呼び出しが効かない環境では、読み取り済みの行を捨てる処理だけが防御になり、読み取りが始まる前に端末にたまった入力が最初の質問で承認になる可能性が残ります。

### 推奨される対応策

- **恒久対応案**: Linux (PTY を使う自動テスト)、macOS、Windows の実機で、`session` を前面で起動して `fs_remove` の確認の前に `y` と Enter を入力する手順を確認します。PTY を使うテストを CI に加えられるかも検討します。

## BL-101 OpenSSH 8.4 の実機で ssh-pass の既定の無効を確認する

### 概要と問題点

BL-004 の対策で、OpenSSH 8.4 を 8.5 より前として扱い、既定で無効にしました。版の判定は自動テストで検証していますが、実際の 8.4 のクライアント (Debian 11 の 8.4p1 など) では確認していません。

- **現状の事象**: `internal/sshpass` の `TestModeFor` が、`ssh -V` の出力の文字列で判定を検証しているだけです。
- **本来あるべき姿**: 8.4 の実機で、既定では保存済みのパスワードを渡さず、`REMOTE_HANDS_SSH_ASKPASS_LEGACY=1` のときにパスワード認証の問い合わせにだけ答えることを確認します。

### 経緯と見送り理由

- **摘出契機**: 261203-review-remediation の BL の対策で、検証できなかった範囲として判明しました。
- **今回の見送り理由**: 実機または追加の環境が必要で、この案件の範囲 (回帰テストと CI による検証) を超えるためです。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 M。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 4.3 で方針を確定しました。podman の Debian 11 のコンテナー (OpenSSH 8.4p1) で確かめます。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #178。podman の Debian 11 (OpenSSH 8.4p1) で、既定の無効と `BACKSCRATCHER_SSH_ASKPASS_LEGACY=1` を確かめ、文書の行を「検証済」にしました。偽装した問い合わせの条件は 8.4 では確かめておらず、[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の BL-149 に記録しました。解決済みです。

### 影響範囲とリスク

- **影響対象**: `internal/sshpass`、OpenSSH 8.4 のクライアントの利用者
- **放置した場合のリスク**: 8.4 に固有の動作 (`SSH_ASKPASS_REQUIRE` の解釈と、`DISPLAY` の設定の併用) による不具合を見逃します。

### 推奨される対応策

- **恒久対応案**: Debian 11 のコンテナーなどで、偽装した問い合わせ (`alice@hop1's password:`) を送る試験用のサーバーに対して確認します。

## BL-111 MCP とデータの公平な送信を実際の遅い SSH 経路で未検証

### 概要と問題点

- **現状の事象**: BL-026 (PR #83) の、送ったバイト数による公平な送信と、進まない書き込みの監視は、速度を抑えたパイプの試験 (`internal/channel/fair_test.go`) で確かめました。実際の遅い SSH 経路での、`transfer_push` とポート転送の共存と、30[s] を超える 1 つのメッセージの書き込みは確かめていません。race detector の下では、データの次のフレームを待つ時間 (1[ms]) に間に合わないことが多く、データの割合は約 8% に下がりました (試験の下限は 1/20)。
- **本来あるべき姿**: 実際の遅い経路で、転送中もポート転送と MCP の応答が止まらないことが確かめられています。

### 経緯と見送り理由

- **摘出契機**: 261204-remediation-phase4 の BL-026 の作業。
- **今回の見送り理由**: 帯域を絞った SSH の実機の環境がないため。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 M。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 4.6 で方針を確定しました。この案件では実施しません。未検証のまま、案件の終わりに継続案件の残課題一覧へ転記します。検討中のままです。
  - 2026-12-08 (261208-backlog-iteration3): 実施していません (Q-011 の G)。[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の同じ課題 ID へ転記しました。

### 影響範囲とリスク

- **影響対象**: `internal/channel/channel.go` の書き込み側、`internal/channel/meter.go`、`internal/bridge/bridge.go` の `process`
- **放置した場合のリスク**: CPU の負荷が高い環境では、データの割合が公平な値より下がる場合があります。

### 推奨される対応策

- **恒久対応案**: 帯域を絞った経路 (例: `tc` で制限した SSH) で、大きな `transfer_push` の最中のポート転送の速度と MCP の応答時間を測ります。データの割合が下がる場合は、ストリームが次のフレームを書き込みの完了を待たずに積める形 (送信の先読み) を検討します。
- **参考情報**: PR #83、`internal/channel/fair_test.go`

## BL-124 sudo のコマンドの終了の残りの範囲

### 概要と問題点

- **現状の事象**: BL-109 (PR #116) で、パスワードが必要な sudo のタイムアウトとキャンセルの終了、`use_pty`、`left_running` を、CI の ubuntu-latest (sudo-rs 0.2.13) で確かめました。次は未検証です。
    - パスワードが必要な sudo での、接続の終了時の終了 (`sudo -n` で kill するため、コマンドが残る場合がある。文書の制限)
    - `pty` のジョブから起動した sudo と `use_pty`
    - sudo-rs が sudoers の `timestamp_timeout=0` と `use_pty` を適用したか (個別には確かめていない)
    - 従来の sudo (sudo-rs でないもの) での、パスワードが必要な場合 (macOS の CI はパスワードなしだけ)
- **本来あるべき姿**: 未定 (整理の段階で詳細化します)。接続の終了時の kill をパスワードが必要な sudo でも行うかを含めて検討します。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-109 の範囲の決定と検証。確認方法は CI のログです。
- **今回の見送り理由**: 最終仕様の範囲外のため。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 M。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 4.4 で方針を確定しました。従来の sudo での CI のジョブと、`pty` のジョブから起動した sudo の自動テストを加えます。接続の終了時の終了は未検証のまま残します。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #177 で、従来の sudo (ubuntu-24.04 の 1.9.15p5) での CI と、`pty` のジョブから起動した sudo の自動テストを加えました。パスワードが必要な sudo での接続の終了時の終了は実施していないため (Q-011 の H)、残りを [261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の同じ課題 ID へ転記しました。

## BL-125 svc_control の Windows の実際のサービスでの時間切れ

### 概要と問題点

- **現状の事象**: BL-110 (PR #117) で、Windows の `pause` と `continue` を test-bed の `seclogon` で確かめました。Windows の実際のサービスで `wait_sec` が切れたときの `in_progress` は、待ちの判定の単体テストだけで、未検証です。test-bed (Windows 11 ビルド 26300.9974) の `LanmanServer` は一時停止を受け付けません (`NOT_PAUSABLE`)。
- **本来あるべき姿**: 応答の遅いサービス (テスト用のサービスなど) で、時間切れの `in_progress` を確かめる。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-110 の範囲の決定と検証。確認方法は実行です。
- **今回の見送り理由**: 応答の遅いサービスの当てがないため。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 M。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 4.5 で方針を確定しました。CI の windows-latest に、テスト専用のサービスを使う自動テストを加えます。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #186 で、テスト専用のサービスを使う自動テスト (`TestSvcControlWindowsServiceTimeout`) を加え、CI の windows-latest で PASS を確かめました。解決済みです。

## BL-127 GOPROXY=direct でのモジュール取得の失敗

### 概要と問題点

- **現状の事象**: `GOPROXY=direct go list -m github.com/hondarer/remote-hands-mcp@main` (`@latest`、`@ca9822158b3a` も同じ) が、`git fetch --unshallow -f --end-of-options origin` の段階で `fatal: shallow file has changed since we read it` (終了コード 128) となり失敗します。モジュール キャッシュを空にしても、`GIT_CONFIG_GLOBAL=/dev/null` でも再現します。同じ環境で `github.com/modelcontextprotocol/go-sdk@main` は `GOPROXY=direct` で取得できます。同じ `git fetch --depth=1` と `git fetch --unshallow` を手動で実行すると成功します。`GOPROXY=https://proxy.golang.org` では `v0.0.0-20261201225550-ca9822158b3a` に解決します。
- **本来あるべき姿**: `GOPROXY=direct` でも、ほかのモジュールと同じように取得できること。

### 経緯と見送り理由

- **摘出契機**: GitHub リネーム後の Go モジュール パスの確認中に発見しました。
- **今回の見送り理由**: 新しい名前での解決は proxy.golang.org 経由で確認でき、改名の受入条件は満たせるためです。原因 (改名と無関係のタグ形式か、Go 1.27.4 と Git 2.56.0 の組み合わせか) の切り分けは本案件の範囲外です。改名前の名前で同じ現象が起きたかは未確認です。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 課題 ID は、転記元 (261202-remote-hands-rename-backlog.md) では BL-001 です。`docs/prompts/past/` の各一覧にも別の BL-001 があり、重ならないよう、転記時に BL-127 へ振り直しました。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 M。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 4.6 で方針を確定しました。リポジトリでは対処しません。原因と回避の方法は継続案件の簡易 ADR (LADR-007) に記録しました。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): リポジトリでは対処しません (Q-012、LADR-007)。原因はリポジトリの外 (Git の自動メンテナンスと、Go の浅い取得の競合と考えられること) にあり、案内している導入の方法には影響しません。原因と回避の方法は、継続案件の簡易 ADR の LADR-007 と、[261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の「反映と検証の記録」にあります。クローズしました。

### 影響範囲とリスク

- **影響対象**: `GOPROXY=direct` や `GOPRIVATE` を設定して、このモジュールを `go install` や `go get` で取得する利用者。
- **放置した場合のリスク**: 既定の `GOPROXY` を使う利用者には影響しません。direct 取得を使う環境では、ソースからの `go install` ができません。

### 推奨される対応策

- **恒久対応案**: `GIT_TRACE=1 GOPROXY=direct go list -m ...@main` で Go が実行する git コマンドを記録し、手動の手順との違いを特定します。タグ `v2026xxxx.0.0` はメジャー バージョンが 2 以上で `/vN` の付かないモジュール パスと組み合わさっており、Go がタグの扱いのために追加の取得を行っている可能性があります。原因が Go または Git の不具合であれば上流へ報告します。
- **参考情報**: 全体管理文書の「反映と検証の記録」の Go モジュール パスの行。

## BL-119 VS Code スキルの実際の接続での未検証の範囲

### 概要と問題点

- **現状の事象**: BL-066、新規 A、新規 B (PR #106、#108) の動作は、自動試験と、Oracle Linux 8.10 の一時コンテナでの ssh による代替で確認しました。次は未検証です。
    - VS Code のクライアント (Remote - SSH) から接続したときに、VS Code Server、agent host、サーバーが起動するターミナルのシェルへ、印 `REMOTE_HANDS_VSCODE_SKILL=1` が引き継がれること
    - `status.sh` の agent host の supervisor の検査の分岐 (印のある supervisor だけを対象にする)
    - Oracle Linux 9 と 10、arm64 の実機
    - remote-hands の `transfer_push`、`job_start`、`forward_open` を通した手順全体 (`umask 002` の利用者を含む)
- **本来あるべき姿**: VS Code のクライアントからの接続で上の各点を確かめ、`docs/ja/vscode-remote-ssh.md` の検証済みの範囲を更新する。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-066 と新規 A の検証 (副エージェントの報告)。確認方法は検証の報告です。
- **今回の見送り理由**: 一時コンテナには GUI の VS Code から接続していないため。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 G) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件では対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の同じ課題 ID へ転記しました。

## BL-123 connect スキルの Windows の未検証の範囲 (BL-121 の残り)

### 概要と問題点

- **現状の事象**: BL-074 と BL-121 (PR #109、#118) で、Windows 11 (ビルド 26300.9974、amd64、OpenSSH_for_Windows 9.5p2) の既定のシェルが cmd、Windows PowerShell 5.1、PowerShell 7.7.0 の場合と、その機械自身を中継にした ProxyJump の経路を確かめました。次は未検証です。
    - Windows Server、arm64、ほかの OpenSSH の版
    - 既定のシェルが bash などの場合 (`detect.sh` は `shell=unknown (...)` を出す)
    - 中継のシェルが評価する入れ子の経路 (WSL などを中継にする経路)
    - `probe.sh` は起動の応答だけを確かめ、オプションの値 (空白や `"` を含むもの) がそのまま届いたかは確かめていない
- **本来あるべき姿**: 上の環境で `detect.sh`、`deploy.sh`、`probe.sh` を確かめ、利用ガイドの検証済みの範囲を更新する。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-121 の範囲の決定 (最終仕様の範囲外) と検証。確認方法は検証の記録です。
- **今回の見送り理由**: 検証に使える環境がないため。
- **継続作業での経緯と対処**: [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 G) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件では対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。[261208-backlog-iteration3-backlog.md](../current/261208-backlog-iteration3-backlog.md) の同じ課題 ID へ転記しました。

## BL-136 非推奨になった charmbracelet/x/vt の置き換え

### 概要と問題点

- **現状の事象**: `go get github.com/charmbracelet/x/vt@v0.1.1` が `module github.com/charmbracelet/x/vt is deprecated: use charm.land/cvt instead.` を表示します。`go.mod` は v0.1.1 を直接依存として使っています (PR #156)。
- **本来あるべき姿**: 保守が続くモジュールに依存しています。

### 経緯と見送り理由

- **摘出契機**: 前の案件 (261207-multi-agent-remediation) の第 3 ゲートの後、dependabot の更新 (#144〜#148) を PR #156 にまとめた際の `go get` の表示。
- **今回の見送り理由**: 置き換え先の API の差を調べていないため、版の更新だけにしました。この案件の対象に加えるかは Q-001 で確認します。
- **継続作業での経緯と対処**: 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](../current/261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 J。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](../current/261208-backlog-iteration3-design.md) の 2.2 で方針を確定しました。`charm.land/cvt` v1.0.0 へ置き換えます (PR #158 はマージしません)。対応中です。
  - 2026-12-08 (261208-backlog-iteration3): PR #170 で `charm.land/cvt` v1.0.0 へ置き換えました。dependabot の PR #158 は、マージせずに閉じました。解決済みです。

### 影響範囲とリスク

- **影響対象**: `go.mod`、`charmbracelet/x/vt` を使うパッケージ (`git grep -l charmbracelet/x/vt` で特定)
- **放置した場合のリスク**: 低。当面は動作しますが、不具合や脆弱性の修正が届かなくなる可能性があります。

### 推奨される対応策

- **恒久対応案**: `charm.land/cvt` の API と、現在の利用箇所の差を調べ、置き換えます。端末の描画のテストで動作を確かめます。
- **参考情報**: PR #156
