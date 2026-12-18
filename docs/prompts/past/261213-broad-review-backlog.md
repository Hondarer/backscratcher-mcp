<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-17 20:11:00 JST
最終更新エージェント: claude code / セッション ID: session_01KJc53TY7DWduPCcQpmDeZB
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-overview.md`、`261213-broad-review-discussion.md`、`261213-broad-review-lightadr.md`、`261213-broad-review-advisory.md` (削除あり)
下流文書: `261214-backlog-iteration13-overview.md`、`261214-backlog-iteration13-discussion.md`、`261214-backlog-iteration13-lightadr.md`、`261214-backlog-iteration13-design.md` (BL-001・BL-008・BL-012 の継続案件)、`261214-backlog-iteration14-overview.md`、`261214-backlog-iteration14-discussion.md`、`261214-backlog-iteration14-lightadr.md`、`261214-backlog-iteration14-design.md` (BL-004・BL-005・BL-006 の継続案件。削除あり)、`261215-backlog-iteration15-overview.md`、`261215-backlog-iteration15-discussion.md`、`261215-backlog-iteration15-lightadr.md`、`261215-backlog-iteration15-design.md` (BL-002・BL-003・BL-009 の継続案件)、`261215-backlog-iteration16-overview.md`、`261215-backlog-iteration16-discussion.md`、`261215-backlog-iteration16-lightadr.md`、`261215-backlog-iteration16-design.md` (BL-007・BL-014・BL-015 の継続案件)、`261215-backlog-iteration17-overview.md`、`261215-backlog-iteration17-discussion.md`、`261215-backlog-iteration17-lightadr.md`、`261215-backlog-iteration17-design.md` (BL-019・BL-020・BL-021・BL-029 の継続案件。完了し `past/` へ移動)、`261215-backlog-iteration18-overview.md`、`261215-backlog-iteration18-discussion.md`、`261215-backlog-iteration18-lightadr.md`、`261215-backlog-iteration18-design.md` (BL-025・BL-026・BL-027・BL-028・BL-030・BL-031・BL-032 の継続案件)、`261215-backlog-iteration19-overview.md`、`261215-backlog-iteration19-discussion.md`、`261215-backlog-iteration19-lightadr.md` (BL-022・BL-023・BL-024・BL-033・BL-034・BL-035 の継続案件。完了)、`261215-backlog-iteration20-overview.md`、`261215-backlog-iteration20-discussion.md`、`261215-backlog-iteration20-lightadr.md` (BL-042・BL-043・BL-044・BL-045・BL-046・BL-047・BL-048 の継続案件。完了)、`261216-backlog-iteration21` の記録 (`docs/prompts/past/`、完了)、`261216-backlog-iteration22-overview.md`、`261216-backlog-iteration22-discussion.md`、`261216-backlog-iteration22-lightadr.md`、`261216-backlog-iteration22-design.md` (`261216-backlog-iteration22` の記録 (`docs/prompts/past/`、完了)。`BL-011`、`BL-013`、`BL-036`、`BL-037`、`BL-038` は対応済、`BL-010` は対応不要)、`261216-backlog-iteration23-overview.md`、`261216-backlog-iteration23-discussion.md`、`261216-backlog-iteration23-lightadr.md`、`261216-backlog-iteration23-design.md` (`261216-backlog-iteration23` の記録 (`docs/prompts/past/`、完了)。`BL-016`、`BL-058`〜`BL-061` は対応済)、`261216-backlog-iteration24-overview.md`、`261216-backlog-iteration24-discussion.md`、`261216-backlog-iteration24-lightadr.md`、`261216-backlog-iteration24-design.md` (`261216-backlog-iteration24` の記録 (`docs/prompts/past/`、完了)。`BL-054`〜`BL-057`、`BL-062` は対応済)、`261216-backlog-iteration25-overview.md`、`261216-backlog-iteration25-discussion.md`、`261216-backlog-iteration25-lightadr.md`、`261216-backlog-iteration25-design.md` (`261216-backlog-iteration25` の記録 (`docs/prompts/past/`、完了)。`BL-049`〜`BL-053`、`BL-064`、`BL-065` は対応済。`BL-063` は対象外 (継続案件 `261217-backlog-iteration26` で対応済))
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。「整理状態」が「随時追記中」なら第 3 ゲート前に整理します。残課題を対策する場合は新規案件として開始し、このファイルは削除せず継続作業の進行に合わせて随時更新します。
-->

# 261213 広範レビューと改善 残課題一覧

ファイル名: `261213-broad-review-backlog.md`

## 案件の識別

案件名: 広範レビューと改善  
作成日: 2026-12-13  
整理状態: 整理済み

この残課題一覧は、[261213-broad-review-advisory.md](261213-broad-review-advisory.md) に挙げられた全問題点のうち本案件の 3 段階 PR (#278・#279・#280) で解消済みの項目を除いたすべての未対処・見送り・未選択項目 (62 件) に加え、過去案件 ([261213-backlog-iteration12-backlog.md](../past/261213-backlog-iteration12-backlog.md)) からの未対処残件 (1 件) を 1 課題 1 論点の粒度へ統合・収録したものです (全 63 件)。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| [BL-001](#bl-001-internalchannel-の生バイナリ-フレーミング化-プロトコル-v3) | internal/channel の生バイナリ フレーミング化 (プロトコル v3) | 検討時見送り (次段実施予定) | 高 | 対応済 (`261214-backlog-iteration13` / PR #286) |
| [BL-002](#bl-002-上流プロキシ経由時の-cidr-検査未通過対策) | 上流プロキシ経由時の CIDR 検査未通過対策 | 検討時見送り | 高 | 対応済 (`261215-backlog-iteration15` / PR #300) |
| [BL-003](#bl-003---confirm-承認待ちから実行間の-toctou-窓対策) | `--confirm` 承認待ちから実行間の TOCTOU 窓対策 | 検討時見送り | 高 | 対応済 (`261215-backlog-iteration15` / PR #300) |
| [BL-004](#bl-004-exec_run-と-job_start-の同時実行数アクティブ-ジョブ数上限) | `exec_run` と `job_start` の同時実行数・アクティブ ジョブ数上限 | 検討時見送り | 高 | 対応済 (`261214-backlog-iteration14` / PR #290) |
| [BL-005](#bl-005-jobwrite-タイムアウト後の-stdinmu-占有解消) | `Job.Write` タイムアウト後の `stdinMu` 占有解消 | 検討時見送り | 高 | 対応済 (`261214-backlog-iteration14` / PR #290) |
| [BL-006](#bl-006-job_read-の-50ms-全文コピー-ポーリングのイベント駆動化) | `job_read` の 50ms 全文コピー ポーリングのイベント駆動化 | 検討時見送り | 高 | 対応済 (`261214-backlog-iteration14` / PR #290) |
| [BL-007](#bl-007-windows---remote-dns-configure-異常終了時の-nrpt-残留対策) | Windows `--remote-dns-configure` 異常終了時の NRPT 残留対策 | 検討時見送り | 高 | 対応済 (`261215-backlog-iteration16` / PR #303) |
| [BL-008](#bl-008-internalchannel-maxstreams-の種別別予約枠導入) | `internal/channel` `MaxStreams` の種別別予約枠導入 | 検討時見送り | 高 | 対応済 (`261214-backlog-iteration13` / PR #286) |
| [BL-009](#bl-009-sshpass-の-ssh_askpass-呼び出し元親プロセス検証) | `sshpass` の `SSH_ASKPASS` 呼び出し元親プロセス検証 | 検討時見送り | 高 | 対応済 (`261215-backlog-iteration15` / PR #300) |
| [BL-010](#bl-010-sshpass-の-linux--macos-平文保存解消-os-キーリング対応) | `sshpass` の Linux / macOS 平文保存解消 (OS キーリング対応) | 検討時見送り | 中 | 対応不要 (`261216-backlog-iteration22` / LADR-005) |
| [BL-011](#bl-011-クライアント側-bridge--session-の構造化監査ログ) | クライアント側 (bridge / session) の構造化監査ログ | 検討時見送り | 中 | 対応済 (`261216-backlog-iteration22` / PR #325) |
| [BL-012](#bl-012-接続キープ-アライブ-チャネル-ping-によるハーフ-オープン検知) | 接続キープ アライブ (チャネル ping によるハーフ オープン検知) | 検討時見送り | 中 | 対応済 (`261214-backlog-iteration13` / PR #286) |
| [BL-013](#bl-013-ssh-切断時の任意自動再接続とセッション設定再適用) | SSH 切断時の任意自動再接続とセッション設定再適用 | 検討時見送り | 中 | 対応済 (`261216-backlog-iteration22` / PR #325) |
| [BL-014](#bl-014-clientproxy-の平文-http-keep-alive-対応) | `clientproxy` の平文 HTTP Keep-Alive 対応 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration16` / PR #303) |
| [BL-015](#bl-015-clientproxy-のアイドル-タイムアウト設定可能化) | `clientproxy` のアイドル タイムアウト設定可能化 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration16` / PR #303) |
| [BL-016](#bl-016-linux-remote-dns-ld_preload-非適用環境への緩和策検討) | Linux `remote-dns` (`LD_PRELOAD`) 非適用環境への緩和策検討 | 検討時見送り | 中 | 対応済 (`261216-backlog-iteration23` / PR #331) |
| [BL-017](#bl-017-構造化データ-json--yaml--ini--csv-クエリ抽出ツール) | 構造化データ (JSON / YAML / INI / CSV) クエリ・抽出ツール | 検討時見送り | 中 | 対応済 (`261216-backlog-iteration21` / PR #322) |
| [BL-018](#bl-018-sqlite-データベース読み取り専用クエリスキーマ調査ツール) | SQLite データベース読み取り専用クエリ・スキーマ調査ツール | 検討時見送り | 中 | 対応済 (`261216-backlog-iteration21` / PR #322) |
| [BL-019](#bl-019-システム-メトリクス-cpu-使用率内訳-usersysiowaitsteal-取得) | システム メトリクス: CPU 使用率内訳 (user/sys/iowait/steal) 取得 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration17` / PR #306) |
| [BL-020](#bl-020-システム-メトリクス-cgroup-oom-履歴と-cpu--pids-上限取得) | システム メトリクス: cgroup OOM 履歴と CPU / PIDs 上限取得 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration17` / PR #306) |
| [BL-021](#bl-021-システム-メトリクス-ディスク-io-統計取得) | システム メトリクス: ディスク I/O 統計取得 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration17` / PR #306) |
| [BL-022](#bl-022-ディレクトリ別容量集計ツール-du-相当) | ディレクトリ別容量集計ツール (`du` 相当) | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration19` / PR #314) |
| [BL-023](#bl-023-ログアーカイブ-ツールの追加圧縮形式-zst--bz2--xz-対応) | ログ・アーカイブ ツールの追加圧縮形式 (`.zst` / `.bz2` / `.xz`) 対応 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration19` / PR #314) |
| [BL-024](#bl-024-複数ログ-ファイルの時系列マージ閲覧機能) | 複数ログ ファイルの時系列マージ閲覧機能 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration19` / PR #314) |
| [BL-025](#bl-025-ログのリアルタイム追跡-tail--f-相当-機能) | ログのリアルタイム追跡 (`tail -f` 相当) 機能 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration18` / PR #310) |
| [BL-026](#bl-026-net_list_interfaces-のエラードロップ送受信統計追加) | `net_list_interfaces` のエラー・ドロップ・送受信統計追加 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration18` / PR #311) |
| [BL-027](#bl-027-net_check-の-dns-レコード種別と指定ネーム-サーバー照会) | `net_check` の DNS レコード種別と指定ネーム サーバー照会 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration18` / PR #311) |
| [BL-028](#bl-028-net_check-の-tls-証明書チェーンip-san暗号スイート詳細) | `net_check` の TLS 証明書チェーン・IP SAN・暗号スイート詳細 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration18` / PR #311) |
| [BL-029](#bl-029-proc_list-と-proc_inspect-のリアルタイム-cpu-使用率計測) | `proc_list` と `proc_inspect` のリアルタイム CPU 使用率計測 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration17` / PR #306) |
| [BL-030](#bl-030-log_query-の--n-1-fork-削減と-next_cursor-ページング) | `log_query` の `-n 1` fork 削減と `next_cursor` ページング | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration18` / PR #310) |
| [BL-031](#bl-031-log_query-の構造化フィールド出力と-case_sensitive-対応) | `log_query` の構造化フィールド出力と `case_sensitive` 対応 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration18` / PR #310) |
| [BL-032](#bl-032-net_list_listeners-の-linux-fd-走査最適化と複数-pid-返却) | `net_list_listeners` の Linux FD 走査最適化と複数 PID 返却 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration18` / PR #311) |
| [BL-033](#bl-033-net_request_http-の-auto-応答におけるテキスト-48-kib-制限解消) | `net_request_http` の `auto` 応答におけるテキスト 48 KiB 制限解消 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration19` / PR #313) |
| [BL-034](#bl-034-net_request_http-の複数値レスポンス-ヘッダー配列保持) | `net_request_http` の複数値レスポンス ヘッダー配列保持 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration19` / PR #313) |
| [BL-035](#bl-035-search_grep-の-offset-再走査解消とファイル別グルー-ピング) | `search_grep` の `offset` 再走査解消とファイル別グルー ピング | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration19` / PR #313) |
| [BL-036](#bl-036-fs_copylog_queryjob_read-の-progress-通知対応) | `fs_copy`・`log_query`・`job_read` の Progress 通知対応 | 検討時見送り | 中 | 対応済 (`261216-backlog-iteration22` / PR #326) |
| [BL-037](#bl-037-名前付きターゲットプロファイル設定ファイル管理) | 名前付きターゲット・プロファイル設定ファイル管理 | 検討時見送り | 中 | 対応済 (`261216-backlog-iteration22` / PR #326) |
| [BL-038](#bl-038-backscratcher-connect-の---args-b64-登録コマンド-ビルダー) | `backscratcher-connect` の `--args-b64` 登録コマンド ビルダー | 検討時見送り | 中 | 対応済 (`261216-backlog-iteration22` / PR #326) |
| [BL-039](#bl-039-deploysh-の永続パス優先オプション追加) | `deploy.sh` の永続パス優先オプション追加 | 検討時見送り | 中 | 対応済 (`261216-backlog-iteration21` / PR #321) |
| [BL-040](#bl-040-windows-空白含むユーザー名での初回デプロイ失敗解消) | Windows 空白含むユーザー名での初回デプロイ失敗解消 | 検討時見送り | 中 | 対応済 (`261216-backlog-iteration21` / PR #321) |
| [BL-041](#bl-041-linux-初回導入時の独立-ssh-接続往復削減) | Linux 初回導入時の独立 SSH 接続往復削減 | 検討時見送り | 中 | 対応済 (`261216-backlog-iteration21` / PR #321) |
| [BL-042](#bl-042-session-start-の-backscratcher_session-環境変数参照統一) | `session start` の `BACKSCRATCHER_SESSION` 環境変数参照統一 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration20` / PR #318) |
| [BL-043](#bl-043-session-の-unix-ドメイン-ソケット-パス-103-バイト制限緩和) | `session` の Unix ドメイン ソケット パス 103 バイト制限緩和 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration20` / PR #318) |
| [BL-044](#bl-044-session-start---detach-と---confirm-の両立手段検討) | `session start --detach` と `--confirm` の両立手段検討 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration20` / PR #318) |
| [BL-045](#bl-045-cli-call-の文字列配列引数における-json-リテラル誤解釈対策) | CLI `call` の文字列配列引数における JSON リテラル誤解釈対策 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration20` / PR #318) |
| [BL-046](#bl-046-コンテナー一覧状態ログ確認ツール) | コンテナー一覧・状態・ログ確認ツール | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration20` / PR #317) |
| [BL-047](#bl-047-定期ジョブ確認ツール-cron--systemd-timer--タスク-スケジューラ) | 定期ジョブ確認ツール (cron / systemd timer / タスク スケジューラ) | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration20` / PR #317) |
| [BL-048](#bl-048-読み取り系バッチ-ツールと初動トリアージ一括取得) | 読み取り系バッチ ツールと初動トリアージ一括取得 | 検討時見送り | 中 | 対応済 (`261215-backlog-iteration20` / PR #317) |
| [BL-049](#bl-049-複数ホスト横断調査の仕組み) | 複数ホスト横断調査の仕組み | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration25` / PR #342) |
| [BL-050](#bl-050-mcp-prompts-による障害調査プレイブック提供) | MCP `Prompts` による障害調査プレイブック提供 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration25` / PR #341) |
| [BL-051](#bl-051-mcp-resource-templates-の実装) | MCP `Resource Templates` の実装 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration25` / PR #341) |
| [BL-052](#bl-052-mcp-completions-による引数補完実装) | MCP `Completions` による引数補完実装 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration25` / PR #341) |
| [BL-053](#bl-053-mcp-logging-のサーバー側ログ通知発行活用) | MCP `Logging` のサーバー側ログ通知発行活用 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration25` / PR #341) |
| [BL-054](#bl-054-バイナリ更新自動化と単一バイナリ-サイズ削減検討) | バイナリ更新自動化と単一バイナリ サイズ削減検討 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration24` / PR #335) |
| [BL-055](#bl-055-cli-call-の出力整形オプション---pretty----raw) | CLI `call` の出力整形オプション (`--pretty` / `--raw`) | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration24` / PR #334) |
| [BL-056](#bl-056-cli-call-の-toolslist-スキーマ取得キャッシュ最適化) | CLI `call` の `tools/list` スキーマ取得キャッシュ最適化 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration24` / PR #334) |
| [BL-057](#bl-057-cli-のシェル補完機能実装) | CLI のシェル補完機能実装 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration24` / PR #334) |
| [BL-058](#bl-058-internalterm-の-windows-実装単体テスト追加) | `internal/term` の Windows 実装単体テスト追加 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration23` / PR #332) |
| [BL-059](#bl-059-ci-の-go-テスト-カバレッジ計測導入) | CI の Go テスト カバレッジ計測導入 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration23` / PR #332) |
| [BL-060](#bl-060-ci-の-python-スクリプト静的検査導入) | CI の Python スクリプト静的検査導入 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration23` / PR #332) |
| [BL-061](#bl-061-ci-の上流ツールバー-ジョン固定) | CI の上流ツールバー ジョン固定 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration23` / PR #332) |
| [BL-062](#bl-062-肥大化した実装ファイルの責務分割) | 肥大化した実装ファイルの責務分割 | 検討時見送り | 低 | 対応済 (`261216-backlog-iteration24` / PR #335) |
| [BL-063](#bl-063-vs-code-版の更新要求におけるクライアント画面通知の確認) | VS Code 版の更新要求におけるクライアント画面通知の確認 | 過去案件から転記 | 低 | 対応済 (`261217-backlog-iteration26` / PR #347) |
| [BL-064](#bl-064-シェルの補完の確認の-ci-への追加-zshfishmacosgit-bash) | シェルの補完の確認の CI への追加 (zsh、fish、macOS、Git Bash) | 継続案件から追加 | 低 | 対応済 (`261216-backlog-iteration25` / PR #340) |
| [BL-065](#bl-065-main-への-push-の-ci-で失敗する時間に依存するテスト) | `main` への push の CI で失敗する時間に依存するテスト | 継続案件から追加 | 中 | 対応済 (`261216-backlog-iteration25` / PR #344) |

## BL-001 internal/channel の生バイナリ フレーミング化 (プロトコル v3)

### 概要と問題点

- **現状の事象**: 現行の `internal/channel` ([protocol.go](../../../internal/channel/protocol.go)) は、多重化ストリーム (`KindTransfer` / `KindForward` / `KindProxy` / `KindDNS`) のデータ フレームを JSON-RPC 通知上の Base64 文字列で運んでおり、Base64 による +33.3% の帯域オーバーヘッドおよび `part` 分割時の二重 JSON エスケープが発生しています。
- **本来あるべき姿**: 単一 SSH stdio によるアクティブ通信のみでの疑似双方向通信 (SFTP・`sshd` ポート転送不要) を維持したまま、`internal/channel` のワイヤ プロトコルを生 8-bit バイナリ フレーミング (プロトコル v3: フレーム長・種別ヘッダーにより MCP JSON-RPC と生バイナリ ストリームを多重化) へ刷新し、ファイル転送 (`KindTransfer`)・ポート転送・HTTP プロキシ・`remote-dns` すべてで生 SSH に近い実効帯域を実現すること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り・実施すべき項目として明記指示 ([Q-018](261213-broad-review-discussion.md#q-018-内部ファイル転送とエージェント中継の分離方式)、[Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択)、および 2026-12-13 22:55 の対話指示)
- **今回の見送り理由**: 本案件 (PR #279) では既存 `internal/channel` のフロー制御・テスト資産を活かした `KindTransfer` 専用ストリーム転送への破壊的移行を先行し、`internal/channel` 全体のワイヤ プロトコル全面刷新は独立した次段案件として安全に設計・検証するため。
- **継続作業での経緯と対処**: 2026-12-14 の継続案件 `261214-backlog-iteration13` ([261214-backlog-iteration13-overview.md](../past/261214-backlog-iteration13-overview.md)、[261214-backlog-iteration13-design.md](../past/261214-backlog-iteration13-design.md)) にて PR #286 (`3627397`) で実装・マージ済み。8B プリアンブル (`\x00BSCH\x03\x00\x00`) + 16B 固定 Big-Endian ヘッダー + ハイブリッド符号化 (高頻度フレーム生バイナリ・低頻度制御 JSON) へ刷新し、先頭バイト自動判別によるプレーン MCP 互換・旧版 v1/v2 拒否・正確なワイヤ長インフライト制御を実装。`TestShareOnSlowLink` (1 MiB/s・20 秒) で実効ペイロード効率 100.0% (ヘッダー負荷約 0.05%) を確認し、ローカル `make check` (`-race` 含む) および CI 全 14 ジョブ通過済み。

### 影響範囲とリスク

- **影響対象**: `internal/channel/`、`internal/bridge/`、`internal/server/`、`internal/transfer/`、`cmd/backscratcher/`
- **放置した場合のリスク**: 狭帯域・高遅延の多段 SSH 回線におけるファイル転送・ポート転送・HTTP プロキシの実効スループットが Base64 + JSON エンベロープにより生 SSH の約 65〜70% 以下に留まり続けます。

### 推奨される対応策

- **恒久対応案**: `bridge` なしの直接接続 (純粋な MCP JSON-RPC) との共存・自動判別 (または明示ネゴシエーション) を備えた `internal/channel` プロトコル v3 を設計し、ストリーム データおよび大型メッセージの生バイナリ フレーミング、ストリーム間公平スケジューリング、既存の `inFlightLimit` / バイト公平制御を統合して移行します。
- **参考情報**: [protocol.go](../../../internal/channel/protocol.go)、[261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択)

## BL-002 上流プロキシ経由時の CIDR 検査未通過対策

### 概要と問題点

- **現状の事象**: [clientproxy/gateway.go](../../../internal/clientproxy/gateway.go) (上流プロキシ使用時) および [net_http.go](../../../internal/tools/net_http.go) (`--proxy` 等のプロキシ経由時) では、名前解決と最終接続が上流プロキシ側で行われるため、`DialContext` ベースの接続先 IP CIDR 検査 (`--deny-host` / `--deny-private` / `--proxy-deny-host` / `--proxy-deny-private`) を通りません。
- **本来あるべき姿**: 上流プロキシ経由時でも、設定されたホスト名・CIDR・プライベート アドレス拒否ポリシーの適用境界が明確であり、リテラル IP や事前解決可能なホスト名に対する拒否判定、および上流プロキシに委ねる場合の挙動制御が安全に一貫していること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#ポリシー強制の抜け穴とバイパス)、[Q-005](261213-broad-review-discussion.md#q-005-ネットワーク制御と-ssrf-対策の対処範囲)、[Q-015](261213-broad-review-discussion.md#q-015-ssrf-保護と-forward-および-remotedns-制限の扱い))
- **今回の見送り理由**: 本案件では直接接続向けの明示 SSRF 保護フラグ・`forward` ターゲット側 CIDR 連携・`remotedns` 制限を優先実装し、上流プロキシ併用時の DNS 解決境界 (閉鎖環境ではプロキシ外の名前解決ができないケースを含む) は別設計としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration15` ([261215-backlog-iteration15-overview.md](../past/261215-backlog-iteration15-overview.md)、[261215-backlog-iteration15-design.md](../past/261215-backlog-iteration15-design.md)) にて PR #300 (`01e846c`) で実装・マージ済み。`bridge` の `--proxy-deny-unresolved` と接続先の `--deny-unresolved` を追加し、拒否範囲があり上流プロキシを経由する要求で宛先名を手元で解決できないときの扱いを選べるようにした (既定は通して監査ログの `reason` に `unresolved: denied ranges not checked` を記録、指定時は拒否)。日英ドキュメントと埋め込みヘルプを更新し、ローカル `make check` および CI 全 14 ジョブ通過済み。

### 影響範囲とリスク

- **影響対象**: `internal/clientproxy/gateway.go`、`internal/tools/net_http.go`、`internal/policy/hosts.go`
- **放置した場合のリスク**: 上流プロキシ併用環境で `--deny-private` や CIDR 指定の `--deny-host` を設定していても、ホスト名指定のアクセスでプライベート IP やクラウド メタデータへ到達し得る抜け穴が残ります。

### 推奨される対応策

- **恒久対応案**: 上流プロキシ経由時でもリテラル IP は接続前に必ず CIDR 検査し、DNS 解決可能な環境での事前検査または厳格モード (上流プロキシ併用時に CIDR ルールが存在する場合の挙動定義・警告・文書化) を設計します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#ポリシー強制の抜け穴とバイパス)、[Q-015](261213-broad-review-discussion.md#q-015-ssrf-保護と-forward-および-remotedns-制限の扱い)

## BL-003 --confirm 承認待ちから実行間の TOCTOU 窓対策

### 概要と問題点

- **現状の事象**: `checkPolicy` でパス検証を行ってから `--confirm` のユーザー応答待ち (Elicitation / 確認トークン再送信) を経て実際のファイル変更を実行するまでに時間差 (TOCTOU 窓) があり、その間にファイルやシンボリック リンクが差し替わった場合でも、特に [edit.go](../../../internal/tools/edit.go) の `in.prepared` キャッシュのように検証済み前提で書き込みが行われます。
- **本来あるべき姿**: `--confirm` 承認後に実行を再開する際、パス・シンボリック リンク・ファイル状態 (inode / mtime / 内容ハッシュ等) を再検証し、承認時点と対象が変わっていれば安全に拒否すること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#ポリシー強制の抜け穴とバイパス)、[Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針))
- **今回の見送り理由**: 段階 1 (PR #278) では `--confirm` のワンタイムノンス化・TTL・`approve` 欠落時 fail-closed を先行修正し、全破壊系ツールを横断する承認後再検証と `in.prepared` の再設計は独立課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration15` ([261215-backlog-iteration15-overview.md](../past/261215-backlog-iteration15-overview.md)、[261215-backlog-iteration15-design.md](../past/261215-backlog-iteration15-design.md)) にて PR #300 (`01e846c`) で実装・マージ済み。`--confirm` の確認状態の署名に対象の状態 (有無・種類・同一性・通常ファイルとリンクのサイズと更新時刻・リンク先) を含め、承認待ちの間に変わった対象を拒否する。確認の有無にかかわらず、書き込み・削除・移動など操作の直前に対象の同一性を確認する (Unix は `O_NOFOLLOW` +`Fstat`、Windows はハンドル)。親ディレクトリの付け替えと照合からシステム コールまでの隙間は制限として文書化。日英ドキュメントと埋め込みヘルプを更新し、ローカル `make check` および CI 全 14 ジョブ通過済み。

### 影響範囲とリスク

- **影響対象**: `internal/tools/policy.go`、`internal/tools/edit.go`、`internal/tools/files.go`、`internal/tools/fsops.go`
- **放置した場合のリスク**: ユーザーが承認操作を行う間に別プロセスやシンボリック リンク差し替えで対象が入れ替わった場合、承認時の想定とは異なるファイルへ書き込み・削除が行われる恐れがあります。

### 推奨される対応策

- **恒久対応案**: 確認承認後に `CheckWrite` / `CheckWriteEntry` を再実行し、`fs_edit` の `in.prepared` キャッシュについては承認時点のファイル ハッシュ・inode と一致することを再確認 (またはオープン済み記述子 / `O_NOFOLLOW` ベースでの置換) する仕組みを導入します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#ポリシー強制の抜け穴とバイパス)、[Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針)

## BL-004 exec_run と job_start の同時実行数・アクティブ ジョブ数上限

### 概要と問題点

- **現状の事象**: `exec_run` および `job_start` ([jobs.go](../../../internal/jobs/jobs.go)) に同時実行数やアクティブ ジョブ数の上限がなく、エージェントの誤動作や大量並列呼び出しによって無制限に子プロセスが起動されます。
- **本来あるべき姿**: ターゲット起動オプション (`--max-jobs` / `--max-concurrent-exec` 等) により同時実行数・アクティブ ジョブ数の上限を設定・強制できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として次案件以降でリソース保護全般をまとめて設計・実装するため。
- **継続作業での経緯と対処**: 2026-12-14 の継続案件 `261214-backlog-iteration14` ([261214-backlog-iteration14-overview.md](../past/261214-backlog-iteration14-overview.md)、[261214-backlog-iteration14-design.md](../past/261214-backlog-iteration14-design.md)) にて PR #290 (`5bbfe5b`) で実装・マージ済み。`--max-jobs` (既定 32、実行中の `job_start` ジョブ数。PTY を含み終了済みは数えない) と `--max-exec` (既定 16、実行中の `exec_run`・`exec_sudo` 呼び出し数) を追加 (`0` で無制限)。ジョブの枠はプロセス起動前にマネージャーのロック下で確保し、上限到達時は待たずに実行中ジョブの一覧と `job_stop` の案内を含むエラーを返す。日英ドキュメントと埋め込みヘルプを更新し、ローカル `make check` および CI 全 14 ジョブ通過済み。

### 影響範囲とリスク

- **影響対象**: `internal/jobs/`、`internal/tools/exec.go`、`internal/config/`、`cmd/backscratcher/`
- **放置した場合のリスク**: 多数の並列コマンドや終了しないバックグラウンド ジョブにより、本番ターゲットの CPU・メモリ・PID 上限を枯渇させる恐れがあります。

### 推奨される対応策

- **恒久対応案**: アクティブ ジョブ数と同時 `exec_run` 実行数に対するセマフォおよび設定可能な上限オプションを追加し、上限超過時は既存ジョブの一覧や終了案内を添えた明確なエラーを返します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-005 Job.Write タイムアウト後の stdinMu 占有解消

### 概要と問題点

- **現状の事象**: [jobs.go](../../../internal/jobs/jobs.go) で `Job.Write` が 10 秒でタイムアウトした際、標準入力へ書き込み中のバックグラウンド ゴルーチンが `stdinMu` を握り続けるため、後続の `job_write` や `CloseStdin`・終了処理がブロック・詰まりを起こす懸念があります。
- **本来あるべき姿**: 書き込みタイムアウト後もデッドロックやロック占有による後続操作不能を引き起こさず、状態検知や安全なパイプ クローズができること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度としてジョブ管理・リソース保護の改善案件へ切り出したため。
- **継続作業での経緯と対処**: 2026-12-14 の継続案件 `261214-backlog-iteration14` ([261214-backlog-iteration14-overview.md](../past/261214-backlog-iteration14-overview.md)、[261214-backlog-iteration14-design.md](../past/261214-backlog-iteration14-design.md)) にて PR #290 (`5bbfe5b`) で実装・マージ済み。標準入力のロックを書き込み中に保持しない構造へ改め、書き込み中の後続入力は即時エラー、書き込み中の `close` は EOF を予約、`job_stop` とジョブ終了は書き込みを待たずに標準入力を閉じる (PTY 入力は EOF を書かずに手放す)。日英ドキュメントと埋め込みヘルプを更新し、ローカル `make check` および CI 全 14 ジョブ通過済み。 その後、`job_start` の初期入力直後の `job_write` が誤って即時エラーになる回帰が判明したため、同案件で後続入力を「呼び出しの待ち時間内に前の書き込みが終わらない場合のみエラー」へ変更し、PR #297 (`6817954`) でマージ済み (CI 全 14 ジョブ通過)。

### 影響範囲とリスク

- **影響対象**: `internal/jobs/jobs.go`
- **放置した場合のリスク**: 子プロセスが標準入力を読まない状態でタイムアウトが発生すると、ジョブへの後続入力・EOF 送信・クリーンアップが停滞し、ゴルーチンリークの原因になります。

### 推奨される対応策

- **恒久対応案**: 書き込み専用ワーカー チャネルまたは非ブロッキング / デッド ライン付きパイプ制御へ見直し、`CloseStdin` やジョブ停止時に `stdinMu` を待たずに確実にパイプを閉じて書き込みゴルーチンを解放します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-006 job_read の 50ms 全文コピー ポーリングのイベント駆動化

### 概要と問題点

- **現状の事象**: [exec.go](../../../internal/tools/exec.go) の `job_read` (`wait_sec` + `until` / `idle_ms`) が 50ms ごとにリング バッファー全体 (最大 512 KiB) をコピーし、UTF-8 検証・ANSI 除去・正規表現マッチを繰り返しており、長時間待機時や複数ジョブ監視時に CPU・メモリ負荷が高くなります。
- **本来あるべき姿**: リング バッファーへの新規出力到着またはジョブ終了をイベント通知で待機し、出力が変化した時のみ必要範囲を評価すること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度としてジョブ管理・リソース保護の改善案件へ切り出したため。
- **継続作業での経緯と対処**: 2026-12-14 の継続案件 `261214-backlog-iteration14` ([261214-backlog-iteration14-overview.md](../past/261214-backlog-iteration14-overview.md)、[261214-backlog-iteration14-design.md](../past/261214-backlog-iteration14-design.md)) にて PR #290 (`5bbfe5b`) で実装・マージ済み。`job_read` の待機を 50 ms ポーリングから出力到着通知 (`Job.OutputArrived`・`Ring.Changed`) による待機へ改め、出力継続中の判定を最大 50 ms に 1 回へ集約し、`until` を新着分と直前 64 KiB に限って照合。日英ドキュメントと埋め込みヘルプを更新し、ローカル `make check` および CI 全 14 ジョブ通過済み。

### 影響範囲とリスク

- **影響対象**: `internal/jobs/`、`internal/tools/exec.go`
- **放置した場合のリスク**: 512 KiB に近い出力を持つジョブで `until` 待機を繰り返すと、秒間 10 MiB 規模の不要なメモリ コピーと正規表現走査が発生し、低スペックな本番ターゲットへ負荷を与えます。

### 推奨される対応策

- **恒久対応案**: `Ring` の書き込み時にブロードキャスト通知 (`chan struct{}` 差し替え等) を発行し、`job_read` は新規データ到着・終了・タイムアウト・キャンセルを `select` でイベント駆動待機しつつ増分チェックを行います。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-007 Windows --remote-dns-configure 異常終了時の NRPT 残留対策

### 概要と問題点

- **現状の事象**: Windows の `--remote-dns-configure` ([osconfig_windows.go](../../../internal/remotedns/osconfig_windows.go)) はホスト全体へ揮発性 NRPT ルール (`.` → `127.0.0.1:53`) を設定するため、`TerminateProcess` やクラッシュ等の異常終了で終了処理が走らないと、再起動または次回起動までホスト全体の DNS 解決が不能になります。
- **本来あるべき姿**: 異常終了時でも NRPT ルールが自動掃除されるか、即座に復旧できる明示的な回復手段を備えること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として Windows 実機検証を含めた独立設計を行うため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration16` ([261215-backlog-iteration16-overview.md](../past/261215-backlog-iteration16-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration16-discussion.md#q-001-本案件の対象範囲))。見張りのプロセスと手動の掃除サブコマンド (`backscratcher remote-dns cleanup`) で回復する方針に決定 ([LADR-005](../past/261215-backlog-iteration16-lightadr.md#ladr-005-bl-007-異常終了時の名前解決の設定の回復)、[最終仕様](../past/261215-backlog-iteration16-design.md))。PR #303 (`211b349`) で実装・マージ済み。

### 影響範囲とリスク

- **影響対象**: `internal/remotedns/osconfig_windows.go`、`cmd/backscratcher/`
- **放置した場合のリスク**: Windows ターゲット側でプロセス強制終了が起きた際、OS 全体の名前解決が停止し、管理者が手動でレジストリ・NRPT 復旧を行う必要が生じます。

### 推奨される対応策

- **恒久対応案**: 親プロセスの終了を監視して NRPT ルールを削除する軽量監視プロセス (または Job Object 連携) の導入と、残留ルールを安全に除去する明示的クリーンアップ コマンドの提供を検討します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-008 internal/channel MaxStreams の種別別予約枠導入

### 概要と問題点

- **現状の事象**: `internal/channel` の同時ストリーム上限 (`MaxStreams = 64`) を `KindDNS`・`KindProxy`・`KindForward`・`KindTransfer` が単一プールで奪い合っており、プロキシやポート転送、ファイル転送が高負荷になると DNS 解決ストリームが開けなくなります。
- **本来あるべき姿**: DNS などの制御・低遅延ストリーム向けに種別別の予約枠 (または上限配分) を設け、高負荷転送や大量プロキシ接続時でも DNS 解決が飢餓しないこと。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として `clientproxy` / `channel` 改善案件で設計するため。
- **継続作業での経緯と対処**: 2026-12-14 の継続案件 `261214-backlog-iteration13` ([261214-backlog-iteration13-design.md](../past/261214-backlog-iteration13-design.md)) にて PR #286 (`3627397`)・PR #288 (`da1ed70`) で実装・マージ済み。`MaxStreams = 64`、`ReservedDNSStreams = 8` (`MaxNonDNSStreams = 56`)、`MaxTransferStreams = 16` を発信側・着信側の双方および `clientproxy` / `forward` リスナー側 (`NewLimiterMax`) で一貫強制。飽和時クローズ直後の即時再オープン競合対策 (`writer()` の `close` 先行保証 + `s.buffered == 0` 同期解放 + `TestCloseAndImmediateReopenAtTransferLimit`) も含め、ローカル `make check` (`-race` 含む) および CI 全 14 ジョブ通過済み。

### 影響範囲とリスク

- **影響対象**: `internal/channel/`、`internal/clientproxy/`、`internal/remotedns/`
- **放置した場合のリスク**: 大量の同時 HTTP 接続やポート転送中に `remote-dns` のクエリがストリーム上限で拒否され、ターゲット上の全通信の名前解決が失敗します。

### 推奨される対応策

- **恒久対応案**: `channel.Limiter` にストリーム種別ごとの予約枠 (例: `KindDNS` 用の最低保証枠) と種別別上限を導入し、他種別の飽和時でも DNS ストリームが必ず確保されるようにします。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-009 sshpass の SSH_ASKPASS 呼び出し元親プロセス検証

### 概要と問題点

- **現状の事象**: [askpass.go](../../../internal/sshpass/askpass.go) は Windows DPAPI 保護を含め、呼び出し元の親プロセスが `ssh` であるか検証せずに復号済みパスワードを標準出力へ返します。
- **本来あるべき姿**: `SSH_ASKPASS` ヘルパーとして起動された際に、親プロセスが正規の `ssh` 実行ファイルであることを検証し、ローカルでコマンド実行できる同一ユーザー内の別プロセス (AI エージェント等) によるパスワード抽出を抑止すること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針))
- **今回の見送り理由**: P2 優先度として OS ごとの親プロセス実行パス検証を `sshpass` 強化案件で独立設計するため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration15` ([261215-backlog-iteration15-overview.md](../past/261215-backlog-iteration15-overview.md)、[261215-backlog-iteration15-design.md](../past/261215-backlog-iteration15-design.md)) にて PR #300 (`01e846c`) で実装・マージ済み。`ssh-askpass` は保存済みパスワードを返す前に、ヘルパーの直接の親プロセスの実行ファイルの完全なパス (Linux `/proc/<pid>/exe`、macOS `kern.procargs2`、Windows `QueryFullProcessImageName`) を確認し、名前が `ssh`/`ssh.exe` で backscratcher 自身でないときだけ返す。失敗時は理由を標準エラーに出し、以前のヘルパーまたは端末へ渡す。最終仕様の「最も外側の `ssh.exe` を判定」は Windows の VS Code 向けラッパーで失敗するため、実装時に直接の親へ修正した。日英ドキュメントと埋め込みヘルプを更新し、ローカル `make check` および CI 全 14 ジョブ通過済み。

### 影響範囲とリスク

- **影響対象**: `internal/sshpass/askpass.go`
- **放置した場合のリスク**: 同一ユーザー権限で動作する任意プロセスが `backscratcher ssh-askpass` を直接呼び出すだけで、保存済み SSH パスワードを平文抽出できます。

### 推奨される対応策

- **恒久対応案**: `askpass.Serve()` で親 PID の実行ファイル パス・プロセス名 (Linux `/proc/<ppid>/exe`、macOS `proc_pidpath` / `ps`、Windows `QueryFullProcessImageName`) および期待される環境変数・一時トークンを照合し、非 `ssh` 呼び出しを拒否します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#認証情報管理の強化ポイント)、[Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針)

## BL-010 sshpass の Linux / macOS 平文保存解消 (OS キーリング対応)

### 概要と問題点

- **現状の事象**: Linux / macOS では [protect_other.go](../../../internal/sshpass/protect_other.go) が SSH パスワードをファイル システム上へ平文のまま保存しています (ファイル権限保護のみ)。
- **本来あるべき姿**: `CGO_ENABLED=0` の単一バイナリ規約を維持したまま、macOS Keychain や Linux Secret Service 等と連携して OS キーリングでパスワードを暗号保護できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針))
- **今回の見送り理由**: P2 優先度であり、ヘッドレス環境でのフォールバックを含め非 CGO での各 OS キーリング連携設計が必要なため。
- **継続作業での経緯と対処**: 対応不要。継続案件 `261216-backlog-iteration22` の [Q-004](../past/261216-backlog-iteration22-discussion.md#q-004-bl-010-ssh-のパスワードの保存先) で、利用者だけが読める権限のファイルでの保存で一定の安全が保たれているとして、今の保存のまま運用すると決定 ([LADR-005](../past/261216-backlog-iteration22-lightadr.md#ladr-005-bl-010-ssh-のパスワードの保存先))。

### 影響範囲とリスク

- **影響対象**: `internal/sshpass/`
- **放置した場合のリスク**: ファイル読取脆弱性やバックアップ流出、同一ユーザー権限からの読み取りによって保存済み SSH パスワードが平文で漏洩します。

### 推奨される対応策

- **恒久対応案**: macOS の `security` CLI、Linux の `secret-tool` / D-Bus Secret Service 等を非 CGO で利用するバックエンドを追加し、利用不能なヘッドレス環境では明示警告付きフォールバックまたは拒否オプションを提供します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#認証情報管理の強化ポイント)、[Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針)

## BL-011 クライアント側 (bridge / session) の構造化監査ログ

### 概要と問題点

- **現状の事象**: 構造化監査ログはターゲット側のみに存在し、`bridge` / `session` 側に監査ログ機能がありません (`transfer_*` / `proxy_rules_update` / `forward_open` 等のクライアント側操作やターゲット側改ざんから隔離された証跡がローカルに残らない)。
- **本来あるべき姿**: ターゲット側の権限から隔離されたクライアント側でも、ツール呼び出しと転送・プロキシ・ポート転送操作を JSON Lines 形式で記録できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-010](261213-broad-review-discussion.md#q-010-監査ログ強化の採用範囲))
- **今回の見送り理由**: P2 優先度として、ターゲット側監査ログ強化 (PR #279 で完了) と分離して別途オプション・出力先設計を行うため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration22` ([261216-backlog-iteration22-overview.md](../past/261216-backlog-iteration22-overview.md)) で対処 (`261216-backlog-iteration22`、[LADR-006](../past/261216-backlog-iteration22-lightadr.md#ladr-006-bl-011-クライアント側の監査ログ)、[最終仕様](../past/261216-backlog-iteration22-design.md))。PR #325 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/`、`internal/session/`、`internal/audit/`、`cmd/backscratcher/`
- **放置した場合のリスク**: ターゲット側ユーザー権限で監査ログが改ざん・削除された場合や、ターゲット未到達のローカル操作履歴を追跡できません。

### 推奨される対応策

- **恒久対応案**: `bridge` / `session` に `--log-file`・`--log-max-bytes` 相当のオプションを追加し、`internal/audit` を共有してターゲット側と同一形式でローカル監査ログを出力します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#監査ログ-internalaudit-の実用性ギャップ)、[Q-010](261213-broad-review-discussion.md#q-010-監査ログ強化の採用範囲)

## BL-012 接続キープ アライブ (チャネル ping によるハーフ オープン検知)

### 概要と問題点

- **現状の事象**: 無通信時のアプリケーション層キープ アライブ (ping / pong) がなく、NAT アイドル切断や経路断によるハーフ オープン状態を次回ツール呼び出しまで検知できません ([bridge.go](../../../internal/bridge/bridge.go)、[start.go](../../../internal/session/start.go))。
- **本来あるべき姿**: `internal/channel` 上で定期 ping / pong フレームを送受信し、応答途絶時に速やかに切断を検知・通知できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として接続レジリエンス案件で設計・実装するため。
- **継続作業での経緯と対処**: 2026-12-14 の継続案件 `261214-backlog-iteration13` ([261214-backlog-iteration13-design.md](../past/261214-backlog-iteration13-design.md)) にて PR #286 (`3627397`) で実装・マージ済み。`bridge` / `session start` へ `--keepalive` (既定 `30s`、`0` で無効)・`--keepalive-timeout` (既定 `30s`) を追加し、`framePing`/`framePong` による無通信ハーフ オープン検知 (単調増加受信カウンター `recvCount` 採用、`inFlightLimit` バイパス) を実装。ローカル `make check` (`-race` 含む) および CI 全 14 ジョブ通過済み。

### 影響範囲とリスク

- **影響対象**: `internal/channel/`、`internal/bridge/`、`internal/session/`
- **放置した場合のリスク**: ファイアウォールや NAT による無通信切断に気付かず、ポート転送や調査コマンドが長時間ハングします。

### 推奨される対応策

- **恒久対応案**: `internal/channel` に定期 ping / pong 制御メッセージとタイムアウト設定を追加し、無通信維持およびハーフ オープンの即時検知を実現します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-013 SSH 切断時の任意自動再接続とセッション設定再適用

### 概要と問題点

- **現状の事象**: SSH 切断時に `bridge` / `session` は終了コード `4` で即座に終了し、`env_init`・`forward_open`・`proxy_rules_update` 等のセッション状態がすべて失われます ([bridge.go](../../../internal/bridge/bridge.go)、[start.go](../../../internal/session/start.go))。
- **本来あるべき姿**: オプトインの自動再接続オプションにより指数バックオフで再接続し、静的なポート転送・プロキシ規則・環境初期化等を可能な範囲で自動復旧できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として接続レジリエンス案件で状態再適用の安全境界を含めて設計するため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration22` ([261216-backlog-iteration22-overview.md](../past/261216-backlog-iteration22-overview.md)) で対処 (`261216-backlog-iteration22`、[LADR-007](../past/261216-backlog-iteration22-lightadr.md#ladr-007-bl-013-ssh-の切断時の再接続)、[最終仕様](../past/261216-backlog-iteration22-design.md))。PR #325 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/`、`internal/session/`、`internal/forward/`、`internal/clientproxy/`
- **放置した場合のリスク**: 不安定な回線や VPN 再接続のたびに調査セッションとポート転送を手動で組み直す必要があります。

### 推奨される対応策

- **恒久対応案**: 任意の `--reconnect` オプションと指数バックオフを導入し、再接続時に起動時設定 (`forward`・`proxy`・`--init-command`) を再適用しつつ、稼働中だったジョブの喪失を明確に通知します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-014 clientproxy の平文 HTTP Keep-Alive 対応

### 概要と問題点

- **現状の事象**: [gateway.go](../../../internal/clientproxy/gateway.go) の平文 HTTP プロキシ転送で `DisableKeepAlives: true` が固定されており、1 リクエストごとに新規チャネル ストリームを消費・破棄しています。
- **本来あるべき姿**: 平文 HTTP 通信でも適切に Keep-Alive コネクションを再利用し、ストリーム消費と接続オーバーヘッドを抑えられること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として `clientproxy` 改善案件へ切り出したため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration16` ([261215-backlog-iteration16-overview.md](../past/261215-backlog-iteration16-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration16-discussion.md#q-001-本案件の対象範囲))。`bridge` へのストリームと宛先への接続の両方を再利用し、検査と記録は要求ごとに行う方針に決定 ([LADR-007](../past/261215-backlog-iteration16-lightadr.md#ladr-007-bl-014-平文-http-の接続の再利用)、[最終仕様](../past/261215-backlog-iteration16-design.md))。PR #303 (`211b349`) で実装・マージ済み。

### 影響範囲とリスク

- **影響対象**: `internal/clientproxy/gateway.go`
- **放置した場合のリスク**: パッケージ取得や多数の小規模 HTTP API 呼び出しでストリーム開閉が多発し、スループット低下と `MaxStreams` 枯渇を招きます。

### 推奨される対応策

- **恒久対応案**: `http.Transport` のプール管理とアイドル接続上限・タイムアウトを適切に設定して平文 HTTP の Keep-Alive を有効化し、プロキシ規則変更 (`proxy_rules_update`) 時に既存アイドル接続を確実に閉じる設計とします。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-015 clientproxy のアイドル タイムアウト設定可能化

### 概要と問題点

- **現状の事象**: [gateway.go](../../../internal/clientproxy/gateway.go) のトンネル・プロキシ接続アイドル タイムアウトが 5 分固定となっており、長時間無出力が続く SSE / LLM ストリーミング応答や大型ビルド通信が途中で切断されます。
- **本来あるべき姿**: 運用用途に応じてアイドル タイムアウトをフラグで調整 (または延長) できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として `clientproxy` 改善案件へ切り出したため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration16` ([261215-backlog-iteration16-overview.md](../past/261215-backlog-iteration16-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration16-discussion.md#q-001-本案件の対象範囲))。`bridge` の `--proxy-idle-timeout` (既定 5 分、`0` で無効) を target 側へも伝える方針に決定 ([LADR-006](../past/261215-backlog-iteration16-lightadr.md#ladr-006-bl-015-クライアント-プロキシのアイドル-タイムアウトの設定)、[最終仕様](../past/261215-backlog-iteration16-design.md))。PR #303 (`211b349`) で実装・マージ済み。

### 影響範囲とリスク

- **影響対象**: `internal/clientproxy/`、`internal/bridge/`、`cmd/backscratcher/`
- **放置した場合のリスク**: リモート側で稼働するコーディング エージェントや長時間 HTTP 応答が 5 分の思考時間・待機時間で強制切断されます。

### 推奨される対応策

- **恒久対応案**: `--proxy-idle-timeout` オプション (既定 5m、0 で無効化等) を追加し、日英ドキュメントへ反映します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-016 Linux remote-dns (LD_PRELOAD) 非適用環境への緩和策検討

### 概要と問題点

- **現状の事象**: Linux の `remote-dns` は glibc 動的リンク向け `LD_PRELOAD` アダプターに依存しており、musl (Alpine)・静的リンク バイナリ・pure-Go リゾルバー (`GODEBUG=netdns=go`)・Node.js `dns.resolve*`・setuid バイナリでは名前解決が素通りします。
- **本来あるべき姿**: 非適用プロセスを運用者が事前検知できる診断・案内、または非特権・特権それぞれの環境で利用可能な代替解決経路の選択肢が整備されていること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題))
- **今回の見送り理由**: OS・libc・ランタイムの制約に起因する構造的課題であり、単独の調査・設計案件として扱う必要があるため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration23` ([261216-backlog-iteration23-overview.md](../past/261216-backlog-iteration23-overview.md)) で対処 (`261216-backlog-iteration23`、[LADR-005](../past/261216-backlog-iteration23-lightadr.md#ladr-005-bl-016-remote-dns-が効かない-linux-の環境への対策)、[最終仕様](../past/261216-backlog-iteration23-design.md))。PR #331 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/remotedns/`、`cmd/dns-lib/`、`docs/ja/remote-dns.md`、`docs/en/remote-dns.md`
- **放置した場合のリスク**: Alpine コンテナーや静的リンク CLI、Node.js アプリケーションで意図せずリモート側 DNS が参照されたり名前解決に失敗したりします。

### 推奨される対応策

- **恒久対応案**: Go (`GODEBUG=netdns=cgo`) や Node.js 向けの環境設定補助、root 権限環境での `/etc/resolv.conf` / ローカル DNS フォワーダー連携オプション、および musl 向けビルド・制約検知の整理を検討します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#信頼性パフォーマンスアーキテクチャの課題)

## BL-017 構造化データ (JSON / YAML / INI / CSV) クエリ・抽出ツール

### 概要と問題点

- **現状の事象**: `--read-only` / `--tools -exec` 環境で大規模な設定ファイルや JSONL ログから特定キーや条件一致レコードだけを抽出する手段がなく、64 KiB の出力上限下では `fs_read` と `search_grep` だけで構造化データを調査する負荷が高い状態です。
- **本来あるべき姿**: JSON / JSONL / YAML / INI / CSV を読み取り専用でパースし、パス式・フィルタ・投影で必要な部分だけをコンパクトに返却できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否))
- **今回の見送り理由**: Q-009 で今回対象外 (未選択) となったため。また外部依存を増やさない範囲でのクエリ文法・対応形式の独立設計が必要なため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration21` ([261216-backlog-iteration21-overview.md](../past/261216-backlog-iteration21-overview.md)) で対処 (`261216-backlog-iteration21`、[LADR-008](../past/261216-backlog-iteration21-lightadr.md#ladr-008-bl-017-構造化データの照会)、[最終仕様](../past/261216-backlog-iteration21-design.md))。PR #322 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/`、`docs/ja/tools.md`、`docs/en/tools.md`
- **放置した場合のリスク**: `--read-only` 環境での Kubernetes マニフェスト、大規模 JSON 設定、JSONL アプリケーション ログの調査に大量のトークンと往復回数が必要になります。

### 推奨される対応策

- **恒久対応案**: Go 標準ライブラリ (`encoding/json`・`encoding/csv`) を基盤とした軽量な読み取り専用構造化クエリ ツールを設計し、YAML / INI の対応要否と依存方針を別案件で合意します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)、[Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否)

## BL-018 SQLite データベース読み取り専用クエリ・スキーマ調査ツール

### 概要と問題点

- **現状の事象**: ターゲット上の SQLite データベース ファイル (アプリ状態 DB 等) を `--read-only` / `--tools -exec` 環境でスキーマ確認・読み取り専用照会する手段がありません。
- **本来あるべき姿**: `CGO_ENABLED=0` を維持したまま (または既存環境に応じた安全な手段で) SQLite ファイルのテーブル一覧・スキーマ確認・読み取り専用 `SELECT` が行えること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否))
- **今回の見送り理由**: Q-009 で今回対象外となったため。Pure Go SQLite ドライバー導入はバイナリ サイズ・外部依存方針に大きく影響するため独立検討が必要なため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration21` ([261216-backlog-iteration21-overview.md](../past/261216-backlog-iteration21-overview.md)) で対処 (`261216-backlog-iteration21`、[LADR-009](../past/261216-backlog-iteration21-lightadr.md#ladr-009-bl-018-sqlite-の照会)、[最終仕様](../past/261216-backlog-iteration21-design.md))。PR #322 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/`、`go.mod`
- **放置した場合のリスク**: SQLite を用いるアプリやエージェント状態の調査時にファイルをローカルへ `transfer_pull` して別途検査する手間が生じます。

### 推奨される対応策

- **恒久対応案**: バイナリ サイズ増分とライセンス・脆弱性保守コストを評価したうえで、Pure Go SQLite リーダー採用またはローカル側転送解析ワークフローの整備を判断します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)、[Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否)

## BL-019 システム メトリクス: CPU 使用率内訳 (user/sys/iowait/steal) 取得

### 概要と問題点

- **現状の事象**: 段階 3 (PR #280) で `sys_get_info` にメモリ・ロード アベレージ・Uptime・cgroup メモリ上限を追加しましたが、CPU 使用率の内訳 (`user` / `system` / `iowait` / `steal` / `idle`) は取得できません。
- **本来あるべき姿**: 障害調査時に CPU 律速・I/O 待ち (`iowait`)・仮想化ホスト競合 (`steal`) を `--read-only` 環境から即座に切り分けられること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)、[Q-008](261213-broad-review-discussion.md#q-008-既存調査ツールの情報拡充と上限統一))
- **今回の見送り理由**: CPU 使用率の算出には短時間の 2 点サンプリング (例: 200ms〜500ms 待機) が必要であり、即時応答を前提とする `sys_get_info` の既定動作から切り離して設計する必要があるため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration17` ([261215-backlog-iteration17-overview.md](../past/261215-backlog-iteration17-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration17-discussion.md#q-001-本案件の対象範囲))。`sys_get_info` の `sample_ms` で `cpu_usage` を返す方針に決定 ([LADR-005](../past/261215-backlog-iteration17-lightadr.md#ladr-005-bl-019bl-029-瞬間の-cpu-使用率の取得)、[最終仕様](../past/261215-backlog-iteration17-design.md))。PR #306 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/system.go`、`internal/tools/sysinfo_linux.go`、`internal/tools/sysinfo_windows.go`
- **放置した場合のリスク**: ロード アベレージが高い原因が CPU 飽和かディスク I/O 待ち (`iowait`) かハイパーバイザー競合 (`steal`) かを専用ツール単体で判別できません。

### 推奨される対応策

- **恒久対応案**: Linux `/proc/stat` および Windows `GetSystemTimes` の 2 点サンプリングをオプトイン引数 (例: `sample_ms`) または専用メトリクス ツールとして追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)

## BL-020 システム メトリクス: cgroup OOM 履歴と CPU / PIDs 上限取得

### 概要と問題点

- **現状の事象**: 段階 3 (PR #280) で `sys_get_info` に `cgroup_memory_limit_bytes` を追加しましたが、cgroup の現在メモリ使用量、OOM イベント回数 (`memory.events` の `oom` / `oom_kill`)、CPU クォータ (`cpu.max`)、PIDs 上限 (`pids.max` / `pids.current`) は取得できません。
- **本来あるべき姿**: コンテナー環境で OOMKill や CPU スロットリング・PID 上限到達の有無を即座に把握できること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ))
- **今回の見送り理由**: 段階 3 では `sys_get_info` の基本メトリクス拡張に絞り、cgroup v1 / v2 全般のイベント・クォータ解析は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration17` ([261215-backlog-iteration17-overview.md](../past/261215-backlog-iteration17-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration17-discussion.md#q-001-本案件の対象範囲))。`sys_get_info` に `cgroup` オブジェクトを追加し、v2・v1・hybrid を読む方針に決定 ([LADR-007](../past/261215-backlog-iteration17-lightadr.md#ladr-007-bl-020-cgroup-の情報)、[最終仕様](../past/261215-backlog-iteration17-design.md))。PR #306 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/sysinfo_linux.go`、`internal/tools/system.go`
- **放置した場合のリスク**: コンテナー内でプロセスが突然終了・低速化した際、cgroup 起因の OOMKill や CPU スロットリングを専用ツールから直接確認できません。

### 推奨される対応策

- **恒久対応案**: Linux cgroup v2 (`/sys/fs/cgroup/{memory.current,memory.events,cpu.max,cpu.stat,pids.current,pids.max}`) および v1 相当ファイルを構造化して返す `cgroup` 構造体を追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)

## BL-021 システム メトリクス: ディスク I/O 統計取得

### 概要と問題点

- **現状の事象**: `disk_list` は容量・inode・マウント属性を返しますが、ブロック デバイスごとの読み書き回数・転送バイト数・I/O 待機時間等のディスク I/O 統計を取得する機能がありません。
- **本来あるべき姿**: ストレージ負荷や I/O ボトルネックを `--read-only` 環境から確認できること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ))
- **今回の見送り理由**: 段階 3 では `disk_list` の容量・inode・`ro/rw` 拡充を優先し、デバイス I/O 統計は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration17` ([261215-backlog-iteration17-overview.md](../past/261215-backlog-iteration17-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration17-discussion.md#q-001-本案件の対象範囲))。`disk_list` の `io_stats` と `sample_ms` でデバイスごとの累積値と速度を返す方針に決定 ([LADR-006](../past/261215-backlog-iteration17-lightadr.md#ladr-006-bl-021-ディスク-io-統計)、[最終仕様](../past/261215-backlog-iteration17-design.md))。PR #306 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/admin.go`、`internal/tools/admin_linux.go`、`internal/tools/admin_windows.go`
- **放置した場合のリスク**: ディスク飽和や特定デバイスの遅延切り分けを `exec_run` (`iostat` 等) なしで実施できません。

### 推奨される対応策

- **恒久対応案**: Linux `/proc/diskstats` (および必要に応じた Windows パフォーマンス情報) を読み取るオプションまたは専用フィールドを追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)

## BL-022 ディレクトリ別容量集計ツール (du 相当)

### 概要と問題点

- **現状の事象**: ディスク逼迫時にどのサブディレクトリが容量を消費しているかを `--read-only` / `--tools -exec` 環境で集計する手段 (`du -sh` 相当) がなく、`fs_list` を再帰的に手動呼び出しするしかありません。
- **本来あるべき姿**: 指定ディレクトリ配下の容量を階層深さ指定・上位 N 件ソート・進捗通知付きで安全に集計できる読み取り専用ツールを備えること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ))
- **今回の見送り理由**: 本案件では `disk_list` 拡張と新規 7 ツールを優先し、`du` 相当の集計ツールは後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration19` ([261215-backlog-iteration19-overview.md](../past/261215-backlog-iteration19-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration19-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration19-design.md) で決定。 PR #314 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/`、`internal/fswalk/`
- **放置した場合のリスク**: ディスク使用率 100% の障害初動で、`--read-only` 環境から容量消費元ディレクトリを特定するのに多数のツール呼び出しと時間を要します。

### 推奨される対応策

- **恒久対応案**: `fs_disk_usage` (`files` グループ・読み取り専用) を新設し、`max_depth`・`top_n`・`exclude`・同一ファイル システム限定 (`one_file_system`)・`notifications/progress`・`CheckRead` を備えます。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)

## BL-023 ログ・アーカイブ ツールの追加圧縮形式 (.zst / .bz2 / .xz) 対応

### 概要と問題点

- **現状の事象**: 段階 3 (PR #280) で追加した `log_read_file`・`archive_list`・`archive_read` は Go 標準ライブラリのみによる `.gz` / `.tar` / `.tar.gz` / `.zip` に対応しており、モダン Linux のローテーション ログやパッケージで使われる `.zst`・`.bz2`・`.xz` には未対応です。
- **本来あるべき姿**: `.bz2` (Go 標準 `compress/bzip2`) や、依存方針と合意した `.zst` / `.xz` 形式のログ・アーカイブも展開せず安全に閲覧・検索できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-016](261213-broad-review-discussion.md#q-016-ログおよびアーカイブと差分ツールの-api-構成と対応形式))
- **今回の見送り理由**: 本案件では外部依存追加ゼロの原則で Go 標準ライブラリの `.gz` / `.tar` / `.tar.gz` / `.zip` に絞ったため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration19` ([261215-backlog-iteration19-overview.md](../past/261215-backlog-iteration19-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration19-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration19-design.md) で決定。 PR #314 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/log_file.go`、`internal/tools/archive.go`、`go.mod` (`.zst`/`.xz` の場合)
- **放置した場合のリスク**: `zstd` 圧縮が既定のディストリビューション (systemd / logrotate の `.zst` 化環境等) で圧縮ログや `.tar.xz` / `.tar.zst` を直接調査できません。

### 推奨される対応策

- **恒久対応案**: まず標準ライブラリの `compress/bzip2` による `.bz2` / `.tar.bz2` 対応を先行し、`.zst` / `.xz` は Pure Go ライブラリ追加の是非とバイナリ サイズ影響を評価したうえで判断します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)、[Q-016](261213-broad-review-discussion.md#q-016-ログおよびアーカイブと差分ツールの-api-構成と対応形式)

## BL-024 複数ログ ファイルの時系列マージ閲覧機能

### 概要と問題点

- **現状の事象**: `log_read_file` は複数ファイルをファイル順に走査してマッチを返すため、複数サービスやローテーション世代にまたがるログ行をタイムスタンプ順に時系列マージして追うことができません。
- **本来あるべき姿**: 複数ログ ファイルから ISO8601 / syslog 等の一般的なタイムスタンプを認識し、時系列順にマージして障害発生前後のイベント因果を追跡できること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ))
- **今回の見送り理由**: 段階 3 では平文・`.gz` ログの基本検索・tail を先行し、多様なログ時刻フォーマットの解析とマージ設計は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration19` ([261215-backlog-iteration19-overview.md](../past/261215-backlog-iteration19-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration19-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration19-design.md) で決定。 PR #314 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/log_file.go`
- **放置した場合のリスク**: フロントエンド・バックエンド・プロキシなど複数ログにまたがる障害の前後関係を手作業で突き合わせる必要があります。

### 推奨される対応策

- **恒久対応案**: `log_read_file` に任意の時系列マージ オプション (`merge_by_time` やタイムスタンプ正規表現・`since` / `until` 絞り込み) を追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)

## BL-025 ログのリアルタイム追跡 (tail -f 相当) 機能

### 概要と問題点

- **現状の事象**: `--read-only` / `--tools -exec` 環境でログ ファイルへの新規追記を一定時間待機して取得する (`tail -f` 相当、または再現操作中のログ変化追跡) 手段がありません。
- **本来あるべき姿**: 指定時間 (`wait_sec`) またはパターン一致 (`until`) までログ ファイル末尾の追記分を追跡・返却できる読み取り専用機能を備えること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ))
- **今回の見送り理由**: 段階 3 ではスナップショット型の `fs_read(tail_lines)`・`log_read_file` を先行実装し、長時間待機・ローテーション追従を伴う追跡機能は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration18` ([261215-backlog-iteration18-overview.md](../past/261215-backlog-iteration18-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration18-discussion.md#q-001-本案件の対象範囲))。`log_read_file` の `follow`・`cursor`・`wait_ms` で追記を読む方針に決定 ([LADR-005](../past/261215-backlog-iteration18-lightadr.md#ladr-005-bl-025-ログの追跡)、[最終仕様](../past/261215-backlog-iteration18-design.md))。対応中。 PR #310 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/log_file.go`、`internal/tools/files.go`
- **放置した場合のリスク**: 再現テスト中のログ出力を `--read-only` 環境でリアルタイム確認する際、繰り返し `fs_read` を手動ポーリングする必要があります。

### 推奨される対応策

- **恒久対応案**: `log_read_file` (または `fs_read`) に `follow_sec` / `until`・inode 変化検知によるローテーション追従・`notifications/progress` 通知を組み合わせた安全な有限時間フォロー機能を追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)

## BL-026 net_list_interfaces のエラー・ドロップ・送受信統計追加

### 概要と問題点

- **現状の事象**: `net_list_interfaces` はインターフェイス名・MAC・IP アドレス・フラグ・MTU を返しますが、送受信バイト数・パケット数・エラー数・ドロップ数の統計情報を返しません。
- **本来あるべき姿**: ネットワーク障害調査時にパケット ドロップや CRC/キャリア エラー、トラフィック偏りを `net_list_interfaces` から直接確認できること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ))
- **今回の見送り理由**: 段階 3 では `net_list_connections` / `net_get_config` の新設と `offset` ページング統一を優先したため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration18` ([261215-backlog-iteration18-overview.md](../past/261215-backlog-iteration18-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration18-discussion.md#q-001-本案件の対象範囲))。`net_list_interfaces` の累積の統計と `sample_ms` の速度の方針に決定 ([LADR-010](../past/261215-backlog-iteration18-lightadr.md#ladr-010-bl-026-インターフェイスの統計)、[最終仕様](../past/261215-backlog-iteration18-design.md))。対応中。 PR #311 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_system.go` (および OS 別統計取得ファイル)
- **放置した場合のリスク**: MTU 不一致や NIC ドロップ・エラー多発による通信不調を `--read-only` 環境から特定できません。

### 推奨される対応策

- **恒久対応案**: Linux `/proc/net/dev` (および Windows `GetIfEntry2` / `iphlpapi`) から `rx_bytes`・`tx_bytes`・`rx_errors`・`tx_errors`・`rx_dropped`・`tx_dropped` をオプトインまたは任意フィールドとして追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)

## BL-027 net_check の DNS レコード種別と指定ネーム サーバー照会

### 概要と問題点

- **現状の事象**: `net_check` の DNS 検査は OS リゾルバーによる `LookupHost` (A / AAAA) のみであり、CNAME / MX / TXT / SRV / PTR レコードの確認や、特定のネーム サーバー (`@8.8.8.8` 相当) を指定した切り分け照会ができません。
- **本来あるべき姿**: 調査用途に合わせて DNS レコード種別と照会先ネーム サーバーを指定でき、split-horizon DNS やサービス ディスカバリー (SRV / TXT) の問題を直接切り分けられること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ))
- **今回の見送り理由**: 段階 3 では `net_get_config` によるリゾルバー設定取得を優先し、`net_check` の DNS プロトコル拡張は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration18` ([261215-backlog-iteration18-overview.md](../past/261215-backlog-iteration18-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration18-discussion.md#q-001-本案件の対象範囲))。`net_check` の `dns_types`・`nameserver` の方針に決定 ([LADR-008](../past/261215-backlog-iteration18-lightadr.md#ladr-008-bl-027-dns-のレコード種別と問い合わせ先)、[最終仕様](../past/261215-backlog-iteration18-design.md))。対応中。 PR #311 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_check.go`、`internal/policy/hosts.go`
- **放置した場合のリスク**: 内部 DNS サーバー間の応答差異や CNAME / SRV / TXT 設定不備を `dig` / `nslookup` (`exec_run`) なしで調査できません。

### 推奨される対応策

- **恒久対応案**: 既存依存の `golang.org/x/net/dns/dnsmessage` と `net.Resolver` を活用し、`record_type` (`A`/`AAAA`/`CNAME`/`MX`/`TXT`/`SRV`/`PTR`) および `nameserver` 引数 (ホスト制限ポリシー適用付き) を `net_check` に追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)

## BL-028 net_check の TLS 証明書チェーン・IP SAN・暗号スイート詳細

### 概要と問題点

- **現状の事象**: `net_check` の TLS 検査はリーフ証明書の基本情報と DNS SAN を返しますが、中間証明書を含む証明書チェーン全体、IP SAN (`IPAddresses`)、ネゴシエートされた TLS バージョン・暗号スイート・ALPN は返しません。
- **本来あるべき姿**: 証明書チェーン欠落 (中間 CA 未設定)、IP 接続時の IP SAN 不一致、旧 TLS / 暗号スイート不整合を `--read-only` 環境から完全に診断できること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ))
- **今回の見送り理由**: 段階 3 では新規ネットワーク ツール 2 種を優先し、`net_check` の TLS 出力詳細化は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration18` ([261215-backlog-iteration18-overview.md](../past/261215-backlog-iteration18-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration18-discussion.md#q-001-本案件の対象範囲))。`net_check` の TLS の小さい項目を常に返し、チェーンは `tls_chain` で返す方針に決定 ([LADR-009](../past/261215-backlog-iteration18-lightadr.md#ladr-009-bl-028-tls-の詳細)、[最終仕様](../past/261215-backlog-iteration18-design.md))。対応中。 PR #311 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_check.go`
- **放置した場合のリスク**: 中間証明書不足や閉鎖環境での IP SAN ミスマッチを `openssl s_client` なしで原因特定できません。

### 推奨される対応策

- **恒久対応案**: `tls.ConnectionState` から `PeerCertificates` チェーン要約、`IPAddresses` (IP SAN)、`Version`、`CipherSuite`、`NegotiatedProtocol` を後方互換の追加フィールドとして出力します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)

## BL-029 proc_list と proc_inspect のリアルタイム CPU 使用率計測

### 概要と問題点

- **現状の事象**: 段階 3 (PR #280) で `proc_list` と `proc_inspect` に累積 `cpu_time_ms` を追加しましたが、現時点で CPU を消費しているプロセスを特定するための瞬間 CPU 使用率 (`cpu_percent`) は計算していません。
- **本来あるべき姿**: オプション指定で短時間サンプリングを行い、累積 CPU 時間だけでなく現在の CPU 使用率 (%) および CPU 使用率順ソートができること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ))
- **今回の見送り理由**: CPU 使用率算出には 2 点サンプリングによる待機時間が必要であり、即時返却する `proc_list` の既定挙動とは別に設計する必要があるため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration17` ([261215-backlog-iteration17-overview.md](../past/261215-backlog-iteration17-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration17-discussion.md#q-001-本案件の対象範囲))。`proc_list`・`proc_inspect` の `sample_ms` で `cpu_percent` を返す方針に決定 ([LADR-005](../past/261215-backlog-iteration17-lightadr.md#ladr-005-bl-019bl-029-瞬間の-cpu-使用率の取得)、[最終仕様](../past/261215-backlog-iteration17-design.md))。PR #306 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/system.go`、`internal/tools/processes_linux.go`、`internal/tools/processes_windows.go`、`internal/tools/proc_inspect.go`
- **放置した場合のリスク**: 長時間稼働中のプロセスが累積 `cpu_time_ms` 上位を占める環境で、直近で暴走し始めたプロセスを `sort: "cpu"` だけでは見つけにくい場合があります。

### 推奨される対応策

- **恒久対応案**: `proc_list` / `proc_inspect` に任意の `sample_ms` (例: 200〜2000ms) 引数を追加し、2 回の CPU 時間差分から `cpu_percent` を算出して `sort: "cpu_percent"` に対応します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)

## BL-030 log_query の -n 1 fork 削減と next_cursor ページング

### 概要と問題点

- **現状の事象**: Linux の `log_query` ([admin_linux.go](../../../internal/tools/admin_linux.go)) は呼び出しごとにカーソル確認のため追加の `journalctl -n 1` を fork しており、また `next_cursor` による継続ページングを提供していません。
- **本来あるべき姿**: 1 回の `journalctl` 実行から末尾カーソルを取得して不要なプロセス起動を削減し、`next_cursor` を次回の `cursor` へ渡すだけで欠落・重複なくログをページングできること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善))
- **今回の見送り理由**: 本案件では `log_query` の `timeout_sec` 固定バグ修正 (PR #278) と `log_read_file` 新設 (PR #280) を優先し、`journalctl` 実行最適化は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration18` ([261215-backlog-iteration18-overview.md](../past/261215-backlog-iteration18-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration18-discussion.md#q-001-本案件の対象範囲))。`log_query` の `cursor`・`next_cursor` と、systemd の版の判定による起動の削減の方針に決定 ([LADR-006](../past/261215-backlog-iteration18-lightadr.md#ladr-006-bl-030-log_query-の続きの取得と起動の削減)、[最終仕様](../past/261215-backlog-iteration18-design.md))。対応中。 PR #310 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/admin.go`、`internal/tools/admin_linux.go`、`internal/tools/admin_windows.go`
- **放置した場合のリスク**: 大量ログを複数回に分けて調査する際に不要なプロセス起動が増え、時刻指定だけでは同一秒内ログの取りこぼしや重複が生じます。

### 推奨される対応策

- **恒久対応案**: `journalctl --output=json` の最終エントリの `__CURSOR` を `next_cursor` として返却し、追加の `-n 1` 実行を廃止するとともに、Windows Event Log でもレコード ID ベースの継続カーソルを検討します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善)

## BL-031 log_query の構造化フィールド出力と case_sensitive 対応

### 概要と問題点

- **現状の事象**: `log_query` は `journalctl` から取得可能な構造化メタデータ (`_COMM`・`_BOOT_ID`・`CONTAINER_NAME` 等) を落としており、また `grep` フィルターが常に大文字小文字無視 (`(?i)`) 固定です。
- **本来あるべき姿**: 主要な構造化フィールドを返却 (または選択取得) でき、`case_sensitive` オプションで厳密一致検索を切り替えられること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善))
- **今回の見送り理由**: 段階 3 では `log_read_file` 側で `case_sensitive` を導入しつつ、既存 `log_query` のスキーマ拡張は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration18` ([261215-backlog-iteration18-overview.md](../past/261215-backlog-iteration18-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration18-discussion.md#q-001-本案件の対象範囲))。`log_query` の `fields` と `case_sensitive` の方針に決定 ([LADR-007](../past/261215-backlog-iteration18-lightadr.md#ladr-007-bl-031-構造化フィールドと大文字小文字の区別)、[最終仕様](../past/261215-backlog-iteration18-design.md))。対応中。 PR #310 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/admin.go`、`internal/tools/admin_linux.go`、`internal/tools/admin_windows.go`
- **放置した場合のリスク**: 再起動を跨いだログ識別 (`_BOOT_ID`) やコンテナー別ログ識別 (`CONTAINER_NAME`)、大文字小文字を区別したエラー コード検索ができません。

### 推奨される対応策

- **恒久対応案**: `LogEntry` に `comm`・`boot_id`・`container_name` 等の任意フィールドを追加し、`LogQueryInput` に `case_sensitive` (既定 `false` で後方互換維持) を追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善)

## BL-032 net_list_listeners の Linux FD 走査最適化と複数 PID 返却

### 概要と問題点

- **現状の事象**: Linux 版 `net_list_listeners` ([listen_linux.go](../../../internal/tools/listen_linux.go)) は `filepath.Glob("/proc/[0-9]*/fd/*")` で全プロセスの全 FD を一括展開するため高 FD 環境で重く、また nginx worker や `SO_REUSEPORT` 等で同一ソケットを複数プロセスが共有している場合に 1 PID しか返しません。
- **本来あるべき姿**: `os.ReadDir("/proc")` と対象ソケット inode 集合への早期照合で低負荷に走査し、ソケットを共有する複数 PID を欠落なく表現できること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善))
- **今回の見送り理由**: 段階 3 では `net_list_connections` 新設と `net_list_listeners` の `offset` ページング統一を優先し、既存出力スキーマ (`pid` / `process` との互換設計) を伴う改修は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration18` ([261215-backlog-iteration18-overview.md](../past/261215-backlog-iteration18-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration18-discussion.md#q-001-本案件の対象範囲))。既存の `pid`・`process` を残し、共有するプロセスを `processes` で返す形を最終仕様で決定 ([最終仕様](../past/261215-backlog-iteration18-design.md))。対応中。 PR #311 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/listen_linux.go`、`internal/tools/net_system.go`
- **放置した場合のリスク**: 数万 FD を開くサーバー上で `net_list_listeners` が高負荷になり、マルチ ワーカー構成で実際にリクエストを受けている子プロセス PID が漏れます。

### 推奨される対応策

- **恒久対応案**: `net_conn_linux.go` と共通化可能な直接 `os.ReadDir` 走査 (リスナー inode 集合が空なら即終了) へ置き換え、既存の `pid`/`process` を維持しつつ `pids` 配列等の後方互換フィールドで共有プロセス一覧を返します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善)

## BL-033 net_request_http の auto 応答におけるテキスト 48 KiB 制限解消

### 概要と問題点

- **現状の事象**: [net_http.go](../../../internal/tools/net_http.go) で `response_body_encoding: "auto"` のとき、実際にはテキスト応答であるにもかかわらず `base64Budget` (48 KiB) で読み取り上限が切り詰められます。
- **本来あるべき姿**: `auto` モードでテキスト応答と判定された場合は通常の `--max-output` 予算 (既定 64 KiB) まで読み取り、Base64 化する場合のみ 48 KiB 予算を適用すること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善))
- **今回の見送り理由**: 本案件では `net_request_http` のセキュリティ修正 (Base64 `--redact`・エラー本文伏せ字・監査ログクエリ/ヘッダー マスク) を優先し、応答バッファー サイズ最適化は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration19` ([261215-backlog-iteration19-overview.md](../past/261215-backlog-iteration19-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration19-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration19-design.md) で決定。 PR #313 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_http.go`
- **放置した場合のリスク**: JSON API や HTML の応答確認時に既定上限 (64 KiB) より 25% 少ない 48 KiB で不要に切り詰められます。

### 推奨される対応策

- **恒久対応案**: まず `MaxOutputBytes` まで読み込んでテキスト / バイナリ判定を行い、バイナリとして Base64 符号化する場合のみ 48 KiB 相当へ切り詰める (またはヘッダー判定と先頭バイト検査を組み合わせる) 実装へ改めます。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善)

## BL-034 net_request_http の複数値レスポンス ヘッダー配列保持

### 概要と問題点

- **現状の事象**: [net_http.go](../../../internal/tools/net_http.go) のレスポンス ヘッダー出力が `map[string]string` で複数値を `, ` 結合しているため、`Set-Cookie` のように値自体にカンマ (`Expires=Wed, ...`) を含む複数ヘッダーが正確に復元できません。
- **本来あるべき姿**: `Set-Cookie` や複数 `WWW-Authenticate`・`Link` ヘッダーの境界を失わずに取得できること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善))
- **今回の見送り理由**: 既存の `headers` (`map[string]string`) スキーマとの後方互換方針を別途決める必要があるため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration19` ([261215-backlog-iteration19-overview.md](../past/261215-backlog-iteration19-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration19-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration19-design.md) で決定。 PR #313 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_http.go`、`docs/ja/tools.md`、`docs/en/tools.md`
- **放置した場合のリスク**: 認証 Cookie やリダイレクト・CORS 診断時に複数の `Set-Cookie` ヘッダーを誤解釈します。

### 推奨される対応策

- **恒久対応案**: 既存の `headers` を維持したまま `header_values` (`map[string][]string`) を追加するか、破壊的変更を伴うバージョンで配列形式へ統一する方針を検討します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善)

## BL-035 search_grep の offset 再走査解消とファイル別グルー ピング

### 概要と問題点

- **現状の事象**: 段階 3 (PR #280) で `search_grep` の並列走査・`max_line_bytes`・`invert_match`・`before`/`after` コンテキスト重複排除を実装しましたが、`offset` ページング時は毎回先頭から全ファイル読み込み・デコード・正規表現マッチをやり直し、また各 `Match` ごとに `path` が重複出力されます ([search.go](../../../internal/tools/search.go))。
- **本来あるべき姿**: ページング再開時の再走査コスト (または先頭スキップ コスト) を抑え、同一ファイル内マッチの `path` 重複によるトークン消費も削減できること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善)、[Q-008](261213-broad-review-discussion.md#q-008-既存調査ツールの情報拡充と上限統一))
- **今回の見送り理由**: 段階 3 では既存 JSON スキーマの完全後方互換を優先したため、カーソル状態管理やファイル別グルー ピング出力モードの追加は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration19` ([261215-backlog-iteration19-overview.md](../past/261215-backlog-iteration19-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration19-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration19-design.md) で決定。 PR #313 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/search.go`、`docs/ja/tools.md`、`docs/en/tools.md`
- **放置した場合のリスク**: 大規模リポジトリで `offset` ページングを繰り返す際の待ち時間増加と、同一ファイルへの大量ヒット時の LLM トークン消費増加が残ります。

### 推奨される対応策

- **恒久対応案**: `after_path` / 継続カーソルによる先頭ファイル スキップと、ファイル単位でマッチをまとめる任意出力モード (例: `output_mode: "grouped"`) を後方互換で追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#既存ツールの欠落と出力設計の改善)

## BL-036 fs_copy・log_query・job_read の Progress 通知対応

### 概要と問題点

- **現状の事象**: 段階 3 (PR #280) で `search_grep`・`search_find`・`fs_manifest`・`log_read_file`・`archive_*` へ `notifications/progress` を追加しましたが、同様に長時間化しうる `fs_copy`・`log_query`・`job_read` (待機中) には進捗通知が未実装です。
- **本来あるべき姿**: 長時間実行・待機が発生し得るすべての主要ツールで `notifications/progress` を発行し、クライアント タイムアウト抑止と進捗可視化を実現すること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#mcp-プロトコル活用のギャップ))
- **今回の見送り理由**: 段階 3 では走査系検索ツール群への進捗通知を先行し、`fs_copy`・`log_query`・`job_read` への展開は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration22` ([261216-backlog-iteration22-overview.md](../past/261216-backlog-iteration22-overview.md)) で対処 (`261216-backlog-iteration22`、[LADR-002](../past/261216-backlog-iteration22-lightadr.md#ladr-002-本案件の対象範囲とフェーズ)、[最終仕様](../past/261216-backlog-iteration22-design.md))。PR #326 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/fsops.go`、`internal/tools/admin.go`、`internal/tools/exec.go`
- **放置した場合のリスク**: 大容量ディレクトリの `fs_copy` や長時間 `log_query`・`job_read(wait_sec)` 実行中に進捗が見えず、クライアント側の無通信タイムアウトを招く場合があります。

### 推奨される対応策

- **恒久対応案**: 既存の `d.progress(ctx, req)` ヘルパーを用い、`fs_copy` ではコピー済みバイト数/ファイル数、`log_query` では走査件数、`job_read` では待機経過・受信バイト数を定期通知します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#mcp-プロトコル活用のギャップ)

## BL-037 名前付きターゲット・プロファイル設定ファイル管理

### 概要と問題点

- **現状の事象**: 接続先ルート・ポリシー (`--allow-path`・`--allow-command`・`--deny-private` 等)・プロキシ・ポート転送・`remote-dns` の多数のオプションを名前付きプロファイルとして保存する仕組みがなく、毎回長大なコマンド ラインを記述・保守する必要があります。
- **本来あるべき姿**: ユーザー専用ディレクトリ配下の設定ファイルで名前付きターゲットを定義し、`--profile NAME` 等で簡潔かつ安全に切り替え・再利用できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として設定ファイル書式・権限保護・CLI 上書き優先順位を独立設計するため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration22` ([261216-backlog-iteration22-overview.md](../past/261216-backlog-iteration22-overview.md)) で対処 (`261216-backlog-iteration22`、[LADR-008](../past/261216-backlog-iteration22-lightadr.md#ladr-008-bl-037-接続先のプロファイル)、[最終仕様](../past/261216-backlog-iteration22-design.md))。PR #326 で対応済。

### 影響範囲とリスク

- **影響対象**: `cmd/backscratcher/`、`internal/config/`、`internal/bridge/`、`internal/ownerdir/`
- **放置した場合のリスク**: 複数ホスト運用時の設定ミス・編集負荷・シェル引用ミスが減りません。

### 推奨される対応策

- **恒久対応案**: `ownerdir` 保護された JSON (標準ライブラリのみで読込可能) 等のプロファイル設定ファイルと、`--profile` フラグおよびプロファイル一覧・検証サブコマンドを設計します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-038 backscratcher-connect の --args-b64 登録コマンド ビルダー

### 概要と問題点

- **現状の事象**: `backscratcher-connect` スキルや CLI に、複雑なターゲット引数・プロキシ設定を安全に `--args-b64` へ変換して各コーディング エージェント (Claude Code / Codex / Copilot / agy 等) の登録コマンドへ組み立てる自動ビルダーがありません。
- **本来あるべき姿**: 接続経路とポリシー指定から、シェル引用ミスを起こさない `--args-b64` 付き登録コマンドや `session start` コマンドを一発生成できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度としてプロファイル管理と合わせて運用体験改善案件で設計するため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration22` ([261216-backlog-iteration22-overview.md](../past/261216-backlog-iteration22-overview.md)) で対処 (`261216-backlog-iteration22`、[LADR-009](../past/261216-backlog-iteration22-lightadr.md#ladr-009-bl-038-登録コマンドの生成)、[最終仕様](../past/261216-backlog-iteration22-design.md))。PR #326 で対応済。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/backscratcher-connect/`、`cmd/backscratcher/`
- **放置した場合のリスク**: 多段 SSH や Windows PowerShell / cmd 経由の複雑な引数を手動で引用・エンコードする際に設定ミスが発生しやすくなります。

### 推奨される対応策

- **恒久対応案**: `backscratcher args encode` と連携し、エージェント種別とポリシー指定から完成済みの登録コマンド・JSON 設定スニペットを出力するビルダー コマンドまたはスクリプトを追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-039 deploy.sh の永続パス優先オプション追加

### 概要と問題点

- **現状の事象**: `deploy.sh` ([target.sh](../../../.agents/skills/backscratcher-connect/scripts/target.sh)) の Linux 既定配置先が `/tmp/backscratcher-<uid>/` であり、`systemd-tmpfiles` の定期削除や OS 再起動でバイナリが消失し、また共有 `/tmp` 配下での先取りリスクもあるにもかかわらず、永続パス (`~/.local/lib/backscratcher` 等) を優先選択するオプション (`--persistent` 等) がありません。
- **本来あるべき姿**: 長期・繰り返し運用するホスト向けに、`--persistent` 等の明示オプションでホーム配下の永続パスへ配置できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度としてデプロイ改善案件でまとめて設計・コンテナー テストするため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration21` ([261216-backlog-iteration21-overview.md](../past/261216-backlog-iteration21-overview.md)) で対処 (`261216-backlog-iteration21`、[LADR-005](../past/261216-backlog-iteration21-lightadr.md#ladr-005-bl-039-永続パスへの配置)、[最終仕様](../past/261216-backlog-iteration21-design.md))。PR #321 で対応済。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/backscratcher-connect/scripts/`、`.agents/skills/backscratcher-connect/SKILL.md`
- **放置した場合のリスク**: 定期的な `/tmp` 掃除や再起動のたびに接続先バイナリが消え、再デプロイが必要になります。

### 推奨される対応策

- **恒久対応案**: `deploy.sh`・`status.sh`・`uninstall.sh` へ `--persistent` オプションを追加し、書き込み可能なホーム配下永続ディレクトリを優先選択できるようにします。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-040 Windows 空白含むユーザー名での初回デプロイ失敗解消

### 概要と問題点

- **現状の事象**: Windows ターゲットでユーザー名に空白が含まれる場合 (例: `John Doe`)、`%TEMP%`・`%LOCALAPPDATA%` の既定 2 候補とも [target.sh](../../../.agents/skills/backscratcher-connect/scripts/target.sh) の `safe_path` 検査で拒否され、初回デプロイが即座に失敗します。
- **本来あるべき姿**: 空白を含む Windows ユーザー名環境でも、安全なフォールバック パスまたは厳密な引用処理によって初回デプロイと起動が成功すること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度として Windows OpenSSH 環境 (cmd / PowerShell 5.1 / PowerShell 7 / Git Bash) 横断での引用検証を含めて対処するため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration21` ([261216-backlog-iteration21-overview.md](../past/261216-backlog-iteration21-overview.md)) で対処 (`261216-backlog-iteration21`、[LADR-006](../past/261216-backlog-iteration21-lightadr.md#ladr-006-bl-040-空白を含む-windows-のユーザー名)、[最終仕様](../past/261216-backlog-iteration21-design.md))。PR #321 で対応済。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/backscratcher-connect/scripts/target.sh`、`.agents/skills/backscratcher-connect/scripts/deploy.sh`、`ssh-windows` テスト
- **放置した場合のリスク**: 空白を含むユーザー名の Windows マシンに対して `backscratcher-connect` による自動導入が一切行えません。

### 推奨される対応策

- **恒久対応案**: 8.3 短縮パスまたは空白なしのユーザー専用代替パス (`C:\ProgramData\...` 以外のユーザー所有パス) へのフォールバック、あるいは各シェル (cmd / PowerShell / sh) 向けの安全な空白引用と `ssh-windows` CI テストを追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-041 Linux 初回導入時の独立 SSH 接続往復削減

### 概要と問題点

- **現状の事象**: `backscratcher-connect` の Linux 初回導入 (`detect.sh`・`deploy.sh`・`probe.sh` 等) では最大 11 回の独立した SSH 接続が発生し、多段 SSH・高 RTT・厳しい `MaxStartups` / MFA 制限環境で導入が遅く不安定になりやすいです。
- **本来あるべき姿**: リモート側の情報収集・配置前検査・配置後確認を最小限の SSH 実行回数へ集約 (または一時的な `ControlMaster` 併用) し、高速かつ安定して初回導入できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: P2 優先度としてデプロイ スクリプト群の全面リファクタリングおよび多段 SSH E2E テスト更新を伴うため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration21` ([261216-backlog-iteration21-overview.md](../past/261216-backlog-iteration21-overview.md)) で対処 (`261216-backlog-iteration21`、[LADR-007](../past/261216-backlog-iteration21-lightadr.md#ladr-007-bl-041-ssh-の往復の削減)、[最終仕様](../past/261216-backlog-iteration21-design.md))。PR #321 で対応済。

### 影響範囲とリスク

- **影響対象**: `.agents/skills/backscratcher-connect/scripts/`
- **放置した場合のリスク**: 多段踏み台環境や接続レート制限のある本番環境で初回デプロイがタイムアウトまたは失敗します。

### 推奨される対応策

- **恒久対応案**: OS・アーキテクチャ・配置候補パス・既存バージョン検査を単一のリモート スクリプト 1 往復へバッチ化し、転送と検証を含めて 2〜3 往復以内へ削減します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-042 session start の BACKSCRATCHER_SESSION 環境変数参照統一

### 概要と問題点

- **現状の事象**: `session` サブコマンド群のうち、`session start` だけが環境変数 `BACKSCRATCHER_SESSION` を無視して常に `"default"` を使用しており ([cmd.go](../../../internal/session/cmd.go))、`call` / `tools` / `session stop` / `session status` との非対称性があります。
- **本来あるべき姿**: `session start` でも明示フラグ未指定時は `BACKSCRATCHER_SESSION` を参照する (または仕様を完全一貫化する) こと。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: Q-012 で CLI / `session` 使い勝手改善 (選択肢 F) が今回対象外となったため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration20` ([261215-backlog-iteration20-overview.md](../past/261215-backlog-iteration20-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration20-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration20-design.md) で決定。 PR #318 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/session/cmd.go`、`docs/ja/client.md`、`docs/en/client.md`
- **放置した場合のリスク**: `export BACKSCRATCHER_SESSION=prod` を設定して `session start` を実行した際に意図せず `default` セッションが起動し、後続の `call` が見つからず混乱します。

### 推奨される対応策

- **恒久対応案**: `session start` の既定セッション名解決を他サブコマンドと同じ `BACKSCRATCHER_SESSION` 参照ロジックへ統一し、既存テスト・ドキュメントを更新します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-043 session の Unix ドメイン ソケット パス 103 バイト制限緩和

### 概要と問題点

- **現状の事象**: [session.go](../../../internal/session/session.go) は Unix ドメイン ソケットの `sun_path` 上限 (macOS 104 バイト等) により 103 バイト超のパスを拒否するため、長い `$TMPDIR` (macOS の `/var/folders/...`) や長いセッション名で失敗しやすく、回避のため `BACKSCRATCHER_SESSION_DIR` の手動指定が必要になります。
- **本来あるべき姿**: 長い `$TMPDIR` や任意のセッション名でも標準構成のまま失敗せずにセッション ソケットを作成・接続できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: Q-012 で CLI / `session` 使い勝手改善が今回対象外となったため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration20` ([261215-backlog-iteration20-overview.md](../past/261215-backlog-iteration20-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration20-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration20-design.md) で決定。 PR #318 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/session/session.go`、`internal/session/`
- **放置した場合のリスク**: macOS や長いユーザー名環境で `backscratcher session start` がエラーになり、利用者が毎回 `BACKSCRATCHER_SESSION_DIR` を設定する必要があります。

### 推奨される対応策

- **恒久対応案**: 長いセッション名のハッシュ短縮ソケット名 (メタデータ ファイルへ元名を記録)、または短い既定ディレクトリ (`/tmp/bs-<uid>`) の安全な自動フォールバックを導入します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-044 session start --detach と --confirm の両立手段検討

### 概要と問題点

- **現状の事象**: `session start --detach` でバックグラウンド起動したセッションでは端末 (TTY) が切り離されるため、ターゲット側の `--confirm` (対話承認) と両立できません。
- **本来あるべき姿**: デタッチ済みセッションでも、`call` 呼び出し元のクライアント端末へ確認プロンプトを委譲する等して `--confirm` 保護付きターゲットを運用できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: Q-012 で CLI / `session` 使い勝手改善が今回対象外となったため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration20` ([261215-backlog-iteration20-overview.md](../past/261215-backlog-iteration20-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration20-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration20-design.md) で決定。 PR #318 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/session/`、`internal/cli/`
- **放置した場合のリスク**: CLI モードの常駐セッション運用と `--confirm` 安全ガードを併用できず、安全策を外すかフォアグラウンド常駐を強いられます。

### 推奨される対応策

- **恒久対応案**: `session` のソケット プロトコル上で Elicitation / 確認要求を `backscratcher call` クライアント側へ中継し、`call` 実行端末で対話承認 (または確認トークン受け渡し) を行う方式を設計します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-045 CLI call の文字列配列引数における JSON リテラル誤解釈対策

### 概要と問題点

- **現状の事象**: [args.go](../../../internal/cli/args.go) では文字列配列型の引数へ JSON リテラル (`argv='["ls","-l"]'`) を渡した場合、JSON 配列ではなく単一要素の文字列 `["ls","-l"]` として解釈される落とし穴があります。
- **本来あるべき姿**: CLI 利用者が JSON 配列を渡した場合の挙動が直感的・予測可能であり、意図しない単一文字列化による誤実行や混乱を防止できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: Q-012 で CLI / `session` 使い勝手改善が今回対象外となったため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration20` ([261215-backlog-iteration20-overview.md](../past/261215-backlog-iteration20-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration20-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration20-design.md) で決定。 PR #318 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/cli/args.go`、`docs/ja/client.md`、`docs/en/client.md`
- **放置した場合のリスク**: `backscratcher call exec_run argv='["ls","-l"]'` のような一般的な指定が失敗したり誤ったコマンド文字列として解釈されたりします。

### 推奨される対応策

- **恒久対応案**: `key:=<json>` のような明示 JSON 記法のサポート追加、または文字列配列型で `[` 始まりの有効な JSON 配列を受け取った際のパース対応 (および文字通り `[` で始まる単一要素を渡すエスケープ規則) を整理します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-046 コンテナー一覧・状態・ログ確認ツール

### 概要と問題点

- **現状の事象**: ターゲット上で稼働する Docker / Podman / containerd コンテナーを `--read-only` / `--tools -exec` 環境で調査するには、`net_request_http` で Unix ソケットへ手動で Engine API リクエストを組み立てるしかありません。
- **本来あるべき姿**: コンテナー一覧・状態・リソース状況・ログを安全に読み取り専用で取得できる専用ツールを備えること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否))
- **今回の見送り理由**: Q-009 で今回対象外となったため。Docker / Podman / containerd 各ランタイム間の API 差異とソケット権限設計を独立検討する必要があるため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration20` ([261215-backlog-iteration20-overview.md](../past/261215-backlog-iteration20-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration20-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration20-design.md) で決定。 PR #317 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/`、`docs/ja/tools.md`、`docs/en/tools.md`
- **放置した場合のリスク**: コンテナー ホスト上の障害調査で `--read-only` / `--tools -exec` 構成を採用しづらくなります。

### 推奨される対応策

- **恒久対応案**: Docker / Podman 互換の Unix ソケット API (および読み取り専用 CLI フォールバック) を使った `container_list` / `container_logs` を `admin` グループに設計します (既存の Unix ソケット許可ポリシーを遵守)。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)、[Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否)

## BL-047 定期ジョブ確認ツール (cron / systemd timer / タスク スケジューラ)

### 概要と問題点

- **現状の事象**: Linux の `cron` / `systemd timer` や Windows タスク スケジューラに登録された定期実行ジョブ・次回実行予定・直近結果を `--read-only` / `--tools -exec` 環境から一覧確認する専用ツールがありません。
- **本来あるべき姿**: 障害や予期せぬリソース スパイクの原因となりやすい定期ジョブ一覧を OS 差異を吸収して読み取り専用で確認できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否))
- **今回の見送り理由**: Q-009 で今回対象外となったため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration20` ([261215-backlog-iteration20-overview.md](../past/261215-backlog-iteration20-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration20-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration20-design.md) で決定。 PR #317 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/`、`docs/ja/tools.md`、`docs/en/tools.md`
- **放置した場合のリスク**: 定期バッチによる負荷急増やバッチ未実行障害の切り分けを `--read-only` 専用ツールだけで完結できません。

### 推奨される対応策

- **恒久対応案**: Linux の `/etc/crontab`・`/etc/cron.d/*`・`systemctl list-timers`、Windows のタスク スケジューラ一覧を統合して返す `sched_list` (仮称、`admin` グループ・読み取り専用) を設計します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)、[Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否)

## BL-048 読み取り系バッチ ツールと初動トリアージ一括取得

### 概要と問題点

- **現状の事象**: すべてのツールが単発呼び出しのみであり、複数ファイルの `fs_stat` / `fs_read` や、初動トリアージ (ホスト情報・ディスク・メモリ・プロセス上位・リスナー・直近エラー ログ) を取得するのに多数の往復とツール呼び出しが必要です。
- **本来あるべき姿**: 複数の読み取り専用操作や初動スナップショットを 1 回の呼び出しで上限付きかつ安全に一括取得できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否))
- **今回の見送り理由**: Q-009 で選択肢 E (読み取りバッチと初動トリアージ) が今回対象外 (未選択) となったため。
- **継続作業での経緯と対処**: 2026-12-15 の継続案件 `261215-backlog-iteration20` ([261215-backlog-iteration20-overview.md](../past/261215-backlog-iteration20-overview.md)) で対象に決定 ([Q-001](../past/261215-backlog-iteration20-discussion.md#q-001-本案件の対象範囲))。対処方針は [最終仕様](../past/261215-backlog-iteration20-design.md) で決定。 PR #317 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/tools/`、`internal/policy/`、`internal/audit/`
- **放置した場合のリスク**: 高遅延の多段 SSH 環境で調査初動のレイテンシーと LLM ターン数が増えます。

### 推奨される対応策

- **恒久対応案**: 各項目に `CheckRead`・`--redact`・監査ログ・`--max-output` 予算配分を適用した `fs_read_batch` / `sys_triage` ツールを設計します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)、[Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否)

## BL-049 複数ホスト横断調査の仕組み

### 概要と問題点

- **現状の事象**: 1 つの `bridge` / MCP サーバー インスタンスが 1 ターゲットに固定されており、複数台のサーバー間で設定差分・バージョン・ログ・プロセス状態を横断比較する仕組みがありません。
- **本来あるべき姿**: プロファイル管理等と連携し、複数ターゲットに対して安全に並列・横断調査を行えるワークフローまたはオーケストレーション手段を備えること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ))
- **今回の見送り理由**: 単一ターゲット接続を基本とする現行アーキテクチャーの拡張であり、プロファイル管理 (`BL-037`) の整備後に独立設計すべき領域のため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration25` ([261216-backlog-iteration25-overview.md](../past/261216-backlog-iteration25-overview.md)) で対処 (`261216-backlog-iteration25`、[LADR-009](../past/261216-backlog-iteration25-lightadr.md#ladr-009-bl-049-複数ホストの横断)、[最終仕様](../past/261216-backlog-iteration25-design.md))。PR #342 で対応済。

### 影響範囲とリスク

- **影響対象**: `cmd/backscratcher/`、`internal/session/`、`internal/bridge/`
- **放置した場合のリスク**: クラスターや冗長構成 (Web x N 台等) の片系障害調査でホストごとにセッションを手動切り替えする必要があります。

### 推奨される対応策

- **恒久対応案**: `BL-037` (名前付きプロファイル) を前提に、CLI / `session` 側で複数ターゲットへ同一読み取りツールを並列実行・集約するサブコマンドまたはスキルを設計します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#世間一般の調査ツール要件との機能ギャップ)

## BL-050 MCP Prompts による障害調査プレイブック提供

### 概要と問題点

- **現状の事象**: MCP サーバーが `Prompts` 機能を公開しておらず、高 CPU 調査・ディスク逼迫調査・ネットワーク疎通切り分け・サービス起動失敗調査などの定型プレイブックを MCP クライアントへ標準提供できていません。
- **本来あるべき姿**: 運用現場で頻出する調査手順を MCP `Prompts` として提供し、どの MCP クライアントからも一貫した初動トリアージを呼び出せること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否))
- **今回の見送り理由**: Q-009 で選択肢 E (`Prompts` 含む) が今回対象外となったため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration25` ([261216-backlog-iteration25-overview.md](../past/261216-backlog-iteration25-overview.md)) で対処 (`261216-backlog-iteration25`、[LADR-005](../past/261216-backlog-iteration25-lightadr.md#ladr-005-bl-050-調査の手順-prompts)、[最終仕様](../past/261216-backlog-iteration25-design.md))。PR #341 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/server/`、`internal/tools/help/`、`internal/bridge/`
- **放置した場合のリスク**: ツール群が充実しても、エージェントや利用者が適切な手順・順序でツールを組み合わせるノウハウが都度プロンプト依存になります。

### 推奨される対応策

- **恒久対応案**: 有効なツール グループ (`--tools` / `--read-only`) に連動する調査プレイブック `Prompts` を `internal/server` に登録し、`bridge` 経由の中継にも対応させます。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#mcp-プロトコル活用のギャップ)、[Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否)

## BL-051 MCP Resource Templates の実装

### 概要と問題点

- **現状の事象**: MCP `Resource Templates` (`backscratcher://file/{path}`・`backscratcher://help/{topic}` 等) が未実装であり、MCP リソース参照機能を持つクライアントから対象ファイルやヘルプを直接コンテキスト添付できません。
- **本来あるべき姿**: ポリシー (`--allow-read-path`・`--redact`・出力上限) を完全に共有した読み取り専用 `Resource Templates` を提供すること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#mcp-プロトコル活用のギャップ))
- **今回の見送り理由**: まずは調査ツール自体の充実とセキュリティ強化を優先し、MCP 拡張プリミティブは後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration25` ([261216-backlog-iteration25-overview.md](../past/261216-backlog-iteration25-overview.md)) で対処 (`261216-backlog-iteration25`、[LADR-006](../past/261216-backlog-iteration25-lightadr.md#ladr-006-bl-051-resource-templates)、[最終仕様](../past/261216-backlog-iteration25-design.md))。PR #341 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/server/`、`internal/bridge/`、`internal/policy/`
- **放置した場合のリスク**: リソース添付 UI を備える MCP クライアントとの連携性がツール呼び出しのみに限定されます。

### 推奨される対応策

- **恒久対応案**: `internal/tools` の読み取りロジックとポリシー・伏せ字・監査ログを共通利用する `Resource Templates` ハンドラーと `bridge` 中継を追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#mcp-プロトコル活用のギャップ)

## BL-052 MCP Completions による引数補完実装

### 概要と問題点

- **現状の事象**: MCP `Completions` (`completion/complete`) が未実装であり、`help_get` のトピック名・稼働中サービス名・ジョブ ID などの候補補完を MCP クライアントへ提供していません。
- **本来あるべき姿**: プロンプト引数やリソース URI に対する候補補完を MCP 標準プロトコルで返却できること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#mcp-プロトコル活用のギャップ))
- **今回の見送り理由**: `Prompts` (`BL-050`) および `Resource Templates` (`BL-051`) の導入と連動して設計すべき機能のため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration25` ([261216-backlog-iteration25-overview.md](../past/261216-backlog-iteration25-overview.md)) で対処 (`261216-backlog-iteration25`、[LADR-007](../past/261216-backlog-iteration25-lightadr.md#ladr-007-bl-052-completions)、[最終仕様](../past/261216-backlog-iteration25-design.md))。PR #341 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/server/`、`internal/bridge/`
- **放置した場合のリスク**: MCP クライアント UI 上での対話的なパラメーター入力支援が行えません。

### 推奨される対応策

- **恒久対応案**: `BL-050` / `BL-051` 実装時に `helpTopics` やセッション内ジョブ ID 等の軽量補完ハンドラーを追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#mcp-プロトコル活用のギャップ)

## BL-053 MCP Logging のサーバー側ログ通知発行活用

### 概要と問題点

- **現状の事象**: [bridge.go](../../../internal/bridge/bridge.go) にはターゲットからの MCP ログ通知 (`notifications/message`) をクライアントへ転送する受信処理がすでに実装されているにもかかわらず、サーバー側で `ss.Log` を一切呼んでいません。
- **本来あるべき姿**: `--init-command` の状態遷移・監査ログ書き込み失敗警告・ポリシー拒否・内部フォールバック等の重要診断イベントを MCP `Logging` でクライアントへ構造化通知できること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#mcp-プロトコル活用のギャップ))
- **今回の見送り理由**: 本案件では監査ログ強化 (stderr レート制限付き警告) を先行し、MCP Logging のレベル制御 (`logging/setLevel`) を含む設計は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration25` ([261216-backlog-iteration25-overview.md](../past/261216-backlog-iteration25-overview.md)) で対処 (`261216-backlog-iteration25`、[LADR-008](../past/261216-backlog-iteration25-lightadr.md#ladr-008-bl-053-logging-の通知)、[最終仕様](../past/261216-backlog-iteration25-design.md))。PR #341 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/server/`、`internal/bridge/`、`internal/audit/`
- **放置した場合のリスク**: 既存の `bridge` ログ転送機能が死蔵されたままになり、クライアント側からサーバー内部の警告や状態変化をリアルタイム把握できません。

### 推奨される対応策

- **恒久対応案**: `logging/setLevel` に従い、伏せ字 (`RedactString`・`Proxy.Mask`) 適用済みの診断メッセージを `ss.Log` 経由で通知する薄いロガー連携を `internal/server` に追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#mcp-プロトコル活用のギャップ)

## BL-054 バイナリ更新自動化と単一バイナリ サイズ削減検討

### 概要と問題点

- **現状の事象**: ローカル側・ターゲット側のバイナリ更新が半手動であり、また単一バイナリにクライアント・サーバー全機能 (および仮想端末 `charm.land/cvt` と多数の間接依存) を同梱するためバイナリ サイズが 13〜15 MiB とやや大きく、低速回線での初回アップロード時間に影響します。
- **本来あるべき姿**: バージョン不一致検知時の安全・簡潔な更新ワークフローを備え、不要なシンボル・依存を精査してバイナリ サイズ肥大化を抑えていること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題))
- **今回の見送り理由**: 配布形態・ビルド構成の変更を伴う中長期の保守テーマであり、機能改修と切り離して検討するため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration24` ([261216-backlog-iteration24-overview.md](../past/261216-backlog-iteration24-overview.md)) で対処 (`261216-backlog-iteration24`、[LADR-008](../past/261216-backlog-iteration24-lightadr.md#ladr-008-bl-054-バイナリの大きさと更新)、[最終仕様](../past/261216-backlog-iteration24-design.md))。PR #335 で対応済。

### 影響範囲とリスク

- **影響対象**: `Makefile`、`cmd/backscratcher/`、`.agents/skills/backscratcher-connect/`、`go.mod`
- **放置した場合のリスク**: 破壊的変更 (`KindTransfer` 等) を含む更新時の両端更新作業に手間がかかり、狭帯域環境での初回配置時間が長くなります。

### 推奨される対応策

- **恒久対応案**: `go tool nm` / 依存サイズ分析でターゲット側ビルドのスリム化余地 (ビルド フラグ最適化や `strip` / `-trimpath` 確認) を評価し、両端バージョン差検知時のワンコマンド更新補助を検討します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)

## BL-055 CLI call の出力整形オプション (--pretty / --raw)

### 概要と問題点

- **現状の事象**: `backscratcher call` の出力がコンパクトな 1 行 JSON 固定であり、人間が端末で直接確認する用途の `--pretty` や、パイプ連携向けにテキスト本文だけを取り出す `--raw` 等の出力整形オプションがありません。
- **本来あるべき姿**: 用途に応じて `--pretty`・`--raw` 等の出力形式を選択でき、`jq` なしでも端末確認やシェル スクリプト連携が快適に行えること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: Q-012 で CLI / `session` 使い勝手改善が今回対象外となったため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration24` ([261216-backlog-iteration24-overview.md](../past/261216-backlog-iteration24-overview.md)) で対処 (`261216-backlog-iteration24`、[LADR-005](../past/261216-backlog-iteration24-lightadr.md#ladr-005-bl-055-call-の出力の整形)、[最終仕様](../past/261216-backlog-iteration24-design.md))。PR #334 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/cli/`、`docs/ja/client.md`、`docs/en/client.md`
- **放置した場合のリスク**: 端末からの対話的な調査や簡易シェル スクリプトでの結果加工に毎回 `jq` 等の外部ツールが必要になります。

### 推奨される対応策

- **恒久対応案**: `backscratcher call` に `--pretty` (インデント JSON) および `--raw` (主要本文フィールドまたはテキスト展開) オプションを追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-056 CLI call の tools/list スキーマ取得キャッシュ最適化

### 概要と問題点

- **現状の事象**: [cli.go](../../../internal/cli/cli.go) は `backscratcher call` を実行するたびに毎回 `tools/list` を呼んで全 55 ツールの JSON Schema を取得・再解決しており、セッション経由で連続呼び出しする際の往復とパース負荷が増えています。
- **本来あるべき姿**: 常駐 `session` 側でツール スキーマを保持・キャッシュし、毎回の `call` 呼び出しのオーバーヘッドを最小化すること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: Q-012 で CLI / `session` 使い勝手改善が今回対象外となったため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration24` ([261216-backlog-iteration24-overview.md](../past/261216-backlog-iteration24-overview.md)) で対処 (`261216-backlog-iteration24`、[LADR-006](../past/261216-backlog-iteration24-lightadr.md#ladr-006-bl-056-toolslist-のキャッシュ)、[最終仕様](../past/261216-backlog-iteration24-design.md))。PR #334 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/cli/cli.go`、`internal/session/`
- **放置した場合のリスク**: ツール数増加 (55 ツール) に伴い、高遅延環境で `backscratcher call` をスクリプトから連続実行した際のレイテンシーが増大します。

### 推奨される対応策

- **恒久対応案**: `session` デーモン内で `tools/list` 結果をキャッシュ (`notifications/tools/list_changed` 受信時のみ無効化) し、ローカル ソケットから即時返却します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-057 CLI のシェル補完機能実装

### 概要と問題点

- **現状の事象**: `backscratcher` CLI に bash / zsh / fish / PowerShell 向けのコマンド・フラグ・ツール名補完生成機能が未実装です。
- **本来あるべき姿**: サブコマンド・オプション・登録ツール名をシェル補完でき、手動 CLI 操作時の入力負荷とタイプ ミスを減らせること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ))
- **今回の見送り理由**: Q-012 で CLI / `session` 使い勝手改善が今回対象外となったため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration24` ([261216-backlog-iteration24-overview.md](../past/261216-backlog-iteration24-overview.md)) で対処 (`261216-backlog-iteration24`、[LADR-007](../past/261216-backlog-iteration24-lightadr.md#ladr-007-bl-057-シェルの補完)、[最終仕様](../past/261216-backlog-iteration24-design.md))。PR #334 で対応済。

### 影響範囲とリスク

- **影響対象**: `cmd/backscratcher/`、`internal/cli/`
- **放置した場合のリスク**: 55 種のツール名や多数の起動フラグを手入力する際の運用体験が低下します。

### 推奨される対応策

- **恒久対応案**: `backscratcher completion <bash|zsh|fish|powershell>` サブコマンドを追加し、静的フラグ・ツール一覧および稼働中セッションからの動的候補補完を提供します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ)

## BL-058 internal/term の Windows 実装単体テスト追加

### 概要と問題点

- **現状の事象**: 段階 1 (PR #278) で `internal/cmdline`・`internal/config`・`internal/procfs` の単体テストを追加しましたが、`internal/term` の Windows 実装 (`term_windows.go`) には単体テストがありません。
- **本来あるべき姿**: Windows コンソール モード・端末サイズ・エラー処理等の実装が CI の `windows-latest` ジョブで自動検証されること。

### 経緯と見送り理由

- **摘出契機**: レビュー報告の未対処論点 ([261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強))
- **今回の見送り理由**: 段階 1 では Linux/共通の基礎パッケージ 3 種 (`cmdline`/`config`/`procfs`) のテスト追加を優先し、Windows 専用コンソール API テストは後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration23` ([261216-backlog-iteration23-overview.md](../past/261216-backlog-iteration23-overview.md)) で対処 (`261216-backlog-iteration23`、[LADR-002](../past/261216-backlog-iteration23-lightadr.md#ladr-002-本案件の対象範囲とフェーズ)、[最終仕様](../past/261216-backlog-iteration23-design.md))。PR #332 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/term/`
- **放置した場合のリスク**: Windows 端末処理の変更時に回帰を静的な `GOOS=windows go vet` 以外で検出できません。

### 推奨される対応策

- **恒久対応案**: `internal/term/term_windows_test.go` を追加し、非コンソール ハンドル時の安全な挙動および ConPTY / コンソール ハンドル利用時の入出力・モード復元を `windows-latest` CI で検証します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)

## BL-059 CI の Go テスト カバレッジ計測導入

### 概要と問題点

- **現状の事象**: [ci.yml](../../../.github/workflows/ci.yml) および `Makefile` に `go test -coverprofile` によるカバレッジ計測・可視化がなく、パッケージ別のテスト網羅率推移を把握できません。
- **本来あるべき姿**: CI でパッケージ別カバレッジを計測・サマリー出力し、テストが手薄な領域を継続的に検知できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強))
- **今回の見送り理由**: 本案件では乖離修正と主要パッケージの単体テスト追加に絞り、CI パイプライン拡張は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration23` ([261216-backlog-iteration23-overview.md](../past/261216-backlog-iteration23-overview.md)) で対処 (`261216-backlog-iteration23`、[LADR-006](../past/261216-backlog-iteration23-lightadr.md#ladr-006-bl-059-テストのカバレッジの計測)、[最終仕様](../past/261216-backlog-iteration23-design.md))。PR #332 で対応済。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml`、`Makefile`
- **放置した場合のリスク**: 新規実装や改修でテスト漏れが生じても定量的に気付きにくくなります。

### 推奨される対応策

- **恒久対応案**: `Makefile` へ `cover` ターゲットを追加し、CI の `test (ubuntu-latest)` で `go test -coverprofile` と `go tool cover -func` サマリー (必要に応じ Job Summary 出力) を行います。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強)

## BL-060 CI の Python スクリプト静的検査導入

### 概要と問題点

- **現状の事象**: [ci.yml](../../../.github/workflows/ci.yml) はシェル スクリプト (`shellcheck`) と PowerShell (`PSScriptAnalyzer`) を静的検査している一方、同梱スキルの Python スクリプト (`resolve_extensions.py` 等) には静的検査がありません。
- **本来あるべき姿**: Python スクリプトも構文・未使用変数・危険な記述を CI で自動検査できること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強))
- **今回の見送り理由**: 本案件では乖離修正と基礎テスト追加を優先し、CI リンター追加は後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration23` ([261216-backlog-iteration23-overview.md](../past/261216-backlog-iteration23-overview.md)) で対処 (`261216-backlog-iteration23`、[LADR-007](../past/261216-backlog-iteration23-lightadr.md#ladr-007-bl-060-python-のスクリプトの静的検査)、[最終仕様](../past/261216-backlog-iteration23-design.md))。PR #332 で対応済。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml`、`Makefile`、`.agents/skills/` 配下の `.py` ファイル
- **放置した場合のリスク**: Python スクリプトの軽微なバグや未定義参照が単体テストで通らない分岐に残存します。

### 推奨される対応策

- **恒久対応案**: `python3 -m py_compile` およびバージョン固定した `ruff check` (または `flake8`) を `skills` ジョブと `Makefile` に追加します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強)

## BL-061 CI の上流ツールバー ジョン固定

### 概要と問題点

- **現状の事象**: [ci.yml](../../../.github/workflows/ci.yml) で `govulncheck@latest` や `Install-Module PSScriptAnalyzer` のバージョンが固定されておらず、上流の破壊的更新や新規ルール追加で突然 CI が壊れるリスクがあります。
- **本来あるべき姿**: GitHub Actions のアクション SHA 固定と同様に、CI 内で導入する外部検査ツールのバージョンも明示的にピン留めして再現性を確保すること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強))
- **今回の見送り理由**: 本案件では CI パイプライン拡張を後続課題としたため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration23` ([261216-backlog-iteration23-overview.md](../past/261216-backlog-iteration23-overview.md)) で対処 (`261216-backlog-iteration23`、[LADR-008](../past/261216-backlog-iteration23-lightadr.md#ladr-008-bl-061-上流のツールの版の固定と更新の方法)、[最終仕様](../past/261216-backlog-iteration23-design.md))。PR #332 で対応済。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml`
- **放置した場合のリスク**: コード変更のない PR や緊急修正時に上流ツール更新が原因で CI がブロックされる恐れがあります。

