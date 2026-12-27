package tools

import (
	"cmp"
	"encoding/base64"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/bytesize"
	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// Shared helpers for interpreting tool arguments.

// boundedArg checks a numeric argument and applies its default. A negative value and a value above
// limit are input errors; 0 is the same as omitting the argument and gives def. setting names the
// server setting that decides limit (for example "--max-output"), or is empty for a fixed limit:
//
//	max_entries must be at most 10000: 20000
//	max_bytes must be at most 65536 (--max-output): 100000
func boundedArg[T ~int | ~int64](name string, v, def, limit T, setting string) (T, error) {
	if err := checkArg(name, v, limit, setting); err != nil {
		return 0, err
	}
	if v == 0 {
		return def, nil
	}
	return v, nil
}

// checkArg is boundedArg without a default: it only checks that v is within 0 and limit.
func checkArg[T ~int | ~int64](name string, v, limit T, setting string) error {
	if err := nonNegativeArg(name, v); err != nil {
		return err
	}
	if v > limit {
		if setting != "" {
			setting = " (" + setting + ")"
		}
		return failure.Errorf(failure.Invalid, "%s must be at most %d%s: %d", name, limit, setting, v)
	}
	return nil
}

// lineBytesArg checks max_line_bytes: at most half of the output limit, and at most hardMax. The
// default is defaultLogLineBytes, lowered to the limit when that is smaller.
func (d *Deps) lineBytesArg(v, hardMax int) (int, error) {
	limit, setting := hardMax, ""
	if half := max(d.Cfg.MaxOutputBytes/2, 1); half < limit {
		limit, setting = half, "half of --max-output"
	}
	return boundedArg("max_line_bytes", v, min(defaultLogLineBytes, limit), limit, setting)
}

// nonNegativeArg rejects a negative value of an argument that has no upper limit of its own.
func nonNegativeArg[T ~int | ~int64](name string, v T) error {
	if v < 0 {
		return failure.Errorf(failure.Invalid, "%s must not be negative: %d", name, v)
	}
	return nil
}

// base64Budget is the raw byte count whose base64 form stays within the output limit.
func (d *Deps) base64Budget() int { return d.Cfg.MaxOutputBytes / 4 * 3 }

func redactedLen(s string) string {
	if s == "" {
		return ""
	}
	return fmt.Sprintf("<%d chars>", len(s))
}

// readCharset resolves the charset argument of a file read, which defaults to detection.
func readCharset(name string) (textenc.Choice, error) {
	return charsetArg(textenc.ParseAuto(name, textenc.File))
}

// writeCharset resolves the charset argument of a file write, which defaults to UTF-8.
func writeCharset(name string) (textenc.Choice, error) {
	return charsetArg(textenc.ParseFixed(name, textenc.File, textenc.UTF8))
}

func charsetArg(ch textenc.Choice, err error) (textenc.Choice, error) {
	if err != nil {
		return textenc.Choice{}, failure.Errorf(failure.Invalid, "charset: %w", err)
	}
	return ch, nil
}

// enumArg returns value, or def when value is empty, if it is one of choices; otherwise the error
// names the argument and its values: unknown name "x" (use a, b or c).
func enumArg(name, value, def string, choices ...string) (string, error) {
	v := cmp.Or(value, def)
	if slices.Contains(choices, v) {
		return v, nil
	}
	return "", failure.Errorf(failure.Invalid, "unknown %s %q (use %s)", name, value, orList(choices))
}

// orList joins choices as "a, b or c".
func orList(choices []string) string {
	if len(choices) < 2 {
		return strings.Join(choices, "")
	}
	return strings.Join(choices[:len(choices)-1], ", ") + " or " + choices[len(choices)-1]
}

// dataEncodingArg resolves the argument field_encoding, which says how the data in field is
// written: text or base64, and auto when allowed (an output). A character encoding given there is
// pointed to charsetArg, the argument that takes it ("" when the tool has none).
func dataEncodingArg(field, value, def, charsetArg string, choices ...string) (string, error) {
	enc, err := enumArg(field+"_encoding", value, def, choices...)
	if err == nil {
		return enc, nil
	}
	if _, lerr := textenc.Lookup(value); lerr == nil && charsetArg != "" {
		return "", failure.Errorf(failure.Invalid, "%w; %s_encoding says how %s is written, give the character encoding %q in %s", err, field, field, value, charsetArg)
	}
	return "", err
}

// decodeData decodes the input field according to its field_encoding enc: text (the default) or
// base64. Errors name the field and its field_encoding argument.
func decodeData(field, enc, charsetArg, s string) ([]byte, error) {
	enc, err := dataEncodingArg(field, enc, "text", charsetArg, "text", "base64")
	if err != nil {
		return nil, err
	}
	if enc == "text" {
		return []byte(s), nil
	}
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil, failure.Errorf(failure.Invalid, "%s: %w", field, err)
	}
	return b, nil
}

// screenBase64 refuses to return b as base64 when --redact would mask part of it: the encoded form
// cannot be masked, so it would carry the secret out. The text form gets masked instead.
func (d *Deps) screenBase64(b []byte) error {
	if d.Policy.Redacting() && d.Policy.RedactString(string(b)) != string(b) {
		return failure.Errorf(failure.Denied, "policy: the content matches a redaction pattern (--redact), so it cannot be returned as base64; use the text encoding to get it masked")
	}
	return nil
}

// encodeData renders b for the output field according to enc: text (invalid UTF-8 replaced),
// base64, or auto, which chooses text when isText reports true. It returns the encoding used.
func encodeData(b []byte, enc string, isText func() bool) (string, string) {
	if enc == "auto" {
		enc = "base64"
		if isText() {
			enc = "text"
		}
	}
	if enc == "base64" {
		return base64.StdEncoding.EncodeToString(b), enc
	}
	return strings.ToValidUTF8(string(b), "�"), "text"
}

// compileUntil compiles an optional until pattern.
func compileUntil(pattern string) (*regexp.Regexp, error) {
	if pattern == "" {
		return nil, nil
	}
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, failure.Errorf(failure.Invalid, "until: %w", err)
	}
	return re, nil
}

// checkSpace fails when size bytes would not fit on the file system that is to hold path (a
// file that may not exist yet); an unknown size or free space passes.
// freeSpace is availableBytes; tests replace it.
var freeSpace = availableBytes

func checkSpace(path string, size int64) error {
	if size <= 0 {
		return nil
	}
	dir := filepath.Dir(absPath(path))
	avail, ok := freeSpace(dir)
	if !ok || uint64(size) <= avail {
		return nil
	}
	return failure.Errorf(failure.Unknown, "not enough space for %s: %s needed, %s available on its file system", path, bytesize.Format(uint64(size)), bytesize.Format(avail))
}
