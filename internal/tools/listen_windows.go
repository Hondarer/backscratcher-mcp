package tools

import (
	"context"
	"net"
	"os"
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// listeners parses listening sockets from netstat -ano and adds the names of their processes.
func (d *Deps) listeners(ctx context.Context) ([]Listener, string, error) {
	res, err := d.runTool(ctx, []string{"netstat", "-ano"}, false)
	if err != nil {
		return nil, "", err
	}
	names, note := socketProcessNames()
	var out []Listener
	for _, line := range strings.Split(res.Stdout, "\n") {
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}
		proto := strings.ToLower(f[0])
		var pidField string
		switch {
		case proto == "tcp" && len(f) >= 5 && f[3] == "LISTENING":
			pidField = f[4]
		case proto == "udp":
			pidField = f[len(f)-1]
		default:
			continue
		}
		host, ps, err := net.SplitHostPort(f[1])
		if err != nil {
			continue
		}
		port, _ := strconv.Atoi(ps)
		pid, _ := strconv.Atoi(pidField)
		host = strings.Trim(host, "[]")
		if i := strings.IndexByte(host, '%'); i >= 0 {
			host = host[:i]
		}
		if strings.Contains(host, ":") {
			proto += "6"
		}
		out = append(out, Listener{Protocol: proto, Address: host, Port: port, PID: pid, Process: names[pid]})
	}
	return out, note, nil
}

// socketProcessNames is processNames for a list of sockets; note says why the names are missing.
func socketProcessNames() (names map[int]string, note string) {
	names, err := processNames()
	if err != nil {
		note = "process is empty because the processes could not be listed: " + err.Error()
	}
	return names, note
}

// processNames maps process IDs to names from a Toolhelp snapshot, as proc_list does. It works in
// logons that tasklist refuses, such as SSH as a user who is not an administrator.
func processNames() (map[int]string, error) {
	snap, err := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if err != nil {
		return nil, os.NewSyscallError("CreateToolhelp32Snapshot", err)
	}
	defer windows.CloseHandle(snap)
	out := map[int]string{}
	e := windows.ProcessEntry32{Size: uint32(unsafe.Sizeof(windows.ProcessEntry32{}))}
	for err = windows.Process32First(snap, &e); err == nil; err = windows.Process32Next(snap, &e) {
		out[int(e.ProcessID)] = windows.UTF16ToString(e.ExeFile[:])
	}
	return out, nil
}
