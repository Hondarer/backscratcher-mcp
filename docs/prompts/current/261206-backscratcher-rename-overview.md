<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-07 00:30:00 JST
最終更新エージェント: kiro (Kiro CLI) / セッション ID: sess_e51a7950-eb03-4540-b3c3-e1c12ed9f624
稼働 OS: Linux (WSL)
上流文書: ../past/261206-wsl-auto-remediation-backlog.md の BL-117 (対策元の残課題一覧)、../past/261202-remote-hands-rename-lightadr.md (先例)。いずれも削除されている場合があります。
下流文書: `261206-backscratcher-rename-discussion.md` (検討用 Markdown)、`261206-backscratcher-rename-lightadr.md` (簡易 ADR)、`261206-backscratcher-rename-design.md` (最終仕様)、`261206-backscratcher-rename-backlog.md` (残課題一覧)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS の `← **CURRENT**` の項目から再開します。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261206 backscratcher 改名 全体管理

ファイル名: `261206-backscratcher-rename-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261206-backscratcher-rename-discussion.md`) に、決定事項は簡易 ADR (`261206-backscratcher-rename-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261206-backscratcher-rename`

検討用 Markdown の版: 2

状態: 完了 (第 3 ゲート通過)

## 作業 WBS と進捗管理

凡例: ⏸ 未着手、🔄 実施中、🚫 ブロック中、⚠ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (BL-117、先例 `261202-remote-hands-rename-*`、名前の出現数、リリースとマージの手順の確認)
    - ✅ 1.2. 論点の抽出と確認項目 (Q-001〜Q-011) の作成
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR への決定事項の反映、対策元 `backlog.md` の継続作業状況の更新
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ✅ 2.2. 方針・前提条件の合意確定
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261206-backscratcher-rename-design.md` の作成
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認
    - ✅ 3.3. 最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施
    - ✅ 4.1. 作業ブランチ `feature/rename-backscratcher` の作成と、検討文書の別コミット
    - ✅ 4.2. 6 ディレクトリの改名 (`git mv`。別コミット)
    - ✅ 4.3. 変換表に従った内容の置換と `gofmt` (別コミット)
    - ✅ 4.4. 文書 (`README.md`、`docs/ja/`、`docs/en/`、各 `SKILL.md`) の整合の確認
    - ✅ 4.5. 検証 1〜11 の実施 (旧名の残存、ビルド、テスト、配布物、スキルのテスト、パス長、接続の確認、リンク)
    - ✅ 4.6. PR の作成、CI の結果の確認、マージ
    - ✅ 4.7. GitHub リポジトリのリネーム (実行直前にユーザーへ確認)、`origin` の変更
    - ✅ 4.8. 新しいリリースの下書きの作成、ユーザーの確認、公開、成果物の確認
    - ✅ 4.9. BL-117 の最終状態の記録、簡易 ADR の最終確認、残課題の確認
    - ✅ 4.10. 記録のコミット (別コミット、作業ブランチと PR、マージ)。本案件の検討文書は、残課題 (45 件) があるため `docs/prompts/current/` に残し、全項目を転記済みの `261206-wsl-auto-remediation-*` を `docs/prompts/past/` へ移す
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 成果物の承認の受付

## 対象と参照資料

対象成果物: `docs/prompts/` を除く追跡ファイルのすべて (約 274 ファイル)、6 ディレクトリの名前、GitHub のリポジトリ名、新しいリリース

今回の対象範囲: プロジェクトの名前を `remote-hands-mcp` から `backscratcher-mcp` に変える ([BL-117](../past/261206-wsl-auto-remediation-backlog.md#bl-117-プロジェクトの名前を-backscratcher-mcp-に変える))。ユーザーの指示は「名称変更をやりたい。目標はシンプルである。質問合意後の作業時間はかかってもよい。」です。範囲の細部は、Q で確認します。

書き込み可能な検討文書: この文書、検討用 Markdown、簡易 ADR。対策元の `261206-wsl-auto-remediation-backlog.md` は、継続作業の状況を随時更新できます。

参照資料と版:

- `261206-wsl-auto-remediation-backlog.md` の BL-117 (リポジトリ `main` の `a5c5ecd` 時点)
- 先例: `docs/prompts/past/261202-remote-hands-rename-*` (`host-shell` から `remote-hands` への改名)
- `AGENTS.md` の文書規約 (`docs/prompts/past/` は更新しない。日本語版を先に編集し、同じコミットで英語版に反映する。正本は UTF-8 / LF)
- 名前の出現数: Q-001 の Context (`git grep` の集計)
- 直近の CI (run 47660168079): すべてのジョブが成功

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | [Q-001](261206-backscratcher-rename-discussion.md#q-001-改名の範囲)、[Q-002](261206-backscratcher-rename-discussion.md#q-002-コマンドと製品の呼称) |
| 範囲・境界 | 確認済み (Q-011) | [Q-001](261206-backscratcher-rename-discussion.md#q-001-改名の範囲)、[Q-009](261206-backscratcher-rename-discussion.md#q-009-利用者の環境に残る旧名の扱い) |
| 入力・根拠 | 確認済み | 上記の参照資料 |
| 整合性・依存関係 | 確認済み (Q-010、Q-011) | [Q-003](261206-backscratcher-rename-discussion.md#q-003-派生形の変換規則)、[Q-004](261206-backscratcher-rename-discussion.md#q-004-互換性) (`AGENTS.md` の規則、先例との整合を含む) |
| 実現性・例外 | 確認済み (検証は最終仕様で具体化) | [Q-005](261206-backscratcher-rename-discussion.md#q-005-作業の終点)、[Q-007](261206-backscratcher-rename-discussion.md#q-007-検証の範囲) (パス長の上限、GitHub のリネーム) |
| 受入条件・検証 | 確認済み (最終仕様で受入条件を具体化) | [Q-007](261206-backscratcher-rename-discussion.md#q-007-検証の範囲) |

## 質問一覧

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261206-backscratcher-rename-discussion.md#q-001-改名の範囲) | 改名の範囲 | 解決済み | なし | [LADR-001](261206-backscratcher-rename-lightadr.md) |
| [Q-002](261206-backscratcher-rename-discussion.md#q-002-コマンドと製品の呼称) | コマンドと製品の呼称 | 解決済み | Q-001 | [LADR-001](261206-backscratcher-rename-lightadr.md) |
| [Q-003](261206-backscratcher-rename-discussion.md#q-003-派生形の変換規則) | 派生形の変換規則 | 解決済み | Q-002 | [LADR-001](261206-backscratcher-rename-lightadr.md) |
| [Q-004](261206-backscratcher-rename-discussion.md#q-004-互換性) | 互換性 | 解決済み | Q-001 | [LADR-002](261206-backscratcher-rename-lightadr.md) |
| [Q-005](261206-backscratcher-rename-discussion.md#q-005-作業の終点) | 作業の終点 | 解決済み | Q-004、Q-006 | [LADR-003](261206-backscratcher-rename-lightadr.md) |
| [Q-006](261206-backscratcher-rename-discussion.md#q-006-作業の進め方) | 作業の進め方 | 解決済み | Q-005 | [LADR-004](261206-backscratcher-rename-lightadr.md) |
| [Q-007](261206-backscratcher-rename-discussion.md#q-007-検証の範囲) | 検証の範囲 | 解決済み | Q-003 | [LADR-005](261206-backscratcher-rename-lightadr.md) |
| [Q-008](261206-backscratcher-rename-discussion.md#q-008-リリースの作成) | リリースの作成 | 解決済み | Q-005 | [LADR-006](261206-backscratcher-rename-lightadr.md) |
| [Q-009](261206-backscratcher-rename-discussion.md#q-009-利用者の環境に残る旧名の扱い) | 利用者の環境に残る旧名の扱い | 解決済み | Q-004 | [LADR-007](261206-backscratcher-rename-lightadr.md) |
| [Q-010](261206-backscratcher-rename-discussion.md#q-010-pr-のマージ方式) | PR のマージ方式 | 解決済み | Q-006 | [LADR-004](261206-backscratcher-rename-lightadr.md) |
| [Q-011](261206-backscratcher-rename-discussion.md#q-011-旧名の記載を許す範囲) | 旧名の記載を許す範囲 | 解決済み | Q-004、Q-007、Q-008、Q-009 | [LADR-008](261206-backscratcher-rename-lightadr.md) |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261206-backscratcher-rename-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 2 (Q-001〜Q-011 が解決済み)

最終仕様 (design.md) の合意版 (第 2 ゲート): 承認済み (2026-12-06)

更新予定の成果物: 上記の対象成果物

受入条件: [261206-backscratcher-rename-design.md](261206-backscratcher-rename-design.md) の「受入条件」

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-06 23:35 | 案件の開始 | ユーザーの指示により、BL-117 の継続作業として全体管理文書と検討用 Markdown を作成。先例の改名の決定を踏まえ、Q-001〜Q-009 を作成 |
| 2026-12-06 23:40 | Q-001〜Q-009 の回答 | 全問が回答された (Q-006 は「その他」)。ユーザーが対話で「破壊的変更で良く、移行後は移行前の名前に一切依存しない」と補足。[LADR-001〜LADR-007](261206-backscratcher-rename-lightadr.md) に反映。確認事項として Q-010 (マージ方式)、Q-011 (旧名の記載を許す範囲) を追加 |
| 2026-12-06 23:38 | Q-010、Q-011 の回答 | Q-010 はマージ コミット、Q-011 は旧名を過去の記録・リリース ノート・検討文書にだけ残す (A)。[LADR-004、LADR-008](261206-backscratcher-rename-lightadr.md) に反映。残懸念がないため第 1 ゲートを通過 |
| 2026-12-06 23:55 | 最終仕様の作成 | [261206-backscratcher-rename-design.md](261206-backscratcher-rename-design.md) を作成。第 2 ゲートの承認を依頼 |
| 2026-12-06 23:58 | 第 2 ゲートの通過 | 最終仕様が承認された。作業の実施に着手 |
| 2026-12-07 00:03 | PR のマージ | PR #122 の CI がすべて成功したため、マージ コミットでマージ (`ae9810b`)。GitHub のリネームの実行確認をユーザーに依頼 |
| 2026-12-07 00:05 | GitHub のリネーム | ユーザーの指示「リネームを実行」により、リポジトリを `backscratcher-mcp` に改名し、`origin` を変更。リリースの下書き `v20261207.0.0` を作成し、公開の確認を依頼 |
| 2026-12-07 00:10 | リリースの公開 | ユーザーの指示「公開」により `v20261207.0.0` を公開。成果物を確認 |
| 2026-12-07 00:15 | 作業の完了 | BL-117 を対応済みにし、残課題一覧を作成。`261206-wsl-auto-remediation-*` を `docs/prompts/past/` へ移動。第 3 ゲートの承認を依頼 |
| 2026-12-07 00:16 | 第 3 ゲートの通過 | 成果物が承認された。記録を作業ブランチと PR で `main` へ入れる |
| 2026-12-07 00:30 | 記録のマージ | PR #123 の CI がすべて成功し、マージ コミットでマージ (`2809efa`)。案件の完了 |

## 反映と検証の記録

ローカルの検証環境: WSL2 (Linux 6.6.87.2-microsoft-standard-WSL2)、x86_64、Go 1.27.3 (モジュール キャッシュのツールチェーン)、Node.js v24.21.0、podman、コンテナー `docker.io/library/oraclelinux:9`。

### 作業ブランチのコミット (`feature/rename-backscratcher`)

| コミット | 内容 |
| --- | --- |
| `51171dd` | 本案件の検討文書と、BL-117 の継続作業の記録 |
| `1ab0665` | 6 ディレクトリの `git mv` (67 ファイル、内容の変更なし) |
| `45c3d30` | 変換表による内容の置換 (276 ファイル、2,424 行)。`gofmt -l` は置換後も空 |
| `3012152` | リンクの検査が報告した `docs/prompts/past/` の 6 ファイル 10 リンクのリンク先を、改名後のパスへ修正 (`AGENTS.md` が許す変更) |

### 検証の結果

| # | 検証 | 結果 |
| --- | --- | --- |
| 1 | 旧名の残存 (内容) | 検証済。`docs/prompts/` を除く追跡ファイルで、大文字と小文字を区別しない検索の結果が 0 件 |
| 2 | 旧名の残存 (ファイル名) | 検証済。`docs/prompts/` を除き 0 件 |
| 3 | 旧リポジトリの URL | 検証済。0 件 (検証 1 に含まれる) |
| 4 | ビルドと静的検査 | 検証済。`go build ./...`、`go vet ./...` が成功、`gofmt -l` が空 |
| 5 | テスト | 検証済 (WSL の 1 件は CI で確認)。`go test ./...` と `go test -race ./...` は、`internal/server` の `TestLogQueryGrepScansBack` の 1 件を除き成功。このテストは、改名前の `main` (`a5c5ecd`) でも、この WSL で同じく失敗する (journald から 2,500 行の前の記録を読めない。環境の問題で、改名とは無関係)。改名前の CI (run 47660168079) では成功している。PR の CI で確認する |
| 6 | 配布物 | 検証済。`make dist` が `dist/backscratcher-<os>-<arch>` 6 ファイル、`make dns-lib` が `dist/libbackscratcher_dns-linux-amd64.so` (最大 glibc シンボル 2.2.5)、`make skill-bin` が `.agents/skills/backscratcher-connect/bin/` を生成 |
| 7 | スキルのテスト | 検証済。`node --test` 24 件成功。`backscratcher-connect/tests/` の 4 つの sh のテスト、`extensions.test.sh` (WSL と Oracle Linux 9 のコンテナー)、`scripts.test.sh` と `require.test.sh` (Oracle Linux 9 のコンテナー、`--network none`、uid 1000) が成功 |
| 8 | 文字コードと実行権限 | 検証済。BOM と CR なし、スキルの `.sh`・`.ps1`・`.mjs`・`.py`・`.env` が ASCII、`.agents/skills/*.sh` がすべて `100755` |
| 9 | パス長 | 検証済。最長のセッション名 (32 文字) と最大の UID で、セッションのソケットは `/tmp/backscratcher-<UID>/sessions/` で 76 バイト、`$XDG_RUNTIME_DIR/backscratcher/sessions/` (`/run/user/<UID>`) で 81 バイト (上限 103)。名前解決の中継のソケットは 42 バイト、code-server の代替のソケットは 76 バイト以下 (上限 107)。`BACKSCRATCHER_SESSION_DIR` でソケットが 104 バイトになる場合は拒否され、103 バイトでは受け付けることを、実行ファイルで確認 |
| 10 | 接続の確認 | 検証済。`initialize` の応答の `serverInfo` が `{"name":"backscratcher","title":"backscratcher",...}`。`backscratcher session start --detach --remote-dns -- podman exec -i ... --mcp --remote-dns --remote-dns-library ...` が `ready`、ソケットは `/run/user/1000/backscratcher/sessions/kirobs.sock`。`backscratcher tools` が 37 ツール、`backscratcher call exec_run` が接続先の結果を返却。接続先の環境変数は `BACKSCRATCHER_DNS_SOCKET` と `BACKSCRATCHER_DNS_LIBRARY` で、旧名の環境変数は 0 件。`LD_PRELOAD` はアダプター `libbackscratcher_dns.so`。ネットワークのないコンテナーで `getent ahosts github.com` が成功し、`LD_PRELOAD=` で無効にすると失敗 (終了コード 2)。`session stop` 後の `session list` は空 |
| 11 | ドキュメントのリンク | 検証済。`go test ./internal/doclinks` が成功 |
| 12 | PR の CI | 検証済。PR #122 の run 47663535106 で、8 ジョブ (build、dns-lib amd64 と arm64、skills、skills-windows、test の ubuntu・macOS・Windows) がすべて成功。`TestLogQueryGrepScansBack` も ubuntu で成功 |

PR #122 は、CI の成功を確認した後、`gh pr merge --merge` でマージしました (マージ コミット `ae9810b`)。
| 13 | GitHub のリネーム | 検証済。`gh repo view` の名前が `backscratcher-mcp`。旧 URL `https://github.com/Hondarer/remote-hands-mcp` は `301` で新 URL へ転送。手元の `origin` を `https://github.com/Hondarer/backscratcher-mcp.git` に変更し、`git ls-remote origin main` が `ae9810b` を返却。既定の `GOPROXY` で `go list -m github.com/hondarer/backscratcher-mcp@main` が `v0.0.0-20261206150333-ae9810b8c95a` を返却 |
| 14 | リリース | 下書き `v20261207.0.0` を作成 (対象 `main`、英日併記の破壊的変更の説明と、自動生成の What's Changed)。公開は、ユーザーの確認待ち |
| 15 | リリースの公開 | 検証済。`v20261207.0.0` を公開 (Latest、対象 `ae9810b`)。`release.yml` (run 47665054519) が成功し、`backscratcher-mcp-v20261207.0.0-bin.zip` と `.tar.gz` を添付。アーカイブの `dist/` と `.agents/skills/backscratcher-connect/bin/` に `backscratcher-<os>-<arch>` 6 ファイルと `libbackscratcher_dns-linux-{amd64,arm64}.so`。旧名を含むのは `docs/prompts/past/261202-remote-hands-rename-*` の 5 ファイルだけ。展開した `backscratcher-linux-amd64 --version` が `v20261207.0.0` |

### 残課題と記録の配置

- BL-117 は、`../past/261206-wsl-auto-remediation-backlog.md` で「対応済み」にしました。
- 残課題一覧 [261206-backscratcher-rename-backlog.md](261206-backscratcher-rename-backlog.md) に、未対処の 44 件 (転記) と、この案件で判明した BL-128 (`TestLogQueryGrepScansBack` が WSL で失敗する) を記録しました。
- `261206-wsl-auto-remediation-*` は、全項目を対応済みまたは転記済みのため、`docs/prompts/past/` へ移し、リンクを修正しました (`go test ./internal/doclinks` が成功)。
- 本案件の記録は、残課題があるため `docs/prompts/current/` に残します。

### 利用者の環境で必要な作業 (未実施)

- ローカル作業ディレクトリ `/home/user/remote-hands-mcp` の名前は、変更していません。
- エージェント設定の MCP サーバーの登録 (`~/.claude.json`、`~/.codex/config.toml` など) は、変更していません。
- 旧名の配置物 (`~/.local/bin/remote-hands`、`~/.local/state/remote-hands` など) は、削除していません。
