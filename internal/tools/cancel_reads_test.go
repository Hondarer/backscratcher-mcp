package tools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func cancelled(t *testing.T) context.Context {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	return ctx
}

func wantCancelled(t *testing.T, what string, err error) {
	t.Helper()
	if !errors.Is(err, context.Canceled) {
		t.Errorf("%s: err = %v, want context.Canceled", what, err)
	}
}

func cancelTree(t *testing.T) (dir, file string) {
	t.Helper()
	dir = t.TempDir()
	file = filepath.Join(dir, "a.txt")
	for name, body := range map[string]string{"a.txt": "abc\nabd\n", "b.txt": "x\n", "c.json": `{"a":1}`} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir, file
}

// A cancelled request gets ctx's error from fs_read in every mode, not the content.
func TestFsReadCancelled(t *testing.T) {
	_, file := cancelTree(t)
	d := readDeps()
	for name, in := range map[string]FsReadInput{
		"bytes":      {Path: file},
		"base64":     {Path: file, ContentEncoding: "base64"},
		"line_start": {Path: file, LineStart: 1},
		"tail_lines": {Path: file, TailLines: 1},
	} {
		in := in
		_, out, err := d.fsRead(cancelled(t), nil, in)
		wantCancelled(t, name, err)
		if out.Content != "" || out.SHA256 != "" {
			t.Errorf("%s: partial result %+v", name, out)
		}
	}
}

// The readers stop on their own when the context ends, not only at the entry of fs_read.
func TestFsReadReadersStopWhenCancelled(t *testing.T) {
	var lines strings.Builder
	for range 3000 {
		lines.WriteString("line of text\n")
	}
	path := writeBytes(t, "many.txt", []byte(lines.String()))
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ch, err := readCharset("utf-8")
	if err != nil {
		t.Fatal(err)
	}
	d := readDeps()
	ctx := cancelled(t)
	var out FsReadOutput
	wantCancelled(t, "readLines", d.readLines(ctx, f, 0, ch, FsReadInput{LineStart: 2000, MaxLines: 5}, &out))
	out = FsReadOutput{Size: int64(lines.Len())}
	wantCancelled(t, "readTail", d.readTail(ctx, f, 0, ch, FsReadInput{TailLines: 5, LineNumbers: true}, &out))
	// The forward path (a file that reports no size, or UTF-16) reads from the start.
	out = FsReadOutput{}
	wantCancelled(t, "readTail forward", d.readTail(ctx, f, 0, ch, FsReadInput{TailLines: 5}, &out))
	_, _, err = tailStart(ctx, f, 0, int64(lines.Len()), 5)
	wantCancelled(t, "tailStart", err)
	_, err = countNewlines(ctx, f, 0, int64(lines.Len()))
	wantCancelled(t, "countNewlines", err)
	// The same calls with a live context read the file.
	out = FsReadOutput{}
	if err := d.readLines(t.Context(), f, 0, ch, FsReadInput{LineStart: 2000, MaxLines: 5}, &out); err != nil || strings.Count(out.Content, "\n") != 5 || out.NextLine != 2005 {
		t.Errorf("readLines: %+v, %v", out, err)
	}
	if n, err := countNewlines(t.Context(), f, 0, int64(lines.Len())); err != nil || n != 3000 {
		t.Errorf("countNewlines = %d, %v", n, err)
	}
}

func TestFsListAndStatCancelled(t *testing.T) {
	dir, file := cancelTree(t)
	d := readDeps()
	_, out, err := d.fsList(cancelled(t), nil, FsListInput{Path: dir})
	wantCancelled(t, "fs_list", err)
	if len(out.Entries) != 0 {
		t.Errorf("fs_list: partial result %+v", out)
	}
	_, _, err = d.fsStat(cancelled(t), nil, FsStatInput{Path: file})
	wantCancelled(t, "fs_stat", err)
	// Completion of a path.
	d.enabled = map[string]string{"fs_read": groupFiles}
	res, err := d.Complete(cancelled(t), &mcp.CompleteRequest{Params: &mcp.CompleteParams{
		Ref:      &mcp.CompleteReference{Type: "ref/resource", URI: fileResourceTemplate},
		Argument: mcp.CompleteParamsArgument{Name: "path", Value: dir + string(filepath.Separator)},
	}})
	wantCancelled(t, "Complete", err)
	if res != nil {
		t.Errorf("Complete: partial result %+v", res)
	}
	if vals, more := d.completePath(cancelled(t), dir+string(filepath.Separator)); len(vals) != 0 || more {
		t.Errorf("completePath: %v %v", vals, more)
	}
}

