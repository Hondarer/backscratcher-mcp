package tools

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

const (
	// maxDuDepth is the deepest directory level fs_du lists in entries.
	maxDuDepth = 10
	// maxDuTop is the most entries fs_du returns.
	maxDuTop = 1000
	// maxDuErrorPaths is how many unreadable paths fs_du names in warnings.
	maxDuErrorPaths = 5
)

// registerFsDu defines fs_du.
func registerFsDu(r *Registry, d *Deps) {
	add(r, groupFiles, &mcp.Tool{
		Name:  "fs_du",
		Title: "Disk usage",
		Description: "Add up the disk usage of a directory tree like du: bytes, files and dirs of each directory down to depth (default 1) and of the whole tree (total), the largest top entries first. " +
			"By default bytes are the blocks actually used (du); apparent counts file lengths. It stays on one file system unless cross_filesystems is set (du -x), counts hard links once (non-Windows) and does not follow symbolic links below path. " +
			"When timeout_sec runs out the sums so far are returned with incomplete. Directories and files that cannot be read or that the read policy refuses are counted in errors.",
		Annotations: readOnly(),
	}, d.fsDu)
}

// FsDuInput is the input of fs_du.
type FsDuInput struct {
	Path             string `json:"path" jsonschema:"root of the tree to add up (a symbolic link to a directory is followed)"`
	Depth            *int   `json:"depth,omitempty" jsonschema:"directory depth listed in entries, the root being 0 (default 1, max 10; larger or negative values are an error); every depth is added up"`
	Top              int    `json:"top,omitempty" jsonschema:"entries to return, largest first (default 20, max 1000; larger values are an error)"`
	Apparent         bool   `json:"apparent,omitempty" jsonschema:"count file lengths instead of the blocks used (du --apparent-size); always true on Windows"`
	CrossFilesystems bool   `json:"cross_filesystems,omitempty" jsonschema:"enter other file systems (default false, du -x); has no effect on Windows"`
	TimeoutSec       int    `json:"timeout_sec,omitempty" jsonschema:"seconds to add up (default: server command timeout; max: --max-timeout, larger values are an error); on expiry the sums so far are returned with incomplete"`
}

// PathArgs passes the root to the policy check as a read target.
func (in FsDuInput) PathArgs() (read, write []string) { return []string{in.Path}, nil }

// DuTotals is the sum of a tree.
type DuTotals struct {
	Bytes int64 `json:"bytes"`
	Files int64 `json:"files" jsonschema:"files, symbolic links and other non-directory entries"`
	Dirs  int64 `json:"dirs" jsonschema:"directories below, not counting the one itself"`
}

// DuEntry is the sum of one directory.
type DuEntry struct {
	Path string `json:"path"`
	DuTotals
}

// FsDuOutput is the output of fs_du.
type FsDuOutput struct {
	Path       string    `json:"path"`
	Entries    []DuEntry `json:"entries" jsonschema:"directories down to depth (the root included), each with the sum of everything below it, largest bytes first"`
	Total      DuTotals  `json:"total" jsonschema:"the sum of the root"`
	Incomplete bool      `json:"incomplete,omitempty" jsonschema:"the time ran out or the call was cancelled; the values are those reached"`
	Errors     int       `json:"errors,omitempty" jsonschema:"directories and files that could not be read, or were refused by the read policy; the first few are in warnings"`
	Apparent   bool      `json:"apparent" jsonschema:"how bytes were counted: true = file lengths, false = blocks used"`
	Warnings   []string  `json:"warnings,omitempty"`
}

// AuditSummary reports the amount counted.
func (o FsDuOutput) AuditSummary() map[string]any {
	return map[string]any{"bytes": o.Total.Bytes, "files": o.Total.Files, "dirs": o.Total.Dirs}
}

// duStat is what a file's stat holds beyond its length, where the OS reports it.
type duStat struct {
	ok     bool // the fields below are valid
	dev    uint64
	ino    uint64
	nlink  uint64
	blocks int64 // 512-byte blocks
}

type duFileID struct{ dev, ino uint64 }

// duWalk is the state of one fs_du call.
type duWalk struct {
	d        *Deps
	ctx      context.Context
	apparent bool
	cross    bool
	depth    int
	rootDev  uint64
	devKnown bool
	seen     map[duFileID]bool
	entries  []DuEntry
	errCount int
	errPaths []string
	stopped  bool
}

func (w *duWalk) fail(path string, err error) {
	w.errCount++
	if len(w.errPaths) < maxDuErrorPaths {
		w.errPaths = append(w.errPaths, fmt.Sprintf("%s: %v", path, err))
	}
}

// size is the bytes info adds up to.
func (w *duWalk) size(info fs.FileInfo) int64 {
	st := duStatOf(info)
	if w.apparent || !st.ok {
		return info.Size()
	}
	return st.blocks * 512
}

// walk adds up the directory dir at the given level.
// duBeforeDir, when a test sets it, runs before each directory is read.
var duBeforeDir func()

