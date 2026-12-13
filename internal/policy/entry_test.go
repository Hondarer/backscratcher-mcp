package policy

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
)

// dirLink creates a link to the directory target. kind is "symlink" or, on Windows, "junction".
func dirLink(t *testing.T, kind, target, link string) {
	t.Helper()
	if kind == "junction" {
		if out, err := exec.Command("cmd", "/c", "mklink", "/J", link, target).CombinedOutput(); err != nil {
			t.Fatalf("mklink /J: %v: %s", err, out)
		}
		return
	}
	err := os.Symlink(target, link)
	if runtime.GOOS == "windows" && errors.Is(err, syscall.Errno(1314)) {
		t.Skipf("creating symbolic links requires administrator privileges or Windows Developer Mode: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
}

func linkKinds() []string {
	if runtime.GOOS == "windows" {
		return []string{"symlink", "junction"}
	}
	return []string{"symlink"}
}

// CheckWriteEntry judges a link by the directory that holds it and by its name, not by its target.
func TestCheckWriteEntry(t *testing.T) {
	for _, kind := range linkKinds() {
		t.Run(kind, func(t *testing.T) {
			base := t.TempDir()
			www, etc := filepath.Join(base, "www"), filepath.Join(base, "etc")
			for _, d := range []string{filepath.Join(www, "y"), etc} {
				if err := os.MkdirAll(d, 0o755); err != nil {
					t.Fatal(err)
				}
			}
			dirLink(t, kind, filepath.Join(www, "y"), filepath.Join(etc, "x")) // outside, points inside
			dirLink(t, kind, etc, filepath.Join(www, "out"))                   // inside, points outside
			dirLink(t, kind, etc, filepath.Join(www, "lnk"))                   // parent of a new entry
			p, err := New(Options{AllowPaths: []string{www}}, nil)
			if err != nil {
				t.Fatal(err)
			}
			cases := []struct {
				name string
				path string
				ok   bool
			}{
				{"link outside pointing inside", filepath.Join(etc, "x"), false},
				{"link inside pointing outside", filepath.Join(www, "out"), true},
				{"the root itself", www, true},
				{"new entry below a missing directory", filepath.Join(www, "sub", "new"), true},
				{"new entry below a link leaving the root", filepath.Join(www, "lnk", "new"), false},
				{"plain file inside", filepath.Join(www, "f"), true},
				{"plain file outside", filepath.Join(etc, "f"), false},
			}
			for _, c := range cases {
				err := p.CheckWriteEntry(c.path)
				if (err == nil) != c.ok {
					t.Errorf("%s: CheckWriteEntry(%s) = %v, want ok=%v", c.name, c.path, err, c.ok)
				}
			}
			// A write through the link is still judged by its target.
			if err := p.CheckWrite(filepath.Join(www, "out", "f")); err == nil {
				t.Error("CheckWrite through a link leaving the root passed")
			}
			if err := p.CheckWrite(filepath.Join(etc, "x")); err != nil {
				t.Errorf("CheckWrite of a link whose target is inside: %v", err)
			}
		})
	}
}

func TestCheckWriteEntryUnrestricted(t *testing.T) {
	if err := Unrestricted().CheckWriteEntry(filepath.Join(t.TempDir(), "x")); err != nil {
		t.Fatal(err)
	}
}

// A link given as the allowed root is judged as an entry of its own directory, like a link outside
// that points to the root: the link itself cannot be changed, paths below it can.
func TestCheckWriteEntryLinkedRoot(t *testing.T) {
	base := t.TempDir()
	real := filepath.Join(base, "real")
	if err := os.Mkdir(real, 0o755); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(base, "root")
	dirLink(t, "symlink", real, root)
	p, err := New(Options{AllowPaths: []string{root}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{filepath.Join(root, "f"), filepath.Join(real, "f"), real} {
		if err := p.CheckWriteEntry(path); err != nil {
			t.Errorf("CheckWriteEntry(%s): %v", path, err)
		}
	}
	if err := p.CheckWriteEntry(root); err == nil {
		t.Errorf("CheckWriteEntry(%s) of the link to the root = nil, want denied", root)
	}
}

// A trailing separator makes the OS follow a link, so a link named with one is rejected rather than
// checked as the link entry and then operated on as its target.
func TestCleanEntryTrailingSeparator(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("trailing separator handling is checked on Unix")
	}
	base := t.TempDir()
	allowed, outside := filepath.Join(base, "allowed"), filepath.Join(base, "outside")
	for _, d := range []string{allowed, outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(allowed, "link")
	dirLink(t, "symlink", outside, link)
	plain := filepath.Join(allowed, "plain")
	if err := os.Mkdir(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{link + "/", link + "//", link + "/."} {
		if _, err := CleanEntry(name); err == nil {
			t.Errorf("CleanEntry(%q) accepted a link with a trailing separator", name)
		}
	}
	for name, want := range map[string]string{link: link, plain + "/": plain, plain + "/.": plain, "/": "/"} {
		if got, err := CleanEntry(name); err != nil || got != want {
			t.Errorf("CleanEntry(%q) = %q, %v; want %q", name, got, err, want)
		}
	}
	p, err := New(Options{AllowPaths: []string{allowed}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.CheckWriteEntry(link + "/"); err == nil || !strings.Contains(err.Error(), "trailing path separator") {
		t.Errorf("CheckWriteEntry(link/) = %v, want a trailing separator error", err)
	}
	if err := p.CheckWriteEntry(link); err != nil {
		t.Errorf("CheckWriteEntry(link) = %v, want nil (the link is an entry of an allowed directory)", err)
	}
	if err := p.CheckWriteEntry(plain + "/"); err != nil {
		t.Errorf("CheckWriteEntry(plain/) = %v, want nil", err)
	}
	// Without write roots the link is still rejected, so operations cannot be pointed at the target.
	if err := Unrestricted().CheckWriteEntry(link + "/"); err == nil {
		t.Error("unrestricted CheckWriteEntry(link/) accepted a link with a trailing separator")
	}
}
