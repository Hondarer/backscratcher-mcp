package fswalk_test

import (
	"io/fs"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/fswalk"
)

func TestKind(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode fs.FileMode
		want string
	}{
		{"regular", 0o644, "file"},
		{"setuid file", fs.ModeSetuid | 0o755, "file"},
		{"directory", fs.ModeDir | 0o755, "dir"},
		{"symlink", fs.ModeSymlink | 0o777, "symlink"},
		{"directory and symlink bits", fs.ModeDir | fs.ModeSymlink, "dir"},
		{"fifo", fs.ModeNamedPipe, "other"},
		{"socket", fs.ModeSocket, "other"},
		{"device", fs.ModeDevice, "other"},
		{"char device", fs.ModeDevice | fs.ModeCharDevice, "other"},
		{"irregular", fs.ModeIrregular, "other"},
	} {
		if got := fswalk.Kind(tc.mode); got != tc.want {
			t.Errorf("%s: Kind(%v) = %q, want %q", tc.name, tc.mode, got, tc.want)
		}
	}
	if fswalk.KindFile != "file" || fswalk.KindDir != "dir" || fswalk.KindSymlink != "symlink" || fswalk.KindOther != "other" {
		t.Error("kind constants changed")
	}
}
