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

## レビューの補助 (kiro-cli、`claude-opus-5.5`)

以下は kiro-cli の報告 (英語) をそのまま残す。

### PR #250

#### Review of PR #250 (BL-179 PR-03: `delete` for transfer_push / transfer_pull)

Go is not installed in this environment, so the tests were not run. The findings below come from reading the code.

##### Findings

###### 1. blocker: case-insensitive destinations delete the file that was just transferred

- Where: internal/bridge/transfer_delete.go:21-22 (`keep` uses an exact `source[p]` lookup), together with the case-sensitive maps in transfer.go push (`remote[f.rel]`) and pull (`hashLocal(target)` opens the file without regard to case).
- Problem: the source set and the destination listing are compared as exact strings. On a destination file system that ignores case (Windows NTFS, default macOS APFS), or ignores Unicode normalization (APFS, NFC vs NFD), the same file can appear under two spellings. The transfer writes the source spelling, then delete removes the destination spelling, which is the same file.
- Failing scenario (pull to Windows or macOS): the remote has `docs/Readme.md` and the local destination has `docs/README.md` with identical content. `hashLocal(dest/docs/Readme.md)` opens README.md and reports `unchanged`. `localTree` lists `docs/README.md`, which is not in `source`, so the plan removes it and `os.Remove` deletes the only copy. The output shows `unchanged` and `deleted` with `failed: 0`. Push to a Windows target fails the same way: the file is `sent` through `fs_move` onto README.md, then `fs_remove .../README.md` deletes it.
- Fix: before removing, compare the planned path against the source set case-folded and NFC-normalized, and keep any entry that matches (keeping is safe on every OS). For pull you can also `os.SameFile` the planned entry against the source's local path. Add a test with names that differ only by case, and run it on windows-latest and macOS.

###### 2. should-fix: a skipped source link or special file protects only its own name, so the matching destination directory is emptied

- Where: internal/bridge/transfer_delete.go:20-48 (`deletePlan`), together with transfer_links.go:48 and :76 (an absolute or outside-root link is `skipped` before the destination is examined, so it never counts in `failed`).
- Problem: the docs say "source entries reported as skipped count as present". The code keeps the entry `p` but still deletes everything below `p` at the destination, because `source["p/x"]` is false.
- Failing scenario: the source has `www/shared -> /srv/shared` (absolute, so `skipped`). The destination has a real directory `www/shared/` holding uploads. `transfer_push` with `delete: true` keeps `www/shared` and deletes every file below it, with `failed: 0`. The same happens on pull for a remote absolute link, and on push for a source FIFO or socket whose name is a directory at the destination.
- Fix: when a source entry is not a directory (a file, a link, a skipped entry), keep the whole destination subtree under that path. Alternatively, treat "the source has a non-directory where the destination has a directory" as a failure that blocks the delete. Add a test for each case.

###### 3. should-fix: the `skipped` reason row and the deletion rows can be cut off by the 500-row limit

- Where: internal/bridge/transfer_delete.go:63 (the reason row is appended last), internal/bridge/transfer.go:235-243 (`finish` drops `unchanged` rows, then cuts to `maxListed`).
- Problem: the one row that explains why nothing was deleted is the last row added. Rows after the first 500 that are not `unchanged` are dropped.
- Failing scenario: push 600 new files, one of which fails. `files` holds 600 `sent` rows, 1 `error` row and the `.` `skipped` row. `finish` keeps the first 500, so the agent sees `deleted: 0` and `truncated: true` and no reason. The `error` row is lost too. Likewise, a 700-entry `would-delete` dry run shows only part of the plan, so "check the plan with dry_run" is not possible as the docs advise.
- Fix: on truncation, drop `sent`, `unchanged` and `would-send` rows before `skipped`, `error`, `deleted` and `would-delete` rows, or put the root reason row first. Alternatively, return the reason in its own output field. Add a test with more than 500 rows.

###### 4. should-fix: pull with a local destination that is a symlink or junction to a directory deletes nothing, without saying so

