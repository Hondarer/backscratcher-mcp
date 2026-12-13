package tools

import (
	"context"
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

// inspectProcess collects what Win32 reports about pid: the Toolhelp snapshot gives the name, parent
// and thread count, and the process handle gives the image path, command line, CPU time and memory.
// Descriptors, the working directory and cgroups do not exist on Windows. Fields that the caller may not
// read (protected or elevated processes) are named in unsupported_fields too.
func inspectProcess(ctx context.Context, pid int, _ bool) (ProcInspectOutput, fdSource, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return ProcInspectOutput{}, fdSource{}, err
	}
	defer windows.CloseHandle(snap)
	var out ProcInspectOutput
	found := false
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if int(e.ProcessID) == pid {
			out = ProcInspectOutput{PID: pid, PPID: int(e.ParentProcessID), Name: windows.UTF16ToString(e.ExeFile[:]), Threads: int(e.Threads)}
			found = true
			break
		}
	}
	if !found {
		return ProcInspectOutput{}, fdSource{}, fmt.Errorf("process %d not found", pid)
	}
	if err := ctx.Err(); err != nil {
		return ProcInspectOutput{}, fdSource{}, err
	}
	unsupported := []string{"state", "cwd", "swap_bytes", "cgroup", "open_fds"}
	var unreadable []string

	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(pid))
	if err != nil {
		unreadable = []string{"user", "exe", "command_line", "cpu_time_ms", "rss_bytes", "vsz_bytes"}
	} else {
		defer windows.CloseHandle(h)
		unreadable = fillProcessHandleInfo(&out, h)
	}
	out.UnsupportedFields = append(unsupported, unreadable...)
	out.Note = "Windows has no process state letter, working directory, swap, cgroup or file descriptor listing; vsz_bytes is the committed private memory and rss_bytes the working set"
	return out, fdSource{}, nil
}

// fillProcessHandleInfo fills the fields that need a process handle and returns the ones it could not read.
func fillProcessHandleInfo(out *ProcInspectOutput, h windows.Handle) (unreadable []string) {
	buf := make([]uint16, windows.MAX_LONG_PATH)
	n := uint32(len(buf))
	if windows.QueryFullProcessImageName(h, 0, &buf[0], &n) == nil {
		out.Exe = windows.UTF16ToString(buf[:n])
	} else {
		unreadable = append(unreadable, "exe")
	}

	cmd := make([]byte, 4096)
	got := false
	for {
		var need uint32
		err := windows.NtQueryInformationProcess(h, processCommandLineInformation, unsafe.Pointer(&cmd[0]), uint32(len(cmd)), &need)
		if err == nil {
			out.CommandLine = (*windows.NTUnicodeString)(unsafe.Pointer(&cmd[0])).String()
			got = true
			break
		}
		if need <= uint32(len(cmd)) || need > 1<<20 {
			break
		}
		cmd = make([]byte, need)
	}
	if !got {
		unreadable = append(unreadable, "command_line")
	}

	var created, exited, kernel, user windows.Filetime
	if windows.GetProcessTimes(h, &created, &exited, &kernel, &user) == nil {
		out.CPUTimeMS = int64((filetimeTicks(kernel) + filetimeTicks(user)) / 10000) // 100 ns units
	} else {
		unreadable = append(unreadable, "cpu_time_ms")
	}

	var mc processMemoryCounters
	mc.cb = uint32(unsafe.Sizeof(mc))
	if r, _, _ := procGetProcessMemoryInfo.Call(uintptr(h), uintptr(unsafe.Pointer(&mc)), uintptr(mc.cb)); r != 0 {
		out.RSSBytes = uint64(mc.WorkingSetSize)
		out.VSZBytes = uint64(mc.PagefileUsage)
	} else {
		unreadable = append(unreadable, "rss_bytes", "vsz_bytes")
	}

	var token windows.Token
	if windows.OpenProcessToken(h, windows.TOKEN_QUERY, &token) == nil {
		defer token.Close()
		if tu, err := token.GetTokenUser(); err == nil {
			out.User = ownerdir.AccountName(tu.User.Sid)
			return unreadable
		}
	}
	return append(unreadable, "user")
}

func filetimeTicks(ft windows.Filetime) uint64 {
	return uint64(ft.HighDateTime)<<32 | uint64(ft.LowDateTime)
}
