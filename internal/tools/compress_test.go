package tools

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/klauspost/compress/zstd"
	"github.com/ulikunitz/xz"
)

func zstdBytes(t *testing.T, data []byte, opts ...zstd.EOption) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw, err := zstd.NewWriter(&buf, append([]zstd.EOption{zstd.WithEncoderConcurrency(1)}, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	zw.Write(data)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func xzBytes(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	xw, err := xz.NewWriter(&buf)
	if err != nil {
		t.Fatal(err)
	}
	xw.Write(data)
	if err := xw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// bz2Fixture returns a file of testdata, made once with the system bzip2 (Go cannot write bzip2).
func bz2Fixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestDetectCompression(t *testing.T) {
	for want, head := range map[string][]byte{
		compGzip:  {0x1f, 0x8b, 8},
		compBzip2: []byte("BZh9"),
		compZstd:  {0x28, 0xb5, 0x2f, 0xfd, 0},
		compXz:    {0xfd, 0x37, 0x7a, 0x58, 0x5a, 0x00},
		"":        []byte("plain text"),
	} {
		if got := detectCompression(head); got != want {
			t.Errorf("detectCompression(% x) = %q, want %q", head, got, want)
		}
	}
	if detectCompression([]byte{0xfd, 0x37, 0x7a, 0x58, 0x5a}) != "" { // one byte short of the xz magic
		t.Error("a short xz header was detected")
	}
}

func TestLogReadFileCompressedFormats(t *testing.T) {
	dir := t.TempDir()
	text := []byte("line one\nERROR two\nline three\n")
	files := map[string][]byte{
		"a.log.bz2":   bz2Fixture(t, "app.log.bz2"),
		"b.log.zst":   zstdBytes(t, text),
		"c.log.xz":    xzBytes(t, text),
		"d-noext":     xzBytes(t, text), // detected by content, not by name
		"e.log.gz":    gzipBytes(t, text),
		"f.log.wrong": zstdBytes(t, text), // the name does not decide either
	}
	for name, data := range files {
		p := writeTemp(t, dir, name, data)
		_, out, err := logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Path: p, Grep: "error"})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if got := matchLines(out.Matches); got != name+":2:ERROR two" && !strings.HasSuffix(got, ":2:ERROR two") {
			t.Errorf("%s: %s", name, got)
		}
		if out.FilesScanned != 1 || len(out.Warnings) != 0 {
			t.Errorf("%s: %+v", name, out)
		}
	}
	// tail_lines works on a decompressed stream.
	_, out, err := logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Path: filepath.Join(dir, "b.log.zst"), TailLines: 1})
	if err != nil || matchLines(out.Matches) != "b.log.zst:3:line three" {
		t.Errorf("tail: %+v, %v", out, err)
	}
}

func TestLogReadFileCompressedCorrupt(t *testing.T) {
	dir := t.TempDir()
	text := []byte(strings.Repeat("some log line that is long enough\n", 2000))
	for name, data := range map[string][]byte{
		"x.bz2": bz2Fixture(t, "app.log.bz2"),
		"x.zst": zstdBytes(t, text),
		"x.xz":  xzBytes(t, text),
	} {
		// Cut in the middle of the stream: the lines before it may be returned, but never as complete.
		cut := writeTemp(t, dir, "cut-"+name, data[:len(data)-len(data)/3])
		_, out, err := logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Path: cut, TailLines: 1})
		if err == nil && (out.Skipped != 1 || len(out.Warnings) == 0) {
			t.Errorf("%s truncated: %+v", name, out)
		}
		// The magic bytes alone are not a stream.
		bad := writeTemp(t, dir, "bad-"+name, append(append([]byte{}, data[:compMagicLen]...), bytes.Repeat([]byte{0xff}, 64)...))
		if _, out, err := logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Path: bad}); err == nil && len(out.Warnings) == 0 {
			t.Errorf("%s garbage: %+v", name, out)
		}
	}
}

