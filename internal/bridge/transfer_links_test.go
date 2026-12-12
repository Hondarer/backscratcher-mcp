package bridge

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

func makeTransferLink(t *testing.T, root, name, target string) {
	t.Helper()
	err := os.Symlink(filepath.FromSlash(target), filepath.Join(root, filepath.FromSlash(name)))
	if runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(1314)) {
		t.Skipf("creating symbolic links requires administrator privileges or Windows Developer Mode: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func wantTransferLink(t *testing.T, root, name, target string) {
	t.Helper()
	got, err := os.Readlink(filepath.Join(root, filepath.FromSlash(name)))
	if err != nil || filepath.ToSlash(got) != target {
		t.Errorf("readlink %s = %q, %v, want %q", name, got, err, target)
	}
}

func wantTransferRow(t *testing.T, out TransferOutput, name, target, result string) FileResult {
	t.Helper()
	for _, r := range out.Files {
		if r.Path != name {
			continue
		}
		if r.LinkTarget != target || r.Result != result || (target != "" && r.Bytes != 0) {
			t.Errorf("row %+v, want target %q and result %q", r, target, result)
		}
		if (result == "exists" || result == "error" || result == "skipped") && r.Error == "" {
			t.Errorf("missing reason: %+v", r)
		}
		return r
	}
	t.Fatalf("missing %s in %+v", name, out.Files)
	return FileResult{}
}

func TestTransferLinks(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src := t.TempDir()
		dst := filepath.Join(t.TempDir(), "dst")
		mkdirs(t, src, "links")
		writeFiles(t, src, "sub/file")
		makeTransferLink(t, src, "alias", "sub")
		makeTransferLink(t, src, "links/relative", "../sub/file")
		makeTransferLink(t, src, "links/outside", "../../other")
		makeTransferLink(t, src, "absolute", filepath.Join(src, "sub"))
		makeTransferLink(t, src, "excluded.pyc", "sub/file")
		in := dirsInput(pull, src, dst)
		l, tr := newLink(t, func(_ *link, _ context.Context, name string, _ map[string]any) (mcp.Result, error) {
			switch name {
			case "fs_symlink":
				if _, err := os.Stat(filepath.Join(dst, "sub", "file")); err != nil {
					t.Errorf("link before file: %v", err)
				}
			case "fs_read":
				if _, err := os.Lstat(filepath.Join(dst, "alias")); !os.IsNotExist(err) {
					t.Errorf("alias already present during file transfer: %v", err)
				}
			}
			return nil, nil
		})
		in.DryRun = true
		out := transferDirs(t, tr, pull, in)
		if out.Transferred != 3 || out.Failed != 0 || out.Bytes != 0 || out.Dirs != 1 || len(out.Files) != 5 {
			t.Fatalf("dry_run: %+v", out)
		}
		wantTransferRow(t, out, "alias", "sub", "would-send")
		wantTransferRow(t, out, "links/relative", "../sub/file", "would-send")
		if _, err := os.Lstat(dst); !os.IsNotExist(err) || l.count("fs_symlink") != 0 {
			t.Fatalf("dry_run changed the destination: %v", err)
		}

		in.DryRun = false
		out = transferDirs(t, tr, pull, in)
		if out.Transferred != 3 || out.Failed != 0 || out.Bytes != int64(len("sub/file")) || out.Dirs != 1 || len(out.Files) != 5 {
			t.Fatalf("transfer: %+v", out)
		}
		wantTransferRow(t, out, "sub/file", "", "sent")
		for name, target := range map[string]string{"alias": "sub", "links/relative": "../sub/file"} {
			wantTransferRow(t, out, name, target, "sent")
			wantTransferLink(t, dst, name, target)
		}
		if !pull && l.count("fs_symlink") != 2 {
			t.Errorf("calls: %v", l.calls)
		}
		wantContents(t, filepath.Join(dst, "alias", "file"), []byte("sub/file"))
		if r := wantTransferRow(t, out, "absolute", filepath.ToSlash(filepath.Join(src, "sub")), "skipped"); r.Error != "link target is absolute" {
			t.Errorf("absolute: %+v", r)
		}
		if r := wantTransferRow(t, out, "links/outside", "../../other", "skipped"); r.Error != "link target is outside the source root" {
			t.Errorf("outside: %+v", r)
		}
		for _, name := range []string{"absolute", "links/outside", "excluded.pyc"} {
			if _, err := os.Lstat(filepath.Join(dst, name)); !os.IsNotExist(err) {
				t.Errorf("%s was transferred: %v", name, err)
			}
		}
	})
}

