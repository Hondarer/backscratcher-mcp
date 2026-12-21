package server

import (
	"bytes"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// A file resource is text only when the body it returns is valid UTF-8 without NUL bytes, however
// the body ends and wherever an invalid byte sits.
func TestFileResourceTextOrBlobByBody(t *testing.T) {
	cs, _ := connectLogged(t, policy.Options{}, nil)
	a := func(n int) []byte { return bytes.Repeat([]byte{'a'}, n) }
	cat := func(parts ...[]byte) []byte { return bytes.Join(parts, nil) }
	cases := []struct {
		name string
		data []byte
		text bool
	}{
		{"invalid byte at 8192", cat(a(8191), []byte{0xFF}), false},
		{"invalid byte at 8191", cat(a(8190), []byte{0xFF}), false},
		{"lone continuation byte", cat(a(8191), []byte{0x80}), false},
		{"cut character followed by ASCII", cat(a(8190), []byte{0xE6, 0x97}, a(100)), false},
		{"character completed after 8192", cat(a(8190), []byte("日"), a(100)), true},
		{"character ending at 8192", cat(a(8189), []byte("日")), true},
		{"file ends inside a character", cat(a(8190), []byte{0xE6, 0x97}), false},
		{"invalid byte after 8192", cat(a(9000), []byte{0xFF}), false},
		{"invalid byte inside", cat(a(100), []byte{0xFF}, a(9000)), false},
		{"NUL", cat(a(8191), []byte{0}), false},
		{"empty", nil, true},
		{"BOM and text", cat([]byte("\xEF\xBB\xBF"), []byte("日本語\n")), true},
	}
	for _, c := range cases {
		res, err := readFileResource(cs, writeFile(t, "f.bin", c.data))
		if err != nil {
			t.Errorf("%s: %v", c.name, err)
			continue
		}
		got := res.Contents[0]
		if c.text {
			if len(got.Blob) != 0 || !strings.HasPrefix(got.MIMEType, "text/") || strings.ContainsRune(got.Text, '�') {
				t.Errorf("%s: want text, got mime %s, %d text bytes, %d blob bytes", c.name, got.MIMEType, len(got.Text), len(got.Blob))
			}
		} else if got.Text != "" || !bytes.Equal(got.Blob, c.data) {
			t.Errorf("%s: want the blob of the file, got mime %s, %d text bytes, %d blob bytes", c.name, got.MIMEType, len(got.Text), len(got.Blob))
		}
	}
}

// The body is the part up to the output limit: a character cut there is completed from the file,
// and what follows the limit does not matter.
func TestFileResourceBodyEndsAtOutputLimit(t *testing.T) {
	const limit = 1024
	cs, _ := connectLogged(t, policy.Options{}, func(c *config.Config) { c.MaxOutputBytes = limit })
	a := func(n int) []byte { return bytes.Repeat([]byte{'a'}, n) }
	// "日" starts at limit-1, so the body ends after its first byte.
	data := append(append(a(limit-1), []byte("日")...), a(50)...)
	res, err := readFileResource(cs, writeFile(t, "split.txt", data))
	if err != nil || res.Contents[0].Text == "" || len(res.Contents[0].Blob) != 0 {
		t.Fatalf("split character: %+v %v", res, err)
	}
	if res.Meta["truncated"] != true {
		t.Errorf("not marked as cut: %v", res.Meta)
	}
	// The same position, with a byte after it that cannot complete the character: a blob.
	bad := append(append(a(limit-1), 0xE6, 0x97), a(50)...)
	res, err = readFileResource(cs, writeFile(t, "bad.bin", bad))
	if err != nil || len(res.Contents[0].Blob) == 0 {
		t.Fatalf("invalid continuation: %+v %v", res, err)
	}
	// Invalid bytes after the body are not looked at: the first limit bytes decide.
	late := append(a(limit), 0xFF, 0xFF)
	res, err = readFileResource(cs, writeFile(t, "late.txt", late))
	if err != nil || res.Contents[0].Text == "" {
		t.Fatalf("invalid byte after the limit: %+v %v", res, err)
	}
}
