package proc

import (
	"bufio"
	"bytes"
	"context"
	"fmt"
	"io"
	"log"
	"math/rand/v2"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/procfs"
)

// The tests here run the watcher as a process started from this test binary (see TestMain). The
// tests with the real backscratcher are in cmd/backscratcher.

const watchWarning = "warning: commands may outlive backscratcher if it is killed: "

// waitUntil polls cond until it holds.
func waitUntil(t *testing.T, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(30 * time.Second)
	for !cond() {
		if time.Now().After(deadline) {
			t.Fatalf("timed out waiting: %s", what)
		}
		time.Sleep(5 * time.Millisecond)
	}
}

type logBuffer struct {
	mu sync.Mutex
	b  bytes.Buffer
}

func (l *logBuffer) Write(p []byte) (int, error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.b.Write(p)
}

func (l *logBuffer) warnings() int {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Count(l.b.String(), watchWarning)
}

func captureLog(t *testing.T) *logBuffer {
	t.Helper()
	l, old := &logBuffer{}, log.Writer()
	log.SetOutput(l)
	t.Cleanup(func() { log.SetOutput(old) })
	return l
}

// watchedGroups returns Groups with the watcher enabled, closed at the end of the test.
func watchedGroups(t *testing.T) *Groups {
	t.Helper()
	g := NewGroups()
	g.Watch()
	t.Cleanup(func() { g.KillAll(); g.Close() })
	return g
}

// watcherPID waits until the watcher of g is ready and returns its process ID.
func watcherPID(t *testing.T, g *Groups) int {
	t.Helper()
	g.mu.Lock()
	cmd := g.watch.cmd
	g.mu.Unlock()
	if cmd == nil {
		t.Fatal("the watcher was not started")
	}
	pid := cmd.Process.Pid
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) }) // also when it is stopped
	waitUntil(t, "the watcher is ready", func() bool {
		st, ok := procfs.ReadStat(pid)
		return ok && st.Name == groupWatchName
	})
	return pid
}

// abruptEnd closes the pipe as the kernel does when backscratcher is killed, and waits for the watcher.
func abruptEnd(t *testing.T, g *Groups) {
	t.Helper()
	g.mu.Lock()
	w := g.watch
	w.off = true
	w.pipe.Close()
	g.mu.Unlock()
	waitExited(t, w)
}

func waitExited(t *testing.T, w *groupWatch) {
	t.Helper()
	select {
	case <-w.exited:
	case <-time.After(30 * time.Second):
		t.Fatal("the watcher did not end")
	}
}

func TestGroupWatchKillsAtAbruptEnd(t *testing.T) {
	g := watchedGroups(t)
	a, b := leftOverPID(t, g), leftOverPID(t, g)
	watcherPID(t, g)
	if !running(a) || !running(b) {
		t.Fatal("a background process ended during the session")
	}
	abruptEnd(t, g)
	waitGone(t, a)
	waitGone(t, b)
}

// A group dropped from the record because it was empty is not killed later: its ID may be in use by
// other processes by then. Here the process of the dropped group stands for those.
func TestGroupWatchForgetsDroppedGroups(t *testing.T) {
	g := watchedGroups(t)
	reused := leftOverPID(t, g)
	st, ok := procfs.ReadStat(reused)
	if !ok {
		t.Fatal("no background process")
	}
	g.mu.Lock()
	g.alive = func(id int, session bool) bool { return id != st.PGID && groupAlive(id, session) }
	g.mu.Unlock()
	recorded := leftOverPID(t, g)
	abruptEnd(t, g)
	waitGone(t, recorded)
	if !running(reused) {
		t.Fatal("the watcher killed a group that was no longer recorded")
	}
}

// When backscratcher is killed while KillAll is at work, the watcher ends the groups that KillAll had
// not killed yet.
func TestGroupWatchTakesOverKillAll(t *testing.T) {
	g := watchedGroups(t)
	pids := []int{leftOverPID(t, g), leftOverPID(t, g), leftOverPID(t, g)}
	entered, release := make(chan struct{}, len(pids)), make(chan struct{})
	g.kill = func(int, group) { entered <- struct{}{}; <-release }
	done := make(chan struct{})
	go func() { g.KillAll(); close(done) }()
	<-entered
	abruptEnd(t, g)
	for _, pid := range pids {
		waitGone(t, pid)
	}
	close(release)
	<-done
}

