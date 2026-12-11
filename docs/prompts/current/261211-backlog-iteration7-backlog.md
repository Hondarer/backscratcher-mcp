<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-11 09:03:25 JST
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

この文書は、案件 `261211-backlog-iteration7` の作業中に気付いた事項を、随時追記する残課題一覧です。対策元 [261211-backlog-iteration6-backlog.md](261211-backlog-iteration6-backlog.md) の 5 件 (BL-173〜BL-177) は、この案件で扱いを検討中です。この案件で対処しなかった項目は、案件の終わりの整理で、この文書へ転記します。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-178 | `TestConPTY` が、CI の `windows-latest` で断続的に失敗する | 作業中摘出 / テスト | 低 | 検討中 (Q-006 で扱いを確認中) |

## BL-178 `TestConPTY` が、CI の `windows-latest` で断続的に失敗する

### 概要と問題点

- **現状の事象**: CI の run 48665617383 (PR #226 の `d88fb1c`。変更は `docs/prompts/` の記録だけ) の `test (windows-latest)` ジョブで、`internal/pty` の `TestConPTY` が失敗しました。ログは `pty_windows_test.go:51: prompt not seen: "\x1b[?9001h\x1b[?1004h\x1b[?25l\x1b[2J\x1b[m\x1b[H\x1b]0;Administrator: C:\\Windows\\System32\\WindowsPowerShell\\v1.0\\powershell.exe\a\x1b[?25h"` で、所要時間は 20.58 秒です。`powershell -NoProfile -Command "$n = Read-Host 'name'; ..."` のプロンプトが、テストの待ち時間 (20 秒) のうちに届きませんでした。同じ PR の後の実行と `main` の実行は成功しています。2026-12-07 からの CI と Release の 295 回の実行で、このテストの失敗はこの 1 回です。
- **本来あるべき姿**: テストが安定して成功し、CI が変更と無関係な理由で失敗しないこと。

### 経緯と見送り理由

- **摘出契機**: 案件 `261211-backlog-iteration7` の棚卸しで、BL-177 の頻度を調べるために CI の失敗の記録を確認して見つけました。前の案件の残課題一覧には、記録がありませんでした。
- **今回の見送り理由**: 未定です。検討用 Markdown の [Q-006](261211-backlog-iteration7-discussion.md#q-006-bl-178-testconpty-の断続的な失敗の扱い) で、扱いを確認中です。

### 影響範囲とリスク

- **影響対象**: `internal/pty/pty_windows_test.go` の `TestConPTY`、または ConPTY の出力の読み取り (実装の問題である可能性は未確認)
- **放置した場合のリスク**: CI が、変更と無関係に失敗します。

### 推奨される対応策

- **恒久対応案**: ランナーで Windows PowerShell 5.1 の起動が待ち時間より長くかかったのか、ConPTY の出力の読み取りの問題なのかを、ログと繰り返しの実行で切り分けます。
- **参考情報**: run 48665617383 の `test (windows-latest)` ジョブ (ジョブの ID は 149577819801) のログ
