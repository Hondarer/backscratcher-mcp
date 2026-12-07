<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-07 15:26:40 JST
最終更新エージェント: claude code (back-wsl)
稼働 OS: Linux (WSL)
上流文書: 261206-backscratcher-rename-overview.md (全体管理文書)、261206-backscratcher-rename-design.md (最終仕様)、261206-backscratcher-rename-discussion.md (検討用 Markdown)、261206-backscratcher-rename-lightadr.md (簡易 ADR)、../past/261206-wsl-auto-remediation-backlog.md (対策元の残課題一覧)。いずれも削除されている場合があります。
下流文書: 261207-multi-agent-remediation-overview.md (継続案件の全体管理文書、検討 ID `261207-multi-agent-remediation`)、261207-multi-agent-remediation-discussion.md (継続案件の検討用 Markdown)、261207-multi-agent-remediation-design.md (継続案件の最終仕様)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この残課題一覧は、../past/261206-wsl-auto-remediation-backlog.md の 45 件のうち、261206-backscratcher-rename で対策した BL-117 を除く 44 件と、261206-backscratcher-rename の作業中に判明した 1 件 (BL-128) をまとめたものです。課題 ID は、転記元のものを維持します。このファイルの残課題を参照して新たな成果物の作成または更新を始めるときは、元案件の再開とは別の作業として扱います。その開始には agree-before-implement を原則として使い、新しい全体管理文書と検討用 Markdown から開始してください。継続作業によってこのファイルの残課題を対策する場合は、このファイルや各項目の記載を削除することなく、継続作業の開始時から各段階において、このファイルのメタ情報、各項目の状態、および経緯と対処を随時更新してください。転記した項目の行番号やファイルのパスは転記元の時点のもので、改名 (`remote-hands` から `backscratcher`) の前の名前を含みます。
-->

# 261206 backscratcher 改名 残課題一覧

ファイル名: `261206-backscratcher-rename-backlog.md`

## 案件の識別

案件名: `261206-backscratcher-rename`
作成日: `2026-12-07`
整理状態: 整理済み

この文書は、案件 `261206-backscratcher-rename` で対策しなかった残課題の一覧です。次の 2 つから成ります。

