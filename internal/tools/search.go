package tools

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/fswalk"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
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

// SearchGrepInput is the input of search_grep.
type SearchGrepInput struct {
	Pattern      string   `json:"pattern" jsonschema:"Go RE2 regular expression (no lookaround or backreferences), or plain string when literal is set"`
	Path         string   `json:"path,omitempty" jsonschema:"root directory or file path (default: current directory)"`
	Include      string   `json:"include,omitempty" jsonschema:"file glob: matches base name without '/' (*.go, *.{c,h}) or relative path with '/' (src/**/*.ts)"`
	Exclude      []string `json:"exclude,omitempty" jsonschema:"globs to skip (same syntax as include). A matching file is skipped. A matching directory is skipped with everything under it. The search root is not excluded. An entry that also matches include is skipped"`
	ExcludeDirs  []string `json:"exclude_dirs,omitempty" jsonschema:"directory names to skip in addition to the defaults (.git, .hg, .svn); pass [] to skip nothing"`
	IgnoreCase   bool     `json:"ignore_case,omitempty" jsonschema:"case-insensitive match"`
	Literal      bool     `json:"literal,omitempty" jsonschema:"match pattern as a literal string"`
	OutputMode   string   `json:"output_mode,omitempty" jsonschema:"content (default: matching lines), files (matching file paths) or count (match count per file)"`
	Context      int      `json:"context,omitempty" jsonschema:"content mode: context lines before and after each match (grep -C; at most 50)"`
	Before       int      `json:"before,omitempty" jsonschema:"content mode: context lines before each match (overrides context, grep -B; at most 50)"`
	After        int      `json:"after,omitempty" jsonschema:"content mode: context lines after each match (overrides context, grep -A; at most 50)"`
	MaxMatches   int      `json:"max_matches,omitempty" jsonschema:"max matching lines (content) or files (files/count) to return (default 200, at most 2000)"`
	Offset       int      `json:"offset,omitempty" jsonschema:"results to skip (lines in content mode, files otherwise); pass next_offset to continue a truncated search"`
	MaxFileBytes int64    `json:"max_file_bytes,omitempty" jsonschema:"skip files larger than this in bytes (default 10 MiB)"`
	Charset      string   `json:"charset,omitempty" jsonschema:"file encoding: auto (default: BOM, then per-line UTF-8 if valid, else host file code page), utf-8, system, or a charset name (shift_jis, euc-jp, utf-16le, ...)"`
	Gitignore    *bool    `json:"gitignore,omitempty" jsonschema:"respect .gitignore and .git/info/exclude (default true)"`
	MaxLineBytes int      `json:"max_line_bytes,omitempty" jsonschema:"longest line text to report in bytes; longer lines are cut (default 500, at most half of the output limit)"`
	InvertMatch  bool     `json:"invert_match,omitempty" jsonschema:"report the lines that do not match pattern (grep -v); not with multiline"`
	Multiline    bool     `json:"multiline,omitempty" jsonschema:"match across lines (. matches \\n, ^/$ match line boundaries); reports line, end_line and matched text (skips files > 32 MiB)"`
	Cursor       string   `json:"cursor,omitempty" jsonschema:"continue a truncated search from next_cursor (same arguments otherwise; not with offset). Unlike offset, files before the cursor are not read again"`
	GroupByFile  bool     `json:"group_by_file,omitempty" jsonschema:"content mode: return files [{path, charset, matches}] instead of a flat matches list"`
}

// Match is one matching line.
type Match struct {
	Path    string   `json:"path"`
	Line    int      `json:"line" jsonschema:"1-based line number"`
	EndLine int      `json:"end_line,omitempty" jsonschema:"multiline: 1-based end line number"`
	Text    string   `json:"text" jsonschema:"matching line without line ending (or matched text in multiline mode), truncated at max_line_bytes (default 500)"`
	Before  []string `json:"before,omitempty" jsonschema:"leading context lines"`
	After   []string `json:"after,omitempty" jsonschema:"trailing context lines"`
	Charset string   `json:"charset,omitempty" jsonschema:"source encoding when decoded to UTF-8"`
}

