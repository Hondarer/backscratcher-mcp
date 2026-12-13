package tools

import (
	"context"
	"os"
	"path/filepath"

	"github.com/hondarer/backscratcher-mcp/internal/textenc"
)

// netConfig parses route print and ipconfig /all, and reads the hosts file.
func (d *Deps) netConfig(ctx context.Context) (hostNetConfig, error) {
	var cfg hostNetConfig
	res, err := d.runTool(ctx, []string{"route", "print"}, false)
	if err != nil {
		return cfg, err
	}
	cfg.Routes = parseRoutePrint(res.Stdout)
	if res, err := d.runTool(ctx, []string{"ipconfig", "/all"}, false); err == nil {
		cfg.DNSServers, cfg.SearchDomains = parseIpconfigDNS(res.Stdout)
	} else {
		cfg.Note = "ipconfig /all failed, so dns_servers and search_domains are empty: " + err.Error()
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
