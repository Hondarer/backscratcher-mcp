package bridge

import (
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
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
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/jsonrpc"
	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/bytesize"
	"github.com/hondarer/backscratcher-mcp/internal/fswalk"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

const transferInstructions = `This connection goes through backscratcher bridge on your local machine.
- transfer_push copies a local file or directory to the remote host; transfer_pull copies a remote file or directory to this machine.
- Prefer them over fs_read/fs_write for file transfers: contents are sent directly, verified with SHA-256, and bypass your context. Transferred files keep their modification times. Identical files are skipped, making them suitable for syncing.
- local_path is on your local machine (relative to the agent's working directory); remote_path is on the remote host.`

// partSuffix is the temporary suffix used while transferring a file before verification and rename.
const partSuffix = ".backscratcher-part"

// maxListed caps the number of per-file results returned in TransferOutput.
const maxListed = 500

// transfer implements local-to-remote file transfers.
type transfer struct {
	remote *mcp.ClientSession
	local  *policy.Policy
	chunk  int
}

// transferNeeds lists the target tools that transfers call and the inputs of each that they use
// beyond the path. A target that lacks any of them is older than this bridge (or has the files
// group disabled), and the bridge refuses to start rather than keep code for older targets.
var transferNeeds = map[string][]string{
	"fs_read":     {"offset", "max_bytes", "content_encoding"},
	"fs_write":    {"content", "content_encoding", "mode", "offset", "make_dirs", "perm", "mod_time"},
	"fs_stat":     {"follow", "missing_ok"},
	"fs_manifest": {"exclude_dirs", "max_files"},
	"fs_move":     {"destination", "overwrite"},
	"fs_remove":   {"missing_ok"},
	"fs_mkdir":    {},
	"fs_symlink":  {"target", "overwrite"},
}

// transferOutputs lists the outputs of target tools that transfers read and older targets lack.
var transferOutputs = map[string][]string{
	"fs_manifest": {"dirs", "links", "others"},
}

func (t *transfer) init(ctx context.Context) error {
	t.chunk = wire.TransferChunkBytes
	inputs, outputs := map[string]any{}, map[string]any{}
	for tool, err := range t.remote.Tools(ctx, nil) {
		if err != nil {
			return err
		}
		if _, ok := transferNeeds[tool.Name]; ok {
			inputs[tool.Name] = tool.InputSchema
			outputs[tool.Name] = tool.OutputSchema
		}
	}
	var missing, old []string
	for name, props := range transferNeeds {
		schema, ok := inputs[name]
		if !ok {
			missing = append(missing, name)
			continue
		}
		for _, in := range props {
			if !hasProperty(schema, in) {
				old = append(old, "the input "+name+" "+in)
			}
		}
		for _, o := range transferOutputs[name] {
			if !hasProperty(outputs[name], o) {
				old = append(old, "the output "+name+" "+o)
			}
		}
	}
	slices.Sort(missing)
	slices.Sort(old)
	switch {
	case len(missing) > 0 && len(old) > 0:
		return fmt.Errorf("the remote backscratcher does not expose %s and lacks %s (update backscratcher on the remote host to the version of this bridge, or run bridge with --no-transfer)", strings.Join(missing, ", "), strings.Join(old, ", "))
	case len(missing) > 0:
		return fmt.Errorf("the remote backscratcher does not expose %s (needed for transfers; enable the files group or run bridge with --no-transfer)", strings.Join(missing, ", "))
	case len(old) > 0:
		return fmt.Errorf("the remote backscratcher is too old for transfers: it lacks %s (update backscratcher on the remote host to the version of this bridge, or run bridge with --no-transfer)", strings.Join(old, ", "))
	}
	return nil
}

// hasProperty reports whether a JSON Schema object, as decoded from a tools/list result, declares
// the named property.
func hasProperty(schema any, name string) bool {
	s, _ := schema.(map[string]any)
	props, _ := s["properties"].(map[string]any)
	_, ok := props[name]
	return ok
}

func (t *transfer) register(srv *mcp.Server) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:  "transfer_push",
		Title: "Upload to remote",
		Description: "Copy a local file or directory tree to the remote host, directly and verified by SHA-256, without passing the contents through the conversation. " +
			"Files that are already identical on the remote host are skipped, so it also syncs. remote_path is the full target path " +
			"(for a single file, an existing remote directory or a path ending in / receives the file inside it). Replacing a different file or symbolic link requires overwrite. " +
			"Transferred files keep their modification times and executable permissions. Directory transfers create empty directories and preserve relative symbolic links that stay inside the source root, unless excluded. dry_run lists what would be sent.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)},
	}, t.push)
	mcp.AddTool(srv, &mcp.Tool{
		Name:  "transfer_pull",
		Title: "Download from remote",
		Description: "Copy a remote file or directory tree to the local machine, directly and verified by SHA-256, without passing the contents through the conversation. " +
			"Files that are already identical locally are skipped. local_path is the full target path " +
			"(for a single file, an existing local directory or a path ending in / receives the file inside it). Replacing a different file or symbolic link requires overwrite. " +
			"Transferred files keep their modification times. Directory transfers create empty directories and preserve relative symbolic links that stay inside the source root, unless excluded. dry_run lists what would be fetched.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)},
	}, t.pull)
}

