<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-13 08:38:18 JST
最終更新エージェント: claude code (session_01KJc53TY7DWduPCcQpmDeZB)
稼働 OS: Linux (WSL)
上流文書: `261213-backlog-iteration10-overview.md` (全体管理文書)、`261213-backlog-iteration10-discussion.md` (検討用 Markdown)。いずれも削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。存在しない場合は、この文書を単体の決定事項の記録として扱います。この文書は正式な ADR ではありません。正式な ADR への転記はユーザーが必要時に行うため、エージェントは依頼なしに転記や正式な ADR の作成・更新を行わないでください。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。
-->

# 261213 残課題対策 10 簡易 ADR

ファイル名: `261213-backlog-iteration10-lightadr.md`

この文書は、検討で得られた事実、ユーザーの選択とコメント、およびそれらに基づく決定事項を、決定 1 件ごとにまとめた簡易 ADR (Architecture Decision Record: 設計判断の記録) です。正式な ADR ではなく、対案の比較や決定の影響の評価は記載していません。  
各決定の「決定」は、方針が変わるたびに書き換え、常に最新の決定だけを示します。変更の推移は「経緯」に時系列で記録します。

## 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-案件の母体と検証の環境) | 案件の母体と検証の環境 | 2026-12-13 | 対話での指示 |
| [LADR-002](#ladr-002-検証の進め方) | 検証の進め方 | 2026-12-13 | Q-001〜Q-004、Q-007 |
| [LADR-003](#ladr-003-文書の行の書き方) | 文書の行の書き方 | 2026-12-13 | Q-005 |
| [LADR-004](#ladr-004-リリース) | リリース | 2026-12-13 | Q-006 |

## LADR-001 案件の母体と検証の環境

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

前の案件 `261212-backlog-iteration9` の残課題 BL-192 (M-07 の Linux) は、Linux の VS Code を動かすマシンがないため、`ssh-key.sh` による接続が確かめられていませんでした。ユーザーから、WSL に VS Code を一時的に導入すれば対応できないかの問い合わせがありました。

### 得られた事実

- WSLg が使え (`DISPLAY=:0`、`WAYLAND_DISPLAY=wayland-0`)、Linux のアプリのウィンドウを Windows のデスクトップに表示できます。
- `update.code.visualstudio.com` の Linux 版の VS Code (linux-x64 の tar.gz、1.150.0、commit `c1c08d4bc39acf595a956a93846b9cd257d466af`) を作業用の一時ディレクトリに展開すると、Oracle Linux 8.10 (glibc 2.28) で `code --version` が動き、`ldd` で足りないライブラリはありませんでした。commit は Windows の VS Code と同じです。
- 手元の OpenSSH 8.0p1 は、環境変数 `HOME` を変えても、`/etc/passwd` のホーム ディレクトリの `~/.ssh/config` を読みます (`ssh -v -G` で確認)。

### 決定

- この案件の母体は、BL-192 (M-07 の Linux) の 1 件です。BL-191 と BL-193 は対象外です。
- Linux の VS Code として、WSL2 (Oracle Linux 8.10) に Linux 版の VS Code を作業用の一時ディレクトリに展開して使い、WSLg で表示します。システムへの導入 (`dnf`) はしません。
- 手元の SSH の設定の扱い、接続先、操作、範囲、文書の書き方、リリースは、検討用 Markdown の Q で決めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 07:39 より前 (受領の時刻は取得していない。調査の開始後に最初に取得した時刻が 07:39) | 対話での指示 (Tetsuo Honda) | エージェントの案 (BL-192 を新しい案件にし、Linux 版の VS Code を一時ディレクトリに入れて WSL で確かめる) で進める | 問い「BL-192 は、WSL に VS Code を一時的に導入すれば対応できないか」への回答の後に「進めましょう」 | 新規に決定 (母体は BL-192、WSL の Linux 版の VS Code を一時ディレクトリで使う) |

## LADR-002 検証の進め方

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

WSL の Linux 版の VS Code で BL-192 を確かめるにあたり、手元の SSH の設定の扱い、接続先、接続の操作、通す手順の範囲を決める必要がありました。

### 得られた事実

- 手元の OpenSSH 8.0p1 は、`HOME` を変えても、`/etc/passwd` のホーム ディレクトリの `~/.ssh/config` を読み、`~` もそこに展開します (`ssh -v -G` で確認)。
- 検証の前と後で、`~/.config/Code` と `~/.vscode-server` の 8817 件のパスと大きさは一致しました。`~/.vscode-server` の 5 件 (`vscode.lock` の 3 件と `agent-host-storage.json`、その親のディレクトリ) の更新時刻だけが変わり、`vscode.lock` は 20 秒ごとに更新されることを確かめました。
- `ssh-key.sh` は `$HOME/.ssh` に鍵 (`backscratcher-vscode-NAME_ed25519` と `.pub`) と `backscratcher-vscode-NAME_known_hosts` を作り、Host ブロックを表示するだけで、`~/.ssh/config` は変えません (`.agents/skills/backscratcher-vscode-remote-ssh/scripts/client/ssh-key.sh`)。
- 手元にイメージ `localhost/pr07-ol9` (Oracle Linux 9.8、OpenSSH 9.9p1、利用者 `bstest`) があります。

### 決定

- 鍵と known_hosts は、`ssh-key.sh` のとおり本来の `~/.ssh` に作ります。Host ブロックは一時ディレクトリの設定ファイルに置き、VS Code の `remote.SSH.configFile` で指定します。`~/.ssh/config` は変えません。
- 作業の前に `~/.ssh` のバックアップを取り、検証の後に作ったファイルを削除して、`~/.ssh` がバックアップと一致することを確かめます。
- 接続先は、`localhost/pr07-ol9` から作る Oracle Linux 9.8 のコンテナーです。
- 接続はエージェントが `code --remote` で行い、接続先の `status.sh` とプロセスで判定します。ユーザーの操作は求めません。
- スキルの手順 1〜8 をすべて、Linux の VS Code の commit で通します。
- 手元の VS Code のファイル (`~/.config/Code`、`~/.vscode-server`) が変わっていないかは、パスと大きさで判定します。動いている Windows の VS Code が定期的に書くファイルの更新時刻の変化は、判定を満たしたものとして扱います。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 08:06 | [Q-001](261213-backlog-iteration10-discussion.md#q-001-手元の-ssh-の設定と鍵の置き場所) (Tetsuo Honda) | A (鍵は本来の `~/.ssh`、Host ブロックは一時ディレクトリの設定ファイル) | 「バックアップを取り、最終的に戻すのであれば方法は問わない。」 | 新規に決定 (置き場所と、バックアップと復元の確認) |
| 2026-12-13 08:06 | [Q-002](261213-backlog-iteration10-discussion.md#q-002-接続先) (Tetsuo Honda) | A (`localhost/pr07-ol9` の Oracle Linux 9.8 のコンテナー) | なし | 接続先を決定 |
| 2026-12-13 08:06 | [Q-003](261213-backlog-iteration10-discussion.md#q-003-接続の操作) (Tetsuo Honda) | A (エージェントが `code --remote` で接続し、接続先で判定) | なし | 操作を決定 |
| 2026-12-13 08:06 | [Q-004](261213-backlog-iteration10-discussion.md#q-004-通す手順の範囲) (Tetsuo Honda) | A (手順 1〜8 をすべて通す) | なし | 範囲を決定 |
| 2026-12-13 08:37 | [Q-007](261213-backlog-iteration10-discussion.md#q-007-判定-5-の更新時刻の変化の扱い) (Tetsuo Honda) | A (判定 5 を満たしたものとして扱う) | なし | 判定 5 の扱いを追加 |

## LADR-003 文書の行の書き方

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

文書の検証済みの範囲の「`ssh-key.sh`」の行は、Linux と macOS の VS Code の両方を未検証としています。macOS は前の案件で検証の対象外として閉じています。Linux を確かめた後の書き方を決める必要がありました。

### 得られた事実

- 今の行は `| ssh-key.sh | 未検証 | 自動試験でのみ確認。Linux と macOS の VS Code では未検証 |` です (`docs/ja/vscode-remote-ssh.md`)。
- 同じ表で、`fetch.sh` は「(WSL)」(検証済) と「(macOS)」(未検証) の 2 行に分けています。

### 決定

- 「`ssh-key.sh` (Linux)」(検証済) と「`ssh-key.sh` (macOS)」(未検証) の 2 行に分けます。日本語版を先に直し、英語版を同じコミットで直します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 08:06 | [Q-005](261213-backlog-iteration10-discussion.md#q-005-文書の行の書き方) (Tetsuo Honda) | A (2 行に分ける) | なし | 新規に決定 |

## LADR-004 リリース

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

この案件で変える見込みは文書の行だけで、スキルのスクリプトとバイナリは変わりません。リリースを作るかを決める必要がありました。

### 得られた事実

- 変更の対象は `docs/ja/vscode-remote-ssh.md` と `docs/en/vscode-remote-ssh.md` です。

### 決定

- リリースは作りません。検証の中でスクリプトを直すことになった場合は、そのときの Q で決めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 08:06 | [Q-006](261213-backlog-iteration10-discussion.md#q-006-リリース) (Tetsuo Honda) | A (リリースを作らない) | なし | 新規に決定 |
