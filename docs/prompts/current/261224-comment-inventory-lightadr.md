<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-25 15:21:19 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53RvKPTnm897B22P7KU
稼働 OS: Windows
上流文書: `261224-comment-inventory-overview.md`、`261224-comment-inventory-discussion.md` (削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の決定事項の記録として扱います。
-->

# 261224 文書とコメントの棚卸 簡易 ADR

この文書は、検討で得られた事実、ユーザーの選択とコメント、および現時点で有効な決定事項をまとめた簡易 ADR (Architectural Decision Record) です。

## 決定事項一覧

Table: 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-案件の対象と進め方) | 案件の対象と進め方 | 2026-12-25 | 対話での指示、[Q-002](261224-comment-inventory-discussion.md#q-002-過去の記録の扱い) |
| [LADR-002](#ladr-002-週間の利用枠を残す量) | 週間の利用枠を残す量 | 2026-12-25 | 対話での指示 |
| [LADR-003](#ladr-003-指摘のうち直す範囲) | 指摘のうち直す範囲 | 2026-12-25 | [Q-001](261224-comment-inventory-discussion.md#q-001-指摘のうち直す範囲) |
| [LADR-004](#ladr-004-過去の記録の扱い) | 過去の記録の扱い | 2026-12-25 | [Q-002](261224-comment-inventory-discussion.md#q-002-過去の記録の扱い) |
| [LADR-005](#ladr-005-直し始める時期) | 直し始める時期 | 2026-12-25 | [Q-003](261224-comment-inventory-discussion.md#q-003-直し始める時期) |
| [LADR-006](#ladr-006-コードやテストの動作に関わる指摘の扱い) | コードやテストの動作に関わる指摘の扱い | 2026-12-25 | [Q-004](261224-comment-inventory-discussion.md#q-004-コードやテストの動作に関わる指摘の扱い) |
| [LADR-007](#ladr-007-修正の担当) | 修正の担当 | 2026-12-25 | [Q-005](261224-comment-inventory-discussion.md#q-005-修正の担当) |
| [LADR-008](#ladr-008-fs_copy-のディレクトリの権限) | fs_copy のディレクトリの権限 | 2026-12-25 | [Q-006](261224-comment-inventory-discussion.md#q-006-fs_copy-のディレクトリの権限) |
| [LADR-009](#ladr-009-アダプターを使えないときの通知) | アダプターを使えないときの通知 | 2026-12-25 | [Q-007](261224-comment-inventory-discussion.md#q-007-アダプターを使えないときの通知) |
| [LADR-010](#ladr-010-archive_read-の続きの位置) | archive_read の続きの位置 | 2026-12-25 | [Q-008](261224-comment-inventory-discussion.md#q-008-archive_read-が途中で切れた行を返すときの続きの位置) |
| [LADR-011](#ladr-011-call-の---json-に-null-を渡したとき) | call の --json に null を渡したとき | 2026-12-25 | [Q-009](261224-comment-inventory-discussion.md#q-009-call-の---json-に-null-を渡したとき) |
| [LADR-012](#ladr-012-backscratcher_dns_trace-が空文字列のとき) | BACKSCRATCHER_DNS_TRACE が空文字列のとき | 2026-12-25 | [Q-010](261224-comment-inventory-discussion.md#q-010-backscratcher_dns_trace-が空文字列のとき) |
| [LADR-013](#ladr-013-windows-のソケット一覧のプロセス名) | Windows のソケット一覧のプロセス名 | 2026-12-25 | [Q-011](261224-comment-inventory-discussion.md#q-011-windows-のソケット一覧のプロセス名) |
| [LADR-014](#ladr-014-windows-の-svc_control-の-restart) | Windows の svc_control の restart | 2026-12-25 | [Q-012](261224-comment-inventory-discussion.md#q-012-windows-の-svc_control-の-restart) |
| [LADR-015](#ladr-015-container_logs-のログが-64-mib-を超えたとき) | container_logs のログが 64 MiB を超えたとき | 2026-12-25 | [Q-013](261224-comment-inventory-discussion.md#q-013-container_logs-のログが-64-mib-を超えたとき) |
| [LADR-016](#ladr-016-svc_list-の-state-に渡せる値) | svc_list の state に渡せる値 | 2026-12-25 | [Q-014](261224-comment-inventory-discussion.md#q-014-svc_list-の-state-に渡せる値) |
| [LADR-017](#ladr-017-日本語の-windows-での-dns-の設定の取得) | 日本語の Windows での DNS の設定の取得 | 2026-12-25 | [Q-015](261224-comment-inventory-discussion.md#q-015-日本語の-windows-での-dns-の設定の取得) |
| [LADR-018](#ladr-018-残課題の対策) | 残課題の対策 | 2026-12-25 | 対話での指示 |

## LADR-001 案件の対象と進め方

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

リポジトリの Markdown とソース コードのコメントを棚卸するにあたり、担当、モデル、進め方、記録の置き場所を決める必要がありました。

### 得られた事実

- `agy` 1.6.3 の `agy models` の一覧に、`gemini-helium-xhigh` があります。

### 決定

- `docs/prompts/past/` を除くすべての Markdown と、すべてのソース コードのコメントを棚卸します。
- 棚卸は `agy` に依頼し、モデルは `gemini-helium-xhigh` を使います。
- `agree-before-implement` スキルの手順で進め、案件ファイルを `docs/prompts/current/` に置きます。進行の管理は claude code が行います。
- 調査は検討用 Markdown の作成の前後どちらで行ってもよく、結果を記録に残します。

### 経緯

Table: LADR-001 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-24 07:02 | 対話での指示 | `agy` (`gemini-helium-xhigh`) による棚卸の案件の開始と、スキルの使用 | 「調査は discussion ファイル作成前でも作成後でもよいが、記録に残すこと。」 | 新規に決定 |
| 2026-12-25 07:03 | [Q-002](261224-comment-inventory-discussion.md#q-002-過去の記録の扱い) | A: 過去の記録を対象にしない | なし | 棚卸の対象から `docs/prompts/past/` を除外 |

## LADR-002 週間の利用枠を残す量

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

棚卸の全量を流すと、`agy` の週間の利用枠を使い切る見込みです。どこまで使ってよいかを決める必要がありました。

### 得られた事実

- 2026-12-24 07:02 の時点で、Gemini のモデルの週間の枠の残りは 41% でした。枠は 2026-12-27 08:32 に回復します (`agy usage`)。
- 計測した 4 分担は、1 分担あたり週間の枠の 2〜3% を使いました。

### 決定

残りの調査では、週間の利用枠を使い切ってかまいません。分担は並行させず、1 つずつ `agy` に依頼します。

### 経緯

Table: LADR-002 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-24 07:21 | 対話での指示 | 週間の枠を 10% 程度残す | 「週間枠は10%程度は残しておきたい。」 | 新規に決定 |
| 2026-12-25 07:37 | 対話での指示 | 枠を使い切ってよい。1 つずつ依頼する | 「agyを使い切っていいので、残りを調査。ただし、並列度を多くすると全部が未完になるリスクがあるので、1つづつ頼んで」 | 10% 程度を残す決定を取り消し、順に実行する条件を追加 |

## LADR-003 指摘のうち直す範囲

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

依頼は棚卸で、見つかった問題を直すかどうかは決まっていませんでした。

### 得られた事実

- 27 分担のうち 14 分担の時点で、指摘は日英の重複を除いて 157 件です。内容を照らした 37 件のうち、2 件は表現の好みの範囲でした ([調査の記録](261224-comment-inventory-validation.md))。

### 決定

照合で妥当と確かめた指摘は、重要度によらずすべて直します。表現の好みの範囲のものは直しません。

### 経緯

Table: LADR-003 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 07:03 | [Q-001](261224-comment-inventory-discussion.md#q-001-指摘のうち直す範囲) | A: 妥当と確かめた指摘をすべて直す | なし | 新規に決定 |

## LADR-004 過去の記録の扱い

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

依頼は「全 md」ですが、`AGENTS.md` は過去の記録を更新しないと定めています。

### 得られた事実

- `docs/prompts/past/` の Markdown は 267 件、9.7[MB] です。
- 日英の文書 1.5[MB] の棚卸に、`agy` の週間の利用枠の約 19% を使いました。
- 過去の記録のリンク切れは、`internal/doclinks` のテストが見つけます。

### 決定

`docs/prompts/past/` は棚卸の対象にしません。リンクの検査だけを、いまのテストに任せます。

### 経緯

Table: LADR-004 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 07:03 | [Q-002](261224-comment-inventory-discussion.md#q-002-過去の記録の扱い) | A: 対象にしない | なし | 新規に決定。LADR-001 の対象も変更 |

## LADR-005 直し始める時期

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

週間の利用枠が足りず、調査が 2 回に分かれるため、先に終わった分を直し始めるかを決める必要がありました。

### 得られた事実

- 残りの 13 分担は、枠が戻る 2026-12-27 08:32 以降に調べます。

### 決定

残りの調査が終わってから、1 つの最終仕様にまとめて直します。

### 経緯

Table: LADR-005 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 07:03 | [Q-003](261224-comment-inventory-discussion.md#q-003-直し始める時期) | A: 調査が終わってからまとめて直す | なし | 新規に決定 |

## LADR-006 コードやテストの動作に関わる指摘の扱い

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

文章ではなくコードやテストの側を直す選択肢もある指摘があり、どちらを直すかを決める必要がありました。

### 得られた事実

- 前半の調査で 5 件が該当し、どれもコードで事実を確かめました ([調査の記録](261224-comment-inventory-validation.md))。

### 決定

製品のコードの動作も、この案件で直します。前半の 5 件は、次のように直します。

- `src00-04`: `Policy.DialContext` は、ポートが数値でなければ接続を拒否します。
- `src00-09`: 宛先の規則は、制御文字をすべて拒否します。
- `src00-11`: リンク経由のプログラムのテストは、テストの中でリンクを作ります。
- `tst01-01`: 文書のツール名の検査に、足りない接頭辞を加えます。
- `doc01a-15`: Unix の `fs_copy` は、コピー元の権限をそのままファイルに設定します。

### 経緯

Table: LADR-006 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 07:03 | [Q-004](261224-comment-inventory-discussion.md#q-004-コードやテストの動作に関わる指摘の扱い) | B: 製品のコードの動作も、この案件で直す | なし | 新規に決定 |

## LADR-007 修正の担当

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

棚卸の担当は `agy`、進行の管理は claude code と決まっていましたが、修正の担当は決まっていませんでした。

### 得られた事実

- 残りの 13 分担の調査で、`agy` の週間の利用枠の約 30% を使う見込みです。

### 決定

- 修正は、claude code が指摘を照合しながら行います。
- 軽い作業には、effort を low にした Claude Opus 5.6 を使います。

### 経緯

Table: LADR-007 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 07:03 | [Q-005](261224-comment-inventory-discussion.md#q-005-修正の担当) | A: claude code が直す | 「軽い作業は、Claude の Opus5.6-Low を利用してください。」 | 新規に決定 |

## LADR-008 fs_copy のディレクトリの権限

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

`fs_copy` のファイルの権限をコピー元に合わせると決めたため、コピー先に作るディレクトリの扱いも決める必要がありました。

### 得られた事実

- Unix では、`fs_copy` が作るディレクトリの権限からも `umask` の分が除かれます ([調査の記録](261224-comment-inventory-validation.md))。

### 決定

Unix の `fs_copy` は、新しく作るディレクトリにもコピー元の権限を設定します。コピーに必要な所有者の権限は、いまと同じく加えます。すでにあるディレクトリと、`make_dirs` で作る親ディレクトリの権限は変えません。

### 経緯

Table: LADR-008 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 07:19 | [Q-006](261224-comment-inventory-discussion.md#q-006-fs_copy-のディレクトリの権限) | A: ディレクトリにもコピー元の権限を設定する | なし | 新規に決定 |

## LADR-009 アダプターを使えないときの通知

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

remote-dns のアダプターを使えないという通知が、文書の説明と違い、最初の接続ではエージェントに届いていませんでした。

### 得られた事実

- `bridge` は、エージェントの接続を登録する前に接続先からこの通知を受け取ります ([調査の記録](261224-comment-inventory-validation.md))。
- `bridge` は、接続時に接続先から同じ内容を受け取り、`dns_status` の `notice` に出しています。

### 決定

エージェントが通知の水準を設定した時点で、`bridge` がこの通知を 1 回送ります。

### 経緯

Table: LADR-009 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 07:19 | [Q-007](261224-comment-inventory-discussion.md#q-007-アダプターを使えないときの通知) | A: `bridge` が通知を 1 回送るように直す | なし | 新規に決定 |

## LADR-010 archive_read の続きの位置

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

`archive_read` の展開の上限が行の途中に来ると、案内された位置から続きを読んでも、その行の残りが抜けていました。

### 得られた事実

- 3 行の gzip を上限 9 バイトで読み、行の残りが抜けることを複製で再現しました ([調査の記録](261224-comment-inventory-validation.md))。

### 決定

`archive_read` は、展開の上限が行の途中に来た場合、途中までの行を返し、`next_line_start` をその行の番号にします。

### 経緯

Table: LADR-010 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 07:19 | [Q-008](261224-comment-inventory-discussion.md#q-008-archive_read-が途中で切れた行を返すときの続きの位置) | A: 途中までの行を返し、`next_line_start` をその行の番号にする | なし | 新規に決定 |

## LADR-011 call の --json に null を渡したとき

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

`backscratcher call --json` は、説明では JSON オブジェクトを求めていますが、`null` だけを引数なしとして受け付けていました。

### 得られた事実

- 引数なしは `{}` で表せます。

### 決定

`backscratcher call --json` は、内容が `null` のときもエラーにします。

### 経緯

Table: LADR-011 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 07:19 | [Q-009](261224-comment-inventory-discussion.md#q-009-call-の---json-に-null-を渡したとき) | A: `null` もエラーにする | なし | 新規に決定 |

## LADR-012 BACKSCRATCHER_DNS_TRACE が空文字列のとき

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

環境変数 `BACKSCRATCHER_DNS_TRACE` が空文字列のとき、アダプターと DNS サーバーで記録の有無が違っていました。

### 得られた事実

- アダプターは変数があれば記録し、DNS サーバーは空文字列でなければ記録します。

### 決定

アダプターも、`BACKSCRATCHER_DNS_TRACE` が空文字列なら記録を無効にします。`0` は、いまと同じく有効とします。

### 経緯

Table: LADR-012 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 07:19 | [Q-010](261224-comment-inventory-discussion.md#q-010-backscratcher_dns_trace-が空文字列のとき) | A: アダプターも、空文字列なら記録を無効にする | なし | 新規に決定 |

## LADR-013 Windows のソケット一覧のプロセス名

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

ヘルプは、`tasklist` が拒否される接続で `net_list_listeners` を勧めていますが、このツールもプロセス名を `tasklist` から取っていました。

### 得られた事実

- `proc_list` は、外部のコマンドを使わず、Windows の API (Toolhelp) でプロセスを列挙しています。

### 決定

Windows の `net_list_listeners` と `net_list_connections` は、プロセス名を `proc_list` と同じ API で取得し、`tasklist` を使いません。

### 経緯

Table: LADR-013 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 07:19 | [Q-011](261224-comment-inventory-discussion.md#q-011-windows-のソケット一覧のプロセス名) | A: `proc_list` と同じ API で取得する | なし | 新規に決定 |

## LADR-014 Windows の svc_control の restart

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

Windows の `svc_control` の `restart` は、停止が時間内に終わらないと、開始を指示しないまま `in_progress: true` を返し、文書は操作が続くと説明していました。

### 得られた事実

- Windows では、停止だけが続き、サービスは止まったままになります ([調査の記録](261224-comment-inventory-validation.md))。
- 待ち時間は停止と開始で別に数えるため、最大で `wait_sec` の 2 倍になります。

### 決定

Windows の `restart` は、停止が `wait_sec` までに終わらず開始を指示しなかった場合、エラーを返します。エラーの文で、開始を指示していないことと、停止を確かめてから `start` を実行することを伝えます。停止と開始の待ち時間は、合計で `wait_sec` までにします。開始が時間内に終わらない場合は、いまと同じ `in_progress: true` を返します。

### 経緯

Table: LADR-014 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 14:01 | [Q-012](261224-comment-inventory-discussion.md#q-012-windows-の-svc_control-の-restart) | A: エラーにし、開始を指示していないことを伝える | なし | 新規に決定 |

## LADR-015 container_logs のログが 64 MiB を超えたとき

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

`container_logs` は、エンジンの応答が 64 MiB を超えると先頭側だけを読み、最新の行が抜けていました。

### 得られた事実

- `container_list` は、同じ上限を超えるとエラーにします ([調査の記録](261224-comment-inventory-validation.md))。

### 決定

`container_logs` は、エンジンの応答が 64 MiB を超えるとエラーを返し、`tail_lines` を減らすか `since` で範囲を絞るよう案内します。

### 経緯

Table: LADR-015 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 14:01 | [Q-013](261224-comment-inventory-discussion.md#q-013-container_logs-のログが-64-mib-を超えたとき) | A: エラーにし、範囲を絞るよう案内する | なし | 新規に決定 |

## LADR-016 svc_list の state に渡せる値

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

`svc_list` は `state` の値を検査せず、誤字でも 0 件を返していました。

### 得られた事実

- `starting`、`stopping`、`paused` でも絞り込めますが、引数の説明にありませんでした ([調査の記録](261224-comment-inventory-validation.md))。

### 決定

`svc_list` の `state` は、`running`、`stopped`、`failed`、`starting`、`stopping`、`paused`、`all` だけを受け付け、それ以外はエラーにして使える値を示します。どの OS でも同じ値を受け付けます。文書にも 7 つの値を書きます。

### 経緯

Table: LADR-016 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 14:01 | [Q-014](261224-comment-inventory-discussion.md#q-014-svc_list-の-state-に渡せる値) | A: 文書に書いた 7 つの値以外はエラーにする | なし | 新規に決定 |

## LADR-017 日本語の Windows での DNS の設定の取得

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

Windows の `net_get_config` は `ipconfig` の英語の見出しを探すため、日本語の Windows では DNS サーバーと検索ドメインが空になっていました。

### 得られた事実

- 日本語の Windows 11 で再現しました ([調査の記録](261224-comment-inventory-validation.md))。
- 同じ PC で、Windows の API (`GetAdaptersAddresses`) から DNS サーバーを取得できました。検索ドメインは、設定がないため確かめていません。

### 決定

Windows の `net_get_config` は、DNS サーバーと検索ドメインを Windows の API から取得し、`ipconfig` を使いません。

### 経緯

Table: LADR-017 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 14:01 | [Q-015](261224-comment-inventory-discussion.md#q-015-日本語の-windows-での-dns-の設定の取得) | A: Windows の API から取得する | なし | 新規に決定 |

## LADR-018 残課題の対策

決定者: Tetsuo Honda  
最終更新日: 2026-12-25

### 背景と課題

309 件の反映を終えた時点で、残課題が 6 件ありました ([残課題一覧](261224-comment-inventory-backlog.md))。このうち 3 件は、承認済みの最終仕様で範囲外としていました。

### 得られた事実

- BL-001〜BL-004 と BL-006 は、この PC と WSL で実装と検査ができます。一時ディレクトリの複製で確かめました。
- BL-005 の 3 項目のうち、64 MiB を超える実際のコンテナーのログは、WSL の Podman 4.9.4 で確かめました (79,058,890 バイトのログでエラーになり、`tail_lines` を減らすと読める)。
- BL-005 のプロセス名は、CI の `ssh-windows-space.test.sh` で確かめました。管理者でないユーザーの SSH 接続で `tasklist` が `Access denied` になり、`net_list_listeners` と `net_list_connections` はプロセス名を返しました。
- 停止に時間のかかる既存の Windows のサービスは、確かめる対象がありません。

### 決定

この環境で進められる残課題を、この案件の中でまとめて対策します。直し方は [最終仕様の「残課題の対策」](261224-comment-inventory-design.md#残課題の対策) に定め、改版した最終仕様の承認を受けてから反映します。

### 経緯

Table: LADR-018 の経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-25 15:08 | 対話での指示 | - | 「この場で推進可能な残課題はまとめてやっつけてほしい」 | 新規に決定 |
| 2026-12-25 15:54 | 改版した最終仕様の承認 | 承認 | 「承認します」 | 最終仕様のとおりに反映 |
