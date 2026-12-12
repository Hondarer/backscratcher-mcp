<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-13 08:38:18 JST
最終更新エージェント: claude code (session_01KJc53TY7DWduPCcQpmDeZB)
稼働 OS: Linux (WSL)
上流文書: `261213-backlog-iteration10-overview.md` (全体管理文書)。削除されている場合があります。
下流文書: `261213-backlog-iteration10-lightadr.md` (簡易 ADR)、`261213-backlog-iteration10-design.md` (最終仕様)、`261213-backlog-iteration10-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。ユーザーが編集した最新版を読み直し、上流文書の全体管理文書が存在する場合は、その再開手順に従って作業 WBS の `← **CURRENT**` の項目から再開します。存在しない場合は、各 Q の **Status** から未回答と未解決の Q を特定し、扱いをユーザーに確認してください。この文書には Q&A の本文だけを置き、新しい Q は末尾へ追記します。作業 WBS、質問一覧、観点別の確認などの管理情報をこの文書へ追加しないでください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261213 残課題対策 10 検討

ファイル名: `261213-backlog-iteration10-discussion.md`

## 明確化のための確認項目

### Q-001 手元の SSH の設定と鍵の置き場所

**Status**

解決済み

**Question**

検証のために作る鍵、known_hosts、Host ブロックを、手元 (WSL の利用者 `user`) のどこに置きますか。

**Context**

- **経緯と背景**: 最初の案では、`HOME` を一時ディレクトリに変えて `ssh-key.sh` と VS Code を動かし、ユーザーの `~/.ssh` に触れない予定でした。事前の調査で、手元の OpenSSH 8.0p1 は `HOME` を見ず、`/etc/passwd` のホーム ディレクトリの `~/.ssh/config` を読み、`IdentityFile ~/.ssh/...` の `~` もそこに展開することがわかりました (`HOME` を変えた `ssh -v -G` で確認)。そのため、`HOME` を変える案は使えません。
- **手順の文書**: `ssh-key.sh key NAME` は `$HOME/.ssh/backscratcher-vscode-NAME_ed25519` (と `.pub`) を作ります。`ssh-key.sh trust` は `$HOME/.ssh/backscratcher-vscode-NAME_known_hosts` を作り、Host ブロックを表示します。`~/.ssh/config` への追加は利用者が行います (スクリプトは変えません)。
- **VS Code の側**: Remote - SSH 拡張機能は、設定 `remote.SSH.configFile` で、`~/.ssh/config` の代わりに使う設定ファイルを指定できます。VS Code の設定と拡張機能は `--user-data-dir` と `--extensions-dir` で一時ディレクトリに置けます。
- **各案の具体例**:

```text
案 A: 鍵と known_hosts は、ssh-key.sh のとおり本来の ~/.ssh に新しいファイルとして作る
      (backscratcher-vscode-NAME_ed25519、.pub、_known_hosts の 3 つ。既存のファイルは変えない)。
      Host ブロックは一時ディレクトリの設定ファイルに置き、VS Code の remote.SSH.configFile で指定する。
      ~/.ssh/config は変えない。検証の後に、作った 3 つのファイルを削除する
案 B: 鍵と known_hosts は案 A と同じ。Host ブロックを本来の ~/.ssh/config に一時的に追加し
      (文書の手順そのまま)、検証の後に取り除く
