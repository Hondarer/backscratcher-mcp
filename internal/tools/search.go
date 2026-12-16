package tools

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/fswalk"
)

// registerSearch defines the search tools.
func registerSearch(r *Registry, d *Deps) {
	// Search
	add(r, groupSearch, &mcp.Tool{
		Name:  "search_grep",
		Title: "Search file contents",
		Description: "Search file contents recursively using a Go RE2 regex (or literal string). " +
			"output_mode: content (matching lines with optional context/before/after), files (paths only) or count. " +
			"Filters by include and exclude globs and gitignore, skips binary files, and skips directories named .git, .hg or .svn " +
			"(exclude_dirs adds names; pass [] to skip none). Auto-decodes non-UTF-8 text encodings. " +
			"A truncated result gives next_cursor (pass it as cursor to continue without reading the earlier files again) and next_offset. " +
			"group_by_file (content mode) returns matches grouped per file.",
		Annotations: readOnly(),
	}, d.searchGrep)
	add(r, groupSearch, &mcp.Tool{
		Name:  "search_find",
		Title: "Find files",
		Description: "Find files or directories recursively by glob (base name without '/', or relative path with '/'). " +
			"Filter by type (file, dir) and exclude globs, and sort by path or mtime (newest first). " +
			"details returns type, size, mode and mod_time. Skips directories named .git, .hg or .svn (exclude_dirs adds names; pass [] to skip none).",
		Annotations: readOnly(),
	}, d.searchFind)
}

// defaultExcludeDirs are the directories searches skip by default.
var defaultExcludeDirs = []string{".git", ".hg", ".svn"}

// errStop marks an early end of the walk.
var errStop = errors.New("stop walking")

// walkFiles walks everything under root, following root itself when it links to a directory
// (see fswalk.Walk). Unreadable entries are counted and skipped.
// With useGitignore, entries git ignores are skipped too (see gitignore).
// excludeDirs selects directory names that are not entered. nil uses the defaults
// (.git, .hg, .svn). A non-empty list adds those names to the defaults. An empty list
// skips nothing. The root itself is never excluded, even when its name is in the list;
// names below the root still follow the same rule.
// fn receives the path and the path relative to root ("/" separated).
func walkFiles(ctx context.Context, root string, excludeDirs []string, useGitignore bool, fn func(path, rel string, d fs.DirEntry) error) (skipped int, err error) {
	excludeDirs = mergeExcludeDirs(excludeDirs)
	var ign *gitignore
	if fi, err := os.Stat(root); useGitignore && err == nil && fi.IsDir() {
		ign = newGitignore(root)
	}
	err = fswalk.Walk(root, func(path string, d fs.DirEntry, err error) error {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if err != nil {
			if path == root {
				return err
			}
			skipped++
			return nil
		}
		if d.IsDir() && path != root && slices.Contains(excludeDirs, d.Name()) {
			return fs.SkipDir
		}
		if ign != nil && path != root {
			abs, _ := filepath.Abs(path)
			if ign.ignored(abs, d.IsDir()) {
				if d.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
		}
		rel := d.Name()
		if r, err := filepath.Rel(root, path); err == nil && r != "." {
			rel = filepath.ToSlash(r)
		}
		return fn(path, rel, d)
	})
	if errors.Is(err, errStop) {
		err = nil
	}
	return skipped, err
}

// mergeExcludeDirs applies the exclude_dirs rule. nil is the default list, a non-empty
// list is those defaults plus the given names, and an empty list skips nothing.
// The returned slice is never appended to by the caller of walkFiles.
func mergeExcludeDirs(names []string) []string {
	if names == nil {
		return defaultExcludeDirs
	}
	if len(names) == 0 {
		return []string{}
	}
	out := make([]string, len(defaultExcludeDirs), len(defaultExcludeDirs)+len(names))
	copy(out, defaultExcludeDirs)
	for _, name := range names {
		if !slices.Contains(out, name) {
			out = append(out, name)
		}
	}
	return out
}

// compileExcludes compiles exclude globs. An empty list excludes nothing.
func compileExcludes(patterns []string) ([]*glob, error) {
	if len(patterns) == 0 {
		return nil, nil
	}
	out := make([]*glob, 0, len(patterns))
	for _, p := range patterns {
		g, err := compileGlob(p)
		if err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, nil
}

// excludedBy reports whether rel and name match any exclude glob.
func excludedBy(globs []*glob, rel, name string) bool {
	for _, g := range globs {
		if g.match(rel, name) {
			return true
		}
	}
	return false
}

// skipExcluded reports whether exclude globs skip this entry.
// The search root is never skipped. A matching directory is skipped with its contents.
func skipExcluded(root, path, rel string, de fs.DirEntry, globs []*glob) (bool, error) {
	if len(globs) == 0 || path == root || !excludedBy(globs, rel, de.Name()) {
		return false, nil
	}
	if de.IsDir() {
		return true, fs.SkipDir
	}
	return true, nil
}
