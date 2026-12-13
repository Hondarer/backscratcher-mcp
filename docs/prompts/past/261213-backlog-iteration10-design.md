<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-13 08:08:52 JST
最終更新エージェント: claude code (session_01KJc53TY7DWduPCcQpmDeZB)
稼働 OS: Linux (WSL)
上流文書: `261213-backlog-iteration10-overview.md` (全体管理文書)、`261213-backlog-iteration10-discussion.md` (検討用 Markdown)、`261213-backlog-iteration10-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261213 残課題対策 10 最終仕様

ファイル名: `261213-backlog-iteration10-design.md`

この文書は、Linux の VS Code での VS Code Remote - SSH スキル (`.agents/skills/backscratcher-vscode-remote-ssh/`) の検証と、その結果の文書への反映の最終仕様です。第 1 章は目的と範囲、第 2 章は検証の環境、第 3 章は手順、第 4 章は判定、第 5 章は後片付け、第 6 章は文書の変更、第 7 章は進め方、第 8 章は知見の反映計画、第 9 章は残課題一覧の扱い、第 10 章は設計の選択です。

確認で決まっていない細部のうち、既存の手順や規約から選べるものは、この文書が選んだ内容を「設計の選択」と書き、第 10 章に一覧にしています。`S` は作業用の一時ディレクトリ `/tmp/claude-1000/s/434937684142/scratchpad/it10` を指します。

## 1. 目的と範囲

- Linux の VS Code (Remote - SSH 拡張機能) が、`ssh-key.sh` で作った鍵、known_hosts、Host ブロックで、スキルの内側の `sshd` に接続できることを確かめます。
- スキルの手順 1〜8 (`SKILL.md` の 1〜5 と 9 の終了) を、Linux の VS Code の commit ですべて通します。
- 文書 `docs/ja/vscode-remote-ssh.md` と `docs/en/vscode-remote-ssh.md` の検証済みの範囲の「`ssh-key.sh`」の行を、結果に合わせて書き換えます。
- スキルのスクリプトとバイナリーは変えません。検証で不具合が見つかった場合は、作業を止め、直すかを新しい Q で確かめます。
- macOS の VS Code は対象外です (未検証のまま)。

## 2. 検証の環境

### 2.1. 手元 (VS Code を動かすマシン)

| 項目 | 内容 |
| --- | --- |
| OS | WSL2 の Oracle Linux 8.10 (glibc 2.28)、OpenSSH 8.0p1 |
| VS Code | `update.code.visualstudio.com` の linux-x64 の tar.gz (1.150.0、commit `c1c08d4bc39acf595a956a93846b9cd257d466af`) を `S/vscode/` に展開したもの。ポータブル モード (展開したフォルダーの `data/`) で動かし、設定、拡張機能、`argv.json` をそこに置く |
| 画面 | WSLg (ウィンドウは Windows のデスクトップに開く) |
| 拡張機能 | Remote - SSH (`ms-vscode-remote.remote-ssh`) を `code --install-extension` でポータブルの `data/` に入れる。版は記録する |
| VS Code の設定 | `data/user-data/User/settings.json` に、`remote.SSH.configFile` (`S/ssh_config`)、`remote.SSH.remotePlatform` (`{"backscratcher-vscode-it10": "linux"}`)、`update.mode` (`none`) を書く |
| エージェント | 同じ WSL2。`backscratcher` は `main` のコードから `S/bin/backscratcher` に作る |

Table: 手元の環境

### 2.2. 手元のファイルの扱い

- 作業の前に、`~/.ssh` を `S/ssh-backup/` に複製します (`cp -a`)。中身は表示しません。
- `ssh-key.sh` は本来の `HOME` で実行し、`~/.ssh/backscratcher-vscode-it10_ed25519`、`.pub`、`_known_hosts` を作ります。
- `ssh-key.sh trust` が表示した Host ブロックは、そのまま `S/ssh_config` に書きます。`~/.ssh/config` は変えません。
- 後片付けで作った 3 つのファイルを削除し、`diff -rq ~/.ssh S/ssh-backup` で差がないことを確かめます。
- `~/.config/Code` と `~/.vscode-server` (Windows の VS Code が使うもの) は使いません。作業の前と後で、ファイルの一覧と更新時刻が変わらないことを確かめます。

### 2.3. 接続先

| 項目 | 内容 |
| --- | --- |
| コンテナー | `localhost/pr07-ol9` (Oracle Linux 9.8、OpenSSH 9.9p1) から作る `bs-it10-ol9`。システムの `sshd` を `127.0.0.1` の空いたポートで公開する |
| 利用者 | `bstest` |
| 経路 | 手元の `ssh -T` (`S` に置いた使い捨ての鍵と known_hosts) で `bstest` に接続し、コンテナーに置いた `backscratcher` を `--mcp --permit-forward-local` で起動する |
| セッション | `backscratcher session start --detach --forward-local-allow-host '127.0.0.1:2222' -- ssh -T ... --mcp --permit-forward-local`。ツールは `backscratcher call` で呼ぶ |

Table: 接続先

## 3. 手順

`NAME` は `it10`、`LISTEN_PORT` は 42222 (使われていれば空いたポート) とします。手順の番号は文書 (`docs/ja/vscode-remote-ssh.md` の「手順の概要」) のものです。

1. **前提の確認**: `sys_get_info` と `exec_run` で、`linux`、`amd64`、`sshd`、`ssh-keygen`、`ps`、glibc を確かめます。`permit_forward_local` が `true` であることを確かめます。
2. **commit の確認**: `S/vscode/bin/code --version` の 2 行目を使います。
3. **取得**: `fetch.sh COMMIT x64 S/packages` で取得します。
4. **配置**: `SKILL.md` の手順 3 のとおり、ディレクトリを作り、`transfer_push` で送り、`place.sh` で配置し、配布物を削除します。
5. **鍵の登録**: `ssh-key.sh key it10`、`authorize.sh add`、`ssh-key.sh trust it10 LISTEN_PORT bstest "<host key>"` を実行し、Host ブロックを `S/ssh_config` に書きます。
6. **開始**: `job_start` で `start.sh` を起動し、`job_read` で `Server listening on 127.0.0.1 port` を待ち、`forward_open` で `LISTEN_PORT` を `127.0.0.1:2222` へ転送します。
7. **接続**: `S/vscode/bin/code --remote ssh-remote+backscratcher-vscode-it10 /home/bstest` で接続し、`status.sh` を実行します。
8. **終了**: VS Code のウィンドウを閉じ (VS Code のプロセスを止める)、`cleanup.sh` を実行し、`forward_close` と `job_stop` をします。

> [!NOTE]
> Linux の VS Code のプロセスを止めるときは、エージェントが起動したプロセス (`S/vscode/` の `code`) だけを止めます。Windows の VS Code と、WSL の `~/.vscode-server` のプロセスには触れません。

## 4. 判定 (受入条件)

次をすべて満たしたとき、Linux の VS Code での `ssh-key.sh` を検証済とします。

1. 手順 7 で、`status.sh` が終了コード 0 で終わり、`running server: Stable-c1c08d4bc39acf595a956a93846b9cd257d466af` を示し、`WARNING:` がない。
2. 接続先で、このスキルの VS Code Server のプロセスの `/proc/<PID>/environ` に `BACKSCRATCHER_VSCODE_SKILL=1` がある。
3. 接続した `sshd` のログ (`job_read` の出力) に、`ssh-key.sh` で作った鍵 (`ED25519` の公開鍵の指紋) での認証の受け入れがある。
4. 手順 8 の `cleanup.sh` の後に、このスキルの VS Code のプロセスが 0 件で、`status.sh` が終了コード 0 で終わる。
5. 後片付けの後に、`~/.ssh` がバックアップと一致し、`~/.config/Code` と `~/.vscode-server` が作業の前と同じである。
6. 文書の行が第 6 章のとおりで、`go test ./internal/doclinks`、`make check-encoding check-modes`、CI の全ジョブが成功する。

判定 1〜4 のいずれかを満たさない場合は、作業を止め、結果と原因の調査を示して、扱いを新しい Q で確かめます。

## 5. 後片付け

- VS Code のプロセス (エージェントが起動したもの) を止め、`S/vscode/` を削除します。
- `bs-it10-ol9` のコンテナーを止めて削除します。イメージ `localhost/pr07-ol9` は残します。
- セッション (`backscratcher session stop`) を止めます。
- `~/.ssh/backscratcher-vscode-it10_ed25519`、`.pub`、`_known_hosts` を削除し、第 2.2 節のとおりに確かめてから、`S/ssh-backup/` を削除します。
- `S/` の残り (配布物、設定、鍵、バイナリー) を削除します。

## 6. 文書の変更

`docs/ja/vscode-remote-ssh.md` の検証済みの範囲の表で、「`ssh-key.sh`」の行を次の 2 行に置き換えます。英語版も同じコミットで同じ内容にします。拡張機能の版と細部は、検証の結果で埋めます。

```markdown
| `ssh-key.sh` (Linux) | 検証済 | WSL2 (Oracle Linux 8.10、OpenSSH 8.0p1) の VS Code 1.150.0 (x64、WSLg で表示) と Remote - SSH 拡張機能 <版> から、Oracle Linux 9.8 のコンテナー (Podman、OpenSSH 9.9p1) へ、手順 1〜8 で接続。`ssh-key.sh` で作った鍵と known_hosts、表示された Host ブロック (VS Code の `remote.SSH.configFile` で指定した設定ファイルに置いた) で接続し、`status.sh` が版の固定を示すこと、`cleanup.sh` で止まることを確認 |
| `ssh-key.sh` (macOS) | 未検証 | 自動試験でのみ確認 |
```

```markdown
| `ssh-key.sh` (Linux) | Verified | Connected from VS Code 1.150.0 (x64, shown through WSLg) with the Remote - SSH extension <version> on WSL2 (Oracle Linux 8.10, OpenSSH 8.0p1) to an Oracle Linux 9.8 container (Podman, OpenSSH 9.9p1), following steps 1-8. Connected with the key and known_hosts created by `ssh-key.sh` and the printed Host block (placed in a configuration file set with the VS Code setting `remote.SSH.configFile`); `status.sh` showed the pinned version and `cleanup.sh` stopped the server |
| `ssh-key.sh` (macOS) | Unverified | Checked by automated tests only |
```

## 7. 進め方

- 検証、文書の変更、コミット、Pull Request、マージはまとめ役 (claude code) が行います。委譲はしません。
- 文書の変更は 1 つの Pull Request (PR-01) にし、CI の全ジョブの成功を確かめてからマージします。
- 記録 (この案件の文書と、対策元の残課題一覧) は PR #270 で更新し、案件の終わりにマージします。
- リリースは作りません。

## 8. 知見の反映計画

| 反映先 | 内容 |
| --- | --- |
| `docs/ja/vscode-remote-ssh.md` (と英語版) の検証済みの範囲 | 第 6 章の 2 行 |

Table: 知見の反映計画

OpenSSH が `HOME` を見ずに `/etc/passwd` のホーム ディレクトリの設定を読むことは、検証の環境づくりの事情であり、スキルの利用者の手順には影響しないため、文書には書きません。

## 9. 残課題一覧の扱い

- この案件の残課題一覧 (`261213-backlog-iteration10-backlog.md`) は、見送りの決定や範囲外の気付きが生じた時点で作ります。作業がすべて終わった後に、全体を再構築します。
- 対策元の BL-192 (`261212-backlog-iteration9-backlog.md`) は、この文書を作った時点で「対応中」にし、PR-01 のマージの後に「対応済」にします。

## 10. 設計の選択

| 番号 | 内容 | 理由 |
| --- | --- | --- |
| 1 | VS Code をポータブル モード (展開したフォルダーの `data/`) で動かす | 設定、拡張機能、`argv.json` がすべて一時ディレクトリに入り、`~/.config/Code` と `~/.vscode` に書かないため |
| 2 | `NAME` を `it10`、`LISTEN_PORT` を 42222 (使われていれば空いたポート) にする | 文書の既定値で、検証の名前が後片付けで見分けやすいため |
| 3 | `backscratcher` は `main` のコードから一時ディレクトリに作る | スキルの文書の検証は `main` の状態に対して行うため。リポジトリの直下に実行ファイルを作らないため |
| 4 | 接続先のシステムの `sshd` への接続には、一時ディレクトリの使い捨ての鍵を使う | ユーザーの `~/.ssh` に、`ssh-key.sh` が作るもの以外のファイルを増やさないため |
| 5 | `update.mode` を `none` にする | 検証の途中で VS Code が更新を取得して commit が変わらないようにするため |
| 6 | 判定 3 で、`sshd` のログの鍵の指紋を `ssh-key.sh key` の鍵と照らし合わせる | 接続が `ssh-key.sh` の鍵で行われたこと (ほかの鍵や設定でないこと) を確かめるため |

Table: 設計の選択
