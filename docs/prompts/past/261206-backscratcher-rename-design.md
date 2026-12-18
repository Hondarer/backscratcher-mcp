<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-07 00:15:00 JST
最終更新エージェント: kiro (Kiro CLI) / セッション ID: sess_e51a7950-eb03-4540-b3c3-e1c12ed9f624
稼働 OS: Linux (WSL)
上流文書: `261206-backscratcher-rename-overview.md` (全体管理文書)、`261206-backscratcher-rename-discussion.md` (検討用 Markdown)、`261206-backscratcher-rename-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
下流文書: `261206-backscratcher-rename-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って作業 WBS の `← **CURRENT**` の項目から再開します。存在しない場合は、この文書を単体の最終仕様として扱い、作業の進行位置をユーザーに確認してください。承認されていない最終仕様に従って、対象成果物を変更してはなりません。
-->

# 261206 backscratcher 改名 最終仕様

ファイル名: `261206-backscratcher-rename-design.md`

## 目的と範囲

プロジェクト `remote-hands-mcp` を `backscratcher-mcp` に、製品とコマンド `remote-hands` を `backscratcher` に改名します。後方互換は残しません。旧名の別名、旧環境変数の読み替え、旧プロトコル名の受け入れは設けず、移行後のコード、スクリプト、スキル、文書、CI は、旧名に依存しません。

対象は次のとおりです。

- `origin/main` を基点とする追跡ファイル (`docs/prompts/` を除く) の内容と、ファイル名・ディレクトリ名
- GitHub リポジトリ `Hondarer/remote-hands-mcp` の名前
- 改名後の最初のリリース

対象外は次のとおりです。

| 対象外 | 扱い |
| --- | --- |
| `docs/prompts/` の記録 (`past/` の過去の記録と、本案件を含む `current/` の検討文書) | 置換しません。`past/` は `AGENTS.md` により更新しません。本案件の検討文書は、旧名を説明のために含みます。 |
| 既存のタグとリリース (`v20261030.0.0` から `v20261202.0.0`) | そのまま残します。添付物も旧名のままです。 |
| 利用者の環境に残る旧名の配置物 (`~/.local/bin/remote-hands`、`~/.local/state/remote-hands`、`/tmp/remote-hands-<UID>`、スキルが配置したディレクトリ、SSH 鍵、MCP の登録名) | コード、スキル、文書は新しい名前だけを扱い、検出や削除の手順は設けません。旧名との対応は、リリース ノートにだけ記載します。 |
| ローカル作業ディレクトリ `/home/user/remote-hands-mcp` とエージェント設定 (`~/.claude.json`、`~/.codex/config.toml` など) | 変更しません。変更の手順は、完了報告で案内します。 |

## 名前の変換規則

### 変換表

置換は大文字と小文字を区別し、上の行から順に適用します。ファイル名とディレクトリ名にも、同じ規則を適用します。

Table: 名前の変換表

| 順 | 現在 | 置換後 | 主な箇所 |
| --- | --- | --- | --- |
| 1 | `remote-hands-mcp` | `backscratcher-mcp` | リポジトリ名、Go のモジュール パス (`github.com/hondarer/backscratcher-mcp`)、URL、リリースのソース アーカイブ名 |
| 2 | `REMOTE_HANDS` | `BACKSCRATCHER` | 環境変数 (`REMOTE_HANDS_*`、テスト用を含む) |
| 3 | `remotehands` | `backscratcher` | 名前解決アダプター `libremotehands_dns-linux-<arch>.so` |
| 4 | `remote_hands` | `backscratcher` | `remote_hands_dns_adapter_v1`、制御要求の `remote_hands_session`、`id_remote_hands` |
| 5 | `RemoteHands` | `Backscratcher` | Go などの識別子 |
| 6 | `remoteHands` | `backscratcher` | 識別子 (`__remoteHandsRemoteDNS` など) |
| 7 | `remote-hands` | `backscratcher` | 実行ファイル名、`cmd/` のディレクトリ名、スキル名、状態ディレクトリ、一時ディレクトリ、MCP の `serverInfo.name`、通知名 `remote-hands/channel/*`、リソース URI `remote-hands://help/<topic>`、リリース アーカイブ名 |

