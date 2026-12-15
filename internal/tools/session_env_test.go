package tools

import (
	"context"
	"encoding/json"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/jobs"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

func TestSessionEnvironmentIsAppliedByExecRunAndJobStart(t *testing.T) {
	d := newSessionEnvDeps(t)
	d.SessionEnv.Replace(&sessionenv.Snapshot{Set: map[string]string{"BACKSCRATCHER_SESSIONENV_PATH": "session-value"}})

	shell, command := sessionEnvPrintCommand()
	_, result, err := d.execRun(context.Background(), nil, CommandSpec{Shell: shell, Command: command})
	if err != nil {
		t.Fatalf("execRun() error = %v", err)
	}
	if got := strings.TrimSpace(result.Stdout); got != "session-value" {
		t.Fatalf("execRun() stdout = %q, want session-value", got)
	}

	_, status, err := d.jobStart(context.Background(), nil, JobStartInput{CommandSpec: CommandSpec{Shell: shell, Command: command}})
	if err != nil {
		t.Fatalf("jobStart() error = %v", err)
	}
	job, err := d.Jobs.Get(status.ID)
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-job.Done():
	case <-time.After(5 * time.Second):
		t.Fatal("job did not finish")
	}
	output, _, _ := job.Read(0, 1024)
	if got := strings.TrimSpace(output); got != "session-value" {
		t.Fatalf("job_start output = %q, want session-value", got)
	}
}

