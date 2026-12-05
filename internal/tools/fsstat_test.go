package tools

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// fs_stat reports a missing path as exists false only with missing_ok; with follow, a link that
// points to nothing is missing too, and its link_target is still returned.
func TestFsStatMissingOK(t *testing.T) {
	d := &Deps{}
	dir := t.TempDir()
	file := filepath.Join(dir, "f")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(dir, "none")

	if _, _, err := d.fsStat(t.Context(), nil, FsStatInput{Path: missing}); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("missing without missing_ok: %v", err)
	}
	_, out, err := d.fsStat(t.Context(), nil, FsStatInput{Path: missing, MissingOK: true})
	if err != nil || out.Exists || out.Entry != nil || out.Path == "" {
		t.Fatalf("missing with missing_ok: %+v, %v", out, err)
	}
	_, out, err = d.fsStat(t.Context(), nil, FsStatInput{Path: file, MissingOK: true})
	if err != nil || !out.Exists || out.Entry == nil || out.Entry.Type != "file" {
		t.Fatalf("existing file: %+v, %v", out, err)
	}

	if runtime.GOOS == "windows" {
		return // creating a symbolic link needs a privilege on Windows
	}
	link := filepath.Join(dir, "dangling")
	if err := os.Symlink(missing, link); err != nil {
		t.Fatal(err)
	}
	_, out, err = d.fsStat(t.Context(), nil, FsStatInput{Path: link, MissingOK: true})
	if err != nil || !out.Exists || out.Entry.Type != "symlink" {
		t.Fatalf("dangling link without follow: %+v, %v", out, err)
	}
	_, out, err = d.fsStat(t.Context(), nil, FsStatInput{Path: link, Follow: true, MissingOK: true})
	if err != nil || out.Exists || out.LinkTarget != missing {
		t.Fatalf("dangling link with follow: %+v, %v", out, err)
	}
	if _, _, err := d.fsStat(t.Context(), nil, FsStatInput{Path: link, Follow: true}); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("dangling link with follow, without missing_ok: %v", err)
	}
}
