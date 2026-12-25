package tools

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/flate"
	"context"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

type testEntry struct {
	name, body, link string
	typ              byte // tar type flag; 0 means a regular file
}

func tarBytes(t *testing.T, entries []testEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	tw := tar.NewWriter(&buf)
	mod := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	for _, e := range entries {
		h := &tar.Header{Name: e.name, Mode: 0o644, ModTime: mod, Typeflag: e.typ, Linkname: e.link}
		switch e.typ {
		case 0, tar.TypeReg:
			h.Typeflag, h.Size = tar.TypeReg, int64(len(e.body))
		case tar.TypeDir:
			h.Mode = 0o755
		}
		if err := tw.WriteHeader(h); err != nil {
			t.Fatal(err)
		}
		if h.Size > 0 {
			tw.Write([]byte(e.body))
		}
	}
	tw.Close()
	return buf.Bytes()
}

func zipBytes(t *testing.T, entries []testEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		h := &zip.FileHeader{Name: e.name, Method: zip.Deflate, Modified: time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)}
		switch e.typ {
		case tar.TypeDir:
			h.SetMode(fs.ModeDir | 0o755)
		case tar.TypeSymlink:
			h.SetMode(fs.ModeSymlink | 0o777)
		}
		w, err := zw.CreateHeader(h)
		if err != nil {
			t.Fatal(err)
		}
		if e.typ == tar.TypeSymlink {
			w.Write([]byte(e.link))
		} else {
			w.Write([]byte(e.body))
		}
	}
	zw.Close()
	return buf.Bytes()
}

func archiveFixtures(t *testing.T) (dir string, entries []testEntry) {
	dir = t.TempDir()
	entries = []testEntry{
		{name: "logs/", typ: tar.TypeDir},
		{name: "logs/app.log", body: "alpha\nbeta ERROR\ngamma\ndelta\n"},
		{name: "readme.txt", body: "hello\n"},
		{name: "link", typ: tar.TypeSymlink, link: "readme.txt"},
	}
	writeTemp(t, dir, "a.tar", tarBytes(t, entries))
	writeTemp(t, dir, "a.tar.gz", gzipBytes(t, tarBytes(t, entries)))
	writeTemp(t, dir, "a.tgz", gzipBytes(t, tarBytes(t, entries)))
	writeTemp(t, dir, "a.zip", zipBytes(t, entries))
	writeTemp(t, dir, "single.txt.gz", gzipBytes(t, []byte("one\ntwo\nthree\n")))
	return dir, entries
}

func TestArchiveList(t *testing.T) {
	dir, _ := archiveFixtures(t)
	d := logDeps()
	for _, tc := range []struct{ file, format string }{{"a.tar", "tar"}, {"a.tar.gz", "tar.gz"}, {"a.tgz", "tar.gz"}, {"a.zip", "zip"}, {"A.TAR", "tar"}} {
		name := tc.file
		if name == "A.TAR" {
			os.Rename(filepath.Join(dir, "a.tar"), filepath.Join(dir, name))
		}
		_, out, err := d.archiveList(context.Background(), nil, ArchiveListInput{Path: filepath.Join(dir, name)})
		if err != nil {
			t.Fatalf("%s: %v", tc.file, err)
		}
		if out.Format != tc.format || out.TotalEntries != 4 || len(out.Entries) != 4 || out.Truncated {
			t.Fatalf("%s: %+v", tc.file, out)
		}
		byName := map[string]ArchiveEntry{}
		for _, e := range out.Entries {
			byName[e.Name] = e
		}
		if e := byName["logs/app.log"]; e.Type != "file" || e.Size != 29 || e.ModTime != "2026-01-02T03:04:05Z" {
			t.Errorf("%s: app.log = %+v", tc.file, e)
		}
		if e := byName["logs/"]; e.Type != "dir" {
			t.Errorf("%s: logs/ = %+v", tc.file, e)
		}
		if e := byName["link"]; e.Type != "symlink" || e.LinkTarget != "readme.txt" {
			t.Errorf("%s: link = %+v", tc.file, e)
		}
		if tc.format == "zip" && byName["logs/app.log"].CompressedSize == 0 {
			t.Errorf("zip compressed_size missing")
		}
	}
}

