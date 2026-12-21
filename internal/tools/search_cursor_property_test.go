package tools

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// grepResults flattens the results of one search_grep call (flat or grouped) into comparable strings.
func grepResults(out SearchGrepOutput) []string {
	var items []string
	for _, m := range out.Matches {
		items = append(items, fmt.Sprintf("%s:%d-%d:%q", m.Path, m.Line, m.EndLine, m.Text))
	}
	for _, f := range out.Files {
		for _, m := range f.Matches {
			items = append(items, fmt.Sprintf("%s:%d-%d:%q", f.Path, m.Line, m.EndLine, m.Text))
		}
	}
	return items
}

// pagesByCursor follows next_cursor until the search is complete and returns every result.
func pagesByCursor(t *testing.T, in SearchGrepInput) []string {
	t.Helper()
	var items []string
	for range 100 {
		out := grepOnce(t, in)
		items = append(items, grepResults(out)...)
		if !out.Truncated {
			return items
		}
		if out.NextCursor == "" {
			t.Fatal("truncated without next_cursor")
		}
		in.Cursor = out.NextCursor
	}
	t.Fatal("search did not finish")
	return nil
}

// Concatenating the pages that next_cursor leads through equals one bulk call, for every page size
// (a line with several matches spans pages in multiline mode; a/b comes before a.txt in walk order).
func TestSearchGrepPagesConcatenateToBulkResult(t *testing.T) {
	trees := map[string]map[string]string{
		"mixed": {
			"a/b":   "x x x x x\nx\n",
			"a.txt": "xx\n",
			"b.txt": "x\n\nx x\n",
		},
		"nested": {
			"a/x.txt":   "x\n\nxx x\n",
			"a.txt":     "x x\n",
			"d/z/w.txt": "x\nx\n",
			"c.txt":     "no\nxxx\n",
		},
	}
	for name, files := range trees {
		root := t.TempDir()
		for rel, text := range files {
			p := filepath.Join(root, filepath.FromSlash(rel))
			if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
				t.Fatal(err)
			}
		}
		for _, pattern := range []string{"x", "x+", "^x"} {
			for _, multiline := range []bool{false, true} {
				for _, group := range []bool{false, true} {
					in := SearchGrepInput{Pattern: pattern, Path: root, Multiline: multiline, GroupByFile: group}
					bulk := grepResults(grepOnce(t, in))
					if len(bulk) == 0 {
						t.Fatalf("%s %q: no results", name, pattern)
					}
					for per := 1; per <= 4; per++ {
						in.MaxMatches = per
						got := pagesByCursor(t, in)
						if strings.Join(got, "\n") != strings.Join(bulk, "\n") {
							t.Errorf("%s pattern %q multiline=%v group_by_file=%v max_matches=%d:\npaged: %v\nbulk:  %v",
								name, pattern, multiline, group, per, got, bulk)
						}
					}
				}
			}
		}
	}
}
