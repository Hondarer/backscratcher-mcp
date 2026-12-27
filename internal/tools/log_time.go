package tools

import (
	"regexp"
	"strings"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// Names of the time formats of log_read_file; any other time_format is a Go time layout.
const (
	timeAuto    = "auto"
	timeRFC3339 = "rfc3339"
	timeISO     = "iso"
	timeSyslog  = "syslog"
	timeApache  = "apache"
)

// timeDetectLines is how many lines at the start of a file are searched for a time.
const timeDetectLines = 50

var (
	rfc3339LineRe = regexp.MustCompile(`^\d{4}-\d\d-\d\dT\d\d:\d\d:\d\d(?:[.,]\d{1,9})?(?:Z|[+-]\d\d:\d\d)`)
	isoLineRe     = regexp.MustCompile(`^\d{4}-\d\d-\d\d[ T]\d\d:\d\d:\d\d(?:[.,]\d{1,9})?`)
	syslogLineRe  = regexp.MustCompile(`^[A-Z][a-z]{2} [ \d]\d \d\d:\d\d:\d\d`)
	apacheLineRe  = regexp.MustCompile(`^\d\d/[A-Z][a-z]{2}/\d{4}:\d\d:\d\d:\d\d [+-]\d{4}`)
)

// autoTimeFormats are the formats auto tries, in this order.
var autoTimeFormats = []string{timeRFC3339, timeISO, timeApache, timeSyslog}

// checkTimeFormat validates the time_format argument: auto (also the empty value), a named format,
// or a Go time layout that can read what it writes.
func checkTimeFormat(format string) (string, error) {
	switch format {
	case "", timeAuto:
		return timeAuto, nil
	case timeRFC3339, timeISO, timeSyslog, timeApache:
		return format, nil
	}
	probe := time.Date(2026, 12, 15, 20, 38, 52, 0, time.UTC)
	if _, err := time.Parse(format, probe.Format(format)); err != nil || probe.Format(format) == format {
		return "", failure.Errorf(failure.Invalid, "unknown time_format %q (use auto, rfc3339, iso, syslog, apache or a Go time layout such as 2006-01-02 15:04:05)", format)
	}
	return format, nil
}

// skipLinePrefix drops the leading white space and brackets that precede the time of a log line.
func skipLinePrefix(line []byte) []byte {
	i := 0
	for i < len(line) && (line[i] == ' ' || line[i] == '\t' || line[i] == '[') {
		i++
	}
	return line[i:]
}

// parseLineTime reads the time at the start of line in one format. ref is the modification time of
// the file, which gives the year to a time without one: the year of ref, or the year before when that
// would be after ref. A time without a zone is in the local time zone.
func parseLineTime(format string, line []byte, ref time.Time) (time.Time, bool) {
	line = skipLinePrefix(line)
	switch format {
	case timeRFC3339:
		m := rfc3339LineRe.Find(line)
		if m == nil {
			return time.Time{}, false
		}
		t, err := time.Parse(time.RFC3339Nano, strings.Replace(string(m), ",", ".", 1))
		return t, err == nil
	case timeISO:
		m := isoLineRe.Find(line)
		if m == nil {
			return time.Time{}, false
		}
		s := strings.Replace(strings.Replace(string(m), ",", ".", 1), "T", " ", 1)
		t, err := time.ParseInLocation("2006-01-02 15:04:05.999999999", s, time.Local)
		return t, err == nil
	case timeApache:
		m := apacheLineRe.Find(line)
		if m == nil {
			return time.Time{}, false
		}
		t, err := time.Parse("02/Jan/2006:15:04:05 -0700", string(m))
		return t, err == nil
	case timeSyslog:
		m := syslogLineRe.Find(line)
		if m == nil {
			return time.Time{}, false
		}
		t, err := time.ParseInLocation("Jan _2 15:04:05", string(m), time.Local)
		if err != nil {
			return time.Time{}, false
		}
		return withYear(t, ref), true
	}
	return parseLayoutPrefix(format, line, ref)
}

// parseLayoutPrefix reads the time at the start of line with a Go time layout. The text may be a few
// bytes longer or shorter than the layout (fractions, zone names), so nearby lengths are tried.
func parseLayoutPrefix(layout string, line []byte, ref time.Time) (time.Time, bool) {
	n := len(layout)
	try := func(k int) (time.Time, bool) {
		if k <= 0 || k > len(line) {
			return time.Time{}, false
		}
		t, err := time.ParseInLocation(layout, string(line[:k]), time.Local)
		if err != nil {
			return time.Time{}, false
		}
		if t.Year() == 0 {
			t = withYear(t, ref)
		}
		return t, true
	}
	if t, ok := try(n); ok {
		return t, true
	}
	for k := n + 1; k <= n+8; k++ {
		if t, ok := try(k); ok {
			return t, true
		}
	}
	for k := n - 1; k >= max(n-4, 1); k-- {
		if t, ok := try(k); ok {
			return t, true
		}
	}
	return time.Time{}, false
}

// withYear gives a time that has no year the year of ref, or the year before when the result would be
// after ref.
func withYear(t, ref time.Time) time.Time {
	y := ref.Year()
	u := time.Date(y, t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	if u.After(ref) {
		u = time.Date(y-1, t.Month(), t.Day(), t.Hour(), t.Minute(), t.Second(), t.Nanosecond(), t.Location())
	}
	return u
}

// detectLineTime finds the first format that reads line: format only when it is not auto.
func detectLineTime(format string, line []byte, ref time.Time) (string, time.Time, bool) {
	if format != timeAuto {
		t, ok := parseLineTime(format, line, ref)
		return format, t, ok
	}
	for _, f := range autoTimeFormats {
		if t, ok := parseLineTime(f, line, ref); ok {
			return f, t, true
		}
	}
	return "", time.Time{}, false
}
