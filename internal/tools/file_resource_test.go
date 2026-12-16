package tools

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// The URI of every path form matches the template, and the path comes back unchanged.
func TestFileResourceURIMatchesTemplate(t *testing.T) {
	srv := mcp.NewServer(&mcp.Implementation{Name: "t"}, nil)
	srv.AddResourceTemplate(&mcp.ResourceTemplate{Name: "file", URITemplate: fileResourceTemplate}, func(_ context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		p, err := FileResourcePath(req.Params.URI)
		if err != nil {
			return nil, err
		}
		return &mcp.ReadResourceResult{Contents: []*mcp.ResourceContents{{URI: req.Params.URI, Text: p}}}, nil
	})
	st, ct := mcp.NewInMemoryTransports()
	ss, err := srv.Connect(context.Background(), st, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer ss.Wait()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "c"}, nil).Connect(context.Background(), ct, nil)
	if err != nil {
		t.Fatal(err)
	}
	defer cs.Close()
	for _, p := range []string{"/etc/hosts", "/tmp/a b/日本語 (1).txt", `C:\Windows\win.ini`, "C:/Users/x/%y.txt"} {
		// FileResourcePath checks filepath.IsAbs, which depends on the OS; the matching does not.
		res, err := cs.ReadResource(context.Background(), &mcp.ReadResourceParams{URI: FileResourceURI(p)})
		if err != nil {
			if filepath.IsAbs(p) {
				t.Errorf("%s: %v", p, err)
			}
			continue
		}
		if res.Contents[0].Text != p {
			t.Errorf("%s: came back as %q", p, res.Contents[0].Text)
		}
	}
	for _, uri := range []string{"backscratcher://file/relative", "backscratcher://file/%ZZ", "backscratcher://file/"} {
		if _, err := FileResourcePath(uri); err == nil {
			t.Errorf("%s: accepted", uri)
		}
	}
}