// A zstd window or an xz dictionary above 64 MiB is refused.
func TestCompressedLimits(t *testing.T) {
	if testing.Short() {
		t.Skip("allocates a large encoder window")
	}
	data := []byte("hello\n")
	// A zstd frame of one empty raw block whose header declares a window: 2^(10+exp) bytes, exp in the top 5 bits.
	frame := func(windowByte byte) []byte {
		return []byte{0x28, 0xb5, 0x2f, 0xfd, 0x00, windowByte, 0x01, 0x00, 0x00}
	}
	zr, err := newDecompressor(bytes.NewReader(frame(17<<3)), compZstd) // 128 MiB
	if err == nil {
		_, err = readAllClose(zr)
	}
	if err == nil {
		t.Error("a 128 MiB zstd window was accepted")
	}
	zr, err = newDecompressor(bytes.NewReader(frame(15<<3)), compZstd) // 32 MiB
	if err != nil {
		t.Fatal(err)
	}
	if got, err := readAllClose(zr); err != nil || len(got) != 0 {
		t.Errorf("a 32 MiB window: %q, %v", got, err)
	}

	var buf bytes.Buffer
	xw, err := xz.WriterConfig{DictCap: 128 << 20}.NewWriter(&buf)
	if err != nil {
		t.Skipf("xz writer with a large dictionary: %v", err)
	}
	xw.Write(data)
	xw.Close()
	if xr, err := newDecompressor(bytes.NewReader(buf.Bytes()), compXz); err == nil {
		if _, err = readAllClose(xr); err == nil {
			t.Error("a 128 MiB xz dictionary was accepted")
		}
	}
}

func readAllClose(r interface {
	Read([]byte) (int, error)
	Close() error
}) ([]byte, error) {
	defer r.Close()
	var buf bytes.Buffer
	_, err := buf.ReadFrom(r)
	return buf.Bytes(), err
}

func compressedArchives(t *testing.T) (dir string, tarData []byte) {
	t.Helper()
	dir = t.TempDir()
	tarData = tarBytes(t, []testEntry{
		{name: "logs/", typ: 5},
		{name: "logs/app.log", body: "start\nERROR disk full\nend\n"},
		{name: "notes.txt", body: "hello\n"},
	})
	for name, data := range map[string][]byte{
		"a.tar.bz2": bz2Fixture(t, "sample.tar.bz2"),
		"b.tbz2":    bz2Fixture(t, "sample.tar.bz2"),
		"c.tbz":     bz2Fixture(t, "sample.tar.bz2"),
		"d.tar.zst": zstdBytes(t, tarData),
		"e.tzst":    zstdBytes(t, tarData),
		"f.tar.xz":  xzBytes(t, tarData),
		"g.txz":     xzBytes(t, tarData),
	} {
		writeTemp(t, dir, name, data)
	}
	return dir, tarData
}

func TestArchiveCompressedTarListAndRead(t *testing.T) {
	dir, _ := compressedArchives(t)
	want := map[string]string{"a.tar.bz2": "tar.bz2", "b.tbz2": "tar.bz2", "c.tbz": "tar.bz2", "d.tar.zst": "tar.zst", "e.tzst": "tar.zst", "f.tar.xz": "tar.xz", "g.txz": "tar.xz"}
	for name, format := range want {
		p := filepath.Join(dir, name)
		_, lo, err := logDeps().archiveList(context.Background(), nil, ArchiveListInput{Path: p})
		if err != nil || lo.Format != format || lo.TotalEntries != 3 {
			t.Fatalf("%s list: %+v, %v", name, lo, err)
		}
		out := readOne(t, ArchiveReadInput{Path: p, Entry: "logs/app.log", Grep: "error"})
		if len(out.Matches) != 1 || out.Matches[0].Line != 2 {
			t.Errorf("%s read: %+v", name, out)
		}
		out = readOne(t, ArchiveReadInput{Path: p, Entry: "notes.txt"})
		if out.Content != "hello\n" {
			t.Errorf("%s notes: %+v", name, out)
		}
	}
}

