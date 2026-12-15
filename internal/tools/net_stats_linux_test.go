package tools

import (
	"net"
	"os"
	"path/filepath"
	"testing"
)

func TestReadIfStatsFakeTree(t *testing.T) {
	root := t.TempDir()
	old := sysClassNet
	sysClassNet = root
	t.Cleanup(func() { sysClassNet = old })
	write := func(iface string, vals map[string]string) {
		dir := filepath.Join(root, iface, "statistics")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		for k, v := range vals {
			if err := os.WriteFile(filepath.Join(dir, k), []byte(v+"\n"), 0o644); err != nil {
				t.Fatal(err)
			}
		}
	}
	write("eth0", map[string]string{"rx_bytes": "1", "tx_bytes": "2", "rx_packets": "3", "tx_packets": "4", "rx_errors": "5", "tx_errors": "6", "rx_dropped": "7", "tx_dropped": "8"})
	write("bad0", map[string]string{"rx_bytes": "1"})
	got := readIfStats([]net.Interface{{Name: "eth0"}, {Name: "bad0"}, {Name: "none0"}})
	want := IfStats{RxBytes: 1, TxBytes: 2, RxPackets: 3, TxPackets: 4, RxErrors: 5, TxErrors: 6, RxDropped: 7, TxDropped: 8}
	if len(got) != 1 || got["eth0"] != want {
		t.Errorf("got %+v", got)
	}
}
