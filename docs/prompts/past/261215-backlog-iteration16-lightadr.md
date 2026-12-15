<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-15 14:40:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261215-backlog-iteration16-overview.md`、`261215-backlog-iteration16-discussion.md`
下流文書: `261215-backlog-iteration16-design.md` (案件の `backlog.md` は残課題なしのため作成せず)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の決定事項の記録として扱います。
-->

# 261215 残課題対策 16 簡易 ADR

ファイル名: `261215-backlog-iteration16-lightadr.md`

## 決定事項一覧

| ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-案件の起点と対策元残課題一覧) | 案件の起点と対策元残課題一覧 | 2026-12-15 | ユーザー指示 (対話) |
| [LADR-002](#ladr-002-本案件の対象範囲) | 本案件の対象範囲 | 2026-12-15 | [Q-001](261215-backlog-iteration16-discussion.md#q-001-本案件の対象範囲) |
| [LADR-003](#ladr-003-推進体制と委譲順序および事前承認) | 推進体制と委譲順序および事前承認 | 2026-12-15 | [Q-002](261215-backlog-iteration16-discussion.md#q-002-推進体制と委譲方針) |
| [LADR-004](#ladr-004-検証範囲とリリース方針) | 検証範囲とリリース方針 | 2026-12-15 | [Q-003](261215-backlog-iteration16-discussion.md#q-003-検証範囲とリリース方針) |
| [LADR-005](#ladr-005-bl-007-異常終了時の名前解決の設定の回復) | BL-007 異常終了時の名前解決の設定の回復 | 2026-12-15 | [Q-004](261215-backlog-iteration16-discussion.md#q-004-bl-007-異常終了時に残る名前解決の設定の回復方法) |
| [LADR-006](#ladr-006-bl-015-クライアント-プロキシのアイドルタイムアウトの設定) | BL-015 クライアント プロキシのアイドルタイムアウトの設定 | 2026-12-15 | [Q-005](261215-backlog-iteration16-discussion.md#q-005-bl-015-クライアント-プロキシのアイドルタイムアウトの設定方法) |
| [LADR-007](#ladr-007-bl-014-平文-http-の接続の再利用) | BL-014 平文 HTTP の接続の再利用 | 2026-12-15 | [Q-006](261215-backlog-iteration16-discussion.md#q-006-bl-014-平文-http-の-keep-alive-の範囲) |

## LADR-001 案件の起点と対策元残課題一覧

決定者: Tetsuo Honda  
最終更新日: 2026-12-15

### 背景と課題

前案件 `261215-backlog-iteration15` の完了後、対策元残課題一覧の未着手課題を引き続き消化する必要がありました。

### 得られた事実

- 対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) では、優先度「高」の未着手は `BL-007` の 1 件で、優先度「中」「低」の課題 (`BL-010`、`BL-011`、`BL-013`〜`BL-063`) が未着手です (`main` `c03dde9`)。
- 前案件 `261215-backlog-iteration15` は第 3 ゲートで承認され、`v20261215.1.0` を発行しました。

### 決定

- 本案件 `261215-backlog-iteration16` は、対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の未着手課題を対策する継続案件として開始します。
- 対象範囲は [Q-001](261215-backlog-iteration16-discussion.md#q-001-本案件の対象範囲) で決めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-15 12:47 | 対話 (Tetsuo Honda) | 次案件の開始 | 「次の案件を進めましょう」 | 新規に決定 |

## LADR-002 本案件の対象範囲

決定者: Tetsuo Honda  
最終更新日: 2026-12-15

### 背景と課題

対策元残課題一覧の未着手課題のうち、本案件で対処する範囲を決める必要がありました。

### 得られた事実

- 優先度「高」の未着手は `BL-007` (Windows `--remote-dns-configure` の異常終了時の NRPT 残留) の 1 件です。
- `main` (`c03dde9`) の [gateway.go](../../../internal/clientproxy/gateway.go) は、アイドルタイムアウトを 5 分に固定し (`BL-015`)、平文 HTTP の転送で Keep-Alive を無効にしています (`BL-014`)。

### 決定

- 本案件の対象は `BL-007`、`BL-014` (クライアント プロキシの平文 HTTP の Keep-Alive)、`BL-015` (クライアント プロキシのアイドルタイムアウトの設定) の 3 課題です。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-15 12:54 | [Q-001](261215-backlog-iteration16-discussion.md#q-001-本案件の対象範囲) (Tetsuo Honda) | A: `BL-007`、`BL-014`、`BL-015` | 「3件ともA,A,Aで。」 | 新規に決定 |

## LADR-003 推進体制と委譲順序および事前承認

決定者: Tetsuo Honda  
最終更新日: 2026-12-15

### 背景と課題

本案件の推進体制、作業の委譲順序と利用上限、安全性オプションと git 操作の事前承認範囲を決める必要がありました。

### 得られた事実

- 前案件 `261215-backlog-iteration15` の体制 ([LADR-003](../past/261215-backlog-iteration15-lightadr.md#ladr-003-推進体制と委譲順序および事前承認)) で、全 PR を CI 全 14 ジョブ通過でマージしました。

### 決定

- 本セッション (Claude Code) が推進・管理・レビュー・git 操作を担います。
- 作業は `grok` → `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲します。
- `grok` は週間利用量の 60% 程度までとします。`kiro-cli` と `claude` には上限を設けず、リミットに達した場合は次の委譲先へ移り、すべて尽きたら報告して停止します。
- Fable による調査が必要な作業は `claude` (`claude --model fable`) を選びます。
- 委譲先の安全性オプション解除と、git 操作 (ブランチ作成、コミット、push、PR 作成、確認後の `main` マージ) を事前承認とします。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-15 12:54 | [Q-002](261215-backlog-iteration16-discussion.md#q-002-推進体制と委譲方針) (Tetsuo Honda) | A: 前案件と同じ | 「3件ともA,A,Aで。」 | 新規に決定 |

## LADR-004 検証範囲とリリース方針

決定者: Tetsuo Honda  
最終更新日: 2026-12-15

### 背景と課題

本案件の受入条件 (検証範囲) とリリース方針を決める必要がありました。`BL-007` は Windows ホスト全体の名前解決に関わり、CI で確認できる範囲に制約があります。

### 得られた事実

- 前案件は、単体テスト、ローカルの `make check`、PR 上の CI 全 14 ジョブ、日英ドキュメントと埋め込みヘルプの一致を受入条件とし、完了後に `v20261215.1.0` を発行しました。
- `main` (`c03dde9`) には NRPT を扱う自動テストがありません。

### 決定

- 受入条件は、追加・変更した仕様に対応する単体テストの通過、ローカルの `make check` の通過、PR 上の CI 全 14 ジョブの通過、日英ドキュメント (`docs/ja/`、`docs/en/`) と埋め込みヘルプが最終仕様と一致し `AGENTS.md` の文書規約に適合することです。
- CI で確認できない Windows の項目は、ドキュメントの検証済みの範囲に「未検証」と記載します (Windows 実機での確認は受入条件に含めません)。
- 案件完了後に GitHub Release を発行します (最終実行は第 3 ゲートで判断)。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-15 12:54 | [Q-003](261215-backlog-iteration16-discussion.md#q-003-検証範囲とリリース方針) (Tetsuo Honda) | A: 前案件と同じ、CI で確認できない項目は未検証と記載、完了後にリリース | 「3件ともA,A,Aで。」 | 新規に決定 |

## LADR-005 BL-007 異常終了時の名前解決の設定の回復

決定者: Tetsuo Honda  
最終更新日: 2026-12-15

### 背景と課題

Windows の接続先で `--remote-dns-configure` を使った backscratcher が異常終了すると、NRPT ルール (すべての名前を `127.0.0.1` へ送る) が残り、再起動か次回起動までホスト全体の名前解決が止まります。

### 得られた事実

- `main` (`c03dde9`) の `internal/remotedns/osconfig_windows.go` は、揮発性のレジストリ キーに NRPT ルールを作り、`Comment` に所有プロセスの PID を入れます。通常の終了では取り消し処理がルールと経路を消し、次回起動時には `cleanStale` が所有プロセスの動いていないルールを消します。
- backscratcher は起動時に自身を Job Object (`JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE`) へ入れるため (`internal/proc/proc_windows.go` の `KillChildrenOnExit`)、そのままでは子プロセスは backscratcher と一緒に終了します。`session start --detach` は `CREATE_BREAKAWAY_FROM_JOB` で Job からの離脱を試み、許されない場合は離脱せずに起動します (`internal/session/os_windows.go`)。

### 決定

- 見張りのプロセスと、手動の掃除サブコマンドの両方を用意し、次回起動時の `cleanStale` も残します。
- 見張りのプロセスは、プロセスのツリーから切り離して起動し、backscratcher の終了後に残ったルールと経路を消します。切り離せない環境では、見張りを置かずに警告を出し、手動の掃除サブコマンドを案内します。
- サブコマンド名、見張りの起動方法、切り離せない場合の扱いの詳細は最終仕様で決めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-15 14:12 | [Q-004](261215-backlog-iteration16-discussion.md#q-004-bl-007-異常終了時に残る名前解決の設定の回復方法) (Tetsuo Honda) | A: 見張りのプロセスと手動の掃除コマンドの両方 | 「A, A, A で」 | 新規に決定 |

## LADR-006 BL-015 クライアント プロキシのアイドルタイムアウトの設定

決定者: Tetsuo Honda  
最終更新日: 2026-12-15

### 背景と課題

クライアント プロキシの無通信タイムアウトが 5 分固定で、長時間無出力の応答 (SSE、LLM のストリーミング) が切れます。

### 得られた事実

- `main` (`c03dde9`) の `internal/clientproxy/gateway.go` の `idleTimeout` (5 分) は、`bridge` 側の `CONNECT` の中継と平文 HTTP の本文に使われ、target 側 (`target.go`) も同じ定数を使っています。
- `bridge` と target の間では、チャネルの開始時に `hello` フレームを交換しています。`hello` の JSON は未知のフィールドを無視して読まれます (`internal/channel/wire.go` の `decodeJSON`)。
- 非 DNS の同時ストリームの上限は固定の 56 本 (`channel.MaxNonDNSStreams`) で、変更するオプションはありません。

### 決定

- `bridge` にアイドルタイムアウトのオプションを追加します。既定は 5 分のまま、`0` で無効とします。
- 指定した値は `bridge` から target 側へ伝え、両側の無通信の判定に同じ値を使います。
- オプション名と伝え方の詳細は最終仕様で決めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-15 14:12 | [Q-005](261215-backlog-iteration16-discussion.md#q-005-bl-015-クライアント-プロキシのアイドルタイムアウトの設定方法) (Tetsuo Honda) | A: `bridge` にオプションを追加 (既定 5 分、`0` で無効) | 「A, A, A で」 | 新規に決定 |

## LADR-007 BL-014 平文 HTTP の接続の再利用

決定者: Tetsuo Honda  
最終更新日: 2026-12-15

### 背景と課題

クライアント プロキシの平文 HTTP で、target 側が要求 1 件ごとに `bridge` へのストリームを開閉し、`bridge` 側も宛先への接続を要求ごとに開閉します。小さな要求が続く用途で遅くなり、同時ストリーム数の上限に近づきます。

### 得られた事実

- `main` (`c03dde9`) の target 側 (`internal/clientproxy/target.go` の `serveRequest`) は、`DisableKeepAlives: true` で要求ごとにストリームを開きます。
- `bridge` 側 (`gateway.go` の `serveHTTP`) は 1 本のストリームで複数の要求を順に読みますが、宛先の許可の検査はストリームを開くとき (`open`) だけで、宛先への接続は `DisableKeepAlives: true` で要求ごとに開閉します。

### 決定

- `bridge` へのストリームと宛先への接続の両方を再利用します。target 側は、利用者の 1 接続から同じ宛先 (ホストとポート) へ続く要求に同じストリームを使います。
- 宛先の許可の検査と監査の記録は、要求ごとに行います。`proxy_rules_update` のときは、使われていないストリームと接続を閉じます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-15 14:12 | [Q-006](261215-backlog-iteration16-discussion.md#q-006-bl-014-平文-http-の-keep-alive-の範囲) (Tetsuo Honda) | A: ストリームと宛先への接続の両方を再利用 | 「A, A, A で」 | 新規に決定 |
