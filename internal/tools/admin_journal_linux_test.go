package tools

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// resetJournalVersion forgets the cached systemd version, and again when the test ends so that a
// fake journalctl does not leak into other tests.
func resetJournalVersion(t *testing.T) {
	t.Helper()
	reset := func() {
		journalVersion.mu.Lock()
		journalVersion.done, journalVersion.v = false, 0
		journalVersion.mu.Unlock()
	}
	reset()
	t.Cleanup(reset)
}

func TestParseSystemdVersion(t *testing.T) {
	for out, want := range map[string]int{
		"systemd 239 (239-58.el8)\n+PAM +AUDIT\n": 239,
		"systemd 249 (249.11-0ubuntu3)\n":         249,
		"systemd 250 (250.4)\n":                   250,
		"systemd 255\n":                           255,
		"":                                        0,
		"journalctl: command not found":           0,
		"systemd beta (x)":                        0,
		`{"MESSAGE":"x"}`:                         0,
	} {
		if got := parseSystemdVersion(out); got != want {
			t.Errorf("parseSystemdVersion(%q) = %d, want %d", out, got, want)
		}
	}
}

// fakeJournalctl installs a journalctl that logs its arguments, reports version as its systemd
// version and prints three entries (c3 newest) for a query. It returns the argument log.
func fakeJournalctl(t *testing.T, version string) string {
	t.Helper()
	dir := t.TempDir()
	argLog := filepath.Join(dir, "args")
	script := `#!/bin/sh
echo "$*" >> "$FAKE_JOURNAL_ARGS"
if [ "$1" = "--version" ]; then echo "systemd $FAKE_JOURNAL_VERSION (x)"; exit 0; fi
for i in 3 2 1; do
  echo "{\"__CURSOR\":\"c$i\",\"MESSAGE\":\"entry $i\",\"__REALTIME_TIMESTAMP\":\"170000000000000$i\",\"PRIORITY\":\"6\"}"
done
`
	if err := os.WriteFile(filepath.Join(dir, "journalctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("FAKE_JOURNAL_ARGS", argLog)
	t.Setenv("FAKE_JOURNAL_VERSION", version)
	resetJournalVersion(t)
	return argLog
}

func journalCalls(t *testing.T, argLog string) []string {
	t.Helper()
	b, err := os.ReadFile(argLog)
	if err != nil {
		t.Fatal(err)
	}
	return strings.Split(strings.TrimSpace(string(b)), "\n")
}

func TestLogQueryVersionSkipsHeadCall(t *testing.T) {
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	for _, tc := range []struct {
		version string
		want    []string
	}{
		{"255", []string{"--version", "--no-pager -o json --reverse -n 3"}},
		{"250", []string{"--version", "--no-pager -o json --reverse -n 3"}},
		{"249", []string{"--version", "--no-pager -o json --reverse -n 1", "--no-pager -o json --reverse --cursor c3 -n 3"}},
		{"239", []string{"--version", "--no-pager -o json --reverse -n 1", "--no-pager -o json --reverse --cursor c3 -n 3"}},
		{"garbage", []string{"--version", "--no-pager -o json --reverse -n 1", "--no-pager -o json --reverse --cursor c3 -n 3"}},
	} {
		argLog := fakeJournalctl(t, tc.version)
		_, out, err := d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 3})
		if err != nil || len(out.Entries) != 3 || out.Entries[0].Message != "entry 1" {
			t.Fatalf("version %s: %+v, %v", tc.version, out, err)
		}
		if got := journalCalls(t, argLog); strings.Join(got, "|") != strings.Join(tc.want, "|") {
			t.Errorf("version %s: calls %q, want %q", tc.version, got, tc.want)
		}
		if out.NextCursor != "c1" {
			t.Errorf("version %s: next_cursor %q, want the oldest returned entry c1", tc.version, out.NextCursor)
		}
		// The version is detected once: a second call does not start journalctl --version again.
		if _, _, err := d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 3}); err != nil {
			t.Fatal(err)
		}
		n := 0
		for _, c := range journalCalls(t, argLog) {
			if c == "--version" {
				n++
			}
		}
		if n != 1 {
			t.Errorf("version %s: journalctl --version started %d times", tc.version, n)
		}
	}
}

func TestLogQueryCursorContinues(t *testing.T) {
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	argLog := fakeJournalctl(t, "255")
	_, out, err := d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 2, Cursor: "c3"})
	if err != nil {
		t.Fatal(err)
	}
	// The entry at the cursor is dropped, so the older c2 and c1 follow.
	if len(out.Entries) != 2 || out.Entries[0].Message != "entry 1" || out.Entries[1].Message != "entry 2" {
		t.Errorf("entries: %+v", out.Entries)
	}
	if got := journalCalls(t, argLog); got[len(got)-1] != "--no-pager -o json --reverse --cursor c3 -n 3" {
		t.Errorf("calls %q", got)
	}
	if out.NextCursor != "c1" {
		t.Errorf("next_cursor %q", out.NextCursor)
	}
	// The log ended before the page was full: no next_cursor.
	_, out, _ = d.logQuery(context.Background(), nil, LogQueryInput{MaxEntries: 5, Cursor: "c3"})
	if out.NextCursor != "" {
		t.Errorf("end of the log: next_cursor %q", out.NextCursor)
	}
}

// On a real journal, journalctl --reverse -n N returns the newest N entries (systemd 250 and later).
func TestJournalctlReverseReturnsNewest(t *testing.T) {
	if _, err := exec.LookPath("journalctl"); err != nil {
		t.Skip("journalctl is not available")
	}
	resetJournalVersion(t)
	d := &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
	if v := d.systemdVersion(context.Background()); v < reverseFixedVersion {
		t.Skipf("systemd version %d: the direct read is used from %d on", v, reverseFixedVersion)
	}
	const n = 5
	run := func(count string) (cursors []string, times []int64) {
		out, err := exec.Command("journalctl", "--no-pager", "-o", "json", "--reverse", "-n", count).Output()
		if err != nil {
			t.Skipf("journalctl cannot read the journal: %v", err)
		}
		for _, line := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			var m map[string]any
			if line == "" || json.Unmarshal([]byte(line), &m) != nil {
				continue
			}
			cursors = append(cursors, journalString(m["__CURSOR"]))
			ts, _ := json.Number(journalString(m["__REALTIME_TIMESTAMP"])).Int64()
			times = append(times, ts)
		}
		return cursors, times
	}
	// --reverse -n 1 is exact on every version. The newest entry it returns was in the journal
	// before the next call, so the newest N entries read afterwards must include it (the 239 defect
	// drops the newest N-1 entries).
	head, _ := run("1")
	if len(head) == 0 {
		t.Skip("the journal is empty")
	}
	cursors, times := run("5")
	if !slices.Contains(cursors, head[0]) {
		t.Errorf("--reverse -n %d lacks the newest entry %s: %v", n, head[0], cursors)
	}
	for i := 1; i < len(times); i++ {
		if times[i] > times[i-1] {
			t.Errorf("not newest first: %v", times)
		}
	}
	if len(cursors) > n {
		t.Errorf("--reverse -n %d returned %d entries", n, len(cursors))
	}
}
