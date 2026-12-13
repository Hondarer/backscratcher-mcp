// Package diskfree reports the free space of a file system.
package diskfree

import (
	"os"
	"path/filepath"

	"golang.org/x/sys/windows"
)

// Available returns the space available to this user (honoring quotas) on the volume containing path.
func Available(path string) (uint64, bool) {
	if info, err := os.Stat(path); err == nil && !info.IsDir() {
		path = filepath.Dir(path)
	}
	p, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return 0, false
	}
	var avail uint64
	if windows.GetDiskFreeSpaceEx(p, &avail, nil, nil) != nil {
		return 0, false
	}
	return avail, true
}
