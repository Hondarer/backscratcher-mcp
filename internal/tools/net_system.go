package tools

import (
	"context"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---- net_list_listeners ----

// NetListListenersInput is the input of net_list_listeners.
type NetListListenersInput struct {
	Port     int    `json:"port,omitempty" jsonschema:"filter by port"`
	Protocol string `json:"protocol,omitempty" jsonschema:"tcp or udp (default both)"`
	Process  string `json:"process,omitempty" jsonschema:"case-insensitive process name substring"`
	Offset   int    `json:"offset,omitempty" jsonschema:"listeners to skip (after sorting); pass next_offset to continue a truncated listing"`
}

// Listener is a listening socket.
type Listener struct {
	Protocol string `json:"protocol" jsonschema:"tcp, tcp6, udp or udp6"`
	Address  string `json:"address"`
	Port     int    `json:"port"`
	PID      int    `json:"pid,omitempty"`
	Process  string `json:"process,omitempty"`
	// Processes lists every process that holds the socket (ascending pid) when more than one does;
	// pid and process are the one with the lowest pid.
	Processes []ListenerProcess `json:"processes,omitempty" jsonschema:"all processes sharing the socket, by ascending pid (only when more than one); pid and process are the lowest"`
}

// ListenerProcess is a process that holds a listening socket.
type ListenerProcess struct {
	PID     int    `json:"pid"`
	Process string `json:"process,omitempty"`
}

// NetListListenersOutput is the output of net_list_listeners.
type NetListListenersOutput struct {
	Listeners       []Listener `json:"listeners"`
	Note            string     `json:"note,omitempty"`
	PageLimitReason string     `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool       `json:"truncated,omitempty" jsonschema:"stopped at the output limit; continue with offset=next_offset"`
	NextOffset      int        `json:"next_offset,omitempty" jsonschema:"offset of the first listener not returned (only when truncated)"`
}

func (d *Deps) netListListeners(ctx context.Context, _ *mcp.CallToolRequest, in NetListListenersInput) (*mcp.CallToolResult, NetListListenersOutput, error) {
	for name, v := range map[string]int{"port": in.Port, "offset": in.Offset} {
		if err := nonNegativeArg(name, v); err != nil {
			return nil, NetListListenersOutput{}, err
		}
	}
	all, note, err := d.listeners(ctx)
	if err != nil {
		return nil, NetListListenersOutput{}, err
	}
	out := NetListListenersOutput{Listeners: []Listener{}, Note: note}
	for _, l := range all {
		switch {
		case in.Port > 0 && l.Port != in.Port:
		case in.Protocol != "" && !strings.HasPrefix(l.Protocol, strings.ToLower(in.Protocol)):
		case in.Process != "" && !strings.Contains(strings.ToLower(l.Process), strings.ToLower(in.Process)):
		default:
			out.Listeners = append(out.Listeners, l)
		}
	}
	slices.SortFunc(out.Listeners, func(a, b Listener) int {
		if a.Port != b.Port {
			return a.Port - b.Port
		}
		return strings.Compare(a.Protocol+a.Address, b.Protocol+b.Address)
	})
	out.Listeners, out.Truncated, out.NextOffset, out.PageLimitReason = pageSlice(out.Listeners, in.Offset, 0, d.Cfg.MaxOutputBytes)
	return nil, out, nil
}

// ---- net_list_interfaces ----

// Interface is a network interface.
type Interface struct {
	Name      string   `json:"name"`
	Index     int      `json:"index"`
	MTU       int      `json:"mtu"`
	MAC       string   `json:"mac,omitempty"`
	Flags     string   `json:"flags"`
	Addresses []string `json:"addresses" jsonschema:"IP addresses with prefix length"`
	Stats     *IfStats `json:"stats,omitempty" jsonschema:"cumulative counters since boot (absent when unreadable or unsupported)"`
}

// IfStats holds the cumulative counters of an interface and, with sample_ms, the rates over the sample.
type IfStats struct {
	RxBytes   uint64 `json:"rx_bytes"`
	TxBytes   uint64 `json:"tx_bytes"`
	RxPackets uint64 `json:"rx_packets"`
	TxPackets uint64 `json:"tx_packets"`
	RxErrors  uint64 `json:"rx_errors"`
	TxErrors  uint64 `json:"tx_errors"`
	RxDropped uint64 `json:"rx_dropped"`
	TxDropped uint64 `json:"tx_dropped"`

	RxBytesPerSec   *float64 `json:"rx_bytes_per_sec,omitempty" jsonschema:"with sample_ms"`
	TxBytesPerSec   *float64 `json:"tx_bytes_per_sec,omitempty" jsonschema:"with sample_ms"`
	RxPacketsPerSec *float64 `json:"rx_packets_per_sec,omitempty" jsonschema:"with sample_ms"`
	TxPacketsPerSec *float64 `json:"tx_packets_per_sec,omitempty" jsonschema:"with sample_ms"`
}

// withRates returns cur with the rates over elapsed since prev. It returns cur without rates when a
// counter went down (reset) or elapsed is not positive.
func (cur IfStats) withRates(prev IfStats, elapsed time.Duration) IfStats {
	cur.RxBytesPerSec, cur.TxBytesPerSec, cur.RxPacketsPerSec, cur.TxPacketsPerSec = nil, nil, nil, nil
	sec := elapsed.Seconds()
	if sec <= 0 || cur.RxBytes < prev.RxBytes || cur.TxBytes < prev.TxBytes || cur.RxPackets < prev.RxPackets || cur.TxPackets < prev.TxPackets {
		return cur
	}
	rate := func(a, b uint64) *float64 { v := round1(float64(a-b) / sec); return &v }
	cur.RxBytesPerSec, cur.TxBytesPerSec = rate(cur.RxBytes, prev.RxBytes), rate(cur.TxBytes, prev.TxBytes)
	cur.RxPacketsPerSec, cur.TxPacketsPerSec = rate(cur.RxPackets, prev.RxPackets), rate(cur.TxPackets, prev.TxPackets)
	return cur
}

// NetListInterfacesOutput is the output of net_list_interfaces.
type NetListInterfacesOutput struct {
	Interfaces      []Interface `json:"interfaces"`
	SampledMS       int64       `json:"sampled_ms,omitempty" jsonschema:"measured time between the two counter reads (with sample_ms)"`
	PageLimitReason string      `json:"page_limit_reason,omitempty" jsonschema:"items or bytes when the page was cut"`
	Truncated       bool        `json:"truncated,omitempty" jsonschema:"stopped at the output limit; continue with offset=next_offset"`
	NextOffset      int         `json:"next_offset,omitempty" jsonschema:"offset of the first interface not returned (only when truncated)"`
}

// NetListInterfacesInput is the input of net_list_interfaces.
type NetListInterfacesInput struct {
	Offset   int `json:"offset,omitempty" jsonschema:"interfaces to skip; pass next_offset to continue a truncated listing"`
	SampleMS int `json:"sample_ms,omitempty" jsonschema:"0 (default) or 100-5000: read the counters twice this many ms apart and add per-second rates to stats"`
}

func (d *Deps) netListInterfaces(ctx context.Context, _ *mcp.CallToolRequest, in NetListInterfacesInput) (*mcp.CallToolResult, NetListInterfacesOutput, error) {
	if err := nonNegativeArg("offset", in.Offset); err != nil {
		return nil, NetListInterfacesOutput{}, err
	}
	if err := validateSampleMS(in.SampleMS); err != nil {
		return nil, NetListInterfacesOutput{}, err
	}
	ifs, err := net.Interfaces()
	if err != nil {
		return nil, NetListInterfacesOutput{}, err
	}
	out := NetListInterfacesOutput{Interfaces: []Interface{}}
	var second map[string]IfStats
	var elapsed time.Duration
	var first map[string]IfStats
	if in.SampleMS == 0 {
		first = readIfStats(ifs)
	} else {
		var err error
		if first, second, elapsed, err = sampleTwice(ctx, in.SampleMS, func(context.Context) (map[string]IfStats, error) { return readIfStats(ifs), nil }); err != nil {
			return nil, NetListInterfacesOutput{}, err
		}
		out.SampledMS = sampledMS(elapsed)
	}
	for _, i := range ifs {
		it := Interface{Name: i.Name, Index: i.Index, MTU: i.MTU, MAC: i.HardwareAddr.String(), Flags: i.Flags.String(), Addresses: []string{}}
		if addrs, err := i.Addrs(); err == nil {
			for _, a := range addrs {
				it.Addresses = append(it.Addresses, a.String())
			}
		}
		if st, ok := first[i.Name]; ok {
			if st2, ok2 := second[i.Name]; ok2 && in.SampleMS > 0 {
				st = st2.withRates(st, elapsed)
			}
			it.Stats = &st
		}
		out.Interfaces = append(out.Interfaces, it)
	}
	out.Interfaces, out.Truncated, out.NextOffset, out.PageLimitReason = pageSlice(out.Interfaces, in.Offset, 0, d.Cfg.MaxOutputBytes)
	return nil, out, nil
}
