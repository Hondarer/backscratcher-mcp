package tools

import (
	"cmp"
	"context"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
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
		Description: "Get type, size, mode, mod_time, available_bytes and symlink target of a path without following a final symlink (follow describes the link's target). " +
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
			"A read of the whole file from the start (eof, not truncated, not tail_lines; a negative offset counts only when it resolves to byte 0) also returns sha256 of the raw bytes; pass it as expect_sha256 to fs_write or fs_edit.",
		Annotations: readOnly(),
	}, d.fsRead)
	add(r, groupFiles, &mcp.Tool{
		Name:  "fs_edit",
		Title: "Edit file",
		Description: "Replace exact text in an existing file (prefer over fs_write for partial edits). old_string must match once unless replace_all is set; edits applies multiple replacements sequentially as an all-or-nothing batch (if any fails, the file is unchanged). " +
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
	MaxEntries int    `json:"max_entries,omitempty" jsonschema:"maximum entries to return (default 1000, max 10000; larger values are an error)"`
	Offset     int    `json:"offset,omitempty" jsonschema:"entries to skip; pass next_offset to continue a truncated listing"`
}

// FsListOutput is the output of fs_list.
type FsListOutput struct {
	Path       string  `json:"path"`
	Entries    []Entry `json:"entries"`
	Truncated  bool    `json:"truncated,omitempty" jsonschema:"stopped at max_entries or the output limit; continue with offset=next_offset"`
	NextOffset int     `json:"next_offset,omitempty" jsonschema:"offset of the first entry not returned (only when truncated)"`
}

// listBatch is how many directory entries readDirContext reads between checks of ctx.
const listBatch = 256

// readDirContext is os.ReadDir (the entries sorted by file name) that reads the directory in
// batches and stops with ctx's error between them. A single call that is already reading a batch
// is not interrupted.
func readDirContext(ctx context.Context, path string) ([]os.DirEntry, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var ents []os.DirEntry
	for {
		if err := ctx.Err(); err != nil {
			return nil, err
		}
		batch, err := f.ReadDir(listBatch)
		ents = append(ents, batch...)
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	slices.SortFunc(ents, func(a, b os.DirEntry) int { return strings.Compare(a.Name(), b.Name()) })
	return ents, nil
}

func (d *Deps) fsList(ctx context.Context, _ *mcp.CallToolRequest, in FsListInput) (*mcp.CallToolResult, FsListOutput, error) {
	maxEntries, err := boundedArg("max_entries", in.MaxEntries, 1000, maxListEntries, "")
	if err != nil {
		return nil, FsListOutput{}, err
	}
	if err := nonNegativeArg("offset", in.Offset); err != nil {
		return nil, FsListOutput{}, err
	}
	path := cmp.Or(in.Path, ".")
	ents, err := readDirContext(ctx, path)
	if err != nil {
		return nil, FsListOutput{}, err
	}
	pg := newPager(in.Offset, maxEntries, d.Cfg.MaxOutputBytes)
	out := FsListOutput{Path: absPath(path), Entries: []Entry{}}
	for _, e := range ents {
		if err := ctx.Err(); err != nil {
			return nil, FsListOutput{}, err
		}
		if pg.skipping() { // before offset: no need to stat the entry
			pg.pass()
			continue
		}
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

func (d *Deps) fsStat(ctx context.Context, _ *mcp.CallToolRequest, in FsStatInput) (*mcp.CallToolResult, FsStatOutput, error) {
	if err := ctx.Err(); err != nil {
		return nil, FsStatOutput{}, err
	}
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