func TestArchiveListGlobAndPaging(t *testing.T) {
	dir, _ := archiveFixtures(t)
	d := logDeps()
	for _, file := range []string{"a.tar.gz", "a.zip"} {
		p := filepath.Join(dir, file)
		_, out, err := d.archiveList(context.Background(), nil, ArchiveListInput{Path: p, Glob: "*.log"})
		if err != nil || out.TotalEntries != 1 || len(out.Entries) != 1 || out.Entries[0].Name != "logs/app.log" {
			t.Errorf("%s glob: %+v %v", file, out, err)
		}
		var names []string
		off := 0
		for range 10 {
			_, out, err := d.archiveList(context.Background(), nil, ArchiveListInput{Path: p, MaxEntries: 3, Offset: off})
			if err != nil {
				t.Fatal(err)
			}
			if out.TotalEntries != 4 {
				t.Errorf("%s: total %d", file, out.TotalEntries)
			}
			for _, e := range out.Entries {
				names = append(names, e.Name)
			}
			if !out.Truncated {
				break
			}
			off = out.NextOffset
		}
		if len(names) != 4 {
			t.Errorf("%s paged: %v", file, names)
		}
	}
}

func TestArchiveListMaxOutput(t *testing.T) {
	dir := t.TempDir()
	var entries []testEntry
	for i := range 500 {
		entries = append(entries, testEntry{name: fmt.Sprintf("dir/file-%04d.txt", i), body: "x"})
	}
	p := writeTemp(t, dir, "many.tar", tarBytes(t, entries))
	d := logDeps()
	d.Cfg.MaxOutputBytes = 2048
	_, out, err := d.archiveList(context.Background(), nil, ArchiveListInput{Path: p})
	if err != nil || !out.Truncated || out.NextOffset == 0 || out.TotalEntries != 500 || len(out.Entries) > 20 {
		t.Errorf("%d entries, %+v %v", len(out.Entries), out.Truncated, err)
	}
}

