package bridge

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"

	"github.com/hondarer/backscratcher-mcp/internal/fswalk"
)

// sourceTree is the source listing that delete compares the destination with. Every entry counts,
// including the ones reported as skipped and, for a pull, the remote's other entries.
type sourceTree struct {
	all    map[string]bool   // every source entry
	nondir map[string]bool   // entries that are not directories: nothing below them is deleted
	folded map[string]string // foldName of each entry, to the entry
}

// newSourceTree lists the source directories and the source entries that are not directories
// (files, links, skipped and other entries), as slash-separated paths relative to the root.
func newSourceTree(dirs []string, nondirs ...[]string) sourceTree {
	s := sourceTree{all: map[string]bool{}, nondir: map[string]bool{}, folded: map[string]string{}}
	add := func(p string) {
		s.all[p] = true
		if _, ok := s.folded[foldName(p)]; !ok {
			s.folded[foldName(p)] = p
		}
	}
	for _, d := range dirs {
		add(d)
	}
	for _, l := range nondirs {
		for _, p := range l {
			add(p)
			s.nondir[p] = true
		}
	}
	return s
}

// foldName returns p in NFC with Unicode simple case folding, so that two names a file system may
// treat as the same entry (one that ignores letter case or normalization) fold to the same string.
func foldName(p string) string {
	return strings.Map(func(r rune) rune {
		// The smallest rune of the folding orbit stands for the orbit, as strings.EqualFold compares.
		low := r
		for f := unicode.SimpleFold(r); f != r; f = unicode.SimpleFold(f) {
			low = min(low, f)
		}
		return low
	}, norm.NFC.String(p))
}

// destTree is a destination listing: slash-separated paths relative to the destination root.
// others are entries that are not regular files, directories or symbolic links (FIFOs, sockets,
// devices, Windows junctions); delete keeps them.
type destTree struct {
	files, dirs, links, others []string
}

// deleteStep is one destination entry of a delete plan: removed, or kept with a skipped row when
// kept is set.
type deleteStep struct {
	path, kept string
}

// deletePlan returns the destination files, directories and links that delete removes, deepest
// first: entries that the source does not have, whose path has no element matching exclude, that
// are not partial files and that are not below a source entry that is not a directory. An entry
// whose name matches a source entry only after foldName is kept with a skipped row, together with
// everything below it. A directory that holds an entry to keep is kept too, so every removal is of
// a file, a link or an empty directory.
func deletePlan(src sourceTree, dst destTree, exclude []string) []deleteStep {
	// Destination directories kept because their name folds to a source entry's name.
	folded := map[string]bool{}
	for _, d := range dst.dirs {
		if _, ok := src.folded[foldName(d)]; ok && !src.all[d] {
			folded[d] = true
		}
	}
	keep := func(p string) bool {
		if src.all[p] || excluded(p, exclude) || strings.HasSuffix(p, partSuffix) {
			return true
		}
		for d := path.Dir(p); d != "."; d = path.Dir(d) {
			if src.nondir[d] || folded[d] {
				return true
			}
		}
		return false
	}
	holds := map[string]bool{} // directories with an entry to keep below them
	hold := func(p string) {
		for d := path.Dir(p); d != "." && !holds[d]; d = path.Dir(d) {
			holds[d] = true
		}
	}
	var steps []deleteStep
	var dirs []string
	for _, p := range dst.others {
		hold(p)
	}
	for i, list := range [][]string{dst.files, dst.links, dst.dirs} {
		for _, p := range list {
			if keep(p) {
				hold(p)
				continue
			}
			if s, ok := src.folded[foldName(p)]; ok {
				hold(p)
				steps = append(steps, deleteStep{path: p, kept: fmt.Sprintf("kept: the source has %q, which differs only in letter case or Unicode normalization", s)})
				continue
			}
			if i == 2 {
				dirs = append(dirs, p) // decided once every entry to keep is known
			} else {
				steps = append(steps, deleteStep{path: p})
			}
		}
	}
	for _, d := range dirs {
		if !holds[d] {
			steps = append(steps, deleteStep{path: d})
		}
	}
	slices.SortFunc(steps, func(a, b deleteStep) int {
		return cmp.Or(cmp.Compare(strings.Count(b.path, "/"), strings.Count(a.path, "/")), cmp.Compare(a.path, b.path))
	})
	return slices.CompactFunc(steps, func(a, b deleteStep) bool { return a.path == b.path })
}

