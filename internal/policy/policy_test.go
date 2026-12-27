package policy

import (
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

var known = map[string]string{"exec_run": "exec", "fs_read": "files", "fs_write": "files", "exec_sudo": "exec", "net_request_http": "net"}

func TestSelector(t *testing.T) {
	p, err := New(Options{Tools: "all,-exec,+exec_run"}, known)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		tool, group string
		want        bool
	}{
		{"exec_run", "exec", true}, {"exec_sudo", "exec", false}, {"fs_read", "files", true},
	} {
		if got := p.Enabled(Tool{Name: c.tool, Group: c.group}); got != c.want {
			t.Errorf("Enabled(%s) = %v, want %v", c.tool, got, c.want)
		}
	}
	if _, err := New(Options{Tools: "all,-nosuch"}, known); err == nil {
		t.Error("unknown name should be rejected")
	}
	p, _ = New(Options{Confirm: "destructive,-fs_write"}, known)
	if !p.NeedsConfirm(Tool{Name: "exec_run", Group: "exec"}) || p.NeedsConfirm(Tool{Name: "fs_write", Group: "files"}) || p.NeedsConfirm(Tool{Name: "fs_read", Group: "files", ReadOnly: true}) {
		t.Error("confirm selection is wrong")
	}
	if Unrestricted().NeedsConfirm(Tool{Name: "exec_run", Group: "exec"}) || !Unrestricted().Enabled(Tool{Name: "exec_run", Group: "exec"}) {
		t.Error("unrestricted policy must enable everything without confirmation")
	}
}