func (w *duWalk) walk(dir string, level int) DuTotals {
	var sum DuTotals
	if duBeforeDir != nil {
		duBeforeDir()
	}
	record := func() {
		if level <= w.depth {
			w.entries = append(w.entries, DuEntry{Path: dir, DuTotals: sum})
		}
	}
	if w.ctx.Err() != nil {
		w.stopped = true
		return sum
	}
	list, err := os.ReadDir(dir)
	if err != nil {
		w.fail(dir, err)
		// An unreadable directory still takes space itself and is a directory of the listing.
	}
	for _, e := range list {
		if w.ctx.Err() != nil {
			w.stopped = true
			break
		}
		path := filepath.Join(dir, e.Name())
		info, err := e.Info()
		if err != nil {
			w.fail(path, err)
			continue
		}
		if info.IsDir() {
			if !w.cross && w.devKnown {
				if st := duStatOf(info); st.ok && st.dev != w.rootDev {
					continue
				}
			}
			if err := w.d.Policy.CheckRead(path); err != nil {
				w.fail(path, err)
				continue
			}
			sub := w.walk(path, level+1)
			sum.Bytes += sub.Bytes
			sum.Files += sub.Files
			sum.Dirs += sub.Dirs + 1
			if w.stopped {
				break
			}
			continue
		}
		if st := duStatOf(info); st.ok && st.nlink > 1 && info.Mode().IsRegular() {
			id := duFileID{st.dev, st.ino}
			if w.seen[id] {
				continue
			}
			w.seen[id] = true
		}
		sum.Bytes += w.size(info)
		sum.Files++
	}
	if info, err := os.Lstat(dir); err == nil {
		sum.Bytes += w.size(info)
	}
	record()
	return sum
}

func (d *Deps) fsDu(ctx context.Context, _ *mcp.CallToolRequest, in FsDuInput) (*mcp.CallToolResult, FsDuOutput, error) {
	start := time.Now() // timeout_sec counts from the request, not from the start of the walk
	out := FsDuOutput{Entries: []DuEntry{}}
	if in.Path == "" {
		return nil, out, failure.Errorf(failure.Invalid, "path is required")
	}
	depth := 1 // a given depth of 0 is the root alone, not an omitted argument
	if in.Depth != nil {
		if err := checkArg("depth", *in.Depth, maxDuDepth, ""); err != nil {
			return nil, out, err
		}
		depth = *in.Depth
	}
	top, err := boundedArg("top", in.Top, 20, maxDuTop, "")
	if err != nil {
		return nil, out, err
	}
	timeout, err := d.Cfg.TimeoutArg("timeout_sec", in.TimeoutSec, time.Second, d.Cfg.DefaultTimeout)
	if err != nil {
		return nil, out, err
	}

	root := in.Path
	out.Path = absPath(root)
	apparent := in.Apparent || runtime.GOOS == "windows"
	out.Apparent = apparent
	li, err := os.Lstat(root)
	if err != nil {
		return nil, out, err
	}
	info := li
	if li.Mode()&fs.ModeSymlink != 0 { // a root link is followed, as fswalk.Walk does
		if info, err = os.Stat(root); err != nil {
			return nil, out, err
		}
	}
	w := &duWalk{d: d, apparent: apparent, cross: in.CrossFilesystems, depth: depth, seen: map[duFileID]bool{}}
	if !info.IsDir() {
		out.Total = DuTotals{Bytes: w.size(info), Files: 1}
		return nil, out, nil
	}
	if st := duStatOf(info); st.ok {
		w.rootDev, w.devKnown = st.dev, true
	}
	// The timeout ends the walk with a partial result (incomplete); a cancelled request does not.
	request := ctx
	ctx, cancel := context.WithDeadline(ctx, start.Add(timeout))
	defer cancel()
	w.ctx = ctx
	// The root is read as given: a link to a directory is listed through its own name.
	rootDir := root
	if li.Mode()&fs.ModeSymlink != 0 {
		rootDir = strings.TrimRight(root, `/\`) + string(filepath.Separator) + "."
	}
	sum := w.walk(rootDir, 0)
	if err := request.Err(); err != nil {
		return nil, FsDuOutput{}, err
	}
	out.Total = sum
	if w.stopped {
		out.Incomplete = true
	}
	for i := range w.entries {
		if w.entries[i].Path == rootDir {
			w.entries[i].Path = out.Path
		} else if rel, err := filepath.Rel(rootDir, w.entries[i].Path); err == nil {
			w.entries[i].Path = filepath.Join(out.Path, rel)
		}
	}
	slices.SortStableFunc(w.entries, func(a, b DuEntry) int {
		if a.Bytes != b.Bytes {
			if a.Bytes > b.Bytes {
				return -1
			}
			return 1
		}
		return strings.Compare(a.Path, b.Path)
	})
	if len(w.entries) > top {
		w.entries = w.entries[:top]
	}
	out.Entries = append(out.Entries, w.entries...)
	out.Errors = w.errCount
	if w.errCount > 0 {
		out.Warnings = append(out.Warnings, w.errPaths...)
		if w.errCount > len(w.errPaths) {
			out.Warnings = append(out.Warnings, fmt.Sprintf("%d more unreadable paths", w.errCount-len(w.errPaths)))
		}
	}
	return nil, out, nil
}