// TransferInput defines arguments for transfer_push and transfer_pull.
type TransferInput struct {
	LocalPath  string   `json:"local_path" jsonschema:"path on the local machine (absolute, or relative to the agent's working directory)"`
	RemotePath string   `json:"remote_path" jsonschema:"path on the remote host"`
	Overwrite  bool     `json:"overwrite,omitempty" jsonschema:"replace different files and symbolic links (identical files and matching links are unchanged)"`
	Exclude    []string `json:"exclude,omitempty" jsonschema:"names (globs) of files, symbolic links or directories to skip anywhere in the tree, e.g. [\".git\", \"node_modules\", \"*.pyc\"]"`
	DryRun     bool     `json:"dry_run,omitempty" jsonschema:"only report what would be transferred"`
	Delete     bool     `json:"delete,omitempty" jsonschema:"for a directory transfer, also delete destination files, directories and symbolic links that the source does not have, except entries matching exclude and partial files; nothing is deleted when an entry failed or a listing is incomplete (ignored for a single file)"`
	Parallel   int      `json:"parallel,omitempty" jsonschema:"files transferred concurrently, 1 to 16 (default 4); lower for slow or busy links"`
}

const (
	defaultParallel = 4
	maxParallel     = 16
)

func (in TransferInput) parallelism() (int, error) {
	switch {
	case in.Parallel == 0:
		return defaultParallel, nil
	case in.Parallel < 1 || in.Parallel > maxParallel:
		return 0, fmt.Errorf("parallel must be 1 to %d: %d", maxParallel, in.Parallel)
	}
	return in.Parallel, nil
}

// forEach runs fn(0..n-1) with at most parallel concurrent workers, stopping new launches if ctx is cancelled.
func forEach(ctx context.Context, n, parallel int, fn func(i int)) error {
	sem := make(chan struct{}, parallel)
	var wg sync.WaitGroup
	for i := 0; i < n; i++ {
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			wg.Wait()
			return ctx.Err()
		}
		wg.Add(1)
		go func() {
			defer func() { <-sem; wg.Done() }()
			fn(i)
		}()
	}
	wg.Wait()
	return ctx.Err()
}

// FileResult reports the transfer outcome for a single file, symbolic link or failed directory.
type FileResult struct {
	Path       string `json:"path" jsonschema:"path relative to the source (. for the source itself)"`
	Bytes      int64  `json:"bytes" jsonschema:"file size in bytes, zero for a symbolic link"`
	LinkTarget string `json:"link_target,omitempty" jsonschema:"literal target of a symbolic link with forward slashes, omitted for other entries"`
	Result     string `json:"result" jsonschema:"sent (file copied or link created), unchanged (same file content or link text), exists (differs and overwrite is not set), would-send (dry_run), deleted or would-delete (delete), skipped (absolute or outside-root link target, special file, or delete not done: path . with the reason) or error"`
	Error      string `json:"error,omitempty" jsonschema:"reason for a failure or a skipped link"`
	// ResumedBytes is set only when the file continued a partial copy.
	ResumedBytes int64 `json:"resumed_bytes,omitempty" jsonschema:"bytes not transferred again because the transfer continued the partial file that an interrupted transfer left (omitted when it started from the beginning)"`
}

