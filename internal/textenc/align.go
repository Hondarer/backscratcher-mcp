package textenc

import (
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	"golang.org/x/text/transform"
)

// PartialPrefix reports how many bytes at absolute offset abs belong to an
// incomplete character and should be skipped before decoding.
// abs is a byte offset from the start of the file. The result is 0 when abs is
// already on a character boundary, or when abs is at or before the start.
//
// UTF-8 skips leading continuation bytes. UTF-16 aligns to a code unit and then
// skips a low surrogate. Other multibyte encodings scan back to a byte that
// cannot be a trailing byte, then walk forward one character at a time. Single-byte
// encodings always return 0.
func PartialPrefix(r io.ReaderAt, abs int64, e Encoding) (int, error) {
	if r == nil || abs <= 0 {
		return 0, nil
	}
	switch {
	case e.IsUTF8():
		return partialUTF8(r, abs)
	case strings.HasPrefix(e.Name, "utf-16"):
		return partialUTF16(r, abs, e.Name != "utf-16be")
	default:
		if e.enc == nil || !needsSecondByte(e) {
			return 0, nil
		}
		sync, err := findSync(r, abs)
		if err != nil {
			return 0, err
		}
		return partialFrom(r, sync, abs, e)
	}
}

// partialUTF8 skips UTF-8 continuation bytes (10xxxxxx) at abs. A character is
// at most four bytes, so at most three bytes are skipped.
func partialUTF8(r io.ReaderAt, abs int64) (int, error) {
	var buf [utf8.UTFMax - 1]byte
	n, err := r.ReadAt(buf[:], abs)
	if n == 0 {
		if err != nil && !errors.Is(err, io.EOF) {
			return 0, err
		}
		return 0, nil
	}
	skip := 0
	for skip < n && !utf8.RuneStart(buf[skip]) {
		skip++
	}
	return skip, nil
}

// partialUTF16 aligns abs to a code unit and skips a following low surrogate,
// which is the second half of a pair. little selects UTF-16LE.
func partialUTF16(r io.ReaderAt, abs int64, little bool) (int, error) {
	skip := 0
	if abs%2 != 0 {
		skip = 1
	}
	var buf [2]byte
	n, err := r.ReadAt(buf[:], abs+int64(skip))
	if n < 2 {
		if n == 0 && err != nil && !errors.Is(err, io.EOF) {
			return 0, err
		}
		if n == 1 {
			skip++ // A leftover byte is an incomplete unit.
		}
		return skip, nil
	}
	u := uint16(buf[0])<<8 | uint16(buf[1])
	if little {
		u = uint16(buf[1])<<8 | uint16(buf[0])
	}
	if u >= 0xDC00 && u <= 0xDFFF {
		skip += 2
	}
	return skip, nil
}

// needsSecondByte reports whether any lead-like byte needs another byte.
// Single-byte encodings decode each of those bytes on their own.
func needsSecondByte(e Encoding) bool {
	for _, b := range []byte{0x81, 0x8E, 0x8F, 0xA1, 0xE0} {
		var dst [8]byte
		_, nSrc, err := e.NewDecoder().Transform(dst[:], []byte{b}, false)
		if errors.Is(err, transform.ErrShortSrc) || (nSrc == 0 && err != nil) {
			return true
		}
	}
	return false
}

// findSync returns the offset of the last byte at or before abs that cannot be a
// trailing byte of Shift_JIS, GBK, Big5, or EUC-JP (b < 0x40, or DEL). That byte
// starts a character, so a forward walk from there stays aligned. Newlines are
// included, which keeps a tail of a log inside the current line. When no such
// byte exists, it returns 0.
func findSync(r io.ReaderAt, abs int64) (int64, error) {
	const chunk = 8192
	pos := abs
	for pos > 0 {
		n := chunk
		if int64(n) > pos {
			n = int(pos)
		}
		buf := make([]byte, n)
		start := pos - int64(n)
		got, err := r.ReadAt(buf, start)
		if got == 0 {
			if err != nil && !errors.Is(err, io.EOF) {
				return 0, err
			}
			return 0, nil
		}
		for i := got - 1; i >= 0; i-- {
			if buf[i] < 0x40 || buf[i] == 0x7F {
				return start + int64(i), nil
			}
		}
		pos = start
	}
	return 0, nil
}

// partialFrom walks from sync, a character boundary, to abs and returns how many
// bytes of the character that contains abs lie at and after abs. Bytes well before
// abs are decoded a chunk at a time; only the last chunk is walked one character
// at a time.
func partialFrom(r io.ReaderAt, sync, abs int64, e Encoding) (int, error) {
	const chunk = 8192
	pos := sync
	for pos+int64(chunk) <= abs {
		buf := make([]byte, chunk)
		n, err := r.ReadAt(buf, pos)
		if n == 0 {
			if err != nil && !errors.Is(err, io.EOF) {
				return 0, err
			}
			break
		}
		nSrc := consumedComplete(e, buf[:n], errors.Is(err, io.EOF))
		if nSrc <= 0 || pos+int64(nSrc) > abs {
			break
		}
		pos += int64(nSrc)
		if n < chunk {
			break
		}
	}
	for pos < abs {
		var buf [4]byte
		n, err := r.ReadAt(buf[:], pos)
		if n == 0 {
			if err != nil && !errors.Is(err, io.EOF) {
				return 0, err
			}
			return 0, nil
		}
		cl, ok := charLen(e, buf[:n], errors.Is(err, io.EOF))
		if !ok || cl <= 0 {
			cl = 1
		}
		if pos+int64(cl) > abs {
			return int(pos + int64(cl) - abs), nil
		}
		pos += int64(cl)
	}
	return 0, nil
}

// consumedComplete is how many leading bytes of src form complete characters.
func consumedComplete(e Encoding, src []byte, atEOF bool) int {
	dst := make([]byte, len(src)*4+4)
	_, nSrc, _ := e.NewDecoder().Transform(dst, src, atEOF)
	return nSrc
}

// charLen is the byte length of the character at the start of src.
// ok is false when src does not start with a complete character.
// A decoder may emit several characters from one buffer, so each length is
// tried with a fresh decoder and accepted only when the output is one rune.
func charLen(e Encoding, src []byte, atEOF bool) (n int, ok bool) {
	limit := min(len(src), 4)
	for k := 1; k <= limit; k++ {
		var dst [16]byte
		nDst, nSrc, _ := e.NewDecoder().Transform(dst[:], src[:k], atEOF && k == len(src))
		if nDst == 0 || nSrc == 0 || utf8.RuneCount(dst[:nDst]) != 1 {
			continue
		}
		return nSrc, true
	}
	return 0, false
}
