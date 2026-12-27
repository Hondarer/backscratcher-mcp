package tools

import (
	"runtime"
	"slices"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func TestCapabilitiesAndTriage(t *testing.T) {
	p, err := policy.New(policy.Options{Tools: "files,search", ReadOnly: true, AllowReadPaths: []string{t.TempDir()}}, Catalog())
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Policy: p}
	Prepare(d)
	if c := d.capabilities["fs_read"]; !c.Available || !slices.Contains(c.Conditional, "path") || d.capabilities["fs_write"].Available {
		t.Fatal(d.capabilities)
	}
	if s := d.triageHelp(); !strings.Contains(s, "sys_get_info: available") || strings.Count(s, "not available") != 4 {
		t.Fatal(s)
	}
}

// The conditions name every check that can refuse a call, including those made in the handler.
func TestCapabilityConditions(t *testing.T) {
	conditions := func(opt policy.Options, name string) string {
		t.Helper()
		p, err := policy.New(opt, Catalog())
		if err != nil {
			t.Fatal(err)
		}
		d := &Deps{Policy: p}
		Prepare(d)
		return strings.Join(d.capabilities[name].Conditional, ",")
	}
	cron := ""
	if runtime.GOOS == "linux" {
		cron = "path"
	}
	hosts := policy.Options{AllowHosts: []string{"example.com"}}
	private := policy.Options{DenyPrivate: true}
	paths := policy.Options{AllowReadPaths: []string{t.TempDir()}}
	for _, tt := range []struct {
		opt        policy.Options
		name, want string
	}{
		{hosts, "net_check", "host"},
		{hosts, "net_request_http", "host"},
		{hosts, "net_exchange", "host"},
		{hosts, "container_list", "host"},
		{hosts, "container_logs", "host"},
		{hosts, "sched_list", ""},
		{private, "net_check", "host"},
		{private, "container_list", ""}, // the private ranges do not apply to Unix sockets
		{paths, "sched_list", cron},
		{paths, "fs_read", "path"},
		{paths, "container_list", ""},
		{policy.Options{}, "container_list", ""},
	} {
		if got := conditions(tt.opt, tt.name); got != tt.want {
			t.Errorf("%+v %s: %q, want %q", tt.opt, tt.name, got, tt.want)
		}
	}
}

func TestExecLimitIsTemporary(t *testing.T) {
	d := &Deps{}
	d.Cfg.MaxExec = 1
	release, err := d.acquireExec()
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if _, err := d.acquireExec(); failure.Cause(err) != failure.Temporary(failure.Unknown) {
		t.Errorf("%v: %+v", err, failure.Cause(err))
	}
}
