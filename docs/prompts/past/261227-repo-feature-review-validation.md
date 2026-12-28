<!--
生成元: agree-before-implement スキル
文書種別: 検証記録 (validation)
最終更新日時: 2026-12-28 12:00:42 JST
最終更新エージェント: Claude Code / セッション ID: bfe493cf-eb6c-446a-ba5b-9d0e90518af6
稼働 OS: Linux (WSL)
上流文書: `261227-repo-feature-review-overview.md`、`261227-repo-feature-review-discussion.md`、`261227-repo-feature-review-lightadr.md`、`261227-repo-feature-review-design.md`
再開手順: 作業前に agree-before-implement スキル (`SKILL.md`) を読み込んでください (正規のスキル配置先に見つからない場合は、ワークスペースや環境内のパスから探索してください)。上流の `overview.md` がある場合はそこから進行位置を確認し、なければ単体の最終仕様として扱います。
-->

# 261227 リポジトリの機能改善 検証記録

## 対象と環境

[最終仕様](261227-repo-feature-review-design.md) と [簡易 ADR](261227-repo-feature-review-lightadr.md) の 25 件を照合しました。比較元は `main` の `72663aa8` です。Linux (WSL、Oracle Linux 8.10、amd64、glibc 2.28、Intel Xeon Gold 6254、Go 1.27.5、MCP Go SDK 1.9.1) で、ローカル プロセスとプロセス内の接続を使いました。マージ後の `main` (`4156defb`) は、[外部 CI](#外部-ci-の検証結果) でも確認しました。

Table: 受入条件と確認結果

| 決定 | 確認した内容 | 方法 |
| --- | --- | --- |
| 001、008、009、023 | 第 5 版の 24 問と設計の対応、6 件の追加候補、Linux での再現、共通判定の利用 | 登録処理、`internal/failure`、`internal/tools/pager.go` を照合 |
| 002 | 接続断の前後で ID が変わり、旧 ID の読み取り・書き込み・停止を拒否。新ジョブに入力して読み取り、停止できる | `TestReconnectStaleJob`、`internal/jobs/jobs.go` |
| 003、004 | 環境の再適用、解除、再適用時だけ非ゼロ終了、欠落・不正な `applied`、手動の復旧。未適用時は監査の `reapplied` から除外し、接続を維持 | `TestReconnectReappliesEnvInit`、`TestReconnectUnapplied`、`TestEnvApplied`、`TestSessionStatusReconnecting` |
| 005 | 1,044 バイトのファイルで、読み取り専用・書き込み許可の双方とも事前確認では `would-send` で作成なし。実行時は順に `failed=1` で作成なし、`failed=0` で内容一致 | ローカルの bridge と接続先を別プロセスで起動。`TestPolicyReadOnlyRefusesChanges` で転送時の拒否も確認 |
| 006、010 | 日英とも閲覧用 8 件、開発用 29 件。前者は `fs_write` と `exec_run` を公開せず、後者は書き込みと実行が可能 | 利用ガイドの JSON を読み取り、SSH 部分をローカルの実行ファイルに置換。`doctor`、セッション開始、一覧、`sys_get_info`、停止を確認。閲覧用では `fs_manifest` を公開しないため `--no-transfer` が必要 |
| 011、013、014 | 既定 34 件、書き込み許可 51 件、`files,search` 15 件、条件付き 51 件で `tools/list` と `available` が一致。パス、宛先、コマンド、確認、読み取り専用の各条件を照合 | MCP で実行。限定時の `triage` は `sys_get_info` だけ取得し、4 件は `TOOL_DISABLED`。`TestCapabilitiesAndTriage`、`TestBatchCallTriage` |
| 012 | 既定時は起動なし。設定なし・起動失敗・初期化失敗・一覧取得失敗を区別。中断時は終了コード 5 | `TestDoctor` と Python 3.12.15 の模擬接続先。起動の印と PID を記録し、異常終了後にプロセスが残らず、仕込んだ応答文字列が診断出力に含まれないことを確認 |
| 015、016、024、025 | 元の出力と終了コード、単一のエラー JSON、複数の事前失敗、混在結果、`--pretty`、`--field`、オプション値、割り込み | `TestCallAndTools`、`TestCallSeveralSessions`、`TestJSONErrorsOption`。ローカルで `exec_run` を中断して終了コード 5、標準出力なし、`retry=unknown` を確認 |
| 007、017–022 | ページの理由、候補上限、再開位置、上位の保持を照合 | 下記の境界試験と測定 |

## 原因と再送の安全性

発生元で付けた分類は MCP ツール結果の `_meta`、捕捉可能な JSON-RPC エラーの `data` にある `backscratcher/error` で伝わります。`batch_call` は失敗項目ごと、CLI の `--json-errors` は対象ごとに返します。次の表は各分類の代表的な検査です。

Table: 原因の判定と試験経路

| 原因 | 判定箇所と根拠 | 再試行 | 試験と伝達先 |
| --- | --- | --- | --- |
| `INVALID_ARGUMENT` | `args.go` の範囲検査、`page_cursor.go` の条件不一致、型付きツールの引数検証 | `no` | `TestFailureCodes`、`TestBatchCallOrderAndRefusals`、`TestCallAndTools`。MCP、一括、CLI |
| `TOOL_DISABLED` | `batch.go` で定義済みかつ現在の OS で公開対象外 | `no` | `TestBatchCallPolicyRedactAndAudit`。一括 |
| `UNSUPPORTED_OS` | `admin_linux.go` の Windows 専用条件、OS 固有の非対応実装 | `no` | `TestCause` でラップを確認。外部 CI の Windows と macOS でも検証済み |
| `POLICY_DENIED` | `internal/policy` のパス検査、確認拒否、転送の読み取り専用検査 | `no` | `TestBatchCallPolicyRedactAndAudit`、`TestPolicyReadOnlyRefusesChanges`、`TestRPCData`。一括、転送、JSON-RPC |
| `RECONNECTING` | `bridge.go` で送信前に拒否、`reconnect.go` の `after` で送信後の切断を検出 | 順に `yes`、`unknown` | `TestReconnectRestoresTheConnection`。送信前は JSON-RPC、送信後は処理関数を直接検査 |
| `DISCONNECTED` | MCP 接続終了、セッション接続失敗 | `unknown` | `TestCause`、`TestCallSeveralSessions`。共通判定、CLI |
| `TIMEOUT` | 期限超過を示すエラー | `unknown` | `TestCause`。共通判定。待機結果やコマンドの終了状態は変換しない |
| `FILE_CHANGED` | `files_write.go` の期待ハッシュ不一致、`target.go` の対象照合 | `no` | `TestFailureCodes`。MCP |
| `TARGET_NOT_FOUND` | ファイル不在、`jobs.go` で ID 不在 | `no` | `TestFailureCodes`、`TestCallAndTools`。MCP、CLI |
| `OUTPUT_LIMIT` | `files_read.go` で 1 文字も収容できない | `no` | `TestFailureCodes`。MCP。正常なページ分割では付与しない |
| `UNKNOWN` | 旧版の文言のみ、ツール一覧だけでは不在の理由が特定できない | 原則 `unknown`、名前の再確認が必要なら `no` | `TestCause`、`TestCallSeveralSessions`、`TestCallAndTools`。共通判定、CLI |

SDK 1.9.1 の型付きツールではハンドラーに入る前の検証失敗も `GetError` で参照できます。ハンドラーのエラーはすべて分類して区別します。SDK の受信処理がミドルウェアの前に拒否した不正な要求は捕捉できません。JSON-RPC の既存の `data` がオブジェクト以外ならそのまま返します。旧版の文字列だけの失敗、外部コマンド独自の失敗、応答を受け取れない場合にメッセージから実行状態を推測しません。転送のファイル別の失敗は既存の `failed` と `files` に残ります。

## 検索と一覧の境界

- `TestPageSlice`、`TestPageAtBothLimits`、`TestPagerTakesOneLargeItem`、`TestListAndSearchFitTheOutputLimit` で、件数、サイズ、同時到達、末尾、先頭の大きな項目、件数上限なしを検査しました。Go の `-overlay` でネットワーク情報を経路とホスト各 3 件に置き換え、`max_routes=1`、出力上限 1 バイトで経路は `items`、ホストは `bytes`、次の位置は 1 でした。
- 共通処理の呼び出し元は `internal/tools` の `admin.go`、`archive.go`、`container.go`、`data_query.go`、`exec.go`、`files.go`、`log_file.go`、`log_follow.go`、`net_config.go`、`net_conn.go`、`net_system.go`、`proc_inspect.go`、`registry_windows.go`、`sched.go`、`search_find.go`、`search_grep.go`、`search_manifest.go`、`sqlite_query.go`、`system.go` です。
- 実ファイル 100,000 件と 100,001 件で `mtime`、`max_results=1`、`offset` が 0、99,999、100,000、`details` が真と偽の 12 条件を確認しました。候補打ち切りは 100,001 件だけ、続きは位置 0 だけです。100,001 件目を最新にしても対象外でした。候補とページの打ち切りは独立しています。
- `TestSearchResume`、`TestManifestResume`、`TestPageResumeChanges` で両順序、同時刻、親子、種類別配列、除外、位置の削除・更新、壊れた値、別ツール、条件変更、最大整数、キャンセルを検査しました。`TestManifestUnreadableLink`、`TestManifestOthers` でリンクと特殊ファイルを確認しました。
- `TestBestMatches` で同時刻を含む 401 件を全件安定ソートした結果と照合しました。先頭、197、390、401 の各位置で 13 件を要求し、各候補の追加後に保持件数が位置と件数の和、カーソルでは 13 件を超えないことを確認しました。

## ページ処理の測定

`go test ./internal/tools -run '^$' -bench '^BenchmarkPageWalk$' -benchtime=10x` を実行しました。32 ディレクトリに各 32 ファイル、各ファイルは 3 バイトで更新時刻を固定し、1 回に 16 件取得します。準備と片付けを除外しました。変更前は `git archive` した比較元に訪問カウンターと同じ測定コードを加えました。各行は 10 回の平均で、時間の単発値だけでは合否を判定しません。

Table: 1 回当たりの測定値

| 方式 | 順序・対象 | 開始位置 | 時間 (ns) | 割り当て (バイト) | 割り当て (回) | 訪問 (件) |
| --- | --- | ---: | ---: | ---: | ---: | ---: |
| 変更前 | パス | 0 | 126510 | 19870 | 357 | 17 |
| 変更前 | パス | 32 | 176057 | 37086 | 753 | 49 |
| 変更前 | パス | 960 | 2844487 | 554778 | 13585 | 977 |
| 変更前 | 更新日時 | 0 | 6562566 | 1296429 | 16028 | 1056 |
| 変更前 | 更新日時 | 32 | 6293142 | 1294582 | 16061 | 1056 |
| 変更前 | 更新日時 | 960 | 6508110 | 1311028 | 16989 | 1056 |
| 変更前 | マニフェスト | 0 | 617319 | 557162 | 455 | 18 |
| 変更前 | マニフェスト | 32 | 636036 | 563859 | 595 | 50 |
| 変更前 | マニフェスト | 960 | 1932548 | 778167 | 6010 | 978 |
| 位置指定 | パス | 0 | 148948 | 22283 | 373 | 17 |
| 位置指定 | パス | 32 | 256300 | 38599 | 767 | 49 |
| カーソル | パス | 32 | 147177 | 35532 | 710 | 49 |
| 位置指定 | パス | 960 | 2829187 | 558683 | 13603 | 977 |
| カーソル | パス | 960 | 135706 | 28916 | 577 | 49 |
| 位置指定 | 更新日時 | 0 | 6312403 | 912287 | 16053 | 1056 |
| 位置指定 | 更新日時 | 32 | 5379036 | 931893 | 16119 | 1056 |
| カーソル | 更新日時 | 32 | 5934899 | 913743 | 16061 | 1056 |
| 位置指定 | 更新日時 | 960 | 6506948 | 1562768 | 17986 | 1056 |
| カーソル | 更新日時 | 960 | 5369636 | 918220 | 16062 | 1056 |
| 位置指定 | マニフェスト | 0 | 675250 | 562219 | 471 | 18 |
| 位置指定 | マニフェスト | 32 | 808635 | 567143 | 608 | 50 |
| カーソル | マニフェスト | 32 | 755976 | 569515 | 587 | 50 |
| 位置指定 | マニフェスト | 960 | 1862700 | 784211 | 6027 | 978 |
| カーソル | マニフェスト | 960 | 651806 | 601585 | 525 | 50 |

位置 960 のカーソルではパス順とマニフェストの訪問数が減りました。更新日時順では全候補を訪問します。深い位置を `offset` で指定すると変更前より割り当てが増える場合があります。カーソルは同じプロセスで利用し、ツリー変更中の完全な再現は保証しません。

## 自動検査と制約

- レビュー前の `go test -count=1 ./...` は 33 パッケージで検証済みです。5 パッケージにはテスト ファイルがありません。`go vet ./...`、`git diff --check`、`make check-encoding check-gofmt check-completion`、追加した Go ファイルの `gofmt -l` を確認しました。
- Windows (amd64) と macOS (arm64) の `go build ./...` は検証済みです。補完の実行は Bash 4.4.20 で検証済みです。両 OS での実行、実 SSH 経由の再接続、zsh と fish の補完は、[外部 CI](#外部-ci-の検証結果) で検証済みです。
- `go test -race` で `internal/failure`、`tools`、`cli`、`bridge`、`server`、`session`、`jobs`、`transfer` の関連テストを実行し、8 パッケージで競合の報告はありませんでした。

## 受入前のレビューに対する回帰試験

- `TestRPCData` では、入れ子の整数 `9007199254740993`、元のコード、外側の説明を含む `outer: message` が分類の追加後も残ることを確認します。`TestRPCDataPreserved` では配列、文字列、`null`、既存の分類を上書きせず、元のエラーも変更しないことを確認します。
- `TestDoctor` では、名前解決、プロキシ、SOCKS の設定に不足がある場合に、起動前の `profile` で失敗することを確認します。名前解決の設定は `--connect` の有無を比較します。一覧の取得失敗時は `Open` から呼び出す共通の終了処理で接続を閉じます。
- `TestJSONErrorsOption` では、`--json-errors`、`=1`、`=TRUE`、`-json-errors=t` と無効なオプションの順序を変え、最初の引数エラーだけが JSON で返ることを確認します。`=0`、`=FALSE`、他の引数の値、`--` の後では通常の出力形式を保ちます。

### 再検証結果

上記の回帰試験、`go vet ./...`、`internal/failure`、`internal/bridge`、`internal/cli` の対象テストの `-race`、文書リンクとリファレンスの検査を確認しました。

`go test -count=1 ./...` は 32 パッケージで検証済み、5 パッケージはテスト ファイルなしです。`internal/forward` の `TestSOCKSFailuresAndIPv6Bind` は `backscratcher-test.invalid` の名前解決時に応答待ちの上限 10 秒に達し、単独のパッケージ検査でも再現しました。テスト プロセスに限って `RES_OPTIONS='attempts:1 timeout:1' GODEBUG=netdns=cgo go test -count=1 ./internal/forward` を実行し、同パッケージの全テストを確認しました。通常設定でのタイムアウトは残っています。システムの DNS 設定と転送の実装には手を加えていません。

## ステージング後のレビューに対する修正

ステージング済みの変更のレビューで、[最終仕様](261227-repo-feature-review-design.md) と異なる 8 件を確認し、修正しました。修正前後の動作は、ビルドした実行ファイルをローカルの別プロセスで起動して比較しました。

Table: 修正と回帰試験

| 対象 | 修正前 | 修正後 | 回帰試験 |
| --- | --- | --- | --- |
| JSON-RPC のコード | コードを持たないエラーが 0 になる | 従来の -32603 を保つ | `TestRPCDefaultCode` |
| 変更を伴わない拒否 | 編集箇所の不一致や既存ファイルへの新規作成などが `UNKNOWN`、`unknown` | 発生元で分類し、`retry=no` | `TestFailureCodes`、`TestCause` |
| 実行数の上限 | `UNKNOWN`、`unknown` | `UNKNOWN`、`yes` | `TestExecLimitIsTemporary`、`TestMaxJobsSlotReturnsWhenStartFails` |
| `doctor` の失敗理由 | 段階名だけを出力 | 理由とコマンドの標準エラーの末尾を、伏せ字を適用して標準エラーに出力 | `TestDoctor`、`TestDoctorCommandOutput` |
| 再接続中の転送 | `UNKNOWN`、`unknown` | 送信前は `RECONNECTING`、`yes`。転送中の切断は `RECONNECTING`、`unknown`。`--reconnect` がなければ `DISCONNECTED`、`unknown` | `TestReconnectRestoresTheConnection`、`TestTransferLosesConnection`、`TestConnErrorCause` |
| `capabilities` の条件 | `container_list`、`container_logs` の `host` と `sched_list` の `path` が欠落 | ハンドラー内の検査を入力の型で宣言し、条件に反映 | `TestCapabilityConditions` |
| 起動前の設定エラーの監査 | `connect` の失敗を記録しない | 失敗を 1 件記録 | `TestSetupFailureIsAudited` |
| 環境の再適用に失敗した理由 | 警告と監査に理由がない | 終了コードまたは失敗の種類を `environment_recovery_reason` と警告に記録 | `TestReconnectUnapplied`、`TestEnvFailure` |

外部コマンド、コンテナー エンジン、OS のアクセス拒否など、副作用の有無や再送の安全性を発生元で断定できない失敗は、`UNKNOWN`、`unknown` のままです。

### 修正後の検査

- `go test -count=1` は、通常の名前解決の設定で、テストのある 33 パッケージすべてを検証済みです。
- `go test -race` を、変更した `internal/failure`、`tools`、`server`、`bridge`、`session`、`cli`、`clientproxy`、`jobs`、`transfer`、`policy`、`textenc`、`forward` の全テストで実行し、競合の報告はありませんでした。`tools` は、次節の修正後に対象のテストだけを再実行しました。
- `go vet ./...` は Linux (amd64)、Windows (amd64)、macOS (arm64) を対象に確認しました。Windows と macOS での実行と、実 SSH 経由の接続は、[外部 CI](#外部-ci-の検証結果) で検証済みです。

### 外部の DNS に依存するテストの修正

`TestSOCKSFailuresAndIPv6Bind` のタイムアウトは、存在しない名前の問い合わせをテスト環境の DNS に送り、その応答に約 10 秒かかることが原因です。転送の実装は、応答を受けた後に正しいコードを返します。

テスト内の DNS サーバーが「名前が存在しない」と応答する `testutil.NoNames` を追加し、名前解決から SOCKS の応答までの実装を変えずに検証します。システムコールの追跡で、同じ依存を `TestNetRequestHTTPConnectTo`、`TestNetRequestHTTPConnectToRedirect`、`TestSettingsAndStatus`、`TestHosts` にも確認し、修正しました。`TestHosts` は `policy.LookupIP` を置き換えます。

- `TestSOCKSFailuresAndIPv6Bind` は 20 回の連続実行で検証済みです。1 回の実行時間は 10 秒のタイムアウトから約 0.01 秒になりました。
- 修正後の追跡では、`forward`、`policy`、`clientproxy`、`tools` から環境の DNS への問い合わせはありませんでした。`cmd/backscratcher` の追跡は時間内に終わらず、一部が未検証です。

## 外部 CI の検証結果

[プル リクエスト #379](https://github.com/Hondarer/backscratcher-mcp/pull/379) と、マージ後の `main` (`4156defb`) の [CI](https://github.com/Hondarer/backscratcher-mcp/actions/runs/52119716079) で、すべてのジョブが成功しました。次の表は `main` での結果です。Go は 1.27.5 です。

Table: 外部 CI の検証結果

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| Linux での全テスト | 検証済 | `go test -count=1 ./...`。Ubuntu 26.04 (amd64)、Ubuntu 24.04 (arm64) |
| Windows での全テスト | 検証済 | 同上。Windows Server 2025 (amd64) |
| macOS での全テスト | 検証済 | 同上。macOS 26 (arm64、amd64) |
| 競合検査 | 検証済 | `make test-race`。Ubuntu 26.04 (amd64) |
| 補完 | 検証済 | Linux は bash、zsh、fish。macOS は bash、zsh。Windows は Git Bash、PowerShell 7、Windows PowerShell 5.1 |
| 実 SSH 経由の再接続と `env_init` の再適用 | 検証済 | `skills` ジョブ。Ubuntu 26.04 (amd64) からコンテナーの OpenSSH サーバーへ接続し、`ssh` の強制終了後の再接続、再適用、監査ログを確認 |
| Windows の接続先への SSH 接続と配置 | 検証済 | `ssh-windows` ジョブ。Windows Server 2025、OpenSSH 9.5。cmd、Windows PowerShell、PowerShell 7、bash の直接接続と多段接続 |
| Windows での `doctor` のコマンド出力の表示と、環境の再適用に失敗した理由の表示 | 未検証 | `TestDoctorCommandOutput` と `TestReconnectUnapplied` は POSIX のシェルを使うため、Windows では実行しない |

環境に依存するテストは、対象外の OS では実行しません。
