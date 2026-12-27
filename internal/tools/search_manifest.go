package tools

import (
	"cmp"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// FsManifestInput is the input of fs_manifest.
type FsManifestInput struct {
	Path        string   `json:"path,omitempty" jsonschema:"root directory or single file (default: current directory)"`
	Include     string   `json:"include,omitempty" jsonschema:"file glob (same syntax as search_find pattern), e.g. *.c or src/**/*.h; omits directories, links and others"`
	ExcludeDirs []string `json:"exclude_dirs,omitempty" jsonschema:"directory names to skip in addition to the defaults (.git, .hg, .svn); does not match links; pass [] to skip nothing"`
	MaxFiles    int      `json:"max_files,omitempty" jsonschema:"max entries to return, files, dirs, links and others together (only files with include) (default 2000, max 20000; larger values are an error)"`
	Cursor      string   `json:"cursor,omitempty" jsonschema:"pass next_cursor from the same query, without offset"`
	Offset      int      `json:"offset,omitempty" jsonschema:"entries (files, dirs, links and others, only files with include) to skip; pass next_offset to continue a truncated manifest"`
}

func (d *Deps) fsManifest(ctx context.Context, req *mcp.CallToolRequest, in FsManifestInput) (*mcp.CallToolResult, wire.FsManifestOutput, error) {
	maxFiles, err := boundedArg("max_files", in.MaxFiles, 2000, maxManifestSize, "")
	if err != nil {
		return nil, wire.FsManifestOutput{}, err
	}
	if err := nonNegativeArg("offset", in.Offset); err != nil {
		return nil, wire.FsManifestOutput{}, err
	}
	include, err := compileGlob(in.Include)
	if err != nil {
		return nil, wire.FsManifestOutput{}, failure.Errorf(failure.Invalid, "include: %w", err)
	}
	root := cmp.Or(in.Path, ".")
	pg := newPager(in.Offset, maxFiles, d.Cfg.MaxOutputBytes)
	prog := d.progress(ctx, req)
	visited := 0
	out := wire.FsManifestOutput{
		Root:   absPath(root),
		Files:  []wire.ManifestEntry{},
		Dirs:   []string{},
		Links:  []wire.ManifestLink{},
		Others: []string{},
	}
	filter := in
	filter.Path, filter.Cursor, filter.Offset, filter.MaxFiles = absPath(root), "", 0, 0
	filter.ExcludeDirs = mergeExcludeDirs(in.ExcludeDirs)
	resume, err := openPage(in.Cursor, in.Offset, "fs_manifest", filter)
	if err != nil {
		return nil, wire.FsManifestOutput{}, err
	}
	skipped, err := walkFiles(ctx, root, in.ExcludeDirs, false, func(path, rel string, de fs.DirEntry) error {
		visited++
		if d.visitEntry != nil {
			d.visitEntry()
		}
		if path == root && de.IsDir() {
			return nil
		}
		key := pageKey{Path: rel, Kind: de.Type()}
		if skip, e := resume.skip(key, de.IsDir()); skip {
			return e
		}
		previous := pg.taken
		defer func() {
			if pg.taken > previous {
				resume.last, resume.lastPos = key, pg.pos
			}
		}()
		prog.report(float64(visited), 0, fmt.Sprintf("visited %d entries, %d listed", visited, pg.pos), false)
		// Files, directories, links and other entries share one pager in walk order. Only
		// regular files can be selected by include or listed as the root itself.
		switch {
		case de.Type().IsRegular():
			if !include.match(rel, de.Name()) {
				return nil
			}
		case in.Include != "" || path == root:
			return nil
		case de.IsDir():
			return appendManifestEntry(pg, &out.Dirs, rel)
		case de.Type()&fs.ModeSymlink != 0:
			return addManifestLink(pg, &out, path, rel)
		default: // FIFOs, sockets, devices and Windows junctions
			return appendManifestEntry(pg, &out.Others, rel)
		}
		if pg.skipping() { // skip without hashing
			pg.pass()
			return nil
		}
		size, sum, err := wire.HashFileContext(ctx, path)
		if cerr := ctx.Err(); cerr != nil {
			return cerr
		}
		if err != nil {
			out.Skipped++
			pg.pass()
			return nil
		}
		info, err := de.Info()
		if err != nil {
			out.Skipped++
			pg.pass()
			return nil
		}
		entry := wire.ManifestEntry{
			Path:    rel,
			Size:    size,
			Mode:    fmt.Sprintf("%04o", info.Mode().Perm()),
			SHA256:  sum,
			ModTime: info.ModTime().UTC().Format(time.RFC3339Nano),
		}
		return appendManifestEntry(pg, &out.Files, entry)
	})
	if err != nil {
		return nil, wire.FsManifestOutput{}, err
	}
	out.Skipped += skipped
	out.PageLimitReason = pg.reason
	out.Truncated = pg.truncated
	out.NextCursor, out.CursorWarning, out.NextOffset = resume.finish(pg)
	return nil, out, nil
}

func addManifestLink(pg *pager, out *wire.FsManifestOutput, path, rel string) error {
	if pg.skipping() {
		pg.pass()
		return nil
	}
	target, err := os.Readlink(path)
	if err != nil {
		out.Skipped++
		pg.pass()
		return nil
	}
	return appendManifestEntry(pg, &out.Links, wire.ManifestLink{Path: rel, Target: filepath.ToSlash(target)})
}

func appendManifestEntry[T any](pg *pager, entries *[]T, entry T) error {
	include, stop := pg.take(entry)
	if stop {
		return errStop
	}
	if include {
		*entries = append(*entries, entry)
	}
	return nil
}
