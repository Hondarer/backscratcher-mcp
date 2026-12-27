package bridge

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/fswalk"
	xfer "github.com/hondarer/backscratcher-mcp/internal/transfer"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

func (t *transfer) push(ctx context.Context, req *mcp.CallToolRequest, in TransferInput) (*mcp.CallToolResult, TransferOutput, error) {
	start := time.Now()
	if in.LocalPath == "" || in.RemotePath == "" {
		return nil, TransferOutput{}, failure.Errorf(failure.Invalid, "local_path and remote_path are required")
	}
	parallel, err := in.parallelism()
	if err != nil {
		return nil, TransferOutput{}, err
	}
	if err := t.local.CheckRead(in.LocalPath); err != nil {
		return nil, TransferOutput{}, err
	}
	info, err := os.Stat(in.LocalPath)
	if err != nil {
		return nil, TransferOutput{}, err
	}
	dest, rexists, err := t.pushDestination(ctx, in.LocalPath, in.RemotePath, info.IsDir())
	if err != nil {
		return nil, TransferOutput{}, err
	}
	files, dirs, links, err := localFiles(in.LocalPath, info, in.Exclude)
	if err != nil {
		return nil, TransferOutput{}, err
	}

	remote := map[string]wire.ManifestEntry{}
	remoteDirs := map[string]bool{}
	remoteLinks := map[string]string{}
	var m wire.FsManifestOutput
	if rexists {
		m, err = t.manifestTree(ctx, dest, in.Exclude)
		if err != nil {
			return nil, TransferOutput{}, err
		}
		for _, e := range m.Files {
			if !info.IsDir() {
				e.Path = filepath.Base(in.LocalPath)
			}
			remote[e.Path] = e
		}
		if info.IsDir() {
			remoteDirs = fileDirs(slices.Collect(maps.Keys(remote)))
			remoteDirs[""] = true
			for _, d := range m.Dirs {
				remoteDirs[d] = true
			}
			for _, l := range m.Links {
				remoteLinks[l.Path] = l.Target
			}
		}
	}

	if !in.DryRun {
		if err := t.checkRemoteSpace(ctx, dest, pushBytes(files, remote)); err != nil {
			return nil, TransferOutput{}, err
		}
	}

	out := TransferOutput{Source: absPath(in.LocalPath), Destination: dest}
	if info.IsDir() {
		t.pushDirs(ctx, &out, in.DryRun, dest, files, dirs, remoteDirs)
	}
	results := make([]FileResult, len(files))
	for i, f := range files {
		results[i] = FileResult{Path: f.rel, Bytes: f.size}
	}
	err = out.runFiles(ctx, req, parallel, "sending", results, func(i int, r FileResult, report func(int64)) FileResult {
		f := files[i]
		target := dest
		if info.IsDir() {
			target = strings.TrimRight(dest, `/\`) + "/" + f.rel
		}
		if info.IsDir() && !f.mode.IsRegular() {
			r.Result = "skipped"
			return r
		}
		sum, err := hashLocal(f.full)
		if err != nil {
			r.Result, r.Error = "error", err.Error()
			return r
		}
		e, exists := remote[f.rel]
		_, linked := remoteLinks[f.rel]
		r.Result, r.Error = transferResult(in, exists || linked, !linked && e.SHA256 == sum, "local file")
		if r.Result == "" {
			// A directory's manifest already lists the partial files inside it, and a missing
			// directory holds none, so only a single file needs its own check.
			part := remote[f.rel+partSuffix]
			if !info.IsDir() {
				if entries, err := t.manifest(ctx, target+partSuffix); err == nil && len(entries) == 1 {
					part = entries[0]
				}
			}
			part = resumablePart(f, part)
			r.ResumedBytes = part.Size
			if err := t.sendFile(ctx, f, fileDestination{path: target, replaceLink: linked}, sum, part, report); err != nil {
				r.Result, r.Error = "error", err.Error()
			} else {
				r.Result = "sent"
			}
		}
		return r
	})
	if err != nil {
		return nil, TransferOutput{}, err
	}
	for _, l := range links {
		if err := ctx.Err(); err != nil {
			return nil, TransferOutput{}, err
		}
		_, file := remote[l.Path]
		target, linked := remoteLinks[l.Path]
		existing := linkDestination{exists: file || linked, dir: remoteDirs[l.Path], target: target}
		out.add(t.pushLink(ctx, in, dest, l, existing))
	}
	if in.Delete && info.IsDir() && rexists {
		// Files include the special files reported as skipped, and links the skipped links.
		nondirs := make([]string, 0, len(files)+len(links))
		for _, f := range files {
			nondirs = append(nondirs, f.rel)
		}
		for _, l := range links {
			nondirs = append(nondirs, l.Path)
		}
		remote := destTree{dirs: m.Dirs, others: m.Others}
		for _, e := range m.Files {
			remote.files = append(remote.files, e.Path)
		}
		for _, l := range m.Links {
			remote.links = append(remote.links, l.Path)
		}
		if err := t.pushDelete(ctx, &out, in, dest, newSourceTree(dirs, nondirs), remote, m.Skipped); err != nil {
			return nil, TransferOutput{}, err
		}
	}
	out.finish(start)
	return nil, out, nil
}

// pushDestination resolves where a push writes on the target. A file sent to a directory or to a
// path ending in a separator lands inside it under its own name. exists reports whether dest is
// already present with the matching type; a mismatched type is an error.
func (t *transfer) pushDestination(ctx context.Context, localPath, remotePath string, isDir bool) (dest string, exists bool, err error) {
	dest = remotePath
	rstat, exists, err := t.remoteStat(ctx, dest)
	if err != nil {
		return "", false, err
	}
	if !isDir && (strings.HasSuffix(dest, "/") || strings.HasSuffix(dest, `\`) || (exists && rstat == "dir")) {
		dest = strings.TrimRight(dest, `/\`) + "/" + filepath.Base(localPath)
		if rstat, exists, err = t.remoteStat(ctx, dest); err != nil {
			return "", false, err
		}
	}
	switch {
	case exists && isDir && rstat != "dir":
		return "", false, failure.Errorf(failure.Invalid, "remote %s exists and is not a directory", dest)
	case exists && !isDir && rstat != "file":
		return "", false, failure.Errorf(failure.Invalid, "remote %s exists and is not a file", dest)
	}
	return dest, exists, nil
}

// localFiles lists a single file or the entries below a directory that exclude does not skip.
// Keep links separate so they are created last: file writes then never go through a link just
// created, and on Windows a link to a directory gets its kind while its target exists. Other
// special files get skipped rows.
func localFiles(root string, info fs.FileInfo, exclude []string) (files []localFile, dirs []string, links []wire.ManifestLink, err error) {
	if !info.IsDir() {
		return []localFile{{rel: filepath.Base(root), full: root, size: info.Size(), mode: info.Mode(), modTime: info.ModTime()}}, nil, nil, nil
	}
	err = fswalk.Walk(root, func(p string, de fs.DirEntry, err error) error { // follows a linked root
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if rel == "." {
			return nil
		}
		if excluded(rel, exclude) {
			if de.IsDir() {
				return fs.SkipDir
			}
			return nil
		}
		if de.IsDir() {
			dirs = append(dirs, rel)
			return nil
		}
		fi, err := de.Info()
		if err != nil {
			return err
		}
		if fi.Mode()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(p)
			if err != nil {
				return err
			}
			links = append(links, wire.ManifestLink{Path: rel, Target: filepath.ToSlash(target)})
			return nil
		}
		files = append(files, localFile{rel: rel, full: p, size: fi.Size(), mode: fi.Mode(), modTime: fi.ModTime()})
		return nil
	})
	return files, dirs, links, err
}

// fileDirs returns every directory that holds one of files at any depth, as slash-separated paths
// relative to the root, with "" for the root itself (when there is any file).
func fileDirs(files []string) map[string]bool {
	held := map[string]bool{}
	for _, f := range files {
		for d := f; d != ""; {
			if d = path.Dir(d); d == "." {
				d = ""
			}
			if held[d] {
				break // its parents are already marked
			}
			held[d] = true
		}
	}
	return held
}

// emptyDirs returns the directories that a directory transfer creates explicitly: those of dirs,
// and the root (""), that hold none of files at any depth. Writing a file creates the directories
// above it, so a directory that holds a file needs no call of its own. The result is sorted, so a
// parent comes before its children.
func emptyDirs(dirs, files []string) []string {
	held := fileDirs(files)
	var empty []string
	if !held[""] {
		empty = append(empty, "")
	}
	for _, d := range dirs {
		if !held[d] {
			empty = append(empty, d)
		}
	}
	slices.Sort(empty)
	return slices.Compact(empty)
}

// isParentDir reports whether the slash-separated directory p ("" for the root) is above c.
func isParentDir(p, c string) bool {
	return c != p && (p == "" || strings.HasPrefix(c, p+"/"))
}

// dirResult is the entry of a directory that could not be created. The root is reported as ".".
func dirResult(rel string, err error) FileResult {
	return FileResult{Path: cmp.Or(rel, "."), Result: "error", Error: err.Error()}
}

// pushDirs creates on the target the directories without files to send (see emptyDirs) that do
// not exist there yet, before the files are sent, and counts them in out.Dirs. A directory exists
// when the manifest of dest lists it or a file below it. fs_mkdir creates the missing parents, so
// only the directories that are not above another one to create are called. A directory that
// cannot be created is reported as an error; the other directories and the files go on.
func (t *transfer) pushDirs(ctx context.Context, out *TransferOutput, dryRun bool, dest string, files []localFile, dirs []string, existing map[string]bool) {
	var send []string
	for _, f := range files {
		if f.mode.IsRegular() {
			send = append(send, f.rel)
		}
	}
	var create []string
	for _, d := range emptyDirs(dirs, send) {
		if !existing[d] {
			create = append(create, d)
		}
	}
	if dryRun {
		out.Dirs += len(create)
		return
	}
	created := map[string]bool{}
	for _, d := range create {
		if slices.ContainsFunc(create, func(c string) bool { return isParentDir(d, c) }) {
			continue // created with a directory below it
		}
		target := dest
		if d != "" {
			target = strings.TrimRight(dest, `/\`) + "/" + d
		}
		if err := t.client.Mkdir(ctx, target); err != nil {
			out.add(dirResult(d, err))
			continue
		}
		for _, p := range create {
			if p == d || isParentDir(p, d) {
				created[p] = true
			}
		}
	}
	out.Dirs += len(created)
}

// resumablePart returns the partial file's entry, whose size is the resume offset, only if its
// contents match the start of the local file. A zero entry starts a fresh transfer.
func resumablePart(f localFile, part wire.ManifestEntry) wire.ManifestEntry {
	if part.Size <= 0 || part.Size > f.size {
		return wire.ManifestEntry{}
	}
	if sum, err := hashLocalPrefix(f.full, part.Size); err != nil || sum != part.SHA256 {
		return wire.ManifestEntry{}
	}
	return part
}

// hashLocalPrefix returns the SHA-256 of the first n bytes of a local file.
func hashLocalPrefix(p string, n int64) (string, error) {
	f, err := os.Open(p)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.CopyN(h, f, n); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

// interrupted reports whether a transfer failed because the call was cancelled or the connection to
// the target was lost. Such a transfer keeps its partial file, so that the next one continues it.
func interrupted(ctx context.Context, err error) bool {
	return ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || xfer.IsConnError(err)
}

// A file can replace a link only after verification. Windows cannot rename a file
// over a directory symlink, so the link has to be unlinked before that rename.
type fileDestination struct {
	path        string
	replaceLink bool
}

// sendFile uploads a file in one stream to a temporary path next to the destination, which the
// target verifies and renames into place. A resume offset above 0 continues the partial file from
// there. The partial file is removed on failure, unless the transfer was interrupted.
func (t *transfer) sendFile(ctx context.Context, f localFile, dst fileDestination, sum string, resume wire.ManifestEntry, onProgress func(int64)) error {
	src, err := os.Open(f.full)
	if err != nil {
		return err
	}
	defer src.Close()
	req := xfer.PushRequest{
		Path:      dst.path,
		Offset:    resume.Size,
		Size:      f.size,
		ModTime:   f.modTime.UTC().Format(time.RFC3339Nano),
		SHA256:    sum,
		Overwrite: true,
		MakeDirs:  true,
	}
	if runtime.GOOS != "windows" {
		req.Mode = fmt.Sprintf("%04o", f.mode.Perm())
	}
	if _, err := t.client.Push(ctx, req, src, onProgress); err != nil {
		if !interrupted(ctx, err) {
			t.cleanup(dst.path + partSuffix)
		}
		return err
	}
	return nil
}

func (t *transfer) cleanup(remotePath string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = t.client.Remove(ctx, remotePath, true)
}
