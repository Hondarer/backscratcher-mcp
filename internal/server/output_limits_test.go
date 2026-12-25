package server

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

const smallOutput = 8 << 10

// connectSmallOutput connects to a server whose output limit is smallOutput.
func connectSmallOutput(t *testing.T) *mcp.ClientSession {
	t.Helper()
	cfg := config.Default()
	cfg.MaxOutputBytes = smallOutput
	cfg.MaxJobs = 0 // The tests start many jobs; a slow machine must not reach the limit.
	cfg.LogFile = filepath.Join(t.TempDir(), "audit.log")
	al, err := audit.Open(cfg.LogFile)
	if err != nil {
		t.Fatal(err)
	}
	pol, err := NewPolicy(cfg, nil, al)
	if err != nil {
		t.Fatal(err)
	}
	s, closeServer := New(cfg, Session{Policy: pol, Audit: al})
	t.Cleanup(func() {
		closeServer()
		al.Close()
	})
	return testutil.Connect(t, s, nil)
}

// manyFiles creates n files with long names, each with one line containing "needle".
func manyFiles(t *testing.T, n int) string {
	t.Helper()
	dir := t.TempDir()
	for i := range n {
		name := fmt.Sprintf("%04d-%s.txt", i, strings.Repeat("n", 80))
		if err := os.WriteFile(filepath.Join(dir, name), []byte("a needle here\n"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

// pageAll calls tool with offset until the result is complete. It checks that every page fits the
// output limit (list is the JSON of the page's items) and returns the number of items per page.
func pageAll(t *testing.T, cs *mcp.ClientSession, tool string, args map[string]any, items func(map[string]json.RawMessage) []json.RawMessage) (pages []int, all []string) {
	t.Helper()
	offset := 0
	for range 100 {
		args["offset"] = offset
		out := testutil.Call[map[string]json.RawMessage](t, cs, tool, args)
		list := items(out)
		size := 0
		for _, it := range list {
			size += len(it) + 1
			all = append(all, string(it))
		}
		if size > smallOutput {
			t.Fatalf("%s offset %d: %d bytes of items over the %d-byte limit", tool, offset, size, smallOutput)
		}
		pages = append(pages, len(list))
		var truncated bool
		var next int
		json.Unmarshal(out["truncated"], &truncated)
		json.Unmarshal(out["next_offset"], &next)
		if !truncated {
			return pages, all
		}
		if next != offset+len(list) {
			t.Fatalf("%s: next_offset %d after %d items from %d", tool, next, len(list), offset)
		}
		offset = next
	}
	t.Fatalf("%s did not complete", tool)
	return nil, nil
}

func field(name string) func(map[string]json.RawMessage) []json.RawMessage {
	return func(out map[string]json.RawMessage) []json.RawMessage {
		var list []json.RawMessage
		json.Unmarshal(out[name], &list)
		return list
	}
}

// The list and search tools stop at the output limit and continue with offset and next_offset.
func TestListAndSearchFitTheOutputLimit(t *testing.T) {
	const n = 300
	dir := manyFiles(t, n)
	cs := connectSmallOutput(t)
	for _, tc := range []struct {
		tool  string
		args  map[string]any
		items string
	}{
		{"fs_list", map[string]any{"path": dir}, "entries"},
		{"search_find", map[string]any{"path": dir, "type": "file"}, "paths"},
		{"search_find", map[string]any{"path": dir, "type": "file", "sort": "mtime"}, "paths"},
		{"search_grep", map[string]any{"path": dir, "pattern": "needle", "max_matches": 2000}, "matches"},
		{"search_grep", map[string]any{"path": dir, "pattern": "needle", "output_mode": "files", "max_matches": 2000}, "files"},
		{"fs_manifest", map[string]any{"path": dir}, "files"},
	} {
		pages, all := pageAll(t, cs, tc.tool, tc.args, field(tc.items))
		if len(pages) < 2 {
			t.Errorf("%s %v: one page of %d items; the output limit did not apply", tc.tool, tc.args, len(all))
		}
		seen := map[string]bool{}
		for _, it := range all {
			seen[it] = true
		}
		if len(all) != n || len(seen) != n {
			t.Errorf("%s %v: %d items (%d distinct), want %d", tc.tool, tc.args, len(all), len(seen), n)
		}
	}
}

// Context lines are capped at 50 before and after a match.
func TestGrepContextIsCapped(t *testing.T) {
	dir := t.TempDir()
	var b strings.Builder
	for i := range 200 {
		if i == 100 {
			b.WriteString("needle\n")
		} else {
			fmt.Fprintf(&b, "line %d\n", i)
		}
	}
	os.WriteFile(filepath.Join(dir, "f.txt"), []byte(b.String()), 0o644)
	cs := connect(t)
	out := testutil.Call[struct {
		Matches []struct {
			Before []string `json:"before"`
			After  []string `json:"after"`
		} `json:"matches"`
	}](t, cs, "search_grep", map[string]any{"path": dir, "pattern": "needle", "context": 50})
	if len(out.Matches) != 1 || len(out.Matches[0].Before) != 50 || len(out.Matches[0].After) != 50 {
		t.Fatalf("context: %d matches, %+v", len(out.Matches), out.Matches)
	}
}
