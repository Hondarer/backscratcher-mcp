package bridge

import (
	"context"
	"sort"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
)

// ToolNames returns the sorted names of every tool the bridge adds itself (not the relayed target tools),
// as when all options that expose them are given. It opens no connection.
func ToolNames() ([]string, error) {
	g, err := clientproxy.NewGateway([]string{"example.com:443"}, nil)
	if err != nil {
		return nil, err
	}
	m, err := forward.NewManager(nil, []string{"127.0.0.1"}, []string{"127.0.0.1"}, nil, nil)
	if err != nil {
		return nil, err
	}
	srv := mcp.NewServer(&mcp.Implementation{Name: "catalog"}, nil)
	registerProxyTools(srv, g, true, nil)
	registerForwardTools(srv, m, nil)
	registerDNSTools(srv, &remotedns.Gateway{})
	(&transfer{}).register(srv)

	ctx := context.Background()
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(ctx, st, nil)
	if err != nil {
		return nil, err
	}
	defer ss.Wait()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "catalog"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		return nil, err
	}
	defer cs.Close()
	res, err := cs.ListTools(ctx, nil)
	if err != nil {
		return nil, err
	}
	names := make([]string, 0, len(res.Tools))
	for _, tool := range res.Tools {
		names = append(names, tool.Name)
	}
	sort.Strings(names)
	return names, nil
}
