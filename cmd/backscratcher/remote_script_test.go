package main

import (
	"os/exec"
	"path/filepath"
	"testing"
)

// TestRemoteScriptRoute runs the offline test of remote.sh, which checks that route elements reach ssh as
// quoted host names and are never taken as options. It needs a POSIX sh.
func TestRemoteScriptRoute(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", ".agents", "skills", "backscratcher-connect", "tests", "remote.test.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(sh, script).CombinedOutput(); err != nil {
		t.Fatalf("remote.test.sh failed: %v\n%s", err, out)
	}
}

// TestDetectScript runs the offline test of detect.sh: Linux, macOS (rejected) and Windows with either default
// shell of sshd, the latter through a command sent with -EncodedCommand. It needs a POSIX sh, iconv and base64.
func TestDetectScript(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}
	script, err := filepath.Abs(filepath.Join("..", "..", ".agents", "skills", "backscratcher-connect", "tests", "detect.test.sh"))
	if err != nil {
		t.Fatal(err)
	}
	if out, err := exec.Command(sh, script).CombinedOutput(); err != nil {
		t.Fatalf("detect.test.sh failed: %v\n%s", err, out)
	}
}

// TestConnectTargetScripts runs the offline tests of target.sh (path and version checks) and of the commands that
// deploy.sh builds for a Windows target and for the default paths. They need a POSIX sh, iconv and base64.
func TestConnectTargetScripts(t *testing.T) {
	sh, err := exec.LookPath("sh")
	if err != nil {
		t.Skip("sh is not available")
	}
	for _, name := range []string{"target.test.sh", "deploy-targets.test.sh"} {
		script, err := filepath.Abs(filepath.Join("..", "..", ".agents", "skills", "backscratcher-connect", "tests", name))
		if err != nil {
			t.Fatal(err)
		}
		if out, err := exec.Command(sh, script).CombinedOutput(); err != nil {
			t.Fatalf("%s failed: %v\n%s", name, err, out)
		}
	}
}
