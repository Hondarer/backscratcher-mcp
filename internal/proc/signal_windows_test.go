//go:build windows

package proc

import (
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"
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
