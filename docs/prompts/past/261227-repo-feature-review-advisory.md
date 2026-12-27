<!--
文書種別: アドバイザリ (advisory)
検討 ID: 261227-repo-feature-review
対象: Hondarer/backscratcher-mcp
状態: 改善案の採否は未決定
-->

# 261227 リポジトリの機能の過不足と改善案 アドバイザリ

## 読み方と再評価の結論

2026-12-27 の調査で、更新後の `main` に残る問題と改善案をまとめた。第 1 部に再現条件と検証結果、第 2 部に総合評価と推奨事項を示す。行番号は `72663aa8` に対応する。

最優先は、再接続前のジョブ ID が別のジョブを指す問題である。再評価では、古い ID で別のジョブに入力でき、そのジョブを停止できた。次に、セッション環境を復旧できなかった場合の監査記録を直したい。読み取り専用の接続先では転送の事前確認が使えるため、`transfer_push` の事前確認と実転送の条件を明示したい。

## 第 1 部 最新の main での再評価

### 対象と調査方法

- 比較元は `2f0597a4`。再調査時に `git ls-remote origin refs/heads/main` で確認した GitHub の先端、ローカルの `main`、`origin/main` はすべて `72663aa81193d8252bd8eb815a4b0565c93745ad`。追加の取り込みは不要だった。
- [両版の差分](https://github.com/Hondarer/backscratcher-mcp/compare/2f0597a4...72663aa8) はマージを含めて 52 コミット、243 ファイル、14,240 行追加、2,562 行削除。うち Go は 144 ファイル、1,636 行追加、443 行削除。`git rev-list --count` と `git diff --shortstat` で集計した。
- 追跡対象を全件走査し、構成、行数、変更点、登録処理、公開条件、説明書、テストを照合した。重点的に精読したのは変更箇所と以下の機能をつなぐ処理である。全行の手動査読、全 OS での実行、網羅的なセキュリティ監査は実施していない。
- 検証環境は Oracle Linux Server 8.10、amd64、glibc 2.28、Go 1.27.5。`go build -o <一時ディレクトリ>/bs ./cmd/backscratcher` で新規にビルドした。既存の `dist/` は使っていない。接続元と接続先は同じ機械の別プロセスとし、一時ディレクトリに監査ログと試験データを置いた。
- MCP の `initialize` で `2025-06-18` を要求し、`notifications/initialized`、`tools/list`、`tools/call` を標準入出力で送受信した。公開仕様の比較には版を明記した文献を使用した。

### 再接続時のジョブの取り違え (P0、再現済み)

`internal/server/server.go` は接続先で `jobs.NewManager` を生成する。`internal/jobs/jobs.go:213–214` はその管理対象内の連番で ID を作る。`internal/tools/exec.go:433,524,741` はそれぞれ入力、読み取り、停止で `d.Jobs.Get(in.ID)` を呼ぶ。`internal/bridge/reconnect.go:289–317` はジョブが見つからなかった場合にヒントを付けるが、新しいジョブが同じ ID を持つ場合には検索が成立する。

1. 一時環境で `bridge --reconnect` から `bs --mcp --allow-write` を起動する。`job_start` で `/bin/echo first` を実行し、返った ID を保存する。
2. 試験用の接続先だけを終了し、同じ bridge から再接続する。新しい接続先で `/bin/echo second` を実行する。ともに `job-1` になり、保存した ID で `job_read` を呼ぶと `second` が返った。
3. 別の試験で 1 を繰り返し、再接続後に `/bin/cat` を `stdin_open=true` で起動する。古い ID で `job_write` に `review-only` と改行を渡した。12 バイトを書き込み、新しいジョブの出力から同じ 12 バイトを読めた。
4. 古い ID で `job_stop` を呼ぶと新しい `cat` が終了した。応答は `running=false`、`signal=kill` だった。試験対象はこの検証専用に生成した子プロセスに限定した。

`internal/bridge/reconnect_test.go` の `TestReconnectJobNotFoundHint` は存在しない `j-none` を使う。再利用の検査には、切断前後で実際にジョブを作る必要がある。提案は管理プロセスの識別子と連番を組み合わせた ID。`job_list`、エラーの例、ID を解析するクライアントとの互換性も点検する。修正後は旧 ID による 3 操作がすべて拒否され、新 ID のジョブが無入力で実行を続け、新 ID でのみ正常に操作できることを確認する。

### 環境を復旧できなかった場合の監査記録 (P1、再現済み)

再適用できなかった環境が監査ログでは再適用済みになる条件を確認した。

1. 一時ファイルを作り、`env_init` で `sh` の `test -f <一時ファイル> && export BS_REVIEW=active` を実行する。`applied=true` となり、`exec_run` で変数の値が `active` であることを確かめた。
2. 一時ファイルを取り除き、試験用の接続先を終了して再接続させる。`exec_run` で同じ変数が未設定であることを確認した。同じ初期化コマンドを再度明示的に呼ぶと `applied=false`、`reason=exit_code`、`exit_code=1` になった。
3. bridge の監査ログの `reconnect` には `result.reapplied` に `env_init` が含まれていた。再適用失敗の警告も出なかった。

`internal/tools/env.go:154–165` では適用できなかった結果を通常の応答で返す。`internal/bridge/reconnect.go:303–327` は初回の保存時に `envApplied` を使う。一方、同ファイル 254–259 行の再接続時は通信エラーと `IsError` しか判定せず、170 行で再適用した項目の一覧を記録する。`internal/session/start.go:120–130` の状態は接続が戻ると `ready` に戻る。

再適用時にも `envApplied` を検査し、未適用なら `reapplied` から外して理由を記録する。接続を継続する現行仕様は維持できる。`TestReconnectReappliesEnvInit` に、成功、`env_clear`、再適用時だけ終了コードが非ゼロ、通信失敗の各条件をそろえ、変数の値と監査結果を一緒に検査したい。

#### P1. 再接続後の復旧状態が分かりにくい

`internal/bridge/reconnect.go:254` と `internal/session/start.go:120` を確認した。再接続時に `env_init` の再適用が失敗しても、接続自体は継続する。例えば SDK の環境変数を初期化している場合、復旧後に異なるコンパイラやライブラリが使用される可能性がある。

`session status` に以下の情報を追加すると、復旧状態を機械的に判断できる。

```json
{
  "state": "ready",
  "connection_generation": 2,
  "reconnect_count": 1,
  "recovery": {
    "environment": "failed",
    "forward": "restored",
    "transfer": "restored"
  }
}
```

接続が回復したことと、作業環境が回復したことを区別できると有用である。

### 公開と実行の条件 (P1)

Table: 既定の読み取り専用で起動した接続先での公開状態

| ツール | 既定の公開状態 |
|---|---|
| `fs_write` | 非公開 |
| `exec_run` | 非公開 |
| `job_start` | 非公開 |
| `job_read` | 公開 |
| `job_list` | 公開 |
| `transfer_push` | bridge 経由で公開 |
| `transfer_pull` | bridge 経由で公開 |

Table: 転送先が存在しない単一ファイル (1,044 バイト) の転送試験

| 接続先 | dry_run | 結果 | 転送先の作成 |
|---|---|---|---|
| 既定 | true | `would-send`、実転送 0 バイト | なし |
| 既定 | false | `failed=1`、ファイルごとに読み取り専用のエラー | なし |
| `--allow-write` | true | `would-send`、実転送 0 バイト | なし |
| `--allow-write` | false | `sent`、1,044 バイト | あり |

`README.md:115,343` は `transfer_push` も書き込みを許可したときだけ公開すると説明する。実際は `internal/bridge/bridge.go` の `NoTransfer` と `internal/bridge/transfer.go:95–114` の登録処理により、既定でも事前確認に使える。今回の実転送では接続先が拒否した。`would-send` は差分の予測であり、書き込み許可の保証には使えない。公開は維持し、説明と結果で事前確認の可否、書き込み可否、個々のファイルの失敗を区別する案を優先する。ディレクトリの削除やリンクの各条件はこの追加試験では扱っていない。

### CLI の最初の使用例が動作しない (P1)

`docs/ja/cli-without-mcp.md:10–13` は最新ビルドでも `exec_run` が未公開だった。ローカルの `session start --detach` から `call exec_run` を実行すると終了コード 2、MCP の直接呼び出しでは JSON-RPC エラー `-32602`。`call sys_get_info --field restrictions` で読み取り専用を確認できた。英語版、`.agents/skills/backscratcher-cli/SKILL.md` の開始例と呼び出し例も合わせて点検したい。

`docs/ja/cli-without-mcp.md:10` の使用例を抜粋する。

```bash
backscratcher session start --detach -- ssh -T target ... --mcp
backscratcher tools
backscratcher call exec_run command='uname -a'
```

最初の使用例は読み取り専用で利用できる次のコマンドが適している。

```bash
backscratcher call sys_get_info
```

コマンド実行を必要とする例は、接続先の `--allow-write` を明示した別の手順に分けることを推奨する。

### 検索上限の実測 (P2)

- `--max-output 4096` で相対パス `files/f001` から `files/f250` を検索した。詳細なしは全 250 件で `truncated` と `next_offset` は省略。詳細ありは 39 件で `truncated=true`、`next_offset=39`。絶対パス長などで件数は変わり得る。`internal/tools/search_find.go:95–106`、`internal/tools/pager.go` の `take` が項目の JSON サイズを数える。`docs/ja/tools.md:1532–1535` の同じになるという説明を、並べ替え規則と出力サイズによる差に分けたい。
- 別の一時ディレクトリに空ファイル `000000` から `100000` まで 100,001 件を作り、最後のファイルのみ更新時刻を Unix 時刻 1,900,000,000 に設定した。`search_find` の `sort=mtime`、`max_results=1` で全体の最新ファイルが先頭に来なかった。

Table: 更新日時順の検索 (各条件 1 回、ローカルの MCP 往復を含む)

| offset | 件数 | truncated | next_offset | 所要時間 |
|---|---:|---|---|---:|
| 0 | 1 | true | 1 | 0.73 秒 |
| 99999 | 1 | true | 省略 | 0.76 秒 |
| 100000 | 0 | true | 省略 | 0.77 秒 |

`internal/tools/search_find.go:55–56,139–176` は走査順で先に集めた 10 万件を並べ替える。上限自体は仕様に記載済みだが、最初のページでは、候補の収集を途中で止めたこととページの続きがあることを区別できない。候補の打ち切りを別のフィールドで知らせ、`next_offset` がないときは同じ条件で再試行しないよう案内する。全体の上位を求める場合は全件走査の費用を計測したうえで、上位だけを保持する方法を検討する。今回の単発値は性能保証に使えない。

### MCP ツールの規模と選択

Table: 同じ測定方法での比較 (単位はバイト)

| 構成 | 件数 (両版共通) | 2f0597a4 | 72663aa8 |
|---|---:|---:|---:|
| `--mcp` | 34 | 111,599 | 112,239 |
| `--mcp --allow-write` | 51 | 146,534 | 147,503 |
| `--mcp --tools files,search` | 15 | 47,778 | 48,008 |
| `--mcp --tools fs_read,search_grep,fs_list,search_find,fs_stat` | 8 | 28,290 | 28,463 |
| bridge と既定の接続先 | 36 | 121,100 | 121,740 |
| bridge と `--allow-write` | 53 | 156,035 | 157,004 |

`tools/list` の `result.tools` 配列を Python の `json.dumps(tools, separators=(',', ':')).encode()` で再直列化して長さを集計した。前回の最後の構成は再接続試験で測定し、今回は再接続の有無で同じサイズだった。MCP の外枠、圧縮後の転送量、エージェントが読み込むトークン数、実行精度を測った値ではない。既定から 5 ツールと常時公開 3 ツールに絞ると、この指標は約 75% 減る。既存の `--tools` とプロファイルで選択例を提供し、タスク達成率と呼び出し回数を比較してから既定値の変更を判断したい。

`--tools files,search` で `batch_call` の `preset=triage` を再試験した。`sys_get_info` のみ結果を取得でき、残り 4 件は非公開を表す項目別エラーになった。`internal/tools/batch.go:64–72,115–139` に対応する。部分エラーを維持して、開始前に必要なツール一覧を示す案がある。

### 公開資料との照合

- [MCP 2025-11-25 の ToolAnnotations とページングの定義](https://modelcontextprotocol.io/specification/2025-11-25/schema) では `readOnlyHint` は環境を変更しないことを示す注釈である。呼び出し引数や接続先のポリシーで可否が変わる処理については、この注釈だけでは説明しきれない。転送の事前確認と実行可否の区別は本リポジトリへの提案である。
- [MCP 2025-11-25 のツールの構造化結果と出力スキーマ](https://modelcontextprotocol.io/specification/2025-11-25/server/tools) では `structuredContent` を利用でき、出力スキーマを宣言した場合はそれに適合する結果を返す。機械判定用の項目を加える際は、既存のテキストを読むクライアントとスキーマ検証の両方を試験する。第 2 部のエラー コード案は独自の提案である。
- [Go 標準ライブラリの filepath.WalkDir](https://pkg.go.dev/path/filepath#WalkDir) はディレクトリの内容を読み、辞書順で走査する。`internal/fswalk/fswalk.go` は通常のルートでこれを利用する。更新日時順の検索で候補を先に制限すると、名前が後ろに来る新しいファイルが対象外になり得る。MCP の一覧用のカーソルと `search_find` 独自の結果の続きは適用範囲が異なる。

### ソースの規模

`git ls-files -z` の 1,099 ファイルを読み、NUL を含む 2 ファイルを行数の集計から除いた。空行、コメント、全 OS の実装、テスト用の補助コードも拡張子に応じて含め、バイト列の `splitlines()` で物理行を数えた。本記録と未追跡のビルド出力は含まない。

Table: 追跡ファイルの内訳

| 分類 | ファイル数 | 行数 |
|---|---:|---:|
| `_test.go` 以外の Go | 297 | 51,953 |
| `_test.go` | 360 | 60,528 |
| `docs/prompts/` の Markdown | 276 | 116,496 |
| その他の Markdown | 56 | 22,738 |
| `.sh`、`.ps1`、`.py` | 61 | 8,706 |
| その他のテキスト | 47 | 2,452 |
| NUL を含むファイル | 2 | 集計外 |

`internal/tools` にテスト以外の Go の約 42.4% が集まる。大きなファイルは `internal/bridge/bridge.go` (929 行)、`internal/channel/channel.go` (850 行)、`internal/tools/exec.go` (779 行)、`internal/transfer/target.go` (777 行)、`internal/clientproxy/target.go` (756 行)、`internal/tools/target.go` (731 行)、`internal/policy/policy.go` (722 行)、`internal/clientproxy/gateway.go` (721 行)。テスト行数はカバレッジを表さない。特に `internal/server` が別パッケージの動作も検査しているため、実装と同じディレクトリのテスト行数だけで判断しない。

Table: Go ファイルのある 37 ディレクトリの内訳

| ディレクトリ | 通常ファイル数 | 通常行数 | テスト ファイル数 | テスト行数 |
|---|---:|---:|---:|---:|
| `internal/tools` | 115 | 22034 | 101 | 14806 |
| `internal/channel` | 18 | 3876 | 20 | 4783 |
| `internal/bridge` | 15 | 3495 | 30 | 5888 |
| `internal/remotedns` | 17 | 2496 | 12 | 2386 |
| `internal/session` | 7 | 1906 | 10 | 2271 |
| `internal/proc` | 24 | 1878 | 16 | 2257 |
| `internal/clientproxy` | 3 | 1555 | 11 | 2719 |
| `internal/policy` | 6 | 1498 | 10 | 1445 |
| `internal/cli` | 4 | 1482 | 6 | 1180 |
| `internal/transfer` | 3 | 1428 | 1 | 924 |
| `internal/sshpass` | 19 | 1407 | 8 | 1190 |
| `internal/forward` | 4 | 1331 | 4 | 1358 |
| `cmd/backscratcher` | 7 | 1015 | 24 | 2670 |
| `internal/textenc` | 6 | 985 | 2 | 492 |
| `internal/jobs` | 3 | 933 | 10 | 1461 |
| `internal/routeproxy` | 2 | 584 | 4 | 719 |
| `internal/audit` | 2 | 574 | 3 | 415 |
| `internal/sessionenv` | 5 | 538 | 4 | 465 |
| `internal/ownerdir` | 3 | 410 | 5 | 428 |
| `internal/pty` | 3 | 331 | 1 | 95 |
| `internal/testutil` | 3 | 310 | 0 | 0 |
| `internal/term` | 11 | 267 | 2 | 442 |
| `internal/profile` | 1 | 245 | 1 | 187 |
| `internal/server` | 1 | 231 | 63 | 9931 |
| `internal/cmdline` | 1 | 228 | 1 | 266 |
| `internal/askpass` | 2 | 223 | 1 | 127 |
| `internal/config` | 1 | 188 | 1 | 244 |
| `internal/limit` | 1 | 166 | 1 | 100 |
| `internal/wire` | 1 | 80 | 1 | 33 |
| `internal/fswalk` | 1 | 71 | 2 | 98 |
| `internal/procfs` | 1 | 68 | 1 | 212 |
| `internal/argsb64` | 1 | 45 | 0 | 0 |
| `internal/diskfree` | 2 | 40 | 0 | 0 |
| `internal/bytesize` | 1 | 19 | 1 | 11 |
| `internal/doclinks` | 1 | 7 | 2 | 844 |
| `internal/version` | 1 | 5 | 0 | 0 |
| `internal/skilllib` | 1 | 4 | 1 | 81 |

### 検証済みの範囲と制限

Table: 再調査の検証結果

| 対象 | 状態 | 方法と環境 |
|---|---|---|
| ビルド、静的検査 | 検証済 | Oracle Linux 8.10、amd64、glibc 2.28、Go 1.27.5。`go build` と `go vet ./...` の終了コード 0 |
| Go テスト | 検証済 | 同環境。ソケットを使える環境で `go test -count=1 ./...` を実行。終了コード 0。32 パッケージでテストを実行し、5 パッケージはテスト ファイルなし |
| MCP、CLI、転送、検索、ジョブ、環境の復旧 | 検証済 | 同環境のローカル プロセスを使った上記の追加試験。問題を再現できた場合も検証済みと記載 |
| 実際の SSH 多段接続、Windows、macOS、別 CPU、実機のサービス操作 | 未検証 | 今回は対象環境で実行していない |
| レース検出、長時間負荷、全 CI、エージェント別の精度とコスト | 未検証 | 通常の Go テストおよび個別の再現試験に限定 |

評価上の制限は次のとおり。

- 今回のテストが終了コード 0 でも、再接続前の有効な ID の再利用や環境の適用結果は個別の試験で問題を再現した。
- 規模の数値は実行時コストや保守費用の直接の測定値ではない。プリセット、診断コマンド、構造化エラーの採否は未決定である。

## 第 2 部 総合評価と改善案

評点は定性的な所見であり、合否基準や測定値ではない。

### 総合評価

Table: 評価と所見

| 評価項目 | 評価 | 所見 |
|---|---|---|
| コンセプト・独自性 | A+ | SSH の標準入出力だけで多様な機能を提供できる |
| 基本機能 | A+ | ファイル操作、検索、実行、転送が充実 |
| Windows 対応 | A | 文字コード、シェル、PTY への配慮が厚い |
| 運用・保守機能 | A | ログ、プロセス、サービス、ネットワーク調査まで対応 |
| 操作制限 | A- | 既定の読み取り専用化は良い。公開ツールとの整合性に課題 |
| エージェントからの使いやすさ | B | ツール数とスキーマが大きく、選択の負担がある |
| 障害復旧 | B | 再接続機能は有用だが、状態管理に改善余地がある |
| 導入の容易さ | B | 構成の選択肢が多く、初回利用時につまずきやすい |
| ドキュメント | B+ | 網羅性は高いが、既定動作との不整合がある |
| テスト・CI | A | 広範囲に整備されている。機能を横断するテストを強化したい |

### 過剰になっている機能

#### MCP ツールの公開数

JSON サイズとエージェントが実際に消費するコンテキスト量は異なる。それでも、単純なリモート コード調査に対して、すべての管理機能やネットワーク機能を公開する必要性は低い。既存の `--tools` は優れた仕組みである。これを活用した用途別の設定を用意するとよい。

Table: 推奨するプリセット案

| プリセット案 | 用途 |
|---|---|
| `inspect` | ファイル閲覧、検索、基本情報 |
| `coding` | コード編集、差分、実行、ジョブ |
| `operations` | プロセス、サービス、ログ、ディスク |
| `network` | ネットワーク調査 |
| `all` | 現在の全機能 |

既存の設定との互換性を保ち、プリセットを選べるようにする方針を推奨する。

#### 専門機能の標準公開

以下の機能はそれぞれ有用だが、利用目的が限定されている。

Table: 専門機能の評価と公開方針の案

| 機能 | 評価 | 推奨方針 |
|---|---|---|
| `sqlite_query` | データ調査に便利 | 選択公開 |
| `data_query` | 構造化データ調査に便利 | 選択公開 |
| `archive_list`、`archive_read` | 転送量の削減に有用 | 維持 |
| `sched_list` | 運用管理向け | 管理用途で公開 |
| `reg_*` | Windows 管理向け | 管理用途で公開 |
| `container_*` | コンテナー運用向け | 管理用途で公開 |
| `net_exchange` | 特殊な通信調査向け | 選択公開 |
| `net_check` | 一般的な調査にも有用 | 維持 |

削除を急ぐ必要はない。用途ごとの公開範囲を整理するだけでも、エージェントの選択負担を減らせる。

#### プロジェクトの責務が広がっている

現在は次の領域を 1 つのリポジトリで扱っている。

- リモート MCP サーバー
- CLI クライアント
- SSH 接続補助
- ファイル転送・同期
- TCP・SOCKS5 転送
- HTTP/HTTPS プロキシ
- DNS 中継
- リモート開発環境の構築
- システム管理・障害調査

単一バイナリによる配布は大きな利点なので、維持する価値がある。機能追加を判断する基準として、次の 3 点を設けることを推奨する。

1. 標準入出力だけの接続環境で必要か。
2. 接続先の OS やシェルの違いを吸収できるか。
3. 専用ツールにすることで通信量、操作ミス、エージェントの負担を明確に減らせるか。

この基準を満たさない機能は、スキルや利用例で提供する選択肢がある。

### 不足している機能

#### 接続診断コマンド

新機能として最も推奨する。次はコマンドと診断内容の提案例である。

```bash
backscratcher doctor --profile production
```

```text
[OK]   Profile configuration
[OK]   SSH connection
[OK]   Target executable
[OK]   Protocol compatibility
[OK]   MCP initialization
[OK]   File reading
[INFO] Target is read-only
[OK]   Transfer download
[SKIP] Transfer upload
[WARN] Port forwarding unavailable
```

現在も `sys_get_info`、`tools`、`session status`、各種ログで調査できるが、原因を特定するためには利用者が構成を理解する必要がある。特に多段 SSH、Windows、コンテナーを組み合わせるプロジェクトでは、診断コマンドの価値が高い。

#### 実効権限の構造化された取得

現在の `sys_get_info.restrictions` は、制限内容を説明する文字列を返す。エージェントが条件分岐しやすい構造化情報もあると便利である。

```json
{
  "capabilities": {
    "file_read": true,
    "file_write": false,
    "command_execution": false,
    "transfer_push": false,
    "transfer_pull": true,
    "forward_local": false
  }
}
```

パスや接続先によって可否が変わる操作には、条件付きであることも表現できるようにする。これにより、利用できない操作の試行や、失敗後の不要な再試行を減らせる。

#### エラー コードの体系化

現在のエラーは人間が読むには比較的分かりやすいが、自動復旧を考えると追加の情報が欲しい。

```json
{
  "code": "TARGET_READ_ONLY",
  "message": "The target is read-only",
  "retryable": false,
  "required_option": "--allow-write"
}
```

特に以下を区別できると便利である。

- 入力不正
- ツールの非公開
- ポリシーによる拒否
- OS 非対応
- 接続の切断
- 再接続中
- タイムアウト
- 対象ファイルの変更
- 対象ジョブの消失
- 出力上限

既存のエラー文字列を維持しながら、構造化情報を追加する方法が望ましい。

#### 大規模ファイル検索の改善

`search_grep` にはすでに `cursor` が実装されており、良い設計である。一方、`internal/tools/pager.go` にあるように、一覧系の多くは `offset` による再走査を行う。大規模ディレクトリで繰り返しページを取得する場合の改善候補は次のとおり。

- `search_find` の `cursor` 対応
- `fs_manifest` の `cursor` 対応
- 走査上限と出力上限の区別
- `mtime` 順で上位件数だけを保持する処理
- 走査中に対象が変化した場合の通知

実際の性能測定を行ってから着手するのが適切である。

#### 設定に応じた batch_call の案内

`batch_call` の `triage` はよい機能だが、公開ツールが限定されている場合に改善余地がある。

Table: `--tools files,search` で実際に呼び出した結果

| 呼び出し | 結果 |
|---|---|
| `sys_get_info` | 利用可能 |
| `disk_list` | 非公開 |
| `proc_list` | 非公開 |
| `net_list_listeners` | 非公開 |
| `log_query` | 非公開 |

仕様どおりの動作だが、5 件中 4 件がエラーになる。利用可能なプリセットの案内や、実行できない項目の事前表示を追加すると使いやすくなる。

### 維持した方がよい優れた機能

機能整理をする場合でも、次の部分は積極的に維持することを推奨する。

Table: 維持を推奨する機能と理由

| 機能 | 理由 |
|---|---|
| 標準入出力だけによる接続 | プロジェクトの最大の独自性 |
| 多段 SSH | ネットワーク制約のある環境で有用 |
| 単一バイナリ | 配置と更新が容易 |
| Windows の文字コード対応 | 汎用シェル実行では吸収しにくい |
| `fs_edit` と内容の照合 | 誤った上書きを減らせる |
| `job_*` と PTY | 長時間処理や対話型 CLI に必要 |
| `transfer_push`、`transfer_pull` | 大量のデータを LLM 経由で転送する必要がない |
| `batch_call` | 多段接続での往復回数を削減できる |
| CLI セッション | MCP を登録できないエージェントにも対応 |
| 読み取り専用の既定動作 | 誤操作の抑制 |
| 監査ログ | 運用上の追跡性 |
| 接続プロファイル | 複雑な接続設定を再利用できる |

特に、ファイル操作を `exec_run` に一本化するような簡略化は推奨しない。専用ツールによる OS 差分の吸収や、構造化された結果には十分な価値がある。

### テスト・品質管理の改善

現在のテスト資産は充実している。今後は、個別機能のテストに加えて、複数の機能を組み合わせたときの整合性を重点的に確認することを推奨する。

Table: 追加テストと優先度

| 追加テスト | 優先度 |
|---|---|
| 再接続前後のジョブ ID の衝突 | 最優先 |
| 読み取り専用と bridge 公開ツールの整合性 | 高 |
| README・CLI ガイドの使用例の実行 | 高 |
| 再接続時の環境復旧失敗 | 高 |
| `--tools` と `batch_call` の組み合わせ | 中 |
| ページングと出力上限の組み合わせ | 中 |
| MCP ツール定義サイズの継続測定 | 中 |
| 大規模ディレクトリの検索性能 | 中 |
| 長時間セッションのメモリ・リソース消費 | 中 |

すでに `cmd/backscratcher/docsync_test.go` でツール名やオプション名を検査している点は良い。次の段階として、使用例が現在の既定設定で実際に動くことを検査すると効果がある。

### 推奨ロードマップ

Table: 推奨順と想定規模

| 順位 | 改善内容 | 効果 | 想定規模 |
|---:|---|---|---|
| 1 | 再接続時のジョブ ID 衝突解消 | 誤操作防止 | 小〜中 |
| 2 | 環境の再適用判定と監査記録の修正、復旧状態の可視化 | 運用信頼性 | 中 |
| 3 | 転送の事前確認と書き込み条件の明示 | 操作の確実性 | 中 |
| 4 | CLI 使用例・仕様書の修正 | 初回利用の改善 | 小 |
| 5 | 検索の打ち切り理由とページ境界の明示 | 結果の取り違え防止 | 小〜中 |
| 6 | 用途別ツール プリセット | エージェントの負担軽減 | 小〜中 |
| 7 | 接続診断コマンド | 導入・障害調査の簡略化 | 中 |
| 8 | 実効権限の構造化 | 自動操作の改善 | 中 |
| 9 | エラー コードの体系化 | 自動復旧の改善 | 中〜大 |
| 10 | 大規模検索とページング改善 | 性能向上 | 中〜大 |

### 結論

このリポジトリは、すでにリモート コーディング エージェントの基盤として十分に充実している。今後の開発方針として次の 3 点を推奨する。

1. 確実性を向上させる。再接続、ジョブ識別、公開ツール、実効権限の整合性を改善する。
2. 使いやすさを向上させる。用途別プリセットと接続診断を整備する。
3. 機能拡張を選別する。標準入出力によるリモート操作という独自性を強化できる機能に集中する。

特に、再接続時のジョブ ID 衝突は、新しい機能の開発に先立って修正する価値がある。
