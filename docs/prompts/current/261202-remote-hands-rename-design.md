<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-02 07:35:00 JST
最終更新エージェント: kiro (Kiro CLI) / セッション ID: sess_53d7b694-2e8f-47a4-9d03-85114a0f93cb
稼働 OS: Linux (WSL)
上流文書: `261202-remote-hands-rename-overview.md` (全体管理文書)、`261202-remote-hands-rename-discussion.md` (検討用 Markdown)、`261202-remote-hands-rename-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
下流文書: `261202-remote-hands-rename-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って作業 WBS の `← **CURRENT**` の項目から再開します。存在しない場合は、この文書を単体の最終仕様として扱い、作業の進行位置をユーザーに確認してください。
-->

# 261202 remote-hands 改名 最終仕様

## 目的と範囲

リポジトリ `host-shell-mcp` と製品 `host-shell` を、`remote-hands-mcp` と `remote-hands` に改名します。後方互換は残しません。旧名の別名、旧環境変数の読み替え、旧プロトコル名の受け入れは設けません。

対象は次のとおりです。

- `origin/main` のコミット `5023d36` を基点とする追跡ファイルの内容と、ファイル名・ディレクトリ名
- GitHub リポジトリ `Hondarer/host-shell-mcp` の名前
- 改名後の最初のリリース

次のものは対象外です。

| 対象外 | 扱い |
|---|---|
| `docs/prompts/past/` の作業記録 | 当時の名前のまま残します。AGENTS.md の「記録はスナップショットであり更新しない」に従います。 |
| 本案件の検討文書 (`docs/prompts/current/261202-remote-hands-rename-*`) | 旧名を説明のために含むため、置換しません。 |
| 利用者の環境に残る旧名の配置物 (`~/.local/bin/host-shell`、`~/.local/state/host-shell`、`/tmp/host-shell-<UID>`、スキルが配置したディレクトリ、SSH 鍵、MCP 登録名) | コード、スキル、文書は新しい名前だけを扱い、検出や削除の手順は設けません。旧名との対応はリリース ノートにだけ記載します。 |
| ローカル作業ディレクトリ `/home/user/host-shell-mcp` とエージェント設定 (`~/.claude.json`、`~/.codex/config.toml`、`~/.gemini/antigravity-cli/settings.json`) | 変更しません。変更手順を完了報告で案内します。 |
| 既存のタグとリリース (`v20261030.0.0` から `v20261129.0.0`) | そのまま残します。添付物も旧名のままです。 |

## 名前の変換規則

### 変換表

置換は大文字と小文字を区別し、上の行から順に適用します。最後の行は、それより前の行で置換されなかった `host-shell` をすべて置換します (`host-shell-mcp` もこの行で `remote-hands-mcp` になります)。

| 順 | 現在 | 置換後 | 主な箇所 |
|---|---|---|---|
| 1 | `HOST_SHELL` | `REMOTE_HANDS` | 環境変数 (`HOST_SHELL_SESSION_DIR`、`HOST_SHELL_SSH`、`HOST_SHELL_DNS_LIBRARY` など、テスト用を含む 61 種類) |
| 2 | `hostshell` | `remotehands` | 名前解決アダプター `libhostshell_dns-linux-<arch>.so`、配置名 `libhostshell_dns.so` |
| 3 | `host_shell` | `remote_hands` | `host_shell_dns_adapter_v1`、`host_shell_session`、`id_host_shell` |
| 4 | `HostShell` | `RemoteHands` | `applyHostShellRemoteDNS` など |
| 5 | `hostShell` | `remoteHands` | `__hostShellRemoteDNS`、`hostShellInitCode`、`hostShellInitOk` など |
| 6 | `host-shell` | `remote-hands` | 実行ファイル名、`cmd/`、スキル名、Go モジュール パス、一時ディレクトリと状態ディレクトリ、MCP の `serverInfo.name`、通知名 `host-shell/channel/*`、リソース URI `host-shell://help/<topic>`、リリース アーカイブ名、GitHub の URL |

Table: 名前の変換表

