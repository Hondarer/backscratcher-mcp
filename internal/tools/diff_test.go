package tools

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeTemp(t *testing.T, dir, name string, data []byte) string {
	t.Helper()
	p := filepath.Join(dir, name)
	if err := os.WriteFile(p, data, 0o644); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestFsDiffUnified(t *testing.T) {
	dir := t.TempDir()
	a := writeTemp(t, dir, "a.txt", []byte("one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\n"))
	b := writeTemp(t, dir, "b.txt", []byte("one\ntwo\nTHREE\nfour\nfive\nsix\nseven\neight\nnine\nten\neleven\n"))
	_, out, err := searchDeps().fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: b, ContextLines: new(1)})
	if err != nil {
		t.Fatal(err)
	}
	want := "--- " + a + "\n+++ " + b + "\n" +
		"@@ -2,3 +2,3 @@\n two\n-three\n+THREE\n four\n" +
		"@@ -10 +10,2 @@\n ten\n+eleven\n"
	if out.Identical || out.Hunks != 2 || out.Diff != want || out.Truncated {
		t.Errorf("%+v\nwant diff:\n%s", out, want)
	}
}

func TestFsDiffIdenticalAndWhitespace(t *testing.T) {
	dir := t.TempDir()
	a := writeTemp(t, dir, "a.txt", []byte("x  y\r\nz\r\n"))
	b := writeTemp(t, dir, "b.txt", []byte("x y\nz\n"))
	d := searchDeps()
	_, out, err := d.fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: b})
	if err != nil || out.Identical || out.Hunks != 1 {
		t.Fatalf("%+v %v", out, err)
	}
	_, out, err = d.fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: b, IgnoreWhitespace: true})
	if err != nil || !out.Identical || out.Diff != "" || out.Hunks != 0 {
		t.Fatalf("ignore_whitespace: %+v %v", out, err)
	}
	_, out, err = d.fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: a})
	if err != nil || !out.Identical {
		t.Fatalf("same file: %+v %v", out, err)
	}
}

func TestFsDiffNoNewlineAtEnd(t *testing.T) {
	dir := t.TempDir()
	a := writeTemp(t, dir, "a.txt", []byte("a\nb"))
	b := writeTemp(t, dir, "b.txt", []byte("a\nb\n"))
	_, out, err := searchDeps().fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: b})
	if err != nil || out.Identical {
		t.Fatalf("%+v %v", out, err)
	}
	if !strings.Contains(out.Diff, "-b\n\\ No newline at end of file\n+b\n") {
		t.Errorf("diff:\n%s", out.Diff)
	}
}

func TestFsDiffEncodings(t *testing.T) {
	dir := t.TempDir()
	// charset applies to both files: the same text in Shift_JIS and in UTF-8 differs when both are read
	// as Shift_JIS.
	sjis := []byte{0x93, 0xfa, 0x96, 0x7b, 0x8c, 0xea, '\n'}
	a := writeTemp(t, dir, "sjis.txt", sjis)
	b := writeTemp(t, dir, "utf8.txt", []byte("日本語\n"))
	_, out, err := searchDeps().fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: b, Charset: "shift_jis"})
	if err != nil || out.Identical || !strings.Contains(out.Diff, "-日本語\n") {
		t.Fatalf("shift_jis against UTF-8, both read as shift_jis: %+v %v", out, err)
	}
	c := writeTemp(t, dir, "utf16.txt", append([]byte{0xff, 0xfe}, []byte{'a', 0, '\n', 0}...))
	d := writeTemp(t, dir, "ascii.txt", []byte("a\n"))
	_, out, err = searchDeps().fsDiff(context.Background(), nil, FsDiffInput{PathA: c, PathB: d})
	if err != nil || !out.Identical {
		t.Errorf("UTF-16 BOM vs ASCII: %+v %v", out, err)
	}
}

func TestFsDiffRefusals(t *testing.T) {
	dir := t.TempDir()
	a := writeTemp(t, dir, "a.txt", []byte("a\n"))
	bin := writeTemp(t, dir, "bin", []byte("\x7fELF\x02\x01\x01\x00\x00\x00\x00\x00\x00\x00\x00\x00\x03\x00"))
	d := searchDeps()
	for name, in := range map[string]FsDiffInput{
		"directory": {PathA: a, PathB: dir},
		"binary":    {PathA: a, PathB: bin},
		"missing":   {PathA: a, PathB: filepath.Join(dir, "none")},
		"no path":   {PathA: a},
		"negative":  {PathA: a, PathB: a, ContextLines: new(-1)},
		"charset":   {PathA: a, PathB: a, Charset: "nope"},
	} {
		if _, _, err := d.fsDiff(context.Background(), nil, in); err == nil {
			t.Errorf("%s: no error", name)
		}
	}
}

func TestFsDiffTooLarge(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "big")
	f, _ := os.Create(p)
	f.Truncate(maxDiffFileBytes + 1)
	f.Close()
	a := writeTemp(t, dir, "a", []byte("a\n"))
	if _, _, err := searchDeps().fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: p}); err == nil || !strings.Contains(err.Error(), "too large") {
		t.Errorf("err = %v", err)
	}
}

