// Package wire holds the names and payloads that backscratcher bridge and the target's tools agree
// on, so the bridge does not depend on the tool implementations.
package wire

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"
)

// BridgeClientName is the client name backscratcher bridge connects with. It only identifies the
// client: no tool treats a client of this name differently from any other.
const BridgeClientName = "backscratcher-bridge"

// ManifestEntry is the metadata and hash of one file.
type ManifestEntry struct {
	Path    string `json:"path" jsonschema:"path relative to root, with forward slashes"`
	Size    int64  `json:"size"`
	Mode    string `json:"mode" jsonschema:"permission bits in octal, e.g. 0644"`
	SHA256  string `json:"sha256"`
	ModTime string `json:"mod_time" jsonschema:"modification time in RFC 3339 UTC with fractional seconds when present"`
}

// ManifestLink describes one symbolic link without resolving its target.
type ManifestLink struct {
	Path   string `json:"path" jsonschema:"link path relative to root, with forward slashes"`
	Target string `json:"target" jsonschema:"link text with forward slashes"`
}

// FsManifestOutput is the output of fs_manifest.
//
// Dirs lists directories the walk enters below root, including empty ones. Links lists
// symbolic links below root, and Others the entries that are none of these nor regular files
// (FIFOs, sockets, devices, Windows junctions). All three are empty with include or a file root.
// All entries share one sequence in walk order for max_files, the output limit and pagination.
type FsManifestOutput struct {
	Root            string          `json:"root"`
	Files           []ManifestEntry `json:"files"`
	Dirs            []string        `json:"dirs" jsonschema:"directories below root, relative to root with forward slashes; empty with include or a file root"`
	Links           []ManifestLink  `json:"links" jsonschema:"symbolic links below root, excluding junctions; empty with include or a file root"`
	Others          []string        `json:"others" jsonschema:"entries below root that are not regular files, directories or symbolic links (FIFOs, sockets, devices, Windows junctions), relative to root with forward slashes; empty with include or a file root"`
	Skipped         int             `json:"skipped,omitempty" jsonschema:"number of unreadable entries, including links whose text could not be read"`
	NextCursor      string          `json:"next_cursor,omitempty" jsonschema:"opaque position for the next page on the same target process"`
	CursorWarning   string          `json:"cursor_warning,omitempty" jsonschema:"position_changed when the previous position changed or disappeared"`
	PageLimitReason string          `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool            `json:"truncated,omitempty" jsonschema:"stopped at max_files or the output limit (files, dirs, links and others may be cut); continue with offset=next_offset"`
	NextOffset      int             `json:"next_offset,omitempty" jsonschema:"offset of the first entry (file, directory, link or other) not returned (only when truncated)"`
}

// HashFile returns the size and hex SHA-256 of the file at path, the digest ManifestEntry.SHA256
// carries, so both ends compare files the same way.
func HashFile(path string) (size int64, sum string, err error) {
	return HashFileContext(context.Background(), path)
}

// ctxReader fails reads once ctx is done.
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

// HashFileContext is HashFile that stops with ctx's error when ctx is done, checking between reads.
func HashFileContext(ctx context.Context, path string) (size int64, sum string, err error) {
	f, err := os.Open(path)
	if err != nil {
		return 0, "", err
	}
	defer f.Close()
	h := sha256.New()
	if size, err = io.Copy(h, ctxReader{ctx, f}); err != nil {
		return 0, "", err
	}
	return size, hex.EncodeToString(h.Sum(nil)), nil
}