// deleteBlocked returns why delete must not remove anything, or "" when it may: a failed entry
// (including directories and links that could not be created) or an incomplete listing.
func deleteBlocked(out *TransferOutput, incomplete string) string {
	switch {
	case out.Failed == 1:
		return "not deleting: 1 entry failed"
	case out.Failed > 1:
		return fmt.Sprintf("not deleting: %d entries failed", out.Failed)
	}
	return incomplete
}

// deleteEntries removes the planned entries with remove, or lists them as would-delete when remove
// is nil (dry_run). When blocked is set, nothing is removed and one skipped row for the root,
// placed first in files, carries the reason.
func deleteEntries(ctx context.Context, out *TransferOutput, blocked string, plan []deleteStep, remove func(string) error) error {
	if blocked != "" {
		out.Files = slices.Insert(out.Files, 0, FileResult{Path: ".", Result: "skipped", Error: blocked})
		return nil
	}
	for _, s := range plan {
		if err := ctx.Err(); err != nil {
			return err
		}
		r := FileResult{Path: s.path, Result: "would-delete"}
		switch {
		case s.kept != "":
			r.Result, r.Error = "skipped", s.kept
		case remove != nil:
			if err := remove(s.path); err != nil {
				r.Result, r.Error = "error", err.Error()
			} else {
				r.Result = "deleted"
			}
		}
		out.add(r)
	}
	return nil
}

// localTree lists the entries below a local directory, following root when it links to a
// directory but no link or junction below it. The entries below an excluded directory are not
// listed, since delete keeps the directory and everything in it.
func localTree(root string, exclude []string) (destTree, error) {
	var t destTree
	err := fswalk.Walk(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == root {
			return nil
		}
		rel, err := filepath.Rel(root, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		switch {
		case d.Type()&fs.ModeSymlink != 0:
			t.links = append(t.links, rel)
		case d.IsDir():
			t.dirs = append(t.dirs, rel)
			if excluded(rel, exclude) {
				return fs.SkipDir
			}
		case d.Type().IsRegular():
			t.files = append(t.files, rel)
		default:
			t.others = append(t.others, rel)
		}
		return nil
	})
	return t, err
}

// pullDelete removes the local entries below dest that the remote tree does not have.
func (t *transfer) pullDelete(ctx context.Context, out *TransferOutput, in TransferInput, dest string, src sourceTree, remoteSkipped int) error {
	if _, err := os.Lstat(dest); errors.Is(err, fs.ErrNotExist) {
		return nil // dry_run of a destination that does not exist yet
	}
	// Any error of the walk, including an entry that vanished during it, makes the listing incomplete.
	tree, err := localTree(dest, in.Exclude)
	var incomplete string
	switch {
	case err != nil:
		incomplete = "not deleting: the destination could not be listed completely: " + err.Error()
	case remoteSkipped > 0:
		incomplete = fmt.Sprintf("not deleting: the source listing is incomplete (%d unreadable entries)", remoteSkipped)
	}
	var remove func(string) error
	if !in.DryRun {
		remove = func(p string) error {
			name := filepath.Join(dest, filepath.FromSlash(p))
			// The entry itself is removed (a link, not its target), so the check is on its directory.
			if err := t.local.CheckWrite(filepath.Dir(name)); err != nil {
				return err
			}
			return os.Remove(name)
		}
	}
	return deleteEntries(ctx, out, deleteBlocked(out, incomplete), deletePlan(src, tree, in.Exclude), remove)
}

// pushDelete removes the remote entries below dest that the local tree does not have.
func (t *transfer) pushDelete(ctx context.Context, out *TransferOutput, in TransferInput, dest string, src sourceTree, remote destTree, remoteSkipped int) error {
	var incomplete string
	if remoteSkipped > 0 {
		incomplete = fmt.Sprintf("not deleting: the destination listing is incomplete (%d unreadable entries)", remoteSkipped)
	}
	var remove func(string) error
	if !in.DryRun {
		remove = func(p string) error {
			return callRemote(ctx, t.remote, "fs_remove", map[string]any{"path": strings.TrimRight(dest, `/\`) + "/" + p}, nil)
		}
	}
	return deleteEntries(ctx, out, deleteBlocked(out, incomplete), deletePlan(src, remote, in.Exclude), remove)
}
