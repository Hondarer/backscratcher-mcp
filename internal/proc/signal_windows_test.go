//go:build windows

package proc

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// child is a process found under the test's root, held open so that its process ID cannot be
// reused while the test waits for it.
type child struct {
	pid uint32
	exe string
	h   windows.Handle
}

// childrenOf opens the children of pid that started at or after created, the rule KillTree uses
// (proc_windows.go), so a process whose parent ID was reused by pid is not counted.
func childrenOf(t *testing.T, pid uint32, created uint64) []child {
	t.Helper()
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(snap)
	var out []child
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if e.ParentProcessID != pid || e.ProcessID == pid {
			continue
		}
		h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, e.ProcessID)
		if err != nil {
			continue // already exited
		}
		if c := creationTime(h); c == 0 || c < created {
			windows.CloseHandle(h)
			continue
		}
		out = append(out, child{e.ProcessID, windows.UTF16ToString(e.ExeFile[:]), h})
	}
	return out
}

func closeChildren(kids []child) {
	for _, k := range kids {
		windows.CloseHandle(k.h)
	}
}

func TestSignalGroupTerminatesDescendants(t *testing.T) {
	// cmd starts a grandchild (ping) and waits for it.
	cmd := exec.Command("cmd.exe", "/d", "/c", "ping -n 60 127.0.0.1 > NUL")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	root := uint32(cmd.Process.Pid)
	// The root is not waited for yet, so its ID still refers to it.
	rh, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, root)
	if err != nil {
		t.Fatal(err)
	}
	rootCreated := creationTime(rh)
	windows.CloseHandle(rh)
	if rootCreated == 0 {
		t.Fatal("no creation time for cmd")
	}
	var kids []child
	defer func() { closeChildren(kids) }()
	hasPing := func() bool {
		return slices.ContainsFunc(kids, func(k child) bool { return strings.EqualFold(k.exe, "PING.EXE") })
	}
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		closeChildren(kids)
		if kids = childrenOf(t, root, rootCreated); hasPing() {
			break
		}
	}
	if !hasPing() {
		t.Fatal("cmd started no ping")
	}
	if err := SignalGroup(cmd.Process.Pid, "kill"); err != nil {
		t.Fatalf("SignalGroup: %v", err)
	}
	cmd.Wait()
	var left []string
	deadline := time.Now().Add(5 * time.Second)
	for _, k := range kids {
		wait := max(time.Until(deadline), 0)
		if ev, err := windows.WaitForSingleObject(k.h, uint32(wait.Milliseconds())); err != nil || ev != windows.WAIT_OBJECT_0 {
			left = append(left, fmt.Sprintf("%d (%s)", k.pid, k.exe))
		}
	}
	if len(left) > 0 {
		t.Fatalf("descendants still running after 5s: %s", strings.Join(left, ", "))
	}
}

// TestKillTreeSkipsReusedChildID ends a child of the tree after killDescendants has listed it and
// starts unrelated processes until one gets the child's ID, then checks that KillTree leaves that
// process running.
func TestKillTreeSkipsReusedChildID(t *testing.T) {
	const maxStarts = 2000
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command("cmd.exe", "/d", "/c", "ping -n 60 127.0.0.1 > NUL")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	root := uint32(cmd.Process.Pid)
	rh, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, root)
	if err != nil {
		t.Fatal(err)
	}
	rootCreated := creationTime(rh)
	windows.CloseHandle(rh)
	// The child's handle is closed at once, so that its ID can be freed and reused below.
	var child uint32
	for deadline := time.Now().Add(10 * time.Second); child == 0 && time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		kids := childrenOf(t, root, rootCreated)
		for _, k := range kids {
			if strings.EqualFold(k.exe, "ping.exe") {
				child = k.pid
			}
		}
		closeChildren(kids)
	}
	if child == 0 {
		t.Fatal("cmd started no ping")
	}
	var reused *exec.Cmd
	var starts int
	var hookErr error
	var childGone bool
	afterSnapshot = func() {
		afterSnapshot = nil
		// The child may already be gone; its ID is then free, and the reuse is forced all the same.
		h, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.SYNCHRONIZE, false, child)
		switch {
		case err == nil:
			windows.TerminateProcess(h, 1)
			windows.WaitForSingleObject(h, windows.INFINITE)
			windows.CloseHandle(h)
		case errors.Is(err, windows.ERROR_INVALID_PARAMETER):
			childGone = true
		default:
			hookErr = err
			return
		}
		// A suspended copy of the test binary never runs, so starting one is cheap.
		for starts < maxStarts {
			starts++
			c := exec.Command(exe, "-test.run=^$")
			c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_SUSPENDED}
			if err := c.Start(); err != nil {
				hookErr = err
				return
			}
			if uint32(c.Process.Pid) == child {
				reused = c
				return
			}
			c.Process.Kill()
			c.Wait()
		}
	}
	defer func() { afterSnapshot = nil }()
	pids, err := KillTree(cmd.Process.Pid)
	if reused != nil {
		defer func() {
			reused.Process.Kill()
			reused.Wait()
		}()
	}
	if hookErr != nil {
		t.Fatalf("forcing the ID reuse: %v", hookErr)
	}
	if err != nil {
		t.Fatalf("KillTree: %v", err)
	}
	if reused == nil {
		t.Skipf("ID %d was not reused within %d starts", child, starts)
	}
	t.Logf("ID %d reused after %d starts (child already gone: %v)", child, starts, childGone)
	if slices.Contains(pids, int(child)) {
		t.Errorf("KillTree = %v, includes the reused ID %d", pids, child)
	}
	if !alive(child) {
		t.Errorf("the unrelated process that reused ID %d was terminated", child)
	}
}

