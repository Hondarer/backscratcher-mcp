package tools

import (
	"context"
	"errors"
	"runtime"
	"testing"
	"time"
)

const diskstatsFixture = ` 259       0 nvme0n1 100 5 2000 300 200 7 4000 600 3 700 900 0 0 0 0
 259       1 nvme0n1p1 90 5 1800 280 190 7 3800 580 0 650 860 0 0 0 0
   7       0 loop0 0 0 0 0 0 0 0 0 0 0 0 0 0 0 0
   7       1 loop1 4 0 8 1 0 0 0 0 0 1 1 0 0 0 0
   1       0 ram0 0 0 0 0 0 0 0 0 0 0 0
   8       0 sda 12 0 24 5 6 0 12 3
garbage line
`

func TestParseDiskstats(t *testing.T) {
	devs := parseDiskstats(diskstatsFixture, false)
	var names []string
	for _, d := range devs {
		names = append(names, d.Name)
	}
	want := []string{"nvme0n1", "nvme0n1p1", "loop1"}
	if len(names) != len(want) {
		t.Fatalf("names %v, want %v", names, want)
	}
	for i := range want {
		if names[i] != want[i] {
			t.Fatalf("names %v, want %v", names, want)
		}
	}
	d := devs[0]
	if d.Reads != 100 || d.Writes != 200 || d.ReadBytes != 2000*512 || d.WriteBytes != 4000*512 ||
		d.ReadTimeMS != 300 || d.WriteTimeMS != 600 || d.InProgress != 3 || d.IOTimeMS == nil || *d.IOTimeMS != 700 {
		t.Errorf("%+v", d)
	}
	if all := parseDiskstats(diskstatsFixture, true); len(all) != 5 { // ram0 and loop0 included; the short sda line is not
		t.Errorf("all: %d devices", len(all))
	}
}

func TestApplyDiskRatesLinux(t *testing.T) {
	io1, io2 := uint64(1000), uint64(1500)
	before := []DiskDevice{{Name: "sda", Reads: 10, Writes: 20, ReadBytes: 1000, WriteBytes: 2000, IOTimeMS: &io1}, {Name: "old", Reads: 5}}
	after := []DiskDevice{
		{Name: "sda", Reads: 30, Writes: 60, ReadBytes: 5000, WriteBytes: 10000, IOTimeMS: &io2},
		{Name: "new", Reads: 1},
		{Name: "old", Reads: 1}, // counter reset
	}
	applyDiskRates(before, after, 2*time.Second)
	s := after[0]
	if *s.ReadsPerSec != 10 || *s.WritesPerSec != 20 || *s.ReadBytesPerSec != 2000 || *s.WriteBytesPerSec != 4000 || *s.UtilPercent != 25 {
		t.Errorf("%+v", s)
	}
	if after[1].ReadsPerSec != nil || after[2].ReadsPerSec != nil {
		t.Error("rates for a new or reset device")
	}
}

func TestApplyDiskRatesWindows(t *testing.T) {
	before := []DiskDevice{{Name: "PhysicalDrive0", idle100ns: 1000, query100ns: 2000}}
	after := []DiskDevice{{Name: "PhysicalDrive0", ReadBytes: 100, idle100ns: 1000 + 7500, query100ns: 2000 + 10000}}
	applyDiskRates(before, after, time.Second)
	if u := after[0].UtilPercent; u == nil || *u != 25 {
		t.Errorf("util %v", u)
	}
	if *after[0].ReadBytesPerSec != 100 {
		t.Errorf("rate %v", *after[0].ReadBytesPerSec)
	}
	// Busy time above the window is limited to 100.
	io1, io2 := uint64(0), uint64(5000)
	a := []DiskDevice{{Name: "x", IOTimeMS: &io1}}
	b := []DiskDevice{{Name: "x", IOTimeMS: &io2}}
	applyDiskRates(a, b, time.Second)
	if *b[0].UtilPercent != 100 {
		t.Errorf("util %v", *b[0].UtilPercent)
	}
}

func TestDiskListIOStatsArgs(t *testing.T) {
	d := logDeps()
	ctx := context.Background()
	if _, _, err := d.diskList(ctx, nil, DiskListInput{SampleMS: 200}); err == nil || err.Error() != "sample_ms requires io_stats" {
		t.Errorf("err = %v", err)
	}
	for _, ms := range []int{99, 5001} {
		if _, _, err := d.diskList(ctx, nil, DiskListInput{IOStats: true, SampleMS: ms}); err == nil {
			t.Errorf("sample_ms %d accepted", ms)
		}
	}
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("disk_list is supported on Linux and Windows only")
	}
	cctx, cancel := context.WithCancel(ctx)
	cancel()
	if _, _, err := d.diskList(cctx, nil, DiskListInput{IOStats: true, SampleMS: 100}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled err = %v", err)
	}
	_, out, err := d.diskList(ctx, nil, DiskListInput{})
	if err != nil || out.Devices != nil {
		t.Errorf("devices without io_stats: %v %v", err, out.Devices)
	}
	_, out, err = d.diskList(ctx, nil, DiskListInput{IOStats: true, Offset: 1})
	if err != nil || out.Devices != nil {
		t.Errorf("devices on a later page: %v %v", err, out.Devices)
	}
}

func TestDiskListIOStatsLive(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("disk_list is supported on Linux and Windows only")
	}
	d := logDeps()
	_, out, err := d.diskList(context.Background(), nil, DiskListInput{IOStats: true, SampleMS: 200})
	if err != nil {
		t.Fatal(err)
	}
	if out.Devices == nil {
		t.Fatal("devices missing")
	}
	if len(*out.Devices) == 0 {
		t.Skipf("no block device statistics here (io_stats_error: %q)", out.IOStatsError)
	}
	if out.SampledMS < 200 {
		t.Errorf("sampled_ms %d", out.SampledMS)
	}
	for _, dev := range *out.Devices {
		if dev.Name == "" || dev.ReadBytesPerSec == nil || *dev.ReadBytesPerSec < 0 || *dev.WriteBytesPerSec < 0 || *dev.ReadsPerSec < 0 || *dev.WritesPerSec < 0 {
			t.Errorf("%+v", dev)
		}
		if dev.UtilPercent != nil && (*dev.UtilPercent < 0 || *dev.UtilPercent > 100) {
			t.Errorf("util %v", *dev.UtilPercent)
		}
	}
}
