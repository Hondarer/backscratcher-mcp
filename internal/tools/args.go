package tools

import (
	"cmp"
	"encoding/base64"
	"errors"
	"fmt"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/hondarer/backscratcher-mcp/internal/bytesize"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// Shared helpers for interpreting tool arguments.

func orDefaultInt(n, def int) int {
	if n <= 0 {
		return def
	}
	return n
}

// clampMax returns requested when it is positive and below limit, otherwise limit.
func clampMax(limit, requested int) int {
	n, _ := clampCapped(limit, requested)
	return n
}

// clampCapped is clampMax that also reports whether requested was above limit and so was cut.
func clampCapped(limit, requested int) (n int, capped bool) {
	if requested > 0 && requested < limit {
		return requested, false
	}
	return limit, requested > limit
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
		return textenc.Choice{}, fmt.Errorf("charset: %w", err)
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
	return "", fmt.Errorf("unknown %s %q (use %s)", name, value, orList(choices))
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
		return "", fmt.Errorf("%w; %s_encoding says how %s is written, give the character encoding %q in %s", err, field, field, value, charsetArg)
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
		return nil, fmt.Errorf("%s: %w", field, err)
	}
	return b, nil
}

// screenBase64 refuses to return b as base64 when --redact would mask part of it: the encoded form
// cannot be masked, so it would carry the secret out. The text form gets masked instead.
func (d *Deps) screenBase64(b []byte) error {
	if d.Policy.Redacting() && d.Policy.RedactString(string(b)) != string(b) {
		return errors.New("policy: the content matches a redaction pattern (--redact), so it cannot be returned as base64; use the text encoding to get it masked")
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
		return nil, fmt.Errorf("until: %w", err)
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
	return fmt.Errorf("not enough space for %s: %s needed, %s available on its file system", path, bytesize.Format(uint64(size)), bytesize.Format(avail))
}
