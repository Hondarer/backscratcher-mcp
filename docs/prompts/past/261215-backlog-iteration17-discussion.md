<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-15 17:25:37 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261215-backlog-iteration17-overview.md`
下流文書: `261215-backlog-iteration17-lightadr.md`、`261215-backlog-iteration17-design.md`、`261215-backlog-iteration17-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。最新版を読み直し、上流の `overview.md` がある場合はその `← **CURRENT**` から、なければ未回答・未解決の Q から再開します。
-->

# 261215 残課題対策 17 検討

ファイル名: `261215-backlog-iteration17-discussion.md`

## 明確化のための確認項目

### Q-001 本案件の対象範囲

**Status**: 解決済み

**Question**

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の未着手課題のうち、本案件 (`261215-backlog-iteration17`) で対処する範囲をどれにしますか。

**Context**

- **経緯と背景**: 前案件 `261215-backlog-iteration16` で `BL-007`・`BL-014`・`BL-015` が対応済みとなり (`v20261215.2.0`)、優先度「高」の未着手はなくなりました。残る未着手は優先度「中」36 件と「低」15 件です。優先度「中」のうち、影響するコードと検証手段がまとまる群は次のとおりです。

| 群 | 課題 | 主な影響対象 | 検証手段 |
| --- | --- | --- | --- |
| システム メトリクス | `BL-019` CPU 使用率の内訳 (user/sys/iowait/steal)、`BL-020` cgroup の OOM 履歴と CPU・PIDs の上限、`BL-021` ディスク I/O 統計、`BL-029` プロセスの瞬間 CPU 使用率 | `internal/tools/system.go`・`sysinfo_*.go`・`processes_*.go`・`admin*.go` | 単体テスト・CI (Linux と Windows のランナーで実測値の形を確認できる) |
| ログ調査 | `BL-030` `log_query` の追加の `journalctl` 起動の削減と `next_cursor` のページング、`BL-031` 構造化フィールドの出力と `case_sensitive`、`BL-025` ログの追跡 (`tail -f` 相当) | `internal/tools/admin*.go`・`log_file.go` | 単体テスト・CI (`journalctl` のあるランナーは Linux のみ) |
| ネットワーク調査 | `BL-026` `net_list_interfaces` の統計、`BL-027` `net_check` の DNS レコード種別と問い合わせ先の指定、`BL-028` `net_check` の TLS の証明書チェーンと暗号スイート、`BL-032` `net_list_listeners` の Linux の走査の最適化と複数 PID | `internal/tools/net_*.go`・`listen_*.go`、`internal/policy/hosts.go` | 単体テスト・CI |
| 接続の継続と証跡 | `BL-013` SSH 切断時の自動再接続、`BL-011` クライアント側の監査ログ、`BL-010` Linux・macOS のパスワードの OS キーリング保存 | `internal/bridge/`・`session/`・`sshpass/`・`audit/` | 単体テスト・CI。再接続とキーリングは実機での確認が望ましい |

Table: 本案件の候補課題

- **現状コードの確認結果 (`main` `211b349`)**:
    - `BL-019`・`BL-029`: `sys_get_info` はメモリ、ロード アベレージ、cgroup のメモリ上限を返し、`proc_list`・`proc_inspect` は累積の `cpu_time_ms` を返します。瞬間の使用率には 2 点の計測 (数百ミリ秒の待機) が必要で、即時に答える既定の動作とは分けて設計する必要があります (両課題で計測の仕組みを共有できます)。
    - `BL-020`: `sys_get_info` の cgroup の情報は `cgroup_memory_limit_bytes` だけです。
    - `BL-021`: `disk_list` は容量、inode、マウント属性だけを返します。
- **その他の課題**: 優先度「中」の `BL-016` (remote-dns の `LD_PRELOAD` が効かない環境)、`BL-017`・`BL-018` (構造化データ・SQLite の新ツール)、`BL-022`〜`BL-024` (容量集計、圧縮形式、ログの時系列マージ)、`BL-033`〜`BL-048` (`net_request_http`・`search_grep` の改善、進捗通知、プロファイル管理、導入と `session` の改善、コンテナー・定期ジョブ・一括取得の新ツール) と、優先度「低」の 15 件は、上の群に入れていません。D で指定できます。
- **影響**: 選んだ範囲で、最終仕様、委譲する作業、検証手段が決まります。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) システム メトリクスの 4 件 (`BL-019`、`BL-020`、`BL-021`、`BL-029`)
- ➖ B: ログ調査の 3 件 (`BL-025`、`BL-030`、`BL-031`)
- ➖ C: ネットワーク調査の 4 件 (`BL-026`、`BL-027`、`BL-028`、`BL-032`)
- ➖ D: その他 (補足に対象課題を記載。接続の継続と証跡の群を含む)
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 16:59:24 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。対象を `BL-019`、`BL-020`、`BL-021`、`BL-029` の 4 件とすることを `LADR-002` へ反映しました。各課題の具体的な振る舞い (計測の待ち時間、出力の形、対応 OS) は版 2 の確認項目で確認します。

