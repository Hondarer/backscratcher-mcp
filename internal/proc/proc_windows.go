//go:build windows

package proc

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// jobMu guards jobHandle. StartOutsideJob holds it across the limit change and the
// start so a second start cannot restore the limits in between.
var (
	jobMu     sync.Mutex
	jobHandle windows.Handle // 0 until KillChildrenOnExit publishes the job
)

const createNoWindow = 0x08000000

func shellCommand(ctx context.Context, sh, line string, interactive bool) (*exec.Cmd, error) {
	s, ok := lookupShell(windowsShells, sh)
	if !ok {
		return nil, CheckShell(sh)
	}
	switch s.family {
	case FamilyCmd:
		comspec := comSpec()
		cmd := exec.CommandContext(ctx, comspec)
		// Pass the raw command line via SysProcAttr.CmdLine so cmd.exe's own quoting rules apply.
		// Built-in cmd commands write in the OEM code page, which textenc converts to UTF-8.
		cmd.SysProcAttr = &syscall.SysProcAttr{
			CmdLine: fmt.Sprintf(`"%s" /d /s /c "%s"`, comspec, line),
		}
		return cmd, nil
	default:
		return exec.CommandContext(ctx, s.name+".exe", powershellArgs(line, interactive)...), nil
	}
}

// KillChildrenOnExit assigns backscratcher to a Job Object with JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE so
// all child processes and their descendants terminate when backscratcher exits or is killed.
// The uninheritable job handle is intentionally kept open for the lifetime of the process.
func KillChildrenOnExit() error {
	job, err := windows.CreateJobObject(nil, nil)
	if err != nil {
		return fmt.Errorf("create job object: %w", err)
	}
	info := windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION{
		BasicLimitInformation: windows.JOBOBJECT_BASIC_LIMIT_INFORMATION{LimitFlags: windows.JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE},
	}
	if _, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info))); err != nil {
		windows.CloseHandle(job)
		return fmt.Errorf("set job object limits: %w", err)
	}
	if err := windows.AssignProcessToJobObject(job, windows.CurrentProcess()); err != nil {
		windows.CloseHandle(job)
		return fmt.Errorf("assign backscratcher to the job object: %w", err)
	}
	// The handle stays open for the process lifetime: closing it would kill the children.
	// A second successful call keeps its handle too, and StartOutsideJob keeps adjusting the first job.
	jobMu.Lock()
	if jobHandle == 0 {
		jobHandle = job
	}
	jobMu.Unlock()
	return nil
}

// StartOutsideJob starts cmd outside the job created by KillChildrenOnExit, so the child
// survives this process being killed. It adds JOB_OBJECT_LIMIT_BREAKAWAY_OK only for the
// duration of the start and always restores the previous extended limits. With no such job
// it still starts with CREATE_BREAKAWAY_FROM_JOB. It does not retry without that flag:
// a child that stayed in the job would die with this process.
func StartOutsideJob(cmd *exec.Cmd) error {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	cmd.SysProcAttr.CreationFlags |= windows.CREATE_BREAKAWAY_FROM_JOB
	jobMu.Lock()
	defer jobMu.Unlock()
	if jobHandle == 0 {
		return cmd.Start()
	}
	var info windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION
	if err := windows.QueryInformationJobObject(jobHandle, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(&info)), uint32(unsafe.Sizeof(info)), nil); err != nil {
		return err
	}
	prev := info
	info.BasicLimitInformation.LimitFlags |= windows.JOB_OBJECT_LIMIT_BREAKAWAY_OK
	if err := setJobLimits(jobHandle, &info); err != nil {
		return err
	}
	startErr := cmd.Start()
	restoreErr := setJobLimits(jobHandle, &prev)
	if startErr != nil {
		return startErr
	}
	if restoreErr != nil {
		return fmt.Errorf("restore job object limits: %w", restoreErr)
	}
	return nil
}

func setJobLimits(job windows.Handle, info *windows.JOBOBJECT_EXTENDED_LIMIT_INFORMATION) error {
	_, err := windows.SetInformationJobObject(job, windows.JobObjectExtendedLimitInformation,
		uintptr(unsafe.Pointer(info)), uint32(unsafe.Sizeof(*info)))
	return err
}

// setupProcess starts the process in a console of its own without a window (CREATE_NO_WINDOW), or,
// with sharedConsole, in backscratcher's console (UTF8Console), and kills the entire process tree
// (SignalGroup) on cancellation.
func setupProcess(cmd *exec.Cmd, sharedConsole bool) {
	if cmd.SysProcAttr == nil {
		cmd.SysProcAttr = &syscall.SysProcAttr{}
	}
	if !sharedConsole {
		cmd.SysProcAttr.CreationFlags |= createNoWindow
	}
	cmd.Cancel = func() error {
		_ = SignalGroup(cmd.Process.Pid, "kill")
		return cmd.Process.Kill()
	}
}

// Signal terminates pid; only "kill" is supported on Windows.
func Signal(pid int, name string) error {
	if name != "kill" {
		return failure.Errorf(failure.Unsupported, "signal %q is not supported on Windows (only kill)", name)
	}
	_, err := terminate(uint32(pid))
	return err
}