// FileMatches is one file of the files, count and group_by_file results.
type FileMatches struct {
	Path    string      `json:"path"`
	Count   int         `json:"count,omitempty" jsonschema:"count mode: matching lines"`
	Charset string      `json:"charset,omitempty" jsonschema:"group_by_file: source encoding when decoded to UTF-8"`
	Matches []FileMatch `json:"matches,omitempty" jsonschema:"group_by_file: matching lines of this file"`
}

// FileMatch is a Match inside a FileMatches group, without the path and charset it shares.
type FileMatch struct {
	Line    int      `json:"line" jsonschema:"1-based line number"`
	EndLine int      `json:"end_line,omitempty" jsonschema:"multiline: 1-based end line number"`
	Text    string   `json:"text" jsonschema:"matching line without line ending (or matched text in multiline mode), truncated at max_line_bytes (default 500)"`
	Before  []string `json:"before,omitempty" jsonschema:"leading context lines"`
	After   []string `json:"after,omitempty" jsonschema:"trailing context lines"`
}

// SearchGrepOutput is the output of search_grep.
type SearchGrepOutput struct {
	Matches      []Match       `json:"matches,omitempty" jsonschema:"content mode: matching lines"`
	Files        []FileMatches `json:"files,omitempty" jsonschema:"files and count modes: matching files; group_by_file: matching files with their matching lines"`
	FilesScanned int           `json:"files_scanned" jsonschema:"files opened and searched as text"`
	FilesMatched int           `json:"files_matched"`
	Skipped      int           `json:"skipped,omitempty" jsonschema:"unreadable entries and binary files skipped (not counted in files_scanned)"`
	SkippedLarge int           `json:"skipped_large,omitempty" jsonschema:"files skipped due to max_file_bytes (or 32 MiB in multiline mode)"`
	// LongLineFiles counts files with a line longer than maxGrepLineBytes.
	LongLineFiles int    `json:"long_line_files,omitempty" jsonschema:"files with a line longer than 1 MiB; only the first 1 MiB of such lines was matched"`
	Truncated     bool   `json:"truncated,omitempty" jsonschema:"stopped at max_matches or the output limit; continue with cursor=next_cursor or offset=next_offset"`
	NextOffset    int    `json:"next_offset,omitempty" jsonschema:"offset of the first result not returned (only when truncated)"`
	NextCursor    string `json:"next_cursor,omitempty" jsonschema:"opaque cursor that continues the search after the last result returned (only when truncated); pass it as cursor"`
}

const maxMatchLineBytes = 500

// maxMultilineBytes is the largest file searched with multiline, which reads the whole file.
// It is the same limit as for fs_edit.
const maxMultilineBytes = maxEditBytes

// grepAction tells how the search continues after a match is handled.
type grepAction int

const (
	grepContinue grepAction = iota // continue searching the same file
	grepNextFile                   // move on to the next file
	grepStop                       // end the search
)

// newGrepOptions compiles the pattern and resolves the charset, output mode and context lines.
func newGrepOptions(in SearchGrepInput) (grepOptions, error) {
	pat := in.Pattern
	if in.Literal {
		pat = regexp.QuoteMeta(pat)
	}
	if in.IgnoreCase {
		pat = "(?i)" + pat
	}
	if in.Multiline {
		pat = "(?sm)" + pat
	}
	re, err := regexp.Compile(pat)
	if err != nil {
		return grepOptions{}, fmt.Errorf("invalid pattern (Go RE2 syntax; set literal for a plain string): %w", err)
	}
	ch, err := readCharset(in.Charset)
	if err != nil {
		return grepOptions{}, err
	}
	if in.InvertMatch && in.Multiline {
		return grepOptions{}, errors.New("invert_match cannot be combined with multiline")
	}
	opt := grepOptions{re: re, ch: ch, multiline: in.Multiline, invert: in.InvertMatch}
	mode, err := enumArg("output_mode", in.OutputMode, "content", "content", "files", "count")
	if err != nil {
		return grepOptions{}, err
	}
	if mode == "content" {
		opt.before, opt.after = in.Context, in.Context
		if in.Before > 0 {
			opt.before = in.Before
		}
		if in.After > 0 {
			opt.after = in.After
		}
		opt.before, opt.after = min(opt.before, maxGrepContext), min(opt.after, maxGrepContext)
	}
	return opt, nil
}