### 推奨される対応策

- **恒久対応案**: `govulncheck` のバージョン指定 (`@vX.Y.Z`) および `Install-Module PSScriptAnalyzer -RequiredVersion X.Y.Z` へ固定し、定期的な更新手順を `docs/ja/development.md` へ明記します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強)

## BL-062 肥大化した実装ファイルの責務分割

### 概要と問題点

- **現状の事象**: [transfer.go](../../../internal/bridge/transfer.go) (1,074 行)、[files.go](../../../internal/tools/files.go) (1,107 行)、[search.go](../../../internal/tools/search.go) (1,010 行) 等に複数責務が集中しています。
- **本来あるべき姿**: 機能単位 (push / pull / manifest、read / write / list / chmod 等) にファイル分割され、見通しとレビュー容易性が高い状態であること。

### 経緯と見送り理由

- **摘出契機**: 前提検討時に見送り ([Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強))
- **今回の見送り理由**: 機能修正と大規模ファイル移動を混ぜると差分レビューが困難になるため、機能変更完了後の独立リファクタリングとするため。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration24` ([261216-backlog-iteration24-overview.md](../past/261216-backlog-iteration24-overview.md)) で対処 (`261216-backlog-iteration24`、[LADR-009](../past/261216-backlog-iteration24-lightadr.md#ladr-009-bl-062-大きな実装ファイルの分割の範囲)、[最終仕様](../past/261216-backlog-iteration24-design.md))。PR #335 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`internal/tools/files.go`、`internal/tools/search.go` 等
- **放置した場合のリスク**: 今後の機能追加時の変更競合や保守負荷が増加します。

### 推奨される対応策

- **恒久対応案**: 振る舞いを変えない純粋なファイル分割 PR として整理します。
- **参考情報**: [261213-broad-review-advisory.md](261213-broad-review-advisory.md#運用性導入体験スキルドキュメント保守性の課題)、[Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強)

## BL-063 VS Code 版の更新要求におけるクライアント画面通知の確認

### 概要と問題点

- **現状の事象**: クライアントの要求からの版の更新は、スクリプトのクライアント (`initialize` で受け付けられない版を示し、返された `_vscodeUpgrade` を呼ぶ) で確かめ、文書の検証済みの範囲に記載済みです。一方、VS Code の画面の通知と、通知の操作から更新の要求が送られるまでの流れは未確認です。確認していないのは、VS Code 1.142.0〜1.150.0 だけを調べ、公開版どうしでは版が合わず通知が出る状態が起きないと判断したためです。1.134.0 以前の公開版を接続先に使えば、この状態を起こせる見込みがあります (下記の「継続作業での経緯と対処」)。
- **本来あるべき姿**: クライアントの操作から版が更新されるまでの流れが、VS Code 画面の通知を含めて確認されていること。

### 経緯と見送り理由

- **摘出契機**: 過去案件 `261213-backlog-iteration12` ([261213-backlog-iteration12-backlog.md](../past/261213-backlog-iteration12-backlog.md#bl-001-版の更新の要求でのクライアントの画面の通知の確認) の BL-001) から 2026-12-14 に転記。
- **今回の見送り理由**: 元案件の時点では、公開版のどの組み合わせでもプロトコル版が一致して通知を出せないと判断したため (1.142.0〜1.150.0 だけを調べた判断。下記の「継続作業での経緯と対処」で見直し。元案件の [Q-008](../past/261213-backlog-iteration12-discussion.md#q-008-bl-001-画面の通知-の扱い) で画面を除いた流れのみを検証すると決定)。
- **継続作業での経緯と対処**: 2026-12-15 に、ユーザーの問い (古いプロトコルの版を入手できないか) を受けて、VS Code の公開ソースを版ごとに調べ直しました (ソースを読んだだけで、実機での確認は未実施)。
    - agent host が名乗るプロトコルの版 (`registry.ts` の `PROTOCOL_VERSION`) は、1.134.0 が `0.8.0`、1.135.0 が `1.0.0`、1.136.0〜1.140.0 が `0.9.0`、1.141.0 が `0.10.0`、1.142.0〜1.150.0 が `1.1.0`〜`1.2.0` です。
    - 1.150.0 のクライアントが示す版は `1.x`、`0.10.0`、`0.9.0` です (`agentHostProtocolCompatibility.ts` の `getAgentHostClientProtocolVersions`)。
    - 1.134.0 の agent host は、`0.x` の版では minor まで一致する版だけを受け付けます (`negotiation.ts` の `isCompatibleProtocolVersion`)。1.150.0 のクライアントが示す版はどれも合わないため、`initialize` は `AHP_UNSUPPORTED_PROTOCOL_VERSION` で失敗し、VS Code の CLI から起動された場合は更新の方法 (`vscodeUpgradeMethod`) を返します (`protocolServerHandler.ts`)。1.135.0〜1.150.0 の agent host は、1.150.0 のクライアントの版を受け付けます。
    - このため、元案件の「公開版のどの組み合わせでも通知が出ない」(1.142.0〜1.150.0 だけを調べた結論) は成り立たず、接続先を 1.134.0 に固定すれば、今の公開版で画面の通知を試験できる見込みです。
    - 未確認の点: 1.150.0 のクライアントがこの応答で実際に通知を出すか、元案件の版の固定 (`VSCODE_CLI_INITIAL_AH_VERSION`) が 1.134.0 でも働くか、1.133.0 以前の版のプロトコルの版。
    - 2026-12-17 の継続案件 `261217-backlog-iteration26` ([261217-backlog-iteration26-overview.md](../past/261217-backlog-iteration26-overview.md)) で、WSLg に表示した Linux 版 VS Code 1.151.0 の Agents ウィンドウから、agent host を 1.134.0 に固定したコンテナーへ接続し、通知 (「Update Server」「Show Options」) と、更新の取得先に届かない構成・届く構成の「Update Server」の結果を確かめました。PR #347 で文書に反映し、対応済。「Show Options」の内容は未検証のまま文書に記載しています。

### 影響範囲とリスク

- **影響対象**: `docs/ja/vscode-remote-ssh.md`、`docs/en/vscode-remote-ssh.md` の検証済みの範囲 (「画面の通知は未確認」)
- **放置した場合のリスク**: 将来 VS Code のプロトコル版が上がった際、通知の文言や通知から更新までの操作手順が文書に不足します。

### 推奨される対応策

- **恒久対応案**: 接続先の agent host を 1.134.0 に固定し、新しいクライアント (1.150.0 以降の Agents ウィンドウ) で接続して、通知と更新の操作を、更新の取得先に届かない構成と届く構成の両方で確認します。過去の版の配布物は、版を指定して Microsoft の配布サーバーから取得できます。
    - クライアント: WSL では、Linux 版 VS Code (tar.gz) を `/tmp` などの作業用の場所に展開し、WSLg で画面を表示できます (専用の `--user-data-dir` と `--extensions-dir` を指定し、Windows 版の VS Code と `~/.vscode-server` に影響させない。`"update.mode": "none"`)。ふだん使いの Windows 版 VS Code の自動更新を止める必要はありません。
    - 接続先: 元案件と同じく、1.134.0 の CLI と配布物を置いたコンテナー (または WSL の `/tmp`) で agent host を起動し、版を固定します。
    - 今後 stable で受け付けるプロトコルの版の範囲 (`registry.ts` の `SUPPORTED_PROTOCOL_VERSIONS`、`agentHostProtocolCompatibility.ts`) が変わった場合も、同じ手順で変わる前の版を接続先にして試験できます。
- **参考情報**: [261213-backlog-iteration12-backlog.md](../past/261213-backlog-iteration12-backlog.md)、[261213-backlog-iteration12-design.md](../past/261213-backlog-iteration12-design.md) の第 3 章と第 3A 章、[261213-backlog-iteration12-discussion.md](../past/261213-backlog-iteration12-discussion.md#q-008-bl-001-画面の通知-の扱い) の Q-008、[docs/ja/vscode-remote-ssh.md](../../ja/vscode-remote-ssh.md) の検証済みの範囲

## BL-064 シェルの補完の確認の CI への追加 (zsh、fish、macOS、Git Bash)

### 概要と問題点

- **現状の事象**: 継続案件 `261216-backlog-iteration24` (`BL-057`) で加えたシェルの補完は、CI で bash (`ubuntu-latest`、`ubuntu-24.04-arm`) と PowerShell 5.1・7 (`windows-latest`) に読み込んで確かめています。zsh と fish は CI のランナーに入っていないため確認が飛ばされ、macOS の bash・zsh と Windows の bash (Git Bash) では確認を動かしていません。文書の検証済みの範囲では、これらを「未検証」と記載しています。
- **本来あるべき姿**: GitHub のランナーで動かせるシェルの補完が、CI で読み込まれて候補を確かめられていること。

### 経緯と見送り理由

- **摘出契機**: 継続案件 `261216-backlog-iteration24` の第 3 ゲートの前の残課題の確認で、ユーザーの介在なく CI で確かめられる未検証の項目として 2026-12-16 に追加。
- **今回の見送り理由**: 見送りではなく、継続案件 `261216-backlog-iteration25` の対象に加えました。
- **継続作業での経緯と対処**: 2026-12-16 の継続案件 `261216-backlog-iteration25` ([261216-backlog-iteration25-overview.md](../past/261216-backlog-iteration25-overview.md)) で対処 (`261216-backlog-iteration25`、[LADR-002](../past/261216-backlog-iteration25-lightadr.md#ladr-002-本案件の対象範囲とフェーズ)、[最終仕様](../past/261216-backlog-iteration25-design.md))。PR #340 で対応済。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml`、`scripts/check-completion.sh`、補完のスクリプト (`internal/cli/completion/`)、`docs/ja/cli-without-mcp.md`、`docs/en/cli-without-mcp.md` の検証済みの範囲
- **放置した場合のリスク**: zsh、fish、macOS の bash (3.2) と zsh、Git Bash での補完の不具合 (シェルの版の違いによる構文の非対応など) に気付けません。

