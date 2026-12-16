package bridge

import (
	"context"
	"strconv"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/clientproxy"
	"github.com/hondarer/backscratcher-mcp/internal/forward"
	"github.com/hondarer/backscratcher-mcp/internal/remotedns"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

// toolHints is the annotation contract of one bridge-registered tool.
type toolHints struct {
	readOnly    bool
	destructive *bool
	openWorld   *bool
}

func hintBool(v bool) *bool { return &v }

// bridgeToolHints lists every tool the bridge registers itself, with the hints clients see.
var bridgeToolHints = map[string]toolHints{
	"dns_status":         {readOnly: true, openWorld: hintBool(false)},
	"forward_close":      {readOnly: false, destructive: hintBool(true), openWorld: hintBool(false)},
	"forward_open":       {readOnly: false, destructive: hintBool(false), openWorld: hintBool(true)},
	"forward_status":     {readOnly: true, openWorld: hintBool(false)},
	"proxy_rules_update": {readOnly: false, destructive: hintBool(true), openWorld: hintBool(false)},
	"proxy_status":       {readOnly: true, openWorld: hintBool(false)},
	"transfer_pull":      {readOnly: false, destructive: hintBool(true), openWorld: hintBool(false)},
	"transfer_push":      {readOnly: false, destructive: hintBool(true), openWorld: hintBool(false)},
}

func TestBridgeToolAnnotations(t *testing.T) {
	g, err := clientproxy.NewGateway([]string{"example.com:443"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	m, err := forward.NewManager(nil, []string{"127.0.0.1"}, []string{"127.0.0.1"}, nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	srv := mcp.NewServer(&mcp.Implementation{Name: "annotations-test"}, nil)
	registerProxyTools(srv, g, true, nil)
	registerForwardTools(srv, m, nil)
	registerDNSTools(srv, &remotedns.Gateway{})
	(&transfer{}).register(srv)

	cs := testutil.Connect(t, srv, nil)
	res, err := cs.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]*mcp.Tool{}
	for _, tool := range res.Tools {
		got[tool.Name] = tool
	}
	if len(got) != len(bridgeToolHints) {
		t.Errorf("registered %d tools, want %d", len(got), len(bridgeToolHints))
	}
	for name, want := range bridgeToolHints {
		tool := got[name]
		if tool == nil {
			t.Errorf("%s was not registered", name)
			continue
		}
		ann := tool.Annotations
		if ann == nil {
			t.Errorf("%s annotations are nil", name)
			continue
		}
		if ann.ReadOnlyHint != want.readOnly || !sameBoolPtr(ann.DestructiveHint, want.destructive) || !sameBoolPtr(ann.OpenWorldHint, want.openWorld) {
			t.Errorf("%s annotations = readOnly:%v destructive:%s openWorld:%s, want readOnly:%v destructive:%s openWorld:%s",
				name, ann.ReadOnlyHint, formatBoolPtr(ann.DestructiveHint), formatBoolPtr(ann.OpenWorldHint),
				want.readOnly, formatBoolPtr(want.destructive), formatBoolPtr(want.openWorld))
		}
	}
	for name, tool := range got {
		if _, ok := bridgeToolHints[name]; !ok {
			t.Errorf("unexpected tool %s (annotations nil: %v)", name, tool.Annotations == nil)
		}
	}
}

func sameBoolPtr(a, b *bool) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func formatBoolPtr(v *bool) string {
	if v == nil {
		return "nil"
	}
	return strconv.FormatBool(*v)
}
