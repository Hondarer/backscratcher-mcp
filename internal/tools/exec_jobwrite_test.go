package tools

import (
	"context"
	"fmt"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/jobs"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// jobWriteBlockedLen is larger than a typical OS pipe buffer, so job_write's write blocks
// until the process reads.
const jobWriteBlockedLen = 4 << 20

func TestJobWriteCloseOnInputTimeout(t *testing.T) {
	d := newJobWriteDeps(t)
	// Sleep longer than job_write's 10s wait so the process is not reading when the write times out.
	j := startCountingJob(t, d, 20)
	payload := strings.Repeat("a", jobWriteBlockedLen)

	start := time.Now()
	_, _, err := d.jobWrite(context.Background(), nil, JobWriteInput{ID: j.Status().ID, Input: payload, Close: true})
	elapsed := time.Since(start)
	if elapsed < 8*time.Second || elapsed > 20*time.Second {
		t.Fatalf("job_write took %s, want the 10s input timeout", elapsed)
	}
	want := "the process did not read its input within 10s; the rest is written in the background (send close to add EOF after it)"
	if err == nil || err.Error() != want {
		t.Fatalf("job_write error\n got %v\nwant %q", err, want)
	}
	if !j.Status().StdinOpen {
		t.Fatal("stdin closed before the timed-out write finished; close was not reserved")
	}
	waitForJobByteCount(t, j, len(payload))
}

func TestJobWriteCloseWhilePreviousWritePending(t *testing.T) {
	d := newJobWriteDeps(t)
	// Sleep longer than job_write's 10s wait so the earlier write is still pending
	// when this call's wait ends.
	j := startCountingJob(t, d, 30)
	payload := strings.Repeat("b", jobWriteBlockedLen)
	if err := j.Write(context.Background(), payload, 200*time.Millisecond); err == nil || !strings.Contains(err.Error(), "within 200ms") {
		t.Fatalf("setup write: %v", err)
	}

	start := time.Now()
	_, _, err := d.jobWrite(context.Background(), nil, JobWriteInput{ID: j.Status().ID, Input: "x", Close: true})
	elapsed := time.Since(start)
	if elapsed < 8*time.Second || elapsed > 20*time.Second {
		t.Fatalf("job_write took %s, want about 10s waiting for the previous write", elapsed)
	}
	want := fmt.Sprintf("the previous input is still being written (%d bytes pending); retry after the process reads it, or close stdin with close", len(payload))
	if err == nil || err.Error() != want {
		t.Fatalf("job_write error\n got %v\nwant %q", err, want)
	}
	if !j.Status().StdinOpen {
		t.Fatal("stdin closed before the pending write finished; close was not reserved")
	}
	// "x" was not sent. EOF follows the original payload only.
	waitForJobByteCount(t, j, len(payload))
}

func newJobWriteDeps(t *testing.T) *Deps {
	t.Helper()
	shell := "sh"
	if runtime.GOOS == "windows" {
		shell = "cmd"
	}
	d := &Deps{
		Cfg:          config.Default(),
		Policy:       policy.Unrestricted(),
		DefaultShell: shell,
		Jobs:         jobs.NewManager(shell, 1<<20),
	}
	t.Cleanup(func() { d.Jobs.StopAll(5 * time.Second) })
	return d
}

func startCountingJob(t *testing.T, d *Deps, delaySec int) *jobs.Job {
	t.Helper()
	j, err := d.Jobs.Start(countAfterDelaySpec(delaySec), jobs.StartOptions{
		KeepStdin:     true,
		StdinEncoding: textenc.UTF8,
		Output:        textenc.Choice{Auto: true, Enc: textenc.UTF8},
	})
	if err != nil {
		t.Fatal(err)
	}
	return j
}

func countAfterDelaySpec(delaySec int) proc.Spec {
	if runtime.GOOS == "windows" {
		script := fmt.Sprintf("Start-Sleep -Seconds %d; $ms = New-Object System.IO.MemoryStream; [Console]::OpenStandardInput().CopyTo($ms); [Console]::Out.WriteLine($ms.Length.ToString([Globalization.CultureInfo]::InvariantCulture))", delaySec)
		return proc.Spec{Argv: []string{"powershell", "-NoProfile", "-Command", script}}
	}
	return proc.Spec{Argv: []string{"sh", "-c", fmt.Sprintf("sleep %d; wc -c", delaySec)}}
}

func waitForJobByteCount(t *testing.T, j *jobs.Job, want int) {
	t.Helper()
	select {
	case <-j.Done():
	case <-time.After(45 * time.Second):
		data, _, _ := j.Read(0, 1<<20)
		t.Fatalf("job did not end; output %q; status %+v", data, j.Status())
	}
	data, _, _ := j.Read(0, 1<<20)
	n, ok := 0, false
	for _, f := range strings.Fields(data) {
		parsed, err := strconv.Atoi(f)
		if err == nil {
			n, ok = parsed, true
			break
		}
	}
	if !ok || n != want {
		t.Fatalf("byte count %q, want %d", data, want)
	}
	if j.Status().StdinOpen {
		t.Fatal("stdin still open after the process read to EOF")
	}
}
