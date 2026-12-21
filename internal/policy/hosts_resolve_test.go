package policy

import (
	"errors"
	"net"
	"testing"
)

// countingLookup replaces LookupIP with answers by name and returns the number of calls per name.
func countingLookup(t *testing.T, answers map[string][]net.IP) map[string]int {
	t.Helper()
	calls := map[string]int{}
	orig := LookupIP
	LookupIP = func(host string) ([]net.IP, error) {
		calls[host]++
		ips, ok := answers[host]
		if !ok {
			return nil, errors.New("no such host")
		}
		return ips, nil
	}
	t.Cleanup(func() { LookupIP = orig })
	return calls
}

func ips(s ...string) []net.IP {
	var out []net.IP
	for _, a := range s {
		out = append(out, net.ParseIP(a))
	}
	return out
}

func TestHostRulesMatchTouchesResolution(t *testing.T) {
	rs, err := ParseHostRules("--allow-host", []string{"10.1.0.0/16", "10.2.0.0/16", "fd00::/8", "*.ok", "named:80"}, false)
	if err != nil {
		t.Fatal(err)
	}
	calls := countingLookup(t, map[string][]net.IP{
		"dual":  ips("10.1.1.1", "fd00::1"),
		"two":   ips("10.1.1.1", "11.1.1.1"),
		"multi": ips("10.1.1.1", "10.2.2.2"),
		"same":  ips("10.1.1.1", "10.1.2.2"),
		"empty": nil,
	})
	tests := []struct {
		name         string
		host         string
		port         int
		match, touch bool
		lookups      int
	}{
		{"name rule matches, no lookup", "a.ok", 443, true, true, 0},
		{"name rule with port", "named", 80, true, true, 0},
		{"name rule port mismatch resolves", "named", 443, false, false, 1},
		{"dual stack across two rules", "dual", 443, false, true, 1},
		{"one address outside every range", "two", 443, false, true, 1},
		{"several rules cover together", "multi", 443, false, true, 1},
		{"one rule covers all", "same", 443, true, true, 1},
		{"lookup failure", "gone", 443, false, false, 1},
		{"empty answer", "empty", 443, false, false, 1},
		{"literal in range, no lookup", "10.1.9.9", 443, true, true, 0},
		{"literal outside, no lookup", "11.1.9.9", 443, false, false, 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clear(calls)
			if got := rs.Match(tt.host, tt.port); got != tt.match {
				t.Errorf("Match = %v, want %v", got, tt.match)
			}
			if n := calls[tt.host]; n != tt.lookups {
				t.Errorf("Match looked up %d times, want %d", n, tt.lookups)
			}
			clear(calls)
			if got := rs.Touches(tt.host, tt.port); got != tt.touch {
				t.Errorf("Touches = %v, want %v", got, tt.touch)
			}
			if n := calls[tt.host]; n != tt.lookups {
				t.Errorf("Touches looked up %d times, want %d", n, tt.lookups)
			}
		})
	}
}

func TestHostRulesCIDRPortMismatchDoesNotResolve(t *testing.T) {
	rs, err := ParseHostRules("--allow-host", []string{"10.0.0.0/8:443"}, false)
	if err != nil {
		t.Fatal(err)
	}
	calls := countingLookup(t, map[string][]net.IP{"h": ips("10.0.0.1")})
	if rs.Match("h", 80) || rs.Touches("h", 80) {
		t.Error("a rule for another port matched")
	}
	if calls["h"] != 0 {
		t.Errorf("looked up %d times, want 0", calls["h"])
	}
	if !rs.Match("h", 443) || !rs.Touches("h", 443) {
		t.Error("rule for the port did not match")
	}
}

func TestResolveDenyDistinguishesLookupFailure(t *testing.T) {
	rs, err := ParseHostRules("--deny-host", []string{"10.0.0.0/8"}, false)
	if err != nil {
		t.Fatal(err)
	}
	calls := countingLookup(t, map[string][]net.IP{"ok": ips("192.0.2.1"), "empty": nil})
	tests := []struct {
		host                    string
		hasRanges, unresolvable bool
		lookups                 int
	}{
		{"ok", true, false, 1},
		{"gone", true, true, 1},
		{"empty", true, true, 1},
		{"10.1.1.1", true, false, 0},
	}
	for _, tt := range tests {
		clear(calls)
		has, bad := rs.ResolveDeny(tt.host)
		if has != tt.hasRanges || bad != tt.unresolvable || calls[tt.host] != tt.lookups {
			t.Errorf("ResolveDeny(%q) = %v, %v with %d lookups, want %v, %v with %d", tt.host, has, bad, calls[tt.host], tt.hasRanges, tt.unresolvable, tt.lookups)
		}
	}
	var none HostRules
	clear(calls)
	if has, bad := none.ResolveDeny("ok"); has || bad || len(calls) != 0 {
		t.Errorf("empty rules: ResolveDeny = %v, %v with lookups %v", has, bad, calls)
	}
	nameOnly, _ := ParseHostRules("--deny-host", []string{"*.bad"}, false)
	if has, bad := nameOnly.ResolveDeny("ok"); has || bad || len(calls) != 0 {
		t.Errorf("name-only rules: ResolveDeny = %v, %v with lookups %v", has, bad, calls)
	}
}
