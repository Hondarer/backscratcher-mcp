//go:build unix

package tools

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestOpenNoFollowDoesNotFollow(t *testing.T) {
	dir := t.TempDir()
	secret := filepath.Join(dir, "secret")
	if err := os.WriteFile(secret, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink(secret, link); err != nil {
		t.Fatal(err)
	}
	f, err := openNoFollow(link, os.O_WRONLY, 0)
	if f != nil {
		f.Close()
	}
	if !openFollowBlocked(err) {
		t.Fatalf("open = %v, want ELOOP", err)
	}
	if mustRead(t, secret) != "secret" {
		t.Fatalf("secret = %q", mustRead(t, secret))
	}
}

func TestSymlinkIdentityMatchesOpen(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "target")
	if err := os.WriteFile(target, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink("target", link); err != nil {
		t.Fatal(err)
	}
	fileID, err := readIdentity(target)
	if err != nil {
		t.Fatal(err)
	}
	linkLstat, err := readIdentity(link)
	if err != nil {
		t.Fatal(err)
	}
	linkOpen, err := identityOpen(link)
	if err != nil {
		t.Fatal(err)
	}
	if linkLstat != linkOpen {
		t.Fatalf("symlink lstat %v, opened %v", linkLstat, linkOpen)
	}
	if linkLstat == fileID {
		t.Fatal("symlink and target share an identity")
	}
}

func TestWriteThroughUnchangedSymlink(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "real")
	if err := os.WriteFile(target, []byte("old"), 0o644); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "link")
	if err := os.Symlink("real", link); err != nil {
		t.Fatal(err)
	}
	_, cs := startTools(t, "", nil, nil, nil)
	testutil.Call[FsWriteOutput](t, cs, "fs_write", map[string]any{"path": link, "content": "via"})
	fi, err := os.Lstat(link)
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("the link was replaced: %v", err)
	}
	if mustRead(t, target) != "via" {
		t.Fatalf("target = %q", mustRead(t, target))
	}
	testutil.Call[FsWriteOutput](t, cs, "fs_write", map[string]any{"path": link, "content": "atomic", "atomic": true})
	fi, err = os.Lstat(link)
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("atomic write replaced the link: %v", err)
	}
	if mustRead(t, target) != "atomic" {
		t.Fatalf("target = %q", mustRead(t, target))
	}
}

func TestPreOpSymlinkSwapDoesNotFollow(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "file")
	if err := os.WriteFile(path, []byte("original"), 0o644); err != nil {
		t.Fatal(err)
	}
	secret := filepath.Join(dir, "secret")
	if err := os.WriteFile(secret, []byte("secret"), 0o644); err != nil {
		t.Fatal(err)
	}
	var hookErr error
	_, cs := startTools(t, "", func() {
		if err := os.Rename(path, path+".orig"); err != nil {
			hookErr = err
			return
		}
		hookErr = os.Symlink(secret, path)
	}, nil, nil)
	msg := testutil.CallErr(t, cs, "fs_write", map[string]any{"path": path, "content": "pwned"})
	if hookErr != nil {
		t.Fatal(hookErr)
	}
	if !strings.Contains(msg, "changed after it was checked") {
		t.Fatalf("error = %q", msg)
	}
	if mustRead(t, secret) != "secret" {
		t.Fatalf("secret = %q", mustRead(t, secret))
	}
	fi, err := os.Lstat(path)
	if err != nil || fi.Mode()&os.ModeSymlink == 0 {
		t.Fatalf("swap was not left as a symlink: %v", err)
	}
}
