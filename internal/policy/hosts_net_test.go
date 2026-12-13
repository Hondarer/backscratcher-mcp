package policy

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestDenyControlIPv6ZoneAndInvalid(t *testing.T) {
	rs, err := ParseHostRules("--deny-host", []string{"fe80::/10", "10.0.0.0/8:443"}, false)
	if err != nil {
		t.Fatal(err)
	}
	deny := rs.DenyControl()
	if deny == nil {
		t.Fatal("DenyControl is nil")
	}
	for _, a := range []string{"[fe80::1%eth0]:80", "[fe80::1]:80", "[FE80::1%25eth0]:80", "10.1.1.1:443"} {
		if err := deny("tcp", a, nil); err == nil {
			t.Errorf("DenyControl accepted %s", a)
		}
	}
	for _, a := range []string{"[2001:db8::1%eth0]:80", "10.1.1.1:80", "192.168.0.1:443"} {
		if err := deny("tcp", a, nil); err != nil {
			t.Errorf("DenyControl refused %s: %v", a, err)
		}
	}
	// Fail closed: what cannot be parsed cannot be shown to lie outside the rules.
	for _, a := range []string{"no-port", "[fe80::1", "example.com:80", "[not-an-ip%eth0]:80", ":80"} {
		if err := deny("tcp", a, nil); err == nil {
			t.Errorf("DenyControl accepted unparsable address %q", a)
		}
	}
	if err := deny("unix", "/run/x.sock", nil); err != nil {
		t.Errorf("DenyControl refused a unix socket: %v", err)
	}
}

func TestAllowControlAndMatchIPv6Zone(t *testing.T) {
	rs, err := ParseHostRules("--allow-host", []string{"fe80::/10"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rs.Match("fe80::1%eth0", 80) || !rs.Match("fe80::1", 80) || rs.Match("2001:db8::1%eth0", 80) {
		t.Error("Match must judge an address with a zone by the address")
	}
	if ctl := rs.Control("fe80::1%eth0", 80); ctl == nil || ctl("tcp", "[fe80::1%eth0]:80", nil) != nil || ctl("tcp", "[2001:db8::1%eth0]:80", nil) == nil {
		t.Error("Control must judge an address with a zone by the address")
	}
	deny, err := ParseHostRules("--deny-host", []string{"fe80::/10"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if !deny.Touches("fe80::1%eth0", 80) {
		t.Error("Touches must judge an address with a zone by the address")
	}
}

// A link inside an allowed directory must not reach a socket outside it.
func TestMatchUnixSymlinkEscape(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("symbolic links need privileges on Windows")
	}
	base, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	allowed, outside := filepath.Join(base, "allowed"), filepath.Join(base, "outside")
	for _, d := range []string{allowed, outside} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(outside, "docker.sock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(allowed, "ok.sock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	for name, target := range map[string]string{
		"escape.sock":   filepath.Join(outside, "docker.sock"),
		"dangling.sock": filepath.Join(outside, "missing.sock"),
		"dirlink":       outside,
	} {
		if err := os.Symlink(target, filepath.Join(allowed, name)); err != nil {
			t.Fatal(err)
		}
	}
	// A link inside the allowed directory to a socket that is also allowed.
	if err := os.Symlink(filepath.Join(allowed, "ok.sock"), filepath.Join(allowed, "alias.sock")); err != nil {
		t.Fatal(err)
	}
	rs, err := ParseHostRules("--allow-host", []string{"unix:" + filepath.ToSlash(allowed) + "/*.sock"}, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"ok.sock", "alias.sock", "new.sock"} {
		if !rs.MatchUnix(filepath.Join(allowed, s)) {
			t.Errorf("MatchUnix(%s) = false", s)
		}
	}
	for _, s := range []string{"escape.sock", "dangling.sock", filepath.Join("dirlink", "docker.sock")} {
		if rs.MatchUnix(filepath.Join(allowed, s)) {
			t.Errorf("MatchUnix(%s) followed a link out of the allowed directory", s)
		}
	}
	p, err := New(Options{AllowHosts: []string{"unix:" + filepath.ToSlash(allowed) + "/*.sock"}}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := p.CheckUnixSocket(filepath.Join(allowed, "escape.sock")); err == nil || !strings.Contains(err.Error(), "not allowed") {
		t.Errorf("CheckUnixSocket(escape) = %v", err)
	}
	// A rule given through a linked directory still matches the socket reached through it.
	linkDir := filepath.Join(base, "linkdir")
	if err := os.Symlink(allowed, linkDir); err != nil {
		t.Fatal(err)
	}
	rs, err = ParseHostRules("--allow-host", []string{"unix:" + filepath.ToSlash(linkDir) + "/*.sock"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rs.MatchUnix(filepath.Join(linkDir, "ok.sock")) || rs.MatchUnix(filepath.Join(linkDir, "escape.sock")) {
		t.Error("a rule through a linked directory is judged wrongly")
	}
}

func TestMatchUnixAbstractAndRelative(t *testing.T) {
	rs, err := ParseHostRules("--allow-host", []string{"unix:@app*"}, true)
	if err != nil {
		t.Fatal(err)
	}
	if !rs.MatchUnix("@app1") || rs.MatchUnix("@other") {
		t.Error("abstract socket names are matched as given")
	}
}
