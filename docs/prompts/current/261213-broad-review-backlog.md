<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-13 22:55:22 JST
最終更新エージェント: agy / セッション ID: eb5ba952-090c-469b-a339-0174750f8c8b
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-overview.md`、`261213-broad-review-discussion.md`、`261213-broad-review-lightadr.md`、`261213-broad-review-advisory.md` (削除あり)
下流文書: 未作成
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。「整理状態」が「随時追記中」なら第 3 ゲート前に整理します。残課題を対策する場合は新規案件として開始し、このファイルは削除せず継続作業の進行に合わせて随時更新します。
-->

# 261213 広範レビューと改善 残課題一覧

ファイル名: `261213-broad-review-backlog.md`

## 案件の識別

案件名: 広範レビューと改善  
作成日: 2026-12-13  
整理状態: 随時追記中

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-001 | sshpass の OS キーリング対応および親プロセス検証 | 検討時見送り | 中 | 未着手 |
| BL-002 | クライアント側 (bridge / session) の構造化監査ログ | 検討時見送り | 中 | 未着手 |
| BL-003 | ファイル転送の専用バイナリストリーム化およびパイプライン転送 | 検討時見送り | 中 | 解消 (整理時除外) |
| BL-004 | 接続キープアライブおよび任意自動再接続 | 検討時見送り | 中 | 未着手 |
| BL-005 | 名前付きターゲット・プロファイル設定ファイル管理と登録コマンドビルダー | 検討時見送り | 中 | 未着手 |
| BL-006 | リソース保護 (同時実行上限・Job.Write 詰まり・job_read イベント駆動化) | 検討時見送り | 高 | 未着手 |
| BL-007 | デプロイ改善 (永続パス優先・SSH 往復削減・Windows 空白ユーザー名対応) | 検討時見送り | 中 | 未着手 |
| BL-008 | Windows NRPT 異常終了時残留対策および clientproxy 改善 | 検討時見送り | 高 | 未着手 |
| BL-009 | CI のテストカバレッジ計測・Python 静的検査・上流ツール版固定 | 検討時見送り | 低 | 未着手 |
| BL-010 | 肥大化した実装ファイルの責務分割 | 検討時見送り | 低 | 未着手 |
| BL-011 | internal/channel の生バイナリフレーミング化 (プロトコル v3) | 検討時見送り | 高 | 未着手 |

## BL-001 sshpass の OS キーリング対応および親プロセス検証

### 概要と問題点

- **現状の事象**: Linux / macOS では [protect_other.go](../../../internal/sshpass/protect_other.go#L6) が SSH パスワードを平文保存しており、また [askpass.go](../../../internal/sshpass/askpass.go#L146-L184) が呼び出し元親プロセスが `ssh` か検証せずに復号値を標準出力へ返します。
- **本来あるべき姿**: OS キーリング (Keychain / Secret Service) 等による保護と、`SSH_ASKPASS` 呼び出し元の親プロセス検証により同一ユーザー内の別プロセスからの抽出を抑止すること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針))
- **今回の見送り理由**: P2 優先度であり、`CGO_ENABLED=0` 規約に沿った各 OS キーリング連携方式の独立設計が必要なため。
- **継続作業での経緯と対処**: 未着手。

### 影響範囲とリスク

- **影響対象**: `internal/sshpass/`
- **放置した場合のリスク**: 同一ユーザー権限で動作する別プロセスやファイル読取脆弱性から保存済み SSH パスワードが抽出される恐れ。

### 推奨される対応策

- **恒久対応案**: Linux D-Bus Secret Service / macOS `security` CLI 等の非 CGO 連携および `askpass.Serve()` での親プロセス名・実行ファイル照合を検討します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#認証情報管理の強化ポイント)、[Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針)

## BL-002 クライアント側 (bridge / session) の構造化監査ログ

### 概要と問題点

- **現状の事象**: 構造化監査ログはターゲット側のみに存在し、`bridge` / `session` 側に監査ログ機能がありません (`transfer_*` / `proxy_rules_update` / `forward_open` 等の呼び出しが構造化記録されない)。
- **本来あるべき姿**: ターゲット側の権限から隔離されたクライアント側でも、ツール呼び出しと転送・プロキシ操作を JSON Lines 形式で記録できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-010](261213-broad-review-discussion.md#q-010-監査ログ強化の採用範囲))
- **今回の見送り理由**: P2 優先度として、ターゲット側監査ログ強化と分離して別途オプション・出力先設計を行うため。
- **継続作業での経緯と対処**: 未着手。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/`、`internal/session/`、`internal/audit/`
- **放置した場合のリスク**: ターゲット側ユーザー権限で監査ログが改ざん・削除された場合にクライアント側の独立証跡が残らない。

