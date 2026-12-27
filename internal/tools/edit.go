package tools

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// maxEditBytes is the largest file fs_edit handles.
const maxEditBytes = 32 << 20

// EditOp is one replacement.
type EditOp struct {
	OldString  string `json:"old_string" jsonschema:"exact text to replace, including whitespace and indentation (must occur once unless replace_all is set)"`
	NewString  string `json:"new_string" jsonschema:"replacement text (empty to delete old_string)"`
	ReplaceAll bool   `json:"replace_all,omitempty" jsonschema:"replace every occurrence instead of requiring a unique match"`
}

// FsEditInput is the input of fs_edit.
type FsEditInput struct {
	Path         string   `json:"path"`
	OldString    string   `json:"old_string,omitempty" jsonschema:"single edit: exact text to replace (copy from fs_read without line number prefixes; must occur once unless replace_all is set)"`
	NewString    string   `json:"new_string,omitempty" jsonschema:"single edit: replacement text (empty to delete old_string)"`
	ReplaceAll   bool     `json:"replace_all,omitempty" jsonschema:"single edit: replace every occurrence"`
	Edits        []EditOp `json:"edits,omitempty" jsonschema:"multiple edits applied in order; all succeed or the file is unchanged (mutually exclusive with old_string/new_string)"`
	Charset      string   `json:"charset,omitempty" jsonschema:"file encoding: auto (default: BOM, then UTF-8 if valid, else host file code page), utf-8, system, or a charset name; preserved on write"`
	DryRun       bool     `json:"dry_run,omitempty" jsonschema:"validate edits and return the snippet without writing the file"`
	Atomic       bool     `json:"atomic,omitempty" jsonschema:"write via a temporary file and rename so readers never see a partial write; preserves permissions and owner (not on Windows, where the file inherits the ACL of its directory) and symlink target, but not ACLs, xattrs, or hard links"`
	ExpectSHA256 string   `json:"expect_sha256,omitempty" jsonschema:"SHA-256 the current file must have (64 hex digits, any case); checked against the bytes just read, including dry_run, before confirmation; the edit is refused if the file differs or does not exist"`
	prepared     *textFile
}

// AuditArgs logs replacement lengths instead of content.
func (in FsEditInput) AuditArgs() any {
	in.OldString, in.NewString = redactedLen(in.OldString), redactedLen(in.NewString)
	edits := make([]EditOp, len(in.Edits))
	for i, e := range in.Edits {
		edits[i] = EditOp{OldString: redactedLen(e.OldString), NewString: redactedLen(e.NewString), ReplaceAll: e.ReplaceAll}
	}
	in.Edits = edits
	return in
}

// FsEditOutput is the output of fs_edit.
type FsEditOutput struct {
	Path         string `json:"path"`
	Replacements int    `json:"replacements" jsonschema:"total number of replacements"`
	Lines        []int  `json:"lines" jsonschema:"at most 50 start lines of replacements in the edited file; 50 entries cannot tell whether more were cut"`
	Snippet      string `json:"snippet" jsonschema:"edited regions with 2 context lines around each change and 1-based line numbers, at most 80 lines"`
	Charset      string `json:"charset" jsonschema:"encoding used to read and write the file"`
	BOM          bool   `json:"bom,omitempty" jsonschema:"file has a byte order mark (preserved)"`
	Newline      string `json:"newline,omitempty" jsonschema:"line endings: lf, crlf, cr or mixed"`
	Size         int64  `json:"size" jsonschema:"file size after edit in bytes"`
	SHA256       string `json:"sha256" jsonschema:"SHA-256 of the edited file bytes, lowercase hex; pass as expect_sha256 to the next fs_edit or fs_write"`
	DryRun       bool   `json:"dry_run,omitempty" jsonschema:"file was not modified"`
	Diff         string `json:"diff,omitempty" jsonschema:"unified diff between the text before and after the edit (also for dry_run); cut with a truncation marker when it does not fit the output limit"`
}

// AuditSummary reports the number of replacements.
func (o FsEditOutput) AuditSummary() map[string]any {
	return map[string]any{"replacements": o.Replacements}
}

