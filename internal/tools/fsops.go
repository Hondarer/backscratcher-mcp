package tools

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/fswalk"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// FsMkdirInput is the input of fs_mkdir.
type FsMkdirInput struct {
	Path string `json:"path" jsonschema:"directory to create (creates missing parents; succeeds if already a directory)"`
}

// FsMkdirOutput is the output of fs_mkdir.
type FsMkdirOutput struct {
	Path    string `json:"path"`
	Created bool   `json:"created" jsonschema:"false if the directory already existed"`
}

func (d *Deps) fsMkdir(ctx context.Context, _ *mcp.CallToolRequest, in FsMkdirInput) (*mcp.CallToolResult, FsMkdirOutput, error) {
	if in.Path == "" {
		return nil, FsMkdirOutput{}, failure.Errorf(failure.Invalid, "path is required")
	}
	out := FsMkdirOutput{Path: absPath(in.Path)}
	if err := guard(ctx, in.Path); err != nil {
		return nil, FsMkdirOutput{}, err
	}
	if info, err := os.Stat(in.Path); err == nil {
		if !info.IsDir() {
			return nil, FsMkdirOutput{}, failure.Errorf(failure.Invalid, "%s exists and is not a directory", in.Path)
		}
		return nil, out, nil
	}
	if err := os.MkdirAll(in.Path, 0o755); err != nil {
		return nil, FsMkdirOutput{}, err
	}
	out.Created = true
	return nil, out, nil
}

// FsMoveInput is the input of fs_move.
type FsMoveInput struct {
	Source      string `json:"source" jsonschema:"file or directory to move or rename"`
	Destination string `json:"destination" jsonschema:"full destination path (not a parent directory)"`
	Overwrite   bool   `json:"overwrite,omitempty" jsonschema:"replace an existing destination file (never replaces a directory)"`
	MakeDirs    bool   `json:"make_dirs,omitempty" jsonschema:"create missing parent directories of destination"`
}

// FsMoveOutput is the output of fs_move.
type FsMoveOutput struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Copied      bool   `json:"copied,omitempty" jsonschema:"moved across file systems by copying and deleting source"`
}

func (d *Deps) fsMove(ctx context.Context, _ *mcp.CallToolRequest, in FsMoveInput) (*mcp.CallToolResult, FsMoveOutput, error) {
	// Both paths name entries: use the cleaned form, so the policy check and the OS act on one entry.
	var err error
	if in.Source, err = policy.CleanEntry(in.Source); err != nil {
		return nil, FsMoveOutput{}, err
	}
	if in.Destination, err = policy.CleanEntry(in.Destination); err != nil {
		return nil, FsMoveOutput{}, err
	}
	if err := guard(ctx, in.Source); err != nil {
		return nil, FsMoveOutput{}, err
	}
	if err := guard(ctx, in.Destination); err != nil {
		return nil, FsMoveOutput{}, err
	}
	src, err := os.Lstat(in.Source)
	if err != nil {
		return nil, FsMoveOutput{}, err
	}
	if err := prepareDestination(in.Destination, in.Overwrite, in.MakeDirs); err != nil {
		return nil, FsMoveOutput{}, err
	}
	out := FsMoveOutput{Source: absPath(in.Source), Destination: absPath(in.Destination)}
	// Check again immediately before the rename. The earlier check is what turns a target
	// that disappeared into the "changed" error rather than the operating system's.
	if err := guard(ctx, in.Source); err != nil {
		return nil, FsMoveOutput{}, err
	}
	if err := guard(ctx, in.Destination); err != nil {
		return nil, FsMoveOutput{}, err
	}
	err = os.Rename(in.Source, in.Destination)
	if err == nil {
		return nil, out, nil
	}
	if !isCrossDevice(err) {
		return nil, FsMoveOutput{}, err
	}
	// Across file systems, copy and then remove the source. Once the copy is complete the source is
	// removed without checking ctx, so that a cancel never leaves the data in neither place.
	need, err := treeBytes(in.Source, src)
	if err != nil {
		return nil, FsMoveOutput{}, err
	}
	if err := checkSpace(in.Destination, need); err != nil {
		return nil, FsMoveOutput{}, err
	}
	// Check once more before the copy. Do not check again between the copy and the removal
	// of the source: a mismatch there would leave the copy in place while reporting that
	// nothing was changed.
	if err := guard(ctx, in.Source); err != nil {
		return nil, FsMoveOutput{}, err
	}
	if err := guard(ctx, in.Destination); err != nil {
		return nil, FsMoveOutput{}, err
	}
	if _, cerr := copyTree(ctx, in.Source, in.Destination, src, true); cerr != nil {
		return nil, FsMoveOutput{}, fmt.Errorf("copy across file systems: %w", cerr)
	}
	if err := os.RemoveAll(in.Source); err != nil {
		return nil, FsMoveOutput{}, fmt.Errorf("copied to %s but could not remove the source: %w", in.Destination, err)
	}
	out.Copied = true
	return nil, out, nil
}

