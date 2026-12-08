<!--
生成元: agree-before-implement スキル
文書種別: 残課題一覧 (backlog)
最終更新日時: 2026-12-08 11:41:43 JST
最終更新エージェント: claude code (back-wsl、session_01KJc53TTm23iHoEaZWZ8FUL。再構築と整理は副エージェント Fable 5.2)
稼働 OS: Linux (WSL)
上流文書: 261208-backlog-iteration3-overview.md (全体管理文書)、261208-backlog-iteration3-discussion.md (検討用 Markdown)、261208-backlog-iteration3-lightadr.md (簡易 ADR)、261208-backlog-iteration3-design.md (最終仕様)、261207-multi-agent-iteration2-backlog.md (対策元の残課題一覧)。未作成の場合や、削除されている場合があります。
下流文書: なし。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。この文書は整理済みです。次の案件でこの文書を対策元にする場合は、各項目の状態と「継続作業での経緯と対処」を随時更新します。
-->

# 261208 残課題対策 3 残課題一覧

ファイル名: `261208-backlog-iteration3-backlog.md`

## 案件の識別

案件名: `261208-backlog-iteration3`  
作成日: `2026-12-08`  
整理状態: 整理済み

この文書は、案件 `261208-backlog-iteration3` の終わりの時点で残っている課題の一覧です。19 件あります。この案件で解決した事項と、仕様や制限として閉じた事項は含みません。

## 転記元

