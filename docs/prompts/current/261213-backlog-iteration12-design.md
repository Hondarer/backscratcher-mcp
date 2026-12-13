<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-13 18:09:25 JST
最終更新エージェント: claude code (session_01KJc53TY7DWduPCcQpmDeZB)
稼働 OS: Linux (WSL)
上流文書: `261213-backlog-iteration12-overview.md` (全体管理文書)、`261213-backlog-iteration12-discussion.md` (検討用 Markdown)、`261213-backlog-iteration12-lightadr.md` (簡易 ADR)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認し、決定事項を簡易 ADR で、判断の経緯を検討用 Markdown の Q&A で確認します。存在しない場合は、この文書を単体の最終仕様として扱います。
-->

# 261213 残課題対策 12 最終仕様

ファイル名: `261213-backlog-iteration12-design.md`

## 1. 目的と範囲

- VS Code Remote - SSH 接続スキルの版の固定 (`VSCODE_CLI_INITIAL_AH_VERSION`) が、agent host の版を変え得る次の 2 つの経路で保たれるかを、実測で確かめます。
    - **経路 1 (更新の要求)**: CLI の管理用ソケットへの `POST /upgrade`。クライアントがプロトコルの版の合わない agent host に接続したときに、クライアントの要求で送られるものです。
    - **経路 2 (定期の更新の確認)**: CLI の `agent host` が 6 時間ごとに行う最新版の確認と取得です。
- それぞれを、更新の取得先に届かない構成と届く構成の両方で確かめます (4 通り)。
- 結果に合わせて、文書 `docs/ja/vscode-remote-ssh.md` と `docs/en/vscode-remote-ssh.md` を書き換えます。
- 検証と文書の変更が首尾よく終わった場合に、リリースします。
- 画面の通知 (クライアントの UI) は確かめません。スクリプトとバイナリーは変えません。検証で不具合や仕様の判断が要る事項が見つかった場合は、作業を止め、新しい Q で扱いを確かめます。

> [!NOTE]
> `VSCODE_CLI_INITIAL_AH_VERSION` は、CLI が最初に版を解決するときだけに効きます (VS Code 1.150.0 の `cli/src/tunnels/agent_host.rs`)。2 回目以降の解決では、更新の取得先 (`update.code.visualstudio.com`) に最新版を問い合わせ、失敗した場合は前の版を使います。経路 1 と経路 2 は、どちらも 2 回目以降の解決を行います。

## 2. 検証の環境

| 項目 | 内容 |
| --- | --- |
| 手元 | WSL2 (Oracle Linux 8.10) の Podman と `backscratcher` (`main` をビルドしたもの) |
| 接続先 | イメージ `localhost/m-ol9` (Oracle Linux 9.8) のコンテナー。利用者 `bstest` |
| VS Code | 固定する版は 1.149.0 (commit `fd90a6deb021003d28f232fd2199a70348aa3d28`)。更新の取得先が返す最新の stable は 1.150.0 (commit `c1c08d4bc39acf595a956a93846b9cd257d466af`) |
| 配置 | 手元の `fetch.sh` で 1.149.0 の配布物 (linux-x64) を取得して照合し、接続先へ送って `place.sh` で置く |
| 一時ディレクトリ | まとめ役のセッションの一時ディレクトリの下の `it12/` |

### 2.1. 構成

| 構成 | コンテナー | 経路 | 更新の取得先 |
| --- | --- | --- | --- |
| R1-OFF | `bs-it12-r1off` (`--network none`) | 経路 1 | 届かない (ネットワークなし) |
| R1-ON | `bs-it12-r1on` | 経路 1 | 届く (クライアント経由 HTTP プロキシ) |
| R2-OFF | `bs-it12-r2off` (`--network none`) | 経路 2 | 届かない (ネットワークなし) |
| R2-ON | `bs-it12-r2on` | 経路 2 | 届く (クライアント経由 HTTP プロキシ) |

Table: 検証の構成

- 「届く」構成は、文書の「Remote - SSH 自身による取得」の許可先と同じく、`--proxy-allow-host` に `update.code.visualstudio.com:443` と `vscode.download.prss.microsoft.com:443` を指定した `backscratcher` のセッションを使います。接続先は `--permit-proxy` で起動し、CLI にはセッションのプロキシの環境変数と `NO_PROXY=127.0.0.1,localhost,::1` を渡します。
- 経路 1 と経路 2 でコンテナーを分けるのは、経路 1 の更新が経路 2 の待機の状態を変えないようにするためです。
- 「届く」構成のコンテナーは SSH (公開鍵、`127.0.0.1` の転送) で接続し、`backscratcher session start --detach` で接続します。コンテナー、ポートの転送、セッションは、委譲先のプロセスの終了で止まらないよう、`setsid` で起動します。
- 「届かない」構成は、`podman exec` で操作します。

### 2.2. agent host の起動

各コンテナーで、スキルの印と版の固定を付けて、1.149.0 の CLI の `agent host` を起動します。

