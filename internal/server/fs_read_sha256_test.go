package server

import (
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// sha256 is computed from the bytes the call itself read (one pass), with the same value as the
// SHA-256 of the whole file for every way of reading it: text with or without a BOM, UTF-16, a line
// range from line 1, and base64.
func TestFsReadSHA256SinglePass(t *testing.T) {
	utf16le := []byte{0xFF, 0xFE, 'h', 0, 'i', 0, '\n', 0, 'x', 0}
	files := map[string][]byte{
		"plain":      []byte("alpha\nbeta\ngamma\n"),
		"no newline": []byte("alpha\nbeta"),
		"bom":        append([]byte{0xEF, 0xBB, 0xBF}, "with bom\nsecond\n"...),
		"utf16":      utf16le,
		"empty":      {},
		"binary":     {0, 1, 2, 3, 255, 254},
		"sjis":       {0x82, 0xA0, 0x82, 0xA2, '\n'},
	}
	cs := connect(t)
	for name, body := range files {
		path := writeTail(t, "f.bin", body)
		want := sumHex(body)
		for mode, args := range map[string]map[string]any{
			"text":        {},
			"line mode":   {"line_start": 1},
			"base64":      {"content_encoding": "base64"},
			"neg offset":  {"offset": -1000},
			"text sjis":   {"charset": "shift_jis"},
			"lines count": {"line_start": 1, "max_lines": 1000},
		} {
			a := map[string]any{"path": path}
			for k, v := range args {
				a[k] = v
			}
			if strings.Contains(mode, "sjis") && name != "sjis" {
				continue
			}
			got := testutil.Call[fsReadTailOut](t, cs, "fs_read", a)
			if !got.EOF || got.SHA256 != want {
				t.Errorf("%s/%s: eof=%v sha256=%q, want %q", name, mode, got.EOF, got.SHA256, want)
			}
		}
	}
}

// A call that did not read the whole file from the start reports no sha256.
func TestFsReadSHA256OnlyForWholeFile(t *testing.T) {
	body := []byte("line1\nline2\nline3\nline4\n")
	path := writeTail(t, "f.txt", body)
	cs := connect(t)
	for name, args := range map[string]map[string]any{
		"max_bytes":      {"max_bytes": 5},
		"offset":         {"offset": 6},
		"line_start 2":   {"line_start": 2},
		"max_lines":      {"line_start": 1, "max_lines": 2},
		"base64 partial": {"content_encoding": "base64", "max_bytes": 5},
		"base64 offset":  {"content_encoding": "base64", "offset": 3},
	} {
		a := map[string]any{"path": path}
		for k, v := range args {
			a[k] = v
		}
		if got := testutil.Call[fsReadTailOut](t, cs, "fs_read", a); got.SHA256 != "" {
			t.Errorf("%s: sha256 = %q for a partial read", name, got.SHA256)
		}
	}
}

// The reported hash is that of the bytes returned: it matches the content when read through the
// text path, and does not need the file to be read a second time.
func TestFsReadSHA256MatchesReturnedBytes(t *testing.T) {
	body := []byte(strings.Repeat("abc\n", 5000))
	path := writeTail(t, "big.txt", body)
	cs := connect(t)
	got := testutil.Call[fsReadTailOut](t, cs, "fs_read", map[string]any{"path": path})
	if got.Content != string(body) || got.SHA256 != sumHex([]byte(got.Content)) {
		t.Errorf("sha256 %q does not match the returned content", got.SHA256)
	}
}
