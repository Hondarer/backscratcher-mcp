package policy

import (
	"context"
	"errors"
	"net"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPrivateHostRules(t *testing.T) {
	want := []string{
		"127.0.0.0/8", "::1/128", "169.254.0.0/16", "fe80::/10",
		"10.0.0.0/8", "172.16.0.0/12", "192.168.0.0/16", "fc00::/7",
		"0.0.0.0/8", "::/128",
	}
	rs := PrivateHostRules()
	if !slices.Equal(rs.Specs(), want) || !slices.Equal(rs.CIDRSpecs(), want) {
		t.Fatalf("specs = %v", rs.Specs())
	}
	denied := []string{
		"127.0.0.1", "127.255.255.255", "::1", "10.0.0.1", "10.255.255.255",
		"172.16.0.1", "172.31.255.255", "192.168.1.1", "169.254.169.254", "169.254.0.1",
		"fe80::1", "fc00::1", "fd00::1", "0.0.0.0", "0.1.2.3", "::",
		"::ffff:127.0.0.1", "::ffff:169.254.169.254", "::ffff:10.1.1.1",
	}
	allowed := []string{
		"192.0.2.1", "198.51.100.1", "203.0.113.1", "2001:db8::1",
		"172.15.255.255", "172.32.0.1", "11.0.0.1", "9.255.255.255",
		"100.64.0.1", "192.0.0.1", "169.255.0.1", "::2", "1.2.3.4",
	}
	ctrl := rs.DenyControl()
	if ctrl == nil {
		t.Fatal("DenyControl is nil")
	}
	for _, ip := range denied {
		if !rs.Touches(ip, 80) || !rs.ContainsIP(net.ParseIP(ip), 443) {
			t.Errorf("%s is outside the private ranges", ip)
		}
		if err := ctrl("tcp", net.JoinHostPort(ip, "80"), nil); err == nil || !strings.Contains(err.Error(), "denied") {
			t.Errorf("DenyControl(%s) = %v", ip, err)
		}
	}
	for _, ip := range allowed {
		if rs.Touches(ip, 80) || rs.ContainsIP(net.ParseIP(ip), 1) {
			t.Errorf("%s is inside the private ranges", ip)
		}
		if err := ctrl("tcp", net.JoinHostPort(ip, "443"), nil); err != nil {
			t.Errorf("DenyControl(%s) = %v", ip, err)
		}
	}
	// A zone is not part of the address that is compared.
	if !rs.Touches("fe80::1%eth0", 80) {
		t.Fatal("link-local with a zone was allowed")
	}
	if err := ctrl("tcp", "[fe80::1%eth0]:80", nil); err == nil {
		t.Fatal("DenyControl allowed a zoned link-local address")
	}
	if err := ctrl("tcp", "[::ffff:127.0.0.1]:80", nil); err == nil {
		t.Fatal("DenyControl allowed an IPv4-mapped loopback address")
	}
	if err := ctrl("unix", "/tmp/x", nil); err != nil {
		t.Fatalf("unix socket: %v", err)
	}

	again := rs.Merge(PrivateHostRules())
	if !slices.Equal(again.Specs(), want) {
		t.Fatalf("merge duplicated specs: %v", again.Specs())
	}
	extra, err := ParseHostRules("t", []string{"ok.example", "10.0.0.0/8"}, false)
	if err != nil {
		t.Fatal(err)
	}
	merged := extra.Merge(rs)
	if countSpec(merged.Specs(), "10.0.0.0/8") != 1 || merged.Specs()[0] != "ok.example" {
		t.Fatalf("merge = %v", merged.Specs())
	}
	if got := merged.Without(rs).Specs(); !slices.Equal(got, []string{"ok.example"}) {
		t.Fatalf("without = %v", got)
	}
}

func TestParseCIDRRules(t *testing.T) {
	rs, err := ParseCIDRRules([]string{"10.0.0.0/8:80", "192.0.2.0/24"})
	if err != nil || len(rs.CIDRSpecs()) != 2 {
		t.Fatal(err, rs.Specs())
	}
	ctrl := rs.DenyControl()
	if err := ctrl("tcp", "10.1.1.1:80", nil); err == nil {
		t.Fatal("port 80 of 10/8 was allowed")
	}
	if err := ctrl("tcp", "10.1.1.1:81", nil); err != nil {
		t.Fatalf("other port: %v", err)
	}
	for _, bad := range [][]string{
		{"*.example.com"},
		{"unix:/tmp/x"},
		{"10.0.0.0/99"},
		{strings.Repeat("a", 257)},
	} {
		if _, err := ParseCIDRRules(bad); err == nil {
			t.Fatalf("%q accepted", bad[0])
		}
	}
	many := make([]string, maxCIDRRules+1)
	for i := range many {
		many[i] = "10.0.0.0/8"
	}
	if _, err := ParseCIDRRules(many); err == nil || !strings.Contains(err.Error(), "too many") {
		t.Fatalf("over the cap: %v", err)
	}
	if _, err := ParseCIDRRules(nil); err != nil {
		t.Fatal(err)
	}
}

// Without a numeric port the checks cannot run, so nothing is dialed.
func TestDialContextNeedsNumericPort(t *testing.T) {
	for _, addr := range []string{"127.0.0.1:http", "127.0.0.1", "127.0.0.1:"} {
		c, err := Unrestricted().DialContext(context.Background(), "tcp", addr)
		if c != nil {
			c.Close()
		}
		var op *net.OpError
		if err == nil || errors.As(err, &op) {
			t.Errorf("%s: err = %v, want an error before dialing", addr, err)
		}
	}
}

func TestDenyPrivatePolicy(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()
	addr := ln.Addr().String()

	open := func(p *Policy) error {
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		c, err := p.DialContext(ctx, "tcp", addr)
		if c != nil {
			c.Close()
		}
		return err
	}

	var zero Policy
	if err := zero.CheckHost("127.0.0.1", 80); err != nil {
		t.Fatal(err)
	}
	if err := open(&zero); err != nil {
		t.Fatalf("zero policy dial: %v", err)
	}
	plain, err := New(Options{}, nil)
	if err != nil || plain.DenyPrivate() {
		t.Fatal(err, plain.DenyPrivate())
	}
	if err := plain.CheckHost("127.0.0.1", 80); err != nil || open(plain) != nil {
		t.Fatalf("default policy refused loopback: check %v dial %v", plain.CheckHost("127.0.0.1", 80), open(plain))
	}
	for _, kv := range plain.Summary() {
		if kv[0] == "Denied private destinations" {
			t.Fatalf("summary listed a private deny while the flag is off: %v", plain.Summary())
		}
	}
	var nilPolicy *Policy
	if nilPolicy.DenyPrivate() || nilPolicy.Control("127.0.0.1", 80) != nil {
		t.Fatal("nil policy is restricted")
	}

	stubLookup(t, map[string]string{"rebinding.example": "10.1.1.1", "public.example": "192.0.2.1"})
	p, err := New(Options{AllowHosts: []string{"*.example.com", "*"}, DenyPrivate: true}, nil)
	if err != nil || !p.DenyPrivate() {
		t.Fatal(err)
	}
	found := false
	for _, kv := range p.Summary() {
		if kv[0] == "Denied private destinations" && strings.Contains(kv[1], "127.0.0.0/8") && strings.Contains(kv[1], "169.254.0.0/16") {
			found = true
		}
	}
	if !found {
		t.Fatalf("summary = %v", p.Summary())
	}
	for _, host := range []string{"127.0.0.1", "::1", "10.1.1.1", "192.168.0.1", "169.254.169.254", "::ffff:127.0.0.1", "[::ffff:169.254.169.254]", "fe80::1%eth0", "rebinding.example"} {
		if err := p.CheckHost(host, 80); err == nil || !strings.Contains(err.Error(), "denied") {
			t.Errorf("CheckHost(%s) = %v", host, err)
		}
	}
	if err := p.CheckHost("public.example", 443); err != nil {
		t.Fatal(err)
	}
	if err := p.CheckHost("192.0.2.1", 80); err != nil {
		t.Fatal(err)
	}
	if err := open(p); err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("dial of loopback with --deny-private: %v", err)
	}
	// A host-name allow matches, so its Control is nil. The private deny still runs.
	ctrl := p.Control("public.example", 80)
	if ctrl == nil {
		t.Fatal("Control dropped the private deny")
	}
	for _, addr := range []string{"127.0.0.1:80", "[::1]:80", "10.1.1.1:80", "169.254.169.254:80", "[::ffff:10.1.1.1]:80", "[::ffff:127.0.0.1]:80", "[fe80::1%eth0]:1"} {
		if err := ctrl("tcp", addr, nil); err == nil || !strings.Contains(err.Error(), "denied") {
			t.Errorf("Control(%s) = %v", addr, err)
		}
	}
	if err := ctrl("tcp", "192.0.2.1:443", nil); err != nil {
		t.Fatalf("public address: %v", err)
	}
	if err := ctrl("tcp", "[2001:db8::1]:443", nil); err != nil {
		t.Fatalf("public IPv6: %v", err)
	}
}

func countSpec(in []string, s string) int {
	n := 0
	for _, v := range in {
		if v == s {
			n++
		}
	}
	return n
}

// stubLookup replaces name resolution for the hosts in table.
func stubLookup(t *testing.T, table map[string]string) {
	t.Helper()
	orig := LookupIP
	LookupIP = func(host string) ([]net.IP, error) {
		if a, ok := table[host]; ok {
			return []net.IP{net.ParseIP(a)}, nil
		}
		return nil, errors.New("no lookup")
	}
	t.Cleanup(func() { LookupIP = orig })
}