> [!NOTE]
> `main` の `a5c5ecd` で、`docs/prompts/` を除く追跡ファイルを `git grep` した結果は、次のとおりです。すべてテキスト ファイルで、追跡されたバイナリ ファイルはありません。`backscratcher` と `Backscratcher` は、現在どの追跡ファイルにも現れません。

Table: 置換の規模

| 表記 | ファイル数 | 箇所数 |
| --- | --- | --- |
| `remote-hands-mcp` | 155 | 335 |
| `remote-hands` (`remote-hands-mcp` を含む) | 270 | 2,104 |
| `REMOTE_HANDS` | 67 | 292 |
| `remotehands` | 11 | 35 |
| `remote_hands` | 5 | 8 |
| `RemoteHands` | 4 | 5 |
| `remoteHands` | 7 | 30 |

### 改名するディレクトリ

Table: 改名するディレクトリ

| 現在 | 改名後 |
| --- | --- |
| `cmd/remote-hands/` | `cmd/backscratcher/` |
| `.agents/skills/remote-hands-cli/` | `.agents/skills/backscratcher-cli/` |
| `.agents/skills/remote-hands-code-server/` | `.agents/skills/backscratcher-code-server/` |
| `.agents/skills/remote-hands-coding-agents/` | `.agents/skills/backscratcher-coding-agents/` |
| `.agents/skills/remote-hands-connect/` | `.agents/skills/backscratcher-connect/` |
| `.agents/skills/remote-hands-vscode-remote-ssh/` | `.agents/skills/backscratcher-vscode-remote-ssh/` |

ファイル名に旧名を含むファイルは、上記のディレクトリ内のものだけです。ディレクトリ内のファイルの名前 (`remote_script_test.go` など) も、変換表のとおり変わります。

### 派生形の注意

- Go のモジュール パスは、小文字の `github.com/hondarer/...` です (GitHub 上の所有者名は `Hondarer`)。変換表の規則 1 は、この小文字の表記に適用します。
- 変換表の規則 3、4、6 は、いずれも `backscratcher` に置換されます。置換後に、同じスコープで識別子が衝突しないことは、`go build ./...` と `go vet ./...` で確認します。C 言語のアダプター (`internal/remotedns/assets/preload.c`) は、`make dns-lib` で確認します。
- 置換によって識別子や文字列が長くなるため、`gofmt` の整列が変わります。置換後に、`gofmt -w` を、変更した `.go` ファイルへ適用します。
- `.sh`、`.ps1`、`.mjs`、`.py`、`.env` は、置換後も ASCII だけで、LF です (`AGENTS.md`、CI の検査)。
- 実行権限 (`100755`) は、`git mv` と置換で保持します。
- `.agents/skills/remote-hands-connect/bin/` は、`.gitignore` に含まれるビルド成果物 (旧名 `host-shell-*` と `remote-hands-*` の古い実行ファイルを含む) で、追跡されません。ディレクトリの改名後に、`make skill-bin` で新しい名前のものを作り直します。古いものは、追跡ファイルではないため、旧名の検査の対象外です。

## 作業の手順

### 1. 作業ブランチ

