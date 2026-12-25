package policy

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// An allowed program name is matched by base name, so a program given with a directory must be the file
// PATH finds under that name. Otherwise any file named like an allowed program would be allowed.
func TestAllowedProgramWithDirectory(t *testing.T) {
	// A stand-in for an allowed program: a PATH directory with "rhtool", and another copy elsewhere.
	name := "rhtool"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binDir, elsewhere := t.TempDir(), t.TempDir()
	write := func(dir string) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, []byte("#!/bin/sh\n"), 0o755); err != nil {
			t.Fatal(err)
		}
		return p
	}
	onPath, other := write(binDir), write(elsewhere)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))

	p, err := New(Options{AllowCommands: []string{"rhtool"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		prog  string
		allow bool
	}{
		{"rhtool", true},
		{onPath, true},
		{other, false},
		{filepath.Join(elsewhere, "..", filepath.Base(binDir), name), true},
		{"." + string(filepath.Separator) + name, false},
		{filepath.Join(binDir, "missing", name), false},
	} {
		err := p.CheckCommand([]string{tc.prog}, tc.prog)
		if tc.allow && err != nil {
			t.Errorf("%q: %v", tc.prog, err)
		}
		if !tc.allow && err == nil {
			t.Errorf("%q was allowed although it is not the program PATH finds", tc.prog)
		}
	}
}

// A program that PATH finds through a symbolic link is still the same file.
func TestAllowedProgramThroughLink(t *testing.T) {
	name := "rhtool"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	binDir, elsewhere := t.TempDir(), t.TempDir()
	file, link := filepath.Join(elsewhere, name), filepath.Join(binDir, name)
	if err := os.WriteFile(file, []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(file, link); err != nil {
		t.Skipf("cannot create a symbolic link here: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
	p, err := New(Options{AllowCommands: []string{"rhtool"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, prog := range []string{"rhtool", link, file} {
		if err := p.CheckCommand([]string{prog}, prog); err != nil {
			t.Errorf("%s: %v", prog, err)
		}
	}
}
