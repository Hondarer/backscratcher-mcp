package bridge

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// deleteTree makes a source and a destination for delete: the destination holds the source's
// files plus entries to delete and entries delete keeps (excluded, partial, below excluded).
func deleteTree(t *testing.T) (src, dst string) {
	t.Helper()
	src, dst = t.TempDir(), t.TempDir()
	writeFiles(t, src, "a.txt", "keep/b.txt")
	mkdirs(t, src, "emptysrc")
	writeFiles(t, dst, "a.txt", "keep/b.txt",
		"extra.txt",             // only at the destination
		"olddir/x/y.txt",        // a directory tree only at the destination
		"keep/old.txt",          // inside a directory the source has
		"top.pyc",               // excluded
		"cache/z.pyc",           // excluded, so its directory stays
		"node_modules/pkg/i.js", // below an excluded directory
		"big.bin"+partSuffix,    // a partial file
	)
	mkdirs(t, dst, "emptydst")
	return src, dst
}

// deleteWant is in the order of removal: deepest first, then by name.
var deleteWant = []string{"olddir/x/y.txt", "keep/old.txt", "olddir/x", "emptydst", "extra.txt", "olddir"}

func deleteRows(out TransferOutput) []string {
	var rows []string
	for _, r := range out.Files {
		if r.Result == "deleted" || r.Result == "would-delete" {
			rows = append(rows, r.Path)
		}
	}
	return rows
}

func exists(t *testing.T, root string, names ...string) {
	t.Helper()
	for _, n := range names {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(n))); err != nil {
			t.Errorf("%s: %v", n, err)
		}
	}
}

func gone(t *testing.T, root string, names ...string) {
	t.Helper()
	for _, n := range names {
		if _, err := os.Lstat(filepath.Join(root, filepath.FromSlash(n))); !os.IsNotExist(err) {
			t.Errorf("%s still exists: %v", n, err)
		}
	}
}

var deleteKept = []string{"a.txt", "keep/b.txt", "emptysrc", "top.pyc", "cache/z.pyc", "node_modules/pkg/i.js", "big.bin" + partSuffix}

func TestTransferDelete(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := deleteTree(t)
		_, tr := newLink(t, nil)
		in := dirsInput(pull, src, dst)
		in.Delete, in.DryRun = true, true
		out := transferDirs(t, tr, pull, in)
		if got := deleteRows(out); !slices.Equal(got, deleteWant) || out.Deleted != len(deleteWant) || out.Failed != 0 {
			t.Fatalf("dry_run: rows %v deleted %d, want %v: %+v", got, out.Deleted, deleteWant, out)
		}
		for _, r := range out.Files {
			if r.Result == "deleted" {
				t.Errorf("dry_run deleted %s", r.Path)
			}
		}
		exists(t, dst, deleteWant...)

		in.DryRun = false
		out = transferDirs(t, tr, pull, in)
		if got := deleteRows(out); !slices.Equal(got, deleteWant) || out.Deleted != len(deleteWant) || out.Failed != 0 {
			t.Fatalf("delete: rows %v deleted %d, want %v: %+v", got, out.Deleted, deleteWant, out)
		}
		for _, r := range out.Files {
			if slices.Contains(deleteWant, r.Path) && r.Result != "deleted" {
				t.Errorf("row %+v, want deleted", r)
			}
		}
		gone(t, dst, deleteWant...)
		exists(t, dst, deleteKept...)

		// Nothing is left to delete.
		out = transferDirs(t, tr, pull, in)
		if out.Deleted != 0 || len(deleteRows(out)) != 0 {
			t.Errorf("second delete: %+v", out)
		}
	})
}

// Without delete, nothing changes at the destination beyond the transfer; a single file ignores it.
func TestTransferWithoutDelete(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := deleteTree(t)
		_, tr := newLink(t, nil)
		out := transferDirs(t, tr, pull, dirsInput(pull, src, dst))
		if out.Deleted != 0 || len(deleteRows(out)) != 0 {
			t.Errorf("transfer: %+v", out)
		}
		exists(t, dst, deleteWant...)

		in := dirsInput(pull, filepath.Join(src, "a.txt"), filepath.Join(dst, "a.txt"))
		in.Delete, in.Overwrite = true, true
		out = transferDirs(t, tr, pull, in)
		if out.Deleted != 0 || out.Failed != 0 {
			t.Errorf("single file: %+v", out)
		}
		exists(t, dst, deleteWant...)
	})
}

