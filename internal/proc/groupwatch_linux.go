package proc

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"os/signal"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"
)

// The group watcher is a process that ends the recorded groups and sessions when backscratcher ends
// without doing so itself (kill -9). It is this executable, started again with a hidden argument.
//
// It learns of the end from a pipe whose write end only backscratcher holds. The kernel closes that
// end however backscratcher ends, so nothing is polled and no process ID is compared.
//
// It is never told the sudo passwords that Groups keeps, so that they stay in the memory of one
// process. It can therefore end root groups with sudo -n only.
const (
	groupWatchArg = "__group-watch"
	// groupWatchName is the process name (comm, at most 15 bytes) and argv[0]. It differs from
	// backscratcher so that pkill or killall of that name leaves the watcher to do its work.
	groupWatchName = "bs-group-watch"
)

// groupWatchCloseWait is how long Close waits for the watcher to end.
const groupWatchCloseWait = 2 * time.Second

// servesGroupWatch is set once main has called ServeGroupWatch. Any other executable, such as a test
// binary, would run its normal startup instead of the watcher, so it is never started as one.
var servesGroupWatch bool

// ServeGroupWatch runs the group watcher when this process was started as one. ran is true in that
// case and the caller must exit with code. main calls it before anything else.
func ServeGroupWatch() (ran bool, code int) {
	if len(os.Args) < 2 || os.Args[1] != groupWatchArg {
		servesGroupWatch = true
		return false, 0
	}
	// Started by hand, it would ignore Ctrl+C on the terminal.
	if fi, err := os.Stdin.Stat(); err != nil || fi.Mode()&os.ModeNamedPipe == 0 {
		return true, 2
	}
	signal.Ignore(syscall.SIGHUP, syscall.SIGINT, syscall.SIGTERM)
	closeInherited()
	// Set last: the name tells that the watcher is ready. Without /proc the name stays "exe".
	os.WriteFile("/proc/self/comm", []byte(groupWatchName), 0)
	if err := watchGroups(os.Stdin); err != nil {
		return true, 1
	}
	return true, 0
}

// watchGroups keeps the record that updates describes and kills what is in it at the end of updates.
// After a read error backscratcher may still be running, so nothing is killed.
func watchGroups(updates io.Reader) error {
	g := NewGroups()
	r := bufio.NewReader(updates)
	for {
		line, err := r.ReadString('\n')
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		g.apply(line)
	}
	g.KillAll()
	return nil
}

// closeInherited closes the descriptors that backscratcher itself was started with, besides the
// standard ones: held here, they could keep an SSH session open. Those the Go runtime opened are
// close-on-exec and stay.
func closeInherited() {
	entries, _ := os.ReadDir("/proc/self/fd")
	for _, e := range entries {
		fd, err := strconv.Atoi(e.Name())
		if err != nil || fd <= 2 {
			continue
		}
		if flags, err := unix.FcntlInt(uintptr(fd), unix.F_GETFD, 0); err == nil && flags&unix.FD_CLOEXEC == 0 {
			syscall.Close(fd)
		}
	}
}

// addLine and removeLine are the updates sent to the watcher, and apply is how it follows them. They
// carry no password.
func addLine(id int, e group) string {
	line := "add " + strconv.Itoa(id)
	if e.session {
		line += " session"
	}
	if e.elevated {
		line += " elevated"
	}
	return line + "\n"
}

func removeLine(id int) string { return "remove " + strconv.Itoa(id) + "\n" }

func (g *Groups) apply(line string) {
	f := strings.Fields(line)
	if len(f) < 2 {
		return
	}
	id, err := strconv.Atoi(f[1])
	if err != nil {
		return
	}
	switch f[0] {
	case "add":
		g.ids[id] = group{session: slices.Contains(f[2:], "session"), elevated: slices.Contains(f[2:], "elevated")}
	case "remove":
		delete(g.ids, id)
	}
}

// groupWatch is backscratcher's side of the watcher. Its methods are called with Groups.mu held, so
// the updates reach the watcher in the order of the record. A nil groupWatch does nothing.
type groupWatch struct {
	groups *Groups
	exe    string

	started bool
	off     bool // failed or closed: no more updates, and no new watcher
	cmd     *exec.Cmd
	pipe    *os.File
	exited  chan struct{} // closed when the watcher has been reaped
}

