package bridge

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// dirsExclude is the exclude of the transfers of dirTree.
var dirsExclude = []string{"*.pyc", "node_modules"}

// dirTree makes a source tree with every kind of directory a transfer meets, and returns the
// directories without files to send that a transfer to a missing destination creates.
func dirTree(t *testing.T) (root string, created []string) {
	t.Helper()
	root = filepath.Join(t.TempDir(), "src")
	mkdirs(t, root,
		"empty",            // no contents
		"onlyexcluded",     // only files that exclude skips
		"onlylink",         // only a link
		"node_modules/pkg", // excluded with everything below it
		"nested/a/b",       // empty directories inside each other
		"withfile/sub",     // a file beside an empty directory
	)
	writeFiles(t, root, "onlyexcluded/x.pyc", "withfile/f.txt", "node_modules/pkg/index.js", "top.txt")
	testutil.LinkDir(t, t.TempDir(), filepath.Join(root, "onlylink", "lnk"))
	return root, []string{"empty", "nested", "nested/a", "nested/a/b", "onlyexcluded", "onlylink", "withfile/sub"}
}

func mkdirs(t *testing.T, root string, dirs ...string) {
	t.Helper()
	for _, d := range dirs {
		if err := os.MkdirAll(filepath.Join(root, filepath.FromSlash(d)), 0o755); err != nil {
			t.Fatal(err)
		}
	}
}

func writeFiles(t *testing.T, root string, files ...string) {
	t.Helper()
	for _, f := range files {
		p := filepath.Join(root, filepath.FromSlash(f))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(f), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// treeDirs lists the directories below root (root excluded), slash-separated and sorted.
func treeDirs(t *testing.T, root string) []string {
	t.Helper()
	var dirs []string
	err := filepath.WalkDir(root, func(p string, de os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if de.IsDir() && p != root {
			rel, _ := filepath.Rel(root, p)
			dirs = append(dirs, filepath.ToSlash(rel))
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	slices.Sort(dirs)
	return dirs
}

func transferDirs(t *testing.T, tr *transfer, pull bool, in TransferInput) TransferOutput {
	t.Helper()
	op := tr.push
	if pull {
		op = tr.pull
	}
	_, out, err := op(context.Background(), nil, in)
	if err != nil {
		t.Fatalf("transfer: %v", err)
	}
	return out
}

// dirsCase runs a test for push and for pull. The target works on the test's directories, so the
// same source tree serves as the local source of a push and the remote source of a pull.
func dirsCase(t *testing.T, fn func(t *testing.T, pull bool)) {
	t.Run("push", func(t *testing.T) { fn(t, false) })
	t.Run("pull", func(t *testing.T) { fn(t, true) })
}

func dirsInput(pull bool, src, dst string) TransferInput {
	if pull {
		return TransferInput{RemotePath: src, LocalPath: dst, Exclude: dirsExclude}
	}
	return TransferInput{LocalPath: src, RemotePath: dst, Exclude: dirsExclude}
}

// A directory transfer creates every directory that exclude does not skip, also those without
// files to send, and counts the ones it creates without a file in dirs. A second transfer creates
// nothing.
func TestTransferCreatesDirectories(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, created := dirTree(t)
		dst := filepath.Join(t.TempDir(), "dst")
		l, tr := newLink(t, nil)
		out := transferDirs(t, tr, pull, dirsInput(pull, src, dst))
		if out.Dirs != len(created) || out.Failed != 0 || out.Transferred != 2 {
			t.Fatalf("transfer: %+v, want dirs %d", out, len(created))
		}
		want := slices.Sorted(slices.Values(append(slices.Clone(created), "withfile")))
		if got := treeDirs(t, dst); !slices.Equal(got, want) {
			t.Errorf("directories:\n%v\nwant\n%v", got, want)
		}
		for _, p := range []string{"onlyexcluded/x.pyc", "onlylink/lnk", "node_modules"} {
			if _, err := os.Lstat(filepath.Join(dst, filepath.FromSlash(p))); !os.IsNotExist(err) {
				t.Errorf("%s was transferred: %v", p, err)
			}
		}
		if !pull {
			// Only the directories that are not above another one to create are called.
			if got := l.count("fs_mkdir"); got != 5 {
				t.Errorf("fs_mkdir calls = %d, want 5", got)
			}
		}

		l, tr = newLink(t, nil)
		out = transferDirs(t, tr, pull, dirsInput(pull, src, dst))
		if out.Dirs != 0 || out.Failed != 0 || out.Unchanged != 2 {
			t.Errorf("second transfer: %+v", out)
		}
		if got := l.count("fs_mkdir"); got != 0 {
			t.Errorf("second transfer: fs_mkdir calls = %d", got)
		}
	})
}

// A source without files creates the destination root too, which counts in dirs.
func TestTransferCreatesRootWithoutFiles(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		for _, tc := range []struct {
			name string
			dirs []string
			want int
		}{
			{name: "empty", want: 1},
			{name: "only directories", dirs: []string{"a/b", "c"}, want: 4},
		} {
			t.Run(tc.name, func(t *testing.T) {
				src := t.TempDir()
				mkdirs(t, src, tc.dirs...)
				dst := filepath.Join(t.TempDir(), "dst")
				_, tr := newLink(t, nil)
				out := transferDirs(t, tr, pull, dirsInput(pull, src, dst))
				if out.Dirs != tc.want || out.Failed != 0 {
					t.Fatalf("transfer: %+v, want dirs %d", out, tc.want)
				}
				if got := treeDirs(t, dst); !slices.Equal(got, treeDirs(t, src)) {
					t.Errorf("directories %v, want %v", got, treeDirs(t, src))
				}
			})
		}
	})
}

// dry_run counts the directories it would create and changes nothing.
func TestTransferDirsDryRun(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, created := dirTree(t)
		dst := filepath.Join(t.TempDir(), "dst")
		in := dirsInput(pull, src, dst)
		in.DryRun = true
		l, tr := newLink(t, nil)
		out := transferDirs(t, tr, pull, in)
		if out.Dirs != len(created) || out.Transferred != 2 {
			t.Fatalf("dry_run: %+v, want dirs %d", out, len(created))
		}
		if _, err := os.Lstat(dst); !os.IsNotExist(err) {
			t.Errorf("dry_run created the destination: %v", err)
		}
		if got := l.count("fs_mkdir"); got != 0 {
			t.Errorf("dry_run: fs_mkdir calls = %d", got)
		}
	})
}

