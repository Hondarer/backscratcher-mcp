package jobs

import (
	"regexp"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/procfs"
)

func isZombie(pid int) bool {
	st, ok := procfs.ReadStat(pid)
	return ok && st.State == "Z"
}

// job_stop on a PTY job kills every process of its terminal session, including one that the shell
// (with job control, as an interactive shell has) placed in a process group of its own.
func TestStopKillsTheTerminalSession(t *testing.T) {
	m := NewManager(proc.DefaultShell("powershell"), 1<<20)
	defer m.StopAll(5 * time.Second)
	j, err := m.Start(proc.Spec{Command: "set -m; sleep 300 & echo PID=$!; sleep 300"}, StartOptions{PTY: true, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	pid, _ := strconv.Atoi(waitOutput(t, j, regexp.MustCompile(`PID=(\d+)`)))
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })
	st, ok := procfs.ReadStat(pid)
	if !ok {
		t.Fatalf("process %d not found", pid)
	}
	if st.PGID == j.Status().PID || st.Session != j.Status().PID {
		t.Fatalf("background process: group %d, session %d; job %d (want another group in the job's session)", st.PGID, st.Session, j.Status().PID)
	}
	j.Stop(5 * time.Second)
	waitGone(t, pid)
}
