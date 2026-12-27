package bridge

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/bytesize"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	xfer "github.com/hondarer/backscratcher-mcp/internal/transfer"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

const transferInstructions = `This connection goes through backscratcher bridge on your local machine.
- transfer_push copies a local file or directory to the remote host; transfer_pull copies a remote file or directory to this machine.
- Prefer them over fs_read/fs_write for file transfers: contents are sent directly, verified with SHA-256, and bypass your context. Transferred files keep their modification times (and permissions on non-Windows). Identical files are skipped, making them suitable for syncing.
- local_path is on your local machine (relative to the agent's working directory); remote_path is on the remote host.`

// partSuffix is the temporary suffix used while transferring a file before verification and rename.
const partSuffix = xfer.PartSuffix

// maxListed caps the number of per-file results returned in TransferOutput.
const maxListed = 500

// transfer implements local-to-remote file transfers. The file contents and the operations on the
// target travel in streams of the channel (see package transfer), not in MCP tool calls.
type transfer struct {
	client *xfer.Client
	local  *policy.Policy
	audit  *audit.Logger // nil records nothing
	// conn is the channel the client dials; it changes when the connection is re-established.
	conn atomic.Pointer[channel.Conn]
	// reconnector returns the reconnector of the relay, or nil without --reconnect.
	reconnector func() *reconnector
}

// Dial opens a stream on the current channel. It implements xfer.Dialer, so that the client of
// the transfers keeps working across a reconnect.
func (t *transfer) Dial(ctx context.Context, kind, host string, port int, forward uint64) (net.Conn, error) {
	c := t.conn.Load()
	if c == nil {
		return nil, &channel.Error{Code: channel.CodeClosed}
	}
	return c.Dial(ctx, kind, host, port, forward)
}

// audited records a transfer in the local audit log. Like a relayed call, it is refused while the
// connection is being re-established, and a connection lost on the way is the reconnecting error.
func (t *transfer) audited(op string, handle func(context.Context, *mcp.CallToolRequest, TransferInput) (*mcp.CallToolResult, TransferOutput, error)) func(context.Context, *mcp.CallToolRequest, TransferInput) (*mcp.CallToolResult, TransferOutput, error) {
	return func(ctx context.Context, req *mcp.CallToolRequest, in TransferInput) (*mcp.CallToolResult, TransferOutput, error) {
		start := time.Now()
		var rc *reconnector
		if t.reconnector != nil {
			rc = t.reconnector()
		}
		var res *mcp.CallToolResult
		var out TransferOutput
		var err error
		if rc != nil && rc.active() {
			err = errReconnecting
		} else {
			res, out, err = handle(ctx, req, in)
			if rc != nil && ctx.Err() == nil && xfer.IsConnError(err) && failure.Cause(err).Code == failure.Disconnected {
				err = failure.Uncertain(failure.Reconnecting).Wrap(fmt.Errorf("%w (%v)", errReconnecting, err))
			}
		}
		t.audit.Record(audit.Call{Name: op, Args: in, Duration: time.Since(start), Err: err, IsError: out.Failed > 0, Result: map[string]any{
			"transferred": out.Transferred, "unchanged": out.Unchanged, "failed": out.Failed, "deleted": out.Deleted, "dirs": out.Dirs, "bytes": out.Bytes,
		}})
		return res, out, err
	}
}

// errNoTransfer tells why the session cannot carry transfers: the target did not negotiate the
// file_transfer feature. A protocol v3 target always knows the feature and leaves it out only when
// its fs_manifest or fs_read tool is disabled; older protocols fail earlier, in the channel negotiation.
var errNoTransfer = errors.New("the target does not offer file transfers (feature file_transfer): its fs_manifest and fs_read tools must both be enabled; enable them with --tools on the target, or run bridge with --no-transfer")

// init connects the transfers to the channel of the session.
func (t *transfer) init(conn *channel.Conn) error {
	if conn == nil || !conn.Has(channel.FileTransfer) {
		return errNoTransfer
	}
	t.conn.Store(conn)
	t.client = xfer.NewClient(t)
	return nil
}

// rebind moves the transfers to the channel of a new connection.
func (t *transfer) rebind(conn *channel.Conn) error {
	if conn == nil || !conn.Has(channel.FileTransfer) {
		return errNoTransfer
	}
	t.conn.Store(conn)
	return nil
}

