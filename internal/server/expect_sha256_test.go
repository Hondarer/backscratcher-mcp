package server

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func fileSHA256(t *testing.T, path string) string {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
}

func writeRaw(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func snapFile(t *testing.T, path string) (content []byte, mtime time.Time) {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	return b, info.ModTime()
}

func sameFile(t *testing.T, path string, content []byte, mtime time.Time) {
	t.Helper()
	b, mt := snapFile(t, path)
	if !bytes.Equal(b, content) || !mt.Equal(mtime) {
		t.Fatalf("file changed: %q mtime %s, was %q mtime %s", b, mt, content, mtime)
	}
}

func absentPath(t *testing.T, path string) {
	t.Helper()
	if _, err := os.Lstat(path); !os.IsNotExist(err) {
		t.Fatalf("%s exists (%v)", path, err)
	}
}

// otherHash is a 64-hex digest that does not match sum. Letters are upper case so the
// error text can be checked against the caller's original string.
func otherHash(sum string) string {
	b := []byte(strings.ToUpper(sum))
	if b[0] == '0' {
		b[0] = '1'
	} else {
		b[0] = '0'
	}
	return string(b)
}

func shaField(t *testing.T, out map[string]any) string {
	t.Helper()
	v, ok := out["sha256"]
	if !ok {
		t.Fatal("sha256 was omitted")
	}
	s, ok := v.(string)
	if !ok || len(s) != 64 {
		t.Fatalf("sha256 = %#v", v)
	}
	return s
}

func noSHAField(t *testing.T, out map[string]any) {
	t.Helper()
	if v, ok := out["sha256"]; ok {
		t.Fatalf("sha256 = %#v", v)
	}
}

func TestFsReadSHA256(t *testing.T) {
	cs := connect(t)
	dir := t.TempDir()

	utf8 := []byte("hello\n")
	path := filepath.Join(dir, "a.txt")
	writeRaw(t, path, utf8)
	want := fileSHA256(t, path)

	t.Run("utf-8", func(t *testing.T) {
		out := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": path})
		if shaField(t, out) != want || out["content"] != "hello\n" {
			t.Fatalf("%v", out)
		}
		b64 := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": path, "content_encoding": "base64"})
		if shaField(t, b64) != want {
			t.Fatalf("base64 sha256 %v", b64["sha256"])
		}
	})

	t.Run("manifest", func(t *testing.T) {
		man := testutil.Call[struct {
			Files []struct {
				SHA256 string `json:"sha256"`
			} `json:"files"`
		}](t, cs, "fs_manifest", map[string]any{"path": path})
		if len(man.Files) != 1 || man.Files[0].SHA256 != want {
			t.Fatalf("manifest %+v", man.Files)
		}
	})

	t.Run("shift_jis", func(t *testing.T) {
		raw := []byte{0x93, 0xfa, 0x96, 0x7b, 0x8c, 0xea, '\n'} // 日本語
		p := filepath.Join(dir, "sjis.txt")
		writeRaw(t, p, raw)
		sum := fileSHA256(t, p)
		out := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p, "charset": "shift_jis"})
		if shaField(t, out) != sum || out["content"] != "日本語\n" {
			t.Fatalf("text %+v", out)
		}
		b64 := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p, "content_encoding": "base64"})
		if shaField(t, b64) != sum {
			t.Fatalf("base64 %v", b64["sha256"])
		}
	})

	t.Run("bom", func(t *testing.T) {
		raw := append([]byte{0xEF, 0xBB, 0xBF}, []byte("a\n")...)
		p := filepath.Join(dir, "bom.txt")
		writeRaw(t, p, raw)
		sum := fileSHA256(t, p)
		out := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p})
		if shaField(t, out) != sum || out["content"] != "a\n" || out["bom"] != true {
			t.Fatalf("text %+v", out)
		}
		lines := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p, "line_start": 1, "line_numbers": true})
		if shaField(t, lines) != sum || !strings.Contains(lines["content"].(string), "\t") {
			t.Fatalf("lines %+v", lines)
		}
		b64 := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p, "content_encoding": "base64"})
		if shaField(t, b64) != sum {
			t.Fatalf("base64 %v", b64["sha256"])
		}
	})

	t.Run("binary", func(t *testing.T) {
		raw := []byte{0x00, 0xff, 0xfe, 'A'}
		p := filepath.Join(dir, "bin.dat")
		writeRaw(t, p, raw)
		out := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p, "content_encoding": "base64"})
		if shaField(t, out) != fileSHA256(t, p) {
			t.Fatalf("%v", out["sha256"])
		}
	})

	t.Run("empty", func(t *testing.T) {
		p := filepath.Join(dir, "empty.txt")
		writeRaw(t, p, nil)
		out := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p})
		const empty = "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"
		if shaField(t, out) != empty || out["eof"] != true {
			t.Fatalf("%+v", out)
		}
	})

	t.Run("partial", func(t *testing.T) {
		body := []byte("0123456789")
		p := filepath.Join(dir, "part.txt")
		writeRaw(t, p, body)
		cases := []struct {
			name string
			args map[string]any
		}{
			{"max_bytes stops short", map[string]any{"max_bytes": 4}},
			{"max_bytes equals size", map[string]any{"max_bytes": len(body)}},
			{"offset", map[string]any{"offset": 4}},
			{"line range", map[string]any{"line_start": 2}},
			{"line range capped", map[string]any{"line_start": 1, "max_lines": 1}},
		}
		two := filepath.Join(dir, "lines.txt")
		writeRaw(t, two, []byte("one\ntwo\n"))
		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				args := map[string]any{"path": p}
				if tc.name == "line range" || tc.name == "line range capped" {
					args["path"] = two
				}
				for k, v := range tc.args {
					args[k] = v
				}
				noSHAField(t, testutil.Call[map[string]any](t, cs, "fs_read", args))
			})
		}
		// A max_bytes past the end still reads the whole file from the start.
		whole := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p, "max_bytes": len(body) + 10})
		if shaField(t, whole) != fileSHA256(t, p) || whole["eof"] != true {
			t.Fatalf("larger max_bytes: %+v", whole)
		}
		fromStart := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": two, "line_start": 1})
		if shaField(t, fromStart) != fileSHA256(t, two) {
			t.Fatalf("line_start 1: %+v", fromStart)
		}
	})

	t.Run("max_bytes above the output limit", func(t *testing.T) {
		p := filepath.Join(dir, "short.txt")
		writeRaw(t, p, []byte("short\n"))
		// A max_bytes above the output limit is an error, not a read that reports a cut.
		if msg := testutil.CallErr(t, cs, "fs_read", map[string]any{"path": p, "max_bytes": 100000}); !strings.Contains(msg, "max_bytes must be at most 65536 (--max-output): 100000") {
			t.Fatalf("%q", msg)
		}
		// A file that fits is returned whole: the output limit cut nothing, so there is a hash.
		out := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": p, "max_bytes": 65536})
		if out["truncated"] == true || out["eof"] != true || shaField(t, out) != fileSHA256(t, p) {
			t.Fatalf("%+v", out)
		}
	})
}

