package tools

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// Following a log (log_read_file with follow, cursor and wait_ms).
//
// The cursor is an opaque string that holds, for each followed file, its path, its identity (device
// and inode, or volume serial number and file ID on Windows) and the byte position after a complete
// line, with the number of that line. The first read of a follow, and a file added to a later call,
// take the end of the last complete line in the file. Each call with a cursor reads the lines that
// were appended after those positions:
//   - A different identity at the path means the file was rotated: the new file is read from its
//     start ("rotated"). The same identity with a size below the position means it was truncated
//     ("truncated"): it is read from its start too. The rest of the renamed old file (lines written
//     just before the rotation) is not read.
//   - A last line that does not end with a newline is held back until it is complete, so a line that
//     is being written is never returned in pieces. The first read of a follow holds it back too, so
//     that its cursor and its lines agree.
//   - Positions are byte offsets, so the text must be ASCII compatible (UTF-8 and the code pages;
//     not UTF-16), and compressed files cannot be followed.
//   - When max_matches or the output limit stops a read with a cursor, the new cursor points just
//     after the last line that was returned (with its trailing context), so nothing is skipped. When
//     it stops the first read of a follow, the cursor still points to the end of the files; the lines
//     not returned are read with offset=next_offset.

const (
	// followPoll is how often a wait looks at the files for an appended line.
	followPoll = 250 * time.Millisecond
	// maxFollowWaitMS is the largest wait_ms.
	maxFollowWaitMS = 60000
	// followHeadBytes is how much of a file's start decides its encoding.
	followHeadBytes = 8000
)

// followPos is the position of one followed file.
type followPos struct {
	Path string `json:"p"`
	ID   string `json:"i,omitempty"`
	Off  int64  `json:"o"`
	Line int    `json:"n"`
}

// followCursor is the content of a cursor.
type followCursor struct {
	V     int         `json:"v"`
	Files []followPos `json:"f"`
}

func encodeFollowCursor(files []followPos) string {
	b, _ := json.Marshal(followCursor{V: 1, Files: files})
	return base64.RawURLEncoding.EncodeToString(b)
}

func decodeFollowCursor(s string) ([]followPos, error) {
	b, err := base64.RawURLEncoding.DecodeString(s)
	var c followCursor
	if err == nil {
		err = json.Unmarshal(b, &c)
	}
	if err != nil || c.V != 1 || len(c.Files) > maxLogFiles {
		return nil, failure.Errorf(failure.Invalid, "invalid cursor: pass the cursor of a previous log_read_file result unchanged")
	}
	for _, p := range c.Files {
		if p.Path == "" || p.Off < 0 || p.Line < 0 {
			return nil, failure.Errorf(failure.Invalid, "invalid cursor: pass the cursor of a previous log_read_file result unchanged")
		}
	}
	return c.Files, nil
}

// LogFileEvent reports something that happened to a followed file.
type LogFileEvent struct {
	Path    string `json:"path"`
	Event   string `json:"event" jsonschema:"rotated (a different file is at the path), truncated (the file became shorter) or error (the file cannot be followed)"`
	Message string `json:"message,omitempty"`
}

// followUnsupported is the reason a file cannot be followed.
type followUnsupported string

func (e followUnsupported) Error() string { return string(e) }

// followSupported checks the start of a file against the limits of following.
func followSupported(head []byte, ch textenc.Choice) error {
	if comp := detectCompression(head); comp != "" {
		return followUnsupported(comp + " files cannot be followed")
	}
	enc := ch.Enc
	if det, _, ok := ch.Detect(head); ok {
		enc = det.Enc
	}
	if !enc.ASCIICompatible() {
		return followUnsupported("UTF-16 files cannot be followed")
	}
	return nil
}

// completeLength returns the size of the part of the first size bytes of f that ends with a newline.
func completeLength(f io.ReaderAt, size int64) (int64, error) {
	buf := make([]byte, 64<<10)
	for end := size; end > 0; {
		start := max(end-int64(len(buf)), 0)
		n, err := f.ReadAt(buf[:end-start], start)
		if err != nil && !(errors.Is(err, io.EOF) && int64(n) == end-start) {
			return 0, err
		}
		if i := bytes.LastIndexByte(buf[:n], '\n'); i >= 0 {
			return start + int64(i) + 1, nil
		}
		end = start
	}
	return 0, nil
}

// followID writes the identity of an open file as a string for the cursor. An unreadable identity is "".
func followID(f *os.File) string {
	id, err := idFromFile(f)
	if err != nil {
		return ""
	}
	return fmt.Sprintf("%x:%x:%x:%x:%x", id.dev, id.ino, id.vol, id.idxHi, id.idxLo)
}

