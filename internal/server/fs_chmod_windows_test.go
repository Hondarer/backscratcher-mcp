//go:build windows

package server

import (
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestFsChmodNotRegisteredOnWindows(t *testing.T) {
	if testutil.ToolSet(t, connect(t))["fs_chmod"] {
		t.Fatal("fs_chmod is registered on Windows")
	}
}
