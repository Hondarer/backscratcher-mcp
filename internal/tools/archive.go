package tools

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"cmp"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/fswalk"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

const (
	// maxArchiveListEntries is the most entries archive_list returns per call.
	maxArchiveListEntries = 10000
	// maxArchiveScanBytes caps the decompressed bytes read while walking a compressed tar, so that a decompression
	// bomb cannot keep the server busy.
	maxArchiveScanBytes = 1 << 30
	// defaultArchiveReadBytes and maxArchiveReadBytes are the default and hard cap of
	// archive_read's max_decompressed_bytes.
	defaultArchiveReadBytes = 32 << 20
	maxArchiveReadBytes     = 64 << 20
	// maxLinkTargetBytes is the longest symbolic link target read from a zip entry.
	maxLinkTargetBytes = 4096
)

// Archive formats.
const (
	formatTar    = "tar"
	formatTarGz  = "tar.gz"
	formatZip    = "zip"
	formatGz     = "gz" // a single compressed file, not an archive
	formatTarBz2 = "tar.bz2"
	formatTarZst = "tar.zst"
	formatTarXz  = "tar.xz"
	formatBz2    = "bz2" // single compressed files
	formatZst    = "zst"
	formatXz     = "xz"
)

// formatComp relates each compression (comp) to the format of a tar compressed with it (tar) and
// the format of a single file compressed with it (single).
var formatComp = []struct{ comp, tar, single string }{
	{compGzip, formatTarGz, formatGz},
	{compBzip2, formatTarBz2, formatBz2},
	{compZstd, formatTarZst, formatZst},
	{compXz, formatTarXz, formatXz},
}

// tarCompression returns the compression of a compressed tar kind, or "".
func tarCompression(kind string) string {
	for _, f := range formatComp {
		if f.tar == kind {
			return f.comp
		}
	}
	return ""
}

// singleCompression returns the compression of a single compressed file kind, or "".
func singleCompression(kind string) string {
	for _, f := range formatComp {
		if f.single == kind {
			return f.comp
		}
	}
	return ""
}

// tarKindOf returns the compressed tar kind of a single compressed file kind.
func tarKindOf(single string) string {
	for _, f := range formatComp {
		if f.single == single {
			return f.tar
		}
	}
	return ""
}

// registerArchive defines archive_list and archive_read.
func registerArchive(r *Registry, d *Deps) {
	add(r, groupFiles, &mcp.Tool{
		Name:  "archive_list",
		Title: "List archive entries",
		Description: "List the entries of a .tar, .tar.gz (.tgz), .tar.bz2 (.tbz2, .tbz), .tar.zst (.tzst), .tar.xz (.txz) or .zip archive without extracting anything (name, type, size, compressed_size, mode, mod_time, link_target). " +
			"glob filters by name (same syntax as search_find). Paged by max_entries/offset (next_offset). Read entries with archive_read.",
		Annotations: readOnly(),
	}, d.archiveList)
	add(r, groupFiles, &mcp.Tool{
		Name:  "archive_read",
		Title: "Read inside an archive",
		Description: "Read or grep one file inside a .tar, .tar.gz, .tar.bz2, .tar.zst, .tar.xz or .zip archive (entry; the extension selects the format and a mismatching content is an error), or a single .gz, .bz2, .zst or .xz file (no entry), without extracting to disk. " +
			"Line mode: line_start (1-based), max_lines, line_numbers; tail_lines reads the last lines; grep (Go RE2, case-insensitive unless case_sensitive) returns matching lines. " +
			"Decompression stops at max_decompressed_bytes (default 32 MiB, at most 64 MiB). Auto-decodes non-UTF-8 text encodings. Symbolic links and directories in an archive are never followed.",
		Annotations: readOnly(),
	}, d.archiveRead)
}