// FsCopyInput is the input of fs_copy.
type FsCopyInput struct {
	Source      string `json:"source" jsonschema:"file or directory to copy"`
	Destination string `json:"destination" jsonschema:"full destination path (not a parent directory)"`
	Recursive   bool   `json:"recursive,omitempty" jsonschema:"copy a directory and its contents"`
	Overwrite   bool   `json:"overwrite,omitempty" jsonschema:"replace existing destination files (merges directories)"`
	MakeDirs    bool   `json:"make_dirs,omitempty" jsonschema:"create missing parent directories of destination"`
}

// FsCopyOutput is the output of fs_copy.
type FsCopyOutput struct {
	Source      string `json:"source"`
	Destination string `json:"destination"`
	Files       int    `json:"files" jsonschema:"files copied"`
	Dirs        int    `json:"dirs,omitempty" jsonschema:"directories created"`
	Symlinks    int    `json:"symlinks,omitempty" jsonschema:"symlinks recreated (not followed)"`
	Bytes       int64  `json:"bytes" jsonschema:"bytes copied"`
}

func (d *Deps) fsCopy(ctx context.Context, req *mcp.CallToolRequest, in FsCopyInput) (*mcp.CallToolResult, FsCopyOutput, error) {
	// The destination names an entry: use the cleaned form, so the policy check and the OS act on one entry.
	dest, err := policy.CleanEntry(in.Destination)
	if err != nil {
		return nil, FsCopyOutput{}, err
	}
	in.Destination = dest
	src, err := os.Lstat(in.Source)
	if err != nil {
		return nil, FsCopyOutput{}, err
	}
	if src.IsDir() && !in.Recursive {
		return nil, FsCopyOutput{}, failure.Errorf(failure.Invalid, "%s is a directory; set recursive to copy it", in.Source)
	}
	if src.IsDir() && isWithin(in.Destination, in.Source) {
		return nil, FsCopyOutput{}, failure.Errorf(failure.Invalid, "destination is inside the source directory")
	}
	if dst, err := os.Lstat(in.Destination); err == nil && src.IsDir() && dst.IsDir() {
		// Directory onto directory merges contents when overwrite is set.
		if !in.Overwrite {
			return nil, FsCopyOutput{}, failure.Errorf(failure.Invalid, "%s already exists; set overwrite to merge into it", in.Destination)
		}
	} else if err := prepareDestination(in.Destination, in.Overwrite, in.MakeDirs); err != nil {
		return nil, FsCopyOutput{}, err
	}
	need, err := treeBytes(in.Source, src)
	if err != nil {
		return nil, FsCopyOutput{}, err
	}
	if err := checkSpace(in.Destination, need); err != nil {
		return nil, FsCopyOutput{}, err
	}
	st, err := copyTreeProgress(ctx, in.Source, in.Destination, src, in.Overwrite, &copyProgress{p: d.progress(ctx, req), total: need})
	out := FsCopyOutput{Source: absPath(in.Source), Destination: absPath(in.Destination),
		Files: st.files, Dirs: st.dirs, Symlinks: st.links, Bytes: st.bytes}
	if err != nil {
		return nil, FsCopyOutput{}, fmt.Errorf("%w (removed what this copy had created)", err)
	}
	return nil, out, nil
}