func TestTransferLinkConflicts(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := t.TempDir(), t.TempDir()
		for _, name := range []string{"same", "different", "file", "dir"} {
			makeTransferLink(t, src, name, "missing")
		}
		makeTransferLink(t, dst, "same", "missing")
		makeTransferLink(t, dst, "different", "other")
		writeFiles(t, dst, "file", "dir/keep")
		// Even identical contents behind a link do not make a regular file unchanged.
		writeFiles(t, src, "equal", "dangling", "directory-link")
		if err := os.WriteFile(filepath.Join(dst, "original"), []byte("equal"), 0o644); err != nil {
			t.Fatal(err)
		}
		files := map[string]string{"equal": "original", "dangling": "absent", "directory-link": "dir"}
		for name, target := range files {
			makeTransferLink(t, dst, name, target)
		}
		_, tr := newLink(t, nil)
		in := dirsInput(pull, src, dst)
		for _, tc := range []struct {
			overwrite, dryRun   bool
			result              string
			transferred, failed int
		}{
			{false, false, "exists", 0, 6},
			{true, true, "would-send", 5, 1},
			{true, false, "sent", 5, 1},
		} {
			in.Overwrite, in.DryRun = tc.overwrite, tc.dryRun
			out := transferDirs(t, tr, pull, in)
			if out.Transferred != tc.transferred || out.Unchanged != 1 || out.Failed != tc.failed || len(out.Files) != 7 {
				t.Fatalf("overwrite=%v dry_run=%v: %+v", in.Overwrite, in.DryRun, out)
			}
			wantTransferRow(t, out, "same", "missing", "unchanged")
			wantTransferRow(t, out, "dir", "missing", "error")
			wantContents(t, filepath.Join(dst, "dir", "keep"), []byte("dir/keep"))
			wantTransferRow(t, out, "different", "missing", tc.result)
			wantTransferRow(t, out, "file", "missing", tc.result)
			if tc.result == "sent" {
				wantTransferLink(t, dst, "different", "missing")
				wantTransferLink(t, dst, "file", "missing")
			} else {
				wantTransferLink(t, dst, "different", "other")
				wantContents(t, filepath.Join(dst, "file"), []byte("file"))
			}
			for name, target := range files {
				wantTransferRow(t, out, name, "", tc.result)
				if tc.result == "sent" {
					if fi, err := os.Lstat(filepath.Join(dst, name)); err != nil || !fi.Mode().IsRegular() {
						t.Errorf("%s is not a regular file: %v", name, err)
					}
					wantContents(t, filepath.Join(dst, name), []byte(name))
				} else {
					wantTransferLink(t, dst, name, target)
				}
			}
			wantContents(t, filepath.Join(dst, "original"), []byte("equal"))
		}
	})
}

// A link in the destination is replaced as an entry: it is judged by the directory that holds it,
// so a link inside the allowed directory that points outside is replaced and its target is untouched.
func TestTransferLinkReplacesLinkToOutside(t *testing.T) {
	dirsCase(t, func(t *testing.T, pull bool) {
		src, dst := t.TempDir(), t.TempDir()
		writeFiles(t, src, "file")
		makeTransferLink(t, src, "replaced", "file")
		outside := t.TempDir()
		makeTransferLink(t, dst, "replaced", outside)
		in := dirsInput(pull, src, dst)
		name := "transfer_push"
		remote := policy.Options{AllowPaths: []string{dst}}
		var opt Options
		if pull {
			name = "transfer_pull"
			remote = policy.Options{}
			opt.TransferAllowPaths = []string{dst}
		}
		cs := connectBridge(t, remote, opt, nil)
		out := testutil.Call[TransferOutput](t, cs, name, map[string]any{
			"local_path": in.LocalPath, "remote_path": in.RemotePath, "overwrite": true,
		})
		if out.Transferred != 2 || out.Failed != 0 {
			t.Fatalf("transfer: %+v", out)
		}
		wantTransferRow(t, out, "replaced", "file", "sent")
		wantTransferLink(t, dst, "replaced", "file")
		if ents, _ := os.ReadDir(outside); len(ents) != 0 {
			t.Errorf("the old target was changed: %v", ents)
		}
	})
}

