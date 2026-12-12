package server

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// manifestTree creates a tree with an empty directory, nested directories, directories with files,
// a version control directory and a link to a directory below the root.
func manifestTree(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	root := filepath.Join(dir, "root")
	for _, d := range []string{"empty", "a/b/c", "a/files", ".git/objects", "node_modules/pkg"} {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(d)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range []string{"top.txt", "a/files/x.txt", "a/b/y.go", ".git/HEAD", "node_modules/pkg/i.js"} {
		if err := os.WriteFile(filepath.Join(root, filepath.FromSlash(f)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	outside := filepath.Join(dir, "outside")
	if err := os.MkdirAll(filepath.Join(outside, "inner"), 0o755); err != nil {
		t.Fatal(err)
	}
	testutil.LinkDir(t, outside, filepath.Join(root, "linked"))
	return root
}

func sortedDirs(out wire.FsManifestOutput) []string {
	got := slices.Clone(out.Dirs)
	slices.Sort(got)
	return got
}

// fs_manifest lists every directory the walk enters below the root, with forward slashes (D1),
// and leaves out excluded directories and links to directories (D2).
func TestFsManifestDirs(t *testing.T) {
	root := manifestTree(t)
	cs := connect(t)

	out := testutil.Call[wire.FsManifestOutput](t, cs, "fs_manifest", map[string]any{"path": root})
	want := []string{"a", "a/b", "a/b/c", "a/files", "empty", "node_modules", "node_modules/pkg"}
	if got := sortedDirs(out); !slices.Equal(got, want) {
		t.Errorf("dirs = %q, want %q", got, want)
	}
	// LinkDir creates a junction on Windows, which must stay out of links.
	var wantLinks []wire.ManifestLink
	if runtime.GOOS != "windows" {
		target := filepath.Join(filepath.Dir(root), "outside")
		wantLinks = []wire.ManifestLink{{Path: "linked", Target: filepath.ToSlash(target)}}
	}
	if !slices.Equal(out.Links, wantLinks) {
		t.Errorf("links = %+v, want %+v", out.Links, wantLinks)
	}
	if len(out.Files) != 4 {
		t.Errorf("files = %+v, want 4", out.Files)
	}

	out = testutil.Call[wire.FsManifestOutput](t, cs, "fs_manifest", map[string]any{"path": root, "exclude_dirs": []string{"node_modules"}})
	want = []string{"a", "a/b", "a/b/c", "a/files", "empty"}
	if got := sortedDirs(out); !slices.Equal(got, want) {
		t.Errorf("exclude_dirs: dirs = %q, want %q", got, want)
	}

	out = testutil.Call[wire.FsManifestOutput](t, cs, "fs_manifest", map[string]any{"path": root, "exclude_dirs": []string{}})
	want = []string{".git", ".git/objects", "a", "a/b", "a/b/c", "a/files", "empty", "node_modules", "node_modules/pkg"}
	if got := sortedDirs(out); !slices.Equal(got, want) {
		t.Errorf("exclude_dirs []: dirs = %q, want %q", got, want)
	}

	// A root that is itself a directory with no subdirectories reports an empty array.
	out = testutil.Call[wire.FsManifestOutput](t, cs, "fs_manifest", map[string]any{"path": filepath.Join(root, "empty")})
	if out.Dirs == nil || len(out.Dirs) != 0 || len(out.Files) != 0 {
		t.Errorf("empty root: dirs = %#v, files = %+v", out.Dirs, out.Files)
	}
}

// With include, or with a file as path, dirs, links and others are empty arrays.
func TestFsManifestDirsEmpty(t *testing.T) {
	root := manifestTree(t)
	cs := connect(t)
	for _, args := range []map[string]any{
		{"path": root, "include": "**/*.txt"},
		{"path": root, "include": "*"},
		{"path": filepath.Join(root, "top.txt")},
	} {
		raw := testutil.Call[map[string]any](t, cs, "fs_manifest", args)
		for _, field := range []string{"dirs", "links", "others"} {
			entries, ok := raw[field].([]any)
			if !ok || len(entries) != 0 {
				t.Errorf("%v: %s = %#v, want []", args, field, raw[field])
			}
		}
	}
	// include does not count directories toward max_files.
	out := testutil.Call[wire.FsManifestOutput](t, cs, "fs_manifest", map[string]any{"path": root, "include": "**/*", "max_files": 4})
	if len(out.Files) != 4 || out.Truncated {
		t.Errorf("include with max_files 4: files = %+v, truncated = %v", out.Files, out.Truncated)
	}
}

// Reading a manifest in parts with max_files or the output limit returns every file and directory
// once (D4).
func TestFsManifestDirsPaging(t *testing.T) {
	dir := t.TempDir()
	var wantFiles, wantDirs []string
	long := strings.Repeat("d", 60)
	for i := range 80 {
		d := fmt.Sprintf("%02d-%s", i, long)
		wantDirs = append(wantDirs, d)
		if i%3 == 0 {
			wantDirs = append(wantDirs, d+"/sub")
		}
		if i%2 == 0 {
			wantFiles = append(wantFiles, d+"/f.txt")
		}
	}
	for _, d := range wantDirs {
		if err := os.MkdirAll(filepath.Join(dir, filepath.FromSlash(d)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	for _, f := range wantFiles {
		if err := os.WriteFile(filepath.Join(dir, filepath.FromSlash(f)), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	slices.Sort(wantFiles)
	slices.Sort(wantDirs)

	check := func(t *testing.T, cs *mcp.ClientSession, args map[string]any) {
		t.Helper()
		var files, dirs []string
		offset, pages := 0, 0
		for {
			args["offset"] = offset
			out := testutil.Call[wire.FsManifestOutput](t, cs, "fs_manifest", args)
			pages++
			for _, f := range out.Files {
				files = append(files, f.Path)
			}
			dirs = append(dirs, out.Dirs...)
			if !out.Truncated {
				break
			}
			if n := len(out.Files) + len(out.Dirs); out.NextOffset != offset+n {
				t.Fatalf("next_offset %d after %d entries from %d", out.NextOffset, n, offset)
			}
			offset = out.NextOffset
			if pages > 200 {
				t.Fatal("manifest did not complete")
			}
		}
		if pages < 2 {
			t.Errorf("one page; the limit did not apply")
		}
		slices.Sort(files)
		slices.Sort(dirs)
		if !slices.Equal(files, wantFiles) {
			t.Errorf("files = %q, want %q", files, wantFiles)
		}
		if !slices.Equal(dirs, wantDirs) {
			t.Errorf("dirs = %q, want %q", dirs, wantDirs)
		}
	}

	t.Run("max_files", func(t *testing.T) {
		check(t, connect(t), map[string]any{"path": dir, "max_files": 7})
	})
	t.Run("output_limit", func(t *testing.T) {
		check(t, connectSmallOutput(t), map[string]any{"path": dir})
	})
}