// fs_list returns the entries sorted by name and pages through them as before, with the entries
// before offset skipped.
func TestFsListPagesInNameOrder(t *testing.T) {
	dir := t.TempDir()
	var names []string
	for i := range 600 { // more than one directory batch
		name := string(rune('a'+i%26)) + strconv.Itoa(1000+i)
		names = append(names, name)
		if err := os.WriteFile(filepath.Join(dir, name), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	d := readDeps()
	var got []string
	for off := 0; ; {
		_, out, err := d.fsList(t.Context(), nil, FsListInput{Path: dir, MaxEntries: 250, Offset: off})
		if err != nil {
			t.Fatal(err)
		}
		for _, e := range out.Entries {
			got = append(got, e.Name)
		}
		if !out.Truncated {
			break
		}
		off = out.NextOffset
	}
	if len(got) != len(names) {
		t.Fatalf("%d entries, want %d", len(got), len(names))
	}
	for i := 1; i < len(got); i++ {
		if got[i-1] >= got[i] {
			t.Fatalf("not sorted at %d: %s, %s", i, got[i-1], got[i])
		}
	}
}

// The search, manifest, diff, edit and data tools return the error of a cancelled request.
func TestFileToolsCancelled(t *testing.T) {
	dir, file := cancelTree(t)
	d := readDeps()
	_, _, err := d.searchGrep(cancelled(t), nil, SearchGrepInput{Pattern: "ab", Path: dir})
	wantCancelled(t, "search_grep", err)
	_, _, err = d.searchGrep(cancelled(t), nil, SearchGrepInput{Pattern: "ab", Path: file, Multiline: true})
	wantCancelled(t, "search_grep multiline", err)
	_, _, err = d.fsManifest(cancelled(t), nil, FsManifestInput{Path: dir})
	wantCancelled(t, "fs_manifest", err)
	_, _, err = d.fsDiff(cancelled(t), nil, FsDiffInput{PathA: file, PathB: filepath.Join(dir, "b.txt")})
	wantCancelled(t, "fs_diff", err)
	_, _, err = d.fsEdit(cancelled(t), nil, FsEditInput{Path: file, OldString: "abc", NewString: "xyz"})
	wantCancelled(t, "fs_edit", err)
	if got, _ := os.ReadFile(file); string(got) != "abc\nabd\n" {
		t.Errorf("fs_edit changed the file: %q", got)
	}
	in := FsEditInput{Path: file, ExpectSHA256: strings.Repeat("0", 64)}
	wantCancelled(t, "fs_edit expect_sha256", in.checkBeforeConfirm(cancelled(t)))
	_, _, err = d.dataQuery(cancelled(t), nil, DataQueryInput{Path: filepath.Join(dir, "c.json")})
	wantCancelled(t, "data_query", err)
}

// A search whose context ends while a file is being read stops with the error, in the line loop and
// in the multiline read alike, instead of reporting the matches found so far.
func TestGrepFileStopsWhenCancelledWhileReading(t *testing.T) {
	// More than the read buffers hold, so that the reader has to ask the file for more after the cut.
	body := []byte(strings.Repeat("a match line\n", 40000))
	path := writeBytes(t, "big.txt", body)
	opt := grepOptions{re: regexp.MustCompile("match")}
	for name, search := range map[string]func(context.Context, string, grepOptions, func(Match) grepAction) (grepStatus, error){
		"lines":     grepFileStatus,
		"multiline": grepFileMultilineStatus,
	} {
		ctx, cancel := context.WithCancel(t.Context())
		first := true
		_, err := search(ctx, path, opt, func(Match) grepAction {
			if first {
				first = false
				cancel()
			}
			return grepContinue
		})
		cancel()
		if name == "lines" {
			wantCancelled(t, name, err)
		} else if err != nil { // the multiline read finished before the first match
			t.Errorf("%s: %v", name, err)
		}
	}
	_, err := grepFileMultilineStatus(cancelled(t), path, opt, func(Match) grepAction { return grepContinue })
	wantCancelled(t, "multiline, cancelled before", err)
}
