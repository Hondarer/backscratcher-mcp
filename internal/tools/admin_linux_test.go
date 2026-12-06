package tools

import (
	"slices"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func TestJournalArgs(t *testing.T) {
	argv, err := journalArgs(LogQueryInput{MaxEntries: 10, Unit: "ssh", User: true, Log: "kernel", Priority: "error"})
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"journalctl", "--no-pager", "-o", "json", "--user", "--user-unit", "ssh", "-k", "-p", "err"}
	if !slices.Equal(argv, want) {
		t.Errorf("argv = %q, want %q", argv, want)
	}
	for _, in := range []LogQueryInput{{MaxEntries: 1, EventID: 4624}, {MaxEntries: 1, Log: "Security"}, {MaxEntries: 1, Priority: "loud"}} {
		if _, err := journalArgs(in); err == nil {
			t.Errorf("%+v should be rejected", in)
		}
	}
}

func TestJournalEntry(t *testing.T) {
	line := `{"__CURSOR":"s=1;i=2","MESSAGE":[104,105],"__REALTIME_TIMESTAMP":"1700000000000000","PRIORITY":"3","_SYSTEMD_UNIT":"ssh.service","SYSLOG_IDENTIFIER":"sshd","_PID":"42"}`
	e, cur, ok := journalEntry([]byte(line))
	if !ok || cur != "s=1;i=2" || e.Message != "hi" || e.Priority != "err" || e.PID != 42 || e.Source != "sshd ssh.service" || !strings.HasPrefix(e.Time, "2023-11-1") {
		t.Errorf("entry = %+v, %v", e, ok)
	}
	if _, _, ok := journalEntry([]byte("not json")); ok {
		t.Error("invalid JSON should be skipped")
	}
}

// The administrative tools start systemctl, journalctl and (with sudo) kill, so --allow-command applies to them.
func TestAdminToolsFollowAllowCommand(t *testing.T) {
	inputs := map[string]any{
		"svc_list":    SvcListInput{},
		"svc_control": SvcControlInput{Name: "nginx", Action: "restart"},
		"log_query":   LogQueryInput{Unit: "nginx"},
		"proc_kill":   ProcKillInput{PID: 4242, Sudo: true},
	}
	deny, err := policy.New(policy.Options{AllowCommands: []string{"git"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	allow, err := policy.New(policy.Options{AllowCommands: []string{"systemctl", "journalctl", "kill", "sudo"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for name, in := range inputs {
		if err := (&Deps{Policy: deny}).checkPolicy(in); err == nil {
			t.Errorf("%s ran although its program is not allowed", name)
		}
		if err := (&Deps{Policy: allow}).checkPolicy(in); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	// Without sudo, proc_kill sends the signal itself and starts no program.
	if err := (&Deps{Policy: deny}).checkPolicy(ProcKillInput{PID: 4242}); err != nil {
		t.Errorf("proc_kill without sudo: %v", err)
	}
	// A deny pattern sees the command line, and the unit name follows "--".
	denyText, _ := policy.New(policy.Options{DenyCommands: []string{`restart -- nginx`}}, nil)
	if err := (&Deps{Policy: denyText}).checkPolicy(SvcControlInput{Name: "nginx", Action: "restart"}); err == nil {
		t.Error("the deny pattern did not see the systemctl command line")
	}
}
