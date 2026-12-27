package tools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// FsWriteInput is the input of fs_write.
type FsWriteInput struct {
	Path            string  `json:"path"`
	Content         string  `json:"content"`
	ContentEncoding string  `json:"content_encoding,omitempty" jsonschema:"how content is given: text (default, encoded by charset) or base64 (the bytes as they are)"`
	Mode            string  `json:"mode,omitempty" jsonschema:"overwrite (default), append or create (fail if exists)"`
	Offset          *int64  `json:"offset,omitempty" jsonschema:"write at byte offset without truncating (creates file if missing; incompatible with append and atomic)"`
	MakeDirs        bool    `json:"make_dirs,omitempty" jsonschema:"create missing parent directories"`
	Perm            string  `json:"perm,omitempty" jsonschema:"octal permissions for a new file, e.g. 0644 (ignored on Windows)"`
	Charset         string  `json:"charset,omitempty" jsonschema:"text: charset to write: utf-8 (default), system (host file code page), or a charset name (shift_jis, euc-jp, utf-16le, ...); unrepresentable characters fail"`
	Newline         string  `json:"newline,omitempty" jsonschema:"text: line ending conversion: keep (default), lf, crlf, cr or mixed (mixed = keep); lf, crlf and cr convert CRLF, LF and lone CR alike"`
	Atomic          bool    `json:"atomic,omitempty" jsonschema:"overwrite mode (without offset): write a temp file and rename over target so readers never see partial content; preserves permissions and owner (not on Windows, where the file inherits the ACL of its directory) and symlink target, but not ACLs, xattrs, or hard links"`
	ModTime         *string `json:"mod_time,omitempty" jsonschema:"set the file's modification and access times after writing (RFC 3339, e.g. 2026-11-01T09:00:00Z; fractional seconds are kept as far as the file system stores them)"`
	BOM             bool    `json:"bom,omitempty" jsonschema:"text: prepend a byte order mark (utf-8, utf-16le, utf-16be; only at start of file)"`
	ExpectSHA256    string  `json:"expect_sha256,omitempty" jsonschema:"SHA-256 the current file must have (64 hex digits, any case); checked for every mode and offset, before confirmation; the write is refused if the file differs or does not exist"`
}

// AuditArgs logs content length and SHA-256 instead of raw content.
func (in FsWriteInput) AuditArgs() any {
	sum := sha256.Sum256([]byte(in.Content))
	in.Content = fmt.Sprintf("<%d chars, sha256 %s>", len(in.Content), hex.EncodeToString(sum[:]))
	return in
}

// data encodes Content for writing, applying newline conversion, charset encoding, and optional BOM in text mode.
func (in FsWriteInput) data() ([]byte, error) {
	enc, err := dataEncodingArg("content", in.ContentEncoding, "text", "charset", "text", "base64")
	if err != nil {
		return nil, err
	}
	if enc == "base64" {
		if in.Charset != "" || in.Newline != "" || in.BOM {
			return nil, failure.Errorf(failure.Invalid, "charset, newline and bom apply to content_encoding text only")
		}
		return decodeData("content", enc, "charset", in.Content)
	}

	s, err := textenc.ConvertNewline(in.Content, in.Newline)
	if err != nil {
		return nil, err
	}
	ch, err := writeCharset(in.Charset)
	if err != nil {
		return nil, err
	}
	b, err := ch.Enc.Encode(s)
	if err != nil {
		return nil, err
	}
	if in.BOM {
		bom := ch.Enc.BOM()
		switch {
		case bom == nil:
			return nil, failure.Errorf(failure.Invalid, "bom is not supported for charset %s", ch.Enc.Name)
		case in.Mode == "append" || (in.Offset != nil && *in.Offset > 0):
			return nil, failure.Errorf(failure.Invalid, "bom can be written only at the start of the file")
		}
		b = append(bom, b...)
	}
	return b, nil
}

