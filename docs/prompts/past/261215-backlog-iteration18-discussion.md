<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-15 19:11:21 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261215-backlog-iteration18-overview.md`
下流文書: `261215-backlog-iteration18-lightadr.md`、`261215-backlog-iteration18-design.md`、`261215-backlog-iteration18-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。最新版を読み直し、上流の `overview.md` がある場合はその `← **CURRENT**` から、なければ未回答・未解決の Q から再開します。
-->

# 261215 残課題対策 18 検討

ファイル名: `261215-backlog-iteration18-discussion.md`

## 明確化のための確認項目

### Q-001 本案件の対象範囲

**Status**: 解決済み

**Question**

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の未着手課題のうち、本案件 (`261215-backlog-iteration18`) で対処する範囲をどれにしますか。

**Context**

- **経緯と背景**: 前案件 `261215-backlog-iteration17` で `BL-019`・`BL-020`・`BL-021`・`BL-029` が対応済みとなりました (`v20261215.3.0`)。残る未着手は優先度「中」32 件と「低」15 件です。優先度「中」のうち、影響するコードと検証手段がまとまる群は次のとおりです。

| 群 | 課題 | 主な影響対象 | 検証手段 |
| --- | --- | --- | --- |
| ログ調査 | `BL-030` `log_query` の追加の `journalctl` 起動の削減と `next_cursor` のページング、`BL-031` 構造化フィールドの出力と `case_sensitive`、`BL-025` ログの追跡 (`tail -f` 相当) | `internal/tools/admin*.go`・`log_file.go` | 単体テスト・CI (`journalctl` のあるランナーは Linux のみ。Windows のイベント ログは Windows のランナー) |
| ネットワーク調査 | `BL-026` `net_list_interfaces` の送受信・エラー・ドロップの統計、`BL-027` `net_check` の DNS レコード種別と問い合わせ先の指定、`BL-028` `net_check` の TLS の証明書チェーンと暗号スイート、`BL-032` `net_list_listeners` の Linux の走査の最適化と複数 PID | `internal/tools/net_*.go`・`listen_*.go` | 単体テスト・CI (外部の DNS と TLS の宛先は CI から届く範囲で確認) |
| HTTP と検索の改善 | `BL-033` `net_request_http` の `auto` のテキスト 48 KiB の制限、`BL-034` 複数値のレスポンス ヘッダー、`BL-035` `search_grep` の `offset` の再走査とファイルごとのまとまり | `internal/tools/net_http.go`・`search.go` | 単体テスト・CI |
| 接続の継続と証跡 | `BL-013` SSH 切断時の自動再接続、`BL-011` クライアント側の監査ログ、`BL-010` Linux・macOS のパスワードの OS キーリング保存 | `internal/bridge/`・`session/`・`sshpass/`・`audit/` | 単体テスト・CI。再接続とキーリングは実機での確認が望ましい |

Table: 本案件の候補課題

- **現状コードの確認結果 (`main` `b0b11a0`)**:
    - `BL-030`: Linux の `log_query` ([admin_linux.go](../../../internal/tools/admin_linux.go)) は、systemd 239 の `journalctl --reverse -n N` の不具合を避けるため、最新の項目を `journalctl --reverse -n 1` で別に取得しています。続きの取得 (`next_cursor`) はありません。
    - `BL-031`: `log_query` は `_COMM`・`_BOOT_ID`・`CONTAINER_NAME` などの構造化フィールドを返さず、`grep` は常に大文字と小文字を区別しません。
    - `BL-025`: ログ ファイルへの追記を一定時間待って読む手段がありません (`log_read_file` と `fs_read` の `tail_lines` は、その時点の末尾だけを返します)。