// processCreated returns the creation time of the process with ID pid, or 0 if no process object has
// that ID.
func processCreated(pid uint32) uint64 {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return 0
	}
	defer windows.CloseHandle(h)
	return creationTime(h)
}

// TestKillTreeHoldsTerminatedHandles checks that the processes KillTree terminates keep their IDs
// until it returns: during its second pass, after they have exited and the test has closed its own
// handles, each ID still refers to the same process object, and soon after KillTree returns it no
// longer does. The tree is cmd, a second cmd and ping; the root is left out because exec.Cmd holds
// its handle.
func TestKillTreeHoldsTerminatedHandles(t *testing.T) {
	cmd := exec.Command("cmd.exe", "/d", "/c", "cmd.exe /d /c ping -n 60 127.0.0.1 > NUL")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	root := uint32(cmd.Process.Pid)
	// find returns the child of pid named exe, or 0. The test's handles are closed at once, so that
	// only KillTree's handles can keep the IDs.
	find := func(pid uint32, exe string) uint32 {
		kids := childrenOf(t, pid, processCreated(pid))
		defer closeChildren(kids)
		for _, k := range kids {
			if strings.EqualFold(k.exe, exe) {
				return k.pid
			}
		}
		return 0
	}
	var tree []uint32
	for deadline := time.Now().Add(10 * time.Second); tree == nil && time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if kid := find(root, "cmd.exe"); kid != 0 {
			if grandkid := find(kid, "ping.exe"); grandkid != 0 {
				tree = []uint32{kid, grandkid}
			}
		}
	}
	if tree == nil {
		t.Fatal("the tree cmd, cmd, ping did not start")
	}
	created := make([]uint64, len(tree))
	for i, pid := range tree {
		if created[i] = processCreated(pid); created[i] == 0 {
			t.Fatalf("process %d: no creation time", pid)
		}
	}
	calls := 0
	var hookErrs []string
	afterSnapshot = func() {
		calls++
		if calls != 2 {
			return
		}
		for i, pid := range tree {
			h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
			if err != nil {
				hookErrs = append(hookErrs, fmt.Sprintf("ID %d was released during the walk: open process: %v", pid, err))
				continue
			}
			ev, _ := windows.WaitForSingleObject(h, 5000)
			windows.CloseHandle(h)
			if ev != windows.WAIT_OBJECT_0 {
				hookErrs = append(hookErrs, fmt.Sprintf("process %d did not exit", pid))
			} else if got := processCreated(pid); got != created[i] {
				hookErrs = append(hookErrs, fmt.Sprintf("ID %d no longer refers to the terminated process during the walk", pid))
			}
		}
	}
	defer func() { afterSnapshot = nil }()
	pids, err := KillTree(cmd.Process.Pid)
	afterSnapshot = nil
	if err != nil {
		t.Fatalf("KillTree: %v", err)
	}
	for _, pid := range tree {
		if !slices.Contains(pids, int(pid)) {
			t.Fatalf("KillTree = %v, does not include %d", pids, pid)
		}
	}
	if calls < 2 {
		t.Fatalf("KillTree took %d snapshots, want at least 2", calls)
	}
	for _, e := range hookErrs {
		t.Error(e)
	}
	// Another process may still hold a handle for a short time after KillTree returns.
	for i, pid := range tree {
		for deadline := time.Now().Add(5 * time.Second); processCreated(pid) == created[i]; time.Sleep(50 * time.Millisecond) {
			if time.Now().After(deadline) {
				t.Errorf("ID %d still refers to the terminated process after KillTree returned", pid)
				break
			}
		}
	}
}

func TestSignalNoProcessAndUnsupported(t *testing.T) {
	cmd := exec.Command("cmd.exe", "/d", "/c", "exit 0")
	if err := cmd.Run(); err != nil {
		t.Fatal(err)
	}
	// The process object of a just-exited process may still be open elsewhere; then Signal reports
	// success because the process is no longer running.
	if err := Signal(cmd.Process.Pid, "kill"); err != nil && !errors.Is(err, errNoProcess) {
		t.Errorf("Signal on an exited process = %v, want nil or errNoProcess", err)
	}
	// Process IDs are multiples of 4 and far below this value.
	if err := Signal(0x3FFFFFFC, "kill"); !errors.Is(err, errNoProcess) {
		t.Errorf("Signal on a nonexistent process = %v, want errNoProcess", err)
	}
	if err := SignalGroup(cmd.Process.Pid, "term"); err == nil {
		t.Error("SignalGroup with term succeeded, want an error")
	}
}

// alive reports whether pid refers to a running process.
func alive(pid uint32) bool {
	h, err := windows.OpenProcess(windows.SYNCHRONIZE, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	ev, _ := windows.WaitForSingleObject(h, 0)
	return ev == uint32(windows.WAIT_TIMEOUT)
}
