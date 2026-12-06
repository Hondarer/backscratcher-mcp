package server

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type fsReadOut struct {
	Content    string `json:"content"`
	Size       int64  `json:"size"`
	EOF        bool   `json:"eof"`
	NextLine   int    `json:"next_line"`
	NextOffset int64  `json:"next_offset"`
	Truncated  bool   `json:"truncated"`
}

// A line without newlines larger than the memory fs_read may use is cut to the output limit
// without reading it whole, and reading continues with the next line.
func TestFsReadLongLineKeepsMemoryBounded(t *testing.T) {
	const lineBytes = 32 << 20
	path := filepath.Join(t.TempDir(), "image.bin")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	chunk := []byte(strings.Repeat("é", 1<<19)) // 1 MiB of two-byte characters
	for range lineBytes / len(chunk) {
		f.Write(chunk)
	}
	f.WriteString("\nnext\n")
	f.Close()

	cs := connectSmallOutput(t)
	runtime.GC()
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	got := testutil.Call[fsReadOut](t, cs, "fs_read", map[string]any{"path": path, "line_start": 1})
	runtime.ReadMemStats(&after)
	if alloc := after.TotalAlloc - before.TotalAlloc; alloc > 16<<20 {
		t.Errorf("reading a %d MiB line allocated %d MiB", lineBytes>>20, alloc>>20)
	}
	if !got.Truncated || got.NextLine != 2 || len(got.Content) > smallOutput || !strings.HasPrefix(got.Content, "éé") || strings.ContainsRune(got.Content, '�') {
		t.Fatalf("long line: %d bytes, truncated %v, next %d, prefix %q", len(got.Content), got.Truncated, got.NextLine, got.Content[:min(8, len(got.Content))])
	}
	got = testutil.Call[fsReadOut](t, cs, "fs_read", map[string]any{"path": path, "line_start": 2})
	if got.Content != "next\n" || !got.EOF {
		t.Fatalf("next line: %+v", got)
	}
}

// The end is where reading stops, so a range that ends exactly at the end of the file reports
// eof only on the read after it.
func TestFsReadEndOfFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "a.txt")
	os.WriteFile(path, []byte("0123456789"), 0o644)
	cs := connect(t)
	for _, tc := range []struct {
		args map[string]any
		eof  bool
		next int64
	}{
		{map[string]any{"offset": 0, "max_bytes": 4}, false, 4},
		{map[string]any{"offset": 4, "max_bytes": 100}, true, 10},
		{map[string]any{"offset": 6, "max_bytes": 4}, false, 10},
		{map[string]any{"offset": 10, "max_bytes": 4}, true, 10},
		{map[string]any{"offset": 0, "max_bytes": 100, "content_encoding": "base64"}, true, 10},
		{map[string]any{"offset": 0, "max_bytes": 10, "content_encoding": "base64"}, false, 10},
	} {
		tc.args["path"] = path
		got := testutil.Call[fsReadOut](t, cs, "fs_read", tc.args)
		if got.EOF != tc.eof || got.NextOffset != tc.next {
			t.Errorf("%v: eof %v, next_offset %d", tc.args, got.EOF, got.NextOffset)
		}
	}
}
