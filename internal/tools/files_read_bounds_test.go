package tools

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func readDeps() *Deps { return &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()} }

func writeBytes(t *testing.T, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func readOK(t *testing.T, in FsReadInput) FsReadOutput {
	t.Helper()
	_, out, err := readDeps().fsRead(t.Context(), nil, in)
	if err != nil {
		t.Fatalf("%+v: %v", in, err)
	}
	return out
}

// A line that is cut at the output limit is reported as truncated, with no sha256, however the cut
// falls: also inside a multibyte character, whose bytes are dropped with the rest of the line.
func TestFsReadLongLineLossIsReported(t *testing.T) {
	limit := config.Default().MaxOutputBytes
	cases := []struct{ name, line string }{
		{"3-byte character split", strings.Repeat("a", limit) + "日abc"},
		{"3-byte character split earlier", strings.Repeat("a", limit-1) + "日abc"},
		{"4-byte character split", strings.Repeat("a", limit-2) + "😀xyz"},
		{"4-byte character split later", strings.Repeat("a", limit-1) + "😀xyz"},
		{"character that fits", strings.Repeat("a", limit-2) + "日abc"},
		{"exactly the limit and a newline only", strings.Repeat("a", limit)},
	}
	for _, c := range cases {
		path := writeBytes(t, "long.txt", []byte(c.line+"\n"))
		for name, in := range map[string]FsReadInput{
			"line_start": {Path: path, LineStart: 1},
			"tail_lines": {Path: path, TailLines: 1},
		} {
			out := readOK(t, in)
			if !out.Truncated || out.SHA256 != "" {
				t.Errorf("%s, %s: truncated=%v sha256=%q (content %d bytes, eof %v)", c.name, name, out.Truncated, out.SHA256, len(out.Content), out.EOF)
			}
			if strings.ContainsRune(out.Content, '�') {
				t.Errorf("%s, %s: the cut left a replacement character", c.name, name)
			}
		}
	}
	// The last line without a newline is cut the same way.
	path := writeBytes(t, "nonl.txt", []byte(strings.Repeat("a", limit)+"日"))
	if out := readOK(t, FsReadInput{Path: path, LineStart: 1}); !out.Truncated || out.SHA256 != "" {
		t.Errorf("no newline: truncated=%v sha256=%q", out.Truncated, out.SHA256)
	}
	// A line that fits keeps the hash and is not truncated.
	path = writeBytes(t, "ok.txt", []byte(strings.Repeat("a", limit-1)+"\n"))
	for name, in := range map[string]FsReadInput{
		"line_start": {Path: path, LineStart: 1},
		"tail_lines": {Path: path, TailLines: 1},
	} {
		out := readOK(t, in)
		if out.Truncated || len(out.Content) != limit {
			t.Errorf("fits, %s: truncated=%v, %d bytes", name, out.Truncated, len(out.Content))
		}
		if name == "line_start" && out.SHA256 == "" {
			t.Error("fits: no sha256")
		}
	}
	// A cut line later in the file is reported when it is returned, and not when it is before the range.
	path = writeBytes(t, "later.txt", []byte("short\n"+strings.Repeat("a", limit)+"日abc\n"))
	if out := readOK(t, FsReadInput{Path: path, LineStart: 2}); !out.Truncated || out.NextLine != 3 {
		t.Errorf("line 2: truncated=%v next_line=%d", out.Truncated, out.NextLine)
	}
	path = writeBytes(t, "before.txt", []byte(strings.Repeat("a", limit)+"日abc\nlast\n"))
	if out := readOK(t, FsReadInput{Path: path, LineStart: 2}); out.Truncated || out.Content != "last\n" || !out.EOF {
		t.Errorf("line before the range: %+v", out)
	}
	if out := readOK(t, FsReadInput{Path: path, TailLines: 1}); out.Truncated || out.Content != "last\n" {
		t.Errorf("tail after the long line: %+v", out)
	}
}

// Not even one character fits in max_bytes: an input error that names the width needed, and the
// same position read with that width gives the character.
func TestFsReadCharacterWiderThanMaxBytes(t *testing.T) {
	path := writeBytes(t, "ja.txt", []byte("日本語"))
	for _, n := range []int{1, 2} {
		_, _, err := readDeps().fsRead(t.Context(), nil, FsReadInput{Path: path, MaxBytes: n})
		want := "max_bytes " + string(rune('0'+n)) + " is too small for the character at offset 0 (3 bytes); use at least 3"
		if err == nil || err.Error() != want {
			t.Errorf("max_bytes %d: %v, want %q", n, err, want)
		}
	}
	// Reading on from a position: the error names that position, which does not move.
	_, _, err := readDeps().fsRead(t.Context(), nil, FsReadInput{Path: path, Offset: 3, MaxBytes: 1})
	if err == nil || !strings.Contains(err.Error(), "character at offset 3 (3 bytes); use at least 3") {
		t.Errorf("offset 3: %v", err)
	}
	// An offset inside a character starts at the next one.
	_, _, err = readDeps().fsRead(t.Context(), nil, FsReadInput{Path: path, Offset: 1, MaxBytes: 2})
	if err == nil || !strings.Contains(err.Error(), "character at offset 3 (3 bytes)") {
		t.Errorf("offset 1: %v", err)
	}
	var got strings.Builder
	var off int64
	for {
		out := readOK(t, FsReadInput{Path: path, Offset: off, MaxBytes: 3})
		got.WriteString(out.Content)
		if out.EOF {
			break
		}
		if out.NextOffset <= off {
			t.Fatalf("next_offset %d did not advance from %d", out.NextOffset, off)
		}
		off = out.NextOffset
	}
	if got.String() != "日本語" {
		t.Errorf("pieces = %q", got.String())
	}
	// Shift_JIS characters are 2 bytes wide.
	sjis := writeBytes(t, "sjis.txt", []byte{0x93, 0xFA, 0x96, 0x7B})
	_, _, err = readDeps().fsRead(t.Context(), nil, FsReadInput{Path: sjis, Charset: "shift_jis", MaxBytes: 1})
	if err == nil || !strings.Contains(err.Error(), "(2 bytes); use at least 2") {
		t.Errorf("shift_jis: %v", err)
	}
	if out := readOK(t, FsReadInput{Path: sjis, Charset: "shift_jis", MaxBytes: 2}); out.Content != "日" || out.NextOffset != 2 {
		t.Errorf("shift_jis width 2: %+v", out)
	}
	// A character that the end of the file cuts is not an error where the read reaches the end of the file.
	cut := writeBytes(t, "cut.txt", []byte{'a', 0xE6, 0x97})
	if _, _, err = readDeps().fsRead(t.Context(), nil, FsReadInput{Path: cut, Offset: 1, MaxBytes: 1}); err == nil || !strings.Contains(err.Error(), "use at least 3") {
		t.Errorf("cut at the end, narrow: %v", err)
	}
	if out := readOK(t, FsReadInput{Path: cut, Offset: 1, MaxBytes: 3}); !out.EOF || out.Content != "\uFFFD" {
		t.Errorf("cut at the end: %+v", out)
	}
}

// line_start at the edge of int and max_lines at its cap give the lines asked for, and next_line is
// the next line to request.
func TestFsReadLineRangeOverflow(t *testing.T) {
	path := writeBytes(t, "l.txt", []byte("l1\nl2\nl3\n"))
	for _, n := range []int{maxReadLines, maxReadLines - 1, 4} {
		out := readOK(t, FsReadInput{Path: path, LineStart: 1, MaxLines: n})
		if out.Content != "l1\nl2\nl3\n" || !out.EOF || out.NextLine != 0 || out.Truncated || out.SHA256 == "" {
			t.Errorf("max_lines %d: %+v", n, out)
		}
	}
	if out := readOK(t, FsReadInput{Path: path, LineStart: 2, MaxLines: maxReadLines}); out.Content != "l2\nl3\n" || !out.EOF {
		t.Errorf("line_start 2, max_lines at the cap: %+v", out)
	}
	for _, in := range []FsReadInput{
		{Path: path, LineStart: math.MaxInt, MaxLines: 1},
		{Path: path, LineStart: math.MaxInt},
		{Path: path, LineStart: math.MaxInt - 1000},
	} {
		if out := readOK(t, in); out.Content != "" || !out.EOF || out.NextLine != 0 {
			t.Errorf("%+v: %+v", in, out)
		}
	}
	// next_line follows the lines returned, never less than line_start.
	out := readOK(t, FsReadInput{Path: path, LineStart: 2, MaxLines: 1})
	if out.Content != "l2\n" || out.EOF || out.NextLine != 3 {
		t.Errorf("line_start 2, max_lines 1: %+v", out)
	}
	out = readOK(t, FsReadInput{Path: path, LineStart: 1, MaxLines: 2, LineNumbers: true})
	if out.NextLine != 3 || out.Truncated {
		t.Errorf("numbered: %+v", out)
	}
}

// truncated says the output limit cut the range asked for. A max_bytes above the limit is an error
// (see TestFsReadArgumentRanges), so it never sets truncated.
func TestFsReadTruncatedMeansOutputLimit(t *testing.T) {
	limit := config.Default().MaxOutputBytes
	small := writeBytes(t, "ten.txt", []byte("0123456789"))
	for _, enc := range []string{"text", "base64"} {
		max := limit
		if enc == "base64" {
			max = limit / 4 * 3
		}
		for _, n := range []int{0, 100, max} {
			out := readOK(t, FsReadInput{Path: small, ContentEncoding: enc, MaxBytes: n})
			if out.Truncated || !out.EOF || out.SHA256 == "" {
				t.Errorf("%s, max_bytes %d: truncated=%v eof=%v sha256=%q", enc, n, out.Truncated, out.EOF, out.SHA256)
			}
		}
	}
	// max_bytes 65537 is the case of the report: more than the default limit, on a 10-byte file.
	// It is an error, so neither a false truncated nor a missing sha256 can come out of it.
	_, _, err := readDeps().fsRead(t.Context(), nil, FsReadInput{Path: small, MaxBytes: 65537})
	if err == nil || err.Error() != "max_bytes must be at most 65536 (--max-output): 65537" {
		t.Errorf("65537: %v", err)
	}
	big := writeBytes(t, "big.txt", []byte(strings.Repeat("x", limit+1000)))
	for _, enc := range []string{"text", "base64"} {
		max := limit
		if enc == "base64" {
			max = limit / 4 * 3
		}
		// No max_bytes: the range is up to the limit, so stopping there is not a cut.
		out := readOK(t, FsReadInput{Path: big, ContentEncoding: enc})
		if out.Truncated || out.EOF || out.NextOffset == 0 || out.SHA256 != "" {
			t.Errorf("%s, no max_bytes: truncated=%v eof=%v next=%d", enc, out.Truncated, out.EOF, out.NextOffset)
		}
		// A max_bytes within the limit is returned in full, also not a cut.
		out = readOK(t, FsReadInput{Path: big, ContentEncoding: enc, MaxBytes: 100})
		if out.Truncated || out.EOF {
			t.Errorf("%s, max_bytes 100: truncated=%v eof=%v", enc, out.Truncated, out.EOF)
		}
		// A max_bytes at the limit on a file that goes on returns the range asked for: not a cut.
		out = readOK(t, FsReadInput{Path: big, ContentEncoding: enc, MaxBytes: max})
		if out.Truncated || out.EOF || out.SHA256 != "" {
			t.Errorf("%s, max_bytes at the limit: truncated=%v eof=%v", enc, out.Truncated, out.EOF)
		}
	}
}

// The start of the last lines is found across several of the 64 KiB chunks read backward.
func TestTailStartAcrossChunks(t *testing.T) {
	const lines, width, n = 20000, 37, 5000 // the last n lines take 185000 bytes, nearly three chunks
	var sb strings.Builder
	for i := range lines {
		fmt.Fprintf(&sb, "%05d %s\n", i, strings.Repeat("z", 30))
	}
	f, err := os.Open(writeBytes(t, "long.log", []byte(sb.String())))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	start, capped, err := tailStart(t.Context(), f, 0, int64(sb.Len()), n)
	if err != nil || capped || start != (lines-n)*width {
		t.Errorf("start %d capped %v (%v), want %d", start, capped, err, (lines-n)*width)
	}
}