// A file in the destination with the name of a directory to create is an error of that directory;
// the other directories and the files are transferred.
func TestTransferDirBlockedByFile(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, created := dirTree(t)
		dst := filepath.Join(t.TempDir(), "dst")
		writeFiles(t, dst, "empty")
		_, tr := newLink(t, nil)
		out := transferDirs(t, tr, pull, dirsInput(pull, src, dst))
		if out.Dirs != len(created)-1 || out.Failed != 1 || out.Transferred != 2 {
			t.Fatalf("transfer: %+v, want dirs %d", out, len(created)-1)
		}
		i := slices.IndexFunc(out.Files, func(r FileResult) bool { return r.Path == "empty" })
		if i < 0 || out.Files[i].Result != "error" || out.Files[i].Error == "" {
			t.Errorf("no error for the directory: %+v", out.Files)
		}
		if fi, err := os.Stat(filepath.Join(dst, "empty")); err != nil || fi.IsDir() {
			t.Errorf("the file was replaced: %v", err)
		}
		if _, err := os.Stat(filepath.Join(dst, "nested", "a", "b")); err != nil {
			t.Errorf("another directory was not created: %v", err)
		}
	})
}

// A pull checks the directories that the target lists as it checks files: a path that leaves the
// destination is an error and nothing is created outside.
func TestPullRejectsDirsOutsideDestination(t *testing.T) {
	remote := t.TempDir()
	base := t.TempDir()
	dst := filepath.Join(base, "dst")
	abs := filepath.Join(t.TempDir(), "abs")
	_, tr := newLink(t, func(_ *link, _ context.Context, name string, _ map[string]any) (mcp.Result, error) {
		if name != "fs_manifest" {
			return nil, nil
		}
		m := wire.FsManifestOutput{Root: remote, Files: []wire.ManifestEntry{}, Dirs: []string{"../x", filepath.ToSlash(abs), "ok"}}
		return &mcp.CallToolResult{StructuredContent: m}, nil
	})
	out := transferDirs(t, tr, true, TransferInput{RemotePath: remote, LocalPath: dst})
	if out.Failed != 2 || out.Dirs != 2 { // dst and ok
		t.Fatalf("pull: %+v", out)
	}
	for _, p := range []string{"../x", filepath.ToSlash(abs)} {
		i := slices.IndexFunc(out.Files, func(r FileResult) bool { return r.Path == p })
		if i < 0 || out.Files[i].Result != "error" {
			t.Errorf("no error for %s: %+v", p, out.Files)
		}
	}
	for _, p := range []string{filepath.Join(base, "x"), abs} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Errorf("%s was created: %v", p, err)
		}
	}
	if _, err := os.Stat(filepath.Join(dst, "ok")); err != nil {
		t.Errorf("ok was not created: %v", err)
	}
}

// emptyDirs returns the root and the directories that hold no file, parents first.
func TestEmptyDirs(t *testing.T) {
	for _, tc := range []struct {
		dirs, files, want []string
	}{
		{want: []string{""}},
		{dirs: []string{"a", "a/b", "c"}, files: []string{"a/b/f"}, want: []string{"c"}},
		{dirs: []string{"b", "a", "a/x"}, files: []string{"f"}, want: []string{"a", "a/x", "b"}},
		{dirs: []string{"a", "a/b"}, files: []string{"a/f"}, want: []string{"a/b"}},
	} {
		if got := emptyDirs(tc.dirs, tc.files); !slices.Equal(got, tc.want) {
			t.Errorf("emptyDirs(%v, %v) = %q, want %q", tc.dirs, tc.files, got, tc.want)
		}
	}
}
