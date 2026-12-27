package tools

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"strconv"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// replaceAtomically writes data to a temporary file beside path and renames it over the target
// (following symlinks). It preserves existing permissions, owner, and group (failing before modifying
// the target if ownership cannot be preserved), or creates a new file with perm less the umask, as
// writing it in place would. ACLs, extended attributes, and hard links are not preserved. On Windows,
// permissions, owner, and group are not preserved either: the file inherits the ACL of its directory.
func replaceAtomically(ctx context.Context, path string, data []byte, perm fs.FileMode) error {
	target := path
	if fi, err := os.Lstat(path); err == nil && fi.Mode()&fs.ModeSymlink != 0 {
		if target, err = filepath.EvalSymlinks(path); err != nil {
			return fmt.Errorf("resolve symbolic link %s: %w", path, err)
		}
	}
	info, err := os.Stat(target)
	switch {
	case err == nil:
		if !info.Mode().IsRegular() {
			return failure.Errorf(failure.Invalid, "%s is not a regular file", target)
		}
		perm = info.Mode().Perm()
	case errors.Is(err, fs.ErrNotExist):
		info = nil
	default:
		return err
	}

	tmp, err := createTemp(target, perm)
	if err != nil {
		return err
	}
	done := false
	defer func() {
		if !done {
			tmp.Close()
			os.Remove(tmp.Name())
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		return err
	}
	// A new file gets perm less the umask, as any other new file; a replacement gets back the
	// bits of the original that the umask removed.
	if info != nil && runtime.GOOS != "windows" {
		if err := tmp.Chmod(perm); err != nil {
			return err
		}
	}
	if info != nil {
		if err := keepOwner(tmp, info); err != nil {
			return failure.Errorf(failure.Unknown, "%s: %w; write without atomic to keep the owner", target, err)
		}
	}
	if err := tmp.Sync(); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	// Compare the destination with the identity recorded for path. path may be a symlink;
	// target is the file the rename will replace, the same object CheckWrite resolved.
	// A link that still names that file matches. A parent-directory swap, and the moment
	// between this check and rename, are not covered: closing them needs renameat on a
	// directory descriptor held across the call.
	if err := guardRename(ctx, path, target); err != nil {
		return err
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		if runtime.GOOS == "windows" {
			return fmt.Errorf("%w (another process may have the file open; write without atomic)", err)
		}
		return err
	}
	done = true
	return nil
}

// createTemp creates a new, empty file beside target with perm (less the umask), under a name no
// other file has.
func createTemp(target string, perm fs.FileMode) (*os.File, error) {
	prefix := filepath.Join(filepath.Dir(target), "."+filepath.Base(target)+".backscratcher-tmp-")
	for range 10000 {
		f, err := os.OpenFile(prefix+strconv.FormatUint(uint64(rand.Uint32()), 10), os.O_RDWR|os.O_CREATE|os.O_EXCL, perm)
		if !errors.Is(err, fs.ErrExist) {
			return f, err
		}
	}
	return nil, fmt.Errorf("cannot create a temporary file beside %s", target)
}