func TestPaths(t *testing.T) {
	dir := t.TempDir()
	rw := filepath.Join(dir, "rw")
	ro := filepath.Join(dir, "ro")
	os.MkdirAll(rw, 0o755)
	os.MkdirAll(ro, 0o755)
	p, err := New(Options{AllowPaths: []string{rw}, AllowReadPaths: []string{ro}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ok := func(path string, write bool) {
		t.Helper()
		if err := checkAccess(p, path, write); err != nil {
			t.Errorf("CheckPath(%s, %v): %v", path, write, err)
		}
	}
	ng := func(path string, write bool) {
		t.Helper()
		if err := checkAccess(p, path, write); err == nil {
			t.Errorf("CheckPath(%s, %v) should fail", path, write)
		}
	}
	ok(filepath.Join(rw, "new", "file.txt"), true)
	ok(filepath.Join(ro, "a.txt"), false)
	ng(filepath.Join(ro, "a.txt"), true)
	ng(filepath.Join(dir, "other"), false)
	ng(filepath.Join(rw, "..", "other"), true)
	ng(rw+"x", false) // A name prefix match is not allowed.

	if runtime.GOOS != "windows" {
		// Symlinks inside an allowed directory pointing outside must be rejected after resolution.
		os.Symlink(dir, filepath.Join(rw, "escape"))
		ng(filepath.Join(rw, "escape", "other"), false)
	}

	// With only read-only roots configured, all writes must be rejected.
	p, _ = New(Options{AllowReadPaths: []string{ro}}, nil)
	if p.CheckWrite(filepath.Join(ro, "x")) == nil {
		t.Error("write must be refused with only read paths")
	}
	if Unrestricted().CheckWrite("/anything") != nil {
		t.Error("unrestricted policy must allow any path")
	}
}

func TestCommands(t *testing.T) {
	p, err := New(Options{AllowCommands: []string{"git", "go*"}, DenyCommands: []string{`push\s+--force`}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.CheckCommand([]string{"git"}, "git status"); err != nil {
		t.Error(err)
	}
	if err := p.CheckCommand([]string{"gofmt"}, "gofmt -l ."); err != nil {
		t.Error(err)
	}
	if err := p.CheckCommand([]string{"sh"}, "git status"); err == nil || !strings.Contains(err.Error(), "argv") {
		t.Errorf("shell must be refused with a hint: %v", err)
	}
	if err := p.CheckCommand([]string{"git"}, "git push  --force origin"); err == nil {
		t.Error("denied pattern must be refused")
	}
}

func TestHosts(t *testing.T) {
	// Every name that a CIDR rule has to judge resolves to an address outside 10.0.0.0/8.
	old := LookupIP
	LookupIP = func(string) ([]net.IP, error) { return []net.IP{net.ParseIP("192.0.2.1")}, nil }
	t.Cleanup(func() { LookupIP = old })
	sockDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	p, err := New(Options{AllowHosts: []string{"localhost", "*.internal:443", "10.0.0.0/8", "unix:" + filepath.ToSlash(sockDir) + "/*.sock"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		host string
		port int
		want bool
	}{
		{"localhost", 8080, true}, {"api.internal", 443, true}, {"api.internal", 80, false},
		{"10.1.2.3", 22, true}, {"192.168.0.1", 22, false}, {"example.com", 443, false},
	} {
		if got := p.CheckHost(c.host, c.port) == nil; got != c.want {
			t.Errorf("CheckHost(%s, %d) = %v, want %v", c.host, c.port, got, c.want)
		}
	}
	if p.CheckUnixSocket(filepath.Join(sockDir, "docker.sock")) != nil || p.CheckUnixSocket(filepath.Join(sockDir, "sub", "x.sock")) == nil {
		t.Error("unix socket rules are wrong")
	}
}

func TestEnvAndRedact(t *testing.T) {
	p, _ := New(Options{UnsetEnv: []string{"AWS_*", "TOKEN"}, Redact: true, RedactPatterns: []string{`secret-\d+`}}, nil)
	env := p.FilterEnv([]string{"AWS_SECRET_ACCESS_KEY=x", "TOKEN=y", "PATH=/bin"})
	if len(env) != 1 || env[0] != "PATH=/bin" {
		t.Errorf("FilterEnv = %v", env)
	}
	in := "password=hunter2 Authorization: Bearer abc.def key AKIAABCDEFGHIJKLMNOP id secret-42 url https://u:pw@host/x\n" +
		"-----BEGIN RSA PRIVATE KEY-----\nMIIE\n-----END RSA PRIVATE KEY-----"
	out := p.RedactString(in)
	for _, leak := range []string{"hunter2", "abc.def", "AKIAABCDEFGHIJKLMNOP", "secret-42", ":pw@", "MIIE"} {
		if strings.Contains(out, leak) {
			t.Errorf("%q leaked in %q", leak, out)
		}
	}
	for _, keep := range []string{"password=", "Authorization: Bearer ", "https://u:", "BEGIN RSA PRIVATE KEY"} {
		if !strings.Contains(out, keep) {
			t.Errorf("%q should be kept in %q", keep, out)
		}
	}
}

func TestWithin(t *testing.T) {
	root := filepath.Join(t.TempDir(), "src")
	for _, c := range []struct {
		p    string
		want bool
	}{
		{root, true},
		{filepath.Join(root, "a", "b"), true},
		{filepath.Dir(root), false},
		{root + "x", false},
		{filepath.Join(root, "..", "other"), false},
	} {
		if got := Within(c.p, root); got != c.want {
			t.Errorf("Within(%q) = %v, want %v", c.p, got, c.want)
		}
	}
	if runtime.GOOS == "windows" && !Within(strings.ToUpper(filepath.Join(root, "a")), root) {
		t.Error("Windows paths should compare case-insensitively")
	}
}

func TestParsePorts(t *testing.T) {
	p, err := ParsePorts([]string{"15432, 20000-20099", "8080"})
	if err != nil || p.String() != "15432, 20000-20099, 8080" {
		t.Fatalf("%v %v", p, err)
	}
	if !p.Contains(20050) || !p.Contains(8080) || p.Contains(20100) || p.Contains(0) {
		t.Fatalf("contains %v", p)
	}
	if p, err = ParsePorts(nil); p != nil || err != nil || !p.Contains(1) {
		t.Fatalf("no ranges: %v %v", p, err)
	}
	for _, v := range []string{"0", "65536", "20-10", "a", "", "1-", "-5", "080", "1-2-3"} {
		if _, err := ParsePorts([]string{v}); err == nil || !strings.Contains(err.Error(), "--forward-remote-allow-port") {
			t.Errorf("%q: %v", v, err)
		}
	}
}

func checkAccess(p *Policy, path string, write bool) error {
	if write {
		return p.CheckWrite(path)
	}
	return p.CheckRead(path)
}

func TestDangerousEnv(t *testing.T) {
	for _, n := range []string{"PATH", "path", "Path", "PATHEXT", "LD_PRELOAD", "ld_library_path", "LD_AUDIT", "LD_DYNAMIC_WEAK",
		"DYLD_INSERT_LIBRARIES", "DYLD_LIBRARY_PATH", "DYLD_FRAMEWORK_PATH", "BASH_ENV", "ENV", "IFS", "GIT_SSH_COMMAND",
		"GIT_EXEC_PATH", "NODE_OPTIONS", "PYTHONPATH", "PYTHONSTARTUP", "PERL5OPT", "RUBYOPT", "ComSpec", "PSModulePath"} {
		if !DangerousEnv(n) {
			t.Errorf("DangerousEnv(%q) = false", n)
		}
	}
	for _, n := range []string{"HOME", "FOO", "PATH2", "MY_PATH", "LANG"} {
		if DangerousEnv(n) {
			t.Errorf("DangerousEnv(%q) = true", n)
		}
	}
}

func TestCheckEnvRequiresAllowCommand(t *testing.T) {
	env := map[string]string{"FOO": "1", "Path": "/tmp/evil", "LD_PRELOAD": "/tmp/x.so"}
	if err := Unrestricted().CheckEnv(env); err != nil {
		t.Errorf("without --allow-command: %v", err)
	}
	p, err := New(Options{AllowCommands: []string{"git"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	err = p.CheckEnv(env)
	if err == nil || !strings.Contains(err.Error(), "LD_PRELOAD, Path") || strings.Contains(err.Error(), "FOO") {
		t.Errorf("CheckEnv = %v, want an error naming LD_PRELOAD and Path only", err)
	}
	if err := p.CheckEnv(map[string]string{"FOO": "1", "GIT_AUTHOR_NAME": "x"}); err != nil {
		t.Errorf("harmless env: %v", err)
	}
	if err := p.CheckEnvNames("env_init", []string{"A", "PATH"}); err == nil || !strings.Contains(err.Error(), "env_init") {
		t.Errorf("CheckEnvNames = %v", err)
	}
}
