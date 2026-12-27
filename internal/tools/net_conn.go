package tools

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/failure"
)

// ---- net_list_connections ----

// NetListConnectionsInput is the input of net_list_connections.
type NetListConnectionsInput struct {
	Proto      string `json:"proto,omitempty" jsonschema:"all (default), tcp or udp (IPv4 and IPv6)"`
	State      string `json:"state,omitempty" jsonschema:"case-insensitive state filter, e.g. ESTABLISHED, TIME_WAIT, CLOSE_WAIT, SYN_SENT, LISTEN"`
	Port       int    `json:"port,omitempty" jsonschema:"keep connections whose local or remote port is this port"`
	PID        int    `json:"pid,omitempty" jsonschema:"keep connections owned by this process"`
	MaxEntries int    `json:"max_entries,omitempty" jsonschema:"maximum connections returned (default 500, max 5000; larger values are an error)"`
	Offset     int    `json:"offset,omitempty" jsonschema:"connections to skip, from next_offset of a truncated result"`
}

// Connection is one TCP or UDP socket.
type Connection struct {
	Proto      string `json:"proto" jsonschema:"tcp, tcp6, udp or udp6"`
	LocalAddr  string `json:"local_addr"`
	LocalPort  int    `json:"local_port"`
	RemoteAddr string `json:"remote_addr"`
	RemotePort int    `json:"remote_port"`
	State      string `json:"state" jsonschema:"ESTABLISHED, SYN_SENT, SYN_RECV, FIN_WAIT1, FIN_WAIT2, TIME_WAIT, CLOSE, CLOSE_WAIT, LAST_ACK, LISTEN, CLOSING, or UNCONN for an unconnected UDP socket"`
	PID        int    `json:"pid,omitempty" jsonschema:"owning process (Linux: one of them when processes share the socket, not necessarily the lowest pid)"`
	Process    string `json:"process,omitempty"`

	inode string // Linux socket inode, used to find the owner
}

