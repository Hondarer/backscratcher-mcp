package tools

import (
	"encoding/json"
	"strings"
	"testing"
)

// collect feeds items to a pager like a scan does and returns the taken items and the pager.
func collect(p *pager, items []string) []string {
	var got []string
	for _, it := range items {
		include, stop := p.take(it)
		if stop {
			break
		}
		if include {
			got = append(got, it)
		}
	}
	return got
}

func TestPagerPagesWithinLimit(t *testing.T) {
	items := make([]string, 50)
	for i := range items {
		items[i] = strings.Repeat(string(rune('a'+i%26)), 98) // 101 bytes with quotes and comma
	}
	var all []string
	offset := 0
	for range 20 {
		p := newPager(offset, 0, 1000)
		got := collect(p, items)
		size := 0
		for _, it := range got {
			b, _ := json.Marshal(it)
			size += len(b) + 1
		}
		if size > 1000 {
			t.Fatalf("offset %d: %d bytes over the limit", offset, size)
		}
		all = append(all, got...)
		if !p.truncated {
			if p.next() != 0 {
				t.Fatalf("complete result with next %d", p.next())
			}
			break
		}
		if p.next() != offset+len(got) {
			t.Fatalf("next %d, want %d", p.next(), offset+len(got))
		}
		offset = p.next()
	}
	if len(all) != len(items) {
		t.Fatalf("paged %d items, want %d", len(all), len(items))
	}
}

func TestPagerTakesOneLargeItem(t *testing.T) {
	p := newPager(0, 0, 10)
	if got := collect(p, []string{strings.Repeat("x", 100), "y"}); len(got) != 1 || !p.truncated || p.next() != 1 {
		t.Fatalf("got %d items, truncated %v, next %d", len(got), p.truncated, p.next())
	}
}

func TestPagerCapAndPass(t *testing.T) {
	p := newPager(1, 2, -1)
	var got []string
	for i, it := range []string{"a", "b", "c", "d", "e"} {
		if i == 2 { // an item that cannot be prepared still counts its position
			p.pass()
			continue
		}
		include, stop := p.take(it)
		if stop {
			break
		}
		if include {
			got = append(got, it)
		}
	}
	if strings.Join(got, "") != "bd" || !p.truncated || p.next() != 4 {
		t.Fatalf("got %q, truncated %v, next %d", got, p.truncated, p.next())
	}
}

func TestCountArg(t *testing.T) {
	for _, c := range []struct{ req, want int }{{0, 200}, {-1, 200}, {50, 50}, {1999, 1999}, {5000, 2000}} {
		if got := countArg(c.req, 200, 2000); got != c.want {
			t.Errorf("countArg(%d) = %d, want %d", c.req, got, c.want)
		}
	}
}
