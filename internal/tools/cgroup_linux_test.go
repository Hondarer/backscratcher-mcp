package tools

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTree(t *testing.T, root string, files map[string]string) {
	t.Helper()
	for name, body := range files {
		p := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

func u(p *uint64) any {
	if p == nil {
		return nil
	}
	return *p
}

func wantU(t *testing.T, name string, got *uint64, want any) {
	t.Helper()
	if u(got) != want {
		t.Errorf("%s = %v, want %v", name, u(got), want)
	}
}

const mi2 = "30 25 0:26 / /sys/fs/cgroup rw,nosuid - cgroup2 cgroup2 rw\n"

func TestCgroupV2Container(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"proc/self/mountinfo":          "1 0 0:1 / / rw - overlay overlay rw\n" + mi2,
		"proc/self/cgroup":             "0::/\n",
		"sys/fs/cgroup/memory.current": "1000\n",
		"sys/fs/cgroup/memory.max":     "2048\n",
		"sys/fs/cgroup/memory.events":  "low 0\nhigh 0\nmax 5\noom 2\noom_kill 0\n",
		"sys/fs/cgroup/cpu.max":        "150000 100000\n",
		"sys/fs/cgroup/cpu.stat":       "usage_usec 1\nnr_throttled 7\nthrottled_usec 2500000\n",
		"sys/fs/cgroup/pids.current":   "4\n",
		"sys/fs/cgroup/pids.max":       "max\n",
	})
	c := readCgroupInfo(root)
	if c == nil {
		t.Fatal("nil")
	}
	if c.Version != "v2" || c.Path != "/" {
		t.Errorf("version/path = %s %s", c.Version, c.Path)
	}
	wantU(t, "mem cur", c.MemoryCurrentBytes, uint64(1000))
	wantU(t, "mem max", c.MemoryMaxBytes, uint64(2048))
	wantU(t, "oom", c.OOMEvents, uint64(2))
	wantU(t, "oom_kill", c.OOMKillEvents, uint64(0))
	wantU(t, "thr", c.CPUThrottledCount, uint64(7))
	wantU(t, "thr ms", c.CPUThrottledMs, uint64(2500))
	wantU(t, "pids", c.PidsCurrent, uint64(4))
	wantU(t, "pids max", c.PidsMax, nil)
	if c.CPULimit == nil || *c.CPULimit != 1.5 {
		t.Errorf("cpu limit = %v", c.CPULimit)
	}
}

func TestCgroupV2HostParentLimit(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"proc/self/mountinfo":                                     mi2,
		"proc/self/cgroup":                                        "0::/user.slice/user-1000.slice\n",
		"sys/fs/cgroup/user.slice/memory.max":                     "1000\n",
		"sys/fs/cgroup/user.slice/cpu.max":                        "50000 100000\n",
		"sys/fs/cgroup/user.slice/pids.max":                       "50\n",
		"sys/fs/cgroup/memory.max":                                "max\n",
		"sys/fs/cgroup/user.slice/user-1000.slice/memory.current": "10\n",
		"sys/fs/cgroup/user.slice/user-1000.slice/memory.max":     "5000\n",
		"sys/fs/cgroup/user.slice/user-1000.slice/cpu.max":        "max 100000\n",
		"sys/fs/cgroup/user.slice/user-1000.slice/pids.max":       "100\n",
	})
	c := readCgroupInfo(root)
	if c == nil || c.Path != "/user.slice/user-1000.slice" {
		t.Fatalf("%+v", c)
	}
	wantU(t, "mem cur", c.MemoryCurrentBytes, uint64(10))
	wantU(t, "mem max", c.MemoryMaxBytes, uint64(1000))
	wantU(t, "pids max", c.PidsMax, uint64(50))
	if c.CPULimit == nil || *c.CPULimit != 0.5 {
		t.Errorf("cpu limit = %v", c.CPULimit)
	}
	wantU(t, "oom", c.OOMEvents, nil)
}

const miV1 = `20 19 0:18 / /sys/fs/cgroup/memory rw,nosuid - cgroup cgroup rw,memory
21 19 0:19 / /sys/fs/cgroup/cpu,cpuacct rw,nosuid - cgroup cgroup rw,cpu,cpuacct
22 19 0:20 / /sys/fs/cgroup/pids rw,nosuid - cgroup cgroup rw,pids
`

func v1Files() map[string]string {
	return map[string]string{
		"proc/self/mountinfo":                           miV1,
		"proc/self/cgroup":                              "5:memory:/a\n4:cpu,cpuacct:/a\n3:pids:/a\n1:name=systemd:/a\n",
		"sys/fs/cgroup/memory/a/memory.usage_in_bytes":  "300\n",
		"sys/fs/cgroup/memory/a/memory.limit_in_bytes":  "9223372036854771712\n",
		"sys/fs/cgroup/memory/memory.limit_in_bytes":    "4096\n",
		"sys/fs/cgroup/memory/a/memory.oom_control":     "oom_kill_disable 0\nunder_oom 0\noom_kill 3\n",
		"sys/fs/cgroup/cpu,cpuacct/a/cpu.cfs_quota_us":  "-1\n",
		"sys/fs/cgroup/cpu,cpuacct/a/cpu.cfs_period_us": "100000\n",
		"sys/fs/cgroup/cpu,cpuacct/a/cpu.stat":          "nr_periods 9\nnr_throttled 2\nthrottled_time 3000000\n",
		"sys/fs/cgroup/pids/a/pids.current":             "7\n",
		"sys/fs/cgroup/pids/a/pids.max":                 "max\n",
	}
}

