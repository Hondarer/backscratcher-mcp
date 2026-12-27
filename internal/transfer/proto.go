// Package transfer carries file transfers between backscratcher bridge and the target over
// channel streams of kind channel.KindTransfer.
//
// One stream carries one operation. The bridge writes a request frame; the target answers with a
// header frame (which may carry an error), then the data of the operation, then a trailer frame
// that ends it. Raw file bytes travel in data frames, never as JSON or base64 at this level, and
// the channel's window keeps the link full without waiting for an answer per block. No data of a
// transfer is ever passed through the tools' output redaction.
//
// Operations (see Request):
//
//	manifest  request, header, entry frames (one per file, directory, link, excluded or other), trailer
//	pull      request, header, data frames from offset to the end of the file, trailer (SHA-256 of the whole file)
//	push      request, header, then the bridge sends data frames and a trailer, then the target's trailer
//	stat, mkdir, symlink, remove  request, header (stat carries the result), trailer
package transfer

import (
	"bufio"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// Operations of a Request.
const (
	OpManifest = "manifest"
	OpPull     = "pull"
	OpPush     = "push"
	OpStat     = "stat"
	OpMkdir    = "mkdir"
	OpSymlink  = "symlink"
	OpRemove   = "remove"
)

// PartSuffix is appended to the destination while a file is being transferred, before it is
// verified and renamed into place. An interrupted transfer leaves the partial file for the next one.
const PartSuffix = ".backscratcher-part"

// ChunkBytes is the size of the data frames of a transfer.
const ChunkBytes = 256 * 1024

// Entry kinds of a manifest.
const (
	KindFile  = "file"
	KindDir   = "dir"
	KindLink  = "link"
	KindOther = "other"
	// KindExcluded is an entry that the request's exclude skipped. It is listed by its path only, and
	// a directory is not entered, so that nothing below it is walked or hashed; a listing that
	// leaves it out could not tell a delete that a directory still holds something.
	KindExcluded = "excluded"
)

// Frame types.
const (
	frameRequest byte = 'Q'
	frameHeader  byte = 'H'
	frameEntry   byte = 'E'
	frameData    byte = 'D'
	frameTrailer byte = 'T'
)

// Limits of one frame's payload: control frames are JSON, data frames are file bytes.
const (
	maxControlFrame = 1 << 20
	maxDataFrame    = 1 << 20
)

// Request starts an operation. Only the fields of the operation are used.
type Request struct {
	Op   string `json:"op"`
	Path string `json:"path"`

	// manifest: names (globs) of entries skipped anywhere below the root before they are walked or
	// hashed (they are listed as KindExcluded), names of directories skipped the same way (none by
	// default), and whether a link to a regular file is listed as that file.
	Exclude        []string `json:"exclude,omitempty"`
	ExcludeDirs    []string `json:"exclude_dirs,omitempty"`
	FollowSymlinks bool     `json:"follow_symlinks,omitempty"`

	// pull and push: the position to continue from and the SHA-256 of the file's first Offset bytes,
	// which the receiver of the request checks against what it holds before it continues.
	Offset       int64  `json:"offset,omitempty"`
	PrefixSHA256 string `json:"prefix_sha256,omitempty"`

	// push: the final size, permission bits (octal), modification time (RFC 3339) and SHA-256 of the
	// file, whether an existing destination is replaced and whether missing parent directories are
	// created. A sender that does not know the SHA-256 in advance leaves it empty.
	Size      int64  `json:"size,omitempty"`
	Mode      string `json:"mode,omitempty"`
	ModTime   string `json:"mod_time,omitempty"`
	SHA256    string `json:"sha256,omitempty"`
	Overwrite bool   `json:"overwrite,omitempty"`
	MakeDirs  bool   `json:"make_dirs,omitempty"`

	// stat: describe what a link points to instead of the link itself.
	Follow bool `json:"follow,omitempty"`
	// symlink: the literal link text with forward slashes.
	Target string `json:"target,omitempty"`
	// remove: succeed when the path does not exist.
	MissingOK bool `json:"missing_ok,omitempty"`
}

// Header answers a request. A non-empty Error ends the operation: nothing follows but the trailer.
type Header struct {
	Error string        `json:"error,omitempty"`
	Cause *failure.Info `json:"cause,omitempty"`
	// manifest: absolute path of the root.
	Root string `json:"root,omitempty"`
	// pull: size, permission bits (octal) and modification time of the file as opened, and the offset
	// of the request. push: the offset the target continues from.
	Size    int64  `json:"size,omitempty"`
	Mode    string `json:"mode,omitempty"`
	ModTime string `json:"mod_time,omitempty"`
	Offset  int64  `json:"offset,omitempty"`
	// stat: the result.
	Stat *Stat `json:"stat,omitempty"`
}

// Stat describes a path.
type Stat struct {
	Exists         bool    `json:"exists"`
	Type           string  `json:"type,omitempty"` // file, dir, symlink or other
	Size           int64   `json:"size,omitempty"`
	Mode           string  `json:"mode,omitempty"`
	ModTime        string  `json:"mod_time,omitempty"`
	LinkTarget     string  `json:"link_target,omitempty"`
	AvailableBytes *uint64 `json:"available_bytes,omitempty"`
}

// Entry is one manifest entry. Kind selects the fields in use: a file has Size, Mode, SHA256 and
// ModTime, a link has Target.
type Entry struct {
	Kind    string `json:"kind"`
	Path    string `json:"path"`
	Size    int64  `json:"size,omitempty"`
	Mode    string `json:"mode,omitempty"`
	SHA256  string `json:"sha256,omitempty"`
	ModTime string `json:"mod_time,omitempty"`
	Target  string `json:"target,omitempty"`
}

// Trailer ends an operation. A non-empty Error means that the operation failed after its header.
type Trailer struct {
	Error string        `json:"error,omitempty"`
	Cause *failure.Info `json:"cause,omitempty"`
	// SHA256 and Size describe the whole file of a pull or a push; Mode and ModTime are those of the
	// source file of a pull.
	SHA256  string `json:"sha256,omitempty"`
	Size    int64  `json:"size,omitempty"`
	Mode    string `json:"mode,omitempty"`
	ModTime string `json:"mod_time,omitempty"`
	// manifest: the number of entries that could not be read.
	Skipped int `json:"skipped,omitempty"`
	// remove: false when the path did not exist.
	Removed bool `json:"removed,omitempty"`
}

// RemoteError is a failure that the other end reported. The operation was refused or failed there.
type RemoteError struct{ Msg string }

func (e *RemoteError) Error() string { return e.Msg }

// ConnError is a failure of the stream itself: it closed or broke, or the peer did not follow the
// protocol. A transfer that fails this way keeps its partial file for the next one.
type ConnError struct{ Err error }

func (e *ConnError) Error() string { return "transfer connection: " + e.Err.Error() }
func (e *ConnError) Unwrap() error { return e.Err }

// connError classifies the end of the stream or the channel as a lost connection. Whether the target
// carried out the operation is not known then. A broken protocol or a full channel is not a loss.
func connError(err error) error {
	code := channel.Code(err)
	if code == channel.CodeClosed || code == channel.CodeAborted || errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF) ||
		errors.Is(err, io.ErrClosedPipe) || errors.Is(err, net.ErrClosed) {
		err = failure.Uncertain(failure.Disconnected).Wrap(err)
	}
	return &ConnError{Err: err}
}

