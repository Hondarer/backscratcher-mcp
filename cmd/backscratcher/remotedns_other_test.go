//go:build !windows && !linux

package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

func TestRemoteDNSCleanupOtherOS(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := root().Run([]string{"remote-dns", "cleanup"}, cmdline.IO{Stdout: &stdout, Stderr: &stderr})
	if code != cmdline.ExitFailure {
		t.Fatalf("exit %d, stderr %q", code, stderr.String())
	}
	if stdout.Len() != 0 {
		t.Fatalf("stdout %q", stdout.String())
	}
	if !strings.Contains(stderr.String(), "remote-dns cleanup is supported on Windows and Linux only") {
		t.Fatalf("stderr %q", stderr.String())
	}
}