### 推奨される対応策

- **恒久対応案**: Ubuntu のランナーに zsh と fish を入れて確認を動かし、macOS のランナー (`macos-latest`、`macos-26-intel`) と `windows-latest` の Git Bash でも `scripts/check-completion.sh` を動かします。通ったシェルを検証済みの範囲で「検証済」にします。
- **参考情報**: [docs/ja/cli-without-mcp.md](../../ja/cli-without-mcp.md) の検証済みの範囲、`scripts/check-completion.sh`

## BL-065 main への push の CI で失敗する時間に依存するテスト

### 概要と問題点

- **現状の事象**: `main` への push で動く CI が、PR では通ったテストでときどき失敗しています。`TestAskpass` (`ubuntu-latest`、2 回。3 回目のパスワードの読み取りが時間切れ)、`TestSlowAcksKeepSession` (`ubuntu-latest`。遅いが生きている相手でセッションが閉じられる)、`TestSearchFindDetails` (`windows-latest`。ディレクトリ `sub` の情報が `fs_list` と `search_find` で食い違う)、`TestFsReadTailLinesProc` (`ubuntu-24.04-arm`。`/proc/self/status` の末尾の行が食い違う) です。
- **本来あるべき姿**: 負荷のあるランナーでも、テストが時間の巡り合わせによらず通ること。