- Where: internal/bridge/transfer_delete.go:98 (`filepath.WalkDir(root, ...)`).
- Problem: `pull` follows a linked `local_path`, because `os.Stat(dest)` resolves it and the files are written through it. `filepath.WalkDir` does not descend a linked root, so `localTree` returns no entries. The repository's `fswalk.Walk` exists for this case and is used by `localFiles` and `fs_manifest`. Push, by contrast, does delete through a linked remote root, because `fs_manifest` follows it.
- Failing scenario: `local_path` is `/var/www/current -> releases/42` and the remote no longer has `old.js`. The pull reports `deleted: 0` with no `skipped` row, and `old.js` stays.
- Fix: use `fswalk.Walk(root, ...)` in `localTree`. Add a test with a linked destination root, which `testutil.LinkDir` makes as a junction on Windows.

###### 5. should-fix: on pull, remote special files are not in the source set, so their local counterparts are deleted

- Where: internal/tools/search.go:784 (`default: return nil` in `fsManifest` drops FIFOs, sockets, devices and Windows junctions without counting them), together with transfer.go:766-776 (`sourceSet` is built from `m.Files`, `m.Dirs` and `m.Links` only).
- Problem: on push, local special files become `skipped` rows and stay in the source set. On pull, the remote reports nothing for them, so the counterpart at the local destination looks extra. On push to a Windows target, a junction that exists only at the destination is invisible, so its parent directory is planned for deletion and fails as "non-empty". That gives an `error` row and `failed` 1, while pull deletes local junctions.
- Failing scenario: a Windows remote has `app/current` as a junction, and the local destination has an `app/current/` directory from an earlier manual copy. A pull with `delete` deletes every file under `app/current/`. This also contradicts the docs, which say skipped source entries count as present.
- Fix: count the entries that `fs_manifest` omits in `skipped`, which blocks the delete, or list them in a separate output field, and add them to the source set. Document the junction behavior of push and pull.

###### 6. should-fix: missing tests the spec requires (section 3.6), and untested error paths

- Where: internal/bridge/transfer_delete_test.go.
- Missing tests:
  - "transfer_pull deletion does not delete outside --transfer-allow-path". `TestTransferDeleteLinks` (line 130) sets a policy, but every removal there passes the check. The `CheckWrite` failure branch at transfer_delete.go:139 never runs, and no test asserts an `error` row from it.
  - A removal that fails. For example, a fake `fs_remove` error on push, or a non-empty directory left behind by an invisible entry. Such a failure should give an `error` row that counts toward `failed`, with `deleted` unchanged.
  - The local-walk failure on pull (the `localTree` error branch, "手元の走査の誤り"). `TestTransferDeleteIncompleteListing` (line 183) only makes the remote side unreadable.
  - Windows junctions below the destination, and the cases in findings 1 to 4.
- Fix: add these cases. The `CheckWrite` failure can be reached with a policy that allows only `dst/sub` while a top-level entry is planned, or by swapping a directory for a link before removal using a hook.

###### 7. should-fix: on push, links whose target is outside the target's --allow-path cannot be deleted, and the docs do not say so

- Where: internal/bridge/transfer_delete.go:154, together with internal/tools/policy.go:223 (`fs_remove` checks `CheckWrite(path)`, and `resolveExisting` follows the link).
- Problem: pull checks the parent directory so that a link can be removed whatever it points to. Push calls `fs_remove`, whose policy check resolves the link, so on a target started with `--allow-path /srv/www`, removing `www/outlink -> /etc` fails. The row is `error` and counts toward `failed`. The PR's test passes only because the in-memory target has no `--allow-path`.
- Fix: document this asymmetry in docs/ja/client.md, docs/en/client.md and help/transfer.md, or make `fs_remove` check the parent directory for a link, which is a separate change. Add a push test with a restricted target policy.

###### 8. nit: implementation deviates from the agreed spec without a record

