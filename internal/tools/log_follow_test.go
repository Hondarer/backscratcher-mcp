package tools

import (
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func appendFile(t *testing.T, path, text string) {
	t.Helper()
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if _, err := f.WriteString(text); err != nil {
		t.Fatal(err)
	}
}

func followCall(t *testing.T, in LogReadFileInput) LogReadFileOutput {
	t.Helper()
	_, out, err := logDeps().logReadFile(context.Background(), nil, in)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func TestLogReadFileFollowArgumentErrors(t *testing.T) {
	d := logDeps()
	dir := t.TempDir()
	path := writeTemp(t, dir, "a.log", []byte("x\n"))
	for name, in := range map[string]LogReadFileInput{
		"wait without cursor": {Path: path, WaitMS: 10},
		"wait too long":       {Path: path, WaitMS: 60001, Cursor: "x"},
		"negative wait":       {Path: path, WaitMS: -1},
		"offset and cursor":   {Cursor: "x", Offset: 1},
		"bad cursor":          {Cursor: "not a cursor"},
		"no path":             {Follow: true},
	} {
		if _, _, err := d.logReadFile(context.Background(), nil, in); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestLogReadFileFollowAppendAndPartialLine(t *testing.T) {
	dir := t.TempDir()
	path := writeTemp(t, dir, "app.log", []byte("a\nb\npar"))
	out := followCall(t, LogReadFileInput{Path: path, Follow: true})
	if got := matchLines(out.Matches); got != "app.log:1:a,app.log:2:b" || out.Cursor == "" {
		t.Fatalf("first read: %q cursor=%q", got, out.Cursor)
	}
	// Nothing new: an empty result and the same position.
	out2 := followCall(t, LogReadFileInput{Cursor: out.Cursor})
	if len(out2.Matches) != 0 || out2.Cursor != out.Cursor {
		t.Fatalf("no append: %+v", out2)
	}
	// The unfinished line completes: it is returned once, whole, with its line number.
	appendFile(t, path, "tial\nc\nunfinished")
	out3 := followCall(t, LogReadFileInput{Cursor: out.Cursor, Grep: "^(partial|c|unfinished)$"})
	if got := matchLines(out3.Matches); got != "app.log:3:partial,app.log:4:c" {
		t.Fatalf("append: %q", got)
	}
	appendFile(t, path, "\n")
	out4 := followCall(t, LogReadFileInput{Cursor: out3.Cursor})
	if got := matchLines(out4.Matches); got != "app.log:5:unfinished" {
		t.Fatalf("completed line: %q", got)
	}
}

func TestLogReadFileFollowTailAndNewFiles(t *testing.T) {
	dir := t.TempDir()
	a := writeTemp(t, dir, "a.log", []byte("1\n2\n3\n"))
	out := followCall(t, LogReadFileInput{Path: a, Follow: true, TailLines: 1})
	if got := matchLines(out.Matches); got != "a.log:3:3" {
		t.Fatalf("tail: %q", got)
	}
	b := writeTemp(t, dir, "b.log", []byte("old\n"))
	appendFile(t, a, "4\n")
	// b is not in the cursor: it is followed from its end, so "old" is not returned.
	out2 := followCall(t, LogReadFileInput{Cursor: out.Cursor, Path: b})
	if got := matchLines(out2.Matches); got != "a.log:4:4" {
		t.Fatalf("new file: %q", got)
	}
	appendFile(t, b, "new\n")
	out3 := followCall(t, LogReadFileInput{Cursor: out2.Cursor})
	if got := matchLines(out3.Matches); got != "b.log:2:new" {
		t.Fatalf("b appended: %q", got)
	}
}

func TestLogReadFileFollowRotatedAndTruncated(t *testing.T) {
	dir := t.TempDir()
	path := writeTemp(t, dir, "app.log", []byte("one\ntwo\n"))
	out := followCall(t, LogReadFileInput{Path: path, Follow: true})

	// Truncation: the file is shorter than the position and is read from its start.
	if err := os.WriteFile(path, []byte("x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	out2 := followCall(t, LogReadFileInput{Cursor: out.Cursor})
	if len(out2.Events) != 1 || out2.Events[0].Event != "truncated" || matchLines(out2.Matches) != "app.log:1:x" {
		t.Fatalf("truncated: %+v", out2)
	}

	// Rotation: the old file is renamed and a new one (a different file) takes the path.
	if err := os.Rename(path, path+".1"); err != nil {
		t.Fatal(err)
	}
	appendFile(t, path+".1", "late\n") // not read
	writeTemp(t, dir, "app.log", []byte("fresh\n"))
	out3 := followCall(t, LogReadFileInput{Cursor: out2.Cursor})
	if len(out3.Events) != 1 || out3.Events[0].Event != "rotated" || matchLines(out3.Matches) != "app.log:1:fresh" {
		t.Fatalf("rotated: %+v", out3)
	}
	appendFile(t, path, "more\n")
	out4 := followCall(t, LogReadFileInput{Cursor: out3.Cursor})
	if len(out4.Events) != 0 || matchLines(out4.Matches) != "app.log:2:more" {
		t.Fatalf("after rotation: %+v", out4)
	}
}

func TestLogReadFileFollowMaxMatchesKeepsCursor(t *testing.T) {
	dir := t.TempDir()
	path := writeTemp(t, dir, "app.log", []byte("start\n"))
	out := followCall(t, LogReadFileInput{Path: path, Follow: true})
	appendFile(t, path, "e1\nskip\ne2\ne3\ne4\n")
	var got []string
	cur := out.Cursor
	for range 5 {
		o := followCall(t, LogReadFileInput{Cursor: cur, Grep: "^e", MaxMatches: 2})
		for _, m := range o.Matches {
			got = append(got, m.Text)
		}
		cur = o.Cursor
		if !o.Truncated {
			break
		}
		if len(o.Matches) != 2 {
			t.Fatalf("truncated page: %+v", o.Matches)
		}
	}
	if strings.Join(got, ",") != "e1,e2,e3,e4" {
		t.Fatalf("pages: %v", got)
	}
}

func TestLogReadFileFollowGzipIsAnError(t *testing.T) {
	dir := t.TempDir()
	gz := writeTemp(t, dir, "old.log.gz", gzipBytes(t, []byte("a\n")))
	plain := writeTemp(t, dir, "app.log", []byte("a\n"))
	out := followCall(t, LogReadFileInput{Paths: []string{gz, plain}, Follow: true})
	if len(out.Events) != 1 || out.Events[0].Event != "error" || out.Events[0].Path != gz || !strings.Contains(out.Events[0].Message, "gzip") {
		t.Fatalf("gzip event: %+v", out.Events)
	}
	if got := matchLines(out.Matches); got != "app.log:1:a" || out.Cursor == "" {
		t.Fatalf("plain file: %q", got)
	}
	// A gzip file that is not in the cursor is reported on a cursor call too.
	out2 := followCall(t, LogReadFileInput{Cursor: out.Cursor, Path: gz})
	if len(out2.Events) != 1 || out2.Events[0].Event != "error" {
		t.Fatalf("cursor call: %+v", out2.Events)
	}
}

func TestLogReadFileFollowWait(t *testing.T) {
	dir := t.TempDir()
	path := writeTemp(t, dir, "app.log", []byte("a\n"))
	out := followCall(t, LogReadFileInput{Path: path, Follow: true})

	// No append: the call waits for wait_ms and returns an empty result.
	start := time.Now()
	out2 := followCall(t, LogReadFileInput{Cursor: out.Cursor, WaitMS: 300})
	if el := time.Since(start); el < 250*time.Millisecond || len(out2.Matches) != 0 {
		t.Fatalf("empty wait: %v %+v", el, out2.Matches)
	}

	// An append during the wait ends it early.
	go func() {
		time.Sleep(300 * time.Millisecond)
		appendFile(t, path, "b\n")
	}()
	start = time.Now()
	out3 := followCall(t, LogReadFileInput{Cursor: out2.Cursor, WaitMS: 20000})
	if el := time.Since(start); el > 10*time.Second || matchLines(out3.Matches) != "app.log:2:b" {
		t.Fatalf("wait for append: %v %+v", el, out3.Matches)
	}

	// Cancelling the call ends the wait with the cancellation error.
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		time.Sleep(200 * time.Millisecond)
		cancel()
	}()
	start = time.Now()
	_, _, err := logDeps().logReadFile(ctx, nil, LogReadFileInput{Cursor: out3.Cursor, WaitMS: 20000})
	if !errors.Is(err, context.Canceled) || time.Since(start) > 10*time.Second {
		t.Fatalf("cancel: %v after %v", err, time.Since(start))
	}
}

func TestLogReadFileCursorPathsAreChecked(t *testing.T) {
	dir := t.TempDir()
	path := writeTemp(t, dir, "app.log", []byte("a\n"))
	out := followCall(t, LogReadFileInput{Path: path, Follow: true})
	d := logDeps()
	allowed := t.TempDir() // the log is outside the only directory the policy allows
	var err error
	if d.Policy, err = policy.New(policy.Options{AllowPaths: []string{allowed}}, nil); err != nil {
		t.Fatal(err)
	}
	if _, _, err := d.logReadFile(context.Background(), nil, LogReadFileInput{Cursor: out.Cursor}); err == nil {
		t.Error("a path in the cursor must be checked against the read policy")
	}
}
