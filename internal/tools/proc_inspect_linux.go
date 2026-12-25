package tools

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// inspectProcess reads /proc/<pid>. Fields the caller may not read (other users' processes) are left
// empty and named in unsupported_fields; only a missing process fails the call.
func inspectProcess(ctx context.Context, pid int, withFDs bool) (ProcInspectOutput, fdSource, error) {
	return inspectProcessAt(ctx, "/proc", pid, withFDs)
}

// inspectProcessAt is inspectProcess for a proc filesystem rooted at root (a fixture in tests).
func inspectProcessAt(ctx context.Context, root string, pid int, withFDs bool) (ProcInspectOutput, fdSource, error) {
	dir := filepath.Join(root, strconv.Itoa(pid))
	statText, err := os.ReadFile(filepath.Join(dir, "stat"))
	if err != nil {
		return ProcInspectOutput{}, fdSource{}, fmt.Errorf("process %d not found or not readable: %w", pid, err)
	}
	st, ok := parseProcStat(string(statText))
	if !ok {
		return ProcInspectOutput{}, fdSource{}, fmt.Errorf("process %d: cannot parse %s/stat", pid, dir)
	}
	out := ProcInspectOutput{PID: pid, PPID: st.PPID, Name: st.Name, State: st.State}
	applyStatFields(&out, st.Fields)
	if len(st.Fields) > 19 {
		if ticks, err := strconv.ParseUint(st.Fields[19], 10, 64); err == nil {
			out.startKey = ticks + 1
		}
	}

	var missing []string
	if b, err := os.ReadFile(filepath.Join(dir, "status")); err == nil {
		applyStatus(&out, string(b))
	} else {
		missing = append(missing, "user")
	}
	if b, err := os.ReadFile(filepath.Join(dir, "cmdline")); err == nil {
		out.CommandLine = strings.TrimSpace(string(bytes.ReplaceAll(b, []byte{0}, []byte{' '})))
	} else {
		missing = append(missing, "command_line")
	}
	if p, err := os.Readlink(filepath.Join(dir, "exe")); err == nil {
		out.Exe = p
	} else if !isKernelThread(out) {
		missing = append(missing, "exe")
	}
	if p, err := os.Readlink(filepath.Join(dir, "cwd")); err == nil {
		out.Cwd = p
	} else if !isKernelThread(out) {
		missing = append(missing, "cwd")
	}
	if b, err := os.ReadFile(filepath.Join(dir, "cgroup")); err == nil {
		out.Cgroup = parseCgroup(string(b))
	} else {
		missing = append(missing, "cgroup")
	}

	var fds fdSource
	if withFDs {
		fds = listFDs(ctx, filepath.Join(dir, "fd"))
		if fds.at == nil {
			missing = append(missing, "open_fds")
		}
	}
	if len(missing) > 0 {
		out.UnsupportedFields = missing
		out.Note = "some fields could not be read (permission denied, or the process has no such data); run backscratcher as root to read other users' processes"
	}
	return out, fds, nil
}

// isKernelThread reports whether the process has no command line and no memory, as kernel threads do;
// they have no exe or cwd link to read.
func isKernelThread(o ProcInspectOutput) bool { return o.CommandLine == "" && o.VSZBytes == 0 }

// applyStatFields fills the CPU time, thread count and memory from the fields after comm in
// /proc/<pid>/stat (see proc(5): utime 14, stime 15, num_threads 20, vsize 23, rss 24; f[0] is field 3).
func applyStatFields(o *ProcInspectOutput, f []string) {
	if len(f) < 22 {
		return
	}
	utime, _ := strconv.ParseInt(f[11], 10, 64)
	stime, _ := strconv.ParseInt(f[12], 10, 64)
	o.CPUTimeMS = (utime + stime) * 1000 / clockTicks
	o.cpuNs, o.cpuOK = uint64(utime+stime)*(1e9/clockTicks), true
	o.Threads, _ = strconv.Atoi(f[17])
	o.VSZBytes, _ = strconv.ParseUint(f[20], 10, 64)
	rss, _ := strconv.ParseUint(f[21], 10, 64)
	o.RSSBytes = rss * uint64(os.Getpagesize())
}

// applyStatus fills the user and, when present, the memory sizes (kB) and thread count from
// /proc/<pid>/status, which are more precise than stat.
func applyStatus(o *ProcInspectOutput, text string) {
	users := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		key, val, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		f := strings.Fields(val)
		if len(f) == 0 {
			continue
		}
		switch key {
		case "Uid":
			o.User = userName(users, f[0])
		case "Threads":
			if n, err := strconv.Atoi(f[0]); err == nil {
				o.Threads = n
			}
		case "VmSize":
			o.VSZBytes = kBytes(f[0], o.VSZBytes)
		case "VmRSS":
			o.RSSBytes = kBytes(f[0], o.RSSBytes)
		case "VmSwap":
			o.SwapBytes = kBytes(f[0], 0)
		}
	}
}

func kBytes(s string, def uint64) uint64 {
	n, err := strconv.ParseUint(s, 10, 64)
	if err != nil {
		return def
	}
	return n << 10
}

// parseCgroup returns the cgroup v2 path ("/user.slice/...", from the "0::" line) of
// /proc/<pid>/cgroup, or the "controllers:path" entries of a v1 hierarchy joined by "; ".
func parseCgroup(text string) string {
	var v1 []string
	for _, line := range strings.Split(strings.TrimSpace(text), "\n") {
		parts := strings.SplitN(line, ":", 3)
		if len(parts) != 3 {
			continue
		}
		if parts[0] == "0" && parts[1] == "" {
			return parts[2]
		}
		v1 = append(v1, parts[1]+":"+parts[2])
	}
	return strings.Join(v1, "; ")
}

// listFDs lists the numeric entries of a /proc/<pid>/fd directory in descriptor order. A directory that
// cannot be read yields a zero fdSource (at == nil).
func listFDs(ctx context.Context, dir string) fdSource {
	ents, err := os.ReadDir(dir)
	if err != nil {
		return fdSource{}
	}
	var nums []int
	for _, e := range ents {
		if n, err := strconv.Atoi(e.Name()); err == nil {
			nums = append(nums, n)
		}
	}
	slices.Sort(nums)
	return fdSource{total: len(nums), at: func(i int) FDInfo {
		target, err := os.Readlink(filepath.Join(dir, strconv.Itoa(nums[i])))
		if err != nil {
			return FDInfo{FD: nums[i], Type: "other"} // closed meanwhile
		}
		return FDInfo{FD: nums[i], Type: classifyFD(target), Target: target}
	}}
}

// procStat is the parsed /proc/<pid>/stat.
type procStat struct {
	Name   string
	State  string
	PPID   int
	Fields []string // the fields after comm, starting with state
}

// parseProcStat parses "pid (comm) state ppid ...". comm may contain spaces and parentheses, so the
// fields are split after the last ")".
func parseProcStat(s string) (procStat, bool) {
	open, end := strings.IndexByte(s, '('), strings.LastIndexByte(s, ')')
	if open < 0 || end < open {
		return procStat{}, false
	}
	f := strings.Fields(s[end+1:])
	if len(f) < 2 {
		return procStat{}, false
	}
	ppid, _ := strconv.Atoi(f[1])
	return procStat{Name: s[open+1 : end], State: f[0], PPID: ppid, Fields: f}, true
}
