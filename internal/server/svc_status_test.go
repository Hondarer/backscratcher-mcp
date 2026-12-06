package server

import (
	"runtime"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// svc_status is read-only: it needs no confirmation under --confirm destructive, and it reports a
// service the host always runs. svc_control only changes services.
func TestSvcStatus(t *testing.T) {
	cs := connectWith(t, policy.Options{Confirm: "destructive"}, nil)
	if msg := testutil.CallErr(t, cs, "svc_status", map[string]any{"name": "backscratcher-no-such-service"}); strings.Contains(msg, "requires confirmation") {
		t.Errorf("svc_status asked for confirmation: %s", msg)
	}

	name := map[string]string{"linux": "systemd-journald", "windows": "EventLog"}[runtime.GOOS]
	if name == "" {
		t.Skip("services are managed on Linux and Windows only")
	}
	if msg := testutil.CallErr(t, connect(t), "svc_control", map[string]any{"name": "nginx", "action": "status"}); !strings.Contains(msg, "use svc_status") {
		t.Errorf("svc_control action status: %s", msg)
	}
	got := testutil.Call[struct {
		Service struct {
			Name  string `json:"name"`
			State string `json:"state"`
		} `json:"service"`
		Properties map[string]string `json:"properties"`
	}](t, connectWith(t, policy.Options{ReadOnly: true}, nil), "svc_status", map[string]any{"name": name})
	if got.Service.State != "running" || len(got.Properties) == 0 {
		t.Fatalf("svc_status %s: %+v", name, got)
	}
}
