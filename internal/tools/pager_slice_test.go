package tools

import (
	"slices"
	"testing"
)

func TestPageSlice(t *testing.T) {
	items := []string{"aaaa", "bbbb", "cccc", "dddd", "eeee"}
	// Each item is 6 bytes of JSON plus the comma.
	page, trunc, next := pageSlice(items, 0, 0, -1)
	if !slices.Equal(page, items) || trunc || next != 0 {
		t.Errorf("no limit: %v %v %d", page, trunc, next)
	}
	page, trunc, next = pageSlice(items, 1, 2, -1)
	if !slices.Equal(page, items[1:3]) || !trunc || next != 3 {
		t.Errorf("cap: %v %v %d", page, trunc, next)
	}
	page, trunc, next = pageSlice(items, 0, 0, 15)
	if !slices.Equal(page, items[:2]) || !trunc || next != 2 {
		t.Errorf("limit: %v %v %d", page, trunc, next)
	}
	// The first item is always taken, so a tiny limit still makes progress.
	page, _, next = pageSlice(items, 2, 0, 1)
	if !slices.Equal(page, items[2:3]) || next != 3 {
		t.Errorf("tiny limit: %v %d", page, next)
	}
	page, trunc, next = pageSlice(items, 5, 0, 10)
	if page == nil || len(page) != 0 || trunc || next != 0 {
		t.Errorf("past the end: %#v %v %d", page, trunc, next)
	}
	page, _, _ = pageSlice[string](nil, 0, 0, 10)
	if page == nil {
		t.Error("page must be non-nil")
	}
}
