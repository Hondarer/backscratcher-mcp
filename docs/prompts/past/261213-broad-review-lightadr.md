<!--
生成元: agree-before-implement スキル
文書種別: 簡易 ADR (lightadr)
最終更新日時: 2026-12-14 08:54:10 JST
最終更新エージェント: agy / セッション ID: eb5ba952-090c-469b-a339-0174750f8c8b
稼働 OS: Linux (WSL)
上流文書: `261213-broad-review-overview.md`、`261213-broad-review-discussion.md` (削除あり)
下流文書: `261213-broad-review-design.md`、`261213-broad-review-backlog.md` (未作成・削除あり)
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の決定事項の記録として扱います。
-->

# 261213 広範レビューと改善 簡易 ADR

ファイル名: `261213-broad-review-lightadr.md`

この文書は、検討で得られた事実、ユーザーの選択とコメント、および現時点で有効な決定事項をまとめた簡易 ADR (Architectural Decision Record) です。

## 決定事項一覧

| 決定 ID | 題名 | 最終更新日 | 源泉 |
| --- | --- | --- | --- |
| [LADR-001](#ladr-001-案件の起点と参考資料の扱い) | 案件の起点と参考資料の扱い | 2026-12-13 | 対話での指示 |
| [LADR-002](#ladr-002-本案件の対象範囲と-p2-項目の扱い) | 本案件の対象範囲と P2 項目の扱い | 2026-12-13 | [Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲)、[Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ) |
| [LADR-003](#ladr-003-セキュリティおよびポリシー修正方針) | セキュリティおよびポリシー修正方針 | 2026-12-13 | [Q-002](261213-broad-review-discussion.md#q-002-末尾スラッシュ不整合による削除回避の対処)〜[Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針)、[Q-015](261213-broad-review-discussion.md#q-015-ssrf-保護と-forward-および-remotedns-制限の扱い)、[Q-018](261213-broad-review-discussion.md#q-018-内部ファイル転送とエージェント中継の分離方式)、[Q-019](261213-broad-review-discussion.md#q-019-コマンド制限とセッション環境の-path-照合基準)、[Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択) |
| [LADR-004](#ladr-004-既知バグとスキル文書乖離およびテスト補強) | 既知バグとスキル文書乖離およびテスト補強 | 2026-12-13 | [Q-007](261213-broad-review-discussion.md#q-007-既知バグ群とツール注釈欠落の対処)、[Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強) |
| [LADR-005](#ladr-005-調査ツールの拡充と上限統一) | 調査ツールの拡充と上限統一 | 2026-12-13 | [Q-008](261213-broad-review-discussion.md#q-008-既存調査ツールの情報拡充と上限統一)、[Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否)、[Q-016](261213-broad-review-discussion.md#q-016-ログおよびアーカイブと差分ツールの-api-構成と対応形式)、[Q-017](261213-broad-review-discussion.md#q-017-ネットワーク診断およびプロセス深掘りツールの-api-構成と-os-範囲) |
| [LADR-006](#ladr-006-監査ログおよびファイル転送の改善方針) | 監査ログおよびファイル転送の改善方針 | 2026-12-14 | [Q-010](261213-broad-review-discussion.md#q-010-監査ログ強化の採用範囲)、[Q-011](261213-broad-review-discussion.md#q-011-ファイル転送性能と伏せ字干渉の対処)、[Q-018](261213-broad-review-discussion.md#q-018-内部ファイル転送とエージェント中継の分離方式)、[Q-020](261213-broad-review-discussion.md#q-020-監査ログのサイズ上限と書き込み失敗時の挙動)、[Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択) |
| [LADR-007](#ladr-007-検証範囲とリリース方針) | 検証範囲とリリース方針 | 2026-12-13 | [Q-014](261213-broad-review-discussion.md#q-014-検証範囲とリリースの扱い)、[Q-021](261213-broad-review-discussion.md#q-021-実装の段階分割と作業体制) |
| [LADR-008](#ladr-008-推進体制と委譲優先度および運用事前承認) | 推進体制と委譲優先度および運用事前承認 | 2026-12-13 | 対話での指示 (第 2 ゲート承認) |

## LADR-001 案件の起点と参考資料の扱い

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

`backscratcher-mcp` に対して、世間一般の調査ツールとしての要件および現行実装に対する広範なレビューを実施しました。抽出された多数の改善点 (セキュリティ・バグ・調査機能・性能・運用性・スキルと文書の乖離) について、独断で実装や方針決定を行わず、ユーザーと前提合意を形成しながら進めるための案件文書群を整備する必要がありました。

### 得られた事実

- レビュー対象は `main` (`2ffbc63`) 時点の Go コア実装、同梱スキル、ドキュメント、CI 設定です。
- リポジトリの記録配置先は `docs/prompts/current/yymmdd-<topic>-<kind>.md` です ([AGENTS.md](../../../AGENTS.md))。
- 使用するスキルは `/home/user/c-modernization-kit/app/general/.agents/skills/agree-before-implement` です。

### 決定

- 広範レビューの報告本文を、スキルの既定 5 文書以外の参考資料として `docs/prompts/current/261213-broad-review-advisory.md` に記録します。
- 本案件を `261213-broad-review` として起票し、同参考資料で挙げた各問題点について `261213-broad-review-discussion.md` を用いてユーザーと個別に議論・合意します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 22:10 | 対話での指示 (Tetsuo Honda) | スキルを動的ロードし、レビュー報告を参考ファイルに記録したうえで各問題点を議論する案件を作成 | 「agree-before-implement のスキルを動的ロードし、このレポートを案件の参考ファイル (スキルの既定ファイル以外の名称。advisary など) として記録した後、各問題点をユーザーと discussion する計画とする。案件ファイル群をスキルに従って作成してください。」 | 新規に決定 |

## LADR-002 本案件の対象範囲と P2 項目の扱い

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

広範レビューで挙げた改善項目は P0・P1・P2 の 3 階層にわたり規模が大きいため、本案件で実装する範囲と残課題一覧 (`backlog.md`) へ送る P2 項目の優先テーマを確定する必要がありました。

### 得られた事実

- 参考資料 [261213-broad-review-advisory.md](261213-broad-review-advisory.md) に P0 (セキュリティと明確なバグ)、P1 (調査機能拡充・監査ログ・転送性能・SSRF 保護拡張)、P2 (接続信頼性・運用体験・保守性) の項目が整理されています。

### 決定

- 本案件では、P0 項目に加えて P1 の合意項目も実装対象とします。
- P2 項目は `261213-broad-review-backlog.md` に整理します。接続信頼性・運用体験の優先テーマとして、①接続キープ アライブと任意自動再接続、②名前付きターゲット・プロファイル設定ファイル管理、③リソース保護 (`exec`/`job` 同時実行上限、`Job.Write` / `job_read` 改善)、④デプロイ改善 (永続パス優先・SSH 往復削減・Windows 空白パス対応)、⑤Windows NRPT 残留対策および `clientproxy` タイムアウト・DNS ストリーム予約枠を採用して残課題へ記録します (CLI / `session` 使い勝手改善は今回対象外)。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 22:33 | [Q-001](261213-broad-review-discussion.md#q-001-今回案件で対処する対象範囲) (Tetsuo Honda) | B: P0 に加えて P1 の合意項目も本案件で実装し、P2 を `backlog.md` へ整理する | なし | 新規に決定 |
| 2026-12-13 22:33 | [Q-012](261213-broad-review-discussion.md#q-012-接続信頼性と運用体験の優先テーマ) (Tetsuo Honda) | A・B・C・D・E (複数選択) | なし | P2 優先テーマを補足 |

## LADR-003 セキュリティおよびポリシー修正方針

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

ポリシー強制・伏せ字・ネットワーク制御・認証情報管理・確認フローに関して複数の抜け穴や弱点が検出されたため、各問題点の対処方針を確定する必要がありました。

### 得られた事実

- `CheckWriteEntry` ([policy.go](../../../internal/policy/policy.go#L280-L296)) と `fs_remove` ([fsops.go](../../../internal/tools/fsops.go#L221-L234)) の間で末尾 `/` の解釈が食い違い、シンボリック リンク追従による許可外削除が発生し得ます。
- `--allow-command` のベース名一致に対し、[proc.go](../../../internal/proc/proc.go#L92-L115) は `in.Env` マージ後に `lookupPath` を実行します。
- `fromBridge` ([files.go](../../../internal/tools/files.go#L621-L627)) が `ClientInfo.Name` のみで判定しているため、`bridge` / `session` 経由の全エージェント呼び出しで `fs_read(base64)` の `--redact` 検査と出力上限がスキップされます。また [tools.go](../../../internal/tools/tools.go#L252-L254) はエラー時に `RedactString` を適用していません。
- `HostRules.DenyControl` ([hosts.go](../../../internal/policy/hosts.go#L242-L259)) は `net.ParseIP` のため IPv6 ゾーン ID で fail-open になり、`MatchUnix` ([hosts.go](../../../internal/policy/hosts.go#L278-L287)) はリンク解決を行いません。
- `routeproxy` ([passwordfile.go](../../../internal/routeproxy/passwordfile.go#L20)) は `OpenTrusted` を使用し、`askpass` ([askpass_unix.go](../../../internal/askpass/askpass_unix.go#L45-L55)) は FIFO に 3 回分事前投入し、`--confirm` ([policy.go](../../../internal/tools/policy.go#L80-L94)) はノンスなし HMAC かつ `approve` 欠落時 fail-open です。

### 決定

- `CheckWriteEntry` およびエントリ操作系ハンドラー全体で末尾パス区切りの扱いを一貫化・修正し、`fs_remove` がシンボリック リンクを追従しないようにします。
- `--allow-command` 有効時は `in.Env` による危険環境変数 (`PATH` / `PATHEXT` / `LD_PRELOAD` / `LD_LIBRARY_PATH` / `DYLD_*` 等) の上書きを禁止し、解決済みパスの `os.SameFile` 照合を行います。`PATH` 照合の基準は「起動時の OS `PATH` + 管理者指定 `--init-command` で確立したセッション環境 `PATH`」とし、エージェント実行の `env_init` による危険変数変更は `--allow-command` 下で制限します。
- `fromBridge` 特例を全廃し、通常の `fs_read` / `fs_manifest` には接続経路 (直接接続・`bridge` 経由) を問わず常に `screen=true`・`MaxOutputBytes` 制限・`redactOutput` を適用します (`transfer_push` / `transfer_pull` は `internal/channel` の専用ストリーム `KindTransfer` へ完全分離)。さらにツール エラー文 (`err.Error()`) への `RedactString` 適用と、`net_request_http` / `net_exchange` / `reg_read` の Base64 事前検査を追加します。
- ネットワーク制御では、`DenyControl` の IPv6 ゾーン ID 対応 (`netip.ParseAddr` + fail-closed) と `MatchUnix` のシンボリック リンク解決を修正します。さらに、閉鎖環境・固定 IP・静的経路のユース ケースおよび既定無制限の規約を維持したうえで、明示フラグによる SSRF 保護 (`--deny-private` / `--proxy-deny-private` / `--forward-local-deny-private`)、bridge の `--forward-local-deny-host` / `--forward-local-deny-private` のターゲット側 CIDR 連携、および bridge の `--remote-dns-allow-host` / `--remote-dns-deny-host` を本案件で実装します。
- 認証情報管理では、`routeproxy` の `--password-file` を `ownerdir.OpenPrivate` へ変更し、`askpass` FIFO を 1 回ずつオンデマンド供給へ改め、`--confirm` をワンタイム化および `approve` 欠落時 fail-closed へ修正します。`sshpass` の OS キーリング対応・親プロセス検証は P2 残課題とします。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 22:33 | [Q-002](261213-broad-review-discussion.md#q-002-末尾スラッシュ不整合による削除回避の対処) (Tetsuo Honda) | A: `CheckWriteEntry` とエントリ操作系ハンドラー全体で末尾パス区切りの扱いを一貫化・修正する | なし | 新規に決定 |
| 2026-12-13 22:33 | [Q-003](261213-broad-review-discussion.md#q-003-コマンド制限と環境変数上書きの対処) (Tetsuo Honda) | A: `--allow-command` 有効時に `in.Env` による危険変数上書き禁止と解決済みパスの `os.SameFile` 照合を行う | なし | 決定を補足 |
| 2026-12-13 22:33 | [Q-004](261213-broad-review-discussion.md#q-004-伏せ字検査バイパスとエラー文漏れの対処) (Tetsuo Honda) | A: `fromBridge` 経路分離、エラー文への `RedactString` 適用、他ツール Base64 事前検査のすべてを修正する | なし | 決定を補足 |
| 2026-12-13 22:33 | [Q-005](261213-broad-review-discussion.md#q-005-ネットワーク制御と-ssrf-対策の対処範囲) (Tetsuo Honda) | A: IPv6 ゾーン ID (fail-closed 化) と `MatchUnix` のリンク解決を先行修正し、SSRF 保護・`forward` 連携・`remotedns` 制限は P1 として別途設計する | なし | 決定を補足 |
| 2026-12-13 22:33 | [Q-006](261213-broad-review-discussion.md#q-006-認証情報管理の強化方針) (Tetsuo Honda) | A: `routeproxy` の `OpenPrivate` 化、`askpass` オンデマンド供給、`--confirm` 厳格化を先行修正し、`sshpass` 強化は P2 へ送る | なし | 決定を補足 |
| 2026-12-13 22:46 | [Q-015](261213-broad-review-discussion.md#q-015-ssrf-保護と-forward-および-remotedns-制限の扱い) (Tetsuo Honda) | A: 既定無制限を維持しつつ明示フラグによる SSRF 保護・`forward` 連携・`remotedns` ホスト制限を本案件で実装する | 「閉鎖環境、固定 IP、静的経路のユース ケースは本プロダクトの特徴であり、特徴は維持されるようにする。」 | ネットワーク制限詳細を決定 |
| 2026-12-13 22:46 | [Q-019](261213-broad-review-discussion.md#q-019-コマンド制限とセッション環境の-path-照合基準) (Tetsuo Honda) | A: `in.Env` 禁止、`--init-command` の `PATH` 許可、`env_init` の危険変数変更を制限 | なし | セッション環境との境界を決定 |
| 2026-12-13 22:46 | [Q-018](261213-broad-review-discussion.md#q-018-内部ファイル転送とエージェント中継の分離方式) (Tetsuo Honda) | D: その他 | 「より良い伝送方式があれば破壊的に移行してよい。ただし、SSH によるアクティブ通信のみで議事双方向通信を行うという目的機能を失わないことが条件。」 | 破壊的移行容認の条件を受領 |
| 2026-12-13 22:50 | [Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択) (Tetsuo Honda) | A: `internal/channel` 常時有効化と `KindTransfer` 専用ストリーム転送へ破壊的移行 | なし | `fromBridge` 全廃と専用ストリーム分離を確定 |

## LADR-004 既知バグとスキル文書乖離およびテスト補強

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

コード上の明確なバグ・MCP 注釈欠落 6 件、スキルおよびドキュメントの乖離 5 件、および未テスト パッケージの単体テスト追加を本案件に含めるか判断する必要がありました。

### 得られた事実

- `log_query` のタイムアウト固定、`cmdline.parseInterleaved` の `--` 処理、`job_read` の `until` 無視、`fs_read` の `sha256` 二重読込レース、`uninstall.sh` の Windows ディレクトリ削除エラー握り潰し、`forward_open`/`forward_close` の `Annotations` 欠落が確認されています。
- `resolve_extensions.py` の `urllib` 利用と `SKILL.md` 記述の乖離、他スキルおよび `reference.md` の旧記述、`fetch.sh`/`status.sh` の脆弱箇所、および `internal/cmdline`・`internal/config`・`internal/procfs` の単体テスト不在が確認されています。

### 決定

- 既知バグ・不整合 6 件すべてを回帰テスト付きで本案件で修正します。
- スキル・ドキュメントの乖離修正 5 件と、`internal/cmdline`・`internal/config`・`internal/procfs` の単体テスト追加を本案件に含めます。
- CI のカバレッジ計測・ツール版固定・肥大ファイル分割は残課題一覧 (`backlog.md`) へ記録します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 22:33 | [Q-007](261213-broad-review-discussion.md#q-007-既知バグ群とツール注釈欠落の対処) (Tetsuo Honda) | A: 1〜6 の全件を回帰テスト付きで修正する | なし | 新規に決定 |
| 2026-12-13 22:33 | [Q-013](261213-broad-review-discussion.md#q-013-スキルや文書の乖離修正とテスト補強) (Tetsuo Honda) | A: 乖離修正 (①〜⑤) と `cmdline` / `config` 等の単体テスト追加を本案件に含める | なし | 決定を補足 |

## LADR-005 調査ツールの拡充と上限統一

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

一般的なリモート調査ツール要件との比較で、既存ツールの情報欠落・出力上限不統一、および `--read-only` 環境向けの調査機能ギャップが明らかになり、本案件で実装する調査ツール拡充の範囲を確定する必要がありました。

### 得られた事実

- `proc_list`・`disk_list` で OS から取得済みの項目が破棄されており、`proc_list` / `svc_list` / `net_list_listeners` / `net_list_interfaces` / `disk_list` / `job_list` に `--max-output` バイト上限が適用されていません。
- `--read-only` / `--tools -exec` 環境では平文・圧縮ログ、アクティブ接続、ファイル差分、アーカイブ閲覧、プロセス FD の調査手段がありません。

### 決定

- 既存ツールの拡張 7 項目 (`sys_get_info` のメモリ・loadavg・uptime・OS distro・時刻追加、`proc_list` の CPU 時間・スレッド数・ソート、`disk_list` の inode・ro/rw・`df` 準拠率、`fs_read` の行単位末尾読み `tail_lines`、`fs_edit` の unified diff 出力、全一覧ツールの `--max-output` 統一、`search_grep` の行長指定・並列化・トークン削減) を後方互換の拡張として本案件で実装します。
- 新規調査ツールとして、以下の 7 つの読み取り専用ツールを本案件で実装します (構造化データ クエリ、読み取りバッチおよび MCP `Prompts` は見送り)。
    - `fs_diff` (`files` グループ): 2 ファイル比較・unified diff 生成
    - `log_read_file` (`admin` グループ): 平文ログおよび `.gz` ローテーション ログの検索・tail (Go 標準ライブラリのみ)
    - `archive_list` (`files` グループ): `.tar` / `.tar.gz` / `.tgz` / `.zip` 内エントリ一覧 (Go 標準ライブラリのみ、外部依存追加なし)
    - `archive_read` (`files` グループ): アーカイブ内エントリおよび単体 `.gz` の読取・検索 (展開サイズ上限による zip bomb 防止付き)
    - `net_list_connections` (`net` グループ): アクティブ TCP/UDP 接続一覧および状態集計 (Linux・Windows 両対応)
    - `net_get_config` (`net` グループ): ルーティング テーブルおよび DNS リゾルバー設定取得 (Linux・Windows 両対応)
    - `proc_inspect` (`admin` グループ): 指定 PID の詳細情報 (Linux は `/proc/<pid>` で FD 含め全項目対応、Windows は取得可能項目を返しつつオープン FD のみ制限明示)

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 22:33 | [Q-008](261213-broad-review-discussion.md#q-008-既存調査ツールの情報拡充と上限統一) (Tetsuo Honda) | A: ①〜⑦ のすべてを後方互換の拡張として採用する | なし | 新規に決定 |
| 2026-12-13 22:33 | [Q-009](261213-broad-review-discussion.md#q-009-読み取り専用向け新規調査ツールの採否) (Tetsuo Honda) | A・B・C・D・F (複数選択) | なし | 新規調査ツールの採否を補足 |
| 2026-12-13 22:46 | [Q-016](261213-broad-review-discussion.md#q-016-ログおよびアーカイブと差分ツールの-api-構成と対応形式) (Tetsuo Honda) | A: `fs_diff`・`log_read_file`・`archive_list`・`archive_read` の 4 ツールを Go 標準ライブラリのみで新設 | なし | ログ・アーカイブ・差分 API を決定 |
| 2026-12-13 22:46 | [Q-017](261213-broad-review-discussion.md#q-017-ネットワーク診断およびプロセス深掘りツールの-api-構成と-os-範囲) (Tetsuo Honda) | A: `net_list_connections`・`net_get_config`・`proc_inspect` の 3 ツールを新設 (Windows `proc_inspect` は FD のみ制限明示) | なし | ネットワーク・プロセス API と OS 範囲を決定 |

## LADR-006 監査ログおよびファイル転送の改善方針

決定者: Tetsuo Honda  
最終更新日: 2026-12-14

### 背景と課題

監査ログの実用性・マスク漏れ、およびファイル転送時の `redactOutput` 干渉・`fs_manifest` 性能ボトルネックの対処範囲を確定する必要がありました。

### 得られた事実

- `internal/audit` には `session_id` / `pid` / `exit_code`・サイズ上限・Windows ACL がなく、`RegWriteInput` / `NetCheckInput` / URL クエリ / 一部ヘッダーのマスク漏れと `--redact` 未連動があります。
- `--permit-proxy` 時に `transfer_pull` の全 Base64 チャンクへ `redactOutput` が走り、また `transfer.go` が `exclude_dirs: []` で `fs_manifest` を呼んでいます。

### 決定

- ターゲット側監査ログについて、相関情報 (`session_id` / `pid` / `SSH_CONNECTION` 等)、結果要約 (`exit_code` / HTTP `status` 等)、マスク漏れ修正と `--redact` 連動、サイズ上限ローテーション (既定 50 MiB、`--log-max-bytes` で調整可・0 で無制限、同日連番最大 5 世代保持、書込失敗時はツール実行を止めず stderr へレート制限付き警告を出力)、および Windows ACL 保護を本案件で実装します。クライアント側監査ログは P2 残課題とします。
- ファイル転送について、単一 SSH stdio 上の疑似双方向通信を維持したまま `internal/channel` を `bridge` ⇔ ターゲット間で常時有効化し、ファイル転送専用ストリーム (機能 `file_transfer`、ストリーム種別 `KindTransfer`) による連続ストリーミング転送 (1 ファイル 1 Open・レジューム対応・`exclude` 伝達・旧版フォールバックなしの破壊的移行) へ移行します。これにより、`transfer_pull` への誤った `redactOutput` 干渉および Stop-and-Wait・チャンク毎 Open/Close・二重 JSON 変換のボトルネックを本案件で一挙に解消します。
- `internal/channel` 自体の生バイナリ フレーミング化 (プロトコル v3: Base64 撤廃) は、後続で実施すべき項目として残課題一覧 ([261213-broad-review-backlog.md](261213-broad-review-backlog.md#bl-001-internalchannel-の生バイナリ-フレーミング化-プロトコル-v3) の BL-001) へ明記します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 22:33 | [Q-010](261213-broad-review-discussion.md#q-010-監査ログ強化の採用範囲) (Tetsuo Honda) | A: ターゲット側監査ログの ①〜④ を採用し、⑤ (クライアント側監査ログ) は P2 として別途設計する | なし | 新規に決定 |
| 2026-12-13 22:33 | [Q-011](261213-broad-review-discussion.md#q-011-ファイル転送性能と伏せ字干渉の対処) (Tetsuo Honda) | A: ① (`redactOutput` 干渉解消) と ② (`fs_manifest` の `exclude` 伝達) を優先採用し、③ (転送方式の抜本改修) は別設計とする | なし | 転送方針を補足 |
| 2026-12-13 22:46 | [Q-020](261213-broad-review-discussion.md#q-020-監査ログのサイズ上限と書き込み失敗時の挙動) (Tetsuo Honda) | A: 既定 50 MiB (`--log-max-bytes` で調整可)・同日連番最大 5 世代・書込失敗時は stderr 警告で継続 | なし | 監査ログ上限とエラー挙動を決定 |
| 2026-12-13 22:46 | [Q-018](261213-broad-review-discussion.md#q-018-内部ファイル転送とエージェント中継の分離方式) (Tetsuo Honda) | D: その他 | 「より良い伝送方式があれば破壊的に移行してよい。ただし、SSH によるアクティブ通信のみで議事双方向通信を行うという目的機能を失わないことが条件。」 | 破壊的移行容認の条件を受領 |
| 2026-12-13 22:50 | [Q-022](261213-broad-review-discussion.md#q-022-ファイル転送の新伝送方式と破壊的移行の選択) (Tetsuo Honda) | A: `internal/channel` 常時有効化と `KindTransfer` 専用ストリーム転送へ破壊的移行 (BL-003 も同時解消) | なし | 転送方式の抜本改修を本案件へ取り込み決定 |
| 2026-12-13 22:55 | 対話での指示 (Tetsuo Honda) | 生バイナリ フレーミング化 (`internal/channel` v3) を残課題へ明記 | 「Q-022 の生バイナリ フレーミング化 (internal/channel v3) は、実施すべき項目として Backlog に明記する。」 | BL-011 として残課題一覧へ記録する方針を補足 (第 3 ゲート前整理で BL-001 へ採番) |

## LADR-007 検証範囲とリリース方針

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

本案件でコード・スキル・ドキュメントを広範に改修するにあたり、受入条件となる検証範囲と GitHub Release の扱いを明確化する必要がありました。

### 得られた事実

- リポジトリには `make check`、`go test ./internal/doclinks`、`go test ./cmd/backscratcher`、およびマルチ OS の GitHub Actions CI が整備されています ([docs/ja/development.md](../../ja/development.md#ci))。

### 決定

- 変更箇所の単体・結合テスト追加、`make check` 通過、および PR 上の CI 全ジョブ通過を受入条件とします。
- 実装は 3 段階の PR (段階 1: P0 セキュリティ・バグ・スキル/文書乖離・基礎単体テスト、段階 2: 監査ログ強化・転送改善・SSRF 保護/連携、段階 3: 既存調査ツール拡張・新規調査ツール群・日英ドキュメント/テスト完成) に分割し、各段階で CI 通過を確認しながら順次進めます。主導するエージェントおよび利用するサブエージェントは、最終仕様 (`design.md`) の承認時に決定します。
- 問題がなければ案件終了後に GitHub Release を発行する予定とし、最終的なリリース実行は実装・検証完了後に判断します。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 22:33 | [Q-014](261213-broad-review-discussion.md#q-014-検証範囲とリリースの扱い) (Tetsuo Honda) | A: テスト追加・`make check`・CI 全ジョブ通過を受入条件とし、リリース要否は範囲確定後に判断する | 「問題がなければ、案件終了後に Release 予定。」 | 新規に決定 |
| 2026-12-13 22:46 | [Q-021](261213-broad-review-discussion.md#q-021-実装の段階分割と作業体制) (Tetsuo Honda) | A: 3 段階の PR に分割して各段階で CI 通過を確認しながら順次進める | 「主導するエージェント、利用するサブエージェントは design 承認時に決定する。」 | 3 段階分割と担当決定時期を補足 |

## LADR-008 推進体制と委譲優先度および運用事前承認

決定者: Tetsuo Honda  
最終更新日: 2026-12-13

### 背景と課題

第 2 ゲート (最終仕様の承認) に合わせて、3 段階 PR の実装を主導するエージェント、委譲先エージェントの優先順位・利用上限・安全性オプションの扱い、git 運用、および 5 時間リミット対策を確定する必要がありました。

### 得られた事実

- 案件管理を担うエージェント (Neon High / `agy`) は、2026-12-13 23:00 JST 時点で約 3 時間 5 分後に 5 時間リミットへ到達します。

### 決定

- **推進・管理**: Neon High (`agy`) が案件全体の推進・進捗管理・レビュー・最終確認・git 操作を担います。5 時間リミット対策として、リミット + 5 分 (3 時間 10 分後 = 11,400 秒後) の起床タイマーを事前に設定します。
- **作業委譲の優先度**:
    1. 軽作業: `grok`
    2. それより複雑な作業: `claude` (`sonnet5.5` → `opus5.5`、5 時間リミットの 9 割程度まで利用可)
    3. 上記が枯渇している場合: `kiro-cli` (`auto` → `sonnet5.5` → `opus5.5`)
- **安全性オプション**: 上記すべての委譲先エージェントについて、安全性オプションの解除を事前承認します (作業の妨げになる場合は最初から解除可)。
- **git 運用**: git 操作 (ブランチ作成、コミット、push、PR 作成、確認後の `main` マージ) を事前承認します。段階ごとにブランチで作業し、検証・確認後に `main` へマージしながら進めます。

### 経緯

| 日時 (JST) | 源泉 | ユーザーの選択 | ユーザーのコメント | 決定への反映 |
| --- | --- | --- | --- | --- |
| 2026-12-13 23:00 | 対話での指示 (Tetsuo Honda) | 第 2 ゲート承認および推進体制・委譲優先度・git 事前承認・リミット対策タイマーを指示 | 「推進体制を以下に示します。Neon high は案件の推進と管理を行う。3 時間 5 分後に 5 時間リミットが来るのでリミット+5 分の起床タイマーを仕掛ける。軽作業: grok、複雑: claude (sonnet5.5 -> opus5.5、9 割まで)、枯渇時: kiro-cli (auto -> sonnet5.5 -> opus5.5)。安全性オプション解除および git 操作を事前承認。」 | 新規に決定 |
