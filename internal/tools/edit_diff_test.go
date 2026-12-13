package tools

import (
	"math/rand"
	"strings"
	"testing"
)

// applyOps rebuilds the old and new texts from an edit script.
func applyOps(ops []diffOp) (oldText, newText string) {
	var o, n strings.Builder
	for _, op := range ops {
		if op.kind != '+' {
			o.WriteString(op.line)
		}
		if op.kind != '-' {
			n.WriteString(op.line)
		}
	}
	return o.String(), n.String()
}

func TestDiffLinesReconstructs(t *testing.T) {
	rng := rand.New(rand.NewSource(1))
	for range 300 {
		var a, b []string
		for range rng.Intn(30) {
			a = append(a, string(rune('a'+rng.Intn(5)))+"\n")
		}
		for range rng.Intn(30) {
			b = append(b, string(rune('a'+rng.Intn(5)))+"\n")
		}
		gotOld, gotNew := applyOps(diffLines(a, b))
		if gotOld != strings.Join(a, "") || gotNew != strings.Join(b, "") {
			t.Fatalf("a=%q b=%q\nrebuilt old=%q new=%q", a, b, gotOld, gotNew)
		}
	}
}

func TestUnifiedDiff(t *testing.T) {
	before := "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight\nnine\nten\n"
	after := "one\ntwo\nTHREE\nfour\nfive\nsix\nseven\neight\nnine\nten\neleven\n"
	got := unifiedDiff("f.txt", before, after, -1)
	want := "--- f.txt\n+++ f.txt\n" +
		"@@ -1,6 +1,6 @@\n one\n two\n-three\n+THREE\n four\n five\n six\n" +
		"@@ -8,3 +8,4 @@\n eight\n nine\n ten\n+eleven\n"
	if got != want {
		t.Errorf("diff =\n%s\nwant\n%s", got, want)
	}
	if unifiedDiff("f", "same\n", "same\n", -1) != "" {
		t.Error("equal texts give a diff")
	}
}

func TestUnifiedDiffDeletionAndNoNewline(t *testing.T) {
	got := unifiedDiff("f", "a\nb\nc", "a\nc", -1)
	want := "--- f\n+++ f\n@@ -1,3 +1,2 @@\n a\n-b\n c\n\\ No newline at end of file\n"
	if got != want {
		t.Errorf("diff =\n%q\nwant\n%q", got, want)
	}
	// Deleting everything but one line keeps the header ranges valid.
	got = unifiedDiff("f", "x\n", "", -1)
	if !strings.Contains(got, "@@ -1 +0,0 @@\n-x\n") {
		t.Errorf("diff = %q", got)
	}
}

func TestUnifiedDiffTruncated(t *testing.T) {
	var a, b strings.Builder
	for i := range 200 {
		a.WriteString("line " + strings.Repeat("x", 20) + "\n")
		b.WriteString("line " + strings.Repeat("y", 20) + string(rune('a'+i%26)) + "\n")
	}
	got := unifiedDiff("f", a.String(), b.String(), 500)
	if len(got) > 500 || !strings.HasSuffix(got, editDiffTruncated) {
		t.Errorf("len %d, ends %q", len(got), got[max(0, len(got)-40):])
	}
	if !strings.Contains(got, "@@ ") {
		t.Errorf("the first hunk is lost: %q", got)
	}
}

func TestUnifiedDiffManyChangesFallsBack(t *testing.T) {
	var a, b strings.Builder
	for i := range editDiffMaxD * 2 {
		a.WriteString(strings.Repeat("a", 3) + string(rune('0'+i%10)) + "\n")
		b.WriteString(strings.Repeat("b", 3) + string(rune('0'+i%10)) + "\n")
	}
	ops := diffLines(splitKeepNewlines(a.String()), splitKeepNewlines(b.String()))
	o, n := applyOps(ops)
	if o != a.String() || n != b.String() {
		t.Error("fallback script does not rebuild the texts")
	}
}
