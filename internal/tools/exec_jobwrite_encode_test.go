package tools

import (
	"context"
	"runtime"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/jobs"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// TestJobWriteEncodeErrorChangesNothing checks that input that cannot be encoded fails before
// the terminal is resized and before close is reserved.
func TestJobWriteEncodeErrorChangesNothing(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses cat in a pseudo terminal")
	}
	sjis, err := textenc.Lookup("shift_jis")
	if err != nil {
		t.Fatal(err)
	}
	d := newJobWriteDeps(t)
	j, err := d.Jobs.Start(proc.Spec{Argv: []string{"cat"}}, jobs.StartOptions{
		PTY:           true,
		Cols:          80,
		Rows:          24,
		StdinEncoding: sjis,
		Output:        textenc.Choice{Auto: true, Enc: textenc.UTF8},
	})
	if err != nil {
		t.Fatal(err)
	}
	rowsOf := func() int {
		text, _, _, err := j.Screen()
		if err != nil {
			t.Fatal(err)
		}
		return len(strings.Split(text, "\n"))
	}
	if got := rowsOf(); got != 24 {
		t.Fatalf("initial rows = %d", got)
	}

	_, _, err = d.jobWrite(context.Background(), nil, JobWriteInput{ID: j.Status().ID, Input: "ok \U0001F600\n", Close: true, Cols: 100, Rows: 30})
	if err == nil || !strings.Contains(err.Error(), "cannot be encoded in") || !strings.Contains(err.Error(), "close was not applied") {
		t.Fatalf("job_write error = %v", err)
	}
	if got := rowsOf(); got != 24 {
		t.Fatalf("rows = %d after a failed job_write, want 24 (the terminal was resized)", got)
	}
	if st := j.Status(); !st.Running || !st.StdinOpen {
		t.Fatalf("job_write that failed to encode closed stdin: %+v", st)
	}

	// Without close the error does not mention it.
	_, _, err = d.jobWrite(context.Background(), nil, JobWriteInput{ID: j.Status().ID, Input: "\U0001F600"})
	if err == nil || strings.Contains(err.Error(), "close") {
		t.Fatalf("job_write error without close = %v", err)
	}
}
