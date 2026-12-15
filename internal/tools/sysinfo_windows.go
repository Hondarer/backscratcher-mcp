package tools

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	kernel32Sys            = windows.NewLazySystemDLL("kernel32.dll")
	procGlobalMemoryStatEx = kernel32Sys.NewProc("GlobalMemoryStatusEx")
	procGetTickCount64     = kernel32Sys.NewProc("GetTickCount64")
	procGetSystemTimes     = kernel32Sys.NewProc("GetSystemTimes")
)

// memoryStatusEx is MEMORYSTATUSEX.
type memoryStatusEx struct {
	Length               uint32
	MemoryLoad           uint32
	TotalPhys            uint64
	AvailPhys            uint64
	TotalPageFile        uint64
	AvailPageFile        uint64
	TotalVirtual         uint64
	AvailVirtual         uint64
	AvailExtendedVirtual uint64
}

// collectHostInfo fills the Windows version, uptime and memory of sys_get_info.
func collectHostInfo(out *SysGetInfoOutput) {
	v := windows.RtlGetVersion()
	build := fmt.Sprintf("%d.%d.%d", v.MajorVersion, v.MinorVersion, v.BuildNumber)
	out.Kernel = "Windows NT " + build
	out.OSDistro = "Windows (build " + build + ")"
	if k, err := registry.OpenKey(registry.LOCAL_MACHINE, `SOFTWARE\Microsoft\Windows NT\CurrentVersion`, registry.QUERY_VALUE); err == nil {
		defer k.Close()
		if name, _, err := k.GetStringValue("ProductName"); err == nil && name != "" {
			out.OSDistro = name + " (build " + build
			if ubr, _, err := k.GetIntegerValue("UBR"); err == nil {
				out.OSDistro += fmt.Sprintf(".%d", ubr)
			}
			out.OSDistro += ")"
		}
	}
	if ms, _, _ := procGetTickCount64.Call(); ms != 0 {
		out.UptimeSec = int64(uint64(ms) / 1000)
	}
	var m memoryStatusEx
	m.Length = uint32(unsafe.Sizeof(m))
	if r, _, _ := procGlobalMemoryStatEx.Call(uintptr(unsafe.Pointer(&m))); r != 0 {
		mem := &SysMemory{TotalBytes: m.TotalPhys, AvailableBytes: m.AvailPhys, UsedBytes: m.TotalPhys - m.AvailPhys}
		// The page file figures include physical memory (the commit limit); swap is what exceeds it.
		if m.TotalPageFile > m.TotalPhys {
			mem.SwapTotalBytes = m.TotalPageFile - m.TotalPhys
			mem.SwapFreeBytes = min(m.AvailPageFile, mem.SwapTotalBytes)
		}
		out.Memory = mem
	}
}

// readCPUTimes reads the host CPU times with GetSystemTimes (100 ns units; the kernel time includes idle).
func readCPUTimes() (cpuTimes, error) {
	var idle, kernel, user windows.Filetime
	if r, _, err := procGetSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))); r == 0 {
		return cpuTimes{}, err
	}
	ft := func(f windows.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }
	return windowsCPUTimes(ft(idle), ft(kernel), ft(user)), nil
}
