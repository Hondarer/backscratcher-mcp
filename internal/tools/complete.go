package tools

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// maxCompletions is the most candidates a completion/complete answer lists; more set hasMore.
const maxCompletions = 100

// Complete answers completion/complete: the path of the file resource template, and the since
// argument of investigate_service_failure. Every other argument has no candidates.
func (d *Deps) Complete(ctx context.Context, req *mcp.CompleteRequest) (*mcp.CompleteResult, error) {
	res := &mcp.CompleteResult{}
	ref, arg := req.Params.Ref, req.Params.Argument
	if ref == nil {
		return res, nil
	}
	switch {
	case ref.Type == "ref/resource" && ref.URI == fileResourceTemplate && arg.Name == "path" && d.Enabled("fs_read"):
		res.Completion.Values, res.Completion.HasMore = d.completePath(ctx, arg.Value)
	case ref.Type == "ref/prompt" && ref.Name == "investigate_service_failure" && arg.Name == "since" && d.promptEnabled(ref.Name):
		for _, v := range SinceCandidates {
			if strings.HasPrefix(v, arg.Value) {
				res.Completion.Values = append(res.Completion.Values, v)
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return nil, err // a cancelled request gets no partial list
	}
	return res, nil
}

// promptEnabled reports whether the prompt is registered.
func (d *Deps) promptEnabled(name string) bool {
	for _, p := range prompts() {
		if p.prompt.Name == name {
			return !slices.ContainsFunc(p.tools, func(t string) bool { return !d.Enabled(t) })
		}
	}
	return false
}

// isSeparator reports whether c separates path elements on this OS.
func isSeparator(c byte) bool {
	return c == '/' || (runtime.GOOS == "windows" && c == '\\')
}

// completePath lists the entries of the directory part of value whose names start with the rest of
// it. A directory has a trailing separator. Entries the policy does not let fs_read read are left
// out, and a directory that cannot be read has no candidates. The values are paths, as typed
// (not escaped for a URI).
func (d *Deps) completePath(ctx context.Context, value string) (values []string, more bool) {
	i := strings.LastIndexFunc(value, func(r rune) bool { return r < 0x80 && isSeparator(byte(r)) })
	if i < 0 {
		return nil, false
	}
	dir, prefix := value[:i+1], value[i+1:]
	if !filepath.IsAbs(dir) || d.Policy.CheckRead(dir) != nil {
		return nil, false
	}
	entries, err := readDirContext(ctx, dir) // sorted by name
	if err != nil {
		return nil, false
	}
	sep := string(dir[i])
	for _, e := range entries {
		if ctx.Err() != nil {
			return nil, false
		}
		name := e.Name()
		if !hasPathPrefix(name, prefix) {
			continue
		}
		full := dir + name
		if d.Policy.CheckRead(full) != nil {
			continue
		}
		if len(values) == maxCompletions {
			return values, true
		}
		if isDirEntry(e, full) {
			full += sep
		}
		values = append(values, full)
	}
	return values, false
}

// isDirEntry reports whether the entry is a directory, or a link to one.
func isDirEntry(e os.DirEntry, full string) bool {
	if e.IsDir() {
		return true
	}
	if e.Type()&os.ModeSymlink != 0 {
		info, err := os.Stat(full)
		return err == nil && info.IsDir()
	}
	return false
}

// hasPathPrefix reports whether name starts with prefix; Windows file names ignore case.
func hasPathPrefix(name, prefix string) bool {
	if runtime.GOOS == "windows" {
		return len(name) >= len(prefix) && strings.EqualFold(name[:len(prefix)], prefix)
	}
	return strings.HasPrefix(name, prefix)
}
