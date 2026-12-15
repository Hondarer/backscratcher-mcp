<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-15 22:04:56 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261215-backlog-iteration20-overview.md`、`261215-backlog-iteration20-discussion.md`、`261215-backlog-iteration20-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261215 残課題対策 20 最終仕様

ファイル名: `261215-backlog-iteration20-design.md`

## 概要

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の調査ツールの追加と、`session` と CLI の改善の 7 課題を、2 つのフェーズで対処します ([LADR-002](261215-backlog-iteration20-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))。

| フェーズ | 課題 | 内容 | 主な変更対象 |
| --- | --- | --- | --- |
| 1 | `BL-046` | コンテナーの一覧とログ (`container_list`、`container_logs`) | `internal/tools/` の新しいファイル |
| 1 | `BL-047` | 定期ジョブの一覧 (`sched_list`) | 同上 (OS ごとのファイル) |
| 1 | `BL-048` | 一括取得と初動の調査 (`batch_call`) | 同上、ツールの登録 |
| 2 | `BL-042` | `session start` の `BACKSCRATCHER_SESSION` | `internal/session/cmd.go` |
| 2 | `BL-043` | 長いソケットのパスでの短いディレクトリへの切り替え | `internal/session/session.go`、`os_unix.go` |
| 2 | `BL-044` | 切り離したセッションでの確認 (`session approve`) | `internal/session/` |
| 2 | `BL-045` | CLI の `KEY:=JSON` | `internal/cli/args.go` |

Table: 対象課題

