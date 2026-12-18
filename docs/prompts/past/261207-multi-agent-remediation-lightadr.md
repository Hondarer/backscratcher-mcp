<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-07 09:33:00 JST
最終更新エージェント: claude code (back-wsl)
稼働 OS: Linux (WSL)
上流文書: 261207-multi-agent-remediation-overview.md (全体管理文書)、261207-multi-agent-remediation-discussion.md (検討用 Markdown)。削除されている場合があります。
下流文書: 261207-multi-agent-remediation-design.md (最終仕様)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。全体管理文書の再開手順に従ってください。この文書は、決定 1 件ごとの記載を方針変更のたびに書き換え、案件終了時点の決定を示します。
-->

# 261207 複数エージェント対策 簡易 ADR

ファイル名: `261207-multi-agent-remediation-lightadr.md`

## 決定事項一覧

| 決定 ID | 題名 | 源泉 |
| --- | --- | --- |
| [LADR-001](#ladr-001-役割分担と委譲先) | 役割分担と委譲先 | 依頼時の指示 |
| [LADR-002](#ladr-002-対象とする課題) | 対象とする課題 | Q-001 |
| [LADR-003](#ladr-003-案件と承認の単位) | 案件と承認の単位 | Q-002 |
| [LADR-004](#ladr-004-pull-request-の単位とマージ) | Pull Request の単位とマージ | Q-003、Q-004 |
| [LADR-005](#ladr-005-windows-での検証) | Windows での検証 | Q-005 |
| [LADR-006](#ladr-006-群-b-テストの方針) | 群 B テストの方針 | Q-006〜Q-009 |
| [LADR-007](#ladr-007-群-c-スキルの方針) | 群 C スキルの方針 | Q-010〜Q-015 |
| [LADR-008](#ladr-008-群-d-ci-とビルドの方針) | 群 D CI とビルドの方針 | Q-016〜Q-024 |
| [LADR-009](#ladr-009-群-e-文書の方針) | 群 E 文書の方針 | Q-025〜Q-037 |
| [LADR-010](#ladr-010-bl-128-log_query-の最新の行の読み飛ばし) | BL-128 log_query の最新の行の読み飛ばし | Q-038 |

## LADR-001 役割分担と委譲先

### 背景と課題

対策元の残課題は 45 件あり、複数のエージェントで並行して進められます。作業の担当と、作業の難易度に応じた委譲先を定める必要があります。

### 得られた事実

- 次の CLI が WSL で利用できます: `grok` (`~/.local/bin/grok`)、`kiro-cli` (`~/.local/bin/kiro-cli`)、`agy` (`~/.local/bin/agy`)。
- Windows 側に、待機中のセッション back-win があります (セッションの一覧で確認)。

### 決定

- 作業の立案、管理、レビューは、claude code (このセッション、back-wsl) が行います。
- 作業の実施は、次のとおり委譲します。難易度の判定は claude code が行い、最終仕様の課題ごとの章に委譲先を明記します。
    - 低難易度: grok
    - 中難易度: kiro-cli (モデル auto)
    - 高難易度: kiro-cli (モデル opus5.5)
    - 文章: agy (モデル neon、推論 medium)
- 案件の進行には agree-before-implement スキルを使います。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択・コメント | 決定への反映 |
| --- | --- | --- | --- |
| 2026-12-07 08:20 | 依頼時の対話 | 「作業の立案、管理、レビューはあなたが行う。作業の進行は、低難易度は grok、中難易度は kiro-cli auto, 高難易度は kiro-cli opus5.5, 文章は agy neon medium に委譲する。」「windows 側には、bask-wsl が待機している。」 | 決定を新規作成。Windows 側の待機セッションの名前は、セッションの一覧にある back-win と解釈した |

## LADR-002 対象とする課題

### 背景と課題

対策元 `261206-backscratcher-rename-backlog.md` の 45 件を 7 群 (A〜G) に分け、今回の対象を決める必要がありました。

### 得られた事実

- 群 B〜E の課題は、WSL、podman のコンテナー、back-win の Windows、GitHub 上の CI で実施と検証ができます (検討用 Markdown の Q-001 の Context)。
- 群 A は課題ごとに利用者に見える仕様の判断が要り、群 F は約 80 項目の扱いの判断が要り、群 G はこの環境にない機材が必要です。

### 決定

- 対象は次の 22 件です。
    - 群 B (テストの追加と安定化): BL-062、BL-106、BL-108、BL-112、BL-118、BL-128
    - 群 C (スキルのスクリプト): BL-068、BL-069、BL-070、BL-071、BL-076
    - 群 D (CI とビルド): BL-078、BL-079、BL-080、BL-126
    - 群 E (文書の整理): BL-072、BL-089、BL-090、BL-091、BL-093、BL-094、BL-095
- 群 A (BL-039、BL-045〜BL-053、BL-113、BL-114)、群 F (BL-096〜BL-099、BL-101、BL-111、BL-124、BL-125、BL-127)、群 G (BL-119、BL-123) の 23 件は対象外とし、この案件の残課題一覧へ転記します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択・コメント | 決定への反映 |
| --- | --- | --- | --- |
| 2026-12-07 08:22 | [Q-001](261207-multi-agent-remediation-discussion.md#q-001-今回の対象とする課題群) | B、C、D、E を選択 (推奨と同じ)。補足なし | 決定を新規作成 |

## LADR-003 案件と承認の単位

### 背景と課題

対象が 4 群 22 件にわたるため、案件の分け方と第 2 ゲートの承認の単位を決める必要がありました。

### 得られた事実

- agree-before-implement スキルは、案件ごとに 5 種類の文書と 3 つのゲートを設けます。

### 決定

- 22 件を 1 つの案件 (`261207-multi-agent-remediation`) で扱います。
- 最終仕様は群ごとの章を持ち、第 2 ゲートの承認は章 (群) ごとに受け付け、承認された群から実施します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択・コメント | 決定への反映 |
| --- | --- | --- | --- |
| 2026-12-07 08:22 | [Q-002](261207-multi-agent-remediation-discussion.md#q-002-案件の分け方) | A (1 案件、章ごとの承認) を選択 (推奨と同じ)。補足なし | 決定を新規作成 |

## LADR-004 Pull Request の単位とマージ

### 背景と課題

複数のエージェントが並行して作業するため、PR の単位と、`main` へのマージの担当を決める必要がありました。

### 得られた事実

- これまでの案件では、課題ごとに PR を作りました (例: PR #106、#118)。
- CI は ubuntu、windows、macos の 3 つのジョブで動きます (`.github/workflows/ci.yml`)。

### 決定

- PR は課題ごとに作ります。密接に関係する課題をまとめる場合は、最終仕様に明記します。
- claude code が作った PR は、claude code のレビューで指摘が残っていないことと、CI の全ジョブの成功を条件に、claude code がマージします。
- dependabot などが作った PR は、この決定の対象外です。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択・コメント | 決定への反映 |
| --- | --- | --- | --- |
| 2026-12-07 08:22 | [Q-003](261207-multi-agent-remediation-discussion.md#q-003-pull-request-の単位) | A (課題ごと) を選択 (推奨と同じ)。補足なし | 決定を新規作成 |
| 2026-12-07 08:22 | [Q-004](261207-multi-agent-remediation-discussion.md#q-004-pull-request-のマージの担当) | B (claude code のレビューと CI の成功を条件に claude code がマージ) を選択 (推奨は A)。補足なし | マージの条件を追記 (条件は Q-004 の Context に記載したもの) |

## LADR-005 Windows での検証

### 背景と課題

Windows でしか確かめられない検証 (BL-112、BL-070、BL-076 の PowerShell など) の扱いを決める必要がありました。

### 得られた事実

- Windows 側のセッション back-win が待機しており、セッション間のメッセージで依頼できます。

### 決定

- Windows での検証は back-win に依頼します。依頼の内容は claude code が作り、結果は全体管理文書の「反映と検証の記録」に残します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択・コメント | 決定への反映 |
| --- | --- | --- | --- |
| 2026-12-07 08:22 | [Q-005](261207-multi-agent-remediation-discussion.md#q-005-windows-での検証の依頼) | A (back-win に依頼) を選択 (推奨と同じ)。補足なし | 決定を新規作成 |

## LADR-006 群 B テストの方針

### 背景と課題

群 B (BL-062、BL-106、BL-108、BL-112、BL-118、BL-128) の対策の範囲と完了条件を決める必要がありました。

### 得られた事実

- `TestLogQueryGrepScansBack` は、この WSL (Linux 6.18.58.1-microsoft-standard-WSL2) で失敗します (`scanned 1502`)。
- BL-106 は、前の案件 (261206-remediation-phase6 の LADR-014) で「失敗を観測した時点で直す」と決めていました。

### 決定

- BL-062: 8 つの回帰テスト (`parseFlags` の位置引数の拒否、`StopAll` と孫プロセス、許可外のホストへのリダイレクトと `proxy` 引数、`exec_sudo` と `timeout_sec`、`log_query` の grep の範囲、2xx 以外の応答での `save_to`、チャネルと bridge の再現テスト、Windows の DACL) をすべて追加します。Windows の DACL は back-win で確かめます。
- BL-106: 失敗の観測を待たず、列挙したテストを条件の成立を待つ形へ直します。負荷をかけた繰り返し実行で確かめます。
- BL-108、BL-118: 負荷をかけた繰り返し実行で再現を試みます。再現の手順か、失敗を決定的に起こすテストで原因を確かめられた場合は、直して完了とします。確かめられない場合は、失敗時の状況をログに出す変更だけを入れ、残課題に残します。読解だけで推定した原因の修正では完了としません。
- BL-128: テストの条件を、journald に記録された埋め草の行数に基づく形へ変えます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択・コメント | 決定への反映 |
| --- | --- | --- | --- |
| 2026-12-07 08:32 | [Q-006](261207-multi-agent-remediation-discussion.md#q-006-bl-062-の回帰テストの範囲) | A (8 つすべて) | BL-062 の範囲を決定 |
| 2026-12-07 08:32 | [Q-007](261207-multi-agent-remediation-discussion.md#q-007-bl-106-の時間に依存するテストの扱い) | A (先回りして直す) | BL-106 の前の決定を変更 |
| 2026-12-07 08:32 | [Q-008](261207-multi-agent-remediation-discussion.md#q-008-間欠的に失敗するテストの完了条件) | A。補足「作業中に原因が判明したら対策し完了としてよい」 | BL-108、BL-118 の完了条件を決定。「判明」は原因を確かめられた状態と解釈 |
| 2026-12-07 08:32 | [Q-009](261207-multi-agent-remediation-discussion.md#q-009-bl-128-の修正方針) | A (記録された行数に基づく条件) | BL-128 の方針を決定 |

## LADR-007 群 C スキルの方針

### 背景と課題

群 C (BL-068、BL-069、BL-070、BL-071、BL-076) のスクリプトの動作を決める必要がありました。

### 得られた事実

- VS Code Remote - SSH のスキルには `place.sh --prune` があり、code-server のスキルの `uninstall.sh` には `--purge` があります。
- `download.ps1` はすでに `System32\curl.exe` を使っています。

### 決定

- BL-068: code-server の古い版は `install.sh --prune` を指定したときだけ削除します。配布物のアーカイブは、`install.sh` が導入に成功した後に削除します。
- BL-069: connect スキルの `uninstall.sh` は、既定で配置物 (実行ファイル、`.new`、名前解決のアダプター、`VERSION`) だけを削除し、`--purge` で利用者のデータ (操作ログ、セッションの状態) も削除します。
- BL-070: Windows のクライアントの取得処理は、すべての要求に `curl.exe` を使います。
- BL-071: 共通の補助処理の正本は、スキルの外に置き、各スキルへ複製します。複製の一致をテストで確かめます。
- BL-076: PowerShell の関数のテストを、CI の windows-latest のジョブで実行します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択・コメント | 決定への反映 |
| --- | --- | --- | --- |
| 2026-12-07 08:32 | [Q-010](261207-multi-agent-remediation-discussion.md#q-010-bl-068-古い版の削除の既定) | A (`--prune` を指定したときだけ) | BL-068 を決定 |
| 2026-12-07 08:32 | [Q-011](261207-multi-agent-remediation-discussion.md#q-011-bl-068-配布物のアーカイブの削除) | A (`install.sh` が成功後に削除) | BL-068 を決定 |
| 2026-12-07 08:32 | [Q-012](261207-multi-agent-remediation-discussion.md#q-012-bl-069-削除のスクリプトの範囲) | A (既定は配置物、`--purge` でデータも) | BL-069 を決定 |
| 2026-12-07 08:32 | [Q-013](261207-multi-agent-remediation-discussion.md#q-013-bl-070-windows-の取得処理の-http-の実装) | A (すべて `curl.exe`) | BL-070 を決定 |
| 2026-12-07 08:32 | [Q-014](261207-multi-agent-remediation-discussion.md#q-014-bl-071-共通の補助処理の正本の置き場所) | A (スキルの外に正本) | BL-071 を決定 |
| 2026-12-07 08:32 | [Q-015](261207-multi-agent-remediation-discussion.md#q-015-bl-076-powershell-のテストの実行場所) | A (CI の windows で実行) | BL-076 を決定 |

## LADR-008 群 D CI とビルドの方針

### 背景と課題

群 D (BL-078、BL-079、BL-080、BL-126) の CI、リリース、ビルドの方針を決める必要がありました。

### 得られた事実

- `go.mod` は `go 1.26.0` で、`toolchain` の行はありません。ワークフローは `go-version-file: go.mod` を使います。
- `release.yml` は `types: [published, edited]` で起動し、ワークフロー全体に `contents: write` を与えています。
- dependabot の設定はなく、リポジトリのセキュリティ更新は無効です。

### 決定

- BL-078: `go.mod` に `toolchain` の行を加えます。CI で `govulncheck` を実行し、検出したら失敗させます。dependabot (gomod、github-actions) を毎週で設定します。
- BL-079: リリースに `SHA256SUMS` と来歴の証明 (`actions/attest-build-provenance`) を公開します。`edited` での起動を外します。アクションをコミットの SHA で固定します。ビルドとテストは書き込みの権限のないジョブで行います。
- BL-080: 開発ガイドに、Windows では `sh` (Git for Windows または MSYS2) が必要なことを記載します。`make check` で CI の ubuntu のジョブと同じ検査を実行し、CI からも呼びます。
- BL-126: 文書のリンクの検査に、正本の文書から `docs/prompts/` へのリンクの検出を加えます。外部 URL は対象外のままです。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択・コメント | 決定への反映 |
| --- | --- | --- | --- |
| 2026-12-07 08:32 | [Q-016](261207-multi-agent-remediation-discussion.md#q-016-bl-078-go-のツールチェーンの指定) | A (`toolchain` の行) | BL-078 を決定 |
| 2026-12-07 08:32 | [Q-017](261207-multi-agent-remediation-discussion.md#q-017-bl-078-govulncheck-の結果の扱い) | A (失敗させる) | BL-078 を決定 |
| 2026-12-07 08:32 | [Q-018](261207-multi-agent-remediation-discussion.md#q-018-bl-078-dependabot-の対象と頻度) | A (毎週) | BL-078 を決定 |
| 2026-12-07 08:32 | [Q-019](261207-multi-agent-remediation-discussion.md#q-019-bl-079-来歴の証明の公開) | A (`SHA256SUMS` と来歴の証明) | BL-079 を決定 |
| 2026-12-07 08:32 | [Q-020](261207-multi-agent-remediation-discussion.md#q-020-bl-079-release-の編集でのビルド) | A (`edited` を外す) | BL-079 を決定 |
| 2026-12-07 08:32 | [Q-021](261207-multi-agent-remediation-discussion.md#q-021-bl-079-アクションの固定) | A (SHA で固定) | BL-079 を決定 |
| 2026-12-07 08:32 | [Q-022](261207-multi-agent-remediation-discussion.md#q-022-bl-080-windows-での-make-の前提) | A。補足「少なくともこの Windows 環境では sh が利用できるので、A でよい」 | BL-080 を決定 |
| 2026-12-07 08:32 | [Q-023](261207-multi-agent-remediation-discussion.md#q-023-bl-080-make-check-の内容) | A (CI と同じ検査) | BL-080 を決定 |
| 2026-12-07 08:32 | [Q-024](261207-multi-agent-remediation-discussion.md#q-024-bl-126-リンクの検査に加える範囲) | A (`docs/prompts/` へのリンクだけ) | BL-126 を決定 |

## LADR-009 群 E 文書の方針

### 背景と課題

群 E (BL-072、BL-089、BL-090、BL-091、BL-093、BL-094、BL-095) の文書とその関連の変更の方針を決める必要がありました。

### 得られた事実

- `docs/ja/reference.md` は 2,001 行で、ほかの文書などから約 30 か所のリンクがあります。
- スキルは `HSCS_*` (15 個) と `HSVR_*` (14 個) の環境変数を使います。`internal/proc/capture.go` は利用者のシェルの中で `hs_status` を使います。
- GitHub の非公開の脆弱性報告は無効です。

### 決定

- BL-072: 正本以外のスキルの `SKILL.md` では、共有する段落を要点 1〜2 文と正本のスキルの名前に置き換えます。
- BL-089: 旧既定に関わる測定値と文を削除します。
- BL-090: 機能ごとの文書に検証済みの範囲と制限の節を設け、全体の一覧表は作りません。ポート転送は、podman のコンテナーと Windows (back-win) で実際に動かして検証し、結果を記載します。
- BL-091: リファレンスを 4 つに分割します。`docs/ja/reference.md` (起動、オプション、制限 (方針)、MCP サーバーとしての振る舞い、操作ログ、制限事項。先頭にほかの分冊への案内)、`docs/ja/tools.md` (全ツール共通の仕様、文字コードと改行、ツール一覧、各ツール)、`docs/ja/client.md` (bridge、connect、session・call・tools)。プロセスの起動と終了は `docs/ja/development.md` へ移します。英語版も同じ構成にします。
- BL-093: 運用ガイドの「更新」に、2 回の改名 (`host-shell` → `remote-hands` → `backscratcher`) をまたぐ更新の手順と対応表を記載します。スキルの環境変数の略称を `BSCS_*`、`BSVR_*` に変え、互換性のない変更として記載します。`hs_status` を `__backscratcher_status` に変えます。
- BL-094: GitHub の非公開の脆弱性報告を有効にし、`SECURITY.md` で案内します。設定の変更は claude code が行います。修正の対象は最新のリリースだけです。変更履歴の正本は GitHub の Release のノートとします。
- BL-095: ツールの一覧とオプションの一覧について、コードの定義と文書の一致をテストで確かめます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択・コメント | 決定への反映 |
| --- | --- | --- | --- |
| 2026-12-07 08:32 | [Q-025](261207-multi-agent-remediation-discussion.md#q-025-bl-072-共有する段落の置き換え方) | A (要点と正本のスキルの名前) | BL-072 を決定 |
| 2026-12-07 08:32 | [Q-026](261207-multi-agent-remediation-discussion.md#q-026-bl-089-古い測定値の扱い) | B (削除) | BL-089 を決定 |
| 2026-12-07 08:32 | [Q-027](261207-multi-agent-remediation-discussion.md#q-027-bl-090-検証の状況の一覧表) | A (各文書の節だけ) | BL-090 を決定 |
| 2026-12-07 08:32 | [Q-028](261207-multi-agent-remediation-discussion.md#q-028-bl-090-ポート転送の検証の実施) | A (実際に動かして記載) | BL-090 を決定 |
| 2026-12-07 08:32 | [Q-029](261207-multi-agent-remediation-discussion.md#q-029-bl-091-リファレンスの分割) | B (分割する)。推奨は A | BL-091 の分割を決定。単位は Q-037 で確認 |
| 2026-12-07 08:32 | [Q-030](261207-multi-agent-remediation-discussion.md#q-030-bl-093-更新手順で扱う改名) | A (両方の改名) | BL-093 を決定 |
| 2026-12-07 08:32 | [Q-031](261207-multi-agent-remediation-discussion.md#q-031-bl-093-スキルの環境変数の略称) | A (`BSCS_*`、`BSVR_*` に変える)。推奨はなし | BL-093 を決定 |
| 2026-12-07 08:32 | [Q-032](261207-multi-agent-remediation-discussion.md#q-032-bl-093-接続先のシェルに入る変数名) | A (`__backscratcher_status`) | BL-093 を決定 |
| 2026-12-07 08:32 | [Q-033](261207-multi-agent-remediation-discussion.md#q-033-bl-094-脆弱性の報告の手段) | A。補足「あなたが設定を変更してよい」 | BL-094 を決定。設定の変更は claude code |
| 2026-12-07 08:32 | [Q-034](261207-multi-agent-remediation-discussion.md#q-034-bl-094-サポートする版の範囲) | A (最新のリリースだけ) | BL-094 を決定 |
| 2026-12-07 08:32 | [Q-035](261207-multi-agent-remediation-discussion.md#q-035-bl-094-変更履歴の正本) | A (Release のノート) | BL-094 を決定 |
| 2026-12-07 08:32 | [Q-036](261207-multi-agent-remediation-discussion.md#q-036-bl-095-コードと文書の一致の検査) | A (ツールとオプションの両方) | BL-095 を決定 |
| 2026-12-07 08:36 | [Q-037](261207-multi-agent-remediation-discussion.md#q-037-bl-091-リファレンスの分割の単位) | A (4 つに分ける)。対話で回答。補足なし | BL-091 の分割の単位を決定 |

## LADR-010 BL-128 log_query の最新の行の読み飛ばし

### 背景と課題

BL-128 (`TestLogQueryGrepScansBack` の WSL での失敗) の原因を、最終仕様 2.6 の手順 1 で確かめたところ、想定していた journald の速度制限ではありませんでした。仕様に従って作業を止め、扱いを確認する必要がありました。

### 得られた事実

- テストが書いた埋め草はすべて journald に記録され、抑制は 0 件でした。
- systemd 239 の `journalctl --reverse -n N` は、最新の約 `N-1` 件を返しません (systemd issue #1596、2020 年 1 月の修正で解消)。`log_query` の 1 ページ目はこの呼び方で、読み飛ばした行は後のページでも読まれません。
- `--reverse` を付けない `journalctl -n 1` は、正しく最新の行を返します。

### 決定

- `log_query` を直します。1 ページ目の前に同じ絞り込みで `journalctl -n 1` を実行して最新の行のカーソルを得て、そのカーソルから `--reverse` で読みます。
- 条件: 不具合が完全に直り (systemd 239 で `journalctl --reverse` の並びと一致する。絞り込みと `grep` の組み合わせを含む)、悪影響がない (新しい systemd での結果が変わらない。`journalctl` の呼び出しの増加は 1 回だけ) こと。満たせない場合は、テストだけを直す案 (Q-038 の B) へ切り替えるかを確認します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択・コメント | 決定への反映 |
| --- | --- | --- | --- |
| 2026-12-07 09:33 | [Q-038](261207-multi-agent-remediation-discussion.md#q-038-bl-128-の原因が-journald-の速度制限ではなかった場合の扱い) | A。補足「A でバグの対応が完全にでき、悪影響がないなら、A」 | 条件付きで A を決定し、条件を最終仕様 2.6 の受入条件にした |