1. `origin/main` を取得し、手元の `main` が `origin/main` と一致することを確認します。
2. 作業ブランチ `feature/rename-backscratcher` を作ります (決定: [LADR-004](261206-backscratcher-rename-lightadr.md#ladr-004-作業の進め方))。
3. 本案件の検討文書 (`docs/prompts/current/261206-backscratcher-rename-*`) と、BL-117 の継続作業の記録 (`docs/prompts/current/261206-wsl-auto-remediation-backlog.md`) の未コミットの変更を、**改名とは別の最初のコミット** として入れます (置換の対象外であることを、コミットの境界で明確にするため)。

### 2. ディレクトリの改名 (コミット 2)

`git mv` で、上記の 6 ディレクトリを改名します。このコミットは、改名だけを含みます (中間の状態は、ビルドできません。履歴で、改名を内容の変更から分けて追跡できるようにするためです)。

### 3. 内容の置換 (コミット 3)

1. 対象のファイルは、`git ls-files -z -- . ':!docs/prompts'` のうち、旧名を含むものです。
2. 変換表の規則 1 から 7 を、この順に、1 つのコマンドで適用します (`perl -pi -e 's/.../.../g; ...'` を使い、行の途中の置換と、LF を保つ)。
3. `gofmt -w` を、変更した `.go` ファイルに適用します。
4. `go.mod` のモジュール パスと、すべての `import` が、`github.com/hondarer/backscratcher-mcp` になっていることを確認します。
5. 置換後に、変換表の規則 1 から 7 に対応する旧名が、`docs/prompts/` を除く追跡ファイルとファイル名に残っていないことを確認します (検証の項目 1)。

### 4. 文書の整合

`docs/ja/` と `docs/en/` は、同じ規則で置換します。日本語版を正本とし、同じコミットで英語版にも反映する規則 (`AGENTS.md`) は、両方に同じ置換を適用することで満たします。置換後に、次の文書を読み、文として不自然な箇所がないか確認し、必要なら整えます。

- `README.md` の冒頭の説明と、インストールや取得の例 (リポジトリの URL、`go install` のパス、リリースの成果物名)
- `docs/ja/development.md` と `docs/en/development.md` の、リリースと配布物の節
- 各 `SKILL.md` の `name:` (スキルのディレクトリ名と一致すること)

`docs/ja/` と `docs/en/` に、改名の経緯や旧名との対応は書きません (`AGENTS.md` の文書規約: 文書は現在の仕様だけを書く。決定: [LADR-008](261206-backscratcher-rename-lightadr.md#ladr-008-旧名の記載を許す範囲))。

### 5. 検証 (PR の前)

すべて WSL で実行します。Go は、モジュール キャッシュのツールチェーン (Go 1.27.3) を、`GOTOOLCHAIN=local` と PATH の指定で使います。

Table: 検証の項目

| # | 検証 | 方法 |
| --- | --- | --- |
| 1 | 旧名が残っていない (内容) | `git grep -n -I -i -e 'remote-hands' -e 'remote_hands' -e 'remotehands' -e 'remote hands' -- . ':!docs/prompts'` の結果が 0 件 (大文字と小文字を区別しない) |
| 2 | 旧名が残っていない (ファイル名) | `git ls-files \| grep -i -e remote-hands -e remote_hands -e remotehands \| grep -v '^docs/prompts/'` の結果が 0 件 |
| 3 | 旧リポジトリの URL への依存がない | `git grep -n -i 'hondarer/remote-hands' -- . ':!docs/prompts'` の結果が 0 件 (検証 1 に含まれる。GitHub のリダイレクトに頼る記述がない) |
| 4 | ビルドと静的検査 | `go build ./...`、`go vet ./...`、`gofmt -l` (追跡された `.go`) が空 |
| 5 | テスト | `make test` (`go test ./...`)、`go test -race ./...` |
| 6 | 配布物 | `make dist` (全 OS・アーキテクチャーの実行ファイル `dist/backscratcher*`)、`make dns-lib` (名前解決アダプター `libbackscratcher_dns-linux-<arch>.so`)、`make skill-bin` |
| 7 | スキルのテスト | `node --test '.agents/skills/*/tests/*.test.mjs'`、`bash .agents/skills/backscratcher-code-server/tests/extensions.test.sh`、`.agents/skills/backscratcher-connect/tests/probe.test.sh`、`.agents/skills/backscratcher-vscode-remote-ssh/tests/scripts.test.sh` (開発ガイドの手順どおり、使い捨てのコンテナー (ローカルの Oracle Linux のイメージ) で実行する) |
| 8 | 文字コードと実行権限 | CI の検査と同じ条件 (BOM と CR がない、`.sh`、`.ps1`、`.mjs`、`.py`、`.env` が ASCII、`.agents/skills/*.sh` が `100755`) |
| 9 | パス長 | Unix ドメイン ソケットの既定のパス (`$XDG_RUNTIME_DIR/backscratcher/sessions/<名前>.sock`、`/tmp/backscratcher-<UID>/sessions/<名前>.sock`) の、最長の名前 (32 文字) と最大の UID での長さが、`maxSocketPath` (103) 以下であること。code-server のセッション用ソケットなど、旧名を含むパスの組み立ても同様に確認する。`internal/session` のテストが、上限を超える場合に失敗することも確認する |
| 10 | 接続の確認 | ローカル コンテナーに、`backscratcher` を配置し、`bridge` 経由のツール呼び出し (`tools/list` と 1 件以上のツール)、`backscratcher session start/call/stop`、`--remote-dns` (名前解決アダプター) が動くこと |
| 11 | ドキュメントのリンク | `go test ./internal/doclinks` が成功 |

> [!IMPORTANT]
> Windows と macOS は、WSL では確認できません。PR の CI (`windows-latest`、`macos-latest`、`skills-windows`) の結果で確認します。実機での確認は、含めません。

### 6. PR とマージ

1. 作業ブランチを `origin` へプッシュし、`gh pr create` で、`main` を基点とする PR を作成します。PR の本文には、破壊的変更であること、変換表、検証の結果を書きます。
2. PR の CI (すべてのジョブ) の結果を確認します。失敗があれば、マージせずに、原因を調べて、作業ブランチで直し、再実行します。直せない場合は、ユーザーへ報告します。
3. すべてのジョブが成功したら、ユーザーの個別のマージ指示を待たず、エージェントが `gh pr merge --merge` (マージ コミット) でマージします。マージ後に、ブランチは削除しません。
4. マージ後に、手元の `main` を `origin/main` へ早送りします。

### 7. GitHub リポジトリのリネーム

1. **実行直前に、対話でユーザーに確認します** (取り消しにくい操作で、リポジトリの URL が変わるため)。
2. 確認後に、`gh repo rename backscratcher-mcp --repo Hondarer/remote-hands-mcp --yes` を実行します (権限は `ADMIN`)。
3. 手元の `origin` を新しい URL (`https://github.com/Hondarer/backscratcher-mcp.git`) に変更し、`git fetch` で確認します (リダイレクトに頼らない)。
4. `gh repo view` で、新しい名前を確認します。Go のモジュール プロキシからの取得 (`go list -m github.com/hondarer/backscratcher-mcp@main`) を、既定の `GOPROXY` で確認します (`GOPROXY=direct` は、既知の別の問題 BL-127 のため対象外です)。

### 8. 新しいリリース

1. リネームの直後に作成します。リネームから公開までの間、`main` が参照する新しい名前のリリース成果物がまだ存在しないため、作業を続けて行い、この期間を短くします。
2. タグ名は `v<リリースの作成日 (JST)>.0.0` です。`gh release create` で、`--draft` と `--target main` を指定して、下書きを作ります。
3. リリース ノートは、英語と日本語を併記した手書きの破壊的変更の説明に、自動生成の What's Changed (`--generate-notes`) を続けます。手書きの説明には、次を含めます (旧名は、ここにだけ書きます。決定: [LADR-008](261206-backscratcher-rename-lightadr.md#ladr-008-旧名の記載を許す範囲))。
    - 旧名と新名の対応表 (リポジトリとモジュール パス、実行ファイル、環境変数の接頭辞、スキル名、状態ディレクトリと一時ディレクトリ、MCP の登録名、リリースの成果物名)
    - 旧版と新版を混在できないこと (プロトコル名、通知名、リソース URI が変わるため、接続元と接続先の `backscratcher` は同じ版にそろえる)
    - MCP サーバーの再登録と、環境変数の読み替えが必要なこと (読み替えの機能は、ないこと)
    - 旧名の配置物は、自動では削除されないこと
4. **公開の前に、下書きの内容を、ユーザーへ提示し、対話での確認と指示を受けます。**
5. 公開すると、`.github/workflows/release.yml` が、新しい名前の成果物 (`backscratcher-mcp-*-bin.zip`、`backscratcher-mcp-*-bin.tar.gz`) を、リリースへ添付します。添付の完了と、成果物に含まれる実行ファイルの名前を、`gh release view` で確認します。

### 9. 完了後の整理

1. BL-117 は、`261206-wsl-auto-remediation-backlog.md` の項目を、「対応済み」にします。
2. 本案件の残課題一覧は、未対処の項目があれば、作成します。ない場合は作成せず、完了報告で「残課題なし」と報告します。
3. 本案件の検討文書は、第 3 ゲートの承認後に、残課題一覧を確認します。未解決の項目がなければ、`docs/prompts/past/` へ移します。移動は、改名の PR とは別のコミットとし、作業ブランチと PR で、`main` へ入れます (マージは 6 と同じ方法です)。
4. ローカル作業ディレクトリ `/home/user/remote-hands-mcp` の名前の変更と、エージェント設定 (`~/.claude.json`、`~/.codex/config.toml` など) の MCP サーバーの登録の変更は、変更せず、手順を完了報告で案内します。

## 受入条件

1. 検証の項目 1 から 3 の結果が、0 件である。
2. 検証の項目 4 から 8 が、成功する (変更前と同じ数のテストが成功し、スキップが増えていない)。
3. 検証の項目 9 の、すべてのパスの長さが、上限以下である。
4. 検証の項目 10 で、`bridge`、`session`、`--remote-dns` が動く。
5. PR の CI のすべてのジョブが成功し、マージされている。
6. GitHub のリポジトリ名が `backscratcher-mcp` で、`origin` が新しい URL を指している。
7. 新しいリリースが公開され、成果物に新しい名前の実行ファイルが含まれている。
8. 旧名の文字列が現れる追跡ファイルは、`docs/prompts/` の記録だけである。

## 検証済みの範囲と未検証の範囲

| 項目 | 状態 | 方法と環境 |
| --- | --- | --- |
| 置換の漏れ、ビルド、テスト、配布物、スキルのテスト、パス長、接続の確認 | 検証済 | WSL2 (Linux 6.6.87.2-microsoft-standard-WSL2)、x86_64、Go 1.27.3、Node.js v24.21.0、podman のコンテナー (Oracle Linux 9)。`TestLogQueryGrepScansBack` は、この WSL では改名前から失敗し、CI で成功 |
| Windows と macOS での動作 | 検証済 (CI のみ) | PR #122 の CI (`windows-latest`、`macos-latest`、`skills-windows`) が成功。実機は未検証 |
| Linux arm64 の実行 | 未検証 | 改名前から未検証 (arm64 のビルドは、`make dist` で確認する) |
| リネームとリリースの公開 | 検証済 | リポジトリ名 `backscratcher-mcp`、旧 URL の `301` 転送、`go list -m` (既定の `GOPROXY`)、リリース `v20261207.0.0` の成果物 (`backscratcher-mcp-v20261207.0.0-bin.zip`、`.tar.gz`) に `backscratcher-*` と `libbackscratcher_dns-*` が含まれ、`backscratcher --version` が `v20261207.0.0` |

## 制限事項

- 後方互換はありません。旧版と新版を混在できません。
- 旧名の配置物 (実行ファイル、状態ディレクトリ、スキルの配置、SSH 鍵、MCP の登録名) は、自動では移行も削除もされません。
- 既存のタグとリリースの成果物は、旧名のままです。
- リネームの後、旧リポジトリの URL は、GitHub がリダイレクトしますが、このリポジトリのコード、文書、CI は、リダイレクトに依存しません。