```

- **判断の影響**: A は `~/.ssh/config` を変えませんが、文書の手順 (Host ブロックを `~/.ssh/config` に足す) と、設定ファイルの場所だけが違います。Host ブロックの中身は `ssh-key.sh` の表示のままです。B は手順のとおりですが、ユーザーの `~/.ssh/config` を一時的に変えます。どちらも、`~/.ssh` に新しいファイルが一時的に 3 つできます。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) 鍵は本来の `~/.ssh` に作り、Host ブロックは一時ディレクトリの設定ファイルに置く (`~/.ssh/config` は変えない)
- [ ] B: Host ブロックを本来の `~/.ssh/config` に一時的に追加し、検証の後に取り除く
- [ ] E: その他 (下の欄に書いてください)
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: バックアップを取り、最終的に戻すのであれば方法は問わない。

回答者: Tetsuo Honda  
回答日時: 2026-12-13 08:06 JST (検討用 Markdown の保存の時刻)

**Assessment**

A (鍵は本来の `~/.ssh` に作り、Host ブロックは一時ディレクトリの設定ファイルに置く) が選ばれました。推奨と同じです。補足「バックアップを取り、最終的に戻すのであれば方法は問わない。」は、A と矛盾しません。補足の条件を満たすため、作業の前に `~/.ssh` のバックアップ (一時ディレクトリへの複製) を取り、検証の後に作ったファイルを削除して、`~/.ssh` がバックアップと一致することを確かめます。

**Recommendation**

推奨: A  
優先した基準: ユーザーの既存の設定ファイルを変えないことを、手順の文面との一致より優先しました。  
理由: 検証の対象は `ssh-key.sh` が作る鍵、known_hosts、Host ブロックの中身と、それを使う Linux の VS Code の接続です。Host ブロックをどのファイルに置くかは、`ssh` の `-F` (Remote - SSH の `remote.SSH.configFile`) で変わるだけで、中身の `~` の展開は同じです。

### Q-002 接続先

**Status**

解決済み

**Question**

検証の接続先に、どの環境を使いますか。

**Context**

- **経緯と背景**: 文書の検証済みの行 (手順の全体、既定の 3 時間の待ち時間など) は、Oracle Linux 9.8 または 10.2 のコンテナー (Podman、OpenSSH 9.9p1) で確かめています。前の確認 (M-01〜M-20) の接続先 m-ol9 は、Oracle Linux 9.8 のコンテナー (openssh-server、procps-ng、利用者 `bstest`) でした。
- **手元にあるもの**: イメージ `localhost/pr07-ol9` (Oracle Linux 9.8、OpenSSH 9.9p1、利用者 `bstest`、sshd を起動する) があります。今は動いているコンテナーはありません。
- **各案の具体例**:

```text
案 A: localhost/pr07-ol9 から新しいコンテナーを作る (Oracle Linux 9.8)。手元の 127.0.0.1 の空いたポートで sshd を
      公開し、WSL から ssh -T を経由して backscratcher session start で接続する。検証の後に削除する
案 B: Oracle Linux 10.2 のコンテナーを作る (localhost/bs-ssh-e2e:ol10 など)。それ以外は A と同じ
```

- **判断の影響**: 検証したいのは手元 (VS Code を動かすマシン) の側です。接続先の版は結果にほぼ影響しません。A は前の確認と同じ構成で、結果を比べやすくなります。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) `localhost/pr07-ol9` の Oracle Linux 9.8 のコンテナー
- [ ] B: Oracle Linux 10.2 のコンテナー
- [ ] E: その他 (下の欄に書いてください)
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 08:06 JST (検討用 Markdown の保存の時刻)

**Assessment**

A (`localhost/pr07-ol9` の Oracle Linux 9.8 のコンテナー) が選ばれました。推奨と同じです。補足はありません。

**Recommendation**

推奨: A  
優先した基準: 既存の検証と同じ構成で、比べやすいことを優先しました。  
理由: 前の確認の m-ol9 と同じ Oracle Linux 9.8 で、イメージが手元にあります。

### Q-003 接続の操作

**Status**

解決済み

**Question**

Linux の VS Code から接続先へ接続する操作 (手順 7) を、誰がどう行いますか。

**Context**

- **経緯と背景**: 手順 7 は、VS Code の「Remote-SSH: Connect to Host...」で `backscratcher-vscode-NAME` に接続します。同じ接続は、コマンド `code --remote ssh-remote+backscratcher-vscode-NAME /home/bstest` で、新しいウィンドウを開いて始めることもできます。どちらも Remote - SSH 拡張機能が `ssh` で接続します。
- **画面**: WSLg により、VS Code のウィンドウは Windows のデスクトップに開きます。接続先の OS を尋ねる表示は、設定 `remote.SSH.remotePlatform` を一時ディレクトリの設定に書いておけば出ません (文書の手順に記載があります)。
- **接続できたことの判定**: 接続先で `status.sh` を実行し、このスキルの VS Code Server のプロセスが動いていること、セッションに印 (`BACKSCRATCHER_VSCODE_SKILL=1`) があることを確かめます。これはエージェントが行えます。
- **各案の具体例**:

```text
案 A: エージェントが code --remote で起動し、接続先の status.sh とプロセスで判定する。ウィンドウはデスクトップに開くが、
      ユーザーの操作は求めない (確かめたい場合は、ウィンドウの左下の表示を見られる)
案 B: エージェントが VS Code を起動し、ユーザーがウィンドウで「Remote-SSH: Connect to Host...」を操作して接続する。
      判定は A と同じ
