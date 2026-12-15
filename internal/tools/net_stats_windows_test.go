package tools

import (
	"testing"

	"golang.org/x/sys/windows"
)

func TestIfStatsFromRow(t *testing.T) {
	r := windows.MibIfRow2{InOctets: 1, OutOctets: 2, InUcastPkts: 3, InNUcastPkts: 4, OutUcastPkts: 5, OutNUcastPkts: 6, InErrors: 7, OutErrors: 8, InDiscards: 9, OutDiscards: 10}
	want := IfStats{RxBytes: 1, TxBytes: 2, RxPackets: 7, TxPackets: 11, RxErrors: 7, TxErrors: 8, RxDropped: 9, TxDropped: 10}
	if got := ifStatsFromRow(&r); got != want {
		t.Errorf("got %+v", got)
	}
}