func (d *Deps) fsEdit(ctx context.Context, _ *mcp.CallToolRequest, in FsEditInput) (*mcp.CallToolResult, FsEditOutput, error) {
	ops := in.Edits
	switch {
	case len(ops) > 0 && (in.OldString != "" || in.NewString != "" || in.ReplaceAll):
		return nil, FsEditOutput{}, failure.Errorf(failure.Invalid, "use either old_string/new_string or edits, not both")
	case len(ops) == 0 && in.OldString == "":
		return nil, FsEditOutput{}, failure.Errorf(failure.Invalid, "old_string is required (to create or overwrite a whole file, use fs_write)")
	case len(ops) == 0:
		ops = []EditOp{{OldString: in.OldString, NewString: in.NewString, ReplaceAll: in.ReplaceAll}}
	}

	tf, err := in.loadedText(ctx)
	if err != nil {
		return nil, FsEditOutput{}, err
	}
	nl := textenc.Newline(tf.text)
	text := tf.text
	before := tf.text
	var spans []span
	total := 0
	for i, op := range ops {
		where := ""
		if len(ops) > 1 {
			where = fmt.Sprintf("edits[%d]: ", i)
		}
		if op.OldString == "" {
			return nil, FsEditOutput{}, failure.Errorf(failure.Invalid, "%sold_string must not be empty", where)
		}
		old, repl, n := matchEdit(text, op, nl)
		switch {
		case old == repl:
			return nil, FsEditOutput{}, failure.Errorf(failure.Invalid, "%sold_string and new_string are identical", where)
		case n == 0:
			return nil, FsEditOutput{}, failure.Errorf(failure.Invalid, "%s%s", where, notFoundMessage(in.Path, text, op.OldString))
		case n > 1 && !op.ReplaceAll:
			return nil, FsEditOutput{}, failure.Errorf(failure.Invalid, "%sold_string occurs %d times in %s (at lines %s). Include more surrounding lines to make it unique, or set replace_all",
				where, n, in.Path, joinInts(occurrenceLines(text, old, 10)))
		}
		text, spans = replaceTracked(text, old, repl, spans)
		total += n
	}

	b, err := tf.enc.Encode(text)
	if err != nil {
		return nil, FsEditOutput{}, failure.Errorf(failure.Invalid, "new text cannot be written as %s: %w", tf.enc.Name, err)
	}
	data := append(append([]byte{}, tf.bom...), b...)
	if !in.DryRun {
		write := func(path string, data []byte) error { return overwriteFile(ctx, path, data) }
		if in.Atomic {
			write = func(path string, data []byte) error { return replaceAtomically(ctx, path, data, 0) }
		}
		if err := write(in.Path, data); err != nil {
			return nil, FsEditOutput{}, err
		}
	}
	sum := sha256.Sum256(data)
	out := FsEditOutput{
		Path:         absPath(in.Path),
		Replacements: total,
		Lines:        spanLines(text, spans, 50),
		Snippet:      snippet(text, spans, 2, 80),
		Charset:      tf.enc.Name,
		BOM:          len(tf.bom) > 0,
		Newline:      textenc.Newline(text),
		Size:         int64(len(data)),
		SHA256:       hex.EncodeToString(sum[:]),
		DryRun:       in.DryRun,
		// Half the output limit: the snippet and the other fields share the result.
		Diff: unifiedDiff(in.Path, before, text, d.diffBudget()),
	}
	return nil, out, nil
}

// textFile is a text file read and converted to UTF-8.
type textFile struct {
	enc  textenc.Encoding
	bom  []byte
	text string
}

// checkBeforeConfirm compares expect_sha256 with the bytes fs_edit reads, before confirmation.
// An empty expect_sha256 leaves the edit unchanged. A match keeps the decoded file so fs_edit
// does not read it again. The check does not lock the file.
func (in *FsEditInput) checkBeforeConfirm(ctx context.Context) error {
	if in.ExpectSHA256 == "" {
		return nil
	}
	if err := validateExpectSHA256(in.ExpectSHA256); err != nil {
		return err
	}
	tf, raw, err := openText(ctx, in.Path, in.Charset)
	if errors.Is(err, os.ErrNotExist) {
		return errExpectSHA256Missing
	}
	if err != nil {
		return err
	}
	sum := contentSHA256(raw)
	if !strings.EqualFold(sum, in.ExpectSHA256) {
		return errExpectSHA256Mismatch(sum, in.ExpectSHA256)
	}
	in.prepared = &tf
	return nil
}

