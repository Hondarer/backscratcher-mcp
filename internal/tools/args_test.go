package tools

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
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

func TestClampCapped(t *testing.T) {
	for _, c := range []struct {
		limit, req, want int
		capped           bool
	}{{10, 0, 10, false}, {10, 4, 4, false}, {10, 10, 10, false}, {10, 11, 10, true}} {
		if n, capped := clampCapped(c.limit, c.req); n != c.want || capped != c.capped {
			t.Errorf("clampCapped(%d, %d) = %d, %v", c.limit, c.req, n, capped)
		}
	}
}

func TestClampMax(t *testing.T) {
	for _, c := range []struct{ limit, req, want int }{{100, 0, 100}, {100, -1, 100}, {100, 50, 50}, {100, 200, 100}} {
		if got := clampMax(c.limit, c.req); got != c.want {
			t.Errorf("clampMax(%d, %d) = %d, want %d", c.limit, c.req, got, c.want)
		}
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
