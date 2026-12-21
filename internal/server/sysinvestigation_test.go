package server

import (
	"encoding/json"
	"io"
	"net"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// pageItems calls tool with offset until the result is complete. Like the other list tools, the output
// limit bounds the JSON of the items of one page; it returns the number of pages and items.
func pageItems(t *testing.T, cs *mcp.ClientSession, tool string, args map[string]any, items, truncField string) (pages, total int) {
	t.Helper()
	offset := 0
	for range 200 {
		args["offset"] = offset
		out := testutil.Call[map[string]json.RawMessage](t, cs, tool, args)
		var list []json.RawMessage
		json.Unmarshal(out[items], &list)
		size := 0
		for _, it := range list {
			size += len(it) + 1
		}
		if size > smallOutput {
			t.Fatalf("%s offset %d: %d bytes of items over the %d-byte limit", tool, offset, size, smallOutput)
		}
		pages++
		total += len(list)
		var truncated bool
		var next int
		json.Unmarshal(out[truncField], &truncated)
		json.Unmarshal(out["next_offset"], &next)
		if !truncated {
			return pages, total
		}
		if next != offset+len(list) {
			t.Fatalf("%s: next_offset %d after %d items from %d", tool, next, len(list), offset)
		}
		offset = next
	}
	t.Fatalf("%s did not complete", tool)
	return
}

// skipUnsupportedOS skips tests of tools that exist only on Linux and Windows.
func skipUnsupportedOS(t *testing.T) {
	t.Helper()
	if runtime.GOOS != "linux" && runtime.GOOS != "windows" {
		t.Skip("supported on Linux and Windows only")
	}
}

type connOut struct {
	Connections []struct {
		Proto      string `json:"proto"`
		LocalAddr  string `json:"local_addr"`
		LocalPort  int    `json:"local_port"`
		RemoteAddr string `json:"remote_addr"`
		RemotePort int    `json:"remote_port"`
		State      string `json:"state"`
		PID        int    `json:"pid"`
		Process    string `json:"process"`
	} `json:"connections"`
	Summary    map[string]int `json:"summary"`
	Total      int            `json:"total"`
	Truncated  bool           `json:"truncated"`
	NextOffset int            `json:"next_offset"`
}

// loopbackPair opens a TCP connection to a listener of this process and returns the listener port and the client port.
func loopbackPair(t *testing.T) (serverPort, clientPort int) {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			t.Cleanup(func() { c.Close() })
		}
	}()
	c, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Close() })
	return ln.Addr().(*net.TCPAddr).Port, c.LocalAddr().(*net.TCPAddr).Port
}

