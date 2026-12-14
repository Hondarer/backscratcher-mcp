package tools

import (
	"context"
	"fmt"
	"regexp"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/jobs"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// commandArgv runs script with sh on Unix and PowerShell on Windows.
func commandArgv(unix, windows string) []string {
	if runtime.GOOS == "windows" {
		return []string{"powershell", "-NoProfile", "-Command", windows}
	}
	return []string{"sh", "-c", unix}
}

// startOutputJob starts argv with auto UTF-8 conversion, the same mode job_start uses
// by default, so a short write with no newline stays in the converter until Flush.
func startOutputJob(t *testing.T, argv []string) *jobs.Job {
	t.Helper()
	m := jobs.NewManager("", 4<<20)
	t.Cleanup(func() { m.StopAll(5 * time.Second) })
	j, err := m.Start(proc.Spec{Argv: argv}, jobs.StartOptions{
		Output: textenc.Choice{Auto: true, Enc: textenc.UTF8},
	})
	if err != nil {
		t.Fatal(err)
	}
	return j
}

// DONE after 2 MiB of output is still matched: the wait follows the stream to its end.
func TestWaitForOutputMatchesBeyondOneMiB(t *testing.T) {
	argv := []string{"sh", "-c", `head -c 2097152 /dev/zero | tr '\0' x; echo DONE`}
	if runtime.GOOS == "windows" {
		argv = []string{"powershell", "-NoProfile", "-Command", "[Console]::Out.Write('x' * 2097152); [Console]::Out.WriteLine('DONE')"}
	}
	m := jobs.NewManager("", 4<<20)
	t.Cleanup(func() { m.StopAll(time.Second) })
	j, err := m.Start(proc.Spec{Argv: argv}, jobs.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !waitForOutput(context.Background(), j, 0, 60*time.Second, regexp.MustCompile("DONE"), 0, false) {
		t.Fatalf("until did not match DONE after 2 MiB of output (output %d bytes)", j.Status().Output)
	}
}

// A prompt with no newline is held in the converter until Flush. The wait must see it
// before the process exits.
func TestWaitForOutputMatchesPromptWithoutNewline(t *testing.T) {
	j := startOutputJob(t, commandArgv(
		`printf 'Password:'; sleep 60`,
		`[Console]::Out.Write('Password:'); [Console]::Out.Flush(); Start-Sleep 60`,
	))
	if !waitForOutput(context.Background(), j, 0, 30*time.Second, regexp.MustCompile("Password:"), 0, false) {
		t.Fatal("until did not match the prompt")
	}
	if !j.Status().Running {
		t.Fatal("prompt matched only after the job exited")
	}
	data, _, _ := j.Read(0, 1<<10)
	if strings.Contains(data, "\n") || !strings.Contains(data, "Password:") {
		t.Fatalf("output %q, want Password: held without a newline", data)
	}
}

// until matches text that arrives after more than 64 KiB of earlier output.
func TestWaitForOutputMatchesAfter64KiB(t *testing.T) {
	const n = 200 * 1024
	j := startOutputJob(t, commandArgv(
		`head -c 204800 /dev/zero | tr '\0' x; echo DONE`,
		`[Console]::Out.Write('x' * 204800); [Console]::Out.WriteLine('DONE')`,
	))
	if !waitForOutput(context.Background(), j, 0, 30*time.Second, regexp.MustCompile("DONE"), 0, false) {
		t.Fatalf("until did not match DONE after %d bytes (output %d)", n, j.Status().Output)
	}
	if j.Status().Output < n {
		t.Fatalf("output %d, want at least %d", j.Status().Output, n)
	}
}

// Terminal control sequences alone do not end a plain wait; the following visible text does.
func TestWaitForOutputIgnoresControlSequences(t *testing.T) {
	j := startOutputJob(t, commandArgv(
		`printf '\033[?9001h\033[?1004h'; sleep 0.3; echo VALUE; sleep 60`,
		`[Console]::Out.Write([char]27 + '[?9001h' + [char]27 + '[?1004h'); [Console]::Out.Flush(); Start-Sleep -Milliseconds 300; Write-Output VALUE; Start-Sleep 60`,
	))
	start := time.Now()
	if waitForOutput(context.Background(), j, 0, 25*time.Second, nil, 0, true) {
		t.Fatal("plain wait reported an until match")
	}
	if elapsed := time.Since(start); elapsed > 20*time.Second {
		t.Fatalf("wait ran %s; visible output did not end it", elapsed)
	}
	data, _, _ := j.Read(0, 1<<12)
	if !strings.Contains(data, "\x1b[?9001h") || !strings.Contains(data, "VALUE") {
		t.Fatalf("output %q, want the control sequence and VALUE", data)
	}
}

// idle_ms returns after visible output has been quiet, while the job is still running.
func TestWaitForOutputIdle(t *testing.T) {
	j := startOutputJob(t, commandArgv(
		`echo ready; sleep 60`,
		`Write-Output ready; Start-Sleep 60`,
	))
	deadline := time.Now().Add(20 * time.Second)
	var data string
	for {
		data, _, _ = j.Read(0, 1<<12)
		if strings.Contains(data, "ready") {
			break
		}
		if !j.Status().Running || time.Now().After(deadline) {
			t.Fatalf("ready not seen (running=%v output %q)", j.Status().Running, data)
		}
		time.Sleep(10 * time.Millisecond)
	}
	start := time.Now()
	if waitForOutput(context.Background(), j, 0, 10*time.Second, nil, 400, false) {
		t.Fatal("idle reported an until match")
	}
	if elapsed := time.Since(start); elapsed < 300*time.Millisecond || elapsed > 3*time.Second {
		t.Fatalf("idle returned after %s, want about 400ms", elapsed)
	}
	if !j.Status().Running {
		t.Fatal("job exited instead of going idle")
	}
}

// Evaluations stay bounded while output arrives continuously, and each until
// evaluation reads at most the new bytes plus 64 KiB.
func TestWaitForOutputCoalescesEvaluations(t *testing.T) {
	j := startOutputJob(t, commandArgv(
		`sleep 1 & p=$!; while kill -0 "$p" 2>/dev/null; do printf xxxxxxxxxx; done; printf '\nDONE\n'`,
		`$sw = [Diagnostics.Stopwatch]::StartNew(); while ($sw.ElapsedMilliseconds -lt 1000) { [Console]::Out.Write('xxxxxxxxxx'); [Console]::Out.Flush() }; [Console]::Out.WriteLine('DONE')`,
	))
	var n int
	var wide string
	t.Cleanup(func() { waitEvalHook = nil })
	waitEvalHook = func(window int, fresh int64) {
		n++
		if wide == "" && int64(window) > fresh+64*1024 {
			wide = fmt.Sprintf("window %d > new %d + 64 KiB", window, fresh)
		}
	}
	start := time.Now()
	matched := waitForOutput(context.Background(), j, 0, 30*time.Second, regexp.MustCompile("DONE"), 0, false)
	elapsed := time.Since(start)
	if wide != "" {
		t.Error(wide)
	}
	out := j.Status().Output
	if !matched || n == 0 || n > 40 || out < 1024 {
		t.Fatalf("matched=%v evaluations=%d output=%d after %s", matched, n, out, elapsed)
	}
}