**Recommendation**

推奨: A  
優先した基準: 障害調査での切り分けの価値、課題間の設計の共有、CI での検証のしやすさ。  
理由: CPU の律速、I/O 待ち、仮想化ホストとの競合、コンテナーの上限による OOM を、`--read-only` の環境から切り分けられるようになります。`BL-019` と `BL-029` は 2 点の計測の仕組みを共有でき、4 件とも Linux と Windows のランナーで値の形を確かめられます。B と C も同程度の規模で、続く案件で扱えます。接続の継続と証跡 (D) は影響が大きく、実機での確認が要るため、時間を取れるときに単独の案件にすることを勧めます。

### Q-002 推進体制と委譲方針

**Status**: 解決済み

**Question**

本案件の推進体制と作業の委譲方針をどうしますか。

**Context**

- **経緯と背景**: 前案件 `261215-backlog-iteration16` は [LADR-003](261215-backlog-iteration16-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) のとおり、本セッション (Claude Code) が推進・管理・レビュー・git 操作を担い、作業を `grok` → `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲しました。`grok` は週間利用量の 60% 程度まで、`kiro-cli` と `claude` は上限なし、Fable による調査が必要な作業は `claude` を選び、委譲先の安全性オプション解除と git 操作を事前承認としました。
- **前案件の実績**: `grok` が 3 課題の実装を担い (2 件は別の worktree で並行)、本セッションのレビューで、Windows で見張りのプロセスが起動できなくなる不具合と、監査ログの理由の欠落を見つけて修正しました。PR はすべて CI 全 14 ジョブ通過でマージしました。

**Answer**

選択方式: 単一選択

- ➖ A: (推奨) 前案件と同じ (推進・レビュー・git 操作は本セッション、委譲順序 `grok` → `kiro-cli` → `claude`、`grok` は週間利用量の 60% 程度まで、Fable は `claude --model fable`、安全性オプション解除と git 操作は事前承認)
- ➖ B: 前案件と同じで、利用上限や委譲順序だけを変える (補足に記載)
- ✅ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: 推進・レビュー・git 操作は本セッション、委譲順序 `kiro-cli` → `claude`、Fable は `claude --model fable`、安全性オプション解除と git 操作は事前承認。grokは利用率が高くなってきたので除外します。

回答者: Tetsuo Honda  
回答日時: 2026-12-15 16:59:24 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で C (その他) が選択され、補足で体制が明記されています。推進・レビュー・git 操作は本セッション、委譲順序は `kiro-cli` → `claude`、Fable は `claude --model fable`、安全性オプション解除と git 操作は事前承認で、`grok` は利用率が高くなったため除外します。各委譲先の中のモデルの順序 (`kiro-cli` は `auto` → `sonnet5.5` → `opus5.5`、`claude` は `sonnet5.5` → `opus5.5`) と利用上限なしは補足に指定がないため、前案件と同じとして `LADR-003` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 実績ある運用の継続。  
理由: 前案件の体制で、並行の委譲を含めて全 PR を CI 全 14 ジョブ通過で完遂しています。各エージェントの利用残量 (特に `grok` の週間利用量) が変わっている場合は、B を選んで補足に記載してください (推奨案は利用残量を把握していません)。

### Q-003 検証範囲とリリース方針

**Status**: 解決済み

**Question**

本案件の受入条件 (検証範囲) とリリース方針をどうしますか。

**Context**

- **経緯と背景**: 前案件は、追加した単体テストの通過、ローカルの `make check`、PR 上の CI 全 14 ジョブの通過、日英ドキュメントと埋め込みヘルプの一致を受入条件とし、CI で確認できない項目はドキュメントに「未検証」と記載して、完了後に GitHub Release を発行しました。
- **本案件での注意点**: 推奨案 (A) のメトリクスは、OS や仮想化の環境で値が変わります (`steal` は仮想マシンでのみ意味を持ち、cgroup の値はコンテナーの中でのみ得られる)。CI のランナーで確かめられるのは値の形と計算の正しさで、特定の環境での値の妥当性は「未検証」と記載します。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (単体テスト、ローカル `make check`、CI 全 14 ジョブ、日英ドキュメントと埋め込みヘルプの一致)。CI で確認できない環境の項目は「未検証」と記載する。完了後に GitHub Release を発行する (最終判断は第 3 ゲート)
- ➖ B: A と同じ検証で、GitHub Release は発行しない
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 16:59:24 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。前案件と同じ受入条件、CI で確認できない環境の項目は「未検証」と記載すること、完了後のリリース (最終判断は第 3 ゲート) を `LADR-004` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 実績ある検証の継続、リリース頻度の維持。  
理由: 前案件と同じ条件で、CI で確かめられない環境依存の値を「未検証」と明記すれば、実機の段取りを待たずに提供できます。

### Q-004 BL-019・BL-029 瞬間の CPU 使用率の取り方

**Status**: 解決済み

**Question**

ホスト全体の CPU 使用率の内訳 (`BL-019`) とプロセスごとの瞬間の CPU 使用率 (`BL-029`) を、どのツールのどの引数で取れるようにしますか。

**Context**

- **現状コードの確認結果 (`main` `3e5df10`)**:
    - `sys_get_info` ([system.go](../../../internal/tools/system.go)) は即時に答え、CPU の情報は `num_cpu` と Linux の `load_avg` だけです。
    - `proc_list`・`proc_inspect` は起動からの累積の `cpu_time_ms` を返します (Linux は `/proc/<pid>/stat`、Windows は `GetProcessTimes`)。`proc_list` の `sort: cpu` は累積時間の順です。
    - 瞬間の使用率は、一定時間をおいた 2 回の計測の差から求めます。計測の間、ツールの応答はその時間だけ遅れます。
- **OS ごとに取れる内訳**: Linux は `/proc/stat` から `user`・`nice`・`system`・`idle`・`iowait`・`irq`・`softirq`・`steal` を取れます。Windows は `GetSystemTimes` から `user`・`system` (kernel から idle を引いたもの)・`idle` だけで、`iowait` と `steal` はありません。
- **各案の振る舞い**:

```text
案 A: 既存のツールに計測時間の引数を追加する (既定は計測しない)
  sys_get_info { "sample_ms": 500 }  → cpu_usage: { user, system, iowait, steal, idle, ... の割合 }
  proc_list { "sample_ms": 500, "sort": "cpu_percent" } → 各プロセスに cpu_percent
  proc_inspect { "pid": 1234, "sample_ms": 500 } → cpu_percent
  sample_ms は 100〜5000 ms。省略または 0 なら今と同じく即時に答える

