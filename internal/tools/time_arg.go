package tools

import (
	"strconv"
	"strings"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// parseSince parses a relative duration ("30m", "2h", "1d") or timestamp.
func parseSince(s string) (time.Time, error) {
	s = strings.TrimSpace(s)
	if n, ok := strings.CutSuffix(s, "d"); ok {
		if days, err := strconv.Atoi(n); err == nil {
			return time.Now().Add(-time.Duration(days) * 24 * time.Hour), nil
		}
	}
	if dur, err := time.ParseDuration(s); err == nil {
		return time.Now().Add(-dur), nil
	}
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02 15:04", "2006-01-02"} {
		if t, err := time.ParseInLocation(layout, s, time.Local); err == nil {
			return t, nil
		}
	}
	return time.Time{}, failure.Errorf(failure.Invalid, "cannot parse time %q (use 30m, 2h, 1d or 2026-10-30 09:00)", s)
}
