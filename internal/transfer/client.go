package transfer

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"path/filepath"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// Dialer opens channel streams to the target; *channel.Conn is one.
type Dialer interface {
	Dial(ctx context.Context, kind, host string, port int, forward uint64) (net.Conn, error)
}

// Client runs transfer operations on the target from the bridge.
type Client struct{ dialer Dialer }

// NewClient returns a client that opens one stream per operation.
func NewClient(d Dialer) *Client { return &Client{dialer: d} }

// call is one operation in progress.
type call struct {
	conn net.Conn
	fr   *frameReader
	fw   *frameWriter
	stop func() bool
}

// aborter is implemented by the streams of the channel: Abort tells the peer that the stream was
// cut off rather than ended.
type aborter interface{ Abort() error }

// start opens a stream and sends the request. A cancelled ctx aborts the stream, so that a blocked
// read or write returns at once.
func (c *Client) start(ctx context.Context, req Request) (*call, error) {
	conn, err := c.dialer.Dial(ctx, channel.KindTransfer, "", 0, 0)
	if err != nil {
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		return nil, connError(err)
	}
	k := &call{conn: conn, fr: newFrameReader(conn), fw: newFrameWriter(conn)}
	k.stop = context.AfterFunc(ctx, func() {
		if a, ok := conn.(aborter); ok {
			a.Abort()
		} else {
			conn.Close()
		}
	})
	if err := k.fw.writeJSON(frameRequest, req); err != nil {
		k.close(ctx)
		return nil, k.wrap(ctx, err)
	}
	return k, nil
}

func (k *call) close(_ context.Context) {
	k.stop()
	k.conn.Close()
}

// wrap classifies a failure of the stream: the caller's cancellation, or a broken stream.
func (k *call) wrap(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var re *RemoteError
	if errors.As(err, &re) {
		return err
	}
	return connError(err)
}

// header reads the header of the answer and returns the remote error it carries.
func (k *call) header(ctx context.Context) (Header, error) {
	var h Header
	if err := k.fr.readJSON(frameHeader, &h); err != nil {
		return Header{}, k.wrap(ctx, err)
	}
	if h.Error != "" {
		return Header{}, remoteFailure(h.Error, h.Cause)
	}
	return h, nil
}

// trailer reads the trailer that ends the operation and returns the remote error it carries.
func (k *call) trailer(ctx context.Context) (Trailer, error) {
	var t Trailer
	if err := k.fr.readJSON(frameTrailer, &t); err != nil {
		return Trailer{}, k.wrap(ctx, err)
	}
	if t.Error != "" {
		return Trailer{}, remoteFailure(t.Error, t.Cause)
	}
	return t, nil
}

// simple runs an operation that returns a header and a trailer only.
func (c *Client) simple(ctx context.Context, req Request) (Header, Trailer, error) {
	k, err := c.start(ctx, req)
	if err != nil {
		return Header{}, Trailer{}, err
	}
	defer k.close(ctx)
	h, err := k.header(ctx)
	if err != nil {
		return Header{}, Trailer{}, err
	}
	t, err := k.trailer(ctx)
	return h, t, err
}

// ManifestRequest selects the entries of a manifest.
type ManifestRequest struct {
	Path string
	// Exclude holds globs of names skipped anywhere below the root; the target neither walks nor hashes them.
	Exclude []string
	// ExcludeDirs holds names of directories skipped in addition.
	ExcludeDirs []string
	// FollowSymlinks lists a link to a regular file as that file.
	FollowSymlinks bool
}

