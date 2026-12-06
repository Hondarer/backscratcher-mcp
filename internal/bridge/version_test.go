package bridge

import (
	"bytes"
	"context"
	"log"
	"strings"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/hondarer/backscratcher-mcp/internal/version"
)

// connectBridgeToVersion runs the bridge against a target that reports targetVersion, and returns the
// instructions the agent receives and what the bridge logged.
func connectBridgeToVersion(t *testing.T, targetVersion string) (instructions, logged string) {
	t.Helper()
	var buf bytes.Buffer
	out, flags, prefix := log.Writer(), log.Flags(), log.Prefix()
	log.SetOutput(&buf)
	log.SetFlags(0)
	log.SetPrefix("backscratcher: ")
	t.Cleanup(func() {
		log.SetOutput(out)
		log.SetFlags(flags)
		log.SetPrefix(prefix)
	})

	ctx, cancel := context.WithCancel(context.Background())
	target := mcp.NewServer(&mcp.Implementation{Name: "backscratcher", Version: targetVersion}, &mcp.ServerOptions{Instructions: "target instructions"})
	rs, rc := mcp.NewInMemoryTransports()
	ss, err := target.Connect(ctx, rs, nil)
	if err != nil {
		t.Fatal(err)
	}
	ls, lc := mcp.NewInMemoryTransports()
	done := make(chan error, 1)
	go func() { done <- Run(ctx, Options{NoTransfer: true}, rc, ls) }()
	cs, err := mcp.NewClient(&mcp.Implementation{Name: "agent"}, nil).Connect(ctx, lc, nil)
	if err != nil {
		t.Fatal(err)
	}
	instructions = cs.InitializeResult().Instructions
	cs.Close()
	cancel()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Error("bridge did not stop")
	}
	ss.Close()
	return instructions, buf.String()
}

func TestVersionMismatchNotice(t *testing.T) {
	other := version.Version + "-other"
	want := "version mismatch: bridge " + version.Version + ", target " + other + "; update both to the same release"
	instructions, logged := connectBridgeToVersion(t, other)
	if !strings.Contains(logged, "backscratcher: "+want+"\n") {
		t.Errorf("log does not have the notice:\n%s", logged)
	}
	if !strings.Contains(instructions, want) || !strings.Contains(instructions, "Tell the user") {
		t.Errorf("instructions do not have the notice:\n%s", instructions)
	}
	if !strings.HasPrefix(instructions, "target instructions") {
		t.Errorf("target instructions are not kept:\n%s", instructions)
	}
}

func TestVersionMatchHasNoNotice(t *testing.T) {
	instructions, logged := connectBridgeToVersion(t, version.Version)
	if strings.Contains(logged, "version mismatch") || strings.Contains(instructions, "version mismatch") {
		t.Errorf("notice for the same version:\nlog: %s\ninstructions: %s", logged, instructions)
	}
}
