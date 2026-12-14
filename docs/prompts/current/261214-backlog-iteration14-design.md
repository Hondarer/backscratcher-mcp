<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-14 21:14:06 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261214-backlog-iteration14-overview.md`、`261214-backlog-iteration14-discussion.md`、`261214-backlog-iteration14-lightadr.md` (削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261214 残課題対策 14 最終仕様

ファイル名: `261214-backlog-iteration14-design.md`

## 概要

ターゲット側のジョブ実行機能について、次の 3 点を改修します。

| 課題 | 内容 | 主な変更箇所 |
| --- | --- | --- |
| `BL-004` | `job_start` の実行中ジョブ数と `exec_run`・`exec_sudo` の同時実行数に上限を設ける | `internal/config/`、`cmd/backscratcher/`、`internal/jobs/`、`internal/tools/exec.go`、`internal/tools/system.go` |
| `BL-005` | `job_write` のタイムアウト後に標準入力のロックが占有され、後続操作が戻らない状態を解消する | `internal/jobs/jobs.go`、`internal/tools/exec.go` |
| `BL-006` | `job_read` の 50 ms ポーリングと全文再照合をやめ、書き込み通知による待機と増分照合にする | `internal/limit/`、`internal/jobs/`、`internal/tools/exec.go` |

Table: 対象課題と変更箇所

対象は `main` (`329f709`) 時点の実装です。ワイヤ プロトコルとクライアント側 (`bridge`・`session`) の挙動は変わりません。

## 同時実行数とジョブ数の上限 (BL-004)

### 起動オプション

ターゲット起動オプションを 2 つ追加します。

| オプション | 値 | 既定値 | 対象 |
| --- | --- | --- | --- |
| `--max-jobs` | 0 以上の整数 (`0` = 無制限) | `32` | 実行中の `job_start` ジョブ数 (PTY ジョブを含む) |
| `--max-exec` | 0 以上の整数 (`0` = 無制限) | `16` | 実行中の `exec_run`・`exec_sudo` 呼び出し数 |

Table: 追加する起動オプション

- `config.Config` に `MaxJobs int`・`MaxExec int` を追加し、既定値は `config.Default` で設定します。負の値は `Validate` でエラーとします (`max-jobs must not be negative: -1` の形式)。
- 調査ツール (`sys_*`・`net_*`・`admin_*` など) が内部で起動する固定コマンドは数えません。

### 数え方

- **ジョブ**: `jobs.Manager` が実行中ジョブ数を数えます。`Start` はプロセス起動前に `m.mu` の下で枠を確保し、起動に失敗したら枠を戻します。ジョブが終了した時点 (`done` を閉じる時点) で枠を戻します。確保と判定を同じロックの下で行い、同時に呼ばれた `job_start` が上限を超えて起動しないようにします。終了済みジョブ (最大 50 件保持) は数えません。
- **コマンド**: `tools.Deps` が `--max-exec` の値で作るセマフォを持ち、`exec_run`・`exec_sudo` は `proc.Run` の直前に待たずに確保し、呼び出しから戻るときに解放します。確保は起動処理の前 (`waitStartup` と `startupError` の判定後) に行います。

### 上限到達時のエラー

いずれのツールも待機せず、即時にツール エラーを返します。

```text
job_start:
too many running jobs (32/32, --max-jobs); stop one with job_stop: job-3 (make test), job-7 (tail -f /var/log/syslog)

