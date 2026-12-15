package tools

import (
	"bytes"
	"compress/gzip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func logDeps() *Deps {
	return &Deps{Cfg: config.Default(), Policy: policy.Unrestricted()}
}

func gzipBytes(t *testing.T, data []byte) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	zw.Write(data)
	zw.Close()
	return buf.Bytes()
}

func matchLines(ms []LogMatch) string {
	var parts []string
	for _, m := range ms {
		parts = append(parts, fmt.Sprintf("%s:%d:%s", filepath.Base(m.Path), m.Line, m.Text))
	}
	return strings.Join(parts, ",")
}

func TestLogReadFileGrepContextAndGz(t *testing.T) {
	dir := t.TempDir()
	writeTemp(t, dir, "app.log", []byte("a\nERROR one\nb\nc\nINFO\n"))
	writeTemp(t, dir, "app.log.1.gz", gzipBytes(t, []byte("old\nerror two\nlast\n")))
	d := logDeps()

	_, out, err := d.logReadFile(context.Background(), nil, LogReadFileInput{Path: filepath.Join(dir, "app.log"), Grep: "error", Before: 1, After: 1})
	if err != nil {
		t.Fatal(err)
	}
	if got := matchLines(out.Matches); got != "app.log:2:ERROR one" || len(out.Matches[0].Before) != 1 || out.Matches[0].Before[0] != "a" || out.Matches[0].After[0] != "b" || out.FilesScanned != 1 {
		t.Errorf("%+v", out)
	}

	// Case-sensitive: the capitalized word does not match.
	_, out, _ = d.logReadFile(context.Background(), nil, LogReadFileInput{Path: filepath.Join(dir, "app.log"), Grep: "error", CaseSensitive: true})
	if len(out.Matches) != 0 {
		t.Errorf("case_sensitive: %+v", out.Matches)
	}

	// A glob reads the gzip file by content, whatever its name.
	_, out, err = d.logReadFile(context.Background(), nil, LogReadFileInput{Path: filepath.Join(dir, "app.log*"), Grep: "error"})
	if err != nil || out.FilesScanned != 2 || len(out.Matches) != 2 {
		t.Fatalf("%+v %v", out, err)
	}

	// invert_match
	_, out, _ = d.logReadFile(context.Background(), nil, LogReadFileInput{Path: filepath.Join(dir, "app.log"), Grep: "error|info", InvertMatch: true})
	if got := matchLines(out.Matches); got != "app.log:1:a,app.log:3:b,app.log:4:c" {
		t.Errorf("invert: %s", got)
	}
}

func TestLogReadFileGlobOrderOldestFirst(t *testing.T) {
	dir := t.TempDir()
	now := time.Now()
	for i, name := range []string{"x.log.3", "x.log.2", "x.log.1", "x.log"} {
		p := writeTemp(t, dir, name, []byte(name+"\n"))
		os.Chtimes(p, now, now.Add(time.Duration(i)*time.Hour))
	}
	_, out, err := logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Path: filepath.Join(dir, "x.log*")})
	if err != nil {
		t.Fatal(err)
	}
	if got := matchLines(out.Matches); got != "x.log.3:1:x.log.3,x.log.2:1:x.log.2,x.log.1:1:x.log.1,x.log:1:x.log" {
		t.Errorf("order: %s", got)
	}
	// paths keeps the given order and drops duplicates.
	_, out, _ = logDeps().logReadFile(context.Background(), nil, LogReadFileInput{
		Paths: []string{filepath.Join(dir, "x.log"), filepath.Join(dir, "x.log.2"), filepath.Join(dir, "x.log")}})
	if got := matchLines(out.Matches); got != "x.log:1:x.log,x.log.2:1:x.log.2" {
		t.Errorf("paths: %s", got)
	}
}

