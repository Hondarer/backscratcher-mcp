package tools

import (
	"strconv"
	"strings"
)

// cpuTimes are cumulative CPU times of the whole host in any one unit (clock ticks on Linux, 100 ns on
// Windows). Linux folds nice into user and irq and softirq into system; guest time is already part of
// user and is not added again.
type cpuTimes struct {
	user, system, idle, iowait, steal uint64
	hasIOWait, hasSteal               bool
}

func (c cpuTimes) total() uint64 { return c.user + c.system + c.idle + c.iowait + c.steal }

// CPUUsage is the share of the host CPU time by kind over a sampling period, in percent of all CPUs.
type CPUUsage struct {
	UserPercent   float64  `json:"user_percent" jsonschema:"user and nice time (Windows: user)"`
	SystemPercent float64  `json:"system_percent" jsonschema:"kernel, interrupt and soft interrupt time (Windows: kernel time without idle)"`
	IOWaitPercent *float64 `json:"iowait_percent,omitempty" jsonschema:"Linux: time waiting for I/O"`
	StealPercent  *float64 `json:"steal_percent,omitempty" jsonschema:"Linux: time taken by the hypervisor"`
	IdlePercent   float64  `json:"idle_percent"`
	BusyPercent   float64  `json:"busy_percent" jsonschema:"100 - idle_percent - iowait_percent"`
}

// parseProcStatCPU reads the aggregate "cpu" line of /proc/stat. Old kernels have fewer columns: a
// missing column counts as 0 and leaves its percentage out (iowait from 2.5.41, irq and softirq from
// 2.6.0, steal from 2.6.11).
func parseProcStatCPU(text string) (cpuTimes, bool) {
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) < 5 || f[0] != "cpu" {
			continue
		}
		v := make([]uint64, 0, 8)
		for _, s := range f[1:] {
			n, err := strconv.ParseUint(s, 10, 64)
			if err != nil {
				return cpuTimes{}, false
			}
			v = append(v, n)
			if len(v) == 8 { // guest and guest_nice are included in user and nice
				break
			}
		}
		for len(v) < 8 {
			v = append(v, 0)
		}
		return cpuTimes{
			user:      v[0] + v[1],
			system:    v[2] + v[5] + v[6],
			idle:      v[3],
			iowait:    v[4],
			steal:     v[7],
			hasIOWait: len(f) > 5,
			hasSteal:  len(f) > 8,
		}, true
	}
	return cpuTimes{}, false
}

// windowsCPUTimes converts GetSystemTimes values: the kernel time includes the idle time.
func windowsCPUTimes(idle, kernel, user uint64) cpuTimes {
	return cpuTimes{user: user, system: kernel - min(idle, kernel), idle: idle}
}

// cpuUsageBetween returns the usage between two readings, or false when no time passed or a counter
// went backwards.
func cpuUsageBetween(a, b cpuTimes) (*CPUUsage, bool) {
	if b.user < a.user || b.system < a.system || b.idle < a.idle || b.iowait < a.iowait || b.steal < a.steal {
		return nil, false
	}
	d := cpuTimes{user: b.user - a.user, system: b.system - a.system, idle: b.idle - a.idle, iowait: b.iowait - a.iowait, steal: b.steal - a.steal}
	total := d.total()
	if total == 0 {
		return nil, false
	}
	pct := func(v uint64) float64 { return round1(float64(v) / float64(total) * 100) }
	u := &CPUUsage{
		UserPercent:   pct(d.user),
		SystemPercent: pct(d.system),
		IdlePercent:   pct(d.idle),
		BusyPercent:   pct(total - d.idle - d.iowait),
	}
	if b.hasIOWait {
		v := pct(d.iowait)
		u.IOWaitPercent = &v
	}
	if b.hasSteal {
		v := pct(d.steal)
		u.StealPercent = &v
	}
	return u, true
}