func (d *Deps) searchGrep(ctx context.Context, req *mcp.CallToolRequest, in SearchGrepInput) (*mcp.CallToolResult, SearchGrepOutput, error) {
	opt, err := newGrepOptions(in)
	if err != nil {
		return nil, SearchGrepOutput{}, err
	}
	include, err := compileGlob(in.Include)
	if err != nil {
		return nil, SearchGrepOutput{}, fmt.Errorf("include: %w", err)
	}
	excludes, err := compileExcludes(in.Exclude)
	if err != nil {
		return nil, SearchGrepOutput{}, fmt.Errorf("exclude: %w", err)
	}
	mode := cmp.Or(in.OutputMode, "content")
	if in.GroupByFile && mode != "content" {
		return nil, SearchGrepOutput{}, fmt.Errorf("group_by_file applies to output_mode content only (output_mode is %q)", mode)
	}
	cur, err := parseGrepCursor(in)
	if err != nil {
		return nil, SearchGrepOutput{}, err
	}
	itemCap := countArg(in.MaxMatches, 200, maxGrepMatches)
	pg := newPager(in.Offset, itemCap, d.Cfg.MaxOutputBytes)
	maxFile := in.MaxFileBytes
	if maxFile <= 0 {
		maxFile = 10 << 20
	}
	if in.Multiline && maxFile > maxMultilineBytes {
		maxFile = maxMultilineBytes
	}
	// A line is cut to max_line_bytes, which may take at most half of the output limit.
	lineCap := maxGrepLineBytes
	if d.Cfg.MaxOutputBytes >= 0 {
		lineCap = min(lineCap, max(d.Cfg.MaxOutputBytes/2, 1))
	}
	opt.lineBytes = min(orDefaultInt(in.MaxLineBytes, maxMatchLineBytes), lineCap)
	// No file can supply more matches than the pager takes before it stops.
	perFile := max(in.Offset, 0) + itemCap + 1
	search := grepFileStatus
	if opt.multiline {
		search = grepFileMultilineStatus
	}

	prog := d.progress(ctx, req)
	out := SearchGrepOutput{}
	stopped := &atomic.Bool{}

	// Files are searched by a pool of workers and consumed in walk order, so the result does not
	// depend on which worker finishes first.
	searchOne := func(path string) grepFileResult {
		res := grepFileResult{}
		if stopped.Load() || ctx.Err() != nil {
			res.status = grepSearched // not consumed: the search has ended
			return res
		}
		o := opt
		o.longLine = func() { res.longLine = true }
		seen := 0 // matches of the cursor's line already returned, still to skip
		res.status, _ = search(path, o, func(m Match) grepAction {
			if cur != nil && mode == "content" && path == cur.Path && cur.skips(m.Line, &seen) {
				return grepContinue // returned by the call that made the cursor
			}
			res.count++
			switch mode {
			case "files":
				return grepNextFile
			case "count":
				return grepContinue
			}
			res.matches = append(res.matches, m)
			if len(res.matches) >= perFile {
				return grepStop
			}
			return grepContinue
		})
		return res
	}
	workers := max(min(runtime.GOMAXPROCS(0), 8), 1)
	jobs := make(chan *grepJob)
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				j.done <- searchOne(j.path)
			}
		}()
	}
	defer func() {
		stopped.Store(true)
		close(jobs)
		wg.Wait()
	}()

	consume := func(j *grepJob) error {
		res := <-j.done
		if res.status != grepSearched {
			out.Skipped++ // could not be opened, or is binary
			return nil
		}
		out.FilesScanned++
		if res.longLine {
			out.LongLineFiles++
		}
		stop := false
		for _, m := range res.matches {
			include, s := pg.take(m)
			if s {
				stop = true
				break
			}
			if include {
				out.Matches = append(out.Matches, m)
			}
		}
		if res.count > 0 {
			out.FilesMatched++
			if mode != "content" && !stop {
				fm := FileMatches{Path: j.path}
				if mode == "count" {
					fm.Count = res.count
				}
				include, s := pg.take(fm)
				if s {
					stop = true
				} else if include {
					out.Files = append(out.Files, fm)
				}
			}
		}
		prog.report(0, 0, fmt.Sprintf("searched %d files, %d with matches", out.FilesScanned, out.FilesMatched), false)
		if stop {
			stopped.Store(true)
			return errStop
		}
		return nil
	}

	var inflight []*grepJob
	maxInflight := workers * 4
	root := cmp.Or(in.Path, ".")
	skipped, err := walkFiles(ctx, root, in.ExcludeDirs, in.Gitignore == nil || *in.Gitignore, func(path, rel string, de fs.DirEntry) error {
		if skip, err := skipExcluded(root, path, rel, de, excludes); skip {
			return err
		}
		if !de.Type().IsRegular() || !include.match(rel, de.Name()) {
			return nil
		}
		if cur != nil && cur.before(path, mode) {
			return nil // lies before the cursor in walk order: not read
		}
		info, err := de.Info()
		if err != nil {
			out.Skipped++
			return nil
		}
		if info.Size() > maxFile {
			out.SkippedLarge++
			return nil
		}
		j := &grepJob{path: path, done: make(chan grepFileResult, 1)}
		select {
		case jobs <- j:
		case <-ctx.Done():
			return ctx.Err()
		}
		inflight = append(inflight, j)
		for len(inflight) > maxInflight {
			head := inflight[0]
			inflight = inflight[1:]
			if err := consume(head); err != nil {
				return err
			}
		}
		return nil
	})
	if err == nil && !stopped.Load() {
		for _, j := range inflight {
			if consume(j) != nil {
				break
			}
		}
	}
	if err != nil {
		return nil, SearchGrepOutput{}, err
	}
	out.Skipped += skipped
	out.Truncated, out.NextOffset = pg.truncated, pg.next()
	if out.Truncated {
		out.NextCursor = nextGrepCursor(in, mode, cur, out)
	}
	if in.GroupByFile {
		out.Files, out.Matches = groupMatches(out.Matches), nil
	}
	return nil, out, nil
}