- Where: internal/bridge/transfer_delete.go:139 and transfer.go:1091-1093.
- Problem: spec 3.2 says "削除する各パスに CheckWrite". The code checks the parent directory. That choice is deliberate and documented, but it differs from the spec. Spec 3.3 and 3.6 say a `truncated` manifest gives a reason row, and the code fails the whole transfer instead. The docs match the code.
- Fix: record both decisions in the design or backlog record under docs/prompts/current/.

###### 9. nit: a racing ErrNotExist is taken to mean "the destination does not exist"

- Where: internal/bridge/transfer_delete.go:128.
- Problem: if the first child that `WalkDir` visits disappears during the walk, `err` is `ErrNotExist` and no entries have been collected yet. `pullDelete` then returns nil silently instead of blocking the delete.
- Fix: check `os.Lstat(dest)` for `ErrNotExist` explicitly, or apply this branch only when `in.DryRun` is set.

###### 10. nit: `deleteEntries(..., dryRun bool, ...)` violates the design rule against bool flag arguments

- Where: internal/bridge/transfer_delete.go:61.
- Problem: docs/ja/development.md says "動作を切り替える bool 引数は追加せず". `pushDirs` has the same pattern, but this PR adds a new one.
- Fix: pass `remove` as nil for a dry run, or split the function.

###### 11. nit: the reason text "1 entries failed" is ungrammatical

- Where: internal/bridge/transfer_delete.go:54.
- Fix: use "1 entry failed" for a count of 1 (or "failed entries: %d"), and update the test.

###### 12. nit: pull walks the whole of each excluded directory

- Where: internal/bridge/transfer_delete.go:97-121.
- Problem: `localTree` walks excluded trees such as `node_modules` in full, only for `deletePlan` to keep every entry in them.
- Fix: return `fs.SkipDir` for an excluded directory, and keep the directory itself.

The docs in docs/ja/client.md and docs/en/client.md mirror each other and match the code, except for the gaps noted in findings 2, 5 and 7. help/transfer.md includes the `dry_run` example the spec requires.

Verdict: fix first

### PR #251

#### PR #251 review (docs: vscode-remote-ssh, BL-180 M-02/M-03, BL-186)

The PR changes only `docs/ja/vscode-remote-ssh.md` and `docs/en/vscode-remote-ssh.md`. The two languages mirror each other line by line, and the verified-scope rows use the right status words with no dates. The quoted `status.sh` output (`agent host supervisor: code-<C> (pid ...) runs: ...` and `agent host of code-<C> runs Stable-<A>, not its own commit`) matches `scripts/linux/status.sh:69,71`. The rows agree with the run records in `261211-backlog-iteration8-overview.md` (08:24, 09:08 to 09:20, 10:40).

##### Findings

###### 1. should-fix: `SKILL.md` still gives the agent a fix that does not work for the Agents window

- **Where:** `.agents/skills/backscratcher-vscode-remote-ssh/SKILL.md:92` (not changed by the PR).
- **Problem:** Step 4 tells the agent that, when another `ssh.exe` comes first on `PATH`, the fix is to set `"remote.SSH.path": "C:\\Windows\\System32\\OpenSSH\\ssh.exe"`. The new doc bullet (`docs/*/vscode-remote-ssh.md:108`) says the Agents window does not use `remote.SSH.path`. AGENTS.md applies the documentation policy to every `SKILL.md`, and the skill is what the agent actually follows.
- **Failing scenario:** A user on a machine with Git for Windows' `ssh.exe` first on `PATH` connects from the Agents window and gets `getaddrinfo ENOTFOUND backscratcher-vscode-NAME`. The agent follows `SKILL.md`, sets `remote.SSH.path`, and the connection still fails.
- **Fix:** Add one sentence to step 4 of `SKILL.md`: the Agents window ignores `remote.SSH.path` and resolves the host with the first `ssh` on `PATH`. The fix is to put the Host block, with absolute key and known_hosts paths, into that `ssh`'s config, or to change the `PATH` order.

