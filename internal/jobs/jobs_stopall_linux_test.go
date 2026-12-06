package jobs

import (
	"regexp"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// StopAll terminates every job before waiting, so jobs that are slow to end take one wait in
// total, not one each. Each job here leaves a process in its own session holding the job's
// output open, so the job ends only after the wait for its output pipe (2 s).
func TestStopAllEndsJobsTogether(t *testing.T) {
	m := NewManager(proc.DefaultShell("powershell"), 1<<20)
	const n = 3
	var jobs []*Job
	for range n {
		j, err := m.Start(proc.Spec{Command: "setsid sleep 6 & echo started; sleep 300"}, StartOptions{})
		if err != nil {
			t.Fatal(err)
		}
		jobs = append(jobs, j)
	}
	for _, j := range jobs {
		waitOutput(t, j, regexp.MustCompile(`(started)`))
	}
	start := time.Now()
	m.StopAll(10 * time.Second)
	took := time.Since(start)
	for _, j := range jobs {
		select {
		case <-j.Done():
		default:
			t.Fatal("a job is still running after StopAll")
		}
	}
	if took > 4*time.Second {
		t.Fatalf("StopAll took %v for %d jobs that each take about 2 s to end", took, n)
	}
}
