package tools

import (
	"reflect"
	"testing"
)

const netstatFixture = `
Active Connections

  Proto  Local Address          Foreign Address        State           PID
  TCP    0.0.0.0:135            0.0.0.0:0              LISTENING       1032
  TCP    127.0.0.1:50123        127.0.0.1:8080         ESTABLISHED     4242
  TCP    192.168.1.10:49800     52.1.2.3:443           TIME_WAIT       0
  TCP    [::]:445               [::]:0                 LISTENING       4
  TCP    [fe80::1%4]:49700      [fe80::2%4]:80         FIN_WAIT_2      777
  UDP    0.0.0.0:123            *:*                                    2048
  UDP    [::1]:1900             *:*                                    2048
`

func TestParseNetstat(t *testing.T) {
	got := parseNetstat(netstatFixture)
	want := []Connection{
		{Proto: "tcp", LocalAddr: "0.0.0.0", LocalPort: 135, RemoteAddr: "0.0.0.0", State: "LISTEN", PID: 1032},
		{Proto: "tcp", LocalAddr: "127.0.0.1", LocalPort: 50123, RemoteAddr: "127.0.0.1", RemotePort: 8080, State: "ESTABLISHED", PID: 4242},
		{Proto: "tcp", LocalAddr: "192.168.1.10", LocalPort: 49800, RemoteAddr: "52.1.2.3", RemotePort: 443, State: "TIME_WAIT"},
		{Proto: "tcp6", LocalAddr: "::", LocalPort: 445, RemoteAddr: "::", State: "LISTEN", PID: 4},
		{Proto: "tcp6", LocalAddr: "fe80::1", LocalPort: 49700, RemoteAddr: "fe80::2", RemotePort: 80, State: "FIN_WAIT2", PID: 777},
		{Proto: "udp", LocalAddr: "0.0.0.0", LocalPort: 123, RemoteAddr: "*", State: "UNCONN", PID: 2048},
		{Proto: "udp6", LocalAddr: "::1", LocalPort: 1900, RemoteAddr: "*", State: "UNCONN", PID: 2048},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got  %+v\nwant %+v", got, want)
	}
}

func TestFilterConnections(t *testing.T) {
	all := []Connection{
		{Proto: "tcp", LocalAddr: "127.0.0.1", LocalPort: 8080, State: "LISTEN", PID: 10},
		{Proto: "tcp", LocalAddr: "127.0.0.1", LocalPort: 50000, RemoteAddr: "127.0.0.1", RemotePort: 8080, State: "ESTABLISHED", PID: 11},
		{Proto: "tcp6", LocalAddr: "::1", LocalPort: 50001, RemoteAddr: "::1", RemotePort: 9000, State: "TIME_WAIT"},
		{Proto: "udp", LocalAddr: "0.0.0.0", LocalPort: 53, State: "UNCONN", PID: 12},
	}
	sel, sum := filterConnections(all, "tcp", "", 0, 0)
	if len(sel) != 3 || sel[0].LocalPort != 8080 || sel[1].LocalPort != 50000 || sel[2].Proto != "tcp6" {
		t.Errorf("tcp: %+v", sel)
	}
	if !reflect.DeepEqual(sum, map[string]int{"LISTEN": 1, "ESTABLISHED": 1, "TIME_WAIT": 1}) {
		t.Errorf("summary: %v", sum)
	}
	// The state filter narrows the result but not the summary; it is case-insensitive and accepts netstat spellings.
	sel, sum = filterConnections(all, "all", "established", 0, 0)
	if len(sel) != 1 || sel[0].PID != 11 || len(sum) != 4 {
		t.Errorf("state: %+v %v", sel, sum)
	}
	if sel, _ = filterConnections(all, "all", "LISTENING", 0, 0); len(sel) != 1 || sel[0].LocalPort != 8080 {
		t.Errorf("LISTENING: %+v", sel)
	}
	// port matches the local or the remote port.
	if sel, _ = filterConnections(all, "all", "", 8080, 0); len(sel) != 2 {
		t.Errorf("port: %+v", sel)
	}
	if sel, _ = filterConnections(all, "all", "", 0, 12); len(sel) != 1 || sel[0].Proto != "udp" {
		t.Errorf("pid: %+v", sel)
	}
}
