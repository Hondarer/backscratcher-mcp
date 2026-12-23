package term

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	helperEnv       = "BACKSCRATCHER_TERM_TEST_HELPER"
	helperResultEnv = "BACKSCRATCHER_TERM_TEST_RESULT"
	testSecret      = "s3cret-Input"
)

// TestMain runs the child side of the ConPTY tests when the test binary is started as a helper.
func TestMain(m *testing.M) {
	if os.Getenv(helperEnv) != "" {
		os.Exit(runHelper())
	}
	os.Exit(m.Run())
}

// runHelper asks for a password on the pseudo console and writes what it saw to the result file.
func runHelper() int {
	// The child inherits the parent's redirected standard handles, so the pseudo console is
	// opened as standard error. GetConsoleMode needs read access, hence O_RDWR.
	conout, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		return 1
	}
	defer conout.Close()
	os.Stderr = conout
	in, err := os.OpenFile("CONIN$", os.O_RDWR, 0)
	if err != nil {
		return 2
	}
	defer in.Close()
	h := windows.Handle(in.Fd())
	var before, after uint32
	if err := windows.GetConsoleMode(h, &before); err != nil {
		return 3
	}
	pw, ok, perr := PromptPassword("Password: ")
	if err := windows.GetConsoleMode(h, &after); err != nil {
		return 4
	}
	res := fmt.Sprintf("password=%s\nok=%v\ninterrupted=%v\nerr=%v\nbefore=%d\nafter=%d\n",
		pw, ok, errors.Is(perr, ErrInterrupted), perr, before, after)
	if err := os.WriteFile(os.Getenv(helperResultEnv), []byte(res), 0o600); err != nil {
		return 5
	}
	return 0
}

func TestNonConsoleHandles(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	file, err := os.Create(filepath.Join(t.TempDir(), "f"))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	for name, f := range map[string]*os.File{"pipe read": r, "pipe write": w, "file": file} {
		if IsTerminalHandle(f.Fd()) || IsTerminal(f) {
			t.Errorf("%s: IsTerminalHandle = true, want false", name)
		}
		FlushInput(f) // must not fail or panic on a handle that is not a console
	}
}

func TestPromptLineWithoutConsole(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close()
	saved := os.Stderr
	os.Stderr = w
	defer func() { os.Stderr = saved }()

	for _, echo := range []bool{false, true} {
		line, ok, err := PromptLine("Password: ", echo)
		if line != "" || ok || err != nil {
			t.Errorf("PromptLine(echo=%v) = (%q, %v, %v), want (\"\", false, nil)", echo, line, ok, err)
		}
	}
}

// pseudoConsole is a child process of the test binary attached to a ConPTY.
type pseudoConsole struct {
	t      *testing.T
	hpc    windows.Handle
	proc   windows.Handle
	input  *os.File
	mu     sync.Mutex
	output bytes.Buffer
	drain  chan struct{}
}

