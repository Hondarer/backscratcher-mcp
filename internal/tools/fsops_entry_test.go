package tools

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// entryDirLink creates a link to the directory target; kind is "symlink" or, on Windows, "junction".
func entryDirLink(t *testing.T, kind, target, link string) {
	t.Helper()
	if kind == "junction" {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Fatalf("mklink /J: %v: %s", err, out)
		}
		return
	}
	err := os.Symlink(target, link)
	if runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(1314)) {
		t.Skipf("creating symbolic links requires administrator privileges or Windows Developer Mode: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
}

// entryWorld is a policy that allows only www, with etc/x -> www/y (a link outside pointing inside)
// and www/out -> etc (a link inside pointing outside).
type entryWorld struct {
	www, etc string
	d        *Deps
}

func newEntryWorld(t *testing.T, kind string) entryWorld {
	t.Helper()
	base := t.TempDir()
	w := entryWorld{www: filepath.Join(base, "www"), etc: filepath.Join(base, "etc")}
	for _, dir := range []string{filepath.Join(w.www, "y"), w.etc} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	mustWrite(t, filepath.Join(w.etc, "keep"), "keep")
	entryDirLink(t, kind, filepath.Join(w.www, "y"), filepath.Join(w.etc, "x"))
	entryDirLink(t, kind, w.etc, filepath.Join(w.www, "out"))
	pol, err := policy.New(policy.Options{AllowPaths: []string{w.www}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	w.d = &Deps{Cfg: config.Default(), Policy: pol}
	return w
}

func (w entryWorld) linkStays(t *testing.T, path string) {
	t.Helper()
	if fi, err := os.Lstat(path); err != nil || fi.Mode().IsRegular() {
		t.Errorf("%s did not stay a link: %v %v", path, fi, err)
	}
}

func (w entryWorld) etcIntact(t *testing.T) {
	t.Helper()
	if got := readFile(t, filepath.Join(w.etc, "keep")); got != "keep" {
		t.Errorf("etc/keep = %q", got)
	}
	if ents, _ := os.ReadDir(w.etc); len(ents) != 2 {
		t.Errorf("etc has %d entries, want keep and x", len(ents))
	}
}

func forEachLinkKind(t *testing.T, fn func(t *testing.T, kind string)) {
	kinds := []string{"symlink"}
	if runtime.GOOS == "windows" {
		kinds = append(kinds, "junction")
	}
	for _, k := range kinds {
		t.Run(k, func(t *testing.T) { fn(t, k) })
	}
}

// The tools that change an entry itself judge a link by the directory holding it, not by its target.
func TestFsEntryPolicy(t *testing.T) {
	ctx := context.Background()
	forEachLinkKind(t, func(t *testing.T, kind string) {
		t.Run("remove outside link is denied", func(t *testing.T) {
			w := newEntryWorld(t, kind)
			in := FsRemoveInput{Path: filepath.Join(w.etc, "x")}
			if err := w.d.checkPolicy(in); err == nil {
				t.Fatal("allowed")
			}
			w.linkStays(t, in.Path)
		})
		t.Run("remove inside link to outside removes only the link", func(t *testing.T) {
			w := newEntryWorld(t, kind)
			in := FsRemoveInput{Path: filepath.Join(w.www, "out")}
			if err := w.d.checkPolicy(in); err != nil {
				t.Fatal(err)
			}
			if _, _, err := w.d.fsRemove(ctx, nil, in); err != nil {
				t.Fatal(err)
			}
			if _, err := os.Lstat(in.Path); err == nil {
				t.Error("link still exists")
			}
			w.etcIntact(t)
		})
		t.Run("symlink overwrite on outside link is denied", func(t *testing.T) {
			w := newEntryWorld(t, kind)
			in := FsSymlinkInput{Path: filepath.Join(w.etc, "x"), Target: "elsewhere", Overwrite: true}
			if err := w.d.checkPolicy(in); err == nil {
				t.Fatal("allowed")
			}
			w.linkStays(t, in.Path)
		})
		t.Run("move from outside link is denied", func(t *testing.T) {
			w := newEntryWorld(t, kind)
			in := FsMoveInput{Source: filepath.Join(w.etc, "x"), Destination: filepath.Join(w.www, "z")}
			if err := w.d.checkPolicy(in); err == nil {
				t.Fatal("allowed")
			}
			w.linkStays(t, in.Source)
		})
		t.Run("move onto outside link is denied", func(t *testing.T) {
			w := newEntryWorld(t, kind)
			mustWrite(t, filepath.Join(w.www, "src"), "s")
			in := FsMoveInput{Source: filepath.Join(w.www, "src"), Destination: filepath.Join(w.etc, "x"), Overwrite: true}
			if err := w.d.checkPolicy(in); err == nil {
				t.Fatal("allowed")
			}
			w.linkStays(t, in.Destination)
		})
		t.Run("copy overwrite onto outside link is denied", func(t *testing.T) {
			w := newEntryWorld(t, kind)
			mustWrite(t, filepath.Join(w.www, "src"), "s")
			in := FsCopyInput{Source: filepath.Join(w.www, "src"), Destination: filepath.Join(w.etc, "x"), Overwrite: true}
			if err := w.d.checkPolicy(in); err == nil {
				t.Fatal("allowed")
			}
			w.linkStays(t, in.Destination)
		})
		t.Run("copy overwrite onto inside link replaces the link", func(t *testing.T) {
			w := newEntryWorld(t, kind)
			mustWrite(t, filepath.Join(w.www, "src"), "s")
			in := FsCopyInput{Source: filepath.Join(w.www, "src"), Destination: filepath.Join(w.www, "out"), Overwrite: true}
			if err := w.d.checkPolicy(in); err != nil {
				t.Fatal(err)
			}
			if runtime.GOOS == "windows" {
				// The policy allows it; Windows itself refuses to rename a file over a link to a
				// directory (symbolic link or junction), so the copy is a different case there.
				return
			}
			if _, _, err := w.d.fsCopy(ctx, nil, in); err != nil {
				t.Fatal(err)
			}
			if fi, err := os.Lstat(in.Destination); err != nil || !fi.Mode().IsRegular() {
				t.Errorf("destination is not a regular file: %v %v", fi, err)
			}
			if got := readFile(t, in.Destination); got != "s" {
				t.Errorf("destination = %q", got)
			}
			w.etcIntact(t)
		})
		t.Run("write through an inside link to outside is denied", func(t *testing.T) {
			w := newEntryWorld(t, kind)
			in := FsWriteInput{Path: filepath.Join(w.www, "out", "f"), Content: "x"}
			if err := w.d.checkPolicy(in); err == nil {
				t.Fatal("allowed")
			}
			if _, err := os.Lstat(filepath.Join(w.etc, "f")); err == nil {
				t.Error("file was created outside")
			}
		})
	})
}

// A file saved by net_request_http replaces the entry by rename, so it is judged as an entry.
func TestNetRequestHTTPSaveToIsAnEntry(t *testing.T) {
	forEachLinkKind(t, func(t *testing.T, kind string) {
		w := newEntryWorld(t, kind)
		if err := w.d.checkPolicy(NetRequestHTTPInput{SaveTo: filepath.Join(w.etc, "x")}); err == nil {
			t.Error("save over an outside link was allowed")
		}
		if err := w.d.checkPolicy(NetRequestHTTPInput{SaveTo: filepath.Join(w.www, "out")}); err != nil {
			t.Errorf("save over an inside link: %v", err)
		}
	})
}
