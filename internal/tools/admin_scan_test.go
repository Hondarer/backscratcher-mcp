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
	out, scanned, incomplete, err := scanLog(context.Background(), read, 2, 1000, regexp.MustCompile(`^m(2400|2450|10)$`))
	if err != nil || incomplete {
		t.Fatal(err, incomplete)
	}
	// The two newest matches, newest last; scanning stops once they are found.
	if len(out) != 2 || out[0].Message != "m2400" || out[1].Message != "m10" || scanned != 2401 {
		t.Errorf("out %v, scanned %d", out, scanned)
	}
	if fmt.Sprint(*cursors) != "[ 999 1999]" {
		t.Errorf("cursors %q", *cursors)
	}
	// Without grep, one page of lines entries.
	read, cursors = fakeLog(2500)
	out, scanned, _, _ = scanLog(context.Background(), read, 5, 5, nil)
	if len(out) != 5 || out[4].Message != "m0" || scanned != 5 || len(*cursors) != 1 {
		t.Errorf("without grep: %v, scanned %d, pages %d", out, scanned, len(*cursors))
	}
	// The end of the log ends the search.
	read, _ = fakeLog(1500)
	if out, scanned, _, _ = scanLog(context.Background(), read, 10, 1000, regexp.MustCompile(`none`)); len(out) != 0 || scanned != 1500 {
		t.Errorf("whole log: %v, scanned %d", out, scanned)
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
	out, scanned, incomplete, err := scanLog(ctx, read, 10, 2, regexp.MustCompile("hit"))
	if err != nil || !incomplete || len(out) != 1 || scanned != 2 {
		t.Errorf("out %v, scanned %d, incomplete %v, err %v", out, scanned, incomplete, err)
	}
}