func TestNetListConnections(t *testing.T) {
	skipUnsupportedOS(t)
	cs := connect(t)
	srvPort, cliPort := loopbackPair(t)

	out := testutil.Call[connOut](t, cs, "net_list_connections", map[string]any{"proto": "tcp", "port": srvPort})
	var listen, client, accepted bool
	for _, c := range out.Connections {
		switch {
		case c.State == "LISTEN" && c.LocalPort == srvPort:
			listen = c.PID == os.Getpid()
		case c.State == "ESTABLISHED" && c.LocalPort == cliPort && c.RemotePort == srvPort:
			client = c.PID == os.Getpid() && c.LocalAddr == "127.0.0.1" && c.RemoteAddr == "127.0.0.1" && c.Proto == "tcp" && c.Process != ""
		case c.State == "ESTABLISHED" && c.LocalPort == srvPort && c.RemotePort == cliPort:
			accepted = true
		}
	}
	if !listen || !client || !accepted {
		t.Errorf("listen %v, client %v, accepted %v: %+v", listen, client, accepted, out.Connections)
	}
	if out.Total != len(out.Connections) || out.Truncated || out.Summary["ESTABLISHED"] < 2 || out.Summary["LISTEN"] < 1 {
		t.Errorf("total %d summary %v truncated %v", out.Total, out.Summary, out.Truncated)
	}

	// State filter (any case) narrows the list, not the summary; the pid filter keeps this process.
	est := testutil.Call[connOut](t, cs, "net_list_connections", map[string]any{"port": srvPort, "state": "established", "pid": os.Getpid()})
	if est.Total != 2 || est.Summary["LISTEN"] != 1 {
		t.Errorf("established: %+v", est)
	}
	for _, c := range est.Connections {
		if c.State != "ESTABLISHED" || c.PID != os.Getpid() {
			t.Errorf("unexpected %+v", c)
		}
	}

	// max_entries pages the list.
	p1 := testutil.Call[connOut](t, cs, "net_list_connections", map[string]any{"port": srvPort, "max_entries": 1})
	if len(p1.Connections) != 1 || !p1.Truncated || p1.NextOffset != 1 || p1.Total < 3 {
		t.Errorf("page 1: %+v", p1)
	}
	p2 := testutil.Call[connOut](t, cs, "net_list_connections", map[string]any{"port": srvPort, "max_entries": 1, "offset": p1.NextOffset})
	if len(p2.Connections) != 1 || p2.Connections[0] == p1.Connections[0] {
		t.Errorf("page 2: %+v", p2)
	}

	if msg := testutil.CallErr(t, cs, "net_list_connections", map[string]any{"proto": "icmp"}); msg == "" {
		t.Error("an unknown proto must fail")
	}
}

func TestNetListConnectionsOutputLimit(t *testing.T) {
	skipUnsupportedOS(t)
	cs := connectSmallOutput(t)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer ln.Close()
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			defer c.Close()
		}
	}()
	for range 60 {
		c, err := net.Dial("tcp", ln.Addr().String())
		if err != nil {
			t.Fatal(err)
		}
		defer c.Close()
	}
	port := ln.Addr().(*net.TCPAddr).Port
	pages, seen := pageItems(t, cs, "net_list_connections", map[string]any{"port": port, "max_entries": 5000}, "connections", "truncated")
	if pages < 2 || seen < 121 {
		t.Errorf("pages %d, connections %d: the output limit did not page the list", pages, seen)
	}
}

type netConfigOut struct {
	Routes []struct {
		Family      string `json:"family"`
		Destination string `json:"destination"`
		Interface   string `json:"interface"`
	} `json:"routes"`
	TotalRoutes   int      `json:"total_routes"`
	DNSServers    []string `json:"dns_servers"`
	SearchDomains []string `json:"search_domains"`
	HostsEntries  []struct {
		IP    string   `json:"ip"`
		Names []string `json:"names"`
	} `json:"hosts_entries"`
	HostsTruncated bool `json:"hosts_truncated"`
	Truncated      bool `json:"truncated"`
	NextOffset     int  `json:"next_offset"`
}

func TestNetGetConfig(t *testing.T) {
	skipUnsupportedOS(t)
	cs := connect(t)
	out := testutil.Call[netConfigOut](t, cs, "net_get_config", nil)
	if out.DNSServers == nil || out.SearchDomains == nil || out.HostsEntries == nil || out.Routes == nil {
		t.Errorf("lists must be present (empty, not null): %+v", out)
	}
	if out.TotalRoutes != len(out.Routes) && !out.Truncated {
		t.Errorf("total %d, routes %d", out.TotalRoutes, len(out.Routes))
	}
	if runtime.GOOS == "linux" {
		// /etc/hosts has the localhost entry on every Linux host.
		found := false
		for _, h := range out.HostsEntries {
			if slices.Contains(h.Names, "localhost") {
				found = true
			}
		}
		if !found {
			t.Errorf("no localhost in hosts: %+v", out.HostsEntries)
		}
	}
	if out.TotalRoutes >= 2 {
		p1 := testutil.Call[netConfigOut](t, cs, "net_get_config", map[string]any{"max_routes": 1})
		if len(p1.Routes) != 1 || !p1.Truncated || p1.NextOffset != 1 {
			t.Errorf("page 1: %+v", p1)
		}
		p2 := testutil.Call[netConfigOut](t, cs, "net_get_config", map[string]any{"max_routes": 1, "offset": 1})
		if len(p2.Routes) != 1 || p2.Routes[0] != out.Routes[1] || len(p2.HostsEntries) != 0 || len(p2.DNSServers) != 0 {
			t.Errorf("page 2 (routes only): %+v", p2)
		}
	}
}

