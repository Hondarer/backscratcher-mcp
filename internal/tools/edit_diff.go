package tools

import (
	"fmt"
	"strings"
)

// editDiffContext is the number of unchanged lines around each change in the unified diff of fs_edit.
const editDiffContext = 3

// editDiffMaxD bounds the number of changed lines the Myers search looks for. A change beyond it is
// reported as one replaced block, which is correct but not minimal.
const editDiffMaxD = 1500

// editDiffTruncated ends a diff that did not fit the output budget.
const editDiffTruncated = "... (diff truncated)\n"

// diffOp is one step of an edit script: kept, removed (from the old text) or added (from the new).
type diffOp struct {
	kind byte // ' ', '-' or '+'
	line string
}

// splitKeepNewlines splits s into lines that keep their line terminator; the last has none when s
// does not end with a newline.
func splitKeepNewlines(s string) []string {
	if s == "" {
		return nil
	}
	return strings.SplitAfter(s, "\n")
}

// unifiedDiff returns a unified diff of before and after with editDiffContext lines of context,
// stopping with a truncation marker at budget bytes (negative: no limit). It is empty when the texts
// are equal. name labels both sides.
func unifiedDiff(name, before, after string, budget int) string {
	if before == after {
		return ""
	}
	a, b := splitKeepNewlines(before), splitKeepNewlines(after)
	// A trailing empty element comes from SplitAfter of a text that ends with a newline.
	if n := len(a); n > 0 && a[n-1] == "" {
		a = a[:n-1]
	}
	if n := len(b); n > 0 && b[n-1] == "" {
		b = b[:n-1]
	}
	ops := diffLines(a, b)

	var sb strings.Builder
	fmt.Fprintf(&sb, "--- %s\n+++ %s\n", name, name)
	for _, h := range diffHunks(ops, editDiffContext) {
		var hb strings.Builder
		fmt.Fprintf(&hb, "@@ -%s +%s @@\n", editHunkRange(h.oldStart, h.oldLen), editHunkRange(h.newStart, h.newLen))
		for _, op := range ops[h.from:h.to] {
			hb.WriteByte(op.kind)
			hb.WriteString(op.line)
			if !strings.HasSuffix(op.line, "\n") {
				hb.WriteString("\n\\ No newline at end of file\n")
			}
		}
		if budget >= 0 && sb.Len()+hb.Len() > budget {
			// Keep as many whole lines of the hunk as fit, so that the first hunk is never lost.
			room := budget - sb.Len() - len(editDiffTruncated)
			if room > 0 {
				part := hb.String()
				if len(part) > room {
					part = part[:strings.LastIndex(part[:room], "\n")+1]
				}
				sb.WriteString(part)
			}
			if !strings.HasSuffix(sb.String(), "\n") {
				sb.WriteByte('\n')
			}
			sb.WriteString(editDiffTruncated)
			return sb.String()
		}
		sb.WriteString(hb.String())
	}
	return sb.String()
}

// editHunkRange formats the start,length part of a hunk header (a length of 1 is left out).
// An empty range starts at the line before it (0 at the start of the file) and has the length 0.
func editHunkRange(start, n int) string {
	switch n {
	case 1:
		return fmt.Sprint(start)
	case 0:
		return fmt.Sprintf("%d,0", max(start-1, 0))
	}
	return fmt.Sprintf("%d,%d", start, n)
}

type diffHunk struct {
	from, to         int // range of ops
	oldStart, oldLen int
	newStart, newLen int
}

// diffHunks groups the changes of ops into hunks with ctx lines of context. Changes closer than
// 2*ctx unchanged lines share a hunk.
func diffHunks(ops []diffOp, ctx int) []diffHunk {
	var hunks []diffHunk
	oldLine, newLine := 1, 1 // 1-based line numbers at ops[i]
	i := 0
	for i < len(ops) {
		if ops[i].kind == ' ' {
			i++
			oldLine++
			newLine++
			continue
		}
		// A change starts at i: back up over up to ctx unchanged lines.
		start := i
		for start > 0 && i-start < ctx && ops[start-1].kind == ' ' {
			start--
		}
		h := diffHunk{from: start, oldStart: oldLine - (i - start), newStart: newLine - (i - start)}
		// Extend while changes keep coming within 2*ctx unchanged lines.
		end := i
		for end < len(ops) {
			if ops[end].kind != ' ' {
				end++
				continue
			}
			run := 0
			for end+run < len(ops) && ops[end+run].kind == ' ' {
				run++
			}
			if end+run >= len(ops) || run > 2*ctx {
				end += min(run, ctx)
				break
			}
			end += run
		}
		h.to = end
		for _, op := range ops[h.from:h.to] {
			if op.kind != '+' {
				h.oldLen++
			}
			if op.kind != '-' {
				h.newLen++
			}
		}
		hunks = append(hunks, h)
		// Advance the line counters to end.
		for ; i < end; i++ {
			if ops[i].kind != '+' {
				oldLine++
			}
			if ops[i].kind != '-' {
				newLine++
			}
		}
	}
	return hunks
}

