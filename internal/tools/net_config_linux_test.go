package tools

import (
	"encoding/binary"
	"reflect"
	"strings"
	"testing"
)

// The /proc/net/route addresses are host-order words; the fixture is written for a little-endian host.
func skipBigEndian(t *testing.T) {
	t.Helper()
	if binary.NativeEndian.Uint16([]byte{1, 0}) != 1 {
		t.Skip("fixture is little-endian")
	}
}

const procRoute4 = "Iface\tDestination\tGateway \tFlags\tRefCnt\tUse\tMetric\tMask\t\tMTU\tWindow\tIRTT\n" +
	"eth0\t00000000\t0100A8C0\t0003\t0\t0\t100\t00000000\t0\t0\t0\n" +
	"eth0\t0000A8C0\t00000000\t0001\t0\t0\t100\t00FFFFFF\t0\t0\t0\n" +
	"docker0\t000011AC\t00000000\t0001\t0\t0\t0\t0000FFFF\t0\t0\t0\n" +
	"*\t0002000A\t00000000\t0201\t0\t0\t0\t00FFFFFF\t0\t0\t0\n" + // ip route add unreachable 10.0.2.0/24
	"broken line\n"

func TestParseProcRoute4(t *testing.T) {
	skipBigEndian(t)
	got := parseProcRoute4(strings.NewReader(procRoute4))
	want := []Route{
		{Family: "ipv4", Destination: "0.0.0.0", Gateway: "192.168.0.1", Mask: "0.0.0.0", PrefixLen: 0, Interface: "eth0", Metric: 100, Flags: "UG"},
		{Family: "ipv4", Destination: "192.168.0.0", Gateway: "0.0.0.0", Mask: "255.255.255.0", PrefixLen: 24, Interface: "eth0", Metric: 100, Flags: "U"},
		{Family: "ipv4", Destination: "172.17.0.0", Gateway: "0.0.0.0", Mask: "255.255.0.0", PrefixLen: 16, Interface: "docker0", Metric: 0, Flags: "U"},
		{Family: "ipv4", Destination: "10.0.2.0", Gateway: "0.0.0.0", Mask: "255.255.255.0", PrefixLen: 24, Interface: "*", Metric: 0, Flags: "U!"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

const procRoute6 = "00000000000000000000000000000001 80 00000000000000000000000000000000 00 00000000000000000000000000000000 00000000 00000003 00000000 80200001       lo\n" +
	"fe800000000000000000000000000000 40 00000000000000000000000000000000 00 00000000000000000000000000000000 00000100 00000001 00000000 00000001     eth0\n" +
	"00000000000000000000000000000000 00 00000000000000000000000000000000 00 fe80000000000000aaaabbbbccccdddd 00000400 00000001 00000000 00000003     eth0\n"

func TestParseProcRoute6(t *testing.T) {
	got := parseProcRoute6(strings.NewReader(procRoute6))
	want := []Route{
		{Family: "ipv6", Destination: "::1", PrefixLen: 128, Interface: "lo", Metric: 0, Flags: "U"},
		{Family: "ipv6", Destination: "fe80::", PrefixLen: 64, Interface: "eth0", Metric: 256, Flags: "U"},
		{Family: "ipv6", Destination: "::", Gateway: "fe80::aaaa:bbbb:cccc:dddd", PrefixLen: 0, Interface: "eth0", Metric: 1024, Flags: "UG"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestRouteFlags(t *testing.T) {
	if got := routeFlags(0x1 | 0x2 | 0x4 | 0x8 | 0x10 | 0x20); got != "UGHDM" { // 0x8 is RTF_REINSTATE
		t.Errorf("flags %q", got)
	}
	if got := routeFlags(0x200 | 0x1); got != "U!" {
		t.Errorf("reject %q", got)
	}
}
