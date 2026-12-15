package session

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/cmdline"
)

// session start without --session takes its name from $BACKSCRATCHER_SESSION, like the other
// subcommands.
func TestStartUsesEnvName(t *testing.T) {
	shortDir(t)
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	const name = "fromenv"
	t.Setenv(EnvName, name)
	t.Cleanup(func() { runSession("stop") })
	code, stdout, stderr := runSession("start", "--detach", "--idle-timeout", "10m", "--", self, logTargetArg, "m")
	if code != cmdline.ExitOK {
		t.Fatalf("start: code=%d stdout=%s stderr=%s", code, stdout, stderr)
	}
	var st State
	if err := json.Unmarshal([]byte(stdout), &st); err != nil || st.Name != name {
		t.Fatalf("state = %+v (%v), want name %q", st, err, name)
	}
	if code, _, stderr := runSession("stop"); code != cmdline.ExitOK {
		t.Fatalf("stop: code=%d stderr=%s", code, stderr)
	}
}

func TestStartRejectsInvalidEnvName(t *testing.T) {
	shortDir(t)
	t.Setenv(EnvName, "bad name")
	code, _, stderr := runSession("start", "--", "x")
	if code != cmdline.ExitUsage || !strings.Contains(stderr, "invalid session name") {
		t.Fatalf("code=%d stderr=%q", code, stderr)
	}
}
