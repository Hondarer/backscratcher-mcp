package tools

import (
	"bytes"
	"compress/bzip2"
	"compress/gzip"
	"io"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// Compression formats, detected by the first bytes of a file.
const (
	compGzip  = "gzip"
	compBzip2 = "bzip2"
	compZstd  = "zstd"
	compXz    = "xz"
)

const (
	// maxZstdWindow is the largest zstd window (the memory a decoder may need) that is accepted.
	maxZstdWindow = 64 << 20
	// maxXzDict is the largest xz dictionary that is accepted.
	maxXzDict = 64 << 20
	// compMagicLen is how many leading bytes detectCompression needs.
	compMagicLen = 6
)

// detectCompression names the compression format whose magic bytes start head, or "".
func detectCompression(head []byte) string {
	switch {
	case bytes.HasPrefix(head, []byte{0x1f, 0x8b}):
		return compGzip
	case bytes.HasPrefix(head, []byte("BZh")):
		return compBzip2
	case bytes.HasPrefix(head, []byte{0x28, 0xb5, 0x2f, 0xfd}):
		return compZstd
	case bytes.HasPrefix(head, []byte{0xfd, 0x37, 0x7a, 0x58, 0x5a, 0x00}):
		return compXz
	}
	return ""
}

// newDecompressor returns a reader of the decompressed bytes of r, which must be in the format comp.
// zstd decodes on one goroutine with a window of at most 64 MiB and xz accepts a dictionary of at
// most 64 MiB; an input that needs more is an error. Close releases the decoder, not r.
func newDecompressor(r io.Reader, comp string) (io.ReadCloser, error) {
	switch comp {
	case compGzip:
		zr, err := gzip.NewReader(r)
		if err != nil {
			return nil, failure.Errorf(failure.Invalid, "invalid gzip data: %w", err)
		}
		return zr, nil
	case compBzip2:
		return io.NopCloser(bzip2.NewReader(r)), nil
	case compZstd:
		zr, err := zstd.NewReader(r, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxWindow(maxZstdWindow))
		if err != nil {
			return nil, failure.Errorf(failure.Invalid, "invalid zstd data: %w", err)
		}
		return zstdCloser{zr}, nil
	case compXz:
		xr, err := xz.ReaderConfig{DictCap: maxXzDict}.NewReader(r)
		if err != nil {
			return nil, failure.Errorf(failure.Invalid, "invalid xz data: %w", err)
		}
		return io.NopCloser(xr), nil
	}
	return nil, failure.Errorf(failure.Invalid, "unknown compression %q", comp)
}

// zstdCloser adapts the decoder, whose Close returns nothing.
type zstdCloser struct{ *zstd.Decoder }

func (z zstdCloser) Close() error { z.Decoder.Close(); return nil }