```

- **判断の影響**: A はユーザーの手を借りずに進みますが、コマンド パレットの操作そのものは通りません。B は手順の文面どおりですが、ユーザーの操作の時間が要ります。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) エージェントが `code --remote` で接続し、接続先で判定する
- [ ] B: ユーザーが VS Code のウィンドウで「Remote-SSH: Connect to Host...」を操作する
- [ ] E: その他 (下の欄に書いてください)
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 08:06 JST (検討用 Markdown の保存の時刻)

**Assessment**

A (エージェントが `code --remote` で接続し、接続先で判定する) が選ばれました。推奨と同じです。補足はありません。

**Recommendation**

推奨: A  
優先した基準: ユーザーの手を借りずに進められることを優先しました。  
理由: 未検証の点は、Linux の VS Code が `ssh-key.sh` の鍵と Host ブロックで接続できるかです。コマンド パレットと `code --remote` は、どちらも同じ Remote - SSH 拡張機能の接続の処理を通ります。

### Q-004 通す手順の範囲

**Status**

解決済み

**Question**

スキルの手順 1〜8 のうち、どこまでを Linux の VS Code で通しますか。

**Context**

- **経緯と背景**: 文書の「`ssh-key.sh`」の行は「自動試験でのみ確認。Linux と macOS の VS Code では未検証」です。手順の全体は、WSL2 (エージェント) と Windows の VS Code、または `ssh` での代替で確かめています。`fetch.sh` (WSL) は検証済です。
- **手順の中で Linux の VS Code が関わる所**: 手順 2 (`code --version` で commit を確かめる)、手順 5 (`ssh-key.sh key` と `trust`)、手順 7 (接続)、手順 8 (`cleanup.sh`) の前の利用です。手順 3 (`fetch.sh`) は、その commit の配布物を取得します。
- **各案の具体例**:

```text
案 A: 手順 1〜8 をすべて通す (Linux の VS Code の commit で fetch.sh、place.sh、ssh-key.sh、authorize.sh、start.sh、
      接続、status.sh、cleanup.sh)
案 B: 鍵と接続の部分だけ (手順 5〜7)。配置 (手順 3、4) は、同じ commit (Windows の VS Code と同じ c1c08d4…) の
      配布物で手早く済ませ、結果の判定には含めない
```

- **判断の影響**: A は 1 回で手順の全体を Linux の VS Code で確かめたことになり、文書の行に書く方法が明確です。時間は B より少し長くなります (配布物の取得は数分)。B は短く済みますが、行の方法の欄に「鍵と接続の部分」と範囲を書く必要があります。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) 手順 1〜8 をすべて通す
- [ ] B: 鍵と接続の部分 (手順 5〜7) だけを判定する
- [ ] E: その他 (下の欄に書いてください)
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 08:06 JST (検討用 Markdown の保存の時刻)

**Assessment**

A (手順 1〜8 をすべて通す) が選ばれました。推奨と同じです。補足はありません。

**Recommendation**

推奨: A  
優先した基準: 文書に書く検証の範囲が明確になることを優先しました。  
理由: 追加の時間は数分で、手順の全体を Linux の VS Code で通したと書けます。

### Q-005 文書の行の書き方

**Status**

解決済み

**Question**

Linux で確かめた後、文書の検証済みの範囲の「`ssh-key.sh`」の行をどう書きますか。

**Context**

- **経緯と背景**: 今の行は `| ssh-key.sh | 未検証 | 自動試験でのみ確認。Linux と macOS の VS Code では未検証 |` です。macOS は前の案件 (`261211-backlog-iteration8`) で検証の対象外として閉じ、行は変えないことになっています。AGENTS.md の規則で、状態の欄は「検証済」か「未検証」だけです。
- **前例**: 同じ表で、`fetch.sh` は「`fetch.sh` (WSL)」(検証済) と「`fetch.sh` (macOS)」(未検証) の 2 行に分けています。
- **各案の具体例**:

```text
案 A: 2 行に分ける
  | `ssh-key.sh` (Linux) | 検証済 | WSL2 (Oracle Linux 8.10、WSLg) の VS Code 1.150.0 (x64) と Remote - SSH 拡張機能から、
                                    Oracle Linux 9.8 のコンテナーへ、作った鍵と Host ブロックで接続 ... |
  | `ssh-key.sh` (macOS) | 未検証 | 自動試験でのみ確認 |
案 B: 1 行のまま状態は未検証にし、方法と環境の欄に Linux の結果を書く
  | `ssh-key.sh` | 未検証 | Linux は WSL2 の VS Code 1.150.0 で確認。macOS の VS Code では未検証 |
