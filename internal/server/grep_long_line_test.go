package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// A line longer than 1 MiB is matched on its first 1 MiB and the search goes on with the lines
// after it; long_line_files counts the file.
func TestGrepLongLine(t *testing.T) {
	var b strings.Builder
	for i := 1; i <= 5000; i++ {
		switch i {
		case 10:
			b.WriteString("head-needle " + strings.Repeat("x", 2<<20) + " late-needle\r\n")
		case 5000:
			b.WriteString("tail-needle\r\n")
		default:
			fmt.Fprintf(&b, "line %d\r\n", i)
		}
	}
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "bundle.js"), []byte(b.String()), 0o644)
	os.WriteFile(filepath.Join(dir, "short.js"), []byte("short-needle\n"), 0o644)

	type out struct {
		Matches []struct {
			Path string `json:"path"`
			Line int    `json:"line"`
			Text string `json:"text"`
		} `json:"matches"`
		FilesScanned  int `json:"files_scanned"`
		LongLineFiles int `json:"long_line_files"`
	}
	got := testutil.Call[out](t, connect(t), "search_grep", map[string]any{"pattern": "[a-z]+-needle", "path": dir})
	var lines []string
	for _, m := range got.Matches {
		lines = append(lines, fmt.Sprintf("%s:%d", filepath.Base(m.Path), m.Line))
		if strings.HasSuffix(m.Text, "\r") {
			t.Errorf("%s:%d keeps the carriage return", m.Path, m.Line)
		}
	}
	if want := "bundle.js:10 bundle.js:5000 short.js:1"; strings.Join(lines, " ") != want {
		t.Errorf("matches %q, want %q", lines, want)
	}
	if got.FilesScanned != 2 || got.LongLineFiles != 1 {
		t.Errorf("files_scanned %d, long_line_files %d", got.FilesScanned, got.LongLineFiles)
	}
}
