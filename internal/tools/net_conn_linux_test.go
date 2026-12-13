package tools

import (
	"reflect"
	"strings"
	"testing"
)

const procNetTCP = `  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 0100007F:1F90 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 12345 1 0000000000000000 100 0 0 10 0
   1: 0100007F:E2A4 0100007F:1F90 01 00000000:00000000 00:00000000 00000000  1000        0 23456 1 0000000000000000 20 4 30 10 -1
   2: 0A01A8C0:B3C2 0101A8C0:01BB 06 00000000:00000000 03:000009A8 00000000     0        0 0 3 0000000000000000
   3: 0A01A8C0:B3C3 0101A8C0:01BB 08 00000000:00000000 00:00000000 00000000  1000        0 34567 1 0000000000000000 20 4 30 10 -1
   garbage line
`

const procNetTCP6 = `  sl  local_address                         remote_address                        st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode
   0: 00000000000000000000000001000000:1F90 00000000000000000000000000000000:0000 0A 00000000:00000000 00:00000000 00000000     0        0 45678 1 0000000000000000 100 0 0 10 0
`

const procNetUDP = `   sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode ref pointer drops
  100: 00000000:0044 00000000:0000 07 00000000:00000000 00:00000000 00000000     0        0 56789 2 0000000000000000 0
  101: 0100007F:D431 0100007F:0035 01 00000000:00000000 00:00000000 00000000  1000        0 67890 2 0000000000000000 0
`

func TestParseProcNetConns(t *testing.T) {
	got := parseProcNetConns(strings.NewReader(procNetTCP), "tcp")
	want := []Connection{
		{Proto: "tcp", LocalAddr: "127.0.0.1", LocalPort: 8080, RemoteAddr: "0.0.0.0", State: "LISTEN", inode: "12345"},
		{Proto: "tcp", LocalAddr: "127.0.0.1", LocalPort: 0xE2A4, RemoteAddr: "127.0.0.1", RemotePort: 8080, State: "ESTABLISHED", inode: "23456"},
		{Proto: "tcp", LocalAddr: "192.168.1.10", LocalPort: 0xB3C2, RemoteAddr: "192.168.1.1", RemotePort: 443, State: "TIME_WAIT", inode: "0"},
		{Proto: "tcp", LocalAddr: "192.168.1.10", LocalPort: 0xB3C3, RemoteAddr: "192.168.1.1", RemotePort: 443, State: "CLOSE_WAIT", inode: "34567"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("tcp:\n got %+v\nwant %+v", got, want)
	}

	got = parseProcNetConns(strings.NewReader(procNetTCP6), "tcp6")
	if len(got) != 1 || got[0].LocalAddr != "::1" || got[0].LocalPort != 8080 || got[0].RemoteAddr != "::" || got[0].State != "LISTEN" {
		t.Errorf("tcp6: %+v", got)
	}

	got = parseProcNetConns(strings.NewReader(procNetUDP), "udp")
	if len(got) != 2 || got[0].State != "UNCONN" || got[0].LocalPort != 68 || got[1].State != "ESTABLISHED" || got[1].RemotePort != 53 {
		t.Errorf("udp: %+v", got)
	}
}

func TestProcNetState(t *testing.T) {
	for _, c := range []struct{ proto, st, want string }{
		{"tcp", "0a", "LISTEN"}, {"tcp", "0B", "CLOSING"}, {"tcp", "03", "SYN_RECV"},
		{"udp6", "07", "UNCONN"}, {"tcp", "07", "CLOSE"}, {"tcp", "FF", "UNKNOWN(FF)"},
	} {
		if got := procNetState(c.proto, c.st); got != c.want {
			t.Errorf("procNetState(%s, %s) = %s, want %s", c.proto, c.st, got, c.want)
		}
	}
}
