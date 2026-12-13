package tools

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/hex"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
)

// netConfig reads the routing tables, resolv.conf and hosts from /proc and /etc.
func (d *Deps) netConfig(ctx context.Context) (hostNetConfig, error) {
	var cfg hostNetConfig
	if f, err := os.Open("/proc/net/route"); err == nil {
		cfg.Routes = append(cfg.Routes, parseProcRoute4(f)...)
		f.Close()
	}
	if f, err := os.Open("/proc/net/ipv6_route"); err == nil {
		cfg.Routes = append(cfg.Routes, parseProcRoute6(f)...)
		f.Close()
	}
	if err := ctx.Err(); err != nil {
		return cfg, err
	}
	if b, err := os.ReadFile("/etc/resolv.conf"); err == nil {
		cfg.DNSServers, cfg.SearchDomains = parseResolvConf(string(b))
		if len(cfg.DNSServers) == 1 && strings.HasPrefix(cfg.DNSServers[0], "127.") {
			cfg.Note = "the only nameserver is a local stub resolver (for example systemd-resolved); its upstream servers are not in resolv.conf"
		}
	}
	if b, err := os.ReadFile("/etc/hosts"); err == nil {
		cfg.Hosts = parseHosts(string(b))
	}
	return cfg, nil
}

// routeFlags renders the RTF_* bits of a route. REJECT is 0x8 in /proc/net/route and 0x200 in
// /proc/net/ipv6_route.
func routeFlags(flags uint64, reject uint64) string {
	var b strings.Builder
	for _, f := range []struct {
		bit uint64
		c   byte
	}{{0x1, 'U'}, {0x2, 'G'}, {0x4, 'H'}, {reject, '!'}, {0x10, 'D'}, {0x20, 'M'}} {
		if flags&f.bit != 0 {
			b.WriteByte(f.c)
		}
	}
	return b.String()
}

// parseProcRoute4 parses /proc/net/route:
// "Iface Destination Gateway Flags RefCnt Use Metric Mask MTU Window IRTT", with little-endian hex addresses.
func parseProcRoute4(r io.Reader) []Route {
	var out []Route
	sc := bufio.NewScanner(r)
	sc.Scan() // header
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 8 {
			continue
		}
		dst, ok1 := hexIPv4(f[1])
		gw, ok2 := hexIPv4(f[2])
		mask, ok3 := hexIPv4(f[7])
		flags, err1 := strconv.ParseUint(f[3], 16, 32)
		metric, err2 := strconv.Atoi(f[6])
		if !ok1 || !ok2 || !ok3 || err1 != nil || err2 != nil {
			continue
		}
		ones, _ := net.IPMask(net.ParseIP(mask).To4()).Size()
		out = append(out, Route{Family: "ipv4", Destination: dst, Gateway: gw, Mask: mask, PrefixLen: ones,
			Interface: f[0], Metric: metric, Flags: routeFlags(flags, 0x8)})
	}
	return out
}

// hexIPv4 decodes the hex word of /proc/net/route, which the kernel prints as a host-order integer
// ("0100A8C0" is 192.168.0.1 on a little-endian host).
func hexIPv4(s string) (string, bool) {
	v, err := strconv.ParseUint(s, 16, 32)
	if err != nil {
		return "", false
	}
	var b [4]byte
	binary.NativeEndian.PutUint32(b[:], uint32(v))
	return net.IP(b[:]).String(), true
}

// parseProcRoute6 parses /proc/net/ipv6_route:
// "dest dest_prefix src src_prefix nexthop metric refcnt use flags iface", addresses as 32 hex digits and
// the other numbers in hex.
func parseProcRoute6(r io.Reader) []Route {
	var out []Route
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) < 10 {
			continue
		}
		dst, ok1 := hexIPv6(f[0])
		gw, ok2 := hexIPv6(f[4])
		plen, err1 := strconv.ParseUint(f[1], 16, 8)
		metric, err2 := strconv.ParseUint(f[5], 16, 32)
		flags, err3 := strconv.ParseUint(f[8], 16, 32)
		if !ok1 || !ok2 || err1 != nil || err2 != nil || err3 != nil {
			continue
		}
		if gw == "::" {
			gw = ""
		}
		out = append(out, Route{Family: "ipv6", Destination: dst, Gateway: gw, PrefixLen: int(plen),
			Interface: f[9], Metric: int(metric), Flags: routeFlags(flags, 0x200)})
	}
	return out
}

func hexIPv6(s string) (string, bool) {
	b, err := hex.DecodeString(s)
	if err != nil || len(b) != 16 {
		return "", false
	}
	return net.IP(b).String(), true
}
