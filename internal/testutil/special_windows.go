package testutil

import "testing"

// SpecialEntry makes at path an entry that is not a regular file, a directory or a symbolic link:
// a FIFO, or on Windows a junction.
func SpecialEntry(t *testing.T, path string) {
	t.Helper()
	LinkDir(t, t.TempDir(), path)
}
