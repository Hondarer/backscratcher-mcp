package bridge

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// fakeRemote serves fs_stat, fs_manifest and fs_read for a tree whose manifest lists the given
// paths, each with the same content and modification time. It stands in for a compromised or malicious target.
func fakeRemote(t *testing.T, paths []string, content, modTime string) *mcp.ClientSession {
	t.Helper()
	sum := sha256.Sum256([]byte(content))
	entries := make([]wire.ManifestEntry, len(paths))
	for i, p := range paths {
		entries[i] = wire.ManifestEntry{Path: p, Size: int64(len(content)), Mode: "0644", ModTime: modTime, SHA256: hex.EncodeToString(sum[:])}
	}
	s := mcp.NewServer(&mcp.Implementation{Name: "fake"}, nil)
	type in struct {
		Path      string `json:"path"`
		Follow    bool   `json:"follow"`
		MissingOK bool   `json:"missing_ok"`
	}
	mcp.AddTool(s, &mcp.Tool{Name: "fs_stat"}, func(ctx context.Context, _ *mcp.CallToolRequest, _ in) (*mcp.CallToolResult, map[string]any, error) {
		return nil, map[string]any{"exists": true, "entry": map[string]any{"type": "dir"}}, nil
	})
	mcp.AddTool(s, &mcp.Tool{Name: "fs_manifest"}, func(ctx context.Context, _ *mcp.CallToolRequest, _ map[string]any) (*mcp.CallToolResult, wire.FsManifestOutput, error) {
		return nil, wire.FsManifestOutput{Root: "/remote", Files: entries}, nil
	})
	mcp.AddTool(s, &mcp.Tool{Name: "fs_read"}, func(ctx context.Context, _ *mcp.CallToolRequest, _ map[string]any) (*mcp.CallToolResult, map[string]any, error) {
		return nil, map[string]any{"content": base64.StdEncoding.EncodeToString([]byte(content)), "eof": true}, nil
	})
	ct, st := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	ss, err := s.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "bridge"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close(); ss.Close(); cancel() })
	return cs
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
	tr := &transfer{remote: fakeRemote(t, paths, "payload", "2020-09-13T12:26:40Z"), local: pol, chunk: 1 << 20}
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
