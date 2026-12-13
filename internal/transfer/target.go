package transfer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"net"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/bytesize"
	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/diskfree"
	"github.com/hondarer/backscratcher-mcp/internal/fswalk"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// groupFiles is the tool group of the file tools; the operations follow the selection of the
// tools they replace (--tools, --read-only and --confirm).
const groupFiles = "files"

// operation describes which tool an operation stands for, for the policy of the target.
type operation struct {
	tool  string
	write bool
}

var operations = map[string]operation{
	OpManifest: {"fs_manifest", false},
	OpPull:     {"fs_read", false},
	OpStat:     {"fs_stat", false},
	OpPush:     {"fs_write", true},
	OpMkdir:    {"fs_mkdir", true},
	OpSymlink:  {"fs_symlink", true},
	OpRemove:   {"fs_remove", true},
}

// TargetOptions configures the target side.
type TargetOptions struct {
	// Policy is the session policy: path rules, --read-only, --tools and --confirm. Nil means unrestricted.
	Policy *policy.Policy
	// Audit records one event per operation. Nil records nothing.
	Audit *audit.Logger
}

// Target serves transfer streams opened by the bridge.
type Target struct {
	policy *policy.Policy
	audit  *audit.Logger
}

// NewTarget creates the target side of the transfers.
func NewTarget(opt TargetOptions) *Target {
	t := &Target{policy: opt.Policy, audit: opt.Audit}
	if t.policy == nil {
		t.policy = policy.Unrestricted()
	}
	return t
}

// Register permits file transfers on the target's channel options, unless the policy turns the
// file tools off (then the bridge learns that from the negotiation).
func (t *Target) Register(opt *channel.Options) {
	if !t.policy.Enabled(policy.Tool{Name: "fs_manifest", Group: groupFiles, ReadOnly: true}) ||
		!t.policy.Enabled(policy.Tool{Name: "fs_read", Group: groupFiles, ReadOnly: true}) {
		return
	}
	opt.Enable(channel.FileTransfer)
	opt.Handle(channel.KindTransfer, t.handle)
}

// handle serves one stream.
func (t *Target) handle(ctx context.Context, in *channel.Incoming) {
	conn, err := in.Accept()
	if err != nil {
		return
	}
	defer conn.Close()
	t.Serve(ctx, conn)
}

// result is what an operation reports for the audit log.
type result struct {
	bytes  int64
	sha256 string
	// interrupted is set when the stream ended before the operation did.
	interrupted bool
}

// Serve runs the operation that conn carries and returns when it ends. The channel calls it for
// each stream of kind channel.KindTransfer; it does not close conn.
func (t *Target) Serve(ctx context.Context, conn net.Conn) {
	fr, fw := newFrameReader(conn), newFrameWriter(conn)
	var req Request
	if err := fr.readJSON(frameRequest, &req); err != nil {
		return
	}
	start := time.Now()
	res, err := t.run(ctx, fr, fw, req)
	status := "ok"
	switch {
	case res.interrupted:
		status = "interrupted"
	case err != nil:
		status = "error"
	}
	t.record(req, res, start, status, err)
}

// record writes the audit event of an operation.
func (t *Target) record(req Request, res result, start time.Time, status string, err error) {
	if t.audit == nil {
		return
	}
	attrs := []any{"path", req.Path, "bytes", res.bytes, "duration_ms", time.Since(start).Milliseconds(), "result", status}
	if res.sha256 != "" {
		attrs = append(attrs, "sha256", res.sha256)
	}
	if err != nil {
		attrs = append(attrs, "error", err.Error())
	}
	t.audit.Event("transfer_"+req.Op, attrs...)
}

// gate refuses an operation that the policy does not allow, before it touches anything.
func (t *Target) gate(op string) error {
	o, ok := operations[op]
	if !ok {
		return fmt.Errorf("unknown transfer operation %q; update backscratcher on both ends", op)
	}
	ro := !o.write
	if !t.policy.Enabled(policy.Tool{Name: o.tool, Group: groupFiles, ReadOnly: ro}) {
		return fmt.Errorf("policy: %s is not enabled on the target (--tools), so it cannot be used for transfers", o.tool)
	}
	if o.write && t.policy.ReadOnly {
		return fmt.Errorf("policy: the target runs with --read-only, so transfers cannot %s", op)
	}
	if t.policy.NeedsConfirm(policy.Tool{Name: o.tool, Group: groupFiles, ReadOnly: ro}) {
		return fmt.Errorf("policy: %s requires confirmation by the user (--confirm), which transfers cannot ask for; start the target without confirmation for it or use the MCP tool", o.tool)
	}
	return nil
}

