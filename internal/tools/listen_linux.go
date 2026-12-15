package tools

import (
	"bufio"
	"context"
	"encoding/hex"
	"net"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// procRoot is the root of the proc file system; tests replace it with a prepared tree.
var procRoot = "/proc"

// listeners reads listening sockets from /proc/net/{tcp,tcp6,udp,udp6} and resolves owning processes via /proc/<pid>/fd.
func (d *Deps) listeners(context.Context) ([]Listener, string, error) {
	var out []Listener
	var inodes []string
	wanted := map[string]bool{}
	for _, proto := range []string{"tcp", "tcp6", "udp", "udp6"} {
		f, err := os.Open(filepath.Join(procRoot, "net", proto))
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(f)
		sc.Scan() // header
		for sc.Scan() {
			fields := strings.Fields(sc.Text())
			if len(fields) < 10 {
				continue
			}
			state := fields[3]
			// TCP sockets in LISTEN (0A) and unconnected UDP sockets (07) count as listening.
			if (strings.HasPrefix(proto, "tcp") && state != "0A") || (strings.HasPrefix(proto, "udp") && state != "07") {
				continue
			}
			ip, port, ok := parseProcAddr(fields[1])
			if !ok {
				continue
			}
			l := Listener{Protocol: proto, Address: ip, Port: port}
			out = append(out, l)
			inodes = append(inodes, fields[9])
			wanted[fields[9]] = true
		}
		f.Close()
	}
	owners := socketOwners(wanted)
	for i := range out {
		holders := owners[inodes[i]]
		if len(holders) == 0 {
			continue
		}
		out[i].PID, out[i].Process = holders[0].pid, holders[0].name
		if len(holders) > 1 {
			for _, o := range holders {
				out[i].Processes = append(out[i].Processes, ListenerProcess{PID: o.pid, Process: o.name})
			}
		}
	}
	note := ""
	if os.Geteuid() != 0 {
		note = "processes of other users are not shown (pid empty) unless backscratcher runs as root"
	}
	return out, note, nil
}

// parseProcAddr decodes a "/proc/net/tcp" hex address ("0100007F:1F90", with little-endian 32-bit IP words).
func parseProcAddr(s string) (string, int, bool) {
	h, p, ok := strings.Cut(s, ":")
	if !ok {
		return "", 0, false
	}
	b, err := hex.DecodeString(h)
	if err != nil || (len(b) != 4 && len(b) != 16) {
		return "", 0, false
	}
	for i := 0; i < len(b); i += 4 {
		b[i], b[i+1], b[i+2], b[i+3] = b[i+3], b[i+2], b[i+1], b[i]
	}
	port, err := strconv.ParseUint(p, 16, 16)
	if err != nil {
		return "", 0, false
	}
	return net.IP(b).String(), int(port), true
}

// sockOwner is a process that holds a socket.
type sockOwner struct {
	pid  int
	name string
}

// socketOwners maps the wanted socket inodes to the processes that hold them, by ascending pid.
// It reads /proc/<pid>/fd one process at a time and records only wanted inodes. It returns at once
// when nothing is wanted. It does not stop when every inode has been found once, because a later
// process may share a socket and processes lists all of them.
func socketOwners(wanted map[string]bool) map[string][]sockOwner {
	out := map[string][]sockOwner{}
	if len(wanted) == 0 {
		return out
	}
	entries, err := os.ReadDir(procRoot)
	if err != nil {
		return out
	}
	var pids []int
	for _, e := range entries {
		if pid, err := strconv.Atoi(e.Name()); err == nil && pid > 0 && e.IsDir() {
			pids = append(pids, pid)
		}
	}
	slices.Sort(pids)
	for _, pid := range pids {
		fdDir := filepath.Join(procRoot, strconv.Itoa(pid), "fd")
		fds, err := os.ReadDir(fdDir)
		if err != nil {
			continue
		}
		name, named := "", false
		seen := map[string]bool{}
		for _, fd := range fds {
			link, err := os.Readlink(filepath.Join(fdDir, fd.Name()))
			if err != nil || !strings.HasPrefix(link, "socket:[") {
				continue
			}
			inode := strings.TrimSuffix(strings.TrimPrefix(link, "socket:["), "]")
			if !wanted[inode] || seen[inode] {
				continue
			}
			seen[inode] = true
			if !named {
				b, _ := os.ReadFile(filepath.Join(procRoot, strconv.Itoa(pid), "comm"))
				name, named = strings.TrimSpace(string(b)), true
			}
			out[inode] = append(out[inode], sockOwner{pid: pid, name: name})
		}
	}
	return out
}