// TransferOutput summarizes a transfer operation.
type TransferOutput struct {
	Source      string       `json:"source"`
	Destination string       `json:"destination"`
	Transferred int          `json:"transferred" jsonschema:"files and symbolic links sent (or that would be sent with dry_run)"`
	Unchanged   int          `json:"unchanged" jsonschema:"files and symbolic links already identical at the destination"`
	Failed      int          `json:"failed" jsonschema:"files and symbolic links with result exists or error, and directories that could not be created"`
	Bytes       int64        `json:"bytes" jsonschema:"bytes transferred"`
	Deleted     int          `json:"deleted" jsonschema:"entries deleted with delete (or that would be deleted with dry_run)"`
	Dirs        int          `json:"dirs" jsonschema:"directories without files that were created (or that would be created with dry_run); directories that already existed or that hold transferred files are not counted"`
	Files       []FileResult `json:"files" jsonschema:"file and symbolic link results, and an error entry for each directory that could not be created (unchanged entries are omitted when there are many)"`
	Truncated   bool         `json:"truncated,omitempty" jsonschema:"the file list was shortened"`
	DurationMs  int64        `json:"duration_ms"`
}

func (o *TransferOutput) add(r FileResult) {
	switch r.Result {
	case "sent", "would-send":
		o.Transferred++
		if r.Result == "sent" {
			o.Bytes += r.Bytes
		}
	case "unchanged":
		o.Unchanged++
	case "deleted", "would-delete":
		o.Deleted++
	case "exists", "error":
		o.Failed++
	}
	o.Files = append(o.Files, r)
}

// finish shortens a file list longer than maxListed: it omits every unchanged row first, then the
// last sent and would-send rows, so that the rows of failures, skipped entries and deletions stay.
// The rows past maxListed that remain after that are cut.
func (o *TransferOutput) finish(start time.Time) {
	o.DurationMs = time.Since(start).Milliseconds()
	if len(o.Files) > maxListed {
		o.Files = slices.DeleteFunc(o.Files, func(r FileResult) bool { return r.Result == "unchanged" })
		o.Truncated = true
	}
	sent := func(r FileResult) bool { return r.Result == "sent" || r.Result == "would-send" }
	if excess := len(o.Files) - maxListed; excess > 0 {
		keep := -excess // sent rows to keep, from the first
		for _, r := range o.Files {
			if sent(r) {
				keep++
			}
		}
		o.Files = slices.DeleteFunc(o.Files, func(r FileResult) bool {
			if !sent(r) {
				return false
			}
			keep--
			return keep < 0
		})
	}
	if len(o.Files) > maxListed {
		o.Files = o.Files[:maxListed]
	}
	if o.Files == nil {
		o.Files = []FileResult{}
	}
}

// runFiles executes independent files while preserving source order in the output.
// Each worker owns one result; only the cumulative byte count is shared.
func (o *TransferOutput) runFiles(ctx context.Context, req *mcp.CallToolRequest, parallel int, verb string, files []FileResult, copyFile func(int, FileResult, func(int64)) FileResult) error {
	var total int64
	for _, f := range files {
		total += f.Bytes
	}
	var done atomic.Int64
	pr := newProgress(ctx, req)
	err := forEach(ctx, len(files), parallel, func(i int) {
		f := files[i]
		files[i] = copyFile(i, f, func(n int64) {
			pr.report(float64(done.Load()+n), float64(total), fmt.Sprintf("%s %s", verb, f.Path))
		})
		done.Add(f.Bytes)
	})
	if err != nil {
		return err
	}
	for _, r := range files {
		o.add(r)
	}
	return nil
}

