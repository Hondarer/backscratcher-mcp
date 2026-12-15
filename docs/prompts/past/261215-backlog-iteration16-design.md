<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-15 14:15:34 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261215-backlog-iteration16-overview.md`、`261215-backlog-iteration16-discussion.md`、`261215-backlog-iteration16-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261215 残課題対策 16 最終仕様

ファイル名: `261215-backlog-iteration16-design.md`

## 概要

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) のうち、利用中の通信が止まる問題 3 課題を対処します。

| 課題 | 内容 | 主な変更対象 |
| --- | --- | --- |
| `BL-007` | Windows の `--remote-dns-configure` の異常終了時に NRPT ルールが残り、ホスト全体の名前解決が止まる | `internal/remotedns/osconfig_windows.go`、`internal/proc/proc_windows.go`、`cmd/backscratcher/` |
| `BL-015` | クライアント プロキシの無通信タイムアウトが 5 分固定で、長時間無出力の応答が切れる | `internal/clientproxy/`、`internal/channel/` (`hello`)、`internal/bridge/` |
| `BL-014` | クライアント プロキシの平文 HTTP で、要求ごとにストリームと宛先への接続を開閉する | `internal/clientproxy/gateway.go`・`target.go`、`internal/bridge/proxy.go` |

Table: 対象課題