// IsConnError reports whether err is a failure of the stream (see ConnError).
func IsConnError(err error) bool {
	var ce *ConnError
	return errors.As(err, &ce)
}

var errProtocol = errors.New("protocol error")

// frameWriter writes frames to a stream. Control frames and data frames are flushed at once; only the
// entries of a manifest stay in the buffer, until it is full or the next control frame is written.
type frameWriter struct {
	w   *bufio.Writer
	hdr [5]byte
}

func newFrameWriter(w io.Writer) *frameWriter {
	return &frameWriter{w: bufio.NewWriterSize(w, 64*1024)}
}

// write writes one frame without flushing.
func (fw *frameWriter) write(typ byte, payload []byte) error {
	fw.hdr[0] = typ
	binary.BigEndian.PutUint32(fw.hdr[1:], uint32(len(payload)))
	if _, err := fw.w.Write(fw.hdr[:]); err != nil {
		return err
	}
	_, err := fw.w.Write(payload)
	return err
}

func (fw *frameWriter) flush() error { return fw.w.Flush() }

// writeJSON writes a control frame and flushes it.
func (fw *frameWriter) writeJSON(typ byte, v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return err
	}
	if err := fw.write(typ, b); err != nil {
		return err
	}
	return fw.flush()
}

// writeData writes a data frame and flushes it, so that the stream keeps moving.
func (fw *frameWriter) writeData(p []byte) error {
	if err := fw.write(frameData, p); err != nil {
		return err
	}
	return fw.flush()
}

// frameReader reads frames from a stream.
type frameReader struct {
	r   *bufio.Reader
	buf []byte
}

func newFrameReader(r io.Reader) *frameReader {
	return &frameReader{r: bufio.NewReaderSize(r, 64*1024)}
}

// read returns the next frame. The payload is valid until the next call.
func (fr *frameReader) read() (byte, []byte, error) {
	var hdr [5]byte
	if _, err := io.ReadFull(fr.r, hdr[:]); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return 0, nil, err
	}
	n := binary.BigEndian.Uint32(hdr[1:])
	limit := uint32(maxControlFrame)
	if hdr[0] == frameData {
		limit = maxDataFrame
	}
	if n > limit {
		return 0, nil, fmt.Errorf("%w: frame of %d bytes", errProtocol, n)
	}
	if cap(fr.buf) < int(n) {
		fr.buf = make([]byte, n)
	}
	fr.buf = fr.buf[:n]
	if _, err := io.ReadFull(fr.r, fr.buf); err != nil {
		if err == io.EOF {
			err = io.ErrUnexpectedEOF
		}
		return 0, nil, err
	}
	return hdr[0], fr.buf, nil
}

// readJSON reads a frame of the wanted type into v.
func (fr *frameReader) readJSON(want byte, v any) error {
	typ, p, err := fr.read()
	if err != nil {
		return err
	}
	if typ != want {
		return fmt.Errorf("%w: frame %q, want %q", errProtocol, typ, want)
	}
	if err := json.Unmarshal(p, v); err != nil {
		return fmt.Errorf("%w: %v", errProtocol, err)
	}
	return nil
}

func jsonBytes(v any) ([]byte, error) { return json.Marshal(v) }

func jsonUnmarshal(p []byte, v any) error {
	if err := json.Unmarshal(p, v); err != nil {
		return fmt.Errorf("%w: %v", errProtocol, err)
	}
	return nil
}
