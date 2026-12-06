package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TestProbeScriptQuoting runs the offline test of probe.sh, which checks that startup options such as
// --init-command reach the target shell intact. It needs a POSIX sh.
func TestProbeScriptQuoting(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", ".agents", "skills", "backscratcher-connect", "tests", "probe.test.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(sh, script).CombinedOutput(); err != nil {
		t.Fatalf("probe.test.sh failed: %v\n%s", err, out)
	}
}
