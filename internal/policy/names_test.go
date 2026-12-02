package policy

import "testing"

// A deny rule must match every spelling of the same destination, or the proxy can be reached
// through an alternate notation of a denied host.
func TestNameRulesMatchAlternateSpellings(t *testing.T) {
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
		got := NameRules{tc.rule}.Allow(tc.host, tc.port)
		if got != tc.want {
			t.Errorf("rule %q, host %q:%d: Allow = %v, want %v", tc.rule, tc.host, tc.port, got, tc.want)
		}
	}
}