// FsSymlinkInput is the input of fs_symlink.
type FsSymlinkInput struct {
	Path      string `json:"path" jsonschema:"path of the new symbolic link; the parent directory must exist"`
	Target    string `json:"target" jsonschema:"literal link text with forward slashes (converted to backslashes on Windows); may be relative or absolute"`
	Overwrite bool   `json:"overwrite,omitempty" jsonschema:"remove an existing file or link before creating the link; never replace a directory"`
}

// FsSymlinkOutput is the output of fs_symlink.
type FsSymlinkOutput struct {
	Path     string `json:"path" jsonschema:"absolute path of the created symbolic link"`
	Target   string `json:"target" jsonschema:"link text written with the target OS path separators"`
	Replaced bool   `json:"replaced" jsonschema:"true if an existing entry was replaced"`
}

// fsSymlink checks path against the write rules but leaves target unchecked: a write through the
// link is checked against the resolved path at the time of that write, as for links fs_copy makes.
func (d *Deps) fsSymlink(ctx context.Context, _ *mcp.CallToolRequest, in FsSymlinkInput) (*mcp.CallToolResult, FsSymlinkOutput, error) {
	if in.Path == "" || in.Target == "" {
		return nil, FsSymlinkOutput{}, failure.Errorf(failure.Invalid, "path and target are required")
	}
	if strings.ContainsRune(in.Target, 0) {
		return nil, FsSymlinkOutput{}, failure.Errorf(failure.Invalid, "target cannot contain a NUL byte")
	}
	var err error
	if in.Path, err = policy.CleanEntry(in.Path); err != nil {
		return nil, FsSymlinkOutput{}, err
	}
	out := FsSymlinkOutput{Path: absPath(in.Path), Target: filepath.FromSlash(in.Target)}
	// Inspect the link itself, even if it is dangling or points to a directory.
	// When overwrite removes the recorded entry, do not compare it again: the record
	// still describes the entry that was just removed on purpose.
	if info, err := os.Lstat(in.Path); err == nil {
		if info.IsDir() {
			return nil, FsSymlinkOutput{}, failure.Errorf(failure.Invalid, "%s is a directory; choose a different link path", in.Path)
		}
		if !in.Overwrite {
			return nil, FsSymlinkOutput{}, failure.Errorf(failure.Invalid, "%s already exists; set overwrite to replace it", in.Path)
		}
		if err := guard(ctx, in.Path); err != nil {
			return nil, FsSymlinkOutput{}, err
		}
		if err := os.Remove(in.Path); err != nil {
			return nil, FsSymlinkOutput{}, err
		}
		out.Replaced = true
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, FsSymlinkOutput{}, err
	} else if err := guard(ctx, in.Path); err != nil {
		return nil, FsSymlinkOutput{}, err
	}
	if err := os.Symlink(out.Target, in.Path); err != nil {
		const errorPrivilegeNotHeld = syscall.Errno(1314) // Windows ERROR_PRIVILEGE_NOT_HELD
		if runtime.GOOS == "windows" && errors.Is(err, errorPrivilegeNotHeld) {
			return nil, FsSymlinkOutput{}, fmt.Errorf("%w; run as administrator or enable Windows Developer Mode to create symbolic links", err)
		}
		return nil, FsSymlinkOutput{}, err
	}
	return nil, out, nil
}

// FsRemoveInput is the input of fs_remove.
type FsRemoveInput struct {
	Path      string `json:"path" jsonschema:"file, symlink (unlinked without following) or directory to delete"`
	Recursive bool   `json:"recursive,omitempty" jsonschema:"delete a non-empty directory and all its contents"`
	MissingOK bool   `json:"missing_ok,omitempty" jsonschema:"succeed if path does not exist"`
}

