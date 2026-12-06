package tools

import (
	"testing"

	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// Every tool the target can expose is listed in the overview's "Tools at a glance" table.
func TestOverviewListsEveryTool(t *testing.T) {
	listed := testutil.GlanceTools(t, "help")
	for name := range Catalog() {
		if !listed[name] {
			t.Errorf("%s is missing from the Tools at a glance table of help/overview.md", name)
		}
	}
}
