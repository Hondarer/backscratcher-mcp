package tools

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// Helpers shared by the tools that read files and streams: opening regular files safely, bounded
// decompression and line scanning.

// errCapped marks a stream that was cut at its byte cap (see capReader).
var errCapped = errors.New("decompressed size limit reached")

// errCappedInLine is errCapped when the cap fell inside a line, whose first part scanLines passed on
// as the last line.
var errCappedInLine = fmt.Errorf("%w inside a line", errCapped)

// openRegular opens a regular file. Anything else (a directory, FIFO, socket or device) is refused
// before opening, because opening a FIFO or a device can block. The result is checked again after
// opening, so that a path replaced in between does not slip through.
func openRegular(path, tool string) (*os.File, fs.FileInfo, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, nil, err
	}
	if err := requireRegular(path, tool, info.Mode()); err != nil {
		return nil, nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, nil, err
	}
	info, err = f.Stat()
	if err == nil {
		err = requireRegular(path, tool, info.Mode())
	}
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return f, info, nil
}

func requireRegular(path, tool string, mode fs.FileMode) error {
	if mode.IsRegular() {
		return nil
	}
	kind := "not a regular file"
	switch {
	case mode.IsDir():
		kind = "a directory"
	case mode&fs.ModeNamedPipe != 0:
		kind = "a named pipe"
	case mode&fs.ModeSocket != 0:
		kind = "a socket"
	case mode&fs.ModeCharDevice != 0:
		kind = "a character device"
	case mode&fs.ModeDevice != 0:
		kind = "a device"
	}
	return failure.Errorf(failure.Invalid, "%s is %s; %s reads regular files only", path, kind, tool)
}

// capReader passes at most limit bytes through. When the source has more, the stream ends with
// errCapped instead of a silent EOF, so that callers can tell a cut stream from a complete one.
type capReader struct {
	r    io.Reader
	left int64
	n    int64 // bytes passed through
}

func newCapReader(r io.Reader, limit int64) *capReader { return &capReader{r: r, left: limit} }

func (c *capReader) Read(p []byte) (int, error) {
	if c.left <= 0 {
		// Probe one byte: the source may end exactly at the limit.
		var one [1]byte
		n, err := c.r.Read(one[:])
		if n > 0 {
			return 0, errCapped
		}
		if err == nil {
			return 0, nil
		}
		return 0, err
	}
	if int64(len(p)) > c.left {
		p = p[:c.left]
	}
	n, err := c.r.Read(p)
	c.left -= int64(n)
	c.n += int64(n)
	return n, err
}

// ctxReader stops reading when ctx is cancelled.
type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

// clipBytes shortens a line to at most n bytes without cutting a character, and makes it valid UTF-8.
func clipBytes(line []byte, n int) string {
	if n > 0 && len(line) > n {
		line = line[:n]
		line = line[:len(line)-textenc.IncompleteTail(line)]
	}
	return string(bytes.ToValidUTF8(line, []byte("�")))
}

// scanLines reads text from r line by line, converting it to UTF-8 for ch, and passes each line
// (without its line ending, valid until the next call, cut at maxGrepLineBytes) to fn with its
// 1-based number. fn returns false to stop. binary is true when the content is not text (the scan
// then does not start). charset names the encoding the text was read as. A stream that ends with
// errCapped inside a line gives errCappedInLine.
func scanLines(ctx context.Context, r io.Reader, ch textenc.Choice, fn func(n int, line []byte) bool) (charset string, binary bool, err error) {
	br := bufio.NewReaderSize(r, 64*1024)
	ch, ok := fileEncoding(br, ch)
	if !ok {
		return "", true, nil
	}
	lines := ch.NewLines(br, 64*1024)
	var buf []byte
	ended := true
	for n := 1; ; n++ {
		if n%1024 == 0 {
			if err := ctx.Err(); err != nil {
				return lines.Charset(), false, err
			}
		}
		next, _, newline := nextLine(lines.Reader, buf, maxGrepLineBytes)
		if next == nil {
			break
		}
		buf, ended = next, newline
		line, _ := lines.Decode(buf)
		if !fn(n, line) {
			return lines.Charset(), false, nil
		}
	}
	// nextLine ends at EOF or at a read error alike; ask the reader which it was.
	if _, err := lines.Reader.Peek(1); err != nil && !errors.Is(err, io.EOF) {
		if !ended && errors.Is(err, errCapped) {
			err = errCappedInLine
		}
		return lines.Charset(), false, err
	}
	return lines.Charset(), false, nil
}

// readAllLimit reads all of r, which must not exceed limit bytes.
func readAllLimit(r io.Reader, limit int64) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err == nil && int64(len(b)) > limit {
		err = failure.Errorf(failure.Invalid, "larger than %d bytes", limit)
	}
	return b, err
}
