package server

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// The tools take the names of the naming rules (*_charset, <field>_encoding, max_<unit>); the
// former names are unknown arguments, and a charset name given as content_encoding points to
// charset.
func TestArgumentNames(t *testing.T) {
	cs := connect(t)
	path := filepath.Join(t.TempDir(), "f.txt")
	if err := os.WriteFile(path, []byte("one\ntwo\nthree\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	got := testutil.Call[struct {
		Content         string `json:"content"`
		ContentEncoding string `json:"content_encoding"`
		NextLine        int    `json:"next_line"`
	}](t, cs, "fs_read", map[string]any{"path": path, "line_start": 1, "max_lines": 2})
	if got.Content != "one\ntwo\n" || got.ContentEncoding != "text" || got.NextLine != 3 {
		t.Errorf("fs_read max_lines: %+v", got)
	}

	for _, tt := range []struct {
		tool string
		args map[string]any
		want string
	}{
		{"fs_read", map[string]any{"path": path, "encoding": "base64"}, "encoding"},
		{"fs_read", map[string]any{"path": path, "length": 2}, "length"},
		{"fs_read", map[string]any{"path": path, "line_start": 1, "line_count": 1}, "line_count"},
		{"fs_write", map[string]any{"path": path, "content": "x", "encoding": "text"}, "encoding"},
		{"exec_run", map[string]any{"command": "echo", "output_encoding": "utf-8"}, "output_encoding"},
		{"net_request_http", map[string]any{"url": "http://127.0.0.1:1/", "response_encoding": "text"}, "response_encoding"},
		{"net_exchange", map[string]any{"port": 1, "receive_encoding": "text"}, "receive_encoding"},
		{"proc_list", map[string]any{"max": 1}, "max"},
		{"fs_read", map[string]any{"path": path, "content_encoding": "shift_jis"}, "in charset"},
		{"fs_read", map[string]any{"path": path, "content_encoding": "hex"}, `unknown content_encoding "hex" (use text or base64)`},
	} {
		if msg := testutil.CallErr(t, cs, tt.tool, tt.args); !strings.Contains(msg, tt.want) {
			t.Errorf("%s %v: %q, want %q", tt.tool, tt.args, msg, tt.want)
		}
	}
}