func TestFsWriteExpectSHA256(t *testing.T) {
	cs := connect(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "f.txt")
	writeRaw(t, path, []byte("old\n"))
	sum := fileSHA256(t, path)
	if strings.ToUpper(sum) == sum {
		t.Fatal("sample digest has no a-f, so the case check would not run")
	}

	t.Run("match", func(t *testing.T) {
		out := testutil.Call[map[string]any](t, cs, "fs_write", map[string]any{
			"path": path, "content": "new\n", "expect_sha256": strings.ToUpper(sum),
		})
		if string(mustRead(t, path)) != "new\n" || shaField(t, out) != fileSHA256(t, path) {
			t.Fatalf("out %v file %q", out, mustRead(t, path))
		}
	})

	t.Run("atomic and charset", func(t *testing.T) {
		sum := fileSHA256(t, path)
		out := testutil.Call[map[string]any](t, cs, "fs_write", map[string]any{
			"path": path, "content": "atomic\n", "atomic": true, "expect_sha256": sum,
		})
		if string(mustRead(t, path)) != "atomic\n" || shaField(t, out) != fileSHA256(t, path) {
			t.Fatalf("atomic %v", out)
		}
		sum = fileSHA256(t, path)
		out = testutil.Call[map[string]any](t, cs, "fs_write", map[string]any{
			"path": path, "content": "日本語\n", "charset": "shift_jis", "expect_sha256": sum,
		})
		b := mustRead(t, path)
		if bytes.Equal(b, []byte("日本語\n")) || shaField(t, out) != fileSHA256(t, path) {
			t.Fatalf("shift_jis file %x sha %v", b, out["sha256"])
		}
		if !bytes.HasPrefix(b, []byte{0x93, 0xfa}) {
			t.Fatalf("shift_jis bytes %x", b)
		}
	})

	t.Run("mismatch keeps file", func(t *testing.T) {
		writeRaw(t, path, []byte("keep\n"))
		sum := fileSHA256(t, path)
		body, mt := snapFile(t, path)
		wrong := otherHash(sum)
		msg := testutil.CallErr(t, cs, "fs_write", map[string]any{
			"path": path, "content": "changed\n", "expect_sha256": wrong,
		})
		if msg != fmt.Sprintf("file changed: sha256 is %s, expected %s", sum, wrong) {
			t.Fatalf("error %q", msg)
		}
		sameFile(t, path, body, mt)
	})

	t.Run("append and offset", func(t *testing.T) {
		writeRaw(t, path, []byte("base\n"))
		sum := fileSHA256(t, path)
		body, mt := snapFile(t, path)
		wrong := otherHash(sum)
		for _, args := range []map[string]any{
			{"mode": "append", "content": "more\n"},
			{"offset": 0, "content": "ZZ"},
		} {
			args["path"] = path
			args["expect_sha256"] = wrong
			msg := testutil.CallErr(t, cs, "fs_write", args)
			if msg != fmt.Sprintf("file changed: sha256 is %s, expected %s", sum, wrong) {
				t.Fatalf("%v: %q", args, msg)
			}
			sameFile(t, path, body, mt)
		}
		app := testutil.Call[map[string]any](t, cs, "fs_write", map[string]any{
			"path": path, "content": "more\n", "mode": "append", "expect_sha256": sum,
		})
		noSHAField(t, app)
		if string(mustRead(t, path)) != "base\nmore\n" {
			t.Fatalf("append %q", mustRead(t, path))
		}
		sum = fileSHA256(t, path)
		off := testutil.Call[map[string]any](t, cs, "fs_write", map[string]any{
			"path": path, "content": "XY", "offset": 0, "expect_sha256": sum,
		})
		noSHAField(t, off)
		if string(mustRead(t, path)) != "XYse\nmore\n" {
			t.Fatalf("offset %q", mustRead(t, path))
		}
	})

	t.Run("create", func(t *testing.T) {
		writeRaw(t, path, []byte("stay\n"))
		sum := fileSHA256(t, path)
		body, mt := snapFile(t, path)
		plain := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": path, "content": "nope\n", "mode": "create"})
		with := testutil.CallErr(t, cs, "fs_write", map[string]any{
			"path": path, "content": "nope\n", "mode": "create", "expect_sha256": sum,
		})
		if plain != with || strings.Contains(with, "file changed") {
			t.Fatalf("create errors %q and %q", plain, with)
		}
		sameFile(t, path, body, mt)

		missing := filepath.Join(dir, "new.txt")
		msg := testutil.CallErr(t, cs, "fs_write", map[string]any{
			"path": missing, "content": "x\n", "mode": "create", "expect_sha256": sum,
		})
		if msg != "expect_sha256: file does not exist" {
			t.Fatalf("create missing: %q", msg)
		}
		absentPath(t, missing)
	})

	t.Run("missing and parents", func(t *testing.T) {
		missing := filepath.Join(dir, "absent.txt")
		msg := testutil.CallErr(t, cs, "fs_write", map[string]any{
			"path": missing, "content": "x\n", "expect_sha256": strings.Repeat("ab", 32),
		})
		if msg != "expect_sha256: file does not exist" {
			t.Fatalf("overwrite missing: %q", msg)
		}
		absentPath(t, missing)

		parent := filepath.Join(dir, "no-such-dir")
		nested := filepath.Join(parent, "a.txt")
		msg = testutil.CallErr(t, cs, "fs_write", map[string]any{
			"path": nested, "content": "x\n", "make_dirs": true, "expect_sha256": strings.Repeat("ab", 32),
		})
		if msg != "expect_sha256: file does not exist" {
			t.Fatalf("make_dirs: %q", msg)
		}
		absentPath(t, parent)
	})

	t.Run("bad format", func(t *testing.T) {
		writeRaw(t, path, []byte("fmt\n"))
		body, mt := snapFile(t, path)
		for _, bad := range []string{"abcd", strings.Repeat("a", 63), strings.Repeat("a", 65), strings.Repeat("g", 64)} {
			msg := testutil.CallErr(t, cs, "fs_write", map[string]any{
				"path": path, "content": "no\n", "expect_sha256": bad,
			})
			if msg != "expect_sha256: must be 64 hexadecimal characters" {
				t.Fatalf("%q: %q", bad, msg)
			}
		}
		sameFile(t, path, body, mt)
		ghost := filepath.Join(dir, "ghost.txt")
		msg := testutil.CallErr(t, cs, "fs_write", map[string]any{
			"path": ghost, "content": "no\n", "expect_sha256": "zz",
		})
		if msg != "expect_sha256: must be 64 hexadecimal characters" {
			t.Fatalf("missing+bad: %q", msg)
		}
		absentPath(t, ghost)
	})

	t.Run("omitted expect still returns sha256", func(t *testing.T) {
		p := filepath.Join(dir, "plain.txt")
		out := testutil.Call[map[string]any](t, cs, "fs_write", map[string]any{"path": p, "content": "plain\n"})
		if shaField(t, out) != fileSHA256(t, p) {
			t.Fatalf("%v", out)
		}
	})
}

