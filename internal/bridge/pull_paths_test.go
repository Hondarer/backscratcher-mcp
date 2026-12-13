package bridge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	xfer "github.com/hondarer/backscratcher-mcp/internal/transfer"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// fakeTarget answers stat, manifest and pull for a tree whose manifest lists the given paths, each
// with the same content and modification time. It stands in for a compromised or malicious target.
func fakeTarget(paths []string, content, modTime string) func(*link, string, *xfer.Request) *answer {
	sum := sha256.Sum256([]byte(content))
	entries := make([]wire.ManifestEntry, len(paths))
	for i, p := range paths {
		entries[i] = wire.ManifestEntry{Path: p, Size: int64(len(content)), Mode: "0644", ModTime: modTime, SHA256: hex.EncodeToString(sum[:])}
	}
	return func(_ *link, name string, _ *xfer.Request) *answer {
		switch name {
		case "fs_stat":
			return &answer{stat: &xfer.Stat{Exists: true, Type: "dir"}}
		case "fs_manifest":
			return &answer{manifest: &wire.FsManifestOutput{Root: "/remote", Files: entries}}
		case "fs_read":
			return &answer{content: []byte(content)}
		}
		return nil
	}
}

// transfer_pull must not trust the paths a target returns: a path that leaves the destination, or
// one that resolves outside --transfer-allow-path, is rejected without writing anything.
func TestPullRejectsUntrustedManifestPaths(t *testing.T) {
	base := t.TempDir()
	allowed := filepath.Join(base, "allowed")
	dest := filepath.Join(allowed, "dest")
	outside := filepath.Join(base, "outside")
	for _, d := range []string{dest, outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	// A symlinked subdirectory that already exists in the destination points outside the allowed tree.
	linked := runtime.GOOS != "windows"
	if linked {
		if err := os.Symlink(outside, filepath.Join(dest, "link")); err != nil {
			t.Skipf("symlinks are unavailable: %v", err)
		}
	}
	paths := []string{"../../escaped.txt", "../sibling.txt", "ok/file.txt"}
	if linked {
		paths = append(paths, "link/escaped.txt")
	}
	pol, err := policy.New(policy.Options{AllowPaths: []string{allowed}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	_, tr := newLink(t, fakeTarget(paths, "payload", "2020-09-13T12:26:40Z"))
	tr.local = pol
	_, out, err := tr.pull(context.Background(), nil, TransferInput{LocalPath: dest, RemotePath: "/remote"})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]FileResult{}
	for _, f := range out.Files {
		got[f.Path] = f
	}
	for _, p := range paths {
		want := "error"
		if p == "ok/file.txt" {
			want = "sent"
		}
		if got[p].Result != want {
			t.Errorf("%s: result = %q (%s), want %q", p, got[p].Result, got[p].Error, want)
		}
	}
	for _, p := range []string{
		filepath.Join(base, "escaped.txt"),
		filepath.Join(allowed, "sibling.txt"),
		filepath.Join(outside, "escaped.txt"),
	} {
		if _, err := os.Stat(p); err == nil {
			t.Errorf("%s was written outside the destination", p)
		}
	}
	if b, err := os.ReadFile(filepath.Join(dest, "ok", "file.txt")); err != nil || string(b) != "payload" {
		t.Errorf("legitimate file: %q, %v", b, err)
	}
}