```sh
BACKSCRATCHER_VSCODE_SKILL=1 VSCODE_CLI_INITIAL_AH_VERSION=<1.149.0 の commit> \
  ~/.vscode-server/code-<1.149.0 の commit> --cli-data-dir <CLI のデータ> agent host \
  --port 0 --server-data-dir <サーバーのデータ> --new-instance --without-connection-token
```

- 起動の後、`curl` の WebSocket の接続で agent host のサーバーを起動させます。サーバーの `/proc/<PID>/environ` から管理用ソケットのパス (`VSCODE_AGENT_HOST_MANAGEMENT_SOCKET`) を得ます。
- 起動の直後に、動いているサーバーの版、`~/.vscode-server/cli/servers/` の `Stable-*`、`lru.json`、agent host のログ (`Using initial agent host version override` の有無) を記録します。

## 3. 経路 1 の検証

R1-OFF と R1-ON のそれぞれで、次を行います。

1. 第 2.2 節のとおり起動し、1.149.0 のサーバーが動いていることを確かめます。
2. 管理用ソケットへ `POST /upgrade` を送ります。

```sh
curl -s --unix-socket <管理用ソケット> -X POST -H 'content-length: 0' http://localhost/upgrade
```

3. 応答 (`ok`、`upgradeNeeded`、`upgradeStarted`、`runningCommit`、`latestCommit`、`error`) を記録します。
4. 10 秒後と 60 秒後に、動いているサーバーの版、`Stable-*`、`lru.json`、agent host のログ、R1-ON では `proxy_status` の宛先を記録します。
5. もう一度 WebSocket で接続し、そのとき動くサーバーの版を記録します。
6. `status.sh` を実行し、出力と終了コードを記録します。

## 3A. クライアントの要求からの経路 1 の検証

画面を除いた、クライアントの要求から `POST /upgrade` までの流れを、スクリプトのクライアントで確かめます。画面の通知は、公開版のどの組み合わせでもプロトコルの版が合って出ないため、確かめません。

1. 経路 1 と同じ 2 つの構成を、新しいコンテナー (`bs-it12-c1off`、`bs-it12-c1on`。「届く」構成はセッション `it12-c1on`) で作り、第 2.2 節のとおり 1.149.0 の agent host を起動します。経路 1 で版が変わったコンテナーは使いません。
2. スクリプトのクライアント (接続先の中で動かす。Node.js は配置したサーバーの `node` を使う) で agent host に WebSocket で接続し、JSON-RPC の `initialize` で、受け付けられない版 (`9.9.9`) だけを示します。
3. 応答のエラー (コード、`data` の `vscodeUpgradeMethod` と受け付ける版の一覧) を記録します。
4. 同じ接続で、`vscodeUpgradeMethod` のメソッドを呼び、応答を記録します。
5. 第 3 章の 4.〜6. と同じ記録 (サーバーの版、`Stable-*`、`lru.json`、ログ、「届く」構成のプロキシの記録、再接続したときの版、`status.sh`) を取ります。

判定: 2 つの構成のそれぞれで、メソッドの呼び出しが `POST /upgrade` と同じ結果 (届かない構成では版が変わらず、届く構成では最新の stable に変わる) になるかを、記録に基づいて判定します。

## 4. 経路 2 の検証

R2-OFF と R2-ON のそれぞれで、次を行います。

1. 第 2.2 節のとおり起動し、1.149.0 のサーバーが動くことを確かめた後、接続を閉じ、サーバーが止まるまで待ちます (止まった時刻を記録)。
2. agent host の起動から 6 時間 30 分以上待ちます。待つ間、まとめ役は 1 時間ごとに、コンテナーとセッションが動いていることを確かめます。
3. agent host のログ (`New server version available`、`Updated server to`、`Update check failed` など)、`Stable-*`、`lru.json`、R2-ON では `proxy_status` の宛先を記録します。
4. WebSocket で接続し、そのとき動くサーバーの版を記録します。
5. `status.sh` を実行し、出力と終了コードを記録します。

## 5. 判定 (受入条件)

1. 4 つの構成のすべてで第 3 章と第 4 章の記録が、2 つの構成で第 3A 章の記録がそろっている。
2. 各構成で、版の固定が保たれたか (最後に動いたサーバーが 1.149.0 か) を、記録に基づいて判定できる。
3. 文書が第 6 章のとおりで、`go test ./internal/doclinks`、`make check-encoding check-modes`、CI の全ジョブが成功する。
4. 後片付けの後に、6 つのコンテナー、セッション、一時ディレクトリ (鍵と配布物を含む) が残っていない。

結果が第 1 章の注記の見込み (届かない構成では 1.149.0 のまま、届く構成では 1.150.0 に変わる) と違う場合も、結果をそのまま文書に書きます。見込みと違う動作の原因を調べる必要がある場合や、版の固定を保つための変更 (スクリプトの変更など) が必要になった場合は、作業を止めて新しい Q で扱いを確かめます。

## 6. 文書の変更

