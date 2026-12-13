package forward

import (
	"context"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/channel"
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

func TestLocalDenyPrivateStatus(t *testing.T) {
	m, err := NewManager(nil, []string{"*"}, nil, []string{"10.0.0.0/8", "blocked.example"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m.PinLocalPrivateDeny()
	m.PinLocalPrivateDeny()
	st, err := m.Status(StatusInput{})
	if err != nil || !st.LocalDenyPrivate {
		t.Fatalf("%+v %v", st, err)
	}
	if countSpec(st.LocalDenyHosts, "10.0.0.0/8") != 1 || countSpec(st.LocalDenyHosts, "127.0.0.0/8") != 1 || countSpec(st.LocalDenyHosts, "169.254.0.0/16") != 1 {
		t.Fatalf("local_deny_hosts = %v", st.LocalDenyHosts)
	}
	if st.LocalDenyHosts[0] != "10.0.0.0/8" || st.LocalDenyHosts[1] != "blocked.example" {
		t.Fatalf("user rules were reordered: %v", st.LocalDenyHosts)
	}
	off, _ := NewManager(nil, []string{"*"}, nil, nil, nil)
	st, _ = off.Status(StatusInput{})
	if st.LocalDenyPrivate || slices.Contains(st.LocalDenyHosts, "127.0.0.0/8") {
		t.Fatalf("default status %+v", st)
	}
}

func TestLocalDenyPrivateBlocksOnTheBridge(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	s := start(t, sessionOptions{allowLocal: []string{"*"}, local: true, localDenyPrivate: true})
	for _, host := range []string{"127.0.0.1", "10.1.1.1", "169.254.169.254", "192.168.0.1", "::1"} {
		_, err := s.manager.Open(context.Background(), OpenInput{Direction: Local, Host: host, Port: port})
		if err == nil || !strings.Contains(err.Error(), "not allowed") {
			t.Errorf("%s: %v", host, err)
		}
	}
}

func TestForwardLocalDenyEnforcedOnTarget(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	// The bridge resolves localhost to a public address, so its own check allows the forward.
	// The target resolves it to loopback and must apply the CIDRs it was sent.
	stubLookup(t, map[string]string{"localhost": "192.0.2.1"})

	t.Run("deny-private", func(t *testing.T) {
		s := start(t, sessionOptions{allowLocal: []string{"*"}, local: true, localDenyPrivate: true})
		refuseLocalhostOnTarget(t, s, port)
	})
	t.Run("deny-host CIDR", func(t *testing.T) {
		s := start(t, sessionOptions{allowLocal: []string{"*"}, denyLocal: []string{"127.0.0.0/8", "::1/128"}, local: true})
		refuseLocalhostOnTarget(t, s, port)
	})
	t.Run("default connects", func(t *testing.T) {
		s := start(t, sessionOptions{allowLocal: []string{"*"}, local: true})
		f, err := s.manager.Open(context.Background(), OpenInput{Direction: Local, Host: "localhost", Port: port})
		if err != nil {
			t.Fatal(err)
		}
		roundTrip(t, dial(t, "127.0.0.1", f.ListenPort))
	})
}

func refuseLocalhostOnTarget(t *testing.T, s *session, port int) {
	t.Helper()
	f, err := s.manager.Open(context.Background(), OpenInput{Direction: Local, Host: "localhost", Port: port})
	if err != nil {
		t.Fatal(err)
	}
	c := dial(t, "127.0.0.1", f.ListenPort)
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	if n, _ := c.Read(make([]byte, 1)); n != 0 {
		t.Fatal("the target connected to loopback")
	}
	c.Close()
	e := s.waitEventFrom(t, "destination not allowed", "target")
	if e.Result != "denied" {
		t.Fatalf("event %+v", e)
	}
}

func TestPersistentForwardPrivateDenyOnTarget(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	s := start(t, sessionOptions{
		specs:            []Spec{{Local, "127.0.0.1", 0, "127.0.0.1", port}},
		local:            true,
		localDenyPrivate: true,
	})
	c := dial(t, "127.0.0.1", s.forward(t, 1).ListenPort)
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	if n, _ := c.Read(make([]byte, 1)); n != 0 {
		t.Fatal("persistent forward reached loopback")
	}
	c.Close()
	s.waitEventFrom(t, "destination not allowed", "target")
}

func TestSOCKSPrivateDenyOnTarget(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	stubLookup(t, map[string]string{"localhost": "192.0.2.1"})
	s := start(t, sessionOptions{
		specs:            []Spec{{SOCKS, "127.0.0.1", 0, "", 0}},
		allowLocal:       []string{"*"},
		local:            true,
		localDenyPrivate: true,
	})
	c, code := socksConnect(t, s.forward(t, 1).ListenPort, 3, []byte("localhost"), port, 1)
	c.Close()
	if code != socksNotAllowed {
		t.Fatalf("SOCKS reply %d", code)
	}
	s.waitEventFrom(t, "destination not allowed", "target")
}

func TestTargetDenyCIDRs(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	dialed := func(opt channel.DialOptions) error {
		t.Helper()
		pol, err := policy.New(policy.Options{AllowHosts: []string{"*", "localhost", "::ffff:127.0.0.1"}}, nil)
		if err != nil {
			t.Fatal(err)
		}
		tg := NewTarget(TargetOptions{Local: true, Policy: pol})
		var to, bo channel.Options
		tg.Register(&to)
		bo.Enable(channel.ForwardLocal)
		a, b := mcp.NewInMemoryTransports()
		done := make(chan error, 1)
		var targetConn mcp.Connection
		go func() {
			c, err := channel.Target(a, to).Connect(ctx)
			targetConn = c
			done <- err
		}()
		bridge, err := channel.Client(b, bo).Connect(ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer bridge.Close()
		if err := <-done; err != nil {
			t.Fatal(err)
		}
		defer targetConn.Close()
		c, err := bridge.(*channel.Conn).DialOptions(ctx, opt)
		if c != nil {
			defer c.Close()
		}
		return err
	}

	if err := dialed(channel.DialOptions{Kind: channel.KindForward, Host: "127.0.0.1", Port: port, Forward: 1}); err != nil {
		t.Fatalf("no extra CIDRs: %v", err)
	}
	err := dialed(channel.DialOptions{Kind: channel.KindForward, Host: "127.0.0.1", Port: port, Forward: 1, DenyCIDRs: policy.PrivateHostRules().CIDRSpecs()})
	if channel.Code(err) != channel.CodeNotAllowed {
		t.Fatalf("private CIDRs: %v", err)
	}
	err = dialed(channel.DialOptions{Kind: channel.KindForward, Host: "::ffff:127.0.0.1", Port: port, Forward: 1, DenyCIDRs: []string{"127.0.0.0/8"}})
	if channel.Code(err) != channel.CodeNotAllowed {
		t.Fatalf("mapped loopback: %v", err)
	}
	err = dialed(channel.DialOptions{Kind: channel.KindForward, Host: "192.0.2.1", Port: 80, Forward: 1, DenyCIDRs: []string{"not-a-cidr"}})
	if channel.Code(err) != channel.CodeNotAllowed {
		t.Fatalf("malformed CIDR: %v", err)
	}
	many := make([]string, 257)
	for i := range many {
		many[i] = "10.0.0.0/8"
	}
	err = dialed(channel.DialOptions{Kind: channel.KindForward, Host: "192.0.2.1", Port: 80, Forward: 1, DenyCIDRs: many})
	if channel.Code(err) != channel.CodeNotAllowed {
		t.Fatalf("too many CIDRs: %v", err)
	}
}
