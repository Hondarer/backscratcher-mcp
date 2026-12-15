package tools

import (
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// sysClassNet is the root of the interface tree; tests replace it.
var sysClassNet = "/sys/class/net"

// readIfStats reads /sys/class/net/<name>/statistics/ of each interface. Interfaces whose counters
// cannot be read are absent from the result.
func readIfStats(ifs []net.Interface) map[string]IfStats {
	out := map[string]IfStats{}
	for _, i := range ifs {
		dir := filepath.Join(sysClassNet, i.Name, "statistics")
		var st IfStats
		ok := true
		for name, dst := range map[string]*uint64{
			"rx_bytes": &st.RxBytes, "tx_bytes": &st.TxBytes, "rx_packets": &st.RxPackets, "tx_packets": &st.TxPackets,
			"rx_errors": &st.RxErrors, "tx_errors": &st.TxErrors, "rx_dropped": &st.RxDropped, "tx_dropped": &st.TxDropped,
		} {
			b, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				ok = false
				break
			}
			v, err := strconv.ParseUint(strings.TrimSpace(string(b)), 10, 64)
			if err != nil {
				ok = false
				break
			}
			*dst = v
		}
		if ok {
			out[i.Name] = st
		}
	}
	return out
}