func TestTransferDeleteLinks(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := deleteTree(t)
		outside := t.TempDir()
		writeFiles(t, outside, "f.txt")
		makeTransferLink(t, dst, "oldlink", "a.txt")
		makeTransferLink(t, dst, "outlink", filepath.ToSlash(outside))
		_, tr := newLink(t, nil)
		if pull {
			pol, err := policy.New(policy.Options{AllowPaths: []string{dst}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			tr.local = pol
		}
		in := dirsInput(pull, src, dst)
		in.Delete = true
		out := transferDirs(t, tr, pull, in)
		for _, name := range []string{"oldlink", "outlink"} {
			wantTransferRow(t, out, name, "", "deleted")
		}
		// The links go; their targets stay.
		gone(t, dst, "oldlink", "outlink")
		exists(t, dst, "a.txt")
		exists(t, outside, "f.txt")
	})
}

// A failed entry stops every deletion, and one row for the root says why.
func TestTransferDeleteAfterFailure(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := deleteTree(t)
		if err := os.WriteFile(filepath.Join(dst, "a.txt"), []byte("different"), 0o644); err != nil {
			t.Fatal(err)
		}
		_, tr := newLink(t, nil)
		in := dirsInput(pull, src, dst)
		in.Delete = true
		for _, dry := range []bool{true, false} {
			in.DryRun = dry
			out := transferDirs(t, tr, pull, in)
			if r := wantTransferRow(t, out, ".", "", "skipped"); !strings.Contains(r.Error, "1 entry failed") {
				t.Errorf("reason: %+v", r)
			}
			if out.Deleted != 0 || len(deleteRows(out)) != 0 || out.Failed != 1 {
				t.Errorf("dry_run=%v: %+v", dry, out)
			}
			exists(t, dst, deleteWant...)
		}
	})
}

// An unreadable entry makes the listing incomplete, which stops every deletion.
func TestTransferDeleteIncompleteListing(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a directory that the user cannot read (POSIX permissions, not root)")
	}
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := deleteTree(t)
		// The remote side is the destination of a push and the source of a pull.
		remote := dst
		if pull {
			remote = src
		}
		locked := filepath.Join(remote, "locked")
		mkdirs(t, remote, "locked")
		if err := os.Chmod(locked, 0); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Chmod(locked, 0o755) })
		_, tr := newLink(t, nil)
		in := dirsInput(pull, src, dst)
		in.Delete = true
		out := transferDirs(t, tr, pull, in)
		if r := wantTransferRow(t, out, ".", "", "skipped"); !strings.Contains(r.Error, "listing is incomplete") {
			t.Errorf("reason: %+v", r)
		}
		if out.Deleted != 0 {
			t.Errorf("deleted: %+v", out)
		}
		exists(t, dst, deleteWant...)
	})
}

// A truncated manifest fails the transfer before anything is deleted.
func TestTransferDeleteTruncatedManifest(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := deleteTree(t)
		_, tr := newLink(t, func(_ *link, _ context.Context, name string, _ map[string]any) (mcp.Result, error) {
			if name == "fs_manifest" {
				return &mcp.CallToolResult{StructuredContent: wire.FsManifestOutput{Truncated: true, NextOffset: 1}}, nil
			}
			return nil, nil
		})
		in := dirsInput(pull, src, dst)
		in.Delete = true
		op := tr.push
		if pull {
			op = tr.pull
		}
		if _, _, err := op(context.Background(), nil, in); err == nil || !strings.Contains(err.Error(), "too many files") {
			t.Errorf("transfer: %v", err)
		}
		exists(t, dst, deleteWant...)
	})
}