###### 2. should-fix: the Agents-window constraint is missing from `## 制限` / `## Limitations`

- **Where:** `docs/ja/vscode-remote-ssh.md:317`, `docs/en/vscode-remote-ssh.md:317`.
- **Problem:** Design 7.5 (Q-028 A) asks for the procedure, the **limitation**, and the verified-scope rows. The PR adds the procedure bullet and the row but no limitation. Two items are missing:
  - The Agents window does not honor `remote.SSH.path`.
  - Agents-window connections on macOS and Linux clients, and with Windows OpenSSH first on `PATH`, were not checked. These have no Unverified row either.
- **Failing scenario:** A reader who checks only the Limitations section assumes the `remote.SSH.path` workaround covers every VS Code connection path. Separately, the bullet's "(`~/.ssh/config` on other OSes)" is read as verified behavior. The records show it was inferred from `sharedProcessMain.js` on Windows only.
- **Fix:** Add a Limitations bullet (ja first, then en) saying the Agents window uses the first `ssh` on `PATH` and its config, not `remote.SSH.path`. Add an Unverified row for the Agents window on non-Windows clients.

###### 3. should-fix: "VS Code の更新" step 2 states Windows-user-installer behavior as general behavior

- **Where:** `docs/ja/vscode-remote-ssh.md:188`, `docs/en/vscode-remote-ssh.md:188`.
- **Problem:** The new sentence says that with `update.mode` set to `none`, a downloaded update waiting to be applied "is cancelled as soon as the setting changes". The only verification is VS Code 1.149.0, user installer, Windows 11 (row at line 277). The records show the mechanism is Windows-specific. The Inno Setup background installer waits for the app to exit, and the setting change drops a cancel flag ("Cancel file detected, aborting background update."). The macOS (Squirrel) update path and the Windows system installer were not checked.
- **Failing scenario:** A macOS user with an update already downloaded sets `update.mode` to `none` and, trusting step 2, closes all windows. VS Code may still update to a version that has no placed server on an offline target, and the next connection fails. This outcome is not established either way.
- **Fix:** Qualify the sentence, for example: "On Windows (user installer), setting `update.mode` to `none` cancels ...". Add an Unverified row for macOS and the system installer, or mention them in Limitations.

###### 4. nit: the stated reason for absolute `IdentityFile` paths is inaccurate

- **Where:** `docs/ja/vscode-remote-ssh.md:108`, `docs/en/vscode-remote-ssh.md:108`.
- **Problem:** The bullet says to write `IdentityFile` and `UserKnownHostsFile` as absolute paths "because `~` expands to that `ssh`'s `HOME`". The Q-028 record says VS Code expands `IdentityFile`'s `~` itself with `%USERPROFILE%` and that it worked. Only `UserKnownHostsFile ~/...` failed (`StrictHostKeyChecking yes`).
- **Effect:** The advice is safe, so nothing breaks, but the reason given is wrong for `IdentityFile`.
- **Fix:** Either say "`~` in `UserKnownHostsFile` expands to that `ssh`'s `HOME`; write both as absolute paths to be safe", or keep the advice and drop the causal clause for `IdentityFile`.

###### 5. nit: the bullet does not say how to find "the first `ssh` on `PATH`"

- **Where:** `docs/*/vscode-remote-ssh.md:108`.
- **Problem:** The bullet tells the reader to check the order on `PATH` but gives no command. Also, VS Code started from the Start menu can have a different `PATH` from a PowerShell session whose profile changes `PATH`.
- **Fix:** Add `where.exe ssh` (or `Get-Command ssh -All`) and note that the `PATH` that matters is the one VS Code was started with.

###### 6. nit: some verified-scope rows lack environment details

- **Where:** `docs/*/vscode-remote-ssh.md:298` and `:299`.
- **Problem:** The template asks for the environment (OS, CPU, product versions) in the Method and environment column.
  - The Agents-window row (299) does not name the target (Oracle Linux 9.8 container, Podman, OpenSSH 9.9p1).
  - The Agents-window row also omits the client-side `ssh` version (Git for Windows OpenSSH 10.6).
  - The version-mismatch row (298) omits the CPU (x64).