// transferResult decides whether a file or link needs copying. An empty result means send it.
func transferResult(in TransferInput, exists, identical bool, source string) (result, reason string) {
	switch {
	case exists && identical:
		return "unchanged", ""
	case exists && !in.Overwrite:
		return "exists", "differs from the " + source + "; set overwrite to replace it"
	case in.DryRun:
		return "would-send", ""
	}
	return "", ""
}

type localFile struct {
	rel     string // slash-separated path relative to source
	full    string
	size    int64
	mode    fs.FileMode
	modTime time.Time
}

func excluded(rel string, patterns []string) bool {
	for _, el := range strings.Split(rel, "/") {
		for _, p := range patterns {
			if ok, _ := path.Match(p, el); ok {
				return true
			}
		}
	}
	return false
}

func (t *transfer) push(ctx context.Context, req *mcp.CallToolRequest, in TransferInput) (*mcp.CallToolResult, TransferOutput, error) {
	start := time.Now()
	if in.LocalPath == "" || in.RemotePath == "" {
		return nil, TransferOutput{}, errors.New("local_path and remote_path are required")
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
		m, err = t.manifestTree(ctx, dest)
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
		return "", false, fmt.Errorf("remote %s exists and is not a directory", dest)
	case exists && !isDir && rstat != "file":
		return "", false, fmt.Errorf("remote %s exists and is not a file", dest)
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
		if err := callRemote(ctx, t.remote, "fs_mkdir", map[string]any{"path": target}, nil); err != nil {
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

// resumablePart keeps the partial file's size and modification time only if its contents
// match the start of the local file. A zero entry starts a fresh transfer.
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
	if ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) || errors.Is(err, mcp.ErrConnectionClosed) {
		return true
	}
	// A call that got neither a tool result nor a JSON-RPC error response lost the connection,
	// whatever error the transport reported for it.
	var ce *callError
	var we *jsonrpc.Error
	return errors.As(err, &ce) && !errors.As(err, &we)
}

// A file can replace a link only after verification. Windows cannot rename a file
// over a directory symlink, so the link has to be unlinked before that rename.
type fileDestination struct {
	path        string
	replaceLink bool
}

// sendFile uploads a file in chunks to a temporary path, verifies its SHA-256, and renames it into
// place. A resume offset above 0 continues the partial file from there. The partial file is removed
// on failure, unless the transfer was interrupted.
func (t *transfer) sendFile(ctx context.Context, f localFile, dst fileDestination, sum string, resume wire.ManifestEntry, onProgress func(int64)) error {
	src, err := os.Open(f.full)
	if err != nil {
		return err
	}
	defer src.Close()
	part := dst.path + partSuffix
	fail := func(err error) error {
		if !interrupted(ctx, err) {
			t.cleanup(part)
		}
		return err
	}
	off := resume.Size
	if off > 0 {
		if _, err := src.Seek(off, io.SeekStart); err != nil {
			return fail(err)
		}
		onProgress(off)
	}
	buf := make([]byte, t.chunk)
	// Every write carries mod_time: a later write would otherwise reset the time set by an earlier one.
	modTime := f.modTime.UTC().Format(time.RFC3339Nano)
	// An empty write creates an empty file or timestamps an already complete partial file.
	for writeEmpty := off == 0 || (off == f.size && resume.ModTime != modTime); ; writeEmpty = false {
		n, rerr := io.ReadFull(src, buf)
		if n > 0 || (writeEmpty && rerr == io.EOF) {
			args := map[string]any{"path": part, "content": base64.StdEncoding.EncodeToString(buf[:n]), "content_encoding": "base64", "mod_time": modTime}
			if off == 0 {
				args["mode"] = "overwrite"
				args["make_dirs"] = true
				if runtime.GOOS != "windows" {
					args["perm"] = fmt.Sprintf("%04o", f.mode.Perm())
				}
			} else {
				args["offset"] = off
			}
			if err := callRemote(ctx, t.remote, "fs_write", args, nil); err != nil {
				return fail(err)
			}
			off += int64(n)
			onProgress(off)
		}
		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
			break
		}
		if rerr != nil {
			return fail(rerr)
		}
	}
	entries, err := t.manifest(ctx, part)
	if err != nil {
		return fail(fmt.Errorf("verify: %w", err))
	}
	if len(entries) != 1 {
		return fail(fmt.Errorf("verify: %d files at %s", len(entries), part))
	}
	if entries[0].SHA256 != sum {
		return fail(errors.New("verify: SHA-256 of the remote copy does not match (the file may have changed while sending)"))
	}
	if dst.replaceLink {
		if err := callRemote(ctx, t.remote, "fs_remove", map[string]any{"path": dst.path}, nil); err != nil {
			return fail(err)
		}
	}
	if err := callRemote(ctx, t.remote, "fs_move", map[string]any{"source": part, "destination": dst.path, "overwrite": true}, nil); err != nil {
		return fail(err)
	}
	return nil
}

