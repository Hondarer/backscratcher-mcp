package tools

import (
	"net"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestAdapterDNS(t *testing.T) {
	servers, search := adapterDNS([]dnsAdapter{
		{up: true, servers: []net.IP{net.ParseIP("192.0.2.1").To4(), net.ParseIP("fec0:0:0:ffff::1"), net.ParseIP("2001:db8::53")}, suffixes: []string{"corp.example", "lab.example", ""}},
		{up: false, servers: []net.IP{net.ParseIP("198.51.100.1")}, suffixes: []string{"down.example"}},
		{up: true, servers: []net.IP{net.ParseIP("fec0:0:0:ffff::3"), net.ParseIP("192.0.2.2"), net.ParseIP("192.0.2.1"), net.ParseIP("fec0:0:0:ffff::53")}, suffixes: []string{"lab.example", "vpn.example"}},
	})
	if !slices.Equal(servers, []string{"192.0.2.1", "2001:db8::53", "192.0.2.2", "fec0:0:0:ffff::53"}) {
		t.Errorf("servers %v", servers)
	}
	if !slices.Equal(search, []string{"corp.example", "lab.example", "vpn.example"}) {
		t.Errorf("search %v", search)
	}
}

// The adapters of this machine can be read, whatever its display language is.
func TestDNSAdapters(t *testing.T) {
	adapters, err := dnsAdapters()
	if err != nil || len(adapters) == 0 {
		t.Fatalf("%d adapters, err %v", len(adapters), err)
	}
	servers, search := adapterDNS(adapters)
	t.Logf("%d adapters, %d DNS servers, %d search domains", len(adapters), len(servers), len(search))
}

// The names of the processes come from Windows itself and include this test.
func TestProcessNames(t *testing.T) {
	names, err := processNames()
	exe, xerr := os.Executable()
	if err != nil || xerr != nil || !strings.EqualFold(names[os.Getpid()], filepath.Base(exe)) {
		t.Errorf("pid %d is %q, want %s (%v, %v)", os.Getpid(), names[os.Getpid()], exe, err, xerr)
	}
}