// NetListConnectionsOutput is the output of net_list_connections.
type NetListConnectionsOutput struct {
	Connections     []Connection   `json:"connections"`
	Summary         map[string]int `json:"summary" jsonschema:"connections per state after the proto, port and pid filters (the state filter does not apply)"`
	Total           int            `json:"total" jsonschema:"connections matching all filters"`
	PageLimitReason string         `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool           `json:"truncated,omitempty"`
	NextOffset      int            `json:"next_offset,omitempty" jsonschema:"offset that continues a truncated result"`
	Note            string         `json:"note,omitempty"`
}

func (d *Deps) netListConnections(ctx context.Context, _ *mcp.CallToolRequest, in NetListConnectionsInput) (*mcp.CallToolResult, NetListConnectionsOutput, error) {
	proto := strings.ToLower(in.Proto)
	if proto == "" {
		proto = "all"
	}
	if proto != "all" && proto != "tcp" && proto != "udp" {
		return nil, NetListConnectionsOutput{}, failure.Errorf(failure.Invalid, "proto must be all, tcp or udp, got %q", in.Proto)
	}
	for name, v := range map[string]int{"pid": in.PID, "port": in.Port, "offset": in.Offset} {
		if err := nonNegativeArg(name, v); err != nil {
			return nil, NetListConnectionsOutput{}, err
		}
	}
	maxEntries, err := boundedArg("max_entries", in.MaxEntries, 500, maxConnEntries, "")
	if err != nil {
		return nil, NetListConnectionsOutput{}, err
	}
	all, note, err := d.connections(ctx)
	if err != nil {
		return nil, NetListConnectionsOutput{}, err
	}
	if err := ctx.Err(); err != nil {
		return nil, NetListConnectionsOutput{}, err
	}
	selected, summary := filterConnections(all, proto, in.State, in.Port, in.PID)

	out := NetListConnectionsOutput{Connections: []Connection{}, Summary: summary, Total: len(selected), Note: note}
	pg := newPager(in.Offset, maxEntries, d.Cfg.MaxOutputBytes)
	for _, c := range selected {
		include, stop := pg.take(c)
		if stop {
			break
		}
		if include {
			out.Connections = append(out.Connections, c)
		}
	}
	out.PageLimitReason = pg.reason
	out.Truncated, out.NextOffset = pg.truncated, pg.next()
	return nil, out, nil
}

// maxConnEntries caps max_entries of net_list_connections.
const maxConnEntries = 5000

// filterConnections applies the filters and sorts the result. The summary counts the connections that
// pass every filter but state, so that one call shows the distribution while a state is being looked at.
func filterConnections(all []Connection, proto, state string, port, pid int) (selected []Connection, summary map[string]int) {
	summary = map[string]int{}
	for _, c := range all {
		switch {
		case proto != "all" && !strings.HasPrefix(c.Proto, proto):
		case port > 0 && c.LocalPort != port && c.RemotePort != port:
		case pid > 0 && c.PID != pid:
		default:
			summary[c.State]++
			if state == "" || strings.EqualFold(c.State, normalizeState(state)) {
				selected = append(selected, c)
			}
		}
	}
	slices.SortStableFunc(selected, func(a, b Connection) int {
		if a.Proto != b.Proto {
			return strings.Compare(a.Proto, b.Proto)
		}
		if a.LocalPort != b.LocalPort {
			return a.LocalPort - b.LocalPort
		}
		if a.RemotePort != b.RemotePort {
			return a.RemotePort - b.RemotePort
		}
		return strings.Compare(a.LocalAddr+"|"+a.RemoteAddr, b.LocalAddr+"|"+b.RemoteAddr)
	})
	return selected, summary
}

// normalizeState maps the spellings of other tools (LISTENING, FIN_WAIT_1, ...) to the state names
// of net_list_connections.
func normalizeState(s string) string {
	s = strings.ToUpper(strings.TrimSpace(s))
	switch s {
	case "LISTENING":
		return "LISTEN"
	case "SYN_RECEIVED":
		return "SYN_RECV"
	case "FIN_WAIT_1":
		return "FIN_WAIT1"
	case "FIN_WAIT_2":
		return "FIN_WAIT2"
	case "ESTAB":
		return "ESTABLISHED"
	}
	return s
}

// parseNetstat parses the output of "netstat -ano" (Windows). Only the shape of the lines is used, so
// localized headings do not matter; owners are filled in by the caller.
func parseNetstat(text string) []Connection {
	var out []Connection
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		if len(f) < 4 {
			continue
		}
		proto := strings.ToLower(f[0])
		var state, pidField string
		switch {
		case proto == "tcp" && len(f) >= 5:
			state, pidField = normalizeState(f[3]), f[4]
		case proto == "udp":
			state, pidField = "UNCONN", f[len(f)-1]
		default:
			continue
		}
		la, lp, ok := splitNetstatAddr(f[1])
		if !ok {
			continue
		}
		ra, rp, _ := splitNetstatAddr(f[2])
		c := Connection{Proto: proto, LocalAddr: la, LocalPort: lp, RemoteAddr: ra, RemotePort: rp, State: state}
		if strings.Contains(la, ":") || strings.Contains(ra, ":") {
			c.Proto += "6"
		}
		fmt.Sscanf(pidField, "%d", &c.PID)
		out = append(out, c)
	}
	return out
}

// splitNetstatAddr splits "1.2.3.4:80", "[::1]:80", "[fe80::1%4]:80" and "*:*" into address and port.
func splitNetstatAddr(s string) (addr string, port int, ok bool) {
	i := strings.LastIndexByte(s, ':')
	if i < 0 {
		return "", 0, false
	}
	addr = strings.Trim(s[:i], "[]")
	if z := strings.IndexByte(addr, '%'); z >= 0 {
		addr = addr[:z]
	}
	if p := s[i+1:]; p != "*" {
		if _, err := fmt.Sscanf(p, "%d", &port); err != nil {
			return "", 0, false
		}
	}
	return addr, port, true
}
