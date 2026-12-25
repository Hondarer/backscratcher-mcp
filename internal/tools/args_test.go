package tools

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/config"
)

func TestDecodeData(t *testing.T) {
	for _, c := range []struct {
		enc, in, want string
		err           bool
	}{
		{"", "hi", "hi", false},
		{"text", "hi", "hi", false},
		{"base64", "aGk=", "hi", false},
		{"base64", "!!", "", true},
		{"hex", "6869", "", true},
	} {
		got, err := decodeData("send", c.enc, "", c.in)
		if (err != nil) != c.err || string(got) != c.want {
			t.Errorf("decodeData(%q, %q) = %q, %v", c.enc, c.in, got, err)
		}
	}
	if _, err := decodeData("send", "hex", "", ""); err == nil || err.Error() != `unknown send_encoding "hex" (use text or base64)` {
		t.Errorf("error should name the encoding argument and its values: %v", err)
	}
	// A character encoding given as the data encoding points to the charset argument.
	_, err := decodeData("content", "shift_jis", "charset", "")
	if err == nil || !strings.Contains(err.Error(), `(use text or base64)`) || !strings.Contains(err.Error(), "in charset") {
		t.Errorf("charset name as content_encoding: %v", err)
	}
	if _, err := decodeData("send", "shift_jis", "", ""); err == nil || strings.Contains(err.Error(), "charset") {
		t.Errorf("no charset argument to point to: %v", err)
	}
}

func TestEnumArg(t *testing.T) {
	if v, err := enumArg("sort", "", "path", "path", "mtime"); v != "path" || err != nil {
		t.Errorf("default: %q %v", v, err)
	}
	if v, err := enumArg("sort", "mtime", "path", "path", "mtime"); v != "mtime" || err != nil {
		t.Errorf("value: %q %v", v, err)
	}
	if _, err := enumArg("mode", "x", "overwrite", "overwrite", "append", "create"); err == nil || err.Error() != `unknown mode "x" (use overwrite, append or create)` {
		t.Errorf("unknown: %v", err)
	}
}

func TestEncodeData(t *testing.T) {
	isText := func() bool { return true }
	if s, enc := encodeData([]byte("hi"), "auto", isText); s != "hi" || enc != "text" {
		t.Errorf("auto text: %q %s", s, enc)
	}
	if s, enc := encodeData([]byte("hi"), "auto", func() bool { return false }); s != "aGk=" || enc != "base64" {
		t.Errorf("auto binary: %q %s", s, enc)
	}
	if s, enc := encodeData([]byte("a\xff"), "text", isText); s != "a�" || enc != "text" {
		t.Errorf("text: %q %s", s, enc)
	}
}

func TestBoundedArg(t *testing.T) {
	for _, c := range []struct {
		name        string
		v, def, cap int
		setting     string
		want        int
		err         string
	}{
		{name: "omitted", v: 0, def: 7, cap: 100, want: 7},
		{name: "value", v: 50, def: 7, cap: 100, want: 50},
		{name: "at the cap", v: 100, def: 7, cap: 100, want: 100},
		{name: "above the cap", v: 101, def: 7, cap: 100, err: "max_entries must be at most 100: 101"},
		{name: "above a setting cap", v: 100000, def: 7, cap: 65536, setting: "--max-output", err: "max_entries must be at most 65536 (--max-output): 100000"},
		{name: "negative", v: -1, def: 7, cap: 100, err: "max_entries must not be negative: -1"},
	} {
		t.Run(c.name, func(t *testing.T) {
			got, err := boundedArg("max_entries", c.v, c.def, c.cap, c.setting)
			if c.err != "" {
				if err == nil || err.Error() != c.err {
					t.Fatalf("boundedArg = %d, %v, want error %q", got, err, c.err)
				}
				return
			}
			if err != nil || got != c.want {
				t.Fatalf("boundedArg = %d, %v, want %d", got, err, c.want)
			}
		})
	}
	// 64-bit arguments (max_decompressed_bytes, max_file_bytes) use the same check.
	if _, err := boundedArg("max_file_bytes", int64(1)<<40, 0, int64(32<<20), "multiline"); err == nil || err.Error() != "max_file_bytes must be at most 33554432 (multiline): 1099511627776" {
		t.Errorf("int64: %v", err)
	}
	if err := checkArg("depth", 0, 10, ""); err != nil {
		t.Errorf("checkArg accepts 0: %v", err)
	}
	if err := nonNegativeArg("offset", -5); err == nil || err.Error() != "offset must not be negative: -5" {
		t.Errorf("nonNegativeArg: %v", err)
	}
}

func TestLineBytesArg(t *testing.T) {
	d := &Deps{Cfg: config.Default()}
	d.Cfg.MaxOutputBytes = 2048 // half: 1024
	for _, c := range []struct {
		v, hardMax, want int
		err              string
	}{
		{0, 1 << 20, 500, ""},
		{1024, 1 << 20, 1024, ""},
		{1025, 1 << 20, 0, "max_line_bytes must be at most 1024 (half of --max-output): 1025"},
		{-1, 1 << 20, 0, "max_line_bytes must not be negative: -1"},
	} {
		got, err := d.lineBytesArg(c.v, c.hardMax)
		if c.err != "" {
			if err == nil || err.Error() != c.err {
				t.Errorf("lineBytesArg(%d) = %d, %v, want %q", c.v, got, err, c.err)
			}
		} else if err != nil || got != c.want {
			t.Errorf("lineBytesArg(%d) = %d, %v, want %d", c.v, got, err, c.want)
		}
	}
	// When half of --max-output (here 4 MiB) is not below the hard maximum (1 MiB), the hard maximum
	// applies and is not attributed to a setting.
	d.Cfg.MaxOutputBytes = 8 << 20
	if _, err := d.lineBytesArg((1<<20)+1, 1<<20); err == nil || err.Error() != "max_line_bytes must be at most 1048576: 1048577" {
		t.Errorf("hard maximum: %v", err)
	}
	// The default is lowered to a small limit.
	d.Cfg.MaxOutputBytes = 1024 // half: 512
	if got, err := d.lineBytesArg(0, 1<<20); err != nil || got != 500 {
		t.Errorf("default = %d, %v", got, err)
	}
	d.Cfg.MaxOutputBytes = 600 // half: 300
	if got, err := d.lineBytesArg(0, 1<<20); err != nil || got != 300 {
		t.Errorf("default above the limit = %d, %v", got, err)
	}
}

func TestDescendantPIDs(t *testing.T) {
	// 1 -> 2 -> 4, 1 -> 3; 5 is unrelated; 6 is its own parent.
	parents := map[int]int{2: 1, 3: 1, 4: 2, 5: 0, 6: 6}
	if got := descendantPIDs(parents, 1); !slices.Equal(got, []int{2, 3, 4}) {
		t.Errorf("descendantPIDs(1) = %v", got)
	}
	if got := descendantPIDs(parents, 6); len(got) != 0 {
		t.Errorf("descendantPIDs(6) = %v, want none", got)
	}
}

func TestCheckSpace(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new-file")
	if err := checkSpace(path, 0); err != nil {
		t.Errorf("unknown size should pass: %v", err)
	}
	if err := checkSpace(path, 1); err != nil {
		t.Errorf("one byte should fit: %v", err)
	}
	if err := checkSpace(path, 1<<62); err == nil || !strings.Contains(err.Error(), "not enough space") {
		t.Errorf("4 EiB should not fit: %v", err)
	}
}