### 経緯と見送り理由

- **摘出契機**: 継続案件 `261216-backlog-iteration25` の第 3 ゲートの承認の後、リリースのワークフローの失敗を調べる中で、`main` への push の CI の失敗として 2026-12-17 に見つけました。
- **今回の見送り理由**: 見送りではなく、ユーザーの指示 (「不安定なテストはこのまま対策を」) で継続案件 `261216-backlog-iteration25` の対象に加えました。
- **継続作業での経緯と対処**: 2026-12-17 に継続案件 `261216-backlog-iteration25` ([261216-backlog-iteration25-overview.md](../past/261216-backlog-iteration25-overview.md)) で対処。`askpass` は、読み手が FIFO を開いた後、行を渡す前に次の FIFO へ置き換え、次の読み手が書き手のない古い FIFO を開かないようにしました。ほかの 3 件は、変わる値 (`/proc/self/status` の値、Windows のディレクトリの時刻) を比べないこと、停止の判定の時間を 1.5 秒に延ばすことで直しました。PR #344 で対応済。

### 影響範囲とリスク

- **影響対象**: `internal/askpass/askpass_unix.go`、`internal/server/stage3_ext_test.go`、`internal/tools/search_test.go`、`internal/channel/flight_test.go`
- **放置した場合のリスク**: `main` の CI の失敗が常態になり、本当の失敗に気付けません。`askpass` の競合は、`exec_sudo` で sudo が 2 回目以降のパスワードを尋ねたときに、5 秒待って失敗する形で実際の動作にも現れ得ます。

### 推奨される対応策

- **恒久対応案**: 上の対処のとおり。
- **参考情報**: `internal/askpass/askpass_unix.go` の `feed`
