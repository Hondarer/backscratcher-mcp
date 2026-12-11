<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-11 10:25:55 JST
最終更新エージェント: claude code (session_01KJc53T4iC8qNguacpVdfYs)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration7-overview.md (全体管理文書)、261211-backlog-iteration7-discussion.md (検討用 Markdown)、261211-backlog-iteration7-lightadr.md (簡易 ADR)、261211-backlog-iteration6-backlog.md (対策元の残課題一覧)。261211-backlog-iteration7-design.md (最終仕様) は未作成です。削除されている場合があります。
下流文書: なし
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の作業中です。気付いた事項を追記し、第 3 ゲートの前に文書を再構築して整理します。対策元の 5 件 (BL-173〜BL-177) は、扱いが決まるまで対策元の残課題一覧にあり、この案件で対処しなかった項目を、案件の終わりにこの文書へ転記します。
-->

# 261211 残課題対策 7 残課題一覧

ファイル名: `261211-backlog-iteration7-backlog.md`

## 案件の識別

案件名: `261211-backlog-iteration7`  
作成日: `2026-12-11`  
整理状態: 随時追記中

この文書は、案件 `261211-backlog-iteration7` の作業中に気付いた事項を、随時追記する残課題一覧です。対策元 [261211-backlog-iteration6-backlog.md](261211-backlog-iteration6-backlog.md) の 5 件 (BL-173〜BL-177) のうち、版 1 の回答で先送りと決まった BL-173 の 2 点と BL-174 を、BL-179 と BL-180 として転記しました。BL-173 の空のディレクトリ、BL-175、BL-176、BL-177 と、この案件で摘出した BL-178 は、この案件の対象です。対象の課題のうち、この案件で対処できなかったものは、案件の終わりの整理で、この文書へ転記します。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-178 | `TestConPTY` が、CI の `windows-latest` で断続的に失敗する | 作業中摘出 / テスト | 低 | 検討中 (Q-006 の回答で、この案件の対象。整理で除く見込み) |
| BL-179 | 転送の、シンボリック リンクと、転送先にだけあるファイルの扱い (BL-173 の残り) | 過去 backlog からの転記 / 機能追加 | 低 | 未着手 |
| BL-180 | ユーザーの確認で残った項目 (M-02 の supervisor、M-03 の再起動、M-04、M-07、M-19) | 過去 backlog からの転記 / 検証 | 低 | 未着手 |

## BL-178 `TestConPTY` が、CI の `windows-latest` で断続的に失敗する

### 概要と問題点

