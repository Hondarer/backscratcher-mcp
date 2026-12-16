package tools

import (
	"bufio"
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/limit"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// registerFiles defines the file tools.
func registerFiles(r *Registry, d *Deps) {
	// File operations
	add(r, groupFiles, &mcp.Tool{
		Name:        "fs_list",
		Title:       "List directory",
		Description: "List entries in a single directory (name, type, size, mode, mod_time). Non-recursive; use search_find to search directory trees.",
		Annotations: readOnly(),
	}, d.fsList)
	add(r, groupFiles, &mcp.Tool{
		Name:  "fs_stat",
		Title: "File attributes",
		Description: "Get type, size, mode, mod_time and symlink target of a path without following a final symlink (follow describes the link's target). " +
			"missing_ok reports a missing path as exists false instead of an error.",
		Annotations: readOnly(),
	}, d.fsStat)
	add(r, groupFiles, &mcp.Tool{
		Name:  "fs_read",
		Title: "Read file",
		Description: "Read a file on the remote host. Line mode: line_start (1-based), max_lines and optional line_numbers (continue with next_line). " +
			"Tail mode: tail_lines returns the last N lines (scanned backward from the end; with line_numbers the lines are numbered as in the file). " +
			"Byte mode: offset and max_bytes (continue with next_offset). A negative offset reads the last -offset bytes (the same meaning as job_read); if its absolute value exceeds the file size, reading starts at byte 0. Text mode skips an incomplete character at the start of the range. " +
			"Binary mode: content_encoding base64 with offset and max_bytes (base64 does not skip a partial character). " +
			"Text mode decodes to UTF-8 (charset auto by default) and reports charset, bom and newline. " +
			"A read of the whole file from the start (eof, not truncated; a negative offset counts only when it resolves to byte 0) also returns sha256 of the raw bytes; pass it as expect_sha256 to fs_write or fs_edit.",
		Annotations: readOnly(),
	}, d.fsRead)
	add(r, groupFiles, &mcp.Tool{
		Name:  "fs_edit",
		Title: "Edit file",
		Description: "Replace exact text in an existing file (prefer over fs_write for partial edits). old_string must match once unless replace_all is set; edits applies multiple replacements atomically. " +
			"Preserves file encoding, BOM and line endings (LF in inputs matches CRLF files) and returns a numbered snippet and a unified diff (also with dry_run). " +
			"Copy old_string from fs_read without line number prefixes. expect_sha256, including with dry_run, refuses the edit when the file's SHA-256 differs or the file is missing.",
		Annotations: destructive(),
	}, d.fsEdit)
	add(r, groupFiles, &mcp.Tool{
		Name:  "fs_write",
		Title: "Write file",
		Description: "Create, overwrite, or update a file with text or base64 content. mode: overwrite (default), append, create. " +
			"offset writes at a byte position without truncating; make_dirs creates parent directories; perm sets octal permissions; atomic renames a temp file over the target. " +
			"charset, newline and bom control text encoding (default UTF-8). expect_sha256 refuses the write when the file's SHA-256 differs or the file is missing. " +
			"mod_time sets the modification and access time after writing. " +
			"Use fs_edit for partial edits to existing files.",
		Annotations: destructive(),
	}, d.fsWrite)
	add(r, groupFiles, &mcp.Tool{
		Name:        "fs_mkdir",
		Title:       "Create directory",
		Description: "Create a directory and any missing parent directories (no-op if the directory already exists).",
		Annotations: additive(true),
	}, d.fsMkdir)
	add(r, groupFiles, &mcp.Tool{
		Name:  "fs_move",
		Title: "Move or rename",
		Description: "Move or rename a file or directory to destination (full target path). Fails if destination exists unless overwrite is set (files only). " +
			"Falls back to copy-and-delete across file systems.",
		Annotations: destructive(),
	}, d.fsMove)
	add(r, groupFiles, &mcp.Tool{
		Name:  "fs_copy",
		Title: "Copy",
		Description: "Copy a file or directory tree (with recursive) to destination (full target path), preserving permissions, mtimes and symlinks. " +
			"Fails if destination exists unless overwrite is set (replaces files, merges directories). " +
			"With a progress token, it reports the bytes copied of the total and the file being copied.",
		Annotations: destructive(),
	}, d.fsCopy)
	add(r, groupFiles, &mcp.Tool{
		Name:  "fs_symlink",
		Title: "Create symbolic link",
		Description: "Create a symbolic link at path in an existing directory. Write restrictions apply to path only. " +
			"Use overwrite to replace a file or link. Windows requires administrator privileges or Developer Mode.",
		Annotations: destructive(),
	}, d.fsSymlink)
	add(r, groupFiles, &mcp.Tool{
		Name:        "fs_remove",
		Title:       "Delete",
		Description: "Delete a file, symlink, empty directory, or directory tree (with recursive). Refuses filesystem roots and home directory; missing_ok ignores nonexistent paths.",
		Annotations: destructive(),
	}, d.fsRemove)
	add(r, groupFiles, &mcp.Tool{
		Name:  "fs_manifest",
		Title: "File hashes",
		Description: "List regular files under a path with relative path, size, octal mode, SHA-256 hash and modification time (for incremental sync or verification), " +
			"plus directories (dirs), symbolic links (links, without following them) and other entries such as FIFOs, sockets, devices and Windows junctions (others) below the root. " +
			"max_files and offset count all four in walk order. With include, only files are listed and counted. " +
			"Skips directories named .git, .hg or .svn (exclude_dirs adds names; pass [] to skip none).",
		Annotations: readOnly(),
	}, d.fsManifest)
	registerFsDu(r, d)
	registerDataQuery(r, d)
	registerSQLiteQuery(r, d)

	// Mode changes use POSIX permissions. Windows has no equivalent, so the tool is unpublished there.
	// Catalog (allOS) still lists the name, matching exec_sudo.
	if r.allOS || runtime.GOOS != "windows" {
		add(r, groupFiles, &mcp.Tool{
			Name:  "fs_chmod",
			Title: "Change permissions",
			Description: "Change the mode of an existing file or directory to perm (octal, same form as fs_write, for example 0755). " +
				"Use it to make a script executable without rewriting it. A symbolic link changes the target. " +
				"Not registered on Windows. It does not change the owner or group, does not apply recursively, and does not accept a symbolic mode such as u+x.",
			Annotations: destructive(),
		}, d.fsChmod)
	}
}

// Entry is one directory entry.
type Entry struct {
	Name    string `json:"name"`
	Type    string `json:"type" jsonschema:"file, dir, symlink or other"`
	Size    int64  `json:"size"`
	Mode    string `json:"mode"`
	ModTime string `json:"mod_time"`
}

func newEntry(name string, info fs.FileInfo) Entry {
	return Entry{
		Name:    name,
		Type:    fileType(info.Mode()),
		Size:    info.Size(),
		Mode:    info.Mode().String(),
		ModTime: info.ModTime().Format(time.RFC3339),
	}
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

// FsListInput is the input of fs_list.
type FsListInput struct {
	Path       string `json:"path,omitempty" jsonschema:"directory path (default: current directory)"`
	MaxEntries int    `json:"max_entries,omitempty" jsonschema:"maximum entries to return (default 1000, at most 10000)"`
	Offset     int    `json:"offset,omitempty" jsonschema:"entries to skip; pass next_offset to continue a truncated listing"`
}

// FsListOutput is the output of fs_list.
type FsListOutput struct {
	Path       string  `json:"path"`
	Entries    []Entry `json:"entries"`
	Truncated  bool    `json:"truncated,omitempty" jsonschema:"stopped at max_entries or the output limit; continue with offset=next_offset"`
	NextOffset int     `json:"next_offset,omitempty" jsonschema:"offset of the first entry not returned (only when truncated)"`
}

func (d *Deps) fsList(_ context.Context, _ *mcp.CallToolRequest, in FsListInput) (*mcp.CallToolResult, FsListOutput, error) {
	path := cmp.Or(in.Path, ".")
	ents, err := os.ReadDir(path)
	if err != nil {
		return nil, FsListOutput{}, err
	}
	pg := newPager(in.Offset, countArg(in.MaxEntries, 1000, maxListEntries), d.Cfg.MaxOutputBytes)
	out := FsListOutput{Path: absPath(path), Entries: []Entry{}}
	for _, e := range ents {
		info, err := e.Info()
		if err != nil {
			continue // Ignore entries removed after listing.
		}
		entry := newEntry(e.Name(), info)
		include, stop := pg.take(entry)
		if stop {
			break
		}
		if include {
			out.Entries = append(out.Entries, entry)
		}
	}
	out.Truncated, out.NextOffset = pg.truncated, pg.next()
	return nil, out, nil
}

// FsStatInput is the input of fs_stat.
type FsStatInput struct {
	Path      string `json:"path"`
	Follow    bool   `json:"follow,omitempty" jsonschema:"describe what a symbolic link (or Windows junction) points to instead of the link itself, like stat -L; link_target is returned either way"`
	MissingOK bool   `json:"missing_ok,omitempty" jsonschema:"succeed with exists false when the path does not exist (with follow, also when a link points to nothing), as missing_ok of fs_remove; without it a missing path is an error"`
}

// FsStatOutput is the output of fs_stat.
type FsStatOutput struct {
	Path           string  `json:"path"`
	Exists         bool    `json:"exists" jsonschema:"false only with missing_ok, when the path (or, with follow, what a link points to) does not exist; entry is then absent"`
	Entry          *Entry  `json:"entry,omitempty"`
	LinkTarget     string  `json:"link_target,omitempty"`
	AvailableBytes *uint64 `json:"available_bytes,omitempty" jsonschema:"free space available to this user on the file system containing the path (check before placing large files)"`
}

func (d *Deps) fsStat(_ context.Context, _ *mcp.CallToolRequest, in FsStatInput) (*mcp.CallToolResult, FsStatOutput, error) {
	missing := func(err error) (*mcp.CallToolResult, FsStatOutput, error) {
		if in.MissingOK && errors.Is(err, fs.ErrNotExist) {
			return nil, FsStatOutput{Path: absPath(in.Path)}, nil
		}
		return nil, FsStatOutput{}, err
	}
	info, err := os.Lstat(in.Path)
	if err != nil {
		return missing(err)
	}
	var target string
	if info.Mode()&fs.ModeSymlink != 0 {
		target, _ = os.Readlink(in.Path)
	}
	if in.Follow {
		if info, err = os.Stat(in.Path); err != nil {
			res, out, err := missing(err)
			out.LinkTarget = target
			return res, out, err
		}
	}
	entry := newEntry(info.Name(), info)
	out := FsStatOutput{Path: absPath(in.Path), Exists: true, Entry: &entry, LinkTarget: target}
	if n, ok := availableBytes(in.Path); ok {
		out.AvailableBytes = &n
	}
	return nil, out, nil
}

// FsReadInput is the input of fs_read.
type FsReadInput struct {
	Path            string `json:"path"`
	ContentEncoding string `json:"content_encoding,omitempty" jsonschema:"how content is returned: text (default, decoded by charset) or base64 (the bytes as they are)"`
	Charset         string `json:"charset,omitempty" jsonschema:"text mode: auto (default: BOM, then UTF-8 if valid, else host file code page), utf-8, system, or a charset name (shift_jis, euc-jp, utf-16le, ...)"`
	LineStart       int    `json:"line_start,omitempty" jsonschema:"text mode: 1-based first line to read (ignores a non-negative offset and max_bytes; a negative offset is an error)"`
	MaxLines        int    `json:"max_lines,omitempty" jsonschema:"line mode: max lines to read (default 2000)"`
	LineNumbers     bool   `json:"line_numbers,omitempty" jsonschema:"line mode: prefix lines with 'N\\t' (requires line_start or tail_lines; strip prefixes before passing to fs_edit)"`
	TailLines       int    `json:"tail_lines,omitempty" jsonschema:"text mode: return the last N lines of the file (positive; cannot be combined with line_start or offset). The file is scanned backward from its end, so a large log is cheap; with line_numbers the lines before the tail are counted once. When the lines do not fit the output limit the oldest are dropped and truncated is set"`
	Offset          int64  `json:"offset,omitempty" jsonschema:"byte offset to start reading (0 for the start, next_offset from a prior call, or negative for the last -offset bytes)"`
	MaxBytes        int    `json:"max_bytes,omitempty" jsonschema:"byte mode: max bytes to read (capped by server output limit)"`
}

// FsReadOutput is the output of fs_read.
type FsReadOutput struct {
	Path            string `json:"path"`
	Size            int64  `json:"size" jsonschema:"file size the file system reports (0 for files that report none, such as those in /proc, which are still read to their end)"`
	ContentEncoding string `json:"content_encoding" jsonschema:"text or base64"`
	Charset         string `json:"charset,omitempty" jsonschema:"text mode: detected or selected charset (pass to fs_write to preserve it)"`
	BOM             bool   `json:"bom,omitempty" jsonschema:"text mode: file has a byte order mark (stripped from content)"`
	Newline         string `json:"newline,omitempty" jsonschema:"text mode: line endings in content (lf, crlf, cr or mixed)"`
	Content         string `json:"content"`
	EOF             bool   `json:"eof"`
	NextOffset      int64  `json:"next_offset,omitempty" jsonschema:"byte mode: next byte offset from the start of the file (0 or greater)"`
	NextLine        int    `json:"next_line,omitempty" jsonschema:"line mode: next 1-based line number"`
	Truncated       bool   `json:"truncated,omitempty" jsonschema:"stopped at output limit before completing the requested range"`
	SHA256          string `json:"sha256,omitempty" jsonschema:"SHA-256 of the raw file bytes before charset conversion and BOM removal, lowercase hex; set only when this call read the whole file from the start (eof, not truncated). A negative offset counts as the start only when it resolves to byte 0"`

	// bom holds the byte order mark at the start of the file (text mode), which is not part of the
	// bytes the readers below consume but is part of its SHA-256.
	bom []byte
	// sum is the SHA-256 of the file when the reader that served this call saw all of it, from byte 0,
	// in that one pass (see wholeFileRead for when it is reported).
	sum string
}

func (d *Deps) fsRead(_ context.Context, _ *mcp.CallToolRequest, in FsReadInput) (*mcp.CallToolResult, FsReadOutput, error) {
	// Only regular files are read: opening a FIFO waits for a writer, and a device such as /dev/zero
	// never ends. Check before opening, which itself could block.
	if info, err := os.Stat(in.Path); err != nil {
		return nil, FsReadOutput{}, err
	} else if err := regularFile(in.Path, info.Mode()); err != nil {
		return nil, FsReadOutput{}, err
	}
	f, err := os.Open(in.Path)
	if err != nil {
		return nil, FsReadOutput{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return nil, FsReadOutput{}, err
	}
	if err := regularFile(in.Path, info.Mode()); err != nil {
		return nil, FsReadOutput{}, err
	}
	enc, err := dataEncodingArg("content", in.ContentEncoding, "text", "charset", "text", "base64")
	if err != nil {
		return nil, FsReadOutput{}, err
	}
	if err := checkTailLines(in, enc); err != nil {
		return nil, FsReadOutput{}, err
	}
	// Resolve a negative offset before reading so ReadAt, next_offset, and sha256
	// all see a position from the start of the file.
	if err := resolveReadOffset(f, info.Size(), &in); err != nil {
		return nil, FsReadOutput{}, err
	}
	out := FsReadOutput{Path: absPath(in.Path), Size: info.Size(), ContentEncoding: enc}

	switch out.ContentEncoding {
	case "text":
		err = d.readText(f, in, &out)
	case "base64":
		if in.Charset != "" {
			return nil, FsReadOutput{}, errors.New("charset applies to content_encoding text only")
		}
		// The budget and the redaction screening apply however the call arrived (directly, through
		// a bridge or through a session): file transfers use their own channel stream instead.
		err = d.readBase64(f, in, d.base64Budget(), &out, true)
	}
	if err != nil {
		return nil, FsReadOutput{}, err
	}
	// The hash comes from the bytes this call returned, not from a second read of the file, which
	// could see different bytes if the file changed in between.
	if wholeFileRead(in, out) {
		out.SHA256 = out.sum
	}
	return nil, out, nil
}

// resolveReadOffset turns a negative offset into a position from the start of the file,
// the same meaning as job_read. An absolute value past the end starts at byte 0.
// in.Offset is updated so a later whole-file check can see that position.
func resolveReadOffset(f *os.File, size int64, in *FsReadInput) error {
	if in.Offset >= 0 {
		return nil
	}
	if in.LineStart > 0 {
		return errors.New("offset: a negative offset cannot be combined with line_start")
	}
	if size == 0 {
		// An empty file reports size 0 and has nothing to read. A file such as
		// /proc/self/status also reports 0 but returns bytes, so the tail position
		// cannot be computed.
		var b [1]byte
		n, err := f.ReadAt(b[:], 0)
		if n > 0 {
			return errors.New("offset: a negative offset needs a file that reports its size")
		}
		if err != nil && !errors.Is(err, io.EOF) {
			return err
		}
		in.Offset = 0
		return nil
	}
	start := size + in.Offset
	if start < 0 {
		start = 0
	}
	in.Offset = start
	return nil
}

// wholeFileRead reports whether this call read the file from its first byte through eof
// without stopping at the output limit. A line range counts only when it starts at line 1.
// A negative offset has already been resolved, so it counts only when that position is 0.
func wholeFileRead(in FsReadInput, out FsReadOutput) bool {
	if !out.EOF || out.Truncated {
		return false
	}
	if in.LineStart > 0 {
		return in.LineStart == 1
	}
	return in.Offset == 0
}

// regularFile refuses what fs_read does not read: anything but a regular file.
func regularFile(path string, mode fs.FileMode) error {
	if mode.IsRegular() {
		return nil
	}
	kind := "not a regular file"
	switch {
	case mode.IsDir():
		return fmt.Errorf("%s is a directory", path)
	case mode&fs.ModeNamedPipe != 0:
		kind = "named pipe"
	case mode&fs.ModeSocket != 0:
		kind = "socket"
	case mode&fs.ModeCharDevice != 0:
		kind = "character device"
	case mode&fs.ModeDevice != 0:
		kind = "device"
	}
	return fmt.Errorf("%s is not a regular file (%s); fs_read reads regular files only", path, kind)
}

// readText reads a file, converting it to UTF-8.
func (d *Deps) readText(f *os.File, in FsReadInput, out *FsReadOutput) error {
	ch, err := readCharset(in.Charset)
	if err != nil {
		return err
	}
	// Check the start of the file for a BOM, or for UTF-16 without one, regardless of the range read.
	head := make([]byte, 4096)
	k, _ := f.ReadAt(head, 0)
	ch, skip, _ := ch.Detect(head[:k])
	out.BOM = skip > 0
	out.bom = head[:skip]
	if in.LineNumbers && in.LineStart <= 0 && in.TailLines <= 0 {
		return errors.New("line_numbers requires line_start or tail_lines (use line_start: 1 to read from the beginning)")
	}
	if in.TailLines > 0 {
		err = d.readTail(f, int64(skip), ch, in, out)
	} else if in.LineStart > 0 {
		err = d.readLines(f, int64(skip), ch, in, out)
	} else {
		err = d.readTextBytes(f, int64(skip), ch, in, out)
	}
	if err == nil {
		out.Newline = textenc.Newline(out.Content)
	}
	return err
}

func (d *Deps) readLines(f *os.File, skip int64, ch textenc.Choice, in FsReadInput, out *FsReadOutput) error {
	// Read up to the end of the file, not to the size Stat reported: files in /proc report 0.
	var src io.Reader = io.NewSectionReader(f, skip, math.MaxInt64-skip)
	// A range from line 1 may turn out to be the whole file: hash the bytes as they are read.
	var h hash.Hash
	if in.LineStart == 1 {
		h = sha256.New()
		h.Write(out.bom)
		src = io.TeeReader(src, h)
	}
	lines := ch.NewLines(src, 4096)

	count := orDefaultInt(in.MaxLines, 2000)
	var sb strings.Builder
	line := 1
	for ; line < in.LineStart+count; line++ {
		// Keep at most one byte more than the output limit of a line, so a line without newlines
		// (a disk image, a one-line JSON) does not fill the memory; lines before the range keep nothing.
		keep := 0
		if line >= in.LineStart {
			keep = d.Cfg.MaxOutputBytes + 1
		}
		b, err := readLine(lines.Reader, keep)
		if len(b) == 0 && errors.Is(err, io.EOF) {
			out.EOF = true // Text after the last newline does not count as a line.
			break
		}
		if line >= in.LineStart {
			if len(b) == keep && b[len(b)-1] != '\n' {
				b = trimPartialRune(b) // A cut line must not end inside a character, or it fails the UTF-8 check.
			}
			text, _ := lines.Decode(b)
			s := string(text)
			if in.LineNumbers {
				s = fmt.Sprintf("%6d\t%s", line, s)
			}
			if sb.Len()+len(s) > d.Cfg.MaxOutputBytes {
				out.Truncated = true
				if sb.Len() == 0 {
					// When a single line exceeds the limit, return it truncated and move on to the next line.
					s, _ = limit.Text(s, d.Cfg.MaxOutputBytes)
					sb.WriteString(s)
					line++
				}
				break
			}
			sb.WriteString(s)
		}
		if errors.Is(err, io.EOF) {
			out.EOF = true
			break
		}
		if err != nil {
			return err
		}
	}
	out.Content = strings.ToValidUTF8(sb.String(), "�")
	if !out.EOF {
		out.NextLine = line
	} else if h != nil && !out.Truncated {
		out.sum = hex.EncodeToString(h.Sum(nil)) // the end was reached, so every byte went through h
	}
	out.Charset = lines.Charset()
	return nil
}

// checkTailLines validates tail_lines against the other arguments of fs_read.
func checkTailLines(in FsReadInput, enc string) error {
	switch {
	case in.TailLines == 0:
		return nil
	case in.TailLines < 0:
		return fmt.Errorf("tail_lines must be positive: %d", in.TailLines)
	case enc != "text":
		return errors.New("tail_lines applies to content_encoding text only")
	case in.LineStart != 0:
		return errors.New("tail_lines cannot be combined with line_start")
	case in.Offset != 0:
		return errors.New("tail_lines cannot be combined with offset")
	}
	return nil
}

// tailScanCap bounds how far back readTail looks for line starts, so that a file whose last lines
// are enormous (or have no newline at all) does not have to be read whole.
const tailScanCap = 32 << 20

// tailStart finds the offset where the last n lines of the file begin, scanning backward from size in
// chunks. A final newline ends the last line and is not counted as the start of another. It returns
// skip when the file has fewer than n lines. When the scan reaches tailScanCap bytes first it returns
// the offset reached and capped is true: the first line may then start in the middle.
func tailStart(f *os.File, skip, size int64, n int) (start int64, capped bool, err error) {
	const chunk = 64 << 10
	buf := make([]byte, chunk)
	need := n
	pos := size
	for pos > skip {
		from := max(skip, pos-chunk)
		b := buf[:pos-from]
		if k, err := f.ReadAt(b, from); err != nil && !(errors.Is(err, io.EOF) && k == len(b)) {
			return 0, false, err
		}
		for i := len(b) - 1; i >= 0; i-- {
			if b[i] != '\n' || from+int64(i) == size-1 {
				continue
			}
			if need--; need == 0 {
				return from + int64(i) + 1, false, nil
			}
		}
		pos = from
		if size-pos >= tailScanCap && pos > skip {
			return pos, true, nil
		}
	}
	return skip, false, nil
}

// countNewlines counts the newline bytes in [from, to) of f.
func countNewlines(f *os.File, from, to int64) (int, error) {
	buf := make([]byte, 64<<10)
	n := 0
	for from < to {
		b := buf[:min(int64(len(buf)), to-from)]
		k, err := f.ReadAt(b, from)
		n += bytes.Count(b[:k], []byte{'\n'})
		from += int64(k)
		if err != nil && !(errors.Is(err, io.EOF) && k > 0) {
			if errors.Is(err, io.EOF) {
				break
			}
			return n, err
		}
	}
	return n, nil
}

// readTail returns the last in.TailLines lines of the file. A file that reports its size and whose
// encoding keeps newline bytes distinct (not UTF-16) is scanned backward from its end. Others (a
// /proc file reports size 0, and UTF-16 needs decoding before lines can be split) are read from the
// start keeping the last lines. Lines that do not fit the output limit are dropped from the oldest.
func (d *Deps) readTail(f *os.File, skip int64, ch textenc.Choice, in FsReadInput, out *FsReadOutput) error {
	// Lines before the first one read, so that line numbers are those of the file.
	before := 0
	from := skip
	backward := out.Size > skip && ch.Enc.ASCIICompatible()
	if backward {
		start, capped, err := tailStart(f, skip, out.Size, in.TailLines)
		if err != nil {
			return err
		}
		if capped {
			out.Truncated = true
			// Begin at a line start when the span holds one; else keep the end of a very long line.
			head := make([]byte, min(out.Size-start, 1<<20))
			k, _ := f.ReadAt(head, start)
			if i := bytes.IndexByte(head[:k], '\n'); i >= 0 && start+int64(i) < out.Size-1 {
				start += int64(i) + 1
			} else if extra, err := textenc.PartialPrefix(f, start, ch.Enc); err == nil {
				start += int64(extra)
			}
		}
		from = start
		if in.LineNumbers && from > skip {
			if before, err = countNewlines(f, skip, from); err != nil {
				return err
			}
		}
	}
	lines := ch.NewLines(io.NewSectionReader(f, from, math.MaxInt64-from), 4096)

	type tailLine struct {
		text string
		n    int // 1-based line number
	}
	var ring []tailLine
	head, kept := 0, 0 // ring[head:] are the lines kept, kept their bytes
	budget := d.Cfg.MaxOutputBytes
	number := before
	for {
		b, err := readLine(lines.Reader, budget+1)
		if len(b) == 0 && errors.Is(err, io.EOF) {
			break
		}
		if len(b) == budget+1 && b[len(b)-1] != '\n' {
			b = trimPartialRune(b)
		}
		text, _ := lines.Decode(b)
		number++
		s := strings.ToValidUTF8(string(text), "�")
		ring = append(ring, tailLine{s, number})
		kept += len(s)
		// Keep the last tail_lines lines, and no more bytes than the output can hold twice over.
		for len(ring)-head > in.TailLines || (len(ring)-head > 1 && kept > 2*budget) {
			if len(ring)-head <= in.TailLines {
				out.Truncated = true // dropped for size, not because older than the last tail_lines
			}
			kept -= len(ring[head].text)
			head++
		}
		if head > 1024 && head > len(ring)/2 {
			ring = append(ring[:0], ring[head:]...)
			head = 0
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			return err
		}
	}
	ring = ring[head:]
	// Drop the oldest lines until the numbered text fits the output limit.
	render := func(l tailLine) string {
		if in.LineNumbers {
			return fmt.Sprintf("%6d\t%s", l.n, l.text)
		}
		return l.text
	}
	size := 0
	first := len(ring)
	for i := len(ring) - 1; i >= 0; i-- {
		s := len(render(ring[i]))
		if size+s > budget && first < len(ring) {
			out.Truncated = true
			break
		}
		size += s
		first = i
	}
	var sb strings.Builder
	for _, l := range ring[first:] {
		sb.WriteString(render(l))
	}
	out.Content = sb.String()
	if sb.Len() > budget { // a single last line larger than the limit
		out.Content, _ = limit.Text(out.Content, budget)
		out.Truncated = true
	}
	out.EOF = true
	out.Charset = lines.Charset()
	return nil
}

// readLine reads one line including its newline and returns at most keep bytes of it, discarding
// the rest of the line. At the end of the input it returns io.EOF, with the last line if it has no
// newline. A discarded line still returns one byte, so an empty result means only the end.
func readLine(r *bufio.Reader, keep int) ([]byte, error) {
	var line []byte
	read := false
	for {
		chunk, err := r.ReadSlice('\n')
		read = read || len(chunk) > 0
		if room := keep - len(line); room > 0 {
			line = append(line, chunk[:min(room, len(chunk))]...)
		}
		if errors.Is(err, bufio.ErrBufferFull) {
			continue
		}
		if len(line) == 0 && read {
			line = []byte{'\n'}
		}
		return line, err
	}
}

// trimPartialRune drops an incomplete UTF-8 sequence at the end of b.
func trimPartialRune(b []byte) []byte {
	for i := len(b) - 1; i >= 0 && i >= len(b)-utf8.UTFMax; i-- {
		if utf8.RuneStart(b[i]) {
			if !utf8.FullRune(b[i:]) {
				return b[:i]
			}
			break
		}
	}
	return b
}

func (d *Deps) readTextBytes(f *os.File, skip int64, ch textenc.Choice, in FsReadInput, out *FsReadOutput) error {
	start := in.Offset
	if start == 0 {
		start = skip
	}
	n := d.Cfg.MaxOutputBytes
	n, out.Truncated = clampCapped(n, in.MaxBytes)

	// A non-zero start may fall inside a character. Choose the encoding the same way
	// the decode below will (automatic mode keeps valid UTF-8), then skip the incomplete
	// leading character. A start of 0, including a negative offset that resolved to 0,
	// is already on a boundary; only the BOM skip above applies.
	enc := ch.Enc
	locked := false
	if in.Offset > 0 {
		if ch.Auto {
			peek := make([]byte, n)
			pk, _ := f.ReadAt(peek, start)
			if textenc.LooksUTF8(peek[:pk]) {
				enc = textenc.UTF8
			}
		}
		extra, err := textenc.PartialPrefix(f, start, enc)
		if err != nil {
			return err
		}
		start += int64(extra)
		locked = extra > 0
	}

	buf := make([]byte, n)
	k, err := f.ReadAt(buf, start)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	buf = buf[:k]
	// The end is where reading stops short (io.EOF), not the size Stat reported: files in /proc
	// report 0, and a file may have grown since. A read that fills buf exactly is not the end.
	atEOF := errors.Is(err, io.EOF)

	if ch.Auto && !locked && textenc.LooksUTF8(buf) {
		enc = textenc.UTF8
	}
	// Fit the converted size within the limit and leave a character split at the end of the range for the next read.
	s, consumed, full := enc.DecodePrefix(buf, d.Cfg.MaxOutputBytes, atEOF)
	if consumed == 0 && k > 0 {
		s, consumed, full = enc.DecodePrefix(buf, d.Cfg.MaxOutputBytes, true)
	}
	out.Truncated = out.Truncated || full
	out.Content = s
	out.Charset = enc.Name
	out.NextOffset = start + int64(consumed)
	out.EOF = atEOF && consumed == k
	if in.Offset == 0 && out.EOF && !out.Truncated {
		out.sum = hashParts(out.bom, buf)
	}
	return nil
}

// hashParts is the SHA-256 of the concatenation of parts, as lowercase hex.
func hashParts(parts ...[]byte) string {
	h := sha256.New()
	for _, p := range parts {
		h.Write(p)
	}
	return hex.EncodeToString(h.Sum(nil))
}

// readBase64 reads bytes as base64. With redaction enabled, base64 would carry text that matches a
// redaction pattern past the masking of the result, so when screen is set a chunk that matches is refused.
func (d *Deps) readBase64(f *os.File, in FsReadInput, n int, out *FsReadOutput, screen bool) error {
	n, out.Truncated = clampCapped(n, in.MaxBytes)

	buf := make([]byte, n)
	k, err := f.ReadAt(buf, in.Offset)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if screen && d.Policy.Redacting() && d.Policy.RedactString(string(buf[:k])) != string(buf[:k]) {
		return errors.New("policy: the content matches a redaction pattern (--redact), so it cannot be read as base64; read it as text to get it masked")
	}
	out.Content = base64.StdEncoding.EncodeToString(buf[:k])
	out.NextOffset = in.Offset + int64(k)
	out.EOF = errors.Is(err, io.EOF) // As in readTextBytes: the end is where reading stops short.
	if in.Offset == 0 && out.EOF && !out.Truncated {
		out.sum = hashParts(buf[:k])
	}
	return nil
}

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
	Newline         string  `json:"newline,omitempty" jsonschema:"text: line ending conversion: keep (default), lf or crlf"`
	Atomic          bool    `json:"atomic,omitempty" jsonschema:"overwrite mode (without offset): write a temp file and rename over target so readers never see partial content; preserves permissions, owner, and symlink target, but not ACLs, xattrs, or hard links"`
	ModTime         *string `json:"mod_time,omitempty" jsonschema:"set the file's modification time after writing (RFC 3339, e.g. 2026-11-01T09:00:00Z; fractional seconds are kept as far as the file system stores them)"`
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
			return nil, errors.New("charset, newline and bom apply to content_encoding text only")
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
			return nil, fmt.Errorf("bom is not supported for charset %s", ch.Enc.Name)
		case in.Mode == "append" || (in.Offset != nil && *in.Offset > 0):
			return nil, errors.New("bom can be written only at the start of the file")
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
func (in *FsWriteInput) checkBeforeConfirm() error {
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
			return nil, FsWriteOutput{}, fmt.Errorf("invalid mod_time %q (use RFC 3339, for example 2026-11-01T09:00:00Z)", *in.ModTime)
		}
		// Keep the timestamp within the range representable as Unix nanoseconds.
		earliest := time.Date(1677, time.September, 22, 0, 0, 0, 0, time.UTC)
		latest := time.Date(2262, time.April, 11, 0, 0, 0, 0, time.UTC)
		if modTime.Before(earliest) || modTime.After(latest) {
			return nil, FsWriteOutput{}, fmt.Errorf("invalid mod_time %q (out of range: use a time between 1677-09-22 and 2262-04-11)", *in.ModTime)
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
			return nil, FsWriteOutput{}, fmt.Errorf("offset must not be negative: %d", *in.Offset)
		case flag&os.O_APPEND != 0:
			return nil, FsWriteOutput{}, fmt.Errorf("offset cannot be combined with mode append")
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
			return nil, FsWriteOutput{}, errors.New("atomic works only with mode overwrite and without offset")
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
		return errors.New("expect_sha256: must be 64 hexadecimal characters")
	}
	if _, err := hex.DecodeString(s); err != nil {
		return errors.New("expect_sha256: must be 64 hexadecimal characters")
	}
	return nil
}

// errExpectSHA256Missing is the error for expect_sha256 when the path does not exist.
var errExpectSHA256Missing = errors.New("expect_sha256: file does not exist")

// errExpectSHA256Mismatch reports got, the lowercase digest of the current file, against want,
// the expect_sha256 string the caller passed.
func errExpectSHA256Mismatch(got, want string) error {
	return fmt.Errorf("file changed: sha256 is %s, expected %s", got, want)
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
		return 0, fmt.Errorf("invalid perm %q", s)
	}
	return fs.FileMode(p), nil
}

// FsChmodInput is the input of fs_chmod.
type FsChmodInput struct {
	Path string `json:"path" jsonschema:"file or directory whose mode to change"`
	Perm string `json:"perm" jsonschema:"octal mode, same form as fs_write, for example 0755"`
}

// FsChmodOutput is the output of fs_chmod.
type FsChmodOutput struct {
	Path string `json:"path" jsonschema:"absolute path of the argument, not of a symlink target"`
	Mode string `json:"mode" jsonschema:"mode after the change, same format as fs_stat"`
}

func (d *Deps) fsChmod(ctx context.Context, _ *mcp.CallToolRequest, in FsChmodInput) (*mcp.CallToolResult, FsChmodOutput, error) {
	perm, err := parsePerm(in.Perm)
	if err != nil {
		return nil, FsChmodOutput{}, err
	}
	// The recorded identity is the object CheckWrite resolved. A symlink that still names
	// that object matches; Chmod then follows the link, as it did before this check.
	if err := guard(ctx, in.Path); err != nil {
		return nil, FsChmodOutput{}, err
	}
	// Chmod follows a symbolic link, so the target's mode changes and a missing target fails.
	if err := os.Chmod(in.Path, perm); err != nil {
		return nil, FsChmodOutput{}, err
	}
	info, err := os.Stat(in.Path)
	if err != nil {
		return nil, FsChmodOutput{}, err
	}
	return nil, FsChmodOutput{Path: absPath(in.Path), Mode: info.Mode().String()}, nil
}

func absPath(p string) string {
	if a, err := filepath.Abs(p); err == nil {
		return a
	}
	return p
}
