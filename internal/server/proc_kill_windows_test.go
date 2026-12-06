//go:build windows

package server

import (
	"os/exec"
	"slices"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// childOf returns the first process whose parent is pid, or 0.
func childOf(t *testing.T, pid int) int {
	t.Helper()
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(snap)
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if int(e.ParentProcessID) == pid {
			return int(e.ProcessID)
		}
	}
	return 0
}

// proc_kill with tree reports every process it terminated: the root, its child and its grandchild.
func TestProcKillTreeReportsDescendants(t *testing.T) {
	cmd := exec.Command("cmd.exe", "/d", "/c", "cmd.exe /d /c ping -n 60 127.0.0.1 > NUL")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	defer cmd.Process.Kill()
	root := cmd.Process.Pid
	var child, grandchild int
	for deadline := time.Now().Add(10 * time.Second); time.Now().Before(deadline); time.Sleep(100 * time.Millisecond) {
		if child = childOf(t, root); child != 0 {
			if grandchild = childOf(t, child); grandchild != 0 {
				break
			}
		}
	}
	if grandchild == 0 {
		t.Fatalf("the tree did not start (child %d)", child)
	}
	cs := connect(t)
	out := testutil.Call[struct {
		Signaled []int `json:"signaled"`
	}](t, cs, "proc_kill", map[string]any{"pid": root, "tree": true})
	cmd.Wait()
	for _, pid := range []int{root, child, grandchild} {
		if !slices.Contains(out.Signaled, pid) {
			t.Errorf("signaled %v lacks %d (root %d, child %d, grandchild %d)", out.Signaled, pid, root, child, grandchild)
		}
	}
}
