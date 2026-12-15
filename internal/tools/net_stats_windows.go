package tools

import (
	"net"

	"golang.org/x/sys/windows"
)

// readIfStats reads the MIB_IF_ROW2 of each interface (GetIfEntry2Ex with MibIfTableNormal, the
// extended form of GetIfEntry2). Interfaces that cannot be read are absent from the result.
func readIfStats(ifs []net.Interface) map[string]IfStats {
	out := map[string]IfStats{}
	for _, i := range ifs {
		row := windows.MibIfRow2{InterfaceIndex: uint32(i.Index)}
		if err := windows.GetIfEntry2Ex(windows.MibIfTableNormal, &row); err != nil {
			continue
		}
		out[i.Name] = ifStatsFromRow(&row)
	}
	return out
}

// ifStatsFromRow converts a MIB_IF_ROW2. Packets are the unicast and non-unicast counts together.
func ifStatsFromRow(r *windows.MibIfRow2) IfStats {
	return IfStats{
		RxBytes: r.InOctets, TxBytes: r.OutOctets,
		RxPackets: r.InUcastPkts + r.InNUcastPkts, TxPackets: r.OutUcastPkts + r.OutNUcastPkts,
		RxErrors: r.InErrors, TxErrors: r.OutErrors,
		RxDropped: r.InDiscards, TxDropped: r.OutDiscards,
	}
}
