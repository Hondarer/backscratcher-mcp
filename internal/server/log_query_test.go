//go:build linux || windows

package server

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// log_query with grep finds an entry far behind the newest ones, reading the log page by page.
func TestLogQueryGrepScansBack(t *testing.T) {
	mark := fmt.Sprintf("backscratcher-mark-%d", time.Now().UnixNano())
	const fillers = 2500
	args := map[string]any{"grep": mark, "max_entries": 1, "timeout_sec": 120}
	if runtime.GOOS == "windows" {
		script := fmt.Sprintf(`$ErrorActionPreference='Stop'; Write-EventLog -LogName Application -Source 'Windows Error Reporting' -EventId 999 -EntryType Information -Message '%s'; 1..%d | ForEach-Object { Write-EventLog -LogName Application -Source 'Windows Error Reporting' -EventId 999 -EntryType Information -Message "backscratcher filler $_" }`, mark, fillers)
		if out, err := exec.Command("powershell", "-NoProfile", "-Command", script).CombinedOutput(); err != nil {
			t.Skipf("cannot write events: %v %s", err, out)
		}
		args["log"] = "Application"
	} else {
		if err := exec.Command("journalctl", "--no-pager", "-n", "1").Run(); err != nil {
			t.Skipf("journalctl is not usable: %v", err)
		}
		lines := mark + "\n" + strings.Repeat("backscratcher filler\n", fillers)
		f := filepath.Join(t.TempDir(), "lines")
		os.WriteFile(f, []byte(lines), 0o644)
		if out, err := exec.Command("logger", "-t", "backscratcher-test", "-f", f).CombinedOutput(); err != nil {
			t.Skipf("logger: %v %s", err, out)
		}
		time.Sleep(2 * time.Second) // journald stores the lines asynchronously
	}
	cs := connect(t)
	out := testutil.Call[struct {
		Entries []struct {
			Message string `json:"message"`
		} `json:"entries"`
		Scanned    int  `json:"scanned"`
		Incomplete bool `json:"incomplete"`
	}](t, cs, "log_query", args)
	if len(out.Entries) != 1 || !strings.Contains(out.Entries[0].Message, mark) || out.Scanned <= fillers || out.Incomplete {
		t.Errorf("entries %v, scanned %d, incomplete %v", out.Entries, out.Scanned, out.Incomplete)
	}
}
