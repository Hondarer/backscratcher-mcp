package tools

import "time"

// cpuPercent is the CPU use between two cumulative CPU times (ns) over elapsed, in percent of one CPU.
// It is false when the time did not advance or the counter went backwards.
func cpuPercent(beforeNs, afterNs uint64, elapsed time.Duration) (float64, bool) {
	if elapsed <= 0 || afterNs < beforeNs {
		return 0, false
	}
	return round1(float64(afterNs-beforeNs) / float64(elapsed) * 100), true
}

// applyCPUPercent sets CPUPercent of the processes in after from their CPU time in before. A process
// counts as the same only when its pid and its start key match, so a reused pid (a process that ended
// and a new one that took its pid during the sampling) gets no value, and neither does a process
// that started during the sampling or whose CPU time could not be read.
func applyCPUPercent(before, after []Process, elapsed time.Duration) {
	type key struct {
		pid   int
		start uint64
	}
	first := make(map[key]uint64, len(before))
	for _, p := range before {
		if p.cpuOK && p.startKey != 0 {
			first[key{p.PID, p.startKey}] = p.cpuNs
		}
	}
	for i := range after {
		p := &after[i]
		if !p.cpuOK || p.startKey == 0 {
			continue
		}
		b, ok := first[key{p.PID, p.startKey}]
		if !ok {
			continue
		}
		if v, ok := cpuPercent(b, p.cpuNs, elapsed); ok {
			p.CPUPercent = &v
		}
	}
}
