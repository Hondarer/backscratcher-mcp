package server

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/policy"
)

func completePath(t *testing.T, cs *mcp.ClientSession, value string) *mcp.CompleteResult {
	t.Helper()
	res, err := cs.Complete(context.Background(), &mcp.CompleteParams{
		Ref:      &mcp.CompleteReference{Type: "ref/resource", URI: "backscratcher://file/{path}"},
		Argument: mcp.CompleteParamsArgument{Name: "path", Value: value},
	})
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func TestCompletePath(t *testing.T) {
	dir := t.TempDir()
	for _, n := range []string{"alpha.txt", "alps.log", "beta.txt"} {
		if err := os.WriteFile(filepath.Join(dir, n), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.Mkdir(filepath.Join(dir, "alpine"), 0o755); err != nil {
		t.Fatal(err)
	}
	sep := string(filepath.Separator)
	cs := connect(t)
	got := completePath(t, cs, filepath.Join(dir, "al")).Completion
	want := []string{filepath.Join(dir, "alpha.txt"), filepath.Join(dir, "alpine") + sep, filepath.Join(dir, "alps.log")}
	if !slices.Equal(got.Values, want) || got.HasMore {
		t.Errorf("al: %+v, want %v", got, want)
	}
	if got := completePath(t, cs, dir+sep).Completion; len(got.Values) != 4 {
		t.Errorf("all entries: %+v", got)
	}
	for _, v := range []string{filepath.Join(dir, "none"), filepath.Join(dir, "missing") + sep + "x", "relative" + sep + "x", ""} {
		if got := completePath(t, cs, v).Completion; len(got.Values) != 0 {
			t.Errorf("%q: %+v", v, got)
		}
	}
	// A file is not a directory to list.
	if got := completePath(t, cs, filepath.Join(dir, "beta.txt")+sep).Completion; len(got.Values) != 0 {
		t.Errorf("under a file: %+v", got)
	}
}

func TestCompletePathPolicyAndLimit(t *testing.T) {
	root := t.TempDir()
	allowed, other := filepath.Join(root, "ok"), filepath.Join(root, "other")
	for _, d := range []string{allowed, other} {
		if err := os.Mkdir(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	sep := string(filepath.Separator)
	// The parent holds entries outside the allowed root: they are not offered, and nothing is listed
	// from a directory that cannot be read.
	cs := connectWith(t, policy.Options{AllowReadPaths: []string{allowed}}, nil)
	if got := completePath(t, cs, root+sep).Completion; len(got.Values) != 0 {
		t.Errorf("outside the allowed root: %+v", got)
	}
	if got := completePath(t, cs, other+sep).Completion; len(got.Values) != 0 {
		t.Errorf("denied directory: %+v", got)
	}
	for i := 0; i < 120; i++ {
		if err := os.WriteFile(filepath.Join(allowed, fmt.Sprintf("f%03d", i)), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := completePath(t, cs, allowed+sep+"f").Completion
	if len(got.Values) != 100 || !got.HasMore {
		t.Errorf("limit: %d values, hasMore %v", len(got.Values), got.HasMore)
	}
	if got := completePath(t, cs, allowed+sep+"f11").Completion; len(got.Values) != 10 || got.HasMore {
		t.Errorf("f11: %d values, hasMore %v", len(got.Values), got.HasMore)
	}
	// Files the policy denies inside an allowed listing are left out: a link that leaves the root.
	if err := os.Symlink(other, filepath.Join(allowed, "link")); err == nil {
		got := completePath(t, cs, allowed+sep+"lin").Completion
		if len(got.Values) != 0 {
			t.Errorf("link out of the root: %+v", got)
		}
	}
}

func TestCompleteArguments(t *testing.T) {
	cs := connect(t)
	ctx := context.Background()
	complete := func(ref *mcp.CompleteReference, name, value string) []string {
		res, err := cs.Complete(ctx, &mcp.CompleteParams{Ref: ref, Argument: mcp.CompleteParamsArgument{Name: name, Value: value}})
		if err != nil {
			t.Fatal(err)
		}
		return res.Completion.Values
	}
	svc := &mcp.CompleteReference{Type: "ref/prompt", Name: "investigate_service_failure"}
	if got := complete(svc, "since", ""); !slices.Equal(got, []string{"15m", "1h", "24h"}) {
		t.Errorf("since = %v", got)
	}
	if got := complete(svc, "since", "1"); !slices.Equal(got, []string{"15m", "1h"}) {
		t.Errorf("since 1 = %v", got)
	}
	if got := complete(svc, "service", ""); len(got) != 0 {
		t.Errorf("service = %v", got)
	}
	if got := complete(&mcp.CompleteReference{Type: "ref/prompt", Name: "investigate_network"}, "host", ""); len(got) != 0 {
		t.Errorf("host = %v", got)
	}
	if got := complete(&mcp.CompleteReference{Type: "ref/prompt", Name: "investigate_high_cpu"}, "pid", ""); len(got) != 0 {
		t.Errorf("pid = %v", got)
	}
	if cs.InitializeResult().Capabilities.Completions == nil {
		t.Error("the completions capability is not offered")
	}
	// Without the file tools the path has no candidates.
	nofs := connectWith(t, policy.Options{Tools: "all,-files"}, nil)
	res, err := nofs.Complete(ctx, &mcp.CompleteParams{
		Ref:      &mcp.CompleteReference{Type: "ref/resource", URI: "backscratcher://file/{path}"},
		Argument: mcp.CompleteParamsArgument{Name: "path", Value: os.TempDir() + string(filepath.Separator)},
	})
	if err != nil || len(res.Completion.Values) != 0 {
		t.Errorf("without files: %v %v", res, err)
	}
}