### 推奨される対応策

- **恒久対応案**: `bridge` / `session` に `--log-file` 相当のオプションを設け、`internal/audit` を共有して構造化ログを出力します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#監査ログ-internalaudit-の実用性ギャップ)、[Q-010](261213-broad-review-discussion.md#q-010-監査ログ強化の採用範囲)

## BL-003 ファイル転送の専用バイナリストリーム化およびパイプライン転送

### 概要と問題点

- **現状の事象**: `transfer_push` / `transfer_pull` ([transfer.go](../../../internal/bridge/transfer.go#L696-L721)) は 1 ファイル内が 1 MiB 単位の Stop-and-Wait で RTT 律速であり、チャンクごとの Open/Close・Base64・二重 JSON 変換のオーバーヘッドが大きい。
- **本来あるべき姿**: チャネル有効時にパイプライン化または専用ストリームを用いて、高遅延・大容量ファイルでも高スループットで転送できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-011](261213-broad-review-discussion.md#q-011-ファイル転送性能と伏せ字干渉の対処))
- **今回の見送り理由**: プロトコル拡張および互換性設計を伴うため、まずは `redactOutput` 干渉解消と `fs_manifest` の `exclude` 伝達を先行するため。
- **継続作業での経緯と対処**: [Q-018](261213-broad-review-discussion.md#q-018-内部ファイル転送とエージェント中継の分離方式)・[Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択) により `internal/channel` の `KindTransfer` 専用ストリーム転送への破壊的移行が本案件 (`261213-broad-review`) の対象へ取り込まれたため、第 3 ゲート前の整理時に本項目を除外予定。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`internal/channel/`、`internal/tools/files.go`
- **放置した場合のリスク**: 高 RTT 多段 SSH 環境での大容量ファイル転送時間が長くなる。

### 推奨される対応策

- **恒久対応案**: `internal/channel` 上にファイル転送用ストリーム種別またはウィンドウ付きパイプライン転送プロトコルを導入し、旧版ターゲットには従来方式へフォールバックします。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-011](261213-broad-review-discussion.md#q-011-ファイル転送性能と伏せ字干渉の対処)

## BL-004 接続キープアライブおよび任意自動再接続

### 概要と問題点

- **現状の事象**: 無通信時のハーフオープン検知 (アプリケーション層 ping) がなく、SSH 切断時は `bridge` / `session` が即座に終了して全セッション状態が失われます ([bridge.go](../../../internal/bridge/bridge.go#L537-L556)、[start.go](../../../internal/session/start.go#L162-L180))。
- **本来あるべき姿**: チャネル ping による死活監視と、オプトインでの自動再接続およびセッション設定の再適用が可能であること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として次案件以降で設計・実装するため。
- **継続作業での経緯と対処**: 未着手。

### 影響範囲とリスク

- **影響対象**: `internal/channel/`、`internal/bridge/`、`internal/session/`
- **放置した場合のリスク**: ネットワーク瞬断や NAT アイドル切断のたびに調査セッションやポート転送が中断する。

### 推奨される対応策

- **恒久対応案**: `internal/channel` に定期 ping/pong フレームを追加し、`bridge` / `session` に指数バックオフ付きの任意再接続オプションを設けます。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-005 名前付きターゲット・プロファイル設定ファイル管理と登録コマンドビルダー

### 概要と問題点

- **現状の事象**: 接続先ルート・ポリシー・プロキシ・フォワード設定を名前付きプロファイルとして保存する仕組みがなく、毎回長大なコマンドラインを記述・保守する必要があります。
- **本来あるべき姿**: 名前付きプロファイル設定ファイル (および `--args-b64` を含む登録コマンド生成支援) により、複数ターゲットを簡潔かつ安全に切り替え・再利用できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として次案件以降で設計・実装するため。
- **継続作業での経緯と対処**: 未着手。

### 影響範囲とリスク

- **影響対象**: `cmd/backscratcher/`、`internal/config/`、`internal/bridge/`、`.agents/skills/backscratcher-connect/`
- **放置した場合のリスク**: 複数ホスト運用時の設定ミス・編集負荷・シェル引用ミスが減らない。

### 推奨される対応策

- **恒久対応案**: ユーザー専用ディレクトリ配下のプロファイル設定ファイル (`--profile NAME` 等) と、`backscratcher-connect` の登録コマンド生成補助を設計します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-006 リソース保護 (同時実行上限・Job.Write 詰まり・job_read イベント駆動化)

### 概要と問題点

- **現状の事象**: `exec_run` / `job_start` に同時実行・アクティブジョブ数の上限がなく ([jobs.go](../../../internal/jobs/jobs.go#L107-L182))、`Job.Write` タイムアウト後に `stdinMu` がブロックし続ける懸念 ([jobs.go](../../../internal/jobs/jobs.go#L372-L394))、および `job_read` の 50ms 全文コピーポーリング負荷 ([exec.go](../../../internal/tools/exec.go#L428-L479)) があります。
- **本来あるべき姿**: アクティブジョブ数・同時実行数の上限制御、タイムアウト時の非デッドロック処理、および出力到着通知に基づくイベント駆動待機を備えること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として次案件以降で設計・実装するため。
- **継続作業での経緯と対処**: 未着手。

### 影響範囲とリスク

- **影響対象**: `internal/jobs/`、`internal/tools/exec.go`、`internal/config/`
- **放置した場合のリスク**: 異常な並列呼び出しや大量出力ジョブ監視時にターゲットの CPU・メモリを圧迫する。

### 推奨される対応策

- **恒久対応案**: 設定可能な最大アクティブジョブ数 (`--max-jobs` 等) を導入し、`Ring` 書き込み時の通知チャネルによるイベント駆動化と `Job.Write` のロック分離を行います。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-007 デプロイ改善 (永続パス優先・SSH 往復削減・Windows 空白ユーザー名対応)

### 概要と問題点

- **現状の事象**: `deploy.sh` に永続パス優先オプションがなく Linux 既定 `/tmp` が `systemd-tmpfiles` で消失するリスクがあり、Windows では空白を含むユーザー名で既定 2 候補とも `safe_path` 拒否され即失敗し、初回導入に最大 11 回の独立 SSH 接続が発生します ([target.sh](../../../.agents/skills/backscratcher-connect/scripts/target.sh#L41-L73))。
- **本来あるべき姿**: 永続パス選択オプション、SSH 往復の集約、および Windows の空白含むパスでも安全に配置できる仕組みを備えること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として次案件以降で設計・実装するため。
- **継続作業での経緯と対処**: 未着手。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/backscratcher-connect/scripts/`
- **放置した場合のリスク**: 定期削除や再起動でバイナリが消える、多段 SSH で初回導入が失敗・遅延する、一部 Windows 環境で自動導入できない。

### 推奨される対応策

- **恒久対応案**: `deploy.sh` への `--persistent` 追加、リモート検査・配置コマンドのバッチ化、および Windows 向けフォールバックパス・安全な引用処理の強化を行います。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-008 Windows NRPT 異常終了時残留対策および clientproxy 改善

### 概要と問題点

- **現状の事象**: Windows の `--remote-dns-configure` は異常終了 (`TerminateProcess` 等) 時に揮発性 NRPT ルールが残留してホスト全体の DNS 解決が不能になるリスクがあり ([osconfig_windows.go](../../../internal/remotedns/osconfig_windows.go#L142-L287))、`clientproxy` は平文 HTTP Keep-Alive 無効・5 分固定アイドル切断・`MaxStreams=64` の DNS/Proxy/Forward 競合があります ([gateway.go](../../../internal/clientproxy/gateway.go#L227))。
- **本来あるべき姿**: 異常終了時の自動回復または保護策、設定可能なアイドルタイムアウト、および DNS 用ストリーム予約枠を備えること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として次案件以降で Windows 実機検証を含めて設計・実装するため。
- **継続作業での経緯と対処**: 未着手。

### 影響範囲とリスク

- **影響対象**: `internal/remotedns/`、`internal/clientproxy/`、`internal/channel/`
- **放置した場合のリスク**: Windows 強制終了時の DNS 障害、長時間 LLM/SSE 通信の 5 分切断、高負荷時の DNS 失敗。

### 推奨される対応策

- **恒久対応案**: Windows NRPT クリーンアップ用監視または復旧サブコマンドの検討、`clientproxy` アイドルタイムアウトのオプション化、および `channel.Limiter` の種別別予約枠導入を行います。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-009 CI のテストカバレッジ計測・Python 静的検査・上流ツール版固定

### 概要と問題点

- **現状の事象**: [ci.yml](../../../.github/workflows/ci.yml#L41-L56) に Go テストカバレッジ計測や Python スクリプトの静的検査がなく、`govulncheck@latest`・`PSScriptAnalyzer` のバージョンが未固定です。
- **本来あるべき姿**: カバレッジ推移の可視化、Python 静的検査の導入、および CI ツール版のピン留めにより再現性の高い品質ゲートを維持すること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強))
- **今回の見送り理由**: 本案件では乖離修正と主要パッケージの単体テスト追加に絞り、CI パイプライン拡張は後続案件とするため。
- **継続作業での経緯と対処**: 未着手。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml`、`Makefile`
- **放置した場合のリスク**: 上流ツール更新による突然の CI 破損やテスト薄い領域の見落とし。

### 推奨される対応策

- **恒久対応案**: `go test -coverprofile` 出力、Python リンター導入、`govulncheck` / `PSScriptAnalyzer` バージョン固定を行います。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強)

## BL-010 肥大化した実装ファイルの責務分割

### 概要と問題点

- **現状の事象**: [transfer.go](../../../internal/bridge/transfer.go) (1,173 行)、[files.go](../../../internal/tools/files.go) (922 行)、[search.go](../../../internal/tools/search.go) (844 行) 等に複数責務が集中しています。
- **本来あるべき姿**: 機能単位 (push / pull / manifest、read / write / list / chmod 等) にファイル分割され、見通しとレビュー容易性が高い状態であること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強))
- **今回の見送り理由**: 機能修正と大規模ファイル移動を混ぜると差分レビューが困難になるため、機能変更完了後の独立リファクタリングとするため。
- **継続作業での経緯と対処**: 未着手。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`internal/tools/files.go`、`internal/tools/search.go` 等
- **放置した場合のリスク**: 今後の機能追加時の変更競合や保守負荷の増加。

### 推奨される対応策

- **恒久対応案**: 振る舞いを変えない純粋なファイル分割 PR として整理します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強)

## BL-011 internal/channel の生バイナリフレーミング化 (プロトコル v3)

### 概要と問題点

- **現状の事象**: 現行の `internal/channel` ([protocol.go](../../../internal/channel/protocol.go#L11-L124)) は、多重化ストリームのデータフレームを JSON-RPC 通知上の Base64 文字列で運んでおり、Base64 による +33.3% の帯域オーバーヘッドおよび `part` 分割時の二重 JSON エスケープが発生しています。
- **本来あるべき姿**: 単一 SSH stdio によるアクティブ通信のみでの疑似双方向通信 (SFTP・ポート転送不要) を維持したまま、`internal/channel` のワイヤプロトコルを生 8-bit バイナリフレーミング (プロトコル v3: フレーム長・種別ヘッダーにより MCP JSON-RPC と生バイナリストリームを多重化) へ刷新し、ファイル転送 (`KindTransfer`)・ポート転送・HTTP プロキシ・`remote-dns` すべてで生 SSH に近い実効帯域を実現すること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り・実施予定項目として明記指示 ([Q-018](261213-broad-review-discussion.md#q-018-内部ファイル転送とエージェント中継の分離方式)、[Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択)、および 2026-12-13 22:55 の対話指示)
- **今回の見送り理由**: 本案件では既存 `internal/channel` のフロー制御・テスト資産を活かした `KindTransfer` 専用ストリーム転送への破壊的移行を先行し、`internal/channel` 全体のワイヤプロトコル全面刷新は独立した次段案件として安全に設計・検証するため。
- **継続作業での経緯と対処**: 未着手 (ユーザーより実施すべき項目として明記指示あり)。

### 影響範囲とリスク

- **影響対象**: `internal/channel/`、`internal/bridge/`、`internal/server/`、`cmd/backscratcher/`
- **放置した場合のリスク**: 狭帯域・高遅延の多段 SSH 回線におけるファイル転送・ポート転送・HTTP プロキシの実効スループットが Base64 + JSON エンベロープにより生 SSH の約 65〜70% 以下に留まり続ける。

### 推奨される対応策

- **恒久対応案**: `bridge` なしの直接接続 (純粋な MCP JSON-RPC) との共存・自動判別 (または明示ネゴシエーション) を備えた `internal/channel` プロトコル v3 を設計し、ストリームデータおよび大型メッセージの生バイナリフレーミング、ストリーム間公平スケジューリング、既存の `inFlightLimit` / バイト公平制御を統合して破壊的移行します。
- **参考情報**: [protocol.go](../../../internal/channel/protocol.go#L11-L124)、[261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-018](261213-broad-review-discussion.md#q-018-内部ファイル転送とエージェント中継の分離方式)、[Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択)
