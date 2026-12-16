package bridge

import (
	"context"
	"flag"
	"io"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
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

func TestPrivateAndDNSHostFlags(t *testing.T) {
	var opt Options
	fs := flag.NewFlagSet("bridge", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	opt.AddFlags(fs)
	err := fs.Parse([]string{
		"--proxy", "--proxy-allow-host", "*", "--proxy-deny-private",
		"--forward-local-deny-private",
		"--remote-dns",
		"--remote-dns-allow-host", "*.example.com",
		"--remote-dns-deny-host", "10.0.0.0/8,blocked.example",
	})
	if err != nil || !opt.ProxyDenyPrivate || !opt.ForwardLocalDenyPrivate || !opt.RemoteDNS {
		t.Fatal(err, opt)
	}
	fs = flag.NewFlagSet("bridge", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var unresolved Options
	unresolved.AddFlags(fs)
	if err := fs.Parse([]string{"--proxy-deny-unresolved"}); err != nil || !unresolved.ProxyDenyUnresolved || unresolved.ProxyDenyPrivate {
		t.Fatal(err, unresolved.ProxyDenyUnresolved, unresolved.ProxyDenyPrivate)
	}
	if !slices.Equal(opt.RemoteDNSAllowHosts, []string{"*.example.com"}) || !slices.Equal(opt.RemoteDNSDenyHosts, []string{"10.0.0.0/8,blocked.example"}) {
		t.Fatalf("dns rules %+v", opt)
	}
	fs = flag.NewFlagSet("bridge", flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	var bare Options
	bare.AddFlags(fs)
	if err := fs.Parse([]string{"--remote-dns-allow-host", "unix:/tmp/x"}); err == nil {
		t.Fatal("unix rule accepted")
	}
}

func TestDNSHostRulesRequireRemoteDNS(t *testing.T) {
	_, err := Open(context.Background(), Options{RemoteDNSAllowHosts: []string{"*"}}, nil, Local{})
	if err == nil || !strings.Contains(err.Error(), "--remote-dns") {
		t.Fatal(err)
	}
	_, err = Open(context.Background(), Options{RemoteDNS: true, RemoteDNSDenyHosts: []string{"unix:/tmp/x"}}, nil, Local{})
	if err == nil || !strings.Contains(err.Error(), "unix") {
		t.Fatal(err)
	}
}

func TestProxyDenyPrivateStaysAfterRuleUpdate(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	g, err := newGateway(Options{Proxy: true, ProxyAllowHosts: []string{"*"}, ProxyDenyPrivate: true}, &channel.Options{})
	if err != nil {
		t.Fatal(err)
	}
	srv := mcp.NewServer(&mcp.Implementation{Name: "proxy-deny-private"}, nil)
	registerProxyTools(srv, g, true, nil)
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Close()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "test"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	status := testutil.Call[clientproxy.Status](t, cs, "proxy_status", nil)
	if !status.DenyPrivate || countSpec(status.DenyHosts, "127.0.0.0/8") != 1 || !slices.Contains(status.DenyHosts, "169.254.0.0/16") {
		t.Fatalf("status %+v", status.Rules)
	}
	updated := testutil.Call[clientproxy.Rules](t, cs, "proxy_rules_update", map[string]any{
		"expected_revision": status.Revision,
		"allow_hosts":       []string{"*"},
		"deny_hosts":        status.DenyHosts,
	})
	if !updated.DenyPrivate || countSpec(updated.DenyHosts, "127.0.0.0/8") != 1 || countSpec(updated.DenyHosts, "169.254.0.0/16") != 1 {
		t.Fatalf("updated %+v", updated)
	}
	again, err := g.Status(clientproxy.StatusInput{})
	if err != nil || !again.DenyPrivate {
		t.Fatal("gateway lost the pin", err)
	}
	// The tool reports the rules that are enforced. A loopback destination still matches a pinned range.
	if rules, err := g.UpdateRules(clientproxy.UpdateRulesInput{ExpectedRevision: updated.Revision, AllowHosts: []string{"*"}, DenyHosts: nil}); err != nil || !rules.DenyPrivate || !slices.Contains(rules.DenyHosts, "127.0.0.0/8") {
		t.Fatalf("cleared %+v %v", rules, err)
	}
}

func TestProxyDenyUnresolvedStaysAfterRuleUpdate(t *testing.T) {
	g, err := newGateway(Options{Proxy: true, ProxyAllowHosts: []string{"*"}, ProxyDenyHosts: []string{"10.0.0.0/8"}, ProxyDenyUnresolved: true}, &channel.Options{})
	if err != nil {
		t.Fatal(err)
	}
	st, err := g.Status(clientproxy.StatusInput{})
	if err != nil || !st.DenyUnresolved || !slices.Contains(st.DenyHosts, "10.0.0.0/8") {
		t.Fatalf("status %+v %v", st.Rules, err)
	}
	_, err = newGateway(Options{ProxyDenyUnresolved: true}, &channel.Options{})
	if err == nil || !strings.Contains(err.Error(), "--proxy-deny-unresolved") || !strings.Contains(err.Error(), "--proxy") {
		t.Fatal(err)
	}
	updated, err := g.UpdateRules(clientproxy.UpdateRulesInput{ExpectedRevision: st.Revision, AllowHosts: []string{"*"}, DenyHosts: nil})
	if err != nil || !updated.DenyUnresolved || slices.Contains(updated.DenyHosts, "10.0.0.0/8") {
		t.Fatalf("updated %+v %v", updated, err)
	}
	again, err := g.Status(clientproxy.StatusInput{})
	if err != nil || !again.DenyUnresolved {
		t.Fatal(again.DenyUnresolved, err)
	}
}