// FsRemoveOutput is the output of fs_remove.
type FsRemoveOutput struct {
	Path    string `json:"path"`
	Removed bool   `json:"removed" jsonschema:"false if path did not exist (missing_ok)"`
	Type    string `json:"type,omitempty" jsonschema:"file, dir, symlink or other"`
}

func (d *Deps) fsRemove(ctx context.Context, _ *mcp.CallToolRequest, in FsRemoveInput) (*mcp.CallToolResult, FsRemoveOutput, error) {
	if in.Path == "" {
		return nil, FsRemoveOutput{}, failure.Errorf(failure.Invalid, "path is required")
	}
	// Operate on the cleaned entry: "link/" would make the OS follow the link, while the policy check
	// and protectedPath judge the link entry itself.
	var err error
	if in.Path, err = policy.CleanEntry(in.Path); err != nil {
		return nil, FsRemoveOutput{}, err
	}
	out := FsRemoveOutput{Path: absPath(in.Path)}
	// A target that vanished or appeared since the check is refused here, before the
	// not-exist result is treated as the outcome of the removal.
	if err := guard(ctx, in.Path); err != nil {
		return nil, FsRemoveOutput{}, err
	}
	info, err := os.Lstat(in.Path)
	if errors.Is(err, fs.ErrNotExist) && in.MissingOK {
		return nil, out, nil
	} else if err != nil {
		return nil, FsRemoveOutput{}, err
	}
	if protectedPath(out.Path) {
		return nil, FsRemoveOutput{}, failure.Errorf(failure.Denied, "refusing to remove %s (file system root or home directory)", out.Path)
	}
	out.Type = fswalk.Kind(info.Mode())
	if err := guard(ctx, in.Path); err != nil {
		return nil, FsRemoveOutput{}, err
	}
	if info.IsDir() && in.Recursive {
		err = removeTree(ctx, in.Path)
	} else {
		err = os.Remove(in.Path)
		if err != nil && info.IsDir() {
			if ents, rerr := os.ReadDir(in.Path); rerr == nil && len(ents) > 0 {
				err = failure.Errorf(failure.Invalid, "%s is a non-empty directory (%d entries); set recursive to delete it with its contents", in.Path, len(ents))
			}
		}
	}
	if err != nil {
		return nil, FsRemoveOutput{}, err
	}
	out.Removed = true
	return nil, out, nil
}

// prepareDestination checks the destination's parent directory and any existing file.
func prepareDestination(dst string, overwrite, makeDirs bool) error {
	if info, err := os.Lstat(dst); err == nil {
		switch {
		case !overwrite:
			return failure.Errorf(failure.Invalid, "%s already exists; set overwrite to replace it", dst)
		case info.IsDir():
			return failure.Errorf(failure.Invalid, "%s is an existing directory; remove it first with fs_remove", dst)
		}
		return nil
	}
	parent := filepath.Dir(dst)
	if makeDirs {
		return os.MkdirAll(parent, 0o755)
	}
	if info, err := os.Stat(parent); err != nil {
		return failure.Errorf(failure.Missing, "parent directory %s does not exist; set make_dirs to create it", parent)
	} else if !info.IsDir() {
		return failure.Errorf(failure.Invalid, "%s is not a directory", parent)
	}
	return nil
}

type copyStats struct {
	files, dirs, links int
	bytes              int64
}

// copyTree copies src to dst. Directories are copied with their contents; symbolic links are
// recreated, not followed. It stops when ctx ends. When it stops early or fails, it removes what it
// created, newest first; a file it was replacing stays as it was, since replacements are written
// beside the file and renamed over it at the end.
func copyTree(ctx context.Context, src, dst string, info fs.FileInfo, overwrite bool) (copyStats, error) {
	return copyTreeProgress(ctx, src, dst, info, overwrite, nil)
}

// copyProgress reports the bytes copied of the total as progress notifications, with the name of
// the file being copied. A nil copyProgress, or one without a progress token, reports nothing.
type copyProgress struct {
	p     *progress
	total int64 // bytes of all regular files, counted before the copy
	done  int64
}