> [!NOTE]
> `origin/main` (`5023d36`) で旧名の前後に英数字が続く箇所を検査し、別の単語の一部として旧名を含む箇所がないことを確認済みです (`\nhost-shell` のようなエスケープ列の直後は該当しません)。`git grep -I` で、旧名を含む追跡ファイルはすべてテキスト ファイルであることも確認済みです。

### 改名するディレクトリ

ファイル名に旧名を含むものはなく、改名するのは次の 6 ディレクトリです。

| 現在 | 改名後 |
|---|---|
| `cmd/host-shell/` | `cmd/remote-hands/` |
| `.agents/skills/host-shell-cli/` | `.agents/skills/remote-hands-cli/` |
| `.agents/skills/host-shell-code-server/` | `.agents/skills/remote-hands-code-server/` |
| `.agents/skills/host-shell-coding-agents/` | `.agents/skills/remote-hands-coding-agents/` |
| `.agents/skills/host-shell-connect/` | `.agents/skills/remote-hands-connect/` |
| `.agents/skills/host-shell-vscode-remote-ssh/` | `.agents/skills/remote-hands-vscode-remote-ssh/` |

Table: 改名するディレクトリ

### 置換の規模

`origin/main` (`5023d36`) で、対象外を除いて集計した値です。

| 表記 | ファイル数 | 箇所数 |
|---|---|---|
| `host-shell` | 207 | 2,469 |
| `HOST_SHELL` | 55 | 291 |
| `hostshell` | 11 | 38 |
| `host_shell` | 5 | 8 |
| `hostShell` | 7 | 37 |
| `HostShell` | 3 | 4 |

Table: 置換の規模

いずれかの表記を含むファイルは 211 件です。主な内訳は `internal/` 139 件、`.agents/skills/` 27 件、`docs/ja/` と `docs/en/` 各 15 件、`cmd/host-shell/` 5 件、`.github/workflows/` 3 件です。ほかに `go.mod`、`Makefile`、`.gitignore`、`README.md`、`docs/README.md`、`AGENTS.md` が対象です。

## 作業手順

### 作業の基点とブランチ

```bash
git fetch origin
git switch main
git merge --ff-only origin/main
git switch -c feature/rename-remote-hands
```

本案件の検討文書 (未追跡) は作業ツリーに残したままにし、改名のコミットには含めません。

### コミットの構成

PR はマージ コミットでマージするため、作業ブランチのコミットがそのまま `main` に残ります。`git log --follow` でファイルの改名履歴をたどれるよう、ディレクトリの改名と内容の置換を別のコミットにします。

| 順 | コミット | 内容 |
|---|---|---|
| 1 | `rename: move host-shell directories to remote-hands` | 6 ディレクトリの `git mv` だけ。このコミット単体ではビルドできません。 |
| 2 | `rename: replace host-shell with remote-hands` | 変換表による内容の置換と、`gofmt` による整形。 |
| 3 以降 | 必要な場合のみ | 検証で見つかった問題の修正。 |

Table: コミットの構成

### ディレクトリの改名

`git mv` で改名します。Git のモードは保たれるため、スキルの `.sh` は 100755 のままです (CI の検査対象)。

### 内容の置換

追跡ファイルのうち対象外を除いたものに、変換表を順に適用します。

```bash
git ls-files -z -- . ':!docs/prompts/past' ':!docs/prompts/current/261202-remote-hands-rename-*' \
  | xargs -0 grep -lZ -e HOST_SHELL -e hostshell -e host_shell -e HostShell -e hostShell -e host-shell \
  | xargs -0 sed -i \
      -e 's/HOST_SHELL/REMOTE_HANDS/g' \
      -e 's/hostshell/remotehands/g' \
      -e 's/host_shell/remote_hands/g' \
      -e 's/HostShell/RemoteHands/g' \
      -e 's/hostShell/remoteHands/g' \
      -e 's/host-shell/remote-hands/g'
gofmt -w cmd internal
```

置換の後、文書の英文と和文を読み直し、名前の長さが変わったことによる表の崩れや、冠詞・助詞の不自然さがないかを確認します。`docs/ja/` を先に確認し、同じ修正を `docs/en/` に反映します。

