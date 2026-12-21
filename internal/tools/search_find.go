package tools

import (
	"cmp"
	"context"
	"fmt"
	"io/fs"
	"slices"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// SearchFindInput is the input of search_find.
type SearchFindInput struct {
	Pattern     string   `json:"pattern,omitempty" jsonschema:"glob: matches base name without '/' (*.log, *.{yml,yaml}) or relative path with '/' (**/test/*.py, src/*/main.go); default matches all"`
	Path        string   `json:"path,omitempty" jsonschema:"root directory (default: current directory)"`
	Type        string   `json:"type,omitempty" jsonschema:"file (non-directory entries, including symlinks), dir, or empty for both"`
	Exclude     []string `json:"exclude,omitempty" jsonschema:"globs to skip (same syntax as pattern). A matching file is skipped. A matching directory is skipped with everything under it. The search root is not excluded. An entry that also matches pattern is skipped"`
	ExcludeDirs []string `json:"exclude_dirs,omitempty" jsonschema:"directory names to skip in addition to the defaults (.git, .hg, .svn); pass [] to skip nothing"`
	Gitignore   *bool    `json:"gitignore,omitempty" jsonschema:"respect .gitignore and .git/info/exclude (default true)"`
	Details     bool     `json:"details,omitempty" jsonschema:"return entries with path, type, size, mode and mod_time (same form as fs_list, with path instead of name) and an empty paths array; default false omits entries"`
	Sort        string   `json:"sort,omitempty" jsonschema:"path (default: walk order) or mtime (newest first)"`
	MaxResults  int      `json:"max_results,omitempty" jsonschema:"max paths to return (default 1000, max 10000; larger values are an error)"`
	Offset      int      `json:"offset,omitempty" jsonschema:"paths to skip (after sorting); pass next_offset to continue a truncated search"`
}

// FindEntry is one search_find match when details is true.
// The fields match an fs_list entry, with path in place of name.
type FindEntry struct {
	Path    string `json:"path" jsonschema:"path in the same form as the paths field"`
	Type    string `json:"type" jsonschema:"file, dir, symlink or other"`
	Size    int64  `json:"size"`
	Mode    string `json:"mode"`
	ModTime string `json:"mod_time"`
}

// findEntry builds a details record from the same fields fs_list uses.
func findEntry(path string, info fs.FileInfo) FindEntry {
	e := newEntry(path, info)
	return FindEntry{Path: path, Type: e.Type, Size: e.Size, Mode: e.Mode, ModTime: e.ModTime}
}

// SearchFindOutput is the output of search_find.
type SearchFindOutput struct {
	Paths []string `json:"paths" jsonschema:"matching paths (the search root is not included); empty when details is true"`
	// omitzero keeps an empty entries array when details is true and nothing matched,
	// and omits the field when details is false (a nil slice). omitempty would drop both.
	Entries    []FindEntry `json:"entries,omitzero" jsonschema:"set when details is true: one record per match (path, type, size, mode, mod_time), in the same form as fs_list with path instead of name; omitted otherwise"`
	Skipped    int         `json:"skipped,omitempty" jsonschema:"unreadable entries skipped (with details, also matches whose information could not be read)"`
	Truncated  bool        `json:"truncated,omitempty" jsonschema:"stopped at max_results or the output limit (or at 100000 candidates when sorting by mtime); continue with offset=next_offset"`
	NextOffset int         `json:"next_offset,omitempty" jsonschema:"offset of the first result not returned (only when truncated)"`
}

// maxSortCandidates caps the candidates collected when sorting by modification time.
const maxSortCandidates = 100000

func (d *Deps) searchFind(ctx context.Context, req *mcp.CallToolRequest, in SearchFindInput) (*mcp.CallToolResult, SearchFindOutput, error) {
	maxResults, err := boundedArg("max_results", in.MaxResults, 1000, maxFindResults, "")
	if err != nil {
		return nil, SearchFindOutput{}, err
	}
	if err := nonNegativeArg("offset", in.Offset); err != nil {
		return nil, SearchFindOutput{}, err
	}
	pattern, err := compileGlob(in.Pattern)
	if err != nil {
		return nil, SearchFindOutput{}, fmt.Errorf("pattern: %w", err)
	}
	excludes, err := compileExcludes(in.Exclude)
	if err != nil {
		return nil, SearchFindOutput{}, fmt.Errorf("exclude: %w", err)
	}
	if in.Type != "" {
		if _, err := enumArg("type", in.Type, "", "file", "dir"); err != nil {
			return nil, SearchFindOutput{}, err
		}
	}
	order, err := enumArg("sort", in.Sort, "path", "path", "mtime")
	if err != nil {
		return nil, SearchFindOutput{}, err
	}
	byMtime := order == "mtime"
	pg := newPager(in.Offset, maxResults, d.Cfg.MaxOutputBytes)
	root := cmp.Or(in.Path, ".")
	prog := d.progress(ctx, req)
	visited := 0

	type found struct {
		path  string
		mtime time.Time
		entry FindEntry
	}
	var all []found
	out := SearchFindOutput{Paths: []string{}}
	if in.Details {
		out.Entries = []FindEntry{}
	}
	// take applies the count and output limits. With details, the limited item is the entry.
	take := func(item any, path string, entry FindEntry) error {
		include, stop := pg.take(item)
		if stop {
			return errStop
		}
		if include {
			if in.Details {
				out.Entries = append(out.Entries, entry)
			} else {
				out.Paths = append(out.Paths, path)
			}
		}
		return nil
	}
	skipped, err := walkFiles(ctx, root, in.ExcludeDirs, in.Gitignore == nil || *in.Gitignore, func(path, rel string, de fs.DirEntry) error {
		if path == root {
			return nil
		}
		visited++
		prog.report(float64(visited), 0, fmt.Sprintf("visited %d entries, %d matched", visited, pg.pos), false)
		if skip, err := skipExcluded(root, path, rel, de, excludes); skip {
			return err
		}
		if (in.Type == "file" && de.IsDir()) || (in.Type == "dir" && !de.IsDir()) {
			return nil
		}
		if !pattern.match(rel, de.Name()) {
			return nil
		}
		var info fs.FileInfo
		if byMtime || in.Details {
			var infoErr error
			info, infoErr = de.Info()
			if infoErr != nil && in.Details {
				out.Skipped++
				return nil
			}
		}
		if byMtime {
			if len(all) >= maxSortCandidates {
				out.Truncated = true // the candidates beyond the limit are not sorted in
				return errStop
			}
			f := found{path: path}
			if info != nil {
				f.mtime = info.ModTime()
			}
			if in.Details {
				f.entry = findEntry(path, info)
			}
			all = append(all, f)
			return nil
		}
		if in.Details {
			entry := findEntry(path, info)
			return take(entry, path, entry)
		}
		return take(path, path, FindEntry{})
	})
	if err != nil {
		return nil, SearchFindOutput{}, err
	}
	if byMtime {
		slices.SortStableFunc(all, func(a, b found) int { return b.mtime.Compare(a.mtime) })
		for _, f := range all {
			item := any(f.path)
			if in.Details {
				item = f.entry
			}
			if err := take(item, f.path, f.entry); err != nil {
				break
			}
		}
	}
	out.Skipped += skipped
	out.Truncated = out.Truncated || pg.truncated
	out.NextOffset = pg.next()
	return nil, out, nil
}