決定の根拠は [LADR-005](261215-backlog-iteration16-lightadr.md#ladr-005-bl-007-異常終了時の名前解決の設定の回復)、[LADR-006](261215-backlog-iteration16-lightadr.md#ladr-006-bl-015-クライアント-プロキシのアイドルタイムアウトの設定)、[LADR-007](261215-backlog-iteration16-lightadr.md#ladr-007-bl-014-平文-http-の接続の再利用) です。

## 異常終了時の名前解決の設定の回復 (BL-007)

回復の手段は次の 3 つです。上ほど利用者の操作がいらず、下ほど確実です。

| 手段 | 動く時点 | 状態 |
| --- | --- | --- |
| 見張りのプロセス | backscratcher の終了直後 | 新規 |
| 掃除のサブコマンド `backscratcher remote-dns cleanup` | 利用者または管理者が実行したとき | 新規 |
| 次回起動時の掃除 (`cleanStale`) | 次に `--remote-dns-configure` で起動したとき | 変更なし |

Table: 回復の手段

再起動で消えること (揮発性のレジストリ キーと ActiveStore の経路) は変わりません。

### 共通の掃除処理

見張りのプロセスとサブコマンドは、同じ掃除処理を使います。掃除処理は次を行い、変更ごとに 1 行の説明を返します。

1. `DnsPolicyConfig` の下で `Comment` が `backscratcher-remote-dns` または `backscratcher-remote-dns pid=N` のルールのうち、PID `N` の backscratcher が動いていないものを削除します。動いている backscratcher が持つルールは残し、そのことを返します。
2. 1 の後に `DnsPolicyConfig` が空で揮発性なら、`DnsPolicyConfig` を削除します (現行の `cleanStale` と同じ)。
3. 動いている backscratcher が持つルールが 1 つもなければ、ループバックのインターフェイスにある、メトリック 9999 の IPv4 の既定ルート (ActiveStore) を削除します。
4. 1〜3 で何か削除したら、名前解決のキャッシュを消去します。

見張りのプロセスは、対象を自分が見張るセッションのルールに絞ります (下記)。

### 見張りのプロセス

- `--remote-dns-configure` の設定が成功した後、backscratcher は自身の実行ファイルを見張り役として起動します。見張り役は環境変数 (例: `BACKSCRATCHER_REMOTE_DNS_WATCH`) で起動され、`askpass.Serve` と同じく通常の起動処理より前に分岐します。渡す情報は、見張る PID、ルールのサブキー名、ループバックの既定ルートを追加したかどうかです。
- 見張り役は、見張る PID のプロセス ハンドル (`SYNCHRONIZE`) を開いてから、準備完了を専用のパイプで親へ伝えます。親はこれを待ってから先へ進むため (最大 5 秒)、PID の再利用で別のプロセスを見張ることはありません。
- 見張り役は、SSH のセッションの標準入出力を引き継ぎません (標準入力・標準出力・標準エラーは `NUL`、準備完了のパイプは伝えた後に閉じる)。そのため、SSH のセッションの終了を妨げません。
- 親が終了すると、見張り役は、渡されたサブキー名のルールの `Comment` が `pid=<見張るPID>` のままならそのルールを削除し、ルートを追加していた場合は共通の掃除処理の 3 を行い、キャッシュを消去して終了します。通常の終了で親が消していれば、何もせずに終了します。
- 見張り役は、プロセスのツリーから切り離して起動します (`CREATE_BREAKAWAY_FROM_JOB`、`CREATE_NEW_PROCESS_GROUP`、`CREATE_NO_WINDOW`)。
    - backscratcher 自身の Job Object (`KillChildrenOnExit`) は離脱を許していません。見張り役を起動する間だけ、自身の Job に `JOB_OBJECT_LIMIT_BREAKAWAY_OK` を足し、起動後に元へ戻します。起動は MCP の処理を始める前 (`remotedns.NewTarget` の中) なので、この間にほかのコマンドが離脱することはありません。
    - 外側の Job (sshd が作るものなど) が離脱を許さず起動に失敗した場合は、見張り役を置かずに続行し、標準エラーへ次の警告を出します: `remote DNS: the cleanup watcher could not leave the job object (<理由>); if backscratcher is killed, run "backscratcher remote-dns cleanup" as an administrator or restart Windows`。
- 見張り役は監査ログに記録しません。

### 掃除のサブコマンド

```text
backscratcher remote-dns cleanup
```

- Windows で、昇格済みの管理者セッションから実行します。昇格していない場合は、既存の `--remote-dns-configure` と同じ趣旨のエラーで終了します (終了コード 1)。
- Windows 以外では、`remote-dns cleanup is supported on Windows only` で終了します (終了コード 1)。
- 共通の掃除処理を行い、変更ごとに 1 行を標準出力へ書きます。何もなければ `nothing to clean up` を書きます。動いている backscratcher が持つルールは残し、`rule <サブキー> is in use by backscratcher (pid N); left in place` を書きます。いずれも終了コード 0 です。削除に失敗した場合は、標準エラーへ理由を書いて終了コード 1 です。
- `remote-dns` はほかの動詞を持たないグループとし、`backscratcher remote-dns --help` で使い方を表示します (既存の `cmdline` の規約)。

## アイドルタイムアウトの設定 (BL-015)

### オプション

| 側 | オプション | 値 | 既定 |
| --- | --- | --- | --- |
| `bridge` | `--proxy-idle-timeout DURATION` | Go の時間表記 (`30m`、`2h` など)。`0` で無効。1 秒未満の正の値と負の値は使い方の誤り | `5m` |

Table: アイドルタイムアウトのオプション

- `--proxy` なしで指定した場合は、ほかの `--proxy-*` と同じく使い方の誤りとします。
- 値は次のすべてに使います。
    - `bridge` 側: `CONNECT` の中継、平文 HTTP の要求と応答の本文の無通信
    - target 側: 平文 HTTP の要求と応答の本文の無通信
- `0` (無効) のとき、上記の無通信による切断をしません。接続は、どちらかの端が閉じるか、セッションが終わるまで続きます。接続の確立と HTTP ヘッダーの待ち (30 秒) は変わりません。

### target 側への伝達

- `bridge` は、チャネルの `hello` フレームに `proxy_idle` (秒の整数) を入れます。無効は `-1` です。HTTP プロキシを有効にしない `bridge` は入れません。
- target 側は、`hello` に `proxy_idle` がなければ (以前の版の `bridge`) 5 分を使います。以前の版の target は `proxy_idle` を無視して 5 分を使います (`hello` の未知のフィールドは無視される)。両端を同じ版にする必要があることをドキュメントに記載します。

### 確認

- `proxy_status` に `idle_timeout_ms` (無効なら `0`) を追加します。

## 平文 HTTP の接続の再利用 (BL-014)

### 再利用の範囲

```text
利用者のアプリ ──(1 接続)── target のプロキシ ──(ストリーム)── bridge ──(宛先への接続)── 宛先
                    │                              │
                    └ 同じ宛先への続く要求は        └ 同じストリームの続く要求は
                      同じストリームで送る             同じ宛先への接続で送る
```

- **target 側**: 利用者の 1 接続ごとに、直前の宛先 (ホストとポート) へのストリームを 1 本だけ保持します。次の要求の宛先が同じならそのストリームで送り、違えば保持中のストリームを閉じて新しいストリームを開きます。そのため、平文 HTTP のストリームは利用者の接続 1 本あたり 1 本までです。
- **bridge 側**: 1 本のストリームの中で、宛先 (または上流プロキシ) への接続を Keep-Alive で再利用します。ストリームが閉じると宛先への接続も閉じます。
- `CONNECT` (HTTPS) の扱いは変わりません。

### 保持の終わり

保持中のストリームと宛先への接続は、次のときに閉じます。

- 利用者の接続が閉じたとき、または要求か応答が `Connection: close` を持つとき
- 要求の間の待ちが 90 秒を超えたとき (`--proxy-idle-timeout` が 90 秒より短ければその値)。target のプロキシの待ち受け (`http.Server` の `IdleTimeout`) も同じ値にします
- `proxy_rules_update` で規則を変えたとき (要求の間で待っているストリームだけ。処理中の要求と `CONNECT` は閉じない)
- 要求の宛先の検査で拒否したとき (下記)、通信の誤り、セッションの終了

保持中のストリームを `bridge` が閉じた直後に、target が同じストリームで要求を送った場合、本文のない要求は新しいストリームで送り直します。本文のある要求は `502` を返します (制限に記載)。

### 検査と記録

- **宛先の検査**: `bridge` は、同じストリームの 2 件目以降の要求でも、送る前に宛先の許可・拒否規則と `--proxy-deny-unresolved` を検査します (1 件目はこれまでどおりストリームを開くときに検査)。拒否した場合は、その要求に `403` を `Connection: close` 付きで返し、`denied` のイベントを記録してストリームを閉じます。宛先への接続時のアドレス検査 (`dialDirect`) は、接続を開くたびに行います (変更なし)。
- **target の監査ログ**: `proxy_connect` を要求ごとに記録します。ストリームを再利用した要求には `stream_reused: true` を付けます。
- **`proxy_status`**: `connections` と、`allowed`・`closed` のイベントは、これまでどおりストリーム 1 本ごとです。再利用したストリームは 1 つの接続として表示され、バイト数は全要求の合計です。

## ドキュメントの更新

日本語版 (`docs/ja/`) を先に更新し、同じコミットで英語版 (`docs/en/`) に反映します。

| 文書 | 内容 |
| --- | --- |
| `remote-dns.md` | Windows の自動設定の節に、見張りのプロセス、離脱できない場合の警告、`backscratcher remote-dns cleanup` の手順。検証済みの範囲と制限 (見張り役が Job から離脱できない環境、監査ログに記録しないこと) |
| `client-proxy.md` | `--proxy-idle-timeout`、`proxy_status` の `idle_timeout_ms`、平文 HTTP の再利用の範囲と保持の終わり、要求ごとの検査と `stream_reused`。上限と終了の節のタイムアウトの記述。検証済みの範囲と制限 (送り直さない要求) |
| `reference.md` | `bridge` のオプション表 (`--proxy-idle-timeout`)、サブコマンド表 (`remote-dns cleanup`)、`--remote-dns-configure` の説明 (強制終了時の回復)、`proxy_status` の出力 |
| `operations.md`・`user-guide.md`・`tools.md`・`client.md` | 上記と重なる記述がある箇所 |
| `internal/tools/help/network.md` | クライアント プロキシの段落 (再利用、`proxy_rules_update` で閉じる範囲) |
| `proxy_rules_update` の説明文 (`internal/bridge/proxy.go`) | 「Existing connections remain open」を、処理中の接続は続き、要求の間で待っている平文 HTTP のストリームは閉じる旨に変更 |

Table: ドキュメントの更新

## テスト

| 対象 | テスト |
| --- | --- |
| `BL-007` 掃除処理 | テスト用のレジストリ キー (`HKCU` の下) に作ったルールで、所有者が動いていないルールの削除、動いている所有者のルールを残すこと、空の揮発性キーの削除、見張り役が自分のルールだけを消すこと (Windows のみ) |
| `BL-007` 見張り役 | テストのプロセスから、`KillChildrenOnExit` を呼ぶ子プロセスを起動し、その子が見張り役の仕組みで孫を起動した後に強制終了されても孫が動き続け、子の終了を検出すること (Windows のみ。ランナーの Job が離脱を許さない場合は skip し、理由を出す) |
| `BL-007` サブコマンド | 引数の解析、Windows 以外でのエラー、昇格していない場合のエラー |
| `BL-015` | オプションの解析 (既定、`0`、1 秒未満と負の値の誤り、`--proxy` なしの誤り)、`hello` の `proxy_idle` の送受信と欠けた場合の 5 分、`proxy_status` の `idle_timeout_ms`、短い値で無通信の `CONNECT` と平文 HTTP の本文が切れること、`0` で切れないこと (テスト用に短い時間で確認) |
| `BL-014` | 同じ利用者の接続から同じ宛先への複数の要求が 1 本のストリームで送られること、宛先が変わると別のストリームになること、`bridge` 側で宛先への接続が再利用されること、2 件目以降の要求で規則の変更による拒否 (`403` と `denied`)、`proxy_rules_update` で待機中のストリームが閉じること、`Connection: close` で閉じること、`stream_reused` の記録、既存の途中切断と全二重のテストが通ること |

Table: テスト

NRPT ルールの実際の追加・削除と、ループバックの既定ルートの操作は、CI のランナーの名前解決を壊すおそれがあるため自動テストに含めません (検証済みの範囲に「未検証」と記載)。

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. PR 上の GitHub Actions CI 全 14 ジョブが通過すること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプが最終仕様と一致し、`AGENTS.md` の文書規約に適合していること。CI で確認できない Windows の項目 (実際の NRPT ルールの回復、sshd の Job の下での見張り役) は「未検証」と記載すること
5. 問題がなければ案件完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映した後、実装用のブランチで課題ごとにコミットします (`BL-015`、`BL-014`、`BL-007`、ドキュメント)。`BL-014` と `BL-015` は同じ `internal/clientproxy` を変えるため、`BL-015` を先に入れます。
- 作業は `grok` → `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証 (`-race` を含む)、git 操作を行います。原因の深い調査が必要な場合は Fable (`claude --model fable`) を使います。
- 実装 PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 異常終了時の名前解決の回復手段と、見張り役が Job から離脱できない場合 | `docs/ja/remote-dns.md`・`reference.md` (英語版も)、`internal/remotedns/osconfig_windows.go` と `internal/proc/proc_windows.go` のコード コメント |
| アイドルタイムアウトの範囲と target への伝達 | `docs/ja/client-proxy.md`・`reference.md` (英語版も)、`internal/clientproxy/` と `internal/channel/` のコード コメント |
| 平文 HTTP の再利用の範囲と、要求ごとの検査 | `docs/ja/client-proxy.md` (英語版も)、`internal/tools/help/network.md`、`internal/clientproxy/gateway.go`・`target.go` のコード コメント |

Table: 永続的知見の反映計画