// detectFormat decides the format of an archive from its name, and for an unknown name from its content.
func detectFormat(f *os.File, name string) (string, error) {
	lower := strings.ToLower(name)
	switch {
	case strings.HasSuffix(lower, ".tar.gz"), strings.HasSuffix(lower, ".tgz"):
		return formatTarGz, nil
	case strings.HasSuffix(lower, ".tar.bz2"), strings.HasSuffix(lower, ".tbz2"), strings.HasSuffix(lower, ".tbz"):
		return formatTarBz2, nil
	case strings.HasSuffix(lower, ".tar.zst"), strings.HasSuffix(lower, ".tzst"):
		return formatTarZst, nil
	case strings.HasSuffix(lower, ".tar.xz"), strings.HasSuffix(lower, ".txz"):
		return formatTarXz, nil
	case strings.HasSuffix(lower, ".tar"):
		return formatTar, nil
	case strings.HasSuffix(lower, ".zip"):
		return formatZip, nil
	case strings.HasSuffix(lower, ".gz"):
		return formatGz, nil
	case strings.HasSuffix(lower, ".bz2"):
		return formatBz2, nil
	case strings.HasSuffix(lower, ".zst"):
		return formatZst, nil
	case strings.HasSuffix(lower, ".xz"):
		return formatXz, nil
	}
	head := make([]byte, 512)
	n, _ := f.ReadAt(head, 0)
	head = head[:n]
	switch {
	case len(head) >= 4 && string(head[:2]) == "PK" && (head[2] == 3 && head[3] == 4 || head[2] == 5 && head[3] == 6):
		return formatZip, nil
	case isTarHeader(head):
		return formatTar, nil
	}
	for _, fc := range formatComp {
		if detectCompression(head) == fc.comp {
			return fc.single, nil
		}
	}
	return "", failure.Errorf(failure.Invalid, "unsupported archive format (supported: .tar, .tar.gz/.tgz, .tar.bz2/.tbz2/.tbz, .tar.zst/.tzst, .tar.xz/.txz, .zip, and single .gz/.bz2/.zst/.xz for archive_read)")
}

// isTarHeader reports whether b starts like a tar archive (POSIX or GNU magic).
func isTarHeader(b []byte) bool { return len(b) >= 262 && string(b[257:262]) == "ustar" }

// compressedIsTar reports whether the file f, compressed as comp, holds a tar archive.
func compressedIsTar(f *os.File, comp string) bool {
	zr, err := newDecompressor(io.NewSectionReader(f, 0, 1<<62), comp)
	if err != nil {
		return false
	}
	defer zr.Close()
	head := make([]byte, 512)
	n, _ := io.ReadFull(zr, head)
	return isTarHeader(head[:n])
}

// archiveStream is an archive opened for walking its entries.
type archiveStream struct {
	zr *zip.Reader // zip
	tr *tar.Reader // tar, tar.gz, tar.bz2, tar.zst, tar.xz
	gz io.Closer   // the decompressor of a compressed tar (gzip, bzip2, zstd or xz)
}

// Close releases the decompressor; the file stays the caller's to close.
func (a *archiveStream) Close() {
	if a.gz != nil {
		a.gz.Close()
	}
}

// openArchive opens f as an archive of the given format. The tar stream of a compressed tar
// (.tar.gz, .tar.bz2, .tar.zst, .tar.xz) is cut at maxArchiveScanBytes and stops when ctx ends.
func openArchive(ctx context.Context, f *os.File, size int64, kind string) (*archiveStream, error) {
	a := &archiveStream{}
	switch kind {
	case formatZip:
		zr, err := zip.NewReader(f, size)
		if err != nil {
			return nil, failure.Errorf(failure.Invalid, "invalid zip archive: %w", err)
		}
		a.zr = zr
	case formatTar:
		a.tr = tar.NewReader(f) // a file is seekable, so entry data is skipped without reading it
	case formatTarGz, formatTarBz2, formatTarZst, formatTarXz:
		comp := tarCompression(kind)
		// The extension chooses the format; content in another format is an error, not a guess.
		head := make([]byte, compMagicLen)
		n, _ := f.ReadAt(head, 0)
		if got := detectCompression(head[:n]); got != comp {
			return nil, failure.Errorf(failure.Invalid, "not %s data although the name says %s", comp, kind)
		}
		zr, err := newDecompressor(bufio.NewReaderSize(f, 64*1024), comp)
		if err != nil {
			return nil, err
		}
		a.gz = zr
		a.tr = tar.NewReader(ctxReader{ctx, newCapReader(zr, maxArchiveScanBytes)})
	default:
		return nil, failure.Errorf(failure.Invalid, "%s is not an archive", kind)
	}
	return a, nil
}