- **その他の課題**: 優先度「中」の `BL-016` (remote-dns の `LD_PRELOAD` が効かない環境)、`BL-017`・`BL-018` (構造化データ・SQLite の新ツール)、`BL-022`〜`BL-024` (容量集計、圧縮形式、ログの時系列マージ)、`BL-036`〜`BL-048` (進捗通知、プロファイル管理、導入と `session` の改善、コンテナー・定期ジョブ・一括取得の新ツール) と、優先度「低」の 15 件は、上の群に入れていません。E で指定できます。
- **影響**: 選んだ範囲で、最終仕様、委譲する作業、検証手段が決まります。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) ログ調査の 3 件 (`BL-025`、`BL-030`、`BL-031`)
- ✅ B: ネットワーク調査の 4 件 (`BL-026`、`BL-027`、`BL-028`、`BL-032`)
- ➖ C: HTTP と検索の改善の 3 件 (`BL-033`、`BL-034`、`BL-035`)
- ➖ D: 接続の継続と証跡の 3 件 (`BL-010`、`BL-011`、`BL-013`)
- ➖ E: その他 (補足に対象課題を記載)
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: AとBを内部フェーズ分けして1案件で進行させたい。

回答者: Tetsuo Honda  
回答日時: 2026-12-15 19:02:46 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択の確認項目で A と B の 2 つが選択され、補足で「A と B を内部フェーズ分けして 1 案件で進行させたい」とあります。補足から意図は明確なため、対象を A (ログ調査: `BL-025`、`BL-030`、`BL-031`) と B (ネットワーク調査: `BL-026`、`BL-027`、`BL-028`、`BL-032`) の 7 課題とし、フェーズ 1 (ログ調査) とフェーズ 2 (ネットワーク調査) に分けて進めることを `LADR-002` へ反映しました。各フェーズは独立した実装 PR とし、両フェーズの完了後に第 3 ゲートとリリースを 1 回行います。各課題の具体的な振る舞いは版 2 の確認項目で確認します。

**Recommendation**

推奨: A  
優先した基準: 障害調査での価値、前案件 (システム メトリクス) との連続性、CI での検証のしやすさ。  
理由: ログは障害調査の一次情報で、前案件のメトリクスで負荷を確かめた後に、原因をログで追う流れが `--read-only` の環境でも完結します。`BL-030` と `BL-031` は同じ `log_query` の変更で、まとめて設計できます。B も同程度の規模で、続く案件で扱えます。D は影響が大きく実機での確認が要るため、時間を取れるときに単独の案件にすることを勧めます。

### Q-002 推進体制と委譲方針

**Status**: 解決済み

**Question**

本案件の推進体制と作業の委譲方針をどうしますか。

**Context**

