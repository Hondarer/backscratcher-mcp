package tools

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// cpuBurnEnv makes the test binary spin on one CPU (see TestMain), as the child of the live tests.
const cpuBurnEnv = "BACKSCRATCHER_TEST_CPU_BURN"

// burnCPU spins on one thread for at most a minute, so that a leaked child ends by itself.
func burnCPU() {
	runtime.GOMAXPROCS(1)
	end := time.Now().Add(time.Minute)
	n := 0
	for time.Now().Before(end) {
		for i := 0; i < 1_000_000; i++ {
			n += i
		}
	}
	os.Exit(n & 0)
}

func startBurner(t *testing.T) *exec.Cmd {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^$")
	cmd.Env = append(os.Environ(), cpuBurnEnv+"=1")
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { stopBurner(cmd) })
	return cmd
}

// burnerWaits makes stopBurner wait for each child once, so a test may stop it early (reaping it, so
// that no zombie stays in /proc) and the cleanup does not call Wait again.
var burnerWaits sync.Map

// stopBurner kills and reaps a child of startBurner; later calls do nothing.
func stopBurner(cmd *exec.Cmd) {
	once, _ := burnerWaits.LoadOrStore(cmd, new(sync.Once))
	once.(*sync.Once).Do(func() { cmd.Process.Kill(); cmd.Wait() })
}

func fp(v float64) *float64 { return &v }

func TestCPUPercent(t *testing.T) {
	for _, c := range []struct {
		before, after uint64
		elapsed       time.Duration
		want          float64
		ok            bool
	}{
		{0, 500e6, time.Second, 50, true},
		{1e9, 3e9, time.Second, 200, true}, // two CPUs
		{5, 5, time.Second, 0, true},       // measured zero
		{0, 33e6, time.Second, 3.3, true},
		{10, 5, time.Second, 0, false},
		{0, 1, 0, 0, false},
	} {
		got, ok := cpuPercent(c.before, c.after, c.elapsed)
		if ok != c.ok || got != c.want {
			t.Errorf("cpuPercent(%d, %d, %v) = %v, %v; want %v, %v", c.before, c.after, c.elapsed, got, ok, c.want, c.ok)
		}
	}
}

func TestApplyCPUPercent(t *testing.T) {
	before := []Process{
		{PID: 1, startKey: 10, cpuNs: 0, cpuOK: true},
		{PID: 2, startKey: 20, cpuNs: 100e6, cpuOK: true},
		{PID: 3, startKey: 30, cpuNs: 0, cpuOK: true}, // ends during the sampling
		{PID: 4, startKey: 40, cpuNs: 0},              // CPU time unreadable
		{PID: 5, startKey: 50, cpuNs: 0, cpuOK: true},
	}
	after := []Process{
		{PID: 1, startKey: 10, cpuNs: 250e6, cpuOK: true},
		{PID: 2, startKey: 99, cpuNs: 900e6, cpuOK: true}, // pid reused
		{PID: 4, startKey: 40, cpuNs: 10, cpuOK: true},
		{PID: 5, startKey: 50, cpuNs: 0, cpuOK: true},    // idle: 0.0 is reported
		{PID: 6, startKey: 60, cpuNs: 10e6, cpuOK: true}, // started during the sampling
		{PID: 7, cpuOK: false},
	}
	applyCPUPercent(before, after, time.Second)
	want := map[int]*float64{1: fp(25), 2: nil, 4: nil, 5: fp(0), 6: nil, 7: nil}
	for _, p := range after {
		w := want[p.PID]
		switch {
		case w == nil && p.CPUPercent != nil:
			t.Errorf("pid %d: cpu_percent %v, want none", p.PID, *p.CPUPercent)
		case w != nil && (p.CPUPercent == nil || *p.CPUPercent != *w):
			t.Errorf("pid %d: cpu_percent %v, want %v", p.PID, p.CPUPercent, *w)
		}
	}
}