type inspectOut struct {
	PID         int    `json:"pid"`
	PPID        int    `json:"ppid"`
	Name        string `json:"name"`
	User        string `json:"user"`
	State       string `json:"state"`
	Exe         string `json:"exe"`
	Cwd         string `json:"cwd"`
	CommandLine string `json:"command_line"`
	Threads     int    `json:"threads"`
	CPUTimeMS   int64  `json:"cpu_time_ms"`
	RSSBytes    uint64 `json:"rss_bytes"`
	VSZBytes    uint64 `json:"vsz_bytes"`
	Cgroup      string `json:"cgroup"`
	OpenFDs     []struct {
		FD     int    `json:"fd"`
		Type   string `json:"type"`
		Target string `json:"target"`
	} `json:"open_fds"`
	TotalFDs          int      `json:"total_fds"`
	FDsTruncated      bool     `json:"fds_truncated"`
	NextOffset        int      `json:"next_offset"`
	UnsupportedFields []string `json:"unsupported_fields"`
}

func TestProcInspectSelf(t *testing.T) {
	skipUnsupportedOS(t)
	cs := connect(t)
	f, err := os.Open(os.DevNull)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	srvPort, _ := loopbackPair(t)
	_ = srvPort

	out := testutil.Call[inspectOut](t, cs, "proc_inspect", map[string]any{"pid": os.Getpid()})
	if out.PID != os.Getpid() || out.PPID != os.Getppid() || out.Name == "" || out.Exe == "" || out.CommandLine == "" ||
		out.Threads < 1 || out.RSSBytes == 0 || out.VSZBytes == 0 || out.User == "" {
		t.Errorf("%+v", out)
	}
	if runtime.GOOS == "windows" {
		for _, f := range []string{"open_fds", "cwd", "cgroup"} {
			if !slices.Contains(out.UnsupportedFields, f) {
				t.Errorf("%s must be unsupported: %v", f, out.UnsupportedFields)
			}
		}
		return
	}
	if out.Cwd == "" || out.State == "" || out.Cgroup == "" && cgroupAvailable() || out.TotalFDs < 4 || len(out.OpenFDs) != out.TotalFDs {
		t.Errorf("%+v", out)
	}
	types := map[string]bool{}
	for _, fd := range out.OpenFDs {
		types[fd.Type] = true
		if fd.Type == "socket" && fd.Target == "" {
			t.Errorf("socket without target: %+v", fd)
		}
	}
	if !types["file"] || !types["socket"] {
		t.Errorf("fd types %v", types)
	}

	// Paging of open_fds and include_fds=false, on a process whose descriptors do not change between
	// the calls: this one still closes those of earlier tests.
	pid := idleProcess(t, f)
	all := testutil.Call[inspectOut](t, cs, "proc_inspect", map[string]any{"pid": pid})
	if all.TotalFDs < 4 || len(all.OpenFDs) != all.TotalFDs {
		t.Fatalf("idle process: %+v", all)
	}
	p1 := testutil.Call[inspectOut](t, cs, "proc_inspect", map[string]any{"pid": pid, "max_fds": 2})
	if len(p1.OpenFDs) != 2 || !p1.FDsTruncated || p1.NextOffset != 2 || p1.TotalFDs != all.TotalFDs {
		t.Errorf("page 1: %+v", p1)
	}
	p2 := testutil.Call[inspectOut](t, cs, "proc_inspect", map[string]any{"pid": pid, "max_fds": 2, "offset": 2})
	if len(p2.OpenFDs) != 2 || p2.OpenFDs[0] != all.OpenFDs[2] {
		t.Errorf("page 2: %+v", p2.OpenFDs)
	}
	none := testutil.Call[inspectOut](t, cs, "proc_inspect", map[string]any{"pid": pid, "include_fds": false})
	if len(none.OpenFDs) != 0 || none.TotalFDs != 0 || none.FDsTruncated {
		t.Errorf("include_fds=false: %+v", none)
	}
}