- **経緯と背景**: 前案件 `261215-backlog-iteration17` は [LADR-003](../past/261215-backlog-iteration17-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) のとおり、本セッション (Claude Code) が推進・管理・レビュー・git 操作を担い、作業を `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲しました (`grok` は除外)。Fable による調査が必要な作業は `claude` を選び、委譲先の安全性オプション解除と git 操作を事前承認としました。
- **前案件の実績**: `kiro-cli` (`auto`) が 4 課題の実装 (2 つの worktree で並行) とドキュメントを担いました。本セッションのレビューで、テストの子プロセスの二重 `Wait` (データ競合) と、macOS での `disk_list` のテストとドキュメントの誤りを見つけて修正しました。PR はすべて CI 全 14 ジョブ通過でマージしました。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (推進・レビュー・git 操作は本セッション、委譲順序 `kiro-cli` → `claude`、Fable は `claude --model fable`、安全性オプション解除と git 操作は事前承認)
- ➖ B: 前案件と同じで、利用上限や委譲順序だけを変える (補足に記載)
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 19:02:46 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。前案件と同じ体制 (委譲順序 `kiro-cli` → `claude`) を `LADR-003` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 実績ある運用の継続。  
理由: 前案件の体制で、並行の委譲を含めて全 PR を CI 全 14 ジョブ通過で完遂しています。各エージェントの利用残量が変わっている場合は、B を選んで補足に記載してください (推奨案は利用残量を把握していません)。

### Q-003 検証範囲とリリース方針

**Status**: 解決済み

**Question**

本案件の受入条件 (検証範囲) とリリース方針をどうしますか。

**Context**

- **経緯と背景**: 前案件は、追加した単体テストの通過、ローカルの `make check`、PR 上の CI 全 14 ジョブの通過、日英ドキュメントと埋め込みヘルプの一致を受入条件とし、CI で確認できない項目はドキュメントに「未検証」と記載して、完了後に GitHub Release を発行しました。
- **本案件での注意点**: 推奨案 (A) の `journalctl` の動作は systemd の版で変わります (CI の Ubuntu は新しい版だけです)。古い版 (systemd 239 など) での動作は、記録した出力を使う単体テストで確かめ、実環境は「未検証」と記載します。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (単体テスト、ローカル `make check`、CI 全 14 ジョブ、日英ドキュメントと埋め込みヘルプの一致)。CI で確認できない環境の項目は「未検証」と記載する。完了後に GitHub Release を発行する (最終判断は第 3 ゲート)
- ➖ B: A と同じ検証で、GitHub Release は発行しない
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 19:02:46 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。前案件と同じ受入条件、CI で確認できない環境の項目は「未検証」と記載すること、完了後のリリース (最終判断は第 3 ゲート) を `LADR-004` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 実績ある受入条件の継続。  
理由: 前案件と同じ条件で品質を確かめられ、利用者へ配布する版が残ります。リリースの最終判断は第 3 ゲートで行えます。

### Q-004 BL-025 ログの追跡の形

**Status**: 解決済み

**Question**

ログ ファイルへの追記を待って読む機能 (`tail -f` 相当) を、どのツールのどの形で提供しますか。

**Context**

- **現状コードの確認結果 (`main` `e1a0b5e`)**: `log_read_file` ([log_file.go](../../../internal/tools/log_file.go)) と `fs_read` の `tail_lines` は、呼び出した時点の末尾だけを返します。MCP のツールは 1 回の呼び出しで 1 回答えるため、「流し続ける」形は取れず、「待って、その間の追記を返す」を繰り返す形になります。
- **ローテーション**: ログは `logrotate` などで名前の変更や切り詰めが起きます。続きの位置を「ファイルの識別 (Linux は inode、Windows はファイル ID) とバイト位置」で持てば、別のファイルに替わったことや切り詰めを検出できます。
- **各案の振る舞い**:

```text
案 A: log_read_file に続きの位置と待ち時間を追加する (サーバーは状態を持たない)
  1 回目: log_read_file { "path": "/var/log/app.log", "tail_lines": 20, "follow": true }
          → 末尾 20 行と cursor (ファイルの識別とバイト位置) を返す
  2 回目以降: log_read_file { "path": "/var/log/app.log", "cursor": "...", "wait_ms": 10000, "grep": "ERROR" }
          → cursor の後の追記を返す。追記がなければ最大 wait_ms 待つ。新しい cursor を返す
  ローテーションや切り詰めを検出したら、その旨 (rotated / truncated) を返し、新しいファイルの先頭から読む

案 B: ジョブと同じ形の専用ツール (log_follow_start / log_follow_read / log_follow_stop) を追加する
  サーバーがファイルを開いたまま見張り、読み出しのたびに溜まった行を返す。接続の終了で止まる

