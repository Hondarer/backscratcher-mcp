package tools

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestExecAuditArgsHideEnvValues(t *testing.T) {
	spec := CommandSpec{Argv: []string{"env"}, Env: map[string]string{"DB_PASSWORD": "hunter2", "EMPTY": ""}}
	args := spec.AuditArgs().(CommandSpec)
	b, _ := json.Marshal(args)
	if strings.Contains(string(b), "hunter2") {
		t.Errorf("audit args expose an env value: %s", b)
	}
	if _, ok := args.Env["DB_PASSWORD"]; !ok || args.Env["DB_PASSWORD"] != "<7 chars>" {
		t.Errorf("env = %v, want the name kept with the length", args.Env)
	}
	if spec.Env["DB_PASSWORD"] != "hunter2" {
		t.Error("AuditArgs modified the call's own environment")
	}
	// The job tools share the command fields.
	if got := (JobStartInput{CommandSpec: spec}).AuditArgs().(JobStartInput); got.Env["DB_PASSWORD"] != "<7 chars>" {
		t.Errorf("job_start env = %v", got.Env)
	}
}

func TestNetRequestHTTPAuditArgs(t *testing.T) {
	in := NetRequestHTTPInput{
		URL:   "https://alice:s3cret@api.example.com/v1?x=1",
		Proxy: "http://bob:p4ss@proxy.example.com:3128",
		Body:  "payload",
		Headers: map[string]string{
			"Authorization":       "Bearer abc",
			"Proxy-Authorization": "Basic xyz",
			"Cookie":              "sid=1",
			"X-Api-Key":           "k1",
			"X-Auth-Token":        "t1",
			"X-GitHub-Token":      "t2",
			"Client-Secret":       "s1",
			"X-Signature-Key-Id":  "id1",
			"Content-Type":        "application/json",
			"Accept":              "*/*",
		},
	}
	args := in.AuditArgs().(NetRequestHTTPInput)
	b, _ := json.Marshal(args)
	for _, secret := range []string{"alice", "s3cret", "bob", "p4ss", "abc", "xyz", "sid=1", "k1", "t1", "t2", "payload"} {
		if strings.Contains(string(b), secret) {
			t.Errorf("audit args expose %q: %s", secret, b)
		}
	}
	if args.URL != "https://***@api.example.com/v1?x=1" || args.Proxy != "http://***@proxy.example.com:3128" {
		t.Errorf("url = %q, proxy = %q", args.URL, args.Proxy)
	}
	if args.Headers["Content-Type"] != "application/json" || args.Headers["Accept"] != "*/*" {
		t.Errorf("harmless headers were changed: %v", args.Headers)
	}
	if in.URL == args.URL || in.Headers["Authorization"] != "Bearer abc" {
		t.Error("AuditArgs modified the call's own input")
	}
	for _, plain := range []string{"http://localhost:8080/health", "none", "", "https://example.com/a@b"} {
		if got := hideUserInfo(plain); got != plain {
			t.Errorf("hideUserInfo(%q) = %q", plain, got)
		}
	}
}
