<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-17 19:36:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261217-backlog-iteration26-overview.md`、`261217-backlog-iteration26-discussion.md`、`261217-backlog-iteration26-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261217 残課題対策 26 最終仕様

ファイル名: `261217-backlog-iteration26-design.md`

## 1. 目的と範囲

`BL-063` として、接続先の agent host がクライアントの示すプロトコルの版を受け付けないときに、VS Code の画面に出る通知と、通知の操作から版の更新までの流れを、実機で確かめます ([LADR-001](261217-backlog-iteration26-lightadr.md#ladr-001-案件の起点と対象))。プログラムは変えず、結果を文書に反映します ([LADR-005](261217-backlog-iteration26-lightadr.md#ladr-005-結果の扱いとリリース))。

## 2. 環境

| 項目 | 内容 |
| --- | --- |
| 手元 | WSL2 (Oracle Linux 8.10) の Podman と `backscratcher` (`main` をビルドしたもの、作業用の場所に置く) |
| クライアント | Linux 版 VS Code 1.151.0 (commit `b0a88f1ae0e77a6c2f8c67a67ff4f514ab307a97`、tar.gz) を作業用の場所に展開し、専用の `--user-data-dir`・`--extensions-dir`、`"update.mode": "none"` で WSLg に表示 |
| 接続先 | イメージ `localhost/bs-ssh-e2e:ol10` (Oracle Linux 10、sshd 入り) のコンテナー |
| 固定する agent host の版 | 1.134.0 (commit `110a328ea54b42367b803ec53ee0bf52ef26b419`) |
| 作業用の場所 | 本セッションの一時ディレクトリの下の `it26/` |

Table: 環境

根拠は [LADR-003](261217-backlog-iteration26-lightadr.md#ladr-003-確認の環境) です。ふだん使いの Windows 版の VS Code、`~/.vscode-server`、`~/.ssh/config` は変えません (接続先の Host ブロックは作業用の SSH の設定ファイルに書き、クライアントの `remote.SSH.configFile` と、Agents ウィンドウが使う `ssh` の設定で指します。Agents ウィンドウが作業用の設定ファイルを使えない場合は、`~/.ssh/config` に印付きの Host ブロックを一時的に加え、後片付けで消します)。

## 3. 手順

### 3.1. 事前の確認 (本セッション)

1. 1.151.0 のソースで、クライアントが示すプロトコルの版 (`agentHostProtocolCompatibility.ts`) を確かめ、1.134.0 の agent host (`0.8.0`、minor まで一致する版だけを受け付ける) と合わないことを確かめます。合う場合は、合わない版を 1.134.0 以前で探し、見つからなければ第 5 章の「想定と違った場合」に進みます。
2. 1.134.0 の CLI に `agent host` の機能と、`VSCODE_CLI_INITIAL_AH_VERSION` による版の固定があることを確かめます。

### 3.2. 配置 (本セッション)

1. スキルの `fetch.sh` で、1.151.0 と 1.134.0 の配布物 (linux-x64) を取得して照合します。
2. 構成ごとにコンテナーを作り、`backscratcher` を置いてセッションで接続し、スキルの手順で両方の版を `place.sh` で置きます。
3. クライアントと同じ commit (1.151.0) のラッパー `code-<1.151.0>` の `VSCODE_CLI_INITIAL_AH_VERSION` を 1.134.0 の commit にして、agent host が 1.134.0 のサーバーを動かすようにします (先行の検証の「supervisor の版のずれ」と同じ方法)。
4. 鍵の登録 (`ssh-key.sh`、`authorize.sh`)、`start.sh` の起動、`forward_open` を行います。

### 3.3. 構成

| 構成 | 更新の取得先 | 方法 |
| --- | --- | --- |
| OFF | 届かない | クライアント経由 HTTP プロキシで更新の取得先を許可しない |
| ON | 届く | `--proxy-allow-host` に `update.code.visualstudio.com:443` と `vscode.download.prss.microsoft.com:443` を加える |

Table: 確認する構成

根拠は [LADR-004](261217-backlog-iteration26-lightadr.md#ladr-004-確認する構成) です。構成ごとにコンテナーを分け、片方の更新がもう片方に影響しないようにします。

### 3.4. 確認 (利用者と本セッション)

各構成で、次を行います。

1. 本セッションが、動いているサーバーの版、`Stable-*`、`lru.json`、agent host のログ (`Using initial agent host version override` の有無) を記録します。
2. 利用者が、クライアントの Agents ウィンドウから接続先に接続し、画面に出た通知 (文言、ボタン) を伝えます (画面のスクリーンショットを作業用の場所に保存してもらえれば、本セッションが読み取ります)。
3. 利用者が、通知の操作 (更新のボタンなど) を行い、その後の画面の状態を伝えます。
4. 本セッションが、10 秒後と 60 秒後のサーバーの版、`Stable-*`、`lru.json`、ログ、ON の構成では `proxy_status` の宛先、`status.sh` の出力と終了コードを記録します。
5. 利用者が接続し直し、そのときの画面の状態を伝えます。

## 4. 判定

- 通知が出て、操作の後に、OFF では版が変わらず (更新の失敗の表示があれば、その文言を記録)、ON では最新の stable に移ることを、記録に基づいて判定します。
- 文書には、確かめた環境 (クライアントと接続先の版、OS) と結果を書きます。

## 5. 想定と違った場合

通知が出ない、1.134.0 の固定が働かない、Agents ウィンドウから接続できないなどの場合は、確かめた範囲と観察した振る舞いを記録し、確かめられなかった点を文書の「未検証」に残して、`BL-063` を閉じます。原因を調べる追加の作業は行いません ([LADR-005](261217-backlog-iteration26-lightadr.md#ladr-005-結果の扱いとリリース))。

## 6. 文書の変更

日本語版を先に書き、同じコミットで英語版に反映します。

| 文書 | 内容 |
| --- | --- |
| `docs/ja/vscode-remote-ssh.md` | 検証済みの範囲の「クライアントの要求からの版の更新」の行の「VS Code の画面の通知は未検証」を、確かめた環境と結果に書き換える (別の行に分けてもよい)。通知から更新までの利用者の操作の説明が要る場合は、「版の固定」の節にも加える |
| `docs/en/vscode-remote-ssh.md` | 同じ |

Table: 文書の変更

## 7. 受入条件

1. 第 3.4 節の記録が、2 つの構成のそれぞれで取れていること (想定と違った場合は、確かめた範囲の記録)
2. 日本語版・英語版が結果と一致し、`AGENTS.md` の文書規約に適合していること (日付、確認者、経緯を書かない)
3. 文書の PR の GitHub Actions CI 全 14 ジョブが通過すること
4. コンテナー、作業用の場所、一時的に加えた SSH の設定が片付いていること
5. GitHub Release は発行しない

## 8. 進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映します。
- 作業は本セッションが直接行い、委譲しません ([LADR-002](261217-backlog-iteration26-lightadr.md#ladr-002-推進体制と役割の分担))。利用者の操作が要る時点で、操作の内容を示して依頼します。
- 文書の変更は 1 つの PR にし、CI 全 14 ジョブの通過を確認してから `main` へマージします。
- 並行の案件 (`261217-channel-compression`、`261217-default-read-only`) とは、変える文書が重なりません。

## 9. 知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| プロトコルの版が合わないときの画面の通知と、更新の操作の結果 | `docs/ja/vscode-remote-ssh.md` (英語版も) |
| 古い版の agent host を接続先に固定して通知を起こす試験の方法 | 本案件の記録 (文書には書かない) |

Table: 知見の反映計画
