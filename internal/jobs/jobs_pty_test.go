package jobs

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

func ptySpec() proc.Spec {
	if runtime.GOOS == "windows" {
		return proc.Spec{Argv: []string{"powershell", "-NoProfile", "-Command", `$n = Read-Host 'name'; Write-Output "hello $n"`}}
	}
	return proc.Spec{Command: `printf "name? "; read n; echo "hello $n"`}
}

// TestPTYJob verifies interactive PTY jobs, including reading a newline-less prompt under auto encoding detection.
func TestPTYJob(t *testing.T) {
	m := NewManager(proc.DefaultShell("powershell"), 1<<20)
	defer m.StopAll(5 * time.Second)
	j, err := m.Start(ptySpec(), StartOptions{PTY: true, Output: textenc.Choice{Auto: true, Enc: textenc.Console()}})
	if err != nil {
		t.Fatal(err)
	}
	wait := func(sub string) string {
		deadline := time.Now().Add(20 * time.Second)
		for {
			data, _, _ := j.Read(0, 1<<20)
			if strings.Contains(data, sub) {
				return data
			}
			if time.Now().After(deadline) {
				t.Fatalf("%q not seen; output %q; status %+v", sub, data, j.Status())
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	wait("name")
	if err := j.Write(context.Background(), "bob\r", 5*time.Second); err != nil {
		t.Fatal(err)
	}
	wait("hello bob")
	select {
	case <-j.Done():
	case <-time.After(20 * time.Second):
		t.Fatal("job did not end")
	}
}

// TestPTYCloseStdinDeliversEOF checks that closing the stdin of a PTY job sends EOF to the
// terminal, so cat reads to the end and exits with 0.
func TestPTYCloseStdinDeliversEOF(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses cat")
	}
	m := NewManager(proc.DefaultShell("powershell"), 1<<20)
	defer m.StopAll(5 * time.Second)
	j, err := m.Start(proc.Spec{Argv: []string{"cat"}}, StartOptions{PTY: true, Output: textenc.Choice{Auto: true, Enc: textenc.UTF8}})
	if err != nil {
		t.Fatal(err)
	}
	if err := j.Write(context.Background(), "hi\n", 5*time.Second); err != nil {
		t.Fatal(err)
	}
	if err := j.CloseStdin(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-j.Done():
	case <-time.After(20 * time.Second):
		t.Fatalf("cat did not exit after stdin was closed; status %+v", j.Status())
	}
	st := j.Status()
	if st.ExitCode == nil || *st.ExitCode != 0 {
		t.Fatalf("status %+v, want exit code 0", st)
	}
	if out, _, _ := j.Read(0, 1<<10); !strings.Contains(out, "hi") {
		t.Fatalf("output %q does not contain the input", out)
	}
}
