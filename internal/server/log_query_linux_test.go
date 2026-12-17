//go:build linux

package server

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// The first page of log_query includes the newest entry (systemd 239 drops the newest n-1 entries
// of journalctl --reverse -n n).
func TestLogQueryFirstPageHasNewest(t *testing.T) {
	if err := exec.Command("journalctl", "--no-pager", "-n", "1").Run(); err != nil {
		t.Skipf("journalctl is not usable: %v", err)
	}
	mark := fmt.Sprintf("backscratcher-newest-%d", time.Now().UnixNano())
	var script strings.Builder
	for i := 1; i <= 20; i++ {
		fmt.Fprintf(&script, "%s %d\n", mark, i)
	}
	cmd := exec.Command("logger", "-t", "backscratcher-test")
	cmd.Stdin = strings.NewReader(script.String())
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("logger: %v %s", err, out)
	}
	time.Sleep(2 * time.Second) // journald stores the lines asynchronously
	cs := connect(t)
	type result struct {
		Entries []struct {
			Message string `json:"message"`
		} `json:"entries"`
	}
	var got []string
	for range 10 { // other writers may append entries after ours
		out := testutil.Call[result](t, cs, "log_query", map[string]any{"max_entries": 100, "grep": mark})
		got = got[:0]
		for _, e := range out.Entries {
			got = append(got, e.Message)
		}
		if len(got) == 20 {
			break
		}
		time.Sleep(time.Second)
	}
	if len(got) != 20 || got[19] != mark+" 20" {
		t.Fatalf("want 20 entries ending with %q, got %d: %v", mark+" 20", len(got), got)
	}

	// A busy journal can push a fresh entry off the first page between reads.
	const attempts, maxEntries = 5, 2000
	for i := range attempts {
		line := fmt.Sprintf("%s-fresh-%d", mark, i)
		logLines(t, line)
		if !waitForJournalLine(t, line) {
			continue
		}
		out := testutil.Call[result](t, cs, "log_query", map[string]any{"max_entries": maxEntries})
		for _, e := range out.Entries {
			if e.Message == line {
				return
			}
		}
	}
	t.Errorf("fresh entry missing from the newest %d entries (no grep) in all %d attempts", maxEntries, attempts)
}

func waitForJournalLine(t *testing.T, line string) bool {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	spec := proc.Spec{Argv: []string{"journalctl", "--no-pager", "-t", "backscratcher-test", "-n", "20", "-o", "cat"}}
	for {
		out, err := proc.Run(ctx, spec, proc.Options{Timeout: 10 * time.Second, MaxOutput: 1 << 20})
		if err == nil && slices.Contains(strings.Split(out.Stdout, "\n"), line) {
			return true
		}
		select {
		case <-ctx.Done():
			t.Logf("journalctl did not show %q within 10s", line)
			return false
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// logLines writes lines to the journal with logger, skipping the test when that is not possible.
func logLines(t *testing.T, lines ...string) {
	t.Helper()
	if err := exec.Command("journalctl", "--no-pager", "-n", "1").Run(); err != nil {
		t.Skipf("journalctl is not usable: %v", err)
	}
	cmd := exec.Command("logger", "-t", "backscratcher-test")
	cmd.Stdin = strings.NewReader(strings.Join(lines, "\n") + "\n")
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Skipf("logger: %v %s", err, out)
	}
}

// since ends the reading at the first entry older than since, with and without grep, and a search
// with since and grep that matches few entries goes on to the second page (journalctl 239 refuses
// --since together with --cursor, so since is applied in Go).
func TestLogQuerySinceStopsAndPages(t *testing.T) {
	old := fmt.Sprintf("backscratcher-since-old-%d", time.Now().UnixNano())
	logLines(t, old+" 1", old+" 2")
	time.Sleep(2 * time.Second)
	since := time.Now().Format("2006-01-02 15:04:05")
	time.Sleep(time.Second)
	mark := fmt.Sprintf("backscratcher-since-new-%d", time.Now().UnixNano())
	lines := []string{mark}
	for range 1500 {
		lines = append(lines, "backscratcher since filler")
	}
	logLines(t, lines...)
	time.Sleep(2 * time.Second) // journald stores the lines asynchronously
	cs := connect(t)
	type result struct {
		Entries []struct {
			Message string `json:"message"`
		} `json:"entries"`
		Scanned    int  `json:"scanned"`
		Incomplete bool `json:"incomplete"`
	}
	// The mark is behind 1500 newer entries: found on the second page. The old entries match
	// the pattern too but are before since.
	out := testutil.Call[result](t, cs, "log_query", map[string]any{"grep": "backscratcher-since-(old|new)-", "since": since, "max_entries": 10, "timeout_sec": 120})
	if len(out.Entries) != 1 || out.Entries[0].Message != mark || out.Scanned <= 1500 || out.Incomplete {
		t.Errorf("entries %v, scanned %d, incomplete %v", out.Entries, out.Scanned, out.Incomplete)
	}
	// Without grep the newest entries come back, and none is older than since.
	out = testutil.Call[result](t, cs, "log_query", map[string]any{"since": since, "max_entries": 2000})
	for _, e := range out.Entries {
		if strings.HasPrefix(e.Message, old) {
			t.Errorf("entry before since: %q", e.Message)
		}
	}
	// A since in the future leaves nothing to read.
	out = testutil.Call[result](t, cs, "log_query", map[string]any{"grep": "backscratcher", "since": time.Now().Add(time.Hour).Format("2006-01-02 15:04:05"), "timeout_sec": 120})
	if len(out.Entries) != 0 || out.Scanned != 0 {
		t.Errorf("entries %v, scanned %d, want none", out.Entries, out.Scanned)
	}
}
