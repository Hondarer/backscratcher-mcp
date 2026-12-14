<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-15 05:37:05 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261214-backlog-iteration14-overview.md`、`261214-backlog-iteration14-discussion.md` (削除あり)
下流文書: `261214-backlog-iteration14-design.md`、`261214-backlog-iteration14-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の決定事項の記録として扱います。
-->

# 261214 残課題対策 14 簡易 ADR

ファイル名: `261214-backlog-iteration14-lightadr.md`

この文書は、検討で得られた事実、ユーザーの選択とコメント、および現時点で有効な決定事項をまとめた簡易 ADR (Architectural Decision Record) です。

## 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-案件の起点と対策元残課題一覧) | 案件の起点と対策元残課題一覧 | 2026-12-14 | 対話での指示 |
| [LADR-002](#ladr-002-本案件の対象範囲) | 本案件の対象範囲 | 2026-12-15 | [Q-001](261214-backlog-iteration14-discussion.md#q-001-本案件の対象範囲) |
| [LADR-003](#ladr-003-推進体制と委譲順序および事前承認) | 推進体制と委譲順序および事前承認 | 2026-12-15 | [Q-002](261214-backlog-iteration14-discussion.md#q-002-推進体制と委譲方針)、[Q-009](261214-backlog-iteration14-discussion.md#q-009-kiro-cli-と-claude-の利用上限) |
| [LADR-004](#ladr-004-検証範囲とリリース方針) | 検証範囲とリリース方針 | 2026-12-14 | [Q-003](261214-backlog-iteration14-discussion.md#q-003-検証範囲とリリース方針) |
| [LADR-005](#ladr-005-同時実行数とジョブ数の上限) | 同時実行数とジョブ数の上限 | 2026-12-14 | [Q-004](261214-backlog-iteration14-discussion.md#q-004-bl-004-上限オプションの構成と対象ツール)、[Q-005](261214-backlog-iteration14-discussion.md#q-005-bl-004-上限の既定値)、[Q-006](261214-backlog-iteration14-discussion.md#q-006-bl-004-上限到達時の挙動) |
| [LADR-006](#ladr-006-書き込み未完了時の後続操作) | 書き込み未完了時の後続操作 | 2026-12-15 | [Q-007](261214-backlog-iteration14-discussion.md#q-007-bl-005-書き込み未完了時の後続操作)、[Q-010](261214-backlog-iteration14-discussion.md#q-010-bl-005-の初期入力直後の-job_write-の競合) |
| [LADR-007](#ladr-007-job_read-のイベント駆動待機と-until-照合範囲) | `job_read` のイベント駆動待機と `until` 照合範囲 | 2026-12-14 | [Q-008](261214-backlog-iteration14-discussion.md#q-008-bl-006-job_read-の-until-判定範囲) |

## LADR-001 案件の起点と対策元残課題一覧

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

`docs/prompts/current/` に残る残課題一覧の消化を継続する必要がありました。

### 得られた事実

- `docs/prompts/current/` には `261213-broad-review-*.md` のみが配置されています。継続案件 `261214-backlog-iteration13` は完了し、`docs/prompts/past/` へ移動済みです (`main` `329f709`)。
- [261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md) の全 63 件のうち `BL-001`・`BL-008`・`BL-012` が対応済み、残る 60 件が未着手です。うち優先度「高」は `BL-002`〜`BL-007`、`BL-009` の 7 件です。

### 決定

- 本案件を `261214-backlog-iteration14` として起票し、`agree-before-implement` スキルに従って [261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md) を対策元とする前提合意から開始します。
- 対象範囲と推進体制は [261214-backlog-iteration14-discussion.md](261214-backlog-iteration14-discussion.md) の Q&A で合意します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 21:01 | 対話での指示 (Tetsuo Honda) | agree-before-implement スキルを読み込み、残件消化計画を推進 | 「agree-before-implement スキルをロードし、docs/prompts/current の残件消化計画を推進してください。」 | 新規に決定 |

## LADR-002 本案件の対象範囲

決定者: Tetsuo Honda  
最終更新日: 2026-12-15

### 背景と課題

対策元残課題一覧の優先度「高」未着手課題 (`BL-002`〜`BL-007`、`BL-009`) のうち、本案件で対処する範囲を決める必要がありました。

### 得られた事実

- `main` (`329f709`) の [jobs.go](../../../internal/jobs/jobs.go) には実行中ジョブ数の上限がなく、`Job.Write` はタイムアウト後も `stdinMu` を保持したまま書き込みを続けます。
- `main` (`329f709`) の [exec.go](../../../internal/tools/exec.go) の `waitForOutput` は 50 ms の `time.Ticker` で出力を確認し、変化があると `offset` 以降のリング バッファ全体を読み直します。

### 決定

- 本案件の対象は `BL-004` (`exec_run` と `job_start` の同時実行数・アクティブジョブ数上限)、`BL-005` (`Job.Write` タイムアウト後の `stdinMu` 占有解消)、`BL-006` (`job_read` の 50 ms 全文コピー ポーリングのイベント駆動化) の 3 課題です。
- 作業中に摘出した本案件の残課題 `BL-001` (`TestNetCheckNoCertRequestDoesNotWait` の `-race` 時の失敗) も対象とし、原因の深掘りと対策を本案件で行います。
- `BL-002`・`BL-003`・`BL-007`・`BL-009` は本案件の対象外とし、対策元残課題一覧に未着手のまま残します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 21:06 | [Q-001](261214-backlog-iteration14-discussion.md#q-001-本案件の対象範囲) (Tetsuo Honda) | A: ジョブ実行のリソース保護 3 件 | なし | 新規に決定 |
| 2026-12-15 04:56 | 第 3 ゲート (Tetsuo Honda) | 本案件の残課題 `BL-001` を本案件で対処 | 「レースコンディションの深掘りと対策を本案件で行うこと」 | 対象に本案件の残課題 `BL-001` を追加 |

## LADR-003 推進体制と委譲順序および事前承認

決定者: Tetsuo Honda  
最終更新日: 2026-12-15

### 背景と課題

本案件の推進体制、作業の委譲順序と利用上限、安全性オプションと git 操作の事前承認範囲を決める必要がありました。

### 得られた事実

- 前案件 `261214-backlog-iteration13` は `agy` が推進役となり、`grok` → `claude` → `kiro-cli` の順で委譲しました。

### 決定

- 本セッション (Claude Code) が推進・管理・レビュー・git 操作を担います。
- 作業は `grok` → `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲します。
- `grok` は週間利用量の 60% 程度までとします。`kiro-cli` と `claude` には上限を設けず、リミットに達した場合は次の委譲先へ移り、すべて尽きたら報告して停止します。
- Fable による調査が必要な作業は `claude` を選びます。本案件の残課題 `BL-001` の調査と対策には Fable (`claude --model fable`) を使います。
- 委譲先の安全性オプション解除と、git 操作 (ブランチ作成、コミット、push、PR 作成、確認後の `main` マージ) を事前承認とします。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 21:06 | [Q-002](261214-backlog-iteration14-discussion.md#q-002-推進体制と委譲方針) (Tetsuo Honda) | D: その他 | 「本セッション (Claude Code) が推進・管理・レビュー・git 操作を担い、作業は (`grok` → `kiro-cli` `auto`/`sonnet5.5`/`opus5.5` → `claude` `sonnet5.5`/`opus5.5`) の順で委譲する。委譲先の安全性オプション解除と git 操作は事前承認とする。grokは週間利用量の60%程度まで。」 | 新規に決定 |
| 2026-12-14 21:11 | [Q-009](261214-backlog-iteration14-discussion.md#q-009-kiro-cli-と-claude-の利用上限) (Tetsuo Honda) | A: `kiro-cli` と `claude` には上限を設けない | 「kiro-cliには充分な予算がある。Fableでの調査が必要な場合はClaudeを選択。」 | 上限と Fable 調査時の選択条件を追記 |
| 2026-12-15 04:56 | 第 3 ゲート (Tetsuo Honda) | 本案件の残課題 `BL-001` に Fable を利用 | 「Fable 利用を許可します」 | `BL-001` の調査と対策での Fable 利用を追記 |

## LADR-004 検証範囲とリリース方針

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

本案件の受入条件となる検証範囲と、完了後の GitHub Release 発行方針を決める必要がありました。

### 得られた事実

- 前 2 案件はローカル `make check` と CI 全 14 ジョブ通過を受入条件とし、完了後に `v20261214.0.0`・`v20261214.1.0` を発行しました。

### 決定

- ローカル `make check` と PR 上の GitHub Actions CI 全 14 ジョブ通過を受入条件とします。
- 問題がなければ案件完了後に GitHub Release を発行します。最終実行は第 3 ゲートで判断します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 21:06 | [Q-003](261214-backlog-iteration14-discussion.md#q-003-検証範囲とリリース方針) (Tetsuo Honda) | A: `make check` と CI 全 14 ジョブ通過、完了後にリリース | なし | 新規に決定 |

## LADR-005 同時実行数とジョブ数の上限

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

`BL-004` の対処として、上限オプションの構成、既定値、上限到達時の挙動を決める必要がありました。

### 得られた事実

- `main` (`329f709`) では `job_start` (`jobs.Manager.Start`) と `exec_run` (`proc.Run`) のいずれも実行数を数えていません。終了済みジョブは 50 件まで保持されます。
- ユーザー コマンドを起動するツールは `exec_run`・`exec_sudo`・`job_start` です。調査ツールも内部で `proc.Run` を使いますが、起動するのは固定のコマンドです。

### 決定

- ターゲット起動オプション `--max-jobs` (実行中の `job_start` ジョブ数の上限) と `--max-exec` (実行中の `exec_run`・`exec_sudo` 呼び出し数の上限) を追加します。調査ツール内部の固定コマンドは数えません。
- 既定値は `--max-jobs 32`、`--max-exec 16` とし、`0` で無制限とします。
- 上限に達した状態の `job_start`・`exec_run`・`exec_sudo` は即時エラーとします。エラー文には実行中ジョブの ID とコマンドの一覧、および `job_stop` の案内を含めます。`exec_run`・`exec_sudo` のエラー文には上限値とオプション名を示します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 21:11 | [Q-004](261214-backlog-iteration14-discussion.md#q-004-bl-004-上限オプションの構成と対象ツール) (Tetsuo Honda) | A: `--max-jobs` と `--max-exec` の 2 オプション | なし | 新規に決定 |
| 2026-12-14 21:11 | [Q-005](261214-backlog-iteration14-discussion.md#q-005-bl-004-上限の既定値) (Tetsuo Honda) | A: 既定で有効 (32 / 16、`0` で無制限) | なし | 既定値を追記 |
| 2026-12-14 21:11 | [Q-006](261214-backlog-iteration14-discussion.md#q-006-bl-004-上限到達時の挙動) (Tetsuo Honda) | A: 即時エラー | なし | 上限到達時の挙動を追記 |

## LADR-006 書き込み未完了時の後続操作

決定者: Tetsuo Honda  
最終更新日: 2026-12-15

### 背景と課題

`BL-005` の対処として、`job_write` のタイムアウト後に前の入力が書き込み中のまま後続操作が来たときの挙動を決める必要がありました。

### 得られた事実

- `main` (`329f709`) の `Job.Write` はタイムアウト後もバックグラウンドで書き込みを続け、その間 `stdinMu` を保持します。後続の `job_write` と `CloseStdin` は同じロックを待ちます。
- パイプの順序上、未送信の入力より先に EOF を届けることはできません。
- `main` (`5bbfe5b`) では、`job_start` の初期入力を書くゴルーチンが動く前に届いた `job_write` が、パイプに入る量の入力でも即時エラーになりました (`GOMAXPROCS=1` で 100 回中 95 回)。

### 決定

- 前の入力が書き込み中の間に届いた後続の入力は、前の書き込みの完了を自分の待ち時間 (`job_write` の既定 10 秒) 内で待ち、終われば続けて書きます。待ち時間内に終わらなければエラーとします。待つ間ロックは保持しません。`job_start` は初期入力の書き込みを待たずに戻ります。
- 書き込み中の `close` は、未送信分を書き終えた時点で EOF を送るよう予約して即時に戻ります。
- `job_stop` とジョブ終了は、書き込みの完了を待たずにパイプを閉じます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 21:11 | [Q-007](261214-backlog-iteration14-discussion.md#q-007-bl-005-書き込み未完了時の後続操作) (Tetsuo Honda) | A: 後続入力は即時エラー、`close` は予約 | なし | 新規に決定 |
| 2026-12-15 05:37 | [Q-010](261214-backlog-iteration14-discussion.md#q-010-bl-005-の初期入力直後の-job_write-の競合) (Tetsuo Honda) | A: `job_write` は前の書き込みの完了を自分の待ち時間内で待つ | なし | 後続入力の即時エラーを、待ち時間内に前の書き込みが終わらない場合のエラーへ変更 |

## LADR-007 job_read のイベント駆動待機と until 照合範囲

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

`BL-006` の対処として、`job_read` の待機方式と `until` の照合範囲を決める必要がありました。

### 得られた事実

- `main` (`329f709`) の `waitForOutput` は 50 ms ごとに出力サイズを確認し、増えていれば `offset` 以降のリング バッファ全体 (最大 512 KiB) をコピーして照合をやり直します。
- 現行の `until` は `offset` 以降でリングが保持している出力のどこかに一致したら戻る仕様で、複数行にまたがる正規表現も一致します。

### 決定

- `job_read` の待機は 50 ms ポーリングをやめ、出力の書き込み通知、ジョブ終了、期限、キャンセルで待機します。
- `until` は新着分と、その直前 64 KiB の重なりだけを照合します。一致範囲が 64 KiB を超える正規表現は検出対象外とし、ツール説明と文書に明記します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-14 21:11 | [Q-008](261214-backlog-iteration14-discussion.md#q-008-bl-006-job_read-の-until-判定範囲) (Tetsuo Honda) | A: 書き込み通知で待機し、新着分と直前 64 KiB を照合 | なし | 新規に決定 |
