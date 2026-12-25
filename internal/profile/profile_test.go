package profile

import (
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/argsb64"
	"github.com/hondarer/backscratcher-mcp/internal/ownerdir"
)

func writeProfile(t *testing.T, dir, name, content string, mode os.FileMode) {
	t.Helper()
	path := filepath.Join(dir, name+".json")
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		t.Fatal(err)
	}
	if err := os.Chmod(path, mode); err != nil {
		t.Fatal(err)
	}
}

func profileDir(t *testing.T) string {
	t.Helper()
	// Only the user may write a profile, whatever access the temporary directory grants to others.
	dir := filepath.Join(t.TempDir(), "profiles")
	if err := ownerdir.Ensure(dir); err != nil {
		t.Fatal(err)
	}
	t.Setenv(DirEnv, dir)
	return dir
}

func TestDir(t *testing.T) {
	t.Setenv(DirEnv, "/custom/dir")
	if got, err := Dir(); err != nil || got != "/custom/dir" {
		t.Fatalf("Dir = %q, %v", got, err)
	}
	t.Setenv(DirEnv, "")
	t.Setenv("XDG_CONFIG_HOME", "/xdg")
	t.Setenv("HOME", "/home/x")
	t.Setenv("AppData", `C:\Users\x\AppData\Roaming`)
	got, err := Dir()
	if err != nil {
		t.Skip("no user configuration directory:", err)
	}
	if want := filepath.Join("backscratcher", "profiles"); !strings.HasSuffix(got, want) {
		t.Errorf("Dir = %q, want it to end with %q", got, want)
	}
}

func TestCheckName(t *testing.T) {
	for _, ok := range []string{"a", "prod-1", "A.b_c", "9x", "a..b"} {
		if err := CheckName(ok); err != nil {
			t.Errorf("CheckName(%q) = %v", ok, err)
		}
	}
	for _, bad := range []string{"", ".a", "-a", "_a", "a b", "a/b", `a\b`, "a:b", "../x", "é", "a\x00"} {
		if err := CheckName(bad); err == nil {
			t.Errorf("CheckName(%q) accepted", bad)
		}
	}
}

func TestParseRejectsBadProfiles(t *testing.T) {
	for _, tt := range []struct{ json, want string }{
		{`{"command":["ssh"],"extra":1}`, "unknown key"},
		{`{"command":["ssh"],"Command":["x"]}`, "unknown key"},
		{`{"bridge":[]}`, "command is required"},
		{`{"command":[]}`, "command is required"},
		{`{"command":["ssh"],"bridge":["--","x"]}`, `"--"`},
		{`{"command":["ssh"],"bridge":["--profile","x"]}`, "--profile"},
		{`{"command":["ssh"],"target":["--args-b64","x"]}`, "nested"},
		{`{"command":["ssh"],"target":"--allow-write"}`, "string"},
		{`[]`, "not a JSON object"},
	} {
		_, err := Parse([]byte(tt.json))
		if err == nil || !strings.Contains(err.Error(), tt.want) {
			t.Errorf("Parse(%s) = %v, want error containing %q", tt.json, err, tt.want)
		}
	}
}

func TestLoad(t *testing.T) {
	dir := profileDir(t)
	writeProfile(t, dir, "prod", `{"command":["ssh","-T","t","/bs","--mcp"],"bridge":["--no-transfer"],"target":["--allow-write"],"description":"prod"}`, 0o600)
	p, err := Load("prod")
	if err != nil {
		t.Fatal(err)
	}
	if p.Description != "prod" || !reflect.DeepEqual(p.Bridge, []string{"--no-transfer"}) {
		t.Errorf("profile = %+v", p)
	}
	if _, err := Load("missing"); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("Load(missing) = %v", err)
	}
	if _, err := Load("../prod"); err == nil {
		t.Error("Load accepted a name with a path")
	}
	writeProfile(t, dir, "bad", `{"command":["ssh"],"typo":1}`, 0o600)
	if _, err := Load("bad"); err == nil || !strings.Contains(err.Error(), "unknown key") {
		t.Errorf("Load(bad) = %v", err)
	}
}

