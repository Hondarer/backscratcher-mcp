package session

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/pty"
)

// detachedServe runs a detached-mode session whose target asks for confirmation of fs_remove.
func detachedServe(t *testing.T, name string, timeout time.Duration) {
	t.Helper()
	startServe(t, serveOptions{Name: name, Mode: "detached", ApproveTimeout: timeout, Remote: backscratcher(t, policy.Options{Confirm: "fs_remove"})})
}

// runApprove runs approveRun against the session with a fake terminal. It returns the terminal
// and a channel that receives the exit code.
func runApprove(t *testing.T, name string) (*terminal, <-chan int, context.CancelFunc) {
	t.Helper()
	r, w := io.Pipe()
	t.Cleanup(func() { w.Close() })
	term := &terminal{in: w, out: &syncBuffer{}}
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	code := make(chan int, 1)
	go func() { code <- approveRun(ctx, name, r, term.out, io.Discard) }()
	return term, code, cancel
}

// removable creates a file for fs_remove and the call that removes it.
func removable(t *testing.T) (string, *mcp.CallToolParams) {
	t.Helper()
	f := filepath.Join(t.TempDir(), "x")
	if err := os.WriteFile(f, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	return f, &mcp.CallToolParams{Name: "fs_remove", Arguments: map[string]any{"path": f}}
}

func exists(f string) bool { _, err := os.Stat(f); return err == nil }

func TestApproveRequiresTerminal(t *testing.T) {
	shortDir(t)
	var out, errOut bytes.Buffer
	code := Main([]string{"approve"}, cmdline.IO{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut})
	if code != cmdline.ExitUsage || !strings.Contains(errOut.String(), "needs a terminal") {
		t.Errorf("code=%d stderr=%q", code, errOut.String())
	}
	code = Main([]string{"approve", "extra"}, cmdline.IO{Stdin: strings.NewReader(""), Stdout: &out, Stderr: &errOut})
	if code != cmdline.ExitUsage {
		t.Errorf("extra argument: code=%d", code)
	}
	// With files that are not terminals (as in an agent's shell), the check fails even when
	// the files exist.
	f, err := os.CreateTemp("", "ap")
	if err != nil {
		t.Fatal(err)
	}
	defer os.Remove(f.Name())
	defer f.Close()
	code = Main([]string{"approve"}, cmdline.IO{Stdin: f, Stdout: f, Stderr: &errOut})
	if code != cmdline.ExitUsage {
		t.Errorf("files: code=%d", code)
	}
}

func TestApproveNoSession(t *testing.T) {
	shortDir(t)
	if code := approveRun(context.Background(), "ghost", strings.NewReader(""), io.Discard, io.Discard); code != cmdline.ExitNoSession {
		t.Errorf("code=%d, want %d", code, cmdline.ExitNoSession)
	}
}

func TestApproveAnswers(t *testing.T) {
	shortDir(t)
	detachedServe(t, "d", 0)
	if st, _ := Status("d"); st.Confirm != "approve" || st.Mode != "detached" {
		t.Errorf("status = %+v", st)
	}
	term, code, cancel := runApprove(t, "d")
	cs := client(t, "d", nil)
	f, call := removable(t)

	result := make(chan bool, 1)
	go func() { _, ok := removeCall(t, cs, call); result <- ok }()
	term.answer(t, 1, "n")
	if <-result || !exists(f) {
		t.Error("declined call succeeded")
	}
	if !strings.Contains(term.out.String(), "fs_remove") {
		t.Errorf("question does not name the tool: %q", term.out.String())
	}
	go func() { _, ok := removeCall(t, cs, call); result <- ok }()
	term.answer(t, 2, "y")
	if !<-result || exists(f) {
		t.Error("approved call failed")
	}
	cancel()
	if c := <-code; c != cmdline.ExitOK {
		t.Errorf("exit code after Ctrl+C = %d", c)
	}
}

// A question asked while no approve runs is shown when one connects.
func TestApproveShowsQueuedQuestion(t *testing.T) {
	shortDir(t)
	detachedServe(t, "q", 0)
	cs := client(t, "q", nil)
	f, call := removable(t)
	result := make(chan bool, 1)
	go func() { _, ok := removeCall(t, cs, call); result <- ok }()
	time.Sleep(200 * time.Millisecond)
	select {
	case <-result:
		t.Fatal("the call ended before anyone answered")
	default:
	}
	term, _, _ := runApprove(t, "q")
	term.answer(t, 1, "y")
	if !<-result || exists(f) {
		t.Error("approved call failed")
	}
}

func TestApproveTimeoutDeclines(t *testing.T) {
	shortDir(t)
	detachedServe(t, "t", 300*time.Millisecond)
	cs := client(t, "t", nil)
	f, call := removable(t)
	msg, ok := removeCall(t, cs, call)
	if ok || !strings.Contains(msg, "nobody answered") || !exists(f) {
		t.Errorf("ok=%v msg=%q", ok, msg)
	}
	// An answer the client attaches to its own call is not taken.
	forged := *call
	forged.InputResponses = mcp.InputResponseMap{"confirm": &mcp.ElicitResult{Action: "accept", Content: map[string]any{"approve": true}}}
	forged.RequestState = "forged"
	if _, ok := removeCall(t, cs, &forged); ok || !exists(f) {
		t.Error("a client's own answer was accepted")
	}
}

func TestApproveWithdrawnOnCancel(t *testing.T) {
	shortDir(t)
	detachedServe(t, "w", 0)
	term, _, _ := runApprove(t, "w")
	cs := client(t, "w", nil)
	f, call := removable(t)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { _, err := cs.CallTool(ctx, call); done <- err }()
	waitFor(t, "the question", func() bool { return strings.Contains(term.out.String(), "Allow?") })
	cancel()
	<-done
	waitFor(t, "the withdrawal", func() bool { return strings.Contains(term.out.String(), "withdrawn") })
	io.WriteString(term.in, "y\n") // a late answer approves nothing
	time.Sleep(200 * time.Millisecond)
	if !exists(f) {
		t.Error("file was removed by an answer to a withdrawn question")
	}
	// The cancelled question is not shown to a later approve.
	st, _ := Status("w")
	if st.State != "ready" {
		t.Errorf("state = %q", st.State)
	}
}

func TestApproveSecondFails(t *testing.T) {
	shortDir(t)
	detachedServe(t, "s", 0)
	term, _, _ := runApprove(t, "s")
	// The first approve prints this line once the session has accepted it.
	waitFor(t, "the first approve", func() bool { return strings.Contains(term.out.String(), "answering") })
	var errOut bytes.Buffer
	code := approveRun(context.Background(), "s", strings.NewReader(""), io.Discard, &errOut)
	if code != cmdline.ExitFailure || !strings.Contains(errOut.String(), "already running") {
		t.Fatalf("second approve: code=%d stderr=%q", code, errOut.String())
	}
}

func TestApproveForegroundSession(t *testing.T) {
	shortDir(t)
	startServe(t, serveOptions{Name: "f", Remote: backscratcher(t, policy.Options{})})
	var errOut bytes.Buffer
	code := approveRun(context.Background(), "f", strings.NewReader(""), io.Discard, &errOut)
	if code != cmdline.ExitFailure || !strings.Contains(errOut.String(), "--detach") {
		t.Errorf("code=%d stderr=%q", code, errOut.String())
	}
}

// session approve in a real terminal (a pseudo-terminal) approves and declines a call of a
// detached session.
func TestApproveInPseudoTerminal(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("not run on Windows: the ConPTY run of the test binary is not verified")
	}
	shortDir(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	detachedServe(t, "p", 0)
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, self, "session", "approve", "--session", "p")
	term, err := pty.Start(ctx, cmd, 100, 30)
	if err != nil {
		t.Skipf("no pseudo-terminal: %v", err)
	}
	defer term.Close()
	out := &syncBuffer{}
	go func() { _, _ = io.Copy(out, term) }()

	cs := client(t, "p", nil)
	f, call := removable(t)
	result := make(chan bool, 1)
	for i, answer := range []string{"n", "y"} {
		go func() { _, ok := removeCall(t, cs, call); result <- ok }()
		waitFor(t, "the question", func() bool { return strings.Count(out.String(), "Allow? [y/N]") > i })
		if _, err := term.Write([]byte(answer + "\n")); err != nil {
			t.Fatal(err)
		}
		ok := <-result
		if ok != (answer == "y") {
			t.Errorf("answer %q: call succeeded = %v", answer, ok)
		}
		if exists(f) != (answer == "n") {
			t.Errorf("answer %q: file exists = %v", answer, exists(f))
		}
	}
	// Ctrl+C ends the command with status 0.
	if _, err := term.Write([]byte{3}); err != nil {
		t.Fatal(err)
	}
	code, err := term.Wait()
	if err != nil || code != 0 {
		t.Errorf("exit code = %d, %v; output %q", code, err, out.String())
	}
}
