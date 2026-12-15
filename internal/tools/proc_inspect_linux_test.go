package tools

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

const statFixture = "4242 (my (odd) app) S 1 4242 4242 0 -1 4194560 1000 0 0 0 150 50 0 0 20 0 7 0 123456 104857600 2560 18446744073709551615 1 1 0 0 0 0 0 0 0 0 0 0 17 0 0 0 0 0 0\n"

const statusFixture = `Name:	my (odd) app
Umask:	0022
State:	S (sleeping)
Tgid:	4242
Pid:	4242
PPid:	1
Uid:	0	0	0	0
Gid:	0	0	0	0
VmPeak:	  110000 kB
VmSize:	  102400 kB
VmRSS:	   10240 kB
VmSwap:	     512 kB
Threads:	7
`

// writeProcFixture builds a /proc-like tree for pid 4242 under a temporary directory.
func writeProcFixture(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	dir := filepath.Join(root, "4242")
	if err := os.MkdirAll(filepath.Join(dir, "fd"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"stat":    statFixture,
		"status":  statusFixture,
		"cmdline": "/usr/bin/app\x00--flag\x00a value\x00",
		"cgroup":  "0::/system.slice/app.service\n",
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	for name, target := range map[string]string{
		"exe": "/usr/bin/app", "cwd": "/srv/app",
		"fd/0": "/dev/null", "fd/1": "pipe:[900]", "fd/2": "pipe:[901]", "fd/10": "socket:[12345]", "fd/11": "anon_inode:[eventpoll]", "fd/12": "/var/log/app.log",
	} {
		if err := os.Symlink(target, filepath.Join(dir, name)); err != nil {
			t.Skipf("symlinks unavailable: %v", err)
		}
	}
	return root
}

func TestInspectProcessFixture(t *testing.T) {
	root := writeProcFixture(t)
	out, fds, err := inspectProcessAt(context.Background(), root, 4242, true)
	if err != nil {
		t.Fatal(err)
	}
	want := ProcInspectOutput{
		PID: 4242, PPID: 1, Name: "my (odd) app", State: "S", Exe: "/usr/bin/app", Cwd: "/srv/app",
		CommandLine: "/usr/bin/app --flag a value", Threads: 7, CPUTimeMS: 2000,
		RSSBytes: 10240 << 10, VSZBytes: 102400 << 10, SwapBytes: 512 << 10, Cgroup: "/system.slice/app.service",
		User: out.User, // resolved through the host's user database
		// The counters for cpu_percent: utime + stime = 200 ticks, and the start time + 1.
		cpuNs: 2000000000, startKey: out.startKey, cpuOK: true,
	}
	if !reflect.DeepEqual(out, want) {
		t.Errorf("got  %+v\nwant %+v", out, want)
	}
	if out.User == "" {
		t.Error("user is empty")
	}
	if fds.total != 6 {
		t.Fatalf("total fds %d", fds.total)
	}
	// Descriptors are in numeric order (10 after 2, not after 1) and classified.
	var order []int
	types := map[int]string{}
	for i := range fds.total {
		fd := fds.at(i)
		order = append(order, fd.FD)
		types[fd.FD] = fd.Type
	}
	if !reflect.DeepEqual(order, []int{0, 1, 2, 10, 11, 12}) {
		t.Errorf("order %v", order)
	}
	if types[0] != "file" || types[1] != "pipe" || types[10] != "socket" || types[11] != "anon_inode" || types[12] != "file" {
		t.Errorf("types %v", types)
	}
	if got := fds.at(3); got.Target != "socket:[12345]" {
		t.Errorf("fd 10: %+v", got)
	}

	out, fds, err = inspectProcessAt(context.Background(), root, 4242, false)
	if err != nil || fds.total != 0 || len(out.UnsupportedFields) != 0 {
		t.Errorf("no fds: %+v %+v %v", out.UnsupportedFields, fds, err)
	}
}

func TestInspectProcessUnreadableFields(t *testing.T) {
	root := writeProcFixture(t)
	dir := filepath.Join(root, "4242")
	// Only stat is readable, as for another user's process: the call still succeeds.
	for _, name := range []string{"status", "cmdline", "cgroup", "exe", "cwd"} {
		os.Remove(filepath.Join(dir, name))
	}
	os.RemoveAll(filepath.Join(dir, "fd"))
	out, fds, err := inspectProcessAt(context.Background(), root, 4242, true)
	if err != nil {
		t.Fatal(err)
	}
	if out.PID != 4242 || out.PPID != 1 || out.Threads != 7 || fds.at != nil {
		t.Errorf("%+v", out)
	}
	want := []string{"user", "command_line", "exe", "cwd", "cgroup", "open_fds"}
	if !reflect.DeepEqual(out.UnsupportedFields, want) || out.Note == "" {
		t.Errorf("unsupported %v note %q", out.UnsupportedFields, out.Note)
	}
}

func TestInspectProcessMissing(t *testing.T) {
	if _, _, err := inspectProcessAt(context.Background(), t.TempDir(), 999999, true); err == nil {
		t.Error("expected an error for a missing process")
	}
}

func TestInspectProcessSelf(t *testing.T) {
	out, fds, err := inspectProcess(context.Background(), os.Getpid(), true)
	if err != nil {
		t.Fatal(err)
	}
	if out.PID != os.Getpid() || out.PPID != os.Getppid() || out.Exe == "" || out.Cwd == "" || out.CommandLine == "" ||
		out.Threads < 1 || out.RSSBytes == 0 || out.VSZBytes == 0 || out.User == "" || fds.total < 3 {
		t.Errorf("%+v fds %d", out, fds.total)
	}
}

func TestParseCgroup(t *testing.T) {
	if got := parseCgroup("0::/user.slice/session-1.scope\n"); got != "/user.slice/session-1.scope" {
		t.Errorf("v2: %q", got)
	}
	if got := parseCgroup("12:cpu,cpuacct:/docker/abc\n1:name=systemd:/docker/abc\n"); got != "cpu,cpuacct:/docker/abc; name=systemd:/docker/abc" {
		t.Errorf("v1: %q", got)
	}
	if got := parseCgroup("12:memory:/a\n0::/b\n"); got != "/b" {
		t.Errorf("hybrid: %q", got)
	}
}