- **現状の事象**: CI の run 48665617383 (PR #226 の `d88fb1c`。変更は `docs/prompts/` の記録だけ) の `test (windows-latest)` ジョブで、`internal/pty` の `TestConPTY` が失敗しました。ログは `pty_windows_test.go:51: prompt not seen: "\x1b[?9001h\x1b[?1004h\x1b[?25l\x1b[2J\x1b[m\x1b[H\x1b]0;Administrator: C:\\Windows\\System32\\WindowsPowerShell\\v1.0\\powershell.exe\a\x1b[?25h"` で、所要時間は 20.58 秒です。`powershell -NoProfile -Command "$n = Read-Host 'name'; ..."` のプロンプトが、テストの待ち時間 (20 秒) のうちに届きませんでした。同じ PR の後の実行と `main` の実行は成功しています。2026-12-07 からの CI と Release の 295 回の実行で、このテストの失敗はこの 1 回です。
- **本来あるべき姿**: テストが安定して成功し、CI が変更と無関係な理由で失敗しないこと。

### 経緯と見送り理由

- **摘出契機**: 案件 `261211-backlog-iteration7` の棚卸しで、BL-177 の頻度を調べるために CI の失敗の記録を確認して見つけました。前の案件の残課題一覧には、記録がありませんでした。
- **今回の見送り理由**: 見送っていません。検討用 Markdown の [Q-006](261211-backlog-iteration7-discussion.md#q-006-bl-178-testconpty-の断続的な失敗の扱い) の回答 (A、2026-12-11 10:21 JST) で、原因の調査から、この案件の対象にすると決まりました。この案件で対処できた場合は、整理でこの一覧から除きます。

### 影響範囲とリスク

- **影響対象**: `internal/pty/pty_windows_test.go` の `TestConPTY`、または ConPTY の出力の読み取り (実装の問題である可能性は未確認)
- **放置した場合のリスク**: CI が、変更と無関係に失敗します。

### 推奨される対応策

- **恒久対応案**: ランナーで Windows PowerShell 5.1 の起動が待ち時間より長くかかったのか、ConPTY の出力の読み取りの問題なのかを、ログと繰り返しの実行で切り分けます。
- **参考情報**: run 48665617383 の `test (windows-latest)` ジョブ (ジョブの ID は 149577819801) のログ

## BL-179 転送の、シンボリック リンクと、転送先にだけあるファイルの扱い (BL-173 の残り)

### 概要と問題点

- **現状の事象**: `transfer_push` と `transfer_pull` は、シンボリック リンクを転送せず、転送先にだけあるファイルを削除しません (文書化された制限です)。空のディレクトリ (BL-173 の 3 点のうちの 1 点) は、案件 `261211-backlog-iteration7` の対象です。
- **本来あるべき姿**: 未定です。需要があれば、点ごとに範囲を決めます。

### 経緯と見送り理由

- **摘出契機**: 対策元 [261208-backlog-iteration3-backlog.md](../past/261208-backlog-iteration3-backlog.md) の BL-045 のうち、再開のほかの範囲です。BL-152 の点 3、BL-164 の点 3、BL-173 と転記されてきました。
- **今回の見送り理由**: 案件 `261211-backlog-iteration7` の [Q-001](261211-backlog-iteration7-discussion.md#q-001-bl-173-転送の空のディレクトリとリンクと余分なファイルの扱い) の回答 (A) で、先送りして転記すると決まったためです ([LADR-001](261211-backlog-iteration7-lightadr.md#ladr-001-残課題の扱いの決め方))。シンボリック リンクは、リンクとして作るか、リンク先の内容を送るか、許可パスの外を指すリンクの扱い、Windows でリンクを作れない場合の扱いの判断が要ります。削除は、指定を誤ると転送先のデータを失います。
- **転記元**: 対策元 [261211-backlog-iteration6-backlog.md](261211-backlog-iteration6-backlog.md) の BL-173 のうちの 2 点です。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`internal/tools/search.go` (`fs_manifest`)、`docs/*/client.md` の転送の制限
- **放置した場合のリスク**: シンボリック リンクは転送先にできず、転送先にだけあるファイルは残ります。

### 推奨される対応策

- **恒久対応案**: 需要が確かめられた点から、仕様を決めます。削除は、引数で明示したときだけ行う形と、`dry_run` での確認の形を先に決めます。接続先の中のコピー (`fs_copy`) は、シンボリック リンクを同じリンク先のリンクとして作り直すため、その動作との関係も決めます。
- **参考情報**: 案件 `261211-backlog-iteration7` の検討用 Markdown の Q-001

## BL-180 ユーザーの確認で残った項目 (M-02 の supervisor、M-03 の再起動、M-04、M-07、M-19)

### 概要と問題点

- **現状の事象**: ユーザーの確認で、次が確かめられていません。M-02: VS Code 1.149.0 で agent host の supervisor が起動する条件が作れず、supervisor がある場合の `status.sh` の検査が未確認。M-03: VS Code のすべてのウィンドウを閉じる再起動の後に、更新の待機中の版が当たらないこと。M-04: 版の更新を求める通知。M-07: Linux と macOS の VS Code。M-19: 実際の Azure OpenAI のリソース。
- **本来あるべき姿**: 各項目が確かめられ、文書の行が「検証済」になります。

### 経緯と見送り理由

- **摘出契機**: ユーザーの確認 (M-01〜M-20) で残りました。ユーザーの指示「M-07, 19 は未検証のまま残して。時間があるときに取り組む」「vscodeを全部閉じるのはかなり後になるので、backlogでもいいです」によります。
- **今回の見送り理由**: 案件 `261211-backlog-iteration7` の [Q-002](261211-backlog-iteration7-discussion.md#q-002-bl-174-ユーザーの確認で残った項目の扱い) の回答 (A) で、5 項目とも先送りして転記すると決まったためです ([LADR-001](261211-backlog-iteration7-lightadr.md#ladr-001-残課題の扱いの決め方))。
- **転記元**: 対策元 [261211-backlog-iteration6-backlog.md](261211-backlog-iteration6-backlog.md) の BL-174 です。

### 影響範囲とリスク

- **影響対象**: `docs/*/vscode-remote-ssh.md`、`docs/*/coding-agents.md` の「未検証」の行
- **放置した場合のリスク**: 該当の行は「未検証」のまま残ります。

### 推奨される対応策

- **恒久対応案**: 検証の記録の手順で、ユーザーの都合のよい時期に実施します。M-02 は、supervisor が起動する VS Code の版と操作を先に調べます。
- **参考情報**: [261208-backlog-iteration4-validation.md](../past/261208-backlog-iteration4-validation.md) の「PR-19 ユーザーの確認」