// diffLines returns an edit script from a to b. It trims the common head and tail, then runs Myers'
// O(ND) algorithm on the rest; past editDiffMaxD changes the rest is one removed and one added block.
func diffLines(a, b []string) []diffOp {
	pre := 0
	for pre < len(a) && pre < len(b) && a[pre] == b[pre] {
		pre++
	}
	suf := 0
	for suf < len(a)-pre && suf < len(b)-pre && a[len(a)-1-suf] == b[len(b)-1-suf] {
		suf++
	}
	ma, mb := a[pre:len(a)-suf], b[pre:len(b)-suf]

	var ops []diffOp
	for _, l := range a[:pre] {
		ops = append(ops, diffOp{' ', l})
	}
	mid, ok := editMyers(ma, mb)
	if !ok {
		for _, l := range ma {
			mid = append(mid, diffOp{'-', l})
		}
		for _, l := range mb {
			mid = append(mid, diffOp{'+', l})
		}
	}
	ops = append(ops, mid...)
	for _, l := range a[len(a)-suf:] {
		ops = append(ops, diffOp{' ', l})
	}
	return ops
}

// editMyers computes a shortest edit script from a to b, or reports false when it needs more than
// editDiffMaxD changed lines.
func editMyers(a, b []string) ([]diffOp, bool) {
	n, m := len(a), len(b)
	if n == 0 || m == 0 {
		ops := make([]diffOp, 0, n+m)
		for _, l := range a {
			ops = append(ops, diffOp{'-', l})
		}
		for _, l := range b {
			ops = append(ops, diffOp{'+', l})
		}
		return ops, true
	}
	maxD := min(n+m, editDiffMaxD)
	off := maxD + 1
	v := make([]int, 2*maxD+3)
	trace := make([][]int, 0, maxD+1)
	for d := 0; d <= maxD; d++ {
		// trace[d] is v as it was before round d, for the diagonals -d..d.
		trace = append(trace, append([]int(nil), v[off-d:off+d+1]...))
		for k := -d; k <= d; k += 2 {
			var x int
			if k == -d || (k != d && v[off+k-1] < v[off+k+1]) {
				x = v[off+k+1]
			} else {
				x = v[off+k-1] + 1
			}
			y := x - k
			for x < n && y < m && a[x] == b[y] {
				x++
				y++
			}
			v[off+k] = x
			if x >= n && y >= m {
				return editBacktrack(a, b, trace, d), true
			}
		}
	}
	return nil, false
}

// editBacktrack rebuilds the edit script from the per-round snapshots of the Myers search.
func editBacktrack(a, b []string, trace [][]int, dEnd int) []diffOp {
	x, y := len(a), len(b)
	var rev []diffOp
	for d := dEnd; d > 0; d-- {
		prev := trace[d] // index k+d
		k := x - y
		prevK := k - 1
		if k == -d || (k != d && prev[k-1+d] < prev[k+1+d]) {
			prevK = k + 1
		}
		prevX := prev[prevK+d]
		prevY := prevX - prevK
		// The snake of unchanged lines comes first (from the end), then the one changed line.
		moveX, moveY := prevX+1, prevY // a removed line
		if prevK == k+1 {
			moveX, moveY = prevX, prevY+1 // an added line
		}
		for x > moveX && y > moveY {
			x--
			y--
			rev = append(rev, diffOp{' ', a[x]})
		}
		if prevK == k+1 {
			rev = append(rev, diffOp{'+', b[prevY]})
		} else {
			rev = append(rev, diffOp{'-', a[prevX]})
		}
		x, y = prevX, prevY
	}
	for x > 0 && y > 0 { // the leading snake of round 0
		x--
		y--
		rev = append(rev, diffOp{' ', a[x]})
	}
	for i, j := 0, len(rev)-1; i < j; i, j = i+1, j-1 {
		rev[i], rev[j] = rev[j], rev[i]
	}
	return rev
}

// diffBudget is the size the diff of fs_edit may take: half of the output limit, negative for no limit.
func (d *Deps) diffBudget() int {
	if d.Cfg.MaxOutputBytes < 0 {
		return -1
	}
	return d.Cfg.MaxOutputBytes / 2
}
