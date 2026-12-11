package server

import (
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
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
		Dirs []string `json:"dirs"`
	}](t, cs, "fs_manifest", map[string]any{"path": current})
	got = nil
	for _, f := range manifest.Files {
		got = append(got, f.Path)
	}
	slices.Sort(got)
	if !slices.Equal(got, []string{"app.js", "lib/a.js"}) {
		t.Errorf("fs_manifest: %q", got)
	}
	if !slices.Equal(manifest.Dirs, []string{"lib"}) {
		t.Errorf("fs_manifest dirs: %q", manifest.Dirs)
	}
}

// fs_stat describes a link itself by default and what it points to with follow; link_target is
// returned either way for a symbolic link.
func TestFsStatFollow(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	os.MkdirAll(target, 0o755)
	link := filepath.Join(dir, "link")
	testutil.LinkDir(t, target, link)
	type stat struct {
		Entry struct {
			Type string `json:"type"`
		} `json:"entry"`
		LinkTarget string `json:"link_target"`
	}
	cs := connect(t)
	plain := testutil.Call[stat](t, cs, "fs_stat", map[string]any{"path": link})
	followed := testutil.Call[stat](t, cs, "fs_stat", map[string]any{"path": link, "follow": true})
	if plain.Entry.Type == "dir" || followed.Entry.Type != "dir" {
		t.Errorf("type without follow %q, with follow %q", plain.Entry.Type, followed.Entry.Type)
	}
	if runtime.GOOS == "windows" {
		return // a junction is not a symbolic link
	}
	if plain.LinkTarget != target || followed.LinkTarget != target {
		t.Errorf("link_target without follow %q, with follow %q", plain.LinkTarget, followed.LinkTarget)
	}
	os.Remove(target)
	testutil.Call[stat](t, cs, "fs_stat", map[string]any{"path": link})
	testutil.CallErr(t, cs, "fs_stat", map[string]any{"path": link, "follow": true})
}
