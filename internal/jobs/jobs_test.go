package jobs

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// TestInitialStdinOrder checks that input sent right after Start never overtakes the initial stdin.
// A Write that arrives while that input is still being written is rejected instead of passing it;
// retry until the initial write has finished. The race was intermittent, so the sequence is repeated.
func TestInitialStdinOrder(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses cat")
	}
	m := NewManager(proc.DefaultShell("powershell"), 1<<20)
	defer m.StopAll(5 * time.Second)
	for i := range 50 {
		j, err := m.Start(proc.Spec{Argv: []string{"cat"}}, StartOptions{Stdin: "first\n", KeepStdin: true})
		if err != nil {
			t.Fatal(err)
		}
		deadline := time.Now().Add(5 * time.Second)
		for {
			err = j.Write("second\n", 5*time.Second)
			if err == nil || !strings.Contains(err.Error(), "still being written") {
				break
			}
			if time.Now().After(deadline) {
				t.Fatal(i, err)
			}
			time.Sleep(5 * time.Millisecond)
		}
		if err != nil {
			t.Fatal(i, err)
		}
		if err = j.CloseStdin(); err != nil {
			t.Fatal(i, err)
		}
		select {
		case <-j.Done():
		case <-time.After(10 * time.Second):
			t.Fatalf("run %d: cat did not end after stdin closed", i)
		}
		if out, _, _ := j.Read(0, 1<<10); out != "first\nsecond\n" {
			t.Fatalf("run %d: output %q", i, out)
		}
	}
}
