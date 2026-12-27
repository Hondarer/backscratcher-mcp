package tools

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

const (
	// maxLogDecompressedBytes caps the decompressed size scanned per compressed file, so that a gzip bomb
	// cannot keep the server busy or fill memory (tail_lines keeps only the last lines, but the whole
	// stream must still be read).
	maxLogDecompressedBytes = 256 << 20
	// maxLogFiles is the most files one log_read_file call scans.
	maxLogFiles = 1000
	// maxTailLines is the most lines tail_lines keeps per file.
	maxTailLines = 10000
	// defaultLogLineBytes is the default max_line_bytes.
	defaultLogLineBytes = 500
)

// registerLogFile defines log_read_file.
func registerLogFile(r *Registry, d *Deps) {
	add(r, groupAdmin, &mcp.Tool{
		Name:  "log_read_file",
		Title: "Read log files",
		Description: "Read or search plain-text and compressed (gzip, bzip2, zstd, xz: .gz .bz2 .zst .xz, detected by content) log files: one path, a glob (* ? [...]) or a paths list. " +
			"tail_lines keeps the last lines of each file, grep (Go RE2, case-insensitive unless case_sensitive; invert_match = grep -v) selects lines with before/after context. " +
			"Without grep every line is returned. Files from a glob are read oldest first (by modification time). " +
			"Results are paged by max_matches/offset (next_offset). Auto-decodes non-UTF-8 text encodings. Compressed files are decompressed up to 256 MiB each. " +
			"follow returns a cursor (the end of each plain non-UTF-16 file; compressed and UTF-16 files cannot be followed); pass it back as cursor to read only the lines appended since (rotated or truncated files are reported in events and read from their start; an unfinished last line waits), and wait_ms (max 60000 and --timeout) to wait for an append. " +
			"merge returns the lines of all files in time order (at most 64 files), since and until keep the lines in a time range, and all three add time to each match; the time is read from the start of each line (time_format: auto, rfc3339, iso, syslog, apache or a Go layout), a line without one belongs to the line before it, and a file whose time cannot be found in its first 50 lines is left out with a warning. They cannot be combined with follow or cursor. " +
			"Use log_query for system logs (journal, Event Log).",
		Annotations: readOnly(),
	}, d.logReadFile)
}

// LogReadFileInput is the input of log_read_file.
type LogReadFileInput struct {
	Path          string   `json:"path,omitempty" jsonschema:"log file or glob (e.g. /var/log/app.log*); at least one of path and paths is required unless cursor is set"`
	Paths         []string `json:"paths,omitempty" jsonschema:"more files or globs, read after path in the given order"`
	TailLines     int      `json:"tail_lines,omitempty" jsonschema:"keep only the last N lines of each file (max 10000; larger values are an error); grep then selects within them"`
	Grep          string   `json:"grep,omitempty" jsonschema:"Go RE2 regular expression selecting lines (no lookaround or backreferences)"`
	InvertMatch   bool     `json:"invert_match,omitempty" jsonschema:"select lines that do not match grep (grep -v)"`
	CaseSensitive bool     `json:"case_sensitive,omitempty" jsonschema:"match grep case-sensitively (default false)"`
	Before        int      `json:"before,omitempty" jsonschema:"context lines before each match (max 50; larger values are an error)"`
	After         int      `json:"after,omitempty" jsonschema:"context lines after each match (max 50; larger values are an error)"`
	MaxMatches    int      `json:"max_matches,omitempty" jsonschema:"max lines to return (default 200, max 2000; larger values are an error)"`
	Offset        int      `json:"offset,omitempty" jsonschema:"lines to skip; pass next_offset to continue a truncated result"`
	Charset       string   `json:"charset,omitempty" jsonschema:"file encoding: auto (default: BOM, then per-line UTF-8 if valid, else host file code page), utf-8, system, or a charset name (shift_jis, euc-jp, utf-16le, ...)"`
	MaxLineBytes  int      `json:"max_line_bytes,omitempty" jsonschema:"clip each returned line to this many bytes (default 500; max half the server output limit, larger values are an error)"`
	Follow        bool     `json:"follow,omitempty" jsonschema:"also return a cursor: the end of each plain file, to read only later appended lines; the unfinished last line is not returned (compressed and UTF-16 files cannot be followed)"`
	Cursor        string   `json:"cursor,omitempty" jsonschema:"cursor of the previous result, passed unchanged: return only the lines appended since (path and paths may then be omitted; files not in the cursor are followed from their end; tail_lines and offset do not apply)"`
	Merge         bool     `json:"merge,omitempty" jsonschema:"return the lines of all files in time order (a line without a time belongs to the line before it); each match gets time; grep, before/after, max_matches and offset apply to the merged order, tail_lines to each file first; at most 64 files; not with follow or cursor"`
	Since         string   `json:"since,omitempty" jsonschema:"only lines at or after this time: relative (30m, 2h, 1d), 2026-10-30 09:00 or RFC 3339; the time is read from the start of each line (see time_format); not with follow or cursor"`
	Until         string   `json:"until,omitempty" jsonschema:"only lines at or before this time (same formats as since); not with follow or cursor"`
	TimeFormat    string   `json:"time_format,omitempty" jsonschema:"format of the time at the start of a line, for merge, since and until: auto (default: the first format that reads a line in the first 50 lines of each file), rfc3339, iso (2026-12-15 20:38:52 or 2026-12-15T20:38:52, fraction . or ,), syslog (Dec 15 20:38:52, year from the file modification time), apache (15/Dec/2026:20:38:52 +0900) or a Go time layout (2006-01-02 15:04:05); a time without a zone is in the target's time zone"`
	WaitMS        int      `json:"wait_ms,omitempty" jsonschema:"with cursor: wait up to this many milliseconds (max 60000 and the server command timeout --timeout, larger values are an error) for a line to be appended; default 0 = do not wait"`
}