// Manifest lists the files, directories, links and other entries below a path, in walk order. The
// listing is streamed, so its size is not limited.
func (c *Client) Manifest(ctx context.Context, req ManifestRequest) (wire.FsManifestOutput, error) {
	k, err := c.start(ctx, Request{Op: OpManifest, Path: req.Path, Exclude: req.Exclude, ExcludeDirs: req.ExcludeDirs, FollowSymlinks: req.FollowSymlinks})
	if err != nil {
		return wire.FsManifestOutput{}, err
	}
	defer k.close(ctx)
	h, err := k.header(ctx)
	if err != nil {
		return wire.FsManifestOutput{}, err
	}
	out := wire.FsManifestOutput{Root: h.Root, Files: []wire.ManifestEntry{}, Dirs: []string{}, Links: []wire.ManifestLink{}, Others: []string{}}
	for {
		if err := ctx.Err(); err != nil {
			return wire.FsManifestOutput{}, err
		}
		typ, p, err := k.fr.read()
		if err != nil {
			return wire.FsManifestOutput{}, k.wrap(ctx, err)
		}
		switch typ {
		case frameEntry:
			var e Entry
			if err := jsonUnmarshal(p, &e); err != nil {
				return wire.FsManifestOutput{}, k.wrap(ctx, err)
			}
			switch e.Kind {
			case KindFile:
				out.Files = append(out.Files, wire.ManifestEntry{Path: e.Path, Size: e.Size, Mode: e.Mode, SHA256: e.SHA256, ModTime: e.ModTime})
			case KindDir:
				out.Dirs = append(out.Dirs, e.Path)
			case KindLink:
				out.Links = append(out.Links, wire.ManifestLink{Path: e.Path, Target: e.Target})
			default: // other entries, and the excluded ones: neither is transferred, and delete keeps both
				out.Others = append(out.Others, e.Path)
			}
		case frameTrailer:
			var t Trailer
			if err := jsonUnmarshal(p, &t); err != nil {
				return wire.FsManifestOutput{}, k.wrap(ctx, err)
			}
			if t.Error != "" {
				return wire.FsManifestOutput{}, remoteFailure(t.Error, t.Cause)
			}
			out.Skipped = t.Skipped
			return out, nil
		default:
			return wire.FsManifestOutput{}, k.wrap(ctx, fmt.Errorf("%w: frame %q in a manifest", errProtocol, typ))
		}
	}
}

// Stat describes a path (see Request.Follow). A missing path is not an error: Exists is false.
func (c *Client) Stat(ctx context.Context, p string, follow bool) (Stat, error) {
	h, _, err := c.simple(ctx, Request{Op: OpStat, Path: p, Follow: follow})
	if err != nil {
		return Stat{}, err
	}
	if h.Stat == nil {
		return Stat{}, &ConnError{Err: fmt.Errorf("%w: stat without a result", errProtocol)}
	}
	return *h.Stat, nil
}

// Mkdir creates a directory and its missing parents.
func (c *Client) Mkdir(ctx context.Context, p string) error {
	_, _, err := c.simple(ctx, Request{Op: OpMkdir, Path: p})
	return err
}

// Symlink creates a link at p with the literal text target.
func (c *Client) Symlink(ctx context.Context, p, target string, overwrite bool) error {
	_, _, err := c.simple(ctx, Request{Op: OpSymlink, Path: p, Target: target, Overwrite: overwrite})
	return err
}

// Remove deletes one file, link or empty directory.
func (c *Client) Remove(ctx context.Context, p string, missingOK bool) error {
	_, _, err := c.simple(ctx, Request{Op: OpRemove, Path: p, MissingOK: missingOK})
	return err
}

// PullRequest asks for the bytes of a file from Offset to its end.
type PullRequest struct {
	Path   string
	Offset int64
	// PrefixSHA256 is the SHA-256 of the first Offset bytes that the caller already holds; the
	// target refuses to continue when its file starts differently.
	PrefixSHA256 string
}

// Pulled is what the target reports about a pulled file.
type Pulled struct {
	// SHA256 and Size are those of the whole file as the target read it, the prefix included.
	SHA256 string
	Size   int64
	// Mode (octal) and ModTime (RFC 3339) of the file as opened.
	Mode, ModTime string
}

// Pull writes the file from req.Offset to its end to w, in one continuous stream.
func (c *Client) Pull(ctx context.Context, req PullRequest, w io.Writer) (Pulled, error) {
	k, err := c.start(ctx, Request{Op: OpPull, Path: req.Path, Offset: req.Offset, PrefixSHA256: req.PrefixSHA256})
	if err != nil {
		return Pulled{}, err
	}
	defer k.close(ctx)
	if _, err := k.header(ctx); err != nil {
		return Pulled{}, err
	}
	for {
		if err := ctx.Err(); err != nil {
			return Pulled{}, err
		}
		typ, p, err := k.fr.read()
		if err != nil {
			return Pulled{}, k.wrap(ctx, err)
		}
		switch typ {
		case frameData:
			if _, err := w.Write(p); err != nil {
				return Pulled{}, err // a local failure: not a broken stream
			}
		case frameTrailer:
			var t Trailer
			if err := jsonUnmarshal(p, &t); err != nil {
				return Pulled{}, k.wrap(ctx, err)
			}
			if t.Error != "" {
				return Pulled{}, remoteFailure(t.Error, t.Cause)
			}
			return Pulled{SHA256: t.SHA256, Size: t.Size, Mode: t.Mode, ModTime: t.ModTime}, nil
		default:
			return Pulled{}, k.wrap(ctx, fmt.Errorf("%w: frame %q in a pull", errProtocol, typ))
		}
	}
}

