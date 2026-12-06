package tools

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

// System units are changed only where BACKSCRATCHER_TEST_SYSTEM_UNITS=1 is set (CI ubuntu-latest), so
// that the test does not touch a developer's machine. The units live under /run/systemd/system and
// are removed afterwards.
func TestSvcControlSystemUnit(t *testing.T) {
	if os.Getenv("BACKSCRATCHER_TEST_SYSTEM_UNITS") != "1" {
		t.Skip("set BACKSCRATCHER_TEST_SYSTEM_UNITS=1 to change system units")
	}
	if exec.Command("sudo", "-n", "true").Run() != nil {
		t.Skip("needs sudo without a password")
	}
	out, _ := exec.Command("systemctl", "is-system-running").Output()
	if s := strings.TrimSpace(string(out)); s != "running" && s != "degraded" {
		t.Skipf("systemd is not running the system (%q)", s)
	}
	if v, err := exec.Command("systemctl", "--version").Output(); err == nil {
		t.Logf("%s", strings.SplitN(string(v), "\n", 2)[0])
	}
	sudo := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("sudo", append([]string{"-n"}, args...)...).CombinedOutput(); err != nil {
			t.Fatalf("sudo %v: %v %s", args, err, out)
		}
	}
	prefix := fmt.Sprintf("backscratcher-test-%d-", os.Getpid())
	units := map[string]string{
		"run":  "[Service]\nType=simple\nExecStart=/bin/sleep 300\n",
		"fail": "[Service]\nType=oneshot\nExecStart=/bin/false\n",
		"slow": "[Service]\nType=oneshot\nExecStartPre=/bin/sleep 5\nExecStart=/bin/true\n",
	}
	dir := t.TempDir()
	var names []string
	for role, body := range units {
		name := prefix + role + ".service"
		names = append(names, name)
		src := filepath.Join(dir, name)
		if err := os.WriteFile(src, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
		sudo("install", "-m", "0644", src, "/run/systemd/system/"+name)
	}
	t.Cleanup(func() {
		for _, n := range names {
			exec.Command("sudo", "-n", "systemctl", "stop", n).Run()
			exec.Command("sudo", "-n", "systemctl", "unmask", n).Run()
			exec.Command("sudo", "-n", "rm", "-f", "/run/systemd/system/"+n).Run()
		}
		exec.Command("sudo", "-n", "systemctl", "daemon-reload").Run()
		for _, n := range names {
			exec.Command("sudo", "-n", "systemctl", "reset-failed", n).Run()
		}
	})
	d := newSessionEnvDeps(t)
	ctx := context.Background()
	control := func(name, action string, wait int) (SvcControlOutput, error) {
		_, out, err := d.svcControl(ctx, nil, SvcControlInput{Name: name, Action: action, Sudo: true, WaitSec: wait})
		return out, err
	}
	state := func(out SvcControlOutput) string {
		if out.Service == nil {
			return ""
		}
		return out.Service.State
	}

	if out, err := control("", "daemon-reload", 0); err != nil || out.Service != nil {
		t.Fatalf("daemon-reload: out %+v, err %v", out, err)
	}
	run, fail, slow := prefix+"run.service", prefix+"fail.service", prefix+"slow.service"
	if out, err := control(run, "start", 0); err != nil || state(out) != "running" {
		t.Fatalf("start: state %q, err %v", state(out), err)
	}
	if out, err := control(run, "mask", 0); err != nil || out.Properties["UnitFileState"] != "masked" {
		t.Errorf("mask: properties %v, err %v", out.Properties, err)
	}
	if out, err := control(run, "unmask", 0); err != nil || out.Properties["UnitFileState"] == "masked" || out.Properties["LoadState"] == "masked" {
		t.Errorf("unmask: properties %v, err %v", out.Properties, err)
	}
	if out, err := control(run, "stop", 0); err != nil || state(out) != "stopped" {
		t.Errorf("stop: state %q, err %v", state(out), err)
	}
	if _, err := control(fail, "start", 0); err == nil || !strings.Contains(err.Error(), "failed") {
		t.Errorf("start of a failing unit: err %v", err)
	}
	if _, out, err := d.svcStatus(ctx, nil, SvcStatusInput{Name: fail}); err != nil || out.Service.State != "failed" {
		t.Errorf("status after the failure: %+v, err %v", out.Service, err)
	}
	if out, err := control(fail, "reset-failed", 0); err != nil || state(out) != "stopped" {
		t.Errorf("reset-failed: state %q, err %v", state(out), err)
	}
	if out, err := control(slow, "start", 1); err != nil || !out.InProgress || state(out) != "starting" {
		t.Errorf("start with wait_sec 1: in_progress %v, state %q, err %v", out.InProgress, state(out), err)
	}
}
