package tools

import (
	"bufio"
	"context"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// tcpStates maps the hex state of /proc/net/tcp to its name (include/net/tcp_states.h).
var tcpStates = map[string]string{
	"01": "ESTABLISHED", "02": "SYN_SENT", "03": "SYN_RECV", "04": "FIN_WAIT1", "05": "FIN_WAIT2",
	"06": "TIME_WAIT", "07": "CLOSE", "08": "CLOSE_WAIT", "09": "LAST_ACK", "0A": "LISTEN", "0B": "CLOSING",
}

// connections reads /proc/net/{tcp,tcp6,udp,udp6} and resolves the owners via /proc/<pid>/fd.
func (d *Deps) connections(ctx context.Context) ([]Connection, string, error) {
	var out []Connection
	for _, proto := range []string{"tcp", "tcp6", "udp", "udp6"} {
		f, err := os.Open("/proc/net/" + proto)
		if err != nil {
			continue
		}
		out = append(out, parseProcNetConns(f, proto)...)
		f.Close()
	}
	if err := ctx.Err(); err != nil {
		return nil, "", err
	}
	owners := socketOwnersCtx(ctx)
	for i := range out {
		if o, ok := owners[out[i].inode]; ok {
			out[i].PID, out[i].Process = o.pid, o.name
		}
	}
	note := ""
	if os.Geteuid() != 0 {
		note = "processes of other users are not shown (pid empty) unless backscratcher runs as root"
	}
	return out, note, nil
}

// parseProcNetConns parses one /proc/net/{tcp,tcp6,udp,udp6} table. proto is the file name. Rows
// that do not parse are skipped.
func parseProcNetConns(r io.Reader, proto string) []Connection {
	var out []Connection
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64<<10), 1<<20)
	sc.Scan() // header
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 10 {
			continue
		}
		la, lp, ok1 := parseProcAddr(f[1])
		ra, rp, ok2 := parseProcAddr(f[2])
		if !ok1 || !ok2 {
			continue
		}
		out = append(out, Connection{Proto: proto, LocalAddr: la, LocalPort: lp, RemoteAddr: ra, RemotePort: rp,
			State: procNetState(proto, f[3]), inode: f[9]})
	}
	return out
}

// procNetState names the hex state st of a socket of table proto. A UDP socket is ESTABLISHED once
// connect(2) was called and UNCONN otherwise (07 in the kernel's numbering).
func procNetState(proto, st string) string {
	st = strings.ToUpper(st)
	if strings.HasPrefix(proto, "udp") && st == "07" {
		return "UNCONN"
	}
	if n, ok := tcpStates[st]; ok {
		return n
	}
	return "UNKNOWN(" + st + ")"
}

// socketOwnersCtx maps every socket inode to one process that holds it, and stops when ctx is
// cancelled. Unlike socketOwners it does not select inodes and keeps only the first process found.
// The /proc entries are read in the order of their names (10 before 9), so the process of a shared
// socket is not necessarily the one with the lowest pid. Unreadable /proc/<pid>/fd directories
// (other users' processes) are skipped.
func socketOwnersCtx(ctx context.Context) map[string]sockOwner {
	out := map[string]sockOwner{}
	pidDirs, _ := filepath.Glob("/proc/[0-9]*")
	for _, pidDir := range pidDirs {
		if ctx.Err() != nil {
			break
		}
		pid, err := strconv.Atoi(filepath.Base(pidDir))
		if err != nil {
			continue
		}
		ents, err := os.ReadDir(filepath.Join(pidDir, "fd"))
		if err != nil {
			continue
		}
		name, named := "", false
		for _, e := range ents {
			link, err := os.Readlink(filepath.Join(pidDir, "fd", e.Name()))
			if err != nil || !strings.HasPrefix(link, "socket:[") {
				continue
			}
			inode := strings.TrimSuffix(strings.TrimPrefix(link, "socket:["), "]")
			if _, exists := out[inode]; exists {
				continue
			}
			if !named {
				b, _ := os.ReadFile(filepath.Join(pidDir, "comm"))
				name, named = strings.TrimSpace(string(b)), true
			}
			out[inode] = sockOwner{pid: pid, name: name}
		}
	}
	return out
}
