package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestParseLineTime(t *testing.T) {
	ref := time.Date(2026, 1, 10, 12, 0, 0, 0, time.Local)
	want := func(y int, mo time.Month, d, h, mi, s int, loc *time.Location) time.Time {
		return time.Date(y, mo, d, h, mi, s, 0, loc)
	}
	jst := time.FixedZone("", 9*3600)
	for _, c := range []struct {
		format, line string
		want         time.Time
	}{
		{timeRFC3339, "2026-12-15T20:38:52+09:00 msg", want(2026, 12, 15, 20, 38, 52, jst)},
		{timeRFC3339, "[2026-12-15T11:38:52,250Z] msg", time.Date(2026, 12, 15, 11, 38, 52, 250_000_000, time.UTC)},
		{timeISO, "  2026-12-15 20:38:52 msg", want(2026, 12, 15, 20, 38, 52, time.Local)},
		{timeISO, "2026-12-15 20:38:52,5 msg", time.Date(2026, 12, 15, 20, 38, 52, 500_000_000, time.Local)},
		{timeISO, "2026-12-15T20:38:52.123 msg", time.Date(2026, 12, 15, 20, 38, 52, 123_000_000, time.Local)},
		{timeApache, `1.2.3.4 - - [15/Dec/2026:20:38:52 +0900]`, time.Time{}}, // the time is not at the start
		{timeApache, "[15/Dec/2026:20:38:52 +0900] GET /", want(2026, 12, 15, 20, 38, 52, jst)},
		{timeSyslog, "Dec 15 20:38:52 host app: x", want(2025, 12, 15, 20, 38, 52, time.Local)}, // after ref: the year before
		{timeSyslog, "Jan  5 01:02:03 host", want(2026, 1, 5, 1, 2, 3, time.Local)},
		{"2006/01/02 15:04:05", "2026/12/15 20:38:52 x", want(2026, 12, 15, 20, 38, 52, time.Local)},
		{"02-Jan 15:04:05.000", "15-Dec 20:38:52.123 x", time.Date(2025, 12, 15, 20, 38, 52, 123_000_000, time.Local)},
		{timeISO, "2026-13-15 20:38:52", time.Time{}},
		{timeISO, "no time here", time.Time{}},
	} {
		got, ok := parseLineTime(c.format, []byte(c.line), ref)
		if c.want.IsZero() {
			if ok {
				t.Errorf("%s %q: parsed as %v", c.format, c.line, got)
			}
			continue
		}
		if !ok || !got.Equal(c.want) {
			t.Errorf("%s %q: got %v (%v), want %v", c.format, c.line, got, ok, c.want)
		}
	}
	if f, _, ok := detectLineTime(timeAuto, []byte("Dec 15 20:38:52 x"), ref); !ok || f != timeSyslog {
		t.Errorf("auto syslog: %q %v", f, ok)
	}
	if f, _, ok := detectLineTime(timeAuto, []byte("2026-12-15 20:38:52 x"), ref); !ok || f != timeISO {
		t.Errorf("auto iso: %q %v", f, ok)
	}
	for _, f := range []string{"", "auto", "rfc3339", "iso", "syslog", "apache", "2006-01-02 15:04"} {
		if _, err := checkTimeFormat(f); err != nil {
			t.Errorf("checkTimeFormat(%q): %v", f, err)
		}
	}
	if _, err := checkTimeFormat("nonsense"); err == nil {
		t.Error("a layout without time fields was accepted")
	}
}