// A link at the destination whose directory lies outside the allowed directory cannot be replaced,
// even when it points inside (a pull into www/d, where www/d/sub is a link to etc and etc/x -> www/y).
func TestPullLinkEntryOutsideAllowedPath(t *testing.T) {
	base := t.TempDir()
	www, etc, src := filepath.Join(base, "www"), filepath.Join(base, "etc"), filepath.Join(base, "src")
	dst := filepath.Join(www, "d")
	mkdirs(t, base, "www/d", "www/y", "etc", "src/sub")
	makeTransferLink(t, src, "sub/x", "elsewhere")
	makeTransferLink(t, www, "d/sub", etc)
	makeTransferLink(t, etc, "x", filepath.Join(www, "y"))
	cs := connectBridge(t, policy.Options{}, Options{TransferAllowPaths: []string{www}}, nil)
	out := testutil.Call[TransferOutput](t, cs, "transfer_pull", map[string]any{
		"local_path": dst, "remote_path": src, "overwrite": true,
	})
	r := wantTransferRow(t, out, "sub/x", "elsewhere", "error")
	if !strings.Contains(r.Error, "policy: write") {
		t.Errorf("expected write refusal: %+v", r)
	}
	wantTransferLink(t, etc, "x", filepath.ToSlash(filepath.Join(www, "y")))
}

// transfer_pull delete removes a link inside the allowed directory that points outside; the target stays.
func TestTransferPullDeleteLinkToOutside(t *testing.T) {
	dst, outside := t.TempDir(), t.TempDir()
	writeFiles(t, dst, "a.txt")
	writeFiles(t, outside, "keep")
	makeTransferLink(t, dst, "out", outside)
	_, tr := newLink(t, nil)
	pol, err := policy.New(policy.Options{AllowPaths: []string{dst}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tr.local = pol
	var out TransferOutput
	source := newSourceTree(nil, []string{"a.txt"})
	if err := tr.pullDelete(context.Background(), &out, TransferInput{Delete: true}, dst, source, 0); err != nil {
		t.Fatal(err)
	}
	if got := rowsWith(out, "deleted"); !slices.Equal(got, []string{"out"}) {
		t.Errorf("deleted %v: %+v", got, out)
	}
	gone(t, dst, "out")
	exists(t, outside, "keep")
}

// These checks also run on Windows without symbolic link privileges.
func TestPullUntrustedLinks(t *testing.T) {
	dst, outside := t.TempDir(), t.TempDir()
	// A symbolic link, not a junction: the write policy resolves symbolic links on every OS.
	makeTransferLink(t, dst, "escape", outside)
	absolute := filepath.ToSlash(filepath.Join(outside, "absolute"))
	links := []wire.ManifestLink{
		{Path: "../sibling", Target: "file"},
		{Path: absolute, Target: "file"},
		{Path: "escape/link", Target: "file"},
		{Path: "unix", Target: "/root"},
		{Path: "windows", Target: `\root`},
		{Path: "drive", Target: "C:relative"},
		{Path: "outside", Target: "../file"},
		{Path: "missing/parent", Target: "../file"},
		{Path: "excluded.pyc", Target: "file"},
	}
	_, tr := newLink(t, func(_ *link, _ context.Context, name string, _ map[string]any) (mcp.Result, error) {
		if name == "fs_manifest" {
			return &mcp.CallToolResult{StructuredContent: wire.FsManifestOutput{Links: links}}, nil
		}
		return nil, nil
	})
	pol, err := policy.New(policy.Options{AllowPaths: []string{dst}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	tr.local = pol
	in := dirsInput(true, t.TempDir(), dst)
	for _, dry := range []bool{true, false} {
		in.DryRun = dry
		out := transferDirs(t, tr, true, in)
		if len(out.Files) != 8 {
			t.Fatalf("pull: %+v", out)
		}
		for _, name := range []string{"../sibling", absolute} {
			if r := wantTransferRow(t, out, name, "file", "error"); !strings.Contains(r.Error, "inside the destination") {
				t.Errorf("invalid path: %+v", r)
			}
		}
		if r := wantTransferRow(t, out, "escape/link", "file", "error"); !strings.Contains(r.Error, "policy: write") {
			t.Errorf("unchecked write: %+v", r)
		}
		for _, l := range links[3:6] {
			if r := wantTransferRow(t, out, l.Path, l.Target, "skipped"); r.Error != "link target is absolute" {
				t.Errorf("absolute: %+v", r)
			}
		}
		if r := wantTransferRow(t, out, "outside", "../file", "skipped"); r.Error != "link target is outside the source root" {
			t.Errorf("outside: %+v", r)
		}
		if dry {
			wantTransferRow(t, out, "missing/parent", "../file", "would-send")
			if out.Failed != 3 || out.Transferred != 1 {
				t.Errorf("dry_run: %+v", out)
			}
		} else {
			wantTransferRow(t, out, "missing/parent", "../file", "error")
			if out.Failed != 4 || out.Transferred != 0 {
				t.Errorf("pull: %+v", out)
			}
		}
	}
	for _, p := range []string{filepath.Join(dst, "../sibling"), absolute, filepath.Join(outside, "link")} {
		if _, err := os.Lstat(p); !os.IsNotExist(err) {
			t.Errorf("%s was created: %v", p, err)
		}
	}
}
