package jobs

import (
	"fmt"
	"runtime"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

func shortSleepSpec() proc.Spec {
	if runtime.GOOS == "windows" {
		return proc.Spec{Argv: []string{"ping", "-n", "2", "127.0.0.1"}}
	}
	return proc.Spec{Argv: []string{"sleep", "1"}}
}

func finishedCount(m *Manager) int {
	n := 0
	for _, s := range m.List() {
		if !s.Running {
			n++
		}
	}
	return n
}

// TestPruneFinishedOnEnd checks that the limit holds when many jobs end at once, with no
// further Start to trigger a cleanup.
func TestPruneFinishedOnEnd(t *testing.T) {
	m := testManager(t)
	var all []*Job
	for range 80 {
		j, err := m.Start(shortSleepSpec(), StartOptions{})
		if err != nil {
			t.Fatal(err)
		}
		all = append(all, j)
	}
	for _, j := range all {
		waitJob(t, j)
	}
	if got := len(m.List()); got != maxFinished {
		t.Fatalf("List has %d jobs, want %d", got, maxFinished)
	}
	if got := finishedCount(m); got != maxFinished {
		t.Fatalf("%d finished jobs kept, want %d", got, maxFinished)
	}
	for _, s := range m.List() {
		if _, err := m.Get(s.ID); err != nil {
			t.Fatalf("listed job %s: %v", s.ID, err)
		}
	}
}

// TestPruneKeepsLateEndingJob checks that "newest" means the order of ends, not starts, and
// that a running job is never pruned.
func TestPruneKeepsLateEndingJob(t *testing.T) {
	m := testManager(t)
	long, err := m.Start(holdSpec(), StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	longID := long.Status().ID
	var shorts []*Job
	for range maxFinished + 10 {
		j, err := m.Start(exitSpec(), StartOptions{})
		if err != nil {
			t.Fatal(err)
		}
		shorts = append(shorts, j)
	}
	for _, j := range shorts {
		waitJob(t, j)
	}
	if _, err := m.Get(longID); err != nil {
		t.Fatalf("running job was pruned: %v", err)
	}
	if got := finishedCount(m); got != maxFinished {
		t.Fatalf("%d finished jobs kept while the long job runs, want %d", got, maxFinished)
	}

	long.Stop(10 * time.Second)
	waitJob(t, long)
	if _, err := m.Get(longID); err != nil {
		t.Fatalf("job that started first and ended last was pruned: %v", err)
	}
	if got := finishedCount(m); got != maxFinished {
		t.Fatalf("%d finished jobs kept after the long job ended, want %d", got, maxFinished)
	}
	// The job that ended earliest among the kept short ones is the one dropped.
	kept := map[string]bool{}
	for _, s := range m.List() {
		kept[s.ID] = true
	}
	var dropped []string
	for _, j := range shorts {
		if id := j.Status().ID; !kept[id] {
			dropped = append(dropped, id)
		}
	}
	if len(dropped) != 11 {
		t.Fatalf("%d short jobs dropped, want 11: %v", len(dropped), dropped)
	}
	want := fmt.Sprintf("job %q not found (finished jobs are kept up to %d; see job_list)", dropped[0], maxFinished)
	if _, err := m.Get(dropped[0]); err == nil || err.Error() != want {
		t.Fatalf("Get of a pruned job\n got %v\nwant %q", err, want)
	}
}
