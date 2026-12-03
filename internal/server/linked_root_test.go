package server

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/hondarer/remote-hands-mcp/internal/testutil"
)

// search_grep, search_find and fs_manifest follow a root that links to a directory and report
// paths under the root as given; links below the root are not followed.
func TestSearchLinkedRoot(t *testing.T) {
	dir := t.TempDir()
	release := filepath.Join(dir, "releases", "42")
	os.MkdirAll(filepath.Join(release, "lib"), 0o755)
	os.WriteFile(filepath.Join(release, "app.js"), []byte("needle\n"), 0o644)
	os.WriteFile(filepath.Join(release, "lib", "a.js"), []byte("needle\n"), 0o644)
	other := filepath.Join(dir, "other")
	os.MkdirAll(other, 0o755)
	os.WriteFile(filepath.Join(other, "hidden.js"), []byte("needle\n"), 0o644)
	testutil.LinkDir(t, other, filepath.Join(release, "nested"))
	current := filepath.Join(dir, "current")
	testutil.LinkDir(t, release, current)
	want := []string{filepath.Join(current, "app.js"), filepath.Join(current, "lib", "a.js")}

	cs := connect(t)
	grep := testutil.Call[struct {
		FilesScanned int `json:"files_scanned"`
		Matches      []struct {
			Path string `json:"path"`
		} `json:"matches"`
	}](t, cs, "search_grep", map[string]any{"pattern": "needle", "path": current})
	var got []string
	for _, m := range grep.Matches {
		got = append(got, m.Path)
	}
	slices.Sort(got)
	if grep.FilesScanned != 2 || !slices.Equal(got, want) {
		t.Errorf("search_grep: scanned %d, matches %q", grep.FilesScanned, got)
	}

	find := testutil.Call[struct {
		Paths []string `json:"paths"`
	}](t, cs, "search_find", map[string]any{"path": current, "pattern": "*.js"})
	slices.Sort(find.Paths)
	if !slices.Equal(find.Paths, want) {
		t.Errorf("search_find: %q", find.Paths)
	}

	manifest := testutil.Call[struct {
		Files []struct {
			Path string `json:"path"`
		} `json:"files"`
	}](t, cs, "fs_manifest", map[string]any{"path": current})
	got = nil
	for _, f := range manifest.Files {
		got = append(got, f.Path)
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"app.js", "lib/a.js"}) {
		t.Errorf("fs_manifest: %q", got)
	}
}