// rowsWith returns the paths of the rows with the result, in output order.
func rowsWith(out TransferOutput, result string) []string {
	var rows []string
	for _, r := range out.Files {
		if r.Result == result {
			rows = append(rows, r.Path)
		}
	}
	return rows
}

func writeContent(t *testing.T, root, name, content string) {
	t.Helper()
	p := filepath.Join(root, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// A destination entry whose name differs from a source entry only in letter case or Unicode
// normalization may be the same entry on the destination file system, so it is kept with a
// skipped row, and so is everything below it. The contents match, so that a file system that
// treats the names as one file reports the files as unchanged.
func TestTransferDeleteFoldedNames(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := t.TempDir(), t.TempDir()
		nfc, nfd := "Caf\u00e9.txt", "Cafe\u0301.txt"
		writeContent(t, src, "docs/Readme.md", "readme")
		writeContent(t, src, nfc, "cafe")
		writeContent(t, src, "Assets/a.txt", "a")
		writeContent(t, dst, "docs/README.md", "readme")
		writeContent(t, dst, nfd, "cafe")
		writeContent(t, dst, "assets/old.txt", "old")
		_, tr := newLink(t, nil)
		in := dirsInput(pull, src, dst)
		in.Delete = true
		out := transferDirs(t, tr, pull, in)
		for name, source := range map[string]string{"docs/README.md": "docs/Readme.md", nfd: nfc, "assets": "Assets"} {
			if r := wantTransferRow(t, out, name, "", "skipped"); !strings.Contains(r.Error, strconv.Quote(source)) {
				t.Errorf("reason: %+v", r)
			}
		}
		if out.Deleted != 0 || out.Failed != 0 || slices.Contains(rowsWith(out, "skipped"), "assets/old.txt") {
			t.Errorf("transfer: %+v", out)
		}
		exists(t, dst, "docs/README.md", nfd, "assets/old.txt")
	})
}

// Nothing below a source entry that is not a directory is deleted, and entries that are not files,
// directories or links (FIFOs, Windows junctions) are kept at the destination with the directories
// that hold them.
func TestTransferDeleteBelowSourceEntries(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := t.TempDir(), t.TempDir()
		writeFiles(t, src, "a.txt")
		testutil.SpecialEntry(t, filepath.Join(src, "special"))
		writeFiles(t, dst, "a.txt", "special/u.txt", "extra.txt")
		mkdirs(t, dst, "onlydst")
		testutil.SpecialEntry(t, filepath.Join(dst, "onlydst", "other"))
		_, tr := newLink(t, nil)
		in := dirsInput(pull, src, dst)
		in.Delete = true
		out := transferDirs(t, tr, pull, in)
		if got := deleteRows(out); !slices.Equal(got, []string{"extra.txt"}) || out.Failed != 0 {
			t.Errorf("rows %v: %+v", got, out)
		}
		exists(t, dst, "special/u.txt", "onlydst/other")
		gone(t, dst, "extra.txt")
	})
}

// A source link reported as skipped (absolute target) keeps the destination directory of the same
// name and everything in it.
func TestTransferDeleteBelowSkippedLink(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := t.TempDir(), t.TempDir()
		writeFiles(t, src, "a.txt")
		target := filepath.ToSlash(t.TempDir())
		makeTransferLink(t, src, "shared", target)
		writeFiles(t, dst, "a.txt", "shared/upload.bin", "extra.txt")
		_, tr := newLink(t, nil)
		in := dirsInput(pull, src, dst)
		in.Delete = true
		out := transferDirs(t, tr, pull, in)
		wantTransferRow(t, out, "shared", target, "skipped")
		if got := deleteRows(out); !slices.Equal(got, []string{"extra.txt"}) || out.Failed != 0 {
			t.Errorf("rows %v: %+v", got, out)
		}
		exists(t, dst, "shared/upload.bin")
	})
}