// groupMatches gathers consecutive matches of one file into groups, in order.
func groupMatches(matches []Match) []FileMatches {
	var files []FileMatches
	for _, m := range matches {
		if n := len(files); n == 0 || files[n-1].Path != m.Path {
			files = append(files, FileMatches{Path: m.Path, Charset: m.Charset})
		}
		g := &files[len(files)-1]
		g.Matches = append(g.Matches, FileMatch{Line: m.Line, EndLine: m.EndLine, Text: m.Text, Before: m.Before, After: m.After})
	}
	return files
}

// grepCursor is the decoded form of the cursor argument and next_cursor. It names the last result
// returned: its file path and, in content mode, its line, with Dup counting the results already
// returned on that line (more than one only in multiline mode). Sum identifies the search
// conditions, so that a cursor cannot continue a different search.
//
// A search walks the tree in filepath.WalkDir order (names sorted within each directory), so the
// results that follow the cursor are those of the paths after Path in that order. A search with a
// cursor does not open the files before Path; it still lists the directories. Files added or removed
// since the cursor was made change nothing about where it continues: the position is a path in walk
// order, which need not exist any more (the search then starts at the next path). files and count
// modes continue with the first file after Path; content mode continues in Path after Line.
type grepCursor struct {
	Version int    `json:"v"`
	Path    string `json:"p"`
	Line    int    `json:"l,omitempty"`
	Dup     int    `json:"n,omitempty"`
	Sum     string `json:"k"`
}

const grepCursorVersion = 1

// grepSum summarizes the arguments that decide which results a search yields and in what order.
// offset, cursor and max_matches are left out: they only choose which part of the results is returned.
func grepSum(in SearchGrepInput) string {
	gitignore := in.Gitignore == nil || *in.Gitignore
	b, _ := json.Marshal([]any{in.Pattern, in.Path, in.Include, in.Exclude, in.ExcludeDirs == nil, in.ExcludeDirs,
		in.IgnoreCase, in.Literal, cmp.Or(in.OutputMode, "content"), in.Context, in.Before, in.After,
		in.MaxFileBytes, in.Charset, gitignore, in.MaxLineBytes, in.InvertMatch, in.Multiline})
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
}