func TestFsEditExpectSHA256(t *testing.T) {
	cs := connect(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "e.txt")

	t.Run("match dry_run and chain", func(t *testing.T) {
		writeRaw(t, path, []byte("alpha\n"))
		sum := fileSHA256(t, path)
		dry := testutil.Call[map[string]any](t, cs, "fs_edit", map[string]any{
			"path": path, "old_string": "alpha\n", "new_string": "beta\n",
			"dry_run": true, "expect_sha256": strings.ToUpper(sum),
		})
		if dry["dry_run"] != true {
			t.Fatalf("dry_run %+v", dry)
		}
		if string(mustRead(t, path)) != "alpha\n" {
			t.Fatalf("dry_run wrote %q", mustRead(t, path))
		}
		out := testutil.Call[map[string]any](t, cs, "fs_edit", map[string]any{
			"path": path, "old_string": "alpha\n", "new_string": "beta\n", "expect_sha256": sum,
		})
		if string(mustRead(t, path)) != "beta\n" || shaField(t, out) != fileSHA256(t, path) || shaField(t, dry) != shaField(t, out) {
			t.Fatalf("edit %+v dry %+v file %q", out, dry, mustRead(t, path))
		}
		next := testutil.Call[map[string]any](t, cs, "fs_edit", map[string]any{
			"path": path, "old_string": "beta\n", "new_string": "gamma\n", "expect_sha256": out["sha256"],
		})
		if string(mustRead(t, path)) != "gamma\n" || shaField(t, next) != fileSHA256(t, path) {
			t.Fatalf("chain %+v file %q", next, mustRead(t, path))
		}
	})

	t.Run("raw bytes including bom", func(t *testing.T) {
		raw := append([]byte{0xEF, 0xBB, 0xBF}, []byte("alpha\n")...)
		writeRaw(t, path, raw)
		out := testutil.Call[map[string]any](t, cs, "fs_edit", map[string]any{
			"path": path, "old_string": "alpha\n", "new_string": "beta\n", "expect_sha256": fileSHA256(t, path),
		})
		b := mustRead(t, path)
		if !bytes.HasPrefix(b, []byte{0xEF, 0xBB, 0xBF}) || !bytes.HasSuffix(b, []byte("beta\n")) || shaField(t, out) != fileSHA256(t, path) {
			t.Fatalf("file %x out %v", b, out["sha256"])
		}
	})

	t.Run("shift_jis", func(t *testing.T) {
		raw := []byte{0x93, 0xfa, 0x96, 0x7b, 0x8c, 0xea, '\n'}
		writeRaw(t, path, raw)
		out := testutil.Call[map[string]any](t, cs, "fs_edit", map[string]any{
			"path": path, "old_string": "日本語\n", "new_string": "英語\n",
			"charset": "shift_jis", "expect_sha256": fileSHA256(t, path),
		})
		b := mustRead(t, path)
		if bytes.Equal(b, []byte("英語\n")) || shaField(t, out) != fileSHA256(t, path) || !bytes.HasPrefix(b, []byte{0x89, 0x70}) {
			t.Fatalf("file %x out %v", b, out["sha256"])
		}
	})

	t.Run("mismatch", func(t *testing.T) {
		writeRaw(t, path, []byte("same\n"))
		sum := fileSHA256(t, path)
		wrong := otherHash(sum)
		for _, dry := range []bool{false, true} {
			body, mt := snapFile(t, path)
			msg := testutil.CallErr(t, cs, "fs_edit", map[string]any{
				"path": path, "old_string": "same\n", "new_string": "other\n",
				"dry_run": dry, "expect_sha256": wrong,
			})
			if msg != fmt.Sprintf("file changed: sha256 is %s, expected %s", sum, wrong) {
				t.Fatalf("dry_run %v: %q", dry, msg)
			}
			sameFile(t, path, body, mt)
		}
	})

	t.Run("missing", func(t *testing.T) {
		missing := filepath.Join(dir, "nope.txt")
		msg := testutil.CallErr(t, cs, "fs_edit", map[string]any{
			"path": missing, "old_string": "a", "new_string": "b", "expect_sha256": strings.Repeat("ab", 32),
		})
		if msg != "expect_sha256: file does not exist" {
			t.Fatalf("%q", msg)
		}
		absentPath(t, missing)
	})

	t.Run("bad format", func(t *testing.T) {
		writeRaw(t, path, []byte("same\n"))
		body, mt := snapFile(t, path)
		msg := testutil.CallErr(t, cs, "fs_edit", map[string]any{
			"path": path, "old_string": "same\n", "new_string": "other\n", "expect_sha256": "not-a-hash",
		})
		if msg != "expect_sha256: must be 64 hexadecimal characters" {
			t.Fatalf("%q", msg)
		}
		sameFile(t, path, body, mt)
	})

	t.Run("read hash then edit", func(t *testing.T) {
		writeRaw(t, path, []byte("one\n"))
		read := testutil.Call[map[string]any](t, cs, "fs_read", map[string]any{"path": path})
		testutil.Call[map[string]any](t, cs, "fs_edit", map[string]any{
			"path": path, "old_string": "one\n", "new_string": "two\n", "expect_sha256": read["sha256"],
		})
		if string(mustRead(t, path)) != "two\n" {
			t.Fatalf("%q", mustRead(t, path))
		}
	})
}

