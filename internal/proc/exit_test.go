//go:build linux || windows

package proc

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
)

// exitChildEnv instructs the test binary to spawn a long-running child process and wait to be killed.
const exitChildEnv = "BACKSCRATCHER_TEST_EXIT_CHILD"

// outsideJobReexec runs a Windows re-exec helper and reports whether it did. The Windows test
// replaces it; the helper process then exits from TestMain without running the tests.
var outsideJobReexec = func() bool { return false }

func TestMain(m *testing.M) {
	if ran, code := ServeGroupWatch(); ran {
		os.Exit(code)
	}
	if ran, code := sessionenv.Serve(); ran {
		os.Exit(code)
	}
	if os.Getenv(exitChildEnv) != "" {
		exitChild()
		return
	}
	if outsideJobReexec() {
		return
	}
	os.Exit(m.Run())
}

func exitChild() {
	if err := KillChildrenOnExit(); err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	argv := []string{"sleep", "60"}
	if runtime.GOOS == "windows" {
		argv = []string{"ping", "-n", "60", "127.0.0.1"}
	}
	cmd, err := Command(context.Background(), Spec{Argv: argv}, DefaultShell("powershell"))
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		fmt.Println("error:", err)
		os.Exit(1)
	}
	fmt.Println("pid:", cmd.Process.Pid)
	time.Sleep(time.Minute)
}

// TestChildrenEndWhenKilled verifies that child commands terminate when backscratcher is killed.
func TestChildrenEndWhenKilled(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	parent := exec.Command(exe, "-test.run=^$")
	parent.Env = append(os.Environ(), exitChildEnv+"=1")
	out, _ := parent.StdoutPipe()
	if err := parent.Start(); err != nil {
		t.Fatal(err)
	}
	line, _ := bufio.NewReader(out).ReadString('\n')
	pid, err := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "pid:")))
	if err != nil {
		parent.Process.Kill()
		t.Fatalf("child said %q", line)
	}
	if !Alive(pid) {
		t.Fatalf("command %d is not running", pid)
	}
	parent.Process.Kill() // SIGKILL or TerminateProcess: no chance to clean up
	parent.Wait()
	deadline := time.Now().Add(10 * time.Second)
	for Alive(pid) {
		if time.Now().After(deadline) {
			Signal(pid, "kill")
			t.Fatalf("command %d survived the killed backscratcher", pid)
		}
		time.Sleep(100 * time.Millisecond)
	}
}