- **Fix:** Add these details to the two rows.

##### Verdict

fix first. Findings 1 to 3 are small documentation edits (`SKILL.md` step 4, a Limitations bullet with Unverified rows, and scoping step 2 to Windows).

### PR #252

#### PR #252 review (PR-10, BL-182 `TestSessionLogsAndPrevious` on Windows)

Scope read: the diff, `internal/session/{cmd.go,session.go,start.go,os_*.go,logs_test.go,session_test.go}`, `internal/proc/alive_*.go`, Go 1.27.5 `syscall.Open` and `os.Rename` on Windows, `docs/{ja,en}/cli-without-mcp.md` and `client.md`, and design sections 6.2 to 6.5. No blockers. The fix matches the investigation, and the regression test reproduces the failure on Windows (it fails without the fix). The handle is non-inheritable (`sa == nil`), which matches `os.OpenFile` with `O_CLOEXEC`. `errors.Is(err, os.ErrNotExist)` still works for the "no log" messages because the `PathError` wraps a `syscall.Errno`. No document changes are needed: the documented behavior ("renames ... if the rename fails, NAME.log is truncated") is unchanged, and ja/en stay in sync.

##### Findings

###### 1. should-fix: `internal/session/os_windows.go:61-63`, the `openLog` comment claims more than the change gives and is not tested

The comment says opening readers with `FILE_SHARE_DELETE` means "reading a log does not make the rotation of the next session start --detach fail". That holds only when the open file is the **source** of the rename (`NAME.log`). `rotateLog` also **replaces** `NAME.log.1`, and Go's `os.Rename` on Windows is `MoveFileEx(MOVEFILE_REPLACE_EXISTING)` without POSIX rename semantics (`internal/syscall/windows/syscall_windows.go:366`). Without `FILE_RENAME_POSIX_SEMANTICS`, NTFS normally refuses to replace a destination that has open handles, even handles opened with `FILE_SHARE_DELETE`. The PR does not verify this case. The investigation record left it as an open question.

- Failing scenario (Windows): shell A runs `backscratcher session logs --previous --session s | more`, which keeps `NAME.log.1` open while the pipe is blocked. Shell B runs `session stop` and then `session start --detach --session s`. The rename probably fails with access denied, `rotateLog` drops the error, `NAME.log` is truncated, and the previous log is lost. The same thing happens with three quick start/stop cycles inside the exit window: the first session, still exiting, holds the file that is now `NAME.log.1`.
- Fix: add a Windows test that holds `openLog(NAME.log.1)` open across a `start --detach` and checks that `NAME.log.1` contains the new previous log. If the test fails, either (a) rename with `SetFileInformationByHandle(FileRenameInfoEx, FILE_RENAME_FLAG_REPLACE_IF_EXISTS|FILE_RENAME_FLAG_POSIX_SEMANTICS)`, available on Windows 10 1709 and later, or (b) narrow the comment to "reading NAME.log" and add the case to the `## 制限` / `## Limitations` sections of `cli-without-mcp.md` (ja first, then en).

###### 2. should-fix (process): the acceptance repetition from design 6.4 is not recorded for PR-10

Design 6.4 requires that, after a fix, a repetition at the scale of 6.2 step 3 (up to 200 runs on `windows-latest`) does not fail. The records show only local Windows runs of the new test (10 of 10 passed) and one green CI run. The overview says PR #242 was kept open for exactly this repetition. PR-08 ran its repetition (run 48899859433) before it was merged.

- Scenario: the original flake (`logs_test.go:177`, `no previous log of session "log1"`) happened once in 80 background loops. A single CI run cannot show that it is gone.
- Fix: run `TestSessionLogsAndPrevious` and `TestSessionPreviousLogWhileStoppedSessionExits` on PR #242 with this branch merged in, under the INV-01 load, and record the count, the failures, and the verdict in the overview before merging.

