package bridge

import (
	"context"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// Every tool the bridge can add is listed in the overview's "Tools at a glance" table.
func TestOverviewListsEveryBridgeTool(t *testing.T) {
	g, err := clientproxy.NewGateway([]string{"example.com:443"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := mcp.NewServer(&mcp.Implementation{Name: "overview-test"}, nil)
	registerProxyTools(srv, g, true, nil)
	m, err := forward.NewManager(nil, []string{"127.0.0.1"}, []string{"127.0.0.1"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	registerForwardTools(srv, m, nil)
	registerDNSTools(srv, &remotedns.Gateway{})
	(&transfer{}).register(srv)
	cs := testutil.Connect(t, srv, nil)
	listed := testutil.GlanceTools(t, "../tools/help")
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Tools) == 0 {
		t.Fatal("no bridge tools registered")
	}
	for _, tool := range res.Tools {
		if !listed[tool.Name] {
			t.Errorf("%s is missing from the Tools at a glance table of internal/tools/help/overview.md", tool.Name)
		}
	}
}
