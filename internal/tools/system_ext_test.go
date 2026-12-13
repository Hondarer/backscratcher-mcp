package tools

import (
	"slices"
	"testing"
)

func TestSortProcesses(t *testing.T) {
	mk := func() []Process {
		return []Process{
			{PID: 1, MemoryBytes: 10, CPUTimeMs: 5, StartTime: "2026-01-02T00:00:00Z"},
			{PID: 2, MemoryBytes: 30, CPUTimeMs: 5},
			{PID: 3, MemoryBytes: 20, CPUTimeMs: 50, StartTime: "2026-01-01T00:00:00Z"},
		}
	}
	pids := func(ps []Process) []int {
		var out []int
		for _, p := range ps {
			out = append(out, p.PID)
		}
		return out
	}
	for key, want := range map[string][]int{
		"":           {1, 2, 3},
		"pid":        {1, 2, 3},
		"memory":     {2, 3, 1},
		"cpu":        {3, 1, 2}, // ties stay by pid
		"start_time": {3, 1, 2}, // oldest first, unknown last
	} {
		ps := mk()
		if err := sortProcesses(ps, key); err != nil {
			t.Fatal(err)
		}
		if got := pids(ps); !slices.Equal(got, want) {
			t.Errorf("sort %q = %v, want %v", key, got, want)
		}
	}
	if err := sortProcesses(mk(), "bogus"); err == nil {
		t.Error("unknown sort accepted")
	}
}

func TestDiskUsedPercent(t *testing.T) {
	for _, c := range []struct {
		used, avail uint64
		want        float64
	}{
		{0, 0, 0},
		{50, 50, 50},
		{90, 10, 90},
		{1, 2, 33.3},
		{10, 0, 100},
		{0, 10, 0},
	} {
		if got := diskUsedPercent(c.used, c.avail); got != c.want {
			t.Errorf("diskUsedPercent(%d, %d) = %v, want %v", c.used, c.avail, got, c.want)
		}
	}
}
