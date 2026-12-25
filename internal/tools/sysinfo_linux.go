package tools

import (
	"errors"
	"os"
	"strconv"
	"strings"
)

// collectHostInfo fills the host details of sys_get_info from /proc, /etc/os-release and cgroup files.
// Every item is optional: one that cannot be read is left out.
func collectHostInfo(out *SysGetInfoOutput) {
	if b, err := os.ReadFile("/etc/os-release"); err == nil {
		out.OSDistro = parseOSRelease(string(b))
	} else if b, err := os.ReadFile("/usr/lib/os-release"); err == nil {
		out.OSDistro = parseOSRelease(string(b))
	}
	out.Kernel = readKernel()
	if b, err := os.ReadFile("/proc/uptime"); err == nil {
		out.UptimeSec = parseUptime(string(b))
	}
	if b, err := os.ReadFile("/proc/loadavg"); err == nil {
		out.LoadAvg = parseLoadAvg(string(b))
	}
	if b, err := os.ReadFile("/proc/meminfo"); err == nil {
		out.Memory = parseMeminfo(string(b))
	}
	out.CgroupMemoryLimitBytes = readCgroupMemoryLimit(out.Memory)
	out.Cgroup = readCgroupInfo("")
}

// parseOSRelease returns PRETTY_NAME of an os-release file (NAME and VERSION when there is none).
func parseOSRelease(s string) string {
	vals := map[string]string{}
	for _, line := range strings.Split(s, "\n") {
		k, v, ok := strings.Cut(strings.TrimSpace(line), "=")
		if !ok || strings.HasPrefix(k, "#") {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '"' || v[0] == '\'') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		vals[k] = v
	}
	if v := vals["PRETTY_NAME"]; v != "" {
		return v
	}
	return strings.TrimSpace(vals["NAME"] + " " + vals["VERSION"])
}

// readKernel returns the equivalent of uname -sr.
func readKernel() string {
	rel, err := os.ReadFile("/proc/sys/kernel/osrelease")
	if err != nil {
		return ""
	}
	name := "Linux"
	if b, err := os.ReadFile("/proc/sys/kernel/ostype"); err == nil && strings.TrimSpace(string(b)) != "" {
		name = strings.TrimSpace(string(b))
	}
	return name + " " + strings.TrimSpace(string(rel))
}

// parseUptime returns the whole seconds of the first field of /proc/uptime.
func parseUptime(s string) int64 {
	f := strings.Fields(s)
	if len(f) == 0 {
		return 0
	}
	v, err := strconv.ParseFloat(f[0], 64)
	if err != nil || v < 0 {
		return 0
	}
	return int64(v)
}

// parseLoadAvg returns the 1, 5 and 15 minute load averages of /proc/loadavg, or nil.
func parseLoadAvg(s string) []float64 {
	f := strings.Fields(s)
	if len(f) < 3 {
		return nil
	}
	out := make([]float64, 3)
	for i := range out {
		v, err := strconv.ParseFloat(f[i], 64)
		if err != nil {
			return nil
		}
		out[i] = v
	}
	return out
}

// parseMeminfo reads the memory and swap sizes of /proc/meminfo (values are in kB).
func parseMeminfo(s string) *SysMemory {
	kb := map[string]uint64{}
	for _, line := range strings.Split(s, "\n") {
		k, v, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		if f := strings.Fields(v); len(f) > 0 {
			if n, err := strconv.ParseUint(f[0], 10, 64); err == nil {
				kb[k] = n * 1024
			}
		}
	}
	total, ok := kb["MemTotal"]
	if !ok {
		return nil
	}
	avail, haveAvail := kb["MemAvailable"]
	if !haveAvail { // kernels before 3.14
		avail = kb["MemFree"] + kb["Buffers"] + kb["Cached"]
	}
	avail = min(avail, total)
	return &SysMemory{
		TotalBytes:     total,
		AvailableBytes: avail,
		UsedBytes:      total - avail,
		SwapTotalBytes: kb["SwapTotal"],
		SwapFreeBytes:  kb["SwapFree"],
	}
}

// readCgroupMemoryLimit returns the memory limit at the top of /sys/fs/cgroup (in a container, usually
// the cgroup of the container) when it is finite and below the host memory, or 0. It checks cgroup v2
// first and then v1. The limit of the cgroup of this process is in readCgroupInfo.
func readCgroupMemoryLimit(mem *SysMemory) int64 {
	for _, p := range []string{"/sys/fs/cgroup/memory.max", "/sys/fs/cgroup/memory/memory.limit_in_bytes"} {
		b, err := os.ReadFile(p)
		if err != nil {
			continue
		}
		if v := parseCgroupLimit(string(b), mem); v > 0 {
			return v
		}
		return 0
	}
	return 0
}

// parseCgroupLimit returns a finite limit, or 0 for "max" and for the huge value of cgroup v1 that
// means unlimited (any limit not below the host memory is no restriction either).
func parseCgroupLimit(s string, mem *SysMemory) int64 {
	s = strings.TrimSpace(s)
	if s == "" || s == "max" {
		return 0
	}
	v, err := strconv.ParseInt(s, 10, 64)
	if err != nil || v <= 0 || v >= 1<<60 {
		return 0
	}
	if mem != nil && uint64(v) >= mem.TotalBytes {
		return 0
	}
	return v
}

// readCPUTimes reads the host CPU times from /proc/stat.
func readCPUTimes() (cpuTimes, error) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuTimes{}, err
	}
	c, ok := parseProcStatCPU(string(b))
	if !ok {
		return cpuTimes{}, errors.New("no cpu line in /proc/stat")
	}
	return c, nil
}
