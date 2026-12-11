package server

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	"github.com/hondarer/backscratcher-mcp/internal/tools"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// Probe the OS independently so an unexpected tool failure cannot pass as a missing privilege.
func symlinkPrivilegeMissing(t *testing.T) bool {
	t.Helper()
	if runtime.GOOS != "windows" {
		return false
	}
	err := os.Symlink("target", filepath.Join(t.TempDir(), "probe"))
	if errors.Is(err, syscall.Errno(1314)) { // ERROR_PRIVILEGE_NOT_HELD
		return true
	}
	if err != nil {
		t.Fatal(err)
	}
	return false
}

func TestFsSymlink(t *testing.T) {
	dir := t.TempDir()
	cs := connectWith(t, policy.Options{AllowPaths: []string{dir}}, nil)
	link := filepath.Join(dir, "link")
	args := map[string]any{"path": link, "target": "../outside/file"}
	if symlinkPrivilegeMissing(t) {
		msg := testutil.CallErr(t, cs, "fs_symlink", args)
		if !strings.Contains(msg, "administrator") || !strings.Contains(msg, "Developer Mode") {
			t.Errorf("missing Windows privilege guidance: %s", msg)
		}
		return
	}

	// A target outside the allowed tree is just link text. Writing through it is checked.
	out := testutil.Call[tools.FsSymlinkOutput](t, cs, "fs_symlink", args)
	want := filepath.FromSlash("../outside/file")
	if out.Path != link || out.Target != want || out.Replaced {
		t.Fatalf("created: %+v", out)
	}
	if got, err := os.Readlink(link); err != nil || got != want {
		t.Fatalf("readlink = %q, %v, want %q", got, err, want)
	}
	if msg := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": link, "content": "x"}); !strings.HasPrefix(msg, "policy:") {
		t.Errorf("write through link: %s", msg)
	}

	cs = connect(t)
	args["target"] = "new"
	testutil.CallErr(t, cs, "fs_symlink", args)
	args["overwrite"] = true
	out = testutil.Call[tools.FsSymlinkOutput](t, cs, "fs_symlink", args)
	if got, err := os.Readlink(link); err != nil || got != "new" || !out.Replaced {
		t.Fatalf("replace dangling link: %+v, readlink = %q, %v", out, got, err)
	}

	file := filepath.Join(dir, "file")
	if err := os.WriteFile(file, []byte("keep"), 0o600); err != nil {
		t.Fatal(err)
	}
	args = map[string]any{"path": file, "target": "."}
	testutil.CallErr(t, cs, "fs_symlink", args)
	if b, err := os.ReadFile(file); err != nil || string(b) != "keep" {
		t.Fatalf("file after refusal: %q, %v", b, err)
	}
	args["overwrite"] = true
	out = testutil.Call[tools.FsSymlinkOutput](t, cs, "fs_symlink", args)
	if got, err := os.Readlink(file); err != nil || got != "." || !out.Replaced {
		t.Fatalf("replace file: %+v, readlink = %q, %v", out, got, err)
	}
	args["target"] = "new"
	out = testutil.Call[tools.FsSymlinkOutput](t, cs, "fs_symlink", args)
	if got, err := os.Readlink(file); err != nil || got != "new" || !out.Replaced {
		t.Fatalf("replace directory link: %+v, readlink = %q, %v", out, got, err)
	}
}

func TestFsSymlinkDirectories(t *testing.T) {
	cs := connect(t)
	dir := t.TempDir()
	for _, overwrite := range []bool{false, true} {
		testutil.CallErr(t, cs, "fs_symlink", map[string]any{"path": dir, "target": "target", "overwrite": overwrite})
		if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
			t.Fatalf("directory replaced with overwrite=%v: %v", overwrite, err)
		}
	}
	parent := filepath.Join(dir, "missing")
	testutil.CallErr(t, cs, "fs_symlink", map[string]any{"path": filepath.Join(parent, "link"), "target": "target"})
	if _, err := os.Lstat(parent); !errors.Is(err, os.ErrNotExist) {
		t.Errorf("missing parent: %v", err)
	}
}

func TestFsManifestLinks(t *testing.T) {
	if symlinkPrivilegeMissing(t) {
		t.Skip("creating symbolic links requires administrator privileges or Windows Developer Mode")
	}
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "a"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "a", "file"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	links := []wire.ManifestLink{
		{Path: "a/dangling", Target: "../missing/file"},
		{Path: "alias", Target: "a"},
		{Path: "last", Target: "a/file"},
	}
	for _, link := range links {
		if err := os.Symlink(filepath.FromSlash(link.Target), filepath.Join(root, link.Path)); err != nil {
			t.Fatal(err)
		}
	}
	cs := connect(t)
	args := map[string]any{"path": root, "exclude_dirs": []string{"alias"}}
	out := testutil.Call[wire.FsManifestOutput](t, cs, "fs_manifest", args)
	if !slices.Equal(out.Links, links) || len(out.Files) != 1 || !slices.Equal(out.Dirs, []string{"a"}) || out.Skipped != 0 {
		t.Fatalf("manifest: %+v", out)
	}

	// Each page must contain exactly the next entry in walk order, across all three arrays.
	args["max_files"] = 1
	want := []string{"a", "a/dangling", "a/file", "alias", "last"}
	var got []wire.ManifestLink
	for offset, path := range want {
		args["offset"] = offset
		out := testutil.Call[wire.FsManifestOutput](t, cs, "fs_manifest", args)
		paths := out.Dirs
		for _, f := range out.Files {
			paths = append(paths, f.Path)
		}
		for _, link := range out.Links {
			paths = append(paths, link.Path)
		}
		got = append(got, out.Links...)
		more := offset+1 < len(want)
		if !slices.Equal(paths, []string{path}) || out.Truncated != more || (more && out.NextOffset != offset+1) {
			t.Fatalf("offset %d, want %q: %+v", offset, path, out)
		}
	}
	if !slices.Equal(got, links) {
		t.Errorf("paged links = %+v, want %+v", got, links)
	}

	out = testutil.Call[wire.FsManifestOutput](t, cs, "fs_manifest", map[string]any{"path": root, "include": "**/*", "max_files": 1})
	if out.Links == nil || len(out.Links) != 0 || len(out.Files) != 1 || out.Truncated {
		t.Errorf("include: %+v", out)
	}
}