// loadedText is the file checkBeforeConfirm already read, or a fresh read when expect_sha256 was omitted.
func (in FsEditInput) loadedText(ctx context.Context) (textFile, error) {
	if in.prepared != nil {
		return *in.prepared, nil
	}
	return loadText(ctx, in.Path, in.Charset)
}

// loadText reads a file, detects its encoding, and decodes it to UTF-8,
// failing if re-encoding would not reproduce the original bytes losslessly.
func loadText(ctx context.Context, path, charset string) (textFile, error) {
	tf, _, err := openText(ctx, path, charset)
	return tf, err
}

// openText reads path and returns the decoded text together with the raw bytes,
// including a leading BOM. The raw bytes are what expect_sha256 is compared with.
func openText(ctx context.Context, path, charset string) (textFile, []byte, error) {
	ch, err := readCharset(charset)
	if err != nil {
		return textFile{}, nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return textFile{}, nil, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return textFile{}, nil, err
	}
	if info.IsDir() {
		return textFile{}, nil, failure.Errorf(failure.Invalid, "%s is a directory", path)
	}
	if info.Size() > maxEditBytes {
		return textFile{}, nil, failure.Errorf(failure.Invalid, "%s is too large to edit (%d bytes, limit %d); use fs_write with offset", path, info.Size(), maxEditBytes)
	}
	raw, err := io.ReadAll(ctxReader{ctx, f})
	if err != nil {
		return textFile{}, nil, err
	}

	w := ch.DecodeWhole(raw)
	switch {
	case w.Lossless():
		return textFile{enc: w.Enc, bom: w.BOM, text: w.Text}, raw, nil
	case w.Enc.IsUTF8():
		return textFile{}, nil, failure.Errorf(failure.Invalid, "%s is not valid UTF-8; specify its charset", path)
	}
	return textFile{}, nil, failure.Errorf(failure.Invalid, "%s cannot be decoded as %s without loss; specify the correct charset", path, w.Enc.Name)
}

