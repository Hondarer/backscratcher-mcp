package tools

import (
	"context"
	"errors"
	"fmt"
	"iter"
	"os"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// maxMergeFiles is the most files merge reads at once (each stays open while it is merged).
const maxMergeFiles = 64

// LogMatch is a line selected by log_read_file.
type LogMatch struct {
	Match
	Time string `json:"time,omitempty" jsonschema:"with merge, since or until: the time of the line (RFC 3339 with the zone); a line without a time of its own has the time of the line before it"`
}

// timedOptions are the settings of a read with merge, since or until.
type timedOptions struct {
	merge        bool
	since, until time.Time
	format       string // auto, a named format or a Go layout
	tail         int
	before       int
	after        int
	lineMax      int
	selects      func([]byte) bool
}

// timedLine is a line of a file with its time.
type timedLine struct {
	n       int
	text    string
	matched bool
	t       time.Time
}

// rawLine is a line as the scan hands it over.
type rawLine struct {
	n       int
	text    string
	matched bool
	line    []byte // only for detection; nil afterwards
}

// logSource is one file of a timed read: its lines come one at a time, with time and filtering, and
// some of the next lines can be looked at (for the trailing context of a match).
type logSource struct {
	idx  int
	path string
	opt  *timedOptions
	ref  time.Time // modification time: the year of a time without one

	next func() (rawLine, bool)
	stop func()

	queue   []timedLine // upcoming lines, after tail and the time filter (not grep)
	tailed  bool        // the tail ring was loaded
	done    bool        // no more lines
	started bool
	format  string // the format of this file, once found
	cur     time.Time
	pre     []rawLine // lines before the first time

	hist    []timedLine // the last consumed lines, for the leading context
	through int         // the last line number a match already shows

	charset string
	binary  bool
	err     error
	undated bool // no time was found in the first lines
	skipped bool // the file is left out of the result
	lines   int  // lines read
}

// open starts the scan of the file.
func (d *Deps) openLogSource(ctx context.Context, idx int, path string, ch textenc.Choice, opt *timedOptions) *logSource {
	s := &logSource{idx: idx, path: path, opt: opt}
	if fi, err := os.Stat(path); err == nil {
		s.ref = fi.ModTime()
	} else {
		s.ref = time.Now()
	}
	seq := func(yield func(rawLine) bool) {
		cs, binary, err := d.scanLogFile(ctx, path, ch, func(n int, line []byte) bool {
			return yield(rawLine{n: n, text: clipBytes(line, opt.lineMax), matched: opt.selects(line), line: line})
		})
		s.charset, s.binary, s.err = cs, binary, err
	}
	s.next, s.stop = iter.Pull(seq)
	return s
}

func (s *logSource) close() {
	if s.stop != nil {
		s.stop()
		s.stop = nil
	}
}

// pull reads the next line of the scan and gives it its time. ok is false at the end of the file.
func (s *logSource) pull() (timedLine, bool) {
	for {
		if len(s.pre) > 0 && s.format != "" {
			// Lines held back before the first time take that time.
			r := s.pre[0]
			s.pre = s.pre[1:]
			return timedLine{n: r.n, text: r.text, matched: r.matched, t: s.cur}, true
		}
		r, ok := s.next()
		if !ok {
			if s.format == "" && len(s.pre) > 0 {
				s.undated = true // the file ended before any time
			}
			return timedLine{}, false
		}
		s.lines++
		if s.format == "" {
			if f, t, found := detectLineTime(s.opt.format, r.line, s.ref); found {
				s.format, s.cur = f, t
				s.pre = append(s.pre, r)
				continue
			}
			s.pre = append(s.pre, r)
			if len(s.pre) >= timeDetectLines {
				s.undated = true
				return timedLine{}, false
			}
			continue
		}
		if t, found := parseLineTime(s.format, r.line, s.ref); found {
			s.cur = t
		}
		return timedLine{n: r.n, text: r.text, matched: r.matched, t: s.cur}, true
	}
}

// in reports whether the time of a line is inside since and until.
func (o *timedOptions) in(t time.Time) bool {
	return (o.since.IsZero() || !t.Before(o.since)) && (o.until.IsZero() || !t.After(o.until))
}

// fill reads lines until the queue has at least k lines or the file ends.
func (s *logSource) fill(k int) {
	if s.skipped {
		return
	}
	if s.opt.tail > 0 {
		s.loadTail()
		return
	}
	for len(s.queue) < k && !s.done {
		tl, ok := s.pull()
		if !ok {
			s.finish()
			return
		}
		if s.opt.in(tl.t) {
			s.queue = append(s.queue, tl)
		}
	}
}

// loadTail reads the whole file and keeps its last tail lines, then applies the time filter.
func (s *logSource) loadTail() {
	if s.tailed {
		return
	}
	s.tailed = true
	ring := make([]timedLine, 0, min(s.opt.tail, 1024))
	at := 0
	for {
		tl, ok := s.pull()
		if !ok {
			break
		}
		if len(ring) < s.opt.tail {
			ring = append(ring, tl)
		} else {
			ring[at] = tl
			at = (at + 1) % s.opt.tail
		}
	}
	s.finish()
	if s.skipped {
		return
	}
	for k := range ring {
		if tl := ring[(at+k)%len(ring)]; s.opt.in(tl.t) {
			s.queue = append(s.queue, tl)
		}
	}
}

// finish marks the end of the scan and decides whether the file is left out.
func (s *logSource) finish() {
	s.done = true
	s.close()
	switch {
	case s.binary, s.undated:
		s.skipped = true
	case s.err != nil && s.lines == 0:
		s.skipped = true
	case s.err != nil && s.opt.tail > 0:
		s.skipped = true // the last lines of a cut or damaged stream are not the last lines of the file
	}
	if s.skipped {
		s.queue = nil
	}
}

// head returns the first upcoming line.
func (s *logSource) head() (timedLine, bool) {
	s.fill(1)
	if len(s.queue) == 0 {
		return timedLine{}, false
	}
	return s.queue[0], true
}

// pop takes the first upcoming line, with the lines of this file around it when it is selected.
func (s *logSource) pop(pr func()) (LogMatch, bool) {
	s.fill(1)
	tl := s.queue[0]
	s.queue = s.queue[1:]
	pr()
	defer func() {
		if s.opt.before > 0 {
			s.hist = append(s.hist, tl)
			if len(s.hist) > s.opt.before {
				s.hist = s.hist[1:]
			}
		}
	}()
	if !tl.matched {
		return LogMatch{}, false
	}
	m := LogMatch{Match: Match{Path: s.path, Line: tl.n, Text: tl.text}, Time: tl.t.Format(time.RFC3339Nano)}
	for _, h := range s.hist {
		if h.n > s.through {
			m.Before = append(m.Before, h.text)
		}
	}
	if s.opt.after > 0 {
		s.fill(s.opt.after)
		for j := 0; j < s.opt.after && j < len(s.queue) && !s.queue[j].matched; j++ {
			m.After = append(m.After, s.queue[j].text)
		}
	}
	s.through = tl.n + len(m.After)
	return m, true
}

// logReadTimed reads files with merge, since or until: it returns the selected lines of all files
// in time order (merge) or file by file, each with its time.
func (d *Deps) logReadTimed(ctx context.Context, req *mcp.CallToolRequest, files []string, ch textenc.Choice, opt *timedOptions, pg *pager, out *LogReadFileOutput) error {
	pr := d.progress(ctx, req)
	srcs := make([]*logSource, len(files))
	defer func() {
		for _, s := range srcs {
			if s != nil {
				s.close()
			}
		}
	}()
	total := 0
	tick := func() {
		if total++; total%8192 == 0 {
			pr.report(float64(total), 0, "reading log files", false)
		}
	}
	reported := make([]bool, len(files))
	// settle reports the outcome of a file whose scan ended, once.
	var fatal error
	settle := func(s *logSource) {
		if !s.done || reported[s.idx] {
			return
		}
		reported[s.idx] = true
		switch {
		case s.undated:
			out.Skipped++
			out.Warnings = append(out.Warnings, fmt.Sprintf("%s: no time found in the first %d lines (time_format %s); left out", s.path, timeDetectLines, opt.format))
		case s.binary:
			out.Skipped++
			out.Warnings = append(out.Warnings, s.path+": binary file, not scanned")
		case s.err != nil && s.lines == 0 && len(files) == 1:
			fatal = s.err
		case s.err != nil && s.lines == 0:
			out.Skipped++
			out.Warnings = append(out.Warnings, fmt.Sprintf("%s: %v", s.path, s.err))
		default:
			if s.err != nil {
				msg := fmt.Sprintf("%s: %v", s.path, s.err)
				if errors.Is(s.err, errCapped) {
					msg = fmt.Sprintf("%s: decompressed size exceeds %d MiB; the rest of the file was not scanned", s.path, maxLogDecompressedBytes>>20)
				}
				out.Warnings = append(out.Warnings, msg)
				if s.skipped {
					out.Skipped++
					return
				}
			}
			out.FilesScanned++
		}
	}
	open := func(i int) *logSource {
		if srcs[i] == nil {
			pr.report(float64(total), 0, fmt.Sprintf("file %d of %d: %s", i+1, len(files), files[i]), true)
			srcs[i] = d.openLogSource(ctx, i, files[i], ch, opt)
		}
		return srcs[i]
	}
	if opt.merge {
		for i := range files {
			open(i)
		}
	}
	var emitted []int // the file of each match, to set the charset at the end
	for i := 0; ; {
		var pick *logSource
		if opt.merge {
			var best time.Time
			for _, s := range srcs {
				h, ok := s.head()
				settle(s)
				if fatal != nil {
					return fatal
				}
				if ok && (pick == nil || h.t.Before(best)) {
					pick, best = s, h.t
				}
			}
		} else {
			for ; i < len(files) && pick == nil; i++ {
				s := open(i)
				_, ok := s.head()
				settle(s)
				if fatal != nil {
					return fatal
				}
				if ok {
					pick = s
					break
				}
				s.close()
			}
		}
		if pick == nil {
			break
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		m, selected := pick.pop(tick)
		if !selected {
			settle(pick)
			continue
		}
		include, stop := pg.take(m)
		if stop {
			break
		}
		if include {
			out.Matches = append(out.Matches, m)
			emitted = append(emitted, pick.idx)
		}
	}
	for _, s := range srcs {
		if s != nil {
			settle(s)
		}
	}
	if fatal != nil {
		return fatal
	}
	if ctx.Err() != nil {
		return ctx.Err()
	}
	// The encoding of a file is known when its scan has ended.
	for k, idx := range emitted {
		if s := srcs[idx]; s != nil && s.done && s.charset != "" && s.charset != textenc.UTF8.Name {
			out.Matches[k].Charset = s.charset
		}
	}
	return nil
}
