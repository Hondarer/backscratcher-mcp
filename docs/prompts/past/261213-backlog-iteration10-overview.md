<!--
生成元: agree-before-implement スキル
文書種別: 全体管理文書 (overview)
最終更新日時: 2026-12-13 08:53:28 JST
最終更新エージェント: claude code (session_01KJc53TY7DWduPCcQpmDeZB)
稼働 OS: Linux (WSL)
上流文書: `261212-backlog-iteration9-backlog.md` (対策元の残課題一覧。BL-192)。削除されている場合があります。
下流文書: `261213-backlog-iteration10-discussion.md` (検討用 Markdown)、`261213-backlog-iteration10-lightadr.md` (簡易 ADR)、`261213-backlog-iteration10-design.md` (最終仕様)、`261213-backlog-iteration10-backlog.md` (残課題一覧)。未作成の場合や、削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。同一セッション内で会話の文脈が要約 (コンパクション) された後や、長い中断の後に作業を続ける場合も再開として扱います。この文書と、ユーザーが編集した最新の検討用 Markdown を読み直し、作業 WBS と実態 (対象成果物の内容や差分、生成物、検証結果など) を照合したうえで、`← **CURRENT**` の項目 (並行作業中の待ち状態で `← **CURRENT**` がない場合は実施中 (🔁️) の項目) から再開します。最終更新エージェントのセッション情報や稼働 OS・最終更新日時が参照可能であれば再開時のコンテキストや環境差分の把握に利用し、別エージェントや別環境・別 OS からの引き継ぎ、担当変更によりセッションが見つからない場合も異常とせず、文書の記載から継続してください。`← **CURRENT**` の項目は処理が中止された項目である場合があり、どこまで進んでいたかは文書だけでは分かりません。対象成果物の内容を確認して実施済みの範囲を特定してから、作業を再開してください。`← **CURRENT**` がなく、作業 WBS がすべて完了 (✅) であれば、この案件の合意フローは完了しています。
-->

# 261213 残課題対策 10 全体管理

ファイル名: `261213-backlog-iteration10-overview.md`

この文書は、案件の識別、作業 WBS、対象範囲、確認状況、経緯を管理します。質問と回答の本文は検討用 Markdown (`261213-backlog-iteration10-discussion.md`) に、決定事項は簡易 ADR (`261213-backlog-iteration10-lightadr.md`) に記載し、この文書には重複して記載しません。

## 案件の識別

検討 ID: `261213-backlog-iteration10`

検討用 Markdown の版: 2

状態: 完了

## 作業 WBS と進捗管理

この案件の作業 WBS です。各ゲートの通過・承認および作業の進行に従って、小項目 (末端項目) 1 件ごとに着手直前と完了直後に都度この文書を更新します。決定事項は、Q を解決済みにした時点、またはユーザーが決定を明示した時点で簡易 ADR へ反映します。見送りの決定や範囲外の気付きは、生じた時点で残課題一覧 (`261213-backlog-iteration10-backlog.md`) に追記します。対策元 [261212-backlog-iteration9-backlog.md](../current/261212-backlog-iteration9-backlog.md) の BL-192 の状態と経緯も随時更新します。

凡例: ⏸️ 未着手、🔁️ 実施中、🚫 ブロック中、⚠️ 要注意、✅ 完了。現在取り組んでいる項目の末尾に `← **CURRENT**` を付けます。

- ✅ 1. 検討用 Markdown のための情報収集と質問の実施
    - ✅ 1.1. 前提条件と要求事項の調査 (Linux 版の VS Code の動作、OpenSSH の設定ファイルの読み方、接続先のイメージ。対策元の BL-192 を「検討中」へ更新)
    - ✅ 1.2. 課題・論点の抽出と明確化のための確認項目 (Q-001〜Q-006) の作成
    - ✅ 1.3. Q&A ターンごとのユーザー回答の受付と記録 (JST 日時、Git ユーザー名または発言者)。版 1 (Q-001〜Q-006) を記録
    - ✅ 1.4. 回答に基づく前提・制約の検証、簡易 ADR への決定事項の反映 (LADR-002〜LADR-004)、WBS の見直し (対策元の BL-192 に合意方針を反映)
- ✅ 2. 前提合意と残懸念の解消 (第 1 ゲート: 最終仕様作成への着手)
    - ✅ 2.1. 全論点に対する未解決事項および質問の解消確認
    - ✅ 2.2. 方針・前提条件の合意確定
