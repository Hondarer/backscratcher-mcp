package jobs

import (
	"fmt"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

func TestMaxJobsErrorListsRunningJobs(t *testing.T) {
	m := testManager(t)
	m.SetMaxJobs(2)
	first, err := m.Start(holdSpec(), StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := m.Start(longHoldSpec(), StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if runes := []rune(second.Status().Command); len(runes) <= maxCommandRunes {
		t.Fatalf("command %q is not longer than %d characters", second.Status().Command, maxCommandRunes)
	}
	_, err = m.Start(holdSpec(), StartOptions{})
	if err != nil && strings.Contains(err.Error(), second.Status().Command) {
		t.Fatalf("error includes the full command: %v", err)
	}
	want := fmt.Sprintf("too many running jobs (2/2, --max-jobs); stop one with job_stop: %s (%s), %s (%s)",
		first.Status().ID, first.Status().Command, second.Status().ID, truncateCommand(second.Status().Command))
	if err == nil || err.Error() != want {
		t.Fatalf("error\n got %v\nwant %q", err, want)
	}
}

func TestMaxJobsIgnoresFinished(t *testing.T) {
	m := testManager(t)
	m.SetMaxJobs(1)
	finished, err := m.Start(exitSpec(), StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-finished.Done():
	case <-time.After(15 * time.Second):
		t.Fatal("job did not exit")
	}
	if got := m.runningCount(); got != 0 {
		t.Fatalf("running = %d after the job ended", got)
	}
	held, err := m.Start(holdSpec(), StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = m.Start(holdSpec(), StartOptions{})
	if err == nil || strings.Contains(err.Error(), finished.Status().ID) || !strings.Contains(err.Error(), held.Status().ID) {
		t.Fatalf("error = %v, want the running job and not %s", err, finished.Status().ID)
	}
}

func TestMaxJobsSlotReturnsWhenJobEnds(t *testing.T) {
	m := testManager(t)
	m.SetMaxJobs(1)
	j, err := m.Start(holdSpec(), StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := m.Start(holdSpec(), StartOptions{}); err == nil {
		t.Fatal("expected the limit while the job runs")
	}
	j.Stop(15 * time.Second)
	if got := m.runningCount(); got != 0 {
		t.Fatalf("running = %d after the job ended", got)
	}
	if _, err := m.Start(holdSpec(), StartOptions{}); err != nil {
		t.Fatalf("slot was not returned: %v", err)
	}
}

func TestMaxJobsSlotReturnsWhenStartFails(t *testing.T) {
	m := testManager(t)
	m.SetMaxJobs(1)
	_, err := m.Start(proc.Spec{Argv: []string{"backscratcher-no-such-program"}}, StartOptions{})
	if err == nil || strings.Contains(err.Error(), "too many running jobs") {
		t.Fatalf("start error = %v", err)
	}
	if got := m.runningCount(); got != 0 {
		t.Fatalf("running = %d after a failed start", got)
	}
	if _, err := m.Start(holdSpec(), StartOptions{}); err != nil {
		t.Fatalf("slot was not returned: %v", err)
	}
	_, err = m.Start(proc.Spec{Argv: []string{"backscratcher-no-such-program"}}, StartOptions{})
	if err == nil || !strings.Contains(err.Error(), "too many running jobs (1/1, --max-jobs)") || failure.Cause(err) != failure.Temporary(failure.Unknown) {
		t.Fatalf("error = %v, want the limit while a job runs", err)
	}
	if got := m.runningCount(); got != 1 {
		t.Fatalf("running = %d, want 1", got)
	}
}

func TestMaxJobsCountsPTY(t *testing.T) {
	m := testManager(t)
	m.SetMaxJobs(1)
	j, err := m.Start(holdSpec(), StartOptions{PTY: true, Cols: 80, Rows: 24})
	if err != nil {
		t.Fatal(err)
	}
	if !j.PTY() {
		t.Fatal("job is not a pty job")
	}
	_, err = m.Start(holdSpec(), StartOptions{})
	if err == nil || !strings.Contains(err.Error(), j.Status().ID) || !strings.Contains(err.Error(), j.Status().Command) {
		t.Fatalf("error = %v, want it to name %s (%s)", err, j.Status().ID, j.Status().Command)
	}
}

func TestMaxJobsConcurrentStart(t *testing.T) {
	const limit = 4
	const calls = 24
	m := testManager(t)
	m.SetMaxJobs(limit)

	var peak atomic.Int32
	stopPoll := make(chan struct{})
	var poll sync.WaitGroup
	poll.Add(1)
	go func() {
		defer poll.Done()
		for {
			n := int32(m.runningCount())
			for {
				old := peak.Load()
				if n <= old || peak.CompareAndSwap(old, n) {
					break
				}
			}
			select {
			case <-stopPoll:
				return
			case <-time.After(time.Millisecond):
			}
		}
	}()

	start := make(chan struct{})
	var wg sync.WaitGroup
	var started atomic.Int32
	var mu sync.Mutex
	var rejected []string
	wg.Add(calls)
	for range calls {
		go func() {
			defer wg.Done()
			<-start
			_, err := m.Start(holdSpec(), StartOptions{})
			if err != nil {
				mu.Lock()
				rejected = append(rejected, err.Error())
				mu.Unlock()
				return
			}
			started.Add(1)
		}()
	}
	close(start)
	wg.Wait()
	close(stopPoll)
	poll.Wait()

	if got := started.Load(); got != int32(limit) {
		t.Fatalf("started %d jobs, want %d (rejected %q)", got, limit, rejected)
	}
	if got := peak.Load(); got > int32(limit) {
		t.Fatalf("peak running slots %d, limit %d", got, limit)
	}
	if len(rejected) == 0 {
		t.Fatal("no start was rejected")
	}
	for _, msg := range rejected {
		if !strings.Contains(msg, "too many running jobs") {
			t.Errorf("start failed for another reason: %s", msg)
		}
	}
	running := 0
	for _, st := range m.List() {
		if st.Running {
			running++
		}
	}
	if running != int(started.Load()) || running != m.runningCount() || running > limit {
		t.Fatalf("running jobs %d, started %d, slots %d, limit %d", running, started.Load(), m.runningCount(), limit)
	}
	// Rejections during Start can happen before the job is published, so they may not name an id.
	// Ask again after every successful start has returned.
	_, err := m.Start(holdSpec(), StartOptions{})
	want := fmt.Sprintf("too many running jobs (%d/%d, --max-jobs)", limit, limit)
	if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "job-") {
		t.Fatalf("error after the limit was reached = %v, want %q and a job id", err, want)
	}
}

func TestMaxJobsUnlimited(t *testing.T) {
	m := testManager(t)
	t.Cleanup(func() { m.StopAll(20 * time.Second) })
	m.SetMaxJobs(0)
	const n = 33 // above the default of 32, so a default cap would refuse one
	var wg sync.WaitGroup
	errCh := make(chan error, n)
	wg.Add(n)
	for range n {
		go func() {
			defer wg.Done()
			if _, err := m.Start(holdSpec(), StartOptions{}); err != nil {
				errCh <- err
			}
		}()
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Errorf("Start: %v", err)
	}
	if got := m.runningCount(); got != n {
		t.Fatalf("running = %d, want %d", got, n)
	}
}

func TestRunningListFormat(t *testing.T) {
	m := NewManager("sh", 1<<10)
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	add := func(i int, label string, running bool) {
		j := &Job{
			id:      fmt.Sprintf("job-%d", i),
			label:   label,
			started: base.Add(time.Duration(i) * time.Second),
			done:    make(chan struct{}),
		}
		if !running {
			close(j.done)
		}
		m.jobs[j.id] = j
	}
	add(1, "make test", true)
	add(2, strings.Repeat("a", maxCommandRunes), true)
	add(3, strings.Repeat("b", maxCommandRunes+1), true)
	add(4, strings.Repeat("あ", maxCommandRunes+1), true)
	add(5, "finished", false)
	for i := 6; i <= 13; i++ {
		add(i, "tail -f /var/log/syslog", true)
	}
	want := strings.Join([]string{
		"job-1 (make test)",
		"job-2 (" + strings.Repeat("a", maxCommandRunes) + ")",
		"job-3 (" + strings.Repeat("b", maxCommandRunes) + "...)",
		"job-4 (" + strings.Repeat("あ", maxCommandRunes) + "...)",
		"job-6 (tail -f /var/log/syslog)",
		"job-7 (tail -f /var/log/syslog)",
		"job-8 (tail -f /var/log/syslog)",
		"job-9 (tail -f /var/log/syslog)",
		"job-10 (tail -f /var/log/syslog)",
		"job-11 (tail -f /var/log/syslog)",
	}, ", ") + ", and 2 more (see job_list)"
	if got := m.RunningList(); got != want {
		t.Fatalf("list\n got %q\nwant %q", got, want)
	}
	if strings.Contains(m.RunningList(), "finished") || strings.Contains(m.RunningList(), "job-12") || strings.Contains(m.RunningList(), "job-13") || strings.Contains(m.RunningList(), "job-5") {
		t.Fatalf("list includes a finished or omitted job: %s", m.RunningList())
	}

	empty := NewManager("sh", 1<<10)
	if empty.RunningList() != "" {
		t.Fatalf("empty list = %q", empty.RunningList())
	}
	var none *Manager
	if none.RunningList() != "" {
		t.Fatal("nil manager listed jobs")
	}
}

func longHoldSpec() proc.Spec {
	note := strings.Repeat("x", 80)
	if runtime.GOOS == "windows" {
		return proc.Spec{Argv: []string{"cmd", "/d", "/c", "ping -n 60 127.0.0.1 & rem " + note}}
	}
	return proc.Spec{Argv: []string{"sh", "-c", "sleep 60 #" + note}}
}

// runningCount is the number of reserved or running slots.
func (m *Manager) runningCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.running
}