// followLogFile is scanLogFile for the first read of a follow: it scans the complete lines of a
// plain file and returns the position after them.
func (d *Deps) followLogFile(ctx context.Context, path string, ch textenc.Choice, fn func(n int, line []byte) bool) (charset string, binary bool, pos followPos, err error) {
	f, info, err := openRegular(path, "log_read_file")
	if err != nil {
		return "", false, pos, err
	}
	defer f.Close()
	head := make([]byte, followHeadBytes)
	n, _ := f.ReadAt(head, 0)
	if err := followSupported(head[:n], ch); err != nil {
		return "", false, pos, err
	}
	end, err := completeLength(f, info.Size())
	if err != nil {
		return "", false, pos, err
	}
	pos = followPos{Path: path, ID: followID(f), Off: end}
	last, stopped := 0, false
	charset, binary, err = scanLines(ctx, ctxReader{ctx, io.NewSectionReader(f, 0, end)}, ch, func(n int, line []byte) bool {
		last = n
		if !fn(n, line) {
			stopped = true
			return false
		}
		return true
	})
	if err == nil && stopped {
		last, err = countNewlines(ctx, f, 0, end) // the scan ended early
	}
	pos.Line = last
	return charset, binary, pos, err
}

// followStart returns the position at the end of a file that is followed from now on.
func followStart(ctx context.Context, path string, ch textenc.Choice) (followPos, error) {
	f, info, err := openRegular(path, "log_read_file")
	if err != nil {
		return followPos{}, err
	}
	defer f.Close()
	head := make([]byte, followHeadBytes)
	n, _ := f.ReadAt(head, 0)
	if err := followSupported(head[:n], ch); err != nil {
		return followPos{}, err
	}
	end, err := completeLength(f, info.Size())
	if err != nil {
		return followPos{}, err
	}
	lines, err := countNewlines(ctx, f, 0, end)
	return followPos{Path: path, ID: followID(f), Off: end, Line: lines}, err
}