// A destination root that links to a directory is followed for delete too.
func TestTransferDeleteLinkedRoot(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := deleteTree(t)
		root := filepath.Join(t.TempDir(), "current")
		testutil.LinkDir(t, dst, root)
		_, tr := newLink(t, nil)
		in := dirsInput(pull, src, root)
		in.Delete = true
		out := transferDirs(t, tr, pull, in)
		if got := deleteRows(out); !slices.Equal(got, deleteWant) || out.Failed != 0 {
			t.Fatalf("rows %v, want %v: %+v", got, deleteWant, out)
		}
		gone(t, dst, deleteWant...)
		exists(t, dst, deleteKept...)
	})
}

// A dry_run into a destination that does not exist yet has nothing to delete.
func TestTransferDeleteMissingDestination(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, _ := deleteTree(t)
		_, tr := newLink(t, nil)
		in := dirsInput(pull, src, filepath.Join(t.TempDir(), "missing"))
		in.Delete, in.DryRun = true, true
		out := transferDirs(t, tr, pull, in)
		if out.Deleted != 0 || len(rowsWith(out, "skipped")) != 0 || out.Failed != 0 {
			t.Errorf("transfer: %+v", out)
		}
	})
}

// transfer_pull removes nothing that --transfer-allow-path does not allow to write. The transfer
// itself checks the destination first, so the deletion is called directly with a policy that
// allows only a directory below it.
func TestTransferPullDeleteOutsideAllowPath(t *testing.T) {
	_, dst := deleteTree(t)
	_, tr := newLink(t, nil)
	pol, err := policy.New(policy.Options{AllowPaths: []string{filepath.Join(dst, "keep")}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tr.local = pol
	var out TransferOutput
	source := newSourceTree([]string{"keep", "emptysrc"}, []string{"a.txt", "keep/b.txt"})
	in := TransferInput{Delete: true, Exclude: dirsExclude}
	if err := tr.pullDelete(context.Background(), &out, in, dst, source, 0); err != nil {
		t.Fatal(err)
	}
	if got := rowsWith(out, "deleted"); !slices.Equal(got, []string{"keep/old.txt"}) {
		t.Errorf("deleted %v: %+v", got, out)
	}
	denied := []string{"olddir/x/y.txt", "olddir/x", "emptydst", "extra.txt", "olddir"}
	if got := rowsWith(out, "error"); !slices.Equal(got, denied) || out.Failed != len(denied) {
		t.Errorf("errors %v, want %v: %+v", got, denied, out)
	}
	for _, r := range out.Files {
		if r.Result == "error" && !strings.Contains(r.Error, "policy") {
			t.Errorf("reason: %+v", r)
		}
	}
	exists(t, dst, denied...)
	gone(t, dst, "keep/old.txt")
}

// A removal that fails is an error row counted in failed, and the other removals go on.
func TestTransferDeleteRemoveFails(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := deleteTree(t)
		var hook func(*link, context.Context, string, map[string]any) (mcp.Result, error)
		var failing []string
		if pull {
			if runtime.GOOS == "windows" || os.Geteuid() == 0 {
				t.Skip("needs a directory whose entries the user cannot remove (POSIX permissions, not root)")
			}
			locked := filepath.Join(dst, "olddir", "x")
			if err := os.Chmod(locked, 0o555); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { os.Chmod(locked, 0o755) })
			failing = []string{"olddir/x/y.txt", "olddir/x", "olddir"} // the directories are not empty
		} else {
			hook = func(_ *link, _ context.Context, name string, args map[string]any) (mcp.Result, error) {
				if p, _ := args["path"].(string); name == "fs_remove" && strings.HasSuffix(p, "/extra.txt") {
					return &mcp.CallToolResult{IsError: true, Content: []mcp.Content{&mcp.TextContent{Text: "remove denied"}}}, nil
				}
				return nil, nil
			}
			failing = []string{"extra.txt"}
		}
		_, tr := newLink(t, hook)
		in := dirsInput(pull, src, dst)
		in.Delete = true
		out := transferDirs(t, tr, pull, in)
		if got := rowsWith(out, "error"); !slices.Equal(got, failing) || out.Failed != len(failing) {
			t.Errorf("errors %v, want %v: %+v", got, failing, out)
		}
		var deleted []string
		for _, p := range deleteWant {
			if !slices.Contains(failing, p) {
				deleted = append(deleted, p)
			}
		}
		if got := rowsWith(out, "deleted"); !slices.Equal(got, deleted) || out.Deleted != len(deleted) {
			t.Errorf("deleted %v, want %v: %+v", got, deleted, out)
		}
		exists(t, dst, failing...)
	})
}

