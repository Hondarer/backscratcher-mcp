package tools

import (
	"bytes"
	"context"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/procfs"
)

// clockTicks is the kernel USER_HZ value used for start times in /proc/<pid>/stat (100 on all Go-supported Linux architectures).
const clockTicks = 100

// listProcesses reads all processes from /proc.
func listProcesses(context.Context) ([]Process, error) {
	boot := bootTime()
	users := map[string]string{}
	pids, err := procfs.PIDs()
	if err != nil {
		return nil, err
	}
	var out []Process
	for _, pid := range pids {
		st, ok := procfs.ReadStat(pid)
		if !ok || len(st.Fields) < 20 {
			continue
		}
		dir := "/proc/" + strconv.Itoa(pid)
		p := Process{PID: pid, Name: st.Name, State: st.State, PPID: st.PPID}
		if ticks, err := strconv.ParseInt(st.Fields[19], 10, 64); err == nil && !boot.IsZero() {
			p.StartTime = boot.Add(time.Duration(ticks) * time.Second / clockTicks).Format(time.RFC3339)
		}
		if b, err := os.ReadFile(filepath.Join(dir, "cmdline")); err == nil {
			p.CommandLine = strings.TrimSpace(string(bytes.ReplaceAll(b, []byte{0}, []byte{' '})))
		}
		if b, err := os.ReadFile(filepath.Join(dir, "statm")); err == nil {
			if f := strings.Fields(string(b)); len(f) > 1 {
				rss, _ := strconv.ParseUint(f[1], 10, 64)
				p.MemoryBytes = rss * uint64(os.Getpagesize())
			}
		}
		if b, err := os.ReadFile(filepath.Join(dir, "status")); err == nil {
			for _, line := range strings.Split(string(b), "\n") {
				if f := strings.Fields(line); len(f) > 1 && f[0] == "Uid:" {
					p.User = userName(users, f[1])
					break
				}
			}
		}
		out = append(out, p)
	}
	return out, nil
}

// userName resolves a numeric UID to a username, falling back to uid.
func userName(cache map[string]string, uid string) string {
	if n, ok := cache[uid]; ok {
		return n
	}
	n := uid
	if u, err := user.LookupId(uid); err == nil {
		n = u.Username
	}
	cache[uid] = n
	return n
}

// bootTime reads the system boot time from the btime entry in /proc/stat.
func bootTime() time.Time {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return time.Time{}
	}
	for _, line := range strings.Split(string(b), "\n") {
		if v, ok := strings.CutPrefix(line, "btime "); ok {
			if sec, err := strconv.ParseInt(strings.TrimSpace(v), 10, 64); err == nil {
				return time.Unix(sec, 0)
			}
		}
	}
	return time.Time{}
}