###### 3. nit: `internal/session/os_windows.go:59`, `CREATE_ALWAYS` differs from `os.OpenFile(O_CREATE|O_TRUNC)`

Go deliberately does not use `CREATE_ALWAYS`. It opens with `OPEN_ALWAYS` and then calls `Ftruncate` (`syscall/syscall_windows.go:429-440`, go.dev/issue/38225). With `CREATE_ALWAYS` and `FILE_ATTRIBUTE_NORMAL`, an existing file that has the `HIDDEN` or `SYSTEM` attribute makes `CreateFile` fail with `ERROR_ACCESS_DENIED`. Overwriting also drops alternate data streams and resets the attributes. This only matters in the fallback path, when the rename has failed and `NAME.log` still exists.

- Scenario: `NAME.log` has been marked hidden (by a user or a sync tool) and the rename fails (finding 1). Before this PR, `start --detach` truncated the file and started. Now it fails with `backscratcher: open ...NAME.log: Access is denied.`
- Fix: open with `OPEN_ALWAYS`, then call `f.Truncate(0)` when `CreateFile` reports `ERROR_ALREADY_EXISTS` (or always). This matches what the cmd.go comment calls "created the same way".

###### 4. nit: `internal/session/cmd.go:290`, the failure path still reads the log without `FILE_SHARE_DELETE`

The `os.ReadFile(logPath)` in the "ended before it was ready" branch uses `os.Open`, so its share mode lacks `FILE_SHARE_DELETE`. That contradicts the goal stated for `openLog`. The window is small: another `start --detach` of the same name would have to rotate while this read runs.

- Fix: read through `openLog` and `io.ReadAll`, so that every reader of the log uses the same share mode.

###### 5. nit: `internal/session/logs_test.go:228,257`, the 2 s delay and the `proc.Alive` check have no stated margin

The test fails with "exited before the delay" if more than 2 s pass between the session's `Main` returning and the test's `proc.Alive` check. `stop` usually returns before `Main` does, because the socket closes before `relay.Close` and `lock.Close`, so the margin is large in practice. Still, design 6.3 asks for timing values to be justified in a comment, and a loaded `windows-latest` runner is where this test runs. The test also adds about 4 s on every OS.

- Fix: add a comment explaining why 2 s is enough, for example "stop returns when the socket closes, which happens before Main returns; the check runs right after stop". Alternatively, make the child wait for a file the test removes after the check, instead of sleeping for a fixed time.

###### 6. nit: `docs/ja/cli-without-mcp.md:254` / `docs/en/cli-without-mcp.md:254`, the verified-scope row does not name the new scenario

The row "renaming `NAME.log` to `NAME.log.1`" is already Verified on `windows-latest`. Renaming while the stopped session is still exiting is the case this PR fixes, and the row does not mention it. This is optional. If it is added, edit ja first and mirror it to en in the same commit.

##### Verdict

fix first. Findings 1 and 2: verify or narrow the `NAME.log.1` replacement claim, and record the 6.4 repetition. The code change itself is correct for the case it targets.

### PR #253

#### PR #253 review: test(proc): hold child handles in TestSignalGroupTerminatesDescendants

Scope: `internal/proc/signal_windows_test.go` only (test change, no docs, no implementation). Compared against `proc_windows.go` (`KillTree`, `killDescendants`, `creationTime`), the PR-12 investigation in `261211-backlog-iteration8-validation.md`, and design sections 6.2 to 6.4.

The change does what the investigation proposed, and both reported failure sequences are closed:
- Stale parent ID: `childrenOf` now drops candidates created before the root (`c < created`). This is the same `>=` rule `killDescendants` applies (proc_windows.go:198), so the test and `KillTree` now agree on which processes are descendants. An orphan whose parent ID was reused by cmd.exe must have been created before cmd.exe, so it is filtered out.
- PID reuse while waiting: the test waits on the held handles with `WaitForSingleObject`, and an open handle keeps the PID from being reused.

