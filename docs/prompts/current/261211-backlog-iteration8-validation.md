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

## PR-10 の調査 (kiro-cli、`claude-opus-5.5`)

以下は kiro-cli の報告 (英語) をそのまま残す。

### BL-182 PR-10: TestSessionLogsAndPrevious on Windows (logs_test.go:177)

### Summary

On Windows, `session stop` returns while the stopped session process still holds `NAME.log` open. The next `session start --detach` then fails to rename `NAME.log` to `NAME.log.1` with a sharing violation. `rotateLog` ignores that error, so `NAME.log` is truncated and the previous log is lost. The test then sees `no previous log of session "log1"`. The failure did not reproduce naturally (0 of 170 unmodified-timing runs). One injected 500 ms delay before the session process exits made it fail 10 of 10 times, with the same message at the same line. Judgment: **the sequence is certain, and the cause is in the implementation**. A user who runs `stop` and then `start --detach` on Windows can silently lose the previous log, even though the docs say `stop` "waits until it has [ended]".

### What I ran

Environment: WSL Linux with Go 1.27.5 (cross-compiled). Windows host: Windows 11 Pro for Workstations, 72 logical CPUs, PowerShell 5.1. Repository HEAD: 844ba64. Every Windows test process ran with `TEMP`/`TMP` pointed inside `C:\Users\tetsuo\AppData\Local\Temp\bs-kiro-pr10`, and that folder is now deleted. No test processes were left running.

| Run | Binary | Count | Load | Duration | Result |
| --- | --- | --- | --- | --- | --- |
| 1 | session.test.exe (unmodified) | 20 | none | 20 s | 20 pass |
| 2 | session.test.exe (unmodified), 4 copies in parallel | 4 x 20 = 80 | 2 x server.test.exe + 2 x bridge.test.exe (`-test.v -test.count=3`) | 24 s | 80 pass |
| 3 | probe.test.exe, `BS_PROBE_EXIT_DELAY=500ms` | 10 | none | 8 s | **10 fail**, all at `logs_test.go:177` with the CI message; rename log: 10 x `The process cannot access the file because it is being used by another process.` |
| 4 | probe.test.exe, no delay (control) | 10 | none | 10 s | 10 pass, no rename failure logged |
| 5 | probe.test.exe, no delay, 4 copies | 4 x 15 = 60 | same as run 2 | 18 s | 60 pass, no rename failure logged |
| 6 | probe on Linux (`go test`), `BS_PROBE_EXIT_DELAY=500ms` | 10 | none | 6 s | 10 pass (POSIX allows renaming an open file) |
| 7 | sharedel.exe (scratch program, Windows) | 1 | none | <1 s | Holding the file open via `os.OpenFile` makes rename fail with the sharing violation. A handle opened with `FILE_SHARE_DELETE` lets the rename succeed, and writes through the old handle land in `NAME.log.1`. |

That makes 180 Windows test runs in total (20 + 80 + 10 + 10 + 60), all within a few minutes.

Commands (paths shortened as `$W` = `C:\Users\tetsuo\AppData\Local\Temp\bs-kiro-pr10`):

```
GOOS=windows go test -c -o /mnt/c/.../bs-kiro-pr10/session.test.exe ./internal/session   # also server, bridge
powershell.exe -NoProfile -Command '& $W\session.test.exe "-test.run=^TestSessionLogsAndPrevious$" "-test.count=20" "-test.v"'
powershell.exe -NoProfile -ExecutionPolicy Bypass -File $W\load.ps1 -Copies 4 -Count 20   # Start-Process load + session copies
```

The probe was a scratch copy of the repository (since deleted). It changed only `internal/session/cmd.go`, and the diff is saved as `pr10-probe-cmd.diff`. The first change sleeps `BS_PROBE_EXIT_DELAY` in the detached child after `serve` returns, so the socket and the lock are already gone and the process exits late. That widens exactly the natural window. The second change logs the error of `os.Rename` in `rotateLog` to `BS_PROBE_RENAME_LOG`. The scratch program for run 7 is saved as `pr10-sharedel.go.txt`.

### Hypothesis and evidence

