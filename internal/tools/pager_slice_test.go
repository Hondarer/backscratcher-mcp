package tools

import (
	"slices"
	"testing"
)

func TestPageSlice(t *testing.T) {
	items := []string{"aaaa", "bbbb", "cccc", "dddd", "eeee"}
	// Each item is 6 bytes of JSON plus the comma.
	page, trunc, next, reason := pageSlice(items, 0, 0, -1)
	if !slices.Equal(page, items) || trunc || reason != "" || next != 0 {
		t.Errorf("no limit: %v %v %d", page, trunc, next)
	}
	page, trunc, next, reason = pageSlice(items, 1, 2, -1)
	if !slices.Equal(page, items[1:3]) || !trunc || reason != "items" || next != 3 {
		t.Errorf("cap: %v %v %d", page, trunc, next)
	}
	page, trunc, next, reason = pageSlice(items, 0, 0, 15)
	if !slices.Equal(page, items[:2]) || !trunc || reason != "bytes" || next != 2 {
		t.Errorf("limit: %v %v %d", page, trunc, next)
	}
	// The first item is always taken, so a tiny limit still makes progress.
	page, _, next, reason = pageSlice(items, 2, 0, 1)
	if !slices.Equal(page, items[2:3]) || reason != "bytes" || next != 3 {
		t.Errorf("tiny limit: %v %d", page, next)
	}
	page, trunc, next, reason = pageSlice(items, 5, 0, 10)
	if page == nil || len(page) != 0 || trunc || reason != "" || next != 0 {
		t.Errorf("past the end: %#v %v %d", page, trunc, next)
	}
	page, _, _, _ = pageSlice[string](nil, 0, 0, 10)
	if page == nil {
		t.Error("page must be non-nil")
	}
}

func TestPageAtBothLimits(t *testing.T) {
	for n := 1; n <= 2; n++ {
		_, trunc, _, why := pageSlice([]string{"a", "b"}[:n], 0, 1, 4)
		if n == 1 && (trunc || why != "") || n == 2 && (!trunc || why != "items") {
			t.Fatal(n, trunc, why)
		}
	}
}
