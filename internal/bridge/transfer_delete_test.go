package bridge

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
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
			if r := wantTransferRow(t, out, ".", "", "skipped"); !strings.Contains(r.Error, "1 entries failed") {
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
