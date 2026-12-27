package tools

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"regexp"
	"runtime"
	"slices"
	"sync"
	"sync/atomic"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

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
	Context      int      `json:"context,omitempty" jsonschema:"content mode: context lines before and after each match (grep -C; max 50, larger values are an error)"`
	Before       int      `json:"before,omitempty" jsonschema:"content mode: context lines before each match (overrides context when > 0, grep -B; max 50, larger values are an error)"`
	After        int      `json:"after,omitempty" jsonschema:"content mode: context lines after each match (overrides context when > 0, grep -A; max 50, larger values are an error)"`
	MaxMatches   int      `json:"max_matches,omitempty" jsonschema:"max matching lines (content) or files (files/count) to return (default 200, max 2000; larger values are an error)"`
	Offset       int      `json:"offset,omitempty" jsonschema:"results to skip (lines in content mode, files otherwise); pass next_offset to continue a truncated search"`
	MaxFileBytes int64    `json:"max_file_bytes,omitempty" jsonschema:"skip files larger than this in bytes (default 10 MiB; max 32 MiB = 33554432 in multiline mode, larger values are an error)"`
	Charset      string   `json:"charset,omitempty" jsonschema:"file encoding: auto (default: BOM, then per-line UTF-8 if valid, else host file code page), utf-8, system, or a charset name (shift_jis, euc-jp, utf-16le, ...)"`
	Gitignore    *bool    `json:"gitignore,omitempty" jsonschema:"respect .gitignore and .git/info/exclude (default true)"`
	MaxLineBytes int      `json:"max_line_bytes,omitempty" jsonschema:"longest line text to report in bytes; longer lines are cut (default 500; max half of the output limit and 1 MiB, larger values are an error)"`
	InvertMatch  bool     `json:"invert_match,omitempty" jsonschema:"report the lines that do not match pattern (grep -v); not with multiline"`
	Multiline    bool     `json:"multiline,omitempty" jsonschema:"match across lines (. matches \\n, ^/$ match line boundaries); reports line, end_line and matched text (skips files > 32 MiB)"`
	Cursor       string   `json:"cursor,omitempty" jsonschema:"continue a truncated search from next_cursor (same arguments otherwise, except that max_matches and group_by_file may differ; not with offset). Unlike offset, files before the cursor are not read again"`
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
	// LongLineFiles counts files with a line longer than maxGrepLineBytes. Only the line by line
	// search counts them: multiline mode matches the whole file.
	LongLineFiles   int    `json:"long_line_files,omitempty" jsonschema:"files with a line longer than 1 MiB; only the first 1 MiB of such lines was matched"`
	PageLimitReason string `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool   `json:"truncated,omitempty" jsonschema:"stopped at max_matches or the output limit; continue with cursor=next_cursor or offset=next_offset"`
	NextOffset      int    `json:"next_offset,omitempty" jsonschema:"offset of the first result not returned (only when truncated)"`
	NextCursor      string `json:"next_cursor,omitempty" jsonschema:"opaque cursor that continues the search after the last result returned (only when truncated); pass it as cursor"`
}

const maxMatchLineBytes = 500

// defaultGrepFileBytes is the default max_file_bytes of search_grep.
const defaultGrepFileBytes = 10 << 20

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
		return grepOptions{}, failure.Errorf(failure.Invalid, "invalid pattern (Go RE2 syntax; set literal for a plain string): %w", err)
	}
	ch, err := readCharset(in.Charset)
	if err != nil {
		return grepOptions{}, err
	}
	if in.InvertMatch && in.Multiline {
		return grepOptions{}, failure.Errorf(failure.Invalid, "invert_match cannot be combined with multiline")
	}
	for _, c := range []struct {
		name string
		v    int
	}{{"context", in.Context}, {"before", in.Before}, {"after", in.After}} {
		if err := checkArg(c.name, c.v, maxGrepContext, ""); err != nil {
			return grepOptions{}, err
		}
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
	}
	return opt, nil
}

// grepFileBytes checks max_file_bytes, the size above which a file is skipped (default 10 MiB). A
// multiline search reads the whole file, so it takes files up to maxMultilineBytes only.
func (d *Deps) grepFileBytes(in SearchGrepInput) (int64, error) {
	if in.Multiline {
		return boundedArg("max_file_bytes", in.MaxFileBytes, defaultGrepFileBytes, maxMultilineBytes, "multiline")
	}
	return boundedArg("max_file_bytes", in.MaxFileBytes, defaultGrepFileBytes, math.MaxInt64, "")
}

func (d *Deps) searchGrep(ctx context.Context, req *mcp.CallToolRequest, in SearchGrepInput) (*mcp.CallToolResult, SearchGrepOutput, error) {
	itemCap, err := boundedArg("max_matches", in.MaxMatches, 200, maxGrepMatches, "")
	if err != nil {
		return nil, SearchGrepOutput{}, err
	}
	if err := nonNegativeArg("offset", in.Offset); err != nil {
		return nil, SearchGrepOutput{}, err
	}
	maxFile, err := d.grepFileBytes(in)
	if err != nil {
		return nil, SearchGrepOutput{}, err
	}
	// A line is cut to max_line_bytes, which may take at most half of the output limit.
	lineBytes, err := d.lineBytesArg(in.MaxLineBytes, maxGrepLineBytes)
	if err != nil {
		return nil, SearchGrepOutput{}, err
	}
	opt, err := newGrepOptions(in)
	if err != nil {
		return nil, SearchGrepOutput{}, err
	}
	include, err := compileGlob(in.Include)
	if err != nil {
		return nil, SearchGrepOutput{}, failure.Errorf(failure.Invalid, "include: %w", err)
	}
	excludes, err := compileExcludes(in.Exclude)
	if err != nil {
		return nil, SearchGrepOutput{}, failure.Errorf(failure.Invalid, "exclude: %w", err)
	}
	mode := cmp.Or(in.OutputMode, "content")
	if in.GroupByFile && mode != "content" {
		return nil, SearchGrepOutput{}, failure.Errorf(failure.Invalid, "group_by_file applies to output_mode content only (output_mode is %q)", mode)
	}
	cur, err := parseGrepCursor(in)
	if err != nil {
		return nil, SearchGrepOutput{}, err
	}
	pg := newPager(in.Offset, itemCap, d.Cfg.MaxOutputBytes)
	opt.lineBytes = lineBytes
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
		res.status, _ = search(ctx, path, o, func(m Match) grepAction {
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
	if err == nil {
		err = ctx.Err() // a file the cancelled request was reading ended early: not a result
	}
	if err != nil {
		return nil, SearchGrepOutput{}, err
	}
	out.Skipped += skipped
	out.PageLimitReason = pg.reason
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
	return clipLine(line, cmp.Or(o.lineBytes, maxMatchLineBytes))
}

// grepFileStatus searches one file line by line, converting it to UTF-8.
// Files with NUL bytes are treated as binary and skipped, unless they look like UTF-16 (see fileEncoding).
// It tells whether the file was searched. A cancelled ctx ends the search of the file with ctx's error.
func grepFileStatus(ctx context.Context, path string, opt grepOptions, emit func(Match) grepAction) (grepStatus, error) {
	f, err := os.Open(path)
	if err != nil {
		return grepOpenFailed, nil
	}
	defer f.Close()

	br := bufio.NewReaderSize(ctxReader{ctx, f}, 64*1024)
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
		if buf, long, _ = nextLine(lines.Reader, buf, maxGrepLineBytes); buf == nil {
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
	if err := ctx.Err(); err != nil {
		return grepSearched, err // the loop above ended on the cancelled read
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
// read error. ended reports that a newline ended the line, rather than the end of the input or a
// read error.
func nextLine(r *bufio.Reader, buf []byte, max int) (line []byte, long, ended bool) {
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
			return nil, false, false
		}
		break
	}
	size := total
	if newline {
		size--
	}
	if size > max {
		return buf[:max], true, newline
	}
	buf = buf[:size]
	if newline && size > 0 && buf[size-1] == '\r' {
		buf = buf[:size-1]
	}
	return buf, false, newline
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

// grepFileMultilineStatus searches the whole file at once, so that matches can span lines.
// With automatic detection the file is UTF-8 if it is valid as a whole, otherwise the fallback encoding.
// It tells whether the file was searched. A cancelled ctx ends the search of the file with ctx's error.
func grepFileMultilineStatus(ctx context.Context, path string, opt grepOptions, emit func(Match) grepAction) (grepStatus, error) {
	f, err := os.Open(path)
	if err != nil {
		return grepOpenFailed, nil
	}
	defer f.Close()
	br := bufio.NewReaderSize(ctxReader{ctx, f}, 64*1024)
	ch, ok := fileEncoding(br, opt.ch)
	if !ok {
		return grepBinary, nil
	}
	raw, err := io.ReadAll(br)
	if cerr := ctx.Err(); cerr != nil {
		return grepSearched, cerr
	}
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
