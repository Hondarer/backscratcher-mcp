//go:build linux

package server

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// A svc_control start that outlasts wait_sec returns in_progress with the state at that moment.
func TestSvcControlWaitLinux(t *testing.T) {
	dir := t.TempDir()
	script := `#!/bin/sh
for a; do
  case "$a" in
  show) printf 'Id=fake.service\nLoadState=loaded\nActiveState=activating\nSubState=start\n'; exit 0 ;;
  status) echo fake; exit 0 ;;
  start) sleep 30; exit 0 ;;
  esac
done
`
	if err := os.WriteFile(filepath.Join(dir, "systemctl"), []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	cs := connect(t)
	start := time.Now()
	out := testutil.Call[map[string]any](t, cs, "svc_control", map[string]any{"name": "fake", "action": "start", "user": true, "wait_sec": 1})
	service, _ := out["service"].(map[string]any)
	if out["in_progress"] != true || service["state"] != "starting" || time.Since(start) > 15*time.Second {
		t.Errorf("out %v after %v", out, time.Since(start))
	}
}
