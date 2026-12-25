package tools

import (
	"context"
	"errors"
	"net"
	"os"
	"path/filepath"
	"slices"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// netConfig parses route print, asks Windows for the DNS settings of the adapters and reads the
// hosts file.
func (d *Deps) netConfig(ctx context.Context) (hostNetConfig, error) {
	var cfg hostNetConfig
	res, err := d.runTool(ctx, []string{"route", "print"}, false)
	if err != nil {
		return cfg, err
	}
	cfg.Routes = parseRoutePrint(res.Stdout)
	if adapters, err := dnsAdapters(); err == nil {
		cfg.DNSServers, cfg.SearchDomains = adapterDNS(adapters)
	} else {
		cfg.Note = "the network adapters could not be read, so dns_servers and search_domains are empty: " + err.Error()
	}
	root := os.Getenv("SystemRoot")
	if root == "" {
		root = `C:\Windows`
	}
	if b, err := os.ReadFile(filepath.Join(root, "System32", "drivers", "etc", "hosts")); err == nil {
		cfg.Hosts = parseHosts(textenc.Choice{Auto: true, Enc: textenc.Console()}.DecodeWhole(b).Text)
	}
	return cfg, nil
}

// dnsAdapter is the DNS settings of one network adapter.
type dnsAdapter struct {
	up       bool
	servers  []net.IP
	suffixes []string // the search list, then the connection-specific suffix
}

// dnsAdapters reads the DNS settings with GetAdaptersAddresses. Unlike the output of ipconfig, they
// do not depend on the display language.
func dnsAdapters() ([]dnsAdapter, error) {
	size := uint32(16 << 10)
	for {
		buf := make([]byte, size)
		first := (*windows.IpAdapterAddresses)(unsafe.Pointer(&buf[0]))
		err := windows.GetAdaptersAddresses(windows.AF_UNSPEC, 0, 0, first, &size)
		switch {
		case errors.Is(err, windows.ERROR_BUFFER_OVERFLOW) && size > uint32(len(buf)):
			continue
		case errors.Is(err, windows.ERROR_NO_DATA):
			return nil, nil
		case err != nil:
			return nil, os.NewSyscallError("GetAdaptersAddresses", err)
		}
		var out []dnsAdapter
		for a := first; a != nil; a = a.Next {
			ad := dnsAdapter{up: a.OperStatus == windows.IfOperStatusUp}
			for s := a.FirstDnsServerAddress; s != nil; s = s.Next {
				if ip := s.Address.IP(); ip != nil {
					ad.servers = append(ad.servers, slices.Clone(ip)) // ip points into buf
				}
			}
			for s := a.FirstDnsSuffix; s != nil; s = s.Next {
				ad.suffixes = append(ad.suffixes, windows.UTF16ToString(s.String[:]))
			}
			ad.suffixes = append(ad.suffixes, windows.UTF16PtrToString(a.DnsSuffix))
			out = append(out, ad)
		}
		return out, nil
	}
}

// placeholderDNS holds the addresses fec0:0:0:ffff::1 to ::3, which Windows reports for an adapter
// without a DNS server.
var placeholderDNS = net.IPNet{IP: net.ParseIP("fec0:0:0:ffff::"), Mask: net.CIDRMask(126, 128)}

// adapterDNS collects the DNS servers and the search domains of the adapters that are up, each once
// and in the order of the adapters.
func adapterDNS(adapters []dnsAdapter) (servers, search []string) {
	add := func(list *[]string, v string) {
		if v != "" && !slices.Contains(*list, v) {
			*list = append(*list, v)
		}
	}
	for _, a := range adapters {
		if !a.up {
			continue
		}
		for _, ip := range a.servers {
			if !placeholderDNS.Contains(ip) {
				add(&servers, ip.String())
			}
		}
		for _, s := range a.suffixes {
			add(&search, s)
		}
	}
	return servers, search
}