> [!NOTE]
> `remote-hands` は `host-shell` より 2 文字長くなります。Go のコードは `gofmt` で整形し、Markdown の表は列の幅に依存しないため、整形以外の手直しは不要と見込んでいます。

## 正本への反映

改名後の名前は、置換によって正本 (`docs/ja/`、`docs/en/`、`README.md`、`docs/README.md`、`AGENTS.md`、各 `SKILL.md`、コードのコメント) にそのまま反映されます。旧名、改名の経緯、旧名の配置物の扱いは正本に書きません。正本に追加する知見はありません。

## 検証

### 自動テスト

| 項目 | コマンド | 合格の基準 |
|---|---|---|
| 旧名の検査 (内容) | `git grep -nI -e HOST_SHELL -e hostshell -e host_shell -e HostShell -e hostShell -e host-shell -- . ':!docs/prompts/past' ':!docs/prompts/current/261202-remote-hands-rename-*'` | 出力が 0 行 |
| 旧名の検査 (パス) | `git ls-files \| grep -E 'host-shell\|hostshell\|host_shell'` から `docs/prompts/` 配下を除いたもの | 出力が 0 行 |
| 静的検査 | `make vet` | 成功 |
| 単体テスト | `make test` | 成功 (環境による既存のスキップは許容) |
| クロス ビルド | `make dist` | `dist/remote-hands-<os>-<arch>` の 6 ファイルと `.agents/skills/remote-hands-connect/bin/` が生成される |
| 名前解決アダプター | `make dns-lib` | `dist/libremotehands_dns-linux-amd64.so` が生成される |
| スキルのテスト | `node --test .agents/skills/remote-hands-code-server/tests/*.test.mjs`、`sh .agents/skills/remote-hands-vscode-remote-ssh/tests/scripts.test.sh`、`sh .agents/skills/remote-hands-connect/tests/probe.test.sh` | 成功 |
| CI | PR の `test (ubuntu-latest)`、`test (windows-latest)`、`test (macos-latest)`、`dns-lib (amd64)`、`dns-lib (arm64)`、`build` | すべて成功。`build` のアーティファクト名が `remote-hands-<sha>` |

Table: 自動テスト

ビルドは AGENTS.md に従い `make build` か `make dist` で行い、リポジトリの直下に実行ファイルを出力しません。

### ローカル コンテナーでの接続確認

既存のイメージ `docker.io/library/oraclelinux:9` を使い、Linux の接続先を模擬します。

1. コンテナーを起動し、`dist/remote-hands-linux-amd64` を `/tmp/remote-hands-0/remote-hands` に、`dist/libremotehands_dns-linux-amd64.so` を同じディレクトリに置きます。
2. 初期化応答: `printf '<initialize リクエスト>\n' | podman exec -i <コンテナー> /tmp/remote-hands-0/remote-hands --mcp --finish-on-eof` が `"serverInfo":{"name":"remote-hands"` を含む 1 行を返すこと。
3. CLI セッション: `dist/remote-hands session start --detach -- podman exec -i <コンテナー> /tmp/remote-hands-0/remote-hands --mcp` の後、`remote-hands tools` がツール一覧を返し、`remote-hands call exec_run command='uname -a'` が接続先の結果を返すこと。セッションのソケットが新しい名前のディレクトリ (`/tmp/remote-hands-<UID>` または `$XDG_RUNTIME_DIR/remote-hands`) に作られること。
4. 名前解決の中継: `--remote-dns` を付けたセッションで、接続先の環境に `REMOTE_HANDS_DNS_SOCKET` と `REMOTE_HANDS_DNS_LIBRARY` が設定され、`libremotehands_dns.so` が読み込まれ、接続元で解決できる名前を接続先から解決できること (`getent hosts <名前>`)。
5. `remote-hands session stop` でセッションを止め、コンテナーを削除します。

手順 2 から 4 の具体的なオプションは、改名後の `docs/ja/cli-without-mcp.md` と `docs/ja/remote-dns.md` の手順に従います。

## GitHub の作業

### PR とマージ

1. `git push -u origin feature/rename-remote-hands` の後、`gh pr create` で PR を作成します。題名は `Rename host-shell to remote-hands` とし、本文に変換表と対象外を記載します。
2. CI の結果を確認し、失敗した場合は作業ブランチで修正します。
3. ユーザーが対話でマージを指示した後、`gh pr merge <番号> --merge` でマージします。