// run dispatches the operation. An error has been reported to the bridge when run returns,
// unless res.interrupted is set (the stream is gone).
func (t *Target) run(ctx context.Context, fr *frameReader, fw *frameWriter, req Request) (res result, err error) {
	if err = t.gate(req.Op); err == nil && req.Path == "" {
		err = errors.New("path is required")
	}
	if err != nil {
		_ = fw.writeJSON(frameHeader, Header{Error: err.Error()})
		_ = fw.writeJSON(frameTrailer, Trailer{Error: err.Error()})
		return result{}, err
	}
	switch req.Op {
	case OpManifest:
		return t.manifest(ctx, fw, req)
	case OpPull:
		return t.pull(ctx, fw, req)
	case OpPush:
		return t.push(ctx, fr, fw, req)
	case OpStat:
		return t.stat(fw, req)
	case OpMkdir:
		return t.mkdir(fw, req)
	case OpSymlink:
		return t.symlink(fw, req)
	default:
		return t.remove(fw, req)
	}
}

// refuse reports a failure before the header of an operation.
func refuse(fw *frameWriter, err error) (result, error) {
	_ = fw.writeJSON(frameHeader, Header{Error: err.Error()})
	_ = fw.writeJSON(frameTrailer, Trailer{Error: err.Error()})
	return result{}, err
}

// finish reports a failure after the header of an operation.
func finish(fw *frameWriter, res result, err error) (result, error) {
	_ = fw.writeJSON(frameTrailer, Trailer{Error: err.Error()})
	return res, err
}

// ctxReader stops a read when ctx ends.
type ctxReader struct {
	ctx context.Context
	r   io.Reader
}

func (c ctxReader) Read(p []byte) (int, error) {
	if err := c.ctx.Err(); err != nil {
		return 0, err
	}
	return c.r.Read(p)
}

// hashFile returns the size and SHA-256 of a regular file.
func hashFile(ctx context.Context, p string) (int64, string, error) {
	f, err := os.Open(p)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	n, err := io.Copy(h, ctxReader{ctx, f})
	if err != nil {
		return 0, "", err
	}
	return n, hex.EncodeToString(h.Sum(nil)), nil
}

func formatMode(m fs.FileMode) string { return fmt.Sprintf("%04o", m.Perm()) }

func formatTime(t time.Time) string { return t.UTC().Format(time.RFC3339Nano) }

// excludedName reports whether a name matches one of the glob patterns.
func excludedName(name string, patterns []string) bool {
	for _, p := range patterns {
		if ok, _ := path.Match(p, name); ok {
			return true
		}
	}
	return false
}

// manifest streams the entries below a path. Excluded entries and directories are neither walked
// nor hashed.
func (t *Target) manifest(ctx context.Context, fw *frameWriter, req Request) (result, error) {
	root := req.Path
	if err := t.policy.CheckRead(root); err != nil {
		return refuse(fw, err)
	}
	for _, p := range req.Exclude {
		if _, err := path.Match(p, ""); err != nil {
			return refuse(fw, fmt.Errorf("exclude %q: %w", p, err))
		}
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		abs = root
	}
	info, err := os.Stat(root)
	if err != nil {
		return refuse(fw, err)
	}
	if err := fw.writeJSON(frameHeader, Header{Root: abs}); err != nil {
		return result{interrupted: true}, err
	}
	var skipped, count int
	send := func(e Entry) error {
		count++
		b, err := jsonBytes(e)
		if err != nil {
			return err
		}
		return fw.write(frameEntry, b)
	}
	sendFile := func(p, rel string, info fs.FileInfo) error {
		size, sum, err := hashFile(ctx, p)
		if err != nil {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			skipped++
			return nil
		}
		return send(Entry{Kind: KindFile, Path: rel, Size: size, Mode: formatMode(info.Mode()), SHA256: sum, ModTime: formatTime(info.ModTime())})
	}
	var walkErr error
	if info.Mode().IsRegular() {
		walkErr = sendFile(root, filepath.Base(root), info)
	} else {
		walkErr = fswalk.Walk(root, func(p string, de fs.DirEntry, err error) error {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if err != nil {
				if p == root {
					return err
				}
				skipped++
				return nil
			}
			if p == root {
				return nil
			}
			name := de.Name()
			r, rerr := filepath.Rel(root, p)
			if rerr != nil {
				skipped++
				return nil
			}
			rel := filepath.ToSlash(r)
			if excludedName(name, req.Exclude) || (de.IsDir() && slices.Contains(req.ExcludeDirs, name)) {
				if err := send(Entry{Kind: KindExcluded, Path: rel}); err != nil {
					return err
				}
				if de.IsDir() {
					return fs.SkipDir
				}
				return nil
			}
			switch {
			case de.IsDir():
				return send(Entry{Kind: KindDir, Path: rel})
			case de.Type().IsRegular():
				fi, err := de.Info()
				if err != nil {
					skipped++
					return nil
				}
				return sendFile(p, rel, fi)
			case de.Type()&fs.ModeSymlink != 0:
				if req.FollowSymlinks {
					if fi, err := os.Stat(p); err == nil && fi.Mode().IsRegular() {
						return sendFile(p, rel, fi)
					}
				}
				target, err := os.Readlink(p)
				if err != nil {
					skipped++
					return nil
				}
				return send(Entry{Kind: KindLink, Path: rel, Target: filepath.ToSlash(target)})
			default: // FIFOs, sockets, devices and Windows junctions
				return send(Entry{Kind: KindOther, Path: rel})
			}
		})
	}
	if walkErr != nil {
		if ctx.Err() != nil {
			return result{interrupted: true}, walkErr
		}
		return finish(fw, result{}, walkErr)
	}
	if err := fw.writeJSON(frameTrailer, Trailer{Skipped: skipped}); err != nil {
		return result{interrupted: true}, err
	}
	return result{bytes: int64(count)}, nil
}