// overwriteFile replaces the content of an existing file, keeping its owner and permissions.
// The descriptor is opened without following a final symlink and truncated only after its
// identity matches the one recorded for this call.
func overwriteFile(ctx context.Context, path string, data []byte) error {
	f, err := openChecked(ctx, path, os.O_WRONLY|os.O_TRUNC, 0)
	if err != nil {
		return err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	return err
}

// matchEdit resolves the target and replacement strings and counts occurrences,
// normalizing LF in op to CRLF when matching against CRLF files.
func matchEdit(text string, op EditOp, nl string) (old, repl string, n int) {
	crlf := func(s string) string { s, _ = textenc.ConvertNewline(s, "crlf"); return s }
	plain := func() (string, string, int) {
		return op.OldString, op.NewString, strings.Count(text, op.OldString)
	}
	converted := func() (string, string, int) {
		o := crlf(op.OldString)
		return o, crlf(op.NewString), strings.Count(text, o)
	}
	if nl == "crlf" {
		if old, repl, n = converted(); n > 0 {
			return
		}
		return plain()
	}
	if old, repl, n = plain(); n > 0 || !strings.Contains(text, "\r\n") || !strings.Contains(op.OldString, "\n") {
		return
	}
	if o, r, m := converted(); m > 0 {
		return o, r, m
	}
	return
}

// notFoundMessage formats a missing-match error, noting any line where old matches modulo whitespace.
func notFoundMessage(path, text, old string) string {
	msg := fmt.Sprintf("old_string not found in %s. It must match the file exactly, including whitespace, indentation and line endings; re-read the file with fs_read (line_numbers: true) and copy the text without the line number prefixes", path)
	if line := fuzzyLine(text, old); line > 0 {
		msg += fmt.Sprintf(". A block that differs only in whitespace starts at line %d", line)
	}
	return msg
}

// fuzzyLine returns the 1-based start line where old matches text after normalizing per-line whitespace, or 0.
func fuzzyLine(text, old string) int {
	want := trimLines(strings.TrimRight(old, "\r\n"))
	if len(want) == 0 || (len(want) == 1 && want[0] == "") {
		return 0
	}
	lines := trimLines(text)
	for i := 0; i+len(want) <= len(lines); i++ {
		ok := true
		for j, w := range want {
			// First and last lines may be partial lines, so match them as suffix/prefix.
			l := lines[i+j]
			switch {
			case len(want) == 1:
				ok = strings.Contains(l, w)
			case j == 0:
				ok = strings.HasSuffix(l, w)
			case j == len(want)-1:
				ok = strings.HasPrefix(l, w)
			default:
				ok = l == w
			}
			if !ok {
				break
			}
		}
		if ok {
			return i + 1
		}
	}
	return 0
}

func trimLines(s string) []string {
	lines := strings.Split(s, "\n")
	for i, l := range lines {
		lines[i] = strings.Join(strings.Fields(l), " ")
	}
	return lines
}

// occurrenceLines returns up to maxLines line numbers where old occurs.
func occurrenceLines(text, old string, maxLines int) []int {
	var lines []int
	pos := 0
	for len(lines) < maxLines {
		i := strings.Index(text[pos:], old)
		if i < 0 {
			break
		}
		pos += i
		lines = append(lines, lineAt(text, pos))
		pos += len(old)
	}
	return lines
}

// span is the byte range of an inserted replacement.
type span struct{ start, end int }

// replaceTracked replaces all occurrences of old with repl, shifting existing spans and appending new ones.
func replaceTracked(text, old, repl string, spans []span) (string, []span) {
	var sb strings.Builder
	var added []span
	delta := len(repl) - len(old)
	var cuts []int // pre-replacement start offsets
	pos := 0
	for {
		i := strings.Index(text[pos:], old)
		if i < 0 {
			break
		}
		i += pos
		sb.WriteString(text[pos:i])
		start := sb.Len()
		sb.WriteString(repl)
		added = append(added, span{start, sb.Len()})
		cuts = append(cuts, i)
		pos = i + len(old)
	}
	sb.WriteString(text[pos:])

	shift := func(p int) int {
		n := 0
		for _, c := range cuts {
			if c+len(old) <= p {
				n++
			} else if c < p {
				// Clamp positions inside a replaced span to the start of the replacement.
				return c + n*delta
			}
		}
		return p + n*delta
	}
	moved := make([]span, 0, len(spans)+len(added))
	for _, s := range spans {
		moved = append(moved, span{shift(s.start), shift(s.end)})
	}
	return sb.String(), append(moved, added...)
}

// lineAt returns the 1-based line number at byte offset pos.
func lineAt(text string, pos int) int {
	return strings.Count(text[:min(pos, len(text))], "\n") + 1
}

func spanLines(text string, spans []span, maxLines int) []int {
	lines := []int{}
	for _, s := range spans {
		if len(lines) >= maxLines {
			break
		}
		lines = append(lines, lineAt(text, s.start))
	}
	return lines
}

// snippet formats replaced spans with ctx surrounding lines and 1-based line numbers (up to maxLines).
func snippet(text string, spans []span, ctx, maxLines int) string {
	lines := strings.Split(strings.TrimSuffix(text, "\n"), "\n")
	show := make([]bool, len(lines))
	for _, s := range spans {
		first := lineAt(text, s.start) - 1
		last := lineAt(text, max(s.end-1, s.start)) - 1
		for i := max(first-ctx, 0); i <= min(last+ctx, len(lines)-1); i++ {
			show[i] = true
		}
	}
	var sb strings.Builder
	shown, prev := 0, -2
	for i, ok := range show {
		if !ok {
			continue
		}
		if shown >= maxLines {
			sb.WriteString("...\n")
			break
		}
		if prev >= 0 && i != prev+1 {
			sb.WriteString("...\n")
		}
		fmt.Fprintf(&sb, "%6d\t%s\n", i+1, strings.TrimSuffix(lines[i], "\r"))
		shown, prev = shown+1, i
	}
	return sb.String()
}

func joinInts(ns []int) string {
	s := make([]string, len(ns))
	for i, n := range ns {
		s[i] = fmt.Sprint(n)
	}
	return strings.Join(s, ", ")
}