案 C: log_read_file に待ち時間だけを追加する (呼び出しの間の追記は、次の呼び出しの tail_lines で読む)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `log_read_file` に `follow`・`cursor`・`wait_ms` を追加する (サーバーは状態を持たず、ローテーションを検出する)
- ➖ B: ジョブと同じ形の専用ツールを追加する
- ➖ C: 待ち時間だけを追加する
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 19:11:21 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`log_read_file` に `follow`・`cursor`・`wait_ms` を追加し、サーバーは状態を持たずにローテーションと切り詰めを検出する方針を `LADR-005` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 追記の取りこぼしがないこと、`--read-only` で使えること、サーバーの資源を持ち続けないこと。  
理由: 続きの位置を利用者側が持つため、呼び出しの間の追記も取りこぼさず、接続が切れても資源が残りません。既存の `grep`・`before`/`after`・文字コードの判定をそのまま使えます。B は見張りの資源の上限と後片付けが必要で、C は呼び出しの間の追記を取りこぼします。

### Q-005 BL-030 log_query の続きの取得と追加の起動の削減

**Status**: 解決済み

**Question**

`log_query` の続きの取得 (`next_cursor`) と、最初の呼び出しでの追加の `journalctl` の起動の削減を、どう扱いますか。

**Context**

- **現状コードの確認結果 (`main` `e1a0b5e`)**: Linux の `log_query` ([admin_linux.go](../../../internal/tools/admin_linux.go)) は、systemd 239 の `journalctl --reverse -n N` が最新の N−1 件を落とす不具合を避けるため、最初に `journalctl --reverse -n 1` で最新の項目のカーソルを取ってから読みます。そのため呼び出しごとに `journalctl` を 2 回以上起動します。`max_entries` を超えた古い項目を続けて読む手段はありません。
- **続きの取得**: 結果の最も古い項目の `__CURSOR` を `next_cursor` として返し、次の呼び出しの `cursor` に渡すと、その次に古い項目から読みます (Windows はイベントのレコード番号で同じことができます)。
- **追加の起動の削減**: 不具合のない systemd では `-n 1` の起動を省けます。版の判定には `journalctl --version` の起動が要りますが、結果をプロセス内に保持すれば 1 回で済みます。
- **各案の振る舞い**:

```text
案 A: next_cursor と cursor を追加し (Linux と Windows)、systemd の版を 1 回だけ調べて、不具合のない版では -n 1 を省く
  log_query { "unit": "nginx", "max_entries": 100 }               → entries、next_cursor
  log_query { "unit": "nginx", "max_entries": 100, "cursor": "..." } → 続きの 100 件、next_cursor

案 B: next_cursor と cursor だけを追加し、-n 1 の起動は残す (どの版でも同じ手順で読む)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `next_cursor`・`cursor` を追加し、版を判定して不具合のない systemd では追加の起動を省く
- ➖ B: `next_cursor`・`cursor` だけを追加する
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 19:11:21 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`next_cursor`・`cursor` の追加 (Linux と Windows) と、systemd の版を 1 回だけ判定して不具合のない版では追加の起動を省く方針を `LADR-006` へ反映しました。判定の基準の版は、安全側に取って最終仕様で定めます。

**Recommendation**

推奨: A  
優先した基準: 課題の 2 つの目的をどちらも満たすこと。  
理由: 続きの取得で大量のログを分けて読めるようになり、起動の削減で 1 回の呼び出しが軽くなります。不具合が直った版は最終仕様の作成時に systemd の変更履歴で確かめ、判定できない版は今の手順で読みます (安全側)。古い版の手順は、記録した出力による単体テストで確かめます。B は手順が 1 つで単純ですが、起動の削減は果たせません。

### Q-006 BL-031 構造化フィールドと大文字小文字の区別

**Status**: 解決済み

**Question**

`log_query` で、ジャーナルの構造化フィールドをどう返し、`grep` の大文字小文字の区別をどう指定できるようにしますか。

**Context**

- **現状コードの確認結果 (`main` `e1a0b5e`)**: `log_query` の各項目は `time`・`priority`・`source`・`pid`・`event_id`・`message` だけで、`journalctl -o json` が持つ `_COMM`・`_EXE`・`_BOOT_ID`・`_HOSTNAME`・`CONTAINER_NAME`・`_SYSTEMD_UNIT` などを落としています。`grep` は常に大文字と小文字を区別しません (`(?i)` 固定)。`log_read_file` には既に `case_sensitive` があります。
- **Windows**: イベントには `Computer`・`UserID` と、名前付きの `EventData` の値があります。
- **出力の大きさ**: ジャーナルの 1 項目には数十のフィールドがあり、すべてを返すと出力が数倍になります。
- **各案の振る舞い**:

```text
案 A: 欲しいフィールドを名前で指定する (既定は今と同じ)
  log_query { "unit": "nginx", "fields": ["_COMM", "_BOOT_ID", "CONTAINER_NAME"], "case_sensitive": true }
    → 各項目に fields: { "_COMM": "nginx", "_BOOT_ID": "...", "CONTAINER_NAME": "web" } (ない名前は省略)
  "fields": ["*"] ですべてのフィールド (バイナリの値と __CURSOR などの内部の値を除く)
  Windows では、Computer、UserID、EventData の名前を指定できる