// After KillAll the watcher knows no group, and Close ends and reaps it.
func TestGroupWatchCloseAfterKillAll(t *testing.T) {
	logs := captureLog(t)
	g := watchedGroups(t)
	pid := leftOverPID(t, g)
	watcher := watcherPID(t, g)
	g.KillAll()
	waitGone(t, pid)
	g.Close()
	waitExited(t, g.watch)
	if syscall.Kill(watcher, 0) == nil {
		t.Error("the watcher is left after Close")
	}
	g.Close() // idempotent
	leftOver := leftOverPID(t, g)
	if g.watch.cmd.Process.Pid != watcher {
		t.Error("a command after Close started a watcher")
	}
	if !running(leftOver) {
		t.Error("a command after Close was killed")
	}
	if n := logs.warnings(); n != 0 {
		t.Errorf("%d warnings on a normal end", n)
	}
}

func TestGroupWatchNotStartedWithoutGroups(t *testing.T) {
	g := watchedGroups(t)
	g.KillAll()
	g.Close()
	if g.watch.cmd != nil {
		t.Error("a watcher was started without a group")
	}
	NewGroups().Close()
	var none *Groups
	none.Close()
}

// A watcher that cannot start is reported once, and commands run and are killed at the end as usual.
func TestGroupWatchCannotStart(t *testing.T) {
	for name, prepare := range map[string]func(*testing.T, *Groups){
		"no executable": func(_ *testing.T, g *Groups) { g.watch.exe = "/nonexistent/backscratcher" },
		// The guard against running a program that would not act as the watcher.
		"not served by main": func(t *testing.T, _ *Groups) {
			servesGroupWatch = false
			t.Cleanup(func() { servesGroupWatch = true })
		},
		"ends at once": func(_ *testing.T, g *Groups) { g.watch.exe = "/bin/false" },
	} {
		t.Run(name, func(t *testing.T) {
			logs := captureLog(t)
			g := watchedGroups(t)
			prepare(t, g)
			a, b := leftOverPID(t, g), leftOverPID(t, g)
			waitUntil(t, "the warning", func() bool { return logs.warnings() > 0 })
			c := leftOverPID(t, g)
			if n := logs.warnings(); n != 1 {
				t.Errorf("%d warnings, want 1", n)
			}
			for _, pid := range []int{a, b, c} {
				if !running(pid) {
					t.Error("a background process ended during the session")
				}
			}
			g.KillAll()
			for _, pid := range []int{a, b, c} {
				waitGone(t, pid)
			}
		})
	}
}

// A watcher killed during the session is reported once, and nothing else changes.
func TestGroupWatchKilled(t *testing.T) {
	logs := captureLog(t)
	g := watchedGroups(t)
	before := leftOverPID(t, g)
	syscall.Kill(watcherPID(t, g), syscall.SIGKILL)
	waitUntil(t, "the warning", func() bool { return logs.warnings() > 0 })
	after := leftOverPID(t, g)
	if !running(before) || !running(after) {
		t.Fatal("a background process ended with the watcher")
	}
	if n := logs.warnings(); n != 1 {
		t.Errorf("%d warnings, want 1", n)
	}
	g.KillAll()
	waitGone(t, before)
	waitGone(t, after)
}

// A watcher that reads nothing does not block commands. Once the pipe is full it is given up, without
// killing the commands in its record.
func TestGroupWatchStuck(t *testing.T) {
	logs := captureLog(t)
	g := watchedGroups(t)
	pid := leftOverPID(t, g)
	syscall.Kill(watcherPID(t, g), syscall.SIGSTOP)
	// These IDs are above the largest possible process ID (2^22).
	added := make(chan struct{})
	go func() {
		defer close(added)
		for id := 1 << 23; logs.warnings() == 0; id++ {
			g.Add(id, false)
		}
	}()
	select {
	case <-added:
	case <-time.After(60 * time.Second):
		t.Fatal("adding groups blocked on the stopped watcher")
	}
	waitExited(t, g.watch)
	if !running(pid) {
		t.Fatal("the given-up watcher killed a recorded group")
	}
	if n := logs.warnings(); n != 1 {
		t.Errorf("%d warnings, want 1", n)
	}
}

// Close does not leave a stuck watcher behind.
func TestGroupWatchCloseStuck(t *testing.T) {
	g := watchedGroups(t)
	pid := leftOverPID(t, g)
	syscall.Kill(watcherPID(t, g), syscall.SIGSTOP)
	g.KillAll()
	waitGone(t, pid)
	g.Close()
	waitExited(t, g.watch)
}

