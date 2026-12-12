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
)

// deletePlan returns the destination entries (slash-separated, relative to the destination root)
// that delete removes, deepest first: entries that the source does not have, whose path has no
// element matching exclude, and that are not partial files. A directory that holds an entry to keep
// is kept too, so every removal is of a file, a link or an empty directory.
func deletePlan(source map[string]bool, files, dirs, links, exclude []string) []string {
	keep := func(p string) bool {
		return source[p] || excluded(p, exclude) || strings.HasSuffix(p, partSuffix)
	}
	holds := map[string]bool{} // directories with an entry to keep below them
	var remove []string
	for _, p := range slices.Concat(files, links, dirs) {
		if !keep(p) {
			continue
		}
		for d := path.Dir(p); d != "."; d = path.Dir(d) {
			holds[d] = true
		}
	}
	for _, p := range slices.Concat(files, links) {
		if !keep(p) {
			remove = append(remove, p)
		}
	}
	for _, d := range dirs {
		if !keep(d) && !holds[d] {
			remove = append(remove, d)
		}
	}
	slices.SortFunc(remove, func(a, b string) int {
		return cmp.Or(cmp.Compare(strings.Count(b, "/"), strings.Count(a, "/")), cmp.Compare(a, b))
	})
	return slices.Compact(remove)
}

// deleteBlocked returns why delete must not remove anything, or "" when it may: a failed entry
// (including directories and links that could not be created) or an incomplete listing.
func deleteBlocked(out *TransferOutput, incomplete string) string {
	if out.Failed > 0 {
		return fmt.Sprintf("not deleting: %d entries failed", out.Failed)
	}
	return incomplete
}

// deleteEntries removes the planned entries with remove, or lists them with dry_run. When blocked
// is set, nothing is removed and one skipped row for the root carries the reason.
func deleteEntries(ctx context.Context, out *TransferOutput, dryRun bool, blocked string, plan []string, remove func(string) error) error {
	if blocked != "" {
		out.add(FileResult{Path: ".", Result: "skipped", Error: blocked})
		return nil
	}
	for _, p := range plan {
		if err := ctx.Err(); err != nil {
			return err
		}
		r := FileResult{Path: p, Result: "would-delete"}
		if !dryRun {
			if err := remove(p); err != nil {
				r.Result, r.Error = "error", err.Error()
			} else {
				r.Result = "deleted"
			}
		}
		out.add(r)
	}
	return nil
}

// sourceSet lists every source entry, including the ones reported as skipped, so that delete keeps
// their counterparts at the destination.
func sourceSet(lists ...[]string) map[string]bool {
	set := map[string]bool{}
	for _, l := range lists {
		for _, p := range l {
			set[p] = true
		}
	}
	return set
}

// localTree lists the entries below a local directory without following symbolic links or
// junctions: files (and other non-directories), directories and links, slash-separated.
func localTree(root string) (files, dirs, links []string, err error) {
	err = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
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
			links = append(links, rel)
		case d.IsDir():
			dirs = append(dirs, rel)
		default:
			files = append(files, rel)
		}
		return nil
	})
	return files, dirs, links, err
}

// pullDelete removes the local entries below dest that the remote tree does not have.
func (t *transfer) pullDelete(ctx context.Context, out *TransferOutput, in TransferInput, dest string, source map[string]bool, remoteSkipped int) error {
	files, dirs, links, err := localTree(dest)
	var incomplete string
	switch {
	case errors.Is(err, fs.ErrNotExist) && len(files)+len(dirs)+len(links) == 0:
		return nil // dry_run of a destination that does not exist yet
	case err != nil:
		incomplete = "not deleting: the destination could not be listed completely: " + err.Error()
	case remoteSkipped > 0:
		incomplete = fmt.Sprintf("not deleting: the source listing is incomplete (%d unreadable entries)", remoteSkipped)
	}
	plan := deletePlan(source, files, dirs, links, in.Exclude)
	return deleteEntries(ctx, out, in.DryRun, deleteBlocked(out, incomplete), plan, func(p string) error {
		name := filepath.Join(dest, filepath.FromSlash(p))
		// The entry itself is removed (a link, not its target), so the check is on its directory.
		if err := t.local.CheckWrite(filepath.Dir(name)); err != nil {
			return err
		}
		return os.Remove(name)
	})
}

// pushDelete removes the remote entries below dest that the local tree does not have.
func (t *transfer) pushDelete(ctx context.Context, out *TransferOutput, in TransferInput, dest string, source map[string]bool, remoteFiles, remoteDirs, remoteLinks []string, remoteSkipped int) error {
	var incomplete string
	if remoteSkipped > 0 {
		incomplete = fmt.Sprintf("not deleting: the destination listing is incomplete (%d unreadable entries)", remoteSkipped)
	}
	plan := deletePlan(source, remoteFiles, remoteDirs, remoteLinks, in.Exclude)
	return deleteEntries(ctx, out, in.DryRun, deleteBlocked(out, incomplete), plan, func(p string) error {
		return callRemote(ctx, t.remote, "fs_remove", map[string]any{"path": strings.TrimRight(dest, `/\`) + "/" + p}, nil)
	})
}
