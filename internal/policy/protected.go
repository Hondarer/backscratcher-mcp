package policy

import (
	"os"
	"path/filepath"
	"strings"
)

// Protected reports whether the absolute path abs must not be removed: a file system root or the
// home directory.
func Protected(abs string) bool {
	clean := filepath.Clean(abs)
	if clean == filepath.Dir(clean) || strings.TrimSuffix(clean, string(filepath.Separator)) == filepath.VolumeName(clean) {
		return true
	}
	if home, err := os.UserHomeDir(); err == nil && strings.EqualFold(filepath.Clean(home), clean) {
		return true
	}
	return false
}