func TestArchiveListErrors(t *testing.T) {
	dir, _ := archiveFixtures(t)
	d := logDeps()
	text := writeTemp(t, dir, "plain.txt", []byte("not an archive\n"))
	badZip := writeTemp(t, dir, "bad.zip", []byte("PK\x03\x04garbage"))
	badGz := writeTemp(t, dir, "bad.tar.gz", []byte("garbage"))
	for name, in := range map[string]ArchiveListInput{
		"empty path": {}, "missing": {Path: filepath.Join(dir, "none.zip")}, "directory": {Path: dir},
		"plain": {Path: text}, "bad zip": {Path: badZip}, "bad gz": {Path: badGz},
		"single gz": {Path: filepath.Join(dir, "single.txt.gz")}, "bad glob": {Path: filepath.Join(dir, "a.zip"), Glob: "[x"},
	} {
		if _, _, err := d.archiveList(context.Background(), nil, in); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestArchiveListSniffsUnknownExtension(t *testing.T) {
	dir, entries := archiveFixtures(t)
	d := logDeps()
	for name, data := range map[string][]byte{
		"noext1": zipBytes(t, entries), "noext2": tarBytes(t, entries), "noext3": gzipBytes(t, tarBytes(t, entries)),
	} {
		p := writeTemp(t, dir, name, data)
		if _, out, err := d.archiveList(context.Background(), nil, ArchiveListInput{Path: p}); err != nil || out.TotalEntries != 4 {
			t.Errorf("%s: %+v %v", name, out, err)
		}
	}
	// A .gz that holds a tar is listed as tar.gz.
	p := writeTemp(t, dir, "t.gz", gzipBytes(t, tarBytes(t, entries)))
	if _, out, err := d.archiveList(context.Background(), nil, ArchiveListInput{Path: p}); err != nil || out.Format != "tar.gz" {
		t.Errorf(".gz tar: %+v %v", out, err)
	}
}

func TestArchiveListTruncatedTar(t *testing.T) {
	dir, entries := archiveFixtures(t)
	data := tarBytes(t, entries)
	p := writeTemp(t, dir, "cut.tar", data[:len(data)-1024-300])
	_, out, err := logDeps().archiveList(context.Background(), nil, ArchiveListInput{Path: p})
	if err != nil || !out.Incomplete || len(out.Warnings) == 0 || len(out.Entries) == 0 {
		t.Errorf("%+v %v", out, err)
	}
}

func readOne(t *testing.T, in ArchiveReadInput) ArchiveReadOutput {
	t.Helper()
	_, out, err := logDeps().archiveRead(context.Background(), nil, in)
	if err != nil {
		t.Fatalf("%+v: %v", in, err)
	}
	return out
}

func TestArchiveReadFormats(t *testing.T) {
	dir, _ := archiveFixtures(t)
	for _, file := range []string{"a.tar", "a.tar.gz", "a.tgz", "a.zip"} {
		out := readOne(t, ArchiveReadInput{Path: filepath.Join(dir, file), Entry: "logs/app.log"})
		if out.Content != "alpha\nbeta ERROR\ngamma\ndelta\n" || out.LinesReturned != 4 || !out.EOF || out.LineStart != 1 || out.DecompressedBytes != 29 {
			t.Errorf("%s: %+v", file, out)
		}
		out = readOne(t, ArchiveReadInput{Path: filepath.Join(dir, file), Entry: "./logs/app.log", LineStart: 2, MaxLines: 2, LineNumbers: true})
		if out.Content != "     2\tbeta ERROR\n     3\tgamma\n" || out.EOF || out.NextLineStart != 4 || out.LineStart != 2 {
			t.Errorf("%s range: %+v", file, out)
		}
		out = readOne(t, ArchiveReadInput{Path: filepath.Join(dir, file), Entry: "logs/app.log", TailLines: 2, LineNumbers: true})
		if out.Content != "     3\tgamma\n     4\tdelta\n" || out.LineStart != 3 || !out.EOF {
			t.Errorf("%s tail: %+v", file, out)
		}
		out = readOne(t, ArchiveReadInput{Path: filepath.Join(dir, file), Entry: "logs/app.log", Grep: "error"})
		if len(out.Matches) != 1 || out.Matches[0] != (ArchiveMatch{2, "beta ERROR"}) || out.Content != "" || !out.EOF {
			t.Errorf("%s grep: %+v", file, out)
		}
		out = readOne(t, ArchiveReadInput{Path: filepath.Join(dir, file), Entry: "logs/app.log", Grep: "error", CaseSensitive: true})
		if len(out.Matches) != 0 {
			t.Errorf("%s case-sensitive grep: %+v", file, out)
		}
	}
}

func TestArchiveReadTailGrep(t *testing.T) {
	dir, _ := archiveFixtures(t)
	out := readOne(t, ArchiveReadInput{Path: filepath.Join(dir, "a.zip"), Entry: "logs/app.log", TailLines: 3, Grep: "a$"})
	if len(out.Matches) != 2 || out.Matches[0].Line != 3 || out.Matches[1].Line != 4 {
		t.Errorf("%+v", out.Matches) // gamma and delta end with "a"; alpha is outside the tail window
	}
}

func TestArchiveReadSingleGz(t *testing.T) {
	dir, _ := archiveFixtures(t)
	p := filepath.Join(dir, "single.txt.gz")
	out := readOne(t, ArchiveReadInput{Path: p})
	if out.Content != "one\ntwo\nthree\n" || !out.EOF || out.Entry != "" {
		t.Errorf("%+v", out)
	}
	out = readOne(t, ArchiveReadInput{Path: p, TailLines: 1})
	if out.Content != "three\n" {
		t.Errorf("%+v", out)
	}
	if _, _, err := logDeps().archiveRead(context.Background(), nil, ArchiveReadInput{Path: p, Entry: "x"}); err == nil {
		t.Error("entry on a single .gz was accepted")
	}
}

func TestArchiveReadRefusals(t *testing.T) {
	dir, _ := archiveFixtures(t)
	d := logDeps()
	zp, tp := filepath.Join(dir, "a.zip"), filepath.Join(dir, "a.tar")
	for name, in := range map[string]ArchiveReadInput{
		"no entry zip":     {Path: zp},
		"no entry tar":     {Path: tp},
		"missing entry":    {Path: zp, Entry: "nope"},
		"missing tar":      {Path: tp, Entry: "nope"},
		"directory entry":  {Path: zp, Entry: "logs/"},
		"tar dir":          {Path: tp, Entry: "logs"},
		"symlink entry":    {Path: tp, Entry: "link"},
		"zip symlink":      {Path: zp, Entry: "link"},
		"tail+start":       {Path: zp, Entry: "readme.txt", TailLines: 1, LineStart: 1},
		"negative":         {Path: zp, Entry: "readme.txt", MaxLines: -1},
		"bad grep":         {Path: zp, Entry: "readme.txt", Grep: "("},
		"no path":          {},
		"missing archive":  {Path: filepath.Join(dir, "none.zip"), Entry: "x"},
		"plain text":       {Path: writeTemp(t, dir, "p.txt", []byte("x")), Entry: "x"},
		"directory as arc": {Path: dir, Entry: "x"},
	} {
		if _, _, err := d.archiveRead(context.Background(), nil, in); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestArchiveReadBinaryEntry(t *testing.T) {
	dir := t.TempDir()
	p := writeTemp(t, dir, "b.zip", zipBytes(t, []testEntry{{name: "bin", body: "\x7fELF\x02\x01\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x03\x00"}}))
	if _, _, err := logDeps().archiveRead(context.Background(), nil, ArchiveReadInput{Path: p, Entry: "bin"}); err == nil || !strings.Contains(err.Error(), "binary") {
		t.Errorf("err = %v", err)
	}
}

func TestArchiveReadEncoding(t *testing.T) {
	dir := t.TempDir()
	p := writeTemp(t, dir, "e.zip", zipBytes(t, []testEntry{{name: "sjis.txt", body: "\x93\xfa\x96\x7b\x8c\xea\n"}, {name: "u8.txt", body: "日本語\n"}}))
	out := readOne(t, ArchiveReadInput{Path: p, Entry: "sjis.txt", Charset: "shift_jis"})
	if out.Content != "日本語\n" || out.Charset == "" {
		t.Errorf("%+v", out)
	}
	out = readOne(t, ArchiveReadInput{Path: p, Entry: "sjis.txt"}) // detection falls back to the host code page, never fails
	if out.LinesReturned != 1 {
		t.Errorf("auto: %+v", out)
	}
	out = readOne(t, ArchiveReadInput{Path: p, Entry: "u8.txt"})
	if out.Content != "日本語\n" {
		t.Errorf("utf-8: %+v", out)
	}
}

// A bomb: a few KiB on disk that expands far beyond the limit must be cut, not read to the end.
func TestArchiveReadBombIsCapped(t *testing.T) {
	dir := t.TempDir()
	big := strings.Repeat(strings.Repeat("A", 1023)+"\n", 80*1024) // 80 MiB
	zp := writeTemp(t, dir, "bomb.zip", zipBytes(t, []testEntry{{name: "big.txt", body: big}}))
	tgz := writeTemp(t, dir, "bomb.tar.gz", gzipBytes(t, tarBytes(t, []testEntry{{name: "big.txt", body: big}})))
	gz := writeTemp(t, dir, "bomb.txt.gz", gzipBytes(t, []byte(big)))
	for _, tc := range []struct {
		name string
		in   ArchiveReadInput
	}{
		{"zip", ArchiveReadInput{Path: zp, Entry: "big.txt"}},
		{"tar.gz", ArchiveReadInput{Path: tgz, Entry: "big.txt"}},
		{"gz", ArchiveReadInput{Path: gz}},
	} {
		// The default limit (32 MiB) with a grep that never matches forces a read to the limit.
		in := tc.in
		in.Grep = "never-matches"
		out := readOne(t, in)
		if !out.Truncated || out.EOF || out.Warning == "" || out.DecompressedBytes != defaultArchiveReadBytes {
			t.Errorf("%s: truncated %v eof %v bytes %d warning %q", tc.name, out.Truncated, out.EOF, out.DecompressedBytes, out.Warning)
		}
		// A request above the hard cap is an error; the cap itself is read up to.
		in.MaxDecompressedBytes = maxArchiveReadBytes + 1
		if _, _, err := logDeps().archiveRead(context.Background(), nil, in); err == nil || err.Error() != "max_decompressed_bytes must be at most 67108864: 67108865" {
			t.Errorf("%s above the hard cap: %v", tc.name, err)
		}
		in.MaxDecompressedBytes = 1 << 40
		if _, _, err := logDeps().archiveRead(context.Background(), nil, in); err == nil {
			t.Errorf("%s: 1 TiB accepted", tc.name)
		}
		in.MaxDecompressedBytes = maxArchiveReadBytes
		out = readOne(t, in)
		if !out.Truncated || out.DecompressedBytes != maxArchiveReadBytes {
			t.Errorf("%s hard cap: truncated %v bytes %d", tc.name, out.Truncated, out.DecompressedBytes)
		}
		// A small limit.
		in.MaxDecompressedBytes = 4096
		out = readOne(t, in)
		if !out.Truncated || out.DecompressedBytes != 4096 {
			t.Errorf("%s small cap: truncated %v bytes %d", tc.name, out.Truncated, out.DecompressedBytes)
		}
		// tail_lines cannot be answered from a cut entry.
		in.MaxDecompressedBytes = 4096
		in.Grep, in.TailLines = "", 5
		if _, _, err := logDeps().archiveRead(context.Background(), nil, in); err == nil || !strings.Contains(err.Error(), "max_decompressed_bytes") {
			t.Errorf("%s tail of a cut entry: err = %v", tc.name, err)
		}
		// Reading a few lines stops early and is not an error, though the entry is huge.
		out = readOne(t, ArchiveReadInput{Path: in.Path, Entry: in.Entry, MaxLines: 2})
		if out.Content != strings.Repeat("A", 1023)+"\n"+strings.Repeat("A", 1023)+"\n" || out.Truncated || out.NextLineStart != 3 || out.EOF {
			t.Errorf("%s head: truncated %v next %d eof %v", tc.name, out.Truncated, out.NextLineStart, out.EOF)
		}
	}
}

func TestArchiveReadDeclaredSizeIsNotTrusted(t *testing.T) {
	// A zip whose entry claims 10 bytes but whose deflate stream expands to 5 MiB.
	var raw bytes.Buffer
	fw, _ := flate.NewWriter(&raw, flate.BestCompression)
	fw.Write([]byte(strings.Repeat("line of text\n", 400000)))
	fw.Close()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, _ := zw.CreateRaw(&zip.FileHeader{Name: "lie.txt", Method: zip.Deflate, CompressedSize64: uint64(raw.Len()), UncompressedSize64: 10})
	w.Write(raw.Bytes())
	zw.Close()
	p := writeTemp(t, t.TempDir(), "lie.zip", buf.Bytes())
	_, out, err := logDeps().archiveRead(context.Background(), nil, ArchiveReadInput{Path: p, Entry: "lie.txt", Grep: "nomatch", MaxDecompressedBytes: 100000})
	if err != nil && !strings.Contains(err.Error(), "checksum") && !strings.Contains(err.Error(), "reading") {
		t.Fatal(err)
	}
	if err == nil && (!out.Truncated || out.DecompressedBytes > 100000) {
		t.Errorf("%+v", out)
	}
}

func TestArchiveReadMaxOutput(t *testing.T) {
	dir := t.TempDir()
	p := writeTemp(t, dir, "o.zip", zipBytes(t, []testEntry{{name: "o.txt", body: strings.Repeat(strings.Repeat("x", 99)+"\n", 1000)}}))
	d := logDeps()
	d.Cfg.MaxOutputBytes = 1500
	var total, next int
	next = 1
	for range 100 {
		_, out, err := d.archiveRead(context.Background(), nil, ArchiveReadInput{Path: p, Entry: "o.txt", LineStart: next, MaxLines: 5000})
		if err != nil {
			t.Fatal(err)
		}
		if len(out.Content) > 1500 {
			t.Fatalf("content %d bytes over the limit", len(out.Content))
		}
		total += out.LinesReturned
		if !out.Truncated {
			break
		}
		next = out.NextLineStart
	}
	if total != 1000 {
		t.Errorf("paged %d lines", total)
	}
	// A line longer than the limit is cut and the read moves on.
	p = writeTemp(t, dir, "long.zip", zipBytes(t, []testEntry{{name: "l.txt", body: strings.Repeat("z", 4000) + "\nnext\n"}}))
	_, out, err := d.archiveRead(context.Background(), nil, ArchiveReadInput{Path: p, Entry: "l.txt"})
	if err != nil || !out.Truncated || out.NextLineStart != 2 || len(out.Content) > 1500 || out.LinesReturned != 1 {
		t.Errorf("%+v %v", out, err)
	}
}

func TestArchiveReadCancelled(t *testing.T) {
	dir := t.TempDir()
	p := writeTemp(t, dir, "c.zip", zipBytes(t, []testEntry{{name: "c.txt", body: strings.Repeat("line\n", 100000)}}))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := logDeps().archiveRead(ctx, nil, ArchiveReadInput{Path: p, Entry: "c.txt", Grep: "zzz"}); err == nil {
		t.Error("cancelled read returned no error")
	}
	if _, _, err := logDeps().archiveList(ctx, nil, ArchiveListInput{Path: p}); err == nil {
		t.Error("cancelled list returned no error")
	}
}

func TestArchivePathArgs(t *testing.T) {
	if r, w := (ArchiveListInput{Path: "x"}).PathArgs(); len(r) != 1 || r[0] != "x" || w != nil {
		t.Errorf("list: %v %v", r, w)
	}
	if r, w := (ArchiveReadInput{Path: "y"}).PathArgs(); len(r) != 1 || r[0] != "y" || w != nil {
		t.Errorf("read: %v %v", r, w)
	}
}

// When max_decompressed_bytes falls inside a line, next_line_start is that line, so that a call with a
// larger limit loses nothing. At a line boundary it is the line after.
func TestArchiveReadCappedInsideLine(t *testing.T) {
	utf16 := func(s string) string {
		b := []byte{0xff, 0xfe}
		for _, c := range []byte(s) {
			b = append(b, c, 0)
		}
		return string(b)
	}
	text := "aaaa\nbbbbXXXX\ncccc\n"
	dir := t.TempDir()
	p := writeTemp(t, dir, "c.zip", zipBytes(t, []testEntry{{name: "a.txt", body: text}, {name: "u.txt", body: utf16(text)}}))
	for _, tc := range []struct {
		name, entry, grep string
		limit             int64
		content           string
		next              int
	}{
		{"inside line 2", "a.txt", "", 9, "aaaa\nbbbb\n", 2},
		{"inside line 1", "a.txt", "", 2, "aa\n", 1},
		{"after the text of line 1", "a.txt", "", 4, "aaaa\n", 1},
		{"after the newline of line 1", "a.txt", "", 5, "aaaa\n", 2},
		{"inside line 2 of UTF-16", "u.txt", "", 2 + 2*9, "aaaa\nbbbb\n", 2},
		{"after the newline of line 1 of UTF-16", "u.txt", "", 2 + 2*5, "aaaa\n", 2},
		{"the cut line does not match yet", "a.txt", "XXXX", 9, "", 2},
	} {
		_, out, err := logDeps().archiveRead(context.Background(), nil, ArchiveReadInput{Path: p, Entry: tc.entry, Grep: tc.grep, MaxDecompressedBytes: tc.limit})
		if err != nil || !out.Truncated || out.Content != tc.content || out.NextLineStart != tc.next {
			t.Errorf("%s: content %q next %d truncated %v (%v), want %q next %d", tc.name, out.Content, out.NextLineStart, out.Truncated, err, tc.content, tc.next)
			continue
		}
		_, rest, err := logDeps().archiveRead(context.Background(), nil, ArchiveReadInput{Path: p, Entry: tc.entry, LineStart: out.NextLineStart})
		if err != nil || !strings.Contains(rest.Content, "bbbbXXXX\ncccc\n") {
			t.Errorf("%s: the rest is %q (%v)", tc.name, rest.Content, err)
		}
	}
}