func TestArchiveReadSingleCompressed(t *testing.T) {
	dir := t.TempDir()
	text := []byte("one\ntwo\nthree\n")
	files := map[string][]byte{
		"s.txt.bz2": bz2Fixture(t, "app.log.bz2"),
		"s.txt.zst": zstdBytes(t, text),
		"s.txt.xz":  xzBytes(t, text),
	}
	for name, data := range files {
		p := writeTemp(t, dir, name, data)
		out := readOne(t, ArchiveReadInput{Path: p})
		if !out.EOF || out.Entry != "" || !strings.Contains(out.Content, "\n") {
			t.Errorf("%s: %+v", name, out)
		}
		if name != "s.txt.bz2" && out.Content != string(text) {
			t.Errorf("%s content: %q", name, out.Content)
		}
		out = readOne(t, ArchiveReadInput{Path: p, TailLines: 1})
		if !strings.HasSuffix(out.Content, "three\n") && name != "s.txt.bz2" {
			t.Errorf("%s tail: %q", name, out.Content)
		}
		if _, _, err := logDeps().archiveRead(context.Background(), nil, ArchiveReadInput{Path: p, Entry: "x"}); err == nil {
			t.Errorf("%s: entry on a single file was accepted", name)
		}
		if _, _, err := logDeps().archiveList(context.Background(), nil, ArchiveListInput{Path: p}); err == nil {
			t.Errorf("%s: archive_list of a single file was accepted", name)
		}
	}
	// A single file is found by content when its name says nothing.
	out := readOne(t, ArchiveReadInput{Path: writeTemp(t, dir, "noext", xzBytes(t, text))})
	if out.Content != string(text) {
		t.Errorf("noext: %+v", out)
	}
	// max_decompressed_bytes cuts a compressed single file too.
	big := writeTemp(t, dir, "big.xz", xzBytes(t, bytes.Repeat([]byte("x"), 1<<20)))
	out = readOne(t, ArchiveReadInput{Path: big, MaxDecompressedBytes: 1000, MaxLines: 1})
	if out.EOF && len(out.Content) > 1000 {
		t.Errorf("not cut: %d bytes", len(out.Content))
	}
}

func TestArchiveExtensionContentMismatch(t *testing.T) {
	dir, tarData := compressedArchives(t)
	d := logDeps()
	for name, data := range map[string][]byte{
		"m1.tar.xz":  gzipBytes(t, tarData),
		"m2.tar.zst": xzBytes(t, tarData),
		"m3.tar.bz2": zstdBytes(t, tarData),
		"m4.tar.gz":  xzBytes(t, tarData),
		"m5.txz":     tarData,
	} {
		p := writeTemp(t, dir, name, data)
		if _, _, err := d.archiveList(context.Background(), nil, ArchiveListInput{Path: p}); err == nil {
			t.Errorf("%s: archive_list accepted a different content", name)
		}
		if _, _, err := d.archiveRead(context.Background(), nil, ArchiveReadInput{Path: p, Entry: "notes.txt"}); err == nil {
			t.Errorf("%s: archive_read accepted a different content", name)
		}
	}
	// A single file with the wrong name for its content is an error too.
	p := writeTemp(t, dir, "wrong.bz2", xzBytes(t, []byte("x\n")))
	if _, _, err := d.archiveRead(context.Background(), nil, ArchiveReadInput{Path: p}); err == nil {
		t.Error("wrong.bz2 holding xz was accepted")
	}
}

func TestArchiveCompressedCorrupt(t *testing.T) {
	dir, tarData := compressedArchives(t)
	for name, data := range map[string][]byte{
		"c1.tar.zst": zstdBytes(t, tarData),
		"c2.tar.xz":  xzBytes(t, tarData),
		"c3.tar.bz2": bz2Fixture(t, "sample.tar.bz2"),
	} {
		p := writeTemp(t, dir, name, data[:len(data)/2])
		_, out, err := logDeps().archiveList(context.Background(), nil, ArchiveListInput{Path: p})
		if err == nil && len(out.Warnings) == 0 && out.TotalEntries == 3 {
			t.Errorf("%s: a cut archive was listed as complete: %+v", name, out)
		}
	}
}
