package tools

import (
	"context"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

var procGetProcessMemoryInfo = windows.NewLazySystemDLL("kernel32.dll").NewProc("K32GetProcessMemoryInfo")

// processMemoryCounters is PROCESS_MEMORY_COUNTERS.
type processMemoryCounters struct {
	cb                         uint32
	PageFaultCount             uint32
	PeakWorkingSetSize         uintptr
	WorkingSetSize             uintptr
	QuotaPeakPagedPoolUsage    uintptr
	QuotaPagedPoolUsage        uintptr
	QuotaPeakNonPagedPoolUsage uintptr
	QuotaNonPagedPoolUsage     uintptr
	PagefileUsage              uintptr
	PeakPagefileUsage          uintptr
}

// processCommandLineInformation is the ProcessCommandLineInformation class of NtQueryInformationProcess.
const processCommandLineInformation = 60

// listProcesses enumerates processes via a Toolhelp snapshot, populating command line, user,
// start time, and working set when PROCESS_QUERY_LIMITED_INFORMATION access is granted.
func listProcesses(context.Context) ([]Process, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, err
	}
	defer windows.CloseHandle(snap)
	users := map[string]string{}
	var out []Process
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		p := Process{PID: int(e.ProcessID), PPID: int(e.ParentProcessID), Name: windows.UTF16ToString(e.ExeFile[:]), Threads: int(e.Threads)}
		processDetails(&p, users)
		out = append(out, p)
	}
	return out, nil
}

// processCommandLine reads a process command line using an 8-byte-aligned buffer so
// NtQueryInformationProcess(ProcessCommandLineInformation) never fails with
// STATUS_DATATYPE_MISALIGNMENT when the buffer stays on the stack.
func processCommandLine(h windows.Handle) (string, bool) {
	buf := make([]uint64, 512)
	for {
		var n uint32
		size := uint32(len(buf) * 8)
		err := windows.NtQueryInformationProcess(h, processCommandLineInformation, unsafe.Pointer(&buf[0]), size, &n)
		if err == nil {
			return (*windows.NTUnicodeString)(unsafe.Pointer(&buf[0])).String(), true
		}
		if n <= size || n > 1<<20 {
			return "", false
		}
		buf = make([]uint64, (n+7)/8)
	}
}

func processDetails(p *Process, users map[string]string) {
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(p.PID))
	if err != nil {
		return
	}
	defer windows.CloseHandle(h)

	if cmdline, ok := processCommandLine(h); ok {
		p.CommandLine = cmdline
	}

	var created, exited, kernel, user windows.Filetime
	// Kernel and user times are FILETIME durations in 100 ns units.
	ft := func(f windows.Filetime) uint64 { return uint64(f.HighDateTime)<<32 | uint64(f.LowDateTime) }
	if windows.GetProcessTimes(h, &created, &exited, &kernel, &user) == nil {
		if created.Nanoseconds() > 0 {
			p.StartTime = time.Unix(0, created.Nanoseconds()).Format(time.RFC3339)
		}
		p.cpuNs, p.startKey, p.cpuOK = (ft(kernel)+ft(user))*100, ft(created), true
	}
	p.CPUTimeMs = (ft(kernel) + ft(user)) / 10000
	var mc processMemoryCounters
	mc.cb = uint32(unsafe.Sizeof(mc))
	if r, _, _ := procGetProcessMemoryInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&mc)), uintptr(mc.cb)); r != 0 {
		p.MemoryBytes = uint64(mc.WorkingSetSize)
		p.VSZBytes = uint64(mc.PagefileUsage)
	}

	var token windows.Token
	if windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token) != nil {
		return
	}
	defer token.Close()
	tu, err := token.GetTokenUser()
	if err != nil {
		return
	}
	sid := tu.User.Sid.String()
	name, ok := users[sid]
	if !ok {
		name = ownerdir.AccountName(tu.User.Sid)
		users[sid] = name
	}
	p.User = name
}