- [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の 24 件のうち、この案件で対策しなかった 8 件 (群 L の BL-045、BL-048、BL-049、BL-050、BL-051、BL-113 と、群 G の BL-119、BL-123) と、実施しなかった BL-111。課題 ID は、転記元のものを維持します。各項目の本文は、転記元からそのまま転記し、「継続作業での経緯と対処」だけを書き換えました。本文のファイルのパスと行番号は、転記元の時点のものです。
- 同じ転記元の、一部が残った 2 件 (BL-099、BL-124)。課題 ID は維持し、「概要と問題点」「影響範囲とリスク」「推奨される対応策」を、残りの範囲だけを示すように書き直しました。
- 転記元の BL-096 (未検証の項目の受け皿) で「維持」とした項目と、BL-098 で「未検証」の行を追記した項目を、必要な環境ごとにまとめ直した 5 件 (BL-143〜BL-147。最終仕様の 5.2)。文書の「未検証」の行が正で、この 5 件は、その行を環境ごとに引くための項目です。
- この案件の作業中に見つけた事項のうち、対策しなかった 3 件 (BL-141、BL-148、BL-149)。
- この案件で解決したため、含めない事項は次のとおりです。

| 課題 ID | 題名 | 結果 |
| --- | --- | --- |
| BL-138 | help_get の network のトピックの項目名が実際の出力と違う | 解決済み (PR #172) |
| BL-139 | 出力の上限の表の proc_list の行が実装と違い、svc_list がない | 解決済み (PR #172) |
| BL-140 | 開発ガイドの sudo の検証の表の見出しが規約と違う | 解決済み (PR #177) |
| BL-142 | セッションが接続の制限時間の後に終わる | 解決済み (PR #175、リリース v20261208.0.0。Q-019) |

Table: この案件で解決した作業中の摘出事項

- 転記元の課題のうち、この案件で解決または閉じたもの (BL-039、BL-046、BL-047、BL-052、BL-053、BL-096、BL-097、BL-098、BL-101、BL-114、BL-125、BL-127、BL-136) の結果は、転記元の各項目の「継続作業での経緯と対処」にあります。

## 残課題一覧

| 課題 ID | 題名 | 区分 | 優先度 / 影響度 | 状態 |
| --- | --- | --- | --- | --- |
| BL-045 | 転送の再開と更新時刻による比較 | 作業中摘出 / 機能追加 | 中 | 未着手 |
| BL-048 | ネットワーク ツールの TLS 引数の統一と接続先の指定 | 作業中摘出 / 機能追加 | 中 | 未着手 |
| BL-049 | 転送とプロキシの接続別の情報 | 作業中摘出 / 機能追加 | 低 | 未着手 |
| BL-050 | remote-dns の診断手段 | 作業中摘出 / 機能追加 | 低 | 未着手 |
| BL-051 | 名前解決アダプターの接続先リゾルバーへのフォールバック | 作業中摘出 / 機能追加 | 低 | 未着手 |
| BL-113 | ポート転送の宛先の拒否の規則がない | 作業中摘出 / 機能追加 | 低 | 未着手 |
| BL-099 | session の確認で、端末の先行入力の破棄を実際の端末で確認する | 作業中摘出 / 検証 | 中 | 未着手 |
| BL-111 | MCP とデータの公平な送信を実際の遅い SSH 経路で未検証 | 作業中摘出 / 検証 | 低 | 未着手 |
| BL-124 | sudo のコマンドの終了の残りの範囲 | 作業中摘出 / 検証 | 低 | 未着手 |
| BL-119 | VS Code スキルの実際の接続での未検証の範囲 | 作業中摘出 / 検証 | 中 | 未着手 |
| BL-123 | connect スキルの Windows の未検証の範囲 (BL-121 の残り) | 作業中摘出 / 検証 | 低 | 未着手 |
| BL-141 | macOS の amd64 のバイナリに自動テストがない | 作業中摘出 / 検証 | 低 | 未着手 |
| BL-143 | macOS の実機での未検証の項目 | 対策元からの再編 / 検証 | 中 | 未着手 |
| BL-144 | arm64 の実機での未検証の項目 | 対策元からの再編 / 検証 | 中 | 未着手 |
| BL-145 | Windows の接続先と Windows の手元の未検証の項目 | 対策元からの再編 / 検証 | 中 | 未着手 |
| BL-146 | 外部のサービス、サインイン、コンテナーの実行環境が要る未検証の項目 | 対策元からの再編 / 検証 | 低 | 未着手 |
| BL-147 | ユーザーの VS Code と画面の操作が要る未検証の項目 | 対策元からの再編 / 検証 | 中 | 未着手 |
| BL-148 | 開発ガイドのツールの追加の手順に、ヘルプの項目名のテストの記載がない | 作業中摘出 / 文書 | 低 | 未着手 |
| BL-149 | OpenSSH 8.4 で、偽装した問い合わせにパスワードを渡さないことが未確認 | 作業中摘出 / 検証 | 低 | 未着手 |

## BL-045 転送の再開と更新時刻による比較

### 概要と問題点

- **現状の事象**: 転送は、最初の単位を、常に `mode: overwrite` で位置 0 から送ります (`internal/bridge/transfer.go:402-408`)。エラーが起きると、部分ファイルを削除します (`transfer.go:415-417`、`:426`)。ファイルごとに、手元の全体のハッシュを計算し (`transfer.go:314`、`:504`)、`fs_manifest` は、接続先のツリーの全体のハッシュを計算します (`transfer.go:671-673`)。マニフェストに、更新時刻はありません (`internal/wire/wire.go:19-24`)。5[GB] のファイルの 95[%] で SSH が切れると、最初からやり直しになります。bridge は切断で終了するため、孤立した部分ファイルも残ります。変更のない 10[GB] のツリーを再び同期すると、20[GB] を読みます。小さなファイルは、1 つあたり少なくとも 3 回のツール呼び出しの往復がかかります。空のディレクトリとシンボリック リンクを送らないことは、文書化された制限です。更新時刻の保持と、余分なファイルの削除もありません。
- **本来あるべき姿**: 途中で切れた転送は、続きから再開できます。変更のないファイルは、内容を読まずに省略できます。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。機能追加であり、仕様の合意が必要です。
- **継続作業での経緯と対処**: [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261208-backlog-iteration3) では、対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261207-multi-agent-iteration2): [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。

### 影響範囲とリスク

- **影響対象**: `internal/bridge/transfer.go`、`internal/wire/wire.go`、`internal/tools/search.go` の `fs_manifest`、`fs_write` の `offset`
- **放置した場合のリスク**: 不安定な回線で、大きなファイル (code-server のアーカイブは約 225[MiB]) の転送が完了しません。同期のたびに、両端で全ファイルを読みます。

### 推奨される対応策

- **恒久対応案**: 失敗時に部分ファイルを残し、`fs_manifest` の SHA-256 が手元の先頭部分のハッシュと一致する場合に、続きから送ります (`fs_write` は、既に `offset` を受け付けます)。`ManifestEntry` に更新時刻を加えて保持し、サイズと更新時刻による簡易な比較を選べるようにします。
- **参考情報**: `internal/bridge/transfer.go:314`、`:402-426`、`:504`、`:671-673`、`internal/wire/wire.go:19-24`、[リファレンス](../../ja/reference.md) の「手元との転送 (bridge)」

## BL-048 ネットワーク ツールの TLS 引数の統一と接続先の指定

### 概要と問題点

- **現状の事象**: TLS の指定が、3 つのネットワーク ツールで異なります。`clientTLS` (`ca_cert`、クライアント証明書) を使うのは、`net_request_http` だけです (`internal/tools/net_tls.go:27-54`)。`handshakeTLS` が受け取るのは、`insecure` と `ServerName: host` だけです (`net_tls.go:57-58`)。`net_exchange` が公開するのは、`tls` と `insecure` だけです (`internal/tools/net_exchange.go:28-29`)。`net_check` は、常に `insecure=true` を使い (`internal/tools/net_check.go:104`)、その後、システムのルート証明書だけで検証します (`net_tls.go:90-93`)。特定のバックエンドが `www.example.com` に対して返す証明書を確かめるために `net_check targets=["10.0.0.5:443"]` を呼ぶと、SNI に「10.0.0.5」を送り、既定の証明書と検証エラーを受け取ります。プライベート CA や相互 TLS のサービスには、`net_exchange` では `insecure` なしで到達できません。`net_request_http` に、接続先を上書きする指定がないため、名前の背後の 1 台への HTTPS には、`insecure` が要ります。STARTTLS (SMTP、IMAP、PostgreSQL) と、`net_check`・`net_exchange` の UDP もありません。
- **本来あるべき姿**: 3 つのツールが、同じ TLS の引数 (`insecure`、`ca_cert`、`client_cert`、`client_key`、`server_name`) を受け付けます。接続するアドレスと、検証する名前を、別々に指定できます。

### 経緯と見送り理由

- **摘出契機**: 管理・ネットワーク・プロセスのレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261208-backlog-iteration3) では、対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261207-multi-agent-iteration2): [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。

### 影響範囲とリスク

- **影響対象**: `internal/tools/net_tls.go`、`net_http.go`、`net_exchange.go`、`net_check.go`
- **放置した場合のリスク**: 負荷分散の背後の個別のノードや、プライベート CA の環境の診断で、`insecure` を使うしかなく、証明書の問題を切り分けられません。

### 推奨される対応策

- **恒久対応案**: TLS の引数を、1 つの埋め込みの構造体にまとめ、1 つの関数で、3 つのツールの設定を作ります。`net_request_http` に `connect_to` を追加します。STARTTLS と UDP は、需要に応じて検討します。
- **参考情報**: `internal/tools/net_tls.go:27-58`、`:90-93`、`internal/tools/net_exchange.go:28-29`、`internal/tools/net_check.go:104`

## BL-049 転送とプロキシの接続別の情報

### 概要と問題点

- **現状の事象**: `forward_status` と `proxy_status` のイベントが持つのは、開始時の結果だけで、`Info` が持つのは、件数だけです (`internal/forward/bridge.go:22-40`、`internal/clientproxy/gateway.go:33-38`)。`Relay` は、`io.Copy` のバイト数を捨て、終了のイベントもありません (`internal/channel/relay.go:75`)。転送にはアイドルの時間制限がないため、枠が埋まったとき (BL-024)、利用者は、どの接続がアイドルか止まっているか、どれだけ開いているか、どれだけ運んだかを知る手段がありません。
- **本来あるべき姿**: 状態のツールで、開いている接続ごとの宛先、経過時間、転送量、終了の原因が分かります。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261208-backlog-iteration3) では、対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261207-multi-agent-iteration2): [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。

### 影響範囲とリスク

- **影響対象**: `internal/channel/relay.go`、`internal/forward/bridge.go`、`internal/clientproxy/gateway.go`、`forward_status`、`proxy_status`
- **放置した場合のリスク**: 転送の枠の枯渇や遅延の原因を、利用者もエージェントも特定できません。

### 推奨される対応策

- **恒久対応案**: `Relay` が、方向ごとのバイト数と、終了の原因を返すようにします。終了のイベントを記録し、`Snapshot` に、開いている接続 (ID、宛先、経過時間、バイト数) を載せます。
- **参考情報**: `internal/channel/relay.go:75`、`internal/forward/bridge.go:22-40`、`internal/clientproxy/gateway.go:33-38`

## BL-050 remote-dns の診断手段

### 概要と問題点

- **現状の事象**: remote-dns は、チャネル上の機能のうち、どちらの端にも診断の手段がない、唯一の機能です。bridge 側のリゾルバーには、履歴、ログ、状態のいずれもありません (`internal/remotedns/resolver.go:20-37`)。接続先側の `internal/remotedns/target.go` は、操作ログを使いません (`internal/clientproxy/target.go:229-244` と `internal/forward/target.go:90-92` は使います)。bridge の初期化応答の案内は、DNS に触れません (`internal/bridge/bridge.go:405-423`)。接続先のプログラムが `EAI_AGAIN` を受け取っても、bridge 側のリゾルバーの時間切れ (3[s])、NXDOMAIN、ストリームの上限のどれが原因かを区別できません。唯一の手段は、接続先の標準エラーへの `REMOTE_HANDS_DNS_TRACE` です。接続先が手元のネットワークの名前を引いた記録も残りません。
- **本来あるべき姿**: 名前解決の結果と失敗の理由を、ツールと操作ログで確認できます。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261208-backlog-iteration3) では、対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261207-multi-agent-iteration2): [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。

### 影響範囲とリスク

- **影響対象**: `internal/remotedns/resolver.go`、`internal/remotedns/target.go`、`internal/bridge/bridge.go`
- **放置した場合のリスク**: 閉鎖環境での CLI 型エージェントや拡張機能の通信の不調を、切り分けられません。接続先から手元のネットワークへの名前の問い合わせを、後から確認できません。

### 推奨される対応策

- **恒久対応案**: `channel.History` と `Snapshot` を使った `dns_status` ツール (名前、アドレス族、結果) と、接続先側の操作ログのイベントを追加します。
- **参考情報**: `internal/remotedns/resolver.go:20-37`、`internal/remotedns/target.go`、[接続元を使う名前解決](../../ja/remote-dns.md)

## BL-051 名前解決アダプターの接続先リゾルバーへのフォールバック

### 概要と問題点

- **現状の事象**: `LD_PRELOAD` のアダプターは、数値のアドレス、`localhost`、`AI_NUMERICHOST` だけを、本来の `getaddrinfo` へ回します (`internal/remotedns/assets/preload.c:64-68`)。`ERR NONAME` は、`EAI_NONAME` を返します (`preload.c:76`)。`--remote-dns` を指定すると、`exec_run` と `job_start` のすべての子プロセスが、接続先の `/etc/hosts` や内部の DNS だけにある名前を引けなくなります。または、手元のネットワークにある同名のホストを、黙って受け取ります。`docs/ja/remote-dns.md:318`、`:320` に、制限として記載があります。
- **本来あるべき姿**: 手元で解決できなかった名前は、接続先のリゾルバーで解決を試みます (選択式)。

### 経緯と見送り理由

- **摘出契機**: 多重化チャネルと bridge のレビュー。確認方法は読解です。文書化された制限で、解除の候補です。
- **今回の見送り理由**: 読み取りのみのレビューのため、対策していません。
- **継続作業での経緯と対処**: [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261208-backlog-iteration3) では、対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261207-multi-agent-iteration2): [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。

### 影響範囲とリスク

- **影響対象**: `internal/remotedns/assets/preload.c`、`--remote-dns` を指定した接続先のすべての子プロセス
- **放置した場合のリスク**: `--remote-dns` を有効にすると、接続先の内部の名前に依存するビルドやテストが失敗します。

### 推奨される対応策

- **恒久対応案**: `ERR NONAME` のときに、元の引数で `real_gai` を呼んでから失敗にします。接続先の DNS が応答しない場合に、その時間切れが加わるため、起動オプションで選べる形にします。
- **参考情報**: `internal/remotedns/assets/preload.c:64-76`、`docs/ja/remote-dns.md:317-320`

## BL-113 ポート転送の宛先の拒否の規則がない

### 概要と問題点

- **現状の事象**: bridge の HTTP プロキシには、許可の規則 (`--proxy-allow-host`) と拒否の規則 (`--proxy-deny-host`) があります。ポート転送には、許可の規則 (BL-059 の後の名前で `--forward-local-allow-host`、`--forward-remote-allow-host`) だけがあります (`internal/bridge/bridge.go`)。
- **本来あるべき姿**: 未定 (整理の段階で詳細化します)。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-059 の調査 (Q-021 の作成時)。確認方法は読解です。
- **今回の見送り理由**: 機能の追加で、この案件の範囲 (構成の整理) の外のため。
- **継続作業での経緯と対処**: [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261208-backlog-iteration3) では、対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261207-multi-agent-iteration2): [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 A) のため対策していません。

## BL-099 session の確認で、端末の先行入力の破棄を実際の端末で確認する

### 概要と問題点

前面のセッションは、確認の表示の前に、端末の未読の入力を破棄します (Linux は `tcflush`、macOS は `TIOCFLUSH`、Windows は `FlushConsoleInputBuffer`。`internal/term`)。

- **現状の事象**: 次は確かめました。
    - Linux と macOS: 実際の疑似端末での自動テスト (`TestFlushInputDiscardsUnreadInput`。WSL2、CI の ubuntu-latest と macos-latest)。
    - Windows: Windows 11 Pro for Workstations (10.0.26300.10075) の Windows PowerShell 5.1 の実際のコンソールで、確認の前に入力した `y` と Enter が承認にならないこと、Enter だけで拒否になること、確認の後の `y` で承認になること。
    - 残っているのは、PowerShell 7.7.0 のコンソールでの同じ確認です。`docs/ja/cli-without-mcp.md` と `docs/en/cli-without-mcp.md` の検証済みの範囲の「同上 (PowerShell 7.7.0)」の行は「未検証」です。
- **本来あるべき姿**: PowerShell 7.7.0 のコンソールでも、同じ 3 つの結果が確かめられ、文書の行が「検証済」になっています。

### 経緯と見送り理由

- **摘出契機**: 261203-review-remediation の BL の対策で、検証できなかった範囲として判明しました。
- **今回の見送り理由**: 実機または追加の環境が必要で、この案件の範囲 (回帰テストと CI による検証) を超えるためです。
- **継続作業での経緯と対処**: [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261208-backlog-iteration3) では、疑似端末での自動テスト (Linux、macOS) を加え、Windows PowerShell 5.1 の実際のコンソールで確かめました (PR #180)。PowerShell 7.7.0 のコンソールでの確認は、手順が実施されなかったため、残っています。この項目は、残りの範囲だけを示すように「概要と問題点」を書き直しています。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261207-multi-agent-iteration2): [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 M。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](261208-backlog-iteration3-design.md) の 4.2 で方針を確定しました。疑似端末での自動テストを加え、Windows は実際のコンソールでの手作業で確かめます。対応中です。

### 影響範囲とリスク

- **影響対象**: `internal/term/flush_windows.go`、Windows で前面の `backscratcher session` と `--confirm` を使う利用者。`docs/ja/cli-without-mcp.md` と `docs/en/cli-without-mcp.md` の検証済みの範囲
- **放置した場合のリスク**: 低いと考えます。コンソールの入力バッファーの破棄は、シェルの種類ではなくコンソールに対する操作で、Windows PowerShell 5.1 では確かめられています。PowerShell 7.7.0 から起動した場合の結果は、記録がありません。

### 推奨される対応策

- **恒久対応案**: Windows の利用者が、PowerShell 7.7.0 のコンソールで、この案件の最終仕様の 4.2 の手順 1〜6 を実施します (端末 1 で前面のセッションを起動し、確認の前に `y` と Enter を入力してから、端末 2 で `backscratcher call fs_remove` を実行する)。使う `backscratcher.exe` は、v20261208.0.0 以降 (BL-142 の修正を含むもの) にします。結果で、日英の文書の行を書き換えます。
- **参考情報**: PR #180、この案件の最終仕様 `261208-backlog-iteration3-design.md` の 4.2、全体管理文書の「反映と検証の記録」の BL-099 の行

## BL-111 MCP とデータの公平な送信を実際の遅い SSH 経路で未検証

### 概要と問題点

- **現状の事象**: BL-026 (PR #83) の、送ったバイト数による公平な送信と、進まない書き込みの監視は、速度を抑えたパイプの試験 (`internal/channel/fair_test.go`) で確かめました。実際の遅い SSH 経路での、`transfer_push` とポート転送の共存と、30[s] を超える 1 つのメッセージの書き込みは確かめていません。race detector の下では、データの次のフレームを待つ時間 (1[ms]) に間に合わないことが多く、データの割合は約 8% に下がりました (試験の下限は 1/20)。
- **本来あるべき姿**: 実際の遅い経路で、転送中もポート転送と MCP の応答が止まらないことが確かめられています。

### 経緯と見送り理由

- **摘出契機**: 261204-remediation-phase4 の BL-026 の作業。
- **今回の見送り理由**: 帯域を絞った SSH の実機の環境がないため。
- **継続作業での経緯と対処**: [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261208-backlog-iteration3) では、実施していません (Q-011 で選択肢 G が選ばれなかったため。LADR-007)。文書の「未検証」の記載は変えていません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261207-multi-agent-iteration2): [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 M。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](261208-backlog-iteration3-design.md) の 4.6 で方針を確定しました。この案件では実施しません。未検証のまま、案件の終わりに継続案件の残課題一覧へ転記します。検討中のままです。

### 影響範囲とリスク

- **影響対象**: `internal/channel/channel.go` の書き込み側、`internal/channel/meter.go`、`internal/bridge/bridge.go` の `process`
- **放置した場合のリスク**: CPU の負荷が高い環境では、データの割合が公平な値より下がる場合があります。

### 推奨される対応策

- **恒久対応案**: 帯域を絞った経路 (例: `tc` で制限した SSH) で、大きな `transfer_push` の最中のポート転送の速度と MCP の応答時間を測ります。データの割合が下がる場合は、ストリームが次のフレームを書き込みの完了を待たずに積める形 (送信の先読み) を検討します。
- **参考情報**: PR #83、`internal/channel/fair_test.go`

## BL-124 sudo のコマンドの終了の残りの範囲

### 概要と問題点

- **現状の事象**: パスワードが必要な `sudo` で起動した root のコマンドは、タイムアウト、キャンセル、`job_stop` では終了します (CI の `sudo` ジョブ。ubuntu-latest の sudo-rs 0.2.13 と、ubuntu-24.04 の従来の sudo 1.9.15p5。`use_pty` なしとあり。`pty` のジョブから起動した場合を含む)。残っているのは次の 2 点です。
    - 接続の終了時の終了が未検証です。接続の終了時は `sudo -n` で kill するため (`password` の askpass は呼び出しの終了時に片付けます)、パスワードが必要な接続先ではコマンドが残る場合があります。この動作は、`docs/ja/development.md` の「sudo のコマンドの終了」に制限として書かれ、検証済みの範囲の表の「パスワードが必要な `sudo` での、接続の終了時の終了」の行は「未検証」です。
    - sudo-rs が sudoers の `timestamp_timeout=0` と `use_pty` を適用したかは、個別には確かめていません (同じ表の `use_pty` の行に記載)。従来の sudo でも同じテストが通っています。
- **本来あるべき姿**: 未定です。接続の終了時にも、パスワードが必要な `sudo` のコマンドを終了させるか (パスワードを接続の終了まで保持する設計の変更が要ります)、制限として確定して「未検証」の行を制限だけにするかを決めます。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-109 の範囲の決定と検証。確認方法は CI のログです。
- **今回の見送り理由**: 最終仕様の範囲外のため。
- **継続作業での経緯と対処**: [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261208-backlog-iteration3) では、従来の sudo での CI と、`pty` のジョブから起動した sudo の自動テストを加えました (PR #177)。パスワードが必要な sudo での接続の終了時の終了は、Q-011 で選択肢 H (設計の変更) が選ばれなかったため、実施していません (LADR-007)。この項目は、残りの範囲だけを示すように「概要と問題点」を書き直しています。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261207-multi-agent-iteration2): [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 F) のため対策していません。
  - 2026-12-08 (261208-backlog-iteration3): 継続案件 [261208-backlog-iteration3-overview.md](261208-backlog-iteration3-overview.md) の対象 (Q-001 の群 M。LADR-002)。検討中です。
  - 2026-12-08 (261208-backlog-iteration3): 最終仕様 [261208-backlog-iteration3-design.md](261208-backlog-iteration3-design.md) の 4.4 で方針を確定しました。従来の sudo での CI のジョブと、`pty` のジョブから起動した sudo の自動テストを加えます。接続の終了時の終了は未検証のまま残します。対応中です。

### 影響範囲とリスク

- **影響対象**: `exec_sudo` と、`sudo` を指定した管理ツール (`internal/proc`、`internal/tools/exec.go`)。`docs/ja/development.md` と `docs/en/development.md` の「sudo のコマンドの終了」
- **放置した場合のリスク**: パスワードが必要な `sudo` の接続先で、接続が切れた後に root のコマンドが動き続ける場合があります。

### 推奨される対応策

- **恒久対応案**: 接続の終了時の kill を、パスワードが必要な `sudo` でも行うかを決めます。行う場合は、パスワードの保持の期間を延ばす設計を、検討用 Markdown の Q で確認します (この案件の Q-011 の選択肢 H)。行わない場合は、CI の `sudo` ジョブに、接続の終了の後にコマンドが残ることを確かめるテストを加え、行を「検証済」(制限のとおりに残ること) に書き換えます。
- **参考情報**: PR #116、PR #177、`.github/workflows/ci.yml` の `sudo` ジョブ、`internal/server/sudo_test.go`、この案件の最終仕様の 4.4

## BL-119 VS Code スキルの実際の接続での未検証の範囲

### 概要と問題点

- **現状の事象**: BL-066、新規 A、新規 B (PR #106、#108) の動作は、自動試験と、Oracle Linux 8.10 の一時コンテナでの ssh による代替で確認しました。次は未検証です。
    - VS Code のクライアント (Remote - SSH) から接続したときに、VS Code Server、agent host、サーバーが起動するターミナルのシェルへ、印 `REMOTE_HANDS_VSCODE_SKILL=1` が引き継がれること
    - `status.sh` の agent host の supervisor の検査の分岐 (印のある supervisor だけを対象にする)
    - Oracle Linux 9 と 10、arm64 の実機
    - remote-hands の `transfer_push`、`job_start`、`forward_open` を通した手順全体 (`umask 002` の利用者を含む)
- **本来あるべき姿**: VS Code のクライアントからの接続で上の各点を確かめ、`docs/ja/vscode-remote-ssh.md` の検証済みの範囲を更新する。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-066 と新規 A の検証 (副エージェントの報告)。確認方法は検証の報告です。
- **今回の見送り理由**: 一時コンテナには GUI の VS Code から接続していないため。
- **継続作業での経緯と対処**: [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261208-backlog-iteration3) では、対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261207-multi-agent-iteration2): [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 G) のため対策していません。

## BL-123 connect スキルの Windows の未検証の範囲 (BL-121 の残り)

### 概要と問題点

- **現状の事象**: BL-074 と BL-121 (PR #109、#118) で、Windows 11 (ビルド 26300.9974、amd64、OpenSSH_for_Windows 9.5p2) の既定のシェルが cmd、Windows PowerShell 5.1、PowerShell 7.7.0 の場合と、その機械自身を中継にした ProxyJump の経路を確かめました。次は未検証です。
    - Windows Server、arm64、ほかの OpenSSH の版
    - 既定のシェルが bash などの場合 (`detect.sh` は `shell=unknown (...)` を出す)
    - 中継のシェルが評価する入れ子の経路 (WSL などを中継にする経路)
    - `probe.sh` は起動の応答だけを確かめ、オプションの値 (空白や `"` を含むもの) がそのまま届いたかは確かめていない
- **本来あるべき姿**: 上の環境で `detect.sh`、`deploy.sh`、`probe.sh` を確かめ、利用ガイドの検証済みの範囲を更新する。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-121 の範囲の決定 (最終仕様の範囲外) と検証。確認方法は検証の記録です。
- **今回の見送り理由**: 検証に使える環境がないため。
- **継続作業での経緯と対処**: [261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の同じ課題 ID から転記しました (それより前の経緯は転記元を参照)。この案件 (261208-backlog-iteration3) では、対象外としました (Q-001 で群 J、K、M、N が選ばれたため。LADR-002)。対策していません。
  - 2026-12-06 (261206-wsl-auto-remediation): [261206-remediation-phase7-backlog.md](../past/261206-remediation-phase7-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (WSL のみで自動で進められる課題として選ばれなかったため)。
  - 2026-12-07 (261206-backscratcher-rename): [261206-wsl-auto-remediation-backlog.md](../past/261206-wsl-auto-remediation-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (BL-117 だけを対象としたため)。
  - 2026-12-07 (261207-multi-agent-remediation): 継続案件 [261207-multi-agent-remediation-overview.md](../past/261207-multi-agent-remediation-overview.md) では対象外としました (LADR-002。ユーザーが群 B〜E を選択)。この案件の残課題一覧へ転記する予定です。
  - 2026-12-07 (261207-multi-agent-remediation): [261206-backscratcher-rename-backlog.md](../past/261206-backscratcher-rename-backlog.md) の同じ課題 ID から転記しました。この案件では、対策していません (群 A、F、G は対象に選ばれなかったため。LADR-002)。
  - 2026-12-08 (261207-multi-agent-iteration2): [261207-multi-agent-remediation-backlog.md](../past/261207-multi-agent-remediation-backlog.md) の同じ課題 ID から転記しました。この案件 (261207-multi-agent-iteration2) では、範囲外 (LADR-002、群 G) のため対策していません。

## BL-141 macOS の amd64 のバイナリに自動テストがない

### 概要と問題点

- **現状の事象**: リリースは `darwin-amd64` のバイナリを配布しています (`Makefile` の `TARGETS`)。CI の macos-latest は arm64 (`macos-26-arm64`) で、macOS の amd64 での `go test` は実行されていません。ubuntu-latest の `make vet-cross` は、macOS 向けの `go vet` を行います。Linux は amd64 と arm64、Windows は amd64 で `go test` が動いています。
- **本来あるべき姿**: 配布するバイナリの種類ごとに自動テストがあるか、検証済みの範囲に「未検証」として書かれています。

### 経緯と見送り理由

- **摘出契機**: この案件のフェーズ 1 の調査 (CI の実行環境の確認)。確認方法は CI のログ (`main` の実行 47928389895) と読解です。
- **今回の見送り理由**: Q-016 は arm64 の Linux と Windows だけを扱い、macOS の amd64 は範囲に含めませんでした。

### 影響範囲とリスク

- **影響対象**: `.github/workflows/ci.yml` の `test` ジョブの行列、`darwin-amd64` のバイナリの利用者
- **放置した場合のリスク**: amd64 の macOS でだけ起きる不具合 (アーキテクチャーに依存するシステム コールなど) が、リリースの前に見つかりません。macOS は手元 (bridge) としての利用だけです。

### 推奨される対応策

- **恒久対応案**: GitHub Actions の Intel の macOS のランナー (利用できるラベルを確認します) を `test` ジョブの行列に加えるか、各文書の検証済みの範囲に「macOS の amd64: 未検証」を明記します。同じ判断は、Windows の arm64 (`windows-11-arm`。Q-016 で加えないと決定) にも当てはまります。
- **参考情報**: `Makefile` の `TARGETS`、この案件の Q-016、`docs/ja/development.md` の CI の節

## BL-143 macOS の実機での未検証の項目

### 概要と問題点

- **現状の事象**: 次の項目が、文書の検証済みの範囲で「未検証」です。CI の macos-latest (`macos-26-arm64`) の自動テストは動いています。
    - U-15: macOS の実機での接続 (`reference.md`、`client-proxy.md`、`port-forward.md`、`cli-without-mcp.md`、`ssh-password.md`、`ssh-proxy.md`、`session-env.md`、`code-server.md` の macOS の行)
    - U-14: VS Code Remote - SSH のスキルの `fetch.sh` の macOS での動作 (`vscode-remote-ssh.md`)
- **本来あるべき姿**: macOS の実機を手元にして、各機能 (bridge での接続、ポート転送、クライアント経由のプロキシ、ssh-pass、経路プロキシ、セッション環境、CLI での利用、各スキルの手元側の手順) が確かめられ、行が「検証済」になっています。

### 経緯と見送り理由

- **摘出契機**: 対策元の BL-096 (未検証の項目の受け皿) の対策。[261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の BL-096 と、この案件の Q-013、Q-015、最終仕様の 5.2 の「未検証の項目の受け皿」の表から起票しました。
- **今回の見送り理由**: Q-013 で「維持」に分類されました (必要な環境が、この案件で使える環境にないため。LADR-008)。文書の「未検証」の行は残しています。

### 影響範囲とリスク

- **影響対象**: macOS を手元にする利用者。`docs/ja` と `docs/en` の上記の文書の検証済みの範囲
- **放置した場合のリスク**: macOS に固有の不具合 (端末、キーチェーンのない資格情報の保存、BSD 系のコマンドの違い) が、利用者の環境で初めて見つかります。

### 推奨される対応策

- **恒久対応案**: macOS の実機 (arm64) を用意し、文書ごとの手順を実施して、行を書き換えます。`fetch.sh` は、CI の macos-latest で実行する方法もあります (VS Code の配布物の取得が要ります)。
- **参考情報**: この案件の検討用 Markdown の Q-013 (U- の項目) と Q-015 (P- の項目) の表、最終仕様の 5.2。行番号は `main` の `c37f407` のもので、現在の行は項目の内容で探します

## BL-144 arm64 の実機での未検証の項目

### 概要と問題点

- **現状の事象**: arm64 の Linux での `go vet` と `go test` は、CI の `ubuntu-24.04-arm` で動いています (PR #169)。次の項目が「未検証」です。
    - U-01 の実機の部分: arm64 の実機への SSH 経由の接続と配置 (`reference.md`、`session-env.md`、`client-proxy.md`、`port-forward.md`、`user-guide.md` の arm64 の行)
    - U-16: arm64 の実機での各スキル (`code-server.md`、`remote-dns.md`、`vscode-remote-ssh.md`) と、Windows の arm64
- **本来あるべき姿**: arm64 の接続先 (Linux) へ SSH 経由で配置と接続ができ、各スキル (code-server、remote-dns、VS Code Remote - SSH) が動くことが確かめられています。Windows の arm64 は、対象にするかを決めます。

### 経緯と見送り理由

- **摘出契機**: 対策元の BL-096 (未検証の項目の受け皿) の対策。[261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の BL-096 と、この案件の Q-013、Q-015、最終仕様の 5.2 の「未検証の項目の受け皿」の表から起票しました。
- **今回の見送り理由**: Q-013 で「維持」に分類されました (必要な環境が、この案件で使える環境にないため。LADR-008)。文書の「未検証」の行は残しています。

### 影響範囲とリスク

- **影響対象**: arm64 の接続先の利用者。`linux-arm64` と `windows-arm64` のバイナリ、remote-dns の arm64 のライブラリ、各スキルの arm64 の配布物の選択
- **放置した場合のリスク**: スキルが arm64 の配布物を正しく選べない、または arm64 のライブラリが読み込めない不具合が、利用者の環境で初めて見つかります。

### 推奨される対応策

- **恒久対応案**: arm64 の Linux の機械 (実機、またはクラウドの仮想マシン) を用意し、connect スキルの配置と各スキルの導入の手順を実施します。CI の arm64 のランナーでスキルの導入までを確かめる方法もあります (別の作業として検討します)。
- **参考情報**: この案件の検討用 Markdown の Q-013 (U- の項目) と Q-015 (P- の項目) の表、最終仕様の 5.2。行番号は `main` の `c37f407` のもので、現在の行は項目の内容で探します

## BL-145 Windows の接続先と Windows の手元の未検証の項目

### 概要と問題点

- **現状の事象**: 次の項目が「未検証」です。BL-123 (connect スキルの Windows の未検証の範囲) と範囲が重なります。
    - U-02 の実機の部分: Windows Server の実機への SSH 経由の接続と各スキル (自動テストは CI の windows-latest の Windows Server 2025 で動いています)
    - U-12: Windows の接続先での、PowerShell 7 とほかの HTTP クライアントの、クライアント経由のプロキシ (`client-proxy.md`)
    - U-13: Windows の手元から ssh 経由の接続先での `session` と `call` (`cli-without-mcp.md`)
    - U-17: Windows の接続先の残り (既定のシェルが bash、入れ子の経路、ドメイン ユーザー、ほかの OpenSSH の版。`user-guide.md`)
    - U-21: Windows の接続先での Copilot CLI と Copilot Chat の remote-dns (`remote-dns.md`)
    - P-02、P-03: Windows の remote-dns の、IPv6 だけの環境と、単一ラベルの名前 (`remote-dns.md`。この案件で「未検証」の行を追記)
    - P-04: Windows の管理者でない接続ユーザーの、パスワード認証でのログオン (`user-guide.md`。この案件で「未検証」の行に追記)
- **本来あるべき姿**: それぞれの構成で動作が確かめられているか、対象外として制限に書かれています。

### 経緯と見送り理由

- **摘出契機**: 対策元の BL-096 (未検証の項目の受け皿) の対策。[261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の BL-096 と、この案件の Q-013、Q-015、最終仕様の 5.2 の「未検証の項目の受け皿」の表から起票しました。
- **今回の見送り理由**: Q-013 で「維持」に分類されました (必要な環境が、この案件で使える環境にないため。LADR-008)。文書の「未検証」の行は残しています。 Hyper-V の仮想マシン `test-bed` は、ほかのセッションが使用中でした (LADR-001)。U-12 と U-13 は、back-win だけでも実施できます。

### 影響範囲とリスク

- **影響対象**: Windows の接続先と Windows の手元の利用者。`docs/ja` と `docs/en` の上記の文書
- **放置した場合のリスク**: Windows に固有の構成 (既定のシェル、ドメイン、IPv6 だけ) での不具合が、利用者の環境で初めて見つかります。

### 推奨される対応策

- **恒久対応案**: U-12 と U-13 は back-win で実施します (U-12 は接続先を同じ機械の `backscratcher.exe` に、U-13 は back-win から WSL の sshd のコンテナーへ接続)。ほかは、`test-bed` が使える時点で、BL-123 とあわせて実施します。Windows Server の実機、ドメイン、IPv6 だけの環境は、用意できるかをユーザーに確認します。
- **参考情報**: この案件の検討用 Markdown の Q-013 (U- の項目) と Q-015 (P- の項目) の表、最終仕様の 5.2。行番号は `main` の `c37f407` のもので、現在の行は項目の内容で探します。BL-123

## BL-146 外部のサービス、サインイン、コンテナーの実行環境が要る未検証の項目

### 概要と問題点

- **現状の事象**: 次の項目が「未検証」です。
    - U-10: Docker Engine を経路にした接続 (`container.md`)
    - U-11: `kubectl` と Kubernetes (`container.md`)
    - U-18: Basic 以外の認証を求めるプロキシと、cntlm を挟む方法 (`client-proxy.md`、`ssh-proxy.md`)。経路プロキシが Basic を提示しない場合のエラーの文は、この案件で直しました (PR #171)
    - U-19: Copilot の SDK の内部と、拡張ホストの拡張機能が直接行う名前解決 (`remote-dns.md`)
    - U-23: Copilot と BYOK の残り (認証の期限切れの後、複数の接続、通常の TCP の SSH の経路、`chat.utilityModel`、実際の Azure OpenAI。`coding-agents.md`)
    - U-24: agy、Claude Code、Codex、Grok の、接続先への配置、認証、推論 (`coding-agents.md`)
    - P-05、P-06: Linux の画面の中の Copilot Chat での補助用のモデルと、code-server のターミナルでの BYOK を使う対話モードの Copilot CLI (`coding-agents.md`。この案件で「未検証」の行を追記)
- **本来あるべき姿**: それぞれの構成で動作が確かめられているか、対象外として制限に書かれています。

### 経緯と見送り理由

- **摘出契機**: 対策元の BL-096 (未検証の項目の受け皿) の対策。[261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の BL-096 と、この案件の Q-013、Q-015、最終仕様の 5.2 の「未検証の項目の受け皿」の表から起票しました。
- **今回の見送り理由**: Q-013 で「維持」に分類されました (必要な環境が、この案件で使える環境にないため。LADR-008)。文書の「未検証」の行は残しています。 U-10 は、CI の ubuntu-latest の Docker Engine で実施できます。

### 影響範囲とリスク

- **影響対象**: コンテナーの経路、認証付きのプロキシ、Copilot と各エージェントの利用者。`docs/ja` と `docs/en` の上記の文書
- **放置した場合のリスク**: 外部のサービスの版の更新で、手順が動かなくなっても気付けません。

### 推奨される対応策

- **恒久対応案**: U-10 は、CI の `skills` ジョブに `deploy.sh` と `probe.sh` の Docker Engine での実行を加えます。U-11 は kind を使う方法があります (作業量が大きい)。U-18 は NTLM のプロキシをコンテナーで用意します。U-19 は対象を列挙できないため、対象外として制限に書くことを検討します。U-23、U-24、P-05、P-06 は、ユーザーのサインインが要るため、ユーザーの立ち会いで実施します。
- **参考情報**: この案件の検討用 Markdown の Q-013 (U- の項目) と Q-015 (P- の項目) の表、最終仕様の 5.2。行番号は `main` の `c37f407` のもので、現在の行は項目の内容で探します

## BL-147 ユーザーの VS Code と画面の操作が要る未検証の項目

### 概要と問題点

- **現状の事象**: 次の項目が「未検証」です。BL-119 (VS Code スキルの実際の接続での未検証の範囲) と範囲が重なります。
    - U-22: CLI での利用の、ブラウザーの code-server、手元の VS Code、エージェントの認証と推論 (`cli-without-mcp.md`)
    - U-25: VS Code の実際のクライアントが要る項目 (`update.mode`、接続中の版の更新の要求、`start.sh --commit` の実機での接続、印の引き継ぎ、既定の 3 時間、`ssh-key.sh`。`vscode-remote-ssh.md`)
    - P-01: Copilot CLI の `still waiting on ide` が解消するか (`vscode-remote-ssh.md`。この案件で「未検証」の行を追記)
- **本来あるべき姿**: ユーザーの VS Code とブラウザーの操作で、それぞれの動作が確かめられ、行が「検証済」になっています。

### 経緯と見送り理由

- **摘出契機**: 対策元の BL-096 (未検証の項目の受け皿) の対策。[261207-multi-agent-iteration2-backlog.md](261207-multi-agent-iteration2-backlog.md) の BL-096 と、この案件の Q-013、Q-015、最終仕様の 5.2 の「未検証の項目の受け皿」の表から起票しました。
- **今回の見送り理由**: Q-013 で「維持」に分類されました (必要な環境が、この案件で使える環境にないため。LADR-008)。文書の「未検証」の行は残しています。

### 影響範囲とリスク

- **影響対象**: VS Code Remote - SSH と code-server のスキルの利用者。`docs/ja` と `docs/en` の上記の文書
- **放置した場合のリスク**: VS Code の版の更新で、スキルの手順が動かなくなっても気付けません。

### 推奨される対応策

- **恒久対応案**: BL-119 とあわせて、ユーザーの VS Code の操作の手順を作り、ユーザーが実施します。結果で文書の行を書き換えます。
- **参考情報**: この案件の検討用 Markdown の Q-013 (U- の項目) と Q-015 (P- の項目) の表、最終仕様の 5.2。行番号は `main` の `c37f407` のもので、現在の行は項目の内容で探します。BL-119

## BL-148 開発ガイドのツールの追加の手順に、ヘルプの項目名のテストの記載がない

### 概要と問題点

- **現状の事象**: この案件の PR #172 で、`help_get` のトピック (`internal/tools/help/*.md`) の上限に関する項目名が、ツールのスキーマの項目名と一致することを確かめるテスト (`internal/tools/help_schema_test.go` の `TestHelpLimitFieldsAreSchemaFields`) を加えました。`docs/ja/development.md` の「ツールの追加」の手順 (手順 6 の「`internal/tools/help/*.md` の該当トピックを更新します」) と、英語版には、このテストの記載がありません。最終仕様の 6 (知見の反映計画) は、開発ガイドの「ツールの追加」への反映を予定していました。
- **本来あるべき姿**: 開発ガイドの「ツールの追加」に、ヘルプのトピックに書く項目名はスキーマと一致させること、一致はテストで確かめられることが書かれています。

### 経緯と見送り理由

- **摘出契機**: この案件の作業 WBS の 4.18 (知見の反映の確認)。`main` (`ea0aef8`) の `docs/ja/development.md` を `TestHelp` と `help_schema` で検索して、記載がないことを確かめました。
- **今回の見送り理由**: PR #172 に含まれず、確認が案件の終わりになったため、この案件では直していません (第 3 ゲートの前の作業は記録だけのため)。

### 影響範囲とリスク

- **影響対象**: `docs/ja/development.md` と `docs/en/development.md` の「ツールの追加」
- **放置した場合のリスク**: 低いです。テストは CI で動くため、項目名の違いは検出されます。開発者が、失敗の理由を開発ガイドから知れないだけです。

### 推奨される対応策

- **恒久対応案**: 日英の開発ガイドの「ツールの追加」の手順 6 に、1 文を加えます (文書だけの PR)。
- **参考情報**: PR #172、`internal/tools/help_schema_test.go`、この案件の最終仕様の 3.2 と 6

## BL-149 OpenSSH 8.4 で、偽装した問い合わせにパスワードを渡さないことが未確認

### 概要と問題点

- **現状の事象**: この案件の BL-101 (PR #178) で、OpenSSH 8.4p1 (podman の Debian 11) での、ssh-pass の既定の無効と `BACKSCRATCHER_SSH_ASKPASS_LEGACY=1` でのパスワード認証を確かめました。`BACKSCRATCHER_SSH_ASKPASS_LEGACY=1` と `PreferredAuthentications publickey,password` の構成で、偽装した問い合わせ (キーボード インタラクティブ認証) に保存したパスワードを渡さないことは、8.4 では確かめていません。`docs/ja/ssh-password.md` の検証済みの範囲の該当の行に、未確認と書いています。同じ条件は、OpenSSH 8.0p1 (Oracle Linux 8.10) では検証済です。
- **本来あるべき姿**: OpenSSH 8.4 でも、偽装した問い合わせに渡さないことが確かめられ、行から「未確認」の記述がなくなっています。

### 経緯と見送り理由

- **摘出契機**: この案件の BL-101 の確認 (最終仕様の 4.3 の手順 6)。
- **今回の見送り理由**: 偽装した問い合わせを送る試験用のサーバーを、コンテナーの中に用意しなかったためです (最終仕様の 4.3 は、用意できない場合に行へ明記することを認めています)。

### 影響範囲とリスク

- **影響対象**: OpenSSH 8.5 より前の `ssh` で `BACKSCRATCHER_SSH_ASKPASS_LEGACY=1` を使う利用者。`docs/ja/ssh-password.md` と `docs/en/ssh-password.md`
- **放置した場合のリスク**: 低いです。版の判定は 8.5 を境にしており、8.0 で確かめた動作と同じ経路を通ります。

### 推奨される対応策

- **恒久対応案**: OpenSSH 8.0 の検証で使った試験用のサーバーを、Debian 11 のコンテナーの中で動かし、同じ手順を実施します。
- **参考情報**: PR #178、`docs/ja/ssh-password.md` の検証済みの範囲、全体管理文書の「反映と検証の記録」の BL-101 の行
