//go:build !windows

package policy

import (
	"os"
	"path/filepath"
)

// evalExisting returns the path of an existing p with every symbolic link resolved.
func evalExisting(p string) (string, error) { return filepath.EvalSymlinks(p) }

// isLink reports whether fi (from Lstat) is a symbolic link.
func isLink(_ string, fi os.FileInfo) bool { return fi.Mode()&os.ModeSymlink != 0 }