```

- **判断の影響**: A は Linux の結果が状態の欄に出ます。B は、確かめた Linux も「未検証」の行に入るため、読み手が状態の欄だけで判断できません。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) 「`ssh-key.sh` (Linux)」(検証済) と「`ssh-key.sh` (macOS)」(未検証) の 2 行に分ける
- [ ] B: 1 行のまま未検証にし、方法と環境の欄に Linux の結果を書く
- [ ] E: その他 (下の欄に書いてください)
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 08:06 JST (検討用 Markdown の保存の時刻)

**Assessment**

A (「`ssh-key.sh` (Linux)」(検証済) と「`ssh-key.sh` (macOS)」(未検証) の 2 行に分ける) が選ばれました。推奨と同じです。補足はありません。

**Recommendation**

推奨: A  
優先した基準: 同じ表の書き方 (`fetch.sh` の前例) にそろえることを優先しました。  
理由: 状態の欄だけで、Linux が検証済、macOS が未検証と読めます。

### Q-006 リリース

**Status**

解決済み

**Question**

この案件の後に、リリースを作りますか。

**Context**

- **経緯と背景**: この案件で変える見込みは、文書 (`docs/ja/vscode-remote-ssh.md`、`docs/en/vscode-remote-ssh.md`) の行だけです。スキルのスクリプトとバイナリーは変わりません。検証の中でスクリプトの不具合が見つかった場合は、作業を止めて新しい Q で直すかを確かめます。
- **各案の具体例**:

```text
案 A: リリースを作らない (文書は main で読める)。スクリプトを直すことになった場合は、そのときの Q で決める
案 B: 文書だけの変更でも、リリース (vYYYYMMDD.N.N) を作る
```

- **判断の影響**: A は手間がかかりません。B はリリース ノートに文書の更新だけが載ります。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) リリースを作らない
- [ ] B: リリースを作る
- [ ] E: その他 (下の欄に書いてください)
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 08:06 JST (検討用 Markdown の保存の時刻)

**Assessment**

A (リリースを作らない) が選ばれました。推奨と同じです。補足はありません。

**Recommendation**

推奨: A  
優先した基準: 利用者に届く変化がないものに手間をかけないことを優先しました。  
理由: バイナリーとスクリプトが変わらないため、リリースで利用者に届く変化がありません。

### Q-007 判定 5 の更新時刻の変化の扱い

**Status**

解決済み

**Question**

最終仕様の判定 5 (`~/.config/Code` と `~/.vscode-server` が作業の前と同じ) で、ファイルの更新時刻だけが変わっていた結果を、判定を満たしたものとして扱いますか。

**Context**

- **経緯と背景**: 作業の前 (08:15 ごろの一覧) と後片付けの後 (08:19 ごろの一覧) で、`~/.config/Code` と `~/.vscode-server` の全 8817 件のパスと大きさを比べました。パスと大きさはすべて一致し、`~/.config/Code` (5 件) は更新時刻も一致しました。`~/.vscode-server` では、次の 5 件の更新時刻だけが変わっていました。
    - `data/User/workspaceStorage/*/vscode.lock` の 3 件: 後で 20 秒ごとに更新されることを確かめました (動いている Windows の VS Code のウィンドウが、WSL の接続で定期的に書くもの)。
    - `data/User/globalStorage/agent-host-storage.json` と、その親のディレクトリ: 作業を始める前の 08:13:35 にも更新されており、大きさは変わっていません (549 バイト)。中身は表示していません。
- **作業との関係**: Linux 版の VS Code はポータブル モードで動かし、`VSCODE_*` の環境変数を外して起動しました。作業 4.1 で、外す前の 1 回だけ、拡張機能の導入と一覧の表示が Windows の VS Code の WSL 接続に渡されましたが、導入は拒否されました。上の 5 件の更新時刻 (08:18:36、08:19:06 など) は、この 1 回 (08:16 ごろ) と時刻が合いません。
- **各案の具体例**:

```text
案 A: 判定 5 を満たしたものとして扱う。理由 (パスと大きさが一致し、変わったのは動いている Windows の VS Code が
      定期的に書く 5 件の更新時刻だけ) を反映と検証の記録に書く
案 B: 満たしていないものとして扱い、原因をさらに調べる (agent-host-storage.json の中身の比較など)
```

- **判断の影響**: A で作業を進められます。B は、ユーザーの VS Code の内部のファイルの中身を読む必要があります。

**Answer**

選択方式: 単一選択

- [x] A: (推奨) 判定 5 を満たしたものとして扱う
- [ ] B: 満たしていないものとして扱い、原因をさらに調べる
- [ ] E: その他 (下の欄に書いてください)
- [ ] X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足:

回答者: Tetsuo Honda  
回答日時: 2026-12-13 08:37 JST (検討用 Markdown の保存の時刻)

**Assessment**

A (判定 5 を満たしたものとして扱う) が選ばれました。推奨と同じです。補足はありません。判定 5 は満たしたものとし、理由 (パスと大きさが一致し、変わったのは動いている Windows の VS Code が定期的に書く 5 件の更新時刻だけ) を全体管理文書の反映と検証の記録に書きます。比較に使った一覧 2 件は削除しました。

**Recommendation**

推奨: A  
優先した基準: 判定 5 の目的 (検証がユーザーの手元の VS Code の環境を変えないこと) を、文面の厳密さより優先しました。  
理由: 増えたファイル、消えたファイル、大きさの変わったファイルはありません。変わった更新時刻は、動いている Windows の VS Code の定期的な書き込みで説明でき、作業の操作と時刻が合いません。
