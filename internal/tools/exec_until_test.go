package tools

import (
	"context"
	"regexp"
	"runtime"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/jobs"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

// until matches anywhere in the output the ring still holds, not only in its first MiB.
func TestWaitForOutputMatchesBeyondOneMiB(t *testing.T) {
	argv := []string{"sh", "-c", `head -c 2097152 /dev/zero | tr '\0' x; echo DONE`}
	if runtime.GOOS == "windows" {
		argv = []string{"powershell", "-NoProfile", "-Command", "[Console]::Out.Write('x' * 2097152); [Console]::Out.WriteLine('DONE')"}
	}
	m := jobs.NewManager("", 4<<20)
	t.Cleanup(func() { m.StopAll(time.Second) })
	j, err := m.Start(proc.Spec{Argv: argv}, jobs.StartOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if !waitForOutput(context.Background(), j, 0, 60*time.Second, regexp.MustCompile("DONE"), 0, false) {
		t.Fatalf("until did not match DONE after 2 MiB of output (output %d bytes)", j.Status().Output)
	}
}
