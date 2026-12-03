//go:build linux

// Package procfs reads process information from Linux /proc.
package procfs

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Stat holds the parsed fields of /proc/<pid>/stat.
type Stat struct {
	Name    string
	State   string
	PPID    int
	PGID    int      // process group ID
	Session int      // session ID
	Fields  []string // the fields after comm, starting with state (Fields[0])
}

// ReadStat parses /proc/<pid>/stat. comm in "pid (comm) state ppid pgrp session ..." may contain
// spaces and parentheses, so the remaining fields are split after the last ")". ok is false when the
// process has exited meanwhile or the file cannot be parsed.
func ReadStat(pid int) (st Stat, ok bool) {
	b, err := os.ReadFile("/proc/" + strconv.Itoa(pid) + "/stat")
	if err != nil {
		return Stat{}, false
	}
	s := string(b)
	open, end := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
	if open < 0 || end < open {
		return Stat{}, false
	}
	f := strings.Fields(s[end+1:])
	if len(f) < 4 {
		return Stat{}, false
	}
	st = Stat{Name: s[open+1 : end], State: f[0], Fields: f}
	st.PPID, _ = strconv.Atoi(f[1])
	st.PGID, _ = strconv.Atoi(f[2])
	st.Session, _ = strconv.Atoi(f[3])
	return st, true
}

// PIDs lists the PIDs present in /proc.
func PIDs() ([]int, error) {
	dirs, err := filepath.Glob("/proc/[0-9]*")
	if err != nil {
		return nil, err
	}
	pids := make([]int, 0, len(dirs))
	for _, dir := range dirs {
		if pid, err := strconv.Atoi(filepath.Base(dir)); err == nil {
			pids = append(pids, pid)
		}
	}
	return pids, nil
}
