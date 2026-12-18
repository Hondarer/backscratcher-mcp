<!--
生成元: agree-before-implement スキル (案件参考資料)
文書種別: 参考資料 (advisory)
最終更新日時: 2026-12-13 22:12:10 JST
最終更新エージェント: agy / セッション ID: eb5ba952-090c-469b-a339-0174750f8c8b
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-overview.md` (削除あり)
下流文書: `261213-broad-review-discussion.md`、`261213-broad-review-lightadr.md`、`261213-broad-review-design.md`、`261213-broad-review-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。この文書は `main` の `2ffbc63` 時点における広範レビューの結果を記録した参考資料です。案件の進行と合意は `261213-broad-review-overview.md` と `261213-broad-review-discussion.md` で管理します。
-->

# 261213 広範レビューと改善 レビュー報告

ファイル名: `261213-broad-review-advisory.md`

対象コミット: `main` (`2ffbc63`)  
対象範囲: Go コア実装 (約 5.9 万行)、同梱エージェント スキル (5 本)、ドキュメント (`docs/ja/`、`docs/en/`、`README.md`)、CI・ビルド設定

この文書は、`backscratcher-mcp` に対して「世間一般のリモート調査・障害対応 (SRE・運用) ツールとしての要件」および「現行実装のセキュリティ・信頼性・性能・運用性」の両面から実施した広範レビューの報告を、検討の起点となる参考資料として記録したものです。

## 総評 (強みと現在地)

`backscratcher-mcp` は、SFTP・`sshd` ポート転送不要の単一 stdio アーキテクチャーで多段 SSH・コンテナー・Windows / Linux 閉鎖環境まで一気通貫に扱える高い完成度を備えています。特に以下の設計は一般的な SSH 系 MCP ツールに対して明確な優位性があります。

- ターゲット側での文字コード (Shift_JIS / EUC-JP / UTF-16)・改行・PowerShell 引用符吸収
- `inFlightLimit`・バイト公平スケジューラ・`part` 分割による単一 stdio 多重化チャネル
- PGID/SID・Windows Job Object・`sudo` クリーンアップによる「接続終了時にプロセスを残さない」ライフサイクル管理
- MCP Elicitation (`--confirm`)・構造化出力 (`outputSchema`)・`doclinks` / `docsync` 自動検査を含む高品質な CI 基盤

一方で、安全に本番・閉鎖環境へ導入して使う一般的な調査ツールとして見た場合、以下の 5 領域に明確な改善余地があります。

1. ポリシー・セキュリティ制御・認証情報管理・監査ログの抜け穴と機能不足
2. `--read-only` 環境で顕在化する一般的な調査機能の空白
3. 既存ツールの実装バグ・出力設計の不統一・MCP プロトコル活用余地
4. 接続レジリエンス・転送性能・リソース管理・`remote-dns` / プロキシの制約
5. マルチ ターゲット運用・導入体験・スキルおよび文書の乖離・テスト保守性

## 最優先で修正すべきセキュリティ・ポリシー・監査の課題

### ポリシー強制の抜け穴とバイパス