exec_run / exec_sudo:
too many running commands (16/16, --max-exec); wait for one to finish, or stop a background job with job_stop: job-3 (make test)
```

- 実行中ジョブの一覧は開始順に `ID (コマンド)` を並べます。コマンドは 60 文字で切り詰め、末尾に `...` を付けます。一覧は最大 10 件とし、超えた件数を `and N more (see job_list)` で示します。
- 実行中ジョブがない場合 (`exec_run` の上限到達時) は一覧と `job_stop` の案内を省きます。

## 書き込み未完了時の後続操作 (BL-005)

### 標準入力の状態管理

`Job` の標準入力は、書き込み中もロックを保持しない構造に改めます。

- `stdinMu` を、標準入力の状態 (`stdin`、`writing`、`pending` バイト数、`closeRequested`) を守る短時間専用のロックとして使います。実際の書き込み (`io.WriteString`) はロックの外で行います。
- `Write` は、ロックの下で `writing` を確認して立て、ロックを外して書き込みゴルーチンを起動し、完了を最大 `wait` (10 秒) 待ちます。完了時にゴルーチンはロックの下で `writing` を下ろし、`closeRequested` が立っていれば標準入力を閉じます。
- `job_start` の `stdin` (初期入力) も同じ経路で書き込みます。

### 各操作の振る舞い

| 操作 | 前の入力の書き込み中 | 書き込み中でない |
| --- | --- | --- |
| `job_write` (`input`) | 即時エラー: `the previous input is still being written (N bytes pending); retry after the process reads it, or close stdin with close` | 従来どおり書き込む |
| `job_write` (`close`) | EOF を予約して即時に戻る。未送信分を書き終えた時点で標準入力を閉じる | 従来どおり即時に閉じる |
| `job_stop` | 書き込みを待たずに標準入力を閉じ、プロセスを終了させる | 従来どおり |
| ジョブの終了 | 書き込みを待たずに標準入力を閉じる | 従来どおり |

Table: 書き込み未完了時の各操作

- `status.stdin_open` は、標準入力が閉じられるまで `true` です。EOF を予約しただけの状態も `true` です。
- `job_write` で `input` と `close` を同時に指定した場合、`input` がタイムアウトしたら `close` は予約として扱い、`input` のタイムアウト エラーを返します。
- `job_write` のタイムアウト エラー文は、後続の `close` で EOF を予約できることを示す文言に改めます: `the process did not read its input within 10s; the rest is written in the background (send close to add EOF after it)`。

### 強制クローズ

`job_stop` とジョブ終了時の強制クローズは、`writing` が立っていても標準入力 (`os.File` または PTY 入力) を閉じます。Go の `os.File.Close` は進行中の `Write` を待たずに戻ります。

> [!NOTE]
> Linux と macOS のパイプはノンブロッキングで扱われるため、`Close` によって進行中の書き込みはエラーで戻ります。Windows の匿名パイプへの書き込みは同期的で、`Close` では中断できません。書き込みゴルーチンは、プロセスの終了によって読み取り側が閉じた時点でエラーで戻ります。いずれの OS でも、`job_stop` と後続の `job_write` の呼び出しはブロックしません。

## job_read のイベント駆動待機 (BL-006)

### 出力の到着通知

- `limit.Ring` に、書き込みのたびに閉じられるチャネルを返す `Changed() <-chan struct{}` を追加します。`Write` はロックの下で現在のチャネルを閉じ、新しいチャネルに差し替えます。
- `Job` には、出力がテキスト変換器 (`textenc.Writer`) に届いた時点で閉じられる同様の通知 `OutputArrived() <-chan struct{}` を設けます。改行のないプロンプトのように変換器が保留している出力も、`Read` と `Status` が呼ぶ `Flush` によってリングへ移るため、待機側はこの通知で起きて `Flush` を経由して判定します。

### 待機ループ

`waitForOutput` の `time.Ticker` (50 ms) を廃止し、次のいずれかで起きます。

- `OutputArrived()` の通知
- ジョブ終了 (`Done()`)
- `wait_sec` の期限
- 呼び出しのキャンセル (`ctx.Done()`)
- `idle_ms` 指定時は、最後に可視出力が増えた時刻から `idle_ms` 後に発火するタイマー (出力のたびに再設定)

出力が連続して届く間の判定頻度は最大 50 ms に 1 回とし、短時間に大量の通知が来ても判定を繰り返さないようにします。

### 照合範囲

- `until` は、前回照合した末尾から 64 KiB 手前 (ただし `offset` とリングの保持開始位置より前には戻らない) から現在の末尾までを照合します。
- `raw` を指定しない場合 (端末制御シーケンスを除去する場合) も同じ範囲を除去処理してから照合します。範囲の先頭で制御シーケンスが途中から始まっても、64 KiB の重なりにより照合結果への影響はありません。
- `until` を指定しない待機 (`idle_ms` または新着待ち) は、新着分 (直前に保留された未完了の制御シーケンスを含む) を除去処理した結果に可視テキストがあるかで「新しい出力」を判定します。制御シーケンスのみの出力では待機を終えない現行の仕様を保ちます。
- ジョブ終了時は、終了前に届いた出力に対して最後に 1 回照合します (現行どおり)。

> [!IMPORTANT]
> 一致範囲が 64 KiB を超える正規表現は、`until` で検出できない場合があります。`until` の用途はプロンプトや完了行のような短い一致を想定しています。

### ツール説明の変更

`job_read` の `until` の説明を次の内容に改めます: `with wait_sec: wait until new output after offset matches this regex (matched against the new output and up to 64 KiB before it; e.g. \$ $ or Listening on)`。

## ドキュメントの更新

日本語版を正本として更新し、英語版へ同じ変更を反映します。

| 文書 | 変更内容 |
| --- | --- |
| `docs/ja/reference.md`・`docs/en/reference.md` | 起動オプション表に `--max-jobs`・`--max-exec` を追加 |
| `docs/ja/operations.md`・`docs/en/operations.md` | リソース保護として上限の考え方と既定値、`0` で無制限にする方法を追記 |
| `docs/ja/tools.md`・`docs/en/tools.md` | `job_start`・`exec_run`・`exec_sudo` の上限到達時エラー、`job_write` の書き込み中の挙動と EOF 予約、`job_read` の `until` 照合範囲を記載。検証済みの範囲と制限の節を更新 |
| `internal/tools/help/jobs.md`・`internal/tools/help/limits.md`・`internal/tools/help/commands.md` | 埋め込みヘルプに同じ内容を反映 |

Table: 更新するドキュメント

文書には現在の仕様のみを記載し、変更経緯は書きません (`AGENTS.md` の文書規約)。

## テスト

| 対象 | テスト | 場所 |
| --- | --- | --- |
| `--max-jobs` | 上限到達で `Start` がエラーを返し、エラー文に実行中ジョブが含まれる。ジョブ終了で枠が戻る。起動失敗で枠が戻る。同時に呼んだ `Start` が上限を超えない (`-race`)。`0` で無制限 | `internal/jobs/` |
| `--max-exec` | 上限到達で `exec_run` が即時エラーを返し、呼び出し終了で枠が戻る | `internal/tools/` |
| 設定 | 負の値の拒否、既定値 | `internal/config/`、`cmd/backscratcher/` |
| `BL-005` | 入力を読まないプロセスに対し、タイムアウト後の `job_write` (`input`) が即時エラー、`close` が即時に戻り書き込み完了後に EOF が届く、`job_stop` がブロックしない、ジョブ終了で書き込みゴルーチンが解放される | `internal/jobs/`、`internal/tools/` |
| `BL-006` | `Ring.Changed` の通知、改行のないプロンプトで `until` が一致する、64 KiB を超える出力の後半で `until` が一致する、制御シーケンスのみの出力で待機が終わらない、`idle_ms` が出力停止後に発火する、待機中に照合回数が出力量に比例して増えない | `internal/limit/`、`internal/tools/` |

Table: 追加するテスト

既存の `job_*` テストはすべて通過させます。

## 受入条件

1. 上記テストが追加され、Linux・Windows・macOS で通過すること
2. ローカルの `make check` が通過すること
3. PR 上の GitHub Actions CI 全 14 ジョブが通過すること
4. 日本語版・英語版・埋め込みヘルプが本仕様と一致し、`AGENTS.md` の文書規約に適合していること (`go test ./internal/doclinks`、`docsync` を含む)
5. 問題がなければ案件完了後に GitHub Release を発行すること (最終実行は成果物の承認時に判断)

## 作業の進め方

- 3 課題を 1 本のブランチ (`feat/job-resource-guards`) で実装し、1 本の PR にまとめます。`BL-005` と `BL-006` はともに `internal/jobs/jobs.go` を変更するため、分けると競合するためです。
- 実装は `grok` → `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役が差分レビュー、検証、git 操作を行います。`grok` は週間利用量の 60% 程度までとします。
- 委譲の単位は、(1) `BL-004`、(2) `BL-005`、(3) `BL-006`、(4) ドキュメントの 4 つとし、(1)〜(3) を順に実装してからドキュメントを更新します。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 上限オプションの意味、既定値、`0` で無制限 | `docs/ja/reference.md`・`docs/ja/operations.md` (英語版を含む) |
| 書き込み中の `job_write` と EOF 予約、Windows で書き込みが中断できない制約 | `docs/ja/tools.md` の制限の節 (英語版を含む)、`internal/jobs/jobs.go` のコード コメント |
| `until` の照合範囲 (64 KiB の重なり) | `docs/ja/tools.md` (英語版を含む)、`job_read` のツール説明、`internal/tools/exec.go` のコード コメント |
| 待機が通知駆動であること (ポーリングしない理由) | `internal/tools/exec.go` の `waitForOutput` のコード コメント |

Table: 永続的知見の反映先
