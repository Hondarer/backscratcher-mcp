package tools

import (
	"context"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/audit"
	"github.com/hondarer/backscratcher-mcp/internal/config"
	"github.com/hondarer/backscratcher-mcp/internal/policy"
	"github.com/hondarer/backscratcher-mcp/internal/testutil"
)

func TestRedactOutputNilInterface(t *testing.T) {
	p := policy.Unrestricted()
	p.AddSecret("s3cret")
	d := &Deps{Policy: p}
	res, out := redactOutput[any](d, &mcp.CallToolResult{}, nil)
	if res == nil || out != nil {
		t.Fatalf("redactOutput = %v, %v; want result kept and nil output", res, out)
	}
}

func TestHelpGetWithRedaction(t *testing.T) {
	logger, err := audit.Open("")
	if err != nil {
		t.Fatal(err)
	}
	p := policy.Unrestricted()
	p.AddSecret("s3cret")
	if !p.Redacting() {
		t.Fatal("policy should be redacting")
	}
	d := &Deps{Cfg: config.Default(), Policy: p, Audit: logger}
	srv := mcp.NewServer(&mcp.Implementation{Name: "backscratcher", Version: "test"}, nil)
	definitions(d, false).Register(srv)
	cs := testutil.Connect(t, srv, nil)
	res, err := cs.CallTool(context.Background(), &mcp.CallToolParams{Name: "help_get", Arguments: map[string]any{}})
	if err != nil {
		t.Fatal(err)
	}
	if res.IsError {
		t.Fatalf("help_get returned error: %s", testutil.Text(res))
	}
	if strings.TrimSpace(testutil.Text(res)) == "" {
		t.Fatal("help_get returned no help text")
	}
}
