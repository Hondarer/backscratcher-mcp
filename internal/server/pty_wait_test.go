package server

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// A pty job that writes terminal modes before its text (as ConPTY does on Windows) must not end a
// job_read wait with empty output: wait_sec and idle_ms judge the text that job_read returns.
func TestJobReadPTYWaitIgnoresControlSequences(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("uses printf and sleep of a POSIX shell")
	}
	cs := connect(t)
	const command = `printf '\033[?9001h\033[?1004h'; sleep 1; echo VALUE; sleep 60`
	for _, in := range []map[string]any{
		{"wait_sec": 10},
		{"wait_sec": 10, "idle_ms": 300},
	} {
		st := testutil.Call[jobStatus](t, cs, "job_start", map[string]any{"command": command, "pty": true})
		in["id"] = st.ID
		start := time.Now()
		r := testutil.Call[jobReadOut](t, cs, "job_read", in)
		if strings.TrimSpace(r.Output) != "VALUE" || !r.Status.Running || time.Since(start) > 8*time.Second {
			t.Errorf("%v: output %q running=%v after %s; want VALUE while the job runs", in, r.Output, r.Status.Running, time.Since(start))
		}
		raw := testutil.Call[jobReadOut](t, cs, "job_read", map[string]any{"id": st.ID, "raw": true})
		if !strings.Contains(raw.Output, "\x1b[?9001h") {
			t.Errorf("raw output %q lacks the control sequence", raw.Output)
		}
		testutil.Call[jobStatus](t, cs, "job_stop", map[string]any{"id": st.ID})
	}
}
