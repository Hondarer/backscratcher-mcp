# backscratcher 開発ガイド

> [!NOTE]
> この文書が正本です。英訳は [../en/development.md](../en/development.md) にあります。内容が一致しない場合は日本語版が優先されます。

`backscratcher` のビルド、ソース構成、設計規約、ツールの追加手順、テストとリリースの手順をまとめます。

## 開発環境

Table: 開発環境

| 項目 | 要件 |
|---|---|
| Go | 1.26 以降 (`go.mod` の `go` ディレクティブ)。ビルドに使う版は `toolchain` の行 ([依存](#依存)) |
| make | GNU make。Windows では、`sh` (Git for Windows または MSYS2) が PATH に必要。`Makefile` のレシピは POSIX のシェルを前提とするため、`sh` がないと GNU make は cmd.exe で実行し、`make build` などが失敗する |
| 任意 | bash (シェルの補完の確認)、node (スキルの Node.js のテスト)、shellcheck (スキルのシェルの静的検査)、python3 と ruff (Python のスクリプトの検査と、版の範囲の表のテスト)。`make check` は、ない場合にその検査を省く。govulncheck は `go.mod` の `tool` の指定から `go tool govulncheck` で動くため、別に入れる必要はない |
| OS | Linux、macOS、Windows のいずれか (クロス ビルドにより 1 台で全ターゲットを生成可能) |

外部の C ライブラリには依存せず、常に `CGO_ENABLED=0` で静的ビルドします。

## ビルド

Table: make のターゲット

| コマンド | 内容 |
|---|---|
| `make` | `vet`、`test`、`build` を順に実行する |
| `make build` | 開発機の OS・アーキテクチャー向けに `dist/backscratcher` を生成する |
| `make dist` | 配布用の 6 バイナリ (`dist/backscratcher-{linux,windows,darwin}-{amd64,arm64}[.exe]`) を生成し、`backscratcher-connect` スキルの `bin/` にも複製する (macOS 用は接続元の `backscratcher bridge` 専用) |
| `make size` | 配布と同じフラグ (`CGO_ENABLED=0`、`-trimpath`、`-ldflags "-s -w"`) で linux/amd64 のバイナリ `dist/backscratcher-linux-amd64` を生成して大きさを表示し、続けてシンボル付きのバイナリ (`dist/size/`) を作って `go tool nm -size` で集計した、モジュールごとのシンボルの大きさの表を表示する ([バイナリの大きさ](#バイナリの大きさ)) |
| `make dns-lib` | 開発機のアーキテクチャー向けに名前解決アダプター `dist/libbackscratcher_dns-linux-<arch>.so` を生成する (Linux のみ。glibc 2.17 より新しいシンボルを必要とする場合は失敗する) |
| `make release` | Release 添付用アーカイブを `dist/release/` に生成する ([リリース](#リリース)) |
| `make check` | CI の Linux のジョブと共通の検査を実行する ([make check の検査](#make-check-の検査)) |
| `make test` | 全パッケージのテストを実行する |
| `make test-race` | 全パッケージのテストをデータ競合の検査付き (`go test -race`) で実行する |
| `make cover` | 全パッケージのテストを `go test -coverprofile=dist/coverage.out` で実行し、パッケージごとと全体の文 (statement) のカバレッジの表 (Markdown) を `dist/coverage.md` に書いて表示する。パッケージごとの率は文の数で重み付けし (`go test` の `coverage:` の行と同じ)、全体の率は `go tool cover -func` の `total:` の行。率の下限はない |
| `make vet` | Linux、Windows、macOS 向けに `go vet` を実行する (Windows と macOS 向けだけの `make vet-cross` もある) |
| `make clean` | `dist/` とスキルの `bin/` を削除する |

バージョンは `git describe --tags --always --dirty` から埋め込みます (Git 情報がない場合は `dev`)。  
バージョンを明示する場合は `make dist VERSION=v20261202.0.0` のように指定します。

### make check の検査

`make check` は、次の表のターゲットをすべて実行します。ターゲットは個別にも実行できます。

Table: make check の検査

| ターゲット | 検査の内容 |
|---|---|
| `check-modes` | スキルのスクリプトの実行権限 |
| `check-encoding` | 文字コード |
| `check-gofmt` | `gofmt -l` |
| `vet` | `make vet` と同じ |
| `test` | `make test` と同じ |
| `test-race` | `make test-race` と同じ |
| `check-node` | スキルの Node.js のテスト |
| `check-shellcheck` | `shellcheck` |
| `check-python` | Python のスクリプトの検査 (`python3 -m py_compile` と `ruff check`) |
| `check-engine-range` | 版の範囲の表のテスト (`engine-range.test.py`) |
| `check-completion` | シェルの補完の確認 (`scripts/check-completion.sh`。zsh と fish は、ある場合だけ) |
| `check-vulncheck` | `govulncheck` (`go tool govulncheck ./...`) |

bash、node、shellcheck、python3、ruff がない環境では、その検査を省いた旨を出力して続けます (CI では必須)。CI の Linux のジョブが実行する検査のうち、カバレッジの計測 (`make cover`)、コンテナーを使うスキルのテスト、`sudo` のテストは含みません。

### バイナリの大きさ

`make size` は、外部の道具を使わずに、配布のバイナリの大きさとその内訳を出します。

1. 配布と同じフラグで linux/amd64 のバイナリを `dist/backscratcher-linux-amd64` に生成し、バイト数を表示する。
2. シンボルを落とさない (`-s -w` なし) 同じバイナリを `dist/size/` に別に生成する。配布のバイナリはシンボルを落としているため、集計できないからである。
3. `go list -deps` でパッケージとモジュールの対応を作り、`go tool nm -size` のシンボルをモジュールごとに合計して、大きい順の表を出す。標準ライブラリは 1 行にまとめる。どのパッケージにも属さないシンボル (ランタイムの表、型の情報) は `(other)` にまとめる。ファイルの領域を使わない、ゼロ初期化のデータ (`nm` の種類 `B`、`b`) は数えない。

表の合計は、バイナリ全体より小さくなります。関数の表 (`pclntab`) などの、シンボルに結び付かない領域が残るためです。

測定値 (`make size`、Go 1.27.5、Linux x86_64 のホストでの linux/amd64 のビルド):

Table: モジュールごとのシンボルの大きさ (上位 8 件。配布のバイナリ全体は約 22.6 MB)

| モジュール | シンボルの大きさ (バイト) |
| --- | ---: |
| 標準ライブラリ | 4,787,244 |
| `modernc.org/sqlite` v1.64.0 | 2,009,473 |
| 本プロジェクト | 1,740,553 |
| `(other)` | 1,640,913 |
| `golang.org/x/text` v0.45.0 | 795,289 |
| `github.com/modelcontextprotocol/go-sdk` v1.9.0 | 630,583 |
| `github.com/itchyny/gojq` v0.12.21 | 486,680 |
| `github.com/klauspost/compress` v1.21.0 | 151,275 |
| シンボルの合計 | 13,154,003 |

#### 削減の判断

配布のバイナリは、今の 1 種類 (全機能入り) を保ちます。軽量版の配布や、実行ファイルの圧縮は行いません。

- 最大の外部モジュールは `modernc.org/sqlite` (`sqlite_query` ツール) で、シンボルの大きさの約 15% です。次の `golang.org/x/text` (文字コードの変換)、`gojq` (`data_query` ツール)、`klauspost/compress` (チャネルの圧縮と、圧縮ファイルの展開) を合わせても約 11% です。標準ライブラリと本プロジェクトのコードが約半分を占め、1 つの機能を外しても、削減は最大で 2 MB 程度です。
- 機能を外すと、その機能のツールが接続先で使えなくなります。接続先ごとに版の組み合わせ (全機能入りと軽量版) が増え、bridge と接続先の版を揃える運用 ([更新](operations.md#更新)) が複雑になり、`backscratcher-connect` が配布する `bin/` のバイナリも種類が増えます。
- 更新で転送するのはバイナリ 1 つで、同じバイナリが接続先にあれば `deploy.sh` が転送を省くため、大きさが操作の負担になる場面は限られます。

## ソースの構成

次の一覧は抜粋です。`internal/tools/` は、ツールを実装するファイルと主な共通処理だけを挙げています。

```text
cmd/backscratcher/        エントリー ポイント (監視用のプロセス、remote-dns の設定を片付ける見張りプロセス、sudo と SSH の askpass、環境書き出し役、ssh・scp の名前の先行判定、サブコマンドの表 (root()) による振り分け、--mcp のフラグ解析、操作ログ初期化、stdio 起動)
internal/sessionenv/   初期化コマンドの環境差分の取得、スナップショット、セッション環境と起動時の初期化の状態の保持
internal/server/       MCP サーバーの構築 (ポリシー解決、実行時部品 (Session) の受け渡し、ツール登録、初期化案内)
internal/policy/       ポリシー (ツール選択、許可パス、許可・拒否コマンド、接続先ホスト、環境変数除外、事前確認、伏せ字) の解析と検査、リモート転送の待ち受けポート範囲
internal/tools/        各ツールの実装
  tools.go             ツール グループと登録、ポリシー検査・事前確認・伏せ字・操作ログ記録の共通ラッパー
  args.go              引数解釈の共通処理 (文字コード、text / base64、until、出力上限)
  policy.go            入力型ごとのパス検査対象 (PathArgs)、事前確認 (multi round-trip)、伏せ字処理
  progress.go          進捗通知
  ansi.go              端末出力の整形 (エスケープ シーケンス除去と CR 処理)
  help.go              help_get ツール、help リソース、初期化応答の instructions 生成
  help/*.md            help の各トピック本文 (バイナリに埋め込み)
  exec.go              exec_run、job_*
  env.go               env_init、env_clear、起動時の初期化 (RunStartupInit) と待機
  files.go             fs_list、fs_stat、fs_chmod
  files_read.go        fs_read
  files_write.go       fs_write
  edit.go              fs_edit
  diff.go              fs_diff
  archive.go           archive_list、archive_read
  batch.go             batch_call
  data_query.go        data_query (jq の照会)
  sqlite_query.go      sqlite_query (SQLite の読み取り)
  fs_du*.go            fs_du (OS 別の stat の読み取り)
  fsops.go             fs_mkdir、fs_move、fs_copy、fs_symlink、fs_remove
  search.go            検索ツールの登録、ディレクトリ走査と除外
  search_grep.go       search_grep
  search_find.go       search_find
  search_manifest.go   fs_manifest
  glob.go              glob 照合 (**、{a,b})
  system.go            exec_sudo、sys_get_info、proc_list
  processes_*.go       proc_list の OS 別実装 (/proc、Windows API)
  net*.go              net_request_http、net_exchange、net_check、net_list_listeners、net_list_interfaces、net_list_connections、net_get_config
  listen_*.go          net_list_listeners の OS 別実装 (/proc/net、netstat)
  admin.go             proc_kill、svc_*、log_query、disk_list の入出力定義と共通処理
  admin_*.go           OS 別管理実装 (systemd / journald、サービス コントロール マネージャー / イベント ログ)
  registry*.go         reg_read、reg_write、reg_delete (Windows)
  log_*.go             log_read_file
  container*.go        container_list、container_logs
  sched*.go            sched_list
  proc_inspect*.go     proc_inspect
  register_sysinfo.go  net_list_connections、net_get_config、proc_inspect の登録
internal/bridge/       backscratcher bridge (接続元の中継 (Relay: 1 つの接続先を複数の MCP クライアントで共用)、transfer_push、transfer_pull、転送・プロキシ ツールと dns_status の公開)
internal/session/      backscratcher session (中継の常駐、Unix ドメイン ソケットでの待ち受け、切り離し、端末での確認、状態・停止・一覧)
internal/cli/          backscratcher call、backscratcher tools (入力スキーマによる引数の変換、結果の出力)
internal/cmdline/      コマンドラインの規約 (終了コード、サブコマンドの表とヘルプ、オプションの解析)
internal/doclinks/     文書のリンクとコード ブロックのフェンスの検査 (テストだけ。backscratcher は使わない)
internal/skilllib/     スキルが持つ共有シェル補助処理の複製が正本と一致する検査 (テストだけ。backscratcher は使わない)
internal/ownerdir/     本人だけが使えるディレクトリとファイルの作成、権限の制限、確認 (セッションのソケット、プロキシの URL ファイル、ssh-pass の保存先、パスワード ファイル)
internal/channel/      SSH stdio 上の多重化チャネル (機能ネゴシエーション、双方向ストリーム、フロー制御) と、その上の機能が共有する部品 (接続の応答と中継、接続のイベントと接続番号、開いている接続の数え方、失敗の分類と理由、同時接続数の上限、状態ツールの履歴と出力型)
internal/clientproxy/  クライアント経由 HTTP プロキシ (bridge 側の宛先検査と bridge からの接続、接続先側の認証付きプロキシ)
internal/forward/      ポート転送 (常設転送の書式解析、bridge 側の待ち受け・SOCKS5・forward_*、接続先側の発信と待ち受け)
internal/routeproxy/   backscratcher connect (SSH 経路プロキシ用の ProxyCommand。CONNECT と Basic 認証)
internal/sshpass/      backscratcher ssh-pass、backscratcher ssh・scp (ssh・scp の名前のリンク) と SSH_ASKPASS の応答 (保存、問い合わせの照合、拒否の検出)
internal/remotedns/    接続元を使う名前解決 (bridge 側のリゾルバー、接続先側の UNIX ソケット待ち受けとアダプター配置、ループバックの DNS サーバー)
  assets/preload.c     LD_PRELOAD 用名前解決アダプター (libbackscratcher_dns-linux-<arch>.so のソース)
internal/proc/         子プロセス起動 (接続先のツール用の Command・Run、接続元用の Local)、シェルの表 (shells.go) と OS 別シェル実行、プロセス ツリー終了、シグナル送信、生存確認
  proc_unix.go         Linux (プロセス グループ、SIGKILL、シグナル名の表)
  proc_windows.go      Windows (cmd コマンドライン、TerminateProcess によるツリーの終了)
  groups*.go           起動したプロセス グループとセッションの記録と、残ったプロセスの終了
  groupwatch_*.go      backscratcher が突然終了したときに、記録したグループを終了させる監視用のプロセス (Linux)
internal/pty/          疑似端末 (Linux は creack/pty、Windows は ConPTY API)
internal/jobs/         長時間ジョブ管理 (パイプ・疑似端末、シグナル、終了済みジョブの破棄)
internal/term/         接続元の端末 (端末の判定、先行入力の破棄、エコーを止めた行とパスワードの問い合わせ)
internal/limit/        出力上限管理 (先頭・末尾を残す Buffer、オフセット読み取り用の Ring)
internal/textenc/      文字コード変換 (エンコーディング名解決、自動判定、ファイル全体と行ごとの復号 (DecodeWhole、Lines)、入出力変換、OS 既定文字コード取得)
  system_unix.go       Linux (ロケール環境変数から判定)
  system_windows.go    Windows (GetOEMCP、GetACP)
internal/audit/        操作ログ (JSON Lines)
internal/config/       起動オプションの設定値と既定値 (実行時に生成する部品は持たない)
internal/askpass/      exec_sudo のパスワードを sudo -A へ渡す askpass ヘルパー
internal/wire/         bridge と接続先ツールが共有する名前と転送データ型
internal/bytesize/     バイト数の表示用整形 (接続先ツールと bridge で共有)
internal/transfer/     bridge と接続先の間のファイル転送 (チャネルのストリームでの送受信、照合、再開)
internal/profile/      接続のプロファイルの読み取りと、コマンド ラインの引数への展開
internal/argsb64/      接続先の起動オプションと --args-b64 の値の変換
internal/fswalk/       ディレクトリの走査 (起点がディレクトリへのリンクの場合はたどる)
internal/diskfree/     ファイル システムの空き容量の取得
internal/procfs/       Linux の /proc からのプロセス情報の読み取り
internal/testutil/     パッケージ横断のテスト用ヘルパー
internal/version/      バージョン情報
.agents/skills/backscratcher-connect/
                       接続先へのバイナリ配置・起動確認スキル (bin/ は make dist で生成、Git 管理外)
.agents/skills/backscratcher-cli/
                       MCP を使えない環境で、backscratcher session・tools・call により接続先を操作するスキル
.agents/skills/backscratcher-code-server/
                       接続先への code-server 導入スキル (packages/ は download で取得、Git 管理外)
.agents/skills/backscratcher-vscode-remote-ssh/
                       接続先への VS Code Remote - SSH 接続スキル (packages/ は fetch で取得、Git 管理外)
.agents/skills/backscratcher-coding-agents/
                       接続先での CLI 型 AI コーディングエージェント導入・検証スキル
docs/ja/               文書の日本語版 (正本)
docs/en/               文書の英語版 (docs/ja/ の英訳)
```

## 設計上の約束

実装を変更する際は、次の規約を遵守してください。

- **標準出力への書き込み禁止**: `--mcp` と `bridge` では、標準出力は MCP の JSON-RPC 通信専用です。`session`、`call`、`tools` などの接続元で使うサブコマンドは、結果を標準出力に出力します。診断ログは標準エラー (`log` パッケージ)、操作記録は `audit` パッケージへ出力します。セッション環境の書き出し役も標準出力には何も書きません。MCP の通信路を環境変数の搬送に使わず、所有者だけがアクセスできる一時ファイルへ記録します。
- **コマンド ラインの規約は `cmdline` にそろえる**: サブコマンドは `cmd/backscratcher/main.go` の表 (`root()`) に、子コマンドは各パッケージの `cmdline.Group` に、名前、関数、1 行の要約で登録します。入口の関数は `func(args []string, io cmdline.IO) int` の形で、引数は `cmdline.Flags` で解析します。`ssh`、`scp`、`connect` は、引数の形を外部のコマンドに合わせるため自分で解析します。
    - 明示的なヘルプ (`help`、`-h`、`--help`) と版の表示は標準出力に出して 0、使い方の誤りは標準エラーに誤りの 1 行と短い使い方を出して 2 です。
    - 終了コードは `cmdline` の定数だけを使います: 0 成功、1 実行時の失敗、2 使い方の誤り、4 セッションがない・接続が切れた、5 割り込み。0 以外の値は 1〜125 に限り、Windows の `abort()` が使う 3 は使いません。例外は `ssh`・`scp` のラッパーで、`ssh`・`scp` の終了コードを返し、ラッパー自身の失敗は `ssh` と同じ 255 にします。新しい意味の終了コードが必要な場合は、この体系に加えてから使います。
- **子プロセスの起動は `proc` を通す**: `exec.Command` を直接使いません。
    - 接続先でツールのために起動するプロセス (出力を集めるもの) は、`proc.Command` または `proc.Run` を使い、標準入出力を引き継ぎません。これらはプロセス グループを分け、環境変数を絞り、出力の量を制限します。
    - 接続元で起動するプロセス (`bridge` の `ssh`、`session` の常駐プロセス、`sshpass` のラッパー) は `proc.Local` を使います。`proc.Local` はプロセス グループを分けず、標準入出力を引き継ぐため、子プロセスが端末でパスワードを問い合わせられます。出力を読む場合やパイプを使う場合は、起動前に該当する欄を置き換えます。
- **シェルの一覧は 1 か所**: 使えるシェルとその系統 (POSIX、cmd、PowerShell) は `internal/proc/shells.go` の OS ごとの表にだけ書きます。起動の引数、環境の取り込み、検証 (`proc.CheckShell`、`proc.CheckWindowsShell`)、エラー文、ツールの引数とフラグの説明は表から作ります。ツールの引数の説明では `{shells}` と書くと、登録時に表のシェルの一覧に置き換わります。
- **数値引数の範囲**: ツールの数値の引数は、上限を超える値と負の値を入力エラーにします。知らせないまま上限の値に下げることはしません。
    - エラー文は、`<引数> must be at most <上限>: <値>` と `<引数> must not be negative: <値>` の形にします。上限をサーバーの設定で決める引数は、設定の名前も文に入れます (`timeout_sec must be at most 1800 (--max-timeout): 3600`)。
    - 0 は省略と同じで既定値を使います。負の値に意味があるのは `fs_read` と `job_read` の `offset` だけです。
    - 検査は、端末の大きさの変更や入力の送信などの副作用より前に、`internal/tools/args.go` の補助関数で行います。時間の引数は `config.Config.TimeoutArg` で検査します。`TimeoutArg` は、引数の単位のまま上限と比べてから `time.Duration` に変換するため、あふれません。
    - 新しい数値の引数には、上限を決めて同じ形で検査し、`jsonschema` の説明に上限と「超えるとエラー」を書きます。
- **出力サイズの上限設定**: ツールの出力は `limit` パッケージまたは件数上限により `--max-output` 程度に収め、切り詰めた場合は `truncated` フィールド等で明示します。
- **機密引数のログ出力抑制**: 書き込み内容や標準入力など操作ログに残すべきでない引数は、入力型に `AuditArgs() any` (`audit.Redactor`) を実装してマスクします。
- **ツール内部での文字コード変換**: ツールの入出力は常に UTF-8 とします。接続先の文字コードとの変換には `textenc` パッケージを、文字コード指定引数の解決には `textenc.ParseAuto` (自動判定を許す引数) または `textenc.ParseFixed` (既定の文字コードを持つ引数) を使用し、分割読み取り時はマルチバイト文字の境界を分断しないようにします。
- **共通部品の再利用**: 同じ処理を各ツールで再実装せず、次の部品を使用します。
    - 引数の解釈: `internal/tools/args.go` (`readCharset`、`writeCharset`、`decodeData`、`compileUntil`、数値引数の検査の `boundedArg`、`checkArg`、`nonNegativeArg`)
    - 一覧や検索の出力を上限に収めて続きの位置を返す処理: `pager` (`internal/tools/pager.go`)
    - BOM と UTF-16 の判定: `textenc.Choice.Detect`
    - UTF-8 以外の復号: `Encoding.DecodeUnlessUTF8`
    - 出力の伏せ字とプロキシ認証情報のマスク: `d.redact` と `d.mask`
    - プロセスの生存確認: `proc.Alive`
- **設定と実行時部品の分離**: `config.Config` は起動オプションの値のみを持ちます。実行時に生成する部品 (クライアント経由 HTTP プロキシ、ポート転送、名前解決の接続先側) は `server.Session` を経由して `tools.Deps` に渡します。ポリシーは `server.NewPolicy` で 1 回だけ生成し、ツールとポート転送で共有します。
- **bridge と接続先ツールの分離**: `internal/bridge` は `internal/tools` を import しません。両者が共有する MCP クライアント名、転送単位、マニフェストのデータ型は `internal/wire` に置きます。
- **フラグ引数を避けた API**: 動作を切り替える bool 引数は追加せず、関数を分ける (`CheckRead` と `CheckWrite`、`Signal` と `SignalGroup`、`ParseAuto` と `ParseFixed`) か、名前付きフィールドを持つ構造体 (`forward.TargetOptions`、`policy.Tool`) で受け取ります。
- **命名の統一**: 変数、出力フィールド、識別子の名前を次のようにそろえます。
    - エラー変数は `err`、オプション構造体の引数は `opt` とし、組み込み関数と同名の変数 (`max`、`min` など) は使用しません。
    - 同じ意味の値には同じ名前を使い (接続 ID は `connID`、`*channel.Conn` は `conn`)、HTTP ステータスは `net/http` の定数で記述します。
    - 出力フィールドでは、1 回の試行の結果 (接続イベント、転送のファイル別結果) を `result`、継続している状態 (セッション、プロセス、サービス) を `state` と呼びます。`status` はジョブ状態のスナップショットと HTTP ステータス コードに限ります。
    - パッケージ外から使わない識別子は公開しません。
- **接続のイベントと同時接続数の上限**: チャネルで接続を運ぶ機能 (HTTP プロキシ、ポート転送、remote-dns) は、`internal/channel` の共通の部品を使います。
    - 状態のツールのイベントは `channel.ConnEvent` です。規則は「接続の試行に、確立 (`allowed`) または失敗 (`denied`、`failed`) で 1 件。確立した接続は、終了 (`closed`) でもう 1 件」で、`connection_id` はセッションで 1 つのカウンター、`side` は拒否または失敗が決まった側です。
    - 確立した接続は `channel.Traffic` (`channel.Relay` の `RelayOptions.Traffic`。中継の経路にロックを加えないアトミックな加算) で数え、開いている間は `channel.OpenTable` で状態のツールの `connections` に示し、終了で `Traffic.Close` のイベントを記録します。終了の理由は `channel.Relay` の戻り値です。中継を実行している端で閉じた接続では `""` になるため、`channel.Relay` を呼び出す機能 (HTTP プロキシ、ポート転送) が `forward closed` または `session ended` に決めます。
    - 失敗の分類は `channel.DialCode` と `channel.ListenCode`、待ち受けの同時接続数の上限は `channel.Limiter` (`remote-dns` は `channel.MaxStreams` = 64、HTTP プロキシとポート転送は `channel.NewLimiterMax(channel.MaxNonDNSStreams, ...)` = 56) です。上限に達したときに呼び出す記録の関数は、`Limiter` を作る機能 (HTTP プロキシ、ポート転送、remote-dns) が渡します。理由の文 (`reason`) は固定の文字列で、加工しません。
- **オプション名の規則**: 宛先やポートの規則のオプションは `<機能>-<向き>-allow-<対象>` (`--forward-local-allow-host`、`--forward-remote-allow-port`、`--transfer-allow-path`)、接続先で機能を許可するスイッチは `--permit-<機能>` (`--permit-proxy`、`--permit-forward-local`) と呼びます。出力のフィールド名はオプション名に合わせます (`permit_forward_local`、`local_allow_hosts`)。宛先の規則は、オプションでもツールの引数でも `policy.ParseHostRules` で解析し、ホスト名の glob または CIDR と任意のポート、カンマ区切りの複数指定を受け付けます。宛先が TCP の規則では `unix:` を拒否します。
- **ツールの引数と出力の名前の規則**: 値の種類ごとに、[ツールの引数と出力の名前](#ツールの引数と出力の名前) の形にそろえます。
- **MCP 情報のみでの自己完結**: ツール説明、引数説明、`help_get` 本文、エラー メッセージは、エージェントが次の操作を判断できるよう具体的に記述します。
- **OS 差異の内部吸収**: OS 固有処理は `runtime.GOOS` 分岐または `_unix.go`、`_windows.go` ファイルに分離します。
- **既定は無制限・明示指定のみ制限**: 起動オプションで指定されたポリシーのみを適用します。新規ツールで制限が回避されないよう、次のように実装します。
    - パス引数を持つ入力型には `PathArgs` を実装します。リンクを通る書き込みは `PathArgs` の書き込みで、リンク先を検査します。
    - 項目そのものを変えるパス、つまり消す、改名する、置き換える、リンクを作るパスは、`EntryPathArgs` を実装して `CheckWriteEntry` で検査する入力型にします。
    - プログラムを起動する入力型には `CommandArgs` を実装します。管理ツール (`svc_list`、`svc_status`、`svc_control`、`log_query`、`sudo` 付きの `proc_kill`) も、Linux では `systemctl`・`journalctl`・`kill`・`sudo` を起動するため `CommandArgs` を実装しています。
    - ネットワーク接続先は `d.Policy.CheckHost` で検査し、接続は `d.Policy.DialContext` で行います。CIDR 規則を、実際に接続するアドレスにも適用するためです。
- **大きなファイル配置前の空き容量確認**: 接続先に大きなファイルを書き込む処理 (転送、ダウンロード、展開) は、書き込みを始める前に空き容量を確認し、足りない場合は何も書き込まずにエラーを返します。ツールでは `checkSpace`、`bridge` では `checkRemoteSpace` (`fs_stat` の `available_bytes`)、スキルのスクリプトでは `df` または `DriveInfo` を使用します。
- **スキルのスクリプトが接続先へ渡す値の検査と引用**: スキルのスクリプトが接続先や中継のシェルの文面へ埋め込む値は、次のどちらかで扱います。
    - シェルが特別に扱わない文字だけに限定して検査します。`deploy.sh`、`status.sh`、`uninstall.sh` の配置先のパスは、`target.sh` の `safe_path` で検査します。配置先のパスは引用せずに埋め込むため、空白を含む Windows のパスは `target.sh` の `default_paths` が 8.3 形式の短い名前に変換し、短い名前がない候補は使いません。
    - 単一引用符で引用します。ただし、`remote.sh` が中継のシェルへ渡す次段のホスト名とコマンドは、英数字と `_@%+=:,./-` と空白だけでできている場合は引用しません。cmd、PowerShell、POSIX のシェルのどれでも同じ語として読まれるためです。この判定と引用は、共通の `posix.sh` の `plain_word` と `hop_quote` で行います。`probe.sh` の `--args-b64` への置き換えも、同じ `plain_word` で判定します。
- **先頭が `-` の値の拒否**: スキルのスクリプトが接続先や中継のシェルの文面へ埋め込む値のうち、配置先のパスと、`remote.sh` の経路の要素 (ホスト名とコンテナー名) は、引用の有無によらず、先頭が `-` なら拒否します。`ssh`、`rm`、`mkdir` などのオプションとして解釈されないようにするためです。
- **スキルのスクリプトが接続元に作る一時ファイル**: `mktemp` で作ります。
- **スキルのスクリプトが Windows の接続先へ送るコマンド**: PowerShell のスクリプトとして組み立て、`ps.sh` の `ps_encode` で `-EncodedCommand` の 1 行にして送ります。sshd の既定のシェル (cmd か PowerShell) に依存させないためです。
- **長時間処理のキャンセル対応**: ハンドラーの `ctx` は MCP クライアントからのキャンセル通知で完了するため、子プロセスや通信処理はすべて `ctx` に紐付けます。
    - 要求ではなくサーバーの寿命に属する処理 (起動時の初期化) は、`server.New` が返す停止関数で取り消せる専用の `ctx` に紐付けます。待っている要求のキャンセルは待機だけを終えます。
    - ファイルの読み取り、ディレクトリの走査、待機のように時間がかかり得る処理も、`ctx` に応じます。読み取りは `internal/tools/textlines.go` の `ctxReader` で包み、走査は項目ごと (ディレクトリは分割して読み、分割ごと) に `ctx` を確かめます。
    - 取り消された要求は、部分的な結果を成功として返さず、`ctx` のエラーを返します。始まっている 1 回の OS 呼び出しが戻るまでの待ちは対象外です。
- **コード コメントの英語統一**: Go コード、シェル スクリプト、Makefile、ワークフローのコメントと、スキル (`SKILL.md`) は英語で記述します (テスト データ内の日本語文字列はそのまま維持します)。
- **文書の正本は日本語**: `docs/ja/` の日本語版を正本とし、`docs/en/` に英訳を配置します。文書を変更する際は正本の日本語版を変更し、同じ変更で英語版へ反映します。内容が一致しない場合は日本語版が優先されます。`README.md` と `docs/README.md` には英語、日本語の順で両言語を記述します。
- **文書は最終仕様として記述**: 文書には、ユース ケース、手順、検証済みの範囲、制限を記述します。作業の経緯 (日付、誰が何を確認したか、調査の過程、ログの抜粋) は `docs/prompts/` に残します。詳細は [AGENTS.md](../../AGENTS.md#documentation-policy) を参照してください。
- **キャプション**: 表には、表の直前に空行を挟んで `Table: <表の内容>` の 1 行を付けます。Mermaid の図には、コード ブロックの直後に空行を挟んで `Figure: <図の内容>` の 1 行を付けます。コード ブロックにキャプションが必要な場合は、直後に空行を挟んで `CodeBlock: <コード ブロックの内容>` の 1 行を付け、その中のファイルのパスはインライン コードにします。フェンスには言語名だけを書きます (`{.json caption="..."}` のような属性は、GitHub の画面に表示されません)。
- **見出しの番号**: 文書の見出しには番号を付けません。例外として、`SKILL.md` の手順の見出しは、本文から「step 5.2」のように番号で参照するため、番号を付けます。

### ツールの引数と出力の名前

Table: ツールの引数と出力の名前

| 値の種類 | 名前の形 | 例 | 使う関数 |
|---|---|---|---|
| 文字コード (Shift_JIS など) | `charset` または `<対象>_charset` | `output_charset`、`stdout_charset` | `charset` は `internal/tools/args.go` の `readCharset`、`writeCharset`。`<対象>_charset` は `textenc.ParseAuto`、`textenc.ParseFixed` |
| 値のバイト列を文字列で表す形 (`text`、`base64`、出力では `auto`) | `<対象のフィールド>_encoding` | `content_encoding`、`body_encoding`、`response_body_encoding` | `internal/tools/args.go` の `decodeData`、`encodeData`、`dataEncodingArg` |
| 返す量の上限 | `max_<単位>` | `max_bytes`、`max_lines`、`max_entries`、`max_events` | `internal/tools/args.go` の `boundedArg`、`checkArg` |
| 時間 (秒で足りるもの) | 末尾が `_sec` | `timeout_sec` | `config.Config.TimeoutArg` |
| 時間 (1 秒より細かい指定が要るもの) | 末尾が `_ms` | `idle_ms` | `config.Config.TimeoutArg` |

列挙の引数は `enumArg` で解析し、誤りは `unknown <引数名> "<値>" (use a, b or c)` の形で取りうる値を示します。

文字コードの判定と復号は `internal/textenc` の `DecodeWhole` (ファイル全体) と `Lines` (行ごと) にそろえます。

### 検証済みの範囲と制限のひな形

機能ごとの文書には、本文に検証の記述を散らさず、`## 検証済みの範囲` と `## 制限` の節を設けます (全体の一覧表は作りません)。

- **検証済みの範囲**: 「対象」「状態」「方法と環境」の 3 列の表にします。状態の列には `検証済` または `未検証` の 2 値だけを入れ、条件や細部は他の列か本文に書きます。
- **制限**: 対象外の範囲と既知の制約を箇条書きにします。

```markdown
## 検証済みの範囲

Table: 検証済みの範囲

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| 対象の機能や項目 | 検証済 | 自動テスト / CI / コンテナー / 実機 (OS、CPU、libc、製品の版) |
| 未検証の項目 | 未検証 | なし (または未確認の範囲) |

## 制限

- 対象外の範囲や既知の制約。
```

## ツールの追加

1. 入力型と出力型を定義し、`json` タグでフィールド名、`jsonschema` タグで説明を指定します。省略可能な引数には `omitempty` を付与します (付与しない引数は必須になります)。
2. `func (d *Deps) xxx(ctx context.Context, req *mcp.CallToolRequest, in XxxInput) (*mcp.CallToolResult, XxxOutput, error)` のシグネチャでハンドラーを実装します。操作失敗時に `error` を返すと `isError: true` の結果に変換されます。
3. `definitions` (または `registerNet`、`registerAdmin` などの下位関数) 内で `add` を呼び出し、グループ (`groupFiles` など) とツール注釈 (`readOnly()`、`additive()`、`destructive()`、`network()`) を指定して登録します。注釈は、既定の読み取り専用 (`--allow-write` なし) と `--confirm destructive` の判定にも使用されます。
4. パス引数を受け取る場合は、入力型に `PathArgs() (read, write []string)` を実装します (`internal/tools/policy.go`)。項目そのものを変える (消す、改名する、置き換える、リンクを作る) パスは、`PathArgs` ではなく `EntryPathArgs() []string` で返します (`CheckWriteEntry` で検査されます)。
5. `internal/server` に結合テストを追加します。ツールの呼び出しと結果の検証には `testutil.Call`、`testutil.CallErr` を使用します。
6. 必要に応じて `internal/tools/help/*.md` の該当トピックと `Instructions` の案内文を更新します。トピックに書く上限の項目名 (`truncated` を含む名前や `_bytes` で終わる名前) は、ツールの入力または出力のスキーマの項目名と一致させます。一致は `internal/tools/help_schema_test.go` の `TestHelpLimitFieldsAreSchemaFields` が確かめます。
7. [ツール リファレンス](tools.md) にツール仕様とツール一覧を、[リファレンス](reference.md#ツールの選択---tools) にツール グループ表を追記します。ツールの一覧の正本は `tools.md` のツール一覧です。
8. 次の文書にもツールの名前を載せているので、確認します。`README.md`、`internal/tools/help/overview.md` の「Tools at a glance」、[運用ガイド](operations.md) (利用者の承認を必須にするツールの一覧)、[利用ガイド](user-guide.md)。
9. `go test ./cmd/backscratcher` を実行します。コードで登録したツールの名前が `tools.md` (日本語版と英語版) のツール一覧と一致すること、ほかの文書で使うツールとオプションの名前がリファレンスにあることを確かめます。

起動オプションを追加した場合は、[リファレンス](reference.md#オプション) (接続先) または [クライアント サブコマンド リファレンス](client.md#書式) (bridge) のオプションの表に行を追加します。同じテストが、コードのフラグの名前と表の名前の一致を、日本語版と英語版で確かめます。ほかの文書には、必要な行だけを載せてリファレンスへリンクします。

```go
add(r, groupFiles, &mcp.Tool{
    Name:        "fs_example",
    Description: "One-line description for agents.",
    Annotations: readOnly(),
}, d.fsExample)
```

ツールの `Description` と引数の説明はエージェント向けに英語で簡潔に記述し、用途・使用場面・併用するツールを示します。  
`Title` には承認画面等で利用者に表示される短い名称を設定します。  
エラー メッセージは原因と対処方法を 1 文で返します (例: `old_string occurs 3 times ... Include more surrounding lines to make it unique, or set replace_all`)。

## テスト

- **`internal/server`**: インメモリ トランスポート (`mcp.NewInMemoryTransports`) でサーバーと MCP クライアントを接続して各ツールを呼び出します。`connectWith` でポリシーと MCP クライアントの設定 (elicitation、進捗通知の受信) を指定できます。
- **`internal/testutil`**: パッケージをまたいで使うテスト用ヘルパー (ツール呼び出しの `Call`、ツール名一覧の `ToolNames` と `ToolSet`、空きポートの `FreePort`、条件待ちの `WaitFor`、`exec_sudo` を使うテスト バイナリ向けの `Main` など) を集約しています。各テストで再実装しないでください。
- **`internal/bridge`、`internal/session`、`internal/cli`**: `internal/bridge` は「エージェント - bridge - 接続先 backscratcher」の 3 者をインメモリ トランスポートで接続し、中継とファイル転送を検証します。`internal/session` はインメモリの接続先に対してセッションをソケットで動かし、確認、進捗の届け先、キャンセルを検証します。`internal/cli` はテスト バイナリ自身を接続先 (`backscratcher --mcp` の代わり) と切り離したセッションとして再起動し、`call`、`tools`、`session` をコマンドとして検証します。macOS の一時ディレクトリはソケットのパスには長すぎるため、これらのテストは `BACKSCRATCHER_SESSION_DIR` に短いディレクトリを指定します。
- **OS 依存テストとオプトイン**: OS ごとに挙動が異なるツールは `runtime.GOOS` でテスト用コマンドを切り替えます。実行環境に存在しない機能 (systemd のないコンテナー環境での `svc_list` など) は、失敗とせずスキップしてログに記録します。次のテストは、環境変数を指定したときだけ動きます。
    - システム ユニットを変えるテスト (`TestSvcControlSystemUnit`): 開発機のユニットを変えないよう、`BACKSCRATCHER_TEST_SYSTEM_UNITS=1` のときだけ動きます (CI の `ubuntu-latest` の `Test` で指定)。
    - Windows のサービスを登録するテスト (`TestSvcControlWindowsServiceTimeout`、`TestSvcControlWindowsServiceEnds`): 管理者の権限が必要なため既定では実行せず、`BACKSCRATCHER_TEST_WINDOWS_SERVICE=1` のときだけ動きます (CI の `windows-latest` の `Test` で指定)。
- **`internal/ownerdir` (Windows)**: `TestEnsureRefusesADirectoryOfAnotherOwner`、`TestEnsureAcceptsAdministratorsAsOwner`、`TestOpenRefusesAFileOfAnotherOwner` は所有者を別の SID に変えるため、Windows の非昇格の実行では SKIP になり、CI の `windows-latest` (管理者で実行) で実行されます。

環境の初期化と `probe.sh` のテストは次のとおりです。

- **`internal/server` の環境初期化テスト**: テスト バイナリの `TestMain` から `sessionenv.Serve` を呼び、実シェルで書き出し役を起動します。
- **起動時の初期化のテスト (`session_env_startup_test.go`)**: `--init-command` を設定したサーバーにインメモリで接続し、待機、状態、失敗と回復を確認します。
- **`internal/sessionenv` と `internal/proc` のテスト**: 差分計算、何もしないセットアップで空の差分になること、セットアップ失敗時に前の状態を保つこと、変更した `PATH` による `argv` 起動を確認します。
- **`probe.sh` の `--args-b64` への置き換え**: `cmd/backscratcher` のテストが、テスト用にビルドした `backscratcher` を環境変数 `BACKSCRATCHER_BRIDGE` で渡して `.agents/skills/backscratcher-connect/tests/probe.test.sh` を実行し、確認します (`sh` がない環境ではスキップ)。

`internal/term` の Windows のテスト (`term_windows_test.go`) は、コンソールでない場合の動作と、ConPTY でのパスワードの入力を確かめます。

- **コンソールでない場合**: コンソールでないハンドル (パイプ、ファイル) で `IsTerminalHandle` が偽を返し `FlushInput` が失敗しないこと、標準エラーがコンソールでない場合に `PromptLine` が問い合わせずに `("", false, nil)` を返すことを確かめます。
- **ConPTY でのパスワードの入力**: ConPTY (`CreatePseudoConsole`) を作り、テスト バイナリ自身を、その疑似コンソールにつないだ子プロセスとして起動します。`TestMain` が環境変数 `BACKSCRATCHER_TERM_TEST_HELPER` を見て子の処理を行います。ConPTY を作れない環境では、理由を出して ConPTY を使う 3 つのテストを飛ばします。確かめる内容は次のとおりです。
    - 子の `PromptPassword` に入力した行が返る。
    - 入力が疑似コンソールの出力に現れない (エコーなし)。
    - 問い合わせの前後でコンソールの入力モードが同じである。
    - Ctrl+C (`\x03`) と、Ctrl+Z と Enter (`\x1a\r`) で `ErrInterrupted` を返す。

Linux 開発機では、Windows 向け実装は `make vet` (`GOOS=windows go vet`) による静的検査まで確認できます。`proc_windows.go` などを変更した場合は Windows 実機または CI で `go test ./...` を実行してください。  
標準入出力経由の動作確認手順は [利用ガイドの動作の確認](user-guide.md#動作の確認) を参照してください。

### 遅い回線でのポート転送の割合の計測

帯域の狭い回線で、ファイル転送と同じ向きに流れるポート転送のデータが、回線のどれだけを使えるかを 2 つの方法で計測します。どちらも結果を `share:` で始まる 1 行で出し、CI では実行しません。

#### プロセス内の計測

```sh
BACKSCRATCHER_TEST_BANDWIDTH=1 go test ./internal/channel -run TestShareOnSlowLink -v -count=1
```

帯域を抑えた回線 (`rateWriter`) の上で、同じ向きに書き続ける 1 本のポート転送のストリーム (`KindForward`) と、次のいずれかの負荷を流します。一つは 4 並列の `KindTransfer` のストリーム (`transfer_push` が使う種類)、もう一つは 1 MiB の MCP メッセージ (4 並列。大きなツールの出力などに相当) です。2 秒の準備の後に計測します。

- `BACKSCRATCHER_TEST_BANDWIDTH_RATE`: 回線速度 (バイト毎秒。既定 `1 MiB/s`)
- `BACKSCRATCHER_TEST_BANDWIDTH_SECONDS`: 計測の秒数 (既定 `20`)
- `BACKSCRATCHER_TEST_BANDWIDTH_BUFFER`: 書き込みと回線の間に挟むバッファーの大きさ (バイト。ssh のパイプやソケットのバッファーの模擬)
- `BACKSCRATCHER_TEST_BANDWIDTH_LIMIT`: 両端の送信中の量の上限 (バイト)

出力の `link` は、計測窓に `bridge` が回線へ書いたバイト数です。`fwdbytes` と、負荷側の `transferbytes` または `mcpbytes` は、同じ窓に同じ場所で書いたフレームのペイロードを、ポート転送、ファイル転送、MCP に分けて数えたバイト数です。`forward` の割合と、負荷側 (`transfer` か `mcp` のどちらか) の割合は、どちらも `link` に対する割合です。2 つの合計が効率 (`efficiency`) です。残りはフレームのヘッダーと制御用のフレームなので、効率は 100% を超えません。数値は [帯域制限計測の結果](#帯域制限計測の結果) のとおりです。

#### 実際の SSH の経路での計測

```sh
scripts/measure-forward-share.sh dist/backscratcher [速さ]
```

`make build` でビルドした `dist/backscratcher` を渡します。`速さ` はバイト毎秒の整数 (`K`、`M`、`KiB`、`MiB` を付与可。既定 `1MiB`) で、`0` にすると速さを抑えない回線になり、転送の秒数 (`seconds`) から速い回線の転送の速さを測れます。

Oracle Linux 10 のコンテナーの sshd (`127.0.0.1` の空きポート) に、両方向を指定の速さに抑える `ProxyCommand` の中継 (`python3`) を通して、`session start --detach` で接続します。64 MiB の `transfer_push` (`parallel` 4) と、コンテナーの中の受信側へ送り続けるローカル転送を同時に動かします。中継が接続元からコンテナーへ通したバイト数 (`link`) と、受信側が受け取ったバイト数 (`fwdbytes`) の比を `forward` として出します。

`link` は SSH の暗号化などの付加分を含み、`fwdbytes` は受信側が受け取った圧縮前のデータの量です。回線に書いたフレームを数える [プロセス内の計測](#プロセス内の計測) とは数え方が違うため、割合を直接比べられません。既定では圧縮が効き、`forward` が 100% を大きく超えるため、割合を見るときは `BACKSCRATCHER_TEST_COMPRESS=off` を指定します。

- `BACKSCRATCHER_TEST_RUNTIME`: コンテナーの実行コマンド (`podman` (既定) または `docker`)
- `BACKSCRATCHER_TEST_IMAGE`: ベース イメージ (既定 `docker.io/library/oraclelinux:10`)
- `BACKSCRATCHER_TEST_SIZE_MIB`: ファイルの大きさ (MiB。既定 `64`)

ssh の設定ファイルと鍵は一時ディレクトリに作り (`ssh -F`)、利用者の `~/.ssh` は使いません。終了時にセッション、コンテナー、一時ディレクトリを片付けます。必要なものは `podman` または `docker`、`ssh`、`ssh-keygen`、`python3` で、イメージの取得にネットワークを使います。

### チャネルの圧縮の計測

```sh
BACKSCRATCHER_TEST_COMPRESSION=1 go test ./internal/channel -run 'TestCompressionOnLinks|TestCompressionThreshold' -v -count=1
```

- `TestCompressionOnLinks`: MCP の JSON のテキスト、`KindTransfer` のストリームのテキストと乱数のデータを、`off` と各レベルで、1 MiB/s に抑えた回線 (`BACKSCRATCHER_TEST_COMPRESSION_RATE` で変更。データは `BACKSCRATCHER_TEST_COMPRESSION_MIB`、既定 `4`) と抑えない回線 (データは `BACKSCRATCHER_TEST_COMPRESSION_FAST_MIB`、既定 `32`) で流し、`compression:` で始まる行に回線のバイト数と時間を出します。
- `TestCompressionThreshold`: 1 フレームの圧縮のサイズごとの縮み方と時間を `threshold:` で始まる行に出します。
- `scripts/measure-forward-share.sh`: 環境変数 `BACKSCRATCHER_TEST_COMPRESS` (`off`・`fastest`・`default`・`better`。`session start` へ `--compress` として渡し、`session status` の `compression` の合計を出す) と `BACKSCRATCHER_TEST_FORWARD_DATA` (`zero` (既定) または `text`。ポート転送で送るデータ) を受け付けます。

結果は [チャネルの圧縮の計測の結果](client.md#計測の結果) に記載しています。

## CI

GitHub Actions (`.github/workflows/ci.yml`) は、`main` ブランチへの push、プル リクエスト、手動の実行 (`workflow_dispatch`) ごとに次のジョブを実行します。

Table: CI のジョブ

| ジョブ | 内容 |
|---|---|
| `test (ubuntu-latest)` | スキルのスクリプトの実行権限の検査、文字コードの検査、`go vet` (Linux、Windows、macOS 向け)、`go test`、データ競合の検査 (`go test -race`)、カバレッジの計測 (`make cover`。表をジョブの要約 (`$GITHUB_STEP_SUMMARY`) に出す)、`govulncheck` (`make check-vulncheck`) |
| `test (ubuntu-24.04-arm)` | `go vet`、`go test` (arm64 の Linux) |
| `test (windows-latest)` | `go vet`、`go test` (ConPTY、サービス、イベント ログ、レジストリ、`internal/term` のコンソールでのパスワードの入力を含む Windows Server 2025 実機テスト) |
| `test (macos-latest)` | `go vet`、`go test` (`macos-26-arm64`、arm64 での接続元の `bridge` の動作の検証) |
| `test (macos-26-intel)` | `go vet`、`go test` (amd64 の macOS での接続元の `bridge` の動作の検証) |
| `sudo` (`ubuntu-latest`、`ubuntu-24.04`) | パスワードが必要な `sudo` のテスト (認証、タイムアウトとキャンセルでの終了、`left_running`、`pty` のジョブから起動した `sudo`、接続の終了時のコマンドの扱い)。`use_pty` を無効と有効にした 2 回を実行する。`ubuntu-latest` は sudo-rs、`ubuntu-24.04` は従来の sudo |
| `skills` (`ubuntu-latest`、`ubuntu-24.04-arm`) | スキルと Go のコードの静的な検査、スキルの Node.js のテスト、コンテナーを使うスキルのテスト ([skills ジョブの検査](#skills-ジョブの検査)) |
| `skills-windows` | 版を固定した PSScriptAnalyzer によるスキルの `.ps1` の検査、版の範囲の表のテスト (`download.ps1` の `Test-EngineRange`。Windows PowerShell 5.1 と PowerShell 7)、設定ファイルの作成と ACL のテスト (`config-acl.test.ps1`)、`NO_PROXY` の設定のテスト (`no-proxy.test.ps1`) |
| `ssh-windows` | Windows の OpenSSH のサーバーへの SSH 経由の配置とセッションのテスト ([ssh-windows ジョブの手順](#ssh-windows-ジョブの手順)) |
| `dns-lib (amd64)`、`dns-lib (arm64)` | AlmaLinux 8 (glibc 2.28) のコンテナーで `make dns-lib` を実行し、そのコンテナーとランナー (新しい glibc) の両方で動作をテストする (`.github/workflows/dns-lib.yml`) |
| `build` | `test`、`sudo`、`skills`、`skills-windows`、`ssh-windows`、`dns-lib` の成功の後に、`dns-lib` の生成物を `dist/` に置いて `make release` を実行し、`dist/release/` をアーティファクトとして 14 日間保持する |

各ジョブの補足は次のとおりです。

- **Ubuntu の検査と `Makefile`**: `make check` と共通の検査の定義は `Makefile` にあり、CI は `make check-modes` などのターゲットを呼び出します。例外は、実行するランナーの OS 向けの `go vet` と `go test` で、CI はターゲットを使わずに直接実行します。開発環境では `make check` で共通の検査を実行できます ([make check の検査](#make-check-の検査))。`govulncheck` は、`go.mod` の `tool` の指定の版を使います ([固定している版](#固定している版))。
- **`sudo` ジョブの確認手順**: パスワードが必要な `sudo` のテストは `ubuntu-latest` (sudo-rs) と `ubuntu-24.04` (従来の sudo) で実行します。
    - ユーザー `bstest` の sudoers (`timestamp_timeout=0`) に、1 回目は `Defaults:bstest !use_pty`、2 回目は置き換えて `Defaults:bstest use_pty` を置きます。
    - 各回の前に設定が効いていることを動作で確かめ、結果の 1 行 (`timestamp_timeout=0: applied`、`use_pty=off` など) をログに出します。`timestamp_timeout=0` は、`sudo -A true` 直後の `sudo -n true` が失敗することで確かめます。`use_pty` は、`script` で作った疑似端末で `sudo` の外と中の `tty` 名が同じなら無効、違えば有効と判定します。期待と違う場合はジョブを失敗させます。
    - sudo-rs (`ubuntu-latest`) が `!use_pty` を受け付けない場合、または受け付けても無効にならない場合は、1 回目を省き理由をログに出します。
    - 接続の終了時のテストは、観測した動作を 1 行でログに出し、SKIP の場合はジョブを失敗させます。行の先頭は、`TestSudoConnectionEnd` が `connection-end:`、`TestSudoLeftoverAtConnectionEnd` が `leftover-at-connection-end:` です。
- **各 OS のランナー**: `ubuntu-24.04-arm` は arm64 の Linux で `go vet`、`go test`、シェルの補完の確認だけを実行します。`macos-latest` (`macos-26-arm64`、arm64) と `macos-26-intel` (amd64 の macOS) は接続元の `bridge` の `go vet` と `go test`、シェルの補完の確認だけを実行します。環境変数を指定したときだけ動くテストと、それを指定するランナーは、[テスト](#テスト) を参照してください。
- **シェルの補完の確認**: `scripts/check-completion.sh` が補完スクリプトを実際のシェルに読み込んで候補を確かめます。
    - Linux の 2 つのランナーは、確認の前に `sudo apt-get install -y zsh fish` で zsh と fish を入れて、bash・zsh・fish を確認します。
    - macOS の 2 つのランナーは、既定の bash (3.2) と zsh を確認します。
    - `windows-latest` では Git Bash (`shell: bash`、`backscratcher.exe`) を確認し、PowerShell 7 と Windows PowerShell 5.1 は `scripts/check-completion.ps1` で確認します。
    - 対象シェルは `BACKSCRATCHER_COMPLETION_REQUIRE` (カンマ区切り。Linux: `bash,zsh,fish`、macOS: `bash,zsh`、Windows: `bash`) で指定し、欠けていれば `skip` ではなく失敗にします。開発環境で未設定のまま実行した場合は、zsh と fish がなければ `skip` とします。

スキルの `.sh` (`.agents/skills` 配下) は、直接実行するか `sh` を付けて実行するかによらず、すべて実行権限付き (Git のモード 100755) で登録します。新しいスクリプトは `git update-index --chmod=+x` で登録してください。CI は 100755 でない `.sh` があると失敗します。

`shellcheck` (既定の重大度、`-x` で読み込むライブラリも検査)、PSScriptAnalyzer (既定の規則)、ruff (既定の規則。利用者の設定ファイルは読まない) の指摘は、スクリプトの動作を変えない別の書き方で直します。別の書き方がない場合に限り、その行または関数に、理由を書いたコメントを添えて無効化の指示 (`# shellcheck disable=SCxxxx`、PSScriptAnalyzer は `SuppressMessageAttribute` と `Justification`、ruff は `# noqa: XXXnnn`) を付けます。規則を設定ファイルで全体から除外しません。読み込むライブラリには `# shellcheck source=` で場所を示します。

テキスト ファイルの改行は、`.gitattributes` で LF に正規化します (`.cmd` と `.bat` は CRLF)。CI の文字コードの検査は、Git の追跡するテキスト ファイルに CR (`.cmd` と `.bat` を除く) か UTF-8 の BOM があるか、スキルのスクリプト (`.agents/skills` 配下の `.sh`、`.ps1`、`.mjs`、`.py`、`.env`) に ASCII 以外の文字があると失敗します。

テスト実行時は `-v` の出力から、結果行と字下げされた `ファイル名.go:行:` の行のみを抽出して表示します。後者には失敗・スキップの理由やテスト ログが含まれます (`testing.go` が出力する後片付け失敗の行なども保持します)。

### skills ジョブの検査

静的な検査と、コンテナーを使わないテストは、`ubuntu-latest` だけで実行します。コンテナーのテストは、各ランナーのアーキテクチャーのイメージで動かし、ログにアーキテクチャーを出します。

Table: skills ジョブの検査

| 検査 | 内容 | ランナー |
|---|---|---|
| Go のコードの書式 | `gofmt -l` の検査 | `ubuntu-latest` だけ |
| Node.js のテスト | スキルの Node.js のテスト (`node --test`) | `ubuntu-latest` だけ |
| シェルの静的な検査 | `shellcheck` | `ubuntu-latest` だけ |
| Python のスクリプトの検査 | `make check-python`。版を固定した ruff を仮想環境に入れる | `ubuntu-latest` だけ |
| 版の範囲の表のテスト | `resolve_extensions.py` の `satisfies` | `ubuntu-latest` だけ |
| スキルのシェルのテスト | Oracle Linux 8、9、10 のコンテナーでの、VS Code Remote - SSH 接続スキル、code-server スキル、connect スキルのテスト | 両方 |
| Docker Engine での接続 | `docker cp` と、`docker exec -i` 経由の `exec_run` と `fs_read` (`docker-engine.test.sh`) | 両方 |
| Alpine (musl) の接続先 | remote-dns (`remote-dns-musl.test.sh`) | 両方 |
| kubectl での接続 | kind のクラスターの Pod への `kubectl cp` と、`kubectl exec -i` 経由の `sys_get_info`、`exec_run`、`fs_read` (`kubectl.test.sh`) | `ubuntu-latest` だけ |
| SSH 経由の配置とオプション値 | sshd を動かす Oracle Linux 10 と Debian 13 のコンテナーでの確認 (`ssh-e2e.test.sh`)。直接接続は bash、zsh、dash。入れ子は、中継 1 段の bash → zsh、dash → dash と、中継 2 段の bash → zsh → zsh、dash → dash → dash | 両方 |
| SSH 経由のセッション | Oracle Linux 10 の bash への直接接続での確認 (`ssh-e2e.test.sh`)。`--reconnect` での再接続を含む | 両方 |

### ssh-windows ジョブの手順

`ssh-windows` ジョブは、`windows-latest` のランナー自身の OpenSSH のサーバーを接続先にして、次の順に実行します。

1. OpenSSH のサーバーを有効にして起動し、版をログに出します。入っていない場合は `Add-WindowsCapability` で入れます。
2. テスト用の鍵を登録します。管理者のユーザーの場合は、`administrators_authorized_keys` に登録し、その ACL を設定します。
3. Git for Windows の bash から `127.0.0.1` への SSH 経由の配置とセッションを、sshd の既定のシェル (未設定 (cmd)、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash) ごとに確かめます。同じ sshd を 2 回通る入れ子の経路で、そのシェルが中継の場合の `probe.sh` も確かめます (`ssh-windows.test.sh`)。
4. 空白を含む名前の Windows のローカル ユーザーを作り、そのユーザーへの SSH 接続で配置を確かめます (`ssh-windows-space.test.sh`)。ユーザーや短い名前を用意できない場合は、警告を出して飛ばします。管理者でないこのユーザーの接続で、`net_list_listeners` と `net_list_connections` がプロセス名を返すことも確かめます。

### 文書のリンクの検査

`go test` は、`internal/doclinks` のテストで、文書のリンクを検査します。CI の `test` ジョブ (`ubuntu-latest`、`ubuntu-24.04-arm`、`windows-latest`、`macos-latest`、`macos-26-intel`) で動きます。

- 対象: `README.md`、`AGENTS.md`、`docs/` の下の `.md` (`docs/prompts/` を含む)、各スキルの `SKILL.md`。ファイル システムから集めるため、Git の管理外の `.md` も対象になります。
- 確かめるもの: 相対リンクの先のファイルとディレクトリ (大文字小文字まで一致すること) と、`.md` への `#` 付きのリンクと同じ文書の `#` のリンクの見出しのアンカー。外部 URL (`https:` などのスキームで始まるもの) は確かめません。
- 正本の文書 (`docs/ja/`、`docs/en/`、`README.md`、`docs/README.md`、`.agents/skills/*/SKILL.md`) から `docs/prompts/` への相対リンクは失敗します。ディレクトリ自体へのリンクを含み、リンク先のファイルやディレクトリがあるかどうかは見ません。この規則の対象は、ここに挙げた正本の文書だけです。
- 読み飛ばすもの: フェンスのコード ブロック、コード スパン、HTML のコメント、`SKILL.md` の前付け。参照形式のリンクの定義、HTML の `<a href=...>`、見出しの中のリンクとタグは、検査から漏れないよう失敗にします。
- アンカーの規則: GitHub と同じく、英字を小文字にし、文字、数字、`-`、`_`、空白以外 (ASCII の記号、日本語の句読点と括弧、全角の空白など) を取り除き、空白を 1 つずつ `-` に変えます。同じアンカーの 2 つ目からは `-1`、`-2` を付けます。例: `ツールの選択 (--tools)` は `ツールの選択---tools`。

失敗は `パス:行: [文言](リンク先): 理由` の形で出ます。リンクを正しい先に直してください。正本の文書から `docs/prompts/` へのリンクは、パスをインライン コードにするか、`docs/prompts/` 以外へのリンクに変えます。`docs/prompts/past/` の記録は、`AGENTS.md` の例外の手順で直します。記録を `docs/prompts/current/` から `docs/prompts/past/` へ移すと、ほかの記録からのリンクが切れるため、移す PR で付け替えます。

同じテストは、正本の文書のコード ブロックのフェンスも検査します。フェンスの後に書けるのは、言語名 1 つだけです (何も書かなくてもかまいません)。言語名は英数字で始まり、英数字と `+`、`#`、`_`、`.`、`-` だけでできた語とします。ブロック引用の中のフェンスは検査しません。

失敗は `パス:行: code fence with more than a language name: <書かれた文字列>` の形で出ます。フェンスを言語名だけにし、キャプションはコード ブロックの後の `CodeBlock:` の行に移してください。

## リリース

GitHub で Release を公開したとき、および既存のタグを別のコミットへ移したとき、`.github/workflows/release.yml` が対象タグ (例: `v20261202.0.0`) をバージョンとしてビルドし、次のファイルを Release に添付します。Release のノートを編集しても再ビルドはしないため、公開済みのアーカイブは置き換わりません。タグを移した場合は、同名のファイルを上書きし、以前の名前のアーカイブは削除します。

Table: Release に添付するファイル

| ファイル | 内容 |
|---|---|
| `backscratcher-mcp-<version>-bin.zip`、`backscratcher-mcp-<version>-bin.tar.gz` | GitHub 標準のソース アーカイブと同じディレクトリ構成にビルド済みバイナリを同梱したもの |
| `SHA256SUMS` | 上の 2 つのアーカイブの SHA-256 (`sha256sum -c` の形式) |

`<version>` はタグ名です。先頭の `v` も残します (タグ `v20261202.0.0` なら `backscratcher-mcp-v20261202.0.0-bin.zip`)。タグは `vYYYYMMDD.N.N` の形式です。  
アーカイブは最上位の `backscratcher-mcp-<version>/` 配下に `git archive` の内容と次のファイルを含みます。

Table: アーカイブに加えるもの

| パス | 内容 |
|---|---|
| `dist/` | 6 種類の実行ファイル (`make dist` の生成物) と、名前解決アダプター `libbackscratcher_dns-linux-{amd64,arm64}.so` |
| `.agents/skills/backscratcher-connect/bin/` | 同一の実行ファイル・アダプター一式と `VERSION` (展開後すぐにスキルを使用可能) |

アダプターは、リリースのワークフローでも CI と同じ `dns-lib.yml` で、各アーキテクチャーのランナーを使ってビルド・テストします。

ワークフローは 3 つのジョブに分かれています。`dns-lib` ジョブはアダプターを作ります。`build` ジョブは `contents: read` だけの権限でテストとビルドを行い、`SHA256SUMS` を作ります。`upload` ジョブは、`contents: write`、`id-token: write`、`attestations: write` の権限で、`build` ジョブの成果物を受け取り、`actions/attest-build-provenance` でアーカイブの来歴の証明を作り、Release に添付します。`upload` ジョブはリポジトリのコードを取得も実行もしません。ワークフローのアクションは、コミットの SHA で固定し、行末に版をコメントで書きます。

### ダウンロードしたアーカイブの検証

Release のアセットをダウンロードしたディレクトリで、次のコマンドを実行します。

```sh
sha256sum -c SHA256SUMS --ignore-missing
gh attestation verify backscratcher-mcp-<version>-bin.tar.gz --repo Hondarer/backscratcher-mcp
```

`sha256sum -c` はアーカイブが `SHA256SUMS` と一致することを、`gh attestation verify` はアーカイブがこのリポジトリのリリースのワークフローで作られたことを確かめます (GitHub CLI が必要です。`.zip` も同じ形で検証できます)。

開発環境で同一のアーカイブを生成する場合は `make release VERSION=v20261202.0.0` を実行します (`dist/release/` に出力されます)。事前に両アーキテクチャーのアダプターを `dist/` に置く必要があります。開発機のアーキテクチャー分は `make dns-lib` で生成できます。もう一方は CI のアーティファクト (`dns-lib-<arch>`) から取得してください。

版ごとの変更履歴は GitHub Release のリリース ノートに記載します。起動オプション、環境変数、出力形式、手順などに互換性のない変更を含む場合は、利用者が最初に見落とさないよう、リリース ノートの先頭に明記します。

## 依存

ビルドに使う Go の版は、`go.mod` の `toolchain` の行です。CI (`ci.yml`、`dns-lib.yml`) とリリース (`release.yml`) の `actions/setup-go` は `go-version-file: go.mod` を使い、`toolchain` の行があるときはその版を、ないときは `go` の行を使います。`go` の行は、このモジュールが必要とする言語の最低の版です。`toolchain` の行は、Go 1.27 の最新のパッチに合わせ、新しいパッチが公開されたらこの行だけを更新します。

`.github/dependabot.yml` は、Go のモジュール (`gomod`) と GitHub Actions (`github-actions`) を毎週確認し、更新のプル リクエストを作ります。このプル リクエストは自動ではマージされません。差分を確認し、モジュールの更新は `go mod tidy` のあと `make` で確かめてからマージしてください。`go` の行や `toolchain` の行が差分に含まれるときは、その版で CI が通ることを確かめてからマージしてください。Go のパッチ リリースだけを `toolchain` の行へ反映する更新は、この行を変えるプル リクエストで行ってください。

`make check-vulncheck` (`go tool govulncheck ./...`) は、プログラムが実際に呼ぶ関数に既知の脆弱性があると失敗します。失敗したときは、次で直します。

- モジュールの脆弱性は、報告された修正版以上へそのモジュールを更新します (`go get`、`go mod tidy`、`make`)。
- 標準ライブラリやツールチェーンの脆弱性は、修正を含むパッチへ `toolchain` の行を上げます。
- 修正版がまだない場合は、検査を無効にせず、修正版が出てから更新します。それまでの間、CI は失敗します。

Table: 直接の依存

| モジュール | 用途 |
|---|---|
| `github.com/modelcontextprotocol/go-sdk` | MCP 公式 Go SDK (stdio 通信、JSON-RPC、スキーマ生成・検証) |
| `golang.org/x/text` | 文字コード変換 (Pure Go 実装のため静的リンクを維持) |
| `golang.org/x/net` | DNS メッセージの解析と生成 (`dns/dnsmessage`。remote-dns のループバック DNS サーバー) |
| `golang.org/x/sys` | Windows API 呼び出し (ConPTY、サービス コントロール マネージャー、レジストリ、ディスク情報) |
| `github.com/creack/pty` | Linux・macOS の疑似端末制御 |
| `charm.land/cvt` | 仮想端末エミュレーター (`job_read` の `screen` 取得用、Pure Go、Apache License 2.0) |
| `github.com/itchyny/gojq` | `data_query` の jq の式の評価 (Pure Go、MIT) |
| `go.yaml.in/yaml/v3` | `data_query` の YAML の読み取り (Pure Go、MIT と Apache-2.0) |
| `modernc.org/sqlite` | `sqlite_query` の SQLite の読み取り (Pure Go で `CGO_ENABLED=0` のまま、BSD-3-Clause) |
| `github.com/google/jsonschema-go` | ツールの入力スキーマの生成と、`call` での引数の検査 (MIT) |
| `github.com/klauspost/compress` | Zstandard の圧縮と展開 (チャネルの圧縮、圧縮ファイルの読み取り。Pure Go、BSD-3-Clause など) |
| `github.com/ulikunitz/xz` | xz の展開 (圧縮ファイルの読み取り。Pure Go、BSD-3-Clause) |

依存モジュールを更新した際は、`go mod tidy` の実行後に `make` で検証してください。

### 固定している版

CI と `make check` が使う検査のツールは、版を固定します。

Table: 固定している版

| ツール | 版を書く場所 | 更新の手順 |
|---|---|---|
| govulncheck | `go.mod` の `tool golang.org/x/vuln/cmd/govulncheck` と、`golang.org/x/vuln` の `require` | Dependabot の `gomod` の更新に含まれる。手で上げるときは `go get -tool golang.org/x/vuln/cmd/govulncheck@vX.Y.Z`、`go mod tidy`、`make check` |
| ruff | `.github/workflows/ci.yml` の `skills` ジョブの `Python checks` の手順 (`pip install ruff==X.Y.Z`) | 手で版を書き換え、開発環境で同じ版の `ruff` で `make check-python` を通してから、CI を通す |
| PSScriptAnalyzer | `.github/workflows/ci.yml` の `skills-windows` ジョブの `PSScriptAnalyzer` の手順 (`Install-Module -RequiredVersion X.Y.Z`) | 手で版を書き換え、CI を通す |

`go.mod` の `tool` の指定は、`go tool` と `go mod` だけが使い、`cmd/backscratcher` の依存のパッケージ (`go list -deps ./cmd/backscratcher`) には含まれないため、配布するバイナリには入りません。`golang.org/x/vuln` とその依存のうちバイナリに入らないもの (`golang.org/x/tools`、`golang.org/x/mod`、`golang.org/x/telemetry`) のライセンスは BSD-3-Clause です。ただし、`go.mod` の版は 1 つにまとまるため、`golang.org/x/vuln` の更新が、バイナリに入る `golang.org/x/net`、`golang.org/x/sys`、`golang.org/x/text` の版を上げることがあります。

## 動作する OS

対応 OS は、リリースのビルドに使う Go ツールチェーン (`go.mod` の `toolchain`) の [最小要件](https://go.dev/wiki/MinimumRequirements) に従います。

Table: 動作する OS

| OS | 要件 | CPU |
|---|---|---|
| Windows | Windows 10 / Windows Server 2016 以降 (`pty` ジョブは Windows 10 1809 / Windows Server 2019 以降) | `amd64` / `arm64` |
| Linux | カーネル 3.2 以降 | `amd64` / `arm64` |
| macOS | macOS 13 以降 (接続元で `bridge` として使用する場合) | `amd64` / `arm64` |

上記より古い OS と WSL 1 はサポート対象外です。WSL では WSL 2 を使用してください。

Windows 環境ではウイルス対策ソフトが Go 製バイナリを誤検知する場合があるため、配布時はコード署名の付与を検討してください。

## 多重化チャネルとプロキシ・転送・名前解決の構成

利用者向けの仕様は [クライアント経由 HTTP プロキシ](client-proxy.md)、[SSH stdio 経由のポート転送](port-forward.md)、および [接続元を使う名前解決 (remote-dns)](remote-dns.md) を参照してください。

矢印は主な依存方向を示します。`bridge` と接続先の `tools` は互いを参照せず、チャネル上の共通部品を使用します。

```mermaid
flowchart TB
    Bridge["internal/bridge"] --> Proxy["internal/clientproxy"]
    Bridge --> Forward["internal/forward"]
    Bridge --> DNS["internal/remotedns"]
    Server["internal/server"] --> Tools["internal/tools"]
    Server --> Proxy
    Server --> Forward
    Server --> DNS
    Tools --> Proxy
    Tools --> Forward
    Tools --> DNS
    Tools --> Jobs["internal/jobs"]
    Tools --> Proc["internal/proc"]
    Jobs --> Proc
    Proxy --> Channel["internal/channel"]
    Forward --> Channel
    DNS --> Channel
```

Figure: 多重化チャネルと関連パッケージの依存関係

### パッケージの役割

- **`internal/channel/`**: `bridge` と接続先の生バイト ストリーム (`channel.StreamTransport`、`*mcp.IOTransport`、`*mcp.StdioTransport`) 上でプロトコル v3 を多重化し、上位へ `mcp.Connection` として MCP メッセージを提供します。圧縮や共有部品もここに配置します。
- **`internal/clientproxy/`**: `internal/channel/` の上に、接続先中継プロキシ、`bridge` からの接続、診断・ルール更新機能 (`proxy_status`、`proxy_rules_update`) を実装します。
- **`internal/forward/`**: `internal/channel/` の上に、ローカル転送、リモート転送、SOCKS5、転送管理ツール (`forward_*`) を実装します。
- **`internal/routeproxy/`**: `backscratcher connect` を実装します。SSH 経路プロキシへ `CONNECT` を送信し (ユーザー名がある場合は最初の要求から Basic 認証を付与)、標準入出力との間でバイト列をそのまま中継します。パスワード ファイルは本人だけがアクセスできる通常のファイルであることを `ownerdir.OpenPrivate` で検査します。Windows では、本人のほかに `Administrators`、`SYSTEM`、`CREATOR OWNER` のアクセスも認めます。パスワードの問い合わせには `internal/term/` を使います。`internal/channel/` は使用しません。
- **`internal/sshpass/`**: SSH のパスワードの保存と、`ssh` からの問い合わせへの応答を実装します。
    - `backscratcher ssh-pass`: 保存先を管理します。Windows は DPAPI と本人だけの DACL を使います。
    - `backscratcher ssh`・`backscratcher scp` と、`ssh`・`scp` の名前で置いたラッパー: `ssh -V` で版を判定し、`SSH_ASKPASS` を設定して `PATH` 上の自身以外を実行します。Linux・macOS は exec、Windows は Job Object 内の子プロセスで実行します。
    - `Serve`: `ssh` から呼ばれたときの応答です。`SSH_ASKPASS` が `ssh` の名前のリンクを指す場合があるため、`main` では `ssh`・`scp` の名前の判定より前に判定します。答えるのは `ssh` 形式の問い合わせ (`USER@HOST's password:`、8.5 以降の `(USER@HOST) Password:`) だけです。同じ `ssh` のプロセスから 2 回目の問い合わせが来た場合は、保存したパスワードが拒否されたとみなします。プロセスは PID と起動時刻で識別します。Windows では Git for Windows の fork 模擬を考慮し、連続する `ssh.exe` の最上位を使用します。
    - `Env`: `bridge` が `ssh` の起動前に環境を組み立てるときに使います。
- **`internal/remotedns/`**: `internal/channel/` の上に、接続先側の UNIX ドメイン ソケット待ち受け、名前解決アダプター (`preload.c`) の配置、ループバックの DNS サーバー (`stub.go`、`--remote-dns-listen` で使用)、Windows と Linux の名前解決設定の変更と復元 (`osconfig_windows.go`、`osconfig_linux.go`、`--remote-dns-configure`)、`bridge` 側の名前解決を実装します。

### プロトコル v3 (internal/channel/)

#### フレーム形式とハンドシェイク

先頭に 8 バイトのプリアンブル (`\x00BSCH\x03\x00\x00`) を置き、全フレームを 16 バイト固定のビッグ エンディアン ヘッダー (`Type`・`Flags`・`Reserved`・`StreamID`・`Length`) とペイロードで運びます。高頻度フレームは Base64 を使わない生バイナリ、低頻度制御フレームのみ JSON ペイロードのハイブリッド形式です。

- **高頻度 (生バイナリ)**: `DATA` (最大 32 KiB)、`MCP`、`MCP_PART` (64 KiB 超を 32 KiB ずつ分割)、`WINDOW` (4B)、`ACK` (8B)、`PING` / `PONG` (8B ノンス)。
- **低頻度制御 (JSON)**: `HELLO`、`OPEN`、`OPEN_RESULT`、`CLOSE`、`LISTEN`、`LISTEN_RESULT`、`UNLISTEN`、`REPORT`。
- **ペイロードなし**: `READY`、`HALF_CLOSE` (ストリームの片方向の送信の終わり)。

接続先は先頭 1 バイトを先読みし、`0x00` なら v3 チャネルへ入ります。それ以外ならプレーン MCP として 1 メッセージ目を確認します。旧版 (v2、v1) の通知 (`backscratcher/channel/*`、`backscratcher/proxy/*`) は、両端の更新を促すエラーで拒否します。通常の MCP メッセージは、接続先に `--permit-proxy` か `--remote-dns` を指定した場合を除き、そのまま処理します (ポート転送の許可オプションだけなら処理します)。

接続開始時は `HELLO` で機能 (`file_transfer`・`http_proxy`・`forward_local`・`forward_remote`・`remote_dns`) を交換し、常設リモート転送の `LISTEN` を終えてから `READY` で MCP 初期化へ進みます。

#### ストリームと同時接続上限

データ ストリームは両端どちらからでも開始でき (`bridge` 起点は奇数、接続先起点は偶数)、両端で次の上限を強制します。

- 全体上限: `MaxStreams = 64`
- `KindDNS` 専用予約: `ReservedDNSStreams = 8` (非 DNS 合計上限 `MaxNonDNSStreams = 56`。`KindDNS` は空き共有枠も含め最大 64)
- `KindTransfer` 上限: `MaxTransferStreams = 16`

接続先から開けるストリームはネゴシエーション済みの機能に限定されます。ポート転送 (`forward`) は `bridge` が `listen` で登録したリモート転送への着信のみ、プロキシ (`http`、`connect`) は `bridge` 側の [宛先の規則](client-proxy.md#宛先許可拒否規則) (`--proxy-allow-host`、`--proxy-deny-host` など) で許可された宛先のみ、名前解決 (`dns`) は `bridge` 側リゾルバーによる名前解決のみを受け付けます。

#### スケジューリング・流量制御・キープ アライブ

送信は 1 つの書き込み側が `bufio.Writer` 経由でフレーム単位にフラッシュし、次の優先順で処理します。

1. `ACK`・`PING`・`PONG` (送信中の量の上限に達していても送り、計上の対象外)
2. 制御フレーム (`CLOSE`・`OPEN_RESULT`・`LISTEN_RESULT`・`UNLISTEN`・`REPORT`)
3. MCP クラスとデータ クラス (`WINDOW` → `DATA`)

MCP とデータの両方がある場合は送ったバイト数の少ない列を優先し、`channel.Meter` または正確なワイヤ長 (`16 + len(payload)`) で計上します。送るものがないクラスが保持できる差の上限は 1 MiB (`fairLag`) です。MCP だけに送るものがある場合でも、データを送った直後で、送ったバイト数がデータのほうが少なければ、次のデータ フレームを 1 ミリ秒 (`dataGrace`) まで待ちます。

送信中の量も正確なワイヤ長で数え、上限 `inFlightLimit` (1 MiB) で制御します。ストリームごとのフロー制御窓は 512 KiB です。

書き込み停滞監視 (30 秒) に加え、`bridge` 側では既定で無通信時の `PING` / `PONG` キープ アライブ (`--keepalive` 既定 30 秒、`--keepalive-timeout` 既定 30 秒。接続先は常に `PONG` を即返答) が動作します。

#### 帯域制限計測の結果

[プロセス内の計測](#プロセス内の計測) (`TestShareOnSlowLink`) の結果です。環境: WSL2 の Oracle Linux 8.10 (Linux 6.18、amd64)、Intel Xeon Gold 6254、Go 1.27.5。1 MiB/s、20 秒の計測を 3 回行い、結果に幅がある値は範囲で示します。

Table: 帯域制限計測の結果 (1 MiB/s、20 秒、3 回)

| 負荷 | `forward` の割合 | 負荷側の割合 | 効率 | `link` (バイト) | `forward` (バイト) | 負荷側 (バイト) |
| --- | --- | --- | --- | --- | --- | --- |
| ファイル転送 (`KindTransfer` 4 並列) | 19.9% | 80.0〜80.1% | 100.0% | 20,227,728〜20,260,512 | 4,030,464 | 16,187,392〜16,220,160 |
| MCP (1 MiB のメッセージ 4 並列) | 49.9〜50.0% | 50.0〜50.1% | 100.0% | 20,228,378〜20,261,162 | 10,092,544〜10,125,312 | 10,125,802 |

割合は `link` に対するペイロードの割合で、`forward` と負荷側の合計が効率です。

### チャネルの圧縮と量の数え方

利用者向けの仕様は [チャネルの圧縮](client.md#チャネルの圧縮---compress) を参照してください。実装は `internal/channel/compress.go` にあります。

- **交渉 (`HELLO` の `compression` 項目)**: `bridge` は `{"methods": ["zstd"], "level": "default"}` (`--compress off` では省略)、接続先は `{"method": "zstd"}` または `{"refused": "--no-compress" | "no common method"}` で答えます (`bridge` が要求しなかった場合は省略)。旧版の受信側が知らない機能名を拒否する一方、知らない項目は無視するため、機能名ではなく項目で交渉します。`compression` がなければ圧縮せず (回線のバイト列は不変)、接続先は知らないレベルを `default` として扱います。
- **フレームと圧縮方式**: ヘッダーの `Flags` のビット `flagCompressed` (`0x02`) は `MCP`・`MCP_PART` (`flagMore` と組み合わせ可)・`DATA` だけに付き、未交渉の接続やほかの種類のフレームに付いた場合はプロトコル違反として切断します。ペイロードはフレームごとに独立した zstd フレームで、接続ごとに 1 つの圧縮器と展開器で `EncodeAll` と `DecodeAll` を使います。フレームの間で文脈を共有しないのは、圧縮後の大きさから中身を推し量れる範囲を 1 フレームに限り、公平な分配に使うバイト数を回線上の値に揃えるためです。
- **しきい値・分割・展開上限**: 256 バイト未満と、圧縮して小さくならないペイロードはそのまま送ります。`MCP` の分割 (64 KiB 超を 32 KiB ずつの `MCP_PART`) は圧縮の前に行います。展開時は zstd ヘッダーの内容の大きさを先に調べ、上限 (`DATA`・`MCP_PART` は 32 KiB、`MCP` は 64 MiB) を超えるものを展開せずに拒否します。展開器のメモリと窓にも 64 MiB の上限を設定します。
- **量の数え方**: 送信中の量の上限 (`inFlightLimit`)・`ACK`・公平な分配 (`Meter`)・書き込み停滞の監視は、回線と途中バッファーの占有を抑える目的のため、圧縮後の回線のバイト数で数えます。ストリームごとの流量制御の窓 (512 KiB) と `WINDOW` は、受信側バッファーの実際のメモリ使用量を守るため、展開後のバイト数で数えます。

### チャネル上の共有部品

`internal/channel/` は、上位の機能が共通に使う部品も提供します。着信ストリームへの応答 (発信、失敗時の拒否、受け付け) は `Incoming.Answer`、双方向の中継 (半クローズの伝達、アイドル タイムアウト、残存時間) は `Relay`、失敗コードから結果 (`allowed`、`denied`、`failed`) と固定の理由文字列への対応は `Describe` が担います。状態ツールの出力は `EventHead`、`Outcome`、`Recent` を埋め込んで構成し、`Snapshot` で履歴とセッション状態から生成します。理由は固定文字列とし、認証情報を含みうるネットワーク エラーの文字列は記録しません。

## プロセスの起動と終了

### シェル

`command` 引数は `shell` で選択されたシェルへ次の形式で渡されます。

Table: シェルの起動の形

| shell | 対応 OS | 起動形式 |
|---|---|---|
| `sh` | Linux (既定) | `sh -c '<command>'` |
| `bash` | Linux | `bash -c '<command>'` |
| `cmd` | Windows | `"%ComSpec%" /d /s /c "<command>"` |
| `powershell` | Windows (既定) | `powershell.exe -NoProfile -NonInteractive -ExecutionPolicy Bypass -OutputFormat Text -Command "$input \| . ([ScriptBlock]::Create(...<base64>...))"` |
| `pwsh` | Windows、Linux | `pwsh -NoProfile -NonInteractive -ExecutionPolicy Bypass -OutputFormat Text -Command "$input \| . ([ScriptBlock]::Create(...<base64>...))"` |

Windows の既定シェルを PowerShell にしているのは、コマンド ラインを UTF-16LE の base64 で渡すことで `cmd` や SSH の引用符解釈の影響を排除し、出力を UTF-8 に統一できるためです。  
`-Command` には base64 スクリプトを復元して実行する短いローダーのみを渡し、標準入力を `$input` として現在のスコープで実行します。Windows PowerShell 5.1 は `-EncodedCommand` 指定時にエラー・警告・進行状況を CLIXML (XML) で標準エラーへ出力するため、`-EncodedCommand` は使用しません。

スクリプトの前には次の処理が付加されます。

Table: PowerShell のスクリプトの前に付加する処理

| 処理 | 目的 |
|---|---|
| `$ProgressPreference = 'SilentlyContinue'` | 進行状況 (初回のモジュール読み込み、`Invoke-WebRequest` など) を出力しない |
| `if ($PSStyle) { $PSStyle.OutputRendering = 'PlainText' }` | PowerShell 7 の色制御シーケンスを出力しない (5.1 では無処理) |
| `[Console]::OutputEncoding = [System.Text.Encoding]::UTF8` | PowerShell の出力を UTF-8 に統一する |

エラーは標準エラーへ、`Write-Warning` の警告は標準出力へ、いずれもプレーン テキストで出力されます (`-Command` の動作)。  
PowerShell 実行時は末尾に終了コード決定処理が付加され、Linux の `sh -c` と同様の規則で終了コードを決定します。

Table: PowerShell の終了コード

| 最後に実行した文の結果 | 終了コード |
|---|---|
| 成功 (`$?` が真) | `0` |
| 失敗、かつネイティブ コマンドが `$LASTEXITCODE` に非 0 を設定 | `$LASTEXITCODE` |
| 失敗、かつ `$LASTEXITCODE` が 0 または未設定 (コマンドレット失敗) | `1` |
| `exit N` による終了 | `N` |
| 終了エラー (`throw` など) による停止 | `1` |

PowerShell から呼び出した Shift_JIS 出力のネイティブ コマンドが文字化けする場合は `"shell": "cmd"` を指定してください。`cmd` には `/d` を付けて AutoRun を無効化し、コマンド ラインをそのまま渡します。

#### Windows の PowerShell の標準入力

PowerShell は標準入力 (`$input`) を起動時コンソールの入力コード ページで読み取るため、スクリプト内で `[Console]::InputEncoding` を変更しても `$input` には反映されません。  
そのため `backscratcher` は非表示コンソールを作成して入出力コード ページを 65001 (UTF-8) に設定し、PowerShell をこのコンソール上で起動します。これにより、接続先のコード ページによらず任意の Unicode 文字を `stdin` で渡せます。

Table: Windows の PowerShell の標準入力

| 条件 | `stdin_charset` の既定 | PowerShell が使用するコンソール |
|---|---|---|
| `stdin_charset` 省略、または `utf-8` | `utf-8` | `backscratcher` のコンソール (65001) |
| `stdin_charset` に `utf-8` 以外を指定 | 指定値 | PowerShell 自身のコンソール (コード ページ不変) |
| `backscratcher` の標準入出力がコンソール (端末から直接起動した場合) | `shell` 指定時は `system`、`argv` 指定時は `utf-8` | PowerShell 自身のコンソール |

- 対象は `shell` が `powershell` または `pwsh` の呼び出しと、`argv` の先頭が `powershell` または `pwsh` (`.exe` やディレクトリの有無を問わない) の呼び出しです。`argv` の引数は変更しません。`pty` ジョブは ConPTY を使用するため対象外です。
- 非表示コンソールは初回 PowerShell 起動時に 1 回だけ作成します (約 100 ms)。端末から直接起動した場合は、利用者のコンソールのコード ページを変更しないよう作成しません。
- `cmd` とその他のネイティブ コマンドは、各自のコンソール (OEM コード ページ) で動作します。
- 日本語などの環境では、`backscratcher` のコンソール (コード ページ 65001) 上で動作する PowerShell やそこから起動したネイティブ コマンドのメッセージが英語になる場合があります。コンソールのコード ページで UI 言語を表現できない場合に、Windows が英語メッセージへ切り替えるためです。

### argv による起動

`argv` 指定時はシェルを介さずに実行ファイルを直接起動します (`PATH` 検索に対応し、Windows では MSVC 標準規則で引数をエスケープします)。

### 環境変数と標準入力

子プロセスの環境は `backscratcher` の環境、セッション環境、プロキシと DNS の自動設定、`--unset-env` の除外処理、`env` 引数の順に組み立てます。`env_init` 自身はセッション環境を使わず、初期化は毎回 `backscratcher` の元の環境から始めます。`argv` では、実行ファイル名をこの組み立て後の子プロセス環境の `PATH` (Windows では `PATHEXT` も) で解決します。

`stdin` 省略時の標準入力は空 (`/dev/null` または `NUL`) であり、`backscratcher` 自身の標準入出力 (MCP 通信路) が子プロセスへ継承されることはありません。

### セッション環境の取り込み

`env_init` は、同じシェル内で初期化コマンドの直前と直後に `backscratcher` の書き出し役を呼び、環境変数の差分を保存します。書き出し役は `BACKSCRATCHER_ENV_CAPTURE` と固定引数 `__capture-env-before` または `__capture-env` の両方で起動を判定します。これにより、環境変数だけを引き継いだ入れ子の `backscratcher` が誤って書き出し役になることを防ぎます。実行ファイルと出力先のパスは環境変数で渡すため、シェル固有のパス引用を避けられます。

書き出し役は標準出力へ何も書かず、所有者だけがアクセスできる `backscratcher-envcapture-*` 一時ディレクトリに `before.json` と `after.json` を作ります。ファイルは `O_EXCL`、権限 0600 で作成され、読み取り上限は 8 MiB です。JSON は `version: 1`、環境オブジェクト `env`、無効な UTF-8 のため除外した項目数 `skipped` を持ちます。通常の終了時はディレクトリを削除します。`backscratcher` が強制終了された場合は残ることがあります。

比較では `=` で始まる名前、`PWD`、`OLDPWD`、`SHLVL`、`_`、`BACKSCRATCHER_ENV_CAPTURE`、`BACKSCRATCHER_ENV_CAPTURE_EXE`、`PSModulePath`、`PSExecutionPolicyPreference` を無視します。シェルが設定する値や書き出し用の値を後続プロセスへ混ぜないためです。Windows では名前の大文字小文字を区別せず、Linux では区別します。シェル起動後の直前の環境を起点にするため、起動時に追加された変数も差分には入りません。

`cmd` は `%BACKSCRATCHER_ENV_CAPTURE_EXE%` を使って 1 行で呼び出し、PowerShell と sh は改行で前後の呼び出しを分けます。セットアップが非 0 で終了した場合や、後の書き出しが行われなかった場合は新しい差分を適用しません。環境変数だけを保持するため、作業ディレクトリやシェルの関数は引き継ぎません。仕様と制限は [セッション環境](session-env.md) を参照してください。

### 終了のさせ方

タイムアウト、キャンセル、`job_stop` (`kill`)、および `backscratcher` 終了時には、子孫プロセスを含めて強制終了します。コマンドが終わった後も、そのコマンドがバックグラウンドで起動したプロセス (`server &` など) は接続中は動き続け、接続の終了時に終了します。

Table: 終了のさせ方

| OS | 強制終了の方法 | 捕捉できないプロセス |
|---|---|---|
| Linux | 新規プロセス グループ (`pty` は新規セッション) で起動し、起動したグループとセッションを記録する。グループ全体 (`pty` はセッションのすべてのプロセス) へ `SIGKILL` を送信する。接続の終了時と、終了済みのジョブへの `job_stop` では、記録したグループに残ったプロセスも終了させる | `setsid` 等で別プロセス グループ・セッションへ離脱したプロセス。ジョブの中の `sudo` が終わった後に残った root のプロセス |
| Windows | `TerminateProcess` で起動したプロセスを終了させ、Toolhelp のスナップショットから子孫 (親より後に作成され、開いた後も親の ID が同じプロセス) を探して終了させる。終了させたプロセスのハンドルは、ツリーの終了が終わるまで閉じず、その ID がほかのプロセスに再び使われないようにする | 親プロセスが先に終了してツリーから孤立した子孫プロセス (`backscratcher` 終了時は Job Object により終了) |

macOS では、pty のジョブも、セッションのすべてのプロセスではなく、最初のプロセス グループだけを終了させます。グループの ID は、属するプロセスがすべて終わると別のプロセスに再び使われる場合があるため、記録は空になったグループを取り除きます。空になってから取り除くまでの間に ID が再利用された場合は、無関係なプロセスへ `SIGKILL` を送る可能性が残ります。

`exec_sudo` と、`sudo` を指定した管理ツールのコマンドは root で動くため、`backscratcher` を実行するユーザーからはシグナルを送れません。そのため、タイムアウトとキャンセルでは、起動と同じ認証 (`sudo -A` または `sudo -n`) の `kill -KILL -- -<グループ>` でグループ全体を終了させます。接続の終了時に実行中の `exec_sudo` の呼び出しも、キャンセルと同じく、起動と同じ認証で終了させます。

ジョブは `exec_sudo` を通らないため、`backscratcher` はジョブの中で実行した `sudo` のパスワードを持たず、ジョブのグループを root のグループとして記録しません。`job_stop`、ジョブのタイムアウト、接続の終了時は、ジョブのグループ (`pty` のジョブはセッション) へ、`backscratcher` を実行するユーザーの権限でだけ `SIGKILL` を送り、`sudo` は使いません。実行中の `sudo` から起動した root のプロセスは、`sudo` がシグナルや端末の切断を中継するため終わります。

一方、ジョブの中の `sudo` が終わった後に残った root のプロセスは、`job_stop` でも接続の終了時でも終わりません。root のプロセスが残るのは、次の場合です。

- `pty` のジョブで `use_pty` が有効な場合
- `setsid` などで別のセッションへ抜けた場合
- `pty` でないジョブの場合

`pty` のジョブで `use_pty` が無効なら、root のプロセスはジョブの終了時に終わります。残ったプロセスは、`exec_sudo` の `kill` で終了させてください。

`password` を指定した `exec_sudo` の呼び出しが終了したとき、そのグループにプロセスが残っていれば、パスワードを記録したグループとともにメモリ内だけに保持します (ディスクには書きません)。保持するのは、グループにプロセスがある間だけです。約 10 秒ごとにグループを調べ、空になっていれば記録とパスワードを破棄します。呼び出しの終了時にすでに空なら保持しません。

接続の終了時には、保持したパスワードで新しい askpass を作り、`sudo -A` の `kill -KILL -- -<グループ>` で残ったプロセスを終了させ、終了後にパスワードを破棄します。パスワードを保持していないグループは `sudo -n` で終了させます。

強制終了の後、4 秒待っても終わらないコマンドは、待つのをやめて `left_running: true` とその `pid` を結果に返します。`sudo` を通した終了が失敗し、`sudo` 自身だけが終わってコマンドがグループに残った場合も、同じく `left_running: true` を返します。`sudo` の `use_pty` が有効で、コマンドが別のセッションに入った場合は、グループへの終了が届かず、コマンドが残ります。

`sudo` のコマンドの終了の検証の状況は、[検証済みの範囲](#検証済みの範囲) を参照してください。

`backscratcher` 自体が突然終了した場合 (`kill -9` など) は、上の終了処理は行われません。代わりに、次の仕組みがコマンドを終了させます。

Table: backscratcher が突然終了したときの仕組み

| OS | 仕組み | 仕組みが働かない場合 |
|---|---|---|
| Linux | [監視用のプロセス](#監視用のプロセス-linux) が、記録したグループとセッションへ `SIGKILL` を送る。加えて、直接の子プロセスに `PR_SET_PDEATHSIG(SIGKILL)` を設定する | 監視用のプロセスを起動できない場合と、監視用のプロセスが先に終わった場合 (どちらも `warning: commands may outlive backscratcher if it is killed` を出す)、および監視用のプロセスも同時に止められた場合。このとき終了を保証できるのは直接の子プロセスだけ |
| Windows | 起動時に `backscratcher` 自身を `JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE` 付き Job Object に入れ、全子孫プロセスを自動所属させる | Job Object の設定に失敗した場合 (起動時に同じ警告を出す) |

Linux で監視用のプロセスが働いていれば、突然終了した後に残るプロセスは、通常の終了でも残るプロセスと同じです。例外は、パスワードが要る `sudo` で起動した root のプロセスです ([監視用のプロセス](#監視用のプロセス-linux) の制限を参照)。

Table: Linux で突然終了した後の結果

| バックグラウンドで動かしたプロセス | 疑似端末のジョブ | パイプのジョブと `exec_run` |
|---|---|---|
| 普通のプロセス (`cmd &`) | 終わる | 終わる |
| SIGHUP を無視するもの (`nohup` など) | 終わる | 終わる |
| ジョブ制御 (`set -m`) で別のグループに入ったバックグラウンドのもの | 終わる | 残る |
| `setsid` で別のセッションに入ったもの | 残る | 残る |

Job Object の設定に失敗した場合も、`backscratcher` は警告を標準エラー (ログ) に出して起動を続けます ([検証済みの範囲](#検証済みの範囲))。

`backscratcher` は、起動した処理をセッションの終了後に残す手段を提供しません。セッションの終了後も動作し続けるデーモンやサービスを構築する使い方は対象外です ([利用ガイドの接続中だけ動作する](user-guide.md#接続中だけ動作する))。  
コマンド終了後も子孫プロセスが出力パイプを開き続けている場合は、最大 2 秒待機してからパイプを閉じて結果を返します。

#### 監視用のプロセス (Linux)

`backscratcher --mcp` は、最初のコマンドを起動したときに、監視用のプロセスを 1 つ起動します。監視用のプロセスは、`backscratcher` の終了を検知すると、記録したグループとセッションを終了させて、自身も終わります。

```mermaid
sequenceDiagram
    participant S as backscratcher --mcp
    participant W as 監視用のプロセス
    participant C as コマンド
    S->>C: 起動
    S->>W: 最初のコマンドのときに起動
    S->>W: 記録したグループを伝える (パイプ)
    Note over S: kill -9 で終了
    S--xW: パイプが閉じる
    W->>C: グループとセッションへ SIGKILL
    W->>W: 終了
```

Figure: 突然終了したときの流れ

- **起動**: 最初のグループを記録するときに 1 回だけ、`/proc/self/exe` を隠しの引数 (`__group-watch`) で起動します。実行ファイルを置き換えたり削除したりした後でも、動いているものと同じ実行ファイルで起動できます。コマンドを実行しない接続では起動しません。
- **終了の検知**: `backscratcher` だけが書き込み側を持つパイプを、監視用のプロセスの標準入力にします。`backscratcher` が終わると、理由を問わずカーネルがパイプを閉じるため、定期的な確認やプロセス ID の照合は要りません。書き込み側は close-on-exec で、コマンドにも監視用のプロセスにも引き継ぎません。
- **伝える内容**: グループの追加と削除だけを、記録を変えた順に伝えます。書き込みは待たず、パイプがあふれた場合は監視用のプロセスが止まっているとみなします。通常の終了では、1 つのグループを終了させるたびに削除を伝え、最後にパイプを閉じます。途中で `backscratcher` が止められた場合は、残りのグループを監視用のプロセスが終了させます。
- **終了のさせ方**: `backscratcher` と同じ処理 (`proc.Groups`) を使います。
- **独立性**: 別のセッションで動き、SIGHUP、SIGINT、SIGTERM を無視します。標準出力と標準エラーは `/dev/null` で、`backscratcher` が起動時から持っていたほかの記述子も閉じるため、SSH の切断を妨げません。環境変数は `PATH` だけを渡します。
- **名前**: プロセス名は `bs-group-watch` です。`pkill -9 backscratcher` や `killall -9 backscratcher` では止まりません。`ps` の引数の欄には `bs-group-watch __group-watch backscratcher[<プロセス ID>]` と表示され、どの `backscratcher` のものか分かります。
- **失敗**: 起動できない場合と、途中で終わった場合や書き込めない場合は、`warning: commands may outlive backscratcher if it is killed: <理由>` を標準エラー (ログ) に 1 回だけ出し、監視用のプロセスなしで動作を続けます。監視用のプロセスは起動し直しません。コマンドは失敗しません。
- **有効にする条件**: `main` の先頭で `proc.ServeGroupWatch` を呼ぶ実行ファイルが、`server.Session` の `WatchGroups` を真にした場合だけ起動します。テスト バイナリのように `ServeGroupWatch` を呼ばない実行ファイルは、監視用のプロセスとして起動できません。

`sudo` のパスワードは、秘密の置き場所を増やさないため、監視用のプロセスに渡しません。監視用のプロセスは、`exec_sudo` で残った root のプロセスを、パスワードなしの `sudo` (`sudo -n`) だけで終了させます。

監視用のプロセスの制限は次のとおりです。

- パスワードが要る `sudo` で起動した root のプロセスは、突然終了の後に残ります (通常の終了では、保持したパスワードで終了させます)。
- 監視用のプロセスも同時に `SIGKILL` で止められた場合 (`pkill -9 -f backscratcher` など) は、直接の子プロセス以外が残ることがあります。
- コマンドの起動から、グループを伝えるまでのごく短い間に突然終了した場合は、直接の子プロセスだけが終わります。
- グループの ID が再利用される可能性は、通常の終了と同じです。

突然終了したときの検証の状況は、[検証済みの範囲](#検証済みの範囲) を参照してください。

## code-server 導入スキルの保守

`.agents/skills/backscratcher-code-server/` のスクリプト群は、[code-server-launcher](https://github.com/Hondarer/code-server-launcher) (MIT License) の `download`、`install`、`start`、`uninstall` および共通処理をベースに、次の拡張を加えたものです (利用者向けの手順は [code-server の導入](code-server.md) を参照)。

- Linux arm64 への対応、および待ち受けアドレスの `127.0.0.1` への固定
- 最小構成の閉鎖環境でも動作するよう、Linux 接続先で `python3`、`openssl`、`ss`、`curl` に依存しない実装に変更
- ツール結果がエージェントとの会話履歴に残らないよう、パスワードの標準出力への表示を抑止
- 導入ディレクトリ名を `backscratcher-code-server` とし、`code-server-launcher` の環境と分離
- 初回導入時における既定設定と拡張機能の適用 (`defaults/` の内容は `code-server-container` の既定値と共通)
- 導入済み Language Pack の言語パック一覧への登録と、`install --locale` による表示言語の設定 (`scripts/lib/language-packs.mjs`)。オフラインでも初回起動から指定の表示言語で表示するため

スクリプトのコメントと出力はすべて英語とし、ファイル内容は ASCII 文字のみで構成します (Windows PowerShell 5.1 が UTF-8 BOM なしファイルを誤読しないようにするため)。

スキルの自動テストは、次の表のテストと、その後で説明する版の範囲の判定のテストです。表のシェルのテストは、どれもネットワークを使いません。

Table: code-server スキルの自動テスト

| テスト | 確かめる内容 | CI での実行 |
|---|---|---|
| `node --test .agents/skills/*/tests/*.test.mjs` (Node.js が必要) | スキルの Node.js のテスト | `skills` ジョブ |
| `bash .agents/skills/backscratcher-code-server/tests/extensions.test.sh` (code-server の CLI をスタブに置き換える) | 既定の拡張機能の記録 | `skills` ジョブ (Oracle Linux 8、9、10 のコンテナー) |
| `bash .agents/skills/backscratcher-code-server/tests/install-prune.test.sh` (スタブの code-server を入れた偽のアーカイブを使う) | `install.sh` の `--prune`、導入後のアーカイブの削除、`uninstall.sh --purge` の削除の範囲 | `skills` ジョブ (Oracle Linux 8、9、10 のコンテナー) |
| `no-proxy.test.sh` | Linux での `NO_PROXY` の設定 | `skills` ジョブ (Oracle Linux 8、9、10 のコンテナー) |
| `no-proxy.test.ps1` | Windows での `NO_PROXY` の設定 | `skills-windows` ジョブ |
| `config-acl.test.ps1` | `install.ps1` が行う設定ファイルの作成と ACL の設定 | `skills-windows` ジョブ |

`install.ps1` のそのほかの動作 (`-Prune` を含む) と `uninstall.ps1` の動作は、自動テストがなく未検証です (PSScriptAnalyzer の検査だけ)。

Node.js のテストには、文書と設定の一致を検査するものがあります。

- **`version-consistency.test.mjs`**: `version.env` を正本として、`scripts/linux/remote-dns/manifest.json` の版とアーカイブの SHA-256、`SKILL.md` に版が直接書かれていないこと、および `SKILL.md` のポートの範囲と glob が一致することを検査します。
- **`backscratcher-vscode-remote-ssh/tests/options-doc.test.mjs`**: 環境変数で上書きできる `BSVR_*` の設定と `fetch` の `OUT_DIR` が `SKILL.md` に書かれていることを検査します。

`node --test .agents/skills/*/tests/*.test.mjs` は、Windows でも失敗しません。`remote-dns.test.mjs` は Linux 専用 (`process.getuid` と POSIX の権限を使う) のため、`win32` では `node:test` の skip で省き、省いた旨を表示します。

版の範囲 (`engines.vscode`) の判定には、接続元が Linux と macOS の場合に使う `resolve_extensions.py` の `satisfies` と、接続元が Windows の場合に使う `download.ps1` の `Test-EngineRange` の 2 つの実装があります。1 つの表 `.agents/skills/backscratcher-code-server/tests/engine-range-cases.json` (範囲、版、期待する結果) から、両方をテストします。どちらのテストも、失敗すると終了コード 1 になります。

- **`satisfies`**: `python3 .agents/skills/backscratcher-code-server/tests/engine-range.test.py` で実行します。
- **`Test-EngineRange`**: `powershell -NoProfile -File .agents/skills/backscratcher-code-server/tests/engine-range.test.ps1` (`pwsh` でも可) で実行します。Pester などの追加のモジュールを使いません。`download.ps1` を実行せずに関数を使うため、構文木から `Test-EngineRange` とその補助関数を取り出して定義します。

表の項目を変えるときは、両方の実装が同じ結果を返すことを確かめます。

connect スキルのシェルのテスト (`.agents/skills/backscratcher-connect/tests/*.test.sh`) のうち、次の表のテストは、テストを実行するマシンのシェルを接続先に見立てるスタブを使い、ネットワークを使いません。

Table: スタブを使う connect スキルのシェルのテスト

| テスト | 確かめる内容 |
|---|---|
| `remote.test.sh` | 経路の解析と引用 (中継の入れ子、コンテナー、`BACKSCRATCHER_SSH_OPTS`、`BACKSCRATCHER_SSH`) |
| `detect.test.sh` | 接続先の OS と CPU の判定 |
| `deploy.test.sh` | 配置先のパスの検査、転送の途切れ、アダプターの配置 |
| `deploy-targets.test.sh` | Windows 向けの PowerShell のコマンドと既定のパスの切り替え |
| `target.test.sh` | パスと版の検査 |
| `status.test.sh` | 接続元、`bin/`、接続先の版の表示 |
| `uninstall.test.sh` | `--purge` の有無による削除の範囲 |
| `probe.test.sh` | `--args-b64` への置き換え |

これらのテストは `go test ./cmd/backscratcher` が実行し (`sh` がない環境では省く)、CI の `skills` ジョブでも Oracle Linux 8、9、10 のコンテナーで実行します。

`probe.test.sh` は、接続元の `backscratcher` として `BACKSCRATCHER_BRIDGE` の実行ファイルを使い、未設定の場合は `go build` で一時ディレクトリにビルドします。CI の `skills` ジョブは、ランナーでビルドしたものをコンテナーに読み取り専用で渡し、`BACKSCRATCHER_BRIDGE` に指定します。

Docker Engine での接続は `.agents/skills/backscratcher-connect/tests/docker-engine.test.sh` が確かめます。

- **構成**: Linux amd64 または arm64 のホストで `debian:stable-slim` のコンテナーを起動し、`docker cp` で同じバイナリを `/tmp/backscratcher` に配置します。
- **検証内容**: `backscratcher session start --detach -- docker exec -i <コンテナー> /tmp/backscratcher --mcp --allow-write` のあと `exec_run` と `fs_read` を呼びます (`-t` は付けません)。
- **実行環境**: `go test` では実行せず、CI の `skills` ジョブ (`ubuntu-latest` と `ubuntu-24.04-arm`) が `docker version` の後に実行します。イメージの取得にはネットワークを使います。

kubectl での接続は `.agents/skills/backscratcher-connect/tests/kubectl.test.sh` が確かめます。引数は、ビルドした Linux の `backscratcher` のパスです。

- **構成**: Linux amd64 または arm64 のホストで、kind でクラスターを作ります。専用の `KUBECONFIG` を一時ディレクトリに作り、利用者の `~/.kube/config` は使いません。`debian:stable-slim` (`tar` とシェルがあります) の Pod を起動し、`kubectl cp` で同じバイナリを `/tmp/backscratcher` に配置します。クラスターは、成功と失敗のどちらでも、終了時に削除します。
- **検証内容**: `backscratcher session start --detach -- kubectl exec -i <Pod> -- /tmp/backscratcher --mcp --allow-write` のあと `sys_get_info` (OS とアーキテクチャーがホストと一致すること)、`exec_run`、`fs_read` を呼びます (`-t` は付けません)。kind、`kubectl` のクライアント、Kubernetes のサーバーの版を表示します。
- **実行環境**: `go test` では実行せず、CI の `skills` ジョブの `ubuntu-latest` だけが実行します。kind がランナーにない場合は、ジョブが版を固定したリリース (`v0.33.0`) を取得し、リリースが公開するチェックサムと同じ SHA-256 を照合してから使います。イメージの取得にはネットワークを使います。

Alpine (musl) の接続先での remote-dns は `.agents/skills/backscratcher-connect/tests/remote-dns-musl.test.sh` が確かめます。引数は、ビルドした Linux の `backscratcher` のパスです。

- **構成**: Linux amd64 または arm64 のホストで、`node:24-alpine` のコンテナーを `--network none` で起動し、同じバイナリを `docker cp` で置きます。
    - イメージは `BACKSCRATCHER_TEST_MUSL_IMAGE` で変えられます。既定のイメージを取得できない場合、`CI` が未設定なら `alpine:latest` を使い、Node.js の確認を省きます。
    - 接続元だけが解決できる名前として、`CI` の設定時は、ホストの `/etc/hosts` に `192.0.2.55 bs-dns-only.example.test` を追加します (書き込めるか `sudo -n` が使える場合)。`CI` が未設定の場合と、追加できない場合は、ホスト自身の名前を使います。
- **検証内容**: 次のコマンドで root の接続先を起動します。

    ```sh
    backscratcher session start --detach --remote-dns -- docker exec -i <コンテナー> \
      /tmp/backscratcher --mcp --remote-dns --remote-dns-listen 127.0.0.1:53 --remote-dns-configure
    ```

    確かめる内容は次のとおりです。

    - 開始前: コンテナーがその名前を解決できない。
    - 開始後の状態: `/etc/resolv.conf` が `127.0.0.1` を指す。`sys_get_info` の結果に `remote_dns_adapter_error` と `remote_dns_configured` がある。`dns_status` の `notice` が、アダプターなしで動いていることを示す。
    - 開始後の名前解決: `CGO_ENABLED=0` で作った Go のプログラム、Node.js の `dns.resolve4`、busybox の `nslookup` がその名前を解決する (成功の行は `ok   remote-dns: ...`)。
    - 終了後: `/etc/resolv.conf` が元の中身に戻る。
- **実行環境**: `BACKSCRATCHER_TEST_RUNTIME` (`docker` または `podman`) でコンテナーのコマンドを選べます。`go test` では動かず、CI の `skills` ジョブ (`ubuntu-latest` と `ubuntu-24.04-arm`) が `docker-engine.test.sh` の後に動かします。`CI` 設定時は前提の不足 (Docker や Go がない、イメージを取得できない) が失敗になり、未設定時は理由を出して飛ばします。イメージの取得にネットワークを使います。

SSH 経由の接続と配置は `.agents/skills/backscratcher-connect/tests/ssh-e2e.test.sh` が確かめます。引数は、ビルドした `backscratcher` のパスと、省略できる名前解決アダプター (ホストのアーキテクチャーの `libbackscratcher_dns-linux-<arch>.so`) のパスです。

- **構成**: Linux amd64 または arm64 のホストで、Oracle Linux 10 と Debian 13 に OpenSSH のサーバーとクライアントを入れたイメージを作り、それぞれのコンテナーの sshd を `127.0.0.1` の空きポートで公開します。テスト用の鍵、`known_hosts`、ssh の設定ファイルは一時ディレクトリに作り、`ssh -F` と `BACKSCRATCHER_SSH_OPTS` で指定するため、利用者の `~/.ssh` の設定、鍵、`known_hosts` は使いません。コンテナーの DNS サーバーは `127.0.0.1` (何も応答しない) に設定し、外部の DNS に届かないようにします。一時ディレクトリにスキルを写して `bin/` にバイナリとアダプターを置きます。
- **配置と経路の確認**: 配置のスクリプト、SSH の接続数、経路ごとのオプション値の受け渡しを確かめます。
    - 配置: Oracle Linux 10 の bash への直接接続で `detect.sh`、`deploy.sh`、`status.sh`、`probe.sh`、および `deploy.sh --persistent`、`status.sh --persistent`、`uninstall.sh --persistent` を実行します。
    - 接続数: `BACKSCRATCHER_SSH` に、呼び出し回数を記録するラッパーを指定して SSH 接続数を数えます。`detect.sh`・`deploy.sh`・`probe.sh` の 3 つの合計で、初回の配置では 5 回以下、同じバイナリがすでにある場合は 4 回以下であることを確かめます。Linux の `deploy.sh` の遠隔コマンドは、準備、転送、確認の 3 回です。
    - オプション値: Oracle Linux 10 の直接接続 (bash、zsh) と入れ子 (中継 1 段の bash → zsh、中継 2 段の bash → zsh → zsh)、Debian 13 の直接接続 (dash) と入れ子 (中継 1 段の dash → dash、中継 2 段の dash → dash → dash) で、`deploy.sh` と `probe.sh` を確かめます。`probe.sh` では、空白、二重引用符、単一引用符、ドル記号、バックスラッシュを含む `--allow-path` を `--args-b64` で渡し、`sys_get_info` が同じパスを報告することを確かめます。
    - 入れ子の経路: `remote.sh` に、中継 1 段では `中継,接続先`、中継 2 段では `中継,中継,接続先` を渡します。各段の中継ユーザーの SSH クライアントが、一時鍵で同じコンテナーの `127.0.0.1` 上の別ユーザーに接続します。
- **セッションの確認**: Oracle Linux 10 の bash への直接接続で、`backscratcher session start --detach` から次のツールと機能を確かめます。
    - `sys_get_info`: アーキテクチャーがホストと一致する。
    - `exec_run`、`fs_write` と `fs_read`
    - `transfer_push`: 1 MiB のファイルの SHA-256 が一致する。
    - `env_init`: 次の `exec_run` に反映される。
    - `forward_open`: ローカル転送でコンテナー内の待ち受けへ 1 回の要求を送る。
    - クライアント経由の HTTP プロキシ: コンテナー内の `curl` から接続元の待ち受けへ 1 回の要求を送り、`proxy_status` のイベントを確かめる。
    - 再接続: `--reconnect` を指定した別のセッションで、ssh のプロセスを強制終了する。新しい ssh のプロセスで呼び出しが再び成功すること、最後の `env_init` が適用し直されること、接続元の監査ログに切断と再接続が記録されることを確かめる。
    - remote-dns (アダプターを渡した場合): `--remote-dns` のセッションで、`getent ahosts` (`getaddrinfo`: `localhost.` が `127.0.0.1`、`missing.invalid` は解決できない) と `dns_status` を確かめる。アダプターを渡さない場合は、省略した旨を表示する。
- **後処理と実行環境**: 最後にセッション、コンテナー、一時ディレクトリを片付けます。コンテナーの実行コマンドは `BACKSCRATCHER_TEST_RUNTIME` (`docker` (既定) または `podman`)、ベース イメージは `BACKSCRATCHER_TEST_IMAGE` (既定 `docker.io/library/oraclelinux:10`) と `BACKSCRATCHER_TEST_DEBIAN_IMAGE` (既定 `docker.io/library/debian:13`) で変えられます。`go test` では実行せず、CI の `skills` ジョブ (`ubuntu-latest` と `ubuntu-24.04-arm`) が `dns-lib.yml` と同じ AlmaLinux 8 のコンテナーの `make dns-lib` でアダプターをビルドしてから実行します。イメージとパッケージの取得にはネットワークを使います。

Windows の接続先への SSH 経由の接続と配置は `.agents/skills/backscratcher-connect/tests/ssh-windows.test.sh` が確かめます。Git for Windows の bash から、管理者の権限で実行します (レジストリを変え、sshd を再起動するため)。引数は、ビルドした Windows 向けの `backscratcher.exe` のパスと、テスト用の秘密鍵のパスです。

- **前提**: OpenSSH のサーバーが動いていることと、その公開鍵が実行するユーザーに登録されていること (管理者のユーザーは `administrators_authorized_keys`)。CI の `ssh-windows` ジョブが前の手順で用意します。ssh の設定ファイルと `known_hosts` (sshd のホスト鍵から作成) は一時ディレクトリに作り、利用者の `~/.ssh` は使いません。
- **対象シェルと直接接続**: Windows、sshd、シェル、接続元のツールの版を表示し、`HKLM\SOFTWARE\OpenSSH` の `DefaultShell` を未設定 (cmd)、Windows PowerShell 5.1、PowerShell 7、Git for Windows の bash (`bin\bash.exe`) の順に変えます。シェルごとに、次の順に確かめます。
    - 既定のシェル: sshd を再起動し、ログイン シェルがそのシェルであることを期待の 1 行で確認します。
    - 配置: 一時ディレクトリに写したスキルから、`detect.sh` (2 行目が `shell=cmd`、`shell=powershell`、`shell=unknown (<DefaultShell の値>)`)、`deploy.sh`、`status.sh`、`probe.sh` を実行します。
    - オプション値: `probe.sh` を `ssh-e2e.test.sh` と同じ `--allow-path` でも実行し (`BACKSCRATCHER_PROBE_INFO=1`。`BACKSCRATCHER_BRIDGE` に指定した `backscratcher.exe` で `--args-b64` を作成)、`sys_get_info` が同じパスを報告することを確かめます。Windows で `/` 始まりのパスにドライブ名が付き、区切りが `\` になる違いだけを許可します。
    - セッション: `backscratcher session start --detach` から `sys_get_info`、`exec_run`、`fs_write` と `fs_read`、`env_init` (次の `exec_run` への反映)、`forward_open` (ローカル転送で接続元の待ち受けへ 1 回の要求。接続先は同じマシン) を確かめます。
- **入れ子の経路**: 同じ sshd を 2 回通る入れ子の経路 (`HOST,HOST`。中継と接続先は同じシェル) で直接接続の配置先に対して `probe.sh` を実行し、同じ `--allow-path` で `sys_get_info` が同じパスを報告することを確かめます。
    - 中継の ssh には、一時ディレクトリの設定ファイルを `/` 区切りの Windows パスの `-F` で `BACKSCRATCHER_SSH_OPTS` から渡します。中継で使われた ssh の版もログに出します。
    - 鍵には、実行するユーザーだけが読めるよう ACL を絞ったコピーを使います。Windows の OpenSSH クライアントは、他のユーザーが読める秘密鍵を拒否するためです。
- **後処理**: 各シェルの最後に `uninstall.sh` で配置物を消し、次のシェルへ進みます。
- **結果と環境変数**: 1 つのシェルや入れ子の経路で失敗しても残りの検証を続け、最後にシェルごとの直接接続・入れ子の結果 (`PASS`、または `FAIL` と理由) をまとめて表示します。終了時に `DefaultShell` を実行前の値に戻します。`BACKSCRATCHER_TEST_SHELLS` (既定 `cmd powershell pwsh bash`) で対象シェルと順を、`BACKSCRATCHER_TEST_PORT` (既定 `22`) で sshd のポートを変えられます。`go test` では実行しません。

空白を含む名前の Windows のユーザーへの配置は `.agents/skills/backscratcher-connect/tests/ssh-windows-space.test.sh` が確かめます。引数と実行の条件は `ssh-windows.test.sh` と同じです。

- **構成**: スクリプトは、Windows のローカル ユーザー `BS Test` をプロファイルと共に作り、同じテスト用の鍵を `~/.ssh/authorized_keys` に登録します (ACL を絞る)。ユーザーとプロファイルは、終了時に削除します。sshd の既定のシェルは変えません。
- **検証内容**: そのユーザーへの SSH 接続で、`detect.sh` を実行します。続いて、`deploy.sh`、`status.sh`、`probe.sh`、`uninstall.sh` を、既定の場所と `--persistent` の両方で実行します。配置先が空白を含まない短い名前 (`~` を含む) のパスであることを確かめます。
- **実行環境**: CI の `ssh-windows` ジョブが、`ssh-windows.test.sh` の後に実行します。ユーザーやプロファイルを作れない場合、プロファイルの短い名前がない場合、そのユーザーで SSH にログオンできない場合は、`SKIPPED` の行と警告を出して、成功として終わります。

code-server のバージョンを更新する手順は次のとおりです。

1. `version.env` の `CODE_SERVER_VERSION`、`CODE_SERVER_VSCODE_VERSION` (リリース ノートの `Code` のバージョン)、および 3 種類の配布アーカイブ (`linux-amd64`、`linux-arm64`、`windows-amd64`) の SHA-256 (GitHub Releases の digest) を更新します。remote-dns の専用コピー モードを使う場合は、`scripts/linux/remote-dns/manifest.json` の `codeServerVersion`、`vscodeVersion`、`archiveSha256` (`linux-amd64`、`linux-arm64`) も同じ値に更新し、置換対象のファイルの `sha256` と置換規則を新しいアーカイブから作り直します。版とアーカイブの SHA-256 の一致は `version-consistency.test.mjs` が検査します。置換対象のファイルの `sha256` と置換規則は検査しないため、`remote-dns.test.mjs` と実機で確認します。
2. Linux と Windows の接続先で、取得 (`download`)、転送 (`transfer_push`)、導入 (`install`)、起動 (`start`)、ポート転送、およびブラウザーからのログインを確認します (Windows 版 code-server は上流の CI で自動テストされていないため、バージョン更新ごとに実機確認が必要です)。
3. `docs/ja/code-server.md` と `docs/en/code-server.md` に記載されているバージョン番号を更新します。

### ブラウザーでの画面確認 (WSL の Chrome for Testing)

WSL2 の開発環境では、WSLg 上で Chrome for Testing を起動して利用者と同じ画面を見ながら code-server を確認できます。

1. ポート転送 (`forward_open`) で得た `http://127.0.0.1:<転送ポート>/` を指定し、CDP を有効にして Chrome for Testing を起動します。

   ```bash
   chrome --ozone-platform=x11 --remote-debugging-port=9222 --remote-debugging-address=127.0.0.1 \
     --user-data-dir=<作業用ディレクトリ>/cft-profile --no-first-run --no-default-browser-check \
     --window-size=1400,900 --window-position=40,40 http://127.0.0.1:<転送ポート>/
   ```

2. code-server のパスワードと GitHub の認証は利用者がウィンドウに直接入力します (エージェントはパスワードを読み取りません)。
3. エージェントは `playwright-core` の `chromium.connectOverCDP('http://127.0.0.1:9222')` で接続し、ページ単位のスクリーンショット (`page.screenshot`) で確認します。手前に開いているファイルの秘密情報が写り込むため、デスクトップ全体のスクリーンショットは使用しません。
4. 確認後は Chrome を終了し、GitHub のログイン情報が残らないよう `--user-data-dir` のプロファイルを削除します。

なお、Windows にリモート デスクトップ (`mstsc`) で接続している環境では、再接続後に WSLg のウィンドウが表示されなくなることがあります (CDP のスクリーンショットはウィンドウが非表示でも取得できます)。その場合は `tasklist.exe /FI "IMAGENAME eq msrdc.exe"` で WSLg 用の `C:\Program Files\WSL\msrdc.exe` (`/wslg` 引数付き) の PID を確認し、`taskkill.exe /F /PID <PID>` で再起動させてください (回復しない場合のみ `wsl --shutdown` を実行します)。

### スキル間で共有するシェルの補助処理

3 つのスキル (`backscratcher-connect`、`backscratcher-code-server`、`backscratcher-vscode-remote-ssh`) が共有する POSIX sh の補助処理 (`die`、`require_cmd`、`sh_quote`、`plain_word`、`hop_quote`、`sha256_of`、`sha256_verify`、`free_kib`、`free_mib`、`require_proc`、`proc_pids`) の正本は、リポジトリのルートの `scripts/skill-lib/posix.sh` です。

- **複製**: スキルは単体で配布するため、各スキルに同じ内容の複製を `scripts/lib/posix.sh` として置き、スクリプトはその複製を読み込みます。複製は直接編集せず、正本を編集して 3 つの複製へコピーします。
- **検査**: `go test ./internal/skilllib` が、複製が正本と 1 バイトも違わないことと、複製を置くスキルの一覧 (テスト内の `skills`) に漏れがないことを検査します (CI の `go test` で実行)。
- **使う機能**: 正本は BusyBox と macOS でも動く機能だけで書き、`sha256sum` に `--quiet` を渡しません。VS Code のプロセスの検出は、`pgrep` ではなく `proc_pids` が `/proc` を走査します。`/proc` がない環境では `require_proc` が停止します。

## VS Code Remote - SSH 接続スキルの保守

`.agents/skills/backscratcher-vscode-remote-ssh/` のスクリプトは、接続元用 (`scripts/client/`、sh と PowerShell) と接続先用 (`scripts/linux/`、POSIX sh) に分かれます。コメントと出力は英語とし、ファイル内容は ASCII 文字のみで構成します。

- 停止と削除の対象を、次の範囲より広げないでください。同じユーザーのほかの VS Code (普段の Remote - SSH、Remote - WSL など) を巻き込まないためです。
    - 止めるプロセス: コマンド ラインが `$HOME/.vscode-server` で始まるプロセスと、そこから起動したターミナルのシェルのうち、環境変数の印 `BACKSCRATCHER_VSCODE_SKILL=1` (スキルの sshd が `SetEnv` で渡す) を `/proc/<PID>/environ` に持つものだけです (`common.sh` の `skill_pids`)。ターミナルのシェルは、`bash --init-file` の形のほか、`TERM_PROGRAM=vscode` と制御端末を持つセッションの先頭であることで見分け、`tmux` と `screen` の中のもの (`TMUX` か `STY` があるもの) を除きます (`skill_terminals`)。印のないもの (`other_pids`) は、利用者が普段の Remote - SSH で起動したサーバーとして扱い、止めません。
    - 削除する版: `place.sh` のラッパー `code-<commit>` があるものに限ります。
    - 一時ディレクトリ (`TMPDIR`、既定は `/tmp`) の `code-*` と `vscode-*`: `$HOME/.vscode-server` のプロセスが 1 つも残っていないときだけ削除します。
- 版の固定は、`place.sh` が書くラッパー `~/.vscode-server/code-<commit>` の環境変数 `VSCODE_CLI_INITIAL_AH_VERSION` に依存します。VS Code の更新で効かなくなった場合は、`status.sh` が警告します。

`tests/require.test.sh` は、`status.sh` が `ps` のない環境で `command not found` を出して止まることと、`place.sh` が `pgrep`、`pkill`、`ps` を必要としないことを確かめます。プロセスを起動も停止もしないため、コンテナーは要りません。`go test ./cmd/backscratcher` が、Linux だけで実行します (`sh` がない環境では省く)。

そのほかの動作は `tests/scripts.test.sh` で確かめます。偽の配布物と偽の sshd を使い、ネットワークを使いません。`cleanup.sh` がプロセスを停止するため、使い捨てのコンテナーで実行します。CI の `skills` ジョブも、同じ方法で Oracle Linux 8、9、10 のコンテナーで実行します。

```sh
podman run --rm --network none --user 1000:1000 --entrypoint sh \
  -v "$PWD/.agents/skills/backscratcher-vscode-remote-ssh:/skill:ro,Z" IMAGE /skill/tests/scripts.test.sh
```

`IMAGE` には、`sh`、`tar`、`gzip`、`sha256sum`、`pgrep`、`ssh-keygen` を含む Linux のイメージを指定します。Oracle Linux 8、9、10 のイメージで検証済です。

## 失敗の分類とページ処理の測定

原因を判別できる発生元で `internal/failure` の分類を付与します。表示文を解析して推測せず、伏せ字処理の前に原因を保持します。送信済みかどうか不明な操作には `retry=yes` を返しません。何も変更せずに拒否し、同じ要求では成功しない場合は `failure.Errorf` (`retry=no`)、待てば成功しうる実行前の拒否は `failure.Temporary` (`retry=yes`) を使います。ハンドラーの中で宛先やパスを検査するツールは、入力の型に `HandlerChecks` を実装し、`capabilities` の条件に反映します。通常のページ分割は失敗に含めません。

`go test ./internal/tools -run '^$' -bench '^BenchmarkPageWalk$' -benchmem` で、32 ディレクトリに各 32 ファイルを用意し、16 件ずつ取得します。時間、割り当て量、回数、訪問件数を比較します。更新日時順は上位の候補だけを保持しても、候補の走査は必要です。

## 検証済みの範囲

プロセスの終了 ([終了のさせ方](#終了のさせ方)) の検証の状況は、次の表のとおりです。

Table: sudo のコマンドの終了の検証状況

| 対象 | 状態 | 方法と環境 |
|---|---|---|
| ページ処理の測定 | 検証済 | 自動テスト (WSL、Oracle Linux 8.10、amd64、glibc 2.28、Go 1.27.5) |
| `exec_sudo` のタイムアウトとキャンセル、接続の終了時の、root のコマンドの終了 | 検証済 | 自動テスト (CI の `ubuntu-latest`、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS)。パスワードなしの `sudo`) |
| パスワードが必要な `sudo` での、タイムアウトとキャンセルの終了 (`sudo -A` での kill) | 検証済 | 自動テスト (CI の `sudo` ジョブ。ubuntu-latest の sudo-rs 0.2.13 と ubuntu-24.04 の従来の sudo (Sudo version 1.9.15p5)。パスワードが必要なユーザー、sudoers の `timestamp_timeout=0`) |
| `use_pty` を有効にした `sudo` での、`exec_sudo` のタイムアウトとキャンセルの終了 | 検証済 | 同上の sudoers に `Defaults:bstest use_pty` を加えた実行と、`Defaults:bstest !use_pty` を加えた実行 (ubuntu-latest の sudo-rs 0.2.13 と ubuntu-24.04 の従来の sudo (Sudo version 1.9.15p5))。各回の前に、設定が効いていることを動作で確かめる (`sudo -A` の直後の `sudo -n` が失敗すること。疑似端末の中で、`sudo` の外と中の端末の名前が、`use_pty` が有効なら違い、無効なら同じこと) |
| `left_running` を返すこと (kill が失敗した場合) | 検証済 | 自動テスト (kill の手段を何もしないコマンドに差し替えたもの)。CI の `ubuntu-latest` (パスワードなしとパスワードありの `sudo`)、`macos-latest` (`macos-26-arm64`、arm64)、`macos-26-intel` (amd64 の macOS) |
| パスワードが必要な `sudo` での、実行中の `exec_sudo` の呼び出しの、接続の終了時の終了 | 検証済 | 自動テスト (`TestSudoConnectionEnd`。サーバーの標準入力を閉じる)。CI の `sudo` ジョブ (ubuntu-latest の sudo-rs 0.2.13 と ubuntu-24.04 の従来の sudo (Sudo version 1.9.15p5)。`use_pty` の無効と有効)。root のコマンドは、接続の終了から 50 ミリ秒以内に終わった |
| パスワードが必要な `sudo` での、呼び出しの終了後に残ったプロセスの、接続の終了時の終了 | 検証済 | 自動テスト (`TestSudoLeftoverAtConnectionEnd`。残ったプロセスが 10 秒後も動いていれば失敗する)。CI の `sudo` ジョブ (ubuntu-latest の sudo-rs 0.2.13 と ubuntu-24.04 の従来の sudo (Sudo version 1.9.15p5)。`use_pty` の無効と有効)。保持したパスワードの扱いは、パスワードなしの単体テストで確かめる |
| `pty` のジョブから起動した `sudo` (`use_pty` の有無) | 検証済 | 自動テスト (`TestSudoFromPTYJobIsStopped`)。CI の `sudo` ジョブ (ubuntu-latest の sudo-rs 0.2.13 と ubuntu-24.04 の従来の sudo (Sudo version 1.9.15p5)。パスワードが必要なユーザー。`use_pty` なしとあり) |
| ジョブの中の `sudo` が終わった後に残った root のプロセス (`job_stop` と接続の終了時に終わらないこと) | 検証済 | 開発環境の rootless Podman 4.9.4 のコンテナー (ubuntu:24.04 の従来の sudo (Sudo version 1.9.15p5) と ubuntu:26.04 の sudo-rs 0.2.13。パスワードが必要なユーザー、`timestamp_timeout=0`、`use_pty` の無効と有効)。`pty` のジョブ (`sudo sh -c 'sleep 600 & exit 0'` と `setsid` を使うもの) と `pty` でないジョブ (`sudo -S`) で、ジョブの終了、`job_stop`、接続の終了のそれぞれから 10 秒後に root のプロセスが残るかを調べた。root のプロセスが残る条件は、[終了のさせ方](#終了のさせ方) の「root のプロセスが残るのは、次の場合です」の項目のとおり |

Table: Job Object の設定の失敗の検証状況

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| Job Object の設定の失敗時に、警告を出して起動を続けること (サーバーが MCP の `initialize` に応える) | 検証済 | 自動テスト (`TestRunContinuesWhenKillChildrenOnExitFails`。設定の関数を常に失敗するものに差し替える。OS を問わない) |
| Windows で Job Object の設定が実際に失敗する経路 | 未検証 | 失敗を確実に起こす方法がない (Windows 8 以降は入れ子の Job Object に入れる) |

Table: 突然終了したときの検証状況 (Linux)

| 対象 | 状態 | 方法と環境 |
| --- | --- | --- |
| [終了のさせ方](#終了のさせ方) の「Linux で突然終了した後の結果」の表のすべての行 (疑似端末とパイプのジョブ) | 検証済 | 自動テスト (`TestAbruptEndOfJobs`。実際の `backscratcher --mcp` に `SIGKILL` を送る)。CI の `ubuntu-latest` (amd64) と `ubuntu-24.04-arm` (arm64)、WSL2 の Oracle Linux 8.10 (Linux 6.18、amd64)、Go 1.27.5 |
| 実行中の `exec_run` の子と孫、終わった `exec_run` が残したプロセスが止まること | 検証済 | 同上 (`TestAbruptEndOfExecRun`) |
| 通常の終了 (標準入力の終了、SIGTERM) と突然終了の後に、監視用のプロセスが残らないこと | 検証済 | 同上 (`TestGroupWatcherEndsWithServer`) |
| 監視用のプロセスを、コマンドを実行するまで起動せず、1 つだけ起動すること | 検証済 | 同上 (`TestGroupWatcherStartsWithFirstCommand`) |
| 監視用のプロセスを起動できない場合、途中で終わった場合、読み取りが止まった場合に、警告を 1 回出してコマンドを実行できること | 検証済 | 同上 (`TestGroupWatcherCannotStart` と、`internal/proc` の `TestGroupWatchCannotStart`、`TestGroupWatchKilled`、`TestGroupWatchStuck`) |
| 監視用のプロセスとコマンドが、互いのパイプや `backscratcher` の標準入出力を引き継がないこと | 検証済 | 同上 (`TestGroupWatcherDescriptors`) |
| 通常の終了処理の途中で突然終了した場合に、残りのグループが止まること | 検証済 | 同上 (`internal/proc` の `TestGroupWatchTakesOverKillAll`。終了処理の途中でパイプを閉じる) |
| パスワードなしの `sudo` で、`exec_sudo` が残した root のプロセスが止まること | 検証済 | 同上 (`TestAbruptEndOfExecSudo`)。加えて、開発環境の rootless Podman 4.9.4 のコンテナー (ubuntu:24.04 の従来の sudo (Sudo version 1.9.15p5) と ubuntu:26.04 の sudo-rs 0.2.13) |
| パスワードが要る `sudo` で、`exec_sudo` が残した root のプロセスが残ること | 検証済 | 前の行と同じコンテナー (`timestamp_timeout=0`)。突然終了から 10 秒後に root のプロセスが残っていることを確認。監視用のプロセスがパスワードを受け取らず `sudo -n` だけを使うことは、自動テスト (`internal/proc` の `TestGroupWatchUsesSudoWithoutPassword`、`TestGroupWatchFollowsTheRecord`) で確認 |