案 B: 計測専用の新しいツールを 1 つ追加する
  sys_sample { "duration_ms": 500, "top": 10 }
    → ホストの CPU 内訳と、CPU 使用率の上位のプロセス (と BL-021 のディスク I/O の速度) を 1 回の計測で返す
  既存のツールは変えない

案 C: sys_get_info と proc_list で常に短い計測 (例: 250 ms) をして返す
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 既存のツール (`sys_get_info`、`proc_list`、`proc_inspect`) に `sample_ms` を追加する (既定は計測しない)
- ➖ B: 計測専用の新しいツールを追加する
- ➖ C: 常に短い計測をする
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 17:25:37 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`sys_get_info`、`proc_list`、`proc_inspect` に `sample_ms` を追加し、省略時は今と同じく計測しない方針を `LADR-005` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 既存の呼び出しの互換性と応答の速さ、ツール数を増やさないこと。  
理由: 既定の動作と応答時間は変わらず、必要なときだけ待ち時間を払って内訳を取れます。利用者は今と同じツールで調べられ、`--tools` のグループ分けも変わりません。B は 1 回で全体像を取れる利点がありますが、ツールが増え、既存のツールとの情報が重なります。C は既存の呼び出しがすべて遅くなります。

### Q-005 BL-021 ディスク I/O 統計の出し方

**Status**: 解決済み

**Question**

ブロック デバイスごとのディスク I/O 統計 (読み書きの回数、バイト数、I/O にかかった時間) を、どのツールでどの形 (累積値か速度か) で返しますか。

**Context**

- **現状コードの確認結果 (`main` `3e5df10`)**: `disk_list` ([admin.go](../../../internal/tools/admin.go)) はマウントごと (Windows はドライブごと) の容量、inode、読み取り専用の属性を返します。I/O の統計はありません。
- **OS ごとの取得元**: Linux は `/proc/diskstats` (デバイスごとの累積の読み書き回数、セクター数、時間、処理中の件数)。Windows は物理ディスクごとの `IOCTL_DISK_PERFORMANCE` (累積のバイト数、回数、時間。管理者権限なしで読める)。
- **累積値と速度**: 累積値は起動からの合計で、1 回の呼び出しで取れますが、今の負荷はわかりません。速度 (バイト/秒、回/秒、使用率) は、Q-004 と同じ 2 回の計測で求めます。
- **各案の振る舞い**:

