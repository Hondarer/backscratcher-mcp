//go:build unix

package testutil

import (
	"syscall"
	"testing"
)

// SpecialEntry makes at path an entry that is not a regular file, a directory or a symbolic link:
// a FIFO, or on Windows a junction.
func SpecialEntry(t *testing.T, path string) {
	t.Helper()
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
}
