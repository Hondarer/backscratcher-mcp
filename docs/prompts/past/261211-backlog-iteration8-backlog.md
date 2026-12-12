<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-12 23:36:45 JST
最終更新エージェント: claude code (session_01KJc53SsDsrYvmcDR4RiTwy)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration8-overview.md (全体管理文書)、261211-backlog-iteration8-discussion.md (検討用 Markdown)、261211-backlog-iteration8-lightadr.md (簡易 ADR)、261211-backlog-iteration7-backlog.md (対策元の残課題一覧)。削除されている場合があります。
下流文書: `261212-backlog-iteration9-overview.md`、`261212-backlog-iteration9-discussion.md`、`261212-backlog-iteration9-design.md` (継続案件の全体管理文書、検討用 Markdown、最終仕様。BL-189)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の途中です。全体管理文書の再開手順に従ってください。
-->

# 261211 残課題対策 8 残課題一覧

ファイル名: `261211-backlog-iteration8-backlog.md`

## 案件の識別

案件名: `261211-backlog-iteration8`  
作成日: `2026-12-11`  
整理状態: 整理済み

この文書は、案件 `261211-backlog-iteration8` の終わりの残件の一覧です。対策元 [261211-backlog-iteration7-backlog.md](261211-backlog-iteration7-backlog.md) の 3 件 (BL-179〜BL-181) のうち、BL-180 の先送りの 3 項目 (M-04、M-07 の Linux、M-19) を BL-184 として転記しました。BL-179、BL-181 と、BL-180 の M-02、M-03 は、この案件で対応済みです。この案件で摘出した BL-182、BL-183、BL-185〜BL-188 は対応済みのため一覧から除き、先送りと決まった BL-189 を残しました (経緯は [全体管理文書](261211-backlog-iteration8-overview.md) にあります)。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-184 | ユーザーの確認で残った項目 (M-04、M-07 の Linux、M-19) | 過去 backlog からの転記 / 検証 | 低 | 次フェーズへ転記 (案件 `261212-backlog-iteration9` の残課題一覧の BL-184) |
| BL-189 | `fs_remove` が、シンボリック リンクを消すときも、リンクの指す先で許可を検査する | 作業中摘出 / 安全 | 低 | 対応済 (案件 `261212-backlog-iteration9` の C-1。PR #261、`8e8393a`)。経緯: 先送り ([Q-036](261211-backlog-iteration8-discussion.md#q-036-pr-03-接続先の許可の外を指すリンクの削除-transfer_push) は C) |

## BL-184 ユーザーの確認で残った項目 (M-04、M-07 の Linux、M-19)

### 概要と問題点

- **現状の事象**: ユーザーの確認で、次が確かめられていません。M-04: 接続中の版の更新を求める通知 (`docs/ja/vscode-remote-ssh.md` の「接続中の版の更新要求」)。M-07 の Linux: Linux の VS Code (同「`ssh-key.sh`」)。M-19: 実際の Azure OpenAI のリソース (`docs/ja/coding-agents.md` の「実際の Azure OpenAI との通信と応答」)。
- **本来あるべき姿**: 各項目が確かめられ、文書の行が「検証済」になります。

### 経緯と見送り理由

- **摘出契機**: `261208-backlog-iteration4` のユーザーの確認 (M-01〜M-20) で残りました。ユーザーの指示「M-07, 19 は未検証のまま残して。時間があるときに取り組む」があります。
- **今回の見送り理由**: 2026-12-11 18:23 JST の回答 ([Q-003](261211-backlog-iteration8-discussion.md#q-003-bl-180-ユーザーの確認で残った項目の扱い) は B) で、この 3 項目は先送りと決まったためです ([LADR-001](261211-backlog-iteration8-lightadr.md#ladr-001-残課題の扱いの決め方))。同じ BL-180 の M-02 と M-03 はこの案件の対象で、M-07 の macOS は閉じました。
- **転記元**: 対策元 [261211-backlog-iteration7-backlog.md](261211-backlog-iteration7-backlog.md) の BL-180 です。
- **継続作業での経緯と対処**: 案件 `261212-backlog-iteration9` の候補 C-7 でしたが、対象にしませんでした。[261212-backlog-iteration9-backlog.md](../current/261212-backlog-iteration9-backlog.md) の BL-184 へ転記しました。

### 影響範囲とリスク

- **影響対象**: `docs/*/vscode-remote-ssh.md`、`docs/*/coding-agents.md` の「未検証」の行
- **放置した場合のリスク**: 該当の行は「未検証」のまま残ります。

### 推奨される対応策

- **恒久対応案**: M-04 はクライアントとサーバーの版が合わない状態を作って確かめます。M-07 の Linux は Linux の VS Code を用意して確かめます。M-19 は Azure の契約とリソースが要ります。ユーザーの都合のよい時期に実施します。
- **参考情報**: [261208-backlog-iteration4-validation.md](261208-backlog-iteration4-validation.md) の「PR-19 ユーザーの確認」

## BL-189 `fs_remove` が、シンボリック リンクを消すときも、リンクの指す先で許可を検査する

### 概要と問題点

- **現状の事象**: `fs_remove` (`internal/tools/policy.go` の `CheckWrite` と `resolveExisting`) は、パスのシンボリック リンクをたどって許可を検査します。`--allow-path /srv/www` の接続先で、`/srv/www/outlink -> /etc` を消そうとすると拒否されます。リンクの削除はリンクを置くディレクトリだけを変え、リンク先は変えません。`transfer_push` の `delete` は、このリンクを `error` の行にします (`transfer_pull` は親のディレクトリで検査するので消せます)。
- **本来あるべき姿**: リンクの削除は、リンクを置くディレクトリの許可で判断します。

### 経緯と見送り理由

- **摘出契機**: この案件の PR-03 のレビューの補助 (kiro-cli)。
- **今回の見送り理由**: [Q-036](261211-backlog-iteration8-discussion.md#q-036-pr-03-接続先の許可の外を指すリンクの削除-transfer_push) は C で、安全の検査の規則の変更は、転送以外の使い方にも効くため、別に扱うと決まったためです。この案件では、文書に非対称を書きました。

### 影響範囲とリスク

- **影響対象**: `fs_remove`、`transfer_push` の `delete`、`docs/*/tools.md`
- **放置した場合のリスク**: 許可の外を指すリンクを、`fs_remove` と `transfer_push` の `delete` で消せません (消さない側で、データは失われません)。

### 推奨される対応策

- **恒久対応案**: `fs_remove` で、パスがシンボリック リンク (Windows ではジャンクションを含む) の場合は、親のディレクトリで `CheckWrite` を行います。安全の検査のテスト (リンクの先が許可の外、リンク自体が許可の外) を加えます。
- **継続作業での経緯と対処**: 案件 `261212-backlog-iteration9` (全体管理文書は [261212-backlog-iteration9-overview.md](../current/261212-backlog-iteration9-overview.md)) で、2026-12-12 に C-1 として検討を始めました。調査で、逆向きの問題 (許可の外にあって許可の内を指すリンクが、書き込みの検査を通り、`fs_remove` などで許可の外の項目を変えられる) も見つかり、一時ディレクトリで再現しました。検討用 Markdown の [Q-001](../current/261212-backlog-iteration9-discussion.md#q-001-c-1-リンクそのものを操作するときの許可の検査) と [Q-002](../current/261212-backlog-iteration9-discussion.md#q-002-c-1-検査を直すツールの範囲) で、2026-12-12 に方針が決まりました (簡易 ADR の [LADR-002](../current/261212-backlog-iteration9-lightadr.md#ladr-002-c-1-リンクそのものを操作するときの許可の検査))。リンクの項目そのものを変えるすべての操作 (`fs_remove`、`fs_symlink` の `overwrite`、`fs_move`、`fs_copy` の上書き、転送の作成・置き換え・削除) で、リンクを置くディレクトリとリンクの名前で書き込みの許可を検査します。最終仕様 [261212-backlog-iteration9-design.md](../current/261212-backlog-iteration9-design.md) の第 2 章 (PR-01) で、検査の関数 `CheckWriteEntry` を加えて適用しました (PR #261、2026-12-12 にマージ)。