1. The parent opens the log with `os.OpenFile` (`internal/session/cmd.go:262`). On Windows that maps to `CreateFile` with share mode `FILE_SHARE_READ | FILE_SHARE_WRITE` only, without `FILE_SHARE_DELETE` (Go `src/syscall/syscall_windows.go:395`).
2. The detached child inherits that handle as stdout and stderr (`cmd.go:271`). The target grandchild inherits it as stderr too (`internal/bridge/bridge.go:172`). It stays open until each process exits.
3. `stop` returns as soon as `Dial` fails (`internal/session/session.go:210-212`). The session removes the socket and closes the listener in a deferred function inside `serve` (`internal/session/start.go:99-100`). After that, `lock.Close` runs (`start.go:64`), `serve` returns to `startMain` (`cmd.go:226`), and then the process exits. Until that exit, the process holds the log handle. `relay.Close` (`start.go:142`) waits for the target to exit, so the target is normally gone by then and the session process itself is the remaining holder.
4. The next `start --detach` calls `rotateLog` (`cmd.go:261`), and `os.Rename` fails with `ERROR_SHARING_VIOLATION`. The error is discarded (`cmd.go:238`). `O_TRUNC` then succeeds because the old handle allows `FILE_SHARE_WRITE` (`cmd.go:262`), so the session starts normally and `NAME.log.1` never appears.
5. The test runs `start("marker-two"); stop()` and then immediately `logs --previous` (`logs_test.go:174-178`). It fails at line 177 when the window from steps 3 and 4 is hit. On Linux the rename of an open file succeeds, which is why only Windows fails.

The CI failure matches this sequence. The test took 0.95 s, the same as passing runs, so nothing timed out. The second start reached `ready`, so the truncation fallback worked. Only `NAME.log.1` was missing. The CI job ran `go test -v` over all packages in the background, which plausibly delayed the session process's exit after it closed the socket.

Windows Defender or the indexer opening the file is an alternative explanation that I cannot rule out. It is less likely: those scanners normally open with `FILE_SHARE_DELETE`, and the probe showed that the self-held handle is enough to produce the exact symptom.

### Judgment (design 6.2)

The failure was **not reproduced naturally** (0 of 170 runs without the delay), but the failure sequence follows from code reading and **was confirmed by a test with an injected wait** (10 of 10 failures, with the identical message, and the rename error logged as a sharing violation). By the table, that makes the **sequence certain**.

The problem sits in the implementation, not in the test's waits. The test relies on documented behavior: `stop` "asks the session to end and waits until it has" (docs/en/client.md:195, docs/en/cli-without-mcp.md:171). The next start should then keep the previous log (docs/en/cli-without-mcp.md:75, `.agents/skills/backscratcher-cli/SKILL.md:32`). On Windows, a user's normal `stop` followed by `start --detach` can lose `NAME.log.1`, and the cause is the implementation's own still-exiting process. The documented "if the rename fails, NAME.log is truncated" fallback was meant for exceptional failures, not this routine case.

### Proposed fix (not implemented)

Primary fix (implementation): on Windows, open the detached log with `FILE_SHARE_DELETE`. In `startBackground`, replace `os.OpenFile` (`cmd.go:262`) with a Windows helper that calls `windows.CreateFile(path, GENERIC_WRITE, FILE_SHARE_READ|FILE_SHARE_WRITE|FILE_SHARE_DELETE, sa, CREATE_ALWAYS, FILE_ATTRIBUTE_NORMAL, 0)` and wraps the handle with `os.NewFile`. The helper belongs in `os_windows.go`, and `os_unix.go` keeps `os.OpenFile`. Reasons:

- Run 7 showed that the rename then succeeds while the handle is open. Late writes from the old process go to `NAME.log.1`, which is the POSIX behavior the tests and docs already assume.
- It covers every process that inherited the handle, including the target grandchild and any process that outlives `stop`. A fix that only waits in `stop` would not cover those.
- The change is small, Windows-only, and keeps the mode/owner rules unchanged (the file is still created new in the owner-only session directory).
- Open question: the replaced `NAME.log.1` might be open elsewhere, for example by a concurrent `session logs`. The logs reader uses `os.Open` without share-delete, so the rename could still fail in that rare case. Opening the reader with `FILE_SHARE_DELETE` as well would close that gap.

