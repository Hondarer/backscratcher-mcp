package policy

import (
	"context"
	"net"
	"strconv"
	"strings"
	"testing"
)

func listen(t *testing.T) (addr string, port int) {
	t.Helper()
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
	port = ln.Addr().(*net.TCPAddr).Port
	return ln.Addr().String(), port
}

// A name that passed CheckHost can resolve to a different address when it is connected to. DialContext
// must therefore check the address it connects to, without relying on the earlier check.
func TestDialContextChecksTheConnectedAddress(t *testing.T) {
	addr, port := listen(t)
	host := "rebinding.example"
	for _, tc := range []struct {
		name  string
		hosts []string
		allow bool
	}{
		{"address outside the CIDR rule", []string{"10.0.0.0/8"}, false},
		{"address inside the CIDR rule", []string{"127.0.0.0/8"}, true},
		{"CIDR rule with a non-matching port", []string{"127.0.0.0/8:" + strconv.Itoa(port+1)}, false},
		{"CIDR rule with the port", []string{"127.0.0.0/8:" + strconv.Itoa(port)}, true},
		{"a host-name rule is not restricted by address", []string{host}, true},
		{"no rules", nil, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, err := New(Options{AllowHosts: tc.hosts}, nil)
			if err != nil {
				t.Fatal(err)
			}
			// The control function stands in for a dial of the name that resolved to the loopback address.
			ctl := p.Control(host, port)
			if ctl == nil {
				if !tc.allow {
					t.Fatal("no restriction was applied")
				}
				return
			}
			err = ctl("tcp", addr, nil)
			if tc.allow && err != nil {
				t.Fatalf("refused: %v", err)
			}
			if !tc.allow && (err == nil || !strings.Contains(err.Error(), "policy:")) {
				t.Fatalf("err = %v, want a policy error", err)
			}
		})
	}
}

func TestDialContext(t *testing.T) {
	addr, _ := listen(t)
	deny, _ := New(Options{AllowHosts: []string{"10.0.0.0/8"}}, nil)
	if c, err := deny.DialContext(context.Background(), "tcp", addr); err == nil {
		c.Close()
		t.Fatal("connected to an address outside the CIDR rule")
	} else if !strings.Contains(err.Error(), "policy:") {
		t.Fatalf("err = %v, want a policy error", err)
	}
	allow, _ := New(Options{AllowHosts: []string{"127.0.0.0/8"}}, nil)
	c, err := allow.DialContext(context.Background(), "tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
	var none *Policy
	c, err = none.DialContext(context.Background(), "tcp", addr)
	if err != nil {
		t.Fatal(err)
	}
	c.Close()
}
