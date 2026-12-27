package tools

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"math"
	"os"
	"strings"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/limit"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

const (
	// defaultReadLines is the default max_lines of fs_read and archive_read.
	defaultReadLines = 2000
	// maxReadLines is the largest max_lines of fs_read and archive_read, and the largest tail_lines
	// of fs_read.
	maxReadLines = 100000
)

// FsReadInput is the input of fs_read.
type FsReadInput struct {
	Path            string `json:"path"`
	ContentEncoding string `json:"content_encoding,omitempty" jsonschema:"how content is returned: text (default, decoded by charset) or base64 (the bytes as they are)"`
	Charset         string `json:"charset,omitempty" jsonschema:"text mode: auto (default: BOM, then UTF-8 if valid, else host file code page), utf-8, system, or a charset name (shift_jis, euc-jp, utf-16le, ...)"`
	LineStart       int    `json:"line_start,omitempty" jsonschema:"text mode: 1-based first line to read (ignores a non-negative offset and max_bytes; a negative offset is an error)"`
	MaxLines        int    `json:"max_lines,omitempty" jsonschema:"line mode: max lines to read (default 2000)"`
	LineNumbers     bool   `json:"line_numbers,omitempty" jsonschema:"line mode: prefix lines with a 6-wide right-aligned line number and tab (requires line_start or tail_lines; strip prefixes before passing to fs_edit)"`
	TailLines       int    `json:"tail_lines,omitempty" jsonschema:"text mode: return the last N lines of the file (positive; cannot be combined with line_start or offset). The file is scanned backward from its end, so a large log is cheap; with line_numbers the lines before the tail are counted once. When the lines do not fit the output limit the oldest are dropped and truncated is set"`
	Offset          int64  `json:"offset,omitempty" jsonschema:"byte offset to start reading (0 for the start, next_offset from a prior call, or negative for the last -offset bytes)"`
	MaxBytes        int    `json:"max_bytes,omitempty" jsonschema:"byte mode: max bytes to read (capped by server output limit)"`
}

// FsReadOutput is the output of fs_read.
type FsReadOutput struct {
	Path            string `json:"path"`
	Size            int64  `json:"size" jsonschema:"file size the file system reports (0 for files that report none, such as those in /proc, which are still read to their end)"`
	ContentEncoding string `json:"content_encoding" jsonschema:"text or base64"`
	Charset         string `json:"charset,omitempty" jsonschema:"text mode: detected or selected charset (pass to fs_write to preserve it)"`
	BOM             bool   `json:"bom,omitempty" jsonschema:"text mode: file has a byte order mark (stripped from content)"`
	Newline         string `json:"newline,omitempty" jsonschema:"text mode: line endings in content (lf, crlf, cr or mixed)"`
	Content         string `json:"content"`
	EOF             bool   `json:"eof"`
	NextOffset      int64  `json:"next_offset,omitempty" jsonschema:"byte mode: next byte offset from the start of the file (0 or greater)"`
	NextLine        int    `json:"next_line,omitempty" jsonschema:"line mode: next 1-based line to request (at least line_start)"`
	Truncated       bool   `json:"truncated,omitempty" jsonschema:"stopped at output limit before completing the requested range"`
	SHA256          string `json:"sha256,omitempty" jsonschema:"SHA-256 of the raw file bytes before charset conversion and BOM removal, lowercase hex; set only when this call read the whole file from the start (eof, not truncated, and not tail_lines). A negative offset counts as the start only when it resolves to byte 0"`

	// bom holds the byte order mark at the start of the file (text mode), which is not part of the
	// bytes the readers below consume but is part of its SHA-256.
	bom []byte
	// sum is the SHA-256 of the file when the reader that served this call saw all of it, from byte 0,
	// in that one pass (see wholeFileRead for when it is reported).
	sum string
}