### リポジトリのリネーム

マージの完了を確認した後、実行直前に対話で確認してから実行します。

```bash
gh repo rename remote-hands-mcp -R Hondarer/host-shell-mcp --yes
git remote set-url origin https://github.com/Hondarer/remote-hands-mcp.git
```

リポジトリの説明とトピックには旧名が含まれないため、変更しません。

リネームの後、次のことを確認します。

| 確認内容 | 方法 | 合格の基準 |
|---|---|---|
| 新しい名前 | `gh repo view Hondarer/remote-hands-mcp --json name` | `remote-hands-mcp` |
| 旧 URL のリダイレクト | `curl -sI https://github.com/Hondarer/host-shell-mcp` | `301` で新 URL へ転送 |
| リモートの参照 | `git ls-remote origin main` | `main` のコミットが返る |
| Go モジュール パス | `GOPROXY=direct go list -m github.com/hondarer/remote-hands-mcp@main` (モジュールの外の一時ディレクトリで実行) | 解決できる |

Table: リネーム後の確認

## リリース

### タグ名

`v<リリースの作成日 (JST)>.0.0` とします (2026-12-02 に作成する場合は `v20261202.0.0`)。同じ日に既存のタグがある場合はマイナーを上げます。

### 作成と公開

1. 自動生成の変更一覧を取得します: `gh api repos/Hondarer/remote-hands-mcp/releases/generate-notes -f tag_name=<タグ> -f target_commitish=main -f previous_tag_name=v20261129.0.0 --jq .body`
2. 下記のリリース ノートの後に 1 の内容を続け、下書きを作成します: `gh release create <タグ> --draft --target main --title <タグ> --notes-file <ファイル>`
3. ユーザーが GitHub 上で下書きを確認し、対話で公開を指示した後、`gh release edit <タグ> --draft=false` で公開します。
4. `release.yml` の実行完了を待ち、添付物が `remote-hands-mcp-<タグ>-bin.zip` と `remote-hands-mcp-<タグ>-bin.tar.gz` の 2 つであることを確認します。

> [!NOTE]
> `release.yml` の古い添付物を削除する処理は、置換後は `remote-hands-mcp-*-bin.*` だけを対象にします。既存のリリースを編集すると、そのタグのコミットの `release.yml` で再ビルドされるため、既存のリリースの旧名の添付物は影響を受けません。

### リリース ノート

