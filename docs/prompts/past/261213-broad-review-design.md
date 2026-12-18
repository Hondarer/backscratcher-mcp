<!--
生成元: agree-before-implement スキル
文書種別: 最終仕様 (design)
最終更新日時: 2026-12-13 22:52:26 JST
最終更新エージェント: agy / セッション ID: eb5ba952-090c-469b-a339-0174750f8c8b
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-overview.md`、`261213-broad-review-discussion.md`、`261213-broad-review-lightadr.md` (削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261213 広範レビューと改善 最終仕様

ファイル名: `261213-broad-review-design.md`

## 概要と実施構成

本仕様は、`backscratcher-mcp` のセキュリティ・ポリシー強制・監査ログ・ファイル転送アーキテクチャ・調査ツール機能・既知バグ・スキルおよびドキュメント整合性を改善するための確定仕様です。

> [!IMPORTANT]
> 本改修は以下の不変要件を維持します。
> - **単一 SSH stdio による疑似双方向通信の維持**: SFTP や `sshd` ポート転送に依存せず、SSH やコンテナー `exec -i` のアクティブな標準入出力ストリーム 1 本のみで全機能を完結させます。
> - **閉鎖環境・固定 IP・静的経路ユース ケースの維持**: 「既定は無制限・明示指定のみ制限」の設計原則を維持し、プライベート IP・ループバック (`127.0.0.1`)・固定 IP・静的経路を用いる既存構成を既定動作で阻害しません。
> - **単一静的バイナリ (`CGO_ENABLED=0`) と外部依存ゼロの維持**: 新規の圧縮・アーカイブ・OS 診断機能は Go 標準ライブラリおよび既存依存のみで実装し、`go.mod` に新規外部パッケージを追加しません。

実装はレビュー容易性と CI 検証の確実性のため、以下の **3 段階の Pull Request** に分割して順次実施・マージします。

Table: 3 段階の実施構成

| 段階 | 主な内容 | 主な対象パッケージ・領域 |
| --- | --- | --- |
| 段階 1 | セキュリティ・ポリシー基礎修正、既知バグ 6 件、スキル・文書乖離 5 件、基礎単体テスト追加 | `internal/policy`, `internal/proc`, `internal/tools`, `internal/routeproxy`, `internal/askpass`, `internal/cmdline`, `internal/config`, `internal/procfs`, `internal/bridge`, `.agents/skills/`, `docs/` |
| 段階 2 | ターゲット側監査ログ強化、チャネル専用ファイル転送 (`KindTransfer`) への破壊的移行、`fromBridge` 全廃、明示 SSRF 保護・`forward` ターゲット側 CIDR 連携・`remotedns` ホスト制限 | `internal/audit`, `internal/channel`, `internal/bridge`, `internal/tools`, `internal/server`, `internal/wire`, `internal/policy`, `internal/forward`, `internal/clientproxy`, `internal/remotedns`, `cmd/backscratcher`, `docs/` |
| 段階 3 | 既存調査ツール 7 拡張と `--max-output` 統一、新規読み取り専用調査ツール 7 種 (`fs_diff`, `log_read_file`, `archive_list`, `archive_read`, `net_list_connections`, `net_get_config`, `proc_inspect`)、日英ドキュメントおよびヘルプ完成 | `internal/tools`, `internal/tools/help/`, `internal/server`, `docs/ja/`, `docs/en/`, `README.md` |

> [!NOTE]
> 各段階の実装を主導するエージェントおよび利用するサブエージェントの構成は、本最終仕様の承認時に決定します。

### 対象外 (本仕様の範囲外)

以下は本仕様の対象外とします。

- `sshpass` の OS キーリング連携および親プロセス検証
- クライアント側 (`bridge` / `session`) の構造化監査ログ
- 接続キープ アライブ・任意自動再接続、名前付きプロファイル設定ファイル管理、リソース保護 (`--max-jobs` 等)、デプロイ改善、Windows NRPT 異常終了時残留対策、`clientproxy` アイドル タイムアウトおよび DNS 予約枠
- 構造化データ (JSON / YAML / SQLite) クエリ ツール、読み取りバッチ ツールおよび MCP `Prompts`、CLI / `session` の使い勝手改善
- `internal/channel` 自体の生バイナリ フレーミング化 (プロトコル v3)、CI カバレッジ計測・上流ツール版固定、肥大ファイルの純粋分割リファクタリング

---

## 段階 1: セキュリティ基礎修正・既知バグ・スキル文書乖離・単体テスト

### 1.1 CheckWriteEntry とエントリ操作系ハンドラーの末尾パス区切り一貫化

- **対象**: [policy.go](../../../internal/policy/policy.go)、[fsops.go](../../../internal/tools/fsops.go)、[net_http.go](../../../internal/tools/net_http.go)、[atomic.go](../../../internal/tools/atomic.go)
- **仕様**:
    - `Policy.CheckWriteEntry` および `EntryPathArgs` を実装する全ハンドラー (`fs_remove`, `fs_move`, `fs_copy` 宛先, `fs_symlink`, `net_request_http` の `save_to`) において、末尾パス区切り文字 (`/`, Windows では `\`) を含むパスに対するシンボリック リンク追従を防止します。
    - パスがルート自身でない限り、末尾パス区切りを取り除いた正規化パス (`filepath.Clean` / `absPath`) を検査と実 OS 呼び出し (`os.Lstat`, `os.Remove`, `removeTree`, `os.Rename`, `os.Symlink`, 一時ファイル作成先決定) の双方で一貫使用します。さらに、末尾にパス区切りが付いたパスがシンボリック リンクを指す場合は、`CheckWriteEntry` およびハンドラー入口で明示的に拒否 (エラー返却) します。
    - `fs_remove` の `protectedPath` 判定と `os.Lstat` / `removeTree` 呼び出しが常に同一の正規化パスを参照することを保証し、リンク経由での `--allow-path` 外や `/`・`$HOME` 配下の再帰削除を不可能にします。

### 1.2 --allow-command 適用時の in.Env・env_init・PATH 照合強化

- **対象**: [policy.go](../../../internal/policy/policy.go)、[proc.go](../../../internal/proc/proc.go)、[exec.go](../../../internal/tools/exec.go)、[env.go](../../../internal/tools/env.go)
- **仕様**:
    - `--allow-command` が有効な場合、`exec_run` および `job_start` の `env` 引数 (`in.Env`) に実行解決・動的ロード・言語ランタイム注入へ影響する危険環境変数が指定された場合はエラーで拒否します。
        - 対象変数 (大文字小文字は OS 規約に従い Windows は非区別、Unix は区別および大文字小文字の揺れも検査): `PATH`, `PATHEXT`, `LD_PRELOAD`, `LD_LIBRARY_PATH`, `LD_AUDIT`, `LD_DYNAMIC_WEAK`, `DYLD_INSERT_LIBRARIES`, `DYLD_LIBRARY_PATH`, `DYLD_FRAMEWORK_PATH`, `BASH_ENV`, `ENV`, `IFS`, `GIT_SSH_COMMAND`, `GIT_EXEC_PATH`, `NODE_OPTIONS`, `PYTHONPATH`, `PYTHONSTARTUP`, `PERL5OPT`, `RUBYOPT`, `COMSPEC`, `PSMODULEPATH`
    - 実行バイナリ解決 (`lookupPath`) 後の実体パスを、許可基準となる `PATH` からの解決結果と `os.SameFile` で照合し、不一致であれば起動を拒否します。
    - **セッション環境との信頼境界**:
        - 起動オプション `--init-command` (管理者指定) で確立したセッション環境の `PATH` は信頼済み基準 `PATH` として照合対象に含めます。
        - エージェントが実行する `env_init` ツールについては、`--allow-command` が有効な場合、上記の危険環境変数 (とくに `PATH` / `PATHEXT` / `LD_PRELOAD` 等) の変更をセッション環境へ取り込まずエラーで拒否します (または `--allow-command` との併用制約として明確に拒否理由を返却)。

### 1.3 エラー文と Base64 返却ツールの伏せ字 (--redact) 強化

- **対象**: [tools.go](../../../internal/tools/tools.go)、[net_http.go](../../../internal/tools/net_http.go)、[net_exchange.go](../../../internal/tools/net_exchange.go)、[registry_windows.go](../../../internal/tools/registry_windows.go)
- **仕様**:
    - `registerTool` ([tools.go](../../../internal/tools/tools.go)) のエラー返却経路で、`err != nil` かつ `d.Policy.Redacting()` の場合に `d.Policy.RedactString(err.Error())` を必ず適用します (既存の `d.Proxy.Mask` とも両方適用)。
    - `net_request_http` (`response_body_encoding: "base64"` および `"auto"` のバイナリ判定時)、`net_exchange` (`received_encoding: "base64"`)、`reg_read` (`REG_BINARY` の Base64 表現) において、Base64 符号化前の生バイト列に対して `d.Policy.RedactString` による事前スクリーニングを行い、伏せ字パターンに一致する場合は平文取得を促すエラーを返して拒否します (`fs_read` の `readBase64` と同じ方針)。
    - なお、`fs_read` の `fromBridge` 廃止は段階 2 のチャネル専用転送移行と一体で完全除去します。段階 1 の時点でも、直接接続時の `ClientInfo.Name` 偽装による迂回余地を残さないよう、段階 2 の移行完了をもって全経路の閉塞を完了します。

### 1.4 ネットワーク制御の P0 不具合修正 (IPv6 ゾーン ID・MatchUnix)

- **対象**: [hosts.go](../../../internal/policy/hosts.go)
- **仕様**:
    - `HostRules.DenyControl` および `addresses()` を `net.ParseIP` から `netip.ParseAddr` へ変更し、`addr.WithZone("").Unmap()` に対して CIDR 判定を行います。
    - `DenyControl` で `net.SplitHostPort` または `netip.ParseAddr` に失敗した場合は `return nil` (fail-open) ではなく拒否エラー (fail-closed) を返します。
    - `HostRules.MatchUnix` (`CheckUnixSocket`) において、検査対象ソケット パスを `filepath.Abs` および `resolveExisting` でシンボリック リンク解決した実パスに対してもパターン照合し、リンク先の許可外ソケットへの接続を遮断します。

### 1.5 認証情報管理・確認フローの P0 強化

- **対象**: [passwordfile.go](../../../internal/routeproxy/passwordfile.go)、[askpass_unix.go](../../../internal/askpass/askpass_unix.go)、[policy.go](../../../internal/tools/policy.go)
- **仕様**:
    - **`routeproxy` `--password-file`**: `ownerdir.OpenTrusted` を `ownerdir.OpenPrivate` へ変更し、他ユーザー読み取り可能なパスワード ファイル (`0644` や Windows の緩い ACL) を拒否します。拒否エラーには `chmod 600` 等の具体的な修正方法を含めます。
    - **`askpass` FIFO オンデマンド供給**: 事前 3 回分の一括書き込みを廃止し、専用ゴルーチンが `ctx` のキャンセルまたは最大 3 回の試行回数まで FIFO の読み手オープンに応じて **1 回ずつ** パスワードを供給し、コマンド終了時または `ctx` 完了時に即座に FIFO を閉じます。また改行文字 (`\r`, `\n`) を含む `exec_sudo` パスワードは起動前に拒否します。
    - **`--confirm` 厳格化**: `confirmState` にリクエスト固有のランダム ノンスと有効期限 (例: 10 分) を含めてサーバー側マップでワンタイム消費管理し、同一トークンのリプレイを禁止します。また `r.Content["approve"]` の検証を `!ok || !v` の fail-closed に修正します。

### 1.6 既知バグ・不整合 6 件の修正

1. **`log_query` の `timeout_sec` 反映**: [admin.go](../../../internal/tools/admin.go)、[admin_host.go](../../../internal/tools/admin_host.go)、[admin_windows.go](../../../internal/tools/admin_windows.go) — `logPager` / `runToolFor` へ `in.TimeoutSec` (クランプ済み残り時間) を渡し、`DefaultTimeout` (60s) 固定での早期打ち切りを解消します。
2. **`cmdline.parseInterleaved` の `--` 処理**: [cmdline.go](../../../internal/cmdline/cmdline.go) — `FlagSet.Parse` を呼ぶ前に `args` 内の `--` 位置を検出・分離し、`--` 以降の全引数をそのまま位置引数として返すよう修正します。
3. **`job_read` の `until` 引数検証**: [exec.go](../../../internal/tools/exec.go) — `until != ""` かつ `wait_sec == 0` の場合、黙って無視せず明示的なバリデーション エラー (`until requires wait_sec > 0`) を返します (同様に `idle_ms > 0` かつ `wait_sec == 0` の挙動も整理)。
4. **`fs_read` の `sha256` 二重読込レース解消**: [files.go](../../../internal/tools/files.go) — 先頭からの全量読み取り時は読み込みストリーム上で `io.TeeReader` により同時に SHA-256 を計算し、`hashOpenFile` による再読み込みを廃止します。
5. **`uninstall.sh` の Windows ディレクトリ削除エラー検出**: [uninstall.sh](../../../.agents/skills/backscratcher-connect/scripts/uninstall.sh) — PowerShell 側のディレクトリ削除に `try/catch` と `-ErrorAction Stop` を追加し、失敗時に適切なエラー出力と非 0 終了コードを返すよう修正します。
6. **Bridge ツールの `Annotations` 整備**: [forward.go](../../../internal/bridge/forward.go)、[proxy.go](../../../internal/bridge/proxy.go)、[dns.go](../../../internal/bridge/dns.go) — `forward_open` (`DestructiveHint: false`, `ReadOnlyHint: false`, `OpenWorldHint: true`)、`forward_close` (`DestructiveHint: true`, `ReadOnlyHint: false`, `OpenWorldHint: false`) に `Annotations` を設定し、`proxy_status` / `proxy_rules_update` / `dns_status` / `forward_status` にも `OpenWorldHint` を明示設定します。

### 1.7 スキル・ドキュメント乖離 5 件の修正および基礎単体テスト追加

- **スキル・ドキュメント乖離修正**:
    1. [resolve_extensions.py](../../../.agents/skills/backscratcher-code-server/scripts/lib/resolve_extensions.py): `urllib.request.urlopen` を `curl` サブプロセス呼び出し (`--retry 3`・`HTTPS_PROXY` / `HTTP_PROXY` / `ALL_PROXY` / `NO_PROXY` 対応) に統一し、[backscratcher-code-server/SKILL.md](../../../.agents/skills/backscratcher-code-server/SKILL.md) および PowerShell 版 [download.ps1](../../../.agents/skills/backscratcher-code-server/scripts/windows/download.ps1) と挙動を一致させます。
    2. [backscratcher-vscode-remote-ssh/SKILL.md](../../../.agents/skills/backscratcher-vscode-remote-ssh/SKILL.md): 更新ホストへ届く構成では 6 時間ごとの確認や `POST /upgrade` により版の固定が外れ得る点、および取得後に更新ホストを許可先から外す手順を反映します。
    3. [backscratcher-connect/SKILL.md](../../../.agents/skills/backscratcher-connect/SKILL.md): Docker Engine 実体および `kubectl` が CI 検証済みである旨へ更新します。
    4. [docs/ja/reference.md](../../ja/reference.md)・[docs/en/reference.md](../../en/reference.md): `modelcontextprotocol/go-sdk` の版を `v1.9.0` へ更新します。
    5. [fetch.sh](../../../.agents/skills/backscratcher-vscode-remote-ssh/scripts/client/fetch.sh) の JSON 抽出を堅牢化 (空白・改行・キー順に依存しない解析または `python3`/`node` 優先のフォールバック) し、[status.sh](../../../.agents/skills/backscratcher-vscode-remote-ssh/scripts/linux/status.sh) に `set -eu` を追加します。
- **基礎単体テスト追加**:
    - `internal/cmdline/cmdline_test.go`: サブコマンド振り分け、`parseInterleaved` (`--` 境界含む)、ヘルプ出力、終了コード規約の単体テスト。
    - `internal/config/config_test.go`: `Validate()`、`ClampTimeout()`、`StartupInitTimeout()`、`defaultLogFile()` の単体テスト。
    - `internal/procfs/procfs_test.go`: 主要パーサー関数の単体テスト。

---

## 段階 2: 監査ログ強化・チャネル専用転送への破壊的移行・ネットワーク制限強化

### 2.1 ターゲット側監査ログ強化 (internal/audit/)

- **対象**: [audit.go](../../../internal/audit/audit.go)、[server.go](../../../internal/server/server.go)、[tools.go](../../../internal/tools/tools.go)、[registry.go](../../../internal/tools/registry.go)、[net_check.go](../../../internal/tools/net_check.go)、[net_http.go](../../../internal/tools/net_http.go)、[main.go](../../../cmd/backscratcher/main.go)、[config.go](../../../internal/config/config.go)
- **仕様**:
    1. **相関情報の全レコード付与**: サーバー起動時にランダムな `session_id` (UUID または 16 バイト hex) を生成し、`tool_call` および全イベント レコードに `session_id` と `pid` を付与します。`server_start` には加えて `uid` / `user`、`ssh_connection` (`SSH_CONNECTION` 環境変数がある場合)、MCP `client_name` / `client_version` を記録します。確認要求と本実行も同一 `session_id` と呼び出し ID で追跡可能にします。
    2. **結果要約の記録**: ツール出力型に任意インターフェイス `audit.Summarizer` (`AuditSummary() map[string]any`) を導入し、`exec_run` / `exec_sudo` は `exit_code`・`timed_out`・`cancelled`、`net_request_http` は `status`、`fs_write` は `bytes_written`、`fs_edit` は `replacements` を `result` 属性として監査ログへ記録します。
    3. **マスク漏れ修正と `--redact` 連動**:
        - `RegWriteInput` ([registry.go](../../../internal/tools/registry.go)) に `AuditArgs()` を実装し `Data` を長さ・ハッシュ要約へ置換します。
        - `NetCheckInput` ([net_check.go](../../../internal/tools/net_check.go)) に `AuditArgs()` を実装し URL ターゲット内の userinfo をマスクします。
        - `NetRequestHTTPInput` ([net_http.go](../../../internal/tools/net_http.go)) で URL クエリ パラメーターの機密キー (`token`, `key`, `secret`, `pass`, `password`, `auth`, `sig`, `signature`, `credential`, `session`) の値をマスクし、`sensitiveHeader` に `password`, `passwd`, `session`, `credential`, `jwt`, `api-key` を追加します。
        - `audit.Logger` に `d.Policy.RedactString` を接続し、`args`・`error`・`Event` の文字列・スライス・構造体フィールド全体に `--redact` / `--redact-pattern` と `proxy.Mask` の双方を適用します。
    4. **サイズ上限ローテーション・エラー通知・ACL 保護**:
        - 起動オプション `--log-max-bytes` を追加します (既定 `50 MiB`、`0` でサイズ上限なし)。
        - 1 ファイルが上限に達した場合は同日内で連番ローテーション (`<base>-YYYY-MM-DD.1<ext>` 〜 `.5<ext>`、最大 5 世代保持、日次保持 5 日ルールも維持) を行います。
        - `dailyWriter.Write` の失敗時はツール実行自体を止めず、レート制限付き (例: 1 分に 1 回) で `stderr` へ警告ログを出力します。
        - ディレクトリ作成およびログ ファイル オープンに `ownerdir.Ensure` / `ownerdir.OpenPrivate` 相当の所有者・権限保護を適用し、Windows でも本人専用 ACL を保証します。

### 2.2 チャネル専用ファイル転送 (KindTransfer) への破壊的移行と fromBridge 全廃

> [!WARNING]
> 本変更は `backscratcher bridge` と接続先 `backscratcher --mcp` 間のファイル転送プロトコルに対する **破壊的変更** です。旧版ターゲットと新版 `bridge` (またはその逆) の組み合わせでは `file_transfer` 機能のネゴシエーションが成立せず、転送ツール (`transfer_push`, `transfer_pull`) は無効化され、両端のバイナリ更新を案内します。

- **対象**: [protocol.go](../../../internal/channel/protocol.go)、[channel.go](../../../internal/channel/channel.go)、[bridge.go](../../../internal/bridge/bridge.go)、[transfer.go](../../../internal/bridge/transfer.go)、[files.go](../../../internal/tools/files.go)、[search.go](../../../internal/tools/search.go)、[server.go](../../../internal/server/server.go)、[wire.go](../../../internal/wire/wire.go)、新設 `internal/transfer/` (ターゲット・ブリッジ共有のストリーム転送プロトコル)
- **仕様**:
    1. **`internal/channel` の常時有効化**:
        - `backscratcher bridge` が `--no-transfer` 以外の通常起動を行う場合、プロキシ・ポート転送・`remote-dns` の有無に関わらず `internal/channel` をターゲットと常時ネゴシエートします。
        - `channel` の機能一覧に `FileTransfer = "file_transfer"`、ストリーム種別に `KindTransfer = "transfer"` を追加します (`bridge` なしの直接 SSH MCP 接続では従来どおり純粋な MCP JSON-RPC のみで動作)。
    2. **専用ストリーム (`KindTransfer`) 上の転送プロトコル**:
        - 単一 SSH stdio の疑似双方向通信上で、`KindTransfer` ストリームを開いて以下の操作を直接実行します (MCP の `fs_read` / `fs_write` / `fs_manifest` を一切経由しない)。
            - `manifest`: `path`, `exclude` (glob パターン配列), `exclude_dirs`, `follow_symlinks` を受け取り、**ターゲット側で `exclude` に一致するディレクトリ・ファイルを走査・ハッシュ計算前に除外** して結果をストリーミング返却します (64 MiB 単一 JSON 上限に縛られない)。
            - `pull`: 対象ファイルのパス・開始 `offset` (レジューム用)・先頭検証ハッシュを受け取り、ターゲット側でファイルを 1 回だけ `os.Open` して連続バイナリ ストリーミング送信 (完了時に全体 SHA-256・モード・更新時刻を通知)。
            - `push`: 宛先パス・`offset`・期待サイズ・モード・`mod_time`・`atomic` 情報を受け取り、空き容量事前確認のうえ一時ファイル (`.backscratcher-part`) へ 1 回の `OpenFile` で連続書き込み・逐次 SHA-256 計算・検証・リネーム差し替えを実施 (中断時は `.backscratcher-part` を残し次回再開)。
            - `mkdir` / `symlink` / `remove` / `stat` (転送同期に必要な最小限の補助操作、または既存と同等のポリシー検証付きストリーム操作)。
        - すべてのターゲット側転送操作に既存のポリシー (`--allow-path`, `--allow-read-path`, `--read-only`, `--transfer-allow-path` 相当) および監査ログ記録 (`transfer_pull` / `transfer_push` / `transfer_manifest` イベント、パス・サイズ・SHA-256・所要時間・成否を記録) を厳密に適用します。
        - `transfer_pull` / `transfer_push` のデータ ストリームには `redactOutput` を一切適用せず、`--permit-proxy` 併用時の CPU 負荷とデータ破損リスクを完全に排除します。
    3. **`fromBridge` 特例の完全廃止**:
        - [files.go](../../../internal/tools/files.go) の `fromBridge(req)` および [search.go](../../../internal/tools/search.go) の `bridge` 特例上限緩和を削除します。
        - 通常の MCP ツール `fs_read` (特に `content_encoding: "base64"`) と `fs_manifest` は、接続経路 (直接接続・`bridge`・`session`) に関わらず、常に `screen = true` (`--redact` 事前スクリーニング)・`MaxOutputBytes` 上限・`redactOutput` を強制適用します。

### 2.3 明示 SSRF 保護・forward ターゲット側 CIDR 連携・remotedns ホスト制限

- **対象**: [hosts.go](../../../internal/policy/hosts.go)、[policy.go](../../../internal/policy/policy.go)、[config.go](../../../internal/config/config.go)、[main.go](../../../cmd/backscratcher/main.go)、[bridge.go](../../../internal/bridge/bridge.go)、[forward/bridge.go](../../../internal/forward/bridge.go)、[forward/target.go](../../../internal/forward/target.go)、[clientproxy/gateway.go](../../../internal/clientproxy/gateway.go)、[remotedns/resolver.go](../../../internal/remotedns/resolver.go)、[net_http.go](../../../internal/tools/net_http.go)
- **仕様**:
    1. **明示 SSRF 保護フラグ (既定 `false` = 無制限を維持)**:
        - ターゲット側: `--deny-private` (`net_request_http`, `net_exchange`, `net_check`, ローカル転送の発信先等、`Policy.DialContext` を通る全接続に適用)。
        - bridge 側: `--proxy-deny-private` (`clientproxy` 発信先へ適用)、`--forward-local-deny-private` (ローカル転送 / SOCKS5 の宛先へ適用)。
        - 拒否対象 CIDR セット: `127.0.0.0/8`, `::1/128`, `169.254.0.0/16`, `fe80::/10`, `10.0.0.0/8`, `172.16.0.0/12`, `192.168.0.0/16`, `fc00::/7`, `0.0.0.0/8`, `::/128` (IPv4-mapped IPv6 は Unmap して判定)。ホスト名許可ルール (`--allow-host *.example.com` 等) に一致する場合でも、ダイヤル直前の解決済み IP アドレスで必ず拒否します。
    2. **`forward` ローカル転送のターゲット側 CIDR 連携**:
        - bridge 側で設定された `--forward-local-deny-host` の CIDR 規則および `--forward-local-deny-private` を、チャネル初期化または `open` フレーム経由でターゲット側へ伝達し、ターゲット側の実ダイヤル (`net.Dialer.Control`) 時にも必ず強制します。これにより bridge とターゲットの DNS ビュー差分や DNS Rebinding による迂回を防止します。
    3. **`remotedns` のホスト許可・拒否リスト**:
        - bridge 側に `--remote-dns-allow-host` および `--remote-dns-deny-host` (既存の `policy.ParseHostRules` で解析、ホスト名 glob / CIDR) を追加します。
        - 問い合わせホスト名に対する事前検査に加え、解決結果 IP に対する CIDR 検査を行い、不許可時は `EAI_NONAME` / `NXDOMAIN` (または `CodeNotAllowed`) として拒否し、`dns_status` イベント履歴へ記録します。

---

## 段階 3: 既存調査ツール拡張・上限統一・新規調査ツール 7 種

### 3.1 既存調査ツール 7 拡張と --max-output 上限統一

すべての既存ツール変更は、既存フィールド名・既定挙動を維持する **後方互換な拡張** とします。

1. **`sys_get_info` の基礎メトリクス・OS 詳細追加** ([system.go](../../../internal/tools/system.go) ほか OS 別ファイル):
    - 追加フィールド (任意/取得可能な項目のみ出力): `os_distro` (`/etc/os-release` の `PRETTY_NAME` または Windows 製品名・ビルド番号)、`kernel` (`uname -sr` 相当)、`uptime_sec`、`now` (RFC3339 現在時刻)、`timezone`、`load_avg` (`[3]float64`, Linux)、`memory` (`total_bytes`, `available_bytes`, `used_bytes`, `swap_total_bytes`, `swap_free_bytes`)、`cgroup_memory_limit_bytes` (Linux コンテナー制限時)。
2. **`proc_list` の CPU 時間・スレッド数・ソート・フィルタ追加** ([system.go](../../../internal/tools/system.go)、[processes_linux.go](../../../internal/tools/processes_linux.go)、[processes_windows.go](../../../internal/tools/processes_windows.go)):
    - 出力項目追加: `cpu_time_ms` (Linux `/proc/<pid>/stat` の `utime+stime`、Windows `GetProcessTimes` の `user+kernel`)、`threads` (`num_threads` / `cntThreads`)、`vsz_bytes`、`state` (Linux)。
    - 入力引数追加: `sort` (`pid` [既定] / `memory` / `cpu` / `start_time`)、`user`、`state`、`offset`。
3. **`disk_list` の inode・マウント オプション・`df` 準拠率** ([admin.go](../../../internal/tools/admin.go)、[admin_linux.go](../../../internal/tools/admin_linux.go)、[admin_windows.go](../../../internal/tools/admin_windows.go)):
    - 出力項目追加: `inodes_total`, `inodes_free`, `inodes_used_percent` (Linux `Statfs`)、`read_only` (Linux マウント オプション `ro` 判定)。
    - `used_percent` の計算式を `df` 準拠 (`used / (used + available) * 100`、分母 0 時は 0) に揃え、既存 `total_bytes`/`free_bytes`/`used_bytes` の意味は維持します。
4. **`fs_read` の行単位末尾読み (`tail_lines`) 追加** ([files.go](../../../internal/tools/files.go)):
    - 入力引数 `tail_lines` (正の整数、テキスト モード専用、`line_start` / `offset` と排他) を追加します。ファイル末尾から後ろ向きにチャンク走査して最後の `tail_lines` 行を効率よく返し、`line_numbers` にも対応します (サイズ 0 報告の `/proc` ファイルでは先頭から全量読み取って末尾 `tail_lines` 行を返す)。
5. **`fs_edit` の unified diff 出力追加** ([edit.go](../../../internal/tools/edit.go)):
    - 出力に `diff` フィールド (編集前後の unified diff、`--max-output` 内に収まるよう制限) を追加し、`dry_run` や削除編集時にも変更前後を一目で検証可能にします。既存の `snippet` フィールドも後方互換のため維持します。
6. **全一覧ツールの `--max-output` バイト上限・ページング統一** ([pager.go](../../../internal/tools/pager.go) および各一覧ツール):
    - これまでバイト上限が未適用だった `proc_list`、`svc_list`、`net_list_listeners`、`net_list_interfaces`、`disk_list`、`job_list` に `pager` (`--max-output` バイト上限、`offset` / `next_offset` / `truncated`) を統一適用します。
7. **`search_grep` の行長指定・並列化・トークン効率改善** ([search.go](../../../internal/tools/search.go)):
    - 入力引数追加: `max_line_bytes` (既定 500、上限は `MaxOutputBytes / 2`、JSONL や長い設定行に対応)、`invert_match` (`grep -v` 相当)。
    - 走査の並列化 (ワーカー プールでファイル読み込み・復号・正規表現マッチを並列実行しつつ出力順序はパス順で決定的に保持)。
    - `files_scanned` のカウントを「実際にテキストとして開いて検索対象にしたファイル」のみに正確化し、`os.Open` 失敗は `skipped` に計上します。
    - コンテキスト重複削減: 同一ファイル内の近接マッチで重複する `before`/`after` コンテキスト行を整理し、トークン消費を抑制します (既存出力フィールド構造との互換性を維持)。

### 3.2 新規読み取り専用調査ツール 7 種

すべての新規ツールは **`readOnly()` 注釈** (`--read-only` 下で公開) を持ち、`pager` による `--max-output` 制限、`PathArgs` (ファイル参照を伴う場合)、`textenc` による文字コード自動変換、および `notifications/progress` (長時間走査時) に対応します。

Table: 新規読み取り専用調査ツール一覧

| ツール名 | グループ | 概要・主な入力と出力 | OS 対応 |
| --- | --- | --- | --- |
| `fs_diff` | `files` | 2 ファイル (`path_a`, `path_b`) を文字コード自動判定で読み込み unified diff を生成 (`context_lines` 既定 3、`ignore_whitespace`、`max_bytes`)。`identical`, `diff`, `hunks`, `truncated` を返却 (`PathArgs` 読取検査適用)。 | 全 OS |
| `log_read_file` | `admin` | 平文ログ ファイルおよび `.gz` ローテーション ログ (単一パスまたは glob / 複数パス) を対象に、`tail_lines`・`grep` (正規表現)・`invert_match`・`case_sensitive`・`before`/`after`・`max_matches`・`offset`・`charset` で検索・閲覧 (Go 標準 `compress/gzip` 使用、`PathArgs` 読取検査適用)。 | 全 OS |
| `archive_list` | `files` | `.tar` / `.tar.gz` / `.tgz` / `.zip` アーカイブ内のエントリ一覧 (`path`, `glob`, `max_entries`, `offset`)。名前・サイズ・圧縮サイズ・種別・更新時刻・パーミッションを返却 (Go 標準 `archive/tar`, `archive/zip`, `compress/gzip` 使用、`PathArgs` 読取検査適用)。 | 全 OS |
| `archive_read` | `files` | アーカイブ内指定エントリ (`path`, `entry`) または単体 `.gz` ファイルのテキスト/行範囲読取 (`line_start`, `max_lines`, `tail_lines`, `line_numbers`, `charset`) および `grep` 検索。展開バイト数上限 (既定 32 MiB、`io.LimitReader`) により zip bomb を防止 (`PathArgs` 読取検査適用)。 | 全 OS |
| `net_list_connections` | `net` | アクティブ TCP/UDP 接続一覧と状態別件数サマリー (`summary`: `ESTABLISHED`, `TIME_WAIT`, `CLOSE_WAIT` 等)。入力: `proto` (`tcp`/`udp`/`all`), `state`, `port`, `pid`, `max_entries`, `offset`。Linux は `/proc/net/{tcp,tcp6,udp,udp6}` + プロセス紐付け、Windows は `netstat -ano` + プロセス名紐付け。 | Linux / Windows (他 OS は非対応エラー) |
| `net_get_config` | `net` | ルーティング テーブル (`routes`: 宛先・ゲートウェイ・マスク・I/F・メトリック) と DNS リゾルバー設定 (`dns_servers`, `search_domains`, `hosts_entries`) を取得。Linux は `/proc/net/route`, `/proc/net/ipv6_route`, `/etc/resolv.conf`, `/etc/hosts`、Windows は `route print` / IP 設定・`hosts` を解析 (`--max-output` 制限適用)。 | Linux / Windows (他 OS は非対応エラー) |
| `proc_inspect` | `admin` | 指定 `pid` の詳細情報を取得。出力: `pid`, `ppid`, `name`, `user`, `state`, `exe`, `cwd`, `command_line`, `threads`, `cpu_time_ms`, `rss_bytes`, `vsz_bytes`, `swap_bytes`, `cgroup`, `open_fds` (FD 番号・種別・リンク先パス/ソケット inode、`max_fds` / `offset` ページング)、`unsupported_fields`。Linux は `/proc/<pid>` で全項目対応、Windows は実行パス・コマンド ライン・CPU/メモリ・スレッド・親子関係を返却し `open_fds` / `cwd` / `cgroup` は `unsupported_fields` に明示。 | Linux / Windows (他 OS は非対応エラー) |

---

## 永続的知見の反映計画

変更の各段階に合わせて、以下の正本ドキュメント (日本語版 `docs/ja/` を先に更新し、同一 PR で英語版 `docs/en/` へ反映) および補助文書を更新します。

Table: 永続的知見の反映計画

| 反映先 | 反映する永続的知見・仕様 | 実施段階 |
| --- | --- | --- |
| `docs/ja/operations.md`・`docs/en/operations.md` | `--allow-command` 下での `in.Env` / `env_init` 制限と `--init-command` の信頼境界、`--deny-private` 系オプションによる SSRF 保護、監査ログの `session_id` / `exit_code` / ローテーション (`--log-max-bytes`)、`routeproxy` パスワード ファイルの `0600` 必須要件 | 段階 1・2 |
| `docs/ja/reference.md`・`docs/en/reference.md` | 新規起動オプション (`--deny-private`, `--log-max-bytes`)、監査ログ JSON 形式、SDK 版 `v1.9.0`、新規ツール 7 種のグループ表、制限事項の更新 | 段階 1・2・3 |
| `docs/ja/client.md`・`docs/en/client.md` | bridge 新規オプション (`--proxy-deny-private`, `--forward-local-deny-private`, `--remote-dns-allow-host`, `--remote-dns-deny-host`)、チャネル常時有効化と `KindTransfer` 転送のバージョン一致要件 (破壊的変更の明記) | 段階 2 |
| `docs/ja/tools.md`・`docs/en/tools.md` | 既存ツール 7 種の拡張仕様 (`sys_get_info`, `proc_list`, `disk_list`, `fs_read`, `fs_edit`, `search_grep`, 一覧ツールのページング統一)、新規ツール 7 種の入出力仕様とツール一覧 (正本) | 段階 3 |
| `docs/ja/port-forward.md`・`docs/ja/client-proxy.md`・`docs/ja/remote-dns.md` (および各 `docs/en/`) | `forward` ターゲット側 CIDR 連携、`--*-deny-private`、`--remote-dns-allow-host` / `--remote-dns-deny-host` の仕様と検証済みの範囲 | 段階 2 |
| `README.md`・`internal/tools/help/*.md` | 提供ツール表の更新、`help_get` 各トピック (`overview`, `files`, `search`, `network`, `admin`, `policy`, `limits`, `transfer`) の更新 (`TestHelpLimitFieldsAreSchemaFields` 適合) | 段階 2・3 |
| `.agents/skills/*/SKILL.md` | `backscratcher-code-server`・`backscratcher-vscode-remote-ssh`・`backscratcher-connect` の記述整合 | 段階 1 |
| Go コード コメント (英語) | セキュリティ不変条件 (末尾 `/` 拒否、`in.Env` 危険変数表、`KindTransfer` プロトコル、`DenyControl` の `netip.Addr` 正規化) の設計意図を簡潔に記述 | 段階 1・2・3 |

---

## テスト・検証計画と受入条件

### テスト計画

1. **段階 1 テスト**:
    - `internal/policy` / `internal/server`: シンボリック リンク末尾 `/` 付き `fs_remove` / `save_to` 拒否テスト、`--allow-command` 時の `in.Env` (`PATH` / `LD_PRELOAD` 等) および `env_init` 拒否・`--init-command` 許容テスト、エラー文と `net_request_http` / `net_exchange` / `reg_read` Base64 の `--redact` テスト、`DenyControl` の IPv6 ゾーン ID (`fe80::1%eth0`) 拒否・`MatchUnix` リンク解決テスト、`--confirm` リプレイ拒否・`approve` 欠落拒否テスト、`routeproxy` の他ユーザー読取可ファイル拒否テスト、`askpass` オンデマンド供給・改行拒否テスト。
    - 既知バグ 6 件の回帰テスト (`log_query` 長タイムアウト、`cmdline` `--` 後続引数、`job_read` `until` バリデーション、`fs_read` 単一パス `sha256`、`uninstall.sh` Windows 失敗検出、`bridge` ツール `Annotations`)。
    - 新設単体テスト: `internal/cmdline`、`internal/config`、`internal/procfs`。
    - スキル テスト: `resolve_extensions.py` の `curl` 経由・リトライ動作テスト、`fetch.sh` JSON 解析テスト。
2. **段階 2 テスト**:
    - `internal/audit`: `session_id` / `pid` / `result` 要約、`RegWrite` / `NetCheck` / クエリ / ヘッダーのマスク、`--redact` 連動、`--log-max-bytes` 同日連番ローテーション、書込失敗時警告継続、Windows ACL 検査。
    - `internal/channel` / `internal/bridge` / `internal/server`: `KindTransfer` 連続ストリーミング push / pull、レジューム、`exclude` によるターゲット側事前除外、`--permit-proxy` 併用時のバイナリ非破損、`fromBridge` 廃止後の `bridge` 経由エージェント `fs_read(base64)` に対する `--redact` およびサイズ上限強制、旧版ネゴシエーション不一致時のエラー案内。
    - ネットワーク制限: `--deny-private` / `--proxy-deny-private` / `--forward-local-deny-private` の解決済み IP 拒否、`forward` のターゲット側 CIDR 強制、`--remote-dns-allow-host` / `--remote-dns-deny-host` テスト。
3. **段階 3 テスト**:
    - 既存ツール拡張の結合テスト (`sys_get_info`, `proc_list` ソート・CPU 時間、`disk_list` inode・`df` 率、`fs_read` `tail_lines`、`fs_edit` `diff`、一覧ツールの `--max-output` ページング、`search_grep` `max_line_bytes`・`invert_match`・並列決定性)。
    - 新規 7 ツール (`fs_diff`, `log_read_file`, `archive_list`, `archive_read` [zip bomb 防御含む], `net_list_connections`, `net_get_config`, `proc_inspect`) の正常系・異常系・`--read-only`・`--allow-read-path`・`--max-output` 結合テスト。
    - 文書同期テスト: `go test ./cmd/backscratcher` (`docsync_test.go`)、`go test ./internal/doclinks`、`go test ./internal/tools -run TestHelp`。

### 受入条件

1. 段階 1〜3 のすべての実装項目に対し、対応する単体テストおよび結合テストが追加されすべて通過すること。
2. 各段階でローカルの `make check` (`vet`、`test`、`test-race`、`gofmt`、`check-encoding`、`check-modes`、`shellcheck`、`govulncheck`、`node --test`)、`go test ./internal/doclinks`、`go test ./cmd/backscratcher` が通過すること。
3. 各段階の PR で GitHub Actions CI の全ジョブ (Linux amd64/arm64、Windows、macOS Intel/arm64、`sudo`、`skills`、`skills-windows`、`ssh-windows`、`dns-lib`、`build`) が通過すること。
4. 日本語版 (`docs/ja/`)・英語版 (`docs/en/`)・`README.md`・`internal/tools/help/*.md`・スキル記述が本最終仕様と一致し、開発ガイドおよび文書規約に準拠していること。
5. 問題がなければ全段階完了・第 3 ゲート承認後に、開発ガイドのリリース手順に従って GitHub Release を発行すること (破壊的変更として `KindTransfer` 移行に伴う両端バイナリ更新要件をリリース ノート冒頭に明記)。