案 B: よく使う固定のフィールド (_COMM、_EXE、_BOOT_ID、_HOSTNAME、CONTAINER_NAME、_SYSTEMD_UNIT) を常に返す
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `fields` で名前を指定して返す (`*` ですべて)。`case_sensitive` を追加する (Linux と Windows)
- ➖ B: 固定のフィールドを常に返す。`case_sensitive` を追加する
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 19:11:21 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`fields` (名前の指定、`*` ですべて) と `case_sensitive` (Linux と Windows) を追加する方針を `LADR-007` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 既定の出力の大きさを変えないこと、調査に必要な任意のフィールドを取れること。  
理由: 既定の結果は今と同じで、必要なときに必要なフィールドだけを取れます。`*` で未知のフィールドも調べられます。B は既存の呼び出しの出力が増え、固定の集合に入らないフィールドは取れません。

### Q-007 BL-027 DNS のレコード種別と問い合わせ先

**Status**: 解決済み

**Question**

DNS のレコード種別と、問い合わせ先のネームサーバーの指定を、どの形で提供しますか。

**Context**

- **現状コードの確認結果 (`main` `e1a0b5e`)**: `net_check` ([net_check.go](../../../internal/tools/net_check.go)) の DNS の検査は、OS の名前解決による `LookupHost` (A と AAAA) だけです。
- **実装の手段**: Go の名前解決 (`net.Resolver`) は CNAME・MX・TXT・SRV・NS・PTR を引け、問い合わせ先を指定できます (Go 自身の DNS の実装を使う)。OS の名前解決 (`/etc/hosts`、Windows の NRPT など) と結果が違うことがあるため、問い合わせ先を指定した結果は「そのネームサーバーの答え」と明示します。
- **ポリシー**: 問い合わせ先のネームサーバーも通信の宛先なので、`--allow-hosts`・`--deny-private` などの制限の対象とします。
- **各案の振る舞い**:

