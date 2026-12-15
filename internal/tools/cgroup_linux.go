package tools

import (
	"math"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// cgroupMount is a mounted cgroup hierarchy: the mount point and the root field of mountinfo.
type cgroupMount struct {
	point string
	root  string
}

// readCgroupInfo reads the cgroup of this process. root is prepended to every path (empty for the
// real file system); tests pass a fake tree. It returns nil when nothing is readable.
func readCgroupInfo(root string) *CgroupInfo {
	mi, err := os.ReadFile(filepath.Join(root, "/proc/self/mountinfo"))
	if err != nil {
		return nil
	}
	v2, v1 := parseCgroupMounts(string(mi))
	if v2 == nil && len(v1) == 0 {
		return nil
	}
	v2path := ""
	v1paths := map[string]string{}
	if b, err := os.ReadFile(filepath.Join(root, "/proc/self/cgroup")); err == nil {
		v2path, v1paths = parseSelfCgroup(string(b))
	}
	info := &CgroupInfo{Version: "v2"}
	if len(v1) > 0 {
		info.Version = "v1"
		if v2 != nil {
			info.Version = "hybrid"
		}
	}
	type src struct {
		dirs  []string // own directory first, then its parents up to the mount root
		isV1  bool
		found bool
	}
	resolve := func(ctrl string) src {
		if m, ok := v1[ctrl]; ok {
			return src{dirs: cgroupDirs(root, m, v1paths[ctrl]), isV1: true, found: true}
		}
		if v2 != nil {
			return src{dirs: cgroupDirs(root, *v2, v2path), found: true}
		}
		return src{}
	}
	mem, cpu, pids := resolve("memory"), resolve("cpu"), resolve("pids")
	if _, ok := v1["memory"]; ok {
		info.Path = v1paths["memory"]
	} else {
		info.Path = v2path
	}

	if mem.found {
		own := mem.dirs[0]
		if mem.isV1 {
			info.MemoryCurrentBytes = readUint(filepath.Join(own, "memory.usage_in_bytes"))
			info.MemoryMaxBytes = minUint(mem.dirs, func(d string) *uint64 {
				v := readUint(filepath.Join(d, "memory.limit_in_bytes"))
				if v != nil && *v >= 1<<60 {
					return nil
				}
				return v
			})
			info.OOMKillEvents = readKeyed(filepath.Join(own, "memory.oom_control"), "oom_kill", 1)
		} else {
			info.MemoryCurrentBytes = readUint(filepath.Join(own, "memory.current"))
			info.MemoryMaxBytes = minUint(mem.dirs, func(d string) *uint64 { return readUint(filepath.Join(d, "memory.max")) })
			info.OOMEvents = readKeyed(filepath.Join(own, "memory.events"), "oom", 1)
			info.OOMKillEvents = readKeyed(filepath.Join(own, "memory.events"), "oom_kill", 1)
		}
	}
	if cpu.found {
		own := cpu.dirs[0]
		var best *float64
		for _, d := range cpu.dirs {
			var lim *float64
			if cpu.isV1 {
				lim = parseCPUv1(filepath.Join(d, "cpu.cfs_quota_us"), filepath.Join(d, "cpu.cfs_period_us"))
			} else {
				lim = parseCPUv2(filepath.Join(d, "cpu.max"))
			}
			if lim != nil && (best == nil || *lim < *best) {
				best = lim
			}
		}
		info.CPULimit = best
		info.CPUThrottledCount = readKeyed(filepath.Join(own, "cpu.stat"), "nr_throttled", 1)
		if cpu.isV1 {
			info.CPUThrottledMs = readKeyed(filepath.Join(own, "cpu.stat"), "throttled_time", 1000000)
		} else {
			info.CPUThrottledMs = readKeyed(filepath.Join(own, "cpu.stat"), "throttled_usec", 1000)
		}
	}
	if pids.found {
		info.PidsCurrent = readUint(filepath.Join(pids.dirs[0], "pids.current"))
		info.PidsMax = minUint(pids.dirs, func(d string) *uint64 { return readUint(filepath.Join(d, "pids.max")) })
	}
	if info.MemoryCurrentBytes == nil && info.MemoryMaxBytes == nil && info.OOMEvents == nil &&
		info.OOMKillEvents == nil && info.CPULimit == nil && info.CPUThrottledCount == nil &&
		info.CPUThrottledMs == nil && info.PidsCurrent == nil && info.PidsMax == nil {
		return nil
	}
	return info
}

// cgroupDirs returns the directories from the process's cgroup up to the mount root. When the mount
// does not contain the path (no cgroup namespace), only the mount root is used.
func cgroupDirs(root string, m cgroupMount, procPath string) []string {
	base := filepath.Join(root, m.point)
	rel := ""
	if procPath != "" {
		r := path.Clean(m.root)
		p := path.Clean(procPath)
		switch {
		case r == "/":
			rel = p
		case p == r:
			rel = "/"
		case strings.HasPrefix(p, r+"/"):
			rel = p[len(r):]
		}
	}
	rel = path.Clean("/" + rel)
	if st, err := os.Stat(filepath.Join(base, rel)); err != nil || !st.IsDir() {
		rel = "/"
	}
	var dirs []string
	for {
		dirs = append(dirs, filepath.Join(base, rel))
		if rel == "/" {
			break
		}
		rel = path.Dir(rel)
	}
	return dirs
}

// parseCgroupMounts returns the cgroup2 mount and the cgroup (v1) mounts by controller.
func parseCgroupMounts(s string) (*cgroupMount, map[string]cgroupMount) {
	var v2 *cgroupMount
	v1 := map[string]cgroupMount{}
	for _, line := range strings.Split(s, "\n") {
		f := strings.Fields(line)
		sep := -1
		for i, x := range f {
			if x == "-" {
				sep = i
				break
			}
		}
		if sep < 6 || len(f) < sep+4 {
			continue
		}
		m := cgroupMount{point: unescapeMountinfo(f[4]), root: unescapeMountinfo(f[3])}
		switch f[sep+1] {
		case "cgroup2":
			if v2 == nil {
				mm := m
				v2 = &mm
			}
		case "cgroup":
			for _, c := range strings.Split(f[sep+3], ",") {
				if _, ok := v1[c]; !ok {
					v1[c] = m
				}
			}
		}
	}
	return v2, v1
}

// unescapeMountinfo decodes the octal escapes (\040) of mountinfo fields.
func unescapeMountinfo(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+3 < len(s) {
			if n, err := strconv.ParseUint(s[i+1:i+4], 8, 8); err == nil {
				b.WriteByte(byte(n))
				i += 3
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// parseSelfCgroup returns the v2 path ("0::/p") and the v1 path by controller of /proc/self/cgroup.
func parseSelfCgroup(s string) (string, map[string]string) {
	v2 := ""
	v1 := map[string]string{}
	for _, line := range strings.Split(s, "\n") {
		parts := strings.SplitN(strings.TrimSpace(line), ":", 3)
		if len(parts) != 3 {
			continue
		}
		if parts[0] == "0" && parts[1] == "" {
			v2 = parts[2]
			continue
		}
		for _, c := range strings.Split(parts[1], ",") {
			if strings.HasPrefix(c, "name=") {
				continue
			}
			v1[c] = parts[2]
		}
	}
	return v2, v1
}

func readUint(file string) *uint64 {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	return parseUintValue(string(b))
}

// parseUintValue parses a non-negative integer; "max", "-1" and garbage give nil.
func parseUintValue(s string) *uint64 {
	v, err := strconv.ParseUint(strings.TrimSpace(s), 10, 64)
	if err != nil {
		return nil
	}
	return &v
}

// readKeyed returns the value of "key N" in a flat keyed file, divided by div.
func readKeyed(file, key string, div uint64) *uint64 {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	for _, line := range strings.Split(string(b), "\n") {
		f := strings.Fields(line)
		if len(f) == 2 && f[0] == key {
			if v := parseUintValue(f[1]); v != nil {
				r := *v / div
				return &r
			}
		}
	}
	return nil
}

// minUint returns the smallest non-nil value of get over dirs.
func minUint(dirs []string, get func(string) *uint64) *uint64 {
	var best *uint64
	for _, d := range dirs {
		if v := get(d); v != nil && (best == nil || *v < *best) {
			best = v
		}
	}
	return best
}

func parseCPUv2(file string) *float64 {
	b, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	f := strings.Fields(string(b))
	if len(f) != 2 {
		return nil
	}
	return cpuRatio(f[0], f[1])
}

func parseCPUv1(quotaFile, periodFile string) *float64 {
	q, err1 := os.ReadFile(quotaFile)
	p, err2 := os.ReadFile(periodFile)
	if err1 != nil || err2 != nil {
		return nil
	}
	return cpuRatio(strings.TrimSpace(string(q)), strings.TrimSpace(string(p)))
}

// cpuRatio returns quota/period, or nil for "max", -1 and unparsable values.
func cpuRatio(quota, period string) *float64 {
	q, err1 := strconv.ParseFloat(quota, 64)
	p, err2 := strconv.ParseFloat(period, 64)
	if err1 != nil || err2 != nil || q <= 0 || p <= 0 || math.IsInf(q, 0) || math.IsNaN(q) {
		return nil
	}
	r := q / p
	return &r
}