````markdown
[English](#english) | [日本語](#日本語)

## English

### Breaking change: host-shell is now remote-hands

The project is renamed, and the old names are no longer accepted.

| Before | After |
|---|---|
| Repository `Hondarer/host-shell-mcp` | `Hondarer/remote-hands-mcp` (the old URL redirects) |
| Go module `github.com/hondarer/host-shell-mcp` | `github.com/hondarer/remote-hands-mcp` |
| Command `host-shell` | `remote-hands` |
| Skills `host-shell-connect`, `host-shell-cli`, `host-shell-code-server`, `host-shell-coding-agents`, `host-shell-vscode-remote-ssh` | `remote-hands-connect`, `remote-hands-cli`, `remote-hands-code-server`, `remote-hands-coding-agents`, `remote-hands-vscode-remote-ssh` |
| Environment variables `HOST_SHELL_*` | `REMOTE_HANDS_*` |
| Remote DNS adapter `libhostshell_dns-linux-<arch>.so` | `libremotehands_dns-linux-<arch>.so` |
| Runtime directories `/tmp/host-shell-<UID>`, `~/.local/state/host-shell`, `~/.local/share/host-shell-*`, `~/.config/host-shell-*` | `/tmp/remote-hands-<UID>`, `~/.local/state/remote-hands`, `~/.local/share/remote-hands-*`, `~/.config/remote-hands-*` |
| MCP help resources `host-shell://help/<topic>` | `remote-hands://help/<topic>` |

To upgrade:

- Update the bridge side and every target together. An old `host-shell` and a new `remote-hands` cannot be combined, because the channel notifications were renamed.
- Re-register the MCP server under the new command (for example `remote-hands` instead of `host-shell`), and reinstall the skills under their new names.
- Rename any `HOST_SHELL_*` variables in your scripts and shell profiles.
- Files placed under the old names are not removed. Delete them yourself when they are no longer used (for example `~/.local/bin/host-shell`, `~/.local/state/host-shell`, `~/.local/share/host-shell-code-server`, `~/.local/share/host-shell-vscode-remote-ssh`, and `~/.ssh/host-shell-vscode-*`).

## 日本語

### 破壊的変更: host-shell は remote-hands に改名しました

プロジェクトの名前を変更しました。旧名は使えません。

| 変更前 | 変更後 |
|---|---|
| リポジトリ `Hondarer/host-shell-mcp` | `Hondarer/remote-hands-mcp` (旧 URL は転送されます) |
| Go モジュール `github.com/hondarer/host-shell-mcp` | `github.com/hondarer/remote-hands-mcp` |
| コマンド `host-shell` | `remote-hands` |
| スキル `host-shell-connect`、`host-shell-cli`、`host-shell-code-server`、`host-shell-coding-agents`、`host-shell-vscode-remote-ssh` | `remote-hands-connect`、`remote-hands-cli`、`remote-hands-code-server`、`remote-hands-coding-agents`、`remote-hands-vscode-remote-ssh` |
| 環境変数 `HOST_SHELL_*` | `REMOTE_HANDS_*` |
| 名前解決アダプター `libhostshell_dns-linux-<arch>.so` | `libremotehands_dns-linux-<arch>.so` |
| 実行時のディレクトリ `/tmp/host-shell-<UID>`、`~/.local/state/host-shell`、`~/.local/share/host-shell-*`、`~/.config/host-shell-*` | `/tmp/remote-hands-<UID>`、`~/.local/state/remote-hands`、`~/.local/share/remote-hands-*`、`~/.config/remote-hands-*` |
| MCP のヘルプ リソース `host-shell://help/<topic>` | `remote-hands://help/<topic>` |

移行の手順:

- bridge 側とすべての接続先を同時に更新してください。チャネルの通知名が変わったため、旧 `host-shell` と新 `remote-hands` は組み合わせて使えません。
- MCP サーバーを新しいコマンドで登録し直し (`host-shell` を `remote-hands` に置き換え)、スキルを新しい名前で入れ直してください。
- スクリプトやシェルの設定にある `HOST_SHELL_*` の変数名を変更してください。
- 旧名で配置されたファイルは削除されません。不要になったら手動で削除してください (例: `~/.local/bin/host-shell`、`~/.local/state/host-shell`、`~/.local/share/host-shell-code-server`、`~/.local/share/host-shell-vscode-remote-ssh`、`~/.ssh/host-shell-vscode-*`)。

<自動生成の What's Changed と Full Changelog>
````

## 完了報告で案内する事項

ローカル作業ディレクトリとエージェント設定は変更しないため、完了報告で次の手順を案内します。

- ディレクトリの改名: `mv /home/user/host-shell-mcp /home/user/remote-hands-mcp` (実行中のエージェントのセッションを終了してから)
- 改名後、各エージェントで新しいパスを信頼し直すか、設定のパスを書き換える (`~/.claude.json`、`~/.codex/config.toml`、`~/.gemini/antigravity-cli/settings.json`)
- 手元の MCP 登録とスキルを新しい名前で登録し直す

## 受入条件

1. 旧名の検査 (内容とパス) の出力が 0 行です。
2. `make vet`、`make test`、`make dist`、`make dns-lib`、スキルのテストが成功します。
3. ローカル コンテナーでの接続確認の手順 2 から 4 が、すべて期待どおりに動作します。
4. PR の CI がすべて成功し、PR がマージ コミットで `main` に入っています。
5. GitHub リポジトリが `Hondarer/remote-hands-mcp` になり、リネーム後の確認がすべて合格しています。
6. 新しいリリースが公開され、添付物が新しい名前の 2 ファイルです。
7. 対象外のもの (`docs/prompts/past/`、既存のタグとリリース、ローカル作業ディレクトリ、エージェント設定) が変更されていません。
