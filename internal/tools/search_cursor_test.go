package tools

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cursorTree writes files whose walk order differs from the string order of their paths
// ("a/x.txt" comes before "a.txt") and returns the root.
func cursorTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"a/x.txt":   "hit a1\nno\nhit a2\n",
		"a.txt":     "hit b1\nhit b2\n",
		"b/y.txt":   "no\nhit c1\n",
		"c.txt":     "hit d1\nhit d2\nhit d3\n",
		"d/z/w.txt": "hit e1\n",
	}
	for rel, text := range files {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func grepOnce(t *testing.T, in SearchGrepInput) SearchGrepOutput {
	t.Helper()
	_, out, err := searchDeps().searchGrep(context.Background(), nil, in)
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// pages runs a search page by page with next (cursor or offset) and returns every result as a string.
func pages(t *testing.T, in SearchGrepInput, byCursor bool) (items []string, scanned int) {
	t.Helper()
	for range 50 {
		out := grepOnce(t, in)
		scanned += out.FilesScanned
		for _, m := range out.Matches {
			items = append(items, m.Path+":"+m.Text)
		}
		for _, f := range out.Files {
			items = append(items, f.Path)
		}
		if !out.Truncated {
			return items, scanned
		}
		if byCursor {
			if out.NextCursor == "" {
				t.Fatal("truncated without next_cursor")
			}
			in.Cursor = out.NextCursor
		} else {
			in.Offset = out.NextOffset
		}
	}
	t.Fatal("search did not finish")
	return nil, 0
}

func TestSearchGrepCursorMatchesOffset(t *testing.T) {
	root := cursorTree(t)
	for _, mode := range []string{"content", "files", "count"} {
		for _, per := range []int{1, 2, 3} {
			in := SearchGrepInput{Pattern: "hit", Path: root, OutputMode: mode, MaxMatches: per}
			byOffset, _ := pages(t, in, false)
			byCursor, _ := pages(t, in, true)
			if len(byOffset) == 0 || strings.Join(byOffset, "|") != strings.Join(byCursor, "|") {
				t.Errorf("mode %s max_matches %d: cursor %v, offset %v", mode, per, byCursor, byOffset)
			}
			all := grepOnce(t, SearchGrepInput{Pattern: "hit", Path: root, OutputMode: mode})
			if got := len(all.Matches) + len(all.Files); got != len(byCursor) {
				t.Errorf("mode %s max_matches %d: %d results by cursor, %d in one call", mode, per, len(byCursor), got)
			}
		}
	}
}

func TestSearchGrepCursorSkipsEarlierFiles(t *testing.T) {
	root := cursorTree(t)
	first := grepOnce(t, SearchGrepInput{Pattern: "hit", Path: root, OutputMode: "files", MaxMatches: 3})
	if !first.Truncated || first.NextCursor == "" || first.NextOffset != 3 {
		t.Fatalf("first page = %+v", first)
	}
	rest := grepOnce(t, SearchGrepInput{Pattern: "hit", Path: root, OutputMode: "files", Cursor: first.NextCursor})
	if rest.FilesScanned != 2 || len(rest.Files) != 2 {
		t.Errorf("cursor page scanned %d files, returned %d, want 2 and 2", rest.FilesScanned, len(rest.Files))
	}
	viaOffset := grepOnce(t, SearchGrepInput{Pattern: "hit", Path: root, OutputMode: "files", Offset: 3})
	if viaOffset.FilesScanned != 5 {
		t.Errorf("offset page scanned %d files, want 5 (offset reads from the start)", viaOffset.FilesScanned)
	}
}

func TestSearchGrepCursorTreeChanges(t *testing.T) {
	root := cursorTree(t)
	in := SearchGrepInput{Pattern: "hit", Path: root, MaxMatches: 4}
	first := grepOnce(t, in)
	if len(first.Matches) != 4 || first.NextCursor == "" {
		t.Fatalf("first page = %+v", first)
	}
	// The cursor ends in a.txt (after hit b2 or in a/x.txt). Add files before and after, delete one after.
	os.WriteFile(filepath.Join(root, "a", "new.txt"), []byte("hit early\n"), 0o644)
	os.WriteFile(filepath.Join(root, "e.txt"), []byte("hit late\n"), 0o644)
	os.Remove(filepath.Join(root, "c.txt"))
	in.Cursor, in.MaxMatches = first.NextCursor, 0
	rest := grepOnce(t, in)
	var got []string
	for _, m := range rest.Matches {
		got = append(got, filepath.Base(m.Path)+":"+m.Text)
	}
	if first.Matches[3].Path != filepath.Join(root, "a.txt") || first.Matches[3].Text != "hit b2" {
		t.Fatalf("unexpected first page end %+v", first.Matches[3])
	}
	want := "y.txt:hit c1 w.txt:hit e1 e.txt:hit late"
	if strings.Join(got, " ") != want {
		t.Errorf("after changes: %v, want %s", got, want)
	}

	// The file of the cursor itself is gone: the search starts at the next path.
	os.Remove(filepath.Join(root, "a.txt"))
	rest = grepOnce(t, in)
	if len(rest.Matches) != 3 || filepath.Base(rest.Matches[0].Path) != "y.txt" {
		t.Errorf("cursor file removed: %+v", rest.Matches)
	}
}

func TestSearchGrepCursorErrors(t *testing.T) {
	root := cursorTree(t)
	in := SearchGrepInput{Pattern: "hit", Path: root, MaxMatches: 1}
	first := grepOnce(t, in)
	cases := []struct {
		name string
		mut  func(*SearchGrepInput)
		want string
	}{
		{"different pattern", func(i *SearchGrepInput) { i.Pattern = "no"; i.Cursor = first.NextCursor }, "different arguments"},
		{"different mode", func(i *SearchGrepInput) { i.OutputMode = "files"; i.Cursor = first.NextCursor }, "different arguments"},
		{"different path", func(i *SearchGrepInput) { i.Path = filepath.Join(root, "a"); i.Cursor = first.NextCursor }, "different arguments"},
		{"with offset", func(i *SearchGrepInput) { i.Offset = 1; i.Cursor = first.NextCursor }, "cannot be used together"},
		{"garbage", func(i *SearchGrepInput) { i.Cursor = "!!not-a-cursor" }, "invalid cursor"},
		{"valid base64, not a cursor", func(i *SearchGrepInput) { i.Cursor = "e30" }, "invalid cursor"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			x := in
			c.mut(&x)
			_, _, err := searchDeps().searchGrep(context.Background(), nil, x)
			if err == nil || !strings.Contains(err.Error(), c.want) {
				t.Errorf("err = %v, want %q", err, c.want)
			}
		})
	}
	// max_matches may change between pages.
	x := in
	x.Cursor, x.MaxMatches = first.NextCursor, 5
	if out := grepOnce(t, x); len(out.Matches) != 5 {
		t.Errorf("max_matches changed: %d matches", len(out.Matches))
	}
}

func TestSearchGrepGroupByFile(t *testing.T) {
	root := cursorTree(t)
	out := grepOnce(t, SearchGrepInput{Pattern: "hit", Path: root, GroupByFile: true, Context: 1})
	if out.Matches != nil || len(out.Files) != 5 {
		t.Fatalf("matches = %v, files = %d", out.Matches, len(out.Files))
	}
	g := out.Files[0]
	if g.Path != filepath.Join(root, "a", "x.txt") || len(g.Matches) != 2 || g.Matches[0].Line != 1 || g.Matches[0].Text != "hit a1" ||
		len(g.Matches[0].After) != 1 || g.Matches[1].Line != 3 {
		t.Errorf("first group = %+v", g)
	}
	b, _ := json.Marshal(out.Files[0].Matches[0])
	if strings.Contains(string(b), "path") {
		t.Errorf("a grouped match repeats the path: %s", b)
	}
	// max_matches counts matching lines; a page may end inside a file, and the cursor continues it.
	in := SearchGrepInput{Pattern: "hit", Path: root, GroupByFile: true, MaxMatches: 3}
	first := grepOnce(t, in)
	n := 0
	for _, f := range first.Files {
		n += len(f.Matches)
	}
	if n != 3 || len(first.Files) != 2 || !first.Truncated {
		t.Errorf("first page: %d matches in %d files, truncated %v", n, len(first.Files), first.Truncated)
	}
	in.Cursor = first.NextCursor
	next := grepOnce(t, in)
	if next.Files[0].Path != filepath.Join(root, "a.txt") || next.Files[0].Matches[0].Text != "hit b2" {
		t.Errorf("continuation = %+v", next.Files[0])
	}
	for _, mode := range []string{"files", "count"} {
		_, _, err := searchDeps().searchGrep(context.Background(), nil, SearchGrepInput{Pattern: "hit", Path: root, OutputMode: mode, GroupByFile: true})
		if err == nil || !strings.Contains(err.Error(), "group_by_file") {
			t.Errorf("output_mode %s: err = %v", mode, err)
		}
	}
}

func TestWalkLess(t *testing.T) {
	if !walkLess("r/a/x.txt", "r/a.txt") || walkLess("r/a.txt", "r/a/x.txt") || walkLess("r/a", "r/a") || !walkLess("r/a", "r/a/x") {
		t.Error("walkLess does not follow walk order")
	}
}

func TestSearchGrepCursorSameLine(t *testing.T) {
	root := t.TempDir()
	os.WriteFile(filepath.Join(root, "m.txt"), []byte("x1 x2 x3\nx4\n"), 0o644)
	in := SearchGrepInput{Pattern: `x\d`, Path: root, Multiline: true, MaxMatches: 1}
	byOffset, _ := pages(t, in, false)
	byCursor, _ := pages(t, in, true)
	if len(byOffset) != 4 || strings.Join(byOffset, "|") != strings.Join(byCursor, "|") {
		t.Errorf("multiline several matches on a line: cursor %v, offset %v", byCursor, byOffset)
	}
}