func TestFsDiffTruncates(t *testing.T) {
	dir := t.TempDir()
	var sa, sb strings.Builder
	for i := range 2000 {
		fmt.Fprintf(&sa, "line %d\n", i)
		if i%100 == 50 {
			fmt.Fprintf(&sb, "changed %d\n", i)
		} else {
			fmt.Fprintf(&sb, "line %d\n", i)
		}
	}
	a := writeTemp(t, dir, "a", []byte(sa.String()))
	b := writeTemp(t, dir, "b", []byte(sb.String()))
	_, out, err := searchDeps().fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: b, MaxBytes: 700})
	if err != nil {
		t.Fatal(err)
	}
	if !out.Truncated || out.Hunks < 1 || out.Hunks >= 20 || len(out.Diff) > 700 || !strings.HasSuffix(out.Diff, "\n") {
		t.Errorf("hunks %d, truncated %v, len %d", out.Hunks, out.Truncated, len(out.Diff))
	}
	_, out, _ = searchDeps().fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: b})
	if out.Truncated || out.Hunks != 20 {
		t.Errorf("full diff: hunks %d, truncated %v", out.Hunks, out.Truncated)
	}
	// A max_bytes above the output limit is an error; the limit itself and 0 are accepted.
	limit := searchDeps().Cfg.MaxOutputBytes
	_, _, err = searchDeps().fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: b, MaxBytes: limit + 1})
	if want := fmt.Sprintf("max_bytes must be at most %d (--max-output): %d", limit, limit+1); err == nil || err.Error() != want {
		t.Errorf("max_bytes above the limit: %v, want %q", err, want)
	}
	if _, _, err = searchDeps().fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: b, MaxBytes: -1}); err == nil || err.Error() != "max_bytes must not be negative: -1" {
		t.Errorf("negative max_bytes: %v", err)
	}
	if _, _, err = searchDeps().fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: b, MaxBytes: limit}); err != nil {
		t.Errorf("max_bytes at the limit: %v", err)
	}
}

func TestFsDiffCancelled(t *testing.T) {
	dir := t.TempDir()
	a := writeTemp(t, dir, "a", []byte("a\n"))
	b := writeTemp(t, dir, "b", []byte("b\n"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := searchDeps().fsDiff(ctx, nil, FsDiffInput{PathA: a, PathB: b}); err == nil {
		t.Error("cancelled call returned no error")
	}
}

// The diff algorithm must produce a correct script: applying it to a gives b.
func TestDiffBlocksApply(t *testing.T) {
	cases := [][2]string{
		{"", "a b c"}, {"a b c", ""}, {"a b c", "a b c"}, {"a b c d", "b c d e"},
		{"a b c a b b a", "c b a b a c"}, {"x y z", "p q r"}, {"a a a a", "a a"},
	}
	for _, c := range cases {
		a, b := strings.Fields(c[0]), strings.Fields(c[1])
		blocks, exact := diffBlocks(context.Background(), a, b)
		if !exact {
			t.Errorf("%q: inexact", c)
		}
		var got []string
		ai := 0
		for _, bl := range blocks {
			got = append(got, a[ai:bl.aStart]...)
			got = append(got, b[bl.bStart:bl.bEnd]...)
			ai = bl.aEnd
		}
		got = append(got, a[ai:]...)
		if strings.Join(got, " ") != c[1] {
			t.Errorf("%q: applied script gives %q", c, got)
		}
	}
}

func TestDiffBlocksTooDifferent(t *testing.T) {
	var a, b []string
	for i := range 3000 {
		a = append(a, fmt.Sprint("a", i))
		b = append(b, fmt.Sprint("b", i))
	}
	blocks, exact := diffBlocks(context.Background(), a, b)
	if exact || len(blocks) != 1 || blocks[0] != (diffBlock{0, 3000, 0, 3000}) {
		t.Errorf("exact %v blocks %v", exact, blocks)
	}
}

func TestFsDiffPathArgs(t *testing.T) {
	r, w := FsDiffInput{PathA: "a", PathB: "b"}.PathArgs()
	if len(r) != 2 || r[0] != "a" || r[1] != "b" || w != nil {
		t.Errorf("%v %v", r, w)
	}
}

// A max_bytes too small for a changed line returns the file names only, and no hunk is counted.
func TestFsDiffHunkThatDoesNotFit(t *testing.T) {
	dir := t.TempDir()
	a := writeTemp(t, dir, "a", []byte("old\n"))
	b := writeTemp(t, dir, "b", []byte("new\n"))
	names := "--- " + a + "\n+++ " + b + "\n"
	for _, tc := range []struct {
		max   int
		diff  string
		hunks int
	}{
		{1, names, 0},
		{len(names), names, 0},
		{len(names) + len("@@ -1 +1 @@\n"), names, 0},
		{len(names) + len("@@ -1 +1 @@\n-old\n"), names + "@@ -1 +1 @@\n-old\n", 1},
	} {
		_, out, err := searchDeps().fsDiff(context.Background(), nil, FsDiffInput{PathA: a, PathB: b, MaxBytes: tc.max})
		if err != nil || out.Diff != tc.diff || out.Hunks != tc.hunks || !out.Truncated || out.Identical {
			t.Errorf("max_bytes %d: %+v (%v), want %d hunks and\n%s", tc.max, out, err, tc.hunks, tc.diff)
		}
	}
}