// A local destination that cannot be walked completely stops every deletion of a pull.
func TestTransferPullDeleteUnreadableDestination(t *testing.T) {
	if runtime.GOOS == "windows" || os.Geteuid() == 0 {
		t.Skip("needs a directory that the user cannot read (POSIX permissions, not root)")
	}
	src, dst := deleteTree(t)
	mkdirs(t, dst, "locked")
	locked := filepath.Join(dst, "locked")
	if err := os.Chmod(locked, 0); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.Chmod(locked, 0o755) })
	_, tr := newLink(t, nil)
	in := dirsInput(true, src, dst)
	in.Delete = true
	out := transferDirs(t, tr, true, in)
	if r := wantTransferRow(t, out, ".", "", "skipped"); !strings.Contains(r.Error, "could not be listed completely") {
		t.Errorf("reason: %+v", r)
	}
	if out.Deleted != 0 {
		t.Errorf("deleted: %+v", out)
	}
	exists(t, dst, deleteWant...)
}

// Beyond maxListed rows, unchanged, sent and would-send rows are omitted before the others, and the
// reason for not deleting is the first row.
func TestTransferDeleteManyRows(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := t.TempDir(), t.TempDir()
		var names, extras []string
		for i := range maxListed + 100 {
			names = append(names, fmt.Sprintf("f%03d.txt", i))
		}
		for i := range 300 {
			extras = append(extras, fmt.Sprintf("old%03d.txt", i))
		}
		writeFiles(t, src, names...)
		writeFiles(t, dst, extras...)
		_, tr := newLink(t, nil)
		in := dirsInput(pull, src, dst)
		in.Delete, in.DryRun = true, true
		out := transferDirs(t, tr, pull, in)
		if !out.Truncated || len(out.Files) != maxListed || out.Transferred != len(names) || out.Deleted != len(extras) {
			t.Fatalf("dry_run: truncated %v, %d rows: %+v", out.Truncated, len(out.Files), out)
		}
		if got := rowsWith(out, "would-delete"); !slices.Equal(got, extras) {
			t.Errorf("would-delete rows %d, want %d", len(got), len(extras))
		}
		if got := rowsWith(out, "would-send"); !slices.Equal(got, names[:maxListed-len(extras)]) {
			t.Errorf("would-send rows %d, want the first %d", len(got), maxListed-len(extras))
		}

		// A failed entry: the reason row comes first and the failure stays, with or without delete.
		writeContent(t, dst, names[len(names)-1], "different")
		for _, del := range []bool{true, false} {
			in.Delete = del
			out = transferDirs(t, tr, pull, in)
			if !out.Truncated || len(out.Files) != maxListed || out.Failed != 1 {
				t.Fatalf("delete=%v: truncated %v, %d rows: %+v", del, out.Truncated, len(out.Files), out)
			}
			wantTransferRow(t, out, names[len(names)-1], "", "exists")
			if r := out.Files[0]; del != (r.Path == "." && r.Result == "skipped" && strings.Contains(r.Error, "1 entry failed")) {
				t.Errorf("delete=%v: first row %+v", del, r)
			}
		}
	})
}

// The local walk lists an excluded directory, which delete keeps, but not the entries below it.
func TestLocalTreeSkipsExcludedDirectories(t *testing.T) {
	_, dst := deleteTree(t)
	tree, err := localTree(dst, dirsExclude)
	if err != nil {
		t.Fatal(err)
	}
	all := slices.Concat(tree.files, tree.dirs, tree.links, tree.others)
	if !slices.Contains(tree.dirs, "node_modules") || slices.ContainsFunc(all, func(p string) bool { return strings.HasPrefix(p, "node_modules/") }) {
		t.Errorf("tree %+v", tree)
	}
}