// parseGrepCursor decodes the cursor argument (nil when absent) and checks it against the other arguments.
func parseGrepCursor(in SearchGrepInput) (*grepCursor, error) {
	if in.Cursor == "" {
		return nil, nil
	}
	if in.Offset != 0 {
		return nil, errors.New("cursor and offset cannot be used together (pass only one of them)")
	}
	raw, err := base64.RawURLEncoding.DecodeString(in.Cursor)
	var c grepCursor
	if err == nil {
		err = json.Unmarshal(raw, &c)
	}
	if err != nil || c.Version != grepCursorVersion || c.Path == "" || c.Line < 0 || c.Dup < 0 {
		return nil, errors.New("invalid cursor (pass next_cursor of a truncated search_grep result unchanged)")
	}
	if c.Sum != grepSum(in) {
		return nil, errors.New("cursor belongs to a search with different arguments (pattern, path, filters and output options must match the call that returned it)")
	}
	return &c, nil
}

// before reports whether path is passed over because it lies before the cursor in walk order.
// The cursor's own file is read in content mode (after its line) and passed over otherwise.
func (c *grepCursor) before(path, mode string) bool {
	if mode == "content" {
		return walkLess(path, c.Path)
	}
	return !walkLess(c.Path, path)
}

// skips reports whether a match at line in the cursor's file was returned already. seen counts the
// matches skipped on the cursor's line.
func (c *grepCursor) skips(line int, seen *int) bool {
	switch {
	case line < c.Line:
		return true
	case line == c.Line && *seen < c.Dup:
		*seen++
		return true
	}
	return false
}

// nextGrepCursor encodes the position after the last result in out (content matches are still
// ungrouped here), or returns "" when nothing was returned.
func nextGrepCursor(in SearchGrepInput, mode string, cur *grepCursor, out SearchGrepOutput) string {
	c := grepCursor{Version: grepCursorVersion, Sum: grepSum(in)}
	if mode == "content" {
		n := len(out.Matches)
		if n == 0 {
			return ""
		}
		last := out.Matches[n-1]
		c.Path, c.Line = last.Path, last.Line
		for i := n - 1; i >= 0 && out.Matches[i].Path == c.Path && out.Matches[i].Line == c.Line; i-- {
			c.Dup++
			if i == 0 && cur != nil && cur.Path == c.Path && cur.Line == c.Line {
				c.Dup += cur.Dup // every result of this call is on the line that the old cursor ended at
			}
		}
	} else {
		n := len(out.Files)
		if n == 0 {
			return ""
		}
		c.Path = out.Files[n-1].Path
	}
	raw, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(raw)
}

// walkLess reports whether path a comes before b in filepath.WalkDir order, which sorts the names
// within each directory: a path is compared by its elements, not as a string ("a/b" comes before
// "a.txt" although "a.txt" is the smaller string).
func walkLess(a, b string) bool {
	ae, be := strings.Split(filepath.ToSlash(a), "/"), strings.Split(filepath.ToSlash(b), "/")
	for i := 0; i < len(ae) && i < len(be); i++ {
		if ae[i] != be[i] {
			return ae[i] < be[i]
		}
	}
	return len(ae) < len(be)
}

// grepJob is one file handed to a search worker; its result arrives on done.
type grepJob struct {
	path string
	done chan grepFileResult
}

// grepFileResult is what a worker found in one file.
type grepFileResult struct {
	status   grepStatus
	count    int     // matching lines (the first only in files mode)
	matches  []Match // content mode: matches in order, up to what the pager can use
	longLine bool
}

// grepStatus tells how far the search of a file got.
type grepStatus int

const (
	grepOpenFailed grepStatus = iota // the file could not be opened
	grepBinary                       // the file holds binary data and was not searched
	grepSearched                     // the file was opened and searched as text
)

// grepOptions specifies the search of one file.
type grepOptions struct {
	re            *regexp.Regexp
	ch            textenc.Choice
	before, after int
	multiline     bool
	invert        bool   // report the lines that do not match (grep -v)
	lineBytes     int    // longest line text reported (0: maxMatchLineBytes)
	longLine      func() // called for a line longer than maxGrepLineBytes (nil: not reported)
}

