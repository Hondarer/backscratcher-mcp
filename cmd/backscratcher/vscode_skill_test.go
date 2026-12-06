package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestVSCodeSkillScriptsRequireProcps runs the offline test that the VS Code skill's target scripts stop
// when pgrep, pkill or ps is missing. The scripts are for Linux targets, and the test needs a POSIX sh.
func TestVSCodeSkillScriptsRequireProcps(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("the target scripts are for Linux")
	}
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", ".agents", "skills", "backscratcher-vscode-remote-ssh", "tests", "require.test.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(sh, script).CombinedOutput(); err != nil {
		for line := range strings.Lines(string(out)) {
			t.Log(strings.TrimRight(line, "\r\n"))
		}
		t.Fatalf("require.test.sh failed: %v", err)
	}
}