// fsRead is the fs_read handler. It opens the path (see openRegular) and reads the open file with
// readOpenFile, which file resources share. The policy check, redaction and audit log are those of
// the handler registration.
func (d *Deps) fsRead(ctx context.Context, _ *mcp.CallToolRequest, in FsReadInput) (*mcp.CallToolResult, FsReadOutput, error) {
	if err := ctx.Err(); err != nil {
		return nil, FsReadOutput{}, err
	}
	f, info, err := openRegular(in.Path, "fs_read")
	if err != nil {
		return nil, FsReadOutput{}, err
	}
	defer f.Close()
	out, err := d.readOpenFile(ctx, f, info, in)
	if err != nil {
		return nil, FsReadOutput{}, err
	}
	return nil, out, nil
}

// readOpenFile reads the open regular file f (info is its f.Stat()) as in asks. The caller owns f
// and has checked the policy and the file type.
func (d *Deps) readOpenFile(ctx context.Context, f *os.File, info fs.FileInfo, in FsReadInput) (FsReadOutput, error) {
	if err := ctx.Err(); err != nil {
		return FsReadOutput{}, err
	}
	enc, err := dataEncodingArg("content", in.ContentEncoding, "text", "charset", "text", "base64")
	if err != nil {
		return FsReadOutput{}, err
	}
	if err := d.checkReadArgs(in, enc); err != nil {
		return FsReadOutput{}, err
	}
	// Resolve a negative offset before reading so ReadAt, next_offset, and sha256
	// all see a position from the start of the file.
	if err := resolveReadOffset(f, info.Size(), &in); err != nil {
		return FsReadOutput{}, err
	}
	out := FsReadOutput{Path: absPath(in.Path), Size: info.Size(), ContentEncoding: enc}

	switch out.ContentEncoding {
	case "text":
		err = d.readText(ctx, f, in, &out)
	case "base64":
		if in.Charset != "" {
			return FsReadOutput{}, failure.Errorf(failure.Invalid, "charset applies to content_encoding text only")
		}
		// The budget and the redaction screening apply however the call arrived (directly, through
		// a bridge or through a session): file transfers use their own channel stream instead.
		err = d.readBase64(f, in, d.base64Budget(), &out, true)
	}
	if err != nil {
		return FsReadOutput{}, err
	}
	// The hash comes from the bytes this call returned, not from a second read of the file, which
	// could see different bytes if the file changed in between.
	if wholeFileRead(in, out) {
		out.SHA256 = out.sum
	}
	return out, nil
}