func TestSyslogYearFromModTime(t *testing.T) {
	dir := t.TempDir()
	p := writeTemp(t, dir, "sys.log", []byte("Dec 30 23:00:00 h a: one\nJan  2 01:00:00 h a: two\n"))
	mod := time.Date(2026, 1, 3, 0, 0, 0, 0, time.Local)
	if err := os.Chtimes(p, mod, mod); err != nil {
		t.Fatal(err)
	}
	_, out, err := logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Path: p, Merge: true})
	if err != nil || len(out.Matches) != 2 {
		t.Fatalf("%+v, %v", out, err)
	}
	if !strings.HasPrefix(out.Matches[0].Time, "2025-12-30T23:00:00") || !strings.HasPrefix(out.Matches[1].Time, "2026-01-02T01:00:00") {
		t.Errorf("times: %s, %s", out.Matches[0].Time, out.Matches[1].Time)
	}
}

func readTimed(t *testing.T, in LogReadFileInput) LogReadFileOutput {
	t.Helper()
	_, out, err := logDeps().logReadFile(context.Background(), nil, in)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func timedFixtures(t *testing.T) (a, b string) {
	t.Helper()
	dir := t.TempDir()
	a = writeTemp(t, dir, "a.log", []byte(strings.Join([]string{
		"2026-12-15T10:00:00Z a1",
		"2026-12-15T10:00:02Z a2 ERROR",
		"  at stack frame of a2",
		"2026-12-15T10:00:04Z a3",
	}, "\n")+"\n"))
	b = writeTemp(t, dir, "b.log", []byte(strings.Join([]string{
		"preamble without time",
		"2026-12-15T10:00:01Z b1",
		"2026-12-15T10:00:02Z b2",
		"2026-12-15T10:00:05Z b3 ERROR",
	}, "\n")+"\n"))
	return a, b
}

func TestLogReadFileMergeOrder(t *testing.T) {
	a, b := timedFixtures(t)
	out := readTimed(t, LogReadFileInput{Paths: []string{a, b}, Merge: true})
	// b's first line has no time: it takes the first time of b (10:00:01), so it sorts before b1, after a1.
	// a2 and b2 share a time: the file given first wins; the stack line follows a2.
	got := matchLines(out.Matches)
	want := "a.log:1:2026-12-15T10:00:00Z a1,b.log:1:preamble without time,b.log:2:2026-12-15T10:00:01Z b1,a.log:2:2026-12-15T10:00:02Z a2 ERROR,a.log:3:  at stack frame of a2,b.log:3:2026-12-15T10:00:02Z b2,a.log:4:2026-12-15T10:00:04Z a3,b.log:4:2026-12-15T10:00:05Z b3 ERROR"
	if got != want {
		t.Errorf("order:\n got %s\nwant %s", got, want)
	}
	if out.FilesScanned != 2 || out.Matches[0].Time != "2026-12-15T10:00:00Z" || out.Matches[4].Time != "2026-12-15T10:00:02Z" {
		t.Errorf("%+v", out)
	}
	// Reversed order of the paths flips the tie only.
	out = readTimed(t, LogReadFileInput{Paths: []string{b, a}, Merge: true})
	if g := matchLines(out.Matches); !strings.Contains(g, "b.log:3:2026-12-15T10:00:02Z b2,a.log:2:") {
		t.Errorf("reversed: %s", g)
	}
}

func TestLogReadFileMergeGrepContextAndPaging(t *testing.T) {
	a, b := timedFixtures(t)
	in := LogReadFileInput{Paths: []string{a, b}, Merge: true, Grep: "error", Before: 1, After: 1}
	out := readTimed(t, in)
	if len(out.Matches) != 2 {
		t.Fatalf("%s", matchLines(out.Matches))
	}
	// The context lines are those of the same file, not of the merged sequence.
	m := out.Matches[0]
	if m.Path != a || m.Line != 2 || strings.Join(m.Before, "|") != "2026-12-15T10:00:00Z a1" || strings.Join(m.After, "|") != "  at stack frame of a2" {
		t.Errorf("first: %+v", m)
	}
	m = out.Matches[1]
	if m.Path != b || m.Line != 4 || strings.Join(m.Before, "|") != "2026-12-15T10:00:02Z b2" || len(m.After) != 0 {
		t.Errorf("second: %+v", m)
	}
	// Paging applies to the merged order.
	all := matchLines(readTimed(t, LogReadFileInput{Paths: []string{a, b}, Merge: true}).Matches)
	var paged []string
	off := 0
	for range 20 {
		o := readTimed(t, LogReadFileInput{Paths: []string{a, b}, Merge: true, MaxMatches: 3, Offset: off})
		paged = append(paged, matchLines(o.Matches))
		if !o.Truncated {
			break
		}
		off = o.NextOffset
	}
	if strings.Join(paged, ",") != all {
		t.Errorf("paged %v != %s", paged, all)
	}
	inv := readTimed(t, LogReadFileInput{Paths: []string{a, b}, Merge: true, Grep: "ERROR", InvertMatch: true})
	if len(inv.Matches) != 6 {
		t.Errorf("invert: %s", matchLines(inv.Matches))
	}
}

func TestLogReadFileSinceUntil(t *testing.T) {
	a, b := timedFixtures(t)
	// Without merge the order of the files stays; the stack line follows its time line.
	out := readTimed(t, LogReadFileInput{Paths: []string{b, a}, Since: "2026-12-15T10:00:02Z", Until: "2026-12-15T10:00:04Z"})
	if got, want := matchLines(out.Matches), "b.log:3:2026-12-15T10:00:02Z b2,a.log:2:2026-12-15T10:00:02Z a2 ERROR,a.log:3:  at stack frame of a2,a.log:4:2026-12-15T10:00:04Z a3"; got != want {
		t.Errorf("got %s\nwant %s", got, want)
	}
	if out.Matches[0].Time == "" {
		t.Error("no time")
	}
	// A relative since is relative to now: nothing in 2026-12 is within the last minute.
	if o := readTimed(t, LogReadFileInput{Paths: []string{a}, Since: "1m"}); len(o.Matches) != 0 {
		t.Errorf("1m: %s", matchLines(o.Matches))
	}
	// until alone with merge.
	o := readTimed(t, LogReadFileInput{Paths: []string{a, b}, Merge: true, Until: "2026-12-15T10:00:01Z"})
	if got := matchLines(o.Matches); got != "a.log:1:2026-12-15T10:00:00Z a1,b.log:1:preamble without time,b.log:2:2026-12-15T10:00:01Z b1" {
		t.Errorf("until: %s", got)
	}
}

func TestLogReadFileTimedTail(t *testing.T) {
	a, b := timedFixtures(t)
	out := readTimed(t, LogReadFileInput{Paths: []string{a, b}, Merge: true, TailLines: 2})
	// The last two lines of each file, then merged.
	if got, want := matchLines(out.Matches), "a.log:3:  at stack frame of a2,b.log:3:2026-12-15T10:00:02Z b2,a.log:4:2026-12-15T10:00:04Z a3,b.log:4:2026-12-15T10:00:05Z b3 ERROR"; got != want {
		t.Errorf("got %s want %s", got, want)
	}
	if out.Matches[0].Path != a || out.Matches[0].Line != 3 || out.Matches[1].Path != b || out.Matches[1].Line != 3 {
		t.Errorf("order: %s", matchLines(out.Matches))
	}
	// since applies to the tail lines, not the other way round.
	out = readTimed(t, LogReadFileInput{Paths: []string{a}, Since: "2026-12-15T10:00:03Z", TailLines: 2})
	if len(out.Matches) != 1 || out.Matches[0].Line != 4 {
		t.Errorf("since+tail: %s", matchLines(out.Matches))
	}
}

func TestLogReadFileTimedUndatedAndErrors(t *testing.T) {
	a, _ := timedFixtures(t)
	dir := t.TempDir()
	var sb strings.Builder
	for i := range 60 {
		fmt.Fprintf(&sb, "no time on line %d\n", i)
	}
	undated := writeTemp(t, dir, "undated.log", []byte(sb.String()))
	out := readTimed(t, LogReadFileInput{Paths: []string{undated, a}, Merge: true})
	if out.Skipped != 1 || len(out.Warnings) != 1 || !strings.Contains(out.Warnings[0], "undated.log") || out.FilesScanned != 1 || len(out.Matches) != 4 {
		t.Errorf("%+v", out)
	}
	// Without a time option the same file is read as before.
	out = readTimed(t, LogReadFileInput{Path: undated, MaxMatches: 5})
	if len(out.Matches) != 5 || len(out.Warnings) != 0 || out.Matches[0].Time != "" {
		t.Errorf("plain: %+v", out)
	}
	// A time after the 50th line is not found.
	late := writeTemp(t, dir, "late.log", []byte(sb.String()[:50*len("no time on line 0\n")]+"2026-12-15 10:00:00 late\n"))
	if o := readTimed(t, LogReadFileInput{Paths: []string{late, a}, Merge: true}); o.Skipped != 1 {
		t.Errorf("late: %+v", o)
	}

	d := logDeps()
	for name, in := range map[string]LogReadFileInput{
		"follow":       {Path: a, Merge: true, Follow: true},
		"since follow": {Path: a, Since: "1h", Follow: true},
		"cursor":       {Path: a, Until: "1h", Cursor: "x"},
		"bad since":    {Path: a, Since: "yesterday-ish"},
		"bad until":    {Path: a, Until: "?"},
		"order":        {Path: a, Since: "2026-12-15T10:00:05Z", Until: "2026-12-15T10:00:01Z"},
		"format":       {Path: a, Merge: true, TimeFormat: "nonsense"},
		"format only":  {Path: a, TimeFormat: "nonsense"},
	} {
		if _, _, err := d.logReadFile(context.Background(), nil, in); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
	var many []string
	for i := range maxMergeFiles + 1 {
		many = append(many, writeTemp(t, dir, fmt.Sprintf("m%03d.log", i), []byte("2026-12-15T10:00:00Z x\n")))
	}
	if _, _, err := d.logReadFile(context.Background(), nil, LogReadFileInput{Paths: many, Merge: true}); err == nil || !strings.Contains(err.Error(), "64") {
		t.Errorf("65 files: %v", err)
	}
	if o := readTimed(t, LogReadFileInput{Paths: many[:maxMergeFiles], Merge: true}); len(o.Matches) != maxMergeFiles {
		t.Errorf("64 files: %d matches", len(o.Matches))
	}
	// An explicit format is used even when auto would pick another.
	f := writeTemp(t, dir, "fmt.log", []byte("15.12.2026 10:00:00 x\n"))
	if o := readTimed(t, LogReadFileInput{Path: f, Merge: true, TimeFormat: "02.01.2006 15:04:05"}); len(o.Matches) != 1 || !strings.HasPrefix(o.Matches[0].Time, "2026-12-15T10:00:00") {
		t.Errorf("layout: %+v", o)
	}
}

func TestLogReadFileTimedCompressedAndRelative(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	line := func(d time.Duration, s string) string { return now.Add(-d).Format(time.RFC3339) + " " + s + "\n" }
	text := line(3*time.Hour, "old") + line(10*time.Minute, "recent")
	gz := writeTemp(t, dir, "x.log.gz", gzipBytes(t, []byte(text)))
	xzf := writeTemp(t, dir, "y.log.xz", xzBytes(t, []byte(text)))
	out := readTimed(t, LogReadFileInput{Paths: []string{gz, xzf}, Merge: true, Since: "1h"})
	if len(out.Matches) != 2 || !strings.HasSuffix(out.Matches[0].Text, "recent") {
		t.Errorf("%s", matchLines(out.Matches))
	}
	if filepath.Base(out.Matches[0].Path) != "x.log.gz" {
		t.Errorf("order: %s", matchLines(out.Matches))
	}
}
