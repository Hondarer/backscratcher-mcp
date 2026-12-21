package tools

import (
	"context"
	"encoding/json"
	"net"
	"strconv"
	"strings"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---- net_get_config ----

// NetGetConfigInput is the input of net_get_config.
type NetGetConfigInput struct {
	MaxRoutes int `json:"max_routes,omitempty" jsonschema:"maximum routes returned (default 200, max 2000; larger values are an error)"`
	Offset    int `json:"offset,omitempty" jsonschema:"routes to skip, from next_offset of a truncated result; the DNS settings and hosts entries are returned with the first page only"`
}

// maxConfigRoutes caps max_routes of net_get_config.
const maxConfigRoutes = 2000

// Route is a routing table entry.
type Route struct {
	Family      string `json:"family" jsonschema:"ipv4 or ipv6"`
	Destination string `json:"destination"`
	Gateway     string `json:"gateway,omitempty" jsonschema:"next hop (empty or on-link for a directly attached network)"`
	Mask        string `json:"mask,omitempty" jsonschema:"netmask of an IPv4 route"`
	PrefixLen   int    `json:"prefix_len"`
	Interface   string `json:"interface,omitempty" jsonschema:"interface name (Linux) or interface address or index (Windows)"`
	Metric      int    `json:"metric"`
	Flags       string `json:"flags,omitempty" jsonschema:"Linux route flags: U up, G gateway, H host, ! reject, D dynamic, M modified"`
}

// HostEntry is one line of the hosts file.
type HostEntry struct {
	IP    string   `json:"ip"`
	Names []string `json:"names"`
}

// NetGetConfigOutput is the output of net_get_config.
type NetGetConfigOutput struct {
	Routes         []Route     `json:"routes"`
	TotalRoutes    int         `json:"total_routes"`
	DNSServers     []string    `json:"dns_servers"`
	SearchDomains  []string    `json:"search_domains"`
	HostsEntries   []HostEntry `json:"hosts_entries"`
	HostsTruncated bool        `json:"hosts_truncated,omitempty" jsonschema:"hosts_entries was cut to fit the output limit"`
	Truncated      bool        `json:"truncated,omitempty" jsonschema:"routes were cut by max_routes or the output limit"`
	NextOffset     int         `json:"next_offset,omitempty" jsonschema:"offset that continues a truncated route list"`
	Note           string      `json:"note,omitempty"`
}

// hostNetConfig is what an OS reports; net_get_config pages it.
type hostNetConfig struct {
	Routes        []Route
	DNSServers    []string
	SearchDomains []string
	Hosts         []HostEntry
	Note          string
}

func (d *Deps) netGetConfig(ctx context.Context, _ *mcp.CallToolRequest, in NetGetConfigInput) (*mcp.CallToolResult, NetGetConfigOutput, error) {
	if err := nonNegativeArg("offset", in.Offset); err != nil {
		return nil, NetGetConfigOutput{}, err
	}
	maxRoutes, err := boundedArg("max_routes", in.MaxRoutes, 200, maxConfigRoutes, "")
	if err != nil {
		return nil, NetGetConfigOutput{}, err
	}
	cfg, err := d.netConfig(ctx)
	if err != nil {
		return nil, NetGetConfigOutput{}, err
	}
	if err := ctx.Err(); err != nil {
		return nil, NetGetConfigOutput{}, err
	}
	out := NetGetConfigOutput{Routes: []Route{}, TotalRoutes: len(cfg.Routes), DNSServers: []string{}, SearchDomains: []string{}, HostsEntries: []HostEntry{}, Note: cfg.Note}
	limit := d.Cfg.MaxOutputBytes
	if in.Offset == 0 {
		out.DNSServers = nonNil(cfg.DNSServers)
		out.SearchDomains = nonNil(cfg.SearchDomains)
		// The hosts file may be long; it gets at most half of the output limit.
		hl := -1
		if limit >= 0 {
			hl = limit / 2
		}
		hp := newPager(0, 0, hl)
		for _, h := range cfg.Hosts {
			if include, stop := hp.take(h); stop {
				break
			} else if include {
				out.HostsEntries = append(out.HostsEntries, h)
			}
		}
		out.HostsTruncated = hp.truncated
		if limit >= 0 {
			b, _ := json.Marshal(out)
			limit = max(limit-len(b), 0)
		}
	}
	pg := newPager(in.Offset, maxRoutes, limit)
	for _, r := range cfg.Routes {
		include, stop := pg.take(r)
		if stop {
			break
		}
		if include {
			out.Routes = append(out.Routes, r)
		}
	}
	out.Truncated, out.NextOffset = pg.truncated, pg.next()
	return nil, out, nil
}

func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// parseResolvConf reads the nameserver, search and domain lines of resolv.conf. A later search or
// domain line replaces an earlier one, as in the resolver.
func parseResolvConf(text string) (servers, search []string) {
	for _, line := range strings.Split(text, "\n") {
		if i := strings.IndexAny(line, "#;"); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		switch f[0] {
		case "nameserver":
			servers = append(servers, f[1])
		case "search":
			search = append([]string(nil), f[1:]...)
		case "domain":
			search = []string{f[1]}
		}
	}
	return servers, search
}

// parseHosts reads the entries of a hosts file, dropping comments and blank lines.
func parseHosts(text string) []HostEntry {
	var out []HostEntry
	for _, line := range strings.Split(text, "\n") {
		if i := strings.IndexByte(line, '#'); i >= 0 {
			line = line[:i]
		}
		f := strings.Fields(line)
		if len(f) < 2 {
			continue
		}
		out = append(out, HostEntry{IP: f[0], Names: f[1:]})
	}
	return out
}

// parseRoutePrint parses the active routes of "route print". Rows are recognized by shape, so that
// localized headings do not matter: an IPv4 row is "destination netmask gateway interface metric" (the gateway may be On-link) and an
// IPv6 row is "if metric destination/prefix gateway". The persistent routes repeat rows, which are dropped.
func parseRoutePrint(text string) []Route {
	var out []Route
	seen := map[string]bool{}
	for _, line := range strings.Split(text, "\n") {
		f := strings.Fields(line)
		var r Route
		switch {
		case len(f) == 5 && isIPv4(f[0]) && isIPv4(f[1]) && isIPv4(f[3]):
			metric, err := strconv.Atoi(f[4])
			if err != nil {
				continue
			}
			ones, _ := net.IPMask(net.ParseIP(f[1]).To4()).Size()
			r = Route{Family: "ipv4", Destination: f[0], Mask: f[1], PrefixLen: ones, Gateway: f[2], Interface: f[3], Metric: metric}
		case len(f) == 4 && isNumber(f[0]) && isNumber(f[1]) && strings.Contains(f[2], "/"):
			ifIndex, _ := strconv.Atoi(f[0])
			metric, _ := strconv.Atoi(f[1])
			dst, plen, ok := strings.Cut(f[2], "/")
			p, err := strconv.Atoi(plen)
			if !ok || err != nil || net.ParseIP(dst) == nil {
				continue
			}
			r = Route{Family: "ipv6", Destination: dst, PrefixLen: p, Gateway: f[3], Interface: strconv.Itoa(ifIndex), Metric: metric}
		default:
			continue
		}
		if key := r.Family + "|" + r.Destination + "|" + strconv.Itoa(r.PrefixLen) + "|" + r.Gateway + "|" + r.Interface + "|" + strconv.Itoa(r.Metric); !seen[key] {
			seen[key] = true
			out = append(out, r)
		}
	}
	return out
}

func isIPv4(s string) bool {
	ip := net.ParseIP(s)
	return ip != nil && ip.To4() != nil && !strings.Contains(s, ":")
}

func isNumber(s string) bool { _, err := strconv.Atoi(s); return err == nil }

// parseIpconfigDNS collects "DNS Servers" and "DNS Suffix Search List" of ipconfig /all, with their
// continuation lines (deeply indented lines without a "label : value" separator). Labels are matched in
// English only.
func parseIpconfigDNS(text string) (servers, search []string) {
	var cur *[]string
	add := func(list *[]string, v string) {
		if z := strings.IndexByte(v, '%'); z >= 0 {
			v = v[:z]
		}
		if v = strings.TrimSpace(v); v == "" {
			return
		}
		for _, e := range *list {
			if e == v {
				return
			}
		}
		*list = append(*list, v)
	}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimRight(line, "\r")
		trimmed := strings.TrimLeft(line, " ")
		switch {
		case strings.TrimSpace(line) == "":
			cur = nil
		case strings.Contains(line, " : ") || strings.HasSuffix(line, " :"):
			cur = nil
			label, value, _ := strings.Cut(line, ":")
			label = strings.Trim(strings.TrimSpace(label), ". ")
			switch label {
			case "DNS Servers":
				cur = &servers
			case "DNS Suffix Search List":
				cur = &search
			}
			if cur != nil {
				add(cur, value)
			}
		case cur != nil && len(line)-len(trimmed) >= 10:
			add(cur, trimmed)
		default:
			cur = nil
		}
	}
	return servers, search
}
