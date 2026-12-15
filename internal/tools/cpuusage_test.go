package tools

import (
	"context"
	"math"
	"testing"
)

func TestParseProcStatCPU(t *testing.T) {
	full := "cpu  100 20 50 800 10 5 5 10 7 3\ncpu0 1 2 3 4 5 6 7 8 9 10\n"
	c, ok := parseProcStatCPU(full)
	if !ok || c.user != 120 || c.system != 60 || c.idle != 800 || c.iowait != 10 || c.steal != 10 || !c.hasIOWait || !c.hasSteal {
		t.Errorf("full: %+v ok=%v", c, ok)
	}
	// 2.6.0 to 2.6.10: no steal column.
	c, ok = parseProcStatCPU("cpu 100 0 50 800 10 5 5\n")
	if !ok || c.system != 60 || !c.hasIOWait || c.hasSteal {
		t.Errorf("no steal: %+v", c)
	}
	// Old format: user nice system idle only.
	c, ok = parseProcStatCPU("cpu 100 0 50 800\nintr 1\n")
	if !ok || c.user != 100 || c.system != 50 || c.idle != 800 || c.hasIOWait || c.hasSteal {
		t.Errorf("old: %+v", c)
	}
	for _, bad := range []string{"", "intr 1\n", "cpu 1 2 3\n", "cpu a b c d e\n"} {
		if _, ok := parseProcStatCPU(bad); ok {
			t.Errorf("%q accepted", bad)
		}
	}
}

func TestCPUUsageBetweenLinux(t *testing.T) {
	a, _ := parseProcStatCPU("cpu 100 0 50 800 10 0 0 0 0 0\n")
	// +40 user, +10 nice (user), +20 system, +5 irq, +5 softirq (system), +100 idle, +15 iowait, +5 steal,
	// guest 30 and guest_nice 0 (already in user, ignored). Total 200.
	b, _ := parseProcStatCPU("cpu 140 10 70 900 25 5 5 5 30 0\n")
	u, ok := cpuUsageBetween(a, b)
	if !ok {
		t.Fatal("not ok")
	}
	if u.UserPercent != 25 || u.SystemPercent != 15 || u.IdlePercent != 50 || *u.IOWaitPercent != 7.5 || *u.StealPercent != 2.5 {
		t.Errorf("%+v", u)
	}
	if u.BusyPercent != 42.5 { // 100 - 50 - 7.5
		t.Errorf("busy %v", u.BusyPercent)
	}
}

func TestCPUUsageBetweenOldFormat(t *testing.T) {
	a, _ := parseProcStatCPU("cpu 0 0 0 0\n")
	b, _ := parseProcStatCPU("cpu 30 0 10 60\n")
	u, ok := cpuUsageBetween(a, b)
	if !ok || u.UserPercent != 30 || u.SystemPercent != 10 || u.IdlePercent != 60 || u.BusyPercent != 40 || u.IOWaitPercent != nil || u.StealPercent != nil {
		t.Errorf("%+v ok=%v", u, ok)
	}
}

func TestCPUUsageBetweenWindows(t *testing.T) {
	a := windowsCPUTimes(1000, 1500, 400)
	if a.system != 500 {
		t.Fatalf("system %d", a.system)
	}
	// kernel +700 of which idle +600, user +300: total (user 300 + system 100 + idle 600) = 1000.
	b := windowsCPUTimes(1600, 2200, 700)
	u, ok := cpuUsageBetween(a, b)
	if !ok || u.UserPercent != 30 || u.SystemPercent != 10 || u.IdlePercent != 60 || u.BusyPercent != 40 || u.IOWaitPercent != nil || u.StealPercent != nil {
		t.Errorf("%+v ok=%v", u, ok)
	}
	if windowsCPUTimes(10, 5, 0).system != 0 { // idle above kernel must not wrap
		t.Error("system wrapped")
	}
}

func TestCPUUsageBetweenInvalid(t *testing.T) {
	a := cpuTimes{user: 10, idle: 10}
	if _, ok := cpuUsageBetween(a, a); ok {
		t.Error("zero delta accepted")
	}
	if _, ok := cpuUsageBetween(a, cpuTimes{user: 5, idle: 20}); ok {
		t.Error("backwards counter accepted")
	}
}

func TestSysGetInfoCPUUsageLive(t *testing.T) {
	d := logDeps()
	_, out, err := d.sysGetInfo(context.Background(), nil, SysGetInfoInput{SampleMS: 200})
	if err != nil {
		t.Fatal(err)
	}
	if out.CPUUsage == nil {
		t.Skip("no CPU usage on this OS or no CPU time passed")
	}
	u := out.CPUUsage
	sum := u.UserPercent + u.SystemPercent + u.IdlePercent
	if u.IOWaitPercent != nil {
		sum += *u.IOWaitPercent
	}
	if u.StealPercent != nil {
		sum += *u.StealPercent
	}
	if math.Abs(sum-100) > 1.5 {
		t.Errorf("sum %v: %+v", sum, u)
	}
	if u.BusyPercent < 0 || u.BusyPercent > 100 || out.SampledMS < 200 {
		t.Errorf("busy %v sampled_ms %d", u.BusyPercent, out.SampledMS)
	}
	_, none, _ := d.sysGetInfo(context.Background(), nil, SysGetInfoInput{})
	if none.CPUUsage != nil || none.SampledMS != 0 {
		t.Error("cpu_usage without sample_ms")
	}
}
