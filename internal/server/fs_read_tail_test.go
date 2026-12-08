package server

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type fsReadTailOut struct {
	Content    string `json:"content"`
	EOF        bool   `json:"eof"`
	NextOffset int64  `json:"next_offset"`
	SHA256     string `json:"sha256"`
	Charset    string `json:"charset"`
}

func writeTail(t *testing.T, name string, b []byte) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func sumHex(b []byte) string {
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func TestFsReadNegativeOffset(t *testing.T) {
	body := []byte("0123456789")
	path := writeTail(t, "a.txt", body)
	cs := connect(t)

	t.Run("last N bytes", func(t *testing.T) {
		got := testutil.Call[fsReadTailOut](t, cs, "fs_read", map[string]any{"path": path, "offset": -4})
		if got.Content != "6789" || !got.EOF || got.NextOffset != 10 || got.SHA256 != "" {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("larger than the file", func(t *testing.T) {
		got := testutil.Call[fsReadTailOut](t, cs, "fs_read", map[string]any{"path": path, "offset": -100})
		if got.Content != "0123456789" || !got.EOF || got.NextOffset != 10 || got.SHA256 != sumHex(body) {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("continue from next_offset", func(t *testing.T) {
		got := testutil.Call[fsReadTailOut](t, cs, "fs_read", map[string]any{"path": path, "offset": -6, "max_bytes": 2})
		if got.Content != "45" || got.EOF || got.NextOffset != 6 || got.SHA256 != "" {
			t.Fatalf("first %+v", got)
		}
		got = testutil.Call[fsReadTailOut](t, cs, "fs_read", map[string]any{"path": path, "offset": got.NextOffset})
		if got.Content != "6789" || !got.EOF || got.NextOffset != 10 {
			t.Fatalf("next %+v", got)
		}
	})

	t.Run("empty file", func(t *testing.T) {
		empty := writeTail(t, "empty.txt", nil)
		got := testutil.Call[fsReadTailOut](t, cs, "fs_read", map[string]any{"path": empty, "offset": -1})
		const emptyHash = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
		if got.Content != "" || !got.EOF || got.SHA256 != emptyHash {
			t.Fatalf("%+v", got)
		}
	})

	t.Run("base64 does not skip a partial character", func(t *testing.T) {
		raw := []byte("日本語")
		p := writeTail(t, "utf8.bin", raw)
		// 本 starts at byte 3. offset -6 starts at byte 3 (E6), a character boundary in text,
		// so use -5 to land on the second byte (9C) and keep those raw bytes in base64.
		got := testutil.Call[fsReadTailOut](t, cs, "fs_read", map[string]any{
			"path": p, "offset": -5, "content_encoding": "base64",
		})
		want := base64.StdEncoding.EncodeToString(raw[len(raw)-5:])
		if got.Content != want || !got.EOF || got.NextOffset != int64(len(raw)) || got.SHA256 != "" {
			t.Fatalf("got %q want %q (%+v)", got.Content, want, got)
		}
	})
}

func TestFsReadNegativeOffsetCharset(t *testing.T) {
	cs := connect(t)

	t.Run("utf-8", func(t *testing.T) {
		// xx + 日本語 + yy. 本 starts at byte 5 (xx is 2, 日 is 3). Its second byte is index 6.
		text := "xx日本語yy"
		path := writeTail(t, "utf8.txt", []byte(text))
		start := len("xx日") + 1
		got := testutil.Call[fsReadTailOut](t, cs, "fs_read", map[string]any{
			"path": path, "offset": -(len(text) - start),
		})
		if got.Content != "語yy" || !got.EOF || got.SHA256 != "" {
			t.Fatalf("negative %+v", got)
		}
		got = testutil.Call[fsReadTailOut](t, cs, "fs_read", map[string]any{"path": path, "offset": start})
		if got.Content != "語yy" || !got.EOF {
			t.Fatalf("positive %+v", got)
		}
	})

	t.Run("shift_jis", func(t *testing.T) {
		// AB + 日本語. 本 is 0x96 0x7b; offset lands on 0x7b.
		raw := []byte{'A', 'B', 0x93, 0xfa, 0x96, 0x7b, 0x8c, 0xea}
		path := writeTail(t, "sjis.txt", raw)
		got := testutil.Call[fsReadTailOut](t, cs, "fs_read", map[string]any{
			"path": path, "offset": -3, "charset": "shift_jis",
		})
		if got.Content != "語" || got.Charset != "shift_jis" || !got.EOF || got.SHA256 != "" {
			t.Fatalf("%+v", got)
		}
	})
}

func TestFsReadNegativeOffsetErrors(t *testing.T) {
	path := writeTail(t, "a.txt", []byte("hello\n"))
	cs := connect(t)
	msg := testutil.CallErr(t, cs, "fs_read", map[string]any{"path": path, "offset": -1, "line_start": 1})
	if msg != "offset: a negative offset cannot be combined with line_start" {
		t.Fatalf("line_start: %q", msg)
	}

	if runtime.GOOS != "linux" {
		t.Skip("needs /proc")
	}
	msg = testutil.CallErr(t, cs, "fs_read", map[string]any{"path": "/proc/self/status", "offset": -1})
	if msg != "offset: a negative offset needs a file that reports its size" {
		t.Fatalf("proc: %q", msg)
	}
	msg = testutil.CallErr(t, cs, "fs_read", map[string]any{"path": "/proc/self/status", "offset": -1, "line_start": 1})
	if msg != "offset: a negative offset cannot be combined with line_start" {
		t.Fatalf("proc with line_start: %q", msg)
	}
}
