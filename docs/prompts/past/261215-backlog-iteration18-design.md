<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-15 19:11:21 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261215-backlog-iteration18-overview.md`、`261215-backlog-iteration18-discussion.md`、`261215-backlog-iteration18-lightadr.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261215 残課題対策 18 最終仕様

ファイル名: `261215-backlog-iteration18-design.md`

## 概要

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) のログ調査とネットワーク調査の 7 課題を、2 つのフェーズで対処します ([LADR-002](261215-backlog-iteration18-lightadr.md#ladr-002-本案件の対象範囲とフェーズ))。

| フェーズ | 課題 | 内容 | 主な変更対象 |
| --- | --- | --- | --- |
| 1 | `BL-025` | ログ ファイルの追跡 | `internal/tools/log_file.go` |
| 1 | `BL-030` | `log_query` の続きの取得と追加の起動の削減 | `internal/tools/admin.go`、`admin_linux.go`、`admin_windows.go` |
| 1 | `BL-031` | `log_query` の構造化フィールドと `case_sensitive` | 同上 |
| 2 | `BL-026` | `net_list_interfaces` の統計 | `internal/tools/net_system.go`、OS ごとの新しいファイル |
| 2 | `BL-027` | `net_check` の DNS のレコード種別と問い合わせ先 | `internal/tools/net_check.go` |
| 2 | `BL-028` | `net_check` の TLS の詳細 | `internal/tools/net_tls.go`、`net_check.go` |
| 2 | `BL-032` | `net_list_listeners` の Linux の走査の最適化と複数 PID | `internal/tools/listen_linux.go`、`net_system.go` |

Table: 対象課題

決定の根拠は [LADR-005](261215-backlog-iteration18-lightadr.md#ladr-005-bl-025-ログの追跡)〜[LADR-010](261215-backlog-iteration18-lightadr.md#ladr-010-bl-026-インターフェイスの統計) です。`BL-032` は確認項目を作らず、既存の出力との互換を保つ形をこの仕様で定めます。

既定の動作 (新しい引数を指定しない呼び出しの出力) は、`net_list_interfaces` の `stats` と `net_check` の TLS の小さい項目の追加を除き、変えません。

## フェーズ 1: ログ調査

### ログ ファイルの追跡 (BL-025)

`log_read_file` に次の引数を追加します。

| 引数 | 型 | 内容 |
| --- | --- | --- |
| `follow` | boolean | 追跡を始める。通常の結果 (`tail_lines` などの指定どおり) に加えて、各ファイルの末尾の位置を `cursor` で返す |
| `cursor` | string | 前回の結果の `cursor`。その位置より後の追記だけを読む |
| `wait_ms` | integer | `cursor` と合わせて指定し、追記がなければ最大この時間待つ (0〜60000。既定 0 = 待たない) |

Table: log_read_file の追跡の引数

- `cursor` は、対象のファイルごとの「パス、ファイルの識別 (Linux と macOS は device と inode、Windows はボリュームのシリアル番号とファイル ID)、バイト位置」を符号化した不透明な文字列です。利用者は値を解釈せず、そのまま次の呼び出しに渡します。
- `cursor` を指定した呼び出しでは、`path`・`paths` は省略でき、省略した場合は `cursor` の中のパスを読みます。`path`・`paths` を指定した場合は、`cursor` にないファイルを末尾から追跡します (新しく現れたファイルの既存の内容は返さない)。
- 追記の待ちは、各ファイルの大きさを 250 ミリ秒ごとに調べ、どれかに追記があればすぐに読みます。待つ間に呼び出しが取り消された場合は、取り消しのエラーで終わります。`wait_ms` はサーバーのコマンドの時間制限を超えられません (超える値は時間制限に切り詰める)。
- ローテーションの検出: パスのファイルの識別が `cursor` と違う場合は `rotated`、識別が同じで大きさが `cursor` の位置より小さい場合は `truncated` を、そのファイルの結果の `events` に入れ、新しいファイルの先頭から読みます。名前を変えられた古いファイルの残り (ローテーションの直前の追記) は読みません (制限に記載)。
- 追記の途中の行 (改行で終わっていない末尾) は返さず、次の呼び出しで行が完結してから返します。
- `grep`・`invert_match`・`case_sensitive`・`before`・`after`・`charset`・`max_line_bytes` は追記にも適用します。`max_matches` を超えた場合は、返した最後の行の直後を `cursor` にし、`truncated: true` を返します (取りこぼさない)。
- gzip のファイル (`.gz`) は追跡の対象外で、`follow` と `cursor` で指定した場合はそのファイルの結果にエラーを入れます。
- 出力には `cursor` (次の呼び出しに渡す値) を常に付けます (`follow` または `cursor` の指定時)。

### log_query の続きの取得 (BL-030)

- `log_query` に入力の `cursor` と出力の `next_cursor` を追加します。`next_cursor` は、返した最も古い項目の位置で、それより古い項目が残っている場合だけ返します (Linux はジャーナルの `__CURSOR`、Windows はイベントの `EventRecordID`)。`cursor` を渡すと、その位置より古い項目から読みます。ほかの絞り込み (`unit`、`since`、`grep` など) は、続きの呼び出しでも同じ値を渡す前提です。
- `truncated: true` (出力の上限で古い項目を捨てた場合) のときの `next_cursor` は、捨てずに返した最も古い項目の位置です (捨てた項目は次の呼び出しで読める)。

### 追加の起動の削減 (BL-030)

- Linux で、最初に `journalctl --version` を 1 回だけ起動して systemd の版を調べ、プロセス内に保持します (`sudo` の有無に関係なく同じ値を使う)。
- 版が 250 以上なら、最初のページの `journalctl --reverse -n 1` を省き、`journalctl --reverse -n N` で直接読みます。版が 250 未満、または判定できない場合は、今の手順 (`-n 1` でカーソルを取ってから読む) を使います。
- 基準の 250 は、不具合が確認された 239 より十分に新しい版を安全側に取った値です。実装では、CI の Ubuntu のランナー (systemd 255) で `--reverse -n N` が最新の N 件を返すことを、実際のジャーナルで確かめるテストを追加します。

### 構造化フィールドと大文字小文字の区別 (BL-031)

- `log_query` に `fields` (文字列の配列) を追加します。指定したとき、各項目に `fields` (名前から値への対応) を付けます。項目にない名前は省略します。`["*"]` はすべてのフィールドです。
    - Linux: `journalctl -o json` のフィールド名 (`_COMM`、`_EXE`、`_BOOT_ID`、`_HOSTNAME`、`CONTAINER_NAME`、`_SYSTEMD_UNIT` など)。`*` でも、`__CURSOR`・`__REALTIME_TIMESTAMP`・`__MONOTONIC_TIMESTAMP` と、バイナリの値 (JSON で数値の配列になるもの) は返しません。
    - Windows: `Computer`、`UserID` (SID)、`Task`、`Opcode`、`Keywords` と、`EventData` の名前付きの値 (`Data Name="..."`)。名前のない `Data` は `Data1`、`Data2` … とします。
- `log_query` に `case_sensitive` (boolean、既定 false) を追加し、`true` のとき `grep` を大文字小文字を区別して照合します (Linux と Windows)。

## フェーズ 2: ネットワーク調査

### インターフェイスの統計 (BL-026)

`net_list_interfaces` の各インターフェイスに `stats` を常に付けます。

| 項目 | Linux (`/sys/class/net/<名前>/statistics/`) | Windows (`GetIfEntry2` の `MIB_IF_ROW2`) |
| --- | --- | --- |
| `rx_bytes`、`tx_bytes` | `rx_bytes`、`tx_bytes` | `InOctets`、`OutOctets` |
| `rx_packets`、`tx_packets` | `rx_packets`、`tx_packets` | `InUcastPkts` + `InNUcastPkts`、`OutUcastPkts` + `OutNUcastPkts` |
| `rx_errors`、`tx_errors` | `rx_errors`、`tx_errors` | `InErrors`、`OutErrors` |
| `rx_dropped`、`tx_dropped` | `rx_dropped`、`tx_dropped` | `InDiscards`、`OutDiscards` |

Table: stats の項目 (累積値)

- `sample_ms` (前案件と同じ形: 0 または 100〜5000) を追加し、指定すると各 `stats` に `rx_bytes_per_sec`、`tx_bytes_per_sec`、`rx_packets_per_sec`、`tx_packets_per_sec` を加え、出力に `sampled_ms` を付けます。2 回の読み取りの両方にあり、カウンターが減っていないインターフェイスだけに速度を付けます。
- 読めないインターフェイスや OS (macOS など) では `stats` を省略します。

### DNS のレコード種別と問い合わせ先 (BL-027)

- `net_check` に `dns_types` (文字列の配列: `A`、`AAAA`、`CNAME`、`MX`、`TXT`、`SRV`、`NS`、`PTR`) と `nameserver` (`IP` または `IP:ポート`。既定のポートは 53) を追加します。
- `dns_types` を指定したとき、各結果に `dns_records` (種別から値の配列への対応) を付けます。`MX` は `{ host, pref }`、`SRV` は `{ target, port, priority, weight }`、ほかは文字列です。`PTR` は、対象が IP アドレスのときだけ引きます。種別ごとの失敗は `dns_errors` (種別から理由) に入れ、ほかの種別と TCP・TLS の検査は続けます。
- `nameserver` を指定すると、`dns_types` の問い合わせと、TCP の接続先を決める A・AAAA の解決の両方を、そのネームサーバーへの Go の DNS の実装 (UDP、切り詰められた応答は TCP で再試行) で行い、結果に `nameserver` を付けます。指定しない場合、`dns_types` の問い合わせは OS の設定のネームサーバーへの Go の実装で行い、A・AAAA の解決は今と同じく OS の名前解決を使います。
- `nameserver` は通信の宛先として、ポリシーの宛先の制限 (`--allow-hosts`、`--deny-hosts`、`--deny-private`) で検査し、拒否されたら呼び出し全体をエラーにします。
- `dns_types` に未知の種別がある場合はエラーにします。

### TLS の詳細 (BL-028)

`net_check` の TLS の結果 (`tls`) に、次を常に加えます。

| 項目 | 内容 |
| --- | --- |
| `cipher_suite` | 合意した暗号スイートの名前 (例: `TLS_AES_128_GCM_SHA256`) |
| `alpn` | 合意したプロトコル (例: `h2`。合意しなければ省略)。`net_check` は `h2`、`http/1.1` を提示する |
| `ip_sans` | リーフ証明書の IP アドレスの SAN |
| `sha256` | リーフ証明書の SHA-256 の指紋 (16 進、コロン区切りなし) |

Table: tls に常に加える項目

- `net_check` に `tls_chain` (boolean) を追加し、`true` のとき `tls.chain` (サーバーが送った証明書の順の配列。各要素は `subject`、`issuer`、`not_before`、`not_after`、`sha256`、`is_ca`) を返します。
- `net_request_http` と `net_exchange` の TLS の結果 (同じ `TLSInfo`) にも、同じ小さい項目が加わります。

### 待ち受けの走査の最適化と複数 PID (BL-032)

- Linux の `net_list_listeners` は、全プロセスの全 FD を `filepath.Glob` で一度に展開するのをやめ、プロセスごとに `/proc/<pid>/fd` を読み、ソケットの inode が待ち受けの集合にあるものだけを記録します。待ち受けの inode をすべて見つけた時点で走査を終えます。
- 同じソケットを複数のプロセスが持つ場合 (nginx の worker、`SO_REUSEPORT` を使わない共有など)、既存の `pid`・`process` には最も小さい PID のプロセスを入れ、`processes` (`{ pid, process }` の配列、PID の昇順) にすべてを入れます。1 プロセスだけの場合は `processes` を省略します (既存の出力は変わらない)。
- Windows は OS が 1 つの PID だけを返すため、変更しません。

## ドキュメントの更新

日本語版 (`docs/ja/`) を先に更新し、同じコミットで英語版 (`docs/en/`) に反映します。

| 文書 | 内容 |
| --- | --- |
| `tools.md` | `log_read_file` (`follow`、`cursor`、`wait_ms`、`events`)、`log_query` (`cursor`、`next_cursor`、`fields`、`case_sensitive`)、`net_list_interfaces` (`stats`、`sample_ms`)、`net_check` (`dns_types`、`nameserver`、`dns_records`、`tls_chain`、TLS の項目)、`net_list_listeners` (`processes`)。`net_request_http`・`net_exchange` の TLS の項目。計測の引数 `sample_ms` の説明への追記。検証済みの範囲と制限 |
| `internal/tools/help/` | 該当するツールの説明 |
| ツールの説明文 | 新しい引数と出力 |

Table: ドキュメントの更新

## テスト

| 対象 | テスト |
| --- | --- |
| `BL-025` | 追記の読み取り、行の途中の扱い、`rotated` と `truncated`、`wait_ms` の待ちと取り消し、`max_matches` を超えたときの `cursor`、`.gz` のエラー、`cursor` だけの呼び出し (Linux と Windows のランナー) |
| `BL-030` | 記録した `journalctl` の出力によるページの継続、`next_cursor` の有無、版の判定 (239、249、250、判定できない出力)、Windows の `EventRecordID` による継続 (Windows のランナー)。Linux のランナーの実際のジャーナルで `--reverse -n N` が最新の N 件を返すこと |
| `BL-031` | 記録した JSON による `fields` の指定と `*` の除外の規則、Windows の RenderedXml による `fields`、`case_sensitive` |
| `BL-026` | `/sys/class/net` の木と Windows の値からの `stats`、速度の計算、Linux と Windows のランナーでの実測 (ループバックの値が負でない) |
| `BL-027` | 手元で起動するテスト用の DNS サーバーを `nameserver` に指定した、各種別の問い合わせ、`PTR`、種別ごとの失敗、未知の種別、ポリシーによる拒否 |
| `BL-028` | テスト用の TLS サーバー (`httptest`) による `cipher_suite`・`alpn`・`ip_sans`・`sha256`・`chain` |
| `BL-032` | 用意した `/proc` の木による、複数のプロセスが共有するソケットの `processes`、早期の終了。Linux のランナーでの実測 |

Table: テスト

## 受入条件

1. 追加・変更した仕様に対応する単体テストが追加され通過すること
2. ローカルの `make check` が通過すること
3. 各フェーズの PR 上の GitHub Actions CI 全 14 ジョブが通過すること
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・埋め込みヘルプが最終仕様と一致し、`AGENTS.md` の文書規約に適合していること。CI で確認できない環境の項目 (systemd 250 未満の実環境、外部のネームサーバーへの問い合わせなど) は「未検証」と記載すること
5. 問題がなければ両フェーズの完了後に GitHub Release を発行する (最終実行は第 3 ゲートで判断)

## 作業の進め方

- 計画文書 (この最終仕様を含む) を PR で `main` へ反映した後、フェーズ 1、フェーズ 2 の順に、それぞれ実装用のブランチで課題ごとにコミットし、別の PR にします。フェーズ 2 の実装は、フェーズ 1 の PR の CI を待つ間に別の worktree で並行して始めてよいとします (変更するファイルは重ならない)。
- 作業は `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲し、推進役がレビュー、ローカル検証、git 操作を行います。
- 各 PR は CI 全 14 ジョブの通過を確認してから `main` へマージします。

## 永続的知見の反映計画

| 知見 | 反映先 |
| --- | --- |
| 追跡の `cursor` の意味とローテーションの扱い | `docs/ja/tools.md` (英語版も)、`internal/tools/log_file.go` のコード コメント |
| systemd の版による `journalctl` の読み方の違い | `internal/tools/admin_linux.go` のコード コメント |
| `nameserver` を指定したときの名前解決の経路の違い | `docs/ja/tools.md` (英語版も) |

Table: 永続的知見の反映計画
