package routeproxy

import "testing"

// The destination host is written into the CONNECT request, so white space and control characters
// (such as a line break) are refused.
func TestParseArgsRejectsUnsafeHosts(t *testing.T) {
	for _, host := range []string{"a b", "a\r\nProxy-Authorization: x", "a\tb", "a\nb", "host\x00", " ", "ho st.example"} {
		if cfg, err := parseArgs([]string{"-H", "proxy:3128", host, "22"}); err == nil {
			t.Errorf("host %q was accepted: %+v", host, cfg)
		}
	}
	for _, host := range []string{"example.com", "10.0.0.1", "[::1]", "::1", "host_name.example", "xn--n3h.example"} {
		if _, err := parseArgs([]string{"-H", "proxy:3128", host, "22"}); err != nil {
			t.Errorf("host %q: %v", host, err)
		}
	}
}
