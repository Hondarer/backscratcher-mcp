package tools

import (
	"bytes"
	"context"
	"fmt"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// maxDiffFileBytes is the largest file fs_diff reads (the same limit as fs_edit).
const maxDiffFileBytes = maxEditBytes

// maxDiffLines is the most lines of one file fs_diff compares; it bounds the memory of the line tables.
const maxDiffLines = 2_000_000

// maxDiffEdits bounds the search for a minimal diff (the number of inserted and deleted lines
// examined, and with it the memory of the search). Files that differ more get a coarse diff.
const maxDiffEdits = 2000

// maxDiffContext is the most context lines of a hunk.
const maxDiffContext = 50

// registerDiff defines fs_diff.
func registerDiff(r *Registry, d *Deps) {
	add(r, groupFiles, &mcp.Tool{
		Name:  "fs_diff",
		Title: "Compare two files",
		Description: "Compare two text files and return a unified diff (hunks with context_lines of context, default 3). " +
			"Auto-decodes non-UTF-8 text encodings of each file; ignore_whitespace ignores differences in spaces, tabs and line endings. " +
			"Read-only: nothing is written. Use fs_edit to change a file.",
		Annotations: readOnly(),
	}, d.fsDiff)
}

// FsDiffInput is the input of fs_diff.
type FsDiffInput struct {
	PathA            string `json:"path_a" jsonschema:"first (old) file"`
	PathB            string `json:"path_b" jsonschema:"second (new) file"`
	ContextLines     *int   `json:"context_lines,omitempty" jsonschema:"context lines around each change (default 3, max 50; larger or negative values are an error)"`
	IgnoreWhitespace bool   `json:"ignore_whitespace,omitempty" jsonschema:"ignore differences in spaces, tabs, line endings, and a missing final newline (leading, trailing and repeated whitespace)"`
	Charset          string `json:"charset,omitempty" jsonschema:"encoding of both files: auto (default: BOM, then UTF-8 if valid, else host file code page), utf-8, system, or a charset name (shift_jis, euc-jp, utf-16le, ...)"`
	MaxBytes         int    `json:"max_bytes,omitempty" jsonschema:"max bytes of diff to return (default and max: the server output limit; larger values are an error); a longer diff is cut at a hunk boundary (at a line boundary when the first hunk alone is longer) and truncated is set"`
}

// PathArgs passes both files to the policy check as read targets.
func (in FsDiffInput) PathArgs() (read, write []string) {
	return []string{in.PathA, in.PathB}, nil
}

// FsDiffOutput is the output of fs_diff.
type FsDiffOutput struct {
	PathA       string `json:"path_a"`
	PathB       string `json:"path_b"`
	Identical   bool   `json:"identical" jsonschema:"no difference (with ignore_whitespace, no difference apart from whitespace)"`
	Diff        string `json:"diff" jsonschema:"unified diff (empty when identical)"`
	Hunks       int    `json:"hunks" jsonschema:"hunks in diff"`
	Truncated   bool   `json:"truncated,omitempty" jsonschema:"diff was cut at the byte limit; raise max_bytes (up to the server output limit) or compare smaller files"`
	Approximate bool   `json:"approximate,omitempty" jsonschema:"the files differ so much that the diff is a coarse replacement of the differing region, not a minimal diff"`
}

// AuditSummary reports the size of the result.
func (o FsDiffOutput) AuditSummary() map[string]any {
	return map[string]any{"identical": o.Identical, "hunks": o.Hunks}
}

// diffLine is one line of a file; eol is false for a last line without a line ending.
type diffLine struct {
	text string
	eol  bool
}

// splitDiffLines splits text into lines. A final line without a line ending is kept with eol false.
func splitDiffLines(text string) ([]diffLine, error) {
	var lines []diffLine
	for len(text) > 0 {
		if len(lines) >= maxDiffLines {
			return nil, failure.Errorf(failure.Invalid, "more than %d lines", maxDiffLines)
		}
		i := strings.IndexByte(text, '\n')
		if i < 0 {
			lines = append(lines, diffLine{text: text})
			break
		}
		lines = append(lines, diffLine{text: text[:i], eol: true})
		text = text[i+1:]
	}
	return lines, nil
}

// loadDiffText reads a file and decodes it to UTF-8.
func loadDiffText(ctx context.Context, path string, ch textenc.Choice) (string, error) {
	f, info, err := openRegular(path, "fs_diff")
	if err != nil {
		return "", err
	}
	defer f.Close()
	if info.Size() > maxDiffFileBytes {
		return "", failure.Errorf(failure.Invalid, "%s is too large to compare (%d bytes, limit %d)", path, info.Size(), maxDiffFileBytes)
	}
	// Read one byte more than the limit: the size reported at open time may be stale.
	raw, err := readAllLimit(ctxReader{ctx, f}, maxDiffFileBytes)
	if cerr := ctx.Err(); cerr != nil {
		return "", cerr
	}
	if err != nil {
		return "", fmt.Errorf("%s: %w", path, err)
	}
	head := raw[:min(len(raw), 8000)]
	if _, _, ok := ch.Detect(head); !ok && ch.Enc.ASCIICompatible() && bytes.IndexByte(head, 0) >= 0 {
		return "", failure.Errorf(failure.Invalid, "%s looks binary (contains NUL bytes); fs_diff compares text files", path)
	}
	return ch.DecodeWhole(raw).Text, nil
}

func (d *Deps) fsDiff(ctx context.Context, _ *mcp.CallToolRequest, in FsDiffInput) (*mcp.CallToolResult, FsDiffOutput, error) {
	out := FsDiffOutput{PathA: in.PathA, PathB: in.PathB}
	if in.PathA == "" || in.PathB == "" {
		return nil, out, failure.Errorf(failure.Invalid, "path_a and path_b are required")
	}
	ctxLines := 3 // a given 0 is no context, not an omitted argument
	if in.ContextLines != nil {
		if err := checkArg("context_lines", *in.ContextLines, maxDiffContext, ""); err != nil {
			return nil, out, err
		}
		ctxLines = *in.ContextLines
	}
	limit, err := boundedArg("max_bytes", in.MaxBytes, d.Cfg.MaxOutputBytes, d.Cfg.MaxOutputBytes, "--max-output")
	if err != nil {
		return nil, out, err
	}
	ch, err := readCharset(in.Charset)
	if err != nil {
		return nil, out, err
	}
	textA, err := loadDiffText(ctx, in.PathA, ch)
	if err != nil {
		return nil, out, err
	}
	textB, err := loadDiffText(ctx, in.PathB, ch)
	if err != nil {
		return nil, out, err
	}
	if err := ctx.Err(); err != nil {
		return nil, out, err
	}
	a, err := splitDiffLines(textA)
	if err != nil {
		return nil, out, fmt.Errorf("%s: %w", in.PathA, err)
	}
	b, err := splitDiffLines(textB)
	if err != nil {
		return nil, out, fmt.Errorf("%s: %w", in.PathB, err)
	}
	ka, kb := diffKeys(a, in.IgnoreWhitespace), diffKeys(b, in.IgnoreWhitespace)

	blocks, exact := diffBlocks(ctx, ka, kb)
	if err := ctx.Err(); err != nil {
		return nil, out, err
	}
	if len(blocks) == 0 {
		out.Identical = true
		return nil, out, nil
	}
	out.Approximate = !exact
	out.Diff, out.Hunks, out.Truncated = formatUnified(in.PathA, in.PathB, a, b, blocks, ctxLines, limit)
	return nil, out, nil
}

// diffKeys returns the strings the lines are compared by. With ignoreWhitespace every run of
// whitespace counts as one space and leading and trailing whitespace does not count (so the line
// ending, including \r, never matters), and a missing final line ending is no difference.
func diffKeys(lines []diffLine, ignoreWhitespace bool) []string {
	keys := make([]string, len(lines))
	for i, l := range lines {
		switch {
		case ignoreWhitespace:
			keys[i] = strings.Join(strings.Fields(l.text), " ")
		case l.eol:
			keys[i] = l.text
		default:
			keys[i] = l.text + "\x00noeol" // "a" and "a\n" differ, as in diff(1)
		}
	}
	return keys
}

// diffBlock is a run of changed lines: a[aStart:aEnd] is replaced by b[bStart:bEnd].
type diffBlock struct{ aStart, aEnd, bStart, bEnd int }

// diffBlocks returns the changed regions of a and b in order. exact is false when the files differ
// so much that the search for a minimal diff was given up and the differing middle is replaced as a whole.
func diffBlocks(ctx context.Context, a, b []string) (blocks []diffBlock, exact bool) {
	// Common start and end need no search.
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre] == b[pre] {
		pre++
	}
	suf := 0
	for suf < len(a)-pre && suf < len(b)-pre && a[len(a)-1-suf] == b[len(b)-1-suf] {
		suf++
	}
	ma, mb := a[pre:len(a)-suf], b[pre:len(b)-suf]
	if len(ma) == 0 && len(mb) == 0 {
		return nil, true
	}
	edits, ok := myers(ctx, ma, mb, maxDiffEdits)
	if !ok {
		return []diffBlock{{pre, pre + len(ma), pre, pre + len(mb)}}, false
	}
	for _, e := range edits { // positions are in ma and mb; every edit is one inserted or deleted line
		x, y := e.x+pre, e.y+pre
		bl := diffBlock{x, x, y, y}
		if e.del {
			bl.aEnd++
		} else {
			bl.bEnd++
		}
		if n := len(blocks); n > 0 && blocks[n-1].aEnd == bl.aStart && blocks[n-1].bEnd == bl.bStart {
			blocks[n-1].aEnd, blocks[n-1].bEnd = bl.aEnd, bl.bEnd
			continue
		}
		blocks = append(blocks, bl)
	}
	return blocks, true
}