func TestLogReadFileTail(t *testing.T) {
	dir := t.TempDir()
	var sb strings.Builder
	for i := 1; i <= 100; i++ {
		fmt.Fprintf(&sb, "line %d%s\n", i, map[bool]string{true: " mark"}[i%10 == 0])
	}
	p := writeTemp(t, dir, "t.log", []byte(sb.String()))
	writeTemp(t, dir, "t.log.gz", gzipBytes(t, []byte(sb.String())))
	d := logDeps()
	_, out, _ := d.logReadFile(context.Background(), nil, LogReadFileInput{Path: p, TailLines: 3})
	if got := matchLines(out.Matches); got != "t.log:98:line 98,t.log:99:line 99,t.log:100:line 100 mark" {
		t.Errorf("tail: %s", got)
	}
	_, out, _ = d.logReadFile(context.Background(), nil, LogReadFileInput{Path: p + ".gz", TailLines: 25, Grep: "mark"})
	if got := matchLines(out.Matches); got != "t.log.gz:80:line 80 mark,t.log.gz:90:line 90 mark,t.log.gz:100:line 100 mark" {
		t.Errorf("tail+grep gz: %s", got)
	}
	// Tail is per file.
	_, out, _ = d.logReadFile(context.Background(), nil, LogReadFileInput{Path: filepath.Join(dir, "t.log*"), TailLines: 1})
	if len(out.Matches) != 2 {
		t.Errorf("per-file tail: %s", matchLines(out.Matches))
	}
}

func TestLogReadFilePaging(t *testing.T) {
	dir := t.TempDir()
	var sb strings.Builder
	for i := 1; i <= 10; i++ {
		fmt.Fprintf(&sb, "hit %d\n", i)
	}
	p := writeTemp(t, dir, "p.log", []byte(sb.String()))
	d := logDeps()
	var all []string
	off := 0
	for range 10 {
		_, out, err := d.logReadFile(context.Background(), nil, LogReadFileInput{Path: p, Grep: "hit", MaxMatches: 3, Offset: off})
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range out.Matches {
			all = append(all, m.Text)
		}
		if !out.Truncated {
			break
		}
		off = out.NextOffset
	}
	if len(all) != 10 || all[0] != "hit 1" || all[9] != "hit 10" {
		t.Errorf("paged: %v", all)
	}
}

func TestLogReadFileMaxOutput(t *testing.T) {
	dir := t.TempDir()
	p := writeTemp(t, dir, "o.log", []byte(strings.Repeat(strings.Repeat("x", 100)+"\n", 5000)))
	d := logDeps()
	d.Cfg.MaxOutputBytes = 2048
	_, out, err := d.logReadFile(context.Background(), nil, LogReadFileInput{Path: p, MaxMatches: 2000})
	if err != nil || !out.Truncated || out.NextOffset == 0 || len(out.Matches) > 25 {
		t.Errorf("%d matches, truncated %v, next %d, %v", len(out.Matches), out.Truncated, out.NextOffset, err)
	}
}

func TestLogReadFileLineClip(t *testing.T) {
	dir := t.TempDir()
	p := writeTemp(t, dir, "l.log", []byte(strings.Repeat("y", 900)+"\n"))
	_, out, _ := logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Path: p})
	if len(out.Matches[0].Text) != 500 {
		t.Errorf("default clip = %d", len(out.Matches[0].Text))
	}
	_, out, _ = logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Path: p, MaxLineBytes: 100})
	if len(out.Matches[0].Text) != 100 {
		t.Errorf("max_line_bytes clip = %d", len(out.Matches[0].Text))
	}
}

func TestLogReadFileEncoding(t *testing.T) {
	dir := t.TempDir()
	p := writeTemp(t, dir, "s.log", []byte{0x93, 0xfa, 0x96, 0x7b, 0x8c, 0xea, '\n'})
	_, out, err := logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Path: p, Charset: "shift_jis", Grep: "日本"})
	if err != nil || len(out.Matches) != 1 || out.Matches[0].Text != "日本語" || out.Matches[0].Charset == "" {
		t.Errorf("%+v %v", out, err)
	}
}

func TestLogReadFileGzipBombCapped(t *testing.T) {
	if testing.Short() {
		t.Skip("decompresses 256 MiB")
	}
	dir := t.TempDir()
	// 300 MiB of zeros-free text compresses to a few hundred KiB.
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, gzip.BestSpeed)
	chunk := []byte(strings.Repeat("a", 1023) + "\n")
	for range 300 * 1024 {
		zw.Write(chunk)
	}
	zw.Close()
	p := writeTemp(t, dir, "bomb.log.gz", buf.Bytes())
	_, out, err := logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Path: p, Grep: "nomatch"})
	if err != nil || len(out.Warnings) != 1 || !strings.Contains(out.Warnings[0], "256 MiB") {
		t.Errorf("%+v %v", out, err)
	}
	_, out, _ = logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Path: p, TailLines: 2})
	if len(out.Matches) != 0 || out.Skipped != 1 {
		t.Errorf("tail of a cut stream must not be returned: %+v", out)
	}
}

