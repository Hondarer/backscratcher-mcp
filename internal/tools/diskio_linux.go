package tools

import "os"

// readDiskIO reads the block devices from /proc/diskstats.
func readDiskIO(all bool) ([]DiskDevice, string) {
	b, err := os.ReadFile("/proc/diskstats")
	if err != nil {
		return nil, "cannot read /proc/diskstats: " + err.Error()
	}
	return parseDiskstats(string(b), all), ""
}
