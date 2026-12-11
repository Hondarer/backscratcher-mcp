<!--
生成元: agree-before-implement スキル
文書種別: 検証記録 (validation)
最終更新日時: 2026-12-12 07:57:29 JST
最終更新エージェント: claude code (session_01KJc53SsDsrYvmcDR4RiTwy)
稼働 OS: Linux (WSL)
上流文書: 261211-backlog-iteration8-overview.md (全体管理文書)、261211-backlog-iteration8-design.md (最終仕様)。削除されている場合があります。
再開手順: このファイルを開いたエージェントは、作業の前に agree-before-implement スキルを読み込んでください。上流文書の全体管理文書の再開手順に従ってください。
-->

# 261211 残課題対策 8 検証記録

ファイル名: `261211-backlog-iteration8-validation.md`

## BL-182 の Linux の 3 件の調査 (2026-12-12、codex `gpt-6.3-astra` xhigh の調査をまとめ役が確認)

順序を制御した再現には、作業ツリーの外の一時の Go のオーバーレイを使うスクリプト (リポジトリには入れない) を使った。


`261211-backlog-iteration8-design.md` 第 6 章の PR-05〜PR-07 が対象。実装、既存のテスト、利用者向け仕様は変更していない。判定は 6.2 節による。

### 実行条件

- 手元は `4106a5f`、WSL2 (Linux 6.18.58.1-microsoft-standard-WSL2、Oracle Linux 8.10、amd64、glibc 2.28)、Go 1.27.5。論理 CPU 72 個のうち `taskset -c 0,1` で 2 個に固定し、`-race -cpu 1,2,4` で各テストを単独で順に実行。回数は対象のサブテスト単位で、親を重複して数えない。
- CI は各 run の `gh run view <run> --log-failed` と `--log` の Ubuntu ジョブ全体を照合。3 件とも Ubuntu 26.04.1、amd64、Go 1.27.4。通常のテストの後の `make test-race` で該当する 1 パッケージだけが失敗。データ競合の報告はない。CI のログだけでは goroutine の順序やファイルごとの内容までは分からない。
- 繰り返しと、順序や時計を制御した再現実験を分けて集計した。以前の負荷なしの回数は含めない。

### 結果

| 対象 | 負荷のみ (失敗 / 回数) | 再現条件あり (失敗 / 回数) | 対照 (失敗 / 回数) | 判定 |
| --- | --- | --- | --- | --- |
| PR-05 `internal/channel` | 0 / 975 | 6 / 6 | 0 / 3 | 実装の問題 |
| PR-06 `internal/server` | 0 / 975 | 6 / 6 | 0 / 3 | テストの問題 |
| PR-07 `internal/forward` | 1 / 975 | 3 / 3 | 0 / 3 | 実装の問題 |

Table: BL-182 の調査結果

- PR-05 と PR-07 は接続先の `Abort` を `stop` の直後で止め、逆方向の `Close` が同じストリームの終了フレームを確保するまで待たせた。テストから `Close` を追加したり、送るコードを変えたりしていない。PR-05 は診断出力を変えた 2 組で各 3 回。対照では通常の `Close` の方を止めた。再現時の終了フレームのエラーは空、対照では `aborted` だった。
- PR-06 は `audit.Open` の確認と最初の書き込みの間に日付が変わるようにした。未変更のテストバイナリー (`go test -race -c -o <一時ディレクトリ>/server.test ./internal/server`) で、`zic` で作った固定オフセットのタイムゾーンをプロセスの `TZ` だけに指定し、現地の午前 0 時の約 0.65 秒前に起動して 3 回。別に操作ログの時計だけを差し替えて 3 回。いずれも前日分は 0 バイト、翌日分に失敗の記録あり。対照では同じ日に書き込み、検査したファイルに失敗の記録があった。
- PR-07 は順序を制御しない繰り返しでも、639 回目 (GOMAXPROCS が 2) に 1 回再現した。両方向とも 100000 バイト、111 ミリ秒で、終了理由だけが `closed by peer` だった。

### PR-05 中継でリセットが正常終了に変わる