func TestLogReadFileCorruptAndBinary(t *testing.T) {
	dir := t.TempDir()
	good := writeTemp(t, dir, "a.log", []byte("hit\n"))
	bad := writeTemp(t, dir, "b.log", append([]byte{0x1f, 0x8b, 8, 0}, bytes.Repeat([]byte{0xff}, 40)...))
	bin := writeTemp(t, dir, "c.log", []byte("\x7fELF\x02\x01\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x03\x00"))
	_, out, err := logDeps().logReadFile(context.Background(), nil, LogReadFileInput{Paths: []string{bad, bin, good}, Grep: "hit"})
	if err != nil || out.Skipped != 2 || len(out.Warnings) != 2 || len(out.Matches) != 1 || out.FilesScanned != 1 {
		t.Errorf("%+v %v", out, err)
	}
}

func TestLogReadFileErrors(t *testing.T) {
	dir := t.TempDir()
	p := writeTemp(t, dir, "a.log", []byte("x\n"))
	d := logDeps()
	for name, in := range map[string]LogReadFileInput{
		"no path":         {},
		"bad regex":       {Path: p, Grep: "("},
		"invert no grep":  {Path: p, InvertMatch: true},
		"no glob match":   {Path: filepath.Join(dir, "*.nothing")},
		"missing":         {Path: filepath.Join(dir, "missing.log")},
		"negative tail":   {Path: p, TailLines: -1},
		"bad charset":     {Path: p, Charset: "nope"},
		"directory":       {Path: dir},
		"directory paths": {Paths: []string{dir}},
	} {
		if _, _, err := d.logReadFile(context.Background(), nil, in); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestLogReadFileCancelled(t *testing.T) {
	dir := t.TempDir()
	p := writeTemp(t, dir, "c.log", []byte(strings.Repeat("line\n", 100000)))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := logDeps().logReadFile(ctx, nil, LogReadFileInput{Path: p, Grep: "zzz"}); err == nil {
		t.Error("cancelled call returned no error")
	}
}

func TestLogReadFilePolicyChecksExpandedFiles(t *testing.T) {
	base := t.TempDir()
	allowed := filepath.Join(base, "allowed")
	secret := filepath.Join(base, "secret")
	os.MkdirAll(allowed, 0o755)
	os.MkdirAll(secret, 0o755)
	writeTemp(t, allowed, "ok.log", []byte("ok\n"))
	writeTemp(t, secret, "s.log", []byte("TOP-SECRET\n"))
	if err := os.Symlink(filepath.Join(secret, "s.log"), filepath.Join(allowed, "link.log")); err != nil {
		t.Skipf("symlinks: %v", err)
	}
	pol, err := policy.New(policy.Options{AllowReadPaths: []string{allowed}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Cfg: config.Default(), Policy: pol}

	// PathArgs of a glob is its base directory, which is inside the allowed root.
	in := LogReadFileInput{Path: filepath.Join(allowed, "*.log")}
	if r, _ := in.PathArgs(); len(r) != 1 || r[0] != allowed {
		t.Fatalf("PathArgs = %v", r)
	}
	if err := d.checkPolicy(in); err != nil {
		t.Fatalf("base directory refused: %v", err)
	}
	// ... but the link in it leads out, so reading the expanded files is refused.
	if _, _, err := d.logReadFile(context.Background(), nil, in); err == nil {
		t.Error("a symlink leading out of the allowed root was read through a glob")
	}
	// A path outside is refused up front.
	if err := d.checkPolicy(LogReadFileInput{Paths: []string{filepath.Join(secret, "s.log")}}); err == nil {
		t.Error("path outside the allowed root accepted")
	}
}

func TestGlobBase(t *testing.T) {
	for in, want := range map[string]string{
		"/var/log/app*.log":  "/var/log",
		"/var/log/*/x.log":   "/var/log",
		"/var/log/app.log":   "/var/log/app.log",
		"*.log":              ".",
		"logs/app[0-9].log":  "logs",
		"/*.log":             "/",
		"/var/l*/sys/x.log":  "/var",
		"/var/log/ap?.log.1": "/var/log",
	} {
		if got := globBase(in); filepath.ToSlash(got) != want {
			t.Errorf("globBase(%q) = %q, want %q", in, got, want)
		}
	}
}