func TestExpectSHA256SkipsConfirmation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "f.txt")
	writeRaw(t, path, []byte("v1\n"))
	var asked atomic.Int32
	cs := connectWith(t, policy.Options{Confirm: "destructive"}, &mcp.ClientOptions{
		ElicitationHandler: func(context.Context, *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			asked.Add(1)
			return &mcp.ElicitResult{Action: "accept", Content: map[string]any{"approve": true}}, nil
		},
	})

	sum := fileSHA256(t, path)
	wrong := otherHash(sum)
	msg := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": path, "content": "v2\n", "expect_sha256": wrong})
	if msg != fmt.Sprintf("file changed: sha256 is %s, expected %s", sum, wrong) {
		t.Fatalf("write mismatch: %q", msg)
	}
	if asked.Load() != 0 {
		t.Fatalf("mismatch asked %d times", asked.Load())
	}
	if string(mustRead(t, path)) != "v1\n" {
		t.Fatalf("content %q", mustRead(t, path))
	}

	out := testutil.Call[map[string]any](t, cs, "fs_write", map[string]any{
		"path": path, "content": "v2\n", "expect_sha256": sum,
	})
	if asked.Load() != 1 || shaField(t, out) != fileSHA256(t, path) || string(mustRead(t, path)) != "v2\n" {
		t.Fatalf("asked %d out %v file %q", asked.Load(), out, mustRead(t, path))
	}

	now := fileSHA256(t, path)
	bad := otherHash(now)
	msg = testutil.CallErr(t, cs, "fs_edit", map[string]any{
		"path": path, "old_string": "v2\n", "new_string": "v3\n", "dry_run": true, "expect_sha256": bad,
	})
	if msg != fmt.Sprintf("file changed: sha256 is %s, expected %s", now, bad) {
		t.Fatalf("edit mismatch: %q", msg)
	}
	if asked.Load() != 1 || string(mustRead(t, path)) != "v2\n" {
		t.Fatalf("asked %d file %q", asked.Load(), mustRead(t, path))
	}

	testutil.Call[map[string]any](t, cs, "fs_edit", map[string]any{
		"path": path, "old_string": "v2\n", "new_string": "v3\n", "expect_sha256": now,
	})
	if asked.Load() != 2 || string(mustRead(t, path)) != "v3\n" {
		t.Fatalf("asked %d file %q", asked.Load(), mustRead(t, path))
	}
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
