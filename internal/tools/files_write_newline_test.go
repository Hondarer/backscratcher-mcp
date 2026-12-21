package tools

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// fs_read reports cr and mixed; fs_write must accept the value as it is and
// keep the bytes of the original file.
func TestFsWriteNewlineRoundTrip(t *testing.T) {
	cs := connectFileTools(t)
	for _, tc := range []struct{ content, newline string }{
		{"a\rb\r", "cr"},
		{"a\r\nb\nc\r", "mixed"},
	} {
		src := filepath.Join(t.TempDir(), "src.txt")
		if err := os.WriteFile(src, []byte(tc.content), 0o644); err != nil {
			t.Fatal(err)
		}
		read := testutil.Call[FsReadOutput](t, cs, "fs_read", map[string]any{"path": src})
		if read.Newline != tc.newline {
			t.Fatalf("fs_read newline = %q, want %q", read.Newline, tc.newline)
		}
		dst := filepath.Join(t.TempDir(), "dst.txt")
		testutil.Call[FsWriteOutput](t, cs, "fs_write", map[string]any{
			"path": dst, "content": read.Content, "charset": read.Charset, "bom": read.BOM, "newline": read.Newline,
		})
		got, err := os.ReadFile(dst)
		if err != nil {
			t.Fatal(err)
		}
		if string(got) != tc.content {
			t.Errorf("newline %q: wrote %q, want %q", tc.newline, got, tc.content)
		}
	}
}
