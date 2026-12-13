//go:build !windows

package proc

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTool(t *testing.T, dir, name string) string {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, []byte("#!/bin/sh\nexit 0\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	return p
}

// With TrustedPath, argv must resolve to the very file the trusted PATH finds.
func TestCommandTrustedPath(t *testing.T) {
	base := t.TempDir()
	good := writeTool(t, filepath.Join(base, "good"), "tool")
	evil := writeTool(t, filepath.Join(base, "evil"), "tool")
	trusted := filepath.Join(base, "good")

	build := func(argv0, pathEnv string) error {
		spec := Spec{Argv: []string{argv0}, Env: map[string]string{"PATH": pathEnv}, TrustedPath: &trusted}
		cmd, err := Command(context.Background(), spec, "sh")
		if err != nil {
			t.Fatal(err)
		}
		return cmd.Err
	}
	if err := build("tool", trusted); err != nil {
		t.Errorf("trusted PATH: %v", err)
	}
	if err := build("tool", filepath.Join(base, "evil")); err == nil || !strings.Contains(err.Error(), "trusted PATH") {
		t.Errorf("evil PATH accepted: %v", err)
	}
	if err := build(good, trusted); err != nil {
		t.Errorf("full path of the trusted program: %v", err)
	}
	if err := build(evil, trusted); err == nil {
		t.Error("full path of another file named tool accepted")
	}
	// A hard link or symlink to the trusted file is the same file.
	link := filepath.Join(base, "alias", "tool")
	if err := os.MkdirAll(filepath.Dir(link), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(good, link); err != nil {
		t.Fatal(err)
	}
	if err := build("tool", filepath.Dir(link)); err != nil {
		t.Errorf("link to the trusted file: %v", err)
	}
	// Without TrustedPath nothing is verified.
	cmd, err := Command(context.Background(), Spec{Argv: []string{"tool"}, Env: map[string]string{"PATH": filepath.Join(base, "evil")}}, "sh")
	if err != nil || cmd.Err != nil {
		t.Errorf("unrestricted: %v, %v", err, cmd.Err)
	}
}