func startOnPseudoConsole(t *testing.T, resultFile string) *pseudoConsole {
	t.Helper()
	var inRead, inWrite, outRead, outWrite windows.Handle
	if err := windows.CreatePipe(&inRead, &inWrite, nil, 0); err != nil {
		t.Fatal(err)
	}
	if err := windows.CreatePipe(&outRead, &outWrite, nil, 0); err != nil {
		t.Fatal(err)
	}
	var hpc windows.Handle
	err := windows.CreatePseudoConsole(windows.Coord{X: 120, Y: 30}, inRead, outWrite, 0, &hpc)
	windows.CloseHandle(inRead)
	windows.CloseHandle(outWrite)
	if err != nil {
		windows.CloseHandle(inWrite)
		windows.CloseHandle(outRead)
		t.Skipf("ConPTY is not available on this machine: %v", err)
	}
	pc := &pseudoConsole{
		t:     t,
		hpc:   hpc,
		input: os.NewFile(uintptr(inWrite), "conpty-input"),
		drain: make(chan struct{}),
	}
	output := os.NewFile(uintptr(outRead), "conpty-output")
	go func() {
		defer close(pc.drain)
		defer output.Close()
		buf := make([]byte, 4096)
		for {
			n, err := output.Read(buf)
			if n > 0 {
				pc.mu.Lock()
				pc.output.Write(buf[:n])
				pc.mu.Unlock()
				// ConPTY asks for the cursor position and may wait for the answer.
				if bytes.Contains(buf[:n], []byte("\x1b[6n")) {
					_, _ = pc.input.Write([]byte("\x1b[1;1R"))
				}
			}
			if err != nil {
				return
			}
		}
	}()
	t.Cleanup(pc.close)

	attrs, err := windows.NewProcThreadAttributeList(1)
	if err != nil {
		t.Fatal(err)
	}
	defer attrs.Delete()
	if err := attrs.Update(windows.PROC_THREAD_ATTRIBUTE_PSEUDOCONSOLE, *(*unsafe.Pointer)(unsafe.Pointer(&hpc)), unsafe.Sizeof(hpc)); err != nil {
		t.Fatal(err)
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	cmdline, err := windows.UTF16PtrFromString(windows.ComposeCommandLine([]string{exe, "-test.run=^$"}))
	if err != nil {
		t.Fatal(err)
	}
	var env []uint16
	for _, kv := range append(os.Environ(), helperEnv+"=1", helperResultEnv+"="+resultFile) {
		env = append(env, windows.StringToUTF16(kv)...)
	}
	env = append(env, 0)
	var si windows.StartupInfoEx
	si.Cb = uint32(unsafe.Sizeof(si))
	si.ProcThreadAttributeList = attrs.List()
	var pi windows.ProcessInformation
	err = windows.CreateProcess(nil, cmdline, nil, nil, false,
		windows.EXTENDED_STARTUPINFO_PRESENT|windows.CREATE_UNICODE_ENVIRONMENT, &env[0], nil, &si.StartupInfo, &pi)
	if err != nil {
		t.Fatalf("cannot start the helper process: %v", err)
	}
	windows.CloseHandle(pi.Thread)
	pc.proc = pi.Process
	return pc
}

func (pc *pseudoConsole) text() string {
	pc.mu.Lock()
	defer pc.mu.Unlock()
	return pc.output.String()
}

func (pc *pseudoConsole) waitOutput(want string) {
	pc.t.Helper()
	deadline := time.Now().Add(20 * time.Second)
	for !strings.Contains(pc.text(), want) {
		if time.Now().After(deadline) {
			var code uint32
			_ = windows.GetExitCodeProcess(pc.proc, &code)
			pc.t.Fatalf("the helper did not print %q (exit code %d); output: %q", want, code, pc.text())
		}
		time.Sleep(50 * time.Millisecond)
	}
}

func (pc *pseudoConsole) send(s string) {
	pc.t.Helper()
	if _, err := pc.input.WriteString(s); err != nil {
		pc.t.Fatal(err)
	}
}

func (pc *pseudoConsole) waitExit() {
	pc.t.Helper()
	event, err := windows.WaitForSingleObject(pc.proc, 20000)
	if err != nil || event != windows.WAIT_OBJECT_0 {
		pc.t.Fatalf("the helper did not exit (event %#x, err %v); output: %q", event, err, pc.text())
	}
	var code uint32
	if err := windows.GetExitCodeProcess(pc.proc, &code); err != nil || code != 0 {
		pc.t.Fatalf("the helper exited with code %d (err %v); output: %q", code, err, pc.text())
	}
}

func (pc *pseudoConsole) close() {
	if pc.proc != 0 {
		_ = windows.TerminateProcess(pc.proc, 1)
		windows.CloseHandle(pc.proc)
		pc.proc = 0
	}
	if pc.hpc != 0 {
		// Closing the pseudo console ends the output pipe, which stops the reader.
		windows.ClosePseudoConsole(pc.hpc)
		pc.hpc = 0
	}
	select {
	case <-pc.drain:
	case <-time.After(10 * time.Second):
	}
	pc.input.Close()
}

func readHelperResult(t *testing.T, file string) map[string]string {
	t.Helper()
	data, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	res := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(string(data)), "\n") {
		k, v, _ := strings.Cut(line, "=")
		res[k] = strings.TrimRight(v, "\r")
	}
	return res
}

func TestPromptPasswordOnConPTY(t *testing.T) {
	result := filepath.Join(t.TempDir(), "result.txt")
	pc := startOnPseudoConsole(t, result)
	pc.waitOutput("Password:")
	pc.send(testSecret + "\r")
	pc.waitExit()
	res := readHelperResult(t, result)

	if res["ok"] != "true" || res["password"] != testSecret {
		t.Errorf("PromptPassword returned password %q, ok %s (err %q); want %q, true", res["password"], res["ok"], res["err"], testSecret)
	}
	if res["before"] != res["after"] {
		t.Errorf("console mode was %s before and %s after the prompt; want it restored", res["before"], res["after"])
	}
	if strings.Contains(pc.text(), testSecret) {
		t.Errorf("the typed password was echoed to the console: %q", pc.text())
	}
}

func TestPromptPasswordInterruptedOnConPTY(t *testing.T) {
	result := filepath.Join(t.TempDir(), "result.txt")
	pc := startOnPseudoConsole(t, result)
	pc.waitOutput("Password:")
	pc.send("\x03")
	pc.waitExit()
	res := readHelperResult(t, result)

	if res["interrupted"] != "true" || res["ok"] != "false" {
		t.Errorf("Ctrl+C gave ok %s, interrupted %s (err %q); want false, true", res["ok"], res["interrupted"], res["err"])
	}
	if res["before"] != res["after"] {
		t.Errorf("console mode was %s before and %s after Ctrl+C; want it restored", res["before"], res["after"])
	}
}

// Ctrl+Z ends the read as Ctrl+C does, but no Ctrl+C event follows it.
func TestPromptPasswordCtrlZOnConPTY(t *testing.T) {
	result := filepath.Join(t.TempDir(), "result.txt")
	pc := startOnPseudoConsole(t, result)
	pc.waitOutput("Password:")
	pc.send("\x1a\r")
	pc.waitExit()
	res := readHelperResult(t, result)

	if res["interrupted"] != "true" || res["ok"] != "false" {
		t.Errorf("Ctrl+Z gave ok %s, interrupted %s (err %q); want false, true", res["ok"], res["interrupted"], res["err"])
	}
	if res["before"] != res["after"] {
		t.Errorf("console mode was %s before and %s after Ctrl+Z; want it restored", res["before"], res["after"])
	}
}
