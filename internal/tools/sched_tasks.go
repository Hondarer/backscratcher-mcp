package tools

import (
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
)

// schtasksArgs is the command that lists the tasks of all folders.
var schtasksArgs = []string{"schtasks", "/query", "/fo", "csv", "/v"}

// Column positions of schtasks /query /fo csv /v. The header text depends on the display language,
// the order does not.
const (
	schtasksName     = 1
	schtasksNextRun  = 2
	schtasksLastRun  = 5
	schtasksResult   = 6
	schtasksCommand  = 8
	schtasksState    = 11
	schtasksRunAs    = 14
	schtasksSchedule = 17
	schtasksTypeCol  = 18
	schtasksColumns  = 19
)

// parseSchtasks reads the CSV of schtasks /query /fo csv /v. A task with several triggers or
// actions has more than one row; a row without a task name continues the one before it. A folder
// repeats the header row, which is skipped.
func parseSchtasks(data string) ([]SchedJob, error) {
	r := csv.NewReader(strings.NewReader(strings.TrimPrefix(data, "\ufeff")))
	r.FieldsPerRecord = -1
	r.LazyQuotes = true
	rows, err := r.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("schtasks output: %w", err)
	}
	if len(rows) == 0 {
		return nil, nil
	}
	header := rows[0]
	var jobs []SchedJob
	for _, row := range rows[1:] {
		if len(row) < schtasksColumns || strings.Join(row, ",") == strings.Join(header, ",") {
			continue
		}
		name, cmd, sched := row[schtasksName], row[schtasksCommand], row[schtasksSchedule]
		if name == "" && len(jobs) > 0 {
			j := &jobs[len(jobs)-1]
			if cmd != "" && !naValue(cmd) {
				j.Actions = appendUnique(j.Actions, cmd)
			}
			if !naValue(sched) && sched != "" && !strings.Contains(j.Schedule, sched) {
				j.Schedule += "; " + sched
			}
			continue
		}
		if name == "" {
			continue
		}
		j := SchedJob{Source: "windows", Name: name}
		if !naValue(cmd) {
			j.Actions = []string{cmd}
		}
		j.User = naTrim(row[schtasksRunAs])
		j.NextRun = naTrim(row[schtasksNextRun])
		j.LastRun = naTrim(row[schtasksLastRun])
		j.LastResult = hexResult(row[schtasksResult])
		j.Schedule = naTrim(sched)
		if t := naTrim(row[schtasksTypeCol]); t != "" && j.Schedule == "" {
			j.Schedule = t
		}
		switch strings.ToLower(row[schtasksState]) {
		case "enabled", "有効":
			j.Enabled = new(true)
		case "disabled", "無効":
			j.Enabled = new(false)
		}
		jobs = append(jobs, j)
	}
	return jobs, nil
}

func naValue(s string) bool {
	s = strings.TrimSpace(s)
	return s == "" || strings.EqualFold(s, "N/A") || s == "該当なし"
}

func naTrim(s string) string {
	if naValue(s) {
		return ""
	}
	return strings.TrimSpace(s)
}

func appendUnique(list []string, s string) []string {
	for _, e := range list {
		if e == s {
			return list
		}
	}
	return append(list, s)
}

// hexResult writes the decimal last result of schtasks as a hexadecimal code (0x41301).
func hexResult(s string) string {
	s = strings.TrimSpace(s)
	if naValue(s) {
		return ""
	}
	n, err := strconv.ParseInt(s, 10, 64)
	if err != nil {
		return s
	}
	return fmt.Sprintf("0x%X", uint32(n))
}
