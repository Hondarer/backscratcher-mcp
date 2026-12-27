package tools

import (
	"slices"
	"strings"
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func TestCapabilitiesAndTriage(t *testing.T) {
	p, err := policy.New(policy.Options{Tools: "files,search", ReadOnly: true, AllowReadPaths: []string{t.TempDir()}}, Catalog())
	if err != nil {
		t.Fatal(err)
	}
	d := &Deps{Policy: p}
	Prepare(d)
	if c := d.capabilities["fs_read"]; !c.Available || !slices.Contains(c.Conditional, "path") || d.capabilities["fs_write"].Available {
		t.Fatal(d.capabilities)
	}
	if s := d.triageHelp(); !strings.Contains(s, "sys_get_info: available") || strings.Count(s, "not available") != 4 {
		t.Fatal(s)
	}
}