Optional second fix (implementation, matches the docs' wording): make `stop` wait until the session process has exited, not only until the socket refuses connections. For example, `stop` could take the PID from the state or the control acknowledgement and, on Windows, wait on an `OpenProcess(SYNCHRONIZE)` handle (or poll on Unix) until the process ends or the timeout expires. This makes "waits until it has" true on every OS. On its own it does not cover handles held by grandchildren.

Test side: changing the test alone, for example by retrying `logs --previous` or sleeping after `stop`, would hide a real user-visible loss and is not recommended. After the fix, the probe approach would make a deterministic regression test. A test-only hook (for example an environment variable that the `TestMain` child path reads) could delay the detached child's exit after `serve` returns, and `TestSessionLogsAndPrevious` would still have to find `NAME.log.1` on Windows. It would also help if the test's failure message listed the directory entries and the content of `NAME.log`, so the next failure separates a failed rename from other causes.

### Scratch files

`pr10-report.md` (this report), `pr10-probe-cmd.diff` (the probe changes), and `pr10-sharedel.go.txt` (the share-mode check). No tracked files were edited, and nothing was committed or pushed.

## PR-12 の調査 (kiro-cli、`claude-opus-5.5`)

以下は kiro-cli の報告 (英語) をそのまま残す。

### BL-182 PR-12: TestSignalGroupTerminatesDescendants intermittent failure

### Conclusion

The cause is in the test, not in SignalGroup/KillTree. The test decides which processes count as descendants, and whether they are still running, by process ID alone. It does not use the creation-time check that KillTree applies. Two sequences produce the CI message `descendants [...] still running`, and I reproduced both with injected tests:

1. **Stale parent ID (most likely).** `childrenOf` (signal_windows_test.go:15-30) accepts any process whose `ParentProcessID` equals the root PID. Windows keeps the parent ID of a process after its parent exits. If cmd.exe reuses the PID of a dead process that still has a running child, `childrenOf` returns that unrelated child. KillTree skips it on purpose because it started before the root (proc_windows.go:92-93, 198). The process keeps running, and the test fails after 5 s.
2. **PID reuse in `alive`.** `alive` (signal_windows_test.go:32-40) opens the PID again on every poll. The test keeps no handle to the children, so each PID is freed when its process exits. A new process that gets the same PID and runs for the rest of the 5 s window looks like a survivor.

Judgment (design 6.2): **sequence is certain**. The failure did not occur naturally in 150 runs under load. Code reading gives the sequence, and injected tests that force the PID reuse confirmed it. The cause is the test's assumption that a PID identifies one process. The implementation behaves as documented. I cannot tell which of the two sequences happened in the CI run because the CI log records only the PIDs. Both are fixed the same way.

### Code evidence

- signal_windows_test.go:15-30 `childrenOf`: filters only on `e.ParentProcessID == pid`, with no creation-time check.
- signal_windows_test.go:47-52: the loop breaks on the first non-empty result. An unrelated child is therefore picked up immediately, possibly before ping has started.
- signal_windows_test.go:32-40 `alive`: `OpenProcess(SYNCHRONIZE, pid)` on each poll. Nothing holds a handle that would keep the PID reserved.
- signal_windows_test.go:62-74: fails if any listed PID is "alive" at every poll for 5 s. The message prints all kids, not only the ones still running.
- proc_windows.go:92-93 and 166-209 `killDescendants`: a child is terminated only if `created >= killed[parent]`. This intentionally skips a process whose parent ID was reused, so the implementation and the test disagree about which processes are descendants.
- CI log (pr12-ci.log:478-480): test time 5.09s. The kill and Wait were immediate, then the full 5 s poll expired. The PIDs 728 and 856 are low numbers. On the 4-vCPU runner, many test processes were being started and stopped in parallel (load loop, CONPTY loop), which makes fast PID reuse likely.

### Hypotheses from the task

| Hypothesis | Result |
| --- | --- |
| PID reuse makes alive() report an unrelated process | Possible. Reproduced by injection (TestInjectPIDReuse: after 416 starts a new ping got a killed child's PID, and `alive` returned true). |
| A descendant (for example conhost) not in the job/group | Not supported. KillTree follows any child created after its parent; conhost started by cmd meets that condition. A related cause was found instead: an unrelated process that the test wrongly counts as a descendant (stale parent ID). No conhost appeared locally because the test binary had a console. Whether the CI test binary had a console (that is, whether one of 728/856 was conhost) is unverified. |
| Kill takes longer than 5 s under load | Unlikely. Under load, 147/150 runs saw all children gone on the first poll, and the slowest took 0.53 s. |

### What I ran

Windows host: Windows NT 10.0.26300, 36 logical CPUs, PowerShell 5.1. Binaries were cross-compiled with go1.27.5 (`GOOS=windows go test -c`) into `C:\Users\tetsuo\AppData\Local\Temp\bs-kiro-pr12`. Diagnostic tests were added only to a scratch copy of the repository, never to the tracked tree. Copy of the file: `pr12-diag_windows_test.go.txt`.

| Run | Count | Duration | Result |
| --- | --- | --- | --- |
| `proc.test.exe -test.run=^TestSignalGroupTerminatesDescendants$ -test.count=20`, no load | 20 | 2.3 s | 20 PASS (0.06-0.21 s each) |
| `procdiag.test.exe` TestInjectStaleParent + TestInjectPIDReuse, first build | 2 | 17 s | Orphan setup failed (cmd quoting bug in my helper); PID reuse not reached in 300 starts (SKIP) |
| Same, fixed helper, 2000-start cap | 2 | 17.5 s | **TestInjectStaleParent**: orphan PING 22140, parent 27680 dead. On attempt 325, cmd.exe got PID 27680. The original test body found kids [22140 (orphan), 53960 (real ping)] and failed with "descendants still running". **TestInjectPIDReuse**: on attempt 416, a new ping got a killed child's PID 55472, and `alive(55472)=true`. |
| `procdiag.test.exe -test.run=^TestDiagSignalGroup$ -test.count=150` under load (2x server.test.exe + 2x tools.test.exe in parallel) | 150 | 85 s | 150 PASS. Every run had kids=1 (PING), stale=0, no reuse. Children were gone at the first poll in 147 runs; the other 3 took about 0.52 s. |

Totals: 174 test runs, about 2.5 minutes of Windows time.

The load binaries ran with a UNC working directory inherited from WSL. Some of their own tests failed on that (TestSessionEnv*, TestOverviewListsEveryTool, `UNC パスはサポートされません`). This affects only their output; they still added CPU and process-creation load. The natural failure did not occur. This host has PIDs in the tens of thousands, while the CI runner showed low PIDs (728/856), so PID reuse is less frequent here than on CI.

Cleanup: deleted `C:\...\Temp\bs-kiro-pr12` and the scratch repository copy. No tracked files were changed (`git status` is clean). The `bs-kiro-pr10` folder that existed at the start was already gone by then; I did not touch it.

### Proposed fix (test only, not implemented)

In signal_windows_test.go:

1. When collecting kids, open each candidate with `SYNCHRONIZE|PROCESS_QUERY_LIMITED_INFORMATION`. Keep the candidate only if its creation time is not earlier than the root's, using the same rule as KillTree (`creationTime`, proc_windows.go:158). Get the root's creation time from a handle opened right after `cmd.Start()`. Keep the handles open until the end of the test.
2. After SignalGroup and `cmd.Wait()`, wait on the held handles (`WaitForSingleObject(h, 5000)` or `WaitForMultipleObjects`) instead of calling `alive(pid)`. An open handle keeps the PID from being reused, and it reports the exit of that exact process.
3. Optional, to keep the test meaningful: keep polling until a `PING.EXE` child is found, not just any child. Print only the children that are still running in the failure message.

Reasoning: both failure sequences come from treating a PID as a stable identity. Holding handles and applying the creation-time rule removes that assumption, matches the implementation's own definition of a descendant, and needs no longer timeout. Extending the 5 s wait would not help, because the unrelated process can run longer than any timeout. No implementation change is needed; KillTree's skipping of the older process is the documented behavior (proc_windows.go:92-93).
