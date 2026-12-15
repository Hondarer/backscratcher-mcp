//go:build !linux && !windows

package tools

// readDiskIO has no source on this OS.
func readDiskIO(bool) ([]DiskDevice, string) { return nil, "not supported" }