// FsWriteOutput is the output of fs_write.
type FsWriteOutput struct {
	Path         string `json:"path"`
	BytesWritten int    `json:"bytes_written"`
	Size         int64  `json:"size" jsonschema:"file size after the write"`
	SHA256       string `json:"sha256,omitempty" jsonschema:"SHA-256 of the whole file after the write, lowercase hex; omitted for append and when offset is set"`
}

// AuditSummary reports the bytes written.
func (o FsWriteOutput) AuditSummary() map[string]any {
	return map[string]any{"bytes_written": o.BytesWritten}
}

// checkBeforeConfirm compares expect_sha256 with the file before the user is asked to confirm.
// An empty expect_sha256 leaves the write unchanged. The check does not lock the file.
func (in *FsWriteInput) checkBeforeConfirm(_ context.Context) error {
	if in.ExpectSHA256 == "" {
		return nil
	}
	if err := validateExpectSHA256(in.ExpectSHA256); err != nil {
		return err
	}
	mode, err := enumArg("mode", in.Mode, "overwrite", "overwrite", "append", "create")
	if err != nil {
		return err
	}
	// create never writes when expect_sha256 is set: an existing path keeps the create error,
	// and a missing path is not created.
	if mode == "create" {
		if _, err := os.Lstat(in.Path); errors.Is(err, os.ErrNotExist) {
			return errExpectSHA256Missing
		} else if err != nil {
			return err
		}
		return exclusiveCreateError(in.Path)
	}
	sum, err := hashPathSHA256(in.Path)
	if errors.Is(err, os.ErrNotExist) {
		return errExpectSHA256Missing
	}
	if err != nil {
		return err
	}
	if !strings.EqualFold(sum, in.ExpectSHA256) {
		return errExpectSHA256Mismatch(sum, in.ExpectSHA256)
	}
	return nil
}

func (d *Deps) fsWrite(ctx context.Context, _ *mcp.CallToolRequest, in FsWriteInput) (*mcp.CallToolResult, FsWriteOutput, error) {
	var modTime time.Time
	if in.ModTime != nil {
		var err error
		modTime, err = time.Parse(time.RFC3339Nano, *in.ModTime)
		if err != nil {
			return nil, FsWriteOutput{}, failure.Errorf(failure.Invalid, "invalid mod_time %q (use RFC 3339, for example 2026-11-01T09:00:00Z)", *in.ModTime)
		}
		// Keep the timestamp within the range representable as Unix nanoseconds.
		earliest := time.Date(1677, time.September, 22, 0, 0, 0, 0, time.UTC)
		latest := time.Date(2262, time.April, 11, 0, 0, 0, 0, time.UTC)
		if modTime.Before(earliest) || modTime.After(latest) {
			return nil, FsWriteOutput{}, failure.Errorf(failure.Invalid, "invalid mod_time %q (out of range: use a time between 1677-09-22 and 2262-04-11)", *in.ModTime)
		}
	}
	mode, err := enumArg("mode", in.Mode, "overwrite", "overwrite", "append", "create")
	if err != nil {
		return nil, FsWriteOutput{}, err
	}
	flag := os.O_WRONLY | os.O_CREATE | map[string]int{"overwrite": os.O_TRUNC, "append": os.O_APPEND, "create": os.O_EXCL}[mode]
	if in.Offset != nil {
		// A write at an offset replaces only that range without truncating the existing content.
		switch {
		case *in.Offset < 0:
			return nil, FsWriteOutput{}, failure.Errorf(failure.Invalid, "offset must not be negative: %d", *in.Offset)
		case flag&os.O_APPEND != 0:
			return nil, FsWriteOutput{}, failure.Errorf(failure.Invalid, "offset cannot be combined with mode append")
		}
		flag &^= os.O_TRUNC
	}
	data, err := in.data()
	if err != nil {
		return nil, FsWriteOutput{}, err
	}

	perm := fs.FileMode(0o644)
	if in.Perm != "" {
		perm, err = parsePerm(in.Perm)
		if err != nil {
			return nil, FsWriteOutput{}, err
		}
	}
	if in.MakeDirs {
		if err := os.MkdirAll(filepath.Dir(in.Path), 0o755); err != nil {
			return nil, FsWriteOutput{}, err
		}
	}

	n, size := len(data), int64(len(data))
	if in.Atomic {
		if in.Mode != "" && in.Mode != "overwrite" || in.Offset != nil {
			return nil, FsWriteOutput{}, failure.Errorf(failure.Invalid, "atomic works only with mode overwrite and without offset")
		}
		if err := replaceAtomically(ctx, in.Path, data, perm); err != nil {
			return nil, FsWriteOutput{}, err
		}
	} else {
		n, size, err = writeFile(ctx, in.Path, data, flag, perm, in.Offset)
		if err != nil {
			return nil, FsWriteOutput{}, err
		}
	}
	if in.ModTime != nil {
		if err := os.Chtimes(in.Path, modTime, modTime); err != nil {
			return nil, FsWriteOutput{}, fmt.Errorf("set mod_time: %w", err)
		}
	}
	return nil, FsWriteOutput{Path: absPath(in.Path), BytesWritten: n, Size: size, SHA256: writtenSHA256(mode, in.Offset, data)}, nil
}

