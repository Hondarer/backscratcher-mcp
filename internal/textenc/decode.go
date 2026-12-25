package textenc

import (
	"bufio"
	"io"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/transform"
)

// Whole is a whole text, such as a file, decoded to UTF-8.
type Whole struct {
	Enc  Encoding // the encoding of the text; UTF8 when it is kept as it is
	BOM  []byte   // the byte order mark at the start, not part of Text
	Text string
	body []byte
}

// DecodeWhole decodes the whole of raw according to c. A BOM selects its encoding when c is
// automatic or names that same encoding; automatic detection also recognizes BOM-less UTF-16, and
// otherwise keeps raw as UTF-8 when it is valid as a whole and decodes it with the fallback when
// it is not. Invalid sequences become U+FFFD; Lossless tells whether that happened.
func (c Choice) DecodeWhole(raw []byte) Whole {
	c, n, _ := c.Detect(raw)
	w := Whole{Enc: c.Enc, BOM: raw[:n], body: raw[n:]}
	if w.Enc.enc == nil || c.Auto && utf8.Valid(w.body) {
		w.Enc = UTF8
	}
	w.Text = w.Enc.Decode(w.body)
	return w
}

// Converted reports whether the text was decoded from an encoding other than UTF-8.
func (w Whole) Converted() bool { return !w.Enc.IsUTF8() }

// Lossless reports whether encoding Text again with Enc gives back the original bytes, so that a
// change to Text can be written back without changing the rest of the file.
func (w Whole) Lossless() bool {
	if w.Enc.IsUTF8() {
		return utf8.Valid(w.body)
	}
	back, err := w.Enc.Encode(w.Text)
	return err == nil && string(back) == string(w.body)
}

// DecodeLine converts one line, or any piece of text that starts at the start of a character, to
// UTF-8. With automatic detection a piece that is valid UTF-8 is kept as it is and any other is
// decoded with the fallback encoding; a fixed encoding always decodes. charset names the encoding
// the piece was decoded from, or is "" when it was read as UTF-8, whose invalid bytes become U+FFFD.
func (c Choice) DecodeLine(b []byte) (s, charset string) {
	e := c.Enc
	if e.enc == nil {
		e = UTF8
	}
	if c.Auto && !e.IsUTF8() {
		if s, decoded := e.DecodeUnlessUTF8(b); decoded {
			return s, e.Name
		}
		return string(b), ""
	}
	if e.IsUTF8() {
		return strings.ToValidUTF8(string(b), "�"), ""
	}
	return e.Decode(b), e.Name
}

// Lines reads a text to be split into lines and converts each line to UTF-8. With automatic
// detection the lines are split from the raw bytes, and each is kept or decoded by DecodeLine, so
// that a text that mixes encodings line by line reads well. With a fixed encoding other than UTF-8
// the whole stream is decoded before it is split, which also handles UTF-16.
type Lines struct {
	*bufio.Reader // the stream to split into lines
	c             Choice
	used          string
}

// NewLines returns the lines of r, the text after any BOM, read for c with a buffer of size bytes.
// c is the choice that Detect resolved from the start of the text.
func (c Choice) NewLines(r io.Reader, size int) *Lines {
	if c.Enc.enc == nil {
		c.Enc = UTF8
	}
	if !c.Auto && !c.Enc.IsUTF8() {
		r = transform.NewReader(r, c.Enc.NewDecoder())
	}
	return &Lines{Reader: bufio.NewReaderSize(r, size), c: c}
}

// Decode converts a line split from the reader to UTF-8. charset names the encoding it was decoded
// from, or is "" when it was kept as UTF-8. Invalid UTF-8 is kept for the caller to replace.
func (l *Lines) Decode(line []byte) (text []byte, charset string) {
	switch {
	case l.c.Auto:
		s, cs := l.c.DecodeLine(line)
		if cs == "" {
			return line, ""
		}
		l.used = cs
		return []byte(s), cs
	case l.c.Enc.IsUTF8():
		return line, ""
	}
	return line, l.c.Enc.Name // decoded by the reader
}

// Charset names the encoding of the text as read so far: the fixed encoding, or with automatic
// detection the fallback when a line was decoded with it, otherwise UTF-8.
func (l *Lines) Charset() string {
	if l.c.Auto && l.used == "" {
		return UTF8.Name
	}
	if l.c.Auto {
		return l.used
	}
	return l.c.Enc.Name
}
