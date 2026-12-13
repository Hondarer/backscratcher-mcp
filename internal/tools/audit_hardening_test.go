package tools

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/proc"
)

func jsonOf(t *testing.T, v any) string {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestRegWriteAuditArgs(t *testing.T) {
	for _, data := range []any{"hunter2-secret", []string{"a-secret", "b"}, float64(12345)} {
		var in any = RegWriteInput{Key: `HKCU\X`, Data: data}
		s := jsonOf(t, in.(audit.Redactor).AuditArgs())
		if strings.Contains(s, "secret") || strings.Contains(s, "12345") || !strings.Contains(s, "sha256") || !strings.Contains(s, `HKCU`) {
			t.Errorf("args = %s", s)
		}
	}
	if s := jsonOf(t, RegWriteInput{Key: "k"}.AuditArgs()); strings.Contains(s, "data") {
		t.Errorf("nil data must stay absent: %s", s)
	}
}

func TestNetCheckAuditArgs(t *testing.T) {
	in := NetCheckInput{Targets: []string{"https://user:pw@example.com/x", "host:443"}}
	var a any = in
	s := jsonOf(t, a.(audit.Redactor).AuditArgs())
	if strings.Contains(s, "user:pw") || !strings.Contains(s, "https://***@example.com/x") || !strings.Contains(s, "host:443") {
		t.Errorf("args = %s", s)
	}
	if in.Targets[0] != "https://user:pw@example.com/x" {
		t.Error("input mutated")
	}
}

func TestNetRequestAuditArgsQueryAndHeaders(t *testing.T) {
	in := NetRequestHTTPInput{
		URL:     "https://u:p@example.com/p?a=1&Token=abc&api_key=k1&x=%C3%A9&SessionId=s1&Signature=zz#frag",
		Headers: map[string]string{"X-Password": "p1", "X-Passwd": "p2", "Session-Id": "s", "X-Credential": "c", "X-JWT": "j", "X-Api-Key": "k", "Accept": "text/plain"},
	}
	s := jsonOf(t, in.AuditArgs())
	for _, leak := range []string{"abc", "k1", "s1", "zz", "u:p", `"p1"`, `"p2"`, `"s"`, `"c"`, `"j"`, `"k"`} {
		if strings.Contains(s, leak) {
			t.Errorf("%q leaked: %s", leak, s)
		}
	}
	for _, keep := range []string{"a=1", "x=%C3%A9", "#frag", "text/plain", "Token=***"} {
		if !strings.Contains(s, keep) {
			t.Errorf("%q lost: %s", keep, s)
		}
	}
}

func TestHideSensitiveQuery(t *testing.T) {
	for in, want := range map[string]string{
		"http://h/p":                    "http://h/p",
		"http://h/p?":                   "http://h/p?",
		"http://h/p?flag&password=x":    "http://h/p?flag&password=***",
		"http://h/p?q=a=b&AUTH=1#t=2":   "http://h/p?q=a=b&AUTH=***#t=2",
		"http://h/p?name=bob&limit=10":  "http://h/p?name=bob&limit=10",
		"http://h/p?client_secret=abcd": "http://h/p?client_secret=***",
	} {
		if got := hideSensitiveQuery(in); got != want {
			t.Errorf("hideSensitiveQuery(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestAuditSummaries(t *testing.T) {
	sm := func(v any) map[string]any { return v.(audit.Summarizer).AuditSummary() }
	if m := sm(proc.Result{ExitCode: 3}); m["exit_code"] != 3 || len(m) != 1 {
		t.Errorf("result = %v", m)
	}
	if m := sm(proc.Result{ExitCode: -1, TimedOut: true, Cancelled: true}); m["timed_out"] != true || m["cancelled"] != true {
		t.Errorf("result = %v", m)
	}
	if m := sm(NetRequestHTTPOutput{Status: 204}); m["status"] != 204 {
		t.Errorf("http = %v", m)
	}
	if m := sm(FsWriteOutput{BytesWritten: 9}); m["bytes_written"] != 9 {
		t.Errorf("write = %v", m)
	}
	if m := sm(FsEditOutput{Replacements: 2}); m["replacements"] != 2 {
		t.Errorf("edit = %v", m)
	}
}
