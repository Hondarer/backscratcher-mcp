package tools

import (
	"context"
	"os/exec"
	"strings"
	"testing"
)

// daemon-reload runs without a unit name.
func TestSvcControlDaemonReloadUser(t *testing.T) {
	if err := exec.Command("systemctl", "--user", "show-environment").Run(); err != nil {
		t.Skipf("no user service manager: %v", err)
	}
	d := newSessionEnvDeps(t)
	_, out, err := d.svcControl(context.Background(), nil, SvcControlInput{Action: "daemon-reload", User: true})
	if err != nil || out.Service != nil {
		t.Errorf("out %+v, err %v", out, err)
	}
	if _, _, err := d.svcControl(context.Background(), nil, SvcControlInput{Name: "x", Action: "daemon-reload", User: true}); err == nil || !strings.Contains(err.Error(), "leave name empty") {
		t.Errorf("daemon-reload with a name: %v", err)
	}
}