// PathArgs passes the files to the policy check as read targets. A glob stands for its base
// directory here; the files it expands to are checked one by one before they are opened.
func (in LogReadFileInput) PathArgs() (read, write []string) {
	for _, p := range append([]string{in.Path}, in.Paths...) {
		if p == "" {
			continue
		}
		if hasGlobMeta(p) {
			p = globBase(p)
		}
		read = append(read, p)
	}
	return read, nil
}

// LogReadFileOutput is the output of log_read_file.
type LogReadFileOutput struct {
	Matches         []LogMatch     `json:"matches" jsonschema:"selected lines in file order (in time order with merge): path, 1-based line, text, before and after context, time (with merge, since or until)"`
	FilesScanned    int            `json:"files_scanned" jsonschema:"files read as text"`
	Skipped         int            `json:"skipped,omitempty" jsonschema:"files not scanned (binary, unreadable, corrupt, without a time that can be read, or that cannot be followed); see warnings and events"`
	Warnings        []string       `json:"warnings,omitempty"`
	PageLimitReason string         `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool           `json:"truncated,omitempty" jsonschema:"stopped at max_matches or the output limit; continue with offset=next_offset, or with the returned cursor when cursor was set"`
	NextOffset      int            `json:"next_offset,omitempty" jsonschema:"offset of the first line not returned (only when truncated)"`
	Cursor          string         `json:"cursor,omitempty" jsonschema:"with follow or cursor: pass it as cursor to read the lines appended after this result (after the last returned line when truncated with cursor)"`
	Events          []LogFileEvent `json:"events,omitempty" jsonschema:"with follow or cursor: rotated, truncated or error of a file"`
}

// AuditSummary reports the amount scanned and returned.
func (o LogReadFileOutput) AuditSummary() map[string]any {
	return map[string]any{"files_scanned": o.FilesScanned, "matches": len(o.Matches)}
}

// hasGlobMeta reports whether p uses glob syntax.
func hasGlobMeta(p string) bool { return strings.ContainsAny(p, "*?[") }

// globBase returns the directory a glob starts from: the part before the segment that has the
// first wildcard.
func globBase(p string) string {
	i := strings.IndexAny(p, "*?[")
	if i < 0 {
		return p
	}
	base := p[:i]
	if j := strings.LastIndexAny(base, `/\`); j >= 0 {
		base = base[:j+1]
	} else {
		base = ""
	}
	if base == "" {
		return "."
	}
	if clean := filepath.Clean(base); clean != "" {
		return clean
	}
	return base
}

// expandLogPaths resolves path and paths to the files to read, each checked against the read policy.
// The matches of one glob come oldest first by modification time (rotated logs then read in
// chronological order), ties by name; explicit paths keep their order. Duplicates are dropped.
func (d *Deps) expandLogPaths(in LogReadFileInput) ([]string, error) {
	var files []string
	seen := map[string]bool{}
	add := func(p string) {
		if k := filepath.Clean(p); !seen[k] {
			seen[k] = true
			files = append(files, p)
		}
	}
	for _, p := range append([]string{in.Path}, in.Paths...) {
		switch {
		case p == "":
		case !hasGlobMeta(p):
			add(p)
		default:
			matches, err := filepath.Glob(p)
			if err != nil {
				return nil, failure.Errorf(failure.Invalid, "invalid glob %q: %w", p, err)
			}
			type found struct {
				path string
				mod  time.Time
			}
			var list []found
			for _, m := range matches {
				if info, err := os.Stat(m); err == nil && info.Mode().IsRegular() {
					list = append(list, found{m, info.ModTime()})
				}
			}
			if len(list) == 0 {
				return nil, failure.Errorf(failure.Missing, "no regular file matches %q", p)
			}
			slices.SortFunc(list, func(a, b found) int {
				if c := a.mod.Compare(b.mod); c != 0 {
					return c
				}
				return strings.Compare(a.path, b.path)
			})
			for _, f := range list {
				add(f.path)
			}
		}
		if len(files) > maxLogFiles {
			return nil, failure.Errorf(failure.Invalid, "more than %d files; narrow the glob", maxLogFiles)
		}
	}
	if len(files) == 0 {
		return nil, failure.Errorf(failure.Invalid, "path or paths is required")
	}
	// The policy checks the base of a glob up front (PathArgs); each file it expanded to is checked
	// here, so that a link inside an allowed directory cannot lead out of it.
	for _, f := range files {
		if err := d.Policy.CheckRead(f); err != nil {
			return nil, err
		}
	}
	return files, nil
}

// tailLine is a line kept by tail_lines.
type tailLine struct {
	n       int
	text    string
	matched bool
}

// checkLogReadArgs checks the numeric arguments of log_read_file and puts the defaults of
// max_matches and max_line_bytes into in. wait_ms is at most 60000 and at most the server command
// timeout (--timeout).
func (d *Deps) checkLogReadArgs(in *LogReadFileInput) error {
	var err error
	if err = checkArg("tail_lines", in.TailLines, maxTailLines, ""); err != nil {
		return err
	}
	if err = checkArg("before", in.Before, maxGrepContext, ""); err != nil {
		return err
	}
	if err = checkArg("after", in.After, maxGrepContext, ""); err != nil {
		return err
	}
	if in.MaxMatches, err = boundedArg("max_matches", in.MaxMatches, 200, maxGrepMatches, ""); err != nil {
		return err
	}
	if err = nonNegativeArg("offset", in.Offset); err != nil {
		return err
	}
	if in.MaxLineBytes, err = d.lineBytesArg(in.MaxLineBytes, math.MaxInt); err != nil {
		return err
	}
	waitMax, setting := maxFollowWaitMS, ""
	if timeout := int(d.Cfg.DefaultTimeout.Milliseconds()); timeout < waitMax {
		waitMax, setting = timeout, "--timeout"
	}
	return checkArg("wait_ms", in.WaitMS, waitMax, setting)
}

func (d *Deps) logReadFile(ctx context.Context, req *mcp.CallToolRequest, in LogReadFileInput) (*mcp.CallToolResult, LogReadFileOutput, error) {
	out := LogReadFileOutput{Matches: []LogMatch{}}
	if in.Path == "" && len(in.Paths) == 0 && in.Cursor == "" {
		return nil, out, failure.Errorf(failure.Invalid, "path or paths is required")
	}
	if err := d.checkLogReadArgs(&in); err != nil {
		return nil, out, err
	}
	if in.Cursor == "" && in.WaitMS > 0 {
		return nil, out, failure.Errorf(failure.Invalid, "wait_ms requires cursor (call with follow first to get one)")
	}
	if in.Cursor != "" && in.Offset > 0 {
		return nil, out, failure.Errorf(failure.Invalid, "offset cannot be used with cursor (a truncated result continues from its cursor)")
	}
	re, err := compileGrep(in.Grep, in.CaseSensitive)
	if err != nil {
		return nil, out, err
	}
	if re == nil && in.InvertMatch {
		return nil, out, failure.Errorf(failure.Invalid, "invert_match requires grep")
	}
	ch, err := readCharset(in.Charset)
	if err != nil {
		return nil, out, err
	}
	selects := func(line []byte) bool { return re == nil || re.Match(line) != in.InvertMatch }
	timeFormat, err := checkTimeFormat(in.TimeFormat)
	if err != nil {
		return nil, out, err
	}
	timed := in.Merge || in.Since != "" || in.Until != ""
	var since, until time.Time
	if timed {
		if in.Follow || in.Cursor != "" {
			return nil, out, failure.Errorf(failure.Invalid, "merge, since and until cannot be used with follow or cursor")
		}
		if in.Since != "" {
			if since, err = parseSince(in.Since); err != nil {
				return nil, out, fmt.Errorf("since: %w", err)
			}
		}
		if in.Until != "" {
			if until, err = parseSince(in.Until); err != nil {
				return nil, out, fmt.Errorf("until: %w", err)
			}
		}
		if !since.IsZero() && !until.IsZero() && since.After(until) {
			return nil, out, failure.Errorf(failure.Invalid, "since is after until")
		}
	}
	if in.Cursor != "" {
		return d.logReadCursor(ctx, in, ch, selects)
	}
	files, err := d.expandLogPaths(in)
	if err != nil {
		return nil, out, err
	}

	tail, lineMax := in.TailLines, in.MaxLineBytes
	before, after := 0, 0
	if re != nil {
		before, after = in.Before, in.After
	}
	pg := newPager(in.Offset, in.MaxMatches, d.Cfg.MaxOutputBytes)
	if timed {
		if in.Merge && len(files) > maxMergeFiles {
			return nil, out, failure.Errorf(failure.Invalid, "merge reads at most %d files at once; %d files match, narrow the paths", maxMergeFiles, len(files))
		}
		opt := &timedOptions{merge: in.Merge, since: since, until: until, format: timeFormat, tail: tail, before: before, after: after, lineMax: lineMax, selects: selects}
		if err := d.logReadTimed(ctx, req, files, ch, opt, pg, &out); err != nil {
			return nil, out, err
		}
		out.PageLimitReason = pg.reason
		out.Truncated, out.NextOffset = pg.truncated, pg.next()
		return nil, out, nil
	}
	pr := d.progress(ctx, req)
	totalLines := 0

	var cursor []followPos // with follow: where each file was read up to
	processed := 0
	for i, path := range files {
		processed = i + 1
		pr.report(float64(totalLines), 0, fmt.Sprintf("file %d of %d: %s", i+1, len(files), path), true)
		start := len(out.Matches)
		cm := &contextMatches{before: before, after: after, emit: func(m Match) grepAction {
			include, stop := pg.take(m)
			if stop {
				return grepStop
			}
			if include {
				out.Matches = append(out.Matches, LogMatch{Match: m})
			}
			return grepContinue
		}}
		feed := func(n int, text string, matched bool) {
			if matched {
				cm.add(n, text, &Match{Path: path, Line: n, Text: text})
			} else {
				cm.add(n, text, nil)
			}
		}

		var ring []tailLine // the last lines, as a ring: next is the slot to overwrite once full
		next := 0
		fileLines := 0
		scan := func(n int, line []byte) bool {
			fileLines++
			if totalLines++; totalLines%8192 == 0 {
				pr.report(float64(totalLines), 0, fmt.Sprintf("file %d of %d: %s", i+1, len(files), path), false)
			}
			matched := selects(line)
			if tail == 0 {
				feed(n, clipBytes(line, lineMax), matched)
				return !cm.stopped
			}
			tl := tailLine{n: n, text: clipBytes(line, lineMax), matched: matched}
			if len(ring) < tail {
				ring = append(ring, tl)
			} else {
				ring[next] = tl
				next = (next + 1) % tail
			}
			return true
		}
		var cs string
		var binary bool
		var fpos followPos
		var err error
		if in.Follow {
			cs, binary, fpos, err = d.followLogFile(ctx, path, ch, scan)
		} else {
			cs, binary, err = d.scanLogFile(ctx, path, ch, scan)
		}
		var unsupported followUnsupported
		switch {
		case ctx.Err() != nil:
			return nil, out, ctx.Err()
		case errors.As(err, &unsupported):
			out.Skipped++
			out.Events = append(out.Events, LogFileEvent{Path: path, Event: "error", Message: err.Error()})
			continue
		case binary:
			out.Skipped++
			out.Warnings = append(out.Warnings, path+": binary file, not scanned")
			continue
		case err != nil && fileLines == 0 && len(files) == 1:
			return nil, out, err // the only file cannot be read: that is the answer
		case err != nil && fileLines == 0:
			out.Skipped++
			out.Warnings = append(out.Warnings, fmt.Sprintf("%s: %v", path, err))
			continue
		case err != nil:
			msg := fmt.Sprintf("%s: %v", path, err)
			if errors.Is(err, errCapped) {
				msg = fmt.Sprintf("%s: decompressed size exceeds %d MiB; the rest of the file was not scanned", path, maxLogDecompressedBytes>>20)
			}
			out.Warnings = append(out.Warnings, msg)
			if tail > 0 {
				// The last lines of a cut or damaged stream are not the last lines of the file.
				out.Skipped++
				continue
			}
		}
		out.FilesScanned++
		if in.Follow && err == nil {
			cursor = append(cursor, fpos)
		}
		for k := range ring {
			tl := ring[(next+k)%len(ring)]
			feed(tl.n, tl.text, tl.matched)
			if cm.stopped {
				break
			}
		}
		cm.flush()
		if cs != "" && cs != textenc.UTF8.Name {
			for k := start; k < len(out.Matches); k++ {
				out.Matches[k].Charset = cs
			}
		}
		if cm.stopped {
			break
		}
	}
	out.PageLimitReason = pg.reason
	out.Truncated, out.NextOffset = pg.truncated, pg.next()
	if in.Follow {
		// A stopped scan did not reach the later files: follow them from their end.
		cursor = append(cursor, newFollowFiles(ctx, cursor, files[processed:], ch, &out)...)
		out.Cursor = encodeFollowCursor(cursor)
	}
	return nil, out, nil
}

// logReadCursor continues a follow: it returns the lines appended since the positions in in.Cursor.
// Files in path and paths that the cursor does not have are followed from their end.
func (d *Deps) logReadCursor(ctx context.Context, in LogReadFileInput, ch textenc.Choice, selects func([]byte) bool) (*mcp.CallToolResult, LogReadFileOutput, error) {
	out := LogReadFileOutput{Matches: []LogMatch{}}
	files, err := decodeFollowCursor(in.Cursor)
	if err != nil {
		return nil, out, err
	}
	// A cursor is not trusted: the policy checks the paths in it as it does those in path and paths.
	for _, f := range files {
		if err := d.Policy.CheckRead(f.Path); err != nil {
			return nil, out, err
		}
	}
	if in.Path != "" || len(in.Paths) > 0 {
		paths, err := d.expandLogPaths(in)
		if err != nil {
			return nil, out, err
		}
		files = append(files, newFollowFiles(ctx, files, paths, ch, &out)...)
	}
	res, err := d.logReadFollow(ctx, in, files, selects, ch, time.Duration(in.WaitMS)*time.Millisecond)
	if err != nil {
		return nil, res, err
	}
	res.Events = append(out.Events, res.Events...)
	res.Warnings = append(out.Warnings, res.Warnings...)
	res.Skipped += out.Skipped
	return nil, res, nil
}

// scanLogFile opens a file and scans its lines, decompressing it when it is gzip, bzip2, zstd or xz
// (by its first bytes, not its name).
func (d *Deps) scanLogFile(ctx context.Context, path string, ch textenc.Choice, fn func(n int, line []byte) bool) (charset string, binary bool, err error) {
	f, _, err := openRegular(path, "log_read_file")
	if err != nil {
		return "", false, err
	}
	defer f.Close()
	br := bufio.NewReaderSize(f, 64*1024)
	var src io.Reader = br
	if head, _ := br.Peek(compMagicLen); detectCompression(head) != "" {
		zr, err := newDecompressor(br, detectCompression(head))
		if err != nil {
			return "", false, err
		}
		defer zr.Close()
		src = newCapReader(zr, maxLogDecompressedBytes)
	}
	return scanLines(ctx, ctxReader{ctx, src}, ch, fn)
}
