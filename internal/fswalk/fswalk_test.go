package fswalk_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/fswalk"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestWalkFollowsLinkedRoot(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "releases", "42")
	os.MkdirAll(filepath.Join(target, "lib"), 0o755)
	os.WriteFile(filepath.Join(target, "app.js"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(target, "lib", "a.js"), []byte("x"), 0o644)
	other := filepath.Join(dir, "other")
	os.MkdirAll(other, 0o755)
	os.WriteFile(filepath.Join(other, "hidden.js"), []byte("x"), 0o644)
	testutil.LinkDir(t, other, filepath.Join(target, "nested")) // below the root: not followed
	root := filepath.Join(dir, "current")
	testutil.LinkDir(t, target, root)

	var got []string
	var rootName string
	err := fswalk.Walk(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if p == root {
			rootName = d.Name()
		}
		got = append(got, p)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{root, filepath.Join(root, "app.js"), filepath.Join(root, "lib"), filepath.Join(root, "lib", "a.js"), filepath.Join(root, "nested")}
	if !slices.Equal(got, want) {
		t.Fatalf("got %q, want %q", got, want)
	}
	if rootName != "current" {
		t.Fatalf("root entry name %q", rootName)
	}
}

// A root that is a plain directory or a file walks as filepath.WalkDir does.
func TestWalkPlainRoot(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "a.txt")
	os.WriteFile(file, []byte("x"), 0o644)
	for _, root := range []string{dir, file} {
		var got, want []string
		fswalk.Walk(root, func(p string, _ fs.DirEntry, _ error) error { got = append(got, p); return nil })
		filepath.WalkDir(root, func(p string, _ fs.DirEntry, _ error) error { want = append(want, p); return nil })
		if !slices.Equal(got, want) {
			t.Errorf("%s: got %q, want %q", root, got, want)
		}
	}
}
