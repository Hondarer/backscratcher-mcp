package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestProbeScriptQuoting runs the offline test of probe.sh, which checks that startup options that need
// quoting are passed as --args-b64 made by the local backscratcher (a build of this package) and plain
// options as they are. It needs a POSIX sh.
func TestProbeScriptQuoting(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", ".agents", "skills", "backscratcher-connect", "tests", "probe.test.sh"))
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(sh, script)
	cmd.Env = append(os.Environ(), "BACKSCRATCHER_BRIDGE="+build(t))
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("probe.test.sh failed: %v\n%s", err, out)
	}
}
