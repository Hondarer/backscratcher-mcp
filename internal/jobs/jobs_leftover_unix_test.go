//go:build !windows

package jobs

import (
	"regexp"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// running reports whether pid exists and is not a zombie.
func running(pid int) bool {
	return syscall.Kill(pid, 0) == nil && !isZombie(pid)
}

func waitGone(t *testing.T, pid int) {
	t.Helper()
	deadline := time.Now().Add(10 * time.Second)
	for running(pid) {
		if time.Now().After(deadline) {
			t.Fatalf("process %d is still running", pid)
		}
		time.Sleep(20 * time.Millisecond)
	}
}

// waitOutput waits until the job output matches re and returns the first submatch.
func waitOutput(t *testing.T, j *Job, re *regexp.Regexp) string {
	t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for {
		data, _, _ := j.Read(0, 1<<20)
		if m := re.FindStringSubmatch(data); m != nil {
			return m[1]
		}
		if time.Now().After(deadline) {
			t.Fatalf("%s not seen; output %q; status %+v", re, data, j.Status())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

// job_stop on a job that has ended kills what the job left in its process group.
func TestStopKillsWhatAnEndedJobLeft(t *testing.T) {
	m := NewManager(proc.DefaultShell("powershell"), 1<<20)
	defer m.StopAll(5 * time.Second)
	j, err := m.Start(proc.Spec{Command: "sleep 300 >/dev/null 2>&1 & echo PID=$!"}, StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	pid, _ := strconv.Atoi(waitOutput(t, j, regexp.MustCompile(`PID=(\d+)`)))
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })
	select {
	case <-j.Done():
	case <-time.After(10 * time.Second):
		t.Fatal("job did not end")
	}
	if !running(pid) {
		t.Fatal("the background process ended with the job")
	}
	j.Stop(5 * time.Second)
	waitGone(t, pid)
}

// StopAll (the end of the session) kills what ended jobs left behind.
func TestStopAllKillsWhatEndedJobsLeft(t *testing.T) {
	m := NewManager(proc.DefaultShell("powershell"), 1<<20)
	j, err := m.Start(proc.Spec{Command: "sleep 300 >/dev/null 2>&1 & echo PID=$!"}, StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	pid, _ := strconv.Atoi(waitOutput(t, j, regexp.MustCompile(`PID=(\d+)`)))
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })
	<-j.Done()
	m.StopAll(5 * time.Second)
	waitGone(t, pid)
}
