package tools

import (
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
	"github.com/hondarer/backscratcher-mcp/internal/sessionenv"
)

// exec_run and job_start select the cgo resolver of Go programs while the preload adapter is in use,
// and keep a netdns the user chose in the session environment or in the call's env.
func TestWithGoDebug(t *testing.T) {
	for _, tc := range []struct {
		name      string
		adapter   bool
		process   string // GODEBUG of the backscratcher process
		session   map[string]string
		callEnv   map[string]string
		want      string
		wantUnset bool
	}{
		{name: "added", adapter: true, want: "netdns=cgo"},
		{name: "appended to the process value", adapter: true, process: "x=1", want: "x=1,netdns=cgo"},
		{name: "appended to the session value", adapter: true, process: "x=1", session: map[string]string{"GODEBUG": "y=2"}, want: "y=2,netdns=cgo"},
		{name: "user netdns in the session", adapter: true, session: map[string]string{"GODEBUG": "netdns=go"}, want: "netdns=go"},
		{name: "appended to the call value", adapter: true, callEnv: map[string]string{"GODEBUG": "z=3"}, want: "z=3,netdns=cgo"},
		{name: "user netdns in the call", adapter: true, session: map[string]string{"GODEBUG": "y=2"}, callEnv: map[string]string{"GODEBUG": "netdns=go+1"}, want: "netdns=go+1"},
		{name: "empty call value", adapter: true, callEnv: map[string]string{"GODEBUG": ""}, want: "netdns=cgo"},
		{name: "no adapter", adapter: false, process: "x=1", want: "x=1"},
		{name: "no adapter, nothing set", adapter: false, wantUnset: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("GODEBUG", tc.process)
			pol, err := policy.New(policy.Options{}, nil)
			if err != nil {
				t.Fatal(err)
			}
			d := &Deps{Cfg: config.Default(), Policy: pol, SessionEnv: sessionenv.NewStore(), DNS: &remotedns.Target{}}
			if tc.adapter {
				d.DNS = &remotedns.Target{Library: "adapter.so", Socket: "dns.sock"}
			}
			if tc.session != nil {
				d.SessionEnv.Replace(&sessionenv.Snapshot{Set: tc.session})
			}
			env := proc.Environment(d.withGoDebug(d.withSessionEnv(d.procSpec(CommandSpec{Env: tc.callEnv}))))
			if tc.wantUnset {
				if tc.process == "" && envValue(env, "GODEBUG") != "" {
					t.Fatalf("GODEBUG = %q", envValue(env, "GODEBUG"))
				}
				return
			}
			if got := envValue(env, "GODEBUG"); got != tc.want {
				t.Fatalf("GODEBUG = %q, want %q", got, tc.want)
			}
		})
	}
}
