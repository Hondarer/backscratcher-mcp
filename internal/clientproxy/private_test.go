package clientproxy

import (
	"context"
	"errors"
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func countSpec(in []string, s string) int {
	n := 0
	for _, v := range in {
		if v == s {
			n++
		}
	}
	return n
}

func TestProxyDenyPrivate(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	port := ln.Addr().(*net.TCPAddr).Port
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			c.Close()
		}
	}()

	open, err := NewGateway([]string{"*"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	c, err := open.dialDirect(ctx, "127.0.0.1", port)
	if err != nil {
		t.Fatalf("default proxy refused loopback: %v", err)
	}
	c.Close()
	st, err := open.Status(StatusInput{})
	if err != nil || st.DenyPrivate || slices.Contains(st.DenyHosts, "127.0.0.0/8") {
		t.Fatalf("default status %+v %v", st.Rules, err)
	}

	g, err := NewGatewayWith(GatewayOptions{Allow: []string{"*", "*.example.com"}, DenyPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, host := range []string{"127.0.0.1", "::1", "10.1.1.1", "192.168.0.1", "169.254.169.254", "::ffff:127.0.0.1", "[::ffff:169.254.169.254]", "fe80::1%eth0"} {
		if g.allowed(host, 80) {
			t.Errorf("%s allowed", host)
		}
	}
	if !g.allowed("192.0.2.1", 443) || !g.allowed("2001:db8::1", 443) {
		t.Fatal("a public address was refused")
	}
	if _, err := g.dialDirect(ctx, "127.0.0.1", port); err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("dial of an allowed name's loopback address: %v", err)
	}
	st, err = g.Status(StatusInput{})
	if err != nil || !st.DenyPrivate || countSpec(st.DenyHosts, "127.0.0.0/8") != 1 || !slices.Contains(st.DenyHosts, "169.254.0.0/16") {
		t.Fatalf("status %+v %v", st.Rules, err)
	}

	// proxy_rules_update replaces the dynamic lists. Pinned ranges stay, once, even when the
	// client sends the deny_hosts it just read.
	next, err := g.UpdateRules(UpdateRulesInput{ExpectedRevision: st.Revision, AllowHosts: []string{"*"}, DenyHosts: st.DenyHosts})
	if err != nil || !next.DenyPrivate || countSpec(next.DenyHosts, "127.0.0.0/8") != 1 || countSpec(next.DenyHosts, "169.254.0.0/16") != 1 {
		t.Fatalf("echoed update %+v %v", next, err)
	}
	if g.allowed("127.0.0.1", port) || !g.allowed("192.0.2.1", port) {
		t.Fatal("rules after echoing status")
	}
	cleared, err := g.UpdateRules(UpdateRulesInput{ExpectedRevision: next.Revision, AllowHosts: []string{"*"}, DenyHosts: nil})
	if err != nil || !cleared.DenyPrivate || g.allowed("10.2.2.2", 80) || !g.allowed("203.0.113.5", 80) {
		t.Fatalf("cleared dynamic deny %+v %v", cleared, err)
	}
	if _, err := g.dialDirect(ctx, "127.0.0.1", port); err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("dial after proxy_rules_update: %v", err)
	}

	orig := policy.LookupIP
	policy.LookupIP = func(host string) ([]net.IP, error) {
		switch host {
		case "ok.example.com":
			return []net.IP{net.ParseIP("10.0.0.1")}, nil
		case "public.example.com":
			return []net.IP{net.ParseIP("192.0.2.1")}, nil
		case "localhost":
			return []net.IP{net.ParseIP("192.0.2.1")}, nil
		default:
			return nil, errors.New("no lookup")
		}
	}
	t.Cleanup(func() { policy.LookupIP = orig })
	named, err := NewGatewayWith(GatewayOptions{Allow: []string{"*.example.com", "localhost"}, DenyPrivate: true})
	if err != nil {
		t.Fatal(err)
	}
	if named.allowed("ok.example.com", 443) {
		t.Fatal("an allowed name resolved to a private address")
	}
	if !named.allowed("public.example.com", 443) || !named.allowed("localhost", port) {
		t.Fatal("a name the check resolved to a public address was refused")
	}
	// The check saw 192.0.2.1. The dial uses the system resolver, which answers localhost with loopback.
	if _, err := named.dialDirect(ctx, "localhost", port); err == nil || !strings.Contains(err.Error(), "denied") {
		t.Fatalf("dial after a public answer at check time: %v", err)
	}
}
