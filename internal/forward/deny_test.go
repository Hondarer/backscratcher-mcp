package forward

import (
	"context"
	"net"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

// stubLookup makes policy resolve the names in table, and leaves other names to the real resolver.
func stubLookup(t *testing.T, table map[string]string) {
	t.Helper()
	orig := policy.LookupIP
	policy.LookupIP = func(host string) ([]net.IP, error) {
		if a, ok := table[host]; ok {
			return []net.IP{net.ParseIP(a)}, nil
		}
		return orig(host)
	}
	t.Cleanup(func() { policy.LookupIP = orig })
}

func TestForwardOpenDeny(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	stubLookup(t, map[string]string{"internal.example": "10.1.2.3"})
	s := start(t, sessionOptions{
		allowLocal: []string{"*"}, allowRemote: []string{"*"},
		denyLocal:  []string{"blocked.example", "10.0.0.0/8", "127.0.0.1:" + strconv.Itoa(port+1)},
		denyRemote: []string{"blocked.example", "10.0.0.0/8", "127.0.0.1:" + strconv.Itoa(port+1)},
		local:      true, remote: true,
	})
	ctx := context.Background()
	for _, dir := range []string{Local, Remote} {
		for _, in := range []OpenInput{
			{Direction: dir, Host: "blocked.example", Port: 80},  // name
			{Direction: dir, Host: "BLOCKED.example.", Port: 80}, // spelling
			{Direction: dir, Host: "10.9.9.9", Port: 80},         // CIDR, address
			{Direction: dir, Host: "internal.example", Port: 80}, // CIDR, name resolved on the bridge
			{Direction: dir, Host: "127.0.0.1", Port: port + 1},  // port
		} {
			_, err := s.manager.Open(ctx, in)
			if err == nil || !strings.Contains(err.Error(), "is not allowed by --forward-"+dir+"-allow-host") {
				t.Errorf("%+v: %v, want the allow rule error", in, err)
			}
		}
		// Another port of the same host is not denied, so '*' allows it.
		f, err := s.manager.Open(ctx, OpenInput{Direction: dir, Host: "127.0.0.1", Port: port})
		if err != nil {
			t.Fatalf("%s: %v", dir, err)
		}
		roundTrip(t, dial(t, "127.0.0.1", f.ListenPort))
	}
	if _, err := s.manager.Open(ctx, OpenInput{Direction: SOCKS}); err != nil {
		t.Fatalf("socks: %v", err)
	}
}

// A deny rule of one direction does not apply to the other.
func TestForwardDenyDirections(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	s := start(t, sessionOptions{allowLocal: []string{"*"}, allowRemote: []string{"*"}, denyLocal: []string{"127.0.0.1"}, local: true, remote: true})
	if _, err := s.manager.Open(context.Background(), OpenInput{Direction: Local, Host: "127.0.0.1", Port: port}); err == nil {
		t.Fatal("local forward to a denied destination opened")
	}
	if _, err := s.manager.Open(context.Background(), OpenInput{Direction: Remote, Host: "127.0.0.1", Port: port}); err != nil {
		t.Fatal(err)
	}
}

func TestSOCKSDeny(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	stubLookup(t, map[string]string{"internal.example": "10.1.2.3"})
	s := start(t, sessionOptions{
		specs:      []Spec{{SOCKS, "127.0.0.1", 0, "", 0}},
		allowLocal: []string{"*"},
		denyLocal:  []string{"blocked.example", "10.0.0.0/8", "127.0.0.2:*"},
		local:      true,
	})
	sp := s.forward(t, 1).ListenPort
	for _, tc := range []struct {
		atyp byte
		addr []byte
	}{
		{3, []byte("blocked.example")},
		{3, []byte("internal.example")},
		{1, []byte{10, 0, 0, 1}},
		{1, []byte{127, 0, 0, 2}},
	} {
		c, code := socksConnect(t, sp, tc.atyp, tc.addr, port, 1)
		c.Close()
		if code != socksNotAllowed {
			t.Fatalf("%q: reply %d, want %d", tc.addr, code, socksNotAllowed)
		}
		e := s.waitEventFrom(t, "destination not allowed", "bridge")
		if e.Result != "denied" {
			t.Errorf("event %+v, want denied", e)
		}
	}
	c, code := socksConnect(t, sp, 1, []byte{127, 0, 0, 1}, port, 1)
	if code != socksSucceeded {
		t.Fatalf("allowed destination: reply %d", code)
	}
	roundTrip(t, c)
}

// The bridge does not check persistent forwards against the deny rules, and host rules such as these
// are not sent to the target. The target checks CIDR deny rules for persistent local forwards (see
// TestPersistentForwardPrivateDenyOnTarget).
func TestPersistentForwardsIgnoreDeny(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	s := start(t, sessionOptions{
		specs:      []Spec{{Local, "127.0.0.1", 0, "127.0.0.1", port}, {Remote, "127.0.0.1", 0, "127.0.0.1", port}},
		denyLocal:  []string{"127.0.0.1"},
		denyRemote: []string{"127.0.0.1"},
		local:      true, remote: true,
	})
	roundTrip(t, dial(t, "127.0.0.1", s.forward(t, 1).ListenPort))
	roundTrip(t, dial(t, "127.0.0.1", s.forward(t, 2).ListenPort))
}

// A name that resolves, when the bridge connects, to an address a deny CIDR covers is refused for a
// remote forward, although the check at forward_open saw another address.
func TestRemoteDenyChecksConnectedAddress(t *testing.T) {
	port := echoServer(t, "tcp4", "127.0.0.1:0")
	stubLookup(t, map[string]string{"localhost": "192.0.2.1"})
	s := start(t, sessionOptions{
		allowRemote: []string{"localhost"}, denyRemote: []string{"127.0.0.0/8", "::1/128"}, remote: true,
	})
	f, err := s.manager.Open(context.Background(), OpenInput{Direction: Remote, Host: "localhost", Port: port})
	if err != nil {
		t.Fatal(err)
	}
	c := dial(t, "127.0.0.1", f.ListenPort)
	c.SetReadDeadline(time.Now().Add(5 * time.Second))
	if n, _ := c.Read(make([]byte, 1)); n != 0 {
		t.Fatal("denied address connected")
	}
	c.Close()
	s.waitEventFrom(t, "destination not allowed", "bridge")
}

func TestStatusDenyHosts(t *testing.T) {
	m, err := NewManager(nil, []string{"*"}, []string{"*"}, []string{"a.example", "10.0.0.0/8:80"}, []string{"b.example"})
	if err != nil {
		t.Fatal(err)
	}
	st, err := m.Status(StatusInput{})
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(st.LocalDenyHosts, []string{"a.example", "10.0.0.0/8:80"}) || !slices.Equal(st.RemoteDenyHosts, []string{"b.example"}) {
		t.Fatalf("status %+v", st)
	}
	m, _ = NewManager(nil, []string{"*"}, nil, nil, nil)
	st, _ = m.Status(StatusInput{})
	if st.LocalDenyHosts == nil || st.RemoteDenyHosts == nil || len(st.LocalDenyHosts)+len(st.RemoteDenyHosts) != 0 {
		t.Fatalf("empty status %+v", st)
	}
	if _, err = NewManager(nil, nil, nil, []string{"unix:/x"}, nil); err == nil || !strings.Contains(err.Error(), "--forward-local-deny-host") {
		t.Fatalf("unix rule: %v", err)
	}
}