```text
案 A: net_check に dns_types と nameserver を追加する
  net_check { "targets": ["example.com"], "dns_types": ["CNAME", "MX", "TXT"], "nameserver": "8.8.8.8" }
    → 各対象に dns_records: { "CNAME": [...], "MX": [{ "host", "pref" }], "TXT": [...] }、nameserver
  PTR は IP アドレスの対象で引く。nameserver を省略すると OS の設定のネームサーバー (Go の実装) を使う

案 B: DNS 専用の新しいツール (net_dns_query) を追加する (引数と出力は A と同じ)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `net_check` に `dns_types`・`nameserver` を追加する
- ➖ B: DNS 専用の新しいツールを追加する
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 19:11:21 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`net_check` に `dns_types`・`nameserver` を追加し、問い合わせ先も通信先の制限の対象とする方針を `LADR-008` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: ツール数を増やさないこと、到達性の切り分けを 1 回で行えること。  
理由: 名前解決、TCP の接続、TLS を 1 つのツールで続けて確かめられ、`--tools` のグループ分けも変わりません。B は DNS だけを調べる用途では分かりやすい反面、`net_check` と情報が重なります。

### Q-008 BL-028 TLS の詳細の出し方

**Status**: 解決済み

**Question**

`net_check` の TLS の検査で、証明書チェーン、IP の SAN、暗号スイート、ALPN をどう返しますか。

**Context**

- **現状コードの確認結果 (`main` `e1a0b5e`)**: TLS の結果 ([net_tls.go](../../../internal/tools/net_tls.go) の `TLSInfo`) は、TLS の版、リーフ証明書の主体と発行者、DNS の SAN、有効期限、検証の結果だけです。
- **出力の大きさ**: 暗号スイート、ALPN、IP の SAN は数十バイトですが、中間証明書を含むチェーンは 1 証明書あたり数百バイト (主体、発行者、期限、指紋) になります。
- **各案の振る舞い**:

```text
案 A: 小さい項目は常に返し、チェーンは tls_chain: true のときだけ返す
  常に: cipher_suite、alpn、ip_sans、sha256 (リーフの指紋)
  tls_chain: true: chain: [{ subject, issuer, not_before, not_after, sha256, is_ca }]

案 B: すべてを常に返す
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 小さい項目は常に返し、チェーンは `tls_chain: true` のときだけ返す
- ➖ B: すべてを常に返す
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 19:11:21 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。暗号スイート、ALPN、IP の SAN、リーフの指紋を常に返し、チェーンは `tls_chain: true` のときだけ返す方針を `LADR-009` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 既定の出力の大きさ、調査での必要度。  
理由: 暗号スイートと ALPN は相互接続の問題の切り分けで頻繁に使い、出力も小さいため常に返します。チェーンは中間証明書の欠落を調べるときに必要で、多くの対象を一度に調べる呼び出しでは出力が大きくなるため、指定したときだけ返します。

### Q-009 BL-026 インターフェイスの統計の出し方

**Status**: 解決済み

**Question**

`net_list_interfaces` の送受信・エラー・ドロップの統計を、累積値だけで返しますか、計測した速度も返しますか。

**Context**

- **現状コードの確認結果 (`main` `e1a0b5e`)**: `net_list_interfaces` は名前、MAC、IP アドレス、フラグ、MTU を返し、統計はありません。
- **取得元**: Linux は `/sys/class/net/<名前>/statistics/` (`rx_bytes`・`tx_bytes`・`rx_packets`・`tx_packets`・`rx_errors`・`tx_errors`・`rx_dropped`・`tx_dropped`)、Windows は `GetIfEntry2` (`MIB_IF_ROW2`) です。
- **前案件との関係**: 前案件で、`sys_get_info`・`proc_list`・`proc_inspect`・`disk_list` に共通の計測の引数 `sample_ms` (100〜5000 ミリ秒) を入れました。同じ形で速度 (バイト/秒、パケット/秒) を返せます。
- **各案の振る舞い**:

```text
案 A: 累積値を常に返し、sample_ms を指定すると速度も返す
  net_list_interfaces {}                  → 各インターフェイスに stats: { rx_bytes, tx_bytes, ..., rx_dropped, tx_dropped }
  net_list_interfaces { "sample_ms": 1000 } → 上に加えて rx_bytes_per_sec、tx_bytes_per_sec、rx_packets_per_sec、tx_packets_per_sec、sampled_ms

案 B: 累積値だけを返す
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 累積値を常に返し、`sample_ms` で速度も返す
- ➖ B: 累積値だけを返す
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 19:11:21 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。累積値を常に返し、`sample_ms` で速度も返す方針を `LADR-010` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 前案件の計測の仕組みとの一貫性。  
理由: 帯域の飽和やドロップの増え方を 1 回の呼び出しで確かめられ、引数の形も他のツールと揃います。累積値は小さいため常に返しても出力はあまり増えません。