func TestCgroupV1(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, v1Files())
	c := readCgroupInfo(root)
	if c == nil || c.Version != "v1" || c.Path != "/a" {
		t.Fatalf("%+v", c)
	}
	wantU(t, "mem cur", c.MemoryCurrentBytes, uint64(300))
	wantU(t, "mem max", c.MemoryMaxBytes, uint64(4096))
	wantU(t, "oom_kill", c.OOMKillEvents, uint64(3))
	wantU(t, "oom", c.OOMEvents, nil)
	wantU(t, "thr", c.CPUThrottledCount, uint64(2))
	wantU(t, "thr ms", c.CPUThrottledMs, uint64(3))
	wantU(t, "pids", c.PidsCurrent, uint64(7))
	wantU(t, "pids max", c.PidsMax, nil)
	if c.CPULimit != nil {
		t.Errorf("cpu limit = %v", *c.CPULimit)
	}
}

func TestCgroupHybrid(t *testing.T) {
	root := t.TempDir()
	f := v1Files()
	f["proc/self/mountinfo"] = miV1 + "23 19 0:21 / /sys/fs/cgroup/unified rw - cgroup2 cgroup2 rw\n"
	f["proc/self/cgroup"] += "0::/a\n"
	// pids is not mounted as v1 here: it must come from v2.
	f["proc/self/mountinfo"] = "20 19 0:18 / /sys/fs/cgroup/memory rw - cgroup cgroup rw,memory\n" +
		"21 19 0:19 / /sys/fs/cgroup/cpu,cpuacct rw - cgroup cgroup rw,cpu,cpuacct\n" +
		"23 19 0:21 / /sys/fs/cgroup/unified rw - cgroup2 cgroup2 rw\n"
	f["sys/fs/cgroup/unified/a/pids.current"] = "9\n"
	f["sys/fs/cgroup/unified/a/pids.max"] = "20\n"
	writeTree(t, root, f)
	c := readCgroupInfo(root)
	if c == nil || c.Version != "hybrid" || c.Path != "/a" {
		t.Fatalf("%+v", c)
	}
	wantU(t, "mem cur", c.MemoryCurrentBytes, uint64(300))
	wantU(t, "pids", c.PidsCurrent, uint64(9))
	wantU(t, "pids max", c.PidsMax, uint64(20))
}

func TestCgroupNoNamespaceFallsBackToMountRoot(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"proc/self/mountinfo":          "30 25 0:26 /../.. /sys/fs/cgroup rw - cgroup2 cgroup2 rw\n",
		"proc/self/cgroup":             "0::/docker/abc\n",
		"sys/fs/cgroup/memory.current": "42\n",
		"sys/fs/cgroup/memory.max":     "100\n",
	})
	c := readCgroupInfo(root)
	if c == nil {
		t.Fatal("nil")
	}
	wantU(t, "mem cur", c.MemoryCurrentBytes, uint64(42))
	wantU(t, "mem max", c.MemoryMaxBytes, uint64(100))
}

func TestCgroupGarbageAndEmpty(t *testing.T) {
	root := t.TempDir()
	writeTree(t, root, map[string]string{
		"proc/self/mountinfo":          mi2,
		"proc/self/cgroup":             "0::/\n",
		"sys/fs/cgroup/memory.current": "abc\n",
		"sys/fs/cgroup/memory.max":     "7\n",
		"sys/fs/cgroup/cpu.max":        "x y z\n",
		"sys/fs/cgroup/pids.current":   "",
	})
	c := readCgroupInfo(root)
	if c == nil {
		t.Fatal("nil")
	}
	wantU(t, "mem cur", c.MemoryCurrentBytes, nil)
	wantU(t, "mem max", c.MemoryMaxBytes, uint64(7))
	wantU(t, "pids", c.PidsCurrent, nil)
	if c.CPULimit != nil {
		t.Error("cpu limit set")
	}

	empty := t.TempDir()
	writeTree(t, empty, map[string]string{"proc/self/mountinfo": mi2, "proc/self/cgroup": "0::/\n"})
	if readCgroupInfo(empty) != nil {
		t.Error("want nil when nothing is readable")
	}
	if readCgroupInfo(t.TempDir()) != nil {
		t.Error("want nil without mountinfo")
	}
}

func TestSysInfoLiveCgroup(t *testing.T) {
	if _, err := os.Stat("/sys/fs/cgroup"); err != nil {
		t.Skip("/sys/fs/cgroup does not exist")
	}
	var out SysGetInfoOutput
	collectHostInfo(&out)
	if out.Cgroup == nil {
		t.Skip("no cgroup value is readable here")
	}
	if out.Cgroup.Version == "" {
		t.Error("version is empty")
	}
}
