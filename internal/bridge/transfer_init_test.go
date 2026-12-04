package bridge

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// remoteWithStat serves every tool a transfer needs; fs_stat takes the given input type.
func remoteWithStat[In any](t *testing.T) *mcp.ClientSession {
	t.Helper()
	s := mcp.NewServer(&mcp.Implementation{Name: "fake"}, nil)
	for _, name := range []string{"fs_read", "fs_write", "fs_manifest", "fs_move", "fs_remove"} {
		mcp.AddTool(s, &mcp.Tool{Name: name}, func(context.Context, *mcp.CallToolRequest, map[string]any) (*mcp.CallToolResult, map[string]any, error) {
			return nil, nil, nil
		})
	}
	mcp.AddTool(s, &mcp.Tool{Name: "fs_stat"}, func(context.Context, *mcp.CallToolRequest, In) (*mcp.CallToolResult, map[string]any, error) {
		return nil, nil, nil
	})
	ct, st := mcp.NewInMemoryTransports()
	ctx, cancel := context.WithCancel(context.Background())
	ss, err := s.Connect(ctx, st, nil)
	if err != nil {
		t.Fatal(err)
	}
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "bridge"}, nil).Connect(ctx, ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { cs.Close(); ss.Close(); cancel() })
	return cs
}

// A target whose fs_stat cannot follow links is refused at startup with the reason, instead of
// failing every transfer later.
func TestTransferInitNeedsStatFollow(t *testing.T) {
	type oldStat struct {
		Path string `json:"path"`
	}
	type newStat struct {
		Path   string `json:"path"`
		Follow bool   `json:"follow,omitempty"`
	}
	err := (&transfer{remote: remoteWithStat[oldStat](t)}).init(context.Background())
	if err == nil || !strings.Contains(err.Error(), "--no-transfer") {
		t.Fatalf("old target: %v", err)
	}
	if err := (&transfer{remote: remoteWithStat[newStat](t)}).init(context.Background()); err != nil {
		t.Fatalf("current target: %v", err)
	}
}
