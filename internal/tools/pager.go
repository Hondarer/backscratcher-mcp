package tools

import "encoding/json"

// Item caps of the list and search tools: larger requests are lowered to them. They bound the time
// and memory of a scan; the output limit (see pager) bounds the result.
const (
	maxListEntries  = 10000 // fs_list max_entries
	maxGrepMatches  = 2000  // search_grep max_matches
	maxFindResults  = 10000 // search_find max_results
	maxManifestSize = 20000 // fs_manifest max_files
	maxGrepContext  = 50    // search_grep context, before and after
)

// countArg returns requested when positive, else def, lowered to limit.
func countArg(requested, def, limit int) int {
	return min(orDefaultInt(requested, def), limit)
}

// pager applies the item cap, the output limit and offset of the list and search tools (fs_list,
// search_grep, search_find, fs_manifest, reg_read). A scan feeds every item in order to take: the
// first offset items are skipped, and the result stops at the item that would exceed the cap or bring
// the items' JSON size over the output limit. The first item is always taken, so a single large item
// still makes progress. A scan restarts from the beginning for each call, so offset relies on the
// order of the scan, which is stable while the scanned tree does not change.
type pager struct {
	offset    int
	pos       int  // items consumed so far (skipped, taken or passed)
	max       int  // item cap (0 means no cap)
	limited   bool // the output limit applies
	left      int  // bytes left of the output limit (negative after a first item larger than it)
	taken     int
	truncated bool
}

// newPager returns a pager that skips offset items and takes at most items items (0: no cap) within
// limit bytes (negative: no limit).
func newPager(offset, items, limit int) *pager {
	return &pager{offset: max(offset, 0), max: items, limited: limit >= 0, left: limit}
}

// skipping reports whether the next item falls before offset, so that the scan can pass it without
// preparing it (see pass).
func (p *pager) skipping() bool { return p.pos < p.offset }

// pass consumes an item that is not output, such as a file that cannot be read, so that its position
// counts the same in every call.
func (p *pager) pass() { p.pos++ }

// take reports whether item belongs to the result, and whether the scan should stop because the
// result is complete (truncated is then set).
func (p *pager) take(item any) (include, stop bool) {
	if p.skipping() {
		p.pos++
		return false, false
	}
	if p.max > 0 && p.taken >= p.max {
		p.truncated = true
		return false, true
	}
	if p.limited {
		b, _ := json.Marshal(item)
		size := len(b) + 1 // with the separating comma
		if p.taken > 0 && size > p.left {
			p.truncated = true
			return false, true
		}
		p.left -= size
	}
	p.pos++
	p.taken++
	return true, false
}

// next returns the offset that continues the result, or 0 when it is complete.
func (p *pager) next() int {
	if !p.truncated {
		return 0
	}
	return p.pos
}

// pageSlice applies offset, the item cap (0: none) and the output limit (negative: none) to an
// already built list, for the listing tools that gather every item first. It returns a non-nil page,
// whether the result stopped before the end of items, and the offset that continues it (0 when complete).
func pageSlice[T any](items []T, offset, itemCap, limit int) (page []T, truncated bool, next int) {
	pg := newPager(offset, itemCap, limit)
	page = []T{}
	for _, it := range items {
		include, stop := pg.take(it)
		if include {
			page = append(page, it)
		}
		if stop {
			break
		}
	}
	return page, pg.truncated, pg.next()
}