// diffEdit is one inserted or deleted line, at position (x, y) of the two sequences before it.
type diffEdit struct {
	x, y int
	del  bool
}

// myers computes a shortest edit script of a and b (Myers, O(ND)) and returns it in order. ok is
// false when more than maxD lines would have to change, or ctx ended.
func myers(ctx context.Context, a, b []string, maxD int) (edits []diffEdit, ok bool) {
	n, m := len(a), len(b)
	maxD = min(maxD, n+m)
	off := maxD + 1
	v := make([]int32, 2*maxD+3)
	trace := make([][]int32, 0, 64)
	for d := 0; d <= maxD; d++ {
		if d%64 == 0 && ctx.Err() != nil {
			return nil, false
		}
		trace = append(trace, append([]int32(nil), v[off-d:off+d+1]...))
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[off+k-1] < v[off+k+1]) {
				x = int(v[off+k+1])
			} else {
				x = int(v[off+k-1]) + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[off+k] = int32(x)
			if x >= n && y >= m {
				return backtrack(trace, n, m), true
			}
		}
	}
	return nil, false
}

// backtrack recovers the edits from the saved search state of each step.
func backtrack(trace [][]int32, n, m int) []diffEdit {
	var rev []diffEdit
	x, y := n, m
	for d := len(trace) - 1; d > 0; d-- {
		vv := trace[d] // vv[k+d] is the furthest x on diagonal k after step d-1
		k := x - y
		var prevK int
		if k == -d || (k != d && vv[k-1+d] < vv[k+1+d]) {
			prevK = k + 1
		} else {
			prevK = k - 1
		}
		prevX := int(vv[prevK+d])
		prevY := prevX - prevK
		// A step from diagonal k+1 moves down (inserts b[prevY]); from k-1 it moves right (deletes a[prevX]).
		rev = append(rev, diffEdit{x: prevX, y: prevY, del: prevK == k-1})
		x, y = prevX, prevY
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

// formatUnified renders the blocks as a unified diff of at most limit bytes. It cuts at a hunk
// boundary when it can; a first hunk over the limit is cut at a line, and left out (hunks is 0) when
// no line fits after its header. The two file name lines are always returned, even over the limit.
func formatUnified(nameA, nameB string, a, b []diffLine, blocks []diffBlock, ctxLines, limit int) (diff string, hunks int, truncated bool) {
	var sb strings.Builder
	fmt.Fprintf(&sb, "--- %s\n+++ %s\n", nameA, nameB)
	for i := 0; i < len(blocks); {
		// A hunk takes blocks until the gap of equal lines between two is wider than both contexts.
		j := i
		for j+1 < len(blocks) && blocks[j+1].aStart-blocks[j].aEnd <= 2*ctxLines {
			j++
		}
		first, last := blocks[i], blocks[j]
		aFrom, bFrom := max(0, first.aStart-ctxLines), max(0, first.bStart-ctxLines)
		aTo := min(len(a), last.aEnd+ctxLines)
		bTo := last.bEnd + (aTo - last.aEnd)

		var h strings.Builder
		fmt.Fprintf(&h, "@@ -%s +%s @@\n", hunkRange(aFrom, aTo-aFrom), hunkRange(bFrom, bTo-bFrom))
		ai := aFrom
		emit := func(prefix string, l diffLine) {
			h.WriteString(prefix)
			h.WriteString(l.text)
			h.WriteByte('\n')
			if !l.eol {
				h.WriteString("\\ No newline at end of file\n")
			}
		}
		for bi := i; bi <= j; bi++ {
			bl := blocks[bi]
			for ; ai < bl.aStart; ai++ {
				emit(" ", a[ai])
			}
			for ; ai < bl.aEnd; ai++ {
				emit("-", a[ai])
			}
			for k := bl.bStart; k < bl.bEnd; k++ {
				emit("+", b[k])
			}
		}
		for ; ai < aTo; ai++ {
			emit(" ", a[ai])
		}

		if sb.Len()+h.Len() > limit {
			if hunks == 0 {
				// Not even the first hunk fits: keep whole lines up to the limit.
				s := h.String()
				if room := limit - sb.Len(); room > 0 {
					s = s[:room]
					s = s[:strings.LastIndexByte(s, '\n')+1]
					if strings.Count(s, "\n") > 1 { // more than the @@ line
						sb.WriteString(s)
						hunks++
					}
				}
			}
			return sb.String(), hunks, true
		}
		sb.WriteString(h.String())
		hunks++
		i = j + 1
	}
	return sb.String(), hunks, false
}

// hunkRange formats the start and count of a hunk header. An empty range starts at the line before it.
func hunkRange(from, count int) string {
	switch count {
	case 0:
		return fmt.Sprintf("%d,0", from)
	case 1:
		return fmt.Sprintf("%d", from+1)
	}
	return fmt.Sprintf("%d,%d", from+1, count)
}

// registerInvestigate defines the read-only investigation tools that compare files, read log files
// and look inside archives.
func registerInvestigate(r *Registry, d *Deps) {
	registerDiff(r, d)
	registerLogFile(r, d)
	registerArchive(r, d)
}