// idleProcess starts cat with extra open files and returns its PID once it only waits for input.
func idleProcess(t *testing.T, extra ...*os.File) int {
	t.Helper()
	cmd := exec.Command("cat")
	cmd.ExtraFiles = extra
	in, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	out, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		in.Close()
		cmd.Wait()
	})
	// The echo shows that cat is past its startup, which opens and closes files.
	if _, err := io.WriteString(in, "x"); err != nil {
		t.Fatal(err)
	}
	if _, err := io.ReadFull(out, make([]byte, 1)); err != nil {
		t.Fatal(err)
	}
	return cmd.Process.Pid
}

// cgroupAvailable reports whether /proc/self/cgroup exists (it does on every Linux with cgroups).
func cgroupAvailable() bool {
	_, err := os.Stat("/proc/self/cgroup")
	return err == nil
}

func TestProcInspectErrors(t *testing.T) {
	skipUnsupportedOS(t)
	cs := connect(t)
	for _, pid := range []int{0, -1} {
		testutil.CallErr(t, cs, "proc_inspect", map[string]any{"pid": pid})
	}
	testutil.CallErr(t, cs, "proc_inspect", map[string]any{"pid": 2147483000})
	testutil.CallErr(t, cs, "proc_inspect", map[string]any{"pid": os.Getpid(), "offset": -1})
}

func TestProcInspectOutputLimit(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("lists open descriptors on Linux only")
	}
	cs := connectSmallOutput(t)
	for range 300 {
		f, err := os.Open(os.DevNull)
		if err != nil {
			t.Fatal(err)
		}
		defer f.Close()
	}
	pages, total := pageItems(t, cs, "proc_inspect", map[string]any{"pid": os.Getpid(), "max_fds": 2000}, "open_fds", "fds_truncated")
	if pages < 2 || total < 300 {
		t.Errorf("pages %d, descriptors %d: the output limit did not page open_fds", pages, total)
	}
}

func TestSystemInvestigationReadOnly(t *testing.T) {
	cs := connectWith(t, policy.Options{ReadOnly: true}, nil)
	names := testutil.ToolSet(t, cs)
	for _, n := range []string{"net_list_connections", "net_get_config", "proc_inspect"} {
		if !names[n] {
			t.Errorf("%s is not published in read-only mode", n)
		}
	}
	res, err := cs.ListTools(t.Context(), nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, tool := range res.Tools {
		switch tool.Name {
		case "net_list_connections", "net_get_config", "proc_inspect":
			if tool.Annotations == nil || !tool.Annotations.ReadOnlyHint {
				t.Errorf("%s lacks the read-only hint", tool.Name)
			}
		}
	}
	// Disabling the groups hides them.
	names = testutil.ToolSet(t, connectWith(t, policy.Options{Tools: "files"}, nil))
	if names["net_list_connections"] || names["proc_inspect"] {
		t.Errorf("tools of unselected groups are published: %v", names)
	}
}

func TestSystemInvestigationUnsupportedOS(t *testing.T) {
	if runtime.GOOS == "linux" || runtime.GOOS == "windows" {
		t.Skip("supported on this OS")
	}
	cs := connect(t)
	testutil.CallErr(t, cs, "net_list_connections", nil)
	testutil.CallErr(t, cs, "net_get_config", nil)
	testutil.CallErr(t, cs, "proc_inspect", map[string]any{"pid": os.Getpid()})
}