func TestWithSessionEnvOrderAndRemoval(t *testing.T) {
	pol, err := policy.New(policy.Options{UnsetEnv: []string{
		"SESSIONENV_DROP", "BACKSCRATCHER_DNS_SOCKET", "HTTPS_PROXY", "https_proxy",
	}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{
		Cfg:        config.Default(),
		Policy:     pol,
		Proxy:      &clientproxy.Target{URL: "http://automatic.proxy"},
		DNS:        &remotedns.Target{Library: "automatic-dns", Socket: "dns-socket"},
		SessionEnv: sessionenv.NewStore(),
	}
	d.SessionEnv.Replace(&sessionenv.Snapshot{
		Set: map[string]string{
			"HTTP_PROXY":      "session-proxy",
			"LD_PRELOAD":      "session-preload",
			"SESSIONENV_DROP": "session-value",
			"SESSIONENV_KEEP": "kept-value",
		},
		Unset: []string{"SESSIONENV_REMOVE"},
	})
	t.Setenv("SESSIONENV_REMOVE", "base-value")

	automaticEnv := proc.Environment(d.withSessionEnv(d.procSpec(CommandSpec{})))
	if got := envValue(automaticEnv, "HTTP_PROXY"); got != "http://automatic.proxy" {
		t.Errorf("automatic HTTP_PROXY = %q, want proxy overlay after the session snapshot", got)
	}
	if got := envValue(automaticEnv, "LD_PRELOAD"); got != "automatic-dns session-preload" {
		t.Errorf("automatic LD_PRELOAD = %q, want DNS overlay after the session snapshot", got)
	}

	spec := d.withSessionEnv(d.procSpec(CommandSpec{Env: map[string]string{
		"HTTP_PROXY":      "call-proxy",
		"SESSIONENV_DROP": "call-value",
	}}))
	env := proc.Environment(spec)
	if got := envValue(env, "HTTP_PROXY"); got != "call-proxy" {
		t.Errorf("HTTP_PROXY = %q, want call-proxy", got)
	}
	if got := envValue(env, "LD_PRELOAD"); got != "automatic-dns session-preload" {
		t.Errorf("LD_PRELOAD = %q, want DNS overlay after session snapshot", got)
	}
	if got := envValue(env, "SESSIONENV_KEEP"); got != "kept-value" {
		t.Errorf("SESSIONENV_KEEP = %q, want kept-value", got)
	}
	if got := envValue(env, "SESSIONENV_DROP"); got != "call-value" {
		t.Errorf("SESSIONENV_DROP = %q, want caller env to override --unset-env", got)
	}
	for _, name := range []string{"SESSIONENV_REMOVE", "BACKSCRATCHER_DNS_SOCKET", "HTTPS_PROXY", "https_proxy"} {
		if hasEnv(env, name) {
			t.Errorf("%s remains in child environment", name)
		}
	}
}

func TestSessionEnvOnlyWrapsCommandToolSpecs(t *testing.T) {
	d := newSessionEnvDeps(t)
	t.Setenv("BACKSCRATCHER_SESSIONENV_PATH", "host-value")
	d.SessionEnv.Replace(&sessionenv.Snapshot{Set: map[string]string{"BACKSCRATCHER_SESSIONENV_PATH": "session-value"}})

	baseSpec := d.procSpec(CommandSpec{})
	if baseSpec.EnvFilter != nil {
		t.Fatal("procSpec() unexpectedly set an environment filter without proxy, DNS, or policy filtering")
	}
	if got := envValue(proc.Environment(baseSpec), "BACKSCRATCHER_SESSIONENV_PATH"); got != "host-value" {
		t.Fatalf("procSpec environment = %q, want the host value", got)
	}
	wrapped := d.withSessionEnv(d.commandSpec(CommandSpec{}, false, textenc.UTF8))
	if got := envValue(proc.Environment(wrapped), "BACKSCRATCHER_SESSIONENV_PATH"); got != "session-value" {
		t.Fatalf("command tool environment = %q, want the session value", got)
	}
}

func TestWithSessionEnvEmptySnapshotLeavesFilterNil(t *testing.T) {
	d := newSessionEnvDeps(t)
	spec := proc.Spec{Command: "unused"}
	got := d.withSessionEnv(spec)
	if got.EnvFilter != nil {
		t.Fatal("withSessionEnv() set EnvFilter for an empty snapshot")
	}
}

func newSessionEnvDeps(t *testing.T) *Deps {
	t.Helper()
	shell := "sh"
	if runtime.GOOS == "windows" {
		shell = "cmd"
	}
	d := &Deps{
		Cfg:          config.Default(),
		Policy:       policy.Unrestricted(),
		Jobs:         jobs.NewManager(shell, 1<<20),
		DefaultShell: shell,
		SessionEnv:   sessionenv.NewStore(),
	}
	t.Cleanup(func() { d.Jobs.StopAll(time.Second) })
	return d
}

func sessionEnvPrintCommand() (shell, command string) {
	if runtime.GOOS == "windows" {
		return "cmd", "echo %BACKSCRATCHER_SESSIONENV_PATH%"
	}
	return "sh", "printf '%s' \"$BACKSCRATCHER_SESSIONENV_PATH\""
}

func envValue(env []string, name string) string {
	for _, entry := range env {
		key, value, ok := strings.Cut(entry, "=")
		if ok && envNameEqual(key, name) {
			return value
		}
	}
	return ""
}

func hasEnv(env []string, name string) bool {
	for _, entry := range env {
		key, _, ok := strings.Cut(entry, "=")
		if ok && envNameEqual(key, name) {
			return true
		}
	}
	return false
}

func envNameEqual(a, b string) bool {
	if runtime.GOOS == "windows" {
		return strings.EqualFold(a, b)
	}
	return a == b
}

// sys_get_info reports remote_dns_fallback only when --remote-dns-fallback is on.
func TestSysGetInfoRemoteDNSFallback(t *testing.T) {
	for _, fallback := range []bool{false, true} {
		d := newSessionEnvDeps(t)
		d.DNS = &remotedns.Target{Library: "adapter", Socket: "dns-socket", Fallback: fallback}
		_, info, err := d.sysGetInfo(context.Background(), nil, SysGetInfoInput{})
		if err != nil {
			t.Fatal(err)
		}
		b, err := json.Marshal(info)
		if err != nil {
			t.Fatal(err)
		}
		if got := strings.Contains(string(b), `"remote_dns_fallback":true`); got != fallback || (!fallback && strings.Contains(string(b), "remote_dns_fallback")) {
			t.Fatalf("fallback %t: %s", fallback, b)
		}
	}
}
