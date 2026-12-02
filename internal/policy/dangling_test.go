package policy

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// A symbolic link whose target does not exist yet is followed by O_CREATE, so the policy must judge
// the link's target, not the link's own (allowed) name.
func TestDanglingSymlinks(t *testing.T) {
	base := t.TempDir()
	allowed := filepath.Join(base, "allowed")
	outside := filepath.Join(base, "outside")
	for _, d := range []string{filepath.Join(allowed, "sub"), outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Symlink(base, filepath.Join(base, "probe")); err != nil {
		t.Skipf("symlinks are unavailable: %v", err)
	}
	link := func(name, target string) string {
		t.Helper()
		p := filepath.Join(allowed, name)
		if err := os.Symlink(target, p); err != nil {
			t.Fatal(err)
		}
		return p
	}
	p, err := New(Options{AllowPaths: []string{allowed}}, nil)
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name  string
		path  func() string
		allow bool
	}{
		{"absolute link to a missing file outside", func() string { return link("abs-out", filepath.Join(outside, "new")) }, false},
		{"relative link to a missing file outside", func() string { return link("rel-out", filepath.Join("..", "outside", "new")) }, false},
		{"link to a missing file below a missing directory outside", func() string { return link("deep-out", filepath.Join(outside, "no", "such", "new")) }, false},
		{"link to a missing file inside", func() string { return link("abs-in", filepath.Join(allowed, "sub", "new")) }, true},
		{"relative link to a missing file inside", func() string { return link("rel-in", filepath.Join("sub", "new")) }, true},
		{"chain of links ending outside", func() string {
			link("chain-b", filepath.Join(outside, "new"))
			return link("chain-a", "chain-b")
		}, false},
		{"missing file below a link to a missing directory outside", func() string {
			link("dir-out", filepath.Join(outside, "missing-dir"))
			return filepath.Join(allowed, "dir-out", "file")
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := tc.path()
			err := p.CheckWrite(path)
			if tc.allow && err != nil {
				t.Errorf("CheckWrite(%s): %v", path, err)
			}
			if !tc.allow && err == nil {
				t.Errorf("CheckWrite(%s) allowed a write that lands outside %s", path, allowed)
			}
		})
	}

	t.Run("link loop terminates", func(t *testing.T) {
		a, b := filepath.Join(allowed, "loop-a"), filepath.Join(allowed, "loop-b")
		if err := os.Symlink(b, a); err != nil {
			t.Fatal(err)
		}
		if err := os.Symlink(a, b); err != nil {
			t.Fatal(err)
		}
		done := make(chan struct{})
		go func() { p.CheckWrite(a); close(done) }()
		select {
		case <-done:
		case <-time.After(5 * time.Second):
			t.Fatal("CheckWrite did not return for a link loop")
		}
	})
}
