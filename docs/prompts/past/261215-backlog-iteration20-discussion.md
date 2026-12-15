<!--
生成元: agree-before-implement スキル
文書種別: 検討用 Markdown (discussion)
最終更新日時: 2026-12-15 22:03:59 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261215-backlog-iteration20-overview.md`
下流文書: `261215-backlog-iteration20-lightadr.md`、`261215-backlog-iteration20-design.md`、`261215-backlog-iteration20-backlog.md` (未作成)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。最新版を読み直し、上流の `overview.md` がある場合はその `← **CURRENT**` から、なければ未回答・未解決の Q から再開します。
-->

# 261215 残課題対策 20 検討

ファイル名: `261215-backlog-iteration20-discussion.md`

## 明確化のための確認項目

### Q-001 本案件の対象範囲

**Status**: 解決済み

**Question**

対策元残課題一覧 ([261213-broad-review-backlog.md](../current/261213-broad-review-backlog.md)) の未着手課題のうち、本案件 (`261215-backlog-iteration20`) で対処する範囲をどれにしますか。複数の群を選んだ場合は、前案件と同じく群ごとのフェーズに分けて 1 案件で進めます。

**Context**

- **経緯と背景**: 前案件 `261215-backlog-iteration19` は `v20261215.5.0` で完了しました。未着手は優先度「中」19 件と「低」15 件です。影響するコードと検証手段がまとまる群は次のとおりです。

| 群 | 課題 | 主な影響対象 | 検証手段 |
| --- | --- | --- | --- |
| 調査ツールの追加 | `BL-046` コンテナーの一覧・状態・ログ (Docker・Podman)、`BL-047` 定期ジョブ (cron・systemd timer・タスク スケジューラー)、`BL-048` 読み取りの一括取得と初動トリアージ | `internal/tools/` の新しいツール | 単体テスト・CI (Linux のランナーの Docker、systemd timer、Windows のタスク スケジューラー) |
| 導入スクリプトの改善 | `BL-039` `deploy.sh` の永続パスの優先、`BL-040` Windows の空白を含むユーザー名での初回導入の失敗、`BL-041` Linux の初回導入の SSH 接続の往復の削減 | `.agents/skills/backscratcher-connect/scripts/` | CI のスクリプト検査と SSH のテスト (`ssh-windows` など)。一部は実機 |
| `session` と CLI の改善 | `BL-042` `session start` の `BACKSCRATCHER_SESSION`、`BL-043` ソケットのパスの 103 バイトの制限、`BL-044` `--detach` と `--confirm`、`BL-045` CLI `call` の配列引数の JSON の解釈 | `internal/session/`、`internal/cli/` | 単体テスト・CI |
| 構造化データの照会 | `BL-017` JSON・YAML・INI・CSV の照会と抽出、`BL-018` SQLite の読み取り専用の照会 | `internal/tools/`、`go.mod` | 単体テスト・CI。`BL-018` は純 Go の SQLite のモジュール (バイナリが数 MiB 増える) が要る |
| 接続の継続と証跡 | `BL-010` Linux・macOS のパスワードの OS キーリング保存、`BL-011` クライアント側の監査ログ、`BL-013` SSH 切断時の自動再接続 | `internal/bridge/`・`session/`・`sshpass/`・`audit/` | 単体テスト・CI。再接続とキーリングは実機での確認が望ましい |
| VS Code の画面の通知の確認 | `BL-063` (接続先の agent host を 1.134.0 に固定すれば試験できる見込み) | 文書 (`docs/ja/vscode-remote-ssh.md`、`docs/en/`) の検証済みの範囲 | 実機 (WSLg の Linux 版 VS Code)。画面の確認にユーザーの操作が要る |

Table: 本案件の候補課題

- **その他の課題**: 優先度「中」の `BL-016` (remote-dns の `LD_PRELOAD` が効かない環境)、`BL-036`〜`BL-038` (進捗通知、プロファイル管理、登録コマンドの生成) と、優先度「低」の 14 件 (MCP の Prompts・Completions など、CI の改善、ファイルの分割) は、上の群に入れていません。G で指定できます。
- **影響**: 選んだ範囲で、最終仕様、委譲する作業、検証手段が決まります。

**Answer**

選択方式: 複数選択 (選んだ群をフェーズに分けて進める。順序は補足に記載。記載がなければ表の順)

- ✅ A: (推奨) 調査ツールの追加の 3 件 (`BL-046`、`BL-047`、`BL-048`)
- ➖ B: 導入スクリプトの改善の 3 件 (`BL-039`、`BL-040`、`BL-041`)
- ✅ C: (推奨) `session` と CLI の改善の 4 件 (`BL-042`、`BL-043`、`BL-044`、`BL-045`)
- ➖ D: 構造化データの照会の 2 件 (`BL-017`、`BL-018`)
- ➖ E: 接続の継続と証跡の 3 件 (`BL-010`、`BL-011`、`BL-013`)
- ➖ F: VS Code の画面の通知の確認 (`BL-063`)
- ➖ G: その他 (補足に対象課題を記載)
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 21:58:00 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

複数選択で A と C (いずれも推奨) が選択されており、補足はありません。順序の記載がないため表の順とし、フェーズ 1 を A (調査ツールの追加: `BL-046`、`BL-047`、`BL-048`)、フェーズ 2 を C (`session` と CLI の改善: `BL-042`、`BL-043`、`BL-044`、`BL-045`) とすることを `LADR-002` へ反映しました。各課題の具体的な振る舞いは版 2 の確認項目で確認します。

**Recommendation**

推奨: A と C (フェーズ 1 を A、フェーズ 2 を C)  
優先した基準: 障害調査での価値、CI での検証のしやすさ、前案件と同じ進め方 (2 フェーズの並行) を使えること。  
理由: A は `--read-only` の環境で手段のない調査 (コンテナー、定期ジョブ) と、初動の往復の削減で、本ツールの用途の中心です。C はクライアントの使い勝手の不具合 (環境変数の非対称、長いパスでの失敗、配列引数の誤解釈) で、どれも小さく単体テストで確かめられます。両者は変更するファイルが重ならないため並行できます。B は導入の不具合 (`BL-040`) を含みますが、Windows の空白を含むユーザー名と多段 SSH の確認に実機が要るため、単独の案件を勧めます。D の `BL-018` はバイナリの大きさと依存の判断が要ります。

### Q-002 推進体制と委譲方針

**Status**: 解決済み

**Question**

本案件の推進体制と作業の委譲方針をどうしますか。

**Context**

- **経緯と背景**: 前案件 `261215-backlog-iteration19` は [LADR-003](../past/261215-backlog-iteration19-lightadr.md#ladr-003-推進体制と委譲順序および事前承認) のとおり、本セッション (Claude Code) が推進・管理・レビュー・git 操作を担い、作業を `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`) → `claude` (`sonnet5.5` → `opus5.5`) の順で委譲しました (`grok` は除外)。Fable による調査が必要な作業は `claude` を選び、委譲先の安全性オプション解除と git 操作を事前承認としました。
- **前案件の実績**: `kiro-cli` (`auto`) が 2 つのフェーズ (6 課題) のコードとドキュメントを、2 つの worktree で並行して担いました。本セッションのレビューで、出力の上限の節の続きの読み方の記述の不足を直し、外部のモジュールのライセンスと `govulncheck` を確かめました。PR はすべて CI 全 14 ジョブ通過でマージしました。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (推進・レビュー・git 操作は本セッション、委譲順序 `kiro-cli` → `claude`、Fable は `claude --model fable`、安全性オプション解除と git 操作は事前承認)
- ➖ B: 前案件と同じで、利用上限や委譲順序だけを変える (補足に記載)
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 21:58:00 JST (ファイルへの記入。対話で「書きました」と通知)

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
- **本案件での注意点**: 推奨案の `BL-046` (コンテナー) と `BL-047` (定期ジョブ) は OS と製品 (Docker・Podman、systemd の版) で動作が変わります。CI のランナーにある環境 (Ubuntu の Docker と systemd、Windows のタスク スケジューラー) で確かめ、ほかの環境 (Podman、containerd、macOS の launchd) は「未検証」と記載します。

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 前案件と同じ (単体テスト、ローカル `make check`、CI 全 14 ジョブ、日英ドキュメントと埋め込みヘルプの一致)。CI で確認できない環境の項目は「未検証」と記載する。完了後に GitHub Release を発行する (最終判断は第 3 ゲート)
- ➖ B: A と同じ検証で、GitHub Release は発行しない
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 21:58:00 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。前案件と同じ受入条件と、完了後のリリース (最終判断は第 3 ゲート) を `LADR-004` へ反映しました。CI にない環境 (Podman、containerd、macOS の launchd など) は「未検証」と記載します。

**Recommendation**

推奨: A  
優先した基準: 実績ある受入条件の継続。  
理由: 前案件と同じ条件で品質を確かめられ、利用者へ配布する版が残ります。リリースの最終判断は第 3 ゲートで行えます。

### Q-004 BL-046 コンテナーの調査の手段

**Status**: 解決済み

**Question**

コンテナーの一覧とログを、どの手段で取得するツールにしますか。

**Context**

- **現状**: `--read-only` や `--tools -exec` の環境では、`net_request_http` の `unix_socket` で Engine API の要求を組み立てるしかありません。`unix_socket` への接続は、`--allow-host` があれば `CheckUnixSocket` で検査します ([policy.go](../../../internal/policy/policy.go))。
- **手段の違い**: Docker と Podman は互換の Engine API (Unix ソケット、Windows の Docker は名前付きパイプ `//./pipe/docker_engine`) を持ちます。CLI (`docker ps --format json`) は製品と版で出力が違い、CLI が入っていない環境 (API だけの Podman の運用など) があります。containerd (`crictl`・`ctr`) は API が別で、どの案でも対象外とします。
- **ソケットの権限**: Docker のソケットに接続できる利用者は、実質的にホストの root と同じ権限を持ちます。ツールは読み取り (`GET`) の要求だけを送ります。
- **各案の振る舞い**:

```text
案 A: Engine API を使う 2 つのツール (admin グループ、読み取り専用)
  container_list { "all": true, "socket": "/run/podman/podman.sock" }
    → containers: [{ id, names, image, state, status, health, restart_count, created, ports, labels }]、runtime (docker / podman)、socket
  container_logs { "container": "web", "tail_lines": 200, "since": "30m", "timestamps": true }
    → lines: [{ stream (stdout / stderr), time, text }]
  socket を省略した場合は、/var/run/docker.sock、/run/podman/podman.sock、$XDG_RUNTIME_DIR/podman/podman.sock の順に探す
  ソケットの接続は CheckUnixSocket で検査する。Windows は名前付きパイプ

案 B: CLI (docker / podman) を内部で起動する 2 つのツール (出力の形は A と同じ)

案 C: A を基本とし、ソケットに接続できない場合は CLI に切り替える
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) Engine API (Docker と Podman の互換の API) を使う `container_list` と `container_logs` を追加する
- ➖ B: CLI を内部で起動するツールにする
- ➖ C: Engine API を基本とし、接続できない場合は CLI に切り替える
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 22:03:14 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。Engine API を使う `container_list` と `container_logs` を追加する方針を `LADR-005` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 製品と版による違いの少なさ、追加の実行ファイルに依存しないこと、検証のしやすさ。  
理由: Engine API は Docker と Podman で互換で、JSON の形が安定しています。CI の Ubuntu のランナーの Docker で確かめられます。CLI は出力の形が製品で違い、C は 2 つの経路の検証が要ります。ソケットに接続できない利用者 (`docker` グループでない) は、CLI でも同じく権限がないため、C の利点は小さいです。

### Q-005 BL-047 定期ジョブの一覧の形

**Status**: 解決済み

**Question**

定期ジョブ (cron、systemd timer、タスク スケジューラー) を、どの形で返しますか。

**Context**

- **現状**: 定期ジョブを一覧する専用のツールはなく、`fs_read` で cron のファイルを読むか、`exec_run` で `systemctl list-timers` や `schtasks` を使う必要があります。
- **情報源**: Linux は `/etc/crontab`、`/etc/cron.d/*`、利用者の crontab (`/var/spool/cron/crontabs/*`、`/var/spool/cron/*`。root でないと読めないことが多い)、`/etc/cron.{hourly,daily,weekly,monthly}` と、`systemctl list-timers --all` (次回と前回の実行の時刻、起動するユニット)。Windows はタスク スケジューラー (次回と前回の実行の時刻、前回の結果のコード、有効と無効)。macOS の launchd は対象外です。
- **各案の振る舞い**:

```text
案 A: 1 つのツール sched_list (admin グループ、読み取り専用) で情報源をまとめて返す
  sched_list { "source": "all" }     source: all (既定)、cron、systemd、windows
    → jobs: [{ source, name, schedule, command (cron) / unit (systemd) / actions (Windows),
               user, enabled, next_run, last_run, last_result, file }]
       読めなかったファイル (他の利用者の crontab など) は warnings に入れる
  systemd の timer は、起動するサービスの前回の結果 (Result、終了コード) も返す

案 B: 情報源ごとに別のツール (cron_list、timer_list、task_list) にする
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 1 つのツール `sched_list` で情報源をまとめて返す
- ➖ B: 情報源ごとに別のツールにする
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 22:03:14 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。1 つのツール `sched_list` で情報源をまとめて返す方針を `LADR-006` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 「この時刻に何が動くか」を 1 回で答えられること、ツールの数を増やさないこと。  
理由: 負荷の急増やバッチの未実行の調査では、情報源を問わず定期ジョブを並べて見ることが多いです。`source` で絞り込めるため、B の利点も得られます。

### Q-006 BL-048 一括取得の形

**Status**: 解決済み

**Question**

複数の読み取りと初動の調査を、どの形で 1 回の呼び出しにまとめますか。

**Context**

- **現状**: ツールは 1 回の呼び出しで 1 つの操作です。初動の調査 (ホストの情報、ディスク、メモリー、CPU を使うプロセス、待ち受け、直近のエラーのログ) には 6 回以上の往復が要り、多段の SSH では時間がかかります。
- **安全の条件**: まとめた中の各操作に、単独の呼び出しと同じポリシーの検査、`--redact`、監査ログを当てる必要があります。出力の上限 (`--max-output`) は、各操作に分けて配ります。
- **各案の振る舞い**:

```text
案 A: 読み取り専用のツールを複数呼ぶ汎用のツール batch_call と、初動の調査の定型 (preset)
  batch_call { "calls": [ { "tool": "fs_read", "args": { "path": "/etc/hosts" } },
                          { "tool": "disk_list", "args": {} } ] }
  batch_call { "preset": "triage" }   → sys_get_info、disk_list、proc_list (CPU の上位)、net_list_listeners、
                                         log_query (直近 1 時間の err 以上) を実行
    → results: [{ tool, result | error, truncated }]
  対象は読み取り専用のツール (--read-only で公開されるもの) だけ。1 回に 20 件まで、同時に 4 件まで実行
  各呼び出しは単独の呼び出しと同じ処理 (ポリシー、--redact、監査ログ) を通る。出力の上限は件数で等分し、余りを後の件に回す

案 B: 専用の 2 つのツール fs_read_batch (複数ファイルの読み取り) と sys_triage (初動の調査) を追加する

案 C: 汎用の batch_call だけを追加する (定型なし)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 汎用の `batch_call` と、初動の調査の定型 (`preset: "triage"`) を追加する
- ➖ B: 専用の `fs_read_batch` と `sys_triage` を追加する
- ➖ C: 汎用の `batch_call` だけを追加する
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 22:03:14 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。汎用の `batch_call` と定型 `triage` を追加する方針を `LADR-007` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 既存のツールの検査と監査をそのまま使えること、組み合わせの自由さ、初動の手軽さ。  
理由: 汎用の形なら、ファイルの読み取りに限らず任意の読み取りの組み合わせを 1 回にでき、各ツールの検査と監査を作り直す必要がありません。定型の `triage` は最初の 1 回を簡単にします。B は用途ごとに検査と出力の配分を作るため、実装と保守が増えます。

### Q-007 BL-043 長いソケットのパスの扱い

**Status**: 解決済み

**Question**

セッションのソケットのパスが Unix ドメイン ソケットの上限 (103 バイト) を超える場合、どう扱いますか。

**Context**

- **現状コードの確認結果 (`main` `317253d`)**: セッションのディレクトリは、`XDG_RUNTIME_DIR` があれば `$XDG_RUNTIME_DIR/backscratcher/sessions`、なければ一時ディレクトリ (macOS は `/tmp`) の下の `backscratcher-<uid>/sessions` です ([os_unix.go](../../../internal/session/os_unix.go))。ソケットのパス (`<ディレクトリ>/<名前>.sock`、名前は 32 文字まで) が 103 バイトを超えるとエラーにし、`BACKSCRATCHER_SESSION_DIR` の指定を求めます ([session.go](../../../internal/session/session.go))。
- **起きる場面**: `XDG_RUNTIME_DIR` や `TMPDIR` が長い環境と、長いセッション名の組み合わせです。
- **各案の振る舞い**:

```text
案 A: 既定のディレクトリで長すぎる場合だけ、短いディレクトリ /tmp/backscratcher-<uid>/sessions に自動で切り替える
  (所有者と権限は既存のディレクトリと同じく検査する。状態とログのファイルも同じディレクトリに置く)
  BACKSCRATCHER_SESSION_DIR を明示した場合は今と同じくエラー

案 B: 長すぎる場合は、ソケットの名前をセッション名のハッシュ (短い固定長) にする
  (状態のファイルは元の名前のまま。ソケットのパスは状態のファイルに記録する)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 既定のディレクトリで長すぎる場合だけ、短いディレクトリに自動で切り替える
- ➖ B: ソケットの名前をハッシュで短くする
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 22:03:14 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。既定のディレクトリで長すぎる場合だけ短いディレクトリに切り替える方針を `LADR-008` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 仕組みの単純さ、既存のファイルの配置との一貫性。  
理由: セッションのファイルの配置が 1 つのディレクトリにまとまったままで、`session list` などの既存の処理を変えずに済みます。B はディレクトリそのものが長い場合 (名前が短くても超える場合) に効かないことがあります。

### Q-008 BL-044 切り離したセッションでの確認

**Status**: 解決済み

**Question**

`session start --detach` で切り離したセッションで、接続先の `--confirm` (実行前の確認) をどう扱いますか。

**Context**

- **現状コードの確認結果 (`main` `317253d`)**: 確認は、前面で動くセッションの端末でだけ尋ねます。切り離したセッションと端末のないセッションは、確認の要るツールを拒否します ([confirm.go](../../../internal/session/confirm.go))。
- **設計の前提**: `backscratcher call` はエージェント自身が実行するため、セッションは確認の答えを `call` の側から受け取りません (エージェントが自分で承認できてしまうため)。答えは利用者が端末で入力したものに限ります。
- **各案の振る舞い**:

```text
案 A: 利用者が自分の端末で実行する承認のコマンドを追加する
  backscratcher session approve [--session NAME]
    → 標準入力と標準出力が端末の場合だけ動く (端末でなければ終了コード 2)
       切り離したセッションの確認待ちの質問を 1 つずつ表示し、y / n を尋ねる。Ctrl+C で終える
  切り離したセッションは、確認の要るツールの呼び出しを、approve が答えるまで (接続先の確認の時間の上限まで) 保留する
  approve が動いていない間の質問は、時間切れで拒否する

案 B: 今のまま拒否し、確認が要る場合は別の端末で前面のセッションを使う手順をドキュメントに書く (コードは変えない)

案 C: OS のダイアログ (Windows のメッセージ ボックス、macOS の osascript、Linux の zenity) で尋ねる
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) 利用者の端末で実行する `session approve` を追加する
- ➖ B: 今のまま拒否し、手順をドキュメントに書く
- ➖ C: OS のダイアログで尋ねる
- ➖ D: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 22:03:14 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。利用者の端末で実行する `session approve` を追加する方針を `LADR-009` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 答えが利用者の入力に限られること (前提の維持)、切り離した運用との両立。  
理由: 承認は利用者が端末で行い、`call` の側からは答えられないため、今の安全の前提を保てます。C はデスクトップのない環境 (SSH だけのクライアント) で使えません。B は運用の負担が残ります。

### Q-009 BL-045 CLI の配列引数の JSON

**Status**: 解決済み

**Question**

`backscratcher call` で、配列やオブジェクトの値を JSON で渡す方法をどうしますか。

**Context**

- **現状コードの確認結果 (`main` `317253d`)**: `KEY=VALUE` は入力スキーマの型に変換し、文字列の配列は `KEY=VALUE` の繰り返しで要素を足します ([args.go](../../../internal/cli/args.go))。`argv='["ls","-l"]'` は、1 つの要素 `["ls","-l"]` になります。JSON をまとめて渡すには `--json FILE` を使います。
- **各案の振る舞い**:

```text
案 A: KEY:=JSON の記法を追加する (値を JSON として読み、型を検査する。httpie と同じ記法)
  backscratcher call exec_run argv:='["ls","-l"]'
  KEY:=@FILE で、ファイルの内容を JSON として読む
  加えて、文字列の配列の KEY=VALUE で値が "[" で始まり JSON の配列として読める場合は、
  標準エラーに「KEY:= を使うと JSON として渡せる」と案内する (値は今と同じく 1 つの要素)

案 B: 文字列の配列の KEY=VALUE で、値が "[" で始まり JSON の配列として読める場合は、JSON として読む
  (文字どおりの "[" で始まる要素は KEY=@@... のような逃がし方を決める)
```

**Answer**

選択方式: 単一選択

- ✅ A: (推奨) `KEY:=JSON` の記法を追加し、JSON らしい値には案内を出す
- ➖ B: `[` で始まる値を JSON の配列として読む
- ➖ C: その他
- ➖ X: 意図不明 (詳細な質問内容に再生成すること)

その他の回答 / 補足: なし

回答者: Tetsuo Honda  
回答日時: 2026-12-15 22:03:14 JST (ファイルへの記入。対話で「書きました」と通知)

**Assessment**

単一選択で A (推奨) が選択されており、補足はありません。`KEY:=JSON` の記法と案内を追加する方針を `LADR-010` へ反映しました。

**Recommendation**

推奨: A  
優先した基準: 既存の呼び出しとの互換性、解釈の予測しやすさ。  
理由: 今の `KEY=VALUE` の意味は変えず、JSON を渡す意図を記法で明示できます。配列以外 (オブジェクト、数値の配列) にも使えます。B は文字どおりの `[` で始まる文字列の意味が変わり、既存のスクリプトが壊れることがあります。