// clip shortens a line to the reported length and makes it a UTF-8 string.
func (o grepOptions) clip(line []byte) string {
	return clipLine(line, orDefaultInt(o.lineBytes, maxMatchLineBytes))
}

// grepFile searches one file line by line, converting it to UTF-8.
// Files with NUL bytes are treated as binary and skipped, unless they look like UTF-16 (DetectUTF16).
func grepFile(path string, opt grepOptions, emit func(Match) grepAction) error {
	_, err := grepFileStatus(path, opt, emit)
	return err
}

// grepFileStatus is grepFile that also tells whether the file was searched.
func grepFileStatus(path string, opt grepOptions, emit func(Match) grepAction) (grepStatus, error) {
	f, err := os.Open(path)
	if err != nil {
		return grepOpenFailed, nil
	}
	defer f.Close()

	br := bufio.NewReaderSize(f, 64*1024)
	ch, ok := fileEncoding(br, opt.ch)
	if !ok {
		return grepBinary, nil
	}
	lines := ch.NewLines(br, 64*1024)
	withContext := opt.before > 0 || opt.after > 0
	cm := &contextMatches{before: opt.before, after: opt.after, emit: emit}

	var buf []byte
	for n := 1; !cm.stopped; n++ {
		var long bool
		if buf, long = nextLine(lines.Reader, buf, maxGrepLineBytes); buf == nil {
			break // The end of the file, or a read error, which ends this file with the results so far.
		}
		if long && opt.longLine != nil {
			opt.longLine()
		}
		line, cs := lines.Decode(buf)
		text := opt.clip(line)
		if opt.re.Match(line) == opt.invert {
			cm.add(n, text, nil)
			continue
		}
		m := Match{Path: path, Line: n, Text: text, Charset: cs}
		if withContext {
			cm.add(n, text, &m)
			continue
		}
		// Without context, follow the handler's instruction on how to continue.
		switch emit(m) {
		case grepNextFile:
			return grepSearched, nil
		case grepStop:
			return grepSearched, errStop
		}
	}
	cm.flush()
	if cm.stopped {
		return grepSearched, errStop
	}
	return grepSearched, nil
}

// maxGrepLineBytes is how much of a line search_grep matches; the rest of a longer line is
// read and discarded, and the search goes on with the next line.
const maxGrepLineBytes = 1 << 20