// PushRequest describes a file to send. The bytes come from the source passed to Push.
type PushRequest struct {
	Path string
	// Offset continues a partial file that the target holds, whose first Offset bytes are those of the source.
	Offset int64
	// Size is the size of the source, Mode its permission bits (octal), ModTime its modification time (RFC 3339).
	Size    int64
	Mode    string
	ModTime string
	// SHA256 is the SHA-256 the source is expected to have; the target refuses a copy that differs.
	SHA256    string
	Overwrite bool
	MakeDirs  bool
}

// Push sends src (Size bytes) to the target from Offset on, in one continuous stream, and returns
// the SHA-256 of the whole source as sent. progress receives the bytes sent so far, the resumed
// ones included.
func (c *Client) Push(ctx context.Context, req PushRequest, src io.ReaderAt, progress func(int64)) (string, error) {
	h := sha256.New()
	if req.Offset > 0 {
		if _, err := io.Copy(h, io.NewSectionReader(src, 0, req.Offset)); err != nil {
			return "", err
		}
	}
	prefix := ""
	if req.Offset > 0 {
		prefix = hex.EncodeToString(h.Sum(nil))
	}
	k, err := c.start(ctx, Request{Op: OpPush, Path: req.Path, Offset: req.Offset, PrefixSHA256: prefix, Size: req.Size, Mode: req.Mode, ModTime: req.ModTime, SHA256: req.SHA256, Overwrite: req.Overwrite, MakeDirs: req.MakeDirs})
	if err != nil {
		return "", err
	}
	defer k.close(ctx)
	hd, err := k.header(ctx)
	if err != nil {
		return "", err
	}
	if hd.Offset != req.Offset {
		return "", &ConnError{Err: fmt.Errorf("%w: the target continues at %d, not %d", errProtocol, hd.Offset, req.Offset)}
	}
	// A failure of the stream during the data may be the target's report of why it stopped.
	failed := func(err error) (string, error) {
		if IsConnError(err) || errors.Is(err, io.ErrClosedPipe) || errors.Is(err, channel.ErrAborted) {
			if _, terr := k.trailer(ctx); terr != nil {
				var re *RemoteError
				if errors.As(terr, &re) {
					return "", terr
				}
			}
		}
		return "", k.wrap(ctx, err)
	}
	body := io.NewSectionReader(src, req.Offset, req.Size-req.Offset)
	buf := make([]byte, ChunkBytes)
	sent := req.Offset
	if progress != nil {
		progress(sent)
	}
	for {
		if err := ctx.Err(); err != nil {
			return "", err
		}
		n, rerr := io.ReadFull(body, buf)
		if n > 0 {
			h.Write(buf[:n])
			if err := k.fw.writeData(buf[:n]); err != nil {
				return failed(err)
			}
			sent += int64(n)
			if progress != nil {
				progress(sent)
			}
		}
		if rerr == io.EOF || rerr == io.ErrUnexpectedEOF {
			break
		}
		if rerr != nil {
			return "", rerr
		}
	}
	if sent != req.Size {
		// The source ended early: tell the target, which keeps its partial file.
		k.fw.writeJSON(frameTrailer, Trailer{Error: "the source file is shorter than announced"})
		return "", failure.Errorf(failure.Changed, "%s has %d bytes, fewer than the %d announced (the file may have changed while sending)", filepath.Base(req.Path), sent, req.Size)
	}
	sum := hex.EncodeToString(h.Sum(nil))
	if err := k.fw.writeJSON(frameTrailer, Trailer{SHA256: sum, Size: sent}); err != nil {
		return failed(err)
	}
	if _, err := k.trailer(ctx); err != nil {
		return "", err
	}
	return sum, nil
}

// Older peers transmit only text. Leave their cause unknown.
func remoteFailure(msg string, info *failure.Info) error {
	err := &RemoteError{Msg: msg}
	if info == nil {
		return err
	}
	return info.Validated().Wrap(err)
}