- ✅ 3. 最終決定事項 (最終仕様) の作成と承認の受付
    - ✅ 3.1. `261213-backlog-iteration10-design.md` の作成 (対策元の BL-192 に確定方針を反映)
    - ✅ 3.2. 最終仕様における受入条件と整合性の確認
    - ✅ 3.3. 対話セッションにおける最終仕様の承認の受付 (第 2 ゲート)
- ✅ 4. 承認された最終仕様に従った作業の実施 (項目は最終仕様の作成時に具体化)
    - ✅ 4.1. 手元の準備 (`~/.ssh` のバックアップ、Linux 版の VS Code、Remote - SSH 拡張機能 0.128.0、`backscratcher` のビルド、接続先のコンテナー `bs-it10-ol9`、セッション `it10`)
    - ✅ 4.2. スキルの手順による接続の検証 (`.agents/skills/backscratcher-vscode-remote-ssh/scripts/client/ssh-key.sh` ほか)。判定 1〜4 を満たした
    - ✅ 4.3. 文書の検証済みの範囲の更新 (`docs/ja/vscode-remote-ssh.md` → `docs/en/vscode-remote-ssh.md`)。PR #271 (`72af420`)
    - ✅ 4.4. 後片付け (一時ディレクトリ、コンテナー、手元に作ったファイル)。`~/.ssh` はバックアップと一致。`~/.vscode-server` の 5 件の更新時刻の変化は、[Q-007](261213-backlog-iteration10-discussion.md#q-007-判定-5-の更新時刻の変化の扱い) で判定 5 を満たしたものとして扱うと決定
    - ✅ 4.5. 局所テストおよび機械的検証 (`go test ./internal/doclinks`、`make check-encoding check-modes`、CI)。`main` の `72af420` で成功
    - ✅ 4.6. 受入条件への適合確認と簡易 ADR の最終確認 (判定 1〜6 を満たす。LADR-001〜LADR-004 が案件の終了時点の決定を示す)
    - ✅ 4.7. 残課題一覧の再構築と整理、対策元の BL-192 の最終状態の確認 (この案件の残課題はなく、残課題一覧は作らない。BL-192 は対応済)
- ✅ 5. 成果物の承認の受付 (第 3 ゲート)
    - ✅ 5.1. 成果物・検証結果・残課題の提示
    - ✅ 5.2. 対話セッションにおける成果物の承認の受付

## 対象と参照資料

対象成果物: 文書 `docs/ja/vscode-remote-ssh.md` と `docs/en/vscode-remote-ssh.md` の検証済みの範囲の「`ssh-key.sh`」の行。検証の対象は、スキル `.agents/skills/backscratcher-vscode-remote-ssh/` の手順とスクリプト (このスクリプト自体は変えない見込み)

今回の対象範囲: 対策元の BL-192 (M-07 の Linux。Linux の VS Code での `ssh-key.sh` の確認) の 1 件です。ユーザーの問い「BL-192は、WSLにVS Codeを一時的に導入すれば対応できないか」に対し、エージェントが WSL の Linux 版の VS Code (WSLg で表示) で確かめる案を示し、ユーザーが「進めましょう」と指示しました ([LADR-001](261213-backlog-iteration10-lightadr.md#ladr-001-案件の母体と検証の環境))。BL-191 (M-04) と BL-193 (M-19) は対象外です。

書き込み可能な検討文書: この文書、検討用 Markdown (`261213-backlog-iteration10-discussion.md`)、簡易 ADR (`261213-backlog-iteration10-lightadr.md`)、残課題一覧 (この案件のものと、対策元の `261212-backlog-iteration9-backlog.md`)

参照資料と版: `main` の `38b0270` (PR #269 の後)

事前の調査の結果 (作業用の一時ディレクトリでの確認):

| 項目 | 結果 |
| --- | --- |
| Linux 版の VS Code | `update.code.visualstudio.com` の linux-x64 の tar.gz (1.150.0、commit `c1c08d4bc39acf595a956a93846b9cd257d466af`) を一時ディレクトリに展開。`ldd` で足りないライブラリはない。Windows の VS Code と同じ commit。この時点の `code --version` は、VS Code の統合ターミナルの環境変数 `VSCODE_IPC_HOOK_CLI` により Windows の VS Code の WSL 接続に渡されており、Linux 版の確認になっていなかった。作業 4.1 で `VSCODE_*` の環境変数を外して実行し、Linux 版が 1.150.0 (同じ commit) で動くことを確かめた |
| 画面 | WSLg が使える (`DISPLAY=:0`、`WAYLAND_DISPLAY=wayland-0`) |
| OpenSSH の設定ファイル | 手元の OpenSSH 8.0p1 は、`HOME` を変えても、利用者のホーム ディレクトリ (`/etc/passwd` のもの) の `~/.ssh/config` を読み、`~` もそこに展開する (`ssh -v -G` で確認) |
| 接続先のイメージ | `localhost/pr07-ol9` (Oracle Linux 9.8、OpenSSH 9.9p1、利用者 `bstest`、`/usr/sbin/sshd -D -e`) が手元にある |

## 観点別の確認

| 観点 | 状態 | 根拠・関連 Q |
| --- | --- | --- |
| 目的・利用者 | 確認済み | ユーザーの指示 (BL-192 を WSL の VS Code で確かめる) |
| 範囲・境界 | 確認済み | [Q-004](261213-backlog-iteration10-discussion.md#q-004-通す手順の範囲) |
| 入力・根拠 | 確認済み | 上の事前の調査の結果 |
| 整合性・依存関係 | 確認済み | [Q-001](261213-backlog-iteration10-discussion.md#q-001-手元の-ssh-の設定と鍵の置き場所) (手元の `~/.ssh` の扱い)、[Q-005](261213-backlog-iteration10-discussion.md#q-005-文書の行の書き方) |
| 実現性・例外 | 確認済み | [Q-002](261213-backlog-iteration10-discussion.md#q-002-接続先)、[Q-003](261213-backlog-iteration10-discussion.md#q-003-接続の操作) |
| 受入条件・検証 | 確認済み | [Q-007](261213-backlog-iteration10-discussion.md#q-007-判定-5-の更新時刻の変化の扱い) (判定 5)。 [Q-003](261213-backlog-iteration10-discussion.md#q-003-接続の操作)、[Q-006](261213-backlog-iteration10-discussion.md#q-006-リリース)。受入条件は最終仕様の第 4 章 |

## 質問一覧

各 Q の本文は検討用 Markdown にあります。

| Q-ID | 論点 | 状態 | 依存・関連 | 反映先の決定 |
| --- | --- | --- | --- | --- |
| [Q-001](261213-backlog-iteration10-discussion.md#q-001-手元の-ssh-の設定と鍵の置き場所) | 手元の SSH の設定と鍵の置き場所 | 解決済み | なし | [LADR-002](261213-backlog-iteration10-lightadr.md#ladr-002-検証の進め方) |
| [Q-002](261213-backlog-iteration10-discussion.md#q-002-接続先) | 接続先 | 解決済み | なし | [LADR-002](261213-backlog-iteration10-lightadr.md#ladr-002-検証の進め方) |
| [Q-003](261213-backlog-iteration10-discussion.md#q-003-接続の操作) | 接続の操作 | 解決済み | なし | [LADR-002](261213-backlog-iteration10-lightadr.md#ladr-002-検証の進め方) |
| [Q-004](261213-backlog-iteration10-discussion.md#q-004-通す手順の範囲) | 通す手順の範囲 | 解決済み | なし | [LADR-002](261213-backlog-iteration10-lightadr.md#ladr-002-検証の進め方) |
| [Q-005](261213-backlog-iteration10-discussion.md#q-005-文書の行の書き方) | 文書の行の書き方 | 解決済み | なし | [LADR-003](261213-backlog-iteration10-lightadr.md#ladr-003-文書の行の書き方) |
| [Q-006](261213-backlog-iteration10-discussion.md#q-006-リリース) | リリース | 解決済み | なし | [LADR-004](261213-backlog-iteration10-lightadr.md#ladr-004-リリース) |
| [Q-007](261213-backlog-iteration10-discussion.md#q-007-判定-5-の更新時刻の変化の扱い) | 判定 5 の更新時刻の変化の扱い | 解決済み | なし | [LADR-002](261213-backlog-iteration10-lightadr.md#ladr-002-検証の進め方) |

## 対象成果物と合意版

最終決定事項 (最終仕様) の設計書: `261213-backlog-iteration10-design.md`

検討用 Markdown の合意版 (第 1 ゲート): 版 1 (2026-12-13 08:06 JST の保存。Q-001〜Q-006 がすべて解決済み)

最終仕様 (design.md) の合意版 (第 2 ゲート): 2026-12-13 08:08:52 JST の版 (コミット `457cd4a`)。2026-12-13 08:15 に承認

受入条件: 最終仕様の第 4 章

## 経緯

| 日時 (JST) | 出来事 | 内容・参照先 |
| --- | --- | --- |
| 2026-12-13 06:45 | BL-184 の分割 | ユーザーの指示「BL-184 を項目ごとに分割して」。前の案件の残課題一覧で、BL-184 を BL-191 (M-04)、BL-192 (M-07 の Linux)、BL-193 (M-19) に分割 (PR #269) |
| 2026-12-13 07:42 | 案件の開始 | ユーザーの問い「BL-192は、WSLにVS Codeを一時的に導入すれば対応できないか」に、エージェントが WSL の Linux 版の VS Code で確かめる案を示し、ユーザーが「進めましょう」と指示 (受領の時刻は取得していない。調査の開始後に最初に取得した時刻は 07:39)。事前の調査 (上の表) を行い、全体管理文書、検討用 Markdown (Q-001〜Q-006)、簡易 ADR (LADR-001) を作成。対策元の BL-192 を「検討中」に |

| 2026-12-13 08:07 | Q-001〜Q-006 の回答の記録と第 1 ゲートの通過 | ユーザーが検討用 Markdown に回答を保存 (08:06)。すべて A (推奨どおり)。Q-001 の補足「バックアップを取り、最終的に戻すのであれば方法は問わない。」により、`~/.ssh` のバックアップと復元の確認を加えた。Q-001〜Q-006 を解決済みにし、簡易 ADR に LADR-002〜LADR-004 を追加。未解決の Q と観点がなくなったため、第 1 ゲートを通過し、最終仕様の作成に着手 |
| 2026-12-13 08:08 | 最終仕様の作成 | `261213-backlog-iteration10-design.md` を作成 (環境、手順、判定、後片付け、文書の行、設計の選択 6 件)。対策元の BL-192 を「対応中」に。第 2 ゲートの承認を依頼 |
| 2026-12-13 08:15 | 第 2 ゲートの承認 | (代行記入) 対話での回答「承認」。エージェントが記入した (Q-030 での指示「回答の代行記入もしておいてください」による)。最終仕様 (コミット `457cd4a`) に従って作業に着手 |
| 2026-12-13 08:16 | 手元の準備の完了 | `~/.ssh` のバックアップと、`~/.config/Code`、`~/.vscode-server` の一覧 (8817 件) を取得。VS Code の起動スクリプトが統合ターミナルの `VSCODE_IPC_HOOK_CLI` で Windows の VS Code の WSL 接続に処理を渡すことがわかり (拡張機能の導入は拒否され、何も入らなかった)、`VSCODE_*` の環境変数を外して起動する小さなスクリプト (`S/code.sh`) を使うことにした。事前の調査の `code --version` も同じ理由で Windows の VS Code のものだったため、表を直した。Remote - SSH 0.128.0、`backscratcher` (`main` の `38b0270` 相当)、コンテナー `bs-it10-ol9`、セッション `it10` を用意 |
| 2026-12-13 08:18 | 接続の検証の完了 | 手順 1〜8 を通し、最終仕様の判定 1〜4 を満たした (詳細は反映と検証の記録の「検証」の行) |
| 2026-12-13 08:20 | PR-01 の作成、後片付けと Q-007 | 文書の行を 2 行に分けた PR #271 を作成 (CI 待ち)。後片付け: VS Code のプロセス 0 件、セッション `it10` の停止、コンテナー `bs-it10-ol9` の削除、作った鍵 3 件の削除、`~/.ssh` がバックアップと一致 (`diff -rq`)、一時ディレクトリの削除。`~/.config/Code` と `~/.vscode-server` はパスと大きさが一致したが、`~/.vscode-server` の 5 件の更新時刻が変わっていたため、判定 5 の扱いを Q-007 として追加 (版 2)。比較の一覧 2 件は Q-007 の回答まで残す |
| 2026-12-13 08:29 | PR-01 のマージ | PR #271 の CI 14 ジョブ成功を確かめてマージ (`72af420`)。対策元の BL-192 を対応済に |
| 2026-12-13 08:38 | Q-007 の回答 | ユーザーが検討用 Markdown に回答を保存 (08:37)。A (推奨どおり。判定 5 を満たしたものとして扱う)。LADR-002 を更新。比較の一覧 2 件を削除 |
| 2026-12-13 08:38 | 最終確認と第 3 ゲートの依頼 | `main` (`72af420`) で `go test ./internal/doclinks`、`make check-encoding check-modes` が成功し、CI も成功。受入条件 (判定 1〜6) と簡易 ADR を確認。この案件の残課題はなく、残課題一覧は作らない。対策元の BL-192 は対応済 (BL-191、BL-193 は未着手のまま)。第 3 ゲートの確認を依頼 |
| 2026-12-13 08:39 | 第 3 ゲートの承認 | (代行記入) 対話での回答「承認」。エージェントが記入した (Q-030 での指示「回答の代行記入もしておいてください」による)。成果物が承認された。この案件の残課題はないため、記録を `docs/prompts/past/` へ移動 |
| 2026-12-13 08:53 | スキルの再読み込みと選択肢の記法の書き換え | ユーザーの指示「agree-before-implement をリロードして」。スキルの更新 (2026-12-13 08:14 の「回答確認後の選択肢記法」の追加) を読み、閉じた検討用 Markdown の選択肢行を、編集できない記法 (`- x `、`-   `) に書き換えた。対象は、この案件の検討用 Markdown (Q-001〜Q-007) と、完了済みの前の案件の `261212-backlog-iteration9-discussion.md` (Q-001〜Q-025) |

## 反映と検証の記録

| 項目 | PR / マージ | 内容 | 検証 |
| --- | --- | --- | --- |
| 検証 (手順 1〜8) | なし | WSL2 (Oracle Linux 8.10、OpenSSH 8.0p1) の Linux 版の VS Code 1.150.0 (commit `c1c08d4bc39acf595a956a93846b9cd257d466af`、ポータブル モード、WSLg) と Remote - SSH 0.128.0 から、Oracle Linux 9.8 のコンテナー `bs-it10-ol9` (Podman、OpenSSH 9.9p1、glibc 2.34) へ。`fetch.sh` (190M)、`place.sh` (SHA-256 の照合 OK、`placed Stable-c1c08d4…`)、`ssh-key.sh key it10` (`~/.ssh` に鍵を作成)、`authorize.sh add`、`ssh-key.sh trust it10 42222 bstest` (known_hosts を作成。表示された Host ブロックをそのまま `S/ssh_config` に保存)、`start.sh` (`Server listening on 127.0.0.1 port 2222.`)、`forward_open` (42222 → 127.0.0.1:2222)、`code --remote ssh-remote+backscratcher-vscode-it10 /home/bstest` | 判定 1: `status.sh` 終了コード 0、`running server: Stable-c1c08d4…`、`WARNING:` なし。判定 2: `~/.vscode-server` のプロセス 7 件すべてに `BACKSCRATCHER_VSCODE_SKILL=1`。判定 3: `sshd` のログ `Accepted publickey for bstest from 127.0.0.1 ... ED25519 SHA256:PtAk…` が `ssh-key.sh key` の鍵の指紋と一致。Remote - SSH のログで `remote.SSH.configFile` の設定ファイル (`-F`) と commit `c1c08d4…` の使用を確認。判定 4: VS Code を閉じ、`cleanup.sh` 終了コード 0 の後、`status.sh` が終了コード 0、このスキルのプロセス 0 件 |
| PR-01 | #271 / `72af420` | `docs/ja/vscode-remote-ssh.md` (→ `docs/en/`) の検証済みの範囲の「`ssh-key.sh`」の行を、「`ssh-key.sh` (Linux)」(検証済) と「`ssh-key.sh` (macOS)」(未検証) の 2 行に分けた | 手元で `go test ./internal/doclinks`、`make check-encoding check-modes`。CI 14 ジョブ成功 |
| 後片付け (判定 5) | なし | VS Code のプロセス (エージェントが起動したもの) の停止、セッション `it10` の停止、コンテナー `bs-it10-ol9` の削除 (イメージは残す)、`~/.ssh` の作った鍵 3 件の削除、一時ディレクトリの削除 | `diff -rq ~/.ssh` でバックアップと一致。`~/.config/Code` と `~/.vscode-server` の 8817 件のパスと大きさが一致。`~/.vscode-server` の 5 件の更新時刻の変化は、動いている Windows の VS Code の定期的な書き込み (`vscode.lock` は 20 秒ごと) で、Q-007 で判定 5 を満たしたものとして扱う |
| 最終の検査 | `main` / `72af420` | 受入条件の確認 | 手元で `go test ./internal/doclinks -count=1`、`make check-encoding check-modes` が成功。`main` の CI 成功 |