```text
案 A: disk_list に io_stats の引数を追加し、デバイスごとの表を別に返す
  disk_list { "io_stats": true }               → devices: [{ name, reads, writes, read_bytes, write_bytes, io_time_ms, ... }] (累積値)
  disk_list { "io_stats": true, "sample_ms": 500 } → 上に加えて read_bytes_per_sec、write_bytes_per_sec、reads_per_sec、writes_per_sec、util_percent
  マウントとデバイスの対応は、disks[].device と devices[].name で引ける

案 B: ディスク I/O 専用の新しいツール (disk_io) を追加する (引数と出力は A と同じ)

案 C: 累積値だけを返す (速度は返さない。利用者が 2 回呼んで差を取る)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `disk_list` に `io_stats` (と Q-004 と同じ `sample_ms`) を追加し、累積値と速度を返す
- ➖ B: 専用の新しいツールを追加する
- ➖ C: 累積値だけを返す
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 17:25:37 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`disk_list` に `io_stats` と `sample_ms` を追加し、デバイスごとの累積値と (計測時は) 速度を返す方針を `LADR-006` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: Q-004 の推奨案との一貫性、ツール数を増やさないこと。  
理由: 容量と I/O の負荷を同じツールで調べられ、計測の引数も Q-004 と同じ形になります。Q-004 で B (専用ツール) を選ぶ場合は、ディスク I/O の速度もその専用ツールに含めるのが自然なため、この Q では C (累積値だけを `disk_list` に追加) を選んでください。

### Q-006 BL-020 cgroup の情報の範囲

**Status**: 解決済み

**Question**

コンテナー (cgroup) の情報として、`sys_get_info` に何をどの cgroup の版まで返しますか。

**Context**

- **現状コードの確認結果 (`main` `3e5df10`)**: [sysinfo_linux.go](../../../internal/tools/sysinfo_linux.go) は、cgroup v2 の `memory.max` と v1 の `memory.limit_in_bytes` から、有限でホストのメモリより小さい上限だけを `cgroup_memory_limit_bytes` に返します。
- **追加する候補**: メモリの使用量、OOM の回数 (v2 の `memory.events` の `oom`・`oom_kill`、v1 の `memory.oom_control` の `oom_kill`)、CPU の上限 (v2 の `cpu.max`、v1 の `cpu.cfs_quota_us`・`cpu.cfs_period_us`。CPU 何個分かに換算できる)、CPU の制限で止められた回数と時間 (v2 の `cpu.stat` の `nr_throttled`・`throttled_usec`)、プロセス数 (`pids.current`・`pids.max`)。
- **検証の制約**: CI のランナー (Ubuntu) は cgroup v2 です。v1 は、ファイルの内容を与える単体テストでしか確かめられません。Windows には相当する仕組みが一般的でないため、対象外とします。
- **各案の振る舞い**:

```text
案 A: sys_get_info に cgroup オブジェクトを追加する (v2 と v1 の両方を読む)
  cgroup: { version: 2, memory_current_bytes, memory_max_bytes, oom_events, oom_kill_events,
            cpu_limit (CPU 何個分), cpu_throttled_count, cpu_throttled_ms, pids_current, pids_max }
  既存の cgroup_memory_limit_bytes はそのまま残す。読めない値は省略する

案 B: A と同じ内容で、cgroup v2 だけを読む (v1 の環境では cgroup を省略する)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `sys_get_info` に `cgroup` オブジェクトを追加し、v2 と v1 の両方を読む
- ➖ B: A と同じ内容で、cgroup v2 だけを読む
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なるべく広いプラットフォームでの動作を担保(保証はしない)したい。

回答者: Tetsuo Honda  
回答日時: 2026-12-15 17:25:37 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択され、補足で「なるべく広いプラットフォームでの動作を担保 (保証はしない) したい」とあります。`sys_get_info` に `cgroup` オブジェクトを追加し、v2 と v1 の両方を読む方針に加え、補足を受けて、v1 と v2 の混在 (hybrid)、プロセスが属する cgroup の位置 (`/proc/self/cgroup`) と上位の階層の上限、読めない項目の省略にも対応することを `LADR-007` へ反映しました。動作は単体テストと CI の範囲で確かめ、それ以外の環境は「未検証」と記載します (保証はしない)。

**Recommendation**

推奨: A  
優先した基準: 調査対象の環境の広さ。  
理由: 古いディストリビューションや一部のコンテナー基盤では、今も cgroup v1 が使われています。既存の `cgroup_memory_limit_bytes` も v1 を読んでいるため、新しい項目も揃えるのが自然です。v1 の実環境での確認は「未検証」と記載します。v1 の環境を対象にしない場合は B を選んでください。
