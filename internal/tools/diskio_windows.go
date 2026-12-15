package tools

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ioctlDiskPerformance is IOCTL_DISK_PERFORMANCE.
const ioctlDiskPerformance = 0x70020

// maxPhysicalDrives bounds the \\.\PhysicalDriveN scan.
const maxPhysicalDrives = 64

// diskPerformance is DISK_PERFORMANCE; times are in 100 ns units.
type diskPerformance struct {
	BytesRead, BytesWritten int64
	ReadTime, WriteTime     int64
	IdleTime                int64
	ReadCount, WriteCount   uint32
	QueueDepth, SplitCount  uint32
	QueryTime               int64
	StorageDeviceNumber     uint32
	StorageManagerName      [8]uint16
}

// readDiskIO reads \\.\PhysicalDrive0, 1, ... until one cannot be opened (at most maxPhysicalDrives).
// When no drive could be read, the reason (for example disabled disk performance counters) is returned.
func readDiskIO(bool) ([]DiskDevice, string) {
	var out []DiskDevice
	var reason string
	for i := 0; i < maxPhysicalDrives; i++ {
		name := fmt.Sprintf("PhysicalDrive%d", i)
		path, err := windows.UTF16PtrFromString(`\\.\` + name)
		if err != nil {
			break
		}
		// Access 0 is enough to query the device.
		h, err := windows.CreateFile(path, 0, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
		if err != nil {
			if i == 0 {
				reason = fmt.Sprintf("cannot open \\\\.\\%s: %v", name, err)
			}
			break
		}
		var p diskPerformance
		var n uint32
		err = windows.DeviceIoControl(h, ioctlDiskPerformance, nil, 0, (*byte)(unsafe.Pointer(&p)), uint32(unsafe.Sizeof(p)), &n, nil)
		windows.CloseHandle(h)
		if err != nil {
			if reason == "" {
				reason = fmt.Sprintf("IOCTL_DISK_PERFORMANCE failed for %s: %v", name, err)
			}
			continue
		}
		out = append(out, DiskDevice{
			Name: name, Reads: uint64(p.ReadCount), Writes: uint64(p.WriteCount),
			ReadBytes: uint64(p.BytesRead), WriteBytes: uint64(p.BytesWritten),
			ReadTimeMS: uint64(p.ReadTime) / 10000, WriteTimeMS: uint64(p.WriteTime) / 10000,
			InProgress: uint64(p.QueueDepth),
			idle100ns:  uint64(p.IdleTime), query100ns: uint64(p.QueryTime),
		})
	}
	if len(out) > 0 {
		return out, ""
	}
	if reason == "" {
		reason = "no physical drive found"
	}
	return nil, reason
}
