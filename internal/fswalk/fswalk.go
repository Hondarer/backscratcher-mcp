// Package fswalk walks a directory tree like filepath.WalkDir, except that it follows a root that
// links to a directory.
package fswalk

import (
	"io/fs"
	"os"
	"path/filepath"
)

// Walk is filepath.WalkDir, except that a root that is a symbolic link (or, on Windows, a
// junction) to a directory is followed: Walk lists the directory it points to, and the paths it
// passes to fn start with root as given, so /var/www/current -> releases/42 yields
// /var/www/current/app.js. Links below root are not followed, as with find -H.
func Walk(root string, fn fs.WalkDirFunc) error {
	if !linkedDir(root) {
		return filepath.WalkDir(root, fn)
	}
	return fs.WalkDir(os.DirFS(root), ".", func(p string, d fs.DirEntry, err error) error {
		if p == "." {
			if d != nil {
				d = named{d, filepath.Base(root)}
			}
			return fn(root, d, err)
		}
		return fn(filepath.Join(root, filepath.FromSlash(p)), d, err)
	})
}

// linkedDir reports whether path is a link (anything Lstat does not report as a directory or a
// regular file, such as a symbolic link or a Windows junction) that resolves to a directory.
func linkedDir(path string) bool {
	li, err := os.Lstat(path)
	if err != nil || li.IsDir() || li.Mode().IsRegular() {
		return false
	}
	fi, err := os.Stat(path)
	return err == nil && fi.IsDir()
}

// named gives the root entry the name of root, as filepath.WalkDir does, instead of ".".
type named struct {
	fs.DirEntry
	name string
}

func (n named) Name() string { return n.name }
