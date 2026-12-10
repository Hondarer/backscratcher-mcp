<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-11 06:02:49 JST
最終更新エージェント: claude code (session_01KJc53T4iC8qNguacpVdfYs)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration6-overview.md (全体管理文書)、261211-backlog-iteration6-discussion.md (検討用 Markdown)、261211-backlog-iteration6-lightadr.md (簡易 ADR)、261210-backlog-iteration5-backlog.md (対策元の残課題一覧)。261211-backlog-iteration6-design.md (最終仕様)。削除されている場合があります。
下流文書: なし
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。「整理状態」が「随時追記中」であれば、案件の作業中です。気付いた事項を追記し、第 3 ゲートの前に文書を再構築して整理します。上流文書の全体管理文書が存在する場合は、その再開手順に従って進行位置を確認します。対策元の未対処の項目 (BL-164〜BL-170 のうち、この案件で対処しないもの) は、整理のときにこの文書へ転記します。それまでは、対策元の残課題一覧とこの文書の両方が、残件の一覧です。
-->

# 261211 残課題対策 6 残課題一覧

ファイル名: `261211-backlog-iteration6-backlog.md`

## 案件の識別

案件名: `261211-backlog-iteration6`  
作成日: `2026-12-11`  
整理状態: 随時追記中

この文書は、案件 `261211-backlog-iteration6` の作業中に気付いた事項を、随時追記しています。対策元 [261210-backlog-iteration5-backlog.md](261210-backlog-iteration5-backlog.md) の 7 件 (BL-164〜BL-170) は、まだ転記していません。案件の終わりの整理で、対処しなかった項目を転記します (Q-002 の回答で、BL-164 の点 3、BL-166、BL-167、BL-168 の転記が決まっています。BL-165 は容認として閉じ、転記しません)。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-171 | TestJobStdin が macOS の CI で断続的に失敗する | 作業中摘出 / テスト | 中 | 対応済み |
| BL-172 | Base64 の起動オプションの受け渡しが、dash と zsh の接続先と多段の中継で未検証 | 作業中摘出 / 検証 | 低 | 対応済み |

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
- **今回の見送り理由**: 見送っていません。[Q-001](261211-backlog-iteration6-discussion.md#q-001-今回の対象とする課題) の回答 (2026-12-11) で、この案件の対象です ([LADR-001](261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。
- **この案件での経緯**: 2026-12-11、コードを読んだ範囲では、テストの待ち方が原因と考えられます。`job_read` は、`offset` より後に出力があるとすぐに返ります (`internal/tools/exec.go` の `waitForOutput`)。テストは `offset` を指定せずに `job_read` を最大 10 回呼ぶため、`first` が出力された後は、待たずに 10 回が終わります。その間に `cat` が `second` を出力して終わらないと、失敗します。再現はしていません。 2026-12-11、最終仕様 [261211-backlog-iteration6-design.md](261211-backlog-iteration6-design.md) の第 3 章を作成しました (見立ての確認の手順を含む)。 2026-12-11、codex (`gpt-6.2-sol`) が見立てを確認しました (`sh -c 'cat; sleep 0.5'` に変えると、今のテストは 20 回とも失敗し、`next_offset` を進める待ち方では 20 回とも成功)。テストだけを直し (製品のコードは変えない)、PR #227 の CI の 14 ジョブ (`test (macos-latest)` と `test (macos-26-intel)` を含む) が成功して、マージしました。

### 影響範囲とリスク

- **影響対象**: `internal/server/tools_test.go` の `TestJobStdin`、ジョブのツール (`job_start`、`job_write`、`job_read`) の実装、CI の `test (macos-latest)`
- **放置した場合のリスク**: 変更と無関係な CI の失敗で、PR の失敗の判断を誤ります。実装の競合の場合は、利用者のジョブで、標準入力を閉じた後の終了の検出が遅れる可能性があります (未確認)。

### 推奨される対応策

- **恒久対応案**: 失敗の全文が残るように、このテストの失敗時の出力を 1 行にする (または CI の絞り込みを見直す) ことと、原因の調査 (`job_read` が 0.07 秒の間に 10 回返った理由、macOS での繰り返しの実行) から始めます。macOS の実機はないため、確認は CI の `macos-latest` と `macos-26-intel` で行います。
- **参考情報**: PR #223、run 48450370105 (1 回目)、`261031-port-forward-backlog.md` の BL-004

## BL-172 Base64 の起動オプションの受け渡しが、dash と zsh の接続先と多段の中継で未検証

### 概要と問題点

- **現状の事象**: `--args-b64` の値の SSH 経由の受け渡し (`docs/*/reference.md`) と、connect スキルの `probe.sh` の値の受け渡し (`docs/*/user-guide.md`) は、bash 以外の POSIX のシェル (dash、zsh など) の接続先と、多段の中継を通した経路で確かめていません。文書の検証済みの範囲に、「未検証」の行が 1 行ずつあります。bash の接続先は CI の `ssh-e2e`、Windows のシェル (cmd、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash) は CI の `ssh-windows` で確かめています。
- **本来あるべき姿**: dash と zsh の接続先と、多段の中継で、空白と引用符を含む値がそのまま届くことが確かめられ、文書の 2 行が「検証済」になります。

### 経緯と見送り理由

- **摘出契機**: 案件 `261211-backlog-iteration6` の棚卸しで、文書の「未検証」の行と残課題一覧を照らして見つけました。2 行は、前の案件の PR #224 で加えた行です。[Q-005](261211-backlog-iteration6-discussion.md#q-005-残課題一覧にない未検証の行の扱い) の回答 (2026-12-11) で、課題にすると決まりました ([LADR-001](261211-backlog-iteration6-lightadr.md#ladr-001-今回の対象の課題と対象外の課題の扱い))。
- **今回の見送り理由**: 見送っていません。[Q-011](261211-backlog-iteration6-discussion.md#q-011-bl-172-を今回の対象にするか) の回答 (2026-12-11) で、この案件の対象で、CI の `ssh-e2e` に加えて確かめます。
- **この案件での経緯**: 2026-12-11、Oracle Linux 10 の標準のリポジトリに zsh はあり、dash はないことを確かめました (`dnf list --available dash zsh`)。最終仕様 [261211-backlog-iteration6-design.md](261211-backlog-iteration6-design.md) の第 5 章を作成しました (dash の接続先は Debian のイメージ)。 2026-12-11、codex (`gpt-6.2-sol`) が `ssh-e2e.test.sh` に S1〜S5 (bash、zsh、dash への直接接続と、bash → zsh、dash → dash の入れ子) を加え、文書の検証済みの範囲を更新しました。手元の podman と、PR #228 の CI (`ubuntu-latest`、`ubuntu-24.04-arm`) で成功し、マージしました。CI の所要時間は増えていません。

### 影響範囲とリスク

- **影響対象**: `docs/*/reference.md` と `docs/*/user-guide.md` の「未検証」の行、`.agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh`、CI の `ssh-e2e`
- **放置した場合のリスク**: dash (Debian と Ubuntu の `/bin/sh`) や zsh (macOS の既定のシェル) がログイン シェルの接続先で、値が変わって届く場合に気付けません。

### 推奨される対応策

- **恒久対応案**: コンテナーの sshd で、利用者のログイン シェルを dash または zsh にして、空白と引用符を含む値が届くことを確かめます。多段の中継は、コンテナーを 2 つ使います。CI の `ssh-e2e` に加えます (Q-011 の回答)。
- **参考情報**: PR #224、検討用 Markdown の Q-005、Q-011
