package tools

import (
	"context"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/hondarer/backscratcher-mcp/internal/config"
)

func TestNetListInterfacesSampleMSValidation(t *testing.T) {
	d := &Deps{Cfg: config.Default()}
	for _, ms := range []int{-1, 50, 5001} {
		if _, _, err := d.netListInterfaces(context.Background(), nil, NetListInterfacesInput{SampleMS: ms}); err == nil || !strings.Contains(err.Error(), "sample_ms") {
			t.Errorf("sample_ms=%d: err = %v", ms, err)
		}
	}
}

func TestIfStatsWithRates(t *testing.T) {
	prev := IfStats{RxBytes: 1000, TxBytes: 500, RxPackets: 10, TxPackets: 5}
	cur := IfStats{RxBytes: 3000, TxBytes: 500, RxPackets: 30, TxPackets: 6}
	got := cur.withRates(prev, 2*time.Second)
	if got.RxBytesPerSec == nil || *got.RxBytesPerSec != 1000 || *got.TxBytesPerSec != 0 || *got.RxPacketsPerSec != 10 || *got.TxPacketsPerSec != 0.5 {
		t.Errorf("rates = %+v", got)
	}
	// A counter that went down leaves out all the rates.
	reset := IfStats{RxBytes: 10, TxBytes: 600, RxPackets: 30, TxPackets: 6}
	if got := reset.withRates(prev, time.Second); got.RxBytesPerSec != nil || got.TxBytesPerSec != nil {
		t.Errorf("reset counter has rates: %+v", got)
	}
}

func TestNetListInterfacesLiveStats(t *testing.T) {
	d := &Deps{Cfg: config.Default()}
	_, out, err := d.netListInterfaces(context.Background(), nil, NetListInterfacesInput{SampleMS: 100})
	if err != nil {
		t.Fatal(err)
	}
	if out.SampledMS < 90 {
		t.Errorf("sampled_ms = %d", out.SampledMS)
	}
	found := 0
	for _, i := range out.Interfaces {
		if i.Stats == nil {
			continue
		}
		found++
		if i.Stats.RxBytesPerSec != nil && (*i.Stats.RxBytesPerSec < 0 || *i.Stats.TxBytesPerSec < 0) {
			t.Errorf("%s: negative rate %+v", i.Name, i.Stats)
		}
	}
	if found == 0 {
		if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
			t.Skip("interface counters are not available on this OS")
		}
		t.Error("no interface has stats")
	}
}