// followLine reads the next line (without its line ending, cut to limit bytes) from br. total is the
// number of bytes it took including the line ending, 0 at the end of the input; complete is false
// for a last line without a newline.
func followLine(br *bufio.Reader, buf []byte, limit int) (line []byte, total int, complete bool) {
	buf = buf[:0]
	for {
		chunk, err := br.ReadSlice('\n')
		total += len(chunk)
		if room := limit + 2 - len(buf); room > 0 {
			buf = append(buf, chunk[:min(room, len(chunk))]...)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		complete = err == nil
		break
	}
	size := total
	if complete {
		size--
	}
	if size > limit {
		return buf[:limit], total, complete
	}
	buf = buf[:size]
	if complete && size > 0 && buf[size-1] == '\r' {
		buf = buf[:size-1]
	}
	return buf, total, complete
}

// followLines carries the settings that a follow applies to appended lines.
type followLines struct {
	ch      textenc.Choice
	selects func([]byte) bool // reports whether a line is selected (grep, invert_match)
	lMax    int
}

// readAppended reads the complete lines that follow pos in the open file f (size bytes) and passes
// each to fn with its number, the position after it and the charset it was decoded from. It returns
// the position after the last line it read, and whether it read any.
func (fl followLines) readAppended(ctx context.Context, f io.ReaderAt, size int64, pos followPos, head []byte, fn func(n int, line []byte, end int64, charset string) bool) (followPos, bool) {
	ch, start := fl.ch, pos.Off
	if pos.Off == 0 {
		if det, n, ok := ch.Detect(head); ok {
			ch, start = det, int64(n)
		}
	}
	if start >= size {
		return pos, false
	}
	decode := func(line []byte) ([]byte, string) { return line, "" }
	switch {
	case ch.Auto:
		ln := ch.NewLines(bytes.NewReader(nil), 16)
		decode = ln.Decode
	case !ch.Enc.IsUTF8():
		decode = func(line []byte) ([]byte, string) { return []byte(ch.Enc.Decode(line)), ch.Enc.Name }
	}
	br := bufio.NewReaderSize(ctxReader{ctx, io.NewSectionReader(f, start, size-start)}, 64<<10)
	var buf []byte
	off, n := start, pos.Line
	for {
		line, total, complete := followLine(br, buf, maxGrepLineBytes)
		buf = line[:0]
		if total == 0 || !complete {
			break
		}
		off += int64(total)
		n++
		text, cs := decode(line)
		if !fn(n, text, off, cs) || (n%1024 == 0 && ctx.Err() != nil) {
			break
		}
	}
	if n == pos.Line {
		return pos, false
	}
	pos.Off, pos.Line = off, n
	return pos, true
}

// followPass is the result of one look at the followed files.
type followPass struct {
	out     LogReadFileOutput
	files   []followPos
	changed bool
}

// logReadFollow serves a log_read_file call that has a cursor: it returns the lines appended to the
// followed files since their positions, waiting up to wait for the first append.
func (d *Deps) logReadFollow(ctx context.Context, in LogReadFileInput, files []followPos, selects func([]byte) bool, ch textenc.Choice, wait time.Duration) (LogReadFileOutput, error) {
	fl := followLines{ch: ch, selects: selects, lMax: cmp.Or(in.MaxLineBytes, defaultLogLineBytes)}
	deadline := time.Now().Add(wait)
	lastSize := map[string]int64{}
	for {
		pass := d.followPass(ctx, in, fl, files, lastSize)
		if err := ctx.Err(); err != nil {
			return LogReadFileOutput{Matches: []LogMatch{}}, err
		}
		left := time.Until(deadline)
		if pass.changed || left <= 0 {
			pass.out.Cursor = encodeFollowCursor(pass.files)
			return pass.out, nil
		}
		select {
		case <-ctx.Done():
			return LogReadFileOutput{Matches: []LogMatch{}}, ctx.Err()
		case <-time.After(min(followPoll, left)):
		}
	}
}

// followPass looks once at every followed file and reads what was appended. lastSize holds the size
// each file had when it was last looked at without a change, so that a wait does not read an
// unfinished last line again until the file grows.
func (d *Deps) followPass(ctx context.Context, in LogReadFileInput, fl followLines, files []followPos, lastSize map[string]int64) followPass {
	res := followPass{out: LogReadFileOutput{Matches: []LogMatch{}}, files: slices.Clone(files)}
	out := &res.out
	before, after := 0, 0
	if in.Grep != "" {
		before, after = in.Before, in.After
	}
	pg := newPager(0, cmp.Or(in.MaxMatches, 200), d.Cfg.MaxOutputBytes)
	var keep []followPos
	for i, pos := range files {
		path := pos.Path
		f, info, err := openRegular(path, "log_read_file")
		if err != nil {
			out.Skipped++
			out.Warnings = append(out.Warnings, fmt.Sprintf("%s: %v", path, err))
			keep = append(keep, pos)
			continue
		}
		size, id := info.Size(), followID(f)
		cur := pos
		event := ""
		switch {
		case pos.ID != id:
			event = "rotated"
		case size < pos.Off:
			event = "truncated"
		}
		if event != "" {
			cur.ID, cur.Off, cur.Line = id, 0, 0
			out.Events = append(out.Events, LogFileEvent{Path: path, Event: event})
			res.changed = true
		} else if last, ok := lastSize[path]; (ok && last == size) || size == pos.Off {
			f.Close()
			lastSize[path] = size
			keep = append(keep, pos)
			out.FilesScanned++
			continue
		}
		lastSize[path] = size
		head := make([]byte, followHeadBytes)
		hn, _ := f.ReadAt(head, 0)
		if err := followSupported(head[:hn], fl.ch); err != nil {
			f.Close()
			out.Events = append(out.Events, LogFileEvent{Path: path, Event: "error", Message: err.Error()})
			out.Skipped++
			res.changed = true
			continue // dropped from the cursor
		}

		var (
			curLine         int
			prevEnd, curEnd int64
			resume          *followPos
		)
		cm := &contextMatches{before: before, after: after, emit: func(m Match) grepAction {
			include, stop := pg.take(m)
			if stop {
				return grepStop
			}
			if include {
				out.Matches = append(out.Matches, LogMatch{Match: m})
				last := m.Line + len(m.After)
				end := curEnd
				if last < curLine {
					end = prevEnd
				}
				resume = &followPos{Path: path, ID: cur.ID, Off: end, Line: last}
			}
			return grepContinue
		}}
		next, read := fl.readAppended(ctx, f, size, cur, head[:hn], func(n int, line []byte, end int64, cs string) bool {
			curLine, prevEnd, curEnd = n, curEnd, end
			text := clipBytes(line, fl.lMax)
			if fl.selects(line) {
				m := &Match{Path: path, Line: n, Text: text}
				if cs != "" && cs != textenc.UTF8.Name {
					m.Charset = cs
				}
				cm.add(n, text, m)
			} else {
				cm.add(n, text, nil)
			}
			return !cm.stopped
		})
		f.Close()
		cm.flush()
		out.FilesScanned++
		if read {
			res.changed = true
		}
		switch {
		case cm.stopped:
			if resume != nil {
				next = *resume
			} else {
				next = cur
			}
			keep = append(keep, next)
			out.PageLimitReason = pg.reason
			out.Truncated = pg.truncated
			// The files after this one are not read: they keep their positions.
			keep = append(keep, files[i+1:]...)
			res.files = keep
			return res
		default:
			if !read {
				next = cur
			}
			keep = append(keep, next)
		}
	}
	res.files = keep
	return res
}

// newFollowFiles returns the position of each file in paths that the cursor does not have, taken at
// its end. A file that cannot be followed is reported in events or warnings.
func newFollowFiles(ctx context.Context, known []followPos, paths []string, ch textenc.Choice, out *LogReadFileOutput) []followPos {
	var added []followPos
	for _, p := range paths {
		if slices.ContainsFunc(known, func(k followPos) bool { return filepath.Clean(k.Path) == filepath.Clean(p) }) {
			continue
		}
		pos, err := followStart(ctx, p, ch)
		var unsupported followUnsupported
		switch {
		case errors.As(err, &unsupported):
			out.Events = append(out.Events, LogFileEvent{Path: p, Event: "error", Message: err.Error()})
			out.Skipped++
		case err != nil:
			out.Warnings = append(out.Warnings, fmt.Sprintf("%s: %v", p, err))
			out.Skipped++
		default:
			added = append(added, pos)
		}
	}
	return added
}
