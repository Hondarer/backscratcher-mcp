//go:build windows

package remotedns

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/windows"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

const watchReadyTimeout = 5 * time.Second

const watcherCreationFlags = windows.CREATE_BREAKAWAY_FROM_JOB | windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW

// ServeWatch runs the hidden remote DNS cleanup watcher when BACKSCRATCHER_REMOTE_DNS_WATCH
// is set. ran is true when this process is that watcher and the caller must exit with code.
// An unset variable returns false so normal startup continues. A set but invalid value exits
// with status 1 and writes nothing.
func ServeWatch() (bool, int) {
	spec, ok := os.LookupEnv(watchEnv)
	if !ok {
		return false, 0
	}
	parsed, err := parseWatchSpec(spec)
	if err != nil {
		return true, 1
	}
	if err := runWatch(parsed); err != nil {
		return true, 1
	}
	return true, 0
}

// runWatch holds a handle to the watched process, signals readiness, and after that process
// exits removes the rule it was given. A failed wait does not clean up: the process may still
// be running. The watcher writes nothing except the ready line.
func runWatch(spec watchSpec) error {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, spec.pid)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(h)
	fmt.Println("ready")
	os.Stdout.Close()
	ev, err := windows.WaitForSingleObject(h, windows.INFINITE)
	if err != nil || ev != windows.WAIT_OBJECT_0 {
		if err != nil {
			return err
		}
		return fmt.Errorf("wait for process %d: event %d", spec.pid, ev)
	}
	return cleanupWatched(spec)
}

// startCleanupWatcher starts this executable as the watcher and waits until it holds the process
// handle. Stdin and stderr are the null device. ExtraFiles stays empty so the child inherits no
// handle beyond those standard handles. On failure the child is killed when it has started;
// the caller keeps the resolver settings and logs the failure.
func startCleanupWatcher(rule string, routeAdded bool) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	spec := formatWatchSpec(os.Getpid(), rule, routeAdded)
	if _, err := parseWatchSpec(spec); err != nil {
		return fmt.Errorf("internal watch specification: %w", err)
	}
	r, w, err := os.Pipe()
	if err != nil {
		return err
	}
	defer r.Close()
	// proc.Local is the child-process entry. Its stdio is replaced before start: NUL for stdin
	// and stderr, and a pipe that carries only the ready line.
	cmd := proc.Local(context.Background(), exe)
	cmd.Env = append(envWithout(os.Environ(), watchEnv), watchEnv+"="+spec)
	cmd.Stdin = nil
	cmd.Stdout = w
	cmd.Stderr = nil
	cmd.ExtraFiles = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: watcherCreationFlags}
	if err := proc.StartOutsideJob(cmd); err != nil {
		w.Close()
		if cmd.Process != nil {
			killWatcher(cmd)
		}
		return err
	}
	w.Close()
	if err := waitWatcherReady(r, cmd); err != nil {
		return err
	}
	_ = cmd.Process.Release()
	return nil
}

// waitWatcherReady reads the ready line within watchReadyTimeout. An anonymous pipe on Windows
// does not support read deadlines, so the read runs in a goroutine; on timeout, killing the
// watcher closes the write end and ends that read.
func waitWatcherReady(r *os.File, cmd *exec.Cmd) error {
	type result struct {
		line string
		err  error
	}
	done := make(chan result, 1)
	go func() {
		line, err := bufio.NewReader(r).ReadString('\n')
		done <- result{line, err}
	}()
	var res result
	select {
	case res = <-done:
	case <-time.After(watchReadyTimeout):
		killWatcher(cmd)
		<-done
		return errors.New("timed out waiting for the watcher")
	}
	if res.err != nil && !errors.Is(res.err, io.EOF) {
		killWatcher(cmd)
		return fmt.Errorf("watcher readiness: %w", res.err)
	}
	if line := strings.TrimRight(res.line, "\r\n"); line != "ready" {
		killWatcher(cmd)
		return fmt.Errorf("watcher sent %q", line)
	}
	return nil
}

func killWatcher(cmd *exec.Cmd) {
	if cmd.Process == nil {
		return
	}
	cmd.Process.Kill()
	cmd.Wait()
}

func envWithout(env []string, key string) []string {
	prefix := key + "="
	out := make([]string, 0, len(env))
	for _, e := range env {
		if !strings.HasPrefix(e, prefix) {
			out = append(out, e)
		}
	}
	return out
}