func (t *transfer) register(srv *mcp.Server) {
	mcp.AddTool(srv, &mcp.Tool{
		Name:  "transfer_push",
		Title: "Upload to remote",
		Description: "Copy a local file or directory tree to the remote host, directly and verified by SHA-256, without passing the contents through the conversation. " +
			"Files that are already identical on the remote host are skipped, so it also syncs. remote_path is the full target path " +
			"(for a single file, an existing remote directory or a path ending in / receives the file inside it). Replacing a different file or symbolic link requires overwrite. " +
			"Transferred files keep their modification times (and permissions on non-Windows). Directory transfers create empty directories and preserve relative symbolic links that stay inside the source root, unless excluded. dry_run lists what would be sent. Even on a read-only target, would-send predicts a difference only; it does not authorize writes or guarantee the transfer.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)},
	}, t.audited("transfer_push", t.push))
	mcp.AddTool(srv, &mcp.Tool{
		Name:  "transfer_pull",
		Title: "Download from remote",
		Description: "Copy a remote file or directory tree to the local machine, directly and verified by SHA-256, without passing the contents through the conversation. " +
			"Files that are already identical locally are skipped. local_path is the full target path " +
			"(for a single file, an existing local directory or a path ending in / receives the file inside it). Replacing a different file or symbolic link requires overwrite. " +
			"Transferred files keep their modification times (and permissions on non-Windows). Directory transfers create empty directories and preserve relative symbolic links that stay inside the source root, unless excluded. dry_run lists what would be fetched.",
		Annotations: &mcp.ToolAnnotations{DestructiveHint: new(true), OpenWorldHint: new(false)},
	}, t.audited("transfer_pull", t.pull))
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
		return 0, failure.Errorf(failure.Invalid, "parallel must be 1 to %d: %d", maxParallel, in.Parallel)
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
	Result     string `json:"result" jsonschema:"sent (file copied or link created), unchanged (same file content or link text), exists (differs and overwrite is not set), would-send (dry_run), deleted or would-delete (delete), skipped (absolute or outside-root link target, special file, delete skipped due to case/Unicode-normalization collision, or delete not done: path . with the reason) or error"`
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
	Files       []FileResult `json:"files" jsonschema:"file and symbolic link results, and an error entry for each directory that could not be created. Above 500 rows, unchanged rows are omitted first, then sent and would-send rows, and failure, skipped and deleted rows beyond 500 are omitted too; with truncated true this list is partial"`
	Truncated   bool         `json:"truncated,omitempty" jsonschema:"rows were omitted from files, so files is partial; the counters (transferred, unchanged, failed, deleted, bytes) still count every entry. To check a large delete, preview again in ranges split with exclude"`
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

// remoteStat returns the type ("file", "dir", "other") of what the remote path resolves to,
// following links as the local side does, and whether it exists. A dangling link does not exist.
func (t *transfer) remoteStat(ctx context.Context, p string) (string, bool, error) {
	st, err := t.client.Stat(ctx, trimSeparators(p), true)
	if err != nil {
		return "", false, err
	}
	if !st.Exists {
		return "", false, nil
	}
	return st.Type, true, nil
}

// trimSeparators removes the trailing separators of a target path, keeping a root.
func trimSeparators(p string) string {
	if q := strings.TrimRight(p, `/\`); q != "" {
		return q
	}
	return p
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
	p := trimSeparators(dest)
	for {
		st, err := t.client.Stat(ctx, p, false)
		if err != nil {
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
		return failure.Errorf(failure.Unknown, "not enough space on the target: %s needed, %s available on the file system of %s; free space or choose another remote_path",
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
	m, err := t.manifestTree(ctx, p, nil)
	return m.Files, err
}

// manifestTree returns the files, directories and symbolic links below the remote path p, without
// the entries that exclude (name globs) matches: the target does not walk or hash them. The listing
// is streamed from the target and has no size limit.
func (t *transfer) manifestTree(ctx context.Context, p string, exclude []string) (wire.FsManifestOutput, error) {
	return t.client.Manifest(ctx, xfer.ManifestRequest{Path: p, Exclude: exclude})
}

// hashLocal returns the SHA-256 of a regular local file (see wire.HashFile).
func hashLocal(p string) (string, error) {
	if fi, err := os.Stat(p); err != nil || !fi.Mode().IsRegular() {
		return "", failure.Errorf(failure.Invalid, "%s is not a regular file", p)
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
