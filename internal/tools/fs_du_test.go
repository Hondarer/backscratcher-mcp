package tools

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// duTree makes root/a/{f1 (1000 bytes), sub/f2 (3000 bytes)}, root/b/f3 (500 bytes) and root/top (10 bytes).
func duTree(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	for name, n := range map[string]int{"a/f1": 1000, "a/sub/f2": 3000, "b/f3": 500, "top": 10} {
		p := filepath.Join(root, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, make([]byte, n), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func duDeps() *Deps { return &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()} }

func duByPath(out FsDuOutput) map[string]DuEntry {
	m := map[string]DuEntry{}
	for _, e := range out.Entries {
		m[e.Path] = e
	}
	return m
}

func TestFsDuDepthTopTotal(t *testing.T) {
	d := duDeps()
	root := duTree(t)
	if _, _, err := d.fsDu(t.Context(), nil, FsDuInput{}); err == nil {
		t.Error("empty path accepted")
	}
	ten, eleven := 10, 11
	neg := -1
	for _, in := range []FsDuInput{{Path: root, Depth: &eleven}, {Path: root, Depth: &neg}, {Path: root, Top: -1}, {Path: root, Top: 1001}, {Path: root, TimeoutSec: -1}} {
		if _, _, err := d.fsDu(t.Context(), nil, in); err == nil {
			t.Errorf("accepted %+v", in)
		}
	}
	_, out, err := d.fsDu(t.Context(), nil, FsDuInput{Path: root, Apparent: true, Depth: &ten})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Apparent || out.Incomplete || out.Errors != 0 {
		t.Fatalf("output: %+v", out)
	}
	if out.Total.Files != 4 || out.Total.Dirs != 3 || out.Total.Bytes < 4510 {
		t.Errorf("total = %+v", out.Total)
	}
	by := duByPath(out)
	if len(by) != 4 {
		t.Fatalf("entries = %+v", out.Entries)
	}
	a := by[filepath.Join(out.Path, "a")]
	if a.Files != 2 || a.Dirs != 1 || a.Bytes < 4000 {
		t.Errorf("a = %+v", a)
	}
	if out.Entries[0].Path != out.Path || out.Entries[0].Bytes != out.Total.Bytes {
		t.Errorf("the root is not first: %+v", out.Entries)
	}

	// The default depth is 1: the root and its subdirectories, but not a/sub; every depth is still added up.
	_, out, err = d.fsDu(t.Context(), nil, FsDuInput{Path: root, Apparent: true})
	if err != nil || len(out.Entries) != 3 || out.Total.Files != 4 {
		t.Fatalf("default depth: %+v, %v", out, err)
	}
	// Depth 0 lists the root only; top limits the entries.
	zero := 0
	_, out, _ = d.fsDu(t.Context(), nil, FsDuInput{Path: root, Apparent: true, Depth: &zero})
	if len(out.Entries) != 1 || out.Entries[0].Path != out.Path {
		t.Errorf("depth 0: %+v", out.Entries)
	}
	_, out, _ = d.fsDu(t.Context(), nil, FsDuInput{Path: root, Apparent: true, Depth: &ten, Top: 2})
	if len(out.Entries) != 2 || out.Entries[1].Path != filepath.Join(out.Path, "a") {
		t.Errorf("top 2: %+v", out.Entries)
	}
	// Blocks used: on a Unix file system a non-empty file takes whole blocks, so the total is a non-zero multiple of 512.
	_, out, _ = d.fsDu(t.Context(), nil, FsDuInput{Path: root})
	if runtime.GOOS == "windows" {
		if !out.Apparent {
			t.Error("Windows must report apparent")
		}
	} else if out.Apparent || out.Total.Bytes%512 != 0 || out.Total.Bytes == 0 {
		t.Errorf("blocks: %+v", out)
	}
}

func TestFsDuSingleFile(t *testing.T) {
	root := duTree(t)
	_, out, err := duDeps().fsDu(t.Context(), nil, FsDuInput{Path: filepath.Join(root, "top"), Apparent: true})
	if err != nil || out.Total.Bytes != 10 || out.Total.Files != 1 || len(out.Entries) != 0 {
		t.Fatalf("%+v, %v", out, err)
	}
}

func TestFsDuLinks(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("creating links needs a privilege on Windows; hard links are not told apart there")
	}
	root := duTree(t)
	// A hard link is counted once, a symbolic link is not followed.
	big := filepath.Join(root, "big")
	if err := os.WriteFile(big, make([]byte, 100000), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Link(big, filepath.Join(root, "b", "big2")); err != nil {
		t.Skipf("hard links unavailable: %v", err)
	}
	if err := os.Symlink(filepath.Join(root, "a"), filepath.Join(root, "b", "lnk")); err != nil {
		t.Fatal(err)
	}
	_, out, err := duDeps().fsDu(t.Context(), nil, FsDuInput{Path: root, Apparent: true})
	if err != nil {
		t.Fatal(err)
	}
	// top, big, a/f1, a/sub/f2, b/f3 and b/lnk; big2 is the same file as big.
	if out.Total.Files != 6 || out.Total.Dirs != 3 {
		t.Errorf("total = %+v", out.Total)
	}
	if out.Total.Bytes >= 2*100000 {
		t.Errorf("hard link counted twice: %+v", out.Total)
	}
	if b := duByPath(out)[filepath.Join(out.Path, "b")]; b.Dirs != 0 || b.Files != 3 {
		t.Errorf("b followed the link: %+v", b)
	}

	// A root that is a link to a directory is followed.
	rl := filepath.Join(t.TempDir(), "rootlink")
	if err := os.Symlink(root, rl); err != nil {
		t.Fatal(err)
	}
	_, out, err = duDeps().fsDu(t.Context(), nil, FsDuInput{Path: rl, Apparent: true})
	if err != nil || out.Total.Files != 6 || len(out.Entries) == 0 || !strings.HasSuffix(out.Entries[0].Path, "rootlink") {
		t.Fatalf("root link: %+v, %v", out, err)
	}
}

func TestFsDuPolicyDenied(t *testing.T) {
	root := duTree(t)
	pol, err := policy.New(policy.Options{AllowPaths: []string{filepath.Join(root, "a")}}, Catalog())
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Cfg: config.Default(), Policy: pol}
	// b is outside the allowed paths: it is not counted and shows up in errors.
	_, out, err := d.fsDu(t.Context(), nil, FsDuInput{Path: root, Apparent: true})
	if err != nil {
		t.Fatal(err)
	}
	if out.Errors != 1 || len(out.Warnings) != 1 || !strings.Contains(out.Warnings[0], "b") {
		t.Errorf("errors: %+v", out)
	}
	if out.Total.Dirs != 2 || out.Total.Files != 3 {
		t.Errorf("total = %+v", out.Total)
	}
}

// A cancelled request gets the error of its context, not a partial total.
func TestFsDuCancelledIsAnError(t *testing.T) {
	root := duTree(t)
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := duDeps().fsDu(ctx, nil, FsDuInput{Path: root, Apparent: true}); !errors.Is(err, context.Canceled) {
		t.Fatalf("err = %v, want context.Canceled", err)
	}
}

// A walk that runs out of time returns what it has, marked incomplete.
func TestFsDuTimeoutIsIncomplete(t *testing.T) {
	root := duTree(t)
	d := duDeps()
	d.Cfg.DefaultTimeout = time.Millisecond
	// Without a pause the small tree can be added up before a coarse timer (Windows) fires.
	duBeforeDir = func() { time.Sleep(20 * time.Millisecond) }
	t.Cleanup(func() { duBeforeDir = nil })
	_, out, err := d.fsDu(t.Context(), nil, FsDuInput{Path: root, Apparent: true})
	if err != nil || !out.Incomplete {
		t.Fatalf("%+v, %v", out, err)
	}
}
