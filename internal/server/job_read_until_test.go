package server

import (
	"runtime"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// until and idle_ms apply only while waiting, so they need wait_sec; they are not silently ignored.
func TestJobReadUntilNeedsWaitSec(t *testing.T) {
	cs := connect(t)
	args := map[string]any{"command": "echo ready"}
	if runtime.GOOS == "windows" {
		args = map[string]any{"command": "Write-Output ready"}
	}
	st := testutil.Call[jobStatus](t, cs, "job_start", args)
	for name, extra := range map[string]map[string]any{
		"until":           {"until": "ready"},
		"until zero wait": {"until": "ready", "wait_sec": 0},
		"idle_ms":         {"idle_ms": 200},
	} {
		a := map[string]any{"id": st.ID}
		for k, v := range extra {
			a[k] = v
		}
		msg := testutil.CallErr(t, cs, "job_read", a)
		want := "until requires wait_sec > 0"
		if name == "idle_ms" {
			want = "idle_ms requires wait_sec > 0"
		}
		if !strings.Contains(msg, want) {
			t.Errorf("%s: %q, want %q", name, msg, want)
		}
	}
	// With wait_sec they work as before.
	r := testutil.Call[jobReadOut](t, cs, "job_read", map[string]any{"id": st.ID, "wait_sec": 10, "until": "ready"})
	if !strings.Contains(r.Output, "ready") {
		t.Errorf("until with wait_sec: %q", r.Output)
	}
	// Plain reads (no wait) are unchanged.
	testutil.Call[jobReadOut](t, cs, "job_read", map[string]any{"id": st.ID})
	testutil.Call[jobReadOut](t, cs, "job_read", map[string]any{"id": st.ID, "wait_sec": 1, "idle_ms": 100})
}
