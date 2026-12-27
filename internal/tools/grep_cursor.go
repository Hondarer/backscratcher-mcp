package tools

import (
	"cmp"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"path/filepath"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// grepCursor is the decoded form of the cursor argument and next_cursor. It names the last result
// returned: its file path and, in content mode, its line, with Dup counting the results already
// returned on that line (more than one only in multiline mode). Sum identifies the search
// conditions, so that a cursor cannot continue a different search.
//
// A search walks the tree in filepath.WalkDir order (names sorted within each directory), so the
// results that follow the cursor are those of the paths after Path in that order. A search with a
// cursor does not open the files before Path; it still lists the directories. Files added or removed
// since the cursor was made change nothing about where it continues: the position is a path in walk
// order, which need not exist any more (the search then starts at the next path). files and count
// modes continue with the first file after Path; content mode continues in Path after Line.
type grepCursor struct {
	Version int    `json:"v"`
	Path    string `json:"p"`
	Line    int    `json:"l,omitempty"`
	Dup     int    `json:"n,omitempty"`
	Sum     string `json:"k"`
}

const grepCursorVersion = 1

// grepSum summarizes the arguments that decide which results a search yields and in what order.
// offset, cursor and max_matches are left out: they only choose which part of the results is returned.
// group_by_file is left out too: it only changes how the results are grouped in the output.
func grepSum(in SearchGrepInput) string {
	gitignore := in.Gitignore == nil || *in.Gitignore
	b, _ := json.Marshal([]any{in.Pattern, in.Path, in.Include, in.Exclude, in.ExcludeDirs == nil, in.ExcludeDirs,
		in.IgnoreCase, in.Literal, cmp.Or(in.OutputMode, "content"), in.Context, in.Before, in.After,
		in.MaxFileBytes, in.Charset, gitignore, in.MaxLineBytes, in.InvertMatch, in.Multiline})
	h := sha256.Sum256(b)
	return hex.EncodeToString(h[:8])
}

// parseGrepCursor decodes the cursor argument (nil when absent) and checks it against the other arguments.
func parseGrepCursor(in SearchGrepInput) (*grepCursor, error) {
	if in.Cursor == "" {
		return nil, nil
	}
	if in.Offset != 0 {
		return nil, failure.Errorf(failure.Invalid, "cursor and offset cannot be used together (pass only one of them)")
	}
	raw, err := base64.RawURLEncoding.DecodeString(in.Cursor)
	var c grepCursor
	if err == nil {
		err = json.Unmarshal(raw, &c)
	}
	if err != nil || c.Version != grepCursorVersion || c.Path == "" || c.Line < 0 || c.Dup < 0 {
		return nil, failure.Errorf(failure.Invalid, "invalid cursor (pass next_cursor of a truncated search_grep result unchanged)")
	}
	if c.Sum != grepSum(in) {
		return nil, failure.Errorf(failure.Invalid, "cursor belongs to a search with different arguments (pattern, path, filters and output options must match the call that returned it)")
	}
	return &c, nil
}

// before reports whether path is passed over because it lies before the cursor in walk order.
// The cursor's own file is read in content mode (after its line) and passed over otherwise.
func (c *grepCursor) before(path, mode string) bool {
	if mode == "content" {
		return walkLess(path, c.Path)
	}
	return !walkLess(c.Path, path)
}

// skips reports whether a match at line in the cursor's file was returned already. seen counts the
// matches skipped on the cursor's line.
func (c *grepCursor) skips(line int, seen *int) bool {
	switch {
	case line < c.Line:
		return true
	case line == c.Line && *seen < c.Dup:
		*seen++
		return true
	}
	return false
}

// nextGrepCursor encodes the position after the last result in out (content matches are still
// ungrouped here), or returns "" when nothing was returned.
func nextGrepCursor(in SearchGrepInput, mode string, cur *grepCursor, out SearchGrepOutput) string {
	c := grepCursor{Version: grepCursorVersion, Sum: grepSum(in)}
	if mode == "content" {
		n := len(out.Matches)
		if n == 0 {
			return ""
		}
		last := out.Matches[n-1]
		c.Path, c.Line = last.Path, last.Line
		for i := n - 1; i >= 0 && out.Matches[i].Path == c.Path && out.Matches[i].Line == c.Line; i-- {
			c.Dup++
			if i == 0 && cur != nil && cur.Path == c.Path && cur.Line == c.Line {
				c.Dup += cur.Dup // every result of this call is on the line that the old cursor ended at
			}
		}
	} else {
		n := len(out.Files)
		if n == 0 {
			return ""
		}
		c.Path = out.Files[n-1].Path
	}
	raw, _ := json.Marshal(c)
	return base64.RawURLEncoding.EncodeToString(raw)
}

// walkLess reports whether path a comes before b in filepath.WalkDir order, which sorts the names
// within each directory: a path is compared by its elements, not as a string ("a/b" comes before
// "a.txt" although "a.txt" is the smaller string).
func walkLess(a, b string) bool {
	a, b = filepath.ToSlash(a), filepath.ToSlash(b)
	for {
		x, restA, moreA := strings.Cut(a, "/")
		y, restB, moreB := strings.Cut(b, "/")
		if x != y {
			return x < y
		}
		if !moreA || !moreB {
			return moreB
		}
		a, b = restA, restB
	}
}