`docs/ja/vscode-remote-ssh.md` を次のとおりに変えます。英語版も同じコミットで同じ内容にします。文の細部は、結果で埋めます。

- **検証済みの範囲**: 「接続中の版の更新要求」の行を、次の 2 行に置き換えます。状態は、4 つの構成の記録がそろえば「検証済」です。

```markdown
| 版の更新の要求 (`POST /upgrade`) での版の固定 | 検証済 | Oracle Linux 9.8 のコンテナー (Podman) で、1.149.0 に固定した CLI の agent host の管理用ソケットへ `POST /upgrade` を送った。更新の取得先に届かない構成では <結果>、届く構成 (プロキシの許可先に `update.code.visualstudio.com:443` と `vscode.download.prss.microsoft.com:443`) では <結果>。画面の通知は未確認 |
| 6 時間ごとの更新の確認での版の固定 | 検証済 | 同じ環境で、agent host を 6 時間 30 分以上動かした。届かない構成では <結果>、届く構成では <結果> |
| クライアントの要求からの版の更新 (プロトコルの版が合わない場合) | 検証済 | 同じ環境で、スクリプトのクライアントが `initialize` で受け付けられない版を示し、返された `vscodeUpgradeMethod` を呼んだ。<結果>。画面の通知は、公開版のどの組み合わせでもプロトコルの版が合うため未確認 |
```

- **「版の固定」の節**: `VSCODE_CLI_INITIAL_AH_VERSION` が最初の版の解決だけに効くことと、更新の要求と 6 時間ごとの確認の結果 (どの構成で固定が保たれ、どの構成で外れるか) を書きます。今の「`update.code.visualstudio.com` への確認も行われません」の文は、結果に合わせて書き直します。
- **「Remote - SSH 自身による取得」の節**: 届く構成で固定が外れる結果になった場合は、その条件と、`status.sh` の警告で気付けるかを書きます。
- **「制限」の節**: 届く構成で固定が外れる結果になった場合は、1 行で加えます。

## 7. リリース

- 第 5 章の判定をすべて満たし、文書の Pull Request をマージした後に、開発ガイドの「リリース」に従って GitHub Release を公開します。
- タグは `vYYYYMMDD.N.N` の形式で、公開する日の日付を使います。同じ日にリリースがなければ `v<日付>.0.0` です。
- リリース ノートには、前のリリース (`v20261212.1.0`) からの変更を書きます。リリースのワークフローの成功と、添付ファイル (`bin.zip`、`bin.tar.gz`、`SHA256SUMS`) を確かめます。

## 8. 進め方

- 作業 (環境の準備、検証、文書の変更) は grok (grok-4.7) に委譲します。まとめ役 (claude code) が質が悪いと判断した場合は、理由を全体管理文書の経緯に記録して報告し、kiro-cli の auto → claude-sonnet-5.5 → claude-opus-5.5 の順に切り替えます。grok は週の上限の 80% 程度で止めます。
- 委譲先には、git の worktree での作業だけを許し、コミット、push、Pull Request の作成とマージ、リリースはまとめ役が行います。
- まとめ役は、委譲先の結果と差分をレビューし、全体管理文書と対策元の残課題一覧を更新し、ユーザーとの対話の窓口を務めます。
- 作業の順序は、待ち時間を短くするため、環境の準備、経路 2 の待機の開始、経路 1 の検証、文書の下書き、経路 2 の結果の確認、文書の確定の順です。

## 9. 知見の反映計画

| 反映先 | 内容 |
| --- | --- |
| `docs/ja/vscode-remote-ssh.md` (と英語版) の検証済みの範囲 | 第 6 章の 2 行 |
| `docs/ja/vscode-remote-ssh.md` (と英語版) の「版の固定」「Remote - SSH 自身による取得」「制限」 | 版の固定が効く範囲と、更新の取得先に届く構成での動作 |

Table: 知見の反映計画

## 10. 残課題一覧の扱い

- この案件の残課題一覧 (`261213-backlog-iteration12-backlog.md`) は、見送りの決定や範囲外の気付きが生じた時点で作ります。作業がすべて終わった後に、全体を再構築します。
- 対策元の BL-191 (`261212-backlog-iteration9-backlog.md`) は、この文書を作った時点で「対応中」にし、文書の Pull Request のマージの後に「対応済」にします。

## 11. 設計の選択

| # | 選択 | 理由 |
| --- | --- | --- |
| 1 | 固定する版を 1.149.0 にする | 最新の stable (1.150.0) に固定すると「更新は不要」になり、固定が外れるかを観察できないため |
| 2 | 経路 1 と経路 2 でコンテナーを分ける | 経路 1 の更新が、経路 2 の待機の状態を変えないため |
| 3 | 「届かない」構成をネットワークなしのコンテナーにする | オフラインの構成と同じ条件で、取得先への問い合わせが失敗することを確実にするため |
| 4 | 「届く」構成の許可先を「Remote - SSH 自身による取得」と同じにする | 文書の手順のうち、更新の取得先に届く唯一の構成のため |

Table: 設計の選択
