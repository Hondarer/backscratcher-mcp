package bridge

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	xfer "github.com/hondarer/backscratcher-mcp/internal/transfer"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

func (t *transfer) pull(ctx context.Context, req *mcp.CallToolRequest, in TransferInput) (*mcp.CallToolResult, TransferOutput, error) {
	start := time.Now()
	if in.LocalPath == "" || in.RemotePath == "" {
		return nil, TransferOutput{}, failure.Errorf(failure.Invalid, "local_path and remote_path are required")
	}
	parallel, err := in.parallelism()
	if err != nil {
		return nil, TransferOutput{}, err
	}
	rstat, rexists, err := t.remoteStat(ctx, in.RemotePath)
	if err != nil {
		return nil, TransferOutput{}, err
	}
	if !rexists {
		return nil, TransferOutput{}, failure.Errorf(failure.Missing, "remote %s does not exist", in.RemotePath)
	}
	if rstat != "file" && rstat != "dir" {
		return nil, TransferOutput{}, failure.Errorf(failure.Invalid, "remote %s is a %s, not a file or directory", in.RemotePath, rstat)
	}
	isDir := rstat == "dir"
	dest := in.LocalPath
	if !isDir {
		if fi, err := os.Stat(dest); (err == nil && fi.IsDir()) || strings.HasSuffix(dest, "/") || strings.HasSuffix(dest, string(filepath.Separator)) {
			dest = filepath.Join(dest, path.Base(filepath.ToSlash(in.RemotePath)))
		}
	}
	// A file replaces dest by rename (an entry); a directory is written into, through a link if it is one.
	check := t.local.CheckWriteEntry
	if isDir {
		check = t.local.CheckWrite
	}
	if err := check(dest); err != nil {
		return nil, TransferOutput{}, err
	}
	if fi, err := os.Stat(dest); err == nil && fi.IsDir() != isDir {
		return nil, TransferOutput{}, failure.Errorf(failure.Invalid, "local %s exists and is not a %s", dest, rstat)
	}

	// The target lists what exclude matches without walking or hashing it. The lists are filtered
	// again below, so that a target that ignores exclude transfers nothing it should skip.
	m, err := t.manifestTree(ctx, in.RemotePath, in.Exclude)
	if err != nil {
		return nil, TransferOutput{}, err
	}
	// The source entries for delete, taken before exclude filters the lists in place.
	var source sourceTree
	if isDir && in.Delete {
		files := make([]string, len(m.Files))
		for i, e := range m.Files {
			files[i] = e.Path
		}
		links := make([]string, len(m.Links))
		for i, l := range m.Links {
			links[i] = l.Path
		}
		source = newSourceTree(m.Dirs, files, links, m.Others)
	}
	entries := m.Files
	out := TransferOutput{Source: in.RemotePath, Destination: absPath(dest)}
	if isDir {
		entries = slices.DeleteFunc(entries, func(e wire.ManifestEntry) bool { return excluded(e.Path, in.Exclude) })
		dirs := slices.DeleteFunc(m.Dirs, func(d string) bool { return excluded(d, in.Exclude) })
		t.pullDirs(&out, in.DryRun, dest, entries, dirs)
	}
	results := make([]FileResult, len(entries))
	for i, e := range entries {
		results[i] = FileResult{Path: e.Path, Bytes: e.Size}
	}
	err = out.runFiles(ctx, req, parallel, "fetching", results, func(i int, r FileResult, report func(int64)) FileResult {
		e := entries[i]
		src, target := in.RemotePath, dest
		if isDir {
			// The target is untrusted: its paths must stay inside dest, and each file is checked
			// against --transfer-allow-path (which also resolves symlinks already present in dest).
			if !filepath.IsLocal(filepath.FromSlash(e.Path)) {
				r.Result, r.Error = "error", fmt.Sprintf("remote path %q is not a path inside the destination", e.Path)
				return r
			}
			src = strings.TrimRight(in.RemotePath, `/\`) + "/" + e.Path
			target = filepath.Join(dest, filepath.FromSlash(e.Path))
			if err := t.local.CheckWriteEntry(target); err != nil {
				r.Result, r.Error = "error", err.Error()
				return r
			}
		}
		var linked bool
		if isDir {
			fi, err := os.Lstat(target)
			linked = err == nil && fi.Mode()&fs.ModeSymlink != 0
		}
		if linked {
			r.Result, r.Error = transferResult(in, true, false, "remote file")
		} else {
			local, err := hashLocal(target)
			r.Result, r.Error = transferResult(in, err == nil, local == e.SHA256, "remote file")
		}
		if r.Result == "" {
			var err error
			if r.ResumedBytes, err = t.fetchFile(ctx, src, fileDestination{path: target, replaceLink: linked}, e, report); err != nil {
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
	if isDir {
		for _, l := range m.Links {
			if err := ctx.Err(); err != nil {
				return nil, TransferOutput{}, err
			}
			if !excluded(l.Path, in.Exclude) {
				out.add(t.pullLink(in, dest, l))
			}
		}
		if in.Delete {
			if err := t.pullDelete(ctx, &out, in, dest, source, m.Skipped); err != nil {
				return nil, TransferOutput{}, err
			}
		}
	}
	out.finish(start)
	return nil, out, nil
}

// pullDirs creates in dest the directories without files to fetch (see emptyDirs) that do not
// exist there yet, before the files are fetched, and counts them in out.Dirs. The target is
// untrusted: each directory must stay inside dest and pass --transfer-allow-path, as each file
// does. A directory that fails the checks or cannot be created is reported as an error.
func (t *transfer) pullDirs(out *TransferOutput, dryRun bool, dest string, entries []wire.ManifestEntry, dirs []string) {
	files := make([]string, len(entries))
	for i, e := range entries {
		files[i] = e.Path
	}
	for _, d := range emptyDirs(dirs, files) {
		target := dest
		if d != "" {
			if !filepath.IsLocal(filepath.FromSlash(d)) {
				out.add(dirResult(d, fmt.Errorf("remote path %q is not a path inside the destination", d)))
				continue
			}
			target = filepath.Join(dest, filepath.FromSlash(d))
		}
		if err := t.local.CheckWrite(target); err != nil {
			out.add(dirResult(d, err))
			continue
		}
		if fi, err := os.Stat(target); err == nil {
			if !fi.IsDir() {
				out.add(dirResult(d, fmt.Errorf("%s exists and is not a directory", target)))
			}
			continue
		}
		if !dryRun {
			if err := os.MkdirAll(target, 0o755); err != nil {
				out.add(dirResult(d, err))
				continue
			}
		}
		out.Dirs++
	}
}

// fetchFile downloads a file in one stream to a temporary path, verifies its SHA-256, and renames it
// into place. It continues a partial file that an interrupted transfer left, unless the partial file
// is empty or larger than the remote file, and returns the bytes it did not read again. The target
// compares the start of the partial file with its own before it continues (and the verification of
// the whole file would find a difference too); when they differ the download starts over. The partial
// file is removed on failure, unless the transfer was interrupted.
func (t *transfer) fetchFile(ctx context.Context, src string, dst fileDestination, e wire.ManifestEntry, onProgress func(int64)) (int64, error) {
	if err := os.MkdirAll(filepath.Dir(dst.path), 0o755); err != nil {
		return 0, err
	}
	part := dst.path + partSuffix
	f, resume, err := openPart(part, e.Size)
	if err != nil {
		return 0, err
	}
	fail := func(err error) (int64, error) {
		f.Close()
		if !interrupted(ctx, err) {
			os.Remove(part)
		}
		return resume, err
	}
	h := sha256.New()
	if resume > 0 {
		// The partial file is hashed while positioning at its end, for the final verification.
		if _, err := io.CopyN(h, f, resume); err != nil {
			return fail(err)
		}
		onProgress(resume)
	}
	off := resume
	var pulled xfer.Pulled
	// A partial file that already holds the whole file needs no read.
	if resume == 0 || resume < e.Size {
		req := xfer.PullRequest{Path: src, Offset: off}
		if off > 0 {
			req.PrefixSHA256 = hex.EncodeToString(h.Sum(nil))
		}
		w := &progressWriter{w: io.MultiWriter(f, h), off: off, report: onProgress}
		pulled, err = t.client.Pull(ctx, req, w)
		var re *xfer.RemoteError
		if err != nil && off > 0 && errors.As(err, &re) {
			// The target does not hold what the partial file holds: start over.
			if err := f.Truncate(0); err != nil {
				return fail(err)
			}
			if _, err := f.Seek(0, io.SeekStart); err != nil {
				return fail(err)
			}
			h.Reset()
			off, resume = 0, 0
			onProgress(0)
			w = &progressWriter{w: io.MultiWriter(f, h), report: onProgress}
			pulled, err = t.client.Pull(ctx, xfer.PullRequest{Path: src}, w)
		}
		if err != nil {
			return fail(err)
		}
	}
	if err := f.Close(); err != nil {
		os.Remove(part)
		return resume, err
	}
	sum := hex.EncodeToString(h.Sum(nil))
	if sum != e.SHA256 || (pulled.SHA256 != "" && sum != pulled.SHA256) {
		os.Remove(part)
		return resume, errors.New("verify: SHA-256 of the local copy does not match (the remote file may have changed while fetching or since an interrupted fetch; the next transfer starts over)")
	}
	if runtime.GOOS != "windows" {
		var perm uint32
		if _, err := fmt.Sscanf(e.Mode, "%o", &perm); err == nil && perm != 0 {
			os.Chmod(part, fs.FileMode(perm))
		} else {
			os.Chmod(part, 0o644)
		}
	}
	modTime, err := time.Parse(time.RFC3339Nano, e.ModTime)
	if err != nil {
		os.Remove(part)
		return resume, fmt.Errorf("invalid manifest mod_time: %w", err)
	}
	// Set the time on the verified partial file before the rename, so the target never has the
	// transfer time; files reported as unchanged are not reached here and keep their time.
	if err := os.Chtimes(part, modTime, modTime); err != nil {
		os.Remove(part)
		return resume, fmt.Errorf("set mod_time: %w", err)
	}
	if dst.replaceLink && runtime.GOOS == "windows" {
		if err := os.Remove(dst.path); err != nil {
			os.Remove(part)
			return resume, err
		}
	}
	if err := os.Rename(part, dst.path); err != nil {
		os.Remove(part)
		return resume, err
	}
	return resume, nil
}

// progressWriter reports the position of the download as the bytes arrive.
type progressWriter struct {
	w      io.Writer
	off    int64
	report func(int64)
}

func (p *progressWriter) Write(b []byte) (int, error) {
	n, err := p.w.Write(b)
	p.off += int64(n)
	p.report(p.off)
	return n, err
}

// openPart opens the local partial file of a pull, positioned at its start, and returns the length
// it continues from: the length of a partial file that is not empty and not larger than size.
// Otherwise the partial file is removed and created again empty, and the length is 0.
func openPart(part string, size int64) (*os.File, int64, error) {
	if fi, err := os.Stat(part); err == nil && fi.Mode().IsRegular() {
		if n := fi.Size(); n > 0 && n <= size {
			f, err := os.OpenFile(part, os.O_RDWR, 0)
			return f, n, err
		}
		if err := os.Remove(part); err != nil {
			return nil, 0, err
		}
	}
	f, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	return f, 0, err
}
