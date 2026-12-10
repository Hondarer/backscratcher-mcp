<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-11 01:29:56 JST
最終更新エージェント: claude code (session_01KJc53T4iC8qNguacpVdfYs)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration6-overview.md (全体管理文書)、261211-backlog-iteration6-discussion.md (検討用 Markdown)、261210-backlog-iteration5-backlog.md (対策元の残課題一覧)。簡易 ADR と最終仕様は未作成です。削除されている場合があります。
下流文書: なし
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の作業中です。気付いた事項を追記し、第 3 ゲートの前に文書を再構築して整理します。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。対策元の未対処の項目 (BL-164〜BL-170 のうち、この案件で対処しないもの) は、整理のときにこの文書へ転記します。それまでは、対策元の残課題一覧とこの文書の両方が、残件の一覧です。
-->

# 261211 残課題対策 6 残課題一覧

ファイル名: `261211-backlog-iteration6-backlog.md`

## 案件の識別

案件名: `261211-backlog-iteration6`  
作成日: `2026-12-11`  
整理状態: 随時追記中

この文書は、案件 `261211-backlog-iteration6` の作業中に気付いた事項を、随時追記しています。対策元 [261210-backlog-iteration5-backlog.md](261210-backlog-iteration5-backlog.md) の 7 件 (BL-164〜BL-170) は、まだ転記していません。案件の終わりの整理で、対処しなかった項目を転記します。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-171 | TestJobStdin が macOS の CI で断続的に失敗する | 作業中摘出 / テスト | 中 | 検討中 |

## BL-171 TestJobStdin が macOS の CI で断続的に失敗する

### 概要と問題点

- **現状の事象**: PR #223 の CI (run 48450370105 の 1 回目、`f52b86b`) で、`test (macos-latest)` の `TestJobStdin` (`internal/server/tools_test.go`) が失敗しました。失敗したジョブの再実行 (2 回目) では成功しました。PR #223 は、このテストとジョブのツールを変えていません。ログに残っているのは次の行です (CI の表示の絞り込みで、出力の 2 行目からは残っていません)。テストは 0.07 秒で終わり、`job_read` (`wait_sec` は 2) を最大 10 回呼ぶ繰り返しの後も、ジョブは実行中でした。

    ```text
    tools_test.go:231: job_read got {Status:{ID:job-1 Running:true StdinOpen:false ExitCode:<nil>} Output:first
    --- FAIL: TestJobStdin (0.07s)
    ```

- **本来あるべき姿**: CI が、変更と無関係に失敗しません。原因が実装の競合 (`job_start` の初期の入力と `job_write` の順序、標準入力を閉じた後のプロセスの終了の検出、`job_read` の待ち) であれば、実装を直します。テストの待ち方の問題であれば、テストを直します。

### 経緯と見送り理由

- **摘出契機**: 案件 `261211-backlog-iteration6` の棚卸しで、前の案件の全体管理文書の経緯 (2026-12-10 10:56 と 10:58) に、失敗と再実行の記録があり、残課題一覧にないことに気付きました。同じテストの断続的な失敗は、`261031-port-forward-backlog.md` の BL-004 (macOS の CI での `TestPTYScreen` と `TestJobStdin`) で、2026-11-01 に解消とされています。BL-004 の事象は、`first` が出力に現れないことで、今回の事象 (`first` は出力にあり、ジョブが終わらない) とは違います。
- **今回の見送り理由**: 見送りは決まっていません。この案件で対象にするかを、[Q-001](261211-backlog-iteration6-discussion.md#q-001-今回の対象とする課題) で確認中です。
- **継続作業での経緯と対処**: なし

### 影響範囲とリスク

- **影響対象**: `internal/server/tools_test.go` の `TestJobStdin`、ジョブのツール (`job_start`、`job_write`、`job_read`) の実装、CI の `test (macos-latest)`
- **放置した場合のリスク**: 変更と無関係な CI の失敗で、PR の失敗の判断を誤ります。実装の競合の場合は、利用者のジョブで、標準入力を閉じた後の終了の検出が遅れる可能性があります (未確認)。

### 推奨される対応策

- **恒久対応案**: 失敗の全文が残るように、このテストの失敗時の出力を 1 行にする (または CI の絞り込みを見直す) ことと、原因の調査 (`job_read` が 0.07 秒の間に 10 回返った理由、macOS での繰り返しの実行) から始めます。macOS の実機はないため、確認は CI の `macos-latest` と `macos-26-intel` で行います。
- **参考情報**: PR #223、run 48450370105 (1 回目)、`261031-port-forward-backlog.md` の BL-004
