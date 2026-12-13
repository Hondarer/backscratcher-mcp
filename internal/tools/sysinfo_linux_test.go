package tools

import (
	"slices"
	"testing"
)

func TestParseOSRelease(t *testing.T) {
	if got := parseOSRelease("NAME=\"Ubuntu\"\nPRETTY_NAME=\"Ubuntu 24.04 LTS\"\nID=ubuntu\n"); got != "Ubuntu 24.04 LTS" {
		t.Errorf("got %q", got)
	}
	if got := parseOSRelease("# comment\nNAME=Alpine\nVERSION='3.20'\n"); got != "Alpine 3.20" {
		t.Errorf("fallback got %q", got)
	}
	if got := parseOSRelease(""); got != "" {
		t.Errorf("empty got %q", got)
	}
}

func TestParseProcFiles(t *testing.T) {
	if got := parseUptime("350735.47 234388.90\n"); got != 350735 {
		t.Errorf("uptime %d", got)
	}
	if got := parseUptime("junk"); got != 0 {
		t.Errorf("bad uptime %d", got)
	}
	if got := parseLoadAvg("0.20 0.18 0.12 1/80 11206\n"); !slices.Equal(got, []float64{0.20, 0.18, 0.12}) {
		t.Errorf("loadavg %v", got)
	}
	if parseLoadAvg("0.2 x") != nil {
		t.Error("bad loadavg accepted")
	}
	mem := parseMeminfo("MemTotal:       16000 kB\nMemFree: 1000 kB\nMemAvailable:    6000 kB\nSwapTotal: 2000 kB\nSwapFree: 500 kB\n")
	want := SysMemory{TotalBytes: 16000 << 10, AvailableBytes: 6000 << 10, UsedBytes: 10000 << 10, SwapTotalBytes: 2000 << 10, SwapFreeBytes: 500 << 10}
	if mem == nil || *mem != want {
		t.Errorf("meminfo %+v, want %+v", mem, want)
	}
	if parseMeminfo("nothing") != nil {
		t.Error("meminfo without MemTotal")
	}
	old := parseMeminfo("MemTotal: 100 kB\nMemFree: 10 kB\nBuffers: 5 kB\nCached: 15 kB\n")
	if old.AvailableBytes != 30<<10 || old.UsedBytes != 70<<10 {
		t.Errorf("meminfo before 3.14: %+v", old)
	}
}

func TestParseCgroupLimit(t *testing.T) {
	host := &SysMemory{TotalBytes: 8 << 30}
	for _, c := range []struct {
		in   string
		want int64
	}{
		{"max\n", 0},
		{"", 0},
		{"1073741824\n", 1 << 30},
		{"9223372036854771712\n", 0}, // cgroup v1 unlimited
		{"17179869184\n", 0},         // above the host memory: no restriction
		{"abc", 0},
	} {
		if got := parseCgroupLimit(c.in, host); got != c.want {
			t.Errorf("parseCgroupLimit(%q) = %d, want %d", c.in, got, c.want)
		}
	}
}

func TestCollectHostInfoLinux(t *testing.T) {
	var out SysGetInfoOutput
	collectHostInfo(&out)
	if out.Kernel == "" || out.UptimeSec <= 0 || len(out.LoadAvg) != 3 || out.Memory == nil || out.Memory.TotalBytes == 0 {
		t.Errorf("%+v", out)
	}
}
