package bridge

import (
	"context"
	"strings"
	"testing"

	"github.com/google/jsonschema-go/jsonschema"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// remoteWithout serves the tools a transfer needs with the inputs of transferNeeds and the outputs
// of transferOutputs, except the tool, the "tool input" or the "tool output" named by drop.
func remoteWithout(t *testing.T, drop string) *mcp.ClientSession {
	t.Helper()
	s := mcp.NewServer(&mcp.Implementation{Name: "fake"}, nil)
	for name, inputs := range transferNeeds {
		if name == drop {
			continue
		}
		props := map[string]*jsonschema.Schema{"path": {Type: "string"}}
		for _, in := range inputs {
			if name+" "+in != drop {
				props[in] = &jsonschema.Schema{}
			}
		}
		tool := &mcp.Tool{Name: name, InputSchema: &jsonschema.Schema{Type: "object", Properties: props}}
		if outputs := transferOutputs[name]; len(outputs) > 0 {
			props := map[string]*jsonschema.Schema{}
			for _, o := range outputs {
				if name+" "+o != drop {
					props[o] = &jsonschema.Schema{}
				}
			}
			tool.OutputSchema = &jsonschema.Schema{Type: "object", Properties: props}
		}
		s.AddTool(tool,
			func(context.Context, *mcp.CallToolRequest) (*mcp.CallToolResult, error) {
				return &mcp.CallToolResult{}, nil
			})
	}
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

// A target that lacks a tool or an input the transfers use is refused at startup with the
// reason, instead of failing transfers later.
func TestTransferInitChecksTheInputs(t *testing.T) {
	if err := (&transfer{remote: remoteWithout(t, "")}).init(context.Background()); err != nil {
		t.Fatalf("current target: %v", err)
	}
	for drop, want := range map[string]string{
		"fs_manifest":        "does not expose fs_manifest",
		"fs_stat missing_ok": "lacks the input fs_stat missing_ok",
		"fs_write mod_time":  "lacks the input fs_write mod_time",
		"fs_stat follow":     "lacks the input fs_stat follow",
		// A target that cannot create directories without files.
		"fs_mkdir":             "does not expose fs_mkdir",
		"fs_manifest dirs":     "lacks the output fs_manifest dirs",
		"fs_symlink":           "does not expose fs_symlink",
		"fs_symlink target":    "lacks the input fs_symlink target",
		"fs_symlink overwrite": "lacks the input fs_symlink overwrite",
		"fs_manifest links":    "lacks the output fs_manifest links",
		"fs_manifest others":   "lacks the output fs_manifest others",
	} {
		err := (&transfer{remote: remoteWithout(t, drop)}).init(context.Background())
		if err == nil || !strings.Contains(err.Error(), want) || !strings.Contains(err.Error(), "--no-transfer") {
			t.Errorf("without %s: %v, want %q", drop, err, want)
		}
	}
}