1. **`CheckWriteEntry` と `fs_remove` の末尾 `/` 不整合による `--allow-path` / `protectedPath` 回避 (Unix)**
    - [policy.go](../../../internal/policy/policy.go#L280-L296) の `CheckWriteEntry` は `filepath.Abs` で末尾の `/` を落としたパスを `os.Lstat` するため、`/allowed/link -> /outside` のようなシンボリック リンクに `/allowed/link/` を渡すと「リンク自体の削除」として許可されます。
    - しかし [fsops.go](../../../internal/tools/fsops.go#L221-L234) は未正規化の `in.Path` をそのまま `os.Lstat`・`removeTree` に渡すため、POSIX の仕様上リンクが追従され、`recursive: true` で `--allow-path` 外の `/outside` 配下や保護対象 (`/` や `$HOME`) を再帰削除できてしまいます。
    - **推奨改善**: `CheckWriteEntry` と各ハンドラー入口で末尾パス区切りを拒否するか、`filepath.Clean` 済みパスおよび `O_NOFOLLOW` 相当で一貫処理します。

2. **`exec_run` / `job_start` の `env` 引数による `--allow-command` バイパス**
    - [policy.go](../../../internal/policy/policy.go#L391-L406) はベース名指定 (例: `argv: ["git"]`) 時に `isPathProgram` 検査を行わずグロブ一致で許可します。一方、[proc.go](../../../internal/proc/proc.go#L92-L115) は `in.Env` をマージした後の環境変数で `lookupPath(spec.Argv[0], cmd.Env)` を実行して `cmd.Path` を決定します。
    - そのため `--allow-command git` 下でも、書込可能ディレクトリに同名の任意実行ファイルを配置し、`env: {"PATH": "..."}` や `LD_PRELOAD` / `GIT_SSH_COMMAND` 等を渡すことで制限を迂回できます (`in.Env` が `EnvFilter` の後にマージされる点も影響)。
    - **推奨改善**: `--allow-command` 有効時は `in.Env` による `PATH` / `PATHEXT` / `LD_PRELOAD` 等の危険変数上書きを禁止し、解決済み実行パスを本来の `PATH` 解決先と `os.SameFile` で照合します。

3. **`bridge` / `session` 経由 (および `ClientInfo.Name` 偽装) での `fs_read(base64)` `--redact` 無効化とエラー文伏せ字漏れ**
    - [files.go](../../../internal/tools/files.go#L317-L322) および [files.go](../../../internal/tools/files.go#L611-L627) の `fromBridge(req)` は `ClientInfo.Name == "backscratcher-bridge"` のみで判定しています。[bridge.go](../../../internal/bridge/bridge.go#L576-L596) はエージェントの通常呼び出しも同じ接続で中継するため、`bridge` / `session` 経由の全エージェント呼び出しで `screen = false` となり、`fs_read(content_encoding="base64")` の `--redact` 検査と `MaxOutputBytes` 制限が完全にバイパスされます (直接接続でも `ClientInfo.Name` 偽装で同様)。
    - さらに [tools.go](../../../internal/tools/tools.go#L246-L254) では `err != nil` の場合に `d.Proxy.Mask` しか呼ばず `d.Policy.RedactString` が未適用です (`net_request_http` の `save_to` 非 2xx エラー本文 [net_http.go](../../../internal/tools/net_http.go#L465-L469) や管理コマンドのエラー出力が素通り)。また `net_request_http` / `net_exchange` / `reg_read` の Base64 出力にも事前スクリーニングがありません。
    - **推奨改善**: `bridge` 内部の転送用呼び出しとエージェントからの通常中継を明確に分離し、エージェント経由には常に `screen = true`・サイズ上限を適用します。また `err.Error()` および Base64 返却系ツールにも `RedactString` を適用します。

4. **ネットワーク制御 (SSRF / DNS Rebinding / IPv6 ゾーン ID) の抜け穴**
    - [hosts.go](../../../internal/policy/hosts.go#L242-L259) の `DenyControl` と `addresses()` が `net.ParseIP` を使うため、IPv6 ゾーン ID 付きアドレス (例: `fe80::1%eth0`) で `ip == nil` となり fail-open (許可) になります (`SplitHostPort` 失敗時も `return nil`)。
    - [forward/bridge.go](../../../internal/forward/bridge.go#L497-L500)・[forward/socks.go](../../../internal/forward/socks.go#L87-L96) は `--forward-local-deny-host` の CIDR 判定を bridge 側 DNS で行いますが、実接続は未解決ホスト名をターゲットへ渡して再解決するため、DNS Rebinding や split-horizon DNS で CIDR 拒否を迂回可能です。
    - [clientproxy/gateway.go](../../../internal/clientproxy/gateway.go#L294-L355) (上流プロキシ使用時) と [net_http.go](../../../internal/tools/net_http.go#L280-L297) (プロキシ経由時) は `DialContext` の CIDR 検査を通らず、また `clientproxy` / `forward` / `--allow-host` のいずれにもループバック・RFC1918・クラウド メタデータ (`169.254.169.254`) を既定拒否する SSRF ガードがありません。
    - [hosts.go](../../../internal/policy/hosts.go#L278-L287) の `MatchUnix` はシンボリック リンク解決を行わないため、許可パターン配下のリンクから `/var/run/docker.sock` 等へ接続可能です。
    - [remotedns/resolver.go](../../../internal/remotedns/resolver.go#L107-L206) にホスト許可・拒否リストがなく、クライアント側内部ネットワークの任意名探索や DNS トンネリングが可能です。

5. **`--confirm` のリプレイ耐性と判定の厳格化**
    - [policy.go](../../../internal/tools/policy.go#L80-L94) の `confirmState` はノンス・有効期限・ワンタイム消費を持たないステートレス HMAC であり、直接接続時は同一セッション内で承認トークンを再利用できます。また 90-92 行目で `r.Content["approve"]` 欠落時に fail-open になるため `!ok || !v` へ修正すべきです。
    - `checkPolicy` から `--confirm` のユーザー応答待ちを経て実行に至るまでの間にファイル・シンボリック リンクが差し替わる TOCTOU 窓があります (特に [edit.go](../../../internal/tools/edit.go#L148-L176) の `in.prepared` キャッシュ)。

### 認証情報管理の強化ポイント

- **`routeproxy` の `--password-file` 権限チェックが緩い**: [passwordfile.go](../../../internal/routeproxy/passwordfile.go#L20) が `ownerdir.OpenPrivate` ではなく `ownerdir.OpenTrusted` (書き込みのみ禁止・`0644` 等の他ユーザー読み取りを許容) を呼んでいます。`OpenPrivate` に変更すべきです。
- **`sshpass` の保存・復号保護**: Linux / macOS では [protect_other.go](../../../internal/sshpass/protect_other.go#L6) が平文ディスク保存です。また Windows DPAPI を含め [askpass.go](../../../internal/sshpass/askpass.go#L146-L184) は呼び出し元の親プロセスが `ssh` か検証せずに復号値を返すため、ローカルでコマンド実行できる同一ユーザー (AI エージェント等) が全保存パスワードを抽出可能です。OS キーリング対応と親プロセス検証の導入が望ましいです。
- **`askpass` FIFO 内のパスワード滞留**: [askpass_unix.go](../../../internal/askpass/askpass_unix.go#L45-L55) は 3 回分の平文パスワードを FIFO に事前投入するため、認証成功後も 2〜3 個分のパスワードが最大 30 分間カーネル バッファーに残留します。1 回ずつオンデマンド供給する設計へ見直すべきです。

### 監査ログ (internal/audit/) の実用性ギャップ

- **相関情報と実行結果の欠落**: [audit.go](../../../internal/audit/audit.go#L79-L100) に `session_id` / `pid` / `SSH_CONNECTION` / `clientInfo` がなく、同一日次ファイルへ複数セッションが追記しても紐付けできません。また `exec_run` の `exit_code` (非 0 でも `is_error: false` のため監査上は成功に見える) や HTTP `status` が記録されません。
- **マスク漏れと `--redact` 未連動**:
    - `RegWriteInput` ([registry.go](../../../internal/tools/registry.go#L31-L37)) と `NetCheckInput` ([net_check.go](../../../internal/tools/net_check.go#L22-L30) の URL 認証情報) に `AuditArgs()` が未実装です。
    - [net_http.go](../../../internal/tools/net_http.go#L52-L86) で URL クエリ文字列 (`?api_key=...` 等) および `X-Password` / `X-Session-Id` 等のヘッダーがマスクされません。
    - `--redact` / `--redact-pattern` が `audit.Logger` に渡っていません ([server.go](../../../internal/server/server.go#L43-L46))。
- **耐障害性・改ざん耐性・クライアント側監査**:
    - 1 日あたりのサイズ上限がなく、`dailyWriter.Write` の失敗が握りつぶされます ([audit.go](../../../internal/audit/audit.go#L116-L133))。Windows では `ownerdir` を使っておらず継承 ACL のまま書かれます。
    - クライアント側 (`bridge` / `session`) に構造化監査ログ機能がなく、`transfer_*` / `proxy_rules_update` / `forward_open` 等の操作履歴や、ターゲット改ざんから隔離された証跡が残せません。

## 世間一般の調査ツール要件との機能ギャップ

本番環境で推奨される `--read-only` や `--tools -exec` (シェル実行禁止) 構成では、専用ツールでカバーされない領域が一切調査できなくなります。一般的な障害調査・インシデント対応・SRE 調査ツールに求められる基本要件と比べると、以下の領域が手薄です。

Table: 世間一般の調査ツール要件とのギャップ

| 調査領域 | 現状の実装 | 不足している一般的要件・改善提案 |
| --- | --- | --- |
| システム メトリクス・OS 基礎状態 | `sys_get_info` は OS/arch/user/num_cpu 等のみ ([system.go](../../../internal/tools/system.go#L110-L144))。`disk_list` は容量のみ。 | メモリ・Swap 使用量、ロード アベレージ、CPU 使用率内訳 (user/sys/iowait/steal)、Uptime、OS ディストリビューション・カーネル版、現在時刻・タイム ゾーン、cgroup リソース上限・OOM 履歴、ディスク I/O 統計、ディレクトリ別容量集計 (`du` 相当) |
| ログ調査 | `log_query` は journald / Windows Event Log 専用 ([admin_linux.go](../../../internal/tools/admin_linux.go#L246-L275))。`fs_read` はバイト末尾読みのみ。 | 平文ログ ファイル (`/var/log/*`、アプリ ログ) および圧縮ローテーション ログ (`.1`、`.gz`、`.zst`) の検索・閲覧、行単位の末尾読み (`fs_read` の `tail_lines` / 負の `line_start`)、複数ファイル時系列マージ、リアルタイム追跡 (`tail -f` 相当) |
| ネットワーク詳細診断 | `net_list_listeners` は LISTEN TCP / 未接続 UDP のみ ([listen_linux.go](../../../internal/tools/listen_linux.go#L31-L34))。`net_check` は `LookupHost` + TCP/TLS。 | アクティブ接続一覧 (`ss -tanp` 相当: `ESTABLISHED` / `TIME_WAIT` / `CLOSE_WAIT` 等の状態集計・接続先・PID)、ルーティング テーブル、DNS 設定 (`/etc/resolv.conf`、`/etc/hosts`)、I/F エラー・ドロップ統計、DNS レコード種別 (CNAME/MX/TXT/SRV/PTR) と指定ネーム サーバー照会、TLS 証明書チェーン・IP SAN・暗号スイート |
| プロセス深掘り (`top` / `lsof` 相当) | `proc_list` は PID 順固定、RSS・コマンド ラインのみ ([system.go](../../../internal/tools/system.go#L256-L311))。 | CPU 時間・使用率、スレッド数、ソート (CPU / メモリ / 起動時刻)、user/state フィルター、オープン FD 一覧 (ファイル・ソケット・パイプ)、CWD・実行バイナリ パス・cgroup |
| 差分・アーカイブ・構造化データ | `fs_manifest` (SHA-256 一覧) のみ。 | `fs_diff` (2 ファイル比較・unified diff)、アーカイブ閲覧・検索 (`.tar.gz` / `.zip` / `.gz` の展開なし読取・grep)、構造化データ (JSON / JSONL / YAML / INI / CSV / SQLite) のクエリ・パス抽出 (64 KiB 上限下での大規模設定・ログ調査に不可欠) |
| コンテナー・定期ジョブ・バッチ調査 | Docker API は `net_request_http` の Unix ソケット手動呼び出し。単発ツールのみ。 | コンテナー一覧・ログ確認、cron / systemd timer / Windows タスク スケジューラ確認、読み取り系バッチ (複数ファイルの `fs_stat` / `fs_read` や初動トリアージ一括取得)、複数ホスト横断調査の仕組み |

## 既存ツールの実装バグ・出力設計・MCP プロトコル活用の改善点

### 確認された明確なバグと意図しない挙動

1. **`log_query` の `timeout_sec` が `DefaultTimeout` (60s) を超えられない**: [admin.go](../../../internal/tools/admin.go#L306) は `scanCtx` に `in.TimeoutSec` を設定しますが、内部で呼ぶ `d.runTool` ([admin_host.go](../../../internal/tools/admin_host.go#L21-L23)) と Windows 版 [admin_windows.go](../../../internal/tools/admin_windows.go#L316-L320) が `d.Cfg.DefaultTimeout` を固定指定しており、60 秒で打ち切られます。
2. **`cmdline.parseInterleaved` の `--` 処理バグ**: [cmdline.go](../../../internal/cmdline/cmdline.go#L158-L174) は `rest[0] == "--"` で終了判定していますが、Go 標準 `flag.FlagSet.Parse` が `--` を自ら消費してしまうため、`--` 以降の 2 つ目以降の引数が `-` 始まりだとフラグとして誤解釈されます。
3. **`job_read` の `until` が `wait_sec` 省略時に黙って無視される**: [exec.go](../../../internal/tools/exec.go#L401-L403) で `in.WaitSec > 0` のときのみ待機ループに入るため、`until` だけ指定してもエラーにならず `matched: false` で即返却されます。
4. **`fs_read` の `sha256` 二重読み込みレース**: [files.go](../../../internal/tools/files.go#L327-L333) が本文読取完了後にファイルを再読込して `sha256` を計算するため、読取中に更新されると `content` と `sha256` が不整合になります (読取ストリームに `io.TeeReader` で同時計算すべき)。
5. **`uninstall.sh` の Windows ディレクトリ削除エラー握り潰し**: [uninstall.sh](../../../.agents/skills/backscratcher-connect/scripts/uninstall.sh#L123-L136) のディレクトリ削除に `try/catch` と `-ErrorAction Stop` がなく、失敗しても `"removed"` を出して終了コード `0` を返します。

### 既存ツールの欠落と出力設計の改善

- **OS から取得済みデータを破棄している箇所**:
    - `proc_list`: Linux で `/proc/<pid>/stat` を読んでいるのに `utime` / `stime` / `num_threads` / `vsize` を破棄 ([processes_linux.go](../../../internal/tools/processes_linux.go#L29-L37))。Windows でも `GetProcessTimes` の `kernel` / `user` を破棄 ([processes_windows.go](../../../internal/tools/processes_windows.go#L73-L76))。
    - `disk_list`: Linux の `syscall.Statfs` の inode 情報 (`st.Files`、`st.Ffree`) と `/proc/self/mounts` のマウント オプション (`ro` / `rw`) を破棄 ([admin_linux.go](../../../internal/tools/admin_linux.go#L460-L481))。また `used_percent` が `df` の計算式 (`used / (used + avail)`) とずれます。
- **`--max-output` バイト上限の適用不統一**: `fs_list` / `search_*` / `fs_manifest` / `reg_read` は `pager` でバイト上限を守る一方、`proc_list`・`svc_list`・`net_list_listeners`・`net_list_interfaces`・`disk_list`・`job_list` にはバイト上限がありません。
- **`search_grep` の調査現場での使いづらさ**:
    - 1 行 500 バイト固定切り詰め ([search.go](../../../internal/tools/search.go#L212)) で JSONL ログや長い設定行が欠けるため、引数で調整可能にすべきです。
    - `offset` ページング時に毎回先頭から全ファイル読み込み・文字コード変換・正規表現マッチをやり直し、直列走査で遅くなります。
    - マッチごとに `path` と近接行の `before` / `after` を重複出力しトークン消費が大きく、`invert_match` (`grep -v`) 非対応です。`os.Open` 失敗やバイナリ スキップも `files_scanned` に計上されます ([search.go](../../../internal/tools/search.go#L307))。
- **`fs_edit` の差分表示**: 複数編集 (`edits`) には対応済みですが、出力 `snippet` が変更後抜粋のみで unified diff を返しません (`dry_run` や削除編集の確認がしにくい)。
- **`log_query` のページングと効率**: 毎回の `-n 1` カーソル取得 fork、`next_cursor` 不在、構造化フィールド (`_COMM`、`_BOOT_ID`、`CONTAINER_NAME` 等) 欠落、`(?i)` 固定。
- **`net_list_listeners` / `net_request_http`**:
    - `net_list_listeners` の Linux 実装が `filepath.Glob("/proc/[0-9]*/fd/*")` で高 FD 環境で重く、同一ソケット共有 (nginx worker 等) で 1 PID しか返しません ([listen_linux.go](../../../internal/tools/listen_linux.go#L80-L103))。
    - `net_request_http` で `response_body_encoding: "auto"` のときテキスト応答も `base64Budget` (48 KiB) に制限されます ([net_http.go](../../../internal/tools/net_http.go#L409-L413))。また `Set-Cookie` 等の複数ヘッダー値が `, ` 結合されます。

### MCP プロトコル活用のギャップ

- **Bridge ツールの `Annotations` 欠落**: [forward.go](../../../internal/bridge/forward.go#L40-L46) の `forward_open` / `forward_close` で `Annotations` が `nil`、`proxy_*` / `dns_status` / `forward_status` で `OpenWorldHint` が未設定です。
- **Progress 通知の未対応箇所**: 長時間化しうる `search_grep`・`search_find`・`fs_manifest`・`fs_copy`・`log_query`・`job_read` (待機中) で `notifications/progress` が未実装です。
- **未使用 MCP 機能の活用余地**: `Prompts` (障害調査プレイブック・定型トリアージ)、`Resource Templates` (`backscratcher://file/{path}` 等)、`Completions` (トピック・サービス名・ジョブ ID 補完)、`MCP Logging` ([bridge.go](../../../internal/bridge/bridge.go#L480-L490) に転送受信側があるのにサーバー側で `ss.Log` を呼んでいない)。

## 信頼性・パフォーマンス・アーキテクチャの課題

1. **接続のレジリエンス (再接続・キープ アライブ) の不在**
    - `bridge` / `session` とも SSH 切断時に即終了 (終了コード `4`) し、自動再接続や無通信時のアプリケーション層キープ アライブ (ハーフ オープン検知) がありません ([bridge.go](../../../internal/bridge/bridge.go#L537-L556)、[start.go](../../../internal/session/start.go#L162-L180))。切断と同時に `env_init`・`forward_open`・`proxy_rules_update`・稼働中ジョブがすべて失われます。
    - **推奨改善**: アイドル時キープ アライブ (チャネル ping) の導入と、任意オプションでの自動再接続およびセッション設定の再適用を検討します。

2. **`transfer_push` / `transfer_pull` のボトルネックと破損リスク**
    - 1 ファイル内が完全な Stop-and-Wait (1 MiB ごとに RTT 待機) で、単一大容量ファイル転送が RTT 律速です ([transfer.go](../../../internal/bridge/transfer.go#L696-L721))。チャンクごとに `OpenFile` →`WriteAt` →`Close` →`Chtimes`・監査用 SHA-256 (`--no-log` 時も計算)・`remarshal` による二重 JSON 変換が発生します。
    - `--permit-proxy` 併用時の全チャンク `redactOutput` 走査: [server.go](../../../internal/server/server.go#L44) で `pol.AddSecret` されるため `Redacting()` が `true` になり、`transfer_pull` の全 1.33 MiB Base64 チャンクに `reflect` + 伏せ字走査が走ります (CPU・メモリ負荷に加え、`--redact` パターンが Base64 に偶発一致するとファイル破損・検証失敗を招く)。
    - `fs_manifest` が `exclude` をターゲットに伝えず全量ハッシュ計算: [transfer.go](../../../internal/bridge/transfer.go#L1113) が `exclude_dirs: []` で呼び出すため、`exclude: ["node_modules", ".git"]` を指定してもターゲット側で全ファイルの SHA-256 を計算し、大規模ツリーでは 64 MiB メッセージ上限超過や大幅遅延を引き起こします。

3. **リソース保護・ゴルーチン負荷**
    - `exec_run` / `job_start` に同時実行数・アクティブ ジョブ数の上限がありません ([jobs.go](../../../internal/jobs/jobs.go#L107-L182))。
    - [jobs.go](../../../internal/jobs/jobs.go#L372-L394) で `Job.Write` が 10 秒タイムアウトした際、バックグラウンド ゴルーチンが `stdinMu` を握り続け、後続の `job_write` や `CloseStdin` を詰まらせる懸念があります。
    - [exec.go](../../../internal/tools/exec.go#L428-L479) の `job_read` (`wait_sec` + `until`) が 50ms ごとにリング バッファー全体 (最大 512 KiB) をコピー・UTF-8 検証・ANSI 除去・正規表現マッチしており高負荷です。

4. **`remote-dns` / `clientproxy` の実運用リスク**
    - Windows `--remote-dns-configure` の異常終了時残留: [osconfig_windows.go](../../../internal/remotedns/osconfig_windows.go#L142-L287) がホスト全体へ揮発性 NRPT ルール (`.` → `127.0.0.1:53`) を設定するため、`TerminateProcess` 等で異常終了すると再起動または次回起動までホスト全体の DNS 解決が不能になります。
    - Linux `LD_PRELOAD` の適用限界: glibc 動的リンク専用で、musl (Alpine)・静的リンク・pure-Go リゾルバー (`GODEBUG=netdns=go`)・Node.js `dns.resolve*`・setuid バイナリを素通りします。
    - `clientproxy` の制限: 平文 HTTP は `DisableKeepAlives: true` で 1 リクエスト 1 ストリーム消費 ([gateway.go](../../../internal/clientproxy/gateway.go#L227))、アイドル タイムアウト 5 分固定 (長時間 SSE / LLM 応答が切れる)、`MaxStreams = 64` を DNS・Proxy・Forward で奪い合います。

## 運用性・導入体験・スキル・ドキュメント・保守性の課題

1. **設定ファイル・プロファイル管理の不在とコマンド ライン肥大化**
    - 複数接続先や多オプション (`--proxy-allow-host`、`--forward-local-allow-host`、`--allow-path`、`--remote-dns-library` 等) を名前付きプロファイルで管理する仕組みがなく、エージェント登録コマンドが長大・難読化しがちです。
    - `backscratcher-connect` の登録コマンド生成時に `--args-b64` 自動変換ビルダーがありません。
    - `session start` だけ `$BACKSCRATCHER_SESSION` を無視し常に `"default"` を使う非対称性 ([cmd.go](../../../internal/session/cmd.go#L29))、ソケット パス 103 バイト制限 ([session.go](../../../internal/session/session.go#L42))、`--detach` と `--confirm` の非両立も運用摩擦になっています。

2. **初回デプロイ・更新の摩擦**
    - Linux 既定配置先 `/tmp/backscratcher-<uid>/` は `systemd-tmpfiles` や再起動で消失し、他ユーザーによる先取りリスクもあるにもかかわらず、`deploy.sh` に永続パス優先オプション (`--persistent` 等) がありません。Windows ではユーザー名に空白が含まれると `%TEMP%`・`%LOCALAPPDATA%` ともに `safe_path` で拒否され初回デプロイが即失敗します ([target.sh](../../../.agents/skills/backscratcher-connect/scripts/target.sh#L41-L73))。
    - Linux 初回導入に最大 11 回の独立 SSH 接続が発生し、多段 SSH や `MaxStartups` 制限環境で遅く不安定になりやすいです。
    - バイナリ更新が両端とも半手動であり、単一バイナリにクライアント・サーバー全機能 (および仮想端末 `charm.land/cvt` と 14 以上の間接依存) を同梱するため 13〜15 MiB とやや大きめです。

3. **CLI モード (`call` / `tools`) の操作性**
    - 文字列配列引数に JSON リテラル `argv='["ls","-l"]'` を渡すと 1 要素の文字列として解釈される落とし穴 ([args.go](../../../internal/cli/args.go#L127-L134))。
    - `--pretty` / `--raw` 等の出力整形オプションがなく、呼び出しごとに毎回 `tools/list` 全スキーマを取得・再解決しており ([cli.go](../../../internal/cli/cli.go#L108-L116))、シェル補完も未実装です。

4. **スキル・ドキュメントの乖離と保守負荷**
    - [backscratcher-code-server/SKILL.md](../../../.agents/skills/backscratcher-code-server/SKILL.md) (76 行目) は全通信が `curl`・3 回リトライ・`ALL_PROXY` 対応と記載していますが、[resolve_extensions.py](../../../.agents/skills/backscratcher-code-server/scripts/lib/resolve_extensions.py#L68-L70) は `urllib.request.urlopen` を使用しておりリトライなし・`ALL_PROXY` 非対応です (PowerShell 版 [download.ps1](../../../.agents/skills/backscratcher-code-server/scripts/windows/download.ps1#L82-L95) との二重実装で挙動が乖離)。
    - [backscratcher-vscode-remote-ssh/SKILL.md](../../../.agents/skills/backscratcher-vscode-remote-ssh/SKILL.md) (113・126 行目) に PR #276 (`261213-backlog-iteration12`) の知見 (更新ホストへ届く構成では固定が外れ得る点・取得後に許可先から外す手順) が未反映です。
    - [backscratcher-connect/SKILL.md](../../../.agents/skills/backscratcher-connect/SKILL.md) (274 行目) に `kubectl is unverified` の旧記述が残存しています (CI 検証済み)。
    - [docs/ja/reference.md](../../ja/reference.md) (296 行目) および [docs/en/reference.md](../../en/reference.md) の SDK 版が `v1.8.0` のままです ([go.mod](../../../go.mod#L11) は `v1.9.0`)。
    - [fetch.sh](../../../.agents/skills/backscratcher-vscode-remote-ssh/scripts/client/fetch.sh#L45-L47) の `sed` による JSON 抽出、Linux 版 [status.sh](../../../.agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/status.sh#L1-L20) の `set -eu` 欠落があります。

5. **テスト・CI・コード構造**
    - `internal/cmdline`、`internal/config`、`internal/procfs` に単体テストが存在せず、`internal/term` の Windows 実装も未テストです。CI にカバレッジ計測・Python 静的検査がなく、`govulncheck@latest` や `PSScriptAnalyzer` のバージョンが未固定です ([ci.yml](../../../.github/workflows/ci.yml#L56))。
    - [transfer.go](../../../internal/bridge/transfer.go) (1,173 行)、[files.go](../../../internal/tools/files.go) (922 行)、[search.go](../../../internal/tools/search.go) (844 行) など責務が集中したファイルの分割余地があります。

## 推奨改善ロードマップ (優先度別)

Table: 推奨改善ロードマップ

| 優先度 | 対象 | 具体的なアクション |
| --- | --- | --- |
| P0 (最優先: セキュリティと明確なバグ) | ポリシー・認証・バグ | 1) `CheckWriteEntry` / `fs_remove` 末尾 `/` 不整合修正 2) `--allow-command` 時の `in.Env` (`PATH` / `LD_PRELOAD` 等) 上書き防止 3) `fromBridge` による `fs_read(base64)` `--redact` バイパス修正 + `err.Error()` への `RedactString` 適用 4) `HostRules.DenyControl` の IPv6 ゾーン ID 対応 (`netip.ParseAddr` + fail-closed) および `MatchUnix` のリンク解決 5) `routeproxy` `--password-file` を `OpenPrivate` へ変更 6) `log_query` の `timeout_sec` 固定バグ・`cmdline` の `--` バグ・`uninstall.sh` Windows 削除エラー修正・`forward_open` / `close` の `Annotations` 付与 |
| P1 (高: 調査ツールとしての実力と運用安全性の底上げ) | 調査機能・監査・性能 | 1) 既存ツールへの即効拡張: `sys_get_info` (メモリ/loadavg/uptime/OS distro/時刻)、`proc_list` (CPU 時間・スレッド数・ソート)、`disk_list` (inode・ro/rw)、`fs_read` (行単位末尾読み `tail_lines`)、`fs_edit` (unified diff 出力) 2) `--read-only` で使える新規調査ツール: 平文・`.gz` ログ検索/tail、アクティブ接続一覧 (`ss` 相当) およびルーティング、`fs_diff` 3) 監査ログ強化 (`session_id` / `pid` / `exit_code`、`RegWrite` / `NetCheck` / クエリ / 追加ヘッダーのマスク、`--redact` 連動、サイズ上限・Windows ACL、クライアント側監査ログ) 4) 転送性能改善 (`fs_manifest` への `exclude` 伝達、`transfer_pull` への誤った `redactOutput` 除外、パイプライン転送化) 5) 全一覧ツールへの `--max-output` 統一・`search_grep` の行長指定と並列化・`job_read` ポーリングのイベント駆動化 6) SSRF 保護 (プライベート/IMDS IP 拒否オプション、`forward` ターゲット側 CIDR 検査連携) |
| P2 (中: 運用体験・レジリエンス・エコシステム成熟) | DX・信頼性・保守 | 1) 名前付きターゲット・プロファイル設定ファイル導入と登録コマンド ビルダー 2) 接続キープ アライブ (チャネル ping) と任意自動再接続、`session start` の `$BACKSCRATCHER_SESSION` 統一 3) 高度な調査ツール (アーカイブ閲覧、構造化データ JSON/YAML/SQLite 抽出、プロセス FD 詳細、読み取りバッチ、MCP Prompts による障害調査プレイブック) 4) `deploy.sh` の永続パス優先オプション・SSH 往復削減・空白含む Windows パス対応 5) スキル・ドキュメントの乖離修正 (`resolve_extensions.py` の curl/リトライ統一、`SKILL.md` / `reference.md` 更新)、`sshpass` OS キーリング対応、未テスト パッケージの単体テスト追加と肥大ファイル分割 |