// SignalGroup terminates pid and its descendants; only "kill" is supported on Windows.
//
// It calls TerminateProcess directly instead of taskkill: taskkill relies on WMI, which a standard user
// connected over SSH (a network logon) may not reach, while terminating the user's own processes is
// allowed. Descendants come from Toolhelp snapshots; a child counts only if it started at or after
// its parent, so a parent ID reused by an unrelated process is not followed, and only if, once opened, it still
// names that parent, so a child ID reused by an unrelated process after the snapshot is not terminated.
// The handles of the terminated processes stay open until the walk ends, so the ID of a terminated
// parent cannot be given to another process, whose children would then pass both checks.
// A few passes catch children started while the tree is being terminated.
func SignalGroup(pid int, name string) error {
	if name != "kill" {
		return failure.Errorf(failure.Unsupported, "signal %q is not supported on Windows (only kill)", name)
	}
	_, err := KillTree(pid)
	return err
}

// KillTree terminates pid and its descendants (see SignalGroup) and returns the IDs of the
// processes it terminated: pid first, unless it had already exited, then its descendants in the
// order they were found.
func KillTree(pid int) ([]int, error) {
	root := uint32(pid)
	h, rootCreated, err := openAndTerminate(root)
	if err != nil && !errors.Is(err, errNoProcess) {
		return nil, err
	}
	// Each handle keeps the ID of a terminated process from being reused until KillTree returns.
	var handles []windows.Handle
	defer func() {
		for _, h := range handles {
			windows.CloseHandle(h)
		}
	}()
	var pids []int
	if err == nil {
		handles = append(handles, h)
		pids = append(pids, pid)
	}
	killed := map[uint32]uint64{root: rootCreated}
	for pass := 0; pass < 3; pass++ {
		found, serr := killDescendants(killed, func(child uint32, h windows.Handle) {
			handles = append(handles, h)
			pids = append(pids, int(child))
		})
		if serr != nil {
			return pids, serr
		}
		if !found {
			break
		}
	}
	if len(pids) == 0 {
		return nil, err
	}
	return pids, nil
}

var errNoProcess = errors.New("no such process")

// terminate kills pid and returns its creation time (100 ns units since 1601).
func terminate(pid uint32) (uint64, error) {
	h, created, err := openAndTerminate(pid)
	if err == nil {
		windows.CloseHandle(h)
	}
	return created, err
}

// openAndTerminate kills pid and returns the handle it opened, which the caller closes, and the
// creation time. On error no handle is returned.
func openAndTerminate(pid uint32) (windows.Handle, uint64, error) {
	h, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
			return 0, 0, fmt.Errorf("process %d: %w", pid, errNoProcess)
		}
		return 0, 0, fmt.Errorf("open process %d: %w", pid, err)
	}
	created := creationTime(h)
	if err := windows.TerminateProcess(h, 1); err != nil {
		// A process that is already exiting refuses termination with access denied.
		var code uint32
		if windows.GetExitCodeProcess(h, &code) == nil && code != stillActive {
			return h, created, nil
		}
		windows.CloseHandle(h)
		return 0, created, fmt.Errorf("terminate process %d: %w", pid, err)
	}
	return h, created, nil
}

const stillActive = 259

func creationTime(h windows.Handle) uint64 {
	var created, exited, kernel, user windows.Filetime
	if windows.GetProcessTimes(h, &created, &exited, &kernel, &user) != nil {
		return 0
	}
	return uint64(created.HighDateTime)<<32 | uint64(created.LowDateTime)
}

// afterSnapshot, when set by a test, runs after killDescendants has listed the processes and before it
// opens them.
var afterSnapshot func()

// killDescendants terminates processes whose parent is in killed and that started at or after that
// parent, adding them to killed and passing each, with its open handle, to onKill, which then owns the handle.
// It reports whether it found any.
func killDescendants(killed map[uint32]uint64, onKill func(uint32, windows.Handle)) (bool, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return false, fmt.Errorf("process snapshot: %w", err)
	}
	defer windows.CloseHandle(snap)
	children := map[uint32][]uint32{}
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		if e.ProcessID != e.ParentProcessID {
			children[e.ParentProcessID] = append(children[e.ParentProcessID], e.ProcessID)
		}
	}
	if afterSnapshot != nil {
		afterSnapshot()
	}
	found := false
	queue := make([]uint32, 0, len(killed))
	for pid := range killed {
		queue = append(queue, pid)
	}
	for len(queue) > 0 {
		parent := queue[0]
		queue = queue[1:]
		for _, child := range children[parent] {
			if _, done := killed[child]; done {
				continue
			}
			h, err := windows.OpenProcess(windows.PROCESS_TERMINATE|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, child)
			if err != nil {
				continue // exited, or not ours to terminate
			}
			// The child may have exited after the snapshot and its ID been given to an unrelated process.
			// The open handle keeps the ID from changing hands again, so the parent ID recorded in the
			// process object tells whether this is still a child of parent.
			created := creationTime(h)
			if ppid, ok := parentID(h); ok && ppid == parent && created != 0 && created >= killed[parent] {
				windows.TerminateProcess(h, 1)
				killed[child] = created
				onKill(child, h)
				queue = append(queue, child)
				found = true
				continue
			}
			windows.CloseHandle(h)
		}
	}
	return found, nil
}

// parentID returns the ID of the process that created the process h refers to.
func parentID(h windows.Handle) (uint32, bool) {
	var info windows.PROCESS_BASIC_INFORMATION
	if windows.NtQueryInformationProcess(h, windows.ProcessBasicInformation, unsafe.Pointer(&info), uint32(unsafe.Sizeof(info)), nil) != nil {
		return 0, false
	}
	return uint32(info.InheritedFromUniqueProcessId), true
}

// comSpec returns the command interpreter cmd.exe is started as.
func comSpec() string { return cmp.Or(os.Getenv("ComSpec"), "cmd.exe") }