// resolveReadOffset turns a negative offset into a position from the start of the file,
// the same meaning as job_read. An absolute value past the end starts at byte 0.
// in.Offset is updated so a later whole-file check can see that position.
func resolveReadOffset(f *os.File, size int64, in *FsReadInput) error {
	if in.Offset >= 0 {
		return nil
	}
	if in.LineStart > 0 {
		return failure.Errorf(failure.Invalid, "offset: a negative offset cannot be combined with line_start")
	}
	if size == 0 {
		// An empty file reports size 0 and has nothing to read. A file such as
		// /proc/self/status also reports 0 but returns bytes, so the tail position
		// cannot be computed.
		var b [1]byte
		n, err := f.ReadAt(b[:], 0)
		if n > 0 {
			return failure.Errorf(failure.Invalid, "offset: a negative offset needs a file that reports its size")
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		in.Offset = 0
		return nil
	}
	start := size + in.Offset
	if start < 0 {
		start = 0
	}
	in.Offset = start
	return nil
}

// wholeFileRead reports whether this call read the file from its first byte through eof
// without stopping at the output limit. A line range counts only when it starts at line 1.
// A negative offset has already been resolved, so it counts only when that position is 0.
// It does not look at TailLines: readTail leaves out.sum empty, so tail_lines never reports sha256.
func wholeFileRead(in FsReadInput, out FsReadOutput) bool {
	if !out.EOF || out.Truncated {
		return false
	}
	if in.LineStart > 0 {
		return in.LineStart == 1
	}
	return in.Offset == 0
}

// readText reads a file, converting it to UTF-8.
func (d *Deps) readText(ctx context.Context, f *os.File, in FsReadInput, out *FsReadOutput) error {
	ch, err := readCharset(in.Charset)
	if err != nil {
		return err
	}
	// Check the start of the file for a BOM, or for UTF-16 without one, regardless of the range read.
	head := make([]byte, 4096)
	k, _ := f.ReadAt(head, 0)
	ch, skip, _ := ch.Detect(head[:k])
	out.BOM = skip > 0
	out.bom = head[:skip]
	if in.LineNumbers && in.LineStart <= 0 && in.TailLines <= 0 {
		return failure.Errorf(failure.Invalid, "line_numbers requires line_start or tail_lines (use line_start: 1 to read from the beginning)")
	}
	if in.TailLines > 0 {
		err = d.readTail(ctx, f, int64(skip), ch, in, out)
	} else if in.LineStart > 0 {
		err = d.readLines(ctx, f, int64(skip), ch, in, out)
	} else {
		err = d.readTextBytes(f, int64(skip), ch, in, out)
	}
	if err == nil {
		out.Newline = textenc.Newline(out.Content)
	}
	return err
}

func (d *Deps) readLines(ctx context.Context, f *os.File, skip int64, ch textenc.Choice, in FsReadInput, out *FsReadOutput) error {
	// Read up to the end of the file, not to the size Stat reported: files in /proc report 0.
	var src io.Reader = ctxReader{ctx, io.NewSectionReader(f, skip, math.MaxInt64-skip)}
	// A range from line 1 may turn out to be the whole file: hash the bytes as they are read.
	var h hash.Hash
	if in.LineStart == 1 {
		h = sha256.New()
		h.Write(out.bom)
		src = io.TeeReader(src, h)
	}
	lines := ch.NewLines(src, 4096)

	// Lines are counted as they are returned, not compared with line_start+count, which can overflow.
	count := cmp.Or(in.MaxLines, defaultReadLines)
	var sb strings.Builder
	line, taken := 1, 0 // line is the number of the line being read
	for taken < count {
		// Keep at most the output limit of a line, so a line without newlines (a disk image, a
		// one-line JSON) does not fill the memory; lines before the range keep nothing.
		inRange := line >= in.LineStart
		keep := 0
		if inRange {
			keep = d.Cfg.MaxOutputBytes
		}
		b, lost, err := readLine(lines.Reader, keep)
		if len(b) == 0 && !lost && errors.Is(err, io.EOF) {
			out.EOF = true // A trailing newline does not start another line.
			break
		}
		if inRange {
			text, _ := lines.Decode(b)
			s := string(text)
			if in.LineNumbers {
				s = fmt.Sprintf("%6d\t%s", line, s)
			}
			if lost || sb.Len()+len(s) > d.Cfg.MaxOutputBytes {
				out.Truncated = true
				if sb.Len() == 0 {
					// When a single line exceeds the limit, return it truncated and move on to the next line.
					s, _ = limit.Text(s, d.Cfg.MaxOutputBytes)
					sb.WriteString(s)
					line++
				}
				break
			}
			sb.WriteString(s)
			taken++
		}
		if errors.Is(err, io.EOF) {
			out.EOF = true
			break
		}
		if err != nil {
			return err
		}
		line++
	}
	out.Content = strings.ToValidUTF8(sb.String(), "�")
	if !out.EOF {
		out.NextLine = line // the next line to request, never before line_start
	} else if h != nil && !out.Truncated {
		out.sum = hex.EncodeToString(h.Sum(nil)) // the end was reached, so every byte went through h
	}
	out.Charset = lines.Charset()
	return nil
}

// checkReadArgs checks the ranges of the numeric arguments of fs_read and tail_lines against the
// other arguments. max_bytes is at most the output limit (3/4 of it for base64). offset is checked
// by resolveReadOffset: a negative one counts from the end.
func (d *Deps) checkReadArgs(in FsReadInput, enc string) error {
	if err := nonNegativeArg("line_start", in.LineStart); err != nil {
		return err
	}
	if err := checkArg("max_lines", in.MaxLines, maxReadLines, ""); err != nil {
		return err
	}
	if err := checkArg("tail_lines", in.TailLines, maxReadLines, ""); err != nil {
		return err
	}
	limit, setting := d.Cfg.MaxOutputBytes, "--max-output"
	if enc == "base64" {
		limit, setting = d.base64Budget(), "3/4 of --max-output for base64"
	}
	if err := checkArg("max_bytes", in.MaxBytes, limit, setting); err != nil {
		return err
	}
	switch {
	case in.TailLines == 0:
		return nil
	case enc != "text":
		return failure.Errorf(failure.Invalid, "tail_lines applies to content_encoding text only")
	case in.LineStart != 0:
		return failure.Errorf(failure.Invalid, "tail_lines cannot be combined with line_start")
	case in.Offset != 0:
		return failure.Errorf(failure.Invalid, "tail_lines cannot be combined with offset")
	}
	return nil
}

// tailScanCap bounds how far back readTail looks for line starts, so that a file whose last lines
// are enormous (or have no newline at all) does not have to be read whole.
const tailScanCap = 32 << 20

// tailStart finds the offset where the last n lines of the file begin, scanning backward from size in
// chunks. A final newline ends the last line and is not counted as the start of another. It returns
// skip when the file has fewer than n lines. When the scan reaches tailScanCap bytes first it returns
// the offset reached and capped is true: the first line may then start in the middle.
func tailStart(ctx context.Context, f *os.File, skip, size int64, n int) (start int64, capped bool, err error) {
	const chunk = 64 << 10
	buf := make([]byte, chunk)
	need := n
	pos := size
	for pos > skip {
		if err := ctx.Err(); err != nil {
			return 0, false, err
		}
		from := max(skip, pos-chunk)
		b := buf[:pos-from]
		if k, err := f.ReadAt(b, from); err != nil && !(errors.Is(err, io.EOF) && k == len(b)) {
			return 0, false, err
		}
		for i := len(b) - 1; i >= 0; i-- {
			if b[i] != '\n' || from+int64(i) == size-1 {
				continue
			}
			if need--; need == 0 {
				return from + int64(i) + 1, false, nil
			}
		}
		pos = from
		if size-pos >= tailScanCap && pos > skip {
			return pos, true, nil
		}
	}
	return skip, false, nil
}

// countNewlines counts the newline bytes in [from, to) of f.
func countNewlines(ctx context.Context, f *os.File, from, to int64) (int, error) {
	buf := make([]byte, 64<<10)
	n := 0
	for from < to {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		b := buf[:min(int64(len(buf)), to-from)]
		k, err := f.ReadAt(b, from)
		n += bytes.Count(b[:k], []byte{'\n'})
		from += int64(k)
		if err != nil && !(errors.Is(err, io.EOF) && k > 0) {
			if errors.Is(err, io.EOF) {
				break
			}
			return n, err
		}
	}
	return n, nil
}

// readTail returns the last in.TailLines lines of the file. A file that reports its size and whose
// encoding keeps newline bytes distinct (not UTF-16) is scanned backward from its end. Others (a
// /proc file reports size 0, and UTF-16 needs decoding before lines can be split) are read from the
// start keeping the last lines. Lines that do not fit the output limit are dropped from the oldest.
func (d *Deps) readTail(ctx context.Context, f *os.File, skip int64, ch textenc.Choice, in FsReadInput, out *FsReadOutput) error {
	// Lines before the first one read, so that line numbers are those of the file.
	before := 0
	from := skip
	backward := out.Size > skip && ch.Enc.ASCIICompatible()
	if backward {
		start, capped, err := tailStart(ctx, f, skip, out.Size, in.TailLines)
		if err != nil {
			return err
		}
		if capped {
			out.Truncated = true
			// Begin at a line start when the span holds one; else keep the end of a very long line.
			head := make([]byte, min(out.Size-start, 1<<20))
			k, _ := f.ReadAt(head, start)
			if i := bytes.IndexByte(head[:k], '\n'); i >= 0 && start+int64(i) < out.Size-1 {
				start += int64(i) + 1
			} else if extra, err := textenc.PartialPrefix(f, start, ch.Enc); err == nil {
				start += int64(extra)
			}
		}
		from = start
		if in.LineNumbers && from > skip {
			if before, err = countNewlines(ctx, f, skip, from); err != nil {
				return err
			}
		}
	}
	lines := ch.NewLines(ctxReader{ctx, io.NewSectionReader(f, from, math.MaxInt64-from)}, 4096)

	type tailLine struct {
		text string
		n    int  // 1-based line number
		lost bool // part of the line was not kept
	}
	var ring []tailLine
	head, kept := 0, 0 // ring[head:] are the lines kept, kept their bytes
	budget := d.Cfg.MaxOutputBytes
	number := before
	for {
		b, lost, err := readLine(lines.Reader, budget)
		if len(b) == 0 && !lost && errors.Is(err, io.EOF) {
			break
		}
		text, _ := lines.Decode(b)
		number++
		s := strings.ToValidUTF8(string(text), "�")
		ring = append(ring, tailLine{s, number, lost})
		kept += len(s)
		// Keep the last tail_lines lines, and no more bytes than the output can hold twice over.
		for len(ring)-head > in.TailLines || (len(ring)-head > 1 && kept > 2*budget) {
			if len(ring)-head <= in.TailLines {
				out.Truncated = true // dropped for size, not because older than the last tail_lines
			}
			kept -= len(ring[head].text)
			head++
		}
		if head > 1024 && head > len(ring)/2 {
			ring = append(ring[:0], ring[head:]...)
			head = 0
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}
	}
	ring = ring[head:]
	// Drop the oldest lines until the numbered text fits the output limit.
	render := func(l tailLine) string {
		if in.LineNumbers {
			return fmt.Sprintf("%6d\t%s", l.n, l.text)
		}
		return l.text
	}
	size := 0
	first := len(ring)
	for i := len(ring) - 1; i >= 0; i-- {
		s := len(render(ring[i]))
		if size+s > budget && first < len(ring) {
			out.Truncated = true
			break
		}
		size += s
		first = i
	}
	var sb strings.Builder
	for _, l := range ring[first:] {
		sb.WriteString(render(l))
		if l.lost {
			out.Truncated = true // a returned line is cut: the whole file was not read
		}
	}
	out.Content = sb.String()
	if sb.Len() > budget { // a single last line larger than the limit
		out.Content, _ = limit.Text(out.Content, budget)
		out.Truncated = true
	}
	out.EOF = true
	out.Charset = lines.Charset()
	return nil
}

// readLine reads one line including its newline and returns at most keep bytes of it, discarding
// the rest of the line. lost reports that some of the line was not kept, including the bytes of
// a character cut at keep, which are trimmed from the line. At the end of the input it returns
// io.EOF, with the last line if it has no newline. A line that is discarded whole (keep is 0) is
// still reported as lost, so an empty line with lost false means only the end.
func readLine(r *bufio.Reader, keep int) (line []byte, lost bool, err error) {
	for {
		chunk, err := r.ReadSlice('\n')
		n := max(0, min(keep-len(line), len(chunk)))
		line = append(line, chunk[:n]...)
		lost = lost || n < len(chunk)
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if lost {
			line = trimPartialRune(line) // A cut line must not end inside a character, or it fails the UTF-8 check.
		}
		return line, lost, err
	}
}

// trimPartialRune drops an incomplete UTF-8 sequence at the end of b.
func trimPartialRune(b []byte) []byte {
	for i := len(b) - 1; i >= 0 && i >= len(b)-utf8.UTFMax; i-- {
		if utf8.RuneStart(b[i]) {
			if !utf8.FullRune(b[i:]) {
				return b[:i]
			}
			break
		}
	}
	return b
}

func (d *Deps) readTextBytes(f *os.File, skip int64, ch textenc.Choice, in FsReadInput, out *FsReadOutput) error {
	start := in.Offset
	if start == 0 {
		start = skip
	}
	// max_bytes is at most the output limit (see checkReadArgs); without it the range is up to the limit.
	n := cmp.Or(in.MaxBytes, d.Cfg.MaxOutputBytes)

	// A non-zero start may fall inside a character. Choose the encoding the same way
	// the decode below will (automatic mode keeps valid UTF-8), then skip the incomplete
	// leading character. A start of 0, including a negative offset that resolved to 0,
	// is already on a boundary; only the BOM skip above applies.
	enc := ch.Enc
	locked := false
	if in.Offset > 0 {
		if ch.Auto {
			peek := make([]byte, n)
			pk, _ := f.ReadAt(peek, start)
			if textenc.LooksUTF8(peek[:pk]) {
				enc = textenc.UTF8
			}
		}
		extra, err := textenc.PartialPrefix(f, start, enc)
		if err != nil {
			return err
		}
		start += int64(extra)
		locked = extra > 0
	}

	buf := make([]byte, n)
	k, err := f.ReadAt(buf, start)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	buf = buf[:k]
	// The end is where reading stops short (io.EOF), not the size Stat reported: files in /proc
	// report 0, and a file may have grown since. A read that fills buf exactly is not the end.
	atEOF := errors.Is(err, io.EOF)

	if ch.Auto && !locked && textenc.LooksUTF8(buf) {
		enc = textenc.UTF8
	}
	// Fit the converted size within the limit and leave a character split at the end of the range for the next read.
	s, consumed, full := enc.DecodePrefix(buf, d.Cfg.MaxOutputBytes, atEOF)
	if consumed == 0 && k > 0 && !atEOF && !full {
		// Not even one whole character fits in max_bytes. Returning a replacement character would
		// make the characters of the file impossible to rebuild from the pieces, so ask for more.
		return charTooWide(f, enc, start, n, d.Cfg.MaxOutputBytes)
	}
	out.Content = s
	out.Charset = enc.Name
	out.NextOffset = start + int64(consumed)
	out.EOF = atEOF && consumed == k
	// truncated: the converted text did not fit the output limit. Stopping at max_bytes, or at the
	// limit when max_bytes is omitted, is not a cut (eof and next_offset say the file goes on).
	out.Truncated = full
	if in.Offset == 0 && out.EOF && !out.Truncated {
		out.sum = hashParts(out.bom, buf)
	}
	return nil
}

// charTooWide is the error for a text read whose max_bytes cannot hold the character at offset
// start. It names the smallest max_bytes that returns the character: the smallest width at which
// decoding makes progress when the read ends where the file has more (or less, near its end).
func charTooWide(f *os.File, enc textenc.Encoding, start int64, maxBytes, outLimit int) error {
	var window [8]byte
	have, _ := f.ReadAt(window[:], start)
	for w := 1; w <= have+1 && w <= len(window); w++ {
		// A read of w bytes ends the file when fewer than w bytes are there.
		_, consumed, _ := enc.DecodePrefix(window[:min(w, have)], outLimit, have < w)
		if consumed > 0 {
			return failure.Errorf(failure.Limit, "max_bytes %d is too small for the character at offset %d (%d bytes); use at least %d", maxBytes, start, min(w, have), w)
		}
	}
	return failure.Errorf(failure.Limit, "max_bytes %d is too small for the character at offset %d", maxBytes, start)
}

// hashParts is the SHA-256 of the concatenation of parts, as lowercase hex.
func hashParts(parts ...[]byte) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write(p)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// readBase64 reads bytes as base64. With redaction enabled, base64 would carry text that matches a
// redaction pattern past the masking of the result, so when screen is set a chunk that matches is refused.
func (d *Deps) readBase64(f *os.File, in FsReadInput, n int, out *FsReadOutput, screen bool) error {
	n = cmp.Or(in.MaxBytes, n) // n is the budget; max_bytes is at most that (see checkReadArgs)

	buf := make([]byte, n)
	k, err := f.ReadAt(buf, in.Offset)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if screen && d.Policy.Redacting() && d.Policy.RedactString(string(buf[:k])) != string(buf[:k]) {
		return failure.Errorf(failure.Denied, "policy: the content matches a redaction pattern (--redact), so it cannot be read as base64; read it as text to get it masked")
	}
	out.Content = base64.StdEncoding.EncodeToString(buf[:k])
	out.NextOffset = in.Offset + int64(k)
	out.EOF = errors.Is(err, io.EOF) // As in readTextBytes: the end is where reading stops short.
	if in.Offset == 0 && out.EOF {
		out.sum = hashParts(buf[:k])
	}
	return nil
}
