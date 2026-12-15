package tools

import (
	"strconv"
	"strings"
	"time"
)

// DiskDevice is the I/O statistics of a block device. The counters are cumulative since boot; the
// rates are set only with sample_ms.
type DiskDevice struct {
	Name        string  `json:"name" jsonschema:"Linux: sda, nvme0n1p1, ...; Windows: PhysicalDrive0, ..."`
	Reads       uint64  `json:"reads" jsonschema:"completed reads"`
	Writes      uint64  `json:"writes" jsonschema:"completed writes"`
	ReadBytes   uint64  `json:"read_bytes"`
	WriteBytes  uint64  `json:"write_bytes"`
	ReadTimeMS  uint64  `json:"read_time_ms" jsonschema:"time spent reading"`
	WriteTimeMS uint64  `json:"write_time_ms" jsonschema:"time spent writing"`
	IOTimeMS    *uint64 `json:"io_time_ms,omitempty" jsonschema:"Linux: time the device had I/O in progress"`
	InProgress  uint64  `json:"in_progress" jsonschema:"I/Os in flight (Windows: queue depth)"`

	ReadBytesPerSec  *float64 `json:"read_bytes_per_sec,omitempty" jsonschema:"only with sample_ms"`
	WriteBytesPerSec *float64 `json:"write_bytes_per_sec,omitempty" jsonschema:"only with sample_ms"`
	ReadsPerSec      *float64 `json:"reads_per_sec,omitempty" jsonschema:"only with sample_ms"`
	WritesPerSec     *float64 `json:"writes_per_sec,omitempty" jsonschema:"only with sample_ms"`
	UtilPercent      *float64 `json:"util_percent,omitempty" jsonschema:"share of the time the device was busy (Linux: io_time_ms; Windows: 100 - idle time); only with sample_ms"`

	// Windows reports the busy time as idle time over the query time (both 100 ns units).
	idle100ns, query100ns uint64
}

// parseDiskstats reads /proc/diskstats. Lines of old kernels without the full set of columns (some
// partitions before 2.6.25) are skipped. Without all, ram devices are left out, and so are loop
// devices whose counters are all zero.
func parseDiskstats(text string, all bool) []DiskDevice {
	var out []DiskDevice
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) < 14 {
			continue
		}
		v := make([]uint64, 11)
		ok := true
		for i := range v {
			n, err := strconv.ParseUint(f[3+i], 10, 64)
			if err != nil {
				ok = false
				break
			}
			v[i] = n
		}
		if !ok {
			continue
		}
		name := f[2]
		if !all {
			if strings.HasPrefix(name, "ram") {
				continue
			}
			if strings.HasPrefix(name, "loop") && allZero(v) {
				continue
			}
		}
		ioTime := v[9]
		out = append(out, DiskDevice{
			Name: name, Reads: v[0], Writes: v[4],
			ReadBytes: v[2] * 512, WriteBytes: v[6] * 512,
			ReadTimeMS: v[3], WriteTimeMS: v[7],
			IOTimeMS: &ioTime, InProgress: v[8],
		})
	}
	return out
}

func allZero(v []uint64) bool {
	for _, n := range v {
		if n != 0 {
			return false
		}
	}
	return true
}

// applyDiskRates sets the rates of the devices in after from the counters of the same name in before.
// A device that appeared during the sampling, or whose counters went backwards (a reset), gets none.
func applyDiskRates(before, after []DiskDevice, elapsed time.Duration) {
	sec := elapsed.Seconds()
	if sec <= 0 {
		return
	}
	prev := make(map[string]*DiskDevice, len(before))
	for i := range before {
		prev[before[i].Name] = &before[i]
	}
	for i := range after {
		b := &after[i]
		a, ok := prev[b.Name]
		if !ok || b.Reads < a.Reads || b.Writes < a.Writes || b.ReadBytes < a.ReadBytes || b.WriteBytes < a.WriteBytes {
			continue
		}
		rate := func(d uint64) *float64 { v := round1(float64(d) / sec); return &v }
		b.ReadBytesPerSec = rate(b.ReadBytes - a.ReadBytes)
		b.WriteBytesPerSec = rate(b.WriteBytes - a.WriteBytes)
		b.ReadsPerSec = rate(b.Reads - a.Reads)
		b.WritesPerSec = rate(b.Writes - a.Writes)
		if util, ok := diskUtil(a, b, elapsed); ok {
			b.UtilPercent = &util
		}
	}
}

// diskUtil is the busy share in percent, limited to 0..100: the change of io_time_ms over the elapsed
// time on Linux, and 100 minus the idle share of the query time on Windows.
func diskUtil(a, b *DiskDevice, elapsed time.Duration) (float64, bool) {
	var v float64
	switch {
	case a.IOTimeMS != nil && b.IOTimeMS != nil:
		if *b.IOTimeMS < *a.IOTimeMS || elapsed.Milliseconds() <= 0 {
			return 0, false
		}
		v = float64(*b.IOTimeMS-*a.IOTimeMS) / float64(elapsed.Milliseconds()) * 100
	case b.query100ns > a.query100ns && b.idle100ns >= a.idle100ns:
		window := float64(b.query100ns - a.query100ns)
		v = 100 - float64(b.idle100ns-a.idle100ns)/window*100
	default:
		return 0, false
	}
	return round1(min(max(v, 0), 100)), true
}
