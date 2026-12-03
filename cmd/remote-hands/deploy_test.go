package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TestDeployScriptKeepsABinaryOnACutOffTransfer runs the offline test of deploy.sh, which checks that a
// transfer that was cut off does not replace a working binary. It needs a POSIX sh.
func TestDeployScriptKeepsABinaryOnACutOffTransfer(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", ".agents", "skills", "remote-hands-connect", "tests", "deploy.test.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(sh, script).CombinedOutput(); err != nil {
		t.Fatalf("deploy.test.sh failed: %v\n%s", err, out)
	}
}
