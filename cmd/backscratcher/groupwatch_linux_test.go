package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/procfs"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// These tests run the real backscratcher --mcp and end it with SIGKILL, after which only the group
// watcher (internal/proc/groupwatch_linux.go) can end what its commands left behind.

const (
	watchWait    = 30 * time.Second
	watcherName  = "bs-group-watch"
	watchWarning = "warning: commands may outlive backscratcher if it is killed"
)

func serverCommand(t *testing.T) *exec.Cmd {
	t.Helper()
	return exec.Command(build(t), "--mcp", "--no-log", "--allow-write")
}

// tool calls a tool that must succeed and decodes its structured output into out.
func (tg *target) tool(t *testing.T, name string, args map[string]any, out any) {
	t.Helper()
	res := tg.call(t, "tools/call", map[string]any{"name": name, "arguments": args})
	var m struct {
		Result struct {
			IsError           bool            `json:"isError"`
			StructuredContent json.RawMessage `json:"structuredContent"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(res), &m); err != nil || m.Result.IsError || m.Result.StructuredContent == nil {
		t.Fatalf("%s: %v: %s", name, err, res)
	}
	if err := json.Unmarshal(m.Result.StructuredContent, out); err != nil {
		t.Fatal(err)
	}
}

// killGroupAfter kills at the end of the test what is left in the process group led by pid.
func killGroupAfter(t *testing.T, pid int) {
	t.Cleanup(func() { syscall.Kill(-pid, syscall.SIGKILL) })
}

// startJob starts a job and returns the process ID of its first process.
func (tg *target) startJob(t *testing.T, args map[string]any) int {
	t.Helper()
	var out struct {
		PID int `json:"pid"`
	}
	tg.tool(t, "job_start", args, &out)
	if out.PID <= 0 {
		t.Fatal("job_start returned no pid")
	}
	killGroupAfter(t, out.PID)
	return out.PID
}

// kill ends the server as kill -9 does.
func (tg *target) kill() {
	tg.cmd.Process.Kill()
	tg.cmd.Wait()
}

// children lists the processes that pid started and that have not ended.
func children(pid int) (names map[int]string) {
	names = map[int]string{}
	pids, _ := procfs.PIDs()
	for _, p := range pids {
		if st, ok := procfs.ReadStat(p); ok && st.PPID == pid && st.State != "Z" {
			names[p] = st.Name
		}
	}
	return names
}

// watcher waits until the watcher of the server is ready and returns its process ID.
func (tg *target) watcher(t *testing.T) int {
	t.Helper()
	var pid int
	testutil.WaitFor(t, watchWait, "the server has no group watcher", func() bool {
		for p, name := range children(tg.cmd.Process.Pid) {
			if name == watcherName {
				pid = p
				return true
			}
		}
		return false
	})
	t.Cleanup(func() { syscall.Kill(pid, syscall.SIGKILL) })
	return pid
}

// ended reports whether pid is gone. A zombie counts, as the init of a container may not reap it.
func ended(pid int) bool {
	if errors.Is(syscall.Kill(pid, 0), syscall.ESRCH) {
		return true
	}
	st, ok := procfs.ReadStat(pid)
	return !ok || st.State == "Z"
}

func waitEnded(t *testing.T, what string, pid int) {
	t.Helper()
	testutil.WaitFor(t, watchWait, what+" is still running", func() bool { return ended(pid) })
}

// Every row of the table "Result after an abrupt end on Linux" in docs/en/development.md, for
// terminal and pipe jobs.
func TestAbruptEndOfJobs(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Skip("needs bash for job control without a terminal")
	}
	dir := t.TempDir()
	rows := []struct {
		name    string
		command string // %s is a shell script that writes its process ID and sleeps
		// Where the process must be, so that the row tests what it says.
		ownGroup, ownSession bool
		survives             func(pty bool) bool
	}{
		{"background", `sh -c '%s' &`, false, false, func(bool) bool { return false }},
		{"ignoring SIGHUP", `nohup sh -c '%s' >/dev/null 2>&1 &`, false, false, func(bool) bool { return false }},
		{"job control", `set -m; sh -c '%s' &`, true, false, func(pty bool) bool { return !pty }},
		{"setsid", `setsid sh -c '%s' &`, true, true, func(bool) bool { return true }},
	}
	type left struct {
		name     string
		pid      int
		survives bool
	}
	var all []left
	tg := startCommand(t, serverCommand(t))
	for i, row := range rows {
		for _, pty := range []bool{true, false} {
			name := fmt.Sprintf("%s (pty %t)", row.name, pty)
			file := filepath.Join(dir, fmt.Sprintf("%d-%t", i, pty))
			script := fmt.Sprintf("echo $$ >%s; exec sleep 300", file)
			job := tg.startJob(t, map[string]any{"command": fmt.Sprintf(row.command, script) + " wait", "shell": "bash", "pty": pty})
			pid := readPID(t, file)
			st, ok := procfs.ReadStat(pid)
			if !ok {
				t.Fatalf("%s: the process ended early", name)
			}
			// The server gives a pipe job a group of its own, but no session.
			sameSession := st.Session == job
			if !pty {
				server, _ := procfs.ReadStat(tg.cmd.Process.Pid)
				sameSession = st.Session == server.Session
			}
			if (st.PGID != job) != row.ownGroup || sameSession == row.ownSession {
				t.Fatalf("%s: process %d of job %d is in group %d and session %d (%s)", name, pid, job, st.PGID, st.Session, bash)
			}
			all = append(all, left{name, pid, row.survives(pty)})
		}
	}
	watcher := tg.watcher(t)
	for _, l := range all {
		if ended(l.pid) {
			t.Fatalf("%s: the process ended during the session", l.name)
		}
	}
	tg.kill()
	waitEnded(t, "the group watcher", watcher)
	for _, l := range all {
		if !l.survives {
			waitEnded(t, l.name+": the background process", l.pid)
		}
	}
	for _, l := range all {
		if l.survives && ended(l.pid) {
			t.Errorf("%s: the process ended, although it left the job", l.name)
		}
	}
}

// Processes started by exec_run end too, both of a call in progress and of one that has returned.
func TestAbruptEndOfExecRun(t *testing.T) {
	tg := startCommand(t, serverCommand(t))
	var out struct {
		Stdout string `json:"stdout"`
	}
	tg.tool(t, "exec_run", map[string]any{"command": "sleep 300 >/dev/null 2>&1 & echo $!"}, &out)
	returned, err := strconv.Atoi(strings.TrimSpace(out.Stdout))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { syscall.Kill(returned, syscall.SIGKILL) })

	file := filepath.Join(t.TempDir(), "pid")
	tg.request(t, "tools/call", map[string]any{"name": "exec_run", "arguments": map[string]any{
		"command": fmt.Sprintf("sh -c 'echo $$ >%s; sleep 300; :' & wait", file)}})
	child := readPID(t, file)
	var grandchild int
	testutil.WaitFor(t, watchWait, "the command has no grandchild", func() bool {
		for grandchild = range children(child) {
			return true
		}
		return false
	})
	t.Cleanup(func() { syscall.Kill(grandchild, syscall.SIGKILL) })
	watcher := tg.watcher(t)
	// The server records a command just after it has started it. Another call gives it that moment.
	tg.tool(t, "exec_run", map[string]any{"command": "true"}, &out)
	if ended(returned) || ended(child) || ended(grandchild) {
		t.Fatal("a background process ended during the session")
	}
	tg.kill()
	waitEnded(t, "the group watcher", watcher)
	waitEnded(t, "the background process of the call that had returned", returned)
	waitEnded(t, "the child of the call in progress", child)
	waitEnded(t, "the grandchild of the call in progress", grandchild)
}

// A root process that exec_sudo left ends where sudo asks for no password.
func TestAbruptEndOfExecSudo(t *testing.T) {
	if exec.Command("sudo", "-n", "true").Run() != nil {
		t.Skip("needs sudo without a password")
	}
	tg := startCommand(t, serverCommand(t))
	var out struct {
		Stdout string `json:"stdout"`
	}
	tg.tool(t, "exec_sudo", map[string]any{"command": "sleep 300 >/dev/null 2>&1 & echo $!"}, &out)
	pid, err := strconv.Atoi(strings.TrimSpace(out.Stdout))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if !ended(pid) {
			exec.Command("sudo", "-n", "kill", "-KILL", strconv.Itoa(pid)).Run()
		}
	})
	if err := syscall.Kill(pid, 0); err != syscall.EPERM {
		t.Fatalf("signaling the root process: %v, want EPERM", err)
	}
	tg.kill()
	waitEnded(t, "the root process", pid)
}

// The watcher ends with the server, however the server ends.
func TestGroupWatcherEndsWithServer(t *testing.T) {
	binary := build(t)
	for _, c := range []struct {
		name string
		end  func(*target)
	}{
		{"end of input", func(tg *target) { tg.stdin.Close() }},
		{"SIGTERM", func(tg *target) { tg.cmd.Process.Signal(syscall.SIGTERM) }},
		{"SIGKILL", func(tg *target) { tg.cmd.Process.Kill() }},
	} {
		t.Run(c.name, func(t *testing.T) {
			cmd := exec.Command(binary, "--mcp", "--no-log", "--allow-write")
			var stderr syncBuffer
			cmd.Stderr = &stderr
			tg := startCommand(t, cmd)
			pid := tg.startLeftover(t)
			watcher := tg.watcher(t)
			c.end(tg)
			exited := make(chan struct{})
			go func() { cmd.Wait(); close(exited) }()
			select {
			case <-exited:
			case <-time.After(watchWait):
				t.Fatal("the server did not exit")
			}
			waitEnded(t, "the group watcher", watcher)
			waitEnded(t, "the background process", pid)
			if strings.Contains(stderr.String(), watchWarning) {
				t.Errorf("unexpected warning: %s", stderr.String())
			}
		})
	}
}

// The watcher is started by the first command, once, and not by other tools.
func TestGroupWatcherStartsWithFirstCommand(t *testing.T) {
	tg := startCommand(t, serverCommand(t))
	var out map[string]any
	tg.call(t, "tools/list", map[string]any{})
	tg.tool(t, "sys_get_info", map[string]any{}, &out)
	tg.tool(t, "fs_stat", map[string]any{"path": "/"}, &out)
	if c := children(tg.cmd.Process.Pid); len(c) != 0 {
		t.Fatalf("processes before the first command: %v", c)
	}
	tg.tool(t, "exec_run", map[string]any{"command": "true"}, &out)
	first := tg.watcher(t)
	tg.tool(t, "exec_run", map[string]any{"command": "true"}, &out)
	if c := children(tg.cmd.Process.Pid); len(c) != 1 || c[first] != watcherName {
		t.Errorf("processes after two commands: %v, want only %d (%s)", c, first, watcherName)
	}
}

// Commands run when the watcher cannot be started, and the warning is printed once.
func TestGroupWatcherCannotStart(t *testing.T) {
	cmd := serverCommand(t)
	var stderr syncBuffer
	cmd.Stderr = &stderr
	tg := startCommand(t, cmd)
	// The running file may no longer be executed, so starting it again fails (for root as well).
	if err := os.Chmod(cmd.Path, 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 {
		var out struct {
			Stdout string `json:"stdout"`
		}
		tg.tool(t, "exec_run", map[string]any{"command": "echo works"}, &out)
		if out.Stdout != "works\n" {
			t.Errorf("stdout %q", out.Stdout)
		}
	}
	if c := children(tg.cmd.Process.Pid); len(c) != 0 {
		t.Errorf("processes left: %v", c)
	}
	pid := tg.startLeftover(t)
	tg.stdin.Close()
	tg.waitExit(t, pid)
	if n := strings.Count(stderr.String(), watchWarning); n != 1 {
		t.Errorf("%d warnings, want 1: %s", n, stderr.String())
	}
}

// openFiles returns what the descriptors of pid refer to.
func openFiles(t *testing.T, pid int) map[int]string {
	t.Helper()
	dir := fmt.Sprintf("/proc/%d/fd", pid)
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	files := map[int]string{}
	for _, e := range entries {
		fd, _ := strconv.Atoi(e.Name())
		if link, err := os.Readlink(filepath.Join(dir, e.Name())); err == nil {
			files[fd] = link
		}
	}
	return files
}

// Commands do not get the pipe that tells the watcher of the end, and the watcher holds nothing of
// the server or of commands: not the standard input and output (the SSH session), not a descriptor
// that the server was started with, not a pipe or terminal of a command.
func TestGroupWatcherDescriptors(t *testing.T) {
	cmd := serverCommand(t)
	inherited, held, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer inherited.Close()
	cmd.ExtraFiles = []*os.File{held} // descriptor 3 of the server
	stderr, stderrW, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer stderr.Close()
	cmd.Stderr = stderrW
	tg := startCommand(t, cmd)
	held.Close()
	stderrW.Close()

	commands := map[string]int{}
	commands["pipe job before the watcher"] = tg.startJob(t, map[string]any{"command": "sleep 300; :", "stdin_open": true})
	watcher := tg.watcher(t)
	file := filepath.Join(t.TempDir(), "pid")
	tg.request(t, "tools/call", map[string]any{"name": "exec_run", "arguments": map[string]any{
		"command": fmt.Sprintf("echo $$ >%s; sleep 300; :", file)}})
	commands["exec_run"] = readPID(t, file)
	killGroupAfter(t, commands["exec_run"])
	commands["pipe job"] = tg.startJob(t, map[string]any{"command": "sleep 300; :", "stdin_open": true})
	commands["pty job"] = tg.startJob(t, map[string]any{"command": "sleep 300; :", "pty": true})

	server, watch := openFiles(t, tg.cmd.Process.Pid), openFiles(t, watcher)
	if !strings.HasPrefix(watch[0], "pipe:") || watch[1] != os.DevNull || watch[2] != os.DevNull {
		t.Errorf("standard descriptors of the watcher: %q %q %q", watch[0], watch[1], watch[2])
	}
	var writeEnds []int
	ofServer := map[string]int{}
	for fd, name := range server {
		if name == watch[0] {
			writeEnds = append(writeEnds, fd)
		} else if !strings.HasPrefix(name, "anon_inode:") && name != os.DevNull {
			ofServer[name] = fd
		}
	}
	if len(writeEnds) != 1 {
		t.Errorf("the server holds the watcher's pipe as descriptors %v, want one", writeEnds)
	}
	for fd, name := range watch {
		if s, ok := ofServer[name]; ok && !strings.HasPrefix(name, "/sys/") {
			t.Errorf("descriptor %d of the watcher is descriptor %d of the server (%s)", fd, s, name)
		}
	}
	for name, pid := range commands {
		for fd, file := range openFiles(t, pid) {
			if file == watch[0] || file == server[0] || file == server[1] || file == server[2] {
				t.Errorf("%s: descriptor %d is %s, a pipe of the server", name, fd, file)
			}
		}
	}

	// Everything the server held reaches its end, as an SSH session needs to close.
	tg.cmd.Process.Kill()
	for name, r := range map[string]io.Reader{"standard output": tg.stdout, "standard error": stderr, "descriptor 3": inherited} {
		eof := make(chan struct{})
		go func() { io.Copy(io.Discard, r); close(eof) }()
		select {
		case <-eof:
		case <-time.After(watchWait):
			t.Errorf("%s of the server is still open after its end", name)
		}
	}
	waitEnded(t, "the group watcher", watcher)
	for name, pid := range commands {
		waitEnded(t, name, pid)
	}
}

// The watcher is not hit by what ends backscratcher by its name or its terminal, and ps shows whose
// it is.
func TestGroupWatcherIsIndependent(t *testing.T) {
	tg := startCommand(t, serverCommand(t))
	pid := tg.startLeftover(t)
	watcher := tg.watcher(t)
	st, ok := procfs.ReadStat(watcher)
	if !ok || st.Session != watcher || st.PGID != watcher {
		t.Errorf("the watcher %d is in session %d and group %d, want its own", watcher, st.Session, st.PGID)
	}
	cmdline, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", watcher))
	if want := fmt.Sprintf("backscratcher[%d]", tg.cmd.Process.Pid); !strings.Contains(string(cmdline), want) {
		t.Errorf("command line %q does not name %s", cmdline, want)
	}
	environ, _ := os.ReadFile(fmt.Sprintf("/proc/%d/environ", watcher))
	if env := strings.TrimSuffix(string(environ), "\x00"); strings.Contains(env, "\x00") || !strings.HasPrefix(env, "PATH=") {
		t.Errorf("environment %q, want only PATH", environ)
	}
	for _, sig := range []syscall.Signal{syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM} {
		if err := syscall.Kill(watcher, sig); err != nil {
			t.Errorf("%v: %v", sig, err)
		}
	}
	tg.kill()
	waitEnded(t, "the background process", pid)
	waitEnded(t, "the group watcher", watcher)
}
