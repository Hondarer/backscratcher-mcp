package tools

import (
	"context"
	"fmt"
	"runtime"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/jobs"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

func TestExecRunMaxExec(t *testing.T) {
	d := newLimitDeps(t, 1)
	release := holdExec(t, d)
	defer release()

	start := time.Now()
	_, _, err := d.execRun(context.Background(), nil, quickCommand())
	if time.Since(start) > 3*time.Second {
		t.Fatalf("exec_run took %s at the limit, want an immediate error", time.Since(start))
	}
	want := "too many running commands (1/1, --max-exec); wait for one to finish"
	if err == nil || err.Error() != want {
		t.Fatalf("exec_run error\n got %v\nwant %q", err, want)
	}

	start = time.Now()
	_, _, sudoErr := d.execSudo(context.Background(), nil, ExecSudoInput{Command: "true"})
	if time.Since(start) > 3*time.Second {
		t.Fatalf("exec_sudo took %s at the limit, want an immediate error", time.Since(start))
	}
	if sudoErr == nil || sudoErr.Error() != want {
		t.Fatalf("exec_sudo error\n got %v\nwant %q", sudoErr, want)
	}

	release()
	if got := execRunning(d); got != 0 {
		t.Fatalf("running commands = %d after the call returned", got)
	}
	_, res, err := d.execRun(context.Background(), nil, quickCommand())
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("slot was not returned: err=%v result=%+v", err, res)
	}
}

func TestExecRunMaxExecListsBackgroundJobs(t *testing.T) {
	d := newLimitDeps(t, 1)
	d.Jobs = jobs.NewManager(d.DefaultShell, 1<<20)
	t.Cleanup(func() { d.Jobs.StopAll(5 * time.Second) })
	spec := proc.Spec{Argv: holdCommand().Argv}
	first, err := d.Jobs.Start(spec, jobs.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	second, err := d.Jobs.Start(spec, jobs.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	release := holdExec(t, d)
	defer release()

	_, _, err = d.execRun(context.Background(), nil, quickCommand())
	want := fmt.Sprintf("too many running commands (1/1, --max-exec); wait for one to finish, or stop a background job with job_stop: %s (%s), %s (%s)",
		first.Status().ID, first.Status().Command, second.Status().ID, second.Status().Command)
	if err == nil || err.Error() != want {
		t.Fatalf("error\n got %v\nwant %q", err, want)
	}
}

func TestExecRunMaxExecIgnoresFinishedJobs(t *testing.T) {
	d := newLimitDeps(t, 1)
	d.Jobs = jobs.NewManager(d.DefaultShell, 1<<20)
	t.Cleanup(func() { d.Jobs.StopAll(5 * time.Second) })
	finished, err := d.Jobs.Start(exitCommand(), jobs.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-finished.Done():
	case <-time.After(15 * time.Second):
		t.Fatal("job did not exit")
	}
	release := holdExec(t, d)
	defer release()

	_, _, err = d.execRun(context.Background(), nil, quickCommand())
	want := "too many running commands (1/1, --max-exec); wait for one to finish"
	if err == nil || err.Error() != want {
		t.Fatalf("error\n got %v\nwant %q", err, want)
	}
}

func TestExecRunReleasesSlotWhenStartFails(t *testing.T) {
	d := newLimitDeps(t, 1)
	_, _, err := d.execRun(context.Background(), nil, CommandSpec{Argv: []string{"backscratcher-no-such-program"}})
	if err == nil || strings.Contains(err.Error(), "too many running commands") {
		t.Fatalf("start error = %v", err)
	}
	if got := execRunning(d); got != 0 {
		t.Fatalf("running commands = %d after a failed start", got)
	}
	_, res, err := d.execRun(context.Background(), nil, quickCommand())
	if err != nil || res.ExitCode != 0 {
		t.Fatalf("slot was not returned: err=%v result=%+v", err, res)
	}
}

func TestAcquireExecUnlimited(t *testing.T) {
	d := newLimitDeps(t, 0)
	var releases []func()
	for range 20 { // above the default of 16
		release, err := d.acquireExec()
		if err != nil {
			t.Fatal(err)
		}
		releases = append(releases, release)
	}
	if d.execSlots != nil {
		t.Fatal("MaxExec 0 allocated a semaphore")
	}
	for _, release := range releases {
		release()
	}
}

// holdExec runs a command that holds the single exec slot until release is called.
func holdExec(t *testing.T, d *Deps) (release func()) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		d.execRun(ctx, nil, holdCommand())
	}()
	var once sync.Once
	release = func() {
		once.Do(func() {
			cancel()
			done := make(chan struct{})
			go func() {
				wg.Wait()
				close(done)
			}()
			select {
			case <-done:
			case <-time.After(20 * time.Second):
				t.Errorf("held command did not return")
			}
		})
	}
	t.Cleanup(release)
	waitExecRunning(t, d, 1)
	return release
}

func waitExecRunning(t *testing.T, d *Deps, n int) {
	t.Helper()
	deadline := time.Now().Add(15 * time.Second)
	for time.Now().Before(deadline) {
		if execRunning(d) >= n {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("running commands = %d, want at least %d", execRunning(d), n)
}

func execRunning(d *Deps) int {
	slots := d.execLimiter()
	if slots == nil {
		return 0
	}
	slots.mu.Lock()
	defer slots.mu.Unlock()
	return slots.running
}

func newLimitDeps(t *testing.T, maxExec int) *Deps {
	t.Helper()
	cfg := config.Default()
	cfg.MaxExec = maxExec
	shell := "sh"
	if runtime.GOOS == "windows" {
		shell = "cmd"
	}
	return &Deps{
		Cfg:          cfg,
		Policy:       policy.Unrestricted(),
		DefaultShell: shell,
	}
}

func holdCommand() CommandSpec {
	if runtime.GOOS == "windows" {
		return CommandSpec{Argv: []string{"ping", "-n", "30", "127.0.0.1"}}
	}
	return CommandSpec{Argv: []string{"sleep", "30"}}
}

func quickCommand() CommandSpec {
	if runtime.GOOS == "windows" {
		return CommandSpec{Argv: []string{"cmd", "/d", "/c", "exit", "0"}}
	}
	return CommandSpec{Argv: []string{"true"}}
}

func exitCommand() proc.Spec {
	if runtime.GOOS == "windows" {
		return proc.Spec{Argv: []string{"cmd", "/d", "/c", "exit", "0"}}
	}
	return proc.Spec{Argv: []string{"true"}}
}
