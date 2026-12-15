//go:build windows

package proc

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

const (
	// outsideJobEnv is the marker path for the child that calls KillChildrenOnExit.
	outsideJobEnv = "BACKSCRATCHER_TEST_OUTSIDE_JOB"
	// outsideJobWaitEnv is "pid;marker" for the grandchild started with StartOutsideJob.
	outsideJobWaitEnv = "BACKSCRATCHER_TEST_OUTSIDE_JOB_WAIT"
)

func init() {
	outsideJobReexec = reexecOutsideJob
}

func reexecOutsideJob() bool {
	if v := os.Getenv(outsideJobWaitEnv); v != "" {
		outsideJobGrandchild(v)
		return true
	}
	if v := os.Getenv(outsideJobEnv); v != "" {
		outsideJobChild(v)
		return true
	}
	return false
}

func outsideJobChild(marker string) {
	if err := KillChildrenOnExit(); err != nil {
		fmt.Printf("error: %v\n", err)
		os.Exit(1)
	}
	exe, err := os.Executable()
	if err != nil {
		fmt.Printf("error: %v\n", err)
		os.Exit(1)
	}
	r, w, err := os.Pipe()
	if err != nil {
		fmt.Printf("error: %v\n", err)
		os.Exit(1)
	}
	defer r.Close()
	cmd := exec.Command(exe, "-test.run=^$")
	cmd.Env = append(envWithout(outsideJobEnv, outsideJobWaitEnv), outsideJobWaitEnv+"="+strconv.Itoa(os.Getpid())+";"+marker)
	cmd.Stdin = nil
	cmd.Stdout = w
	cmd.Stderr = nil
	cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NEW_PROCESS_GROUP | windows.CREATE_NO_WINDOW}
	err = StartOutsideJob(cmd)
	w.Close()
	if err != nil {
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			fmt.Printf("error: access denied: %v\n", err)
		} else {
			fmt.Printf("error: %v\n", err)
		}
		os.Exit(1)
	}
	// Anonymous pipes on Windows do not support read deadlines; the test timeout bounds this read.
	line, err := bufio.NewReader(r).ReadString('\n')
	if err != nil || strings.TrimRight(line, "\r\n") != "ready" {
		cmd.Process.Kill()
		cmd.Wait()
		fmt.Printf("error: grandchild said %q (%v)\n", strings.TrimRight(line, "\r\n"), err)
		os.Exit(1)
	}
	fmt.Println("ready")
	time.Sleep(time.Minute)
}

func outsideJobGrandchild(spec string) {
	pidText, marker, ok := strings.Cut(spec, ";")
	pid, err := strconv.ParseUint(pidText, 10, 32)
	if !ok || marker == "" || err != nil || pid == 0 {
		fmt.Println("error: bad wait spec")
		os.Exit(1)
	}
	h, err := windows.OpenProcess(windows.SYNCHRONIZE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		fmt.Printf("error: open process: %v\n", err)
		os.Exit(1)
	}
	defer windows.CloseHandle(h)
	fmt.Println("ready")
	os.Stdout.Close()
	ev, err := windows.WaitForSingleObject(h, windows.INFINITE)
	if err != nil || ev != windows.WAIT_OBJECT_0 {
		os.Exit(1)
	}
	if err := os.WriteFile(marker, []byte("ok\n"), 0o644); err != nil {
		os.Exit(1)
	}
	os.Exit(0)
}

func envWithout(keys ...string) []string {
	skip := map[string]bool{}
	for _, k := range keys {
		skip[k] = true
	}
	var out []string
	for _, e := range os.Environ() {
		name, _, _ := strings.Cut(e, "=")
		if skip[name] {
			continue
		}
		out = append(out, e)
	}
	return out
}

// TestStartOutsideJobSurvivesTerminate kills a process that owns a kill-on-close job and checks
// that a grandchild started with StartOutsideJob still runs and writes its marker.
func TestStartOutsideJobSurvivesTerminate(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	marker := filepath.Join(t.TempDir(), "marker")
	child := exec.Command(exe, "-test.run=^$")
	child.Env = append(os.Environ(), outsideJobEnv+"="+marker)
	stdout, err := child.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := child.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() {
		child.Process.Kill()
		child.Wait()
	}()
	// Anonymous pipes on Windows do not support read deadlines; the test timeout bounds this read.
	line, err := bufio.NewReader(stdout).ReadString('\n')
	if strings.Contains(line, "access denied") {
		t.Skip(strings.TrimSpace(line))
	}
	if err != nil || strings.TrimSpace(line) != "ready" {
		t.Fatalf("child said %q (%v)", strings.TrimRight(line, "\r\n"), err)
	}
	if err := child.Process.Kill(); err != nil {
		t.Fatal(err)
	}
	child.Wait()
	deadline := time.Now().Add(8 * time.Second)
	for {
		if _, err := os.Stat(marker); err == nil {
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("grandchild did not write the marker after the child was killed")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