// Watch makes the first recorded group start the group watcher, which ends the recorded groups and
// sessions if backscratcher ends without calling Close. Call it before the first Add. The executable
// must call ServeGroupWatch at the start of main.
func (g *Groups) Watch() {
	g.mu.Lock()
	defer g.mu.Unlock()
	// /proc/self/exe is the running file even after it was replaced or removed.
	g.watch = &groupWatch{groups: g, exe: "/proc/self/exe"}
}

func (w *groupWatch) add(id int, e group) {
	if w == nil || w.off || !safeGroupID(id) {
		return
	}
	if !w.started {
		w.started = true
		if err := w.start(); err != nil {
			w.fail(err)
			return
		}
	}
	w.send(addLine(id, e))
}

func (w *groupWatch) remove(id int) {
	if w == nil || w.off || !w.started {
		return
	}
	w.send(removeLine(id))
}

func (w *groupWatch) start() error {
	if !servesGroupWatch {
		return errors.New("this program cannot run as the group watcher")
	}
	r, pipe, err := os.Pipe() // both ends are close-on-exec: no child gets the write end
	if err != nil {
		return err
	}
	defer r.Close()
	cmd := exec.Command(w.exe)
	cmd.Args = []string{groupWatchName, groupWatchArg, fmt.Sprintf("backscratcher[%d]", os.Getpid())}
	cmd.Stdin = r                                   // standard output and error stay the null device
	cmd.Env = []string{"PATH=" + os.Getenv("PATH")} // to find sudo
	cmd.Dir = "/"
	// No parent-death signal: the watcher must outlive backscratcher.
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	if err := cmd.Start(); err != nil {
		pipe.Close()
		return err
	}
	w.cmd, w.pipe, w.exited = cmd, pipe, make(chan struct{})
	go func() {
		cmd.Wait()
		close(w.exited)
		w.groups.mu.Lock()
		defer w.groups.mu.Unlock()
		w.fail(fmt.Errorf("the group watcher ended: %s", cmd.ProcessState))
	}()
	return nil
}

// send writes one update without ever waiting: a full pipe means that the watcher is stuck. A line is
// shorter than PIPE_BUF, so it is written whole or not at all.
func (w *groupWatch) send(line string) {
	conn, err := w.pipe.SyscallConn()
	if err != nil {
		w.fail(err)
		return
	}
	var writeErr error
	err = conn.Write(func(fd uintptr) bool {
		for {
			if _, writeErr = syscall.Write(int(fd), []byte(line)); writeErr != syscall.EINTR {
				return true
			}
		}
	})
	if err = errors.Join(err, writeErr); err != nil {
		w.fail(fmt.Errorf("tell the group watcher: %w", err))
	}
}

// fail gives up the watcher and logs it once. Commands go on without it.
func (w *groupWatch) fail(err error) {
	if w.off {
		return
	}
	w.off = true
	// In the background, so that a standard error nobody reads does not block commands (Groups.mu).
	go log.Printf("warning: commands may outlive backscratcher if it is killed: %v", err)
	if w.cmd == nil {
		return
	}
	// The pipe closes only after the watcher is gone: it would take the end of its input for the end
	// of backscratcher and kill commands that are still in use.
	w.cmd.Process.Kill()
	go func() {
		<-w.exited
		w.pipe.Close()
	}()
}

// Close ends the group watcher and waits for it, for a short time. Call it after KillAll: the watcher
// kills what is still recorded.
func (g *Groups) Close() {
	if g == nil {
		return
	}
	g.mu.Lock()
	w := g.watch
	if w == nil || w.off || !w.started {
		if w != nil {
			w.off = true
		}
		g.mu.Unlock()
		return
	}
	w.off = true
	w.pipe.Close()
	empty := len(g.ids) == 0
	g.mu.Unlock()
	select {
	case <-w.exited:
	case <-time.After(groupWatchCloseWait):
		if empty { // stuck, with nothing to kill
			w.cmd.Process.Kill()
		}
	}
}