- [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の 45 件のうち、この案件で対策した BL-117 を除く 44 件。課題 ID は、転記元の一覧のものを維持します。各項目の本文は、転記元からそのまま転記し、「継続作業での経緯と対処」だけを書き換えました。本文のファイルのパス (`.agents/skills/remote-hands-*`、`cmd/remote-hands` など) と行番号は、転記元の時点のものです。改名後は、`remote-hands` を `backscratcher` と読み替えます。
- この案件の作業中に判明した 1 件 (BL-128)。

### この案件で容認した限界

次の事項は、対策せずに明記した限界です。課題ではありません。

- 後方互換はありません。旧名の配置物 (実行ファイル、状態ディレクトリ、スキルの配置、SSH 鍵、MCP の登録名) は、自動では移行も削除もされません (リリース ノートに記載)。
- `docs/prompts/` の記録と、既存のタグとリリースは、旧名を含みます。

## 残課題一覧

区分の欄には、スキルの区分に続けて課題の種別を記載しています。

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-039 | ジョブの終了理由が分からない | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-045 | 転送の再開と更新時刻による比較 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-046 | 読み取り後に変更されたファイルの上書き防止 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-047 | ファイルと検索の小機能 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-048 | ネットワーク ツールの TLS 引数の統一と接続先の指定 | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-049 | 転送とプロキシの接続別の情報 | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-050 | remote-dns の診断手段 | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-051 | 名前解決アダプターの接続先リゾルバーへのフォールバック | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-052 | 経路プロキシの 407 で提示された認証方式を示す | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-053 | 終了したセッションの理由を CLI から確認する | 作業中摘出 / 機能追加 | 中 | 次フェーズへ転記 |
| BL-062 | 危険度の高い処理の回帰テスト不足 | 作業中摘出 / テスト | 中 | 対応済み |
| BL-068 | code-server スキルの更新と削除の経路 | 作業中摘出 / 機能追加 | 中 | 対応済み |
| BL-069 | connect スキルの削除と状態確認 | 作業中摘出 / 機能追加 | 中 | 対応済み |
| BL-070 | Windows クライアントの取得処理のプロキシ設定と再試行 | 作業中摘出 / 不具合 | 低 | 対応済み |
| BL-071 | スキル間で重複したヘルパーのずれ | 作業中摘出 / 整理 | 中 | 対応済み |
| BL-072 | 重複した説明の段落の整理 | 作業中摘出 / 整理 | 低 | 対応済み |
| BL-076 | スキルのテスト不足 | 作業中摘出 / テスト | 中 | 対応済み |
| BL-078 | Go ツールチェーンの固定と依存更新の仕組み | 作業中摘出 / CI | 中 | 対応済み |
| BL-079 | リリース物の検証手段と権限 | 作業中摘出 / CI | 中 | 対応済み |
| BL-080 | Makefile の前提と .gitignore | 作業中摘出 / CI | 低 | 対応済み |
| BL-089 | 文書規約に合わない記述 | 作業中摘出 / 文書 | 中 | 対応済み |
| BL-090 | 検証済みの範囲と制限の節 | 作業中摘出 / 文書 | 中 | 対応済み |
| BL-091 | リファレンスの構成と体裁 | 作業中摘出 / 文書 | 低 | 対応済み |
| BL-093 | 改名に伴う更新手順と旧名の略称 | 作業中摘出 / 文書 | 中 | 対応済み |
| BL-094 | リポジトリ単位の文書 | 作業中摘出 / 文書 | 中 | 対応済み |
| BL-095 | 複数箇所で管理している記述 | 作業中摘出 / 整理 | 低 | 対応済み |
| BL-096 | 未検証の項目の受け皿 | 作業中摘出 / 検証 | 中 | 次フェーズへ転記 |
| BL-097 | 制限事項のうち未実装のもの | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-098 | 過去の記録に残る持ち越し先のない項目 | 過去 backlog からの転記 / 検証 | 中 | 次フェーズへ転記 |
| BL-099 | session の確認で、端末の先行入力の破棄を実際の端末で確認する | 作業中摘出 / 検証 | 中 | 次フェーズへ転記 |
| BL-101 | OpenSSH 8.4 の実機で ssh-pass の既定の無効を確認する | 作業中摘出 / 検証 | 低 | 次フェーズへ転記 |
| BL-106 | 時間に依存するテストが CI の負荷で不安定になるおそれがある | 作業中摘出 / テスト | 低 | 対応済み |
| BL-108 | TestNegotiationRules が CI で間欠的に失敗する | 作業中摘出 / テスト | 低 | 対応済み |
| BL-111 | MCP とデータの公平な送信を実際の遅い SSH 経路で未検証 | 作業中摘出 / 検証 | 低 | 次フェーズへ転記 |
| BL-112 | remotedns のテストが手元の Windows で待ち受けに失敗することがある | 作業中摘出 / テスト | 低 | 対応済み |
| BL-113 | ポート転送の宛先の拒否の規則がない | 作業中摘出 / 機能追加 | 低 | 次フェーズへ転記 |
| BL-114 | 出力の truncated の意味がツールによって違う | 作業中摘出 / 整理 | 低 | 次フェーズへ転記 |
| BL-118 | TestWindowUpdatesAreCoalesced が race の下で間欠的に失敗する | 作業中摘出 / テスト | 低 | 対応済み |
| BL-119 | VS Code スキルの実際の接続での未検証の範囲 | 作業中摘出 / 検証 | 中 | 次フェーズへ転記 |
| BL-123 | connect スキルの Windows の未検証の範囲 (BL-121 の残り) | 作業中摘出 / 検証 | 低 | 次フェーズへ転記 |
| BL-124 | sudo のコマンドの終了の残りの範囲 | 作業中摘出 / 検証 | 低 | 次フェーズへ転記 |
| BL-125 | svc_control の Windows の実際のサービスでの時間切れ | 作業中摘出 / 検証 | 低 | 次フェーズへ転記 |
| BL-126 | 文書のリンクの検査の対象外の項目 | 作業中摘出 / CI | 低 | 対応済み |
| BL-127 | GOPROXY=direct でのモジュール取得の失敗 | 作業中摘出 / 過去 backlog からの転記 | 低 | 次フェーズへ転記 |
| BL-128 | TestLogQueryGrepScansBack が WSL で失敗する | 作業中摘出 / テスト | 低 | 対応済み |

Table: 残課## BL-039 ジョブの終了理由が分からない

### 概要と問題点

- **現状の事象**: ジョブの `Status` には、タイムアウトや強制終了を示すフィールドがありません (`internal/jobs/jobs.go:66-80`)。`exec_run` の `proc.Result` には、`timed_out` と `cancelled` があります。`Stop` は `j.signaled` を設定しません (`jobs.go:439-445`)。`job_stop` の既定の `kill` は `Stop` へ回り (`internal/tools/exec.go:464-465`)、他のシグナルは、名前を記録する `Signal` へ回ります (`jobs.go:430-434`)。`jobs.go:187-190` は `ExitError` を捨てるため、`error` も空です。`job_start timeout_sec=600` のビルドが時間切れで終了させられると、`running:false, exit_code:-1` (Windows は 1) になり、異常終了やメモリ不足による強制終了と区別できません。既定のシグナルで `job_stop` した後は、スキーマが「job_stop で最後に送ったシグナル」としている `signal` がありません。
- **本来あるべき姿**: ジョブの状態から、終了の理由 (時間切れ、利用者による停止、自然な終了) が分かります。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。`jobs.go:439-445` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

### 影響範囲とリスク

- **影響対象**: `internal/session/session.go`、`internal/session/cmd.go`、`.agents/skills/remote-hands-cli/SKILL.md`、`docs/ja/cli-without-mcp.md`
- **放置した場合のリスク**: MCP を使えないエージェントが、切断の原因を把握できず、同じ失敗を繰り返します。

### 推奨される対応策

- **恒久対応案**: `session logs [--name]` (少なくとも `session dir`) を追加し、`State` にログのパスを載せます。`NAME.log` があるときは、`NotRunningError` に、ログの場所と最後の行を含めます。`session list` は、残った項目を削除するか、報告します。開始時は、直前のログを別名で残します。
- **参考情報**: `internal/session/session.go:48-61`、`:121-123`、`:168-176`、`internal/session/cmd.go:171`

71`

## BL-062 危険度の高い処理の回帰テスト不足

### 概要と問題点

- **現状の事象**: 終了処理、ポリシー、フラグ、チャネル、クライアント側の権限に、テストのない処理があります。プロセスとジョブでは、`internal/jobs/jobs_test.go` にあるのは `TestInitialStdinOrder` (と PTY のテスト 1 つ) だけで、`internal/proc/exit_test.go:56` は、終了させた親の直接の子だけを確認します。フラグでは、`cmd/remote-hands/init_test.go` が、`--init-*` のフラグだけを確認します。ポリシーでは、`internal/server/features_test.go:239-294` が、許可ホストの拒否を 1 つだけテストし (拒否されたホストへのリダイレクト、`proxy` 引数、CIDR 規則はなし)、`:296-359` に、読み取り専用の `net_exchange` のケースがありません。チャネルでは、`internal/channel/channel_test.go` に、書き込み待ちがある状態での相手の `close`、制御用キューへの負荷、MCP とデータの公平性、キャンセルされた `Listen` のテストがありません。bridge では、`internal/bridge/bridge_test.go:130-283` (`TestTransfer`、`TestLocalPolicy`、`TestTransferParallel`) が、実サーバーだけを接続先に使い、悪意のあるマニフェストやリンクの起点を使いません。規則のテストに、別表記のケースがありません。クライアント側では、Windows のセッション ディレクトリの保護に、自動の確認がありません (`internal/ownerdir/ownerdir_test.go:18-20` は、Windows では検査の前に戻り、`internal/session/session_test.go:209-211` は、`TestDirPermissions` を省きます。文書は、Windows の ACL を、手動での確認だけとしています)。OpenSSH 8.4 での前置のない問い合わせ、先行入力、余った引数、接続中の停止のテストもありません。
- **本来あるべき姿**: この文書の不具合の課題のそれぞれに、再発を検出するテストがあります。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセス、多重化チャネルと bridge、クライアント側 CLI の各レビュー。確認方法は読解です。チャネルと bridge の不具合 (BL-001、BL-015、BL-023〜BL-026、BL-032) は、30〜80 行の短いインメモリのテストで再現できました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): 項目 1〜7 は既存のテストで確認済みで、許可外のホストへのリダイレクトのテストを追加しました (PR #127)。項目 8 (Windows の DACL) は別の PR で対応します。
  - 2026-12-07 (261207-multi-agent-remediation): 項目 8 (Windows の DACL) は既存のテスト (`internal/ownerdir` と `internal/routeproxy` の Windows 専用のテスト) が該当し、Windows 11 (back-win、非昇格) で成功しました。所有者を別の SID にするテスト 3 件は、非昇格では SKIP になるため、昇格した実行での確認を残課題 (261207-multi-agent-remediation-backlog.md の BL-130) へ転記します。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `internal/jobs`、`internal/proc`、`cmd/remote-hands`、`internal/server`、`internal/channel`、`internal/bridge`、`internal/policy`、`internal/ownerdir`、`internal/session`、`internal/sshpass` のテスト
- **放置した場合のリスク**: この領域の後戻りが、CI で検出されません。

### 推奨される対応策

- **恒久対応案**: 各課題の対策と同時に、テストを追加します。優先するのは、`parseFlags` の位置引数の拒否 (BL-007)、先頭の終了後に残るプロセスと孫プロセスに対する `StopAll` と終了 (BL-020)、許可外のホストへのリダイレクトと `proxy` 引数 (BL-005)、`exec_sudo` と `timeout_sec` (BL-021。CI には、パスワードなしの sudo があります) の 4 つです。続いて、`log_query` の grep の範囲 (BL-036)、2xx 以外の応答での `save_to` (BL-035)、チャネルと bridge の再現テスト、Windows の DACL の確認 (BL-009) を追加します。
- **参考情報**: `internal/jobs/jobs_test.go`、`internal/proc/exit_test.go:56`、`cmd/remote-hands/init_test.go`、`internal/server/features_test.go:239-359`、`internal/channel/channel_test.go`、`internal/bridge/bridge_test.go:130-283`、`internal/ownerdir/ownerdir_test.go:18-20`、`internal/session/session_test.go:209-211`、`internal/routeproxy/perm_windows_test.go`

## BL-068 code-server スキルの更新と削除の経路

### 概要と問題点

- **現状の事象**: code-server のスキルに、更新と、古い版の削除の経路がありません。導入先は `code-server-${CODE_SERVER_VERSION}` (`scripts/lib/common.sh:19`) で、`install.sh:45-70` は、新しい版を古い版の隣に導入します。削除するのは、`uninstall.sh:21` だけです。`SKILL.md:78-93` は、約 225[MiB] のアーカイブを、`<kit>/packages/` から削除しません (VS Code Remote - SSH のスキルは、`SKILL.md:80` で削除し、`place.sh --prune` もあります)。`start.sh:60-66` は、`/tmp/remote-hands-code-server-<uid>` を作ることがありますが、`uninstall.sh:24-31` は、それを削除しません。`SKILL.md:144-149` は、クライアント側の `~/.config/remote-hands-code-server/<target>/config.yaml` (パスワードを含みます) と `packages/` に触れません。`version.env` を上げた後、各接続先には、古い導入 (約 683[MiB])、`-remote-dns-v1` の複製、古いアーカイブが残り、`install` は、さらに 768[MiB] の空きを要求します。
- **本来あるべき姿**: 版の更新と、不要になったファイルの削除 (接続先とクライアントの両方) の手順が、スキルにあります。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): `install.sh --prune` (`install.ps1 -Prune`)、導入後のアーカイブの削除、`uninstall.sh --purge` の削除の範囲の拡大、`SKILL.md` の「版の更新の後」を追加しました (PR #137)。Windows PowerShell 5.1 で確認しました。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-code-server/` の `SKILL.md`、`scripts/linux/install.sh`、`uninstall.sh`、`start.sh`、`scripts/windows/` の対応するスクリプト、[code-server の導入](../../ja/code-server.md)
- **放置した場合のリスク**: 版を上げるたびに、接続先のディスクを 1[GiB] 近く使い続けます。パスワードを含む設定が、クライアントに残ります。

### 推奨される対応策

- **恒久対応案**: `SKILL.md` に「版の更新の後」の節と、`install --prune` (または、他の版の削除) を追加します。導入の後に、配布物のアーカイブを削除します。`--purge` と `SKILL.md` の削除の手順を、一時ディレクトリのソケットのフォルダーと、クライアント側の複製まで広げます。
- **参考情報**: `.agents/skills/remote-hands-code-server/scripts/lib/common.sh:19`、`scripts/linux/install.sh:45-70`、`uninstall.sh:21-31`、`start.sh:60-66`、`SKILL.md:78-93`、`:144-149`

## BL-069 connect スキルの削除と状態確認

### 概要と問題点

- **現状の事象**: `remote-hands-connect` のスキルに、削除と状態確認のスクリプトがありません。削除は文章での説明で (`SKILL.md:290-293`)、エージェントが、OS ごとに削除のコマンドを組み立てます。`remote.sh` の上で `rm`・`Remove-Item` を即興で組み立てるため、`.new` の残りと、名前解決アダプターを見落とします。`deploy.sh:37`、`:170` は、版を `bin/VERSION` から報告し、`:162` で grep する `--version` の出力からは報告しません。版ずれの検出がないこと (`SKILL.md:225` の、手元への複製の勧め) は、BL-054 に記載しています。
- **本来あるべき姿**: 削除と状態確認が、スクリプトで、漏れなく実行できます。`deploy` の結果は、接続先の実際の版を示します。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): connect スキルに `uninstall.sh` と `status.sh` を追加し、`deploy.sh` が接続先の `--version` を表示するようにしました (PR #143)。Podman の Oracle Linux 8 と 10 で確認しました。Windows の接続先は、使える経路がなく未検証です。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-connect/SKILL.md`、`scripts/deploy.sh`、`scripts/remote.sh`
- **放置した場合のリスク**: 接続先に、`.new` の残りやアダプターが残ります。版の食い違いに気付かないまま、利用を続けます。

### 推奨される対応策

- **恒久対応案**: `uninstall.sh ROUTE [PATH]` と、手元の bridge、`bin/VERSION`、接続先の `--version` の値を出力して違いを示す状態確認のモードを追加します。`deploy` の結果に、接続先の実際の `--version` を出力します。
- **参考情報**: `.agents/skills/remote-hands-connect/SKILL.md:225`、`:290-293`、`scripts/deploy.sh:37`、`:162`、`:170`

## BL-070 Windows クライアントの取得処理のプロキシ設定と再試行

### 概要と問題点

- **現状の事象**: Windows のクライアントの取得処理は、プロキシの設定元が異なる 2 つの HTTP の実装を使います。`.agents/skills/remote-hands-code-server/scripts/windows/download.ps1:78-81` は、Open VSX への問い合わせに `Invoke-RestMethod` を使い、`:89`、`:173` は、アーカイブ、ハッシュ、VSIX に `System32\curl.exe` を使います。`.agents/skills/remote-hands-vscode-remote-ssh/scripts/client/fetch.ps1:45`、`:50` は、`Invoke-RestMethod`・`Invoke-WebRequest` を、再試行なしで使います。`fetch.sh:43`、`:51` は、`--retry 3` を使います。`resolve_extensions.py:12-13` は、`HTTPS_PROXY` に従うとしています。プロキシを `HTTPS_PROXY` だけに設定した Windows のクライアントでは、PowerShell 5.1 のコマンドレットがそれを無視するため、すべての拡張機能が省かれ (BL-067 により、その状態が残ります)、`fetch.ps1` は失敗します。システムのプロキシだけを設定した環境では、`curl.exe` が、アーカイブを取得できません。
- **本来あるべき姿**: 1 つのスクリプトの中の取得は、同じプロキシの設定に従い、sh と PowerShell の実装が、同じ再試行を行います。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。2 つの実装を使っていることは、読解で確認しました。プロキシの動作は推定で、実行していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): `download.ps1` と `fetch.ps1` のすべての要求を `curl.exe` で行うようにし、プロキシの環境変数を `SKILL.md` に記載しました (PR #138)。Windows PowerShell 5.1 で取得を確認しました。プロキシのある環境は未検証です。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-code-server/scripts/windows/download.ps1`、`.agents/skills/remote-hands-vscode-remote-ssh/scripts/client/fetch.ps1`
- **放置した場合のリスク**: プロキシのある環境の Windows のクライアントで、取得の一部だけが失敗します。

### 推奨される対応策

- **恒久対応案**: 両方のスクリプトで、すべての要求に `curl.exe` を使い、`ConvertFrom-Json` で解析します。または、コマンドレットに、`HTTPS_PROXY` から `-Proxy` を渡します。どのプロキシの設定が使われるかを、文書に記載します。
- **参考情報**: `.agents/skills/remote-hands-code-server/scripts/windows/download.ps1:78-89`、`:173`、`.agents/skills/remote-hands-vscode-remote-ssh/scripts/client/fetch.ps1:45-50`、`fetch.sh:43`、`:51`

## BL-071 スキル間で重複したヘルパーのずれ

### 概要と問題点

- **現状の事象**: 同じ補助の処理が、3 つのスキルにあり、内容がずれています。`die` と `require_cmd` は、`remote-hands-code-server/scripts/lib/common.sh:31-41` (bash、`local` を使用) と、`remote-hands-vscode-remote-ssh/scripts/linux/common.sh:33-42` (POSIX) にあります。`sha256sum` と `shasum` の切り替えは、`deploy.sh:39-45`、code-server の `common.sh:43-49`、`fetch.sh:23-29` の 3 つの複製があります。`fetch.sh` の複製は `--quiet` を加えており、BusyBox の `sha256sum` は、これを拒否します。空き容量は、`deploy.sh:68-71` と `install.sh:56-60` が、`df -Pk | tail | tr | cut` と数値の確認を使い、VS Code の `common.sh:53-57` は、確認なしの `awk NR==2` を使います。glibc のローダーの表は、`deploy.sh:130-133` と code-server の `common.sh:71-76` にあり、VS Code Remote - SSH のスキルには、スクリプトでの glibc の確認が、まったくありません。安全でないディレクトリの確認 (`ls -ldn` の解析) は、`deploy.sh:54-57` と code-server の `start.sh:60-82` にあります。動作中のプロセスの検出は、code-server の `common.sh:98-108` が、余分なツールを避けるために `/proc` を走査し、VS Code の `common.sh:59-61` は、`procps` に依存します (BL-065)。POSIX の単一引用符のエスケープは、`remote.sh:31-33` と `probe.sh:27` にあります。拡張機能の解決と、semver の範囲の処理は、`resolve_extensions.py` と `download.ps1` に、2 回実装されています。
- **本来あるべき姿**: 共通の補助は、1 つの正本があり、各スキルの複製は、正本と一致します。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。BL-065 と BL-070 は、このずれの実例です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): スキル共通の POSIX sh の補助処理の正本を `scripts/skill-lib/posix.sh` に置き、各スキルの `scripts/lib/posix.sh` に複製し、複製の一致を `internal/skilllib` のテストで検査するようにしました (PR #130)。VS Code のプロセスの検出は `/proc` の走査になり、`pgrep` と `pkill` は不要になりました。BusyBox と macOS での実行は未検証です。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-connect/scripts/`、`.agents/skills/remote-hands-code-server/scripts/`、`.agents/skills/remote-hands-vscode-remote-ssh/scripts/`
- **放置した場合のリスク**: 1 つの複製の修正が、他の複製に届きません。BusyBox の接続先や、macOS のクライアントで、片方だけが失敗します。

### 推奨される対応策

- **恒久対応案**: 正本となる POSIX の補助のファイルを 1 つ決め、各スキルへ複製します (配布物は、単体で動く必要があります)。CI で、複製が一致することを確認します。VS Code のプロセスの検出を、`/proc` の走査へ移します。
- **参考情報**: `.agents/skills/remote-hands-connect/scripts/deploy.sh:39-45`、`:54-57`、`:68-71`、`:130-133`、`remote.sh:31-33`、`probe.sh:27`、`.agents/skills/remote-hands-code-server/scripts/lib/common.sh:31-49`、`:71-76`、`:98-108`、`.agents/skills/remote-hands-vscode-remote-ssh/scripts/linux/common.sh:33-61`、`scripts/client/fetch.sh:23-29`

## BL-072 重複した説明の段落の整理

### 概要と問題点

- **現状の事象**: 同じ説明の段落が、複数のスキルの `SKILL.md` に繰り返されています。「MCP なしでは、各ツールを `remote-hands call TOOL` で実行する」という段落は、code-server、VS Code Remote - SSH、coding-agents の `SKILL.md` の冒頭付近と、cli の `SKILL.md` にあります。プロキシの区別の段落 (SSH 経路のプロキシ、接続先のリレー プロキシ、インターネット プロキシの区別) は、connect、code-server、VS Code Remote - SSH、coding-agents の `SKILL.md` にあります。一方の文面を直したとき、他方に届かず、スキルの間で説明がずれます。
- **本来あるべき姿**: 共有する段落は 1 つのスキルに置き、ほかのスキルはそれを参照します。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー (BL-072 の小項目 4)。確認方法は読解です。
- **今回の見送り理由**: 261206-wsl-auto-remediation で、BL-072 の小項目 1、2、3、5、6 を対策し、小項目 4 は対象外としました (ユーザーの判断、Q-002)。正本を置くスキルの選定を要し、文面の書き換えが広い範囲に及び、機械的な受入条件を定めにくいためです。
- **継続作業での経緯と対処**: [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の BL-072 の小項目 4 から転記しました。小項目 1、2、3、5、6 は、261206-wsl-auto-remediation で対策済みです。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): MCP なしでの実行は backscratcher-cli、プロキシの区別は backscratcher-connect を正本とし、ほかのスキルは要約 1 文と正本のスキル名にしました (PR #128)。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-cli`、`remote-hands-code-server`、`remote-hands-vscode-remote-ssh`、`remote-hands-coding-agents`、`remote-hands-connect` の `SKILL.md`
- **放置した場合のリスク**: 説明の段落が、スキルの間でずれます。

### 推奨される対応策

- **恒久対応案**: 共有する段落ごとに、正本を置くスキル (「MCP なしでの実行」は `remote-hands-cli`、プロキシの区別は `remote-hands-connect` が候補) を決め、ほかのスキルは、要点 1 文と参照に置き換えます。スキルは単体で配布されるため、参照先が同梱されない場合の扱い (参照先が無くても読める要点を残すか) を、あらかじめ決めます。
- **参考情報**: `.agents/skills/remote-hands-code-server/SKILL.md` (10 行目、43 行目)、`.agents/skills/remote-hands-vscode-remote-ssh/SKILL.md` (9 行目、43 行目)、`.agents/skills/remote-hands-coding-agents/SKILL.md` (10 行目、16 行目)、`.agents/skills/remote-hands-cli/SKILL.md` (83 行目)、`.agents/skills/remote-hands-connect/SKILL.md` (100〜112 行目)。行番号は 261206-wsl-auto-remediation の時点です。

## BL-076 スキルのテスト不足

### 概要と問題点

- **現状の事象**: `.agents/skills/remote-hands-connect/tests/` にあるのは、`probe.test.sh` だけです。`deploy.sh`、`detect.sh`、`remote.sh` と、すべての `.ps1` を参照するテストはありません。`resolve_extensions.py` の `satisfies` (38〜65 行) と、`download.ps1` の `Test-EngineRange` (52〜76 行) のテストもありません。Windows (Node 24.12) で `node --test .agents/skills/remote-hands-code-server/tests/remote-dns.test.mjs` を実行すると、7 件中 7 件が、`scripts/linux/remote-dns/patch.mjs:29` の `TypeError: process.getuid is not a function` で失敗します。`language-packs.test.mjs` は、8 件中 8 件が成功します。`docs/ja/development.md:14` は、Windows を開発の OS として挙げ、`:284` は、プラットフォームの注記なしで、このコマンドを示しています。
- **本来あるべき姿**: 経路の解析と引用、配置の流れ、版の範囲の判定に、テストがあります。文書に載せたテストのコマンドは、挙げた開発の OS で成功するか、対象外であることを示します。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。node のテストは、実行で確認しました。その他は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): 版の範囲の判定の表のテスト (Python と PowerShell)、connect スキルの `target.sh` と `deploy.sh` の Windows・Linux の配置先のテスト、`remote.sh` の経路のテストを加え、CI で実行するようにしました。表のテストで、`download.ps1` が `x` と `*` を含む範囲を一致と判定しない不具合を見つけて直しました。`remote-dns.test.mjs` は win32 で理由を表示して省きます (PR #152)。Windows PowerShell 5.1、pwsh 7.7.0、Windows の `node --test` で確認しました。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/remote-hands-connect/tests/`、`.agents/skills/remote-hands-code-server/tests/`、`scripts/linux/remote-dns/patch.mjs`、`docs/ja/development.md`
- **放置した場合のリスク**: `remote.sh` の経路の解析と引用、`safe_dir`、候補の切り替え、`deploy.sh` の Windows 向けのアップロードのコマンドが、気付かれずに壊れます。

### 推奨される対応策

- **恒久対応案**: `probe.test.sh` と同じ形の、スタブを使う sh のテストを、`remote.sh` のコマンドの組み立てと、`deploy.sh` の流れに追加します。2 つの版の範囲の実装に、表を使うテストを追加します。`remote-dns.test.mjs` は、win32 で省きます。
- **参考情報**: `.agents/skills/remote-hands-connect/tests/probe.test.sh`、`.agents/skills/remote-hands-code-server/tests/remote-dns.test.mjs`、`language-packs.test.mjs`、`scripts/linux/remote-dns/patch.mjs:29`、`scripts/lib/resolve_extensions.py:38-65`、`scripts/windows/download.ps1:52-76`

## BL-078 Go ツールチェーンの固定と依存更新の仕組み

### 概要と問題点

- **現状の事象**: `go.mod:3` は `go 1.26.0` で、`toolchain` の行がありません。`ci.yml:23-25` と `release.yml:42-44` は、`go-version-file: go.mod` を使います。`.github/` にあるのは 3 つのワークフローだけで、dependabot や renovate の設定はありません。`govulncheck` のステップもありません。この開発機のツールチェーンは、go1.27.4 です。タグ付きのバイナリ (HTTP プロキシ、CONNECT、TLS を運ぶ経路を含みます) は、誰かが `go.mod` を手で編集するまで、1.26 の最初の標準ライブラリで出荷され、後のパッチ リリースを含みません。`golang.org/x/net` や go-sdk に脆弱性が見つかっても、知らせるものがありません。直接の依存の 5 つには、新しい版があります (「基準時点の状態」を参照)。
- **本来あるべき姿**: リリースは、サポートされている最新のパッチの Go でビルドされます。依存と、アクションの更新、既知の脆弱性は、自動で検出されます。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。`setup-go` が `1.26.0` を厳密に解決することは、文書化された動作に基づく判断で、実行していません。依存の新しい版は、`go list -m -u` で確認しました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): `go.mod` に `toolchain go1.27.4` を加え、CI で govulncheck を実行し (`make check-vulncheck`)、dependabot (Go のモジュールとアクション、毎週) を設定しました。`golang.org/x/net` を v0.62.0 に上げました (PR #142)。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `go.mod`、`.github/workflows/ci.yml`、`release.yml`、`.github/` の設定
- **放置した場合のリスク**: 標準ライブラリや依存の、修正済みの脆弱性を含むバイナリを、配布し続けます。

### 推奨される対応策

- **恒久対応案**: `toolchain` の行を追加するか、`check-latest` 付きの明示した `go-version` を使います。gomod と github-actions の dependabot を追加し、CI で `govulncheck` を実行します。
- **参考情報**: `go.mod:3`、`.github/workflows/ci.yml:23-25`、`.github/workflows/release.yml:42-44`

## BL-079 リリース物の検証手段と権限

### 概要と問題点

- **現状の事象**: リリースのアーカイブに、チェックサム、来歴、署名がありません。`release.yml:13-14` は、`types: [published, edited]` で起動し、`:65` は、`gh release upload ... --clobber` で上書きします。Release のノートを編集すると、両方のアーカイブが、異なるバイト列 (tar・zip のタイムスタンプ) に置き換わります。閉鎖環境の利用者は、ダウンロードを検証できません。`release.yml:19-20` は、ワークフローの単位で `contents: write` を与えており、`:45-53` の `go test` と `make release` のステップにも及びます。リポジトリのテストのコードが、Release を書き換えられるトークンを持つジョブで動きます。アクションの参照は、タグです (`actions/checkout@v7` など)。`README.md` に、チェックサムへの言及はありません。`docs/ja/development.md:235` は、既に、コード署名を検討するよう述べています。
- **本来あるべき姿**: 利用者が、ダウンロードしたアーカイブを検証できます。ビルドとテストは、書き込みの権限のないジョブで動きます。公開済みのアーカイブは、意図せず置き換わりません。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。確認方法は読解です。`release.yml` は再読済みです。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): `release.yml` を、読み取りだけのビルドのジョブと、来歴の証明と `SHA256SUMS` を作るアップロードのジョブに分け、`edited` での起動をやめ、アクションをコミットの SHA で固定しました (PR #136)。実際のリリースでの動作は未検証で、残課題 (261207-multi-agent-remediation-backlog.md の BL-132) へ転記します。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/release.yml`、`Makefile` の `release`、`README.md`、`docs/ja/development.md` のリリースの節
- **放置した場合のリスク**: 接続先でコマンドを実行できるバイナリを、検証の手段なしで配布します。Release の編集のたびに、同じタグのアーカイブの内容が変わります。

### 推奨される対応策

- **恒久対応案**: `SHA256SUMS` のアセットと、`actions/attest-build-provenance` を公開します。読み取り専用のジョブでビルドし、`contents: write` を持つ別のジョブでアップロードします。`edited` を外すか、アセットがある場合は、再ビルドを省きます。アクションは、コミットの SHA で固定します。
- **参考情報**: `.github/workflows/release.yml:12-24`、`:39-65`、`docs/ja/development.md:183-205`、`:235`

## BL-080 Makefile の前提と .gitignore

### 概要と問題点

- **現状の事象**: `Makefile` は、POSIX のシェルを前提にしています。`:3` (`CGO_ENABLED=0 go build` の環境変数の前置)、`:37-39`、`:42-43`、`:68-75`、`:86` (`mkdir -p`、`cp`、`rm -rf`、`tar`、`zip`)、`:1` (`2>/dev/null`) です。`docs/ja/development.md:10-14` が、Linux、macOS、Windows に対して挙げるのは、Go と GNU make だけです。PATH に `sh.exe` がない Windows の GNU make は、cmd.exe に切り替わり、`make build` が、環境変数の前置で失敗します。`Makefile:77-78` の `test` は、`go test ./...` で、`-race` も、スキルのテストもありません。CI が実行すべきものを、開発者が 1 つのコマンドで実行できません。`.gitignore:22-23` は `/prompts/` を無視しますが、このディレクトリは存在せず、履歴にもありません (記録は `docs/prompts/` にあります)。`.claude/` は、ローカルの除外だけで無視されています。
- **本来あるべき姿**: 開発環境の要件が、実際の前提と一致します。CI と同じ検査を、1 つのコマンドで実行できます。`.gitignore` に、使われていない項目がありません。

### 経緯と見送り理由

- **摘出契機**: スキルのレビュー。`Makefile` の内容と文書は、読解で確認しました。cmd.exe での失敗は、`make` の実行を控えたため、実行していません。`.gitignore` の `/prompts/` は、再確認しました。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): CI の Linux のジョブの検査を Makefile のターゲットで定義し、`make check` で同じ検査を手元で実行できるようにしました。`.gitignore` と開発ガイド (Windows での `sh` の要件) も更新しました (PR #131)。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `Makefile`、`.gitignore`、`docs/ja/development.md`・`docs/en/development.md` の開発環境の節
- **放置した場合のリスク**: Windows の開発者が、文書どおりの環境で、ビルドできません。

### 推奨される対応策

- **恒久対応案**: 開発ガイドに、`sh` の要件 (Git for Windows または MSYS2) を記載するか、`CGO_ENABLED`・`GOOS`・`GOARCH` を、make の変数として export します。`make check` (`gofmt -l`、`vet`、`test -race`、node と sh のスキルのテスト) を追加します。`/prompts/` を削除し、`.claude/` を追加します。
- **参考情報**: `Makefile:1-3`、`:37-43`、`:68-78`、`:86`、`.gitignore:22-23`、`docs/ja/development.md:10-14`

## BL-089 文書規約に合わない記述

### 概要と問題点

- **現状の事象**: `AGENTS.md` の「Documentation policy」に合わない記述があります。1 つ目は、検証済・未検証以外の状態の語です。`docs/ja/vscode-remote-ssh.md:247` の「一部検証済」、`:251`、`:253`、`:256` の「検証済 (制限)」、`:260` の「検証済 (WSL)」(英語版は「Partly verified」、「Verified (limitation)」)、`docs/ja/operations.md:136` の「検証していません」、`docs/ja/coding-agents.md:212` の「確認していません」です。2 つ目は、置き換えられた動作の記述です。`docs/ja/code-server.md:253` の「(旧既定の拡張機能 20 件を含む測定)」と、`:257` の「旧既定の 20 件 (144 MB) でも 3〜4 秒」です (英語版は `:253`、`:257`)。Windows の `install` の時間は、古い測定値ということになります。3 つ目は、検証済みの範囲の文面にある、時系列や、誰が何をしたかの記述です。`docs/ja/vscode-remote-ssh.md:258` の「そのあと、エージェントが SKILL.md の手順に従って…」、`docs/ja/remote-dns.md:291` の「(tester を Administrators から外した状態)」、`:177` の「(検証では … を観測)」、`docs/ja/coding-agents.md:155`、`:193`、`:212`、`docs/ja/user-guide.md:552` の「2 つの場合の結果は同じでした」、`docs/ja/cli-without-mcp.md:245` の「利用者が操作」です。4 つ目は、利用者向けの文書の中の、保守の手順や、将来の作業の記述です。`docs/ja/coding-agents.md:245-247` の「### 検証の記録」(本文で、`docs/prompts/past/` の名前を挙げています。リンクではありません)、`:92` の「検証対象の確定時に追記します」、`:8` の「まだ含まれていません」、`:185` の「確定していません」、`docs/ja/remote-dns.md:307-312` (開発者向けのテストのコマンド) です。
- **本来あるべき姿**: 文書は、現在の最終仕様として、ユース ケース、手順、検証済みの範囲 (検証済・未検証)、制限だけを記載します。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。1 つ目と 2 つ目は読解で確認しました。3 つ目は、規約の境界の判断を含み、推定です。4 つ目は、文面は読解で確認し、規約に合わないかどうかは推定です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): 検証の状態の語を「検証済」「未検証」の 2 値にし、旧既定の測定値と経緯の記述を削除しました (PR #133)。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/` と `docs/en/` の `vscode-remote-ssh.md`、`operations.md`、`coding-agents.md`、`code-server.md`、`remote-dns.md`、`user-guide.md`、`cli-without-mcp.md`
- **放置した場合のリスク**: 状態の語がばらつき、未検証の項目を機械的に集められません。古い測定値が、現在の仕様として読まれます。

### 推奨される対応策

- **恒久対応案**: 状態を、検証済・未検証の 2 値にし、条件は、内容の列に書きます。古い測定値は、現在の既定で測り直すか、削除します。経緯の記述は、検証の方法と環境の記述に書き換え、経緯そのものは、`docs/prompts/` に残します。
- **参考情報**: 「現状の事象」に挙げた各行、`AGENTS.md` の「Documentation policy」

## BL-090 検証済みの範囲と制限の節

### 概要と問題点

- **現状の事象**: 検証済みの範囲の節がない文書があります。`docs/ja/port-forward.md` には、検証に関する記述が、まったくありません (「検証」という語が 0 件)。`docs/ja/reference.md` には、制限事項 (`:1849`) はありますが、検証済みの範囲がありません。`docs/ja/operations.md` には、どちらもありません。検証の記述が、節ではなく本文の中にある文書は、`docs/ja/user-guide.md:212`、`:552`、`:623-630`、`docs/ja/client-proxy.md:51`、`:79`、`docs/ja/code-server.md:37-41`、`:104`、`:159-169`、`:191` です。制限の節がない文書は、`code-server`、`coding-agents`、`container`、`port-forward`、`client-proxy`、`operations`、`user-guide` です。また、検証済みの範囲の表に、共通のひな形がありません。少なくとも 7 つの配置と、3 つの見出しの名前があります。`docs/ja/cli-without-mcp.md:239` (項目 | 方法・環境 | 状態)、`docs/ja/session-env.md:144` (対象 | 状態 | 方法と環境)、`docs/ja/vscode-remote-ssh.md:239` (項目 | 状態 | 内容)、`docs/ja/remote-dns.md:258` (状態の列なし) と `:279`、`docs/ja/coding-agents.md:195`、`docs/ja/container.md:19` (「対象と検証状況」)、`docs/ja/code-server.md:37` (「対象環境」) です。OS、アーキテクチャー、機能をまとめた一覧表はありません。arm64 は 6 つの文書で、Windows Server は 3 つの文書で、macOS のクライアントは 4 つの文書で、未検証です。
- **本来あるべき姿**: 機能ごとの文書が、同じ形の、検証済みの範囲と制限の節を持ちます。全体の検証の状況を、1 か所で把握できます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。節と配置は、読解で確認しました。`port-forward.md` に「検証」がないことは、再確認しました。共通のひな形と一覧表は、提案です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。ポート転送は、検証の実施も必要です。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): 各文書に「検証済みの範囲」と「制限」の節を設け、本文に散らばっていた検証の記述を表へ移しました (PR #141)。ポート転送は、WSL から Podman のコンテナーへの経路と、Windows での直接の実行で実測しました。SSH で別の Windows の接続先へつなぐ経路は未検証で、残課題 (261207-multi-agent-remediation-backlog.md の BL-134) へ転記します。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/` と `docs/en/` の全文書、`AGENTS.md` の「Documentation policy」(ひな形を定める場合)
- **放置した場合のリスク**: ポート転送が、どの環境で確かめられたのかを、利用者が判断できません。未検証の項目が、文書に散らばり、把握できません (BL-096)。

### 推奨される対応策

- **恒久対応案**: 検証済みの範囲の表のひな形 (対象、状態、方法と環境) を 1 つ決め、各文書に、検証済みの範囲と制限の節を設けます。`port-forward.md` には、自動テストと実機での検証の範囲を記載します。OS × アーキテクチャー × 機能の一覧表を、`docs/README.md` か、利用ガイドに置くことを検討します。
- **参考情報**: 「現状の事象」に挙げた各行

## BL-091 リファレンスの構成と体裁

### 概要と問題点

- **現状の事象**: 次の構成と体裁の問題があります。1 つ目は、リファレンスの節の構造の誤りです。`exec_run` の出力の表、注記、例 (`docs/ja/reference.md:552-584`) が、「### セッション環境」(`:521`) の下にあり、`exec_run` の引数 (`:501-519`) から切り離されています (英語版も同じです)。同じ注釈の見出しを持つ行が、2 つあります (`:322-323`)。2 つ目は、リファレンス (1859 行) が、複数の読者を対象にしていることです。運用者 (起動とポリシー `:36-232`、操作ログ `:1796-1847`)、MCP のクライアントの開発者 (`:234-328`)、ツールの入出力 (`:413-1544`)、クライアント側のサブコマンド (`:1546-1689`)、実装の内部 (`:1691-1794`。PowerShell のローダー、`__capture-env` の補助、Job Object) です。3 つ目は、`docs/ja/session-env.md` と `docs/en/session-env.md` に、他の 13 文書にある「この文書が正本です」の NOTE の見出しがなく、表に `Table:` のキャプションがないことです (`:44`、`:77`、`:102`、`:144`)。4 つ目は、ひな形があれば解消する、散らばった体裁の違いです。`Figure:` のキャプションが `session-env.md` にだけあること、`:` で終わる擬似的な見出し (`docs/ja/remote-dns.md:301`、`:307`、`docs/ja/user-guide.md:174`、`:186`、`:196`)、2 つの SKILL.md の番号付きの見出しです。
- **本来あるべき姿**: リファレンスの節が、内容と一致します。文書の体裁が、そろいます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。構造と体裁は、読解で確認しました。分割の候補 (ツールのリファレンス、サブコマンドのリファレンス、内部の実装を開発ガイドへ) は、提案です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): リファレンスを reference.md (運用者向け)、tools.md (ツール)、client.md (クライアント側のコマンド) に分け、プロセスの起動と終了を開発ガイドへ移しました (PR #125)。`SKILL.md` 2 件の番号付きの見出しと session-env の図の `Figure:` の見出しは、残課題 (261207-multi-agent-remediation-backlog.md) へ転記します。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/reference.md`、`docs/ja/session-env.md`、`docs/ja/remote-dns.md`、`docs/ja/user-guide.md` と、それぞれの英語版、番号付きの見出しを持つ SKILL.md
- **放置した場合のリスク**: `exec_run` の出力の説明が、見つけにくくなります。リファレンスの保守の負担が増え続けます。

### 推奨される対応策

- **恒久対応案**: `exec_run` の出力を、`exec_run` の節へ戻します。`session-env.md` に、NOTE と `Table:` のキャプションを加えます。擬似的な見出しを、通常の見出しか本文に直します。リファレンスの分割は、リンクの変更を伴うため、別途、方針を決めます。
- **参考情報**: `docs/ja/reference.md:322-323`、`:501-584`、`docs/ja/session-env.md:44`、`:77`、`:102`、`:144`、`docs/ja/remote-dns.md:301`、`:307`、`docs/ja/user-guide.md:174`、`:186`、`:196`

## BL-093 改名に伴う更新手順と旧名の略称

### 概要と問題点

- **現状の事象**: `host-shell` から `remote-hands` への改名について、更新の手順がありません。コミット `75b5143` (2026-12-02) は、「No compatibility with the old names is kept」としています。改名より前のタグが 13 個あり (`v20261030.0.0` から `v20261129.0.0`)、改名を含むタグは、`v20261202.0.0` だけです。現在のツリーは、旧名に触れないため、以前のリリースを導入した利用者は、案内を得られません。コミットが変えたものは、環境変数 (`HOST_SHELL_*` から `REMOTE_HANDS_*`)、操作ログ・セッション・SSH パスワードの保存先のディレクトリ、配置のパスと、code-server・VS Code のスキルの導入先のディレクトリ、MCP のサーバー名と、ヘルプのリソースの URI、名前解決アダプターのファイル名と、リリースのアーカイブ名、チャネルのメソッドの接頭辞 (`version` は 1 のまま。`internal/channel/protocol.go:11-16`) です。`docs/ja/operations.md:247-253` の「更新」は、バイナリの置き換えだけを扱います。また、旧名の略称が残っています。`host-shell`・`hostshell`・`host_shell`・`HOST_SHELL` の検索は、`docs/prompts` の外では 0 件ですが、次の略称があります。例のユーザー名 `hsagent` (`docs/ja/operations.md:71`、`:114`、`:118`、`:125`、`:132`、`:140`、`:147`、`:164`、`:165`、`:180`、`:181`、`:184`。英語版も同じ)、文書化された環境変数 `HSVR_SSHD_PORT` (`docs/ja/vscode-remote-ssh.md:128`) と、スキルのスクリプトの全体にある `HSVR_*`・`HSCS_*` の変数、利用者の初期化のシェルに入るシェル変数 `hs_status` (`internal/proc/capture.go:21`)、CI のユーザー `hstest` (`.github/workflows/ci.yml:55-60`)、Mermaid のノードの ID の `HS`・`hs` (`README.md:54`、`:255`、`docs/ja/ssh-proxy.md:29`、`docs/ja/user-guide.md:39`、`:72`、`:562`) です。改名の作業 (コミット `66417d1`、`75b5143`) には、`docs/prompts` に記録がなく、これらの残りを受けるバックログもありません。
- **本来あるべき姿**: 以前の版の利用者が、改名後の版へ移るために必要な変更 (再登録、環境変数、保存先の移動、古い配置物の削除) を、文書で確認できます。略称は、新しい名前に合わせるか、残す理由が明確です。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。コミットとタグは、読解で確認し、タグと改名のコミットの関係は、`git tag --contains` で再確認しました。以前のタグに対応する Release が公開されているかどうかは、確認していません。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。略称の変更は、環境変数名の互換性に関わります。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): スキルの環境変数の略称を `BSCS_*`、`BSVR_*` に、PowerShell の補助関数を `*-Bscs*` に、`hs_status` を `__backscratcher_status` に、CI の利用者を `bstest` に、Mermaid のノード ID を `BS`・`bs` に変えました。運用ガイドの「更新」に、2 回の改名をまたぐ更新の対応表と手順を加えました。表の値は、各タグのツリーで確かめました (PR #154)。例のユーザー名 `hsagent` は最終仕様の範囲外として変えず、残課題 (261207-multi-agent-remediation-backlog.md の BL-135) へ転記します。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `docs/ja/operations.md`・`docs/en/operations.md` の「更新」、`docs/ja/vscode-remote-ssh.md`、スキルのスクリプトの `HSVR_*`・`HSCS_*`、`internal/proc/capture.go`、`.github/workflows/ci.yml`、README と文書の Mermaid の図
- **放置した場合のリスク**: 以前の版から更新した利用者の環境で、古い環境変数が無視され、保存済みのパスワードやセッションが見つからず、古い配置物が残ります。チャネルのメソッドの接頭辞が変わったため、片側だけの更新では、接続できません。

### 推奨される対応策

- **恒久対応案**: 運用ガイドの「更新」に、改名をまたぐ更新の手順 (両端の同時の更新、MCP の再登録、環境変数の読み替え、保存先の移動または再登録、古い配置物の削除) を記載します。略称は、新しい名前に合わせるか、変えない場合は、その判断を記録します。`hs_status` のように、利用者のシェルに入る名前は、衝突しにくい名前にします。
- **参考情報**: コミット `66417d1`、`75b5143`、`internal/channel/protocol.go:11-16`、`docs/ja/operations.md:71-184`、`:247-253`、`docs/ja/vscode-remote-ssh.md:128`、`internal/proc/capture.go:21`、`.github/workflows/ci.yml:55-60`

## BL-094 リポジトリ単位の文書

### 概要と問題点

- **現状の事象**: リポジトリの単位の文書が、不足しています。変更履歴 (CHANGELOG) や、リリース ノートがありません。`SECURITY.md` (脆弱性の報告の手順) がありません。遠隔でのコマンドの実行を提供するツールとしては、必要性が高い文書です。`CONTRIBUTING` がありません (`AGENTS.md` と開発ガイドが、一部を補っています)。`README.md` は、ライセンスを述べていません (`LICENSE` は MIT です)。ルートのファイルは、`.gitignore`、`AGENTS.md`、`LICENSE`、`Makefile`、`README.md`、`go.mod`、`go.sum` だけです。
- **本来あるべき姿**: 利用者が、版ごとの変更と、脆弱性の報告先、ライセンスを、リポジトリの入口で確認できます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): `SECURITY.md` を追加し、README に変更履歴 (GitHub の Release のノート) とライセンスの節を加え、リポジトリの非公開の脆弱性報告を有効にしました (PR #132)。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: リポジトリのルート、`README.md`
- **放置した場合のリスク**: 脆弱性を見つけた人が、非公開で報告する方法を知ることができません。互換性のない変更 (BL-093) を、利用者が、リリースから読み取れません。

### 推奨される対応策

- **恒久対応案**: `SECURITY.md` (報告先と、対応する版の範囲) を追加します。変更履歴を、Release のノートか、`CHANGELOG.md` で管理し、互換性のない変更を明記します。README に、ライセンスの節を加えます。
- **参考情報**: リポジトリのルートのファイルの一覧、`LICENSE`

## BL-095 複数箇所で管理している記述

### 概要と問題点

- **現状の事象**: 同じ内容が、複数の場所で、並行して管理されています (現時点では一致していますが、ずれる可能性があります)。1 つ目は、オプションの表です。接続先のオプションは、`docs/ja/reference.md:61-93`、`port-forward.md:76-80`、`session-env.md:77-81`、`operations.md:85-92`、`.agents/skills/remote-hands-connect/SKILL.md:69-77` にあります。bridge のオプションは、`reference.md:1578-1589`、`port-forward.md:55-61`、`client-proxy.md:19-24` にあります。さらに、`cmd/remote-hands/main.go:135-167` と `internal/bridge/bridge.go:74-99` の、フラグのヘルプの文字列があります。2 つ目は、登録のコマンドと表の、文書と SKILL.md の間での重複です。`claude mcp add` は、`remote-hands-connect/SKILL.md` に 9 回、`README.md` に 4 回、`container.md` に 5 回、`user-guide.md` に 3 回、`ssh-password.md` と `ssh-proxy.md` に各 2 回 (言語ごと) 現れます。コンテナーの経路の表と、4 行の登録のコマンドは、`docs/ja/container.md:35-39`、`:66-69` と、`SKILL.md:267-271`、`:284-287` で同じです。既定の配置の表は、`docs/ja/user-guide.md:150-153` と `SKILL.md:85-88` で同じです。3 つのプロキシの表は、`docs/ja/ssh-proxy.md` と `SKILL.md:104-108` で同じです。3 つ目は、3 か所以上で述べられている事実です。セッションのディレクトリ (`reference.md:1685`、`cli-without-mcp.md:212-216`、`remote-hands-cli/SKILL.md:139`)、`call` の終了コード (`reference.md:1682`、`cli-without-mcp.md:117-123`、`remote-hands-cli/SKILL.md:78`、`internal/cli/cli.go:24-30`)、操作ログのパス (`reference.md:1802-1805`、`operations.md:211-214`)、対応する OS (`reference.md:1858`、`development.md:226-230`、`user-guide.md:116-118`)、Copilot の許可ホスト (`coding-agents.md:116`、`vscode-remote-ssh.md:143`)、「sshd の no-port-forwarding では制限されない」という注意 (`README.md:203`、`:404`、`operations.md:112`、`client-proxy.md:8`、`port-forward.md:165`) です。4 つ目は、一覧の重複です。文書の索引は、4 回あります (`README.md:179-195`、`:380-396`、`docs/README.md:9-25`、`:35-51`)。ツールの一覧は、`README.md:106-121`、`:307-322`、`reference.md:415-460`、`help/overview.md:13-40` にあり、派生の一覧が、`reference.md:126-132`、`:321-324`、`operations.md:191-196`、`user-guide.md:321-337` にあります。「ツールの追加」の確認の一覧 (`docs/ja/development.md:130-138`) が挙げるのは、リファレンスとヘルプだけです。`operations.md:191-196` は、既に、`reference.md:324` が破壊的とする `env_init` を、省いています。
- **本来あるべき姿**: 同じ内容は、1 か所を正本とし、他は、そこを参照するか、一致を検査されます。

### 経緯と見送り理由

- **摘出契機**: 文書のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): コードのツールとオプションの一覧と、`tools.md`、`reference.md`、`client.md` の一覧の一致をテストで検査し (`cmd/backscratcher/docsync_test.go`)、ほかの文書は必要な行だけを残してリファレンスへリンクしました (PR #134、#139)。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `README.md`、`docs/README.md`、`docs/ja/` と `docs/en/` の各文書、`.agents/skills/` の各 `SKILL.md`、`internal/tools/help/overview.md`
- **放置した場合のリスク**: オプションやツールを追加するたびに、更新の漏れが生じます (BL-084 と、`operations.md` の `env_init` は、その実例です)。

### 推奨される対応策

- **恒久対応案**: オプションとツールの一覧は、リファレンスを正本にし、他の文書は、必要な行だけを載せて、リファレンスへリンクします。「ツールの追加」の確認の一覧に、README、`help/overview.md`、`operations.md`、`user-guide.md` を加えます。ツールの一覧と、オプションの一覧について、コードと文書の一致を確認するテストを検討します。
- **参考情報**: 「現状の事象」に挙げ## BL-096 未検証の項目の受け皿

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

### 影響範囲とリスク

- **影響対象**: `internal/sshpass`、OpenSSH 8.4 のクライアントの利用者
- **放置した場合のリスク**: 8.4 に固有の動作 (`SSH_ASKPASS_REQUIRE` の解釈と、`DISPLAY` の設定の併用) による不具合を見逃します。

### 推奨される対応策

- **恒久対応案**: Debian 11 のコンテナーなどで、偽装した問い合わせ (`alice@hop1's password:`) を送る試験用のサーバーに対して確認します。

ます。

## BL-106 時間に依存するテストが CI の負荷で不安定になるおそれがある

### 概要と問題点

- **現状の事象**: 経過時間の上限を確かめるテスト (`internal/server/features_test.go` の 2500[ms]、`internal/server/session_env_test.go` の 1500[ms])、固定の待機を前提にするテスト (`internal/server/session_env_test.go` の待機、`internal/forward/forward_test.go` の 300[ms])、短い期限のテスト (`internal/server/session_env_startup_test.go`、`internal/routeproxy/routeproxy_test.go` の 300[ms] など) があります。BL-105 で対策した 2 つのテストと同じく、CI の負荷によっては失敗する可能性があります。この案件の CI (十数回の実行) では、これらの失敗は観測していません。
- **本来あるべき姿**: テストは、CI の速さに依存せず、条件の成立を待って確かめます。失敗した場合は、原因が分かるメッセージを示します。

### 経緯と見送り理由

- **摘出契機**: BL-105 の調査 (読解)。確認方法は読解です。
- **今回の見送り理由**: 失敗を観測していないため、直したかどうかを確かめる手段がありません (検討用 Markdown の Q-030、LADR-014)。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): 時間に依存するテストを、ゲートのファイルと状態の待機に置き換え、失敗のメッセージに条件と経過時間を出すようにしました (PR #151)。負荷をかけた WSL の `go test -race -count=3` で成功しました。修正前も失敗は再現しなかったため、予防の修正です。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: 上記のテスト ファイル。CI のすべてのジョブ
- **放置した場合のリスク**: CI が負荷によって失敗し、PR の再実行が必要になります。不安定な失敗が続くと、本物の失敗を見落とすおそれがあります。

### 推奨される対応策

- **恒久対応案**: 失敗を観測した時点で、そのテストを、経過時間の上限ではなく条件の成立を待つ形 (`testutil.WaitFor` など) に直します。固定の待機は、状態の確認に置き換えます。
- **参考情報**: `internal/server/features_test.go:424`、`internal/server/session_env_test.go:226`、`:311`、`internal/server/session_env_startup_test.go:245`、`internal/forward/forward_test.go:240`、`internal/routeproxy/routeproxy_test.go:234` (BL-105 の調査時点の行番号)

## BL-108 TestNegotiationRules が CI で間欠的に失敗する

### 概要と問題点

- **現状の事象**: PR #62 (BL-067。Go のコードの変更なし) の CI の ubuntu-latest で、`internal/channel` の `TestNegotiationRules` が `client channel negotiation: target closed or did not answer ... (io: read/write on closed pipe)` で失敗しました (`channel_test.go:95`)。失敗したジョブの再実行で成功しました。前案件の BL-105 で、このテストの期限と、取り決めの失敗時のエラーの原因を直しましたが、閉じたパイプでの失敗は残っています。
- **本来あるべき姿**: テストが CI の負荷に関わらず安定して成功します。

### 経緯と見送り理由

- **摘出契機**: この案件の CI (PR #62、run 47243954477) で観測。
- **今回の見送り理由**: この案件の範囲外で、1 回の観測のため原因を特定していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。

### 影響範囲とリスク

- **影響対象**: `internal/channel/channel_test.go` の `TestNegotiationRules`、CI
- **放置した場合のリスク**: 無関係な PR の CI が失敗し、再実行が要ります。

### 推奨される対応策

- **恒久対応案**: 失敗したケース (どの規則の組み合わせか) をログで特定し、相手が閉じる前に取り決めの応答を読み終える順序になっているかを確かめます。BL-106 (時間に依存するほかのテスト) とまとめて扱えます。
- **参考情報**: `internal/channel/channel_test.go:95`、前案件の BL-105、BL-## BL-111 MCP とデータの公平な送信を実際の遅い SSH 経路で未検証

### 概要と問題点

- **現状の事象**: BL-026 (PR #83) の、送ったバイト数による公平な送信と、進まない書き込みの監視は、速度を抑えたパイプの試験 (`internal/channel/fair_test.go`) で確かめました。実際の遅い SSH 経路での、`transfer_push` とポート転送の共存と、30[s] を超える 1 つのメッセージの書き込みは確かめていません。race detector の下では、データの次のフレームを待つ時間 (1[ms]) に間に合わないことが多く、データの割合は約 8% に下がりました (試験の下限は 1/20)。
- **本来あるべき姿**: 実際の遅い経路で、転送中もポート転送と MCP の応答が止まらないことが確かめられています。

### 経緯と見送り理由

- **摘出契機**: 261204-remediation-phase4 の BL-026 の作業。
- **今回の見送り理由**: 帯域を絞った SSH の実機の環境がないため。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): 接続先が `ready` を返した直後に閉じた場合に、取り決めの失敗と扱っていた競合を直し、この状況を確実に再現するテストを加えました (PR #149)。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `internal/channel/channel.go` の書き込み側、`internal/channel/meter.go`、`internal/bridge/bridge.go` の `process`
- **放置した場合のリスク**: CPU の負荷が高い環境では、データの割合が公平な値より下がる場合があります。

### 推奨される対応策

- **恒久対応案**: 帯域を絞った経路 (例: `tc` で制限した SSH) で、大きな `transfer_push` の最中のポート転送の速度と MCP の応答時間を測ります。データの割合が下がる場合は、ストリームが次のフレームを書き込みの完了を待たずに積める形 (送信の先読み) を検討します。
- **参考情報**: PR #83、`internal/channel/fair_test.go`

go`

## BL-112 remotedns のテストが手元の Windows で待ち受けに失敗することがある

### 概要と問題点

- **現状の事象**: 手元の Windows 11 で `go test ./...` を実行した際に、`internal/remotedns` の `TestStubUDPAnswers` と `TestStubTCPAndClose` が `listen tcp 127.0.0.1:<port>: bind: An attempt was made to access a socket in a way forbidden by its access permissions.` で失敗しました。再実行では成功しました。Windows の予約ポートの範囲 (除外ポートの範囲) に当たった可能性があります (推定)。
- **本来あるべき姿**: テストが環境に関わらず安定して成功します。

### 経緯と見送り理由

- **摘出契機**: 261204-remediation-phase4 の BL-026 の作業中の手元の実行 (Windows 11 Pro for Workstations、ビルド 26300)。
- **今回の見送り理由**: この案件の範囲外で、1 回の観測のため原因を特定していません。CI では観測していません。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): ポート 0 のときは UDP と TCP がそれぞれ OS の割り当てたポートを使うようにしました (PR #129)。Windows (back-win) で `go test -count=20 ./internal/remotedns` が成功しました。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `internal/remotedns/stub_test.go`
- **放置した場合のリスク**: 手元の確認で、無関係な失敗が出ることがあります。

### 推奨される対応策

- **恒久対応案**: テストが選ぶポートの決め方 (空きポートを調べてから待ち受け直す手順など) を確かめ、ポート 0 で直接待ち受ける形にします。
- **参考情報**: `internal/remotedns/stub_test.go:101`、`internal/remotedns/stub_test.go:1## BL-113 ポート転送の宛先の拒否の規則がない

### 概要と問題点

- **現状の事象**: bridge の HTTP プロキシには、許可の規則 (`--proxy-allow-host`) と拒否の規則 (`--proxy-deny-host`) があります。ポート転送には、許可の規則 (BL-059 の後の名前で `--forward-local-allow-host`、`--forward-remote-allow-host`) だけがあります (`internal/bridge/bridge.go`)。
- **本来あるべき姿**: 未定 (整理の段階で詳細化します)。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-059 の調査 (Q-021 の作成時)。確認方法は読解です。
- **今回の見送り理由**: 機能の追加で、この案件の範囲 (構成の整理) の外のため。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

## BL-114 出力の truncated の意味がツールによって違う

### 概要と問題点

- **現状の事象**: `fs_read` の `truncated` は、要求した長さがサーバーの上限で削られたこと、または変換後の大きさが上限に達したことを示します (`internal/tools/files.go:441-446`、`:466`)。`net_exchange` の `truncated` は、受信が要求の `max_bytes` に達したことを示します (`internal/tools/net_exchange.go:115`)。`search_grep`、`proc_list`、`svc_list` などは、件数の上限で一覧を切ったことを示します。
- **本来あるべき姿**: 未定 (整理の段階で詳細化します)。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-060 の調査 (上限の手書きの確認時)。確認方法は読解です。
- **今回の見送り理由**: 対策元の BL-060 の記載の外で、出力の意味の変更になるため。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

です。

## BL-118 TestWindowUpdatesAreCoalesced が race の下で間欠的に失敗する

### 概要と問題点

- **現状の事象**: `internal/channel/control_test.go` の `TestWindowUpdatesAreCoalesced` が、ubuntu の `go test -race ./...` で失敗しました (BL-056 の PR #96 の CI、run 47473084894)。1024 個のデータ フレームに対して window フレームが 1024 個で、まとめられていませんでした。同じ CI のほかのジョブでは、1024 個に対して 261 個で成功しています。PR #96 は `internal/channel` を変更していません。
- **本来あるべき姿**: 未定 (整理の段階で詳細化します)。テストの条件が race detector の遅さに対して厳しすぎるのか、window の更新をまとめる処理に偏りがあるのかを切り分けます。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-056 の PR #96 の CI。確認方法は CI のログです。
- **今回の見送り理由**: この案件の範囲 (構成の整理と文書の修正) の外のため。BL-116 と同じく、変更と無関係な失敗として、失敗したジョブを再実行しました。
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしま## BL-119 VS Code スキルの実際の接続での未検証の範囲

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
- **継続作業での経緯と対処**: [261206-remediation-phase6-backlog.md](../past/261206-remediation-phase6-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261206-remediation-phase7) では、範囲外 (LADR-001) のため対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): 送り側が遅いと window フレームをまとめる対象がなくなる点を、テストの側で直しました (PR #149)。状態を「対応済み」にしました。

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
- **継続作業での経緯と対処**: なし (未着手)
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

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
- **継続作業での経緯と対処**: なし (未着手)
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

## BL-125 svc_control の Windows の実際のサービスでの時間切れ

### 概要と問題点

- **現状の事象**: BL-110 (PR #117) で、Windows の `pause` と `continue` を test-bed の `seclogon` で確かめました。Windows の実際のサービスで `wait_sec` が切れたときの `in_progress` は、待ちの判定の単体テストだけで、未検証です。test-bed (Windows 11 ビルド 26300.9974) の `LanmanServer` は一時停止を受け付けません (`NOT_PAUSABLE`)。
- **本来あるべき姿**: 応答の遅いサービス (テスト用のサービスなど) で、時間切れの `in_progress` を確かめる。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-110 の範囲の決定と検証。確認方法は実行です。
- **今回の見送り理由**: 応答の遅いサービスの当てがないため。
- **継続作業での経緯と対処**: なし (未着手)
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

です。

## BL-126 文書のリンクの検査の対象外の項目

### 概要と問題点

- **現状の事象**: BL-115 (PR #112) の検査は、相対リンクの先とアンカーだけを確かめます。外部 URL は確かめません。`AGENTS.md` の規則「正本の文書は `docs/prompts/` の記録へリンクしない」も、機械的には確かめていません。
- **本来あるべき姿**: 未定 (整理の段階で詳細化します)。外部 URL の確認 (定期実行など) と、正本の文書から `docs/prompts/` へのリンクの検出を、検査に加えるかを検討します。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-115 の範囲の決定 (Q-002)。
- **今回の見送り理由**: ユーザーの判断 (Q-002 の A) で外部 URL を対象外としたため。
- **継続作業での経緯と対処**: なし (未着手)
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): `internal/doclinks` に、正本の文書から `docs/prompts/` へのリンクを失敗にする規則を加えました (PR #126)。外部 URL の確認は範囲外です。状態を「対応済み」にしま## BL-127 GOPROXY=direct でのモジュール取得の失敗

### 概要と問題点

- **現状の事象**: `GOPROXY=direct go list -m github.com/hondarer/remote-hands-mcp@main` (`@latest`、`@ca9822158b3a` も同じ) が、`git fetch --unshallow -f --end-of-options origin` の段階で `fatal: shallow file has changed since we read it` (終了コード 128) となり失敗します。モジュール キャッシュを空にしても、`GIT_CONFIG_GLOBAL=/dev/null` でも再現します。同じ環境で `github.com/modelcontextprotocol/go-sdk@main` は `GOPROXY=direct` で取得できます。同じ `git fetch --depth=1` と `git fetch --unshallow` を手動で実行すると成功します。`GOPROXY=https://proxy.golang.org` では `v0.0.0-20261201225550-ca9822158b3a` に解決します。
- **本来あるべき姿**: `GOPROXY=direct` でも、ほかのモジュールと同じように取得できること。

### 経緯と見送り理由

- **摘出契機**: GitHub リネーム後の Go モジュール パスの確認中に発見しました。
- **今回の見送り理由**: 新しい名前での解決は proxy.golang.org 経由で確認でき、改名の受入条件は満たせるためです。原因 (改名と無関係のタグ形式か、Go 1.27.4 と Git 2.56.0 の組み合わせか) の切り分けは本案件の範囲外です。改名前の名前で同じ現象が起きたかは未確認です。
- **継続作業での経緯と対処**: [261202-remote-hands-rename-backlog.md](../past/261202-remote-hands-rename-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。261206-wsl-auto-remediation では、原因の切り分けに Go と Git の組み合わせの確認が必要で、WSL のみで受入条件を定められないため、対策していません。
  - 課題 ID は、転記元 (261202-remote-hands-rename-backlog.md) では BL-001 です。`docs/prompts/past/` の各一覧にも別の BL-001 があり、重ならないよう、転記時に BL-127 へ振り直しました。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。[261207-multi-agent-remediation-backlog.md](261207-multi-agent-remediation-backlog.md) の同じ課題 ID へ転記しました。状態を「次フェーズへ転記」にしました。

### 影響範囲とリスク

- **影響対象**: `GOPROXY=direct` や `GOPRIVATE` を設定して、このモジュールを `go install` や `go get` で取得する利用者。
- **放置した場合のリスク**: 既定の `GOPROXY` を使う利用者には影響しません。direct 取得を使う環境では、ソースからの `go install` ができません。

### 推奨される対応策

- **恒久対応案**: `GIT_TRACE=1 GOPROXY=direct go list -m ...@main` で Go が実行する git コマンドを記録し、手動の手順との違いを特定します。タグ `v2026xxxx.0.0` はメジャー バージョンが 2 以上で `/vN` の付かないモジュール パスと組み合わさっており、Go がタグの扱いのために追加の取得を行っている可能性があります。原因が Go または Git の不具合であれば上流へ報告します。
- **参考情報**: 全体管理文書の「反映と検証の記録」の Go モジュール パスの行。

の行。

## BL-128 TestLogQueryGrepScansBack が WSL で失敗する

### 概要と問題点

- **現状の事象**: `internal/server/log_query_test.go` の `TestLogQueryGrepScansBack` が、WSL2 (Linux 6.6.87.2-microsoft-standard-WSL2) の手元の `go test ./internal/server` で、毎回失敗します (`entries [{backscratcher-mark-...}], scanned 1502, incomplete false`)。テストは、`logger -f` で目印の行と 2,500 行の埋め草を journald へ書き、`log_query` の `grep` で目印を探します。返された結果は、目印の行を 1 件見つけていますが、`scanned` が 1,502 で、テストの条件 `scanned > 2500` を満たしません。改名前の `main` (`a5c5ecd`) でも、同じ WSL で同じく失敗します。CI の ubuntu-latest では成功しています。
- **本来あるべき姿**: テストが、journald の設定 (記録の間引きや速度制限) に関わらず、安定して結果を判定します。または、条件を満たせない環境を検出して省きます。

### 経緯と見送り理由

- **摘出契機**: 261206-backscratcher-rename の検証 (`go test ./...`) で観測しました。確認方法は、手元での繰り返しの実行 (3 回とも失敗) と、改名前のコミットでの実行です。
- **今回の見送り理由**: 改名と無関係で、この案件の範囲 (名前の変更) の外のため。原因は推定です (journald の速度制限 `RateLimitBurst` で、2,500 行の一部が捨てられ、`scanned` が埋め草の行数に届かない可能性)。
- **継続作業での経緯と対処**: なし (未着手)
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](261207-multi-agent-remediation-overview.md) (検討 ID `261207-multi-agent-remediation`) の対象に選ばれました (LADR-002)。状態を「検討中」にしました。対策の方針は、検討用 Markdown の Q-006〜Q-037 で合意し (LADR-006〜LADR-009)、最終仕様 [261207-multi-agent-remediation-design.md](261207-multi-agent-remediation-design.md) に記載しました。最終仕様は承認されました (2026-12-07)。状態を「対応中」にしました。
  - 2026-12-07 (261207-multi-agent-remediation): 原因は journald の速度制限ではなく、systemd 239 の `journalctl --reverse -n` が最新の約 N-1 件を返さない不具合でした (Q-038、LADR-010)。`log_query` の 1 ページ目を最新の行のカーソルから読み、`since` を Go の側で適用するように直しました (PR #140)。`since` と `grep` で 2 ページ目に進むと失敗する問題も直りました。状態を「対応済み」にしました。

### 影響範囲とリスク

- **影響対象**: `internal/server/log_query_test.go`、WSL など journald の速度制限が効く開発環境での `go test ./...`
- **放置した場合のリスク**: 手元の確認で、無関係な失敗が毎回出ます。本物の失敗を見落とすおそれがあります。

### 推奨される対応策

- **恒久対応案**: `journalctl -t backscratcher-test` などで、埋め草の行が何行記録されたかを確かめ、速度制限が原因かを特定します。原因であれば、`logger` の書き込みを小分けにして待つか、条件を「記録された埋め草の行数より多く走査した」に変えます。
- **参考情報**: `internal/server/log_query_test.go:19-57`、`journald.conf` の `RateLimitIntervalSec` と `RateLimitBurst`
