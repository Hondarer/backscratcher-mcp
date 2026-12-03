//go:build !windows

package proc

import (
	"context"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"
)

// leftOverPID runs a command that starts sleep in the background and ends at once, and returns the
// PID of the sleep, which is left in the command's process group.
func leftOverPID(t *testing.T, g *Groups) int {
	t.Helper()
	res, err := Run(context.Background(), Spec{Command: "sleep 300 >/dev/null 2>&1 & echo $!"},
		Options{DefaultShell: "sh", Timeout: 30 * time.Second, MaxOutput: 1 << 10, Groups: g})
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("run: %+v %v", res, err)
	}
	pid, err := strconv.Atoi(strings.TrimSpace(res.Stdout))
	if err != nil {
		t.Fatalf("pid %q: %v", res.Stdout, err)
	}
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })
	return pid
}

// running reports whether pid exists and is not a zombie.
func running(pid int) bool {
	if syscall.Kill(pid, 0) != nil {
		return false
	}
	return !isZombie(pid)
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

// A process left in the group of an ended command keeps running during the session and is killed by
// KillAll at its end.
func TestGroupsKillAll(t *testing.T) {
	g := NewGroups()
	pid := leftOverPID(t, g)
	time.Sleep(200 * time.Millisecond)
	if !running(pid) {
		t.Fatal("the background process ended with its command")
	}
	g.KillAll()
	waitGone(t, pid)
}

// Without a record, the left-over process is not touched.
func TestGroupsNilRecordsNothing(t *testing.T) {
	var g *Groups
	pid := leftOverPID(t, g)
	g.KillAll()
	time.Sleep(200 * time.Millisecond)
	if !running(pid) {
		t.Fatal("a process outside any record was killed")
	}
}
