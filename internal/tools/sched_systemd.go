package tools

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"
)

// timerEntry is one line of systemctl list-timers.
type timerEntry struct {
	unit     string // the timer
	activate string // the unit it starts
	next     string
	last     string
}

// parseTimersJSON reads systemctl list-timers --output=json (systemd 248 and later).
func parseTimersJSON(data string) ([]timerEntry, error) {
	var raw []struct {
		Next      *int64 `json:"next"`
		Last      *int64 `json:"last"`
		Unit      string `json:"unit"`
		Activates string `json:"activates"`
	}
	if err := json.Unmarshal([]byte(data), &raw); err != nil {
		return nil, err
	}
	at := func(us *int64) string {
		if us == nil || *us <= 0 {
			return ""
		}
		return time.UnixMicro(*us).Format(time.RFC3339)
	}
	var out []timerEntry
	for _, r := range raw {
		if r.Unit != "" {
			out = append(out, timerEntry{unit: r.Unit, activate: r.Activates, next: at(r.Next), last: at(r.Last)})
		}
	}
	return out, nil
}

var timerDateRe = regexp.MustCompile(`\d{4}-\d\d-\d\d \d\d:\d\d:\d\d( \S+)?`)

// parseTimersTable reads the table of systemctl list-timers --all. Columns are cut at the
// positions of the header words, because a time contains spaces.
func parseTimersTable(data string) []timerEntry {
	lines := strings.Split(strings.ReplaceAll(data, "\r", ""), "\n")
	var out []timerEntry
	cols := map[string]int{}
	for _, line := range lines {
		if strings.HasPrefix(line, "NEXT") && strings.Contains(line, "UNIT") {
			for _, name := range []string{"NEXT", "LEFT", "LAST", "PASSED", "UNIT", "ACTIVATES"} {
				cols[name] = strings.Index(line, name)
			}
			continue
		}
		if len(cols) == 0 || strings.TrimSpace(line) == "" {
			continue
		}
		cut := func(from, to string) string {
			a := cols[from]
			if a < 0 || a >= len(line) {
				return ""
			}
			b := len(line)
			if to != "" && cols[to] >= 0 && cols[to] < b {
				b = cols[to]
			}
			return strings.TrimSpace(line[a:b])
		}
		unit := cut("UNIT", "ACTIVATES")
		if !strings.HasSuffix(unit, ".timer") {
			continue
		}
		out = append(out, timerEntry{unit: unit, activate: cut("ACTIVATES", ""), next: timerTime(cut("NEXT", "LEFT")), last: timerTime(cut("LAST", "PASSED"))})
	}
	return out
}

// timerTime turns the date of the table ("Mon 2026-12-15 23:00:00 JST") into RFC 3339 when its zone
// is the local one, else into the date and zone as written. n/a gives "".
func timerTime(s string) string {
	m := timerDateRe.FindString(s)
	if m == "" {
		return ""
	}
	if t, err := time.ParseInLocation("2006-01-02 15:04:05", m[:19], time.Local); err == nil {
		if abbr, _ := t.Zone(); strings.TrimSpace(m[19:]) == abbr || m[19:] == "" {
			return t.Format(time.RFC3339)
		}
	}
	return m
}

// parseShowBlocks reads the output of systemctl show for several units: blocks of Key=Value lines
// separated by blank lines, keyed by Id.
func parseShowBlocks(data string) map[string]map[string]string {
	out := map[string]map[string]string{}
	cur := map[string]string{}
	flush := func() {
		if id := cur["Id"]; id != "" {
			out[id] = cur
		}
		cur = map[string]string{}
	}
	for _, line := range strings.Split(strings.ReplaceAll(data, "\r", ""), "\n") {
		if strings.TrimSpace(line) == "" {
			flush()
			continue
		}
		if k, v, ok := strings.Cut(line, "="); ok {
			cur[k] = v
		}
	}
	flush()
	return out
}

var timerSpecRe = regexp.MustCompile(`(On[A-Za-z]+)=([^;}]*?)\s*[;}]`)

// timerSchedule turns the TimersCalendar and TimersMonotonic properties into "OnCalendar=..., OnBootSec=...".
func timerSchedule(props map[string]string) string {
	var parts []string
	for _, key := range []string{"TimersCalendar", "TimersMonotonic"} {
		for _, m := range timerSpecRe.FindAllStringSubmatch(props[key], -1) {
			parts = append(parts, m[1]+"="+m[2])
		}
	}
	return strings.Join(parts, ", ")
}

var execArgvRe = regexp.MustCompile(`argv\[\]=([^;}]*?)\s*[;}]`)

// serviceResult builds last_result from the Result and ExecMainStatus of a service, and the command
// from the first ExecStart.
func serviceResult(props map[string]string) (result, command string) {
	result = props["Result"]
	if st := props["ExecMainStatus"]; result != "" && st != "" && st != "0" {
		result += " (exit status " + st + ")"
	}
	if m := execArgvRe.FindStringSubmatch(props["ExecStart"]); m != nil {
		command = m[1]
	}
	return result, command
}
