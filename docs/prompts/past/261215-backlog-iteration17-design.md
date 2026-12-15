<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-15 17:25:37 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261215-backlog-iteration17-overview.md`、`261215-backlog-iteration17-discussion.md`、`261215-backlog-iteration17-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261215 残課題対策 17 最終仕様

ファイル名: `261215-backlog-iteration17-design.md`

## 概要

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) のシステム メトリクスの 4 課題を対処します。

| 課題 | 内容 | 主な変更対象 |
| --- | --- | --- |
| `BL-019` | ホスト全体の CPU 使用率の内訳 | `internal/tools/system.go`、`sysinfo_linux.go`、`sysinfo_windows.go` |
| `BL-029` | プロセスの瞬間の CPU 使用率 | `internal/tools/admin.go` (`proc_list`)、`system.go`、`proc_inspect*.go`、`processes_*.go` |
| `BL-021` | ディスク I/O 統計 | `internal/tools/admin.go` (`disk_list`)、OS ごとの新しいファイル |
| `BL-020` | cgroup の使用量、OOM の回数、CPU とプロセス数の上限 | `internal/tools/sysinfo_linux.go`、`system.go` |

Table: 対象課題

決定の根拠は [LADR-005](261215-backlog-iteration17-lightadr.md#ladr-005-bl-019bl-029-瞬間の-cpu-使用率の取得)、[LADR-006](261215-backlog-iteration17-lightadr.md#ladr-006-bl-021-ディスク-io-統計)、[LADR-007](261215-backlog-iteration17-lightadr.md#ladr-007-bl-020-cgroup-の情報) です。

対応 OS は、既存の `sys_get_info` と同じく Linux と Windows です。そのほかの OS (macOS などで手元の `bridge` として動く場合) は、新しい項目を省略します。

## 計測の引数 `sample_ms` (共通)

- `sys_get_info`、`proc_list`、`proc_inspect`、`disk_list` に整数の引数 `sample_ms` を追加します。
- 省略または `0` のときは計測せず、今と同じく即時に答えます。
- 指定できる値は `100`〜`5000` です。範囲外の値は `sample_ms must be 0 or between 100 and 5000` のエラーにします。
- 計測は「1 回目の読み取り → `sample_ms` 待つ → 2 回目の読み取り」で、差を実際に経過した時間 (単調時計) で割ります。待つ間に呼び出しが取り消された場合は、取り消しのエラーで終わります。
- 計測した出力には、実際の計測時間 `sampled_ms` を付けます。

## ホストの CPU 使用率の内訳 (BL-019)

`sys_get_info` に `sample_ms` を指定すると、`cpu_usage` を返します。値はすべての CPU を合わせた時間に対する割合 (%) で、小数第 1 位に丸めます。

| 項目 | Linux (`/proc/stat` の `cpu` 行) | Windows (`GetSystemTimes`) |
| --- | --- | --- |
| `user_percent` | `user` + `nice` | user |
| `system_percent` | `system` + `irq` + `softirq` | kernel − idle |
| `iowait_percent` | `iowait` | 省略 |
| `steal_percent` | `steal` | 省略 |
| `idle_percent` | `idle` | idle |
| `busy_percent` | 100 − `idle_percent` − `iowait_percent` | 100 − `idle_percent` |

Table: cpu_usage の項目

- `guest`・`guest_nice` は `user`・`nice` に含まれているため、二重に数えません。
- `/proc/stat` の列が少ない古いカーネルでは、ない列を 0 として扱い、その項目 (`iowait_percent`・`steal_percent`) を省略します。
- 計測しない場合、`cpu_usage` は省略します。

## プロセスの瞬間の CPU 使用率 (BL-029)

- `proc_list` と `proc_inspect` に `sample_ms` を指定すると、各プロセスに `cpu_percent` を返します。値は CPU 1 個分を 100 とした割合 (`top` と同じ。複数の CPU を使うプロセスは 100 を超える) で、小数第 1 位に丸めます。
- 2 回の読み取りの両方にあり、起動時刻が同じプロセスだけに `cpu_percent` を付けます (PID の再利用を区別するため)。計測の間に起動したプロセスは `cpu_percent` を省略し、終了したプロセスは返しません。
- `proc_list` の `sort` に `cpu_percent` (使用率の高い順) を追加します。`sample_ms` なしで指定した場合は `sort cpu_percent requires sample_ms` のエラーにします。
- 取得元は既存の累積の CPU 時間 (Linux は `/proc/<pid>/stat` の `utime` + `stime`、Windows は `GetProcessTimes`) です。読めないプロセス (権限) は `cpu_percent` を省略します。
- `proc_inspect` は、対象のプロセスが計測の間に終了した場合、終了したことを示すエラーにします。

## ディスク I/O 統計 (BL-021)

`disk_list` に `io_stats: true` を指定すると、マウントの一覧 (`disks`) とは別に、ブロック デバイスごとの `devices` を返します。

| 項目 | 意味 | Linux (`/proc/diskstats`) | Windows (`IOCTL_DISK_PERFORMANCE`) |
| --- | --- | --- | --- |
| `name` | デバイス名 | `sda`、`nvme0n1p1` など | `PhysicalDrive0` など |
| `reads`、`writes` | 完了した読み書きの回数 (累積) | 1・5 列目 | `ReadCount`、`WriteCount` |
| `read_bytes`、`write_bytes` | 読み書きしたバイト数 (累積) | セクター数 × 512 | `BytesRead`、`BytesWritten` |
| `read_time_ms`、`write_time_ms` | 読み書きにかかった時間 (累積) | 4・8 列目 | `ReadTime`、`WriteTime` (100 ns 単位を換算) |
| `io_time_ms` | I/O を処理していた時間 (累積) | 10 列目 | 省略 |
| `in_progress` | 処理中の I/O の数 | 9 列目 | `QueueDepth` |

Table: devices の項目 (累積値)

`sample_ms` も指定すると、各デバイスに次の速度を加えます。

| 項目 | 意味 |
| --- | --- |
| `read_bytes_per_sec`、`write_bytes_per_sec` | 1 秒あたりのバイト数 |
| `reads_per_sec`、`writes_per_sec` | 1 秒あたりの回数 |
| `util_percent` | I/O を処理していた時間の割合 (Linux は `io_time_ms` の差、Windows は 100 − `IdleTime` の割合) |

Table: devices の項目 (速度)

- Linux は、`ram*` と、すべての値が 0 の `loop*` を除きます (`all: true` ならすべて返す)。パーティションも返します。マウントとの対応は、`disks[].device` (`/dev/sda1`) と `devices[].name` (`sda1`) で取れます。
- Windows は `\\.\PhysicalDrive0` から順に、開けなくなるまで (最大 64 台) 読みます。性能カウンターが無効な環境などで読めない場合は、`devices` を空にし、理由を `io_stats_error` に入れます。
- `devices` は `disks` のページング (`offset`) とは別で、最初のページ (`offset` が 0) だけに付けます。
- `io_stats` なしで `sample_ms` を指定した場合は `sample_ms requires io_stats` のエラーにします。

## cgroup の情報 (BL-020)

Linux で、`sys_get_info` に `cgroup` オブジェクトを追加します (計測は不要で、常に返す)。既存の `cgroup_memory_limit_bytes` はそのまま残します。

| 項目 | 意味 | v2 | v1 |
| --- | --- | --- | --- |
| `version` | `v2`、`v1`、`hybrid` (v1 のコントローラーと v2 の階層が混在) | | |
| `path` | このプロセスが属する cgroup の位置 | `/proc/self/cgroup` の `0::` の行 | `memory` コントローラーの行 |
| `memory_current_bytes` | メモリの使用量 | `memory.current` | `memory.usage_in_bytes` |
| `memory_max_bytes` | メモリの上限 (有限のとき) | `memory.max` | `memory.limit_in_bytes` |
| `oom_events`、`oom_kill_events` | 上限に達した回数、OOM で終了させられた回数 | `memory.events` の `oom`・`oom_kill` | `memory.oom_control` の `oom_kill` (カーネル 4.13 以降)。`oom_events` は省略 |
| `cpu_limit` | CPU 何個分まで使えるか (有限のとき) | `cpu.max` の quota ÷ period | `cpu.cfs_quota_us` ÷ `cpu.cfs_period_us` |
| `cpu_throttled_count`、`cpu_throttled_ms` | CPU の上限で止められた回数と時間 | `cpu.stat` の `nr_throttled`・`throttled_usec` | `cpu.stat` の `nr_throttled`・`throttled_time` (ns) |
| `pids_current`、`pids_max` | プロセス数と上限 (上限は有限のとき) | `pids.current`、`pids.max` | 同じ名前のファイル |

Table: cgroup の項目

広い環境で動くように、次の順で読みます。

1. `/proc/self/mountinfo` から、`cgroup2` のマウントと、`cgroup` (v1) のマウントごとのコントローラーを調べ、`version` を決めます。
2. `/proc/self/cgroup` から、このプロセスの位置を調べます。マウントの下にその位置がない場合 (cgroup namespace のないコンテナーなど) は、マウントの最上位を使います。
3. 上限 (`memory_max_bytes`、`cpu_limit`、`pids_max`) は、その位置からマウントの最上位まで上の階層をたどり、最も小さい有限の値を返します。使用量と回数は、その位置の値を返します。
4. 読めないファイル、ないコントローラー、解釈できない値は、その項目だけを省略します。何も読めなければ `cgroup` 自体を省略します。

Windows とそのほかの OS では、`cgroup` を省略します。

## ドキュメントの更新

日本語版 (`docs/ja/`) を先に更新し、同じコミットで英語版 (`docs/en/`) に反映します。

| 文書 | 内容 |
| --- | --- |
| `tools.md` | `sys_get_info` (`sample_ms`、`cpu_usage`、`cgroup`)、`proc_list` (`sample_ms`、`cpu_percent`、`sort: cpu_percent`)、`proc_inspect` (`sample_ms`、`cpu_percent`)、`disk_list` (`io_stats`、`sample_ms`、`devices`) の引数と出力。検証済みの範囲と制限 |
| `container.md` | コンテナーの中での `cgroup` の見え方 (該当箇所がある場合) |
| `internal/tools/help/admin.md` ほか | 該当するツールの説明 |
| ツールの説明文 (`admin.go`、`register_sysinfo.go`、`tools.go`) | 新しい引数と出力 |

Table: ドキュメントの更新

## テスト

| 対象 | テスト |
| --- | --- |
| `sample_ms` | 範囲の検査 (0、99、100、5000、5001)、取り消し、`sampled_ms` |
| `BL-019` | `/proc/stat` の 2 回分の内容からの割合の計算 (列が少ない古い形式を含む)、Windows の割合の計算、Linux と Windows のランナーでの実測 (項目があり、合計が約 100) |
| `BL-029` | 2 回分の CPU 時間からの `cpu_percent` の計算、PID の再利用と計測中の起動・終了の扱い、`sort: cpu_percent` とその誤り、CPU を使う子プロセスを動かしての実測 (Linux と Windows) |
| `BL-021` | `/proc/diskstats` の内容の解釈と除外の規則、速度と `util_percent` の計算、`io_stats` と `sample_ms` の組み合わせの誤り、Linux と Windows のランナーでの実測 (デバイスがあり、値が負でない) |
| `BL-020` | 用意した `mountinfo`・`/proc/self/cgroup`・cgroup のファイルの木による v2、v1、hybrid、namespace のないコンテナー、上の階層の上限、読めない項目の省略。Linux のランナーでの実測 (v2) |

Table: テスト

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. PR 上の GitHub Actions CI 全 14 ジョブが通過すること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプが最終仕様と一致し、`AGENTS.md` の文書規約に適合していること。CI で確認できない環境の項目 (仮想マシンの `steal`、cgroup v1 と hybrid の実環境、Windows の性能カウンターが無効な環境など) は「未検証」と記載すること
5. 問題がなければ案件完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映した後、実装用のブランチで課題ごとにコミットします (`sample_ms` の共通部分と `BL-019`、`BL-029`、`BL-021`、`BL-020`、ドキュメント)。
- 作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います。原因の深い調査が必要な場合は Fable (`claude --model fable`) を使います。`BL-020` は `sysinfo_linux.go` だけを変えるため、ほかの課題と並行して委譲できます。
- 実装 PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 計測の仕組み (`sample_ms`) と、割合の基準 (ホストは全 CPU、プロセスは CPU 1 個分) | `docs/ja/tools.md` (英語版も)、`internal/tools/` のコード コメント |
| OS ごとに取れる項目の違い (Windows の `iowait`・`steal`・`io_time_ms`) | `docs/ja/tools.md` (英語版も) |
| cgroup の読み方 (版の判定、位置の解決、上の階層の上限) | `docs/ja/tools.md` (英語版も)、`internal/tools/sysinfo_linux.go` のコード コメント |

Table: 永続的知見の反映計画
