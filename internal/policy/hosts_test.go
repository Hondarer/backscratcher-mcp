package policy

import (
	"net"
	"strings"
	"testing"
)

// A deny rule must match every spelling of the same destination, or the proxy can be reached
// through an alternate notation of a denied host.
func TestHostRulesMatchAlternateSpellings(t *testing.T) {
	for _, tc := range []struct {
		rule string
		host string
		port int
		want bool
	}{
		{"example.com", "example.com", 443, true},
		{"example.com", "EXAMPLE.com", 443, true},
		{"example.com", "example.com.", 443, true},
		{"example.com.", "example.com", 443, true},
		{"example.com.", "example.com.", 443, true},
		{"*.internal", "db.internal.", 5432, true},
		{"example.com:443", "example.com.", 443, true},
		{"example.com:443", "example.com.", 80, false},
		{"example.org", "example.com.", 443, false},
		{"127.0.0.1", "::ffff:127.0.0.1", 80, true},
		{"127.0.0.1", "[::ffff:127.0.0.1]", 80, true},
		{"::ffff:127.0.0.1", "127.0.0.1", 80, true},
		{"::1", "0:0:0:0:0:0:0:1", 80, true},
		{"::1", "[::1]", 80, true},
		{"0:0:0:0:0:0:0:1", "::1", 80, true},
		{"[::1]:8080", "0::1", 8080, true},
		{"10.0.0.1", "10.0.0.2", 80, false},
		{"127.0.0.1", "127.0.0.1.", 80, true},
	} {
		rs, err := ParseHostRules("--test", []string{tc.rule}, false)
		if err != nil {
			t.Fatal(err)
		}
		if got := rs.Match(tc.host, tc.port); got != tc.want {
			t.Errorf("rule %q, host %q:%d: Match = %v, want %v", tc.rule, tc.host, tc.port, got, tc.want)
		}
		if got := rs.Touches(tc.host, tc.port); got != tc.want {
			t.Errorf("rule %q, host %q:%d: Touches = %v, want %v", tc.rule, tc.host, tc.port, got, tc.want)
		}
	}
}

// Every option of destination rules takes comma-separated rules and CIDR; unix: rules are refused
// where the destinations are TCP, with the reason.
func TestParseHostRules(t *testing.T) {
	rs, err := ParseHostRules("--proxy-allow-host", []string{"a.example.com:443, 10.0.0.0/8", "*.internal"}, false)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Join(rs.Specs(), "|"); got != "a.example.com:443|10.0.0.0/8|*.internal" {
		t.Errorf("specs: %s", got)
	}
	for _, bad := range []string{"unix:/run/*.sock", "", "a b", "user@host", "host:", "10.0.0.0/33", "ex[ample.com:80"} {
		_, err := ParseHostRules("--proxy-allow-host", []string{bad}, false)
		if err == nil || !strings.Contains(err.Error(), "--proxy-allow-host") {
			t.Errorf("%q: %v", bad, err)
		}
	}
	if _, err := ParseHostRules("--proxy-allow-host", []string{"unix:/run/x.sock"}, false); err == nil || !strings.Contains(err.Error(), "TCP") {
		t.Errorf("unix rule on a TCP option: %v", err)
	}
	if rs, err := ParseHostRules("--allow-host", []string{"unix:/run/*.sock"}, true); err != nil || !rs.MatchUnix("/run/a.sock") {
		t.Errorf("unix rule on --allow-host: %v", err)
	}
}

// A CIDR rule allows a name only when every address lies in the range, and denies (Touches) it
// when one does.
func TestHostRulesCIDR(t *testing.T) {
	old := LookupIP
	defer func() { LookupIP = old }()
	LookupIP = func(host string) ([]net.IP, error) {
		return map[string][]net.IP{
			"inside":  {net.ParseIP("10.1.2.3")},
			"partial": {net.ParseIP("10.1.2.3"), net.ParseIP("192.0.2.1")},
		}[host], nil
	}
	rs, err := ParseHostRules("--test", []string{"10.0.0.0/8:443"}, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		host           string
		port           int
		match, touches bool
	}{
		{"10.9.9.9", 443, true, true},
		{"10.9.9.9", 80, false, false},
		{"inside", 443, true, true},
		{"partial", 443, false, true},
		{"192.0.2.1", 443, false, false},
	} {
		if m, tt := rs.Match(tc.host, tc.port), rs.Touches(tc.host, tc.port); m != tc.match || tt != tc.touches {
			t.Errorf("%s:%d: Match %v, Touches %v", tc.host, tc.port, m, tt)
		}
	}
	allow := rs.Control("inside", 443)
	if allow == nil || allow("tcp", "10.1.2.3:443", nil) != nil || allow("tcp", "192.0.2.1:443", nil) == nil {
		t.Error("Control must check the address connected to")
	}
	deny := rs.DenyControl()
	if deny == nil || deny("tcp", "10.1.2.3:443", nil) == nil || deny("tcp", "192.0.2.1:443", nil) != nil {
		t.Error("DenyControl must refuse an address in the range")
	}
}