[run 48180154912](https://github.com/Hondarer/backscratcher-mcp/actions/runs/48180154912) の `TestRelayPassesResetToStream`。TCP 側が `partial` を書き込み、`SetLinger(0)` で閉じる。受け手の `io.ReadAll` はデータの後に `ErrAborted` を期待するが、エラーが nil になった (`internal/channel/abort_test.go:197-215`)。

1. `internal/channel/relay.go:92-116` の片方向が TCP リセットを検出し、ストリームを `Abort` する。`internal/channel/stream.go:361-369` は終了フレームの送信側を決める前に `stop` を呼ぶ。
2. `stop` は `appR` を閉じる (`stream.go:141-153`)。逆方向のコピーが `io.ErrClosedPipe` で起きる。`relay.go:98-105,223-225` はこれを強制切断と判定せず、通常の `Close` を呼ぶ。`stop` の `sync.Once` は、その後の `closeSent.CompareAndSwap` まで保護しない。
3. 通常の `Close` が先に `closeSent` を設定すると、エラーが空の `close` が 1 件届く。後からの `Abort` は送れない。相手は `aborted=false` とし、残りのデータの後に EOF を返す (`stream.go:471-490,183-216,274-284`)。`io.ReadAll` は EOF を nil にする。

### PR-06 起動時の失敗の操作ログ

[run 48191360967](https://github.com/Hondarer/backscratcher-mcp/actions/runs/48191360967) の `TestStartupInitFailureAndRecovery/env_init`。失敗時に表示したファイルは空。UTC の日付が変わる時刻を含む実行で、サーバーパッケージの所要時間は 132.801 秒、結果の出力は 00:01:19 UTC。サブテスト単独の開始時刻はログにない。

- `internal/server/session_env_startup_test.go:40-55` がサーバーの開始前に操作ログを開く。`internal/audit/audit.go:38-56` は書き込みの確認で当日分を作る。各レコードは書く時点の日付でファイルを選ぶ (`audit.go:116-132`、`docs/ja/reference.md:327`)。
- 最初の書き込みの前に日付が変わると、前日分は空で、失敗記録は翌日分に入る。`internal/tools/env.go:256-259,390-393` は初期化完了を知らせる前に記録する。`internal/server/server.go:144-150` も停止時に初期化の終了を待つ。
- `internal/testutil/testutil.go:148-154` は glob の先頭のファイルだけを選ぶ。`session_env_startup_test.go:82-89,201-204` は空の前日分を検査する。待ち時間を延ばしても選ぶファイルは変わらない。
- 修正案は、専用の一時ディレクトリで基準名に一致する日別ファイルをすべて読む共通ヘルパーを用意し、同一の JSON 行で `msg=session_env_init`、`source=startup`、`result=failed`、`reason=exit_code` を照合する。日付をまたぐ回帰テストを加える。

### PR-07 リモート転送の終了理由

[run 48427860780](https://github.com/Hondarer/backscratcher-mcp/actions/runs/48427860780) の `TestConnectionsAndClosedEvents/remote/connection_reset`。接続 5 は双方向とも 100000 バイト、119 ミリ秒。転送量は期待どおりで、終了理由が `closed by peer` になった (`internal/forward/connections_test.go:80-86,109-125`)。

- リモート転送では接続先が TCP 接続とストリームを中継する (`internal/forward/target.go:170-185`、`internal/forward/spec.go:164-165`)。TCP リセットを検出した側の戻り値はイベントに使わない。
- PR-05 と同じ順序で通常の終了フレームが届くと、bridge の中継は EOF を半クローズとして伝え、エコー先も正常に閉じる (`internal/channel/relay.go:106-139`、`internal/forward/forward_test.go:141-159`)。`internal/forward/bridge.go:457-459,310-331` は bridge 側の中継の結果を記録する。`docs/ja/port-forward.md:176-177,210` で定めた強制切断の伝達と終了理由に反する。

### PR-05 と PR-07 の修正案と確認事項

`stream.close` で `stop` が逆方向を起こす前に、送る側を原子的に決める。どの呼び出しも停止処理を待ち、最初に `closeSent` を設定した側だけが停止後に指定のエラーコードでフレームを送る。先に始まった `Abort` が自ら起こした `Close` に負けないことを確認する回帰テストを追加する。正常終了、半クローズ、データの排出、終了フレームが 1 件であることも確認する。

利用者に見えるストリーム終端と転送の終了理由が変わるため、実装変更前に 6.2 節の Q で確認する。修正後の繰り返しと CI は今回の調査範囲外。

### 再現手順

リポジトリのルートで次のコマンドを個別に順に実行する。サーバーの 963 回分だけ、環境書き出し役を含む各プロセスの終了時にレース検出器が待つ時間を省いた。

```sh
export PATH=/home/user/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.4.linux-amd64/bin:$HOME/go/bin:$PATH GOTOOLCHAIN=go1.27.5
taskset -c 0,1 go test -race -cpu 1,2,4 -count=325 -timeout=28m -v -run '^TestRelayPassesResetToStream$' ./internal/channel
taskset -c 0,1 go test -race -cpu 1,2,4 -count=4 -timeout=27m -v -run '^TestStartupInitFailureAndRecovery$/^env_init$' ./internal/server
GORACE=atexit_sleep_ms=0 taskset -c 0,1 go test -race -cpu 1,2,4 -count=321 -timeout=27m -v -run '^TestStartupInitFailureAndRecovery$/^env_init$' ./internal/server
taskset -c 0,1 go test -race -cpu 1,2,4 -count=325 -timeout=28m -v -run '^TestConnectionsAndClosedEvents$/^remote$/^connection_reset$' ./internal/forward
```

再現用の `scripts/bl-182-repro.py` は `go test -overlay` で一時的に順序か時計を制御し、元のテストの検査をそのまま使う。各コマンドは `-race -cpu=1,2,4 -count=1` で 3 回実行し、再現時は元のテストの失敗で終了コードが 1 になる。対照は `--control` を付けて実行する。

```sh
taskset -c 0,1 python3 scripts/bl-182-repro.py channel
taskset -c 0,1 python3 scripts/bl-182-repro.py server
taskset -c 0,1 python3 scripts/bl-182-repro.py forward
```
