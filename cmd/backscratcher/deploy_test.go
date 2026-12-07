package main

import (
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestDeployScriptKeepsABinaryOnACutOffTransfer runs the offline test of deploy.sh, which checks that a
// transfer that was cut off does not replace a working binary. It needs a POSIX sh.
func TestDeployScriptKeepsABinaryOnACutOffTransfer(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", ".agents", "skills", "backscratcher-connect", "tests", "deploy.test.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(sh, script).CombinedOutput(); err != nil {
		// One call per line: the CI log keeps only the first line of a message.
		for line := range strings.Lines(string(out)) {
			t.Log(strings.TrimRight(line, "\r\n"))
		}
		t.Fatalf("deploy.test.sh failed: %v", err)
	}
}

// TestConnectUninstallAndStatusScripts runs the offline tests of uninstall.sh (what is removed with and
// without --purge) and status.sh (the versions side by side). They need a POSIX sh.
func TestConnectUninstallAndStatusScripts(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}
	for _, name := range []string{"uninstall.test.sh", "status.test.sh"} {
		script, err := filepath.Abs(filepath.Join("..", "..", ".agents", "skills", "backscratcher-connect", "tests", name))
		if err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(sh, script).CombinedOutput(); err != nil {
			for line := range strings.Lines(string(out)) {
				t.Log(strings.TrimRight(line, "\r\n"))
			}
			t.Fatalf("%s failed: %v", name, err)
		}
	}
}
