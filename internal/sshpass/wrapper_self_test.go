package sshpass

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func copyFileTo(t *testing.T, src, dst string) {
	t.Helper()
	in, err := os.Open(src)
	if err != nil {
		t.Fatal(err)
	}
	defer in.Close()
	out, err := os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o755)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		t.Fatal(err)
	}
	if err := out.Close(); err != nil {
		t.Fatal(err)
	}
}

// A copy of backscratcher named ssh (not a link to the running file) must be skipped like the
// wrapper itself, or the wrapper would start itself again and again.
func TestFindToolSkipsACopyOfBackscratcher(t *testing.T) {
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	name := "ssh"
	if runtime.GOOS == "windows" {
		name += ".exe"
	}
	copies, real := t.TempDir(), t.TempDir()
	copyFileTo(t, exe, filepath.Join(copies, name))
	fake := filepath.Join(real, name)
	if err := os.WriteFile(fake, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", copies+string(os.PathListSeparator)+real)
	t.Setenv(sshPathEnv, "")

	got, err := findTool("ssh", sshPathEnv, exe)
	if err != nil {
		t.Fatal(err)
	}
	if filepath.Clean(got) != filepath.Clean(fake) {
		t.Errorf("findTool = %s, want the client %s and not the copy in %s", got, fake, copies)
	}

	// With only the copy left there is no client, and saying so is better than running it.
	t.Setenv("PATH", copies)
	if got, err := findTool("ssh", sshPathEnv, exe); err == nil {
		t.Errorf("findTool chose %s, a copy of backscratcher", got)
	}
	// The same holds for an explicit path.
	t.Setenv(sshPathEnv, filepath.Join(copies, name))
	if _, err := findTool("ssh", sshPathEnv, exe); err == nil || !strings.Contains(err.Error(), "itself") {
		t.Errorf("explicit copy: err = %v", err)
	}
}

func TestHasMarker(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, b []byte) string {
		p := filepath.Join(dir, name)
		if err := os.WriteFile(p, b, 0o644); err != nil {
			t.Fatal(err)
		}
		return p
	}
	// The marker straddles the read buffer boundary.
	big := make([]byte, (1<<20)-10)
	big = append(big, selfMarker...)
	big = append(big, make([]byte, 100)...)
	for name, tc := range map[string]struct {
		content []byte
		want    bool
	}{
		"plain":      {[]byte("OpenSSH_9.9"), false},
		"with":       {append([]byte("xx"), selfMarker...), true},
		"straddling": {big, true},
		"partial":    {selfMarker[:len(selfMarker)-1], false},
		"empty":      {nil, false},
	} {
		if got := hasMarker(write(name, tc.content)); got != tc.want {
			t.Errorf("%s: hasMarker = %v, want %v", name, got, tc.want)
		}
	}
	if hasMarker(filepath.Join(dir, "missing")) {
		t.Error("a missing file has the marker")
	}
}

func TestWrapperDepth(t *testing.T) {
	env := []string{"A=1"}
	for want := 1; want <= maxWrapperDepth; want++ {
		n, err := nextDepth(env)
		if err != nil || n != want {
			t.Fatalf("depth %d: nextDepth = %d, %v", want, n, err)
		}
		env = withDepth(env, n)
	}
	if n, err := nextDepth(env); err == nil {
		t.Errorf("nextDepth allowed depth %d", n)
	}
	if got := withDepth([]string{wrapperDepthEnv + "=2", "A=1"}, 3); len(got) != 2 || got[1] != wrapperDepthEnv+"=3" {
		t.Errorf("withDepth = %v", got)
	}
}
