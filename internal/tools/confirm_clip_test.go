package tools

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestClipMiddleKeepsBothEnds(t *testing.T) {
	if got := clipMiddle("short", 1000); got != "short" {
		t.Errorf("a short string was changed: %q", got)
	}
	long := `{"argv":["rm","` + strings.Repeat("a", 3000) + `","--no-preserve-root"]}`
	got := clipMiddle(long, 1000)
	if !strings.HasPrefix(got, `{"argv":["rm","`) || !strings.HasSuffix(got, `"--no-preserve-root"]}`) {
		t.Errorf("the start or the end was cut: %q", got)
	}
	if len(got) > 1000+len(" ... [9999 bytes omitted] ... ") {
		t.Errorf("clipped length %d is too long", len(got))
	}
	if !strings.Contains(got, "bytes omitted") {
		t.Errorf("the omission is not stated: %q", got)
	}
}

func TestClipMiddleNeverCutsACharacter(t *testing.T) {
	// 3-byte characters at every alignment of the cut points.
	for pad := range 4 {
		s := strings.Repeat("x", pad) + strings.Repeat("あいうえお", 400)
		got := clipMiddle(s, 1000)
		if !utf8.ValidString(got) {
			t.Fatalf("pad %d: invalid UTF-8 in %q", pad, got)
		}
		if !strings.HasSuffix(got, "お") {
			t.Errorf("pad %d: the end is lost", pad)
		}
	}
}