func TestLoadChecksPermissions(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("file modes are not permission bits on Windows (the DACL check is in ownerdir)")
	}
	dir := profileDir(t)
	writeProfile(t, dir, "open", `{"command":["ssh"]}`, 0o666)
	if _, err := Load("open"); err == nil || !strings.Contains(err.Error(), "write") {
		t.Errorf("Load of a group- and world-writable profile = %v, want an error", err)
	}
	writeProfile(t, dir, "group", `{"command":["ssh"]}`, 0o620)
	if _, err := Load("group"); err == nil {
		t.Error("Load accepted a group-writable profile")
	}
	writeProfile(t, dir, "readable", `{"command":["ssh"]}`, 0o644)
	if _, err := Load("readable"); err != nil {
		t.Errorf("Load of a profile others can only read = %v", err)
	}
}

func TestExpand(t *testing.T) {
	dir := profileDir(t)
	writeProfile(t, dir, "p", `{"command":["ssh","-T","t","/bs","--mcp"],"bridge":["--keepalive","5s","--forward-remote-allow-host","a"],"target":["--allow-path","/a b"]}`, 0o600)
	writeProfile(t, dir, "plain", `{"command":["ssh","t","/bs","--mcp"]}`, 0o600)
	enc := argsb64.Encode([]string{"--allow-path", "/a b"})
	for _, tt := range []struct {
		name string
		args []string
		want []string
	}{
		{"none", []string{"--keepalive", "1s", "--", "ssh"}, []string{"--keepalive", "1s", "--", "ssh"}},
		{"profile only", []string{"--profile", "p"}, []string{"--keepalive", "5s", "--forward-remote-allow-host", "a", "--", "ssh", "-T", "t", "/bs", "--mcp", "--args-b64", enc}},
		{"inline", []string{"--profile=plain"}, []string{"--", "ssh", "t", "/bs", "--mcp"}},
		{"single dash", []string{"-profile", "plain"}, []string{"--", "ssh", "t", "/bs", "--mcp"}},
		{"options after the profile's", []string{"--keepalive", "1s", "--profile", "p", "--forward-remote-allow-host", "b"},
			[]string{"--keepalive", "5s", "--forward-remote-allow-host", "a", "--keepalive", "1s", "--forward-remote-allow-host", "b", "--", "ssh", "-T", "t", "/bs", "--mcp", "--args-b64", enc}},
		{"command overrides", []string{"--profile", "p", "--", "podman", "exec", "-i", "c", "bs", "--mcp"},
			[]string{"--keepalive", "5s", "--forward-remote-allow-host", "a", "--", "podman", "exec", "-i", "c", "bs", "--mcp"}},
		{"profile named after the command", []string{"--", "ssh", "--profile", "x"}, []string{"--", "ssh", "--profile", "x"}},
	} {
		got, err := Expand(tt.args)
		if err != nil || !reflect.DeepEqual(got, tt.want) {
			t.Errorf("%s: Expand(%q) = %q, %v\nwant %q", tt.name, tt.args, got, err, tt.want)
		}
	}
	for _, args := range [][]string{
		{"--profile"},
		{"--profile", "p", "--profile=plain"},
		{"--profile", "nosuch"},
		{"--profile", "../p"},
	} {
		if got, err := Expand(args); err == nil {
			t.Errorf("Expand(%q) = %q, want an error", args, got)
		}
	}
}

func TestList(t *testing.T) {
	dir := profileDir(t)
	if got, err := List(); err != nil || len(got) != 0 {
		t.Fatalf("List of an empty directory = %v, %v", got, err)
	}
	writeProfile(t, dir, "b", `{"command":["ssh"],"description":"second"}`, 0o600)
	writeProfile(t, dir, "a", `{"command":["ssh"]}`, 0o600)
	writeProfile(t, dir, "broken", `{"nothing":1}`, 0o600)
	if err := os.WriteFile(filepath.Join(dir, "notes.txt"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := List()
	if err != nil || len(got) != 3 {
		t.Fatalf("List = %+v, %v", got, err)
	}
	if got[0].Name != "a" || got[1].Name != "b" || got[1].Description != "second" || got[2].Name != "broken" || got[2].Err == nil {
		t.Errorf("List = %+v", got)
	}
	t.Setenv(DirEnv, filepath.Join(dir, "missing"))
	if got, err := List(); err != nil || len(got) != 0 {
		t.Errorf("List of a missing directory = %v, %v", got, err)
	}
}