// nextLine reads the next line into buf (reused) and returns it without its line ending (\n or
// \r\n), cut to max bytes; long reports a cut. It returns nil at the end of the input or on a
// read error.
func nextLine(r *bufio.Reader, buf []byte, max int) (line []byte, long bool) {
	buf = buf[:0]
	total, newline := 0, false
	for {
		chunk, err := r.ReadSlice('\n')
		total += len(chunk)
		if room := max + 2 - len(buf); room > 0 { // room for \r\n beyond max
			buf = append(buf, chunk[:min(room, len(chunk))]...)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		newline = err == nil
		if total == 0 {
			return nil, false
		}
		break
	}
	size := total
	if newline {
		size--
	}
	if size > max {
		return buf[:max], true
	}
	buf = buf[:size]
	if newline && size > 0 && buf[size-1] == '\r' {
		buf = buf[:size-1]
	}
	return buf, false
}

// contextMatches collects matches with up to before leading and after trailing context lines. A
// line is context of at most one match: the lines that follow a match up to the next match are its
// trailing context, and the leading context of the next match starts after them.
type contextMatches struct {
	before, after int
	emit          func(Match) grepAction
	recent        []contextLine // preceding lines (leading context)
	pending       *Match        // match collecting trailing context
	through       int           // the last line number that an emitted match already shows
	stopped       bool          // emit asked to stop
}

// contextLine is a line kept as possible leading context.
type contextLine struct {
	n    int
	text string
}

// add feeds line n; m is the match it produced, or nil.
func (c *contextMatches) add(n int, text string, m *Match) {
	if c.pending != nil {
		if m != nil {
			c.flush() // this line is a match of its own, not trailing context of the previous one
		} else {
			c.pending.After = append(c.pending.After, text)
			if len(c.pending.After) >= c.after {
				c.flush()
			}
		}
	}
	if m != nil {
		for _, l := range c.recent {
			if l.n > c.through {
				m.Before = append(m.Before, l.text)
			}
		}
		c.pending = m
		if c.after == 0 {
			c.flush()
		}
	}
	if c.before > 0 {
		c.recent = append(c.recent, contextLine{n, text})
		if len(c.recent) > c.before {
			c.recent = c.recent[1:]
		}
	}
}

// flush emits the pending match.
func (c *contextMatches) flush() {
	if c.pending == nil {
		return
	}
	m := *c.pending
	c.pending = nil
	c.through = m.Line + len(m.After)
	if !c.stopped && c.emit(m) == grepStop {
		c.stopped = true
	}
}

// fileEncoding decides the encoding of a file from its start (BOM, UTF-16, binary) and skips the BOM.
// ok is false for a binary file: one with NUL bytes that does not look like UTF-16.
func fileEncoding(br *bufio.Reader, ch textenc.Choice) (textenc.Choice, bool) {
	head, _ := br.Peek(8000)
	if detected, n, ok := ch.Detect(head); ok {
		br.Discard(n)
		return detected, true
	}
	return ch, !(ch.Enc.ASCIICompatible() && bytes.IndexByte(head, 0) >= 0)
}

// grepFileMultiline searches the whole file at once, so that matches can span lines.
// With automatic detection the file is UTF-8 if it is valid as a whole, otherwise the fallback encoding.
func grepFileMultiline(path string, opt grepOptions, emit func(Match) grepAction) error {
	_, err := grepFileMultilineStatus(path, opt, emit)
	return err
}

// grepFileMultilineStatus is grepFileMultiline that also tells whether the file was searched.
func grepFileMultilineStatus(path string, opt grepOptions, emit func(Match) grepAction) (grepStatus, error) {
	f, err := os.Open(path)
	if err != nil {
		return grepOpenFailed, nil
	}
	defer f.Close()
	br := bufio.NewReaderSize(f, 64*1024)
	ch, ok := fileEncoding(br, opt.ch)
	if !ok {
		return grepBinary, nil
	}
	raw, err := io.ReadAll(br)
	if err != nil {
		return grepSearched, nil
	}
	text, cs := raw, ""
	if w := ch.DecodeWhole(raw); w.Converted() {
		text, cs = []byte(w.Text), w.Enc.Name
	}

	// starts[i] is the offset where line i+1 begins.
	starts := []int{0}
	for i, b := range text {
		if b == '\n' {
			starts = append(starts, i+1)
		}
	}
	lineOf := func(off int) int { // 1-based line containing off
		i, _ := slices.BinarySearch(starts, off+1)
		return i
	}
	lineText := func(n int) string { // line n (1-based) without its line ending
		end := len(text)
		if n < len(starts) {
			end = starts[n]
		}
		return opt.clip(bytes.TrimRight(text[starts[n-1]:end], "\r\n"))
	}
	var found [][]int
	for _, m := range opt.re.FindAllIndex(text, -1) {
		if m[0] != m[1] { // empty matches carry nothing to show
			found = append(found, m)
		}
	}
	through := 0 // the last line that an emitted match already shows
	for i, m := range found {
		first, last := lineOf(m[0]), lineOf(m[1]-1)
		match := Match{Path: path, Line: first, EndLine: last, Text: opt.clip(text[m[0]:m[1]]), Charset: cs}
		for n := max(1, first-opt.before, through+1); n < first; n++ {
			match.Before = append(match.Before, lineText(n))
		}
		// Trailing context stops before the next match, whose own text shows the line.
		afterEnd := min(len(starts), last+opt.after)
		if i+1 < len(found) {
			afterEnd = min(afterEnd, lineOf(found[i+1][0])-1)
		}
		for n := last + 1; n <= afterEnd; n++ {
			if n == len(starts) && starts[n-1] == len(text) {
				break // no line after a final newline
			}
			match.After = append(match.After, lineText(n))
		}
		through = max(through, last+len(match.After))
		switch emit(match) {
		case grepNextFile:
			return grepSearched, nil
		case grepStop:
			return grepSearched, errStop
		}
	}
	return grepSearched, nil
}

// clipLine shortens a line to max bytes and makes it a UTF-8 string.
func clipLine(line []byte, max int) string {
	if len(line) > max {
		line = line[:max]
		line = line[:len(line)-textenc.IncompleteTail(line)]
	}
	return string(bytes.ToValidUTF8(line, []byte("�")))
}

// SearchFindInput is the input of search_find.
type SearchFindInput struct {
	Pattern     string   `json:"pattern,omitempty" jsonschema:"glob: matches base name without '/' (*.log, *.{yml,yaml}) or relative path with '/' (**/test/*.py, src/*/main.go); default matches all"`
	Path        string   `json:"path,omitempty" jsonschema:"root directory (default: current directory)"`
	Type        string   `json:"type,omitempty" jsonschema:"file, dir or empty for both"`
	Exclude     []string `json:"exclude,omitempty" jsonschema:"globs to skip (same syntax as pattern). A matching file is skipped. A matching directory is skipped with everything under it. The search root is not excluded. An entry that also matches pattern is skipped"`
	ExcludeDirs []string `json:"exclude_dirs,omitempty" jsonschema:"directory names to skip in addition to the defaults (.git, .hg, .svn); pass [] to skip nothing"`
	Gitignore   *bool    `json:"gitignore,omitempty" jsonschema:"respect .gitignore and .git/info/exclude (default true)"`
	Details     bool     `json:"details,omitempty" jsonschema:"return entries with path, type, size, mode and mod_time (same form as fs_list, with path instead of name) and an empty paths array; default false omits entries"`
	Sort        string   `json:"sort,omitempty" jsonschema:"path (default: walk order) or mtime (newest first)"`
	MaxResults  int      `json:"max_results,omitempty" jsonschema:"max paths to return (default 1000, at most 10000)"`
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
	pg := newPager(in.Offset, countArg(in.MaxResults, 1000, maxFindResults), d.Cfg.MaxOutputBytes)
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

// FsManifestInput is the input of fs_manifest.
type FsManifestInput struct {
	Path        string   `json:"path,omitempty" jsonschema:"root directory or single file (default: current directory)"`
	Include     string   `json:"include,omitempty" jsonschema:"file glob (same syntax as search_find pattern), e.g. *.c or src/**/*.h; omits directories, links and others"`
	ExcludeDirs []string `json:"exclude_dirs,omitempty" jsonschema:"directory names to skip in addition to the defaults (.git, .hg, .svn); does not match links; pass [] to skip nothing"`
	MaxFiles    int      `json:"max_files,omitempty" jsonschema:"max entries to return, files, dirs, links and others together (only files with include) (default 2000, at most 20000)"`
	Offset      int      `json:"offset,omitempty" jsonschema:"entries (files, dirs, links and others, only files with include) to skip; pass next_offset to continue a truncated manifest"`
}

func (d *Deps) fsManifest(ctx context.Context, req *mcp.CallToolRequest, in FsManifestInput) (*mcp.CallToolResult, wire.FsManifestOutput, error) {
	include, err := compileGlob(in.Include)
	if err != nil {
		return nil, wire.FsManifestOutput{}, fmt.Errorf("include: %w", err)
	}
	root := cmp.Or(in.Path, ".")
	pg := newPager(in.Offset, countArg(in.MaxFiles, 2000, maxManifestSize), d.Cfg.MaxOutputBytes)
	prog := d.progress(ctx, req)
	visited := 0
	out := wire.FsManifestOutput{
		Root:   absPath(root),
		Files:  []wire.ManifestEntry{},
		Dirs:   []string{},
		Links:  []wire.ManifestLink{},
		Others: []string{},
	}
	skipped, err := walkFiles(ctx, root, in.ExcludeDirs, false, func(path, rel string, de fs.DirEntry) error {
		visited++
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
		size, sum, err := wire.HashFile(path)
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
	out.Truncated, out.NextOffset = pg.truncated, pg.next()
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