// pull streams a file from offset to its end, opening it once.
func (t *Target) pull(ctx context.Context, fw *frameWriter, req Request) (result, error) {
	if err := t.policy.CheckRead(req.Path); err != nil {
		return refuse(fw, err)
	}
	// Check before opening: opening a FIFO waits for a writer.
	if info, err := os.Stat(req.Path); err != nil {
		return refuse(fw, err)
	} else if !info.Mode().IsRegular() {
		return refuse(fw, fmt.Errorf("%s is not a regular file", req.Path))
	}
	f, err := os.Open(req.Path)
	if err != nil {
		return refuse(fw, err)
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return refuse(fw, err)
	}
	if !info.Mode().IsRegular() {
		return refuse(fw, fmt.Errorf("%s is not a regular file", req.Path))
	}
	if req.Offset < 0 || req.Offset > info.Size() {
		return refuse(fw, fmt.Errorf("offset %d is beyond the end of %s (%d bytes); start from the beginning", req.Offset, req.Path, info.Size()))
	}
	h := sha256.New()
	if req.Offset > 0 {
		// The prefix is hashed for the SHA-256 of the whole file, and compared with the sender's.
		if _, err := io.CopyN(h, ctxReader{ctx, f}, req.Offset); err != nil {
			return refuse(fw, fmt.Errorf("read the first %d bytes: %w", req.Offset, err))
		}
		if req.PrefixSHA256 != "" && !strings.EqualFold(req.PrefixSHA256, hex.EncodeToString(h.Sum(nil))) {
			return refuse(fw, errors.New("the first bytes of the file differ from the partial copy; start from the beginning"))
		}
	}
	mode, modTime := formatMode(info.Mode()), formatTime(info.ModTime())
	if err := fw.writeJSON(frameHeader, Header{Size: info.Size(), Mode: mode, ModTime: modTime, Offset: req.Offset}); err != nil {
		return result{interrupted: true}, err
	}
	buf := make([]byte, ChunkBytes)
	total := req.Offset
	for {
		if err := ctx.Err(); err != nil {
			return result{bytes: total - req.Offset, interrupted: true}, err
		}
		n, rerr := f.Read(buf)
		if n > 0 {
			h.Write(buf[:n])
			total += int64(n)
			if err := fw.writeData(buf[:n]); err != nil {
				return result{bytes: total - req.Offset, interrupted: true}, err
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return finish(fw, result{bytes: total - req.Offset}, rerr)
		}
	}
	sum := hex.EncodeToString(h.Sum(nil))
	if err := fw.writeJSON(frameTrailer, Trailer{SHA256: sum, Size: total, Mode: mode, ModTime: modTime}); err != nil {
		return result{interrupted: true}, err
	}
	return result{bytes: total - req.Offset, sha256: sum}, nil
}

// nearestExisting returns p or its nearest existing parent.
func nearestExisting(p string) string {
	for {
		if _, err := os.Lstat(p); err == nil {
			return p
		}
		parent := filepath.Dir(p)
		if parent == p {
			return p
		}
		p = parent
	}
}

// checkSpace fails when need bytes do not fit on the file system that holds dest. A file system
// that does not report free space is not checked.
func checkSpace(dest string, need int64) error {
	if need <= 0 {
		return nil
	}
	dir := nearestExisting(dest)
	avail, ok := diskfree.Available(dir)
	if !ok || uint64(need) <= avail {
		return nil
	}
	return fmt.Errorf("not enough space on the target: %s needed, %s available on the file system of %s; free space or choose another path",
		bytesize.Format(uint64(need)), bytesize.Format(avail), dir)
}

// push receives a file into <path>.backscratcher-part, verifies it and renames it into place.
func (t *Target) push(ctx context.Context, fr *frameReader, fw *frameWriter, req Request) (result, error) {
	dest, err := policy.CleanEntry(req.Path)
	if err != nil {
		return refuse(fw, err)
	}
	part := dest + PartSuffix
	// The partial file is written through its path; the destination is replaced as an entry.
	for _, check := range []error{t.policy.CheckWrite(part), t.policy.CheckWriteEntry(part), t.policy.CheckWriteEntry(dest)} {
		if check != nil {
			return refuse(fw, check)
		}
	}
	if req.Size < 0 || req.Offset < 0 || req.Offset > req.Size {
		return refuse(fw, fmt.Errorf("invalid size %d or offset %d", req.Size, req.Offset))
	}
	if req.Offset > 0 && req.PrefixSHA256 == "" {
		return refuse(fw, errors.New("prefix_sha256 is required to continue a partial file"))
	}
	if info, err := os.Lstat(dest); err == nil {
		switch {
		case info.IsDir():
			return refuse(fw, fmt.Errorf("%s is a directory", dest))
		case !req.Overwrite:
			return refuse(fw, fmt.Errorf("%s already exists; set overwrite to replace it", dest))
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return refuse(fw, err)
	}
	parent := filepath.Dir(dest)
	if req.MakeDirs {
		if err := os.MkdirAll(parent, 0o755); err != nil {
			return refuse(fw, err)
		}
	} else if info, err := os.Stat(parent); err != nil {
		return refuse(fw, fmt.Errorf("parent directory %s does not exist; set make_dirs to create it", parent))
	} else if !info.IsDir() {
		return refuse(fw, fmt.Errorf("%s is not a directory", parent))
	}
	if err := checkSpace(dest, req.Size-req.Offset); err != nil {
		return refuse(fw, err)
	}
	modTime := time.Time{}
	if req.ModTime != "" {
		if modTime, err = time.Parse(time.RFC3339Nano, req.ModTime); err != nil {
			return refuse(fw, fmt.Errorf("invalid mod_time: %w", err))
		}
	}
	f, h, err := openPart(ctx, part, req.Offset, req.PrefixSHA256)
	if err != nil {
		return refuse(fw, err)
	}
	removePart := func() {
		f.Close()
		os.Remove(part)
	}
	if err := fw.writeJSON(frameHeader, Header{Offset: req.Offset}); err != nil {
		f.Close()
		return result{interrupted: true}, err
	}
	received := req.Offset
	var done bool
	for !done {
		if err := ctx.Err(); err != nil {
			f.Close() // the partial file stays for the next transfer
			return result{bytes: received - req.Offset, interrupted: true}, err
		}
		typ, p, err := fr.read()
		if err != nil {
			f.Close()
			return result{bytes: received - req.Offset, interrupted: true}, err
		}
		switch typ {
		case frameData:
			if received+int64(len(p)) > req.Size {
				removePart()
				return finish(fw, result{bytes: received - req.Offset}, fmt.Errorf("more data than the %d bytes announced", req.Size))
			}
			if _, err := f.Write(p); err != nil {
				removePart()
				return finish(fw, result{bytes: received - req.Offset}, err)
			}
			h.Write(p)
			received += int64(len(p))
		case frameTrailer:
			var tr Trailer
			if err := jsonUnmarshal(p, &tr); err != nil {
				f.Close()
				return result{bytes: received - req.Offset, interrupted: true}, err
			}
			if tr.Error != "" {
				// The sender gave up: keep the partial file to continue it.
				f.Close()
				return result{bytes: received - req.Offset, interrupted: true}, errors.New("sender stopped: " + tr.Error)
			}
			sum := hex.EncodeToString(h.Sum(nil))
			res := result{bytes: received - req.Offset, sha256: sum}
			switch {
			case received != req.Size:
				removePart()
				return finish(fw, res, fmt.Errorf("verify: received %d bytes, expected %d", received, req.Size))
			case tr.SHA256 != "" && !strings.EqualFold(tr.SHA256, sum):
				removePart()
				return finish(fw, res, errors.New("verify: SHA-256 of the remote copy does not match what was sent"))
			case req.SHA256 != "" && !strings.EqualFold(req.SHA256, sum):
				removePart()
				return finish(fw, res, errors.New("verify: SHA-256 of the remote copy does not match (the file may have changed while sending)"))
			}
			done = true
		default:
			f.Close()
			return result{bytes: received - req.Offset, interrupted: true}, fmt.Errorf("%w: frame %q during push", errProtocol, typ)
		}
	}
	sum := hex.EncodeToString(h.Sum(nil))
	res := result{bytes: received - req.Offset, sha256: sum}
	if err := f.Close(); err != nil {
		os.Remove(part)
		return finish(fw, res, err)
	}
	if err := place(part, dest, req.Mode, modTime); err != nil {
		os.Remove(part)
		return finish(fw, res, err)
	}
	if err := fw.writeJSON(frameTrailer, Trailer{SHA256: sum, Size: received}); err != nil {
		return res, err
	}
	return res, nil
}

// openPart opens the partial file of a push, positioned at offset, and returns it with the hash of
// the bytes before offset. An offset above 0 continues the partial file after its first bytes were
// compared with prefix; a longer partial file is cut to offset. Offset 0 starts the file again.
func openPart(ctx context.Context, part string, offset int64, prefix string) (*os.File, hash.Hash, error) {
	h := sha256.New()
	if offset == 0 {
		// Created owner-only; the permission bits of the file are set once it is verified.
		f, err := os.OpenFile(part, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		return f, h, err
	}
	f, err := os.OpenFile(part, os.O_RDWR, 0)
	if err != nil {
		return nil, nil, fmt.Errorf("no partial file to continue: %w", err)
	}
	fail := func(err error) (*os.File, hash.Hash, error) {
		f.Close()
		return nil, nil, err
	}
	info, err := f.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return fail(fmt.Errorf("%s is not a regular file", part))
	}
	if info.Size() < offset {
		return fail(fmt.Errorf("the partial file has %d bytes, fewer than the offset %d; start from the beginning", info.Size(), offset))
	}
	if _, err := io.CopyN(h, ctxReader{ctx, f}, offset); err != nil {
		return fail(err)
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), prefix) {
		return fail(errors.New("the partial file differs from the file being sent; start from the beginning"))
	}
	if err := f.Truncate(offset); err != nil {
		return fail(err)
	}
	if _, err := f.Seek(offset, io.SeekStart); err != nil {
		return fail(err)
	}
	return f, h, nil
}

// place sets the permission bits and modification time of the verified partial file, then renames
// it over dest. Windows cannot rename a file over a link, so a link is unlinked first.
func place(part, dest, mode string, modTime time.Time) error {
	if runtime.GOOS != "windows" {
		perm := fs.FileMode(0o644)
		if v, err := strconv.ParseUint(mode, 8, 32); err == nil && v != 0 {
			perm = fs.FileMode(v) & fs.ModePerm
		}
		if err := os.Chmod(part, perm); err != nil {
			return err
		}
	}
	if !modTime.IsZero() {
		if err := os.Chtimes(part, modTime, modTime); err != nil {
			return fmt.Errorf("set mod_time: %w", err)
		}
	}
	if runtime.GOOS == "windows" {
		if info, err := os.Lstat(dest); err == nil && info.Mode()&fs.ModeSymlink != 0 {
			if err := os.Remove(dest); err != nil {
				return err
			}
		}
	}
	return os.Rename(part, dest)
}

// stat describes a path; a missing one is reported as not existing.
func (t *Target) stat(fw *frameWriter, req Request) (result, error) {
	if err := t.policy.CheckRead(req.Path); err != nil {
		return refuse(fw, err)
	}
	info, err := os.Lstat(req.Path)
	st := Stat{}
	var target string
	if err == nil {
		if info.Mode()&fs.ModeSymlink != 0 {
			target, _ = os.Readlink(req.Path)
		}
		if req.Follow {
			info, err = os.Stat(req.Path)
		}
	}
	switch {
	case errors.Is(err, fs.ErrNotExist):
		st.LinkTarget = filepath.ToSlash(target)
	case err != nil:
		return refuse(fw, err)
	default:
		st = Stat{Exists: true, Type: fileType(info.Mode()), Size: info.Size(), Mode: formatMode(info.Mode()), ModTime: formatTime(info.ModTime()), LinkTarget: filepath.ToSlash(target)}
		if n, ok := diskfree.Available(req.Path); ok {
			st.AvailableBytes = &n
		}
	}
	if err := fw.writeJSON(frameHeader, Header{Stat: &st}); err != nil {
		return result{interrupted: true}, err
	}
	if err := fw.writeJSON(frameTrailer, Trailer{}); err != nil {
		return result{interrupted: true}, err
	}
	return result{}, nil
}

func fileType(m fs.FileMode) string {
	switch {
	case m.IsRegular():
		return "file"
	case m.IsDir():
		return "dir"
	case m&fs.ModeSymlink != 0:
		return "symlink"
	default:
		return "other"
	}
}

// ok ends an operation that has nothing to return.
func ok(fw *frameWriter, removed bool) (result, error) {
	if err := fw.writeJSON(frameHeader, Header{}); err != nil {
		return result{interrupted: true}, err
	}
	if err := fw.writeJSON(frameTrailer, Trailer{Removed: removed}); err != nil {
		return result{interrupted: true}, err
	}
	return result{}, nil
}

// mkdir creates a directory and its missing parents.
func (t *Target) mkdir(fw *frameWriter, req Request) (result, error) {
	if err := t.policy.CheckWrite(req.Path); err != nil {
		return refuse(fw, err)
	}
	if info, err := os.Stat(req.Path); err == nil {
		if !info.IsDir() {
			return refuse(fw, fmt.Errorf("%s exists and is not a directory", req.Path))
		}
		return ok(fw, false)
	}
	if err := os.MkdirAll(req.Path, 0o755); err != nil {
		return refuse(fw, err)
	}
	return ok(fw, false)
}

// symlink creates a link; it replaces a file or link only with overwrite, never a directory.
func (t *Target) symlink(fw *frameWriter, req Request) (result, error) {
	if req.Target == "" {
		return refuse(fw, errors.New("path and target are required"))
	}
	if strings.ContainsRune(req.Target, 0) {
		return refuse(fw, errors.New("target cannot contain a NUL byte"))
	}
	p, err := policy.CleanEntry(req.Path)
	if err != nil {
		return refuse(fw, err)
	}
	if err := t.policy.CheckWriteEntry(p); err != nil {
		return refuse(fw, err)
	}
	if info, err := os.Lstat(p); err == nil {
		switch {
		case info.IsDir():
			return refuse(fw, fmt.Errorf("%s is a directory; choose a different link path", p))
		case !req.Overwrite:
			return refuse(fw, fmt.Errorf("%s already exists; set overwrite to replace it", p))
		}
		if err := os.Remove(p); err != nil {
			return refuse(fw, err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return refuse(fw, err)
	}
	if err := os.Symlink(filepath.FromSlash(req.Target), p); err != nil {
		const errorPrivilegeNotHeld = syscall.Errno(1314) // Windows ERROR_PRIVILEGE_NOT_HELD
		if runtime.GOOS == "windows" && errors.Is(err, errorPrivilegeNotHeld) {
			err = fmt.Errorf("%w; run as administrator or enable Windows Developer Mode to create symbolic links", err)
		}
		return refuse(fw, err)
	}
	return ok(fw, false)
}

// remove deletes one file, link or empty directory.
func (t *Target) remove(fw *frameWriter, req Request) (result, error) {
	p, err := policy.CleanEntry(req.Path)
	if err != nil {
		return refuse(fw, err)
	}
	if err := t.policy.CheckWriteEntry(p); err != nil {
		return refuse(fw, err)
	}
	abs, err := filepath.Abs(p)
	if err != nil {
		abs = p
	}
	info, err := os.Lstat(p)
	if errors.Is(err, fs.ErrNotExist) && req.MissingOK {
		return ok(fw, false)
	} else if err != nil {
		return refuse(fw, err)
	}
	if policy.Protected(abs) {
		return refuse(fw, fmt.Errorf("refusing to remove %s (file system root or home directory)", abs))
	}
	if err := os.Remove(p); err != nil {
		if info.IsDir() {
			if ents, rerr := os.ReadDir(p); rerr == nil && len(ents) > 0 {
				err = fmt.Errorf("%s is a non-empty directory (%d entries)", p, len(ents))
			}
		}
		return refuse(fw, err)
	}
	return ok(fw, true)
}