func (t *transfer) cleanup(remotePath string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = callRemote(ctx, t.remote, "fs_remove", map[string]any{"path": remotePath, "missing_ok": true}, nil)
}

func (t *transfer) pull(ctx context.Context, req *mcp.CallToolRequest, in TransferInput) (*mcp.CallToolResult, TransferOutput, error) {
	start := time.Now()
	if in.LocalPath == "" || in.RemotePath == "" {
		return nil, TransferOutput{}, errors.New("local_path and remote_path are required")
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
		return nil, TransferOutput{}, fmt.Errorf("remote %s does not exist", in.RemotePath)
	}
	if rstat != "file" && rstat != "dir" {
		return nil, TransferOutput{}, fmt.Errorf("remote %s is a %s, not a file or directory", in.RemotePath, rstat)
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
		return nil, TransferOutput{}, fmt.Errorf("local %s exists and is not a %s", dest, rstat)
	}

	m, err := t.manifestTree(ctx, in.RemotePath)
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

// fetchFile downloads a file in chunks to a temporary path, verifies its SHA-256, and renames it into
// place. It continues a partial file that an interrupted transfer left, unless the partial file is
// empty or larger than the remote file, and returns the bytes it did not read again. The start of
// the partial file is not compared with the remote file, since the target cannot hash a part of a
// file; the verification of the whole file finds a partial file with other contents. The partial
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
	off := resume
	if off > 0 {
		// The partial file is hashed while positioning at its end, for the final verification.
		if _, err := io.CopyN(h, f, off); err != nil {
			return fail(err)
		}
		onProgress(off)
	}
	// A partial file that already holds the whole file needs no read.
	for more := off == 0 || off < e.Size; more; {
		var r struct {
			Content    string `json:"content"`
			EOF        bool   `json:"eof"`
			NextOffset int64  `json:"next_offset"`
		}
		if err := callRemote(ctx, t.remote, "fs_read", map[string]any{"path": src, "content_encoding": "base64", "offset": off, "max_bytes": t.chunk}, &r); err != nil {
			return fail(err)
		}
		b, err := base64.StdEncoding.DecodeString(r.Content)
		if err != nil {
			return fail(err)
		}
		if _, err := f.Write(b); err != nil {
			return fail(err)
		}
		h.Write(b)
		off += int64(len(b))
		onProgress(off)
		more = !r.EOF && len(b) > 0
	}
	if err := f.Close(); err != nil {
		os.Remove(part)
		return resume, err
	}
	if hex.EncodeToString(h.Sum(nil)) != e.SHA256 {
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

// remoteStat returns the type ("file", "dir", "other") of what the remote path resolves to,
// following links as the local side does, and whether it exists. A dangling link does not exist.
func (t *transfer) remoteStat(ctx context.Context, p string) (string, bool, error) {
	var st struct {
		Exists bool `json:"exists"`
		Entry  struct {
			Type string `json:"type"`
		} `json:"entry"`
	}
	if err := callRemote(ctx, t.remote, "fs_stat", map[string]any{"path": strings.TrimRight(p, `/\`), "follow": true, "missing_ok": true}, &st); err != nil {
		return "", false, err
	}
	if !st.Exists {
		return "", false, nil
	}
	return st.Entry.Type, true, nil
}

// pushBytes estimates the space a push needs on the target: every file that is missing there or
// differs in size, plus the largest same-size file, since a replaced file is written beside the
// old one before the rename. Unchanged files are found only by hashing, so this is an upper bound.
func pushBytes(files []localFile, remote map[string]wire.ManifestEntry) int64 {
	var need, sameSize int64
	for _, f := range files {
		if !f.mode.IsRegular() {
			continue
		}
		if e, ok := remote[f.rel]; ok && e.Size == f.size {
			sameSize = max(sameSize, f.size)
			continue
		}
		need += f.size
	}
	return need + sameSize
}

// checkRemoteSpace fails before anything is sent when need bytes exceed the space available on
// the target file system that holds dest (or its nearest existing parent). Targets that do not
// report free space are not checked.
func (t *transfer) checkRemoteSpace(ctx context.Context, dest string, need int64) error {
	if need <= 0 {
		return nil
	}
	p := strings.TrimRight(dest, `/\`)
	for {
		var st struct {
			Exists         bool    `json:"exists"`
			AvailableBytes *uint64 `json:"available_bytes"`
		}
		if err := callRemote(ctx, t.remote, "fs_stat", map[string]any{"path": p, "missing_ok": true}, &st); err != nil {
			return err
		}
		if !st.Exists {
			parent := remoteParent(p)
			if parent == "" || parent == p {
				return nil
			}
			p = parent
			continue
		}
		if st.AvailableBytes == nil || uint64(need) <= *st.AvailableBytes {
			return nil
		}
		return fmt.Errorf("not enough space on the target: %s needed, %s available on the file system of %s; free space or choose another remote_path",
			bytesize.Format(uint64(need)), bytesize.Format(*st.AvailableBytes), p)
	}
}

// remoteParent returns the parent of a target path written with / or \ separators, or "".
func remoteParent(p string) string {
	i := strings.LastIndexAny(p, `/\`)
	switch {
	case i < 0:
		return ""
	case i == 0:
		return p[:1]
	case i == 2 && p[1] == ':':
		return p[:3] // C:\
	}
	return p[:i]
}

func (t *transfer) manifest(ctx context.Context, p string) ([]wire.ManifestEntry, error) {
	m, err := t.manifestTree(ctx, p)
	return m.Files, err
}

// manifestTree returns the files, directories and symbolic links below the remote path p.
func (t *transfer) manifestTree(ctx context.Context, p string) (wire.FsManifestOutput, error) {
	var m wire.FsManifestOutput
	if err := callRemote(ctx, t.remote, "fs_manifest", map[string]any{"path": p, "exclude_dirs": []string{}, "max_files": 1000000}, &m); err != nil {
		return wire.FsManifestOutput{}, err
	}
	if m.Truncated {
		return wire.FsManifestOutput{}, errors.New("too many files in the remote tree")
	}
	return m, nil
}

// hashLocal returns the SHA-256 of a regular local file (see wire.HashFile).
func hashLocal(p string) (string, error) {
	if fi, err := os.Stat(p); err != nil || !fi.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a regular file", p)
	}
	_, sum, err := wire.HashFile(p)
	return sum, err
}

func absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}

// progress throttles MCP progress notifications when requested by the caller.
type progress struct {
	ctx   context.Context
	ss    *mcp.ServerSession
	token any
	mu    sync.Mutex
	last  time.Time
}

func newProgress(ctx context.Context, req *mcp.CallToolRequest) *progress {
	if req == nil || req.Params == nil || req.Session == nil || req.Params.GetProgressToken() == nil {
		return nil
	}
	return &progress{ctx: ctx, ss: req.Session, token: req.Params.GetProgressToken()}
}

func (p *progress) report(value, total float64, msg string) {
	if p == nil {
		return
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if time.Since(p.last) < time.Second {
		return
	}
	p.last = time.Now()
	_ = p.ss.NotifyProgress(p.ctx, &mcp.ProgressNotificationParams{ProgressToken: p.token, Progress: value, Total: total, Message: msg})
}

func remarshal(in, out any) error {
	b, err := json.Marshal(in)
	if err != nil {
		return err
	}
	return json.Unmarshal(b, out)
}
