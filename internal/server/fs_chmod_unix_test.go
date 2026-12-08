//go:build !windows

package server

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

type fsChmodOut struct {
	Path string `json:"path"`
	Mode string `json:"mode"`
}

func TestFsChmod(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "run.sh")
	body := []byte("echo ok\n")
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	before, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	cs := connect(t)
	got := testutil.Call[fsChmodOut](t, cs, "fs_chmod", map[string]any{"path": path, "perm": "0755"})
	after, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	abs, err := filepath.Abs(path)
	if err != nil {
		t.Fatal(err)
	}
	if got.Path != abs || got.Mode != after.Mode().String() || after.Mode().Perm() != 0o755 {
		t.Fatalf("chmod %+v mode %s perm %#o", got, after.Mode(), after.Mode().Perm())
	}
	if !before.ModTime().Equal(after.ModTime()) {
		t.Fatalf("mtime changed from %s to %s", before.ModTime(), after.ModTime())
	}
	if b, err := os.ReadFile(path); err != nil || string(b) != string(body) {
		t.Fatalf("content %q %v", b, err)
	}

	t.Run("directory", func(t *testing.T) {
		sub := filepath.Join(dir, "sub")
		if err := os.Mkdir(sub, 0o755); err != nil {
			t.Fatal(err)
		}
		out := testutil.Call[fsChmodOut](t, cs, "fs_chmod", map[string]any{"path": sub, "perm": "0700"})
		info, err := os.Stat(sub)
		if err != nil {
			t.Fatal(err)
		}
		if !info.IsDir() || info.Mode().Perm() != 0o700 || out.Mode != info.Mode().String() {
			t.Fatalf("dir %+v mode %s", out, info.Mode())
		}
	})

	t.Run("symlink changes the target", func(t *testing.T) {
		target := filepath.Join(dir, "target.txt")
		if err := os.WriteFile(target, []byte("z"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chmod(target, 0o644); err != nil {
			t.Fatal(err)
		}
		link := filepath.Join(dir, "link.txt")
		if err := os.Symlink(target, link); err != nil {
			t.Fatal(err)
		}
		out := testutil.Call[fsChmodOut](t, cs, "fs_chmod", map[string]any{"path": link, "perm": "0755"})
		info, err := os.Stat(target)
		if err != nil {
			t.Fatal(err)
		}
		linkAbs, err := filepath.Abs(link)
		if err != nil {
			t.Fatal(err)
		}
		linfo, err := os.Lstat(link)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o755 || out.Path != linkAbs || out.Mode != info.Mode().String() || linfo.Mode()&os.ModeSymlink == 0 {
			t.Fatalf("symlink out %+v target %s link %s", out, info.Mode(), linfo.Mode())
		}
	})

	t.Run("missing", func(t *testing.T) {
		msg := testutil.CallErr(t, cs, "fs_chmod", map[string]any{"path": filepath.Join(dir, "missing"), "perm": "0755"})
		if msg == "" {
			t.Fatal("missing path succeeded")
		}
		dangling := filepath.Join(dir, "dangling")
		if err := os.Symlink(filepath.Join(dir, "no-such-target"), dangling); err != nil {
			t.Fatal(err)
		}
		if msg := testutil.CallErr(t, cs, "fs_chmod", map[string]any{"path": dangling, "perm": "0755"}); msg == "" {
			t.Fatal("dangling symlink succeeded")
		}
	})

	t.Run("bad perm", func(t *testing.T) {
		for _, perm := range []string{"xyz", "8", ""} {
			msg := testutil.CallErr(t, cs, "fs_chmod", map[string]any{"path": path, "perm": perm})
			if !strings.Contains(msg, "invalid perm") {
				t.Errorf("perm %q: %q", perm, msg)
			}
		}
	})
}

func TestFsChmodPolicy(t *testing.T) {
	if names := testutil.ToolSet(t, connectWith(t, policy.Options{ReadOnly: true}, nil)); names["fs_chmod"] {
		t.Fatal("fs_chmod is published in read-only mode")
	}
	if names := testutil.ToolSet(t, connectWith(t, policy.Options{Tools: "search"}, nil)); names["fs_chmod"] {
		t.Fatal("fs_chmod is published for --tools search")
	}
	names := testutil.ToolSet(t, connectWith(t, policy.Options{Tools: "files"}, nil))
	if !names["fs_chmod"] || names["exec_run"] {
		t.Fatalf("files group: fs_chmod %v exec_run %v", names["fs_chmod"], names["exec_run"])
	}

	dir := t.TempDir()
	inside := filepath.Join(dir, "in")
	outside := filepath.Join(dir, "out.txt")
	if err := os.Mkdir(inside, 0o755); err != nil {
		t.Fatal(err)
	}
	inFile := filepath.Join(inside, "a.txt")
	if err := os.WriteFile(inFile, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(outside, []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(outside, 0o644); err != nil {
		t.Fatal(err)
	}
	cs := connectWith(t, policy.Options{AllowPaths: []string{inside}}, nil)
	testutil.Call[fsChmodOut](t, cs, "fs_chmod", map[string]any{"path": inFile, "perm": "0600"})
	if msg := testutil.CallErr(t, cs, "fs_chmod", map[string]any{"path": outside, "perm": "0600"}); !strings.HasPrefix(msg, "policy:") {
		t.Fatalf("allow-path: %q", msg)
	}
	if info, err := os.Stat(outside); err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("outside mode changed: %v %v", info, err)
	}

	path := filepath.Join(dir, "confirm.txt")
	if err := os.WriteFile(path, []byte("c"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, 0o644); err != nil {
		t.Fatal(err)
	}
	var asked atomic.Int32
	confirmed := connectWith(t, policy.Options{Confirm: "destructive"}, &mcp.ClientOptions{
		ElicitationHandler: func(_ context.Context, req *mcp.ElicitRequest) (*mcp.ElicitResult, error) {
			asked.Add(1)
			if !strings.Contains(req.Params.Message, "fs_chmod") {
				t.Errorf("message = %q", req.Params.Message)
			}
			return &mcp.ElicitResult{Action: "decline"}, nil
		},
	})
	msg := testutil.CallErr(t, confirmed, "fs_chmod", map[string]any{"path": path, "perm": "0755"})
	if !strings.Contains(msg, "did not allow") || asked.Load() != 1 {
		t.Fatalf("decline: %q asked %d", msg, asked.Load())
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("declined call changed the mode: %v %v", info, err)
	}

	noAsk := connectWith(t, policy.Options{Confirm: "destructive"}, nil)
	msg = testutil.CallErr(t, noAsk, "fs_chmod", map[string]any{"path": path, "perm": "0755"})
	if !strings.Contains(msg, "requires confirmation") {
		t.Fatalf("no elicitation: %q", msg)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o644 {
		t.Fatalf("unconfirmed call changed the mode: %v %v", info, err)
	}
}
