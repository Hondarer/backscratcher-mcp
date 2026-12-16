package tools

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"testing"
	"time"
)

// fakeLog serves entries "m0" (newest) to "m<n-1>" (oldest) in pages, with the index as cursor.
func fakeLog(n int) (logPage, *[]string) {
	var cursors []string
	return func(_ context.Context, size int, cursor string) ([]LogEntry, string, error) {
		cursors = append(cursors, cursor)
		start := 0
		if cursor != "" {
			c, _ := strconv.Atoi(cursor)
			start = c + 1
		}
		var page []LogEntry
		last := ""
		for i := start; i < n && len(page) < size; i++ {
			page, last = append(page, LogEntry{Message: fmt.Sprintf("m%d", i)}), strconv.Itoa(i)
		}
		return page, last, nil
	}, &cursors
}

func TestScanLogPages(t *testing.T) {
	read, cursors := fakeLog(2500)
	res, err := scanLog(context.Background(), read, "", 2, 1000, regexp.MustCompile(`^m(2400|2450|10)$`), nil)
	if err != nil || res.Incomplete {
		t.Fatal(err, res.Incomplete)
	}
	out, scanned := res.Entries, res.Scanned
	// The two newest matches, newest last; scanning stops once they are found.
	if len(out) != 2 || out[0].Message != "m2400" || out[1].Message != "m10" || scanned != 2401 {
		t.Errorf("out %v, scanned %d", out, scanned)
	}
	if fmt.Sprint(*cursors) != "[ 999 1999]" {
		t.Errorf("cursors %q", *cursors)
	}
	// Without grep, one page of lines entries.
	read, cursors = fakeLog(2500)
	res, _ = scanLog(context.Background(), read, "", 5, 5, nil, nil)
	out, scanned = res.Entries, res.Scanned
	if len(out) != 5 || out[4].Message != "m0" || scanned != 5 || len(*cursors) != 1 {
		t.Errorf("without grep: %v, scanned %d, pages %d", out, scanned, len(*cursors))
	}
	// The end of the log ends the search.
	read, _ = fakeLog(1500)
	if res, _ = scanLog(context.Background(), read, "", 10, 1000, regexp.MustCompile(`none`), nil); len(res.Entries) != 0 || res.Scanned != 1500 || res.More {
		t.Errorf("whole log: %+v", res)
	}
}

// When the time runs out, the matches so far come back with incomplete.
func TestScanLogTimeout(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	pages := 0
	read := func(ctx context.Context, size int, cursor string) ([]LogEntry, string, error) {
		if pages++; pages > 1 {
			<-ctx.Done()
			return nil, "", ctx.Err()
		}
		return []LogEntry{{Message: "hit"}, {Message: "miss"}}, "1", nil
	}
	res, err := scanLog(ctx, read, "", 10, 2, regexp.MustCompile("hit"), nil)
	if err != nil || !res.Incomplete || len(res.Entries) != 1 || res.Scanned != 2 || !res.More {
		t.Errorf("%+v, err %v", res, err)
	}
}

// A start cursor continues below that entry, and More tells whether older entries remain.
func TestScanLogStartAndMore(t *testing.T) {
	read, _ := fakeLog(10)
	res, err := scanLog(context.Background(), read, "3", 4, 4, nil, nil)
	if err != nil || len(res.Entries) != 4 || res.Entries[3].Message != "m4" || res.Entries[0].Message != "m7" || !res.More {
		t.Fatalf("%+v, %v", res, err)
	}
	// The last page is short: nothing older remains.
	res, _ = scanLog(context.Background(), read, "7", 4, 4, nil, nil)
	if len(res.Entries) != 2 || res.More {
		t.Errorf("last page: %+v", res)
	}
	// A match found before the end of a page leaves the rest of the page older.
	res, _ = scanLog(context.Background(), read, "", 1, 10, regexp.MustCompile(`^m2$`), nil)
	if len(res.Entries) != 1 || !res.More {
		t.Errorf("match inside a page: %+v", res)
	}
}