// advance adds n copied bytes of the file named name; the notifications follow the progress interval.
func (cp *copyProgress) advance(n int64, name string) {
	if cp == nil || cp.p == nil {
		return
	}
	cp.done += n
	cp.p.report(float64(cp.done), float64(cp.total), "copying "+name, false)
}

// finish sends the last notification, which is not held back by the interval.
func (cp *copyProgress) finish() {
	if cp == nil || cp.p == nil {
		return
	}
	cp.p.report(float64(cp.done), float64(cp.total), fmt.Sprintf("copied %d of %d bytes", cp.done, cp.total), true)
}

// progressWriter passes writes to w and reports the bytes written to cp under name.
type progressWriter struct {
	w    io.Writer
	cp   *copyProgress
	name string
}

func (pw progressWriter) Write(b []byte) (int, error) {
	n, err := pw.w.Write(b)
	pw.cp.advance(int64(n), pw.name)
	return n, err
}

// copyTreeProgress is copyTree that reports progress to cp (nil: none).
func copyTreeProgress(ctx context.Context, src, dst string, info fs.FileInfo, overwrite bool, cp *copyProgress) (copyStats, error) {
	c := &copier{ctx: ctx, overwrite: overwrite, progress: cp}
	err := c.tree(src, dst, info)
	if err != nil {
		for i := len(c.created) - 1; i >= 0; i-- {
			os.Remove(c.created[i])
		}
	}
	if err == nil {
		cp.finish()
	}
	return c.st, err
}

// copier copies one tree and records what it creates.
type copier struct {
	ctx       context.Context
	overwrite bool
	st        copyStats
	progress  *copyProgress
	created   []string // files, links and directories this copy created, in order
}

func (c *copier) tree(src, dst string, info fs.FileInfo) error {
	switch {
	case info.Mode()&fs.ModeSymlink != 0:
		return c.symlink(src, dst)
	case info.Mode().IsRegular():
		return c.file(src, dst, info)
	case !info.IsDir():
		return failure.Errorf(failure.Invalid, "%s is not a regular file, directory or symbolic link", src)
	}
	return filepath.WalkDir(src, func(path string, de fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if err := c.ctx.Err(); err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, path)
		target := filepath.Join(dst, rel)
		info, err := de.Info()
		if err != nil {
			return err
		}
		switch {
		case de.IsDir():
			return c.dir(target, info.Mode().Perm()|0o700)
		case de.Type()&fs.ModeSymlink != 0:
			return c.symlink(path, target)
		case de.Type().IsRegular():
			return c.file(path, target, info)
		}
		return nil // Skip device files and the like.
	})
}

// dir creates the directory dst with perm, whatever the umask is, or accepts one that already
// exists and leaves its permissions as they are. An existing file or symbolic link (even one to a
// directory) is an error: files written below it would land wherever the link points.
func (c *copier) dir(dst string, perm fs.FileMode) error {
	if err := guard(c.ctx, dst); err != nil {
		return err
	}
	err := os.Mkdir(dst, perm)
	if err == nil {
		if made, err := os.Lstat(dst); err == nil && runtime.GOOS != "windows" {
			// Give back the bits that the umask removed, and keep a setgid bit inherited from the
			// parent. Not every file system has permissions, so a failure is no error.
			_ = os.Chmod(dst, perm|made.Mode()&fs.ModeSetgid)
		}
		c.created = append(c.created, dst)
		c.st.dirs++
		return nil
	}
	if !errors.Is(err, fs.ErrExist) {
		return err
	}
	if info, lerr := os.Lstat(dst); lerr != nil || !info.IsDir() {
		return failure.Errorf(failure.Invalid, "%s exists and is not a directory", dst)
	}
	return nil
}