決定の根拠は [LADR-005](261215-backlog-iteration20-lightadr.md#ladr-005-bl-046-コンテナーの調査)〜[LADR-010](261215-backlog-iteration20-lightadr.md#ladr-010-bl-045-cli-の-json-の引数) です。`BL-042` は確認項目を作らず、この仕様で定めます。

既定の動作は、`BL-042` (`session start` の既定の名前) と `BL-043` (長すぎる場合にエラーにせず切り替える) を除き、変えません。新しいツールはすべて読み取り専用で、`--read-only` でも公開します。

## フェーズ 1: 調査ツールの追加

### コンテナー (BL-046)

`admin` グループに 2 つのツールを追加します。Engine API (Docker と Podman の互換の API) に `GET` の要求だけを送ります。

| 引数 | ツール | 内容 |
| --- | --- | --- |
| `socket` | 両方 | Unix ソケットのパス、または Windows の名前付きパイプ (`//./pipe/docker_engine`)。省略時は、Linux と macOS で `/var/run/docker.sock`、`/run/podman/podman.sock`、`$XDG_RUNTIME_DIR/podman/podman.sock`、`~/.docker/run/docker.sock` の順に、存在するものを使う。Windows は `//./pipe/docker_engine` |
| `all` | `container_list` | `true` で停止したコンテナーも返す (既定 `false`) |
| `filter` | `container_list` | 名前とイメージの部分一致 (大文字小文字を区別しない) |
| `container` | `container_logs` | コンテナーの ID (先頭の一部も可) または名前 (必須) |
| `tail_lines` | `container_logs` | 末尾の行数 (既定 200、最大 10000) |
| `since`・`until` | `container_logs` | `log_query` と同じ形式 |
| `grep`・`case_sensitive` | `container_logs` | 行の絞り込み (`log_read_file` と同じ) |
| `timestamps` | `container_logs` | `true` で各行に `time` を付ける |

Table: コンテナーのツールの引数

- **`container_list` の出力**: `containers: [{ id (12 文字), names, image, state, status, health, restart_count, created, ports, labels }]`、`runtime` (`docker` または `podman`、`/version` の応答から判定)、`api_version`、`socket`。`health` と `restart_count` は一覧の後にコンテナーごとの `inspect` で取ります (動作中のコンテナーだけ。50 件を超える場合は最初の 50 件)。
- **`container_logs` の出力**: `lines: [{ stream (stdout / stderr), time, text }]`、`truncated`。TTY のコンテナー (多重化されないログ) は `stream` を省きます。出力の上限で切り詰めます (`log_read_file` と同じく、文字コードの判定と `max_line_bytes`)。
- **検査**: `socket` は `Policy.CheckUnixSocket` で検査します (Windows の名前付きパイプも同じ関数で検査)。ソケットに接続できない場合は、権限の不足 (`docker` グループなど) を示すエラーにします。
- **時間の上限**: サーバーのコマンドの既定の時間を使います。
- containerd (`crictl`、`ctr`) と Kubernetes は対象外です。

### 定期ジョブ (BL-047)

`admin` グループに `sched_list` を追加します。

| 引数 | 内容 |
| --- | --- |
| `source` | `all` (既定)、`cron`、`systemd`、`windows`。OS で使えない値はエラー |
| `filter` | 名前とコマンドの部分一致 (大文字小文字を区別しない) |

Table: sched_list の引数

- **出力**: `jobs: [{ source, name, schedule, command, unit, actions, user, enabled, next_run, last_run, last_result, file }]`、`warnings`。該当しない項目は省きます。
- **cron (Linux)**: `/etc/crontab`、`/etc/cron.d/*` (利用者の列あり)、利用者の crontab (`/var/spool/cron/crontabs/*`、`/var/spool/cron/*`。ファイル名が利用者)、`/etc/cron.{hourly,daily,weekly,monthly}/*` (実行できるファイルを、`schedule` に `@hourly` などとして返す)。環境変数の行とコメントは除きます。`next_run` は計算しません (`@reboot` などの特別な文字列を含め、`schedule` は書かれたままを返す)。読めないファイルとディレクトリは `warnings` に入れます。各ファイルは読み取りのポリシーで検査します。
- **systemd (Linux)**: `systemctl list-timers --all` (JSON の出力が使える版は JSON、そうでなければ表の解析) で `name` (timer)、`unit` (起動するサービス)、`next_run`、`last_run` を取り、`systemctl show` で `schedule` (`OnCalendar` など) と、サービスの前回の結果 (`Result`、`ExecMainStatus`) を `last_result` に入れます。
- **Windows**: タスク スケジューラーの COM (`Schedule.Service`) で全フォルダーのタスクを列挙し、`name` (パスを含む)、`enabled`、`next_run`、`last_run`、`last_result` (16 進のコード)、`actions` (実行するプログラムと引数)、`user`、`schedule` (トリガーの要約) を返します。COM が使えない場合は `schtasks /query /fo csv /v` を使います。
- macOS は `source` に使える値がなく、ツールは未対応のエラーを返します。

### 一括取得と初動の調査 (BL-048)

`batch_call` を追加します。

| 引数 | 内容 |
| --- | --- |
| `calls` | `[{ tool, args }]`。1〜20 件 |
| `preset` | `triage`。`calls` と同時の指定はエラー |

Table: batch_call の引数

- **対象のツール**: 読み取り専用のツール (`--read-only` で公開されるもの) のうち、今のサーバーで有効なもの。`batch_call` 自身は対象外です。対象外のツールの名前は、その件の `error` にします (ほかの件は実行する)。
- **実行**: 各件は、単独の呼び出しと同じ処理 (引数の検査、ポリシー、`--redact`、監査ログ、取り消し) を通ります。確認 (`--confirm`) が要るツールは、その件の `error` にします。同時に 4 件まで実行し、結果は指定の順に返します。
- **出力の上限**: 各件の出力の上限を、サーバーの出力の上限を件数で割った値とします (最小 4 KiB)。各ツールは、その上限で自身の切り詰め (`truncated`、`next_offset` など) を行います。
- **出力**: `results: [{ tool, result, error }]`。`result` は各ツールの構造化された出力です。
- **`triage`**: 次の 5 件を実行します。OS で未対応のツールの件は `error` になり、ほかの件は返します。

| ツール | 引数 |
| --- | --- |
| `sys_get_info` | `sample_ms: 1000` |
| `disk_list` | なし |
| `proc_list` | `sort: "cpu_percent"`、`sample_ms: 1000`、`max_processes: 15` |
| `net_list_listeners` | なし |
| `log_query` | `since: "1h"`、`priority: "err"`、`max_entries: 50` |

Table: triage の内容

## フェーズ 2: session と CLI の改善

### session start の既定の名前 (BL-042)

- `session start` は、`--session` を省略した場合、ほかのサブコマンドと同じく `BACKSCRATCHER_SESSION`、それもなければ `default` を使います。
- `session start` の使い方の表示と、日英の `client.md` の記載をそろえます。

### 長いソケットのパス (BL-043)

- 既定のディレクトリ (`BACKSCRATCHER_SESSION_DIR` を指定しない場合) でソケットのパスが 103 バイトを超える場合、`/tmp/backscratcher-<uid>/sessions` に切り替えます。状態とログのファイルも同じディレクトリに置きます。ディレクトリの所有者と権限は、既存の既定のディレクトリと同じく `ownerdir.Ensure` で検査します。
- 切り替え先でも超える場合と、`BACKSCRATCHER_SESSION_DIR` を指定した場合は、今と同じくエラーです。
- `session list`、`status`、`stop`、`logs`、`call`、`tools` は、同じ規則でディレクトリを決めます (名前ごとに切り替えるため、`session list` は既定のディレクトリと切り替え先の両方を見る)。
- Windows は名前付きパイプを使うため、対象外です。

### 切り離したセッションでの確認 (BL-044)

- `backscratcher session approve [--session NAME]` を追加します。標準入力と標準出力が端末の場合だけ動き、そうでなければ終了コード 2 で終わります。
- `approve` はセッションのソケットに接続し (制御の要求 `approve`)、確認待ちの質問を受け取るたびに、前面のセッションと同じ表示で y / n を尋ねて答えを返します。Ctrl+C で終わります。同時に動かせる `approve` は 1 つで、2 つ目は終了コード 1 で終わります。
- 切り離したセッションは、確認の要るツールの呼び出しを、`approve` が答えるまで保留します。`approve` が接続していない場合、または 5 分以内に答えがない場合、または `call` が取り消された場合は拒否します。`approve` の接続を待つ間の質問は、接続した時点で表示します。
- 前面のセッションの動作は変えません。端末のない前面のセッションは、今と同じく拒否します。
- `session status` の JSON に `confirm` の値として `approve` (切り離したセッションの確認) を加えます。
- **制限 (ドキュメントに記載)**: `approve` の端末の検査は、エージェントの `call` から誤って承認されることを防ぐためのものです。端末を偽装して `approve` を実行するプログラムを防ぐものではありません。

### CLI の KEY:=JSON (BL-045)

- `backscratcher call` に `KEY:=JSON` を追加します。値を JSON として読み、入力スキーマの型 (配列、オブジェクト、数値、真偽値、文字列) と照らします。合わない場合は、キーと期待する型を示すエラーです。
- `KEY:=@FILE` (ファイルの内容) と `KEY:=@-` (標準入力) も JSON として読みます。
- 同じキーの `KEY=VALUE` (配列の要素の追加) と `KEY:=JSON` の混在はエラーです。
- 文字列の配列の `KEY=VALUE` で、値が `[` で始まり JSON の文字列の配列として読める場合は、値を今と同じく 1 つの要素として扱い、標準エラーに「`KEY:=` を使うと JSON の配列として渡せる」と案内します。
- キーの名前に `:` を含むツールの引数はないため、`KEY:=` は既存の呼び出しと衝突しません。

## ドキュメントの更新

日本語版 (`docs/ja/`) を先に更新し、同じコミットで英語版 (`docs/en/`) に反映します。

| 文書 | 内容 |
| --- | --- |
| `tools.md` | `container_list`、`container_logs`、`sched_list`、`batch_call` (新しい節)。検証済みの範囲と制限 |
| ツールの一覧、`--read-only`・`--tools` の説明、ツールの数を書いている文書 (`README.md`、`reference.md` など) | 新しいツールの追加 |
| `client.md` | `session start` の既定の名前、長いパスでの切り替え、`session approve`、`KEY:=JSON`。検証済みの範囲と制限 |
| `internal/tools/help/`、`backscratcher` の使い方の表示 | 該当する説明 |

Table: ドキュメントの更新

## テスト

| 対象 | テスト |
| --- | --- |
| `BL-046` | テスト用の Engine API のサーバー (Unix ソケットで待ち受ける `httptest`) による一覧、`inspect`、多重化したログと TTY のログ、`since`・`grep`、ポリシーによる拒否、接続できない場合のエラー。Linux のランナーの Docker での実測 (`hello-world` などを起動。Docker がなければ省く) |
| `BL-047` | 用意した cron のファイルの木による解析 (`/etc/cron.d` の利用者の列、環境変数の行、読めないファイル)、記録した `systemctl` の出力の解析 (JSON と表)。Linux のランナーでの `systemctl list-timers` の実測、Windows のランナーでのタスク スケジューラーの実測 |
| `BL-048` | 複数のツールの結果の順、対象外のツールと未知のツールの `error`、確認の要るツールの `error`、出力の上限の配分、取り消し、各件の監査ログ、`triage` の 5 件 |
| `BL-042` | `BACKSCRATCHER_SESSION` を設定した `session start` の名前 |
| `BL-043` | 長い `XDG_RUNTIME_DIR` での切り替え、切り替え先でも超える場合と `BACKSCRATCHER_SESSION_DIR` を指定した場合のエラー、`session list` が両方を見ること |
| `BL-044` | 疑似端末 (`internal/pty`) で動かした `approve` による承認と拒否、`approve` がない場合の拒否、5 分の時間切れ (テストでは短くする)、`call` の取り消し、2 つ目の `approve`、端末でない場合の終了コード 2 |
| `BL-045` | `KEY:=JSON` の各型、型の不一致、`KEY:=@FILE`、混在のエラー、案内の表示 |

Table: テスト

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. 各フェーズの PR 上の GitHub Actions CI 全 14 ジョブが通過すること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプが最終仕様と一致し、`AGENTS.md` の文書規約に適合していること。CI で確認できない環境の項目 (Podman、Windows の Docker、systemd の古い版など) は「未検証」と記載すること
5. 問題がなければ両フェーズの完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映します。
- フェーズ 1、フェーズ 2 は、それぞれ実装用のブランチ (別の worktree) で課題ごとにコミットし、別の PR にします。変更するファイルは重ならないため、並行して実装し、フェーズ 1 から順にマージします。
- 作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います。
- 各 PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| Engine API のソケットの権限 (root と同等) と読み取りだけの要求 | `docs/ja/tools.md` (英語版も) |
| `batch_call` の各件に単独の呼び出しと同じ検査と監査を当てること | `docs/ja/tools.md` (英語版も)、`batch_call` のコード コメント |
| 確認の答えを `call` から受け取らない前提と、`approve` の端末の検査の範囲 | `docs/ja/client.md` (英語版も)、`internal/session/confirm.go` のコード コメント |

Table: 永続的知見の反映計画
