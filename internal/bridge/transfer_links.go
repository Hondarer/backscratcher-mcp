package bridge

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/wire"
)

// linkSkipReason returns why a link is not transferred, or "". Only relative link text that stays
// inside the source root is transferred. The judgement is lexical: the text is joined to the
// link's directory and cleaned, without resolving anything, because the target may not exist yet
// and lies on the other host. Check both Unix and Windows targets regardless of which OS runs the
// bridge. Clean only for the containment test: the exact link text is compared and copied.
func linkSkipReason(l wire.ManifestLink) string {
	target := strings.ReplaceAll(l.Target, `\`, "/")
	if strings.HasPrefix(target, "/") || (len(target) >= 2 && target[1] == ':') {
		return "link target is absolute"
	}
	resolved := path.Join(path.Dir(l.Path), target)
	if resolved == ".." || strings.HasPrefix(resolved, "../") {
		return "link target is outside the source root"
	}
	return ""
}

// linkDestination describes the entry itself, even for a dangling link or a link to a directory.
type linkDestination struct {
	exists bool
	dir    bool
	target string
}

func (d linkDestination) result(in TransferInput, l wire.ManifestLink) FileResult {
	r := FileResult{Path: l.Path, LinkTarget: l.Target}
	if d.dir {
		r.Result, r.Error = "error", "destination is a directory"
	} else {
		r.Result, r.Error = transferResult(in, d.exists, d.target == l.Target, "source link")
	}
	return r
}

func (t *transfer) pushLink(ctx context.Context, in TransferInput, dest string, l wire.ManifestLink, existing linkDestination) FileResult {
	if reason := linkSkipReason(l); reason != "" {
		return FileResult{Path: l.Path, LinkTarget: l.Target, Result: "skipped", Error: reason}
	}
	r := existing.result(in, l)
	if r.Result != "" {
		return r
	}
	args := map[string]any{
		"path":      strings.TrimRight(dest, `/\`) + "/" + l.Path,
		"target":    l.Target,
		"overwrite": in.Overwrite,
	}
	if err := callRemote(ctx, t.remote, "fs_symlink", args, nil); err != nil {
		r.Result, r.Error = "error", err.Error()
	} else {
		r.Result = "sent"
	}
	return r
}

// pullLink creates a link reported by the remote manifest. The remote side is not trusted, so the
// link path and the link text are checked here with the same rules as for a push.
func (t *transfer) pullLink(in TransferInput, dest string, l wire.ManifestLink) FileResult {
	failure := func(err error) FileResult {
		return FileResult{Path: l.Path, LinkTarget: l.Target, Result: "error", Error: err.Error()}
	}
	rel := filepath.FromSlash(l.Path)
	if !filepath.IsLocal(rel) {
		return failure(fmt.Errorf("remote path %q is not a path inside the destination", l.Path))
	}
	if reason := linkSkipReason(l); reason != "" {
		return FileResult{Path: l.Path, LinkTarget: l.Target, Result: "skipped", Error: reason}
	}
	name := filepath.Join(dest, rel)
	if err := t.local.CheckWriteEntry(name); err != nil {
		return failure(err)
	}
	// Reject malformed manifest entries before removing anything at the destination.
	if l.Target == "" || strings.ContainsRune(l.Target, 0) {
		return failure(errors.New("invalid symbolic link target"))
	}
	var existing linkDestination
	if fi, err := os.Lstat(name); err == nil {
		existing.exists, existing.dir = true, fi.IsDir()
		if fi.Mode()&fs.ModeSymlink != 0 {
			target, err := os.Readlink(name)
			if err != nil {
				return failure(err)
			}
			existing.target = filepath.ToSlash(target)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return failure(err)
	}
	r := existing.result(in, l)
	if r.Result != "" {
		return r
	}
	if existing.exists {
		if err := os.Remove(name); err != nil {
			return failure(err)
		}
	}
	if err := os.Symlink(filepath.FromSlash(l.Target), name); err != nil {
		return failure(err)
	}
	r.Result = "sent"
	return r
}