func TestSortProcessesCPUPercent(t *testing.T) {
	ps := []Process{{PID: 1}, {PID: 2, CPUPercent: fp(10)}, {PID: 3, CPUPercent: fp(50.5)}, {PID: 4, CPUPercent: fp(10)}, {PID: 5, CPUPercent: fp(0)}}
	if err := sortProcesses(ps, "cpu_percent"); err != nil {
		t.Fatal(err)
	}
	var got []int
	for _, p := range ps {
		got = append(got, p.PID)
	}
	if want := []int{3, 2, 4, 5, 1}; !slices.Equal(got, want) {
		t.Errorf("order %v, want %v", got, want)
	}
	err := sortProcesses(ps, "bogus")
	if err == nil || !strings.Contains(err.Error(), "cpu_percent") {
		t.Errorf("unknown sort error %v", err)
	}
}

func TestProcListSampleArgs(t *testing.T) {
	d := logDeps()
	_, _, err := d.procList(context.Background(), nil, ProcListInput{Sort: "cpu_percent"})
	if err == nil || err.Error() != "sort cpu_percent requires sample_ms" {
		t.Errorf("err = %v", err)
	}
	for _, ms := range []int{99, 5001} {
		if _, _, err := d.procList(context.Background(), nil, ProcListInput{SampleMS: ms}); err == nil {
			t.Errorf("sample_ms %d accepted", ms)
		}
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := d.procList(ctx, nil, ProcListInput{SampleMS: 100}); !errors.Is(err, context.Canceled) {
		t.Errorf("cancelled err = %v", err)
	}
}

func TestProcListCPUPercentLive(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("no process CPU time on this OS")
	}
	child := startBurner(t)
	time.Sleep(200 * time.Millisecond)
	d := logDeps()
	_, out, err := d.procList(context.Background(), nil, ProcListInput{Sort: "cpu_percent", SampleMS: 500})
	if err != nil {
		t.Fatal(err)
	}
	if out.SampledMS < 500 {
		t.Errorf("sampled_ms %d", out.SampledMS)
	}
	var found bool
	for _, p := range out.Processes {
		if p.PID == child.Process.Pid {
			found = true
			if p.CPUPercent == nil || *p.CPUPercent < 30 || *p.CPUPercent > 400 {
				t.Errorf("burner cpu_percent = %v", p.CPUPercent)
			}
		}
	}
	if !found {
		t.Fatal("burner not listed")
	}
	if first := out.Processes[0]; first.CPUPercent == nil {
		t.Error("sorted list does not start with a measured process")
	}
}

func TestProcInspectCPUPercentLive(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("no process CPU time on this OS")
	}
	child := startBurner(t)
	time.Sleep(200 * time.Millisecond)
	d := logDeps()
	_, out, err := d.procInspect(context.Background(), nil, ProcInspectInput{PID: child.Process.Pid, SampleMS: 500})
	if err != nil {
		t.Fatal(err)
	}
	if out.CPUPercent == nil || *out.CPUPercent < 30 || out.SampledMS < 500 {
		t.Errorf("cpu_percent %v sampled_ms %d", out.CPUPercent, out.SampledMS)
	}
	_, plain, err := d.procInspect(context.Background(), nil, ProcInspectInput{PID: child.Process.Pid})
	if err != nil || plain.CPUPercent != nil || plain.SampledMS != 0 {
		t.Errorf("without sample_ms: %v %+v", err, plain)
	}
}

func TestProcInspectExitsDuringSampling(t *testing.T) {
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("proc_inspect needs Linux or Windows")
	}
	child := startBurner(t)
	time.AfterFunc(150*time.Millisecond, func() { stopBurner(child) })
	d := logDeps()
	_, _, err := d.procInspect(context.Background(), nil, ProcInspectInput{PID: child.Process.Pid, SampleMS: 800})
	if err == nil || !strings.Contains(err.Error(), "exited") {
		t.Errorf("err = %v", err)
	}
	if _, _, err := d.procInspect(context.Background(), nil, ProcInspectInput{PID: 1, SampleMS: 50}); err == nil {
		t.Error("sample_ms 50 accepted")
	}
}