// The updates of concurrent commands reach the watcher in the order of the record, so that both hold
// the same groups at any time, and they never carry a password.
func TestGroupWatchFollowsTheRecord(t *testing.T) {
	r, pipe, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	g := NewGroups()
	g.watch = &groupWatch{groups: g, started: true, pipe: pipe}
	g.alive = func(int, bool) bool { return rand.IntN(4) > 0 }
	g.kill = func(int, group) {}
	g.pruneInterval = time.Millisecond

	watcher := NewGroups()
	var sent strings.Builder
	read := make(chan struct{})
	go func() {
		defer close(read)
		for in := bufio.NewScanner(r); in.Scan(); {
			sent.WriteString(in.Text() + "\n")
			watcher.apply(in.Text())
		}
	}()
	const password = "s3cret-pw"
	var wg sync.WaitGroup
	for worker := range 8 {
		wg.Go(func() {
			// All updates together (at most 44 bytes per group) fit in the pipe, so that a reader
			// that gets no CPU time does not count as stuck.
			for range 150 {
				id := 1<<23 + rand.IntN(40) // IDs are used again
				g.add(id, id%2 == 0, id%3 == 0)
				g.keepPassword(id, password)
				if worker == 0 && rand.IntN(10) == 0 {
					g.KillAll()
				}
			}
		})
	}
	wg.Wait()
	// Groups recorded again while KillAll is at work stay.
	g.mu.Lock()
	g.alive = func(int, bool) bool { return true }
	g.kill = func(id int, _ group) { g.Add(id, false) }
	g.mu.Unlock()
	g.Add(1<<23, false)
	g.KillAll()
	g.mu.Lock()
	pipe.Close()
	g.watch.off = true
	want := map[int]group{}
	for id, e := range g.ids {
		want[id] = group{session: e.session, elevated: e.elevated}
	}
	g.mu.Unlock()
	<-read
	if len(want) == 0 || fmt.Sprint(watcher.ids) != fmt.Sprint(want) {
		t.Errorf("the watcher has %v, the record is %v", watcher.ids, want)
	}
	if strings.Contains(sent.String(), password) {
		t.Error("a password was sent to the watcher")
	}
}

// An update cut short or malformed changes nothing, and a read error kills nothing.
func TestGroupWatchBadUpdates(t *testing.T) {
	g := NewGroups()
	for _, line := range []string{"", "add", "add x", "drop 5", "5 add", "remove"} {
		g.apply(line)
	}
	if len(g.ids) != 0 {
		t.Errorf("malformed updates were recorded: %v", g.ids)
	}
	left := leftOverPID(t, nil)
	st, _ := procfs.ReadStat(left)
	if err := watchGroups(strings.NewReader("add " + strconv.Itoa(st.PGID))); err != nil {
		t.Error(err)
	}
	failing := io.MultiReader(strings.NewReader(addLine(st.PGID, group{})), errReader{})
	if err := watchGroups(failing); err == nil {
		t.Error("a read error was taken for the end of backscratcher")
	}
	if !running(left) {
		t.Error("a group was killed after an update cut short or a read error")
	}
}

type errReader struct{}

func (errReader) Read([]byte) (int, error) { return 0, io.ErrClosedPipe }

// A group started through sudo with a password is ended with sudo -n: the watcher does not have the
// password. sudo is replaced by a script that records how it is called.
func TestGroupWatchUsesSudoWithoutPassword(t *testing.T) {
	dir := t.TempDir()
	calls := filepath.Join(dir, "calls")
	script := "#!/bin/sh\n" +
		"echo \"$* askpass=$SUDO_ASKPASS\" >>'" + calls + "'\n" +
		"shift\n[ \"$1\" = -- ] && shift\nexec \"$@\"\n"
	if err := os.WriteFile(filepath.Join(dir, "sudo"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	g := watchedGroups(t)
	res, err := Run(context.Background(), Spec{Argv: []string{"sudo", "-A", "--", "sh", "-c", "sleep 300 >/dev/null 2>&1 & echo $!"}},
		Options{Timeout: 30 * time.Second, MaxOutput: 1 << 10, Groups: g,
			Elevate: &Elevation{Argv: []string{"sudo", "-A"}, Password: "s3cret-pw"}})
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("run: %+v %v", res, err)
	}
	pid, _ := strconv.Atoi(strings.TrimSpace(res.Stdout))
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })
	st, ok := procfs.ReadStat(pid)
	if !ok {
		t.Fatal("no background process")
	}
	g.mu.Lock()
	kept := g.ids[st.PGID].password != ""
	g.mu.Unlock()
	if !kept {
		t.Fatal("the password was not kept, so the test proves nothing")
	}
	if err := os.Remove(calls); err != nil {
		t.Fatal(err)
	}
	abruptEnd(t, g)
	waitGone(t, pid)
	b, _ := os.ReadFile(calls)
	if got, want := string(b), fmt.Sprintf("-n kill -KILL -- -%d askpass=\n", st.PGID); got != want {
		t.Errorf("sudo calls %q, want %q", got, want)
	}
}