// file copies a regular file. A new file is written in place; an existing one (with overwrite) is
// written to a temporary file beside it and renamed over it, which also replaces a symbolic link
// instead of writing through it. The copy gets the permissions of the source, whatever the umask is.
func (c *copier) file(src, dst string, info fs.FileInfo) error {
	if err := c.ctx.Err(); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	_, lerr := os.Lstat(dst)
	replace := lerr == nil && c.overwrite
	var out *os.File
	if replace {
		out, err = createTemp(dst, info.Mode().Perm())
	} else {
		// A destination this call recorded is compared before the exclusive create.
		// Nested paths were not recorded, and the check does nothing for them.
		if err := guard(c.ctx, dst); err != nil {
			return err
		}
		out, err = os.OpenFile(dst, os.O_WRONLY|os.O_CREATE|os.O_EXCL, info.Mode().Perm())
		if err == nil {
			c.created = append(c.created, dst)
		}
	}
	if err != nil {
		return err
	}
	var w io.Writer = out
	if c.progress != nil {
		w = progressWriter{w: out, cp: c.progress, name: filepath.Base(src)}
	}
	n, err := copyContext(c.ctx, w, in)
	if err == nil && runtime.GOOS != "windows" {
		_ = out.Chmod(info.Mode().Perm()) // the bits that the umask removed; not every file system has them
	}
	if cerr := out.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		os.Chtimes(out.Name(), info.ModTime(), info.ModTime())
		if replace {
			if err = guard(c.ctx, dst); err == nil {
				err = os.Rename(out.Name(), dst)
			}
		}
	}
	if err != nil {
		if replace {
			os.Remove(out.Name())
		}
		return err
	}
	c.st.files++
	c.st.bytes += n
	return nil
}

func (c *copier) symlink(src, dst string) error {
	target, err := os.Readlink(src)
	if err != nil {
		return err
	}
	// When overwrite removes the recorded entry, do not compare it again afterwards.
	removed := false
	if c.overwrite {
		if info, err := os.Lstat(dst); err == nil && !info.IsDir() {
			if err := guard(c.ctx, dst); err != nil {
				return err
			}
			os.Remove(dst)
			removed = true
		}
	}
	if !removed {
		if err := guard(c.ctx, dst); err != nil {
			return err
		}
	}
	if err := os.Symlink(target, dst); err != nil {
		return err
	}
	c.created = append(c.created, dst)
	c.st.links++
	return nil
}

// copyContext copies src to dst in 1 MiB steps, stopping when ctx ends.
func copyContext(ctx context.Context, dst io.Writer, src io.Reader) (int64, error) {
	buf := make([]byte, 1<<20)
	var n int64
	for {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		r, err := src.Read(buf)
		if r > 0 {
			w, werr := dst.Write(buf[:r])
			n += int64(w)
			if werr != nil {
				return n, werr
			}
		}
		if err == io.EOF {
			return n, nil
		}
		if err != nil {
			return n, err
		}
	}
}

// treeBytes returns the total size of the regular files of a copy of src.
func treeBytes(src string, info fs.FileInfo) (int64, error) {
	if !info.IsDir() {
		if info.Mode().IsRegular() {
			return info.Size(), nil
		}
		return 0, nil
	}
	var total int64
	err := filepath.WalkDir(src, func(path string, de fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if de.Type().IsRegular() {
			fi, err := de.Info()
			if err != nil {
				return err
			}
			total += fi.Size()
		}
		return nil
	})
	return total, err
}

// removeTree removes path and, for a directory, everything below it, checking ctx before each
// entry. Symbolic links and junctions are removed, not followed. What it removed stays removed.
func removeTree(ctx context.Context, path string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	info, err := os.Lstat(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	if info.IsDir() {
		entries, err := os.ReadDir(path)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if err := removeTree(ctx, filepath.Join(path, e.Name())); err != nil {
				return err
			}
		}
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}

// isWithin reports whether path is dir or below it.
func isWithin(path, dir string) bool {
	return policy.Within(absPath(path), absPath(dir))
}

// protectedPath reports whether path must not be removed (a file system root or the home directory).
func protectedPath(abs string) bool { return policy.Protected(abs) }