// tarEntryType names the type of a tar entry.
func tarEntryType(h *tar.Header) string {
	switch h.Typeflag {
	case tar.TypeReg, tar.TypeRegA, tar.TypeGNUSparse, tar.TypeCont:
		return "file"
	case tar.TypeDir:
		return "dir"
	case tar.TypeSymlink:
		return "symlink"
	case tar.TypeLink:
		return "hardlink"
	}
	return "other"
}

func formatTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.UTC().Format(time.RFC3339)
}

// cleanEntryName makes an entry name valid UTF-8 for output.
func cleanEntryName(name string) string { return strings.ToValidUTF8(name, "�") }

// normalizeEntryName makes entry names comparable: no leading "./" and no trailing "/".
func normalizeEntryName(name string) string {
	name = strings.ReplaceAll(name, `\`, "/")
	for strings.HasPrefix(name, "./") {
		name = name[2:]
	}
	return strings.TrimRight(name, "/")
}

// ArchiveListInput is the input of archive_list.
type ArchiveListInput struct {
	Path       string `json:"path" jsonschema:"archive file (.tar, .tar.gz/.tgz, .tar.bz2/.tbz2/.tbz, .tar.zst/.tzst, .tar.xz/.txz or .zip)"`
	Glob       string `json:"glob,omitempty" jsonschema:"only entries matching this glob: base name without '/' (*.log) or full entry name with '/' (logs/**/*.txt)"`
	MaxEntries int    `json:"max_entries,omitempty" jsonschema:"max entries to return (default 1000, max 10000; larger values are an error)"`
	Offset     int    `json:"offset,omitempty" jsonschema:"matching entries to skip; pass next_offset to continue a truncated listing"`
}

// PathArgs passes the archive to the policy check as a read target.
func (in ArchiveListInput) PathArgs() (read, write []string) { return []string{in.Path}, nil }

// ArchiveEntry is one entry of an archive.
type ArchiveEntry struct {
	Name           string `json:"name" jsonschema:"entry name as stored in the archive (may contain ../ or an absolute path; nothing is extracted)"`
	Type           string `json:"type" jsonschema:"file, dir, symlink, hardlink or other"`
	Size           int64  `json:"size" jsonschema:"uncompressed size in bytes"`
	CompressedSize int64  `json:"compressed_size,omitempty" jsonschema:"zip: compressed size in bytes (not available for tar formats)"`
	Mode           string `json:"mode"`
	ModTime        string `json:"mod_time,omitempty"`
	LinkTarget     string `json:"link_target,omitempty" jsonschema:"symlink and hardlink: the target as stored"`
}

// ArchiveListOutput is the output of archive_list.
type ArchiveListOutput struct {
	Path            string         `json:"path"`
	Format          string         `json:"format" jsonschema:"tar, tar.gz, tar.bz2, tar.zst, tar.xz or zip"`
	Entries         []ArchiveEntry `json:"entries"`
	TotalEntries    int            `json:"total_entries" jsonschema:"entries matching glob in the whole archive (counted so far when incomplete)"`
	PageLimitReason string         `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool           `json:"truncated,omitempty" jsonschema:"stopped at max_entries or the output limit; continue with offset=next_offset"`
	NextOffset      int            `json:"next_offset,omitempty" jsonschema:"offset of the first entry not returned (only when truncated)"`
	Incomplete      bool           `json:"incomplete,omitempty" jsonschema:"the archive could not be read to its end (damaged, or decompressed size over 1 GiB); see warnings"`
	Warnings        []string       `json:"warnings,omitempty"`
}

// AuditSummary reports the size of the result.
func (o ArchiveListOutput) AuditSummary() map[string]any {
	return map[string]any{"format": o.Format, "entries": len(o.Entries), "total_entries": o.TotalEntries}
}

func (d *Deps) archiveList(ctx context.Context, req *mcp.CallToolRequest, in ArchiveListInput) (*mcp.CallToolResult, ArchiveListOutput, error) {
	out := ArchiveListOutput{Path: in.Path, Entries: []ArchiveEntry{}}
	if in.Path == "" {
		return nil, out, failure.Errorf(failure.Invalid, "path is required")
	}
	maxEntries, err := boundedArg("max_entries", in.MaxEntries, 1000, maxArchiveListEntries, "")
	if err != nil {
		return nil, out, err
	}
	if err := nonNegativeArg("offset", in.Offset); err != nil {
		return nil, out, err
	}
	g, err := compileGlob(in.Glob)
	if err != nil {
		return nil, out, failure.Errorf(failure.Invalid, "glob: %w", err)
	}
	f, info, err := openRegular(in.Path, "archive_list")
	if err != nil {
		return nil, out, err
	}
	defer f.Close()
	kind, err := detectFormat(f, in.Path)
	if comp := singleCompression(kind); err == nil && comp != "" {
		if compressedIsTar(f, comp) {
			kind = tarKindOf(kind)
		} else {
			err = failure.Errorf(failure.Invalid, "a single compressed file has no entries; read it with archive_read")
		}
	}
	if err != nil {
		return nil, out, err
	}
	a, err := openArchive(ctx, f, info.Size(), kind)
	if err != nil {
		return nil, out, err
	}
	defer a.Close()
	out.Format = kind

	pg := newPager(in.Offset, maxEntries, d.Cfg.MaxOutputBytes)
	pr := d.progress(ctx, req)
	visit := func(e ArchiveEntry) {
		name := normalizeEntryName(e.Name)
		if !g.match(name, path.Base(name)) {
			return
		}
		out.TotalEntries++
		if out.TotalEntries%1000 == 0 {
			pr.report(float64(out.TotalEntries), 0, fmt.Sprintf("%d entries", out.TotalEntries), false)
		}
		if pg.truncated {
			return // the rest is only counted
		}
		if include, _ := pg.take(e); include {
			out.Entries = append(out.Entries, e)
		}
	}

	switch kind {
	case formatZip:
		for _, zf := range a.zr.File {
			if err := ctx.Err(); err != nil {
				return nil, out, err
			}
			visit(zipEntry(zf))
		}
	default:
		for {
			if err := ctx.Err(); err != nil {
				return nil, out, err
			}
			h, err := a.tr.Next()
			if errors.Is(err, io.EOF) {
				break
			}
			if err != nil {
				if cerr := ctx.Err(); cerr != nil {
					return nil, out, cerr
				}
				msg := fmt.Sprintf("archive could not be read past entry %d: %v", out.TotalEntries, err)
				if errors.Is(err, errCapped) {
					msg = fmt.Sprintf("decompressed size exceeds %d MiB; entries after entry %d are not listed", maxArchiveScanBytes>>20, out.TotalEntries)
				}
				out.Incomplete = true
				out.Warnings = append(out.Warnings, msg)
				break
			}
			visit(ArchiveEntry{
				Name:       cleanEntryName(h.Name),
				Type:       tarEntryType(h),
				Size:       h.Size,
				Mode:       h.FileInfo().Mode().String(),
				ModTime:    formatTime(h.ModTime),
				LinkTarget: cleanEntryName(h.Linkname),
			})
		}
	}
	out.PageLimitReason = pg.reason
	out.Truncated, out.NextOffset = pg.truncated, pg.next()
	return nil, out, nil
}

// zipEntry describes a zip entry; the link target of a symbolic link is read from its content.
func zipEntry(zf *zip.File) ArchiveEntry {
	mode := zf.Mode()
	e := ArchiveEntry{
		Name:           cleanEntryName(zf.Name),
		Type:           fswalk.Kind(mode),
		Size:           int64(zf.UncompressedSize64),
		CompressedSize: int64(zf.CompressedSize64),
		Mode:           mode.String(),
		ModTime:        formatTime(zf.Modified),
	}
	if mode&fs.ModeSymlink != 0 && zf.UncompressedSize64 <= maxLinkTargetBytes {
		if rc, err := zf.Open(); err == nil {
			b, _ := io.ReadAll(io.LimitReader(rc, maxLinkTargetBytes))
			rc.Close()
			e.LinkTarget = cleanEntryName(string(b))
		}
	}
	return e
}

// ArchiveReadInput is the input of archive_read.
type ArchiveReadInput struct {
	Path                 string `json:"path" jsonschema:"archive (.tar, .tar.gz, .tar.bz2, .tar.zst, .tar.xz, .zip) or a single .gz, .bz2, .zst or .xz file"`
	Entry                string `json:"entry,omitempty" jsonschema:"entry name as shown by archive_list (a leading ./ is ignored); required for archives, omitted for a single compressed file"`
	LineStart            int    `json:"line_start,omitempty" jsonschema:"1-based first line (default 1); with grep, the first line searched; not with tail_lines"`
	MaxLines             int    `json:"max_lines,omitempty" jsonschema:"max lines (or with grep, matching lines) to return (default 2000, max 100000; larger values are an error)"`
	TailLines            int    `json:"tail_lines,omitempty" jsonschema:"return the last N lines (max 10000; larger values are an error); needs the whole entry within max_decompressed_bytes; with grep, search only those lines; not with line_start"`
	LineNumbers          bool   `json:"line_numbers,omitempty" jsonschema:"prefix lines with a 6-wide right-aligned line number and tab (strip the prefixes before passing text to fs_edit)"`
	Grep                 string `json:"grep,omitempty" jsonschema:"Go RE2 regular expression: return only matching lines as matches"`
	CaseSensitive        bool   `json:"case_sensitive,omitempty" jsonschema:"match grep case-sensitively (default false)"`
	Charset              string `json:"charset,omitempty" jsonschema:"text encoding: auto (default: BOM, then per-line UTF-8 if valid, else host file code page), utf-8, system, or a charset name (shift_jis, euc-jp, utf-16le, ...)"`
	MaxDecompressedBytes int64  `json:"max_decompressed_bytes,omitempty" jsonschema:"stop decompressing after this many bytes of the entry (default 32 MiB, max 64 MiB = 67108864; larger values are an error); protects against zip and gzip bombs"`
}

// PathArgs passes the archive to the policy check as a read target.
func (in ArchiveReadInput) PathArgs() (read, write []string) { return []string{in.Path}, nil }

// ArchiveMatch is one line selected by grep.
type ArchiveMatch struct {
	Line int    `json:"line" jsonschema:"1-based line number"`
	Text string `json:"text"`
}

// ArchiveReadOutput is the output of archive_read.
type ArchiveReadOutput struct {
	Path              string         `json:"path"`
	Entry             string         `json:"entry,omitempty"`
	Content           string         `json:"content,omitempty" jsonschema:"the lines read, each ending with a newline (not with grep)"`
	Matches           []ArchiveMatch `json:"matches,omitempty" jsonschema:"grep: the matching lines"`
	LineStart         int            `json:"line_start" jsonschema:"1-based number of the first line returned"`
	LinesReturned     int            `json:"lines_returned"`
	EOF               bool           `json:"eof" jsonschema:"the end of the entry was reached"`
	Truncated         bool           `json:"truncated,omitempty" jsonschema:"stopped at the output limit or max_decompressed_bytes; without tail_lines, continue with line_start=next_line_start"`
	NextLineStart     int            `json:"next_line_start,omitempty" jsonschema:"line to pass as line_start to continue (only when more lines remain)"`
	Charset           string         `json:"charset,omitempty" jsonschema:"encoding the text was read as"`
	DecompressedBytes int64          `json:"decompressed_bytes" jsonschema:"bytes of the entry decompressed by this call"`
	Warning           string         `json:"warning,omitempty"`
}

// AuditSummary reports the size of the result.
func (o ArchiveReadOutput) AuditSummary() map[string]any {
	return map[string]any{"lines_returned": o.LinesReturned, "decompressed_bytes": o.DecompressedBytes}
}

func (d *Deps) archiveRead(ctx context.Context, req *mcp.CallToolRequest, in ArchiveReadInput) (*mcp.CallToolResult, ArchiveReadOutput, error) {
	out := ArchiveReadOutput{Path: in.Path, Entry: in.Entry}
	switch {
	case in.Path == "":
		return nil, out, failure.Errorf(failure.Invalid, "path is required")
	}
	if err := nonNegativeArg("line_start", in.LineStart); err != nil {
		return nil, out, err
	}
	if err := checkArg("max_lines", in.MaxLines, maxReadLines, ""); err != nil {
		return nil, out, err
	}
	if err := checkArg("tail_lines", in.TailLines, maxTailLines, ""); err != nil {
		return nil, out, err
	}
	maxBytes, err := boundedArg("max_decompressed_bytes", in.MaxDecompressedBytes, defaultArchiveReadBytes, maxArchiveReadBytes, "")
	if err != nil {
		return nil, out, err
	}
	if in.TailLines > 0 && in.LineStart > 0 {
		return nil, out, failure.Errorf(failure.Invalid, "tail_lines and line_start are mutually exclusive")
	}
	re, err := compileGrep(in.Grep, in.CaseSensitive)
	if err != nil {
		return nil, out, err
	}
	ch, err := readCharset(in.Charset)
	if err != nil {
		return nil, out, err
	}
	f, info, err := openRegular(in.Path, "archive_read")
	if err != nil {
		return nil, out, err
	}
	defer f.Close()
	kind, err := detectFormat(f, in.Path)
	if err != nil {
		return nil, out, err
	}
	single := singleCompression(kind)
	switch {
	case single != "" && in.Entry != "":
		if !compressedIsTar(f, single) {
			return nil, out, failure.Errorf(failure.Invalid, "a single compressed file has no entries; omit entry")
		}
		kind = tarKindOf(kind)
		single = ""
	case single == "" && in.Entry == "":
		return nil, out, failure.Errorf(failure.Invalid, "entry is required for an archive (list the entries with archive_list)")
	}

	// raw yields the entry's decompressed bytes.
	var raw io.Reader
	switch {
	case single != "":
		head := make([]byte, compMagicLen)
		n, _ := f.ReadAt(head, 0)
		if got := detectCompression(head[:n]); got != single {
			return nil, out, failure.Errorf(failure.Invalid, "not %s data although the name says %s", single, kind)
		}
		zr, err := newDecompressor(bufio.NewReaderSize(f, 64*1024), single)
		if err != nil {
			return nil, out, err
		}
		defer zr.Close()
		raw = zr
	default:
		a, err := openArchive(ctx, f, info.Size(), kind)
		if err != nil {
			return nil, out, err
		}
		defer a.Close()
		rc, err := d.findEntry(ctx, req, a, in.Entry)
		if err != nil {
			return nil, out, err
		}
		defer rc.Close()
		raw = rc
	}
	capped := newCapReader(ctxReader{ctx, raw}, maxBytes)

	return d.readArchiveText(ctx, capped, ch, re, in, out)
}

// findEntry positions a at the entry named name and returns a reader of its content. Only regular
// files are read: a directory, link or device entry is refused, and nothing is resolved or extracted.
func (d *Deps) findEntry(ctx context.Context, req *mcp.CallToolRequest, a *archiveStream, name string) (io.ReadCloser, error) {
	want := normalizeEntryName(name)
	notRegular := func(typ string) error {
		return failure.Errorf(failure.Invalid, "entry %q is a %s, not a regular file; archive_read reads regular files only", name, typ)
	}
	if a.zr != nil {
		for _, zf := range a.zr.File {
			if normalizeEntryName(zf.Name) != want {
				continue
			}
			if m := zf.Mode(); !m.IsRegular() {
				return nil, notRegular(fswalk.Kind(m))
			}
			rc, err := zf.Open()
			if err != nil {
				return nil, fmt.Errorf("entry %q: %w", name, err)
			}
			return rc, nil
		}
		return nil, failure.Errorf(failure.Missing, "entry %q not found (list the entries with archive_list)", name)
	}
	pr := d.progress(ctx, req)
	for n := 1; ; n++ {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		h, err := a.tr.Next()
		if errors.Is(err, io.EOF) {
			return nil, failure.Errorf(failure.Missing, "entry %q not found (list the entries with archive_list)", name)
		}
		if err != nil {
			if errors.Is(err, errCapped) {
				err = failure.Errorf(failure.Unknown, "decompressed size exceeds %d MiB before the entry was reached", maxArchiveScanBytes>>20)
			}
			return nil, fmt.Errorf("archive could not be read: %w", err)
		}
		if n%1000 == 0 {
			pr.report(float64(n), 0, fmt.Sprintf("searching entry %d", n), false)
		}
		if normalizeEntryName(h.Name) != want {
			continue
		}
		if typ := tarEntryType(h); typ != "file" {
			return nil, notRegular(typ)
		}
		return io.NopCloser(a.tr), nil
	}
}

// readArchiveText turns the entry's bytes into the lines asked for.
func (d *Deps) readArchiveText(ctx context.Context, src *capReader, ch textenc.Choice, re *regexp.Regexp, in ArchiveReadInput, out ArchiveReadOutput) (*mcp.CallToolResult, ArchiveReadOutput, error) {
	limit := d.Cfg.MaxOutputBytes
	maxLines := cmp.Or(in.MaxLines, defaultReadLines) // in.MaxLines and in.TailLines are checked by archiveRead
	tail := in.TailLines
	first := max(in.LineStart, 1)
	number := func(n int, s string) string {
		if in.LineNumbers {
			return fmt.Sprintf("%6d\t%s", n, s)
		}
		return s
	}

	var sb strings.Builder
	size := 0 // bytes of the result so far
	stopped := false
	lastLine := 0 // number of the last line returned
	// emit adds a line to the result and reports whether to go on. A line that does not fit ends
	// the result, unless it is the first one, which is cut so that the call makes progress.
	emit := func(n int, line []byte) bool {
		if out.LinesReturned >= maxLines {
			out.NextLineStart, stopped = n, true
			return false
		}
		text := clipBytes(line, limit)
		cost := len(number(n, text)) + 1
		if re != nil {
			cost = len(text) + 24
		}
		if size+cost > limit && out.LinesReturned > 0 {
			out.Truncated, out.NextLineStart, stopped = true, n, true
			return false
		}
		if size+cost > limit { // one line over the limit
			text = clipBytes(line, max(limit-24, 1))
			out.Truncated = true
		}
		size += cost
		if out.LinesReturned == 0 {
			out.LineStart = n
		}
		out.LinesReturned++
		lastLine = n
		if re != nil {
			out.Matches = append(out.Matches, ArchiveMatch{Line: n, Text: text})
		} else {
			sb.WriteString(number(n, text))
			sb.WriteByte('\n')
		}
		if out.Truncated { // the cut line was taken; go on from the next one
			out.NextLineStart, stopped = n+1, true
			return false
		}
		return true
	}

	var ring []tailLine
	next := 0
	scanned := 0 // number of the last line read
	cs, binary, err := scanLines(ctx, src, ch, func(n int, line []byte) bool {
		scanned = n
		if tail > 0 {
			tl := tailLine{n: n, text: clipBytes(line, limit), matched: re == nil || re.Match(line)}
			if len(ring) < tail {
				ring = append(ring, tl)
			} else {
				ring[next] = tl
				next = (next + 1) % tail
			}
			return true
		}
		if n < first || (re != nil && !re.Match(line)) {
			return true
		}
		return emit(n, line)
	})
	out.Charset = cs
	out.DecompressedBytes = src.n
	switch {
	case ctx.Err() != nil:
		return nil, out, ctx.Err()
	case binary:
		return nil, out, failure.Errorf(failure.Invalid, "the content is binary (NUL bytes), not text")
	case errors.Is(err, errCapped):
		if tail > 0 {
			return nil, out, failure.Errorf(failure.Invalid, "the entry is larger than max_decompressed_bytes (%d); tail_lines needs the whole entry, so raise it (at most %d)", src.n, maxArchiveReadBytes)
		}
		out.Truncated = true
		out.Warning = fmt.Sprintf("decompression stopped at max_decompressed_bytes (%d bytes); the rest of the entry was not read. Raise it (at most %d) to read further", src.n, maxArchiveReadBytes)
		switch {
		case errors.Is(err, errCappedInLine) && scanned >= first:
			// Only the start of the last line was read: go on from that line, so that a call with a
			// larger max_decompressed_bytes returns all of it.
			out.NextLineStart = scanned
		case lastLine > 0:
			out.NextLineStart = lastLine + 1
		}
	case err != nil:
		return nil, out, fmt.Errorf("reading the entry: %w", err)
	}
	for k := range ring {
		tl := ring[(next+k)%len(ring)]
		if !tl.matched {
			continue
		}
		if !emit(tl.n, []byte(tl.text)) {
			break
		}
	}
	out.EOF = !stopped && !out.Truncated
	out.Content = strings.ToValidUTF8(sb.String(), "�")
	if out.LinesReturned == 0 {
		out.LineStart = first
	}
	return nil, out, nil
}
