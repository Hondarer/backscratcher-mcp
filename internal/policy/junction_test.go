package policy

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
)

// A directory junction inside an allowed root that points outside it must not let a write or a
// read escape: the check judges where the access lands, as it does for symbolic links.
func TestJunctionInsideAllowedRoot(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("directory junctions exist only on Windows")
	}
	allowed, outside := t.TempDir(), t.TempDir()
	junction := func(link, target string) {
		t.Helper()
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Fatalf("mklink /J: %v: %s", err, out)
		}
	}
	junction(filepath.Join(allowed, "escape"), outside)
	inner := filepath.Join(allowed, "inner")
	if err := os.Mkdir(inner, 0o755); err != nil {
		t.Fatal(err)
	}
	junction(filepath.Join(allowed, "stay"), inner)
	gone := filepath.Join(t.TempDir(), "gone")
	if err := os.Mkdir(gone, 0o755); err != nil {
		t.Fatal(err)
	}
	junction(filepath.Join(allowed, "dangling"), gone)
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}

	p, err := New(Options{AllowPaths: []string{allowed}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{
		filepath.Join(allowed, "escape"),
		filepath.Join(allowed, "escape", "file.txt"),
		filepath.Join(allowed, "escape", "new", "file.txt"),
		filepath.Join(allowed, "dangling", "file.txt"),
	} {
		if err := p.CheckWrite(path); err == nil {
			t.Errorf("CheckWrite(%s) passed; the junction leads outside %s", path, allowed)
		}
		if err := p.CheckRead(path); err == nil {
			t.Errorf("CheckRead(%s) passed; the junction leads outside %s", path, allowed)
		}
	}
	for _, path := range []string{
		filepath.Join(allowed, "stay", "file.txt"),
		filepath.Join(allowed, "new", "file.txt"),
	} {
		if err := p.CheckWrite(path); err != nil {
			t.Errorf("CheckWrite(%s): %v", path, err)
		}
	}

	// A root given through a junction is the directory it leads to.
	q, err := New(Options{AllowPaths: []string{filepath.Join(allowed, "escape")}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := q.CheckWrite(filepath.Join(outside, "file.txt")); err != nil {
		t.Errorf("write below the junction's target: %v", err)
	}
}