The handles are managed correctly. Each poll closes the previous set, the deferred closure closes the final `kids`, and the shadowed `err` inside the snapshot loop does not affect the `Process32Next` loop variable. The wait loop shares one 5 s deadline across all handles, which keeps the old total limit. Waiting for `PING.EXE` instead of any child makes the test check what it means to check.

I could not compile it here because no Go toolchain is installed in this environment. The author reports `go vet` passing on Windows, and all 14 CI jobs passed.

##### Findings

###### 1. should-fix (process, not code): the repetition after the fix is smaller than design 6.4 requires and did not run where the failure happened

- Where: acceptance for PR-12 (design 6.4, which points to the scale in 6.2.3). There is no file:line in the diff.
- Problem: 6.4 requires that, after a fix, a repetition at the scale of 6.2.2 or 6.2.3 shows no failure (for Windows: up to 200 runs, with the INV-01 load allowed). The overview records only "手元の Windows で 100 回成功". No load is mentioned, and the runs were on a host whose PIDs are in the tens of thousands. The validation record says this host makes PID reuse less frequent than the CI runner, where the failing PIDs were 728 and 856.
- Failing scenario: a remaining sequence that only shows up under CI-like PID reuse (for example finding 2) cannot be ruled out by 100 unloaded runs on a high-PID host.
- Suggested fix: before merging, run the test about 200 times on `windows-latest`, using the PR #242 load setup or the same background `go test -v` loop that exposed the failure. Record the count, the number of failures, and the judgment in the overview, as 6.4 requires.

###### 2. nit: a PID can still be reused between the snapshot and `OpenProcess` in `childrenOf`

- Where: internal/proc/signal_windows_test.go:42 (`OpenProcess` on `e.ProcessID` taken from the snapshot).
- Problem: the snapshot entry can exit and its PID can go to a new, unrelated process before `OpenProcess` runs. The new process passes the creation-time check because it is newer than the root. It is then held as a "child" under the old exe name, but `KillTree` will not kill it because its real parent is not in the tree. The test would then fail with "descendants still running" (or, if the reused entry was PING.EXE, report ping as found when it is not).
- Failing scenario: a direct child of cmd.exe, such as conhost or a short-lived child, exits right after the snapshot. Under heavy process churn on CI, its PID is handed to another test's process within microseconds, before `OpenProcess` runs. The window is far smaller than the ones fixed here, so this is unlikely.
- Suggested fix: after opening the handles, take a second snapshot and keep a handle only if its PID still appears there with `ParentProcessID == root`. The held handle pins the PID, so the second snapshot proves which process the handle refers to. Alternatively, accept the window and say so in the comment. `killDescendants` has the same window, where it would terminate an unrelated process. That is pre-existing and outside this PR, but it may deserve a backlog item.

###### 3. nit: ping leaks on the test's failure paths

- Where: internal/proc/signal_windows_test.go:65 (`defer cmd.Process.Kill()`).
- Problem: `Process.Kill` terminates only cmd.exe. If the test fails before `SignalGroup` (for example "cmd started no ping" when ping started just after the deadline, or a `t.Fatal` on the root handle), `PING.EXE` keeps running for up to 60 s and can hold the test binary's output pipes. This was already true before the PR.
- Suggested fix: `defer KillTree(cmd.Process.Pid)`, or kill the held ping handles in the deferred cleanup.

##### Not found

- No security, path, or link issues: the change is test-only.
- No Windows/Unix difference: the file is built only on Windows (`//go:build windows`), and there was no Unix counterpart before or after.
- No documentation is affected, and no ja/en mirroring is needed.
- No AGENTS.md rule is broken. The file is ASCII with LF line endings, and no binary is built at the repository root.

Verdict: merge. The code needs no changes. Finding 1 is a design 6.4 acceptance step to run and record, and findings 2 and 3 are optional.
