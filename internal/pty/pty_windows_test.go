package pty

import (
	"context"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"sync"
	"testing"
	"time"
)

// Time limits of TestConPTY. On windows-latest in CI, the prompt arrived within 3.42 s in 200 runs
// of the test alone and within 1.04 s in 200 runs alongside the tests of the other packages; the
// slowest runs were the first PowerShell start in a job. The limits leave a wide margin over those
// times for a loaded runner.
const (
	conptyPromptWait  = 60 * time.Second // from the start of the shell to the prompt
	conptyTestTimeout = 90 * time.Second // the whole case, including the exit and the end of the output
)

// TestConPTY verifies interactive prompt/input handling and stdout capture over ConPTY for cmd and PowerShell.
// It logs the time to the first output and to the prompt; a failure to see the prompt reports both.
func TestConPTY(t *testing.T) {
	for _, argv := range [][]string{
		{"cmd", "/v:on", "/c", "set /p n=name? & echo hello !n!"},
		{"powershell", "-NoProfile", "-Command", "$n = Read-Host 'name'; Write-Output \"hello $n\""},
	} {
		t.Run(argv[0], func(t *testing.T) {
			ctx, cancel := context.WithTimeout(context.Background(), conptyTestTimeout)
			defer cancel()
			start := time.Now()
			term, err := Start(ctx, exec.CommandContext(ctx, argv[0], argv[1:]...), 80, 25)
			if err != nil {
				t.Fatal(err)
			}
			defer term.Close()
			var mu sync.Mutex
			var buf strings.Builder
			var firstOutput time.Duration // time from Start to the first output; 0 until then
			done := make(chan struct{})
			go func() {
				defer close(done)
				b := make([]byte, 4096)
				for {
					n, err := term.Read(b)
					mu.Lock()
					if n > 0 && firstOutput == 0 {
						firstOutput = time.Since(start)
					}
					buf.Write(b[:n])
					mu.Unlock()
					if err != nil {
						return
					}
				}
			}()
			output := func() string {
				mu.Lock()
				defer mu.Unlock()
				return buf.String()
			}
			firstOutputTime := func() time.Duration {
				mu.Lock()
				defer mu.Unlock()
				return firstOutput
			}
			deadline := start.Add(conptyPromptWait)
			for !strings.Contains(output(), "name") {
				if time.Now().After(deadline) {
					first := "no output"
					if d := firstOutputTime(); d > 0 {
						first = fmt.Sprintf("first output after %v", d)
					}
					t.Fatalf("prompt not seen after %v (%s): %q", time.Since(start), first, output())
				}
				time.Sleep(100 * time.Millisecond)
			}
			t.Logf("first output after %v, prompt after %v", firstOutputTime(), time.Since(start))
			io.WriteString(term, "bob\r")
			if code, err := term.Wait(); err != nil || code != 0 {
				t.Errorf("exit %d, %v", code, err)
			}
			select {
			case <-done:
			case <-time.After(10 * time.Second):
				t.Fatal("output did not end")
			}
			if !strings.Contains(output(), "hello bob") {
				t.Errorf("output = %q", output())
			}
		})
	}
}
