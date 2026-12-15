package tools

import (
	"context"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"testing"
)

// fakeProc builds a /proc tree: tcp lists the net/tcp rows (port, inode), procs maps a pid to its
// command name and the socket inodes it holds.
func fakeProc(t *testing.T, tcp map[int]string, procs map[int]struct {
	comm   string
	inodes []string
}) {
	t.Helper()
	root := t.TempDir()
	old := procRoot
	procRoot = root
	t.Cleanup(func() { procRoot = old })
	rows := "  sl  local_address rem_address   st tx_queue rx_queue tr tm->when retrnsmt   uid  timeout inode\n"
	i := 0
	for port, inode := range tcp {
		rows += "   " + strconv.Itoa(i) + ": 0100007F:" + strconv.FormatUint(uint64(port), 16) + " 00000000:0000 0A 00000000:00000000 00:00000000 00000000  1000        0 " + inode + " 1 0000000000000000 100 0 0 10 0\n"
		i++
	}
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(os.MkdirAll(filepath.Join(root, "net"), 0o755))
	must(os.WriteFile(filepath.Join(root, "net", "tcp"), []byte(rows), 0o644))
	for pid, p := range procs {
		dir := filepath.Join(root, strconv.Itoa(pid))
		must(os.MkdirAll(filepath.Join(dir, "fd"), 0o755))
		must(os.WriteFile(filepath.Join(dir, "comm"), []byte(p.comm+"\n"), 0o644))
		must(os.Symlink("/dev/null", filepath.Join(dir, "fd", "0")))
		for n, inode := range p.inodes {
			must(os.Symlink("socket:["+inode+"]", filepath.Join(dir, "fd", strconv.Itoa(10+n))))
		}
	}
	// A non-process entry of /proc is ignored.
	must(os.MkdirAll(filepath.Join(root, "sys"), 0o755))
}

type fakeProcess = struct {
	comm   string
	inodes []string
}

func TestListenersSharedSocketProcesses(t *testing.T) {
	fakeProc(t, map[int]string{80: "5001", 8080: "5002", 9000: "5003"}, map[int]fakeProcess{
		300: {"worker", []string{"5001", "5001"}}, // the same socket on two fds counts once
		100: {"nginx", []string{"5001", "9999"}},
		200: {"worker", []string{"5001", "5002"}},
		400: {"other", []string{"7777"}},
	})
	d := &Deps{}
	ls, _, err := d.listeners(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	byPort := map[int]Listener{}
	for _, l := range ls {
		byPort[l.Port] = l
	}
	shared := byPort[80]
	if shared.PID != 100 || shared.Process != "nginx" || len(shared.Processes) != 3 ||
		shared.Processes[0] != (ListenerProcess{100, "nginx"}) || shared.Processes[1].PID != 200 || shared.Processes[2].PID != 300 {
		t.Errorf("shared = %+v", shared)
	}
	if one := byPort[8080]; one.PID != 200 || one.Process != "worker" || one.Processes != nil {
		t.Errorf("single owner = %+v", one)
	}
	if none := byPort[9000]; none.PID != 0 || none.Process != "" || none.Processes != nil {
		t.Errorf("no owner = %+v", none)
	}
}

func TestSocketOwnersReadsOnlyWanted(t *testing.T) {
	fakeProc(t, map[int]string{}, map[int]fakeProcess{10: {"a", []string{"1", "2"}}})
	// Nothing wanted: nothing is read, and an unreadable process table is not an error.
	if got := socketOwners(nil); len(got) != 0 {
		t.Errorf("owners = %v", got)
	}
	got := socketOwners(map[string]bool{"2": true})
	if len(got) != 1 || len(got["2"]) != 1 || got["2"][0].pid != 10 || got["2"][0].name != "a" {
		t.Errorf("owners = %v", got)
	}
	procRoot = filepath.Join(t.TempDir(), "missing")
	if got := socketOwners(map[string]bool{"2": true}); len(got) != 0 {
		t.Errorf("owners of a missing /proc = %v", got)
	}
}

func TestListenersLive(t *testing.T) {
	ln, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Skip(err)
	}
	defer ln.Close()
	d := &Deps{}
	ls, _, err := d.listeners(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	want := ln.Addr().String()
	for _, l := range ls {
		if l.Protocol == "tcp" && l.Address+":"+strconv.Itoa(l.Port) == want {
			if l.PID != os.Getpid() {
				t.Errorf("pid = %d, want %d", l.PID, os.Getpid())
			}
			return
		}
	}
	t.Errorf("listener %s not found", want)
}
