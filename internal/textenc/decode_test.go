package textenc

import (
	"errors"
	"io"
	"strings"
	"testing"
)

// DecodeWhole detects a BOM and BOM-less UTF-16, keeps valid UTF-8 and decodes anything else with
// the fallback; Lossless tells whether the text can be written back unchanged.
func TestDecodeWhole(t *testing.T) {
	sjis := mustLookup(t, "shift_jis")
	auto := Choice{Auto: true, Enc: sjis}
	jp, _ := sjis.Encode("日本語\n")
	for _, tt := range []struct {
		name     string
		c        Choice
		raw      []byte
		enc      string
		bom      int
		text     string
		lossless bool
	}{
		{"utf-8", auto, []byte("héllo\n"), "utf-8", 0, "héllo\n", true},
		{"utf-8 bom", auto, []byte("\xEF\xBB\xBFhi\n"), "utf-8", 3, "hi\n", true},
		{"utf-16le bom", auto, []byte("\xFF\xFEh\x00i\x00"), "utf-16le", 2, "hi", true},
		{"utf-16le without bom", auto, []byte("h\x00i\x00\n\x00"), "utf-16le", 0, "hi\n", true},
		{"shift_jis detected", auto, jp, "shift_jis", 0, "日本語\n", true},
		{"shift_jis fixed", Choice{Enc: sjis}, jp, "shift_jis", 0, "日本語\n", true},
		{"utf-8 fixed, invalid", Choice{Enc: UTF8}, []byte("a\xFFb"), "utf-8", 0, "a�b", false},
		{"bom of another encoding is kept", Choice{Enc: sjis}, []byte("\xEF\xBB\xBFa"), "shift_jis", 0, "", false},
	} {
		w := tt.c.DecodeWhole(tt.raw)
		if w.Enc.Name != tt.enc || len(w.BOM) != tt.bom || (tt.text != "" && w.Text != tt.text) || w.Lossless() != tt.lossless {
			t.Errorf("%s: enc %s, bom %d, text %q, lossless %v", tt.name, w.Enc.Name, len(w.BOM), w.Text, w.Lossless())
		}
		if w.Converted() != (tt.enc != "utf-8") {
			t.Errorf("%s: converted %v", tt.name, w.Converted())
		}
	}
}

// DecodeLine keeps valid UTF-8 with automatic detection and decodes other lines with the fallback.
func TestDecodeLine(t *testing.T) {
	sjis := mustLookup(t, "shift_jis")
	jp, _ := sjis.Encode("日本")
	if s, cs := (Choice{Auto: true, Enc: sjis}).DecodeLine([]byte("日本")); s != "日本" || cs != "" {
		t.Errorf("auto, utf-8: %q %q", s, cs)
	}
	if s, cs := (Choice{Auto: true, Enc: sjis}).DecodeLine(jp); s != "日本" || cs != "shift_jis" {
		t.Errorf("auto, shift_jis: %q %q", s, cs)
	}
	// With UTF-8 as the fallback nothing is converted, so no encoding is named.
	if s, cs := (Choice{Auto: true, Enc: UTF8}).DecodeLine([]byte("a\xFF")); s != "a�" || cs != "" {
		t.Errorf("auto with UTF-8 as the fallback: %q %q", s, cs)
	}
	if s, cs := (Choice{Enc: UTF8}).DecodeLine([]byte("a\xFF")); s != "a�" || cs != "" {
		t.Errorf("utf-8 fixed: %q %q", s, cs)
	}
	if s, cs := (Choice{}).DecodeLine([]byte("x")); s != "x" || cs != "" {
		t.Errorf("zero choice: %q %q", s, cs)
	}
}

func readAllLines(t *testing.T, l *Lines) (lines []string, charsets []string) {
	t.Helper()
	for {
		b, err := l.ReadBytes('\n')
		if len(b) > 0 {
			text, cs := l.Decode(b)
			lines, charsets = append(lines, string(text)), append(charsets, cs)
		}
		if errors.Is(err, io.EOF) {
			return
		}
		if err != nil {
			t.Fatal(err)
		}
	}
}

// Lines splits at line ends and converts each line: per line with automatic detection, so a text
// mixing UTF-8 and the fallback reads well, and as a whole stream with a fixed encoding (UTF-16).
func TestLines(t *testing.T) {
	sjis := mustLookup(t, "shift_jis")
	jp, _ := sjis.Encode("日本\n")
	mixed := append([]byte("ascii\n"), jp...)
	mixed = append(mixed, "最後"...)

	l := (Choice{Auto: true, Enc: sjis}).NewLines(strings.NewReader(string(mixed)), 16)
	lines, cs := readAllLines(t, l)
	if strings.Join(lines, "|") != "ascii\n|日本\n|最後" || strings.Join(cs, ",") != ",shift_jis," || l.Charset() != "shift_jis" {
		t.Errorf("auto: %q %q %s", lines, cs, l.Charset())
	}

	l = (Choice{Auto: true, Enc: sjis}).NewLines(strings.NewReader("a\nb\n"), 16)
	if _, _ = readAllLines(t, l); l.Charset() != "utf-8" {
		t.Errorf("auto, all utf-8: %s", l.Charset())
	}

	utf16 := mustLookup(t, "utf-16le")
	l = (Choice{Enc: utf16}).NewLines(strings.NewReader("a\x00\n\x00b\x00"), 16)
	lines, cs = readAllLines(t, l)
	if strings.Join(lines, "|") != "a\n|b" || cs[0] != "utf-16le" || l.Charset() != "utf-16le" {
		t.Errorf("utf-16le: %q %q %s", lines, cs, l.Charset())
	}

	l = (Choice{Enc: UTF8}).NewLines(strings.NewReader("x\n"), 16)
	if lines, cs = readAllLines(t, l); lines[0] != "x\n" || cs[0] != "" || l.Charset() != "utf-8" {
		t.Errorf("utf-8 fixed: %q %q %s", lines, cs, l.Charset())
	}
}