func writeFile(ctx context.Context, path string, data []byte, flag int, perm fs.FileMode, offset *int64) (int, int64, error) {
	f, err := openChecked(ctx, path, flag, perm)
	if err != nil {
		return 0, 0, err
	}
	var n int
	if offset != nil {
		n, err = f.WriteAt(data, *offset)
	} else {
		n, err = f.Write(data)
	}
	var size int64
	if err == nil {
		var info fs.FileInfo
		if info, err = f.Stat(); err == nil {
			size = info.Size()
		}
	}
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return n, size, err
}

// writtenSHA256 is the SHA-256 of a write that replaced the whole file.
// Appends and offset writes leave the field empty so it is omitted.
func writtenSHA256(mode string, offset *int64, data []byte) string {
	if offset != nil || mode == "append" {
		return ""
	}
	return contentSHA256(data)
}

func contentSHA256(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

func hashPathSHA256(path string) (string, error) {
	_, sum, err := wire.HashFile(path)
	return sum, err
}

// validateExpectSHA256 accepts 64 hexadecimal digits, in either case.
func validateExpectSHA256(s string) error {
	if len(s) != 64 {
		return failure.Errorf(failure.Invalid, "expect_sha256: must be 64 hexadecimal characters")
	}
	if _, err := hex.DecodeString(s); err != nil {
		return failure.Errorf(failure.Invalid, "expect_sha256: must be 64 hexadecimal characters")
	}
	return nil
}

// errExpectSHA256Missing is the error for expect_sha256 when the path does not exist.
var errExpectSHA256Missing = failure.Errorf(failure.Missing, "expect_sha256: file does not exist")

// errExpectSHA256Mismatch reports got, the lowercase digest of the current file, against want,
// the expect_sha256 string the caller passed.
func errExpectSHA256Mismatch(got, want string) error {
	return failure.Errorf(failure.Changed, "file changed: sha256 is %s, expected %s", got, want)
}

// exclusiveCreateError is the error os.OpenFile returns for mode create when the path exists.
// It does not create the path. If the path disappeared, the empty file from the race is removed.
func exclusiveCreateError(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	f.Close()
	os.Remove(path)
	return errExpectSHA256Missing
}

// parsePerm accepts the same octal form as fs_write (for example 0755).
func parsePerm(s string) (fs.FileMode, error) {
	p, err := strconv.ParseUint(s, 8, 32)
	if err != nil {
		return 0, failure.Errorf(failure.Invalid, "invalid perm %q", s)
	}
	return fs.FileMode(p), nil
}
